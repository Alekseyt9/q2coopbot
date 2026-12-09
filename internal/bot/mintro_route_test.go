package bot

import (
	"os"
	"path/filepath"
	"testing"

	"q2coopbot/internal/quake"
)

func TestMintroSouthCorridorStepsAroundTheInsideCorner(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "mintro")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit",
		Campaign: &CampaignDecision{State: "approach_mintro_stairs"}}}
	s := quake.Snapshot{Map: "mintro", Self: quake.Vec3{-591.875, -2396.125, 640.125},
		Health: 24, OnGround: true,
		Movers: []quake.Mover{{Model: 4, SolidKnown: true, Solid: 31},
			{Model: 17, SolidKnown: true, Solid: 31, Origin: quake.Vec3{0, 0, -122}}}}
	fire := quake.UserCmd{Pitch: 520, Buttons: 1, Msec: 100}
	move, ok := p.mintroSouthCorridorMove(s, fire)
	if !ok || move.Side <= 0 || move.Forward != 0 || move.Buttons != fire.Buttons || move.Pitch != fire.Pitch {
		t.Fatalf("want southward move preserving the shot, got %+v", move)
	}
	s.Self = quake.Vec3{-602.875, -2440.125, 646.03125}
	move, ok = p.mintroSouthCorridorMove(s, fire)
	if !ok || move.Forward >= 0 || move.Buttons != fire.Buttons {
		t.Fatalf("want to continue west on the step while firing, got %+v", move)
	}
}

func TestMintroSouthLedgeDescendsOnSupportedSlope(t *testing.T) {
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "mintro")
	if err != nil {
		t.Skipf("requires mintro BSP: %v", err)
	}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit",
		Campaign: &CampaignDecision{State: "approach_mintro_stairs"}}}
	s := quake.Snapshot{Map: "mintro", Self: quake.Vec3{-712.5, -2188.5, 663.25}, Health: 15, OnGround: true}
	move, ok := p.mintroSouthLedgeDescent(s, quake.UserCmd{Msec: 100})
	if !ok || move.Forward <= 0 || move.Side <= 0 || move.Up != 0 {
		t.Fatalf("expected a supported southeast walk from the stalled ledge, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{-656.375, -2255.25, 653.125}
	if move, ok := p.mintroSouthLedgeDescent(s, quake.UserCmd{Msec: 100}); !ok || move.Forward >= 0 || move.Side >= 0 {
		t.Fatalf("expected to rejoin the slope from its east edge, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{-719.375, -2260.875, 648.125}
	if move, ok := p.mintroSouthLedgeDescent(s, quake.UserCmd{Msec: 100}); !ok || move.Forward >= 0 || move.Side != 0 {
		t.Fatalf("expected to reach the lower corridor before turning, got %+v (%t)", move, ok)
	}
	p.World.Campaign.State = "approach_exit"
	s.Self = quake.Vec3{-1847.375, 486.625, 792.125}
	if move, ok := p.mintroUpperGalleryDescent(s, quake.UserCmd{Msec: 100}); !ok || move.Forward <= 0 || move.Side <= 0 || move.Up != 0 {
		t.Fatalf("expected a supported approach to the upper gallery tread, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{-1835.125, 444.875, 792.125}
	if move, ok := p.mintroUpperGalleryDescent(s, quake.UserCmd{Msec: 100}); !ok || move.Side >= 0 || move.Up != 0 {
		t.Fatalf("expected to align with the tread from the inside corner, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{-1756.875, 478, 760.125}
	if move, ok := p.mintroUpperGalleryDescent(s, quake.UserCmd{Msec: 100}); !ok || move.Side >= 0 || move.Up != 0 {
		t.Fatalf("expected to descend the upper gallery stairs, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{-1756.5, 424.625, 792.125}
	if move, ok := p.mintroUpperGalleryDescent(s, quake.UserCmd{Msec: 100}); !ok || move.Side >= 0 || move.Up != 0 {
		t.Fatalf("expected to join the stairs from the south approach, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{-1760, 841.875, 632.125}
	if move, ok := p.mintroUpperGalleryDescent(s, quake.UserCmd{Msec: 100}); !ok || move.Side >= 0 || move.Up != 0 {
		t.Fatalf("expected to descend the second flight, got %+v (%t)", move, ok)
	}
	p.World.Campaign.Exit = &quake.MapExit{Model: 20, Center: quake.Vec3{-2746, 1408, 526},
		Min: quake.Vec3{-2752, 1328, 448}, Max: quake.Vec3{-2740, 1488, 604}}
	s.Self = quake.Vec3{-2525.5, 1376.625, 495.5}
	if move, ok := p.mintroExitRamp(s, quake.UserCmd{Msec: 100}); !ok || move.Side >= 0 || move.Up != 0 {
		t.Fatalf("expected an approach to the supported exit ramp, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{-2749, 1391.875, 488.125}
	s.DeltaAngles[1] = -32768
	cmd := quake.UserCmd{Msec: 100, Yaw: -18236}
	if move, ok := p.mintroExitRamp(s, cmd); !ok || move.Yaw != 0 || move.Forward != 0 || move.Side != 0 {
		t.Fatalf("expected the player inside the directional exit to face west, got %+v (%t)", move, ok)
	}
}

func TestMintroGalleryClearsClosedDoorCorner(t *testing.T) {
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "mintro")
	if err != nil {
		t.Skipf("requires mintro BSP: %v", err)
	}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit",
		Campaign: &CampaignDecision{State: "approach_mintro_stairs"}}}
	s := quake.Snapshot{Map: "mintro", Self: quake.Vec3{-1259.125, -1616.125, 712.125}, Health: 13, OnGround: true,
		Movers: []quake.Mover{{Model: 6, Solid: 31, SolidKnown: true}}}
	cmd := quake.UserCmd{Msec: 100}
	move, ok := p.mintroGalleryDoorCorner(s, cmd)
	if !ok || move.Forward >= 0 || move.Side >= 0 || move.Up != 0 {
		t.Fatalf("expected a supported northwest walk around the door, got %+v (%t)", move, ok)
	}
	s.Movers[0].Origin[2] = 128
	if _, ok := p.mintroGalleryDoorCorner(s, cmd); ok {
		t.Fatal("an open door should leave route movement in control")
	}
}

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
