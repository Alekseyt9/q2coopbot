package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

var mine2MachinerySwitches = [...]struct {
	model int
	stand quake.Vec3
}{
	{21, quake.Vec3{656, 637, -335.875}},
	{22, quake.Vec3{544, 637, -335.875}},
}

var mine2LiftDock = quake.Vec3{768, -666, -79.875}
var mine2LiftConsole = quake.Vec3{352, -402, -78.875}
var mine2LiftMiddleExit = quake.Vec3{-100, -672, -335.875}

const mine2LiftMiddleZ = -381.625
const mine2LiftLowerZ = mine2LiftMiddleZ - 196

// The last 12 units rise up the beveled console. The floor-height
// point at y=-608 is inside the brush and has no walkable area.
var mine2LiftRecall = quake.Vec3{-64, -624, -335.875}
var mine2LiftLowerConsole = quake.Vec3{382, -403, -325.5}

func (p *Planner) mine2LowerLiftGoal(s quake.Snapshot) (quake.Vec3, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.OnGround && x >= 272 && x <= 424 && y > -342 && y < -90 && z >= -535 && z <= -496 {
		return quake.Vec3{}, false
	}
	for _, lift := range s.Movers {
		if lift.Model != 1 || !lift.SolidKnown || lift.Solid != 31 {
			continue
		}
		if x < 0 && z > -350 && math.Abs(lift.Origin[2]-mine2LiftMiddleZ) > 2 {
			return mine2LiftRecall, true
		}
		break
	}
	return mine2LiftMiddleExit, true
}

func (p *Planner) mine2LowerLiftMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	g := p.World.Geometry
	for _, lift := range s.Movers {
		if lift.Model != 1 || !lift.SolidKnown || lift.Solid != 31 {
			continue
		}
		level := lift.Origin[2]
		if math.Abs(level-mine2LiftMiddleZ) <= 2 && s.OnGround && z >= -339 && z <= -317 &&
			x >= -131 && x <= 414 && y >= -745 && y <= -391 {
			target := mine2LiftLowerConsole
			switch {
			case x < 22 && (y < -681 || y > -661):
				target = quake.Vec3{x, -672, z}
			case x < 22:
				target = quake.Vec3{36, -672, z}
			case x < 235:
				target = quake.Vec3{245, -446, z}
			case x < 370 && y > -435:
				// Stay clear of the upper-stop button before turning toward the lower one.
				target = quake.Vec3{x, -448, z}
			case x < 370:
				target = quake.Vec3{382, -448, z}
			case quake.Horizontal(s.Self, target) <= 23:
				if move, ok := p.campaignTouchButtonModel(s, cmd, 41, "mine2_lift_lower_button", true); ok {
					return move, true
				}
			}
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "mine2_lift_lower_console", 110)
		}
		if x < 176 || x > 540 || y < -500 || y > -322 {
			break
		}
		if math.Abs(level-mine2LiftLowerZ) <= 2 && s.OnGround && z >= -535 && z <= -508 {
			if x < 270 {
				if _, supported := g.MoverFooting(lift, s.Self, 2); !supported {
					return cmd, false
				}
			}
			target := quake.Vec3{352, -324, z}
			if y < -388 && math.Abs(x-352) > 32 {
				target[1] = math.Min(y, -420)
			}
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "mine2_lift_lower_exit", 110)
		}
		if level < mine2LiftMiddleZ-2 && level > mine2LiftLowerZ+2 {
			if _, supported := g.MoverFooting(lift, s.Self, 6); supported {
				cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
				p.World.Command.MoveSource = "mine2_lift_ride"
				return cmd, true
			}
		}
		break
	}
	if p.goalPoint == mine2LiftRecall && s.Teammate == nil && x >= -87 && x <= -41 && y >= -649 && y <= -604 &&
		z >= -338 && z <= -316 && cmd.Msec == 100 && g.MovementComplete() {
		// The sloped face is steeper than a walkable surface. Hold
		// forward pressure for the few frames up to the button, even
		// when PMove briefly clears the ground flag. The cab itself
		// still has to be observed at the middle stop before boarding.
		for _, m := range s.Movers {
			if m.Model != 38 || !m.SolidKnown || m.Solid != 31 || m.Origin != (quake.Vec3{}) {
				continue
			}
			move := worldMove(cmd, s, -64-x, -596-y, 260, true)
			move.Up = 0
			next, why := g.ForecastDryMove(nil, s, move)
			if why != "" || next.Position[1] < y-.25 || next.Position[1] > -603.875 ||
				math.Abs(next.Position[0]+64) > 24 || next.Position[2] < -338 || next.Position[2] > -314 ||
				g.PlayerTouchesHazard(next.Position) {
				break
			}
			p.World.Command.MoveSource = "mine2_lift_middle_recall"
			p.World.Command.MoveLimitReason = ""
			p.World.Command.LimitReason = ""
			return move, true
		}
	}
	if p.goalPoint == mine2LiftRecall && s.OnGround &&
		quake.Horizontal(s.Self, mine2LiftRecall) <= 24 && math.Abs(z-mine2LiftRecall[2]) <= 4 {
		return p.campaignTouchButtonModel(s, cmd, 38, "mine2_lift_middle_recall", true)
	}
	return cmd, false
}

