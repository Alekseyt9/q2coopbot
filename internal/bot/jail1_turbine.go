package bot

import (
	"math"
	"q2coopbot/internal/quake"
)

type jail1TurbineProgress struct {
	fuseSeen, stopped bool
	lastFanFrame      int
	fanAngles         quake.Vec3
	passThrough       quake.Vec3
	narrow            bool
}

var jail1FuseStand = quake.Vec3{-1864, -1372, -87.875}
var jail1TurbineOutlet = quake.Vec3{-1672, -1000, -96}
var jail1TurbineShore = quake.Vec3{-1692, -1004, -127}

func (p *Planner) jail1TurbineGoal(s quake.Snapshot, d *CampaignDecision) (quake.Vec3, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Teammate != nil || s.Health <= 0 || p.Nav == nil || !p.World.Geometry.MovementComplete() {
		return quake.Vec3{}, false
	}
	progress := &p.jail1Turbine
	if progress.stopped {
		return jail1TurbinePassageGoal(s, d)
	}
	if x < -1935 || x > -1650 || y < -1515 || y > -1230 || z < -205 || z > -65 {
		return quake.Vec3{}, false
	}
	var fuse, fan *quake.Mover
	for i := range s.Movers {
		switch s.Movers[i].Model {
		case 60:
			if s.Movers[i].SolidKnown && s.Movers[i].Solid == 31 {
				fuse = &s.Movers[i]
			}
		case 62:
			fan = &s.Movers[i]
		}
	}
	if fuse != nil {
		progress.fuseSeen = true
		progress.lastFanFrame = 0
	} else if progress.fuseSeen && fan != nil {
		if progress.lastFanFrame == 0 || fan.Angles != progress.fanAngles {
			progress.fanAngles, progress.lastFanFrame = fan.Angles, s.Frame
		}
		if s.Frame-progress.lastFanFrame >= 5 {
			progress.stopped = true
		}
	}
	if progress.stopped {
		return jail1TurbinePassageGoal(s, d)
	}
	if !progress.fuseSeen {
		return quake.Vec3{}, false
	}
	d.State = "disable_jail1_turbine"
	return jail1FuseStand, true
}

func jail1TurbinePassageGoal(s quake.Snapshot, d *CampaignDecision) (quake.Vec3, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if x < -1935 || x > -1510 || y < -1570 || y > -955 || z < -426 || z > -72 {
		return quake.Vec3{}, false
	}
	if y < -1284 {
		d.State = "cross_jail1_turbine"
		return quake.Vec3{-1632, -1280, -332}, true
	}
	// There is a dry room above the submerged passage on this side of
	// the bars. Do not send the player back to the turbine after surfacing.
	if z >= -110 && s.OnGround {
		return quake.Vec3{}, false
	}
	d.State = "cross_jail1_turbine"
	if y >= -1040 {
		return jail1TurbineOutlet, true
	}
	return quake.Vec3{-1672, -1000, -324}, true
}

