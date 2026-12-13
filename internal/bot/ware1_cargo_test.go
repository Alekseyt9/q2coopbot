package bot

import (
	"math"
	"os"
	"testing"

	"q2coopbot/internal/quake"
)

func TestWare1StairDescentUsesSupportedTreads(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/ware1.aas"); os.IsNotExist(err) {
		t.Skip("requires ware1 BSP/AAS")
	}
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "ware1", Self: quake.Vec3{629, -1083.125, -103.875}, OnGround: true, Health: 99}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit", Route: []quake.Waypoint{
		{Position: quake.Vec3{640, -1072.9, -104}, Kind: 2, ToArea: 2218},
	}}, ware1Cubes: ware1CubeProgress{thirdCubePicked: true}}
	move, ok := p.ware1StairDescent(s, quake.UserCmd{Msec: 100})
	if !ok || move.Side >= 0 || move.Up != 0 {
		t.Fatalf("wanted a supported northward step, got %+v", move)
	}
	s.Self = quake.Vec3{-327.25, -1315.75, -15.875}
	p.World.Route[0] = quake.Waypoint{Position: quake.Vec3{-340, -1304.9, -16}, Kind: 2, ToArea: 2327}
	fire := quake.UserCmd{Msec: 100, Buttons: 1}
	move, ok = p.ware1StairDescent(s, fire)
	if !ok || move.Side >= 0 || move.Up != 0 || move.Buttons != fire.Buttons ||
		p.World.Command.MoveSource != "ware1_vent_stair_descent" {
		t.Fatalf("wanted a supported vent stair step while preserving fire, got %+v", move)
	}
	s.Self = quake.Vec3{-323.75, -1322.375, -15.875}
	move, ok = p.ware1StairDescent(s, fire)
	if !ok || move.Side >= 0 || move.Forward >= 0 || move.Buttons != fire.Buttons {
		t.Fatalf("expected a short step onto vent stairs from the southern approach, got %+v", move)
	}
	p.ware1Cubes.thirdCubePicked = false
	p.World.Campaign = &CampaignDecision{State: "collect_ware1_power_cube"}
	p.World.Route[0] = quake.Waypoint{Position: quake.Vec3{640, -1136.9, -72}, Kind: 2, ToArea: 2214}
	s.Self = quake.Vec3{640, -1148.25, -71.875}
	s.Movers = []quake.Mover{{Model: 80, Origin: quake.Vec3{0, -290, 0}, Solid: 31, SolidKnown: true}}
	move, ok = p.ware1StairDescent(s, fire)
	if !ok || move.Side >= 0 || move.Up != 0 || move.Buttons != fire.Buttons {
		t.Fatalf("wanted a supported step from the upper tread on the way to the cube, got %+v", move)
	}
}

func TestWare1CargoRecallsStoppedTrainWithClosedGate(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/ware1.aas"); os.IsNotExist(err) {
		t.Skip("requires ware1 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(root + "/maps/ware1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "ware1", Frame: 100, Self: quake.Vec3{-968, -1410.125, -167.875}, OnGround: true,
		Movers: []quake.Mover{
			{Model: 67, Origin: quake.Vec3{137, 145, 5}, Solid: 31, SolidKnown: true},
			{Model: 69, Solid: 31, SolidKnown: true},
		}}
	p := Planner{Nav: n, World: World{Geometry: &g}, ware1Cubes: ware1CubeProgress{fusePicked: true}}
	if d := p.ware1CargoDependency(s); d != nil {
		t.Fatal("wanted a dwell before recalling the train")
	}
	s.Frame += 46
	if d := p.ware1CargoDependency(s); d == nil || d.DoorModel != 67 || d.Activation.Trigger.Model != 66 ||
		d.initial != s.Movers[0].Origin {
		t.Fatalf("wanted to use the train button from the stopped position, got %+v", d)
	}
	s.Frame += 46
	s.Movers[1].Origin[2] = 100
	if d := p.ware1CargoDependency(s); d != nil {
		t.Fatal("recalled the train while the gate was open")
	}
}

func TestWare1CargoRouteReleasesLoweredHatchButton(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	if _, err := os.Stat(root + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires ware1 BSP")
	}
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{Campaign: true, goalPoint: quake.Vec3{-1246, -1440, -167.875},
		World:              World{Geometry: &g, GeometryStatus: "ready", Goal: "reach_level_exit", Navigation: "ready"},
		campaignDependency: &CampaignDependency{DoorModel: 67},
		button:             &buttonTask{campaign: true, doorModel: 12, buttonModel: 70}}
	s := quake.Snapshot{Map: "ware1", Self: quake.Vec3{-1117.5, -1654.75, -167.875},
		Health: 99, OnGround: true, Frame: 100,
		Movers: []quake.Mover{{Model: 12, Solid: 31, SolidKnown: true, Origin: quake.Vec3{0, 0, -250}}}}
	p.validateButtonOwner(s)
	if p.button != nil {
		t.Fatal("the already lowered hatch should release the obsolete button task")
	}
	s.Frame += 31
	if task := p.selectButtonTask(s); task != nil {
		t.Fatalf("the cargo route should not divert back to the lowered hatch: %+v", task)
	}
	s.Movers[0].Origin[2] = -240
	if p.ware1CargoHatchLowered(s, 12) {
		t.Fatal("a hatch still away from its lower stop is not settled")
	}
}

func TestWare1VentReturnsFromEastEdgeAfterThirdCube(t *testing.T) {
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	g, n := loadMatrixLevel(t, "ware1")
	p := Planner{Campaign: true, Nav: n, World: World{Geometry: g, Goal: "reach_level_exit"}}
	p.ware1Cubes.thirdCubePicked = true
	s := quake.Snapshot{Map: "ware1", Health: 46, Self: quake.Vec3{238, -1809.375, -103.875}, PMStateKnown: true, PMFlags: 4, OnGround: true, Gravity: 800}
	cmd := quake.UserCmd{Msec: 100}
	for i := 0; i < 8; i++ {
		move, ok := p.ware1CubeVent(s, cmd)
		if !ok {
			t.Fatalf("left vent at %v", s.Self)
		}
		next, why := g.ForecastDryStep(s, move)
		if why != "" || !next.OnGround {
			t.Fatal(s.Self, why)
		}
		s = next
	}
	if s.Self[0] >= 228 || s.Self[1] > -1860 {
		t.Fatal("missed shelf", s.Self)
	}
}

func TestWare1TrackLipRejoinsUpperRoute(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	aas := root + "/maps/ware1.aas"
	if _, err := os.Stat(aas); os.IsNotExist(err) {
		t.Skip("requires ware1 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(aas)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	p := Planner{Nav: nav, routeKnown: true, World: World{Geometry: &g, Goal: "reach_level_exit", Route: []quake.Waypoint{
		{Position: quake.Vec3{-169.1, -1092, -232}, Kind: 2, ToArea: 2256},
	}}}
	s := quake.Snapshot{Map: "ware1", Self: quake.Vec3{-134.5, -1120.625, -39.875}, OnGround: true, Health: 44}
	cmd := quake.UserCmd{Msec: 100, Buttons: 1}
	move, ok := p.ware1TrackLipRejoin(s, cmd)
	if !ok || move.Side <= 0 || move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw {
		t.Fatalf("expected a supported step south that keeps aim and fire, got %+v", move)
	}
	if p.routeKnown {
		t.Fatal("the next frame must plan from the new floor position")
	}
	route, ok := nav.Route(quake.Vec3{-134.5, -1137.625, -39.875}, quake.Vec3{-8, -528, -103.625})
	if !ok || len(route) == 0 || route[0].Position[2] < -42 {
		t.Fatal("the upper track must connect to the campaign objective")
	}
	s.OnGround = false
	approach := cmd
	approach.Forward = 400
	if wait, ok := p.ware1TrackLipRejoin(s, approach); !ok || wait.Forward != 0 || wait.Side != 0 || wait.Buttons != cmd.Buttons {
		t.Fatal("a stationary arrival must wait for ground contact without suppressing fire")
	}
	s.SelfVelocity[2] = -80
	if _, ok := p.ware1TrackLipRejoin(s, cmd); ok {
		t.Fatal("a falling player must retain its movement handling")
	}
	s.OnGround = true
	s.SelfVelocity = quake.Vec3{}
	p.World.Route[0].Position[2] = s.Self[2]
	if _, ok := p.ware1TrackLipRejoin(s, cmd); ok {
		t.Fatal("the normal upper route must retain movement control")
	}
}

