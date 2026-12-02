package bot

import (
	"os"
	"testing"

	"q2coopbot/internal/quake"
)

func TestBunk1RetreatsFromBerserkOnPostFieldHealthRoute(t *testing.T) {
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
	p := Planner{campaignDestination: "ware1", bunk1ForcefieldCrossed: true,
		World: World{Geometry: &g, Goal: "recover_health", Snapshot: s}}
	cmd := quake.UserCmd{Pitch: -1464, Yaw: 13178, Forward: 92, Side: -119, Up: -400, Buttons: 1, Msec: 100}
	move, ok := p.bunk1WestMeleeRetreat(s, cmd)
	if !ok || move.Forward == 0 && move.Side == 0 || move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch || move.Buttons != cmd.Buttons || move.Up != 0 {
		t.Fatalf("want a supported retreat preserving aim and attack, got %+v and %t", move, ok)
	}
	p.bunk1ForcefieldCrossed = false
	if _, ok := p.bunk1WestMeleeRetreat(s, cmd); ok {
		t.Fatal("enabled lower health-route retreat before crossing the field")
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