func (p *Planner) jail1TurbineSwim(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d, g := p.World.Campaign, p.World.Geometry
	if s.Map != "jail1" || d == nil || d.State != "cross_jail1_turbine" || s.Health <= 0 ||
		p.jump != nil || p.World.Goal != "reach_level_exit" {
		return cmd, false
	}
	if s.Self[1] >= -1040 && s.Self[2] >= -160 {
		if move, ok := p.jail1TurbineWaterJump(s, cmd); ok {
			return move, true
		}
	}
	const water, dangerousLiquid = 32, 24
	contents, known := g.StaticPointContents(s.Self)
	if !known || contents&dangerousLiquid != 0 {
		return cmd, false
	}
	foot := s.Self
	foot[2] -= 23
	if bottom, known := g.StaticPointContents(foot); known {
		contents |= bottom
	}
	if contents&dangerousLiquid != 0 {
		return cmd, false
	}
	if contents&water == 0 {
		// Drop directly into the verified water from the firing platform.
		// The dry walk-off planner cannot use the submerged AAS endpoint.
		if !s.OnGround || quake.Distance(s.Self, jail1FuseStand) > 40 {
			return cmd, false
		}
		waterBelow := quake.Vec3{-1860, -1412, -166}
		waterContents, ok := g.StaticPointContents(waterBelow)
		if !ok || waterContents&water == 0 || waterContents&dangerousLiquid != 0 {
			return cmd, false
		}
		edge := quake.Vec3{waterBelow[0], waterBelow[1], s.Self[2]}
		path := g.TracePlayerWithEntities(s.Self, edge, false, s.Movers, s.CollisionBodies)
		if !path.Valid || path.StartSolid || path.Fraction < 1 {
			return cmd, false
		}
		move := worldMove(cmd, s, edge[0]-s.Self[0], edge[1]-s.Self[1], 140, true)
		move.Up = 0
		p.World.Command.MoveSource = "jail1_turbine_dive"
		return move, true
	}
	target, passage := p.jail1TurbineLane(s)
	if passage && p.jail1Turbine.narrow && cmd.Msec == 100 && cmd.Buttons == 0 && s.Teammate == nil {
		if move, ok := p.jail1AlignPassage(s, cmd, target); ok {
			return move, true
		}
	}
	if !passage && s.Self[1] >= -1040 {
		target = jail1TurbineOutlet
		if s.Self[2] >= -155 {
			target = jail1TurbineShore
		}
		path := g.TracePlayerWithEntities(s.Self, target, false, s.Movers, s.CollisionBodies)
		if !path.Valid || path.StartSolid || path.Fraction < 1 {
			// Align with the clear shaft below the sloped wall before rising.
			target[2] = s.Self[2]
		}
	} else if !passage {
		target = p.goalPoint
		for _, step := range p.World.Route {
			if quake.Distance(s.Self, step.Position) > 14 {
				target = step.Position
				break
			}
		}
	}
	delta := quake.Vec3{target[0] - s.Self[0], target[1] - s.Self[1], target[2] - s.Self[2]}
	distance := quake.Distance(s.Self, target)
	if distance < 1 {
		return cmd, false
	}
	probe := s.Self
	for axis := range probe {
		probe[axis] += delta[axis] * min(1, 24/distance)
	}
	path := g.TracePlayerWithEntities(s.Self, probe, false, s.Movers, s.CollisionBodies)
	if !path.Valid || path.StartSolid || path.Fraction < 1 || g.PlayerTouchesHazard(probe) {
		return cmd, false
	}
	speed := 280.0
	if passage {
		speed = 180
	}
	move, ok := swimToward(s, cmd, delta, min(speed/distance, 10))
	if ok {
		p.World.Command.MoveSource = "jail1_turbine_swim"
		p.World.Command.MoveLimitReason = ""
	}
	return move, ok
}

func (p *Planner) jail1TurbineWaterJump(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	const waterJumpFlag = 8
	if s.PMFlags&waterJumpFlag != 0 {
		cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
		p.World.Command.MoveSource = "jail1_turbine_water_jump"
		return cmd, true
	}
	if s.Ducked || s.OnGround {
		return cmd, false
	}
	g := p.World.Geometry
	mid, eye := s.Self, s.Self
	mid[2]--
	eye[2] += 22
	midContents, midKnown := g.StaticPointContents(mid)
	eyeContents, eyeKnown := g.StaticPointContents(eye)
	if !midKnown || !eyeKnown || midContents&32 == 0 || eyeContents != 0 {
		return cmd, false
	}
	// Match the native ledge test: a solid point 30 units forward and
	// clear space above it triggers the water-jump impulse.
	for _, direction := range [][2]float64{{-25.98, -15}, {-30, 0}, {-15, -25.98}} {
		lip := quake.Vec3{s.Self[0] + direction[0], s.Self[1] + direction[1], s.Self[2] + 4}
		low, lowKnown := g.StaticPointContents(lip)
		lip[2] += 16
		high, highKnown := g.StaticPointContents(lip)
		if !lowKnown || !highKnown || low&1 == 0 || high != 0 {
			continue
		}
		cmd.Pitch = -s.DeltaAngles[0]
		cmd.Yaw = quake.YawTo(s.Self, lip, s.DeltaAngles[1])
		cmd.Forward, cmd.Side, cmd.Up = 220, 0, 200
		p.World.Command.MoveSource = "jail1_turbine_water_jump"
		return cmd, true
	}
	return cmd, false
}

