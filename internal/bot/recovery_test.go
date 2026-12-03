package bot

import (
	"q2coopbot/internal/quake"
	"testing"
	"time"
)

func TestRespawnWaitPulseReleaseAndReset(t *testing.T) {
	p := &Planner{World: World{Map: "test", GeometryStatus: "ready", Updated: time.Now()}}
	for _, tc := range []struct {
		frame  int
		health int16
		press  bool
	}{{100, -12, false}, {109, -12, false}, {110, -12, true}, {111, -12, false}, {115, -12, true}, {116, 100, false}} {
		p.update(quake.Snapshot{Map: "test", Frame: tc.frame, Health: tc.health}, "")
		cmd := p.commandAt(quake.UserCmd{}, p.World.Updated)
		if (cmd.Buttons == 1) != tc.press || cmd.Forward != 0 || cmd.Side != 0 || cmd.Up != 0 {
			t.Fatalf("frame %d: %+v", tc.frame, cmd)
		}
	}
	p.update(quake.Snapshot{Map: "test", Frame: 117, Health: 100}, "")
	p.World.Snapshot.Health = -10
	p.World.Snapshot.Frame = 200
	// A new death must get a new delay even if healthy snapshots were processed.
	if p.deathFrame != 0 {
		t.Fatal("healthy update retained death clock")
	}
	if cmd := p.commandAt(quake.UserCmd{}, p.World.Updated); cmd.Buttons != 0 {
		t.Fatal("respawn fired before delay")
	}
}

func TestBunk1RespawnRestartsTraversalAndKeepsOpenedPassages(t *testing.T) {
	t.Setenv("Q2_BUNK1_LIFT_RETURN", "1")
	p := Planner{
		World:               World{Map: "bunk1", Snapshot: quake.Snapshot{Map: "bunk1", Frame: 2195, Health: -4}},
		campaignDestination: "ware1", campaignDependency: &CampaignDependency{DoorModel: 66}, campaignDependencyRetry: 2220,
		bunk1ExplosiveCleared: true, bunk1ForcefieldCleared: true, bunk1ForcefieldCrossed: true,
		bunk1ForcefieldEgressed: true, bunk1CrateRoomReached: true, bunk1CrateLiftOpened: true,
		bunk1DescentDoorOpened: true, bunk1DescentLanded: true, bunk1LavaBridgeCrossed: true,
		bunk1PoolButtonPressed: true, bunk1PoolLiftLanded: true,
	}
	p.update(quake.Snapshot{Map: "bunk1", Frame: 2210, Health: 100, Self: quake.Vec3{-1942.5, 1711.75, -93.875}}, "")
	if p.bunk1DescentLanded || p.bunk1DescentDoorOpened || p.bunk1CrateLiftOpened || p.bunk1CrateRoomReached ||
		p.bunk1ForcefieldCrossed || p.bunk1ForcefieldEgressed || p.campaignDependency != nil || p.campaignDependencyRetry != 0 {
		t.Fatal("respawn retained position or door interaction from the previous life")
	}
	if !p.bunk1ExplosiveCleared || !p.bunk1ForcefieldCleared || !p.bunk1PoolButtonPressed {
		t.Fatal("respawn lost evidence of the permanently opened world geometry")
	}
	if p.bunk1PoolGateReady() || p.bunk1PoolLiftLanded {
		t.Fatal("the opened gate bypassed traversal after respawn")
	}
	p.bunk1LavaBridgeCrossed = true
	p.World.Goal = "reach_level_exit"
	if goal, ok := p.bunk1CrateRoomGoal(p.World.Snapshot); !ok || goal != bunk1PoolLiftStand {
		t.Fatalf("want to resume the route to the lift once across the bridge, got %v and %t", goal, ok)
	}
	p.setMap("test", "")
	if p.bunk1PoolButtonPressed {
		t.Fatal("changed maps with stale pool gate state")
	}
}

