package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

const mine4RailSwitchState = "start_mine4_rail"
const mine4RailBoardState = "approach_mine4_cart"
const mine4RailRideState = "ride_mine4_cart"
const mine4UpperPassageState = "approach_mine4_upper_passage"
const mine4CavernDescentState = "approach_mine4_cavern_descent"
const mine4DrillApproachState = "approach_mine4_drill"
const mine4DrillTunnelState = "cross_mine4_drill_tunnel"
const mine4ExitHallState = "cross_mine4_exit_hall"
const mine4ExitLiftApproachState = "approach_mine4_exit_lift"
const mine4ExitUpperState = "leave_mine4_exit_lift"
const mine4DrillWaitFrames = 120

var mine4RailSwitch = quake.Vec3{-1808, -728, -43.875}
var mine4RailBoard = quake.Vec3{-1538, -651, -55.875}
var mine4CavernLanding = quake.Vec3{-550, -547.5, 212.125}
var mine4DrillStand = quake.Vec3{183, -516, 32.125}
var mine4ExitStand = quake.Vec3{3274, 880, 304.125}

func (p *Planner) mine4RailGoal(s quake.Snapshot) (quake.Vec3, string, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if _, aboard := p.mine4OnCart(s); aboard {
		return s.Self, mine4RailRideState, true
	}
	if x > -1190 || x < -1880 || y < -1510 || y > -522 || z < -90 || z > 150 {
		return quake.Vec3{}, "", false
	}
	for _, mover := range s.Movers {
		if mover.Model != 22 || !mover.SolidKnown {
			continue
		}
		for _, angle := range mover.Angles {
			if math.Abs(math.Remainder(angle, 360)) >= 2 {
				p.mine4RailStarted = true
			}
		}
		break
	}
	if p.mine4RailStarted {
		return mine4RailBoard, mine4RailBoardState, true
	}
	return mine4RailSwitch, mine4RailSwitchState, true
}

