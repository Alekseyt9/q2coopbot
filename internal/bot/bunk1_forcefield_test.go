package bot

import (
	"math"
	"os"
	"testing"

	"q2coopbot/internal/quake"
)

func TestBunk1UnreachableShelfRecovery(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(root + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	for _, at := range []quake.Vec3{{-279.75, 162.625, -103.875}, {-803.875, 431.875, -103.875}, {-744, 399, -103.875}, {-724, 399, -103.875},
		{-649, 137.375, -103.875}, {-636.25, 114.5, -103.875}} {
		s := quake.Snapshot{Map: "bunk1", Self: at, Health: 36, Gravity: 800, OnGround: true, Frame: 42}
		p := Planner{Nav: nav, campaignDestination: "ware1", World: World{Snapshot: s, Geometry: &g, Goal: "reach_level_exit", Navigation: "unreachable"}}
		cmd := quake.UserCmd{Msec: 100}
		next, ok := p.bunk1PitShelfDescent(s, cmd)
		if !ok {
			t.Fatalf("no shelf escape at %v", at)
		}
		if at[0] < -732 {
			step := predictCombatGroundStep(s, next)
			if step == nil || step.Displacement[0] <= 0 {
				t.Fatal("failed to leave recess", next)
			}
		} else if p.jump == nil || !p.jump.bunk1PitShelfDrop || math.Abs(p.jump.landing[2]+167.875) > 2 {
			t.Fatalf("no verified landing at %v: %+v", at, p.jump)
		}
		p.jump = nil
		p.World.Navigation = "ready"
		if _, ok := p.bunk1PitShelfDescent(s, cmd); ok {
			t.Fatal("overrode a valid route")
		}
	}
}

func TestBunk1LeavesLadderUnderClosedHatch(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP")
	}
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-1736.125, -3.875, 103.75}, Health: 38,
		Movers: []quake.Mover{{Model: 27, Solid: 31, SolidKnown: true, Origin: quake.Vec3{-1728, 44, 148}}}}
	p := Planner{Campaign: true, campaignDestination: "ware1", routeKnown: true, World: World{Geometry: &g}}
	cmd := quake.UserCmd{Up: 200, Msec: 100}
	move, ok := p.bunk1ClosedHatchRejoin(s, cmd)
	if !ok || move.Yaw != 16384 || move.Forward <= 0 || move.Up != 0 || p.routeKnown {
		t.Fatalf("expected northward release from the blocked ladder, got %+v (%t)", move, ok)
	}
	s.Self[2], s.OnGround = 24.125, true
	p.World.Route = []quake.Waypoint{{Kind: 6, ToArea: 4341}}
	if _, ok := p.bunk1ClosedHatchRejoin(s, cmd); !ok {
		t.Fatal("expected to avoid starting the climb under the closed hatch")
	}
	p.Nav, err = quake.LoadAAS(root + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s.Self = quake.Vec3{-1741, 9.5, 24.125}
	goal := quake.Vec3{-3128, 1464, 152.125}
	short := []quake.Waypoint{{Kind: 6, ToArea: 4341, Position: quake.Vec3{-1735, -5, 312}}}
	if route, ok := p.bunk1RouteAroundClosedHatch(s, goal, short, p.Nav); !ok || len(route) == 0 || route[0].Position[1] < 40 {
		t.Fatalf("expected the north corridor around the closed hatch, got %+v (%t)", route[:min(3, len(route))], ok)
	}
	s.Movers[0].Solid = 0
	if _, ok := p.bunk1ClosedHatchRejoin(s, cmd); ok {
		t.Fatal("an unobstructed hatch must leave normal climbing available")
	}
}

func TestBunk1BridgeCrossingDoesNotChasePitKit(t *testing.T) {
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	p := Planner{campaignDestination: "ware1"}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-529.5, 193.625, 24.125}, Health: 17, OnGround: true,
		Movers: []quake.Mover{{Model: 99, Origin: quake.Vec3{0, -248, 0}}}}
	kit := quake.Vec3{-232, 216, -103.75}
	if p.bunk1HealthRouteAllowed(s, kit) {
		t.Fatal("wanted the bot to finish crossing the open bridge")
	}
	s.Self = quake.Vec3{-240, 216, -103.75}
	if !p.bunk1HealthRouteAllowed(s, kit) {
		t.Fatal("the kit is useful when approached from the lower floor")
	}
}

func TestBunk1RaisedSpawnLiftRejoinsFromWesternEdge(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP/AAS")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(root + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{79.75, -848.125, 24.125},
		Health: 79, OnGround: true, Movers: []quake.Mover{{Model: 143, Solid: 31, SolidKnown: true}}}
	p := Planner{Nav: nav, campaignDestination: "ware1", goalPoint: quake.Vec3{-3128, 1464, 152.125},
		World: World{Geometry: &g, Goal: "reach_level_exit", Navigation: "unreachable"}}
	move, ok := p.bunk1SpawnLiftRejoin(s, quake.UserCmd{Msec: 100})
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] <= 0 || step.Displacement[1] <= 0 {
		t.Fatalf("want a supported step toward the connected lift area, got %+v and %+v", move, p.World.Command)
	}
}

func TestBunk1NorthRampRejoinsFromOuterSlope(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP/AAS")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(root + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	for _, trial := range []struct {
		start quake.Vec3
		next  quake.Waypoint
	}{
		{quake.Vec3{-755.625, 996.75, .625}, quake.Waypoint{Kind: 2, ToArea: 2306, Position: quake.Vec3{-1039, 991, -40}}},
		{quake.Vec3{-742, 985.375, 2.625}, quake.Waypoint{Kind: 2, ToArea: 2305, Position: quake.Vec3{-753.1, 991, .843}}},
	} {
		s := quake.Snapshot{Map: "bunk1", Self: trial.start, Health: 30, Gravity: 800, OnGround: true, PMStateKnown: true, PMFlags: 4}
		p := Planner{Nav: n, campaignDestination: "ware1", goalPoint: quake.Vec3{-3128, 1464, 152.125},
			routeKnown: true, World: World{Geometry: &g, Goal: "reach_level_exit", Route: []quake.Waypoint{trial.next}}}
		fire := quake.UserCmd{Msec: 100, Yaw: 1000, Pitch: 300, Buttons: 1}
		move, ok := p.bunk1NorthRampRejoin(s, fire)
		step := predictCombatGroundStep(s, move)
		if !ok || step == nil || step.Displacement[0] >= 0 || step.Displacement[1] <= 0 ||
			p.routeKnown || move.Yaw != fire.Yaw || move.Pitch != fire.Pitch || move.Buttons != fire.Buttons {
			t.Fatalf("from %v, want a supported diagonal with aim and fire preserved, got %+v and %+v", trial.start, move, p.World.Command)
		}
	}
}

func TestBunk1WestStairStepDescendsVerifiedTread(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []float64{-954.875, -977.125} {
		target := quake.Vec3{x, 415.375, 24.125}
		p := Planner{campaignDestination: "ware1", World: World{Geometry: &g, Goal: "reach_level_exit",
			Route: []quake.Waypoint{{Kind: 2, Position: target}}}}
		s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{x, 399.375, 24.125}, Health: 49, OnGround: true}
		move, ok := p.bunk1WestStairStep(s, quake.UserCmd{Msec: 100}, target)
		step := predictCombatGroundStep(s, move)
		if !ok || step == nil || step.Displacement[1] <= 0 || move.Up != 0 || p.World.Command.MoveSource != "bunk1_west_stair_step" {
			t.Fatalf("want a northward step down to the next tread, got %+v and %+v", move, p.World.Command)
		}
	}
}

func TestBunk1WestCorridorRiseClearsRiserBeforeMovingWest(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-1128.375, 1700.375, -7.875},
		Frame: 100, Health: 100, OnGround: true}
	p := Planner{campaignDestination: "ware1", World: World{Geometry: &g, Goal: "reach_level_exit", Snapshot: s,
		Route: []quake.Waypoint{{Kind: 2, ToArea: 1712, Position: quake.Vec3{-1481, 1696, 24}}}}}
	if !p.planBunk1WestCorridorRise(s) {
		t.Fatal("wanted a checked rise from the recorded approach")
	}
	cmd, ok := p.jumpCommand(quake.UserCmd{Msec: 100})
	if !ok || cmd.Up != 200 || cmd.Forward != 0 || cmd.Side != 0 {
		t.Fatalf("want to jump vertically first, got %+v", cmd)
	}
	p.World.Snapshot.Frame++
	p.World.Snapshot.OnGround = false
	p.World.Snapshot.Self[2] = 28
	cmd, ok = p.jumpCommand(quake.UserCmd{Msec: 100})
	if !ok || cmd.Forward <= 0 || cmd.Up != 0 {
		t.Fatalf("want to move west after clearing the riser, got %+v", cmd)
	}
}

func TestBunk1WallThirdGapRejoinsTakeoff(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP/AAS")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	t.Setenv("Q2_BUNK1_FORCEFIELD_JUMP", "1")
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(root + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-1351.25, 689, 24.125},
		Health: 36, Gravity: 800, OnGround: true, PMStateKnown: true, PMFlags: 4,
		Movers: []quake.Mover{{ID: 401, Model: 95, Solid: 31, SolidKnown: true}}}
	p := Planner{Nav: n, campaignDestination: "ware1", campaignDependency: &CampaignDependency{DoorModel: 93},
		World: World{Geometry: &g, Goal: "reach_level_exit", Snapshot: s,
			Route: []quake.Waypoint{{Kind: 2, ToArea: 3055, Position: quake.Vec3{-1365, 695.1, -40}}}}}
	fire := quake.UserCmd{Msec: 100, Yaw: 1000, Pitch: 300, Buttons: 1}
	move, ok := p.bunk1ForcefieldGapCombatMove(s, fire)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] <= 0 || step.Displacement[1] >= 0 ||
		move.Yaw != fire.Yaw || move.Pitch != fire.Pitch || move.Buttons != fire.Buttons {
		t.Fatalf("want movement toward the takeoff with aim and fire preserved, got %+v and %+v", move, p.World.Command)
	}
}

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
	s.Self = quake.Vec3{355.25, -912, 24.125}
	move, ok = p.bunk1SideHallRejoin(s, cmd)
	if !ok || move.Forward <= 0 || move.Yaw != 16384 {
		t.Fatalf("expected a northward step out of the east alcove, got %+v and %t", move, ok)
	}

	t.Setenv("Q2_BUNK1_BRIDGE_LOW_DROP", "1")
	s.Health, s.Self = 21, quake.Vec3{-512.25, 19.875, 240.125}
	s.Movers = []quake.Mover{{ID: 99, Model: 99, Origin: quake.Vec3{0, -250, 0}, Solid: 31, SolidKnown: true}}
	p.World.Snapshot = s
	p.World.Route = []quake.Waypoint{
		{Position: quake.Vec3{-512, 20, 240.125}, Kind: 7, ToArea: 3907},
		{Position: quake.Vec3{-512, 42, 24.125}, Kind: 7, ToArea: 3907},
	}
	if !p.planWalkOff() || p.jump == nil || !p.jump.drop || p.jump.expectedDamage > 8 {
		t.Fatal("expected the bridge drop to pass the checked landing and damage limits")
	}
	s.Health = 20
	if p.affordableBunk1BridgeDrop(s, p.World.Route, p.World.Route[1].Position, 8) {
		t.Fatal("the descent must leave at least thirteen health")
	}
	s.Health = 21
	s.Enemies = []quake.Object{{Origin: quake.Vec3{-512, 96, 24.125}}}
	if p.affordableBunk1BridgeDrop(s, p.World.Route, p.World.Route[1].Position, 8) {
		t.Fatal("the low-health descent must leave space from enemies at the landing")
	}
}

func TestBunk1HealthRouteBypassesExplosiveCrate(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	t.Setenv("Q2_BUNK1_WALL_CRATE_BYPASS", "")
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-1429.125, 705.5, -39.875}, OnGround: true, Health: 27,
		Movers: []quake.Mover{{Model: 95, Solid: 31, SolidKnown: true}}}
	p := Planner{campaignDestination: "ware1", goalPoint: quake.Vec3{-1472, 760, 24.125},
		World: World{Geometry: &g, Goal: "recover_health"}}
	cmd := quake.UserCmd{Msec: 100}
	move, ok := p.bunk1WallCrateBypass(s, cmd)
	if !ok || move.Forward >= 0 {
		t.Fatalf("expected to move away from the crate, got %+v and %t", move, ok)
	}
	s.Self = quake.Vec3{-1440, 610, -39.875}
	if move, ok := p.bunk1WallCrateBypass(s, cmd); !ok || move.Forward <= 0 {
		t.Fatalf("expected to cross along the southern side, got %+v and %t", move, ok)
	}
	s.Movers = nil
	if move, ok := p.bunk1WallCrateBypass(s, cmd); ok || move != cmd {
		t.Fatal("an absent crate should not interrupt the health route")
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
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-913.125, 809.25, -39.875}, OnGround: true,
		Health: 73, PMStateKnown: true, PMFlags: 4, Movers: []quake.Mover{{ID: 96, Model: 96, Solid: 31, SolidKnown: true}}}
	cmd := quake.UserCmd{Msec: 100, Buttons: 1}
	if move, ok := p.bunk1WestCrateBypass(s, cmd, true); !ok || move.Side >= 0 || move.Forward != 0 || move.Buttons != cmd.Buttons {
		t.Fatalf("expected a supported northward step beside the crate, got %+v and %t", move, ok)
	}
	s.Self[1] = 845
	if move, ok := p.bunk1WestCrateBypass(s, cmd, true); !ok || move.Forward >= 0 || move.Side != 0 {
		t.Fatalf("expected a supported westward step past the crate, got %+v and %t", move, ok)
	}
	s.Movers = nil
	if _, ok := p.bunk1WestCrateBypass(s, cmd, true); ok {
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
	s.Self = quake.Vec3{-1907.125, 1123.5, 32.125}
	s.SelfVelocity, s.DeltaAngles = quake.Vec3{}, [3]int16{}
	s.Ducked, s.PMFlags = true, 5
	p.World.Route = []quake.Waypoint{{Kind: 2, ToArea: 1774, Position: quake.Vec3{-1943, 1596, 32}}}
	cmd = quake.UserCmd{Pitch: -555, Yaw: 16384, Forward: -300, Buttons: 1, Msec: 100}
	move = p.bunk1CrateLaneBrake(s, cmd)
	if move.Forward <= 0 || move.Side != 0 || move.Buttons != cmd.Buttons ||
		move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch || p.World.Command.MoveSource != "bunk1_crate_lane_advance" {
		t.Fatalf("want supported northbound movement along the rim while firing, got %+v", move)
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

func TestBunk1RejoinsLowerCrateLaneFromUnreachableTrench(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP/AAS")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-2140.375, 1054.375, -103.875}, OnGround: true, Health: 80}
	p := Planner{campaignDestination: "ware1", World: World{
		Geometry: &g, Goal: "reach_level_exit", Navigation: "unreachable", Snapshot: s,
	}}
	fire := quake.UserCmd{Yaw: 16384, Buttons: 1, Msec: 100}
	move, ok := p.bunk1RejoinCrateLane(s, fire)
	if !ok || move.Forward <= 0 || move.Yaw != fire.Yaw || move.Buttons != fire.Buttons {
		t.Fatalf("want supported movement towards the crate lane while firing, got %+v", move)
	}
	p.World.Navigation = "ready"
	if _, ok := p.bunk1RejoinCrateLane(s, fire); ok {
		t.Fatal("recovery must yield when navigation has a route")
	}
}

func TestBunk1RejoinsWestLaneFromHatch(t *testing.T) {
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
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-1697.375, 1463.5, 24.125}, OnGround: true, Health: 33,
		Movers: []quake.Mover{{Model: 70, Solid: 31, SolidKnown: true}}}
	p := Planner{Nav: nav, campaignDestination: "ware1", goalPoint: quake.Vec3{-2184, 1536, 24.125},
		World: World{Geometry: &g, Goal: "reach_level_exit", Navigation: "unreachable", Snapshot: s}}
	fire := quake.UserCmd{Yaw: -32768, Buttons: 1, Msec: 100}
	move, ok := p.bunk1RejoinCrateLane(s, fire)
	if !ok || move.Forward <= 0 || move.Yaw != fire.Yaw || move.Buttons != fire.Buttons {
		t.Fatalf("want a supported westward step while firing, got %+v, active %t", move, ok)
	}
}

