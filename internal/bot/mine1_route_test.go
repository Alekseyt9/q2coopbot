package bot

import (
	"os"
	"path/filepath"
	"testing"

	"q2coopbot/internal/quake"
)

func TestMine1OperationsLiftUsesUpperCorridor(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	g, err := quake.LoadMap(root, "mine1")
	if err != nil {
		t.Skipf("requires mine1 BSP: %v", err)
	}
	nav, err := quake.LoadAAS(filepath.Join(root, "maps", "mine1.aas"))
	if err != nil {
		t.Skipf("requires mine1 AAS: %v", err)
	}
	board := quake.Waypoint{Position: quake.Vec3{-2182.676, -1232, 161}, Model: 21, Rise: 558, ToArea: 2813}
	ride := &elevatorRide{model: 21, toArea: 2813, gate: board.Position, exit: quake.Vec3{-2202, -1232, 723}, stage: "ride"}
	s := quake.Snapshot{Map: "mine1", Self: quake.Vec3{-2284.875, -1228.375, 216.125}, Health: 100, OnGround: true,
		Movers: []quake.Mover{{Model: 21, Origin: quake.Vec3{0, 0, -508}}}}
	p := Planner{Nav: nav, elevator: ride, goalPoint: mine1OperationsSwitch, World: World{Geometry: &g, Snapshot: s}}
	if move := p.elevatorCommand(quake.UserCmd{Msec: 100}, board); ride.stage != "ride" || move.Forward != 0 || move.Side != 0 || move.Up >= 0 {
		t.Fatalf("expected to ride almost to the upper stop, got %+v and stage %s", move, ride.stage)
	}
	model, _ := g.Model(21)
	lift := quake.Mover{Model: 21}
	ride.stage = "landing_probe"
	s.Self = quake.Vec3{-2168.125, -1231.875, 720.125}
	if route, ok := p.mine1OperationsLiftLanding(s, ride, model, lift); !ok || len(route) == 0 {
		t.Fatalf("expected an onward route from the grounded upper corridor, got %v", route)
	}
	s.Self[2] = 152.125
	if _, ok := p.mine1OperationsLiftLanding(s, ride, model, lift); ok {
		t.Fatal("the lower floor must not complete the lift ride")
	}
}

func TestMine1OperationsRouteAvoidsRetractedBridge(t *testing.T) {
	nav, err := quake.LoadAAS("../../workspace/runtime/q2go/baseq2/maps/mine1.aas")
	if err != nil {
		t.Skipf("requires mine1 AAS: %v", err)
	}
	p := Planner{Nav: nav}
	s := quake.Snapshot{Map: "mine1", Self: quake.Vec3{-2168.125, -1231.875, 720.125},
		Movers: []quake.Mover{{Model: 67, Origin: quake.Vec3{0, -298, 0}, Solid: 31, SolidKnown: true}}}
	route, ok := p.mine1BridgeNavigator(s).Route(s.Self, mine1OperationsSwitch)
	if !ok || len(route) == 0 {
		t.Fatal("expected an alternate route to the operations switch")
	}
	for _, waypoint := range route {
		if waypoint.ToArea == 2118 {
			t.Fatal("route uses the missing bridge floor")
		}
	}
	route, ok = p.mine1BridgeNavigator(s).Route(mine1OperationsSwitch, quake.Vec3{-976, 592, -151.875})
	if !ok || len(route) == 0 {
		t.Fatal("expected an alternate route from the switch to the exit")
	}
	for _, waypoint := range route {
		if waypoint.ToArea == 2118 {
			t.Fatal("exit route uses the missing bridge floor")
		}
	}
	s.Movers[0].Origin = quake.Vec3{}
	if p.mine1BridgeNavigator(s) != nav {
		t.Fatal("an observed extended bridge should remain available")
	}
}

func TestMine1EntrySlopeRejoinsOperationsRoute(t *testing.T) {
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "mine1")
	if err != nil {
		t.Skipf("requires mine1 BSP: %v", err)
	}
	s := quake.Snapshot{Map: "mine1", Self: quake.Vec3{-1324.625, -2792.875, 127.125}, Health: 100, OnGround: true}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit",
		Campaign: &CampaignDecision{State: "start_mine1_operations"}}}
	if move, ok := p.mine1EntrySlope(s, quake.UserCmd{Msec: 100}); !ok || move.Forward >= 0 || move.Up != 0 {
		t.Fatalf("expected a supported westward step toward the operations route, got %+v (%t)", move, ok)
	}
}

