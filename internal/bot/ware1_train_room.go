package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

var (
	ware1TrainEntrance = quake.Vec3{-800, -1924, -231.875}
	ware1TrainConsole  = quake.Vec3{-512, -2278, -167.875}
	ware1CubeConsole   = quake.Vec3{-128, -2422, -199.875}
	ware1RaisedCube    = quake.Vec3{-160, -2272, -190.875}
	ware1TrackSwitch   = quake.Vec3{160, -2048, -327.875}
	ware1ThirdCubeLip  = quake.Vec3{160, -1748, -103.875}
)

func (p *Planner) ware1TrainConsoleDependency(s quake.Snapshot) *CampaignDependency {
	g := p.World.Geometry
	if !p.ware1Cubes.trainBankReached || p.ware1Cubes.trainActivated || p.Nav == nil || g == nil ||
		quake.Distance(s.Self, ware1TrainConsole) > 96 || s.Frame < p.campaignDependencyRetry {
		return nil
	}
	var button, relay, train quake.MapEntity
	for _, e := range g.Entities {
		switch {
		case e.Model == 55 && e.Class == "func_button" && e.Health == 0:
			button = e
		case e.Class == "trigger_relay" && e.TargetName == "t361" && e.Target == "t12":
			relay = e
		case e.Model == 98 && e.Class == "func_train":
			train = e
		}
	}
	if relay.TargetName == "" || button.Target != relay.TargetName || train.TargetName != relay.Target {
		return nil
	}
	for _, mover := range s.Movers {
		if mover.Model == train.Model {
			// The panel is recessed under the overhang. Its authored
			// center projects onto the upper floor in a vertical probe.
			if p.Nav.ExactAreaFor(ware1TrainConsole) <= 0 ||
				!g.PlayerMoveClear(ware1TrainConsole, ware1TrainConsole) {
				return nil
			}
			return &CampaignDependency{
				State: "approach_activation", DoorModel: mover.Model, initial: mover.Origin,
				started: s.Frame, Goal: ware1TrainConsole,
				Activation: quake.Activation{Trigger: button, Chain: []quake.MapEntity{button, relay, train}},
			}
		}
	}
	return nil
}

func (p *Planner) ware1CubeConsoleCommand(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if !ware1CubeTrial(s) || !p.ware1Cubes.trainActivated || p.World.Geometry == nil ||
		!s.OnGround || s.Health <= 0 || campaignConfirmedThreat(s) ||
		quake.Horizontal(s.Self, ware1CubeConsole) > 24 || math.Abs(s.Self[2]-ware1CubeConsole[2]) > 8 {
		return cmd, false
	}
	movers := make([]quake.Mover, 0, len(s.Movers))
	var visible bool
	for _, mover := range s.Movers {
		if mover.Model == 47 {
			visible = mover.Origin == (quake.Vec3{})
		} else {
			movers = append(movers, mover)
		}
	}
	if !visible {
		return cmd, false
	}
	// The lowered hatch supports the bot slightly above the BSP floor.
	// Probe the step at the actual height and let the native button stop it.
	target := quake.Vec3{-128, -2396, s.Self[2]}
	move := worldMove(cmd, s, target[0]-s.Self[0], target[1]-s.Self[1], 40, false)
	if !p.ware1GroundMoveClear(s, move, movers) {
		return cmd, false
	}
	p.World.Command.MoveSource = "ware1_cube_console"
	return move, true
}

func (p *Planner) ware1RaisedCubeCommand(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	g := p.World.Geometry
	progress := &p.ware1Cubes
	if !ware1CubeTrial(s) || !progress.secondCubeRaised || progress.secondCubePicked ||
		g == nil || !s.OnGround || s.Health <= 0 || campaignConfirmedThreat(s) ||
		x < -205 || x > -100 || y < -2445 || y > -2270 || z < -203 || z > -175 {
		return cmd, false
	}
	// Circle the console and step up onto the raised pickup platform.
	target := quake.Vec3{-164, ware1RaisedCube[1], z}
	if x > -161 {
		target[1] = -2410
		if y < -2413 {
			target[0] = x
		}
	}
	distance := quake.Horizontal(s.Self, target)
	move := worldMove(cmd, s, target[0]-x, target[1]-y, min(85, distance*10), false)
	probe := move
	probe.Msec = 100
	if !p.ware1GroundMoveClear(s, probe, s.Movers) && !p.ware1StepUpClear(s, probe) {
		return cmd, false
	}
	p.World.Command.MoveSource = "ware1_raised_cube"
	return move, true
}

