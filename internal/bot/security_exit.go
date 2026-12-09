package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

var securityExitDeckApproach = quake.Vec3{440, 3140, -11.875}
var securityGridButtonStand = quake.Vec3{192, 2200, -7.875}

const securityGridGoalState = "disable_security_grid"

func (p *Planner) securityGridGoal(s quake.Snapshot) (quake.Vec3, bool) {
	if s.Self[1] < 1940 || s.Self[1] > 2830 || s.Self[2] > 16 || p.Nav == nil {
		return quake.Vec3{}, false
	}
	for _, mover := range s.Movers {
		if mover.Model == 21 && mover.SolidKnown && mover.Solid == 31 {
			if _, ok := p.campaignDependencyNavigator(s).Route(s.Self, securityGridButtonStand); ok {
				return securityGridButtonStand, true
			}
			break
		}
	}
	return quake.Vec3{}, false
}

func (p *Planner) securityGridCommand(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d, g := p.World.Campaign, p.World.Geometry
	if s.Map != "security" || d == nil || d.State != securityGridGoalState || p.World.Goal != "reach_level_exit" ||
		!s.OnGround || s.Health <= 0 || !g.MovementComplete() || campaignConfirmedThreat(s) ||
		quake.Distance(s.Self, securityGridButtonStand) > 24 {
		return cmd, false
	}
	var core, button, door quake.Mover
	for _, mover := range s.Movers {
		switch mover.Model {
		case 21:
			core = mover
		case 22:
			button = mover
		case 28:
			door = mover
		}
	}
	if !core.SolidKnown || core.Solid != 31 || !door.SolidKnown {
		return cmd, false
	}
	if door.Origin == (quake.Vec3{}) {
		movers := make([]quake.Mover, 0, len(s.Movers))
		for _, mover := range s.Movers {
			if mover.Model != 22 {
				movers = append(movers, mover)
			}
		}
		// Press the original button by contact, allowing only its own hull
		// to stop the movement command.
		move := worldMove(cmd, s, 192-s.Self[0], 2219-s.Self[1], 100, false)
		move.Up, move.Buttons = 0, 0
		probe := move
		probe.Msec = 100
		contact := quake.Vec3{192, 2219, s.Self[2]}
		if !p.ware1GroundMoveClear(s, probe, movers) &&
			(button.Model == 0 || g.MoverHullClear(button, s.Self, contact)) {
			return cmd, false
		}
		p.World.Command = CommandDecision{MoveSource: "security_grid_button", AimSource: "route"}
		return move, true
	}
	cmd.Forward, cmd.Side, cmd.Up, cmd.Buttons = 0, 0, 0, 0
	if s.Self[1] > 2194 {
		// At button contact the wall clips the blaster's launch path.
		// Back up before trying to shoot through the open shield.
		return p.bunk1SupportedRouteMoveAtSpeed(s, cmd, quake.Vec3{192, 2188, -7.875}, "security_grid_shot_setup", false, 100)
	}
	p.World.Command = CommandDecision{MoveSource: "security_grid_hold", AimSource: "none"}
	target := quake.Vec3{192, 2400, 70}
	muzzle := s.EyePoint()
	muzzle[2] -= 8
	if !g.ClearShot(muzzle, target) {
		return cmd, true
	}
	for _, mover := range s.Movers {
		if mover.Model != core.Model && g.ObservedMoverShotBlocked([]quake.Mover{mover}, muzzle, target) {
			return cmd, true
		}
	}
	cmd.Yaw = quake.YawTo(muzzle, target, s.DeltaAngles[1])
	cmd.Pitch = quake.PitchTo(muzzle, target, s.DeltaAngles[0])
	p.World.Command.AimSource, p.World.Command.AimPoint = "security_grid_core", &target
	if s.Weapon == "Blaster" {
		cmd.Buttons = 1
	}
	return cmd, true
}

func (p *Planner) securityGateDependency(s quake.Snapshot) *CampaignDependency {
	g := p.World.Geometry
	if s.Map != "security" || p.campaignDestination != "mintro" || g == nil || p.Nav == nil ||
		s.Frame < p.campaignDependencyRetry || s.Self[1] < 510 || s.Self[1] > 655 ||
		math.Abs(s.Self[2]-200.125) > 4 {
		return nil
	}
	for _, mover := range s.Movers {
		if (mover.Model != 51 && mover.Model != 52) || !mover.SolidKnown || mover.Solid != 31 {
			continue
		}
		for _, entity := range g.Entities {
			if entity.Model == 2 && entity.Class == "func_button" && entity.Target == "t186" && entity.Health == 0 {
				return p.campaignTouchButtonDependency(s, mover, quake.Activation{Trigger: entity}, true)
			}
		}
	}
	return nil
}

