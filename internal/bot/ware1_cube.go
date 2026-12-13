package bot

import (
	"math"
	"os"

	"q2coopbot/internal/quake"
)

func ware1CubeTrial(s quake.Snapshot) bool {
	return s.Map == "ware1" && s.Teammate == nil && os.Getenv("Q2_WARE1_POWER_CUBE_ROUTE") == "1"
}

// On the lower entrance slope the AAS can point uphill into the side of
// the ramp. Follow its supported edge east before turning onto the landing.
func (p *Planner) ware1EntryRampRejoin(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	route := p.World.Route
	if !p.ware1CubeRequired(s) || p.World.Goal != "reach_level_exit" || !p.World.Geometry.MovementComplete() ||
		p.jump != nil || p.elevator != nil || !s.OnGround || s.Health <= 0 ||
		len(route) == 0 || route[0].Kind != 2 {
		return cmd, false
	}
	if route[0].ToArea == 2057 && x >= -2860 && x <= -2750 && y >= -636 && y < -620 &&
		math.Abs(z-24.125) <= 1 && cmd.Forward == 0 && cmd.Side == 0 {
		// Retrace the supported strip toward the center of the entrance
		// before turning east, clear of the wall along its south edge.
		return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, quake.Vec3{x, -590, z}, "ware1_west_entry_rejoin", 105)
	}
	if x < -2448 || x > -2318 || y < -49 || y > 24 || z < -222 || z > -204 ||
		(route[0].ToArea != 1901 && route[0].ToArea != 1903) {
		return cmd, false
	}
	target := quake.Vec3{-2328, y, z}
	if x >= -2338 {
		target[1] = -54
	}
	move := worldMove(cmd, s, target[0]-x, target[1]-y, 140, true)
	move.Up = 0
	if !p.ware1GroundMoveClear(s, move, s.Movers) && !p.ware1StepUpClear(s, move) {
		return cmd, false
	}
	p.World.Command.MoveSource = "ware1_entry_ramp_rejoin"
	return move, true
}

// A fall under the shortcut button can leave the player between the
// navigation areas. Follow the floor into the ramp's connected approach.
func (p *Planner) ware1FuseRampFoot(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if p.ware1CubeRequired(s) && !p.ware1Cubes.fusePicked && p.World.Goal == "reach_level_exit" &&
		s.OnGround && s.Health > 0 && p.Nav != nil && p.World.Geometry.MovementComplete() && p.jump == nil && p.elevator == nil &&
		x >= -1255 && x <= -1241 && y >= -91 && y <= -58 && math.Abs(z+39.875) < 1 &&
		len(p.World.Route) > 0 && (p.World.Route[0].Kind == 2 ||
		y >= -60.25 && p.World.Route[0].Kind == 7 && p.World.Route[0].ToArea == 1257 && p.Nav.ExactAreaFor(s.Self) == 1286) {
		// AAS 1284 has no outgoing reach. Its fallback connector grazes a
		// wall. The two strips meet just south of the wall at y=-59.75.
		to := quake.Vec3{-1247, -59.75, z}
		if y >= -60.25 {
			to = quake.Vec3{-1262, y, z}
		}
		if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, to, "ware1_fuse_lower_corner", 105); ok {
			p.routeKnown = false
			return move, true
		}
	}
	if !p.ware1CubeRequired(s) || p.ware1Cubes.fusePicked || p.World.Goal != "reach_level_exit" ||
		!s.OnGround || s.Health <= 0 ||
		p.Nav == nil || !p.World.Geometry.MovementComplete() || p.jump != nil || p.elevator != nil ||
		x < -1242 || x > -1216 || y < -90 || y > -72 || math.Abs(z+7.875) > 2 {
		return cmd, false
	}
	if p.World.Navigation != "unreachable" {
		route := p.World.Route
		// The fallback connector can be marked ready while its first
		// eastward segment steps off the ramp without a valid landing.
		if len(route) == 0 || route[0].Kind != 2 || route[0].ToArea != 0 ||
			route[0].Position[0] <= x || math.Abs(route[0].Position[1]-y) > 2 {
			return cmd, false
		}
	}
	move := worldMove(cmd, s, 0, -1, 200, true)
	move.Up = 0
	probe := move
	probe.Msec = 100
	step := predictCombatGroundStep(s, probe)
	if step == nil {
		return cmd, false
	}
	velocity := step.Velocity
	velocity[2] = -80
	at, ok := p.bunk1SupportedRouteStep(s.Self, velocity, s.Movers, s.CollisionBodies)
	if !ok || at[1] >= y-2 {
		return cmd, false
	}
	at[2] += .01
	if _, ok := p.Nav.Route(at, p.goalPoint); !ok {
		return cmd, false
	}
	p.routeKnown = false
	p.World.Command.MoveSource = "ware1_fuse_ramp_foot"
	return move, true
}

func (p *Planner) ware1ClearWestButtonCorner(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	g := p.World.Geometry
	if !ware1CubeTrial(s) || s.Health <= 0 || g == nil ||
		x < -1728 || x > -1714 || y < -161 || y > -151 || z < 7 || z > 14 {
		return cmd
	}
	// The angled lip next to button 109 can pin the air move against
	// the north wall. Step west to the level landing before turning.
	at := s.Self
	at[0] -= 24
	path := g.TracePlayerWithEntities(s.Self, at, s.Ducked, s.Movers, s.CollisionBodies)
	below := at
	below[2] -= 12
	floor := g.TracePlayerWithEntities(at, below, s.Ducked, s.Movers, nil)
	if !path.Valid || path.StartSolid || path.Fraction < 1 ||
		!floor.Valid || floor.StartSolid || floor.Fraction == 1 || floor.Normal[2] < .7 ||
		g.PlayerTouchesHazard(floor.End) {
		return cmd
	}
	cmd.Up = min(cmd.Up, 0)
	p.World.Command.MoveSource = "ware1_west_button_corner"
	return worldMove(cmd, s, -1, 0, 115, true)
}

func (p *Planner) ware1CallLiftCorridor(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !p.ware1CubeRequired(s) || p.World.Geometry == nil || p.World.Goal != "reach_level_exit" ||
		p.jump != nil || (p.elevator != nil && p.elevator.model != 85) || !s.OnGround || s.Health <= 0 ||
		x < -609 || x > -465 || y < -424 || y > -336 || math.Abs(z+103.875) > 2 {
		return cmd, false
	}
	for _, mover := range s.Movers {
		if mover.Model != 85 || !mover.SolidKnown || mover.Solid != 31 || mover.Origin != (quake.Vec3{}) {
			continue
		}
		for _, wp := range p.World.Route {
			if wp.Model != 85 || wp.ElevatorPhase != "board" {
				continue
			}
			if x <= -585 {
				if p.requestWarehouseLift(s, mover) {
					cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
					p.World.Command.MoveSource = "ware1_lift_call_button"
					return cmd, true
				}
				return cmd, false
			}
			// At its upper stop the lift blocks the direct westward
			// AAS approach. The north side has a supported corridor.
			target := quake.Vec3{-596, -344, -103.875}
			if x >= -480 && math.Abs(y-target[1]) > 2 {
				target[0] = -476
			}
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "ware1_lift_call_corridor", 90)
		}
	}
	return cmd, false
}

func (p *Planner) ware1ClearCubeLiftDescent(s quake.Snapshot, cmd quake.UserCmd, model quake.BSPModel, lift quake.Mover) (quake.UserCmd, bool) {
	if lift.Model != 85 || !p.ware1CubeRequired(s) || !s.OnGround || s.Health <= 0 ||
		math.Abs(s.Self[2]+103.875) > 2 {
		return cmd, false
	}
	x, y := s.Self[0], s.Self[1]
	edge := model.Min[0] + lift.Origin[0]
	if x <= edge-18 || x > edge+12 ||
		y < model.Min[1]+lift.Origin[1]-16 || y > model.Max[1]+lift.Origin[1]+16 {
		return cmd, false
	}
	// A player waiting under the platform's west lip makes it reverse
	// before it reaches the boarding floor.
	dx := edge - 25 - x
	move := worldMove(cmd, s, dx, 0, min(140, -dx*9), false)
	move.Up = 0
	probe := move
	probe.Msec = 100
	if !p.ware1GroundMoveClear(s, probe, s.Movers) {
		return cmd, false
	}
	return move, true
}

