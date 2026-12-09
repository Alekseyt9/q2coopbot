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
