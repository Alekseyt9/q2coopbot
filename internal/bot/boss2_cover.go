package bot

import (
	"math"
	"os"
	"strings"

	"q2coopbot/internal/quake"
)

type boss2CoverRun struct {
	point    quake.Vec3
	firing   quake.Vec3
	started  int
	arrived  int
	railPeek bool
	windup   bool
}

type boss2RailDodge struct {
	enemy int
	frame int
	side  float64
}

const boss2JorgModel = "models/monsters/boss3/jorg/tris.md2"
const boss2MakronModel = "models/monsters/boss3/rider/tris.md2"

func boss2MakronBFGWindup(enemy quake.Object) bool {
	return enemy.ModelPath == boss2MakronModel && enemy.Frame >= 201 && enemy.Frame <= 203 &&
		os.Getenv("Q2_BOSS2_MAKRON_BFG_WINDUP") == "1"
}

// Make space before Makron starts the three-frame BFG wind-up. At
// point-blank range even a successful sidestep leaves the beam in range.
func (p *Planner) boss2MakronSpacing(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if os.Getenv("Q2_BOSS2_MAKRON_SPACING") != "1" || !p.Campaign || s.Map != "boss2" ||
		s.Teammate != nil || !s.OnGround || s.Health <= 0 || !p.World.Geometry.MovementComplete() ||
		p.jump != nil || p.elevator != nil || strings.HasPrefix(p.World.Command.MoveSource, "boss2_cover_") {
		return cmd, false
	}
	for _, enemy := range s.Enemies {
		if enemy.ModelPath != boss2MakronModel || enemy.ClearShot == nil || !*enemy.ClearShot ||
			quake.Horizontal(s.Self, enemy.Origin) >= 360 {
			continue
		}
		return p.supportedMeleeRetreat(s, cmd, enemy, 300, "boss2_makron_spacing")
	}
	return cmd, false
}

// Makron spawns where Jorg falls. Use the death animation to put
// geometry and distance between the player and the next boss.
func (p *Planner) boss2RiderTransition(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g := p.World.Geometry
	if os.Getenv("Q2_BOSS2_RIDER_TRANSITION") != "1" || !p.Campaign || s.Map != "boss2" ||
		s.Teammate != nil || s.Health <= 0 {
		p.boss2RiderUntil = 0
		return cmd, false
	}
	var threat quake.Object
	for _, enemy := range s.Enemies {
		if enemy.ModelPath == boss2MakronModel {
			p.boss2RiderSeen = true
			if p.boss2RiderUntil > 0 && s.Frame <= p.boss2RiderUntil {
				threat = enemy
			}
			break
		}
	}
	if !p.boss2RiderSeen && len(s.Enemies) == 0 {
		for _, defeated := range s.Defeated {
			if defeated.ModelPath == boss2JorgModel {
				threat = defeated
				p.boss2RiderUntil = s.Frame + 15
				break
			}
		}
	}
	if threat.ModelPath == "" || !s.OnGround || !g.MovementComplete() || p.jump != nil {
		return cmd, false
	}
	if ride := p.elevator; ride != nil {
		if ride.stage != "exit" && ride.stage != "landing_probe" {
			return cmd, false
		}
		// The route can retain its lift exit after reaching the fixed floor.
		// Only release it when there is static support beneath the whole hull.
		below := s.Self
		below[2] -= 2
		floor := g.TracePlayerWithEntities(s.Self, below, s.Ducked, nil, nil)
		if !floor.Valid || floor.StartSolid || floor.Fraction >= 1 || floor.Normal[2] < .7 {
			return cmd, false
		}
		p.elevator = nil
		p.routeKnown = false
		p.World.Elevator = ""
	}
	const source = "boss2_rider_transition"
	shot := quake.Object{Origin: threat.Origin, Class: "bfg_ball"}
	shot.Origin[2] += 64
	if !boss2PointHidden(g, s.Self, shot) {
		if cover, ok := p.boss2FindCover(s, shot); ok {
			if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, cover, source, 280); ok {
				return move, true
			}
		}
		if move, ok := p.supportedMeleeRetreat(s, cmd, threat, 280, source); ok {
			return move, true
		}
	}
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	p.World.Command.MoveSource = source
	p.World.Command.LimitReason = ""
	p.World.Command.MoveLimitReason = ""
	return cmd, true
}

