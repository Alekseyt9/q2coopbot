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
