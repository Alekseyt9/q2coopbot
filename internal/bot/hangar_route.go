package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

var labAccessPanel = quake.Vec3{390, 786, -15.875}
var labKeyPanel = quake.Vec3{-1421.875, -744, 48.125}
var labRaisedKey = quake.Vec3{-1440, -608, 48.125}
var hangarScanner = quake.Vec3{320, 567.875, 1400.125}
var hangarBridgePlate = quake.Vec3{-608, -859, 1440.125}

func (p *Planner) hangarBridgeNeedsPlate(s quake.Snapshot) bool {
	if s.Teammate != nil || p.Nav == nil || s.Self[0] > -530 || s.Self[2] < 1420 || s.Self[2] > 1460 ||
		p.Nav.ExactAreaFor(hangarBridgePlate) < 1 {
		return false
	}
	plate, retracted := false, false
	for _, m := range s.Movers {
		switch m.Model {
		case 31:
			plate = m.Origin == (quake.Vec3{}) && m.Frame == 0 && m.SolidKnown && m.Solid == 31
		case 33:
			retracted = m.Origin[0] < -320 && m.SolidKnown && m.Solid == 31
		}
	}
	return plate && retracted
}

// The exit scanner in the outer hangar is enabled by the item in the
// research lab. Door 97 consumes a shared blue key before that pickup.
// Only observed inventory and the native door pose advance the objectives.
func (p *Planner) researchLabGoal(s quake.Snapshot, exit quake.MapExit) (quake.Vec3, string, bool) {
	p.observeLabPanels(s)
	if inventoryCount(s, "Commander's Head") > 0 {
		if at, state, ok := p.labFreightGoal(s, true); ok {
			return at, state, true
		}
		at, ok := p.campaignExitContact(exit, s.Self)
		return at, "return_to_hangar_scanner", ok
	}
	// Door 112 is a toggle. Press the panel only while both the closed
	// door and its unused one-shot button are observed in the foyer.
	door, button := false, false
	for _, m := range s.Movers {
		if m.Model == 112 && m.Origin == (quake.Vec3{}) && m.Solid != 0 {
			door = true
		}
		if m.Model == 111 && m.Origin == (quake.Vec3{}) && m.Frame == 0 {
			button = true
		}
	}
	if door && button && s.Self[1] < 978 && p.Nav != nil && p.Nav.ExactAreaFor(labAccessPanel) > 0 {
		return labAccessPanel, "open_lab_entrance", true
	}
	if p.labAccessOpened(s) {
		if goal, ok := p.labRecoveryGoal(s); ok {
			return goal, "seek_lab_lift_health", true
		}
		if at, state, ok := p.labFreightGoal(s, false); ok {
			return at, state, true
		}
		at, ok := p.campaignPlacedItemGoal("key_commander_head")
		return at, "collect_commander_head", ok
	}
	if inventoryCount(s, "Blue Key") > 0 {
		for _, e := range p.World.Geometry.Entities {
			if e.Model != 57 || e.Class != "trigger_multiple" || e.Target != "t274" {
				continue
			}
			if bounds, ok := p.World.Geometry.TouchBounds(e); ok {
				center := bounds.Min
				for i := range center {
					center[i] = (bounds.Max[i] + bounds.Min[i]) * .5
				}
				at, valid := p.campaignExitContact(quake.MapExit{Min: bounds.Min, Max: bounds.Max, Center: center}, s.Self)
				return at, "unlock_lab_repair_room", valid
			}
		}
		return quake.Vec3{}, "missing_lab_key_trigger", false
	}
	// The panel breaks the cover and raises the key on a delayed lift.
	// The original item position is below the closed cover. Walking at
	// that position makes the drop planner try to pass through the lid.
	for _, m := range s.Movers {
		if !m.SolidKnown || m.Solid != 31 {
			continue
		}
		switch m.Model {
		case 114:
			if m.Frame == 0 && m.Origin == (quake.Vec3{}) && p.Nav != nil && p.Nav.ExactAreaFor(labKeyPanel) > 0 {
				return labKeyPanel, "raise_lab_blue_key", true
			}
		case 37:
			if m.Origin[2] >= 71 && math.Abs(s.Self[2]-48.125) < 28 {
				if _, ok := p.World.Geometry.MoverFooting(m, labRaisedKey, 3); ok {
					return labRaisedKey, "collect_lab_blue_key", true
				}
			}
		}
	}
	at, ok := p.campaignPlacedItemGoal("key_blue_key")
	return at, "collect_lab_blue_key", ok
}

