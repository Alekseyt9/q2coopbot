package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

func (p *Planner) fact2CrossConveyor(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d, g := p.World.Campaign, p.World.Geometry
	if s.Map != "fact2" || d == nil || g == nil || s.Health <= 0 {
		return cmd, false
	}
	if d.State == "stop_fact2_machinery" {
		return p.fact2RideReturnPlatform(s, cmd)
	}
	if d.State != "approach_fact2_machine" {
		return cmd, false
	}
	control, ok := p.fact2PendingControl()
	if !ok {
		return cmd, false
	}
	if control.model == 49 && p.elevator == nil {
		return p.fact2SeventhMachineApproach(s, cmd, control)
	}
	if control.model == 58 && p.jump == nil && (p.elevator == nil || p.elevator.model == 121) {
		return p.fact2SixthMachineApproach(s, cmd, control)
	}
	if p.elevator != nil {
		return cmd, false
	}
	if control.model == 55 && p.jump == nil {
		return p.fact2FifthMachineApproach(s, cmd, control)
	}
	if control.model == 56 && p.jump == nil {
		if move, ok := p.fact2FourthMachineUpper(s, cmd, control); ok {
			return move, true
		}
		if move, ok := p.fact2RideFourthMachineLift(s, cmd); ok {
			return move, true
		}
		if move, ok := p.fact2FourthMachineStairs(s, cmd); ok {
			return move, true
		}
		if move, ok := p.fact2RideWestLift(s, cmd); ok {
			return move, true
		}
	}
	if control.model != 74 && control.model != 56 {
		return cmd, false
	}
	const ledgeY = -2699.0
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if p.jump == nil {
		if !s.OnGround || s.Ducked || math.Abs(z+167.875) > 3 {
			return cmd, false
		}
		if x >= 18 && x <= 80 && y >= ledgeY-7 && y <= -2505 {
			if control.model == 56 {
				target := quake.Vec3{40, -2598, -167.875}
				return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "fact2_conveyor_west_platform", 200)
			}
			if quake.Horizontal(s.Self, control.stand) <= 24 {
				if touch, ok := p.campaignTouchButtonModel(s, cmd, control.model, "fact2_machine_button", true); ok {
					return touch, true
				}
			}
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, control.stand, "fact2_conveyor_west_platform", 160)
		}
		if x > 80 && x < 608 && math.Abs(y-ledgeY) <= 5 {
			// The static north edge sits just outside the eastbound
			// train brushes and connects to the west platform.
			target := quake.Vec3{56, ledgeY, -167.875}
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "fact2_conveyor_north_edge", 240)
		}
		if x < 352 || x > 608 || y < -2658 || y > -2628 {
			return cmd, false
		}
		takeoff := quake.Vec3{x, -2651, -167.875}
		landing := quake.Vec3{x, ledgeY, -167.875}
		if dist := quake.Horizontal(s.Self, takeoff); dist > 5 {
			if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, takeoff, "fact2_conveyor_gap_align", math.Min(85, dist*5)); ok {
				return move, true
			}
		} else if math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1]) <= 35 &&
			fact2StaticFooting(g, s, landing) && campaignJumpArcClear(g, s, s.Self, landing, 260) {
			p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, phase: 2,
				speed: 100, motionMsec: 25, steerVelocity: true, factoryCrossing: "fact2_conveyor_gap_jump"}
		}
	}
	if p.jump != nil && p.jump.factoryCrossing != "" {
		return p.factoryCrossingCommand(s, cmd)
	}
	if p.jump != nil {
		return cmd, false
	}
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	p.World.Command.MoveSource = "fact2_conveyor_gap_wait"
	return cmd, true
}

func (p *Planner) fact2RideReturnPlatform(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	const shaftX = -448.0
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if p.jump != nil || p.elevator != nil || math.Abs(x-shaftX) > 61 || y < 145 || y > 255 || z < -154 || z > 93 {
		return cmd, false
	}
	g := p.World.Geometry
	for _, mover := range s.Movers {
		if mover.Model != 3 || !mover.SolidKnown || mover.Solid != 31 {
			continue
		}
		if y > 209 && factoryMoverFooting(g, mover, s.Self) {
			if mover.Origin[2] <= 9 {
				target := quake.Vec3{shaftX, 178, -151.875}
				if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "fact2_return_platform_exit", 210); ok {
					return move, true
				}
			}
			break
		}
		if !s.OnGround || s.Ducked || p.World.Goal != "reach_level_exit" || math.Abs(z-88.125) > 3 {
			return cmd, false
		}
		target, source := quake.Vec3{shaftX, 191, 88.125}, "fact2_return_platform_align"
		if mover.Origin[2] >= 228 && math.Abs(x-shaftX) < 14 {
			target, source = quake.Vec3{shaftX, 230, 89.125}, "fact2_return_platform_board"
		}
		if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, source, 170); ok {
			return move, true
		}
		break
	}
	if y <= 209 && math.Abs(z-88.125) > 3 {
		return cmd, false
	}
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	p.World.Command.MoveSource = "fact2_return_platform_wait"
	return cmd, true
}

