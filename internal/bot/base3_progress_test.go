package bot

import (
	"os"
	"path/filepath"
	"testing"

	"q2coopbot/internal/quake"
)

func TestBase3KeyRouteCrawlsOutFromUnderStairs(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/base3.aas"); os.IsNotExist(err) {
		t.Skip("requires base3 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "base3")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(root + "/maps/base3.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base3", Self: quake.Vec3{-7.625, 496.125, -663.875},
		Health: 27, Gravity: 800, OnGround: true, Ducked: true, PMStateKnown: true, PMFlags: 7}
	p := Planner{Nav: n, goalPoint: quake.Vec3{-416, -312, -327.625},
		World: World{Geometry: &g, Goal: "reach_level_exit", Snapshot: s,
			Campaign: &CampaignDecision{State: "collect_base3_blue_key"}}}
	fire := quake.UserCmd{Msec: 100, Yaw: 1000, Pitch: 300, Buttons: 1}
	move, ok := p.rejoinBase3UnderStairs(s, fire)
	step := predictCombatGroundStep(s, move)
	if !ok || move.Up >= 0 || step == nil || step.Displacement[0] <= 0 ||
		move.Yaw != fire.Yaw || move.Pitch != fire.Pitch || move.Buttons != fire.Buttons {
		t.Fatalf("want crouched eastward movement while keeping aim and fire, got %+v and %+v", move, p.World.Command)
	}
}

func TestBase3KeyRouteStepsUpFromRampFoot(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/base3.aas"); os.IsNotExist(err) {
		t.Skip("requires base3 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "base3")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(root + "/maps/base3.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base3", Self: quake.Vec3{1312.25, 1518.125, -839.875},
		Health: 58, Gravity: 800, OnGround: true, PMStateKnown: true, PMFlags: 4}
	goal := quake.Vec3{-416, -312, -327.625}
	route, ok := nav.Route(s.Self, goal)
	if !ok {
		t.Fatal("expected a route to the blue key")
	}
	p := Planner{Nav: nav, goalPoint: goal, World: World{Geometry: &g, Goal: "reach_level_exit", Route: route,
		Snapshot: s, Campaign: &CampaignDecision{State: "collect_base3_blue_key"}}}
	fire := quake.UserCmd{Msec: 100, Yaw: 1000, Pitch: 300, Buttons: 1}
	move, ok := p.rejoinBase3UnderStairs(s, fire)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] >= 0 || move.Up != 0 ||
		move.Yaw != fire.Yaw || move.Pitch != fire.Pitch || move.Buttons != fire.Buttons {
		t.Fatalf("want westward ramp step with aim and fire preserved, got %+v and %+v", move, p.World.Command)
	}
}

func TestBase3EastKeyShelfRejoinsCampaignRoute(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/base3.aas"); os.IsNotExist(err) {
		t.Skip("requires base3 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "base3")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(root + "/maps/base3.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base3", Self: quake.Vec3{855.5, -95.125, -231.875}, Health: 26, OnGround: true}
	for _, goal := range []quake.Vec3{{-416, -312, -327.625}, {608, -160, -423.75}} {
		p := Planner{Campaign: true, Nav: nav, routeKnown: true, goalPoint: goal,
			World: World{Geometry: &g, Navigation: "unreachable", Campaign: &CampaignDecision{State: "collect_base3_blue_key"}}}
		move, ok := p.rejoinBase3EastKeyShelf(s, quake.UserCmd{Msec: 100})
		if !ok || move.Forward >= 0 || p.routeKnown || p.World.Command.MoveSource != "base3_east_key_shelf_rejoin" {
			t.Fatalf("want a supported westward step and route refresh toward %v, got %+v (accepted=%t)", goal, move, ok)
		}
	}
}

func TestBase3KeyLedgeRejoinAvoidsExposedWaypoint(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/base3.aas"); os.IsNotExist(err) {
		t.Skip("requires base3 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "base3")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base3", Self: quake.Vec3{1123, 128.875, -423.875}, Health: 65, OnGround: true}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit", Snapshot: s,
		Campaign: &CampaignDecision{State: "collect_base3_blue_key"}}}
	fire := quake.UserCmd{Pitch: 240, Buttons: 1, Msec: 100}
	move, ok := p.base3KeyLedgeRejoin(s, fire)
	if !ok || move.Forward <= 0 || move.Side <= 0 || move.Up != 0 ||
		move.Buttons != fire.Buttons || move.Yaw != fire.Yaw || move.Pitch != fire.Pitch {
		t.Fatalf("want supported southeast movement preserving the shot, got %+v", move)
	}
	s.Self = quake.Vec3{1155, 70, -431.875}
	move, ok = p.base3KeyLedgeRejoin(s, fire)
	if !ok || move.Forward >= 0 || move.Side <= 0 || move.Buttons != fire.Buttons {
		t.Fatalf("want to follow the lower tread southwest while firing, got %+v", move)
	}
	s.Self = quake.Vec3{1000, 32, -423.875}
	if _, ok := p.base3KeyLedgeRejoin(s, fire); ok {
		t.Fatal("ledge rejoin must yield at the connected western floor")
	}
}

func TestBase3KeyGateRejoinsUpperRamp(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/maps/base3.aas"); os.IsNotExist(err) {
		t.Skip("requires base3 BSP/AAS")
	}
	nav, err := quake.LoadAAS(assets + "/maps/base3.aas")
	if err != nil {
		t.Fatal(err)
	}
	geometry, err := quake.LoadMap(assets, "base3")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base3", Self: quake.Vec3{1496, 179.625, -458.75}, Health: 58,
		OnGround: true, PMStateKnown: true, PMFlags: 4, Gravity: 800}
	for _, model := range []int{8, 14, 15, 16, 17, 22, 39, 43} {
		mover := quake.Mover{ID: model, Model: model, Solid: 31, SolidKnown: true}
		switch model {
		case 22:
			mover.Origin[2] = -202
		case 39:
			mover.Origin = quake.Vec3{716, -1062, -652}
		}
		s.Movers = append(s.Movers, mover)
	}
	p := Planner{Nav: nav, goalPoint: quake.Vec3{1588, 368, -463.875}, routeKnown: true,
		World: World{Geometry: &geometry, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: "activate_base3_key_gate"}}}
	cmd := quake.UserCmd{Yaw: 16384, Pitch: -200, Buttons: 1, Msec: 100}
	move, ok := p.rejoinBase3KeyGateRamp(s, cmd)
	if !ok || move.Side <= 0 || move.Buttons != 1 || move.Yaw != cmd.Yaw || p.routeKnown {
		t.Fatalf("want a verified eastward step with a refreshed route, got %+v and %t", move, ok)
	}
}

