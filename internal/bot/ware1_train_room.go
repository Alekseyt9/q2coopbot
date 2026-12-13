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

func (p *Planner) ware1OnTrainBank(s quake.Snapshot) bool {
	if !s.OnGround || math.Abs(s.Self[2]+199.875) >= 4 {
		return false
	}
	if s.Self[1] < -2171 {
		return true
	}
	// A player hull can already stand on the south bank while its
	// center is still over the track. Verify the static bank and the
	// onward walk instead of routing back across the live tracks.
	if s.Self[1] >= -2152 || s.Self[0] < -864 || s.Self[0] > -100 || p.World.Geometry == nil || p.Nav == nil {
		return false
	}
	below := s.Self
	below[2] -= 2
	floor := p.World.Geometry.TracePlayerWithEntities(s.Self, below, false, nil, nil)
	if !floor.Valid || floor.StartSolid || floor.Fraction >= 1 || floor.Normal[2] < .7 || p.World.Geometry.PlayerTouchesHazard(s.Self) {
		return false
	}
	route, ok := p.Nav.Route(s.Self, ware1TrainConsole)
	return ok && len(route) > 0 && route[0].Kind == 2 && route[0].Position[1] <= s.Self[1]
}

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
		x < -233 || x > -100 || y < -2445 || y > -2208 || z < -203 || z > -175 {
		return cmd, false
	}
	// Circle the console and step up onto the raised pickup platform.
	target := quake.Vec3{-164, ware1RaisedCube[1], z}
	if y > -2270 || x < -205 {
		if y < -2350 || math.Abs(z+199.875) > 2 {
			return cmd, false
		}
		// The raised brush blocks the north face of the pickup. Use
		// the floor along its west side to approach it from the south.
		switch {
		case x > -216 && y > -2240:
			target = quake.Vec3{-220, -2220, z}
		case x <= -212 && y > -2330:
			target = quake.Vec3{-220, -2340, z}
		case y <= -2330:
			target = quake.Vec3{-194, -2340, z}
		default:
			return cmd, false
		}
	} else if x > -161 {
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
	if !ware1CubeTrial(s) || !p.ware1Cubes.secondCubePicked || p.goalPoint != ware1TrackSwitch ||
		p.Nav == nil || !g.MovementComplete() || !s.OnGround ||
		s.Health <= 0 || campaignConfirmedThreat(s) || math.Abs(x+164) > 24 ||
		y < -2324 || y >= -2218 || math.Abs(z+181.875) > 2 {
		return cmd, false
	}
	// The south edge leads back under the platform and repeats the jump.
	// Use the north tread, which joins the corridor to the track switch.
	landing := quake.Vec3{min(x, -164), -2210, -199.875}
	if _, ok := p.Nav.Route(landing, ware1TrackSwitch); !ok {
		return cmd, false
	}
	move := worldMove(cmd, s, landing[0]-x, landing[1]-y, 85, false)
	probe := move
	probe.Msec = 100
	if !p.ware1GroundMoveClear(s, probe, s.Movers) {
		return cmd, false
	}
	p.routeKnown = false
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

// Stay on the upper track lip until the AAS can route from that level.
func (p *Planner) ware1TrackLipRejoin(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	route := p.World.Route
	if !ware1CubeTrial(s) || p.World.Goal != "reach_level_exit" || s.Health <= 0 || p.Nav == nil ||
		!p.World.Geometry.MovementComplete() || x < -158 || x > -108 || y < -1142 || y > -1109 || math.Abs(z+39.875) > 2 ||
		len(route) == 0 || route[0].Kind != 2 || route[0].Position[2] > z-160 {
		return cmd, false
	}
	if !s.OnGround {
		// Give a stationary arrival one frame to establish ground contact
		// before applying movement near the lip.
		if s.SelfVelocity != (quake.Vec3{}) {
			return cmd, false
		}
		cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
		p.World.Command.MoveSource = "ware1_track_lip_wait"
		return cmd, true
	}
	move := worldMove(cmd, s, 0, -1, 170, true)
	move.Up = 0
	probe := move
	probe.Msec = 100
	step := predictCombatGroundStep(s, probe)
	if step == nil {
		return cmd, false
	}
	velocity := step.Velocity
	velocity[2] = -80
	landing, ok := p.bunk1SupportedRouteStep(s.Self, velocity, s.Movers, s.CollisionBodies)
	if !ok || landing[1] > y-2 || math.Abs(landing[2]-z) > 2 {
		return cmd, false
	}
	p.routeKnown = false
	p.World.Command.MoveSource = "ware1_track_lip_rejoin"
	return move, true
}

func (p *Planner) ware1EastTrackStairRejoin(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !ware1CubeTrial(s) || p.World.Goal != "reach_level_exit" || p.World.Navigation != "unreachable" ||
		!s.OnGround || s.Health <= 0 || p.Nav == nil || !p.World.Geometry.MovementComplete() ||
		x < 594 || x > 688 || y < -1210 || y > -1110 || math.Abs(z+55.875) > 2 {
		return cmd, false
	}
	steps := 4
	if y > -1160 {
		// Combat can push the player farther along the same brush. Require
		// its observed closed position before considering the longer retreat.
		steps = 0
		for _, mover := range s.Movers {
			if mover.Model == 80 && mover.Origin == (quake.Vec3{}) {
				steps = 8
				break
			}
		}
	}
	// An observed brush can cover the east treads. Its south edge still
	// connects to the upper aisle without dropping through the brush.
	for _, direction := range [][2]float64{{1, 0}, {0, -1}} {
		dx, dy := direction[0], direction[1]
		move := worldMove(cmd, s, dx, dy, 170, true)
		move.Up = 0
		probe := move
		probe.Msec = 100
		state := s
		for range steps {
			step := predictCombatGroundStep(state, probe)
			if step == nil {
				break
			}
			velocity := step.Velocity
			velocity[2] = -80
			landing, ok := p.bunk1SupportedRouteStep(state.Self, velocity, s.Movers, s.CollisionBodies)
			if !ok || (landing[0]-state.Self[0])*dx+(landing[1]-state.Self[1])*dy < 2 || math.Abs(landing[2]-state.Self[2]) > 18 {
				break
			}
			if _, ok := p.Nav.Route(landing, p.goalPoint); ok {
				p.routeKnown = false
				p.World.Command.MoveSource = "ware1_east_track_stair_rejoin"
				return move, true
			}
			state.Self, state.SelfVelocity = landing, step.Velocity
		}
	}
	return cmd, false
}

func (p *Planner) ware1EastTrackDoorDependency(s quake.Snapshot) *CampaignDependency {
	const doorModel, buttonModel = 80, 44
	if !ware1CubeTrial(s) || s.Frame < p.campaignDependencyRetry || p.Nav == nil || !p.World.Geometry.MovementComplete() ||
		s.Health <= 0 || p.routeIndex+1 >= len(p.route) {
		return nil
	}
	entry, landing := p.route[p.routeIndex], p.route[p.routeIndex+1]
	from, to := entry.Position, landing.Position
	from[2] += .125
	to[2] += .125
	if entry.Kind != 7 || landing.Kind != 7 || entry.ToArea != landing.ToArea ||
		from[0] < 590 || from[0] > 690 || from[1] < -1200 || from[1] > -905 || math.Abs(from[2]+39.875) > 1 ||
		from[2]-to[2] < 24 || quake.Distance(s.Self, from) > 32 {
		return nil
	}
	g := p.World.Geometry
	for _, mover := range s.Movers {
		if mover.Model != doorModel || g.MoverHullClear(mover, from, to) {
			continue
		}
		for _, button := range g.Entities {
			if button.Model != buttonModel || button.Class != "func_button" || button.Health != 0 {
				continue
			}
			chain := g.ButtonDoorChain(buttonModel, doorModel)
			if len(chain) == 0 {
				return nil
			}
			if d := p.campaignTouchButtonDependency(s, mover, quake.Activation{Trigger: button, Chain: chain}, true); d != nil {
				d.ProbeFrom, d.ProbeTo = from, to
				return d
			}
		}
	}
	return nil
}

func (p *Planner) planWare1WestPlatformExit(s quake.Snapshot) bool {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	route := p.World.Route
	g := p.World.Geometry
	// A corner detour can prepend a short point on the moving brush.
	// Check the first real AAS reach when it is still below the deck.
	if len(route) >= 2 && route[0].ToArea == 0 && route[0].Kind == 2 &&
		quake.Distance(route[0].Position, s.Self) <= 20 && route[1].ToArea != 0 {
		route = route[1:]
	}
	if !ware1CubeTrial(s) || p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 || p.Nav == nil || !g.MovementComplete() ||
		x > -1110 || y < -1844 || y > -1736 || math.Abs(z+97.875) > 2 ||
		len(route) == 0 || route[0].Kind != 2 || route[0].Position[2] > z-40 {
		return false
	}
	for _, mover := range s.Movers {
		if mover.Model != 12 || math.Abs(mover.Origin[2]+250) > 1 {
			continue
		}
		// The lowered brush extends west of the AAS walking reach.
		// Include its actual rim, but require support under the player.
		model, ok := g.Model(mover.Model)
		if !ok || x < model.Min[0]+mover.Origin[0] {
			return false
		}
		feet := s.Self
		feet[2] -= 2
		support := g.TracePlayerWithEntities(s.Self, feet, false, []quake.Mover{mover}, nil)
		if !support.Valid || support.StartSolid || support.Fraction >= 1 || support.Normal[2] < .7 {
			return false
		}
		// The lowered brush still supports the player above the AAS route.
		// Use the checked opening north of the false walk-off.
		above := quake.Vec3{x, -1705, z}
		below := quake.Vec3{x, -1705, z - 100}
		top := g.TracePlayerWithEntities(s.Self, above, false, s.Movers, s.CollisionBodies)
		floor := g.TracePlayerWithEntities(above, below, false, s.Movers, s.CollisionBodies)
		if !top.Valid || top.StartSolid || top.Fraction < 1 || !floor.Valid || floor.StartSolid ||
			floor.Fraction >= 1 || floor.Normal[2] < .7 || z-floor.End[2] < 40 || g.PlayerTouchesHazard(floor.End) ||
			g.LaserMoveHazard(s.Self, above) || g.LaserMoveHazard(above, floor.End) {
			return false
		}
		landing := floor.End
		landing[2] += .125
		damage := estimatedDropDamage(z-landing[2], s.SelfVelocity[2], s.Gravity)
		if !affordableDrop(s.Health, damage) {
			return false
		}
		if _, ok := p.Nav.Route(landing, p.goalPoint); !ok {
			return false
		}
		p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, phase: 2, speed: 140, drop: true, expectedDamage: damage}
		return true
	}
	return false
}

