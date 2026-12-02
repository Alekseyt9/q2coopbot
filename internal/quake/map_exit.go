package quake

// MapExit is a BSP touch volume, not an AAS waypoint.
type MapExit struct {
	Destination string `json:"destination"`
	Model       int    `json:"model"`
	Min         Vec3   `json:"min"`
	Max         Vec3   `json:"max"`
	Center      Vec3   `json:"center"`
}

func (m *MapInfo) Exits() []MapExit {
	if m == nil {
		return nil
	}
	var out []MapExit
	for _, e := range m.Entities {
		var destination string
		switch e.Class {
		case "trigger_changelevel":
			destination = e.Map
		case "trigger_multiple", "trigger_once":
			destination = m.exitThroughRelay(e.Target, nil)
		case "func_button":
			if e.Health <= 0 && e.TargetName == "" {
				destination = m.exitThroughRelay(e.Target, nil)
			}
		}
		if destination == "" {
			continue
		}
		bounds, ok := m.TouchBounds(e)
		if !ok {
			continue
		}
		x := MapExit{Destination: destination, Model: e.Model, Min: bounds.Min, Max: bounds.Max}
		valid := true
		for i := 0; i < 3; i++ {
			if x.Max[i] <= x.Min[i] {
				valid = false
			}
			x.Center[i] = (x.Min[i] + x.Max[i]) / 2
		}
		if valid {
			out = append(out, x)
		}
	}
	return out
}

func (m *MapInfo) exitThroughRelay(name string, path []string) string {
	if name == "" || len(path) >= 8 {
		return ""
	}
	for _, previous := range path {
		if previous == name {
			return ""
		}
	}
	path = append(path, name)
	for _, e := range m.Entities {
		if e.TargetName != name {
			continue
		}
		if e.Class == "target_changelevel" && e.Map != "" {
			return e.Map
		}
		if e.Class == "trigger_relay" {
			if destination := m.exitThroughRelay(e.Target, path); destination != "" {
				return destination
			}
		}
	}
	return ""
}
