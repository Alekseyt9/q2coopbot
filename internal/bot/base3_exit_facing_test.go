package bot

import (
	"testing"

	"q2coopbot/internal/quake"
)

func TestBase3ExitFacingAtStoppedContact(t *testing.T) {
	p := &Planner{World: World{
		Goal:    "reach_level_exit",
		Command: CommandDecision{LimitReason: "at_waypoint"},
		Snapshot: quake.Snapshot{
			Map: "base3", Health: 54, OnGround: true,
			Self: quake.Vec3{2511.875, 878.375, -303.875}, DeltaAngles: [3]int16{0, -32768, 0},
		},
		Campaign: &CampaignDecision{State: "approach_exit", Exit: &quake.MapExit{
			Destination: "base2$base3b", Model: 35,
			Min: quake.Vec3{2512, 816, -336}, Max: quake.Vec3{2520, 968, -272},
		}},
		Geometry: &quake.MapInfo{Entities: []quake.MapEntity{
			{Class: "trigger_multiple", Model: 35, Angles: quake.Vec3{0, 360, 0}},
		}},
	}}
	stopped := quake.UserCmd{Yaw: -7249, Msec: 100, Light: 23}
	want := stopped
	want.Yaw = -32768
	if got, ok := p.faceBase3Exit(stopped); got != want || !ok {
		t.Fatalf("got %+v, %v, want %+v, true", got, ok, want)
	}
	for _, cmd := range []quake.UserCmd{want, {Yaw: stopped.Yaw, Forward: 100}, {Yaw: stopped.Yaw, Buttons: 1}} {
		if got, ok := p.faceBase3Exit(cmd); got != cmd || ok {
			t.Fatalf("changed command %+v to %+v", cmd, got)
		}
	}
	p.World.Snapshot.Self[0] = 2480
	if got, ok := p.faceBase3Exit(stopped); got != stopped || ok {
		t.Fatalf("turned before reaching the trigger: %+v", got)
	}
}
