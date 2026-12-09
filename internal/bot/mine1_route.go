package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

var mine1OperationsSwitch = quake.Vec3{-1928, -2592, 800.125}

func (p *Planner) mine1BridgeNavigator(s quake.Snapshot) *quake.Navigator {
	for _, mover := range p.campaignDoorMovers(s) {
		if mover.Model == 67 && mover.SolidKnown && mover.Solid == 31 && quake.Distance(mover.Origin, quake.Vec3{}) <= 1 {
			return p.Nav
		}
	}
	if p.mine1BridgeDetour != nil {
		return p.mine1BridgeDetour
	}
	// The stock bridge starts retracted. AAS area 2118 assumes a floor across the shaft.
	const bridgeArea = 2118
	nav := *p.Nav
	nav.Edges = make([][]quake.Edge, len(p.Nav.Edges))
	for from, edges := range p.Nav.Edges {
		if from == bridgeArea {
			continue
		}
		for _, edge := range edges {
			if edge.To != bridgeArea {
				nav.Edges[from] = append(nav.Edges[from], edge)
			}
		}
	}
	p.mine1BridgeDetour = &nav
	return &nav
}

func (p *Planner) mine1OperationsPending(s quake.Snapshot) bool {
	for _, mover := range s.Movers {
		if !mover.SolidKnown {
			continue
		}
		if (mover.Model == 65 && math.Abs(mover.Origin[0]) > 1) ||
			(mover.Model == 63 && mover.Origin[2] >= 100) {
			p.mine1OperationsStarted = true
			break
		}
	}
	return !p.mine1OperationsStarted
}

func (p *Planner) mine1OperationsMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if s.Map != "mine1" || p.World.Campaign == nil || p.World.Campaign.State != "start_mine1_operations" ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 ||
		p.jump != nil || p.elevator != nil || quake.Horizontal(s.Self, mine1OperationsSwitch) > 24 ||
		math.Abs(s.Self[2]-mine1OperationsSwitch[2]) > 4 {
		return cmd, false
	}
	return p.campaignTouchButtonModel(s, cmd, 65, "mine1_operations_switch", true)
}

func (p *Planner) mine1OperationsLiftLanding(s quake.Snapshot, ride *elevatorRide, model quake.BSPModel, lift quake.Mover) ([]quake.Waypoint, bool) {
	if s.Map != "mine1" || ride.model != 21 || p.goalPoint != mine1OperationsSwitch || p.Nav == nil ||
		!s.OnGround || s.Health <= 0 || !p.World.Geometry.MovementComplete() ||
		(ride.stage != "exit" && ride.stage != "landing_probe" && ride.stage != "landing_unconfirmed") ||
		math.Abs(s.Self[2]-720.125) > 2 || s.Self[0] < model.Max[0]+lift.Origin[0]+16 ||
		quake.Horizontal(s.Self, ride.exit) > 90 {
		return nil, false
	}
	if _, supported := p.World.Geometry.GroundDrop(s.Self, 2); !supported {
		return nil, false
	}
	// The lift lands eighty units below the switch. Confirm the intermediate floor and route from it.
	route, ok := p.mine1BridgeNavigator(s).Route(s.Self, p.goalPoint)
	if !ok || len(route) == 0 {
		return nil, false
	}
	for _, waypoint := range route {
		if waypoint.Model == ride.model && waypoint.ElevatorPhase == "board" {
			return nil, false
		}
	}
	return route, true
}

func (p *Planner) mine1EntrySlope(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "mine1" || d == nil || d.State != "start_mine1_operations" ||
		p.World.Goal != "reach_level_exit" || x < -1374 || x > -1310 ||
		y < -2810 || y > -2760 || z < 107 || z > 136 {
		return cmd, false
	}
	// Follow the shallower part of the slope back into the AAS corridor.
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, quake.Vec3{-1380, -2785, 109.125}, "mine1_entry_slope", 100)
}

func (p *Planner) mine1OperationsDetourRamp(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "mine1" || d == nil || d.State != "start_mine1_operations" ||
		p.World.Goal != "reach_level_exit" || p.World.Geometry == nil || !s.OnGround ||
		s.Health <= 0 || p.jump != nil || campaignConfirmedThreat(s) ||
		x < -530 || x > -248 || y < -263 || y > -202 || z < 648 || z > 806 {
		return cmd, false
	}
	// Follow the centre of the descent until it bends south into the next corridor.
	target := quake.Vec3{-379, -252, 725.875}
	switch {
	case x < -420:
		target = quake.Vec3{-415, -218, 743.125}
	case x >= -383:
		target = quake.Vec3{-242, -250, 652}
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "mine1_operations_detour_ramp", 100)
}