func TestWare1FuseRampFootRejectsUnsupportedConnector(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	aas := root + "/maps/ware1.aas"
	if _, err := os.Stat(aas); os.IsNotExist(err) {
		t.Skip("requires ware1 BSP/AAS")
	}
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(aas)
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "ware1", Self: quake.Vec3{-1229.75, -81.375, -7.875}, Health: 100, Gravity: 800, OnGround: true}
	first := quake.Waypoint{Position: quake.Vec3{-1213.75, -81.375, -7.875}, Kind: 2}
	p := Planner{Nav: nav, CampaignRoute: []string{"ware1", "bunk1", "ware2"}, goalPoint: quake.Vec3{-480, -208, 88.375},
		World: World{Geometry: &g, Goal: "reach_level_exit", Navigation: "ready", Route: []quake.Waypoint{first}}}
	move, ok := p.ware1FuseRampFoot(s, quake.UserCmd{Msec: 100})
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[1] >= 0 {
		t.Fatalf("want supported movement south off the fallback connector, got %+v (%t)", move, ok)
	}
	p.World.Route[0].ToArea = 1
	if _, ok := p.ware1FuseRampFoot(s, quake.UserCmd{Msec: 100}); ok {
		t.Fatal("the recovery must leave ordinary AAS steps alone")
	}
}

func TestWare1BridgeButtonFromSouthernStrip(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires ware1 BSP")
	}
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "ware1", Self: quake.Vec3{-995.5, -1816.875, 88.125}, Health: 100, OnGround: true,
		Movers: []quake.Mover{{Model: 12, Solid: 31, SolidKnown: true}, {Model: 71, Solid: 31, SolidKnown: true}}}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit", Navigation: "unreachable"},
		ware1Cubes: ware1CubeProgress{fusePicked: true}}
	move, ok := p.ware1BridgeButton(s, quake.UserCmd{Msec: 100})
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[1] <= 0 {
		t.Fatalf("want a supported step north toward the switch, got %+v (%t)", move, ok)
	}
	s.Movers[0].Origin[2] = -32
	if _, ok := p.ware1BridgeButton(s, quake.UserCmd{Msec: 100}); ok {
		t.Fatal("the recovery must end when the hatch opens")
	}
}

func TestWare1CubeLiftWaitClearsWestLip(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires ware1 BSP")
	}
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	lift := quake.Mover{Model: 85, Origin: quake.Vec3{0, 0, -110}, Solid: 31, SolidKnown: true}
	model, ok := g.Model(lift.Model)
	if !ok {
		t.Fatal("warehouse lift missing from BSP")
	}
	s := quake.Snapshot{Map: "ware1", Self: quake.Vec3{-582.75, -389.75, -103.875}, Health: 35, OnGround: true,
		Movers: []quake.Mover{lift}}
	p := Planner{CampaignRoute: []string{"ware1", "bunk1", "ware2"}, World: World{Geometry: &g}}
	cmd := quake.UserCmd{Msec: 100}
	move, ok := p.ware1ClearCubeLiftDescent(s, cmd, model, lift)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] >= 0 {
		t.Fatalf("want clearance west of the descending lift, got %+v (%t)", move, ok)
	}
	s.Self[0] = model.Min[0] - 25
	if _, ok := p.ware1ClearCubeLiftDescent(s, cmd, model, lift); ok {
		t.Fatal("safe waiting position must remain eligible to board")
	}
}

