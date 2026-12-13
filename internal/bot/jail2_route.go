package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

func (p *Planner) jail2BlueKeyGoal(s quake.Snapshot) (quake.Vec3, string, bool) {
	g := p.World.Geometry
	if s.Teammate != nil || g == nil || p.Nav == nil || s.Health <= 0 {
		return quake.Vec3{}, "", false
	}
	doorsMoving := false
	for _, mover := range s.Movers {
		if mover.Model == 49 && mover.Origin[0] >= 90 || mover.Model == 50 && mover.Origin[0] <= -90 {
			p.rememberCampaignDoor(mover)
		}
		doorsMoving = doorsMoving || mover.Model == 49 && mover.Origin[0] >= 1 || mover.Model == 50 && mover.Origin[0] <= -1
	}
	_, eastOpen := p.campaignOpenedDoors[49]
	_, westOpen := p.campaignOpenedDoors[50]
	if eastOpen && westOpen {
		return quake.Vec3{}, "", false
	}
	if doorsMoving {
		// The trigger consumes the key before the leaves clear the passage.
		// Keep the gate as the current objective during that transition.
		if math.Abs(s.Self[0]) <= 170 && s.Self[1] >= -340 && s.Self[1] <= -250 {
			return s.Self, "wait_jail2_blue_doors", true
		}
		return quake.Vec3{}, "", false
	}
	if inventoryCount(s, "Blue Key") != 0 {
		for _, entity := range g.Entities {
			if entity.Model != 20 || entity.Class != "trigger_multiple" || entity.Target != "t143" {
				continue
			}
			bounds, ok := g.TouchBounds(entity)
			if !ok {
				break
			}
			center := quake.Vec3{(bounds.Min[0] + bounds.Max[0]) / 2, (bounds.Min[1] + bounds.Max[1]) / 2, (bounds.Min[2] + bounds.Max[2]) / 2}
			at, ok := p.campaignExitContact(quake.MapExit{Min: bounds.Min, Max: bounds.Max, Center: center}, s.Self)
			return at, "unlock_jail2_blue_doors", ok
		}
		return quake.Vec3{}, "", false
	}
	at, ok := p.campaignPlacedItemGoal("key_blue_key")
	return at, "collect_jail2_blue_key", ok
}

func (p *Planner) jail2YellowLaserGoal(s quake.Snapshot) (quake.Vec3, string, bool) {
	g := p.World.Geometry
	if s.Teammate != nil || s.Health <= 0 || p.jail2YellowSwitchPressed || g == nil {
		return quake.Vec3{}, "", false
	}
	for _, mover := range s.Movers {
		// The engine fires the button's targets on reaching the end of
		// its travel, then publishes animation frame 1.
		if mover.Model == 73 && mover.SolidKnown && mover.Frame == 1 && mover.Origin == (quake.Vec3{0, -10, 0}) {
			p.jail2YellowSwitchPressed = true
			p.routeKnown = false
			return quake.Vec3{}, "", false
		}
	}
	model, class, target, state := 73, "func_button", "t148", "disable_jail2_yellow_lasers"
	if inventoryCount(s, "Red Key") > 0 {
		model, class, target, state = 21, "trigger_multiple", "t142", "unlock_jail2_red_door"
	}
	for _, entity := range g.Entities {
		if entity.Model != model || entity.Class != class || entity.Target != target {
			continue
		}
		bounds, ok := g.TouchBounds(entity)
		if !ok {
			break
		}
		if model == 73 {
			// The console is mounted above the upper gallery floor.
			// Approach its north face from the standing height below it.
			at := quake.Vec3{-72, -54, 256.125}
			return at, state, p.Nav != nil && p.Nav.ExactAreaFor(at) > 0 && g.PlayerMoveClear(at, at)
		}
		center := quake.Vec3{(bounds.Min[0] + bounds.Max[0]) / 2, (bounds.Min[1] + bounds.Max[1]) / 2, (bounds.Min[2] + bounds.Max[2]) / 2}
		at, ok := p.campaignExitContact(quake.MapExit{Min: bounds.Min, Max: bounds.Max, Center: center}, s.Self)
		return at, state, ok
	}
	return quake.Vec3{}, "", false
}

