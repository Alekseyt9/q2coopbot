package bot

import (
	"math"
	"os"

	"q2coopbot/internal/quake"
)

type campaignWallRecovery struct {
	frame, count, until int
	anchor, waypoint    quake.Vec3
}

// A horizontal standing sweep into a sloped floor can look like a wall.
// Retry a short walk only on a real incline. The approach to a walk-off
// can itself be uphill. Its landing is never used for ordinary walking.
func (p *Planner) resumeSlopeWalk(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g, r := p.World.Geometry, p.World.Route
	approach := len(r) >= 2 && r[0].Kind == 7 && r[1].Kind == 7 && r[0].ToArea == r[1].ToArea &&
		r[0].Position[2] > s.Self[2]+2 && r[1].Position[2] < r[0].Position[2]-18 &&
		quake.Horizontal(s.Self, r[0].Position) > 12
	if !p.Campaign || p.Nav == nil || !g.MovementComplete() || !s.OnGround || s.Health <= 0 ||
		s.Teammate != nil || p.jump != nil || p.elevator != nil || p.button != nil || p.bridgeLink != nil || p.campaignDependency != nil ||
		len(r) == 0 || r[0].Kind != 2 && !approach || cmd.Msec != 100 || cmd.Buttons != 0 || math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1]) > 25 {
		return cmd, false
	}
	below := s.Self
	below[2] -= 2
	floor := g.TracePlayer(s.Self, below, s.Ducked)
	if !floor.Valid || floor.StartSolid || floor.Fraction >= 1 || floor.Normal[2] < .7 || floor.Normal[2] > .9999 || g.PlayerTouchesHazard(s.Self) {
		return cmd, false
	}
	to := r[0].Position
	d := quake.Horizontal(s.Self, to)
	if d < 5 || d > 128 || math.Abs(s.Self[2]-to[2]) > d*.65+4 {
		return cmd, false
	}
	heading := math.Atan2(to[1]-s.Self[1], to[0]-s.Self[0])
	for _, degrees := range [...]float64{0, -25, 25, -50, 50} {
		a := heading + degrees*math.Pi/180
		move := worldMove(cmd, s, math.Cos(a), math.Sin(a), min(95, d*9), true)
		if s.Ducked {
			// A low sloping duct (mine1) has no standing clearance.
			// Use a single consistent hull for prediction and execution.
			move.Up = -200
		}
		pred := predictCombatGroundStep(s, move)
		if pred == nil {
			continue
		}
		v := pred.Velocity
		v[2] = -80
		next, ok := p.supportedCampaignStep(s.Self, v, s.Ducked, s.Movers, s.CollisionBodies)
		if !ok || math.Abs(next[2]-s.Self[2]) > 10 || approach && next[2] <= s.Self[2] || quake.Horizontal(next, to) > d-3 || p.Nav.ExactAreaFor(next) < 1 {
			continue
		}
		below = next
		below[2] -= 3
		at := g.TracePlayer(next, below, s.Ducked)
		if !at.Valid || at.StartSolid || at.Fraction >= 1 || at.Normal[2] < .7 || g.PlayerTouchesHazard(at.End) {
			continue
		}
		if _, block := g.DoorMoveBlockStep(s.Movers, s.Self, next[0]-s.Self[0], next[1]-s.Self[1], quake.Horizontal(next, s.Self)); block != "" {
			continue
		}
		p.World.Command.MoveSource = "campaign_resume_slope_walk"
		p.World.Command.MoveLimitReason = ""
		p.World.Command.MovePoint = &next
		return move, true
	}
	return cmd, false
}

