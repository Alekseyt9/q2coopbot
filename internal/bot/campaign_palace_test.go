package bot

import (
	"q2coopbot/internal/quake"
	"testing"
)

func TestCity1StreetGateNeedsUpperPlateBeforeSpinner(t *testing.T) {
	g, n := loadMatrixLevel(t, "city1")
	p := Planner{Campaign: true, Nav: n, World: World{Geometry: g, Goal: "reach_level_exit"}, CampaignRoute: []string{"city1", "city2"}}
	s := quake.Snapshot{Map: "city1", Self: quake.Vec3{180, -2332, 328.125}, Health: 100, OnGround: true,
		Movers: []quake.Mover{{Model: 81, SolidKnown: true, Solid: 31, Origin: quake.Vec3{0, 0, 82}}, {Model: 78}}}
	at, ok := p.campaignGoal(s)
	if !ok || at != cityStreetPlate || p.World.Campaign.State != "enable_city_street_gate" {
		t.Fatal("initially open gate misread as safe", at, p.World.Campaign)
	}
	path, ok := n.Route(s.Self, at)
	if !ok || len(path) == 0 {
		t.Fatal("no path to street plate")
	}
	for _, step := range path {
		if step.Position[0] < -800 && step.Position[1] > -2050 && step.Position[2] < 160 {
			t.Fatal("entered lower trap first", step)
		}
	}
	s.Self = cityStreetPlate
	if at, ok := p.campaignGoal(s); !ok || at != cityStreetPlate {
		t.Fatal("proximity is not activation", at)
	}
	s.Movers[1].Origin[2] = -4
	if _, ok := p.campaignGoal(s); !ok || !p.palace.StreetGateEnabled || !p.palace.valid("city1", "city2") || p.palace.valid("city2", "city3") {
		t.Fatal(p.palace)
	}
	s.Self, s.Movers = quake.Vec3{-1216.875, -1854.25, 104.125}, nil
	if at, ok := p.campaignGoal(s); !ok || p.World.Campaign.State != "collect_data_spinner" || at[0] != -1428 {
		t.Fatal("lost spinner on shelf without a direct AAS route", at, p.World.Campaign)
	}
}

func TestCity2DisablesRedFieldBeforeGreenDetour(t *testing.T) {
	g, n := loadMatrixLevel(t, "city2")
	p := Planner{Campaign: true, Nav: n, World: World{Geometry: g, Goal: "reach_level_exit"}, CampaignRoute: []string{"city2", "city3", "city2"}}
	s := quake.Snapshot{Map: "city2", Self: quake.Vec3{-448, -903.875, -927.875}, Health: 100, OnGround: true,
		Movers: []quake.Mover{{Model: 132, SolidKnown: true, Solid: 31}}}
	if at, ok := p.campaignGoal(s); !ok || at != computerFieldPanel || p.World.Campaign.State != "disable_city_red_field" {
		t.Fatal(p.World.Campaign, at)
	}
	filtered := p.campaignNavigatorAvoiding([]quake.Mover{{Model: 93}, {Model: 94}, {Model: 32}, {Model: 106}, {Model: 132}}, 0)
	if path, ok := filtered.Route(s.Self, computerFieldPanel); !ok || len(path) == 0 || path[0].Position[1] <= s.Self[1] {
		t.Fatal("walk through force field", len(path))
	}
	s.Self = computerFieldPanel
	s.Movers = []quake.Mover{{Model: 11, SolidKnown: true, Solid: 31}}
	if at, ok := p.campaignGoal(s); !ok || at != computerFieldPanel {
		t.Fatal("lost unseen field", at)
	}
	if m, ok := p.campaignFinalPanelMove(s, quake.UserCmd{Msec: 100}); !ok || m.Forward == 0 && m.Side == 0 {
		t.Fatal("no panel contact", m)
	}
	s.Movers[0].Origin[1] = 2
	if at, ok := p.campaignGoal(s); !ok || at != computerGreenPanel || !p.palace.RedFieldOff || p.palace.GreenOpened {
		t.Fatal(p.palace, at)
	}
	if !p.palace.valid("city2", "city3") || p.palace.valid("city3", "city2") {
		t.Fatal("invalid checkpoint scope")
	}
}

