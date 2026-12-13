package bot

import (
	"math"
	"os"

	"q2coopbot/internal/quake"
)

// A same-map death does not invalidate the last visual observation. This
// target is a rendezvous point, never a fabricated visible player entity.
type respawnRegroup struct {
	entity int
	target quake.Vec3
}

func (p *Planner) observeRespawnRegroup(previous, s quake.Snapshot) {
	if previous.Frame > 0 && (previous.Map != s.Map || s.Frame < previous.Frame) {
		p.deathPoint = nil
		p.respawnRegroup = nil
		return
	}
	if previous.Frame > 0 && previous.Health > 0 && s.Health <= 0 {
		point := s.Self
		p.deathPoint = &point
	}
	if s.Teammate != nil {
		p.respawnRegroup = nil
		return
	}
	if p.respawnRegroup != nil && p.respawnRegroup.entity != 0 && (s.LastTeammate == nil || p.respawnRegroup.entity != s.LastTeammateEntity) {
		p.respawnRegroup = nil
	}
	if previous.Frame > 0 && previous.Health <= 0 && s.Health > 0 {
		if d := p.campaignDependency; os.Getenv("Q2_BUNK1_WALL_REPLAN_RESPAWN") == "1" &&
			s.Map == "bunk1" && p.Campaign && d != nil && !d.ButtonMoved && (d.DoorModel == 93 || d.DoorModel == 139) {
			// Start at the current prerequisites after a same-map respawn.
			// Confirmed openings remain in the campaign's map state.
			p.campaignDependency = nil
			p.campaignDependencyRetry = 0
		}
		if s.LastTeammate != nil && s.LastTeammateEntity > 0 {
			p.respawnRegroup = &respawnRegroup{entity: s.LastTeammateEntity, target: *s.LastTeammate}
		} else if p.deathPoint != nil {
			p.respawnRegroup = &respawnRegroup{target: *p.deathPoint}
		}
	}
}

func (p *Planner) respawnRegroupGoal(s quake.Snapshot) (quake.Vec3, bool) {
	r := p.respawnRegroup
	if r == nil || s.Health <= 0 || p.TestDisableSearch || p.testSetupHold || p.Nav == nil || p.World.GeometryStatus != "ready" {
		return quake.Vec3{}, false
	}
	if quake.Horizontal(s.Self, r.target) <= 64 && math.Abs(s.Self[2]-r.target[2]) <= 40 {
		p.respawnRegroup = nil
		return quake.Vec3{}, false
	}
	return r.target, true
}

// Some spawn areas have no outgoing AAS links. Join a nearby connected area
// only through a short, fully collision-checked walk on supported ground.
func (p *Planner) regroupEntryRoute(s quake.Snapshot, goal quake.Vec3) ([]quake.Waypoint, bool) {
	g := p.World.Geometry
	if !s.OnGround || g == nil || !g.HasCollision() || p.Nav == nil {
		return nil, false
	}
	reachable := p.Nav.ReachableStarts(goal)
	if len(reachable) == 0 {
		return nil, false
	}
	if route, ok := p.regroupEntryRouteSearch(s, goal, 16, reachable); ok {
		return route, true
	}
	// A coarse grid can skip the narrow strip connecting an isolated spawn.
	return p.regroupEntryRouteSearch(s, goal, 4, reachable)
}

func (p *Planner) regroupEntryRouteStep(s quake.Snapshot, goal quake.Vec3, step float64) ([]quake.Waypoint, bool) {
	return p.regroupEntryRouteSearch(s, goal, step, p.Nav.ReachableStarts(goal))
}

