package bot

import (
	"log"
	"math"
	"time"

	"q2coopbot/internal/quake"
)

// elevatorRide keeps a single AAS elevator reach active across ordinary route refreshes.
type elevatorRide struct {
	model, toArea int
	gate, exit    quake.Vec3
	stage         string
	bypass        []quake.Vec3
	waitAnchor    *quake.Vec3
}

func (p *Planner) elevatorCommand(cmd quake.UserCmd, board quake.Waypoint) quake.UserCmd {
	s := p.World.Snapshot
	if p.elevator == nil || p.elevator.model != board.Model || p.elevator.toArea != board.ToArea {
		if p.routeIndex+1 >= len(p.route) || p.route[p.routeIndex+1].ElevatorPhase != "exit" {
			p.World.Elevator = "invalid_route"
			return cmd
		}
		p.elevator = &elevatorRide{
			model: board.Model, toArea: board.ToArea, gate: board.Position,
			exit: p.route[p.routeIndex+1].Position, stage: "approach",
		}
		// A ground detour must not inject a jump after boarding starts.
		p.detourUntil = time.Time{}
	}
	ride := p.elevator
	// A fall can leave the player directly below a boarding point, or on
	// a different walkable floor while waiting for landing confirmation.
	// Replan only from a fixed floor with a verified walk out. A moving
	// platform underfoot, an airborne player and a sole lift route retain
	// their existing controller.
	if p.Campaign && s.OnGround && s.Health > 0 && s.Teammate == nil && p.Nav != nil &&
		(ride.stage == "landing_unconfirmed" || ride.stage == "landing_probe" && quake.Horizontal(s.Self, ride.gate) > 192 && quake.Horizontal(s.Self, ride.exit) > 192 ||
			(ride.stage == "approach" || ride.stage == "board" || ride.stage == "wait_bottom" || ride.stage == "landing_probe") && s.Self[2] < ride.gate[2]-56) &&
		p.replanDetachedLift(s, ride) {
		p.elevator = nil
		p.routeKnown = false
		p.World.Elevator = "replan_detached_lift"
		return cmd
	}
	// Boarding is a short local action. Combat can carry the player
	// several rooms away without a teleport or a respawn. A stale board
	// command would otherwise steer directly through intervening walls.
	if p.Campaign && s.OnGround && (ride.stage == "board" || ride.stage == "wait_bottom") &&
		quake.Horizontal(s.Self, ride.gate) > 256 {
		if model, ok := p.World.Geometry.Model(ride.model); ok {
			for _, m := range s.Movers {
				if m.Model == ride.model && m.SolidKnown && m.Solid == 31 && elevatorHullClear(s.Self, model, m.Origin) {
					p.elevator = nil
					p.routeKnown = false
					p.World.Elevator = "replan_distant_boarding"
					return cmd
				}
			}
		}
	}
	setStage := func(stage string) {
		if ride.stage != stage {
			log.Printf("elevator model=%d stage=%s map=%s frame=%d", ride.model, stage, s.Map, s.Frame)
			ride.stage = stage
		}
		p.World.Elevator = ride.stage
	}
	if bunk1ReturnEnabled() && s.Map == "bunk1" && p.campaignDestination == "ware1" && ride.model == 100 && s.OnGround &&
		(ride.stage == "exit" || ride.stage == "landing_probe" || ride.stage == "landing_unconfirmed") &&
		s.Self[2] < ride.exit[2]-32 && quake.Horizontal(s.Self, ride.exit) > 256 {
		// Combat or a fall can carry the bot to a different floor long after boarding.
		p.elevator = nil
		p.routeKnown = false
		p.World.Elevator = "replan_from_lower_floor"
		return cmd
	}
	model, ok := p.World.Geometry.Model(ride.model)
	if !ok {
		setStage("missing_model")
		return cmd
	}
	if s.Map == "fact1" && ride.model == 87 && s.OnGround && p.Nav != nil &&
		(ride.stage == "exit" || ride.stage == "landing_probe" || ride.stage == "landing_unconfirmed") &&
		s.Self[1] < model.Min[1]-16 && p.Nav.ExactAreaFor(s.Self) == ride.toArea {
		// The south landing slopes away from the lift. The AAS exit is
		// uphill of the actual contact point and the route goal is far below it.
		below := s.Self
		below[2] -= 3
		floor := p.World.Geometry.TracePlayerWithEntities(s.Self, below, false, nil, nil)
		if floor.Valid && !floor.StartSolid && floor.Fraction < 1 && floor.Normal[2] >= .7 {
			if route, found := p.fact1HazardDetour(s, p.goalPoint); found && len(route) > 0 && route[0].Model != ride.model {
				p.completeElevator(cmd, ride, s)
				p.route, p.routeOK, p.routeIndex = route, true, 0
				p.World.Route = route
				return cmd
			}
		}
	}
	if ride.model == 117 {
		if move, ok := p.ware2CargoLiftStairRejoin(s, cmd); ok {
			return move
		}
	}
	probe := quake.Vec3{
		math.Max(model.Min[0]+20, math.Min(model.Max[0]-20, ride.gate[0])),
		math.Max(model.Min[1]+20, math.Min(model.Max[1]-20, ride.gate[1])),
		ride.gate[2],
	}
	var mover *quake.Mover
	for i := range s.Movers {
		if s.Movers[i].Model == ride.model {
			mover = &s.Movers[i]
			break
		}
	}
	// A func_plat's network origin moves from the BSP model origin minus the
	// AAS rise to the model origin. Do not step onto a platform we cannot see.
	if mover == nil {
		// During a fight a passenger can already be several rooms past
		// the exit by the time the lift controller resumes. Losing sight
		// alone does not prove a landing. Require a walkable floor,
		// separation from both ends and a fresh route starting on foot.
		if p.Campaign && (ride.stage == "exit" || ride.stage == "landing_probe") &&
			s.OnGround && s.Health > 0 && s.Teammate == nil && p.Nav != nil &&
			quake.Horizontal(s.Self, ride.gate) > 192 && quake.Horizontal(s.Self, ride.exit) > 192 &&
			p.World.Geometry.MovementComplete() && p.Nav.ExactAreaFor(s.Self) > 0 &&
			p.goalPoint != (quake.Vec3{}) && p.liftWalkOut(s) {
			p.elevator = nil
			p.routeKnown = false
			p.World.Elevator = "replan_detached_lift"
			return cmd
		}
		if ride.stage == "ride" || ride.stage == "exit" || ride.stage == "landing_probe" {
			p.World.Elevator = ride.stage + "_mover_hidden"
			return cmd
		}
		if ride.stage == "approach" && quake.Horizontal(s.Self, ride.gate) > 16 {
			setStage("approach")
			return elevatorMove(cmd, s, ride.gate)
		}
		if quake.Horizontal(s.Self, probe) > 12 {
			setStage("probe_mover")
			return elevatorMove(cmd, s, probe)
		}
		setStage("waiting_for_mover")
		return cmd
	}
	center := quake.Vec3{
		(model.Min[0]+model.Max[0])/2 + mover.Origin[0],
		(model.Min[1]+model.Max[1])/2 + mover.Origin[1],
		ride.gate[2],
	}
	inside := s.Self[0] > model.Min[0]+mover.Origin[0]+12 && s.Self[0] < model.Max[0]+mover.Origin[0]-12 &&
		s.Self[1] > model.Min[1]+mover.Origin[1]+12 && s.Self[1] < model.Max[1]+mover.Origin[1]-12
	bottom := mover.Origin[2] <= model.Origin[2]-float64(board.Rise)+16
	if bottom && p.Campaign && s.OnGround && s.Teammate == nil && ride.exit[2]-ride.gate[2] > 56 &&
		(ride.stage == "exit" || ride.stage == "landing_probe" || ride.stage == "landing_unconfirmed") &&
		math.Abs(s.Self[2]-ride.gate[2]) < 16 && quake.Horizontal(s.Self, ride.gate) < 80 {
		// After being pushed back onto the boarding floor, a probe
		// for the upper landing keeps walking into its supporting wall.
		setStage("approach")
	}
	if s.Map == "mine4" && ride.model == 67 && !bottom && s.OnGround &&
		s.Self[2] < 60 && s.Self[0] > model.Min[0]-24 && s.Self[0] < model.Min[0]+22 {
		// After a respawn, approaching underneath the raised platform can
		// keep it from descending. Wait west of its swept hull.
		setStage("wait_bottom")
		wait := quake.Vec3{model.Min[0] - 33, s.Self[1], s.Self[2]}
		if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, wait, "mine4_exit_lift_clear", 110); ok {
			return move
		}
		return cmd
	}
	if s.Map == "mine4" && ride.model == 67 && (ride.stage == "exit" || ride.stage == "landing_probe" || ride.stage == "landing_unconfirmed") {
		if !s.OnGround || s.Self[2] < 270 || mover.Origin[2] < model.Origin[2]-.125 {
			return cmd
		}
		// The perimeter can support the player at the correct height on
		// several sides. Only the east landing leads into the exit hall.
		if s.Self[0] >= 2728 && math.Abs(s.Self[1]-880) <= 35 && elevatorHullClear(s.Self, model, mover.Origin) {
			return p.completeElevator(cmd, ride, s)
		}
		target := quake.Vec3{2742, 880, 280.125}
		if math.Abs(s.Self[1]-880) > 22 {
			target[0] = s.Self[0]
		}
		if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "mine4_exit_lift_east_landing", 125); ok {
			return move
		}
		return cmd
	}
	if !bottom && ride.stage == "approach" && ride.model == 100 {
		if move, active := p.bunk1MainLiftLowerApproach(s, cmd, false); active {
			p.World.Elevator = "approach_around_raised_lift"
			return move
		}
	}
	if !bottom {
		// The player can fall back underneath the raised spawn platform
		// during the exit stage. Clear the trigger and board again.
		if move, ok := p.bunk1SpawnLiftWait(s, cmd, model, *mover); ok {
			setStage("wait_bottom")
			return move
		}
	}
	if !bottom && (ride.stage == "approach" || ride.stage == "wait_bottom") {
		if move, ok := p.clearRaisedLift(s, cmd, ride, model, *mover); ok {
			setStage("wait_bottom")
			p.World.Elevator = "clear_platform_descent"
			return move
		}
		if move, ok := p.ware1ClearCubeLiftDescent(s, cmd, model, *mover); ok {
			setStage("wait_bottom")
			p.World.Elevator = "clear_platform_descent"
			return move
		}
		if move, ok := p.jail5ClearLiftDescent(s, cmd, ride, model, *mover); ok {
			setStage("wait_bottom")
			p.World.Elevator = "clear_platform_descent"
			return move
		}
		if move, ok := p.boss2WaitForArenaLift(s, cmd, ride, model, *mover); ok {
			setStage("wait_bottom")
			return move
		}
		if move, ok := p.bunk1PoolApproachLiftWait(s, cmd, model, *mover); ok {
			setStage("wait_bottom")
			return move
		}
	}
	if ride.model == 37 && base3KeyRouteActive(p.World) && !bottom && s.OnGround &&
		(ride.stage == "approach" || ride.stage == "wait_bottom") &&
		math.Abs(s.Self[2]+423.875) <= 8 && quake.Horizontal(s.Self, ride.gate) < 80 {
		// Waiting beneath the platform keeps the occupancy trigger active.
		// Leave room for the standing hull and then let it descend.
		waitY := model.Min[1] + mover.Origin[1] - 25
		setStage("wait_bottom")
		if dy := waitY - s.Self[1]; dy < -2 {
			move := worldMove(cmd, s, 0, dy, min(110, -dy*8), false)
			probe := move
			probe.Msec = 100
			if p.ware1GroundMoveClear(s, probe, s.Movers) || p.ware1StepUpClear(s, probe) {
				return move
			}
		}
		return cmd
	}
	if s.Map == "ware2" && ride.model == 93 && !bottom && s.OnGround &&
		(ride.stage == "approach" || ride.stage == "wait_bottom") &&
		math.Abs(s.Self[2]-ride.gate[2]) < 8 &&
		(!elevatorHullClear(s.Self, model, mover.Origin) || quake.Horizontal(s.Self, ride.gate) < 70) {
		// The lowered platform fills its shaft. Stop outside its swept
		// hull. Combat can leave the player underneath the raised deck,
		// where an immediate turn toward the boarding point hits the shaft.
		wait := ride.gate
		wait[0] = model.Min[0] + mover.Origin[0] - 25
		if s.Self[0] > wait[0]+4 {
			wait[1] = s.Self[1]
		}
		setStage("wait_bottom")
		distance := quake.Horizontal(s.Self, wait)
		if distance <= 2 {
			return cmd
		}
		move := worldMove(cmd, s, wait[0]-s.Self[0], wait[1]-s.Self[1], min(110, distance*8), false)
		probe := move
		probe.Msec = 100
		if p.ware1GroundMoveClear(s, probe, s.Movers) {
			return move
		}
		return cmd
	}
	if ware1CubeTrial(s) && ride.model == 96 && bottom && s.OnGround &&
		(ride.stage == "exit" || ride.stage == "landing_probe" || ride.stage == "landing_unconfirmed") &&
		math.Abs(s.Self[2]-ride.gate[2]) <= 24 && elevatorHullClear(s.Self, model, mover.Origin) &&
		p.Nav != nil && p.Nav.ExactAreaFor(s.Self) > 0 {
		// Combat can push the bot back down after it has left the upper
		// platform. Route from the lower floor instead of probing the old exit.
		p.elevator = nil
		p.routeKnown = false
		p.World.Elevator = "replan_from_lower_floor"
		log.Printf("elevator model=%d replan from lower floor map=%s frame=%d", ride.model, s.Map, s.Frame)
		return cmd
	}
	if ride.model == 37 && base3KeyRouteActive(p.World) && bottom && !inside && s.OnGround &&
		s.Health > 0 && math.Abs(s.Self[2]+423.875) <= 2 && p.Nav != nil && p.Nav.ExactAreaFor(s.Self) > 0 &&
		(ride.stage == "exit" || ride.stage == "landing_probe" || ride.stage == "landing_unconfirmed") {
		// A fall from the key deck puts the player back on the lower
		// gallery. The route from there must go around the lift wall.
		p.elevator = nil
		p.routeKnown = false
		p.World.Elevator = "replan_from_lower_floor"
		log.Printf("elevator model=%d replan from lower floor map=%s frame=%d", ride.model, s.Map, s.Frame)
		return cmd
	}
	landingRoute, landed := p.warehouseLiftLandingRoute(s, ride, model, *mover)
	if !landed {
		landingRoute, landed = p.base2LiftLandingRoute(s, ride, model, *mover)
	}
	if !landed {
		landingRoute, landed = p.base3KeyLiftLandingRoute(s, ride)
	}
	if !landed {
		landingRoute, landed = p.bunk1PoolApproachLiftLandingRoute(s, ride, *mover)
	}
	if !landed {
		landingRoute, landed = p.power1LiftLandingRoute(s, ride, model, *mover)
	}
	if !landed {
		landingRoute, landed = p.jail5KeyLiftLandingRoute(s, ride)
	}
	if !landed {
		landingRoute, landed = p.mine1OperationsLiftLanding(s, ride, model, *mover)
	}
	if landed {
		p.completeElevator(cmd, ride, s)
		p.route, p.routeOK, p.routeIndex = landingRoute, true, 0
		p.World.Route = landingRoute
		return cmd
	}
	if bottom && ride.model == 143 {
		if move, ok := p.bunk1SpawnLiftReboard(s, cmd, model, *mover); ok {
			setStage("board")
			return move
		}
	}
	if move, active := p.bunk1SpawnLiftExit(s, cmd, ride, *mover); active {
		return move
	}
	if p.bunk1MainLiftLanding(s, ride, model, *mover) {
		p.startBunk1BridgeDependency(s)
		return p.completeElevator(cmd, ride, s)
	}
	// A player can ride alongside the teammate before following activates
	// an AAS elevator reach. Adopt the observed landing instead of boarding
	// the same lift again from its upper stop.
	if (ride.stage == "approach" || ride.stage == "probe_mover" || ride.stage == "waiting_for_mover" || ride.stage == "wait_bottom" || ride.stage == "board") && p.elevatorAtUpperLanding(s, model, *mover) {
		setStage("landing_probe")
	}
	if ride.stage == "landing_unconfirmed" || ride.stage == "landing_probe" {
		if s.OnGround && elevatorHullClear(s.Self, model, mover.Origin) && math.Abs(s.Self[2]-p.goalPoint[2]) < 32 {
			return p.completeElevator(cmd, ride, s)
		}
		if ride.stage == "landing_unconfirmed" {
			return cmd
		}
	}
	if ride.stage == "approach" || ride.stage == "probe_mover" || ride.stage == "waiting_for_mover" {
		if inside && bottom {
			setStage("board")
		} else if quake.Horizontal(s.Self, ride.gate) > 16 {
			setStage("approach")
			return elevatorMove(cmd, s, ride.gate)
		} else {
			setStage("wait_bottom")
			return cmd
		}
	}
	if ride.stage == "wait_bottom" {
		if !bottom {
			if p.requestWarehouseLift(s, *mover) {
				setStage("call_button")
			} else {
				p.resolveBunk1LiftWait(s, *mover)
			}
			return cmd
		}
		setStage("board")
	}
	if ride.stage == "board" {
		if !bottom && !inside {
			setStage("wait_bottom")
			return cmd
		}
		if quake.Horizontal(s.Self, center) > 20 {
			return elevatorMove(cmd, s, center)
		}
		setStage("ride")
	}
	if ride.stage == "ride" {
		// A standing player can hit the low ceiling before this tall platform
		// reaches its upper stop; duck while it carries us upward.
		cmd.Up = -200
		if !inside {
			setStage("board")
			return elevatorMove(cmd, s, center)
		}
		// The crate-room lift passes an intermediate floor. Its exit doors
		// are opened by the touch trigger at the upper stop.
		if bunk1ReturnEnabled() && s.Map == "bunk1" && ride.model == 62 && mover.Origin[2] < model.Origin[2]-4 {
			return cmd
		}
		if s.Map == "base2" && ride.model == 50 && p.campaignDestination == "base3" && s.Teammate == nil && mover.Origin[2] < model.Origin[2]-.125 {
			return cmd
		}
		// On the blue-key route the floor above lift 37 is the actual
		// landing. Exiting during ascent can put the player under its lip.
		if ride.model == 37 && base3KeyRouteActive(p.World) && mover.Origin[2] < model.Origin[2]-.125 {
			return cmd
		}
		if s.Map == "security" && ride.model == 13 && mover.Origin[2] < model.Origin[2]-.125 {
			// The corridor is at the upper stop. Leaving during ascent
			// drops the bot back onto the lower floor.
			return cmd
		}
		if s.Map == "security" && ride.model == 29 && ride.exit[1] < model.Min[1] && mover.Origin[2] < model.Origin[2]-.125 {
			// The south landing toward the grid button is accessible only at the upper stop.
			return cmd
		}
		if s.Map == "mine1" && ride.model == 21 && p.goalPoint == mine1OperationsSwitch && mover.Origin[2] < model.Origin[2]-24 {
			// Keep aboard until the platform is close to the upper control-room corridor.
			return cmd
		}
		if p.Campaign && s.Map == "waste3" && ride.model == 39 && mover.Origin[2] < model.Origin[2]-.125 {
			// The west overhang stops a passenger leaving this lift
			// during ascent and reverses the cab halfway up.
			return cmd
		}
		if s.Map == "mine4" && ride.model == 67 && mover.Origin[2] < model.Origin[2]-.125 {
			// The exit is on the upper floor. Stay on the deck until it
			// reaches the top, even though its AAS reach allows an early exit.
			return cmd
		}
		if s.Map == "jail1" && ride.model == 64 && mover.Origin[2] < model.Origin[2]-.125 {
			return cmd
		}
		// These warehouse lifts open onto their AAS landing at the upper stop.
		if s.Map == "ware2" && (ride.model == 61 || ride.model == 76 || ride.model == 93 || ride.model == 117) && mover.Origin[2] < model.Origin[2]-4 {
			return cmd
		}
		// The AAS exit can be below the final platform height. Begin moving
		// toward it during ascent, before the upper wall blocks a late exit.
		if mover.Origin[2] < model.Origin[2]-float64(board.Rise)+30 || !s.OnGround {
			return cmd
		}
		setStage("exit")
	}
	if ride.stage == "exit" || ride.stage == "landing_probe" {
		cmd.Up = -200
		if p.elevatorExitCanStand(s, ride.exit) {
			cmd.Up = 0
		}
		if bottom && inside && quake.Horizontal(s.Self, ride.exit) > 32 {
			setStage("ride")
			return cmd
		}
		if ride.stage == "exit" && quake.Horizontal(s.Self, ride.exit) > 16 {
			return p.elevatorExitMove(cmd, s, ride.exit, model, *mover)
		}
		if s.Self[2]-p.goalPoint[2] > 40 || !elevatorHullClear(s.Self, model, mover.Origin) {
			if ride.stage == "exit" && !s.OnGround {
				return cmd
			}
			// An AAS area may cover both the lift edge and a lower landing.
			// Probe a short distance away from the platform, then require
			// actual ground contact at the teammate's level.
			setStage("landing_probe")
			awayX, awayY := ride.exit[0]-center[0], ride.exit[1]-center[1]
			distance := math.Hypot(awayX, awayY)
			if distance < 1 {
				setStage("landing_unconfirmed")
				return cmd
			}
			landing := quake.Vec3{ride.exit[0] + 64*awayX/distance, ride.exit[1] + 64*awayY/distance, ride.exit[2]}
			if quake.Horizontal(s.Self, landing) > 12 {
				return p.elevatorExitMove(cmd, s, landing, model, *mover)
			}
			setStage("landing_unconfirmed")
			return cmd
		}
		if !s.OnGround || p.Nav.AreaFor(s.Self) != ride.toArea && quake.Horizontal(s.Self, p.goalPoint) > 100 {
			return cmd
		}
		return p.completeElevator(cmd, ride, s)
	}
	return cmd
}