func TestWare1RoutesAroundBlockedEastTrackDrops(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	aas := root + "/maps/ware1.aas"
	if _, err := os.Stat(aas); os.IsNotExist(err) {
		t.Skip("requires ware1 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(aas)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	p := Planner{Nav: nav, World: World{Geometry: &g, Campaign: &CampaignDecision{State: "collect_ware1_power_cube"}}}
	s := quake.Snapshot{Map: "ware1", Self: quake.Vec3{587.75, -912.25, -39.875}}
	goal := quake.Vec3{-480, -208, 88.375}
	route, ok := p.ware1CubeRoute(s, goal)
	if !ok || len(route) == 0 || route[0].Position[1] > -1100 {
		t.Fatalf("expected a route south of the blocked drop, got %v", route)
	}
	original, ok := nav.Route(s.Self, goal)
	if !ok || len(original) == 0 || original[0].ToArea != 2212 {
		t.Fatal("filter must leave the shared navigation graph intact")
	}
	p.World.Goal, p.World.Navigation, p.goalPoint = "reach_level_exit", "unreachable", goal
	s.Self, s.OnGround, s.Health = quake.Vec3{599.375, -1176.375, -55.875}, true, 44
	if move, ok := p.ware1EastTrackStairRejoin(s, quake.UserCmd{Msec: 100}); !ok || move.Forward <= 0 {
		t.Fatalf("expected the tread to reconnect to the aisle, got %+v", move)
	}
	s.Movers = []quake.Mover{{Model: 80, Solid: 31, SolidKnown: true}}
	if move, ok := p.ware1EastTrackStairRejoin(s, quake.UserCmd{Msec: 100}); !ok || move.Side <= 0 {
		t.Fatalf("expected to rejoin via the south edge of the brush, got %+v", move)
	}
	s.Self, p.goalPoint = quake.Vec3{615.875, -1125.75, -55.875}, quake.Vec3{-8, -528, -103.625}
	if move, ok := p.ware1EastTrackStairRejoin(s, quake.UserCmd{Msec: 100}); !ok || move.Forward == 0 && move.Side == 0 {
		t.Fatalf("expected a verified route from the farther combat landing, got %+v", move)
	}
	s.Movers = nil
	if _, ok := p.ware1EastTrackStairRejoin(s, quake.UserCmd{Msec: 100}); ok {
		t.Fatal("the longer route requires the observed brush")
	}
	s.Movers = []quake.Mover{{Model: 80, Solid: 31, SolidKnown: true}}
	s.Self = quake.Vec3{642.125, -1204.375, -39.875}
	p.route = []quake.Waypoint{
		{Position: quake.Vec3{640, -1193, -40}, Kind: 7, ToArea: 2206},
		{Position: quake.Vec3{640, -1193, -71.75}, Kind: 7, ToArea: 2206},
	}
	d := p.ware1EastTrackDoorDependency(s)
	if d == nil || d.DoorModel != 80 || d.Activation.Trigger.Model != 44 {
		t.Fatalf("expected the upper button for the blocking hatch, got %+v", d)
	}
	p.Campaign = true
	p.CampaignRoute = []string{"ware1", "bunk1", "ware2"}
	if goal, ok := p.campaignGoal(s); !ok || goal != d.Goal || p.World.Campaign.Dependency == nil {
		t.Fatalf("cube collection must route to the hatch button, got %v", goal)
	}
	s.Self = quake.Vec3{689.375, -916.5, -39.875}
	p.route = []quake.Waypoint{
		{Position: quake.Vec3{689, -912, -40}, Kind: 7, ToArea: 2212},
		{Position: quake.Vec3{687, -912, -200}, Kind: 7, ToArea: 2212},
	}
	if d := p.ware1EastTrackDoorDependency(s); d == nil || d.Activation.Trigger.Model != 44 {
		t.Fatalf("expected the same hatch button for the east approach, got %+v", d)
	}
	s.Movers = nil
	if d := p.ware1EastTrackDoorDependency(s); d != nil {
		t.Fatal("an unobserved brush must not create a door task")
	}
}

func TestWare1LeavesLoweredWestPlatformTowardConnectedFloor(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	aas := root + "/maps/ware1.aas"
	if _, err := os.Stat(aas); os.IsNotExist(err) {
		t.Skip("requires ware1 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(aas)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	p := Planner{Nav: nav, goalPoint: quake.Vec3{-8, -528, -103.625},
		World: World{Geometry: &g, Goal: "reach_level_exit", Route: []quake.Waypoint{
			{Kind: 2, Position: quake.Vec3{-1137, -1832.9, -168}},
		}}}
	s := quake.Snapshot{Map: "ware1", Self: quake.Vec3{-1161.75, -1839.875, -97.875}, OnGround: true, Health: 100, Gravity: 800,
		Movers: []quake.Mover{{Model: 12, Origin: quake.Vec3{0, 0, -250}, Solid: 31, SolidKnown: true}}}
	if !p.planWare1WestPlatformExit(s) || p.jump == nil || !p.jump.drop || p.jump.landing[1] != -1705 || p.jump.landing[2] > -160 {
		t.Fatalf("expected the north walk-off to the checked lower floor, got %+v", p.jump)
	}
	p.jump = nil
	// A fight can end on the western edge of the lowered brush. AAS
	// still describes an ordinary walk almost 70 units below the actor.
	s.Self = quake.Vec3{-1195.125, -1839.25, -97.875}
	p.World.Route[0] = quake.Waypoint{Kind: 2, Position: quake.Vec3{-1192.9, -1820, -168}, ToArea: 2938}
	if !p.planWare1WestPlatformExit(s) || p.jump == nil || p.jump.landing[2] > -160 {
		t.Fatal("west edge did not reach the checked lower floor")
	}
	p.jump = nil
	s.Self = quake.Vec3{-1180.875, -1820.5, -97.875}
	p.World.Route = append([]quake.Waypoint{{Kind: 2, Position: quake.Vec3{-1196.875, -1820.5, -97.875}}}, p.World.Route...)
	if !p.planWare1WestPlatformExit(s) || p.jump == nil || p.jump.landing[2] > -160 {
		t.Fatal("detour on top of the platform hid the unsupported walk")
	}
	p.jump = nil
	p.World.Route = p.World.Route[1:]
	s.Self[0] = -1240
	if p.planWare1WestPlatformExit(s) {
		t.Fatal("not standing over the platform")
	}
	s.Self[0] = -1195.125
	s.Movers[0].Origin[2] = 0
	if p.planWare1WestPlatformExit(s) {
		t.Fatal("an elevated platform must not use the lowered exit path")
	}
}

func TestWare1LeavesBarrelForConnectedFloor(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	aas := root + "/maps/ware1.aas"
	if _, err := os.Stat(aas); os.IsNotExist(err) {
		t.Skip("requires ware1 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(aas)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	p := Planner{Nav: nav, goalPoint: quake.Vec3{-480, -208, 88.375},
		World: World{Geometry: &g, Goal: "reach_level_exit"}}
	barrel := quake.Object{ID: 475, Origin: quake.Vec3{-1439, 95.5, -127.875}, Solid: 9250}
	s := quake.Snapshot{Map: "ware1", Self: quake.Vec3{-1468.125, 78, -63.875}, OnGround: true,
		Health: 13, Gravity: 800, Barrels: []quake.Object{barrel}, CollisionBodies: []quake.Object{barrel}}
	if !p.planWare1BarrelDismount(s) || p.jump == nil || !p.jump.drop || p.jump.landing[2] > -103 || p.jump.expectedDamage != 0 {
		t.Fatalf("expected a safe dismount to the lower floor, got %+v", p.jump)
	}
	p.jump = nil
	s.Barrels[0].Origin[2] -= 8
	if p.planWare1BarrelDismount(s) {
		t.Fatal("a nearby barrel that does not support the player must not start a drop")
	}
}

func TestWare1VentReturnLadderCompletesClimbUnderFire(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/ware1.aas"); os.IsNotExist(err) {
		t.Skip("requires ware1 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{
		ware1Cubes: ware1CubeProgress{thirdCubePicked: true},
		World: World{Geometry: &g, Goal: "reach_level_exit", Route: []quake.Waypoint{
			{Position: quake.Vec3{-324, -1328, 32}, Kind: 6},
		}},
	}
	s := quake.Snapshot{Map: "ware1", Self: quake.Vec3{-324.375, -1344.125, -86.375}, Health: 83}
	fire := quake.UserCmd{Msec: 100, Yaw: 1000, Buttons: 1}
	move, ok := p.ware1ClimbRouteLadder(s, fire)
	if !ok || move.Forward <= 0 || move.Pitch >= -2700 || move.Buttons&1 != 0 {
		t.Fatalf("want to face the ladder and climb without firing, got %+v (%t)", move, ok)
	}
	s.Self[2] = -6.375
	move, ok = p.ware1ClimbRouteLadder(s, fire)
	if !ok || move.Forward <= 0 || move.Pitch != 0 || move.Buttons&1 != 0 {
		t.Fatalf("want to step onto the verified landing, got %+v (%t)", move, ok)
	}
	s.Self[1], s.Self[2] = -1348, -86.375
	if _, ok := p.ware1ClimbRouteLadder(s, fire); ok {
		t.Fatal("attempted to climb away from the ladder")
	}
	p.goalPoint = ware1HoistButtonApproach
	p.World.Route[0].Position = quake.Vec3{936, -736, -280}
	s.Self = quake.Vec3{919.75, -730.625, -440.375}
	move, ok = p.ware1ClimbRouteLadder(s, fire)
	if !ok || move.Yaw != 0 || move.Pitch >= -2700 || move.Buttons&1 != 0 ||
		p.World.Command.MoveSource != "ware1_storage_ladder" {
		t.Fatalf("want to face east and climb the storage ladder, got %+v (%t)", move, ok)
	}
	s.Self[2] = -320.375
	move, ok = p.ware1ClimbRouteLadder(s, fire)
	if !ok || move.Forward <= 0 || move.Pitch != 0 {
		t.Fatalf("want to step onto the storage landing, got %+v (%t)", move, ok)
	}
}

func TestWare1ReturnsAlongTrainBankToTrackDrop(t *testing.T) {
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
	s := quake.Snapshot{Map: "ware1", Self: quake.Vec3{-416.5, -2152.875, -199.875},
		Health: 99, Gravity: 800, OnGround: true, PMStateKnown: true, PMFlags: 4}
	p := Planner{Nav: n, goalPoint: ware1TrackSwitch, ware1Cubes: ware1CubeProgress{secondCubePicked: true},
		World: World{Geometry: &g, Goal: "reach_level_exit", Navigation: "unreachable"}}
	cmd := quake.UserCmd{Msec: 100}
	move, ok := p.ware1TrackDrop(s, cmd)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] <= 0 ||
		p.World.Command.MoveSource != "ware1_track_drop_approach" || p.jump != nil {
		t.Fatalf("want a supported approach before attempting the drop, got %+v and %+v", move, p.World.Command)
	}
	s.Self = quake.Vec3{-187, -2152.75, -199.875}
	s.Frame = 25
	p.World.Snapshot = s
	fire := quake.UserCmd{Msec: 100, Yaw: 1000, Pitch: 300, Forward: 240, Buttons: 1}
	move, ok = p.ware1TrackDropCombat(s, fire)
	if !ok || p.jump == nil || !p.jump.ware1TrackDrop ||
		move.Forward != 0 || move.Side != 0 || move.Yaw != fire.Yaw || move.Pitch != fire.Pitch || move.Buttons != fire.Buttons {
		t.Fatalf("want to brake at the drop while keeping aim and fire, got %+v and %+v", move, p.World.Command)
	}
}

func TestWare1ResumesExtendedLadderFromUnderpass(t *testing.T) {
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
	s := quake.Snapshot{Map: "ware1", Self: quake.Vec3{-191.25, -2080, -327.875},
		Health: 99, Gravity: 800, OnGround: true, PMStateKnown: true, PMFlags: 4,
		Movers: []quake.Mover{{Model: 46, Origin: quake.Vec3{0, 0, -10}, Solid: 31, SolidKnown: true},
			{Model: 11, Origin: quake.Vec3{0, 0, 346}, Solid: 31, SolidKnown: true}}}
	p := Planner{Nav: n, World: World{Geometry: &g, Goal: "reach_level_exit", Snapshot: s},
		ware1Cubes: ware1CubeProgress{fusePicked: true, floorDoorActivated: true,
			trainBankReached: true, trainActivated: true, secondCubePicked: true, thirdCubePicked: true}}
	if goal, ok := p.ware1CubeGoal(); !ok || goal != ware1TrackSwitch {
		t.Fatalf("want to reach the train ladder, got %v %t", goal, ok)
	}
	move, ok := p.ware1TrackUnderpass(s, quake.UserCmd{Msec: 100}, false)
	step := predictCombatGroundStep(s, move)
	if !ok || move.Up != 0 || step == nil || step.Displacement[0] <= 0 {
		t.Fatalf("want an eastward step before the low section, got %+v and %+v", move, p.World.Command)
	}
	clear := true
	s.Self = quake.Vec3{-20.125, -2056.75, -327.875}
	s.Ducked, s.PMFlags = true, 5
	s.Enemies = []quake.Object{{Class: "monster_infantry", Origin: quake.Vec3{-104.25, -1889.875, -231.875}, ClearShot: &clear}}
	fire := quake.UserCmd{Msec: 100, Yaw: 1000, Pitch: 300, Buttons: 1}
	move, ok = p.ware1TrackUnderpass(s, fire, true)
	step = predictCombatGroundStep(s, move)
	if !ok || move.Up >= 0 || step == nil || step.Displacement[1] >= 0 ||
		move.Yaw != fire.Yaw || move.Pitch != fire.Pitch || move.Buttons != fire.Buttons {
		t.Fatalf("want to move away with aim and fire preserved, got %+v and %+v", move, p.World.Command)
	}
	s.Self = quake.Vec3{143.375, -2068.375, -327.875}
	p.goalPoint = ware1TrackSwitch
	move, ok = p.ware1TrackLadder(s, fire, true)
	step = predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] <= 0 ||
		move.Yaw != fire.Yaw || move.Pitch != fire.Pitch || move.Buttons != fire.Buttons {
		t.Fatalf("want to align with the extended ladder while keeping fire, got %+v and %+v", move, p.World.Command)
	}
	s.Self = quake.Vec3{159.875, -1969.875, -327.875}
	s.SelfVelocity = quake.Vec3{.875, 69.875, 0}
	s.Enemies = nil
	move, ok = p.ware1TrackLadder(s, quake.UserCmd{Msec: 100}, false)
	if !ok || move.Pitch >= 0 || move.Up != 0 || p.World.Command.MoveSource != "ware1_ladder_climb" {
		t.Fatalf("want to start climbing from the last crouched step, got %+v and %+v", move, p.World.Command)
	}
	// A later fall from either side of the west bank must not require
	// losing the already collected cubes, nor a fresh switch activation.
	p.ware1Cubes.trackLadderClimbed = true
	p.ware1Cubes.flagPicked = true
	for _, start := range []quake.Vec3{{-331.5, -2025.5, -327.875}, {-799, -2003.25, -327.875}, {-784, -2080, -327.875}} {
		r := s
		r.Self, r.SelfVelocity = start, quake.Vec3{}
		r.OnGround, r.Ducked = start[0] != -799, start[0] == -331.5
		if !r.OnGround {
			r.PMFlags = 0
		} else if !r.Ducked {
			r.PMFlags = 4
		}
		reached := false
		for i := 0; i < 165; i++ {
			cmd := quake.UserCmd{Msec: 100}
			move, ok := p.ware1TrackUnderpass(r, cmd, false)
			if !ok {
				move, ok = p.ware1TrackLadder(r, cmd, false)
			}
			if !ok {
				t.Fatalf("track recovery from %v halted at %v after %d", start, r.Self, i)
			}
			if p.World.Command.MoveSource == "ware1_ladder_climb" {
				reached = true
				break
			}
			next, err := g.ForecastDryStep(r, move)
			if err != "" || !next.OnGround {
				t.Fatalf("track recovery from %v lost floor at %v: %s", start, r.Self, err)
			}
			r = next
		}
		if !reached {
			t.Fatalf("track recovery from %v did not reach ladder: %v", start, r.Self)
		}
	}
}

func TestWare1StepsOffRaisedTrackLadder(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/ware1.aas"); os.IsNotExist(err) {
		t.Skip("requires ware1 BSP")
	}
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "ware1", Self: quake.Vec3{159.875, -1923.125, -61.875},
		Health: 27, Gravity: 800, OnGround: true,
		Movers: []quake.Mover{{ID: 44, Model: 11, Origin: quake.Vec3{0, 0, 346}, Solid: 31, SolidKnown: true}}}
	p := Planner{World: World{Geometry: &g}, ware1Cubes: ware1CubeProgress{secondCubePicked: true}}
	fire := quake.UserCmd{Msec: 100, Yaw: 1000, Pitch: 300, Buttons: 1}
	move, ok := p.ware1LeaveTrackLadder(s, fire, true)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[1] <= 0 ||
		move.Yaw != fire.Yaw || move.Pitch != fire.Pitch || move.Buttons != fire.Buttons {
		t.Fatalf("want to step north off the raised ladder while keeping aim and fire, got %+v and %+v", move, p.World.Command)
	}
	s.Self = quake.Vec3{110.375, -1941.75, -103.875}
	p.ware1Cubes.thirdCubePicked = true
	move, ok = p.ware1CubeVent(s, quake.UserCmd{Msec: 100})
	step = predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[1] <= 0 {
		t.Fatalf("want to rejoin the vent route from the lower shelf, got %+v and %+v", move, p.World.Command)
	}
}

