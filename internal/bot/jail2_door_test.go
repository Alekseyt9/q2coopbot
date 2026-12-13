package bot

import (
	"os"
	"q2coopbot/internal/quake"
	"testing"
)

func TestJail2CapturedDoorApproach(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "jail2")
	if err != nil {
		t.Fatal(err)
	}
	self := quake.Vec3{126.625, -300.5, 8.125}
	target := quake.Vec3{106.20156860351562, -286.8999938964844, 8}
	movers := []quake.Mover{{Model: 41, Origin: quake.Vec3{0, 0, -230}}, {Model: 49, Origin: quake.Vec3{98, 0, 0}}, {Model: 50, Origin: quake.Vec3{-98, 0, 0}}}
	for _, tc := range []struct {
		step    float64
		blocked bool
	}{{40, true}, {16, false}, {8, false}} {
		model, reason := g.DoorMoveBlockStep(movers, self, target[0]-self[0], target[1]-self[1], tc.step)
		if (reason != "") != tc.blocked {
			t.Fatalf("step %g: model=%d reason=%s", tc.step, model, reason)
		}
	}
	closed := append([]quake.Mover(nil), movers...)
	closed[1].Origin = quake.Vec3{}
	closed[2].Origin = quake.Vec3{}
	if _, reason := g.DoorMoveBlockStep(closed, self, 0, 1, 40); reason != "dynamic_door_blocked" {
		t.Fatal("closed door allowed", reason)
	}
	if _, reason := g.DoorMoveBlockStep(nil, self, 0, 1, 40); reason != "dynamic_door_unobserved" {
		t.Fatal("unknown door allowed", reason)
	}
	from := quake.Vec3{57.625, -296.125, 16.125}
	p := &Planner{World: World{Geometry: &g, Goal: "follow_teammate", Route: []quake.Waypoint{{Position: quake.Vec3{68, -270.9, 16}, Kind: 2}, {Position: quake.Vec3{68, -266, 16.125}, Kind: 2}, {Position: quake.Vec3{0, -144.9, 16}, Kind: 2}}}}
	s := quake.Snapshot{Self: from, OnGround: true, Health: 68, Movers: movers}
	end, ok := p.doorRouteBypass(s)
	if !ok || end[0] != 0 || end[1] != from[1] {
		t.Fatalf("requires lateral alignment into open gap: %v %v", end, ok)
	}
	for _, mode := range []string{"closed", "unknown", "airborne", "other_goal", "jump"} {
		t.Run(mode, func(t *testing.T) {
			q := *p
			q.World = p.World
			c := s
			switch mode {
			case "closed":
				c.Movers = closed
			case "unknown":
				c.Movers = nil
			case "airborne":
				c.OnGround = false
			case "other_goal":
				q.World.Goal = "recover_health"
			case "jump":
				q.World.Route = []quake.Waypoint{{Position: quake.Vec3{0, -144.9, 16}, Kind: 11, Jump: true}}
			}
			if _, ok := q.doorRouteBypass(c); ok {
				t.Fatal("bypass must be rejected")
			}
		})
	}
}

func TestJail2LeavesReturnLiftTowardDetention(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/jail2.aas"); os.IsNotExist(err) {
		t.Skip("requires jail2 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "jail2")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "jail2", Self: quake.Vec3{40.375, -1539.125, 94.125},
		SelfVelocity: quake.Vec3{151.625, 258.875, 0}, OnGround: true, Health: 76,
		Movers: []quake.Mover{{Model: 61, Origin: quake.Vec3{0, 0, -402}, Solid: 31, SolidKnown: true}}}
	p := &Planner{campaignDestination: "jail3", World: World{Geometry: &g}}
	cmd := quake.UserCmd{Forward: 200, Buttons: 1, Yaw: -8450, Pitch: 450, Msec: 100}
	move := p.leaveJail2ReturnLift(s, cmd)
	step := predictCombatGroundStep(s, move)
	if step == nil || step.Displacement[0] >= 0 || move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch {
		t.Fatalf("want westward movement without interrupting combat, got %+v and %+v", move, step)
	}
	s.Movers[0].Origin[2] = -382
	if got := p.leaveJail2ReturnLift(s, cmd); got != cmd {
		t.Fatalf("blocked movement when the lift was above the lower stop: %+v", got)
	}
}

