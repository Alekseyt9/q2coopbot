package bot

import (
	"q2coopbot/internal/quake"
	"testing"
)

func TestBunk1CrateLaneAfterPoolLiftFall(t *testing.T) {
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, n := loadMatrixLevel(t, "bunk1")
	p := Planner{Campaign: true, Nav: n, campaignDestination: "ware1", routeKnown: true,
		bunk1CrateRoomReached: true, bunk1CrateLiftOpened: true, bunk1DescentDoorOpened: true,
		bunk1DescentLanded: true, bunk1LavaBridgeCrossed: true, bunk1PoolButtonPressed: true, bunk1PoolLiftLanded: true,
		World: World{Geometry: g, Goal: "reach_level_exit"}}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-1917.625, 1177.25, 32.125}, Health: 57}
	if _, ok := p.bunk1CrateRoomGoal(s); ok || !p.bunk1PoolLiftLanded {
		t.Fatal("an airborne observation cannot confirm a return")
	}
	s.OnGround = true
	if goal, ok := p.bunk1CrateRoomGoal(s); !ok || goal != bunk1CrateLaneEnd || p.routeKnown ||
		p.bunk1CrateRoomReached || p.bunk1DescentLanded || p.bunk1LavaBridgeCrossed || p.bunk1PoolLiftLanded ||
		!p.bunk1PoolButtonPressed || !p.bunk1CrateLaneReached {
		t.Fatal("did not recover from the lower lane with the pool gate still open", goal)
	}
}

func TestBunk1CrateLaneSurvivesReplanWithoutAssumingForcefield(t *testing.T) {
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, n := loadMatrixLevel(t, "bunk1")
	p := Planner{Campaign: true, Nav: n, campaignDestination: "ware1", routeKnown: true, World: World{Geometry: g, Goal: "reach_level_exit"}}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-1917.125, 1207.375, 32.125}, Health: 100, OnGround: true}
	for _, bad := range []quake.Vec3{{-1876.375, 341, 24.125}, {-1917, 1207, -39.875}, {-1917, 1207, 37}} {
		other := s
		other.Self = bad
		if p.bunk1AtCrateLane(other) {
			t.Fatal("unconfirmed lane", bad)
		}
	}
	if goal, ok := p.bunk1CrateRoomGoal(s); !ok || goal != bunk1CrateLaneEnd || !p.bunk1CrateLaneReached || p.bunk1ForcefieldCrossed || p.routeKnown {
		t.Fatal("returned to south corridor", goal, p.bunk1CrateLaneReached)
	}
	s.Self = quake.Vec3{-1913.75, 1219.25, 32.125}
	if goal, ok := p.bunk1CrateRoomGoal(s); !ok || goal != bunk1CrateLaneEnd {
		t.Fatal("refresh lost lane", goal)
	}
	s.Self = quake.Vec3{-2184, 1536, 24.125}
	if goal, ok := p.bunk1CrateRoomGoal(s); !ok || goal != bunk1CrateLiftButtonStand || !p.bunk1CrateRoomReached {
		t.Fatal("lost access to lift", goal)
	}
	p.resetBunk1Ware1Traversal()
	if p.bunk1CrateLaneReached || p.bunk1CrateRoomReached {
		t.Fatal("respawn retained west lane")
	}
}

