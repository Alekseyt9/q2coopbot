package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

var boss1LiftButton = quake.Vec3{-1710, -64, 908.125}
var boss1LiftLanding = quake.Vec3{-1592, -64, 1146.125}
var boss1ServiceLiftBoard = quake.Vec3{-1162, -64, 1144.125}
var boss1ServiceLiftLanding = quake.Vec3{-1162, -64, 1632.125}
var boss1ServiceLiftRide = quake.Vec3{-1080, -64, 1165.125}

var boss1HangarSwitches = [...]struct {
	model, shuttle int
	stand          quake.Vec3
}{
	{41, 39, quake.Vec3{-652, 214, 1128.125}},
	{16, 40, quake.Vec3{-652, -348, 1128.125}},
}

var boss1UpperSwitches = [...]struct {
	model int
	stand quake.Vec3
}{
	{22, quake.Vec3{-1632, 80, 1620.125}},
	{21, quake.Vec3{-1632, -208, 1620.125}},
	{31, quake.Vec3{-2034, 96, 1632.125}},
	{32, quake.Vec3{-2034, -220, 1632.125}},
}

func (p *Planner) boss1HangarGoal(s quake.Snapshot, d *CampaignDecision) (quake.Vec3, bool) {
	if p.Nav == nil {
		return quake.Vec3{}, false
	}
	for _, mover := range s.Movers {
		for i, sw := range boss1HangarSwitches {
			// The thin switches latch in the pressed animation frame even
			// when there is no measurable brush translation.
			if mover.Model == sw.model && mover.Frame == 1 {
				p.boss1Switches[i] = true
			}
		}
		for i, sw := range boss1UpperSwitches {
			if mover.Model == sw.model && mover.Frame == 1 {
				p.boss1UpperSwitches[i] = true
			}
		}
	}
	if _, onLift := p.boss1ServiceLift(s); onLift {
		d.State = "boss1_service_lift"
		return boss1ServiceLiftLanding, true
	}
	if s.Self[2] >= 1500 {
		for i, sw := range boss1UpperSwitches {
			if !p.boss1UpperSwitches[i] {
				if _, reachable := p.Nav.Route(s.Self, sw.stand); reachable || boss1ExitSwitchShelf(s, sw.stand) {
					d.State = "boss1_upper_switch"
					return sw.stand, true
				}
			}
		}
		if p.boss1UpperSwitches[2] && p.boss1UpperSwitches[3] && s.Self[0] <= -1792 && s.Self[0] >= -2056 &&
			s.Self[1] >= -250 && s.Self[1] <= 122 {
			// The AAS has no connection through the doors this counter opens.
			// Use the approach ramp and the now-open center passage.
			d.State = "boss1_exit_passage"
			if s.Self[2] < 1682 {
				return quake.Vec3{-2012, -64, 1688.125}, true
			}
			return quake.Vec3{-1848, -64, 1688.125}, true
		}
		return quake.Vec3{}, false
	}
	if s.Self[2] < 1100 {
		if _, reachable := p.Nav.Route(s.Self, boss1LiftButton); reachable {
			d.State = "boss1_lower_door"
			return boss1LiftButton, true
		}
	}
	if quake.Horizontal(s.Self, boss1LiftLanding) < 160 && math.Abs(s.Self[2]-1148.125) < 3 &&
		nearbyGroundBrushModel(s, p.World.Geometry) == 52 {
		if p.button != nil && p.button.buttonModel == 53 {
			p.cancelButtonTask(s.Frame)
		}
		d.State = "boss1_lift_landing"
		return boss1LiftLanding, true
	}
	for i, sw := range boss1HangarSwitches {
		if !p.boss1Switches[i] {
			if _, reachable := p.Nav.Route(s.Self, sw.stand); reachable {
				d.State = "boss1_hangar_switch"
				return sw.stand, true
			}
		}
	}
	if p.boss1Switches[0] && p.boss1Switches[1] {
		// The hangar switches start the service train. Its two stops are
		// absent from the static route to the upper switch gallery.
		d.State = "boss1_service_lift"
		return boss1ServiceLiftBoard, true
	}
	return quake.Vec3{}, false
}

