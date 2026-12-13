package bot

import (
	"math"
	"os"

	"q2coopbot/internal/quake"
)

var (
	bunk1PoolJumpStart    = quake.Vec3{-1102, 1521, 88.125}
	bunk1PoolJumpLanding  = quake.Vec3{-1169, 1325, 88.125}
	bunk1WallThirdTakeoff = quake.Vec3{-1310, 670, 24.125}
)

// A landing can carry the bot past the walking waypoint on the first deck.
// In that case the checked approach to the second jump owns the next move.
func (p *Planner) bunk1DeckJumpRoute(s quake.Snapshot, route []quake.Waypoint) []quake.Waypoint {
	if os.Getenv("Q2_BUNK1_WALL_GAP_REJOIN") != "1" || !bunk1ReturnEnabled() ||
		s.Map != "bunk1" || !s.OnGround || p.World.Goal != "reach_level_exit" ||
		p.campaignDependency == nil || p.campaignDependency.DoorModel != 93 ||
		len(route) < 3 || route[0].Kind != 2 || route[1].ToArea != 3070 ||
		!p.bunk1BypassJump(route[1:]) {
		return route
	}
	anchor := route[0].Position
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if x >= -1220 && x <= -1198 && y >= anchor[1] && y <= 529 &&
		anchor[1] >= 475 && anchor[1] <= 505 && math.Abs(z-24.125) <= 4 && math.Abs(z-anchor[2]) <= 4 {
		return route[1:]
	}
	return route
}

// Damage on the takeoff brush can replan the route to the floor below.
// Check the known deck crossing again before giving up the higher route.
func (p *Planner) bunk1ResumeWallThirdGap(s quake.Snapshot, route []quake.Waypoint) bool {
	if !p.bunk1WallThirdGapEligible(s, route) || quake.Distance(s.Self, bunk1WallThirdTakeoff) > 2 {
		return false
	}
	if !p.planBunk1DeckJump(s, 3029) {
		return false
	}
	p.jump.forcefieldStage = 3
	return true
}

func (p *Planner) bunk1WallThirdGapEligible(s quake.Snapshot, route []quake.Waypoint) bool {
	if (os.Getenv("Q2_BUNK1_WALL_THIRD_GAP_REJOIN") != "1" && os.Getenv("Q2_BUNK1_FORCEFIELD_JUMP") != "1") || !bunk1ReturnEnabled() ||
		s.Map != "bunk1" || s.Teammate != nil || !s.OnGround || s.Health <= 0 ||
		p.World.Goal != "reach_level_exit" || p.World.Geometry == nil || p.jump != nil || p.elevator != nil ||
		p.campaignDependency == nil || p.campaignDependency.DoorModel != 93 || p.campaignDependency.ButtonMoved ||
		len(route) == 0 || route[0].Kind != 2 || route[0].Position[2] > s.Self[2]-32 {
		return false
	}
	return true
}

func (p *Planner) bunk1ApproachWallThirdGap(s quake.Snapshot, cmd quake.UserCmd, route []quake.Waypoint) (quake.UserCmd, bool) {
	if !p.bunk1WallThirdGapEligible(s, route) || p.Nav == nil || p.Nav.ExactAreaFor(s.Self) != 3066 ||
		math.Abs(s.Self[2]-bunk1WallThirdTakeoff[2]) > 2 {
		return cmd, false
	}
	distance := quake.Horizontal(s.Self, bunk1WallThirdTakeoff)
	if distance <= 2 || distance > 56 {
		return cmd, false
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, bunk1WallThirdTakeoff, "bunk1_wall_third_gap_rejoin", 110)
}

func (p *Planner) bunk1BypassJump(route []quake.Waypoint) bool {
	toExplosiveButton := bunk1ReturnEnabled() && p.World.Snapshot.Map == "bunk1" &&
		p.campaignDependency != nil && p.campaignDependency.DoorModel == 93
	return p.World.Goal == "reach_level_exit" && len(route) >= 2 &&
		route[0].Kind == 5 && route[1].Kind == 5 && route[0].ToArea == route[1].ToArea &&
		(p.bunk1AvoidLift || toExplosiveButton || p.bunk1LavaBridgeCrossed && route[0].ToArea == 848)
}

