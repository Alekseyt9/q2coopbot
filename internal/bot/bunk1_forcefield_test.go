package bot

import (
	"os"
	"testing"

	"q2coopbot/internal/quake"
)

func TestBunk1SideHallRejoinsAndBridgeDropIsChecked(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP/AAS")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(assets + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{campaignDestination: "ware1", Nav: nav, goalPoint: quake.Vec3{-3128, 1464, 152.125},
		World: World{Geometry: &g, Goal: "reach_level_exit", Navigation: "unreachable"}}
	s := quake.Snapshot{Map: "bunk1", Health: 25, OnGround: true, PMStateKnown: true, PMFlags: 4, Gravity: 800,
		Self: quake.Vec3{-298.625, 23.625, 32.125}}
	cmd := quake.UserCmd{Msec: 100}
	move, ok := p.bunk1SideHallRejoin(s, cmd)
	if !ok || move.Forward == 0 && move.Side == 0 || p.World.Command.LimitReason != "bunk1_side_hall_rejoin" {
		t.Fatalf("expected a supported step back onto the AAS route, got %+v and %t", move, ok)
	}

	t.Setenv("Q2_BUNK1_BRIDGE_LOW_DROP", "1")
	s.Health, s.Self = 32, quake.Vec3{-512.25, 19.875, 240.125}
	s.Movers = []quake.Mover{{ID: 99, Model: 99, Origin: quake.Vec3{0, -250, 0}, Solid: 31, SolidKnown: true}}
	p.World.Snapshot = s
	p.World.Route = []quake.Waypoint{
		{Position: quake.Vec3{-512, 20, 240.125}, Kind: 7, ToArea: 3907},
		{Position: quake.Vec3{-512, 42, 24.125}, Kind: 7, ToArea: 3907},
	}
	if !p.planWalkOff() || p.jump == nil || !p.jump.drop || p.jump.expectedDamage > 8 {
		t.Fatal("expected the bridge drop to pass the checked landing and damage limits")
	}
}

func TestBunk1WestCrateBypassUsesNorthLane(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{campaignDestination: "ware1", World: World{Geometry: &g, Goal: "reach_level_exit",
		Route: []quake.Waypoint{{Position: quake.Vec3{-1068, 813.9, -40}, Kind: 2, ToArea: 2340}}}}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-916.125, 826.375, -39.875}, OnGround: true,
		Health: 73, PMStateKnown: true, PMFlags: 4, Movers: []quake.Mover{{ID: 96, Model: 96, Solid: 31, SolidKnown: true}}}
	cmd := quake.UserCmd{Msec: 100, Buttons: 1}
	if move, ok := p.bunk1WestCrateBypass(s, cmd); !ok || move.Side >= 0 || move.Forward != 0 || move.Buttons != cmd.Buttons {
		t.Fatalf("expected a supported northward step beside the crate, got %+v and %t", move, ok)
	}
	s.Self[1] = 845
	if move, ok := p.bunk1WestCrateBypass(s, cmd); !ok || move.Forward >= 0 || move.Side != 0 {
		t.Fatalf("expected a supported westward step past the crate, got %+v and %t", move, ok)
	}
	s.Movers = nil
	if _, ok := p.bunk1WestCrateBypass(s, cmd); ok {
		t.Fatal("detoured around a crate absent from the snapshot")
	}
}

func TestBunk1CrateLaneBrakeKeepsStoppingDistance(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP")
	}
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-1915.125, 1153.5, 32.125},
		SelfVelocity: quake.Vec3{-100.875, 11.125, 0}, OnGround: true,
		Health: 100, Gravity: 800, Ducked: true, PMStateKnown: true, PMFlags: 5,
		DeltaAngles: [3]int16{0, -16951, 0}}
	p := Planner{campaignDestination: "ware1", World: World{Geometry: &g, Goal: "reach_level_exit"}}
	cmd := quake.UserCmd{Pitch: -16, Yaw: -19324, Forward: 214, Side: 12, Buttons: 1, Msec: 100}
	move := p.bunk1CrateLaneBrake(s, cmd)
	if move == cmd || move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch || move.Buttons != cmd.Buttons ||
		p.World.Command.MoveSource != "bunk1_crate_lane_brake" {
		t.Fatalf("want a checked brake preserving the shot before the trench, got %+v", move)
	}
	s.Self = quake.Vec3{-1935, 1080.375, 32.125}
	s.SelfVelocity = quake.Vec3{48.375, -235.375, 0}
	s.DeltaAngles, s.Ducked, s.PMFlags = [3]int16{0, -32768, 0}, false, 4
	cmd = quake.UserCmd{Pitch: -555, Yaw: -28056, Forward: -71, Side: -81, Buttons: 1, Msec: 100}
	if move := p.bunk1CrateLaneBrake(s, cmd); move == cmd || move.Buttons != cmd.Buttons {
		t.Fatalf("want a checked brake at the southern end of the trench, got %+v", move)
	}
}