func TestBunk1LeavesRampWhenRouteHasNoVerifiedLanding(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP/AAS")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(root + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{Nav: nav, campaignDestination: "ware1", goalPoint: quake.Vec3{-2184, 1536, 24.125},
		World: World{Geometry: &g, Navigation: "ready", Command: CommandDecision{MoveLimitReason: "no_verified_landing"}}}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-835.625, 1024.75, -13.75}, Health: 67, OnGround: true,
		Movers: []quake.Mover{{Model: 78, Origin: quake.Vec3{1, 0, 1}, Solid: 31, SolidKnown: true}}}
	fire := quake.UserCmd{Msec: 100, Yaw: 16384, Buttons: 1}
	move, ok := p.bunk1LeaveDisconnectedRamp(s, fire)
	if !ok || move.Forward <= 0 || move.Yaw != fire.Yaw || move.Buttons != fire.Buttons {
		t.Fatalf("want a supported northbound rejoin while firing, got %+v and %t", move, ok)
	}
	p.World.Command.MoveLimitReason = ""
	if _, ok := p.bunk1LeaveDisconnectedRamp(s, fire); ok {
		t.Fatal("an ordinary ready route must keep control")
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
	s.Self = quake.Vec3{-1361.125, 1926.75, 296.125}
	if move, ok := p.bunk1LeaveCrateLift(s, cmd, false); !ok || move.Forward <= 0 || move.Yaw != -32768 {
		t.Fatalf("want a westward step from the supported eastern edge of the deck, got %+v and %t", move, ok)
	}
	s.Self[0] = -1320
	if _, ok := p.bunk1LeaveCrateLift(s, cmd, false); ok {
		t.Fatal("attempted the upper exit from beyond the live platform")
	}
	s.Self = quake.Vec3{-1397.625, 1917, 296.125}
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
	s.Self = quake.Vec3{-1390.875, 1967.875, 296.125}
	s.Movers[0].Origin[2] = 0
	move, ok = p.bunk1LeaveCrateLift(s, cmd, true)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[1] >= 0 || math.Abs(step.Displacement[0]) > 1 || move.Buttons != 1 {
		t.Fatalf("want to align with the upper doors on the deck, got %+v and %t", move, ok)
	}
	s.Self = quake.Vec3{-1473.75, 1921.875, 296.125}
	s.CollisionBodies = []quake.Object{{ID: 125, Solid: 8290, Origin: quake.Vec3{-1504, 1922, 296.125}}}
	cmd.Forward, cmd.Side = -206, 367
	move, ok = p.bunk1LeaveCrateLift(s, cmd, true)
	if !ok || move.Forward != 0 || move.Side != 0 || move.Buttons != 1 || move.Yaw != cmd.Yaw ||
		p.World.Command.MoveSource != "bunk1_crate_lift_upper_exit_hold" {
		t.Fatalf("want to hold and fire behind a blocked doorway, got %+v and %t", move, ok)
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

func TestBunk1WallLipDropLandsAwayFromBerserker(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Skipf("requires bunk1 BSP: %v", err)
	}
	nav, err := quake.LoadAAS(root + "/maps/bunk1.aas")
	if err != nil {
		t.Skipf("requires bunk1 AAS: %v", err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-928.625, 756, 24.125}, Health: 20,
		Gravity: 800, OnGround: true,
		Enemies: []quake.Object{{Class: "monster_berserk", Origin: quake.Vec3{-959.5, 794.375, -39.875}}}}
	p := Planner{Nav: nav, campaignDestination: "ware1", goalPoint: quake.Vec3{-1280, 906, 24.125},
		World: World{Geometry: &g, Goal: "reach_level_exit", Snapshot: s},
		campaignDependency: &CampaignDependency{DoorModel: 93, State: "approach_activation",
			Activation: quake.Activation{Trigger: quake.MapEntity{Model: 94}}}}
	cmd := quake.UserCmd{Msec: 100, Buttons: 1, Yaw: 1600}
	move, ok := p.bunk1WallLipDrop(s, cmd)
	if !ok || p.jump == nil || p.jump.expectedDamage != 0 ||
		quake.Distance(p.jump.landing, s.Enemies[0].Origin) < 88 || move.Yaw != cmd.Yaw || move.Buttons != cmd.Buttons {
		t.Fatalf("want a supported drop away from the berserker while firing, got %+v and %+v", move, p.jump)
	}
	s.Enemies[0].Origin = p.jump.landing
	p.World.Snapshot = s
	p.jump = nil
	if _, ok := p.bunk1WallLipDrop(s, cmd); ok || p.jump != nil {
		t.Fatal("decline the drop when a monster occupies the landing")
	}
}

func TestBunk1WallShelfRejoinsReachableFloor(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Skipf("requires bunk1 BSP: %v", err)
	}
	nav, err := quake.LoadAAS(root + "/maps/bunk1.aas")
	if err != nil {
		t.Skipf("requires bunk1 AAS: %v", err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-934.125, 338.625, 40.125},
		OnGround: true, Ducked: true, Health: 62}
	p := Planner{Nav: nav, campaignDestination: "ware1", goalPoint: quake.Vec3{-2184, 1536, 24.125},
		World: World{Geometry: &g, Goal: "reach_level_exit", Navigation: "unreachable"}, routeKnown: true}
	cmd := quake.UserCmd{Msec: 100, Yaw: 1600, Pitch: -2000, Buttons: 1}
	move, ok := p.bunk1WallShelfRejoin(s, cmd)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] >= 0 || p.routeKnown || move.Up >= 0 ||
		move.Pitch != cmd.Pitch || move.Yaw != cmd.Yaw || move.Buttons != cmd.Buttons {
		t.Fatalf("want a crouched westward step off the lip with aim and shot intact, got %+v (%t)", move, ok)
	}
}

func TestBunk1DescentButtonRampRejoinsFloor(t *testing.T) {
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "bunk1")
	if err != nil {
		t.Skipf("requires bunk1 BSP: %v", err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-2036.625, 1763.5, 324.625}, OnGround: true, Health: 14}
	p := Planner{World: World{Geometry: &g}, campaignDestination: "ware1",
		goalPoint: bunk1DescentButtonStand, bunk1CrateLiftOpened: true}
	cmd := quake.UserCmd{Msec: 100, Yaw: 24045}
	move, ok := p.bunk1DescentCommand(s, cmd, false)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[1] <= 0 || move.Up != 0 || move.Yaw != cmd.Yaw {
		t.Fatalf("expected supported downhill motion, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{-2111.125, 1763.5, 324.625}
	cmd.Buttons = 1
	move, ok = p.bunk1DescentCommand(s, cmd, true)
	step = predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[1] <= 0 || move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw {
		t.Fatalf("expected to descend from the west end of the ramp while firing, got %+v (%t)", move, ok)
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

func TestBunk1DescentRecognizesDeckEdge(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-2321.75, 1872.5, 24.125}, Health: 23, OnGround: true,
		Movers: []quake.Mover{{Model: 59, Origin: quake.Vec3{0, 0, -272}, Solid: 31, SolidKnown: true}}}
	p := Planner{bunk1DescentDoorOpened: true, World: World{Geometry: &g, Goal: "reach_level_exit"}}
	cmd := quake.UserCmd{Msec: 100, Yaw: 170, Pitch: -190, Buttons: 1}
	rim := s
	rim.Self = quake.Vec3{-2399.125, 1967.75, 246.125}
	rim.Movers = []quake.Mover{{Model: 59, Origin: quake.Vec3{0, 0, -50}, Solid: 31, SolidKnown: true}}
	align, active := p.bunk1DescentCommand(rim, cmd, true)
	shift := predictCombatGroundStep(rim, align)
	if !active || shift == nil || shift.Displacement[0] <= 0 || shift.Displacement[1] >= 0 || align.Buttons != cmd.Buttons || align.Yaw != cmd.Yaw || p.bunk1DescentLanded {
		t.Fatal("did not center on moving deck from north rim", align, shift)
	}
	move, ok := p.bunk1DescentCommand(s, cmd, true)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] >= 0 || step.Displacement[1] <= 0 ||
		move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw || p.bunk1DescentLanded {
		t.Fatalf("want to align on the bottom deck while firing, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{-2415.375, 1898, 24.125}
	move, ok = p.bunk1DescentCommand(s, cmd, true)
	step = predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] <= 0 || step.Displacement[1] <= 0 || p.bunk1DescentLanded {
		t.Fatalf("want to center from the southwest lift rim before the gallery handoff, got %+v (%t)", move, ok)
	}
	s.Self[2], s.Movers[0].Origin[2] = 66.125, -270
	s.Gravity = 800
	p.World.Snapshot = s
	move, ok = p.bunk1DescentCommand(s, cmd, true)
	if !ok || p.jump == nil || !p.jump.drop || move.Buttons != cmd.Buttons || p.bunk1DescentLanded {
		t.Fatalf("want a checked drop from the stranded rim onto the observed platform, got %+v (%t)", move, ok)
	}
}

func TestBunk1AbandonsBoardingAfterCombatAcrossRooms(t *testing.T) {
	g, n := loadMatrixLevel(t, "bunk1")
	board := quake.Waypoint{Position: quake.Vec3{-878.864, -64, 25}, Kind: 11, Model: 100, Rise: 202, ToArea: 3931, ElevatorPhase: "board"}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{.125, -17.625, 24.125}, Health: 86, OnGround: true, Movers: []quake.Mover{{Model: 100, SolidKnown: true, Solid: 31, Origin: quake.Vec3{0, 0, -202}}}}
	p := Planner{Campaign: true, Nav: n, campaignDestination: "ware1", routeKnown: true, World: World{Geometry: g, Snapshot: s}, elevator: &elevatorRide{model: 100, toArea: 3931, stage: "board", gate: board.Position}}
	in := quake.UserCmd{Msec: 100}
	if out := p.elevatorCommand(in, board); out != in || p.elevator != nil || p.routeKnown || p.World.Elevator != "replan_distant_boarding" {
		t.Fatal("stale elevator controller", out, p.World.Elevator)
	}
}

func TestBunk1MissedDescentUsesCheckedLoweredDeck(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Skipf("requires bunk1 BSP: %v", err)
	}
	n, err := quake.LoadAAS(root + "/maps/bunk1.aas")
	if err != nil {
		t.Skipf("requires bunk1 AAS: %v", err)
	}
	p := Planner{Nav: n, campaignDestination: "ware1", World: World{Geometry: &g, Goal: "reach_level_exit"}}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-2310.25, 1920.75, 296.125}, Health: 56,
		Gravity: 800, OnGround: true,
		Movers: []quake.Mover{{Model: 59, Origin: quake.Vec3{0, 0, -272}, Solid: 31, SolidKnown: true},
			{Model: 66, Solid: 31, SolidKnown: true}, {Model: 67, Solid: 31, SolidKnown: true}}}
	if !p.planBunk1MissedDescent(s) || p.jump == nil || !p.jump.drop || !p.bunk1DescentDoorOpened {
		t.Fatalf("want a checked walk-off onto the lowered deck, got %+v", p.jump)
	}
	p.jump = nil
	s.Health = 15
	if p.planBunk1MissedDescent(s) {
		t.Fatal("decline the drop without enough health")
	}
	s.Health, s.Movers[0].Origin[2] = 56, -30
	if p.planBunk1MissedDescent(s) {
		t.Fatal("wait for a moving platform")
	}
}

func TestBunk1CrateLiftReboardsBehindClosedDoors(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-1471.75, 1940, -97.875}, Health: 98, OnGround: true,
		Movers: []quake.Mover{{ID: 62, Model: 62, Origin: quake.Vec3{0, 0, -394}, Solid: 31, SolidKnown: true},
			{ID: 63, Model: 63, Solid: 31, SolidKnown: true}, {ID: 64, Model: 64, Solid: 31, SolidKnown: true}}}
	p := Planner{campaignDestination: "ware1", bunk1CrateRoomReached: true,
		World: World{Geometry: &g, Goal: "reach_level_exit"}}
	cmd := quake.UserCmd{Msec: 100}
	if move, ok := p.bunk1BoardCrateLiftFromRecess(s, cmd); !ok || move.Forward <= 0 ||
		p.World.Command.MoveSource != "route" || !p.bunk1CrateLiftOpened {
		t.Fatalf("want to step onto the platform from inside the closed doors, got %+v and %t", move, ok)
	}
	s.Self = quake.Vec3{-1471.875, 1967.875, -97.875}
	p.bunk1CrateLiftOpened = false
	if move, ok := p.bunk1BoardCrateLiftFromRecess(s, cmd); !ok || move.Forward <= 0 || !p.bunk1CrateLiftOpened {
		t.Fatal("still facing sealed doors from north rim", move, ok)
	}
}

