package bot

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"q2coopbot/internal/quake"
)

func TestFact1LaserLedgeDropRejoinsTheSwitchRoute(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/maps/fact1.aas"); os.IsNotExist(err) {
		t.Skip("requires fact1 BSP/AAS")
	}
	g, err := quake.LoadMap(assets, "fact1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(assets + "/maps/fact1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "fact1", Self: quake.Vec3{1528.25, -274.5, -77.375}, Health: 100, Gravity: 800, OnGround: true}
	goal := quake.Vec3{224, 598, 24.125}
	p := Planner{Nav: nav, goalPoint: goal,
		World: World{Geometry: &g, Goal: "reach_level_exit", Snapshot: s, Campaign: &CampaignDecision{State: "disable_fact1_lasers"},
			Route: []quake.Waypoint{{Kind: 7, ToArea: 2694, Position: quake.Vec3{1449, -281, -72}}}}}
	if !p.planFact1LaserLedgeDrop(s) || p.jump == nil || p.jump.landing[0] <= s.Self[0] || p.jump.expectedDamage != 0 {
		t.Fatalf("expected a verified drop east of the recess, got %+v", p.jump)
	}
}

func TestFact1UpperLaserDeckRequiresParkedPlatform(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	t.Setenv("Q2_FACT1_UPPER_LASER_APPROACH", "1")
	g, err := quake.LoadMap(root, "fact1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "fact1", Self: quake.Vec3{5.75, 516.75, 24.125}, OnGround: true,
		Health: 82, Movers: []quake.Mover{{Model: 76, Origin: quake.Vec3{0, 384, 0}, Solid: 31, SolidKnown: true}}}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: "disable_fact1_lasers"}}}
	move, ok := p.fact1CrossUpperLaserDeck(s, quake.UserCmd{Msec: 100})
	if !ok || move.Side == 0 || move.Up != 0 {
		t.Fatalf("want a supported northward walk, got %+v", move)
	}
	s.Movers[0].Origin[1] = 320
	if _, ok := p.fact1CrossUpperLaserDeck(s, quake.UserCmd{Msec: 100}); ok {
		t.Fatal("wanted normal navigation when the platform is away")
	}
}

func TestFact1GalleryPlatformBoardsAtObservedLowerStop(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "fact1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "fact1", Self: fact1GalleryPlatformDock, OnGround: true, Health: 100,
		Movers: []quake.Mover{{Model: 33, Origin: quake.Vec3{1, 1, -119}, Solid: 31, SolidKnown: true}}}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: "ride_fact1_gallery_platform"}}}
	move, ok := p.fact1GalleryPlatformRide(s, quake.UserCmd{Msec: 100})
	if !ok || move.Forward <= 0 || p.World.Command.MoveSource != "fact1_gallery_platform_board" {
		t.Fatalf("wanted to board the live platform, got %+v", move)
	}
	s.Self = quake.Vec3{1396, 544, -74.875}
	s.Movers[0].Origin[2] = -99
	move, ok = p.fact1GalleryPlatformRide(s, quake.UserCmd{Msec: 100, Forward: 120, Buttons: 1})
	if !ok || move.Forward != 0 || move.Side != 0 || move.Buttons != 1 || p.World.Command.MoveSource != "fact1_gallery_platform_ride" {
		t.Fatalf("wanted to hold position and preserve the shot while riding, got %+v", move)
	}
	s.Self = quake.Vec3{1711.625, 506.625, -95.875}
	p.World.Route = []quake.Waypoint{{Kind: 2, ToArea: 23, Position: quake.Vec3{1679, 817.1, -88}}}
	cmd := quake.UserCmd{Msec: 100, Buttons: 1}
	move, ok = p.fact1GalleryPlatformRide(s, cmd)
	if !ok || move.Forward >= 0 || move.Side >= 0 || move.Buttons != cmd.Buttons ||
		p.World.Command.MoveSource != "fact1_east_gallery_rejoin" {
		t.Fatalf("wanted a supported northwest movement off the bevel, got %+v (%t)", move, ok)
	}
	p.World.Campaign.State = "approach_fact1_exit_bridge"
	if _, ok := p.fact1GalleryPlatformRide(s, cmd); !ok {
		t.Fatal("expected the same recovery when returning after the lasers are off")
	}
	s.Self = quake.Vec3{1487.5, 656.25, -96}
	p.World.Route[0] = quake.Waypoint{Kind: 2, ToArea: 95, Position: quake.Vec3{1521, 817.1, -88}}
	move, ok = p.fact1GalleryPlatformRide(s, cmd)
	if !ok || move.Forward <= 0 || move.Side >= 0 || move.Buttons != cmd.Buttons {
		t.Fatalf("wanted a supported northeast move on the inside bevel, got %+v (%t)", move, ok)
	}
}

func TestFact1DrainedDetourAvoidsCoveredDrop(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	t.Setenv("Q2_FACT1_DRAINED_EXIT_DETOUR", "1")
	g, err := quake.LoadMap(root, "fact1")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(filepath.Join(root, "maps", "fact1.aas"))
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{Nav: n, World: World{Geometry: &g}, fact1LavaDrained: true, fact1LadderOpened: true}
	s := quake.Snapshot{Map: "fact1", Self: quake.Vec3{1598, -49.25, -103.875}}
	route, ok := p.fact1HazardDetour(s, fact1LaserSwitch)
	if !ok {
		t.Fatal("wanted a route along the walkway around the covered drop")
	}
	for _, step := range route {
		if step.Kind == 7 && step.ToArea == 2620 {
			t.Fatalf("route used the covered drop: %+v", step)
		}
	}
}

