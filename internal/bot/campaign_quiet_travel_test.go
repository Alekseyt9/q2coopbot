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