func TestBunk1SpawnLiftUpperStopQuantization(t *testing.T) {
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, n := loadMatrixLevel(t, "bunk1")
	p := Planner{Campaign: true, CampaignRoute: []string{"bunk1", "ware1"}, Nav: n, campaignDestination: "ware1", World: World{Geometry: g, Goal: "reach_level_exit"}}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-922.125, -63.875, 232.25}, Health: 100, OnGround: true, Movers: []quake.Mover{{ID: 421, Model: 100, SolidKnown: true, Solid: 31, Origin: quake.Vec3{0, 0, .125}}}}
	if m, ok := p.bunk1MainLiftRejoin(s, quake.UserCmd{Msec: 100}, false); !ok || m.Forward <= 0 {
		t.Fatal("did not leave top", m)
	}
	s.Movers[0].Origin[2] = -8
	if _, ok := p.bunk1MainLiftRejoin(s, quake.UserCmd{Msec: 100}, false); ok {
		t.Fatal("exited too early")
	}
}

func TestBunk1ReopensCrateLiftAfterFallingFromDescentGallery(t *testing.T) {
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "bunk1")
	if err != nil {
		t.Skipf("requires bunk1 BSP: %v", err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-1536.5, 1924.25, -103.875}, OnGround: true, Health: 17,
		Movers: []quake.Mover{{Model: 63, Solid: 31, SolidKnown: true}, {Model: 64, Solid: 31, SolidKnown: true}}}
	p := Planner{campaignDestination: "ware1", bunk1CrateRoomReached: true, bunk1CrateLiftOpened: true,
		bunk1DescentDoorOpened: true, World: World{Geometry: &g, Goal: "reach_level_exit"}}
	if goal, ok := p.bunk1CrateRoomGoal(s); !ok || goal != bunk1CrateLiftButtonStand {
		t.Fatalf("want the lower lift button after falling, got %v (%t)", goal, ok)
	}
	s.Self = bunk1CrateLiftButtonStand
	d := p.bunk1RouteButtonDependency(s)
	if d == nil || d.DoorModel != 63 || d.Activation.Trigger.Model != 65 {
		t.Fatalf("want the native lower doors to reopen, got %+v", d)
	}
	s.Self = quake.Vec3{-2000, 1920, 296.125}
	s.Movers[0].Model, s.Movers[1].Model = 66, 67
	if goal, ok := p.bunk1CrateRoomGoal(s); !ok || goal != bunk1DescentButtonStand || p.bunk1DescentDoorOpened {
		t.Fatalf("want to revisit the upper button after its doors close, got %v (%t)", goal, ok)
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

func TestBunk1LavaBankBrakesBeforeFalling(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP")
	}
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-2075.25, 2433.125, 24.125}, OnGround: true,
		Health: 74, Gravity: 800, Frame: 1362, PMFlags: 4, PMStateKnown: true,
		SelfVelocity: quake.Vec3{299.125, -21.375, 0}, DeltaAngles: [3]int16{0, -27414, 0}}
	for _, model := range []int{2, 30, 31, 45, 48, 49, 50, 51} {
		mover := quake.Mover{ID: model, Model: model, Solid: 31, SolidKnown: true}
		switch model {
		case 45:
			mover.Origin[2] = -506
		case 48:
			mover.Origin[1] = -58
		case 49:
			mover.Origin[1] = 58
		}
		s.Movers = append(s.Movers, mover)
	}
	p := Planner{bunk1DescentLanded: true, World: World{Geometry: &g}}
	cmd := quake.UserCmd{Pitch: -352, Yaw: 3916, Forward: -176, Side: -219, Buttons: 1, Msec: 100}
	move := p.bunk1LavaBankBrake(s, cmd)
	if move == cmd || move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch || move.Buttons != cmd.Buttons ||
		p.World.Command.MoveSource != "bunk1_lava_bank_brake" {
		t.Fatalf("want to reserve stopping distance while retaining the shot, got %+v", move)
	}
}

func TestBunk1DescentGalleryRecognizesLowerFloorAfterMissingLift(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Skipf("requires bunk1 BSP: %v", err)
	}
	nav, err := quake.LoadAAS(assets + "/maps/bunk1.aas")
	if err != nil {
		t.Skipf("requires bunk1 AAS: %v", err)
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-2337.5, 2081.75, 24.125}, Health: 60, OnGround: true,
		Movers: []quake.Mover{{Model: 50, Origin: quake.Vec3{58, 0, 0}, Solid: 31, SolidKnown: true},
			{Model: 51, Origin: quake.Vec3{-58, 0, 0}, Solid: 31, SolidKnown: true},
			{Model: 59, Solid: 31, SolidKnown: true}}}
	p := Planner{campaignDestination: "ware1", Nav: nav, routeKnown: true,
		World: World{Geometry: &g, Goal: "reach_level_exit", Navigation: "unreachable"}}
	goal, ok := p.bunk1CrateRoomGoal(s)
	if !ok || goal != bunk1LavaBridgeEntry || !p.bunk1DescentLanded || p.routeKnown {
		t.Fatalf("want route to the lava bridge after reaching the fixed lower gallery, got %v (%t)", goal, ok)
	}
	p.bunk1LavaBridgeCrossed, p.bunk1PoolLiftLanded, p.bunk1PoolButtonPressed = true, true, true
	goal, ok = p.bunk1CrateRoomGoal(s)
	if !ok || goal != bunk1LavaBridgeEntry || p.bunk1LavaBridgeCrossed || p.bunk1PoolLiftLanded || !p.bunk1PoolButtonPressed {
		t.Fatalf("want the bridge route after returning to the lower gallery with the pool gate still open, got %v (%t)", goal, ok)
	}
}

func TestBunk1DescentGalleryUsesClearSideOfOpenDoor(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP")
	}
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-2326.125, 2019.125, 24.125}, Health: 4, OnGround: true,
		Movers: []quake.Mover{{Model: 50, Origin: quake.Vec3{58, 0, 0}, Solid: 31, SolidKnown: true},
			{Model: 51, Origin: quake.Vec3{-58, 0, 0}, Solid: 31, SolidKnown: true}}}
	p := Planner{bunk1DescentLanded: true, World: World{Geometry: &g, Goal: "reach_level_exit",
		Route: []quake.Waypoint{{Kind: 2, Position: quake.Vec3{-2318.9, 2304, 24}}}}}
	fire := quake.UserCmd{Msec: 100, Yaw: 1000, Buttons: 1}
	move, ok := p.bunk1LeaveDescentGallery(s, fire)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] >= 0 || step.Displacement[1] <= 0 ||
		move.Buttons != fire.Buttons || move.Yaw != fire.Yaw {
		t.Fatalf("want a supported northwest step while firing, got %+v (%t)", move, ok)
	}
	visible := true
	s.Self = quake.Vec3{-2333.625, 2058, 24.125}
	s.Enemies = []quake.Object{{Class: "monster_berserk", Origin: quake.Vec3{-2331.625, 2125.25, 24}, ClearShot: &visible}}
	move, ok = p.bunk1LeaveDescentGallery(s, fire)
	step = predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[1] >= 0 || move.Buttons != fire.Buttons || move.Yaw != fire.Yaw ||
		p.World.Command.MoveSource != "bunk1_descent_gallery_spacing" {
		t.Fatalf("want a supported retreat from the gallery berserker while firing, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{-2326.125, 2019.125, 24.125}
	s.Enemies = nil
	s.Movers[0].Origin[0] = 0
	if _, ok := p.bunk1LeaveDescentGallery(s, fire); ok {
		t.Fatal("the bypass depends on the observed open door")
	}
}

func TestBunk1LavaBridgeKeepsCrossingDuringCombat(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-1805.5, 2295.375, 56.375}, Health: 52, OnGround: true,
		Movers: []quake.Mover{{ID: 30, Model: 30, Solid: 31, SolidKnown: true}}}
	p := Planner{bunk1DescentLanded: true, World: World{Geometry: &g, Goal: "recover_health",
		Command: CommandDecision{AimSource: "policy"}}}
	cmd := quake.UserCmd{Pitch: -500, Yaw: 16384, Forward: 300, Buttons: 1, Msec: 100}
	move, ok := p.bunk1LavaBridgeCommand(s, cmd, true)
	if !ok || move.Side <= 0 || move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch ||
		p.World.Command.MoveSource != "bunk1_lava_bridge_cross" || p.World.Command.AimSource != "policy" {
		t.Fatalf("want eastward bridge travel under fire while preserving the shot, got %+v and %t", move, ok)
	}
	s.Self = quake.Vec3{-1903.25, 2371.5, 44.125}
	if move, ok = p.bunk1LavaBridgeCommand(s, cmd, true); !ok || move.Forward >= 0 ||
		move.Side <= 0 || move.Buttons != 1 {
		t.Fatalf("want to steer back toward the centerline after knockback, got %+v and %t", move, ok)
	}
	s.Self = quake.Vec3{-1805.5, 2295.375, 56.375}
	s.Movers[0].Origin[2] = -24
	move, ok = p.bunk1LavaBridgeCommand(s, cmd, true)
	if !ok || move.Forward != 0 || move.Side != 0 || move.Buttons != cmd.Buttons {
		t.Fatalf("want to hold when the bridge is out of position, got %+v and %t", move, ok)
	}
	s.Movers[0].Origin[2] = 0
	s.Self = quake.Vec3{-1530.625, 2304.125, 88.125}
	if _, ok := p.bunk1LavaBridgeCommand(s, cmd, true); !ok || p.bunk1LavaBridgeCrossed {
		t.Fatal("released bridge movement before the bot cleared the east lip")
	}
	s.Self = quake.Vec3{-1459, 2304.125, 88.125}
	if _, ok := p.bunk1LavaBridgeCommand(s, cmd, true); !ok || !p.bunk1LavaBridgeCrossed {
		t.Fatal("the verified east bank did not complete the crossing")
	}
	s.Self = quake.Vec3{-1559, 2317.625, 86.125}
	if move, ok := p.bunk1LavaBridgeCommand(s, cmd, true); !ok || move.Side <= 0 {
		t.Fatalf("want to recover the route after retreating to the lip, got %+v and %t", move, ok)
	}
	p.World.Goal, p.World.Navigation = "reach_level_exit", "unreachable"
	s.Self = quake.Vec3{-1603.25, 2351.5, 81.625}
	if move, ok := p.bunk1LavaBridgeCommand(s, cmd, false); !ok || move.Forward <= 0 {
		t.Fatalf("want to rejoin the east bank after backing onto the deck, got %+v and %t", move, ok)
	}
	s.Self = quake.Vec3{-1462.625, 2303.375, 88.125}
	visible := true
	s.Enemies = []quake.Object{{Class: "monster_berserk", Origin: quake.Vec3{-1397.625, 2292.75, 88}, ClearShot: &visible}}
	cmd.Yaw = 0
	move, ok = p.bunk1LavaBridgeCommand(s, cmd, true)
	if !ok || move.Forward >= 0 || move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch ||
		p.World.Command.MoveSource != "bunk1_lava_bridge_spacing" {
		t.Fatalf("want to back away from the berserker along the bridge while shooting, got %+v and %t", move, ok)
	}
	visible = false
	move, ok = p.bunk1LavaBridgeCommand(s, cmd, false)
	if !ok || move.Forward >= 0 || p.World.Command.MoveSource != "bunk1_lava_bridge_spacing" {
		t.Fatalf("want to keep retreating when the tread briefly blocks the shot, got %+v and %t", move, ok)
	}
}

func TestBunk1LavaBridgeRecordsArrivalPastTheLip(t *testing.T) {
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "bunk1")
	if err != nil {
		t.Skipf("requires bunk1 BSP: %v", err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-1204.875, 2304, 88.125}, OnGround: true, Health: 84}
	p := Planner{campaignDestination: "ware1", bunk1DescentLanded: true, routeKnown: true,
		World: World{Geometry: &g, Goal: "reach_level_exit"}}
	goal, ok := p.bunk1CrateRoomGoal(s)
	if !ok || goal != bunk1PoolButtonStand || !p.bunk1LavaBridgeCrossed || p.routeKnown {
		t.Fatalf("want the pool button after observing the grounded east deck, got %v (%t)", goal, ok)
	}
	p.bunk1LavaBridgeCrossed = false
	s.OnGround = false
	if goal, ok = p.bunk1CrateRoomGoal(s); !ok || goal != bunk1LavaBridgeEntry || p.bunk1LavaBridgeCrossed {
		t.Fatalf("an airborne observation should keep the bridge goal, got %v (%t)", goal, ok)
	}
}

func TestBunk1PoolHallRejoinsUnderLowCeiling(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP/AAS")
	}
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(assets + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-1453.25, 2196.75, -7.875}, Health: 37,
		OnGround: true, Ducked: true, PMStateKnown: true, PMFlags: 5, Gravity: 800, DeltaAngles: [3]int16{0, -32768, 0},
		Movers: []quake.Mover{{ID: 45, Model: 45, Solid: 31, SolidKnown: true, Origin: quake.Vec3{0, 0, -506}}}}
	for _, model := range []int{30, 31, 48, 49} {
		s.Movers = append(s.Movers, quake.Mover{ID: model, Model: model, Solid: 31, SolidKnown: true})
	}
	p := Planner{Nav: nav, routeKnown: true, bunk1LavaBridgeCrossed: true,
		World: World{Geometry: &g, Goal: "reach_level_exit", Command: CommandDecision{AimSource: "policy"}}}
	cmd := quake.UserCmd{Pitch: -6499, Yaw: -19137, Buttons: 1, Msec: 100}
	move, ok := p.bunk1RejoinPoolHall(s, cmd, true)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[1] <= 0 || move.Up >= 0 ||
		move.Buttons != 1 || move.Yaw != cmd.Yaw || p.routeKnown {
		t.Fatalf("want a crouched move north while retaining aim and shot, got %+v and %t", move, ok)
	}
}

