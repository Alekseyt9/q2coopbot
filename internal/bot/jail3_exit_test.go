package bot

import (
	"os"
	"path/filepath"
	"testing"

	"q2coopbot/internal/quake"
)

func TestCampaignKeepsPrisonersOutOfCombatTargets(t *testing.T) {
	prisoner := quake.Object{ID: 146, Class: "monster_insane"}
	hostile := quake.Object{ID: 339, Class: "monster_berserk"}
	s := quake.Snapshot{Map: "jail3", Health: 100,
		Enemies: []quake.Object{prisoner, hostile}, CollisionBodies: []quake.Object{prisoner}}
	p := Planner{Campaign: true}
	p.update(s, t.TempDir())
	got := p.World.Snapshot
	if len(got.Enemies) != 1 || got.Enemies[0].ID != hostile.ID {
		t.Fatalf("unexpected combat targets: %v", got.Enemies)
	}
	if len(got.CollisionBodies) != 1 || got.CollisionBodies[0].ID != prisoner.ID || s.Enemies[0].ID != prisoner.ID {
		t.Fatal("filter must preserve collision bodies and the input snapshot")
	}
}

func TestJail3SecurityExitRoutesFromJail2Arrival(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	geometry, err := quake.LoadMap(root, "jail3")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(filepath.Join(root, "maps", "jail3.aas"))
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{
		Nav: nav, World: World{Geometry: &geometry},
		Campaign: true, CampaignRoute: []string{"jail3", "security"},
	}
	s := quake.Snapshot{Map: "jail3", Self: quake.Vec3{-832, -1640, 840.125}, Health: 100, OnGround: true}
	goal, ok := p.campaignGoal(s)
	if !ok {
		t.Fatal("expected a campaign goal")
	}
	if route, reachable := nav.Route(s.Self, goal); !reachable || len(route) == 0 {
		t.Fatalf("no route from jail2 arrival to security contact %v", goal)
	}
}

func TestJail3ReturnGuardKeepsAimAndAttack(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "jail3")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{Campaign: true, campaignDestination: "security", World: World{Geometry: &g}}
	s := quake.Snapshot{Map: "jail3", Self: quake.Vec3{-822.5, -1726.125, 840.125}, Health: 94, OnGround: true,
		SelfVelocity: quake.Vec3{-20, -145, 0}}
	cmd := quake.UserCmd{Yaw: 16384, Pitch: 950, Forward: -190, Buttons: 1, Msec: 100}
	move := p.guardJail3ReturnExit(s, cmd)
	if move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch || move.Buttons != cmd.Buttons || move.Forward <= 0 {
		t.Fatalf("expected a step away from the trigger with the shot intact: %+v", move)
	}
	if next := p.guardJail3ReturnExit(s, move); next != move {
		t.Fatalf("guard changed a command already moving into the corridor: %+v", next)
	}
	p.campaignDestination = "jail2"
	if got := p.guardJail3ReturnExit(s, cmd); got != cmd {
		t.Fatal("guard blocked an intentional return to jail2")
	}
}

func TestJail3GalleryCornerUsesSupportedDiagonal(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "jail3")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{Campaign: true, campaignDestination: "security",
		World: World{Geometry: &g, Goal: "reach_level_exit"}}
	s := quake.Snapshot{Map: "jail3", Self: quake.Vec3{-890.625, -937.25, 912.125}, Health: 100, OnGround: true}
	move, ok := p.jail3GalleryCorner(s, quake.UserCmd{Msec: 100, Up: 200})
	if !ok || move.Yaw != 8192 || move.Forward <= 0 || move.Up != 0 ||
		p.World.Command.MoveSource != "jail3_gallery_corner" {
		t.Fatalf("want supported diagonal out of gallery corner, got %+v (accepted=%t)", move, ok)
	}
	for _, trial := range []struct {
		self quake.Vec3
		yaw  int16
	}{
		{quake.Vec3{-767.5, -935.875, 912.125}, -32768},
		{quake.Vec3{-665.875, -653.125, 792.125}, 0},
	} {
		s.Self = trial.self
		move, ok := p.jail3GalleryCorner(s, quake.UserCmd{Msec: 100, Up: 200})
		if !ok || move.Yaw != trial.yaw || move.Forward <= 0 || move.Up != 0 {
			t.Fatalf("want supported stair movement from %v, got %+v (accepted=%t)", trial.self, move, ok)
		}
	}
}

func TestJail3SupportedStairStepChecksLanding(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "jail3")
	if err != nil {
		t.Fatal(err)
	}
	target := quake.Vec3{-512, -268, 728}
	p := Planner{Campaign: true, campaignDestination: "security",
		World: World{Geometry: &g, Goal: "reach_level_exit", Route: []quake.Waypoint{{Position: target, Kind: 2}}}}
	s := quake.Snapshot{Map: "jail3", Self: quake.Vec3{-512.75, -278.25, 744.125}, Health: 100, OnGround: true}
	move, ok := p.jail3SupportedStairStep(s, quake.UserCmd{Msec: 100}, target)
	if !ok || move.Forward <= 0 || move.Up != 0 {
		t.Fatalf("expected a grounded step onto the next tread, got %+v and %t", move, ok)
	}
	target[2] = s.Self[2] - 64
	if _, ok := p.jail3SupportedStairStep(s, quake.UserCmd{Msec: 100}, target); ok {
		t.Fatal("accepted a drop beyond the stair step height")
	}
}
