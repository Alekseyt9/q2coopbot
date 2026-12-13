package bot

import (
	"q2coopbot/internal/quake"
)

// The first trip to Upper Palace is for the CD. The two consoles on
// city2 take the CD and the original spinner and unlock a replacement.
// Remember only observed inventory and one-shot events, never proximity.
type campaignPalace struct {
	StreetGateEnabled bool `json:"street_gate_enabled,omitempty"`
	GuardReleased     bool `json:"guard_released,omitempty"`
	GreenOpened       bool `json:"green_opened,omitempty"`
	RedFieldSeen      bool `json:"red_field_seen,omitempty"`
	RedFieldOff       bool `json:"red_field_off,omitempty"`
	MarkerSeen        bool `json:"marker_seen,omitempty"`
	PassSeen          bool `json:"pass_seen,omitempty"`
	CDSeen            bool `json:"cd_seen,omitempty"`
	SpinnerSeen       bool `json:"spinner_seen,omitempty"`
	SpinnerUsed       bool `json:"spinner_used,omitempty"`
}

func (v campaignPalace) valid(level, next string) bool {
	if v.StreetGateEnabled && (level != "city1" || next != "city2") {
		return false
	}
	if v.GuardReleased && (level != "biggun" || next != "hangar1") || (v.GreenOpened || v.RedFieldSeen || v.RedFieldOff) && (level != "city2" || next != "city3") {
		return false
	}
	if v.MarkerSeen && (level != "strike" || next != "city1") || v.PassSeen && (level != "city3" || next != "city2") {
		return false
	}
	if (v.CDSeen || v.SpinnerSeen || v.SpinnerUsed) && (level != "city2" || next != "city3") {
		return false
	}
	return !v.SpinnerUsed || v.SpinnerSeen && v.CDSeen
}

func (p *Planner) palaceExitModel(level, next string, unitTravel bool) int {
	if unitTravel || len(p.CampaignRoute) == 0 || p.campaignExitOverride != 0 {
		return 0
	}
	i := p.campaignRouteIndex
	switch {
	case level == "city1" && next == "city2":
		return 97
	case level == "city2" && next == "city3":
		if i+2 < len(p.CampaignRoute) && p.CampaignRoute[i+2] == "city2" {
			return 118
		}
		if i > 0 && p.CampaignRoute[i-1] == "city3" || i == 0 && i+2 < len(p.CampaignRoute) && p.CampaignRoute[i+2] == "boss1" {
			return 117
		}
	case level == "city3" && next == "city2":
		return 150
	}
	return 0
}

var (
	cityStreetPlate       = quake.Vec3{-975, -1920, 552.125}
	bigGunArena           = quake.Vec3{1952, 96, -231.875}
	bigGunGuardPanel      = quake.Vec3{1696, -1564.125, -167.875}
	computerGreenPanel    = quake.Vec3{468.125, -144, -863.875}
	computerFieldPanel    = quake.Vec3{-192, -775, -935.875}
	palaceRedApproach     = quake.Vec3{-362, -320, -71.875}
	palaceRedPanel        = quake.Vec3{-308.125, -320, -55.875}
	bigGunExitPanel       = quake.Vec3{2889.875, 704, -351.875}
	strikeExitPanel       = quake.Vec3{3299.875, 640, -615.875}
	palaceExitPanel       = quake.Vec3{368, 1622, 338}
	strikeMarkerSocket    = quake.Vec3{2224, 1040, -615.875}
	palaceSecurityPass    = quake.Vec3{-448, -116, -399.875}
	palacePassReader      = quake.Vec3{712, 776, 95.125}
	palaceCD              = quake.Vec3{592, 664, 200.125}
	computerSocketCD      = quake.Vec3{38, -152, -759.875}
	computerSocketSpinner = quake.Vec3{-158, -152, -759.875}
	computerSpinner       = quake.Vec3{-64, -224, -919.875}
	palaceLaserReader     = quake.Vec3{528, 956, 200.125}
)