func TestBase3CampaignUsesBlueKeyBeforeExit(t *testing.T) {
	assets := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	aas := filepath.Join(assets, "maps", "base3.aas")
	if _, err := os.Stat(aas); os.IsNotExist(err) {
		t.Skip("requires base3 BSP/AAS")
	}
	nav, err := quake.LoadAAS(aas)
	if err != nil {
		t.Fatal(err)
	}
	geometry, err := quake.LoadMap(assets, "base3")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{Campaign: true, CampaignRoute: []string{"base3", "base2"}, Nav: nav,
		World: World{Geometry: &geometry}}
	s := quake.Snapshot{Map: "base3", Self: quake.Vec3{1720, 1412, -807.875}, Health: 100, InventoryKnown: true}
	point, ok := p.campaignGoal(s)
	if !ok || p.World.Campaign.State != "collect_base3_blue_key" {
		t.Fatalf("expected blue key objective, got %v %+v", point, p.World.Campaign)
	}
	if _, reachable := nav.Route(s.Self, point); !reachable {
		t.Fatalf("blue key at %v is unreachable from the entrance", point)
	}
	s.Self = quake.Vec3{720.875, -64.125, -423.875}
	s.OnGround = true
	s.Movers = []quake.Mover{{Model: 17, Solid: 31, SolidKnown: true}}
	p.World.Snapshot, p.World.Goal = s, "reach_level_exit"
	p.World.Route = []quake.Waypoint{{Position: quake.Vec3{721, -48.9, -424}, Kind: 2, ToArea: 1890}}
	p.routeKnown = true
	move, moved := p.base3KeyGalleryWallStep(s, quake.UserCmd{Msec: 100, Buttons: 1})
	if !moved || move.Forward >= 0 || move.Side >= 0 || move.Buttons != 1 || p.routeKnown {
		t.Fatalf("expected a supported westward step beside the crate, got %+v and %t", move, moved)
	}
	s.Movers = nil
	s.Inventory = []quake.InventoryItem{{Name: "Blue Key", Count: 1}}
	if _, ok := p.campaignGoal(s); !ok || p.World.Campaign.State != "activate_base3_key_gate" {
		t.Fatalf("expected gate objective, got %+v", p.World.Campaign)
	}
	s.Self = quake.Vec3{1193.625, -50.125, -428.375}
	s.OnGround = true
	p.World.Goal = "reach_level_exit"
	p.World.Route = []quake.Waypoint{{Position: quake.Vec3{1295.1, -48, -476}, Kind: 2, ToArea: 1549}}
	if move, ok := p.base3KeyGateDescent(s, quake.UserCmd{Msec: 100, Buttons: 1}); !ok ||
		move.Forward <= 0 || move.Up != 0 || move.Buttons != 1 {
		t.Fatalf("expected a supported ramp descent while retaining aim and fire, got %+v and %t", move, ok)
	}
	s.Inventory = nil
	s.Self = quake.Vec3{1586.5, 326.625, -463.875}
	s.Movers = []quake.Mover{{Model: 43, Origin: quake.Vec3{0, -120, 0}}}
	point, ok = p.campaignGoal(s)
	if !ok || p.World.Campaign.State != "approach_exit" {
		t.Fatalf("expected exit objective after gate opened, got %+v", p.World.Campaign)
	}
	exit := p.World.Campaign.Exit
	s.Self = quake.Vec3{1187.625, 109.875, -425.625}
	s.Movers = nil
	p.World.Snapshot = s
	p.World.Campaign.RememberedOpenDoors = map[int]quake.Mover{43: {Model: 43}}
	p.World.Route[0].Position = quake.Vec3{1295.1, 112, -476}
	if move, ok := p.base3KeyGateDescent(s, quake.UserCmd{Msec: 100}); !ok || move.Forward <= 0 || move.Up != 0 {
		t.Fatalf("expected a supported descent on the north ramp, got %+v and %t", move, ok)
	}
	if point[0]+16 <= exit.Min[0] || point[0] >= exit.Center[0] || nav.ExactAreaFor(point) <= 0 {
		t.Fatalf("expected a standing contact west of the trigger center, got %v", point)
	}
	route, reachable := nav.Route(s.Self, point)
	usesLift := false
	for _, waypoint := range route {
		usesLift = usesLift || waypoint.Model == 41 && waypoint.ElevatorPhase == "board"
	}
	if !reachable || !usesLift {
		t.Fatalf("expected the authored lift route from the key gate to %v, got %v", point, route)
	}

	s.Self = quake.Vec3{1490, 150.625, -487.875}
	s.OnGround, s.PMStateKnown, s.PMFlags, s.Gravity = true, true, 4, 800
	s.DeltaAngles[1] = -32768
	if p.World.Route, reachable = nav.Route(s.Self, point); !reachable {
		t.Fatal("expected the approach route after the fight below the gate")
	}
	cmd := quake.UserCmd{Yaw: 13052, Msec: 100, Buttons: 1}
	move, ok = p.base3GateApproachStep(s, cmd, p.World.Route[0].Position)
	if !ok || move.Forward == 0 && move.Side == 0 || move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw {
		t.Fatalf("expected a short step preserving the original shot, got %+v and %t", move, ok)
	}
	s.Self = quake.Vec3{1490.5, 150.125, -487.875}
	p.World.Campaign.State = "activate_base3_key_gate"
	move, ok = p.base3GateApproachStep(s, cmd, quake.Vec3{1497.1, 161, -488})
	if !ok || move.Forward == 0 && move.Side == 0 || move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw {
		t.Fatalf("expected the same short step while approaching the locked gate, got %+v and %t", move, ok)
	}
	p.World.Campaign.State = "approach_exit"
	s.Self = quake.Vec3{1507.125, 528.75, -447.875}
	s.DeltaAngles = [3]int16{}
	p.World.Route = []quake.Waypoint{
		{Position: quake.Vec3{1920, 661.1, -464}, Kind: 2, ToArea: 885},
		{Position: quake.Vec3{1920, 666, -463.875}, Kind: 2, ToArea: 885},
	}
	cmd.Yaw = 0
	move, ok = p.base3GateApproachStep(s, cmd, p.World.Route[0].Position)
	if !ok || move.Forward != 0 || move.Side >= 0 || move.Buttons != cmd.Buttons {
		t.Fatalf("expected a checked northward step off the raised edge, got %+v and %t", move, ok)
	}
	s.Self = quake.Vec3{1637.375, 528.75, -463.875}
	s.PMFlags, s.Ducked, s.Movers = 5, true, nil
	p.World.Snapshot, p.World.Goal, p.World.Navigation = s, "reach_level_exit", "unreachable"
	p.World.Campaign.RememberedOpenDoors = p.campaignOpenedDoors
	p.goalPoint, p.routeKnown = point, true
	move, ok = p.rejoinBase3ExitLedge(s, cmd)
	if !ok || move.Forward != 0 || move.Side >= 0 || move.Up >= 0 || p.routeKnown {
		t.Fatalf("expected a crouched step past the gallery mouth, got %+v and %t", move, ok)
	}
	s.Self = quake.Vec3{2159.875, 601.75, -447.875}
	p.World.Snapshot, p.routeKnown = s, true
	move, ok = p.rejoinBase3ExitLedge(s, cmd)
	if !ok || move.Forward != 0 || move.Side >= 0 || move.Up >= 0 || move.Buttons != cmd.Buttons || p.routeKnown {
		t.Fatalf("expected a checked crouch movement back into the exit route, got %+v and %t", move, ok)
	}
	s.Self = quake.Vec3{2159.875, 573.75, -447.875}
	p.World.Snapshot = s
	move, ok = p.rejoinBase3ExitLedge(s, cmd)
	if !ok || move.Side >= 0 || move.Up >= 0 || move.Buttons != cmd.Buttons {
		t.Fatalf("expected to recover from the south end of the same ledge, got %+v and %t", move, ok)
	}
	s.Self = quake.Vec3{2159.875, 614, -447.875}
	p.World.Snapshot, p.World.Navigation = s, "ready"
	p.World.Route = []quake.Waypoint{{Position: quake.Vec3{2148, 613, -463.875}, Kind: 2, ToArea: 923}}
	move, ok = p.rejoinBase3ExitLedge(s, cmd)
	if !ok || move.Side >= 0 || move.Up >= 0 || move.Buttons != cmd.Buttons {
		t.Fatalf("expected to stay crouched until clear of the ledge, got %+v and %t", move, ok)
	}
	s.Self = quake.Vec3{1500.125, 614.625, -447.875}
	p.World.Snapshot = s
	p.World.Route[0].Position = quake.Vec3{1512, 613, -463.875}
	move, ok = p.rejoinBase3ExitLedge(s, cmd)
	if !ok || move.Forward <= 0 || move.Up >= 0 || move.Buttons != cmd.Buttons {
		t.Fatalf("expected a crouched step east off the western lip, got %+v and %t", move, ok)
	}
	s.Self[1] = 598.375
	p.World.Snapshot, p.World.Route, p.World.Navigation = s, nil, "unreachable"
	if move, ok := p.rejoinBase3ExitLedge(s, cmd); !ok || move.Forward <= 0 || move.Up >= 0 {
		t.Fatalf("expected to step down from the seam with no route, got %+v and %t", move, ok)
	}
	s.Self = quake.Vec3{863.875, 25.375, -423.875}
	s.PMFlags, s.Ducked = 4, false
	s.Movers = []quake.Mover{{Model: 16, Solid: 31, SolidKnown: true}}
	p.World.Snapshot, p.World.Navigation = s, "ready"
	p.World.Route = []quake.Waypoint{{Position: quake.Vec3{1005.1, 32, -424}, Kind: 2, ToArea: 1600}}
	move, ok = p.skirtBase3ExitCrate(s, cmd)
	if !ok || move.Forward != 0 || move.Side >= 0 || move.Up != 0 || move.Buttons != cmd.Buttons {
		t.Fatalf("expected a supported lateral step around the live crate, got %+v and %t", move, ok)
	}
	s.Movers = nil
	if _, ok := p.skirtBase3ExitCrate(s, cmd); ok {
		t.Fatal("detoured around a crate absent from the snapshot")
	}
	s.Self = quake.Vec3{1119, 1476, -807.875}
	s.PMFlags, s.Ducked = 4, false
	s.Movers = []quake.Mover{{ID: 244, Model: 23, Solid: 31, SolidKnown: true}}
	p.World.Route = []quake.Waypoint{{Position: quake.Vec3{1118.9, 1364, -808}, ToArea: 523, Kind: 2}}
	move, ok = p.base3KeyHallCorner(s, cmd)
	if !ok || move.Forward <= 0 || move.Buttons != cmd.Buttons {
		t.Fatalf("expected to rejoin the exit route after respawning with the gate already open, got %+v and %t", move, ok)
	}

	s.Self, s.Health, s.Movers = quake.Vec3{1443.875, 1399.75, -807.625}, 24, nil
	p.World.Snapshot, p.World.Goal = s, "reach_level_exit"
	p.goalPoint = quake.Vec3{-416, -312, -327.625}
	p.World.Route = []quake.Waypoint{
		{Kind: 7, ToArea: 490, Position: quake.Vec3{1441, 1371, -780}},
		{Kind: 7, ToArea: 490, Position: quake.Vec3{1439, 1371, -840}},
	}
	if !p.planBase3EntryWalkOff(s) || p.jump == nil || p.jump.landing[0] >= s.Self[0] || p.jump.expectedDamage != 0 {
		t.Fatalf("expected a verified westward descent from the entrance shelf, got %+v", p.jump)
	}
}

