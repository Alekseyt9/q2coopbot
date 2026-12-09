package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

func (p *Planner) base1ExitCrouchedTread(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d, route := p.World.Campaign, p.World.Route
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "base1" || d == nil || d.Exit == nil || d.Exit.Model != 27 ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 ||
		!p.World.Geometry.MovementComplete() || p.jump != nil || p.elevator != nil ||
		x < -1773 || x > -1755 || y < 1732 || y > 1744 || math.Abs(z+7.875) > 2 ||
		len(route) == 0 || route[0].Kind != 2 || route[0].ToArea != 1343 {
		return cmd, false
	}
	// The crouched hull fits directly north onto the next tread. The
	// diagonal reach brushes the side of the recess before the step.
	move := worldMove(cmd, s, 0, 1, 90, true)
	move.Up = -200
	probe := move
	probe.Msec = 100
	if !p.ware1GroundMoveClear(s, probe, s.Movers) {
		return cmd, false
	}
	p.World.Command.MoveSource = "base1_exit_crouched_tread"
	return move, true
}

// Follow the low stair treads when the ordinary forward probe spans
// several steps and mistakes their combined descent for a drop.
func (p *Planner) base2ExitStairStep(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d, r := p.World.Campaign, p.World.Route
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "base2" || d == nil || d.Exit == nil || d.Exit.Model != 38 ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 ||
		x < -150 || x > 42 || y < 576 || y > 625 || z < -90 || z > 10 ||
		len(r) < 2 || r[0].Kind != 2 || r[1].Kind != 2 || r[1].ToArea != r[0].ToArea ||
		r[1].Position[0] >= x || z-r[1].Position[2] <= 0 || z-r[1].Position[2] > 18 {
		return cmd, false
	}
	old := p.World.Command
	move, _ := p.bunk1SupportedRouteMoveAtSpeed(s, cmd, r[1].Position, "base2_exit_stair_step", true, 100)
	if move.Forward == 0 && move.Side == 0 {
		p.World.Command = old
		return cmd, false
	}
	return move, true
}

// The AAS has a dead strip on the rim, and its nearest recorded drop ends
// too close to the lip. Use the same verified walk-off into the water below.
func (p *Planner) planBase2PoolWalkOff(s quake.Snapshot) bool {
	d := p.World.Campaign
	if s.Map != "base2" || d == nil || d.Exit == nil || d.Exit.Model != 38 ||
		p.World.Goal != "reach_level_exit" || p.jump != nil || p.Nav == nil ||
		s.Self[0] < -99 || s.Self[0] > -86 || s.Self[1] < 76 || s.Self[1] > 112 ||
		s.Self[2] < 23 || s.Self[2] > 25 {
		return false
	}
	landing := quake.Vec3{-121, s.Self[1], -168}
	return p.planWalkOffRoute([]quake.Waypoint{
		{Position: s.Self, Kind: 7, ToArea: 1442},
		{Position: landing, Kind: 7, ToArea: 1442},
	})
}

func base2PoolCushionsDrop(g *quake.MapInfo, at quake.Vec3) bool {
	// Native pmove samples at origin minus 23. Require clean water
	// around the whole footing with a margin above that sample.
	at[2] -= 19
	for _, offset := range [...]quake.Vec3{{}, {16, 16, 0}, {16, -16, 0}, {-16, 16, 0}, {-16, -16, 0}} {
		point := quake.Vec3{at[0] + offset[0], at[1] + offset[1], at[2]}
		contents, ok := g.StaticPointContents(point)
		if !ok || contents&32 == 0 || contents&24 != 0 {
			return false
		}
	}
	return true
}