func TestDetachedHiddenLiftAfterCombatAtBunkerDoor(t *testing.T) {
	g, n := loadMatrixLevel(t, "bunk1")
	board := quake.Waypoint{Position: quake.Vec3{124, -909.607, -101}, Model: 143, ToArea: 3661, Rise: 120, Kind: 11, ElevatorPhase: "board"}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{48.5, -559.75, 30.125}, Health: 49, OnGround: true, Movers: []quake.Mover{{ID: 8, Model: 118, Origin: quake.Vec3{0, 0, -122}, Solid: 31, SolidKnown: true}}}
	for _, stage := range []string{"exit", "ride", "landing_probe", "missing_door", "near", "air"} {
		r := &elevatorRide{model: 143, gate: board.Position, exit: quake.Vec3{124, -814, 27}, stage: "exit", toArea: 3661}
		snap := s
		switch stage {
		case "ride", "landing_probe":
			r.stage = stage
		case "missing_door":
			snap.Movers = nil
		case "near":
			r.exit = s.Self
		case "air":
			snap.OnGround = false
		}
		p := Planner{Campaign: true, Nav: n, elevator: r, goalPoint: quake.Vec3{-3128, 1464, 152.125}, routeKnown: true, World: World{Geometry: g, Snapshot: snap, Goal: "reach_level_exit"}}
		p.elevatorCommand(quake.UserCmd{Msec: 100}, board)
		want := stage == "exit" || stage == "landing_probe"
		if (p.elevator == nil) != want || p.routeKnown == want {
			t.Fatal(stage, p.World.Elevator, p.routeKnown)
		}
	}
}

func TestBlockedLiftWalkRequiresStationaryIntentAndWalkOut(t *testing.T) {
	for _, tc := range []struct {
		level, stage             string
		id                       int
		self, gate, goal, origin quake.Vec3
	}{
		{"command", "approach", 11, quake.Vec3{-879.875, 0, 24.125}, quake.Vec3{-1575.445, 0, 25}, quake.Vec3{0, 1632, 280.125}, quake.Vec3{}},
		{"jail1", "approach", 64, quake.Vec3{-2896.125, -684.875, 48.125}, quake.Vec3{-2850.594, -685.406, 49}, quake.Vec3{-2680, -704, 432.125}, quake.Vec3{0, 0, -386}},
		{"bunk1", "exit", 143, quake.Vec3{216.125, -842.125, -87.875}, quake.Vec3{124, -909.607, -101}, quake.Vec3{-3128, 1464, 152.125}, quake.Vec3{0, 0, -119.875}},
	} {
		t.Run(tc.level, func(t *testing.T) {
			g, n := loadMatrixLevel(t, tc.level)
			s := quake.Snapshot{Map: tc.level, Self: tc.self, Health: 44, OnGround: true, Ducked: tc.id == 143}
			if tc.id != 11 {
				s.Movers = []quake.Mover{{Model: tc.id, SolidKnown: true, Solid: 31, Origin: tc.origin}}
			}
			r := &elevatorRide{model: tc.id, stage: tc.stage, gate: tc.gate}
			p := Planner{Campaign: true, Nav: n, elevator: r, routeKnown: true, goalPoint: tc.goal, World: World{
				Geometry: g, Snapshot: s, Goal: "reach_level_exit", Elevator: tc.stage, Campaign: &CampaignDecision{State: "approach_exit"},
				Route: []quake.Waypoint{{Kind: 11, Model: tc.id, Position: tc.gate, ElevatorPhase: "board"}}, Command: CommandDecision{MoveSource: "elevator"}}}
			c := Client{planner: &p, travelRecovery: true}
			cmd := quake.UserCmd{Msec: 100, Forward: 300}
			for i := 1; i <= 80; i++ {
				p.World.Snapshot.Frame = i
				if e := c.observeTravel(cmd); e != nil {
					t.Fatalf("early release %d: %+v", i, e)
				}
			}
			p.World.Snapshot.Frame = 81
			if e := c.observeTravel(cmd); e == nil || e.Kind != "blocked_lift_walk" || e.ReplannedLift != tc.id || p.elevator != nil || p.routeKnown {
				t.Fatalf("no replanning on fixed floor: %+v", e)
			}
			for _, mode := range []string{"ride", "wait_bottom", "no_motion", "moving", "fire", "air"} {
				var progress CampaignProgress
				f := c.progressFrame(cmd)
				f.Movers = []quake.Mover{{Model: tc.id, SolidKnown: true, Solid: 31, Origin: tc.origin}}
				switch mode {
				case "ride", "wait_bottom":
					f.Elevator = mode
				case "no_motion":
					f.Command.Forward = 0
				case "fire":
					f.Command.Buttons = 1
				case "air":
					f.OnGround = false
				}
				for i := 1; i < 820; i++ {
					f.Frame = i
					if mode == "moving" {
						f.Movers[0].Origin[2] += 1
					}
					if e := progress.Observe(f); e != nil {
						t.Fatalf("%s false alarm: %+v", mode, e)
					}
				}
			}
		})
	}
}