func (p *Planner) mine4RailApproach(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	if s.Map != "mine4" || d == nil || p.World.Geometry == nil ||
		s.Teammate != nil || s.Health <= 0 {
		return cmd, false
	}
	if p.elevator != nil || d.State == mine4ExitLiftApproachState && quake.Horizontal(s.Self, quake.Vec3{2495, 880, 45}) <= 28 {
		if move, ok := p.mine4ExitElevator(s, cmd); ok || p.elevator != nil {
			return move, ok
		}
	}
	if p.jump == nil {
		switch d.State {
		case mine4CavernDescentState:
			p.planMine4CavernDrop(s)
		case mine4DrillApproachState:
			p.planMine4DrillDrop(s)
		}
	}
	if p.jump != nil {
		j := p.jump
		cavern := math.Abs(j.from[0]+536) <= 3 && math.Abs(j.from[1]+514) <= 2 && j.landing[2] >= 210 && j.landing[2] <= 215
		drill := mine4AtDrillRim(j.from) && j.landing[2] >= 30 && j.landing[2] <= 35
		if !j.drop || !cavern && !drill {
			return cmd, false
		}
		decision := p.World.Command
		move, active := p.jumpCommand(quake.UserCmd{Msec: cmd.Msec})
		decision.MoveSource, decision.MoveLimitReason = "mine4_cavern_drop", p.World.Command.LimitReason
		if drill {
			decision.MoveSource = "mine4_drill_drop"
		}
		decision.Skill = "walk_off"
		p.World.Command = decision
		return copyRouteMovement(cmd, move, s), active
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if d.State == mine4RailRideState {
		if s.OnGround && z >= 382 && y >= -330 {
			target := quake.Vec3{-1515, y, 378}
			if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "mine4_cart_dismount", 150); ok {
				return move, true
			}
		}
		if cart, aboard := p.mine4OnCart(s); s.OnGround && aboard && quake.Horizontal(s.Self, cart.Origin) > 12 {
			target := cart.Origin
			if math.Abs(y-target[1]) < 18 {
				target[1] = y
			}
			if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "mine4_cart_center", 70); ok {
				return move, true
			}
		}
		cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
		p.World.Command.MoveSource = "mine4_cart_ride"
		return cmd, true
	}
	if d.State == mine4DrillTunnelState && p.mine4DrillCleared &&
		x >= 745 && x < 1240 && y >= 388 && y <= 505 && z >= 27 && z <= 60 &&
		s.SelfVelocity[2] >= -80 {
		// Native pmove can briefly report airborne at the seams of the
		// bridge. Keep the supported line instead of letting combat strafe
		// off the deck during the handoff.
		target := quake.Vec3{1250, 434, 32}
		if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "mine4_drill_bridge", 125); ok {
			return move, true
		}
		cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
		p.World.Command.MoveSource = "mine4_drill_bridge_hold"
		return cmd, true
	}
	if !s.OnGround && d.State == mine4DrillApproachState && p.World.Goal == "reach_level_exit" &&
		x >= -278 && x < -170 && y >= -802 && y <= -738 && z >= 211 && z <= 249 {
		// A small downward seam briefly removes the ground flag. Only
		// continue east when the next few steps land on this shelf.
		if s.SelfVelocity[0] > 0 && cmd.Msec == 100 {
			move := worldMove(cmd, s, -156-x, -774-y, 112, true)
			move.Up = 0
			at := s
			for i := 0; i < 4; i++ {
				next, why := p.World.Geometry.ForecastDryStep(at, move)
				if why != "" || next.Self[0] <= at.Self[0] || next.Self[1] < -801 || next.Self[1] > -738 ||
					next.Self[2] < 211 || next.Self[2] > 249 || p.World.Geometry.PlayerTouchesHazard(next.Self) {
					break
				}
				if next.OnGround {
					p.World.Command.MoveSource = "mine4_drill_south_bend"
					p.World.Command.MovePoint = &next.Self
					return move, true
				}
				at = next
			}
		}
	}
	if !s.OnGround || p.World.Goal != "reach_level_exit" {
		return cmd, false
	}
	if d.State == mine4UpperPassageState {
		if target, ok := mine4UpperPassageGoal(s); ok {
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "mine4_upper_passage", 125)
		}
	}
	if d.State == mine4CavernDescentState && x >= -1100 {
		target := mine4CavernRimGoal(s.Self)
		if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "mine4_cavern_rim", 125); ok {
			return move, true
		}
		cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
		p.World.Command.MoveSource = "mine4_cavern_rim_hold"
		return cmd, true
	}
	if d.State == mine4DrillApproachState {
		if x < -462 && z > 190 && z < 280 {
			// Leave room for combat movement before yielding control on the
			// lower shelf. Backing west here can step off the lip again.
			target := quake.Vec3{-453, -557, 212.125}
			if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "mine4_lower_shelf", 125); ok {
				return move, true
			}
			cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
			p.World.Command.MoveSource = "mine4_lower_shelf_hold"
			return cmd, true
		}
		if x >= -278 && x <= -226 && y >= -751 && y <= -574 && z >= 211 && z <= 249 {
			target := quake.Vec3{-267, -771, 216}
			if x > -256 && y > -618 {
				target = quake.Vec3{-260, -617, 217}
			}
			if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "mine4_drill_bend_entry", 115); ok {
				return move, true
			}
		}
		if x >= -278 && x <= -113 && y >= -802 && y <= -738 && z >= 211 && z <= 249 {
			// The entry leg ends near x=-267. Overlap that lane so a
			// single walk command cannot return us to the north AAS edge.
			// Follow the low side of the bend. The diagonal AAS connection
			// points directly into its raised rock at the north edge.
			target := quake.Vec3{-98, -731, 216}
			switch {
			case x < -225:
				target = quake.Vec3{-218, -773, 225}
			case x < -166:
				target = quake.Vec3{-158, -774, 221}
			case x < -122:
				target = quake.Vec3{-113, -758, 237}
			}
			if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "mine4_drill_south_bend", 115); ok {
				return move, true
			}
		}
		if x >= -54 && y >= -685 && y <= -550 && z > 190 && z < 250 {
			target := mine4DrillRimGoal(s.Self)
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "mine4_drill_rim", 125)
		}
		if quake.Distance(s.Self, mine4DrillStand) < 14 {
			// The drill starts on contact with its western button face.
			cmd = worldMove(cmd, s, 188-x, -516-y, 75, true)
			cmd.Up = 0
			p.World.Command.MoveSource = "mine4_drill_button"
			return cmd, true
		}
		if x >= 110 && x <= 430 && y >= -632 && y <= -465 && z >= 28 && z <= 55 {
			target := mine4DrillButtonGoal(s.Self)
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "mine4_drill_button_approach", 130)
		}
	}
	if d.State == mine4DrillTunnelState {
		return p.mine4DrillTunnelMove(s, cmd)
	}
	if d.State == mine4ExitHallState {
		return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, mine4ExitHallGoal(s.Self), "mine4_exit_hall", 150)
	}
	if d.State == mine4ExitLiftApproachState {
		return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, quake.Vec3{2495, 880, 44}, "mine4_exit_lift_approach", 130)
	}
	if d.State == mine4ExitUpperState {
		target := quake.Vec3{2995, 877, 304}
		if math.Abs(y-877) > 24 {
			target = quake.Vec3{x, 877, z}
		}
		return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "mine4_exit_upper_hall", 150)
	}
	if d.State == mine4RailSwitchState {
		target := mine4RailSwitch
		switch {
		case x > -1470:
			target = quake.Vec3{-1484, -1120, -34}
		case x > -1756:
			target = quake.Vec3{-1774, -1120, -47.875}
			if math.Abs(y+1120) > 15 {
				target[0] = x
			}
		case y < -752:
			target = quake.Vec3{-1782, -743, -43.875}
		}
		return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "mine4_rail_switch_approach", 125)
	}
	if d.State == mine4RailBoardState {
		if move, ok := p.mine4BoardCart(s, cmd); ok {
			return move, true
		}
		target := mine4RailBoard
		switch {
		case x < -1756 && math.Abs(y+1120) > 12:
			target = quake.Vec3{-1782, -1120, -47.875}
		case x < -1510 && y <= -1080:
			target = quake.Vec3{-1504, -1120, -46}
		case x > -1560 && y < -760:
			target = quake.Vec3{-1516, -751, z}
		}
		return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "mine4_rail_board_approach", 120)
	}
	return cmd, false
}

