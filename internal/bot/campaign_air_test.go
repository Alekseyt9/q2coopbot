package bot

import (
	"testing"

	"q2coopbot/internal/quake"
)

func TestCampaignAirSwimContinuesPastVisibleTurn(t *testing.T) {
	g, n := loadMatrixLevel(t, "strike")
	p := Planner{Campaign: true, Nav: n, goalPoint: quake.Vec3{1000, -1088, -127.875}, World: World{Geometry: g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: "collect_airstrike_marker"}}}
	cmd := quake.UserCmd{Msec: 100, Pitch: -1225, Yaw: 22633, Buttons: 1}
	for _, at := range []quake.Vec3{
		{-2605.625, 802.875, -311}, {-2670.375, 462.375, -371.25},
		{-2445, -157.375, -354.25}, {-2316.875, -361.875, -430.125},
		{-2036.125, -448.625, -375}, {-2036.125, -448.625, -387},
	} {
		s := quake.Snapshot{Map: "strike", Self: at, Health: 33, Gravity: 800, Frame: 5, PMStateKnown: true}
		move := p.campaignBreathe(s, cmd)
		if move == cmd || move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch || p.World.Command.MoveSource != "campaign_swim_route" {
			t.Fatal(at, move)
		}
		point := *p.World.Command.MovePoint
		tr := g.TracePlayer(at, point, false)
		if !tr.Valid || tr.StartSolid || tr.Fraction < 1 || quake.Distance(point, p.goalPoint) >= quake.Distance(at, p.goalPoint)-180 {
			t.Fatal("no progress along river", at, point)
		}
		s.Frame++
		p.airRecovery.since = -50
		p.campaignBreathe(s, cmd)
		if at[1] > 800 && p.World.Command.MoveSource != "campaign_surface" {
			t.Fatal("swim preempted air recovery")
		}
		p.airRecovery = campaignAirRecovery{}
	}
}

func TestCampaignAirAfterRespawnWithMarker(t *testing.T) {
	g, n := loadMatrixLevel(t, "strike")
	p := Planner{Campaign: true, Nav: n, CampaignRoute: []string{"strike", "city1"}, World: World{Geometry: g, Goal: "reach_level_exit"}}
	s := quake.Snapshot{Map: "strike", Self: quake.Vec3{-2680.875, 460.375, -327}, Health: 100, Frame: 13070, PMStateKnown: true, Gravity: 800, InventoryKnown: true, Inventory: []quake.InventoryItem{{Name: "Airstrike Marker", Count: 1}}}
	goal, ok := p.campaignGoal(s)
	if !ok || goal != strikeMarkerSocket {
		t.Fatal(goal)
	}
	p.goalPoint = goal
	cmd := quake.UserCmd{Msec: 100, Buttons: 1, Yaw: 8733}
	if got := p.campaignBreathe(s, cmd); got == cmd || got.Buttons != cmd.Buttons || got.Yaw != cmd.Yaw || p.World.Command.MoveSource != "campaign_swim_route" {
		t.Fatal("stopped with marker", got)
	}
	s.Inventory = nil
	s.Health = -9
	if at, _ := p.campaignGoal(s); at == strikeExitPanel {
		t.Fatal("death counted as installation")
	}
}

func TestCampaignAirRecoveryUsesEyeAndRechecksCeiling(t *testing.T) {
	g, n := loadMatrixLevel(t, "strike")
	p := Planner{Campaign: true, Nav: n, goalPoint: quake.Vec3{1000, -1088, -127.875}, World: World{Geometry: g, Goal: "reach_level_exit"}}
	s := quake.Snapshot{Map: "strike", Health: 96, Frame: 100, PMStateKnown: true, Gravity: 800, Self: quake.Vec3{-2619.875, 721, -323.75}}
	cmd := quake.UserCmd{Msec: 100, Forward: 265, Yaw: -8254, Pitch: 1200, Buttons: 1}
	for i := 0; i < 45; i++ {
		if got := p.campaignBreathe(s, cmd); got != cmd {
			t.Fatalf("short dive interrupted %d", i)
		}
		s.Frame++
	}
	move := p.campaignBreathe(s, cmd)
	if move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch || move.Buttons != cmd.Buttons || move.Up <= 0 || move.Forward != 0 || p.World.Command.MoveSource != "campaign_surface" {
		t.Fatal(move)
	}
	s.Self = *p.World.Command.MovePoint
	s.Frame++
	if p.campaignBreathe(s, cmd) != cmd || p.airRecovery.since != 0 {
		t.Fatal("did not return to previous objective in air")
	}
	s.Self = quake.Vec3{-2414, -283.75, -387.25}
	s.Frame++
	p.airRecovery = campaignAirRecovery{since: s.Frame - 64, last: s.Frame - 1, opening: quake.Vec3{-2619, 721, -287}}
	move = p.campaignBreathe(s, cmd)
	up := p.airRecovery.opening
	if move == cmd || move.Yaw != cmd.Yaw || move.Buttons != cmd.Buttons || quake.Horizontal(up, s.Self) < 1 {
		t.Fatal("no detour around ceiling", up)
	}
	at := up
	at[2] = s.Self[2]
	for _, path := range [][2]quake.Vec3{{s.Self, at}, {at, up}} {
		tr := g.TracePlayer(path[0], path[1], false)
		if !tr.Valid || tr.StartSolid || tr.Fraction < 1 {
			t.Fatal("obstructed air pocket", path)
		}
	}
	s.Frame += 11
	if p.campaignBreathe(s, cmd) != cmd || p.airRecovery.since != s.Frame {
		t.Fatal("stale time after gap")
	}
	s.Health = 0
	if p.campaignBreathe(s, cmd) != cmd || p.airRecovery.since != 0 {
		t.Fatal("kept subgoal after death")
	}
}
