package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

// Combat pitch can keep swim input pointed down. Save time to reach air
// without taking the learned policy's aim or attack away.
func (p *Planner) bunk1PoolBreathe(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g := p.World.Geometry
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "bunk1" || !p.bunk1LavaBridgeCrossed || s.Health <= 0 ||
		x < -1120 || x > -380 || y < 1140 || y > 1720 || z > -44 || !g.MovementComplete() {
		p.bunk1PoolSubmergedAt = 0
		return cmd, false
	}
	eye := s.EyePoint()
	const water, dangerousLiquid = 32, 24
	contents, ok := g.StaticPointContents(eye)
	if !ok || contents&water == 0 || contents&dangerousLiquid != 0 {
		p.bunk1PoolSubmergedAt = 0
		return cmd, false
	}
	if p.bunk1PoolSubmergedAt == 0 || s.Frame < p.bunk1PoolSubmergedAt {
		p.bunk1PoolSubmergedAt = s.Frame
	}
	if s.Frame-p.bunk1PoolSubmergedAt < 60 {
		return cmd, false
	}
	for rise := 4.; rise <= 88; rise += 4 {
		head := eye
		head[2] += rise
		contents, ok = g.StaticPointContents(head)
		if !ok || contents&dangerousLiquid != 0 {
			return cmd, false
		}
		if contents&water != 0 {
			continue
		}
		target := s.Self
		target[2] += rise
		path := g.TracePlayerWithEntities(s.Self, target, s.Ducked, s.Movers, s.CollisionBodies)
		if !path.Valid || path.StartSolid || path.Fraction < 1 ||
			g.PlayerTouchesHazard(target) || g.LaserMoveHazard(s.Self, target) {
			return cmd, false
		}
		cmd.Forward, cmd.Side, cmd.Up = 0, 0, 300
		p.World.Command.MoveSource = "bunk1_pool_surface"
		p.World.Command.MoveLimitReason = ""
		return cmd, true
	}
	return cmd, false
}

// Swim reaches supply a depth as well as a horizontal destination. Ground
// movement checks cannot execute these reaches from the bottom of the pool.
func (p *Planner) bunk1PoolSwimCommand(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	g, route := p.World.Geometry, p.World.Route
	if !p.bunk1PoolGateReady() || s.Map != "bunk1" || p.World.Goal != "reach_level_exit" || p.jump != nil ||
		s.Health <= 0 || !g.MovementComplete() || len(route) == 0 || route[0].Kind != 8 ||
		s.Self[0] < -1120 || s.Self[0] > -500 || s.Self[1] < 1140 || s.Self[1] > 1720 || s.Self[2] > -44 {
		return cmd, false
	}
	for _, height := range [...]float64{-23, 0} {
		at := s.Self
		at[2] += height
		contents, ok := g.StaticPointContents(at)
		if !ok || contents&32 == 0 || contents&24 != 0 {
			return cmd, false
		}
	}
	target := route[0].Position
	distance := quake.Distance(s.Self, target)
	if distance < 8 && len(route) > 1 && route[1].Kind == 8 {
		target = route[1].Position
		distance = quake.Distance(s.Self, target)
	}
	source := "bunk1_pool_swim"
	if detour, ok := p.bunk1PoolCrateDetour(s, target); ok {
		target = detour
		distance = quake.Distance(s.Self, target)
		source = "bunk1_pool_crate_detour"
	}
	if distance < 4 {
		return cmd, false
	}
	delta := quake.Vec3{target[0] - s.Self[0], target[1] - s.Self[1], target[2] - s.Self[2]}
	probe := s.Self
	for axis := range probe {
		probe[axis] += delta[axis] * min(1, 24/distance)
	}
	path := g.TracePlayerWithEntities(s.Self, probe, false, s.Movers, s.CollisionBodies)
	if !path.Valid || path.StartSolid || path.Fraction < 1 ||
		g.PlayerTouchesHazard(probe) || g.LaserMoveHazard(s.Self, probe) {
		return cmd, false
	}
	if keepAim {
		for _, enemy := range s.Enemies {
			if enemy.ClearShot != nil && *enemy.ClearShot && quake.Distance(s.Self, enemy.Origin) < 80 {
				return cmd, false
			}
		}
	} else {
		cmd.Pitch = -s.DeltaAngles[0]
		cmd.Yaw = quake.YawTo(s.Self, target, s.DeltaAngles[1])
	}
	const angleScale = 2 * math.Pi / 65536
	yaw := float64(int16(uint16(cmd.Yaw)+uint16(s.DeltaAngles[1]))) * angleScale
	pitch := float64(int16(uint16(cmd.Pitch)+uint16(s.DeltaAngles[0]))) * angleScale
	pitch = max(-89*math.Pi/180, min(89*math.Pi/180, pitch))
	scale := min(220/distance, 12)
	// Native water movement uses the full view pitch. Compensate for the
	// forward input's vertical component while keeping the requested depth.
	forward := scale * (delta[0]*math.Cos(yaw) + delta[1]*math.Sin(yaw)) / math.Cos(pitch)
	up := scale*delta[2] + forward*math.Sin(pitch)
	if math.Abs(forward) > 360 || math.Abs(up) > 400 {
		return cmd, false
	}
	cmd.Forward = int16(math.Round(forward))
	cmd.Side = int16(math.Round(scale * (delta[0]*math.Sin(yaw) - delta[1]*math.Cos(yaw))))
	cmd.Up = int16(math.Round(up))
	p.World.Command.MoveSource = source
	return cmd, true
}