func mine4ExitHallActive(at quake.Vec3) bool {
	return at[0] >= 1240 && at[0] <= 1890 && at[1] >= 378 && at[1] <= 535 && at[2] >= 28 && at[2] <= 52
}

func mine4ExitHallGoal(at quake.Vec3) quake.Vec3 {
	if at[0] < 1800 {
		// Align in the middle before climbing the hall's short step.
		if math.Abs(at[1]-444) > 24 {
			return quake.Vec3{at[0], 444, at[2]}
		}
		return quake.Vec3{1810, 445, 40}
	}
	return quake.Vec3{1860, 550, 40}
}

func mine4ExitLiftApproachActive(at quake.Vec3) bool {
	return at[0] >= 1940 && at[0] < 2530 && at[1] >= 790 && at[1] <= 980 && at[2] >= 28 && at[2] <= 58
}

func mine4ExitUpperActive(at quake.Vec3) bool {
	return at[0] >= 2713 && at[0] < 2978 && at[1] >= 750 && at[1] <= 970 && at[2] >= 276 && at[2] <= 328
}

func (p *Planner) mine4ExitElevator(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if p.elevator != nil && (p.elevator.model != 67 || p.World.Command.MoveSource == "elevator") {
		return cmd, false
	}
	for i := p.routeIndex; i+1 < len(p.route); i++ {
		board := p.route[i]
		if board.Model != 67 || board.ElevatorPhase != "board" || p.route[i+1].ElevatorPhase != "exit" {
			continue
		}
		p.routeIndex = i
		decision := p.World.Command
		move := p.elevatorCommand(quake.UserCmd{Msec: cmd.Msec}, board)
		decision.MoveSource = "mine4_exit_lift"
		p.World.Command = decision
		return copyRouteMovement(cmd, move, s), true
	}
	return cmd, false
}

func mine4UpperPassageGoal(s quake.Snapshot) (quake.Vec3, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if x < -1560 || x > -990 || y <= -494 || y > -125 || z < 346 || z > 424 {
		return quake.Vec3{}, false
	}
	// Rejoin the southern passage from the cart deck. The armor floor
	// to the east can collapse into a disconnected lower route.
	switch {
	case y <= -442:
		return quake.Vec3{-1475, -504, 408}, true
	case y <= -376:
		return quake.Vec3{-1466, -452, 408}, true
	case y <= -309:
		return quake.Vec3{-1474, -382, 395}, true
	case x > -1232:
		return quake.Vec3{-1240, y, z}, true
	case x > -1391 || x < -1440 && y > -280:
		return quake.Vec3{-1400, -267, 366}, true
	default:
		return quake.Vec3{-1434, -317, 374}, true
	}
}

