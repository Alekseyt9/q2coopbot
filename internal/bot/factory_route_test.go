package bot

import (
	"os"
	"path/filepath"
	"testing"

	"q2coopbot/internal/quake"
)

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
	if !ok || goal != fact1LaserSwitch {
		t.Fatalf("want route to the laser switch, got %v", goal)
	}
	route, ok := p.fact1HazardDetour(s, goal)
	if !ok || len(route) == 0 {
		t.Fatal("expected a route from the water shaft to the switch")
	}
	for _, wp := range route {
		if wp.Kind == 5 && wp.ToArea == 1962 {
			t.Fatal("route uses the gap that feeds into the active beam")
		}
	}
	s.Self = fact1LaserSwitch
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
