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

func (p *Planner) rearmBunk1PoolLift(s quake.Snapshot, d *CampaignDependency) bool {
	if d.LiftBoarded || !s.OnGround || math.Abs(s.Self[2]-bunk1PoolLiftDock[2]) > 4 ||
		d.buttonMovedAt <= 0 || s.Frame-d.buttonMovedAt < 120 {
		return false
	}
	liftUp, buttonReady := false, false
	for _, mover := range s.Movers {
		switch mover.Model {
		case 79:
			liftUp = math.Abs(mover.Origin[2]) <= 1
		case 80:
			buttonReady = quake.Distance(mover.Origin, d.Activation.Trigger.Origin) <= 1
		}
	}
	if !liftUp || !buttonReady {
		return false
	}
	// Healing or combat can outlast the door's boarding window. Reuse
	// the observed button only when both movers have returned to rest.
	d.ButtonMoved, d.LiftBoarding = false, false
	d.buttonMovedAt, d.started = 0, s.Frame
	p.button = nil
	p.routeKnown = false
	return true
}

func (p *Planner) bunk1PoolApproachLiftWait(s quake.Snapshot, cmd quake.UserCmd, model quake.BSPModel, lift quake.Mover) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	edge := model.Min[1] + lift.Origin[1]
	if s.Map != "bunk1" || !p.bunk1LavaBridgeCrossed || lift.Model != 45 || !s.OnGround || s.Health <= 0 ||
		p.World.Goal != "reach_level_exit" || !p.World.Geometry.MovementComplete() || math.Abs(z+103.875) > 8 ||
		x < model.Min[0]+lift.Origin[0]-12 || x > model.Max[0]+lift.Origin[0]+12 || y < edge-36 || y > edge+12 {
		return cmd, false
	}

	// Keep the full player hull outside the shaft until the untargeted
	// platform returns. Waiting at the rim can obstruct its descent.
	waitY := edge - 25
	if y <= waitY+2 {
		cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
		p.World.Command.LimitReason = "bunk1_pool_approach_lift_wait"
		return cmd, true
	}
	known := p.routeKnown
	move, ok := p.bunk1SupportedRouteMove(s, cmd, quake.Vec3{x, waitY, z}, "bunk1_pool_approach_lift_clear")
	p.routeKnown = known
	return move, ok
}

// On this intermediate lift the pool objective is several floors below
// the landing. Confirm the local exit and an onward route instead.
func (p *Planner) bunk1PoolApproachLiftLandingRoute(s quake.Snapshot, ride *elevatorRide, lift quake.Mover) ([]quake.Waypoint, bool) {
	resumePoolApproach := !p.bunk1LavaBridgeCrossed && p.campaignActive(s) && p.campaignDestination == "ware1" && bunk1ReturnEnabled()
	if s.Map != "bunk1" || (!p.bunk1LavaBridgeCrossed && !resumePoolApproach) || p.bunk1PoolLiftLanded || ride.model != 45 ||
		!s.OnGround || s.Health <= 0 || p.Nav == nil || p.World.Geometry == nil ||
		(ride.stage != "exit" && ride.stage != "landing_probe" && ride.stage != "landing_unconfirmed") ||
		math.Abs(s.Self[2]-ride.exit[2]) > 8 || quake.Horizontal(s.Self, ride.exit) > 96 ||
		!p.World.Geometry.MoverHullClear(lift, s.Self, s.Self) || p.Nav.ExactAreaFor(s.Self) <= 0 {
		return nil, false
	}
	if _, ok := p.World.Geometry.GroundDrop(s.Self, .5); !ok {
		return nil, false
	}
	goal := p.goalPoint
	if resumePoolApproach {
		goal = bunk1PoolButtonStand
	}
	route, ok := p.campaignDependencyNavigator(s).Route(s.Self, goal)
	for _, step := range route {
		if step.Model == ride.model && step.ElevatorPhase == "board" {
			return nil, false
		}
	}
	if ok && resumePoolApproach {
		// The upper landing has its own supported route to the pool.
		// Re-establish the objective after a respawn via this native lift.
		p.bunk1LavaBridgeCrossed = true
		p.goalPoint = goal
		p.routeKnown = false
	}
	return route, ok
}

