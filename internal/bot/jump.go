package bot

import (
	"math"
	"os"

	"q2coopbot/internal/quake"
)

// A short jump owns movement until landing; airborne AAS areas need not have
// outgoing walking reaches. All timings use server frames (10 Hz).
type jumpFlight struct {
	base3SouthDeck    bool
	from, landing     quake.Vec3
	frame             int
	airborne          bool
	speed             float64
	retreatSpeed      float64 // optional speed cap while backing up to the run-up point
	runup             quake.Vec3
	takeoffRadius     float64
	motionMsec        byte // optional integration step during flight
	preciseTakeoff    bool // split the last run-up command at the planned edge
	phase             int  // 0: retreat; 1: accelerate; 2: flight; 3: brake; 4: grounded alignment
	drop              bool // verified walk-off reach; never apply a jump impulse
	duck              bool // keep the verified crouched hull through a descent
	warehouseRoof     bool
	ware1CargoDrop    bool
	ware1PitRimDrop   bool
	ware1LiftExit     bool
	ware1TrackDrop    bool
	ware1TrackLeap    int
	ware1Shaft        bool
	fact1GalleryDrop  bool
	fact1ExitVat      bool
	factoryCrossing   string
	city1TrapLedge    bool
	bunk1PitShelfDrop bool
	forcefieldStage   int  // bunk1 button-route landing order, from one to three
	steerVelocity     bool // measured short ramp needs correction of approach inertia
	verticalTakeoff   bool // clear a close riser before adding horizontal input
	expectedDamage    int  // conservative dry falling-damage estimate for walk-off
}

type JumpTrace struct {
	From           quake.Vec3 `json:"from"`
	Landing        quake.Vec3 `json:"landing"`
	Runup          quake.Vec3 `json:"runup"`
	Speed          float64    `json:"speed"`
	Phase          int        `json:"phase"`
	Airborne       bool       `json:"airborne"`
	Drop           bool       `json:"drop"`
	SteerVelocity  bool       `json:"steer_velocity,omitempty"`
	ExpectedDamage int        `json:"expected_damage"`
}

func (j *jumpFlight) trace() *JumpTrace {
	return &JumpTrace{From: j.from, Landing: j.landing, Runup: j.runup, Speed: j.speed, Phase: j.phase, Airborne: j.airborne, Drop: j.drop, SteerVelocity: j.steerVelocity, ExpectedDamage: j.expectedDamage}
}

func (p *Planner) planGapJump() bool {
	return p.planVerifiedJump(16)
}

func (p *Planner) planRampJump() bool {
	return p.planVerifiedJump(40)
}

func (p *Planner) planVerifiedJump(maxRise float64) bool {
	return p.planJumpAlongRoute(maxRise, p.World.Route, p.goalPoint, 48, 40)
}

func (p *Planner) planJumpAlongRoute(maxRise float64, route []quake.Waypoint, goal quake.Vec3, runupDistance, doorProbeStep float64) bool {
	return p.planJumpAlongRouteWithDrop(maxRise, 64, route, goal, runupDistance, doorProbeStep)
}

