package bot

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"q2coopbot/internal/quake"
)

func TestCampaignMatrixRouteAndNativeStartSpots(t *testing.T) {
	var p struct {
		Route      []string
		StartSpots []string          `json:"start_spots"`
		Env        map[string]string `json:"environment"`
	}
	raw, err := os.ReadFile("../../scripts/campaign_profile.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(raw, &p); err != nil {
		t.Fatal(err)
	}
	if err := validateCampaignRoute(p.Route); err != nil || len(p.Route) < 2 || len(p.Route) != len(p.StartSpots) || p.Route[0] != "base1" || p.Route[len(p.Route)-1] != "boss2" {
		t.Fatal("invalid route or named starts", err)
	}
	// Native base2 runs take the suspended exit. The other entrance
	// starts behind the lock, without the blue key in a fresh trial.
	if len(p.Route) < 3 || p.Route[2] != "base3" || p.StartSpots[2] != "base2a" {
		t.Fatal("base3 diagnostic start differs from the native fall exit")
	}
	for k := range p.Env {
		if !strings.HasPrefix(k, "Q2_") {
			t.Fatal("unexpected environment variable", k)
		}
	}
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires local campaign assets")
	}
	var previous quake.MapInfo
	for i, name := range p.Route {
		g, err := quake.LoadMap(root, name)
		if err != nil {
			t.Fatal(name, err)
		}
		found := false
		for _, e := range g.Entities {
			if e.Class == "info_player_start" && e.TargetName == p.StartSpots[i] {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("visit %d has no native %s$%s start", i, name, p.StartSpots[i])
		}
		if i > 0 {
			// Different entrances on the same pair of maps lead to
			// disconnected floors. Verify the selected changelevel,
			// not just the existence of some transition from this map.
			planner := Planner{Campaign: true, CampaignRoute: p.Route, campaignRouteIndex: i - 1}
			if wanted := planner.drillingAreaExitModel(p.Route[i-1], name); wanted != 0 {
				valid := false
				for _, x := range previous.Exits() {
					dst, spot, _ := strings.Cut(x.Destination, "$")
					if x.Model == wanted && dst == name && spot == p.StartSpots[i] {
						valid = true
						break
					}
				}
				if !valid {
					t.Fatalf("visit %d mismatches selected mining exit %d: %s$%s", i, wanted, name, p.StartSpots[i])
				}
			}
			found = false
			for _, e := range previous.Entities {
				dst, _ := campaignExitDestination(e.Map)
				_, spot, _ := strings.Cut(e.Map, "$")
				if (e.Class == "target_changelevel" || e.Class == "trigger_changelevel") && dst == name && spot == p.StartSpots[i] {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("visit %d has no transition from %s to %s$%s", i, p.Route[i-1], name, p.StartSpots[i])
			}
		}
		previous = g
	}
}

func TestWarehouseLiftRecallRequiresStoppedToggle(t *testing.T) {
	p := Planner{routeKnown: true, bunk1Warehouse: bunk1WarehouseProgress{powered: true, liftRunning: true}}
	s := quake.Snapshot{Map: "bunk1", Self: bunk1WarehouseLiftDock, Health: 43, OnGround: true, Movers: []quake.Mover{{Model: 36}, {Model: 37, Origin: quake.Vec3{1, 1, 161}}}}
	for f := 1; f <= 52; f++ {
		s.Frame = f
		p.observeWarehouseLift(s)
		if p.bunk1Warehouse.recall != (f >= 51) {
			t.Fatalf("incorrect recall at frame %d", f)
		}
	}
	if p.routeKnown {
		t.Fatal("stale route left in place")
	}
	s.Frame++
	s.Movers[0].Origin[0] = 10
	p.observeWarehouseLift(s)
	if p.bunk1Warehouse.recall {
		t.Fatal("recalled while button held")
	}
	s.Movers[0].Origin[0] = 0
	for f := 54; f < 165; f++ {
		s.Frame = f
		s.Movers[1].Origin[2] = min(617, float64(161+(f-53)*10))
		p.observeWarehouseLift(s)
		if p.bunk1Warehouse.recall {
			t.Fatal("recalled while moving or waiting at the top")
		}
	}
	s.Frame = 1000
	s.Movers[1].Origin[2] = 240
	p.observeWarehouseLift(s)
	s.Frame += 80
	p.observeWarehouseLift(s)
	if p.bunk1Warehouse.recall {
		t.Fatal("unobserved time counted toward recall")
	}
}

func loadMatrixLevel(t *testing.T, name string) (*quake.MapInfo, *quake.Navigator) {
	t.Helper()
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/" + name + ".aas"); os.IsNotExist(err) {
		t.Skip("requires local campaign assets")
	}
	g, err := quake.LoadMap(root, name)
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(root + "/maps/" + name + ".aas")
	if err != nil {
		t.Fatal(err)
	}
	return &g, n
}

