package bot

import (
	"os"
	"testing"

	"q2coopbot/internal/quake"
)

func TestTravelRecoveryShuttle(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/base2.aas"); os.IsNotExist(err) {
		t.Skip("requires base2 map")
	}
	g, err := quake.LoadMap(root, "base2")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(root + "/maps/base2.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base2", Frame: 2153, Self: quake.Vec3{730.875, -1204.25, 24.125}, Health: 15, Gravity: 800, OnGround: true, PMStateKnown: true, PMFlags: 4, Movers: []quake.Mover{{ID: 332, Model: 45, SolidKnown: true, Solid: 31}}}
	route, ok := nav.Route(s.Self, quake.Vec3{596, -1888, 24.125})
	if !ok {
		t.Fatal("route missing")
	}
	p := Planner{Nav: nav, World: World{Geometry: &g, Snapshot: s, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: "release_base2_shuttle_doors", RouteIndex: 3}, Route: route, Command: CommandDecision{MoveLimitReason: "static_hull_blocked"}}}
	c := Client{planner: &p, travelRecovery: true}
	cmd := quake.UserCmd{Msec: 100, Yaw: 3557}
	for len(p.World.Route) > 0 && quake.Horizontal(s.Self, p.World.Route[0].Position) <= 10 {
		p.World.Route = p.World.Route[1:]
	}
	if len(p.World.Route) == 0 || p.World.Route[0].ToArea != 2843 {
		t.Fatal("missing recorded approach to area 2843")
	}
	if _, ok := p.leaveStaticOverlap(quake.UserCmd{Msec: 25}); ok {
		t.Fatal("altered short step")
	}
	p.World.Snapshot.CollisionBodies = []quake.Object{{Origin: s.Self, Solid: 2 | (3 << 5) | (8 << 10)}}
	if _, ok := p.leaveStaticOverlap(cmd); ok {
		t.Fatal("crossed a solid body")
	}
	p.World.Snapshot = s
	for i := 0; i < 45; i++ {
		got := c.recoverTravel(cmd)
		if got != cmd {
			if i != 31 || got.Buttons != cmd.Buttons || got.Yaw != cmd.Yaw || p.World.Command.MoveSource != "campaign_overlap_exit" {
				t.Fatal(i, got)
			}
			step := predictCombatGroundStep(s, got)
			end := s.Self
			end[0] += step.Displacement[0]
			end[1] += step.Displacement[1]
			if !g.PlayerMoveClear(end, end) {
				t.Fatal("still in wall", end)
			}
			return
		}
		c.observeTravel(cmd)
		p.World.Snapshot.Frame++
	}
	t.Fatal("no recovery")
}

func travelSample() CampaignProgressFrame {
	return CampaignProgressFrame{Snapshot: quake.Snapshot{Map: "base2", Health: 15, OnGround: true}, Spawn: 12, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: "release_base2_shuttle_doors", RouteIndex: 3}, Decision: CommandDecision{MoveLimitReason: "static_hull_blocked"}, Command: quake.UserCmd{Msec: 100}}
}

func TestCampaignFrameBudgetSurvivesTransfersAndNetworkGaps(t *testing.T) {
	c := Client{firstMoveFrame: 5, lastMoveFrame: 32}
	c.combatControl.campaignEvaluation = true
	for _, sample := range [][3]int{{25, 100, 0}, {25, 107, 7}, {25, 107, 7}, {26, 1, 7}, {26, 31, 37}, {27, 1, 37}, {27, 2, 38}} {
		c.campaignClock.record(sample[0], sample[1])
		if c.budgetFrames() != sample[2] {
			t.Fatal(sample, c.budgetFrames())
		}
	}
	c.combatControl.campaignEvaluation = false
	if c.budgetFrames() != 27 {
		t.Fatal("changed ordinary per-map budget")
	}
}

func TestBlockedWalkRequiresQuietContactAndPreservesView(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	for _, tt := range []struct {
		name                   string
		self, velocity, target quake.Vec3
		yaw, delta, forward    int16
	}{
		{"lab", quake.Vec3{-736.125, 733.125, 16.125}, quake.Vec3{}, quake.Vec3{-640, 734.9, 16}, 2523, -2330, 400},
		{"lab", quake.Vec3{-1184.75, 367.875, 16.125}, quake.Vec3{}, quake.Vec3{-1185, 374, 24}, 22370, -5986, 80},
		{"waste1", quake.Vec3{-1472, -812, -599.875}, quake.Vec3{80, 0, 0}, quake.Vec3{-1376, -813.1, -600}, -757, 757, 80},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := os.Stat(root + "/maps/" + tt.name + ".aas"); os.IsNotExist(err) {
				t.Skip("requires local maps")
			}
			g, err := quake.LoadMap(root, tt.name)
			if err != nil {
				t.Fatal(err)
			}
			nav, err := quake.LoadAAS(root + "/maps/" + tt.name + ".aas")
			if err != nil {
				t.Fatal(err)
			}
			s := quake.Snapshot{Map: tt.name, Self: tt.self, SelfVelocity: tt.velocity, Health: 100, OnGround: true, Gravity: 800, PMStateKnown: true, PMFlags: 4}
			s.DeltaAngles[1] = tt.delta
			cmd := quake.UserCmd{Msec: 100, Yaw: tt.yaw, Forward: tt.forward}
			p := Planner{Campaign: true, Nav: nav, World: World{Geometry: &g, Snapshot: s, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: "approach_exit"}, Command: CommandDecision{MoveSource: "route"}, Route: []quake.Waypoint{{Kind: 2, Position: tt.target}}}}
			c := Client{planner: &p, travelRecovery: true}
			for i := 0; i <= 30; i++ {
				if got := c.recoverTravel(cmd); got != cmd {
					t.Fatalf("early intervention at %d", i)
				}
				c.observeTravel(cmd)
				p.World.Snapshot.Frame++
			}
			v := true
			p.World.Snapshot.Enemies = []quake.Object{{ClearShot: &v}}
			if c.recoverTravel(cmd) != cmd {
				t.Fatal("intervened in combat")
			}
			p.World.Snapshot.Enemies = nil
			got := c.recoverTravel(cmd)
			if got == cmd || got.Yaw != cmd.Yaw || got.Pitch != cmd.Pitch || p.World.Command.MoveSource != "campaign_blocked_walk" || p.World.Command.MovePoint == nil {
				t.Fatal("no checked escape", got)
			}
			at := *p.World.Command.MovePoint
			if quake.Horizontal(s.Self, at) < 6 || !g.PlayerMoveClear(s.Self, at) {
				t.Fatalf("unusable step to %v", at)
			}
		})
	}
}