// The stopped blades keep their last angle. Pick a lane using the observed
// mover hull so the approach does not assume the AAS can see that obstruction.
func (p *Planner) jail1TurbineLane(s quake.Snapshot) (quake.Vec3, bool) {
	if s.Self[0] < -1730 || s.Self[1] < -1390 || s.Self[1] >= -1284 || s.Self[2] > -292 {
		return quake.Vec3{}, false
	}
	progress, g := &p.jail1Turbine, p.World.Geometry
	clear := func(a, b quake.Vec3) bool {
		trace := g.TracePlayerWithEntities(a, b, false, s.Movers, s.CollisionBodies)
		return trace.Valid && !trace.StartSolid && trace.Fraction == 1
	}
	if progress.passThrough != (quake.Vec3{}) && progress.narrow {
		entry := progress.passThrough
		entry[1] = -1376
		if !clear(entry, progress.passThrough) {
			progress.passThrough = quake.Vec3{}
			progress.narrow = false
		}
	}
	if progress.passThrough == (quake.Vec3{}) {
		fanObserved := false
		for _, mover := range s.Movers {
			if mover.Model == 26 && mover.SolidKnown && mover.Solid == 31 {
				fanObserved = true
				break
			}
		}
		if !fanObserved {
			return quake.Vec3{}, false
		}
		best := 1e9
		var narrow []quake.Vec3
		for x := -1704.0; x <= -1556; x += 4 {
			for z := -388.0; z <= -304; z += 4 {
				entry, exit := quake.Vec3{x, -1376, z}, quake.Vec3{x, -1278, z}
				distance := quake.Distance(s.Self, entry)
				if distance >= best || !clear(s.Self, entry) || !clear(entry, exit) {
					continue
				}
				// Leave room for steering error in both lateral directions.
				leftEntry, rightEntry, leftExit, rightExit := entry, entry, exit, exit
				leftEntry[0], leftExit[0] = x-3, x-3
				rightEntry[0], rightExit[0] = x+3, x+3
				if !clear(leftEntry, leftExit) || !clear(rightEntry, rightExit) {
					narrow = append(narrow, entry)
					continue
				}
				progress.passThrough, best = exit, distance
			}
		}
		if progress.passThrough == (quake.Vec3{}) && progress.stopped {
			// A blade stopped at zero degrees leaves two very small
			// apertures at the bottom. Check a margin on both axes at
			// finer resolution, including the route to the mouth.
			for _, base := range narrow {
				for dx := -2.; dx <= 2; dx += .5 {
					for dz := -2.; dz <= 2; dz += .5 {
						entry := quake.Vec3{base[0] + dx, -1376, base[2] + dz}
						exit := entry
						exit[1] = -1278
						distance := quake.Distance(s.Self, entry)
						if distance >= best || !clear(s.Self, entry) || !clear(entry, exit) {
							continue
						}
						fits := true
						for _, off := range [][2]float64{{-.75, -.75}, {.75, -.75}, {-.75, .75}, {.75, .75}} {
							from := quake.Vec3{entry[0] + off[0], entry[1], entry[2] + off[1]}
							to := from
							to[1] = exit[1]
							if !clear(from, to) {
								fits = false
								break
							}
						}
						if fits {
							progress.passThrough, best, progress.narrow = exit, distance, true
						}
					}
				}
			}
		}
	}
	if progress.passThrough == (quake.Vec3{}) {
		return quake.Vec3{}, false
	}
	if progress.narrow && s.Self[1] < -1358 {
		off := progress.passThrough
		if math.Abs(s.Self[0]-off[0]) > .5 || math.Abs(s.Self[2]-off[2]) > .5 ||
			math.Abs(s.SelfVelocity[0]) > 3 || math.Abs(s.SelfVelocity[2]) > 3 {
			off[1] = -1376
			return off, true
		}
	}
	if clear(s.Self, progress.passThrough) {
		return progress.passThrough, true
	}
	entry := progress.passThrough
	entry[1] = -1376
	return entry, true
}

// At 100 ms and water level three PM_Friction retains 70% of velocity.
// PM_WaterMove halves the input speed and accelerates along the chosen
// direction. Cancel transverse drift before advancing through the slot.
func (p *Planner) jail1AlignPassage(s quake.Snapshot, cmd quake.UserCmd, target quake.Vec3) (quake.UserCmd, bool) {
	g := p.World.Geometry
	if c, ok := g.StaticPointContents(s.EyePoint()); !ok || c&57 != 32 || s.OnGround || g.PlayerTouchesHazard(target) {
		return cmd, false
	}
	tr := g.TracePlayerWithEntities(s.Self, target, false, s.Movers, s.CollisionBodies)
	if !tr.Valid || tr.StartSolid || tr.Fraction < 1 {
		return cmd, false
	}
	var correction quake.Vec3
	dot := 0.
	for j := range correction {
		desired := math.Max(-100, math.Min(100, (target[j]-s.Self[j])*6))
		carry := .7 * s.SelfVelocity[j]
		correction[j] = desired - carry
		dot += carry * correction[j]
	}
	length := quake.Distance(quake.Vec3{}, correction)
	if length < .1 {
		return cmd, false
	}
	strength := math.Min(295, 2*(length+math.Max(0, dot/length)))
	move, ok := swimToward(s, cmd, correction, strength/length)
	if !ok || move.Up >= 10 {
		// A positive upmove >= 10 triggers a separate swim impulse.
		// Pitch into the requested direction to avoid that impulse.
		move = cmd
		move.Pitch = quake.PitchTo(quake.Vec3{}, correction, s.DeltaAngles[0])
		move.Yaw = quake.YawTo(quake.Vec3{}, correction, s.DeltaAngles[1])
		move.Forward = int16(math.Round(strength))
		move.Side, move.Up = 0, 0
		p.World.Command.AimSource = "jail1_turbine_align"
	}
	if move.Forward == 0 && move.Side == 0 && move.Up == 0 {
		move.Up = 1
	}
	p.World.Command.MoveSource = "jail1_turbine_align"
	p.World.Command.MovePoint = &target
	p.World.Command.MoveLimitReason = ""
	p.World.Command.LimitReason = ""
	return move, true
}

