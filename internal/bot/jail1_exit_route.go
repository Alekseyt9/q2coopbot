package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

var jail1GateLiftLanding = quake.Vec3{-2680, -704, 432.125}
var jail1GateGalleryRejoin = quake.Vec3{-2694, -696, 424.125}
var jail1GateButtonStand = quake.Vec3{-2652, -665, 428.125}
var jail1GateLiftReturn = quake.Vec3{-2816, -768, 436.125}
var jail1ExitButtonStand = quake.Vec3{-2144, 414, 56.125}

type jail1GateProgress struct {
	required, activated, liftMissed bool
}

func (p *Planner) jail1ExitGoal(s quake.Snapshot, d *CampaignDecision) (quake.Vec3, bool) {
	if s.Teammate != nil || s.Health <= 0 || p.Nav == nil || !p.World.Geometry.MovementComplete() {
		return quake.Vec3{}, false
	}
	progress := &p.jail1Gate
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	atGate := x >= -2320 && x <= -1980 && y >= 40 && y < 128
	nearLift := x >= -2970 && x <= -2635 && y >= -863 && y <= -600 && z >= 38 && z <= 60
	for _, mover := range s.Movers {
		switch mover.Model {
		case 8:
			if mover.Origin[2] >= 180 {
				progress.activated = true
			} else if mover.Origin == (quake.Vec3{}) && (atGate || nearLift) {
				progress.required = true
			}
		case 2:
			if mover.Origin[2] < -1 || mover.Frame == 1 {
				progress.activated = true
			} else if s.Self[2] >= 415 && quake.Horizontal(s.Self, jail1GateButtonStand) < 160 {
				progress.required = true
			}
		case 61:
			if progress.activated && mover.Origin == (quake.Vec3{}) &&
				s.Self[0] >= -2304 && s.Self[0] <= -1980 && s.Self[1] >= 180 {
				d.State = "press_jail1_exit_button"
				return jail1ExitButtonStand, true
			}
		}
	}
	if !progress.activated {
		if !progress.required {
			return quake.Vec3{}, false
		}
		if s.Self[2] >= 415 && quake.Horizontal(s.Self, jail1GateLiftLanding) < 160 && p.elevator == nil {
			d.State = "press_jail1_gate_button"
			return jail1GateButtonStand, true
		}
		if _, ok := p.Nav.Route(s.Self, jail1GateLiftLanding); ok || p.elevator != nil && p.elevator.model == 64 {
			d.State = "ride_jail1_gate_lift"
			return jail1GateLiftLanding, true
		}
		return quake.Vec3{}, false
	}
	if progress.required && s.Self[2] > 65 && quake.Horizontal(s.Self, jail1GateLiftReturn) < 240 {
		for _, mover := range s.Movers {
			if mover.Model == 64 && mover.Origin[2] <= -382 && s.OnGround && s.Self[2] >= 415 {
				progress.liftMissed = true
			}
		}
		if progress.liftMissed {
			if d.Exit != nil {
				if _, ok := p.Nav.Route(s.Self, d.Exit.Center); ok {
					d.State = "leave_jail1_gate_gallery"
					return d.Exit.Center, true
				}
			}
			d.State = "rejoin_jail1_gate_gallery"
			return jail1GateGalleryRejoin, true
		}
		d.State = "descend_jail1_gate_lift"
		return jail1GateLiftReturn, true
	}
	return quake.Vec3{}, false
}

func (p *Planner) jail1ExitMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	if s.Map != "jail1" || d == nil || s.Health <= 0 || !s.OnGround ||
		p.World.Goal != "reach_level_exit" || p.jump != nil || p.elevator != nil {
		return cmd, false
	}
	switch d.State {
	case "press_jail1_gate_button":
		if quake.Horizontal(s.Self, jail1GateButtonStand) <= 23 {
			return p.campaignTouchButtonModel(s, cmd, 2, "jail1_gate_button", true)
		}
		target := jail1GateButtonStand
		if s.Self[0] < -2671 && s.Self[1] < -679 {
			target = quake.Vec3{-2674, -668, 428.125}
		}
		return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "jail1_gate_upper_approach", 100)
	case "descend_jail1_gate_lift":
		return p.jail1GateLiftDown(s, cmd)
	case "rejoin_jail1_gate_gallery":
		return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, jail1GateGalleryRejoin, "jail1_gate_gallery_rejoin", 100)
	case "press_jail1_exit_button":
		if quake.Horizontal(s.Self, jail1ExitButtonStand) <= 22 {
			return p.campaignTouchButtonModel(s, cmd, 25, "jail1_exit_button", true)
		}
		// The west corner of the walkway is just outside the AAS.
		// Clear the post before turning towards the button.
		if s.Self[0] >= -2282 && s.Self[0] < -2144 && s.Self[1] >= 198 && s.Self[1] < 286 &&
			math.Abs(s.Self[2]-40.125) <= 2 && p.World.Navigation == "direct_clear" {
			for _, m := range s.Movers {
				if m.Model == 61 && m.Origin == (quake.Vec3{}) && m.SolidKnown && m.Solid == 31 {
					return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, quake.Vec3{-2160, 294, 40.125}, "jail1_exit_corner", 115)
				}
			}
		}
		// The AAS sees the deep exit trigger through the platform. Walk
		// on its observed upper surface until the button is in reach.
		if math.Abs(s.Self[0]-jail1ExitButtonStand[0]) < 110 &&
			s.Self[1] >= 286 && s.Self[1] <= 424 && s.Self[2] >= 39 && s.Self[2] <= 58 {
			for _, m := range s.Movers {
				if m.Model == 61 && m.Origin == (quake.Vec3{}) && m.SolidKnown && m.Solid == 31 {
					return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, jail1ExitButtonStand, "jail1_exit_deck", 115)
				}
			}
		}
	}
	return cmd, false
}