func TestFact1LaserRouteAvoidsObservedGalleryWall(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "fact1")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(filepath.Join(root, "maps", "fact1.aas"))
	if err != nil {
		t.Fatal(err)
	}
	wall := quake.Mover{Model: 20, Solid: 31, SolidKnown: true}
	s := quake.Snapshot{Map: "fact1", Self: quake.Vec3{1599.75, 263.875, -103.875}, Movers: []quake.Mover{wall}}
	p := Planner{Nav: n, World: World{Geometry: &g}, fact1LavaDrained: true, fact1LadderOpened: true}
	route, ok := p.fact1HazardDetour(s, fact1LaserSwitch)
	if !ok || len(route) == 0 || route[0].ToArea == 2614 || !g.MoverHullClear(wall, s.Self, route[0].Position) {
		t.Fatalf("expected a route away from the closed north gallery, got %+v", route[:min(3, len(route))])
	}
	s.Self = quake.Vec3{1599.5, 312.125, -87.875}
	p.World.Campaign = &CampaignDecision{State: "ride_fact1_gallery_platform"}
	route, ok = p.fact1HazardDetour(s, fact1GalleryPlatformDock)
	if !ok || len(route) == 0 || route[0].Position[1] <= s.Self[1] || !g.MoverHullClear(wall, s.Self, route[0].Position) {
		t.Fatalf("expected the return to the dock to start away from the wall, got %+v", route[:min(3, len(route))])
	}
}

func TestFact1GalleryCatwalkCompletesPlatformApproach(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "fact1")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(filepath.Join(root, "maps", "fact1.aas"))
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "fact1", Self: quake.Vec3{1252.125, 933, -23.875}, OnGround: true}
	p := Planner{Nav: n, World: World{Geometry: &g}, fact1GalleryPlatformsCalled: true,
		fact1LadderOpened: true, fact1LavaDrained: true, routeKnown: true, jump: &jumpFlight{phase: 0}}
	if p.fact1GalleryPlatformRidePending(s) || !p.fact1GalleryReached || p.routeKnown || p.jump != nil {
		t.Fatal("expected the connected westbound catwalk to finish the platform approach")
	}
}

func TestFact1DrainedExitReturnsAcrossDeck(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	t.Setenv("Q2_FACT1_GALLERY_PLATFORM_ROUTE", "1")
	g, err := quake.LoadMap(root, "fact1")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(filepath.Join(root, "maps", "fact1.aas"))
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{Nav: n, World: World{Geometry: &g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: "approach_fact1_exit_bridge"}},
		fact1LavaDrained: true, fact1LasersDisabled: true}
	s := quake.Snapshot{Map: "fact1", Self: quake.Vec3{222.25, 596.125, 24.125}}
	route, ok := p.fact1HazardDetour(s, fact1ExitBridgeDock)
	if !ok || !slices.ContainsFunc(route, func(w quake.Waypoint) bool { return w.ToArea == 1956 }) {
		t.Fatal("wanted the southern exit route by the laser deck")
	}
	s.Self = quake.Vec3{-5.625, 696.25, 24.125}
	s.OnGround, s.Health = true, 100
	s.Movers = []quake.Mover{{Model: 76, Origin: quake.Vec3{0, 384, 0}, Solid: 31, SolidKnown: true}}
	move, ok := p.fact1CrossUpperLaserDeck(s, quake.UserCmd{Msec: 100})
	if !ok || move.Side <= 0 || move.Up != 0 {
		t.Fatalf("wanted to walk south without a jump, got %+v", move)
	}
}

func TestFactoryRouteUsesMachineryAndPowerExitControls(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	for _, trial := range []struct {
		level, next string
		spawn, goal quake.Vec3
		button      int
	}{
		{"fact2", "fact1", quake.Vec3{128, -480, -167.875}, fact2MachinerySwitch, 70},
		{"fact1", "power1", quake.Vec3{1088, -1376, 24.125}, fact1PowerExitStand, 85},
	} {
		t.Run(trial.level, func(t *testing.T) {
			g, err := quake.LoadMap(root, trial.level)
			if err != nil {
				t.Fatal(err)
			}
			nav, err := quake.LoadAAS(filepath.Join(root, "maps", trial.level+".aas"))
			if err != nil {
				t.Fatal(err)
			}
			s := quake.Snapshot{Map: trial.level, Self: trial.spawn, Health: 100, OnGround: true}
			p := Planner{Campaign: true, CampaignRoute: []string{trial.level, trial.next}, Nav: nav,
				World: World{Geometry: &g, Goal: "reach_level_exit"}}
			goal, ok := p.campaignGoal(s)
			if !ok || goal != trial.goal {
				t.Fatalf("want route to the authored button, got %v", goal)
			}
			if _, reachable := nav.Route(s.Self, goal); !reachable {
				t.Fatal("wanted a grounded waypoint reachable by AAS")
			}
			s.Self = goal
			s.Movers = []quake.Mover{{Model: trial.button, SolidKnown: true, Solid: 31}}
			fire := quake.UserCmd{Pitch: 240, Buttons: 1, Msec: 100}
			move, ok := p.factoryExitButtonMove(s, fire)
			if !ok || move.Forward == 0 && move.Side == 0 || move.Buttons != fire.Buttons || move.Pitch != fire.Pitch {
				t.Fatalf("want verified contact with the button while retaining the shot, got %+v", move)
			}
			if trial.level == "fact2" {
				s.Movers[0].Origin[1] = 4
				if goal, ok := p.campaignGoal(s); !ok || goal == trial.goal {
					t.Fatalf("want the Receiving Area after the switch moves, got %v", goal)
				}
			}
		})
	}
}