func TestBase3BlasterCorrectionUsesVisibleTarget(t *testing.T) {
	assets := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	if _, err := os.Stat(filepath.Join(assets, "maps", "base3.aas")); os.IsNotExist(err) {
		t.Skip("requires base3 BSP")
	}
	geometry, err := quake.LoadMap(assets, "base3")
	if err != nil {
		t.Fatal(err)
	}
	clear := true
	target := quake.Object{ID: 365, Class: "monster_infantry", Origin: quake.Vec3{873.375, 741.75, -807.875},
		Solid: 8290, ClearShot: &clear}
	s := quake.Snapshot{Map: "base3", Frame: 144, Self: quake.Vec3{891.625, 1367.25, -807.875},
		Health: 100, Weapon: "Blaster", OnGround: true, DeltaAngles: [3]int16{0, -32768},
		Movers: []quake.Mover{{ID: 245, Model: 23, Solid: 31, SolidKnown: true}}, Enemies: []quake.Object{target}}
	p := Planner{World: World{Geometry: &geometry, Snapshot: s, Campaign: &CampaignDecision{State: "collect_base3_blue_key"}}}
	cmd := quake.UserCmd{Pitch: 699, Yaw: 16403, Forward: -70, Side: 98, Buttons: 1, Msec: 100}
	distance := quake.Distance(s.Self, target.AimPoint())
	if clearCampaignBolt(&geometry, s, cmd, distance) {
		t.Fatal("original blaster launch no longer reproduces the obstruction")
	}
	corrected, ok := p.base3BlasterAim(s, target.ID, cmd)
	if !ok || !clearCampaignBolt(&geometry, s, corrected, distance) || corrected.Buttons != cmd.Buttons ||
		corrected.Forward == 0 && corrected.Side == 0 {
		t.Fatalf("expected corrected launch while moving and firing, got %+v and %t", corrected, ok)
	}
	clear = false
	if got, ok := p.base3BlasterAim(s, target.ID, cmd); ok || got != cmd {
		t.Fatalf("occluded target attracted an aim correction: %+v", got)
	}
}

