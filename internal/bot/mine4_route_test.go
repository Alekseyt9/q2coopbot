package bot

import (
	"testing"

	"q2coopbot/internal/quake"
)

func TestMine4RailApproachLeavesNativeLanding(t *testing.T) {
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "mine4")
	if err != nil {
		t.Skipf("requires mine4 BSP: %v", err)
	}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit",
		Campaign: &CampaignDecision{State: mine4RailSwitchState}}}
	s := quake.Snapshot{Map: "mine4", Self: quake.Vec3{-1332.125, -1140, -4.375}, Health: 98, OnGround: true}
	fire := quake.UserCmd{Pitch: 300, Buttons: 1, Msec: 100}
	if move, ok := p.mine4RailApproach(s, fire); !ok || move.Forward >= 0 || move.Pitch != fire.Pitch || move.Buttons != fire.Buttons {
		t.Fatalf("want a supported westbound step on the native landing, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{-1610, -1134, -47.875}
	if move, ok := p.mine4RailApproach(s, fire); !ok || move.Forward >= 0 {
		t.Fatalf("want to continue across the bridge, got %+v (%t)", move, ok)
	}
	s.Movers = []quake.Mover{{Model: 22, Angles: quake.Vec3{59, 0, 0}, SolidKnown: true, Solid: 31}}
	if goal, state, ok := p.mine4RailGoal(s); !ok || goal != mine4RailBoard || state != mine4RailBoardState {
		t.Fatalf("want to return to the cart after observing the lever move, got %v in %s", goal, state)
	}
}

func TestMine4CavernRimStaysOnTheUpperShelf(t *testing.T) {
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "mine4")
	if err != nil {
		t.Skipf("requires mine4 BSP: %v", err)
	}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: mine4CavernDescentState}}}
	s := quake.Snapshot{Map: "mine4", Self: quake.Vec3{-1089.625, -840.625, 394.125}, Health: 100, OnGround: true}
	cmd := quake.UserCmd{Msec: 100, Buttons: 1}
	for range 100 {
		move, ok := p.mine4RailApproach(s, cmd)
		if !ok || move.Buttons != cmd.Buttons {
			t.Fatalf("want checked movement while preserving fire at %v, got %+v (%t)", s.Self, move, ok)
		}
		if move.Forward == 0 && move.Side == 0 {
			if quake.Horizontal(s.Self, quake.Vec3{-536, -514, 392}) > 2 {
				t.Fatalf("stopped short of the rim at %v", s.Self)
			}
			return
		}
		step, ok := p.bunk1SupportedRouteStep(s.Self, quake.Vec3{float64(move.Forward), -float64(move.Side), -80}, nil, nil)
		if !ok {
			t.Fatalf("unverified floor from %v with %+v", s.Self, move)
		}
		s.Self = step
	}
	t.Fatalf("did not reach the rim, ended at %v", s.Self)
}

