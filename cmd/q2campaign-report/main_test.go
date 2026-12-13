package main

import (
	"fmt"
	"strings"
	"testing"

	"q2coopbot/internal/learningenv"
)

func observation(level string, generation, index, frame, hp int) string {
	return fmt.Sprintf(`{"map":"%s","frame":%d,"spawncount":%d,"episode_frame":%d,"self_entity":1,"health":%d,"self":[11,4,0],"weapon":"Blaster","campaign":{"route_index":%d,"state":"approach_exit"},"sent_command":{"Msec":100},"campaign_control":{"selection":{"owner":"provider","interventions":[{"component":"movement"}]},"command_changed":true},"arbitration":{"aim_source":"policy","move_source":"route"}}`+"\n", level, frame, generation, frame, hp, index)
}

func TestArenaTelefragSeparatedFromAttacks(t *testing.T) {
	s := observation("biggun", 15, 0, 1909, -44) + observation("biggun", 15, 0, 1910, 100) + observation("hangar1", 16, 1, 1, 100)
	var events []learningenv.DamageEvent
	for i, mod := range []int{21, 1, 25} {
		target := "monster_soldier_ss"
		if i == 0 {
			target = "monster_boss2"
		}
		events = append(events, learningenv.DamageEvent{Map: "biggun", Spawncount: 15, Frame: 1910, Attacker: 1, Target: 198 + i, TargetClass: target, Mod: mod, HealthBefore: 768, HealthAfter: -99232})
	}
	r, err := analyze(strings.NewReader(s), []string{"biggun", "hangar1"}, events)
	if err != nil {
		t.Fatal(err)
	}
	v := r.Visits[0]
	if !v.ObjectiveConfirmed || v.Kills != 3 || v.Telefrags != 1 || v.OtherKills != 1 || v.WeaponKills != 1 || len(v.BossFinishes) != 1 || v.BossFinishes[0].Mod != 21 {
		t.Fatal(v)
	}
}

func TestServerIntervalsAndObjectiveProof(t *testing.T) {
	observed := func(line, name string, count int) string {
		return strings.Replace(line, `"weapon":"Blaster"`, fmt.Sprintf(`"inventory_known":true,"inventory":[{"name":"%s","count":%d}],"weapon":"Blaster"`, name, count), 1)
	}
	for _, tt := range []struct {
		first, second, key string
		count              int
		success            bool
	}{
		{"lab", "hangar1", "Blue Key", 1, false},
		{"lab", "hangar1", "Commander's Head", 1, true},
		{"ware1", "bunk1", "Power Cube", 3, false},
		{"ware1", "bunk1", "Power Cube", 4, true},
		{"jail5", "jail3", "Pyramid Key", 1, true},
		{"jail5", "jail3", "Blue Key", 1, false},
	} {
		s := observation(tt.first, 15, 0, 9, 90) + observed(observation(tt.first, 15, 0, 11, 90), tt.key, tt.count) + observation(tt.first, 15, 0, 11, 90) + observation(tt.second, 16, 1, 1, 90) + observation(tt.second, 16, 1, 14, 90)
		r, err := analyze(strings.NewReader(s), []string{tt.first, tt.second}, nil)
		if err != nil || r.ServerFrames != 15 || r.Matched != 2 || r.Visits[0].Gaps != 1 || r.Visits[0].RepeatedFrames != 1 || r.Visits[0].FirstKnownInventoryFrame != 11 || r.Visits[0].InventoryKnown {
			t.Fatal(r, err)
		}
		if r.Visits[0].ObjectiveConfirmed != tt.success || (len(r.ObjectiveWarnings) == 0) != tt.success {
			t.Fatal(tt, r.ObjectiveWarnings)
		}
	}
}

func TestRouteRequiresNewGenerationAndCorrectVisit(t *testing.T) {
	prefix := observation("base2", 10, 0, 500, 88) + observation("base3", 11, 1, 1, 80)
	for _, tc := range []struct {
		last    string
		matched int
	}{
		{observation("base2", 12, 2, 1, 72), 3},
		{observation("base2", 12, 0, 1, 72), 2},
		{observation("base2", 10, 2, 1, 72), 2},
		{observation("base1", 12, 2, 1, 72), 2},
		{strings.Replace(observation("base2", 12, 2, 1, 72), "approach_exit", "unexpected_map_change", 1), 2},
	} {
		r, err := analyze(strings.NewReader(prefix+tc.last), []string{"base2", "base3", "base2"}, nil)
		if err != nil || r.Matched != tc.matched || (r.Mismatch == "") != (tc.matched == 3) {
			t.Fatalf("%+v %v", r, err)
		}
		if v := r.Visits[2]; v.InitialHealth != 72 || v.InitialWeapon != "Blaster" || v.Start[0] != 11 || v.Policy != 1 || v.Changed != 1 || v.Interventions != 1 {
			t.Fatalf("missing initial state or decisions: %+v", v)
		}
	}
}

