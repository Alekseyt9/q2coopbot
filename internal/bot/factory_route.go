package bot

import (
	"math"
	"os"

	"q2coopbot/internal/quake"
)

var fact2MachinerySwitch = quake.Vec3{-288, -28, -151.875}
var fact2EntryLaserSwitch = quake.Vec3{358, -240, 24.125}
var fact2EntryLiftDock = quake.Vec3{578, -686, -167.875}

func (p *Planner) fact1ReturnWalkway(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if s.Map != "fact1" || p.campaignDestination != "power1" || p.World.Geometry == nil || s.Health <= 0 {
		return cmd, false
	}
	if move, ok := p.fact1ReturnPlatformMove(s, cmd); ok {
		return move, true
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if p.World.Goal != "reach_level_exit" || p.jump != nil || p.elevator != nil || !s.OnGround || s.Ducked {
		return cmd, false
	}
	switch {
	case x >= 820 && x <= 1150 && y >= -1480 && y <= -925 && math.Abs(z-24.125) <= 5:
		return p.campaignFollowWalkingReaches(s, cmd, "fact1_return_walkway", 205, 200)
	case x >= 760 && x <= 1105 && y >= -595 && y <= -80 && z >= -12 && z <= 28:
		return p.campaignFollowWalkingReaches(s, cmd, "fact1_power_exit_upper_walkway", 180, 160)
	case x >= 765 && x <= 1325 && y >= -220 && y <= 48 && z >= -236 && z <= 25:
		return p.campaignFollowWalkingReaches(s, cmd, "fact1_power_exit_stairs", 145, 145)
	}
	return cmd, false
}

type fact2Control struct {
	model     int
	stand     quake.Vec3
	direction quake.Vec3
}

var fact2Controls = [...]fact2Control{
	{68, quake.Vec3{1102, -704, 24.125}, quake.Vec3{-1, 0, 0}},
	{69, quake.Vec3{1102, -1024, 24.125}, quake.Vec3{-1, 0, 0}},
	{57, quake.Vec3{1396, -1184, -39.875}, quake.Vec3{-1, 0, 0}},
	{38, quake.Vec3{1216, -2130, -167.875}, quake.Vec3{0, 1, 0}},
	{74, quake.Vec3{40, -2518, -167.875}, quake.Vec3{0, 1, 0}},
	{56, quake.Vec3{-1196, -2288, 24.125}, quake.Vec3{-1, 0, 0}},
	{55, quake.Vec3{-704, -1548, -167.875}, quake.Vec3{0, -1, 0}},
	{58, quake.Vec3{-104, -1452, 88.125}, quake.Vec3{0, -1, 0}},
	{49, quake.Vec3{-1100, 64, 88.125}, quake.Vec3{-1, 0, 0}},
}
var fact1PowerExitStand = quake.Vec3{2080, -288, -223.875}
var fact1LaserSwitch = quake.Vec3{224, 598, 24.125}
var fact1PipeSwitch = quake.Vec3{160, 342, 24.125}
var fact1PipeApproach = quake.Vec3{164, 416, 24.125}
var fact1LavaBridgeSwitch = quake.Vec3{854, 680, -671.875}
var fact1LavaBridgeBoard = quake.Vec3{864, 704, -671.875}
var fact1LavaDrain = quake.Vec3{1088, 1232, -663.875}
var fact1LadderSwitch = quake.Vec3{1184, 637, -783.875}
var fact1GalleryPlatformSwitch = quake.Vec3{1592, -418, -103.875}
var fact1GalleryPlatformDock = quake.Vec3{1368, 544, -103.875}
var fact1ExitBridgeDock = quake.Vec3{288, -604, 24.125}

const fact1LavaBridgeFarBankY = 1056.0

func fact1UseUpperLaserApproach(s quake.Snapshot) bool {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	return os.Getenv("Q2_FACT1_UPPER_LASER_APPROACH") == "1" &&
		x >= -640 && x <= 292 && y >= -464 && y <= 700 && z >= 8 && z <= 96
}

func (p *Planner) fact1CrossUpperLaserDeck(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	d := p.World.Campaign
	if s.Map != "fact1" || d == nil ||
		p.World.Geometry == nil || p.World.Goal != "reach_level_exit" || !s.OnGround || s.Ducked || s.Health <= 0 ||
		p.jump != nil || p.elevator != nil || math.Abs(x) > 24 || y < 388 || math.Abs(z-24.125) > 2 {
		return cmd, false
	}
	target := quake.Vec3{0, 612, 24.125}
	if d.State == "approach_fact1_exit_bridge" && p.fact1UseUpperExitApproach() {
		if y > 708 {
			return cmd, false
		}
		target[1] = 378
	} else if y > 605 || d.State != "disable_fact1_lasers" || !fact1UseUpperLaserApproach(s) {
		return cmd, false
	}
	for _, mover := range s.Movers {
		if mover.Model == 76 && mover.SolidKnown && mover.Solid == 31 && mover.Origin == (quake.Vec3{0, 384, 0}) {
			// The AAS lists a jump across the parked train.
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "fact1_upper_laser_deck", 125)
		}
	}
	return cmd, false
}

func (p *Planner) fact1UseUpperExitApproach() bool {
	return os.Getenv("Q2_FACT1_GALLERY_PLATFORM_ROUTE") == "1" &&
		p.fact1LasersDisabled && p.fact1LavaDrained
}

func (p *Planner) fact1ExitBridgeApproachPending(s quake.Snapshot) bool {
	if !p.fact1UseUpperExitApproach() {
		return false
	}
	if quake.Distance(s.Self, fact1ExitBridgeDock) < 20 {
		p.fact1ExitBridgeApproached = true
	}
	return !p.fact1ExitBridgeApproached
}

func (p *Planner) fact1ReturningAcrossLaserDeck(s quake.Snapshot) bool {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	return s.Map == "fact1" && p.campaignDestination == "fact2" && p.fact1UseUpperExitApproach() &&
		x >= -70 && x <= 260 && y >= 375 && y <= 780 && z >= -30 && z <= 32
}

func (p *Planner) fact1HazardDetour(s quake.Snapshot, goal quake.Vec3) ([]quake.Waypoint, bool) {
	// The AAS shortcut descends through a 200-damage trigger. Use the
	// upper factory route, which also avoids the second vat's hurt brush.
	blockers := []quake.Mover{{Model: 9}, {Model: 52}}
	upperExit := p.fact1UseUpperExitApproach()
	closedGallery := false
	for _, mover := range s.Movers {
		if mover.Model == 20 && mover.SolidKnown && mover.Solid == 31 {
			closedGallery = true
			break
		}
	}
	if upperExit {
		// The lowered liquid still damages the player later in this vat.
		blockers = append(blockers, quake.Mover{Model: 6}, quake.Mover{Model: 20}, quake.Mover{Model: 21})
	} else if closedGallery && p.World.Campaign != nil && p.World.Campaign.State == "ride_fact1_gallery_platform" {
		// Returning to the dock from the north side must also avoid the
		// solid panel across the gallery step.
		blockers = append(blockers, quake.Mover{Model: 20})
	} else if (closedGallery || os.Getenv("Q2_FACT1_DRAINED_EXIT_DETOUR") == "1") && p.fact1LavaDrained && p.fact1LadderOpened &&
		!fact1GalleryPlatformStage(p.World.Campaign) {
		// The drain valve toggles trigger 9 along with the liquid.
		// Two campaign-only walls still block the north gallery and
		// the drop directly under its south walkway.
		blockers = []quake.Mover{{Model: 6}, {Model: 20}, {Model: 52}}
	}
	nav := p.campaignNavigatorAvoiding(blockers, 0)
	if upperExit {
		for area, edges := range nav.Edges {
			kept := edges[:0]
			for _, edge := range edges {
				// Wall 21 divides these AAS areas between reaches.
				if edge.To != 2639 && edge.To != 2555 {
					kept = append(kept, edge)
				}
			}
			nav.Edges[area] = kept
		}
	} else if !p.fact1LasersDisabled {
		for area, edges := range nav.Edges {
			kept := edges[:0]
			for _, edge := range edges {
				// This westward gap jump leaves the landing with enough
				// momentum to enter the full-height laser curtain.
				if edge.Kind == 5 && (area == 1962 || edge.To == 1962) {
					continue
				}
				// The reaches into 864 drop from the lift gallery back
				// into the basin. Use the southern landing instead.
				if edge.Kind == 5 && edge.To == 864 {
					continue
				}
				if area == 822 && edge.Kind == 5 && edge.To == 907 {
					// The AAS landing at y=695 is beyond the actual
					// platform. Use the supported middle of the ledge.
					edge.Start = quake.Vec3{1338, 672, -597.875}
					edge.End = quake.Vec3{1271, 672, -589.55}
				}
				kept = append(kept, edge)
			}
			nav.Edges[area] = kept
		}
	}
	if route, ok := nav.Route(s.Self, goal); ok {
		return route, true
	}
	probe := *p
	probe.Nav = nav
	return probe.regroupEntryRoute(s, goal)
}

