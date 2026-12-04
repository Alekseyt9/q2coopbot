package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

var securityExitDeckApproach = quake.Vec3{440, 3140, -11.875}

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
