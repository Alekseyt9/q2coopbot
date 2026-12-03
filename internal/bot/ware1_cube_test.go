package bot

import (
	"os"
	"testing"

	"q2coopbot/internal/quake"
)

func TestWarehouseShortcutButtonReachableFromUpperDeck(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("requires ware1 BSP/AAS")
	}
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(root + "/maps/ware1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "ware1", Frame: 11000, Health: 42, OnGround: true,
		Self: quake.Vec3{-1222.625, -457.25, 88.125}, Movers: []quake.Mover{{Model: 95, SolidKnown: true, Solid: 31}}}
	p := &Planner{Campaign: true, Nav: n, World: World{Geometry: &g}}
	d := p.ware1ShortcutDependency(s)
	if d == nil || d.DoorModel != 95 || d.Activation.Trigger.Model != 100 {
		t.Fatalf("no shortcut dependency from the upper deck: %+v", d)
	}
	p.campaignDependency = d
	route, ok := p.campaignDependencyNavigator(s).Route(s.Self, d.Goal)
	if !ok || len(route) == 0 || route[0].Kind != 2 || route[0].Position[2] < s.Self[2]-18 {
		t.Fatalf("button route requires dropping off the deck: %v", route)
	}
	d.ButtonMoved = true
	s.Frame += 500
	p.World.Campaign = &CampaignDecision{}
	if _, ok, pending := p.campaignDependencyGoal(s); !ok || !pending || p.campaignDependency != d {
		t.Fatalf("lost the activated shortcut while the floor trigger was still pending: %+v", p.campaignDependency)
	}
}

func TestWarehouseReturnWaitsForPowerCube(t *testing.T) {
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	p := &Planner{CampaignRoute: []string{"bunk1", "ware1", "bunk1", "ware2"}, campaignRouteIndex: 1}
	s := quake.Snapshot{Map: "ware1"}
	if !p.ware1CubeRequired(s) {
		t.Fatal("warehouse itinerary must wait while inventory is unknown")
	}
	s.InventoryKnown = true
	if !p.ware1CubeRequired(s) {
		t.Fatal("warehouse itinerary must collect a power cube before returning")
	}
	s.Inventory = []quake.InventoryItem{{Name: "Power Cube", Count: 1}}
	if !p.ware1CubeRequired(s) {
		t.Fatal("the laser fuse alone cannot authorize the return route")
	}
	p.ware1Cubes.flagPicked = true
	if p.ware1CubeRequired(s) {
		t.Fatal("the campaign cube must resume the return route")
	}
	s.Inventory = nil
	p.ware1Cubes.flagPicked = false
	p.CampaignRoute = p.CampaignRoute[:3]
	if p.ware1CubeRequired(s) {
		t.Fatal("a route terminating at the bunker must still permit immediate return")
	}
}

func TestWarehouseCubePickupRequiresContactAndNewInventory(t *testing.T) {
	goal := quake.Vec3{-8, -528, -103.625}
	progress := ware1CubeProgress{}
	s := quake.Snapshot{Health: 100, InventoryKnown: true, Inventory: []quake.InventoryItem{{Name: "Power Cube", Count: 1}}}
	if progress.observePickup(s, goal) {
		t.Fatal("a cube found elsewhere must not confirm contact")
	}
	s.Self = goal
	if progress.observePickup(s, goal) {
		t.Fatal("approaching the cube with old inventory must not confirm pickup")
	}
	s.Inventory[0].Count++
	if !progress.observePickup(s, goal) {
		t.Fatal("inventory gain at the expected cube must confirm pickup")
	}
}