func TestBunk1CrateRoomCanBeReachedFromLowerLane(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP/AAS")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	nav, err := quake.LoadAAS(assets + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{Nav: nav, campaignDestination: "ware1",
		World: World{Goal: "reach_level_exit"}}
	s := quake.Snapshot{Map: "bunk1", Health: 76, Self: quake.Vec3{-2093.5, 1177, -73.375}}
	point, ok := p.bunk1CrateRoomGoal(s)
	if !ok || point != (quake.Vec3{-2144, 1430, -103.875}) {
		t.Fatalf("want the reachable lower entrance, got %v and %t", point, ok)
	}
	s.OnGround, s.Self = true, point
	if point, ok = p.bunk1CrateRoomGoal(s); !ok || point != bunk1CrateLiftButtonStand {
		t.Fatalf("want the crate lift after entering the room, got %v and %t", point, ok)
	}
	p.bunk1CrateRoomReached = false
	s.Self = quake.Vec3{-1942.5, 1711.75, -103.875}
	if point, ok = p.bunk1CrateRoomGoal(s); !ok || point != bunk1CrateLiftButtonStand || !p.bunk1CrateRoomReached {
		t.Fatalf("want the lift from a recorded start inside the room, got %v and %t", point, ok)
	}
}

func TestBunk1LeaveCrateLiftUsesUpperGallery(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP/AAS")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	nav, err := quake.LoadAAS(assets + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Health: 39, Self: quake.Vec3{-1397.625, 1917, 296.125}, OnGround: true,
		Movers: []quake.Mover{{ID: 62, Model: 62, Solid: 31, SolidKnown: true}}}
	p := Planner{Nav: nav, campaignDestination: "ware1", bunk1CrateLiftOpened: true,
		World: World{Geometry: &g, Goal: "reach_level_exit",
			Route: []quake.Waypoint{{Position: quake.Vec3{-1415.1, 1920, -104}, Kind: 2, ToArea: 318}}}}
	cmd := quake.UserCmd{Msec: 100}
	move, ok := p.bunk1LeaveCrateLift(s, cmd, false)
	if !ok || move.Forward <= 0 || move.Yaw != -32768 || p.World.Command.LimitReason != "bunk1_crate_lift_upper_exit" {
		t.Fatalf("want a supported westward step onto the gallery, got %+v and %t", move, ok)
	}
	p.elevator = &elevatorRide{model: 62, stage: "ride"}
	p.World.Goal = "recover_health"
	cmd.Buttons, cmd.Pitch, cmd.Yaw = 1, -873, 3706
	move, ok = p.bunk1LeaveCrateLift(s, cmd, true)
	if !ok || move.Forward == 0 && move.Side == 0 || move.Buttons != cmd.Buttons ||
		move.Pitch != cmd.Pitch || move.Yaw != cmd.Yaw {
		t.Fatalf("want the landing move with the combat shot intact, got %+v and %t", move, ok)
	}
	s.Movers[0].Origin[2] = -12
	if _, ok := p.bunk1LeaveCrateLift(s, cmd, true); ok {
		t.Fatal("attempted the upper exit with the lift below the stop")
	}
	s.Self = quake.Vec3{-1492, 1916.5, 296.125}
	p.World.Route[0].Position[2] = 296
	s.Movers = append(s.Movers,
		quake.Mover{ID: 60, Model: 60, Solid: 31, SolidKnown: true, Origin: quake.Vec3{0, -58, 0}},
		quake.Mover{ID: 61, Model: 61, Solid: 31, SolidKnown: true, Origin: quake.Vec3{0, 58, 0}})
	if move, ok := p.bunk1LeaveCrateLift(s, cmd, true); !ok || move.Forward == 0 && move.Side == 0 || move.Buttons != 1 {
		t.Fatalf("want to finish clearing the doors after reaching the upper floor, got %+v and %t", move, ok)
	}
	s.Self[0] = -1550
	if _, ok := p.bunk1LeaveCrateLift(s, cmd, true); ok || p.elevator != nil || p.routeKnown {
		t.Fatal("want to release movement and clear the old elevator route on the gallery")
	}
}

