package bot

import (
	"os"
	"testing"

	"q2coopbot/internal/quake"
)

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
	move, ok := p.ware1TrackUnderpass(s, quake.UserCmd{Msec: 100})
	step := predictCombatGroundStep(s, move)
	if !ok || move.Up >= 0 || step == nil || step.Displacement[0] <= 0 {
		t.Fatalf("want a crouched eastward step under the tracks, got %+v and %+v", move, p.World.Command)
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
