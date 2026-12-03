package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

type ware2PowerProgress struct {
	cubes      int
	powered    bool
	unlocked   bool
	exitOpened bool
}

func (p *Planner) ware2UpperExitDependency(s quake.Snapshot) *CampaignDependency {
	g := p.World.Geometry
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "ware2" || p.campaignDestination != "jail1" || p.Nav == nil || g == nil ||
		s.Health <= 0 || !s.OnGround || s.Frame < p.campaignDependencyRetry ||
		x < 1370 || x > 1416 || y < -555 || y > -472 || math.Abs(z-152.125) > 2 {
		return nil
	}
	var button, relay, charge, wall quake.MapEntity
	for _, e := range g.Entities {
		switch {
		case e.Model == 56 && e.Class == "func_button" && e.Health == 0:
			button = e
		case e.Class == "trigger_relay" && e.TargetName == "t38" && e.Target == "t42":
			relay = e
		case e.Model == 118 && e.Class == "func_explosive":
			charge = e
		case e.Model == 60 && e.Class == "func_explosive":
			wall = e
		}
	}
	if button.Model == 0 || wall.Model == 0 || charge.Model == 0 || relay.TargetName == "" ||
		button.Target != relay.TargetName || charge.TargetName != relay.Target ||
		charge.Target == "" || charge.Target != wall.TargetName {
		return nil
	}
	to := quake.Vec3{x + 48, y, z}
	for _, mover := range s.Movers {
		if mover.Model != wall.Model || !mover.SolidKnown || mover.Solid == 0 || g.MoverHullClear(mover, s.Self, to) {
			continue
		}
		activation := quake.Activation{Trigger: button, Chain: []quake.MapEntity{button, relay, charge, wall}}
		d := p.campaignTouchButtonDependency(s, mover, activation, true)
		if d != nil {
			d.ProbeFrom, d.ProbeTo = s.Self, to
		}
		return d
	}
	return nil
}

func ware2UpperExitCleared(s quake.Snapshot, d *CampaignDependency) bool {
	if s.Map != "ware2" || d.DoorModel != 60 || d.Activation.Trigger.Model != 56 ||
		!d.ButtonMoved || ware2UpperExitBlastPending(s, d) {
		return false
	}
	for _, mover := range s.Movers {
		if mover.Model == d.DoorModel {
			return mover.SolidKnown && mover.Solid == 0
		}
	}
	// The phase change can remove the model from the entity stream. Check
	// for its absence from the same side of the wall where we observed it.
	return quake.Distance(s.Self, d.ProbeFrom) <= 24
}

func ware2UpperExitBlastPending(s quake.Snapshot, d *CampaignDependency) bool {
	return s.Map == "ware2" && d.DoorModel == 60 && d.Activation.Trigger.Model == 56 &&
		d.ButtonMoved && s.Frame-d.buttonMovedAt < 95
}

func (p *Planner) ware2ExitStairsDependency(s quake.Snapshot) *CampaignDependency {
	g := p.World.Geometry
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "ware2" || p.campaignDestination != "jail1" || p.Nav == nil || g == nil ||
		s.Health <= 0 || !s.OnGround || s.Frame < p.campaignDependencyRetry ||
		x < 1640 || x > 1760 || y < -245 || y > -125 || math.Abs(z-152.125) > 2 {
		return nil
	}
	button, action, ok := g.ButtonForDoor(45)
	if !ok || action != "touch" || button.Model != 44 {
		return nil
	}
	chain := g.ButtonDoorChain(button.Model, 45)
	for _, mover := range s.Movers {
		if mover.Model == 45 && mover.SolidKnown && mover.Solid != 0 && mover.Origin == (quake.Vec3{}) {
			activation := quake.Activation{Trigger: button, Chain: chain}
			return p.campaignTouchButtonDependency(s, mover, activation, true)
		}
	}
	return nil
}

func ware2ExitStairsTask(s quake.Snapshot, d *CampaignDependency) bool {
	return s.Map == "ware2" && d.DoorModel == 45 && d.Activation.Trigger.Model == 44
}

func ware2ExitStairsReady(s quake.Snapshot, d *CampaignDependency) bool {
	if !ware2ExitStairsTask(s, d) || !d.ButtonMoved {
		return false
	}
	var ready [9]bool
	for _, mover := range s.Movers {
		if mover.Model >= 45 && mover.Model <= 53 && mover.SolidKnown && mover.Solid != 0 {
			depth := 16.0
			if mover.Model > 45 {
				depth = float64(55-mover.Model) * 16
			}
			ready[mover.Model-45] = math.Abs(mover.Origin[2]+depth) < 1
		}
	}
	for _, observed := range ready {
		if !observed {
			return false
		}
	}
	return true
}