func (p *Planner) ware1LeaveRaisedCube(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	g := p.World.Geometry
	if !ware1CubeTrial(s) || !p.ware1Cubes.secondCubePicked || g == nil || !s.OnGround ||
		s.Health <= 0 || campaignConfirmedThreat(s) || math.Abs(x+164) > 24 ||
		y < -2317 || y > -2270 || math.Abs(z+181.875) > 2 {
		return cmd, false
	}
	move := worldMove(cmd, s, -164-x, -2322-y, 75, false)
	probe := move
	probe.Msec = 100
	if !p.ware1GroundMoveClear(s, probe, s.Movers) {
		return cmd, false
	}
	p.World.Command.MoveSource = "ware1_leave_raised_cube"
	return move, true
}

func (p *Planner) ware1TrackDrop(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if move, ok := p.ware1TrackDropApproach(s, cmd); ok {
		return move, true
	}
	if !p.planWare1TrackDrop(s) {
		return cmd, false
	}
	move, active := p.jumpCommand(cmd)
	p.World.Command.MoveSource = "ware1_track_drop"
	return move, active
}

func (p *Planner) planWare1TrackDrop(s quake.Snapshot) bool {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	g := p.World.Geometry
	if !ware1CubeTrial(s) || !p.ware1Cubes.secondCubePicked || p.goalPoint != ware1TrackSwitch || p.jump != nil ||
		p.Nav == nil || g == nil || !s.OnGround || s.Health <= 0 ||
		math.Abs(x+176) > 20 || y < -2160 || y > -2147 || math.Abs(z+199.875) > 2 {
		return false
	}
	// After the power cube disables the tracks, use the open column south
	// of the rail. The AAS walk-off endpoint is at the lip of the slope.
	landing := quake.Vec3{x, -2088, -327.625}
	above := landing
	above[2] = z
	top := g.TracePlayerWithEntities(s.Self, above, false, s.Movers, s.CollisionBodies)
	fall := g.TracePlayerWithEntities(above, landing, false, s.Movers, s.CollisionBodies)
	damage := estimatedDropDamage(z-landing[2], s.SelfVelocity[2], s.Gravity)
	if !top.Valid || top.StartSolid || top.Fraction < 1 ||
		!fall.Valid || fall.StartSolid || fall.Fraction < 1 ||
		!affordableDrop(s.Health, damage) || g.PlayerTouchesHazard(landing) {
		return false
	}
	eye := landing
	eye[2] += 22
	for _, enemy := range s.Enemies {
		if enemy.ClearShot != nil && *enemy.ClearShot && quake.Distance(s.Self, enemy.Origin) < campaignCombatRadius(s) &&
			g.ClearShot(eye, enemy.AimPoint()) && !g.ObservedMoverShotBlocked(s.Movers, eye, enemy.AimPoint()) {
			return false
		}
	}
	if _, grounded := g.GroundDrop(landing, 1); !grounded {
		return false
	}
	if _, ok := p.Nav.Route(landing, ware1TrackSwitch); !ok {
		return false
	}
	p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, phase: 2,
		speed: 100, drop: true, ware1TrackDrop: true, expectedDamage: damage}
	return true
}

func (p *Planner) ware1TrackDropCombat(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if p.jump == nil && !p.planWare1TrackDrop(s) {
		return cmd, false
	}
	if !p.jump.ware1TrackDrop {
		return cmd, false
	}
	decision := p.World.Command
	move, ok := p.jumpCommand(quake.UserCmd{Msec: cmd.Msec})
	decision.Skill = p.World.Command.Skill
	decision.MoveSource = "ware1_track_drop"
	decision.MoveLimitReason = p.World.Command.LimitReason
	p.World.Command = decision
	return copyRouteMovement(cmd, move, s), ok
}

