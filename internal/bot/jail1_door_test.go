package bot

import (
	"os"
	"testing"

	"q2coopbot/internal/quake"
)

func TestJail1CrouchesOverLoweredEntryDoor(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/jail1.aas"); os.IsNotExist(err) {
		t.Skip("requires jail1 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "jail1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "jail1", Self: quake.Vec3{-321.875, -3180.125, 88.125},
		Health: 68, Gravity: 800, OnGround: true,
		Movers: []quake.Mover{{Model: 50, Origin: quake.Vec3{0, 0, -122}, Solid: 31, SolidKnown: true}}}
	p := &Planner{campaignDestination: "jail2", World: World{Geometry: &g, Goal: "reach_level_exit"}}
	cmd := quake.UserCmd{Msec: 100}
	move, ok := p.jail1StepOverEntryDoor(s, cmd)
	if !ok || move.Up >= 0 || move.Forward >= 0 || move.Side != 0 {
		t.Fatalf("want a crouched move west from the south approach, got %+v %t", move, ok)
	}
	s.Self = quake.Vec3{-350, -3164.125, 88.125}
	move, ok = p.jail1StepOverEntryDoor(s, cmd)
	if !ok || move.Up >= 0 || !p.ware1StepUpClear(s, move) {
		t.Fatalf("want a supported crouched step over door 50, got %+v %t", move, ok)
	}
	s.Movers[0].Origin[2] = -115
	if _, ok := p.jail1StepOverEntryDoor(s, cmd); ok {
		t.Fatal("attempted to cross before the door reached its lower stop")
	}
	s.Movers[0].Origin[2] = -122
	visible := true
	s.Enemies = []quake.Object{{Origin: quake.Vec3{-340, -2960, 88}, ClearShot: &visible}}
	if _, ok := p.jail1StepOverEntryDoor(s, cmd); ok {
		t.Fatal("started the crossing during visible combat")
	}
	s.Self = quake.Vec3{-397.25, -3136.25, 94.125}
	p.World.Goal = "recover_health"
	cmd.Buttons, cmd.Pitch, cmd.Yaw = 1, 1258, -7747
	move, ok = p.jail1StepOverEntryDoor(s, cmd)
	if !ok || move.Up >= 0 || move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch {
		t.Fatalf("want to finish crossing while preserving combat aim and fire, got %+v %t", move, ok)
	}
}
