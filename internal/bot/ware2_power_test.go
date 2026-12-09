package bot

import (
	"math"
	"os"
	"testing"

	"q2coopbot/internal/quake"
)

func TestWare2CombatRetreatStaysInWarehouse(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires ware2 BSP")
	}
	g, err := quake.LoadMap(root, "ware2")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{campaignDestination: "jail1", World: World{Geometry: &g}}
	s := quake.Snapshot{Map: "ware2", Health: 100, OnGround: true, Gravity: 800,
		Self: quake.Vec3{-822, -84.75, 24.125}, SelfVelocity: quake.Vec3{-225, -90, 0}}
	fire := quake.UserCmd{Forward: -300, Side: 50, Up: 200, Buttons: 1, Msec: 100}
	move := p.guardWare2ReturnExit(s, fire)
	step := predictCombatGroundStep(s, move)
	if step == nil || step.Displacement[0] <= 0 || move.Yaw != fire.Yaw || move.Buttons != fire.Buttons ||
		p.World.Command.MoveSource != "ware2_return_exit_egress" {
		t.Fatalf("want to move east without changing the combat aim, got %+v", move)
	}
	p.campaignDestination = "bunk1"
	if got := p.guardWare2ReturnExit(s, fire); got != fire {
		t.Fatal("an intended return should remain available")
	}
}

func TestWare2CloseParasiteRetreatKeepsAimAndFire(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires ware2 BSP")
	}
	g, err := quake.LoadMap(assets, "ware2")
	if err != nil {
		t.Fatal(err)
	}
	visible := true
	enemy := quake.Object{Class: "monster_parasite", Origin: quake.Vec3{636, 69.875, 24}, ClearShot: &visible}
	s := quake.Snapshot{Map: "ware2", Self: quake.Vec3{668.125, 99.875, 24.125}, OnGround: true, Health: 3,
		Enemies: []quake.Object{enemy}}
	p := Planner{campaignDestination: "jail1", ware2Power: ware2PowerProgress{powered: true}, World: World{Geometry: &g}}
	cmd := quake.UserCmd{Msec: 100, Yaw: -8800, Buttons: 1}
	move := p.ware2CloseParasiteRetreat(s, cmd)
	step := predictCombatGroundStep(s, move)
	if step == nil || move.Yaw != cmd.Yaw || move.Buttons != cmd.Buttons ||
		step.Displacement[0]*(s.Self[0]-enemy.Origin[0])+step.Displacement[1]*(s.Self[1]-enemy.Origin[1]) <= 0 {
		t.Fatalf("expected to increase distance while preserving aim and fire, got %+v and %+v", move, step)
	}
}