func TestJail2BlueGateLastStep(t *testing.T) {
	g, n := loadMatrixLevel(t, "jail2")
	s := quake.Snapshot{Map: "jail2", Self: quake.Vec3{-83, -312.25, 12.125}, Health: 12, Gravity: 800, OnGround: true, Movers: []quake.Mover{{ID: 9, Model: 49, Solid: 31, SolidKnown: true}, {ID: 10, Model: 50, Solid: 31, SolidKnown: true}}}
	p := Planner{Campaign: true, Nav: n, World: World{Geometry: g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: "unlock_jail2_blue_doors"}}}
	move, ok := p.jail2TouchBlueGateTrigger(s, quake.UserCmd{Msec: 100})
	if !ok || move.Side >= 0 || move.Up != 0 {
		t.Fatal("did not approach trigger from step", move)
	}
}

func TestJail2CampaignGetsBlueKeyBeforeApproachingExit(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/jail2.aas"); os.IsNotExist(err) {
		t.Skip("requires jail2 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "jail2")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(root + "/maps/jail2.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "jail2", Self: quake.Vec3{68, -288.125, 16.125},
		Health: 100, InventoryKnown: true, OnGround: true,
		Movers: []quake.Mover{{Model: 49, Solid: 31, SolidKnown: true}, {Model: 50, Solid: 31, SolidKnown: true}}}
	p := &Planner{Campaign: true, CampaignRoute: []string{"jail2", "jail3"}, Nav: n, World: World{Geometry: &g}}
	goal, ok := p.campaignGoal(s)
	if !ok || p.World.Campaign.State != "collect_jail2_blue_key" || goal != (quake.Vec3{-868, -672, -223.875}) {
		t.Fatalf("want blue key pickup, got %v %t %+v", goal, ok, p.World.Campaign)
	}
	s.Inventory = []quake.InventoryItem{{Name: "Blue Key", Count: 1}}
	if goal, ok = p.campaignGoal(s); !ok || p.World.Campaign.State != "unlock_jail2_blue_doors" || goal[1] >= -272 {
		t.Fatalf("want south contact with the key trigger, got %v %t %+v", goal, ok, p.World.Campaign)
	}
	s.Inventory = nil
	s.Movers[0].Origin[0], s.Movers[1].Origin[0] = 9, -9
	if goal, ok = p.campaignGoal(s); !ok || p.World.Campaign.State != "wait_jail2_blue_doors" || goal != s.Self {
		t.Fatalf("the consumed key must not restart collection while the doors open, got %v and %+v", goal, p.World.Campaign)
	}
	s.Movers[0].Origin[0], s.Movers[1].Origin[0] = 98, -98
	if _, ok = p.campaignGoal(s); !ok || p.World.Campaign.State != "approach_exit" {
		t.Fatalf("opening the two doors should resume the exit route, got %+v", p.World.Campaign)
	}
	s.Movers = nil
	if _, ok = p.campaignGoal(s); !ok || p.World.Campaign.State != "approach_exit" {
		t.Fatal("leaving the open doors behind should not restart key collection")
	}
}