func TestMine4CavernDropUsesShelfUnderTheRim(t *testing.T) {
	root := "../../workspace/runtime/q2go/baseq2"
	g, err := quake.LoadMap(root, "mine4")
	if err != nil {
		t.Skipf("requires mine4 BSP: %v", err)
	}
	navigator, err := quake.LoadAAS(root + "/maps/mine4.aas")
	if err != nil {
		t.Skipf("requires mine4 AAS: %v", err)
	}
	s := quake.Snapshot{Map: "mine4", Self: quake.Vec3{-536, -514, 392.125}, Health: 100, Gravity: 800, OnGround: true}
	p := Planner{Nav: navigator, goalPoint: mine4CavernLanding, World: World{
		Snapshot: s, Geometry: &g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: mine4CavernDescentState},
	}}
	if !p.planMine4CavernDrop(s) || p.jump == nil || p.jump.landing[2] < 210 || p.jump.expectedDamage > 8 {
		t.Fatalf("want a checked walk-off onto the lower shelf, got %+v", p.jump)
	}
	p.jump = nil
	cmd := quake.UserCmd{Buttons: 1, Yaw: 410, Pitch: 334, Msec: 100}
	if move, ok := p.mine4RailApproach(s, cmd); !ok || p.jump == nil || move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch {
		t.Fatalf("want the native arbitration to start the drop and preserve aim/fire, got %+v (%t)", move, ok)
	}
	p.jump = nil
	s.Self = quake.Vec3{-785, -566, 392.125}
	p.World.Snapshot = s
	if p.planMine4CavernDrop(s) {
		t.Fatal("the wide part of the canyon has no safe walk-off")
	}
	s.Self = quake.Vec3{-533.75, -543.25, 212.125}
	p.World.Snapshot = s
	p.World.Campaign.State = mine4DrillApproachState
	goal, ok := mine4DrillApproachGoal(s)
	if !ok {
		t.Fatal("the verified shelf landing should route to the drill")
	}
	if route, ok := navigator.SearchRoute(s.Self, goal); !ok || len(route) == 0 {
		t.Fatal("the drill approach has no connected route from the lower shelf")
	}
	if move, ok := p.mine4RailApproach(s, quake.UserCmd{Forward: -400, Buttons: 1}); !ok || move.Forward <= 0 || move.Buttons != 1 {
		t.Fatalf("want movement inland with fire preserved, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{-261.875, -708.875, 216.125}
	if goal, ok := mine4DrillApproachGoal(s); !ok || goal != mine4DrillStand {
		t.Fatal("the drill stays the goal around the southern bend")
	}
	s.Self = quake.Vec3{-237.875, -755, 238.25}
	if move, ok := p.mine4RailApproach(s, quake.UserCmd{Buttons: 1}); !ok || move.Forward <= 0 || move.Side <= 0 || move.Buttons != 1 {
		t.Fatalf("want a supported step along the lower side of the bend, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{-246.25, -593.25, 229.875}
	if move, ok := p.mine4RailApproach(s, quake.UserCmd{Buttons: 1}); !ok || move.Forward >= 0 || move.Side <= 0 {
		t.Fatalf("want to enter the bend along the low side, got %+v (%t)", move, ok)
	}
	for _, at := range []quake.Vec3{{-3.125, -646.25, 218.375}, {-14, -646.625, 218.75}} {
		s.Self = at
		p.World.Snapshot = s
		if move, ok := p.mine4RailApproach(s, quake.UserCmd{Forward: 400, Buttons: 1}); !ok || move.Side >= 0 {
			t.Fatalf("want to go around the left side of the rock at %v, got %+v (%t)", at, move, ok)
		}
	}
	s.Self = quake.Vec3{145, -569, 215.3058865095946}
	p.World.Snapshot = s
	p.goalPoint = mine4DrillStand
	if !p.planMine4DrillDrop(s) || p.jump == nil || p.jump.landing[2] < 30 || p.jump.landing[2] > 35 {
		t.Fatalf("want a checked landing beside the drill, got %+v", p.jump)
	}
	p.jump = nil
	s.Self = quake.Vec3{166.75, -549.625, 32.125}
	if move, ok := p.mine4RailApproach(s, quake.UserCmd{Forward: -400, Buttons: 1}); !ok || move.Forward <= 0 || move.Side >= 0 || move.Buttons != 1 {
		t.Fatalf("want to align with the drill button after landing, got %+v (%t)", move, ok)
	}
}

func TestMine4CartBoardingUsesObservedCartInBoardingWindow(t *testing.T) {
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "mine4")
	if err != nil {
		t.Skipf("requires mine4 BSP: %v", err)
	}
	s := quake.Snapshot{Map: "mine4", Self: mine4RailBoard, Health: 100, OnGround: true,
		Frame: 200, Gravity: 800, Movers: []quake.Mover{{ID: 42, Model: 3, SolidKnown: true, Solid: 31,
			Origin: quake.Vec3{-1615, -698.875, -101}}}}
	p := Planner{World: World{Geometry: &g, Snapshot: s}}
	if move, ok := p.mine4BoardCart(s, quake.UserCmd{Msec: 100}); !ok ||
		p.jump == nil || p.jump.landing[1] <= s.Movers[0].Origin[1] || move.Up <= 0 {
		t.Fatalf("want a jump toward the cart's projected landing, got %+v (%t) plan=%+v", move, ok, p.jump)
	}
	p.jump = nil
	s.Movers[0].Origin[2] = -187
	if _, ok := p.mine4BoardCart(s, quake.UserCmd{Msec: 100}); ok {
		t.Fatal("a cart below the boarding level must not trigger the jump")
	}
}

func TestMine4KeepsConfirmedCartThroughBriefLossOfGroundFlag(t *testing.T) {
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "mine4")
	if err != nil {
		t.Skipf("requires mine4 BSP: %v", err)
	}
	p := Planner{mine4CartID: 42, mine4CartConfirmedAt: 1469,
		World: World{Geometry: &g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: mine4RailRideState}}}
	s := quake.Snapshot{Map: "mine4", Self: quake.Vec3{-1615.375, -608.5, -62.875}, Health: 100, Frame: 1470,
		Movers: []quake.Mover{{ID: 42, Model: 6, SolidKnown: true, Solid: 31,
			Origin: quake.Vec3{-1614.875, -598.875, -101}}}}
	if _, state, ok := p.mine4RailGoal(s); !ok || state != mine4RailRideState {
		t.Fatal("want to retain the observed moving cart across the ground flag interruption")
	}
	cmd := quake.UserCmd{Forward: 400, Up: 200, Buttons: 1, Msec: 100}
	if move, ok := p.mine4RailApproach(s, cmd); !ok || move.Forward != 0 || move.Up != 0 || move.Buttons != 1 {
		t.Fatalf("want to suppress route movement on the cart while preserving fire, got %+v (%t)", move, ok)
	}
	s.Frame += 7
	if _, aboard := p.mine4OnCart(s); aboard {
		t.Fatal("a stale cart contact must expire")
	}
}