// Combat on the Base3 approach can leave the player crouched below a low
// beam, in a strip omitted from the standing AAS. Move onto its north side.
func (p *Planner) rejoinBase2PoolHall(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g, d := p.World.Geometry, p.World.Campaign
	if s.Map != "base2" || s.Teammate != nil || d == nil || d.State != "approach_exit" ||
		d.Exit == nil || (d.Exit.Destination != "base3$base2b" && d.Exit.Destination != "base3$base2a") ||
		p.World.Goal != "reach_level_exit" ||
		p.World.Navigation != "unreachable" || !s.OnGround || !s.Ducked || s.Health <= 0 ||
		p.Nav == nil || !g.MovementComplete() || s.Self[0] < 48 || s.Self[0] > 144 ||
		s.Self[1] < -224 || s.Self[1] > -208 || s.Self[2] < 7 || s.Self[2] > 9 ||
		p.Nav.ExactAreaFor(s.Self) > 0 {
		return cmd, false
	}
	landing := quake.Vec3{s.Self[0], -200, s.Self[2]}
	if p.Nav.ExactAreaFor(landing) != 2317 || g.PlayerTouchesHazard(landing) {
		return cmd, false
	}
	if _, ok := p.campaignDependencyNavigator(s).Route(landing, p.goalPoint); !ok {
		return cmd, false
	}
	move := worldMove(cmd, s, 0, 1, 100, cmd.Buttons&1 != 0)
	move.Up = -200
	probe := move
	probe.Msec = max(100, move.Msec)
	if !p.ware1GroundMoveClear(s, probe, p.campaignDoorMovers(s)) {
		return cmd, false
	}
	p.routeKnown = false
	p.World.Command.MoveSource = "base2_pool_hall_rejoin"
	return move, true
}

// Rejoin the alternate exit route from the narrow bevel below the lift.
func (p *Planner) rejoinBase2LowerExit(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	if s.Map != "base2" || p.campaignExitOverride != 38 || d == nil || d.Exit == nil || d.Exit.Model != 38 ||
		p.World.Goal != "reach_level_exit" || p.World.Navigation != "unreachable" || !s.OnGround || s.Health <= 0 ||
		p.Nav == nil || p.World.Geometry == nil {
		return cmd, false
	}
	area := p.Nav.ExactAreaFor(s.Self)
	switch area {
	case 1732, 1770:
		x, y, z := s.Self[0], s.Self[1], s.Self[2]
		dx, dy := 0.0, -1.0
		if area == 1732 {
			if x < -448 || x > -424 || y < 294 || y > 319 || z < -148 || z > -128 {
				return cmd, false
			}
			dx, dy = 1, 0
		} else if x < -482 || x > -432 || y < 112 || y > 126 || z < -145 || z > -129 {
			return cmd, false
		}
		// Check the supported hull step off the bevel and the exit route from its landing.
		landing, clear := p.bunk1SupportedRouteStep(s.Self, quake.Vec3{130 * dx, 130 * dy, -80}, s.Movers, s.CollisionBodies)
		if !clear || s.Self[2]-landing[2] > 18 {
			return cmd, false
		}
		landing[2] += .125
		if _, ok := p.campaignDependencyNavigator(s).Route(landing, p.goalPoint); !ok {
			return cmd, false
		}
		move := worldMove(cmd, s, dx, dy, 130, true)
		move.Up = 0
		p.routeKnown = false
		p.World.Command.MoveSource = "base2_lower_exit_rejoin"
		return move, true
	case 1526:
		if s.Self[0] < -638 || s.Self[0] > -612 || s.Self[1] < 66 || s.Self[1] > 89 {
			return cmd, false
		}
	default:
		return cmd, false
	}
	landing := quake.Vec3{s.Self[0], 99.5, -151.875}
	if _, reachable := p.campaignDependencyNavigator(s).Route(landing, p.goalPoint); !reachable {
		return cmd, false
	}
	if p.World.Geometry.GroundMoveHazardStep(p.Nav, s.Self, 0, 1, 8) != "" {
		return cmd, false
	}
	move := worldMove(cmd, s, 0, 1, 80, cmd.Buttons&1 != 0)
	probe := move
	probe.Msec = max(100, move.Msec)
	if !p.ware1GroundMoveClear(s, probe, s.Movers) {
		return cmd, false
	}
	p.routeKnown = false
	p.World.Command.MoveSource = "base2_lower_exit_rejoin"
	return move, true
}