func TestJail2LaserTripUsesTheRedDoorThenTheSwitch(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/jail2.aas"); os.IsNotExist(err) {
		t.Skip("requires jail2 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "jail2")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(root + "/maps/jail2.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "jail2", Self: quake.Vec3{404, 416, 24.125}, Health: 100, InventoryKnown: true,
		Inventory: []quake.InventoryItem{{Name: "Red Key", Count: 1}}}
	p := Planner{Campaign: true, CampaignRoute: []string{"jail3", "jail2", "jail3", "jail5"},
		campaignRouteIndex: 1, Nav: nav, World: World{Geometry: &g}}
	if goal, ok := p.campaignGoal(s); !ok || p.World.Campaign.State != "unlock_jail2_red_door" || goal[0] < 426 {
		t.Fatalf("expected the red-key trigger, got %v and %+v", goal, p.World.Campaign)
	}
	s.Inventory = nil
	if goal, ok := p.campaignGoal(s); !ok || p.World.Campaign.State != "disable_jail2_yellow_lasers" || goal != (quake.Vec3{-72, -54, 256.125}) {
		t.Fatalf("expected the yellow-laser switch, got %v and %+v", goal, p.World.Campaign)
	}
	s.Movers = []quake.Mover{{Model: 73, SolidKnown: true, Solid: 31, Origin: quake.Vec3{0, -8, 0}}}
	if _, ok := p.campaignGoal(s); !ok || p.World.Campaign.State != "disable_jail2_yellow_lasers" || p.jail2YellowSwitchPressed {
		t.Fatalf("expected to wait for the switch to reach its end stop, got %+v", p.World.Campaign)
	}
	s.Movers[0].Frame = 1
	s.Movers[0].Origin[1] = -10
	if _, ok := p.campaignGoal(s); !ok || p.World.Campaign.State != "approach_exit" || !p.jail2YellowSwitchPressed {
		t.Fatalf("expected to return only after observing the switch move, got %+v", p.World.Campaign)
	}
}

func TestJail2BlueKeyRampRecoversBothApproaches(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/jail2.aas"); os.IsNotExist(err) {
		t.Skip("requires jail2 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "jail2")
	if err != nil {
		t.Fatal(err)
	}
	for _, trial := range []struct {
		state string
		self  quake.Vec3
		area  int
	}{
		{"collect_jail2_blue_key", quake.Vec3{-60.75, -602.25, -327.875}, 0},
		{"unlock_jail2_blue_doors", quake.Vec3{-60.75, -602.25, -327.875}, 0},
		{"collect_jail2_blue_key", quake.Vec3{-191.875, -509.625, -39.875}, 0},
		{"collect_jail2_blue_key", quake.Vec3{-778.625, -760.25, -119.875}, 0},
		{"collect_jail2_blue_key", quake.Vec3{-1422.875, -659.125, -266.625}, 3127},
		{"collect_jail2_blue_key", quake.Vec3{-1434.75, -649.5, -260.875}, 3126},
		{"collect_jail2_blue_key", quake.Vec3{-1414.125, -527.75, -248.25}, 2813},
		{"unlock_jail2_blue_doors", quake.Vec3{-1395.875, -530.375, -248.875}, 0},
	} {
		s := quake.Snapshot{Map: "jail2", Self: trial.self, Health: 87, Gravity: 800, OnGround: true}
		p := &Planner{World: World{Geometry: &g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: trial.state}}}
		p.World.Route = []quake.Waypoint{{Position: quake.Vec3{-207, -512, -39.875}, Kind: 2, ToArea: trial.area}}
		move, ok := p.jail2BlueKeyRamp(s, quake.UserCmd{Msec: 100}, false)
		if !ok || move.Forward == 0 || move.Up != 0 {
			t.Fatalf("%s: want a supported ground step along the ramp, got %+v %t", trial.state, move, ok)
		}
		if trial.area != 0 {
			fire := quake.UserCmd{Pitch: 1000, Yaw: 5000, Buttons: 1, Msec: 100}
			move, ok := p.jail2BlueKeyRamp(s, fire, true)
			step := predictCombatGroundStep(s, move)
			if !ok || step == nil || step.Displacement[1] <= 0 ||
				move.Pitch != fire.Pitch || move.Yaw != fire.Yaw || move.Buttons != fire.Buttons || move.Up != 0 {
				t.Fatalf("expected a supported northward step while firing, got %+v (%t)", move, ok)
			}
		}
	}
	s := quake.Snapshot{Map: "jail2", Self: quake.Vec3{-129.375, -509.375, -7.875}, Health: 3, Gravity: 800, OnGround: true}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: "collect_jail2_blue_key"},
		Route: []quake.Waypoint{{Position: quake.Vec3{-143.1, -512, -8}, Kind: 2, ToArea: 1402}}}}
	if move, ok := p.jail2BlueKeyRamp(s, quake.UserCmd{Msec: 100}, false); !ok || move.Forward == 0 || move.Up != 0 {
		t.Fatalf("expected to descend the first key-route tread at low health, got %+v and %t", move, ok)
	}
}

