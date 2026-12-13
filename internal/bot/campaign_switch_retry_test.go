package bot

import (
	"q2coopbot/internal/quake"
	"testing"
)

func TestMine4DrillBendWalksAcrossEntryGap(t *testing.T) {
	g, n := loadMatrixLevel(t, "mine4")
	for _, tc := range []struct {
		at, v      quake.Vec3
		yaw, delta int16
	}{
		{quake.Vec3{-264.875, -748.5, 216.125}, quake.Vec3{-10.625, -114.5, 0}, 17568, -2074},
		{quake.Vec3{-266, -761.625, 216.125}, quake.Vec3{-10.625, -114.5, 0}, -14410, 29904},
		{quake.Vec3{-263.25, -730.125, 216.125}, quake.Vec3{-2.125, -13.25, 0}, -10788, 26293},
	} {
		s := quake.Snapshot{Map: "mine4", Self: tc.at, SelfVelocity: tc.v, Frame: 5300, OnGround: true, Health: 71, Gravity: 800, PMStateKnown: true, PMFlags: 4, DeltaAngles: [3]int16{0, tc.delta, 0}}
		p := Planner{Campaign: true, Nav: n, campaignDestination: "mine3", goalPoint: mine4DrillStand, World: World{Geometry: g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: mine4DrillApproachState}}}
		cmd := quake.UserCmd{Msec: 100, Yaw: tc.yaw, Buttons: 1}
		for step := 0; step < 24 && s.Self[0] < -119; step++ {
			p.World.Snapshot = s
			move, ok := p.mine4RailApproach(s, cmd)
			if !ok || move.Yaw != cmd.Yaw || move.Buttons != cmd.Buttons || move.Up != 0 {
				t.Fatal("lost bend", step, s.Self, move)
			}
			next, why := g.ForecastDryStep(s, move)
			if why != "" || next.Self[2] < 211 || next.Self[2] > 250 {
				t.Fatal(why, next.Self)
			}
			s = next
		}
		if s.Self[0] < -119 {
			t.Fatal("returned to AAS approach", s.Self)
		}
	}
}

func TestBunk1ReleaseHalfReturnedCrateButton(t *testing.T) {
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	g, n := loadMatrixLevel(t, "bunk1")
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-1555.875, 1823.875, -103.875}, Frame: 10412, Health: 54, Gravity: 800, OnGround: true, PMStateKnown: true, PMFlags: 4,
		Movers: []quake.Mover{{ID: 1, Model: 63, SolidKnown: true, Solid: 31}, {ID: 2, Model: 64, SolidKnown: true, Solid: 31}, {ID: 3, Model: 65, SolidKnown: true, Solid: 31, Origin: quake.Vec3{4, 0, 0}}}}
	p := Planner{Campaign: true, Nav: n, campaignDestination: "ware1", World: World{Snapshot: s, Geometry: g, Goal: "reach_level_exit"}}
	trigger, mode, ok := g.ButtonForDoor(63)
	if !ok || mode != "touch" || trigger.Model != 65 {
		t.Fatal(trigger, mode)
	}
	d := &CampaignDependency{DoorModel: 63, ButtonMoved: true, buttonMovedAt: 10390, Goal: bunk1CrateLiftButtonStand, Activation: quake.Activation{Trigger: trigger}}
	p.campaignDependency = d
	cmd := quake.UserCmd{Msec: 100, Yaw: 3270, Buttons: 1}
	move, ok := p.campaignDependencyButtonCommand(cmd)
	next, why := g.ForecastDryStep(s, move)
	if !ok || why != "" || next.Self[0] >= -1565 || move.Buttons != cmd.Buttons || !d.ButtonMoved || p.bunk1CrateLiftOpened {
		t.Fatal("stuck on switch", why, next.Self, move)
	}
	p.World.Snapshot = next
	p.World.Snapshot.Movers[2].Origin = quake.Vec3{}
	if _, ok = p.campaignDependencyButtonCommand(cmd); !ok || d.ButtonMoved || d.buttonMovedAt != 0 {
		t.Fatal("did not rearm the button")
	}
	d.ButtonMoved = true
	p.World.Snapshot.Movers[1].Origin[1] = -58
	if _, ok = p.campaignDependencyButtonCommand(cmd); ok || !d.ButtonMoved {
		t.Fatal("rearmed with door still moving")
	}
}

func TestWare1StorageLiftReversalAfterActorDisappears(t *testing.T) {
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	g, n := loadMatrixLevel(t, "ware1")
	s := quake.Snapshot{Map: "ware1", Frame: 9708, Health: 36, Gravity: 800, OnGround: true, Self: quake.Vec3{398.5, -745.125, -447.875}, Movers: []quake.Mover{{ID: 208, Model: 42, SolidKnown: true, Solid: 31}}}
	p := Planner{Campaign: true, Nav: n, campaignDestination: "bunk1", goalPoint: ware1HoistButtonApproach, World: World{Geometry: g, Goal: "reach_level_exit"}}
	p.ware1Cubes.thirdCubePicked = true
	observe := func(seq ...float64) {
		for _, h := range seq {
			s.Frame++
			s.Movers[0].Origin[2] = h
			s.Self[2] = h - 231.875
			p.observeWare1StorageLift(s)
			p.observeWare1StorageLift(s)
		}
	}
	observe(-198, -192, -186, -180)
	if p.planWare1ObstructedLiftExit(s) {
		t.Fatal("normal ascent")
	}
	observe(-210, -216, -222)
	s.Frame++
	observe(-216, -210, -204, -198, -192, -186, -180)
	if p.planWare1ObstructedLiftExit(s) {
		t.Fatal("gap at reversal")
	}
	observe(-216, -222, -222, -216, -210, -204, -198, -192, -186, -180)
	if !p.planWare1ObstructedLiftExit(s) || !p.jump.ware1LiftExit || p.jump.expectedDamage != 0 {
		t.Fatal("no exit after confirmed reversal")
	}
	p.jump = nil
	observe(-242, -248, -248, -242, -236)
	if p.ware1Cubes.lowerLift.reversed {
		t.Fatal("normal cycle retained obstruction")
	}
}