func TestFact1RegroupLeavesObservedMoverFloor(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "fact1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(filepath.Join(root, "maps", "fact1.aas"))
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "fact1", Self: quake.Vec3{15.125, -431.875, 24.125}, OnGround: true,
		Health: 100, Movers: []quake.Mover{{Model: 69, Solid: 31, SolidKnown: true}}}
	p := Planner{Nav: nav, World: World{Geometry: &g}}
	goal := quake.Vec3{1088, -1556, 24.125}
	if _, ok := nav.Route(s.Self, goal); ok {
		t.Fatal("expected the recorded position to lack a direct AAS route")
	}
	if route, ok := p.regroupEntryRoute(s, goal); !ok || len(route) < 2 || route[0].Position != (quake.Vec3{-0.875, -431.875, 24.125}) {
		t.Fatalf("want a supported westward step into the connected corridor, got %v", route)
	}
	s.Movers[0].SolidKnown = false
	if _, ok := p.regroupEntryRoute(s, goal); ok {
		t.Fatal("an unconfirmed floor must not establish a connection")
	}
}

func TestFact1RouteAvoidsHurtBrushes(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "fact1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(filepath.Join(root, "maps", "fact1.aas"))
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{Nav: nav, World: World{Geometry: &g}}
	for _, start := range []quake.Vec3{{-496, 192, 24.125}, {132.375, -654.5, 24.125}} {
		s := quake.Snapshot{Map: "fact1", Self: start, Health: 100, OnGround: true}
		goal := quake.Vec3{1088, -1556, 24.125}
		route, ok := p.fact1HazardDetour(s, goal)
		if !ok || len(route) == 0 {
			t.Fatalf("no detour from %v", start)
		}
		from := start
		for _, wp := range route {
			for _, model := range []int{9, 52} {
				if !g.MoverHullClear(quake.Mover{Model: model}, from, wp.Position) {
					t.Fatalf("detour crosses hurt brush %d between %v and %v", model, from, wp.Position)
				}
			}
			from = wp.Position
		}
	}
}