func TestBase2UphillBlasterAimCorrectsBlockedShot(t *testing.T) {
	assets := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	if _, err := os.Stat(filepath.Join(assets, "maps", "base2.aas")); os.IsNotExist(err) {
		t.Skip("requires base2 BSP")
	}
	g, err := quake.LoadMap(assets, "base2")
	if err != nil {
		t.Fatal(err)
	}
	clear := true
	target := quake.Object{ID: 302, Class: "monster_soldier", Origin: quake.Vec3{29.125, 2030, 24}, Solid: 8290, ClearShot: &clear}
	s := quake.Snapshot{Map: "base2", Frame: 3166, Health: 47, Weapon: "Blaster", Ducked: true,
		Self: quake.Vec3{427.125, 2413.375, -231.875}, SelfVelocity: quake.Vec3{-29.25, 63.75, 0},
		DeltaAngles: [3]int16{0, -832, 0}, Enemies: []quake.Object{target}}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit", Snapshot: s,
		Campaign: &CampaignDecision{State: "approach_exit", Exit: &quake.MapExit{Destination: "base3$base2b"}}}}
	cmd := quake.UserCmd{Pitch: -1952, Yaw: -26633, Forward: -224, Side: -63, Up: -400, Buttons: 1, Msec: 100}
	distance := quake.Distance(s.Self, target.AimPoint())
	if clearCampaignBolt(&g, s, cmd, distance) {
		t.Fatal("original uphill shot no longer reproduces the blocked trajectory")
	}
	corrected, ok := p.base2UphillBlasterAim(s, target.ID, cmd)
	if !ok || !clearCampaignBolt(&g, s, corrected, distance) || corrected.Buttons != cmd.Buttons || corrected.Up != cmd.Up {
		t.Fatalf("expected a clear shot uphill preserving trigger and stance, got %+v and %t", corrected, ok)
	}
	clear = false
	if got, ok := p.base2UphillBlasterAim(s, target.ID, cmd); ok || got != cmd {
		t.Fatalf("changed aim toward an occluded target: %+v", got)
	}
}

func TestBase3OpenedGateCombatStepKeepsFiring(t *testing.T) {
	assets := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	if _, err := os.Stat(filepath.Join(assets, "maps", "base3.aas")); os.IsNotExist(err) {
		t.Skip("requires base3 BSP")
	}
	g, err := quake.LoadMap(assets, "base3")
	if err != nil {
		t.Fatal(err)
	}
	clear := true
	s := quake.Snapshot{Map: "base3", Frame: 2304, Self: quake.Vec3{1568.5, 479.625, -463.875},
		SelfVelocity: quake.Vec3{12.125, 106.125, 0}, Health: 13, Weapon: "Blaster", OnGround: true,
		PMStateKnown: true, PMFlags: 4, Gravity: 800, DeltaAngles: [3]int16{0, -21538},
		Enemies: []quake.Object{{ID: 310, Origin: quake.Vec3{1746, 603.375, -463.875}, Solid: 8290, ClearShot: &clear}}}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit", Snapshot: s,
		Campaign: &CampaignDecision{State: "approach_exit", Exit: &quake.MapExit{Model: 35, Destination: "base2$base3b"},
			RememberedOpenDoors: map[int]quake.Mover{43: {Model: 43, Origin: quake.Vec3{0, 0, 122}}}},
		Route:   []quake.Waypoint{{Kind: 2, Position: quake.Vec3{1600, 531.1, -464}}},
		Command: CommandDecision{MoveLimitReason: "static_hull_blocked", AimSource: "policy"}}}
	cmd := quake.UserCmd{Pitch: -799, Yaw: 27799, Buttons: 1, Msec: 100}
	got := p.base3KeyRouteCombatStep(s, cmd)
	if got == cmd || got.Pitch != cmd.Pitch || got.Yaw != cmd.Yaw || got.Buttons != cmd.Buttons ||
		p.World.Command.MoveSource != "base3_open_gate_combat_step" {
		t.Fatalf("want a supported step after the gate opens, got %+v", got)
	}
}

