package bot

import (
	"q2coopbot/internal/quake"
	"testing"
)

func TestJail1CanReboardBeforeAutomaticDescent(t *testing.T) {
	g, n := loadMatrixLevel(t, "jail1")
	m := quake.Mover{Model: 64, ID: 381, Origin: quake.Vec3{0, 0, .125}, SolidKnown: true, Solid: 31}
	s := quake.Snapshot{Map: "jail1", Self: quake.Vec3{-2688.875, -677.5, 424.125}, Frame: 2532, Health: 20,
		OnGround: true, PMStateKnown: true, PMFlags: 4, Gravity: 800, Movers: []quake.Mover{m}, SelfVelocity: quake.Vec3{10.25, -119.875, 0}}
	s.DeltaAngles[1] = -11365
	p := Planner{Campaign: true, Nav: n, campaignDestination: "jail2", World: World{Geometry: g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: "descend_jail1_gate_lift"}}}
	cmd := quake.UserCmd{Msec: 100, Yaw: -3219, Buttons: 1}
	for i := 0; i < 10; i++ {
		p.World.Snapshot = s
		move, ok := p.jail1ExitMove(s, cmd)
		if !ok || move.Yaw != cmd.Yaw || move.Buttons != cmd.Buttons {
			t.Fatal("lost control on timed ride", i, move)
		}
		f, why := g.ForecastDryMove(nil, s, move)
		if why != "" {
			t.Fatal(why)
		}
		if f.SupportModel == 64 {
			return
		}
		s, why = g.ForecastDryStep(s, move)
		if why != "" || !s.OnGround {
			t.Fatal("left lip", i, why)
		}
	}
	t.Fatal("still on gallery at departure", s.Self)
}

func TestJail1MissedCabNeedsRealPlatformAndHealth(t *testing.T) {
	g, n := loadMatrixLevel(t, "jail1")
	m := quake.Mover{Model: 64, ID: 381, Origin: quake.Vec3{0, 0, -386}, SolidKnown: true, Solid: 31}
	s := quake.Snapshot{Map: "jail1", Self: quake.Vec3{-2817.875, -768.25, 432.125}, Frame: 100, Health: 60, OnGround: true, PMStateKnown: true, PMFlags: 4, Gravity: 800, Movers: []quake.Mover{m}}
	p := Planner{Nav: n, Campaign: true, goalPoint: quake.Vec3{-2156, 380, -72}, World: World{Geometry: g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: "leave_jail1_gate_gallery"}, Route: []quake.Waypoint{
		{Kind: 7, ToArea: 1932, Position: quake.Vec3{-2809, -768, 432}},
		{Kind: 7, ToArea: 1932, Position: quake.Vec3{-2809, -768, 44.25}},
	}}}
	cmd := quake.UserCmd{Msec: 100, Yaw: 32078}
	b := s
	b.Health = 50
	if _, ok := p.tryDryLanding(b, cmd); ok {
		t.Fatal("risked insufficient reserve")
	}
	b = s
	b.Movers = []quake.Mover{m}
	b.Movers[0].Origin[2] = -385.875
	if _, ok := jail1LoweredGateCab(b); !ok {
		t.Fatal("one-eighth unit server rounding")
	}
	b.Movers[0].Origin[2] = -385
	if _, ok := jail1LoweredGateCab(b); ok {
		t.Fatal("accepted moving cab")
	}
	b.Movers = nil
	if _, ok := p.tryDryLanding(b, cmd); ok {
		t.Fatal("predicted missing lift")
	}
	move, ok := p.tryDryLanding(s, cmd)
	if !ok {
		t.Fatal("missed cab")
	}
	for i := 1; i <= 11; i++ {
		next, why := g.ForecastDryStep(s, move)
		if why != "" {
			t.Fatal(why)
		}
		s = next
		move, ok = p.continueDryLanding(s, cmd)
		if ok != (i < 11) {
			t.Fatal(i, s.Self)
		}
	}
	if _, foot := g.MoverFooting(m, s.Self, 1); !foot || !s.OnGround {
		t.Fatal(s.Self)
	}
}

