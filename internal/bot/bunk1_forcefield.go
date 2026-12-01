package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

func (p *Planner) bunk1ForcefieldDependency(s quake.Snapshot) *CampaignDependency {
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || p.campaignDestination != "ware1" ||
		!p.bunk1ExplosiveCleared || p.bunk1ForcefieldCleared || !s.OnGround || p.Nav == nil ||
		p.World.Geometry == nil || s.Frame < p.campaignDependencyRetry {
		return nil
	}
	stand := quake.Vec3{-1342, 1092, 24.125}
	if quake.Horizontal(s.Self, stand) > 280 || math.Abs(s.Self[2]-stand[2]) > 12 {
		return nil
	}
	g := p.World.Geometry
	var field, button quake.MapEntity
	for _, e := range g.Entities {
		switch {
		case e.Model == 139 && e.Class == "func_wall" && e.TargetName == "t21":
			field = e
		case e.Model == 149 && e.Class == "func_button" && e.Health > 0 && e.Wait < 0:
			button = e
		}
	}
	if field.Model == 0 || button.Model == 0 || field.TargetName != button.Target {
		return nil
	}
	for _, live := range s.Movers {
		if live.Model == field.Model && (!live.SolidKnown || live.Solid != 0) {
			return &CampaignDependency{State: "approach_activation", DoorModel: field.Model,
				Activation: quake.Activation{Trigger: button, Chain: []quake.MapEntity{button, field}},
				Goal:       stand, ProbeFrom: s.Self, ProbeTo: stand, initial: live.Origin, started: s.Frame}
		}
	}
	return nil
}

func (p *Planner) bunk1ForcefieldButton(s quake.Snapshot) *buttonTask {
	d := p.campaignDependency
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || p.World.Goal != "reach_level_exit" ||
		!s.OnGround || s.Frame < p.buttonCooldown || d == nil || d.DoorModel != 139 || d.ButtonMoved ||
		quake.Horizontal(s.Self, d.Goal) > 10 || math.Abs(s.Self[2]-d.Goal[2]) > 4 {
		return nil
	}
	for _, live := range s.Movers {
		if live.Model == d.Activation.Trigger.Model && live.Origin == d.Activation.Trigger.Origin {
			return &buttonTask{action: "shoot", campaign: true, buttonModel: live.Model, doorModel: d.DoorModel,
				buttonInitial: live.Origin, initial: d.initial, chain: d.Activation.Chain,
				stand: d.Goal, phase: "shoot", aimSince: s.Frame, started: s.Frame}
		}
	}
	return nil
}

func (p *Planner) bunk1ForcefieldApproach(s quake.Snapshot) ([]quake.Waypoint, bool) {
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || p.campaignDestination != "ware1" ||
		!p.bunk1ForcefieldCleared || p.bunk1ForcefieldCrossed || p.campaignDependency != nil ||
		p.Nav == nil || math.Abs(s.Self[2]-24.125) > 4 {
		return nil, false
	}
	return p.Nav.Route(s.Self, quake.Vec3{-1210, 1008, 24.125})
}

func (p *Planner) bunk1ForcefieldCross(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || !p.bunk1ForcefieldCleared || p.bunk1ForcefieldCrossed ||
		p.World.Goal != "reach_level_exit" || p.campaignDependency != nil || p.jump != nil ||
		s.Self[0] < -1240 || s.Self[0] > -1064 || s.Self[1] < 975 || s.Self[1] > 1037 ||
		s.Self[2] < -44 || s.Self[2] > 28 {
		return cmd, false
	}
	if s.OnGround && s.Self[0] >= -1084 && s.Self[2] <= -35 {
		p.bunk1ForcefieldCrossed = true
		p.routeKnown = false
		p.World.Command = CommandDecision{MoveSource: "none", AimSource: "none", LimitReason: "bunk1_forcefield_crossed"}
		return cmd, true
	}
	return p.bunk1SupportedRouteMove(s, cmd, quake.Vec3{-1080, 1008, -39.875}, "bunk1_forcefield_cross")
}

var (
	bunk1CrateLiftButtonStand = quake.Vec3{-1560, 1824, -103.875}
	bunk1DescentButtonStand   = quake.Vec3{-2216, 1824, 296.125}
	bunk1DescentLip           = quake.Vec3{-2308, 1920, 296.125}
	bunk1DescentPlatform      = quake.Vec3{-2368, 1920, 296.125}
	bunk1LavaBridgeEntry      = quake.Vec3{-2072, 2304, 24.125}
	bunk1LavaBridgeExit       = quake.Vec3{-1518, 2304, 88.125}
	bunk1PoolButtonStand      = quake.Vec3{-1320, 1280, 88.125}
)