func (p *Planner) boss2CoverMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if !p.Campaign || s.Map != "boss2" || s.Teammate != nil || s.Health <= 0 ||
		!s.OnGround || !p.World.Geometry.HasCollision() || p.jump != nil || p.elevator != nil {
		p.boss2Cover = nil
		return cmd, false
	}
	var threat *quake.Object
	for i := range s.Enemies {
		enemy := &s.Enemies[i]
		if enemy.ModelPath == boss2JorgModel || boss2MakronBFGWindup(*enemy) {
			if !boss2PointHidden(p.World.Geometry, s.Self, *enemy) {
				threat = enemy
				break
			}
		} else if strings.HasPrefix(enemy.ModelPath, "models/monsters/boss3/") && enemy.ClearShot != nil && *enemy.ClearShot {
			threat = enemy
			break
		}
	}
	// BFG beams can reach the player after the firing boss has lost line
	// of sight. React to the ball before the first tick of beam damage.
	for i := range s.Projectiles {
		ball := &s.Projectiles[i]
		if ball.Class == "bfg_ball" && quake.Distance(ball.Origin, s.Self) < 400 &&
			!boss2PointHidden(p.World.Geometry, s.Self, *ball) {
			threat = ball
			break
		}
	}
	if p.boss2Cover == nil {
		if threat == nil {
			return cmd, false
		}
		// Jorg starts firing during the attack animation. Taking the first
		// hit can consume most of the time available to reach cover.
		jorgAttack := threat.ModelPath == boss2JorgModel && threat.Frame >= 0 && threat.Frame <= 30
		railPeek := os.Getenv("Q2_BOSS2_RAIL_PEEK") == "1" &&
			threat.Class != "bfg_ball" && isRailgun(s.Weapon) && s.Ammo > 0 &&
			s.GunFrame >= 5 && s.GunFrame <= 12 && s.Frame >= p.boss2CoverRetry
		if threat.Class != "bfg_ball" && !jorgAttack && !railPeek && !boss2MakronBFGWindup(*threat) &&
			(s.Health >= 94 || s.Frame < p.boss2CoverRetry) {
			return cmd, false
		}
		if jorgAttack && threat.Frame < 18 && s.Frame < p.boss2CoverRetry && s.Health >= 70 {
			return cmd, false
		}
		p.boss2CoverRetry = s.Frame + 8
		var point quake.Vec3
		var windup bool
		if boss2MakronBFGWindup(*threat) && os.Getenv("Q2_BOSS2_MAKRON_EARLY_COVER") == "1" {
			point, windup = p.boss2MakronWindupCover(s, cmd, *threat)
		}
		ok := windup
		if !ok {
			point, ok = p.boss2FindCover(s, *threat)
		}
		if !ok {
			return cmd, false
		}
		p.boss2Cover = &boss2CoverRun{point: point, firing: s.Self, started: s.Frame, railPeek: railPeek, windup: windup}
	}
	cover := p.boss2Cover
	if s.Frame-cover.started > 55 || threat != nil && !boss2PointHidden(p.World.Geometry, cover.point, *threat) {
		p.boss2Cover = nil
		if threat != nil && threat.ModelPath == boss2JorgModel {
			p.boss2CoverRetry = s.Frame
		}
		return cmd, false
	}
	target, source := cover.point, "boss2_cover_retreat"
	if cover.railPeek && cover.arrived != 0 && isRailgun(s.Weapon) && s.Ammo > 0 &&
		s.GunFrame >= 17 && (threat == nil || threat.Class != "bfg_ball") {
		if cmd.Buttons&1 != 0 || quake.Horizontal(s.Self, cover.firing) <= 14 {
			p.boss2Cover = nil
			return cmd, false
		}
		target, source = cover.firing, "boss2_cover_peek"
	}
	dx, dy := target[0]-s.Self[0], target[1]-s.Self[1]
	distance := math.Hypot(dx, dy)
	arriveDistance := 12.0
	if cover.windup && threat != nil && boss2MakronBFGWindup(*threat) && !boss2PointHidden(p.World.Geometry, s.Self, *threat) {
		arriveDistance = 3
	}
	if distance <= arriveDistance {
		if cover.arrived == 0 {
			cover.arrived = s.Frame
		}
		if s.Frame-cover.arrived >= 20 {
			p.boss2Cover = nil
			p.boss2CoverRetry = s.Frame + 25
			return cmd, false
		}
		cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
		p.World.Command.MoveSource = "boss2_cover_wait"
		if os.Getenv("Q2_BOSS2_STEADY_COVER_AIM") == "1" && threat == nil && cmd.Buttons&1 == 0 &&
			(len(s.Enemies) == 0 || campaignTargetsOccluded(s)) {
			cmd.Pitch = s.ViewAngles[0] - s.DeltaAngles[0]
			cmd.Yaw = s.ViewAngles[1] - s.DeltaAngles[1]
			cmd.Roll = s.ViewAngles[2] - s.DeltaAngles[2]
			p.World.Command.AimSource = "boss2_cover_hold_view"
		}
		return cmd, true
	}
	speed := min(280, distance*10)
	if cover.windup && source == "boss2_cover_retreat" {
		speed = min(320, distance*20)
		source = "boss2_cover_makron_windup"
	}
	velocity := quake.Vec3{dx * speed / distance, dy * speed / distance, -80}
	if _, clear := p.bunk1SupportedRouteStep(s.Self, velocity, s.Movers, s.CollisionBodies); !clear {
		p.boss2Cover = nil
		return cmd, false
	}
	move := worldMove(cmd, s, dx, dy, speed, true)
	move.Up = 0
	if threat != nil && threat.ModelPath == boss2JorgModel && os.Getenv("Q2_BOSS2_CHECK_COVER") == "1" {
		probe := move
		probe.Msec = 100
		// If this command cannot advance along the cover route, let
		// the burst dodge find a different direction on this frame.
		if !p.ware1GroundMoveClear(s, probe, s.Movers) {
			p.boss2Cover = nil
			return cmd, false
		}
	}
	p.World.Command.MoveSource = source
	p.World.Command.LimitReason = ""
	return move, true
}

