package bot

import (
	"os"
	"q2coopbot/internal/quake"
	"testing"
	"time"
)

func TestBase1ExitCrouchesOntoNextTread(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires base1 BSP")
	}
	g, err := quake.LoadMap(root, "base1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base1", Health: 97, OnGround: true, Ducked: true,
		Self: quake.Vec3{-1761.75, 1736.125, -7.875}}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit",
		Campaign: &CampaignDecision{Exit: &quake.MapExit{Model: 27}},
		Route:    []quake.Waypoint{{Kind: 2, ToArea: 1343}}}}
	fire := quake.UserCmd{Msec: 100, Buttons: 1}
	for _, ducked := range []bool{false, true} {
		s.Ducked = ducked
		move, ok := p.base1ExitCrouchedTread(s, fire)
		if !ok || move.Side >= 0 || move.Up >= 0 || move.Yaw != fire.Yaw || move.Buttons != fire.Buttons {
			t.Fatalf("expected a supported crouched step north that preserves aim and fire, got %+v (%t)", move, ok)
		}
	}
}

func TestBase2ClosedExitFlapClimbsBevel(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/maps/base2.aas"); os.IsNotExist(err) {
		t.Skip("requires base2 BSP")
	}
	g, err := quake.LoadMap(assets, "base2")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base2", Frame: 14138, Health: 46, Gravity: 800, OnGround: true, PMStateKnown: true, PMFlags: 4,
		Self: quake.Vec3{-874.625, 97, -127.875}, Movers: []quake.Mover{
			{ID: 47, Model: 47, Solid: 31, SolidKnown: true, Origin: quake.Vec3{-888, 180, -156}},
			{ID: 48, Model: 48, Solid: 31, SolidKnown: true, Origin: quake.Vec3{-888, 12, -156}},
			{ID: 46, Model: 46, Solid: 31, SolidKnown: true},
		}}
	p := Planner{campaignExitOverride: 38, World: World{Geometry: &g, Goal: "approach_button"}, button: &buttonTask{buttonModel: 46}}
	cmd := quake.UserCmd{Yaw: 28289, Msec: 100, Buttons: 1}
	move, ok := p.stepBase2ExitFlap(s, cmd)
	if !ok || move.Forward == 0 && move.Side == 0 || move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw {
		t.Fatalf("expected to climb the bevel without losing the shot, got %+v and %t", move, ok)
	}
	s.Self = quake.Vec3{-898.5, 91.75, -127.875}
	move, ok = p.stepBase2ExitFlap(s, cmd)
	if !ok || move.Forward == 0 && move.Side == 0 || move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw {
		t.Fatalf("expected to cross north from the south flap, got %+v and %t", move, ok)
	}
}

func TestBase2PoolRimUsesVerifiedWaterLanding(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/maps/base2.aas"); os.IsNotExist(err) {
		t.Skip("requires base2 BSP/AAS")
	}
	g, err := quake.LoadMap(assets, "base2")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(assets + "/maps/base2.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base2", Self: quake.Vec3{-96, 90.375, 24.125}, Health: 27, Gravity: 800, OnGround: true,
		Movers: []quake.Mover{{ID: 7, Model: 7, Solid: 31, SolidKnown: true},
			{ID: 40, Model: 40, Solid: 31, SolidKnown: true, Origin: quake.Vec3{450, -958, -18}}}}
	p := Planner{Nav: nav, goalPoint: quake.Vec3{-884, 96, -407.875}, campaignExitOverride: 38,
		World: World{Geometry: &g, Goal: "reach_level_exit", Snapshot: s, Campaign: &CampaignDecision{Exit: &quake.MapExit{Model: 38}}}}
	if !p.planBase2PoolWalkOff(s) || p.jump == nil || p.jump.expectedDamage != 0 ||
		p.jump.landing != (quake.Vec3{-121, 90.375, -167.875}) {
		t.Fatalf("want a verified damage-free route into the pool, got %+v", p.jump)
	}
	if base2PoolCushionsDrop(&g, s.Self) {
		t.Fatal("the dry rim qualified for the water damage estimate")
	}
}