// The first hangar bridge is a sliding brush. The authored AAS jump
// across the empty shaft is unnecessary after the floor plate extends it.
func (p *Planner) hangarTravelMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if !p.Campaign || p.World.Goal != "reach_level_exit" || p.World.Campaign == nil ||
		s.Teammate != nil || !s.OnGround || s.Health <= 0 || s.Ducked || p.jump != nil ||
		p.button != nil || p.elevator != nil || p.campaignDependency != nil || !p.World.Geometry.MovementComplete() {
		return cmd, false
	}
	if s.Map == "lab" && p.World.Campaign.State == "raise_lab_blue_key" && quake.Distance(s.Self, labKeyPanel) < 32 {
		return p.campaignTouchButtonModel(s, cmd, 114, "lab_key_panel", true)
	}
	if s.Map == "lab" {
		if panel, ok := p.labPanels.next(); ok && p.World.Campaign.State == panel.state && quake.Distance(s.Self, panel.at) < 34 {
			return p.campaignTouchButtonModel(s, cmd, panel.model, "lab_basement_panel", true)
		}
	}
	if s.Map == "hangar1" && p.World.Campaign.State == "use_hangar_scanner" && quake.Distance(s.Self, hangarScanner) < 26 {
		return p.campaignTouchButtonModel(s, cmd, 20, "hangar_scanner", true)
	}
	if s.Map == "lab" && p.World.Campaign.State == "open_lab_entrance" {
		x, y, z := s.Self[0], s.Self[1], s.Self[2]
		if quake.Distance(s.Self, labAccessPanel) < 26 {
			return p.campaignTouchButtonModel(s, cmd, 111, "lab_entrance_panel", true)
		}
		if x >= 160 && x < 225 && y >= 758 && y <= 907 && z >= -1 && z <= 18 {
			// Two separate sixteen-unit steps meet at a right angle.
			target := quake.Vec3{189, 785, z}
			if z < 2 && y < 830 {
				target = quake.Vec3{236, 786, z}
			}
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "lab_panel_stairs", 115)
		}
	}
	if s.Map == "hangar1" && p.World.Campaign.State == "extend_hangar_bridge" && quake.Distance(s.Self, hangarBridgePlate) < 60 {
		return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, hangarBridgePlate, "hangar_extend_bridge", 115)
	}
	if s.Map != "hangar1" || p.campaignDestination != "lab" || p.World.Campaign.State != "enter_research_lab" ||
		s.Self[0] < -668 || s.Self[0] >= -392 || math.Abs(s.Self[1]+512) > 55 || s.Self[2] < 1423 || s.Self[2] > 1434 {
		return cmd, false
	}
	for _, m := range s.Movers {
		if m.Model != 33 || m.Origin != (quake.Vec3{}) || m.Angles != (quake.Vec3{}) || !m.SolidKnown || m.Solid == 0 || !p.stationaryBridge(m.Model, m.Origin) {
			continue
		}
		to := quake.Vec3{-378, -512, 1432.125}
		if !p.bridgeLinkCorridor(s.Self, to, m) {
			return cmd, false
		}
		move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, to, "hangar_deployed_bridge", 170)
		if ok {
			p.routeKnown = false
		}
		return move, ok
	}
	return cmd, false
}

func (p *Planner) labAccessOpened(s quake.Snapshot) bool {
	for _, m := range s.Movers {
		if m.Model == 97 {
			if m.Origin == (quake.Vec3{}) {
				return false
			}
			p.rememberCampaignDoor(m)
			return true
		}
	}
	_, ok := p.campaignOpenedDoors[97]
	return ok
}

// The flippers below the hangar deck can remain visible for minutes.
// Keep the combat command's aim and buttons, but walk across a confirmed
// stationary bridge while there is no other immediate threat.
func (p *Planner) hangarBridgeDuringCombat(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	if s.Map != "hangar1" || p.World.Campaign == nil || p.World.Campaign.State != "enter_research_lab" ||
		len(s.Projectiles) > 0 || !s.OnGround || cmd.Msec != 100 {
		return cmd
	}
	for _, e := range s.Enemies {
		if e.ClearShot != nil && !*e.ClearShot {
			continue
		}
		if e.Class != "monster_flipper" || s.Self[2]-e.Origin[2] < 160 {
			return cmd
		}
	}
	if move, ok := p.hangarTravelMove(s, cmd); ok {
		return move
	}
	return cmd
}