// Returning to the train room can leave the bot on a part of the bank with
// no AAS walk-off. Follow supported ground along the bank to the drop.
func (p *Planner) ware1TrackDropApproach(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !ware1CubeTrial(s) || !p.ware1Cubes.secondCubePicked || p.goalPoint != ware1TrackSwitch ||
		p.jump != nil || !p.World.Geometry.MovementComplete() || !s.OnGround || s.Health <= 0 ||
		x < -440 || x >= -196 || y < -2160 || y > -2147 || math.Abs(z+199.875) > 2 {
		return cmd, false
	}
	target := quake.Vec3{-176, min(y, -2153), z}
	if !bunk1MoveMaintainsEnemyDistance(s, target) {
		return cmd, false
	}
	move := worldMove(cmd, s, target[0]-x, target[1]-y, 120, true)
	move.Up = 0
	if !p.ware1GroundMoveClear(s, move, s.Movers) {
		return cmd, false
	}
	p.World.Command.MoveSource = "ware1_track_drop_approach"
	return move, true
}

func (p *Planner) ware1StepUpClear(s quake.Snapshot, move quake.UserCmd) bool {
	g := p.World.Geometry
	ground := predictCombatGroundStep(s, move)
	if ground == nil {
		return false
	}
	ducked := move.Up < 0
	step, ok := g.StepSlidePlayerWithEntities(s.Self, ground.Velocity, float64(move.Msec)/1000, ducked, s.Movers, s.CollisionBodies)
	end := step.Position
	below := end
	below[2] -= 2
	support := g.TracePlayerWithEntities(end, below, ducked, s.Movers, nil)
	return ok && end[2]-s.Self[2] > 1 && end[2]-s.Self[2] <= 18.25 &&
		quake.Horizontal(s.Self, end) >= 1 && support.Valid && !support.StartSolid &&
		support.Fraction < 1 && support.Normal[2] >= .7 && !g.PlayerTouchesHazard(end)
}

func (p *Planner) ware1TrackUnderpass(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !ware1CubeTrial(s) || !p.ware1Cubes.secondCubePicked || p.World.Geometry == nil ||
		!s.OnGround || s.Health <= 0 || campaignConfirmedThreat(s) ||
		x < -214 || x > 174 || y < -2100 || y > -2032 || z < -330 || z > -321 {
		return cmd, false
	}
	for _, mover := range s.Movers {
		if x >= 128 && (mover.Model == 46 && mover.Origin != (quake.Vec3{}) ||
			mover.Model == 11 && mover.Origin[2] >= 344) {
			return cmd, false
		}
	}
	// Follow the low ledge around the rubble before turning onto the switch.
	target := quake.Vec3{160, -2048, z}
	switch {
	case x < 64:
		target = quake.Vec3{70, -2081, z}
		if math.Abs(y-target[1]) > 1 {
			target[0] = x
		}
	case x < 152:
		target = quake.Vec3{156, -2068.5, z}
		if x < 79 && math.Abs(y-target[1]) > 1 {
			target[0] = x
		}
	}
	distance := quake.Horizontal(s.Self, target)
	move := worldMove(cmd, s, target[0]-x, target[1]-y, min(80, distance*10), false)
	move.Up = -200
	probe := move
	probe.Msec = 100
	if !p.ware1GroundMoveClear(s, probe, s.Movers) && !p.ware1StepUpClear(s, probe) {
		return cmd, false
	}
	p.World.Command.MoveSource = "ware1_track_underpass"
	return move, true
}