// The upper landing's AAS jump endpoint hangs over the edge. Step back
// onto the deck from its narrow lip and aim at the supported west shelf.
func (p *Planner) bunk1PoolApproachLedgeJump(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	landing := quake.Vec3{-1672, 2324, 408.125}
	if keepAim && s.Map == "bunk1" && p.jump != nil && quake.Distance(p.jump.landing, landing) <= 1 {
		return p.bunk1PoolApproachJumpWithAim(s, cmd)
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "bunk1" || !p.bunk1LavaBridgeCrossed || p.bunk1PoolButtonPressed || p.World.Goal != "reach_level_exit" ||
		p.jump != nil || p.elevator != nil || p.button != nil || !s.OnGround || s.Health <= 0 ||
		p.Nav == nil || !p.World.Geometry.MovementComplete() || math.Abs(z-408.125) > 2 {
		return cmd, false
	}
	onWestShelf := x >= -1700 && x <= -1631 && y >= 2285 && y <= 2340
	onEastDeck := x >= -1565 && x <= -1525 && y >= 2338 && y <= 2412
	if !onWestShelf && !onEastDeck {
		return cmd, false
	}
	if keepAim {
		for _, enemy := range s.Enemies {
			if enemy.ClearShot != nil && *enemy.ClearShot && math.Abs(enemy.Origin[2]-z) < 48 &&
				quake.Horizontal(s.Self, enemy.Origin) < 176 {
				return cmd, false
			}
		}
	}
	if onWestShelf {
		route := p.World.Route
		if len(route) == 0 || route[0].ToArea != 889 || route[0].Kind != 2 {
			return cmd, false
		}
		if keepAim {
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, route[0].Position, "bunk1_pool_descent_approach", 100)
		}
		return p.bunk1SupportedRouteMoveAtSpeed(s, cmd, route[0].Position, "bunk1_pool_descent_approach", false, 100)
	} else if x < -1548 {
		target := quake.Vec3{-1538, y, z}
		if _, ok := p.Nav.Route(target, bunk1PoolButtonStand); ok {
			if keepAim {
				return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "bunk1_pool_approach_ledge", 130)
			}
			return p.bunk1SupportedRouteMoveAtSpeed(s, cmd, target, "bunk1_pool_approach_ledge", keepAim, 130)
		}
		return cmd, false
	} else if !p.planJumpAlongRoute(16, []quake.Waypoint{{Position: landing}}, bunk1PoolButtonStand, 48, 40) {
		return cmd, false
	}
	if !keepAim {
		return p.jumpCommand(cmd)
	}
	return p.bunk1PoolApproachJumpWithAim(s, cmd)
}

// The foot of the ramp has a disconnected AAS area. Follow the
// supported incline only when it rejoins the route to the pool.
func (p *Planner) bunk1PoolApproachRampRejoin(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "bunk1" || !p.campaignActive(s) || p.campaignDestination != "ware1" || !bunk1ReturnEnabled() ||
		p.bunk1PoolButtonPressed || p.World.Goal != "reach_level_exit" ||
		p.World.Navigation != "unreachable" || !s.OnGround || s.Health <= 0 || p.jump != nil ||
		p.elevator != nil || p.Nav == nil || !p.World.Geometry.MovementComplete() ||
		x < -1665 || x > -1548 || y < 2250 || y > 2350 || z < 72 || z > 90 {
		return cmd, false
	}
	movers := p.campaignDoorMovers(s)
	const speed = 220.0
	at := s.Self
	for range 6 {
		next, ok := p.bunk1SupportedRouteStep(at, quake.Vec3{speed, 0, -80}, movers, s.CollisionBodies)
		if !ok {
			return cmd, false
		}
		at = next
		at[2] += .01
		if _, ok := p.Nav.Route(at, bunk1PoolButtonStand); ok {
			const source = "bunk1_pool_approach_ramp_rejoin"
			p.bunk1LavaBridgeCrossed = true
			p.goalPoint = bunk1PoolButtonStand
			p.routeKnown = false
			if keepAim {
				return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, at, source, speed)
			}
			return p.bunk1SupportedRouteMoveAtSpeed(s, cmd, at, source, false, speed)
		}
	}
	return cmd, false
}