func TestWare1LeavesLoweredHatchTowardCargoButton(t *testing.T) {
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
	s := quake.Snapshot{Map: "ware1", Health: 28, OnGround: true,
		Self: quake.Vec3{-979.875, -1760.75, -161.875},
		Movers: []quake.Mover{
			{Model: 12, Origin: quake.Vec3{0, 0, -250}, Solid: 31, SolidKnown: true},
			{Model: 67, Origin: ware1CargoDock, Solid: 31, SolidKnown: true},
		}}
	p := &Planner{Nav: n, World: World{Geometry: &g},
		campaignDependency: &CampaignDependency{DoorModel: 67, Goal: quake.Vec3{-1246, -1440, -167.875}}}
	cmd := quake.UserCmd{Msec: 100, Yaw: -4801, Pitch: 1500, Buttons: 1}
	move, ok := p.ware1LeaveLoweredHatch(s, cmd)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] >= 0 || step.Displacement[1] <= 0 ||
		move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch || move.Buttons != cmd.Buttons {
		t.Fatalf("want movement toward the landing with aim and fire preserved: %+v %t", move, ok)
	}
	s.Self = quake.Vec3{-1196.125, -1667.5, -161.875}
	move, ok = p.ware1LeaveLoweredHatch(s, cmd)
	step = predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] <= 0 || step.Displacement[1] <= 0 {
		t.Fatalf("want movement off the west side of the hatch toward the connected floor: %+v %t", move, ok)
	}
	s.Movers[0].Origin[2] = -240
	if _, ok := p.ware1LeaveLoweredHatch(s, cmd); ok {
		t.Fatal("attempted to leave the hatch before it reached the bottom")
	}
}

func TestWare1LeavesCargoTrainFromHullContact(t *testing.T) {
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
	s := quake.Snapshot{Map: "ware1", Health: 83, Gravity: 800, OnGround: true,
		Self: quake.Vec3{-1185.875, -1620.125, -74.875},
		Movers: []quake.Mover{
			{Model: 67, Origin: ware1CargoDock, Solid: 31, SolidKnown: true},
			{Model: 66}, {Model: 68}, {Model: 69}, {Model: 70}, {Model: 71},
			{Model: 12, Origin: quake.Vec3{0, 0, -250}},
		}}
	p := &Planner{Nav: n, World: World{Geometry: &g, Snapshot: s},
		campaignDependency: &CampaignDependency{DoorModel: 67, Goal: quake.Vec3{-1246, -1440, -167.875}}}
	_, ok := p.ware1LeaveCargoTrain(s, quake.UserCmd{Msec: 100})
	if !ok || p.jump == nil || !p.jump.ware1CargoDrop || p.jump.landing[0] <= s.Self[0] || p.jump.expectedDamage != 0 {
		t.Fatalf("want a safe dismount from the train's edge, got %+v %t", p.jump, ok)
	}
}