func TestBase2LowerExitRejoinsFromBevel(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/maps/base2.aas"); os.IsNotExist(err) {
		t.Skip("requires base2 BSP/AAS")
	}
	g, err := quake.LoadMap(assets, "base2")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(assets + "/maps/base2.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base2", Self: quake.Vec3{-627.25, 75.5, -139.375}, Health: 47,
		OnGround: true, PMStateKnown: true, PMFlags: 4, Gravity: 800, Frame: 5821}
	p := Planner{Campaign: true, campaignExitOverride: 38, goalPoint: quake.Vec3{-884, 96, -407.875}, Nav: nav,
		World: World{Geometry: &g, Goal: "reach_level_exit", Navigation: "unreachable",
			Campaign: &CampaignDecision{Exit: &quake.MapExit{Model: 38}}}}
	cmd := quake.UserCmd{Msec: 100, Buttons: 1}
	move, ok := p.rejoinBase2LowerExit(s, cmd)
	if !ok || move.Side >= 0 || move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw {
		t.Fatalf("expected a verified northward move onto the exit route, got %+v and %t", move, ok)
	}
	s.Self = quake.Vec3{-436.75, 306.875, -139.125}
	p.routeKnown = true
	if move, ok := p.rejoinBase2LowerExit(s, cmd); !ok || move.Forward <= 0 ||
		move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw || p.routeKnown {
		t.Fatalf("expected a supported eastward step off the disconnected bevel, got %+v and %t", move, ok)
	}
	p.World.Campaign.State = "approach_exit"
	s.Ducked, s.PMFlags = true, 5
	s.Movers = []quake.Mover{{ID: 344, Model: 53, Solid: 31, SolidKnown: true}}
	for _, dest := range []string{"base3$base2a", "base3$base2b"} {
		p.World.Campaign.Exit.Destination = dest
		for _, origin := range []quake.Vec3{{55.125, -213.75, 8.125}, {136.875, -216.25, 8.125}} {
			s.Self, p.routeKnown = origin, true
			if move, ok := p.rejoinBase2PoolHall(s, cmd); !ok || move.Side >= 0 || move.Up >= 0 || move.Buttons != cmd.Buttons || p.routeKnown {
				t.Fatalf("expected to crouch north onto the %s exit route from %v, got %+v and %t", dest, origin, move, ok)
			}
		}
	}
}

func TestBase2DeepExitStartsVerifiedDropAtEntry(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("requires base2 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "base2")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(root + "/maps/base2.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base2", Frame: 1000, Health: 51, Gravity: 800, OnGround: true, Self: quake.Vec3{-881.5, 142.125, -127.875}, Movers: []quake.Mover{
		{Model: 46, Origin: quake.Vec3{-4, 0, 0}}, {Model: 12},
		{Model: 47, Origin: quake.Vec3{-888, 180, -156}, Angles: quake.Vec3{0, 0, 270}},
		{Model: 48, Origin: quake.Vec3{-888, 12, -156}, Angles: quake.Vec3{0, 0, 90}},
	}}
	route := []quake.Waypoint{{Kind: 7, ToArea: 1971, Position: quake.Vec3{-888, 137, -128}}, {Kind: 7, ToArea: 1971, Position: quake.Vec3{-888, 135, -376}}, {Kind: 2, ToArea: 1988, Position: quake.Vec3{-892, 128.92929077148438, -384.0707092285156}}}
	now := time.Now()
	p := &Planner{Campaign: true, Nav: n, hasGoal: true, goalPoint: quake.Vec3{-884, 96, -407.875}, World: World{Geometry: &g, Snapshot: s, Map: s.Map, Goal: "reach_level_exit", Navigation: "ready", Route: route, Updated: now}}
	cmd := p.commandAt(quake.UserCmd{}, now)
	if p.jump == nil || !p.jump.drop || p.World.Command.LimitReason != "drop_prepare" {
		t.Fatalf("deep exit stopped: cmd=%+v decision=%+v jump=%+v", cmd, p.World.Command, p.jump)
	}
}