func mine4CavernDescentGoal(s quake.Snapshot) (quake.Vec3, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	// The upper cavern connects to the lower shelf via a one-way drop.
	// Routing straight to the level exit from this side fails.
	if x < -1560 || x > -500 || y > -494 || y < -1050 || z < 372 || z > 444 {
		return quake.Vec3{}, false
	}
	return mine4CavernLanding, true
}

func mine4DrillApproachGoal(s quake.Snapshot) (quake.Vec3, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if x < -580 || x > 435 || y < -810 || y > -240 || z < 15 || z > 280 {
		return quake.Vec3{}, false
	}
	return mine4DrillStand, true
}

func (p *Planner) mine4DrillTunnelGoal(s quake.Snapshot) (quake.Vec3, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	blocked := false
	for _, mover := range s.Movers {
		if !mover.SolidKnown {
			continue
		}
		if p.mine4DrillStartedAt == 0 &&
			(mover.Model == 42 && mover.Origin[0] >= 1 || mover.Model == 41 && mover.Angles != (quake.Vec3{})) {
			p.mine4DrillStartedAt = s.Frame
		}
		blocked = blocked || mover.Model >= 29 && mover.Model <= 40 && mover.Solid != 0
	}
	if p.mine4DrillStartedAt == 0 || z < 15 || z > 100 {
		return quake.Vec3{}, false
	}
	if x >= 140 && x <= 440 && y >= -635 && y <= -425 && !blocked && s.Frame-p.mine4DrillStartedAt >= mine4DrillWaitFrames {
		// The beam can still fire after the last slab disappears. Keep
		// the authored drill sequence's clearance delay as well.
		p.mine4DrillCleared = true
	}
	if x < 132 || x >= 1240 || y < -635 || y > 545 || x < 610 && y > -285 ||
		x > 755 && y < 388 {
		return quake.Vec3{}, false
	}
	if !p.mine4DrillCleared {
		return quake.Vec3{174, -548, 32}, true
	}
	return quake.Vec3{1250, 434, 32}, true
}

func (p *Planner) mine4DrillTunnelMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	target := quake.Vec3{404, -533, 36}
	switch {
	case !p.mine4DrillCleared:
		target = mine4DrillButtonGoal(s.Self)
		if x <= 213 {
			// Stop anywhere within the protected pocket. Attempting to
			// hold a single coordinate here can oscillate on the rough floor.
			target = s.Self
			if y > -534 || y < -578 {
				target = quake.Vec3{174, -549, 32}
			}
		}
	case x >= 220 && x < 344 && y > -503:
		target = quake.Vec3{353, y, z}
	case x < 219:
		target = quake.Vec3{223, -583, 32}
	case x < 332:
		target = quake.Vec3{342, -583, 38}
	case x < 394 || x < 450 && math.Abs(y+526) > 26:
	case x < 604:
		target = quake.Vec3{610, -526, 36}
	case x < 651:
		move := worldMove(cmd, s, 652-x, -526-y, 100, true)
		move.Up = -200
		probe := move
		probe.Msec = 100
		return p.mine4DrillCrouch(s, cmd, move, probe)
	case x < 671 && y < 362:
		target = quake.Vec3{680, y, z}
	case y < 386:
		target = quake.Vec3{686, 403, 29}
	default:
		// Commit a full supported step onto the raised bridge edge.
		target = quake.Vec3{1250, 434, 32}
	}
	if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "mine4_drill_tunnel", 145); ok {
		return move, true
	}
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	p.World.Command.MoveSource = "mine4_drill_tunnel_hold"
	return cmd, true
}

func (p *Planner) mine4DrillCrouch(s quake.Snapshot, cmd, move, probe quake.UserCmd) (quake.UserCmd, bool) {
	g := p.World.Geometry
	if prediction := predictCombatGroundStep(s, probe); prediction != nil {
		d := prediction.Displacement
		velocity := quake.Vec3{d[0] * 10, d[1] * 10, -80}
		step, ok := g.StepSlidePlayerWithEntities(s.Self, velocity, .1, true, s.Movers, s.CollisionBodies)
		if ok && step.Position[0] > s.Self[0]+1 {
			// The crouch opening has a short steep bevel where the floor
			// drops by nine units. Check the footing beyond it as well.
			if p.mine4DrillCrouchFooting(s, s.Self, step.Position, velocity) {
				p.World.Command.MoveSource = "mine4_drill_tunnel_duck"
				return move, true
			}
		}
	}
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, -200
	p.World.Command.MoveSource = "mine4_drill_tunnel_duck_hold"
	return cmd, true
}

