package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

var mine3BridgeSwitch = quake.Vec3{-472, 312, -483.875}
var mine3FactoryStand = quake.Vec3{-1252, 1438, -527.875}

// The upper and lower halves of the drilling area share a BSP. The
// campaign route returns through different named transitions between them.
func (p *Planner) drillingAreaExitModel(current, next string) int {
	if p.campaignUnitTrip != nil || len(p.CampaignRoute) == 0 {
		return 0
	}
	index := p.campaignRouteIndex
	switch {
	case current == "mine3" && next == "mine2" &&
		index+2 < len(p.CampaignRoute) && p.CampaignRoute[index+2] == "mine3":
		return 42
	case current == "mine2" && next == "mine3":
		if index+2 < len(p.CampaignRoute) && p.CampaignRoute[index+2] == "mine4" {
			return 44
		}
		if index+2 < len(p.CampaignRoute) && p.CampaignRoute[index+2] == "mine2" {
			return 45
		}
	case current == "mine3" && next == "mine4" &&
		(index > 0 && p.CampaignRoute[index-1] == "mine2" ||
			index+2 < len(p.CampaignRoute) && p.CampaignRoute[index+2] == "mine3"):
		return 41
	}
	return 0
}

func (p *Planner) mine3ReturnUnwanted(s quake.Snapshot) bool {
	return s.Map == "mine3" && p.campaignUnitTrip == nil &&
		(p.campaignDestination == "fact1" ||
			p.campaignDestination == "mine2" && p.drillingAreaExitModel("mine3", "mine2") == 42 && !p.mine3BridgeLowered)
}

func (p *Planner) mine3ResourceTouchesReturn(s quake.Snapshot, at quake.Vec3) bool {
	if !p.mine3ReturnUnwanted(s) {
		return false
	}
	for _, exit := range p.World.Geometry.Exits() {
		if exit.Destination == "mine2$mine3b" &&
			at[0]+16 >= exit.Min[0] && at[0]-16 <= exit.Max[0] &&
			at[1]+16 >= exit.Min[1] && at[1]-16 <= exit.Max[1] &&
			at[2]+32 >= exit.Min[2] && at[2]-24 <= exit.Max[2] {
			return true
		}
	}
	return false
}

func (p *Planner) guardMine3ReturnExit(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !p.mine3ReturnUnwanted(s) ||
		!p.World.Geometry.HasCollision() || s.Health <= 0 ||
		x < -820 || x > -691 || y > -2770 || z < -375 || z > -310 {
		return cmd
	}
	// Rejoin the arrival gallery past the AAS jump that points into the return trigger.
	const source = "mine3_return_exit_egress"
	cmd.Up = 0
	if !s.OnGround {
		p.World.Command.MoveSource = source
		return worldMove(cmd, s, 0, 1, 180, true)
	}
	if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, quake.Vec3{x, -2752, z}, source, 145); ok {
		return move
	}
	cmd.Forward, cmd.Side = 0, 0
	p.World.Command.MoveSource = source
	return cmd
}

func (p *Planner) mine3AtFactoryElevator(s quake.Snapshot) bool {
	if !s.OnGround || quake.Horizontal(s.Self, mine3FactoryStand) > 68 ||
		math.Abs(s.Self[2]+509.875) > 3 {
		return false
	}
	for _, mover := range s.Movers {
		if mover.Model == 44 && mover.SolidKnown && mover.Solid == 31 && mover.Origin == (quake.Vec3{}) {
			// A restored game can already be on the elevator, outside
			// visibility of the bridge lever and its permanent state.
			_, supported := p.World.Geometry.MoverFooting(mover, s.Self, 2)
			return supported
		}
	}
	return false
}

