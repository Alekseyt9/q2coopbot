package bot

import (
	"math"
	"q2coopbot/internal/quake"
)

// A walk-off into a canal has no dry floor at the destination waypoint.
// Verify the descent into ordinary deep water and an onward swim reach.
// The simulation stops at the water surface. Swimming uses live observations.
func (p *Planner) tryWaterEntry(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	r, g := p.World.Route, p.World.Geometry
	if !p.canForecastWalk(s, cmd) || cmd.Forward != 0 || cmd.Side != 0 || s.Ducked || quake.Distance(s.SelfVelocity, quake.Vec3{}) > 5 ||
		len(r) < 3 || r[0].Kind != 7 || r[1].Kind != 7 || r[0].ToArea <= 0 || r[1].ToArea != r[0].ToArea || r[2].Kind != 8 ||
		math.Abs(r[0].Position[2]-s.Self[2]) > 8 || quake.Horizontal(s.Self, r[0].Position) > 24 || s.Self[2]-r[1].Position[2] < 48 {
		return cmd, false
	}
	water := func(v quake.Vec3) bool {
		c, ok := g.StaticPointContents(v)
		return ok && c&(1|8|16|32) == 32
	}
	if !water(r[1].Position) {
		return cmd, false
	}
	nav := p.campaignDependencyNavigator(s)
	connected := nav.ReachableStarts(p.goalPoint)
	angle := math.Atan2(r[1].Position[1]-r[0].Position[1], r[1].Position[0]-r[0].Position[0])
	if quake.Horizontal(r[0].Position, r[1].Position) < .5 {
		angle = math.Atan2(r[0].Position[1]-s.Self[1], r[0].Position[0]-s.Self[0])
	}
	for _, speed := range []float64{125, 90, 75, 155, 190, 230} {
		move := worldMove(cmd, s, math.Cos(angle), math.Sin(angle), speed, true)
		at := s
		for i := 0; i < 12; i++ {
			action := move
			if i > 0 {
				action.Forward, action.Side = 0, 0
			}
			next, reason := g.ForecastDryStep(at, action)
			if reason != "" || next.OnGround || g.PlayerTouchesHazard(next.Self) || g.LaserMoveHazard(at.Self, next.Self) {
				break
			}
			foot := next.Self
			foot[2] -= 23
			if !water(foot) {
				at = next
				continue
			}
			// Demand a fully submerged, hull-clear 96-unit column of water.
			sink := foot
			clear := true
			for depth := 0; depth <= 96; depth += 12 {
				sink[2] = foot[2] - float64(depth)
				if !water(sink) || g.PlayerTouchesHazard(sink) {
					clear = false
					break
				}
			}
			if !clear {
				break
			}
			tr := g.TracePlayerWithEntities(next.Self, sink, false, s.Movers, s.CollisionBodies)
			if !tr.Valid || tr.StartSolid || tr.Fraction < 1 || g.LaserMoveHazard(next.Self, sink) {
				break
			}
			area := nav.ExactAreaFor(sink)
			if area <= 0 || area >= len(connected) || !connected[area] || (area != r[1].ToArea && area != r[2].ToArea) {
				break
			}
			p.World.Command.MoveSource = "campaign_enter_water"
			p.World.Command.MoveLimitReason = ""
			p.World.Command.LimitReason = ""
			p.World.Command.MovePoint = &sink
			p.routeKnown = false
			return move, true
		}
	}
	return cmd, false
}
