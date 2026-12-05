package bot

import (
	"math"
	"os"
	"strings"

	"q2coopbot/internal/quake"
)

const boss2BFGSteps = 12

type boss2BFGSample struct {
	from  quake.Vec3
	point quake.Vec3
	phase boss2BFGPhase
}

type boss2BFGPhase int

const (
	boss2BFGFlight boss2BFGPhase = iota
	boss2BFGImpact
	boss2BFGExplosion
)

// Compare the orb and player at the same future ticks. A step away
// from the path has little value if it runs into a wall two steps later.
func (p *Planner) boss2BFGAvoidance(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g := p.World.Geometry
	shortRuns := os.Getenv("Q2_BOSS2_BFG_SHORT_RUNS") == "1"
	sweepFlight := os.Getenv("Q2_BOSS2_BFG_SWEEP_FLIGHT") == "1"
	checkAdjacentTicks := os.Getenv("Q2_BOSS2_BFG_TICK_MARGIN") == "1"
	steps := boss2BFGSteps
	var windup *quake.Object
	if os.Getenv("Q2_BOSS2_BFG_FORECAST_WINDUP") == "1" {
		for i := range s.Enemies {
			enemy := &s.Enemies[i]
			if boss2MakronBFGWindup(*enemy) && !boss2PointHidden(g, s.Self, *enemy) {
				windup = enemy
				steps = 22
				break
			}
		}
	}
	var paths [][]boss2BFGSample
	for _, orb := range s.Projectiles {
		if orb.Class != "bfg_ball" || quake.Distance(s.Self, orb.Origin) > 660 {
			continue
		}
		yaw, pitch := orb.Angles[1]*math.Pi/180, orb.Angles[0]*math.Pi/180
		velocity := quake.Vec3{30 * math.Cos(yaw) * math.Cos(pitch), 30 * math.Sin(yaw) * math.Cos(pitch), -30 * math.Sin(pitch)}
		paths = append(paths, boss2BFGPath(g, s.Movers, orb.Origin, velocity, steps))
	}
	if len(paths) == 0 && windup == nil {
		return cmd, false
	}
	var rail *quake.Object
	if len(paths) > 0 && os.Getenv("Q2_BOSS2_BFG_RAIL_JOINT") == "1" {
		for i := range s.Enemies {
			enemy := &s.Enemies[i]
			if enemy.ModelPath == boss2MakronModel && enemy.Frame >= 235 && enemy.Frame <= 242 &&
				enemy.ClearShot != nil && *enemy.ClearShot {
				rail = enemy
				break
			}
		}
	}
	score := func(move quake.UserCmd, brakeAfter int, cover *boss2CoverRun, limit float64) float64 {
		move.Msec = 100
		state := s
		if shortRuns {
			// Grounded snapshots can carry slight combat knockback in Z.
			state.SelfVelocity[2] = 0
		}
		loss := 0.0
		var predicted []boss2BFGSample
		release := -1
		if windup != nil {
			release = 203 - windup.Frame
		}
		var railTarget quake.Vec3
		railFire := -1
		if rail != nil {
			railFire = 242 - rail.Frame
			railTarget = boss2PlayerEye(s.Self, s.Ducked)
		}
		for tick := range steps {
			if tick == brakeAfter || cover != nil && quake.Horizontal(state.Self, cover.point) <= 12 {
				move.Forward, move.Side = 0, 0
			}
			if step := predictCombatGroundStep(state, move); step != nil {
				velocity := step.Velocity
				velocity[2] = -80
				ducked := move.Up < 0
				slide, ok := g.StepSlidePlayerWithEntities(state.Self, velocity, .1, ducked, s.Movers, s.CollisionBodies)
				if !ok || g.PlayerTouchesHazard(slide.Position) || g.LaserMoveHazard(state.Self, slide.Position) {
					return math.Inf(1)
				}
				foot := slide.Position
				foot[2] -= 18.5
				ground := g.TracePlayerWithEntities(slide.Position, foot, ducked, s.Movers, nil)
				if !ground.Valid || ground.StartSolid || ground.Fraction >= 1 || ground.Normal[2] < .7 {
					return math.Inf(1)
				}
				state.Self = ground.End
				state.Self[2] += .125
				state.SelfVelocity = slide.Velocity
				if shortRuns {
					state.SelfVelocity[2] = 0
				}
			}
			if tick == release {
				muzzle, velocity := boss2MakronExpectedShot(*windup, state.Self, move.Up < 0)
				predicted = boss2BFGPath(g, s.Movers, muzzle, velocity, steps-tick-1)
			}
			if flightTick := tick - release - 1; flightTick >= 0 && flightTick < len(predicted) {
				loss += boss2BFGExposure(g, s.Movers, state.Self, predicted[flightTick], move.Up < 0, shortRuns, sweepFlight)
			}
			if tick == railFire-1 {
				railTarget = boss2PlayerEye(state.Self, move.Up < 0)
			}
			if tick == railFire && boss2MakronRailHits(g, s.Movers, *rail, railTarget, state.Self, move.Up < 0) {
				loss += 50
			}
			for _, path := range paths {
				if tick >= len(path) {
					continue
				}
				exposure := boss2BFGExposure(g, s.Movers, state.Self, path[tick], move.Up < 0, shortRuns, sweepFlight)
				if checkAdjacentTicks && boss2BFGDirectContactNearTick(path, tick, state.Self, move.Up < 0) {
					// Observed player and projectile motion can arrive one
					// server frame apart. Prioritize a clean immediate pass
					// before optimizing exposure to the next projected shot.
					exposure = max(exposure, 300-float64(tick)*4)
				}
				loss += exposure
			}
			if loss >= limit {
				return loss
			}
		}
		return loss
	}
	keepCover := os.Getenv("Q2_BOSS2_BFG_COVER_BRAKE") == "1" &&
		p.boss2Cover != nil && strings.HasPrefix(p.World.Command.MoveSource, "boss2_cover_") &&
		p.World.Command.MoveSource != "boss2_cover_peek"
	var cover *boss2CoverRun
	if keepCover {
		cover = p.boss2Cover
	}
	// Cover movement brakes on arrival. Compare that behavior with the
	// lateral runs to avoid abandoning an already safe path.
	best, baseline := cmd, score(cmd, steps, cover, math.Inf(1))
	bestLoss := baseline
	stop := cmd
	stop.Forward, stop.Side = 0, 0
	consider := func(move quake.UserCmd) {
		loss := score(move, steps, nil, bestLoss)
		if shortRuns && loss > 0 {
			// Short bursts can reach the sheltered side of a corner and
			// brake there. Running the same direction for the full horizon
			// can reject the very same first step as unsafe.
			loss = min(loss, score(move, 2, nil, min(bestLoss, loss)))
			if loss > 0 {
				loss = min(loss, score(move, 4, nil, min(bestLoss, loss)))
			}
		}
		if loss < bestLoss {
			best, bestLoss = move, loss
		}
	}
	standingEscape := false
	if cmd.Up < 0 && os.Getenv("Q2_BOSS2_BFG_STANDING_ESCAPE") == "1" {
		hull := g.TracePlayerWithEntities(s.Self, s.Self, false, s.Movers, s.CollisionBodies)
		standingEscape = hull.Valid && !hull.StartSolid && hull.Fraction == 1
	}
	for i := range 12 {
		if bestLoss == 0 {
			break
		}
		angle := float64(i) * math.Pi / 6
		move := worldMove(cmd, s, math.Cos(angle), math.Sin(angle), 300, true)
		move.Up = min(cmd.Up, 0)
		if standingEscape {
			// A crouched BFG dodge can keep the player in range for
			// several extra ticks. Try full movement speed before the
			// crouched version and score both against the same projectile.
			standing := move
			standing.Up = 0
			consider(standing)
			if bestLoss == 0 {
				break
			}
			consider(move)
		} else {
			consider(move)
			if rail != nil && move.Up < 0 {
				move.Up = 0
				consider(move)
			}
		}
	}
	if bestLoss > 0 {
		if loss := score(stop, steps, nil, bestLoss); loss < bestLoss {
			best, bestLoss = stop, loss
		}
	}
	if keepCover && baseline == bestLoss && !math.IsInf(baseline, 1) {
		return cmd, true
	}
	if windup != nil && baseline == bestLoss {
		return cmd, false
	}
	if bestLoss >= baseline && bestLoss != 0 {
		return cmd, false
	}
	p.World.Command.MoveSource = "boss2_bfg_timed_path"
	if windup != nil {
		p.World.Command.MoveSource = "boss2_bfg_windup_path"
	}
	if rail != nil {
		p.World.Command.MoveSource = "boss2_bfg_rail_path"
	}
	p.World.Command.LimitReason = ""
	return best, true
}

