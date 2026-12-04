package bot

import (
	"os"
	"path/filepath"
	"testing"

	"q2coopbot/internal/quake"
)

func TestBunk1CrateWalkDownRejoinsWarehouseRoute(t *testing.T) {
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
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-631, -180.125, 72.125},
		Health: 18, OnGround: true, Gravity: 800}
	goal := quake.Vec3{-3128, 1464, 152.125}
	route, ok := nav.Route(s.Self, goal)
	if !ok {
		t.Fatal("expected authored route over the crate")
	}
	p := Planner{Nav: nav, campaignDestination: "ware1", goalPoint: goal, World: World{
		Geometry: &g, Goal: "reach_level_exit", Snapshot: s, Route: route}}
	if !p.planShortWalkDown() || p.jump == nil || !p.jump.drop || p.jump.landing[2] != 24.125 ||
		p.jump.landing[0] >= -670 || p.jump.landing[1] != s.Self[1] {
		t.Fatalf("want a verified walk off the west side of the crate, got %+v", p.jump)
	}
}

func TestBase2FallExitFromObservedFlapRim(t *testing.T) {
	assets := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	aas := filepath.Join(assets, "maps", "base2.aas")
	if _, err := os.Stat(aas); os.IsNotExist(err) {
		t.Skip("requires base2 BSP/AAS")
	}
	nav, err := quake.LoadAAS(aas)
	if err != nil {
		t.Fatal(err)
	}
	g, err := quake.LoadMap(assets, "base2")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base2", Self: quake.Vec3{-884.375, 143.875, -127.875}, OnGround: true, Health: 37, Gravity: 800,
		Movers: []quake.Mover{
			{Model: 47, Origin: quake.Vec3{-888, 180, -156}, Angles: quake.Vec3{0, 0, 270}, Solid: 31, SolidKnown: true},
			{Model: 48, Origin: quake.Vec3{-888, 12, -156}, Angles: quake.Vec3{0, 0, 90}, Solid: 31, SolidKnown: true},
		}}
	exit := quake.MapExit{Model: 38, Destination: "base3$base2a", Min: quake.Vec3{-952, 32, -272}, Max: quake.Vec3{-816, 160, -256}}
	p := Planner{Nav: nav, campaignExitOverride: 38, goalPoint: quake.Vec3{-884, 96, -407.875}, World: World{
		Geometry: &g, Goal: "reach_level_exit", Snapshot: s, Campaign: &CampaignDecision{Exit: &exit}}}
	route, ok := nav.Route(s.Self, p.goalPoint)
	if !ok || !p.planWalkOffRoute(route) || !p.jump.drop || affordableDrop(s.Health, p.jump.expectedDamage) {
		t.Fatalf("expected verified exit drop within the trigger, got %+v", p.jump)
	}
	p.jump = nil
	p.World.Snapshot.Movers[0].Angles[2] = 0
	if p.planWalkOffRoute(route) {
		t.Fatal("accepted the descent while the flap was closed")
	}

	s.Health, s.Self = 4, quake.Vec3{-881.625, 142.375, -127.875}
	s.Movers[0].Angles[2] = 270
	p.World.Snapshot = s
	route, ok = nav.Route(s.Self, p.goalPoint)
	if !ok || !p.planWalkOffRoute(route) || p.jump == nil {
		t.Fatal("bot with low health could not enter the verified exit column")
	}
	p.jump = nil
	p.World.Snapshot.Movers[0].Angles[2] = 0
	if p.planWalkOffRoute(route) {
		t.Fatal("accepted a low-health descent with a closed flap")
	}

	p.World.Snapshot = quake.Snapshot{
		Map: "base2", Self: quake.Vec3{-447.875, 129.25, -127.875}, OnGround: true, Health: 69, Gravity: 800,
	}
	p.World.Route, ok = nav.Route(p.World.Snapshot.Self, p.goalPoint)
	if !ok || !p.planShortWalkDown() || p.jump.landing[2] != -151.875 || p.jump.landing[1] >= 100 {
		t.Fatalf("expected the verified southward step down to the exit passage, got %+v", p.jump)
	}
}

