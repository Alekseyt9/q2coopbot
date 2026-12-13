package bot

import (
	"q2coopbot/internal/quake"
	"testing"
)

func TestStrikeShoreRetainsAimAndReachesConnectedDryBank(t *testing.T) {
	g, n := loadMatrixLevel(t, "strike")
	p := Planner{Campaign: true, Nav: n, goalPoint: quake.Vec3{2224, 1040, -615.875}, World: World{Geometry: g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: "place_airstrike_marker"}}}
	for _, tc := range []struct {
		at, vel    quake.Vec3
		yaw, pitch int16
	}{
		{quake.Vec3{591, -948.875, -259.125}, quake.Vec3{18.5, -.375, 26.375}, -6329, 1027},
		{quake.Vec3{593.875, -948.875, -277.625}, quake.Vec3{14.375, -.25, -129.75}, -1810, 55},
	} {
		s := quake.Snapshot{Map: "strike", Self: tc.at, SelfVelocity: tc.vel, Health: 100, Frame: 33330, PMStateKnown: true, Gravity: 800, DeltaAngles: [3]int16{0, 15415, 0}}
		cmd := quake.UserCmd{Pitch: tc.pitch, Yaw: tc.yaw, Buttons: 1, Msec: 100}
		for i := 0; i < 12; i++ {
			p.World.Command = CommandDecision{}
			move := p.campaignBreathe(s, cmd)
			if move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch || p.World.Command.MoveSource != "campaign_swim_shore" {
				t.Fatalf("step %d at %v: no supported exit, move %+v source %s", i, s.Self, move, p.World.Command.MoveSource)
			}
			next, why := g.ForecastPlayerStep(s, move)
			if why != "" {
				t.Fatal(why)
			}
			s = next
			foot := s.Self
			foot[2] -= 23
			if c, ok := g.StaticPointContents(foot); ok && c&57 == 0 && s.OnGround {
				break
			}
		}
		if !s.OnGround || s.Self[0] < 650 || n.ExactAreaFor(s.Self) < 1 {
			t.Fatal("did not land", s.Self)
		}
		if _, ok := n.Route(s.Self, p.goalPoint); !ok {
			t.Fatal("detached from marker route")
		}
	}
}

func TestStrikeStopsCombatBackpedalIntoCommand(t *testing.T) {
	g, _ := loadMatrixLevel(t, "strike")
	s := quake.Snapshot{Map: "strike", Self: quake.Vec3{-3823.375, 1419.875, 152.125}, SelfVelocity: quake.Vec3{-300.375, -9, 0}, Health: 94, PMStateKnown: true, PMFlags: 4, Gravity: 800, OnGround: true, DeltaAngles: [3]int16{0, 4040, 0}}
	p := Planner{Campaign: true, World: World{Geometry: g, Campaign: &CampaignDecision{State: "collect_airstrike_marker"}}}
	for _, x := range g.Exits() {
		if x.Model == 4 {
			p.World.Campaign.Exit = &x
		}
	}
	cmd := quake.UserCmd{Msec: 100, Pitch: -1747, Yaw: 6761, Forward: -180, Side: -57, Up: -400, Buttons: 1}
	move := p.guardUnfinishedReturn(s, cmd)
	next, why := g.ForecastDryStep(s, move)
	if why != "" || next.Self[0] < s.Self[0] || move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch || p.World.Command.MoveSource != "campaign_avoid_early_exit" {
		t.Fatal(next.Self, move, why)
	}
	p.World.Campaign.Exit = &quake.MapExit{Model: 34, Destination: "command$exit"}
	if move = p.guardUnfinishedReturn(s, cmd); move != cmd {
		t.Fatal("blocked requested exit")
	}
}
