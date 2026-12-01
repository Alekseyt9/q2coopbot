package bot

import (
	"testing"

	"q2coopbot/internal/quake"
)

func TestBunk1DelayedBarrelShotAtCriticalHealth(t *testing.T) {
	t.Setenv("Q2_BUNK1_BARREL_LATENCY_GUARD", "1")
	p := &Planner{}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{120.5, -961, -103.875},
		SelfVelocity: quake.Vec3{17.125, 299.5, 0}, Weapon: "Blaster", Health: 14,
		DeltaAngles: [3]int16{0, -32768, 0},
		Barrels:     []quake.Object{{ID: 480, Origin: quake.Vec3{416, -992, -127.875}}}}
	// Command frame 243 has the direction of server shot 38.
	cmd := quake.UserCmd{Pitch: 7, Yaw: 20584, Forward: 233, Side: -325, Buttons: 1, Msec: 100, Light: 24}
	if got := p.guardBarrelShot(s, cmd); got != cmd {
		t.Fatal("snapshot-only barrel check should miss the delayed trajectory in this fixture")
	}
	want := cmd
	want.Buttons &^= 1
	if got := p.guardBunk1DelayedBarrelShot(s, cmd); got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	away := cmd
	away.Yaw = 0
	if got := p.guardBunk1DelayedBarrelShot(s, away); got != away {
		t.Fatal("blocked a shot facing away from the barrel")
	}
	s.SelfVelocity = quake.Vec3{}
	if got := p.guardBunk1DelayedBarrelShot(s, cmd); got != cmd {
		t.Fatal("blocked stationary shot with no launch displacement")
	}
}