func (p *Planner) jail2RedReturnCorner(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	d := p.World.Campaign
	if s.Map != "jail2" || d == nil || d.State != "unlock_jail2_red_door" ||
		p.World.Goal != "reach_level_exit" || p.Nav == nil || !p.World.Geometry.MovementComplete() ||
		p.jump != nil || p.elevator != nil || !s.OnGround || s.Health <= 0 ||
		x < -1320 || x > -1307 || y < 265 || y >= 300 || math.Abs(z-24.125) > 2 {
		return cmd, false
	}
	// The crouch reach on the west wall points east through the
	// brush. The parallel corridor is reachable through the north opening.
	to := quake.Vec3{x, 320, z}
	return p.crouchedCampaignRouteRejoin(s, cmd, to, "jail2_red_return_corner")
}

func (p *Planner) jail2BlueKeyRamp(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	d := p.World.Campaign
	if s.Map != "jail2" || s.Teammate != nil || d == nil || p.World.Geometry == nil ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 || (!keepAim && campaignConfirmedThreat(s)) ||
		(d.State != "collect_jail2_blue_key" && d.State != "unlock_jail2_blue_doors") {
		return cmd, false
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	var dx, dy float64
	switch {
	case d.State == "collect_jail2_blue_key" && x >= -1442 && x <= -1415 &&
		y >= -684 && y <= -640 && z >= -279 && z <= -250 && p.jump == nil && p.elevator == nil &&
		len(p.World.Route) > 0 && p.World.Route[0].ToArea == 3127:
		// The straight reach crosses the corner above the sloped floor.
		// Step diagonally onto the northbound side of the ramp.
		dx, dy = -1, .8
	case d.State == "collect_jail2_blue_key" && x >= -1445 && x <= -1415 &&
		y >= -664 && y <= -610 && z >= -279 && z <= -248 && p.jump == nil && p.elevator == nil &&
		len(p.World.Route) > 0 && p.World.Route[0].ToArea == 3126:
		// Gain enough ground on the slope before returning control to combat.
		dx, dy = -.25, 1
	case d.State == "collect_jail2_blue_key" && x >= -1420 && x <= -1300 &&
		y >= -552 && y <= -462 && z >= -266 && z <= -230 && p.jump == nil && p.elevator == nil &&
		len(p.World.Route) > 0 && p.World.Route[0].ToArea == 2813:
		dx, dy = 1, 1
	case keepAim:
		return cmd, false
	case d.State == "collect_jail2_blue_key" && x >= -146 && x <= -120 && y >= -522 && y <= -500 &&
		math.Abs(z+7.875) <= 1 && len(p.World.Route) > 0 && p.World.Route[0].ToArea == 1402:
		// Continue down the first tread before looking for a larger drop.
		dx = -1
	case x >= -102 && x <= -50 && y >= -630 && y <= -585 && z >= -349 && z <= -326:
		dx, dy = -1, -.25
	case d.State == "collect_jail2_blue_key" && x >= -245 && x <= -184 &&
		y >= -603 && y <= -553 && z >= -49 && z <= -12 &&
		len(p.World.Route) > 0 && p.World.Route[0].Position[0] > x:
		// The AAS waypoint is above the slope at this corner. Climb
		// along its surface before turning onto the next reach.
		dx, dy = 1, .2
	case x >= -380 && x <= -184 && y >= -528 && y <= -496 && z >= -122 && z <= -37 &&
		len(p.World.Route) > 0 && p.World.Route[0].Position[0] < x:
		dx, dy = -1, 0
	case d.State == "collect_jail2_blue_key" && x >= -954 && x <= -770 &&
		y >= -786 && y <= -744 && z > -215 && z <= -117:
		dx, dy = -1, 0
	case d.State == "unlock_jail2_blue_doors" && x >= -1420 && x <= -1300 && y >= -552 && y <= -462 && z >= -266 && z <= -230:
		dx, dy = 1, 1
	default:
		return cmd, false
	}
	// Follow the local slope until the next AAS waypoint has a clear approach.
	move := worldMove(cmd, s, dx, dy, 110, keepAim)
	move.Up = 0
	probe := move
	probe.Msec = 100
	ground := s
	ground.SelfVelocity[2] = 0
	step := predictCombatGroundStep(ground, probe)
	if step == nil {
		return cmd, false
	}
	velocity := step.Velocity
	velocity[2] = -80
	if _, clear := p.bunk1SupportedRouteStep(s.Self, velocity, s.Movers, s.CollisionBodies); !clear {
		return cmd, false
	}
	p.World.Command.MoveSource = "jail2_blue_key_ramp"
	p.World.Command.MoveLimitReason = ""
	return move, true
}

func (p *Planner) jail2EscapeHallRecess(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "jail2" || p.campaignDestination != "jail3" || s.Teammate != nil ||
		p.Nav == nil || !p.World.Geometry.MovementComplete() || !s.OnGround || s.Health <= 0 ||
		p.World.Goal != "reach_level_exit" || p.elevator != nil || p.jump != nil {
		return cmd, false
	}
	source, speed := "jail2_hall_recess_egress", -140.0
	switch {
	case x >= 36 && x <= 64 && y >= -890 && y <= -744 && math.Abs(z-8.125) <= 2 &&
		p.Nav.ExactAreaFor(s.Self) <= 0:
	case x >= -728 && x <= -692 && y >= -492 && y <= -449 && math.Abs(z+119.875) <= 2 &&
		p.World.Campaign != nil && p.World.Campaign.State == "unlock_jail2_blue_doors":
		// Keep moving until the hull has cleared the recess on its east side.
		source, speed = "jail2_key_return_recess_egress", 140
	default:
		return cmd, false
	}
	// Policy strafe can tuck the hull behind the edge of the hallway.
	// Step back into the open aisle without discarding the shot.
	landing, ok := p.bunk1SupportedRouteStep(s.Self, quake.Vec3{speed, 0, -80}, s.Movers, s.CollisionBodies)
	if !ok || p.Nav.ExactAreaFor(landing) <= 0 || (landing[0]-x)*math.Copysign(1, speed) < 5 {
		return cmd, false
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, landing, source, 145)
}

func (p *Planner) jail2TouchBlueGateTrigger(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d, g := p.World.Campaign, p.World.Geometry
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "jail2" || d == nil || d.State != "unlock_jail2_blue_doors" ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 ||
		p.jump != nil || p.elevator != nil || campaignConfirmedThreat(s) ||
		math.Abs(x) > 90 || y < -330 || y > -294 || z < 11 || z > 18.125 {
		return cmd, false
	}
	if z < 14.125 {
		// The west side of this vestibule has a four-unit step before
		// the trigger. A straight standing sweep cannot climb it.
		if x > -45 || y > -304 {
			return cmd, false
		}
		return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, quake.Vec3{x, -301, 16.125}, "jail2_blue_gate_step", 75)
	}
	// The trigger volume sits four units in front of the solid doors.
	// A full hull can touch it at the collision plane of the closed pair.
	trace := g.TracePlayerWithEntities(s.Self, quake.Vec3{x, -292, z}, false, s.Movers, s.CollisionBodies)
	if !trace.Valid || trace.StartSolid || trace.End[1]+16 <= -284 ||
		g.PlayerTouchesHazard(trace.End) || g.LaserMoveHazard(s.Self, trace.End) {
		return cmd, false
	}
	floor := trace.End
	floor[2] -= 8
	support := g.TracePlayerWithEntities(trace.End, floor, false, s.Movers, nil)
	if !support.Valid || support.StartSolid || support.Fraction >= 1 || support.Normal[2] < .7 {
		return cmd, false
	}
	move := worldMove(cmd, s, 0, 1, min(120, max(35, (trace.End[1]-y)*10)), true)
	move.Up = 0
	p.World.Command.MoveSource = "jail2_blue_gate_contact"
	p.World.Command.LimitReason = ""
	p.World.Command.MoveLimitReason = ""
	return move, true
}

