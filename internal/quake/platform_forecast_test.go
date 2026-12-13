package quake

import (
	"math"
	"testing"
)

func TestPlatformAccelerationAndLimits(t *testing.T) {
	g := MapInfo{Models: []BSPModel{{}, {Min: Vec3{0, 0, 0}, Max: Vec3{0, 0, 208}}}, Entities: []MapEntity{{Class: "func_plat", Model: 1}}}
	for _, tc := range []struct{ prev, now, want float64 }{
		{-202, -197, 10}, {-187, -172, 20}, {-110, -90, 20}, {-62, -42, 18},
		{-19, -11, 3}, {-4.5, .125, 0}, {-201, -202, 0}, {0, -5, -10}, {-195, -200, -2},
	} {
		a, b := Mover{ID: 52, Model: 1, Origin: Vec3{0, 0, tc.prev}}, Mover{ID: 52, Model: 1, Origin: Vec3{0, 0, tc.now}}
		if step, ok := g.forecastLiftDelta(a, b); !ok || math.Abs(step-tc.want) > .001 {
			t.Errorf("%+v delta %g ok %t", tc, step, ok)
		}
	}
	a, b := Mover{Model: 1, Origin: Vec3{0, 0, -103}}, Mover{Model: 1, Origin: Vec3{0, 0, -117}}
	g.Entities[0].Height = 120
	if step, ok := g.forecastLiftDelta(a, b); !ok || step != -3 {
		t.Fatal("explicit height ignored", step)
	}
	g.Entities[0].Class = "func_train"
	if _, ok := g.forecastLiftDelta(a, b); ok {
		t.Fatal("treated a train as a vertical platform")
	}
	g.Entities[0] = MapEntity{Class: "func_door", Model: 1, Angles: Vec3{0, -2, 0}}
	g.Models[1].Max[2] = 128
	a.Origin[2], b.Origin[2] = -120, -122
	if step, ok := g.forecastLiftDelta(a, b); !ok || step != 0 {
		t.Fatal("overshot lower door stop", step)
	}
	g.Entities[0].Angles[1] = -1
	a.Origin[2], b.Origin[2] = 111, 121
	if step, ok := g.forecastLiftDelta(a, b); !ok || step != 1 {
		t.Fatal("overshot upper door stop", step)
	}
}
