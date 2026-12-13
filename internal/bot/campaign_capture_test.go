package bot

import (
	"encoding/json"
	"math"
	"testing"

	"q2coopbot/internal/quake"
)

func TestCheckpointWindowRejectsEarlyVisitFlightAndWrongRegion(t *testing.T) {
	route := []string{"base1", "base2", "base3", "base2", "bunk1"}
	center := quake.Vec3{100, 30, 40}
	w := &CampaignCaptureWindow{RouteIndex: 3, MinFrame: 30, Center: &center, Radius: 20}
	if err := w.validate(route, "base2"); err != nil {
		t.Fatal(err)
	}
	p := &Planner{campaignMap: "base2", campaignRouteIndex: 1}
	p.World.Snapshot = quake.Snapshot{Map: "base2", Frame: 40, Health: 100, OnGround: true, Self: center}
	c := &Client{planner: p, testHoldPositionMap: "base2", testCampaignCaptureWindow: w}
	if c.shouldHoldOnMap() {
		t.Fatal("captured outbound visit")
	}
	p.campaignRouteIndex = 3
	if !c.shouldHoldOnMap() {
		t.Fatal("missed intended return")
	}
	s := &p.World.Snapshot
	for _, mutate := range []func(*quake.Snapshot){
		func(s *quake.Snapshot) { s.Frame = 29 },
		func(s *quake.Snapshot) { s.Health = 0 },
		func(s *quake.Snapshot) { s.OnGround = false },
		func(s *quake.Snapshot) { s.Self[2] += 21 },
		func(s *quake.Snapshot) { s.Map = "base3" },
	} {
		saved := *s
		mutate(s)
		if c.shouldHoldOnMap() {
			t.Fatal("unsafe hold")
		}
		*s = saved
	}
	for _, bad := range []CampaignCaptureWindow{
		{RouteIndex: -1}, {RouteIndex: 4}, {RouteIndex: 3, Radius: 10}, {RouteIndex: 3, Center: &center},
		{RouteIndex: 3, Center: &center, Radius: math.NaN()}, {RouteIndex: 3, Milestone: "bunk1_bridge"},
	} {
		if bad.validate(route, "base2") == nil {
			t.Fatal("accepted invalid window", bad)
		}
	}
}

func TestWarehouseMilestonesFollowObjectiveProgress(t *testing.T) {
	p := &Planner{campaignMap: "ware1"}
	p.World.Snapshot = quake.Snapshot{Map: "ware1", Health: 10, OnGround: true}
	w := &CampaignCaptureWindow{}
	c := &Client{planner: p, testHoldPositionMap: "ware1", testCampaignCaptureWindow: w}
	for _, step := range []struct {
		name string
		flag *bool
	}{
		{"ware1_train", &p.ware1Cubes.floorDoorActivated},
		{"ware1_third_cube", &p.ware1Cubes.thirdCubePicked},
		{"ware1_hoist", &p.ware1Cubes.storageHoistsStarted},
	} {
		w.Milestone = step.name
		if w.validate([]string{"ware1", "bunk1"}, "ware1") != nil || w.validate([]string{"ware1", "ware2"}, "ware1") == nil || c.shouldHoldOnMap() {
			t.Fatal("premature milestone or wrong destination", step.name)
		}
		*step.flag = true
		if !c.shouldHoldOnMap() {
			t.Fatal("missed", step.name)
		}
	}
	p.ware1Cubes.storageHoistExited = true
	if c.shouldHoldOnMap() {
		t.Fatal("hoist already completed")
	}
}