func TestBunk1PoolTakeoffBrakesBeforeUpperDrop(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP")
	}
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-1064.25, 1588.75, 88.125}, Health: 82,
		OnGround: true, PMStateKnown: true, PMFlags: 4, Gravity: 800, Frame: 1406,
		SelfVelocity: quake.Vec3{14.75, -110, 0}, DeltaAngles: [3]int16{0, 24245, 0}}
	p := Planner{bunk1LavaBridgeCrossed: true, World: World{Geometry: &g}}
	cmd := quake.UserCmd{Pitch: 9411, Yaw: 23892, Forward: -119, Side: 394, Buttons: 1, Msec: 100}
	move := p.bunk1PoolTakeoffBrake(s, cmd)
	if move == cmd || move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch || move.Buttons != 1 ||
		p.World.Command.MoveSource != "bunk1_pool_takeoff_brake" {
		t.Fatalf("want to reserve braking distance on the upper route, got %+v", move)
	}
}

func TestBunk1PoolJumpApproachesWhileAimingAtDistantEnemy(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP/AAS")
	}
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(assets + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	visible := true
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-1094.375, 1523.125, 88.125}, Health: 95,
		OnGround: true, PMStateKnown: true, PMFlags: 4, Gravity: 800, Frame: 1160,
		Enemies: []quake.Object{{ID: 270, Origin: quake.Vec3{-395.75, 1375.5, 88}, ClearShot: &visible}}}
	p := Planner{Nav: nav, bunk1LavaBridgeCrossed: true, World: World{Geometry: &g, Goal: "reach_level_exit",
		Snapshot: s, Command: CommandDecision{MoveSource: "policy", AimSource: "policy"},
		Route: []quake.Waypoint{{Position: quake.Vec3{-1103, 1521, 88}, Kind: 5, ToArea: 848},
			{Position: quake.Vec3{-1169, 1329, 88}, Kind: 5, ToArea: 848}}}}
	cmd := quake.UserCmd{Pitch: 1353, Yaw: 25898, Buttons: 1, Msec: 100}
	move, ok := p.bunk1PoolJumpCombatCommand(s, cmd)
	if !ok || move.Forward == 0 && move.Side == 0 || move.Pitch != cmd.Pitch || move.Yaw != cmd.Yaw ||
		move.Buttons != 1 || p.World.Command.AimSource != "policy" {
		t.Fatalf("want the checked approach while retaining the shot, got %+v and %t", move, ok)
	}
	s.Enemies[0].Origin = quake.Vec3{-1060, 1530, 88}
	p.jump = nil
	if _, ok := p.bunk1PoolJumpCombatCommand(s, cmd); ok {
		t.Fatal("took over movement while a close enemy was in view")
	}
	s.Self = quake.Vec3{-1093.5, 1520.25, 88.125}
	s.Enemies[0].Origin = quake.Vec3{-395.75, 1375.5, 88}
	p.World.Snapshot, p.World.Route = s, nil
	p.goalPoint = bunk1PoolButtonStand
	if _, ok := p.bunk1PoolJumpCombatCommand(s, cmd); !ok || p.jump == nil {
		t.Fatal("could not reacquire the checked jump from the lip without a route")
	}
	if p.jump.from != bunk1PoolJumpStart || !p.jump.preciseTakeoff || p.jump.phase != 0 {
		t.Fatal("route loss changed the verified takeoff or skipped the run-up")
	}
	p.jump = nil
	s.Self = quake.Vec3{-1169.625, 1320.375, 88.125}
	s.SelfVelocity = quake.Vec3{-95, -238.125, -310}
	move, ok = p.bunk1PoolLandingEgress(s, cmd, true)
	if !ok || move.Forward == 0 && move.Side == 0 || move.Pitch != cmd.Pitch || move.Yaw != cmd.Yaw ||
		move.Buttons != 1 || p.World.Command.MoveSource != "bunk1_pool_landing_egress" {
		t.Fatalf("want to steer along the landing ledge while retaining the shot, got %+v and %t", move, ok)
	}
	s.Self = quake.Vec3{-1236, 1306, 88.125}
	s.SelfVelocity = quake.Vec3{}
	if move, ok = p.bunk1PoolLandingEgress(s, cmd, true); !ok || move.Forward == 0 && move.Side == 0 {
		t.Fatalf("want to walk to the button within the same AAS area, got %+v and %t", move, ok)
	}
}

func TestBunk1PoolReleaseUsesObservedButtonAfterTheBridge(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP/AAS")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(root + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: bunk1PoolButtonStand, Frame: 1054, OnGround: true, Health: 72,
		Movers: []quake.Mover{{Model: 106, Solid: 31, SolidKnown: true}}}
	p := &Planner{Nav: n, campaignDestination: "ware1", bunk1LavaBridgeCrossed: true,
		World: World{Geometry: &g, Goal: "reach_level_exit", Snapshot: s}}
	d := p.bunk1RouteButtonDependency(s)
	if d == nil || d.DoorModel != 107 || d.Activation.Trigger.Model != 106 {
		t.Fatalf("expected the authored pool release after crossing the bridge: %+v", d)
	}
	p.campaignDependency = d
	fire := quake.UserCmd{Msec: 100, Yaw: 450, Pitch: 240, Buttons: 1}
	move, ok := p.campaignDependencyButtonCommand(fire)
	if !ok || move.Forward == 0 && move.Side == 0 || move.Yaw != fire.Yaw || move.Pitch != fire.Pitch || move.Buttons != fire.Buttons {
		t.Fatalf("expected a touch command that preserves the shot: %+v %t", move, ok)
	}
}

func TestBunk1PoolSwimsTowardHigherReach(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP")
	}
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-852, 1392.625, -103.875}, Health: 100, OnGround: true}
	p := Planner{bunk1LavaBridgeCrossed: true, bunk1PoolButtonPressed: true,
		World: World{Geometry: &g, Goal: "reach_level_exit",
			Route:   []quake.Waypoint{{Position: quake.Vec3{-607, 1386.8523, -53.3333}, Kind: 8, ToArea: 588}},
			Command: CommandDecision{AimSource: "policy"}}}
	cmd := quake.UserCmd{Pitch: 4096, Yaw: 4096, Buttons: 1, Msec: 100}
	move, ok := p.bunk1PoolSwimCommand(s, cmd, true)
	if !ok || move.Forward <= 0 || move.Up <= 0 || move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch ||
		move.Buttons != 1 || p.World.Command.MoveSource != "bunk1_pool_swim" || p.World.Command.AimSource != "policy" {
		t.Fatalf("want to swim east and up while keeping the shot, got %+v and %t", move, ok)
	}
	s.Self[2] = 88.125
	if _, ok := p.bunk1PoolSwimCommand(s, cmd, true); ok {
		t.Fatal("sent a swim command on the dry gallery")
	}
}

func TestBunk1PoolRejoinsStairsFromUnderGallery(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP")
	}
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-390.875, 1312.125, 8.125},
		Health: 42, OnGround: true, Ducked: true, PMStateKnown: true, PMFlags: 5, Gravity: 800}
	p := Planner{bunk1LavaBridgeCrossed: true, bunk1PoolButtonPressed: true,
		World: World{Geometry: &g, Goal: "reach_level_exit"}}
	cmd := quake.UserCmd{Msec: 25}
	move, ok := p.bunk1PoolShelfRejoin(s, cmd, false)
	if !ok || move.Forward <= 0 || move.Up >= 0 || p.World.Command.MoveSource != "bunk1_pool_shelf_rejoin" {
		t.Fatalf("want crouched movement toward the foot of the stairs, got %+v and %t", move, ok)
	}
	cmd.Yaw, cmd.Pitch, cmd.Buttons = 2048, 1024, 1
	move, ok = p.bunk1PoolShelfRejoin(s, cmd, true)
	if !ok || move.Forward >= 0 || move.Up >= 0 ||
		move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch || move.Buttons != cmd.Buttons {
		t.Fatalf("want crouched movement while keeping the shot, got %+v and %t", move, ok)
	}
}

func TestBunk1PoolLiftLandingKeepsAimAndAllowsRetry(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{31.375, 437, 296.125}, Health: 74,
		OnGround: true, PMStateKnown: true, PMFlags: 4, Gravity: 800}
	p := Planner{campaignDestination: "ware1", bunk1LavaBridgeCrossed: true,
		bunk1PoolButtonPressed: true, bunk1PoolLiftLanded: true,
		World: World{Geometry: &g, Goal: "reach_level_exit",
			Route: []quake.Waypoint{{Position: quake.Vec3{32, 400.9, 296}, Kind: 2, ToArea: 2149}}}}
	cmd := quake.UserCmd{Forward: 300, Pitch: 512, Yaw: 4096, Buttons: 1, Msec: 100}
	move, ok := p.bunk1PoolLiftLandingCombatMove(s, cmd)
	if !ok || move.Side <= 0 || move.Pitch != cmd.Pitch || move.Yaw != cmd.Yaw || move.Buttons != cmd.Buttons {
		t.Fatalf("want movement along the upper corridor and preserved aim and fire, got %+v and %t", move, ok)
	}
	s.Self = quake.Vec3{0.875, 345.875, 296.125}
	p.World.Route[0] = quake.Waypoint{Position: quake.Vec3{-113.1, 368, 296}, Kind: 2, ToArea: 2163}
	if move, ok := p.bunk1PoolLiftLandingCombatMove(s, cmd); !ok || move.Forward >= 0 {
		t.Fatalf("want to take the west turn before reaching the drop, got %+v and %t", move, ok)
	}
	s.Self = quake.Vec3{-44.5, 374, 296.125}
	s.CollisionBodies = []quake.Object{{ID: 296, Origin: quake.Vec3{-76.75, 392.25, 296}, Solid: 8290}}
	move, ok = p.bunk1PoolLiftLandingCombatMove(s, cmd)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[1] >= 0 ||
		p.World.Command.MoveSource != "bunk1_pool_gallery_bypass" || move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw {
		t.Fatalf("want to sidestep the soldier with aim and fire preserved, got %+v and %+v", move, p.World.Command)
	}
	s.CollisionBodies = nil
	if _, ok := p.bunk1CrateRoomGoal(s); ok || !p.bunk1PoolLiftLanded {
		t.Fatal("returned to lift while on the upper floor")
	}
	s.Self = quake.Vec3{99, 692, 88.125}
	if target, ok := p.bunk1CrateRoomGoal(s); !ok || target != bunk1PoolLiftStand || p.bunk1PoolLiftLanded {
		t.Fatalf("want to retry the lift from the lower floor, got %v and %t", target, ok)
	}
}

func TestBunk1PoolLiftWaitsOnDockDuringCombat(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP/AAS")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{22.125, 572.25, 88.125}, Health: 100, OnGround: true,
		Movers: []quake.Mover{{Model: 79, Solid: 31, SolidKnown: true, Origin: quake.Vec3{0, 0, -30}}}}
	d := &CampaignDependency{DoorModel: 79, ButtonMoved: true}
	p := &Planner{campaignDependency: d, World: World{Geometry: &g, Goal: "reach_level_exit"}}
	fire := quake.UserCmd{Forward: 300, Yaw: 1000, Pitch: 300, Buttons: 1, Msec: 100}
	move, ok := p.bunk1PoolLiftCommand(s, fire, true)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[1] <= 0 || d.LiftBoarding ||
		move.Yaw != fire.Yaw || move.Pitch != fire.Pitch || move.Buttons != fire.Buttons {
		t.Fatalf("expected movement toward the dock with aim and fire preserved: %+v %t", move, ok)
	}
	s.Self = bunk1PoolLiftDock
	move, ok = p.bunk1PoolLiftCommand(s, fire, true)
	if !ok || move.Forward != 0 || move.Side != 0 || d.LiftBoarding || move.Buttons != fire.Buttons {
		t.Fatalf("entered the shaft before the platform arrived: %+v %t", move, ok)
	}
	s.Movers[0].Origin[2] = -208
	move, ok = p.bunk1PoolLiftCommand(s, fire, true)
	step = predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[1] >= 0 || !d.LiftBoarding {
		t.Fatalf("did not board the lowered platform: %+v %t", move, ok)
	}
	s.Self = quake.Vec3{16.125, 528.125, 154.125}
	s.Health = 7
	s.Movers[0].Origin[2] = -142
	p.World.Goal = "recover_health"
	move, ok = p.bunk1PoolLiftCommand(s, fire, true)
	if !ok || !d.LiftBoarded || move.Forward != 0 || move.Side != 0 || move.Buttons != fire.Buttons {
		t.Fatalf("expected to finish the ride from the supported rim while seeking health: %+v %t", move, ok)
	}
	p.World.Goal = "reach_level_exit"
	s.Self = bunk1PoolLiftStand
	s.Movers = []quake.Mover{{Model: 80, Solid: 31, SolidKnown: true}}
	p.World.Snapshot = s
	button, mode, found := g.ButtonForDoor(79)
	if !found || mode != "touch" {
		t.Fatal("missing authored pool lift button")
	}
	p.campaignDependency = &CampaignDependency{DoorModel: 79, Goal: bunk1PoolLiftStand, Activation: quake.Activation{Trigger: button}}
	if move, ok := p.bunk1PoolButtonCombatCommand(fire); !ok ||
		p.World.Command.MoveSource != "bunk1_pool_lift_button" || move.Buttons != fire.Buttons {
		t.Fatalf("could not call the lift while fighting: %+v %t", move, ok)
	}
}

func TestBunk1PoolLiftRetriesAfterMissedBoarding(t *testing.T) {
	s := quake.Snapshot{Map: "bunk1", Frame: 23633, Self: quake.Vec3{62.375, 603.125, 88.125}, OnGround: true,
		Movers: []quake.Mover{{Model: 79, Origin: quake.Vec3{0, 0, -6}}, {Model: 80}}}
	d := &CampaignDependency{DoorModel: 79, ButtonMoved: true, LiftBoarding: true, buttonMovedAt: 23481}
	p := &Planner{campaignDependency: d, routeKnown: true}
	if p.rearmBunk1PoolLift(s, d) || !d.ButtonMoved || !d.LiftBoarding {
		t.Fatal("cleared the boarding task while the lift was still moving")
	}
	s.Movers[0].Origin[2] = 0
	if !p.rearmBunk1PoolLift(s, d) || d.ButtonMoved || d.LiftBoarding || d.started != s.Frame || p.routeKnown {
		t.Fatalf("want a new button attempt after the lift returned to rest, got %+v", d)
	}
}

