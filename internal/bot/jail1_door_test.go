package bot

import (
	"os"
	"testing"

	"q2coopbot/internal/quake"
)

func TestJail1ClosedGateRoutesToLiftAndThenExitButton(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/jail1.aas"); os.IsNotExist(err) {
		t.Skip("requires jail1 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "jail1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(root + "/maps/jail1.aas")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{Nav: nav, World: World{Geometry: &g}}
	d := CampaignDecision{}
	s := quake.Snapshot{Map: "jail1", Self: quake.Vec3{-2239.875, 107.5, 40.125}, Health: 99}
	s.Movers = []quake.Mover{{Model: 8, Solid: 31, SolidKnown: true}}
	if goal, ok := p.jail1ExitGoal(s, &d); !ok || goal != jail1GateLiftLanding || d.State != "ride_jail1_gate_lift" {
		t.Fatalf("expected the upper gate lift, got %v and %s", goal, d.State)
	}
	s.Self = jail1GateLiftLanding
	s.Movers = []quake.Mover{{Model: 2, Solid: 31, SolidKnown: true}}
	if goal, ok := p.jail1ExitGoal(s, &d); !ok || goal != jail1GateButtonStand || d.State != "press_jail1_gate_button" {
		t.Fatalf("expected the upper pressure plate, got %v and %s", goal, d.State)
	}
	s.Self = quake.Vec3{-2177.875, 188.25, 40.125}
	s.Movers = []quake.Mover{{Model: 8, Origin: quake.Vec3{0, 0, 258}}, {Model: 61}}
	if goal, ok := p.jail1ExitGoal(s, &d); !ok || goal != jail1ExitButtonStand || d.State != "press_jail1_exit_button" {
		t.Fatalf("expected the exit floor button, got %v and %s", goal, d.State)
	}
	p.Campaign = true
	p.CampaignRoute = []string{"jail1", "jail2"}
	p.jail1Gate.liftMissed = true
	s.Self = jail1GateGalleryRejoin
	s.Movers = nil
	if goal, ok := p.campaignGoal(s); !ok || p.World.Campaign.Exit == nil ||
		p.World.Campaign.State != "leave_jail1_gate_gallery" || goal != p.World.Campaign.Exit.Center {
		t.Fatalf("expected the native exit goal after rejoining the upper gallery, got %v and %+v", goal, p.World.Campaign)
	}
}

func TestJail1CanalSwimClimbsWhileFollowingUnderwaterReach(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/jail1.aas"); os.IsNotExist(err) {
		t.Skip("requires jail1 BSP")
	}
	g, err := quake.LoadMap(root, "jail1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "jail1", Self: quake.Vec3{-1345.625, -2026.25, -181.5}, Health: 43}
	p := &Planner{Campaign: true, campaignDestination: "jail2", World: World{Geometry: &g, Goal: "reach_level_exit"}}
	p.World.Route = []quake.Waypoint{{Position: quake.Vec3{-1398, -2038, -160}, Kind: 8}}
	cmd := quake.UserCmd{Msec: 100, Buttons: 1}
	move, ok := p.jail1CanalSwim(s, cmd)
	if !ok || move.Up <= 0 || move.Forward >= 0 || move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch {
		t.Fatalf("expected the same shot with a westward ascent, got %+v %t", move, ok)
	}
	s.Self[2] = 88.125
	if _, ok := p.jail1CanalSwim(s, cmd); ok {
		t.Fatal("swim guard acted on dry ground")
	}
	s.Self = quake.Vec3{-1852.125, -1403.875, -162.25}
	p.World.Goal = "recover_health"
	p.World.Route = []quake.Waypoint{{Position: quake.Vec3{-1866.881, -1393.218, -88}, Kind: 9}}
	if move, ok = p.jail1CanalSwim(s, cmd); !ok || move.Up <= 0 || move.Buttons != cmd.Buttons {
		t.Fatalf("expected the basin exit command while aiming during recovery, got %+v %t", move, ok)
	}
	s.Self = quake.Vec3{-1071.875, -2048, -124.25}
	p.World.Goal = "reach_level_exit"
	p.World.Route = []quake.Waypoint{{Position: quake.Vec3{-1295, -2038.625, -160}, Kind: 8, ToArea: 4376}}
	if move, ok = p.jail1CanalSwim(s, cmd); !ok || move.Up >= 0 || move.Side >= 0 || move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw {
		t.Fatalf("expected to dive north toward the divider opening, got %+v %t", move, ok)
	}
	s.Self = quake.Vec3{-1071.875, -2046.875, -123.5}
	if move, ok = p.jail1CanalSwim(s, cmd); !ok || move.Up >= 0 || move.Side >= 0 {
		t.Fatalf("missed submerged waist at the divider surface: %+v %t", move, ok)
	}
	s.Self[2] = -121
	if _, ok = p.jail1CanalSwim(s, cmd); ok {
		t.Fatal("attempted a dive above the waterline")
	}
	s.Self = quake.Vec3{-1071.875, -2016, -160}
	if move, ok = p.jail1CanalSwim(s, cmd); !ok || move.Up != 0 || move.Forward >= 0 {
		t.Fatalf("expected to swim west through the divider, got %+v %t", move, ok)
	}
	s.Self = quake.Vec3{-1373.875, -2013.875, -131.125}
	p.World.Route = []quake.Waypoint{{Position: quake.Vec3{-1396.93, -2019.96, -160}, Kind: 8, ToArea: 4172}}
	if move, ok = p.jail1CanalSwim(s, cmd); !ok || move.Up >= 0 || move.Buttons != cmd.Buttons {
		t.Fatalf("expected dive below overhang: %+v", move)
	}
	s.Self[2] = -160
	if move, ok = p.jail1CanalSwim(s, cmd); !ok || move.Forward >= 0 || move.Up != 0 {
		t.Fatalf("expected turn below overhang: %+v", move)
	}
}

func TestJail1ExitButtonApproachOverClosedPlatform(t *testing.T) {
	g, n := loadMatrixLevel(t, "jail1")
	s := quake.Snapshot{Map: "jail1", Health: 55, OnGround: true, Self: quake.Vec3{-2156, 308, 48.125}, Movers: []quake.Mover{{Model: 61, SolidKnown: true, Solid: 31}, {Model: 25, SolidKnown: true, Solid: 31}}}
	p := Planner{Campaign: true, Nav: n, campaignDestination: "jail2", jail1Gate: jail1GateProgress{activated: true}, World: World{Geometry: g, Goal: "reach_level_exit", Campaign: &CampaignDecision{}}}
	goal, ok := p.jail1ExitGoal(s, p.World.Campaign)
	if !ok || goal != jail1ExitButtonStand {
		t.Fatal(goal)
	}
	cmd := quake.UserCmd{Msec: 100, Yaw: -8318, Pitch: 505, Buttons: 1}
	move, ok := p.jail1ExitMove(s, cmd)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[1] < 8 || move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch || p.World.Command.MoveSource != "jail1_exit_deck" {
		t.Fatal("failed to approach exit button", move)
	}
	s.Movers[0].Origin[2] = -46
	if _, ok := p.jail1ExitMove(s, cmd); ok {
		t.Fatal("tried to walk on a descending platform")
	}
}

func TestJail1RejoinsRouteFromSpawnAlcove(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/jail1.aas"); os.IsNotExist(err) {
		t.Skip("requires jail1 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "jail1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(root + "/maps/jail1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "jail1", Self: quake.Vec3{-46.125, -3596.25, 88.125}, OnGround: true, Health: 100}
	p := &Planner{Campaign: true, campaignDestination: "jail2", Nav: nav,
		goalPoint: quake.Vec3{-2156, 380, -72}, World: World{Geometry: &g, Goal: "reach_level_exit", Navigation: "unreachable"}}
	cmd := quake.UserCmd{Msec: 100, Buttons: 1}
	move, ok := p.jail1StartRejoin(s, cmd)
	if !ok || move.Side >= 0 || move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw {
		t.Fatalf("expected a northward step with the original shot, got %+v %t", move, ok)
	}
	p.World.Navigation = "ready"
	if _, ok := p.jail1StartRejoin(s, cmd); ok {
		t.Fatal("an established route was interrupted")
	}
}

func TestJail1TurbineRequiresTheFuseAndAnObservedStop(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/jail1.aas"); os.IsNotExist(err) {
		t.Skip("requires jail1 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "jail1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(root + "/maps/jail1.aas")
	if err != nil {
		t.Fatal(err)
	}
	d := &CampaignDecision{}
	p := &Planner{Nav: nav, World: World{Geometry: &g, Campaign: d}}
	s := quake.Snapshot{Map: "jail1", Frame: 10, Self: jail1FuseStand, Health: 100, OnGround: true, Weapon: "Blaster",
		Movers: []quake.Mover{{Model: 60, Solid: 31, SolidKnown: true}, {Model: 62, Origin: quake.Vec3{-1632, -976, 88}}}}
	if goal, ok := p.jail1TurbineGoal(s, d); !ok || goal != jail1FuseStand {
		t.Fatalf("expected the firing stand, got %v %t", goal, ok)
	}
	if shot, ok := p.jail1ObstacleShot(s, quake.UserCmd{}); !ok || shot.Buttons&1 == 0 {
		t.Fatalf("the original fuse should be reachable with a Blaster shot: %+v", shot)
	}
	s.Movers = s.Movers[1:]
	s.Frame = 11
	p.jail1TurbineGoal(s, d)
	s.Frame = 16
	s.Movers[0].Angles[1] = 45
	p.jail1TurbineGoal(s, d)
	if p.jail1Turbine.stopped {
		t.Fatal("absence of the fuse alone cannot prove the fan stopped")
	}
	s.Frame = 21
	p.jail1TurbineGoal(s, d)
	if !p.jail1Turbine.stopped {
		t.Fatal("the fan did not register as stopped after repeated unchanged observations")
	}
}

func TestJail1CrouchesOverLoweredEntryDoor(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/jail1.aas"); os.IsNotExist(err) {
		t.Skip("requires jail1 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "jail1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "jail1", Self: quake.Vec3{-321.875, -3180.125, 88.125},
		Health: 68, Gravity: 800, OnGround: true,
		Movers: []quake.Mover{{Model: 50, Origin: quake.Vec3{0, 0, -122}, Solid: 31, SolidKnown: true}}}
	p := &Planner{campaignDestination: "jail2", World: World{Geometry: &g, Goal: "reach_level_exit"}}
	cmd := quake.UserCmd{Msec: 100}
	move, ok := p.jail1StepOverEntryDoor(s, cmd)
	if !ok || move.Up >= 0 || move.Forward >= 0 || move.Side != 0 {
		t.Fatalf("want a crouched move west from the south approach, got %+v %t", move, ok)
	}
	s.Self = quake.Vec3{-350, -3164.125, 88.125}
	move, ok = p.jail1StepOverEntryDoor(s, cmd)
	if !ok || move.Up >= 0 || !p.ware1StepUpClear(s, move) {
		t.Fatalf("want a supported crouched step over door 50, got %+v %t", move, ok)
	}
	s.Movers[0].Origin[2] = -115
	if _, ok := p.jail1StepOverEntryDoor(s, cmd); ok {
		t.Fatal("attempted to cross before the door reached its lower stop")
	}
	s.Movers[0].Origin[2] = -122
	visible := true
	s.Enemies = []quake.Object{{Origin: quake.Vec3{-340, -2960, 88}, ClearShot: &visible}}
	if _, ok := p.jail1StepOverEntryDoor(s, cmd); ok {
		t.Fatal("started the crossing during visible combat")
	}
	s.Self = quake.Vec3{-397.25, -3136.25, 94.125}
	p.World.Goal = "recover_health"
	cmd.Buttons, cmd.Pitch, cmd.Yaw = 1, 1258, -7747
	move, ok = p.jail1StepOverEntryDoor(s, cmd)
	if !ok || move.Up >= 0 || move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch {
		t.Fatalf("want to finish crossing while preserving combat aim and fire, got %+v %t", move, ok)
	}
}
