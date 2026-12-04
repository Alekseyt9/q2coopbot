package bot

import (
	"os"
	"testing"

	"q2coopbot/internal/quake"
)

func TestBase2ReturnLiftBrakePreservesAttack(t *testing.T) {
	root := "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/base2.aas"); err != nil {
		t.Skip("requires base2 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "base2")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(root + "/maps/base2.aas")
	if err != nil {
		t.Fatal(err)
	}
	p := &Planner{Nav: nav, campaignDestination: "base3", World: World{
		Geometry: &g, Command: CommandDecision{MoveSource: "policy"},
	}}
	s := quake.Snapshot{
		Map: "base2", Self: quake.Vec3{754.25, 2335.75, -231.875},
		SelfVelocity: quake.Vec3{137.5, -89.375, 0}, DeltaAngles: [3]int16{0, 30020, 0},
		Health: 57, OnGround: true,
	}
	cmd := quake.UserCmd{Pitch: -5522, Yaw: -1769, Forward: -297, Side: 85, Buttons: 1, Msec: 100}
	got := p.avoidBase2ReturnLift(s, cmd)
	step := predictCombatGroundStep(s, got)
	if p.World.Command.MoveLimitReason != "base2_return_lift" || step == nil || step.Displacement[0] >= 0 {
		t.Fatalf("expected braking away from base1 lift, got %+v, step %+v", got, step)
	}
	if got.Buttons != cmd.Buttons || got.Yaw != cmd.Yaw || got.Pitch != cmd.Pitch {
		t.Fatalf("lift brake changed attack or aim: %+v", got)
	}
	p.campaignDestination = "base1"
	if got := p.avoidBase2ReturnLift(s, cmd); got != cmd {
		t.Fatalf("guard affected an intentional return to base1: %+v", got)
	}
}

func TestBase2LiftCompletesOnIntermediateLanding(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/base2.aas"); err != nil {
		t.Skip("requires base2 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "base2")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(root + "/maps/base2.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base2", Self: quake.Vec3{39, 1407.875, 24.125}, Health: 5, OnGround: true,
		Movers: []quake.Mover{{Model: 50, Solid: 31, SolidKnown: true, Origin: quake.Vec3{0, 0, -190}}}}
	board := quake.Waypoint{ElevatorPhase: "board", Model: 50, ToArea: 785}
	p := &Planner{Nav: n, campaignDestination: "base3", goalPoint: quake.Vec3{-884, 96, -407.875},
		elevator: &elevatorRide{model: 50, toArea: 785, stage: "landing_unconfirmed"},
		route:    []quake.Waypoint{board, {ElevatorPhase: "exit", Model: 50}}, World: World{Geometry: &g, Snapshot: s}}
	p.elevatorCommand(quake.UserCmd{Msec: 100}, board)
	if p.elevator != nil || p.World.Elevator != "completed" || len(p.World.Route) == 0 || p.World.Route[0].Model == 50 {
		t.Fatalf("expected the onward route from fixed ground, elevator=%+v route=%v", p.elevator, p.World.Route)
	}
}

func TestBase2LiftRimRecoveryPreservesAttack(t *testing.T) {
	root := "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/base2.aas"); os.IsNotExist(err) {
		t.Skip("requires base2 BSP/AAS")
	}
	geometry, err := quake.LoadMap(root, "base2")
	if err != nil {
		t.Fatal(err)
	}
	p := &Planner{campaignDestination: "base3", World: World{Geometry: &geometry}}
	s := quake.Snapshot{
		Map: "base2", Self: quake.Vec3{42.5, 1440.625, 24.125}, Health: 95, OnGround: true,
		SelfVelocity: quake.Vec3{-234.125, 94.375, 0}, DeltaAngles: [3]int16{0, -32768, 0},
		Movers: []quake.Mover{{Model: 50, Origin: quake.Vec3{0, 0, -190}}},
	}
	cmd := quake.UserCmd{Pitch: -975, Yaw: -18406, Forward: -154, Side: -129, Buttons: 1, Msec: 100}
	got, ok := p.clearBase2LiftRim(s, cmd)
	step := predictCombatGroundStep(s, got)
	if !ok || step == nil || step.Displacement[0] <= 0 {
		t.Fatalf("expected movement away from the lowered lift, got %+v, step %+v", got, step)
	}
	if got.Buttons != cmd.Buttons || got.Yaw != cmd.Yaw || got.Pitch != cmd.Pitch {
		t.Fatalf("rim recovery changed attack or aim: %+v", got)
	}
	s.Self = quake.Vec3{36.75, 1408, 24.125}
	s.SelfVelocity, s.DeltaAngles = quake.Vec3{-228, 0, 0}, [3]int16{0, -4964, 0}
	p.elevator, p.routeKnown = &elevatorRide{model: 50, stage: "board"}, true
	p.World.Route = []quake.Waypoint{{Model: 50, ElevatorPhase: "board"}}
	cmd = quake.UserCmd{Yaw: -27804, Forward: 180, Buttons: 1, Msec: 100}
	_, ok = p.clearBase2LiftRim(s, cmd)
	if !ok || p.routeKnown || p.elevator != nil {
		t.Fatal("a stale boarding reach survived the arrival on the east landing")
	}
}