func (p *Planner) fact1LaserSwitchPending(s quake.Snapshot) bool {
	for _, mover := range s.Movers {
		if mover.Model == 56 && mover.SolidKnown && math.Abs(mover.Origin[1]) > 1 {
			// The switch stays pressed after it toggles both laser banks.
			p.fact1LasersDisabled = true
			break
		}
	}
	return !p.fact1LasersDisabled
}

func (p *Planner) fact1PipeSwitchPending(s quake.Snapshot) bool {
	for _, mover := range s.Movers {
		if mover.Model == 77 && mover.SolidKnown && math.Abs(mover.Origin[1]) > 1 {
			p.fact1PipeOpened = true
			break
		}
	}
	return !p.fact1PipeOpened
}

func (p *Planner) fact1PipeDescentPending(s quake.Snapshot) bool {
	if s.Self[0] >= 240 && s.Self[0] <= 320 && math.Abs(s.Self[1]-416) <= 24 && s.Self[2] < -575 {
		if contents, ok := p.World.Geometry.StaticPointContents(s.Self); ok && contents&32 != 0 && contents&24 == 0 {
			p.fact1PipeDescended = true
		}
	}
	return !p.fact1PipeDescended
}

func (p *Planner) fact1LavaBridgePending(s quake.Snapshot) bool {
	for _, mover := range s.Movers {
		if mover.Model != 13 || !mover.SolidKnown {
			continue
		}
		if p.fact1LavaBridgeCalledAt == 0 && math.Abs(mover.Origin[0]) > 1 {
			p.fact1LavaBridgeCalledAt = max(1, s.Frame)
			p.routeKnown = false
		} else if p.fact1LavaBridgeCalledAt != 0 && !p.fact1LavaBridgeCrossed &&
			s.Frame-p.fact1LavaBridgeCalledAt >= 40 && s.Self[1] < 732 && math.Abs(mover.Origin[0]) <= 1 {
			for _, bridge := range s.Movers {
				if bridge.Model == 88 && bridge.SolidKnown && bridge.Solid == 31 &&
					math.Abs(math.Remainder(bridge.Angles[2]-275.625, 360)) < .5 {
					// A blocked bridge can return to rest without ever aligning.
					p.fact1LavaBridgeCalledAt = 0
					p.fact1BridgeSawUnaligned = false
					p.fact1BridgeAlignedAt = 0
					p.routeKnown = false
					break
				}
			}
		}
		break
	}
	return p.fact1LavaBridgeCalledAt == 0
}

func (p *Planner) fact1LavaBridgeCrossingPending(s quake.Snapshot) bool {
	// Keep walking beyond the lip before handing movement back to combat.
	if !p.fact1LavaBridgeCrossed && s.OnGround && math.Abs(s.Self[0]-864) <= 24 &&
		s.Self[1] >= fact1LavaBridgeFarBankY && s.Self[1] <= 1100 &&
		math.Abs(s.Self[2]+671.875) <= 2 {
		p.fact1LavaBridgeCrossed = true
		p.routeKnown = false
	}
	return !p.fact1LavaBridgeCrossed
}

func (p *Planner) fact1LavaDrainPending(s quake.Snapshot) bool {
	for _, mover := range s.Movers {
		if !mover.SolidKnown {
			continue
		}
		rotated := mover.Model == 86 && (math.Abs(math.Remainder(mover.Angles[0], 360)) > 5 ||
			math.Abs(math.Remainder(mover.Angles[1], 360)) > 5 || math.Abs(math.Remainder(mover.Angles[2], 360)) > 5)
		if rotated || mover.Model == 89 && mover.Origin[2] < -16 {
			p.fact1LavaDrained = true
		}
	}
	return !p.fact1LavaDrained
}

func (p *Planner) fact1LadderSwitchPending(s quake.Snapshot) bool {
	for _, mover := range s.Movers {
		if !mover.SolidKnown {
			continue
		}
		if mover.Model == 25 && math.Abs(mover.Origin[1]) > 1 ||
			mover.Model == 90 && (mover.Angles != (quake.Vec3{})) {
			p.fact1LadderOpened = true
			break
		}
	}
	return !p.fact1LadderOpened
}

func (p *Planner) fact1GalleryPlatformSwitchPending(s quake.Snapshot) bool {
	if os.Getenv("Q2_FACT1_GALLERY_PLATFORM_ROUTE") != "1" {
		return false
	}
	for _, mover := range s.Movers {
		if mover.Model == 32 && mover.SolidKnown && mover.Origin != (quake.Vec3{}) {
			p.fact1GalleryPlatformsCalled = true
			break
		}
	}
	return !p.fact1GalleryPlatformsCalled
}

func fact1GalleryPlatformStage(d *CampaignDecision) bool {
	return d != nil && (d.State == "call_fact1_gallery_platforms" || d.State == "ride_fact1_gallery_platform")
}

func (p *Planner) fact1LowerGalleryRejoin(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "fact1" || !fact1GalleryPlatformStage(p.World.Campaign) ||
		p.World.Goal != "reach_level_exit" || p.World.Navigation != "unreachable" ||
		p.Nav == nil || p.World.Geometry == nil || !s.OnGround || s.Health <= 0 ||
		p.jump != nil || p.elevator != nil || x < 1256 || x > 1273 || y < 1150 || y > 1230 ||
		math.Abs(z+783.75) > 5 {
		return cmd, false
	}
	// The pit's east lip is assigned to an AAS area with no exit.
	// A supported step west reaches the floor area leading to the lift.
	target := quake.Vec3{1248, y, z}
	floor := p.World.Geometry.TracePlayerWithEntities(
		quake.Vec3{target[0], y, z + 2}, quake.Vec3{target[0], y, z - 10}, false, s.Movers, s.CollisionBodies)
	if !floor.Valid || floor.StartSolid || floor.Fraction >= 1 || floor.Normal[2] < .7 {
		return cmd, false
	}
	target[2] = floor.End[2] + .125
	probe := s
	probe.Self = target
	if _, ok := p.fact1HazardDetour(probe, p.goalPoint); !ok {
		return cmd, false
	}
	move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "fact1_lower_gallery_rejoin", 100)
	if ok {
		p.routeKnown = false
	}
	return move, ok
}