// Makron fires on animation frame 204. A route to cover that is too long
// can still help a later dodge, but does not prevent this shot.
func (p *Planner) boss2MakronWindupCover(s quake.Snapshot, cmd quake.UserCmd, threat quake.Object) (quake.Vec3, bool) {
	g := p.World.Geometry
	if !g.MovementComplete() {
		return quake.Vec3{}, false
	}
	deadline := 204 - threat.Frame + 1
	bestTicks := deadline
	var best quake.Vec3
	for i := range 12 {
		angle := float64(i) * math.Pi / 6
		state := s
		move := worldMove(cmd, s, math.Cos(angle), math.Sin(angle), 320, true)
		move.Up, move.Msec = 0, 100
		for tick := 1; tick < bestTicks; tick++ {
			step := predictCombatGroundStep(state, move)
			if step == nil {
				break
			}
			velocity := step.Velocity
			velocity[2] = -80
			next, ok := p.bunk1SupportedRouteStep(state.Self, velocity, s.Movers, s.CollisionBodies)
			if !ok || quake.Horizontal(state.Self, next) < 3 || math.Abs(next[2]-s.Self[2]) > 1 {
				break
			}
			state.Self, state.SelfVelocity = next, step.Velocity
			if boss2PointHidden(g, next, threat) && quake.Horizontal(s.Self, next) > 12 {
				best, bestTicks = next, tick
				break
			}
		}
	}
	return best, bestTicks < deadline
}

func (p *Planner) boss2FindCover(s quake.Snapshot, threat quake.Object) (quake.Vec3, bool) {
	g := p.World.Geometry
	for _, radius := range []float64{48, 80, 112, 144, 176} {
		for i := range 12 {
			direction := float64(i) * math.Pi / 6
			point := s.Self
			point[0] += radius * math.Cos(direction)
			point[1] += radius * math.Sin(direction)
			if quake.Distance(point, threat.Origin) < quake.Distance(s.Self, threat.Origin)-48 ||
				!boss2PointHidden(g, point, threat) {
				continue
			}
			at, clear := s.Self, true
			for travelled := 0.0; travelled < radius; travelled += 32 {
				fraction := min(travelled+32, radius) / radius
				next := quake.Vec3{s.Self[0] + (point[0]-s.Self[0])*fraction, s.Self[1] + (point[1]-s.Self[1])*fraction, s.Self[2]}
				if !coverWalkClear(p.World, at, next) {
					clear = false
					break
				}
				at = next
			}
			if clear {
				return point, true
			}
		}
	}
	return quake.Vec3{}, false
}