func (p *Planner) planWare1BarrelDismount(s quake.Snapshot) bool {
	g := p.World.Geometry
	if !ware1CubeTrial(s) || p.World.Goal != "reach_level_exit" || !s.OnGround || s.Ducked || s.Health <= 0 ||
		p.jump != nil || p.elevator != nil || p.Nav == nil || !g.MovementComplete() || len(s.Barrels) == 0 {
		return false
	}
	// Raise the probe by two network position increments so a player resting
	// on the barrel does not start inside its expanded collision hull.
	start := s.Self
	start[2] += .25
	feet := start
	feet[2] -= 2
	static := g.TracePlayerWithEntities(start, feet, false, s.Movers, nil)
	if !static.Valid || static.StartSolid || static.Fraction < 1 {
		return false
	}
	for i := range s.Barrels {
		barrel := s.Barrels[i]
		if quake.Horizontal(s.Self, barrel.Origin) > 46 {
			continue
		}
		support := g.TracePlayerWithEntities(start, feet, false, nil, s.Barrels[i:i+1])
		if !support.Valid || support.StartSolid || support.Fraction >= 1 || support.Normal[2] < .7 {
			continue
		}
		away := math.Atan2(s.Self[1]-barrel.Origin[1], s.Self[0]-barrel.Origin[0])
		for _, turn := range []float64{0, math.Pi / 4, -math.Pi / 4} {
			above := start
			above[0] += 48 * math.Cos(away+turn)
			above[1] += 48 * math.Sin(away+turn)
			below := above
			below[2] -= 48
			path := g.TracePlayerWithEntities(start, above, false, s.Movers, s.CollisionBodies)
			floor := g.TracePlayerWithEntities(above, below, false, s.Movers, s.CollisionBodies)
			if !path.Valid || path.StartSolid || path.Fraction < 1 || !floor.Valid || floor.StartSolid ||
				floor.Fraction >= 1 || floor.Normal[2] < .7 || above[2]-floor.End[2] < 18 ||
				g.PlayerTouchesHazard(floor.End) || g.LaserMoveHazard(start, above) || g.LaserMoveHazard(above, floor.End) {
				continue
			}
			landing := floor.End
			landing[2] += .125
			damage := estimatedDropDamage(s.Self[2]-landing[2], s.SelfVelocity[2], s.Gravity)
			if !affordableDrop(s.Health, damage) {
				continue
			}
			if _, ok := p.Nav.Route(landing, p.goalPoint); !ok {
				continue
			}
			p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, phase: 2, speed: 90, drop: true, expectedDamage: damage}
			return true
		}
	}
	return false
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