func TestMine4UpperPassageRejoinsFromCartAndArmorFloor(t *testing.T) {
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "mine4")
	if err != nil {
		t.Skipf("requires mine4 BSP: %v", err)
	}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: mine4UpperPassageState}}}
	s := quake.Snapshot{Map: "mine4", Self: quake.Vec3{-1518, -267, 377.875}, Health: 100, OnGround: true}
	cmd := quake.UserCmd{Msec: 100}
	if move, ok := p.mine4RailApproach(s, cmd); !ok || move.Forward <= 0 {
		t.Fatalf("want to leave the cart deck eastward, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{-1108.625, -194.5, 361.25}
	s.Movers = []quake.Mover{{ID: 297, Model: 55, SolidKnown: true, Solid: 31},
		{ID: 296, Model: 54, SolidKnown: true, Solid: 31}}
	if move, ok := p.mine4RailApproach(s, cmd); !ok || move.Forward >= 0 {
		t.Fatalf("want to step west away from the collapsing floor, got %+v (%t)", move, ok)
	}
	s.Movers = nil
	for _, at := range []quake.Vec3{{-1436.125, -320.125, 372.25}, {-1500.625, -407.375, 396.25}, {-1466, -452, 408}} {
		s.Self = at
		if move, ok := p.mine4RailApproach(s, cmd); !ok || move.Side <= 0 {
			t.Errorf("want a supported step south at %v, got %+v (%t)", at, move, ok)
		}
	}
	s.Self = quake.Vec3{-1483, -513.875, 405.75}
	if _, ok := mine4UpperPassageGoal(s); ok {
		t.Fatal("the passage should give control back to navigation on the southern slope")
	}
	goal, ok := mine4CavernDescentGoal(s)
	if !ok {
		t.Fatal("the southern slope should give navigation a goal on the lower shelf")
	}
	navigator, err := quake.LoadAAS("../../workspace/runtime/q2go/baseq2/maps/mine4.aas")
	if err != nil {
		t.Skipf("requires mine4 AAS: %v", err)
	}
	if route, ok := navigator.SearchRoute(s.Self, goal); !ok || len(route) == 0 {
		t.Fatalf("no route from the southern slope at %v to %v", s.Self, goal)
	}
}
func TestMine4DrillTunnelWaitsForTheLastSlabAndCrouchesAtMouth(t *testing.T) {
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "mine4")
	if err != nil {
		t.Skipf("requires mine4 BSP: %v", err)
	}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: mine4DrillTunnelState}}}
	s := quake.Snapshot{Map: "mine4", Self: quake.Vec3{404, -533, 36}, Frame: 218, Health: 100, Gravity: 800, OnGround: true,
		Movers: []quake.Mover{{Model: 42, SolidKnown: true, Solid: 31, Origin: quake.Vec3{2, 0, 0}}}}
	if _, ok := p.mine4DrillTunnelGoal(s); !ok || p.mine4DrillCleared {
		t.Fatal("a moved button should start the wait")
	}
	wait := s
	wait.Self = quake.Vec3{177, -545, 32.125}
	if move, ok := p.mine4DrillTunnelMove(wait, quake.UserCmd{Forward: 400, Buttons: 1}); !ok || move.Forward != 0 || move.Side != 0 || move.Buttons != 1 {
		t.Fatalf("want to wait in the protected pocket while preserving fire, got %+v (%t)", move, ok)
	}
	s.Frame += 50
	s.Movers = nil
	if _, ok := p.mine4DrillTunnelGoal(s); !ok || p.mine4DrillCleared {
		t.Fatal("an early absence of slabs cannot finish the wait")
	}
	s.Frame += mine4DrillWaitFrames - 50
	s.Movers = []quake.Mover{{Model: 38, SolidKnown: true, Solid: 31}}
	if _, ok := p.mine4DrillTunnelGoal(s); !ok || p.mine4DrillCleared {
		t.Fatal("the last solid slab must still block the tunnel")
	}
	s.Movers = nil
	if _, ok := p.mine4DrillTunnelGoal(s); !ok || !p.mine4DrillCleared {
		t.Fatal("the observed cleared sequence should release the tunnel")
	}
	s.Self = quake.Vec3{620, -526, 35.46477864659079}
	cmd := quake.UserCmd{Msec: 100, Buttons: 1}
	if move, ok := p.mine4DrillTunnelMove(s, cmd); !ok || move.Forward <= 0 || move.Up >= 0 || move.Buttons != 1 {
		t.Fatalf("want a checked crouch through the mouth, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{747, 430.25, 31.75}
	if move, ok := p.mine4DrillTunnelMove(s, cmd); !ok || move.Forward <= 0 || move.Buttons != 1 {
		t.Fatalf("want a supported step onto the bridge, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{930, 431.125, 36.125}
	s.OnGround = false
	if move, ok := p.mine4RailApproach(s, quake.UserCmd{Side: 400, Buttons: 1}); !ok || move.Forward <= 0 || move.Side > 40 || move.Buttons != 1 {
		t.Fatalf("want to hold the bridge line over a seam while preserving fire, got %+v (%t)", move, ok)
	}
}

func TestMine4ExitGoalRoutesAcrossTheFinalLift(t *testing.T) {
	root := "../../workspace/runtime/q2go/baseq2"
	g, err := quake.LoadMap(root, "mine4")
	if err != nil {
		t.Skipf("requires mine4 BSP: %v", err)
	}
	navigator, err := quake.LoadAAS(root + "/maps/mine4.aas")
	if err != nil {
		t.Skipf("requires mine4 AAS: %v", err)
	}
	s := quake.Snapshot{Map: "mine4", Self: quake.Vec3{1269.75, 434.125, 32.125}, Health: 100, OnGround: true}
	p := Planner{Campaign: true, CampaignRoute: []string{"mine4", "mine3", "fact1"}, Nav: navigator, World: World{Geometry: &g, Goal: "reach_level_exit"}}
	goal, ok := p.campaignGoal(s)
	if !ok || goal != mine4ExitStand || !g.PlayerMoveClear(goal, goal) {
		t.Fatalf("want a clear approach to the exit trigger, got %v (%t)", goal, ok)
	}
	route, ok := navigator.Route(s.Self, goal)
	s.Self = quake.Vec3{1415.125, 502.875, 32.125}
	if move, active := p.mine4RailApproach(s, quake.UserCmd{Forward: -400, Buttons: 1}); !active || move.Side <= 0 || move.Buttons != 1 {
		t.Fatalf("want to align in the exit hall while preserving fire, got %+v (%t)", move, active)
	}
	s.Self = quake.Vec3{2236, 916.5, 40.125}
	p.campaignGoal(s)
	if move, active := p.mine4RailApproach(s, quake.UserCmd{Forward: -400, Buttons: 1}); !active || move.Forward <= 0 || move.Buttons != 1 {
		t.Fatalf("want to close toward the lift while preserving fire, got %+v (%t)", move, active)
	}
	for _, step := range route {
		if ok && step.Model == 67 && step.ElevatorPhase == "board" {
			return
		}
	}
	t.Fatal("the exit route must board the map's final lift")
}

func TestMine4ExitLiftWaitsForTopAndClearsLowerDeck(t *testing.T) {
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "mine4")
	if err != nil {
		t.Skipf("requires mine4 BSP: %v", err)
	}
	board := quake.Waypoint{Position: quake.Vec3{2495, 880, 45}, Model: 67, Rise: 238, ToArea: 318, ElevatorPhase: "board"}
	exit := quake.Waypoint{Position: quake.Vec3{2718, 880, 283}, Model: 67, Rise: 238, ToArea: 318, ElevatorPhase: "exit"}
	s := quake.Snapshot{Map: "mine4", Self: quake.Vec3{2643.75, 874.625, 104.125}, Health: 100, OnGround: true,
		Movers: []quake.Mover{{ID: 1, Model: 67, SolidKnown: true, Solid: 31, Origin: quake.Vec3{0, 0, -168}}}}
	p := Planner{route: []quake.Waypoint{board, exit}, goalPoint: mine4ExitStand, World: World{Geometry: &g, Snapshot: s}}
	p.elevator = &elevatorRide{model: 67, toArea: 318, gate: board.Position, exit: exit.Position, stage: "ride"}
	if move := p.elevatorCommand(quake.UserCmd{Msec: 100}, board); p.elevator.stage != "ride" || move.Forward != 0 || move.Side != 0 {
		t.Fatalf("want to stay on the ascending platform, got %+v", move)
	}
	p.World.Snapshot.Self = quake.Vec3{2515.75, 883, 44.125}
	p.World.Snapshot.Movers[0].Origin = quake.Vec3{}
	p.elevator.stage = "wait_bottom"
	if move := p.elevatorCommand(quake.UserCmd{Msec: 100}, board); move.Forward >= 0 {
		t.Fatalf("want to clear the area under the raised platform, got %+v", move)
	}
	p.World.Snapshot.Self = quake.Vec3{2615.875, 792.125, 280.125}
	p.elevator.stage = "exit"
	if move := p.elevatorCommand(quake.UserCmd{Msec: 100}, board); p.elevator == nil || move.Side >= 0 {
		t.Fatalf("want to cross the deck before completing the lift, got %+v", move)
	}
	p.World.Snapshot.Self = quake.Vec3{2730, 880, 280.125}
	p.elevatorCommand(quake.UserCmd{Msec: 100}, board)
	if p.elevator != nil {
		t.Fatal("the east landing should complete the lift")
	}
}
