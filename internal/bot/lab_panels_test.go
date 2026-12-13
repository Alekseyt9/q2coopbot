package bot

import (
	"q2coopbot/internal/quake"
	"testing"
)

func TestLabPanelPairUnlocksLowerCab(t *testing.T) {
	g, n := loadMatrixLevel(t, "lab")
	p := Planner{Campaign: true, CampaignRoute: []string{"lab", "hangar1", "hangar2"}, Nav: n, World: World{Geometry: g, Goal: "reach_level_exit"}}
	s := quake.Snapshot{Map: "lab", Self: quake.Vec3{-1655.25, 999.875, -423.875}, Health: 25, Gravity: 800, Frame: 1900, OnGround: true, InventoryKnown: true,
		Movers: []quake.Mover{{ID: 208, Model: 97, Origin: quake.Vec3{0, 0, 122}, SolidKnown: true, Solid: 31}, {Model: 100, SolidKnown: true, Solid: 31}, {Model: 27, Origin: quake.Vec3{1, 1, -447}, SolidKnown: true, Solid: 31}}}
	cmd := quake.UserCmd{Msec: 100}
	for _, panel := range []labPanel{labWestPanel, labEastPanel} {
		if at, ok := p.campaignGoal(s); !ok || at != panel.at || p.World.Campaign.State != panel.state {
			t.Fatal("skipped required console", at, p.World.Campaign)
		}
		if _, ok := p.labFreightMove(s, cmd); ok {
			t.Fatal("boarding through closed barrier")
		}
		if _, ok := n.Route(s.Self, panel.at); !ok {
			t.Fatal("no route to panel", panel)
		}
		s.Self = panel.at
		s.Movers = []quake.Mover{{Model: panel.model, SolidKnown: true, Solid: 31}}
		if move, ok := p.hangarTravelMove(s, cmd); !ok || move.Side >= 0 {
			t.Fatal("missing contact", panel, move)
		}
		s.Movers[0].Frame = 1
		s.Movers[0].Origin[1] = 2
		p.observeLabPanels(s)
	}
	s.Self = quake.Vec3{-1664, 1000, -423.875}
	s.Movers = []quake.Mover{{Model: 27, SolidKnown: true, Solid: 31, Origin: quake.Vec3{1, 1, -447}}}
	if _, ok := p.campaignGoal(s); !ok || p.World.Campaign.State != "ascend_lab_freight" {
		t.Fatal("second car unavailable", p.World.Campaign)
	}
	if move, ok := p.labFreightMove(s, cmd); !ok || move.Side >= 0 {
		t.Fatal("no boarding after panels", move)
	}
	cp := p.captureTraversal("lab")
	if cp == nil || cp.LabPanels == nil || cp.validate("lab", "hangar1") != nil || cp.validate("bunk1", "ware1") == nil {
		t.Fatal("wrong traversal identity", cp)
	}
	q := Planner{World: World{Geometry: g}}
	s.Movers = []quake.Mover{{Model: 11, Solid: 31, SolidKnown: true}}
	q.restoreTraversal(cp, s)
	if !q.labPanels.West || q.labPanels.East {
		t.Fatal("stale observation retained", q.labPanels)
	}
}