func TestBunk1CrateLiftReopensDoorsDuringBoarding(t *testing.T) {
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-1536.125, 1920, -103.875}, OnGround: true,
		Movers: []quake.Mover{{Model: 63, Solid: 31, SolidKnown: true}, {Model: 64, Solid: 31, SolidKnown: true}}}
	p := Planner{campaignDestination: "ware1", bunk1CrateRoomReached: true, bunk1CrateLiftOpened: true,
		routeKnown: true, elevator: &elevatorRide{model: 62, stage: "board"}, World: World{Goal: "reach_level_exit"}}
	if goal, ok := p.bunk1CrateRoomGoal(s); !ok || goal != bunk1CrateLiftButtonStand || p.elevator != nil || p.routeKnown {
		t.Fatalf("want route back to the closed lift doors' button, got %v, elevator %+v", goal, p.elevator)
	}
}

func TestBunk1IntermediateLiftResumesRouteAbovePoolGoal(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 AAS")
	}
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(assets + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-1408.375, 2488.875, 408.125}, Health: 100, OnGround: true,
		Movers: []quake.Mover{{ID: 45, Model: 45, Origin: quake.Vec3{0, 0, -506}, Solid: 31, SolidKnown: true}}}
	board := quake.Waypoint{Position: quake.Vec3{-1376, 2447.572265625, -103}, Model: 45, ToArea: 46, Rise: 506, ElevatorPhase: "board"}
	ride := &elevatorRide{model: 45, toArea: 46, gate: board.Position,
		exit: quake.Vec3{-1406, 2512, 411}, stage: "landing_unconfirmed"}
	p := Planner{Nav: n, goalPoint: bunk1PoolButtonStand, bunk1LavaBridgeCrossed: true, elevator: ride,
		route: []quake.Waypoint{board, {Position: ride.exit, Model: 45, ToArea: 46, ElevatorPhase: "exit"}},
		World: World{Geometry: &g, Goal: "reach_level_exit", Snapshot: s}}
	p.elevatorCommand(quake.UserCmd{Msec: 100}, board)
	if p.elevator != nil || len(p.World.Route) == 0 || p.World.Route[0].ToArea != 877 {
		t.Fatalf("want to leave the intermediate lift and follow the upper route, got %+v and %+v", p.elevator, p.World.Route)
	}
}

func TestBunk1PoolLiftSidestepsBlockedLanding(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{63.75, 519.875, 296.125}, Health: 98, OnGround: true,
		Movers: []quake.Mover{{Model: 79, Solid: 31, SolidKnown: true}},
		CollisionBodies: []quake.Object{
			{ID: 260, Origin: quake.Vec3{56, 487.75, 296}, Solid: 8290},
			{ID: 264, Origin: quake.Vec3{-5.125, 552.375, 296}, Solid: 8290},
		}}
	p := Planner{campaignDependency: &CampaignDependency{DoorModel: 79, ButtonMoved: true, LiftBoarded: true},
		World: World{Geometry: &g, Goal: "reach_level_exit"}}
	fire := quake.UserCmd{Yaw: 1000, Pitch: 300, Buttons: 1, Msec: 100}
	move, ok := p.bunk1PoolLiftCommand(s, fire, true)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] <= 0 ||
		p.World.Command.MoveSource != "bunk1_pool_lift_exit_bypass" ||
		move.Yaw != fire.Yaw || move.Pitch != fire.Pitch || move.Buttons != fire.Buttons {
		t.Fatalf("want a right sidestep around the blocked landing with fire preserved, got %+v and %+v", move, p.World.Command)
	}
	s.Self = quake.Vec3{104, 519.875, 296.125}
	move, ok = p.bunk1PoolLiftCommand(s, fire, true)
	step = predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[1] >= 0 {
		t.Fatalf("want a forward step off the right side of the platform, got %+v", move)
	}
}

func TestBunk1PoolHealthShelfKeepsTheUpperRoute(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP")
	}
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{96.25, 754.5, 280.125}, Health: 30, OnGround: true,
		Movers: []quake.Mover{{Model: 79, Solid: 31, SolidKnown: true}}}
	p := Planner{bunk1PoolLiftLanded: true, bunk1LavaBridgeCrossed: true, bunk1PoolButtonPressed: true, goalPoint: quake.Vec3{168, 392, 296.125},
		World: World{Geometry: &g, Goal: "recover_health"}}
	fire := quake.UserCmd{Msec: 100, Yaw: 1000, Pitch: 300, Buttons: 1}
	move := p.bunk1PoolHealthShelfRejoin(s, fire)
	step := predictCombatGroundStep(s, move)
	if step == nil || step.Displacement[0] <= 0 || math.Abs(step.Displacement[1]) > 1 ||
		move.Buttons != fire.Buttons || move.Yaw != fire.Yaw || move.Pitch != fire.Pitch {
		t.Fatalf("want to align on the east strip while retaining the shot, got %+v", move)
	}
	p.World.Goal = "reach_level_exit"
	s.Self = quake.Vec3{146.875, 650, 280.125}
	move = p.bunk1PoolHealthShelfRejoin(s, fire)
	step = predictCombatGroundStep(s, move)
	if step == nil || step.Displacement[1] >= 0 || move.Buttons != fire.Buttons {
		t.Fatalf("want to stay on the east strip after switching to the exit, got %+v", move)
	}
	s.Self = quake.Vec3{160, 599, 280.125}
	move = p.bunk1PoolHealthShelfRejoin(s, fire)
	step = predictCombatGroundStep(s, move)
	if step == nil || step.Displacement[1] >= 0 || move.Buttons != fire.Buttons {
		t.Fatalf("want to step toward the upper landing while retaining the shot, got %+v", move)
	}
	p.bunk1PoolLiftLanded = false
	p.campaignDependency = &CampaignDependency{DoorModel: 79}
	p.routeKnown = true
	s.Self = quake.Vec3{156.75, 691.875, 280.125}
	move = p.bunk1PoolHealthShelfRejoin(s, fire)
	step = predictCombatGroundStep(s, move)
	if step == nil || step.Displacement[1] >= 0 || p.bunk1PoolLiftLanded {
		t.Fatalf("want shelf recovery before confirming the upper floor, got %+v", move)
	}
	s.Self = quake.Vec3{174.375, 571.625, 296.125}
	p.bunk1PoolHealthShelfRejoin(s, fire)
	if !p.bunk1PoolLiftLanded || p.campaignDependency != nil || p.routeKnown {
		t.Fatal("the fixed upper floor must confirm arrival and release the old lift route")
	}
}

func TestBunk1PoolLiftLandingRoutesTowardUpperKitWhileFiring(t *testing.T) {
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "bunk1")
	if err != nil {
		t.Skipf("requires bunk1 BSP: %v", err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{51.625, 475.375, 296.125}, Health: 21, OnGround: true}
	p := Planner{bunk1PoolLiftLanded: true, goalPoint: quake.Vec3{168, 392, 296.125},
		World: World{Geometry: &g, Goal: "recover_health", Route: []quake.Waypoint{
			{Kind: 2, ToArea: 2149, Position: quake.Vec3{32, 400.875, 296.125}},
		}}}
	cmd := quake.UserCmd{Msec: 100, Yaw: 1000, Pitch: 300, Buttons: 1}
	move, ok := p.bunk1PoolLiftLandingCombatMove(s, cmd)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[1] >= 0 || move.Buttons != cmd.Buttons ||
		move.Pitch != cmd.Pitch || move.Yaw != cmd.Yaw {
		t.Fatalf("want to advance toward the upper kit without losing the shot, got %+v (%t)", move, ok)
	}
	p.goalPoint = quake.Vec3{160, 800, 280.125}
	if _, ok := p.bunk1PoolLiftLandingCombatMove(s, cmd); ok {
		t.Fatal("an upper landing controller must not route toward a lower kit")
	}
}

func TestBunk1UpperGalleryBrakesBeforeShaft(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP")
	}
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-462.75, 309.25, 304.125},
		SelfVelocity: quake.Vec3{-300.625, -33.375, 0}, DeltaAngles: [3]int16{0, 21884, 0},
		Health: 100, OnGround: true, PMStateKnown: true, PMFlags: 4, Gravity: 800}
	p := Planner{bunk1PoolLiftLanded: true, World: World{Geometry: &g, Goal: "reach_level_exit"}}
	cmd := quake.UserCmd{Pitch: 8990, Yaw: 24177, Forward: 213, Side: 82, Buttons: 1, Msec: 100}
	move := p.bunk1UpperGalleryBrake(s, cmd, true)
	if move == cmd || move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch || move.Buttons != cmd.Buttons ||
		p.World.Command.MoveSource != "bunk1_upper_gallery_brake" {
		t.Fatalf("want to brake at the shaft while keeping the shot, got %+v", move)
	}
	s.Self = quake.Vec3{-1627.25, 1980.375, 296.125}
	s.SelfVelocity = quake.Vec3{-110, 75, 0}
	p.bunk1PoolLiftLanded = false
	p.bunk1CrateLiftOpened = true
	p.goalPoint = bunk1DescentButtonStand
	move = p.bunk1UpperGalleryBrake(s, cmd, true)
	step := predictCombatGroundStep(s, move)
	if step == nil || step.Displacement[1] >= 0 || move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch ||
		move.Buttons != cmd.Buttons || p.World.Command.MoveSource != "bunk1_crate_gallery_rejoin" {
		t.Fatalf("want to move south toward the crate gallery aisle while firing, got %+v", move)
	}
	s.Self = quake.Vec3{-1659.625, 1910.125, 296.125}
	s.SelfVelocity = quake.Vec3{-209.875, -127.25, 0}
	move = p.bunk1UpperGalleryBrake(s, cmd, true)
	step = predictCombatGroundStep(s, move)
	if step == nil || step.Displacement[0] <= 0 || step.Displacement[1] >= 0 ||
		move.Buttons != cmd.Buttons || p.World.Command.MoveSource != "bunk1_crate_gallery_west_rejoin" {
		t.Fatalf("want to counter westward momentum while keeping the shot, got %+v", move)
	}
	s.Self = quake.Vec3{-1669.75, 2006, 296.125}
	s.SelfVelocity = quake.Vec3{-293.5, -64, 0}
	p.World.Goal = "recover_health"
	p.goalPoint = quake.Vec3{-1888, 1840, 24.125}
	move = p.bunk1UpperGalleryBrake(s, cmd, false)
	step = predictCombatGroundStep(s, move)
	if step == nil || step.Displacement[0] <= 0 || step.Displacement[1] >= 0 ||
		p.World.Command.MoveSource != "bunk1_crate_gallery_west_rejoin" {
		t.Fatalf("want the health route to stay on the gallery, got %+v, step %+v, source %s", move, step, p.World.Command.MoveSource)
	}
}

func TestBunk1OuterAisleBrakesBeforeBasin(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP")
	}
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-208.125, 19.625, 32.125},
		DeltaAngles: [3]int16{-1044, 3300, 0}, Health: 50, OnGround: true,
		PMStateKnown: true, PMFlags: 4, Gravity: 800}
	p := Planner{campaignDestination: "ware1", World: World{Geometry: &g, Goal: "reach_level_exit"}}
	cmd := quake.UserCmd{Pitch: 9152, Yaw: 20188, Forward: 183, Side: -170, Buttons: 1, Msec: 100}
	move := p.bunk1UpperGalleryBrake(s, cmd, true)
	if move == cmd || move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch || move.Buttons != cmd.Buttons ||
		p.World.Command.MoveSource != "bunk1_outer_aisle_brake" {
		t.Fatalf("want to brake at the basin rim while keeping the shot, got %+v", move)
	}
}

func TestBunk1BridgeLipRejoinsConnectedArea(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 AAS")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(assets + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-366.125, 23.25, 240.125}, Health: 39, OnGround: true,
		Movers: []quake.Mover{{ID: 412, Model: 99, Origin: quake.Vec3{0, -250, 0}, Solid: 31, SolidKnown: true}}}
	p := Planner{Nav: n, campaignDestination: "ware1", routeKnown: true,
		World: World{Geometry: &g, Goal: "reach_level_exit", Navigation: "unreachable"}}
	if _, ok := p.bunk1BridgeEntryRoute(s); ok {
		t.Fatal("expected the observed position to have no outgoing bridge route")
	}
	move, ok := p.bunk1BridgeLipRejoin(s, quake.UserCmd{Msec: 100})
	if !ok || move.Forward <= 0 || p.routeKnown || p.World.Command.LimitReason != "bunk1_bridge_lip_rejoin" {
		t.Fatalf("want a supported step and a fresh route, got %+v and %t", move, ok)
	}
	s.Self = quake.Vec3{-472.25, -151.875, 240.125}
	p.World.Goal, p.World.Navigation = "recover_health", "direct_clear"
	p.routeKnown = true
	move, ok = p.bunk1BridgeLipRejoin(s, quake.UserCmd{Msec: 100})
	if !ok || move.Forward <= 0 || p.routeKnown {
		t.Fatalf("want a supported step off the rear lip, got %+v and %t", move, ok)
	}
}

func TestBunk1CriticalHealthRoutesAroundBridgeDrop(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP/AAS")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	t.Setenv("Q2_BUNK1_BRIDGE_LOW_DROP", "1")
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(root + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-512.25, 19.875, 240.125},
		Health: 3, Gravity: 800, OnGround: true,
		Movers: []quake.Mover{{Model: 99, Origin: quake.Vec3{0, -250, 0}}}}
	p := &Planner{Nav: n, Campaign: true, campaignDestination: "ware1",
		World: World{Geometry: &g, Goal: "reach_level_exit"}}
	goal := quake.Vec3{-3128, 1464, 152.125}
	for _, health := range []int16{3, 35} {
		s.Health = health
		route, ok := p.campaignOpenedRoute(s, goal)
		if !ok || len(route) < 2 {
			t.Fatalf("no route at %d HP", health)
		}
		bridgeDrop := route[len(route)-1].Position == (quake.Vec3{-512, 42, 24.125})
		if bridgeDrop != (health == 35) {
			t.Fatalf("wrong choice for bridge drop at %d HP: %t", health, bridgeDrop)
		}
	}
	s.Health = 3
	s.Pickups = []quake.Object{
		{Class: "item_health", HealthAmount: 25, Origin: quake.Vec3{-288, -224, 15}},
		{Class: "item_health", HealthAmount: 10, Origin: quake.Vec3{-632, -288, 207}},
	}
	health, ok := p.healthGoal(s)
	if !ok || health != (quake.Vec3{-632, -288, 216.125}) {
		t.Fatalf("want the upper kit before attempting the drop, got %v %t", health, ok)
	}
	p.World.Goal = "recover_health"
	route, ok := p.campaignOpenedRoute(s, health)
	if !ok || len(route) == 0 || route[len(route)-1].ToArea == 3907 {
		t.Fatal("health route was replaced with the bridge drop")
	}
}

