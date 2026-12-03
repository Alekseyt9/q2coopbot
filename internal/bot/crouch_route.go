package bot

import (
	"math"
	"q2coopbot/internal/quake"
)

// directCrouchRoute is a bounded, fully checked local connection to a visible
// teammate. It supplies low passages missing from the standing AAS graph.
func (p *Planner) directCrouchRoute(s quake.Snapshot, goal quake.Vec3) ([]quake.Waypoint, bool) {
	g := p.World.Geometry
	distance := quake.Horizontal(s.Self, goal)
	if p.World.Goal != "follow_teammate" || s.Teammate == nil || !s.OnGround ||
		!g.HasCollision() || distance < 80 || distance > 256 || math.Abs(goal[2]-s.Self[2]) > 1 ||
		g.PlayerMoveClear(s.Self, goal) {
		return nil, false
	}
	dx, dy := (goal[0]-s.Self[0])/distance, (goal[1]-s.Self[1])/distance
	for at := 0.0; at < distance; at += 16 {
		origin := quake.Vec3{s.Self[0] + dx*at, s.Self[1] + dy*at, s.Self[2]}
		step := math.Min(16, distance-at)
		if !g.CrouchStepClear(origin, dx, dy, step) {
			return nil, false
		}
		if _, reason := g.DoorMoveBlockStep(s.Movers, origin, dx, dy, step); reason != "" {
			return nil, false
		}
	}
	return []quake.Waypoint{{Position: goal, Kind: 2}}, true
}

func (p *Planner) jail1StepOverEntryDoor(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "jail1" || s.Teammate != nil || p.campaignDestination != "jail2" ||
		p.World.Geometry == nil || !s.OnGround || s.Health <= 0 ||
		x < -403 || x > -319 || y < -3192 || y > -3111 || z < 87 || z > 96 {
		return cmd, false
	}
	// Once on the sill, finish the crossing even if combat or healing
	// takes over. The route back into the corridor can be decided on level ground.
	if z < 92 && (p.World.Goal != "reach_level_exit" || campaignConfirmedThreat(s)) {
		return cmd, false
	}
	for _, mover := range s.Movers {
		if mover.Model != 50 || mover.Origin != (quake.Vec3{0, 0, -122}) {
			continue
		}
		// The lowered door leaves a sill. A standing step clips the
		// ceiling, but the crouched hull can step onto it and cross.
		dx, dy := 0.0, 1.0
		if z < 92 && x > -340 && y < -3148 {
			// Align clear of the east frame before trying the step.
			dx, dy = -1, 0
		}
		move := worldMove(cmd, s, dx, dy, 100, true)
		move.Up = -400
		probe := move
		probe.Msec = 100
		if !p.ware1GroundMoveClear(s, probe, s.Movers) && !p.ware1StepUpClear(s, probe) {
			break
		}
		p.World.Command.MoveSource = "jail1_entry_door_step"
		return move, true
	}
	return cmd, false
}
