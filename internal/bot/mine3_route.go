package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

var mine3BridgeSwitch = quake.Vec3{-472, 312, -483.875}
var mine3FactoryStand = quake.Vec3{-1252, 1438, -527.875}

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

func (p *Planner) mine3BridgeSlopeMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "mine3" || d == nil || d.State != "lower_mine3_access_bridge" ||
		p.World.Geometry == nil || p.World.Goal != "reach_level_exit" || !s.OnGround ||
		s.Health <= 0 || p.jump != nil || p.elevator != nil ||
		x < -319 || x > -268 || y < -2052 || y > -1962 || z < -506 || z > -490 {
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