func TestBunk1UpperGalleryAvoidsClosedDoorsAtLowHealth(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP/AAS")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(root + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-192.125, -77, 232.125},
		Health: 19, Gravity: 800, OnGround: true,
		Movers: []quake.Mover{{Model: 103}, {Model: 136}}}
	p := Planner{Campaign: true, campaignDestination: "ware1", Nav: nav,
		World: World{Geometry: &g, Goal: "reach_level_exit"}}
	route, ok := p.campaignOpenedRoute(s, quake.Vec3{-3128, 1464, 152.125})
	if !ok || len(route) == 0 || route[0].Position[0] >= s.Self[0] {
		t.Fatalf("expected detour west from the closed gallery leaves, got %v", route)
	}
	from := s.Self
	for _, step := range route {
		for _, mover := range s.Movers {
			if !g.MoverHullClear(mover, from, step.Position) {
				t.Fatalf("detour crosses closed leaf %d at %v", mover.Model, step.Position)
			}
		}
		from = step.Position
	}
}

func TestBunk1SouthShelfJumpUsesIntermediateLanding(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP/AAS")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(root + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-752.5, -151, 240.125},
		Health: 17, Gravity: 800, OnGround: true}
	p := Planner{Campaign: true, campaignDestination: "ware1", Nav: nav,
		goalPoint: quake.Vec3{-3128, 1464, 152.125},
		World: World{Geometry: &g, Goal: "reach_level_exit", Snapshot: s,
			Route: []quake.Waypoint{
				{Position: quake.Vec3{-752, -151, 240}, Kind: 7, ToArea: 3959},
				{Position: quake.Vec3{-752, -241, 152}, Kind: 7, ToArea: 3959},
			}}}
	if !p.planBunk1SouthShelfJump(s) || p.jump == nil || p.jump.drop ||
		p.jump.landing[2] != 152.125 || p.jump.expectedDamage != 0 {
		t.Fatalf("want a checked jump to the intermediate shelf at low HP, got %+v", p.jump)
	}
}

func TestBunk1LowerDetourDoesNotReturnToGalleryLift(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP/AAS")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(root + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{Campaign: true, campaignDestination: "ware1", Nav: nav,
		World: World{Geometry: &g, Goal: "reach_level_exit"}}
	s := quake.Snapshot{Map: "bunk1", Health: 19, Gravity: 800, OnGround: true,
		Movers: []quake.Mover{{Model: 99, Origin: quake.Vec3{0, -250, 0}}, {Model: 103}, {Model: 136}}}
	for _, start := range []quake.Vec3{{-739.5, -303.875, 152.125}, {-812.75, -74.375, 24.125}} {
		s.Self = start
		route, ok := p.campaignOpenedRoute(s, quake.Vec3{-3128, 1464, 152.125})
		if !ok || len(route) == 0 {
			t.Fatalf("no detour from %v", start)
		}
		for _, step := range route {
			if step.Model == 100 {
				t.Fatalf("detour from %v loops back through lift 100", start)
			}
		}
	}
}

func TestBunk1PoolJumpWalksToTakeoffOnSupportedStrip(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP/AAS")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{Campaign: true, campaignDestination: "ware1",
		World: World{Geometry: &g, Goal: "reach_level_exit", Route: []quake.Waypoint{
			{Kind: 5, Jump: true, ToArea: 3908, Position: quake.Vec3{-599, 200, 32}},
			{Kind: 5, Jump: true, ToArea: 3908, Position: quake.Vec3{-737, 200, 24}},
		}}}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-592, 50, 32.125}, OnGround: true, Health: 18}
	move, ok := p.bunk1BypassJumpCommand(s, quake.UserCmd{Msec: 100})
	if !ok || move.Forward <= 0 || move.Up != 0 || p.World.Command.LimitReason != "bunk1_pool_takeoff_approach" {
		t.Fatalf("expected a verified walk to the jump takeoff, got %+v and %+v", move, p.World.Command)
	}
	s.Movers = []quake.Mover{{Model: 99, Origin: quake.Vec3{0, -250, 0}}}
	if move, ok := p.bunk1BypassJumpCommand(s, quake.UserCmd{Msec: 100}); !ok || move.Up != 0 ||
		p.World.Command.LimitReason != "bunk1_pool_deck_approach" {
		t.Fatalf("expected to rejoin the open bridge on foot, got %+v and %+v", move, p.World.Command)
	}
	p.World.Route = p.World.Route[1:]
	if _, ok := p.bunk1WalkToPoolTakeoff(s, quake.UserCmd{Msec: 100}, p.World.Route); ok {
		t.Fatal("the walk applies to the approach, before the jump landing waypoint")
	}
}

func TestBunk1UpperKitReturnAvoidsLongDropAtLowHealth(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP/AAS")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(root + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-654.875, -244.875, 216.125},
		Health: 15, Gravity: 800, OnGround: true}
	p := Planner{Campaign: true, campaignDestination: "ware1", Nav: nav,
		goalPoint: quake.Vec3{-3128, 1464, 152.125},
		World: World{Geometry: &g, Goal: "reach_level_exit", Snapshot: s,
			Route: []quake.Waypoint{
				{Position: quake.Vec3{-655, -241, 216}, Kind: 7, ToArea: 3946},
				{Position: quake.Vec3{-655, -239, 24}, Kind: 7, ToArea: 3946},
			}}}
	if !p.planBunk1UpperKitReturn(s) || p.jump == nil || p.jump.drop ||
		p.jump.landing[2] <= s.Self[2] || p.jump.expectedDamage != 0 {
		t.Fatalf("want a checked jump back to the upper gallery, got %+v", p.jump)
	}
}

func TestBunk1BridgeFarEdgeRejoinsDoorway(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("requires bunk1 BSP/AAS")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(root + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Health: 37, OnGround: true,
		Self: quake.Vec3{-582.5, 431.625, 16.125}, Movers: []quake.Mover{{Model: 99, SolidKnown: true, Solid: 31, Origin: quake.Vec3{0, -250, 0}}}}
	p := &Planner{Nav: n, campaignDestination: "ware1", goalPoint: quake.Vec3{-1280, 906, 24.125},
		World: World{Geometry: &g, Goal: "reach_level_exit", Navigation: "unreachable"}}
	for _, x := range []float64{-582.5, -540} {
		s.Self[0] = x
		move, ok := p.bunk1BridgeEdgeRejoin(s, quake.UserCmd{Msec: 100}, false)
		if !ok || move.Forward == 0 || p.World.Command.LimitReason != "bunk1_bridge_far_edge_rejoin" {
			t.Fatalf("no supported doorway rejoin at x=%v: %+v %v", x, move, ok)
		}
	}
	s.Self = quake.Vec3{-562.375, 364.875, 16.125}
	p.goalPoint = quake.Vec3{-3128, 1464, 152.125}
	move, ok := p.bunk1BridgeEdgeRejoin(s, quake.UserCmd{Msec: 100}, false)
	if !ok || move.Forward == 0 || p.World.Command.LimitReason != "bunk1_bridge_deck_rejoin" {
		t.Fatalf("want a supported step toward the open deck: %+v %v", move, ok)
	}
	cmd := quake.UserCmd{Msec: 100, Buttons: 1, Yaw: 16384}
	move, ok = p.bunk1BridgeCombatMove(s, cmd)
	if !ok || move.Side == 0 || move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw ||
		p.World.Command.MoveSource != "bunk1_bridge_deck_rejoin" {
		t.Fatalf("want lateral movement without changing aim or fire: %+v %v", move, ok)
	}
}

func TestBunk1PoolUpperShelfRejoinsStairs(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("requires bunk1 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(root + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Frame: 1900, Health: 60, OnGround: true,
		Self: quake.Vec3{-543.75, 1245, 24.125}}
	p := &Planner{Nav: n, bunk1LavaBridgeCrossed: true, bunk1PoolButtonPressed: true, goalPoint: bunk1PoolLiftStand,
		World: World{Geometry: &g, Goal: "reach_level_exit", Navigation: "unreachable"}}
	move, ok := p.bunk1PoolUpperShelfRejoin(s, quake.UserCmd{Msec: 100})
	if !ok || move.Forward == 0 || p.World.Command.LimitReason != "bunk1_pool_upper_shelf_rejoin" {
		t.Fatalf("no supported move from the upper shelf: %+v %v", move, ok)
	}
}

func TestBunk1PoolNorthShelfJumpsToTheStairs(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Skipf("requires bunk1 BSP: %v", err)
	}
	nav, err := quake.LoadAAS(root + "/maps/bunk1.aas")
	if err != nil {
		t.Skipf("requires bunk1 AAS: %v", err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-557.875, 1368.375, -39.875}, OnGround: true, Health: 90, Gravity: 800}
	p := Planner{Nav: nav, goalPoint: bunk1PoolLiftStand, bunk1LavaBridgeCrossed: true, bunk1PoolButtonPressed: true,
		World: World{Geometry: &g, Goal: "reach_level_exit", Snapshot: s, Route: []quake.Waypoint{{Kind: 8, ToArea: 661}}}}
	cmd := quake.UserCmd{Msec: 100, Yaw: 500, Pitch: 100, Buttons: 1}
	move, ok := p.bunk1PoolNorthShelfJump(s, cmd)
	if !ok || p.jump == nil || p.jump.landing != (quake.Vec3{-432, 1336, -7.875}) ||
		move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch || move.Buttons != cmd.Buttons {
		t.Fatalf("want a checked jump to the east shelf while retaining the shot, got %+v and %+v", move, p.jump)
	}
}

func TestBunk1PoolStairsPreserveCombatAim(t *testing.T) {
	g, err := quake.LoadMap("../../workspace/runtime/q2go/baseq2", "bunk1")
	if err != nil {
		t.Skipf("requires bunk1 BSP: %v", err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-500, 1307, -7.875}, OnGround: true, Health: 100}
	p := Planner{bunk1LavaBridgeCrossed: true, bunk1PoolButtonPressed: true,
		World: World{Geometry: &g, Goal: "reach_level_exit", Snapshot: s}}
	cmd := quake.UserCmd{Msec: 100, Yaw: 500, Pitch: 100, Buttons: 1}
	if move, ok := p.bunk1PoolStepCommand(s, cmd, true); !ok || p.jump == nil ||
		move.Pitch != cmd.Pitch || move.Yaw != cmd.Yaw || move.Buttons != cmd.Buttons {
		t.Fatalf("want a supported lower stair run-up while firing, got %+v and %+v", move, p.jump)
	}
	p.jump = nil
	s.Self = quake.Vec3{-406.875, 1279, 88.125}
	move, ok := p.bunk1PoolStepCommand(s, cmd, true)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] <= 0 || p.World.Command.MoveSource != "bunk1_pool_stair_landing" ||
		move.Pitch != cmd.Pitch || move.Yaw != cmd.Yaw || move.Buttons != cmd.Buttons {
		t.Fatalf("want an eastward step away from the pool while firing, got %+v (%t)", move, ok)
	}
}

func TestBunk1PoolRejoinsLowerCorridorFromOpenGate(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Skipf("requires bunk1 BSP: %v", err)
	}
	nav, err := quake.LoadAAS(root + "/maps/bunk1.aas")
	if err != nil {
		t.Skipf("requires bunk1 AAS: %v", err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-347, 1451.25, -7.875}, OnGround: true, Health: 95,
		Movers: []quake.Mover{{ID: 435, Model: 107, Solid: 31, SolidKnown: true, Origin: quake.Vec3{0, -58, 0}}}}
	p := Planner{Nav: nav, campaignDestination: "ware1", goalPoint: bunk1PoolLiftStand,
		World: World{Geometry: &g, Goal: "reach_level_exit", Snapshot: s, Route: []quake.Waypoint{
			{Kind: 2, Position: quake.Vec3{-347, 1435.25, -7.875}},
		}}}
	if goal, ok := p.bunk1CrateRoomGoal(s); !ok || goal != bunk1PoolLiftStand || !p.bunk1PoolGateReady() {
		t.Fatalf("want the live open gate to restore the route to the pool lift, got %v (%t)", goal, ok)
	}
	cmd := quake.UserCmd{Msec: 100, Yaw: 500, Pitch: 100, Buttons: 1}
	move, ok := p.bunk1PoolShelfRejoin(s, cmd, true)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] >= 0 || move.Up >= 0 ||
		move.Pitch != cmd.Pitch || move.Yaw != cmd.Yaw || move.Buttons != cmd.Buttons {
		t.Fatalf("want a supported crouched step west under the ceiling, got %+v (%t)", move, ok)
	}
}

func TestBunk1PoolLowerShelfClearsCorner(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	g, err := quake.LoadMap(assets, "bunk1")
	if os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP")
	}
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-435.125, 1319, -7.75},
		Health: 112, OnGround: true, DeltaAngles: [3]int16{0, -32768, 0}}
	p := &Planner{bunk1LavaBridgeCrossed: true, bunk1PoolButtonPressed: true,
		World: World{Geometry: &g, Goal: "reach_level_exit"}}
	move, ok := p.bunk1PoolStepCommand(s, quake.UserCmd{Msec: 100}, false)
	if !ok || move.Forward <= 0 || move.Yaw != 0 || p.World.Command.LimitReason != "bunk1_pool_step_corner" {
		t.Fatalf("want a supported westward step past the corner: %+v %v", move, ok)
	}
}

