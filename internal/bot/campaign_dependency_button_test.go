package bot

import (
	"testing"

	"q2coopbot/internal/quake"
)

func TestConfirmBunk1DoorPairUsesObservedLeaves(t *testing.T) {
	left := quake.Mover{Model: 125, Origin: quake.Vec3{-58, 0, 0}}
	right := quake.Mover{Model: 135, Origin: quake.Vec3{58, 0, 0}}
	p := &Planner{World: World{Geometry: &quake.MapInfo{Entities: []quake.MapEntity{
		{Model: 125, Class: "func_door", Wait: -1},
		{Model: 135, Class: "func_door", Wait: -1},
	}}}}
	d := &CampaignDependency{DoorModel: 135, Activation: quake.Activation{
		Trigger: quake.MapEntity{Class: "func_button", Model: 126},
	}}
	s := quake.Snapshot{Map: "bunk1", Movers: []quake.Mover{left}}
	if p.confirmBunk1DoorPair(s, d) || len(p.campaignOpenedDoors) != 0 {
		t.Fatal("one leaf alone confirmed the opening")
	}
	s.Movers = append(s.Movers, right)
	if !p.confirmBunk1DoorPair(s, d) || len(p.campaignOpenedDoors) != 2 {
		t.Fatal("both displaced leaves should be recorded")
	}
}

func TestBunk1ButtonRetainsDisabledTriggerInActivationChain(t *testing.T) {
	g := &quake.MapInfo{Entities: []quake.MapEntity{
		{Model: 124, Class: "func_door", TargetName: "t202"},
		{Model: 115, Class: "func_button", Target: "t200"},
		{Model: 7, Class: "trigger_multiple", SpawnFlags: 4, TargetName: "t200", Target: "t202"},
	}}
	a, ok := bunk1ButtonActivation(g, 124)
	if !ok || a.Trigger.Model != 115 || len(a.Chain) != 2 || a.Chain[1].Model != 7 {
		t.Fatalf("unexpected activation %+v, %t", a, ok)
	}
	g.Entities[2].Target = "other_door"
	if _, ok := bunk1ButtonActivation(g, 124); ok {
		t.Fatal("an unrelated trigger was accepted")
	}
}

func TestConfirmBunk1FloorTriggerDoorPairUsesBothParkedLeaves(t *testing.T) {
	p := &Planner{World: World{Geometry: &quake.MapInfo{Entities: []quake.MapEntity{
		{Model: 124, Class: "func_door", Wait: -1},
		{Model: 134, Class: "func_door", Wait: -1},
	}}}}
	d := &CampaignDependency{DoorModel: 124, Activation: quake.Activation{
		Trigger: quake.MapEntity{Class: "func_button", Model: 115},
	}}
	s := quake.Snapshot{Map: "bunk1", Movers: []quake.Mover{
		{Model: 124, Origin: quake.Vec3{0, -58, 0}},
		{Model: 134, Origin: quake.Vec3{0, 0, 0}},
	}}
	if p.confirmBunk1DoorPair(s, d) || len(p.campaignOpenedDoors) != 0 {
		t.Fatal("one parked leaf must not confirm the floor trigger")
	}
	s.Movers[1].Origin[1] = 58
	if !p.confirmBunk1DoorPair(s, d) || len(p.campaignOpenedDoors) != 2 {
		t.Fatal("both parked leaves should confirm the opening")
	}
}
