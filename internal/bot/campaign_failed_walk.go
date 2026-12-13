package bot

import "q2coopbot/internal/quake"

type campaignWalkEdge struct {
	From    int `json:"from"`
	To      int `json:"to"`
	Expires int `json:"expires"`
}

type campaignWalkMemory struct {
	nav                  *quake.Navigator
	level, state         string
	visit, frame, opened int
	target               quake.Vec3
	movers               []quake.Mover
	edges                []campaignWalkEdge
}

// Invalidate a workaround as soon as the objective changes or we observe a
// door or platform in a different pose. A brush leaving PVS is not evidence
// that it has moved. The frame limit also covers unobserved changes.
func (p *Planner) refreshFailedWalks(s quake.Snapshot, goal quake.Vec3) {
	m, d := p.failedWalks, p.World.Campaign
	if m == nil {
		return
	}
	clear := func() {
		p.failedWalks = nil
		if p.elevator == nil && p.jump == nil && p.bridgeLink == nil {
			p.routeKnown = false
		}
	}
	if !p.Campaign || m.nav != p.Nav || m.level != s.Map || d == nil || d.RouteIndex != m.visit || d.State != m.state ||
		s.Health <= 0 || s.Frame < m.frame || goal != m.target || len(p.campaignOpenedDoors) != m.opened || p.World.Goal != "reach_level_exit" {
		clear()
		return
	}
	for _, old := range m.movers {
		for _, curr := range s.Movers {
			if old.Model == curr.Model && (old.Origin != curr.Origin || old.Angles != curr.Angles || old.Solid != curr.Solid || old.SolidKnown != curr.SolidKnown) {
				clear()
				return
			}
		}
	}
	m.frame = s.Frame
	live := m.edges[:0]
	for _, e := range m.edges {
		if s.Frame < e.Expires {
			live = append(live, e)
		}
	}
	if len(live) == 0 {
		clear()
		return
	}
	m.edges = live
}

// Record only a directed, current-area walk actually present in the AAS.
// Never infer a bad edge from an approximate nearest area, a custom point,
// a mandatory jump, a controller interaction or a passenger on a lift.
func (p *Planner) rememberFailedWalk() *campaignWalkEdge {
	w := p.World
	s, d := w.Snapshot, w.Campaign
	if !p.Campaign || p.Nav == nil || d == nil || d.Dependency != nil || d.Button != nil || w.Goal != "reach_level_exit" ||
		!s.OnGround || s.Ducked || s.Health <= 0 || s.Teammate != nil || p.elevator != nil || p.button != nil || p.jump != nil ||
		p.bridgeLink != nil || p.campaignDependency != nil || p.campaignUnitTrip != nil ||
		len(w.Route) == 0 || w.Route[0].Kind != 2 || w.Route[0].ToArea < 1 {
		return nil
	}
	point := w.Route[0]
	from := p.Nav.ExactAreaFor(s.Self)
	if from <= 0 || from >= len(p.Nav.Edges) || from == point.ToArea {
		return nil
	}
	match := false
	for _, e := range p.Nav.Edges[from] {
		if e.To == point.ToArea && e.Kind == 2 && (point.Position == e.Start || point.Position == e.End) {
			match = true
			break
		}
	}
	if !match {
		return nil
	}
	p.refreshFailedWalks(s, p.goalPoint)
	memory := campaignWalkMemory{nav: p.Nav, level: s.Map, visit: d.RouteIndex, state: d.State, frame: s.Frame, target: p.goalPoint, opened: len(p.campaignOpenedDoors), movers: append([]quake.Mover(nil), s.Movers...)}
	if p.failedWalks != nil {
		for _, prev := range p.failedWalks.edges {
			if prev.From == from && prev.To == point.ToArea {
				return nil
			}
			memory.edges = append(memory.edges, prev)
		}
	}
	blocked := campaignWalkEdge{From: from, To: point.ToArea, Expires: s.Frame + 300}
	memory.edges = append(memory.edges, blocked)
	if len(memory.edges) > 3 {
		memory.edges = memory.edges[len(memory.edges)-3:]
	}
	// Prove the filtered graph still reaches the target. Reuse door filters
	// and leave a sole path intact, even if its local movement needs repair.
	if _, ok := memory.filtered(p.campaignDependencyNavigator(s)).Route(s.Self, p.goalPoint); !ok {
		return nil
	}
	p.failedWalks = &memory
	p.routeKnown = false
	p.cornerDetour = nil
	return &blocked
}

func (m *campaignWalkMemory) filtered(nav *quake.Navigator) *quake.Navigator {
	n := *nav
	n.Edges = append([][]quake.Edge(nil), nav.Edges...)
	for _, blocked := range m.edges {
		if blocked.From <= 0 || blocked.From >= len(n.Edges) {
			continue
		}
		out := n.Edges[blocked.From]
		keep := make([]quake.Edge, 0, len(out))
		for _, e := range out {
			if e.To != blocked.To || e.Kind != 2 {
				keep = append(keep, e)
			}
		}
		n.Edges[blocked.From] = keep
	}
	return &n
}

func (p *Planner) campaignWalkRoute(nav *quake.Navigator, s quake.Snapshot, goal quake.Vec3) ([]quake.Waypoint, bool) {
	nav = p.jail1BarsRoute(nav, s)
	if m := p.failedWalks; m != nil {
		if path, ok := m.filtered(nav).Route(s.Self, goal); ok {
			return path, true
		}
	}
	return nav.Route(s.Self, goal)
}