func (p *Planner) requestWarehouseLift(s quake.Snapshot, platform quake.Mover) bool {
	buttonModel := 0
	switch {
	case platform.Model == 85 && p.ware1CubeRequired(s):
		buttonModel = 84
	case platform.Model == 76 && s.Map == "ware2" && p.ware2Power.unlocked:
		buttonModel = 73
	}
	if buttonModel == 0 || !s.OnGround ||
		p.campaignDependency != nil || s.Frame < p.campaignDependencyRetry || p.Nav == nil || p.World.Geometry == nil {
		return false
	}
	var lift, button quake.MapEntity
	for _, entity := range p.World.Geometry.Entities {
		switch {
		case entity.Model == platform.Model && entity.Class == "func_plat":
			lift = entity
		case entity.Model == buttonModel && entity.Class == "func_button" && entity.Health == 0:
			button = entity
		}
	}
	if lift.TargetName == "" || lift.TargetName != button.Target || platform.Origin != lift.Origin {
		return false
	}
	for _, mover := range s.Movers {
		if mover.Model == button.Model && mover.Origin != button.Origin {
			return false
		}
	}
	d := p.campaignTouchButtonDependency(s, platform, quake.Activation{
		Trigger: button, Chain: []quake.MapEntity{button, lift},
	}, true)
	if d == nil {
		return false
	}
	// Any motion from the initial upper stop confirms the call.
	d.ProbeFrom, d.ProbeTo = s.Self, s.Self
	p.campaignDependency = d
	p.elevator = nil
	p.routeKnown = false
	return true
}

func (p *Planner) warehouseLiftLandingRoute(s quake.Snapshot, ride *elevatorRide, model quake.BSPModel, mover quake.Mover) ([]quake.Waypoint, bool) {
	returnLift := ride.model == 76 && p.ware1Cubes.flagPicked
	ware1Lift := ware1CubeTrial(s) && (ride.model == 85 || ride.model == 96 || returnLift)
	ware2Lift := s.Map == "ware2" && (ride.model == 93 && p.ware2Power.powered ||
		(ride.model == 76 || ride.model == 117) && p.ware2Power.unlocked ||
		ride.model == 61 && p.ware2Power.exitOpened)
	landingRadius := 100.0
	if ride.model == 96 {
		// Combat can carry the bot along the upper deck before the planner
		// gets its first quiet frame to confirm this landing.
		landingRadius = 192
	}
	if !ware1Lift && !ware2Lift || !s.OnGround || p.Nav == nil || p.World.Geometry == nil ||
		(ride.stage != "exit" && ride.stage != "landing_probe" && ride.stage != "landing_unconfirmed") ||
		math.Abs(s.Self[2]-ride.exit[2]) > 8 || quake.Horizontal(s.Self, ride.exit) > landingRadius ||
		!elevatorHullClear(s.Self, model, mover.Origin) || p.Nav.ExactAreaFor(s.Self) <= 0 {
		return nil, false
	}
	if _, ok := p.World.Geometry.GroundDrop(s.Self, .5); !ok {
		return nil, false
	}
	// The cube is on another floor. Confirm this landing against the lift
	// exit height and a usable continuation, rather than the cube's height.
	route, ok := p.ware1CubeRoute(s, p.goalPoint)
	if !ok {
		route, ok = p.Nav.Route(s.Self, p.goalPoint)
	}
	for _, step := range route {
		if step.Model == ride.model && step.ElevatorPhase == "board" {
			return nil, false
		}
	}
	return route, ok
}

func (p *Planner) ware1CubeRequired(s quake.Snapshot) bool {
	i := p.campaignRouteIndex
	return ware1CubeTrial(s) && i >= 0 && i+2 < len(p.CampaignRoute) &&
		p.CampaignRoute[i+1] == "bunk1" && p.CampaignRoute[i+2] == "ware2" &&
		!p.ware1Cubes.flagPicked
}

// Combat and health routes can cross the return trigger before the campaign
// cube is picked up. Reserve stopping room on the east side of its threshold.
func (p *Planner) ware1AvoidPrematureReturn(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	g := p.World.Geometry
	if !p.ware1CubeRequired(s) || !s.OnGround || s.Health <= 0 || !g.MovementComplete() || s.Self[0] > -2780 {
		return cmd
	}
	for _, exit := range g.Exits() {
		if exit.Destination != "bunk1$ware1" || s.Self[1] < exit.Min[1]-24 || s.Self[1] > exit.Max[1]+24 ||
			s.Self[2]+32 < exit.Min[2] || s.Self[2]-24 > exit.Max[2] {
			continue
		}
		step := predictCombatGroundStep(s, cmd)
		if step == nil || step.Displacement[0] >= 0 || s.Self[0]+step.Displacement[0] > exit.Max[0]+44 {
			return cmd
		}
		if p.World.Goal == "recover_health" && p.healthActive {
			p.abandonHealthGoal(s, p.healthTarget)
		}
		p.World.Command.MoveSource = "ware1_avoid_premature_return"
		for _, lateral := range [...]float64{0, -.5, .5} {
			move := worldMove(cmd, s, 1, lateral, 200, true)
			move.Up = min(0, move.Up)
			if p.ware1GroundMoveClear(s, move, s.Movers) {
				return move
			}
		}
		cmd.Forward, cmd.Side, cmd.Up = 0, 0, min(0, cmd.Up)
	}
	return cmd
}

type ware1CubeProgress struct {
	cubeCount              int
	cubeContact            quake.Vec3
	cubeContactFrame       int
	cubeContactKnown       bool
	fusePicked, flagPicked bool
	floorDoorActivated     bool
	trainBankReached       bool
	trainActivated         bool
	secondCubeRaised       bool
	secondCubePicked       bool
	trackLadderClimbed     bool
	thirdCubePicked        bool
	storageHoistsStarted   bool
	storageHoistExited     bool
	reentering             bool
	cargoTrainKnown        bool
	cargoTrainOrigin       quake.Vec3
	cargoTrainSeenAt       int
	lowerLift              ware1LiftTravel
}

var (
	ware1FloorDoorApproach = quake.Vec3{-624, -1530, -231.875}
	ware1WestDoorDetour    = quake.Vec3{-980, -1216, -167.875}
)