func (p *Planner) boss1HangarMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	if s.Map != "boss1" || d == nil || !p.World.Geometry.HasCollision() ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 ||
		p.jump != nil || p.elevator != nil {
		return cmd, false
	}
	switch d.State {
	case "boss1_lower_door":
		if quake.Distance(s.Self, boss1LiftButton) <= 28 {
			return p.campaignTouchButtonModel(s, cmd, 53, "boss1_lower_door_button", true)
		}
		x, y, z := s.Self[0], s.Self[1], s.Self[2]
		if x >= -170 && x <= -100 && math.Abs(y+64) < 17 && z >= 935 && z <= 954 {
			// The AAS reach marks the tread below the player's hull at this
			// short stair. Check successive supported steps along the tread.
			return p.bunk1SupportedRouteMoveAtSpeed(s, cmd, quake.Vec3{-172, -64, 920.125}, "boss1_lower_stairs", false, 130)
		}
	case "boss1_lift_landing":
		return p.bunk1SupportedRouteMove(s, cmd, boss1LiftLanding, "boss1_lift_landing")
	case "boss1_service_lift":
		return p.boss1ServiceLiftMove(s, cmd)
	case "boss1_exit_passage":
		return p.bunk1SupportedRouteMove(s, cmd, p.goalPoint, "boss1_exit_passage")
	case "boss1_upper_switch":
		for i, sw := range boss1UpperSwitches {
			if p.boss1UpperSwitches[i] || p.goalPoint != sw.stand {
				continue
			}
			if quake.Distance(s.Self, sw.stand) <= 30 {
				return p.campaignTouchButtonModel(s, cmd, sw.model, "boss1_upper_switch", true)
			}
			if sw.model == 21 || sw.model == 22 {
				if move, ok := p.boss1UpperSwitchRamp(s, cmd, sw.stand); ok {
					return move, true
				}
			}
			if boss1ExitSwitchShelf(s, sw.stand) {
				target := quake.Vec3{-2038, sw.stand[1], sw.stand[2]}
				return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "boss1_exit_switch_shelf", 110)
			}
		}
	case "boss1_hangar_switch":
		for i, sw := range boss1HangarSwitches {
			if p.boss1Switches[i] || p.goalPoint != sw.stand {
				continue
			}
			if quake.Distance(s.Self, sw.stand) <= 24 {
				return p.campaignTouchButtonModel(s, cmd, sw.model, "boss1_hangar_switch", true)
			}
			if s.Self[0] >= -978 && s.Self[0] <= -915 && math.Abs(s.Self[1]-sw.stand[1]) <= 32 &&
				math.Abs(s.Self[2]-1144.125) <= 2 {
				if math.Abs(s.Self[1]-sw.stand[1]) > 7 {
					// Line up with the shuttle while still on the west bank.
					// The AAS walk reach can point diagonally out over the gap.
					target := quake.Vec3{s.Self[0], sw.stand[1], s.Self[2]}
					if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "boss1_align_hangar_shuttle", 100); ok {
						return move, true
					}
				}
				// The static route skips the shuttle. Board only when its
				// deck actually supports the step out from the west bank.
				for _, mover := range s.Movers {
					if mover.Model != sw.shuttle || !mover.SolidKnown || mover.Solid != 31 ||
						math.Abs(s.Self[1]-sw.stand[1]) > 10 {
						continue
					}
					if _, clear := p.bunk1SupportedRouteStep(s.Self, quake.Vec3{140, 0, -80}, s.Movers, s.CollisionBodies); clear {
						move := worldMove(cmd, s, 1, 0, 140, false)
						move.Up = 0
						p.World.Command.MoveSource = "boss1_board_hangar_shuttle"
						return move, true
					}
					break
				}
			}
		}
	}
	return cmd, false
}

func boss1ExitSwitchShelf(s quake.Snapshot, stand quake.Vec3) bool {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	return stand[0] == -2034 && x >= -2046 && x <= -2030 &&
		math.Abs(z-1648.125) <= 2 && math.Abs(y-stand[1]) <= 110
}

func (p *Planner) boss1UpperSwitchRamp(s quake.Snapshot, cmd quake.UserCmd, stand quake.Vec3) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if x < -1720 || x > -1580 || y < -139 || y > 11 || math.Abs(z-1636.125) > 2 {
		return cmd, false
	}
	// The shortest AAS reach drops across an unsupported section of the
	// edge. The ramp a few units east stays within a supported step.
	target := quake.Vec3{-1638, 46, stand[2]}
	if stand[1] < -64 {
		target[1] = -174
	}
	if x < -1655 || x > -1600 {
		target[1], target[2] = y, z
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "boss1_upper_switch_ramp", 135)
}