// The closed exit flaps support a short step toward their release button.
// Include the south side of their seam, where the hull still rests on flap 48.
func (p *Planner) stepBase2ExitFlap(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if s.Map != "base2" || p.campaignExitOverride != 38 || p.World.Goal != "approach_button" ||
		p.button == nil || p.button.buttonModel != 46 || !s.OnGround || s.Health <= 0 || p.World.Geometry == nil ||
		s.Self[0] < -932 || s.Self[0] > -842 || s.Self[1] < 88 || s.Self[1] > 202 || s.Self[2] < -132 || s.Self[2] > -116 {
		return cmd, false
	}
	for _, mover := range s.Movers {
		if mover.Model != 47 || mover.Angles != (quake.Vec3{}) || mover.Origin != (quake.Vec3{-888, 180, -156}) {
			continue
		}
		dx, dy := 0.0, 1.0
		switch {
		case s.Self[1] > 196 && s.Self[2] < -124:
			// Step back up onto the flap before trying its northeast edge.
			dx, dy = max(0, -879-s.Self[0]), -8
		case s.Self[1] > 196:
			return cmd, false
		case s.Self[1] > 180 && s.Self[0] < -882:
			dx, dy = 1, 0
		}
		move := worldMove(cmd, s, dx, dy, 80, true)
		move.Up = 0
		probe := move
		probe.Msec = max(100, move.Msec)
		if !p.ware1StepUpClear(s, probe) && !p.ware1GroundMoveClear(s, probe, s.Movers) {
			if s.Self[1] > 114 || !p.base2FlapLipClear(s, probe) {
				return cmd, false
			}
		}
		p.World.Command.MoveSource = "base2_exit_flap_step"
		return move, true
	}
	return cmd, false
}

func (p *Planner) base2FlapLipClear(s quake.Snapshot, move quake.UserCmd) bool {
	prediction := predictCombatGroundStep(s, move)
	if prediction == nil {
		return false
	}
	g := p.World.Geometry
	slide, ok := g.StepSlidePlayerWithEntities(s.Self, prediction.Velocity, float64(move.Msec)/1000, false, s.Movers, s.CollisionBodies)
	end := slide.Position
	rise := end[2] - s.Self[2]
	if !ok || end[1]-s.Self[1] < 1 || rise < 0 || rise > 18 || g.PlayerTouchesHazard(end) {
		return false
	}
	below := end
	below[2] -= 2
	support := g.TracePlayerWithEntities(end, below, false, s.Movers, nil)
	return support.Valid && !support.StartSolid && support.Fraction < 1 && support.Normal[2] >= .7
}

// A suspended exit can be crossed during an ordinary verified walk-off.
// Route to real ground below it; never invent an AAS node in mid-air.
func (p *Planner) campaignFallContact(exit quake.MapExit) (quake.Vec3, bool) {
	g := p.World.Geometry
	if g == nil || p.Nav == nil {
		return quake.Vec3{}, false
	}
	drop, ok := g.GroundDrop(exit.Center, 320)
	if !ok || drop < 32 {
		return quake.Vec3{}, false
	}
	landing := exit.Center
	landing[2] -= drop - .25
	area := p.Nav.ExactAreaFor(landing)
	if area <= 0 || p.Nav.Areas[area].Contents&6 != 0 || !g.PlayerMoveClear(exit.Center, landing) || !g.PlayerMoveClear(landing, landing) {
		return quake.Vec3{}, false
	}
	return landing, true
}