func (p *Planner) jail2CrossOpeningBlueGate(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	g := p.World.Geometry
	lowStep := math.Abs(z-8.125) < 1 && y < -295 && y >= -330 && math.Abs(x) > 65
	if s.Map != "jail2" || p.campaignDestination != "jail3" || s.Teammate != nil ||
		!g.MovementComplete() || !s.OnGround || s.Health <= 0 || p.jump != nil || p.elevator != nil ||
		math.Abs(x) > 125 || y < -334 || y >= -244 || math.Abs(z-16.125) > 4 && !lowStep {
		return cmd, false
	}
	movingOrOpen := false
	for _, mover := range s.Movers {
		if (mover.Model == 49 && mover.Origin[0] > 0) || (mover.Model == 50 && mover.Origin[0] < 0) {
			movingOrOpen = true
			break
		}
	}
	if !movingOrOpen {
		return cmd, false
	}
	if lowStep {
		// The outer stair points into the open leaf. Step inward and
		// up onto the central landing before trying to cross the gate.
		return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, quake.Vec3{0, -308, 16.125}, "jail2_blue_gate_step", 130)
	}
	// The open sides of the landing drop into the lower prison. Stay
	// within the middle of the opening while the leaves are sliding away.
	target := quake.Vec3{max(-24, min(x, 24)), -244, z}
	if math.Abs(x) <= 24 && y >= -260 {
		// Put the target beyond the handoff so the supported move does
		// not stop within its arrival tolerance just before y = -244.
		target[1] = -228
	}
	path := g.TracePlayerWithEntities(s.Self, target, false, s.Movers, s.CollisionBodies)
	if !path.Valid || path.StartSolid || path.Fraction < 1 {
		target[1] = min(-300, y)
	}
	if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "jail2_blue_gate_crossing", 150); ok {
		return move, true
	}
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	p.World.Command.MoveSource = "jail2_blue_gate_wait"
	return cmd, true
}