func TestMine1OperationsDetourDescendsRamp(t *testing.T) {
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "mine1")
	if err != nil {
		t.Skipf("requires mine1 BSP: %v", err)
	}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit",
		Campaign: &CampaignDecision{State: "start_mine1_operations"}}}
	s := quake.Snapshot{Map: "mine1", Self: quake.Vec3{-510.25, -218.875, 792.125}, Health: 100, OnGround: true}
	cmd := quake.UserCmd{Msec: 100}
	if move, ok := p.mine1OperationsDetourRamp(s, cmd); !ok || move.Forward <= 0 || move.Up != 0 {
		t.Fatalf("expected a supported descent at the start of the ramp, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{-419.125, -218, 744.125}
	if move, ok := p.mine1OperationsDetourRamp(s, cmd); !ok || move.Forward <= 0 || move.Side <= 0 || move.Up != 0 {
		t.Fatalf("expected to follow the ramp around the bend, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{-371, -254, 722.125}
	if move, ok := p.mine1OperationsDetourRamp(s, cmd); !ok || move.Forward <= 0 || move.Up != 0 {
		t.Fatalf("expected to descend along the lower part of the ramp, got %+v (%t)", move, ok)
	}
}

func TestMine1ExitApproachStepsDownAndFacesTrigger(t *testing.T) {
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "mine1")
	if err != nil {
		t.Skipf("requires mine1 BSP: %v", err)
	}
	exit := quake.MapExit{Model: 57, Min: quake.Vec3{-1056, 588, -160}, Max: quake.Vec3{-896, 596, -52}, Center: quake.Vec3{-976, 592, -106}}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: "approach_exit", Exit: &exit}}}
	s := quake.Snapshot{Map: "mine1", Self: quake.Vec3{-950.5, 367.125, -134.375}, Health: 95, OnGround: true}
	cmd := quake.UserCmd{Msec: 100}
	if move, ok := p.mine1ExitApproach(s, cmd); !ok || move.Side >= 0 || move.Up != 0 {
		t.Fatalf("expected a supported walk down the borehole ledge, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{-976, 592, -151.875}
	if move, ok := p.mine1ExitApproach(s, cmd); !ok || move.Yaw != 16384 || move.Forward != 0 || move.Side != 0 {
		t.Fatalf("expected to face north in the exit, got %+v (%t)", move, ok)
	}
}

func TestMine1ConveyorDescentKeepsGroundSupport(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "mine1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "mine1", Self: quake.Vec3{-1481.5, -1558, 171.375}, Health: 37, OnGround: true}
	target := quake.Vec3{-1525.490234375, -1559.9381103515625, 150.31617736816406}
	p := Planner{campaignDestination: "mine2", World: World{
		Geometry: &g, Goal: "reach_level_exit", Route: []quake.Waypoint{{Position: target, Kind: 2, ToArea: 3435}},
	}}
	cmd := quake.UserCmd{Msec: 100}
	move, ok := p.mine1ConveyorDescent(s, cmd, target)
	if !ok || move.Forward <= 0 || move.Up != 0 {
		t.Fatalf("want a grounded step westward, got %+v, %v", move, ok)
	}
	if _, ok := p.mine1ConveyorDescent(s, cmd, quake.Vec3{-1490, -1600, 152}); ok {
		t.Fatal("a command off the conveyor must not use this descent")
	}
}

func TestMine1PressesOperationsSwitchBeforeRoutingToBorehole(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "mine1")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{Campaign: true, CampaignRoute: []string{"mine1", "mine2"},
		World: World{Geometry: &g, Goal: "reach_level_exit"}}
	s := quake.Snapshot{Map: "mine1", Self: mine1OperationsSwitch, Health: 100, OnGround: true,
		Movers: []quake.Mover{{Model: 65, SolidKnown: true, Solid: 31}}}
	if point, ok := p.campaignGoal(s); !ok || point != mine1OperationsSwitch {
		t.Fatalf("want the operations switch, got %v", point)
	}
	if _, ok := p.mine1OperationsMove(s, quake.UserCmd{Msec: 100}); !ok {
		t.Fatal("expected to touch the operations switch")
	}
	s.Movers[0].Origin[0] = -4
	if point, ok := p.campaignGoal(s); !ok || point == mine1OperationsSwitch {
		t.Fatalf("expected the exit after observing the switch pressed, got %v", point)
	}
}