// The open base2 exit changes maps while the bot is still above the floor.
// Discount impact risk only inside the trigger column with both flaps open.
func (p *Planner) affordableBase2FallExit(s quake.Snapshot, landing quake.Vec3, landingDamage int) bool {
	if s.Map != "base2" || p.campaignExitOverride != 38 || p.World.Campaign == nil ||
		p.World.Campaign.Exit == nil || p.World.Campaign.Exit.Model != 38 {
		return false
	}
	exit := p.World.Campaign.Exit
	if s.Self[2] <= exit.Max[2]+24 || landing[2] >= exit.Min[2]-32 {
		return false
	}
	for _, point := range []quake.Vec3{s.Self, landing} {
		if point[0] < exit.Min[0]+16 || point[0] > exit.Max[0]-16 ||
			point[1] < exit.Min[1]+16 || point[1] > exit.Max[1]-16 {
			return false
		}
	}
	northOpen, southOpen := false, false
	for _, mover := range s.Movers {
		northOpen = northOpen || mover.Model == 47 && mover.Angles == (quake.Vec3{0, 0, 270})
		southOpen = southOpen || mover.Model == 48 && mover.Angles == (quake.Vec3{0, 0, 90})
	}
	if !northOpen || !southOpen {
		return false
	}
	if base2ExitRiskAcceptable(s, s.Self[2], exit.Min[2], landingDamage) {
		return true
	}
	// At the rim, a short walk into the original trigger can end the
	// level in midair. Require the entire nearby column to be clear.
	g := p.World.Geometry
	if exit.Destination != "base3$base2a" || !g.MovementComplete() ||
		quake.Horizontal(s.Self, landing) > 52 ||
		quake.Horizontal(s.SelfVelocity, quake.Vec3{}) > 24 {
		return false
	}
	above, through := landing, landing
	above[2], through[2] = s.Self[2], exit.Min[2]
	entry := g.TracePlayerWithEntities(s.Self, above, false, s.Movers, s.CollisionBodies)
	column := g.TracePlayerWithEntities(above, through, false, s.Movers, s.CollisionBodies)
	return entry.Valid && !entry.StartSolid && entry.Fraction == 1 &&
		column.Valid && !column.StartSolid && column.Fraction == 1 &&
		!g.LaserMoveHazard(s.Self, above) && !g.LaserMoveHazard(above, through) &&
		!g.PlayerTouchesHazard(through)
}

func base2ExitRiskAcceptable(s quake.Snapshot, startHeight, triggerDepth float64, landingDamage int) bool {
	return landingDamage <= 20 && int(s.Health)-landingDamage >= 12 &&
		affordableDrop(s.Health, estimatedDropDamage(startHeight-triggerDepth, s.SelfVelocity[2], s.Gravity))
}

// The standing exit on base2 has a gate released from its far side.
// Check the lower exit while there is still enough health for the drop.
func (p *Planner) planBase2AlternateExit(s quake.Snapshot, destination string, contact quake.Vec3) {
	if s.Map != "base2" || destination != "base3" || p.World.Campaign.Exit.Model != 37 || p.Nav == nil || !s.OnGround {
		return
	}
	for _, mover := range s.Movers {
		if mover.Model != 53 || !mover.SolidKnown || mover.Solid == 0 || mover.Origin != (quake.Vec3{}) {
			continue
		}
		n := p.campaignNavigatorAvoiding([]quake.Mover{mover}, 0)
		if _, reachable := n.Route(s.Self, contact); !reachable {
			p.tryCampaignFallExit(s, destination, n, &CampaignDependency{DoorModel: mover.Model, initial: mover.Origin})
		}
		return
	}
}