func TestWare1FloorReleaseApproachPreservesFire(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/ware1.aas"); err != nil {
		t.Skip("requires ware1 BSP/AAS")
	}
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	clearShot := true
	s := quake.Snapshot{Map: "ware1", Self: quake.Vec3{-679.875, -1711, -231.875}, OnGround: true, Health: 20,
		Enemies: []quake.Object{{Class: "monster_gunner", Origin: quake.Vec3{-447.75, -2205.75, -159.875}, ClearShot: &clearShot}}}
	p := &Planner{World: World{Geometry: &g, Goal: "reach_level_exit"},
		campaignDependency: &CampaignDependency{DoorModel: 53, Goal: quake.Vec3{-544, -1634, -231.875},
			Activation: quake.Activation{Trigger: quake.MapEntity{Model: 51}}}}
	cmd := quake.UserCmd{Msec: 100, Yaw: 23904, Pitch: 515, Buttons: 1}
	move, ok := p.ware1FloorDoorCombatMove(s, cmd)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] <= 0 || step.Displacement[1] <= 0 ||
		move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch || move.Buttons != cmd.Buttons {
		t.Fatalf("expected movement toward the release while preserving the shot: %+v %t", move, ok)
	}
	s.Enemies[0].Origin = quake.Vec3{-560, -1640, -231.875}
	if _, ok := p.ware1FloorDoorCombatMove(s, cmd); ok {
		t.Fatal("moved toward a nearby gunner blocking the approach")
	}
}

func TestWare1EastFloorRoutesToReleaseButton(t *testing.T) {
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
	s := quake.Snapshot{Map: "ware1", Health: 43, OnGround: true,
		Self: quake.Vec3{-322.25, -1696.125, -231.875}, Movers: []quake.Mover{{Model: 74}}}
	p := &Planner{Nav: n, World: World{Geometry: &g, Snapshot: s,
		Campaign: &CampaignDecision{State: "collect_ware1_power_cube"}},
		ware1Cubes: ware1CubeProgress{fusePicked: true}}
	goal, ok := p.ware1CubeGoal()
	if !ok || goal != ware1FloorDoorApproach {
		t.Fatalf("want the floor release approach, got %v %t", goal, ok)
	}
	route, ok := p.ware1CubeRoute(s, goal)
	if !ok || len(route) == 0 || route[0].Position[1] >= s.Self[1] {
		t.Fatalf("want the south detour around the closed door, got %v %t", route, ok)
	}
	west := s
	west.Self = quake.Vec3{-960.125, -1407.875, -167.875}
	west.Movers = []quake.Mover{{Model: 68}}
	p.World.Snapshot = west
	if goal, ok := p.ware1CubeGoal(); !ok || goal != ware1WestDoorDetour {
		t.Fatalf("want the north passage from the west corridor, got %v %t", goal, ok)
	}
	route, ok = p.ware1CubeRoute(west, ware1WestDoorDetour)
	if !ok || len(route) == 0 || route[0].Position[0] >= west.Self[0] {
		t.Fatalf("want to leave the closed one-way door through the west corridor, got %v %t", route, ok)
	}
	p.World.Snapshot.Self = ware1WestDoorDetour
	if goal, ok := p.ware1CubeGoal(); !ok || goal != ware1FloorDoorApproach {
		t.Fatalf("want the floor release after the north passage, got %v %t", goal, ok)
	}
	p.World.Snapshot = s
	p.ware1Cubes.floorDoorActivated = true
	if goal, ok := p.ware1CubeGoal(); !ok || goal != ware1TrainEntrance {
		t.Fatalf("want to resume the train route after activation, got %v %t", goal, ok)
	}
	p.ware1Cubes.trainBankReached = true
	p.ware1Cubes.trainActivated = true
	p.ware1Cubes.secondCubePicked = true
	p.ware1Cubes.thirdCubePicked = true
	p.ware1Cubes.trackLadderClimbed = true
	if goal, ok := p.ware1CubeGoal(); !ok || goal != ware1TrainEntrance {
		t.Fatalf("want to re-enter the train room after respawn, got %v %t", goal, ok)
	}
	if !p.ware1Cubes.thirdCubePicked || p.ware1Cubes.trackLadderClimbed || p.ware1Cubes.trainBankReached {
		t.Fatalf("want retained cube progress and a fresh approach, got %+v", p.ware1Cubes)
	}
	p.World.Snapshot.Self = quake.Vec3{-799.5, -2177.375, -199.875}
	if goal, ok := p.ware1CubeGoal(); !ok || goal != ware1TrackSwitch {
		t.Fatalf("want to revisit the ladder without collecting the cubes again, got %v %t", goal, ok)
	}
}

func TestWare1RespawnReentersThroughShortcut(t *testing.T) {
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
	s := quake.Snapshot{Map: "ware1", Health: 100, OnGround: true,
		Self:   quake.Vec3{-1155.125, 260.375, -103.875},
		Movers: []quake.Mover{{Model: 95, Solid: 31, SolidKnown: true}}}
	p := Planner{Nav: n, World: World{Geometry: &g, Snapshot: s,
		Campaign: &CampaignDecision{State: "collect_ware1_power_cube"}},
		ware1Cubes: ware1CubeProgress{fusePicked: true, floorDoorActivated: true,
			trainActivated: true, secondCubePicked: true, thirdCubePicked: true, reentering: true}}
	goal, ok := p.ware1CubeGoal()
	if !ok || goal != (quake.Vec3{-1472, -504, -103.875}) {
		t.Fatalf("want the shutter trigger, got %v %t", goal, ok)
	}
	route, ok := p.ware1CubeRoute(s, goal)
	if !ok || len(route) == 0 || route[0].Position[0] >= s.Self[0] {
		t.Fatalf("want to leave the blocked return gate, got %v %t", route, ok)
	}
	p.World.Snapshot.Movers[0].Origin[2] = 122
	deck, ok := p.ware1CubeGoal()
	if !ok || deck != (quake.Vec3{-480, -208, 88.375}) {
		t.Fatalf("want the fuse deck after the shutter opens, got %v %t", deck, ok)
	}
	p.World.Snapshot.Self = deck
	if _, ok := p.ware1CubeGoal(); !ok || p.ware1Cubes.reentering ||
		!p.ware1Cubes.secondCubePicked || !p.ware1Cubes.thirdCubePicked {
		t.Fatalf("want to resume with the retained cubes, got %+v", p.ware1Cubes)
	}
}

func TestWare1VentDropWithLowHealth(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/ware1.aas"); os.IsNotExist(err) {
		t.Skip("requires ware1 BSP/AAS")
	}
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "ware1", Health: 17, Gravity: 800, OnGround: true,
		Ducked: true, Self: quake.Vec3{-95.25, -1456.75, -39.875}}
	p := &Planner{World: World{Geometry: &g}, ware1Cubes: ware1CubeProgress{thirdCubePicked: true}}
	move, ok := p.ware1VentGrill(s, quake.UserCmd{Msec: 100}, false)
	if !ok || move.Up >= 0 || move.Forward == 0 && move.Side == 0 {
		t.Fatalf("want crouched movement across the edge at 17 health, got %+v %t", move, ok)
	}
	s.Health = 15
	if _, ok := p.ware1VentGrill(s, quake.UserCmd{Msec: 100}, false); ok {
		t.Fatal("attempted the drop without enough health for the landing")
	}
	clearShot := true
	s.Health = 24
	s.Self = quake.Vec3{-110.75, -1472.5, -39.875}
	s.Enemies = []quake.Object{{Class: "monster_gunner", Origin: quake.Vec3{48.375, -1454.25, -39.875}, ClearShot: &clearShot}}
	fire := quake.UserCmd{Msec: 100, Yaw: 1000, Pitch: 300, Buttons: 1}
	move, ok = p.ware1VentGrill(s, fire, true)
	step := predictCombatGroundStep(s, move)
	if !ok || move.Up >= 0 || step == nil || step.Displacement[0] <= 0 ||
		move.Yaw != fire.Yaw || move.Pitch != fire.Pitch || move.Buttons != fire.Buttons {
		t.Fatalf("expected crouched alignment while preserving the shot: %+v %t", move, ok)
	}
}

