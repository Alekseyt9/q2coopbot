package bot

import (
	"testing"

	"q2coopbot/internal/quake"
)

func TestBase2QuietBarrelPassRequiresFreshQuietInterval(t *testing.T) {
	var pass base2BarrelPass
	s := quake.Snapshot{Health: 67}
	for s.Frame = 1; s.Frame <= 10; s.Frame++ {
		if got := pass.observe(s, nil, nil); got != (s.Frame == 10) {
			t.Fatalf("frame %d: allowed %t", s.Frame, got)
		}
	}
	s.Projectiles = []quake.Object{{Class: "rocket"}}
	if pass.observe(s, nil, nil) {
		t.Fatal("allowed passage with a projectile in view")
	}
	s.Projectiles = nil
	for s.Frame = 12; s.Frame <= 21; s.Frame++ {
		if got := pass.observe(s, nil, nil); got != (s.Frame == 21) {
			t.Fatalf("frame %d after projectile: allowed %t", s.Frame, got)
		}
	}
	s.Health--
	if pass.observe(s, nil, nil) {
		t.Fatal("allowed passage immediately after taking damage")
	}
	s.Frame += 12
	if pass.observe(s, nil, nil) {
		t.Fatal("treated missing observations as quiet")
	}
}