// The floating crate can occupy the straight AAS swim reach. Stay on
// its west side until there is room to swim across the north end.
func (p *Planner) bunk1PoolCrateDetour(s quake.Snapshot, target quake.Vec3) (quake.Vec3, bool) {
	g := p.World.Geometry
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if x < -800 || x > -620 || y < 1240 || y > 1440 ||
		target[0] < -630 || target[0] > -580 || target[1] > 1370 {
		return quake.Vec3{}, false
	}
	for _, crate := range s.Movers {
		if crate.Model != 105 || !crate.SolidKnown || crate.Solid != 31 || crate.Angles != (quake.Vec3{}) ||
			g.MoverHullClear(crate, s.Self, target) {
			continue
		}
		bounds, ok := g.Model(crate.Model)
		if !ok {
			return quake.Vec3{}, false
		}
		north := max(1424, bounds.Max[1]+crate.Origin[1]+28)
		east := quake.Vec3{target[0], north, z}
		west := quake.Vec3{min(x, bounds.Min[0]+crate.Origin[0]-24), north, z}
		clear := func(from, to quake.Vec3) bool {
			trace := g.TracePlayerWithEntities(from, to, false, s.Movers, s.CollisionBodies)
			return trace.Valid && !trace.StartSolid && trace.Fraction == 1 &&
				!g.PlayerTouchesHazard(to) && !g.LaserMoveHazard(from, to)
		}
		if y >= north-6 && clear(s.Self, east) && clear(east, target) {
			return east, true
		}
		if clear(s.Self, west) && clear(west, east) && clear(east, target) {
			return west, true
		}
		return quake.Vec3{}, false
	}
	return quake.Vec3{}, false
}

func (p *Planner) bunk1PoolStepCommand(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g := p.World.Geometry
	if !p.bunk1PoolGateReady() || s.Map != "bunk1" || p.World.Goal != "reach_level_exit" || p.jump != nil ||
		g == nil || !s.OnGround || s.Self[0] < -523 || s.Self[0] > -415 || s.Self[1] < 1258 || s.Self[1] > 1378 {
		return cmd, false
	}

	var takeoff, landing quake.Vec3
	switch {
	case math.Abs(s.Self[2]+7.875) <= 2:
		takeoff, landing = quake.Vec3{-500, 1310, -7.875}, quake.Vec3{-500, 1280, 24.125}
		// The southwest corner of the lower shelf overhangs the pool.
		// Follow the shelf to the corner, then go west around the riser.
		// At the corner the native hull can stall on a straight south step.
		if s.Self[1] > 1318 && s.Self[0] > -478 {
			align := quake.Vec3{s.Self[0], 1312, takeoff[2]}
			if s.Self[1] <= 1324 {
				align[0], align[1] = -482, s.Self[1]
			}
			return p.bunk1SupportedRouteMove(s, cmd, align, "bunk1_pool_step_corner")
		}
	case math.Abs(s.Self[2]-24.125) <= 2:
		takeoff, landing = quake.Vec3{-495, 1280, 24.125}, quake.Vec3{-450, 1280, 56.125}
	case math.Abs(s.Self[2]-56.125) <= 2:
		takeoff, landing = quake.Vec3{-453, 1280, 56.125}, quake.Vec3{-411, 1280, 88.125}
	default:
		return cmd, false
	}
	if quake.Horizontal(s.Self, takeoff) > 3 {
		return p.bunk1SupportedRouteMove(s, cmd, takeoff, "bunk1_pool_step_align")
	}

	distance := quake.Horizontal(s.Self, landing)
	dx, dy := (landing[0]-s.Self[0])/distance, (landing[1]-s.Self[1])/distance
	runup := quake.Vec3{s.Self[0] - 12*dx, s.Self[1] - 12*dy, s.Self[2]}
	clear := func(from, to quake.Vec3) bool {
		tr := g.TracePlayerWithEntities(from, to, false, s.Movers, s.CollisionBodies)
		return tr.Valid && !tr.StartSolid && tr.Fraction == 1
	}
	supported := func(at quake.Vec3) bool {
		below := at
		below[2] -= 2
		tr := g.TracePlayerWithEntities(at, below, false, s.Movers, s.CollisionBodies)
		return tr.Valid && !tr.StartSolid && tr.Fraction < 1 && tr.Normal[2] >= .7 && !g.PlayerTouchesHazard(at)
	}
	if !clear(s.Self, runup) || !supported(runup) || !supported(landing) {
		return cmd, false
	}
	// The vertical face is 32 units high. Check the full jump hull from
	// the actual takeoff to the measured floor on the next ledge.
	impulse := 260.0
	duration := (impulse + math.Sqrt(impulse*impulse-1600*(landing[2]-s.Self[2]))) / 800
	previous := s.Self
	for i := 1; i <= 16; i++ {
		u := float64(i) / 16
		t := duration * u
		at := quake.Vec3{s.Self[0] + distance*u*dx, s.Self[1] + distance*u*dy, s.Self[2] + impulse*t - 400*t*t}
		if !clear(previous, at) {
			return cmd, false
		}
		previous = at
	}
	p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, speed: distance / duration,
		runup: runup, takeoffRadius: 2, motionMsec: 25, preciseTakeoff: true}
	return p.jumpCommand(cmd)
}