func jail1LoweredGateCab(s quake.Snapshot) (quake.Mover, bool) {
	for _, m := range s.Movers {
		if m.Model == 64 && m.SolidKnown && m.Solid == 31 && m.Origin[0] == 0 && m.Origin[1] == 0 && math.Abs(m.Origin[2]+386) <= .125 {
			return m, true
		}
	}
	return quake.Mover{}, false
}

// There is no upper call button. After missing the downward ride, check
// the whole trajectory and the actual lowered cab before leaving the lip.
func (p *Planner) jail1MissedCabLanding(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	lift, ok := jail1LoweredGateCab(s)
	if !ok || s.Self[0] < -2832 || s.Self[0] > -2808 || math.Abs(s.Self[1]+768) > 34 || math.Abs(s.Self[2]-432.125) > 2 || s.Ducked {
		return cmd, false
	}
	model, ok := p.World.Geometry.Model(lift.Model)
	if !ok {
		return cmd, false
	}
	target := quake.Vec3{(model.Min[0] + model.Max[0]) * .5, (model.Min[1] + model.Max[1]) * .5, model.Max[2] + lift.Origin[2] + 24.125}
	damage := estimatedDropDamage(s.Self[2]-target[2], 0, s.Gravity)
	if damage > 25 || int(s.Health)-damage < 30 {
		return cmd, false
	}
	plan := campaignDryLanding{level: s.Map, start: s.Frame, until: s.Frame + 12, area: p.Nav.ExactAreaFor(target), target: target, loweredGate: true}
	if plan.area <= 0 {
		return cmd, false
	}
	if _, ok := p.campaignDependencyNavigator(s).Route(target, p.goalPoint); !ok {
		landed := s
		landed.Self = target
		if _, ok := p.regroupEntryRoute(landed, p.goalPoint); !ok {
			return cmd, false
		}
	}
	for _, speed := range []float64{155, 175, 135, 195} {
		move := worldMove(cmd, s, target[0]-s.Self[0], target[1]-s.Self[1], speed, true)
		if end, ok := p.forecastLanding(s, move, plan); ok {
			p.dryLanding = &plan
			p.recordDryLanding(end)
			return move, true
		}
	}
	return cmd, false
}

func (p *Planner) jail1GateLiftDown(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g := p.World.Geometry
	model, ok := g.Model(64)
	if !ok {
		return cmd, false
	}
	for _, lift := range s.Movers {
		if lift.Model != 64 || !lift.SolidKnown || lift.Solid != 31 {
			continue
		}
		if lift.Origin[2] < -4 {
			if _, grounded := g.MoverFooting(lift, s.Self, 8); grounded {
				cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
				p.World.Command.MoveSource = "jail1_gate_lift_down"
				return cmd, true
			}
			break
		}
		target := quake.Vec3{(model.Min[0] + model.Max[0]) * .5, (model.Min[1] + model.Max[1]) * .5, jail1GateLiftReturn[2]}
		if s.Self[0] > -2710 && s.Self[1] > -725 {
			// Aim through the corner. A point inside the approach zone
			// itself makes the player brake before reaching the platform.
			target = quake.Vec3{-2720, -736, 432.125}
		}
		if math.Abs(s.Self[2]-(model.Max[2]+24)) > 18 || quake.Horizontal(s.Self, target) < 6 {
			break
		}
		if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "jail1_gate_lift_board_down", 200); ok {
			return move, true
		}
		break
	}
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	p.World.Command.MoveSource = "jail1_gate_lift_wait"
	return cmd, true
}
