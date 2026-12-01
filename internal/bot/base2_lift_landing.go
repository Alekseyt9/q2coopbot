package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

// Model 50 rises to the east landing. A generic ground trace can miss its
// moving support, especially after a combat or health goal replaces the ride.
func (p *Planner) leaveBase2Lift(cmd quake.UserCmd) (quake.UserCmd, bool) {
	w := p.World
	s := w.Snapshot
	if s.Map != "base2" || p.campaignDestination != "base3" || w.Campaign == nil ||
		s.Teammate != nil || s.Health <= 0 || !s.OnGround || math.Abs(s.SelfVelocity[2]) > 1 ||
		(w.Goal != "reach_level_exit" && w.Goal != "recover_health") ||
		p.jump != nil || p.button != nil || !w.Geometry.MovementComplete() {
		return cmd, false
	}
	g := w.Geometry
	model, ok := g.Model(50)
	if !ok || s.Self[0] < model.Min[0] || s.Self[0] >= model.Max[0]+16 ||
		s.Self[1] < model.Min[1]+24 || s.Self[1] > model.Max[1]-24 {
		return cmd, false
	}
	var platform *quake.Mover
	for i := range s.Movers {
		if s.Movers[i].Model == 50 && s.Movers[i].Origin == model.Origin {
			platform = &s.Movers[i]
			break
		}
	}
	if platform == nil {
		return cmd, false
	}
	deck := s.Self
	deck[0] = min(deck[0], model.Max[0]-1)
	if _, ok := g.MoverFooting(*platform, deck, .5); !ok {
		return cmd, false
	}
	dx := model.Max[0] + 44 - s.Self[0]
	move := worldMove(cmd, s, dx, 0, 180, true)
	move.Up = 0
	step := predictCombatGroundStep(s, move)
	if step == nil || step.Displacement[0] < 2 {
		return cmd, false
	}
	to := s.Self
	to[0] += step.Displacement[0]
	to[1] += step.Displacement[1]
	trace := g.TracePlayerWithEntities(s.Self, to, false, s.Movers, s.CollisionBodies)
	if !trace.Valid || trace.StartSolid || trace.Fraction < 1 ||
		!p.elevatorBypassClear(s, *platform, s.Self, to) ||
		g.LaserMoveHazard(s.Self, to) || g.PlayerTouchesHazard(to) {
		return cmd, false
	}
	if elevatorHullClear(to, model, platform.Origin) {
		// Refresh on the next observed frame, from wherever the engine lands.
		p.routeKnown = false
	}
	return move, true
}