// The water exit can leave the player crouched on a lip under the
// gallery. Rejoin the foot of the stairs through the low western gap.
func (p *Planner) bunk1PoolShelfRejoin(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	g := p.World.Geometry
	if !p.bunk1PoolGateReady() || s.Map != "bunk1" || p.World.Goal != "reach_level_exit" || p.jump != nil ||
		s.Health <= 0 || !s.OnGround || !g.MovementComplete() || x <= -415 || x > -378 || y < 1311 || y > 1344 ||
		(math.Abs(z-8.125) > 2 && math.Abs(z+7.875) > 2) ||
		(keepAim && (cmd.Forward != 0 || cmd.Side != 0)) {
		return cmd, false
	}
	target := quake.Vec3{-428, y, z}
	foot := quake.Vec3{target[0], y, -10}
	path := g.TracePlayerWithEntities(s.Self, target, true, s.Movers, s.CollisionBodies)
	floor := g.TracePlayerWithEntities(target, foot, true, s.Movers, s.CollisionBodies)
	if !path.Valid || path.StartSolid || path.Fraction < 1 || !floor.Valid || floor.StartSolid ||
		floor.Fraction >= 1 || floor.Normal[2] < .7 || g.PlayerTouchesHazard(floor.End) ||
		g.LaserMoveHazard(s.Self, floor.End) {
		return cmd, false
	}
	move := worldMove(cmd, s, target[0]-x, 0, 100, keepAim)
	move.Up = -200
	probe := move
	probe.Msec = max(100, move.Msec)
	if !p.ware1GroundMoveClear(s, probe, s.Movers) {
		return cmd, false
	}
	p.routeKnown = false
	if !keepAim {
		p.World.Command = CommandDecision{AimSource: "route"}
	}
	p.World.Command.MoveSource = "bunk1_pool_shelf_rejoin"
	p.World.Command.MoveLimitReason = ""
	return move, true
}

// The upper corner by the pool can hold the player outside the connected
// stairs. Rejoin across the supported diagonal before planning the climb.
func (p *Planner) bunk1PoolUpperShelfRejoin(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !p.bunk1PoolGateReady() || s.Map != "bunk1" || p.World.Goal != "reach_level_exit" ||
		p.World.Navigation != "unreachable" || !s.OnGround || s.Health <= 0 ||
		p.jump != nil || p.Nav == nil || !p.World.Geometry.MovementComplete() ||
		x < -552 || x > -536 || y < 1238 || y > 1262 || math.Abs(z-24.125) > 2 ||
		p.Nav.ExactAreaFor(s.Self) != 696 || campaignConfirmedThreat(s) {
		return cmd, false
	}
	target, clear := p.cornerGroundStep(s, s.Self, quake.Vec3{-527.75, 1277, z})
	if !clear || p.Nav.ExactAreaFor(target) != 680 {
		return cmd, false
	}
	if _, ok := p.campaignDependencyNavigator(s).Route(target, p.goalPoint); !ok {
		return cmd, false
	}
	return p.bunk1SupportedRouteMove(s, cmd, target, "bunk1_pool_upper_shelf_rejoin")
}