func (p *Planner) ware1CubeGoal() (quake.Vec3, bool) {
	s := p.World.Snapshot
	g := p.World.Geometry
	if g == nil || p.Nav == nil {
		return quake.Vec3{}, false
	}
	progress := &p.ware1Cubes
	if progress.reentering {
		if goal, ok := p.ware1ReentryGoal(s); ok {
			return goal, true
		}
		progress.reentering = false
		p.routeKnown = false
	}
	if !progress.fusePicked {
		// Taking this cube fires the relay that shuts down the lasers
		// across the upper route to the campaign cube.
		if goal, ok := p.ware1CubeContact("t287"); ok {
			progress.fusePicked = progress.observePickup(s, goal)
			if !progress.fusePicked {
				return goal, true
			}
		}
	}
	if progress.trackLadderClimbed && !progress.thirdCubePicked {
		progress.thirdCubePicked = progress.observePickup(s, ware1ThirdCubeLip)
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if progress.thirdCubePicked && progress.floorDoorActivated && s.OnGround &&
		x >= -376 && x <= -270 && y >= -1750 && y <= -1696 && math.Abs(z+231.875) <= 4 {
		for _, mover := range s.Movers {
			if mover.Model == 74 && mover.Origin == (quake.Vec3{}) {
				// Co-op respawn keeps the cubes. Only repeat the physical
				// route over the train tracks and up the ladder.
				progress.trainBankReached = false
				progress.trackLadderClimbed = false
				break
			}
		}
	}
	onReleaseApproach := x >= -1024 && x <= -600 && y >= -1472 && y <= -1184 && z >= -234 && z <= -164
	if progress.fusePicked && !progress.floorDoorActivated && !progress.thirdCubePicked &&
		onReleaseApproach && x <= -948 && y < -1224 && math.Abs(z+167.875) <= 4 {
		// The one-way door is closed from this side. Use the parallel
		// passage to the north to reach the release for the train room.
		return ware1WestDoorDetour, p.Nav.ExactAreaFor(ware1WestDoorDetour) > 0
	}
	nearFloorRelease := math.Abs(z-ware1FloorDoorApproach[2]) <= 4 && quake.Horizontal(s.Self, ware1FloorDoorApproach) <= 460
	if progress.fusePicked && !progress.floorDoorActivated && !progress.thirdCubePicked &&
		(nearFloorRelease || onReleaseApproach) {
		// Reach the floor release before taking the route through the train room.
		if p.Nav.ExactAreaFor(ware1FloorDoorApproach) > 0 &&
			g.PlayerMoveClear(ware1FloorDoorApproach, ware1FloorDoorApproach) {
			return ware1FloorDoorApproach, true
		}
	}
	if progress.fusePicked && !progress.floorDoorActivated && !progress.thirdCubePicked &&
		s.Self[0] < -380 && s.Self[1] > -1120 && s.Self[2] > -175 {
		// Reach the cargo bridge from the west. Routing straight to the
		// last cube can send a respawned player to the closed return airlock.
		bridge := quake.Vec3{-1488, -1688, 88.125}
		if p.Nav.ExactAreaFor(bridge) > 0 && g.PlayerMoveClear(bridge, bridge) {
			return bridge, true
		}
	}
	// The train underpass is also deep. Select the storage hoist only
	// after entering the eastern storage wing.
	inStorageWing := x >= 280 && y >= -1220
	if progress.thirdCubePicked && !progress.storageHoistsStarted && inStorageWing && z < -275 {
		for _, mover := range s.Movers {
			if mover.Model == 40 && mover.Origin != (quake.Vec3{}) {
				progress.storageHoistsStarted = true
				break
			}
		}
		if !progress.storageHoistsStarted {
			return ware1HoistButtonApproach, p.Nav.ExactAreaFor(ware1HoistButtonApproach) > 0
		}
	}
	belowReturnLadder := s.OnGround && x >= 334 && x <= 368 && y >= -786 && y <= -674 && z >= -234 && z <= -190
	if belowReturnLadder {
		area := p.Nav.ExactAreaFor(s.Self)
		belowReturnLadder = area == 696 || area == 691
	}
	if progress.storageHoistsStarted && progress.storageHoistExited && belowReturnLadder {
		// A fall can leave the player in the AAS ladder area far below
		// where the ladder starts. The powered hoists still offer a return.
		if _, ok := p.Nav.Route(s.Self, ware1HoistStaging); ok {
			progress.storageHoistExited = false
			p.routeKnown = false
		}
	}
	if progress.storageHoistsStarted && !progress.storageHoistExited &&
		inStorageWing && (z < -260 || belowReturnLadder) && p.Nav.ExactAreaFor(ware1HoistStaging) > 0 {
		return ware1HoistStaging, true
	}
	// Reaching the cargo hoist after a respawn is physical evidence that
	// there is no need to redo the train ladder on this attempt.
	storageReached := progress.storageHoistExited || inStorageWing && progress.storageHoistsStarted
	if progress.floorDoorActivated && (!progress.thirdCubePicked || !progress.trackLadderClimbed && !storageReached) {
		// The gate to the east is opened from its far side. Approach
		// the supply train room from the conveyor entrance to the south.
		if !progress.trainBankReached && p.ware1OnTrainBank(s) {
			progress.trainBankReached = true
			p.routeKnown = false
		}
		goal := ware1TrainEntrance
		if progress.trainActivated && progress.trainBankReached {
			goal = ware1CubeConsole
			for _, item := range s.Pickups {
				if item.Class == "item_keys" && quake.Distance(item.Origin, ware1RaisedCube) < 4 {
					progress.secondCubeRaised = true
					break
				}
			}
			if progress.secondCubeRaised && !progress.secondCubePicked {
				progress.secondCubePicked = progress.observePickup(s, ware1RaisedCube)
			}
			if progress.secondCubePicked {
				if s.OnGround && s.Self[0] > 128 && s.Self[0] < 192 &&
					s.Self[1] > -1965 && math.Abs(s.Self[2]+103.875) < 4 {
					progress.trackLadderClimbed = true
				}
				if progress.trackLadderClimbed {
					return ware1ThirdCubeLip, p.Nav.ExactAreaFor(ware1ThirdCubeLip) > 0
				}
				// The second cube's relay disables the live-track damage.
				return ware1TrackSwitch, p.Nav.ExactAreaFor(ware1TrackSwitch) > 0
			}
			if progress.secondCubeRaised {
				return ware1RaisedCube, true
			}
		} else if progress.trainBankReached {
			goal = ware1TrainConsole
		}
		if p.Nav.ExactAreaFor(goal) > 0 && g.PlayerMoveClear(goal, goal) {
			return goal, true
		}
	}
	var flagTarget string
	for _, e := range g.Entities {
		if e.Class == "target_crosslevel_trigger" && e.SpawnFlags == 1 {
			flagTarget = e.TargetName
			break
		}
	}
	if flagTarget == "" {
		return quake.Vec3{}, false
	}
	goal, ok := p.ware1CubeContact(flagTarget)
	if ok {
		progress.flagPicked = progress.observePickup(s, goal)
	}
	return goal, ok
}

// Respawn puts the bot west of the one-way return gate. Re-enter through
// the shortcut in the north aisle and confirm the fuse deck landing.
func (p *Planner) ware1ReentryGoal(s quake.Snapshot) (quake.Vec3, bool) {
	deck, ok := p.ware1CubeContact("t287")
	if !ok || (s.OnGround && quake.Horizontal(s.Self, deck) <= 68 && math.Abs(s.Self[2]-deck[2]) <= 4) {
		return quake.Vec3{}, false
	}
	x, y := s.Self[0], s.Self[1]
	if x < -1900 || x < -1100 && y > -578 {
		for _, mover := range s.Movers {
			if mover.Model == 95 && mover.Origin[2] >= 60 {
				return deck, true
			}
		}
		return quake.Vec3{-1472, -504, -103.875}, true
	}
	return deck, true
}

func (c *ware1CubeProgress) observePickup(s quake.Snapshot, goal quake.Vec3) bool {
	if s.Health <= 0 {
		c.cubeContactKnown = false
		return false
	}
	near := quake.Distance(s.Self, goal) < 48
	if near {
		c.cubeContact, c.cubeContactFrame, c.cubeContactKnown = goal, s.Frame, true
	}
	if !s.InventoryKnown {
		return false
	}
	count := inventoryCount(s, "Power Cube")
	// Inventory is requested every 20 frames. The bot may clear the
	// pickup volume before the next response confirms the new count.
	recentContact := c.cubeContactKnown && c.cubeContact == goal && s.Frame-c.cubeContactFrame <= 22 &&
		s.Frame-s.InventoryAgeFrames >= c.cubeContactFrame
	picked := count > c.cubeCount && (near || recentContact)
	c.cubeCount = count
	if picked {
		c.cubeContactKnown = false
	}
	return picked
}

func (p *Planner) ware1CubeContact(target string) (quake.Vec3, bool) {
	g := p.World.Geometry
	for _, e := range g.Entities {
		if e.Class != "key_power_cube" || e.Target != target {
			continue
		}
		point := e.Origin
		point[2] += 24
		if depth, grounded := g.GroundDrop(point, 96); grounded {
			point[2] -= depth - .5
			if p.Nav.ExactAreaFor(point) > 0 && g.PlayerMoveClear(point, point) {
				return point, true
			}
		}
		if target == "t287" {
			// The fuse sits on a ledge. Approach the south edge from
			// the aisle, where the player's hull can touch the item.
			point = e.Origin
			point[1] -= 32
			point[2] -= 40
			if depth, grounded := g.GroundDrop(point, 16); grounded {
				point[2] -= depth - .5
				if p.Nav.ExactAreaFor(point) > 0 && g.PlayerMoveClear(point, point) {
					return point, true
				}
			}
		}
	}
	return quake.Vec3{}, false
}

func (p *Planner) touchWare1Fuse(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if !ware1CubeTrial(s) || p.ware1Cubes.fusePicked || !s.OnGround || s.Health <= 0 ||
		p.World.Campaign == nil || p.World.Campaign.State != "collect_ware1_power_cube" ||
		quake.Distance(s.Self, p.goalPoint) > 16 || campaignConfirmedThreat(s) {
		return cmd, false
	}
	for _, item := range s.Pickups {
		if item.Class != "item_keys" || quake.Horizontal(item.Origin, p.goalPoint) > 34 ||
			item.Origin[2]-s.Self[2] < 40 || item.Origin[2]-s.Self[2] > 50 {
			continue
		}
		// The usual waypoint tolerance stops short of the item trigger.
		// Walk into the ledge lip at low speed to complete contact.
		p.World.Command.MoveSource = "ware1_fuse_contact"
		return worldMove(cmd, s, item.Origin[0]-s.Self[0], item.Origin[1]-s.Self[1], 60, false), true
	}
	return cmd, false
}

func (p *Planner) ware1BridgeButton(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	g := p.World.Geometry
	if !ware1CubeTrial(s) || !p.ware1Cubes.fusePicked || p.ware1Cubes.flagPicked ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 || g == nil ||
		x < -1436 || x > -955 || y < -1832 || y > -1672 || math.Abs(z-88.125) > 2 ||
		campaignConfirmedThreat(s) {
		return cmd, false
	}
	var door, button quake.Mover
	for _, mover := range s.Movers {
		switch mover.Model {
		case 12:
			door = mover
		case 71:
			button = mover
		}
	}
	if door.Model == 0 || door.Origin != (quake.Vec3{}) {
		return cmd, false
	}
	// The closed hatch forms an upper walkway omitted by the AAS.
	// Cross the hatch to its upper switch before it lowers.
	target := quake.Vec3{-992, -1688, z}
	speed := 110.0
	movers := s.Movers
	if y < -1776 {
		if x < -1010 || x > -972 || p.World.Navigation != "unreachable" {
			return cmd, false
		}
		// Momentum past the switch can leave the player on the
		// supported southern strip, outside the AAS route.
		target[1], speed = -1760, 90
	} else if x >= -1002 {
		target[1] = -1760
		if math.Abs(y-target[1]) < 8 && button.Model != 0 && button.Origin == (quake.Vec3{}) {
			target[0] = -964
			speed = 50
			movers = make([]quake.Mover, 0, len(s.Movers)-1)
			for _, mover := range s.Movers {
				if mover.Model != button.Model {
					movers = append(movers, mover)
				}
			}
		}
	}
	move := worldMove(cmd, s, target[0]-x, target[1]-y, speed, false)
	if !p.ware1GroundMoveClear(s, move, movers) {
		return cmd, false
	}
	p.World.Command.MoveSource = "ware1_bridge_button"
	return move, true
}

func (p *Planner) ware1GroundMoveClear(s quake.Snapshot, move quake.UserCmd, movers []quake.Mover) bool {
	prediction := predictCombatGroundStep(s, move)
	if prediction == nil {
		return false
	}
	g := p.World.Geometry
	end := s.Self
	end[0] += prediction.Displacement[0]
	end[1] += prediction.Displacement[1]
	ducked := move.Up < 0
	path := g.TracePlayerWithEntities(s.Self, end, ducked, movers, s.CollisionBodies)
	foot := end
	foot[2] -= 18.5 // Include the BSP clip and network snapping margin.
	support := g.TracePlayerWithEntities(end, foot, ducked, movers, nil)
	return path.Valid && !path.StartSolid && path.Fraction == 1 &&
		support.Valid && !support.StartSolid && support.Fraction < 1 && support.Normal[2] >= .7
}

func (p *Planner) ware1FloorDoorDependency(s quake.Snapshot) *CampaignDependency {
	g := p.World.Geometry
	if !p.ware1Cubes.fusePicked || math.Abs(s.Self[2]-ware1FloorDoorApproach[2]) > 4 ||
		quake.Horizontal(s.Self, ware1FloorDoorApproach) > 144 ||
		g == nil || p.Nav == nil || s.Frame < p.campaignDependencyRetry {
		return nil
	}
	var live quake.Mover
	for _, mover := range s.Movers {
		if mover.Model == 53 && mover.Origin == (quake.Vec3{}) {
			live = mover
			break
		}
	}
	if live.Model == 0 {
		return nil
	}
	var button, trigger, door quake.MapEntity
	for _, entity := range g.Entities {
		switch {
		case entity.Model == 51 && entity.Class == "func_button" && entity.Health == 0:
			button = entity
		case entity.Model == 9 && entity.Class == "trigger_multiple" && entity.SpawnFlags&4 != 0:
			trigger = entity
		case entity.Model == 53 && entity.Class == "func_door":
			door = entity
		}
	}
	if trigger.TargetName == "" || button.Target != trigger.TargetName ||
		door.TargetName == "" || trigger.Target != door.TargetName {
		return nil
	}
	bounds, ok := g.TouchBounds(trigger)
	if !ok {
		return nil
	}
	d := p.campaignTouchButtonDependency(s, live, quake.Activation{
		Trigger: button, Chain: []quake.MapEntity{button, trigger, door},
	}, true)
	if d == nil {
		return nil
	}
	// Contact the trigger from the button's aisle. A point deeper inside
	// the volume can be on the other side of the door it opens.
	contact := d.Goal
	contact[0] = (bounds.Min[0] + bounds.Max[0]) / 2
	contact[1] = max(bounds.Min[1]+16, min(bounds.Max[1]-16, contact[1]))
	if p.Nav.ExactAreaFor(contact) <= 0 || !g.PlayerMoveClear(contact, contact) {
		return nil
	}
	d.ProbeFrom, d.ProbeTo = contact, contact
	return d
}

func (p *Planner) ware1FloorDoorCombatMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.campaignDependency
	if !ware1CubeTrial(s) || d == nil || d.DoorModel != 53 || d.Activation.Trigger.Model != 51 ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 || p.jump != nil || p.elevator != nil ||
		!p.World.Geometry.MovementComplete() {
		return cmd, false
	}
	target := d.Goal
	if d.ButtonMoved {
		target = d.ProbeFrom
	}
	if math.Abs(s.Self[2]-target[2]) > 4 || quake.Horizontal(s.Self, target) > 192 {
		return cmd, false
	}
	if !d.ButtonMoved && quake.Horizontal(s.Self, target) <= 24 {
		if move, ok := p.campaignTouchButtonCommand(s, cmd, d.Activation.Trigger, true); ok {
			p.World.Command.MoveSource = "ware1_floor_release_button"
			return move, true
		}
	}
	if !bunk1MoveMaintainsEnemyDistance(s, target) {
		return cmd, false
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "ware1_floor_release_approach", 210)
}