func boss2PointHidden(g *quake.MapInfo, point quake.Vec3, threat quake.Object) bool {
	if threat.Class == "bfg_ball" {
		if quake.Distance(threat.Origin, point) > 400 {
			return true
		}
		for _, height := range []float64{0, 22, 30} {
			to := point
			to[2] += height
			if g.ClearShot(threat.Origin, to) {
				return false
			}
		}
		return true
	}
	yaw := threat.Angles[1] * math.Pi / 180
	if makronBFG := boss2MakronBFGWindup(threat); threat.ModelPath == boss2JorgModel || makronBFG {
		// Yamagi's muzzle offsets are measured in forward, right and up
		// from the monster origin. The BFG has its own wind-up and muzzle.
		muzzles := []quake.Vec3{{78.5, -47.1, 96}, {78.5, 46.7, 96}}
		if makronBFG {
			muzzles = []quake.Vec3{{17, -19.5, 62.9}}
		} else if threat.Frame >= 18 && threat.Frame <= 30 {
			muzzles = []quake.Vec3{{6.3, -9, 111.2}}
		}
		for _, muzzle := range muzzles {
			from := threat.Origin
			from[0] += muzzle[0]*math.Cos(yaw) + muzzle[1]*math.Sin(yaw)
			from[1] += muzzle[0]*math.Sin(yaw) - muzzle[1]*math.Cos(yaw)
			from[2] += muzzle[2]
			for _, height := range []float64{0, 22, 30} {
				to := point
				to[2] += height
				if g.ClearShot(from, to) {
					return false
				}
			}
		}
		return true
	}
	for _, muzzle := range []float64{-40, 0, 40} {
		from := threat.Origin
		from[0] -= muzzle * math.Sin(yaw)
		from[1] += muzzle * math.Cos(yaw)
		from[2] += 58
		for _, height := range []float64{0, 22, 30} {
			to := point
			to[2] += height
			if g.ClearShot(from, to) {
				return false
			}
		}
	}
	return true
}

