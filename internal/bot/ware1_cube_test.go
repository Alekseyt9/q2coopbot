package bot

import (
	"os"
	"testing"

	"q2coopbot/internal/quake"
)

func TestWare1CubePickupConfirmsAfterLeavingContact(t *testing.T) {
	cube := quake.Vec3{-8, -528, -103.625}
	near := quake.Snapshot{Frame: 19, Health: 100, Self: quake.Vec3{-14.625, -501.375, -103.875}}
	confirmed := quake.Snapshot{Frame: 20, Health: 100, Self: quake.Vec3{-31.875, -480.125, -103.875},
		InventoryKnown: true, Inventory: []quake.InventoryItem{{Name: "Power Cube", Count: 1}}}
	var progress ware1CubeProgress
	if progress.observePickup(near, cube) || !progress.observePickup(confirmed, cube) {
		t.Fatal("expected inventory confirmation just after the bot left the pickup")
	}
	progress = ware1CubeProgress{}
	progress.observePickup(near, cube)
	if progress.observePickup(confirmed, quake.Vec3{120, -528, -103.625}) {
		t.Fatal("assigned the inventory change to a different cube")
	}
}

func TestWare1CubeRouteFindsTheLowerCrate(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/ware1.aas"); os.IsNotExist(err) {
		t.Skip("requires ware1 BSP/AAS")
	}
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(root + "/maps/ware1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "ware1", Self: quake.Vec3{-1253.5, -149.75, 56.125}, OnGround: true, Health: 87, Gravity: 800}
	p := Planner{Nav: nav, goalPoint: quake.Vec3{-480, -208, 88.375},
		World: World{Geometry: &g, Goal: "reach_level_exit", Snapshot: s, Campaign: &CampaignDecision{State: "collect_ware1_power_cube"},
			Route: []quake.Waypoint{{Position: quake.Vec3{-1255, -149, 56}, Kind: 7, ToArea: 1301}}}}
	if !p.planWare1CubeCrateDrop(s) || p.jump == nil || !p.jump.drop || p.jump.landing[0] >= s.Self[0]-16 || p.jump.landing[2] > 26 {
		t.Fatalf("expected a verified westward drop to the next crate, got %+v", p.jump)
	}
}

func TestWare1CubeServiceStairsTakesCheckedStep(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires ware1 BSP")
	}
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "ware1", Self: quake.Vec3{644.375, -953.875, -167.875}, OnGround: true, Health: 99}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: "collect_ware1_power_cube"},
		Route: []quake.Waypoint{{Position: quake.Vec3{640, -940, -184}, Kind: 2, ToArea: 2211}}}}
	cmd := quake.UserCmd{Msec: 100, Buttons: 1}
	if move, ok := p.ware1CubeServiceStairs(s, cmd); !ok || move.Side >= 0 || move.Up != 0 || move.Buttons != cmd.Buttons {
		t.Fatalf("expected a supported walking step and the original shot, got %+v %t", move, ok)
	}
	p.World.Route[0].Position[1] = -980
	if _, ok := p.ware1CubeServiceStairs(s, cmd); ok {
		t.Fatal("descended while the requested route led uphill")
	}
}