func (p *Planner) mine3BridgeGoal(s quake.Snapshot) (quake.Vec3, bool) {
	if !p.mine3BridgeLowered {
		var leverTurned, bridgeFlat bool
		for _, mover := range s.Movers {
			if !mover.SolidKnown || mover.Solid != 31 {
				continue
			}
			switch mover.Model {
			case 20:
				leverTurned = math.Abs(math.Remainder(mover.Angles[0], 360)) >= 87
			case 55:
				bridgeFlat = math.Abs(math.Remainder(mover.Angles[2], 360)) <= 3
			}
		}
		p.mine3BridgeLowered = leverTurned && bridgeFlat
	}
	return mine3BridgeSwitch, !p.mine3BridgeLowered
}

func (p *Planner) mine3BridgeWaterExit(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d, g := p.World.Campaign, p.World.Geometry
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "mine3" || d == nil || d.State != "lower_mine3_access_bridge" ||
		s.Teammate != nil || s.Health <= 0 || !g.HasCollision() ||
		x < -462 || x > -409 || y < -40 || y > 18 || z < -692 || z > -592 {
		return cmd, false
	}
	const waterJump = 8
	if s.PMFlags&waterJump != 0 {
		p.World.Command.MoveSource = "mine3_bridge_water_jump"
		return cmd, true
	}
	foot := quake.Vec3{x, y, z - 23}
	water, ok := g.StaticPointContents(foot)
	if !ok || water&32 == 0 || water&24 != 0 {
		return cmd, false
	}
	// Native pmove checks a point 30 units forward for the lip. Face it
	// squarely and keep the torso submerged until that check can start
	// a water jump. Holding jump at the surface only bobs against it.
	cmd.Yaw = -s.DeltaAngles[1]
	cmd.Pitch = -s.DeltaAngles[0]
	cmd.Forward = 145
	cmd.Side = int16(math.Round(max(-90, min(90, y*8-s.SelfVelocity[1]*.5))))
	cmd.Up = int16(math.Round(max(-145, min(190, 62+(-640-z)*9-s.SelfVelocity[2]*.55))))
	cmd.Buttons &^= 1
	p.World.Command.MoveSource = "mine3_bridge_water_jump"
	p.World.Command.AimSource = "route"
	return cmd, true
}

func (p *Planner) mine3BridgeLadder(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d, g := p.World.Campaign, p.World.Geometry
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "mine3" || d == nil || d.State != "lower_mine3_access_bridge" ||
		s.Teammate != nil || s.Health <= 0 || !g.HasCollision() ||
		x < -432 || x > -395 || y < -61 || y > 18 || z < -590 || z > -486 {
		return cmd, false
	}
	if z > -532 {
		// The ladder ends one high step below the walk. Check the rise,
		// crossing and landing before jumping off the top rung.
		if z > -507 && s.OnGround {
			return cmd, false
		}
		rise := quake.Vec3{x, y, max(z, -496)}
		top := quake.Vec3{-388, y, rise[2]}
		for _, line := range [][2]quake.Vec3{{s.Self, rise}, {rise, top}} {
			trace := g.TracePlayerWithEntities(line[0], line[1], false, s.Movers, s.CollisionBodies)
			if !trace.Valid || trace.StartSolid || trace.Fraction < 1 {
				return cmd, false
			}
		}
		landing := g.TracePlayerWithEntities(top, quake.Vec3{top[0], y, -509}, false, s.Movers, s.CollisionBodies)
		if !landing.Valid || landing.StartSolid || landing.Fraction == 1 || landing.Normal[2] < .7 {
			return cmd, false
		}
		cmd.Up = 400
		p.World.Command.MoveSource = "mine3_bridge_ladder_step"
		return worldMove(cmd, s, 1, 0, 170, true), true
	}
	// The ladder brush is centered at y=-16. The shelf to the south
	// clips the standing hull above z=-576.
	cmd.Yaw = -s.DeltaAngles[1]
	cmd.Pitch = -8192 - s.DeltaAngles[0]
	cmd.Forward, cmd.Side, cmd.Up = 150, 0, 0
	if math.Abs(y+16) > 6 {
		next := quake.Vec3{x, y + max(-8, min(8, -16-y)), z}
		trace := g.TracePlayerWithEntities(s.Self, next, false, s.Movers, s.CollisionBodies)
		if !trace.Valid || trace.StartSolid || trace.Fraction < 1 {
			return cmd, false
		}
		cmd.Forward = 0
		cmd.Side = int16(math.Round(max(-100, min(100, (y+16)*9-s.SelfVelocity[1]*.5))))
	}
	cmd.Buttons &^= 1
	p.World.Command.MoveSource = "mine3_bridge_ladder"
	p.World.Command.AimSource = "route"
	return cmd, true
}