func (p *Planner) ware1TrackLadder(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	g := p.World.Geometry
	if !ware1CubeTrial(s) || !p.ware1Cubes.secondCubePicked || p.ware1Cubes.trackLadderClimbed ||
		g == nil || s.Health <= 0 || campaignConfirmedThreat(s) ||
		x < 128 || x > 192 || y < -2083 || y > -1940 || z < -339 {
		return cmd, false
	}
	var ladder quake.Mover
	for _, mover := range s.Movers {
		if mover.Model == 11 && mover.Origin[2] >= 344 {
			ladder = mover
			break
		}
	}
	model, ok := g.Model(11)
	if !ok || ladder.Model == 0 {
		return cmd, false
	}
	center := (model.Min[0]+model.Max[0])/2 + ladder.Origin[0]
	front := model.Min[1] + ladder.Origin[1] - 16
	if y < front-1 || math.Abs(x-center) > 4 {
		if !s.OnGround {
			return cmd, false
		}
		move := worldMove(cmd, s, center-x, front-.125-y, min(70, 10*math.Hypot(center-x, front-y)), false)
		move.Up = -200
		probe := move
		probe.Msec = 100
		if !p.ware1GroundMoveClear(s, probe, s.Movers) && !p.ware1StepUpClear(s, probe) {
			return cmd, false
		}
		p.World.Command.MoveSource = "ware1_ladder_approach"
		return move, true
	}
	// Look upward while moving into the confirmed extended ladder.
	up := s.Self
	up[2] += 16
	trace := g.TracePlayerWithEntities(s.Self, up, false, s.Movers, s.CollisionBodies)
	if !trace.Valid || trace.StartSolid {
		return cmd, false
	}
	move := worldMove(cmd, s, 0, 1, 150, false)
	move.Pitch = quake.PitchTo(s.Self, quake.Vec3{x, y + 100, z + 100}, s.DeltaAngles[0])
	move.Up = 0
	p.World.Command.MoveSource = "ware1_ladder_climb"
	return move, true
}

func (p *Planner) ware1TouchThirdCube(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if !ware1CubeTrial(s) || !p.ware1Cubes.trackLadderClimbed || p.ware1Cubes.thirdCubePicked ||
		!s.OnGround || s.Health <= 0 || campaignConfirmedThreat(s) ||
		quake.Distance(s.Self, ware1ThirdCubeLip) > 16 {
		return cmd, false
	}
	for _, item := range s.Pickups {
		if item.Class == "item_keys" && quake.Horizontal(item.Origin, quake.Vec3{160, -1712, 0}) < 4 &&
			item.Origin[2]-s.Self[2] >= 40 && item.Origin[2]-s.Self[2] <= 50 {
			p.World.Command.MoveSource = "ware1_third_cube"
			return worldMove(cmd, s, item.Origin[0]-s.Self[0], item.Origin[1]-s.Self[1], 60, false), true
		}
	}
	return cmd, false
}

func (p *Planner) ware1CubeVent(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !ware1CubeTrial(s) || !p.ware1Cubes.thirdCubePicked || p.ware1Cubes.flagPicked ||
		p.World.Geometry == nil || !s.OnGround || s.Health <= 0 || campaignConfirmedThreat(s) ||
		x < -38 || x > 228 || y < -1936 || y > -1620 || z < -106 || z > -37 {
		return cmd, false
	}
	// Climb the ramp west of the alcove, then follow the duct north
	// until the AAS can route from its next area again.
	target := quake.Vec3{-28, -1888, z}
	switch {
	case x >= 92 && math.Abs(y+1888) > 4:
		target[0] = x
		if y > -1826 {
			target[0] = 160
		}
	case x <= -22 && z > -42:
		target[1] = -1618
	}
	move := worldMove(cmd, s, target[0]-x, target[1]-y, min(115, quake.Horizontal(s.Self, target)*10), false)
	probe := move
	probe.Msec = 100
	ground := s
	if x >= -20 && x <= 84 && math.Abs(y+1888) <= 4 {
		// Native Pmove can report uphill velocity while grounded. Use the
		// horizontal intent for the flat predictor and resolve the rise in BSP.
		ground.SelfVelocity[2] = 0
	}
	if !p.ware1GroundMoveClear(ground, probe, s.Movers) && !p.ware1StepUpClear(ground, probe) {
		return cmd, false
	}
	p.World.Command.MoveSource = "ware1_cube_vent"
	return move, true
}

