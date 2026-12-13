package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

var (
	ware2GapRunup   = quake.Vec3{1764, 594, -231.875}
	ware2GapTakeoff = quake.Vec3{1764, 630, -231.875}
	ware2GapLanding = quake.Vec3{1764, 766, -231.875}
	ware2GapBank    = quake.Vec3{1768, 574, -231.875}
)

func (p *Planner) ware2GapMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g := p.World.Geometry
	if s.Map != "ware2" || p.campaignDestination != "jail1" || g == nil || s.Health <= 0 ||
		p.World.Goal != "reach_level_exit" || p.elevator != nil || p.button != nil {
		return cmd, false
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if p.jump == nil {
		if s.OnGround && x >= 1748 && x < 1890 && y >= 746 && y <= 803 &&
			math.Abs(z-ware2GapLanding[2]) <= 2 {
			egress := quake.Vec3{1896, 782, ware2GapLanding[2]}
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, egress, "ware2_gap_egress", 180)
		}
		// Area 372 ends on the step up to the jump bank. The next AAS
		// reach is already a jump at x=1654, but takeoff from this edge
		// sends the player east into the trench instead of across it.
		atStep := x >= 1648 && x < 1662 && y >= 531 && y <= 557 && math.Abs(z+223.875) <= 2 &&
			len(p.World.Route) > 0 && p.World.Route[0].Kind == 5 && p.World.Route[0].ToArea == 279
		if !s.OnGround || x < 1662 && !atStep || x > 1810 || y < 514 || y > 649 || z < -234 || z > -220 {
			return cmd, false
		}
		for _, mover := range s.Movers {
			if mover.Model == 23 && mover.SolidKnown && mover.Solid == 31 {
				return cmd, false
			}
		}
		bankHop := z > -228 && x >= 1728 && y >= 532 && y <= 550 && p.planWare2BankHop(s)
		if !bankHop && (quake.Horizontal(s.Self, ware2GapRunup) > 12 || !p.planWare2Gap(s)) {
			target := ware2GapRunup
			if z > -228 && y < 559 {
				target = quake.Vec3{1736, 540, -223.875}
			} else if y < 562 {
				target = quake.Vec3{1770, 575, -231.875}
			}
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "ware2_gap_approach", 100)
		}
	}
	if p.jump.landing != ware2GapLanding && p.jump.landing != ware2GapBank {
		return cmd, false
	}
	decision := p.World.Command
	move, ok := p.jumpCommand(quake.UserCmd{Msec: cmd.Msec})
	motion := p.World.Command
	p.World.Command = decision
	p.World.Command.MoveSource, p.World.Command.Skill = motion.MoveSource, motion.Skill
	p.World.Command.MoveLimitReason = motion.LimitReason
	return copyRouteMovement(cmd, move, s), ok
}

func (p *Planner) planWare2BankHop(s quake.Snapshot) bool {
	g := p.World.Geometry
	below := ware2GapBank
	below[2] -= 2
	floor := g.TracePlayerWithEntities(ware2GapBank, below, false, s.Movers, s.CollisionBodies)
	if !floor.Valid || floor.StartSolid || floor.Fraction == 1 || floor.Normal[2] < .7 ||
		g.PlayerTouchesHazard(ware2GapBank) || !campaignJumpArcClear(g, s, s.Self, ware2GapBank, 230) {
		return false
	}
	distance := quake.Horizontal(s.Self, ware2GapBank)
	p.jump = &jumpFlight{from: s.Self, landing: ware2GapBank, frame: s.Frame, phase: 2,
		speed: distance / .65, motionMsec: 25, steerVelocity: true}
	return true
}

func (p *Planner) planWare2Gap(s quake.Snapshot) bool {
	g := p.World.Geometry
	trace := func(from, to quake.Vec3) quake.PlayerTrace {
		return g.TracePlayerWithEntities(from, to, false, s.Movers, s.CollisionBodies)
	}
	supported := func(at quake.Vec3) bool {
		below := at
		below[2] -= 2
		floor := trace(at, below)
		return floor.Valid && !floor.StartSolid && floor.Fraction < 1 && floor.Normal[2] >= .7
	}
	for y := ware2GapRunup[1]; y <= ware2GapTakeoff[1]; y += 6 {
		at := quake.Vec3{ware2GapTakeoff[0], y, ware2GapTakeoff[2]}
		if !supported(at) || g.PlayerTouchesHazard(at) {
			return false
		}
	}
	if !supported(ware2GapLanding) || p.Nav == nil || g.PlayerTouchesHazard(ware2GapLanding) {
		return false
	}
	if _, ok := p.Nav.Route(ware2GapLanding, p.goalPoint); !ok {
		return false
	}
	if !campaignJumpArcClear(g, s, ware2GapTakeoff, ware2GapLanding, 230) {
		return false
	}
	p.jump = &jumpFlight{from: ware2GapTakeoff, runup: ware2GapRunup, landing: ware2GapLanding, frame: s.Frame,
		speed: 240, takeoffRadius: 4, retreatSpeed: 85, motionMsec: 25, preciseTakeoff: true, steerVelocity: true}
	return true
}

func campaignJumpArcClear(g *quake.MapInfo, s quake.Snapshot, from, to quake.Vec3, minImpulse float64) bool {
	// Trace the standing hull at both ends of the launch-impulse range.
	for _, impulse := range [...]float64{minImpulse, 270} {
		discriminant := impulse*impulse - 1600*(to[2]-from[2])
		if discriminant < 0 {
			return false
		}
		duration := (impulse + math.Sqrt(discriminant)) / 800
		prev := from
		for i := 1; i <= 24; i++ {
			u := float64(i) / 24
			t := duration * u
			at := quake.Vec3{from[0] + (to[0]-from[0])*u, from[1] + (to[1]-from[1])*u,
				from[2] + impulse*t - 400*t*t}
			path := g.TracePlayerWithEntities(prev, at, false, s.Movers, s.CollisionBodies)
			if !path.Valid || path.StartSolid || path.Fraction < 1 || g.LaserMoveHazard(prev, at) {
				return false
			}
			prev = at
		}
	}
	return true
}
