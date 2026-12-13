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

// The AAS walk edge runs down the centre of a pair of trap doors.
// The upright north leaf provides a narrow shelf. Observe its full
// rotation before using it, then rejoin the street on the far side.
func (p *Planner) city1StreetCrossing(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	g := p.World.Geometry
	if !p.Campaign || s.Map != "city1" || p.campaignDestination != "city2" ||
		!p.palace.StreetGateEnabled || !g.MovementComplete() || s.Health <= 0 || !s.OnGround ||
		s.Teammate != nil || cmd.Msec != 100 || p.jump != nil || p.elevator != nil || p.button != nil {
		return cmd
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if x < -1254 || x > -811 || y < -2010 || y > -1825 || z < 83 || z > 114 {
		return cmd
	}
	upright := false
	for _, m := range s.Movers {
		if m.Model == 83 && m.SolidKnown && m.Solid == 31 && m.Angles[2] == 90 && m.Origin == (quake.Vec3{-964, -1840, 72}) {
			upright = true
		}
	}
	var goal quake.Vec3
	switch {
	case x >= -1002:
		goal = quake.Vec3{-913, -1855, 104.125}
		if math.Abs(y+1855) < 10 && upright && math.Abs(s.SelfVelocity[1]) < 88 {
			goal = quake.Vec3{-1050, -1855, 84.125}
		}
	case x < -1200 && z > 100:
		goal = quake.Vec3{-1233, -1920, 104.125}
		if math.Abs(y+1920) < 12 {
			goal = quake.Vec3{-1310, -1920, 104.125}
		}
	case upright && x > -1150 && math.Abs(y+1855) < 18:
		// Side steps during combat can push the player off the narrow
		// support. Finish crossing it while keeping control of the view.
		goal = quake.Vec3{-1165, -1855, 84.125}
	default:
		return cmd
	}
	move := cmd
	move.Forward, move.Side, move.Up = 0, 0, 0
	if s.PMTime > 0 && s.PMFlags&16 != 0 && x > -930 {
		p.World.Command.MoveSource = "city1_street_landing"
		return move
	}
	dist := quake.Horizontal(s.Self, goal)
	if dist > 2 {
		move = worldMove(move, s, goal[0]-x, goal[1]-y, math.Min(145, dist*6), true)
	}
	probe := s
	if upright && z == 84 && x < -1000 && math.Abs(y+1855) < 18 {
		// The upright leaf can report the hull exactly on its plane.
		// Raise only the collision probe by one network coordinate unit.
		probe.Self[2] += .125
	}
	f, why := g.ForecastDryMove(nil, probe, move)
	if why != "" {
		return cmd
	}
	below := f.Position
	below[2] -= 32
	floor := g.TracePlayerWithEntities(f.Position, below, false, s.Movers, nil)
	if !floor.Valid || floor.StartSolid || floor.Fraction >= 1 || floor.Normal[2] < .7 ||
		g.PlayerTouchesHazard(f.Position) || g.LaserMoveHazard(s.Self, f.Position) {
		move.Forward, move.Side = 0, 0
	}
	p.World.Command.MoveSource = "city1_trap_approach"
	p.World.Command.MovePoint = &goal
	p.World.Command.MoveLimitReason = ""
	return move
}
