package bot

import (
	"os"
	"testing"

	"q2coopbot/internal/quake"
)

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
	move, ok := p.ware1VentGrill(s, quake.UserCmd{Msec: 100})
	if !ok || move.Up >= 0 || move.Forward == 0 && move.Side == 0 {
		t.Fatalf("want crouched movement across the edge at 17 health, got %+v %t", move, ok)
	}
	s.Health = 15
	if _, ok := p.ware1VentGrill(s, quake.UserCmd{Msec: 100}); ok {
		t.Fatal("attempted the drop without enough health for the landing")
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
		Self: quake.Vec3{-1719.5, -152.125, 10.75},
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