// A legal AAS walk may keep giving a positive velocity while pmove
// repeatedly snaps the hull back into the same corner. Check the attempted
// motion against the static world, then try a short supported side step.
func (p *Planner) breakBlockedWalk(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g, r := p.World.Geometry, p.World.Route
	if !s.OnGround || s.Ducked || s.Health <= 0 || s.Teammate != nil || cmd.Msec != 100 || cmd.Buttons != 0 || cmd.Up != 0 ||
		p.jump != nil || p.elevator != nil || p.button != nil || p.bridgeLink != nil || p.campaignDependency != nil ||
		len(r) == 0 || r[0].Kind != 2 || !g.MovementComplete() {
		return cmd, false
	}
	step := predictCombatGroundStep(s, cmd)
	if step == nil || math.Hypot(step.Displacement[0], step.Displacement[1]) < 2 {
		return cmd, false
	}
	to := s.Self
	to[0] += step.Displacement[0]
	to[1] += step.Displacement[1]
	wall := g.TracePlayer(s.Self, to, false)
	if !wall.Valid || wall.StartSolid || wall.Fraction == 1 || wall.Ladder || math.Abs(wall.Normal[2]) > .6 ||
		quake.Horizontal(wall.End, s.Self) > 2 {
		return cmd, false
	}
	heading := math.Atan2(-wall.Normal[1], -wall.Normal[0])
	for _, deg := range [...]float64{45, -45, 90, -90, 110, -110, 135, -135, 180} {
		a := heading + deg*math.Pi/180
		at := quake.Vec3{s.Self[0] + math.Cos(a)*15, s.Self[1] + math.Sin(a)*15, s.Self[2]}
		move, ok := p.checkedWallRecoveryCommand(s, cmd, at)
		if !ok {
			continue
		}
		trial := predictCombatGroundStep(s, move)
		next := s.Self
		next[0] += trial.Displacement[0]
		next[1] += trial.Displacement[1]
		if quake.Horizontal(next, s.Self) < 6 {
			continue
		}
		below := next
		below[2] -= 6
		floor := g.TracePlayerWithMovers(next, below, false, s.Movers)
		if !floor.Valid || floor.StartSolid || floor.Fraction == 1 || floor.Normal[2] < .7 || g.PlayerTouchesHazard(floor.End) {
			continue
		}
		if _, block := g.DoorMoveBlockStep(s.Movers, s.Self, trial.Displacement[0], trial.Displacement[1], quake.Horizontal(next, s.Self)); block != "" {
			continue
		}
		p.World.Command.MovePoint = &next
		return move, true
	}
	return cmd, false
}

func (w *campaignWallRecovery) move(p *Planner, cmd quake.UserCmd) (quake.UserCmd, bool) {
	world := p.World
	s := world.Snapshot
	if !s.OnGround || s.Health <= 0 || s.Teammate != nil || p.jump != nil || p.elevator != nil || p.button != nil ||
		world.Goal != "reach_level_exit" || !world.Geometry.MovementComplete() ||
		len(world.Route) == 0 || world.Route[0].Kind != 2 || cmd.Msec != 100 {
		*w = campaignWallRecovery{}
		return cmd, false
	}
	if s.Frame <= w.frame || s.Frame-w.frame > 5 {
		*w = campaignWallRecovery{}
	}
	w.frame = s.Frame
	if quake.Horizontal(s.Self, w.anchor) > 5 {
		w.anchor, w.count = s.Self, 0
	}
	if world.Command.MoveLimitReason == "static_hull_blocked" {
		w.count = min(w.count+1, 8)
	} else {
		w.count = max(w.count-1, 0)
	}
	if w.until > s.Frame {
		d := quake.Horizontal(s.Self, w.waypoint)
		if d > 4 && d <= 40 {
			if move, ok := p.checkedWallRecoveryCommand(s, cmd, w.waypoint); ok {
				return move, true
			}
		}
		w.until, w.count = 0, 0
	}
	if w.count < 5 || w.until > s.Frame {
		return cmd, false
	}
	w.count = 0
	target := world.Route[0].Position
	heading := math.Atan2(target[1]-s.Self[1], target[0]-s.Self[0])
	bestScore := math.Inf(-1)
	best := cmd
	for _, turn := range [...]float64{0, -30, 30, -60, 60, -90, 90, -135, 135, 180} {
		a := heading + turn*math.Pi/180
		point := quake.Vec3{s.Self[0] + 24*math.Cos(a), s.Self[1] + 24*math.Sin(a), s.Self[2]}
		if !coverWalkClear(world, s.Self, point) && (!s.Ducked || !p.crouchedWallRecoveryClear(s, s.Self, point)) {
			continue
		}
		move, ok := p.checkedWallRecoveryCommand(s, cmd, point)
		if !ok {
			continue
		}
		score := quake.Horizontal(s.Self, target) - quake.Horizontal(point, target)
		if coverHidden(world.Geometry, point, s.Enemies) {
			score += 28
		}
		if score > bestScore {
			bestScore, best, w.waypoint = score, move, point
		}
	}
	if best == cmd {
		return cmd, false
	}
	w.until = s.Frame + 6
	return best, true
}

