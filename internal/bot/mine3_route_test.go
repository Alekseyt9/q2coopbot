package bot

import (
	"os"
	"path/filepath"
	"testing"

	"q2coopbot/internal/quake"
)

func TestMine3ApproachesTheBridgeLeverFromMine2(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "mine3")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(filepath.Join(root, "maps", "mine3.aas"))
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "mine3", Self: quake.Vec3{-704, -2688, -359.875}, Health: 100, OnGround: true}
	p := Planner{Campaign: true, CampaignRoute: []string{"mine3", "fact1"}, Nav: nav,
		World: World{Geometry: &g, Goal: "reach_level_exit"}}
	goal, ok := p.campaignGoal(s)
	if !ok || goal != mine3BridgeSwitch || p.World.Campaign.State != "lower_mine3_access_bridge" {
		t.Fatalf("want the bridge lever before proceeding to the factory, got %v", goal)
	}
	if _, ok := nav.Route(s.Self, goal); !ok {
		t.Fatal("the bridge lever must have a route from the mine2 arrival")
	}
	s.Self = quake.Vec3{-304.75, -2023.875, -500.125}
	s.Movers = []quake.Mover{{Model: 58, SolidKnown: true, Solid: 31, Origin: quake.Vec3{.125, 0, 0}},
		{Model: 4, SolidKnown: true, Solid: 31}, {Model: 15, SolidKnown: true, Solid: 31}}
	fire := quake.UserCmd{Pitch: 240, Buttons: 1, Msec: 100}
	move, ok := p.mine3BridgeSlopeMove(s, fire)
	if !ok || move.Forward <= 0 || move.Side >= 0 || move.Pitch != fire.Pitch || move.Buttons != fire.Buttons {
		t.Fatalf("want supported movement northeast across the slope while firing, got %+v", move)
	}
	s.Movers = []quake.Mover{{Model: 20, SolidKnown: true, Solid: 31},
		{Model: 55, SolidKnown: true, Solid: 31, Angles: quake.Vec3{0, 0, 90}}}
	if _, active := p.mine3BridgeGoal(s); !active {
		t.Fatal("the resting lever must not complete the objective")
	}
	s.Movers[0].Angles[0] = 355.78125
	if _, active := p.mine3BridgeGoal(s); !active {
		t.Fatal("the unsigned early movement must not confirm the bridge")
	}
	s.Movers[0].Angles[0] = 270
	s.Movers[1].Angles[2] = 0
	s.Self = mine3BridgeSwitch
	goal, ok = p.campaignGoal(s)
	if !ok || goal != mine3FactoryStand || p.World.Campaign.State != "approach_mine3_factory_elevator" {
		t.Fatalf("want to approach the elevator after observing the lowered bridge, got %v", goal)
	}
	if _, ok := nav.Route(s.Self, goal); !ok {
		t.Fatal("the factory elevator approach should have a ground route")
	}
	s.Self = quake.Vec3{-1252, 1450, -509.875}
	s.Movers = []quake.Mover{{Model: 44, SolidKnown: true, Solid: 31}, {Model: 45, SolidKnown: true, Solid: 31}}
	p.mine3BridgeLowered = false
	goal, ok = p.campaignGoal(s)
	if !ok || goal != mine3FactoryStand || p.World.Campaign.State != "approach_mine3_factory_elevator" {
		t.Fatalf("want to finish from the observed factory elevator, got %v", goal)
	}
	move, ok = p.mine3TouchFactoryButton(s, fire)
	if !ok || move.Side >= 0 || move.Buttons != fire.Buttons {
		t.Fatalf("want supported contact with the factory elevator button, got %+v", move)
	}
}