func TestWare2CombatLeavesPowerLiftAtUpperStop(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/ware2.aas"); os.IsNotExist(err) {
		t.Skip("requires ware2 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "ware2")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(root + "/maps/ware2.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "ware2", Self: quake.Vec3{154.125, -1023.625, 216.125}, OnGround: true, Health: 100,
		Movers: []quake.Mover{{Model: 93, SolidKnown: true, Solid: 31, Origin: quake.Vec3{0, 0, -4}}}}
	ride := &elevatorRide{model: 93, stage: "ride"}
	p := Planner{Nav: nav, routeKnown: true, campaignDestination: "jail1", elevator: ride,
		goalPoint: quake.Vec3{972, 560, -487.875}, ware2Power: ware2PowerProgress{powered: true},
		World: World{Geometry: &g, Goal: "reach_level_exit", Snapshot: s}}
	cmd := quake.UserCmd{Pitch: -65, Yaw: 16390, Buttons: 1, Msec: 100}
	if _, ok := p.ware2ConsoleCombatMove(s, cmd); ok || p.elevator != ride {
		t.Fatal("an ascending elevator must retain control")
	}
	s.Movers[0].Origin = quake.Vec3{}
	move, ok := p.ware2ConsoleCombatMove(s, cmd)
	step := predictCombatGroundStep(s, move)
	if !ok || p.elevator != nil || p.routeKnown || step == nil || step.Displacement[1] <= 0 ||
		move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch {
		t.Fatalf("expected northward exit with aim and fire preserved, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{171.75, -1071, 216.125}
	ride.stage = "wait_bottom"
	p.elevator = ride
	move, ok = p.ware2LeaveUpperPowerLift(s, cmd)
	step = predictCombatGroundStep(s, move)
	if !ok || p.elevator != nil || step == nil || step.Displacement[1] <= 0 {
		t.Fatalf("expected to leave the platform from its south edge, got %+v (%t)", move, ok)
	}
}

func TestWare2ClearsRaisedLiftShaftBeforeBoarding(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires ware2 BSP")
	}
	g, err := quake.LoadMap(assets, "ware2")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "ware2", Self: quake.Vec3{96.625, -991.5, 24.125}, OnGround: true, Health: 98,
		Movers: []quake.Mover{{Model: 93, SolidKnown: true, Solid: 31}}}
	gate := quake.Vec3{46.864, -1024, 25}
	board := quake.Waypoint{Position: gate, Model: 93, Rise: 186, ToArea: 2104}
	p := Planner{elevator: &elevatorRide{model: 93, toArea: 2104, gate: gate, stage: "wait_bottom"},
		World: World{Geometry: &g, Snapshot: s}}
	move := p.elevatorCommand(quake.UserCmd{Msec: 100}, board)
	step := predictCombatGroundStep(s, move)
	if p.World.Elevator != "wait_bottom" || step == nil || step.Displacement[0] >= 0 || math.Abs(step.Displacement[1]) > .01 {
		t.Fatalf("expected to move straight west out from under the raised lift, got %+v and %+v", move, step)
	}
	s.Self = quake.Vec3{134.125, -977.25, 24.125}
	p.World.Snapshot = s
	move = p.elevatorCommand(quake.UserCmd{Msec: 100}, board)
	step = predictCombatGroundStep(s, move)
	if step == nil || step.Displacement[0] >= 0 || math.Abs(step.Displacement[1]) > .01 {
		t.Fatalf("expected to clear the lift's northern edge before turning, got %+v and %+v", move, step)
	}
	s.Self[1] = -991.5
	s.Self[0] = 47
	p.World.Snapshot = s
	move = p.elevatorCommand(quake.UserCmd{Msec: 100}, board)
	step = predictCombatGroundStep(s, move)
	if step == nil || step.Displacement[1] >= 0 {
		t.Fatalf("expected to line up with the boarding point outside the shaft, got %+v and %+v", move, step)
	}
}

func TestWare2RecognizesConsoleFusesBeforeInventoryRefresh(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/ware2.aas"); os.IsNotExist(err) {
		t.Skip("requires ware2 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "ware2")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(root + "/maps/ware2.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "ware2", Health: 100, InventoryKnown: true,
		Inventory: []quake.InventoryItem{{Name: "Power Cube", Count: 3}}}
	p := Planner{Nav: n, World: World{Geometry: &g, Campaign: &CampaignDecision{}},
		ware2Power: ware2PowerProgress{cubes: 3}}
	fuses := []quake.Object{
		{ModelPath: "models/items/keys/power/tris.md2", Origin: quake.Vec3{-96, -1168, 71}},
		{ModelPath: "models/items/keys/power/tris.md2", Origin: quake.Vec3{1040, 576, -440.875}},
	}
	s.CollisionBodies = fuses[:1]
	p.ware2PowerGoal(s)
	if !p.ware2Power.powered || p.ware2Power.unlocked {
		t.Fatalf("want only the power console confirmed, got %+v", p.ware2Power)
	}
	s.CollisionBodies = fuses[1:]
	p.ware2PowerGoal(s)
	if !p.ware2Power.unlocked || p.ware2Power.exitOpened {
		t.Fatalf("want the cargo console confirmed, got %+v", p.ware2Power)
	}
}

