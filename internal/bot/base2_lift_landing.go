package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

func (p *Planner) base2LiftLandingRoute(s quake.Snapshot, ride *elevatorRide, model quake.BSPModel, lift quake.Mover) ([]quake.Waypoint, bool) {
	if s.Map != "base2" || p.campaignDestination != "base3" || s.Teammate != nil || ride.model != 50 ||
		!s.OnGround || s.Health <= 0 || p.Nav == nil || !p.World.Geometry.MovementComplete() {
		return nil, false
	}
	switch ride.stage {
	case "exit", "landing_probe", "landing_unconfirmed":
	default:
		return nil, false
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if x < model.Max[0]+lift.Origin[0]+16 || x > model.Max[0]+lift.Origin[0]+100 ||
		y < model.Min[1]+lift.Origin[1]+16 || y > model.Max[1]+lift.Origin[1]-16 || math.Abs(z-24.125) > 2 ||
		!elevatorHullClear(s.Self, model, lift.Origin) {
		return nil, false
	}
	if _, supported := p.World.Geometry.GroundDrop(s.Self, .5); !supported {
		return nil, false
	}
	// This fixed landing is intermediate. The final changelevel trigger
	// can be far below it, so its height cannot confirm the lift exit.
	route, ok := p.campaignDependencyNavigator(s).Route(s.Self, p.goalPoint)
	if !ok || len(route) == 0 || route[0].Model == ride.model {
		return nil, false
	}
	return route, true
}

// Fighting near the entry can carry the bot back onto the platform to base1.
// Check the stopping tail before it reaches the lift and preserve the shot.
func (p *Planner) avoidBase2ReturnLift(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	if s.Map != "base2" || p.campaignDestination != "base3" || s.Teammate != nil ||
		p.World.Command.MoveSource != "policy" || !s.OnGround || s.Health <= 0 || p.World.Geometry == nil {
		return cmd
	}
	g := p.World.Geometry
	lift, ok := g.Model(44)
	const hullRadius = 16
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	edge := lift.Min[0] - hullRadius
	if !ok || x < edge-96 || x > lift.Max[0] || y < lift.Min[1]-hullRadius || y > lift.Max[1]+hullRadius ||
		z < lift.Min[2] || z > lift.Max[2]+32 {
		return cmd
	}
	probe := cmd
	probe.Msec = max(100, cmd.Msec)
	step := predictCombatGroundStep(s, probe)
	if step == nil || step.Displacement[0] <= 0 {
		return cmd
	}
	end := x + step.Displacement[0]
	next := s
	next.SelfVelocity = step.Velocity
	stop := predictCombatGroundStep(next, probe)
	if stop != nil && step.Velocity[0] > 0 {
		end += stop.NeutralStopDistance * step.Velocity[0] / math.Hypot(step.Velocity[0], step.Velocity[1])
	}
	if end < edge {
		return cmd
	}
	move := cmd
	move.Forward, move.Side, move.Up = 0, 0, min(0, move.Up)
	west := worldMove(move, s, -1, 0, 180, true)
	probe = west
	probe.Msec = max(100, west.Msec)
	if brake := predictCombatGroundStep(s, probe); brake != nil && brake.Displacement[0] < 0 {
		to := s.Self
		to[0] += brake.Displacement[0]
		to[1] += brake.Displacement[1]
		path := g.TracePlayerWithEntities(s.Self, to, s.Ducked, s.Movers, s.CollisionBodies)
		if path.Valid && !path.StartSolid && path.Fraction == 1 &&
			g.GroundMoveHazardStep(p.Nav, s.Self, brake.Displacement[0], brake.Displacement[1], quake.Horizontal(s.Self, to)) == "" {
			move = west
		}
	}
	p.World.Command.MoveLimitReason = "base2_return_lift"
	return move
}

// Stay on the platform while its eastern edge passes under the low ceiling.
// The observed deck can carry the bot even after combat or health interrupts navigation.
func (p *Planner) holdBase2LiftAscent(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g := p.World.Geometry
	if s.Map != "base2" || p.campaignDestination != "base3" || s.Teammate != nil ||
		s.Health <= 0 || !s.OnGround || g == nil {
		return cmd, false
	}
	model, ok := g.Model(50)
	if !ok || s.Self[0] < model.Min[0] || s.Self[0] > model.Max[0] ||
		s.Self[1] < model.Min[1] || s.Self[1] > model.Max[1] {
		return cmd, false
	}
	for _, mover := range s.Movers {
		if mover.Model != 50 || mover.Origin[2] <= model.Origin[2]-190 || mover.Origin[2] >= model.Origin[2]-.125 {
			continue
		}
		if _, grounded := g.MoverFooting(mover, s.Self, 1); !grounded {
			return cmd, false
		}
		cmd.Forward, cmd.Side, cmd.Up = 0, 0, -200
		center := (model.Min[0] + model.Max[0]) / 2
		if s.Self[0] > center+24 {
			move := worldMove(cmd, s, -1, 0, 100, true)
			probe := move
			probe.Msec = max(100, move.Msec)
			if p.ware1GroundMoveClear(s, probe, s.Movers) {
				cmd = move
			}
		}
		return cmd, true
	}
	return cmd, false
}

// The east landing adjoins the outer rim of the lift. Stepping back
// across the rim can carry the player onto the roof of the rising brush.
func (p *Planner) clearBase2LiftRim(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if s.Map != "base2" || p.campaignDestination != "base3" || s.Teammate != nil ||
		!s.OnGround || s.Health <= 0 || p.jump != nil || p.World.Geometry == nil || math.Abs(s.Self[2]-24.125) > 2 {
		return cmd, false
	}
	model, ok := p.World.Geometry.Model(50)
	edge := model.Max[0] + 36
	x, y := s.Self[0], s.Self[1]
	if !ok || x < model.Max[0]-36 || x > edge+48 || y < model.Min[1]+16 || y > model.Max[1]-16 {
		return cmd, false
	}
	observed := false
	for _, mover := range s.Movers {
		observed = observed || mover.Model == 50
	}
	if !observed {
		return cmd, false
	}
	probe := cmd
	probe.Msec = max(100, cmd.Msec)
	step := predictCombatGroundStep(s, probe)
	if step == nil || x >= edge && x+step.Displacement[0] >= edge+8 {
		return cmd, false
	}
	move := worldMove(cmd, s, 1, 0, 180, true)
	move.Up = min(0, move.Up)
	probe = move
	probe.Msec = max(100, move.Msec)
	step = predictCombatGroundStep(s, probe)
	if step == nil || step.Displacement[0] <= 0 || !p.ware1GroundMoveClear(s, probe, s.Movers) {
		return cmd, false
	}
	route := p.World.Route
	if x >= edge && len(route) > 0 && route[0].Model == 50 && route[0].ElevatorPhase == "board" {
		// On the fixed east landing the old boarding reach can pull
		// the bot back to the rim as soon as the guard yields control.
		p.routeKnown = false
		if p.elevator != nil && p.elevator.model == 50 {
			p.elevator = nil
		}
	}
	return move, true
}

// Model 50 rises to the east landing. A generic ground trace can miss its
// moving support, especially after a combat or health goal replaces the ride.
func (p *Planner) leaveBase2Lift(cmd quake.UserCmd) (quake.UserCmd, bool) {
	w := p.World
	s := w.Snapshot
	if s.Map != "base2" || p.campaignDestination != "base3" || w.Campaign == nil ||
		s.Teammate != nil || s.Health <= 0 || !s.OnGround || math.Abs(s.SelfVelocity[2]) > 1 ||
		(w.Goal != "reach_level_exit" && w.Goal != "recover_health") ||
		p.jump != nil || p.button != nil || !w.Geometry.MovementComplete() {
		return cmd, false
	}
	g := w.Geometry
	model, ok := g.Model(50)
	if !ok || s.Self[0] < model.Min[0] || s.Self[0] >= model.Max[0]+16 ||
		s.Self[1] < model.Min[1]+24 || s.Self[1] > model.Max[1]-24 {
		return cmd, false
	}
	var platform *quake.Mover
	for i := range s.Movers {
		if s.Movers[i].Model == 50 && quake.Distance(s.Movers[i].Origin, model.Origin) <= .125 {
			platform = &s.Movers[i]
			break
		}
	}
	if platform == nil {
		return cmd, false
	}
	deck := s.Self
	deck[0] = min(deck[0], model.Max[0]-1)
	if _, ok := g.MoverFooting(*platform, deck, .5); !ok {
		return cmd, false
	}
	dx := model.Max[0] + 44 - s.Self[0]
	move := worldMove(cmd, s, dx, 0, 180, true)
	move.Up = 0
	step := predictCombatGroundStep(s, move)
	if step == nil || step.Displacement[0] < 2 {
		return cmd, false
	}
	to := s.Self
	to[0] += step.Displacement[0]
	to[1] += step.Displacement[1]
	trace := g.TracePlayerWithEntities(s.Self, to, false, s.Movers, s.CollisionBodies)
	if !trace.Valid || trace.StartSolid || trace.Fraction < 1 ||
		!p.elevatorBypassClear(s, *platform, s.Self, to) ||
		g.LaserMoveHazard(s.Self, to) || g.PlayerTouchesHazard(to) {
		return cmd, false
	}
	if elevatorHullClear(to, model, platform.Origin) {
		// Refresh on the next observed frame, from wherever the engine lands.
		p.routeKnown = false
	}
	return move, true
}