func TestJail2LeavesKeyReturnRecessWhileFiring(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/jail2.aas"); os.IsNotExist(err) {
		t.Skip("requires jail2 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "jail2")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(root + "/maps/jail2.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "jail2", Self: quake.Vec3{-724.875, -470.5, -119.875}, OnGround: true, Health: 39}
	p := Planner{Nav: nav, campaignDestination: "jail3", World: World{Geometry: &g, Goal: "reach_level_exit",
		Campaign: &CampaignDecision{State: "unlock_jail2_blue_doors"}}}
	cmd := quake.UserCmd{Pitch: -2500, Yaw: 2000, Buttons: 1, Msec: 100}
	move, ok := p.jail2EscapeHallRecess(s, cmd)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] <= 0 || p.World.Command.MoveSource != "jail2_key_return_recess_egress" ||
		move.Pitch != cmd.Pitch || move.Yaw != cmd.Yaw || move.Buttons != cmd.Buttons || move.Up != 0 {
		t.Fatalf("expected an eastward step out of the recess while firing, got %+v (%t)", move, ok)
	}
}

func TestJail2RedReturnUsesTheNorthOpening(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	g, err := quake.LoadMap(root, "jail2")
	if err != nil {
		t.Skipf("requires jail2 BSP: %v", err)
	}
	nav, err := quake.LoadAAS(root + "/maps/jail2.aas")
	if err != nil {
		t.Skipf("requires jail2 AAS: %v", err)
	}
	p := Planner{Nav: nav, routeKnown: true, goalPoint: quake.Vec3{428, 368, 8.125},
		World: World{Geometry: &g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: "unlock_jail2_red_door"}}}
	s := quake.Snapshot{Map: "jail2", Self: quake.Vec3{-1308.125, 284, 24.125}, Health: 100, OnGround: true,
		Ducked: true, DeltaAngles: [3]int16{0, -25930, 0}}
	cmd := quake.UserCmd{Msec: 100, Yaw: 25930, Up: -200}
	move, ok := p.jail2RedReturnCorner(s, cmd)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[1] <= 0 || move.Up >= 0 || p.routeKnown {
		t.Fatalf("want to crouch north toward the open corridor and replan, got %+v (%t)", move, ok)
	}
}

func TestJail2RejoinsOpenGateFromOuterStep(t *testing.T) {
	g, n := loadMatrixLevel(t, "jail2")
	p := Planner{Campaign: true, Nav: n, campaignDestination: "jail3", World: World{Geometry: g, Goal: "reach_level_exit"}}
	s := quake.Snapshot{Map: "jail2", Self: quake.Vec3{107.625, -298.875, 8.125}, Health: 26, OnGround: true, Gravity: 800, PMStateKnown: true, PMFlags: 4}
	cmd := quake.UserCmd{Msec: 100, Yaw: -4909, Buttons: 1}
	if _, ok := p.jail2CrossOpeningBlueGate(s, cmd); ok {
		t.Fatal("unobserved gate")
	}
	s.Movers = []quake.Mover{{ID: 427, Model: 49, SolidKnown: true, Solid: 31, Origin: quake.Vec3{98, 0, 0}}, {ID: 428, Model: 50, SolidKnown: true, Solid: 31, Origin: quake.Vec3{-98, 0, 0}}}
	for i := 0; i < 12; i++ {
		p.World.Snapshot = s
		move, ok := p.jail2CrossOpeningBlueGate(s, cmd)
		if !ok || move.Yaw != cmd.Yaw || move.Buttons != cmd.Buttons {
			t.Fatal("lost crossing", i, s.Self, move)
		}
		next, why := g.ForecastDryStep(s, move)
		if why != "" || !next.OnGround || next.Self[2] < 12 {
			t.Fatal("lost support", i, why, next.Self)
		}
		if next.Self[1] > -244 {
			return
		}
		s = next
	}
	t.Fatal("blocked by open gate")
}

