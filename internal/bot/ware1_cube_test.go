package bot

import (
	"testing"

	"q2coopbot/internal/quake"
)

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
