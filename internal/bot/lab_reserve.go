package bot

import "q2coopbot/internal/quake"

// If the entry cab was left at the bottom, an injured player may be
// unable to afford the fall. Search nearby rooms with health spawns.
// Static placement is an invitation to check the room, never evidence
// that the pickup is still present or that health has actually increased.
type labReserveSearch struct {
	checked           []quake.Vec3
	goal              quake.Vec3
	started, arrived  int
	active, exhausted bool
}

func (p *Planner) labRecoveryGoal(s quake.Snapshot) (quake.Vec3, bool) {
	v := &p.labReserve
	if s.Map != "lab" || s.Teammate != nil || s.Health <= 0 || s.Health >= 59 || s.Self[2] < -120 || p.Nav == nil || !p.World.Geometry.MovementComplete() || s.Frame < v.started {
		*v = labReserveSearch{}
		return quake.Vec3{}, false
	}
	if v.active {
		if quake.Distance(s.Self, v.goal) < 36 && v.arrived == 0 {
			v.arrived = s.Frame
		}
		if s.Frame-v.started < 360 && (v.arrived == 0 || s.Frame-v.arrived < 12) {
			return v.goal, true
		}
		v.active = false
		v.checked = append(v.checked, v.goal)
	}
	if v.exhausted || !s.OnGround || !labEntryFreight.near(s) || s.Self[2] < 12 || s.Self[2] > 32 {
		return quake.Vec3{}, false
	}
	m, ok := labEntryFreight.observe(s)
	if !ok || m.Origin[2] != 1 {
		return quake.Vec3{}, false
	}
	best := 1e9
	g := p.World.Geometry
	for _, e := range g.Entities {
		if e.Class != "item_health" && e.Class != "item_health_large" || e.Origin[2] < -80 || e.SpawnFlags&512 != 0 {
			continue
		}
		at := e.Origin
		at[2] += 24
		drop, ok := g.GroundDrop(at, 96)
		if !ok {
			continue
		}
		at[2] -= drop - .25
		skip := false
		for _, old := range v.checked {
			if quake.Distance(old, at) < 69 {
				skip = true
				break
			}
		}
		if skip || g.PlayerTouchesHazard(at) {
			continue
		}
		r, ok := p.Nav.Route(s.Self, at)
		if !ok {
			continue
		}
		if _, ok := p.Nav.Route(at, labEntryFreight.landing(false)); !ok {
			continue
		}
		prev, cost := s.Self, 0.
		for _, wp := range r {
			if wp.Position[2] < -100 || g.PlayerTouchesHazard(wp.Position) || g.LaserMoveHazard(prev, wp.Position) {
				skip = true
				break
			}
			cost += quake.Distance(prev, wp.Position)
			prev = wp.Position
		}
		cost += quake.Distance(prev, at)
		if !skip && cost < best {
			v.goal, best = at, cost
			v.active = true
		}
	}
	v.started, v.arrived = s.Frame, 0
	v.exhausted = !v.active
	return v.goal, v.active
}
