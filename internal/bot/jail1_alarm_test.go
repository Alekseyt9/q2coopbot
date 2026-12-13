package bot

import (
	"q2coopbot/internal/quake"
	"testing"
)

func TestJail1AlarmOnlyOnPositiveEvidence(t *testing.T) {
	g, n := loadMatrixLevel(t, "jail1")
	s := quake.Snapshot{Map: "jail1", Self: quake.Vec3{-561.375, -928.125, -39.875}, Health: 100, Frame: 25987, OnGround: true}
	goal := quake.Vec3{-2156, 380, -72}
	p := Planner{Campaign: true, Nav: n, routeKnown: true, World: World{Geometry: g}}
	crosses := func(nav *quake.Navigator) bool {
		r, ok := nav.Route(s.Self, goal)
		if !ok {
			t.Fatal("no way around the alarm")
		}
		at := s.Self
		for _, w := range r {
			if jail1AlarmCrossing(at, w.Position, 18) {
				return true
			}
			at = w.Position
		}
		return false
	}
	if !crosses(n) {
		t.Fatal("missing shortcut on original graph")
	}
	s.Beams = []quake.BeamObservation{{ID: 3, Origin: quake.Vec3{-608, -952, -16}, End: quake.Vec3{-608, -776, -16}, Frame: 25986}}
	p.observeJail1Alarm(s)
	if p.jail1Alarm || !p.routeKnown {
		t.Fatal("stale beam changed route")
	}
	s.Beams[0].Frame++
	p.observeJail1Alarm(s)
	if !p.jail1Alarm || p.routeKnown || p.Nav == n || crosses(p.Nav) || !crosses(n) {
		t.Fatal("alarm route was not isolated")
	}
	s.Beams = nil
	p.observeJail1Alarm(s)
	if !p.jail1Alarm {
		t.Fatal("lost alarm when moving out of PVS")
	}
	cmd := quake.UserCmd{Msec: 100, Forward: -300, Buttons: 1}
	brake := p.guardJail1Alarm(s, cmd)
	if brake.Forward < 0 || brake.Buttons != cmd.Buttons || brake.Yaw != cmd.Yaw || brake.Pitch != cmd.Pitch || p.World.Command.MoveSource != "jail1_alarm_brake" {
		t.Fatal("failed to brake", brake)
	}
	cmd.Forward = 300
	if p.guardJail1Alarm(s, cmd) != cmd {
		t.Fatal("blocked retreat")
	}
	s.Self[2] = 88
	cmd.Forward = -300
	if p.guardJail1Alarm(s, cmd) != cmd {
		t.Fatal("blocked upper gallery")
	}
}

func TestJailAndWarehouseSavedProgressIsVisitBound(t *testing.T) {
	g, n := loadMatrixLevel(t, "jail1")
	p := Planner{campaignDestination: "jail2", jail1Alarm: true, jail1Gate: jail1GateProgress{activated: true, required: true, liftMissed: true}, jail1Turbine: jail1TurbineProgress{fuseSeen: true, stopped: true, lastFanFrame: 52}}
	c := p.captureTraversal("jail1")
	if c == nil || c.validate("jail1", "jail2") != nil || c.validate("bunk1", "ware1") == nil {
		t.Fatal("unbound prison receipt")
	}
	q := Planner{Nav: n, World: World{Geometry: g}}
	q.restoreTraversal(c, quake.Snapshot{Map: "jail1"})
	if q.Nav == n || !q.jail1Alarm || !q.jail1Gate.activated || !q.jail1Turbine.stopped || q.jail1Gate.liftMissed || q.jail1Turbine.lastFanFrame != 0 {
		t.Fatal("incorrect durable prison state")
	}
	p.campaignDestination = "ware2"
	p.bunk1Warehouse = bunk1WarehouseProgress{powered: true, liftRunning: true, cubes: 3, liftStill: 45, recall: true}
	c = p.captureTraversal("bunk1")
	if c == nil || c.validate("bunk1", "ware2") != nil || c.validate("bunk1", "ware1") == nil {
		t.Fatal("unbound warehouse return receipt")
	}
	q.restoreTraversal(c, quake.Snapshot{Map: "bunk1"})
	w := q.bunk1Warehouse
	if !w.powered || w.cubes != 3 || !w.liftRunning || w.recall || w.liftStill != 0 {
		t.Fatal("stale moving lift state", w)
	}
}
