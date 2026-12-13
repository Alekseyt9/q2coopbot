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