func TestWare2ExitRampChecksAndClearsRiser(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/maps/ware2.aas"); os.IsNotExist(err) {
		t.Skip("requires ware2 BSP/AAS")
	}
	g, err := quake.LoadMap(assets, "ware2")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(assets + "/maps/ware2.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "ware2", Self: quake.Vec3{1263.875, -783.625, 128.75}, OnGround: true, Health: 73}
	goal := quake.Vec3{2700, 1888, -239.875}
	route, ok := nav.Route(s.Self, goal)
	if !ok {
		t.Fatal("expected the authored walking reach at the riser")
	}
	p := Planner{Nav: nav, campaignDestination: "jail1", goalPoint: goal, ware2Power: ware2PowerProgress{exitOpened: true},
		World: World{Geometry: &g, Goal: "reach_level_exit", Snapshot: s, Route: route}}
	if !p.planWare2ExitRampRiser(s) {
		t.Fatal("expected a verified landing on the upper ramp")
	}
	move, active := p.jumpCommand(quake.UserCmd{Msec: 100})
	if !active || move.Up <= 0 || move.Forward != 0 || move.Side != 0 {
		t.Fatalf("expected to clear the riser before adding horizontal movement, got %+v and %t", move, active)
	}
}

func TestWare2DetentionLiftBoardsAndLeavesOnConveyorSide(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/maps/ware2.aas"); os.IsNotExist(err) {
		t.Skip("requires ware2 BSP and AAS")
	}
	g, err := quake.LoadMap(assets, "ware2")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(assets + "/maps/ware2.aas")
	if err != nil {
		t.Fatal(err)
	}
	d := &CampaignDecision{}
	p := Planner{Nav: n, World: World{Geometry: &g, Campaign: d}}
	p.ware2Power.exitOpened = true
	s := quake.Snapshot{Map: "ware2", Self: ware2DetentionLiftDock, Health: 51,
		OnGround: true, PMStateKnown: true, PMFlags: 4, Gravity: 800, Frame: 18}
	if goal, ok := p.ware2DetentionLiftGoal(s, d); !ok || goal != ware2DetentionLiftDock || d.State != ware2DetentionLiftStage {
		t.Fatalf("want route to the transport dock, got goal %v, state %s", goal, d.State)
	}
	fire := quake.UserCmd{Msec: 100, Buttons: 1}
	move, ok := p.ware2DetentionLiftMove(s, fire)
	if !ok || move.Forward >= 0 || move.Buttons != fire.Buttons || p.World.Command.MoveSource != "ware2_detention_lift_board" {
		t.Fatalf("want supported boarding movement while firing, got %+v", move)
	}
	s.Self = quake.Vec3{736, -602, 85.125}
	s.Movers = []quake.Mover{{Model: 57, Solid: 31, SolidKnown: true, Origin: quake.Vec3{1, -99, 253}}}
	p.World.Snapshot = s
	move, ok = p.ware2DetentionLiftMove(s, fire)
	if !ok || move.Up <= 0 || move.Buttons != fire.Buttons || p.jump == nil ||
		p.jump.landing != (quake.Vec3{736, -708, 24.125}) {
		t.Fatalf("want safe jump to the conveyor bank, got %+v and flight %+v", move, p.jump)
	}
	s.Self = quake.Vec3{735.875, -729.875, 24.125}
	if _, ok := p.ware2DetentionLiftGoal(s, d); ok || !p.ware2Power.conveyorReached || p.jump != nil {
		t.Fatal("standing on the conveyor bank should resume the exit route")
	}
	p.campaignDestination = "jail1"
	p.World.Goal = "recover_health"
	move, ok = p.ware2ConveyorBankMove(s, fire)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[1] >= 0 || move.Buttons != fire.Buttons {
		t.Fatalf("want to clear the landing lip before taking the health route, got %+v", move)
	}
	p.campaignDependency = &CampaignDependency{DoorModel: 60, Activation: quake.Activation{Trigger: quake.MapEntity{Model: 56}}}
	p.routeKnown = true
	s.Self = quake.Vec3{1011.875, -326.375, -167.875}
	p.ware2RecoverDetentionLift(s)
	if p.ware2Power.conveyorReached || p.campaignDependency != nil || p.routeKnown {
		t.Fatal("a fall onto the lower floor should route back to the powered lift")
	}
	if goal, ok := p.ware2DetentionLiftGoal(s, d); !ok || goal != ware2DetentionLiftDock {
		t.Fatalf("want the native dock after the fall, got %v (%t)", goal, ok)
	}
}

