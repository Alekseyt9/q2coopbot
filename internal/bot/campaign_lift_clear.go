package bot

import (
	"math"
	"q2coopbot/internal/quake"
)

// A retreat off a rising car can leave the player trapped underneath
// after its doors close. Keep combat view and fire while on the observed
// floor, release immediately on dismount or arrival at the upper stop.
func (p *Planner) holdCampaignLift(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	ride, g := p.elevator, p.World.Geometry
	if !p.Campaign || ride == nil || ride.stage != "board" && ride.stage != "ride" ||
		p.World.Command.MoveSource != "policy" || s.Health <= 0 || s.Teammate != nil || !s.OnGround ||
		!s.PMStateKnown || s.PMType != 0 || cmd.Msec != 100 || !g.MovementComplete() {
		return cmd
	}
	var x, y float64
	switch {
	case s.Map == "bunk1" && ride.model == 62 && p.campaignDestination == "ware1":
		x, y = -1430, 1920
	case s.Map == "waste3" && ride.model == 39:
		x, y = 228, -2826
	default:
		return cmd
	}
	for _, m := range s.Movers {
		if m.Model != ride.model || !m.SolidKnown || m.Solid != 31 || m.Angles != (quake.Vec3{}) || m.Origin[2] >= -1 {
			continue
		}
		below := s.Self
		below[2] -= .5
		t := g.TracePlayerWithEntities(s.Self, below, s.Ducked, []quake.Mover{m}, nil)
		if !t.Valid || t.StartSolid || t.Fraction >= 1 || t.Normal[2] < .99 || p.staticCampaignFloor(s.Self, s.Ducked) {
			return cmd
		}
		target := quake.Vec3{x, y, s.Self[2]}
		dist := quake.Horizontal(target, s.Self)
		if dist > 95 {
			return cmd
		}
		move := cmd
		move.Forward, move.Side = 0, 0
		if dist > 5 {
			move = worldMove(cmd, s, x-s.Self[0], y-s.Self[1], math.Min(100, dist*7), true)
		}
		move.Up = -200
		next, why := g.ForecastDryMove(nil, s, move)
		if why != "" || next.SupportModel != ride.model || g.PlayerTouchesHazard(next.Position) {
			return cmd
		}
		floor := next.Position
		floor[2] -= .5
		if hit := g.TracePlayerWithEntities(next.Position, floor, true, []quake.Mover{m}, nil); !hit.Valid || hit.StartSolid || hit.Fraction >= 1 || hit.Normal[2] < .99 {
			return cmd
		}
		p.World.Command.MoveSource = "campaign_hold_lift"
		p.World.Command.MovePoint = &target
		p.World.Command.MoveLimitReason = ""
		return move
	}
	return cmd
}

// A static obstruction may split the floor beneath a raised platform.
// In particular, walking straight back to the boarding gate on ware2
// can drive the player against the central pillar. Find a supported
// direction that actually clears the shaft, then recheck on the next tick.
func (p *Planner) clearRaisedLift(s quake.Snapshot, cmd quake.UserCmd, ride *elevatorRide, box quake.BSPModel, m quake.Mover) (quake.UserCmd, bool) {
	g := p.World.Geometry
	if !p.Campaign || ride == nil || p.Nav == nil || !g.MovementComplete() || !s.OnGround || s.Ducked || s.Health <= 0 || s.Teammate != nil || p.jump != nil ||
		!(s.Map == "ware2" && ride.model == 93 || s.Map == "jail2" && ride.model == 41) ||
		m.Model != ride.model || !m.SolidKnown || m.Solid != 31 || m.Origin != (quake.Vec3{}) || math.Abs(s.Self[2]-ride.gate[2]) > 8 ||
		elevatorHullClear(s.Self, box, m.Origin) || campaignConfirmedThreat(s) || cmd.Buttons != 0 || g.PlayerTouchesHazard(s.Self) {
		return cmd, false
	}
	down := s.Self
	down[2] -= 2
	floor := g.TracePlayer(s.Self, down, false)
	if !floor.Valid || floor.StartSolid || floor.Fraction >= 1 || floor.Normal[2] < .7 {
		return cmd, false
	}
	heading := math.Atan2(ride.gate[1]-s.Self[1], ride.gate[0]-s.Self[0])
	var chosen quake.UserCmd
	var first quake.Vec3
	best := math.Inf(1)
	for i := 0; i < 16; i++ {
		a := heading + float64(i)*math.Pi/8
		dx, dy := math.Cos(a), math.Sin(a)
		move := worldMove(cmd, s, dx, dy, 110, false)
		move.Up = 0
		probe := move
		probe.Msec = 100
		step := predictCombatGroundStep(s, probe)
		if step == nil {
			continue
		}
		at := s.Self
		var point quake.Vec3
		v := step.Velocity
		for k := 1; k <= 15; k++ {
			v[2] = -80
			next, ok := p.supportedCampaignStep(at, v, false, s.Movers, s.CollisionBodies)
			if !ok || math.Abs(next[2]-s.Self[2]) > 8 || quake.Horizontal(at, next) < 4 {
				break
			}
			next, ok = g.SnapPlayerPosition(next, false, s.Movers, s.CollisionBodies)
			if !ok || g.PlayerTouchesHazard(next) {
				break
			}
			if _, reason := g.DoorMoveBlockStep(s.Movers, at, next[0]-at[0], next[1]-at[1], quake.Horizontal(at, next)); reason != "" {
				break
			}
			if k == 1 {
				point = next
			}
			v = quake.Vec3{dx * 110, dy * 110, -80}
			at = next
			if !elevatorHullClear(at, box, m.Origin) {
				continue
			}
			score := quake.Horizontal(at, ride.gate) + float64(k)*4
			if score < best && quake.Horizontal(at, ride.gate) < quake.Horizontal(s.Self, ride.gate) && p.Nav.AreaFor(at) > 0 {
				best, chosen, first = score, move, point
			}
			break
		}
	}
	if math.IsInf(best, 1) {
		return cmd, false
	}
	p.World.Command.MoveSource = "clear_raised_lift"
	p.World.Command.MovePoint = &first
	return chosen, true
}