func (p *Planner) mine3BridgeReturnDrop(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d, g := p.World.Campaign, p.World.Geometry
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "mine3" || d == nil || !p.mine3BridgeLowered ||
		(d.State != "approach_mine3_factory_elevator" && d.State != "return_mine3_to_borehole") ||
		p.World.Goal != "reach_level_exit" || s.Teammate != nil || s.Health <= 0 || !g.HasCollision() ||
		x < -426.5 || x > -403 || y < -30 || y > 2 || math.Abs(z+504) > 3 || !s.OnGround {
		return cmd, false
	}
	// Drop onto the shelf below the upper walk. The swung-up platform
	// cuts across the straight line to the canal farther west.
	lip := quake.Vec3{-426.75, -16, z}
	approach := g.TracePlayerWithEntities(s.Self, lip, false, s.Movers, s.CollisionBodies)
	landing := g.TracePlayerWithEntities(lip, quake.Vec3{lip[0], lip[1], -600}, false, s.Movers, s.CollisionBodies)
	if !approach.Valid || approach.StartSolid || approach.Fraction < 1 ||
		!landing.Valid || landing.StartSolid || landing.Fraction == 1 || landing.Normal[2] < .7 ||
		math.Abs(landing.End[2]+592) > 4 {
		return cmd, false
	}
	cmd.Up = 0
	p.World.Command.MoveSource = "mine3_bridge_return_drop"
	return worldMove(cmd, s, -24, lip[1]-y, 155, true), true
}

func (p *Planner) mine3BridgeSwim(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d, g := p.World.Campaign, p.World.Geometry
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	route := p.World.Route
	if s.Map != "mine3" || d == nil ||
		(d.State != "lower_mine3_access_bridge" && d.State != "approach_mine3_factory_elevator" && d.State != "return_mine3_to_borehole") ||
		s.Teammate != nil || s.Health <= 0 || !g.HasCollision() ||
		x < -857 || x > -460 || y < -90 || y > 172 || z > -620 ||
		len(route) == 0 || route[0].Kind != 8 {
		return cmd, false
	}
	water, ok := g.StaticPointContents(s.Self)
	if !ok || water&32 == 0 || water&24 != 0 {
		return cmd, false
	}
	target := route[0].Position
	if quake.Distance(s.Self, target) < 10 && len(route) > 1 && route[1].Kind == 8 {
		target = route[1].Position
	}
	if d.State == "lower_mine3_access_bridge" && x >= -670 && x <= -642 && y >= 92 && y <= 118 {
		// The shelf at the pool entrance blocks a diagonal dive. Clear
		// its north-facing wall at the current depth, or dive below it.
		switch {
		case z > -668:
			target = quake.Vec3{x, 76, z}
		case z > -728:
			target = quake.Vec3{x, y, -740}
		}
	}
	delta := quake.Vec3{target[0] - x, target[1] - y, target[2] - z}
	distance := quake.Distance(s.Self, target)
	if distance < 3 {
		return cmd, false
	}
	probe := s.Self
	for axis := range probe {
		probe[axis] += delta[axis] * min(1, 12/distance)
	}
	trace := g.TracePlayerWithEntities(s.Self, probe, false, s.Movers, s.CollisionBodies)
	if !trace.Valid || trace.StartSolid || trace.Fraction < 1 || g.PlayerTouchesHazard(probe) {
		return cmd, false
	}
	move, ok := swimToward(s, cmd, delta, min(160/distance, 9))
	if !ok {
		return cmd, false
	}
	p.World.Command.MoveSource = "mine3_bridge_swim"
	return move, true
}

