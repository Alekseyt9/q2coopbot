package bot

import (
	"os"
	"testing"

	"q2coopbot/internal/quake"
)

func TestWare2CargoStairsCancelJumpRunup(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "ware2")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{
		Map: "ware2", Health: 100, OnGround: true,
		Self: quake.Vec3{-381.5, 448.25, -39.875}, SelfVelocity: quake.Vec3{-88, -102.25, 0},
	}
	p := Planner{
		jump: &jumpFlight{phase: 0},
		World: World{Geometry: &g, Goal: "reach_level_exit",
			Campaign: &CampaignDecision{State: "unlock_ware2_cargo_doors"}},
	}
	move, ok := p.ware2CargoStairWalk(s, quake.UserCmd{Up: 200, Msec: 100})
	if !ok || move.Up != 0 || p.jump != nil || p.World.Command.MoveSource != "ware2_cargo_stair_walk" {
		t.Fatalf("expected supported walk in place of jump preparation, got %+v, accepted=%v", move, ok)
	}
	p.jump = &jumpFlight{phase: 2, airborne: true}
	if _, ok := p.ware2CargoStairWalk(s, quake.UserCmd{}); ok || p.jump == nil {
		t.Fatal("must preserve a jump already in flight")
	}
}

func TestWare2NorthStairsKeepCombatAim(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "ware2")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{
		Map: "ware2", Health: 100, OnGround: true,
		Self: quake.Vec3{109.875, 257.75, 216.125}, SelfVelocity: quake.Vec3{-38.375, 92.25, 0},
	}
	p := Planner{
		campaignDestination: "jail1", ware2Power: ware2PowerProgress{powered: true},
		World: World{Geometry: &g, Goal: "reach_level_exit",
			Campaign: &CampaignDecision{State: "unlock_ware2_cargo_doors"}},
	}
	shot := quake.UserCmd{Pitch: 137, Yaw: 4915, Buttons: 1, Forward: 180, Msec: 100}
	move, ok := p.ware2NorthStairsMove(s, shot, true)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] >= 0 ||
		move.Pitch != shot.Pitch || move.Yaw != shot.Yaw || move.Buttons != shot.Buttons {
		t.Fatalf("want westward movement with original shot, got %+v, step %+v, accepted=%v", move, step, ok)
	}
	s.OnGround = false
	if _, ok := p.ware2NorthStairsMove(s, shot, true); ok {
		t.Fatal("must not override an airborne command")
	}
}

func TestWare2SouthRampKeepsCombatOnUpperRoute(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "ware2")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{campaignDestination: "jail1", World: World{Geometry: &g, Goal: "reach_level_exit"}}
	s := quake.Snapshot{Map: "ware2", Health: 90, OnGround: true,
		Self: quake.Vec3{806, -771.25, 24.125}}
	fire := quake.UserCmd{Yaw: 12345, Pitch: 150, Buttons: 1, Msec: 100}
	move, ok := p.ware2SouthRampMove(s, fire, true)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[1] >= 0 ||
		move.Yaw != fire.Yaw || move.Pitch != fire.Pitch || move.Buttons != fire.Buttons {
		t.Fatalf("want supported alignment with unchanged aim and attack, got %+v and %t", move, ok)
	}
	s.Self = quake.Vec3{852, -787, 24.125}
	move, ok = p.ware2SouthRampMove(s, fire, true)
	step = predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] <= 0 {
		t.Fatalf("want an eastward step onto the ramp, got %+v and %t", move, ok)
	}
	s.Self = quake.Vec3{1281.75, -567.5, 152.125}
	s.SelfVelocity = quake.Vec3{-41.25, 8.625, 0}
	move, ok = p.ware2SouthRampMove(s, fire, true)
	step = predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] <= 0 {
		t.Fatalf("want an eastward turn across the top platform, got %+v and %t", move, ok)
	}
}

func TestWare2UpperExitRoutesToWallConsole(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "ware2")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(root + "/maps/ware2.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{
		Map: "ware2", Frame: 480, Health: 47, OnGround: true,
		Self:   quake.Vec3{1407.875, -523.875, 152.125},
		Movers: []quake.Mover{{Model: 60, Solid: 31, SolidKnown: true}},
	}
	p := Planner{Nav: nav, campaignDestination: "jail1", World: World{Geometry: &g}}
	d := p.ware2UpperExitDependency(s)
	if d == nil || d.DoorModel != 60 || d.Activation.Trigger.Model != 56 ||
		quake.Distance(d.Goal, quake.Vec3{1058, -224, 152.125}) > 20 {
		t.Fatalf("want route to the authored button, got %+v", d)
	}
	d.ButtonMoved, d.buttonMovedAt = true, 480
	s.Frame = 560
	if !ware2UpperExitBlastPending(s, d) {
		t.Fatal("bot can approach before the timed sequence finishes")
	}
	s.Frame = 575
	if ware2UpperExitCleared(s, d) {
		t.Fatal("a moved button does not clear a solid wall")
	}
	s.Movers = nil
	if !ware2UpperExitCleared(s, d) {
		t.Fatal("expected removal to be verified at the original wall probe")
	}
	s.Self = d.Goal
	if ware2UpperExitCleared(s, d) {
		t.Fatal("wall outside the console's view must not prove removal")
	}
	if ware2UpperExitBlastPending(s, d) {
		t.Fatal("wall verification was still blocked after the sequence")
	}
}