func securityGateTask(s quake.Snapshot, d *CampaignDependency) bool {
	return s.Map == "security" && (d.DoorModel == 51 || d.DoorModel == 52) && d.Activation.Trigger.Model == 2
}

func securityGateOpened(s quake.Snapshot, d *CampaignDependency) bool {
	if !securityGateTask(s, d) {
		return false
	}
	// Either wall can leave the PVS on the walk to the switch. Verify
	// from its adjacent landing, including native rebound from the button.
	near := quake.Distance(s.Self, d.Goal) < 30
	for _, mover := range s.Movers {
		if (mover.Model == 51 || mover.Model == 52) && (!mover.SolidKnown || mover.Solid != 0) {
			if near {
				at := s.Self
				d.lastSolidAt = &at
			}
			return false
		}
	}
	return near && d.ButtonMoved && d.lastSolidAt != nil && quake.Distance(s.Self, *d.lastSolidAt) <= 24
}

func (p *Planner) securityPreparationGoal(s quake.Snapshot) (quake.Vec3, string, bool) {
	if !p.campaignActive(s) || s.Health <= 0 || !s.InventoryKnown ||
		p.Nav == nil || p.World.Geometry == nil || s.Self[1] > 460 || s.Self[2] > 220 ||
		campaignConfirmedThreat(s) {
		return quake.Vec3{}, "", false
	}
	class, state := "weapon_grenadelauncher", "collect_security_grenade_launcher"
	if inventoryCount(s, "Grenade Launcher") > 0 {
		if s.Armor >= 25 {
			return quake.Vec3{}, "", false
		}
		class, state = "item_armor_jacket", "collect_security_jacket_armor"
	}
	for _, item := range s.Pickups {
		if item.Class != class || math.Abs(item.Origin[1]-128) > 16 {
			continue
		}
		at := healthStand(item.Origin)
		if s.Frame < p.pickupBanned[at] || !p.World.Geometry.PlayerMoveClear(at, at) {
			continue
		}
		if _, ok := p.Nav.Route(s.Self, at); ok {
			return at, state, true
		}
	}
	return quake.Vec3{}, "", false
}

func (p *Planner) securityUpperLiftLandingRoute(s quake.Snapshot, ride *elevatorRide) ([]quake.Waypoint, bool) {
	if s.Map != "security" || ride.model != 13 || !s.OnGround || s.Health <= 0 ||
		p.Nav == nil || p.World.Geometry == nil || math.Abs(s.Self[2]-408.125) > 2 ||
		quake.Horizontal(s.Self, ride.exit) > 80 ||
		(ride.stage != "exit" && ride.stage != "landing_probe" && ride.stage != "landing_unconfirmed") {
		return nil, false
	}
	if _, ok := p.World.Geometry.GroundDrop(s.Self, .5); !ok || p.Nav.ExactAreaFor(s.Self) <= 0 {
		return nil, false
	}
	route, ok := p.Nav.Route(s.Self, p.goalPoint)
	for _, step := range route {
		if step.Model == ride.model && step.ElevatorPhase == "board" {
			return nil, false
		}
	}
	return route, ok
}

func (p *Planner) securityUpperCorridorCombatMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "security" || !p.campaignActive(s) || p.campaignDestination != "mintro" ||
		p.World.Geometry == nil || p.World.Goal != "reach_level_exit" || !s.OnGround ||
		s.Health <= 0 || p.jump != nil || p.elevator != nil ||
		x < 520 || x > 752 || y < 1360 || y > 1865 || math.Abs(z-408.125) > 2 {
		return cmd, false
	}
	// Continue along the upper corridor under fire rather than retreat
	// into the eastern dead end. The checked step retains the combat aim.
	target := quake.Vec3{576, 1344, 408.125}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "security_upper_corridor", 210)
}

