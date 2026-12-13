package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

// A combat step can finish underneath a platform, on a lip or on the
// disconnected edge of an AAS area. Look for an actual walk back to a
// connected area, including steps and low ceilings. Execute one command,
// then validate the new observations before moving any farther.
func (p *Planner) rejoinCampaignWalk(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g := p.World.Geometry
	if !p.Campaign || p.Nav == nil || !g.MovementComplete() || !s.OnGround || s.Health <= 0 ||
		s.Teammate != nil || p.jump != nil || p.elevator != nil || p.button != nil || p.bridgeLink != nil ||
		p.World.Navigation != "unreachable" || len(p.World.Route) != 0 ||
		cmd.Msec != 100 || cmd.Up != 0 || cmd.Forward != 0 || cmd.Side != 0 || cmd.Buttons != 0 ||
		math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1]) > 25 || g.PlayerTouchesHazard(s.Self) {
		return cmd, false
	}
	nav := p.campaignDependencyNavigator(s)
	reachable := nav.ReachableStarts(p.goalPoint)
	connected := func(pt quake.Vec3) bool {
		a := nav.ExactAreaFor(pt)
		return a > 0 && a < len(reachable) && reachable[a]
	}
	if len(reachable) == 0 || connected(s.Self) {
		return cmd, false
	}
	heading := math.Atan2(p.goalPoint[1]-s.Self[1], p.goalPoint[0]-s.Self[0])
	best := math.Inf(1)
	var chosen quake.UserCmd
	var first quake.Vec3
	for i := 0; i < 16; i++ {
		angle := heading + float64(i)*math.Pi/8
		move := worldMove(cmd, s, math.Cos(angle), math.Sin(angle), 95, true)
		if s.Ducked {
			move.Up = -200
		}
		pred := predictCombatGroundStep(s, move)
		if pred == nil {
			continue
		}
		v := pred.Velocity
		v[2] = -80
		at := s.Self
		var start quake.Vec3
		for step := 1; step <= 10; step++ {
			if float64(step)*12 >= best {
				break
			}
			next, ok := p.supportedCampaignStep(at, v, s.Ducked, s.Movers, s.CollisionBodies)
			if !ok {
				break
			}
			next, ok = g.SnapPlayerPosition(next, s.Ducked, s.Movers, s.CollisionBodies)
			if !ok || math.Abs(next[2]-at[2]) > 18.25 || quake.Horizontal(next, at) < 3 || g.PlayerTouchesHazard(next) {
				break
			}
			if _, block := g.DoorMoveBlockStep(s.Movers, at, next[0]-at[0], next[1]-at[1], quake.Horizontal(at, next)); block != "" {
				break
			}
			if step == 1 {
				start = next
			}
			if connected(next) {
				// Prefer a short crossing and make progress toward the goal among
				// equally short alternatives. The AAS may turn immediately afterward.
				cost := float64(step)*12 + quake.Horizontal(next, p.goalPoint)*.22
				if cost < best {
					best, chosen, first = cost, move, start
				}
				break
			}
			at = next
		}
	}
	if math.IsInf(best, 1) {
		return cmd, false
	}
	p.routeKnown = false
	p.cornerDetour = nil
	p.World.Command.MoveSource = "campaign_rejoin_walk"
	p.World.Command.MoveLimitReason = ""
	p.World.Command.LimitReason = ""
	p.World.Command.MovePoint = &first
	return chosen, true
}
