package quake

import "testing"

func playerPool(surface float64, walls ...[2]Vec3) *MapInfo {
	boxes := append([][2]Vec3{{{-256, -256, -200}, {256, 256, surface}}}, walls...)
	g := playerTraceBoxes(boxes...)
	g.collision.brushes[0].contents = 32
	return g
}

func TestWaterDepthAndDryBoundary(t *testing.T) {
	g := playerPool(0)
	for _, x := range []struct {
		z    float64
		duck bool
		want int
	}{{24, false, 0}, {22, false, 1}, {1, false, 2}, {-22, false, 3}, {12, true, 2}, {2, true, 3}} {
		at := Vec3{0, 0, x.z}
		contents, ok := g.StaticPointContents(Vec3{0, 0, x.z - 23})
		got, known := g.waterDepth(at, x.duck, contents)
		if !ok || !known || got != x.want {
			t.Fatal(x, got)
		}
	}
	s := Snapshot{Self: Vec3{0, 0, -36}, Health: 58, Gravity: 800, PMStateKnown: true}
	cmd := UserCmd{Msec: 100}
	if _, why := g.ForecastDryStep(s, cmd); why != "liquid" {
		t.Fatal("dry planner accepted swimming", why)
	}
	g.collision.brushes[0].contents = 16
	if _, why := g.ForecastPlayerStep(s, cmd); why != "hazardous_liquid" {
		t.Fatal(why)
	}
}

func TestSwimVelocityAndCurrents(t *testing.T) {
	g := playerPool(0)
	s := Snapshot{Self: Vec3{0, 0, -36}, Health: 52, Gravity: 800, PMStateKnown: true, Frame: 42}
	for _, tc := range []struct {
		cmd  UserCmd
		want Vec3
	}{
		{UserCmd{Msec: 100}, Vec3{0, 0, -30}},
		{UserCmd{Msec: 100, Forward: 400}, Vec3{150, 0, 0}},
		{UserCmd{Msec: 100, Side: -180}, Vec3{0, 90, 0}},
		{UserCmd{Msec: 100, Up: 20}, Vec3{0, 0, 35}},
		{UserCmd{Msec: 100, Up: -200}, Vec3{0, 0, -100}},
	} {
		got, why := g.ForecastPlayerStep(s, tc.cmd)
		if why != "" || got.SelfVelocity != tc.want || got.Frame != 43 || got.OnGround || got.PMFlags&2 != 0 {
			t.Fatal(tc, got.Self, got.SelfVelocity, why)
		}
	}
	s.SelfVelocity = Vec3{200, 0, 0}
	got, why := g.ForecastPlayerStep(s, UserCmd{Msec: 100, Forward: 100})
	if why != "" || got.SelfVelocity[0] != 140 || got.Self[0] != 14 {
		t.Fatal("submerged drag", got.Self, got.SelfVelocity, why)
	}
	s.SelfVelocity = Vec3{}
	g.collision.brushes[0].contents = 32 | 0x80000
	got, why = g.ForecastPlayerStep(s, UserCmd{Msec: 100, Side: 10})
	if why != "" || got.SelfVelocity != (Vec3{0, 150, 0}) {
		t.Fatal("horizontal current", got.SelfVelocity, why)
	}
}

func TestSwimLipTriggersTimedJumpOnlyFacingLowerClearEdge(t *testing.T) {
	g := playerPool(0, [2]Vec3{{25, -50, -200}, {120, 50, 18}})
	s := Snapshot{Self: Vec3{0, 0, -1}, Health: 80, Gravity: 800, PMStateKnown: true}
	cmd := UserCmd{Msec: 100, Forward: 100}
	away := cmd
	away.Yaw = -32768
	if f, why := g.ForecastPlayerMove(nil, s, away); why != "" || f.Kind != "swim" || f.Position[0] >= 0 {
		t.Fatal(f, why)
	}
	got, why := g.ForecastPlayerStep(s, cmd)
	if why != "" || got.PMFlags&8 == 0 || got.PMTime != 243 || got.SelfVelocity != (Vec3{50, 0, 270}) || got.Self != (Vec3{5, 0, 26}) {
		t.Fatal(got.PMTime, got.PMFlags, got.Self, got.SelfVelocity, why)
	}
	for i := 0; i < 4; i++ {
		before := got
		got, why = g.ForecastPlayerStep(got, away)
		if why != "" || got.SelfVelocity[0] != 50 || got.SelfVelocity[2] != before.SelfVelocity[2]-80 {
			t.Fatal(i, got.SelfVelocity, why)
		}
	}
	if got.PMFlags&8 != 0 || got.PMTime != 0 {
		t.Fatal("timer survived descent", got.PMFlags, got.PMTime)
	}
	wall := playerPool(0, [2]Vec3{{25, -50, -200}, {120, 50, 45}})
	if f, why := wall.ForecastPlayerMove(nil, s, cmd); why != "" || f.Kind != "swim" {
		t.Fatal(f, why)
	}
}
