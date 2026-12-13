package bot

import (
	"q2coopbot/internal/quake"
	"testing"
)

func TestJail3GuardReturnToPrisonAfterPyramidKey(t *testing.T) {
	g, n := loadMatrixLevel(t, "jail3")
	d := &CampaignDecision{State: "approach_exit", Exit: &quake.MapExit{Model: 16, Destination: "jail4$jail3b"}}
	p := Planner{Campaign: true, Nav: n, World: World{Geometry: g, Campaign: d}}
	s := quake.Snapshot{Map: "jail3", Health: 43, OnGround: true, PMStateKnown: true, Gravity: 800, PMFlags: 4,
		Self: quake.Vec3{-1546.75, 454.25, 776.125}, SelfVelocity: quake.Vec3{104.125, 270.875, 0}}
	s.DeltaAngles[1] = -16384
	cmd := quake.UserCmd{Pitch: -5622, Yaw: -1442, Forward: -75, Side: -86, Buttons: 1, Msec: 100}
	move := p.guardUnfinishedReturn(s, cmd)
	step := predictCombatGroundStep(s, move)
	if move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch || step == nil || step.Displacement[1] >= 0 {
		t.Fatal("returned to jail5 during combat", move, step)
	}
	d.Exit = &quake.MapExit{Model: 24, Destination: "jail5$jail3"}
	if p.guardUnfinishedReturn(s, cmd) != cmd {
		t.Fatal("blocked planned entry")
	}
}

func TestMine2RecallFromMine3UsesAccessibleTread(t *testing.T) {
	g, n := loadMatrixLevel(t, "mine2")
	p := Planner{Campaign: true, Nav: n, World: World{Geometry: g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: "descend_mine2_lower_lift"}}}
	s := quake.Snapshot{Map: "mine2", Self: quake.Vec3{-260.375, -472.75, -319.875}, Health: 100, Frame: 617, OnGround: true, PMStateKnown: true, PMFlags: 4, Gravity: 800,
		Movers: []quake.Mover{{ID: 1, Model: 1, Origin: quake.Vec3{97, -511, -135}, SolidKnown: true, Solid: 31}, {ID: 8, Model: 38, SolidKnown: true, Solid: 31}}}
	target, ok := p.mine2LowerLiftGoal(s)
	if !ok || target != mine2LiftRecall {
		t.Fatal(target)
	}
	if _, ok := n.Route(s.Self, target); !ok {
		t.Fatal("recall point inside console", target)
	}
	p.goalPoint = target
	s.Self = target
	cmd := quake.UserCmd{Msec: 100, Yaw: -30040, Buttons: 1}
	for i := 0; i < 8; i++ {
		u, ok := p.mine2LiftMove(s, cmd)
		if !ok || u.Buttons != cmd.Buttons || u.Yaw != cmd.Yaw {
			t.Fatal("console", i, s.Self, u)
		}
		next, why := g.ForecastDryStep(s, u)
		if why != "" {
			t.Fatal(why)
		}
		s = next
		if s.Self[1] >= -604.25 {
			break
		}
	}
	if s.Self[1] < -604.25 {
		t.Fatal("never reached trigger face", s.Self)
	}
	s.Movers[0].Origin[2] = mine2LiftMiddleZ
	if at, ok := p.mine2LowerLiftGoal(s); !ok || at != mine2LiftMiddleExit {
		t.Fatal(at)
	}
}

func TestFact2RejoinWithSecondMachineAlreadyPressed(t *testing.T) {
	t.Setenv("Q2_FACT2_ENTRY_ROUTE", "1")
	g, n := loadMatrixLevel(t, "fact2")
	d := &CampaignDecision{}
	p := Planner{Campaign: true, Nav: n, World: World{Geometry: g, Goal: "reach_level_exit", Navigation: "unreachable", Campaign: d}, fact2EntryButtons: 15, fact2EntryLasersDisabled: true, fact2FirstMachinePressedAt: 100}
	s := quake.Snapshot{Map: "fact2", Self: quake.Vec3{640.125, -686, 24.125}, Health: 100, Frame: 6355, OnGround: true, PMStateKnown: true, PMFlags: 4, Gravity: 800}
	if at, ok := p.fact2EntryGoal(s, d); !ok || at[0] != 1448 || d.State != "rejoin_fact2_first_machine" {
		t.Fatal(at, d.State)
	}
	cmd := quake.UserCmd{Msec: 100, Buttons: 1}
	if u, ok := p.fact2RideEntryLift(s, cmd); !ok || u.Forward <= 0 || u.Buttons != 1 {
		t.Fatal(u)
	}
	s.Self = quake.Vec3{1405.5, -1153.5, -39.875}
	s.Movers = []quake.Mover{{ID: 1, Model: 54, Solid: 31, SolidKnown: true}}
	for _, mask := range []int{7, 15} {
		if mask == 7 {
			p.fact2EntryButtons = 7
		} else {
			p.fact2EntryButtons = 15
		}
		if _, ok := p.fact2EntryGoal(s, d); !ok || d.State != "approach_fact2_second_machine" {
			t.Fatal(mask, d.State)
		}
		if u, ok := p.fact2LeaveFirstMachine(s, cmd); !ok || u.Forward <= 0 || u.Buttons != 1 || u.Msec != 35 {
			t.Fatal("lane rejoin", mask, u)
		}
	}
}

func TestJail4CombatCannotUndoMissingPass(t *testing.T) {
	g, n := loadMatrixLevel(t, "jail4")
	p := Planner{Campaign: true, Nav: n, CampaignRoute: []string{"jail4", "jail3", "security"}, World: World{Geometry: g, Goal: "reach_level_exit"}}
	s := quake.Snapshot{Map: "jail4", Self: quake.Vec3{-187.875, -2546, 24.125}, SelfVelocity: quake.Vec3{97.625, -130, 0}, Health: 25, Frame: 22024, OnGround: true, PMStateKnown: true, PMFlags: 4, Gravity: 800, InventoryKnown: true}
	s.DeltaAngles[1] = 27171
	if _, ok := p.campaignGoal(s); !ok || p.World.Campaign.State != "collect_jail4_cd" {
		t.Fatal(p.World.Campaign)
	}
	u := quake.UserCmd{Msec: 100, Pitch: -294, Yaw: -7060, Forward: -300, Side: 137, Up: -400, Buttons: 1}
	move := p.guardUnfinishedReturn(s, u)
	if move == u || move.Yaw != u.Yaw || move.Pitch != u.Pitch || move.Buttons != 1 {
		t.Fatal("left without pass", move)
	}
	s.Inventory = []quake.InventoryItem{{Name: "Security Pass", Count: 1}}
	if got := p.guardUnfinishedReturn(s, u); got != u {
		t.Fatal("blocked valid return", got)
	}
}