func TestBase3KeyReturnRecoversBlockedWalkingReach(t *testing.T) {
	assets := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	if _, err := os.Stat(filepath.Join(assets, "maps", "base3.aas")); os.IsNotExist(err) {
		t.Skip("requires base3 BSP")
	}
	g, err := quake.LoadMap(assets, "base3")
	if err != nil {
		t.Fatal(err)
	}
	clear := true
	s := quake.Snapshot{Map: "base3", Frame: 1860, Self: quake.Vec3{494.75, -651.875, -231.875},
		Health: 8, Weapon: "Blaster", OnGround: true,
		PMStateKnown: true, PMFlags: 4, Gravity: 800, DeltaAngles: [3]int16{0, -32768},
		Enemies: []quake.Object{
			{ID: 343, Origin: quake.Vec3{507.375, -941, -483.875}, Solid: 4194, ClearShot: &clear},
			{ID: 269, Origin: quake.Vec3{1082.5, -728, -487.875}, Solid: 8290, ClearShot: &clear},
		}}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit",
		Campaign: &CampaignDecision{State: "activate_base3_key_gate"},
		Route:    []quake.Waypoint{{Kind: 2, Position: quake.Vec3{545.1, -640, -232}}},
		Command:  CommandDecision{MoveLimitReason: "static_hull_blocked", AimSource: "policy"}}}
	cmd := quake.UserCmd{Pitch: 7108, Yaw: 11900, Buttons: 1, Msec: 100}
	got := p.base3KeyRouteCombatStep(s, cmd)
	if got == cmd || got.Pitch != cmd.Pitch || got.Yaw != cmd.Yaw || got.Buttons != cmd.Buttons ||
		p.World.Command.MoveSource != "base3_key_return_combat_step" {
		t.Fatalf("want a supported return step preserving the shot, got %+v", got)
	}
}

func TestBase3KeyDeckRetreatPreservesFire(t *testing.T) {
	assets := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	if _, err := os.Stat(filepath.Join(assets, "maps", "base3.aas")); os.IsNotExist(err) {
		t.Skip("requires base3 BSP")
	}
	g, err := quake.LoadMap(assets, "base3")
	if err != nil {
		t.Fatal(err)
	}
	clear, blocked := true, false
	s := quake.Snapshot{Map: "base3", Frame: 3031, Self: quake.Vec3{-148.125, -647.5, -231.875},
		Health: 48, Weapon: "Blaster", OnGround: true, PMStateKnown: true, PMFlags: 4, Gravity: 800, DeltaAngles: [3]int16{0, -32768},
		Enemies: []quake.Object{
			{ID: 323, Class: "monster_parasite", Origin: quake.Vec3{-173, -527.875, -231.875}, Solid: 7266, ClearShot: &clear},
			{ID: 387, Class: "monster_soldier", Origin: quake.Vec3{-87.125, -850, -247.875}, Solid: 8290, ClearShot: &blocked},
		}}
	s.CollisionBodies = s.Enemies
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit", Snapshot: s,
		Campaign: &CampaignDecision{State: "collect_base3_blue_key"},
		Command:  CommandDecision{MoveLimitReason: "static_hull_blocked", AimSource: "policy"}}}
	cmd := quake.UserCmd{Pitch: -776, Yaw: -14218, Buttons: 1, Msec: 100}
	got := p.base3KeyParasiteRetreat(s, cmd)
	if got == cmd || got.Pitch != cmd.Pitch || got.Yaw != cmd.Yaw || got.Buttons != cmd.Buttons ||
		p.World.Command.MoveSource != "base3_key_parasite_retreat" {
		t.Fatalf("want an upper-deck retreat preserving the shot, got %+v", got)
	}
}

func TestBase3BlockedHealthRouteStepsAwayWhileFiring(t *testing.T) {
	assets := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	if _, err := os.Stat(filepath.Join(assets, "maps", "base3.aas")); os.IsNotExist(err) {
		t.Skip("requires base3 BSP")
	}
	g, err := quake.LoadMap(assets, "base3")
	if err != nil {
		t.Fatal(err)
	}
	clear := true
	s := quake.Snapshot{Map: "base3", Frame: 968, Self: quake.Vec3{117.875, 449.5, -807.875},
		Health: 38, OnGround: true, PMStateKnown: true, PMFlags: 4, Gravity: 800, DeltaAngles: [3]int16{0, -15738},
		SelfVelocity: quake.Vec3{-3.625, 9.25, .375},
		Enemies:      []quake.Object{{ID: 360, Origin: quake.Vec3{96, 266, -807.875}, ClearShot: &clear}}}
	p := Planner{World: World{Geometry: &g, Goal: "recover_health", Campaign: &CampaignDecision{State: "collect_base3_blue_key"},
		Route:   []quake.Waypoint{{Kind: 2, Position: quake.Vec3{128, 497.1, -808}}},
		Command: CommandDecision{MoveLimitReason: "no_ground_support"}}}
	cmd := quake.UserCmd{Pitch: 552, Yaw: -1313, Buttons: 1, Msec: 100}
	got := p.base3KeyRouteCombatStep(s, cmd)
	if got == cmd || got.Pitch != cmd.Pitch || got.Yaw != cmd.Yaw || got.Buttons != cmd.Buttons ||
		p.World.Command.MoveSource != "base3_health_route_combat_step" {
		t.Fatalf("want a supported recovery movement preserving the shot, got %+v", got)
	}
	s.Enemies[0].Origin = quake.Vec3{128, 535, -807.875}
	if got := p.base3KeyRouteCombatStep(s, cmd); got != cmd {
		t.Fatalf("recovery advanced toward a nearby enemy: %+v", got)
	}
}