func (p *Planner) checkedWallRecoveryCommand(s quake.Snapshot, cmd quake.UserCmd, point quake.Vec3) (quake.UserCmd, bool) {
	dx, dy := point[0]-s.Self[0], point[1]-s.Self[1]
	d := math.Hypot(dx, dy)
	cmd.Up = min(cmd.Up, 0)
	if s.Ducked {
		cmd.Up = -400
	}
	move := worldMove(cmd, s, dx, dy, min(155, d*10), true)
	step := predictCombatGroundStep(s, move)
	if step == nil || math.Hypot(step.Displacement[0], step.Displacement[1]) < 2 {
		return cmd, false
	}
	at := s.Self
	at[0] += step.Displacement[0]
	at[1] += step.Displacement[1]
	g := p.World.Geometry
	trace := g.TracePlayerWithEntities(s.Self, at, move.Up < 0, s.Movers, s.CollisionBodies)
	if s.Ducked {
		return move, p.crouchedWallRecoveryClear(s, s.Self, at)
	}
	if !trace.Valid || trace.StartSolid || trace.Fraction < 1 ||
		g.GroundMoveHazardStep(p.Nav, s.Self, step.Displacement[0], step.Displacement[1], quake.Horizontal(s.Self, at)) != "" ||
		g.LaserMoveHazard(s.Self, at) || g.PlayerTouchesHazard(at) {
		return cmd, false
	}
	return move, true
}

// A standing hull can intersect the sloping ceiling even when the observed
// ducked hull has room. Validate that posture against every swept obstacle
// and require nearby walkable support along the full short corridor.
func (p *Planner) crouchedWallRecoveryClear(s quake.Snapshot, from, to quake.Vec3) bool {
	g := p.World.Geometry
	dx, dy := to[0]-from[0], to[1]-from[1]
	d := math.Hypot(dx, dy)
	path := g.TracePlayerWithEntities(from, to, true, s.Movers, s.CollisionBodies)
	if !path.Valid || path.StartSolid || path.Fraction < 1 || g.LaserMoveHazard(from, to) {
		return false
	}
	if _, reason := g.DoorMoveBlockStep(s.Movers, from, dx, dy, d); reason != "" {
		return false
	}
	samples := max(1, int(math.Ceil(d/6)))
	for i := 1; i <= samples; i++ {
		point := from
		f := float64(i) / float64(samples)
		point[0] += f * dx
		point[1] += f * dy
		below := point
		below[2] -= 18
		support := g.TracePlayerWithMovers(point, below, true, s.Movers)
		if !support.Valid || support.StartSolid || support.Fraction >= 1 || support.Normal[2] < .7 || g.PlayerTouchesHazard(point) {
			return false
		}
	}
	return true
}

func (c *Client) recoverBase2ShuttleWall(cmd quake.UserCmd) quake.UserCmd {
	p := c.planner
	if p.World.Snapshot.Map != "base2" || p.World.Campaign == nil || p.World.Campaign.State != "release_base2_shuttle_doors" {
		return cmd
	}
	// The crouched hull can walk the west rim under the low ceiling
	// even when the ordinary standing route returns a wall collision.
	route := p.World.Route
	onWestRim := p.World.Snapshot.Ducked && len(route) > 0 && route[0].ToArea == 2569
	if !onWestRim && os.Getenv("Q2_BASE2_SHUTTLE_WALL_RECOVERY") != "1" {
		return cmd
	}
	if move, ok := c.exitWall.move(p, cmd); ok {
		p.World.Command.MoveSource = "campaign_wall_recovery"
		return move
	}
	return cmd
}