func TestHangarBridgeWaitsForStationaryDeck(t *testing.T) {
	g, n := loadMatrixLevel(t, "hangar1")
	s := quake.Snapshot{Map: "hangar1", Frame: 64, Health: 100, OnGround: true, Self: quake.Vec3{-625.375, -518.375, 1432.125},
		Movers: []quake.Mover{{Model: 31, Solid: 31, SolidKnown: true}, {Model: 33, Origin: quake.Vec3{-358, 0, 0}, Solid: 31, SolidKnown: true}}}
	p := Planner{Campaign: true, CampaignRoute: []string{"hangar1", "lab", "hangar1", "hangar2"}, Nav: n, World: World{Geometry: g, Goal: "reach_level_exit", Snapshot: s}}
	if at, ok := p.campaignGoal(s); !ok || at != hangarBridgePlate {
		t.Fatal("missing bridge plate approach", at)
	}
	p.doorPrevious = s
	p.doorPrevious.Movers = append([]quake.Mover{}, s.Movers...)
	s.Frame++
	s.Movers[1].Origin = quake.Vec3{}
	s.Movers[0].Origin[2] = -6
	p.World.Snapshot = s
	if _, ok := p.campaignGoal(s); !ok || p.World.Campaign.State != "enter_research_lab" {
		t.Fatal("missing lab exit", p.World.Campaign)
	}
	cmd := quake.UserCmd{Msec: 100}
	if _, ok := p.hangarTravelMove(s, cmd); ok {
		t.Fatal("entered a moving bridge")
	}
	p.doorPrevious = s
	s.Frame++
	p.World.Snapshot = s
	move, ok := p.hangarTravelMove(s, cmd)
	if !ok || move.Forward <= 0 || move.Up != 0 || p.World.Command.MoveSource != "hangar_deployed_bridge" {
		t.Fatal("did not walk over observed deck", move, p.World.Command)
	}
	visible := true
	s.Self = quake.Vec3{-499.75, -502.625, 1424.125}
	s.Enemies = []quake.Object{{Class: "monster_flipper", Origin: quake.Vec3{-484, -1044, 1086}, ClearShot: &visible}}
	p.World.Snapshot = s
	cmd.Buttons, cmd.Yaw = 1, 16384
	if got := p.hangarBridgeDuringCombat(s, cmd); got.Side <= 0 || got.Buttons != cmd.Buttons || got.Yaw != cmd.Yaw {
		t.Fatal("stopped over flipper", got)
	}
	s.Enemies[0].Class = "monster_gunner"
	if got := p.hangarBridgeDuringCombat(s, cmd); got != cmd {
		t.Fatal("forced crossing under fire", got)
	}
}