func (p *Planner) mine4DrillCrouchFooting(s quake.Snapshot, from, at, velocity quake.Vec3) bool {
	g := p.World.Geometry
	for range 2 {
		if g.PlayerTouchesHazard(at) || g.LaserMoveHazard(from, at) {
			return false
		}
		foot := at
		foot[2] -= 18
		support := g.TracePlayerWithEntities(at, foot, true, s.Movers, nil)
		if !support.Valid || support.StartSolid || support.Fraction >= 1 {
			return false
		}
		if support.Normal[2] >= .7 {
			return true
		}
		if at[0] < 625 || at[0] > 634 || support.Normal[2] < .5 {
			return false
		}
		step, ok := g.StepSlidePlayerWithEntities(at, velocity, .1, true, s.Movers, s.CollisionBodies)
		if !ok || step.Position[0] <= at[0]+1 {
			return false
		}
		from, at = at, step.Position
	}
	return false
}

func mine4CavernRimGoal(at quake.Vec3) quake.Vec3 {
	// Follow the bend before approaching the edge. Aiming straight across
	// from the south wall drops into the canyon below the lower shelf.
	switch {
	case at[0] < -1018:
		return quake.Vec3{-1011, -793, 392}
	case at[1] < -749:
		return quake.Vec3{-970, -741, 392}
	case at[1] < -687:
		return quake.Vec3{-934, -680, 392}
	case at[1] < -649:
		return quake.Vec3{-912, -640, 392}
	case at[1] < -607:
		return quake.Vec3{-868, -598, 392}
	case at[0] < -792:
		return quake.Vec3{-785, -566, 392}
	case at[0] < -760:
		return quake.Vec3{-753, -541, 392}
	case at[0] < -728:
		return quake.Vec3{-721, -527, 392}
	case at[0] < -696:
		return quake.Vec3{-690, -520, 392}
	case at[0] < -674:
		return quake.Vec3{-667, -528, 392}
	case at[0] < -650:
		return quake.Vec3{-643, -520, 392}
	case at[0] < -621:
		return quake.Vec3{-615, -519, 392}
	case at[0] < -593:
		return quake.Vec3{-587, -518, 392}
	case at[0] < -566:
		return quake.Vec3{-561, -515, 392}
	default:
		return quake.Vec3{-536, -514, 392}
	}
}

func (p *Planner) planMine4CavernDrop(s quake.Snapshot) bool {
	d := p.World.Campaign
	if s.Map != "mine4" || s.Teammate != nil || d == nil || d.State != mine4CavernDescentState ||
		math.Abs(s.Self[0]+536) > 3 || math.Abs(s.Self[1]+514) > 2 || math.Abs(s.Self[2]-392.125) > 2 {
		return false
	}
	// The far end of the rim overhangs the lower shelf. Use the checked
	// short walk-off here instead of the AAS reach across the open canyon.
	r := []quake.Waypoint{
		{Kind: 7, ToArea: 2998, Position: s.Self},
		{Kind: 7, ToArea: 2998, Position: quake.Vec3{-536, -532, 212.125}},
	}
	// On the mandatory descent the ordinary 25 HP reserve can strand
	// a damaged player indefinitely. Still require a clear landing,
	// at least 15 HP left and no visible fight on the rim.
	return p.planWalkOffRouteWithRisk(r, func(health int16, damage int) bool {
		return affordableDrop(health, damage) || p.Campaign && !campaignConfirmedThreat(s) && len(s.Projectiles) == 0 && damage >= 0 && damage <= 5 && int(health)-damage >= 15
	})
}

func mine4DrillRimGoal(at quake.Vec3) quake.Vec3 {
	switch {
	case at[0] < -23:
		return quake.Vec3{-17, -649, 219}
	case at[0] < 1:
		return quake.Vec3{5, -631, 216}
	case at[0] < 19:
		return quake.Vec3{24, -630, 216}
	case at[0] < 55:
		return quake.Vec3{59, -644, 216}
	case at[0] < 75:
		return quake.Vec3{78, -648, 208}
	case at[0] < 96:
		return quake.Vec3{101, -630, 208}
	case at[1] < -598:
		return quake.Vec3{135, -591, 213}
	default:
		return quake.Vec3{146, -568, 216}
	}
}