func (p *Planner) boss1ServiceLiftMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	mover, onLift := p.boss1ServiceLift(s)
	if !onLift && (s.Self[2] >= 1500 || quake.Distance(s.Self, boss1ServiceLiftBoard) > 24) {
		return cmd, false
	}
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	p.World.Command.MoveSource = "boss1_service_lift_wait"
	if mover != nil {
		if onLift && mover.Origin[2] >= -2 {
			target := boss1ServiceLiftLanding
			if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "boss1_service_lift_exit", 160); ok {
				return move, true
			}
		}
		if !onLift && mover.Origin[2] <= -480 {
			if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, boss1ServiceLiftRide, "boss1_service_lift_board", 140); ok {
				return move, true
			}
		}
		if onLift && mover.Origin[2] < -390 && quake.Horizontal(s.Self, boss1ServiceLiftRide) > 8 {
			// The platform's western edge passes under an overhang. Move
			// fully into the shaft before the ascent reaches that ceiling.
			if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, boss1ServiceLiftRide, "boss1_service_lift_center", 160); ok {
				return move, true
			}
		}
	}
	return cmd, true
}

func (p *Planner) boss1ServiceLift(s quake.Snapshot) (*quake.Mover, bool) {
	for i := range s.Movers {
		mover := &s.Movers[i]
		if mover.Model == 38 && mover.SolidKnown && mover.Solid == 31 {
			below := s.Self
			below[2] -= 4
			g := p.World.Geometry
			fixed := g.TracePlayer(s.Self, below, s.Ducked)
			withLift := g.TracePlayerWithMovers(s.Self, below, s.Ducked, s.Movers[i:i+1])
			onLift := withLift.Valid && !withLift.StartSolid && withLift.Normal[2] >= .7 &&
				withLift.Fraction < fixed.Fraction
			// While the lift moves, its pose and the carried player may be
			// sampled a server frame apart. The shaft center has no fixed
			// landing between the stops.
			if !onLift && mover.Origin[2] > -460 && mover.Origin[2] < -2 {
				x, y, z := s.Self[0], s.Self[1], s.Self[2]
				onLift = x >= -1103 && x <= -1020 && y >= -102 && y <= -28 &&
					math.Abs(z-(1648.125+mover.Origin[2])) <= 26
			}
			return mover, onLift
		}
	}
	return nil, false
}

// Keep the combat strafe on the upper catwalk. A diagonal move toward the
// switch can carry the hull off the ledge before it is lined up with the deck.
func (p *Planner) boss1HangarCombatMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "boss1" || d == nil || p.World.Goal != "reach_level_exit" ||
		!p.World.Geometry.HasCollision() || !s.OnGround || s.Health <= 0 || p.jump != nil || p.elevator != nil {
		return cmd, false
	}
	if d.State == "boss1_service_lift" {
		return p.boss1ServiceLiftMove(s, cmd)
	}
	if d.State == "boss1_upper_switch" || d.State == "boss1_exit_passage" {
		return p.boss1UpperCombatMove(s, cmd)
	}
	if d.State != "boss1_hangar_switch" || x < -1060 || x > -620 || z < 1125 || z > 1148 {
		return cmd, false
	}
	for i, sw := range boss1HangarSwitches {
		if p.boss1Switches[i] || p.goalPoint != sw.stand || math.Abs(y-sw.stand[1]) > 60 {
			continue
		}
		if quake.Distance(s.Self, sw.stand) <= 24 {
			return p.campaignTouchButtonModel(s, cmd, sw.model, "boss1_hangar_switch", true)
		}
		target := sw.stand
		if math.Abs(y-target[1]) > 8 {
			target[0] = x
		}
		dx, dy := target[0]-x, target[1]-y
		distance := math.Hypot(dx, dy)
		speed := min(160, distance*10)
		velocity := quake.Vec3{dx * speed / distance, dy * speed / distance, -80}
		if _, ok := p.bunk1SupportedRouteStep(s.Self, velocity, s.Movers, s.CollisionBodies); !ok {
			return cmd, false
		}
		move := worldMove(cmd, s, dx, dy, speed, true)
		move.Up = 0
		p.World.Command.MoveSource = "boss1_hangar_catwalk"
		p.World.Command.LimitReason = ""
		return move, true
	}
	return cmd, false
}

func (p *Planner) boss1UpperCombatMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	// Policy strafing can cross the edge of the switch balconies. Advance
	// along the supported route and keep the policy's aim and fire.
	target := p.goalPoint
	for _, step := range p.World.Route {
		if quake.Horizontal(s.Self, step.Position) > 14 {
			target = step.Position
			break
		}
	}
	if math.Abs(target[2]-s.Self[2]) <= 36 {
		if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "boss1_upper_combat_route", 120); ok {
			probe := move
			probe.Msec = 100
			if p.ware1GroundMoveClear(s, probe, s.Movers) {
				return move, true
			}
		}
	}
	p.World.Command.MoveSource = "boss1_upper_combat_hold"
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	return cmd, true
}
