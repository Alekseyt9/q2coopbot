package bot

import (
	"math"
	"slices"

	"q2coopbot/internal/quake"
)

func removePower1BlockedKeyReach(nav *quake.Navigator, g *quake.MapInfo) {
	if !g.MovementComplete() || len(nav.Edges) <= 2240 {
		return
	}
	// The AAS links the two ends of the central column as a walk.
	// The fixed brush fills the entire passage at this height.
	for _, pair := range [][2]int{{2239, 2240}, {2240, 2239}} {
		nav.Edges[pair[0]] = slices.DeleteFunc(nav.Edges[pair[0]], func(edge quake.Edge) bool {
			return edge.To == pair[1] && edge.Kind == 2 && math.Abs(edge.Start[0]) < 4 &&
				math.Abs(edge.End[0]) < 4 && math.Abs(edge.Start[2]+192) < 2
		})
	}
}

func (p *Planner) power1RedKeyContact(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	d := p.World.Campaign
	if s.Map != "power1" || d == nil || d.State != "collect_power1_red_key" ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 ||
		p.jump != nil || p.elevator != nil || math.Abs(s.Self[2]+191.875) > 2 ||
		math.Abs(s.Self[0]) > 50 || s.Self[1] < -438 || s.Self[1] >= -364 {
		return cmd
	}
	// From the south the key is just steps away. Keep firing at the
	// pursuing monster while approaching the item on supported floor.
	if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, quake.Vec3{0, -364, -191.875}, "power1_red_key_contact", 145); ok {
		return move
	}
	return cmd
}

func (p *Planner) power1RejoinRedKeyRoute(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	d := p.World.Campaign
	if s.Map != "power1" || d == nil || d.State != "activate_power1_red_key_gate" ||
		p.World.Navigation != "unreachable" || !s.OnGround || s.Health <= 0 ||
		p.Nav == nil || p.jump != nil || p.elevator != nil || !p.World.Geometry.MovementComplete() ||
		x < -43 || x > -23 || y < -145 || y > -116 || math.Abs(z+179.875) > 2 {
		return cmd, false
	}
	// Leave the disconnected shallow tread via the adjoining lower floor.
	landing := quake.Vec3{-54, y, -191.875}
	if _, ok := p.campaignDependencyNavigator(s).Route(landing, p.goalPoint); !ok {
		return cmd, false
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, landing, "power1_key_route_rejoin", 110)
}

func (p *Planner) power1RedKeyGoal(s quake.Snapshot) (quake.Vec3, string, bool) {
	g := p.World.Geometry
	if p.Nav == nil || g == nil || !s.InventoryKnown || s.Health <= 0 {
		return quake.Vec3{}, "", false
	}
	const doorModel = 29
	gateMoving := false
	for _, mover := range s.Movers {
		if mover.Model != doorModel {
			continue
		}
		gateMoving = mover.Origin[2] > 1
		if mover.Origin[2] > 100 {
			p.rememberCampaignDoor(mover)
		}
	}
	if _, opened := p.campaignOpenedDoors[doorModel]; opened {
		return quake.Vec3{}, "", false
	}
	// The engine consumes the key before the gate reaches its upper stop.
	if inventoryCount(s, "Red Key") > 0 || gateMoving {
		for _, entity := range g.Entities {
			if entity.Model != 12 || entity.Class != "trigger_multiple" || entity.Target != "t149" {
				continue
			}
			bounds, ok := g.TouchBounds(entity)
			if !ok {
				break
			}
			// The trigger spans the shut door. Touch its east edge
			// from the lower hallway without steering into the leaf.
			point := quake.Vec3{bounds.Max[0] + 4, (bounds.Min[1] + bounds.Max[1]) / 2, -103.875}
			drop, grounded := g.GroundDrop(point, 2)
			return point, "activate_power1_red_key_gate", grounded && drop <= 2 && p.Nav.ExactAreaFor(point) > 0
		}
		return quake.Vec3{}, "", false
	}
	for _, entity := range g.Entities {
		if entity.Class != "key_red_key" {
			continue
		}
		at := entity.Origin
		at[2] += 24
		if drop, ok := g.GroundDrop(at, 96); ok {
			at[2] -= drop - .5
			if p.Nav.ExactAreaFor(at) > 0 && g.PlayerMoveClear(at, at) {
				return at, "collect_power1_red_key", true
			}
		}
	}
	return quake.Vec3{}, "", false
}