func (p *Planner) ware1CubeRoute(s quake.Snapshot, goal quake.Vec3) ([]quake.Waypoint, bool) {
	if !ware1CubeTrial(s) || p.Nav == nil || p.World.Geometry == nil ||
		p.World.Campaign == nil {
		return nil, false
	}
	state := p.World.Campaign.State
	if state != "collect_ware1_power_cube" && (state != "approach_exit" || !p.ware1Cubes.flagPicked) {
		return nil, false
	}
	// The shortest AAS path crosses a one-way shortcut. Its trigger stays
	// disabled until a remote button is pressed. Unnamed permanent brush
	// walls can also occupy AAS reaches even though the static BSP is clear.
	var blockers []quake.Mover
	for _, e := range p.World.Geometry.Entities {
		shortcut := e.Class == "func_door" && (e.Model == 95 || e.Model == 89 && p.ware1Cubes.reentering)
		fixedWall := e.Model > 0 && e.Class == "func_wall" && e.TargetName == "" && e.SpawnFlags&1 == 0
		if !shortcut && !fixedWall {
			continue
		}
		blocker := quake.Mover{Model: e.Model, Origin: e.Origin}
		for _, mover := range s.Movers {
			if mover.Model == e.Model {
				blocker = mover
				break
			}
		}
		blockers = append(blockers, blocker)
	}
	if len(blockers) != 0 {
		nav := ware1NavigatorWithoutUnsafeReaches(p.campaignNavigatorAvoiding(blockers, 0))
		if route, ok := nav.Route(s.Self, goal); ok {
			return route, true
		}
	}
	return ware1NavigatorWithoutUnsafeReaches(p.Nav).Route(s.Self, goal)
}

func ware1NavigatorWithoutUnsafeReaches(nav *quake.Navigator) *quake.Navigator {
	const upperEastTrackArea = 2235
	if upperEastTrackArea >= len(nav.Edges) {
		return nav
	}
	// The rail blocks the deep AAS walk-offs from the upper track.
	// Keep the shallow entrance to the stairway at its southern end.
	filtered := *nav
	filtered.Edges = append([][]quake.Edge(nil), nav.Edges...)
	var kept []quake.Edge
	for _, edge := range nav.Edges[upperEastTrackArea] {
		if edge.Kind != 7 || edge.Start[2]-edge.End[2] <= 32 {
			kept = append(kept, edge)
		}
	}
	filtered.Edges[upperEastTrackArea] = kept
	// The long jumps into 3095 cross the full crusher shaft. Route via
	// the intermediate west platform so both crossings are short.
	for _, source := range [...]int{2998, 3025} {
		if source >= len(nav.Edges) {
			continue
		}
		var safe []quake.Edge
		for _, edge := range nav.Edges[source] {
			if edge.Kind != 5 || edge.To != 3095 {
				safe = append(safe, edge)
			}
		}
		filtered.Edges[source] = safe
	}
	return &filtered
}

func ware1ReturnDoorPair(s quake.Snapshot, d *CampaignDependency) bool {
	return ware1CubeTrial(s) && (d.DoorModel == 78 && d.Activation.Trigger.Model == 29 ||
		d.DoorModel == 106 && d.Activation.Trigger.Model == 104)
}

