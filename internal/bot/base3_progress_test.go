package bot

import (
	"os"
	"path/filepath"
	"testing"

	"q2coopbot/internal/quake"
)

func TestBase3CampaignUsesBlueKeyBeforeExit(t *testing.T) {
	assets := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	aas := filepath.Join(assets, "maps", "base3.aas")
	if _, err := os.Stat(aas); os.IsNotExist(err) {
		t.Skip("requires base3 BSP/AAS")
	}
	nav, err := quake.LoadAAS(aas)
	if err != nil {
		t.Fatal(err)
	}
	geometry, err := quake.LoadMap(assets, "base3")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{Campaign: true, CampaignRoute: []string{"base3", "base2"}, Nav: nav,
		World: World{Geometry: &geometry}}
	s := quake.Snapshot{Map: "base3", Self: quake.Vec3{1720, 1412, -807.875}, Health: 100, InventoryKnown: true}
	point, ok := p.campaignGoal(s)
	if !ok || p.World.Campaign.State != "collect_base3_blue_key" {
		t.Fatalf("expected blue key objective, got %v %+v", point, p.World.Campaign)
	}
	if _, reachable := nav.Route(s.Self, point); !reachable {
		t.Fatalf("blue key at %v is unreachable from the entrance", point)
	}
	s.Inventory = []quake.InventoryItem{{Name: "Blue Key", Count: 1}}
	if _, ok := p.campaignGoal(s); !ok || p.World.Campaign.State != "activate_base3_key_gate" {
		t.Fatalf("expected gate objective, got %+v", p.World.Campaign)
	}
	s.Inventory = nil
	s.Movers = []quake.Mover{{Model: 43, Origin: quake.Vec3{0, 0, 16}}}
	if _, ok := p.campaignGoal(s); !ok || p.World.Campaign.State != "approach_exit" {
		t.Fatalf("expected exit objective after gate opened, got %+v", p.World.Campaign)
	}
}
