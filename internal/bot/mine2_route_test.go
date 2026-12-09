package bot

import (
	"os"
	"path/filepath"
	"testing"

	"q2coopbot/internal/quake"
)

func TestMine2EntryLedgeRejoinsHealthRoute(t *testing.T) {
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "mine2")
	if err != nil {
		t.Skipf("requires mine2 BSP: %v", err)
	}
	p := Planner{goalPoint: quake.Vec3{1388, -264, -91.75}, World: World{Geometry: &g, Goal: "recover_health",
		Campaign: &CampaignDecision{State: "activate_mine2_machinery"}}}
	s := quake.Snapshot{Map: "mine2", Self: quake.Vec3{1104.625, -196.125, -63.875}, Health: 16, OnGround: true}
	cmd := quake.UserCmd{Msec: 100, Buttons: 1}
	if move, ok := p.mine2EntryLedge(s, cmd); !ok || move.Forward <= 0 || move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw {
		t.Fatalf("expected a supported step toward health while keeping aim, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{1052.875, -195, -63.875}
	if move, ok := p.mine2EntryLedge(s, cmd); !ok || move.Forward != 0 || move.Side <= 0 {
		t.Fatalf("expected to align beside the west end of the ledge, got %+v (%t)", move, ok)
	}
	p.goalPoint[0] = 900
	if _, ok := p.mine2EntryLedge(s, cmd); ok {
		t.Fatal("an item behind the player should retain its own route")
	}
}

func TestMine2EastGalleryDescendsOnSupportedTreads(t *testing.T) {
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "mine2")
	if err != nil {
		t.Skipf("requires mine2 BSP: %v", err)
	}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit",
		Campaign: &CampaignDecision{State: "activate_mine2_machinery"}}}
	s := quake.Snapshot{Map: "mine2", Self: quake.Vec3{2204.25, 800.5, -287.875}, Health: 100, OnGround: true}
	if move, ok := p.mine2EastGalleryStairs(s, quake.UserCmd{Msec: 100}); !ok || move.Side >= 0 || move.Up != 0 {
		t.Fatalf("expected a supported northbound descent, got %+v (%t)", move, ok)
	}
}