func TestJail1ClearsWestCornerBeforeButton(t *testing.T) {
	g, n := loadMatrixLevel(t, "jail1")
	s := quake.Snapshot{Map: "jail1", OnGround: true, PMStateKnown: true, Gravity: 800, Health: 11, Self: quake.Vec3{-2280.875, 224.75, 40.125}}
	p := Planner{Nav: n, Campaign: true, World: World{Geometry: g, Goal: "reach_level_exit", Navigation: "direct_clear", Campaign: &CampaignDecision{State: "press_jail1_exit_button"}}}
	s.DeltaAngles[1] = 2016
	s.Ducked, s.PMFlags = true, 5
	cmd := quake.UserCmd{Msec: 100, Yaw: 26124}
	if _, ok := p.jail1ExitMove(s, cmd); ok {
		t.Fatal("no platform observation")
	}
	s.Movers = []quake.Mover{{Model: 61, Solid: 31, SolidKnown: true}}
	for i := 0; i < 32; i++ {
		move, ok := p.jail1ExitMove(s, cmd)
		if !ok {
			t.Fatalf("corner stopped after %d at %v", i, s.Self)
		}
		f, why := g.ForecastDryMove(nil, s, move)
		if why != "" {
			t.Fatal(i, s.Self, why)
		}
		s.Self, s.SelfVelocity, s.Ducked = f.Position, f.Velocity, f.Ducked
		if quake.Horizontal(s.Self, jail1ExitButtonStand) <= 22 {
			return
		}
	}
	t.Fatal("did not approach panel", s.Self)
}

func TestBunk1ReplanFromTrenchAfterBridge(t *testing.T) {
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, n := loadMatrixLevel(t, "bunk1")
	removeBunk1BlockedWallReaches(n, g)
	for _, at := range []quake.Vec3{{-1894.375, 1255.375, -103.875}, {-1759.25, 1236.125, -103.875}} {
		s := quake.Snapshot{Map: "bunk1", Self: at, Health: 36, OnGround: true}
		p := Planner{Campaign: true, Nav: n, World: World{Geometry: g, Goal: "reach_level_exit"}, campaignDestination: "ware1",
			bunk1CrateRoomReached: true, bunk1DescentLanded: true, bunk1LavaBridgeCrossed: true, bunk1PoolLiftLanded: true, bunk1PoolButtonPressed: true, routeKnown: true}
		if dest, ok := p.bunk1CrateRoomGoal(s); !ok || dest != (quake.Vec3{-2144, 1430, -103.875}) || p.routeKnown || p.bunk1LavaBridgeCrossed || p.bunk1DescentLanded ||
			p.bunk1PoolLiftLanded || !p.bunk1PoolButtonPressed {
			t.Fatal(at, dest, ok)
		}
		p.routeKnown = true
		if _, ok := p.bunk1CrateRoomGoal(s); !ok || !p.routeKnown {
			t.Error("discarded a current route")
		}
	}
}