func bunk1JumpArrival(area int) float64 {
	switch area {
	case 3029:
		// The south deck meets a narrow brush used for the last takeoff.
		return 2
	case 848:
		return 4
	default:
		return 8
	}
}

// An AAS jump reach starts with a walking approach to its takeoff point.
// Commit to the jump only after reaching that point and checking the arc.
func (p *Planner) bunk1BypassJumpCommand(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	route := p.bunk1DeckJumpRoute(s, p.World.Route)
	if move, ok := p.bunk1WalkToPoolTakeoff(s, cmd, route); ok {
		return move, true
	}
	if move, ok := p.bunk1ApproachWallThirdGap(s, cmd, route); ok {
		return move, true
	}
	if len(route) == 0 && s.Map == "bunk1" && p.bunk1LavaBridgeCrossed && p.Nav != nil &&
		p.goalPoint == bunk1PoolButtonStand && quake.Distance(s.Self, bunk1PoolJumpStart) < 32 {
		// Near the lip, reacquire the jump even when this launch point
		// falls outside the standing AAS. The arc still has to verify.
		if _, reachable := p.campaignDependencyNavigator(s).Route(bunk1PoolJumpLanding, p.goalPoint); reachable {
			// A lip outside the AAS can still be connected to the run-up.
			// Keep the verified takeoff point instead of launching from the lip.
			if s.OnGround && p.jump == nil && quake.Distance(s.Self, bunk1PoolJumpStart) <= 10 &&
				p.planPoolRunupFromLip(s) {
				return p.jumpCommand(cmd)
			}
			route = []quake.Waypoint{{Position: bunk1PoolJumpStart, Kind: 5, Jump: true, ToArea: 848},
				{Position: bunk1PoolJumpLanding, Kind: 5, Jump: true, ToArea: 848}}
		}
	}
	if !p.bunk1BypassJump(route) || !s.OnGround {
		if p.bunk1ResumeWallThirdGap(s, route) {
			return p.jumpCommand(cmd)
		}
		return cmd, false
	}
	start, landing := route[0].Position, route[1]
	arrival := bunk1JumpArrival(landing.ToArea)
	approachSpeed := 120.0
	if landing.ToArea == 3070 {
		start = quake.Vec3{-1205, 523, 24}
		// The jump can be within arrival range while its run-up would
		// leave the narrow strip. Finish lateral alignment before testing it.
		if math.Abs(s.Self[0]-start[0]) > 2 {
			line := quake.Vec3{start[0], s.Self[1], s.Self[2]}
			return p.bunk1SupportedRouteMoveAtSpeed(s, cmd, line, "bunk1_second_gap_align", false, 35)
		}
	}
	if landing.ToArea == 848 {
		start = bunk1PoolJumpStart
		approachSpeed = 80
	}
	p.World.Command.MoveSource = "none"
	p.World.Command.LimitReason = "bunk1_jump_approach_blocked"
	distance := quake.Horizontal(s.Self, start)
	level := math.Abs(s.Self[2]-start[2]) <= 8
	switch {
	case landing.ToArea == 848:
		if level && distance <= 3 && p.planBunk1DeckJump(s, 848) {
			return p.jumpCommand(cmd)
		}
		if distance <= 1.5 {
			p.World.Command.LimitReason = "bunk1_water_jump_unverified"
			return cmd, true
		}
	case distance <= arrival && level:
		if p.planBunk1DeckJump(s, landing.ToArea) {
			return p.jumpCommand(cmd)
		}
		runupDistance, doorProbeStep := 48.0, 40.0
		if landing.ToArea == 3908 && landing.Position == (quake.Vec3{-737, 200, 24}) {
			// The AAS endpoint overhangs the deck. Use a supported point in
			// the same area and the shorter run-up available on this ledge.
			landing.Position = quake.Vec3{-769, 224, 24}
			runupDistance, doorProbeStep = 28, 28.0/6
		}
		// The exit trigger itself may be outside AAS. Use the last reachable
		// waypoint on the route as the navigation check for the landing.
		goal := route[len(route)-1].Position
		if p.planJumpAlongRoute(16, []quake.Waypoint{landing}, goal, runupDistance, doorProbeStep) {
			return p.jumpCommand(cmd)
		}
		p.World.Command.LimitReason = "bunk1_jump_landing_unverified"
		return cmd, true
	}
	dx, dy := start[0]-s.Self[0], start[1]-s.Self[1]
	move := worldMove(cmd, s, dx, dy, min(approachSpeed, math.Hypot(dx, dy)*8), false)
	move.Up = 0
	step := predictCombatGroundStep(s, move)
	if step == nil {
		return cmd, true
	}
	dx, dy = step.Displacement[0], step.Displacement[1]
	dist := math.Hypot(dx, dy)
	g := p.World.Geometry
	to := quake.Vec3{s.Self[0] + dx, s.Self[1] + dy, s.Self[2]}
	trace := g.TracePlayerWithEntities(s.Self, to, false, s.Movers, s.CollisionBodies)
	if !trace.Valid || trace.StartSolid || trace.Fraction < 1 ||
		g.GroundMoveHazardStep(p.Nav, s.Self, dx, dy, dist) != "" ||
		g.LaserMoveHazard(s.Self, to) || g.PlayerTouchesHazard(to) {
		return cmd, true
	}
	p.World.Command.MoveSource = "route"
	p.World.Command.LimitReason = "bunk1_jump_approach"
	return move, true
}

