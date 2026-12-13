package bot

import (
	"q2coopbot/internal/quake"
	"testing"
)

func TestCool1ApproachesSteepRampToStepDown(t *testing.T) {
	g, n := loadMatrixLevel(t, "cool1")
	s := quake.Snapshot{Map: "cool1", OnGround: true, PMStateKnown: true, Gravity: 800, Health: 99, Self: quake.Vec3{-1462.875, -567.625, -212.875}}
	p := Planner{Nav: n, Campaign: true, World: World{Geometry: g, Route: []quake.Waypoint{
		{Kind: 7, ToArea: 1471, Position: quake.Vec3{-1493, -561, -184}}, {Kind: 7, ToArea: 1471, Position: quake.Vec3{-1513, -561, -189.09}}}}}
	move, ok := p.resumeFloorApproach(s, quake.UserCmd{Msec: 100})
	next, why := g.ForecastDryStep(s, move)
	if !ok || why != "" || !next.OnGround || next.Self[2] <= s.Self[2] || next.Self[0] >= s.Self[0] {
		t.Fatal(why, ok, next.Self)
	}
}

func TestVerifiedCampaignFloorApproaches(t *testing.T) {
	for _, tc := range []struct {
		level    string
		from, to quake.Vec3
		landing  quake.Vec3
	}{
		{"base3", quake.Vec3{1471.125, 1396.875, -804.75}, quake.Vec3{1441, 1371, -780}, quake.Vec3{1439, 1371, -840}},
		{"waste3", quake.Vec3{-853.125, -1064.375, -58.75}, quake.Vec3{-873, -1087, -40}, quake.Vec3{-873, -1089, -76}},
		{"jail3", quake.Vec3{-892.875, -942.375, 912.125}, quake.Vec3{-888, -1067.47, 840}, quake.Vec3{}},
		{"lab", quake.Vec3{-1890.875, 1516.75, -431.875}, quake.Vec3{-1857, 1515, -432}, quake.Vec3{-1857, 1515, -444}},
		{"waste2", quake.Vec3{-1757.875, 885.375, -463.875}, quake.Vec3{-1372, 877, -464}, quake.Vec3{-1372, 877, -476}},
		{"strike", quake.Vec3{-3321.875, 1416.875, 104.125}, quake.Vec3{-3312.9, 1408, 104}, quake.Vec3{}},
		{"jail1", quake.Vec3{-542.125, -1784.125, 88.125}, quake.Vec3{-576, -1782.9, 88}, quake.Vec3{}},
		{"strike", quake.Vec3{-3317.5, 1412.625, 104.125}, quake.Vec3{-3308, 1408, 88}, quake.Vec3{}},
		{"lab", quake.Vec3{-1872.125, 1515.375, -431.875}, quake.Vec3{-1857, 1515, -432}, quake.Vec3{-1857, 1515, -443.75}},
		{"waste3", quake.Vec3{-854.125, -1082.875, -57.625}, quake.Vec3{-873, -1087, -40}, quake.Vec3{-873, -1089, -76}},
		{"city2", quake.Vec3{53.75, -685.75, -903.875}, quake.Vec3{39, -681, -904}, quake.Vec3{}},
	} {
		t.Run(tc.level, func(t *testing.T) {
			g, n := loadMatrixLevel(t, tc.level)
			s := quake.Snapshot{Map: tc.level, Health: 100, Frame: 100, Self: tc.from, OnGround: true, Gravity: 800, PMStateKnown: true}
			// In the low passage under the gallery the standing hull intersects the ceiling.
			s.Ducked = tc.level == "lab"
			p := Planner{Campaign: true, Nav: n, World: World{Map: s.Map, Geometry: g, Goal: "reach_level_exit", Route: []quake.Waypoint{{Kind: 2, Position: tc.to, ToArea: 19}}}}
			cmd := quake.UserCmd{Msec: 100, Yaw: -2176}
			if tc.level == "city2" {
				p.World.Route[0].Kind = 7
				p.World.Route = append(p.World.Route, quake.Waypoint{Kind: 2, Position: quake.Vec3{-31, -676, -904}})
			}
			if tc.landing != (quake.Vec3{}) {
				p.World.Route[0].Kind = 7
				if _, ok := p.resumeFloorApproach(s, cmd); ok {
					t.Fatal("walk-off without approach pair")
				}
				p.World.Route = append(p.World.Route, quake.Waypoint{Kind: 7, Position: tc.landing, ToArea: 19})
				if _, ok := p.resumeSlopeWalk(s, cmd); !ok && tc.to[2] > tc.from[2] && quake.Horizontal(s.Self, tc.to) > 20 {
					t.Fatal("missing uphill approach")
				}
			}
			if tc.level == "jail1" {
				s.Movers = []quake.Mover{{ID: 20, Model: 65, SolidKnown: true, Solid: 31}}
				if _, ok := p.openDoorSill(s, cmd); ok {
					t.Fatal("approached unopened door")
				}
				s.Movers[0].Origin[2] = -122
				if _, ok := p.openDoorSill(s, cmd); !ok {
					t.Fatal("did not traverse open sill")
				}
			}
			wantUp := int16(0)
			if s.Ducked {
				wantUp = -200
			}
			if got, ok := p.resumeFloorApproach(s, cmd); !ok || got.Up != wantUp || got.Buttons != 0 || got.Yaw != cmd.Yaw || p.World.Command.MovePoint == nil || quake.Horizontal(tc.to, *p.World.Command.MovePoint) >= quake.Horizontal(tc.to, s.Self) {
				t.Fatal("no progress toward approach", got)
			}
			p.World.Route[0].Position[2] -= 360
			if _, ok := p.resumeFloorApproach(s, cmd); ok {
				t.Fatal("ordinary walking toward lower floor")
			}
		})
	}
}