func TestWare1RaisedCubeRoutesAroundNorthFace(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires ware1 BSP")
	}
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "ware1", Self: quake.Vec3{-156.5, -2223.75, -199.875}, Health: 99, OnGround: true,
		Movers: []quake.Mover{{Model: 48, Origin: quake.Vec3{-108, -2272, -220}, Solid: 31, SolidKnown: true},
			{Model: 49, Origin: quake.Vec3{0, 0, 82}, Solid: 31, SolidKnown: true}}}
	p := Planner{World: World{Geometry: &g}, ware1Cubes: ware1CubeProgress{secondCubeRaised: true}}
	cmd := quake.UserCmd{Msec: 100}
	move, ok := p.ware1RaisedCubeCommand(s, cmd)
	if step := predictCombatGroundStep(s, move); !ok || step == nil || step.Displacement[0] >= 0 {
		t.Fatalf("want to start west of the cube platform, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{-220, -2220, -199.875}
	move, ok = p.ware1RaisedCubeCommand(s, cmd)
	if step := predictCombatGroundStep(s, move); !ok || step == nil || step.Displacement[1] >= 0 {
		t.Fatalf("want to follow the west aisle south, got %+v (%t)", move, ok)
	}
	s.Self[1] = -2340
	move, ok = p.ware1RaisedCubeCommand(s, cmd)
	if step := predictCombatGroundStep(s, move); !ok || step == nil || step.Displacement[0] <= 0 {
		t.Fatalf("want to rejoin the original pickup approach, got %+v (%t)", move, ok)
	}
}

func TestWare1TrainBankIncludesSupportedLandingOnTheLip(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/ware1.aas"); os.IsNotExist(err) {
		t.Skip("requires ware1 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(root + "/maps/ware1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "ware1", Health: 99, OnGround: true,
		Self: quake.Vec3{-697, -2153.625, -199.875}}
	p := Planner{Nav: nav, World: World{Geometry: &g, Snapshot: s}, routeKnown: true,
		ware1Cubes: ware1CubeProgress{fusePicked: true, floorDoorActivated: true}}
	if goal, ok := p.ware1CubeGoal(); !ok || goal != ware1TrainConsole || !p.ware1Cubes.trainBankReached || p.routeKnown {
		t.Fatalf("landed at track edge but still returning to entrance: %v %+v", goal, p.ware1Cubes)
	}
	s.OnGround = false
	if p.ware1OnTrainBank(s) {
		t.Fatal("mid-air position counted as landing")
	}
	s.OnGround = true
	s.Self = quake.Vec3{-800, -2048, -231.875}
	if p.ware1OnTrainBank(s) {
		t.Fatal("center rail counted as bank")
	}
	s.Self = quake.Vec3{-697, -2150, -199.875}
	if p.ware1OnTrainBank(s) {
		t.Fatal("overhanging position without support accepted")
	}
}

func TestWare1ContinuesTrackJumpFromRailWhileFiring(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	aas := root + "/maps/ware1.aas"
	if _, err := os.Stat(aas); os.IsNotExist(err) {
		t.Skip("requires ware1 BSP/AAS")
	}
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(aas)
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "ware1", Health: 99, Gravity: 800, OnGround: true,
		Self: quake.Vec3{-798.75, -2056.75, -231.875}, SelfVelocity: quake.Vec3{-1.5, -16.375, 0}}
	p := Planner{Nav: nav, World: World{Geometry: &g, Snapshot: s},
		ware1Cubes: ware1CubeProgress{floorDoorActivated: true}}
	fire := quake.UserCmd{Msec: 100, Yaw: 1000, Pitch: 300, Buttons: 1}
	move, ok := p.ware1TrackJumpWithAim(s, fire)
	if !ok || p.jump == nil || p.jump.ware1TrackLeap != 2 || p.jump.runup[1] <= s.Self[1] || move.Up != 0 ||
		move.Yaw != fire.Yaw || move.Pitch != fire.Pitch || move.Buttons != fire.Buttons {
		t.Fatalf("want to prepare a supported run-up while retaining aim and fire, got %+v (%t) flight %+v", move, ok, p.jump)
	}
}