func (p *Planner) factoryCrossingCommand(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	decision, source := p.World.Command, p.jump.factoryCrossing
	move, active := p.jumpCommand(quake.UserCmd{Msec: cmd.Msec, Yaw: cmd.Yaw, Pitch: cmd.Pitch})
	decision.MoveSource, decision.MoveLimitReason = source, p.World.Command.LimitReason
	p.World.Command = decision
	return copyRouteMovement(cmd, move, s), active
}

func fact2SeventhBridgeSide(point quake.Vec3) bool {
	return point[0] > -883 && point[0] <= 45 && point[1] >= -1482 && point[1] <= -705 && point[2] >= 54 && point[2] <= 138
}

func (p *Planner) fact2SeventhMachineApproach(s quake.Snapshot, cmd quake.UserCmd, control fact2Control) (quake.UserCmd, bool) {
	if p.jump != nil {
		if p.jump.factoryCrossing == "fact2_seventh_bridge_jump" {
			return p.factoryCrossingCommand(s, cmd)
		}
		return cmd, false
	}
	if p.World.Goal != "reach_level_exit" || !s.OnGround || s.Ducked {
		return cmd, false
	}
	if !fact2SeventhBridgeSide(s.Self) {
		x, y, z := s.Self[0], s.Self[1], s.Self[2]
		if x > -1280 && x <= -883 && y >= -952 && y <= 115 && math.Abs(z-88.125) < 14 {
			if quake.Distance(s.Self, control.stand) <= 24 {
				if touch, ok := p.campaignTouchButtonModel(s, cmd, control.model, "fact2_machine_button", true); ok {
					return touch, true
				}
			}
			return p.campaignFollowWalkingReaches(s, cmd, "fact2_seventh_machine_approach", 210, 235)
		}
		return cmd, false
	}
	x, y := s.Self[0], s.Self[1]
	if x > -470 || math.Abs(y+896) > 25 {
		return p.campaignFollowWalkingReaches(s, cmd, "fact2_seventh_bridge_approach", 235, 230)
	}
	g := p.World.Geometry
	for _, mover := range s.Movers {
		if mover.Model != 29 || mover.Origin[2] < 210 || !mover.SolidKnown || mover.Solid != 31 {
			continue
		}
		model, ok := g.Model(mover.Model)
		if !ok {
			break
		}
		deck := model.Max[2] + mover.Origin[2] + 24.125
		launch, landing := quake.Vec3{-518, -896, 88.125}, quake.Vec3{-630, -896, deck}
		safeLanding := false
		onDeck := factoryMoverFooting(g, mover, s.Self)
		ready := math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1]) <= 40
		radius, speed := 5.0, 100.0
		source := "fact2_seventh_bridge_align"
		if onDeck {
			launch, landing = quake.Vec3{-781, -896, deck}, quake.Vec3{-900, -896, 88.125}
			safeLanding = fact2StaticFooting(g, s, landing)
			ready = s.SelfVelocity[0] <= -95 && s.SelfVelocity[0] >= -220 && math.Abs(s.SelfVelocity[1]) < 40
			radius, speed = 31, 180
			source = "fact2_seventh_bridge_runup"
		} else {
			safeLanding = factoryMoverFooting(g, mover, landing)
		}
		if quake.Horizontal(s.Self, launch) <= radius && ready && safeLanding &&
			campaignJumpArcClear(g, s, s.Self, landing, 260) {
			p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, phase: 2,
				speed: 240, motionMsec: 25, steerVelocity: true,
				factoryCrossing: "fact2_seventh_bridge_jump"}
			return p.factoryCrossingCommand(s, cmd)
		}
		if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, launch, source, speed); ok {
			if onDeck {
				// Several ground commands can be applied before the next
				// observed position. Keep the run-up within the deck.
				move.Msec = 25
			}
			return move, true
		}
		break
	}
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	p.World.Command.MoveSource = "fact2_seventh_bridge_wait"
	return cmd, true
}