func TestBase3KeyStairBrakeKeepsFiring(t *testing.T) {
	assets := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	if _, err := os.Stat(filepath.Join(assets, "maps", "base3.aas")); os.IsNotExist(err) {
		t.Skip("requires base3 BSP")
	}
	g, err := quake.LoadMap(assets, "base3")
	if err != nil {
		t.Fatal(err)
	}
	// Native frame immediately before falling two floors during combat.
	s := quake.Snapshot{Map: "base3", Self: quake.Vec3{113.375, 416, -615.875}, OnGround: true,
		Health: 67, SelfVelocity: quake.Vec3{-193.625, 1, 0}, DeltaAngles: [3]int16{0, -32768}}
	p := Planner{World: World{Geometry: &g, Snapshot: s, Campaign: &CampaignDecision{State: "collect_base3_blue_key"}}}
	cmd := quake.UserCmd{Pitch: -1291, Yaw: 19725, Forward: -90, Side: -258, Buttons: 1, Msec: 100}
	got := p.base3KeyLedgeBrake(s, cmd)
	if got == cmd || got.Pitch != cmd.Pitch || got.Yaw != cmd.Yaw || got.Buttons != cmd.Buttons ||
		p.World.Command.MoveSource != "base3_key_ledge_brake" {
		t.Fatalf("expected a supported step with the original shot, got %+v", got)
	}
	p.World.Campaign.State = "approach_exit"
	if got := p.base3KeyLedgeBrake(s, cmd); got != cmd {
		t.Fatalf("stair brake changed a command outside the key objective: %+v", got)
	}
	s.Self = quake.Vec3{573, -804.5, -471.875}
	s.SelfVelocity = quake.Vec3{44.25, -92.625, 0}
	s.DeltaAngles = [3]int16{0, 31814}
	s.Ducked = true
	p.World.Snapshot = s
	p.World.Campaign.State = "collect_base3_blue_key"
	cmd = quake.UserCmd{Pitch: 2490, Yaw: -16814, Forward: -220, Side: 289, Msec: 100}
	if got := p.base3KeyLedgeBrake(s, cmd); got == cmd || got.Pitch != cmd.Pitch || got.Yaw != cmd.Yaw || got.Buttons != cmd.Buttons {
		t.Fatalf("expected braking before momentum carries the bot into the lower room, got %+v", got)
	}
	s.Self = quake.Vec3{722.125, -632.625, -231.875}
	s.SelfVelocity = quake.Vec3{-53.5, -248.25, 0}
	s.DeltaAngles = [3]int16{0, 2994}
	s.Ducked = false
	p.World.Snapshot = s
	p.World.Campaign.State = "activate_base3_key_gate"
	cmd = quake.UserCmd{Pitch: 45, Yaw: 12308, Forward: -193, Side: -121, Buttons: 1, Msec: 100}
	if got := p.base3KeyLedgeBrake(s, cmd); got == cmd || got.Pitch != cmd.Pitch || got.Yaw != cmd.Yaw || got.Buttons != cmd.Buttons {
		t.Fatalf("expected braking on the upper deck while taking the key to the gate, got %+v", got)
	}
	s.Self = quake.Vec3{872, -1026, -471.875}
	s.SelfVelocity = quake.Vec3{-226.125, 132.5, 0}
	s.DeltaAngles = [3]int16{0, -32768}
	p.World.Snapshot = s
	p.World.Campaign.State = "collect_base3_blue_key"
	cmd = quake.UserCmd{Pitch: -33, Yaw: -23924, Forward: -89, Side: -360, Buttons: 1, Msec: 100}
	if got := p.base3KeyLedgeBrake(s, cmd); got == cmd || got.Pitch != cmd.Pitch || got.Yaw != cmd.Yaw || got.Buttons != cmd.Buttons {
		t.Fatalf("expected braking before the south lip while retaining the shot, got %+v", got)
	}
}

func TestBase3KeyLiftConfirmsActualDeck(t *testing.T) {
	assets := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	aas := filepath.Join(assets, "maps", "base3.aas")
	if _, err := os.Stat(aas); os.IsNotExist(err) {
		t.Skip("requires base3 BSP/AAS")
	}
	nav, err := quake.LoadAAS(aas)
	if err != nil {
		t.Fatal(err)
	}
	g, err := quake.LoadMap(assets, "base3")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base3", Self: quake.Vec3{832.875, 189.625, -231.875}, OnGround: true, Health: 66}
	p := Planner{Nav: nav, goalPoint: quake.Vec3{-416, -312, -327.625},
		World: World{Geometry: &g, Snapshot: s, Campaign: &CampaignDecision{State: "collect_base3_blue_key"}}}
	ride := &elevatorRide{model: 37, exit: quake.Vec3{832, 267, -161}, stage: "landing_unconfirmed"}
	if route, ok := p.base3KeyLiftLandingRoute(s, ride); !ok || len(route) == 0 {
		t.Fatalf("expected a route from the grounded deck")
	}
	s.Self = quake.Vec3{830.75, 366, -231.875}
	if _, ok := p.base3KeyLiftLandingRoute(s, ride); ok {
		t.Fatal("accepted the platform as the static deck")
	}
}

func TestBase3KeyLiftWaitsForUpperStop(t *testing.T) {
	assets := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	if _, err := os.Stat(filepath.Join(assets, "maps", "base3.aas")); os.IsNotExist(err) {
		t.Skip("requires base3 BSP")
	}
	g, err := quake.LoadMap(assets, "base3")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base3", Frame: 249, Self: quake.Vec3{831.375, 340.875, -391.875}, OnGround: true,
		Health: 100, Movers: []quake.Mover{{ID: 251, Model: 37, Solid: 31, SolidKnown: true, Origin: quake.Vec3{0, 0, -160}}}}
	gate, exit := quake.Vec3{832, 264, -299}, quake.Vec3{832, 267, -161}
	board := quake.Waypoint{Position: gate, Model: 37, ToArea: 1732, Rise: 190, Kind: 11, ElevatorPhase: "board"}
	p := Planner{goalPoint: quake.Vec3{-416, -312, -327.625},
		World:    World{Geometry: &g, Snapshot: s, Campaign: &CampaignDecision{State: "collect_base3_blue_key"}},
		elevator: &elevatorRide{model: 37, toArea: 1732, gate: gate, exit: exit, stage: "ride"}}
	if got := p.elevatorCommand(quake.UserCmd{Msec: 100}, board); p.elevator.stage != "ride" ||
		got.Forward != 0 || got.Side != 0 || got.Up >= 0 {
		t.Fatalf("want to stay crouched on the ascending lift, got %+v and stage %q", got, p.elevator.stage)
	}
	p.World.Snapshot.Frame++
	p.World.Snapshot.Self[2] = -231.875
	p.World.Snapshot.Movers[0].Origin[2] = 0
	if got := p.elevatorCommand(quake.UserCmd{Msec: 100}, board); p.elevator.stage != "exit" ||
		got.Forward == 0 && got.Side == 0 {
		t.Fatalf("want to move toward the deck at the upper stop, got %+v and stage %q", got, p.elevator.stage)
	}
}