func (p *Planner) planJumpAlongRouteWithDrop(maxRise, maxDrop float64, route []quake.Waypoint, goal quake.Vec3, runupDistance, doorProbeStep float64) bool {
	s := p.World.Snapshot
	if (p.World.Goal != "follow_teammate" && p.World.Goal != "regroup_after_respawn" && p.World.Goal != "reach_level_exit") || !s.OnGround || s.Health <= 0 || p.button != nil || p.elevator != nil {
		return false
	}
	// Prefer the nearest supported point along the remaining route, rather
	// than the endpoint of a walk-off reach, which may still be over a gap.
	for i, wp := range route {
		if wp.Kind == 11 {
			route = route[:i]
			break
		}
	}
	candidates := append([]quake.Waypoint(nil), route...)
	for _, wp := range route {
		if wp.Kind == 11 {
			break
		}
		if d := quake.Horizontal(s.Self, wp.Position); d < 48 || d > 180 {
			continue
		}
		xOffsets, yOffsets := []float64{0, -24, 24}, []float64{-24, 24, 0}
		if maxRise > 16 {
			yOffsets = append(yOffsets, -48, 48)
		}
		for _, dx := range xOffsets {
			for _, dy := range yOffsets {
				at := wp.Position
				at[0] += dx
				at[1] += dy
				candidates = append(candidates, quake.Waypoint{Position: at})
			}
		}
	}
	for i := 0; i+1 < len(route); i++ {
		a, b := route[i], route[i+1]
		if a.Kind == 11 || b.Kind == 11 {
			break
		}
		d := quake.Horizontal(a.Position, b.Position)
		for offset := 8.0; offset < d && offset <= 64; offset += 8 {
			u := offset / d
			at := a.Position
			for axis := range at {
				at[axis] += (b.Position[axis] - at[axis]) * u
			}
			candidates = append(candidates, quake.Waypoint{Position: at})
		}
	}
	brakeForAlignment := false
	for _, wp := range candidates {
		if wp.Kind == 11 {
			break
		}
		landing := wp.Position
		landing[2] += 0.125
		g := p.World.Geometry
		// These measured base1 AAS reaches sample steep BSP ramps inside or above the
		// standing hull. Keep the tolerance confined to these measured reaches;
		// applying it to other ramps changes their selected jump landing.
		base1Rise := maxRise > 16 && s.Map == "base1" && wp.Kind == 2 &&
			(wp.ToArea == 2574 || wp.ToArea == 2470 || wp.ToArea == 2452 || wp.ToArea == 2453) && p.blockedRiseApproach()
		if maxRise > 16 {
			// AAS ramp samples can sit above the actual supporting BSP floor.
			// Probe the floor before applying the full-hull landing checks.
			if drop, ok := g.GroundDrop(landing, 32); ok && drop > 4 {
				lowered := landing
				lowered[2] -= drop - 0.25
				if !base1Rise || g.PlayerMoveClear(lowered, lowered) {
					landing = lowered
				}
			}
		}
		// BSP and AAS sample a sloped landing at slightly different heights.
		// Raise only an upward walking reach, within the step-size tolerance,
		// and still require the complete standing hull to fit there.
		if base1Rise && !g.PlayerMoveClear(landing, landing) && p.Nav != nil {
			for rise := 0.5; rise <= 4; rise += 0.5 {
				adjusted := landing
				adjusted[2] += rise
				if g.PlayerMoveClear(adjusted, adjusted) && p.Nav.GroundedNear(adjusted) {
					landing = adjusted
					break
				}
			}
		}
		d := quake.Horizontal(s.Self, landing)
		minimumDistance := 48.0
		if base1Rise {
			minimumDistance = 8
		}
		height := landing[2] - s.Self[2]
		if d < minimumDistance || d > 180 || height > maxRise || height < -maxDrop {
			continue
		}
		if height < -64 && estimatedDropDamage(-height, 270, s.Gravity) != 0 {
			continue
		}
		if !g.PlayerMoveClear(landing, landing) {
			continue
		}
		drop, ok := g.GroundDrop(landing, 4)
		aasRampSupport := base1Rise && p.Nav != nil &&
			landing[2]-s.Self[2] >= 4 && p.Nav.GroundedNear(landing)
		if (!ok || drop > 4) && !aasRampSupport {
			continue
		}
		supported := 0
		for _, offset := range []quake.Vec3{{12, 12, 0}, {12, -12, 0}, {-12, 12, 0}, {-12, -12, 0}} {
			at := landing
			at[0] += offset[0]
			at[1] += offset[1]
			if _, ok := g.GroundDrop(at, 4); ok || aasRampSupport && p.Nav.GroundedNear(at) {
				supported++
			}
		}
		if supported < 4 && (!aasRampSupport || supported < 2) {
			continue
		}
		if p.Nav == nil {
			continue
		}
		if _, ok := p.Nav.Route(landing, goal); !ok {
			continue
		}
		// Standard Quake II jump: vertical impulse 270, gravity 800.
		duration := (270 + math.Sqrt(270*270-1600*(landing[2]-s.Self[2]))) / 800
		speed := d / duration
		if base1Rise {
			speed = math.Max(60, speed)
		}
		if speed > 280 || speed < 60 {
			continue
		}
		// Validate both the continuous arc and the lower envelope produced by
		// 100 ms semi-implicit gravity steps (270 - gravity*dt/2 = 230).
		// Shorter commands fall between these two envelopes.
		impulses := []float64{270}
		if landing[2] < s.Self[2]-16 {
			impulses = append(impulses, 230)
		}
		prev, clear := s.Self, true
		for _, impulse := range impulses {
			flight := (impulse + math.Sqrt(impulse*impulse-1600*(landing[2]-s.Self[2]))) / 800
			prev = s.Self
			for i := 1; i <= 24; i++ {
				u := float64(i) / 24
				tm := flight * u
				at := quake.Vec3{s.Self[0] + (landing[0]-s.Self[0])*u, s.Self[1] + (landing[1]-s.Self[1])*u, s.Self[2] + impulse*tm - 400*tm*tm}
				if !g.PlayerMoveClear(prev, at) || g.DoorShotBlocked(s.Movers, prev, at) {
					clear = false
					break
				}
				prev = at
			}
			if !clear {
				break
			}
		}
		if !clear {
			continue
		}
		if maxRise > 16 && d <= 120 && speed <= 180 {
			approachLimit := 80.0
			if base1Rise {
				approachLimit = 160 // grounded alignment revalidates the arc before takeoff
			}
			if math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1]) > approachLimit {
				// A standing arc is only valid after the approach momentum has
				// bled off; otherwise native air control carries us past it.
				continue
			}
			// This short ramp has no reliable ground run-up: the BSP probe
			// may approve retreat that native physics immediately loses.
			// Take off from the current grounded point along the checked arc.
			launchSpeed := speed
			if d > 100 {
				// A longer grounded launch from rest needs acceleration
				// during flight. The average-speed estimate alone leaves
				// the bot short under native PM_AirMove.
				launchSpeed = 400
			}
			// On the measured base3 stair reaches a turn can leave modest
			// momentum facing downhill. Its magnitude passes the standing
			// limit, but constant low input cannot reverse it before landing.
			base3StairRise := s.Map == "base3" && len(route) > 0 && route[0].Kind == 2 &&
				(route[0].ToArea == 3007 || route[0].ToArea == 3017) && landing[2]-s.Self[2] > 8
			p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, speed: launchSpeed, phase: 2, steerVelocity: base1Rise || base3StairRise}
			if (base1Rise || base3StairRise) && d > 32 {
				// Prefer cancellation along the axis carrying the larger drift.
				directions := []quake.Vec3{{landing[0] - s.Self[0], 0, 0}, {0, landing[1] - s.Self[1], 0}}
				if math.Abs(s.SelfVelocity[1]) > math.Abs(s.SelfVelocity[0]) {
					directions[0], directions[1] = directions[1], directions[0]
				}
				for _, dir := range directions {
					distance := math.Hypot(dir[0], dir[1])
					if distance > 8 && g.GroundMoveHazardStep(p.Nav, s.Self, dir[0], dir[1], 6) == "" {
						p.jump.phase = 4
						p.jump.runup = quake.Vec3{s.Self[0] + dir[0]/distance*6, s.Self[1] + dir[1]/distance*6, s.Self[2]}
						break
					}
				}
			}
			if base1Rise && math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1]) > 80 && p.jump.phase != 4 {
				p.jump = nil
				continue
			}
			return true
		}
		if landing[2] < s.Self[2]-16 {
			ux, uy := (landing[0]-s.Self[0])/d, (landing[1]-s.Self[1])/d
			along := s.SelfVelocity[0]*ux + s.SelfVelocity[1]*uy
			cross := math.Abs(s.SelfVelocity[0]*uy - s.SelfVelocity[1]*ux)
			if along >= 60 && along <= speed+30 && cross <= 50 {
				// The bot is already moving toward a verified lower landing.
				// Retreating from a sloped lip can lose ground support before
				// the run-up begins.
				p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, speed: math.Max(speed, 220), phase: 2}
				return true
			}
		}
		if landing[2] > s.Self[2]+8 {
			ux, uy := (landing[0]-s.Self[0])/d, (landing[1]-s.Self[1])/d
			along := s.SelfVelocity[0]*ux + s.SelfVelocity[1]*uy
			cross := math.Abs(s.SelfVelocity[0]*uy - s.SelfVelocity[1]*ux)
			if along >= 160 && along <= speed+20 && cross <= 50 {
				// The bot already has a grounded takeoff run toward the
				// landing. Excess momentum would carry it past the checked
				// arc, while lateral momentum would miss it; use a measured
				// run-up then.
				p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, speed: speed, phase: 2}
				return true
			}
			if along >= 160 && along <= speed+20 && cross > 50 {
				brakeForAlignment = true
			}
		}
		back := s.Self
		back[0] -= (landing[0] - s.Self[0]) / d * runupDistance
		back[1] -= (landing[1] - s.Self[1]) / d * runupDistance
		prev = s.Self
		for i := 1; i <= 6; i++ {
			at := s.Self
			at[0] += (back[0] - s.Self[0]) * float64(i) / 6
			at[1] += (back[1] - s.Self[1]) * float64(i) / 6
			_, doorBlock := g.DoorMoveBlockStep(s.Movers, prev, at[0]-prev[0], at[1]-prev[1], doorProbeStep)
			if g.GroundMoveHazardStep(p.Nav, prev, at[0]-prev[0], at[1]-prev[1], runupDistance/6) != "" || doorBlock != "" {
				clear = false
				break
			}
			prev = at
		}
		if !clear {
			continue
		}
		// Lower landings need the calculated speed: full run speed would
		// carry the bot beyond the verified landing before it reaches the floor.
		launchSpeed := 280.0
		if maxRise > 16 {
			launchSpeed = speed
		} else if landing[2] < s.Self[2]-16 {
			launchSpeed = d / ((230 + math.Sqrt(230*230-1600*(landing[2]-s.Self[2]))) / 800)
		}
		p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, speed: launchSpeed, runup: back}
		return true
	}
	if brakeForAlignment {
		// There is a checked landing, but the current lateral momentum
		// cannot be corrected in the air and the retreat is unsafe. Let
		// ground friction reduce it, then replan from the new position.
		p.jump = &jumpFlight{from: s.Self, frame: s.Frame, phase: 3}
		return true
	}
	return false
}