func (p *Planner) fact1GalleryPlatformRidePending(s quake.Snapshot) bool {
	if !p.fact1GalleryPlatformsCalled || p.fact1GalleryReached {
		return false
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.OnGround && x >= 1425 && x <= 1468 && math.Abs(y-544) <= 8 && math.Abs(z-24.125) <= 2 {
		_, p.fact1GalleryReached = p.World.Geometry.GroundDrop(s.Self, 2)
	}
	if s.OnGround && p.Nav != nil && x >= 1238 && x <= 1288 && y >= 920 && y <= 982 && math.Abs(z+23.875) <= 2 {
		// The east detour rejoins the same catwalk downstream of the lift.
		// Resume toward the switch when the floor and westbound reach agree.
		below := quake.Vec3{x, y, z - 2}
		floor := p.World.Geometry.TracePlayerWithEntities(s.Self, below, false, s.Movers, s.CollisionBodies)
		if floor.Valid && !floor.StartSolid && floor.Fraction < 1 && floor.Normal[2] >= .7 {
			route, ok := p.fact1HazardDetour(s, fact1LaserSwitch)
			p.fact1GalleryReached = ok && len(route) > 0 && (route[0].ToArea == 83 || route[0].ToArea == 87)
		}
	}
	if p.fact1GalleryReached {
		p.routeKnown = false
		if p.jump != nil && p.jump.phase < 2 {
			p.jump = nil
		}
	}
	return !p.fact1GalleryReached
}

func (p *Planner) fact1GalleryPlatformRide(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g, d := p.World.Geometry, p.World.Campaign
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "fact1" || d == nil || g == nil ||
		p.World.Goal != "reach_level_exit" || s.Health <= 0 || p.jump != nil || p.elevator != nil {
		return cmd, false
	}
	if route := p.World.Route; (d.State == "ride_fact1_gallery_platform" || d.State == "approach_fact1_exit_bridge") &&
		s.OnGround && !s.Ducked && y >= 375 && y <= 806 && z >= -101 && z <= -86 && len(route) > 0 && route[0].Kind == 2 {
		waypoint := route[0]
		outerBevel := waypoint.ToArea == 23 && x > 1682 && x <= 1730
		innerBevel := waypoint.ToArea == 95 && x >= 1472 && x < 1518
		if outerBevel || innerBevel {
			// These slopes lie on the approach and the recovery route after
			// a death beyond the switch. Level traces clip the rising floor.
			target := quake.Vec3{waypoint.Position[0], min(y+56, waypoint.Position[1]), z}
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "fact1_east_gallery_rejoin", 110)
		}
	}
	if d.State != "ride_fact1_gallery_platform" {
		return cmd, false
	}
	if s.OnGround && math.Abs(x-1600) <= 18 && y >= -70 && y < 50 && math.Abs(z+103.875) < 2 {
		// At the top of the freight lift the AAS can still select the
		// lower floor. Walk onto the supported north gallery to rejoin.
		return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, quake.Vec3{1600, 68, -103.875}, "fact1_freight_lift_exit", 125)
	}
	if x < 1350 || x > 1425 || math.Abs(y-544) > 24 || z < -110 || z > 36 {
		return cmd, false
	}
	for _, mover := range s.Movers {
		if mover.Model != 33 || !mover.SolidKnown || mover.Solid != 31 {
			continue
		}
		below := s.Self
		below[2] -= 3
		floor := g.TracePlayerWithMovers(s.Self, below, false, []quake.Mover{mover})
		static := g.TracePlayer(s.Self, below, false)
		onDeck := floor.Valid && !floor.StartSolid && floor.Fraction < static.Fraction && floor.Normal[2] >= .7
		switch {
		case x >= 1371 && onDeck && mover.Origin[2] >= -2:
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, quake.Vec3{1440, 544, 24.125}, "fact1_gallery_platform_exit", 120)
		case x >= 1371 && onDeck && mover.Origin[2] > -118:
			// A corner of the hull can catch the ascending train. Move
			// to its center before trying to step off at the upper stop.
			if x < 1394 || math.Abs(y-544) > 4 {
				if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, quake.Vec3{1400, 544, z}, "fact1_gallery_platform_center", 105); ok {
					return move, true
				}
			}
			cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
			p.World.Command.MoveSource = "fact1_gallery_platform_ride"
			return cmd, true
		case s.OnGround && z >= -106 && z <= -92 && mover.Origin[2] <= -118:
			target := quake.Vec3{1400, 544, -103.875}
			if x < 1376 && math.Abs(y-target[1]) > 5 {
				target[0] = 1368
			}
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "fact1_gallery_platform_board", 125)
		}
	}
	return cmd, false
}

func (p *Planner) fact1GalleryShelfDrop(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if s.Map != "fact1" || !p.fact1GalleryReached || p.World.Goal != "reach_level_exit" {
		return cmd, false
	}
	if p.jump == nil {
		x, y, z := s.Self[0], s.Self[1], s.Self[2]
		g, route := p.World.Geometry, p.World.Route
		if !s.OnGround || s.Ducked || s.Health <= 0 || p.elevator != nil || g == nil ||
			x < 1442 || x > 1480 || math.Abs(y-544) > 16 || math.Abs(z-24.125) > 2 ||
			len(route) == 0 || route[0].Kind != 7 || route[0].ToArea != 679 {
			return cmd, false
		}
		above := quake.Vec3{1504, 544, z}
		below := above
		below[2] = -130
		path := g.TracePlayerWithEntities(s.Self, above, false, s.Movers, s.CollisionBodies)
		floor := g.TracePlayerWithEntities(above, below, false, s.Movers, s.CollisionBodies)
		damage := estimatedDropDamage(z-floor.End[2], s.SelfVelocity[2], s.Gravity)
		if !path.Valid || path.StartSolid || path.Fraction < 1 || !floor.Valid || floor.StartSolid ||
			floor.Fraction >= 1 || floor.Normal[2] < .7 || math.Abs(floor.End[2]+92) > 3 ||
			!affordableDrop(s.Health, damage) || g.PlayerTouchesHazard(floor.End) ||
			g.LaserMoveHazard(s.Self, above) || g.LaserMoveHazard(above, floor.End) {
			return cmd, false
		}
		landing := floor.End
		landing[2] += .125
		p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, phase: 2,
			speed: 115, drop: true, expectedDamage: damage, fact1GalleryDrop: true}
	}
	if !p.jump.fact1GalleryDrop {
		return cmd, false
	}
	aim := p.World.Command.AimSource
	move, active := p.jumpCommand(quake.UserCmd{Msec: cmd.Msec, Yaw: cmd.Yaw, Pitch: cmd.Pitch})
	p.World.Command.AimSource = aim
	return copyRouteMovement(cmd, move, s), active
}

func (p *Planner) fact1GalleryWestBridge(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "fact1" || !p.fact1GalleryReached || p.World.Geometry == nil ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Ducked || s.Health <= 0 ||
		p.jump != nil || p.elevator != nil || x <= 1288 || x > 1370 || y < 916 || y > 970 ||
		z < -30 || z > -21 {
		return cmd, false
	}
	for _, step := range p.World.Route[:min(4, len(p.World.Route))] {
		if step.Kind == 7 && step.ToArea == 62 {
			// The lowered brush closes the apparent navigation gap.
			// Verify support while crossing it at walking speed.
			target := quake.Vec3{1284, 944, z}
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "fact1_gallery_west_bridge", 115)
		}
	}
	return cmd, false
}