func (p *Planner) power1LiftLandingRoute(s quake.Snapshot, ride *elevatorRide, model quake.BSPModel, lift quake.Mover) ([]quake.Waypoint, bool) {
	if s.Map != "power1" || p.campaignDestination != "power2" || ride.model != 10 ||
		!s.OnGround || s.Health <= 0 || p.Nav == nil ||
		(ride.stage != "exit" && ride.stage != "landing_probe" && ride.stage != "landing_unconfirmed") ||
		math.Abs(s.Self[2]+135.875) > 2 || s.Self[1] < model.Max[1]+lift.Origin[1]+16 ||
		quake.Horizontal(s.Self, ride.exit) > 90 || p.Nav.ExactAreaFor(s.Self) <= 0 {
		return nil, false
	}
	// This fixed landing is far below the campaign exit. Confirm local
	// footing and an onward route before releasing the completed reach.
	if drop, grounded := p.World.Geometry.GroundDrop(s.Self, 2); !grounded || drop > 2 {
		return nil, false
	}
	route, ok := p.campaignDependencyNavigator(s).Route(s.Self, p.goalPoint)
	for _, step := range route {
		if step.Model == ride.model && step.ElevatorPhase == "board" {
			return nil, false
		}
	}
	return route, ok
}

func (p *Planner) planPower1ReactorShaft() bool {
	s, g := p.World.Snapshot, p.World.Geometry
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	route := p.World.Route
	if s.Map != "power1" || p.campaignDestination != "power2" || p.World.Goal != "reach_level_exit" ||
		!s.OnGround || s.Health <= 0 || !g.MovementComplete() || p.Nav == nil ||
		p.jump != nil || p.elevator != nil || p.button != nil || x < 18 || x > 48 ||
		y < 1318 || y > 1349 || math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1]) > 25 ||
		len(route) < 2 || route[0].Kind != 7 ||
		!(route[0].ToArea == 592 && math.Abs(z+87.875) <= 2 ||
			route[0].ToArea == 600 && math.Abs(z+99.875) <= 2) {
		return false
	}
	// The AAS endpoint sits at the rim of the bottom recess. Use a
	// wider part of the shelf, checked with the native player hull.
	above := quake.Vec3{56, 1296, z}
	entry := g.TracePlayerWithEntities(s.Self, above, false, s.Movers, s.CollisionBodies)
	if !entry.Valid || entry.StartSolid || entry.Fraction != 1 || g.LaserMoveHazard(s.Self, above) {
		return false
	}
	landing := quake.Vec3{above[0], above[1], -487.875}
	for _, offset := range []quake.Vec3{{}, {6, 6, 0}, {-6, 6, 0}, {6, -6, 0}, {-6, -6, 0}} {
		from := quake.Vec3{above[0] + offset[0], above[1] + offset[1], z}
		end := quake.Vec3{from[0], from[1], landing[2] - 8}
		floor := g.TracePlayerWithEntities(from, end, false, s.Movers, s.CollisionBodies)
		if !floor.Valid || floor.StartSolid || floor.Fraction == 1 || floor.Normal[2] < .7 ||
			math.Abs(floor.End[2]-landing[2]) > 2 || g.PlayerTouchesHazard(floor.End) || g.LaserMoveHazard(from, floor.End) {
			return false
		}
	}
	damage := estimatedDropDamage(z-landing[2], s.SelfVelocity[2], s.Gravity)
	if damage > 26 || damage > int(s.Health)/3 || int(s.Health)-damage < 30 {
		return false
	}
	if _, ok := p.Nav.Route(landing, p.goalPoint); !ok {
		return false
	}
	p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, speed: 40, phase: 2, drop: true, expectedDamage: damage}
	return true
}

func (p *Planner) power1StairMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	route := p.World.Route
	if s.Map != "power1" || p.campaignDestination != "power2" || p.World.Goal != "reach_level_exit" ||
		!s.OnGround || s.Health <= 0 || !p.World.Geometry.MovementComplete() ||
		p.jump != nil || p.elevator != nil || x < 368 || x > 400 || y < 505 || y > 662 ||
		z < -106 || z > -22 || len(route) == 0 || route[0].Position[1] < y-2 {
		return cmd, false
	}
	// The AAS marks the lower tread before the player reaches the edge.
	// Descend along the center of the supported staircase.
	return p.bunk1SupportedRouteMoveAtSpeed(s, cmd, quake.Vec3{384, 675, -103.875}, "power1_stair_descent", false, 120)
}

func (p *Planner) power2CoolingStairMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "power2" || p.campaignDestination != "cool1" || p.World.Goal != "reach_level_exit" ||
		!s.OnGround || s.Health <= 0 || !p.World.Geometry.MovementComplete() ||
		p.jump != nil || p.elevator != nil || x < -326 || x > -270 || y < 553 || y > 619 || z < 70 || z > 90 {
		return cmd, false
	}
	// The route crosses a low ceiling at the top tread. Use the east
	// side of the stair, which clears the crouched hull down to the floor.
	move := worldMove(cmd, s, -286-x, 624-y, 100, false)
	move.Up = -200
	probe := move
	probe.Msec = 100
	if !p.ware1GroundMoveClear(s, probe, s.Movers) {
		return cmd, false
	}
	p.routeKnown = false
	p.World.Command.MoveSource = "power2_cooling_stair"
	return move, true
}

