package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

var fact2MachinerySwitch = quake.Vec3{-288, -28, -151.875}
var fact1PowerExitStand = quake.Vec3{2080, -288, -223.875}

func (p *Planner) fact2MachineryGoal(s quake.Snapshot) (quake.Vec3, bool) {
	for _, mover := range s.Movers {
		if mover.Model == 70 && mover.SolidKnown && math.Abs(mover.Origin[1]) > 1 {
			// This switch stays pressed and sets the flag consumed on
			// re-entering the Receiving Area from the Processing Plant.
			p.fact2MachineryStopped = true
			break
		}
	}
	return fact2MachinerySwitch, !p.fact2MachineryStopped
}

func (p *Planner) factoryExitButtonMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	if d == nil || p.World.Geometry == nil || p.World.Goal != "reach_level_exit" || !s.OnGround ||
		s.Health <= 0 || p.jump != nil || p.elevator != nil {
		return cmd, false
	}
	switch {
	case s.Map == "fact2" && d.State == "stop_fact2_machinery":
		if quake.Horizontal(s.Self, fact2MachinerySwitch) <= 24 && math.Abs(s.Self[2]-fact2MachinerySwitch[2]) <= 4 {
			return p.campaignTouchButtonModel(s, cmd, 70, "fact2_machinery_switch", false)
		}
	case s.Map == "fact1" && d.State == "approach_fact1_power_exit":
		if quake.Horizontal(s.Self, fact1PowerExitStand) <= 32 && math.Abs(s.Self[2]-fact1PowerExitStand[2]) <= 4 {
			if move, ok := p.campaignTouchButtonModel(s, cmd, 85, "fact1_power_exit_button", true); ok {
				return move, true
			}
			// A low bevel separates the AAS landing from the console.
			// The native step check can traverse it with support.
			contact := quake.Vec3{2096, -288, -221.875}
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, contact, "fact1_power_exit_step", 80)
		}
	}
	return cmd, false
}
