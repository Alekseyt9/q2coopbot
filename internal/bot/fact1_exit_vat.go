package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

var (
	fact1ExitVatLip     = quake.Vec3{112, -676, 24.125}
	fact1ExitVatDrop    = quake.Vec3{112, -720, -31.875}
	fact1ExitVatSouth   = quake.Vec3{136, -962, -31.875}
	fact1ExitVatRiser   = quake.Vec3{220, -962, -9.875}
	fact1ExitVatFarBank = quake.Vec3{220, -1070, 24.125}
)

func (p *Planner) fact1ExitCorridorGrenadeEvade(cmd quake.UserCmd) (quake.UserCmd, bool) {
	s, d := p.World.Snapshot, p.World.Campaign
	if s.Map != "fact1" || d == nil || d.State != "approach_fact1_exit_bridge" ||
		math.Abs(s.Self[0]) > 240 || s.Self[1] < -520 || s.Self[1] > 170 || math.Abs(s.Self[2]-24.125) > 4 {
		return cmd, false
	}
	move, ok := p.combatGrenadeEvade(cmd, nil, true)
	if ok {
		move.Up = 0
	}
	return move, ok
}

func (p *Planner) fact1ExitVatGoal(s quake.Snapshot) (quake.Vec3, bool) {
	if !p.fact1UseUpperExitApproach() || p.fact1ExitVatCrossed {
		return quake.Vec3{}, false
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.OnGround && y <= -1063 && y > -1200 && x > 90 && x < 355 && math.Abs(z-24.125) < 3 {
		p.fact1ExitVatCrossed = true
		return quake.Vec3{}, false
	}
	switch {
	case y > -704 && z > 18:
		return fact1ExitVatLip, true
	case z < -20 && x < 200:
		return fact1ExitVatSouth, true
	default:
		return fact1ExitVatFarBank, true
	}
}

func (p *Planner) fact1CrossExitVat(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d, g := p.World.Campaign, p.World.Geometry
	if s.Map != "fact1" || d == nil || d.State != "cross_fact1_exit_vat" || g == nil || s.Health <= 0 ||
		p.World.Goal != "reach_level_exit" || p.elevator != nil {
		return cmd, false
	}
	if p.World.Command.Skill == "fact1_exit_vat" {
		return cmd, true
	}
	decision := p.World.Command
	if p.jump == nil && s.OnGround && !s.Ducked {
		// The shelf west of the destroyed bridge is dry even after the
		// drain exposes the remaining lava farther east.
		target, landing := fact1ExitVatLip, fact1ExitVatDrop
		x, y, z := s.Self[0], s.Self[1], s.Self[2]
		drop := y > -704 && z > 18
		switch {
		case drop:
		case z < -20 && x < 200:
			target, landing = fact1ExitVatSouth, fact1ExitVatRiser
			if y > -945 && x < 155 {
				target = quake.Vec3{112, -950, -31.875}
			}
		default:
			target, landing = fact1ExitVatFarBank, quake.Vec3{}
			if x < 216 && y > -1040 {
				target = quake.Vec3{220, y, z}
			}
		}
		if distance := quake.Horizontal(s.Self, target); distance > 5 {
			speed := math.Min(130, distance*7)
			if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "fact1_exit_vat_align", speed); ok {
				p.World.Command.Skill = "fact1_exit_vat"
				return move, true
			}
			// A temporary body obstruction must not let combat strafe
			// into the deep side of the vat.
		} else if landing != (quake.Vec3{}) && math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1]) <= 35 &&
			fact1ExitVatLandingClear(g, s, landing, drop) {
			p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, phase: 2,
				speed: 115, drop: drop, fact1ExitVat: true}
			if !drop {
				p.jump.motionMsec, p.jump.steerVelocity = 25, true
				if target == fact1ExitVatSouth {
					// From rest, air acceleration reaches the riser only
					// after the hull has fallen below the landing.
					p.jump.from = target
					p.jump.runup = quake.Vec3{108, -962, -31.875}
					p.jump.phase, p.jump.speed = 0, 180
					p.jump.takeoffRadius, p.jump.preciseTakeoff = 4, true
				}
			}
		}
	}
	if p.jump != nil && p.jump.fact1ExitVat {
		move, active := p.jumpCommand(quake.UserCmd{Msec: cmd.Msec, Yaw: cmd.Yaw, Pitch: cmd.Pitch})
		decision.MoveSource, decision.MoveLimitReason = p.World.Command.MoveSource, p.World.Command.LimitReason
		decision.Skill = "fact1_exit_vat"
		p.World.Command = decision
		return copyRouteMovement(cmd, move, s), active
	}
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	p.World.Command.MoveSource = "fact1_exit_vat_wait"
	p.World.Command.Skill = "fact1_exit_vat"
	return cmd, true
}

func fact1ExitVatLandingClear(g *quake.MapInfo, s quake.Snapshot, landing quake.Vec3, drop bool) bool {
	below := landing
	below[2] -= 2
	floor := g.TracePlayerWithEntities(landing, below, false, s.Movers, s.CollisionBodies)
	if !floor.Valid || floor.StartSolid || floor.Fraction >= 1 || floor.Normal[2] < .7 || g.PlayerTouchesHazard(landing) {
		return false
	}
	if !drop {
		return campaignJumpArcClear(g, s, s.Self, landing, 260)
	}
	above := quake.Vec3{landing[0], landing[1], s.Self[2]}
	path := g.TracePlayerWithEntities(s.Self, above, false, s.Movers, s.CollisionBodies)
	fall := g.TracePlayerWithEntities(above, landing, false, s.Movers, s.CollisionBodies)
	return path.Valid && !path.StartSolid && path.Fraction == 1 &&
		fall.Valid && !fall.StartSolid && fall.Fraction == 1 &&
		affordableDrop(s.Health, estimatedDropDamage(s.Self[2]-landing[2], s.SelfVelocity[2], s.Gravity))
}
