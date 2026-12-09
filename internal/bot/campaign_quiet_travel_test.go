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

func TestBase3BlueKeyTravelResumesAfterOcclusion(t *testing.T) {
	var gate campaignQuietTravel
	clear := true
	w := World{
		Campaign: &CampaignDecision{State: "collect_base3_blue_key"}, Goal: "reach_level_exit", Navigation: "ready",
		Snapshot: quake.Snapshot{
			Map: "base3", Frame: 100, Health: 100,
			Enemies: []quake.Object{{Origin: quake.Vec3{240, 0, 0}, ClearShot: &clear}},
		},
	}
	if !campaignOcclusionTravel(w) || campaignTargetsOccluded(w.Snapshot) || gate.ready(w, 1) {
		t.Fatal("visible target lost control of combat")
	}
	clear = false
	if !campaignTargetsOccluded(w.Snapshot) {
		t.Fatal("confirmed occlusion did not suppress blind fire")
	}
	for w.Snapshot.Frame = 101; w.Snapshot.Frame <= 108; w.Snapshot.Frame++ {
		if got := gate.ready(w, 1); got != (w.Snapshot.Frame == 108) {
			t.Fatalf("frame %d: quiet travel %t", w.Snapshot.Frame, got)
		}
	}
	w.Snapshot.Enemies[0].ClearShot = nil
	if campaignTargetsOccluded(w.Snapshot) {
		t.Fatal("missing sight data treated as confirmed occlusion")
	}
	w.Campaign.State = "activate_base3_key_gate"
	w.Snapshot.Enemies[0].ClearShot = &clear
	w.Snapshot.Frame++
	if !campaignOcclusionTravel(w) || !gate.ready(w, 1) {
		t.Fatal("expected to continue to the gate when the last enemy is behind a wall")
	}
	clear = true
	w.Snapshot.Frame++
	if gate.ready(w, 1) {
		t.Fatal("navigation kept control after a target reappeared on the way to the gate")
	}
	w.Campaign.State = "approach_exit"
	w.Campaign.Exit = &quake.MapExit{Model: 35, Destination: "base2$base3b"}
	if campaignOcclusionTravel(w) {
		t.Fatal("treated the return exit as open without observing the gate")
	}
	w.Campaign.RememberedOpenDoors = map[int]quake.Mover{43: {Model: 43, Origin: quake.Vec3{0, 0, 122}}}
	if !campaignOcclusionTravel(w) || gate.ready(w, 1) {
		t.Fatal("opened gate did not preserve combat priority during visible contact")
	}
	clear = false
	for elapsed := 1; elapsed <= 8; elapsed++ {
		w.Snapshot.Frame++
		if got := gate.ready(w, 1); got != (elapsed == 8) {
			t.Fatalf("frame %d after the last visible threat: quiet travel %t", w.Snapshot.Frame, got)
		}
	}
}

func TestBase2QuietTravelAppliesOnTheWayToBase3AndToTheShuttle(t *testing.T) {
	w := World{
		Campaign: &CampaignDecision{State: "approach_exit", Exit: &quake.MapExit{Destination: "base3$base2b"}},
		Snapshot: quake.Snapshot{Map: "base2", Health: 64},
	}
	if !campaignOcclusionTravel(w) {
		t.Fatal("expected escape from blind combat while heading to base3")
	}
	w.Campaign.Exit.Destination = "base3$base2a"
	if !campaignOcclusionTravel(w) {
		t.Fatal("expected the original base3 entrance to use the same travel policy")
	}
	w.Campaign.Exit.Destination = "bunk1"
	if campaignOcclusionTravel(w) {
		t.Fatal("enabled shuttle travel without a shuttle objective")
	}
	w.Campaign.Exit.Model = 54
	w.Campaign.State = "release_base2_shuttle_doors"
	w.Goal, w.Navigation = "reach_level_exit", "ready"
	w.Snapshot.Frame = 100
	clear := true
	w.Snapshot.Enemies = []quake.Object{{ID: 217, Origin: quake.Vec3{100, 0, 0}, ClearShot: &clear}}
	var gate campaignQuietTravel
	if !campaignOcclusionTravel(w) || gate.ready(w, 1) {
		t.Fatal("a visible enemy should interrupt travel to the shuttle")
	}
	clear = false
	for w.Snapshot.Frame = 101; w.Snapshot.Frame <= 108; w.Snapshot.Frame++ {
		if got := gate.ready(w, 1); got != (w.Snapshot.Frame == 108) {
			t.Fatalf("frame %d: quiet shuttle travel %t", w.Snapshot.Frame, got)
		}
	}
	w.Campaign.State = "approach_base2_shuttle"
	if !campaignOcclusionTravel(w) {
		t.Fatal("the opened shuttle should keep the same travel policy")
	}
}