func (p *Planner) bunk1PoolApproachJumpWithAim(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	decision := p.World.Command
	move, ok := p.jumpCommand(quake.UserCmd{Msec: cmd.Msec})
	motion := p.World.Command
	p.World.Command = decision
	if !ok {
		return cmd, false
	}
	p.World.Command.MoveSource = motion.MoveSource
	p.World.Command.Skill = motion.Skill
	p.World.Command.MoveLimitReason = motion.LimitReason
	return copyRouteMovement(cmd, move, s), true
}

func (p *Planner) bunk1PoolHealthShelfRejoin(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	g := p.World.Geometry
	if s.Map != "bunk1" || !p.bunk1PoolGateReady() || !s.OnGround || s.Health <= 0 ||
		p.jump != nil || p.elevator != nil || !g.MovementComplete() {
		return cmd
	}
	if !p.bunk1PoolLiftLanded && x >= 138 && x <= 184 && y >= 548 && y <= 585 && math.Abs(z-296.125) <= 2 {
		// The shelf stair rejoins the fixed upper floor east of the lift.
		// It is also a valid arrival after combat carried the bot off the deck.
		if _, supported := g.GroundDrop(s.Self, 2); supported {
			p.bunk1PoolLiftLanded = true
			p.routeKnown = false
			if p.campaignDependency != nil && p.campaignDependency.DoorModel == 79 {
				p.campaignDependency = nil
			}
		}
		return cmd
	}
	upperKit := p.World.Goal == "recover_health" && p.goalPoint[1] < 540 && math.Abs(p.goalPoint[2]-296.125) <= 2
	if (p.World.Goal != "reach_level_exit" && !upperKit) ||
		x < 70 || x > 184 || y < 585 || y > 826 || math.Abs(z-280.125) > 2 {
		return cmd
	}
	// Walking south from the west half of the kit shelf goes into
	// the shaft. Align on the east strip and follow it to the stair.
	target := quake.Vec3{156, y, z}
	if x >= 138 && x <= 174 {
		target[1] = 580
	}
	if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "bunk1_pool_health_shelf_rejoin", 135); ok {
		return p.checkedCombatLedgeMove(s, move, true, "bunk1_pool_health_shelf_brake")
	}
	return p.checkedCombatLedgeMove(s, cmd, true, "bunk1_pool_health_shelf_brake")
}