func (p *Planner) mine3EntryLip(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "mine3" || d == nil || d.State != "lower_mine3_access_bridge" ||
		p.World.Goal != "reach_level_exit" || p.World.Geometry == nil || !s.OnGround ||
		s.Health <= 0 || p.jump != nil || campaignConfirmedThreat(s) ||
		x < -695 || x > -648 || y < -2612 || y > -2588 || z < -362 || z > -331 {
		return cmd, false
	}
	// Cross on the lower side of the sloped lip instead of climbing into the drop reach.
	target := quake.Vec3{-645, -2598, -359.875}
	if y < -2599 {
		target = quake.Vec3{x, -2598, z}
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "mine3_entry_lip", 95)
}

func (p *Planner) mine3BridgeSlopeMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "mine3" || d == nil || d.State != "lower_mine3_access_bridge" ||
		p.World.Geometry == nil || p.World.Goal != "reach_level_exit" || !s.OnGround ||
		s.Health <= 0 || p.jump != nil || p.elevator != nil ||
		x < -319 || x > -268 || y < -2071 || y > -1962 || z < -506 || z > -490 {
		return cmd, false
	}
	// The AAS walking reach clips the sloped wall with the standing
	// hull. Move east before following the supported north-up slope.
	target := quake.Vec3{-286, -1957, -498}
	if x < -300 && y < -2005 {
		target = quake.Vec3{-293, -2011, -499}
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "mine3_bridge_slope_rejoin", 100)
}

func (p *Planner) mine3BridgeStairDescent(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "mine3" || d == nil || d.State != "lower_mine3_access_bridge" ||
		p.World.Geometry == nil || p.World.Goal != "reach_level_exit" || !s.OnGround ||
		s.Health <= 0 || p.jump != nil || p.elevator != nil ||
		x < -423 || x > -340 || y < -2190 || y > -2088 || z < -443 || z > -386 {
		return cmd, false
	}
	// Each tread is supported, even where tracing directly to the lower AAS point loses the floor.
	target := quake.Vec3{-417, -2084, -439.875}
	if y < -2118 {
		target = quake.Vec3{x, -2116, -423.875}
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "mine3_bridge_stair_descent", 95)
}

func (p *Planner) mine3FactoryLiftApproach(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "mine3" || d == nil || d.State != "approach_mine3_factory_elevator" ||
		p.World.Goal != "reach_level_exit" || s.Teammate != nil || !s.OnGround || s.Health <= 0 ||
		p.jump != nil || p.elevator != nil || x < -1272 || x > -1142 || y < 1288 || y > 1456 ||
		math.Abs(z+512) > 4 {
		return cmd, false
	}
	// The lift's east wall blocks the direct AAS reach. Cross through the
	// open end of the corridor before turning north onto the platform.
	target := quake.Vec3{-1252, 1314, z}
	if x <= -1243 {
		if quake.Horizontal(s.Self, mine3FactoryStand) <= 29 {
			return cmd, false
		}
		target[1] = mine3FactoryStand[1]
	} else if y > 1320 {
		target[0] = x
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "mine3_factory_lift_approach", 115)
}

func (p *Planner) mine3TouchFactoryButton(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d, g := p.World.Campaign, p.World.Geometry
	if s.Map != "mine3" || d == nil || d.State != "approach_mine3_factory_elevator" || g == nil ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 ||
		p.jump != nil || p.elevator != nil || quake.Horizontal(s.Self, mine3FactoryStand) > 32 ||
		s.Self[2] < -530 || s.Self[2] > -507 {
		return cmd, false
	}
	return p.campaignTouchButtonModel(s, cmd, 45, "mine3_factory_elevator_button", true)
}