func factoryMoverFooting(g *quake.MapInfo, mover quake.Mover, at quake.Vec3) bool {
	below := at
	below[2] -= 4
	static := g.TracePlayer(at, below, false)
	deck := g.TracePlayerWithMovers(at, below, false, []quake.Mover{mover})
	return deck.Valid && !deck.StartSolid && deck.Fraction < static.Fraction && deck.Normal[2] >= .7
}

func (p *Planner) fact2SixthMachineApproach(s quake.Snapshot, cmd quake.UserCmd, control fact2Control) (quake.UserCmd, bool) {
	if p.World.Goal != "reach_level_exit" || !s.OnGround || s.Ducked {
		return cmd, false
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if fact2SixthMachineLower(s.Self) && p.elevator == nil {
		return p.campaignFollowWalkingReaches(s, cmd, "fact2_sixth_machine_lower", 230, 225)
	}
	if x >= -438 && x < -369 && math.Abs(y+1152) < 48 && math.Abs(z-80.125) < 3 {
		for _, mover := range s.Movers {
			if mover.Model != 121 || mover.Origin[2] < -1 || !mover.SolidKnown || mover.Solid != 31 {
				continue
			}
			if _, supported := p.World.Geometry.MoverFooting(mover, s.Self, 4); supported {
				target := quake.Vec3{-350, -1152, 88.125}
				return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "fact2_sixth_lift_exit", 180)
			}
		}
	}
	if x < -368 || x > 45 || y < -1482 || y > -852 || math.Abs(z-88.125) > 16 {
		return cmd, false
	}
	if p.elevator != nil {
		if !fact2StaticFooting(p.World.Geometry, s, s.Self) {
			return cmd, false
		}
		p.elevator = nil
		p.routeKnown = false
	}
	if quake.Distance(s.Self, control.stand) <= 24 {
		if touch, ok := p.campaignTouchButtonModel(s, cmd, control.model, "fact2_machine_button", true); ok {
			return touch, true
		}
	}
	return p.campaignFollowWalkingReaches(s, cmd, "fact2_sixth_machine_approach", 205, 230)
}

func fact2SixthMachineLower(point quake.Vec3) bool {
	return point[0] >= -750 && point[0] <= -465 && point[1] >= -1565 && point[1] <= -1100 &&
		math.Abs(point[2]+167.875) <= 6
}

func (p *Planner) fact2FifthMachineApproach(s quake.Snapshot, cmd quake.UserCmd, control fact2Control) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if p.World.Goal != "reach_level_exit" || !s.OnGround || s.Ducked ||
		x < -1230 || x > -440 || y < -2640 || y > -1420 || z < -171 || z > 28 {
		return cmd, false
	}
	if quake.Distance(s.Self, control.stand) <= 24 {
		if touch, ok := p.campaignTouchButtonModel(s, cmd, control.model, "fact2_machine_button", true); ok {
			return touch, true
		}
	}
	return p.campaignFollowWalkingReaches(s, cmd, "fact2_fifth_machine_approach", 230, 265)
}

func (p *Planner) fact2FourthMachineUpper(s quake.Snapshot, cmd quake.UserCmd, control fact2Control) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !s.OnGround || s.Ducked || p.World.Goal != "reach_level_exit" || math.Abs(z-24.125) > 3 ||
		x < -1208 || x > -895 || y < -2378 || y > -2250 {
		return cmd, false
	}
	if quake.Horizontal(s.Self, control.stand) <= 24 {
		if touch, ok := p.campaignTouchButtonModel(s, cmd, control.model, "fact2_machine_button", true); ok {
			return touch, true
		}
	}
	target := control.stand
	if y < -2315 && x > -967 {
		target = quake.Vec3{-928, -2303, 24.125}
	} else if x > -1030 {
		target = quake.Vec3{-1048, -2303, 24.125}
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "fact2_fourth_machine_upper", 220)
}