func TestUnreachableHealthBudgetAndCooldown(t *testing.T) {
	mate := quake.Vec3{200, 0, 24}
	item := quake.Vec3{60, 0, 15}
	s := quake.Snapshot{Map: "test", Frame: 40, Health: 36, Teammate: &mate, Self: quake.Vec3{0, 0, 24}}
	p := &Planner{World: World{Goal: "recover_health"}}
	target := healthStand(item)
	if got := p.budgetHealthGoal(s, target); got != target {
		t.Fatal("cancelled before budget")
	}
	s.Frame = 65
	if got := p.budgetHealthGoal(s, target); got != mate || p.World.Goal != "follow_teammate" || p.healthAllowed(item, 66) {
		t.Fatal("unreachable pickup retained")
	}
	if !p.healthAllowed(item, 215) {
		t.Fatal("cooldown never expires")
	}
	p.setMap("new", "")
	if !p.healthAllowed(item, 1) {
		t.Fatal("pickup cooldown leaked across maps")
	}
}

func TestHealthChoiceDoesNotDependOnEntityIterationOrder(t *testing.T) {
	mate := quake.Vec3{200, 0, 24}
	a := quake.Object{ID: 2, Class: "item_health", Origin: quake.Vec3{60, 0, 15}}
	b := quake.Object{ID: 3, Class: "item_health", Origin: quake.Vec3{90, 0, 15}}
	p := &Planner{World: World{Map: "test"}}
	for frame := 40; frame < 65; frame++ {
		items := []quake.Object{a, b}
		if frame%2 == 0 {
			items = []quake.Object{b, a}
		}
		p.update(quake.Snapshot{Map: "test", Frame: frame, Health: 36, Teammate: &mate, Pickups: items}, "")
		if p.goalPoint != healthStand(a.Origin) || p.healthAt != 40 {
			t.Fatalf("unstable target at %d: %v, budget %d", frame, p.goalPoint, p.healthAt)
		}
	}
}

func TestHealthTargetSurvivesAcquisitionBoundary(t *testing.T) {
	item := quake.Object{Class: "item_health", Origin: quake.Vec3{299, 0, 15}}
	near := quake.Object{Class: "item_health", Origin: quake.Vec3{20, 0, 15}}
	s := quake.Snapshot{Frame: 40, Pickups: []quake.Object{item}}
	p := &Planner{World: World{Goal: "recover_health"}}
	goal, ok := p.healthGoal(s)
	if !ok {
		t.Fatal("initial pickup not selected")
	}
	p.budgetHealthGoal(s, goal)
	s.Self[0] = -4 // Still visible, but now outside acquisition radius.
	s.Frame++
	s.Pickups = []quake.Object{near, item}
	if got, ok := p.healthGoal(s); !ok || got != goal {
		t.Fatal("movement or a nearer pickup stole the active goal")
	}
	s.Frame = 65
	p.budgetHealthGoal(s, goal)
	if got, ok := p.healthGoal(s); !ok || got != healthStand(near.Origin) {
		t.Fatal("timed-out goal was retained")
	}
	p.healthActive = true
	p.healthTarget = healthStand(near.Origin)
	s.Pickups = nil
	if _, ok := p.healthGoal(s); ok {
		t.Fatal("disappeared pickup retained")
	}
}

func TestBunk1DelaysRepeatedlyUnreachableHealth(t *testing.T) {
	p := &Planner{Campaign: true, campaignDestination: "ware1"}
	s := quake.Snapshot{Map: "bunk1", Frame: 100, Health: 31}
	kit := quake.Vec3{-1472, 760, 15}
	other := quake.Vec3{-1376, 840, 15}
	for _, delay := range []int{150, 300, 600, 600} {
		p.abandonHealthGoal(s, healthStand(kit))
		if p.healthAllowed(kit, s.Frame+delay-1) || !p.healthAllowed(kit, s.Frame+delay) ||
			!p.healthAllowed(other, s.Frame) {
			t.Fatalf("want only the failed kit delayed by %d frames", delay)
		}
		s.Frame += delay
	}
	s.Health = 15
	p.abandonHealthGoal(s, healthStand(kit))
	if !p.healthAllowed(kit, s.Frame+150) {
		t.Fatal("critical health should keep the shorter retry interval")
	}
}