// The kits visible south of the closed gate may be closer on the map, but
// the gate cuts off their walking routes. At critical health, check the
// original kit in the corridor behind us before attempting the lower exit.
func (p *Planner) base2ClosedGateHealth(s quake.Snapshot) (quake.Vec3, bool) {
	if s.Map != "base2" || p.campaignDestination != "base3" || !p.campaignActive(s) ||
		s.Health <= 0 || s.Health >= 28 || !s.OnGround || p.Nav == nil {
		return quake.Vec3{}, false
	}
	gate := quake.Mover{Model: 53}
	for _, mover := range s.Movers {
		if mover.Model == gate.Model && (mover.Origin != gate.Origin || mover.SolidKnown && mover.Solid == 0) {
			return quake.Vec3{}, false
		}
	}
	g := p.World.Geometry
	if !g.HasCollision() || s.Self[0] < -32 || s.Self[0] > 208 ||
		s.Self[1] < -232 || s.Self[1] > 56 || math.Abs(s.Self[2]-8) > 24 {
		return quake.Vec3{}, false
	}
	for _, entity := range g.Entities {
		if entity.Class != "item_health_large" || entity.Origin != (quake.Vec3{152, -8, 8}) {
			continue
		}
		at := entity.Origin
		at[2] += 24
		drop, ok := g.GroundDrop(at, 64)
		if !ok {
			break
		}
		at[2] -= drop - .25
		observed := false
		for _, item := range s.Pickups {
			if item.Class == "item_health" && quake.Horizontal(item.Origin, at) < 1 &&
				math.Abs(healthStand(item.Origin)[2]-at[2]) < 4 {
				at = healthStand(item.Origin)
				observed = true
				break
			}
		}
		origin := at
		origin[2] -= 9.125
		if observed {
			p.base2GateKitMissing = false
		} else if quake.Distance(s.Self, at) <= 24 && g.ClearShot(s.EyePoint(), origin) &&
			!g.DoorShotBlocked(s.Movers, s.EyePoint(), origin) {
			// An authored spawn can outlive a consumed kit. A failed close
			// visit must not send the bot to the same point on every lap.
			p.base2GateKitMissing = true
		}
		if p.base2GateKitMissing || !p.healthAllowed(origin, s.Frame) {
			break
		}
		probe := *p
		probe.Nav = p.campaignNavigatorAvoiding([]quake.Mover{gate}, 0)
		if _, ok := probe.resourceRoute(s.Self, at); ok {
			return at, true
		}
		break
	}
	return quake.Vec3{}, false
}

func (p *Planner) tryCampaignFallExit(s quake.Snapshot, destination string, n *quake.Navigator, blocker *CampaignDependency) bool {
	if n == nil {
		return false
	}
	for _, exit := range p.World.Geometry.Exits() {
		base, _ := campaignExitDestination(exit.Destination)
		if base != destination || exit.Model == p.World.Campaign.Exit.Model {
			continue
		}
		landing, ok := p.campaignFallContact(exit)
		if !ok {
			continue
		}
		route, ok := n.Route(s.Self, landing)
		if !ok {
			continue
		}
		crosses := false
		for i := 0; i+1 < len(route); i++ {
			a, b := route[i], route[i+1]
			if a.Kind != 7 || b.Kind != 7 || a.ToArea != b.ToArea || a.Position[2] <= exit.Max[2]+24 || b.Position[2] >= exit.Min[2]-32 {
				continue
			}
			// Both XY endpoints must remain inside the trigger footprint.
			// This deliberately rejects glancing or diagonal crossings.
			inside := true
			for _, point := range []quake.Vec3{a.Position, b.Position} {
				inside = inside && point[0] >= exit.Min[0]+16 && point[0] <= exit.Max[0]-16 && point[1] >= exit.Min[1]+16 && point[1] <= exit.Max[1]-16
			}
			drop := a.Position[2] - b.Position[2]
			standard := affordableDrop(s.Health, estimatedDropDamage(drop, 0, s.Gravity))
			throughBase2Exit := s.Map == "base2" && exit.Model == 38 &&
				base2ExitRiskAcceptable(s, a.Position[2], exit.Min[2],
					estimatedDropDamage(a.Position[2]-landing[2], 0, s.Gravity))
			if inside && drop <= 320 && (standard || throughBase2Exit) {
				crosses = true
				break
			}
		}
		if crosses {
			p.campaignExitOverride, p.campaignExitBlock = exit.Model, blocker
			p.campaignDependency = nil
			p.routeKnown = false
			return true
		}
	}
	return false
}