func TestWare1RejoinsVentAndTrainJumpApproaches(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires ware1 BSP")
	}
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "ware1", Health: 7, Gravity: 800, OnGround: true,
		Self: quake.Vec3{80.125, -1863.625, -103.875}}
	p := Planner{World: World{Geometry: &g},
		ware1Cubes: ware1CubeProgress{floorDoorActivated: true, thirdCubePicked: true}}
	cmd := quake.UserCmd{Msec: 100}
	move, ok := p.ware1CubeVent(s, cmd)
	if step := predictCombatGroundStep(s, move); !ok || step == nil || step.Displacement[0] <= 0 {
		t.Fatalf("want to step east onto the shelf before turning to the ramp, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{-39.875, -1872.25, -39.875}
	move, ok = p.ware1CubeVent(s, cmd)
	if step := predictCombatGroundStep(s, move); !ok || step == nil || step.Displacement[1] <= 0 {
		t.Fatalf("want to rejoin the duct from its west edge, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{103.5, -1946.5, -103.875}
	move, ok = p.ware1CubeVent(s, cmd)
	if step := predictCombatGroundStep(s, move); !ok || step == nil || step.Displacement[1] <= 0 {
		t.Fatalf("want to follow the supported shelf north to the vent ramp, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{-798.125, -1909, -231.875}
	p.goalPoint = ware1TrainEntrance
	move, ok = p.ware1TrackJumpCommand(s, cmd)
	if step := predictCombatGroundStep(s, move); !ok || step == nil || step.Displacement[1] >= 0 ||
		p.World.Command.MoveSource != "ware1_track_jump_approach" || p.jump != nil {
		t.Fatalf("want a supported southern step before the run-up, got %+v (%t)", move, ok)
	}
}

func TestWare1StorageHatchUsesHigherShelfWithLowHealth(t *testing.T) {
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
	s := quake.Snapshot{Map: "ware1", Health: 10, Gravity: 800, OnGround: true,
		Self:   quake.Vec3{688.875, -988.75, -39.875},
		Movers: []quake.Mover{{Model: 44}, {Model: 80, Origin: quake.Vec3{0, -290, 0}}}}
	p := Planner{Nav: n, World: World{Geometry: &g, Snapshot: s},
		ware1Cubes: ware1CubeProgress{thirdCubePicked: true}}
	if _, ok := p.ware1StorageHatchButton(s, quake.UserCmd{Msec: 100}); !ok ||
		p.jump == nil || p.jump.expectedDamage != 0 || p.jump.landing[2] < -170 {
		t.Fatalf("want the higher shelf without expected damage, got %+v", p.jump)
	}
	p.jump = nil
	s.Movers[1].Origin = quake.Vec3{}
	if _, ok := p.ware1StorageHatchButton(s, quake.UserCmd{Msec: 100}); ok {
		t.Fatal("attempted the walk-off before the hatch opened")
	}
	s.Self = quake.Vec3{588.5, -912.125, -39.875}
	if move, ok := p.ware1StorageHatchButton(s, quake.UserCmd{Msec: 100}); !ok || move.Forward <= 0 {
		t.Fatalf("want movement from the AAS arrival point toward the hatch button, got %+v (%t)", move, ok)
	}
}

func TestWare1RaisedCargoHoistKeepsAimWhileLeaving(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires ware1 BSP")
	}
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	visible := true
	s := quake.Snapshot{Map: "ware1", Self: quake.Vec3{625, -419, -94.875},
		Health: 100, Gravity: 800, OnGround: true,
		Movers: []quake.Mover{{Model: 39, Origin: quake.Vec3{1, 1, 393}}},
		Enemies: []quake.Object{{Class: "monster_soldier", Origin: quake.Vec3{537.625, -445.375, -103.875},
			ClearShot: &visible}}}
	p := Planner{World: World{Geometry: &g}, ware1Cubes: ware1CubeProgress{storageHoistsStarted: true}}
	fire := quake.UserCmd{Msec: 100, Yaw: -27000, Pitch: 2000, Buttons: 1}
	move, ok := p.ware1StorageCargoHoist(s, fire, true)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[1] >= 0 ||
		move.Yaw != fire.Yaw || move.Pitch != fire.Pitch || move.Buttons != fire.Buttons {
		t.Fatalf("want a supported step toward the landing while firing: %+v (%t)", move, ok)
	}
	s.OnGround = false
	if _, ok := p.ware1StorageCargoHoist(s, fire, true); ok {
		t.Fatal("attempted a combat step without ground contact")
	}
}

func TestWare1HoistLandingResumesLastCubeAfterRespawn(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/ware1.aas"); os.IsNotExist(err) {
		t.Skip("requires ware1 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(root + "/maps/ware1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "ware1", Health: 83, OnGround: true,
		Self: quake.Vec3{576.875, -446.25, -103.875}}
	p := Planner{Nav: n, World: World{Geometry: &g, Snapshot: s},
		ware1Cubes: ware1CubeProgress{fusePicked: true, floorDoorActivated: true,
			thirdCubePicked: true, storageHoistsStarted: true}}
	flag := quake.Vec3{-8, -528, -103.625}
	if goal, ok := p.ware1CubeGoal(); !ok || goal != flag {
		t.Fatalf("want the last cube from the cargo landing, got %v (%t)", goal, ok)
	}
	p.World.Snapshot.Self = ware1TrainEntrance
	if goal, ok := p.ware1CubeGoal(); !ok || goal != ware1TrainEntrance {
		t.Fatalf("want to retain train reentry for the lower approach, got %v (%t)", goal, ok)
	}
}

func TestWare1SecondStorageLiftDescent(t *testing.T) {
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	g, n := loadMatrixLevel(t, "ware1")
	p := Planner{Campaign: true, Nav: n, goalPoint: ware1HoistStaging, World: World{Geometry: g, Goal: "reach_level_exit"},
		ware1Cubes: ware1CubeProgress{fusePicked: true, thirdCubePicked: true, storageHoistsStarted: true}}
	for _, tc := range []struct {
		at     quake.Vec3
		height float64
	}{
		{quake.Vec3{366.125, -690.875, -231.875}, -250},
		{quake.Vec3{391.375, -694.75, -351.875}, -120},
		{quake.Vec3{400, -720, -481.875}, -250},
		{quake.Vec3{470, -720, -487.875}, 0},
	} {
		s := quake.Snapshot{Map: "ware1", Health: 23, Self: tc.at, Gravity: 800, PMStateKnown: true, OnGround: true, Movers: []quake.Mover{{Model: 42, Origin: quake.Vec3{0, 0, tc.height}, Solid: 31, SolidKnown: true}}}
		cmd := quake.UserCmd{Msec: 100}
		move, ok := p.ware1StorageLowerLift(s, cmd, false)
		if !ok || move.Forward == 0 && move.Side == 0 {
			t.Errorf("stopped at %v: %+v", s.Self, move)
			continue
		}
		f, why := g.ForecastDryMove(nil, s, move)
		if why != "" || quake.Horizontal(f.Position, s.Self) < 2 || tc.at[2] > -470 && f.Position[1] >= s.Self[1] ||
			tc.at[2] <= -470 && f.Position[0] <= s.Self[0] {
			t.Errorf("bad descent at %v: %v %v", tc.at, f, why)
		}
		p.ware1Cubes.flagPicked = true
		if _, ok := p.ware1StorageLowerLift(s, cmd, false); ok {
			t.Error("capture return route after last cube")
		}
		p.ware1Cubes.flagPicked = false
	}
}

func TestWare1ReturnsToPoweredHoistAfterFallingBelowLadder(t *testing.T) {
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/ware1.aas"); os.IsNotExist(err) {
		t.Skip("requires ware1 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(root + "/maps/ware1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "ware1", Self: quake.Vec3{339.75, -699.375, -231.875}, OnGround: true, Health: 39}
	p := Planner{Nav: nav, routeKnown: true, World: World{Geometry: &g, Snapshot: s},
		ware1Cubes: ware1CubeProgress{fusePicked: true, thirdCubePicked: true, storageHoistsStarted: true, storageHoistExited: true}}
	goal, ok := p.ware1CubeGoal()
	if !ok || goal != ware1HoistStaging || p.routeKnown || p.ware1Cubes.storageHoistExited || !p.ware1Cubes.thirdCubePicked {
		t.Fatalf("expected the powered hoist to become the recovery goal, got %v (%t) %+v", goal, ok, p.ware1Cubes)
	}
	p.World.Snapshot.Self = quake.Vec3{359, -694, -231.875}
	if goal, ok := p.ware1CubeGoal(); !ok || goal != ware1HoistStaging {
		t.Fatalf("expected to retain the hoist goal on the next ledge, got %v (%t)", goal, ok)
	}
	s.Self = quake.Vec3{339, -695.25, -487.875}
	p.World.Snapshot = s
	p.CampaignRoute = []string{"ware1", "bunk1", "ware2"}
	p.ware1Cubes.flagPicked, p.ware1Cubes.storageHoistExited = true, true
	goal, ok = p.campaignGoal(s)
	if !ok || goal != ware1HoistStaging || p.ware1Cubes.storageHoistExited {
		t.Fatalf("expected to return via the cargo hoist after taking the last cube, got %v (%t)", goal, ok)
	}
	s.Self = quake.Vec3{625, -423, -160}
	p.World.Snapshot = s
	if goal, ok := p.campaignGoal(s); !ok || goal != ware1HoistStaging {
		t.Fatalf("expected to finish the ride before resuming the exit route, got %v (%t)", goal, ok)
	}
}

func TestWare1ReturnCrossesStorageLiftLipWithLastCube(t *testing.T) {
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
	s := quake.Snapshot{Map: "ware1", Self: quake.Vec3{343, -688.875, -231.875}, OnGround: true,
		Health: 53, Movers: []quake.Mover{{ID: 208, Model: 42, Solid: 31, SolidKnown: true}}}
	p := Planner{Nav: n, routeKnown: true, goalPoint: quake.Vec3{-2912, -580, 24.125},
		World: World{Geometry: &g, Goal: "reach_level_exit"}, ware1Cubes: ware1CubeProgress{flagPicked: true}}
	fire := quake.UserCmd{Msec: 100, Buttons: 1}
	move, ok := p.ware1ReturnStairs(s, fire)
	if !ok || move.Forward <= 0 || p.routeKnown || move.Buttons != fire.Buttons ||
		p.World.Command.MoveSource != "ware1_return_lift_lip" {
		t.Fatalf("want to step east onto the connected return aisle, got %+v", move)
	}
}

func TestWare1StorageHoistStairStepsDownToButton(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires ware1 BSP")
	}
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "ware1", Health: 90, Gravity: 800, OnGround: true,
		Self: quake.Vec3{959.25, -730.125, -327.875}, Movers: []quake.Mover{
			{Model: 38, Origin: quake.Vec3{1, 1, 393}}, {Model: 42},
			{Model: 39, Origin: quake.Vec3{1, 1, 9}}, {Model: 40},
		}}
	p := Planner{goalPoint: ware1HoistButtonApproach, World: World{Geometry: &g},
		ware1Cubes: ware1CubeProgress{thirdCubePicked: true}}
	move, ok := p.ware1StorageHoistStair(s, quake.UserCmd{Msec: 100})
	if !ok || move.Forward <= 0 || p.World.Command.MoveSource != "ware1_storage_hoist_stair" {
		t.Fatalf("want movement toward the checked tread, got %+v (%t)", move, ok)
	}
	p.ware1Cubes.storageHoistsStarted = true
	p.goalPoint = ware1HoistStaging
	s.Self = quake.Vec3{969.875, -729.25, -343.875}
	move, ok = p.ware1StorageHoistStair(s, quake.UserCmd{Msec: 100})
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] >= 0 {
		t.Fatalf("want to climb back toward the upper tread after the button, got %+v (%t)", move, ok)
	}
}

func TestWare1StoragePitRimDropsToAisle(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	aas := root + "/maps/ware1.aas"
	if _, err := os.Stat(aas); os.IsNotExist(err) {
		t.Skip("requires ware1 BSP/AAS")
	}
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(aas)
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "ware1", Self: quake.Vec3{655.75, -403.125, -462.875}, Health: 32, Gravity: 800, OnGround: true,
		Movers: []quake.Mover{
			{Model: 27, Solid: 31, SolidKnown: true}, {Model: 28, Solid: 31, SolidKnown: true},
			{Model: 38, Origin: quake.Vec3{1, 1, 393}, Solid: 31, SolidKnown: true},
			{Model: 39, Origin: quake.Vec3{1, 1, 9}, Solid: 31, SolidKnown: true},
			{Model: 40, Solid: 31, SolidKnown: true}, {Model: 42, Solid: 31, SolidKnown: true},
		}}
	p := Planner{Nav: nav, goalPoint: ware1HoistButtonApproach, World: World{Geometry: &g, Goal: "reach_level_exit", Snapshot: s}}
	move, ok := p.ware1StoragePitRimDrop(s, quake.UserCmd{Msec: 100})
	if !ok || p.jump == nil || p.jump.expectedDamage != 0 || move.Up != 0 {
		above, below := quake.Vec3{688, -435, s.Self[2]}, quake.Vec3{688, -435, -498}
		t.Fatalf("want a checked walk off the rim without fall damage, got %+v (%t) flight %+v, path %+v, floor %+v", move, ok, p.jump,
			g.TracePlayerWithEntities(s.Self, above, false, s.Movers, nil), g.TracePlayerWithEntities(above, below, false, s.Movers, nil))
	}
}