func TestCampaignProgressDistinguishesOccludedActors(t *testing.T) {
	f := travelSample()
	visible := false
	f.Enemies = []quake.Object{{ID: 7, ClearShot: &visible}}
	f.Decision = CommandDecision{MoveSource: "none", LimitReason: "no_movement_goal"}
	var w CampaignProgress
	var last *CampaignStall
	for i := 1; i <= 151; i++ {
		f.Frame = i
		last = w.Observe(f)
	}
	if last == nil || last.Reason != "no_movement_goal" {
		t.Fatal("missed blocked shelf", last)
	}
	visible = true
	if _, ok := f.travel(); ok {
		t.Fatal("counted visible opponent as quiet travel")
	}
}

func TestCampaignProgressUnreachableSuppliesDoNotResetStationaryTime(t *testing.T) {
	var w CampaignProgress
	f := travelSample()
	f.Decision.MoveLimitReason = "no_verified_landing"
	var last *CampaignStall
	for tick := 0; tick <= 600; tick++ {
		f.Frame = 9375 + tick
		f.Goal = "reach_level_exit"
		if tick%300 < 25 {
			f.Goal = "recover_health"
		} else if tick%300 >= 270 {
			f.Goal = "collect_item"
		}
		last = w.Observe(f)
	}
	if last == nil || last.Threshold != 600 || last.Frames != 600 {
		t.Fatal("missed repeated blocked kit detours", last)
	}
	f.Frame++
	f.Health += 10
	if w.Observe(f) != nil || w.since != f.Frame {
		t.Fatal("real pickup must clear the timer")
	}
}

func TestCampaignProgressEscalation(t *testing.T) {
	var w CampaignProgress
	f := travelSample()
	want := []int{30, 80, 150, 300, 600}
	for i := 0; i < 3000; i++ {
		f.Frame = 2153 + i
		e := w.Observe(f)
		if len(want) > 0 && i == want[0] {
			if e == nil || e.Frames != i || e.Threshold != i || e.Kind != "stationary" || e.Visit != 3 {
				t.Fatal(i, e)
			}
			want = want[1:]
		} else if e != nil {
			t.Fatal(i, e)
		}
		if w.Observe(f) != nil {
			t.Fatal("duplicate observation advanced progress")
		}
	}
}
func TestCampaignProgressInterruptions(t *testing.T) {
	for name, change := range map[string]func(*CampaignProgressFrame){
		"death":        func(f *CampaignProgressFrame) { f.Health = 0 },
		"health":       func(f *CampaignProgressFrame) { f.Health++ },
		"intermission": func(f *CampaignProgressFrame) { f.PMType = 4 },
		"mechanism":    func(f *CampaignProgressFrame) { f.Campaign.Button = &CampaignButtonDecision{} },
		"lift":         func(f *CampaignProgressFrame) { f.Elevator = "ride" },
		"enemy":        func(f *CampaignProgressFrame) { f.Enemies = []quake.Object{{ID: 1}} },
		"fire":         func(f *CampaignProgressFrame) { f.Command.Buttons = 1 },
		"goal":         func(f *CampaignProgressFrame) { f.Campaign.State = "approach_exit" },
		"spawn":        func(f *CampaignProgressFrame) { f.Spawn++ },
		"return":       func(f *CampaignProgressFrame) { f.Campaign.RouteIndex++ },
		"map":          func(f *CampaignProgressFrame) { f.Map = "base3" },
		"door":         func(f *CampaignProgressFrame) { f.Decision.MoveLimitReason = "dynamic_door_blocked" },
		"gap":          func(f *CampaignProgressFrame) { f.Frame += 20 },
	} {
		t.Run(name, func(t *testing.T) {
			var w CampaignProgress
			for i := 1; i <= 55; i++ {
				f := travelSample()
				f.Frame = i
				if i == 30 {
					change(&f)
				}
				if e := w.Observe(f); e != nil {
					t.Fatal(e)
				}
			}
		})
	}
}
func TestCampaignProgressLoopAndForwardTravel(t *testing.T) {
	var w CampaignProgress
	f := travelSample()
	f.Decision.MoveLimitReason = ""
	for i := 1; i <= 100; i++ {
		f.Frame = i
		f.Self[0] = float64(i%2) * 48
		e := w.Observe(f)
		if i == 82 {
			if e == nil || e.Kind != "loop" || e.Threshold != 80 {
				t.Fatal(e)
			}
		} else if e != nil {
			t.Fatal(i, e)
		}
	}
	for i := 101; i <= 1000; i++ {
		f.Frame = i
		f.Self[0] = float64(i) * 5
		if e := w.Observe(f); e != nil {
			t.Fatal("uninterrupted travel", e)
		}
	}
}