func (p *Planner) planVerticalRiserJump(s quake.Snapshot, landing quake.Vec3) bool {
	aboveStart, aboveLanding, below := s.Self, landing, landing
	aboveStart[2] = landing[2] + 8
	aboveLanding[2] = aboveStart[2]
	below[2] -= 2
	g := p.World.Geometry
	for _, path := range [][2]quake.Vec3{{s.Self, aboveStart}, {aboveStart, aboveLanding}, {aboveLanding, landing}} {
		trace := g.TracePlayerWithEntities(path[0], path[1], false, s.Movers, s.CollisionBodies)
		if !trace.Valid || trace.StartSolid || trace.Fraction < 1 || g.LaserMoveHazard(path[0], path[1]) {
			return false
		}
	}
	floor := g.TracePlayerWithEntities(landing, below, false, s.Movers, s.CollisionBodies)
	if !floor.Valid || floor.StartSolid || floor.Fraction >= 1 || floor.Normal[2] < .7 || g.PlayerTouchesHazard(landing) {
		return false
	}
	p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, phase: 2,
		speed: 120, motionMsec: 25, steerVelocity: true, verticalTakeoff: true}
	return true
}

func (p *Planner) jumpCommand(cmd quake.UserCmd) (quake.UserCmd, bool) {
	j := p.jump
	if j == nil {
		return cmd, false
	}
	defer func() {
		if p.jump != nil {
			p.World.Jump = p.jump.trace()
		} else {
			p.World.Jump = j.trace()
		}
	}()
	s := p.World.Snapshot
	skill, prefix := "gap_jump", "jump"
	if j.drop {
		skill, prefix = "walk_off", "drop"
	}
	travelLimit := 256.0
	if j.drop {
		// A verified descent can be deeper than the ordinary jump radius.
		// Retain a bounded margin for horizontal drift around its landing.
		travelLimit = math.Max(travelLimit, quake.Distance(j.from, j.landing)+64)
	}
	frameLimit := 35
	if j.preciseTakeoff && j.phase == 2 && j.motionMsec > 0 {
		// The level pool crossing takes about 675 ms at gravity 800.
		// With 10 ms commands the ordinary 35-frame cap ends near the apex.
		// Keep the same preparation margin, scaling only the flight budget.
		frameLimit += max(0, (675+int(j.motionMsec)-1)/int(j.motionMsec)-7)
	}
	if s.Health <= 0 || s.Frame < j.frame || s.Frame-j.frame > frameLimit || quake.Distance(s.Self, j.from) > travelLimit {
		p.jump = nil
		p.routeKnown = false
		p.World.Command = CommandDecision{MoveSource: "none", AimSource: "none", Skill: skill, LimitReason: prefix + "_aborted"}
		return cmd, true
	}
	if j.drop && !j.airborne && s.OnGround && s.Frame-j.frame < 2 {
		// Shed the approach velocity before stepping off: air braking is weak.
		if j.duck {
			cmd.Up = -200
		}
		p.World.Command = CommandDecision{MoveSource: "none", Skill: skill, LimitReason: "drop_prepare"}
		return cmd, true
	}
	if j.phase == 3 {
		if !s.OnGround || math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1]) <= 80 {
			p.jump = nil
			p.routeKnown = false
			p.World.Command = CommandDecision{MoveSource: "none", Skill: skill, LimitReason: "jump_braked"}
			return quake.UserCmd{Yaw: cmd.Yaw}, true
		}
		p.World.Command = CommandDecision{MoveSource: "none", Skill: skill, LimitReason: "jump_braking"}
		return quake.UserCmd{Yaw: cmd.Yaw}, true
	}
	if j.phase == 4 {
		if !s.OnGround || s.Frame > j.frame {
			// Revalidate the arc from the actual end of the bounded approach.
			p.jump = nil
			if !s.OnGround || !p.planRampJump() {
				p.World.Command = CommandDecision{MoveSource: "none", Skill: skill, LimitReason: "jump_alignment_failed"}
				return cmd, true
			}
			if p.jump.phase == 4 {
				p.jump.phase = 2
			}
			return p.jumpCommand(cmd)
		}
		cmd = worldMove(cmd, s, j.runup[0]-s.Self[0], j.runup[1]-s.Self[1], 60, false)
		p.World.Command = CommandDecision{MoveSource: "gap_jump", AimSource: "route", Skill: skill, LimitReason: "jump_align_ground"}
		return cmd, true
	}
	if j.phase < 2 {
		if !s.OnGround {
			p.jump = nil
			p.routeKnown = false
			p.World.Command = CommandDecision{MoveSource: "none", AimSource: "none", Skill: "gap_jump", LimitReason: "runup_lost_ground"}
			return cmd, true
		}
		if j.phase == 0 && quake.Horizontal(s.Self, j.runup) < 8 {
			j.phase = 1
		}
		takeoffRadius := 22.0
		if j.speed < 200 || j.landing[2] < j.from[2]-16 {
			takeoffRadius = 8
		}
		if j.takeoffRadius > 0 {
			takeoffRadius = j.takeoffRadius
		}
		if j.phase == 1 && quake.Horizontal(s.Self, j.from) <= takeoffRadius {
			j.phase = 2
		}
		if j.phase < 2 {
			target := j.runup
			reason := "jump_prepare"
			if j.phase == 1 {
				target = j.from
				reason = "jump_runup"
			}
			speed := j.speed
			if j.phase == 0 {
				speed = math.Min(speed, quake.Horizontal(s.Self, target)*10)
				if j.retreatSpeed > 0 {
					speed = math.Min(speed, j.retreatSpeed)
				}
			}
			cmd = worldMove(cmd, s, target[0]-s.Self[0], target[1]-s.Self[1], speed, false)
			if j.preciseTakeoff && j.phase == 1 {
				remaining := quake.Horizontal(s.Self, j.from)
				// Use a short command near the edge. A full command can step
				// completely over the takeoff point between observations.
				cmd.Msec = byte(max(8, min(100, math.Round(remaining*1000/min(j.speed, 300)))))
			}
			p.World.Command = CommandDecision{MoveSource: "gap_jump", AimSource: "route", Skill: "gap_jump", LimitReason: reason}
			return cmd, true
		}
	}
	if !s.OnGround {
		j.airborne = true
	}
	if j.airborne && s.OnGround {
		reason := prefix + "_landed"
		if !p.jumpLandingOK(s.Self, j.landing) {
			reason = prefix + "_missed"
		} else if d := p.campaignDependency; d != nil && d.DoorModel == 93 && j.forcefieldStage > d.bunk1DeckStage {
			// A repeated landing cannot renew the wall's activation timer.
			d.bunk1DeckStage, d.started = j.forcefieldStage, s.Frame
		}
		p.jump = nil
		p.routeKnown = false
		p.World.Command = CommandDecision{MoveSource: "none", AimSource: "none", Skill: skill, LimitReason: reason}
		return cmd, true
	}
	if j.verticalTakeoff && s.Self[2] < j.landing[2]+2 {
		cmd.Forward, cmd.Side, cmd.Up, cmd.Msec = 0, 0, 0, j.motionMsec
		if !j.airborne {
			cmd.Up = 200
		}
		p.World.Command = CommandDecision{MoveSource: skill, Skill: skill, LimitReason: "jump_clear_riser"}
		return cmd, true
	}
	dx, dy := j.landing[0]-s.Self[0], j.landing[1]-s.Self[1]
	cmd = worldMove(cmd, s, dx, dy, math.Min(j.speed, math.Hypot(dx, dy)*10), false)
	if j.steerVelocity {
		// PM_AirMove accelerates toward the requested direction rather than
		// replacing velocity. Aim the acceleration at the remaining velocity
		// error, so sideways motion is corrected before it carries us off ramp.
		vz := s.SelfVelocity[2]
		if !j.airborne {
			vz = 230 // lower envelope of the first 100 ms gravity step
			if j.motionMsec != 0 {
				vz = 270
			}
		}
		if j.motionMsec != 0 {
			// Semi-implicit gravity reduces the effective impulse by half a step.
			vz -= .4 * float64(j.motionMsec)
		}
		disc := vz*vz - 1600*(j.landing[2]-s.Self[2])
		minRemaining := .15
		if j.preciseTakeoff {
			// The narrow pool landing needs the full run-up velocity until
			// just before contact. A larger floor brakes while still over water.
			minRemaining = .05
		}
		remaining := minRemaining
		if disc > 0 {
			remaining = math.Max(minRemaining, (vz+math.Sqrt(disc))/800)
		}
		ex, ey := dx/remaining-s.SelfVelocity[0], dy/remaining-s.SelfVelocity[1]
		if os.Getenv("Q2_BUNK1_WALL_GAP_LANDING") == "1" && j.forcefieldStage == 2 &&
			!s.OnGround && vz < 0 && remaining <= .2 {
			// A command issued just before touchdown can finish on the ground.
			// Keep lateral steering, but avoid running back off the leading lip.
			if along := ex*dx + ey*dy; along < 0 && math.Hypot(dx, dy) > j.takeoffRadius {
				scale := along / (dx*dx + dy*dy)
				ex, ey = ex-scale*dx, ey-scale*dy
				cmd.Forward, cmd.Side = 0, 0
			}
		}
		cmd = worldMove(cmd, s, ex, ey, math.Min(400, math.Hypot(ex, ey)*10), false)
	}
	if j.motionMsec != 0 {
		cmd.Msec = j.motionMsec
	}
	if j.duck {
		cmd.Up = -200
	}
	phase := prefix + "_flight"
	if !j.airborne && !j.drop {
		cmd.Up = 200
		phase = "jump_takeoff"
	}
	p.World.Command = CommandDecision{MoveSource: skill, AimSource: "route", Skill: skill, LimitReason: phase}
	return cmd, true
}