func TestLabFreightSearchWhenCabCannotBeCalled(t *testing.T) {
	g, n := loadMatrixLevel(t, "lab")
	p := Planner{Campaign: true, Nav: n, World: World{Geometry: g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: "descend_lab_freight"}}}
	s := quake.Snapshot{Map: "lab", Self: quake.Vec3{-2045.75, 115.625, 16.125}, Frame: 1800, OnGround: true, Health: 47, Gravity: 800, Movers: []quake.Mover{{ID: 45, Model: 29, Origin: quake.Vec3{1, 1, 1}, SolidKnown: true, Solid: 31}}}
	var checked []quake.Vec3
	for i := 0; i < 16; i++ {
		at, ok := p.labRecoveryGoal(s)
		if !ok {
			break
		}
		for _, old := range checked {
			if quake.Distance(old, at) < 69 {
				t.Fatal("retried the same room")
			}
		}
		checked = append(checked, at)
		if _, ok := n.Route(s.Self, at); !ok {
			t.Fatal("missing route", at)
		}
		s.Frame += 400
	}
	if len(checked) == 0 || !p.labReserve.exhausted {
		t.Fatal("no finite search", checked)
	}
	cmd := quake.UserCmd{Msec: 100}
	if _, ok := p.labFreightMove(s, cmd); !ok {
		t.Fatal("refused affordable fallback")
	}
	s.Health = 26
	if _, ok := p.labFreightMove(s, cmd); ok {
		t.Fatal("risked lethal fall")
	}
	s.Health = 75
	if _, ok := p.labRecoveryGoal(s); ok || p.labReserve.exhausted {
		t.Fatal("search not reset after actual healing")
	}
}

func TestLabFreightAfterBasementRespawn(t *testing.T) {
	g, n := loadMatrixLevel(t, "lab")
	p := Planner{Campaign: true, Nav: n, World: World{Geometry: g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: "descend_lab_freight"}}}
	s := quake.Snapshot{Map: "lab", Self: quake.Vec3{-2046, 116, 16.125}, Health: 100, Gravity: 800, OnGround: true,
		Movers: []quake.Mover{{Model: 29, Origin: quake.Vec3{1, 1, 1}, SolidKnown: true, Solid: 31}}}
	cmd := quake.UserCmd{Msec: 100}
	if move, ok := p.labFreightMove(s, cmd); !ok || move.Side <= 0 || p.World.Command.MoveSource != "lab_cab_edge" {
		t.Fatal("no approach after respawn", move)
	}
	s.Self = quake.Vec3{-2048, 16, 24.125}
	s.Health = 59
	if move, ok := p.labFreightMove(s, cmd); !ok || move.Side != 50 || p.World.Command.MoveSource != "lab_lowered_cab" {
		t.Fatal("no controlled descent", move)
	}
	s.Health = 40
	if _, ok := p.labFreightMove(s, cmd); ok {
		t.Fatal("accepted risky fall")
	}
	s.Health = 100
	s.Movers = nil
	if _, ok := p.labFreightMove(s, cmd); ok {
		t.Fatal("missing cab")
	}
}

