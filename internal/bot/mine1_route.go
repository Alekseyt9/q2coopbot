package bot

import (
	"math"
	"q2coopbot/internal/quake"
)

var mine1OperationsSwitch = quake.Vec3{-1928, -2592, 800.125}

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
