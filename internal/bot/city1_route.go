package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

func (p *Planner) city1RejoinStreet(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	g := p.World.Geometry
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "city1" || p.campaignDestination != "city2" || p.World.Goal != "reach_level_exit" ||
		p.Nav == nil || !g.HasCollision() || !s.OnGround || s.Health <= 0 || !p.hasGoal ||
		p.jump != nil || p.elevator != nil || p.button != nil ||
		x < -405 || x > -350 || y < -2410 || y > -2300 || math.Abs(z-328.125) > 2 {
		return cmd, false
	}
	// The AAS can steer south into the street wall. The north end of
	// this strip joins the westbound route on the other side of the corner.
	target := quake.Vec3{-396, -2294, 328.125}
	if _, ok := p.Nav.Route(target, p.goalPoint); !ok {
		return cmd, false
	}
	trace := g.TracePlayerWithEntities(s.Self, target, s.Ducked, s.Movers, s.CollisionBodies)
	if !trace.Valid || trace.StartSolid || trace.Fraction < 1 ||
		g.LaserMoveHazard(s.Self, target) || g.PlayerTouchesHazard(target) {
		return cmd, false
	}
	dx, dy := target[0]-x, target[1]-y
	move := worldMove(cmd, s, dx, dy, 100, keepAim)
	move.Up = 0
	if s.Ducked {
		move.Up = -200
	}
	probe := move
	probe.Msec = 100
	if !p.ware1GroundMoveClear(s, probe, s.Movers) {
		return cmd, false
	}
	p.World.Command.MoveSource = "city1_street_rejoin"
	p.World.Command.LimitReason = ""
	return move, true
}
