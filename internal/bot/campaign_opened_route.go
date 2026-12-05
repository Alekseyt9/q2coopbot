package bot

import (
	"math"
	"q2coopbot/internal/quake"
)

// Only permanently open, non-toggle sliding doors can outlive PVS visibility.
// New contradictory observations revoke memory; map changes discard it.
func (p *Planner) rememberCampaignDoor(m quake.Mover) {
	if p.World.Geometry == nil {
		return
	}
	for _, e := range p.World.Geometry.Entities {
		if e.Model == m.Model && e.Class == "func_door" && e.Wait < 0 && e.SpawnFlags&32 == 0 {
			if p.campaignOpenedDoors == nil {
				p.campaignOpenedDoors = map[int]quake.Mover{}
			}
			p.campaignOpenedDoors[m.Model] = m
			return
		}
	}
}

func (p *Planner) campaignDoorMovers(s quake.Snapshot) []quake.Mover {
	if len(p.campaignOpenedDoors) == 0 {
		return s.Movers
	}
	movers := append([]quake.Mover(nil), s.Movers...)
	seen := map[int]bool{}
	for _, m := range s.Movers {
		seen[m.Model] = true
		if old, ok := p.campaignOpenedDoors[m.Model]; ok && (quake.Distance(old.Origin, m.Origin) > 1 || old.Angles != m.Angles) {
			delete(p.campaignOpenedDoors, m.Model)
			p.routeKnown = false
		}
	}
	for model, m := range p.campaignOpenedDoors {
		if !seen[model] {
			movers = append(movers, m)
		}
	}
	return movers
}

// Replan a short walk through confirmed open doors rather than retain an AAS
// detour. This is still constrained by full hull, support, movers and hazards.
func (p *Planner) campaignOpenedRoute(s quake.Snapshot, goal quake.Vec3) ([]quake.Waypoint, bool) {
	if route, ok := p.bunk1ServiceAisleDetour(s, goal); ok {
		return route, true
	}
	if route, ok := p.bunk1BridgeEntryRoute(s); ok {
		if p.World.Goal == "recover_health" && goal[2] >= 180 {
			// A kit on the upper approach needs its own route.
			return p.campaignDependencyNavigator(s).Route(s.Self, goal)
		}
		if p.World.Goal == "reach_level_exit" {
			// The AAS bridge reach can remain shortest even when the
			// player is too injured to take the drop.
			if detour, found := p.bunk1SafeBridgeDetour(s, goal, route); found {
				if gallery, ok := p.bunk1UpperGalleryDetour(s, goal); ok {
					return gallery, true
				}
				return detour, true
			}
		}
		return route, true
	}
	if route, ok := p.bunk1UpperGalleryDetour(s, goal); ok {
		return route, true
	}
	if route, ok := p.bunk1ForcefieldApproach(s); ok {
		return route, true
	}
	if _, active := p.bunk1CrateRoomGoal(s); active {
		if route, ok := p.bunk1RouteWithoutLift(s, goal); ok {
			return route, true
		}
	}
	if p.bunk1AvoidLift && s.Map == "bunk1" && p.campaignDestination == "ware1" {
		if route, ok := p.bunk1RouteWithoutLift(s, goal); ok {
			return route, true
		}
	}
	if !p.Campaign || p.campaignDependency != nil || p.campaignUnitTrip != nil || len(p.campaignOpenedDoors) == 0 || !s.OnGround || p.Nav == nil || p.World.Geometry == nil {
		return nil, false
	}
	return p.checkedCampaignGroundRoute(s, goal)
}

func (p *Planner) bunk1ServiceAisleDetour(s quake.Snapshot, goal quake.Vec3) ([]quake.Waypoint, bool) {
	if !p.Campaign || !bunk1ReturnEnabled() || s.Map != "bunk1" || !s.OnGround ||
		p.World.Goal != "reach_level_exit" || p.Nav == nil || !p.World.Geometry.MovementComplete() ||
		goal[2] > -95 || p.Nav.ExactAreaFor(s.Self) != 1771 {
		return nil, false
	}
	for i, mover := range s.Movers {
		if mover.Model != 70 || !mover.SolidKnown || mover.Solid != 31 {
			continue
		}
		// The closed brush supports the player across the nominal AAS drop.
		// Reuse the mover-aware route search to find the western descent.
		from, to := quake.Vec3{-1713, 1472, 24.125}, quake.Vec3{-1711, 1472, -111.875}
		if !p.World.Geometry.MoverHullClear(mover, from, to) {
			return p.campaignNavigatorAvoiding(s.Movers[i:i+1], 0).Route(s.Self, goal)
		}
	}
	return nil, false
}

func (p *Planner) checkedCampaignGroundRoute(s quake.Snapshot, goal quake.Vec3) ([]quake.Waypoint, bool) {
	if !p.Campaign || !s.OnGround || p.Nav == nil || p.World.Geometry == nil {
		return nil, false
	}
	g := p.World.Geometry
	distance := quake.Horizontal(s.Self, goal)
	if distance < 8 || distance > 256 || math.Abs(goal[2]-s.Self[2]) > 1 || !g.PlayerMoveClear(s.Self, goal) {
		return nil, false
	}
	movers := p.campaignDoorMovers(s)
	for _, m := range movers {
		if !g.MoverHullClear(m, s.Self, goal) {
			return nil, false
		}
	}
	dx, dy := goal[0]-s.Self[0], goal[1]-s.Self[1]
	if _, reason := g.DoorMoveBlockStep(movers, s.Self, dx, dy, distance); reason != "" {
		return nil, false
	}
	for step := 0.0; step <= distance; step += 8 {
		at := s.Self
		at[0] += dx / distance * step
		at[1] += dy / distance * step
		if _, ok := cornerFooting(g, at, 1); !ok || g.PlayerTouchesHazard(at) {
			return nil, false
		}
	}
	if _, ok := cornerFooting(g, goal, 1); !ok || g.PlayerTouchesHazard(goal) || g.LaserMoveHazard(s.Self, goal) {
		return nil, false
	}
	return []quake.Waypoint{{Position: goal, Kind: 2}}, true
}

func (p *Planner) campaignFollowWalkingReaches(s quake.Snapshot, cmd quake.UserCmd, source string, speed, firstReachDistance float64) (quake.UserCmd, bool) {
	// Keep the route underfoot while the combat policy aims
	// and fires. Only use the initial, nearby walking reaches in sequence.
	end := 0
	for i, step := range p.World.Route {
		maxDistance := 85.0
		if i == 0 {
			maxDistance = firstReachDistance
		}
		if step.Kind != 2 || step.Jump || quake.Horizontal(s.Self, step.Position) > maxDistance ||
			math.Abs(step.Position[2]-s.Self[2]) > 22 {
			break
		}
		end++
	}
	for i := end - 1; i >= 0; i-- {
		target := p.World.Route[i].Position
		if quake.Horizontal(s.Self, target) < 5 {
			continue
		}
		if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, source, speed); ok {
			return move, true
		}
	}
	return cmd, false
}