func TestSecurityPassRequiredAcrossCellBlockReturn(t *testing.T) {
	route := []string{"jail4", "jail3", "security"}
	frame := func(name string, i, f int, item string) string {
		return strings.Replace(observation(name, i+1, i, f, 75), `"map":`, fmt.Sprintf(`"inventory_known":true,"inventory":[{"name":%q,"count":1}],"map":`, item), 1)
	}
	for _, name := range []string{"Data CD", "Security Pass"} {
		text := frame("jail4", 0, 10, name) + frame("jail3", 1, 5, name) + frame("jail3", 1, 55, "Blaster") + frame("security", 2, 4, "Blaster")
		r, err := analyze(strings.NewReader(text), route, nil)
		if err != nil || r.Matched != 3 || r.Visits[0].ObjectiveConfirmed != (name == "Security Pass") || r.Visits[1].ObjectiveConfirmed != (name == "Security Pass") {
			t.Fatal(err, r.ObjectiveWarnings)
		}
	}
}

func TestYellowLaserObjectiveRequiresRealConsoleMotion(t *testing.T) {
	route := []string{"jail3", "jail2", "jail3"}
	head := strings.Replace(observation("jail3", 1, 0, 20, 76), `"map":`, `"inventory_known":true,"inventory":[{"name":"Red Key","count":1}],"map":`, 1)
	for _, frame := range []int{0, 1} {
		body := strings.Replace(observation("jail2", 2, 1, 1, 76), `"map":`, fmt.Sprintf(`"movers":[{"model":73,"frame":%d,"origin":[0,-10,0],"solid_known":true}],"map":`, frame), 1)
		r, err := analyze(strings.NewReader(head+body+observation("jail3", 3, 2, 1, 72)), route, nil)
		if err != nil || r.Matched != 3 || !r.Visits[0].ObjectiveConfirmed || r.Visits[1].ObjectiveConfirmed != (frame == 1) || len(r.ObjectiveWarnings) != 1-frame {
			t.Fatal(err, r.ObjectiveWarnings)
		}
	}
}

func TestDeathsUseOnlyUniqueMatchingServerEvent(t *testing.T) {
	var trace strings.Builder
	for i := 1; i <= 27; i++ {
		trace.WriteString(observation("ware1", 22, 0, i, 50))
	}
	trace.WriteString(observation("ware1", 22, 0, 29, -5))
	trace.WriteString(observation("ware1", 22, 0, 30, -5))
	trace.WriteString(observation("ware1", 22, 0, 42, 100))
	trace.WriteString(observation("ware1", 22, 0, 43, 0))
	e := learningenv.DamageEvent{Map: "ware1", Spawncount: 22, Frame: 28, Target: 1, TargetClass: "player", Attacker: 70, AttackerClass: "monster_berserk", HealthBefore: 50, HealthAfter: -5, Take: 55}
	old := e
	old.Spawncount--
	kill := e
	kill.Target, kill.TargetClass, kill.Attacker, kill.AttackerClass = 70, "monster_berserk", 1, "player"
	self := e
	self.Frame = 43
	self.Attacker, self.AttackerClass = 1, "player"
	for _, tc := range []struct {
		events             []learningenv.DamageEvent
		cause              string
		unknown, unmatched int
	}{
		{[]learningenv.DamageEvent{e, old, kill, self}, "monster_berserk", 0, 0},
		{[]learningenv.DamageEvent{old, kill, self}, "unknown", 1, 0},
		{[]learningenv.DamageEvent{e, e, kill, self}, "unknown", 1, 2},
	} {
		for _, control := range []string{"combat_policy", "campaign_control"} {
			r, err := analyze(strings.NewReader(strings.ReplaceAll(trace.String(), "campaign_control", control)), []string{"ware1"}, tc.events)
			if err != nil || r.Deaths != 2 || r.Unknown != tc.unknown {
				t.Fatalf("%+v %v", r, err)
			}
			v := r.Visits[0]
			if v.Gaps != 12 || v.Deaths[0].Cause != tc.cause || v.Deaths[1].Cause != "self" || v.UnmatchedFatalEvents != tc.unmatched || v.Kills != 1 {
				t.Fatalf("incorrect attribution %+v", v)
			}
			h := v.Deaths[0].History
			if len(h) != 19 || h[0].Frame != 9 || h[18].Frame != 27 || h[0].Owner != "provider" || len(v.Deaths[1].History) != 1 {
				t.Fatalf("wrong history %+v", h)
			}
		}
	}
}

func TestRejectsInconsistentEvidence(t *testing.T) {
	first := observation("base1", 9, 0, 15, 100)
	for _, s := range []string{"", "{}", first + observation("base1", 9, 0, 12, 100), first + strings.Replace(first, `"self_entity":1`, `"self_entity":2`, 1)} {
		if _, err := analyze(strings.NewReader(s), []string{"base1"}, nil); err == nil {
			t.Fatalf("accepted %q", s)
		}
	}
	leader := &visit{Map: "boss2", Spawn: -10}
	line := []byte("2026/12/13 campaign_victory map=boss2 cinematic=end.cin screen=victory.pcx spawncount=-10\r\n")
	if !verifiedVictory(line, leader) || verifiedVictory(line, &visit{Map: "boss2", Spawn: -1}) || verifiedVictory(line, &visit{Map: "boss1", Spawn: -10}) {
		t.Fatal("finale must be bound to the correct boss2 instance")
	}
}
