package bot

import (
	"testing"

	"q2coopbot/internal/quake"
)

func TestCampaignQuietTravelYieldsToThreatAndDamage(t *testing.T) {
	var gate campaignQuietTravel
	w := World{
		Campaign: &CampaignDecision{}, Goal: "reach_level_exit", Navigation: "ready",
		Snapshot: quake.Snapshot{Map: "base1", Health: 100},
	}
	for w.Snapshot.Frame = 100; w.Snapshot.Frame <= 108; w.Snapshot.Frame++ {
		if got := gate.ready(w, 1); got != (w.Snapshot.Frame == 108) {
			t.Fatalf("frame %d: quiet travel %t", w.Snapshot.Frame, got)
		}
	}
	visible := false
	w.Snapshot.Enemies = []quake.Object{{Origin: quake.Vec3{100, 0, 0}, ClearShot: &visible}}
	if !gate.ready(w, 1) {
		t.Fatal("an occluded enemy stopped quiet travel")
	}
	w.Snapshot.Frame++
	visible = true
	if gate.ready(w, 1) {
		t.Fatal("navigation took over near a visible enemy")
	}
	w.Snapshot.Enemies = nil
	for w.Snapshot.Frame = 111; w.Snapshot.Frame <= 118; w.Snapshot.Frame++ {
		if got := gate.ready(w, 1); got != (w.Snapshot.Frame == 118) {
			t.Fatalf("frame %d after contact: quiet travel %t", w.Snapshot.Frame, got)
		}
	}
	w.Snapshot.Health--
	if gate.ready(w, 1) {
		t.Fatal("navigation took over immediately after damage")
	}
}

func TestBunk1CombatFirstWaitsForClearShotsToEnd(t *testing.T) {
	t.Setenv("Q2_BUNK1_COMBAT_FIRST", "1")
	var gate campaignQuietTravel
	clear := true
	w := World{
		Campaign: &CampaignDecision{}, Goal: "reach_level_exit", Navigation: "ready",
		Snapshot: quake.Snapshot{
			Map: "bunk1", Frame: 100, Health: 100, Weapon: "Blaster",
			Enemies: []quake.Object{{Origin: quake.Vec3{240, 0, 0}, ClearShot: &clear}},
		},
	}
	if !bunk1CombatFirstFighting(w.Snapshot) || gate.ready(w, 1) {
		t.Fatal("a clear shot should keep combat in control")
	}
	clear = false
	for w.Snapshot.Frame = 101; w.Snapshot.Frame <= 108; w.Snapshot.Frame++ {
		if got := gate.ready(w, 1); got != (w.Snapshot.Frame == 108) {
			t.Fatalf("frame %d after occlusion: quiet travel %t", w.Snapshot.Frame, got)
		}
	}
	t.Setenv("Q2_BUNK1_COMBAT_FIRST", "0")
	if bunk1CombatFirstFighting(w.Snapshot) || gate.ready(w, 1) {
		t.Fatal("bunk1 should keep its usual arbitration when the trial is disabled")
	}
}

func TestBunk1CombatPressureFallsBackOnlyAfterSustainedLoss(t *testing.T) {
	t.Setenv("Q2_BUNK1_COMBAT_FIRST", "1")
	t.Setenv("Q2_BUNK1_COMBAT_ADAPTIVE", "1")
	var pressure campaignCombatPressure
	s := quake.Snapshot{Map: "bunk1", Frame: 100, Health: 100}
	if pressure.fallBack(s, 1, true) {
		t.Fatal("a new encounter should start in combat")
	}
	s.Health = 82
	for s.Frame = 101; s.Frame <= 110; s.Frame++ {
		if pressure.fallBack(s, 1, true) {
			t.Fatal("the minimum observation window has not elapsed")
		}
	}
	if pressure.fallBack(s, 1, false) {
		t.Fatal("a quiet frame uses ordinary navigation")
	}
	s.Frame++
	if !pressure.fallBack(s, 1, true) {
		t.Fatal("sustained health loss should permit safe movement")
	}
	s.Frame += 9
	if pressure.fallBack(s, 1, true) {
		t.Fatal("a new encounter must not inherit the previous health loss")
	}
}
