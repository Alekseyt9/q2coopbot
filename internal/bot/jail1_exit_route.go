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
		target := jail1GateLiftReturn
		if s.Self[0] > -2710 && s.Self[1] > -725 {
			target = quake.Vec3{-2705, -715, 432.125}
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
