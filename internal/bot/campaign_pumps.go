package bot

import (
	"math"
	"q2coopbot/internal/quake"
)

// PumpEvidence records one-way actions visible in the stock map. Both
// the controller and the offline report consume observed mover poses.
// Selecting a goal or merely reaching its coordinates provides no proof.
type PumpEvidence struct {
	Access       bool `json:"access,omitempty"`
	Return       bool `json:"return,omitempty"`
	Station      bool `json:"station,omitempty"`
	BlueGate     bool `json:"blue_gate,omitempty"`
	CoolingValve bool `json:"cooling_valve,omitempty"`
	CoolingPanel bool `json:"cooling_panel,omitempty"`
}

func (v PumpEvidence) valid(level, next string) bool {
	if v.Access || v.Return {
		if level != "waste1" || next != "waste2" && next != "power2" {
			return false
		}
	}
	if v.Station && !(level == "waste2" && next == "waste3" || level == "waste3" && next == "waste1") {
		return false
	}
	if v.BlueGate && (level != "waste3" || next != "waste1") {
		return false
	}
	if (v.CoolingValve || v.CoolingPanel) && (level != "cool1" || next != "power2") {
		return false
	}
	return true
}

// Observe merges positive, irreversible evidence for one visit.
func (v *PumpEvidence) Observe(level string, movers []quake.Mover) {
	switch level {
	case "waste1", "waste2", "waste3", "cool1":
	default:
		return
	}
	for _, m := range movers {
		if !m.SolidKnown || m.Solid != 31 {
			continue
		}
		switch level {
		case "waste1":
			v.Access = v.Access || m.Model == 48 && m.Frame == 1
			v.Return = v.Return || m.Model == 29 && m.Frame == 1
		case "waste2", "waste3":
			cover := 12
			if level == "waste3" {
				cover = 15
				v.BlueGate = v.BlueGate || m.Model == 4 && m.Origin[1] < -2 || m.Model == 49 && m.Origin[1] > 2
			}
			// The trigger opens a cover which fires the actual station.
			// Both covers have a 30-unit brush and an eight-unit lip.
			v.Station = v.Station || m.Model == 14 && m.Frame == 1 || m.Model == cover && m.Origin[2] <= -21.875
		case "cool1":
			v.CoolingValve = v.CoolingValve || m.Model == 20 && max(math.Abs(m.Angles[0]), math.Abs(m.Angles[1]), math.Abs(m.Angles[2])) >= 179
			v.CoolingPanel = v.CoolingPanel || m.Model == 29 && m.Frame == 1
		}
	}
}

var (
	wasteAccessPanel  = quake.Vec3{-1584, 170.125, -175.875}
	wasteReturnPanel  = quake.Vec3{497.875, 1440, -175.875}
	wasteFirstSwitch  = quake.Vec3{-648, 96, -87.875}
	wasteSecondSwitch = quake.Vec3{-4, -2208, 100.125}
	wasteBlueReader   = quake.Vec3{-1719.875, -1466, 132.125}
	coolingValve      = quake.Vec3{-444, -1572, -719.875}
	coolingPanel      = quake.Vec3{-272, -1735.875, -451.875}
)

func (p *Planner) campaignPumpGoal(s quake.Snapshot, next string) (quake.Vec3, string, bool) {
	if p.Nav == nil || !p.World.Geometry.MovementComplete() || s.Health <= 0 {
		return quake.Vec3{}, "", false
	}
	v := &p.pumps
	v.Observe(s.Map, s.Movers)
	switch {
	case s.Map == "waste1" && next == "waste2" && !v.Access:
		return wasteAccessPanel, "open_pump_station_route", true
	case s.Map == "waste1" && next == "power2" && !v.Return:
		return wasteReturnPanel, "open_reactor_return", true
	case s.Map == "waste2" && next == "waste3" && !v.Station:
		return wasteFirstSwitch, "activate_pump_one", true
	case s.Map == "waste3" && next == "waste1":
		if !v.Station {
			return wasteSecondSwitch, "activate_pump_two", true
		}
		if !v.BlueGate {
			if inventoryCount(s, "Blue Key") > 0 {
				return wasteBlueReader, "use_waste_blue_key", true
			}
			at, ok := p.campaignPlacedItemGoal("key_blue_key")
			return at, "collect_waste_blue_key", ok
		}
	case s.Map == "cool1" && next == "power2":
		if !v.CoolingValve {
			return coolingValve, "open_cooling_valve", true
		}
		if !v.CoolingPanel {
			return coolingPanel, "drain_reactor_coolant", true
		}
	}
	return quake.Vec3{}, "", false
}

func (p *Planner) campaignPumpPanelMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	if !p.Campaign || d == nil || p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 || s.Teammate != nil || p.jump != nil || p.elevator != nil || !p.World.Geometry.MovementComplete() {
		return cmd, false
	}
	panel := 0
	var at quake.Vec3
	switch d.State {
	case "open_pump_station_route":
		panel, at = 48, wasteAccessPanel
	case "open_reactor_return":
		panel, at = 29, wasteReturnPanel
	case "drain_reactor_coolant":
		panel, at = 29, coolingPanel
	case "activate_pump_one":
		at = wasteFirstSwitch
	case "activate_pump_two":
		at = wasteSecondSwitch
	case "open_cooling_valve":
		at = coolingValve
	case "use_waste_blue_key":
		at = wasteBlueReader
	default:
		return cmd, false
	}
	if quake.Distance(s.Self, at) > 30 {
		return cmd, false
	}
	if panel > 0 {
		return p.campaignTouchButtonModel(s, cmd, panel, d.State, true)
	}
	if quake.Horizontal(s.Self, at) < 2 {
		return cmd, false
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, at, d.State, 60)
}
