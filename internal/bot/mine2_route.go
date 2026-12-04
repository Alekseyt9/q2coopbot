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

func (p *Planner) mine2LiftMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d, g := p.World.Campaign, p.World.Geometry
	if s.Map != "mine2" || d == nil || d.State != "return_mine2_lift" || g == nil ||
		p.World.Goal != "reach_level_exit" || s.Health <= 0 || p.jump != nil || p.elevator != nil {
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
			if x >= -102 && x < 414 && y >= -710 && y <= -391 {
				exit := mine2LiftMiddleExit
				if x < 32 && math.Abs(y-exit[1]) > 8 {
					// Align on the raised threshold before stepping
					// through the west opening to the fixed landing.
					exit[0] = x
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
	if !s.OnGround || x > -90 || x < -224 || y < -700 || y > -642 || math.Abs(z+335.875) > 2 {
		return false
	}
	drop, supported := p.World.Geometry.GroundDrop(s.Self, .5)
	return supported && drop <= .5
}