func (p *Planner) completeElevator(cmd quake.UserCmd, ride *elevatorRide, s quake.Snapshot) quake.UserCmd {
	p.routeIndex += 2
	p.elevator = nil
	p.World.Elevator = "completed"
	p.World.Route = p.route[p.routeIndex:]
	log.Printf("elevator model=%d completed map=%s frame=%d", ride.model, s.Map, s.Frame)
	return cmd
}

func (p *Planner) replanDetachedLift(s quake.Snapshot, ride *elevatorRide) bool {
	g := p.World.Geometry
	if !g.MovementComplete() || p.Nav.ExactAreaFor(s.Self) < 1 || p.goalPoint == (quake.Vec3{}) {
		return false
	}
	// The AAS boarding point is on top of the thick base3 platform,
	// 125 units above the waiting floor. Stepping out of its shaft is
	// deliberate. A fresh route goes straight back under the same lift
	// before its return timer expires.
	if ride.model == 37 && base3KeyRouteActive(p.World) &&
		(ride.stage == "approach" || ride.stage == "wait_bottom") &&
		math.Abs(s.Self[2]+423.875) <= 8 && quake.Horizontal(s.Self, ride.gate) < 80 {
		return false
	}
	model, ok := g.Model(ride.model)
	if !ok {
		return false
	}
	for _, m := range s.Movers {
		if m.Model != ride.model || !m.SolidKnown || m.Solid != 31 || !elevatorHullClear(s.Self, model, m.Origin) {
			continue
		}
		return p.liftWalkOut(s)
	}
	return false
}

