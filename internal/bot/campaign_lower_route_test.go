package bot

import (
	"q2coopbot/internal/quake"
	"testing"
)

func TestCampaignLowerRouteKeepsObjectiveAndValidatesLanding(t *testing.T) {
	for _, tc := range []struct {
		name        string
		start, goal quake.Vec3
		first       quake.Waypoint
		yaw, delta  int16
	}{
		{"jail2", quake.Vec3{-968.125, -826.5, -119.875}, quake.Vec3{-868, -672, -223.875}, quake.Waypoint{Position: quake.Vec3{-799, -816.9, -120}, Kind: 2, ToArea: 2885}, -12042, 26050},
		{"bunk1", quake.Vec3{-1174.125, 976.125, 8.125}, quake.Vec3{-2184, 1536, 24.125}, quake.Waypoint{Position: quake.Vec3{-1158.125, 976.125, 8.125}, Kind: 2}, 10087, -21542},
		{"fact1", quake.Vec3{1378, 632.125, -557.75}, quake.Vec3{854, 680, -671.875}, quake.Waypoint{Position: quake.Vec3{1338, 672, -597.875}, Kind: 5, Jump: true, ToArea: 907}, 25943, 23144},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, n := loadMatrixLevel(t, tc.name)
			s := quake.Snapshot{Map: tc.name, Self: tc.start, Frame: 100, Health: 40, OnGround: true, PMStateKnown: true, PMFlags: 4, Gravity: 800}
			s.DeltaAngles[1] = tc.delta
			if tc.name == "fact1" {
				s.Movers = []quake.Mover{{ID: 304, Model: 87, Solid: 31, SolidKnown: true, Origin: quake.Vec3{0, 0, -122}}, {ID: 308, Model: 90, Solid: 31, SolidKnown: true, Origin: quake.Vec3{1216, 644, -632}, Angles: quake.Vec3{0, 0, 270}}}
			}
			p := Planner{Campaign: true, Nav: n, goalPoint: tc.goal, World: World{Geometry: g, Goal: "reach_level_exit", Route: []quake.Waypoint{tc.first, tc.first}}}
			cmd := quake.UserCmd{Msec: 100, Yaw: tc.yaw, Buttons: 1}
			if _, ok := p.tryLowerRoute(s, cmd); ok {
				t.Fatal("overrode active combat")
			}
			cmd.Buttons = 0
			before, connected := n.Route(s.Self, tc.goal)
			move, ok := p.tryLowerRoute(s, cmd)
			if !ok || move.Yaw != cmd.Yaw || p.World.Command.MoveSource != "campaign_lower_route" || p.dryLanding == nil {
				t.Fatal("missed lower floor", move)
			}
			landing := p.dryLanding.target
			for i := 0; i < 10; i++ {
				next, why := g.ForecastDryStep(s, move)
				if why != "" {
					t.Fatal(i, why)
				}
				s = next
				move, ok = p.continueDryLanding(s, cmd)
				if s.OnGround {
					break
				}
				if !ok {
					t.Fatal("interrupted descent", i)
				}
			}
			if !s.OnGround || s.Self != landing || p.goalPoint != tc.goal || !p.staticCampaignFloor(s.Self, false) ||
				estimatedDropDamage(tc.start[2]-s.Self[2], 0, s.Gravity) != 0 {
				t.Fatal("invalid descent", s.Self, landing)
			}
			if path, reached := n.Route(s.Self, tc.goal); !reached || connected && len(path)+4 > len(before) {
				t.Fatal("did not improve route", len(before), len(path))
			}
		})
	}
}