func TestLabPanelProgressAndInventory(t *testing.T) {
	g, n := loadMatrixLevel(t, "lab")
	p := Planner{Campaign: true, CampaignRoute: []string{"lab", "hangar1", "hangar2"}, Nav: n, World: World{Geometry: g, Goal: "reach_level_exit"}}
	s := quake.Snapshot{Map: "lab", Self: quake.Vec3{185.125, 869.5, 16.125}, Frame: 200, Health: 100, OnGround: true, InventoryKnown: true,
		Movers: []quake.Mover{{Model: 111, Solid: 31, SolidKnown: true}, {Model: 112, Solid: 31, SolidKnown: true}}}
	if at, ok := p.campaignGoal(s); !ok || at != labAccessPanel {
		t.Fatal("panel not selected", at, p.World.Campaign)
	}
	if move, ok := p.hangarTravelMove(s, quake.UserCmd{Msec: 100}); !ok || move.Side <= 0 {
		t.Fatal("did not descend stairs", move)
	}
	s.Movers[0].Frame = 1
	s.Movers[1].Origin[2] = 116
	if _, ok := p.campaignGoal(s); !ok || p.World.Campaign.State != "collect_lab_blue_key" {
		t.Fatal(p.World.Campaign)
	}
	s.Self = quake.Vec3{-1445.5, -585.5, 48.125}
	s.Movers = []quake.Mover{{Model: 114, Solid: 31, SolidKnown: true}, {Model: 37, Solid: 31, SolidKnown: true}, {Model: 13, Solid: 31, SolidKnown: true}}
	if at, ok := p.campaignGoal(s); !ok || at != labKeyPanel || p.World.Campaign.State != "raise_lab_blue_key" {
		t.Fatal("walk through key cover", at)
	}
	s.Self = labKeyPanel
	if move, ok := p.hangarTravelMove(s, quake.UserCmd{Msec: 100}); !ok || move.Forward >= 0 {
		t.Fatal("no panel contact", move)
	}
	s.Movers = []quake.Mover{{Model: 37, Solid: 31, SolidKnown: true, Origin: quake.Vec3{0, 0, 72}}}
	if at, ok := p.campaignGoal(s); !ok || at != labRaisedKey {
		t.Fatal("raised key unavailable", at)
	}
	s.Inventory = []quake.InventoryItem{{Name: "Blue Key", Count: 1}}
	if _, ok := p.campaignGoal(s); !ok || p.World.Campaign.State != "unlock_lab_repair_room" {
		t.Fatal(p.World.Campaign)
	}
	s.Movers = []quake.Mover{{Model: 97, Origin: quake.Vec3{0, 0, 102}}}
	s.Inventory = nil
	if at, ok := p.campaignGoal(s); !ok || at != labEntryFreight.landing(false) || p.World.Campaign.State != "approach_lab_upper_lift" {
		t.Fatal(p.World.Campaign)
	}
	s.Movers = nil
	if _, ok := p.campaignGoal(s); !ok || p.World.Campaign.State != "approach_lab_upper_lift" {
		t.Fatal("forgot observed door", p.World.Campaign)
	}
	s.Self = quake.Vec3{-1136.625, 368.75, 24.125}
	if at, ok := p.campaignGoal(s); !ok || at != labEntryFreight.landing(false) {
		t.Fatal("lost the freight lift after respawn on an isolated step", at)
	}
	s.Self = quake.Vec3{-1664, 968, 16.125}
	if _, ok := p.campaignGoal(s); !ok || p.World.Campaign.State != "collect_commander_head" {
		t.Fatal("failed to resume the head objective on the upper gallery", p.World.Campaign)
	}
	s.Inventory = []quake.InventoryItem{{Name: "Commander's Head", Count: 1}}
	if at, ok := p.campaignGoal(s); !ok || at != labRepairFreight.landing(false) {
		t.Fatal("no reverse freight trip", at, p.World.Campaign)
	}
	s.Self = quake.Vec3{-1773.125, 205.625, 16.125}
	if _, ok := p.campaignGoal(s); !ok || p.World.Campaign.State != "return_to_hangar_scanner" {
		t.Fatal(p.World.Campaign)
	}
}

func TestHangarReturnScanner(t *testing.T) {
	g, n := loadMatrixLevel(t, "hangar1")
	p := Planner{Campaign: true, CampaignRoute: []string{"hangar1", "hangar2"}, Nav: n, World: World{Geometry: g, Goal: "reach_level_exit"}}
	s := quake.Snapshot{Map: "hangar1", Frame: 100, Self: hangarScanner, OnGround: true, Health: 71, InventoryKnown: true,
		Inventory: []quake.InventoryItem{{Name: "Commander's Head", Count: 1}},
		Movers:    []quake.Mover{{Model: 20, Solid: 31, SolidKnown: true}}}
	if at, ok := p.campaignGoal(s); !ok || at != hangarScanner {
		t.Fatal("scanner not selected", at)
	}
	if move, ok := p.hangarTravelMove(s, quake.UserCmd{Msec: 100}); !ok || move.Side >= 0 {
		t.Fatal("missing scanner contact", move)
	}
	s.Inventory = nil
	if _, ok := p.campaignGoal(s); !ok || p.World.Campaign.State != "approach_hangar_exit" {
		t.Fatal("missing hangar exit")
	}
}

func TestJail2RedReturnGuardsExitDuringFight(t *testing.T) {
	g, n := loadMatrixLevel(t, "jail2")
	p := Planner{Campaign: true, CampaignRoute: []string{"jail3", "jail2", "jail3"}, campaignRouteIndex: 1, Nav: n, World: World{Geometry: g, Goal: "reach_level_exit"}}
	s := quake.Snapshot{Map: "jail2", Frame: 61, Self: quake.Vec3{-3399, 290, -23.875}, OnGround: true, Health: 90, InventoryKnown: true,
		Inventory: []quake.InventoryItem{{Name: "Red Key", Count: 1}}}
	if _, ok := p.campaignGoal(s); !ok || p.World.Campaign.State != "unlock_jail2_red_door" {
		t.Fatal("missing red door", p.World.Campaign)
	}
	cmd := quake.UserCmd{Msec: 100, Forward: -400, Buttons: 1}
	got := p.guardUnfinishedReturn(s, cmd)
	if got.Forward <= 0 || got.Buttons != cmd.Buttons || got.Yaw != cmd.Yaw {
		t.Fatal("failed to hold entrance", got)
	}
	p.jail2YellowSwitchPressed = true
	if p.guardUnfinishedReturn(s, cmd) != cmd {
		t.Fatal("blocked authorized exit")
	}
}

