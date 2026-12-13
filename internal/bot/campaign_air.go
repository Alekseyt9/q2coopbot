package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

// Keep a short breathing subgoal while travelling underwater. Recheck
// the horizontal connector and the entire ascent on every observation.
type campaignAirRecovery struct {
	since, last int
	opening     quake.Vec3
}

func (p *Planner) campaignAirColumn(s quake.Snapshot, at quake.Vec3) (quake.Vec3, bool) {
	g := p.World.Geometry
	at[2] = s.Self[2]
	if at != s.Self {
		tr := g.TracePlayerWithEntities(s.Self, at, false, s.Movers, s.CollisionBodies)
		if !tr.Valid || tr.StartSolid || tr.Fraction < 1 || g.LaserMoveHazard(s.Self, at) {
			return quake.Vec3{}, false
		}
	}
	head := at
	head[2] += 22
	for i := 0; i <= 224; i += 8 {
		contents, ok := g.StaticPointContents(head)
		if !ok || contents&25 != 0 {
			break
		}
		if contents&32 == 0 {
			above := at
			above[2] += float64(i) + 4
			tr := g.TracePlayerWithEntities(at, above, false, s.Movers, s.CollisionBodies)
			if !tr.Valid || tr.StartSolid || tr.Fraction < 1 || g.PlayerTouchesHazard(above) || g.LaserMoveHazard(at, above) {
				break
			}
			return above, true
		}
		head[2] += 8
	}
	return quake.Vec3{}, false
}

func (p *Planner) nearestAirOpening(s quake.Snapshot) (quake.Vec3, bool) {
	if up, ok := p.campaignAirColumn(s, s.Self); ok {
		return up, true
	}
	v := p.airRecovery
	if v.opening != (quake.Vec3{}) && quake.Horizontal(v.opening, s.Self) < 145 {
		if up, ok := p.campaignAirColumn(s, v.opening); ok {
			return up, true
		}
	}
	// Give the swim route a chance to clear a lintel first. In open
	// water the straight ascent above wins regardless of aim and pitch.
	if s.Frame-v.since < 62 {
		return quake.Vec3{}, false
	}
	target := p.goalPoint
	for _, w := range p.World.Route {
		if quake.Horizontal(w.Position, s.Self) > 32 {
			target = w.Position
			break
		}
	}
	heading := math.Atan2(target[1]-s.Self[1], target[0]-s.Self[0])
	for _, dist := range []float64{24, 48, 80, 124} {
		for _, offset := range []float64{0, -1, 1, -2, 2, -3, 3, 4} {
			a := heading + offset*math.Pi/4
			t := quake.Vec3{s.Self[0] + math.Cos(a)*dist, s.Self[1] + math.Sin(a)*dist, s.Self[2]}
			if up, ok := p.campaignAirColumn(s, t); ok {
				return up, true
			}
		}
	}
	return quake.Vec3{}, false
}

func (p *Planner) campaignBreathe(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	w := &p.airRecovery
	g := p.World.Geometry
	// Strike has a long river with intermittent overhead cover. Other
	// water passages retain their own door and air-pocket controllers.
	if !p.Campaign || s.Map != "strike" || s.Teammate != nil || s.Health <= 0 || s.PMType != 0 ||
		!s.PMStateKnown || cmd.Msec != 100 || !g.MovementComplete() {
		*w = campaignAirRecovery{}
		return cmd
	}
	cmd = p.campaignRiverMove(s, cmd)
	contents, ok := g.StaticPointContents(s.EyePoint())
	if !ok || contents&56 != 32 {
		*w = campaignAirRecovery{}
		return cmd
	}
	if w.since == 0 || s.Frame < w.last || s.Frame-w.last > 10 {
		*w = campaignAirRecovery{since: s.Frame}
	}
	w.last = s.Frame
	if s.Frame-w.since < 45 {
		return cmd
	}
	up, ok := p.nearestAirOpening(s)
	if !ok {
		w.opening = quake.Vec3{}
		return cmd
	}
	w.opening = up
	move := cmd
	if up[0] == s.Self[0] && up[1] == s.Self[1] {
		move.Forward, move.Side, move.Up = 0, 0, 320
	} else {
		delta := quake.Vec3{up[0] - s.Self[0], up[1] - s.Self[1], 0}
		if move, ok = swimToward(s, cmd, delta, min(270/quake.Horizontal(s.Self, up), 9)); !ok {
			return cmd
		}
	}
	p.World.Command.MoveSource = "campaign_surface"
	p.World.Command.MovePoint = &up
	p.World.Command.MoveLimitReason = ""
	p.World.Command.LimitReason = ""
	p.routeKnown = false
	return move
}