func mine4DrillButtonGoal(at quake.Vec3) quake.Vec3 {
	if at[0] > 213 {
		if at[1] > -573 {
			return quake.Vec3{at[0], -584, at[2]}
		}
		return quake.Vec3{181, -584, 32}
	}
	return mine4DrillStand
}

func mine4AtDrillRim(at quake.Vec3) bool {
	return at[0] >= 110 && at[0] <= 166 && at[1] >= -574 && at[1] <= -560 && at[2] >= 207 && at[2] <= 221
}

func (p *Planner) planMine4DrillDrop(s quake.Snapshot) bool {
	if !mine4AtDrillRim(s.Self) {
		return false
	}
	return p.planWalkOffRoute([]quake.Waypoint{
		{Kind: 7, ToArea: 2153, Position: s.Self},
		{Kind: 7, ToArea: 2153, Position: quake.Vec3{157, -553, 32.25}},
	})
}

func (p *Planner) mine4OnCart(s quake.Snapshot) (quake.Mover, bool) {
	if s.Self[0] < -1680 || s.Self[0] > -1563 || s.Self[1] > 45 ||
		p.World.Geometry == nil {
		return quake.Mover{}, false
	}
	g := p.World.Geometry
	below := s.Self
	below[2] -= 3
	for _, mover := range s.Movers {
		if mover.Model < 2 || mover.Model > 7 || !mover.SolidKnown || mover.Solid != 31 || mover.ID == 0 {
			continue
		}
		distance := quake.Horizontal(s.Self, mover.Origin)
		_, supported := g.MoverFooting(mover, s.Self, 2)
		if s.OnGround && (supported || distance <= 48 && g.PlayerMoveClear(s.Self, below) &&
			!g.MoverHullClear(mover, s.Self, below)) {
			p.mine4CartID, p.mine4CartConfirmedAt = mover.ID, s.Frame
			return mover, true
		}
		// A correction on the beveled rim can briefly clear the ground
		// flag. Keep the current cart while its live pose still fits.
		age := s.Frame - p.mine4CartConfirmedAt
		height := s.Self[2] - mover.Origin[2]
		if mover.ID == p.mine4CartID && age >= 0 && age <= 6 && distance <= 58 && height >= 0 && height <= 58 {
			return mover, true
		}
	}
	return quake.Mover{}, false
}

func (p *Planner) mine4BoardCart(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if x < -1560 || x > -1520 || y < -673 || y > -626 || math.Abs(z+55.875) > 5 ||
		math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1]) > 75 || s.Gravity != 800 {
		return cmd, false
	}
	g := p.World.Geometry
	for _, mover := range s.Movers {
		if mover.Model < 2 || mover.Model > 7 || !mover.SolidKnown || mover.Solid != 31 ||
			math.Abs(mover.Origin[0]+1615) > 3 || math.Abs(mover.Origin[1]+698.875) > 12 ||
			math.Abs(mover.Origin[2]+101) > 1 {
			continue
		}
		// At this point the cart follows the straight, level haul at 100 units/sec.
		// Lead its observed pose by the length of the standing jump.
		predicted := mover
		predicted.Origin[1] += 65
		landing := quake.Vec3{predicted.Origin[0] - 10, predicted.Origin[1], z}
		drop, supported := g.MoverFooting(predicted, landing, 36)
		if !supported {
			continue
		}
		landing[2] += .125 - drop
		previous := s.Self
		clear := true
		for i := 1; i <= 8; i++ {
			fraction := float64(i) / 8
			at := s.Self
			for axis := range at {
				at[axis] += fraction * (landing[axis] - at[axis])
			}
			at[2] += 37 * 4 * fraction * (1 - fraction)
			if !g.PlayerMoveClear(previous, at) || g.DoorShotBlocked(s.Movers, previous, at) {
				clear = false
				break
			}
			previous = at
		}
		if clear {
			p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, phase: 2, speed: 300, steerVelocity: true}
			return p.jumpCommand(cmd)
		}
	}
	return cmd, false
}