func TestWare2CargoConsoleWalkPreservesCombatAim(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/ware2.aas"); os.IsNotExist(err) {
		t.Skip("requires ware2 BSP")
	}
	g, err := quake.LoadMap(root, "ware2")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "ware2", Self: quake.Vec3{951.5, 565.625, -487.875},
		SelfVelocity: quake.Vec3{160.5, -171.25, 0}, OnGround: true, Health: 63}
	p := Planner{campaignDestination: "jail1", goalPoint: quake.Vec3{972, 568, -487.875},
		World: World{Geometry: &g, Goal: "reach_level_exit", Navigation: "ready", Snapshot: s,
			Campaign: &CampaignDecision{State: "unlock_ware2_cargo_doors"}}}
	cmd := quake.UserCmd{Pitch: 1000, Yaw: 5000, Buttons: 1, Msec: 50}
	move, ok := p.ware2ConsoleCombatMove(s, cmd)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] <= 0 || p.World.Command.MoveSource != "ware2_cargo_console" ||
		move.Pitch != cmd.Pitch || move.Yaw != cmd.Yaw || move.Buttons != cmd.Buttons || move.Up != 0 {
		t.Fatalf("expected an eastward walk to the switch with aim and fire preserved, got %+v (%t)", move, ok)
	}
	p.goalPoint[2] += 128
	if _, ok := p.ware2ConsoleCombatMove(s, cmd); ok {
		t.Fatal("an elevated switch must keep its ordinary route")
	}
	p.goalPoint[2] = -487.875
	s.Self = quake.Vec3{623.875, 422.375, -471.875}
	s.SelfVelocity = quake.Vec3{}
	move, ok = p.ware2PowerConsoleMove(s, cmd)
	step = predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[1] <= 0 ||
		p.World.Command.MoveSource != "ware2_cargo_aisle_corner" || move.Buttons != cmd.Buttons {
		t.Fatalf("want to follow the wall north while keeping the shot, got %+v", move)
	}
	s.Self[1] = 485
	move, ok = p.ware2PowerConsoleMove(s, cmd)
	step = predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] <= 0 || p.World.Command.MoveSource != "ware2_cargo_aisle_corner" {
		t.Fatalf("want to turn east onto the lower aisle beyond the wall, got %+v", move)
	}
}

func TestWare2CargoStairsCancelJumpRunup(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "ware2")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{
		Map: "ware2", Health: 100, OnGround: true,
		Self: quake.Vec3{-381.5, 448.25, -39.875}, SelfVelocity: quake.Vec3{-88, -102.25, 0},
	}
	p := Planner{
		jump: &jumpFlight{phase: 0},
		World: World{Geometry: &g, Goal: "reach_level_exit",
			Campaign: &CampaignDecision{State: "unlock_ware2_cargo_doors"}},
	}
	for _, state := range []string{"unlock_ware2_cargo_doors", "open_ware2_detention_route"} {
		p.World.Campaign.State = state
		p.jump = &jumpFlight{phase: 0}
		move, ok := p.ware2CargoStairWalk(s, quake.UserCmd{Up: 200, Msec: 100})
		if !ok || move.Up != 0 || p.jump != nil || p.World.Command.MoveSource != "ware2_cargo_stair_walk" {
			t.Fatalf("%s: expected supported walk in place of jump preparation, got %+v, accepted=%v", state, move, ok)
		}
	}
	p.jump = &jumpFlight{phase: 2, airborne: true}
	if _, ok := p.ware2CargoStairWalk(s, quake.UserCmd{}); ok || p.jump == nil {
		t.Fatal("must preserve a jump already in flight")
	}
}