func TestMine2LowerGalleryLipRejoinsSwitchRoute(t *testing.T) {
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "mine2")
	if err != nil {
		t.Skipf("requires mine2 BSP: %v", err)
	}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit",
		Campaign: &CampaignDecision{State: "activate_mine2_machinery"}}}
	s := quake.Snapshot{Map: "mine2", Self: quake.Vec3{1623.5, 1248.375, -551.375}, Health: 51, OnGround: true}
	cmd := quake.UserCmd{Msec: 100}
	if move, ok := p.mine2LowerGalleryLip(s, cmd); !ok || move.Side <= 0 || move.Up != 0 {
		t.Fatalf("expected a supported descent past the lip, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{1628, 1196, -568.8}
	if move, ok := p.mine2LowerGalleryLip(s, cmd); !ok || move.Forward >= 0 || move.Up != 0 {
		t.Fatalf("expected to move west on the lower side of the lip, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{1304.125, 997.625, -531.875}
	if move, ok := p.mine2GalleryRampDescent(s, cmd); !ok || move.Side <= 0 || move.Up != 0 {
		t.Fatalf("expected to descend south from the lower gallery ledge, got %+v (%t)", move, ok)
	}
}

func TestMine2LowerLiftRealignsAtTheLowestStop(t *testing.T) {
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "mine2")
	if err != nil {
		t.Skipf("requires mine2 BSP: %v", err)
	}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit",
		Campaign: &CampaignDecision{State: "descend_mine2_lower_lift"}}}
	s := quake.Snapshot{Map: "mine2", Self: quake.Vec3{487, -434.25, -521.75}, Health: 100, OnGround: true,
		Movers: []quake.Mover{{Model: 1, Origin: quake.Vec3{97, -511, -577.875}, SolidKnown: true, Solid: 31}}}
	fire := quake.UserCmd{Pitch: 300, Buttons: 1, Msec: 100}
	if move, ok := p.mine2LiftMove(s, fire); !ok || move.Forward >= 0 || move.Buttons != fire.Buttons || move.Pitch != fire.Pitch {
		t.Fatalf("want to align west across the lowered platform while firing, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{229, -425.75, -522.875}
	s.Movers[0].Origin[2] = -579
	if move, ok := p.mine2LiftMove(s, fire); !ok || move.Forward <= 0 || move.Buttons != fire.Buttons {
		t.Fatalf("want to recover east from the confirmed platform after a combat strafe, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{309.375, -400.125, -326.875}
	s.Movers[0].Origin[2] = -383
	if move, ok := p.mine2LiftMove(s, fire); !ok || move.Side <= 0 || move.Buttons != fire.Buttons {
		t.Fatalf("want to step south away from the adjacent upper-stop button, got %+v (%t)", move, ok)
	}
}

func TestMine2MiddleLiftRealignsAfterOvershootingOpening(t *testing.T) {
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "mine2")
	if err != nil {
		t.Skipf("requires mine2 BSP: %v", err)
	}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit",
		Campaign: &CampaignDecision{State: "return_mine2_lift"}}}
	s := quake.Snapshot{Map: "mine2", Self: quake.Vec3{16.125, -735.25, -325.5}, Health: 100, OnGround: true,
		Movers: []quake.Mover{{Model: 1, Solid: 31, SolidKnown: true, Origin: quake.Vec3{97, -511, mine2LiftMiddleZ}}}}
	if move, ok := p.mine2LiftMove(s, quake.UserCmd{Msec: 100}); !ok || move.Side != -50 || move.Forward != 0 {
		t.Fatalf("expected a slow northward alignment on the lift, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{8.125, -571.875, -325.5}
	if move, ok := p.mine2LiftMove(s, quake.UserCmd{Msec: 100}); !ok || move.Forward != 50 || move.Side != 0 {
		t.Fatalf("expected to clear the rail from the north side of the lift, got %+v (%t)", move, ok)
	}
}

func TestMine2RoutesToBothMachinerySwitches(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "mine2")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(filepath.Join(root, "maps", "mine2.aas"))
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{Campaign: true, CampaignRoute: []string{"mine2", "mine3"}, Nav: nav,
		World: World{Geometry: &g, Goal: "reach_level_exit"}}
	s := quake.Snapshot{Map: "mine2", Self: quake.Vec3{954, -898, -79.875}, Health: 100, OnGround: true}
	goal, ok := p.campaignGoal(s)
	if !ok || goal != mine2MachinerySwitches[0].stand {
		t.Fatalf("want the first switch from the stock spawn, got %v", goal)
	}
	if _, ok := nav.Route(s.Self, goal); !ok {
		t.Fatal("first switch must be reachable")
	}
	s.Self = goal
	s.Movers = []quake.Mover{{Model: 21, SolidKnown: true, Solid: 31}}
	fire := quake.UserCmd{Pitch: 240, Buttons: 1, Msec: 100}
	move, ok := p.mine2TouchMachinerySwitch(s, fire)
	if !ok || move.Side <= 0 || move.Buttons != fire.Buttons || move.Pitch != fire.Pitch {
		t.Fatalf("want supported contact with the switch while preserving aim and fire, got %+v", move)
	}
	s.Movers[0].Origin[1] = -4
	goal, ok = p.campaignGoal(s)
	if !ok || goal != mine2MachinerySwitches[1].stand {
		t.Fatalf("want the second switch after observing the first pressed, got %v", goal)
	}
	s.Movers = []quake.Mover{{Model: 22, SolidKnown: true, Solid: 31, Origin: quake.Vec3{0, -4, 0}}}
	if _, active := p.mine2MachineryGoal(s); active {
		t.Fatal("the switches should both be remembered when the first leaves visibility")
	}
	if goal, ok := p.campaignGoal(s); !ok || goal != mine2LiftDock {
		t.Fatalf("want to return to the lift after both switches are pressed, got %v", goal)
	}
	p.World.Campaign.State = "activate_mine2_machinery"
	p.World.Navigation = "unreachable"
	s.Self = quake.Vec3{662, -628.25, -78.875}
	s.Movers = []quake.Mover{{Model: 1, SolidKnown: true, Solid: 31, Origin: quake.Vec3{97, -511, -135}}}
	move, ok = p.mine2RejoinFromLift(s, fire)
	if !ok || move.Side <= 0 || move.Buttons != fire.Buttons {
		t.Fatalf("want to align to the dock while preserving the shot, got %+v", move)
	}
	p.World.Campaign.State = "return_mine2_lift"
	s.Self = mine2LiftDock
	move, ok = p.mine2LiftMove(s, fire)
	if !ok || move.Forward >= 0 || p.World.Command.MoveSource != "mine2_lift_board" {
		t.Fatalf("want supported boarding from the upper dock, got %+v", move)
	}
	s.Self = mine2LiftConsole
	s.Movers = append(s.Movers, quake.Mover{Model: 40, SolidKnown: true, Solid: 31})
	move, ok = p.mine2LiftMove(s, fire)
	if !ok || move.Side >= 0 || p.World.Command.MoveSource != "mine2_lift_middle_button" {
		t.Fatalf("want supported contact with the middle-floor button from the deck, got %+v", move)
	}
	s.Self = quake.Vec3{352, -408, -200.875}
	s.Movers[0].Origin[2] = -257
	move, ok = p.mine2LiftMove(s, fire)
	if !ok || move.Forward != 0 || move.Side != 0 || p.World.Command.MoveSource != "mine2_lift_ride" {
		t.Fatalf("want to wait on the moving lift, got %+v", move)
	}
	s.Self = quake.Vec3{352, -402, -325.5}
	s.Movers[0].Origin[2] = -381.625
	move, ok = p.mine2LiftMove(s, fire)
	if !ok || move.Forward >= 0 || p.World.Command.MoveSource != "mine2_lift_middle_exit" {
		t.Fatalf("want supported movement towards the middle landing, got %+v", move)
	}
	s.Self = quake.Vec3{-9.125, -646.625, -319.875}
	move, ok = p.mine2LiftMove(s, fire)
	if !ok || move.Forward != 0 || move.Side <= 0 {
		t.Fatalf("want to align on the raised middle threshold, got %+v", move)
	}
	s.Self = quake.Vec3{-167.125, -665.75, -335.875}
	goal, ok = p.campaignGoal(s)
	if !ok || !p.mine2LiftExited || goal == mine2LiftDock {
		t.Fatalf("want to resume the exit route from the fixed landing, got %v", goal)
	}
	if _, ok := nav.Route(s.Self, goal); !ok {
		t.Fatalf("exit %v must be reachable from the middle landing", goal)
	}
	p.mine2LiftExited = false
	s.Self = quake.Vec3{-299.25, -715.625, -335.875}
	goal, ok = p.campaignGoal(s)
	if !ok || !p.mine2LiftExited || goal == mine2LiftDock {
		t.Fatalf("want to resume the exit route from the wider fixed landing, got %v", goal)
	}
	if _, ok := nav.Route(s.Self, goal); !ok {
		t.Fatalf("exit %v must be reachable from the wider middle landing", goal)
	}
	p.mine2Switches = [2]bool{}
	s.Self = mine2LiftDock
	s.Movers = []quake.Mover{{Model: 40, SolidKnown: true, Solid: 31}, {Model: 12, SolidKnown: true, Solid: 31}}
	if _, active := p.mine2MachineryGoal(s); !active {
		t.Fatal("the upper console must remain locked while its cover is present")
	}
	s.Movers = s.Movers[:1]
	if _, active := p.mine2MachineryGoal(s); active {
		t.Fatal("the exposed upper console should make the already activated machinery usable")
	}
}
