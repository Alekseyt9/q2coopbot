package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

const ware2DetentionLiftStage = "ride_ware2_detention_lift"
const ware2DetentionLiftJump = "ware2_detention_lift_jump"

var ware2DetentionLiftDock = quake.Vec3{768, -512, -167.875}

func (p *Planner) ware2RecoverDetentionLift(s quake.Snapshot) {
	if !p.ware2Power.conveyorReached || p.Nav == nil || !s.OnGround || s.Health <= 0 ||
		s.Self[0] >= 1338 || s.Self[2] >= -70 {
		return
	}
	if d := p.campaignDependency; d != nil && (d.DoorModel != 60 || d.Activation.Trigger.Model != 56) {
		return
	}
	if _, ok := p.Nav.Route(s.Self, ware2DetentionLiftDock); ok {
		// A fall can return the bot to the pre-conveyor floor. Route
		// back to the powered lift before checking the wall from above.
		p.ware2Power.conveyorReached = false
		p.campaignDependency = nil
		p.routeKnown = false
	}
}

func (p *Planner) ware2DetentionLiftGoal(s quake.Snapshot, d *CampaignDecision) (quake.Vec3, bool) {
	g := p.World.Geometry
	progress := &p.ware2Power
	if !progress.exitOpened || progress.conveyorReached || s.Teammate != nil || s.Health <= 0 ||
		p.Nav == nil || !g.MovementComplete() {
		return quake.Vec3{}, false
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.OnGround && x >= 706 && x <= 840 && y >= -888 && y <= -686 &&
		math.Abs(z-24.125) < 2 && fact2StaticFooting(g, s, s.Self) {
		progress.conveyorReached = true
		if p.jump != nil && p.jump.factoryCrossing == ware2DetentionLiftJump {
			p.jump = nil
		}
		p.routeKnown = false
		return quake.Vec3{}, false
	}
	if _, ok := p.Nav.Route(s.Self, ware2DetentionLiftDock); !ok &&
		(x < 680 || x > 850 || y < -700 || y > -464) {
		return quake.Vec3{}, false
	}
	d.State = ware2DetentionLiftStage
	return ware2DetentionLiftDock, true
}

func (p *Planner) ware2ConveyorBankMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "ware2" || p.campaignDestination != "jail1" || !p.ware2Power.conveyorReached ||
		p.jump != nil || !s.OnGround || s.Health <= 0 ||
		x < 706 || x > 868 || y < -773 || y > -686 || math.Abs(z-24.125) >= 2 {
		return cmd, false
	}
	// A successful jump can land close to the rim with momentum. Move
	// into the supported bank before the combat or pickup route turns.
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, quake.Vec3{x, -790, z}, "ware2_conveyor_bank", 180)
}

func (p *Planner) ware2DetentionLiftMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g, d := p.World.Geometry, p.World.Campaign
	if s.Map != "ware2" || d == nil || d.State != ware2DetentionLiftStage ||
		s.Health <= 0 || !g.MovementComplete() {
		return cmd, false
	}
	if p.jump != nil && p.jump.factoryCrossing == ware2DetentionLiftJump {
		return p.factoryCrossingCommand(s, cmd)
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !s.OnGround || x < 684 || x > 824 || y < -700 || y > -466 {
		return cmd, false
	}
	for _, mover := range s.Movers {
		if (mover.Model != 57 && mover.Model != 58) || !mover.SolidKnown || mover.Solid != 31 {
			continue
		}
		model, ok := g.Model(mover.Model)
		if !ok {
			continue
		}
		south := model.Min[1] + mover.Origin[1]
		if factoryMoverFooting(g, mover, s.Self) {
			landing := quake.Vec3{max(718, x), -708, 24.125}
			if south <= -624 && z >= 62 && quake.Horizontal(s.Self, landing) <= 108 &&
				fact2StaticFooting(g, s, landing) && campaignJumpArcClear(g, s, s.Self, landing, 230) {
				p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, phase: 2,
					speed: 170, motionMsec: 100, steerVelocity: true, factoryCrossing: ware2DetentionLiftJump}
				return p.factoryCrossingCommand(s, cmd)
			}
			cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
			p.World.Command.MoveSource = "ware2_detention_lift_ride"
			return cmd, true
		}
	}
	if math.Abs(z-ware2DetentionLiftDock[2]) >= 2 {
		return cmd, false
	}
	// The platform rises through the supported floor. Stand inside its
	// footprint before it arrives, while there is room to step underneath.
	board := quake.Vec3{736, ware2DetentionLiftDock[1], ware2DetentionLiftDock[2]}
	if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, board, "ware2_detention_lift_board", 175); ok {
		return move, true
	}
	if quake.Horizontal(s.Self, ware2DetentionLiftDock) > 40 {
		return cmd, false
	}
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	p.World.Command.MoveSource = "ware2_detention_lift_wait"
	return cmd, true
}