func TestWare2CargoLiftRejoinsFromBelowTheDock(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	g, err := quake.LoadMap(root, "ware2")
	if err != nil {
		t.Skipf("requires ware2 BSP: %v", err)
	}
	n, err := quake.LoadAAS(root + "/maps/ware2.aas")
	if err != nil {
		t.Skipf("requires ware2 AAS: %v", err)
	}
	s := quake.Snapshot{Map: "ware2", Health: 68, OnGround: true,
		Self:   quake.Vec3{528.125, 375.875, -487.875},
		Movers: []quake.Mover{{Model: 117, Solid: 31, SolidKnown: true, Origin: quake.Vec3{0, 0, -296}}}}
	p := Planner{Nav: n, campaignDestination: "jail1", World: World{Geometry: &g, Snapshot: s},
		elevator: &elevatorRide{model: 117, toArea: 1568, stage: "board"}}
	cmd := quake.UserCmd{Msec: 100}
	move := p.elevatorCommand(cmd, quake.Waypoint{Model: 117, ToArea: 1568, Rise: 296})
	step := predictCombatGroundStep(s, move)
	if step == nil || step.Displacement[0] <= 0 || p.World.Elevator != "cargo_lift_stair_rejoin" {
		t.Fatalf("want to move east around the wall below the lift, got %+v and %q", move, p.World.Elevator)
	}
}

func TestWare2NorthStairsKeepCombatAim(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "ware2")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{
		Map: "ware2", Health: 100, OnGround: true,
		Self: quake.Vec3{109.875, 257.75, 216.125}, SelfVelocity: quake.Vec3{-38.375, 92.25, 0},
	}
	p := Planner{
		campaignDestination: "jail1", ware2Power: ware2PowerProgress{powered: true},
		World: World{Geometry: &g, Goal: "reach_level_exit",
			Campaign: &CampaignDecision{State: "unlock_ware2_cargo_doors"}},
	}
	shot := quake.UserCmd{Pitch: 137, Yaw: 4915, Buttons: 1, Forward: 180, Msec: 100}
	move, ok := p.ware2NorthStairsMove(s, shot, true)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] >= 0 ||
		move.Pitch != shot.Pitch || move.Yaw != shot.Yaw || move.Buttons != shot.Buttons {
		t.Fatalf("want westward movement with original shot, got %+v, step %+v, accepted=%v", move, step, ok)
	}
	s.OnGround = false
	if _, ok := p.ware2NorthStairsMove(s, shot, true); ok {
		t.Fatal("must not override an airborne command")
	}
}

func TestWare2SouthRampKeepsCombatOnUpperRoute(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires ware2 BSP")
	}
	g, err := quake.LoadMap(root, "ware2")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{campaignDestination: "jail1", World: World{Geometry: &g, Goal: "reach_level_exit"}}
	s := quake.Snapshot{Map: "ware2", Health: 90, OnGround: true,
		Self: quake.Vec3{806, -771.25, 24.125}}
	fire := quake.UserCmd{Yaw: 12345, Pitch: 150, Buttons: 1, Msec: 100}
	p.ware2Power.conveyorReached = true
	s.Self = quake.Vec3{796.75, -690.75, 24.125}
	rejoin, active := p.ware2SouthRampMove(s, fire, true)
	rejoinStep := predictCombatGroundStep(s, rejoin)
	if !active || rejoinStep == nil || rejoinStep.Displacement[1] >= 0 ||
		p.World.Command.MoveSource != "ware2_conveyor_bank" || rejoin.Yaw != fire.Yaw || rejoin.Buttons != fire.Buttons {
		t.Fatalf("want to leave the landing edge while preserving aim and fire, got %+v and %t", rejoin, active)
	}
	s.Self = quake.Vec3{806, -771.25, 24.125}
	move, ok := p.ware2SouthRampMove(s, fire, true)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[1] >= 0 ||
		move.Yaw != fire.Yaw || move.Pitch != fire.Pitch || move.Buttons != fire.Buttons {
		t.Fatalf("want supported alignment with unchanged aim and attack, got %+v and %t", move, ok)
	}
	s.Self = quake.Vec3{852, -787, 24.125}
	move, ok = p.ware2SouthRampMove(s, fire, true)
	step = predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] <= 0 {
		t.Fatalf("want an eastward step onto the ramp, got %+v and %t", move, ok)
	}
	s.Self = quake.Vec3{1281.75, -567.5, 152.125}
	s.SelfVelocity = quake.Vec3{-41.25, 8.625, 0}
	move, ok = p.ware2SouthRampMove(s, fire, true)
	step = predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] <= 0 {
		t.Fatalf("want an eastward turn across the top platform, got %+v and %t", move, ok)
	}
}