func (p *Planner) ware2ConsoleCombatMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.campaignDependency
	if s.Map != "ware2" || d == nil || !ware2ExitStairsTask(s, d) && (d.DoorModel != 60 || d.Activation.Trigger.Model != 56) ||
		p.World.Goal != "reach_level_exit" || p.World.Geometry == nil || !s.OnGround ||
		s.Health <= 0 || math.Abs(s.Self[2]-152.125) > 4 || p.jump != nil || p.elevator != nil ||
		!d.ButtonMoved && quake.Horizontal(s.Self, d.Goal) <= 30 {
		return cmd, false
	}
	if (ware2UpperExitBlastPending(s, d) || ware2ExitStairsTask(s, d) && d.ButtonMoved) &&
		quake.Horizontal(s.Self, d.Goal) <= 32 {
		cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
		p.World.Command.MoveSource = "ware2_wait_for_exit_mechanism"
		return cmd, true
	}
	for _, step := range p.World.Route {
		target := step.Position
		if step.Kind != 2 || math.Abs(target[2]-s.Self[2]) > 4 {
			return cmd, false
		}
		if quake.Horizontal(s.Self, target) < 10 {
			continue
		}
		return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "ware2_console_combat_route", 220)
	}
	return cmd, false
}

func (p *Planner) ware2PowerGoal(s quake.Snapshot) (quake.Vec3, bool) {
	g := p.World.Geometry
	progress := &p.ware2Power
	if s.Map != "ware2" || s.Teammate != nil || progress.exitOpened || g == nil || p.Nav == nil ||
		!s.InventoryKnown || s.Health <= 0 {
		return quake.Vec3{}, false
	}
	model, target, state := 95, "t254", "insert_ware2_power_cube"
	if progress.powered {
		model, target, state = 74, "t276", "unlock_ware2_cargo_doors"
	}
	if progress.unlocked {
		model, target, state = 54, "t299", "open_ware2_detention_route"
	}
	for _, e := range g.Entities {
		if e.Model != model || e.Class != "trigger_multiple" || e.Target != target {
			continue
		}
		bounds, ok := g.TouchBounds(e)
		if !ok {
			break
		}
		center := quake.Vec3{
			(bounds.Min[0] + bounds.Max[0]) / 2,
			(bounds.Min[1] + bounds.Max[1]) / 2,
			(bounds.Min[2] + bounds.Max[2]) / 2,
		}
		count := inventoryCount(s, "Power Cube")
		if count < progress.cubes && quake.Distance(s.Self, center) < 56 {
			progress.cubes = count
			p.routeKnown = false
			switch {
			case progress.unlocked:
				progress.exitOpened = true
			case progress.powered:
				progress.unlocked = true
			default:
				progress.powered = true
			}
			return p.ware2PowerGoal(s)
		}
		progress.cubes = count
		if count == 0 {
			break
		}
		goal, ok := p.campaignExitContact(quake.MapExit{Min: bounds.Min, Max: bounds.Max, Center: center}, s.Self)
		if ok {
			p.World.Campaign.State = state
		}
		return goal, ok
	}
	return quake.Vec3{}, false
}

func (p *Planner) ware2NorthStairsMove(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "ware2" || !p.ware2Power.powered || p.campaignDestination != "jail1" ||
		p.World.Geometry == nil || !s.OnGround || s.Health <= 0 ||
		x < -314 || math.Abs(y-272) > 18 || z < 34 || z > 218 {
		return cmd, false
	}
	if keepAim {
		if x > 132 || p.World.Campaign == nil || p.World.Campaign.State != "unlock_ware2_cargo_doors" ||
			p.World.Goal != "reach_level_exit" || p.elevator != nil || p.jump != nil {
			return cmd, false
		}
		// Follow the stair entrance while retaining combat aim and fire.
		// Unrestricted retreat here can fall into the yard below.
		move := worldMove(cmd, s, -326-x, 272-y, 180, true)
		move.Up = 0
		probe := move
		probe.Msec = 100
		step := predictCombatGroundStep(s, probe)
		if step == nil {
			return cmd, false
		}
		velocity := step.Velocity
		velocity[2] = -80
		next, clear := p.bunk1SupportedRouteStep(s.Self, velocity, s.Movers, s.CollisionBodies)
		if !clear || next[0] >= x {
			return cmd, false
		}
		p.World.Command.MoveSource = "ware2_north_stairs_combat"
		p.World.Command.MoveLimitReason = ""
		return move, true
	}
	if x > 80 || math.Abs(y-272) > 16 || campaignConfirmedThreat(s) {
		return cmd, false
	}
	move := worldMove(cmd, s, -326-x, 272-y, 85, false)
	probe := move
	probe.Msec = 100
	if !p.ware1GroundMoveClear(s, probe, s.Movers) {
		return cmd, false
	}
	p.World.Command.MoveSource = "ware2_north_stairs"
	return move, true
}