func (p *Planner) ware1ReturnDoorDependency(s quake.Snapshot) *CampaignDependency {
	g := p.World.Geometry
	if !ware1CubeTrial(s) || !p.ware1Cubes.flagPicked || g == nil || p.Nav == nil ||
		p.World.Campaign == nil || p.World.Campaign.State != "approach_exit" ||
		s.Frame < p.campaignDependencyRetry {
		return nil
	}
	var pair, gate, airlock quake.Mover
	pairOpen := false
	for _, mover := range s.Movers {
		if (mover.Model == 78 || mover.Model == 88) && mover.Origin != (quake.Vec3{}) {
			pairOpen = true
		}
		if mover.Model == 78 {
			pair = mover
		}
		if mover.Model == 89 && mover.Origin == (quake.Vec3{}) &&
			quake.Distance(s.Self, quake.Vec3{-1088, 276, -103.875}) < 200 {
			gate = mover
		}
		if mover.Model == 106 && mover.Origin == (quake.Vec3{}) &&
			s.Self[0] > -1752 && quake.Distance(s.Self, quake.Vec3{-1738, 317, -103.875}) < 100 {
			airlock = mover
		}
	}
	leaf, expectedButton := pair, 29
	if pairOpen || pair.Model == 0 {
		leaf, expectedButton = gate, 75
	}
	if leaf.Model == 0 {
		leaf, expectedButton = airlock, 104
	}
	if leaf.Model == 0 {
		return nil
	}
	button, action, ok := g.ButtonForDoor(leaf.Model)
	if !ok || action != "touch" || button.Model != expectedButton {
		return nil
	}
	activation := quake.Activation{
		Trigger: button, Chain: g.ButtonDoorChain(button.Model, leaf.Model),
	}
	if leaf.Model == 106 {
		// The panel is recessed beside a corner. The generic candidate
		// points miss the reachable strip on its eastern side.
		goal := quake.Vec3{-1696, 224, -103.875}
		if !g.PlayerMoveClear(goal, quake.Vec3{-1709, 224, goal[2]}) ||
			p.Nav.ExactAreaFor(goal) <= 0 {
			return nil
		}
		return &CampaignDependency{
			State: "approach_activation", DoorModel: leaf.Model, Activation: activation, Goal: goal,
			initial: leaf.Origin, started: s.Frame,
			ProbeFrom: quake.Vec3{-1744, 320, -103.875}, ProbeTo: quake.Vec3{-1812, 320, -103.875},
		}
	}
	d := p.campaignTouchButtonDependency(s, leaf, activation, true)
	if d == nil {
		return nil
	}
	if leaf.Model == 78 {
		d.ProbeFrom = quake.Vec3{-316, 128, -103.875}
		d.ProbeTo = quake.Vec3{-390, 128, -103.875}
	} else {
		d.ProbeFrom = quake.Vec3{-1080, 256, -103.875}
		d.ProbeTo = quake.Vec3{-1155, 256, -103.875}
	}
	return d
}

func (p *Planner) confirmWare1ReturnDoors(s quake.Snapshot, d *CampaignDependency) bool {
	if !ware1ReturnDoorPair(s, d) {
		return false
	}
	negative, positive, axis := 78, 88, 1
	if d.DoorModel == 106 {
		negative, positive, axis = 106, 105, 2
	}
	var lower, upper quake.Mover
	for _, mover := range s.Movers {
		switch {
		case mover.Model == negative && mover.Origin[axis] < 0:
			lower = mover
		case mover.Model == positive && mover.Origin[axis] > 0:
			upper = mover
		}
	}
	if d.DoorModel == 106 {
		return lower.Model != 0 && upper.Model != 0 && s.Self[0] <= -1802 &&
			math.Abs(s.Self[1]-320) < 52
	}
	if lower.Model == 0 || upper.Model == 0 ||
		!p.campaignDependencyPassable(s, d, lower) || !p.campaignDependencyPassable(s, d, upper) {
		return false
	}
	p.rememberCampaignDoor(lower)
	p.rememberCampaignDoor(upper)
	return true
}

func (p *Planner) ware1ReturnDoorApproach(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !ware1CubeTrial(s) || !p.ware1Cubes.flagPicked || p.World.Goal != "reach_level_exit" ||
		p.World.Geometry == nil || !s.OnGround || s.Health <= 0 || campaignConfirmedThreat(s) ||
		x < 175 || x > 280 || y < 150 || y > 192 || math.Abs(z-24.125) > 2 {
		return cmd, false
	}
	d := p.campaignDependency
	if d != nil && d.DoorModel != 78 {
		return cmd, false
	}

	// The shortest AAS reach cuts across the edge of this cabinet.
	// Align with the supported opening before continuing west.
	target := quake.Vec3{170, 184, z}
	if x >= 246 && math.Abs(y-target[1]) > 3 {
		target[0] = x
	}
	move := worldMove(cmd, s, target[0]-x, target[1]-y, min(100, 10*quake.Horizontal(s.Self, target)), false)
	probe := move
	probe.Msec = 100
	if !p.ware1GroundMoveClear(s, probe, s.Movers) {
		return cmd, false
	}
	p.World.Command.MoveSource = "ware1_return_door_approach"
	return move, true
}

func (p *Planner) ware1EnterReturnAirlock(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if p.World.Geometry == nil || !s.OnGround || s.Health <= 0 || campaignConfirmedThreat(s) ||
		p.jump != nil || p.elevator != nil || x < -1812 || x > -1710 ||
		math.Abs(y-320) > 46 || z < -106 || z > -94 {
		return cmd, false
	}
	upper, lower := false, false
	for _, mover := range s.Movers {
		upper = upper || mover.Model == 105 && mover.Origin[2] >= 55
		lower = lower || mover.Model == 106 && mover.Origin[2] <= -55
	}
	if !upper || !lower {
		return cmd, false
	}
	// The lowered leaf leaves a small sill. Cross during the open
	// interval using the same hull and step checks as other short moves.
	move := worldMove(cmd, s, -1812-x, 320-y, 110, false)
	probe := move
	probe.Msec = 100
	if !p.ware1GroundMoveClear(s, probe, s.Movers) && !p.ware1StepUpClear(s, probe) {
		return cmd, false
	}
	return move, true
}

func (p *Planner) ware1LeaveReturnAirlock(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !ware1CubeTrial(s) || !p.ware1Cubes.flagPicked || p.World.Geometry == nil ||
		!s.OnGround || s.Health <= 0 || campaignConfirmedThreat(s) ||
		x < -1900 || x > -1811 || y < 207 || y > 350 || z < 22 || z > 33 {
		return cmd, false
	}
	upper, lower := false, false
	for _, mover := range s.Movers {
		upper = upper || mover.Model == 108 && mover.Origin[2] >= 55
		lower = lower || mover.Model == 107 && mover.Origin[2] <= -55
	}
	if !upper || !lower {
		return cmd, false
	}
	targetY := 200.0
	if y > 290 && math.Abs(x+1856) > 4 {
		// The raised platform has side walls. Align before turning
		// toward the outer opening.
		targetY = y
	}
	move := worldMove(cmd, s, -1856-x, targetY-y, min(110, 10*math.Hypot(x+1856, targetY-y)), false)
	probe := move
	probe.Msec = 100
	if !p.ware1GroundMoveClear(s, probe, s.Movers) && !p.ware1StepUpClear(s, probe) {
		return cmd, false
	}
	// The AAS has no connection from the upper airlock platform.
	// Refresh it once the outer sill has been crossed.
	if y < 230 {
		p.routeKnown = false
	}
	p.World.Command.MoveSource = "ware1_return_airlock_exit"
	return move, true
}

