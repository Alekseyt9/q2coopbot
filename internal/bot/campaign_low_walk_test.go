package bot

import (
	"q2coopbot/internal/quake"
	"testing"
)

func TestCampaignLowBridgeCrawlFromMine1(t *testing.T) {
	g, n := loadMatrixLevel(t, "mine1")
	s := quake.Snapshot{Map: "mine1", Self: quake.Vec3{-1775.875, -1551.75, 69.625}, Health: 45, OnGround: true, Frame: 2145, PMStateKnown: true, PMFlags: 4, Gravity: 800}
	p := &Planner{Campaign: true, Nav: n, goalPoint: quake.Vec3{-1928, -2592, 800.125}, World: World{Geometry: g, Goal: "reach_level_exit", Route: []quake.Waypoint{
		{Position: quake.Vec3{-1889.1, -1568, 66.19}, ToArea: 2841, Kind: 2},
		{Position: quake.Vec3{-1893.98, -1568, 66.76}, ToArea: 2841, Kind: 2},
	}}}
	cmd := quake.UserCmd{Msec: 100, Yaw: -32768}
	c := Client{planner: p}
	key := travelKey{level: s.Map, health: s.Health}
	at := s
	for i := 0; i < 20; i++ {
		f := CampaignProgressFrame{Snapshot: at, Command: cmd}
		move, ok := c.walkForecastPath(f, key, i == 0)
		if !ok || move.Up >= 0 || move.Yaw != cmd.Yaw || p.World.Command.MoveSource != "campaign_low_walk" {
			t.Fatal("failed to crawl", i, at.Self, move)
		}
		next, why := g.ForecastDryStep(at, move)
		if why != "" || next.Self != *p.World.Command.MovePoint {
			t.Fatal(why, next.Self)
		}
		at = next
		if c.floorPath == nil {
			break
		}
	}
	if !at.OnGround || !at.Ducked || n.ExactAreaFor(at.Self) != 2841 || !g.TracePlayer(at.Self, at.Self, false).StartSolid {
		t.Fatal("missed low passage", at.Self)
	}
	cmd.Buttons = 1
	if path := p.findLowWalk(s, cmd); path != nil {
		t.Fatal("overrode firing")
	}
	cmd.Buttons = 0
	p.World.Route = []quake.Waypoint{{Kind: 2, ToArea: 2835, Position: quake.Vec3{-1736, -1552, 76}}}
	if path := p.findLowWalk(s, cmd); path != nil {
		t.Fatal("crouched in open space")
	}
}

func TestCampaignLowSlopeLandsOnCool1Tread(t *testing.T) {
	g, n := loadMatrixLevel(t, "cool1")
	p := Planner{Campaign: true, Nav: n, goalPoint: quake.Vec3{-444, -1572, -719.875}, World: World{Geometry: g, Goal: "reach_level_exit", Route: []quake.Waypoint{
		{Position: quake.Vec3{-1451.58, -561.1, -234.84}, Kind: 2, ToArea: 2919},
		{Position: quake.Vec3{-1451.58, -566, -216}, Kind: 2, ToArea: 2919},
	}}}
	s := quake.Snapshot{Map: "cool1", Self: quake.Vec3{-1488.25, -560.25, -187.625}, Health: 99, Frame: 9635, PMStateKnown: true, Gravity: 800, PMFlags: 4, OnGround: true}
	cmd := quake.UserCmd{Msec: 100, Yaw: 25390}
	move, ok := p.tryDryLanding(s, cmd)
	if !ok || p.dryLanding == nil || p.dryLanding.target[0] < s.Self[0]+10 || p.dryLanding.target[2] >= s.Self[2] || move.Yaw != cmd.Yaw {
		t.Fatal("no descent", move, p.dryLanding)
	}
	if _, ok := p.forecastLanding(s, move, *p.dryLanding); !ok {
		t.Fatal("landing could not be repeated")
	}
}