func (p *Planner) ware1VentGrill(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	g := p.World.Geometry
	if !ware1CubeTrial(s) || !p.ware1Cubes.thirdCubePicked || p.ware1Cubes.flagPicked ||
		g == nil || !s.OnGround || s.Health <= 0 || !keepAim && campaignConfirmedThreat(s) ||
		math.Abs(x+96) > 17 || y < -1526 || y > -1452 || math.Abs(z+39.875) > 2 {
		return cmd, false
	}
	dx, dy := -96-x, -1450-y
	aligning := math.Abs(dx) > 12
	if aligning {
		// Combat strafing can pin the hull against a side of the duct.
		// Center it on the supported floor before approaching the drop.
		dy = 0
	}
	move := worldMove(cmd, s, dx, dy, 75, keepAim)
	move.Up = -400
	probe := move
	probe.Msec = 100
	if !p.ware1GroundMoveClear(s, probe, s.Movers) {
		if aligning || y < -1470 {
			return cmd, false
		}
		// The crouch tunnel ends at a drop to the storage floor.
		above := quake.Vec3{-96, -1451, z}
		below := above
		below[2] -= 220
		path := g.TracePlayerWithEntities(s.Self, above, true, s.Movers, s.CollisionBodies)
		floor := g.TracePlayerWithEntities(above, below, true, s.Movers, s.CollisionBodies)
		damage := estimatedDropDamage(z-floor.End[2], s.SelfVelocity[2], s.Gravity)
		// This duct has no walkable exit. Allow the short drop at low
		// health once its landing is verified and ten health will remain.
		if !path.Valid || path.StartSolid || path.Fraction < 1 || !floor.Valid || floor.StartSolid ||
			floor.Fraction == 1 || floor.Normal[2] < .7 || math.Abs(floor.End[2]+231.875) > 2 ||
			!affordableWare1ExitDrop(s.Health, damage) || g.PlayerTouchesHazard(floor.End) {
			return cmd, false
		}
	}
	p.World.Command.MoveSource = "ware1_vent_grill"
	return move, true
}

func (p *Planner) ware1StorageHatchButton(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !ware1CubeTrial(s) || !p.ware1Cubes.thirdCubePicked || p.ware1Cubes.flagPicked ||
		p.World.Geometry == nil || !s.OnGround || s.Health <= 0 || campaignConfirmedThreat(s) ||
		x < 590 || x > 748 || y < -944 || y > -910 || z < -58 || z > -37 {
		return cmd, false
	}
	var hatch, button quake.Mover
	for _, mover := range s.Movers {
		switch mover.Model {
		case 80:
			hatch = mover
		case 44:
			button = mover
		}
	}
	if hatch.Model == 0 || button.Model == 0 {
		return cmd, false
	}
	if hatch.Origin[1] <= -48 && math.Abs(z+39.875) < 2 {
		return p.ware1StorageHatchDrop(s, cmd)
	}
	if hatch.Origin != (quake.Vec3{}) || button.Origin != (quake.Vec3{}) {
		return cmd, false
	}
	// The AAS walk-off lands on the closed hatch. Cross its north
	// edge, step onto the east bank and press the upper release.
	target := quake.Vec3{736, -924, z}
	movers := s.Movers
	if math.Abs(x-736) < 4 {
		target[1] = -913
		movers = make([]quake.Mover, 0, len(s.Movers)-1)
		for _, mover := range s.Movers {
			if mover.Model != button.Model {
				movers = append(movers, mover)
			}
		}
	}
	move := worldMove(cmd, s, target[0]-x, target[1]-y, min(85, quake.Horizontal(s.Self, target)*10), false)
	probe := move
	probe.Msec = 100
	if !p.ware1GroundMoveClear(s, probe, movers) && !p.ware1StepUpClear(s, probe) {
		return cmd, false
	}
	p.World.Command.MoveSource = "ware1_storage_hatch_button"
	return move, true
}

func (p *Planner) ware1StorageHatchDrop(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g := p.World.Geometry
	if p.jump != nil || p.Nav == nil || s.Self[0] < 685 {
		return cmd, false
	}
	above := quake.Vec3{650, s.Self[1], s.Self[2]}
	below := above
	below[2] -= 200
	path := g.TracePlayerWithEntities(s.Self, above, false, s.Movers, s.CollisionBodies)
	floor := g.TracePlayerWithEntities(above, below, false, s.Movers, s.CollisionBodies)
	damage := estimatedDropDamage(s.Self[2]-floor.End[2], s.SelfVelocity[2], s.Gravity)
	if !path.Valid || path.StartSolid || path.Fraction < 1 || !floor.Valid || floor.StartSolid ||
		floor.Fraction == 1 || floor.Normal[2] < .7 || floor.End[2] > -170 ||
		!affordableDrop(s.Health, damage) || g.PlayerTouchesHazard(floor.End) {
		return cmd, false
	}
	landing := floor.End
	landing[2] += .125
	if _, ok := p.Nav.Route(landing, quake.Vec3{343, -736, -231.875}); !ok {
		return cmd, false
	}
	p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, phase: 2,
		speed: 100, drop: true, expectedDamage: damage}
	move, active := p.jumpCommand(cmd)
	p.World.Command.MoveSource = "ware1_storage_hatch_drop"
	return move, active
}