func TestFact1RoutesToLaserSwitchBeforeTakingFactoryExit(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "fact1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(filepath.Join(root, "maps", "fact1.aas"))
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{Campaign: true, CampaignRoute: []string{"fact1", "fact2"}, Nav: nav,
		World: World{Geometry: &g, Goal: "reach_level_exit"}}
	s := quake.Snapshot{Map: "fact1", Self: quake.Vec3{-496, 192, 24.125}, OnGround: true, Health: 100}
	goal, ok := p.campaignGoal(s)
	if !ok || goal != fact1PipeSwitch {
		t.Fatalf("want route to the pipe switch, got %v", goal)
	}
	if route, found := p.fact1HazardDetour(s, goal); !found || len(route) == 0 {
		t.Fatal("expected a route from the stock spawn to the pipe switch")
	}
	s.Self = fact1PipeSwitch
	s.Movers = []quake.Mover{{Model: 77, SolidKnown: true, Solid: 31}}
	pipeMove, pressed := p.factoryExitButtonMove(s, quake.UserCmd{Msec: 100})
	if !pressed || pipeMove.Forward == 0 && pipeMove.Side == 0 {
		t.Fatal("expected to touch the pipe switch")
	}
	s.Movers[0].Origin[1] = -4
	s.Self = fact1PipeApproach
	goal, ok = p.campaignGoal(s)
	if !ok || goal != fact1PipeApproach {
		t.Fatalf("want route to the opened pipe, got %v", goal)
	}
	s.Movers = append(s.Movers,
		quake.Mover{Model: 78, Origin: quake.Vec3{280, 500, 12}, Angles: quake.Vec3{0, 0, 270}, SolidKnown: true, Solid: 31},
		quake.Mover{Model: 79, Origin: quake.Vec3{280, 332, 12}, Angles: quake.Vec3{0, 0, 90}, SolidKnown: true, Solid: 31},
	)
	s.Self = quake.Vec3{240, 416, 40.125}
	enter, ok := p.fact1EnterPipe(s, quake.UserCmd{Msec: 100})
	if !ok || enter.Forward <= 0 || enter.Up != 0 {
		t.Fatal("wanted a slow grounded step into the verified water shaft")
	}
	s.Self = quake.Vec3{280, 416, -600}
	s.Movers = nil
	goal, ok = p.campaignGoal(s)
	if !ok || goal != fact1LavaBridgeSwitch {
		t.Fatalf("want route to the lava bridge switch, got %v", goal)
	}
	if route, found := p.fact1HazardDetour(s, goal); !found || len(route) == 0 {
		t.Fatal("expected a route from the water shaft to the lava bridge switch")
	}
	s.Self = fact1LavaBridgeSwitch
	s.Movers = []quake.Mover{{Model: 13, SolidKnown: true, Solid: 31}}
	bridgeMove, pressed := p.factoryExitButtonMove(s, quake.UserCmd{Msec: 100})
	if !pressed || bridgeMove.Forward == 0 && bridgeMove.Side == 0 {
		t.Fatal("expected to touch the lava bridge switch")
	}
	s.Movers[0].Origin[0] = -4
	goal, ok = p.campaignGoal(s)
	if !ok || goal != fact1LavaBridgeBoard {
		t.Fatalf("want route to the bridge approach, got %v", goal)
	}
	s.Self = fact1LavaBridgeBoard
	s.Frame = 690
	s.Movers = []quake.Mover{{Model: 88, Origin: quake.Vec3{864, 1000, -712}, Angles: quake.Vec3{0, 0, 350}, SolidKnown: true, Solid: 31}}
	for roll := 275.625; roll < 360; roll++ {
		bridge := s.Movers[0]
		bridge.Angles[2] = roll
		if g.TracePlayerWithMovers(s.Self, s.Self, false, []quake.Mover{bridge}).StartSolid {
			t.Fatalf("waiting position intersects the bridge at roll %.3f", roll)
		}
	}
	retry := p
	retrySnapshot := s
	retrySnapshot.Frame += 40
	retrySnapshot.Movers = []quake.Mover{
		{Model: 13, SolidKnown: true, Solid: 31},
		{Model: 88, Angles: quake.Vec3{0, 0, 275.625}, SolidKnown: true, Solid: 31},
	}
	if !retry.fact1LavaBridgePending(retrySnapshot) {
		t.Fatal("wanted to retry after the bridge returned to rest without aligning")
	}
	bridgeMove, ok = p.fact1CrossLavaBridge(s, quake.UserCmd{Forward: 100, Msec: 100})
	if !ok || bridgeMove.Forward != 0 || p.World.Command.MoveSource != "fact1_wait_lava_bridge" {
		t.Fatal("wanted a stationary wait while the bridge was rotating")
	}
	s.Movers[0].Angles[2] = 0
	s.Frame++
	bridgeMove, ok = p.fact1CrossLavaBridge(s, quake.UserCmd{Msec: 100})
	if !ok || bridgeMove.Forward <= 0 || bridgeMove.Up != 0 || p.World.Command.MoveSource != "fact1_cross_lava_bridge" {
		t.Fatalf("wanted to walk across the aligned and supported bridge, got %+v", bridgeMove)
	}
	s.Frame += 11
	if _, ok := p.fact1CrossLavaBridge(s, quake.UserCmd{Msec: 100}); !ok || p.World.Command.MoveSource != "fact1_wait_lava_bridge" {
		t.Fatal("must not start the crossing late in the alignment window")
	}
	s.Self = quake.Vec3{864, 1000, -671.875}
	goal, ok = p.campaignGoal(s)
	if !ok || goal != fact1LavaBridgeBoard {
		t.Fatal("wanted the crossing to stay in control past the far lip")
	}
	if _, ok := p.fact1CrossLavaBridge(s, quake.UserCmd{Msec: 100}); !ok || p.World.Command.MoveSource != "fact1_cross_lava_bridge" {
		t.Fatal("wanted to continue walking north past the far lip")
	}
	s.Self = quake.Vec3{864, fact1LavaBridgeFarBankY, -671.875}
	goal, ok = p.campaignGoal(s)
	if !ok || goal != fact1LavaDrain {
		t.Fatalf("want route to the drain on the far bank, got %v", goal)
	}
	s.Self = fact1LavaDrain
	s.Movers = []quake.Mover{{Model: 86, Angles: quake.Vec3{90, 0, 0}, SolidKnown: true, Solid: 31}}
	goal, ok = p.campaignGoal(s)
	if !ok || goal != fact1LadderSwitch {
		t.Fatalf("want route to the ladder switch after draining the basin, got %v", goal)
	}
	s.Self = fact1LadderSwitch
	s.Movers = []quake.Mover{{Model: 25, SolidKnown: true, Solid: 31}}
	ladderMove, pressed := p.factoryExitButtonMove(s, quake.UserCmd{Msec: 100})
	if !pressed || ladderMove.Forward == 0 && ladderMove.Side == 0 {
		t.Fatal("wanted a supported touch of the ladder switch")
	}
	s.Movers[0].Origin[1] = -4
	goal, ok = p.campaignGoal(s)
	if !ok || goal != fact1LaserSwitch {
		t.Fatalf("want route to the laser switch, got %v", goal)
	}
	route, ok := p.fact1HazardDetour(s, goal)
	if !ok || len(route) == 0 {
		t.Fatal("expected a route from the drained basin to the switch")
	}
	for _, wp := range route {
		if wp.Kind == 5 && (wp.ToArea == 1962 || wp.ToArea == 864) {
			t.Fatalf("route uses a disconnected or hazardous jump to area %d", wp.ToArea)
		}
	}
	s.Self = quake.Vec3{1431, 737.5, -671.875}
	route, ok = p.fact1HazardDetour(s, goal)
	if !ok {
		t.Fatal("wanted a route from the lift base")
	}
	foundSouthLanding := false
	for _, wp := range route {
		if wp.Kind == 5 && wp.ToArea == 907 && wp.Position[0] < 1300 {
			landing := wp.Position
			landing[2] += 1
			below := landing
			below[2] -= 4
			floor := g.TracePlayer(landing, below, false)
			foundSouthLanding = wp.Position[1] == 672
			if !floor.Valid || floor.StartSolid || floor.Fraction >= 1 || floor.Normal[2] < .7 {
				t.Fatalf("southern jump landing has no support at %v", landing)
			}
		}
	}
	if !foundSouthLanding {
		t.Fatal("wanted the corrected southern lift landing")
	}
	for i, wp := range route {
		if wp.Kind == 5 && wp.ToArea == 907 {
			p.World.Route = route[i:]
			break
		}
	}
	p.goalPoint = goal
	s.Self = quake.Vec3{1351.375, 641.125, -575.375}
	s.SelfVelocity = quake.Vec3{-88.875, 91.125, 0}
	s.OnGround = false
	p.World.Snapshot = s
	align, ok := p.fact1LiftGalleryJump(s, quake.UserCmd{Msec: 100})
	if !ok || align.Up != 0 || align.Forward <= 0 || align.Yaw <= 0 || align.Yaw >= 16384 || p.jump != nil {
		t.Fatalf("wanted to correct the westward slide before jumping, got %+v", align)
	}
	s.Self = quake.Vec3{1359.375, 663.875, -576.5}
	s.SelfVelocity = quake.Vec3{42.75, -1.125, 21.5}
	s.OnGround = true
	s.Gravity = 800
	p.World.Snapshot = s
	if _, ok := p.fact1LiftGalleryJump(s, quake.UserCmd{Msec: 100}); !ok || p.jump == nil {
		t.Fatal("wanted a checked jump from the aligned lift shelf")
	}
	p.jump = nil
	p.World.Route = []quake.Waypoint{{Kind: 2, ToArea: 901, Position: quake.Vec3{1240.9, 679, -590.85}}}
	s.Self = quake.Vec3{1199, 678.125, -587.875}
	s.SelfVelocity = quake.Vec3{}
	movers := s.Movers
	s.Movers = []quake.Mover{{Model: 90, SolidKnown: true, Solid: 31,
		Origin: quake.Vec3{1216, 644, -632}, Angles: quake.Vec3{0, 0, 270}}}
	p.World.Snapshot = s
	align, ok = p.fact1LiftGalleryJump(s, quake.UserCmd{Msec: 100})
	if !ok || align.Forward <= 0 || align.Up != 0 || p.jump != nil {
		t.Fatalf("wanted an eastward walk from the west end of the shelf, got %+v (%t), command %+v", align, ok, p.World.Command)
	}
	s.Movers = movers
	s.Self = quake.Vec3{1270.125, 676, -590.125}
	s.SelfVelocity = quake.Vec3{-77, 37.875, -4.625}
	p.World.Snapshot = s
	align, ok = p.fact1LiftGalleryJump(s, quake.UserCmd{Msec: 100})
	if !ok || align.Up != 0 || p.jump != nil {
		t.Fatalf("wanted a grounded approach for the second jump, got %+v", align)
	}
	s.Self = quake.Vec3{1246, 666, -588.7}
	s.SelfVelocity = quake.Vec3{}
	p.World.Snapshot = s
	jump, ok := p.fact1LiftGalleryJump(s, quake.UserCmd{Msec: 100})
	if !ok || p.jump == nil || jump.Up != 200 || jump.Msec != 25 || p.jump.landing[1] != 640 {
		t.Fatalf("wanted the checked uphill jump to the ladder landing, got %+v", jump)
	}
	p.jump = nil
	s.Self = fact1LaserSwitch
	s.SelfVelocity = quake.Vec3{}
	s.Movers = []quake.Mover{{Model: 56, SolidKnown: true, Solid: 31}}
	move, pressed := p.factoryExitButtonMove(s, quake.UserCmd{Msec: 100})
	if !pressed || move.Forward == 0 && move.Side == 0 {
		t.Fatal("expected to touch the laser switch")
	}
	s.Movers[0].Origin[1] = 4
	if goal, ok = p.campaignGoal(s); !ok || goal == fact1LaserSwitch {
		t.Fatalf("expected the factory exit after observing the switch pressed, got %v", goal)
	}
}