func TestBunk1CrateRoomRevisitsClosedLiftDoors(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Health: 100, Self: quake.Vec3{-1536.125, 1930.25, -103.875}, OnGround: true,
		Movers: []quake.Mover{{Model: 63, Solid: 31, SolidKnown: true}, {Model: 64, Solid: 31, SolidKnown: true}}}
	p := Planner{campaignDestination: "ware1", bunk1CrateRoomReached: true, bunk1CrateLiftOpened: true,
		World: World{Geometry: &g, Goal: "reach_level_exit"}}
	if point, ok := p.bunk1CrateRoomGoal(s); !ok || point != bunk1CrateLiftButtonStand {
		t.Fatalf("want to return to the lift button after the doors close, got %v and %t", point, ok)
	}
	s.Self = bunk1CrateLiftButtonStand
	if dep := p.bunk1RouteButtonDependency(s); dep == nil || dep.DoorModel != 63 {
		t.Fatalf("want to reactivate the lower doors, got %+v", dep)
	}
	s.Movers[0].Origin[1], s.Movers[1].Origin[1] = 58, -58
	if point, ok := p.bunk1CrateRoomGoal(s); !ok || point != bunk1DescentButtonStand {
		t.Fatalf("want to continue through the open lift doors, got %v and %t", point, ok)
	}
}

func TestBunk1DescentHoldsPositionDuringCombat(t *testing.T) {
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	p := Planner{bunk1DescentDoorOpened: true, routeKnown: true,
		World: World{Geometry: &quake.MapInfo{}, Goal: "reach_level_exit", Command: CommandDecision{AimSource: "policy"}}}
	s := quake.Snapshot{Map: "bunk1", Health: 77, OnGround: true,
		Self:   quake.Vec3{-2368.25, 1923.125, 86.125},
		Movers: []quake.Mover{{Model: 59, Origin: quake.Vec3{0, 0, -210}, Solid: 31, SolidKnown: true}}}
	cmd := quake.UserCmd{Forward: 220, Side: -140, Up: 200, Buttons: 1, Yaw: 170, Pitch: -190}
	held := cmd
	held.Forward, held.Side, held.Up = 0, 0, 0
	if move, ok := p.bunk1DescentCommand(s, cmd, true); !ok || move != held ||
		p.World.Command.AimSource != "policy" || p.bunk1DescentLanded {
		t.Fatalf("want the bot to ride while retaining the shot, got %+v and %t", move, ok)
	}
	s.Self[2], s.Movers[0].Origin[2] = 24.125, -272
	if move, ok := p.bunk1DescentCommand(s, cmd, true); !ok || move != held || !p.bunk1DescentLanded || p.routeKnown {
		t.Fatalf("want observed arrival to trigger a replan, got %+v and %t", move, ok)
	}
}

func TestBunk1GalleryStepsOffCrateInsideGoalArea(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP/AAS")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	nav, err := quake.LoadAAS(assets + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-2072.75, 1767.25, 320.875}, OnGround: true,
		Health: 12, Gravity: 800, Frame: 960}
	for _, model := range []int{1, 20, 21, 22, 50, 51, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67} {
		mover := quake.Mover{ID: model, Model: model, Solid: 31, SolidKnown: true}
		if model == 62 {
			mover.Origin[2] = -394
		}
		s.Movers = append(s.Movers, mover)
	}
	p := Planner{Nav: nav, campaignDestination: "ware1", bunk1CrateLiftOpened: true,
		goalPoint: bunk1DescentButtonStand, World: World{Geometry: &g, Goal: "reach_level_exit", Snapshot: s}}
	if !p.planBunk1GalleryWalkOff(s) || p.jump == nil || !p.jump.drop || p.jump.expectedDamage != 0 ||
		p.jump.landing[2] != 296.125 {
		t.Fatalf("want a verified damage-free step onto the gallery, got %+v", p.jump)
	}
}