func TestBase2CampaignFallsThroughAlternateExit(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("requires base2 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "base2")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(root + "/maps/base2.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base2", Frame: 800, Health: 28, Gravity: 800, OnGround: true, Self: quake.Vec3{96, -213.25, 8.125}, Movers: []quake.Mover{{Model: 53}}}
	p := &Planner{Campaign: true, CampaignRoute: []string{"base1", "base2", "base3"}, campaignRouteIndex: 1, Nav: n, World: World{Map: "base2", Geometry: &g, Goal: "reach_level_exit"}}
	p.discoverCampaignDependency(s, 0, -1)
	goal, _ := p.campaignGoal(s)
	if _, ok := p.campaignDependencyRoute(s, goal); ok {
		t.Fatal("locked door route accepted")
	}
	goal, ok := p.campaignGoal(s)
	if !ok || p.campaignDependency != nil || p.campaignExitOverride != 38 || p.World.Campaign.Exit.Destination != "base3$base2a" || p.World.Campaign.ExitApproach != "fall_through_trigger" || goal[2] > -400 {
		t.Fatal("falling exit ignored", p.World.Campaign, goal)
	}
	if route, ok := p.campaignDependencyNavigator(s).Route(s.Self, goal); !ok || len(route) == 0 {
		t.Fatal("fallback not reachable without door53")
	}
	p.campaignExitOverride, p.campaignExitBlock = 0, nil
	p.discoverCampaignDependency(s, 0, -1)
	p.campaignDependency.State = "activation_route_unavailable"
	s.Health = 10
	p.campaignGoal(s)
	if p.campaignExitOverride != 0 {
		t.Fatal("lethal descent accepted")
	}
}

func TestBase2ChoosesAlternateExitBeforeReachingClosedGate(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("requires base2 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "base2")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(root + "/maps/base2.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base2", Frame: 4976, Health: 29, Gravity: 800, OnGround: true,
		Self: quake.Vec3{85.875, 16.125, 8.125}, Movers: []quake.Mover{{ID: 344, Model: 53, Solid: 31, SolidKnown: true}}}
	for _, trial := range []struct {
		name string
		open bool
		hp   int16
		exit int
	}{{"closed", false, 29, 38}, {"open", true, 29, 37}, {"unsafe_drop", false, 10, 37}} {
		t.Run(trial.name, func(t *testing.T) {
			at := s
			at.Health = trial.hp
			if trial.open {
				at.Movers = nil
			}
			p := &Planner{Campaign: true, CampaignRoute: []string{"base1", "base2", "base3"}, campaignRouteIndex: 1,
				Nav: n, World: World{Map: s.Map, Geometry: &g, Goal: "reach_level_exit"}}
			goal, ok := p.campaignGoal(at)
			if !ok || p.World.Campaign.Exit.Model != trial.exit {
				t.Fatalf("exit = %+v, goal %v, want model %d", p.World.Campaign.Exit, goal, trial.exit)
			}
			if trial.exit == 38 {
				if _, ok := p.campaignDependencyNavigator(at).Route(at.Self, goal); !ok {
					t.Fatal("alternate route still requires the closed gate")
				}
			}
		})
	}
}

func TestBase2AlternateExitRejoinsRouteAfterRespawn(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("requires base2 BSP/AAS")
	}
	p := &Planner{Campaign: true, CampaignRoute: []string{"base1", "base2", "base3"}, campaignRouteIndex: 1}
	p.setMap("base2", root)
	p.campaignExitOverride = 38
	p.campaignExitBlock = &CampaignDependency{DoorModel: 53}
	s := quake.Snapshot{Map: "base2", Frame: 6000, Health: 34, Gravity: 800, OnGround: true,
		Self: quake.Vec3{848, 2292, -231.875}}
	if _, ok := p.campaignDependencyNavigator(s).Route(s.Self, quake.Vec3{-884, 96, -407.875}); ok {
		t.Fatal("snapshot no longer represents a disconnected spawn")
	}
	p.update(s, root)
	if p.World.Navigation != "ready" || len(p.World.Route) == 0 || p.World.Route[0].Position[0] >= s.Self[0] ||
		p.World.Campaign.Exit.Model != 38 {
		t.Fatalf("no westward rejoin to the lower exit: navigation %q, campaign %+v, route %v", p.World.Navigation, p.World.Campaign, p.World.Route)
	}
}