// AAS can place a waypoint near the far side of a wide landing. Landing a
// little short is still successful when the remaining ground path is safe.
func (p *Planner) jumpLandingOK(at, landing quake.Vec3) bool {
	distance := quake.Horizontal(at, landing)
	if math.Abs(at[2]-landing[2]) > 18 {
		return false
	}
	if distance <= 32 {
		return true
	}
	if distance > 64 || p.World.Geometry == nil || p.Nav == nil {
		return false
	}
	for traveled := 0.0; traveled < distance; traveled += 16 {
		dx, dy := landing[0]-at[0], landing[1]-at[1]
		remaining := math.Hypot(dx, dy)
		if remaining <= 0.001 {
			break
		}
		step := math.Min(16, remaining)
		if p.World.Geometry.GroundMoveHazardStep(p.Nav, at, dx, dy, step) != "" {
			return false
		}
		at[0] += dx / remaining * step
		at[1] += dy / remaining * step
	}
	return true
}

// A blocked walking corner is not evidence of a gap. Only a nearby paired
// walk-off reach permits replacing its blocked entry with a verified jump.
func (p *Planner) blockedDropApproach() bool {
	r := p.World.Route
	if len(r) < 2 || r[0].Kind != 7 || r[1].Kind != 7 || r[0].ToArea != r[1].ToArea {
		return false
	}
	dz := p.World.Snapshot.Self[2] - r[1].Position[2]
	return dz >= 24 && dz <= 64 && quake.Horizontal(p.World.Snapshot.Self, r[0].Position) <= 128
}

// A walking reach can climb a ramp which the conservative BSP hull probe
// marks blocked. Only a nearby paired upward reach permits a verified jump.
func (p *Planner) blockedRiseApproach() bool {
	r := p.World.Route
	for i := 0; i+1 < len(r) && i < 6; i++ {
		if r[i].Kind != 2 || r[i+1].Kind != 2 || r[i].ToArea != r[i+1].ToArea {
			continue
		}
		rise := r[i+1].Position[2] - p.World.Snapshot.Self[2]
		minimumRise := 16.0
		if p.World.Snapshot.Map == "base1" && (r[i].ToArea == 2470 || r[i].ToArea == 2452 || r[i].ToArea == 2453) {
			minimumRise = 4
		}
		if rise >= minimumRise && rise <= 40 && quake.Horizontal(p.World.Snapshot.Self, r[i].Position) <= 128 {
			return true
		}
	}
	return false
}
