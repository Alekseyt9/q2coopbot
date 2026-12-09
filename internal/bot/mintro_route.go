package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

var mintroStairApproach = quake.Vec3{-1280, -272, 712.125}

func (p *Planner) mintroSouthCorridorMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "mintro" || d == nil || d.State != "approach_mintro_stairs" ||
		p.World.Geometry == nil || p.World.Goal != "reach_level_exit" || !s.OnGround ||
		s.Health <= 0 || p.jump != nil || p.elevator != nil ||
		x < -686 || x > -460 || y < -2456 || y > -2388 || z < 638 || z > 649 {
		return cmd, false
	}
	// Clear the inside corner before turning west across the low step.
	target := quake.Vec3{-696, -2440, z}
	if math.Abs(y-target[1]) > 5 {
		target[0] = x
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "mintro_south_corridor", 110)
}

func (p *Planner) mintroSouthLedgeDescent(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "mintro" || d == nil || d.State != "approach_mintro_stairs" ||
		p.World.Goal != "reach_level_exit" || p.World.Geometry == nil || !s.OnGround ||
		s.Health <= 0 || p.jump != nil || campaignConfirmedThreat(s) ||
		x < -744 || x > -648 || y < -2290 || y > -2178 || z < 647 || z > 670 {
		return cmd, false
	}
	// Follow the sloped wall, then turn west into the lower corridor.
	target := quake.Vec3{-722, -2259, 648.125}
	switch {
	case x <= -716 && y < -2251:
		target = quake.Vec3{-735, -2298, 648.125}
		if x > -727 {
			target[1] = y
		}
	case y > -2244 && x < -677:
		target = quake.Vec3{-685, -2260, 652}
	case x > -674:
		target = quake.Vec3{-678, -2248, 654}
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "mintro_south_ledge_descent", 95)
}

func (p *Planner) mintroUpperGalleryDescent(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "mintro" || d == nil || d.State != "approach_exit" ||
		p.World.Goal != "reach_level_exit" || p.World.Geometry == nil || !s.OnGround ||
		s.Health <= 0 || p.jump != nil || campaignConfirmedThreat(s) {
		return cmd, false
	}
	const source = "mintro_upper_gallery_descent"
	if x >= -1790 && x <= -1730 {
		// Keep to the centre of each northbound flight until the floor levels out.
		if y >= 415 && y <= 750 && z >= 630 && z < 800 {
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, quake.Vec3{-1760, 770, 632.125}, source, 95)
		}
		if y >= 800 && y < 985 && z >= 552 && z <= 634 {
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, quake.Vec3{-1760, 995, 552.125}, source, 95)
		}
	}
	if x < -1860 || x > -1778 || y < 438 || y > 498 || z < 775 || z > 800 {
		return cmd, false
	}
	// The AAS waypoint crosses the edge at an angle. Align with the supported tread first.
	target := quake.Vec3{-1774, 464, 776.125}
	if x < -1828 && math.Abs(y-464) > 5 {
		target = quake.Vec3{-1836, 464, 792.125}
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, source, 100)
}

func (p *Planner) mintroExitRamp(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "mintro" || d == nil || d.State != "approach_exit" || d.Exit == nil || d.Exit.Model != 20 ||
		p.World.Goal != "reach_level_exit" || p.World.Geometry == nil || !s.OnGround ||
		s.Health <= 0 || p.jump != nil || campaignConfirmedThreat(s) ||
		x < d.Exit.Min[0]-12 || x > -2510 || y < 1350 || y > 1417 || z < 471 || z > 512 {
		return cmd, false
	}
	const source = "mintro_exit_ramp"
	// Align on the ramp instead of walking into the lip of the AAS drop reach.
	target := quake.Vec3{d.Exit.Center[0], 1392, 472.125}
	if x > -2536 && y < 1388 {
		target = quake.Vec3{-2529, 1392, 488.125}
	}
	if x > -2700 {
		return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, source, 95)
	}
	// This trigger_multiple has angle 180 and only accepts a west-facing player.
	cmd.Yaw = quake.YawTo(s.Self, quake.Vec3{x - 1, y, z}, s.DeltaAngles[1])
	if x <= d.Exit.Max[0]+4 {
		cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
		p.World.Command = CommandDecision{MoveSource: source, AimSource: "route"}
		return cmd, true
	}
	move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, source, 95)
	if ok {
		p.World.Command.AimSource = "route"
	}
	return move, ok
}