func TestBase3WalkOffOntoObservedPlatform(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("requires original base3 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "base3")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(root + "/maps/base3.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base3", Frame: 68, Health: 100, OnGround: true, Gravity: 800, Self: quake.Vec3{-436, -350.25, -263.875}, Movers: []quake.Mover{{Model: 20}, {Model: 21, Origin: quake.Vec3{0, 68, 0}}}}
	old := s
	old.Frame--
	p := &Planner{Campaign: true, Nav: n, goalPoint: quake.Vec3{-416, -320, -311.875}, doorPrevious: old, World: World{Geometry: &g, Snapshot: s, Goal: "reach_level_exit", Route: []quake.Waypoint{{Kind: 7, ToArea: 3483, Position: quake.Vec3{-399, -336, -264}}, {Kind: 7, ToArea: 3483, Position: quake.Vec3{-401, -336, -328}}}}}
	if !p.planWalkOff() || p.jump.landing[0] != -416 || p.jump.landing[1] != -320 || p.jump.landing[2] < -312 || p.jump.landing[2] > -311 {
		t.Fatalf("did not select actual footing inside the platform: %+v", p.jump)
	}
	// Missing consecutive observation cannot authorize lift footing.
	p.jump = nil
	p.doorPrevious.Frame -= 2
	if p.planWalkOff() && p.jump.landing[0] == -416 && p.jump.landing[1] == -320 {
		t.Fatal("unconfirmed stationary platform used as landing")
	}
}

func TestBunk1WalkOff(t *testing.T) {
	root, aas := os.Getenv("Q2_SEARCH_SCAN_ROOT"), os.Getenv("Q2_DROP_AAS")
	if root == "" || aas == "" {
		t.Skip("requires local bunk1 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(aas)
	if err != nil {
		t.Fatal(err)
	}
	goal := quake.Vec3{519, -932.5, -103.875}
	s := quake.Snapshot{Map: "bunk1", Frame: 100, Health: 98, Gravity: 800, OnGround: true, Self: quake.Vec3{463.25, -1109, 24.125}, Teammate: &goal}
	p := &Planner{Nav: nav, GameClock: true, World: World{Map: "bunk1", Geometry: &g}}
	p.update(s, "")
	if !p.planWalkOff() {
		t.Fatalf("no walk off: %v", p.World.Route)
	}
	for _, name := range []string{"no_reach", "deep_drop", "hazardous_floor"} {
		t.Run(name, func(t *testing.T) {
			p.jump = nil
			original := append([]quake.Waypoint(nil), p.World.Route...)
			defer func() { p.World.Route = original }()
			switch name {
			case "no_reach":
				p.World.Route = nil
			case "deep_drop":
				p.World.Route[1].Position[2] = -400
			case "hazardous_floor":
				areas := append([]quake.Area(nil), nav.Areas...)
				defer func() { nav.Areas = areas }()
				for i := range nav.Areas {
					nav.Areas[i].Contents |= 2
				}
			}
			if p.planWalkOff() {
				t.Fatal("unsafe drop accepted")
			}
		})
	}
}

func TestBase3InletShelfWalksDownToConnectedTread(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/base3.aas"); os.IsNotExist(err) {
		t.Skip("requires base3 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "base3")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(root + "/maps/base3.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base3", Self: quake.Vec3{188.625, 625, -759.875}, OnGround: true, Health: 28, Gravity: 800}
	p := Planner{Campaign: true, Nav: nav, goalPoint: quake.Vec3{456, 720, -599.75},
		World: World{Geometry: &g, Goal: "recover_health", Snapshot: s,
			Route: []quake.Waypoint{{Kind: 2, Position: quake.Vec3{255, 625.1, -808}, ToArea: 2841}}}}
	if !p.planShortWalkDown() || p.jump == nil || !p.jump.drop || nav.ExactAreaFor(p.jump.landing) != 2841 {
		t.Fatalf("expected a verified landing on the connected tread, got %+v", p.jump)
	}
}

func TestBunk1CriticalHealthCanDropToLowerKit(t *testing.T) {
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
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-244.875, 19.125, 32.125}, OnGround: true, Health: 7, Gravity: 800}
	p := Planner{Campaign: true, Nav: nav, campaignDestination: "ware1", goalPoint: quake.Vec3{-240, 104, -39.75},
		World: World{Geometry: &g, Goal: "recover_health", Snapshot: s}}
	route := []quake.Waypoint{{Kind: 7, ToArea: 3974, Position: quake.Vec3{-219.5, 23, 32}},
		{Kind: 7, ToArea: 3974, Position: quake.Vec3{-219.5, 50, -40}}}
	if !p.planWalkOffRoute(route) || p.jump == nil || !p.jump.drop || p.jump.expectedDamage != 0 {
		t.Fatalf("expected a verified drop to the nearby health kit without fall damage, got %+v", p.jump)
	}
}

func TestBunk1ServiceAisleDetoursAroundClosedFloor(t *testing.T) {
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
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-1714.625, 1467.5, 24.125}, OnGround: true,
		Movers: []quake.Mover{{Model: 70, SolidKnown: true, Solid: 31}}}
	goal := quake.Vec3{-1560, 1824, -103.875}
	p := Planner{Campaign: true, Nav: nav,
		World: World{Geometry: &g, Goal: "reach_level_exit", Snapshot: s}}
	route, ok := p.campaignOpenedRoute(s, goal)
	if !ok || len(route) < 4 || route[0].Position[0] > -1890 || route[2].Kind != 7 || route[2].ToArea == 1821 {
		t.Fatalf("expected the western descent around the observed closed door, got %+v", route)
	}
	s.Movers[0].Origin[2] = -160
	if _, ok := p.bunk1ServiceAisleDetour(s, goal); ok {
		t.Fatal("a brush clear of the descent must not force the detour")
	}
}

func TestWalkOffBrakesAndNeverJumps(t *testing.T) {
	p := &Planner{jump: &jumpFlight{from: quake.Vec3{0, 0, 128}, landing: quake.Vec3{40, 0, 0}, frame: 10, phase: 2, speed: 80, drop: true}, World: World{Snapshot: quake.Snapshot{Self: quake.Vec3{0, 0, 128}, Frame: 10, Health: 100, OnGround: true}}}
	for frame := 10; frame <= 13; frame++ {
		p.World.Snapshot.Frame = frame
		if frame == 13 {
			p.World.Snapshot.OnGround = false
		}
		cmd, _ := p.jumpCommand(quake.UserCmd{})
		if cmd.Up != 0 || frame < 12 && (cmd.Forward != 0 || cmd.Side != 0) || frame >= 12 && cmd.Forward == 0 {
			t.Fatalf("frame %d: %+v", frame, cmd)
		}
	}
	p.World.Snapshot = quake.Snapshot{Frame: 18, Health: 100, Self: quake.Vec3{40, 0, 0}, OnGround: true}
	p.jumpCommand(quake.UserCmd{})
	if p.jump != nil || p.World.Command.LimitReason != "drop_landed" {
		t.Fatal("landing not confirmed")
	}
}