// Leave the lift landing along the upper corridor while keeping the
// combat policy's aim and attack. Retreating toward the lift exposes a drop.
func (p *Planner) bunk1PoolLiftLandingCombatMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	route := p.World.Route
	upperKit := p.World.Goal == "recover_health" && p.goalPoint[1] < 540 && math.Abs(p.goalPoint[2]-296.125) <= 2
	if !p.bunk1PoolLiftLanded || s.Map != "bunk1" || (p.World.Goal != "reach_level_exit" && !upperKit) || p.jump != nil ||
		!s.OnGround || s.Health <= 0 || !p.World.Geometry.MovementComplete() || len(route) == 0 ||
		x < -845 || x > 180 || y < 142 || y > 510 || math.Abs(z-296.125) > 2 {
		return cmd, false
	}
	next := route[0]
	southArm := next.ToArea == 2151 || next.ToArea == 3277
	if next.Kind != 2 || (y < 275 && !southArm) {
		return cmd, false
	}
	switch next.ToArea {
	case 2151, 3277:
		// Rejoin the gallery from the southern arm after a combat retreat.
		if x < -46 || x > 118 || y >= 275 {
			return cmd, false
		}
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
	for _, enemy := range s.Enemies {
		if enemy.Class != "monster_berserk" || enemy.ClearShot == nil || !*enemy.ClearShot ||
			math.Abs(enemy.Origin[2]-z) > 24 || quake.Horizontal(s.Self, enemy.Origin) > 154 ||
			quake.Horizontal(target, enemy.Origin) >= quake.Horizontal(s.Self, enemy.Origin)-4 {
			continue
		}
		if move, ok := p.supportedMeleeRetreat(s, cmd, enemy, 240, "bunk1_pool_lift_landing_retreat"); ok {
			return p.checkedCombatLedgeMove(s, move, true, "bunk1_upper_gallery_brake"), true
		}
		p.World.Command.MoveSource = source
		p.World.Command.MoveLimitReason = "landing_melee_in_route"
		cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
		return cmd, true
	}
	if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, source, speed); ok {
		if upperKit || southArm || next.ToArea == 2222 || next.ToArea == 2556 || next.ToArea == 2566 {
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
func (p *Planner) bunk1UpperGalleryBrake(s quake.Snapshot, cmd quake.UserCmd, directCombat bool) quake.UserCmd {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "bunk1" || !s.OnGround || s.Health <= 0 ||
		p.jump != nil || p.elevator != nil || !p.World.Geometry.MovementComplete() {
		return cmd
	}
	if directCombat && p.campaignDestination == "ware1" && p.World.Goal == "reach_level_exit" &&
		x >= -248 && x <= -196 && y >= -10 && y <= 60 && math.Abs(z-32.125) < 2 {
		// The outer aisle borders a lower basin whose floor has no exit route.
		cmd.Up = min(cmd.Up, 0)
		return p.checkedCombatLedgeMove(s, cmd, true, "bunk1_outer_aisle_brake")
	}
	approach := x >= -528 && x <= 118 && y >= 142 && y <= 410
	westWalkway := x >= -2190 && x <= -1930 && y >= 1370 && y <= 1490
	seekingLowerHealth := p.World.Goal == "recover_health" && p.goalPoint[2] < z-64
	crateGallery := p.bunk1CrateLiftOpened && !p.bunk1DescentDoorOpened &&
		(p.goalPoint == bunk1DescentButtonStand || seekingLowerHealth) &&
		x >= -1712 && x <= -1558 && y >= 1888 && y <= 2036 && math.Abs(z-296.125) <= 2
	poolGallery := directCombat && p.bunk1PoolLiftLanded && (approach || westWalkway)
	if (!poolGallery && !crateGallery) || z < 294 || z > 306 {
		return cmd
	}
	cmd.Up = min(cmd.Up, 0)
	if crateGallery && x <= -1646 {
		// The west side opens into the shaft here. Follow the aisle
		// south to its connection with the route to the descent switch.
		target := quake.Vec3{-1612, 1880, z}
		if y >= 1944 {
			target[1] = 1944
		}
		if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "bunk1_crate_gallery_west_rejoin", 190); ok {
			return p.checkedCombatLedgeMove(s, move, true, "bunk1_upper_gallery_brake")
		}
	}
	if crateGallery && y >= 1980 {
		// Retreats along the north edge can fall to the crate room.
		// Move back toward the gallery aisle while keeping aim and fire.
		target := quake.Vec3{x, 1944, z}
		if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "bunk1_crate_gallery_rejoin", 135); ok {
			return p.checkedCombatLedgeMove(s, move, true, "bunk1_upper_gallery_brake")
		}
	}
	if westWalkway && y < 1410 && p.World.Goal == "reach_level_exit" {
		// Once on the raised lip, go back toward the gallery before
		// letting combat movement send the bot along the drop again.
		target := quake.Vec3{x, 1432, z}
		if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "bunk1_west_walkway_rejoin", 100); ok {
			return p.checkedCombatLedgeMove(s, move, true, "bunk1_upper_gallery_brake")
		}
	}
	return p.checkedCombatLedgeMove(s, cmd, true, "bunk1_upper_gallery_brake")
}

func (p *Planner) bunk1PoolLiftCommand(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	d := p.campaignDependency
	if s.Map != "bunk1" || !bunk1ReturnEnabled() || d == nil || d.DoorModel != 79 || !d.ButtonMoved ||
		(p.World.Goal != "reach_level_exit" && p.World.Goal != "recover_health") || p.World.Geometry == nil {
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
		if !d.LiftBoarded && d.LiftBoarding && s.OnGround && lift.Origin[2] > -198 {
			// Combat can put the bot on the rim while the platform starts to
			// rise. Contact with the moving brush confirms the ride.
			if _, supported := p.World.Geometry.MoverFooting(lift, s.Self, 2); supported {
				d.LiftBoarded = true
			}
		}
		if p.World.Goal == "recover_health" && !d.LiftBoarded {
			return cmd, false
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