func TestWarehouseObjectiveBoundBeforeCubeCollection(t *testing.T) {
	g, n := loadMatrixLevel(t, "ware1")
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	p := Planner{Nav: n, Campaign: true, CampaignRoute: []string{"ware1", "bunk1", "ware2"}, World: World{Geometry: g}}
	s := quake.Snapshot{Map: "ware1", Health: 100, OnGround: true, Self: quake.Vec3{-1247.375, -88.75, -39.875}}
	if _, ok := p.campaignGoal(s); !ok || p.campaignMap != s.Map || p.campaignDestination != "bunk1" || p.World.Campaign.State != "collect_ware1_power_cube" {
		t.Fatalf("unbound side objective %+v", p.World.Campaign)
	}
	p.World.Goal = "reach_level_exit"
	p.World.Route = []quake.Waypoint{{Kind: 2, ToArea: 1286}}
	move, ok := p.ware1FuseRampFoot(s, quake.UserCmd{Msec: 100})
	if !ok || move.Side >= 0 || p.World.Command.MoveSource != "ware1_fuse_lower_corner" {
		t.Fatal("missed supported lower corner", move)
	}
	// Planner proximity may already consume the short connecting walk
	// and expose the later drop while the hull still needs to turn west.
	s.Self = quake.Vec3{-1251.875, -59.375, -39.875}
	p.World.Route = []quake.Waypoint{{Kind: 7, ToArea: 1257, Position: quake.Vec3{-1274.09, 44.25, -40}}}
	if move, ok = p.ware1FuseRampFoot(s, quake.UserCmd{Msec: 100}); !ok || move.Forward >= 0 || move.Up != 0 {
		t.Fatal("missed the last westward step", move)
	}
}

func TestLabHealthAttemptSurvivesExitRadiusCrossing(t *testing.T) {
	g, n := loadMatrixLevel(t, "lab")
	p := Planner{Campaign: true, CampaignRoute: []string{"lab", "hangar1", "hangar2"}, Nav: n, World: World{Map: "lab", Geometry: g}}
	kit := quake.Object{Class: "item_health", ID: 24, Origin: quake.Vec3{-384, -544, 39}, HealthAmount: 25}
	s := quake.Snapshot{Map: "lab", Health: 54, Frame: 5480, Self: quake.Vec3{-399.5, -396.5, 48.125}, OnGround: true, InventoryKnown: true, Pickups: []quake.Object{kit}}
	p.update(s, "")
	if !p.preparingForExit(s) || p.World.Goal != "recover_health" || p.goalPoint != healthStand(kit.Origin) {
		t.Fatal("expected pickup inside preparation radius", p.World.Goal, p.goalPoint)
	}
	s.Self = quake.Vec3{-390.625, -415.25, 48.125}
	s.Frame++
	p.update(s, "")
	if p.preparingForExit(s) || p.World.Goal != "recover_health" || p.goalPoint != healthStand(kit.Origin) || p.healthStarted != 5480 {
		t.Fatal("kit was abandoned at exit radius", p.World.Goal, p.healthStarted)
	}
	s.Frame += 26
	p.update(s, "")
	if p.World.Goal != "reach_level_exit" || p.healthAllowed(kit.Origin, s.Frame) {
		t.Fatal("did not release stalled pickup", p.World.Goal)
	}
}

