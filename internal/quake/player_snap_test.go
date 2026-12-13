package quake

import (
	"math"
	"testing"
)

func TestSnapPlayerPosition(t *testing.T) {
	g := playerTraceBoxes([2]Vec3{{-256, -256, -32}, {256, 256, 0}})
	got, ok := g.SnapPlayerPosition(Vec3{3.24, -3.24, 24.03125}, false, nil, nil)
	if !ok || got != (Vec3{3.125, -3.125, 24.125}) {
		t.Fatal("snap through floor or wrong signed truncation", got, ok)
	}
	for _, p := range []Vec3{{0, 0, 2}, {4096, 0, 40}, {0, math.NaN(), 40}} {
		if _, ok := g.SnapPlayerPosition(p, false, nil, nil); ok {
			t.Fatal("accepted invalid position", p)
		}
	}
}
