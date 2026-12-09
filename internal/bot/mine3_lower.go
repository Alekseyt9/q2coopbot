package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

const mine3FuseGoalState = "shoot_mine3_fuses"
const mine3FuseRampState = "enter_mine3_fuse_ramp"
const mine3DrillSwitchState = "start_mine3_drill"
const mine3DrillWaitState = "wait_for_mine3_drill"
const mine3DrillShaftState = "enter_mine3_drill_shaft"

var mine3FuseEntry = quake.Vec3{320, -3016, -527.875}
var mine3FuseRamp = quake.Vec3{254, -2342, -599.875}
var mine3DrillSwitch = quake.Vec3{-1556, -1248, -771.875}
var mine3DrillBackoff = quake.Vec3{-1494, -1248, -784}
var mine3DrillShaftRim = quake.Vec3{-1418, -1248, -789}

func (p *Planner) mine3LowerEntranceGoal(s quake.Snapshot) (quake.Vec3, string, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if x < -40 || x > 545 || y < -3260 || y > -2330 || z < -612 || z > -424 {
		return quake.Vec3{}, "", false
	}
	for _, mover := range s.Movers {
		if mover.Model == 57 && mover.SolidKnown && (mover.Solid == 0 ||
			math.Abs(math.Remainder(mover.Angles[0], 360)) >= 47 ||
			math.Abs(math.Remainder(mover.Angles[2], 360)) >= 47) {
			p.mine3FuseGateOpen = true
			break
		}
	}
	if p.mine3FuseGateOpen {
		if y >= -2350 && z <= -585 {
			return quake.Vec3{}, "", false
		}
		return mine3FuseRamp, mine3FuseRampState, true
	}
	return mine3FuseEntry, mine3FuseGoalState, true
}

func (p *Planner) mine3LowerEntranceMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g, d := p.World.Geometry, p.World.Campaign
	if s.Map != "mine3" || g == nil || d == nil || p.World.Goal != "reach_level_exit" ||
		s.Teammate != nil || s.Health <= 0 || !s.OnGround || p.jump != nil || p.elevator != nil {
		return cmd, false
	}
	switch d.State {
	case mine3FuseRampState:
		target := mine3FuseRamp
		x, y, z := s.Self[0], s.Self[1], s.Self[2]
		switch {
		case x < 225 && y > -2570 && z > -505:
			target = quake.Vec3{x, -2583, z}
		case y < -2595:
			target = quake.Vec3{254, -2588, -527.875}
		case y < -2538 && math.Abs(x-254) > 10:
			target = quake.Vec3{254, y, z}
		}
		return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "mine3_fuse_ramp", 85)
	case mine3FuseGoalState:
		if campaignConfirmedThreat(s) {
			return cmd, false
		}
	default:
		return cmd, false
	}
	muzzle := s.EyePoint()
	muzzle[2] -= 8
	for _, fuse := range [...]struct {
		model int
		point quake.Vec3
	}{{36, quake.Vec3{458, -2370, -410}}, {38, quake.Vec3{86, -2370, -410}}} {
		for _, mover := range s.Movers {
			if mover.Model != fuse.model || !mover.SolidKnown || mover.Solid != 31 || mover.ID == 0 {
				continue
			}
			target := fuse.point
			if _, hit := g.TraceProjectileWithObservedMovers(muzzle, target, s.Movers); hit != mover.ID {
				continue
			}
			cmd.Forward, cmd.Side, cmd.Up, cmd.Buttons = 0, 0, 0, 0
			cmd.Pitch = quake.PitchTo(muzzle, target, s.DeltaAngles[0])
			cmd.Yaw = quake.YawTo(muzzle, target, s.DeltaAngles[1])
			if s.Weapon == "Blaster" {
				cmd.Buttons = 1
			}
			p.World.Command = CommandDecision{MoveSource: "mine3_fuse_hold", AimSource: "mine3_fuse", AimPoint: &target}
			return cmd, true
		}
	}
	if s.Self[1] < -3060 || s.Self[0] < 220 || s.Self[0] > 420 {
		return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, mine3FuseEntry, "mine3_fuse_rejoin", 135)
	}
	return cmd, false
}

func (p *Planner) mine3DrillGoal(s quake.Snapshot) (quake.Vec3, string) {
	if p.mine3DrillObservedAt == 0 {
		for _, mover := range s.Movers {
			if mover.Model == 21 && mover.SolidKnown {
				for _, angle := range mover.Angles {
					rotation := math.Abs(math.Remainder(angle, 360))
					if rotation >= 2 {
						p.mine3DrillTriggered = true
					}
					if rotation >= 55 {
						p.mine3DrillObservedAt = s.Frame
					}
				}
			}
		}
	}
	if !p.mine3DrillTriggered {
		return mine3DrillSwitch, mine3DrillSwitchState
	}
	// The drill's last authored laser shutoff runs eleven seconds after activation.
	if p.mine3DrillObservedAt == 0 || s.Frame-p.mine3DrillObservedAt < 115 {
		return mine3DrillBackoff, mine3DrillWaitState
	}
	return mine3DrillShaftRim, mine3DrillShaftState
}

func (p *Planner) mine3DrillMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d, g := p.World.Campaign, p.World.Geometry
	if s.Map != "mine3" || d == nil || d.Exit == nil || d.Exit.Model != 41 || g == nil ||
		!s.OnGround || s.Health <= 0 ||
		s.Teammate != nil || p.jump != nil || p.elevator != nil {
		return cmd, false
	}
	if d.State == mine3DrillWaitState && s.Self[0] < -1510 &&
		quake.Horizontal(s.Self, mine3DrillBackoff) <= 64 && s.Self[2] >= -810 && s.Self[2] <= -742 {
		// Moving east takes the player out of the lever's swing. The
		// native collision stays active while checking the rest of the path.
		escape := s
		escape.Movers = make([]quake.Mover, 0, len(s.Movers))
		for _, mover := range s.Movers {
			if mover.Model != 21 {
				escape.Movers = append(escape.Movers, mover)
			}
		}
		return p.bunk1SupportedCombatMoveAtSpeed(escape, cmd, mine3DrillBackoff, "mine3_drill_backoff", 150)
	}
	if p.World.Goal != "reach_level_exit" {
		return cmd, false
	}
	switch d.State {
	case mine3DrillSwitchState:
		if quake.Distance(s.Self, mine3DrillSwitch) <= 38 {
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, mine3DrillSwitch, "mine3_drill_switch", 75)
		}
	case mine3DrillWaitState:
		if quake.Distance(s.Self, mine3DrillBackoff) <= 20 && !campaignConfirmedThreat(s) {
			cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
			p.World.Command.MoveSource = "mine3_drill_wait"
			return cmd, true
		}
	case mine3DrillShaftState:
		if quake.Distance(s.Self, mine3DrillShaftRim) > 24 ||
			campaignConfirmedThreat(s) || math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1]) > 120 {
			return cmd, false
		}
		landing := d.Exit.Center
		top := landing
		top[2] = s.Self[2]
		// The original trigger changes maps before reaching the bottom of the shaft.
		for _, segment := range [][2]quake.Vec3{{s.Self, top}, {top, landing}} {
			tr := g.TracePlayerWithEntities(segment[0], segment[1], false, s.Movers, s.CollisionBodies)
			if !tr.Valid || tr.StartSolid || tr.Fraction < 1 || g.LaserMoveHazard(segment[0], segment[1]) {
				return cmd, false
			}
		}
		p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, phase: 2, speed: 110, drop: true}
		return p.jumpCommand(cmd)
	}
	return cmd, false
}