func (p *Planner) fact1GalleryCatwalk(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	d, route := p.World.Campaign, p.World.Route
	if s.Map != "fact1" || !p.fact1GalleryReached || p.World.Geometry == nil ||
		d == nil || d.State != "disable_fact1_lasers" || p.World.Goal != "reach_level_exit" ||
		!s.OnGround || s.Ducked || s.Health <= 0 || p.jump != nil || p.elevator != nil ||
		x <= 403 || x > 1270 || math.Abs(y-960) > 40 || z < -26 || z > -5 || len(route) == 0 {
		return cmd, false
	}
	switch route[0].ToArea {
	case 83, 87, 88, 89, 410, 1436:
		target := quake.Vec3{max(398, x-28), 960, z}
		speed := 155.0
		source := "fact1_gallery_catwalk"
		for _, enemy := range s.Enemies {
			if enemy.Class == "monster_berserk" && enemy.ClearShot != nil && *enemy.ClearShot &&
				enemy.Origin[0] < x && quake.Horizontal(s.Self, enemy.Origin) < 180 &&
				math.Abs(enemy.Origin[2]-z) <= 24 {
				// Back along the same support before a close melee hit
				// can knock the player sideways off the catwalk.
				target[0] = min(1266, x+42)
				speed = 240
				source = "fact1_gallery_catwalk_backpedal"
				break
			}
		}
		// Keep the checked walking line while aiming independently.
		// A sidestep here can drop the player into the lava basin.
		return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, source, speed)
	default:
		return cmd, false
	}
}

func (p *Planner) fact1ApproachDrainValve(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "fact1" || d == nil || (d.State != "drain_fact1_lava" && d.State != "open_fact1_ladder") ||
		p.World.Goal != "reach_level_exit" || s.Teammate != nil || !s.OnGround || s.Ducked || s.Health <= 0 ||
		p.jump != nil || p.elevator != nil || !p.World.Geometry.MovementComplete() ||
		x < 720 || x > 1206 || y < 1048 || y > 1432 || math.Abs(z+671.875) > 3 {
		return cmd, false
	}
	// Follow the continuous bank around the gap while preserving combat aim.
	target := quake.Vec3{1088, 1272, z}
	if y < 1264 && x < 930 {
		target[0] = 856
	} else if d.State == "open_fact1_ladder" && x >= 1030 {
		// A shot can open the drain before the player reaches the plinth.
		// Keep moving along the supported bank toward the ladder descent.
		target = quake.Vec3{1221, 1248, z}
	} else if x > 1052 {
		return cmd, false
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "fact1_drain_valve_bank", 200)
}

func (p *Planner) fact1LeaveDrainValve(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "fact1" || p.World.Campaign == nil ||
		(p.World.Campaign.State != "disable_fact1_lasers" && p.World.Campaign.State != "open_fact1_ladder" &&
			!fact1GalleryPlatformStage(p.World.Campaign)) ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Ducked || s.Health <= 0 ||
		p.jump != nil || p.elevator != nil || !p.World.Geometry.MovementComplete() ||
		x < 1064 || x >= 1132 || y < 1224 || y > 1260 || math.Abs(z+663.875) > 10 || len(p.World.Route) == 0 {
		return cmd, false
	}
	next := p.World.Route[0]
	if next.Kind != 2 || next.Position[0] < 1132 || next.Position[0] > 1260 || math.Abs(next.Position[1]-y) > 24 {
		return cmd, false
	}
	// Take the short step off the valve plinth before resuming the route
	// to the far waypoint. Check the actual support for each step.
	target := quake.Vec3{1144, y, -671.875}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "fact1_leave_drain_valve", 120)
}

func (p *Planner) fact1CrossLavaBridge(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g := p.World.Geometry
	if s.Map != "fact1" || p.World.Campaign == nil || p.World.Campaign.State != "cross_fact1_lava_bridge" ||
		s.Health <= 0 || !g.MovementComplete() {
		return cmd, false
	}
	aligned := false
	for _, mover := range s.Movers {
		if mover.Model == 88 && mover.SolidKnown && mover.Solid == 31 {
			aligned = math.Abs(math.Remainder(mover.Angles[2], 360)) < .5
			if !aligned {
				p.fact1BridgeSawUnaligned = true
			} else if p.fact1BridgeSawUnaligned {
				p.fact1BridgeAlignedAt = s.Frame
				p.fact1BridgeSawUnaligned = false
			}
			break
		}
	}
	// Wait on the south bank outside the rotating brush's sweep. From
	// y=740 the player can block the brush and reverse its opening.
	if s.Self[1] < 696 || s.Self[1] >= fact1LavaBridgeFarBankY || math.Abs(s.Self[0]-864) > 10 ||
		s.Self[2] < -687 || s.Self[2] > -666 {
		return cmd, false
	}
	// The bridge stays aligned for 30 server ticks. Allow boarding only
	// near the start of that window so there is time to reach solid floor.
	if !aligned || p.fact1BridgeAlignedAt == 0 || s.Self[1] < 760 && s.Frame-p.fact1BridgeAlignedAt > 10 ||
		!p.fact1BridgeLaneSupported(s) {
		cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
		p.World.Command.MoveSource = "fact1_wait_lava_bridge"
		return cmd, true
	}
	cmd.Up = 0
	p.World.Command.MoveSource = "fact1_cross_lava_bridge"
	return worldMove(cmd, s, 864-s.Self[0], 56, 280, cmd.Buttons&1 != 0), true
}

func (p *Planner) fact1BridgeLaneSupported(s quake.Snapshot) bool {
	g := p.World.Geometry
	from := s.Self
	for from[1] < fact1LavaBridgeFarBankY {
		raised := quake.Vec3{from[0], from[1], from[2] + 10}
		ahead := quake.Vec3{864, math.Min(fact1LavaBridgeFarBankY, from[1]+8), raised[2]}
		below := ahead
		below[2] -= 28
		walk := g.TracePlayerWithEntities(raised, ahead, false, s.Movers, s.CollisionBodies)
		floor := g.TracePlayerWithEntities(ahead, below, false, s.Movers, nil)
		if !walk.Valid || walk.StartSolid || walk.Fraction < 1 || !floor.Valid || floor.StartSolid ||
			floor.Fraction >= 1 || floor.Normal[2] < .7 || g.PlayerTouchesHazard(floor.End) {
			return false
		}
		from = floor.End
		from[2] += .125
	}
	return true
}

func (p *Planner) fact1BridgeRampStep(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if s.Map != "fact1" || p.World.Campaign == nil || p.World.Campaign.State != "call_fact1_lava_bridge" ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Ducked || s.Health <= 0 ||
		p.jump != nil || p.elevator != nil || !p.World.Geometry.MovementComplete() ||
		s.Self[2] < -557 || s.Self[2] > -523 || len(p.World.Route) == 0 {
		return cmd, false
	}
	wp := p.World.Route[0]
	target := wp.Position
	speed := 120.
	x, y := s.Self[0], s.Self[1]
	probe := s
	switch {
	case x >= 960 && x <= 999 && math.Abs(y-465) <= 24:
		switch {
		case wp.Kind == 2 && wp.ToArea == 1066 && target[0] > x:
		case wp.Kind == 7 && wp.ToArea == 962 && x < 997:
			// Reach the east crest before turning north toward the drop.
			target = quake.Vec3{1012, y, -523.875}
			speed = 150
		default:
			return cmd, false
		}
	case x > 925 && x <= 959 && y >= 510 && y <= 644 &&
		wp.Kind == 7 && wp.ToArea == 962 && wp.Position[0] < x:
		// The north end of the trough also has a west-facing ramp.
		// Climb it squarely before turning toward its walk-off edge.
		target = quake.Vec3{920, y, -523.875}
	case x >= 913 && x <= 925 && y >= 510 && y < 632 &&
		wp.Kind == 7 && wp.ToArea == 962 && wp.Position[0] < 940:
		// Once on the crest, follow the shelf to the departure instead
		// of steering diagonally into the steep side of the ramp.
		target = quake.Vec3{x, 640, -523.875}
		// Network origins are quantized to eighths. Start the slope
		// trace one unit of that precision above the observed contact.
		probe.Self[2] += .125
	default:
		return cmd, false
	}
	// The horizontal hazard probe reads the 45-degree slope as a wall.
	// Use a checked hull step that follows the rising surface.
	decision := p.World.Command
	move, _ := p.bunk1SupportedRouteMoveAtSpeed(probe, cmd, target, "fact1_bridge_ramp_step", cmd.Buttons&1 != 0, speed)
	if move.Forward == 0 && move.Side == 0 {
		p.World.Command = decision
		return cmd, false
	}
	return move, true
}

