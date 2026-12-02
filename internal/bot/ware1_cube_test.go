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
	if p.ware1CubeRequired(s) {
		t.Fatal("a confirmed cube must resume the return route")
	}
	s.Inventory = nil
	p.CampaignRoute = p.CampaignRoute[:3]
	if p.ware1CubeRequired(s) {
		t.Fatal("a route terminating at the bunker must still permit immediate return")
	}
}
