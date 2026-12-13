package bot

import "q2coopbot/internal/quake"

// In the stock research lab, two one-shot buttons operate t228 and
// t229. Their shared counter t31 removes the walls at the freight lifts.
// The second cab is visible through wall 100 before it is accessible.
type labPanelState struct {
	West bool `json:"west,omitempty"`
	East bool `json:"east,omitempty"`
}

type labPanel struct {
	model int
	state string
	at    quake.Vec3
}

var labWestPanel = labPanel{12, "activate_lab_west_panel", quake.Vec3{-1696, 1919.875, -447.875}}
var labEastPanel = labPanel{11, "activate_lab_east_panel", quake.Vec3{-1440, 1919.875, -471.875}}

func (p *Planner) observeLabPanels(s quake.Snapshot) {
	if s.Map != "lab" {
		return
	}
	for _, m := range s.Movers {
		if m.Model != 11 && m.Model != 12 || !m.SolidKnown || m.Solid != 31 || m.Origin[0] != 0 || m.Origin[2] != 0 {
			continue
		}
		// Both panels face north. Require the activated frame or the
		// completed two-unit depression, never just proximity or absence.
		pressed := m.Frame == 1 || m.Origin[1] >= 1.875
		if !pressed && m.Origin[1] != 0 {
			continue
		}
		if m.Model == 12 {
			p.labPanels.West = pressed
		} else {
			p.labPanels.East = pressed
		}
	}
}
func (v labPanelState) next() (labPanel, bool) {
	if !v.West {
		return labWestPanel, true
	}
	if !v.East {
		return labEastPanel, true
	}
	return labPanel{}, false
}
