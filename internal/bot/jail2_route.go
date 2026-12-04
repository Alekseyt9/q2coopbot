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
	for _, entity := range g.Entities {
		if entity.Class != "key_blue_key" {
			continue
		}
		at := entity.Origin
		at[2] += 24
		if drop, ok := g.GroundDrop(at, 96); ok {
			at[2] -= drop - .25
			if p.Nav.ExactAreaFor(at) > 0 && g.PlayerMoveClear(at, at) {
				return at, "collect_jail2_blue_key", true
			}
		}
	}
	return quake.Vec3{}, "", false
}

func (p *Planner) jail2BlueKeyRamp(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	if s.Map != "jail2" || s.Teammate != nil || d == nil || p.World.Geometry == nil ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 || campaignConfirmedThreat(s) ||
		(d.State != "collect_jail2_blue_key" && d.State != "unlock_jail2_blue_doors") {
		return cmd, false
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	var dx, dy float64
	switch {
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
	move := worldMove(cmd, s, dx, dy, 110, false)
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
	return move, true
}

func (p *Planner) jail2EscapeHallRecess(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "jail2" || p.campaignDestination != "jail3" || s.Teammate != nil ||
		p.Nav == nil || !p.World.Geometry.MovementComplete() || !s.OnGround || s.Health <= 0 ||
		p.World.Goal != "reach_level_exit" || p.elevator != nil || p.jump != nil ||
		x < 36 || x > 64 || y < -890 || y > -744 || math.Abs(z-8.125) > 2 ||
		p.Nav.ExactAreaFor(s.Self) > 0 {
		return cmd, false
	}
	// Policy strafe can tuck the hull behind the edge of the hallway.
	// Step back into the open aisle without discarding the shot.
	landing, ok := p.bunk1SupportedRouteStep(s.Self, quake.Vec3{-140, 0, -80}, s.Movers, s.CollisionBodies)
	if !ok || p.Nav.ExactAreaFor(landing) <= 0 || landing[0] > x-5 {
		return cmd, false
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, landing, "jail2_hall_recess_egress", 145)
}

func (p *Planner) jail2TouchBlueGateTrigger(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d, g := p.World.Campaign, p.World.Geometry
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "jail2" || d == nil || d.State != "unlock_jail2_blue_doors" ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 ||
		p.jump != nil || p.elevator != nil || campaignConfirmedThreat(s) ||
		math.Abs(x) > 90 || y < -330 || y > -294 || math.Abs(z-16.125) > 2 {
		return cmd, false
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

func (p *Planner) jail2StepOverWestDoor(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "jail2" || p.campaignDestination != "jail3" || s.Teammate != nil ||
		p.World.Goal != "reach_level_exit" || !p.World.Geometry.MovementComplete() ||
		!s.OnGround || s.Health <= 0 || p.jump != nil || p.elevator != nil ||
		x < -492 || x > -423 || math.Abs(y-384) > 48 || z < 6 || z > 17 {
		return cmd, false
	}
	if z < 12 && (len(p.World.Route) == 0 || p.World.Route[0].Position[0] >= x) {
		return cmd, false
	}
	for _, door := range s.Movers {
		if door.Model != 69 || !door.SolidKnown || door.Solid != 31 || door.Origin != (quake.Vec3{0, 0, -122}) {
			continue
		}
		// The lowered door leaves a six-unit sill. Use the same checked
		// crouched step as at the entrance to the previous prison map.
		move := worldMove(cmd, s, -1, 0, 100, true)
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