func TestBase2LowerExitCornerEscapesRaisedFlap(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("requires base2 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "base2")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(root + "/maps/base2.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base2", Frame: 900, Health: 100, Gravity: 800, OnGround: true, Self: quake.Vec3{-830.75, 167.5, -131.875}, Movers: []quake.Mover{
		{Model: 46, Origin: quake.Vec3{-4, 0, 0}}, {Model: 12},
		{Model: 47, Origin: quake.Vec3{-888, 180, -156}, Angles: quake.Vec3{0, 0, 270}},
		{Model: 48, Origin: quake.Vec3{-888, 12, -156}, Angles: quake.Vec3{0, 0, 90}},
	}}
	goal := quake.Vec3{-884, 96, -407.875}
	route, ok := n.Route(s.Self, goal)
	if !ok || len(route) == 0 {
		t.Fatal("missing exit route")
	}
	p := &Planner{Nav: n, goalPoint: goal, World: World{Map: "base2", Geometry: &g, Goal: "reach_level_exit", Route: route}}
	dx, dy, ok := p.regroupCornerStep(s, quake.Vec3{-838, 169, -128})
	if !ok {
		t.Fatal("all corner steps rejected")
	}
	end := s.Self
	end[0] += dx
	end[1] += dy
	if g.MoverHullClear(s.Movers[2], s.Self, end) || !g.MoverHullEscapeClear(s.Movers[2], s.Self, end) {
		t.Fatal("step did not escape the observed raised flap", dx, dy)
	}
	if !p.planCornerDetour(s) || len(p.cornerDetour) < 2 {
		t.Fatal("no bounded grounded path around raised flap")
	}
	at := s.Self
	for _, waypoint := range p.cornerDetour {
		if _, ok := p.cornerGroundStep(s, at, waypoint); !ok {
			t.Fatal("detour contains an unsafe segment", at, waypoint)
		}
		at = waypoint
	}
	if !p.cornerWalkOffFrom(s, at) {
		t.Fatal("detour did not end at a verified descent")
	}
	s.Health = 10
	if p.cornerWalkOffFrom(s, at) {
		t.Fatal("dangerous descent accepted at low health")
	}
	s.Health = 100
	path := append([]quake.Vec3(nil), p.cornerDetour...)
	observed := s
	observed.Self = path[0]
	observed.Self[2] += 4 // Native hull rests on the adjacent upper tread.
	if _, ok := p.cornerDetourCommand(observed, quake.UserCmd{}); !ok || len(p.cornerDetour) >= len(path) {
		t.Fatal("upper-tread observation did not advance the detour")
	}
	p.cornerDetour = path
	if _, ok := p.cornerGroundStep(s, quake.Vec3{-803.75, 141.75, -131.875}, quake.Vec3{-811.75, 135.75, -127.875}); !ok {
		t.Fatal("native stair edge support rejected")
	}
	// A pose change invalidates the pending step rather than executing a
	// path computed for an old bridge orientation.
	s.Movers[2].Origin = p.cornerDetour[0]
	s.Movers[2].Angles = quake.Vec3{}
	cmd, _ := p.cornerDetourCommand(s, quake.UserCmd{})
	if cmd.Forward != 0 || cmd.Side != 0 || len(p.cornerDetour) != 0 {
		t.Fatal("changed mover pose did not invalidate the detour")
	}
}
func TestBase2ExitFollowsLowStairTreads(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	g, err := quake.LoadMap(root, "base2")
	if os.IsNotExist(err) {
		t.Skip("requires base2 BSP")
	}
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base2", Health: 16, OnGround: true, Self: quake.Vec3{-63, 595.625, -39.875}}
	p := &Planner{World: World{Geometry: &g, Goal: "reach_level_exit",
		Campaign: &CampaignDecision{Exit: &quake.MapExit{Model: 38}},
		Route: []quake.Waypoint{
			{Position: quake.Vec3{-79.1, 593, -40}, Kind: 2, ToArea: 1162},
			{Position: quake.Vec3{-84, 593, -56}, Kind: 2, ToArea: 1162},
		}}}
	move, ok := p.base2ExitStairStep(s, quake.UserCmd{Msec: 100})
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] >= 0 || p.World.Command.LimitReason != "base2_exit_stair_step" {
		t.Fatalf("expected a short supported step down the stairs: %+v %t", move, ok)
	}
	s.Self = quake.Vec3{31.125, 598.375, 8.125}
	p.World.Route[0] = quake.Waypoint{Position: quake.Vec3{16.9, 585, 8}, Kind: 2, ToArea: 1157}
	p.World.Route[1] = quake.Waypoint{Position: quake.Vec3{12, 585, -8}, Kind: 2, ToArea: 1157}
	move, ok = p.base2ExitStairStep(s, quake.UserCmd{Msec: 100})
	step = predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] >= 0 {
		t.Fatalf("expected to enter the same stairs from the upper tread: %+v %t", move, ok)
	}
	s.Self = quake.Vec3{-45.875, 615.25, -23.875}
	p.World.Route[0] = quake.Waypoint{Position: quake.Vec3{-47.1, 593, -24}, Kind: 2, ToArea: 1160}
	p.World.Route[1] = quake.Waypoint{Position: quake.Vec3{-52, 593, -40}, Kind: 2, ToArea: 1160}
	move, ok = p.base2ExitStairStep(s, quake.UserCmd{Msec: 100})
	step = predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] >= 0 || step.Displacement[1] >= 0 {
		t.Fatalf("expected to step back onto the stair treads from the northern lip: %+v %t", move, ok)
	}
}
func TestBase2ClosedGateRecoveryUsesKitOnReachableSide(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("requires base2 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "base2")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(root + "/maps/base2.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{
		Map: "base2", Frame: 2401, Self: quake.Vec3{83.375, -215.5, 8.125},
		Health: 18, OnGround: true,
		Movers:  []quake.Mover{{Model: 53, Solid: 31, SolidKnown: true}},
		Pickups: []quake.Object{{Class: "item_health", Origin: quake.Vec3{32, -376, -.875}, HealthAmount: 10}},
	}
	p := &Planner{Campaign: true, campaignDestination: "base3", Nav: n,
		World: World{Geometry: &g, Snapshot: s, Goal: "recover_health"},
	}
	goal, ok := p.healthGoal(s)
	if !ok || goal[0] != 152 || goal[1] != -8 {
		t.Fatalf("recovery selected %v, found %t", goal, ok)
	}
	p.campaignDependency = &CampaignDependency{DoorModel: 53}
	if route, ok := p.campaignDependencyRoute(s, goal); !ok || len(route) == 0 || route[0].Position[1] <= s.Self[1] {
		t.Fatalf("no route away from the closed gate: %v", route)
	}
	p.abandonHealthGoal(s, goal)
	if _, ok := p.base2ClosedGateHealth(s); ok {
		t.Fatal("abandoned kit immediately retried")
	}
	s.Frame += 200
	s.Self = quake.Vec3{152.75, -3.75, 8.125}
	if _, ok := p.base2ClosedGateHealth(s); ok {
		t.Fatal("missing kit selected within pickup range")
	}
	s.Self = quake.Vec3{83.375, -215.5, 8.125}
	if _, ok := p.base2ClosedGateHealth(s); ok {
		t.Fatal("missing kit selected again after leaving the corridor")
	}
	s.Pickups = append(s.Pickups, quake.Object{Class: "item_health", Origin: quake.Vec3{152, -8, -.875}, HealthAmount: 25})
	if _, ok := p.base2ClosedGateHealth(s); !ok {
		t.Fatal("new observation did not make the kit eligible again")
	}
	s.Frame += 200
	s.Movers[0].Origin[2] = 100
	if _, ok := p.base2ClosedGateHealth(s); ok {
		t.Fatal("open gate triggered the recovery detour")
	}
}
