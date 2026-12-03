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
}