func (p *Planner) planFact1BridgeCrestDrop(s quake.Snapshot) bool {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "fact1" || p.World.Campaign == nil || p.World.Campaign.State != "call_fact1_lava_bridge" ||
		x < 913 || x > 928 || y < 630 || y > 649 || z < -536 || z > -520 || len(p.World.Route) == 0 {
		return false
	}
	next := p.World.Route[0]
	if next.Kind != 7 || next.ToArea != 962 || next.Position[0] > 940 {
		return false
	}
	// The AAS landing lies underneath the upper lip. Select a point
	// farther onto the lower bank and use the standard checked walk-off.
	return p.planWalkOffRoute([]quake.Waypoint{
		{Kind: 7, ToArea: 962, Position: s.Self},
		{Kind: 7, ToArea: 962, Position: quake.Vec3{x, 684, -672}},
	})
}

func (p *Planner) planFact1LaserLedgeDrop(s quake.Snapshot) bool {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	d, route := p.World.Campaign, p.World.Route
	if s.Map != "fact1" || d == nil || d.State != "disable_fact1_lasers" ||
		x < 1527 || x > 1544 || y < -280 || y > -245 || z < -82 || z > -71 ||
		len(route) == 0 || route[0].Kind != 7 || route[0].ToArea != 2694 {
		return false
	}
	// The westbound reach runs into the inner wall of the recess.
	// The floor to the east connects to the same switch by a short drop.
	return p.planWalkOffRoute([]quake.Waypoint{
		{Kind: 7, ToArea: 2621, Position: s.Self},
		{Kind: 7, ToArea: 2621, Position: quake.Vec3{1567, y, -104}},
	})
}

func (p *Planner) fact1LiftGalleryJump(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	route := p.World.Route
	if s.Map != "fact1" || p.World.Campaign == nil ||
		(p.World.Campaign.State != "disable_fact1_lasers" && !fact1GalleryPlatformStage(p.World.Campaign)) ||
		p.World.Goal != "reach_level_exit" || s.Health <= 0 || p.jump != nil || p.elevator != nil ||
		len(route) == 0 {
		return cmd, false
	}
	var launch, landing quake.Vec3
	minImpulse := 230.
	first := x >= 1331 && x <= 1378 && y >= 628 && y <= 696 && z >= -612 && z <= -540 &&
		len(route) >= 2 && route[0].Kind == 5 && route[0].ToArea == 907 && route[1].ToArea == 907
	switch {
	case first:
		// Take off from the broad shelf before the descending brush.
		launch = quake.Vec3{1358, 672, -577.875}
		landing = route[1].Position
		landing[2] += .125
	case x >= 1195 && x <= 1290 && y >= 652 && y <= 690 && z >= -598 && z <= -584 &&
		(route[0].ToArea == 900 || route[0].ToArea == 901 || route[0].ToArea == 1008):
		// Brake on the intermediate platform and jump uphill to the
		// ladder landing. The ordinary approach runs off the ledge.
		launch = quake.Vec3{1246, 666, -588.7}
		landing = quake.Vec3{1216, 640, -555.84375}
		minImpulse = 260 // lower envelope for the 25 ms jump command
	default:
		return cmd, false
	}
	if s.OnGround && !s.Ducked && quake.Horizontal(s.Self, launch) <= 9 &&
		math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1]) <= 70 {
		below := landing
		below[2] -= 2
		g := p.World.Geometry
		floor := g.TracePlayerWithEntities(landing, below, false, s.Movers, s.CollisionBodies)
		if floor.Valid && !floor.StartSolid && floor.Fraction < 1 && floor.Normal[2] >= .7 &&
			!g.PlayerTouchesHazard(landing) && campaignJumpArcClear(g, s, s.Self, landing, minImpulse) {
			p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, phase: 2,
				speed: quake.Horizontal(s.Self, landing) / .55, motionMsec: 25, steerVelocity: true}
			return p.jumpCommand(cmd)
		}
	}
	// Line up on the shelf first. Jumping straight from the lift's exit
	// carries the player north past the edge of the landing.
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	p.World.Command.MoveSource = "fact1_lift_gallery_align"
	align := launch
	if first && y < 660 {
		// Follow the wider east side until clear of the south corner.
		// Cutting diagonally adds westward input while the player is
		// already sliding west off the shelf.
		align[0] = 1368
	} else if !first && x < 1236 {
		// A landing on the west end of the shelf can be below the
		// recommended takeoff. Follow its supported edge east first.
		align[1] = 678
	}
	if !s.OnGround {
		dx := (align[0]-x)*5 - s.SelfVelocity[0]
		dy := (align[1]-y)*5 - s.SelfVelocity[1]
		return worldMove(cmd, s, dx, dy, 300, false), true
	}
	if quake.Horizontal(s.Self, launch) <= 9 {
		return cmd, true
	}
	probe := s
	probe.Self[2] += .125
	move, _ := p.bunk1SupportedRouteMoveAtSpeed(probe, cmd, align, "fact1_lift_gallery_align", false, 120)
	return move, true
}

func (p *Planner) fact1GalleryRampWalk(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	d, route := p.World.Campaign, p.World.Route
	if s.Map != "fact1" || d == nil || d.State != "disable_fact1_lasers" && !fact1GalleryPlatformStage(d) ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Ducked || s.Health <= 0 || p.elevator != nil ||
		p.jump != nil && (p.jump.drop || p.jump.phase >= 2) || !p.World.Geometry.MovementComplete() ||
		x < 1145 || x > 1222 || y <= 332 || y > 388 || z < -82 || z > -68 || len(route) == 0 ||
		route[0].Kind != 2 || route[0].ToArea != 755 {
		return cmd, false
	}
	// The recessed gallery has a continuous sloping floor. Walk onto it
	// before the ordinary gap-jump planner considers reaches farther ahead.
	target := quake.Vec3{1216, 332, z}
	move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "fact1_gallery_ramp_walk", 115)
	if ok {
		p.jump = nil
	}
	return move, ok
}

func (p *Planner) fact1ClimbGalleryLadder(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	g := p.World.Geometry
	if s.Map != "fact1" || p.World.Campaign == nil ||
		(p.World.Campaign.State != "disable_fact1_lasers" && !fact1GalleryPlatformStage(p.World.Campaign)) ||
		p.World.Goal != "reach_level_exit" || s.Health <= 0 || p.jump != nil || p.elevator != nil ||
		x < 1160 || x > 1258 || y < 390 || y > 430 || z < -561 || z > -25 || !g.MovementComplete() {
		return cmd, false
	}
	if x < 1208 || y > 417 || x > 1230 && s.OnGround {
		if !s.OnGround || len(p.World.Route) == 0 || p.World.Route[0].Kind != 6 {
			return cmd, false
		}
		// The ladder reach is above the floor, across a beveled approach.
		// Follow the supporting floor before turning into the ladder.
		approachY := y
		if y > 417 {
			approachY = 400
		}
		target := quake.Vec3{1216, approachY, z}
		if x < 1175 && z >= -99 && z <= -82 && y > 403 {
			// The lower corner has a raised step directly toward the ladder.
			// Walk around its west end before crossing the step to the east.
			target = quake.Vec3{1164, 398, z}
			if x > 1165 {
				target[1] = y
			}
		}
		move, _ := p.bunk1SupportedRouteMoveAtSpeed(s, cmd, target, "fact1_gallery_ladder_approach", false, 90)
		return move, true
	}
	const ladderContents = 0x20000000
	contents, known := g.StaticPointContents(quake.Vec3{x, 383, z})
	if !known || contents&ladderContents == 0 {
		// At the top the standing hull still touches the ladder below
		// its center. Keep climbing until the feet clear the brush.
		feet, ok := g.StaticPointContents(quake.Vec3{x, 383, z - 23})
		if !ok || feet&ladderContents == 0 {
			return cmd, false
		}
	}
	cmd.Yaw = -16384 - s.DeltaAngles[1]
	cmd.Pitch = -8192 - s.DeltaAngles[0]
	cmd.Forward, cmd.Side, cmd.Up = 150, 0, 0
	cmd.Buttons &^= 1
	p.World.Command.MoveSource, p.World.Command.AimSource = "fact1_gallery_ladder", "route"
	return cmd, true
}

