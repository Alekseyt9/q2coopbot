package bot

import (
	"os"
	"testing"

	"q2coopbot/internal/quake"
)

func TestCloseSpacingChoosesSupportedLaneAndPreservesAim(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(root + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	clear := true
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-400.125, -303.875, 24.125}, Frame: 3578, Health: 35, OnGround: true,
		Weapon: "Blaster", Enemies: []quake.Object{{ID: 410, Class: "monster_berserk", Origin: quake.Vec3{-396.625, -237.875, 24}, ClearShot: &clear}}}
	s.DeltaAngles[1] = 11448
	cmd := quake.UserCmd{Pitch: -2141, Yaw: 4651, Forward: -210, Side: 128, Buttons: 1, Msec: 100}
	p := &Planner{Nav: nav, World: World{Map: s.Map, Geometry: &g, Snapshot: s}}
	var h campaignSpacing
	next, ok := h.choose(p, s, cmd)
	if !ok || next.Pitch != cmd.Pitch || next.Yaw != cmd.Yaw || next.Buttons != cmd.Buttons || next.Up != 0 {
		t.Fatalf("no independent movement at dead end: %+v", next)
	}
	step := predictCombatGroundStep(s, next)
	if step == nil {
		t.Fatal("unpredictable movement")
	}
	end := s.Self
	end[0] += step.Displacement[0]
	end[1] += step.Displacement[1]
	if g.MotionPathHazard(s.Self, end, false) != "" || quake.Horizontal(end, s.Enemies[0].Origin) <= quake.Horizontal(s.Self, s.Enemies[0].Origin) {
		t.Fatalf("did not gain space on clear ground: %v", end)
	}
	clear = false
	if _, ok := h.choose(p, s, cmd); ok {
		t.Fatal("followed a hidden actor")
	}
	clear = true
	s.OnGround = false
	if _, ok := h.choose(p, s, cmd); ok {
		t.Fatal("changed airborne motion")
	}
	s.OnGround = true
	s.Enemies[0].Origin[1] += 400
	if _, ok := h.choose(p, s, cmd); ok {
		t.Fatal("replaced a distant engagement")
	}
}
