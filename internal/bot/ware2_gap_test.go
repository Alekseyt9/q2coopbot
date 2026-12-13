package bot

import (
	"os"
	"testing"

	"q2coopbot/internal/quake"
)

func TestWare2GapUsesTheSupportedEasternLedges(t *testing.T) {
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
	s := quake.Snapshot{Map: "ware2", Health: 90, Frame: 100, OnGround: true,
		Self: ware2GapRunup, Gravity: 800}
	p := Planner{Nav: nav, campaignDestination: "jail1", goalPoint: quake.Vec3{2700, 1888, -239.875},
		World: World{Geometry: &g, Goal: "reach_level_exit", Snapshot: s}}
	fire := quake.UserCmd{Yaw: 8192, Buttons: 1, Msec: 100}
	move, ok := p.ware2GapMove(s, fire)
	if !ok || p.jump == nil || p.jump.landing != ware2GapLanding || move.Up != 0 ||
		move.Buttons != fire.Buttons || move.Yaw != fire.Yaw {
		t.Fatalf("want aligned run-up while firing, got %+v and flight %+v", move, p.jump)
	}
	p.jump = nil
	s.Self = quake.Vec3{1736.625, 540.75, -223.875}
	p.World.Snapshot = s
	move, ok = p.ware2GapMove(s, fire)
	if !ok || p.jump == nil || p.jump.landing != ware2GapBank || move.Up <= 0 ||
		move.Buttons != fire.Buttons || move.Yaw != fire.Yaw {
		t.Fatalf("want short hop onto the run-up bank while firing, got %+v and flight %+v", move, p.jump)
	}
	p.jump = nil
	s.Self = quake.Vec3{1763.5, 766.5, -231.875}
	p.World.Snapshot = s
	move, ok = p.ware2GapMove(s, fire)
	if !ok || p.World.Command.MoveSource != "ware2_gap_egress" || move.Side <= 0 ||
		move.Up != 0 || move.Buttons != fire.Buttons || move.Yaw != fire.Yaw {
		t.Fatalf("want supported eastward egress while firing, got %+v", move)
	}
	s.Self[2] = -359.875
	p.World.Snapshot = s
	if _, ok := p.ware2GapMove(s, fire); ok {
		t.Fatal("egress must not take over lower-floor movement")
	}
}

func TestWare2StepToBankMustPrecedeAASJump(t *testing.T) {
	g, n := loadMatrixLevel(t, "ware2")
	s := quake.Snapshot{Map: "ware2", Self: quake.Vec3{1653.875, 549.875, -223.875}, SelfVelocity: quake.Vec3{70.375, 21.125, 0}, Health: 42, Frame: 24086, OnGround: true, Gravity: 800}
	p := Planner{Nav: n, Campaign: true, campaignDestination: "jail1", goalPoint: quake.Vec3{2700, 1888, -239.875}, World: World{Geometry: g, Goal: "reach_level_exit", Snapshot: s, Route: []quake.Waypoint{{Position: quake.Vec3{1743, 553, -224}, Kind: 5, Jump: true, ToArea: 279}}}}
	cmd := quake.UserCmd{Msec: 100, Up: 200, Forward: 400, Yaw: -14124, Buttons: 1}
	got, ok := p.ware2GapMove(s, cmd)
	step := predictCombatGroundStep(s, got)
	if !ok || step == nil || step.Displacement[0] <= 0 || step.Displacement[1] > 2 || got.Up != 0 || got.Buttons != cmd.Buttons || got.Yaw != cmd.Yaw || p.jump != nil {
		t.Fatal("failed to approach bank on foot", got)
	}
	s.Movers = []quake.Mover{{Model: 23, SolidKnown: true, Solid: 31}}
	if _, ok := p.ware2GapMove(s, cmd); ok {
		t.Fatal("ignored obstruction")
	}
}