// A fall off the west end of the train bank can leave the player on
// either side of the track supports, even after collecting all cubes.
// Each side has a continuous strip of floor. Cross only at the ladder.
func (p *Planner) ware1OuterTrackLane(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if x < -863 || x >= 157 || y < -2100 || y > -1990 || math.Abs(z+327.875) > 1 ||
		!s.PMStateKnown || !s.OnGround && s.SelfVelocity != (quake.Vec3{}) {
		return cmd, false
	}
	lane := -2010.0
	if y < -2048 {
		if x >= -214 {
			return cmd, false
		}
		lane = -2080
	}
	target := quake.Vec3{158, lane, z}
	if math.Abs(lane-y) > 2 && x < 142 {
		target[0] = x
	} else if x >= 142 {
		target[1] = y
	}
	if keepAim && (p.World.Goal != "reach_level_exit" || !bunk1MoveMaintainsEnemyDistance(s, target)) {
		return cmd, false
	}
	move := worldMove(cmd, s, target[0]-x, target[1]-y, min(85, 10*quake.Horizontal(s.Self, target)), keepAim)
	move.Up = -200
	next, reason := p.World.Geometry.ForecastDryStep(s, move)
	if reason != "" || !next.OnGround || math.Abs(next.Self[2]-z) > 1 ||
		quake.Horizontal(next.Self, target) >= quake.Horizontal(s.Self, target) ||
		p.World.Geometry.PlayerTouchesHazard(next.Self) {
		return cmd, false
	}
	p.World.Command.MoveSource = "ware1_track_lane"
	return move, true
}