func TestJail2StaysOnLandingWhileBlueGateOpens(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/jail2.aas"); os.IsNotExist(err) {
		t.Skip("requires jail2 BSP")
	}
	g, err := quake.LoadMap(root, "jail2")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "jail2", Self: quake.Vec3{-69.25, -300.25, 16.125}, OnGround: true, Health: 19,
		Movers: []quake.Mover{{Model: 49, SolidKnown: true, Solid: 31, Origin: quake.Vec3{3, 0, 0}},
			{Model: 50, SolidKnown: true, Solid: 31, Origin: quake.Vec3{-3, 0, 0}}}}
	p := Planner{campaignDestination: "jail3", World: World{Geometry: &g}}
	cmd := quake.UserCmd{Pitch: -2300, Yaw: 2400, Buttons: 1, Msec: 100, Up: -400}
	move, ok := p.jail2CrossOpeningBlueGate(s, cmd)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] <= 0 || step.Displacement[1] > 4 ||
		move.Pitch != cmd.Pitch || move.Yaw != cmd.Yaw || move.Buttons != cmd.Buttons || move.Up != 0 {
		t.Fatalf("expected to center on the landing while firing, got %+v (%t)", move, ok)
	}
	s.Self[0] = -24
	s.Movers[0].Origin[0], s.Movers[1].Origin[0] = 98, -98
	move, ok = p.jail2CrossOpeningBlueGate(s, cmd)
	step = predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[1] <= 0 || move.Buttons != cmd.Buttons {
		t.Fatalf("expected to cross when the gate is open, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{22.875, -244.5, 16.125}
	move, ok = p.jail2CrossOpeningBlueGate(s, cmd)
	step = predictCombatGroundStep(s, move)
	if !ok || step == nil || s.Self[1]+step.Displacement[1] <= -244 {
		t.Fatalf("expected to clear the handoff past the open gate, got %+v (%t)", move, ok)
	}
}

func TestJail2StepsOverLoweredWestDoor(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires jail2 BSP")
	}
	g, err := quake.LoadMap(root, "jail2")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "jail2", Self: quake.Vec3{-433, 379, 8.125}, Health: 100, OnGround: true,
		Movers: []quake.Mover{{ID: 405, Model: 69, Solid: 31, SolidKnown: true, Origin: quake.Vec3{0, 0, -122}}}}
	p := Planner{campaignDestination: "jail3", World: World{Geometry: &g, Goal: "reach_level_exit",
		Route: []quake.Waypoint{{Position: quake.Vec3{-446, 384, 8.125}, Kind: 2}}}}
	fire := quake.UserCmd{Msec: 100, Buttons: 1}
	move, ok := p.jail2StepOverWestDoor(s, fire)
	if !ok || move.Forward >= 0 || move.Up >= 0 || move.Buttons != fire.Buttons {
		t.Fatalf("expected a crouched westward step preserving fire, got %+v and %t", move, ok)
	}
	s.Self = quake.Vec3{-477.25, 384, 14.125}
	p.World.Route[0].Position = quake.Vec3{-444, 384, 8.125}
	if move, ok := p.jail2StepOverWestDoor(s, fire); !ok || move.Forward <= 0 || move.Up >= 0 || move.Buttons != fire.Buttons {
		t.Fatalf("expected a crouched eastward step preserving fire, got %+v and %t", move, ok)
	}
	s.Movers[0].Origin = quake.Vec3{}
	if _, ok := p.jail2StepOverWestDoor(s, fire); ok {
		t.Fatal("attempted the step while the door was closed")
	}
}
