package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

func (p *Planner) jail3GalleryCorner(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "jail3" || !p.campaignActive(s) ||
		p.World.Geometry == nil || p.World.Goal != "reach_level_exit" || !s.OnGround ||
		s.Health <= 0 || p.jump != nil || campaignConfirmedThreat(s) {
		return cmd, false
	}
	var dx, dy float64
	speed := 125.0
	gallery := p.jail3GalleryRoute(s)
	collectingKey := p.World.Campaign != nil && p.World.Campaign.State == "collect_jail3_red_key"
	switch {
	case collectingKey && x >= -880 && x <= -792 && y >= -778 && y < -686 && z >= 839 && z <= 895:
		// Take the east side of the treads to keep the route connected.
		dy, speed = 1, 110
		if x < -814 {
			dx = 1
		}
	case p.campaignDestination == "jail2" && !collectingKey && x > -467 && x < -400 &&
		y >= -416 && y <= -339 && z >= 775 && z <= 804:
		dx, speed = -1, 110
	case p.campaignDestination == "jail5" && x >= -968 && x <= -897 &&
		y >= -1103 && y <= -978 && z >= 815 && z <= 896:
		// Cross the boundary between the two connected lanes before
		// following the sloped corridor toward the lower gallery.
		dy, speed = -1, 110
		dx = max(-1, min(1, (-945-x)/25))
	case p.campaignDestination == "jail5" && x >= -1215 && x <= -1195 &&
		y >= -1098 && y <= -1036 && z >= 827 && z <= 838 &&
		len(p.World.Route) > 0 && p.World.Route[0].Kind == 2 &&
		(p.World.Route[0].ToArea == 4542 || p.World.Route[0].ToArea == 4594):
		// The horizontal hull sweep meets the slope at this seam.
		// Take a supported uphill step toward the next walking reach.
		dy, speed = -1, 100
	case gallery && x >= -910 && x <= -853 && y >= -950 && y <= -900 && z >= 902 && z <= 914:
		dx, dy, speed = 1, 1, 105
	case gallery && x >= -804 && x <= -753 && y >= -943 && y <= -930 && z >= 904 && z <= 914:
		// Traverse the upper tread before turning into the walkway.
		dx = -1
	case gallery && x >= -674 && x <= -630 && y >= -670 && y <= -640 && z >= 776 && z <= 794:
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
	if !clear || dx != 0 && (next[0]-x)*dx <= 0 || dy != 0 && (next[1]-y)*dy <= 0 {
		return cmd, false
	}
	p.World.Command.MoveSource = "jail3_gallery_corner"
	return move, true
}

func (p *Planner) jail3GalleryRoute(s quake.Snapshot) bool {
	return s.Map == "jail3" && p.campaignActive(s) &&
		(p.campaignDestination == "security" || p.World.Campaign != nil && p.World.Campaign.State == "collect_jail3_red_key")
}

// On the return leg, a prisoner can occupy the center of the corridor.
// Check each side of its live hull and move around it without firing.
func (p *Planner) jail3BypassInmate(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g := p.World.Geometry
	if s.Map != "jail3" || !p.campaignActive(s) || p.campaignDestination != "jail2" || p.World.Campaign == nil ||
		p.World.Campaign.State != "approach_exit" || p.World.Goal != "reach_level_exit" ||
		!s.OnGround || s.Health <= 0 || !g.HasCollision() || s.Self[1] < -1680 || s.Self[1] > -1220 ||
		math.Abs(s.Self[0]+832) > 64 || math.Abs(s.Self[2]-840) > 6 || campaignConfirmedThreat(s) {
		return cmd, false
	}
	for _, body := range s.CollisionBodies {
		gap := s.Self[1] - body.Origin[1]
		_, hi, solid := body.SolidBounds()
		if !solid || body.ModelPath != "models/monsters/insane/tris.md2" || gap < -36 || gap > 72 ||
			math.Abs(s.Self[2]-body.Origin[2]) > 8 {
			continue
		}
		for _, x := range [...]float64{body.Origin[0] + hi[0] + 18, body.Origin[0] - hi[0] - 18} {
			entry := s.Self
			entry[0] = x
			if math.Abs(s.Self[0]-x) > 1 {
				entry[1] = max(entry[1], body.Origin[1]+hi[1]+19)
			}
			exit := entry
			exit[1] = body.Origin[1] - hi[1] - 20
			lane := g.TracePlayerWithEntities(entry, exit, false, s.Movers, s.CollisionBodies)
			if !lane.Valid || lane.StartSolid || lane.Fraction < 1 {
				continue
			}
			target := exit
			if math.Abs(s.Self[0]-x) > 1 {
				target = entry
				if entry[1]-s.Self[1] > 1 {
					target[0] = s.Self[0]
				}
			}
			dx, dy := target[0]-s.Self[0], target[1]-s.Self[1]
			move := worldMove(cmd, s, dx, dy, min(130, 10*math.Hypot(dx, dy)), false)
			move.Up = 0
			probe := move
			probe.Msec = 100
			step := predictCombatGroundStep(s, probe)
			if step == nil {
				continue
			}
			velocity := step.Velocity
			velocity[2] = -80
			next, ok := p.bunk1SupportedRouteStep(s.Self, velocity, s.Movers, s.CollisionBodies)
			if ok && (next[0]-s.Self[0])*dx+(next[1]-s.Self[1])*dy > 0 {
				p.World.Command.MoveSource = "jail3_bypass_inmate"
				return move, true
			}
		}
	}
	return cmd, false
}

func (p *Planner) jail3SupportedStairStep(s quake.Snapshot, cmd quake.UserCmd, target quake.Vec3) (quake.UserCmd, bool) {
	route := p.World.Route
	distance := quake.Horizontal(s.Self, target)
	if !p.jail3GalleryRoute(s) ||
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

func (p *Planner) jail3KeyTreadCorner(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "jail3" || d == nil || d.State != "collect_jail3_red_key" ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 ||
		p.jump != nil || p.elevator != nil || !p.World.Geometry.MovementComplete() ||
		x < -422 || x > -340 || y < -662 || y > -599 || math.Abs(z-760.125) > 2 {
		return cmd, false
	}
	for _, enemy := range s.Enemies {
		if enemy.ClearShot != nil && *enemy.ClearShot && quake.Distance(s.Self, enemy.Origin) < 225 {
			return cmd, false
		}
	}
	var target quake.Vec3
	switch {
	case x > -378 && y > -643:
		target = quake.Vec3{x, -655, z}
	case y <= -643:
		target = quake.Vec3{-436, y, z}
	default:
		return cmd, false
	}
	// The long reach cuts the wall from the east recess. Clear the
	// opening to the south before moving west across the corridor.
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "jail3_key_tread_corner", 145)
}

func (p *Planner) jail3KeyTreadCombatStep(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	d := p.World.Campaign
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "jail3" || d == nil || d.State != "collect_jail3_red_key" ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 ||
		p.jump != nil || p.elevator != nil || !p.World.Geometry.MovementComplete() ||
		x < -605 || x > -340 || y < -705 || y > -510 || z < 758 || z > 779 {
		return cmd
	}
	for _, enemy := range s.Enemies {
		if enemy.ClearShot != nil && *enemy.ClearShot && quake.Distance(s.Self, enemy.Origin) < 225 {
			return cmd
		}
	}
	// The distant upper-room gunners can keep combat active beyond the
	// whole tread. Follow supported reaches while keeping the policy aim.
	if move, ok := p.campaignFollowWalkingReaches(s, cmd, "jail3_key_tread_combat_step", 155, 140); ok {
		return move
	}
	return p.checkedBlockedCombatRouteStep(s, cmd, "jail3_key_tread_combat_step")
}

func (p *Planner) guardJail3RedKeyShelf(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	d := p.World.Campaign
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "jail3" || d == nil || d.State != "collect_jail3_red_key" ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 ||
		p.jump != nil || !p.World.Geometry.MovementComplete() ||
		x < -350 || x > -198 || y < -443 || y > -216 || math.Abs(z-840.125) > 2 {
		return cmd
	}
	// Reserve room for deceleration before a sideways retreat reaches
	// the drop to the lower prison floor.
	cmd.Up = min(cmd.Up, 0)
	return p.checkedCombatLedgeMove(s, cmd, true, "jail3_red_key_shelf_brake")
}

func (p *Planner) guardJail3ReturnExit(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	g := p.World.Geometry
	collectingRedKey := p.World.Campaign != nil && p.World.Campaign.State == "collect_jail3_red_key"
	departingEntry := collectingRedKey || p.campaignDestination != "" && p.campaignDestination != "jail2"
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map == "jail3" && departingEntry && p.Nav != nil && g.HasCollision() && s.OnGround && s.Health > 0 &&
		x >= -783 && x <= -769 && y >= -1744 && y <= -1620 && math.Abs(z-840.125) <= 1 &&
		p.Nav.ExactAreaFor(s.Self) <= 0 {
		// Combat can push the crouched player beyond the standing nav area
		// along the wall. Move west before turning into the gallery.
		if move, ok := p.crouchedCampaignRouteRejoin(s, cmd, quake.Vec3{-803, y, z}, "jail3_entry_crouch_rejoin"); ok {
			return move
		}
	}
	if s.Map != "jail3" || !p.campaignActive(s) || p.campaignDestination == "" ||
		(p.campaignDestination == "jail2" && !collectingRedKey) ||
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
