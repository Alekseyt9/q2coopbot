package bot

import (
	"math"
	"q2coopbot/internal/policy"
	"q2coopbot/internal/quake"
)

// An experimental movement-only correction for a policy that repeatedly
// walks into the same wall. A successful ordinary command takes priority.
// There is no state shared between maps, lives or observation gaps.
type campaignCombatWall struct {
	level             string
	last, since, life int
	start             quake.Vec3
}

func (h *campaignCombatWall) choose(p *Planner, s quake.Snapshot, life int, wanted, guarded quake.UserCmd, safety []policy.Intervention) (quake.UserCmd, string) {
	g := p.World.Geometry
	blocked := false
	for _, c := range safety {
		if c.Component == "movement" {
			if c.Reason != "static_hull_blocked" {
				*h = campaignCombatWall{}
				return guarded, ""
			}
			blocked = true
		}
	}
	if !blocked || s.Health <= 0 || !s.OnGround || s.Teammate != nil || s.PMType != 0 || s.PMTime != 0 || !s.PMStateKnown ||
		wanted.Up != 0 || wanted.Side == 0 && wanted.Forward == 0 || guarded.Side != 0 || guarded.Forward != 0 || guarded.Up != 0 ||
		guarded.Msec != 100 || p.jump != nil || p.elevator != nil || p.button != nil || p.Nav == nil || !g.MovementComplete() {
		*h = campaignCombatWall{}
		return guarded, ""
	}
	valid := func(c quake.UserCmd) (quake.Vec3, bool) {
		forecast, why := g.ForecastDryMove(nil, s, c)
		end := forecast.Position
		if why != "" || forecast.SupportModel != 0 || forecast.Kind == "ladder" || quake.Horizontal(s.Self, end) < 4 ||
			math.Abs(end[2]-s.Self[2]) > 2 || g.PlayerTouchesHazard(end) || g.LaserMoveHazard(s.Self, end) {
			return end, false
		}
		return end, true
	}
	// A crouched actor can be unable to stand even with the key released.
	// Prefer its original movement if the actual hull can make progress.
	if own, ok := p.checkedForcedDuckMotion(s, wanted, guarded, safety); ok {
		if _, ok = valid(own); ok {
			*h = campaignCombatWall{}
			return own, "campaign_duck_motion"
		}
	}
	if h.level != s.Map || h.life != life || s.Frame < h.last || s.Frame > h.last+1 || quake.Distance(h.start, s.Self) > 12 {
		*h = campaignCombatWall{level: s.Map, since: s.Frame, start: s.Self, life: life}
	}
	h.last = s.Frame
	if s.Frame-h.since < 6 || math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1]) > 25 {
		return guarded, ""
	}
	minDistance := func(at quake.Vec3) float64 {
		nearest := 1e6
		for _, e := range s.Enemies {
			if e.ClearShot != nil && *e.ClearShot && math.Abs(e.Origin[2]-at[2]) < 96 {
				nearest = min(nearest, quake.Horizontal(at, e.Origin))
			}
		}
		return nearest
	}
	before := minDistance(s.Self)
	if before > 768 {
		return guarded, ""
	}
	best, value := guarded, 0.
	for j := 0; j < 12; j++ {
		rad := float64(j) * math.Pi / 6
		alt := worldMove(guarded, s, math.Cos(rad), math.Sin(rad), 155, true)
		cmd, changes := p.guardDirectCombatEnvironment(s, alt, true, true)
		if cmd != alt {
			var ok bool
			cmd, ok = p.checkedForcedDuckMotion(s, alt, cmd, changes)
			if !ok || cmd != alt {
				continue
			}
		}
		end, ok := valid(cmd)
		if !ok {
			continue
		}
		gain := minDistance(end) - before
		if before < 150 && gain < -1 {
			continue
		}
		// Keep the new heading close to the policy request while preferring
		// a clear lateral step or an increase in the nearest enemy distance.
		similarity := float64(cmd.Forward)*float64(wanted.Forward) + float64(cmd.Side)*float64(wanted.Side)
		score := quake.Horizontal(end, s.Self) + similarity/(155*400)*3
		if before < 220 {
			score += gain
		}
		if score > value {
			best, value = cmd, score
		}
	}
	if best == guarded {
		return guarded, ""
	}
	return best, "campaign_wall_escape"
}