func (p *Planner) securityReacquireSupertank(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	g := p.World.Geometry
	if s.Map != "security" || !p.campaignActive(s) || p.campaignDestination != "mintro" ||
		p.World.Goal != "reach_level_exit" || !g.MovementComplete() || !s.OnGround || s.Health <= 0 ||
		p.jump != nil || p.elevator != nil || x < 104 || x > 221 || y < 1279 || y > 1363 || math.Abs(z-408.125) > 2 {
		return cmd, false
	}
	closed := false
	for _, mover := range s.Movers {
		if mover.Model == 1 && mover.SolidKnown && mover.Solid == 31 {
			closed = true
			break
		}
	}
	if !closed {
		return cmd, false
	}
	for _, enemy := range s.Enemies {
		if enemy.ModelPath != "models/monsters/boss1/tris.md2" || enemy.Origin[1] >= 1240 ||
			enemy.ClearShot == nil || *enemy.ClearShot {
			continue
		}
		// The live Supertank owns the hatch's death trigger. Walk around
		// the west side of the solid lid to reacquire the fight.
		target := quake.Vec3{112, 1280, z}
		if x > 153 {
			target = quake.Vec3{150, max(y, 1328), z}
		}
		path := g.TracePlayerWithEntities(s.Self, target, false, s.Movers, s.CollisionBodies)
		if path.Valid && !path.StartSolid && path.Fraction == 1 {
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "security_reacquire_supertank", 160)
		}
		break
	}
	return cmd, false
}

func (p *Planner) securityDescendHatchLadder(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	g := p.World.Geometry
	if s.Map != "security" || !p.campaignActive(s) || p.campaignDestination != "mintro" ||
		s.Health <= 0 || !g.MovementComplete() || p.jump != nil || p.elevator != nil ||
		x < 171 || x > 213 || y < 1323 || y > 1340 || z <= -166 || z > 410 {
		return cmd, false
	}
	if z >= 398 {
		if p.World.Goal != "reach_level_exit" || y > 1331 {
			return cmd, false
		}
		// Use the measured shaft only after the Supertank's hatch is gone.
		from, below := quake.Vec3{x, 1325, 408.125}, quake.Vec3{x, 1325, -184}
		shaft := g.TracePlayerWithEntities(from, below, false, s.Movers, nil)
		if !shaft.Valid || shaft.StartSolid || shaft.Normal[2] < .7 || math.Abs(shaft.End[2]+167.875) > 2 {
			return cmd, false
		}
	}
	const ladderContents = 0x20000000
	contents, known := g.StaticPointContents(quake.Vec3{x, 1307, min(z, 384)})
	if !known || contents&ladderContents == 0 {
		return cmd, false
	}
	// Quake recognizes ladders in the facing direction. Look down while
	// pressing toward the brush to descend under ladder friction.
	cmd.Pitch, cmd.Yaw = 8192-s.DeltaAngles[0], -16384-s.DeltaAngles[1]
	cmd.Forward, cmd.Side, cmd.Up = 120, 0, 0
	cmd.Buttons &^= 1
	p.World.Command = CommandDecision{MoveSource: "security_hatch_ladder", AimSource: "route"}
	return cmd, true
}

func (p *Planner) securityExitDeckWalk(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d, g := p.World.Campaign, p.World.Geometry
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "security" || !p.campaignActive(s) || d == nil || d.Exit == nil ||
		d.State != "approach_security_exit_deck" || g == nil || p.World.Goal != "reach_level_exit" ||
		!s.OnGround || s.Health <= 0 || p.jump != nil || campaignConfirmedThreat(s) ||
		x < 426 || x > 534 || y < 3125 || y > 3242 || z < -15 || z > -5 {
		return cmd, false
	}
	deckAtTop := false
	for _, mover := range s.Movers {
		if mover.Model == 16 && mover.Origin == (quake.Vec3{}) && mover.SolidKnown && mover.Solid != 0 {
			deckAtTop = true
			break
		}
	}
	if !deckAtTop {
		return cmd, false
	}
	button := d.Exit.Center
	move := worldMove(cmd, s, button[0]-x, button[1]-y, 110, false)
	move.Up = 0
	probe := move
	probe.Msec = 100
	step := predictCombatGroundStep(s, probe)
	if step == nil {
		return cmd, false
	}
	velocity := step.Velocity
	velocity[2] = -80
	movers := s.Movers
	if math.Hypot(button[0]-x, button[1]-y) < 33 {
		// Native contact pushes the button. Prove a supported move through
		// the space it occupies, keeping all other collision constraints.
		movers = make([]quake.Mover, 0, len(s.Movers))
		for _, mover := range s.Movers {
			if mover.Model != d.Exit.Model {
				movers = append(movers, mover)
			}
		}
	}
	if _, clear := p.bunk1SupportedRouteStep(s.Self, velocity, movers, s.CollisionBodies); !clear {
		return cmd, false
	}
	p.World.Command.MoveSource = "security_exit_deck_walk"
	return move, true
}
