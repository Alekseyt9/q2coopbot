package bot

import "math"

// CampaignCoverage watches the whole visit, including fights, respawns,
// ladders and lifts. It is advisory: a repeated area does not imply that
// the player should abandon a fight, change a route or end the episode.
type CampaignCoverage struct {
	level                             string
	spawn, visit, frame, since, stage int
	lastHP                            int16
	deaths, activity                  int
	cells                             map[[3]int]bool
	states                            map[string]bool
	doors, kills                      map[int]bool
	items                             map[string]int
}

func (w *CampaignCoverage) Observe(f CampaignProgressFrame) *CampaignStall {
	d := f.Campaign
	if d == nil || f.Map == "" || f.Teammate != nil || f.Frame <= 0 || f.Decision.MoveSource == "test_hold" {
		*w = CampaignCoverage{}
		return nil
	}
	if w.level != f.Map || w.visit != d.RouteIndex || w.spawn != f.Spawn || f.Frame < w.frame || f.Frame-w.frame > 10 {
		*w = CampaignCoverage{level: f.Map, visit: d.RouteIndex, spawn: f.Spawn, since: f.Frame,
			lastHP: f.Health, activity: f.Frame, cells: make(map[[3]int]bool), states: make(map[string]bool),
			doors: make(map[int]bool), kills: make(map[int]bool), items: make(map[string]int)}
	}
	if f.Frame == w.frame {
		return nil
	}
	w.frame = f.Frame
	if w.lastHP > 0 && f.Health <= 0 {
		w.deaths++
	}
	if f.Command.Buttons&1 != 0 || f.Health < w.lastHP || len(f.Projectiles) > 0 {
		w.activity = f.Frame
	}
	w.lastHP = f.Health
	fresh := false
	if f.Health > 0 && f.PMType == 0 {
		cell := [3]int{int(math.Floor(f.Self[0] / 64)), int(math.Floor(f.Self[1] / 64)), int(math.Floor(f.Self[2] / 48))}
		if !w.cells[cell] {
			w.cells[cell] = true
			fresh = true
		}
	}
	if !w.states[d.State] {
		w.states[d.State] = true
		fresh = true
	}
	for id := range d.RememberedOpenDoors {
		if !w.doors[id] {
			w.doors[id] = true
			fresh = true
		}
	}
	for _, e := range f.Defeated {
		if e.ID > 0 && !w.kills[e.ID] {
			w.kills[e.ID] = true
			fresh = true
		}
	}
	if f.InventoryKnown {
		for _, item := range f.Inventory {
			switch item.Name {
			case "Power Cube", "Data CD", "Data Spinner", "Red Key", "Blue Key", "Security Pass", "Commander's Head", "Airstrike Marker", "Pyramid Key":
				if item.Count > w.items[item.Name] {
					w.items[item.Name] = item.Count
					fresh = true
				}
			}
		}
	}
	if fresh {
		w.since, w.stage, w.deaths = f.Frame, 0, 0
		return nil
	}
	thresholds := [...]int{600, 1800, 3600}
	age := f.Frame - w.since
	if w.stage >= len(thresholds) || age < thresholds[w.stage] {
		return nil
	}
	threshold := thresholds[w.stage]
	w.stage++
	kind := "revisited_area"
	switch {
	case w.deaths >= 2:
		kind = "repeated_deaths"
	case f.Frame-w.activity < 300:
		kind = "combat_stalemate"
	case f.Elevator != "":
		kind = "stalled_lift"
	}
	reason := f.Decision.MoveLimitReason
	if reason == "" {
		reason = f.Decision.LimitReason
	}
	return &CampaignStall{Map: f.Map, Visit: d.RouteIndex, State: d.State, Frame: f.Frame, Self: f.Self, Kind: kind, Frames: age, Threshold: threshold, Reason: reason, Advisory: true}
}
