package bot

import (
	"os"
	"testing"

	"q2coopbot/internal/quake"
)

func TestMine1ConveyorDescentKeepsGroundSupport(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "mine1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "mine1", Self: quake.Vec3{-1481.5, -1558, 171.375}, Health: 37, OnGround: true}
	target := quake.Vec3{-1525.490234375, -1559.9381103515625, 150.31617736816406}
	p := Planner{campaignDestination: "mine2", World: World{
		Geometry: &g, Goal: "reach_level_exit", Route: []quake.Waypoint{{Position: target, Kind: 2, ToArea: 3435}},
	}}
	cmd := quake.UserCmd{Msec: 100}
	move, ok := p.mine1ConveyorDescent(s, cmd, target)
	if !ok || move.Forward <= 0 || move.Up != 0 {
		t.Fatalf("want a grounded step westward, got %+v, %v", move, ok)
	}
	if _, ok := p.mine1ConveyorDescent(s, cmd, quake.Vec3{-1490, -1600, 152}); ok {
		t.Fatal("a command off the conveyor must not use this descent")
	}
}

func TestMine1PressesOperationsSwitchBeforeRoutingToBorehole(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "mine1")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{Campaign: true, CampaignRoute: []string{"mine1", "mine2"},
		World: World{Geometry: &g, Goal: "reach_level_exit"}}
	s := quake.Snapshot{Map: "mine1", Self: mine1OperationsSwitch, Health: 100, OnGround: true,
		Movers: []quake.Mover{{Model: 65, SolidKnown: true, Solid: 31}}}
	if point, ok := p.campaignGoal(s); !ok || point != mine1OperationsSwitch {
		t.Fatalf("want the operations switch, got %v", point)
	}
	if _, ok := p.mine1OperationsMove(s, quake.UserCmd{Msec: 100}); !ok {
		t.Fatal("expected to touch the operations switch")
	}
	s.Movers[0].Origin[0] = -4
	if point, ok := p.campaignGoal(s); !ok || point == mine1OperationsSwitch {
		t.Fatalf("expected the exit after observing the switch pressed, got %v", point)
	}
}