func (p *Planner) bunk1CrateRoomGoal(s quake.Snapshot) (quake.Vec3, bool) {
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || p.campaignDestination != "ware1" ||
		!p.bunk1ForcefieldCrossed || p.campaignDependency != nil {
		return quake.Vec3{}, false
	}
	if s.OnGround && s.Self[0] < -2100 && s.Self[1] > 1300 && s.Self[1] < 1660 &&
		(s.Self[2] < -100 || math.Abs(s.Self[2]-24.125) <= 8) {
		p.bunk1CrateRoomReached = true
	}
	if p.World.Goal != "reach_level_exit" {
		return quake.Vec3{}, false
	}
	if p.bunk1LavaBridgeCrossed {
		if p.bunk1PoolLiftLanded {
			return quake.Vec3{}, false
		}
		if p.bunk1PoolButtonPressed {
			return bunk1PoolLiftStand, true
		}
		return bunk1PoolButtonStand, true
	}
	if p.bunk1DescentLanded {
		return bunk1LavaBridgeEntry, true
	}
	if p.bunk1DescentDoorOpened {
		return bunk1DescentLip, true
	}
	if p.bunk1CrateLiftOpened {
		return bunk1DescentButtonStand, true
	}
	if p.bunk1CrateRoomReached {
		return bunk1CrateLiftButtonStand, true
	}
	// The stock route past the blasted wall enters the crate room at floor
	// level. The ladder shortcut in the AAS ends underneath a locked hatch.
	return quake.Vec3{-2184, 1536, 24.125}, true
}

func (p *Planner) bunk1LavaBridgeCommand(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || !p.bunk1DescentLanded || p.bunk1LavaBridgeCrossed ||
		p.World.Goal != "reach_level_exit" || p.jump != nil || p.World.Geometry == nil ||
		s.Self[0] < -2080 || s.Self[0] > -1500 || math.Abs(s.Self[1]-2304) > 18 || s.Self[2] < 20 {
		return cmd, false
	}
	if s.OnGround && s.Self[0] >= -1534 && math.Abs(s.Self[2]-bunk1LavaBridgeExit[2]) < 4 {
		p.bunk1LavaBridgeCrossed = true
		p.routeKnown = false
		return cmd, true
	}
	for _, bridge := range s.Movers {
		if bridge.Model == 30 && bridge.Origin == (quake.Vec3{}) {
			return p.bunk1SupportedRouteMove(s, cmd, bunk1LavaBridgeExit, "bunk1_lava_bridge_cross")
		}
	}
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	p.World.Command = CommandDecision{MoveSource: "none", AimSource: "none", LimitReason: "bunk1_lava_bridge_wait"}
	return cmd, true
}

func (p *Planner) bunk1PoolCrateCommand(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g := p.World.Geometry
	if !p.bunk1PoolButtonPressed || s.Map != "bunk1" || p.World.Goal != "reach_level_exit" || p.jump != nil ||
		g == nil || !s.OnGround || s.Self[0] < -720 || s.Self[0] > -646 || s.Self[1] < 1280 || s.Self[1] > 1344 ||
		s.Self[2] < -12 || s.Self[2] > 18 {
		return cmd, false
	}
	// The moving crate has no AAS area at its deck height. Use the clear
	// diagonal into the water reach on its east side.
	from := s.Self
	from[2] += 2
	to := quake.Vec3{-607, 1386, from[2]}
	trace := g.TracePlayerWithEntities(from, to, false, s.Movers, s.CollisionBodies)
	if !trace.Valid || trace.StartSolid || trace.Fraction < 1 || g.PlayerTouchesHazard(to) {
		return cmd, false
	}
	move := worldMove(cmd, s, to[0]-s.Self[0], to[1]-s.Self[1], 200, false)
	move.Up = 0
	p.World.Command = CommandDecision{MoveSource: "route", AimSource: "route", LimitReason: "bunk1_pool_crate_exit"}
	return move, true
}

