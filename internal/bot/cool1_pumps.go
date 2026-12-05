package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

var (
	cool1PumpButton = quake.Vec3{-272, -1738, -451.875}
	cool1PumpGate   = quake.Vec3{-452, -1572, -719.875}
)

func (p *Planner) cool1PumpGoal(s quake.Snapshot) (quake.Vec3, string, bool) {
	for _, mover := range s.Movers {
		if !mover.SolidKnown {
			continue
		}
		switch mover.Model {
		case 29, 54:
			if mover.Origin != (quake.Vec3{}) {
				p.cool1Pumps[0] = true
			}
		case 20:
			if math.Abs(mover.Angles[2]) >= 170 {
				p.cool1Pumps[1] = true
			}
		case 55, 61, 62:
			if mover.Origin != (quake.Vec3{}) {
				p.cool1Pumps = [2]bool{true, true}
			}
		}
	}
	// The button can reach the lower pump gate, while the lift route
	// back to the button is unavailable from the gate's near side.
	if !p.cool1Pumps[0] {
		return cool1PumpButton, "start_cool1_pump", true
	}
	if !p.cool1Pumps[1] {
		return cool1PumpGate, "open_cool1_pump_gate", true
	}
	return quake.Vec3{}, "", false
}

func (p *Planner) cool1PumpMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	if s.Map != "cool1" || d == nil || p.World.Goal != "reach_level_exit" || !s.OnGround ||
		s.Health <= 0 || p.jump != nil || p.elevator != nil || !p.World.Geometry.MovementComplete() {
		return cmd, false
	}
	switch d.State {
	case "start_cool1_pump":
		x, y, z := s.Self[0], s.Self[1], s.Self[2]
		if x >= -1460 && x <= -1402 && y >= -830 && y < -570 && z >= -220 && z <= -190 {
			// Follow the middle of the inlet before aligning to the
			// AAS walk-off, which otherwise cuts across the pipe wall.
			target := quake.Vec3{x, -569, z}
			if y > -625 {
				target[0] = -1410
			}
			if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "cool1_pump_inlet", 125); ok {
				return move, true
			}
		}
		if quake.Horizontal(s.Self, cool1PumpButton) < 38 && math.Abs(s.Self[2]-cool1PumpButton[2]) < 3 {
			return p.campaignTouchButtonModel(s, cmd, 29, "cool1_pump_button", true)
		}
	case "open_cool1_pump_gate":
		if quake.Horizontal(s.Self, cool1PumpGate) < 55 && math.Abs(s.Self[2]-cool1PumpGate[2]) < 3 {
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, cool1PumpGate, "cool1_pump_gate", 120)
		}
	}
	return cmd, false
}