func boss2BFGDirectContactNearTick(path []boss2BFGSample, tick int, player quake.Vec3, ducked bool) bool {
	for i := max(0, tick-1); i <= tick+1 && i < len(path); i++ {
		sample := path[i]
		if sample.phase != boss2BFGExplosion && quake.ProjectileCrossesPlayerHull(sample.from, sample.point, player, ducked) {
			return true
		}
	}
	return false
}

func boss2MakronExpectedShot(enemy quake.Object, player quake.Vec3, ducked bool) (quake.Vec3, quake.Vec3) {
	yaw := enemy.Angles[1] * math.Pi / 180
	// Native MZ2_MAKRON_BFG offset and the player's standing or ducked view height.
	muzzle := quake.Vec3{
		enemy.Origin[0] + 17*math.Cos(yaw) - 19.5*math.Sin(yaw),
		enemy.Origin[1] + 17*math.Sin(yaw) + 19.5*math.Cos(yaw),
		enemy.Origin[2] + 62.9,
	}
	player = boss2PlayerEye(player, ducked)
	length := max(1, quake.Distance(muzzle, player))
	return muzzle, quake.Vec3{30 * (player[0] - muzzle[0]) / length, 30 * (player[1] - muzzle[1]) / length, 30 * (player[2] - muzzle[2]) / length}
}