func (p *Planner) ware2CargoStairWalk(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	if s.Map != "ware2" || s.Teammate != nil || d == nil || d.State != "unlock_ware2_cargo_doors" ||
		p.World.Geometry == nil || p.World.Goal != "reach_level_exit" || !s.OnGround ||
		s.Health <= 0 || campaignConfirmedThreat(s) ||
		p.jump != nil && (p.jump.airborne || p.jump.phase != 0) {
		return cmd, false
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if x < -420 || x > -345 || y < 417 || y > 585 || z <= -100 || z > -20 {
		return cmd, false
	}
	// The AAS rejoin crosses multiple shallow treads. Walk along the stairs
	// and check support at each step before discarding a planned jump.
	move := worldMove(cmd, s, 0, 1, 110, false)
	move.Up = 0
	probe := move
	probe.Msec = 100
	step := predictCombatGroundStep(s, probe)
	if step == nil {
		return cmd, false
	}
	velocity := step.Velocity
	velocity[2] = -80
	next, clear := p.bunk1SupportedRouteStep(s.Self, velocity, s.Movers, s.CollisionBodies)
	if !clear || next[1] <= y {
		return cmd, false
	}
	p.jump = nil
	p.World.Command.MoveSource = "ware2_cargo_stair_walk"
	return move, true
}

func (p *Planner) ware2SouthRampMove(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	upperTurn := x >= 1256 && x < 1414 && y >= -580 && y <= -420 && math.Abs(z-152.125) < 2
	if s.Map != "ware2" || p.campaignDestination != "jail1" || p.World.Goal != "reach_level_exit" ||
		p.World.Geometry == nil || !s.OnGround || s.Health <= 0 || p.jump != nil || p.elevator != nil ||
		p.campaignDependency != nil {
		return cmd, false
	}
	if !upperTurn && (x < 710 || x > 1344 || y < -850 || y > -580 || z < 22 || z > 161 ||
		y > -716 && (x < 1270 || z < 149)) {
		return cmd, false
	}
	// Align on the south bank before going east. The route edge starts
	// on the ramp, but combat retreat can cross the adjacent lower bay.
	targetX, targetY := 1328.0, -787.0
	if x < 850 && math.Abs(y+787) > 14 {
		targetX = min(x+16, 796)
	}
	if (x >= 1318 || y > -772) && x >= 1270 && z >= 143 {
		targetX, targetY = 1297, -574
		if y < -770 {
			targetX, targetY = 1328, -752
		}
	}
	if upperTurn {
		targetX, targetY = 1428, max(-535, min(y, -486))
	}
	move := worldMove(cmd, s, targetX-x, targetY-y, 145, keepAim)
	move.Up = 0
	probe := move
	probe.Msec = 100
	step := predictCombatGroundStep(s, probe)
	if step == nil {
		return cmd, false
	}
	velocity := step.Velocity
	velocity[2] = -80
	next, clear := p.bunk1SupportedRouteStep(s.Self, velocity, s.Movers, s.CollisionBodies)
	if !clear || next[1] < -850 || (next[1] > -716 && next[2] < 149) {
		return cmd, false
	}
	p.World.Command.MoveSource = "ware2_south_ramp"
	p.World.Command.MoveLimitReason = ""
	return move, true
}

func (p *Planner) ware2CargoDescent(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if s.Map != "ware2" || p.World.Campaign == nil || p.World.Campaign.State != "unlock_ware2_cargo_doors" ||
		p.World.Geometry == nil || p.Nav == nil || p.jump != nil || !s.OnGround ||
		s.Health <= 0 || campaignConfirmedThreat(s) {
		return cmd, false
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if x < 980 || x > 1020 || y < 490 || y > 510 || math.Abs(z+103.875) > 2 {
		return cmd, false
	}
	// The AAS walk-off ends in midair. Check the actual lower shelf
	// under the doorway and let the normal walk-off skill steer to it.
	above := quake.Vec3{x, 532, z}
	below := above
	below[2] -= 224
	g := p.World.Geometry
	path := g.TracePlayerWithEntities(s.Self, above, false, s.Movers, s.CollisionBodies)
	floor := g.TracePlayerWithEntities(above, below, false, s.Movers, s.CollisionBodies)
	if !path.Valid || path.StartSolid || path.Fraction < 1 || !floor.Valid || floor.StartSolid ||
		floor.Fraction == 1 || floor.Normal[2] < .7 || math.Abs(floor.End[2]+296) > 2 {
		return cmd, false
	}
	landing := floor.End
	landing[2] += .125
	damage := estimatedDropDamage(z-landing[2], s.SelfVelocity[2], s.Gravity)
	if !affordableDrop(s.Health, damage) || g.PlayerTouchesHazard(landing) ||
		g.LaserMoveHazard(s.Self, above) || g.LaserMoveHazard(above, landing) {
		return cmd, false
	}
	if _, ok := p.Nav.Route(landing, p.goalPoint); !ok {
		return cmd, false
	}
	p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, phase: 2,
		speed: 40, drop: true, expectedDamage: damage}
	move, active := p.jumpCommand(quake.UserCmd{Yaw: cmd.Yaw})
	p.World.Command.MoveSource = "ware2_cargo_descent"
	return move, active
}