func TestWare2UpperExitRoutesToWallConsole(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/ware2.aas"); os.IsNotExist(err) {
		t.Skip("requires ware2 BSP and AAS")
	}
	g, err := quake.LoadMap(root, "ware2")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(root + "/maps/ware2.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{
		Map: "ware2", Frame: 480, Health: 47, OnGround: true,
		Self:   quake.Vec3{1407.875, -523.875, 152.125},
		Movers: []quake.Mover{{Model: 60, Solid: 31, SolidKnown: true}},
	}
	p := Planner{Nav: nav, campaignDestination: "jail1", World: World{Geometry: &g}}
	d := p.ware2UpperExitDependency(s)
	if d == nil || d.DoorModel != 60 || d.Activation.Trigger.Model != 56 ||
		quake.Distance(d.Goal, quake.Vec3{1058, -224, 152.125}) > 20 {
		t.Fatalf("want route to the authored button, got %+v", d)
	}
	d.ButtonMoved, d.buttonMovedAt = true, 480
	s.Frame = 560
	if !ware2UpperExitBlastPending(s, d) {
		t.Fatal("bot can approach before the timed sequence finishes")
	}
	s.Frame = 575
	if ware2UpperExitCleared(s, d) {
		t.Fatal("a moved button does not clear a solid wall")
	}
	s.Movers = nil
	if !ware2UpperExitCleared(s, d) {
		t.Fatal("expected removal to be verified at the original wall probe")
	}
	s.Self = d.Goal
	if ware2UpperExitCleared(s, d) {
		t.Fatal("wall outside the console's view must not prove removal")
	}
	if ware2UpperExitBlastPending(s, d) {
		t.Fatal("wall verification was still blocked after the sequence")
	}
	p.campaignDependency = d
	s.Self = quake.Vec3{1064.625, -233.625, 152.125}
	s.Weapon = "Blaster"
	s.Movers = []quake.Mover{
		{ID: 60, Model: 60, Solid: 31, SolidKnown: true},
		{ID: 118, Model: 118, Solid: 31, SolidKnown: true},
	}
	cmd := quake.UserCmd{Forward: 180, Msec: 100}
	if shot, ok := p.ware2ShootExitCharge(s, cmd); !ok || shot.Buttons&1 == 0 || shot.Forward != 0 ||
		p.World.Command.AimSource != "ware2_exit_charge" {
		t.Fatalf("want to shoot the live charge without approaching it, got %+v and %t", shot, ok)
	}
	s.Movers = s.Movers[:1]
	if _, ok := p.ware2ShootExitCharge(s, cmd); ok {
		t.Fatal("the bot should wait until the charge is present")
	}
	p.World.Goal = "reach_level_exit"
	s.Self = quake.Vec3{1328.5, -505.5, 161.125}
	s.Movers = nil
	fire := quake.UserCmd{Msec: 100, Buttons: 1}
	move, ok := p.ware2VerifyWallApproach(s, fire)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] <= 0 ||
		p.World.Command.MoveSource != "ware2_wall_verify_approach" || move.Buttons != fire.Buttons {
		t.Fatalf("want to cross the supported side of the upper gallery while firing, got %+v and %t", move, ok)
	}
}