// Choose a supported step away from the flight path and the ball's laser
// radius. The lasers can still reach the player after the ball passes.
func (p *Planner) boss2DodgeBFG(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g := p.World.Geometry
	if !p.Campaign || s.Map != "boss2" || s.Teammate != nil || !s.OnGround || s.Health <= 0 ||
		p.jump != nil || !g.HasCollision() {
		return cmd, false
	}
	if os.Getenv("Q2_BOSS2_BFG_TIMED_PATH") == "1" && g.MovementComplete() {
		if move, ok := p.boss2BFGAvoidance(s, cmd); ok {
			return move, true
		}
	}
	early := os.Getenv("Q2_BOSS2_EARLY_BFG") == "1"
	planExit := early && os.Getenv("Q2_BOSS2_BFG_EXIT_SPACE") == "1"
	swept := early || os.Getenv("Q2_BOSS2_BFG_SWEEP") == "1"
	scanDistance, lookAhead := 400.0, 120.0
	if early {
		scanDistance, lookAhead = 640, 270
	}
	for _, ball := range s.Projectiles {
		if ball.Class != "bfg_ball" || quake.Distance(ball.Origin, s.Self) > scanDistance {
			continue
		}
		yaw, pitch := ball.Angles[1]*math.Pi/180, ball.Angles[0]*math.Pi/180
		direction := quake.Vec3{math.Cos(pitch) * math.Cos(yaw), math.Cos(pitch) * math.Sin(yaw), -math.Sin(pitch)}
		distanceToPath := lookAhead
		if early {
			// A wall can stop the orb before it reaches the predicted pass.
			end := ball.Origin
			for i := range end {
				end[i] += direction[i] * lookAhead
			}
			trace, _ := g.TraceProjectileWithObservedMovers(ball.Origin, end, s.Movers)
			if trace.Valid {
				distanceToPath *= trace.Fraction
			}
		}
		missDistance := func(position quake.Vec3) (float64, float64, quake.Object) {
			position[2] += 12
			along := 0.0
			for axis := range position {
				along += (position[axis] - ball.Origin[axis]) * direction[axis]
			}
			nearest := ball.Origin
			projected := max(along, 0)
			if swept {
				// Estimate the exposure over the next few ticks. The orb
				// can still fire lasers when it travels beside the player.
				projected = min(projected, distanceToPath)
			}
			for axis := range nearest {
				nearest[axis] += direction[axis] * projected
			}
			projectile := ball
			projectile.Origin = nearest
			return quake.Distance(position, nearest), along, projectile
		}
		initial, ahead, projected := missDistance(s.Self)
		hidden := boss2PointHidden(g, s.Self, ball)
		if early {
			hidden = hidden && boss2PointHidden(g, s.Self, projected)
		}
		if initial > 256 || !swept && ahead < -200 || hidden {
			continue
		}
		best, score := cmd, initial+3
		for i := range 12 {
			angle := float64(i) * math.Pi / 6
			move := worldMove(cmd, s, math.Cos(angle), math.Sin(angle), 350, true)
			move.Up = 0
			if s.Ducked {
				move.Up = -200
			}
			probe := move
			probe.Msec = 100
			if early && s.Ducked {
				probe.Up = 0
				if p.ware1GroundMoveClear(s, probe, s.Movers) {
					move.Up = 0
				} else {
					probe.Up = move.Up
				}
			}
			step := predictCombatGroundStep(s, probe)
			if step == nil || !p.ware1GroundMoveClear(s, probe, s.Movers) {
				continue
			}
			at := s.Self
			at[0] += step.Displacement[0]
			at[1] += step.Displacement[1]
			if g.PlayerTouchesHazard(at) || g.LaserMoveHazard(s.Self, at) {
				continue
			}
			clearance, _, projected := missDistance(at)
			if planExit {
				// Check whether the player can keep moving after this step.
				// A larger initial miss is of little use if it ends at a wall
				// with the BFG still passing in front of the player.
				x, y := math.Cos(angle), math.Sin(angle)
				for _, distance := range []float64{25, 50, 75} {
					next := quake.Vec3{at[0] + distance*x, at[1] + distance*y, at[2]}
					path := g.TracePlayerWithEntities(at, next, move.Up < 0, s.Movers, s.CollisionBodies)
					if !path.Valid || path.StartSolid || path.Fraction < 1 || g.PlayerTouchesHazard(next) ||
						g.LaserMoveHazard(at, next) {
						break
					}
					foot := next
					foot[2] -= 18.5
					support := g.TracePlayerWithEntities(next, foot, move.Up < 0, s.Movers, nil)
					if !support.Valid || support.StartSolid || support.Fraction >= 1 || support.Normal[2] < .7 {
						break
					}
					futureClearance, _, future := missDistance(next)
					if boss2PointHidden(g, next, ball) && boss2PointHidden(g, next, future) {
						clearance = max(clearance, futureClearance+80-distance*.4)
						break
					}
					// Value an escape direction even when the first step is
					// slightly closer to the trajectory.
					clearance = max(clearance, futureClearance+distance*.3)
				}
			}
			if boss2PointHidden(g, at, ball) && (!early || boss2PointHidden(g, at, projected)) {
				coverBonus := 80.0
				if swept {
					// Prefer a wall that stays between us and the moving
					// projectile over a step that just widens the miss.
					future := ball
					for axis := range future.Origin {
						future.Origin[axis] += 60 * direction[axis]
					}
					if boss2PointHidden(g, at, future) {
						coverBonus += 80
					}
				}
				clearance += coverBonus
			}
			if clearance > score {
				best, score = move, clearance
			}
		}
		if score > initial+3 {
			p.World.Command.MoveSource = "boss2_bfg_dodge"
			p.World.Command.LimitReason = ""
			return best, true
		}
	}
	return cmd, false
}

