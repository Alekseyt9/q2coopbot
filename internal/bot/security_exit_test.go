package bot

import (
	"os"
	"path/filepath"
	"testing"

	"q2coopbot/internal/quake"
)

func TestSecurityRespawnReopensTheArenaGates(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "security")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(filepath.Join(root, "maps", "security.aas"))
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{Campaign: true, CampaignRoute: []string{"security", "mintro"}, Nav: nav,
		World: World{Geometry: &g, Goal: "reach_level_exit"}}
	s := quake.Snapshot{Map: "security", Self: quake.Vec3{-172.125, 639.875, 200.125}, Health: 100, OnGround: true,
		Movers: []quake.Mover{{Model: 51, SolidKnown: true, Solid: 31}, {Model: 52, SolidKnown: true, Solid: 31}}}
	goal, ok := p.campaignGoal(s)
	d := p.campaignDependency
	if !ok || d == nil || d.Activation.Trigger.Model != 2 || goal[0] < 580 || goal[1] > 620 {
		t.Fatalf("want route to the arena gate switch, got %v and %+v", goal, d)
	}
	if securityGateOpened(s, d) {
		t.Fatal("solid gates must keep the dependency pending")
	}
	s.Self = quake.Vec3{617.875, 576, 200.125}
	securityGateOpened(s, d)
	s.Movers = nil
	s.Self = quake.Vec3{598.25, 576, 200.125}
	if securityGateOpened(s, d) {
		t.Fatal("missing gates alone cannot confirm activation")
	}
	d.ButtonMoved = true
	if !securityGateOpened(s, d) {
		t.Fatal("want confirmation when the gates disappear at the operated switch")
	}
}

func TestSecurityExitApproachesAndBoardsObservedDeck(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "security")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(filepath.Join(root, "maps", "security.aas"))
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{Campaign: true, CampaignRoute: []string{"security", "mintro"}, Nav: nav,
		World: World{Geometry: &g, Goal: "reach_level_exit"}}
	s := quake.Snapshot{Map: "security", Self: quake.Vec3{188, -164, 72.125}, Health: 100, OnGround: true}
	goal, ok := p.campaignGoal(s)
	if !ok {
		t.Fatal("missing route goal")
	}
	if route, reachable := nav.Route(s.Self, goal); !reachable || len(route) == 0 {
		t.Fatalf("no route to the exit deck approach %v", goal)
	}
	s.Movers = []quake.Mover{{Model: 15, SolidKnown: true, Solid: 31}, {Model: 16, SolidKnown: true, Solid: 31}}
	for _, at := range []quake.Vec3{goal, {458, 3183, -7.875}, {480, 3212, -7.875}} {
		s.Self = at
		move, active := p.securityExitDeckWalk(s, quake.UserCmd{Msec: 100})
		if !active || move.Forward <= 0 || move.Up != 0 {
			t.Fatalf("expected supported walk toward the button at %v, got %+v, accepted=%t", at, move, active)
		}
	}
	s.Movers[1].Origin[2] = -128
	if _, active := p.securityExitDeckWalk(s, quake.UserCmd{Msec: 100}); active {
		t.Fatal("walk must wait for the observed deck to return")
	}
}

func TestSecurityPreparesForTanksBeforeTheLift(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "security")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(filepath.Join(root, "maps", "security.aas"))
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{Campaign: true, CampaignRoute: []string{"security", "mintro"}, Nav: nav,
		World: World{Geometry: &g, Goal: "reach_level_exit"}}
	s := quake.Snapshot{Map: "security", Self: quake.Vec3{191.875, 177.125, 152.125}, Health: 100,
		OnGround: true, InventoryKnown: true, Pickups: []quake.Object{
			{Class: "weapon_grenadelauncher", Origin: quake.Vec3{-64, 128, 191}},
			{Class: "item_armor_jacket", Origin: quake.Vec3{448, 128, 191}},
		}}
	if goal, ok := p.campaignGoal(s); !ok || goal != (quake.Vec3{-64, 128, 200.125}) {
		t.Fatalf("want native grenade launcher before the fight, got %v", goal)
	}
	s.Inventory = []quake.InventoryItem{{Name: "Grenade Launcher", Count: 1}}
	if goal, ok := p.campaignGoal(s); !ok || goal != (quake.Vec3{448, 128, 200.125}) {
		t.Fatalf("want jacket armor after the launcher, got %v", goal)
	}
	s.Armor = 25
	if goal, ok := p.campaignGoal(s); !ok || goal != securityExitDeckApproach {
		t.Fatalf("want the exit route after equipping, got %v", goal)
	}
}