func (p *Planner) fact1EnterPipe(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if s.Map != "fact1" || p.World.Campaign == nil || p.World.Campaign.State != "descend_fact1_pipe" ||
		p.World.Goal != "reach_level_exit" || s.Health <= 0 || !p.World.Geometry.MovementComplete() {
		return cmd, false
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !s.OnGround {
		if x >= 238 && x < 320 && math.Abs(y-416) <= 12 && z > -600 && z <= 42 {
			cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
			p.World.Command.MoveSource = "fact1_pipe_fall"
			return cmd, true
		}
		return cmd, false
	}
	if s.Ducked || x < 151 || x > 250 || math.Abs(y-416) > 16 || z < 22 || z > 42 {
		return cmd, false
	}
	openLeaves := 0
	for _, mover := range s.Movers {
		if mover.SolidKnown && (mover.Model == 78 && math.Abs(mover.Angles[2]-270) < 1 ||
			mover.Model == 79 && math.Abs(mover.Angles[2]-90) < 1) {
			openLeaves++
		}
	}
	if openLeaves != 2 {
		cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
		p.World.Command.MoveSource = "fact1_wait_pipe_hatch"
		return cmd, true
	}
	// Climb the successive low rims and slow before stepping off. The
	// residual horizontal velocity carries the player down the open shaft.
	dir := quake.Vec3{1, 0, 0}
	speed := 100.
	if x < 218 && math.Abs(y-416) > 3 {
		dir = quake.Vec3{0, math.Copysign(1, 416-y), 0}
		speed = min(70, 10*math.Abs(y-416))
	}
	if x >= 220 {
		speed = 44
	}
	velocity := quake.Vec3{dir[0] * speed, dir[1] * speed, -80}
	if _, clear := p.bunk1SupportedRouteStep(s.Self, velocity, s.Movers, s.CollisionBodies); !clear {
		if x < 229 || math.Abs(y-416) > 6 || math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1]) > 50 ||
			!p.fact1PipeDropClear(s) {
			return cmd, false
		}
	}
	cmd.Up = 0
	p.World.Command.MoveSource = "fact1_pipe_entry"
	return worldMove(cmd, s, dir[0], dir[1], speed, cmd.Buttons&1 != 0), true
}

func (p *Planner) fact1PipeDropClear(s quake.Snapshot) bool {
	g := p.World.Geometry
	entry := quake.Vec3{256, s.Self[1], s.Self[2]}
	trace := g.TracePlayerWithEntities(s.Self, entry, false, s.Movers, s.CollisionBodies)
	if !trace.Valid || trace.StartSolid || trace.Fraction < 1 {
		return false
	}
	for _, x := range []float64{256, 284, 312} {
		entry[0] = x
		water := quake.Vec3{x, entry[1], -600}
		contents, known := g.StaticPointContents(water)
		trace := g.TracePlayerWithEntities(entry, water, false, s.Movers, nil)
		if !known || contents&32 == 0 || contents&24 != 0 || !trace.Valid || trace.StartSolid || trace.Fraction < 1 {
			return false
		}
	}
	return true
}

func (p *Planner) fact1PipeBreathe(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g := p.World.Geometry
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	const water, dangerousLiquid = 32, 24
	if s.Map != "fact1" || !p.fact1PipeDescended || s.Health <= 0 ||
		x < 120 || x > 470 || y < 277 || y > 580 || z > -580 {
		p.fact1PipeSubmergedAt = 0
		return cmd, false
	}
	contents, known := g.StaticPointContents(s.EyePoint())
	if !known || contents&water == 0 || contents&dangerousLiquid != 0 {
		p.fact1PipeSubmergedAt = 0
		return cmd, false
	}
	if p.fact1PipeSubmergedAt == 0 || s.Frame < p.fact1PipeSubmergedAt {
		p.fact1PipeSubmergedAt = s.Frame
	}
	if s.Frame-p.fact1PipeSubmergedAt < 45 {
		return cmd, false
	}
	laneClear := func(from, to quake.Vec3) bool {
		path := g.TracePlayerWithEntities(from, to, s.Ducked, s.Movers, s.CollisionBodies)
		return path.Valid && !path.StartSolid && path.Fraction == 1 && !g.PlayerTouchesHazard(to)
	}
	above := s.Self
	above[2] = -600
	if laneClear(s.Self, above) {
		cmd.Forward, cmd.Side, cmd.Up = 0, 0, 300
		p.World.Command.MoveSource = "fact1_pipe_surface"
		return cmd, true
	}
	// The eastern overhang traps a player rising directly underneath it.
	// Swim to the adjacent open pool before requesting upward motion.
	pocket := quake.Vec3{365, 335, z}
	if y > 460 {
		pocket[1] = 550
	}
	if x < 240 {
		pocket[0], pocket[1] = 267, 416
	}
	above[0], above[1] = pocket[0], pocket[1]
	distance := quake.Horizontal(s.Self, pocket)
	if distance < 1 || !laneClear(s.Self, pocket) || !laneClear(pocket, above) {
		return cmd, false
	}
	delta := quake.Vec3{pocket[0] - x, pocket[1] - y, 0}
	move, ok := swimToward(s, cmd, delta, min(200/distance, 12))
	if !ok && cmd.Buttons&1 == 0 {
		cmd.Pitch = -s.DeltaAngles[0]
		cmd.Yaw = quake.YawTo(s.Self, pocket, s.DeltaAngles[1])
		move, ok = swimToward(s, cmd, delta, min(200/distance, 12))
		if ok {
			p.World.Command.AimSource = "fact1_pipe_route"
		}
	}
	if ok {
		p.World.Command.MoveSource = "fact1_pipe_air_pocket"
	}
	return move, ok
}

func (p *Planner) fact1PipeShelfRejoin(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	d, route := p.World.Campaign, p.World.Route
	if s.Map != "fact1" || d == nil || d.State != "call_fact1_lava_bridge" || p.World.Goal != "reach_level_exit" ||
		s.Health <= 0 || !s.OnGround || s.Ducked || p.jump != nil || p.elevator != nil ||
		x < 384 || x > 422 || y < 288 || y > 342 || math.Abs(z+551.875) > 2 || len(route) == 0 ||
		route[0].ToArea != 3035 && route[0].ToArea != 1895 || !p.World.Geometry.MovementComplete() {
		return cmd, false
	}
	// Follow the supporting shelf around the overhang instead of treating
	// the next AAS elevation change as an immediate drop.
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, quake.Vec3{384, 343, z}, "fact1_pipe_shelf_rejoin", 105)
}