func TestBunk1DescentReversalIsNotAWalkingLoop(t *testing.T) {
	f := CampaignProgressFrame{Snapshot: quake.Snapshot{Map: "bunk1", Health: 29, OnGround: true, Movers: []quake.Mover{{Model: 59, SolidKnown: true, Solid: 31}}},
		Campaign: &CampaignDecision{State: "approach_exit"}, Goal: "reach_level_exit", Decision: CommandDecision{MoveSource: "elevator", LimitReason: "bunk1_descent_ride"}}
	var w CampaignProgress
	for i := 1; i <= 1800; i++ {
		h := -200 + 10*(i%33)
		if h > -40 {
			h = -80 - h
		}
		f.Frame = i
		f.Movers[0].Origin[2] = float64(h)
		f.Self = quake.Vec3{-2357.25, 1927.125, 296.125 + float64(h)}
		if e := w.Observe(f); e != nil {
			t.Fatalf("moving lift at %d: %+v", i, e)
		}
	}
	for i := 1; i <= 600; i++ {
		f.Frame++
		e := w.Observe(f)
		if i == 600 && (e == nil || e.Threshold != 600) {
			t.Error("missed frozen lift")
		}
	}
}

func TestBunk1DetachedSpawnLiftLandingProbe(t *testing.T) {
	g, n := loadMatrixLevel(t, "bunk1")
	m := quake.Mover{Model: 143, Origin: quake.Vec3{0, 0, -119.875}, SolidKnown: true, Solid: 31}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{384.25, -885.75, -103.875}, Health: 41, OnGround: true, Ducked: true, Movers: []quake.Mover{m}}
	r := &elevatorRide{model: 143, toArea: 3661, stage: "landing_probe", gate: quake.Vec3{124, -856, -101}, exit: quake.Vec3{124, -798, 27}}
	p := Planner{Campaign: true, Nav: n, elevator: r, routeKnown: true, goalPoint: quake.Vec3{-3128, 1464, 152.125}, World: World{Geometry: g, Snapshot: s, Goal: "reach_level_exit"}}
	board := quake.Waypoint{Position: r.gate, Model: r.model, ToArea: r.toArea, Kind: 11, ElevatorPhase: "board"}
	cmd := quake.UserCmd{Msec: 100}
	if got := p.elevatorCommand(cmd, board); got != cmd || p.elevator != nil || p.routeKnown || p.World.Elevator != "replan_detached_lift" {
		t.Fatal(p.World.Elevator, got)
	}
}

func TestBunk1ResumeUpperDeckBeforeDistantGoal(t *testing.T) {
	g, n := loadMatrixLevel(t, "bunk1")
	m := quake.Mover{Model: 143, Origin: quake.Vec3{0, 0, .125}, SolidKnown: true, Solid: 31}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{80.125, -870.375, 16.25}, Health: 53, OnGround: true, Movers: []quake.Mover{m}}
	r := &elevatorRide{model: 143, toArea: 3661, stage: "wait_bottom", gate: quake.Vec3{124, -856, -101}, exit: quake.Vec3{124, -798, 27}}
	p := Planner{Campaign: true, Nav: n, goalPoint: quake.Vec3{-3128, 1464, 152.125}, elevator: r,
		World: World{Geometry: g, Snapshot: s, Goal: "reach_level_exit"}}
	board := quake.Waypoint{Position: r.gate, Model: r.model, Rise: 120, Kind: 11, ToArea: r.toArea, ElevatorPhase: "board"}
	if move := p.elevatorCommand(quake.UserCmd{Msec: 100}, board); p.World.Elevator != "landing_probe" || move.Forward == 0 && move.Side == 0 {
		t.Fatal("waiting for the lift under the player", p.World.Elevator, move)
	}
	model, _ := g.Model(143)
	m.Origin[2] = -120
	if p.elevatorAtUpperLanding(s, model, m) {
		t.Fatal("missing lift support")
	}
}