func TestJail3KeyTravelResumesAfterOcclusion(t *testing.T) {
	visible := true
	w := World{Campaign: &CampaignDecision{State: "collect_jail3_red_key"}, Goal: "reach_level_exit", Navigation: "ready",
		Snapshot: quake.Snapshot{Map: "jail3", Frame: 100, Health: 91,
			Enemies: []quake.Object{{Origin: quake.Vec3{240, 0, 0}, ClearShot: &visible}}}}
	var gate campaignQuietTravel
	if !campaignOcclusionTravel(w) || gate.ready(w, 1) {
		t.Fatal("keep fighting while the gunner is visible")
	}
	visible = false
	for w.Snapshot.Frame = 101; w.Snapshot.Frame <= 108; w.Snapshot.Frame++ {
		if got := gate.ready(w, 1); got != (w.Snapshot.Frame == 108) {
			t.Fatalf("frame %d: quiet key travel %t", w.Snapshot.Frame, got)
		}
	}
	visible = true
	w.Snapshot.Frame++
	if gate.ready(w, 1) {
		t.Fatal("resume fighting when the gunner reappears")
	}
}

func TestJail1ExitTravelWhenEnemiesAreBehindWalls(t *testing.T) {
	clear := false
	w := World{
		Campaign: &CampaignDecision{State: "approach_exit"}, Goal: "reach_level_exit", Navigation: "ready",
		Snapshot: quake.Snapshot{Map: "jail1", Frame: 100, Health: 64,
			Self:    quake.Vec3{-324.625, -3171.125, 88.125},
			Enemies: []quake.Object{{Origin: quake.Vec3{63.875, -3063.25, 88}, ClearShot: &clear}}},
	}
	var gate campaignQuietTravel
	for frame := 100; frame <= 108; frame++ {
		w.Snapshot.Frame = frame
		if got := gate.ready(w, 1); got != (frame == 108) {
			t.Fatalf("frame %d: quiet travel %t", frame, got)
		}
	}
	clear = true
	w.Snapshot.Frame++
	if gate.ready(w, 1) {
		t.Fatal("navigation kept control after the enemy became visible")
	}
}

func TestMineObjectivesResumeWhenTheEnemyIsOccluded(t *testing.T) {
	for _, stage := range []struct{ level, state string }{
		{"mine1", "approach_exit"},
		{"mine2", "activate_mine2_machinery"},
		{"mine2", "return_mine2_lift"},
		{"mine3", "lower_mine3_access_bridge"},
	} {
		t.Run(stage.state, func(t *testing.T) {
			clear := true
			w := World{
				Campaign: &CampaignDecision{State: stage.state}, Navigation: "ready", Goal: "reach_level_exit",
				Snapshot: quake.Snapshot{Map: stage.level, Frame: 100, Health: 80,
					Enemies: []quake.Object{{Origin: quake.Vec3{200, 0, 0}, ClearShot: &clear}}},
			}
			var gate campaignQuietTravel
			if !campaignOcclusionTravel(w) || gate.ready(w, 1) {
				t.Fatal("a clear shot should keep combat active")
			}
			clear = false
			for w.Snapshot.Frame = 101; w.Snapshot.Frame <= 108; w.Snapshot.Frame++ {
				if got := gate.ready(w, 1); got != (w.Snapshot.Frame == 108) {
					t.Fatalf("frame %d: unexpected quiet travel %t", w.Snapshot.Frame, got)
				}
			}
			clear = true
			w.Snapshot.Frame++
			if gate.ready(w, 1) {
				t.Fatal("a reappearing enemy should interrupt travel")
			}
		})
	}
}

func TestJail2KeyNavigationResumesWhenTankIsOccluded(t *testing.T) {
	clear := true
	w := World{
		Campaign: &CampaignDecision{State: "collect_jail2_blue_key"}, Goal: "reach_level_exit", Navigation: "ready",
		Snapshot: quake.Snapshot{Map: "jail2", Frame: 100, Health: 76,
			Enemies: []quake.Object{{Class: "monster_tank", Origin: quake.Vec3{240, 0, 0}, ClearShot: &clear}}},
	}
	var gate campaignQuietTravel
	if gate.ready(w, 1) {
		t.Fatal("an exposed tank should keep combat in control")
	}
	clear = false
	for frame := 101; frame <= 108; frame++ {
		w.Snapshot.Frame = frame
		if got := gate.ready(w, 1); got != (frame == 108) {
			t.Fatalf("frame %d: quiet travel %t", frame, got)
		}
	}
	w.Campaign.State = "unlock_jail2_blue_doors"
	w.Snapshot.Frame++
	if !gate.ready(w, 1) {
		t.Fatal("want to approach the key trigger while the tank is occluded")
	}
	w.Campaign.State = "approach_exit"
	w.Campaign.RememberedOpenDoors = map[int]quake.Mover{49: {Model: 49}, 50: {Model: 50}}
	w.Snapshot.Frame++
	if !gate.ready(w, 1) {
		t.Fatal("want to continue through the prison after the blue doors open")
	}
	clear = true
	w.Snapshot.Frame++
	if gate.ready(w, 1) {
		t.Fatal("a visible tank must interrupt the exit route")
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