func (p *Planner) mine2MachineryGoal(s quake.Snapshot) (quake.Vec3, bool) {
	consoleVisible, coverSolid := false, false
	for _, mover := range s.Movers {
		switch mover.Model {
		case 12:
			coverSolid = !mover.SolidKnown || mover.Solid != 0
		case 40:
			consoleVisible = mover.SolidKnown && mover.Solid == 31
		}
		for i, sw := range mine2MachinerySwitches {
			// Both switches latch until the map is reset.
			if mover.Model == sw.model && mover.SolidKnown && math.Abs(mover.Origin[1]) > 1 {
				p.mine2Switches[i] = true
			}
		}
	}
	// The cover and upper console occupy the same wall opening. Seeing
	// the console without the cover also handles an already active mine.
	if consoleVisible && !coverSolid &&
		(quake.Distance(s.Self, mine2LiftConsole) < 150 || quake.Distance(s.Self, mine2LiftDock) < 42) {
		p.mine2Switches = [2]bool{true, true}
	}
	for i, sw := range mine2MachinerySwitches {
		if !p.mine2Switches[i] {
			return sw.stand, true
		}
	}
	return quake.Vec3{}, false
}

func (p *Planner) mine2TouchMachinerySwitch(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if s.Map != "mine2" || p.World.Campaign == nil || p.World.Campaign.State != "activate_mine2_machinery" ||
		p.World.Geometry == nil || p.World.Goal != "reach_level_exit" || !s.OnGround ||
		s.Health <= 0 || p.jump != nil || p.elevator != nil {
		return cmd, false
	}
	for i, sw := range mine2MachinerySwitches {
		if p.mine2Switches[i] {
			continue
		}
		if quake.Horizontal(s.Self, sw.stand) > 24 || math.Abs(s.Self[2]-sw.stand[2]) > 4 {
			return cmd, false
		}
		return p.campaignTouchButtonModel(s, cmd, sw.model, "mine2_machinery_switch", false)
	}
	return cmd, false
}

func (p *Planner) mine2RejoinFromLift(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "mine2" || d == nil || d.State != "activate_mine2_machinery" ||
		p.World.Geometry == nil || p.World.Navigation != "unreachable" || !s.OnGround ||
		s.Health <= 0 || p.jump != nil || p.elevator != nil ||
		x < 632 || x > 748 || y < -694 || y > -620 || z < -82 || z > -61 {
		return cmd, false
	}
	for _, mover := range s.Movers {
		if mover.Model == 1 && mover.SolidKnown && mover.Solid == 31 && math.Abs(mover.Origin[2]+135) <= 1 {
			// Combat can push the player onto the lift, outside the AAS.
			// Use the checked crossing back to the fixed dock until the
			// machinery makes the lift available for descent.
			target := mine2LiftDock
			if x < 695 && math.Abs(y-target[1]) > 5 {
				target[0] = x
			}
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "mine2_rejoin_lift_dock", 135)
		}
	}
	return cmd, false
}

func (p *Planner) mine2EntryLedge(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "mine2" || d == nil || d.State != "activate_mine2_machinery" || p.World.Geometry == nil ||
		!s.OnGround || s.Health <= 0 || p.jump != nil || p.elevator != nil ||
		x < 1047 || x > 1194 || y < -222 || y > -180 || z < -82 || z > -60 {
		return cmd, false
	}
	switch p.World.Goal {
	case "reach_level_exit":
	case "recover_health":
		if p.goalPoint[0] < 1250 {
			return cmd, false
		}
	default:
		return cmd, false
	}
	// Walk along the ledge before turning onto its lower east landing.
	target := quake.Vec3{1204, -212, -79.875}
	switch {
	case x < 1080 && y > -198:
		target = quake.Vec3{x, -201, -63.875}
	case x < 1155:
		target = quake.Vec3{1165, -201, -63.875}
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "mine2_entry_ledge", 115)
}

func (p *Planner) mine2EastGalleryStairs(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "mine2" || d == nil || d.State != "activate_mine2_machinery" ||
		p.World.Goal != "reach_level_exit" || p.World.Geometry == nil || !s.OnGround ||
		s.Health <= 0 || p.jump != nil || campaignConfirmedThreat(s) ||
		x < 2185 || x > 2230 || y < 788 || y > 948 || z < -354 || z > -275 {
		return cmd, false
	}
	// The native treads support a slow descent along their centre.
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, quake.Vec3{2205, 962, -351.875}, "mine2_east_gallery_stairs", 96)
}

