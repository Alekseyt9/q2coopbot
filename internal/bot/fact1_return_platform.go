package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

const fact1ReturnPlatformJump = "fact1_return_platform_jump"

func (p *Planner) fact1ReturnPlatformMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if p.jump != nil {
		if p.jump.factoryCrossing == fact1ReturnPlatformJump {
			return p.factoryCrossingCommand(s, cmd)
		}
		return cmd, false
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if x < 710 || x > 1003 || y < -1055 || y > -655 || !s.OnGround || s.Ducked || p.elevator != nil {
		return cmd, false
	}
	g := p.World.Geometry
	var south, north *quake.Mover
	for i := range s.Movers {
		mover := &s.Movers[i]
		if mover.SolidKnown && mover.Solid == 31 {
			switch mover.Model {
			case 53:
				south = mover
			case 54:
				north = mover
			}
		}
	}
	switch {
	case north != nil && factoryMoverFooting(g, *north, s.Self):
		m, ok := g.Model(north.Model)
		if ok && m.Min[1]+north.Origin[1] >= -760 {
			landing := quake.Vec3{x, -644, 24.125}
			if fact2StaticFooting(g, s, landing) {
				if move, ok := p.fact1StartReturnPlatformJump(s, cmd, landing); ok {
					return move, true
				}
			}
		}
	case south != nil && factoryMoverFooting(g, *south, s.Self):
		m, ok := g.Model(south.Model)
		if !ok {
			return cmd, false
		}
		if north != nil && m.Min[1]+south.Origin[1] >= -953 {
			if landing, ok := p.fact1ReturnTransferLanding(s, *north); ok {
				if move, ok := p.fact1StartReturnPlatformJump(s, cmd, landing); ok {
					return move, true
				}
			}
		}
		if m.Min[1]+south.Origin[1] >= -963 {
			// Shift only along the deck's length. The train carries the
			// player sideways when it turns, including across stale frames.
			front := quake.Vec3{x, m.Min[1] + south.Origin[1] + 55, z}
			if front[1]-y > 5 {
				if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, front, "fact1_return_platform_position", 110); ok {
					move.Msec = 25
					return move, true
				}
			}
		}
	case math.Abs(z-24.125) < 3 && y <= -1000 && p.World.Goal == "reach_level_exit":
		target, source := quake.Vec3{896, -1015, 24.125}, "fact1_return_platform_align"
		if south != nil {
			if m, ok := g.Model(south.Model); ok {
				centerX := (m.Min[0]+m.Max[0])/2 + south.Origin[0]
				minY := m.Min[1] + south.Origin[1]
				if math.Abs(centerX-x) < 24 && minY <= -995 && minY+64 >= -980 {
					target, source = quake.Vec3{centerX, -982, 17.125}, "fact1_return_platform_board"
				}
			}
		}
		if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, source, 155); ok {
			return move, true
		}
	default:
		return cmd, false
	}
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	p.World.Command.MoveSource = "fact1_return_platform_wait"
	return cmd, true
}

func (p *Planner) fact1ReturnTransferLanding(s quake.Snapshot, north quake.Mover) (quake.Vec3, bool) {
	g := p.World.Geometry
	m, ok := g.Model(north.Model)
	if !ok {
		return quake.Vec3{}, false
	}
	for _, previous := range p.doorPrevious.Movers {
		if previous.Model != north.Model || p.doorPrevious.Map != s.Map || p.doorPrevious.Frame+1 != s.Frame {
			continue
		}
		// Native train path corners limit motion to this rectangle. Project
		// the observed direction over the jump, retaining margin at a turn.
		future := north
		future.Origin[0] = max(-87, min(129, north.Origin[0]+6*(north.Origin[0]-previous.Origin[0])))
		future.Origin[1] = max(-79, min(1, north.Origin[1]+6*(north.Origin[1]-previous.Origin[1])))
		landingX := max(m.Min[0]+future.Origin[0]+12, min(s.Self[0], m.Max[0]+future.Origin[0]-12))
		landing := quake.Vec3{landingX, m.Min[1] + future.Origin[1] + 7, m.Max[2] + future.Origin[2] + 24.125}
		return landing, factoryMoverFooting(g, future, landing)
	}
	return quake.Vec3{}, false
}

func (p *Planner) fact1StartReturnPlatformJump(s quake.Snapshot, cmd quake.UserCmd, landing quake.Vec3) (quake.UserCmd, bool) {
	distance := quake.Horizontal(s.Self, landing)
	maxDistance := 102 + .5*max(0, min(100, s.SelfVelocity[1]))
	if distance < 30 || distance > maxDistance || landing[1]-s.Self[1] < 30 ||
		math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1]) > 123 ||
		!campaignJumpArcClear(p.World.Geometry, s, s.Self, landing, 230) {
		return cmd, false
	}
	p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, phase: 2,
		speed: 180, motionMsec: 100, steerVelocity: true, factoryCrossing: fact1ReturnPlatformJump}
	return p.factoryCrossingCommand(s, cmd)
}