func TestBunk1PoolRimEntryClearsLipWithCombatAim(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP/AAS")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(root + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-1041, 1523.5, -7.875}, Health: 76, OnGround: true}
	p := Planner{Nav: nav, campaignDestination: "ware1", World: World{Geometry: &g, Goal: "reach_level_exit",
		Route: []quake.Waypoint{{Kind: 7, ToArea: 712}, {Kind: 7, ToArea: 712}, {Kind: 8}}}}
	cmd := quake.UserCmd{Pitch: 8475, Yaw: 27543, Buttons: 1, Msec: 100}
	move, ok := p.bunk1PoolRimEntry(s, cmd, true)
	if !ok || move != worldMove(cmd, s, 0, -1, 200, true) || p.World.Command.MoveSource != "bunk1_pool_rim_entry" {
		t.Fatalf("expected the southward water entry preserving aim and attack, got %+v", move)
	}
	p.World.Route[2].Kind = 2
	if _, ok := p.bunk1PoolRimEntry(s, cmd, true); ok {
		t.Fatal("enter the pool only if the drop leads into the planned swim reach")
	}
}

func TestBunk1PoolBreathePreservesCombatAimAndFire(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("requires bunk1 BSP")
	}
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	p := &Planner{bunk1LavaBridgeCrossed: true, World: World{Geometry: &g}}
	s := quake.Snapshot{Map: "bunk1", Frame: 80, Health: 80, Self: quake.Vec3{-578.25, 1344, -89}}
	cmd := quake.UserCmd{Forward: 190, Side: 150, Up: -300, Pitch: 3000, Yaw: -2000, Buttons: 1}
	if _, ok := p.bunk1PoolBreathe(s, cmd); ok {
		t.Fatal("first submerged frame interrupted the route")
	}
	s.Frame += 60
	move, ok := p.bunk1PoolBreathe(s, cmd)
	if !ok || move.Up <= 0 || move.Forward != 0 || move.Side != 0 ||
		move.Pitch != cmd.Pitch || move.Yaw != cmd.Yaw || move.Buttons != cmd.Buttons {
		t.Fatalf("no checked surface movement with aim preserved: %+v %v", move, ok)
	}
	s.Self[2] = -52
	s.Frame++
	if _, ok := p.bunk1PoolBreathe(s, cmd); ok || p.bunk1PoolSubmergedAt != 0 {
		t.Fatal("breathing did not reset the underwater duration")
	}
}

func TestBunk1PoolSouthCornerSwimsAroundUnderwaterWall(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-928.125, 1152.125, -48.25}, Health: 92}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit", Route: []quake.Waypoint{
		{Kind: 8, Position: quake.Vec3{-742.6, 1153, -62.4}, ToArea: 727},
	}}}
	cmd := quake.UserCmd{Msec: 100, Buttons: 1}
	move, ok := p.bunk1PoolSwimCommand(s, cmd, true)
	if !ok || move.Side <= 0 || move.Buttons != 1 || p.World.Command.MoveSource != "bunk1_pool_south_detour" {
		t.Fatalf("expected the southern detour with aim preserved, got %+v (%t)", move, ok)
	}
	s.Self[1] = 1136.125
	move, ok = p.bunk1PoolSwimCommand(s, cmd, true)
	if !ok || move.Forward <= 0 || move.Buttons != 1 {
		t.Fatalf("expected to swim east once south of the wall, got %+v (%t)", move, ok)
	}
}

func TestBunk1PoolSwimsAroundFloatingCrate(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("requires bunk1 BSP")
	}
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	goal := quake.Vec3{-607, 1321.666748046875, -54.66666793823242}
	crate := quake.Mover{Model: 105, SolidKnown: true, Solid: 31, Origin: quake.Vec3{-4.75, -18.875, -94.875}}
	s := quake.Snapshot{Map: "bunk1", Health: 5, Self: quake.Vec3{-725.375, 1320.125, -64.125}, Movers: []quake.Mover{crate}}
	p := &Planner{bunk1LavaBridgeCrossed: true, bunk1PoolButtonPressed: true,
		World: World{Geometry: &g, Goal: "reach_level_exit", Route: []quake.Waypoint{{Position: goal, Kind: 8}}}}
	west, ok := p.bunk1PoolCrateDetour(s, goal)
	if !ok || west[1] < 1420 || west[0] > s.Self[0]+1 {
		t.Fatalf("no detour around the north end: %v %v", west, ok)
	}
	move, ok := p.bunk1PoolSwimCommand(s, quake.UserCmd{}, false)
	if !ok || move.Forward == 0 || p.World.Command.MoveSource != "bunk1_pool_crate_detour" {
		t.Fatalf("no swim command toward the detour: %+v %v", move, ok)
	}
	s.Self = west
	east, ok := p.bunk1PoolCrateDetour(s, goal)
	if !ok || east[0] != goal[0] || east[1] != west[1] {
		t.Fatalf("no eastward crossing: %v %v", east, ok)
	}
	s.Self = east
	if _, ok := p.bunk1PoolCrateDetour(s, goal); ok {
		t.Fatal("crate detour persisted past the obstacle")
	}
}

func TestBunk1EastHealthShelfWalkOffFindsReturnLift(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("requires bunk1 BSP/AAS")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	t.Setenv("Q2_BUNK1_WARE1_BUTTON", "1")
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(root + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Frame: 3500, Health: 47, Gravity: 800, OnGround: true,
		Self: quake.Vec3{-242.125, 258.25, -103.875}, Movers: []quake.Mover{{Model: 112}}}
	for _, from := range []quake.Vec3{s.Self, {-299, 136.625, -103.875}} {
		s.Self = from
		p := &Planner{Campaign: true, campaignDestination: "ware1", Nav: n,
			World: World{Geometry: &g, Snapshot: s, Goal: "reach_level_exit", Navigation: "unreachable"}}
		p.planBunk1EastShelfWalkOff(s)
		if p.jump == nil || !p.jump.drop || p.jump.expectedDamage != 0 {
			t.Fatalf("no safe walk-off from %v: %+v", from, p.jump)
		}
		s.Self = p.jump.landing
		if d := p.bunk1ReturnDependency(s); d == nil || d.DoorModel != 112 {
			t.Fatalf("landing from %v has no route to the return lift: %+v", from, d)
		}
	}
}

func TestBunk1UpperEastShelfWalkOffRejoinsLowerShelf(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP/AAS")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	t.Setenv("Q2_BUNK1_WARE1_BUTTON", "1")
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(root + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-208.125, 88.5, -39.875},
		Health: 49, Gravity: 800, OnGround: true, Movers: []quake.Mover{{Model: 112}}}
	p := Planner{Campaign: true, campaignDestination: "ware1", Nav: n,
		World: World{Geometry: &g, Snapshot: s, Goal: "reach_level_exit", Navigation: "unreachable"}}
	move, ok := p.bunk1EastShelfApproach(s, quake.UserCmd{})
	if !ok || move.Forward <= 0 {
		t.Fatalf("want a supported westward approach, got %+v (%t)", move, ok)
	}
	s.Self[0] = -255
	p.World.Snapshot = s
	p.planBunk1EastShelfWalkOff(s)
	if p.jump == nil || n.ExactAreaFor(p.jump.landing) != 3997 || p.jump.expectedDamage != 0 {
		t.Fatalf("want a safe first drop onto the middle shelf, got %+v", p.jump)
	}
	s.Self, p.jump = p.jump.landing, nil
	p.World.Snapshot = s
	p.planBunk1EastShelfWalkOff(s)
	if p.jump == nil || n.ExactAreaFor(p.jump.landing) != 4006 || p.jump.expectedDamage != 0 {
		t.Fatalf("want a safe second drop onto the return-lift floor, got %+v", p.jump)
	}
	s.Self, p.jump = quake.Vec3{-242.875, 159.375, -103.875}, nil
	p.World.Snapshot = s
	move, ok = p.bunk1EastShelfApproach(s, quake.UserCmd{Msec: 100})
	if !ok || move.Forward <= 0 || p.World.Command.LimitReason != "bunk1_east_shelf_passage" {
		t.Fatalf("want to leave the disconnected shelf through its north passage, got %+v (%t)", move, ok)
	}
	s.Self[1] = 198
	p.World.Snapshot = s
	p.planBunk1EastShelfWalkOff(s)
	if p.jump == nil || p.jump.expectedDamage != 0 {
		t.Fatalf("want the north passage to lead to the verified westward descent, got %+v", p.jump)
	}
}

func TestBunk1OpenBridgeSupersedesUnreachablePitLift(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-511.5, 217.375, 16.125}, Health: 90, OnGround: true,
		Movers: []quake.Mover{{ID: 410, Model: 99, Origin: quake.Vec3{0, -250, 0}, Solid: 31, SolidKnown: true}}}
	d := &CampaignDependency{DoorModel: 100, Goal: quake.Vec3{-512, 414, -167.875},
		State: "activation_route_unavailable"}
	p := Planner{campaignDestination: "ware1", routeKnown: true, campaignDependency: d,
		World: World{Geometry: &g, Goal: "reach_level_exit"}}
	below := s
	below.Self[2] = -167.875
	if p.bunk1PitLiftSuperseded(below, d) {
		t.Fatal("the pit exit is still necessary when the player is on the lower floor")
	}
	if _, goal, active := p.campaignDependencyGoal(s); goal || active || p.campaignDependency != nil || p.routeKnown {
		t.Fatal("expected to drop the pit goal and recompute the route from the bridge")
	}
	if move, ok := p.bunk1BridgeTraverse(s, quake.UserCmd{Msec: 100}); !ok || move.Forward <= 0 {
		t.Fatalf("want to resume the bridge crossing, got %+v and %t", move, ok)
	}
	nav, err := quake.LoadAAS(assets + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s.Self = quake.Vec3{-525.625, 321.75, 16.125}
	p.Nav, p.World.Navigation = nav, "unreachable"
	p.campaignDependency = &CampaignDependency{
		DoorModel: 93, Goal: quake.Vec3{-1280, 906, 24.125}, State: "activation_route_unavailable",
	}
	if move, ok := p.bunk1BridgeTraverse(s, quake.UserCmd{Msec: 100}); !ok || move.Forward <= 0 ||
		p.World.Command.LimitReason != "bunk1_bridge_cross" {
		t.Fatalf("want a supported crossing while the panel remains the goal, got %+v and %t", move, ok)
	}
	if p.campaignDependency == nil {
		t.Fatal("crossing the bridge must leave the panel dependency active")
	}
}

func TestBunk1UnreachableHealthPreservesReturnLiftStage(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 AAS")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	t.Setenv("Q2_BUNK1_PIT_RECOVERY", "1")
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(assets + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-595.375, -127.5, -167.875}, Health: 21, OnGround: true,
		Movers: []quake.Mover{{ID: 435, Model: 112, Origin: quake.Vec3{0, 0, -192}, Solid: 31, SolidKnown: true}}}
	d := &CampaignDependency{DoorModel: 112, Goal: quake.Vec3{-600, -134, -167.875}, ButtonMoved: true}
	p := Planner{Nav: n, Campaign: true, campaignDestination: "ware1", campaignDependency: d,
		World: World{Map: "bunk1", Geometry: &g, Goal: "recover_health", Campaign: &CampaignDecision{}}}
	health := quake.Vec3{-240, 104, -39.75}
	at, ok := p.bunk1PitExitGoal(s, health, bunk1ReturnDock)
	if !ok || at != bunk1ReturnDock || p.World.Goal != "reach_level_exit" {
		t.Fatalf("want to board the called lift, got %v and %t", at, ok)
	}
}

func TestBunk1ApproachesMainLiftAroundRaisedPlatform(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/bunk1.aas"); err != nil {
		t.Skip("requires bunk1 BSP/AAS")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	board := quake.Waypoint{Position: quake.Vec3{-878.864, -64, 25}, Model: 100, Rise: 202, ToArea: 3931, ElevatorPhase: "board"}
	p := &Planner{campaignDestination: "ware1", route: []quake.Waypoint{board, {ElevatorPhase: "exit", Model: 100}},
		World: World{Geometry: &g, Goal: "reach_level_exit"}}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-992.125, -64, 24.125}, Health: 60, OnGround: true,
		Movers: []quake.Mover{{Model: 100, Solid: 31, SolidKnown: true}}}
	for _, tc := range []struct {
		from quake.Vec3
		axis int
	}{
		{from: s.Self, axis: 1},
		{from: quake.Vec3{-992.125, -24, 24.125}, axis: 0},
		{from: quake.Vec3{-942, -24, 24.125}, axis: 0},
	} {
		s.Self = tc.from
		p.World.Snapshot = s
		move := p.elevatorCommand(quake.UserCmd{Msec: 100}, board)
		step := predictCombatGroundStep(s, move)
		if p.World.Elevator != "approach_around_raised_lift" || step == nil || step.Displacement[tc.axis] <= 0 {
			t.Fatalf("no supported movement from %v around the platform: command %+v, step %+v", tc.from, move, step)
		}
	}
}

func TestBunk1MainLiftReplansAfterDisplacedLanding(t *testing.T) {
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	board := quake.Waypoint{Position: quake.Vec3{-878.864, -64, 25}, Model: 100, Rise: 202, ToArea: 3931}
	ride := &elevatorRide{model: 100, toArea: 3931, gate: board.Position, exit: quake.Vec3{-898, -64, 235}, stage: "landing_probe"}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{3.875, -47.875, 24.125}, Health: 76, OnGround: true}
	p := Planner{campaignDestination: "ware1", elevator: ride, routeKnown: true, World: World{Snapshot: s}}
	cmd := quake.UserCmd{Msec: 100}
	if move := p.elevatorCommand(cmd, board); move != cmd || p.elevator != nil || p.routeKnown || p.World.Elevator != "replan_from_lower_floor" {
		t.Fatalf("expected to release the stale elevator route, got %+v and stage %s", move, p.World.Elevator)
	}
}

