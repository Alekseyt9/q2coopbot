package bot

import (
	"math"
	"q2coopbot/internal/quake"
)

// Air movement guards can suppress every move on a ladder, especially
// when combat turns the view away from it. Check the same one-unit sweep
// as pmove before handing the view to the traversal controller.
func (p *Planner) climbObservedCampaignLadder(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g, route := p.World.Geometry, p.World.Route
	// A replan partway up a ladder can start at its foot. The short
	// approach points below us are already past, not a way back down.
	for i := 0; i < 2 && len(route) > 1 && route[0].Kind == 2; i++ {
		at := route[0].Position
		if at[2] >= s.Self[2]-18 || quake.Horizontal(s.Self, at) > 24 ||
			quake.Horizontal(s.Self, route[1].Position) > 24 {
			break
		}
		route = route[1:]
	}
	// The AAS may place the end of the ladder one step below the
	// lip. Keep the final upward command until the hull clears it.
	ventTop := len(route) > 0 && s.Map == "ware1" && route[0].Kind == 6 && route[0].ToArea == 2305 &&
		math.Abs(s.Self[0]+324) <= 12 && math.Abs(s.Self[1]+1344) <= 1 && s.Self[2] >= -48 && s.Self[2] < -15.875
	if !p.Campaign || p.World.Goal != "reach_level_exit" || p.World.Campaign == nil ||
		s.Health <= 0 || s.OnGround || s.Ducked || s.Teammate != nil || math.Abs(s.SelfVelocity[2]) > 200 ||
		p.jump != nil || p.button != nil || p.elevator != nil || p.campaignDependency != nil ||
		len(route) == 0 || route[0].Kind != 6 || route[0].Position[2] <= s.Self[2] && !ventTop ||
		cmd.Msec != 100 || !g.MovementComplete() {
		return cmd, false
	}
	up := s.Self
	up[2] += 21
	sweep := func(to quake.Vec3) quake.PlayerTrace {
		return g.TracePlayerWithEntities(s.Self, to, false, s.Movers, s.CollisionBodies)
	}
	if tr := sweep(up); !tr.Valid || tr.StartSolid || tr.Fraction != 1 || g.PlayerTouchesHazard(up) || g.LaserMoveHazard(s.Self, up) {
		return cmd, false
	}
	for _, d := range [...]quake.Vec3{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}} {
		to := s.Self
		to[0] += d[0]
		to[1] += d[1]
		tr := sweep(to)
		if !tr.Valid || !tr.Ladder || tr.StartSolid || tr.Fraction >= 1 || tr.Normal[0]*d[0]+tr.Normal[1]*d[1] > -.98 {
			continue
		}
		cmd.Pitch, cmd.Up = -8192-s.DeltaAngles[0], 0
		cmd = worldMove(cmd, s, d[0], d[1], 150, false)
		cmd.Buttons &^= 1
		p.World.Command.MoveSource, p.World.Command.AimSource = "campaign_ladder", "route"
		return cmd, true
	}
	return cmd, false
}

// A replan in the vertical shaft sometimes assigns the area on the
// floor to a player hanging high on the rungs. Confirm a continuous
// ladder, an unobstructed shaft and the intended floor before descending.
func (p *Planner) descendObservedCampaignLadder(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g, r := p.World.Geometry, p.World.Route
	if !p.Campaign || p.World.Campaign == nil || p.World.Goal != "reach_level_exit" || !g.MovementComplete() ||
		s.OnGround || s.Ducked || s.Teammate != nil || s.Health <= 0 || s.PMType != 0 || s.PMTime != 0 || p.elevator != nil || p.jump != nil || p.button != nil || p.campaignDependency != nil ||
		cmd.Msec != 100 || cmd.Buttons != 0 || math.Abs(s.SelfVelocity[2]) > 205 || len(r) < 2 || r[0].Kind != 2 || r[1].Kind != 2 ||
		math.Abs(r[1].Position[2]-r[0].Position[2]) > 6 || quake.Horizontal(s.Self, r[0].Position) > 16 || campaignConfirmedThreat(s) {
		return cmd, false
	}
	for i := 2; i < min(5, len(r)); i++ {
		if r[i].Kind == 6 && quake.Horizontal(r[i].Position, s.Self) < 32 {
			return cmd, false
		}
	}
	dz := s.Self[2] - r[0].Position[2]
	if dz < 8 || dz > 400 {
		return cmd, false
	}
	below := s.Self
	below[2] = r[0].Position[2] - 5
	hit := g.TracePlayerWithEntities(s.Self, below, false, s.Movers, s.CollisionBodies)
	if !hit.Valid || hit.StartSolid || hit.Fraction >= 1 || hit.Normal[2] < .7 || math.Abs(hit.End[2]-r[0].Position[2]) > 3 || g.PlayerTouchesHazard(hit.End) || g.LaserMoveHazard(s.Self, hit.End) {
		return cmd, false
	}
	for _, d := range []quake.Vec3{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}} {
		full := true
		for at := s.Self; at[2] > hit.End[2]+3; at[2] -= 18 {
			to := at
			to[0] += d[0]
			to[1] += d[1]
			tr := g.TracePlayerWithEntities(at, to, false, s.Movers, s.CollisionBodies)
			if !tr.Valid || tr.StartSolid || tr.Fraction >= 1 || !tr.Ladder || tr.Normal[0]*d[0]+tr.Normal[1]*d[1] > -.98 || g.PlayerTouchesHazard(at) {
				full = false
				break
			}
		}
		if !full {
			continue
		}
		cmd.Pitch, cmd.Up = 8192-s.DeltaAngles[0], 0
		cmd = worldMove(cmd, s, d[0], d[1], 110, false)
		p.World.Command.MoveSource, p.World.Command.AimSource = "campaign_ladder_descend", "route"
		return cmd, true
	}
	return cmd, false
}
