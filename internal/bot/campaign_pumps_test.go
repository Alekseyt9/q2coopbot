package bot

import (
	"q2coopbot/internal/quake"
	"testing"
)

func TestPumpControlsFromStockEntries(t *testing.T) {
	for _, tc := range []struct {
		level, next, state string
		from               quake.Vec3
		model              int
		button             bool
	}{
		{"waste1", "waste2", "open_pump_station_route", quake.Vec3{-2202, -1936, -683.875}, 48, true},
		{"waste1", "power2", "open_reactor_return", quake.Vec3{-288, 1980, -151.875}, 29, true},
		{"waste2", "waste3", "activate_pump_one", quake.Vec3{-2116, 520, -487.875}, 13, false},
		{"waste3", "waste1", "activate_pump_two", quake.Vec3{-592, -648, -79.875}, 13, false},
		{"cool1", "power2", "open_cooling_valve", quake.Vec3{-1448, -1520, 24.125}, 19, false},
		{"cool1", "power2", "drain_reactor_coolant", quake.Vec3{-1448, -1520, 24.125}, 29, true},
	} {
		t.Run(tc.state, func(t *testing.T) {
			g, n := loadMatrixLevel(t, tc.level)
			p := Planner{Campaign: true, CampaignRoute: []string{tc.level, tc.next}, campaignDestination: tc.next, Nav: n, World: World{Geometry: g, Goal: "reach_level_exit"}}
			s := quake.Snapshot{Map: tc.level, Health: 100, Frame: 60, OnGround: true, Self: tc.from, InventoryKnown: true}
			if tc.state == "drain_reactor_coolant" {
				s.Movers = []quake.Mover{{ID: 88, Model: 20, Solid: 31, SolidKnown: true, Angles: quake.Vec3{180, 0, 0}}}
			}
			at, ok := p.campaignGoal(s)
			if !ok || p.World.Campaign.State != tc.state {
				t.Fatal("missing objective", at, p.World.Campaign)
			}
			if _, ok = n.Route(s.Self, at); !ok {
				t.Fatal("unreachable from entry", at)
			}
			s.Self = at
			if tc.button {
				s.Movers = append(s.Movers, quake.Mover{ID: 99, Model: tc.model, Solid: 31, SolidKnown: true})
				if m, ok := p.campaignPumpPanelMove(s, quake.UserCmd{Msec: 100}); !ok || m.Forward == 0 && m.Side == 0 {
					t.Fatal("no panel contact", at, m)
				}
				s.Movers[len(s.Movers)-1].Frame = 1
			} else {
				box, _ := g.Model(tc.model)
				for i, x := range at {
					if x+16 <= box.Min[i] || x-16 >= box.Max[i] {
						t.Fatal("outside trigger", i, at, box)
					}
				}
				if tc.level == "cool1" {
					s.Movers = []quake.Mover{{ID: 89, Model: 20, Solid: 31, SolidKnown: true, Angles: quake.Vec3{180, 0, 0}}}
				} else {
					s.Movers = []quake.Mover{{ID: 79, Model: 14, Solid: 31, SolidKnown: true, Frame: 1}}
				}
			}
			p.campaignGoal(s)
			if p.World.Campaign.State == tc.state {
				t.Fatal("no acknowledgement")
			}
			cp := p.captureTraversal(tc.level)
			if cp == nil || cp.Pumps == nil || cp.validate(tc.level, tc.next) != nil || cp.Pumps.valid("base1", "base2") {
				t.Fatal("bad restore", cp)
			}
			if tc.level == "waste3" {
				if p.World.Campaign.State != "collect_waste_blue_key" {
					t.Fatal("missing key goal")
				}
				s.Inventory = []quake.InventoryItem{{Name: "Blue Key", Count: 1}}
				at, ok = p.campaignGoal(s)
				if !ok || at != wasteBlueReader {
					t.Fatal("missing reader", at)
				}
				if _, ok := n.Route(tc.from, at); !ok {
					t.Fatal("reader has no route")
				}
			}
		})
	}
}
