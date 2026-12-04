package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

var (
	bunk1PoolLiftStand = quake.Vec3{-64, 610, 88.125}
	bunk1PoolLiftDock  = quake.Vec3{64, 602, 88.125}
)

func (p *Planner) bunk1PoolButtonCombatCommand(cmd quake.UserCmd) (quake.UserCmd, bool) {
	s, d := p.World.Snapshot, p.campaignDependency
	if s.Map != "bunk1" || !bunk1ReturnEnabled() || d == nil {
		return cmd, false
	}
	source := "bunk1_pool_release_button"
	switch {
	case d.DoorModel == 107 && d.Activation.Trigger.Model == 106:
	case d.DoorModel == 79 && d.Activation.Trigger.Model == 80:
		source = "bunk1_pool_lift_button"
	default:
		return cmd, false
	}
	move, ok := p.campaignDependencyButtonCommand(cmd)
	if ok {
		p.World.Command.MoveSource = source
	}
	return move, ok
}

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
		x < -845 || x > 180 || y < 275 || y > 510 || math.Abs(z-296.125) > 2 {
		return cmd, false
	}
	next := route[0]
	if next.Kind != 2 {
		return cmd, false
	}
	switch next.ToArea {
	case 2141, 2149, 2163, 2170, 2173, 2206, 2208:
		if x < -238 {
			return cmd, false
		}
	case 2222, 2556, 2566:
	default:
		return cmd, false
	}
	const source = "bunk1_pool_lift_landing"
	if next.ToArea == 2163 && x >= -112 && x <= -26 && y >= 340 && y <= 402 {
		if move, ok := p.bunk1PoolGalleryBypass(s, cmd, next.Position); ok {
			return move, true
		}
	}
	if next.ToArea == 2141 && y >= 450 {
		for _, enemy := range s.Enemies {
			if enemy.Class != "monster_berserk" || enemy.ClearShot == nil || !*enemy.ClearShot ||
				math.Abs(enemy.Origin[2]-z) > 24 || quake.Horizontal(s.Self, enemy.Origin) > 112 ||
				quake.Horizontal(next.Position, enemy.Origin) >= quake.Horizontal(s.Self, enemy.Origin)-4 {
				continue
			}
			if move, ok := p.supportedMeleeRetreat(s, cmd, enemy, 240, "bunk1_pool_lift_landing_retreat"); ok {
				return move, true
			}
			// There is no supported retreat. Keep fighting without closing on the berserk.
			p.World.Command.MoveSource = source
			p.World.Command.MoveLimitReason = "landing_melee_in_route"
			cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
			return cmd, true
		}
	}
	speed := 110.0
	if next.ToArea >= 2170 && x < -110 {
		speed = 180
	}
	target := next.Position
	if (next.ToArea == 2222 && x <= -212) || next.ToArea == 2556 {
		// Once on the gallery, follow its center instead of backtracking
		// to the entrance waypoint while the route refreshes.
		target = quake.Vec3{max(-817, x-64), 384, z}
	}
	if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, source, speed); ok {
		if next.ToArea == 2222 || next.ToArea == 2556 || next.ToArea == 2566 {
			return p.checkedCombatLedgeMove(s, move, true, "bunk1_upper_gallery_brake"), true
		}
		return move, true
	}
	if next.ToArea != 2141 || y < 470 {
		return cmd, false
	}
	// If the westbound corridor is occupied, stay clear of the shaft while firing.
	if move, ok := p.bunk1SupportedCombatMove(s, cmd, quake.Vec3{x, 474, z}, source); ok {
		return move, true
	}
	p.World.Command.MoveSource = source
	p.World.Command.MoveLimitReason = "landing_route_occupied"
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	return cmd, true
}