func (p *Planner) mine2LowerGalleryLip(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "mine2" || d == nil || d.State != "activate_mine2_machinery" ||
		p.World.Goal != "reach_level_exit" || p.World.Geometry == nil || !s.OnGround ||
		s.Health <= 0 || p.jump != nil || campaignConfirmedThreat(s) ||
		x < 1558 || x > 1645 || y < 1154 || y > 1260 || z < -574 || z > -529 {
		return cmd, false
	}
	// Follow the low side of the lip to the gallery, then turn toward the switches.
	target := quake.Vec3{1564, 1152, -571.875}
	switch {
	case y > 1199:
		target = quake.Vec3{1628, 1196, -556}
	case x > 1612:
		target = quake.Vec3{1608, 1196, -571.875}
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "mine2_lower_gallery_lip", 95)
}

func (p *Planner) mine2GalleryRampDescent(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "mine2" || d == nil || d.State != "activate_mine2_machinery" ||
		p.World.Geometry == nil || p.World.Goal != "reach_level_exit" || !s.OnGround ||
		s.Health <= 0 || p.jump != nil || p.elevator != nil || campaignConfirmedThreat(s) ||
		x < 1288 || x > 1344 || y < 929 || y > 1011 || z < -569 || z > -525 {
		return cmd, false
	}
	// Stay on the east edge of the ledge until the ramp supports a westward turn.
	target := quake.Vec3{1290, 928, -551.875}
	if y > 952 {
		target = quake.Vec3{1317, 950, -555}
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "mine2_gallery_ramp_descent", 95)
}

func (p *Planner) mine2LiftMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d, g := p.World.Campaign, p.World.Geometry
	if s.Map != "mine2" || d == nil || g == nil ||
		p.World.Goal != "reach_level_exit" || s.Health <= 0 || p.jump != nil || p.elevator != nil {
		return cmd, false
	}
	if d.State == "descend_mine2_lower_lift" {
		return p.mine2LowerLiftMove(s, cmd)
	}
	if d.State != "return_mine2_lift" {
		return cmd, false
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	for _, lift := range s.Movers {
		if lift.Model != 1 || !lift.SolidKnown || lift.Solid != 31 {
			continue
		}
		level := lift.Origin[2]
		switch {
		case math.Abs(level+135) <= 1 && s.OnGround && z >= -82 && z <= -61:
			// At the east dock, align with the low rail before crossing.
			// The diagonal across the platform clears its central housing.
			if x >= 622 && x <= 787 && y >= -700 && y <= -637 {
				board := quake.Vec3{620, -666, -78.875}
				return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, board, "mine2_lift_board", 125)
			}
			if x >= 316 && x < 622 && y >= -700 && y <= -393 {
				if quake.Horizontal(s.Self, mine2LiftConsole) <= 20 {
					if move, ok := p.campaignTouchButtonModel(s, cmd, 40, "mine2_lift_middle_button", true); ok {
						return move, true
					}
				}
				return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, mine2LiftConsole, "mine2_lift_console", 125)
			}
		case math.Abs(level-mine2LiftMiddleZ) <= .5 && s.OnGround && z >= -339 && z <= -317:
			if x >= -102 && x < 414 && y >= -750 && y <= -391 {
				exit := mine2LiftMiddleExit
				if x < 96 && math.Abs(y-exit[1]) > 12 {
					// Slow the lateral alignment so repeated client commands cannot cross the whole opening.
					exit[0] = x
					if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, exit, "mine2_lift_middle_exit", 50); ok {
						return move, true
					}
					if x < 24 {
						// Clear the rail before changing lanes along the platform.
						return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, quake.Vec3{32, y, z}, "mine2_lift_middle_exit", 50)
					}
					return cmd, false
				}
				return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, exit, "mine2_lift_middle_exit", 135)
			}
		case level < -136 && level > mine2LiftMiddleZ+.5:
			if x >= 318 && x <= 414 && y >= -445 && y <= -391 && math.Abs(z-level-56.125) < 6 {
				if _, supported := g.MoverFooting(lift, s.Self, 6); supported {
					cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
					p.World.Command.MoveSource = "mine2_lift_ride"
					return cmd, true
				}
			}
		}
		break
	}
	return cmd, false
}

func (p *Planner) mine2ReachedMiddleLanding(s quake.Snapshot) bool {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !s.OnGround || x > -90 || x < -316 || y < -728 || y > -642 || math.Abs(z+335.875) > 2 {
		return false
	}
	drop, supported := p.World.Geometry.GroundDrop(s.Self, .5)
	return supported && drop <= .5
}
