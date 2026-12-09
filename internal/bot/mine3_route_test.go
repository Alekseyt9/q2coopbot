package bot

import (
	"os"
	"path/filepath"
	"testing"

	"q2coopbot/internal/quake"
)

func TestMine3ResourceDetourAvoidsReturnToMine2(t *testing.T) {
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "mine3")
	if err != nil {
		t.Skipf("requires mine3 BSP: %v", err)
	}
	p := Planner{Campaign: true, campaignDestination: "fact1", World: World{Geometry: &g}}
	s := quake.Snapshot{Map: "mine3", Health: 100}
	item := quake.Object{ID: 425, Class: "ammo_grenades"}
	at := quake.Vec3{-764.25, -2887.875, -348.25}
	if p.resourceDetourAllowed(s, item, at, true) ||
		p.World.ResourceRisk == nil || p.World.ResourceRisk.Reason != "campaign_return_trigger" {
		t.Fatalf("want remembered grenades deferred at the return trigger, got %+v; exits %+v", p.World.ResourceRisk, g.Exits())
	}
	if !p.resourceDetourAllowed(s, item, quake.Vec3{-876, -2372, -359.75}, false) {
		t.Fatal("an ammo pickup outside the return trigger must remain available")
	}
	p.campaignDestination = "mine2"
	if !p.resourceDetourAllowed(s, item, at, true) {
		t.Fatal("the intended return to mine2 must remain available")
	}
}

func TestMine3ReturnExitGuardRejoinsGalleryWithAim(t *testing.T) {
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "mine3")
	if err != nil {
		t.Skipf("requires mine3 BSP: %v", err)
	}
	p := Planner{Campaign: true, campaignDestination: "fact1", World: World{Geometry: &g}}
	s := quake.Snapshot{Map: "mine3", Self: quake.Vec3{-754.5, -2862.375, -359.875}, Health: 38, OnGround: true}
	cmd := quake.UserCmd{Forward: 400, Up: 200, Buttons: 1, Msec: 100}
	move := p.guardMine3ReturnExit(s, cmd)
	if move.Side >= 0 || move.Up != 0 || move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw {
		t.Fatalf("want a grounded step north with the original aim and shot, got %+v", move)
	}
}