func (p *Planner) planWare1CubeCrateDrop(s quake.Snapshot) bool {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	d, route, g := p.World.Campaign, p.World.Route, p.World.Geometry
	if !ware1CubeTrial(s) || d == nil || (d.State != "collect_ware1_power_cube" && d.State != "unlock_exit_route") || p.World.Goal != "reach_level_exit" ||
		!s.OnGround || s.Health <= 0 || p.jump != nil || p.elevator != nil || p.Nav == nil || !g.MovementComplete() ||
		x < -1259 || x > -1237 || y < -168 || y > -130 || math.Abs(z-56.125) > 2 ||
		len(route) == 0 || route[0].Kind != 7 || route[0].ToArea != 1301 {
		return false
	}
	// The native reach ends against the crate edge. A short westward
	// walk off the upper crate lands on the center of the next one.
	above := quake.Vec3{-1274, y, z}
	path := g.TracePlayerWithEntities(s.Self, above, false, s.Movers, s.CollisionBodies)
	below := above
	below[2] -= 40
	floor := g.TracePlayerWithEntities(above, below, false, s.Movers, s.CollisionBodies)
	if !path.Valid || path.StartSolid || path.Fraction < 1 || !floor.Valid || floor.StartSolid ||
		floor.Fraction >= 1 || floor.Normal[2] < .7 || math.Abs(floor.End[2]-24.125) > 2 ||
		g.PlayerTouchesHazard(floor.End) || g.LaserMoveHazard(s.Self, above) || g.LaserMoveHazard(above, floor.End) {
		return false
	}
	landing := floor.End
	landing[2] += .125
	if _, ok := p.Nav.Route(landing, p.goalPoint); !ok {
		return false
	}
	p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, speed: 60, phase: 2, drop: true}
	return true
}

func (p *Planner) ware1CubeServiceStairs(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	d, route := p.World.Campaign, p.World.Route
	if !ware1CubeTrial(s) || d == nil || d.State != "collect_ware1_power_cube" || p.World.Goal != "reach_level_exit" ||
		!s.OnGround || s.Health <= 0 || p.jump != nil || p.elevator != nil || !p.World.Geometry.MovementComplete() ||
		x < 618 || x > 665 || y < -965 || y > -837 || z < -233 || z > -165 ||
		len(route) == 0 || route[0].Kind != 2 || math.Abs(route[0].Position[0]-640) > 2 || route[0].Position[1] <= y {
		return cmd, false
	}
	// These are supported treads. Carry the walking command across the
	// edge instead of starting a fall search at each AAS height change.
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, quake.Vec3{640, -816, z}, "ware1_cube_service_stairs", 100)
}

func (p *Planner) ware1ReturnStairs(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !ware1CubeTrial(s) || !p.ware1Cubes.flagPicked || p.World.Geometry == nil ||
		!s.OnGround || s.Health <= 0 || campaignConfirmedThreat(s) {
		return cmd, false
	}
	if p.World.Goal == "reach_level_exit" && p.Nav != nil && p.jump == nil && p.elevator == nil &&
		x >= 336 && x <= 351 && y >= -700 && y <= -676 && math.Abs(z+231.875) < 2 &&
		p.Nav.ExactAreaFor(s.Self) <= 0 {
		// The west lip of the storage lift is missing from AAS. Its
		// supporting floor extends east to the connected aisle.
		landing, clear := p.bunk1SupportedRouteStep(s.Self, quake.Vec3{125, 0, -80}, s.Movers, s.CollisionBodies)
		landing[2] += .125
		if clear && math.Abs(z-landing[2]) < 2 && p.Nav.ExactAreaFor(landing) == 691 {
			if _, reachable := p.Nav.Route(landing, p.goalPoint); reachable {
				p.routeKnown = false
				move := worldMove(cmd, s, 1, 0, 125, true)
				move.Up = 0
				p.World.Command.MoveSource = "ware1_return_lift_lip"
				return move, true
			}
		}
	}
	if x < -978 || x > -665 || math.Abs(y-768) > 24 || z < -26 || z > 148 {
		return cmd, false
	}
	// Each tread descends by one native step. The AAS lists a point
	// before the edge and another below it, where generic drop planning
	// can reject the descent if the player is still supported by the lip.
	move := worldMove(cmd, s, -986-x, 768-y, 85, false)
	probe := move
	probe.Msec = 100
	if !p.ware1GroundMoveClear(s, probe, s.Movers) {
		return cmd, false
	}
	p.World.Command.MoveSource = "ware1_return_stairs"
	return move, true
}

func (p *Planner) ware1ShortcutDependency(s quake.Snapshot) *CampaignDependency {
	g := p.World.Geometry
	if !ware1CubeTrial(s) || g == nil || p.Nav == nil {
		return nil
	}
	nearDoor := math.Abs(s.Self[2]+103.875) <= 5 && quake.Horizontal(s.Self, quake.Vec3{-1472, -500, 0}) <= 80
	buttonDistance := quake.Distance(s.Self, quake.Vec3{-1254, -368, 72.125})
	// The upper deck also has a direct walking reach to the button.
	// Discover it before the cube route tries to drop to the locked door.
	onButtonDeck := s.OnGround && buttonDistance <= 112 && p.Nav.ExactAreaFor(s.Self) == 1173
	var live, buttonMover quake.Mover
	onLift := false
	for _, mover := range s.Movers {
		switch mover.Model {
		case 95:
			if mover.SolidKnown && mover.Solid != 0 && mover.Origin == (quake.Vec3{}) {
				live = mover
			}
		case 99:
			if s.OnGround && mover.SolidKnown && mover.Solid != 0 {
				_, onLift = g.MoverFooting(mover, s.Self, .6)
			}
		case 100:
			if mover.SolidKnown && mover.Solid != 0 {
				buttonMover = mover
			}
		}
	}
	if live.Model == 0 || !nearDoor && buttonDistance > 48 && !onButtonDeck &&
		!onLift && !ware1ButtonLedge(s) && !ware1ButtonCrate(s) {
		return nil
	}
	var door, button, relay, trigger quake.MapEntity
	for _, e := range g.Entities {
		switch {
		case e.Model == 95 && e.Class == "func_door":
			door = e
		case e.Model == 100 && e.Class == "func_button" && e.TargetName == "" && e.Health == 0:
			button = e
		case e.Class == "trigger_relay" && e.TargetName == "t433" && e.Target == "t434":
			relay = e
		case e.Model == 10 && e.Class == "trigger_multiple" && e.SpawnFlags&6 == 4:
			trigger = e
		}
	}
	if door.TargetName == "" || relay.TargetName == "" || button.Target != relay.TargetName ||
		trigger.Model == 0 || relay.Target != trigger.TargetName || trigger.Target != door.TargetName {
		return nil
	}
	activation := quake.Activation{
		Trigger: button, Chain: []quake.MapEntity{button, relay, trigger, door},
	}
	pressed := buttonMover.Model != 0 && quake.Distance(buttonMover.Origin, button.Origin) > 1
	if !pressed && s.Frame < p.campaignDependencyRetry {
		return nil
	}
	bounds, ok := g.TouchBounds(trigger)
	if !ok {
		return nil
	}
	center := quake.Vec3{(bounds.Min[0] + bounds.Max[0]) / 2, (bounds.Min[1] + bounds.Max[1]) / 2, (bounds.Min[2] + bounds.Max[2]) / 2}
	contact, ok := p.campaignExitContact(quake.MapExit{Min: bounds.Min, Max: bounds.Max, Center: center}, s.Self)
	if !ok {
		return nil
	}
	var d *CampaignDependency
	if pressed {
		// The switch permanently enables the separate floor trigger.
		// Resume that step even if the lift has carried us out of the
		// area from which the original switch could be reached.
		d = &CampaignDependency{State: "approach_activation", DoorModel: live.Model, Activation: activation,
			Goal: contact, ButtonMoved: true, initial: live.Origin, started: s.Frame}
	} else {
		d = p.campaignTouchButtonDependency(s, live, activation, false)
		if d == nil {
			return nil
		}
	}
	d.ProbeFrom, d.ProbeTo = contact, contact
	doorBounds, _ := g.TouchBounds(door)
	d.ProbeTo[1] = doorBounds.Min[1] - 24
	return d
}

func ware1ButtonLedge(s quake.Snapshot) bool {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	return x >= -1180 && x <= -1162 && y >= -110 && y <= -87 && math.Abs(z+7.875) <= 2
}

func (p *Planner) ware1ButtonLedgeRejoin(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.campaignDependency
	route := p.World.Route
	if !ware1CubeTrial(s) || !ware1ButtonLedge(s) || !s.OnGround || d == nil || d.DoorModel != 95 ||
		d.ButtonMoved || p.World.Goal != "reach_level_exit" || p.Nav == nil || p.World.Geometry == nil ||
		len(route) == 0 || route[0].Kind != 2 || s.Self[2]-route[0].Position[2] < 24 {
		return cmd, false
	}
	at := s.Self
	at[0] -= 16
	at, clear := p.cornerGroundStep(s, s.Self, at)
	if !clear || math.Abs(s.Self[2]-at[2]) > 1 || p.Nav.AreaFor(at) == p.Nav.AreaFor(s.Self) {
		return cmd, false
	}
	// The adjacent AAS area has an onward path on this level. Require a
	// shorter route so this correction cannot re-enter the same drop loop.
	nav := p.campaignDependencyNavigator(s)
	next, ok := nav.Route(at, d.Goal)
	if !ok || routeLength(at, next, d.Goal)+32 >= routeLength(s.Self, route, d.Goal) {
		return cmd, false
	}
	p.routeKnown = false
	p.World.Command.MoveSource = "ware1_button_ledge_rejoin"
	p.World.Command.MoveLimitReason = ""
	return worldMove(cmd, s, at[0]-s.Self[0], at[1]-s.Self[1], 120, p.World.Command.AimSource == "enemy"), true
}