func TestBase3WaitsOutsideKeyLiftShaft(t *testing.T) {
	g, nav := loadMatrixLevel(t, "base3")
	s := quake.Snapshot{Map: "base3", Frame: 356, Self: quake.Vec3{827.625, 282.375, -423.875},
		OnGround: true, PMStateKnown: true, PMFlags: 4, Gravity: 800, Health: 100,
		Movers: []quake.Mover{{ID: 251, Model: 37, Solid: 31, SolidKnown: true}}}
	gate, exit := quake.Vec3{832, 264, -299}, quake.Vec3{832, 267, -161}
	board := quake.Waypoint{Position: gate, Model: 37, ToArea: 1732, Rise: 190, Kind: 11, ElevatorPhase: "board"}
	p := Planner{Campaign: true, Nav: nav, goalPoint: quake.Vec3{-416, -312, -327.625},
		World:    World{Geometry: g, Snapshot: s, Campaign: &CampaignDecision{State: "collect_base3_blue_key"}},
		elevator: &elevatorRide{model: 37, toArea: 1732, gate: gate, exit: exit, stage: "wait_bottom"}}
	cmd := quake.UserCmd{Msec: 100}
	got := p.elevatorCommand(cmd, board)
	heading := quake.YawTo(s.Self, quake.Vec3{s.Self[0], s.Self[1] - 1, s.Self[2]}, 0)
	if p.elevator.stage != "wait_bottom" || got.Yaw != heading || got.Forward <= 0 || got.Up != 0 {
		t.Fatalf("want to clear the lift shaft, got %+v and stage %q", got, p.elevator.stage)
	}
	p.World.Snapshot.Self = quake.Vec3{832, 249.625, -423.875}
	if !p.liftWalkOut(p.World.Snapshot) {
		t.Fatal("missing route back into the shaft")
	}
	for i := 0; i < 34; i++ {
		p.World.Snapshot.Frame++
		if got := p.elevatorCommand(cmd, board); p.elevator == nil || p.elevator.stage != "wait_bottom" {
			t.Fatalf("premature replan at frame %d, got %+v and state %q", i, got, p.World.Elevator)
		}
		p.World.Snapshot.Self[1] = 247
	}
	p.World.Snapshot.Movers[0].Origin[2] = -186
	if got := p.elevatorCommand(cmd, board); p.elevator == nil || p.elevator.stage == "wait_bottom" || got.Forward == 0 && got.Side == 0 {
		t.Fatalf("failed to board after descent: %+v %q", got, p.World.Elevator)
	}
}

func TestBase3KeyRejoinsUpperDeckAfterCombat(t *testing.T) {
	assets := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	aas := filepath.Join(assets, "maps", "base3.aas")
	if _, err := os.Stat(aas); os.IsNotExist(err) {
		t.Skip("requires base3 BSP/AAS")
	}
	nav, err := quake.LoadAAS(aas)
	if err != nil {
		t.Fatal(err)
	}
	g, err := quake.LoadMap(assets, "base3")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base3", Self: quake.Vec3{304.5, -304.625, -231.875}, OnGround: true, Health: 100}
	p := Planner{Nav: nav, routeKnown: true, goalPoint: quake.Vec3{-416, -312, -327.625}, World: World{
		Geometry: &g, Snapshot: s, Campaign: &CampaignDecision{State: "collect_base3_blue_key"},
		Route: []quake.Waypoint{{Position: quake.Vec3{335.1, -288, -488}, Kind: 2, ToArea: 3214}}}}
	cmd := quake.UserCmd{Msec: 100}
	if got, ok := p.rejoinBase3KeyDeck(s, cmd); !ok || got.Side <= 0 || got.Up != 0 || p.routeKnown {
		t.Fatalf("expected a supported step and replanning from the upper deck, got %+v", got)
	}
}

func TestBase3KeyMovesThroughShallowWaterAtSwimReach(t *testing.T) {
	assets := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	if _, err := os.Stat(filepath.Join(assets, "maps", "base3.aas")); os.IsNotExist(err) {
		t.Skip("requires base3 BSP")
	}
	g, err := quake.LoadMap(assets, "base3")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base3", Self: quake.Vec3{975.75, 947.125, -871.875}, OnGround: true,
		Health: 67, Movers: []quake.Mover{{ID: 245, Model: 23, Solid: 31, SolidKnown: true}}}
	p := Planner{World: World{Geometry: &g, Snapshot: s, Campaign: &CampaignDecision{State: "collect_base3_blue_key"},
		Route: []quake.Waypoint{{Position: quake.Vec3{975, 929, -880}, Kind: 8, ToArea: 1114}}}}
	cmd := quake.UserCmd{Msec: 100}
	if got, ok := p.base3KeyShallowWater(s, cmd); !ok || got.Forward >= 0 || got.Side >= 0 || got.Up != 0 {
		t.Fatalf("expected a checked west-north wading command, got %+v", got)
	}
	p.World.Route[0].ToArea = 523
	if _, ok := p.base3KeyShallowWater(s, cmd); ok {
		t.Fatal("applied the water corridor detour to an unrelated reach")
	}
}

func TestBase3BlueKeyPlatformExit(t *testing.T) {
	assets := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	aas := filepath.Join(assets, "maps", "base3.aas")
	if _, err := os.Stat(aas); os.IsNotExist(err) {
		t.Skip("requires base3 BSP/AAS")
	}
	nav, err := quake.LoadAAS(aas)
	if err != nil {
		t.Fatal(err)
	}
	g, err := quake.LoadMap(assets, "base3")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base3", Self: quake.Vec3{-417, -313, -261.875}, OnGround: true, Health: 52,
		Movers: []quake.Mover{{ID: 20, Model: 20, Origin: quake.Vec3{0, 0, 50}, Solid: 31, SolidKnown: true}}}
	p := Planner{Nav: nav, goalPoint: quake.Vec3{1588, 368, -463.875}, World: World{
		Geometry: &g, Navigation: "unreachable", Campaign: &CampaignDecision{State: "activate_base3_key_gate"}}}
	cmd := quake.UserCmd{Msec: 100}
	if got, ok := p.leaveBase3KeyPlatform(s, cmd); !ok || got.Side <= 0 || got.Up != 0 {
		t.Fatalf("expected a walking step south from the raised key platform, got %+v", got)
	}
	s.Movers[0].Origin[2] = 45
	if _, ok := p.leaveBase3KeyPlatform(s, cmd); ok {
		t.Fatal("moved off the platform before the upper stop")
	}
}