func (p *Planner) mine1ExitApproach(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "mine1" || d == nil || d.State != "approach_exit" || d.Exit == nil || d.Exit.Model != 57 ||
		p.World.Goal != "reach_level_exit" || p.World.Geometry == nil || !s.OnGround ||
		s.Health <= 0 || p.jump != nil || campaignConfirmedThreat(s) || z < -154 || z > -124 {
		return cmd, false
	}
	if x >= -980 && x <= -932 && y >= 349 && y < 407 {
		// Stay on the inside of the borehole ledge before walking onto its lower floor.
		return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, quake.Vec3{-950, 414, -151.875}, "mine1_exit_ledge", 90)
	}
	if x < d.Exit.Min[0]+16 || x > d.Exit.Max[0]-16 || y < 545 || y > d.Exit.Max[1]+12 {
		return cmd, false
	}
	// The native changelevel trigger accepts a north-facing player.
	cmd.Yaw = quake.YawTo(s.Self, quake.Vec3{x, y + 1, z}, s.DeltaAngles[1])
	const source = "mine1_exit_contact"
	if y >= d.Exit.Min[1]+2 {
		cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
		p.World.Command = CommandDecision{MoveSource: source, AimSource: "route"}
		return cmd, true
	}
	move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, quake.Vec3{d.Exit.Center[0], d.Exit.Center[1], -151.875}, source, 95)
	if ok {
		p.World.Command.AimSource = "route"
	}
	return move, ok
}

func (p *Planner) mine1ConveyorDescent(s quake.Snapshot, cmd quake.UserCmd, target quake.Vec3) (quake.UserCmd, bool) {
	if s.Map != "mine1" || p.campaignDestination != "mine2" || p.World.Goal != "reach_level_exit" ||
		!s.OnGround || s.Ducked || s.Health <= 0 || !p.World.Geometry.MovementComplete() ||
		math.Abs(s.Self[1]+1560) > 24 || math.Abs(target[1]+1560) > 24 ||
		target[0] >= s.Self[0] || target[2] >= s.Self[2] || len(p.World.Route) == 0 {
		return cmd, false
	}
	wp := p.World.Route[0]
	if wp.Kind != 2 || wp.ToArea != 3435 && wp.ToArea != 3433 {
		return cmd, false
	}
	decision := p.World.Command
	move, _ := p.bunk1SupportedRouteMoveAtSpeed(s, cmd, target, "mine1_conveyor_descent", cmd.Buttons&1 != 0, 120)
	if move.Forward == 0 && move.Side == 0 {
		p.World.Command = decision
		return cmd, false
	}
	return move, true
}

func (p *Planner) guardMine1ReturnExit(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	g := p.World.Geometry
	if s.Map != "mine1" || p.campaignDestination != "mine2" || p.campaignUnitTrip != nil ||
		!g.HasCollision() || !s.OnGround || s.Health <= 0 || s.Self[1] > -3050 {
		return cmd
	}
	for _, exit := range g.Exits() {
		if exit.Destination != "mintro$end" || s.Self[1] > exit.Max[1]+72 ||
			s.Self[0]+32 < exit.Min[0] || s.Self[0]-32 > exit.Max[0] ||
			s.Self[2]+32 <= exit.Min[2] || s.Self[2]-24 >= exit.Max[2] {
			continue
		}
		probe := cmd
		probe.Up = 0
		if step := predictCombatGroundStep(s, probe); step != nil && step.Displacement[1] >= 0 {
			return cmd
		}
		// Pass west of the return trigger while keeping the hull on the
		// ramp. Prefer stepping back uphill if the lane is occupied.
		for _, direction := range [][2]float64{{-1, .2}, {0, 1}} {
			move := worldMove(probe, s, direction[0], direction[1], 120, true)
			step := predictCombatGroundStep(s, move)
			if step == nil {
				continue
			}
			velocity := step.Velocity
			velocity[2] = -80
			next, clear := p.bunk1SupportedRouteStep(s.Self, velocity, s.Movers, s.CollisionBodies)
			if clear && next[1] >= s.Self[1] {
				p.World.Command.MoveSource = "mine1_return_exit_egress"
				return move
			}
		}
		break
	}
	return cmd
}