func TestBunk1RetreatsFromBerserkOnLowerHealthRoute(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP")
	}
	t.Setenv("Q2_BUNK1_COMBAT_FIRST", "1")
	t.Setenv("Q2_BUNK1_WEST_SPACING", "1")
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	clear := true
	s := quake.Snapshot{Map: "bunk1", Frame: 1040, Health: 17, OnGround: true,
		Self: quake.Vec3{-732.5, 879.875, -39.875}, Enemies: []quake.Object{
			{ID: 363, Class: "monster_berserk", Origin: quake.Vec3{-766.375, 798.375, -39.875}, ClearShot: &clear},
		}}
	p := Planner{campaignDestination: "ware1",
		World: World{Geometry: &g, Goal: "recover_health", Snapshot: s}}
	cmd := quake.UserCmd{Pitch: -1464, Yaw: 13178, Forward: 92, Side: -119, Up: -400, Buttons: 1, Msec: 100}
	move, ok := p.bunk1WestMeleeRetreat(s, cmd)
	if !ok || move.Forward == 0 && move.Side == 0 || move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch || move.Buttons != cmd.Buttons || move.Up != 0 {
		t.Fatalf("want a supported retreat preserving aim and attack, got %+v and %t", move, ok)
	}
	p.World.Goal = "reach_level_exit"
	if _, ok := p.bunk1WestMeleeRetreat(s, cmd); ok {
		t.Fatal("enabled lower health-route retreat during ordinary exit travel")
	}
}

func TestBunk1DismountsTrainOntoWestLanding(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP/AAS")
	}
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(assets + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	train := quake.Mover{ID: 349, Model: 78, SolidKnown: true, Solid: 31, Origin: quake.Vec3{1, 0, 1}}
	s := quake.Snapshot{Map: "bunk1", Frame: 953, Health: 27, OnGround: true,
		Self: quake.Vec3{-924.375, 1024.25, -26.5}, Movers: []quake.Mover{train}}
	old := s
	old.Frame--
	old.Movers = []quake.Mover{train}
	p := Planner{Nav: n, campaignDestination: "ware1", doorPrevious: old,
		goalPoint: quake.Vec3{-3128, 1464, 152.125},
		World:     World{Geometry: &g, Goal: "reach_level_exit", Snapshot: s}}
	move, ok := p.bunk1TrainDismount(s, quake.UserCmd{})
	west := quake.YawTo(s.Self, quake.Vec3{s.Self[0] - 1, s.Self[1], s.Self[2]}, 0)
	if !ok || move.Yaw != west || move.Forward <= 0 || move.Side != 0 || move.Up != 0 {
		t.Fatalf("want a grounded westward dismount, got %+v and %t", move, ok)
	}
	s.Self = quake.Vec3{-840.375, 1053.25, -11.25}
	p.World.Snapshot, p.World.Goal = s, "recover_health"
	p.goalPoint = quake.Vec3{-648, 976, -119.75}
	p.World.Route = []quake.Waypoint{{Position: quake.Vec3{-1009, 1040.9, -35.714}, Kind: 2, ToArea: 2301}}
	if move, ok := p.bunk1TrainDismount(s, quake.UserCmd{}); !ok || move.Yaw != west || move.Forward <= 0 || move.Up != 0 {
		t.Fatalf("want a checked westward roll down the higher half of the ramp, got %+v and %t", move, ok)
	}
	p.doorPrevious.Movers[0].Origin[0] -= 2
	if _, ok := p.bunk1TrainDismount(s, quake.UserCmd{}); ok {
		t.Fatal("attempted to dismount a moving train")
	}
}

func TestBunk1CombatLineRespectsSolidExplosiveWall(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP/AAS")
	}
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{World: World{Map: "bunk1", Geometry: &g}}
	s := quake.Snapshot{Map: "bunk1", Frame: 2549, Health: 99, OnGround: true,
		Self: quake.Vec3{-948, 386.5, 24.125},
		Enemies: []quake.Object{
			{ID: 334, Origin: quake.Vec3{-938.25, 302.25, 24}},
			{ID: 520, Origin: quake.Vec3{-1120, 128, 24}},
		},
		Movers: []quake.Mover{{ID: 394, Model: 93, SolidKnown: true, Solid: 31}},
	}
	for _, solid := range []uint16{31, 0} {
		s.Movers[0].Solid = solid
		p.update(s, assets)
		for _, enemy := range p.World.Snapshot.Enemies {
			if enemy.ClearShot == nil {
				t.Fatalf("soldier %d: missing line-of-fire decision", enemy.ID)
			}
			if want := solid == 0; *enemy.ClearShot != want {
				t.Fatalf("soldier %d: clear shot=%t, want %t with wall solid=%d", enemy.ID, *enemy.ClearShot, want, solid)
			}
		}
		s.Frame++
	}
}