func (p *Planner) bunk1DescentCommand(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || !p.bunk1DescentDoorOpened || p.bunk1DescentLanded ||
		p.World.Goal != "reach_level_exit" || p.jump != nil || p.World.Geometry == nil ||
		s.Self[0] > -2296 || s.Self[0] < -2410 || math.Abs(s.Self[1]-bunk1DescentLip[1]) > 30 {
		return cmd, false
	}
	for _, lift := range s.Movers {
		if lift.Model != 59 {
			continue
		}
		floor := bunk1DescentPlatform[2] + lift.Origin[2]
		if s.Self[0] <= -2346 && math.Abs(s.Self[2]-floor) <= 32 {
			if s.OnGround && lift.Origin[2] <= -270 && math.Abs(s.Self[2]-floor) <= 3 {
				p.bunk1DescentLanded = true
				p.routeKnown = false
			}
			cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
			p.World.Command = CommandDecision{MoveSource: "elevator", AimSource: "none", LimitReason: "bunk1_descent_ride"}
			return cmd, true
		}
		if s.Self[2]-floor >= 0 && s.Self[2]-floor <= 60 {
			across := bunk1DescentPlatform
			across[2] = s.Self[2]
			g := p.World.Geometry
			trace := g.TracePlayerWithEntities(s.Self, across, false, s.Movers, s.CollisionBodies)
			below := across
			below[2] = floor - 4
			support := g.TracePlayerWithEntities(across, below, false, s.Movers, s.CollisionBodies)
			if trace.Valid && !trace.StartSolid && trace.Fraction == 1 && support.Valid && !support.StartSolid &&
				support.Fraction < 1 && support.Normal[2] >= .7 && !g.PlayerTouchesHazard(support.End) {
				move := worldMove(cmd, s, across[0]-s.Self[0], across[1]-s.Self[1], 260, false)
				move.Up = 0
				p.World.Command = CommandDecision{MoveSource: "elevator", AimSource: "route", LimitReason: "bunk1_descent_board"}
				return move, true
			}
		}
		break
	}
	return cmd, false
}

func (p *Planner) bunk1RouteButtonDependency(s quake.Snapshot) *CampaignDependency {
	g := p.World.Geometry
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || p.campaignDestination != "ware1" ||
		!p.bunk1CrateRoomReached || p.bunk1PoolLiftLanded || !s.OnGround || g == nil ||
		s.Frame < p.campaignDependencyRetry {
		return nil
	}
	stand, doorModel, buttonModel := bunk1CrateLiftButtonStand, 63, 65
	from, to := quake.Vec3{-1550, 1920, -103.875}, quake.Vec3{-1466, 1920, -103.875}
	if p.bunk1PoolButtonPressed {
		stand, doorModel, buttonModel = bunk1PoolLiftStand, 79, 80
		from, to = stand, stand
	} else if p.bunk1LavaBridgeCrossed {
		stand, doorModel, buttonModel = bunk1PoolButtonStand, 107, 106
		from, to = quake.Vec3{-270, 1344, 88.125}, quake.Vec3{-180, 1344, 88.125}
	} else if p.bunk1DescentDoorOpened {
		return nil
	} else if p.bunk1CrateLiftOpened {
		stand, doorModel, buttonModel = bunk1DescentButtonStand, 66, 58
		from, to = quake.Vec3{-2224, 1920, 296.125}, quake.Vec3{-2320, 1920, 296.125}
	}
	if quake.Distance(s.Self, stand) > 24 {
		return nil
	}
	button, mode, ok := g.ButtonForDoor(doorModel)
	if !ok || mode != "touch" || button.Model != buttonModel {
		return nil
	}
	for _, mover := range s.Movers {
		observedModel := doorModel
		if doorModel == 107 {
			observedModel = buttonModel
		}
		if mover.Model == observedModel && mover.Origin == (quake.Vec3{}) {
			return &CampaignDependency{State: "approach_activation", DoorModel: doorModel,
				Activation: quake.Activation{Trigger: button, Chain: g.ButtonDoorChain(button.Model, doorModel)},
				Goal:       stand, ProbeFrom: from, ProbeTo: to, started: s.Frame}
		}
	}
	return nil
}

func bunk1RouteButtonDoor(s quake.Snapshot, d *CampaignDependency) bool {
	return s.Map == "bunk1" && bunk1ReturnEnabled() &&
		(d.DoorModel == 63 && d.Activation.Trigger.Model == 65 || d.DoorModel == 66 && d.Activation.Trigger.Model == 58 ||
			d.DoorModel == 107 && d.Activation.Trigger.Model == 106)
}

func (p *Planner) bunk1RouteButtonConfirmed(s quake.Snapshot, d *CampaignDependency) bool {
	if !bunk1RouteButtonDoor(s, d) || !d.ButtonMoved || p.World.Geometry == nil {
		return false
	}
	if d.DoorModel == 107 {
		// The door is across the pool and outside the button's PVS. The
		// movement guard will check the live door hulls near the gate.
		return true
	}
	left, right := false, false
	for _, mover := range s.Movers {
		switch mover.Model {
		case d.DoorModel:
			left = p.World.Geometry.MoverHullClear(mover, d.ProbeFrom, d.ProbeTo)
		case d.DoorModel + 1:
			right = p.World.Geometry.MoverHullClear(mover, d.ProbeFrom, d.ProbeTo)
		}
	}
	return left && right
}