func TestWaste3ProtectsEntranceFromOppositeDirection(t *testing.T) {
	g, n := loadMatrixLevel(t, "waste3")
	p := Planner{Campaign: true, Nav: n, World: World{Geometry: g, Campaign: &CampaignDecision{Exit: &quake.MapExit{Model: 36, Destination: "waste1$waste3"}}}}
	s := quake.Snapshot{Map: "waste3", Health: 70, Self: quake.Vec3{-639.625, -507.625, -79.875}, SelfVelocity: quake.Vec3{-40.125, -8.625, 0}, OnGround: true, Gravity: 800, PMStateKnown: true, PMFlags: 4}
	s.DeltaAngles[1] = -21636
	cmd := quake.UserCmd{Msec: 100, Pitch: 683, Yaw: -31697, Forward: 93, Side: -88, Buttons: 1}
	move := p.guardUnfinishedReturn(s, cmd)
	step := predictCombatGroundStep(s, move)
	if move == cmd || move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch || move.Buttons != 1 || step == nil || step.Displacement[1] > 0 {
		t.Fatal("returned to waste2", move, step)
	}
	s.Ducked = true
	s.PMFlags = 5
	p.jump = &jumpFlight{}
	if got := p.guardUnfinishedReturn(s, cmd); got == cmd || got.Buttons != cmd.Buttons {
		t.Fatal("stale jump let combat undo the map transition")
	}
	s.Self[1] = -616
	if m := p.guardUnfinishedReturn(s, cmd); m != cmd {
		t.Fatal("interfered away from the trigger")
	}
}

func TestCity2ProtectsLowEntranceDuringCombat(t *testing.T) {
	g, n := loadMatrixLevel(t, "city2")
	p := Planner{Campaign: true, Nav: n, World: World{Geometry: g, Campaign: &CampaignDecision{Exit: &quake.MapExit{Model: 118, Destination: "city3$city3NL"}}}}
	s := quake.Snapshot{Map: "city2", Health: 100, Self: quake.Vec3{-63.25, -1946.75, -1063.875}, OnGround: true, Gravity: 800, PMStateKnown: true, PMFlags: 4}
	cmd := quake.UserCmd{Msec: 100, Side: 185, Buttons: 1}
	got := p.guardUnfinishedReturn(s, cmd)
	if got.Side > 0 || got.Buttons != cmd.Buttons || got.Yaw != cmd.Yaw {
		t.Fatal(got)
	}
	cmd.Side = -185
	if p.guardUnfinishedReturn(s, cmd) != cmd {
		t.Fatal("blocked move away from return trigger")
	}
	s.Self[1] = -1500
	cmd.Side = 185
	if p.guardUnfinishedReturn(s, cmd) != cmd {
		t.Fatal("blocked elsewhere")
	}
}

func TestPalaceVisitsAndExitPanels(t *testing.T) {
	for _, tc := range []struct {
		route []string
		from  quake.Vec3
		exit  int
		steps []string
		items [][]string
	}{
		{[]string{"biggun", "hangar1"}, quake.Vec3{1696, 1128, -231.875}, 50, []string{"release_biggun_guard", "press_biggun_exit"}, nil},
		{[]string{"city2", "city3", "city2"}, quake.Vec3{-65, -602, -903.875}, 118, []string{"open_city_green_door", "approach_palace_exit"}, nil},
		{[]string{"strike", "city1"}, quake.Vec3{-3824, 1408, 152.125}, 4, []string{"collect_airstrike_marker", "place_airstrike_marker", "press_strike_exit"}, [][]string{nil, {"Airstrike Marker"}}},
		{[]string{"city3", "city2", "city3", "boss1"}, quake.Vec3{-209.625, -1216, -911.875}, 150, []string{"collect_palace_security_pass", "use_palace_security_pass", "collect_palace_data_cd", "approach_palace_exit"}, [][]string{nil, {"Security Pass"}, nil, {"Data CD"}}},
		{[]string{"city2", "city3", "boss1"}, quake.Vec3{-65, 592, -55.875}, 117, []string{"insert_data_cd", "insert_old_spinner", "collect_programmed_spinner", "approach_palace_exit"}, [][]string{{"Data CD", "Data Spinner"}, {"Data Spinner"}, nil, {"Data Spinner"}}},
		{[]string{"city3", "boss1"}, quake.Vec3{-448, -834, -84}, 155, []string{"disable_palace_laser", "press_palace_exit"}, [][]string{{"Data Spinner"}}},
	} {
		t.Run(tc.route[0]+"_to_"+tc.route[1], func(t *testing.T) {
			g, n := loadMatrixLevel(t, tc.route[0])
			p := Planner{Campaign: true, CampaignRoute: tc.route, Nav: n, World: World{Geometry: g, Goal: "reach_level_exit"}}
			s := quake.Snapshot{Map: tc.route[0], Self: tc.from, Frame: 20, OnGround: true, Health: 100, InventoryKnown: true}
			for i, want := range tc.steps {
				s.Inventory = nil
				if i < len(tc.items) {
					for _, key := range tc.items[i] {
						s.Inventory = append(s.Inventory, quake.InventoryItem{Name: key, Count: 1})
					}
				}
				at, ok := p.campaignGoal(s)
				if !ok || p.World.Campaign.State != want || p.World.Campaign.Exit.Model != tc.exit {
					t.Fatalf("expected %s at %d, got %+v", want, tc.exit, p.World.Campaign)
				}
				if _, ok := n.Route(tc.from, at); !ok {
					t.Errorf("%s has no AAS route to %v", want, at)
				}
				if cp := p.captureTraversal(s.Map); cp != nil && cp.validate(s.Map, tc.route[1]) != nil {
					t.Fatal("state cannot be restored", cp)
				}
				if want == "release_biggun_guard" || want == "open_city_green_door" {
					model := 52
					if want == "open_city_green_door" {
						model = 12
						filtered := p.campaignNavigatorAvoiding([]quake.Mover{{Model: 93}, {Model: 94}}, 0)
						if _, ok := filtered.Route(s.Self, at); !ok {
							t.Fatal("panel not reachable around the closed door")
						}
					}
					s.Self = at
					s.Movers = []quake.Mover{{Model: model, ID: 66, Solid: 31, SolidKnown: true}}
					if move, ok := p.campaignFinalPanelMove(s, quake.UserCmd{Msec: 100}); !ok || move.Forward == 0 && move.Side == 0 {
						t.Fatal("no switch motion", at, move)
					}
					if _, ok := p.campaignGoal(s); !ok || p.World.Campaign.State != want {
						t.Fatal("proximity treated as evidence")
					}
					s.Movers[0].Frame = 1
				}
				if want == "press_biggun_exit" || want == "press_strike_exit" {
					s.Self = at
					s.Movers = []quake.Mover{{Model: tc.exit, ID: 77, Solid: 31, SolidKnown: true}}
					if move, ok := p.campaignFinalPanelMove(s, quake.UserCmd{Msec: 100}); !ok || move.Forward <= 0 {
						t.Fatal("no panel contact", at, move)
					}
				}
				s.Frame++
			}
		})
	}
}