func TestBunk1ClosedFieldSelectsReachableWallRelease(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP/AAS")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	t.Setenv("Q2_BUNK1_WARE1_BUTTON", "1")
	t.Setenv("Q2_BUNK1_WALL_ROUTE_LOOKAHEAD", "0")
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(assets + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	var exit *quake.MapExit
	for _, candidate := range g.Exits() {
		if candidate.Model == 130 {
			exit = &candidate
			break
		}
	}
	if exit == nil {
		t.Fatal("missing authored ware1 exit")
	}
	p := Planner{Campaign: true, campaignDestination: "ware1", Nav: nav,
		World: World{Geometry: &g, Campaign: &CampaignDecision{State: "approach_exit", Exit: exit}}}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-1071.875, 801.875, -39.875}, Frame: 5602, Health: 85, OnGround: true,
		Movers: []quake.Mover{{ID: 394, Model: 93, SolidKnown: true, Solid: 31}, {Model: 139, SolidKnown: true, Solid: 31}}}
	d := p.bunk1WallButtonOnRoute(s)
	if d == nil || d.DoorModel != 93 || d.Activation.Trigger.Model != 94 || d.ProbeFrom != s.Self {
		t.Fatalf("expected the authored explosive wall release from the observed corridor, got %+v", d)
	}
	p.campaignDependency = d
	if route, ok := p.campaignDependencyRoute(s, d.Goal); !ok || len(route) == 0 {
		t.Fatalf("wall release has no reachable approach at %v", d.Goal)
	}
	s.Movers[1].Solid = 0
	if d := p.bunk1WallButtonOnRoute(s); d != nil {
		t.Fatalf("an open field unexpectedly selected a wall detour, got %+v", d)
	}
}

func TestBunk1ForcefieldRecognizesPanelShotBeforeWallObjective(t *testing.T) {
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	field := quake.Mover{Model: 139, SolidKnown: true, Solid: 31}
	panelMoving := quake.Mover{Model: 149, Origin: quake.Vec3{0, 8, 0}}
	panelPressed := quake.Mover{Model: 149, Origin: quake.Vec3{0, 10, 0}}
	for _, tc := range []struct {
		name        string
		movers      []quake.Mover
		wantOpen    bool
		wantPending bool
	}{
		{name: "both outside visibility"},
		{name: "panel has not finished its stroke", movers: []quake.Mover{panelMoving}},
		{name: "still solid", movers: []quake.Mover{panelPressed, field}, wantPending: true},
		{name: "already open", movers: []quake.Mover{panelPressed}, wantOpen: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := &Planner{campaignDestination: "ware1", bunk1ExplosiveCleared: true, routeKnown: true,
				Nav: &quake.Navigator{}, World: World{Geometry: &quake.MapInfo{Entities: []quake.MapEntity{
					{Model: 139, Class: "func_wall", TargetName: "t21"},
					{Model: 149, Class: "func_button", Target: "t21", Health: 2, Wait: -1},
				}}}}
			s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-1255.75, 898.125, 24.125},
				OnGround: true, Movers: tc.movers}
			dependency := p.bunk1ForcefieldDependency(s)
			if p.bunk1ForcefieldCleared != tc.wantOpen || (dependency != nil) != tc.wantPending ||
				p.routeKnown == tc.wantOpen {
				t.Fatalf("cleared=%t pending=%t routeKnown=%t", p.bunk1ForcefieldCleared, dependency != nil, p.routeKnown)
			}
		})
	}
}

func TestBunk1ForcefieldKeepsPanelShotFromQuietPlanner(t *testing.T) {
	t.Setenv("Q2_BUNK1_FORCEFIELD_JUMP", "1")
	s := quake.Snapshot{Map: "bunk1", Frame: 6193, Health: 100, OnGround: true,
		Self: quake.Vec3{-1341.375, 1099.875, 24.125}, Weapon: "Blaster",
		Movers: []quake.Mover{{Model: 139, Solid: 31, SolidKnown: true}, {Model: 149, Solid: 31, SolidKnown: true}}}
	task := &buttonTask{campaign: true, buttonModel: 149, doorModel: 139,
		action: "shoot", phase: "shoot", started: 6190, shotAt: s.Frame, shots: 1}
	p := &Planner{button: task, campaignDependency: &CampaignDependency{DoorModel: 139, Goal: s.Self},
		World: World{Geometry: &quake.MapInfo{}, GeometryStatus: "ready", Goal: "reach_level_exit",
			Command: CommandDecision{MoveSource: "button", AimSource: "button", Skill: "button_shoot"}}}
	plannedShot := quake.UserCmd{Msec: 100, Buttons: 1}
	got, active := p.bunk1ForcefieldCombatShot(s, quake.UserCmd{}, plannedShot)
	if active || got != plannedShot || task.shots != 1 {
		t.Fatalf("the combat pass replaced a panel shot already emitted by the planner: %+v %t", got, active)
	}
}
