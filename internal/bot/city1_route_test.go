package bot

import (
	"os"
	"testing"

	"q2coopbot/internal/quake"
)

func TestCity1RejoinsStreetFromSouthWall(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/maps/city1.aas"); os.IsNotExist(err) {
		t.Skip("requires city1 BSP/AAS")
	}
	g, err := quake.LoadMap(assets, "city1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(assets + "/maps/city1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "city1", Self: quake.Vec3{-524.875, -2748.375, 328.125},
		Health: 78, OnGround: true, Ducked: true}
	p := Planner{Nav: nav, hasGoal: true, campaignDestination: "city2",
		goalPoint: quake.Vec3{-2012, 180, 88.125}, World: World{Geometry: &g, Goal: "reach_level_exit"}}
	cmd := quake.UserCmd{Msec: 100, Buttons: 1}
	move, ok := p.city1RejoinStreet(s, cmd, true)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[1] <= 0 || move.Up >= 0 || move.Yaw != cmd.Yaw || move.Buttons != cmd.Buttons {
		t.Fatalf("expected a supported crouched step away from the wall preserving the shot, got %+v and %t", move, ok)
	}
	s.Self, s.Ducked, s.Gravity = quake.Vec3{-1033, -1840.125, 84.125}, false, 800
	s.Movers = []quake.Mover{
		{Model: 83, Solid: 31, SolidKnown: true, Origin: quake.Vec3{-964, -1840, 72}, Angles: quake.Vec3{0, 0, 90}},
		{Model: 50, Solid: 31, SolidKnown: true, Origin: quake.Vec3{-964, -2000, 72}, Angles: quake.Vec3{0, 0, 270}},
	}
	p.World.Snapshot = s
	move, ok = p.city1LeaveTrapLedge(s, cmd)
	if !ok || move.Forward >= 0 || move.Buttons != cmd.Buttons {
		t.Fatalf("expected a westward step along the north shelf, got %+v and %t", move, ok)
	}
	s.Self = quake.Vec3{-1154, -1844, 84.125}
	p.World.Snapshot = s
	if move, ok := p.city1LeaveTrapLedge(s, cmd); !ok || p.jump == nil || p.jump.landing[0] > -1232 {
		t.Fatalf("expected a checked hop off the shelf, got %+v and %t", move, ok)
	}
}