func (p *Planner) fact1PipeWaterJump(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if s.Map != "fact1" || p.World.Campaign == nil || p.World.Campaign.State != "call_fact1_lava_bridge" ||
		p.World.Goal != "reach_level_exit" || s.Health <= 0 ||
		s.Self[0] < 350 || s.Self[0] > 397 || math.Abs(s.Self[1]-496) > 10 || s.Self[2] < -610 || s.Self[2] > -530 {
		return cmd, false
	}
	const waterJumpFlag = 8
	if s.PMFlags&waterJumpFlag != 0 {
		cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
		p.World.Command.MoveSource = "fact1_pipe_water_jump"
		return cmd, true
	}
	if s.OnGround || s.Ducked || s.PMTime != 0 || len(p.World.Route) == 0 ||
		p.World.Route[0].Kind != 9 || p.World.Route[0].ToArea != 1886 {
		return cmd, false
	}
	g := p.World.Geometry
	mid, midKnown := g.StaticPointContents(s.Self)
	eye, eyeKnown := g.StaticPointContents(s.EyePoint())
	if !midKnown || !eyeKnown || mid&32 == 0 || mid&24 != 0 || eye != 0 {
		return cmd, false
	}
	// Aim diagonally into the ledge. Straight ahead, the two checks made
	// by native PM_CheckSpecialMovement do not see the water-jump opening.
	lip := quake.Vec3{s.Self[0] + 24.575, s.Self[1] - 17.207, s.Self[2] + 4}
	low, lowKnown := g.StaticPointContents(lip)
	lip[2] += 16
	high, highKnown := g.StaticPointContents(lip)
	if !lowKnown || !highKnown || low&1 == 0 || high != 0 {
		return cmd, false
	}
	cmd.Pitch = -s.DeltaAngles[0]
	cmd.Yaw = quake.YawTo(s.Self, lip, s.DeltaAngles[1])
	cmd.Forward, cmd.Side, cmd.Up = 220, 0, 200
	cmd.Buttons &^= 1
	p.World.Command.MoveSource = "fact1_pipe_water_jump"
	p.World.Command.AimSource = "route"
	return cmd, true
}

func (p *Planner) fact2MachineryGoal(s quake.Snapshot) (quake.Vec3, bool) {
	for _, mover := range s.Movers {
		if mover.Model == 70 && mover.SolidKnown && math.Abs(mover.Origin[1]) > 1 {
			// This switch stays pressed and sets the flag consumed on
			// re-entering the Receiving Area from the Processing Plant.
			p.fact2MachineryStopped = true
			break
		}
	}
	return fact2MachinerySwitch, !p.fact2MachineryStopped
}

func (p *Planner) fact2EntryGoal(s quake.Snapshot, d *CampaignDecision) (quake.Vec3, bool) {
	if os.Getenv("Q2_FACT2_ENTRY_ROUTE") != "1" || p.fact2MachineryStopped {
		return quake.Vec3{}, false
	}
	for _, mover := range s.Movers {
		if !mover.SolidKnown {
			continue
		}
		if mover.Model == 122 && mover.Origin[0] > 1 {
			p.fact2EntryLasersDisabled = true
		}
		for i, button := range fact2Controls {
			translation := mover.Origin[0]*button.direction[0] + mover.Origin[1]*button.direction[1]
			if mover.Model == button.model && translation > 1 {
				p.fact2EntryButtons |= 1 << i
				if button.model == 57 && p.fact2FirstMachinePressedAt == 0 {
					p.fact2FirstMachinePressedAt = s.Frame
				}
			}
		}
	}
	if !p.fact2EntryLasersDisabled {
		d.State = "disable_fact2_entry_lasers"
		return fact2EntryLaserSwitch, true
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.OnGround && x >= 574 && x < 1290 && y > -1110 && y < -630 && math.Abs(z-24.125) < 3 {
		p.fact2EntryLiftRidden = true
	}
	if s.OnGround && x >= 1380 && x < 1510 && y > -1240 && y < -1140 && math.Abs(z+39.875) < 3 {
		p.fact2EntryLiftRidden = true
	}
	if s.OnGround && x >= 574 && x < 1040 && y > -850 && y < -480 && math.Abs(z+167.875) < 3 &&
		p.fact2EntryButtons&(1<<3) == 0 {
		// The lower floor is reachable again after a fall from the
		// catwalk. Preserve the pressed buttons and take the lift back up.
		p.fact2EntryLiftRidden = false
	}
	button, ok := p.fact2PendingControl()
	if !p.fact2EntryLiftRidden && ok && button.model == 38 && s.OnGround && fact2FirstMachineSouthFloor(s.Self) {
		p.fact2EntryLiftRidden = true
	}
	if !p.fact2EntryLiftRidden && ok && button.model == 56 &&
		x >= 18 && x <= 608 && y >= -2710 && y <= -2628 && math.Abs(z+167.875) <= 3 {
		// The third switch stays pressed across respawns. A player already
		// near its conveyor can return to the west lift from here.
		p.fact2EntryLiftRidden = true
	}
	if !p.fact2EntryLiftRidden && ok && button.model == 55 &&
		x >= -1230 && x <= -440 && y >= -2640 && y <= -1420 && z >= -171 && z <= 28 {
		p.fact2EntryLiftRidden = true
	}
	if !p.fact2EntryLiftRidden && ok && button.model == 58 && fact2SixthMachineLower(s.Self) {
		p.fact2EntryLiftRidden = true
	}
	if !p.fact2EntryLiftRidden && ok && button.model == 49 && fact2SeventhBridgeSide(s.Self) {
		p.fact2EntryLiftRidden = true
	}
	if !p.fact2EntryLiftRidden {
		d.State = "ride_fact2_entry_lift"
		return fact2EntryLiftDock, true
	}
	if !ok {
		return quake.Vec3{}, false
	}
	d.State = "approach_fact2_machine"
	switch button.model {
	case 68, 69, 57:
		d.State = "approach_fact2_first_machine"
	case 38, 74:
		if x >= 574 && x <= 1490 && y > -1180 && y < -630 && z > -37 && z <= 28 {
			// A respawn can put the player back on the entry catwalk.
			// Reach the first machine's lower lane without touching its switch again.
			d.State = "rejoin_fact2_first_machine"
			return quake.Vec3{1448, -1172, -39.875}, true
		}
		if button.model == 38 || x >= 1275 && x <= 1526 && y >= -1464 && y <= -1115 && math.Abs(z+39.875) <= 4 {
			// A later respawn can put the player behind the same
			// platform with the second switch already pressed.
			d.State = "approach_fact2_second_machine"
		}
	case 49:
		if fact2SeventhBridgeSide(s.Self) {
			return quake.Vec3{-518, -896, 88.125}, true
		}
	}
	return button.stand, true
}

func (p *Planner) fact2PendingControl() (fact2Control, bool) {
	for i, button := range fact2Controls {
		if p.fact2EntryButtons&(1<<i) == 0 {
			return button, true
		}
	}
	return fact2Control{}, false
}

func (p *Planner) fact2RideEntryLift(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d, g := p.World.Campaign, p.World.Geometry
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "fact2" || d == nil || g == nil || s.Health <= 0 || p.jump != nil || p.elevator != nil {
		return cmd, false
	}
	if (d.State == "approach_fact2_first_machine" || d.State == "rejoin_fact2_first_machine") &&
		s.OnGround && x >= 567 && x < 814 &&
		math.Abs(y-fact2EntryLiftDock[1]) <= 25 && math.Abs(z-24.125) < 3 {
		// The upper catwalk is open to the lower floor on both sides.
		// Keep the policy's aim and fire while following its supported lane.
		target := quake.Vec3{820, -701, 24.125}
		if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "fact2_entry_lift_upper_rejoin", 220); ok {
			return move, true
		}
		cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
		p.World.Command.MoveSource = "fact2_entry_lift_upper_wait"
		return cmd, true
	}
	if d.State != "ride_fact2_entry_lift" || p.World.Goal != "reach_level_exit" ||
		x < 508 || x > 610 || math.Abs(y-fact2EntryLiftDock[1]) > 25 || z < -195 || z > 58 {
		return cmd, false
	}
	if s.OnGround && x >= 574 && math.Abs(z+167.875) < 3 &&
		(math.Abs(y-fact2EntryLiftDock[1]) > 3 || x > 582) {
		return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, fact2EntryLiftDock, "fact2_entry_lift_align", 95)
	}
	for _, mover := range s.Movers {
		if mover.Model != 119 || !mover.SolidKnown || mover.Solid != 31 || math.Abs(mover.Origin[1]-1) > 2 {
			continue
		}
		above, below := s.Self, s.Self
		above[2], below[2] = z+.25, z-4
		floor := g.TracePlayerWithMovers(above, below, false, []quake.Mover{mover})
		static := g.TracePlayer(above, below, false)
		if floor.Valid && !floor.StartSolid && floor.Fraction < static.Fraction && floor.Normal[2] >= .7 {
			if z >= 12 {
				target := quake.Vec3{592, fact2EntryLiftDock[1], 24.125}
				if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "fact2_entry_lift_exit", 260); ok {
					return move, true
				}
			} else if math.Abs(x-548) > 4 {
				target := quake.Vec3{548, fact2EntryLiftDock[1], z}
				if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "fact2_entry_lift_center", 95); ok {
					return move, true
				}
			}
			break
		}
		deckZ := mover.Origin[2] - 264
		if s.OnGround && math.Abs(z+167.875) < 3 && deckZ >= z-18 && deckZ <= z+16 {
			target := quake.Vec3{548, fact2EntryLiftDock[1], deckZ}
			if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "fact2_entry_lift_board", 130); ok {
				return move, true
			}
		}
	}
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	p.World.Command.MoveSource = "fact2_entry_lift_wait"
	return cmd, true
}