func (p *Planner) fact2RideFourthMachineLift(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	const liftX = -928.0
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if math.Abs(x-liftX) > 65 || y < -2630 || y > -2374 || z < -108 || z > 29 {
		return cmd, false
	}
	g := p.World.Geometry
	for _, mover := range s.Movers {
		if mover.Model != 63 || !mover.SolidKnown || mover.Solid != 31 {
			continue
		}
		if _, supported := g.MoverFooting(mover, s.Self, 4); supported {
			if mover.Origin[2] >= -2 {
				target := quake.Vec3{liftX, -2352, 24.125}
				if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "fact2_fourth_lift_exit", 180); ok {
					return move, true
				}
			} else if mover.Origin[2] <= -120 {
				// The hull can be supported at the south edge before
				// reaching the platform's activation volume.
				target := quake.Vec3{liftX, -2400, -97.875}
				if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "fact2_fourth_lift_center", 100); ok {
					return move, true
				}
			}
			break
		}
		if !s.OnGround || math.Abs(z+103.875) > 4 || p.World.Goal != "reach_level_exit" {
			return cmd, false
		}
		target, source := quake.Vec3{liftX, -2460, -103.875}, "fact2_fourth_lift_align"
		if mover.Origin[2] <= -120 && math.Abs(x-liftX) < 10 {
			target, source = quake.Vec3{liftX, -2400, -97.875}, "fact2_fourth_lift_board"
		}
		if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, source, 200); ok {
			return move, true
		}
		break
	}
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	p.World.Command.MoveSource = "fact2_fourth_lift_wait"
	return cmd, true
}

func (p *Planner) fact2FourthMachineStairs(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if p.World.Goal != "reach_level_exit" || !s.OnGround || s.Ducked {
		return cmd, false
	}
	if x > -350 && x < -123 && math.Abs(y+2560) < 44 && math.Abs(z+39.875) < 3 {
		target := quake.Vec3{-370, -2560, -39.875}
		return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "fact2_fourth_machine_walkway", 300)
	}
	if x >= -1003 && x <= -585 && y >= -2858 && y <= -2558 && math.Abs(z+103.875) < 3 &&
		len(p.World.Route) > 0 && p.World.Route[0].Kind == 2 {
		target := p.World.Route[0].Position
		if target[0] <= -590 && target[1] >= -2828 && math.Abs(target[2]-z) <= 3 {
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "fact2_fourth_machine_lower_lane", 235)
		}
	}
	if x < -625 || x > -350 || y < -2750 || y > -2508 || z < -107 || z > -36 ||
		len(p.World.Route) == 0 || p.World.Route[0].Kind != 2 {
		return cmd, false
	}
	return p.campaignFollowWalkingReaches(s, cmd, "fact2_fourth_machine_stairs", 180, 85)
}

func (p *Planner) fact2RideWestLift(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	const liftY = -2560.0
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if x < -123 || x > 90 || math.Abs(y-liftY) > 60 || z < -171 || z > -36 {
		return cmd, false
	}
	g := p.World.Geometry
	for _, mover := range s.Movers {
		if mover.Model != 75 || !mover.SolidKnown || mover.Solid != 31 {
			continue
		}
		if _, supported := g.MoverFooting(mover, s.Self, 4); supported {
			if mover.Origin[2] >= -2 {
				target := quake.Vec3{-145, liftY, -39.875}
				if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "fact2_west_lift_exit", 180); ok {
					return move, true
				}
			} else if mover.Origin[2] <= -120 {
				target := quake.Vec3{-96, liftY, -161.875}
				if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "fact2_west_lift_center", 100); ok {
					return move, true
				}
			}
			break
		}
		if !s.OnGround || math.Abs(z+167.875) > 4 {
			return cmd, false
		}
		target, source := quake.Vec3{6, liftY, -167.875}, "fact2_west_lift_align"
		if mover.Origin[2] <= -120 && math.Abs(y-liftY) <= 8 {
			target, source = quake.Vec3{-96, liftY, -161.875}, "fact2_west_lift_board"
		}
		if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, source, 155); ok {
			return move, true
		}
		break
	}
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	p.World.Command.MoveSource = "fact2_west_lift_wait"
	return cmd, true
}

func fact2StaticFooting(g *quake.MapInfo, s quake.Snapshot, landing quake.Vec3) bool {
	below := landing
	below[2] -= 3
	static := g.TracePlayer(landing, below, false)
	live := g.TracePlayerWithEntities(landing, below, false, s.Movers, s.CollisionBodies)
	return static.Valid && static.Fraction < 1 && static.Normal[2] >= .7 && !static.StartSolid &&
		live.Valid && !live.StartSolid && live.Fraction == static.Fraction && !g.PlayerTouchesHazard(landing)
}