func TestWare1ReturnDoorApproachAlignsWithCabinetOpening(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires ware1 BSP")
	}
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "ware1", Health: 69, Gravity: 800, OnGround: true,
		Self: quake.Vec3{264.125, 159.875, 24.125}}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit"},
		ware1Cubes: ware1CubeProgress{flagPicked: true}}
	cmd := quake.UserCmd{Msec: 100}
	move, ok := p.ware1ReturnDoorApproach(s, cmd)
	if step := predictCombatGroundStep(s, move); !ok || step == nil || step.Displacement[1] <= 0 {
		t.Fatalf("want to align north of the cabinet, got %+v (%t)", move, ok)
	}
	s.Self[1] = 184
	move, ok = p.ware1ReturnDoorApproach(s, cmd)
	if step := predictCombatGroundStep(s, move); !ok || step == nil || step.Displacement[0] >= 0 {
		t.Fatalf("want to go west through the opening, got %+v (%t)", move, ok)
	}
}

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
func TestWare1LowerDoorHopsOntoRaisedBrush(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/ware1.aas"); os.IsNotExist(err) {
		t.Skip("requires ware1 BSP/AAS")
	}
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "ware1", Self: quake.Vec3{-164.25, -2325.625, -199.875}, OnGround: true,
		Health: 99, Frame: 9400, Movers: []quake.Mover{
			{Model: 48, Origin: quake.Vec3{-108, -2272, -220}, Angles: quake.Vec3{90, 0, 0}, Solid: 31, SolidKnown: true},
			{Model: 49, Origin: quake.Vec3{0, 0, 82}, Solid: 31, SolidKnown: true},
		}}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit",
		Route: []quake.Waypoint{{Kind: 2, Position: quake.Vec3{-184, -2168.9, -200}}}}}
	move, ok := p.ware1LowerDoorHop(s, quake.UserCmd{Msec: 100})
	if !ok || move.Up != 0 || p.World.Command.MoveSource != "ware1_lower_door_align" {
		t.Fatalf("want to back up before the door hop, got %+v", move)
	}
	s.Self = quake.Vec3{-164, -2344, -199.875}
	s.Frame++
	p.World.Snapshot = s
	move, ok = p.ware1LowerDoorHop(s, quake.UserCmd{Msec: 100})
	if !ok || move.Up != 200 || move.Msec != 25 || p.jump == nil {
		t.Fatalf("want a checked hop onto the raised door, got %+v", move)
	}
}

func TestWare1ShaftUsesTwoSupportedCrossings(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/ware1.aas"); os.IsNotExist(err) {
		t.Skip("requires ware1 BSP/AAS")
	}
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(root + "/maps/ware1.aas")
	if err != nil {
		t.Fatal(err)
	}
	route, ok := ware1NavigatorWithoutUnsafeReaches(nav).Route(
		quake.Vec3{-170, -2165, -199.875}, quake.Vec3{-480, -208, 88.375})
	if !ok {
		t.Fatal("wanted a route across the shaft")
	}
	for _, crossing := range []struct {
		area    int
		takeoff quake.Vec3
		landing quake.Vec3
	}{
		{3086, quake.Vec3{-561, -2160, -199.875}, quake.Vec3{-561, -2096, -215.875}},
		{3095, quake.Vec3{-561, -1994, -215.875}, quake.Vec3{-561, -1934, -231.875}},
	} {
		s := quake.Snapshot{Map: "ware1", Self: crossing.takeoff, OnGround: true, Health: 100, Frame: 1}
		p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit", Snapshot: s, Route: route}}
		move, ok := p.ware1ShaftHop(s, quake.UserCmd{Msec: 100})
		if !ok || move.Up != 200 || move.Msec != 25 || p.jump == nil || p.jump.landing != crossing.landing {
			t.Fatalf("area %d: wanted a checked jump to %v, got %+v", crossing.area, crossing.landing, move)
		}
	}
}

func TestWare1ShaftWestEdgeJump(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/ware1.aas"); os.IsNotExist(err) {
		t.Skip("requires ware1 BSP/AAS")
	}
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "ware1", Self: quake.Vec3{-711, -1994, -215.875}, OnGround: true, Health: 52, Frame: 5778}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit", Snapshot: s, Route: []quake.Waypoint{
		{Position: quake.Vec3{-711, -1977, -216}, Kind: 7, ToArea: 3095},
		{Position: quake.Vec3{-711, -1943, -232}, Kind: 7, ToArea: 3095},
	}}}
	p.World.Command.AimSource = "policy"
	fire := quake.UserCmd{Msec: 100, Yaw: -8192, Pitch: 512, Buttons: 1}
	move := p.ware1ShaftCombatMove(fire)
	want := quake.Vec3{-711, -1934, -231.875}
	if move.Up != 200 || move.Msec != 25 || p.jump == nil || p.jump.landing != want {
		t.Fatalf("wanted a checked jump to %v, got %+v", want, move)
	}
	if move.Yaw != fire.Yaw || move.Pitch != fire.Pitch || move.Buttons != fire.Buttons || p.World.Command.AimSource != "policy" {
		t.Fatalf("the jump changed the combat aim or shot: %+v", move)
	}
}