func TestWarehouseCheckpointPreservesObjectivesWithoutTransientMotion(t *testing.T) {
	p := &Planner{campaignDestination: "bunk1", ware1Cubes: ware1CubeProgress{cubeCount: 1, fusePicked: true, floorDoorActivated: true,
		cubeContactKnown: true, cubeContactFrame: 880, cargoTrainKnown: true, cargoTrainSeenAt: 890}}
	state := p.captureTraversal("ware1")
	if err := state.validate("ware1", "bunk1"); err != nil {
		t.Fatal(err)
	}
	q := &Planner{}
	q.restoreTraversal(state, quake.Snapshot{Map: "ware1"})
	if q.ware1Cubes.cubeCount != 1 || !q.ware1Cubes.fusePicked || !q.ware1Cubes.floorDoorActivated ||
		q.ware1Cubes.cargoTrainKnown || q.ware1Cubes.cubeContactKnown {
		t.Fatalf("bad warehouse state %+v", q.ware1Cubes)
	}
	p.campaignDestination = "jail1"
	p.ware2Power = ware2PowerProgress{cubes: 2, powered: true}
	state = p.captureTraversal("ware2")
	if err := state.validate("ware2", "jail1"); err != nil {
		t.Fatal(err)
	}
	q.restoreTraversal(state, quake.Snapshot{Map: "ware2"})
	if q.ware2Power != p.ware2Power {
		t.Fatal(q.ware2Power)
	}
	state.Ware2.Cubes = -1
	if state.validate("ware2", "jail1") == nil {
		t.Fatal("negative cube count accepted")
	}
}

func TestCheckpointTraversalRoundTripAndDoorEvidence(t *testing.T) {
	route := []string{"base2", "bunk1", "ware1"}
	geo := &quake.MapInfo{Entities: []quake.MapEntity{
		{Class: "func_door", Model: 20, Wait: -1}, {Class: "func_door", Model: 21, Wait: -1},
		{Class: "func_door", Model: 22, Wait: 4},
	}}
	s := quake.Snapshot{Map: "bunk1", Frame: 2100, Health: 60, OnGround: true}
	p := &Planner{Campaign: true, CampaignRoute: route, campaignRouteIndex: 1, campaignMap: s.Map, campaignDestination: "ware1",
		bunk1DescentLanded: true, bunk1LavaBridgeCrossed: true, bunk1CrateRoomReached: true, bunk1CrateLiftOpened: true,
		World: World{Map: s.Map, Geometry: geo, Snapshot: s, Goal: "reach_level_exit"}}
	w := &CampaignCaptureWindow{RouteIndex: 1, Milestone: "bunk1_bridge"}
	c := &Client{planner: p, testHoldPositionMap: "bunk1", testCampaignCaptureWindow: w}
	if err := w.validate(route, "bunk1"); err != nil || !c.shouldHoldOnMap() {
		t.Fatal("missed bridge", err)
	}
	for _, model := range []int{20, 21, 22} {
		p.rememberCampaignDoor(quake.Mover{Model: model, ID: model + 100, Origin: quake.Vec3{8, 0, 0}})
	}
	state, err := p.CaptureCheckpoint()
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	var decoded PlannerCheckpoint
	if err = json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	s.Frame = 1
	s.Movers = []quake.Mover{{ID: 121, Model: 21}}
	q := &Planner{Campaign: true, CampaignRoute: route, World: World{Map: s.Map, Geometry: geo}}
	if err = q.RestoreCheckpoint(decoded, s, ""); err != nil {
		t.Fatal(err)
	}
	if !q.bunk1DescentLanded || !q.bunk1LavaBridgeCrossed || !q.bunk1CrateLiftOpened || q.bunk1PoolButtonPressed ||
		len(q.campaignOpenedDoors) != 1 || q.campaignOpenedDoors[20].ID != 120 {
		t.Fatal("traversal lost or stale doors restored", q.campaignOpenedDoors)
	}
	q.bunk1PoolButtonPressed = true
	c.planner = q
	if c.shouldHoldOnMap() {
		t.Fatal("captured after button")
	}
	if len(p.campaignOpenedDoors) != 2 || p.bunk1PoolButtonPressed {
		t.Fatal("source mutated")
	}
	tr := decoded.Campaign.Traversal
	if tr.validate("base2", "ware1") == nil || tr.validate("bunk1", "ware2") == nil {
		t.Fatal("wrong route accepted")
	}
	tr.Doors = append(tr.Doors, tr.Doors[0])
	if decoded.validate(s.Map) == nil {
		t.Fatal("duplicate door accepted")
	}
}