func (p *Planner) boss2DodgeAttackWindup(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if !p.Campaign || s.Map != "boss2" || s.Teammate != nil || !s.OnGround || s.Health <= 0 ||
		!p.World.Geometry.HasCollision() || p.jump != nil {
		return cmd, false
	}
	for _, enemy := range s.Enemies {
		// Build lateral speed during the wind-up. The native animation
		// starts at 235, locks the aim at 242 and fires at 243.
		rail := enemy.ModelPath == boss2MakronModel &&
			enemy.Frame >= 235 && enemy.Frame <= 243 && enemy.ClearShot != nil && *enemy.ClearShot
		openStrafe := os.Getenv("Q2_BOSS2_JORG_OPEN_STRAFE") == "1"
		burst := enemy.ModelPath == boss2JorgModel && (enemy.Frame >= 4 || openStrafe) && enemy.Frame <= 14 &&
			os.Getenv("Q2_BOSS2_JORG_STRAFE") == "1" &&
			!strings.HasPrefix(p.World.Command.MoveSource, "boss2_cover_") &&
			!boss2PointHidden(p.World.Geometry, s.Self, enemy)
		bfgWindup := boss2MakronBFGWindup(enemy) &&
			!strings.HasPrefix(p.World.Command.MoveSource, "boss2_cover_") &&
			!boss2PointHidden(p.World.Geometry, s.Self, enemy)
		// Makron winds up on 209–212 and fires the burst on 213–229.
		hyperBurst := os.Getenv("Q2_BOSS2_MAKRON_HYPER_STRAFE") == "1" &&
			enemy.ModelPath == boss2MakronModel && enemy.Frame >= 209 && enemy.Frame <= 229 &&
			!strings.HasPrefix(p.World.Command.MoveSource, "boss2_cover_") &&
			!boss2PointHidden(p.World.Geometry, s.Self, enemy)
		if !bfgWindup && (!rail && !burst && !hyperBurst || p.elevator != nil && !p.boss2CanDodgeAtLiftExit(s)) {
			continue
		}
		dx, dy := s.Self[0]-enemy.Origin[0], s.Self[1]-enemy.Origin[1]
		if math.Hypot(dx, dy) < 1 {
			return cmd, false
		}
		if burst && openStrafe {
			if move, ok := p.boss2JorgOpenStrafe(s, cmd, enemy, dx, dy); ok {
				p.World.Command.MoveSource = "boss2_jorg_open_strafe"
				p.World.Command.MoveLimitReason = ""
				p.World.Command.LimitReason = ""
				return move, true
			}
		}
		sign := 1.0
		if dy*s.SelfVelocity[0]-dx*s.SelfVelocity[1] < 0 {
			sign = -1
		}
		keepSide := rail && os.Getenv("Q2_BOSS2_RAIL_KEEP_SIDE") == "1"
		prior := p.boss2RailDodge
		if keepSide && prior.enemy == enemy.ID && prior.frame >= s.Frame-3 && enemy.Frame > 235 {
			sign = prior.side
		}
		vectors := [][2]float64{
			{sign * dy, -sign * dx}, {-sign * dy, sign * dx},
			{sign*dy + .5*dx, -sign*dx + .5*dy}, {-sign*dy + .5*dx, sign*dx + .5*dy},
			{sign*dy - .5*dx, -sign*dx - .5*dy}, {-sign*dy - .5*dx, sign*dx - .5*dy},
		}
		order := [...]int{0, 1, 2, 3, 4, 5}
		if keepSide || hyperBurst {
			// Preserve lateral momentum through aim lock. Try the diagonals
			// before reversing when a wall blocks a pure sidestep.
			order = [...]int{0, 2, 4, 1, 3, 5}
		}
		for _, index := range order {
			vector := vectors[index]
			move := worldMove(cmd, s, vector[0], vector[1], 350, true)
			move.Up = 0
			if s.Ducked {
				move.Up = -200
			}
			probe := move
			probe.Msec = 100
			if rail && s.Ducked && os.Getenv("Q2_BOSS2_STANDING_RAIL_DODGE") == "1" {
				// Stand only when the full hull can clear the ceiling and
				// complete the step. Crouching caps lateral speed.
				probe.Up = 0
				if p.ware1GroundMoveClear(s, probe, s.Movers) {
					move.Up = 0
				} else {
					probe.Up = move.Up
				}
			}
			if !p.ware1GroundMoveClear(s, probe, s.Movers) {
				continue
			}
			if keepSide {
				chosen := sign
				if index%2 != 0 {
					chosen = -sign
				}
				p.boss2RailDodge = boss2RailDodge{enemy: enemy.ID, frame: s.Frame, side: chosen}
			}
			p.World.Command.MoveSource = "boss2_rail_dodge"
			if burst {
				p.World.Command.MoveSource = "boss2_jorg_strafe"
			}
			if bfgWindup {
				p.World.Command.MoveSource = "boss2_makron_bfg_windup"
			}
			if hyperBurst {
				p.World.Command.MoveSource = "boss2_makron_hyper_strafe"
			}
			p.World.Command.LimitReason = ""
			return move, true
		}
		break
	}
	return cmd, false
}

