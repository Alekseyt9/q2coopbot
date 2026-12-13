package bot

import (
	"math"
	"q2coopbot/internal/quake"
)

// A portal can point into a wall while a usable lower floor is behind
// the player. Search only after ordinary route recovery has failed.
// Require a damage-free first landing with a shorter route to the same
// objective. If we were off the mesh, rejoin in the requested direction.
func (p *Planner) tryLowerRoute(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if !p.canStartDryLanding(s, cmd) || p.goalPoint == (quake.Vec3{}) || s.Ducked || len(s.Projectiles) > 0 {
		return cmd, false
	}
	first := p.World.Route[0]
	if first.Model != 0 || first.Kind != 2 && first.Kind != 5 && first.Kind != 7 || first.Position[2] > s.Self[2]+2 {
		return cmd, false
	}
	n := p.campaignDependencyNavigator(s)
	current, connected := n.Route(s.Self, p.goalPoint)
	if connected && (len(current) < 5 || p.goalPoint[2] > s.Self[2]-22) {
		return cmd, false
	}
	if !connected && (first.ToArea != 0 || first.Kind != 2 || n.ExactAreaFor(s.Self) > 0) {
		return cmd, false
	}
	var best quake.Vec3
	var bestMove quake.UserCmd
	bestScore := math.Inf(1)
	costs := make(map[int]int)
	for i := 0; i < 16; i++ {
		angle := float64(i) * math.Pi / 8
		dx, dy := math.Cos(angle), math.Sin(angle)
		if !connected && dx*(first.Position[0]-s.Self[0])+dy*(first.Position[1]-s.Self[1]) <= 0 {
			continue
		}
		for _, speed := range []float64{90, 145, 195, 245, 295} {
			move := worldMove(cmd, s, dx, dy, speed, true)
			contact, ok := p.firstDryContact(s, move, s.Self[2]-124)
			if !ok {
				continue
			}
			at := contact.Self
			drop := s.Self[2] - at[2]
			if drop < 24 || estimatedDropDamage(drop, s.SelfVelocity[2], s.Gravity) != 0 ||
				!p.staticCampaignFloor(at, false) || quake.Horizontal(s.Self, at) < 16 {
				continue
			}
			area := n.ExactAreaFor(at)
			if area <= 0 || area == n.ExactAreaFor(s.Self) {
				continue
			}
			count, seen := costs[area]
			if !seen {
				path, reached := n.Route(at, p.goalPoint)
				count = len(path)
				if !reached || connected && count+4 > len(current) {
					count = -1
				}
				costs[area] = count
			}
			if count < 0 {
				continue
			}
			// Prefer an efficient continuation, then a short approach to the
			// goal and a slow arrival. Keep ties in the original search order.
			score := float64(count)*64 + quake.Horizontal(at, p.goalPoint) + speed*.04
			if score < bestScore {
				best, bestMove, bestScore = at, move, score
			}
		}
	}
	if math.IsInf(bestScore, 1) {
		return cmd, false
	}
	plan := campaignDryLanding{level: s.Map, start: s.Frame, until: s.Frame + 10, area: n.ExactAreaFor(best), target: best}
	if _, ok := p.forecastLanding(s, bestMove, plan); !ok {
		return cmd, false
	}
	p.dryLanding = &plan
	p.recordDryLanding(best)
	p.World.Command.MoveSource = "campaign_lower_route"
	return bestMove, true
}