func TestWare1StorageLiftLeavesTheRimWhileFiring(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/ware1.aas"); err != nil {
		t.Skip("requires ware1 BSP/AAS")
	}
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	clearShot := true
	s := quake.Snapshot{Map: "ware1", Self: quake.Vec3{355.5, -800.25, -481.875}, Health: 94, OnGround: true,
		Movers:  []quake.Mover{{Model: 42, Solid: 31, SolidKnown: true, Origin: quake.Vec3{0, 0, -250}}},
		Enemies: []quake.Object{{Class: "monster_berserk", Origin: quake.Vec3{751.5, -665.75, -487.875}, ClearShot: &clearShot}}}
	p := &Planner{World: World{Geometry: &g}, ware1Cubes: ware1CubeProgress{thirdCubePicked: true}}
	fire := quake.UserCmd{Msec: 100, Yaw: 1000, Pitch: 300, Buttons: 1}
	move, ok := p.ware1StorageLowerLift(s, fire, true)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] <= 0 || step.Displacement[1] <= 0 ||
		move.Yaw != fire.Yaw || move.Pitch != fire.Pitch || move.Buttons != fire.Buttons {
		t.Fatalf("expected movement toward the platform center with aim and fire preserved: %+v %t", move, ok)
	}
	s.Self[2] += 8
	if _, ok := p.ware1StorageLowerLift(s, fire, true); ok {
		t.Fatal("combat movement should yield when the hull is unsupported by the lift")
	}
	p.goalPoint = ware1HoistButtonApproach
	s.Self = quake.Vec3{471, -729, -487.875}
	s.Enemies[0].Origin = quake.Vec3{472.125, -766.875, -487.875}
	move, ok = p.ware1StorageLowerLift(s, fire, true)
	step = predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] <= 0 || step.Displacement[1] <= 0 || move.Buttons != fire.Buttons {
		t.Fatalf("expected continued movement east along the north aisle: %+v %t", move, ok)
	}
	s.Enemies = nil
	s.Movers[0].Origin = quake.Vec3{}
	s.Self = quake.Vec3{408.375, -678.125, -487.875}
	move, ok = p.ware1StorageLowerLift(s, fire, false)
	step = predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] <= 0 || math.Abs(step.Displacement[1]) > 1 {
		t.Fatalf("expected the raised lift's east side to clear before turning, got %+v %t", move, ok)
	}
	s.Self[0] = 467
	move, ok = p.ware1StorageLowerLift(s, fire, false)
	step = predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[1] >= 0 || math.Abs(step.Displacement[0]) > 1 {
		t.Fatalf("expected to turn into the aisle after clearing the shaft, got %+v %t", move, ok)
	}
	s.Self = quake.Vec3{450.5, -753.125, -231.875}
	s.Movers[0].Origin[2] = -250
	p.goalPoint = quake.Vec3{-8, -528, -103.625}
	route := quake.UserCmd{Msec: 100, Forward: 120}
	if move, ok := p.ware1StorageLowerLift(s, route, false); ok || move != route {
		t.Fatalf("the lowered platform must leave the upper east ledge to the route, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{437, -757.125, -231.875}
	if move, ok := p.ware1StorageLowerLift(s, route, false); ok || move != route {
		t.Fatalf("the upper lip over the lowered platform must also retain the route, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{371.75, -751.875, -487.875}
	s.Movers[0].Origin[2] = 0
	p.goalPoint = ware1HoistButtonApproach
	if move, ok := p.ware1StorageLowerLift(s, route, false); ok || move != route {
		t.Fatalf("the lower floor beneath the raised platform must retain the route, got %+v (%t)", move, ok)
	}
}

func TestWare1ShortcutLiftDropWithLowHealth(t *testing.T) {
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
	s := quake.Snapshot{Map: "ware1", Health: 30, Gravity: 800, OnGround: true,
		Self: quake.Vec3{-1229.25, -459.375, 88.125}, Movers: []quake.Mover{{Model: 99}}}
	goal := quake.Vec3{-1456, -480, -103.875}
	p := &Planner{Nav: n, World: World{Geometry: &g, Snapshot: s, Goal: "reach_level_exit"},
		goalPoint: goal, campaignDependency: &CampaignDependency{DoorModel: 95, ButtonMoved: true, ProbeFrom: goal}}
	_, ok := p.ware1LeaveShortcutLift(s, quake.UserCmd{Msec: 100})
	if !ok || p.jump == nil || p.jump.landing[0] >= -1280 || p.jump.expectedDamage != 6 {
		t.Fatalf("want a verified drop west of the lift at 30 health, got %+v %t", p.jump, ok)
	}
	p.jump = nil
	s.Health = 15
	p.World.Snapshot = s
	if _, ok := p.ware1LeaveShortcutLift(s, quake.UserCmd{Msec: 100}); ok {
		t.Fatal("attempted the lift drop without enough health for the landing")
	}
}

func TestWare1ClearWestButtonCornerPreservesAim(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/ware1.aas"); os.IsNotExist(err) {
		t.Skip("requires ware1 BSP/AAS")
	}
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "ware1", Health: 100, Gravity: 800,
		Self:   quake.Vec3{-1719.5, -152.125, 10.75},
		Movers: []quake.Mover{{Model: 109, Origin: quake.Vec3{10, 0, 0}, Solid: 31, SolidKnown: true}}}
	p := &Planner{World: World{Geometry: &g}}
	cmd := quake.UserCmd{Forward: 115, Up: 400, Pitch: 1500, Buttons: 1, Msec: 100}
	move := p.ware1ClearWestButtonCorner(s, cmd)
	if move.Forward >= 0 || move.Up != 0 || move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch || move.Buttons != cmd.Buttons {
		t.Fatalf("want westward movement without interrupting aim or fire, got %+v", move)
	}
	s.Self[0] -= 28
	if got := p.ware1ClearWestButtonCorner(s, cmd); got != cmd {
		t.Fatalf("corner movement should end on the landing, got %+v", got)
	}
}
func TestWare1ShortcutLiftClearsTriggerAtLowHealth(t *testing.T) {
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "ware1")
	if err != nil {
		t.Skipf("requires ware1 BSP: %v", err)
	}
	n, err := quake.LoadAAS("../../workspace/runtime/q2go/baseq2/maps/ware1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "ware1", Self: quake.Vec3{-1227.125, -457, 88.125}, Health: 4, Gravity: 800, OnGround: true,
		Movers: []quake.Mover{{Model: 99, SolidKnown: true, Solid: 31}}}
	p := Planner{Nav: n, World: World{Geometry: &g, Goal: "reach_level_exit"},
		campaignDependency: &CampaignDependency{DoorModel: 95, ButtonMoved: true}}
	move, ok := p.ware1LeaveShortcutLift(s, quake.UserCmd{Msec: 100})
	if !ok || move.Side >= 0 || p.World.Command.MoveSource != "ware1_shortcut_lift_clear_trigger" {
		t.Fatalf("expected to move toward the north edge of the lift, got %+v (%t)", move, ok)
	}
	s.Self[1] = -451
	s.Movers[0].Origin[2] = -5
	if move, ok := p.ware1LeaveShortcutLift(s, quake.UserCmd{Msec: 100, Forward: 130}); !ok || move.Forward != 0 {
		t.Fatalf("expected to hold while the lift begins moving down, got %+v (%t)", move, ok)
	}
	s.Movers[0].Origin[2], s.Self[2] = -100, -11.875
	move, ok = p.ware1LeaveShortcutLift(s, quake.UserCmd{Msec: 100, Forward: 130})
	if !ok || move.Forward != 0 || move.Side != 0 || p.World.Command.MoveSource != "ware1_shortcut_lift_ride_down" {
		t.Fatalf("expected to stay on the descending lift, got %+v (%t)", move, ok)
	}
}