func TestCampaignRecoveryOnRealSlopes(t *testing.T) {
	for _, tt := range []struct {
		name     string
		self, to quake.Vec3
	}{
		{"jail2", quake.Vec3{-135, -567.125, 8.625}, quake.Vec3{-167.089, -576, -8.044}},
		{"mintro", quake.Vec3{-680.375, -2250.25, 653.875}, quake.Vec3{-689.77, -2259.03, 648}},
		{"mine1", quake.Vec3{-1827.25, -1548.25, 60.75}, quake.Vec3{-1889.1, -1568, 66.19}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			g, n := loadMatrixLevel(t, tt.name)
			s := quake.Snapshot{Map: tt.name, Health: 4, Self: tt.self, OnGround: true, Ducked: tt.name == "mine1"}
			p := Planner{Campaign: true, Nav: n, World: World{Map: tt.name, Geometry: g, Goal: "reach_level_exit", Route: []quake.Waypoint{{Position: tt.to, Kind: 2}}}}
			cmd := quake.UserCmd{Msec: 100}
			if move, ok := p.resumeSlopeWalk(s, cmd); !ok || s.Ducked && move.Up >= 0 || p.World.Command.MovePoint == nil || quake.Horizontal(*p.World.Command.MovePoint, tt.to) >= quake.Horizontal(tt.self, tt.to) {
				t.Fatal("missing slope recovery")
			}
			p.World.Route[0].Kind = 7
			if _, ok := p.resumeSlopeWalk(s, cmd); ok {
				t.Fatal("replaced a walk-off")
			}
		})
	}
}

func TestJail1PermanentWallAfterAlarm(t *testing.T) {
	g, n := loadMatrixLevel(t, "jail1")
	removeJail1SealedPassage(n, g)
	p := Planner{Campaign: true, Nav: n}
	p.blockJail1Alarm()
	path, ok := p.Nav.Route(quake.Vec3{-1173.25, -1040.125, 40.125}, quake.Vec3{-2156, 380, -72})
	if !ok || len(path) == 0 {
		t.Fatal("sealed passage left no alternative")
	}
	for _, pt := range path {
		if pt.ToArea == 635 || pt.Kind == 7 && pt.ToArea == 571 {
			t.Fatal("still walking into the sealed wall", pt)
		}
	}
	p.World.Geometry = g
	s := quake.Snapshot{Map: "jail1", Self: quake.Vec3{-472.125, -1034.125, 64.125}, Movers: []quake.Mover{{ID: 27, Model: 9, Solid: 31, SolidKnown: true}}}
	count := len(p.Nav.Edges[605])
	path, ok = p.campaignWalkRoute(p.Nav, s, quake.Vec3{-2156, 380, -72})
	if !ok || len(path) < 3 || path[0].ToArea != 616 || !g.MoverHullClear(s.Movers[0], s.Self, path[0].Position) || len(p.Nav.Edges[605]) != count {
		t.Fatal("no way down from south side of bars", ok, len(path))
	}
	for _, step := range path {
		if step.ToArea == 605 {
			t.Fatal("route returns to sealed ledge")
		}
	}
}

func TestBunk1NorthBridgePreservesHealthReserve(t *testing.T) {
	g, n := loadMatrixLevel(t, "bunk1")
	removeBunk1BlockedWallReaches(n, g)
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-1633.25, 2301.125, 408.125}, OnGround: true, Health: 48, Gravity: 800,
		Movers: []quake.Mover{{Model: 30, Solid: 31, SolidKnown: true}}}
	route, ok := n.Route(s.Self, bunk1PoolButtonStand)
	if !ok {
		t.Fatal("missing pool route")
	}
	p := Planner{Campaign: true, Nav: n, campaignDestination: "ware1", goalPoint: bunk1PoolButtonStand,
		World: World{Geometry: g, Goal: "reach_level_exit", Route: route}}
	p.planBunk1NorthLiftDescent(s)
	if p.jump == nil || p.jump.landing != bunk1NorthBridgeLanding || p.jump.expectedDamage != 17 {
		t.Fatal("missing verified bridge landing", p.jump)
	}
	p.jump = nil
	deck := s.Movers
	s.Movers = nil
	p.planBunk1NorthLiftDescent(s)
	if p.jump != nil {
		t.Fatal("drop without the observed bridge")
	}
	s.Movers = deck
	s.Health = 41
	p.planBunk1NorthLiftDescent(s)
	if p.jump != nil {
		t.Fatal("drop violates reserve")
	}
}
