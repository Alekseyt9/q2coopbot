package bot

import (
	"os"
	"q2coopbot/internal/quake"
	"testing"
)

func TestGrenadeClearanceCurrentClasses(t *testing.T) {
	s := quake.Snapshot{Projectiles: []quake.Object{{Class: "grenade", Origin: quake.Vec3{30, 0, 0}}, {Class: "hand_grenade", Origin: quake.Vec3{50, 0, 0}}, {Class: "unknown", Origin: quake.Vec3{}}}}
	if grenadeClearance(s, quake.Vec3{}) != 30 {
		t.Fatal("unknown projectile changed grenade distance")
	}
	s.Projectiles = nil
	if grenadeClearance(s, quake.Vec3{}) < 160 {
		t.Fatal("missing grenade retained")
	}
}

func TestBase1GrenadeEvade(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("requires base1 BSP")
	}
	g, err := quake.LoadMap(root, "base1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Health: 100, OnGround: true, Self: quake.Vec3{32, -224, 24.125}, Projectiles: []quake.Object{{ID: 900, Class: "grenade", Origin: quake.Vec3{80, -224, 24}}}}
	p := &Planner{World: World{Geometry: &g, Snapshot: s, Command: CommandDecision{AimSource: "enemy"}}}
	input := quake.UserCmd{Buttons: 1, Yaw: 16384, Pitch: 512}
	cmd, ok := p.combatGrenadeEvade(input, nil, true)
	to := p.World.Command.MovePoint
	if !ok || to == nil || cmd.Buttons != input.Buttons || cmd.Yaw != input.Yaw || cmd.Pitch != input.Pitch ||
		cmd.Forward == 0 && cmd.Side == 0 || p.World.Command.MoveSource != "combat_grenade_evade" {
		t.Fatal("grenade escape absent or fire discarded", cmd, p.World.Command)
	}
	if grenadeClearance(s, *to) <= grenadeClearance(s, s.Self)+8 || !coverWalkClear(p.World, s.Self, *to) {
		t.Fatal("unsafe or ineffective edge", to)
	}
	for _, change := range []func(*quake.Snapshot){
		func(s *quake.Snapshot) { s.Health = 0 },
		func(s *quake.Snapshot) { s.OnGround = false },
		func(s *quake.Snapshot) { s.Projectiles = nil },
		func(s *quake.Snapshot) { s.Projectiles[0].Origin = quake.Vec3{1000, 1000, 24} },
		func(s *quake.Snapshot) { s.Teammate = &s.Self },
	} {
		copyS := s
		copyS.Projectiles = append([]quake.Object(nil), s.Projectiles...)
		change(&copyS)
		p.World.Snapshot = copyS
		if _, ok := p.combatGrenadeEvade(quake.UserCmd{}, nil, false); ok {
			t.Fatal("ineligible state evaded", copyS)
		}
	}
	p.World.Snapshot = s
	p.testSetupHold = true
	if _, ok := p.combatGrenadeEvade(quake.UserCmd{}, nil, false); ok {
		t.Fatal("fixture setup moved")
	}
}

func TestWare1GrenadeBrakePreservesFire(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	g, err := quake.LoadMap(root, "ware1")
	if os.IsNotExist(err) {
		t.Skip("requires ware1 BSP")
	}
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{
		Map: "ware1", Health: 14, OnGround: true,
		Self: quake.Vec3{-1190.875, 154.5, -103.875}, SelfVelocity: quake.Vec3{-78.625, 289.5, 0},
		DeltaAngles: [3]int16{0, 1861, 0},
		Projectiles: []quake.Object{
			{Class: "grenade", Origin: quake.Vec3{-1171.5, 255.125, -127.875}},
			{Class: "grenade", Origin: quake.Vec3{-1280.875, 288.75, -127.875}},
		},
	}
	p := &Planner{World: World{Geometry: &g, Snapshot: s}}
	cmd := quake.UserCmd{Pitch: -2891, Yaw: -27429, Forward: -362, Side: 18, Buttons: 1, Msec: 100}
	want := cmd
	want.Forward, want.Side = 0, 0
	if got := p.ware1GrenadeBrake(cmd); got != want || p.World.Command.MoveSource != "ware1_grenade_brake" {
		t.Fatalf("want to brake without changing aim or fire, got %+v", got)
	}
	cmd.Forward, cmd.Side = 362, -18
	if got := p.ware1GrenadeBrake(cmd); got != cmd {
		t.Fatalf("changed a command that moved away from the grenades: %+v", got)
	}
}
