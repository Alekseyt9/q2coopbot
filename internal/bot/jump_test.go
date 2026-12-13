package bot

import (
	"testing"
	"time"

	"q2coopbot/internal/quake"
)

func TestPoolJumpKeepsSmallStepsUntilDescent(t *testing.T) {
	p := Planner{jump: &jumpFlight{frame: 8, from: bunk1PoolJumpStart, landing: bunk1PoolJumpLanding,
		phase: 2, airborne: true, preciseTakeoff: true, motionMsec: 10, steerVelocity: true, speed: 320}}
	p.World.Snapshot = quake.Snapshot{Map: "bunk1", Health: 100, Self: quake.Vec3{-1128.875, 1433, 130.25}}
	for _, frame := range []int{44, 60, 78} {
		p.World.Snapshot.Frame = frame
		move, active := p.jumpCommand(quake.UserCmd{Msec: 100})
		if !active || p.jump == nil || move.Msec != 10 || p.World.Command.LimitReason != "jump_flight" {
			t.Fatalf("aborted during short-step flight at %d", frame)
		}
	}
	p.World.Snapshot.Frame = 110
	p.jumpCommand(quake.UserCmd{})
	if p.jump != nil || p.World.Command.LimitReason != "jump_aborted" {
		t.Fatal("flight lost its upper bound")
	}
}

func TestCopyRouteMovementKeepsAimAndPreciseJumpStep(t *testing.T) {
	s := quake.Snapshot{DeltaAngles: [3]int16{1200, -2300, 0}}
	// The jump moves along world X while the combat controller aims along Y.
	route := quake.UserCmd{Pitch: -1200, Yaw: 2300, Forward: 240, Up: 200, Msec: 25}
	aim := quake.UserCmd{Pitch: 4250, Yaw: 16384 + 2300, Buttons: 1, Msec: 100}
	got := copyRouteMovement(aim, route, s)
	if got.Forward != 0 || got.Side != 240 || got.Up != 200 || got.Msec != 25 ||
		got.Pitch != aim.Pitch || got.Yaw != aim.Yaw || got.Buttons != aim.Buttons {
		t.Fatalf("jump arbitration changed movement or aim: %+v", got)
	}
}

func TestBunk1CombatLandingRefreshesDependencyOncePerDeck(t *testing.T) {
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	t.Setenv("Q2_BUNK1_FORCEFIELD_JUMP", "1")
	dependency := &CampaignDependency{DoorModel: 93, started: 100}
	p := &Planner{campaignDestination: "ware1", campaignDependency: dependency,
		World: World{Geometry: &quake.MapInfo{}}}
	for _, step := range []struct{ frame, stage, want int }{{380, 1, 380}, {400, 1, 380}, {440, 2, 440}} {
		p.World.Snapshot = quake.Snapshot{Map: "bunk1", Frame: step.frame, Health: 100, OnGround: true}
		p.jump = &jumpFlight{frame: step.frame - 1, phase: 2, airborne: true, forcefieldStage: step.stage}
		var active bool
		if step.stage == 2 {
			_, active = p.jumpCommand(quake.UserCmd{})
		} else {
			_, active = p.bunk1ForcefieldGapCombatMove(p.World.Snapshot, quake.UserCmd{})
		}
		if !active || p.jump != nil || dependency.started != step.want {
			t.Fatalf("stage %d: dependency started at %d, want %d", step.stage, dependency.started, step.want)
		}
	}
}

func TestGapJumpKeepsControlWithoutAirborneRoute(t *testing.T) {
	p := &Planner{jump: &jumpFlight{from: quake.Vec3{}, landing: quake.Vec3{120, 0, 0}, frame: 40, speed: 200, phase: 2}, World: World{Map: "test", Updated: time.Now(), GeometryStatus: "ready", Navigation: "unreachable", Snapshot: quake.Snapshot{Frame: 41, Self: quake.Vec3{20, 0, 24}, Health: 100}}}
	cmd := p.commandAt(quake.UserCmd{}, p.World.Updated)
	if cmd.Forward == 0 || cmd.Up != 0 || p.World.Command.LimitReason != "jump_flight" {
		t.Fatalf("lost airborne movement: %+v %+v", cmd, p.World.Command)
	}
	p.World.Snapshot = quake.Snapshot{Frame: 47, Self: quake.Vec3{120, 0, 0}, Health: 100, OnGround: true}
	cmd = p.commandAt(quake.UserCmd{}, p.World.Updated)
	if p.jump != nil || cmd.Up != 0 || p.World.Command.LimitReason != "jump_landed" {
		t.Fatalf("landing not completed: %+v", p.World.Command)
	}
}

