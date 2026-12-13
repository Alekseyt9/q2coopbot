package bot

import (
	"q2coopbot/internal/quake"
	"testing"
)

func TestClearRaisedLiftFloorWithPillar(t *testing.T) {
	for _, tc := range []struct {
		level       string
		model       int
		start, gate quake.Vec3
	}{
		{"ware2", 93, quake.Vec3{160.125, -1002.625, 24.125}, quake.Vec3{46.864, -1024, 25}},
		{"jail2", 41, quake.Vec3{464.125, 89.125, 20.125}, quake.Vec3{535.238, 32, 25}},
	} {
		t.Run(tc.level, func(t *testing.T) {
			g, n := loadMatrixLevel(t, tc.level)
			p := Planner{Campaign: true, Nav: n, World: World{Geometry: g, Goal: "reach_level_exit"}}
			s := quake.Snapshot{Map: tc.level, Self: tc.start, Health: 70, Gravity: 800, OnGround: true}
			m := quake.Mover{ID: 33, Model: tc.model, SolidKnown: true, Solid: 31}
			s.Movers = []quake.Mover{m}
			box, _ := g.Model(tc.model)
			ride := &elevatorRide{model: tc.model, stage: "wait_bottom", gate: tc.gate}
			cmd := quake.UserCmd{Msec: 100}
			falling := m
			falling.Origin[2] = -15
			if _, ok := p.clearRaisedLift(s, cmd, ride, box, falling); ok {
				t.Fatal("deck already in motion")
			}
			for i := 0; i < 18; i++ {
				move, ok := p.clearRaisedLift(s, cmd, ride, box, m)
				if !ok {
					break
				}
				if move.Up != 0 || move.Forward <= 0 || p.World.Command.MovePoint == nil || g.PlayerTouchesHazard(*p.World.Command.MovePoint) {
					t.Fatal("unsafe step", move)
				}
				s.Self = *p.World.Command.MovePoint
			}
			if !elevatorHullClear(s.Self, box, m.Origin) || quake.Horizontal(s.Self, ride.gate) > 24 {
				t.Fatal("under raised lift", s.Self)
			}
		})
	}
}
