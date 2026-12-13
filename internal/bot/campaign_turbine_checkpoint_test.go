package bot

import (
	"testing"

	"q2coopbot/internal/quake"
)

func TestTurbineCheckpointOnlyInVerifiedSubmergedWindow(t *testing.T) {
	g, n := loadMatrixLevel(t, "jail1")
	s := quake.Snapshot{Map: "jail1", Self: quake.Vec3{-1638.875, -1358.125, -342.5}, Frame: 46552, Health: 72, Gravity: 800, PMStateKnown: true, Movers: []quake.Mover{{ID: 91, Model: 26, SolidKnown: true, Solid: 31, Origin: quake.Vec3{-1632, -1334, -332}}}}
	p := &Planner{Campaign: true, CampaignRoute: []string{"jail1", "jail2"}, Nav: n, campaignMap: "jail1", campaignDestination: "jail2", jail1Turbine: jail1TurbineProgress{stopped: true, fuseSeen: true}, World: World{Geometry: g, Snapshot: s, Goal: "reach_level_exit"}}
	w := &CampaignCaptureWindow{RouteIndex: 0, Milestone: "jail1_turbine"}
	c := Client{planner: p, testCampaignCaptureWindow: w, testHoldPositionMap: s.Map}
	if w.validate(p.CampaignRoute, s.Map) != nil || w.validate([]string{"jail1", "jail3"}, s.Map) == nil || !c.shouldHoldOnMap() {
		t.Fatal("missing verified submerged checkpoint window")
	}
	if _, err := p.CaptureCheckpoint(); err == nil {
		t.Fatal("ordinary capture accepted a swimmer")
	}
	w.Milestone = ""
	if c.shouldHoldOnMap() {
		t.Fatal("ordinary source hold accepted a swimmer")
	}
	w.Milestone = "jail1_turbine"
	for _, change := range []func(*quake.Snapshot){
		func(x *quake.Snapshot) { x.Movers = nil }, func(x *quake.Snapshot) { x.Self[2] = 16 }, func(x *quake.Snapshot) { x.PMTime = 1 }, func(x *quake.Snapshot) { x.Health = 0 },
	} {
		p.World.Snapshot = s
		change(&p.World.Snapshot)
		if c.shouldHoldOnMap() {
			t.Fatal("stale or invalid player state accepted")
		}
	}
	p.World.Snapshot = s
	p.jail1Turbine.stopped = false
	if c.shouldHoldOnMap() {
		t.Fatal("running fan accepted")
	}
	p.jail1Turbine.stopped = true
	cp, err := p.capturePlannerCheckpoint(true)
	if err != nil || !cp.TurbineSwim {
		t.Fatal("capture", err)
	}
	const root = "../../workspace/runtime/q2go/baseq2"
	fresh := Planner{Campaign: true, CampaignRoute: p.CampaignRoute}
	if err = fresh.RestoreCheckpoint(cp, s, root); err == nil {
		t.Fatal("ordinary resume accepted diagnostic swimmer")
	}
	stale := s
	stale.Movers = nil
	other := fresh
	if err = other.restorePlannerCheckpoint(cp, stale, root, true); err == nil {
		t.Fatal("resume accepted missing fan")
	}
	if err = fresh.restorePlannerCheckpoint(cp, s, root, true); err != nil || !fresh.jail1Turbine.stopped {
		t.Fatal("restore", err)
	}
	cp.Campaign.Traversal.Jail1.FuseSeen = false
	if cp.validate("jail1") == nil {
		t.Fatal("accepted inconsistent fuse evidence")
	}
}
