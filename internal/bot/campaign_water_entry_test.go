package bot

import (
	"q2coopbot/internal/quake"
	"testing"
)

func TestEntryRequiresSwimReachAndVerifiedWater(t *testing.T) {
	for _, tc := range []struct {
		level                  string
		from, lip, water, goal quake.Vec3
		area, next             int
	}{
		{"jail1", quake.Vec3{-405.125, -1905.75, -95.875}, quake.Vec3{-408, -1910, -96}, quake.Vec3{-408.44, -1911.95, -236.51}, quake.Vec3{-2156, 380, -95.875}, 2511, 2864},
		{"strike", quake.Vec3{-2617.125, 1076.625, 20.125}, quake.Vec3{-2616.53, 1065, 20}, quake.Vec3{-2616.53, 1065, -471.65}, quake.Vec3{1000, -1088, -127.875}, 2556, 2528},
	} {
		t.Run(tc.level, func(t *testing.T) {
			g, n := loadMatrixLevel(t, tc.level)
			p := Planner{Campaign: true, Nav: n, goalPoint: tc.goal, World: World{Map: tc.level, Goal: "reach_level_exit", Geometry: g, Route: []quake.Waypoint{{Kind: 7, Position: tc.lip, ToArea: tc.area}, {Kind: 7, Position: tc.water, ToArea: tc.area}, {Kind: 8, ToArea: tc.next}}}}
			s := quake.Snapshot{Map: tc.level, Self: tc.from, Health: 63, Gravity: 800, PMStateKnown: true, PMFlags: 4, OnGround: true}
			cmd := quake.UserCmd{Msec: 100, Yaw: 459}
			move, ok := p.tryWaterEntry(s, cmd)
			if !ok || move.Yaw != cmd.Yaw || p.World.Command.MovePoint == nil {
				t.Fatal("missed entry")
			}
			pt := *p.World.Command.MovePoint
			if x, k := g.StaticPointContents(pt); !k || x&56 != 32 || g.PlayerTouchesHazard(pt) {
				t.Fatal("bad water", pt, x)
			}
			p.World.Route[2].Kind = 2
			if _, ok := p.tryWaterEntry(s, cmd); ok {
				t.Fatal("no swim edge")
			}
			p.World.Route[2].Kind = 8
			p.World.Route[1].Position = tc.from
			if _, ok := p.tryWaterEntry(s, cmd); ok {
				t.Fatal("dry landing")
			}
		})
	}
}

func TestBunk1TrenchLipFindsLowerEntrance(t *testing.T) {
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, n := loadMatrixLevel(t, "bunk1")
	removeBunk1BlockedWallReaches(n, g)
	p := Planner{Campaign: true, Nav: n, campaignDestination: "ware1", World: World{Geometry: g, Goal: "reach_level_exit"}}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-1952.75, 1040.5, -39.875}, OnGround: true, Health: 58}
	point, ok := p.bunk1CrateRoomGoal(s)
	if !ok || point != (quake.Vec3{-2144, 1430, -103.875}) || p.bunk1CrateRoomReached || p.bunk1ForcefieldCrossed {
		t.Fatal(point, ok)
	}
	s.OnGround = false
	if _, ok := p.bunk1CrateRoomGoal(s); ok {
		t.Fatal("inferred contact in midair")
	}
	s.OnGround = true
	s.Self = quake.Vec3{-1941.5, 1082.875, -39.875}
	p.bunk1CrateLaneReached = true
	if at, _ := p.bunk1CrateRoomGoal(s); at == point {
		t.Fatal("standing hull intersects the overhang")
	}
	s.Ducked = true
	if at, ok := p.bunk1CrateRoomGoal(s); !ok || at != point {
		t.Fatal("missed east trench edge", at, ok)
	}
}
