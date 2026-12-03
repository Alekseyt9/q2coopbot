package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

// The entrance button raises the entry platform into the base1 return
// trigger. Brake before touching it when the campaign is headed forward.
func (p *Planner) avoidBase2ReturnButton(cmd quake.UserCmd) (quake.UserCmd, bool) {
	w := p.World
	s := w.Snapshot
	if s.Map != "base2" || p.campaignDestination != "base3" || w.Campaign == nil ||
		s.Teammate != nil || s.Health <= 0 ||
		p.jump != nil || p.elevator != nil || !w.Geometry.MovementComplete() {
		return cmd, false
	}
	button, action, ok := w.Geometry.ButtonForDoor(44)
	if !ok || action != "touch" || button.Model != 41 {
		return cmd, false
	}
	bounds, ok := w.Geometry.TouchBounds(button)
	if !ok || s.Self[0] < bounds.Min[0]-128 ||
		s.Self[1] < bounds.Min[1]-52 || s.Self[1] > bounds.Max[1]+52 ||
		s.Self[2]+32 < bounds.Min[2] || s.Self[2]-24 > bounds.Max[2] {
		return cmd, false
	}
	if !s.OnGround {
		below := s.Self
		below[2] -= 0.5
		support := w.Geometry.TracePlayerWithMovers(s.Self, below, s.Ducked, s.Movers)
		if !support.Valid || support.StartSolid || support.Fraction >= 1 || support.Normal[2] < .7 {
			return cmd, false
		}
		s.OnGround = true
	}
	step := predictCombatGroundStep(s, cmd)
	if step == nil {
		return cmd, false
	}
	// Reserve room for momentum remaining after the proposed command.
	projected := step.Displacement
	if speed := math.Hypot(step.Velocity[0], step.Velocity[1]); speed > 1 {
		next := s
		next.SelfVelocity = step.Velocity
		neutral := cmd
		neutral.Forward, neutral.Side = 0, 0
		if coast := predictCombatGroundStep(next, neutral); coast != nil {
			projected[0] += step.Velocity[0] / speed * coast.NeutralStopDistance
			projected[1] += step.Velocity[1] / speed * coast.NeutralStopDistance
		}
	}
	// A replan just west of the entry platform can aim back through its
	// first waypoints. Keep moving away while still in the button lane.
	towardEntrance := s.Self[0] >= bounds.Min[0]-124 && projected[0] > 0 &&
		s.Self[1] >= bounds.Min[1]-16 && s.Self[1] <= bounds.Max[1]+16
	if !towardEntrance && !approachesBase2ReturnButton(s.Self, projected, bounds) {
		return cmd, false
	}
	for _, lateral := range [...]float64{0, -0.5, 0.5} {
		move := worldMove(cmd, s, -1, lateral, 200, true)
		move.Up = min(move.Up, 0)
		safeStep := predictCombatGroundStep(s, move)
		if safeStep == nil || safeStep.Displacement[0] >= -2 {
			continue
		}
		dx, dy := safeStep.Displacement[0], safeStep.Displacement[1]
		to := quake.Vec3{s.Self[0] + dx, s.Self[1] + dy, s.Self[2]}
		trace := w.Geometry.TracePlayerWithEntities(s.Self, to, move.Up < 0, s.Movers, s.CollisionBodies)
		if trace.Valid && !trace.StartSolid && trace.Fraction == 1 &&
			w.Geometry.GroundMoveHazardStep(p.Nav, s.Self, dx, dy, math.Hypot(dx, dy)) == "" &&
			!w.Geometry.LaserMoveHazard(s.Self, to) && !w.Geometry.PlayerTouchesHazard(to) {
			return move, true
		}
	}
	return cmd, false
}

func approachesBase2ReturnButton(from, displacement quake.Vec3, bounds quake.BSPModel) bool {
	if displacement[0] <= 0 || from[0]+displacement[0] < bounds.Min[0]-20 {
		return false
	}
	toY := from[1] + displacement[1]
	return max(from[1], toY) >= bounds.Min[1]-20 && min(from[1], toY) <= bounds.Max[1]+20
}
