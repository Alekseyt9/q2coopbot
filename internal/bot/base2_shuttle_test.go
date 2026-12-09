package bot

import (
	"os"
	"testing"
	"time"

	"q2coopbot/internal/quake"
)

func TestBase2CampaignRouteAvoidsUnsupportedEastLedge(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	const aas = root + "/maps/base2.aas"
	if _, err := os.Stat(aas); os.IsNotExist(err) {
		t.Skip("requires base2 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "base2")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(aas)
	if err != nil {
		t.Fatal(err)
	}
	removeBase2UnsupportedLedgeReaches(nav, &g)
	from, exit := quake.Vec3{465.125, 361.5, 20.125}, quake.Vec3{-132, -784, 8.125}
	route, ok := nav.Route(from, exit)
	if !ok || len(route) == 0 || route[0].ToArea != 1293 {
		t.Fatalf("want the route toward the supported west ledge, got %v (%t)", route, ok)
	}
	for _, step := range route {
		if step.ToArea == 1292 {
			t.Fatalf("route still crosses the unsupported east ledge: %v", step)
		}
	}
}

func TestBase2ShuttleRouteAndButtons(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	const aas = assets + "/maps/base2.aas"
	if _, err := os.Stat(aas); os.IsNotExist(err) {
		t.Skip("requires base2 BSP/AAS")
	}
	g, err := quake.LoadMap(assets, "base2")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(aas)
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{Campaign: true, CampaignRoute: []string{"base2", "bunk1"}, Nav: nav, World: World{Geometry: &g, Goal: "reach_level_exit"}}
	s := quake.Snapshot{Map: "base2", Self: quake.Vec3{8, -800, 8.125}, Health: 49, OnGround: true, PMStateKnown: true, PMFlags: 4, Gravity: 800}
	goal, ok := p.campaignGoal(s)
	if !ok || p.World.Campaign.State != "release_base2_shuttle_doors" {
		t.Fatalf("expected the shuttle release objective, got %+v", p.World.Campaign)
	}
	if _, ok := nav.Route(s.Self, goal); !ok {
		t.Fatalf("no route from the return spawn to the release point %v", goal)
	}
	s.Self = quake.Vec3{-113, -771.75, 8.125}
	s.SelfVelocity = quake.Vec3{-164.75, -134, 0}
	retreat := quake.UserCmd{Pitch: -380, Yaw: 10015, Forward: -259, Side: -143, Msec: 100, Buttons: 1}
	if move, ok := p.avoidBase2ShuttleBacktrack(s, retreat); !ok || move.Buttons != retreat.Buttons || move.Yaw != retreat.Yaw || move.Pitch != retreat.Pitch {
		t.Fatalf("expected to steer away from the return trigger while keeping the shot, got %+v and %t", move, ok)
	}
	s.SelfVelocity = quake.Vec3{}
	s.Self = quake.Vec3{20.875, -759.125, 8.125}
	p.World.Route = []quake.Waypoint{{Position: quake.Vec3{21.1, -771, 8}, Kind: 2, ToArea: 2604}}
	p.World.Command.MoveLimitReason = "static_hull_blocked"
	blocked := quake.UserCmd{Pitch: -1066, Yaw: 11006, Buttons: 1, Msec: 100}
	if got := p.base2ShuttleCombatStep(s, blocked); got == blocked || got.Pitch != blocked.Pitch || got.Yaw != blocked.Yaw || got.Buttons != blocked.Buttons {
		t.Fatalf("expected a verified route step away from the wall without changing the shot, got %+v", got)
	}
	clear := true
	s.Enemies = []quake.Object{{ID: 217, Class: "monster_infantry", Origin: quake.Vec3{120, -759, 8}, ClearShot: &clear}}
	if got := p.base2ShuttleCombatStep(s, blocked); got != blocked {
		t.Fatalf("route step displaced a visible fight, got %+v", got)
	}
	s.Enemies[0].Origin = quake.Vec3{400, -759, 8}
	if got := p.base2ShuttleCombatStep(s, blocked); got == blocked || got.Pitch != blocked.Pitch || got.Yaw != blocked.Yaw || got.Buttons != blocked.Buttons {
		t.Fatalf("distant enemy prevented a checked step with aim and fire preserved: %+v", got)
	}
	s.Enemies = nil
	cmd := quake.UserCmd{Msec: 100, Buttons: 1}
	s.Self = quake.Vec3{-78.75, -852.875, 8.125}
	if move, ok := p.base2ShuttleStep(s, cmd); !ok || move.Up >= 0 || move.Buttons != cmd.Buttons {
		t.Fatalf("expected a crouched rejoin step from the observed return pocket, got %+v", move)
	}
	s.Ducked, s.PMFlags = true, 5
	for _, origin := range []quake.Vec3{{291.875, -857.125, 24.125}, {288.875, -696.25, 24.125}} {
		s.Self, p.routeKnown = origin, true
		if move, ok := p.base2ShuttleStep(s, cmd); !ok || move.Forward >= 0 || move.Up >= 0 || move.Buttons != cmd.Buttons || p.routeKnown {
			t.Fatalf("expected to crouch west off the shuttle hallway lip at %v, got %+v and %t", origin, move, ok)
		}
	}
	s.Self = quake.Vec3{288.5, -786.625, 24.125}
	s.Movers = []quake.Mover{{Model: 18, Solid: 31, SolidKnown: true},
		{Model: 49, Solid: 31, SolidKnown: true, Origin: quake.Vec3{256, -800, -9}}}
	p.World.Navigation = "unreachable"
	if move, ok := p.base2ShuttleStep(s, cmd); !ok || move.Forward >= 0 || move.Up >= 0 {
		t.Fatalf("want a crouched rejoin onto the adjacent floor at the same height, got %+v and %t", move, ok)
	}
	s.Movers = nil
	s.Ducked, s.PMFlags = false, 4
	lower := s
	lower.Self, lower.Health = quake.Vec3{413.875, -937.75, -103.875}, 65
	p.World.Snapshot, p.World.Navigation, p.goalPoint = lower, "unreachable", goal
	if _, ok := p.base2ShuttleStep(lower, cmd); !ok || p.jump == nil || !p.jump.drop ||
		p.jump.landing[1] <= lower.Self[1] || p.jump.expectedDamage != 0 {
		t.Fatalf("want a verified northward drop from the isolated shelf, got %+v %t", p.jump, ok)
	}
	p.jump, p.World.Navigation = nil, ""
	for _, model := range []int{54, 55, 56, 57, 59} {
		s.Movers = append(s.Movers, quake.Mover{ID: model, Model: model, Solid: 31, SolidKnown: true})
	}
	s.Self = quake.Vec3{590.875, -1887.75, 24.125}
	p.campaignGoal(s)
	if p.World.Campaign.Preparation == nil || !p.preparingForExit(s) {
		t.Fatal("the shuttle exit did not start supply preparation")
	}
	p.World.Goal = "recover_health"
	if move, ok := p.base2ShuttleStep(s, cmd); ok || move != cmd {
		t.Fatalf("the shuttle button interrupted health recovery, got %+v and %t", move, ok)
	}
	p.World.Goal = "reach_level_exit"
	if move, ok := p.base2ShuttleStep(s, cmd); !ok || move.Forward <= 0 || move.Buttons != cmd.Buttons {
		t.Fatalf("expected to move toward the release button, got %+v", move)
	}
	s.Movers[1].Origin[1], s.Movers[2].Origin[1] = -66, 66
	s.Self = quake.Vec3{821.125, -1760.5, 24.125}
	if _, ok := p.campaignGoal(s); !ok || p.World.Campaign.State != "approach_base2_shuttle" {
		t.Fatalf("expected the shuttle objective after both doors opened, got %+v", p.World.Campaign)
	}
	if move, ok := p.base2ShuttleStep(s, cmd); !ok || move.Forward <= 0 || move.Buttons != cmd.Buttons {
		t.Fatalf("expected to move into contact with the exit button, got %+v", move)
	}
}

func TestBase2ShuttlePlansJumpFromReturnLedge(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	nav, err := quake.LoadAAS(assets + "/maps/base2.aas")
	if os.IsNotExist(err) {
		t.Skip("requires base2 BSP/AAS")
	}
	if err != nil {
		t.Fatal(err)
	}
	g, err := quake.LoadMap(assets, "base2")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base2", Self: quake.Vec3{469.125, 352.125, 20.125}, OnGround: true, Health: 28}
	p := Planner{Nav: nav, World: World{Geometry: &g, Goal: "reach_level_exit",
		Route: []quake.Waypoint{{Kind: 5, Jump: true, ToArea: 1293}}}}
	if !p.planBase2ShuttleWestLedgeJump(s) || p.jump == nil || p.jump.landing[1] != 245 {
		t.Fatalf("expected a verified jump to the center of the west ledge, got %+v", p.jump)
	}
	now := time.Now()
	s.Frame = 4507
	p.jump = nil
	p.campaignDestination = "base3"
	p.hasGoal = true
	p.goalPoint = quake.Vec3{-148, -800, 0}
	p.World.Map, p.World.Navigation, p.World.Updated, p.World.Snapshot = s.Map, "ready", now, s
	p.World.Route[0].Position = quake.Vec3{449, 337, 20}
	move := p.commandAt(quake.UserCmd{}, now)
	if p.jump == nil || p.jump.landing != (quake.Vec3{391, 245, 20.125}) || move.Forward == 0 && move.Side == 0 {
		t.Fatalf("the base3 exit route should start the verified west ledge jump, got %+v, %+v", p.jump, move)
	}
}

func TestBase2WestJumpLedgeExitPreservesAim(t *testing.T) {
	const assets = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(assets + "/maps/base2.aas"); os.IsNotExist(err) {
		t.Skip("requires base2 BSP")
	}
	g, err := quake.LoadMap(assets, "base2")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{campaignDestination: "base3", World: World{Geometry: &g, Goal: "reach_level_exit",
		Route: []quake.Waypoint{{Kind: 2, ToArea: 1230}}}}
	s := quake.Snapshot{Map: "base2", Self: quake.Vec3{382.25, 254, 20.125}, OnGround: true,
		Health: 100, Gravity: 800, PMStateKnown: true, PMFlags: 4}
	fire := quake.UserCmd{Msec: 100, Pitch: -200, Yaw: -16384, Forward: -300, Buttons: 1}
	p.jump = &jumpFlight{airborne: true, landing: base2WestJumpLanding}
	move, ok := p.base2LeaveWestJumpLedge(s, fire)
	if !ok || p.jump != nil || move.Forward <= 0 || move.Yaw != fire.Yaw || move.Pitch != fire.Pitch || move.Buttons != fire.Buttons {
		t.Fatalf("want movement toward the landing exit while firing, got %+v, %t", move, ok)
	}
	s.Self = quake.Vec3{403.5, 212, 20.125}
	if move, ok := p.base2LeaveWestJumpLedge(s, fire); !ok || move.Forward <= 0 || !p.ware1StepUpClear(s, move) {
		t.Fatalf("want a verified step over the riser, got %+v, %t", move, ok)
	}
}