var (
	ware1HoistButtonApproach = quake.Vec3{986, -624, -359.875}
	ware1HoistStaging        = quake.Vec3{625, -444, -487.875}
)

func (p *Planner) ware1StorageLowerLift(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	g := p.World.Geometry
	if !ware1CubeTrial(s) || !p.ware1Cubes.thirdCubePicked || p.ware1Cubes.storageHoistsStarted ||
		g == nil || s.Health <= 0 || !keepAim && campaignConfirmedThreat(s) {
		return cmd, false
	}
	const exitY = -720
	if keepAim && s.OnGround && p.goalPoint == ware1HoistButtonApproach && math.Abs(z+487.875) <= 2 &&
		x >= 455 && x <= 524 && y >= -744 && y <= -700 {
		// Keep moving along the open north aisle after leaving the deck.
		// A combat strafe south here runs into the blocked side of the shaft.
		target := quake.Vec3{550, exitY, z}
		if math.Abs(y-exitY) > 10 {
			target[0] = x
		}
		if bunk1MoveMaintainsEnemyDistance(s, target) {
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "ware1_storage_lift_egress", 180)
		}
	}
	if x < 304 || x > 459 || y < -807 || y > -655 || z < -492 || z > -220 {
		return cmd, false
	}
	var lift quake.Mover
	for _, mover := range s.Movers {
		if mover.Model == 42 {
			lift = mover
			break
		}
	}
	if lift.Model == 0 {
		return cmd, false
	}
	below := s.Self
	below[2]--
	foot := g.TracePlayerWithMovers(s.Self, below, s.Ducked, []quake.Mover{lift})
	riding := s.OnGround && foot.Valid && !foot.StartSolid && foot.Fraction < 1 && foot.Normal[2] >= .7
	if !riding && (keepAim || y < -786) {
		return cmd, false
	}
	move := cmd
	move.Forward, move.Side, move.Up = 0, 0, 0
	switch {
	case z <= -473 && lift.Origin[2] <= -242:
		targetX := 464.0
		if riding && math.Abs(y-exitY) > 8 {
			targetX = 400
		}
		move = worldMove(move, s, targetX-x, exitY-y, 145, keepAim)
	case riding && math.Abs(y+736) > 20:
		// Center the hull before the low shelf can catch its outer edge.
		move = worldMove(move, s, 400-x, -736-y, 110, keepAim)
	case z >= -233 && x < 368:
		// Align on the west bank. The native floor trigger starts the
		// descent as soon as the player steps onto the upper platform.
		target := quake.Vec3{400, -736, z}
		boarding := x >= 352 && lift.Origin[2] >= -18
		if math.Abs(y+736) > 5 || lift.Origin[2] < -1 && !boarding {
			target[0] = 343
		}
		move = worldMove(move, s, target[0]-x, target[1]-y, min(140, quake.Horizontal(s.Self, target)*10), keepAim)
	case x < 362 || z > -230:
		return cmd, false
	}
	if move.Forward != 0 || move.Side != 0 {
		probe := move
		probe.Msec = 100
		if !p.ware1GroundMoveClear(s, probe, s.Movers) {
			move.Forward, move.Side = 0, 0
		}
	}
	p.World.Command.MoveSource = "ware1_storage_lower_lift"
	return move, true
}

func (p *Planner) ware1StorageHoistButton(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if !ware1CubeTrial(s) || !p.ware1Cubes.thirdCubePicked || p.ware1Cubes.storageHoistsStarted ||
		p.World.Geometry == nil || !s.OnGround || s.Health <= 0 || campaignConfirmedThreat(s) ||
		quake.Distance(s.Self, ware1HoistButtonApproach) > 10 {
		return cmd, false
	}
	movers := make([]quake.Mover, 0, len(s.Movers))
	for _, mover := range s.Movers {
		if mover.Model == 40 {
			if mover.Origin != (quake.Vec3{}) {
				return cmd, false
			}
			continue
		}
		movers = append(movers, mover)
	}
	if len(movers) == len(s.Movers) {
		return cmd, false
	}
	move := worldMove(cmd, s, 976-s.Self[0], -624-s.Self[1], 55, false)
	probe := move
	probe.Msec = 100
	if !p.ware1GroundMoveClear(s, probe, movers) {
		return cmd, false
	}
	p.World.Command.MoveSource = "ware1_storage_hoist_button"
	return move, true
}

