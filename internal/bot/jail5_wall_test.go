package bot

import (
	"q2coopbot/internal/quake"
	"testing"
)

func TestJail5WallUsesReachableLowSwitch(t *testing.T) {
	g, n := loadMatrixLevel(t, "jail5")
	p := Planner{Campaign: true, Nav: n, campaignDestination: "jail3", World: World{Geometry: g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: "open_jail5_key_corridor"}}}
	wall := quake.Mover{ID: 346, Model: 38, SolidKnown: true, Solid: 31}
	button := quake.Mover{ID: 50, Model: 1, SolidKnown: true, Solid: 31}
	s := quake.Snapshot{Map: "jail5", Self: quake.Vec3{1276.25, 2825.875, -211.875}, Health: 100, Frame: 16123, OnGround: true, PMStateKnown: true, Gravity: 800, PMFlags: 4}
	if p.jail5NeedsWallButton(s) {
		t.Fatal("unobserved wall")
	}
	s.Movers = []quake.Mover{wall, button}
	if !p.jail5NeedsWallButton(s) {
		t.Fatal("did not link wall to low switch")
	}
	r, ok := n.Route(s.Self, jail5WallStand)
	if !ok || len(r) < 4 || r[0].Position[1] >= s.Self[1] || !g.MoverHullClear(wall, s.Self, r[0].Position) {
		t.Fatal("route still heads through wall", r)
	}
	s.Movers = []quake.Mover{button}
	if !p.jail5NeedsWallButton(s) {
		t.Fatal("lost switch between rooms")
	}
	cp := p.captureTraversal("jail5")
	if cp == nil || !cp.Jail5WallPending {
		t.Fatal(cp)
	}
	s.Self = jail5WallStand
	p.World.Snapshot = s
	cmd := quake.UserCmd{Msec: 100, Yaw: 10402, Pitch: 3100, Buttons: 1}
	move := p.jail5EntryDoorStep(s, cmd)
	q, why := g.ForecastDryStep(s, move)
	if why != "" || move.Yaw != cmd.Yaw || move.Buttons != cmd.Buttons || q.Self[1] < 3082 || p.World.Command.MoveSource != "jail5_corridor_switch" {
		t.Fatal("no verified contact", move, q.Self, why, p.World.Command.MoveSource)
	}
	s.Movers[0].Origin[1] = 2
	if p.jail5NeedsWallButton(s) || p.jail5EntryDoorStep(s, cmd) != cmd {
		t.Fatal("pressing after activation")
	}
}