// Underwater the land controller can veto every strafe as an unsupported
// step. Keep its view and actions while following the furthest reachable
// point along the next stretch of the swim route. The river bottom also
// contains AAS walk edges, so check the contents at the actual depth.
func (p *Planner) campaignRiverMove(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	g := p.World.Geometry
	last := p.shoreExit
	p.shoreExit = nil
	if p.Nav == nil || p.World.Campaign == nil ||
		(p.World.Campaign.State != "collect_airstrike_marker" && p.World.Campaign.State != "place_airstrike_marker" && p.World.Campaign.State != "press_strike_exit") ||
		p.World.Goal != "reach_level_exit" || p.goalPoint == (quake.Vec3{}) || p.elevator != nil || p.jump != nil {
		return cmd
	}
	if last != nil && last.frame == s.Frame && last.goal == p.goalPoint && quake.Distance(last.expected, s.Self) <= 3 &&
		s.PMTime == 0 && s.PMFlags&56 == 0 && !s.Ducked {
		if move, ok := p.checkShoreExit(s, cmd, *last); ok {
			return move
		}
	}
	contents, known := g.StaticPointContents(s.Self)
	foot := s.Self
	foot[2] -= 23
	if c, ok := g.StaticPointContents(foot); !known || !ok || c&57 != 32 || contents&25 != 0 {
		return cmd
	}
	path, ok := p.Nav.Route(s.Self, p.goalPoint)
	if !ok || len(path) == 0 {
		// In the bend the walk areas follow the river bed. A swimmer
		// above them may be outside the navigation graph. Anchor only
		// the route lookup to the bed. The actual swim still has to
		// clear the entire hull from its observed position.
		down := s.Self
		down[2] -= 256
		floor := g.TracePlayerWithEntities(s.Self, down, false, s.Movers, nil)
		if !floor.Valid || floor.StartSolid || floor.Fraction == 1 || floor.Normal[2] < .7 {
			return cmd
		}
		at := floor.End
		at[2] += .125
		if c, valid := g.StaticPointContents(at); !valid || c&57 != 32 || p.Nav.ExactAreaFor(at) < 1 {
			return cmd
		}
		path, ok = p.Nav.Route(at, p.goalPoint)
		if !ok || len(path) == 0 {
			return cmd
		}
	}
	if move, ok := p.campaignShoreMove(s, cmd, path); ok {
		return move
	}
	if contents&56 != 32 {
		return cmd
	}
	n := 0
	for _, w := range path[:min(24, len(path))] {
		if w.Kind != 2 && w.Kind != 8 && w.Kind != 7 || quake.Horizontal(w.Position, s.Self) > 850 {
			break
		}
		n++
	}
	canSwim := func(from, to quake.Vec3) bool {
		foot := to
		foot[2] -= 22
		if c, ok := g.StaticPointContents(foot); !ok || c&57 != 32 || g.PlayerTouchesHazard(to) {
			return false
		}
		tr := g.TracePlayerWithEntities(from, to, false, s.Movers, s.CollisionBodies)
		return tr.Valid && !tr.StartSolid && tr.Fraction == 1 && !g.LaserMoveHazard(from, to)
	}
	aim := func(end quake.Vec3) (quake.UserCmd, bool) {
		dist := quake.Distance(s.Self, end)
		if dist < 18 {
			return cmd, false
		}
		delta := quake.Vec3{end[0] - s.Self[0], end[1] - s.Self[1], end[2] - s.Self[2]}
		for _, speed := range []float64{330, 220, 140, 75} {
			if move, ok := swimToward(s, cmd, delta, min(speed/dist, 10)); ok {
				p.World.Command.MoveSource = "campaign_swim_route"
				p.World.Command.MovePoint = &end
				p.World.Command.MoveLimitReason = ""
				p.World.Command.LimitReason = ""
				return move, true
			}
		}
		return cmd, false
	}
	for i := n - 1; i >= 0; i-- {
		at := path[i].Position
		// Adjacent sides of a portal may differ by only a few units.
		// At an inside corner just one side can clear the player hull.
		if i > 0 && at == path[i-1].Position {
			continue
		}
		for _, lift := range []float64{28, 8, 56, 94} {
			end := at
			end[2] += lift
			if canSwim(s.Self, end) {
				if move, ok := aim(end); ok {
					return move
				}
			}
		}
	}
	// A corner can hide every downstream waypoint from the swimmer
	// even though the path along the bed is connected. Only deviate
	// when both legs are clear and the first one makes progress.
	for i := n - 1; i >= 0; i-- {
		end := path[i].Position
		if i > 0 && end == path[i-1].Position {
			continue
		}
		end[2] += 28
		d := quake.Horizontal(end, s.Self)
		if d < 90 || d > 465 {
			continue
		}
		heading := math.Atan2(end[1]-s.Self[1], end[0]-s.Self[0])
		for _, offset := range []float64{1, -1, 2, -2, 3, -3} {
			a := heading + offset*math.Pi/8
			for _, dist := range []float64{196, 128, 64} {
				if dist > d {
					continue
				}
				mid := quake.Vec3{s.Self[0] + math.Cos(a)*dist, s.Self[1] + math.Sin(a)*dist, s.Self[2]}
				if quake.Horizontal(mid, end) > d-30 || !canSwim(s.Self, mid) || !canSwim(mid, end) {
					continue
				}
				if move, ok := aim(mid); ok {
					return move
				}
			}
		}
	}
	return cmd
}