func TestSecurityLiftWaitsForUpperCorridor(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "security")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(filepath.Join(root, "maps", "security.aas"))
	if err != nil {
		t.Fatal(err)
	}
	board := quake.Waypoint{Position: quake.Vec3{576, 1830.6, 211}, Kind: 11, Model: 13, Rise: 192, ToArea: 1151, ElevatorPhase: "board"}
	ride := &elevatorRide{model: 13, toArea: 1151, gate: board.Position,
		exit: quake.Vec3{576, 1850, 411}, stage: "ride"}
	s := quake.Snapshot{Map: "security", Self: quake.Vec3{580.75, 1932.75, 246.125}, Health: 100, OnGround: true,
		Movers: []quake.Mover{{Model: 13, Origin: quake.Vec3{0, 0, -162}}}}
	p := Planner{Campaign: true, Nav: nav, elevator: ride, goalPoint: securityExitDeckApproach,
		World: World{Geometry: &g, Goal: "reach_level_exit", Snapshot: s}}
	if cmd := p.elevatorCommand(quake.UserCmd{Msec: 100}, board); ride.stage != "ride" ||
		cmd.Forward != 0 || cmd.Side != 0 {
		t.Fatalf("left a rising platform below the exit: %+v, stage=%s", cmd, ride.stage)
	}
	s.Self = quake.Vec3{576, 1832, 408.125}
	ride.stage = "exit"
	if route, ok := p.securityUpperLiftLandingRoute(s, ride); !ok || len(route) == 0 {
		t.Fatal("expected an onward route from the supported upper corridor")
	}
	s.Self = quake.Vec3{572.375, 1764.375, 200.125}
	if _, ok := p.securityUpperLiftLandingRoute(s, ride); ok {
		t.Fatal("lower floor must not count as the upper landing")
	}
}

func TestSecurityGridLiftRidesToSouthLanding(t *testing.T) {
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "security")
	if err != nil {
		t.Skipf("requires security BSP: %v", err)
	}
	board := quake.Waypoint{Position: quake.Vec3{266.6566, 2549.3433, -167}, Model: 29, Rise: 154, ToArea: 787}
	ride := &elevatorRide{model: 29, toArea: 787, gate: board.Position,
		exit: quake.Vec3{118, 2550, -9}, stage: "ride"}
	s := quake.Snapshot{Map: "security", Self: quake.Vec3{188.75, 2627.75, -111.875}, Health: 98, OnGround: true,
		Movers: []quake.Mover{{Model: 29, Origin: quake.Vec3{0, 0, -104}}}}
	p := Planner{elevator: ride, goalPoint: securityGridButtonStand, World: World{Geometry: &g, Snapshot: s}}
	cmd := quake.UserCmd{Msec: 100}
	if move := p.elevatorCommand(cmd, board); ride.stage != "ride" || move.Forward != 0 || move.Side != 0 || move.Up >= 0 {
		t.Fatalf("left the rising lift before the south landing: %+v, stage=%s", move, ride.stage)
	}
	s.Self[2] = -7.875
	s.Movers[0].Origin[2] = 0
	p.World.Snapshot = s
	if p.elevatorCommand(cmd, board); ride.stage != "exit" {
		t.Fatalf("did not start exiting at the upper stop, stage=%s", ride.stage)
	}
}

