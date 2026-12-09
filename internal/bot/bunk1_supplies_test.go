package bot

import (
	"testing"

	"q2coopbot/internal/quake"
)

func TestBunk1SupershotgunReserveAndBridgeEquip(t *testing.T) {
	t.Setenv("Q2_BUNK1_SUPERSHOTGUN_RESERVE", "1")
	p := &Planner{campaignDestination: "ware1"}
	s := quake.Snapshot{Map: "bunk1", Frame: 90, Health: 80, InventoryKnown: true,
		Self: quake.Vec3{400, -1100, -103.875}, Weapon: "models/weapons/v_shotg2/tris.md2",
		Inventory: []quake.InventoryItem{{Name: "Super Shotgun", Count: 1}, {Name: "Shells", Count: 6}}}
	if request, stop := p.bunk1SupershotgunRequest(s, ""); request != "use Blaster" || !stop {
		t.Fatalf("reserve request=%q, stop=%t", request, stop)
	}
	clear := true
	s.Enemies = []quake.Object{{Class: "monster_berserk", Origin: quake.Vec3{480, -1100, -103.875}, ClearShot: &clear}}
	if request, stop := p.bunk1SupershotgunRequest(s, ""); request != "" || stop {
		t.Fatalf("near threat request=%q, stop=%t", request, stop)
	}
	s.Self = quake.Vec3{-512, 415, 24.125}
	s.Enemies[0].Origin = quake.Vec3{-512, 540, 24.125}
	s.Weapon = "Blaster"
	if request, stop := p.bunk1SupershotgunRequest(s, ""); request != "use Super Shotgun" || stop {
		t.Fatalf("bridge request=%q, stop=%t", request, stop)
	}
}

func TestBunk1LateVisibleSupershotgunWithShells(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	t.Setenv("Q2_BUNK1_SUPERSHOTGUN_ROUTE", "1")
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Skipf("requires bunk1 BSP: %v", err)
	}
	nav, err := quake.LoadAAS(root + "/maps/bunk1.aas")
	if err != nil {
		t.Skipf("requires bunk1 AAS: %v", err)
	}
	p := Planner{Nav: nav, campaignDestination: "ware1",
		World: World{Geometry: &g, Goal: "reach_level_exit", Campaign: &CampaignDecision{}}}
	s := quake.Snapshot{Map: "bunk1", Frame: 3200, Health: 72, OnGround: true, InventoryKnown: true,
		Self:      quake.Vec3{560, -1152, -103.875},
		Inventory: []quake.InventoryItem{{Name: "Shells", Count: 40}},
		Pickups:   []quake.Object{{Class: "weapon_supershotgun", Origin: quake.Vec3{512, -1152, -112}}}}
	if goal, ok := p.bunk1SupershotgunGoal(s); !ok || goal != (quake.Vec3{512, -1152, -103.875}) {
		t.Fatalf("want the available weapon on the short walking route, got %v (%t)", goal, ok)
	}
	s.Pickups = nil
	if _, ok := p.bunk1SupershotgunGoal(s); ok {
		t.Fatal("avoid a late detour without an observed shotgun")
	}
}