func (p *Planner) ware1StorageCargoHoist(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	g := p.World.Geometry
	progress := &p.ware1Cubes
	if !ware1CubeTrial(s) || !progress.storageHoistsStarted || progress.storageHoistExited ||
		g == nil || s.Health <= 0 || campaignConfirmedThreat(s) {
		return cmd, false
	}
	if p.goalPoint == ware1HoistStaging && p.Nav != nil && p.jump == nil &&
		x >= 917 && x <= 950 && math.Abs(y+736) < 18 && math.Abs(z+327.875) < 2 {
		// Momentum can leave the bot one tread below the AAS drop entry.
		// Check the remaining descent to the actual floor to the west.
		landing := quake.Vec3{x - 32, y, -488}
		area := p.Nav.ExactAreaFor(quake.Vec3{landing[0], landing[1], landing[2] + .125})
		if area > 0 && p.planWalkOffRoute([]quake.Waypoint{
			{Position: s.Self, Kind: 7, ToArea: area},
			{Position: landing, Kind: 7, ToArea: area},
		}) {
			move, active := p.jumpCommand(quake.UserCmd{Yaw: cmd.Yaw})
			p.World.Command.MoveSource = "ware1_storage_shelf_drop"
			return move, active
		}
	}
	if math.Abs(x-625) > 24 || y < -464 || y > -410 || z < -493 || z > -90 {
		return cmd, false
	}
	if y < -432 && math.Abs(z+103.875) < 2 && s.OnGround {
		progress.storageHoistExited = true
		p.routeKnown = false
		return cmd, false
	}
	for _, mover := range s.Movers {
		if mover.Model != 39 {
			continue
		}
		move := cmd
		move.Forward, move.Side, move.Up = 0, 0, 0
		_, riding := g.MoverFooting(mover, s.Self, 2)
		switch {
		case mover.Origin[2] >= 392 && (riding || z > -110):
			move = worldMove(move, s, 625-x, -451-y, 110, false)
		case !riding && z < -470 && (y < -445 || math.Abs(x-625) > 3 || mover.Origin[2] <= 12):
			target := ware1HoistStaging
			if mover.Origin[2] <= 12 && math.Abs(x-625) <= 3 {
				target[1] = -419
			}
			move = worldMove(move, s, target[0]-x, target[1]-y, min(85, quake.Horizontal(s.Self, target)*10), false)
		}
		if move.Forward != 0 || move.Side != 0 {
			probe := move
			probe.Msec = 100
			if !p.ware1GroundMoveClear(s, probe, s.Movers) && !p.ware1StepUpClear(s, probe) {
				move.Forward, move.Side = 0, 0
			}
		}
		p.World.Command.MoveSource = "ware1_storage_cargo_hoist"
		return move, true
	}
	return cmd, false
}

func (p *Planner) ware1TrackEdgeBrake(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !ware1CubeTrial(s) || !s.OnGround || s.Health <= 0 ||
		x < -904 || x > -100 || y > -1860 || y < -1945 || math.Abs(z+231.875) > 2 ||
		p.World.Command.Skill == "ware1_track_jump" || p.World.Geometry == nil {
		return cmd
	}
	// Include the stopping distance before the support edge. Quake can
	// cross the lip on residual velocity after a neutral command.
	safe := func(candidate quake.UserCmd) bool {
		step := predictCombatGroundStep(s, candidate)
		if step == nil {
			return false
		}
		next := s
		next.Self[1] += step.Displacement[1]
		next.SelfVelocity = step.Velocity
		neutral := candidate
		neutral.Forward, neutral.Side, neutral.Up = 0, 0, 0
		if coast := predictCombatGroundStep(next, neutral); coast != nil && step.Velocity[1] < 0 {
			next.Self[1] += coast.NeutralStopDistance * step.Velocity[1] / math.Hypot(step.Velocity[0], step.Velocity[1])
		}
		return next.Self[1] >= -1932
	}
	if safe(cmd) {
		return cmd
	}
	neutral := cmd
	neutral.Forward, neutral.Side, neutral.Up = 0, 0, 0
	if !safe(neutral) {
		north := worldMove(neutral, s, 0, 1, 200, true)
		if p.ware1GroundMoveClear(s, north, s.Movers) {
			neutral = north
		}
	}
	p.World.Command.MoveSource = "ware1_track_edge_brake"
	return neutral
}

