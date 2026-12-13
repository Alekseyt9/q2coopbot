package bot

import (
	"q2coopbot/internal/quake"
	"testing"
)

func TestCity1KeepMovingOnUprightLeaf(t *testing.T) {
	g, n := loadMatrixLevel(t, "city1")
	p := Planner{Campaign: true, Nav: n, hasGoal: true, campaignDestination: "city2", palace: campaignPalace{StreetGateEnabled: true}, World: World{Geometry: g}}
	s := quake.Snapshot{Map: "city1", Self: quake.Vec3{-1031, -1851.375, 84}, Health: 33, OnGround: true, PMStateKnown: true, PMFlags: 4,
		Gravity: 800, SelfVelocity: quake.Vec3{93.625, 15.125, 0}, Movers: []quake.Mover{{ID: 479, Model: 83, SolidKnown: true, Solid: 31,
			Origin: quake.Vec3{-964, -1840, 72}, Angles: quake.Vec3{0, 0, 90}}}}
	cmd := quake.UserCmd{Msec: 100, Forward: 250, Buttons: 1}
	move := p.city1StreetCrossing(s, cmd)
	if move.Forward >= 0 || move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw {
		t.Fatal("did not continue to jump point", move)
	}
	s.Movers = nil
	if p.city1StreetCrossing(s, cmd) != cmd {
		t.Fatal("assumed moving support")
	}
}

func TestCity1StreetDropAndCrossing(t *testing.T) {
	g, n := loadMatrixLevel(t, "city1")
	s := quake.Snapshot{Map: "city1", Frame: 4031, Health: 60, OnGround: true, PMStateKnown: true, PMFlags: 4, Gravity: 800,
		Self: quake.Vec3{-881.5, -1946, 552.125}, Movers: []quake.Mover{
			{Model: 78, SolidKnown: true, Solid: 31, Origin: quake.Vec3{0, 0, -6}, Frame: 1},
			{Model: 81, SolidKnown: true, Solid: 31, Origin: quake.Vec3{0, 0, 82}},
			{Model: 83, SolidKnown: true, Solid: 31, Origin: quake.Vec3{-964, -1840, 72}},
			{Model: 50, SolidKnown: true, Solid: 31, Origin: quake.Vec3{-964, -2000, 72}},
		}}
	p := Planner{Campaign: true, Nav: n, hasGoal: true, goalPoint: quake.Vec3{-1428, 608, 440.125}, campaignDestination: "city2", World: World{Geometry: g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: "collect_data_spinner"}, Route: []quake.Waypoint{
		{Kind: 7, ToArea: 3600, Position: quake.Vec3{-873, -1951, 552}},
		{Kind: 7, ToArea: 3600, Position: quake.Vec3{-873, -1951, 104.25}},
	}}}
	cmd := quake.UserCmd{Msec: 100, Yaw: -3849}
	if _, ok := p.tryDryLanding(s, cmd); ok {
		t.Fatal("dropped before opening gate")
	}
	p.palace.StreetGateEnabled = true
	poor := s
	poor.Health = 52
	if _, ok := p.tryDryLanding(poor, cmd); ok {
		t.Fatal("no health reserve")
	}
	move, ok := p.tryDryLanding(s, cmd)
	if !ok {
		t.Fatal("no landing")
	}
	for i := 0; i < 12; i++ {
		next, why := g.ForecastDryStep(s, move)
		if why != "" {
			t.Fatal(i, why)
		}
		s = next
		move, ok = p.continueDryLanding(s, cmd)
		if ok != (i < 11) {
			t.Fatal(i, s.Self, ok)
		}
	}
	if !s.OnGround || n.ExactAreaFor(s.Self) != 3600 || s.Self[0] < -903 {
		t.Fatal("missed east floor", s.Self)
	}
	cmd.Buttons = 1
	cmd.Forward = 240
	// A timed landing is optional in the server observation.
	s.PMTime, s.PMFlags = 18, 20
	if m := p.city1StreetCrossing(s, cmd); m.Forward != 0 || m.Side != 0 || m.Buttons != 1 {
		t.Fatal("rushed in before landing", m)
	}
	s.PMTime, s.PMFlags = 0, 4
	s.Self, s.SelfVelocity = quake.Vec3{-913, -1855, 108.125}, quake.Vec3{}
	if m := p.city1StreetCrossing(s, cmd); m.Forward != 0 || m.Side != 0 {
		t.Fatal("entered rotating leaf", m)
	}
	s.Movers[2].Angles[2] = 90
	s.Movers[3].Angles[2] = 270
	for i := 0; i < 15; i++ {
		m := p.city1StreetCrossing(s, cmd)
		if m.Buttons != 1 || m.Yaw != cmd.Yaw {
			t.Fatal("aim changed")
		}
		f, why := g.ForecastDryMove(nil, s, m)
		if why != "" {
			t.Fatal(why)
		}
		if f.Position[1] < -1870 || f.Position[1] > -1840 {
			t.Fatal("walk into gap", i, f.Position)
		}
		if f.Position[0] < -990 {
			return
		}
		s, why = g.ForecastDryStep(s, m)
		if why != "" {
			t.Fatal(why)
		}
	}
	t.Fatal("failed to approach north leaf", s.Self)
}