func TestFact1PipeShelfUsesSupportedRejoin(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "fact1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "fact1", Self: quake.Vec3{408, 301.125, -551.875}, OnGround: true, Health: 86}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit",
		Campaign: &CampaignDecision{State: "call_fact1_lava_bridge"},
		Route:    []quake.Waypoint{{Kind: 2, ToArea: 3035, Position: quake.Vec3{394, 303, -551.875}}}}}
	cmd := quake.UserCmd{Msec: 100, Buttons: 1}
	move, ok := p.fact1PipeShelfRejoin(s, cmd)
	if !ok || move.Forward >= 0 || move.Side >= 0 || move.Up != 0 || move.Buttons != cmd.Buttons {
		t.Fatalf("expected to walk toward the supported floor with the shot preserved, got %+v (%t)", move, ok)
	}
}

func TestFact1PipeBreatheLeavesTheOverhang(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "fact1")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{fact1PipeDescended: true, fact1PipeSubmergedAt: 200, World: World{Geometry: &g}}
	s := quake.Snapshot{Map: "fact1", Self: quake.Vec3{427, 330.625, -663.875}, Health: 48, Frame: 260}
	fire := quake.UserCmd{Msec: 100, Buttons: 1}
	move, ok := p.fact1PipeBreathe(s, fire)
	if !ok || move.Forward >= 0 || move.Buttons != fire.Buttons {
		t.Fatalf("want to swim west before rising while keeping fire, got %+v", move)
	}
	s.Self = quake.Vec3{365, 335, -663.875}
	move, ok = p.fact1PipeBreathe(s, fire)
	if !ok || move.Up <= 0 || move.Buttons != fire.Buttons {
		t.Fatalf("want to rise in the air pocket while keeping fire, got %+v", move)
	}
	s.Self = quake.Vec3{323.75, 559.25, -663.875}
	move, ok = p.fact1PipeBreathe(s, fire)
	if !ok || move.Forward <= 0 || move.Buttons != fire.Buttons {
		t.Fatalf("want to swim out of the northern overhang while keeping fire, got %+v", move)
	}
}