// A push during combat can strand an approach or an exit on the wrong
// side of a wall. Abandon only the local ride, keeping the campaign goal.
func (p *Planner) releaseBlockedLift(s quake.Snapshot, k travelKey) bool {
	r := p.elevator
	if !p.Campaign || r == nil || r.model != k.liftModel || r.stage != k.liftStage ||
		p.Nav == nil || !s.OnGround || s.Health <= 0 || s.Teammate != nil || p.jump != nil ||
		p.World.Geometry == nil || !p.World.Geometry.MovementComplete() || p.goalPoint == (quake.Vec3{}) {
		return false
	}
	if k.liftSeen {
		if !p.replanDetachedLift(s, r) {
			return false
		}
	} else if k.liftStage != "approach" || quake.Horizontal(s.Self, r.gate) <= 256 ||
		p.Nav.ExactAreaFor(s.Self) < 1 || !p.liftWalkOut(s) {
		return false
	}
	p.elevator = nil
	p.routeKnown = false
	return true
}

func (p *Planner) liftWalkOut(s quake.Snapshot) bool {
	g := p.World.Geometry
	below := s.Self
	below[2] -= 2
	// A fully lowered door leaves a six-unit sill above the static
	// corridor. Verify its network position and current hull support.
	if s.Map == "bunk1" {
		for _, m := range s.Movers {
			if m.Model == 118 && m.SolidKnown && m.Solid == 31 && m.Origin == (quake.Vec3{0, 0, -122}) {
				if _, ok := g.MoverFooting(m, s.Self, 1); ok {
					below[2] -= 6
				}
			}
		}
	}
	floor := g.TracePlayer(s.Self, below, s.Ducked)
	if !floor.Valid || floor.StartSolid || floor.Fraction >= 1 || floor.Normal[2] < .7 || g.PlayerTouchesHazard(s.Self) {
		return false
	}
	r, ok := p.campaignDependencyNavigator(s).Route(s.Self, p.goalPoint)
	if !ok {
		return false
	}
	for _, pt := range r {
		if pt.Kind != 2 || pt.Model != 0 || pt.ElevatorPhase != "" {
			return false
		}
		if quake.Horizontal(pt.Position, s.Self) > 20 {
			return true
		}
	}
	return false
}

