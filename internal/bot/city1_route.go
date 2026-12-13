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
		p.jump != nil || p.elevator != nil || p.button != nil || math.Abs(z-328.125) > 2 {
		return cmd, false
	}
	var target quake.Vec3
	ducked := s.Ducked
	switch {
	case x >= -405 && x <= -350 && y >= -2410 && y <= -2300:
		if len(p.World.Route) > 0 && p.World.Route[0].Position[1] < y-64 && p.Nav.ExactAreaFor(s.Self) > 0 {
			// The upper plate is reached by the south stairs.
			return cmd, false
		}
		// The north end of the strip joins the westbound street.
		target = quake.Vec3{-396, -2294, 328.125}
	case x >= -560 && x <= -490 && y >= -2768 && y <= -2732 && p.Nav.ExactAreaFor(s.Self) <= 0:
		// A retreat can leave the player against the angled south wall,
		// outside the AAS. Move away from the wall before turning west.
		target = quake.Vec3{x, -2700, z}
		ducked = true
	default:
		return cmd, false
	}
	if _, ok := p.Nav.Route(target, p.goalPoint); !ok {
		return cmd, false
	}
	trace := g.TracePlayerWithEntities(s.Self, target, ducked, s.Movers, s.CollisionBodies)
	if !trace.Valid || trace.StartSolid || trace.Fraction < 1 ||
		g.LaserMoveHazard(s.Self, target) || g.PlayerTouchesHazard(target) {
		return cmd, false
	}
	dx, dy := target[0]-x, target[1]-y
	move := worldMove(cmd, s, dx, dy, 100, keepAim)
	move.Up = 0
	if ducked {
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

func (p *Planner) city1LeaveTrapLedge(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if p.jump != nil && p.jump.city1TrapLedge {
		cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
		return p.jumpCommand(cmd)
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "city1" || p.campaignDestination != "city2" || p.World.Goal != "reach_level_exit" ||
		p.Nav == nil || !p.World.Geometry.HasCollision() || !s.OnGround || s.Health <= 0 || !p.hasGoal ||
		p.jump != nil || p.elevator != nil || p.button != nil ||
		x < -1198 || x > -1008 || y < -1875 || y > -1838 || math.Abs(z-84.125) > 2 {
		return cmd, false
	}
	// The north shelf remains solid after the trap opens. Walk west along
	// it, then jump back onto the raised street beyond the trap.
	if x <= -1150 {
		if math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1]) > 75 || s.Ducked {
			cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
			p.World.Command.MoveSource = "city1_trap_ledge_align"
			return cmd, true
		}
		landing := quake.Waypoint{Position: quake.Vec3{-1232, y, 120}}
		if p.planJumpAlongRoute(40, []quake.Waypoint{landing}, p.goalPoint, 0, 20) {
			p.jump.city1TrapLedge = true
			move, active := p.jumpCommand(cmd)
			p.World.Command.MoveSource = "city1_trap_ledge_jump"
			return move, active
		}
	}
	move := worldMove(cmd, s, -1, 0, 115, true)
	move.Up = 0
	probe := move
	probe.Msec = max(100, move.Msec)
	if !p.ware1GroundMoveClear(s, probe, p.campaignDoorMovers(s)) {
		return cmd, false
	}
	p.World.Command.MoveSource = "city1_trap_ledge_walk"
	return move, true
}
