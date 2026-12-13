package main

import (
	"os"
	"q2coopbot/internal/quake"
	"strings"
	"testing"
)

func TestLegacyCompactSolidsWarning(t *testing.T) {
	const trace = `{"map":"lab","frame":1,"campaign_control":{}}
{"map":"lab","frame":2,"compact_solids":true}
{"map":"lab","frame":3,"compact_solids":true,"campaign_control":{}}
{"map":"lab","frame":4}`
	r, err := measure(strings.NewReader(trace), nil, false)
	if err != nil || r.Rows != 4 || r.Compact != 3 || r.MissingSolids != 1 || r.Warning == "" {
		t.Fatal(err, r)
	}
}

func TestOpenLoopDoesNotUseIntermediatePositions(t *testing.T) {
	root := "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires baseq2")
	}
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	r := newRolloutReport()
	orig := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-968, 128, 24.125}, Health: 100, OnGround: true, Gravity: 800, PMStateKnown: true, PMFlags: 4}
	a := &observation{Snapshot: orig, Command: &quake.UserCmd{Msec: 100}}
	for i := 1; i <= 8; i++ {
		b := &observation{Snapshot: orig, Command: a.Command}
		b.Frame = i
		if i < 8 {
			b.Self[0] += 500
		}
		r.observe(&g, a, b, "")
		a = b
	}
	r.finish()
	if r.Windows != 1 || r.Horizons[2].Mean != 500 || r.Horizons[8].Mean != 0 {
		t.Fatal(r.Windows, r.Excluded, r.Horizons[2], r.Horizons[8])
	}
}

func TestNeverComparesAcrossResetsAndGaps(t *testing.T) {
	trace := ""
	for _, line := range []string{
		`"frame":1,"spawncount":3,"health":100`,
		`"frame":1,"spawncount":3,"health":100`,
		`"frame":4,"spawncount":3,"health":100`,
		`"frame":5,"spawncount":3,"health":90`,
		`"frame":1,"spawncount":4,"health":100`,
		`"frame":2,"spawncount":4,"health":100`,
	} {
		trace += `{"map":"base2","sent_command":{"Msec":100},` + line + "}\n"
	}
	r, err := measure(strings.NewReader(trace), func(string) (*quake.MapInfo, error) { return &quake.MapInfo{}, nil }, false)
	if err != nil || r.Rows != 6 || r.Pairs != 0 {
		t.Fatal(r, err)
	}
	for _, k := range []string{"duplicate", "non_adjacent", "health_or_armor_changed", "new_spawn", "unknown_state"} {
		if r.Skipped[k] != 1 {
			t.Fatal(k, r.Skipped)
		}
	}
}
func TestMotionErrorIncludesOutlier(t *testing.T) {
	a := &observation{Command: &quake.UserCmd{Msec: 100}}
	b := bucket{}
	for _, d := range []float64{1, 2, 3, 10} {
		c := observation{}
		c.Self[0] = d
		b.add(a, &c, quake.PlayerForecast{FixedPosition: quake.Vec3{-1, 0, 0}})
	}
	b.finish()
	if b.N != 4 || b.Mean != 4 || b.Fixed != 5 || b.WithinOne != 1 || b.P50 != 2.5 || b.P95 != 10 || b.Worst.To[0] != 10 {
		t.Fatal(b)
	}
}