func (p *Planner) planPoolRunupFromLip(s quake.Snapshot) bool {
	start := s
	start.Self = bunk1PoolJumpStart
	if !p.planBunk1DeckJump(start, 848) {
		return false
	}
	g, target := p.World.Geometry, p.jump.runup
	path := g.TracePlayerWithEntities(s.Self, target, false, s.Movers, s.CollisionBodies)
	if !path.Valid || path.StartSolid || path.Fraction < 1 || g.LaserMoveHazard(s.Self, target) {
		p.jump = nil
		return false
	}
	steps := max(1, int(math.Ceil(quake.Distance(s.Self, target)/6)))
	for i := 1; i <= steps; i++ {
		at := s.Self
		for axis := range at {
			at[axis] += (target[axis] - s.Self[axis]) * float64(i) / float64(steps)
		}
		below := at
		below[2] -= 2
		floor := g.TracePlayerWithEntities(at, below, false, s.Movers, s.CollisionBodies)
		if !floor.Valid || floor.StartSolid || floor.Fraction >= 1 || floor.Normal[2] < .7 || g.PlayerTouchesHazard(at) {
			p.jump = nil
			return false
		}
	}
	return true
}

func (p *Planner) bunk1WalkToPoolTakeoff(s quake.Snapshot, cmd quake.UserCmd, route []quake.Waypoint) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || !p.campaignActive(s) || p.campaignDestination != "ware1" ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 || !p.World.Geometry.MovementComplete() ||
		x < -605 || x > -548 || y < 36 || y >= 202 || math.Abs(z-32.125) > 3 || len(route) == 0 {
		return cmd, false
	}
	start := route[0]
	if start.Kind != 5 || start.ToArea != 3908 || math.Abs(start.Position[1]-200) > 2 || math.Abs(start.Position[0]+599) > 2 {
		return cmd, false
	}
	if p.bunk1BridgeOpen(s) {
		// Rejoin the open deck to let the regular bridge traversal take over.
		deck := quake.Vec3{-525, y, z}
		move, _ := p.bunk1SupportedRouteMoveAtSpeed(s, cmd, deck, "bunk1_pool_deck_approach", false, 120)
		if move.Forward != 0 || move.Side != 0 {
			return move, true
		}
	}
	// The first waypoint is a takeoff point, with a supported approach
	// on the narrow strip. Jumping straight toward it can drift off the lip.
	target := quake.Vec3{-580, 158, z}
	if y >= 150 {
		target = start.Position
	}
	return p.bunk1SupportedRouteMoveAtSpeed(s, cmd, target, "bunk1_pool_takeoff_approach", false, 150)
}

