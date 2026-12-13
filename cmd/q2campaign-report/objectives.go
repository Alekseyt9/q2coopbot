package main

// Only known inventory observations count. A single inventory snapshot
// with a spinner does not distinguish an original from a reprogrammed one.
// A disappearance across a death or a repeated frame is not proof of use.
type objectiveItem struct {
	Acquired   int  `json:"acquired_frame"`
	Removed    int  `json:"removed_frame,omitempty"`
	Reacquired int  `json:"reacquired_frame,omitempty"`
	Held       bool `json:"last_known_held"`
	seenAlive  bool
	lastFrame  int
}

func (item *objectiveItem) removed() bool {
	return item != nil && item.Removed > item.Acquired
}

func (v *visit) observeObjectiveItems(r row) {
	if r.HP <= 0 {
		for _, item := range v.Items {
			item.seenAlive = false
		}
		return
	}
	if !r.Known || len(r.Inventory) == 0 {
		return
	}
	for _, it := range r.Inventory {
		if it.Count <= 0 {
			continue
		}
		switch it.Name {
		case "Data CD", "Data Spinner", "Airstrike Marker", "Commander's Head", "Security Pass", "Pyramid Key":
			if v.Items == nil {
				v.Items = make(map[string]*objectiveItem)
			}
			if v.Items[it.Name] == nil {
				v.Items[it.Name] = &objectiveItem{Acquired: r.Frame, lastFrame: r.Frame - 1}
			}
		}
	}
	for key, it := range v.Items {
		if r.Frame <= it.lastFrame {
			continue
		}
		held := false
		for _, k := range r.Inventory {
			if k.Name == key && k.Count > 0 {
				held = true
				break
			}
		}
		if !held && it.Held && it.seenAlive && it.Removed == 0 {
			it.Removed = r.Frame
		}
		if held && it.removed() && it.Reacquired == 0 && r.Frame > it.Removed {
			it.Reacquired = r.Frame
		}
		it.Held, it.seenAlive, it.lastFrame = held, true, r.Frame
	}
}

func transferred(from, to *visit, name string) bool {
	if len(to.KnownInventory) > 0 {
		for _, k := range to.KnownInventory {
			if k.Name == name && k.Count > 0 {
				return true
			}
		}
		return false
	}
	it := from.Items[name]
	return it != nil && it.Held && it.seenAlive
}