func (p *Planner) regroupEntryRouteSearch(s quake.Snapshot, goal quake.Vec3, step float64, reachable []bool) ([]quake.Waypoint, bool) {
	g := p.World.Geometry
	if len(reachable) == 0 {
		return nil, false
	}
	// This connector never changes elevation. If the entire candidate
	// grid lies in a disconnected component, avoid thousands of pointless
	// player-hull and support traces. Reuse the same step arithmetic.
	if !p.hasRegroupCandidate(s.Self, step, reachable) {
		return nil, false
	}
	lowCeiling := !g.PlayerMoveClear(s.Self, s.Self) && g.CrouchMoveClear(s.Self, s.Self)
	var supports []quake.Mover
	for _, mover := range s.Movers {
		if mover.SolidKnown && mover.Solid == 31 {
			supports = append(supports, mover)
		}
	}
	type node struct {
		at            quake.Vec3
		parent, depth int
	}
	queue := []node{{at: s.Self, parent: -1}}
	seen := map[quake.Vec3]bool{s.Self: true}
	for head := 0; head < len(queue); head++ {
		current := queue[head]
		if float64(current.depth)*step >= 256 {
			continue
		}
		for _, dir := range []quake.Vec3{{-1, 0, 0}, {1, 0, 0}, {0, -1, 0}, {0, 1, 0}} {
			at := current.at
			at[0] += dir[0] * step
			at[1] += dir[1] * step
			if seen[at] || math.Abs(at[0]-s.Self[0]) > 128 || math.Abs(at[1]-s.Self[1]) > 128 {
				continue
			}
			standing := g.PlayerMoveClear(current.at, at) && regroupGroundSupported(g, current.at, dir, step, supports)
			// A ducked player can leave a low ceiling outside the standing AAS.
			// Reconnect only across supported flat ground; the movement guard
			// retains crouch until the entire commanded hull fits standing.
			crouching := lowCeiling && g.CrouchStepClear(current.at, dir[0], dir[1], step)
			if (!standing && !crouching) || g.PlayerTouchesHazard(at) || g.LaserMoveHazard(current.at, at) {
				continue
			}
			if _, reason := g.DoorMoveBlockStep(s.Movers, current.at, dir[0], dir[1], step); reason != "" {
				continue
			}
			clear := true
			for _, mover := range s.Movers {
				if !g.MoverHullClear(mover, current.at, at) {
					clear = false
					break
				}
			}
			if !clear {
				continue
			}
			seen[at] = true
			queue = append(queue, node{at: at, parent: head, depth: current.depth + 1})
			if area := p.Nav.AreaFor(at); area >= 0 && area < len(reachable) && reachable[area] && g.PlayerMoveClear(at, at) {
				if route, ok := p.Nav.Route(at, goal); ok {
					path := make([]quake.Waypoint, current.depth+1, current.depth+1+len(route))
					for i := len(queue) - 1; i > 0; i = queue[i].parent {
						path[queue[i].depth-1] = quake.Waypoint{Position: queue[i].at, Kind: 2}
					}
					return append(path, route...), true
				}
			}
		}
	}
	return nil, false
}

func (p *Planner) hasRegroupCandidate(from quake.Vec3, step float64, reachable []bool) bool {
	if step != 4 && step != 16 {
		return true
	}
	n := int(128 / step)
	for ring := 1; ring <= n; ring++ {
		for i := -ring; i <= ring; i++ {
			for _, off := range [4][2]int{{i, ring}, {i, -ring}, {ring, i}, {-ring, i}} {
				at := quake.Vec3{from[0] + float64(off[0])*step, from[1] + float64(off[1])*step, from[2]}
				if area := p.Nav.AreaFor(at); area >= 0 && area < len(reachable) && reachable[area] {
					return true
				}
			}
		}
	}
	return false
}

// The collision floor can be slightly below the actual spawn support.
// Sample a short walk with at most one ordinary step down, not the two-unit
// flat-floor tolerance used by crouching passages. Command-time guards still
// check the observed floor, velocity, movers and hazards on every tick.
func regroupGroundSupported(g *quake.MapInfo, from, dir quake.Vec3, step float64, supports []quake.Mover) bool {
	for d := 0.0; d <= step; d += 2 {
		at := from
		at[0] += dir[0] * d
		at[1] += dir[1] * d
		if _, ok := g.GroundDrop(at, 18); ok {
			continue
		}
		if len(supports) == 0 {
			return false
		}
		below := at
		below[2] -= 18
		floor := g.TracePlayerWithMovers(at, below, false, supports)
		if !floor.Valid || floor.StartSolid || floor.Fraction >= 1 || floor.Normal[2] < .7 {
			return false
		}
	}
	return true
}
