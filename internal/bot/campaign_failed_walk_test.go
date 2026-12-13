package bot

import (
	"q2coopbot/internal/quake"
	"testing"
)

func campaignTestDiamond(t *testing.T) *Planner {
	t.Helper()
	n := &quake.Navigator{Areas: make([]quake.Area, 5), Edges: make([][]quake.Edge, 5)}
	for i := 1; i < 5; i++ {
		x := 100 * float64(i)
		n.Areas[i] = quake.Area{Min: quake.Vec3{x - 10, -10, -10}, Max: quake.Vec3{x + 10, 10, 10}, Center: quake.Vec3{x, 0, 0}}
	}
	for _, item := range [][3]int{{1, 2, 1}, {2, 1, 1}, {2, 4, 1}, {1, 3, 3}, {3, 4, 3}} {
		i, j := item[0], item[1]
		n.Edges[i] = append(n.Edges[i], quake.Edge{To: j, Kind: 2, Start: n.Areas[i].Center, End: n.Areas[j].Center, Cost: item[2]})
	}
	s := quake.Snapshot{Map: "base2", Self: n.Areas[1].Center, Health: 100, Frame: 222, OnGround: true, Movers: []quake.Mover{{Model: 19, SolidKnown: true, Solid: 31}}}
	target := n.Areas[4].Center
	route, ok := n.Route(s.Self, target)
	if !ok || route[0].ToArea != 2 {
		t.Fatal("bad test graph")
	}
	return &Planner{Campaign: true, Nav: n, goalPoint: target, routeKnown: true, World: World{Snapshot: s, Goal: "reach_level_exit", Campaign: &CampaignDecision{RouteIndex: 3, State: "approach_exit"}, Route: route}}
}

func TestCampaignWalkFailureDirectedAndReversible(t *testing.T) {
	p := campaignTestDiamond(t)
	s := p.World.Snapshot
	if e := p.rememberFailedWalk(); e == nil || e.From != 1 || e.To != 2 || e.Expires != 522 || p.routeKnown {
		t.Fatal("missing temporary edge", e)
	}
	if e := p.rememberFailedWalk(); e != nil {
		t.Fatal("duplicate added")
	}
	r, ok := p.campaignWalkRoute(p.Nav, s, p.goalPoint)
	if !ok || r[0].ToArea != 3 {
		t.Fatal("did not take alternative", r)
	}
	if next, _ := p.Nav.Route(s.Self, p.goalPoint); next[0].ToArea != 2 {
		t.Fatal("mutated shared graph")
	}
	if rev, _ := p.failedWalks.filtered(p.Nav).Route(p.Nav.Areas[2].Center, s.Self); len(rev) != 2 || rev[0].ToArea != 1 {
		t.Fatal("lost reverse edge")
	}
	p.World.Route = r
	if e := p.rememberFailedWalk(); e != nil {
		t.Fatal("blocked last reachable path", e)
	}
	s.Frame = 521
	s.Movers = nil
	p.refreshFailedWalks(s, p.goalPoint)
	if p.failedWalks == nil {
		t.Fatal("PVS loss cancelled temporary detour")
	}
	p.routeKnown = true
	s.Frame++
	p.refreshFailedWalks(s, p.goalPoint)
	if p.failedWalks != nil || p.routeKnown {
		t.Fatal("failed to invalidate expired detour")
	}
}

func TestCampaignWalkFailureInvalidatesWithWorld(t *testing.T) {
	for _, name := range []string{"map", "rewind", "door", "button", "target", "visit", "death", "pickup"} {
		t.Run(name, func(t *testing.T) {
			p := campaignTestDiamond(t)
			if p.rememberFailedWalk() == nil {
				t.Fatal("failed to remember walk")
			}
			s := p.World.Snapshot
			switch name {
			case "map":
				s.Map = "base3"
			case "rewind":
				s.Frame--
			case "door":
				s.Movers[0].Origin[2] = 16
			case "button":
				p.World.Campaign.State = "release_door"
			case "target":
				p.goalPoint[0] += 20
			case "visit":
				p.World.Campaign.RouteIndex++
			case "death":
				s.Health = 0
			case "pickup":
				p.World.Goal = "recover_health"
			}
			p.refreshFailedWalks(s, p.goalPoint)
			if p.failedWalks != nil {
				t.Fatal("stale block")
			}
		})
	}
}

func TestCampaignWalkFailureRequiresConfirmedRoute(t *testing.T) {
	for _, name := range []string{"custom", "ladder", "jump", "lift", "air", "same", "nearby", "mandatory", "dependency"} {
		t.Run(name, func(t *testing.T) {
			p := campaignTestDiamond(t)
			switch name {
			case "custom":
				p.World.Route[0].Position[0] += 1
			case "ladder":
				p.World.Route[0].Kind = 6
			case "jump":
				p.World.Route[0].Kind = 4
			case "lift":
				p.World.Route[0].Kind = 11
			case "air":
				p.World.Snapshot.OnGround = false
			case "same":
				p.World.Route[0].ToArea = 1
			case "nearby":
				p.World.Snapshot.Self[0] += 20
			case "mandatory":
				p.Nav.Edges[1] = p.Nav.Edges[1][:1]
			case "dependency":
				p.campaignDependency = &CampaignDependency{}
			}
			if p.rememberFailedWalk() != nil || p.failedWalks != nil || !p.routeKnown {
				t.Fatal("blocked an ineligible route")
			}
		})
	}
}

func TestCampaignWalkFailureOnlyAfterQuietTimeout(t *testing.T) {
	for _, active := range []bool{false, true} {
		p := campaignTestDiamond(t)
		c := Client{planner: p, travelRecovery: active}
		for i := 0; i <= 150; i++ {
			e := c.observeTravel(quake.UserCmd{Msec: 100, Forward: 85})
			if i < 150 && p.failedWalks != nil {
				t.Fatal("premature block")
			}
			if i == 150 && (e == nil || e.Threshold != 150 || (e.AvoidedWalk != nil) != active) {
				t.Fatal("wrong stall action", e)
			}
			p.World.Snapshot.Frame++
		}
	}
}
