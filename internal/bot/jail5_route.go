package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

func (p *Planner) collectingJail5Key(s quake.Snapshot) bool {
	return s.Map == "jail5" && p.campaignActive(s) && p.campaignDestination == "jail3" &&
		p.World.Campaign != nil && p.World.Campaign.State == "collect_jail5_pyramid_key" &&
		s.OnGround && s.Health > 0 && p.World.Geometry.HasCollision()
}

func (p *Planner) guardJail5ReturnExit(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	if !p.collectingJail5Key(s) {
		return cmd
	}
	exit := p.World.Campaign.Exit
	if exit == nil || exit.Model != 50 || s.Self[0]+32 < exit.Min[0] || s.Self[0]-32 > exit.Max[0] ||
		s.Self[1] > exit.Max[1]+96 || s.Self[2]+32 <= exit.Min[2] || s.Self[2]-24 >= exit.Max[2] {
		return cmd
	}
	step := predictCombatGroundStep(s, cmd)
	if step != nil && (step.Displacement[1] > 1 || s.Self[1]+2*step.Displacement[1] > exit.Max[1]+32) {
		return cmd
	}
	move := worldMove(cmd, s, 0, 1, 200, true)
	move.Up = 0
	probe := move
	probe.Msec = 100
	if p.ware1GroundMoveClear(s, probe, s.Movers) {
		p.World.Command.MoveSource = "jail5_return_exit_egress"
		return move
	}
	return cmd
}

func (p *Planner) jail5EntryDoorStep(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !p.collectingJail5Key(s) || p.World.Goal != "reach_level_exit" || p.jump != nil || p.elevator != nil ||
		math.Abs(x-96) > 40 || y < -510 || y > -393 || z < 22 || z > 34 ||
		y > -432 && z < 28 {
		return cmd
	}
	for _, door := range s.Movers {
		if door.Model != 58 || !door.SolidKnown || door.Solid != 31 || door.Origin != (quake.Vec3{0, 0, -122}) {
			continue
		}
		// The lowered door leaves a sill. Cross it before reversing into
		// the exit vestibule while the policy is firing at the next room.
		move := worldMove(cmd, s, 0, 1, 115, true)
		move.Up = -400
		probe := move
		probe.Msec = 100
		if p.ware1GroundMoveClear(s, probe, s.Movers) || p.ware1StepUpClear(s, probe) {
			p.World.Command.MoveSource = "jail5_entry_door_step"
			p.World.Command.MoveLimitReason = ""
			p.World.Command.LimitReason = ""
			return move
		}
		break
	}
	return cmd
}

func (p *Planner) jail5KeyLiftLandingRoute(s quake.Snapshot, ride *elevatorRide) ([]quake.Waypoint, bool) {
	if !p.collectingJail5Key(s) || ride.model != 53 || p.Nav == nil ||
		math.Abs(s.Self[2]-232.125) > 2 || quake.Horizontal(s.Self, ride.exit) > 80 ||
		(ride.stage != "exit" && ride.stage != "landing_probe" && ride.stage != "landing_unconfirmed") {
		return nil, false
	}
	// The AAS exit samples the platform edge. A supported position on the
	// upper floor is enough to complete the ride if the route proceeds from it.
	if _, ok := p.World.Geometry.GroundDrop(s.Self, .5); !ok || p.Nav.ExactAreaFor(s.Self) <= 0 {
		return nil, false
	}
	route, ok := p.Nav.Route(s.Self, p.goalPoint)
	for _, step := range route {
		if step.Model == ride.model && step.ElevatorPhase == "board" {
			return nil, false
		}
	}
	return route, ok
}

func (p *Planner) jail5ClearLiftDescent(s quake.Snapshot, cmd quake.UserCmd, ride *elevatorRide, model quake.BSPModel, lift quake.Mover) (quake.UserCmd, bool) {
	if !p.collectingJail5Key(s) || ride.model != 53 || (ride.stage != "approach" && ride.stage != "wait_bottom") ||
		math.Abs(s.Self[2]-24.125) > 2 {
		return cmd, false
	}
	edge := model.Min[1] + lift.Origin[1]
	if s.Self[0] < model.Min[0]+lift.Origin[0]-16 || s.Self[0] > model.Max[0]+lift.Origin[0]+16 ||
		s.Self[1] <= edge-18 || s.Self[1] > edge+12 {
		return cmd, false
	}
	// Standing under the leading edge makes the platform reverse before
	// reaching the lower stop. Clear its sweep before waiting to board.
	dy := min(ride.gate[1], edge-22) - s.Self[1]
	move := worldMove(cmd, s, 0, dy, min(140, -dy*10), false)
	move.Up = 0
	probe := move
	probe.Msec = 100
	if !p.ware1GroundMoveClear(s, probe, s.Movers) {
		return cmd, false
	}
	return move, true
}