func boss2PlayerEye(player quake.Vec3, ducked bool) quake.Vec3 {
	if ducked {
		player[2] -= 2
	} else {
		player[2] += 22
	}
	return player
}

func boss2MakronRailHits(g *quake.MapInfo, movers []quake.Mover, enemy quake.Object, locked, player quake.Vec3, ducked bool) bool {
	yaw := enemy.Angles[1] * math.Pi / 180
	// Native MZ2_MAKRON_RAILGUN_1 projects this offset from Makron's origin.
	muzzle := quake.Vec3{
		enemy.Origin[0] - 17.3*math.Cos(yaw) + 7.8*math.Sin(yaw),
		enemy.Origin[1] - 17.3*math.Sin(yaw) - 7.8*math.Cos(yaw),
		enemy.Origin[2] + 72.4,
	}
	length := max(1, quake.Distance(muzzle, locked))
	end := locked
	for i := range end {
		end[i] += 96 * (locked[i] - muzzle[i]) / length
	}
	trace, _ := g.TraceProjectileWithObservedMovers(muzzle, end, movers)
	if trace.Valid && trace.Fraction < 1 {
		end = trace.End
	}
	return quake.ProjectileCrossesPlayerHull(muzzle, end, player, ducked)
}

func boss2BFGPath(g *quake.MapInfo, movers []quake.Mover, at, velocity quake.Vec3, steps int) []boss2BFGSample {
	path := make([]boss2BFGSample, 0, steps)
	for range steps {
		next := quake.Vec3{at[0] + velocity[0], at[1] + velocity[1], at[2] + velocity[2]}
		trace, _ := g.TraceProjectileWithObservedMovers(at, next, movers)
		if trace.Valid && trace.Fraction < 1 {
			path = append(path, boss2BFGSample{from: at, point: trace.End, phase: boss2BFGImpact})
			if !trace.Sky {
				// A wall impact pulls the orb 40 units back before the wider blast.
				burst := trace.End
				for i := range burst {
					burst[i] -= velocity[i] * (40.0 / 30)
				}
				path = append(path, boss2BFGSample{point: burst, phase: boss2BFGExplosion})
			}
			break
		}
		path = append(path, boss2BFGSample{from: at, point: next})
		at = next
	}
	return path
}

func boss2BFGExposure(g *quake.MapInfo, movers []quake.Mover, player quake.Vec3, ball boss2BFGSample, ducked, shortRuns, sweepFlight bool) float64 {
	center := player
	center[2] += 4
	if sweepFlight && ball.phase != boss2BFGExplosion && quake.ProjectileCrossesPlayerHull(ball.from, ball.point, player, ducked) {
		return 200 // The game applies a full direct blast on contact.
	}
	distance := quake.Distance(center, ball.point)
	if sweepFlight && ball.phase == boss2BFGFlight {
		// Contact is evaluated above, independently of the laser radius.
		distance = max(28, distance)
	}
	damage := boss2BFGDamage(distance, ball.phase)
	if damage == 0 {
		return 0
	}
	if shortRuns && ball.phase != boss2BFGFlight {
		if !boss2BlastExposed(g, ball.point, player, movers) {
			return 0
		}
	} else if trace, _ := g.TraceProjectileWithObservedMovers(ball.point, center, movers); trace.Valid &&
		!trace.StartSolid && trace.Fraction < 1 {
		return 0
	}
	return damage
}

func boss2BlastExposed(g *quake.MapInfo, from, player quake.Vec3, movers []quake.Mover) bool {
	for _, offset := range [5][2]float64{{0, 0}, {15, 15}, {15, -15}, {-15, 15}, {-15, -15}} {
		to := quake.Vec3{player[0] + offset[0], player[1] + offset[1], player[2]}
		trace, _ := g.TraceProjectileWithObservedMovers(from, to, movers)
		if !trace.Valid || trace.StartSolid || trace.Fraction == 1 {
			return true
		}
	}
	return false
}

func boss2BFGDamage(distance float64, phase boss2BFGPhase) float64 {
	switch phase {
	case boss2BFGImpact:
		if distance <= 100 {
			return 200 - distance/2
		}
	case boss2BFGExplosion:
		// Makron's effect radius is 300. Use that upper bound for
		// unowned network projectiles, which also include Jorg's BFG.
		return 50 * max(0, 1-math.Sqrt(distance/300))
	case boss2BFGFlight:
		if distance < 28 {
			return 200
		}
		if distance <= 256 {
			return 10 + (256-distance)/32
		}
		return max(0, 288-distance) / 32
	}
	return 0
}