func TestMine3EntryLipCrossesOnLowerSide(t *testing.T) {
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "mine3")
	if err != nil {
		t.Skipf("requires mine3 BSP: %v", err)
	}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit",
		Campaign: &CampaignDecision{State: "lower_mine3_access_bridge"}}}
	s := quake.Snapshot{Map: "mine3", Self: quake.Vec3{-679.125, -2602.25, -343}, Health: 100, OnGround: true}
	cmd := quake.UserCmd{Msec: 100}
	if move, ok := p.mine3EntryLip(s, cmd); !ok || move.Side >= 0 || move.Up != 0 {
		t.Fatalf("expected to align on the lower side of the lip, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{-679, -2598, -351.875}
	if move, ok := p.mine3EntryLip(s, cmd); !ok || move.Forward <= 0 || move.Up != 0 {
		t.Fatalf("expected a supported crossing onto the lower corridor, got %+v (%t)", move, ok)
	}
}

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
	s.Self = quake.Vec3{-371.375, -2177.5, -391.875}
	walk := quake.UserCmd{Up: 200, Msec: 100}
	if move, ok := p.mine3BridgeStairDescent(s, walk); !ok || move.Side >= 0 || move.Up != 0 {
		t.Fatalf("want a grounded step north down the bridge stairs, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{-304.75, -2023.875, -500.125}
	s.Movers = []quake.Mover{{Model: 58, SolidKnown: true, Solid: 31, Origin: quake.Vec3{.125, 0, 0}},
		{Model: 4, SolidKnown: true, Solid: 31}, {Model: 15, SolidKnown: true, Solid: 31}}
	fire := quake.UserCmd{Pitch: 240, Buttons: 1, Msec: 100}
	move, ok := p.mine3BridgeSlopeMove(s, fire)
	if !ok || move.Forward <= 0 || move.Side >= 0 || move.Pitch != fire.Pitch || move.Buttons != fire.Buttons {
		t.Fatalf("want supported movement northeast across the slope while firing, got %+v", move)
	}
	s.Self = quake.Vec3{-304.75, -2069, -500.125}
	if move, ok := p.mine3BridgeSlopeMove(s, fire); !ok || move.Side >= 0 || move.Buttons != fire.Buttons {
		t.Fatalf("want to enter the same supported slope from the earlier obstruction, got %+v (%t)", move, ok)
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

func TestMine3ReturnsToBoreholeOnlyAfterLoweringBridge(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	g, err := quake.LoadMap(root, "mine3")
	if err != nil {
		t.Skipf("requires mine3 BSP: %v", err)
	}
	nav, err := quake.LoadAAS(filepath.Join(root, "maps", "mine3.aas"))
	if err != nil {
		t.Skipf("requires mine3 AAS: %v", err)
	}
	route := []string{"mine2", "mine3", "mine2", "mine3", "mine4", "mine3", "fact1"}
	p := Planner{Campaign: true, CampaignRoute: route, campaignRouteIndex: 1, Nav: nav,
		World: World{Geometry: &g, Goal: "reach_level_exit"}}
	s := quake.Snapshot{Map: "mine3", Self: mine3BridgeSwitch, Health: 100, OnGround: true}
	if goal, ok := p.campaignGoal(s); !ok || goal != mine3BridgeSwitch || !p.mine3ReturnUnwanted(s) {
		t.Fatalf("want switch before the upper return trigger, got %v (%t)", goal, ok)
	}
	s.Movers = []quake.Mover{{Model: 20, SolidKnown: true, Solid: 31, Angles: quake.Vec3{270, 0, 0}},
		{Model: 55, SolidKnown: true, Solid: 31}}
	goal, ok := p.campaignGoal(s)
	if !ok || p.World.Campaign.State != "return_mine3_to_borehole" || p.mine3ReturnUnwanted(s) ||
		p.World.Campaign.Exit.Destination != "mine2$mine3b" {
		t.Fatalf("want the native upper return after the bridge moves, got %v (%t), %+v", goal, ok, p.World.Campaign)
	}
	if _, ok := nav.Route(s.Self, goal); !ok {
		t.Fatalf("want a route back from the bridge lever to %v", goal)
	}
	p.campaignRouteIndex = 0
	if got := p.drillingAreaExitModel("mine2", "mine3"); got != 45 {
		t.Fatalf("want upper entrance on the first pass, got %d", got)
	}
	p.campaignRouteIndex = 2
	if got := p.drillingAreaExitModel("mine2", "mine3"); got != 44 {
		t.Fatalf("want lower entrance on return, got %d", got)
	}
}

func TestMine3LowerEntranceShootsOnlyObservedFuseAndWaitsForRamp(t *testing.T) {
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "mine3")
	if err != nil {
		t.Skipf("requires mine3 BSP: %v", err)
	}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit",
		Campaign: &CampaignDecision{State: mine3FuseGoalState}}}
	s := quake.Snapshot{Map: "mine3", Self: mine3FuseEntry, Health: 100, OnGround: true, Weapon: "Blaster",
		Movers: []quake.Mover{{ID: 361, Model: 36, SolidKnown: true, Solid: 31},
			{ID: 363, Model: 38, SolidKnown: true, Solid: 31},
			{ID: 390, Model: 57, Origin: quake.Vec3{272, -2544, -564}, SolidKnown: true, Solid: 31}}}
	cmd := quake.UserCmd{Forward: 200, Msec: 100}
	if move, ok := p.mine3LowerEntranceMove(s, cmd); !ok || move.Buttons&1 == 0 || move.Forward != 0 ||
		p.World.Command.AimPoint == nil || (*p.World.Command.AimPoint)[0] != 458 {
		t.Fatalf("want a shot at the first observed fuse from the lower entrance, got %+v (%t)", move, ok)
	}
	s.Movers = s.Movers[1:]
	if _, ok := p.mine3LowerEntranceMove(s, cmd); !ok || (*p.World.Command.AimPoint)[0] != 86 {
		t.Fatal("want the other observed fuse after the first disappears")
	}
	s.Movers = s.Movers[1:]
	if _, state, ok := p.mine3LowerEntranceGoal(s); !ok || state != mine3FuseGoalState {
		t.Fatal("fuse absence alone must not open the path")
	}
	s.Movers[0].Angles[2] = 50
	if _, state, ok := p.mine3LowerEntranceGoal(s); !ok || state != mine3FuseRampState {
		t.Fatal("want to enter after the ramp reaches its opened angle")
	}
}

func TestMine3DrillWaitsForTheShaftToClear(t *testing.T) {
	p := Planner{}
	s := quake.Snapshot{Map: "mine3", Frame: 100}
	if _, state := p.mine3DrillGoal(s); state != mine3DrillSwitchState {
		t.Fatal("want to reach the trigger before the drill has moved")
	}
	s.Movers = []quake.Mover{{Model: 21, Angles: quake.Vec3{19.6875, 0, 0}, SolidKnown: true, Solid: 31}}
	if goal, state := p.mine3DrillGoal(s); state != mine3DrillWaitState || goal != mine3DrillBackoff {
		t.Fatal("want to back off as soon as the lever starts moving")
	}
	s.Movers[0].Angles[0] = 60
	p.mine3DrillGoal(s)
	s.Frame += 114
	if _, state := p.mine3DrillGoal(s); state != mine3DrillWaitState {
		t.Fatal("want to wait through the authored drill sequence")
	}
	s.Frame++
	if goal, state := p.mine3DrillGoal(s); goal != mine3DrillShaftRim || state != mine3DrillShaftState {
		t.Fatal("want to approach the shaft after the drill sequence")
	}
}

func TestMine3DrillSwitchRoutesFromTheFuseRamp(t *testing.T) {
	nav, err := quake.LoadAAS("../../workspace/runtime/q2go/baseq2/maps/mine3.aas")
	if err != nil {
		t.Skipf("requires mine3 AAS: %v", err)
	}
	s := quake.Snapshot{Map: "mine3", Self: quake.Vec3{256.125, -2339.5, -599.875}}
	p := Planner{}
	goal, state := p.mine3DrillGoal(s)
	if route, ok := nav.Route(s.Self, goal); !ok || len(route) == 0 || state != mine3DrillSwitchState {
		t.Fatalf("want a walking route from the fuse ramp to the drill trigger, got %v (%t) in %s", goal, ok, state)
	}
}
func TestMine3BridgeSwimFollowsDepthAndFacesWaterExit(t *testing.T) {
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "mine3")
	if err != nil {
		t.Skipf("requires mine3 BSP: %v", err)
	}
	p := Planner{World: World{Geometry: &g, Campaign: &CampaignDecision{State: "lower_mine3_access_bridge"},
		Route: []quake.Waypoint{{Kind: 8, Position: quake.Vec3{-656, 89.2, -741}}}}}
	s := quake.Snapshot{Map: "mine3", Self: quake.Vec3{-651.625, 99.5, -647.875}, Health: 100}
	cmd := quake.UserCmd{Msec: 100, Buttons: 1}
	if move, ok := p.mine3BridgeSwim(s, cmd); !ok || move.Side <= 0 || move.Up != 0 || move.Buttons != 1 {
		t.Fatalf("want to clear the shallow shelf before diving, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{-656, 100.125, -706}
	if move, ok := p.mine3BridgeSwim(s, cmd); !ok || move.Up >= 0 || move.Buttons != 1 {
		t.Fatalf("want to dive toward the recorded swim reach while preserving fire, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{-440.125, -17.5, -627}
	s.DeltaAngles = [3]int16{32, 404, 0}
	if move, ok := p.mine3BridgeWaterExit(s, cmd); !ok || move.Yaw != -404 || move.Pitch != -32 || move.Forward <= 0 {
		t.Fatalf("want to face the water-jump lip directly, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{-423.125, -15.875, -576.125}
	if move, ok := p.mine3BridgeLadder(s, cmd); !ok || move.Pitch != -8224 || move.Forward <= 0 {
		t.Fatalf("want to look up and walk into the ladder brush, got %+v (%t)", move, ok)
	}
}
