package bot

import (
	"q2coopbot/internal/quake"
	"testing"
)

func TestJail5StopsCombatDriftIntoRockSeam(t *testing.T) {
	g, n := loadMatrixLevel(t, "jail5")
	p := Planner{Campaign: true, Nav: n, World: World{Geometry: g}}
	s := quake.Snapshot{Map: "jail5", Self: quake.Vec3{1168.625, 2055, -215.875}, SelfVelocity: quake.Vec3{191.125, -44.25, 0}, Health: 47, OnGround: true, Gravity: 800, PMStateKnown: true, PMFlags: 4}
	s.DeltaAngles[1] = 9213
	cmd := quake.UserCmd{Msec: 100, Pitch: -290, Yaw: 11668, Buttons: 1}
	prev, _ := g.ForecastDryStep(s, cmd)
	if prev.OnGround {
		t.Fatal("lost unsupported fixture")
	}
	move := p.guardJail5RockEdge(s, cmd)
	next, why := g.ForecastDryStep(s, move)
	if why != "" || move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch || move.Buttons != cmd.Buttons || !next.OnGround || next.Self[0] >= s.Self[0] {
		t.Fatal(why, move, next.Self)
	}
	s.SelfVelocity = quake.Vec3{}
	if p.guardJail5RockEdge(s, cmd) != cmd {
		t.Fatal("interfered with stationary player")
	}
}

func TestMintroLavaBrakeAgainstResidualVelocity(t *testing.T) {
	g, n := loadMatrixLevel(t, "mintro")
	p := Planner{Campaign: true, Nav: n, World: World{Geometry: g, Campaign: &CampaignDecision{State: "approach_mintro_stairs"}}}
	s := quake.Snapshot{Map: "mintro", Frame: 36487, Self: quake.Vec3{-1026.375, -2083.125, 592.125}, SelfVelocity: quake.Vec3{-64.75, -140.125, 0}, Health: 100, OnGround: true, Gravity: 800}
	s.DeltaAngles[1] = -15119
	cmd := quake.UserCmd{Msec: 100, Pitch: -2838, Yaw: 19913, Buttons: 1}
	if preview := p.previewCampaignStop(s, cmd); !preview.hazardous || preview.supported {
		t.Fatal("missed recorded slip off dry ledge", preview)
	}
	got := p.guardMineApproachLava(s, cmd)
	if got == cmd || got.Buttons != cmd.Buttons || got.Pitch != cmd.Pitch || got.Yaw != cmd.Yaw || !p.previewCampaignStop(s, got).supported {
		t.Fatal("failed to countersteer", got)
	}
	if p.guardMineApproachLava(s, got) != got {
		t.Fatal("modified safe motion")
	}
	s.Map = "base1"
	if p.guardMineApproachLava(s, cmd) != cmd {
		t.Fatal("changed another map")
	}
}
func TestMintroOcclusionYieldsTravelToVisibleThreat(t *testing.T) {
	var gate campaignQuietTravel
	visible := false
	w := World{Snapshot: quake.Snapshot{Map: "mintro", Frame: 36401, Self: quake.Vec3{-1022, -2059, 592}, Health: 100, Enemies: []quake.Object{{Origin: quake.Vec3{-1498, -1759, 712}, ClearShot: &visible}}}, Goal: "reach_level_exit", Navigation: "ready", Campaign: &CampaignDecision{State: "approach_mintro_stairs"}}
	for i := 0; i <= 8; i++ {
		if gate.ready(w, 1) != (i == 8) {
			t.Fatal(i)
		}
		w.Snapshot.Frame++
	}
	visible = true
	if gate.ready(w, 1) {
		t.Fatal("ignored visible enemy")
	}
}