func (p *Planner) boss2JorgOpenStrafe(s quake.Snapshot, cmd quake.UserCmd, enemy quake.Object, dx, dy float64) (quake.UserCmd, bool) {
	g := p.World.Geometry
	if math.Abs(s.SelfVelocity[2]) > 1 {
		drop, supported := g.GroundDrop(s.Self, 1)
		if !supported || drop > 1 || math.Abs(s.SelfVelocity[2]) > 8 {
			return cmd, false
		}
		// A burst can leave a small vertical knockback while the fixed
		// floor still supports the player. Keep horizontal prediction usable.
		s.SelfVelocity[2] = 0
	}
	rangeToEnemy := math.Hypot(dx, dy)
	best, bestScore := cmd, 0.0
	for i := range 12 {
		angle := float64(i) * math.Pi / 6
		x, y := math.Cos(angle), math.Sin(angle)
		probe := worldMove(cmd, s, x, y, 350, true)
		probe.Msec, probe.Up = 100, 0
		if !p.ware1GroundMoveClear(s, probe, s.Movers) {
			if !s.Ducked {
				continue
			}
			probe.Up = -200
			if !p.ware1GroundMoveClear(s, probe, s.Movers) {
				continue
			}
		}
		step := predictCombatGroundStep(s, probe)
		if step == nil || step.Displacement[0]*x+step.Displacement[1]*y < 3 {
			continue
		}
		at := s.Self
		at[0] += step.Displacement[0]
		at[1] += step.Displacement[1]
		score := math.Abs(dy*step.Displacement[0]-dx*step.Displacement[1]) / rangeToEnemy
		// Prefer a direction with room to keep moving through the burst.
		// A useful sidestep must not end against the wall or above the pit.
		for _, distance := range []float64{22, 44, 66} {
			next := quake.Vec3{at[0] + distance*x, at[1] + distance*y, at[2]}
			floor := next
			floor[2] -= 18.5
			path := g.TracePlayerWithEntities(at, next, probe.Up < 0, s.Movers, s.CollisionBodies)
			support := g.TracePlayerWithEntities(next, floor, probe.Up < 0, s.Movers, nil)
			if !path.Valid || path.StartSolid || path.Fraction < 1 || !support.Valid ||
				support.StartSolid || support.Fraction >= 1 || support.Normal[2] < .7 || g.PlayerTouchesHazard(next) {
				break
			}
			score += 12
			if boss2PointHidden(g, next, enemy) {
				score += 18
				break
			}
		}
		if score > bestScore && !g.PlayerTouchesHazard(at) {
			best, bestScore = probe, score
		}
	}
	best.Msec = cmd.Msec
	return best, bestScore > 0
}

func (p *Planner) boss2CanDodgeAtLiftExit(s quake.Snapshot) bool {
	ride := p.elevator
	if math.Abs(s.Self[2]-152.125) > 2 {
		return false
	}
	if ride.model != 43 || ride.stage != "exit" {
		// AAS can plan a lift around a corridor even when the bot is on
		// the static arena floor several hundred units from the platform.
		if os.Getenv("Q2_BOSS2_DODGE_AWAY_FROM_LIFT") != "1" ||
			quake.Horizontal(s.Self, ride.gate) < 128 || quake.Horizontal(s.Self, ride.exit) < 128 {
			return false
		}
	}
	// Navigation can still own the elevator reach after the player has
	// stepped off. A supported dodge is safe once the fixed floor carries us.
	drop, ok := p.World.Geometry.GroundDrop(s.Self, 2)
	return ok && drop <= 2
}

func (p *Planner) boss2HealthCornerExit(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if os.Getenv("Q2_BOSS2_HEALTH_CORNER_EXIT") != "1" || !p.Campaign || s.Map != "boss2" || s.Teammate != nil ||
		p.World.Goal != "recover_health" || s.Health <= 0 || s.Health > 30 || p.jump != nil || p.elevator != nil ||
		!s.OnGround || !p.World.Geometry.MovementComplete() || x < 355 || x > 385 || y < -648 || y > -560 ||
		math.Abs(z-152.125) > 2 || len(p.World.Route) == 0 || p.World.Route[0].Position[0] > x-90 {
		return cmd, false
	}
	// The east alcove is crouch height at the back. Follow its supported
	// edge to the main floor before trying to move directly toward the kit.
	for _, direction := range [][2]float64{{-.5, 1}, {0, 1}, {-1, 0}} {
		move := worldMove(cmd, s, direction[0], direction[1], 240, true)
		probe := move
		probe.Msec = 100
		for _, up := range []int16{0, -200} {
			probe.Up = up
			step := predictCombatGroundStep(s, probe)
			if step == nil || step.Displacement[0]*direction[0]+step.Displacement[1]*direction[1] < 4 ||
				!p.ware1GroundMoveClear(s, probe, s.Movers) {
				continue
			}
			move.Up = up
			p.World.Command.MoveSource = "boss2_health_corner_exit"
			p.World.Command.MoveLimitReason = ""
			return move, true
		}
	}
	return cmd, false
}

