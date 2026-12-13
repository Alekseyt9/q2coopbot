package quake

import "testing"

func TestForecastDryStepCarriesVelocityAndJumpRelease(t *testing.T) {
	g := playerTraceBoxes([2]Vec3{{-256, -256, -36}, {256, 256, 0}})
	s := Snapshot{Self: Vec3{0, 0, 24.125}, Health: 100, OnGround: true, Gravity: 800, PMStateKnown: true, PMFlags: 4}
	cmd := UserCmd{Forward: 400, Up: 200, Msec: 100}
	for i, z := range []float64{43.125, 54.125, 57.125, 52.125, 39.125, 24.125} {
		n, err := g.ForecastDryStep(s, cmd)
		if err != "" || n.Frame != i+1 || n.Self[2] != z || n.OnGround != (i == 5) || n.PMFlags&2 == 0 {
			t.Fatal(i, err, n.Self, n.SelfVelocity, n.OnGround, n.PMFlags)
		}
		s = n
	}
	cmd.Up = 0
	n, err := g.ForecastDryStep(s, cmd)
	if err != "" || !n.OnGround || n.PMFlags&2 != 0 || n.Self[0] <= s.Self[0] {
		t.Fatal("did not release", n.Self, n.PMFlags, err)
	}
}

func TestDryPlayerForecast(t *testing.T) {
	g := playerTraceBoxes([2]Vec3{{-256, -256, -36}, {256, 256, 0}})
	s := Snapshot{Self: Vec3{0, 0, 24.125}, Health: 100, OnGround: true, Gravity: 800, PMStateKnown: true, PMFlags: 4}
	for _, tc := range []struct {
		cmd   UserCmd
		kind  string
		delta Vec3
	}{
		{UserCmd{Forward: 400, Msec: 100}, "walk", Vec3{30, 0, 0}},
		{UserCmd{Forward: 400, Up: -200, Msec: 100}, "crouch", Vec3{10, 0, 0}},
		{UserCmd{Forward: 400, Up: 200, Msec: 100}, "takeoff", Vec3{3, 0, 19}},
		{UserCmd{Side: 200, Msec: 50}, "walk", Vec3{0, -5, 0}},
	} {
		got, why := g.ForecastDryMove(nil, s, tc.cmd)
		if why != "" || got.Kind != tc.kind {
			t.Fatal(got, why)
		}
		for i, v := range got.Position {
			if v != s.Self[i]+tc.delta[i] {
				t.Fatal(tc.cmd, got)
			}
		}
	}
	s.PMFlags |= 2
	if got, why := g.ForecastDryMove(nil, s, UserCmd{Msec: 100, Up: 200}); why != "" || got.Kind != "walk" || got.Position != s.Self {
		t.Fatal("repeated jump", got, why)
	}
	s.Self = Vec3{0, 0, 80}
	s.SelfVelocity = Vec3{30, 0, 190}
	s.OnGround = false
	if got, why := g.ForecastDryMove(nil, s, UserCmd{Msec: 100}); why != "" || got.Kind != "air" || got.Position != (Vec3{3, 0, 91}) {
		t.Fatal("air", got, why)
	}
	s.PMFlags = 16
	s.PMTime = 5
	if _, why := g.ForecastDryMove(nil, s, UserCmd{Msec: 100}); why != "timed_move" {
		t.Fatal(why)
	}
}
