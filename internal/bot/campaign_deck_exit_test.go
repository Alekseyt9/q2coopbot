package bot

import (
	"testing"

	"q2coopbot/internal/quake"
)

func TestCampaignDeckExitReachesConnectedStaticFloor(t *testing.T) {
	for _, tc := range []struct {
		level            string
		model            int
		origin, at, goal quake.Vec3
		edge             float64
	}{
		{"ware1", 12, quake.Vec3{0, 0, -250}, quake.Vec3{-1155, -1824.75, -97.875}, quake.Vec3{-8, -528, -103.625}, -1654},
		{"ware1", 12, quake.Vec3{0, 0, -250}, quake.Vec3{-1162.125, -1831.375, -97.875}, quake.Vec3{-8, -528, -103.625}, -1654},
		{"cool1", 27, quake.Vec3{}, quake.Vec3{-1418.125, -279.125, -383.75}, quake.Vec3{-444, -1572, -719.875}, -172},
		{"waste3", 6, quake.Vec3{}, quake.Vec3{-158.25, -2331.25, 100.125}, quake.Vec3{-392, -2792, 212.125}, -2425},
	} {
		t.Run(tc.level, func(t *testing.T) {
			g, n := loadMatrixLevel(t, tc.level)
			p := Planner{Campaign: true, Nav: n, goalPoint: tc.goal, World: World{Geometry: g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: "approach_exit"}}}
			s := quake.Snapshot{Map: tc.level, OnGround: true, PMStateKnown: true, PMFlags: 4, Gravity: 800, Health: 52, Frame: 100, Self: tc.at, Movers: []quake.Mover{{ID: 1, Model: tc.model, Origin: tc.origin, SolidKnown: true, Solid: 31}}}
			if tc.level == "waste3" {
				s.CollisionBodies = []quake.Object{
					{ID: 21, Origin: quake.Vec3{-163.75, -2364.375, 76}, Solid: 9250},
					{ID: 22, Origin: quake.Vec3{-230.5, -2384.375, 76}, Solid: 9250},
				}
			}
			cmd := quake.UserCmd{Msec: 100}
			path := p.findDeckExit(s, cmd)
			if path == nil || path.deck == nil || len(path.steps) < 2 {
				t.Fatal("no supported exit", s.Self)
			}
			at := s
			for _, step := range path.steps {
				next, _, ok := p.deckStep(at, cmd, step.angle, *path.deck)
				if !ok || next.Self != step.at {
					t.Fatal("cannot replay", at.Self, step.at)
				}
				at = next
			}
			if !at.OnGround || !p.staticCampaignFloor(at.Self, false) || (at.Self[1]-tc.edge)*(tc.at[1]-tc.edge) > 0 {
				t.Fatal("not on far side", at.Self)
			}
			if _, ok := n.Route(at.Self, tc.goal); !ok {
				t.Fatal("no route after crossing", at.Self)
			}
			fire := cmd
			fire.Buttons = 1
			if _, _, ok := p.deckStep(s, fire, path.steps[0].angle, *path.deck); ok {
				t.Fatal("overrode combat")
			}
			s.Movers[0].Origin[2] += 4
			if _, _, ok := p.deckStep(s, cmd, path.steps[0].angle, *path.deck); ok {
				t.Fatal("moved deck accepted")
			}
		})
	}
}

func TestCampaignOpenDoorSillOnPyramidRoute(t *testing.T) {
	g, n := loadMatrixLevel(t, "jail5")
	p := Planner{Campaign: true, Nav: n, goalPoint: quake.Vec3{480, 3040, -123.875}, World: World{Geometry: g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: "collect_jail5_pyramid_key"}}}
	s := quake.Snapshot{Map: "jail5", OnGround: true, PMStateKnown: true, PMFlags: 4, Gravity: 800, Health: 86, Frame: 25090, Self: quake.Vec3{-584, 575.125, 8.125}, Movers: []quake.Mover{{ID: 1, Model: 34, Origin: quake.Vec3{0, 0, -122}, SolidKnown: true, Solid: 31}}}
	cmd := quake.UserCmd{Msec: 100}
	for i := 0; i < 4; i++ {
		move, ok := p.openDoorSill(s, cmd)
		f, why := g.ForecastDryMove(nil, s, move)
		if !ok || why != "" || f.Position[0] <= s.Self[0] {
			t.Fatal(i, move, s.Self, why)
		}
		s.Self, s.SelfVelocity = f.Position, f.Velocity
		s.Frame++
	}
	if s.Self[0] <= -544 {
		t.Fatal("west edge", s.Self)
	}
	s.Movers[0].Origin[2] = -96
	if _, ok := p.openDoorSill(s, cmd); ok {
		t.Fatal("partly raised")
	}
}

func TestCampaignOpenDoorSillRequiresLoweredJailDoor(t *testing.T) {
	g, n := loadMatrixLevel(t, "jail4")
	p := Planner{Campaign: true, Nav: n, goalPoint: quake.Vec3{864, 1000, -727.875}, World: World{Geometry: g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: "collect_jail4_cd"}}}
	s := quake.Snapshot{Map: "jail4", OnGround: true, PMStateKnown: true, PMFlags: 4, Gravity: 800, Health: 52, Frame: 100, Self: quake.Vec3{-158.125, -2408.125, 24.125}, Movers: []quake.Mover{{ID: 1, Model: 56, Origin: quake.Vec3{0, 0, -122}, SolidKnown: true, Solid: 31}}}
	cmd := quake.UserCmd{Msec: 100}
	move, ok := p.openDoorSill(s, cmd)
	next, why := g.ForecastDryMove(nil, s, move)
	if !ok || why != "" || next.Position[0] >= s.Self[0] || next.Position[1] < s.Self[1] {
		t.Fatal("blocked on sill", move, next.Position, why)
	}
	s.Movers[0].Origin[2] = 0
	if _, ok := p.openDoorSill(s, cmd); ok {
		t.Fatal("closed door")
	}
}