func TestBunk1SpawnLiftWaitClearsRaisedPlatform(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, err := quake.LoadMap(assets, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	model, ok := g.Model(143)
	if !ok {
		t.Fatal("spawn lift model missing")
	}
	lift := quake.Mover{Model: 143, Solid: 31, SolidKnown: true}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{94, -862.875, -111.875}, Health: 23, OnGround: true,
		Movers: []quake.Mover{lift, {Model: 123, Origin: quake.Vec3{0, 10, 0}}}}
	p := Planner{campaignDestination: "ware1", World: World{Geometry: &g, Goal: "reach_level_exit"}}
	cmd := quake.UserCmd{Msec: 100}
	move, ok := p.bunk1SpawnLiftWait(s, cmd, model, lift)
	if !ok || move.Forward <= 0 || p.World.Command.LimitReason != "bunk1_spawn_lift_clear_trigger" {
		t.Fatalf("want a supported step out from under the raised lift, got %+v and %t", move, ok)
	}
	s.Self[1] = -913
	move, ok = p.bunk1SpawnLiftWait(s, cmd, model, lift)
	if !ok || move != cmd || p.World.Command.LimitReason != "bunk1_spawn_lift_clear_wait" {
		t.Fatalf("want to wait outside the descending platform, got %+v and %t", move, ok)
	}
	s.Self = quake.Vec3{121.125, -848.125, -111.875}
	s.Ducked = true
	p.World.Snapshot = s
	board := quake.Waypoint{Model: 143, Rise: 120, ToArea: 3661}
	p.elevator = &elevatorRide{model: 143, toArea: 3661, stage: "exit"}
	move = p.elevatorCommand(cmd, board)
	if p.elevator.stage != "wait_bottom" || move.Forward <= 0 ||
		p.World.Command.LimitReason != "bunk1_spawn_lift_clear_trigger" {
		t.Fatalf("want to clear the trigger after falling below the lift, got %+v and %+v", move, p.elevator)
	}
	s.Movers[1].Origin[1] = 0
	if _, ok := p.bunk1SpawnLiftWait(s, cmd, model, lift); ok {
		t.Fatal("the bot still needs to call the unactivated lift")
	}
	s.Self = quake.Vec3{179.5, -909.625, -103.875}
	s.Ducked = false
	s.SelfVelocity = quake.Vec3{-51.75, 85.5, 0}
	s.Movers[0].Origin[2] = -119.875
	p.World.Snapshot = s
	p.elevator.stage = "exit"
	move = p.elevatorCommand(cmd, board)
	step := predictCombatGroundStep(s, move)
	if p.elevator.stage != "board" || step == nil || step.Displacement[0] >= 0 || step.Displacement[1] <= 0 {
		t.Fatalf("want to reboard the lowered lift, got %+v and %+v", move, p.elevator)
	}
}

func TestBunk1WarehouseReturnGuardKeepsShot(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("requires local bunk1 BSP")
	}
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-3055.125, 1471, 152.125}, OnGround: true, Health: 100}
	p := Planner{Campaign: true, CampaignRoute: []string{"ware1", "bunk1", "ware2"},
		campaignRouteIndex: 1, World: World{Geometry: &g}}
	retreat := quake.UserCmd{Msec: 100, Forward: -250, Buttons: 1}
	move := p.guardBunk1WarehouseReturn(s, retreat)
	if move.Forward <= 0 || move.Buttons != retreat.Buttons || move.Yaw != retreat.Yaw {
		t.Fatalf("expected an inward step with the original shot: %+v", move)
	}
	p.CampaignRoute = []string{"base2", "bunk1", "ware1"}
	if move := p.guardBunk1WarehouseReturn(s, retreat); move != retreat {
		t.Fatalf("the intentional warehouse exit was blocked: %+v", move)
	}
}

func TestBunk1WarehouseCubeReachesTriggerBeyondWaypoint(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP")
	}
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Health: 89, Gravity: 800, OnGround: true,
		Self: quake.Vec3{-1248.25, 1839.875, 296.125}, InventoryKnown: true,
		Inventory: []quake.InventoryItem{{Name: "Power Cube", Count: 2}},
		Movers:    []quake.Mover{{Model: 25, Origin: quake.Vec3{0, 0, 122}}}}
	p := Planner{World: World{Geometry: &g, Goal: "reach_level_exit",
		Campaign: &CampaignDecision{State: "insert_warehouse_power_cube"}}}
	move, ok := p.bunk1WarehouseLiftMove(s, quake.UserCmd{Msec: 100}, false)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[1] >= 0 ||
		p.World.Command.LimitReason != "bunk1_warehouse_cube_contact" {
		t.Fatalf("want a supported step toward the trigger center, got %+v (%t)", move, ok)
	}
}

func TestBunk1WarehouseRecognizesInstalledFuse(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP/AAS")
	}
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(root + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Health: 26, Self: quake.Vec3{-1247.75, 1827.5, 296.125},
		InventoryKnown: true, Inventory: []quake.InventoryItem{{Name: "Power Cube", Count: 1}},
		CollisionBodies: []quake.Object{{ModelPath: "models/items/keys/power/tris.md2",
			Origin: quake.Vec3{-1248, 1872, 343}}}}
	p := Planner{Nav: n, CampaignRoute: []string{"ware1", "bunk1", "ware2"}, campaignRouteIndex: 1,
		World: World{Geometry: &g, Campaign: &CampaignDecision{}}}
	if goal, ok := p.bunk1WarehouseGoal(s); !ok || goal != bunk1WarehouseLiftSwitch ||
		p.World.Campaign.State != "call_warehouse_lift" {
		t.Fatalf("want to call the lift from the powered socket, got %v (%t)", goal, ok)
	}
	p.bunk1Warehouse.liftExited, p.bunk1Warehouse.liftRunning = true, true
	s.Self = quake.Vec3{-912.75, 1748.25, 296.125}
	s.OnGround = true
	if goal, ok := p.bunk1WarehouseGoal(s); !ok || goal != bunk1WarehouseLiftDock || p.bunk1Warehouse.liftExited {
		t.Fatalf("want to board the lift again after falling, got %v (%t)", goal, ok)
	}
}

func TestBunk1WarehouseLandingMovesAwayFromShaftEdge(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP")
	}
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Health: 100, Gravity: 800, OnGround: true,
		Self: quake.Vec3{-970.375, 1649.375, 920.125}, SelfVelocity: quake.Vec3{303.75, -34.75, 0},
		DeltaAngles: [3]int16{0, -32768, 0}}
	p := Planner{World: World{Geometry: &g}, bunk1Warehouse: bunk1WarehouseProgress{liftExited: true}}
	fire := quake.UserCmd{Pitch: 3187, Yaw: -8534, Buttons: 1, Msec: 100}
	move := p.bunk1WarehouseLandingBrake(s, fire)
	step := predictCombatGroundStep(s, move)
	if step == nil || step.Displacement[0] >= 0 || step.Displacement[1] <= 0 ||
		move.Yaw != fire.Yaw || move.Pitch != fire.Pitch || move.Buttons != fire.Buttons {
		t.Fatalf("want to counter momentum toward the shaft while firing, got %+v", move)
	}
	s.Self = quake.Vec3{-1083.25, 1666.375, 920.125}
	s.SelfVelocity = quake.Vec3{}
	fire.Yaw = -11176
	fire.Forward, fire.Side = -250, 140
	move = p.bunk1WarehouseLandingBrake(s, fire)
	step = predictCombatGroundStep(s, move)
	if step == nil || step.Displacement[1] <= 0 ||
		move.Yaw != fire.Yaw || move.Pitch != fire.Pitch || move.Buttons != fire.Buttons {
		t.Fatalf("want a supported recovery from the west rim while firing, got %+v", move)
	}
	s.Self = quake.Vec3{-829.375, 1775.875, 920.125}
	s.DeltaAngles = [3]int16{}
	s.Movers = []quake.Mover{{Model: 37, Solid: 31, SolidKnown: true, Origin: quake.Vec3{1, 1, 367}}}
	fire.Pitch, fire.Yaw, fire.Forward, fire.Side = 1754, -28832, 0, 0
	move = p.bunk1WarehouseLandingBrake(s, fire)
	step = predictCombatGroundStep(s, move)
	if step == nil || step.Displacement[0] >= 0 || p.World.Command.MoveSource != "bunk1_warehouse_landing_rejoin" ||
		move.Yaw != fire.Yaw || move.Pitch != fire.Pitch || move.Buttons != fire.Buttons {
		t.Fatalf("want a supported westward step away from the east rim while firing, got %+v", move)
	}
}

func TestBunk1WarehouseLiftRoofDropsToGallery(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(root + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Health: 32, Gravity: 800, OnGround: true,
		Self:   quake.Vec3{-781.375, 1697.25, 977.125},
		Movers: []quake.Mover{{Model: 37, Origin: quake.Vec3{1, 1, 617}}}}
	p := Planner{Nav: n, World: World{Geometry: &g, Snapshot: s},
		bunk1Warehouse: bunk1WarehouseProgress{powered: true, liftRunning: true}}
	if _, ok := p.bunk1WarehouseLiftMove(s, quake.UserCmd{Msec: 100}, false); !ok ||
		p.jump == nil || p.jump.expectedDamage != 0 || p.jump.landing[0] >= -847 ||
		math.Abs(p.jump.landing[2]-920.125) > 2 {
		t.Fatalf("want a safe drop from the hoist roof onto the west gallery, got %+v", p.jump)
	}
	s.Frame += 2
	p.World.Snapshot = s
	fire := quake.UserCmd{Msec: 100, Yaw: 1000, Pitch: 2000, Buttons: 1}
	move, ok := p.bunk1WarehouseLiftMove(s, fire, true)
	step := predictCombatGroundStep(s, move)
	if !ok || step == nil || step.Displacement[0] >= 0 ||
		move.Yaw != fire.Yaw || move.Pitch != fire.Pitch || move.Buttons != fire.Buttons {
		t.Fatalf("want to continue the walk-off while aiming and firing, got %+v (%t)", move, ok)
	}
	s.Self = quake.Vec3{-804, 1679.625, 977.125}
	p.World.Snapshot, p.jump = s, nil
	if _, ok := p.bunk1WarehouseLiftMove(s, quake.UserCmd{Msec: 100}, false); !ok ||
		p.jump == nil || p.jump.expectedDamage != 0 {
		t.Fatalf("want the platform's outer strip to allow the same verified drop, got %+v", p.jump)
	}
	s.Self = quake.Vec3{-2859.875, 1441.375, 153.625}
	p.World.Snapshot, p.jump = s, nil
	p.World.Goal = "reach_level_exit"
	p.World.Route = []quake.Waypoint{{Kind: 2, ToArea: 2044}}
	move, ok = p.bunk1WarehouseLiftMove(s, quake.UserCmd{Msec: 100}, false)
	if !ok || move.Forward <= 0 || p.World.Command.LimitReason != "bunk1_warehouse_return_ramp" {
		t.Fatalf("want to realign on the return ramp after respawning with power on, got %+v and %t", move, ok)
	}
}

func TestBunk1CrateDeckRejoinsGalleryWithLowHealth(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP/AAS")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(root + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Health: 9, Gravity: 800, OnGround: true,
		Self: quake.Vec3{-2063.875, 1757.875, 330.25}}
	p := Planner{Nav: n, campaignDestination: "ware1", goalPoint: bunk1DescentButtonStand,
		World: World{Geometry: &g, Goal: "reach_level_exit", Snapshot: s}}
	p.planBunk1CrateDeckRejoin(s)
	if p.jump == nil || p.jump.expectedDamage != 0 || p.jump.landing[1] <= s.Self[1] {
		t.Fatalf("want a safe northward drop to the gallery, got %+v", p.jump)
	}
	for _, at := range []quake.Vec3{{-1932.875, 1767.125, 321}, {-2011.125, 1753.625, 334.5}, {-2206.5, 1766, 322.125}} {
		s.Self = at
		p.World.Snapshot = s
		p.jump = nil
		p.planBunk1CrateDeckRejoin(s)
		if p.jump == nil || p.jump.expectedDamage != 0 || p.jump.landing[1] <= at[1] || math.Abs(p.jump.landing[2]-296.125) > 1 {
			t.Fatalf("no safe return to the button from %v: %+v", at, p.jump)
		}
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
	for _, from := range []quake.Vec3{{-1071.875, 801.875, -39.875}, {-1436.875, 1135.875, 24.125}} {
		s := quake.Snapshot{Map: "bunk1", Self: from, Frame: 5602, Health: 85, OnGround: true,
			Movers: []quake.Mover{{ID: 394, Model: 93, SolidKnown: true, Solid: 31}, {Model: 139, SolidKnown: true, Solid: 31}}}
		d := p.bunk1WallButtonOnRoute(s)
		if d == nil || d.DoorModel != 93 || d.Activation.Trigger.Model != 94 || d.ProbeFrom != s.Self {
			t.Fatalf("expected the authored explosive wall release from %v, got %+v", from, d)
		}
		p.campaignDependency = d
		if route, ok := p.campaignDependencyRoute(s, d.Goal); !ok || len(route) == 0 {
			t.Fatalf("wall release has no reachable approach from %v to %v", from, d.Goal)
		}
		p.campaignDependency = nil
		s.Movers[1].Solid = 0
		if d := p.bunk1WallButtonOnRoute(s); d != nil {
			t.Fatalf("an open field unexpectedly selected a wall detour, got %+v", d)
		}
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
func TestBunk1RejoinsFromEastBridgeLip(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/bunk1.aas"); os.IsNotExist(err) {
		t.Skip("requires bunk1 BSP/AAS")
	}
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, err := quake.LoadMap(root, "bunk1")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(root + "/maps/bunk1.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-450.25, 422.75, 16.125},
		Health: 68, OnGround: true,
		Movers: []quake.Mover{{Model: 99, Origin: quake.Vec3{0, -250, 0}, Solid: 31, SolidKnown: true}}}
	p := &Planner{Campaign: true, Nav: n, campaignDestination: "ware1", goalPoint: quake.Vec3{-3128, 1464, 152.125},
		World: World{Geometry: &g, Goal: "reach_level_exit", Navigation: "unreachable"}}
	cmd := quake.UserCmd{Msec: 100, Buttons: 1}
	move, ok := p.bunk1BridgeEdgeRejoin(s, cmd, true)
	if !ok || move.Forward >= 0 || move.Side != 0 || move.Buttons != cmd.Buttons {
		t.Fatalf("want a supported westward step from the lip, got %+v %t", move, ok)
	}
	s.Self = quake.Vec3{-480, 432, 16.125}
	move, ok = p.bunk1BridgeEdgeRejoin(s, cmd, true)
	if !ok || move.Side >= 0 {
		t.Fatalf("want a supported northward step onto the exit deck, got %+v %t", move, ok)
	}
}
