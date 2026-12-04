package bot

import (
	"os"
	"testing"

	"q2coopbot/internal/quake"
)

func TestWarehouseEntryRampRejoinsFromSlope(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires ware1 BSP")
	}
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "ware1", Self: quake.Vec3{-2423.625, -11.75, -214.625},
		Health: 93, OnGround: true, PMStateKnown: true, PMFlags: 4, Gravity: 800}
	p := Planner{CampaignRoute: []string{"ware1", "bunk1", "ware2"},
		World: World{Geometry: &g, Goal: "reach_level_exit",
			Route: []quake.Waypoint{{Kind: 2, ToArea: 1901, Position: quake.Vec3{-2328, -49.1, -208}}}}}
	fire := quake.UserCmd{Msec: 100, Yaw: 1000, Pitch: 300, Buttons: 1}
	move, ok := p.ware1EntryRampRejoin(s, fire)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] <= 0 ||
		move.Yaw != fire.Yaw || move.Pitch != fire.Pitch || move.Buttons != fire.Buttons {
		t.Fatalf("want movement along the ramp with aim and fire preserved, got %+v and %+v", move, p.World.Command)
	}
}

func TestWarehouseShortcutButtonReachableFromUpperDeck(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("requires ware1 BSP/AAS")
	}
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(root + "/maps/ware1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "ware1", Frame: 11000, Health: 42, OnGround: true,
		Self: quake.Vec3{-1222.625, -457.25, 88.125}, Movers: []quake.Mover{{Model: 95, SolidKnown: true, Solid: 31}}}
	p := &Planner{Campaign: true, Nav: n, World: World{Geometry: &g}}
	d := p.ware1ShortcutDependency(s)
	if d == nil || d.DoorModel != 95 || d.Activation.Trigger.Model != 100 {
		t.Fatalf("no shortcut dependency from the upper deck: %+v", d)
	}
	p.campaignDependency = d
	route, ok := p.campaignDependencyNavigator(s).Route(s.Self, d.Goal)
	if !ok || len(route) == 0 || route[0].Kind != 2 || route[0].Position[2] < s.Self[2]-18 {
		t.Fatalf("button route requires dropping off the deck: %v", route)
	}
	d.ButtonMoved = true
	s.Frame += 500
	p.World.Campaign = &CampaignDecision{}
	if _, ok, pending := p.campaignDependencyGoal(s); !ok || !pending || p.campaignDependency != d {
		t.Fatalf("lost the activated shortcut while the floor trigger was still pending: %+v", p.campaignDependency)
	}
}

func TestWarehouseShortcutResumesFromRaisedLift(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/ware1.aas"); os.IsNotExist(err) {
		t.Skip("requires ware1 BSP/AAS")
	}
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(root + "/maps/ware1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "ware1", Frame: 3275, Health: 94, Gravity: 800, OnGround: true,
		Self: quake.Vec3{-1211.75, -464.125, 88.125}, Movers: []quake.Mover{
			{Model: 95, Solid: 31, SolidKnown: true},
			{Model: 99, Solid: 31, SolidKnown: true},
			{Model: 100, Solid: 31, SolidKnown: true, Origin: quake.Vec3{-10, 0, 0}},
		}}
	p := &Planner{Campaign: true, Nav: n, campaignDependencyRetry: s.Frame + 50,
		World: World{Geometry: &g, Goal: "reach_level_exit", Snapshot: s}}
	d := p.ware1ShortcutDependency(s)
	if d == nil || !d.ButtonMoved || d.DoorModel != 95 || d.ProbeFrom[2] > -95 {
		t.Fatalf("want the already enabled floor trigger from the raised lift, got %+v", d)
	}
	p.campaignDependency = d
	p.goalPoint = d.ProbeFrom
	if _, ok := p.ware1LeaveShortcutLift(s, quake.UserCmd{Msec: 100}); !ok ||
		p.World.Command.MoveSource != "ware1_shortcut_lift_approach" || p.jump != nil {
		t.Fatal("resumed objective did not move along the supported platform")
	}
	s.Self[0] = -1224
	p.World.Snapshot = s
	if _, ok := p.ware1LeaveShortcutLift(s, quake.UserCmd{Msec: 100}); !ok || p.jump == nil {
		t.Fatal("resumed objective did not allow the checked descent from its approach")
	}
	s.Movers[2].Origin = quake.Vec3{}
	if p.ware1ShortcutDependency(s) != nil {
		t.Fatal("an unpressed button must not bypass the retry delay")
	}
}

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

func TestWarehouseHealthRouteCannotTriggerPrematureReturn(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires ware1 BSP")
	}
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "ware1", Self: quake.Vec3{-2882, -590.25, 24.125},
		SelfVelocity: quake.Vec3{-270, -127.5, 0}, OnGround: true,
		Health: 42, Gravity: 800, PMStateKnown: true, PMFlags: 4}
	p := Planner{CampaignRoute: []string{"ware1", "bunk1", "ware2"},
		healthActive: true, healthTarget: quake.Vec3{-2504, -296, 24.125},
		World: World{Geometry: &g, Goal: "recover_health"}}
	cmd := quake.UserCmd{Msec: 100, Yaw: -32768, Pitch: 300, Forward: 342, Buttons: 1}
	move := p.ware1AvoidPrematureReturn(s, cmd)
	step := predictCombatGroundStep(s, move)
	if step == nil || step.Displacement[0] <= 0 || p.healthActive ||
		move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch {
		t.Fatalf("want to abandon the hazardous detour and aim while moving east, got %+v and %+v", move, p.World.Command)
	}
	p.ware1Cubes.flagPicked = true
	if got := p.ware1AvoidPrematureReturn(s, cmd); got != cmd {
		t.Fatalf("the acquired campaign cube must permit return, got %+v", got)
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