func TestFact1BridgeRampStepUsesTheMeasuredBSPFloor(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "fact1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "fact1", Self: quake.Vec3{977.875, 470.25, -543.875}, OnGround: true, Health: 79}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit",
		Campaign: &CampaignDecision{State: "call_fact1_lava_bridge"},
		Route:    []quake.Waypoint{{Kind: 2, ToArea: 1066, Position: quake.Vec3{989.0707397460938, 465, -533.9292602539062}}},
	}}
	move, ok := p.fact1BridgeRampStep(s, quake.UserCmd{Msec: 100})
	if !ok || move.Forward <= 0 || move.Up != 0 {
		t.Fatalf("want a grounded step towards the landing, got %+v", move)
	}
	p.World.Route[0].ToArea = 962
	if _, ok := p.fact1BridgeRampStep(s, quake.UserCmd{Msec: 100}); ok {
		t.Fatal("the ramp step must not override unrelated walking reaches")
	}
	s.Self = quake.Vec3{989.125, 464.625, -532.75}
	p.World.Route[0] = quake.Waypoint{Kind: 7, ToArea: 962, Position: quake.Vec3{999, 647, -524}}
	move, ok = p.fact1BridgeRampStep(s, quake.UserCmd{Msec: 100})
	if !ok || move.Forward <= 0 || move.Up != 0 || move.Yaw != 0 {
		t.Fatalf("want to finish climbing east before turning north, got %+v", move)
	}
	p.World.Route[0].Position = quake.Vec3{921, 647, -524}
	for _, start := range []quake.Vec3{{953, 635, -554.875}, {948, 547.625, -549.875}} {
		s.Self = start
		move, ok = p.fact1BridgeRampStep(s, quake.UserCmd{Msec: 100})
		if !ok || move.Forward <= 0 || move.Up != 0 || move.Yaw != -32768 {
			t.Fatalf("want to climb the west ramp from %v before turning north, got %+v", start, move)
		}
	}
	for _, start := range []quake.Vec3{{924.125, 580.375, -526}, {922.625, 569.25, -524.625}} {
		s.Self = start
		move, ok = p.fact1BridgeRampStep(s, quake.UserCmd{Msec: 100})
		if !ok || move.Forward <= 0 || move.Up != 0 || move.Yaw != 16384 {
			t.Fatalf("want to follow the west crest north from %v, got %+v", start, move)
		}
	}
	p.Nav, err = quake.LoadAAS(filepath.Join(root, "maps", "fact1.aas"))
	if err != nil {
		t.Fatal(err)
	}
	s.Self = quake.Vec3{924.125, 642.25, -526}
	s.Gravity = 800
	p.World.Snapshot = s
	p.goalPoint = fact1LavaBridgeSwitch
	if !p.planFact1BridgeCrestDrop(s) || p.jump.landing[1] < 672 {
		t.Fatal("wanted a checked walk-off onto the lower bank")
	}
}

func TestFact1PipeWaterJumpFacesTheOpenLedge(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "fact1")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit",
		Campaign: &CampaignDecision{State: "call_fact1_lava_bridge"},
		Route:    []quake.Waypoint{{Kind: 9, ToArea: 1886, Position: quake.Vec3{400, 495, -560}}},
	}}
	s := quake.Snapshot{Map: "fact1", Self: quake.Vec3{367.875, 496.125, -590.125}, Health: 100}
	move, ok := p.fact1PipeWaterJump(s, quake.UserCmd{Msec: 100, Buttons: 1})
	if !ok || move.Yaw >= 0 || move.Up <= 0 || move.Buttons&1 != 0 {
		t.Fatalf("want to face the diagonal water-jump opening, got %+v", move)
	}
}

func TestFact1LeaveDrainValveStepsDownToRoute(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "fact1")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit",
		Campaign: &CampaignDecision{State: "disable_fact1_lasers"},
		Route:    []quake.Waypoint{{Kind: 2, ToArea: 830, Position: quake.Vec3{1221.327, 1246.9, -672}}},
	}}
	s := quake.Snapshot{Map: "fact1", Self: quake.Vec3{1093.625, 1245.75, -663.875}, OnGround: true, Health: 48}
	cmd := quake.UserCmd{Msec: 100, Buttons: 1, Yaw: 8192}
	move, ok := p.fact1LeaveDrainValve(s, cmd)
	if !ok || move.Forward <= 0 || move.Side == 0 || move.Up != 0 ||
		move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw || p.World.Command.MoveSource != "fact1_leave_drain_valve" {
		t.Fatalf("wanted a supported eastward step with aim and fire preserved, got %+v, %v", move, ok)
	}
	s.Self = quake.Vec3{1136, 1245.75, -671.875}
	if _, ok := p.fact1LeaveDrainValve(s, cmd); ok {
		t.Fatal("wanted normal navigation to resume after leaving the valve")
	}
}

func TestFact1RespawnRepeatsPipeWhenLaserDoorIsLocked(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	p := Planner{Campaign: true, CampaignRoute: []string{"fact1", "fact2"}}
	p.setMap("fact1", root)
	p.fact1PipeOpened = true
	p.fact1PipeDescended = true
	p.fact1LavaBridgeCalledAt = 30
	p.fact1LavaBridgeCrossed = true
	p.fact1LavaDrained = true
	p.World.Snapshot = quake.Snapshot{Map: "fact1", Frame: 100, Health: 0}
	s := quake.Snapshot{Map: "fact1", Frame: 101, Self: quake.Vec3{-496, 192, 24.125}, OnGround: true, Health: 100}
	p.update(s, root)
	goal, ok := p.campaignGoal(s)
	if !ok || goal != fact1PipeApproach || !p.fact1LavaDrained || p.fact1LavaBridgeCrossed {
		t.Fatalf("want to repeat pipe traversal with lava still drained, got goal %v, drained=%t crossed=%t", goal, p.fact1LavaDrained, p.fact1LavaBridgeCrossed)
	}
}