func jail1LadderHatchGoal(s quake.Snapshot, d *CampaignDecision) (quake.Vec3, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Teammate != nil || s.Health <= 0 || campaignConfirmedThreat(s) ||
		x < -3020 || x > -2924 || y < -1018 || y > -925 || z < -110 || z > -23 {
		return quake.Vec3{}, false
	}
	if jail1SolidObstacle(s, 7) {
		d.State = "open_jail1_ladder_hatch"
		return s.Self, true
	}
	return quake.Vec3{}, false
}

func jail1SolidObstacle(s quake.Snapshot, model int) bool {
	for _, mover := range s.Movers {
		if mover.Model == model && mover.SolidKnown && mover.Solid == 31 && mover.Origin == (quake.Vec3{}) {
			return true
		}
	}
	return false
}

func (p *Planner) jail1ObstacleShot(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d, g := p.World.Campaign, p.World.Geometry
	if s.Map != "jail1" || d == nil || s.Health <= 0 || campaignConfirmedThreat(s) {
		return cmd, false
	}
	model, aim, stand := 60, "jail1_turbine_fuse", "jail1_turbine_stand"
	switch d.State {
	case "disable_jail1_turbine":
		if !s.OnGround || quake.Distance(s.Self, jail1FuseStand) > 24 {
			return cmd, false
		}
	case "open_jail1_ladder_hatch":
		model, aim, stand = 7, "jail1_ladder_hatch", "jail1_ladder_hatch_hold"
	default:
		return cmd, false
	}
	box, ok := g.Model(model)
	if !ok {
		return cmd, false
	}
	cmd.Forward, cmd.Side, cmd.Up, cmd.Buttons = 0, 0, 0, 0
	p.World.Command = CommandDecision{MoveSource: stand, AimSource: "none"}
	if !jail1SolidObstacle(s, model) {
		return cmd, true
	}
	var target quake.Vec3
	for i := range target {
		target[i] = (box.Min[i] + box.Max[i]) / 2
	}
	muzzle := s.EyePoint()
	muzzle[2] -= 8
	if !g.ClearShot(muzzle, target) {
		// The eastern end of the platform is close enough to the stand
		// but the static corner occludes the fuse. Finish the approach
		// while keeping the button released until visibility returns.
		if model == 60 && p.Campaign && s.Teammate == nil && s.Self[0] > jail1FuseStand[0]+5 && cmd.Msec == 100 {
			move := worldMove(cmd, s, jail1FuseStand[0]-s.Self[0], jail1FuseStand[1]-s.Self[1], 95, true)
			next, why := g.ForecastDryStep(s, move)
			if why == "" && next.OnGround && math.Abs(next.Self[2]-s.Self[2]) <= 1 &&
				quake.Distance(next.Self, jail1FuseStand) < quake.Distance(s.Self, jail1FuseStand)-3 &&
				g.ClearShot(quake.Vec3{next.Self[0], next.Self[1], next.Self[2] + 14}, target) && !g.PlayerTouchesHazard(next.Self) {
				p.World.Command.MoveSource = "jail1_fuse_align"
				return move, true
			}
		}
		return cmd, true
	}
	for _, mover := range s.Movers {
		if mover.Model != model && g.ObservedMoverShotBlocked([]quake.Mover{mover}, muzzle, target) {
			return cmd, true
		}
	}
	cmd.Yaw = quake.YawTo(muzzle, target, s.DeltaAngles[1])
	cmd.Pitch = quake.PitchTo(muzzle, target, s.DeltaAngles[0])
	p.World.Command.AimSource, p.World.Command.AimPoint = aim, &target
	if s.Weapon == "Blaster" {
		cmd.Buttons = 1
	}
	return cmd, true
}