func (p *Planner) jail2StepOverWestDoor(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "jail2" || p.campaignDestination != "jail3" || s.Teammate != nil ||
		p.World.Goal != "reach_level_exit" || !p.World.Geometry.MovementComplete() ||
		!s.OnGround || s.Health <= 0 || p.jump != nil || p.elevator != nil ||
		x < -512 || x > -423 || math.Abs(y-384) > 48 || z < 6 || z > 17 {
		return cmd, false
	}
	if len(p.World.Route) == 0 || p.World.Route[0].Kind != 2 {
		return cmd, false
	}
	dx := p.World.Route[0].Position[0] - x
	if math.Abs(dx) < 1 || dx < 0 && x < -492 {
		return cmd, false
	}
	for _, door := range s.Movers {
		if door.Model != 69 || !door.SolidKnown || door.Solid != 31 || door.Origin != (quake.Vec3{0, 0, -122}) {
			continue
		}
		// The lowered door leaves a six-unit sill. Follow the route across
		// it in either direction, including the return with the red key.
		move := worldMove(cmd, s, dx, 0, 100, true)
		move.Up = -400
		probe := move
		probe.Msec = 100
		if !p.ware1GroundMoveClear(s, probe, s.Movers) && !p.ware1StepUpClear(s, probe) {
			return cmd, false
		}
		p.World.Command.MoveSource = "jail2_west_door_step"
		p.World.Command.LimitReason = ""
		p.World.Command.MoveLimitReason = ""
		return move, true
	}
	return cmd, false
}

func (p *Planner) leaveJail2ReturnLift(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "jail2" || p.campaignDestination != "jail3" || s.Teammate != nil ||
		p.World.Geometry == nil || !s.OnGround || s.Health <= 0 ||
		x < -109 || x > 120 || y < -1552 || y > -1472 || z < 86 || z > 108 ||
		math.Abs(s.SelfVelocity[2]) > 12 {
		return cmd
	}
	for _, mover := range s.Movers {
		if mover.Model != 61 || mover.Origin != (quake.Vec3{0, 0, -402}) {
			continue
		}
		// At the lower stop, cross west toward the detention corridor.
		// Waiting or retreating north lets the lift carry us back to jail1.
		ground := s
		ground.SelfVelocity[2] = 0
		move := worldMove(cmd, ground, -130-x, -1536-y, 180, true)
		move.Up = min(move.Up, 0)
		probe := move
		probe.Msec = 100
		if p.ware1GroundMoveClear(ground, probe, s.Movers) || p.ware1StepUpClear(ground, probe) {
			p.World.Command.MoveSource = "jail2_return_lift_egress"
			return move
		}
		break
	}
	return cmd
}