func (p *Planner) power2RejoinCoolingRoute(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	g := p.World.Geometry
	if s.Map != "power2" || p.campaignDestination != "cool1" || p.World.Goal != "reach_level_exit" ||
		p.World.Navigation != "unreachable" || !s.OnGround || s.Health <= 0 ||
		p.Nav == nil || p.jump != nil || p.elevator != nil || !g.MovementComplete() ||
		x < -334 || x > -300 || y < 306 || y > 338 || math.Abs(z-88.125) > 2 {
		return cmd, false
	}
	// The platform boundary can leave the player outside the AAS.
	// Route from the adjoining floor to the reachable cooling entrance.
	landing := quake.Vec3{-294, 338, 88.125}
	for _, exit := range g.Exits() {
		if exit.Destination != "cool1$cool1b" {
			continue
		}
		point, ok := p.campaignExitContact(exit, landing)
		if !ok {
			return cmd, false
		}
		if _, reachable := p.campaignDependencyNavigator(s).Route(landing, point); reachable {
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, landing, "power2_cooling_route_rejoin", 135)
		}
	}
	return cmd, false
}

func (p *Planner) power1ExitGalleryMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	route := p.World.Route
	if s.Map != "power1" || p.campaignDestination != "power2" || p.World.Goal != "reach_level_exit" ||
		!s.OnGround || s.Health <= 0 || !p.World.Geometry.MovementComplete() ||
		p.jump != nil || p.elevator != nil || x < -5 || x > 196 ||
		y < 1850 || y > 2350 || math.Abs(z-88.125) > 2 || len(route) == 0 ||
		route[0].Kind != 2 || route[0].Position[1] < y-2 {
		return cmd, false
	}
	// Keep moving along the supported exit gallery while shooting Hovers
	// across the shaft. Check the actual mover and monster hulls per step.
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, route[0].Position, "power1_exit_gallery", 165)
}

func (p *Planner) guardPower2CoolingCliff(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	recoveringAtRim := p.World.Goal == "recover_health" && x > -208
	if s.Map != "power2" || p.campaignDestination != "cool1" || p.World.Goal != "reach_level_exit" && !recoveringAtRim ||
		p.campaignTransition != "cool1$cool1b" || !s.OnGround || s.Health <= 0 ||
		p.jump != nil || p.elevator != nil || !p.World.Geometry.MovementComplete() ||
		x < -286 || x > -126 || y < 650 || y > 795 || z < 22 || z > 74 {
		return cmd
	}
	// Follow the west side of the authored treads while engaging enemies
	// across the shaft. Check support for the requested hull and velocity.
	target := quake.Vec3{-249, 810, z}
	if x > -208 {
		target[1] = y
	}
	distance := quake.Horizontal(s.Self, target)
	move := worldMove(cmd, s, target[0]-x, target[1]-y, min(155, distance*8), true)
	move.Up = -200
	probe := move
	probe.Msec = 100
	if !p.ware1GroundMoveClear(s, probe, s.Movers) {
		return cmd
	}
	p.World.Command.MoveSource = "power2_cooling_cliff"
	p.World.Command.MoveLimitReason = ""
	return move
}

func (p *Planner) guardPower2ReturnExit(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	g := p.World.Geometry
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "power2" || p.campaignDestination == "" || p.campaignDestination == "power1" ||
		p.campaignUnitTrip != nil || !g.HasCollision() || !s.OnGround || s.Health <= 0 ||
		y > -198 || y < -309 {
		return cmd
	}
	for _, exit := range g.Exits() {
		if exit.Destination != "power1$power1a" || x+24 < exit.Min[0] || x-24 > exit.Max[0] ||
			z+32 <= exit.Min[2] || z-24 >= exit.Max[2] {
			continue
		}
		probe := cmd
		probe.Msec = 100
		move := predictCombatGroundStep(s, probe)
		if move != nil && move.Displacement[1] >= 0 {
			return cmd
		}
		// Near the return trigger, replace retreat with a supported step
		// back into the gallery. Preserve the aim and the attack.
		away := worldMove(cmd, s, 0, 1, 200, true)
		away.Up = 0
		probe = away
		probe.Msec = 100
		if move = predictCombatGroundStep(s, probe); move != nil && move.Displacement[1] > 0 &&
			p.ware1GroundMoveClear(s, probe, s.Movers) {
			p.World.Command.MoveSource = "power2_return_exit_egress"
			return away
		}
		break
	}
	return cmd
}
