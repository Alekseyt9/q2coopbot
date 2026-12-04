package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

func (p *Planner) jail3GalleryCorner(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "jail3" || !p.campaignActive(s) || p.campaignDestination != "security" ||
		p.World.Geometry == nil || p.World.Goal != "reach_level_exit" || !s.OnGround ||
		s.Health <= 0 || p.jump != nil || campaignConfirmedThreat(s) {
		return cmd, false
	}
	var dx, dy float64
	speed := 125.0
	switch {
	case x >= -910 && x <= -853 && y >= -950 && y <= -900 && z >= 902 && z <= 914:
		dx, dy, speed = 1, 1, 105
	case x >= -804 && x <= -753 && y >= -943 && y <= -930 && z >= 904 && z <= 914:
		// Traverse the upper tread before turning into the walkway.
		dx = -1
	case x >= -674 && x <= -630 && y >= -670 && y <= -640 && z >= 776 && z <= 794:
		// The AAS has a narrow intermediate area over a supported stair.
		dx = 1
	default:
		return cmd, false
	}
	move := worldMove(cmd, s, dx, dy, speed, false)
	move.Up = 0
	probe := move
	probe.Msec = 100
	step := predictCombatGroundStep(s, probe)
	if step == nil {
		return cmd, false
	}
	velocity := step.Velocity
	velocity[2] = -80
	next, clear := p.bunk1SupportedRouteStep(s.Self, velocity, s.Movers, s.CollisionBodies)
	if !clear || (next[0]-x)*dx <= 0 || dy != 0 && next[1] <= y {
		return cmd, false
	}
	p.World.Command.MoveSource = "jail3_gallery_corner"
	return move, true
}

func (p *Planner) jail3SupportedStairStep(s quake.Snapshot, cmd quake.UserCmd, target quake.Vec3) (quake.UserCmd, bool) {
	route := p.World.Route
	distance := quake.Horizontal(s.Self, target)
	if s.Map != "jail3" || !p.campaignActive(s) || p.campaignDestination != "security" ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 ||
		len(route) == 0 || route[0].Kind != 2 || distance < 2 || distance > 40 ||
		math.Abs(target[2]-s.Self[2]) > 18 || campaignConfirmedThreat(s) {
		return cmd, false
	}
	dx, dy := target[0]-s.Self[0], target[1]-s.Self[1]
	move := worldMove(cmd, s, dx, dy, min(125, max(85, distance*10)), false)
	move.Up = 0
	probe := move
	probe.Msec = 100
	step := predictCombatGroundStep(s, probe)
	if step == nil {
		return cmd, false
	}
	velocity := step.Velocity
	velocity[2] = -80
	next, ok := p.bunk1SupportedRouteStep(s.Self, velocity, s.Movers, s.CollisionBodies)
	if !ok || (next[0]-s.Self[0])*dx+(next[1]-s.Self[1])*dy < distance ||
		math.Abs(next[2]-s.Self[2]) > 18 {
		return cmd, false
	}
	p.World.Command.MoveSource = "jail3_supported_stair_step"
	return move, true
}

func (p *Planner) guardJail3ReturnExit(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	g := p.World.Geometry
	if s.Map != "jail3" || !p.campaignActive(s) || p.campaignDestination != "security" ||
		p.campaignUnitTrip != nil || g == nil || !s.OnGround || s.Health <= 0 ||
		s.Self[1] > -1700 {
		return cmd
	}
	for _, exit := range g.Exits() {
		if exit.Destination != "jail2$jail3b" || s.Self[0]+32 < exit.Min[0] ||
			s.Self[0]-32 > exit.Max[0] || s.Self[2]+32 <= exit.Min[2] ||
			s.Self[2]-24 >= exit.Max[2] || s.Self[1] > exit.Max[1]+72 {
			continue
		}
		// Near the return trigger, replace retreat with a checked step
		// toward the jail corridor while retaining the policy's shot.
		probe := cmd
		probe.Up = 0
		step := predictCombatGroundStep(s, probe)
		if step != nil && step.Displacement[1] > 1 {
			return cmd
		}
		move := worldMove(probe, s, 0, 1, 200, true)
		step = predictCombatGroundStep(s, move)
		if step == nil {
			return cmd
		}
		velocity := step.Velocity
		velocity[2] = -80
		if next, clear := p.bunk1SupportedRouteStep(s.Self, velocity, s.Movers, s.CollisionBodies); clear && next[1] > s.Self[1] {
			p.World.Command.MoveSource = "jail3_return_exit_egress"
			p.World.Command.MoveLimitReason = "avoid_jail2_return"
			return move
		}
		break
	}
	return cmd
}