func TestGapJumpAbortsOnDeathTimeoutAndTeleport(t *testing.T) {
	for _, s := range []quake.Snapshot{{Frame: 42, Health: 0}, {Frame: 80, Health: 100}, {Frame: 42, Health: 100, Self: quake.Vec3{500, 0, 0}}} {
		p := &Planner{jump: &jumpFlight{frame: 40}, World: World{Snapshot: s}}
		cmd, active := p.jumpCommand(quake.UserCmd{})
		if !active || p.jump != nil || cmd.Forward != 0 || cmd.Up != 0 {
			t.Fatalf("unsafe continuation: %+v", s)
		}
	}
}

func TestGapJumpRunupPrecedesTakeoff(t *testing.T) {
	p := &Planner{jump: &jumpFlight{from: quake.Vec3{}, runup: quake.Vec3{-48, 0, 0}, landing: quake.Vec3{150, 0, 0}, frame: 40, speed: 280}, World: World{Snapshot: quake.Snapshot{Frame: 40, Health: 100, OnGround: true}}}
	cmd, _ := p.jumpCommand(quake.UserCmd{})
	if cmd.Up != 0 || p.World.Command.LimitReason != "jump_prepare" {
		t.Fatal("jumped without runup")
	}
	p.World.Snapshot.Self = quake.Vec3{-48, 0, 0}
	p.World.Snapshot.Frame++
	cmd, _ = p.jumpCommand(quake.UserCmd{})
	if cmd.Up != 0 || p.World.Command.LimitReason != "jump_runup" {
		t.Fatal("runup phase missing")
	}
	p.World.Snapshot.Self = quake.Vec3{-8, 0, 0}
	p.World.Snapshot.Frame++
	cmd, _ = p.jumpCommand(quake.UserCmd{})
	if cmd.Up == 0 || p.World.Command.LimitReason != "jump_takeoff" {
		t.Fatal("takeoff missing")
	}
	p.World.Snapshot.Frame++
	p.World.Snapshot.OnGround = false
	cmd, _ = p.jumpCommand(quake.UserCmd{})
	if cmd.Up != 0 || cmd.Forward == 0 {
		t.Fatal("did not release jump and maintain flight")
	}
}

func TestGapJumpUnexpectedFallDuringRunupCancels(t *testing.T) {
	p := &Planner{jump: &jumpFlight{frame: 40}, World: World{Snapshot: quake.Snapshot{Frame: 41, Health: 100}}}
	cmd, _ := p.jumpCommand(quake.UserCmd{})
	if p.jump != nil || cmd.Up != 0 || p.World.Command.LimitReason != "runup_lost_ground" {
		t.Fatal("unexpected fall was treated as planned jump")
	}
}

func TestJumpBrakesLateralMomentumBeforeReplanning(t *testing.T) {
	p := &Planner{jump: &jumpFlight{from: quake.Vec3{}, frame: 40, phase: 3}, routeKnown: true, World: World{Snapshot: quake.Snapshot{Frame: 41, Health: 100, OnGround: true, SelfVelocity: quake.Vec3{250, 80, 0}}}}
	cmd, active := p.jumpCommand(quake.UserCmd{Forward: 400, Up: 200})
	if !active || p.jump == nil || cmd.Forward != 0 || cmd.Up != 0 || p.World.Command.LimitReason != "jump_braking" {
		t.Fatalf("braking must hold movement on the ground: %+v %+v", cmd, p.World.Command)
	}
	p.World.Snapshot.Frame++
	p.World.Snapshot.SelfVelocity = quake.Vec3{45, 20, 0}
	cmd, active = p.jumpCommand(quake.UserCmd{Forward: 400})
	if !active || p.jump != nil || cmd.Forward != 0 || p.World.Command.LimitReason != "jump_braked" || p.routeKnown {
		t.Fatalf("braking did not yield to a fresh route: %+v %+v", cmd, p.World.Command)
	}
}

func TestJumpTraceKeepsPlanOnLandingFrame(t *testing.T) {
	p := &Planner{jump: &jumpFlight{from: quake.Vec3{}, landing: quake.Vec3{100, 20, 16}, runup: quake.Vec3{-48, 0, 0}, speed: 180, phase: 2, airborne: true, frame: 40}, World: World{Snapshot: quake.Snapshot{Frame: 44, Health: 100, OnGround: true, Self: quake.Vec3{50, 60, 16}}}}
	_, active := p.jumpCommand(quake.UserCmd{})
	if !active || p.World.Command.LimitReason != "jump_missed" || p.jump != nil || p.World.Jump == nil || p.World.Jump.Landing != (quake.Vec3{100, 20, 16}) || p.World.Jump.Phase != 2 {
		t.Fatalf("lost planned landing on failure frame: %+v", p.World.Jump)
	}
	p.commandAt(quake.UserCmd{}, time.Now())
	if p.World.Jump != nil {
		t.Fatal("stale jump plan leaked into next frame")
	}
}