// Distant enemies can keep combat active while every learned ground move is
// clipped at the water's edge. Combine the checked jump with the combat aim.
func (p *Planner) bunk1PoolJumpCombatCommand(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if s.Map != "bunk1" || !p.bunk1LavaBridgeCrossed || p.bunk1PoolLiftLanded || s.Health <= 0 ||
		p.World.Geometry == nil || p.Nav == nil {
		return cmd, false
	}
	decision := p.World.Command
	routeCmd := quake.UserCmd{Msec: cmd.Msec}
	var move quake.UserCmd
	var ok bool
	if p.jump != nil {
		if !p.jump.preciseTakeoff || p.jump.landing != bunk1PoolJumpLanding {
			return cmd, false
		}
		move, ok = p.jumpCommand(routeCmd)
	} else {
		route := p.World.Route
		if !s.OnGround || math.Abs(s.Self[2]-88.125) > 3 ||
			(len(route) != 0 && route[0].ToArea != 848) ||
			quake.Horizontal(s.Self, bunk1PoolJumpStart) > 96 {
			return cmd, false
		}
		for _, enemy := range s.Enemies {
			if enemy.ClearShot != nil && *enemy.ClearShot && math.Abs(enemy.Origin[2]-s.Self[2]) < 48 &&
				quake.Horizontal(s.Self, enemy.Origin) < 176 {
				return cmd, false
			}
		}
		move, ok = p.bunk1BypassJumpCommand(s, routeCmd)
	}
	motion := p.World.Command
	p.World.Command = decision
	if !ok || p.jump == nil && motion.Skill == "" && motion.LimitReason != "bunk1_jump_approach" {
		return cmd, false
	}
	p.World.Command.MoveSource = motion.MoveSource
	p.World.Command.Skill = motion.Skill
	p.World.Command.MoveLimitReason = motion.LimitReason
	return copyRouteMovement(cmd, move, s), true
}

// Turn along the landing ledge. The jump's southward momentum points toward
// water, and the AAS has no waypoint from the ledge to the nearby button.
func (p *Planner) bunk1PoolLandingEgress(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	g := p.World.Geometry
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "bunk1" || !p.bunk1LavaBridgeCrossed || p.bunk1PoolButtonPressed || p.jump != nil ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 ||
		p.Nav == nil || !g.MovementComplete() || p.campaignDependency != nil || x < -1324 || x > -1152 ||
		y < 1272 || y > 1342 || math.Abs(z-88.125) > 2 ||
		quake.Horizontal(s.Self, bunk1PoolButtonStand) <= 12 {
		return cmd, false
	}
	target := quake.Vec3{-1236, min(1322, max(1306, y)), 88.125}
	if x <= -1232 {
		target = bunk1PoolButtonStand
	}
	if _, ok := p.campaignDependencyNavigator(s).Route(target, bunk1PoolButtonStand); !ok {
		return cmd, false
	}
	movers := p.campaignDoorMovers(s)
	path := g.TracePlayerWithEntities(s.Self, target, false, movers, s.CollisionBodies)
	if !path.Valid || path.StartSolid || path.Fraction < 1 || g.PlayerTouchesHazard(target) {
		return cmd, false
	}
	down := s.Self
	down[2] -= .5
	floor := g.TracePlayerWithEntities(s.Self, down, false, movers, nil)
	if !floor.Valid || floor.StartSolid || floor.Fraction >= 1 || floor.Normal[2] < .7 {
		return cmd, false
	}
	// The touchdown packet can still carry the previous falling velocity.
	// Use its verified ground contact when projecting the next ground step.
	s.SelfVelocity[2] = 0
	move := worldMove(cmd, s, target[0]-x, target[1]-y, min(180, 10*quake.Horizontal(s.Self, target)), keepAim)
	move.Up = 0
	probe := move
	probe.Msec = max(100, move.Msec)
	if !p.ware1GroundMoveClear(s, probe, movers) {
		return cmd, false
	}
	p.routeKnown = false
	p.World.Command.MoveSource = "bunk1_pool_landing_egress"
	return move, true
}