func TestForecastUnpairedLanding(t *testing.T) {
	for _, level := range []string{"bunk1", "cool1", "waste3"} {
		t.Run(level, func(t *testing.T) {
			g, n := loadMatrixLevel(t, level)
			s := quake.Snapshot{Map: level, OnGround: true, PMStateKnown: true, Frame: 156, PMFlags: 4, Health: 17, Gravity: 800}
			p := Planner{Campaign: true, Nav: n, World: World{Goal: "reach_level_exit", Geometry: g}}
			cmd := quake.UserCmd{Msec: 100}
			switch level {
			case "bunk1":
				cmd.Yaw = 30718
				s.Self = quake.Vec3{402.25, -367.125, .125}
				p.World.Route = []quake.Waypoint{{Kind: 2, ToArea: 3487, Position: quake.Vec3{292.5, -433.1, -40}}, {Kind: 2, ToArea: 3487, Position: quake.Vec3{292.5, -438, -24}}}
				p.goalPoint = quake.Vec3{-3128, 1464, 152.125}
				s.CollisionBodies = []quake.Object{{ID: 41, Solid: 9250, Origin: quake.Vec3{392, -360, -63.875}}}
				if _, ok := p.tryDryLanding(s, cmd); ok {
					t.Fatal("treated an unknown actor as a barrel")
				}
				s.Barrels = s.CollisionBodies
				inside := s
				inside.Self[2] -= .125
				if _, ok := p.tryDryLanding(inside, cmd); ok {
					t.Fatal("ignored penetration")
				}
			case "cool1":
				cmd.Yaw = 31604
				s.Self = quake.Vec3{-1397.5, -567.25, -185.375}
				p.goalPoint = quake.Vec3{-444, -1572, -719.875}
				p.World.Route = []quake.Waypoint{{Kind: 7, ToArea: 2768, Position: quake.Vec3{-1375, -561, -189.09}}, {Kind: 2, ToArea: 1525, Position: quake.Vec3{-1362, -446.91, -235.77}}}
			case "waste3":
				cmd.Yaw = -1463
				s.Self, s.SelfVelocity = quake.Vec3{-919.625, -1081.125, 48.125}, quake.Vec3{.25, -2.125, -25.5}
				p.goalPoint = quake.Vec3{-4, -2208, 100.125}
				p.World.Route = []quake.Waypoint{{Kind: 2, ToArea: 495, Position: quake.Vec3{-920, -1087.10, -76}}, {Kind: 2, ToArea: 495, Position: quake.Vec3{-920, -1092, -75.875}}}
			}
			first := s.Self
			move, ok := p.tryDryLanding(s, cmd)
			if !ok || move.Yaw != cmd.Yaw || move.Buttons != 0 || p.dryLanding == nil || p.dryLanding.area <= 0 {
				t.Fatal("no approved landing", move)
			}
			target := *p.World.Command.MovePoint
			if level == "bunk1" {
				s.Self[2] += .125
			}
			for i := 0; i < 11 && ok; i++ {
				next, err := g.ForecastDryStep(s, move)
				if err != "" {
					t.Fatal(err)
				}
				s = next
				move, ok = p.continueDryLanding(s, cmd)
			}
			if !s.OnGround || s.Self[2] > first[2]-24 || quake.Distance(s.Self, target) > 1 || g.PlayerTouchesHazard(s.Self) {
				t.Fatal(target, s.Self)
			}
		})
	}
}

func TestCampaignForecastLandingFromNativeStops(t *testing.T) {
	for _, tc := range []struct {
		level              string
		from, lip, landing quake.Vec3
		kind, area         int
		crouch             bool
		ticks              int
	}{
		{"ware1", quake.Vec3{-91.75, -1457.75, -39.875}, quake.Vec3{-96, -1457, -40}, quake.Vec3{-96, -1455, -232}, 7, 2318, true, 8},
		{"waste3", quake.Vec3{-919.75, -1080.125, 40.375}, quake.Vec3{-920, -1087.10, -76}, quake.Vec3{-920, -1092, -75.875}, 2, 495, false, 6},
	} {
		t.Run(tc.level, func(t *testing.T) {
			g, n := loadMatrixLevel(t, tc.level)
			s := quake.Snapshot{Map: tc.level, Self: tc.from, OnGround: true, Gravity: 800, Health: 8, PMStateKnown: true, Frame: 10488, Ducked: tc.crouch}
			p := Planner{Nav: n, Campaign: true, World: World{Geometry: g, Goal: "reach_level_exit", Route: []quake.Waypoint{{Kind: tc.kind, Position: tc.lip, ToArea: tc.area}, {Kind: tc.kind, Position: tc.landing, ToArea: tc.area}}}}
			cmd := quake.UserCmd{Msec: 100, Yaw: -14187}
			if _, ok := p.tryDryLanding(s, quake.UserCmd{Msec: 100, Buttons: 1}); ok {
				t.Fatal("overrode a shot")
			}
			if tc.crouch {
				b := s
				b.Health = 6
				if _, ok := p.tryDryLanding(b, cmd); ok {
					t.Fatal("unsafe health reserve")
				}
			}
			move, ok := p.tryDryLanding(s, cmd)
			if !ok || p.dryLanding == nil || p.World.Command.MovePoint == nil {
				t.Fatal("no prediction")
			}
			end := *p.World.Command.MovePoint
			for k := 1; k <= tc.ticks; k++ {
				next, why := g.ForecastDryStep(s, move)
				if why != "" {
					t.Fatal(k, why)
				}
				s = next
				move, ok = p.continueDryLanding(s, cmd)
				if ok != (k < tc.ticks) || s.OnGround != (k == tc.ticks) {
					t.Fatal(k, s.Self, ok, s.OnGround)
				}
			}
			if p.dryLanding != nil || end != s.Self || quake.Distance(end, tc.landing) > 9 {
				t.Fatal("wrong floor", end, s.Self)
			}
		})
	}
}