func TestWare2DetachedLiftRecovery(t *testing.T) {
	g, n := loadMatrixLevel(t, "ware2")
	for _, tc := range []struct {
		stage             string
		model, rise, area int
		self, gate, exit  quake.Vec3
	}{
		{"approach", 76, 122, 1705, quake.Vec3{720.125, 270.375, -487.875}, quake.Vec3{640, 270.44, -103}, quake.Vec3{640, 190, 27}},
		{"landing_unconfirmed", 117, 296, 1568, quake.Vec3{412.375, 400.125, -103.875}, quake.Vec3{462.816, 498.44, -413}, quake.Vec3{412, 498, -101}},
	} {
		t.Run(tc.stage, func(t *testing.T) {
			s := quake.Snapshot{Map: "ware2", Self: tc.self, Health: 65, OnGround: true, Frame: 1350,
				Movers: []quake.Mover{{Model: tc.model, Solid: 31, SolidKnown: true, Origin: quake.Vec3{0, 0, -float64(tc.rise)}}}}
			r := &elevatorRide{stage: tc.stage, model: tc.model, gate: tc.gate, exit: tc.exit, toArea: tc.area}
			p := Planner{Campaign: true, Nav: n, goalPoint: quake.Vec3{1200, -20, -167.875}, routeKnown: true, elevator: r,
				World: World{Geometry: g, Snapshot: s, Goal: "reach_level_exit"}}
			cmd := quake.UserCmd{Msec: 100}
			board := quake.Waypoint{Position: tc.gate, Model: tc.model, ToArea: tc.area, Kind: 11, ElevatorPhase: "board"}
			if got := p.elevatorCommand(cmd, board); got != cmd || p.elevator != nil || p.routeKnown || p.World.Elevator != "replan_detached_lift" {
				t.Fatal("retained stale board", p.World.Elevator, got)
			}
			s.Movers = nil
			if p.replanDetachedLift(s, r) {
				t.Fatal("released ride without observed mover")
			}
		})
	}
}

func TestBunk1BoardAgainAfterFallingToGate(t *testing.T) {
	g, n := loadMatrixLevel(t, "bunk1")
	m := quake.Mover{Model: 100, Origin: quake.Vec3{0, 0, -202}, SolidKnown: true, Solid: 31}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-826.5, -63.75, 24.125}, Health: 8, OnGround: true, Movers: []quake.Mover{m}}
	r := &elevatorRide{model: 100, toArea: 3931, stage: "landing_probe", gate: quake.Vec3{-878.86, -64, 25}, exit: quake.Vec3{-898, -64, 235}}
	p := Planner{Campaign: true, Nav: n, goalPoint: quake.Vec3{-3128, 1464, 152.125}, elevator: r,
		World: World{Geometry: g, Snapshot: s, Goal: "reach_level_exit"}}
	board := quake.Waypoint{Position: r.gate, Model: r.model, Rise: 202, Kind: 11, ToArea: r.toArea, ElevatorPhase: "board"}
	if move := p.elevatorCommand(quake.UserCmd{Msec: 100}, board); p.World.Elevator != "approach" || move.Forward == 0 && move.Side == 0 {
		t.Fatal("probing the top landing from below", p.World.Elevator, move)
	}
}
func TestCampaignYellowSwitchPersistsOnJailVisits(t *testing.T) {
	p := Planner{jail2YellowSwitchPressed: true}
	state := p.captureTraversal("jail3")
	if state == nil || !state.YellowLaserSwitch || state.validate("jail3", "jail5") != nil {
		t.Fatal("missing unit switch", state)
	}
	restored := Planner{}
	restored.restoreTraversal(state, quake.Snapshot{Map: "jail3"})
	if !restored.jail2YellowSwitchPressed {
		t.Fatal("yellow beams reset on reload")
	}
	if p.captureTraversal("ware2") != nil {
		t.Fatal("switch from other unit captured")
	}
}