func (p *Planner) planBunk1DeckJump(s quake.Snapshot, area int) bool {
	var landing quake.Vec3
	var runup, radius, minDistance, maxDistance float64
	var motionMsec byte
	switch area {
	case 848:
		if !p.bunk1LavaBridgeCrossed {
			return false
		}
		// The AAS landing intersects the corner brush. Land on the same
		// ledge a few units farther south, where the full hull clears it.
		landing = bunk1PoolJumpLanding
		runup, radius, motionMsec = 42, 2, 10
		minDistance, maxDistance = 203, 214
	case 2241:
		// The closed bridge provides a landing just before the vertical lip.
		landing = quake.Vec3{-559, 429, 16.125}
		runup, radius = 60, 9
		minDistance, maxDistance = 170, 194
	case 2992:
		if p.campaignDependency == nil || p.campaignDependency.DoorModel != 93 {
			return false
		}
		// The rising jump toward the button needs a finer gravity step.
		landing = quake.Vec3{-1200, 467, 24.125}
		runup, radius, motionMsec = 54, 14, 25
		minDistance, maxDistance = 154, 194
	case 3070:
		landing = quake.Vec3{-1205, 600, 24.125}
		runup, radius = 30, 8
		minDistance, maxDistance = 64, 90
	case 3029:
		landing = quake.Vec3{-1322, 795, 24.125}
		runup, radius, motionMsec = 30, 14, 25
		minDistance, maxDistance = 115, 138
	default:
		return false
	}
	g := p.World.Geometry
	dx, dy := landing[0]-s.Self[0], landing[1]-s.Self[1]
	distance := math.Hypot(dx, dy)
	if distance < minDistance || distance > maxDistance {
		return false
	}
	trace := func(from, to quake.Vec3) quake.PlayerTrace {
		return g.TracePlayerWithEntities(from, to, false, s.Movers, s.CollisionBodies)
	}
	supported := func(at quake.Vec3) bool {
		down := at
		down[2] -= 2
		tr := trace(at, down)
		return tr.Valid && !tr.StartSolid && tr.Fraction < 1 && tr.Normal[2] >= .7
	}
	if !supported(landing) {
		return false
	}
	if area == 2241 {
		step, ok := g.StepSlidePlayerWithEntities(landing, quake.Vec3{0, 110, -80}, .1, false, s.Movers, s.CollisionBodies)
		if !ok || p.Nav.AreaFor(step.Position) != area || !supported(step.Position) {
			return false
		}
	}
	back := s.Self
	for traveled := 6.0; traveled <= runup; traveled += 6 {
		at := quake.Vec3{s.Self[0] - dx/distance*traveled, s.Self[1] - dy/distance*traveled, s.Self[2]}
		tr := trace(back, at)
		if !tr.Valid || tr.StartSolid || tr.Fraction < 1 || !supported(at) {
			return false
		}
		back = at
	}
	for _, impulse := range []float64{230, 270} {
		duration := (impulse + math.Sqrt(impulse*impulse-1600*(landing[2]-s.Self[2]))) / 800
		prev := s.Self
		for i := 1; i <= 24; i++ {
			u := float64(i) / 24
			t := duration * u
			at := quake.Vec3{s.Self[0] + dx*u, s.Self[1] + dy*u, s.Self[2] + impulse*t - 400*t*t}
			tr := trace(prev, at)
			if !tr.Valid || tr.StartSolid || tr.Fraction < 1 {
				return false
			}
			prev = at
		}
	}
	speed := 320.0
	switch area {
	case 3070:
		// Use the flight time under 100 ms gravity steps and allow for takeoff tolerance.
		speed = (distance + radius) / .575
	case 3029:
		speed = 240
	}
	p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, speed: speed, runup: back, takeoffRadius: radius, steerVelocity: true, motionMsec: motionMsec, preciseTakeoff: area == 848}
	if area == 3029 {
		// Observations can repeat on consecutive server frames. Two
		// full-speed retreat commands can overshoot this 30-unit strip.
		p.jump.retreatSpeed = 80
	}
	return true
}