func ware1ButtonCrate(s quake.Snapshot) bool {
	return quake.Distance(s.Self, quake.Vec3{-1224, -119.875, 24.125}) <= 4
}

func (p *Planner) ware1ClimbButtonCrateNose(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	g := p.World.Geometry
	if !ware1CubeTrial(s) || p.ware1Cubes.fusePicked && !p.ware1Cubes.reentering || g == nil || p.Nav == nil ||
		p.World.Goal != "reach_level_exit" || s.Health <= 0 || campaignConfirmedThreat(s) {
		return cmd, false
	}
	d := p.campaignDependency
	if p.ware1Cubes.reentering && (d == nil || d.DoorModel != 95 || d.ButtonMoved) {
		return cmd, false
	}
	var target quake.Vec3
	switch {
	case math.Abs(x+1224) <= 10 && y <= -88 && y >= -116 && z >= -9 && z <= 26:
		target = quake.Vec3{-1224, -119.875, 24.125}
	case math.Abs(x+1224) <= 20 && y <= -174 && y >= -194 && z >= 54 && z <= 90:
		if d == nil || d.DoorModel != 95 || d.ButtonMoved {
			return cmd, false
		}
		target = quake.Vec3{-1224, -198, 88.125}
	default:
		return cmd, false
	}
	if p.Nav.ExactAreaFor(target) <= 0 {
		return cmd, false
	}
	move := worldMove(cmd, s, target[0]-x, target[1]-y, min(140, quake.Horizontal(s.Self, target)*10), false)
	if z < target[2]-2 || !s.OnGround {
		// Native air movement clips against the crate face until the hull
		// clears its edge. Check the vertical space and the landing shelf.
		above := quake.Vec3{x, y, target[2] + 1}
		over := quake.Vec3{target[0], target[1], above[2]}
		climb := g.TracePlayerWithEntities(s.Self, above, false, s.Movers, s.CollisionBodies)
		cross := g.TracePlayerWithEntities(above, over, false, s.Movers, s.CollisionBodies)
		if !climb.Valid || climb.StartSolid || climb.Fraction < 1 ||
			!cross.Valid || cross.StartSolid || cross.Fraction < 1 {
			return cmd, false
		}
		move.Up = 200
		if s.OnGround && s.PMStateKnown && s.PMFlags&2 != 0 {
			move.Forward, move.Side, move.Up = 0, 0, 0
		}
	} else {
		probe := move
		probe.Msec = 100
		// Native step-slide can report the jump's upward velocity on
		// the first grounded frame on top of the crate.
		s.SelfVelocity[2] = 0
		if !p.ware1GroundMoveClear(s, probe, s.Movers) {
			return cmd, false
		}
		// The lower shelf can have an outgoing route that turns back.
		// Recompute from the upper shelf before issuing ordinary movement.
		p.routeKnown = false
	}
	p.World.Command.MoveSource = "ware1_button_crate_nose"
	return move, true
}

func (p *Planner) ware1ReleaseCrateJump(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	const jumpHeld = 2 // PMF_JUMP_HELD
	d, r := p.campaignDependency, p.World.Route
	if !ware1CubeTrial(s) || d == nil || d.DoorModel != 95 || d.ButtonMoved ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || !s.PMStateKnown || s.PMFlags&jumpHeld == 0 ||
		!ware1ButtonCrate(s) || len(r) < 2 || r[0].Kind != 4 || r[1].Kind != 4 ||
		r[0].ToArea != r[1].ToArea {
		return cmd, false
	}
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	p.World.Command.MoveSource = "ware1_release_crate_jump"
	return cmd, true
}

func (p *Planner) ware1TouchShortcutButton(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	target := quake.Vec3{-1270, -349, 88.125}
	if !s.OnGround || s.Health <= 0 || p.World.Geometry == nil || p.World.Goal != "reach_level_exit" ||
		p.jump != nil || p.elevator != nil || campaignConfirmedThreat(s) ||
		quake.Horizontal(s.Self, target) > 46 || s.Self[2] < 72 || s.Self[2] > 89 {
		return cmd, false
	}
	movers := make([]quake.Mover, 0, len(s.Movers))
	observed := false
	for _, mover := range s.Movers {
		if mover.Model == 100 {
			observed = mover.Origin == (quake.Vec3{})
		} else {
			movers = append(movers, mover)
		}
	}
	dx, dy := target[0]-s.Self[0], target[1]-s.Self[1]
	distance := math.Hypot(dx, dy)
	if !observed || distance < 1 {
		return cmd, false
	}
	speed := min(120, distance*10)
	velocity := quake.Vec3{dx * speed / distance, dy * speed / distance, -80}
	if _, clear := p.bunk1SupportedRouteStep(s.Self, velocity, movers, s.CollisionBodies); !clear {
		return cmd, false
	}
	cmd.Up = 0
	p.World.Command.MoveLimitReason = "ware1_button_upper_step"
	return worldMove(cmd, s, dx, dy, speed, true), true
}

// Platform 99 can pick up the bot again during the descent to the floor
// trigger. Exit onto fixed ground to its west once it reaches the top.
func (p *Planner) ware1LeaveShortcutLift(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d, g := p.campaignDependency, p.World.Geometry
	if !ware1CubeTrial(s) || d == nil || d.DoorModel != 95 || !d.ButtonMoved ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 ||
		p.Nav == nil || g == nil || campaignConfirmedThreat(s) {
		return cmd, false
	}
	if move, ok := p.ware1RideShortcutLiftDown(s, cmd); ok {
		return move, true
	}
	if math.Abs(s.Self[2]-88.125) > 2 {
		return cmd, false
	}
	if p.jump == nil && p.World.Navigation == "unreachable" && p.Nav.ExactAreaFor(s.Self) == 1177 &&
		s.Self[0] >= -1328 && s.Self[0] <= -1296 && s.Self[1] >= -480 && s.Self[1] <= -448 {
		// If the lift has already descended, the narrow west lip is
		// isolated. Use the fixed floor outside the moving shaft.
		landing := quake.Vec3{-1380, -464, d.ProbeFrom[2]}
		area := p.Nav.ExactAreaFor(landing)
		if _, ok := p.Nav.Route(landing, d.ProbeFrom); area > 0 && ok && p.planWalkOffRouteWithRisk([]quake.Waypoint{
			{Kind: 7, ToArea: area, Position: s.Self},
			{Kind: 7, ToArea: area, Position: landing},
		}, affordableWare1ExitDrop) {
			cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
			move, active := p.jumpCommand(cmd)
			p.World.Command.MoveSource = "ware1_shortcut_west_lip"
			return move, active
		}
	}
	for _, mover := range s.Movers {
		if mover.Model != 99 || mover.Origin != (quake.Vec3{}) {
			continue
		}
		if _, supported := g.MoverFooting(mover, s.Self, .6); !supported {
			return cmd, false
		}
		box, ok := g.Model(mover.Model)
		if !ok {
			return cmd, false
		}
		at := quake.Vec3{box.Min[0] - 32, min(-464, max(-496, s.Self[1])), d.ProbeFrom[2]}
		area := p.Nav.ExactAreaFor(at)
		if area <= 0 || !p.planWalkOffRouteWithRisk([]quake.Waypoint{
			{Kind: 7, ToArea: area, Position: s.Self},
			{Kind: 7, ToArea: area, Position: at},
		}, affordableWare1ExitDrop) {
			// From the east side the drop probe is too long. Walk on
			// the raised platform before retrying the checked descent.
			approach := s.Self
			approach[0] = box.Min[0] + 56
			if s.Self[0]-approach[0] > 4 {
				if _, supported := g.MoverFooting(mover, approach, .6); supported {
					return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, approach, "ware1_shortcut_lift_approach", 95)
				}
			}
			return cmd, false
		}
		if !elevatorHullClear(p.jump.landing, box, mover.Origin) {
			p.jump = nil
			return cmd, false
		}
		move, active := p.jumpCommand(cmd)
		if active {
			p.World.Command.MoveSource = "ware1_shortcut_lift_exit"
		}
		return move, active
	}
	return cmd, false
}