func (p *Planner) boss2WestArenaCornerExit(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if os.Getenv("Q2_BOSS2_WEST_CORNER_EXIT") != "1" || !p.Campaign || s.Map != "boss2" || s.Teammate != nil ||
		p.jump != nil || p.elevator != nil || !s.OnGround || s.Health <= 0 || !p.World.Geometry.MovementComplete() ||
		x < -690 || x > -620 || y < -1590 || y > -1540 || math.Abs(z-152.125) > 2 ||
		math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1]) > 50 || len(p.World.Route) == 0 {
		return cmd, false
	}
	for _, enemy := range s.Enemies {
		if enemy.ModelPath != boss2MakronModel || quake.Horizontal(s.Self, enemy.Origin) < 280 {
			continue
		}
		next := p.World.Route[0]
		if next.Kind != 2 || next.Position[1] < y+8 || math.Abs(next.Position[2]-z) > 4 {
			return cmd, false
		}
		// Leave the corner along the supported route before the moving
		// orb can keep the player in its laser radius against both walls.
		return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, next.Position, "boss2_west_corner_exit", 180)
	}
	return cmd, false
}

func (p *Planner) boss2RejoinArena(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	g := p.World.Geometry
	if !p.Campaign || s.Map != "boss2" || s.Teammate != nil || !s.OnGround || s.Health <= 0 ||
		!p.hasGoal || p.World.Goal != "reach_level_exit" ||
		p.Nav == nil || !g.HasCollision() || p.jump != nil || p.elevator != nil {
		return cmd, false
	}
	if p.World.Navigation == "ready" {
		return p.boss2SouthLaneMove(s, cmd, keepAim)
	}
	if p.World.Navigation != "unreachable" {
		return cmd, false
	}
	// A shallow dip and the edge of the low overhang have no outgoing
	// AAS route. Find a supported native step back into the connected floor.
	for _, speed := range []float64{140, 220} {
		for i := range 12 {
			direction := float64(i) * math.Pi / 6
			move := worldMove(cmd, s, math.Cos(direction), math.Sin(direction), speed, keepAim)
			move.Up = 0
			if s.Ducked {
				move.Up = -200
			}
			probe := move
			probe.Msec = 100
			ground := predictCombatGroundStep(s, probe)
			if ground == nil {
				continue
			}
			velocity := ground.Velocity
			velocity[2] = -80
			step, clear := g.StepSlidePlayerWithEntities(s.Self, velocity, .1, s.Ducked, s.Movers, s.CollisionBodies)
			if !clear || quake.Horizontal(s.Self, step.Position) < 4 ||
				g.LaserMoveHazard(s.Self, step.Position) || g.PlayerTouchesHazard(step.Position) {
				continue
			}
			floor := step.Position
			floor[2] -= 18
			support := g.TracePlayerWithEntities(step.Position, floor, s.Ducked, s.Movers, s.CollisionBodies)
			if !support.Valid || support.StartSolid || support.Fraction == 1 || support.Normal[2] < .7 {
				continue
			}
			landing := support.End
			landing[2] += .125
			if p.Nav.ExactAreaFor(landing) <= 0 {
				continue
			}
			if _, reachable := p.Nav.Route(landing, p.goalPoint); !reachable {
				continue
			}
			p.routeKnown = false
			p.World.Command.MoveSource = "boss2_rejoin_arena"
			p.World.Command.LimitReason = ""
			return move, true
		}
	}
	return cmd, false
}

func (p *Planner) boss2SouthLaneMove(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if x < -315 || x > -262 || y < -630 || y > -552 || math.Abs(z-152.125) > 10 ||
		len(p.World.Route) == 0 || cmd.Buttons&1 != 0 || len(s.Enemies) != 0 && !campaignTargetsOccluded(s) {
		return cmd, false
	}
	next := p.World.Route[0]
	if next.Kind != 2 || next.ToArea != 543 {
		return cmd, false
	}
	goal := next.Position
	goal[2] += .125
	clear := p.World.Geometry.TracePlayer(s.Self, goal, s.Ducked)
	if !clear.Valid || clear.Fraction >= 1 {
		return cmd, false
	}
	// This waypoint is reachable around the west side of the wall.
	// Recover clearance sideways before attempting the original segment again.
	target := quake.Vec3{-316, y, z}
	const source = "boss2_rejoin_south_lane"
	if keepAim {
		return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, source, 180)
	}
	move, _ := p.bunk1SupportedRouteMoveAtSpeed(s, cmd, target, source, false, 180)
	if move.Forward == 0 && move.Side == 0 {
		return cmd, false
	}
	p.World.Command.MoveSource = source
	return move, true
}
