package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

var (
	bunk1PoolLiftStand = quake.Vec3{-64, 610, 88.125}
	bunk1PoolLiftDock  = quake.Vec3{64, 602, 88.125}
)

func (p *Planner) bunk1PoolLiftCommand(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.campaignDependency
	if s.Map != "bunk1" || !bunk1ReturnEnabled() || d == nil || d.DoorModel != 79 || !d.ButtonMoved ||
		p.World.Goal != "reach_level_exit" || p.World.Geometry == nil {
		return cmd, false
	}
	if !d.LiftBoarding && !d.LiftBoarded && quake.Distance(s.Self, bunk1PoolLiftDock) > 12 {
		return cmd, false
	}

	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	wait := func(reason string) (quake.UserCmd, bool) {
		p.World.Command = CommandDecision{MoveSource: "elevator", AimSource: "none", LimitReason: reason}
		return cmd, true
	}
	for _, lift := range s.Movers {
		if lift.Model != 79 {
			continue
		}
		if d.LiftBoarded {
			if lift.Origin[2] < -1 || !s.OnGround {
				return wait("bunk1_pool_lift_ride")
			}
			top := quake.Vec3{64, 492, 296.125}
			if s.Self[1] < 502 && math.Abs(s.Self[2]-top[2]) < 4 {
				p.bunk1PoolLiftLanded = true
				p.campaignDependency = nil
				p.routeKnown = false
				return wait("bunk1_pool_lift_landed")
			}
			return p.bunk1SupportedRouteMove(s, cmd, top, "bunk1_pool_lift_exit")
		}
		if lift.Origin[2] > -198 {
			return wait("bunk1_pool_lift_wait_bottom")
		}
		center := quake.Vec3{64, 548, 296.125 + lift.Origin[2]}
		if s.OnGround && quake.Horizontal(s.Self, center) <= 12 {
			if drop, ok := p.World.Geometry.MoverFooting(lift, s.Self, 4); ok && drop <= 4 {
				d.LiftBoarded = true
				return wait("bunk1_pool_lift_boarded")
			}
		}
		d.LiftBoarding = true
		return p.bunk1SupportedRouteMove(s, cmd, center, "bunk1_pool_lift_board")
	}
	return wait("bunk1_pool_lift_unobserved")
}
