package bot

import (
	"q2coopbot/internal/quake"
	"testing"
)

func TestCity2NewDeckReplacesExplosiveFloor(t *testing.T) {
	g, n := loadMatrixLevel(t, "city2")
	s := quake.Snapshot{Map: "city2", Health: 100, Frame: 73, Self: quake.Vec3{48.125, -681.75, -903.875}, OnGround: true, PMStateKnown: true, PMFlags: 4, Gravity: 800, Movers: []quake.Mover{{ID: 304, Model: 104, SolidKnown: true, Solid: 31}}}
	p := Planner{Campaign: true, Nav: n, goalPoint: quake.Vec3{468.125, -144, -863.875}, World: World{Geometry: g, Goal: "reach_level_exit", Route: []quake.Waypoint{{Kind: 2, ToArea: 1962, Position: quake.Vec3{-31.1, -676, -904}}}}}
	walk := p.findFloorWalk(s, quake.UserCmd{Msec: 100, Yaw: -22206})
	if len(walk) < 2 || walk[len(walk)-1].at[0] >= 0 {
		t.Fatal("did not get around jutting wall", walk)
	}
	s.Movers[0].Origin[2] = -170
	if p.floorWalkSupport(s) != 0 {
		t.Fatal("detached from deck")
	}
}

func TestCampaignDeckRegroupWalksFromNativeStops(t *testing.T) {
	for _, tc := range []struct {
		name       string
		from, goal quake.Vec3
		model      int
	}{
		{"waste3", quake.Vec3{-197.375, -2356, 100.125}, quake.Vec3{-392, -2792, 212.125}, 6},
		{"command", quake.Vec3{-1700.75, -30.625, 280.125}, quake.Vec3{0, 1632, 280.125}, 11},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, n := loadMatrixLevel(t, tc.name)
			s := quake.Snapshot{Map: tc.name, Self: tc.from, Frame: 20, OnGround: true, PMStateKnown: true, PMFlags: 4, Gravity: 800, Health: 45, Movers: []quake.Mover{{ID: 51, Model: tc.model, SolidKnown: true, Solid: 31}}}
			p := Planner{Campaign: true, Nav: n, goalPoint: tc.goal, World: World{Geometry: g, Goal: "reach_level_exit"}}
			path, ok := p.regroupEntryRoute(s, tc.goal)
			if !ok || len(path) < 3 || path[0].ToArea != 0 {
				t.Fatal("missing approach", path)
			}
			p.World.Route = path
			steps := p.findFloorWalk(s, quake.UserCmd{Msec: 100, Yaw: 17328})
			if len(steps) < 3 || !p.staticCampaignFloor(steps[len(steps)-1].at, false) {
				t.Fatal("no fixed exit", steps)
			}
		})
	}
}

func TestForecastWalkAroundNativeBlocks(t *testing.T) {
	for _, tc := range []struct {
		level                     string
		from, first, second, goal quake.Vec3
		kind, model               int
		offset                    quake.Vec3
		direction                 int
	}{
		{"ware1", quake.Vec3{-175.875, -1077.5, -39.875}, quake.Vec3{-173, -1129.1, -232}, quake.Vec3{-173, -1134, -231.875}, quake.Vec3{-8, -528, -103.625}, 2, 73, quake.Vec3{}, 1},
		{"city2", quake.Vec3{48.125, -682.875, -903.875}, quake.Vec3{-31.1, -676, -904}, quake.Vec3{-36, -676, -903.875}, quake.Vec3{468.125, -144, -863.875}, 2, 101, quake.Vec3{}, 0},
		{"waste3", quake.Vec3{-158.375, -2331.25, 100.125}, quake.Vec3{-160.4, -2358.078, 100}, quake.Vec3{-160.4, -2358.078, -137.1}, quake.Vec3{-392, -2792, 212.125}, 7, 6, quake.Vec3{}, 1},
		{"command", quake.Vec3{-849, 214.125, 24.125}, quake.Vec3{-855.1, 21, 24}, quake.Vec3{-860, 21, 24.125}, quake.Vec3{0, 1632, 280.125}, 2, 60, quake.Vec3{0, 0, -64.875}, 1},
	} {
		t.Run(tc.level, func(t *testing.T) {
			g, n := loadMatrixLevel(t, tc.level)
			s := quake.Snapshot{Map: tc.level, Self: tc.from, Frame: 50, Health: 80, PMStateKnown: true, PMFlags: 4, OnGround: true, Gravity: 800, Movers: []quake.Mover{{ID: 107, Model: tc.model, SolidKnown: true, Solid: 31, Origin: tc.offset}}}
			p := &Planner{Campaign: true, Nav: n, goalPoint: tc.goal, World: World{Map: s.Map, Goal: "reach_level_exit", Geometry: g, Route: []quake.Waypoint{{Kind: tc.kind, Position: tc.first}, {Kind: tc.kind, Position: tc.second}}}}
			c := Client{planner: p}
			f := CampaignProgressFrame{Snapshot: s, Command: quake.UserCmd{Msec: 100, Yaw: -8632}}
			k := travelKey{level: tc.level, health: s.Health}
			if tc.model == 73 || tc.model == 6 {
				gone := s
				gone.Movers = nil
				if hits := p.findFloorWalk(gone, f.Command); len(hits) != 0 {
					t.Fatal("missing deck", hits)
				}
			}
			if _, ok := c.walkForecastPath(f, k, true); !ok {
				t.Fatal("no path")
			}
			old := c.floorPath
			if _, ok := c.walkForecastPath(f, k, false); ok || c.floorPath != nil {
				t.Fatal("kept path on repeated frame")
			}
			c.floorPath = old
			moved := k
			moved.health--
			if _, ok := c.walkForecastPath(f, moved, false); ok || c.floorPath != nil {
				t.Fatal("ignored damage")
			}
			f.Command.Buttons = 1
			if _, ok := c.walkForecastPath(f, k, true); ok {
				t.Fatal("overrode firing")
			}
			f.Command.Buttons = 0
			for i := 0; i < 10; i++ {
				move, ok := c.walkForecastPath(f, k, i == 0)
				if !ok || move.Yaw != f.Command.Yaw || p.World.Command.MoveSource != "campaign_forecast_walk" {
					t.Fatal("stopped", i, f.Self)
				}
				predicted, reason := g.ForecastDryMove(nil, f.Snapshot, move)
				if reason != "" || predicted.Position != *p.World.Command.MovePoint {
					t.Fatal(reason)
				}
				f.Self, f.SelfVelocity = predicted.Position, predicted.Velocity
				f.Frame++
				if c.floorPath == nil {
					break
				}
			}
			if c.floorPath != nil || f.Self[tc.direction] >= s.Self[tc.direction]-48 || !p.staticCampaignFloor(f.Self, false) {
				t.Fatal(f.Self)
			}
		})
	}
}
