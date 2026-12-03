package bot

import "q2coopbot/internal/quake"

func (p *Planner) jail3GalleryCorner(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "jail3" || !p.campaignActive(s) || p.campaignDestination != "security" ||
		p.World.Geometry == nil || p.World.Goal != "reach_level_exit" || !s.OnGround ||
		s.Health <= 0 || p.jump != nil || campaignConfirmedThreat(s) ||
		x < -910 || x > -853 || y < -950 || y > -900 || z < 902 || z > 914 {
		return cmd, false
	}
	// Cut across the shallow inside corner before turning up the gallery.
	move := worldMove(cmd, s, 1, 1, 105, false)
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
	if !clear || next[1] <= y || next[0] <= x {
		return cmd, false
	}
	p.World.Command.MoveSource = "jail3_gallery_corner"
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
