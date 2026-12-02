package bot

import (
	"testing"

	"q2coopbot/internal/quake"
)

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