func (p *Planner) campaignFinalUnitGoal(s quake.Snapshot, exit quake.MapExit, next string) (quake.Vec3, string, bool) {
	if p.Nav == nil || !p.World.Geometry.MovementComplete() {
		return quake.Vec3{}, "", false
	}
	v := &p.palace
	guardCovered := false
	// The guard and the green door have one-shot switches. The red
	// wall toggles, so only approach its button while the wall itself
	// is observed solid on the way north.
	for _, m := range s.Movers {
		switch {
		case s.Map == "biggun" && next == "hangar1":
			// Trigger 4 uncovers the arena. Only the boss's death
			// enables trigger 38, the approach sensor for door 29.
			if (m.Model == 3 && m.SolidKnown && m.Solid == 31) || (m.Model == 5 && m.Origin[2] < -120) {
				guardCovered = true
			}
			if m.Model == 52 && (m.Frame == 1 || m.Origin[1] >= 1) || m.Model == 14 && m.Origin[1] < -1 {
				v.GuardReleased = true
			}
		case s.Map == "city1" && next == "city2":
			// Gate 81 starts open. The first of the upper and lower
			// triggers (79, 80) closes it and removes the other trigger.
			// The one-shot plate on the upper floor opens it for good.
			if m.Model == 78 && (m.Frame == 1 || m.Origin[2] <= -1) {
				v.StreetGateEnabled = true
			}
		case s.Map == "city2" && next == "city3":
			if (m.Model == 132 || m.Model == 106 || m.Model == 32) && m.SolidKnown && m.Solid == 31 {
				v.RedFieldSeen = true
			}
			if m.Model == 11 && (m.Frame == 1 || m.Origin[1] >= 1) {
				v.RedFieldOff = true
			}
			if m.Model == 12 && (m.Frame == 1 || m.Origin[0] <= -1) || m.Model == 93 && m.Origin[0] < -1 {
				v.GreenOpened = true
			}
		case s.Map == "city3" && (next == "boss1" || next == "city2" && inventoryCount(s, "Security Pass") > 0):
			if m.Model == 144 && m.SolidKnown && m.Solid == 31 && s.Self[1] <= -232 && s.Self[2] > -140 && quake.Distance(s.Self, palaceRedApproach) < 310 {
				return palaceRedApproach, "open_palace_red_wall", true
			}
		}
	}
	switch {
	case s.Map == "biggun" && next == "hangar1" && exit.Model == 50:
		if !v.GuardReleased {
			if guardCovered {
				return bigGunArena, "trigger_biggun_arena", true
			}
			return bigGunGuardPanel, "release_biggun_guard", true
		}
		return bigGunExitPanel, "press_biggun_exit", true
	case s.Map == "strike" && next == "city1" && exit.Model == 4:
		if inventoryCount(s, "Airstrike Marker") > 0 || (v.MarkerSeen && s.Health <= 0) {
			v.MarkerSeen = true
			return strikeMarkerSocket, "place_airstrike_marker", true
		}
		if !v.MarkerSeen || !s.InventoryKnown {
			at, ok := p.campaignPlacedItemGoal("key_airstrike_target")
			return at, "collect_airstrike_marker", ok
		}
		return strikeExitPanel, "press_strike_exit", true
	case s.Map == "city1" && next == "city2" && exit.Model == 97:
		if inventoryCount(s, "Data Spinner") == 0 {
			if !v.StreetGateEnabled && s.Self[0] > -1280 && s.Self[1] < -1400 {
				return cityStreetPlate, "enable_city_street_gate", true
			}
			if at, ok := p.campaignPlacedItemGoal("key_data_spinner"); ok {
				return at, "collect_data_spinner", true
			}
		}
	case s.Map == "city2" && next == "city3" && exit.Model == 118:
		if v.RedFieldSeen && !v.RedFieldOff && !v.GreenOpened {
			// The shortest detour around the closed green door crosses
			// a red field. Button 11 disables all three field brushes.
			return computerFieldPanel, "disable_city_red_field", true
		}
		if !v.GreenOpened {
			return computerGreenPanel, "open_city_green_door", true
		}
	case s.Map == "city2" && next == "city3" && exit.Model == 117:
		if inventoryCount(s, "Data Spinner") > 0 {
			v.SpinnerSeen = true
		}
		if inventoryCount(s, "Data CD") > 0 {
			v.CDSeen = true
			return computerSocketCD, "insert_data_cd", true
		}
		if inventoryCount(s, "Data Spinner") > 0 && !v.SpinnerUsed {
			return computerSocketSpinner, "insert_old_spinner", true
		}
		if inventoryCount(s, "Data Spinner") == 0 && s.InventoryKnown && v.CDSeen && v.SpinnerSeen {
			v.SpinnerUsed = true
			return computerSpinner, "collect_programmed_spinner", true
		}
	case s.Map == "city3" && next == "city2" && exit.Model == 150:
		if inventoryCount(s, "Data CD") == 0 {
			if inventoryCount(s, "Security Pass") > 0 {
				v.PassSeen = true
				return palacePassReader, "use_palace_security_pass", true
			}
			if !v.PassSeen {
				return palaceSecurityPass, "collect_palace_security_pass", true
			}
			return palaceCD, "collect_palace_data_cd", true
		}
	case s.Map == "city3" && next == "boss1" && exit.Model == 155:
		if inventoryCount(s, "Data Spinner") > 0 {
			return palaceLaserReader, "disable_palace_laser", true
		}
		return palaceExitPanel, "press_palace_exit", true
	default:
		return quake.Vec3{}, "", false
	}
	if at, ok := p.campaignExitContact(exit, s.Self); ok {
		return at, "approach_palace_exit", true
	}
	return quake.Vec3{}, "", false
}

func (p *Planner) campaignFinalPanelMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	if !p.Campaign || d == nil || d.Exit == nil || s.Teammate != nil || !s.OnGround || s.Health <= 0 || p.jump != nil || p.elevator != nil || p.World.Goal != "reach_level_exit" || !p.World.Geometry.MovementComplete() {
		return cmd, false
	}
	switch d.State {
	case "release_biggun_guard":
		if quake.Distance(s.Self, bigGunGuardPanel) < 28 {
			return p.campaignTouchButtonModel(s, cmd, 52, d.State, true)
		}
	case "disable_city_red_field":
		if quake.Distance(s.Self, computerFieldPanel) < 28 {
			return p.campaignTouchButtonModel(s, cmd, 11, d.State, true)
		}
	case "open_city_green_door":
		if quake.Distance(s.Self, computerGreenPanel) < 28 {
			return p.campaignTouchButtonModel(s, cmd, 12, d.State, true)
		}
	case "open_palace_red_wall":
		if quake.Distance(s.Self, palaceRedPanel) < 22 {
			return p.campaignTouchButtonModel(s, cmd, 34, d.State, true)
		}
		if quake.Distance(s.Self, palaceRedApproach) < 45 && s.Self[1] < -295 {
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, palaceRedPanel, d.State, 80)
		}
	case "press_biggun_exit", "press_strike_exit", "press_palace_exit":
		if quake.Distance(s.Self, d.Exit.Center) < 54 {
			return p.campaignTouchButtonModel(s, cmd, d.Exit.Model, "campaign_exit_panel", true)
		}
	case "place_airstrike_marker":
		if quake.Distance(s.Self, strikeMarkerSocket) < 40 {
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, quake.Vec3{2192, 1040, -615.875}, "place_airstrike_marker", 60)
		}
	}
	return cmd, false
}
