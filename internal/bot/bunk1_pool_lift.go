package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

var (
	bunk1PoolLiftStand = quake.Vec3{-64, 610, 88.125}
	bunk1PoolLiftDock  = quake.Vec3{64, 602, 88.125}
)

// On this intermediate lift the pool objective is several floors below
// the landing. Confirm the local exit and an onward route instead.
func (p *Planner) bunk1PoolApproachLiftLandingRoute(s quake.Snapshot, ride *elevatorRide, lift quake.Mover) ([]quake.Waypoint, bool) {
	if s.Map != "bunk1" || !p.bunk1LavaBridgeCrossed || p.bunk1PoolLiftLanded || ride.model != 45 ||
		!s.OnGround || s.Health <= 0 || p.Nav == nil || p.World.Geometry == nil ||
		(ride.stage != "exit" && ride.stage != "landing_probe" && ride.stage != "landing_unconfirmed") ||
		math.Abs(s.Self[2]-ride.exit[2]) > 8 || quake.Horizontal(s.Self, ride.exit) > 64 ||
		!p.World.Geometry.MoverHullClear(lift, s.Self, s.Self) || p.Nav.ExactAreaFor(s.Self) <= 0 {
		return nil, false
	}
	if _, ok := p.World.Geometry.GroundDrop(s.Self, .5); !ok {
		return nil, false
	}
	route, ok := p.campaignDependencyNavigator(s).Route(s.Self, p.goalPoint)
	for _, step := range route {
		if step.Model == ride.model && step.ElevatorPhase == "board" {
			return nil, false
		}
	}
	return route, ok
}

// Leave the lift landing along the upper corridor while keeping the
// combat policy's aim and attack. Retreating toward the lift exposes a drop.
func (p *Planner) bunk1PoolLiftLandingCombatMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	route := p.World.Route
	if !p.bunk1PoolLiftLanded || s.Map != "bunk1" || p.World.Goal != "reach_level_exit" || p.jump != nil ||
		!s.OnGround || s.Health <= 0 || !p.World.Geometry.MovementComplete() || len(route) == 0 ||
		x < -118 || x > 82 || y < 275 || y > 510 || math.Abs(z-296.125) > 2 {
		return cmd, false
	}
	next := route[0]
	if next.Kind != 2 || (next.ToArea != 2141 && next.ToArea != 2149 && next.ToArea != 2163 && next.ToArea != 2170) {
		return cmd, false
	}
	return p.bunk1SupportedCombatMove(s, cmd, next.Position, "bunk1_pool_lift_landing")
}

// The gallery west of the lift borders a deep shaft. Keep enough floor
// ahead to stop while engaging monsters on the levels below.
func (p *Planner) bunk1UpperGalleryBrake(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !p.bunk1PoolLiftLanded || s.Map != "bunk1" || !s.OnGround || s.Health <= 0 ||
		p.jump != nil || p.elevator != nil || !p.World.Geometry.MovementComplete() ||
		x < -528 || x > -290 || y < 270 || y > 410 || z < 294 || z > 306 {
		return cmd
	}
	cmd.Up = min(cmd.Up, 0)
	return p.checkedCombatLedgeMove(s, cmd, true, "bunk1_upper_gallery_brake")
}

func (p *Planner) bunk1PoolLiftCommand(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.campaignDependency
	if s.Map != "bunk1" || !bunk1ReturnEnabled() || d == nil || d.DoorModel != 79 || !d.ButtonMoved ||
		p.World.Goal != "reach_level_exit" || p.World.Geometry == nil {
		return cmd, false
	}
	if !d.LiftBoarding && !d.LiftBoarded && quake.Distance(s.Self, bunk1PoolLiftDock) > 12 {
		return cmd, false
	}

	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	wait := func(reason string) (quake.UserCmd, bool) {
		p.World.Command = CommandDecision{MoveSource: "elevator", AimSource: "none", LimitReason: reason}
		return cmd, true
	}
	for _, lift := range s.Movers {
		if lift.Model != 79 {
			continue
		}
		if d.LiftBoarded {
			if lift.Origin[2] < -1 || !s.OnGround {
				return wait("bunk1_pool_lift_ride")
			}
			top := quake.Vec3{64, 492, 296.125}
			if s.Self[1] < 502 && math.Abs(s.Self[2]-top[2]) < 4 {
				p.bunk1PoolLiftLanded = true
				p.campaignDependency = nil
				p.routeKnown = false
				return wait("bunk1_pool_lift_landed")
			}
			return p.bunk1SupportedRouteMove(s, cmd, top, "bunk1_pool_lift_exit")
		}
		if lift.Origin[2] > -198 {
			return wait("bunk1_pool_lift_wait_bottom")
		}
		center := quake.Vec3{64, 548, 296.125 + lift.Origin[2]}
		if s.OnGround && quake.Horizontal(s.Self, center) <= 12 {
			if drop, ok := p.World.Geometry.MoverFooting(lift, s.Self, 4); ok && drop <= 4 {
				d.LiftBoarded = true
				return wait("bunk1_pool_lift_boarded")
			}
		}
		d.LiftBoarding = true
		return p.bunk1SupportedRouteMove(s, cmd, center, "bunk1_pool_lift_board")
	}
	return wait("bunk1_pool_lift_unobserved")
}