func TestFact1DrainLiftCompletesOnSouthSlope(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	aas := filepath.Join(assets, "maps", "fact1.aas")
	if _, err := os.Stat(aas); os.IsNotExist(err) {
		t.Skip("requires fact1 BSP/AAS")
	}
	g, err := quake.LoadMap(assets, "fact1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(aas)
	if err != nil {
		t.Fatal(err)
	}
	board := quake.Waypoint{Model: 87, Rise: 122, ToArea: 822, ElevatorPhase: "board", Position: quake.Vec3{1431.7157, 744, -671}}
	exit := board
	exit.ElevatorPhase, exit.Position = "exit", quake.Vec3{1376, 670, -549}
	s := quake.Snapshot{Map: "fact1", Self: quake.Vec3{1373.875, 632.125, -561.875}, OnGround: true, Health: 46}
	p := Planner{Nav: nav, route: []quake.Waypoint{board, exit}, goalPoint: fact1LavaBridgeSwitch,
		elevator: &elevatorRide{model: board.Model, toArea: board.ToArea, exit: exit.Position, stage: "landing_probe"},
		World: World{Geometry: &g, Goal: "reach_level_exit", Snapshot: s,
			Campaign: &CampaignDecision{State: "call_fact1_lava_bridge"}}}
	p.elevatorCommand(quake.UserCmd{Msec: 100}, board)
	if p.elevator != nil || len(p.World.Route) == 0 || p.World.Route[0].Model == board.Model {
		t.Fatalf("expected the new route to continue off the grounded slope, got %s, %+v", p.World.Elevator, p.World.Route)
	}
}

func TestFact1GalleryRampWalkReplacesPrematureRunup(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "fact1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "fact1", Self: quake.Vec3{1170.25, 368.125, -71.875}, OnGround: true, Health: 100}
	p := Planner{jump: &jumpFlight{phase: 0}, World: World{Geometry: &g, Goal: "reach_level_exit",
		Campaign: &CampaignDecision{State: "call_fact1_gallery_platforms"},
		Route:    []quake.Waypoint{{Kind: 2, ToArea: 755, Position: quake.Vec3{1216, 336.9, -72}}}}}
	cmd := quake.UserCmd{Msec: 100, Buttons: 1}
	move, ok := p.fact1GalleryRampWalk(s, cmd)
	step := predictCombatGroundStep(s, move)
	if !ok || p.jump != nil || step == nil || step.Displacement[0] <= 0 || step.Displacement[1] >= 0 ||
		move.Up != 0 || move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw {
		t.Fatalf("expected a walk down the ramp with aim and fire preserved, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{1205.75, 339, -71.875}
	if _, ok := p.fact1GalleryRampWalk(s, cmd); !ok {
		t.Fatal("expected to continue past the upper edge of the bevel")
	}
}

func TestFact1GalleryLadderApproachesAndFacesBrush(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "fact1")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit",
		Campaign: &CampaignDecision{State: "disable_fact1_lasers"},
		Route:    []quake.Waypoint{{Kind: 6, Position: quake.Vec3{1216, 399, -400}}}}}
	s := quake.Snapshot{Map: "fact1", Self: quake.Vec3{1184.375, 400.125, -530.25}, Health: 27, OnGround: true}
	move, ok := p.fact1ClimbGalleryLadder(s, quake.UserCmd{Msec: 100})
	if !ok || move.Forward <= 0 || move.Yaw != 0 || move.Up != 0 {
		t.Fatalf("want a grounded approach to the ladder, got %+v", move)
	}
	s.Self = quake.Vec3{1174.625, 423.5, -520.5}
	move, ok = p.fact1ClimbGalleryLadder(s, quake.UserCmd{Msec: 100})
	if !ok || move.Forward <= 0 || move.Yaw >= 0 || move.Up != 0 {
		t.Fatalf("want a grounded southeast approach from the west slope, got %+v", move)
	}
	for _, start := range []quake.Vec3{{1248.375, 400.125, -529.5}, {1252, 402.125, -525.75}} {
		s.Self = start
		move, ok = p.fact1ClimbGalleryLadder(s, quake.UserCmd{Msec: 100})
		if !ok || move.Forward <= 0 || move.Yaw != -32768 || move.Up != 0 {
			t.Fatalf("from %v, want a grounded approach from the east lip, got %+v", start, move)
		}
	}
	s.Self = quake.Vec3{1216, 400, -545}
	move, ok = p.fact1ClimbGalleryLadder(s, quake.UserCmd{Msec: 100, Buttons: 1})
	if !ok || move.Yaw != -16384 || move.Pitch != -8192 || move.Forward <= 0 || move.Buttons&1 != 0 {
		t.Fatalf("want to face the ladder and climb, got %+v", move)
	}
}