func TestPalaceVisitsBigGunArenaAndUpperEntrance(t *testing.T) {
	g, n := loadMatrixLevel(t, "biggun")
	p := Planner{Campaign: true, CampaignRoute: []string{"biggun", "hangar1"}, Nav: n, World: World{Geometry: g, Goal: "reach_level_exit"}}
	s := quake.Snapshot{Map: "biggun", Self: quake.Vec3{1696.625, -191.625, -231.875}, OnGround: true, Health: 100, Frame: 20, Movers: []quake.Mover{{ID: 41, Model: 5, Origin: quake.Vec3{0, 0, -122}, Solid: 31, SolidKnown: true}}}
	target, ok := p.campaignGoal(s)
	if !ok || target != bigGunArena {
		t.Fatal("did not approach arena", target)
	}
	box, _ := g.Model(4)
	for i, x := range target {
		if x <= box.Min[i] || x >= box.Max[i] {
			t.Fatal("point outside trigger")
		}
	}
	if _, ok := n.Route(s.Self, target); !ok {
		t.Fatal("cannot enter arena")
	}
	s.Movers[0].Origin[2] = 0
	if at, ok := p.campaignGoal(s); !ok || at != bigGunGuardPanel {
		t.Fatal("did not proceed after cover opened", at)
	}
	g, n = loadMatrixLevel(t, "city3")
	p = Planner{Campaign: true, CampaignRoute: []string{"city3", "boss1"}, Nav: n, World: World{Geometry: g, Goal: "reach_level_exit"}}
	s = quake.Snapshot{Map: "city3", Health: 100, OnGround: true, Self: quake.Vec3{-444, -956, -87.875}, Frame: 12, InventoryKnown: true}
	if _, ok := p.campaignGoal(s); !ok {
		t.Fatal("missing upper palace objective")
	}
	cmd := quake.UserCmd{Msec: 100, Side: 250, Buttons: 1}
	if got := p.guardUnfinishedReturn(s, cmd); got.Side > 0 || got.Buttons != cmd.Buttons {
		t.Fatal("retreated into previous map", got)
	}
	s.Self = quake.Vec3{-342, -248.125, -51.875}
	s.Movers = []quake.Mover{{ID: 44, Model: 144, Solid: 31, SolidKnown: true}}
	if at, ok := p.campaignGoal(s); !ok || at != palaceRedApproach {
		t.Fatal("no red switch", at)
	}
	s.Movers = nil
	if at, ok := p.campaignGoal(s); !ok || at == palaceRedApproach {
		t.Fatal("retoggling wall", at)
	}
}
