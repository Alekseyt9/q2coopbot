package bot

import (
	"q2coopbot/internal/quake"
	"testing"
)

func TestJail5SlopedBridgeExitRechecksPanel(t *testing.T) {
	g, n := loadMatrixLevel(t, "jail5")
	for _, tc := range []struct {
		at, goal quake.Vec3
		task     string
	}{
		{quake.Vec3{-420.5, 809.75, 32.125}, quake.Vec3{-160, 728, 88.125}, "recover_health"},
		{quake.Vec3{-491.5, 826.125, 39}, quake.Vec3{480, 3040, -123.875}, "reach_level_exit"},
	} {
		panel := quake.Mover{ID: 224, Model: 43, SolidKnown: true, Solid: 31, Origin: quake.Vec3{-450, 772, -24}}
		s := quake.Snapshot{Map: "jail5", Self: tc.at, Health: 8, OnGround: true, Frame: 4360, PMStateKnown: true, PMFlags: 4, Gravity: 800, Movers: []quake.Mover{panel}}
		p := Planner{Campaign: true, Nav: n, campaignDestination: "jail3", goalPoint: tc.goal, World: World{Geometry: g, Goal: tc.task, Snapshot: s}}
		cmd := quake.UserCmd{Msec: 100}
		path := p.findDeckExit(s, cmd)
		if path == nil || len(path.steps) == 0 {
			t.Fatal("missing slope route", tc.at)
		}
		dest := path.steps[len(path.steps)-1].at
		if dest[1] > 750 || !p.staticCampaignFloor(dest, false) {
			t.Fatal(dest)
		}
		s.Movers[0].Angles[0] = 10
		if _, _, ok := p.deckStep(s, cmd, path.steps[0].angle, panel); ok {
			t.Fatal("crossed moving bridge")
		}
	}
}

func TestJail1TurbineOccludedAtEdgeOfStand(t *testing.T) {
	g, n := loadMatrixLevel(t, "jail1")
	s := quake.Snapshot{Map: "jail1", Self: quake.Vec3{-1840.125, -1371, -87.875}, Health: 13, OnGround: true, Frame: 17596, Gravity: 800, PMStateKnown: true, PMFlags: 4, Weapon: "Blaster", Movers: []quake.Mover{{ID: 54, Model: 60, SolidKnown: true, Solid: 31}}}
	p := Planner{Campaign: true, Nav: n, World: World{Geometry: g, Goal: "reach_level_exit", Snapshot: s, Campaign: &CampaignDecision{State: "disable_jail1_turbine"}}}
	cmd := quake.UserCmd{Msec: 100, Buttons: 1}
	move, ok := p.jail1ObstacleShot(s, cmd)
	x, why := g.ForecastDryStep(s, move)
	if !ok || move.Buttons != 0 || why != "" || x.Self[0] >= s.Self[0]-5 || p.World.Command.MoveSource != "jail1_fuse_align" {
		t.Fatal(ok, x.Self, move, why)
	}
	if move, ok = p.jail1ObstacleShot(x, cmd); !ok || move.Buttons != 1 {
		t.Fatal("no clear line after realignment", move)
	}
}

func TestMine4ShortDropWithReducedReserve(t *testing.T) {
	g, n := loadMatrixLevel(t, "mine4")
	s := quake.Snapshot{Map: "mine4", Self: quake.Vec3{-536, -514, 392.125}, Health: 21, OnGround: true, Frame: 4599, Gravity: 800, PMStateKnown: true, PMFlags: 4}
	p := Planner{Campaign: true, Nav: n, goalPoint: mine4CavernLanding, World: World{Geometry: g, Goal: "reach_level_exit", Snapshot: s, Campaign: &CampaignDecision{State: mine4CavernDescentState}}}
	if !p.planMine4CavernDrop(s) || p.jump == nil || p.jump.expectedDamage > 5 {
		t.Fatal("missed shelf", p.jump)
	}
	p.jump = nil
	s.Health = 19
	p.World.Snapshot = s
	if p.planMine4CavernDrop(s) {
		t.Fatal("insufficient reserve")
	}
}