func TestBase2AbandonedLandingProbeBelowLift(t *testing.T) {
	g, n := loadMatrixLevel(t, "base2")
	removeBase2UnsupportedLedgeReaches(n, g)
	s := quake.Snapshot{Map: "base2", Self: quake.Vec3{10.375, 1408, -167.875}, Health: 11, OnGround: true, Ducked: true, Movers: []quake.Mover{{Model: 50, SolidKnown: true, Solid: 31, Origin: quake.Vec3{0, 0, -190}}}}
	r := &elevatorRide{model: 50, toArea: 804, gate: quake.Vec3{-8, 1408, -43}, exit: quake.Vec3{-11, 1408, 95}, stage: "landing_probe"}
	p := Planner{Campaign: true, Nav: n, goalPoint: quake.Vec3{-132, -784, 8.125}, routeKnown: true, elevator: r, World: World{Geometry: g, Snapshot: s}}
	p.elevatorCommand(quake.UserCmd{Msec: 100}, quake.Waypoint{Model: 50, ToArea: 804})
	if p.elevator != nil || p.routeKnown || p.World.Elevator != "replan_detached_lift" {
		t.Fatal("remained below abandoned elevator", p.World.Elevator)
	}
}

func TestJail3InmateAtEastEdge(t *testing.T) {
	g, n := loadMatrixLevel(t, "jail3")
	s := quake.Snapshot{Map: "jail3", Self: quake.Vec3{-776.625, -1319.875, 840.125}, Health: 88, Gravity: 800, OnGround: true,
		CollisionBodies: []quake.Object{{ModelPath: "models/monsters/insane/tris.md2", ID: 146, Origin: quake.Vec3{-792, -1352, 840}, Solid: 8290}}}
	p := Planner{Campaign: true, campaignDestination: "jail2", Nav: n, World: World{Geometry: g, Goal: "reach_level_exit", Snapshot: s, Campaign: &CampaignDecision{State: "approach_exit"}}}
	move, ok := p.jail3BypassInmate(s, quake.UserCmd{Msec: 100})
	if !ok || move.Buttons != 0 || p.World.Command.MoveSource != "jail3_bypass_inmate" {
		t.Fatal("missed inmate at east edge", move)
	}
	s.CollisionBodies = nil
	if _, ok := p.jail3BypassInmate(s, quake.UserCmd{Msec: 100}); ok {
		t.Fatal("detour without observed bystander")
	}
}

func TestWare1StorageLiftBlockedByActorBelow(t *testing.T) {
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	g, n := loadMatrixLevel(t, "ware1")
	s := quake.Snapshot{Map: "ware1", Frame: 8214, Health: 82, Gravity: 800, OnGround: true, Self: quake.Vec3{400.125, -747.75, -387.875},
		Movers: []quake.Mover{{Model: 42, SolidKnown: true, Solid: 31, Origin: quake.Vec3{0, 0, -156}}}}
	p := Planner{Campaign: true, Nav: n, campaignDestination: "bunk1", goalPoint: ware1HoistButtonApproach, ware1Cubes: ware1CubeProgress{thirdCubePicked: true}, World: World{Geometry: g, Snapshot: s}}
	if p.planWare1ObstructedLiftExit(s) {
		t.Fatal("left unobstructed lift")
	}
	s.Enemies = []quake.Object{{ID: 197, Class: "monster_berserk", Origin: quake.Vec3{433, -726, -487.875}, Solid: 8290}}
	s.CollisionBodies = s.Enemies
	p.World.Snapshot = s
	if !p.planWare1ObstructedLiftExit(s) || p.jump == nil || !p.jump.ware1LiftExit || p.jump.expectedDamage != 0 {
		t.Fatal("missing lift exit")
	}
	cmd := quake.UserCmd{Msec: 100, Yaw: 1735, Buttons: 1}
	p.World.Snapshot.Frame += 2
	move, ok := p.ware1StorageLowerLift(p.World.Snapshot, cmd, true)
	if !ok || move.Forward <= 0 || move.Yaw != cmd.Yaw || move.Buttons != cmd.Buttons {
		t.Fatal("lost movement or aim", move)
	}
	p.jump = nil
	s.CollisionBodies = append(s.CollisionBodies, quake.Object{ID: 195, Solid: 8290, Origin: quake.Vec3{512, -704, -487.875}})
	if p.planWare1ObstructedLiftExit(s) {
		t.Fatal("ignored blocked landing")
	}
}