func TestWare2ExitStairsWaitForEveryTread(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "ware2")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(root + "/maps/ware2.aas")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{Nav: nav, campaignDestination: "jail1", World: World{Geometry: &g}}
	s := quake.Snapshot{Map: "ware2", Health: 76, Frame: 1000, OnGround: true,
		Self: quake.Vec3{1696, -185, 152.125}, Movers: []quake.Mover{{Model: 45, Solid: 31, SolidKnown: true}}}
	d := p.ware2ExitStairsDependency(s)
	if d == nil || d.Activation.Trigger.Model != 44 || d.Goal != (quake.Vec3{1778, -96, 152.125}) {
		t.Fatalf("want route to the stair button, got %+v", d)
	}
	d.ButtonMoved = true
	s.Movers[0].Origin[2] = -18
	if ware2ExitStairsReady(s, d) {
		t.Fatal("only the top tread has finished")
	}
	for model := 46; model <= 53; model++ {
		s.Movers = append(s.Movers, quake.Mover{Model: model, Solid: 31, SolidKnown: true,
			Origin: quake.Vec3{0, 0, float64(model-55)*16 - 2}})
	}
	if !ware2ExitStairsReady(s, d) {
		t.Fatal("all treads are in their final positions")
	}
	p.World.Goal = "reach_level_exit"
	s.Self = quake.Vec3{1691.625, -187.25, 152.125}
	shot := quake.UserCmd{Yaw: 8192, Buttons: 1, Msec: 100}
	move, ok := p.ware2ExitStairsMove(s, shot)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] >= 0 || move.Buttons != shot.Buttons || move.Yaw != shot.Yaw {
		t.Fatalf("want supported movement from the rim to the first tread, got %+v and %t", move, ok)
	}
}

func TestWare2LowerNorthDoorContinuesPastTheThreshold(t *testing.T) {
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "ware2")
	if err != nil {
		t.Skipf("requires ware2 BSP: %v", err)
	}
	visible := true
	s := quake.Snapshot{Map: "ware2", Health: 11, OnGround: true,
		Self:    quake.Vec3{2169.125, 234, -231.875},
		Movers:  []quake.Mover{{Model: 11, Solid: 31, SolidKnown: true, Origin: quake.Vec3{0, 0, 122}}},
		Enemies: []quake.Object{{Class: "monster_infantry", Origin: quake.Vec3{2240, 790, -231.875}, ClearShot: &visible}}}
	p := Planner{campaignDestination: "jail1", World: World{Geometry: &g, Goal: "reach_level_exit",
		Campaign: &CampaignDecision{State: "approach_exit"},
		Route: []quake.Waypoint{{Kind: 2, Position: quake.Vec3{2176, 252, -231.875}},
			{Kind: 2, Position: quake.Vec3{2176, 276, -231.875}}}}}
	cmd := quake.UserCmd{Msec: 100, Yaw: 1000, Buttons: 1}
	move, ok := p.ware2LowerWestCombatMove(s, cmd)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[1] <= 0 || move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw ||
		p.World.Command.MoveSource != "ware2_lower_north_corridor" {
		t.Fatalf("want to finish crossing while firing, got %+v and %q", move, p.World.Command.MoveSource)
	}
	s.Enemies[0].Origin = quake.Vec3{2180, 320, -231.875}
	if _, ok := p.ware2LowerWestCombatMove(s, cmd); ok {
		t.Fatal("nearby threats should retain combat movement")
	}
}