func TestBase3KeyLiftReplansAfterFallingBelowLanding(t *testing.T) {
	assets := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	aas := filepath.Join(assets, "maps", "base3.aas")
	if _, err := os.Stat(aas); os.IsNotExist(err) {
		t.Skip("requires base3 BSP/AAS")
	}
	g, err := quake.LoadMap(assets, "base3")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(aas)
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base3", Self: quake.Vec3{819, 127.875, -423.875}, OnGround: true, Health: 76,
		Movers: []quake.Mover{{ID: 395, Model: 37, Origin: quake.Vec3{0, 0, -190}, Solid: 31, SolidKnown: true}}}
	board := quake.Waypoint{Position: quake.Vec3{832, 264, -299}, Model: 37, Rise: 190, ToArea: 1732, ElevatorPhase: "board"}
	p := Planner{Nav: nav, routeKnown: true, goalPoint: quake.Vec3{-416, -312, -327.625},
		elevator: &elevatorRide{model: 37, toArea: 1732, gate: board.Position, exit: quake.Vec3{832, 267, -161}, stage: "exit"},
		World:    World{Geometry: &g, Snapshot: s, Campaign: &CampaignDecision{State: "collect_base3_blue_key"}}}
	cmd := quake.UserCmd{Msec: 100}
	if got := p.elevatorCommand(cmd, board); got != cmd || p.elevator != nil || p.routeKnown || p.routeIndex != 0 {
		t.Fatalf("expected the lost lift to force a fresh route without completing the ride: %+v", got)
	}
	route, ok := p.Nav.Route(s.Self, p.goalPoint)
	if !ok || len(route) == 0 || route[0].Kind != 2 || route[0].Position[0] <= s.Self[0] {
		t.Fatalf("expected an approach around the east side of the wall: %v", route)
	}
	s.Self = quake.Vec3{861, 294, -431.875}
	s.Movers[0].Origin[2] = 0
	p.World.Snapshot = s
	p.elevator = &elevatorRide{model: 37, toArea: 1732, gate: board.Position, exit: quake.Vec3{832, 267, -161}, stage: "wait_bottom"}
	if move := p.elevatorCommand(cmd, board); move.Forward <= 0 || p.World.Elevator != "wait_bottom" {
		t.Fatalf("expected the player to step out of the raised platform's trigger, got %+v", move)
	}
}

func TestBase3ReturnLiftClearsUpperStop(t *testing.T) {
	assets := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	if _, err := os.Stat(filepath.Join(assets, "maps", "base3.aas")); os.IsNotExist(err) {
		t.Skip("requires base3 BSP")
	}
	g, err := quake.LoadMap(assets, "base3")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base3", Self: quake.Vec3{835.375, 289, -231.875}, OnGround: true, Health: 71,
		Movers: []quake.Mover{{ID: 37, Model: 37, Solid: 31, SolidKnown: true}}}
	p := Planner{routeKnown: true, World: World{Geometry: &g,
		Campaign: &CampaignDecision{State: "activate_base3_key_gate"},
		Route:    []quake.Waypoint{{Position: quake.Vec3{832, 287.9, -432}, Kind: 2, ToArea: 1734}}}}
	cmd := quake.UserCmd{Msec: 100}
	if got, ok := p.leaveBase3ReturnLift(s, cmd); !ok || got.Side <= 0 || p.routeKnown {
		t.Fatalf("expected a short step onto the upper landing, got %+v", got)
	}
	s.Self = quake.Vec3{879.875, 365.25, -231.875}
	cmd.Buttons = 1
	p.routeKnown = true
	got, ok := p.leaveBase3ReturnLift(s, cmd)
	step := predictCombatGroundStep(s, got)
	if !ok || step == nil || step.Displacement[0] >= 0 || step.Displacement[1] >= 0 ||
		got.Buttons != cmd.Buttons || got.Yaw != cmd.Yaw || p.routeKnown {
		t.Fatalf("expected to move southwest around the jamb with the shot intact, got %+v", got)
	}
}

func TestBase3KeyRouteTriggersGunnerThenApproachesButton(t *testing.T) {
	assets := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	aas := filepath.Join(assets, "maps", "base3.aas")
	if _, err := os.Stat(aas); os.IsNotExist(err) {
		t.Skip("requires base3 BSP/AAS")
	}
	nav, err := quake.LoadAAS(aas)
	if err != nil {
		t.Fatal(err)
	}
	g, err := quake.LoadMap(assets, "base3")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base3", Frame: 530, Self: quake.Vec3{-317.625, -431.25, -279.875},
		OnGround: true, Health: 65, InventoryKnown: true,
		Movers: []quake.Mover{{Model: 45, Solid: 31, SolidKnown: true}, {Model: 21, Solid: 31, SolidKnown: true}}}
	p := Planner{Nav: nav, World: World{Geometry: &g}}
	goal, state, ok := p.base3ProgressGoal(s)
	if !ok || state != "clear_base3_key_lasers" || goal[1] < -680 || goal[1] > -672 {
		t.Fatalf("expected a safe touch route to the gunner trigger, got %v %q %t", goal, state, ok)
	}
	if d := p.base3KeyButtonDependency(s); d != nil {
		t.Fatal("sent the bot across active lasers to the key button")
	}
	p.laserEvidence = map[quake.Vec3]*laserMemory{
		base3KeyLaserOrigins[0]: {offReason: "base3_key_gunner_defeated"},
		base3KeyLaserOrigins[1]: {offReason: "base3_key_gunner_defeated"},
	}
	if d := p.base3KeyButtonDependency(s); d == nil || d.DoorModel != 21 || d.Activation.Trigger.Model != 45 {
		t.Fatalf("expected the native key button after clearing the lasers, got %+v", d)
	}
	s.Movers[0].Origin[1] = 10
	if d := p.base3KeyButtonDependency(s); d != nil {
		t.Fatal("tried to press the already moved key button")
	}
}
func TestBase3GateGalleryRejoinTurnsAwayFromObservedStall(t *testing.T) {
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "base3")
	if err != nil {
		t.Skipf("requires base3 BSP: %v", err)
	}
	s := quake.Snapshot{Map: "base3", Self: quake.Vec3{863.875, 25.75, -423.875}, OnGround: true, Health: 20}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: "activate_base3_key_gate"},
		Route: []quake.Waypoint{{Kind: 2, ToArea: 1600}}}}
	if move, ok := p.base3GateGalleryRejoin(s, quake.UserCmd{Forward: 400, Buttons: 1}); !ok || move.Side >= 0 || move.Buttons != 1 {
		t.Fatalf("want to align with the open side of the gallery while preserving fire, got %+v (%t)", move, ok)
	}
}