// The inner part of the west gallery has room to pass a blocking actor.
func (p *Planner) bunk1PoolGalleryBypass(s quake.Snapshot, cmd quake.UserCmd, goal quake.Vec3) (quake.UserCmd, bool) {
	g := p.World.Geometry
	movers := p.campaignDoorMovers(s)
	clear := func(from, to quake.Vec3, bodies []quake.Object) bool {
		trace := g.TracePlayerWithEntities(from, to, false, movers, bodies)
		return trace.Valid && !trace.StartSolid && trace.Fraction >= 1
	}
	goal[2] = s.Self[2]
	// Only bypass a live obstruction on an otherwise walkable route.
	if !clear(s.Self, goal, nil) || clear(s.Self, goal, s.CollisionBodies) {
		return cmd, false
	}
	side := quake.Vec3{s.Self[0], 350, s.Self[2]}
	west := quake.Vec3{goal[0], side[1], side[2]}
	if !clear(s.Self, side, s.CollisionBodies) || !clear(side, west, s.CollisionBodies) {
		return cmd, false
	}
	if _, supported := g.GroundDrop(west, .5); !supported {
		return cmd, false
	}
	target := side
	if math.Abs(s.Self[1]-side[1]) <= 4 {
		target = west
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "bunk1_pool_gallery_bypass", 190)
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

func (p *Planner) bunk1PoolLiftCommand(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	d := p.campaignDependency
	if s.Map != "bunk1" || !bunk1ReturnEnabled() || d == nil || d.DoorModel != 79 || !d.ButtonMoved ||
		p.World.Goal != "reach_level_exit" || p.World.Geometry == nil {
		return cmd, false
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	dockApproach := s.OnGround && x >= 8 && x <= 124 && y >= 508 && y <= 634 && math.Abs(z-bunk1PoolLiftDock[2]) <= 4
	if !d.LiftBoarding && !d.LiftBoarded && !dockApproach && quake.Distance(s.Self, bunk1PoolLiftDock) > 12 {
		return cmd, false
	}

	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	wait := func(reason string) (quake.UserCmd, bool) {
		if keepAim {
			p.World.Command.MoveSource = "elevator"
			p.World.Command.MoveLimitReason = reason
		} else {
			p.World.Command = CommandDecision{MoveSource: "elevator", AimSource: "none", LimitReason: reason}
		}
		return cmd, true
	}
	moveTo := func(target quake.Vec3, reason string, speed float64) (quake.UserCmd, bool) {
		if keepAim {
			if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, reason, speed); ok {
				return move, true
			}
			return wait(reason)
		}
		return p.bunk1SupportedRouteMoveAtSpeed(s, cmd, target, reason, false, speed)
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
			if bypass, ok := p.bunk1PoolLiftExitBypass(s, top); ok {
				return moveTo(bypass, "bunk1_pool_lift_exit_bypass", 180)
			}
			return moveTo(top, "bunk1_pool_lift_exit", 110)
		}
		if lift.Origin[2] > -198 {
			if dockApproach && quake.Horizontal(s.Self, bunk1PoolLiftDock) > 6 {
				return moveTo(bunk1PoolLiftDock, "bunk1_pool_lift_wait_on_dock", 195)
			}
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
		return moveTo(center, "bunk1_pool_lift_board", 110)
	}
	return wait("bunk1_pool_lift_unobserved")
}

// Check both legs before sidestepping a monster blocking the upper landing.
func (p *Planner) bunk1PoolLiftExitBypass(s quake.Snapshot, landing quake.Vec3) (quake.Vec3, bool) {
	if len(s.CollisionBodies) == 0 || math.Abs(s.Self[2]-landing[2]) > 4 || s.Self[1] > 574 {
		return quake.Vec3{}, false
	}
	g := p.World.Geometry
	movers := p.campaignDoorMovers(s)
	clear := func(from, to quake.Vec3) bool {
		trace := g.TracePlayerWithEntities(from, to, false, movers, s.CollisionBodies)
		return trace.Valid && !trace.StartSolid && trace.Fraction >= 1
	}
	if clear(s.Self, landing) {
		return quake.Vec3{}, false
	}
	bestDistance := math.Inf(1)
	var best quake.Vec3
	for _, x := range []float64{s.Self[0], 24, 104} {
		side := quake.Vec3{x, s.Self[1], s.Self[2]}
		exit := quake.Vec3{x, landing[1], landing[2]}
		distance := math.Abs(x - s.Self[0])
		if distance >= bestDistance || !clear(s.Self, side) || !clear(side, exit) {
			continue
		}
		if _, supported := g.GroundDrop(exit, 2); !supported {
			continue
		}
		bestDistance, best = distance, side
		if distance <= 2 {
			best = exit
		}
	}
	return best, !math.IsInf(bestDistance, 1)
}