func TestWare2ClosedLowerDoorUsesManualButton(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/ware2.aas"); os.IsNotExist(err) {
		t.Skip("requires ware2 BSP and AAS")
	}
	g, err := quake.LoadMap(root, "ware2")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(root + "/maps/ware2.aas")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{Campaign: true, Nav: nav, campaignDestination: "jail1",
		World: World{Geometry: &g, Goal: "reach_level_exit"}}
	east := quake.Snapshot{Map: "ware2", Health: 28, Frame: 7810, OnGround: true,
		Self: quake.Vec3{2443.75, 8.625, -231.875},
		Movers: []quake.Mover{
			{Model: 9, Solid: 31, SolidKnown: true},
			{Model: 11, Solid: 31, SolidKnown: true},
		}}
	p.campaignDependency = p.ware2LowerExitButtonDependency(east)
	if d := p.campaignDependency; d == nil || d.DoorModel != 11 || d.Activation.Trigger.Model != 10 ||
		!p.ware2LowerExitButtonBeforePickups(east) {
		t.Fatalf("want to open the north door before a pickup detour, got %+v", d)
	}
	p.campaignDependency.ButtonMoved = true
	if p.ware2LowerExitButtonBeforePickups(east) {
		t.Fatal("the pressed button should release the pickup priority")
	}
	west := east
	west.Self = quake.Vec3{2232.25, -13.375, -231.875}
	if d := p.ware2LowerExitButtonDependency(west); d != nil {
		t.Fatalf("do not schedule the east-room button from behind the closed west door: %+v", d)
	}
	s := quake.Snapshot{Map: "ware2", Health: 48, Frame: 1200, OnGround: true,
		Self:   quake.Vec3{2305.125, 35.75, -231.875},
		Movers: []quake.Mover{{Model: 9, Solid: 31, SolidKnown: true, Origin: quake.Vec3{0, 0, 2}}}}
	parent := &CampaignDependency{DoorModel: 11, State: "approach_activation"}
	p.campaignDependency = parent
	p.discoverCampaignDependency(s, -40, 0)
	d := p.campaignDependency
	if d == nil || d.Parent != parent || d.DoorModel != 9 || d.Activation.Trigger.Model != 7 ||
		d.Goal != (quake.Vec3{2462, 304, -231.875}) {
		t.Fatalf("want manual button for an observed closed lower door, got %+v", d)
	}
	approach := s
	approach.Self = quake.Vec3{2606.875, 278.875, -231.875}
	p.World.Navigation = "ready"
	shot := quake.UserCmd{Yaw: 8192, Buttons: 1, Msec: 100}
	move, ok := p.ware2ConsoleCombatMove(approach, shot)
	step := predictCombatGroundStep(approach, move)
	if !ok || step == nil || step.Displacement[0] >= 0 || move.Buttons != shot.Buttons || move.Yaw != shot.Yaw {
		t.Fatalf("want westward final leg with no AAS waypoints, got %+v and %t", move, ok)
	}
	p.World.Campaign = &CampaignDecision{}
	expired := s
	expired.Frame += 301
	p.campaignDependencyGoal(expired)
	if p.campaignDependency != nil {
		t.Fatal("bot remained stuck on the expired lower door objective")
	}
	s.Self = quake.Vec3{2173, 190.75, -231.875}
	s.Frame = p.campaignDependencyRetry
	s.Movers[0].Model = 11
	s.Movers[0].Origin = quake.Vec3{}
	p.discoverCampaignDependency(s, 3, 32)
	d = p.campaignDependency
	if d == nil || d.DoorModel != 11 || d.Activation.Trigger.Model != 10 || d.Goal != (quake.Vec3{2368, 158, -231.875}) {
		t.Fatalf("want button for the next lower door, got %+v", d)
	}
	p.campaignDependency = nil
	s.Self = quake.Vec3{2125, 1464.375, -231.875}
	s.Movers[0].Model = 101
	p.discoverCampaignDependency(s, -13, 31)
	d = p.campaignDependency
	if d == nil || d.DoorModel != 101 || d.Activation.Trigger.Model != 102 ||
		d.Goal != (quake.Vec3{1888, 1438, -231.875}) {
		t.Fatalf("want the native approach door release, got %+v", d)
	}
	p.campaignDependency = nil
	s.Self = quake.Vec3{2278.5, 1819.125, -231.875}
	s.Movers[0].Model = 113
	p.discoverCampaignDependency(s, -6.5, 20)
	d = p.campaignDependency
	if d == nil || d.DoorModel != 113 || d.Activation.Trigger.Model != 103 ||
		d.Goal != (quake.Vec3{2336, 1786, -231.875}) {
		t.Fatalf("want the switch controlling the two exit doors, got %+v", d)
	}
}
