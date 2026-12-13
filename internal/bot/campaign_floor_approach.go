package bot

import (
	"math"
	"q2coopbot/internal/quake"
)

// AAS can put the first walk-off point far up a ramp or just before a
// stair. Approach the near end or finish a single stair. This never
// approves a deep drop or replaces a jump, door interaction or lift ride.
func (p *Planner) resumeFloorApproach(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g, r := p.World.Geometry, p.World.Route
	if !p.Campaign || p.Nav == nil || !g.MovementComplete() || len(r) == 0 || s.Health <= 0 || s.Teammate != nil || !s.OnGround ||
		s.PMType != 0 || s.PMTime != 0 || p.elevator != nil || p.jump != nil || p.campaignDependency != nil || p.button != nil || p.bridgeLink != nil ||
		cmd.Msec != 100 || cmd.Buttons != 0 || cmd.Forward != 0 || cmd.Side != 0 || cmd.Up != 0 || math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1]) > 25 ||
		g.PlayerTouchesHazard(s.Self) || campaignConfirmedThreat(s) {
		return cmd, false
	}
	at := r[0].Position
	distance := quake.Horizontal(at, s.Self)
	nearEdge := r[0].Kind == 7 && len(r) > 1 && r[1].Kind == 7 && r[1].ToArea == r[0].ToArea && r[1].Position[2] < at[2]
	// The AAS may already have consumed the first half of a walk-off.
	// Only follow the second half directly when it's an ordinary stair
	// followed by a walk at the same height.
	stairEnd := r[0].Kind == 7 && len(r) > 1 && r[1].Kind == 2 && math.Abs(r[1].Position[2]-at[2]) < 2 && math.Abs(at[2]-s.Self[2]) <= 18.125
	maxRise := math.Max(18.125, distance*.75+5)
	if nearEdge && at[2] > s.Self[2] && distance <= 64 {
		// At a 45 degree ramp the approach point rises one unit per
		// unit of forward progress. Still verify the floor of each step.
		maxRise = math.Max(maxRise, distance+2)
	}
	if (r[0].Kind != 2 && !nearEdge && !stairEnd) || distance < 4 || distance > 512 || math.Abs(at[2]-s.Self[2]) > maxRise {
		return cmd, false
	}
	if nearEdge && distance < 12 && at[2]-r[1].Position[2] > 18.125 {
		return cmd, false
	}
	below := s.Self
	below[2] -= 2
	support := g.TracePlayer(s.Self, below, s.Ducked)
	if !support.Valid || support.StartSolid || support.Fraction >= 1 || support.Normal[2] < .7 {
		return cmd, false
	}
	heading := math.Atan2(at[1]-s.Self[1], at[0]-s.Self[0])
	for _, offset := range [...]float64{0, -18, 18, -38, 38, -60, 60, -74, 74} {
		a := heading + offset*math.Pi/180
		// Full ground friction can remove this speed in a single release.
		move := worldMove(cmd, s, math.Cos(a), math.Sin(a), min(60, distance*8), true)
		if s.Ducked {
			move.Up = -200
		}
		pred := predictCombatGroundStep(s, move)
		if pred == nil {
			continue
		}
		velocity := pred.Velocity
		velocity[2] = -80
		next, ok := p.supportedCampaignStep(s.Self, velocity, s.Ducked, s.Movers, s.CollisionBodies)
		if !ok {
			continue
		}
		end, ok := g.SnapPlayerPosition(next, s.Ducked, s.Movers, s.CollisionBodies)
		if !ok || math.Abs(end[2]-s.Self[2]) > 18.125 || quake.Horizontal(end, at) > distance-1.5 || g.PlayerTouchesHazard(end) {
			continue
		}
		if _, block := g.DoorMoveBlockStep(s.Movers, s.Self, end[0]-s.Self[0], end[1]-s.Self[1], quake.Horizontal(end, s.Self)); block != "" {
			continue
		}
		below = end
		below[2] -= 18.125
		floor := g.TracePlayer(end, below, s.Ducked)
		if !floor.Valid || floor.StartSolid || floor.Fraction >= 1 || floor.Normal[2] < .7 || g.PlayerTouchesHazard(floor.End) || g.LaserMoveHazard(end, floor.End) || p.Nav.AreaFor(floor.End) < 1 {
			continue
		}
		p.World.Command.MoveSource = "campaign_floor_approach"
		p.World.Command.MoveLimitReason = ""
		p.World.Command.LimitReason = ""
		p.World.Command.MovePoint = &end
		p.routeKnown = false
		return move, true
	}
	return cmd, false
}

// A downward sliding door sometimes leaves a small sill. Requiring a
// fully open observed brush keeps a closed door under the normal guard.
func (p *Planner) openDoorSill(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if p.Campaign && p.World.Goal == "reach_level_exit" && p.World.Campaign != nil &&
		s.OnGround && s.Health > 0 && s.Teammate == nil && cmd.Msec == 100 && cmd.Buttons == 0 &&
		p.jump == nil && p.elevator == nil && !campaignConfirmedThreat(s) && (s.Map == "jail4" || s.Map == "jail5") {
		x, y, z := s.Self[0], s.Self[1], s.Self[2]
		axis, model := 1, 56
		target := quake.Vec3{-192, -2350, z}
		switch {
		case s.Map == "jail4" && p.World.Campaign.State == "collect_jail4_cd" &&
			x > -244 && x < -140 && y >= -2424 && y < -2360 && z > 23 && z < 32:
		case s.Map == "jail5" && p.World.Campaign.State == "collect_jail5_pyramid_key" &&
			x >= -600 && x < -524 && y > 530 && y < 622 && z > 7 && z < 16:
			axis, model = 0, 34
			target = quake.Vec3{-512, 576, z}
		default:
			return cmd, false
		}
		for _, m := range s.Movers {
			if m.Model != model || !m.SolidKnown || m.Solid != 31 || math.Abs(m.Origin[2]+122) > .125 {
				continue
			}
			move := worldMove(cmd, s, target[0]-x, target[1]-y, 135, true)
			move.Up = 0
			t, why := p.World.Geometry.ForecastDryMove(nil, s, move)
			if why != "" || t.Position[axis] < s.Self[axis] || quake.Horizontal(t.Position, s.Self) < 2 ||
				math.Abs(t.Position[2]-s.Self[2]) > 7 || p.World.Geometry.PlayerTouchesHazard(t.Position) {
				return cmd, false
			}
			foot := t.Position
			foot[2] -= 8
			floor := p.World.Geometry.TracePlayerWithEntities(t.Position, foot, false, s.Movers, nil)
			if !floor.Valid || floor.StartSolid || floor.Fraction >= 1 || floor.Normal[2] < .7 {
				return cmd, false
			}
			p.World.Command.MoveSource = s.Map + "_entry_step"
			p.World.Command.MoveLimitReason = ""
			p.World.Command.LimitReason = ""
			return move, true
		}
	}
	if s.Map != "jail1" || p.World.Goal != "reach_level_exit" || s.Self[1] < -1800 || s.Self[1] > -1740 || s.Self[0] < -657 || s.Self[0] > -495 || math.Abs(s.Self[2]-88) > 8 {
		return cmd, false
	}
	for _, m := range s.Movers {
		if m.Model == 65 && m.SolidKnown && m.Solid == 31 && m.Origin[2] <= -121.875 {
			return p.resumeFloorApproach(s, cmd)
		}
	}
	return cmd, false
}