func TestFact2FirstMachineWaitsForRaisedPlatformAndAlignsEast(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "fact2")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{fact2FirstMachinePressedAt: 25, World: World{
		Geometry: &g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: "approach_fact2_second_machine"},
	}}
	s := quake.Snapshot{Map: "fact2", Frame: 70, Self: quake.Vec3{1392.125, -1185.625, -39.875},
		Health: 100, Gravity: 800, OnGround: true,
		Movers: []quake.Mover{{Model: 54, SolidKnown: true, Solid: 31, Origin: quake.Vec3{0, 0, -106}}}}
	fire := quake.UserCmd{Msec: 100, Buttons: 1}
	stop, ok := p.fact2LeaveFirstMachine(s, fire)
	if !ok || stop.Forward != 0 || stop.Side != 0 || stop.Buttons != fire.Buttons {
		t.Fatalf("want a wait with aim and fire preserved while the platform is lowered, got %+v", stop)
	}
	s.Movers[0].Origin = quake.Vec3{}
	move, ok := p.fact2LeaveFirstMachine(s, fire)
	if !ok || move.Forward <= 0 || move.Side != 0 || move.Up != 0 || move.Buttons != fire.Buttons || move.Msec != 35 {
		t.Fatalf("want a short step east onto the approach lane, got %+v", move)
	}
	s.Self = quake.Vec3{1496.625, -1127.75, -39.875}
	move, ok = p.fact2LeaveFirstMachine(s, fire)
	if !ok || move.Forward >= 0 || move.Side <= 0 || move.Buttons != fire.Buttons || move.Msec != 35 {
		t.Fatalf("want a supported southwest rejoin from the north edge of the lane, got %+v", move)
	}
	s.Self = quake.Vec3{1448.75, -1453.125, -39.875}
	p.World.Navigation = "unreachable"
	move, ok = p.fact2LeaveFirstMachine(s, fire)
	if !ok || move.Forward >= 0 || move.Up != 0 || move.Buttons != fire.Buttons ||
		p.World.Command.MoveSource != "fact2_first_machine_south_rejoin" {
		t.Fatalf("want a supported westward step from the south floor, got %+v", move)
	}
}

func TestFact2ReturnToConveyorAfterLateRespawn(t *testing.T) {
	t.Setenv("Q2_FACT2_ENTRY_ROUTE", "1")
	g, n := loadMatrixLevel(t, "fact2")
	for _, i := range []int{4, 5, 6, 7} {
		p := Planner{Nav: n, World: World{Geometry: g}, fact2EntryLasersDisabled: true, fact2EntryLiftRidden: true, fact2EntryButtons: (1 << i) - 1}
		s := quake.Snapshot{Map: "fact2", Health: 100, OnGround: true, Self: quake.Vec3{605, -686.375, -167.875}}
		d := &CampaignDecision{}
		if goal, ok := p.fact2EntryGoal(s, d); !ok || goal != fact2EntryLiftDock || d.State != "ride_fact2_entry_lift" {
			t.Fatal(i, goal, d.State)
		}
		s.Self = quake.Vec3{641.875, -686.125, 24.125}
		goal, ok := p.fact2EntryGoal(s, d)
		if !ok || d.State != "rejoin_fact2_first_machine" {
			t.Fatal(i, goal, d.State)
		}
		if _, ok := n.Route(s.Self, goal); !ok {
			t.Fatal("unreachable lane", goal)
		}
		s.Self = goal
		if at, ok := p.fact2EntryGoal(s, d); !ok || d.State != "approach_fact2_second_machine" || at != fact2Controls[i].stand {
			t.Fatal(i, at, d.State)
		}
		s.Self = quake.Vec3{1290, -1453, -39.875}
		at, ok := p.fact2EntryGoal(s, d)
		if !ok || at != fact2Controls[i].stand {
			t.Fatal(i, at)
		}
		if _, ok := n.Route(s.Self, at); !ok {
			t.Fatal(i, "no onward route")
		}
	}
}

func TestFact2RejoinsFirstMachineAfterRespawn(t *testing.T) {
	t.Setenv("Q2_FACT2_ENTRY_ROUTE", "1")
	p := Planner{fact2EntryLasersDisabled: true, fact2EntryLiftRidden: true, fact2EntryButtons: 7}
	s := quake.Snapshot{Map: "fact2", Health: 100, OnGround: true,
		Self: quake.Vec3{605, -686.375, -167.875}}
	d := &CampaignDecision{}
	if goal, ok := p.fact2EntryGoal(s, d); !ok || d.State != "ride_fact2_entry_lift" || goal != fact2EntryLiftDock {
		t.Fatalf("want another lift ride from the entry floor, got %v, %q, %t", goal, d.State, ok)
	}
	s.Self = quake.Vec3{642.75, -686.375, 24.125}
	if goal, ok := p.fact2EntryGoal(s, d); !ok || d.State != "rejoin_fact2_first_machine" ||
		goal != (quake.Vec3{1448, -1172, -39.875}) {
		t.Fatalf("want the machine lane without returning to a pressed switch, got %v, %q, %t", goal, d.State, ok)
	}
	s.Self = quake.Vec3{1448, -1172, -39.875}
	if goal, ok := p.fact2EntryGoal(s, d); !ok || d.State != "approach_fact2_second_machine" || goal != fact2Controls[3].stand {
		t.Fatalf("want the second machine from the lower lane, got %v, %q, %t", goal, d.State, ok)
	}
	if p.fact2EntryButtons != 7 {
		t.Fatalf("respawn changed observed switch state: %b", p.fact2EntryButtons)
	}
	p.fact2EntryLiftRidden = false
	s.Self = quake.Vec3{1448.75, -1453.125, -39.875}
	if goal, ok := p.fact2EntryGoal(s, d); !ok || d.State != "approach_fact2_second_machine" || goal != fact2Controls[3].stand {
		t.Fatalf("want the second machine after landing on its approach, got %v, %q, %t", goal, d.State, ok)
	}
}