func TestWare2ExitStairsWaitForEveryTread(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "ware2")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(root + "/maps/ware2.aas")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{Nav: nav, campaignDestination: "jail1", World: World{Geometry: &g}}
	s := quake.Snapshot{Map: "ware2", Health: 76, Frame: 1000, OnGround: true,
		Self: quake.Vec3{1696, -185, 152.125}, Movers: []quake.Mover{{Model: 45, Solid: 31, SolidKnown: true}}}
	d := p.ware2ExitStairsDependency(s)
	if d == nil || d.Activation.Trigger.Model != 44 || d.Goal != (quake.Vec3{1778, -96, 152.125}) {
		t.Fatalf("want route to the stair button, got %+v", d)
	}
	d.ButtonMoved = true
	s.Movers[0].Origin[2] = -18
	if ware2ExitStairsReady(s, d) {
		t.Fatal("only the top tread has finished")
	}
	for model := 46; model <= 53; model++ {
		s.Movers = append(s.Movers, quake.Mover{Model: model, Solid: 31, SolidKnown: true,
			Origin: quake.Vec3{0, 0, float64(model-55)*16 - 2}})
	}
	if !ware2ExitStairsReady(s, d) {
		t.Fatal("all treads are in their final positions")
	}
	p.World.Goal = "reach_level_exit"
	s.Self = quake.Vec3{1691.625, -187.25, 152.125}
	shot := quake.UserCmd{Yaw: 8192, Buttons: 1, Msec: 100}
	move, ok := p.ware2ExitStairsMove(s, shot)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] >= 0 || move.Buttons != shot.Buttons || move.Yaw != shot.Yaw {
		t.Fatalf("want supported movement from the rim to the first tread, got %+v and %t", move, ok)
	}
}

func TestWare2ClosedLowerDoorUsesManualButton(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "ware2")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(root + "/maps/ware2.aas")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{Campaign: true, Nav: nav, campaignDestination: "jail1",
		World: World{Geometry: &g, Goal: "reach_level_exit"}}
	s := quake.Snapshot{Map: "ware2", Health: 48, Frame: 1200, OnGround: true,
		Self:   quake.Vec3{2305.125, 35.75, -231.875},
		Movers: []quake.Mover{{Model: 9, Solid: 31, SolidKnown: true, Origin: quake.Vec3{0, 0, 2}}}}
	parent := &CampaignDependency{DoorModel: 11, State: "approach_activation"}
	p.campaignDependency = parent
	p.discoverCampaignDependency(s, -40, 0)
	d := p.campaignDependency
	if d == nil || d.Parent != parent || d.DoorModel != 9 || d.Activation.Trigger.Model != 7 ||
		d.Goal != (quake.Vec3{2462, 304, -231.875}) {
		t.Fatalf("want manual button for an observed closed lower door, got %+v", d)
	}
	approach := s
	approach.Self = quake.Vec3{2606.875, 278.875, -231.875}
	p.World.Navigation = "ready"
	shot := quake.UserCmd{Yaw: 8192, Buttons: 1, Msec: 100}
	move, ok := p.ware2ConsoleCombatMove(approach, shot)
	step := predictCombatGroundStep(approach, move)
	if !ok || step == nil || step.Displacement[0] >= 0 || move.Buttons != shot.Buttons || move.Yaw != shot.Yaw {
		t.Fatalf("want westward final leg with no AAS waypoints, got %+v and %t", move, ok)
	}
	p.World.Campaign = &CampaignDecision{}
	expired := s
	expired.Frame += 301
	p.campaignDependencyGoal(expired)
	if p.campaignDependency != nil {
		t.Fatal("bot remained stuck on the expired lower door objective")
	}
	s.Self = quake.Vec3{2173, 190.75, -231.875}
	s.Frame = p.campaignDependencyRetry
	s.Movers[0].Model = 11
	s.Movers[0].Origin = quake.Vec3{}
	p.discoverCampaignDependency(s, 3, 32)
	d = p.campaignDependency
	if d == nil || d.DoorModel != 11 || d.Activation.Trigger.Model != 10 || d.Goal != (quake.Vec3{2368, 158, -231.875}) {
		t.Fatalf("want button for the next lower door, got %+v", d)
	}
}