func (p *Planner) ware1RideShortcutLiftDown(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if p.jump != nil || p.elevator != nil || s.Ducked || s.Self[1] < -472 {
		return cmd, false
	}
	if affordableWare1ExitDrop(s.Health, estimatedDropDamage(192, 0, s.Gravity)) {
		return cmd, false
	}
	g := p.World.Geometry
	for _, mover := range s.Movers {
		if mover.Model != 99 || !mover.SolidKnown || mover.Solid != 31 {
			continue
		}
		// The first downward tick can reach the client before the carried
		// player origin does. Leave room for that one-tick discrepancy.
		if _, supported := g.MoverFooting(mover, s.Self, 8); !supported {
			return cmd, false
		}
		box, ok := g.Model(99)
		if !ok {
			return cmd, false
		}
		if mover.Origin[2] <= -184 {
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, quake.Vec3{box.Min[0] - 34, s.Self[1], s.Self[2]}, "ware1_shortcut_lift_lower_exit", 100)
		}
		// Native plats postpone descent while the hull touches the center
		// trigger. Wait on the deck's north edge, outside that trigger.
		waitY := box.Max[1] - 3
		if mover.Origin[2] == 0 && s.Self[1] < waitY-1 {
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, quake.Vec3{s.Self[0], waitY, s.Self[2]}, "ware1_shortcut_lift_clear_trigger", 80)
		}
		cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
		p.World.Command.MoveSource = "ware1_shortcut_lift_ride_down"
		return cmd, true
	}
	return cmd, false
}

func (p *Planner) ware1LowerDoorHop(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !ware1CubeTrial(s) || p.World.Geometry == nil || p.World.Goal != "reach_level_exit" || !s.OnGround || s.Ducked || s.Health <= 0 ||
		p.jump != nil || p.elevator != nil || p.button != nil ||
		x < -184 || x > -138 || y < -2360 || y > -2178 {
		return cmd, false
	}
	raised := false
	for _, mover := range s.Movers {
		if mover.Model == 49 && mover.SolidKnown && mover.Solid == 31 && mover.Origin[2] == 82 {
			raised = true
			break
		}
	}
	if !raised {
		return cmd, false
	}
	if math.Abs(z+181.875) <= 2 {
		const egress = "ware1_lower_door_egress"
		dock := quake.Vec3{-164, -2188, -199.875}
		if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, dock, egress, 105); ok {
			return move, true
		}
		// The door deck is 18 units above the bank. Verify the step down
		// before handing movement back to the route follower near the shaft.
		g := p.World.Geometry
		ahead := s.Self
		ahead[1] += 12
		below := ahead
		below[2] -= 23
		path := g.TracePlayerWithEntities(s.Self, ahead, false, s.Movers, s.CollisionBodies)
		floor := g.TracePlayerWithEntities(ahead, below, false, s.Movers, s.CollisionBodies)
		cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
		p.World.Command.MoveSource = egress
		if path.Valid && !path.StartSolid && path.Fraction == 1 && floor.Valid && !floor.StartSolid &&
			floor.Fraction < 1 && floor.Normal[2] >= .7 && !g.PlayerTouchesHazard(floor.End) {
			return worldMove(cmd, s, 0, 1, 100, true), true
		}
		return cmd, true
	}
	if math.Abs(z+199.875) > 2 || y > -2315 || len(p.World.Route) == 0 || p.World.Route[0].Position[1] < -2280 {
		return cmd, false
	}
	launch := quake.Vec3{-164, -2344, -199.875}
	if quake.Horizontal(s.Self, launch) > 6 {
		return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, launch, "ware1_lower_door_align", 90)
	}
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	p.World.Command.MoveSource = "ware1_lower_door_align"
	if math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1]) > 50 {
		return cmd, true
	}
	landing := quake.Vec3{-164, -2280, -181.875}
	below := landing
	below[2] -= 2
	g := p.World.Geometry
	floor := g.TracePlayerWithEntities(landing, below, false, s.Movers, s.CollisionBodies)
	if !floor.Valid || floor.StartSolid || floor.Fraction >= 1 || floor.Normal[2] < .7 ||
		g.PlayerTouchesHazard(landing) || !campaignJumpArcClear(g, s, s.Self, landing, 260) {
		return cmd, true
	}
	p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, phase: 2,
		speed: quake.Horizontal(s.Self, landing) / .48, motionMsec: 25, steerVelocity: true}
	return p.jumpCommand(cmd)
}

func (p *Planner) ware1ShaftCombatMove(cmd quake.UserCmd) quake.UserCmd {
	s := p.World.Snapshot
	aim := p.World.Command.AimSource
	movement := quake.UserCmd{Msec: cmd.Msec, Yaw: cmd.Yaw, Pitch: cmd.Pitch}
	var move quake.UserCmd
	var active bool
	if p.jump == nil {
		move, active = p.ware1ShaftHop(s, movement)
	} else if p.jump.ware1Shaft && p.World.Command.MoveSource != "gap_jump" {
		move, active = p.jumpCommand(movement)
	}
	if !active {
		return cmd
	}
	p.World.Command.AimSource = aim
	return copyRouteMovement(cmd, move, s)
}

func (p *Planner) ware1ShaftHop(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g := p.World.Geometry
	if !ware1CubeTrial(s) || g == nil || p.World.Goal != "reach_level_exit" || !s.OnGround ||
		s.Ducked || s.Health <= 0 || p.jump != nil || p.elevator != nil || p.button != nil {
		return cmd, false
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if x > -538 && x < -278 && y >= -2184 && y <= -2154 && math.Abs(z+199.875) <= 2 {
		for _, wp := range p.World.Route {
			if wp.Kind == 7 && wp.ToArea == 3086 {
				// South of this narrow strip the hull hits the wall.
				// North of it the floor drops into the crusher.
				lane := quake.Vec3{x, -2164, -199.875}
				if math.Abs(y-lane[1]) <= 2 {
					lane[0] = max(-561, x-24)
				}
				return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, lane, "ware1_shaft_south_bank", 125)
			}
		}
	}
	if x > -282 && x < -138 && y >= -2212 && y <= -2154 && math.Abs(z+199.875) <= 2 {
		for _, wp := range p.World.Route {
			if wp.ToArea == 3003 {
				bank := quake.Vec3{-281, -2164, -199.875}
				if quake.Horizontal(s.Self, bank) <= 5 {
					p.routeKnown = false
					cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
					p.World.Command.MoveSource = "ware1_shaft_south_bank"
					return cmd, true
				}
				if y > -2168 || x < -260 {
					return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, bank, "ware1_shaft_south_bank", 100)
				}
				return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, quake.Vec3{-270, -2182, -199.875}, "ware1_shaft_south_bank", 125)
			}
		}
	}
	// The west platform splits the crusher shaft into two short crossings.
	for _, crossing := range [...]struct {
		area    int
		takeoff quake.Vec3
		landing quake.Vec3
	}{
		{3086, quake.Vec3{-561, -2160, -199.875}, quake.Vec3{-561, -2096, -215.875}},
		{3095, quake.Vec3{-561, -1994, -215.875}, quake.Vec3{-561, -1934, -231.875}},
		{3095, quake.Vec3{-711, -1994, -215.875}, quake.Vec3{-711, -1934, -231.875}},
	} {
		distance := quake.Horizontal(s.Self, crossing.takeoff)
		if distance > 30 || math.Abs(s.Self[2]-crossing.takeoff[2]) > 2 {
			continue
		}
		for _, wp := range p.World.Route {
			if wp.Kind != 7 || wp.ToArea != crossing.area || quake.Horizontal(wp.Position, crossing.landing) > 30 {
				continue
			}
			if distance > 5 {
				if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, crossing.takeoff, "ware1_shaft_align", 90); ok {
					return move, true
				}
			}
			cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
			p.World.Command.MoveSource = "ware1_shaft_align"
			if distance > 5 || math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1]) > 50 {
				return cmd, true
			}
			landing := crossing.landing
			below := landing
			below[2] -= 2
			floor := g.TracePlayerWithEntities(landing, below, false, s.Movers, s.CollisionBodies)
			if !floor.Valid || floor.StartSolid || floor.Fraction >= 1 || floor.Normal[2] < .7 ||
				g.PlayerTouchesHazard(landing) || !campaignJumpArcClear(g, s, s.Self, landing, 260) {
				return cmd, true
			}
			p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, phase: 2,
				speed: quake.Horizontal(s.Self, landing) / .55, motionMsec: 25, steerVelocity: true, ware1Shaft: true}
			return p.jumpCommand(cmd)
		}
	}
	return cmd, false
}