func elevatorMove(cmd quake.UserCmd, s quake.Snapshot, target quake.Vec3) quake.UserCmd {
	return worldMove(cmd, s, target[0]-s.Self[0], target[1]-s.Self[1], 300, false)
}

// Preserve full walking speed while headroom permits it. Always reserve an
// additional 24 units of ascent before permitting the standing hull.
func (p *Planner) elevatorExitCanStand(s quake.Snapshot, target quake.Vec3) bool {
	g := p.World.Geometry
	if g == nil || !s.OnGround || p.goalPoint[2]-s.Self[2] > 40 {
		return false
	}
	dx, dy := target[0]-s.Self[0], target[1]-s.Self[1]
	distance := math.Hypot(dx, dy)
	if distance < 1 {
		return false
	}
	raised := s.Self
	raised[2] += 24
	next := raised
	next[0] += 30 * dx / distance
	next[1] += 30 * dy / distance
	return g.PlayerMoveClear(s.Self, raised) && g.PlayerMoveClear(raised, next)
}

func elevatorHullClear(pos quake.Vec3, model quake.BSPModel, origin quake.Vec3) bool {
	return pos[0]-16 >= model.Max[0]+origin[0] || pos[0]+16 <= model.Min[0]+origin[0] || pos[1]-16 >= model.Max[1]+origin[1] || pos[1]+16 <= model.Min[1]+origin[1]
}
