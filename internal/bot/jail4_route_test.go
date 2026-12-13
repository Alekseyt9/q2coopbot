package bot

import (
	"testing"

	"q2coopbot/internal/quake"
)

func TestJail4ObjectivePrecedesNearbyReturn(t *testing.T) {
	g, n := loadMatrixLevel(t, "jail4")
	p := Planner{Campaign: true, CampaignRoute: []string{"jail4", "jail3", "security"}, World: World{Geometry: g, Goal: "reach_level_exit"}, Nav: n, campaignDestination: "jail3"}
	s := quake.Snapshot{Map: "jail4", Self: quake.Vec3{-192, -2424, 42}, Health: 100, Frame: 8, OnGround: true, InventoryKnown: true}
	point, ok := p.campaignGoal(s)
	if !ok || point != (quake.Vec3{864, 1000, -727.875}) || p.World.Campaign.State != "collect_jail4_cd" {
		t.Fatal(point, p.World.Campaign)
	}
	if _, ok := n.Route(s.Self, point); !ok {
		t.Fatal("unreachable CD")
	}
	s.Inventory = []quake.InventoryItem{{Name: "Data CD", Count: 1}}
	for i, at := range []quake.Vec3{jail4UpperReader, jail4LowerReader} {
		s.Self = at
		s.Movers = []quake.Mover{{ID: 73, Model: 59 + i, SolidKnown: true, Solid: 31}}
		if q, ok := p.campaignGoal(s); !ok || at != q || p.cellBlockOpen {
			t.Fatal("no reader", q)
		}
		if m, ok := p.prisonReaderMove(s, quake.UserCmd{Msec: 100}); !ok || m.Forward == 0 && m.Side == 0 {
			t.Errorf("panel %d: %+v", 59+i, m)
		}
	}
	s.Inventory = nil
	s.Movers = []quake.Mover{{Model: 51, SolidKnown: true, Solid: 31, Origin: quake.Vec3{0, 0, -12}}}
	if q, ok := p.campaignGoal(s); !ok || q != jail4PassStand || !p.cellBlockOpen {
		t.Fatal("pass", q, ok)
	}
	s.Movers = nil
	cp := p.captureTraversal("jail4")
	if cp == nil || !cp.CellBlockOpen || cp.validate("jail4", "jail3") != nil || cp.validate("jail4", "security") == nil {
		t.Fatal(cp)
	}
	if q, ok := p.campaignGoal(s); !ok || q != jail4PassStand {
		t.Fatal("lost Block B")
	}
	s.Inventory = []quake.InventoryItem{{Name: "Security Pass", Count: 1}}
	if _, ok := p.campaignGoal(s); !ok || p.World.Campaign.State == "collect_jail4_pass" {
		t.Fatal(p.World.Campaign)
	}
}

func TestJail3SecurityReadersFollowInventory(t *testing.T) {
	g, n := loadMatrixLevel(t, "jail3")
	p := Planner{Campaign: true, Nav: n, World: World{Geometry: g, Goal: "reach_level_exit"}, CampaignRoute: []string{"jail3", "security"}}
	s := quake.Snapshot{Map: "jail3", Self: quake.Vec3{1488, -528, 450}, Health: 100, Frame: 8, OnGround: true, InventoryKnown: true,
		Inventory: []quake.InventoryItem{{Name: "Pyramid Key", Count: 1}, {Name: "Security Pass", Count: 1}}}
	for _, at := range []quake.Vec3{jail3PyramidReader, jail3PassReader} {
		if point, ok := p.campaignGoal(s); !ok || point != at || !g.PlayerMoveClear(at, at) {
			t.Fatalf("invalid reader %v %v", at, point)
		}
		if _, ok := n.Route(s.Self, at); !ok {
			t.Fatal("unreachable reader", at)
		}
		s.Inventory = s.Inventory[1:]
	}
}
