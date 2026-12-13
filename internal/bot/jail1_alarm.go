package bot

import (
	"math"
	"q2coopbot/internal/quake"
)

// The crossing starts open. The one-shot alarm (brush 73, t33 -> t119)
// turns on three horizontal beams. The map has no second switch for t119.
// Only an observed matching beam arms this detour. The alarm survives a
// respawn in the same world, even outside the original visibility cluster.
func (p *Planner) observeJail1Alarm(s quake.Snapshot) {
	if s.Map != "jail1" || !p.Campaign || p.jail1Alarm || p.Nav == nil || p.World.Geometry == nil {
		return
	}
	for _, b := range s.Beams {
		if b.Frame != s.Frame || math.Abs(b.Origin[0]+608) > 1 || math.Abs(b.Origin[1]+952) > 1 || math.Abs(b.End[0]+608) > 1 || b.End[1] < -928 {
			continue
		}
		for _, e := range p.World.Geometry.Entities {
			if e.Class == "target_laser" && e.TargetName == "t119" && e.Damage >= 500 && quake.Distance(b.Origin, e.Origin) < 1 {
				p.blockJail1Alarm()
				return
			}
		}
	}
}

func (p *Planner) blockJail1Alarm() {
	// The AAS has separate entrance and exit reaches. Remove both sides
	// of the narrow barrier even when a short reach only touches its rim.
	n := *p.Nav
	n.Edges = make([][]quake.Edge, len(p.Nav.Edges))
	for i, out := range p.Nav.Edges {
		for _, e := range out {
			if jail1AlarmCrossing(e.Start, e.End, 24) {
				continue
			}
			n.Edges[i] = append(n.Edges[i], e)
		}
	}
	p.Nav = &n
	p.jail1Alarm = true
	p.routeKnown = false
	p.cornerDetour = nil
}

func jail1AlarmCrossing(from, to quake.Vec3, radius float64) bool {
	// An interval test also covers long movement steps whose endpoints
	// are outside the barrier. Account for the standing hull and all tiers.
	lo := quake.Vec3{-608 - radius, -952 - radius, -84}
	hi := quake.Vec3{-608 + radius, -776 + radius, 44}
	begin, end := 0., 1.
	for i := range from {
		delta := to[i] - from[i]
		if math.Abs(delta) < .0001 {
			if from[i] < lo[i] || from[i] > hi[i] {
				return false
			}
			continue
		}
		a, b := (lo[i]-from[i])/delta, (hi[i]-from[i])/delta
		begin = max(begin, min(a, b))
		end = min(end, max(a, b))
		if begin > end {
			return false
		}
	}
	return true
}

// Navigation may still take a local shortcut across nearby areas, or
// combat can replace a walk. Keep the final command on the observed side.
func (p *Planner) guardJail1Alarm(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	if !p.jail1Alarm || s.Map != "jail1" || s.Health <= 0 || !s.OnGround || math.Abs(s.Self[0]+608) > 90 || s.Self[1] < -1040 || s.Self[1] > -700 || s.Self[2] > 50 || s.Self[2] < -94 {
		return cmd
	}
	side := math.Copysign(1, s.Self[0]+608)
	probe := cmd
	probe.Msec = 100
	step := predictCombatGroundStep(s, probe)
	if step == nil || side*step.Displacement[0] >= 0 {
		return cmd
	}
	at := s.Self
	at[0] += step.Displacement[0] * 1.6
	at[1] += step.Displacement[1] * 1.6
	if !jail1AlarmCrossing(s.Self, at, 21) {
		return cmd
	}
	p.routeKnown = false
	p.World.Command.MoveSource = "jail1_alarm_brake"
	target := s.Self
	target[0] += side * 18
	if move, ok := p.checkedWallRecoveryCommand(s, probe, target); ok {
		move.Msec = cmd.Msec
		return move
	}
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, min(cmd.Up, 0)
	return cmd
}