func (p *Planner) ware1TrackUnderpass(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !ware1CubeTrial(s) || !p.ware1Cubes.secondCubePicked || p.World.Geometry == nil ||
		s.Health <= 0 || (!keepAim && campaignConfirmedThreat(s)) || z < -330 || z > -321 {
		return cmd, false
	}
	if move, ok := p.ware1OuterTrackLane(s, cmd, keepAim); ok {
		return move, true
	}
	if !s.OnGround || x < -214 || x > 174 || y < -2100 || y > -2032 {
		return cmd, false
	}
	for _, mover := range s.Movers {
		if x >= 142 && (mover.Model == 46 && mover.Origin != (quake.Vec3{}) ||
			mover.Model == 11 && mover.Origin[2] >= 344) {
			return cmd, false
		}
	}
	// Follow the low ledge around the rubble before turning onto the switch.
	target := quake.Vec3{160, -2048, z}
	switch {
	case x < -38:
		// The crouch lane starts past the rubble. Approach it on the
		// standing lane before shifting south under the overhang.
		target = quake.Vec3{-33, -2075, z}
		if x > -88 && y < -2077 {
			target[0] = x
		}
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
	if keepAim && (p.World.Goal != "reach_level_exit" || !bunk1MoveMaintainsEnemyDistance(s, target)) {
		return cmd, false
	}
	move := worldMove(cmd, s, target[0]-x, target[1]-y, min(80, distance*10), keepAim)
	if x < -38 {
		move.Up = 0
	} else {
		move.Up = -200
	}
	probe := move
	probe.Msec = 100
	if !p.ware1GroundMoveClear(s, probe, s.Movers) && !p.ware1StepUpClear(s, probe) {
		return cmd, false
	}
	p.World.Command.MoveSource = "ware1_track_underpass"
	return move, true
}

func (p *Planner) ware1TrackLadder(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	g := p.World.Geometry
	if !ware1CubeTrial(s) || !p.ware1Cubes.secondCubePicked ||
		g == nil || s.Health <= 0 || (!keepAim && campaignConfirmedThreat(s)) ||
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
	if keepAim && (p.World.Goal != "reach_level_exit" || p.goalPoint != ware1TrackSwitch) {
		return cmd, false
	}
	center := (model.Min[0]+model.Max[0])/2 + ladder.Origin[0]
	front := model.Min[1] + ladder.Origin[1] - 16
	// Switch to climbing before a full walking step would clip the face.
	if y < front-7 || math.Abs(x-center) > 4 {
		if !s.OnGround {
			return cmd, false
		}
		target := quake.Vec3{center, front - .125, z}
		if keepAim && math.Abs(x-center) > 4 {
			target[1] = y
		}
		if keepAim && !bunk1MoveMaintainsEnemyDistance(s, target) {
			return cmd, false
		}
		move := worldMove(cmd, s, target[0]-x, target[1]-y, min(70, 10*math.Hypot(center-x, front-y)), keepAim)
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

func (p *Planner) ware1LeaveTrackLadder(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	g := p.World.Geometry
	if !ware1CubeTrial(s) || !p.ware1Cubes.secondCubePicked ||
		g == nil || s.Health <= 0 || x < 128 || x > 192 || y < -1940 || y > -1908 || z < -98 || z > -32 {
		return cmd, false
	}
	// Native movement can leave the bot standing on the raised ladder,
	// above the shelf that marks a completed climb.
	above := quake.Vec3{x, -1904, z}
	below := above
	below[2] = -108
	path := g.TracePlayerWithEntities(s.Self, above, false, s.Movers, s.CollisionBodies)
	floor := g.TracePlayerWithEntities(above, below, false, s.Movers, s.CollisionBodies)
	if !path.Valid || path.StartSolid || path.Fraction < 1 || !floor.Valid || floor.StartSolid ||
		floor.Fraction == 1 || floor.Normal[2] < .7 || math.Abs(floor.End[2]+103.875) > 2 ||
		g.PlayerTouchesHazard(floor.End) || !affordableWare1ExitDrop(s.Health, estimatedDropDamage(z-floor.End[2], s.SelfVelocity[2], s.Gravity)) {
		return cmd, false
	}
	move := worldMove(cmd, s, 0, 1, 100, keepAim)
	move.Up = 0
	p.World.Command.MoveSource = "ware1_ladder_egress"
	return move, true
}

// The lip above the north track ramp has no outgoing AAS reach.
// Check the small step down onto the adjoining floor before following it.
func (p *Planner) ware1TrackNorthLip(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !p.ware1CubeRequired(s) || p.World.Goal != "reach_level_exit" || p.World.Navigation != "unreachable" ||
		p.Nav == nil || !p.World.Geometry.MovementComplete() || p.jump != nil || p.elevator != nil ||
		!s.OnGround || s.Health <= 0 || x < -368 || x > -288 || y < -1312 || y > -1296 || math.Abs(z+15.875) > 2 {
		return cmd, false
	}
	const speed = 90.0
	for _, dx := range []float64{1, -1} {
		move := worldMove(cmd, s, dx, 1, speed, true)
		move.Up = 0
		probe := move
		probe.Msec = 100
		step := predictCombatGroundStep(s, probe)
		if step == nil || step.Velocity[1] < speed/3 {
			continue
		}
		at := s.Self
		for i := range 3 {
			velocity := quake.Vec3{dx * speed / math.Sqrt2, speed / math.Sqrt2, -80}
			if i == 0 {
				velocity[0], velocity[1] = step.Velocity[0], step.Velocity[1]
			}
			next, ok := p.bunk1SupportedRouteStep(at, velocity, s.Movers, s.CollisionBodies)
			if !ok {
				break
			}
			at = next
			at[2] += .01
			if p.Nav.ExactAreaFor(at) != 2319 {
				continue
			}
			if _, ok := p.Nav.Route(at, p.goalPoint); ok {
				p.routeKnown = false
				p.World.Command.MoveSource = "ware1_track_north_lip"
				return move, true
			}
		}
	}
	return cmd, false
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
		x < -42 || (x < -38 && z < -42) || x > 240 || y < -1954 || y > -1620 || z < -106 || z > -37 ||
		(x > 228 && (y > -1808 || math.Abs(z+103.875) > 2)) ||
		(y < -1936 && (x < 92 || math.Abs(z+103.875) > 2)) {
		return cmd, false
	}
	// Climb the ramp west of the alcove, then follow the duct north
	// until the AAS can route from its next area again.
	target := quake.Vec3{-28, -1888, z}
	switch {
	case x >= 64 && x < 92 && y > -1884 && math.Abs(z+103.875) <= 2:
		// If combat pushes the bot against the side of the ramp, step
		// back onto the shelf before aligning with its entrance.
		target = quake.Vec3{100, y, z}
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
		x < 584 || x > 748 || y < -1000 || y > -910 || z < -58 || z > -37 {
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
	if y < -944 || hatch.Origin != (quake.Vec3{}) || button.Origin != (quake.Vec3{}) {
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

	// Prefer the higher south shelf once the hatch has uncovered it.
	// At low health it avoids the damage from the deeper central drop.
	for _, entry := range [][2]float64{{650, -956}, {650, s.Self[1]}} {
		above := quake.Vec3{entry[0], entry[1], s.Self[2]}
		below := above
		below[2] -= 200
		path := g.TracePlayerWithEntities(s.Self, above, false, s.Movers, s.CollisionBodies)
		floor := g.TracePlayerWithEntities(above, below, false, s.Movers, s.CollisionBodies)
		damage := estimatedDropDamage(s.Self[2]-floor.End[2], s.SelfVelocity[2], s.Gravity)
		if !path.Valid || path.StartSolid || path.Fraction < 1 || !floor.Valid || floor.StartSolid ||
			floor.Fraction == 1 || floor.Normal[2] < .7 || floor.End[2] > -165 ||
			!affordableDrop(s.Health, damage) || g.PlayerTouchesHazard(floor.End) {
			continue
		}
		landing := floor.End
		landing[2] += .125
		if _, ok := p.Nav.Route(landing, quake.Vec3{343, -736, -231.875}); !ok {
			continue
		}
		p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, phase: 2,
			speed: 100, drop: true, expectedDamage: damage}
		move, active := p.jumpCommand(cmd)
		p.World.Command.MoveSource = "ware1_storage_hatch_drop"
		return move, active
	}
	return cmd, false
}

var (
	ware1HoistButtonApproach = quake.Vec3{986, -624, -359.875}
	ware1HoistStaging        = quake.Vec3{625, -444, -487.875}
)

func (p *Planner) ware1StoragePitRimDrop(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if p.jump != nil && p.jump.ware1PitRimDrop {
		move, active := p.jumpCommand(cmd)
		p.World.Command.MoveSource = "ware1_storage_pit_rim_drop"
		return move, active
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	g := p.World.Geometry
	if !ware1CubeTrial(s) || p.goalPoint != ware1HoistButtonApproach || p.Nav == nil || p.jump != nil || g == nil ||
		!s.OnGround || s.Ducked || s.Health <= 0 ||
		x < 649 || x > 664 || y < -411 || y > -394 || math.Abs(z+462.875) > 2 {
		return cmd, false
	}
	// The AAS labels this shallow drop as a walk. Verify the low
	// floor in the aisle before stepping off the pit rim.
	above := quake.Vec3{688, -435, z}
	below := quake.Vec3{688, -435, -498}
	path := g.TracePlayerWithEntities(s.Self, above, false, s.Movers, s.CollisionBodies)
	floor := g.TracePlayerWithEntities(above, below, false, s.Movers, s.CollisionBodies)
	// The rounded origin can overlap the rim. Require a clear swept
	// exit from that overlap and an unobstructed drop column.
	if !path.Valid || path.AllSolid || path.Fraction < 1 || !floor.Valid || floor.StartSolid ||
		floor.Fraction == 1 || floor.Normal[2] < .7 || math.Abs(floor.End[2]+487.875) > 2 ||
		g.PlayerTouchesHazard(floor.End) || g.LaserMoveHazard(s.Self, floor.End) {
		return cmd, false
	}
	landing := floor.End
	landing[2] += .125
	if _, ok := p.Nav.Route(landing, p.goalPoint); !ok {
		return cmd, false
	}
	damage := estimatedDropDamage(z-landing[2], s.SelfVelocity[2], s.Gravity)
	if damage != 0 {
		return cmd, false
	}
	p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, speed: 115, phase: 2, drop: true, ware1PitRimDrop: true}
	move, active := p.jumpCommand(cmd)
	p.World.Command.MoveSource = "ware1_storage_pit_rim_drop"
	return move, active
}

func (p *Planner) ware1StairDescent(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	route := p.World.Route
	if !ware1CubeTrial(s) || p.ware1Cubes.flagPicked ||
		p.World.Geometry == nil || p.World.Goal != "reach_level_exit" || !s.OnGround || s.Ducked || s.Health <= 0 ||
		p.jump != nil || p.elevator != nil || len(route) == 0 || route[0].Kind != 2 {
		return cmd, false
	}
	first := route[0]
	var centerX, speed float64
	var source string
	switch {
	case (p.ware1Cubes.thirdCubePicked || p.World.Campaign != nil && p.World.Campaign.State == "collect_ware1_power_cube") &&
		x >= 608 && x <= 672 && y >= -1160 && y <= -850 && z >= -234 && z <= -70 &&
		math.Abs(first.Position[0]-640) <= 2 && first.Position[1] >= y-8 && first.Position[1] <= -842:
		centerX, speed, source = 640, 115, "ware1_storage_stair_descent"
	case p.ware1Cubes.thirdCubePicked && x >= -352 && x <= -318 && y >= -1336 && y <= -1292 && z >= -26 && z <= -14 &&
		(first.ToArea == 2327 || first.ToArea == 2319):
		// The two vent steps are close together. Move slowly enough to
		// check each tread before reaching the next drop.
		centerX, speed, source = -340, 65, "ware1_vent_stair_descent"
	default:
		return cmd, false
	}
	nextX := math.Max(-8, math.Min(8, centerX-x))
	move := worldMove(cmd, s, nextX, 20, speed, true)
	move.Up = 0
	probe := move
	probe.Msec = 100
	if !p.ware1GroundMoveClear(s, probe, s.Movers) {
		return cmd, false
	}
	p.World.Command.MoveSource = source
	return move, true
}

func (p *Planner) ware1ClimbRouteLadder(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g := p.World.Geometry
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !p.ware1Cubes.thirdCubePicked || p.ware1Cubes.flagPicked || g == nil ||
		p.World.Goal != "reach_level_exit" || s.Health <= 0 || s.OnGround ||
		len(p.World.Route) == 0 || p.World.Route[0].Kind != 6 ||
		p.World.Route[0].Position[2] <= z {
		return cmd, false
	}

	var towardLanding quake.Vec3
	var floorZ float64
	var source string
	switch {
	case math.Abs(x+324) <= 6 && y >= -1346 && y <= -1330 && z >= -232 && z <= 16:
		towardLanding = quake.Vec3{x, -1326, z}
		floorZ, source = -15.875, "ware1_vent_return_ladder"
	case p.goalPoint == ware1HoistButtonApproach && x >= 915 && x <= 936 &&
		math.Abs(y+736) <= 10 && z >= -488 && z <= -304:
		towardLanding = quake.Vec3{940, y, z}
		floorZ, source = -327.875, "ware1_storage_ladder"
	default:
		return cmd, false
	}

	// Turning to shoot can break ladder contact. Climb the verified
	// shaft and step onto its landing before aiming at the threat again.
	across := g.TracePlayerWithEntities(s.Self, towardLanding, false, s.Movers, s.CollisionBodies)
	if !across.Valid || across.StartSolid {
		return cmd, false
	}
	look := towardLanding
	dx, dy := towardLanding[0]-x, towardLanding[1]-y
	if across.Fraction < 1 {
		// Native pmove checks for ladder contact a unit ahead.
		distance := math.Hypot(dx, dy)
		if across.Fraction*distance >= 1 {
			return cmd, false
		}
		up := s.Self
		up[2] += 20
		trace := g.TracePlayerWithEntities(s.Self, up, false, s.Movers, s.CollisionBodies)
		if !trace.Valid || trace.StartSolid || trace.Fraction < 1 {
			return cmd, false
		}
		look = quake.Vec3{x + 100*dx/distance, y + 100*dy/distance, z + 100}
	} else {
		below := towardLanding
		below[2] = floorZ - 8
		floor := g.TracePlayerWithEntities(towardLanding, below, false, s.Movers, s.CollisionBodies)
		if !floor.Valid || floor.StartSolid || floor.Fraction == 1 || floor.Normal[2] < .7 ||
			math.Abs(floor.End[2]-floorZ) > 2 ||
			g.PlayerTouchesHazard(floor.End) {
			return cmd, false
		}
	}
	cmd.Pitch, cmd.Up = quake.PitchTo(s.Self, look, s.DeltaAngles[0]), 0
	cmd = worldMove(cmd, s, dx, dy, 150, false)
	cmd.Buttons &^= 1
	p.World.Command.MoveSource = source
	p.World.Command.AimSource = "route"
	return cmd, true
}

func (p *Planner) ware1StagingDescent() bool {
	// A fall below the return ladder requires the same shaft again.
	// The cargo hoists stay powered, so the button is no longer our goal.
	return p.goalPoint == ware1HoistStaging && p.ware1Cubes.storageHoistsStarted &&
		!p.ware1Cubes.storageHoistExited && !p.ware1Cubes.flagPicked
}

func (p *Planner) ware1StorageLowerLift(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	p.observeWare1StorageLift(s)
	if p.jump != nil && p.jump.ware1LiftExit || p.planWare1ObstructedLiftExit(s) {
		decision := p.World.Command
		move, ok := p.jumpCommand(quake.UserCmd{Msec: cmd.Msec})
		if !keepAim {
			p.World.Command.MoveSource = "ware1_obstructed_lift_exit"
			return move, ok
		}
		decision.Skill = p.World.Command.Skill
		decision.MoveSource = "ware1_obstructed_lift_exit"
		decision.MoveLimitReason = p.World.Command.LimitReason
		p.World.Command = decision
		return copyRouteMovement(cmd, move, s), ok
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	g := p.World.Geometry
	staging := p.ware1StagingDescent()
	if !ware1CubeTrial(s) || !p.ware1Cubes.thirdCubePicked || p.ware1Cubes.storageHoistsStarted && !staging ||
		g == nil || s.Health <= 0 || !keepAim && campaignConfirmedThreat(s) {
		return cmd, false
	}
	const exitY = -720
	if s.OnGround && (p.goalPoint == ware1HoistButtonApproach || staging) && math.Abs(z+487.875) <= 2 &&
		x >= 455 && x <= 524 && y >= -744 && (y <= -700 || x >= 460 && y <= -669) {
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
	if s.OnGround && (p.goalPoint == ware1HoistButtonApproach || staging) && math.Abs(z+487.875) <= 2 &&
		lift.SolidKnown && lift.Solid == 31 && math.Abs(lift.Origin[2]) <= 1 &&
		x >= 380 && x < 460 && y >= -680 && y <= -669 {
		// Once the hoist rises, its shaft blocks the direct turn toward
		// the aisle. Clear the eastern lip first, then turn into the aisle.
		target := quake.Vec3{472, y, z}
		if bunk1MoveMaintainsEnemyDistance(s, target) {
			if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "ware1_storage_lift_egress", 140); ok {
				return move, true
			}
		}
	}
	// The ground trace also hits fixed world geometry. Yield to the
	// route when the platform is well above or below the player's floor.
	onUpperEastLedge := x >= 368 && math.Abs(z+231.875) <= 2 && lift.Origin[2] < -18
	underRaisedLift := math.Abs(z+487.875) <= 2 && lift.Origin[2] >= -18
	if onUpperEastLedge || underRaisedLift {
		return cmd, false
	}
	below := s.Self
	below[2]--
	foot := g.TracePlayerWithMovers(s.Self, below, s.Ducked, []quake.Mover{lift})
	riding := s.OnGround && foot.Valid && !foot.StartSolid && foot.Fraction < 1 && foot.Normal[2] >= .7
	if riding && staging {
		// The static west bank also passes the ground trace. When the
		// cab is below it, step back to the waiting spot first.
		_, riding = g.MoverFooting(lift, s.Self, 2)
	}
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

// Door 42 reverses each time an actor underneath blocks its descent.
// The platform may never touch the low floor. Use the open east aisle
// only with a real obstruction and a verified zero-damage walk-off.
// A fallen actor can block door 42 for multiple cycles after it drops
// out of the enemy list. Observe an actual reversal short of the lower
// stop. Never infer an obstruction from one sample of an ascending car.
type ware1LiftTravel struct {
	id, frame            int
	height               float64
	descending, reversed bool
}

func (p *Planner) observeWare1StorageLift(s quake.Snapshot) {
	w := &p.ware1Cubes.lowerLift
	if !p.Campaign || s.Map != "ware1" || s.Health <= 0 || s.Teammate != nil || !p.ware1Cubes.thirdCubePicked || !s.OnGround ||
		s.Self[0] < 350 || s.Self[0] > 450 || s.Self[1] < -808 || s.Self[1] > -666 || !p.World.Geometry.MovementComplete() {
		*w = ware1LiftTravel{}
		return
	}
	if w.frame == s.Frame && w.id > 0 {
		return
	}
	for _, m := range s.Movers {
		if m.Model != 42 || !m.SolidKnown || m.Solid != 31 || m.Angles != (quake.Vec3{}) || m.ID <= 0 {
			continue
		}
		if _, ok := p.World.Geometry.MoverFooting(m, s.Self, 2); !ok {
			break
		}
		z := m.Origin[2]
		if w.id != m.ID || s.Frame != w.frame+1 || math.Abs(z-w.height) > 7 || z <= -242 || z >= -120 {
			*w = ware1LiftTravel{id: m.ID, frame: s.Frame, height: z}
			return
		}
		if z < w.height {
			w.descending = true
		}
		if z > w.height && w.descending && w.height < -155 {
			w.reversed = true
		}
		w.frame, w.height = s.Frame, z
		return
	}
	*w = ware1LiftTravel{}
}

func (p *Planner) planWare1ObstructedLiftExit(s quake.Snapshot) bool {
	if s.Map != "ware1" || p.jump != nil || p.elevator != nil || !s.OnGround || s.Ducked || s.Health <= 0 ||
		p.Nav == nil || (p.goalPoint != ware1HoistButtonApproach || p.ware1Cubes.storageHoistsStarted) && !p.ware1StagingDescent() || !ware1CubeTrial(s) ||
		!p.ware1Cubes.thirdCubePicked || !p.World.Geometry.MovementComplete() ||
		s.Self[0] < 370 || s.Self[0] > 432 || s.Self[1] < -766 || s.Self[1] > -700 ||
		s.Self[2] < -422 || s.Self[2] > -365 || math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1]) > 32 {
		return false
	}
	g := p.World.Geometry
	deck := false
	for _, m := range s.Movers {
		if m.Model == 42 && m.SolidKnown && m.Solid == 31 && m.Origin[2] < -125 {
			_, deck = g.MoverFooting(m, s.Self, 2)
			break
		}
	}
	if !deck {
		return false
	}
	w := p.ware1Cubes.lowerLift
	occupied := w.reversed && w.frame == s.Frame && w.id > 0
	for _, e := range s.Enemies {
		lo, hi, solid := e.SolidBounds()
		if solid && e.Origin[2] < s.Self[2]-36 && e.Origin[2]+hi[2] > -513 &&
			e.Origin[0]+hi[0] > 360 && e.Origin[0]+lo[0] < 440 &&
			e.Origin[1]+hi[1] > -792 && e.Origin[1]+lo[1] < -680 {
			occupied = true
			break
		}
	}
	if !occupied {
		return false
	}
	for _, y := range []float64{-702, -686, -720} {
		end := quake.Vec3{520, y, -487.875}
		if estimatedDropDamage(s.Self[2]-end[2], s.SelfVelocity[2], s.Gravity) != 0 {
			return false
		}
		above := end
		above[2] = s.Self[2]
		if t := g.TracePlayerWithEntities(s.Self, above, false, s.Movers, s.CollisionBodies); !t.Valid || t.StartSolid || t.Fraction < 1 || g.LaserMoveHazard(s.Self, above) {
			continue
		}
		clear := true
		for _, x := range []float64{480, 500, 520, 540} {
			a, b := above, end
			a[0], b[0], b[2] = x, x, end[2]-4
			foot := g.TracePlayerWithEntities(a, b, false, s.Movers, s.CollisionBodies)
			if !foot.Valid || foot.StartSolid || foot.Fraction >= 1 || foot.Normal[2] < .7 || math.Abs(foot.End[2]-end[2]) > 2 ||
				g.PlayerTouchesHazard(foot.End) || g.LaserMoveHazard(a, foot.End) {
				clear = false
				break
			}
		}
		if !clear {
			continue
		}
		if _, ok := p.Nav.Route(end, p.goalPoint); !ok {
			continue
		}
		p.jump = &jumpFlight{from: s.Self, landing: end, frame: s.Frame, speed: 138, phase: 2, drop: true, ware1LiftExit: true}
		return true
	}
	return false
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

func (p *Planner) ware1StorageHoistStair(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	g := p.World.Geometry
	if !ware1CubeTrial(s) || !p.ware1Cubes.thirdCubePicked ||
		g == nil || !s.OnGround || s.Health <= 0 || campaignConfirmedThreat(s) ||
		x < 950 || x > 978 || math.Abs(y+727) > 10 {
		return cmd, false
	}
	if p.ware1Cubes.storageHoistsStarted && p.goalPoint == ware1HoistStaging &&
		math.Abs(z+343.875) <= 2 {
		// After pressing the button, climb the same stairs on the way back.
		// Going straight toward the drop from this lower tread hits the riser.
		move := worldMove(cmd, s, 946-x, -727-y, 110, false)
		probe := move
		probe.Msec = 100
		if !p.ware1GroundMoveClear(s, probe, s.Movers) && !p.ware1StepUpClear(s, probe) {
			return cmd, false
		}
		p.World.Command.MoveSource = "ware1_storage_hoist_stair"
		return move, true
	}
	if p.ware1Cubes.storageHoistsStarted || p.goalPoint != ware1HoistButtonApproach || math.Abs(z+327.875) > 2 {
		return cmd, false
	}

	// This is an ordinary step down to the next tread. The generic
	// route guard can mistake its short unsupported span for a gap.
	above := quake.Vec3{980, -727, z}
	below := above
	below[2] -= 18.5
	path := g.TracePlayerWithEntities(s.Self, above, false, s.Movers, s.CollisionBodies)
	floor := g.TracePlayerWithEntities(above, below, false, s.Movers, s.CollisionBodies)
	if !path.Valid || path.StartSolid || path.Fraction < 1 || !floor.Valid || floor.StartSolid ||
		floor.Fraction == 1 || floor.Normal[2] < .7 || math.Abs(floor.End[2]+343.875) > 2 ||
		g.PlayerTouchesHazard(floor.End) {
		return cmd, false
	}
	move := worldMove(cmd, s, above[0]-x, above[1]-y, 90, false)
	probe := move
	probe.Msec = 100
	if !p.ware1GroundMoveClear(s, probe, s.Movers) {
		return cmd, false
	}
	p.World.Command.MoveSource = "ware1_storage_hoist_stair"
	return move, true
}

func (p *Planner) ware1ReturnViaCargoHoist(s quake.Snapshot) bool {
	progress := &p.ware1Cubes
	if !ware1CubeTrial(s) || !progress.flagPicked || !progress.storageHoistsStarted || s.Health <= 0 || p.Nav == nil {
		return false
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !progress.storageHoistExited && math.Abs(x-625) <= 24 && y >= -464 && y <= -410 && z >= -493 && z <= -90 {
		// Keep the hoist as the goal until it has delivered the bot back upstairs.
		return true
	}
	if !s.OnGround || x < 280 || y < -1220 || math.Abs(z+487.875) > 2 {
		return false
	}
	if _, ok := p.ware1CubeRoute(s, ware1HoistStaging); !ok {
		return false
	}
	if progress.storageHoistExited {
		progress.storageHoistExited = false
		p.routeKnown = false
	}
	return true
}

func (p *Planner) ware1StorageCargoHoist(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	g := p.World.Geometry
	progress := &p.ware1Cubes
	if !ware1CubeTrial(s) || !progress.storageHoistsStarted || progress.storageHoistExited ||
		g == nil || s.Health <= 0 || !keepAim && campaignConfirmedThreat(s) {
		return cmd, false
	}
	if !keepAim && p.goalPoint == ware1HoistStaging && p.Nav != nil && p.jump == nil &&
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
		case mover.Origin[2] >= 392 && s.OnGround && (riding || z > -110):
			move = worldMove(move, s, 625-x, -451-y, 110, keepAim)
		case keepAim:
			return cmd, false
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
				if keepAim {
					return cmd, false
				}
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
	onMiddleRail := ware1MiddleTrackRail(s)
	if p.jump != nil && p.jump.ware1TrackLeap == 1 && p.jump.airborne && onMiddleRail {
		p.jump = nil
	}
	if p.jump == nil && s.OnGround && math.Abs(s.Self[2]+231.875) < 2 {
		distance := quake.Horizontal(s.Self, ware1TrainEntrance)
		switch {
		case distance < 10 && !campaignConfirmedThreat(s):
			p.ware1PlanTrackLeap(s, quake.Vec3{-800, -2048, -231.875}, 1)
		case distance <= 28 && p.goalPoint == ware1TrainEntrance && !campaignConfirmedThreat(s):
			// AAS can stop at the edge of the goal area before reaching
			// the supported run-up for the jump.
			move := worldMove(cmd, s, ware1TrainEntrance[0]-s.Self[0], ware1TrainEntrance[1]-s.Self[1], 70, false)
			probe := move
			probe.Msec = 100
			if p.World.Geometry != nil && p.ware1GroundMoveClear(s, probe, s.Movers) {
				p.World.Command.MoveSource = "ware1_track_jump_approach"
				return move, true
			}
		case onMiddleRail:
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

func ware1MiddleTrackRail(s quake.Snapshot) bool {
	return s.OnGround && math.Abs(s.Self[0]+800) < 24 &&
		math.Abs(s.Self[1]+2048) <= 12 && math.Abs(s.Self[2]+231.875) < 2
}

func (p *Planner) ware1TrackJumpWithAim(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if !ware1CubeTrial(s) || !ware1MiddleTrackRail(s) && (p.jump == nil || p.jump.ware1TrackLeap == 0) {
		return cmd, false
	}
	decision := p.World.Command
	move, ok := p.ware1TrackJumpCommand(s, quake.UserCmd{Msec: cmd.Msec})
	if !ok {
		return cmd, false
	}
	decision.MoveSource = p.World.Command.MoveSource
	decision.Skill = p.World.Command.Skill
	decision.MoveLimitReason = p.World.Command.LimitReason
	p.World.Command = decision
	return copyRouteMovement(cmd, move, s), true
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
	runup := 36.0
	if leg == 2 {
		// A jump from rest cannot cross the second gap at 25 ms input
		// steps. Build speed on the supported length of the middle rail.
		runup = 24
	}
	back := s.Self
	for d := 6.0; d <= runup; d += 6 {
		at := quake.Vec3{s.Self[0] - dx/distance*d, s.Self[1] - dy/distance*d, s.Self[2]}
		path := trace(back, at)
		if !path.Valid || path.StartSolid || path.Fraction < 1 || !supported(at) {
			if leg == 1 || d <= 12 {
				return
			}
			break
		}
		back = at
	}
	jump.runup, jump.speed, jump.phase = back, distance/.65, 0
	jump.takeoffRadius, jump.preciseTakeoff, jump.retreatSpeed = 2, true, 80
	p.jump = jump
}