func (p *Planner) mintroGalleryDoorCorner(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "mintro" || d == nil || d.State != "approach_mintro_stairs" ||
		p.World.Goal != "reach_level_exit" || p.World.Geometry == nil || p.jump != nil ||
		!s.OnGround || s.Health <= 0 || campaignConfirmedThreat(s) ||
		x < -1283 || x > -1250 || y < -1660 || y > -1536 || math.Abs(z-712.125) > 2 {
		return cmd, false
	}
	for _, mover := range s.Movers {
		if mover.Model == 6 && mover.SolidKnown && mover.Solid == 31 && mover.Origin == (quake.Vec3{}) {
			// The closed brush protrudes into the route. Move west to clear it before continuing north.
			target := quake.Vec3{-1287, math.Max(y, -1570), z}
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "mintro_gallery_door_corner", 100)
		}
	}
	return cmd, false
}

func mintroStairsReady(s quake.Snapshot) bool {
	var ready [4]bool
	for _, mover := range s.Movers {
		switch mover.Model {
		case 32:
			ready[0] = mover.Origin[1] <= -119
		case 34:
			ready[1] = mover.Origin[1] <= -87
		case 35:
			ready[2] = mover.Origin[1] <= -55
		case 36:
			ready[3] = mover.Origin[1] <= -23
		}
	}
	return ready[0] && ready[1] && ready[2] && ready[3]
}

func (p *Planner) mintroStairButton(s quake.Snapshot) *buttonTask {
	d, g := p.World.Campaign, p.World.Geometry
	if s.Map != "mintro" || d == nil || d.State != "approach_mintro_stairs" || g == nil ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 ||
		quake.Distance(s.Self, mintroStairApproach) > 22 || campaignConfirmedThreat(s) ||
		mintroStairsReady(s) || s.Frame < p.buttonCooldown {
		return nil
	}
	button, action, ok := g.ButtonForDoor(32)
	if !ok || action != "shoot" || button.Model != 33 {
		return nil
	}
	return &buttonTask{campaign: true, action: action, phase: "shoot", buttonModel: 33, doorModel: 32,
		buttonInitial: button.Origin, started: s.Frame, aimSince: s.Frame, stand: mintroStairApproach,
		probeFrom: s.Self, probeTo: quake.Vec3{-1280, -120, 792.125}, chain: g.ButtonDoorChain(33, 32)}
}

func (p *Planner) mintroStairWalk(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "mintro" || d == nil || d.State != "approach_mintro_stairs" || p.World.Geometry == nil ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 || p.jump != nil ||
		campaignConfirmedThreat(s) || x < -1320 || x > -1232 || y < -292 || y > -120 ||
		z < 710 || z > 794 || !mintroStairsReady(s) {
		return cmd, false
	}
	move := worldMove(cmd, s, -.5*(x+1280), 85, 95, false)
	move.Up = 0
	probe := move
	probe.Msec = 100
	step := predictCombatGroundStep(s, probe)
	if step == nil {
		return cmd, false
	}
	velocity := step.Velocity
	velocity[2] = -80
	if next, clear := p.bunk1SupportedRouteStep(s.Self, velocity, s.Movers, s.CollisionBodies); !clear || next[1] <= y {
		return cmd, false
	}
	p.World.Command.MoveSource = "mintro_stair_walk"
	return move, true
}
