package bot

import (
	"q2coopbot/internal/quake"
	"testing"
)

func TestCampaignRejoinWalkRealPositions(t *testing.T) {
	for _, tc := range []struct {
		name     string
		from, to quake.Vec3
		duck     bool
		bridge   bool
	}{
		{"base2", quake.Vec3{288.125, -831.5, 24.125}, quake.Vec3{596, -1888, 24.125}, true, false},
		{"jail2", quake.Vec3{-1646.875, 151.125, 24.125}, quake.Vec3{-1424, 56, 24.125}, true, false},
		{"hangar1", quake.Vec3{-376.5, -576.125, 1424.125}, quake.Vec3{-332, 432, 1384.125}, false, true},
		{"hangar1", quake.Vec3{-417.875, -588.875, 1424.125}, quake.Vec3{-332, 432, 1384.125}, false, true},
		{"hangar1", quake.Vec3{-1163.25, -912.125, 1440.125}, quake.Vec3{-332, 432, 1384.125}, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, n := loadMatrixLevel(t, tc.name)
			if tc.name == "base2" {
				removeBase2UnsupportedLedgeReaches(n, g)
			}
			s := quake.Snapshot{Map: tc.name, Self: tc.from, Health: 9, Gravity: 800, OnGround: true, Ducked: tc.duck}
			if tc.bridge {
				s.Movers = []quake.Mover{{Model: 33, SolidKnown: true, Solid: 31}}
			}
			p := Planner{Nav: n, Campaign: true, goalPoint: tc.to, World: World{Map: s.Map, Goal: "reach_level_exit", Navigation: "unreachable", Geometry: g}}
			if _, ok := n.Route(s.Self, tc.to); ok {
				t.Fatal("fixture is already connected")
			}
			if _, ok := p.rejoinCampaignWalk(s, quake.UserCmd{Msec: 100, Buttons: 1}); ok {
				t.Fatal("replaced a shot")
			}
			p.World.Campaign = &CampaignDecision{State: "approach_exit"}
			p.World.Command = CommandDecision{MoveSource: "none", LimitReason: "no_movement_goal"}
			p.World.Snapshot = s
			c := Client{planner: &p, travelRecovery: true}
			for i := 0; i <= 30; i++ {
				c.observeTravel(quake.UserCmd{Msec: 100})
				p.World.Snapshot.Frame++
			}
			if got := c.recoverTravel(quake.UserCmd{Msec: 100}); p.World.Command.MoveSource != "campaign_rejoin_walk" || got.Forward == 0 && got.Side == 0 {
				t.Fatal("wire command did not reach rejoin controller", got, p.World.Command)
			}
			for i := 0; i < 5; i++ {
				m, ok := p.rejoinCampaignWalk(s, quake.UserCmd{Msec: 100})
				if !ok || (m.Up < 0) != s.Ducked || p.World.Command.MovePoint == nil {
					t.Fatalf("no safe move at %v", s.Self)
				}
				s.Self = *p.World.Command.MovePoint
				if _, ok = n.Route(s.Self, tc.to); ok {
					if _, ok := p.rejoinCampaignWalk(s, quake.UserCmd{Msec: 100}); ok {
						t.Fatal("continued after route returned")
					}
					return
				}
			}
			t.Fatal("no connected area reached")
		})
	}
}