func fact2FirstMachineSouthFloor(at quake.Vec3) bool {
	return at[0] >= 1284 && at[0] <= 1526 && at[1] >= -1464 && at[1] <= -1438 &&
		math.Abs(at[2]+39.875) <= 2
}

func (p *Planner) fact2LeaveFirstMachine(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d, g := p.World.Campaign, p.World.Geometry
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "fact2" || d == nil || d.State != "approach_fact2_second_machine" ||
		g == nil || (p.World.Goal != "reach_level_exit" && p.World.Goal != "recover_health") ||
		s.Health <= 0 || p.elevator != nil || p.jump != nil {
		return cmd, false
	}
	if s.OnGround && !s.Ducked && x > 1296 && fact2FirstMachineSouthFloor(s.Self) && p.World.Navigation == "unreachable" {
		// The south floor is continuous, but the eastern AAS region
		// has no route to the second machine. Rejoin it west of the seam.
		target := quake.Vec3{1290, -1453, -39.875}
		return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "fact2_first_machine_south_rejoin", 135)
	}
	if x < 1275 || x > 1526 || y > -1115 || y < -1390 || math.Abs(z+39.875) > 4 ||
		y > -1160 && x < 1430 && !(p.World.Navigation == "unreachable" && x > 1388 && y <= -1146) ||
		x < 1292 && y < -1360 && p.World.Navigation != "unreachable" {
		return cmd, false
	}
	// A single machine activation raises the platform. Confirm its
	// native position before crossing the exposed floor.
	raised := false
	for _, mover := range s.Movers {
		if mover.Model == 54 && mover.SolidKnown && mover.Solid == 31 && mover.Origin == (quake.Vec3{}) {
			raised = true
			break
		}
	}
	if raised && s.OnGround && !s.Ducked &&
		p.fact2FirstMachinePressedAt > 0 && s.Frame-p.fact2FirstMachinePressedAt >= 24 {
		target := quake.Vec3{1284, -1374, -39.875}
		switch {
		case y > -1160:
			target = quake.Vec3{1448, -1172, -39.875}
		case y > -1240 && x < 1420:
			target = quake.Vec3{1432, y, -39.875}
		case y > -1343:
			target = quake.Vec3{1432, -1351, -39.875}
		case x > 1327:
			target = quake.Vec3{1320, -1351, -39.875}
		}
		if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "fact2_first_machine_platform", 105); ok {
			move.Msec = 35
			return move, true
		}
	}
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	p.World.Command.MoveSource = "fact2_first_machine_wait"
	return cmd, true
}

func (p *Planner) factoryExitButtonMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	if d == nil || p.World.Geometry == nil || p.World.Goal != "reach_level_exit" || !s.OnGround ||
		s.Health <= 0 || p.jump != nil || p.elevator != nil {
		return cmd, false
	}
	switch {
	case s.Map == "fact1" && d.State == "call_fact1_lava_bridge":
		if quake.Horizontal(s.Self, fact1LavaBridgeSwitch) <= 24 && math.Abs(s.Self[2]-fact1LavaBridgeSwitch[2]) <= 4 {
			return p.campaignTouchButtonModel(s, cmd, 13, "fact1_lava_bridge_switch", true)
		}
	case s.Map == "fact1" && d.State == "open_fact1_pipe":
		if quake.Horizontal(s.Self, fact1PipeSwitch) <= 24 && math.Abs(s.Self[2]-fact1PipeSwitch[2]) <= 4 {
			return p.campaignTouchButtonModel(s, cmd, 77, "fact1_pipe_switch", true)
		}
	case s.Map == "fact1" && d.State == "open_fact1_ladder":
		if quake.Horizontal(s.Self, fact1LadderSwitch) <= 24 && math.Abs(s.Self[2]-fact1LadderSwitch[2]) <= 4 {
			return p.campaignTouchButtonModel(s, cmd, 25, "fact1_ladder_switch", true)
		}
	case s.Map == "fact1" && d.State == "call_fact1_gallery_platforms":
		if quake.Horizontal(s.Self, fact1GalleryPlatformSwitch) <= 24 && math.Abs(s.Self[2]-fact1GalleryPlatformSwitch[2]) <= 4 {
			return p.campaignTouchButtonModel(s, cmd, 32, "fact1_gallery_platform_switch", true)
		}
	case s.Map == "fact1" && d.State == "disable_fact1_lasers":
		if quake.Horizontal(s.Self, fact1LaserSwitch) <= 24 && math.Abs(s.Self[2]-fact1LaserSwitch[2]) <= 4 {
			return p.campaignTouchButtonModel(s, cmd, 56, "fact1_laser_switch", true)
		}
	case s.Map == "fact2" && d.State == "stop_fact2_machinery":
		if quake.Horizontal(s.Self, fact2MachinerySwitch) <= 24 && math.Abs(s.Self[2]-fact2MachinerySwitch[2]) <= 4 {
			return p.campaignTouchButtonModel(s, cmd, 70, "fact2_machinery_switch", false)
		}
	case s.Map == "fact2" && d.State == "disable_fact2_entry_lasers":
		if quake.Distance(s.Self, fact2EntryLaserSwitch) <= 24 {
			return p.campaignTouchButtonModel(s, cmd, 122, "fact2_entry_laser_switch", true)
		}
	case s.Map == "fact2" && (d.State == "approach_fact2_first_machine" ||
		d.State == "approach_fact2_second_machine" || d.State == "approach_fact2_machine"):
		if button, ok := p.fact2PendingControl(); ok && quake.Distance(s.Self, button.stand) <= 24 {
			return p.campaignTouchButtonModel(s, cmd, button.model, "fact2_machine_button", true)
		}
	case s.Map == "fact1" && d.State == "approach_fact1_power_exit":
		if quake.Horizontal(s.Self, fact1PowerExitStand) <= 32 && math.Abs(s.Self[2]-fact1PowerExitStand[2]) <= 4 {
			if move, ok := p.campaignTouchButtonModel(s, cmd, 85, "fact1_power_exit_button", true); ok {
				return move, true
			}
			// A low bevel separates the AAS landing from the console.
			// The native step check can traverse it with support.
			contact := quake.Vec3{2096, -288, -221.875}
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, contact, "fact1_power_exit_step", 80)
		}
	}
	return cmd, false
}