func (p *Planner) ware1TrackJumpCommand(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if !ware1CubeTrial(s) || !p.ware1Cubes.floorDoorActivated || p.ware1Cubes.trainBankReached || s.Health <= 0 {
		return cmd, false
	}
	if p.jump != nil && p.jump.ware1TrackLeap == 1 && p.jump.airborne && s.OnGround &&
		math.Abs(s.Self[2]+231.875) < 2 && math.Abs(s.Self[1]+2048) <= 8 {
		p.jump = nil
	}
	if p.jump == nil && s.OnGround && math.Abs(s.Self[2]+231.875) < 2 {
		switch {
		case quake.Horizontal(s.Self, ware1TrainEntrance) < 10 && !campaignConfirmedThreat(s):
			p.ware1PlanTrackLeap(s, quake.Vec3{-800, -2048, -231.875}, 1)
		case math.Abs(s.Self[0]+800) < 24 && math.Abs(s.Self[1]+2048) <= 8:
			p.ware1PlanTrackLeap(s, quake.Vec3{-800, -2180, -199.875}, 2)
		}
	}
	if p.jump == nil || p.jump.ware1TrackLeap == 0 {
		return cmd, false
	}
	move, active := p.jumpCommand(cmd)
	p.World.Command.Skill = "ware1_track_jump"
	return move, active
}

func (p *Planner) ware1PlanTrackLeap(s quake.Snapshot, landing quake.Vec3, leg int) {
	g := p.World.Geometry
	if g == nil || p.Nav == nil || p.Nav.ExactAreaFor(landing) <= 0 || s.Gravity != 800 {
		return
	}
	trace := func(from, to quake.Vec3) quake.PlayerTrace {
		return g.TracePlayerWithEntities(from, to, false, s.Movers, s.CollisionBodies)
	}
	supported := func(at quake.Vec3) bool {
		below := at
		below[2] -= 2
		floor := trace(at, below)
		return floor.Valid && !floor.StartSolid && floor.Fraction < 1 && floor.Normal[2] >= .7
	}
	// The middle rail is narrow. Use exact player-hull support and
	// verify both jump arcs against observed brush and body poses.
	if !supported(landing) || g.PlayerTouchesHazard(landing) {
		return
	}
	dx, dy := landing[0]-s.Self[0], landing[1]-s.Self[1]
	distance := math.Hypot(dx, dy)
	for _, v := range []float64{250, 270} {
		duration := (v + math.Sqrt(v*v-1600*(landing[2]-s.Self[2]))) / 800
		from := s.Self
		for i := 1; i <= 24; i++ {
			u := float64(i) / 24
			t := u * duration
			at := quake.Vec3{s.Self[0] + dx*u, s.Self[1] + dy*u, s.Self[2] + v*t - 400*t*t}
			path := trace(from, at)
			if !path.Valid || path.StartSolid || path.Fraction < 1 {
				return
			}
			from = at
		}
	}
	jump := &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, phase: 2,
		speed: 260, steerVelocity: true, motionMsec: 25, ware1TrackLeap: leg}
	if leg == 1 {
		back := s.Self
		for d := 6.0; d <= 36; d += 6 {
			at := quake.Vec3{s.Self[0] - dx/distance*d, s.Self[1] - dy/distance*d, s.Self[2]}
			path := trace(back, at)
			if !path.Valid || path.StartSolid || path.Fraction < 1 || !supported(at) {
				return
			}
			back = at
		}
		jump.runup, jump.speed, jump.phase = back, distance/.65, 0
		jump.takeoffRadius, jump.preciseTakeoff, jump.retreatSpeed = 2, true, 80
	}
	p.jump = jump
}
