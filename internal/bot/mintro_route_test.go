package bot

import (
	"os"
	"path/filepath"
	"testing"

	"q2coopbot/internal/quake"
)

func TestMintroRouteUsesShootableStairs(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "mintro")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(filepath.Join(root, "maps", "mintro.aas"))
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{Campaign: true, CampaignRoute: []string{"mintro", "mine1"}, Nav: nav,
		World: World{Geometry: &g, Goal: "reach_level_exit"}}
	s := quake.Snapshot{Map: "mintro", Self: quake.Vec3{-192, -2720, 636.125}, Health: 100, OnGround: true}
	goal, ok := p.campaignGoal(s)
	if !ok || goal != mintroStairApproach {
		t.Fatalf("want route to the stair control, got %v", goal)
	}
	if route, reachable := nav.Route(s.Self, goal); !reachable || len(route) == 0 {
		t.Fatal("stair approach is unreachable from spawn")
	}
	s.Self = goal
	if task := p.mintroStairButton(s); task == nil || task.buttonModel != 33 || task.action != "shoot" {
		t.Fatal("expected the native shootable stair control")
	}
	s.Movers = []quake.Mover{
		{Model: 32, Origin: quake.Vec3{0, -120, 0}}, {Model: 34, Origin: quake.Vec3{0, -88, 0}},
		{Model: 35, Origin: quake.Vec3{0, -56, 0}}, {Model: 36, Origin: quake.Vec3{0, -24, 0}},
	}
	if move, active := p.mintroStairWalk(s, quake.UserCmd{Msec: 100}); !active || move.Forward <= 0 {
		t.Fatalf("expected a supported ascent, got %+v, accepted=%t", move, active)
	}
	s.Self = quake.Vec3{-1280, -124, 792.125}
	goal, ok = p.campaignGoal(s)
	if route, reachable := nav.Route(s.Self, goal); !ok || !reachable || len(route) == 0 {
		t.Fatalf("no route from the upper stair landing to the exit %v", goal)
	}
}