func TestSecurityClosedHatchReacquiresSupertankFromWest(t *testing.T) {
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "security")
	if err != nil {
		t.Skipf("requires security BSP: %v", err)
	}
	visible := false
	s := quake.Snapshot{Map: "security", Self: quake.Vec3{176.75, 1327.875, 408.125}, OnGround: true, Health: 100,
		Movers: []quake.Mover{{ID: 19, Model: 1, Solid: 31, SolidKnown: true}},
		Enemies: []quake.Object{{ModelPath: "models/monsters/boss1/tris.md2", Origin: quake.Vec3{473.5, 834.75, 384},
			ClearShot: &visible}}}
	p := Planner{Campaign: true, campaignDestination: "mintro", World: World{Geometry: &g, Goal: "reach_level_exit"}}
	cmd := quake.UserCmd{Msec: 100, Yaw: -22000, Pitch: 150, Buttons: 1}
	move, ok := p.securityReacquireSupertank(s, cmd)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] >= 0 || p.World.Command.MoveSource != "security_reacquire_supertank" ||
		move.Pitch != cmd.Pitch || move.Yaw != cmd.Yaw || move.Buttons != cmd.Buttons {
		t.Fatalf("want a westward step around the closed hatch, got %+v (%t)", move, ok)
	}
	visible = true
	if _, ok := p.securityReacquireSupertank(s, cmd); ok {
		t.Fatal("visible Supertank should be handled by combat")
	}
}

func TestSecurityGridUsesButtonBeforeFiringAtCore(t *testing.T) {
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "security")
	if err != nil {
		t.Skipf("requires security BSP: %v", err)
	}
	s := quake.Snapshot{Map: "security", Self: securityGridButtonStand, Health: 100, OnGround: true, Weapon: "Blaster",
		Movers: []quake.Mover{{ID: 21, Model: 21, Solid: 31, SolidKnown: true},
			{ID: 22, Model: 22, Solid: 31, SolidKnown: true}, {ID: 28, Model: 28, Solid: 31, SolidKnown: true}}}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: securityGridGoalState}}}
	cmd := quake.UserCmd{Msec: 100, Buttons: 1}
	move, ok := p.securityGridCommand(s, cmd)
	if !ok || move.Forward <= 0 || move.Buttons != 0 || p.World.Command.MoveSource != "security_grid_button" {
		t.Fatalf("want to press the button first, got %+v (%t)", move, ok)
	}
	s.Movers[2].Origin[2] = 128
	s.Self[1] = 2188
	move, ok = p.securityGridCommand(s, cmd)
	if !ok || move.Forward != 0 || move.Buttons != 1 || p.World.Command.AimSource != "security_grid_core" {
		t.Fatalf("want a stationary shot at the exposed core, got %+v (%t)", move, ok)
	}
}

func TestSecurityUsesLadderOnlyAfterHatchOpens(t *testing.T) {
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "security")
	if err != nil {
		t.Skipf("requires security BSP: %v", err)
	}
	s := quake.Snapshot{Map: "security", Self: quake.Vec3{176.75, 1327.875, 408.125}, OnGround: true, Health: 100,
		Movers: []quake.Mover{{ID: 19, Model: 1, Solid: 31, SolidKnown: true}}}
	p := Planner{Campaign: true, campaignDestination: "mintro", World: World{Geometry: &g, Goal: "reach_level_exit"}}
	cmd := quake.UserCmd{Msec: 100, Buttons: 1}
	if _, ok := p.securityDescendHatchLadder(s, cmd); ok {
		t.Fatal("the closed lid must block the ladder")
	}
	s.Movers = nil
	move, ok := p.securityDescendHatchLadder(s, cmd)
	if !ok || move.Forward <= 0 || move.Pitch <= 0 || move.Yaw != -16384 || move.Buttons != 0 {
		t.Fatalf("want to face the exposed ladder and press forward while looking down, got %+v (%t)", move, ok)
	}
	s.Self[2] = -167.875
	if _, ok := p.securityDescendHatchLadder(s, cmd); ok {
		t.Fatal("the ladder must release movement on the bottom floor")
	}
}

func TestSecurityUpperCorridorKeepsCombatAim(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "security")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{Campaign: true, campaignDestination: "mintro",
		World: World{Geometry: &g, Goal: "reach_level_exit"}}
	s := quake.Snapshot{Map: "security", Self: quake.Vec3{580, 1850.625, 408.125}, Health: 100, OnGround: true,
		Movers: []quake.Mover{{Model: 13, SolidKnown: true, Solid: 31}}}
	cmd := quake.UserCmd{Msec: 100, Yaw: -22000, Pitch: 150, Buttons: 1, Forward: -300}
	move, ok := p.securityUpperCorridorCombatMove(s, cmd)
	if !ok || move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch || move.Buttons != cmd.Buttons ||
		p.World.Command.MoveSource != "security_upper_corridor" {
		t.Fatalf("want independent corridor movement without cancelling the shot, got %+v, accepted=%t", move, ok)
	}
}
