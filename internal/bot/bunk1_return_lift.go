package bot

import (
	"math"
	"os"

	"q2coopbot/internal/quake"
)

var bunk1ReturnDock = quake.Vec3{-520, -118, -167.875}
var bunk1SpawnLiftLanding = quake.Vec3{124, -798, 24.125}

// On the ramp-shaped train, AAS can point to the stairs underneath the brush.
// Follow the train downhill to the west landing before resuming the route.
func (p *Planner) bunk1TrainDismount(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g := p.World.Geometry
	if s.Map != "bunk1" || p.campaignDestination != "ware1" || s.Teammate != nil || !s.OnGround || s.Health <= 0 ||
		p.Nav == nil || !g.HasCollision() || (p.World.Goal != "reach_level_exit" && p.World.Goal != "recover_health") {
		return cmd, false
	}
	for _, mover := range s.Movers {
		if mover.Model != 78 || !mover.SolidKnown || mover.Solid != 31 || mover.Angles != (quake.Vec3{}) ||
			!p.stationaryBridge(mover.Model, mover.Origin) {
			continue
		}
		model, ok := g.Model(mover.Model)
		if !ok {
			continue
		}
		// On the eastern half, use the ramp only when the current reach
		// already heads down it. A flat trace would miss the sloped support.
		if s.Self[0] > (model.Min[0]+model.Max[0])/2+mover.Origin[0] &&
			(len(p.World.Route) == 0 || p.World.Route[0].Position[0] > s.Self[0]-32 ||
				p.World.Route[0].Position[2] > s.Self[2]-16) {
			continue
		}
		// Hull contact on the sloped train puts the center above its surface.
		if _, supported := g.MoverFooting(mover, s.Self, 8); !supported {
			continue
		}
		target := quake.Vec3{model.Min[0] + mover.Origin[0] - 24, s.Self[1], s.Self[2]}
		floor := target
		// Check the eventual floor and then validate each short command
		// separately against the train and all other current hulls.
		floor[2] -= 40
		support := g.TracePlayer(target, floor, false)
		if !support.Valid || support.StartSolid || support.Fraction >= 1 || support.Normal[2] < .7 ||
			g.PlayerTouchesHazard(support.End) || g.LaserMoveHazard(s.Self, target) {
			return cmd, false
		}
		landing := support.End
		landing[2] += .125
		if _, reachable := p.Nav.Route(landing, p.goalPoint); !reachable {
			return cmd, false
		}
		return p.bunk1SupportedRouteMove(s, cmd, target, "bunk1_train_dismount")
	}
	return cmd, false
}

func bunk1ReturnEnabled() bool {
	return os.Getenv("Q2_BUNK1_LIFT_RETURN") == "1"
}

// The return corridor's AAS route can lead into the side of the explosive
// crate while the player's hull still overlaps its southern edge.
func (p *Planner) bunk1CrateDismount(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g := p.World.Geometry
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || p.campaignDestination != "ware1" ||
		s.Teammate != nil || !s.OnGround || s.Ducked || s.Health <= 0 ||
		p.World.Goal != "reach_level_exit" || p.Nav == nil || !g.HasCollision() ||
		p.jump != nil || p.elevator != nil || p.button != nil || nearbyGroundBrushModel(s, g) != 96 {
		return cmd, false
	}
	target := quake.Vec3{-960, 730, s.Self[2]}
	distance := quake.Horizontal(s.Self, target)
	if distance < 6 || distance > 48 || g.LaserMoveHazard(s.Self, target) {
		return cmd, false
	}
	movers := p.campaignDoorMovers(s)
	path := g.TracePlayerWithEntities(s.Self, target, false, movers, s.CollisionBodies)
	floor := target
	floor[2] -= 18
	support := g.TracePlayerWithEntities(target, floor, false, movers, s.CollisionBodies)
	if !path.Valid || path.StartSolid || path.Fraction < 1 || !support.Valid || support.StartSolid ||
		support.Fraction >= 1 || support.Normal[2] < .7 || g.PlayerTouchesHazard(support.End) {
		return cmd, false
	}
	landing := support.End
	landing[2] += .125
	if p.Nav.ExactAreaFor(s.Self) == p.Nav.ExactAreaFor(landing) {
		return cmd, false
	}
	if _, reachable := p.Nav.Route(landing, p.goalPoint); !reachable {
		return cmd, false
	}
	decision := p.World.Command
	move, _ := p.bunk1SupportedRouteMove(s, cmd, target, "bunk1_crate_dismount")
	if move.Forward == 0 && move.Side == 0 {
		p.World.Command = decision
		return cmd, false
	}
	return move, true
}

// Back off the health route's ledge when the next walk-off has no
// verified landing. The same strip is reachable on the way in.
func (p *Planner) bunk1HealthLedgeRejoin(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if os.Getenv("Q2_BUNK1_HEALTH_LEDGE_REJOIN") != "1" || !bunk1ReturnEnabled() ||
		s.Map != "bunk1" || s.Teammate != nil || p.campaignDestination != "ware1" ||
		(p.World.Goal != "recover_health" && p.World.Goal != "reach_level_exit") ||
		p.World.Campaign == nil || p.World.Campaign.Exit == nil || p.World.Geometry == nil || p.Nav == nil ||
		p.jump != nil || p.elevator != nil || p.button != nil || !s.OnGround || s.Ducked || s.Health <= 0 ||
		s.Self[0] < -238 || s.Self[0] > -205 || s.Self[1] < 16 || s.Self[1] > 28 ||
		math.Abs(s.Self[2]-32.125) > 2 {
		return cmd, false
	}
	route := p.World.Route
	healthDrop := p.World.Goal == "recover_health" && len(route) >= 2 &&
		route[0].Kind == 7 && route[1].Kind == 7 &&
		route[0].Position == (quake.Vec3{-219.5, 23, 32}) &&
		route[1].Position == (quake.Vec3{-219.5, 50, -40})
	if !healthDrop && p.World.Navigation != "unreachable" {
		return cmd, false
	}
	rejoin := quake.Vec3{s.Self[0], 4, 32.125}
	if _, ok := p.Nav.Route(rejoin, p.World.Campaign.Exit.Center); !ok {
		return cmd, false
	}
	decision := p.World.Command
	move, _ := p.bunk1SupportedRouteMoveAtSpeed(s, cmd, rejoin, "bunk1_health_ledge_rejoin", false, 110)
	if move.Forward == 0 && move.Side == 0 {
		p.World.Command = decision
		return cmd, false
	}
	if p.healthActive {
		p.abandonHealthGoal(s, p.healthTarget)
	}
	return move, true
}

func (p *Planner) bunk1PitExitGoal(s quake.Snapshot, healthGoal, campaignPoint quake.Vec3) (quake.Vec3, bool) {
	d := p.campaignDependency
	if os.Getenv("Q2_BUNK1_PIT_RECOVERY") != "1" || !bunk1ReturnEnabled() ||
		s.Map != "bunk1" || p.campaignDestination != "ware1" || p.World.Goal != "recover_health" ||
		p.World.Geometry == nil || p.Nav == nil || !s.OnGround || s.Health <= 0 ||
		math.Abs(s.Self[2]+167.875) > 8 || d == nil || (d.DoorModel != 100 && d.DoorModel != 112) {
		return quake.Vec3{}, false
	}
	nav := p.campaignDependencyNavigator(s)
	if _, ok := nav.Route(s.Self, healthGoal); ok {
		return quake.Vec3{}, false
	}
	if _, ok := p.checkedCampaignGroundRoute(s, healthGoal); ok {
		return quake.Vec3{}, false
	}
	// Keep the current stage's target when an unreachable health pickup
	// preempts it. After the call, the campaign target is the lift dock.
	if _, ok := nav.Route(s.Self, campaignPoint); !ok {
		return quake.Vec3{}, false
	}
	p.World.Goal = "reach_level_exit"
	if p.World.Campaign != nil {
		p.World.Campaign.State = "bunk1_pit_unreachable_health"
	}
	return campaignPoint, true
}

func (p *Planner) bunk1PitShelfDescent(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || p.campaignDestination != "ware1" ||
		p.World.Geometry == nil || p.Nav == nil || p.elevator != nil || s.Health <= 0 {
		return cmd, false
	}
	if p.jump == nil {
		x, y, z := s.Self[0], s.Self[1], s.Self[2]
		if !s.OnGround || s.Ducked || p.World.Goal != "reach_level_exit" || p.World.Navigation != "unreachable" ||
			math.Abs(z+103.875) > 3 || s.Teammate != nil || p.button != nil {
			return cmd, false
		}
		if x < -805 || x > -197 || y < -309 || y > 432 {
			return cmd, false
		}
		if x < -732 && y >= 369 {
			// From the recessed corner the only open direction is east.
			return p.bunk1SupportedRouteMoveAtSpeed(s, cmd, quake.Vec3{-724, y, z}, "bunk1_pit_shelf_rejoin", true, 100)
		}
		if !p.planBunk1PitDescent(s) {
			return cmd, false
		}
		p.jump.bunk1PitShelfDrop = true
	}
	if !p.jump.bunk1PitShelfDrop {
		return cmd, false
	}
	decision := p.World.Command
	move, active := p.jumpCommand(quake.UserCmd{Msec: cmd.Msec, Yaw: cmd.Yaw, Pitch: cmd.Pitch})
	decision.MoveSource, decision.MoveLimitReason = "bunk1_pit_shelf_drop", p.World.Command.LimitReason
	decision.Skill = "walk_off"
	p.World.Command = decision
	return copyRouteMovement(cmd, move, s), active
}

func (p *Planner) bunk1SpawnLiftExitActive(s quake.Snapshot, lift quake.Mover) bool {
	return bunk1ReturnEnabled() && s.Map == "bunk1" && p.campaignDestination == "ware1" &&
		lift.Model == 143 && lift.Origin[2] == 0 && s.OnGround && s.Self[0] >= 72 && s.Self[0] <= 176 &&
		s.Self[1] >= -888 && s.Self[1] <= -790 && s.Self[2] >= 14 && s.Self[2] <= 27
}

// Several ledges around the same pit have no outgoing AAS reach. Search
// the lower corridor toward the return dock, checking the actual horizontal
// sweep, vertical clearance, floor support, hazards and onward connectivity.
func (p *Planner) planBunk1PitDescent(s quake.Snapshot) bool {
	return p.planSupportedWalkOff(s, bunk1ReturnDock)
}

func (p *Planner) planSupportedWalkOff(s quake.Snapshot, destination quake.Vec3) bool {
	g := p.World.Geometry
	goal := p.goalPoint
	p.goalPoint = destination
	defer func() { p.goalPoint = goal }()
	heading := math.Atan2(destination[1]-s.Self[1], destination[0]-s.Self[0])
	for _, delta := range [...]float64{0, -45, 45, -90, 90, -135, 135, 180} {
		a := heading + delta*math.Pi/180
		for _, distance := range [...]float64{56, 80, 95} {
			landing := quake.Vec3{s.Self[0] + math.Cos(a)*distance, s.Self[1] + math.Sin(a)*distance, destination[2]}
			area := p.Nav.ExactAreaFor(landing)
			if area <= 0 {
				continue
			}
			above := landing
			above[2] = s.Self[2]
			free := func(from, to quake.Vec3) bool {
				tr := g.TracePlayerWithEntities(from, to, false, s.Movers, s.CollisionBodies)
				return tr.Valid && !tr.StartSolid && tr.Fraction == 1
			}
			if !free(s.Self, above) || !free(above, landing) {
				continue
			}
			landing[2] -= .125
			if !p.planWalkOffRoute([]quake.Waypoint{{Position: s.Self, Kind: 7, ToArea: area}, {Position: landing, Kind: 7, ToArea: area}}) {
				continue
			}
			// The walk-off planner can offset a blocked landing. Check
			// that alternative against today's moving actors as well.
			above = p.jump.landing
			above[2] = s.Self[2]
			if math.Abs(p.jump.landing[2]-destination[2]) < 2 && free(s.Self, above) && free(above, p.jump.landing) {
				return true
			}
			p.jump = nil
		}
	}
	return false
}

// Staying under the raised spawn lift keeps its occupancy trigger active.
// Wait south of the swept platform, with the whole player hull clear.
func (p *Planner) bunk1SpawnLiftWait(s quake.Snapshot, cmd quake.UserCmd, model quake.BSPModel, lift quake.Mover) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if lift.Model != 143 || !bunk1ReturnEnabled() || s.Map != "bunk1" || p.campaignDestination != "ware1" ||
		p.World.Goal != "reach_level_exit" || !p.World.Geometry.MovementComplete() || !s.OnGround || s.Health <= 0 ||
		x < 72 || x > 176 || y < -925 || y > -842 || math.Abs(z+108) > 5 {
		return cmd, false
	}
	for _, button := range s.Movers {
		if button.Model == 123 && button.Origin[1] > 1 {
			waitY := model.Min[1] + lift.Origin[1] - 25
			if y <= waitY+2 {
				cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
				p.World.Command.LimitReason = "bunk1_spawn_lift_clear_wait"
				return cmd, true
			}
			// This is a holding point on the current lift approach, so
			// reaching it must not discard the active elevator route.
			known := p.routeKnown
			move, ok := p.bunk1SupportedRouteMove(s, cmd, quake.Vec3{x, waitY, z}, "bunk1_spawn_lift_clear_trigger")
			p.routeKnown = known
			return move, ok
		}
	}
	return cmd, false
}

// Step off the low shelf onto the pit floor before approaching the lift.
func (p *Planner) bunk1SpawnShelfStep(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if os.Getenv("Q2_BUNK1_SPAWN_SHELF_STEP") != "1" || !bunk1ReturnEnabled() ||
		s.Map != "bunk1" || s.Teammate != nil || p.campaignDestination != "ware1" ||
		p.World.Goal != "reach_level_exit" || p.World.Geometry == nil ||
		p.jump != nil || p.elevator != nil || !s.OnGround || s.Health <= 0 ||
		s.Self[0] < 208 || s.Self[0] > 232 || s.Self[1] < -858 || s.Self[1] > -842 ||
		math.Abs(s.Self[2]+87.875) > 2 {
		return cmd, false
	}
	for _, mover := range s.Movers {
		if mover.Model == 143 && mover.SolidKnown && mover.Solid != 0 && mover.Origin[2] <= -118 {
			target := quake.Vec3{s.Self[0], -875, -103.875}
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "bunk1_spawn_shelf_step", 120)
		}
	}
	return cmd, false
}

func (p *Planner) bunk1SpawnLiftExit(s quake.Snapshot, cmd quake.UserCmd, ride *elevatorRide, lift quake.Mover) (quake.UserCmd, bool) {
	if !p.bunk1SpawnLiftExitActive(s, lift) {
		return cmd, false
	}
	if s.Self[1] >= -810 && math.Abs(s.Self[2]-24.125) < 3 {
		return p.completeElevator(cmd, ride, s), true
	}
	// This approach can enter the elevator reach from its upper stop.
	// Step to the adjacent floor while the observed platform is raised.
	return p.bunk1SupportedRouteMove(s, cmd, bunk1SpawnLiftLanding, "bunk1_spawn_lift_exit")
}

func (p *Planner) bunk1SpawnLiftReboard(s quake.Snapshot, cmd quake.UserCmd, model quake.BSPModel, lift quake.Mover) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "bunk1" || p.campaignDestination != "ware1" || !bunk1ReturnEnabled() ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 ||
		!lift.SolidKnown || lift.Solid != 31 || lift.Origin[2] > -118 ||
		x < 72 || x > 196 || y < -925 || y > -878 || math.Abs(z+104) > 4 {
		return cmd, false
	}
	// If the last ride left the player below the platform, approach the
	// bottom deck on foot before resuming the elevator's exit phase.
	at := quake.Vec3{(model.Min[0]+model.Max[0])/2 + lift.Origin[0],
		(model.Min[1]+model.Max[1])/2 + lift.Origin[1], z}
	cmd.Up = 0
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, at, "bunk1_spawn_lift_reboard", 125)
}

func (p *Planner) bunk1SpawnLiftRejoin(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if p.World.Goal != "reach_level_exit" || p.World.Navigation != "unreachable" ||
		p.Nav == nil || !p.World.Geometry.MovementComplete() || s.Teammate != nil ||
		p.jump != nil || p.elevator != nil || s.Health <= 0 {
		return cmd, false
	}
	for _, lift := range s.Movers {
		if !p.bunk1SpawnLiftExitActive(s, lift) || !lift.SolidKnown || lift.Solid != 31 {
			continue
		}
		// Near the western edge, the raised platform has a distinct AAS
		// area. Rejoin the reachable center before stepping onto the deck.
		target := quake.Vec3{124, -832, 24.125}
		if route, ok := p.campaignDependencyNavigator(s).Route(target, p.goalPoint); !ok || len(route) == 0 {
			return cmd, false
		}
		return p.bunk1SupportedRouteMove(s, cmd, target, "bunk1_spawn_lift_rejoin")
	}
	return cmd, false
}

// A rejected combat strafe can leave U1 standing on the raised platform.
// Keep its aim and attack while substituting the supported exit movement.
func (p *Planner) bunk1SpawnLiftCombatMove(cmd quake.UserCmd) (quake.UserCmd, bool) {
	s := p.World.Snapshot
	if p.World.Goal != "reach_level_exit" || p.jump != nil ||
		!bunk1LiftCombatWeapon(s) || cmd.Forward != 0 || cmd.Side != 0 || cmd.Up > 0 || p.World.Geometry == nil {
		return cmd, false
	}
	for _, lift := range s.Movers {
		if !p.bunk1SpawnLiftExitActive(s, lift) || s.Self[1] >= -810 {
			continue
		}
		if _, grounded := p.World.Geometry.MoverFooting(lift, s.Self, 2); !grounded {
			continue
		}
		return p.bunk1SupportedCombatMove(s, cmd, bunk1SpawnLiftLanding, "bunk1_spawn_lift_combat_exit")
	}
	return cmd, false
}

func (p *Planner) bunk1SupportedCombatMove(s quake.Snapshot, cmd quake.UserCmd, target quake.Vec3, source string) (quake.UserCmd, bool) {
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, source, 110)
}

func (p *Planner) bunk1SupportedCombatMoveAtSpeed(s quake.Snapshot, cmd quake.UserCmd, target quake.Vec3, source string, speed float64) (quake.UserCmd, bool) {
	decision := p.World.Command
	move, _ := p.bunk1SupportedRouteMoveAtSpeed(s, cmd, target, source, true, speed)
	p.World.Command = decision
	if move.Forward == 0 && move.Side == 0 {
		return cmd, false
	}
	p.World.Command.MoveSource = source
	p.World.Command.MoveLimitReason = ""
	return move, true
}

func (p *Planner) bunk1MainLiftCombatApproach(cmd quake.UserCmd, fighting, fallingBack bool) (quake.UserCmd, bool) {
	s := p.World.Snapshot
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || !p.campaignActive(s) || p.campaignDestination != "ware1" ||
		p.World.Goal != "reach_level_exit" || !bunk1LiftCombatWeapon(s) || p.World.Geometry == nil || p.bunk1ExplosiveCleared {
		return cmd, false
	}
	if move, active := p.bunk1ReturnLiftRejoin(s, cmd, true); active {
		return move, true
	}
	if move, active := p.bunk1MainLiftRejoin(s, cmd, true); active {
		return move, true
	}
	d := p.campaignDependency
	if p.jump != nil {
		if d != nil && d.DoorModel == 100 && p.bunk1MainLiftDropPlanned() {
			return p.bunk1MainLiftCombatDescent(s, cmd)
		}
		return cmd, false
	}
	if d != nil && d.DoorModel == 112 && d.ButtonMoved &&
		(d.LiftBoarding || d.LiftBoarded || quake.Distance(s.Self, bunk1ReturnDock) <= 18) {
		if fighting && !d.LiftBoarding && !d.LiftBoarded {
			return cmd, false
		}
		if !d.LiftBoarding && !d.LiftBoarded {
			for _, enemy := range s.Enemies {
				if enemy.ClearShot != nil && *enemy.ClearShot && quake.Distance(s.Self, enemy.Origin) < 280 {
					return cmd, false
				}
			}
		}
		decision := p.World.Command
		move, active := p.bunk1ReturnLiftCommandWithAim(s, cmd, true)
		if active {
			decision.MoveSource = p.World.Command.MoveSource
			decision.MoveLimitReason = p.World.Command.LimitReason
			p.World.Command = decision
			return move, true
		}
	}
	rim := s.Self[0] >= -1040 && s.Self[0] <= -460 && math.Abs(s.Self[2]-24.125) <= 10 &&
		(d == nil || d.DoorModel == 100)
	pit := d != nil && (d.DoorModel == 100 || d.DoorModel == 112) && math.Abs(s.Self[2]+167.875) <= 6 &&
		s.Self[0] >= -850 && s.Self[0] <= -150
	if p.elevator != nil && p.elevator.model == 100 && p.routeIndex < len(p.route) {
		board := p.route[p.routeIndex]
		if board.Model == 100 && board.ElevatorPhase == "board" {
			return p.bunk1MainLiftCombatRide(s, cmd, board)
		}
	}
	galleryApproach := fighting && rim && d == nil && p.bunk1MainLiftGalleryApproach(s)
	if fighting && !galleryApproach {
		return cmd, false
	}
	if !s.OnGround || p.elevator != nil || p.button != nil ||
		s.Self[1] < -320 || s.Self[1] > 450 || !rim && !pit {
		return cmd, false
	}
	if pit && d.DoorModel == 100 && !d.ButtonMoved {
		return p.bunk1MainLiftButtonCombatMove(s, cmd, d.Goal)
	}
	if fallingBack && len(p.World.Route) > 0 {
		w := p.World.Route[0]
		if w.Kind == 2 && math.Abs(w.Position[2]-s.Self[2]) <= 18 &&
			bunk1MoveMaintainsEnemyDistance(s, w.Position) {
			return p.bunk1SupportedCombatMove(s, cmd, w.Position, "bunk1_combat_fallback")
		}
	}
	upperThreat := false
	for _, enemy := range s.Enemies {
		if enemy.ClearShot == nil || !*enemy.ClearShot {
			continue
		}
		if enemy.Origin[2]-s.Self[2] < 128 || quake.Distance(s.Self, enemy.Origin) < 320 {
			return cmd, false
		}
		upperThreat = true
	}
	if !upperThreat && d == nil && !(rim && p.bunk1LoweredLiftOnRoute(s)) {
		return cmd, false
	}
	if len(p.World.Route) == 0 {
		// The button and the last approach can share one AAS area.
		// Each movement step still needs verified support and clearance.
		if pit && quake.Horizontal(s.Self, p.goalPoint) <= 200 && math.Abs(p.goalPoint[2]-s.Self[2]) <= 6 {
			return p.bunk1SupportedCombatMove(s, cmd, p.goalPoint, "bunk1_main_lift_combat_approach")
		}
		return cmd, false
	}
	w := p.World.Route[0]
	// Nearby walking reaches can remain in front of the elevator reach
	// while the combat controller circles the closed platform.
	if d == nil && s.Self[0] >= -1024 && s.Self[0] <= -796 && math.Abs(s.Self[1]+64) <= 40 {
		for _, lift := range s.Movers {
			if lift.Model == 100 && lift.Origin[2] == 0 && p.resolveBunk1LiftWait(s, lift) {
				cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
				p.World.Command.MoveSource = "bunk1_main_lift_combat_call"
				return cmd, true
			}
		}
	}
	switch w.Kind {
	case 2:
		if math.Abs(w.Position[2]-s.Self[2]) <= 18 {
			if galleryApproach {
				return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, w.Position, "bunk1_main_lift_gallery_approach", 180)
			}
			return p.bunk1SupportedCombatMove(s, cmd, w.Position, "bunk1_main_lift_combat_approach")
		}
	case 11:
		if w.Model == 100 && w.ElevatorPhase == "board" && p.bunk1LoweredLiftOnRoute(s) {
			return p.bunk1MainLiftCombatRide(s, cmd, w)
		}
	case 7:
		if d == nil || len(p.World.Route) < 2 || p.World.Route[1].Kind != 7 ||
			quake.Horizontal(w.Position, quake.Vec3{-512, 215, 24.125}) > 24 || p.World.Route[1].Position[2] > -160 {
			break
		}
		if p.planWalkOff() {
			if p.bunk1MainLiftDropPlanned() {
				return p.bunk1MainLiftCombatDescent(s, cmd)
			}
			p.jump = nil
		}
		if quake.Horizontal(s.Self, w.Position) > 18 {
			return p.bunk1SupportedCombatMove(s, cmd, w.Position, "bunk1_main_lift_combat_approach")
		}
	}
	return cmd, false
}

// Follow the local lift approach while the only observed threats are
// distant soldiers on the high gallery. Low or nearby enemies retain control.
func (p *Planner) bunk1MainLiftGalleryApproach(s quake.Snapshot) bool {
	if os.Getenv("Q2_BUNK1_LIFT_GALLERY_APPROACH") != "1" || s.Teammate != nil || s.Weapon != "Blaster" ||
		s.Self[0] < -950 || s.Self[0] > -745 || s.Self[1] < -255 || s.Self[1] > -24 ||
		len(p.World.Route) == 0 || p.World.Route[0].Kind != 2 {
		return false
	}
	for _, enemy := range s.Enemies {
		if enemy.ClearShot == nil || !*enemy.ClearShot {
			continue
		}
		if enemy.Origin[2]-s.Self[2] < 200 || quake.Distance(s.Self, enemy.Origin) < 400 ||
			(enemy.Class != "monster_soldier" && enemy.Class != "monster_soldier_ss" && enemy.Class != "monster_soldier_light") {
			return false
		}
	}
	for _, w := range p.World.Route {
		if w.Kind == 11 {
			return w.Model == 100 && w.ElevatorPhase == "board"
		}
		if w.Kind != 2 {
			return false
		}
	}
	return false
}

func bunk1UnderGalleryPosition(s quake.Snapshot) bool {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	return x >= -1680 && x <= -1450 && y >= 690 && y <= 840 && math.Abs(z+39.875) <= 3
}

func (p *Planner) bunk1UnderGalleryAdvance(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	z := s.Self[2]
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || !p.campaignActive(s) || p.campaignDestination != "ware1" ||
		p.World.Goal != "reach_level_exit" || p.World.Navigation != "ready" || p.jump != nil || p.elevator != nil ||
		!s.OnGround || s.Health <= 0 || !p.World.Geometry.MovementComplete() ||
		!bunk1UnderGalleryPosition(s) || len(p.World.Route) == 0 {
		return cmd, false
	}
	// An enemy on the same floor can block the passage. Fire at distant
	// gallery soldiers while following the supported waypoints below them.
	for _, enemy := range s.Enemies {
		distance := quake.Distance(s.Self, enemy.Origin)
		if distance < 140 || enemy.ClearShot != nil && *enemy.ClearShot &&
			(enemy.Origin[2]-z < 200 || distance < 300) {
			return cmd, false
		}
	}
	for _, w := range p.World.Route {
		distance := quake.Horizontal(s.Self, w.Position)
		if w.Kind != 2 || math.Abs(w.Position[2]-z) > 4 || distance > 125 {
			break
		}
		if distance >= 12 {
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, w.Position, "bunk1_under_gallery_advance", 180)
		}
	}
	return cmd, false
}

func (p *Planner) bunk1MainLiftRejoin(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || !p.campaignActive(s) || p.campaignDestination != "ware1" ||
		p.World.Goal != "reach_level_exit" || p.elevator != nil || p.jump != nil || p.World.Geometry == nil ||
		!s.OnGround || math.Abs(s.Self[2]-232.125) > 4 {
		return cmd, false
	}
	for _, lift := range s.Movers {
		if lift.Model != 100 || math.Abs(lift.Origin[2]) > .125 {
			continue
		}
		if _, grounded := p.World.Geometry.MoverFooting(lift, s.Self, 3); !grounded {
			return cmd, false
		}
		// A combat strafe can land on the platform after its original route
		// completed. Use the supported east exit at the observed upper stop.
		target := quake.Vec3{-866, -64, 232.125}
		if math.Abs(s.Self[1]-target[1]) > 12 {
			target[0] = s.Self[0]
		}
		const source = "bunk1_main_lift_rejoin"
		if keepAim {
			return p.bunk1SupportedCombatMove(s, cmd, target, source)
		}
		return p.bunk1SupportedRouteMove(s, cmd, target, source)
	}
	return cmd, false
}

func (p *Planner) bunk1MainLiftLowerApproach(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || s.Teammate != nil || p.campaignDestination != "ware1" ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 || p.jump != nil ||
		!p.World.Geometry.MovementComplete() || p.elevator != nil && (p.elevator.model != 100 || p.elevator.stage != "approach") {
		return cmd, false
	}
	model, ok := p.World.Geometry.Model(100)
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	westEdge, eastEdge := model.Min[0]+26, model.Max[0]+16
	stripY := model.Max[1] - 16
	if !ok || x < model.Min[0]+12 || x >= eastEdge || y < -78 || y > stripY+4 || math.Abs(z-24.125) > 2 ||
		x > westEdge && math.Abs(y-stripY) > 4 {
		return cmd, false
	}
	for _, lift := range s.Movers {
		if lift.Model != 100 || !lift.SolidKnown || lift.Solid == 0 || lift.Origin != model.Origin {
			continue
		}
		// The raised lift fills the straight AAS approach. Walk along
		// its north side to reach the approach on the east.
		target := quake.Vec3{x, stripY, z}
		if math.Abs(y-stripY) <= 1 {
			target[0] = eastEdge + 4
		}
		const source = "bunk1_raised_lift_approach"
		if keepAim {
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, source, 85)
		}
		return p.bunk1SupportedRouteMoveAtSpeed(s, cmd, target, source, false, 85)
	}
	return cmd, false
}

// The dead-end lip beside the main lift has no outgoing AAS reach.
// Step out of the disconnected strip to the neighboring supported floor.
func (p *Planner) bunk1SideHallRejoin(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || s.Teammate != nil || p.campaignDestination != "ware1" ||
		p.World.Goal != "reach_level_exit" || p.World.Navigation != "unreachable" || p.Nav == nil ||
		!p.World.Geometry.MovementComplete() || !s.OnGround || s.Health <= 0 ||
		p.elevator != nil || p.jump != nil || campaignConfirmedThreat(s) {
		return cmd, false
	}
	to := s.Self
	var nextArea int
	switch p.Nav.ExactAreaFor(s.Self) {
	case 3936:
		to[1] -= 16
		nextArea = 3938
	case 3689:
		// The east alcove shares the spawn corridor's floor. A short
		// northward step restores the route after combat backs into it.
		to[1] += 16
		nextArea = 3687
	default:
		return cmd, false
	}
	target, clear := p.cornerGroundStep(s, s.Self, to)
	if !clear || p.Nav.ExactAreaFor(target) != nextArea {
		return cmd, false
	}
	if _, reachable := p.campaignDependencyNavigator(s).Route(target, p.goalPoint); !reachable {
		return cmd, false
	}
	return p.bunk1SupportedRouteMove(s, cmd, target, "bunk1_side_hall_rejoin")
}

// The shelves east of the bridge have no outgoing AAS route to the exit.
// Their west edges overlook the floor leading to the return lift button.
func (p *Planner) bunk1EastShelfApproach(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if p.bunk1EastShelfRecovery(s) && p.Nav.ExactAreaFor(s.Self) == 3984 {
		// The lower shelf is disconnected from the AAS route at this
		// end. Follow its floor to the westward descent in area 3983.
		target := quake.Vec3{s.Self[0], 198, s.Self[2]}
		if p.Nav.ExactAreaFor(target) == 3983 {
			return p.bunk1SupportedRouteMoveAtSpeed(s, cmd, target, "bunk1_east_shelf_passage", false, 90)
		}
	}
	if !p.bunk1UpperEastShelf(s) || s.Self[0] <= -250 {
		return cmd, false
	}
	target := quake.Vec3{-255, max(88, min(144, s.Self[1])), s.Self[2]}
	return p.bunk1SupportedRouteMove(s, cmd, target, "bunk1_east_shelf_approach")
}

func (p *Planner) bunk1UpperEastShelf(s quake.Snapshot) bool {
	if !p.bunk1EastShelfRecovery(s) || math.Abs(s.Self[2]+39.875) > 2 {
		return false
	}
	area := p.Nav.ExactAreaFor(s.Self)
	return area == 3974 || area == 3976
}

func (p *Planner) bunk1EastShelfRecovery(s quake.Snapshot) bool {
	return bunk1ReturnEnabled() && s.Map == "bunk1" && s.Teammate == nil && p.campaignDestination == "ware1" &&
		p.World.Goal == "reach_level_exit" && p.World.Navigation == "unreachable" && p.Nav != nil &&
		p.World.Geometry.MovementComplete() && s.OnGround && s.Health > 0 && p.jump == nil &&
		p.campaignDependency == nil && !campaignConfirmedThreat(s)
}

func (p *Planner) planBunk1EastShelfWalkOff(s quake.Snapshot) {
	if !p.bunk1EastShelfRecovery(s) {
		return
	}
	landing := quake.Vec3{-300, s.Self[1], -168}
	switch p.Nav.ExactAreaFor(s.Self) {
	case 3974, 3976:
		if !p.bunk1UpperEastShelf(s) || s.Self[0] > -250 {
			return
		}
		// Descend onto the intermediate shelf before using its own exit.
		shelfY := max(88, min(144, s.Self[1]))
		step := quake.Vec3{-316, shelfY, -104}
		probe := *p
		probe.goalPoint = quake.Vec3{-320, shelfY, -103.875}
		if probe.planWalkOffRoute([]quake.Waypoint{
			{Position: s.Self, Kind: 7, ToArea: 3997},
			{Position: step, Kind: 7, ToArea: 3997},
		}) {
			p.jump = probe.jump
		}
		return
	case 3971:
		if s.Self[1] < 152 || s.Self[1] > 184 {
			return
		}
		landing[0] = -312
	case 3983:
	case 3997:
		if s.Self[1] < 88 || s.Self[1] > 168 {
			return
		}
		landing[0] = -376
	default:
		return
	}
	lower := s
	lower.Self = landing
	lower.Self[2] += .125
	area := p.Nav.ExactAreaFor(lower.Self)
	if area != 3979 && area != 3981 && area != 4006 {
		return
	}
	dependency := p.bunk1ReturnDependency(lower)
	if dependency == nil {
		return
	}
	probe := *p
	probe.goalPoint = dependency.Goal
	if probe.planWalkOffRoute([]quake.Waypoint{
		{Position: s.Self, Kind: 7, ToArea: area},
		{Position: landing, Kind: 7, ToArea: area},
	}) {
		p.jump = probe.jump
	}
}

var (
	bunk1NorthLiftLanding   = quake.Vec3{-1376, 2399, -103.875}
	bunk1NorthBridgeLanding = quake.Vec3{-1566, 2304, 86.125}
)

func (p *Planner) planBunk1NorthLiftDescent(s quake.Snapshot) {
	g, route := p.World.Geometry, p.World.Route
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "bunk1" || p.campaignDestination != "ware1" || p.World.Goal != "reach_level_exit" ||
		!s.OnGround || s.Health <= 0 || p.Nav == nil || !g.MovementComplete() ||
		p.jump != nil || p.elevator != nil || math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1]) > 25 ||
		len(route) < 3 || route[0].Kind != 7 {
		return
	}
	landing, exit, speed := bunk1NorthLiftLanding, bunk1NorthLiftLanding, 42.0
	switch {
	case route[0].ToArea == 259 && route[2].Model == 45 && x >= -1350 && x <= -1315 &&
		y >= 2388 && y <= 2415 && math.Abs(z+7.875) <= 2:
		// The opening south of the AAS waypoint clears the lift shaft.
	case route[0].ToArea == 264 && p.goalPoint == bunk1PoolButtonStand &&
		x >= -1655 && x <= -1628 && math.Abs(y-2304) <= 12 && math.Abs(z-408.125) <= 2:
		// The upper wall overlaps the AAS landing column. Land on the
		// ramp west of it, then use the low exit toward the pool button.
		landing, exit, speed = bunk1NorthBridgeLanding, quake.Vec3{-1530, 2304, 88.125}, 65
		from, to := landing, exit
		from[2] += 2
		to[2] += 2
		egress := g.TracePlayerWithEntities(from, to, false, s.Movers, s.CollisionBodies)
		if !egress.Valid || egress.StartSolid || egress.Fraction < 1 || g.LaserMoveHazard(from, to) {
			return
		}
	default:
		return
	}
	above := quake.Vec3{landing[0], landing[1], z}
	duck := s.Ducked
	entry := g.TracePlayerWithEntities(s.Self, above, duck, s.Movers, s.CollisionBodies)
	if !duck && entry.StartSolid {
		duck = true
		entry = g.TracePlayerWithEntities(s.Self, above, duck, s.Movers, s.CollisionBodies)
	}
	if !entry.Valid || entry.StartSolid || entry.Fraction < 1 || g.LaserMoveHazard(s.Self, above) {
		return
	}
	for _, offset := range [][2]float64{{0, 0}, {-6, -6}, {-6, 6}, {6, -6}, {6, 6}} {
		from := quake.Vec3{above[0] + offset[0], above[1] + offset[1], z}
		end := quake.Vec3{from[0], from[1], landing[2] - 8}
		floor := g.TracePlayerWithEntities(from, end, duck, s.Movers, s.CollisionBodies)
		if !floor.Valid || floor.StartSolid || floor.Fraction == 1 || floor.Normal[2] < .7 ||
			math.Abs(floor.End[2]-landing[2]) > 2 || g.PlayerTouchesHazard(floor.End) || g.LaserMoveHazard(from, floor.End) {
			return
		}
	}
	damage := estimatedDropDamage(z-landing[2], s.SelfVelocity[2], s.Gravity)
	// On the mandatory bridge descent the verified landing and walkable
	// low exit above are the only way forward. Preserve the usual 25 HP
	// reserve even when the conservative estimate exceeds a third of HP.
	bridgeDrop := landing == bunk1NorthBridgeLanding && damage <= 17 && int(s.Health)-damage >= 25
	if _, ok := p.Nav.Route(exit, p.goalPoint); !ok || (!affordableDrop(s.Health, damage) && !bridgeDrop) {
		return
	}
	p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, speed: speed, phase: 2, drop: true, duck: duck, expectedDamage: damage}
}

func (p *Planner) bunk1NorthLiftCombatDescent(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if s.Map != "bunk1" || p.campaignDestination != "ware1" || s.Health <= 0 {
		return cmd, false
	}
	if p.jump == nil {
		p.planBunk1NorthLiftDescent(s)
	}
	if p.jump == nil || !p.jump.drop || p.jump.landing != bunk1NorthLiftLanding && p.jump.landing != bunk1NorthBridgeLanding {
		return cmd, false
	}
	decision := p.World.Command
	move, ok := p.jumpCommand(quake.UserCmd{Msec: cmd.Msec})
	if !ok {
		p.World.Command = decision
		return cmd, false
	}
	decision.MoveSource = p.World.Command.MoveSource
	decision.MoveLimitReason = p.World.Command.LimitReason
	decision.Skill = p.World.Command.Skill
	p.World.Command = decision
	return copyRouteMovement(cmd, move, s), true
}

func (p *Planner) bunk1MainLiftButtonCombatMove(s quake.Snapshot, cmd quake.UserCmd, button quake.Vec3) (quake.UserCmd, bool) {
	target := button
	if len(p.World.Route) > 0 {
		w := p.World.Route[0]
		if w.Kind != 2 || math.Abs(w.Position[2]-s.Self[2]) > 6 {
			return cmd, false
		}
		target = w.Position
	} else if quake.Horizontal(s.Self, button) > 200 {
		return cmd, false
	}
	if math.Abs(target[2]-s.Self[2]) > 6 {
		return cmd, false
	}
	if !bunk1MoveMaintainsEnemyDistance(s, target) {
		return cmd, false
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "bunk1_main_lift_combat_button", 220)
}

func bunk1MoveMaintainsEnemyDistance(s quake.Snapshot, target quake.Vec3) bool {
	dx, dy := target[0]-s.Self[0], target[1]-s.Self[1]
	distance := math.Hypot(dx, dy)
	if distance < 1 {
		return false
	}
	lookahead := min(48, distance) / distance
	next := quake.Vec3{s.Self[0] + dx*lookahead, s.Self[1] + dy*lookahead, s.Self[2]}
	for _, enemy := range s.Enemies {
		if enemy.ClearShot == nil || !*enemy.ClearShot {
			continue
		}
		// Retreating toward the button can create distance even with soldiers
		// on this floor. Leave movement to U1 when an enemy is ahead instead.
		before := quake.Distance(s.Self, enemy.Origin)
		if before <= 450 && quake.Distance(next, enemy.Origin) < before-4 {
			return false
		}
	}
	return true
}

func (p *Planner) bunk1LoweredLiftOnRoute(s quake.Snapshot) bool {
	for _, w := range p.World.Route {
		if w.Kind == 2 && math.Abs(w.Position[2]-s.Self[2]) <= 18 {
			continue
		}
		if w.Model == 100 && w.ElevatorPhase == "board" && quake.Horizontal(s.Self, w.Position) <= 275 {
			for _, lift := range s.Movers {
				if lift.Model == w.Model {
					return lift.Origin[2] <= -float64(w.Rise)+16
				}
			}
		}
		break
	}
	return false
}

func (p *Planner) bunk1MainLiftCombatRide(s quake.Snapshot, cmd quake.UserCmd, board quake.Waypoint) (quake.UserCmd, bool) {
	route := p.elevatorCommand(quake.UserCmd{Msec: cmd.Msec}, board)
	if p.World.Elevator == "invalid_route" {
		return cmd, false
	}
	cmd = copyRouteMovement(cmd, route, s)
	p.World.Command.MoveSource = "bunk1_main_lift_combat_ride"
	p.World.Command.MoveLimitReason = p.World.Elevator
	p.World.Command.Skill = "elevator"
	return cmd, true
}

func (p *Planner) bunk1MainLiftDropPlanned() bool {
	j := p.jump
	return j.drop && math.Abs(j.from[2]-24.125) < 8 && j.landing[2] < -160 &&
		j.landing[0] > -570 && j.landing[0] < -450 && j.landing[1] > 160 && j.landing[1] < 430
}

func (p *Planner) bunk1MainLiftCombatDescent(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	decision := p.World.Command
	j := p.jump
	route, _ := p.jumpCommand(quake.UserCmd{Msec: cmd.Msec})
	reason := p.World.Command.LimitReason
	p.World.Command = decision
	p.World.Command.MoveSource = "bunk1_main_lift_combat_descent"
	p.World.Command.MoveLimitReason = reason
	p.World.Command.Skill = "walk_off"
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	if route.Forward != 0 || route.Side != 0 {
		dx, dy := j.landing[0]-s.Self[0], j.landing[1]-s.Self[1]
		cmd = worldMove(cmd, s, dx, dy, min(j.speed, math.Hypot(dx, dy)*10), true)
	}
	return cmd, true
}

func (p *Planner) bunk1ReturnDependency(s quake.Snapshot) *CampaignDependency {
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || p.campaignDestination != "ware1" ||
		p.Nav == nil || !s.OnGround || math.Abs(s.Self[2]-bunk1ReturnDock[2]) > 8 || s.Frame < p.campaignDependencyRetry {
		return nil
	}
	return p.bunk1ButtonDependency(s, 112, quake.Mover{Model: 112})
}

func (p *Planner) bunk1MainLiftLanding(s quake.Snapshot, ride *elevatorRide, model quake.BSPModel, lift quake.Mover) bool {
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || p.campaignDestination != "ware1" || ride.model != 100 || !s.OnGround ||
		math.Abs(lift.Origin[2]-model.Origin[2]) > 8 || math.Abs(s.Self[2]-ride.exit[2]) > 8 ||
		quake.Horizontal(s.Self, ride.exit) > 128 || !elevatorHullClear(s.Self, model, lift.Origin) {
		return false
	}
	drop, ok := p.World.Geometry.GroundDrop(s.Self, 3)
	return ok && drop <= 3
}

func (p *Planner) startBunk1BridgeDependency(s quake.Snapshot) {
	for _, mover := range s.Movers {
		if mover.Model != 99 || mover.Origin != (quake.Vec3{}) {
			continue
		}
		if d := p.bunk1ButtonDependency(s, 99, mover); d != nil {
			d.ProbeFrom, d.ProbeTo = d.Goal, d.Goal
			p.campaignDependency = d
			p.routeKnown = false
		}
		return
	}
}

func (p *Planner) bunk1BridgeEntryRoute(s quake.Snapshot) ([]quake.Waypoint, bool) {
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || p.campaignDestination != "ware1" ||
		p.Nav == nil || p.campaignDependency != nil || s.Self[2] < 180 || s.Self[0] < -1030 || s.Self[0] > -145 || s.Self[1] > 55 ||
		!p.bunk1BridgeOpen(s) {
		return nil, false
	}
	route, ok := p.Nav.Route(s.Self, quake.Vec3{-512, 96, 24.125})
	if ok && len(route) >= 2 && route[len(route)-2].Kind == 7 && route[len(route)-1].ToArea == 3907 {
		// Line up on the upper edge first. A diagonal approach can step
		// over it before reaching the supported landing below.
		route[len(route)-2].Position = quake.Vec3{-512, 20, 240.125}
		route[len(route)-1].Position = quake.Vec3{-512, 42, 24.125}
	}
	return route, ok
}

func (p *Planner) bunk1SafeBridgeDetour(s quake.Snapshot, goal quake.Vec3, route []quake.Waypoint) ([]quake.Waypoint, bool) {
	if len(route) < 2 || route[len(route)-1].ToArea != 3907 || route[len(route)-2].Kind != 7 {
		return nil, false
	}
	height := route[len(route)-2].Position[2] - route[len(route)-1].Position[2]
	damage := estimatedDropDamage(height, 0, s.Gravity)
	if affordableDrop(s.Health, damage) ||
		os.Getenv("Q2_BUNK1_BRIDGE_LOW_DROP") == "1" && damage <= 8 && int(s.Health)-damage >= 13 {
		return nil, false
	}
	return bunk1RouteWithoutUnaffordableDrops(p.campaignDependencyNavigator(s), s, goal)
}

func (p *Planner) bunk1UpperGalleryDetour(s quake.Snapshot, goal quake.Vec3) ([]quake.Waypoint, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "bunk1" || !p.campaignActive(s) || !bunk1ReturnEnabled() ||
		p.campaignDestination != "ware1" || p.World.Goal != "reach_level_exit" ||
		p.campaignDependency != nil || p.Nav == nil || p.World.Geometry == nil {
		return nil, false
	}
	upperGallery := x >= -800 && x <= -184 && y >= -166 && y <= 55 && z >= 224 && z <= 246
	lowerApproach := x >= -1024 && x <= -432 && y >= -340 && y <= 275 &&
		(math.Abs(z-152.125) < 3 || z >= 20 && z <= 35) && p.bunk1BridgeOpen(s)
	if !upperGallery && !lowerApproach {
		return nil, false
	}
	// Both leaves are controlled by a trigger on the far side. Exclude
	// them when planning from the west gallery until an opening is seen.
	blockers := []quake.Mover{{Model: 103}, {Model: 136}}
	for _, mover := range s.Movers {
		if (mover.Model == 103 || mover.Model == 136) && mover.Origin != (quake.Vec3{}) {
			return nil, false
		}
	}
	if lowerApproach {
		// Once the lower approach is open, keep the same detour after the
		// staged descent. Boarding lift 100 here returns to the closed gallery.
		blockers = append(blockers, quake.Mover{Model: 100})
	}
	return bunk1RouteWithoutUnaffordableDrops(p.campaignNavigatorAvoiding(blockers, 0), s, goal)
}

func (p *Planner) planBunk1SouthShelfJump(s quake.Snapshot) bool {
	r := p.World.Route
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "bunk1" || !bunk1ReturnEnabled() || s.Teammate != nil || p.campaignDestination != "ware1" ||
		p.World.Geometry == nil || p.jump != nil || len(r) < 2 || r[0].Kind != 7 || r[1].ToArea != 3959 ||
		x < -772 || x > -732 || y < -165 || y > -137 || math.Abs(z-240.125) > 2 || campaignConfirmedThreat(s) {
		return false
	}
	// Walking off at this AAS reach lands on the distant lower floor.
	// Jump to the intermediate shelf and check the full landing support.
	shelf := quake.Vec3{-752, -265, 152}
	return p.planJumpAlongRouteWithDrop(16, 96, []quake.Waypoint{{Position: shelf}}, p.goalPoint, 24, 40)
}

func (p *Planner) planBunk1UpperKitReturn(s quake.Snapshot) bool {
	route := p.World.Route
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "bunk1" || !bunk1ReturnEnabled() || s.Teammate != nil || p.campaignDestination != "ware1" ||
		p.World.Geometry == nil || p.jump != nil || len(route) < 2 || route[0].Kind != 7 || route[1].ToArea != 3946 ||
		x < -670 || x > -615 || y < -290 || y > -238 || math.Abs(z-216.125) > 2 {
		return false
	}
	height := route[0].Position[2] - route[1].Position[2]
	if affordableDrop(s.Health, estimatedDropDamage(height, 0, s.Gravity)) {
		return false
	}
	// The shortest route off the health shelf ends in a long drop.
	// Jump back to the upper gallery with a verified landing instead.
	gallery := quake.Vec3{-655, -96, 232}
	if !p.planJumpAlongRouteWithDrop(32, 96, []quake.Waypoint{{Position: gallery}}, p.goalPoint, 14, 28) {
		return false
	}
	// The run-up is shorter than the ordinary takeoff tolerance. Require
	// the bot to return to the edge after backing up before it jumps.
	p.jump.takeoffRadius = 4
	p.jump.preciseTakeoff = true
	p.jump.retreatSpeed = 80
	p.jump.steerVelocity = true
	return true
}

func bunk1RouteWithoutUnaffordableDrops(n *quake.Navigator, s quake.Snapshot, goal quake.Vec3) ([]quake.Waypoint, bool) {
	nav := *n
	edges := nav.Edges
	nav.Edges = make([][]quake.Edge, len(edges))
	for from, list := range edges {
		for _, edge := range list {
			if edge.Kind == 7 {
				height := max(edge.Start[2]-edge.End[2], nav.Areas[from].Min[2]-nav.Areas[edge.To].Min[2])
				if damage := estimatedDropDamage(max(0, height), 0, s.Gravity); !affordableDrop(s.Health, damage) {
					continue
				}
			}
			nav.Edges[from] = append(nav.Edges[from], edge)
		}
	}
	return nav.Route(s.Self, goal)
}

func (p *Planner) bunk1UpperBridgeHealth(s quake.Snapshot) (quake.Vec3, bool) {
	if !p.Campaign || !bunk1ReturnEnabled() || s.Map != "bunk1" || p.campaignDestination != "ware1" ||
		s.Teammate != nil || s.Health <= 0 || s.Health >= 21 || !s.OnGround ||
		p.Nav == nil || !p.World.Geometry.MovementComplete() ||
		quake.Distance(s.Self, quake.Vec3{-512, 20, 240.125}) > 96 {
		return quake.Vec3{}, false
	}
	for _, item := range s.Pickups {
		if item.Class != "item_health" || item.HealthAmount < 10 || item.Origin[2] < 180 ||
			quake.Horizontal(s.Self, item.Origin) > 384 || !p.healthAllowed(item.Origin, s.Frame) {
			continue
		}
		at := healthStand(item.Origin)
		route, ok := p.campaignDependencyNavigator(s).Route(s.Self, at)
		if ok && routeLength(s.Self, route, at) <= 800 && p.World.Geometry.PlayerMoveClear(at, at) {
			return at, true
		}
	}
	return quake.Vec3{}, false
}

// Align with the AAS jump's takeoff strip before trying to reach the kit
// across the gap. Its landing is out of range from the east lip.
func (p *Planner) bunk1UpperKitJump(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	kit := quake.Vec3{-632, -288, 216.125}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || p.campaignDestination != "ware1" ||
		s.Teammate != nil || p.World.Goal != "recover_health" || p.goalPoint != kit ||
		!s.OnGround || s.Health <= 0 || p.jump != nil || p.elevator != nil || p.button != nil ||
		p.Nav == nil || !p.World.Geometry.HasCollision() ||
		x < -670 || x > -460 || y < -156 || y > -104 || math.Abs(z-240.125) > 2 {
		return cmd, false
	}
	takeoff := quake.Vec3{-632, -138, 240.125}
	if quake.Horizontal(s.Self, takeoff) > 8 {
		return p.bunk1SupportedRouteMoveAtSpeed(s, cmd, takeoff, "bunk1_upper_kit_align", false, 120)
	}
	probe := *p
	probe.World.Goal = "reach_level_exit"
	if !probe.planJumpAlongRoute(16, []quake.Waypoint{{Position: kit}}, kit, 14, 28) {
		return cmd, false
	}
	p.jump = probe.jump
	p.jump.retreatSpeed = 80
	p.jump.preciseTakeoff = true
	return p.jumpCommand(cmd)
}

// The narrow lip above the bridge has an AAS area with no outgoing path.
// Step back onto the connected strip before following the walk-off reach.
func (p *Planner) bunk1BridgeLipRejoin(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || s.Teammate != nil || p.campaignDestination != "ware1" ||
		p.bunk1LavaBridgeCrossed || p.campaignDependency != nil || p.jump != nil || p.elevator != nil ||
		(p.World.Goal != "recover_health" && p.World.Goal != "reach_level_exit") ||
		!s.OnGround || s.Health <= 0 || p.Nav == nil || !p.World.Geometry.MovementComplete() ||
		math.Abs(s.Self[2]-240.125) > 2 || !p.bunk1BridgeOpen(s) {
		return cmd, false
	}
	rejoin := s
	switch p.Nav.ExactAreaFor(s.Self) {
	case 3917:
		if p.World.Navigation != "unreachable" {
			return cmd, false
		}
		rejoin.Self[1] = 20
	case 3926:
		if p.World.Navigation != "unreachable" && (p.World.Navigation != "direct_clear" || p.World.Goal != "recover_health") {
			return cmd, false
		}
		rejoin.Self[1] = -138
	default:
		return cmd, false
	}
	if _, ok := p.bunk1BridgeEntryRoute(rejoin); !ok {
		return cmd, false
	}
	decision := p.World.Command
	move, _ := p.bunk1SupportedRouteMoveAtSpeed(s, cmd, rejoin.Self, "bunk1_bridge_lip_rejoin", false, 70)
	if move.Forward == 0 && move.Side == 0 {
		p.World.Command = decision
		return cmd, false
	}
	p.routeKnown = false
	if p.healthActive {
		p.abandonHealthGoal(s, p.healthTarget)
	}
	return move, true
}

func bunk1ObservedHatch(s quake.Snapshot) (quake.Mover, bool) {
	for _, mover := range s.Movers {
		if mover.Model == 27 && mover.SolidKnown && mover.Solid != 0 {
			return mover, true
		}
	}
	return quake.Mover{}, false
}

func (p *Planner) bunk1RouteAroundClosedHatch(s quake.Snapshot, goal quake.Vec3, route []quake.Waypoint, base *quake.Navigator) ([]quake.Waypoint, bool) {
	g := p.World.Geometry
	if s.Map != "bunk1" || !p.campaignActive(s) || p.campaignDestination != "ware1" ||
		base == nil || !g.MovementComplete() {
		return nil, false
	}
	hatch, observed := bunk1ObservedHatch(s)
	if !observed {
		return nil, false
	}
	for _, step := range route {
		at := step.Position
		if step.Kind != 6 || math.Abs(at[0]+1728) > 60 || math.Abs(at[1]) > 28 || at[2] <= 24 {
			continue
		}
		if g.MoverHullClear(hatch, quake.Vec3{at[0], at[1], 24.125}, at) {
			continue
		}
		nav := *base
		nav.Edges = make([][]quake.Edge, len(base.Edges))
		for i, edges := range base.Edges {
			for _, edge := range edges {
				if edge.Kind != 6 || bunk1LadderHatchClear(g, hatch, nav.Areas[i].Min[2], edge) {
					nav.Edges[i] = append(nav.Edges[i], edge)
				}
			}
		}
		return nav.Route(s.Self, goal)
	}
	return nil, false
}

func (p *Planner) bunk1ClosedHatchRejoin(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "bunk1" || !p.campaignActive(s) || p.campaignDestination != "ware1" || s.Teammate != nil ||
		s.Health <= 0 || !p.World.Geometry.MovementComplete() || p.jump != nil || p.elevator != nil ||
		x < -1768 || x > -1704 || y < -10 || y > 24 || z < 22 || z > 108 {
		return cmd, false
	}
	climbing := len(p.World.Route) > 0 && p.World.Route[0].Kind == 6 && p.World.Route[0].ToArea == 4341
	if !climbing && (s.OnGround || z < 44 || math.Abs(s.SelfVelocity[2]) > 12) {
		return cmd, false
	}
	g := p.World.Geometry
	hatch, observed := bunk1ObservedHatch(s)
	if !observed || g.MoverHullClear(hatch, quake.Vec3{-1735, -5, 24.125}, quake.Vec3{-1735, -5, 312}) {
		return cmd, false
	}
	// Release the ladder by moving away from its south wall. The AAS may
	// already be following waypoints on the floor while we are still attached.
	probe := quake.Vec3{x, y + 8, z}
	path := g.TracePlayerWithEntities(s.Self, probe, false, s.Movers, s.CollisionBodies)
	floor := g.TracePlayerWithEntities(probe, quake.Vec3{x, y + 8, z - 104}, false, s.Movers, s.CollisionBodies)
	if !path.Valid || path.StartSolid || path.Fraction < 1 || !floor.Valid || floor.StartSolid ||
		floor.Fraction == 1 || floor.Normal[2] < .7 || g.PlayerTouchesHazard(floor.End) {
		return cmd, false
	}
	if p.healthActive && climbing {
		p.abandonHealthGoal(s, p.healthTarget)
	}
	p.routeKnown = false
	move := worldMove(cmd, s, 0, 1, 150, false)
	move.Up = 0
	p.World.Command.MoveSource = "bunk1_closed_hatch_rejoin"
	return move, true
}

func (p *Planner) bunk1BridgeHealthDropRoute(s quake.Snapshot, route []quake.Waypoint) bool {
	return os.Getenv("Q2_BUNK1_BRIDGE_HEALTH_DROP") == "1" && bunk1ReturnEnabled() &&
		s.Map == "bunk1" && s.Teammate == nil && p.campaignDestination == "ware1" &&
		p.World.Goal == "recover_health" && p.campaignDependency == nil &&
		len(route) >= 2 && route[len(route)-2].Position == (quake.Vec3{-512, 20, 240.125}) &&
		route[len(route)-1].Position == (quake.Vec3{-512, 42, 24.125})
}

// Earlier campaign overlays use this entry point for health-route descents.
func (p *Planner) bunk1BridgeHealthDropAndFire(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	return p.bunk1BridgeDropAndFire(s, cmd)
}

// Keep the combat command's aim and attack while following the checked
// bridge descent. A close threat prevents starting the drop.
func (p *Planner) bunk1BridgeDropAndFire(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	healthDrop := os.Getenv("Q2_BUNK1_BRIDGE_HEALTH_DROP") == "1"
	exitDrop := os.Getenv("Q2_BUNK1_BRIDGE_EXIT_DROP") == "1" && p.World.Goal == "reach_level_exit"
	if (!healthDrop && !exitDrop) || s.Map != "bunk1" || s.Teammate != nil {
		return cmd, false
	}
	decision := p.World.Command
	landing := quake.Vec3{-512, 42, 24.125}
	source := "bunk1_bridge_health_drop"
	if exitDrop {
		source = "bunk1_bridge_exit_drop"
	}
	if p.jump == nil {
		if bunk1CombatFirstFighting(s) {
			return cmd, false
		}
		if exitDrop {
			damage := estimatedDropDamage(s.Self[2]-landing[2], s.SelfVelocity[2], s.Gravity)
			if !p.affordableBunk1BridgeDrop(s, p.World.Route, landing, damage) {
				return cmd, false
			}
		} else {
			if !p.bunk1BridgeHealthDropRoute(s, p.World.Route) {
				return cmd, false
			}
			input := quake.UserCmd{Msec: cmd.Msec}
			if move, ok := p.bunk1BridgeEntryCommand(s, input); ok {
				if move.Forward == 0 && move.Side == 0 {
					p.World.Command = decision
					return cmd, false
				}
				decision.MoveSource = "bunk1_bridge_health_approach"
				p.World.Command = decision
				return copyRouteMovement(cmd, move, s), true
			}
		}
		if !p.planWalkOff() {
			return cmd, false
		}
		if quake.Distance(p.jump.landing, landing) > 2 {
			p.jump = nil
			return cmd, false
		}
	}
	if j := p.jump; !j.drop || math.Abs(j.from[2]-240.125) > 2 ||
		quake.Distance(j.landing, landing) > 2 {
		return cmd, false
	}
	move, _ := p.jumpCommand(quake.UserCmd{Msec: cmd.Msec})
	decision.MoveSource = source
	decision.MoveLimitReason = p.World.Command.LimitReason
	decision.Skill = p.World.Command.Skill
	p.World.Command = decision
	return copyRouteMovement(cmd, move, s), true
}

// Permit the verified descent from the upper bridge lip on a quiet route.
func (p *Planner) affordableBunk1BridgeDrop(s quake.Snapshot, route []quake.Waypoint, landing quake.Vec3, damage int) bool {
	if os.Getenv("Q2_BUNK1_BRIDGE_LOW_DROP") != "1" || !bunk1ReturnEnabled() ||
		s.Map != "bunk1" || s.Teammate != nil || p.campaignDestination != "ware1" ||
		(p.World.Goal != "reach_level_exit" && !p.bunk1BridgeHealthDropRoute(s, route)) || p.campaignDependency != nil ||
		damage < 0 || damage > 8 || int(s.Health)-damage < 13 || math.Abs(s.Self[2]-240.125) > 2 ||
		len(route) < 2 || route[0].Position != (quake.Vec3{-512, 20, 240.125}) ||
		route[1].Position != (quake.Vec3{-512, 42, 24.125}) ||
		route[1].ToArea != 3907 || quake.Distance(landing, route[1].Position) > 2 ||
		quake.Horizontal(s.Self, route[0].Position) > 8 || !p.bunk1BridgeOpen(s) {
		return false
	}
	for _, enemy := range s.Enemies {
		if quake.Distance(landing, enemy.Origin) < 180 ||
			enemy.ClearShot != nil && *enemy.ClearShot && quake.Distance(s.Self, enemy.Origin) < campaignCombatRadius(s) {
			return false
		}
	}
	return true
}

// Keep the checked approach in control when only distant gallery
// soldiers can be seen. Preserve the combat policy's aim and attack.
func (p *Planner) bunk1BridgeUpperApproachAndFire(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if os.Getenv("Q2_BUNK1_BRIDGE_UPPER_APPROACH") != "1" || s.Teammate != nil ||
		p.World.Goal != "reach_level_exit" || p.campaignDestination != "ware1" || p.World.Geometry == nil ||
		p.elevator != nil || p.button != nil || p.campaignDependency != nil {
		return cmd, false
	}
	for _, enemy := range s.Enemies {
		if enemy.ClearShot == nil || !*enemy.ClearShot {
			continue
		}
		if quake.Distance(s.Self, enemy.Origin) < 400 ||
			(enemy.Class != "monster_soldier" && enemy.Class != "monster_soldier_ss" && enemy.Class != "monster_soldier_light") {
			return cmd, false
		}
	}
	decision := p.World.Command
	move, ok := p.bunk1BridgeEntryCommand(s, quake.UserCmd{Msec: cmd.Msec})
	if !ok || (move.Forward == 0 && move.Side == 0) {
		p.World.Command = decision
		return cmd, false
	}
	decision.MoveSource = "bunk1_bridge_upper_approach"
	p.World.Command = decision
	return copyRouteMovement(cmd, move, s), true
}

func (p *Planner) bunk1BridgeEntryCommand(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	route := p.World.Route
	ledge := quake.Vec3{-512, 20, 240.125}
	eastEnd := -330.0
	if os.Getenv("Q2_BUNK1_BRIDGE_UPPER_APPROACH") == "1" {
		eastEnd = -206
	}
	if s.Map != "bunk1" || !bunk1ReturnEnabled() || p.jump != nil || len(route) < 2 || route[len(route)-2].Position != ledge ||
		!s.OnGround || s.Self[0] < -520 || s.Self[0] > eastEnd || s.Self[1] < -18 || s.Self[1] > 28 ||
		math.Abs(s.Self[2]-ledge[2]) > 9 || quake.Horizontal(s.Self, ledge) <= 8 {
		return cmd, false
	}
	target := ledge
	if s.Self[1] < 17 || s.Self[1] > 24 {
		target[0] = s.Self[0]
	}
	dx, dy := target[0]-s.Self[0], target[1]-s.Self[1]
	move := worldMove(cmd, s, dx, dy, min(100, 8*math.Hypot(dx, dy)), false)
	move.Up = 0
	step := predictCombatGroundStep(s, move)
	g := p.World.Geometry
	if step != nil {
		to := quake.Vec3{s.Self[0] + step.Displacement[0], s.Self[1] + step.Displacement[1], s.Self[2]}
		trace := g.TracePlayerWithEntities(s.Self, to, false, s.Movers, s.CollisionBodies)
		if trace.Valid && !trace.StartSolid && trace.Fraction == 1 &&
			g.GroundMoveHazardStep(p.Nav, s.Self, step.Displacement[0], step.Displacement[1], quake.Horizontal(s.Self, to)) == "" {
			p.World.Command = CommandDecision{MoveSource: "route", AimSource: "route", LimitReason: "bunk1_bridge_ledge_approach"}
			return move, true
		}
	}
	if eastEnd == -206 && s.Self[1] < 17 && s.Self[2] < ledge[2]-4 {
		// Check the stair with the full step-slide hull instead of an
		// equal-height sweep into the riser.
		return p.bunk1SupportedRouteMoveAtSpeed(s, cmd, target, "bunk1_bridge_ledge_stair", false, 70)
	}
	// The horizontal trace can hit the edge of an authored stair.
	// Use a checked ground step to the local walking reach in that case.
	w := route[0]
	if w.Kind == 2 && quake.Horizontal(s.Self, w.Position) <= 48 && math.Abs(w.Position[2]-s.Self[2]) <= 18 {
		return p.bunk1SupportedRouteMoveAtSpeed(s, cmd, w.Position, "bunk1_bridge_ledge_step", false, 100)
	}
	p.World.Command = CommandDecision{MoveSource: "none", AimSource: "none", LimitReason: "bunk1_bridge_ledge_blocked"}
	return cmd, true
}

func (p *Planner) onBunk1BridgeDeck(s quake.Snapshot) bool {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	return bunk1ReturnEnabled() && s.Map == "bunk1" && p.campaignDestination == "ware1" &&
		s.OnGround && x >= -550 && x <= -475 && y >= 25 && y < 444 && z >= 12 && z <= 34 &&
		p.bunk1BridgeOpen(s)
}

// A lift call from the pit is obsolete once the player has found footing
// on the open bridge. Require a supported step toward the far end.
func (p *Planner) bunk1PitLiftSuperseded(s quake.Snapshot, d *CampaignDependency) bool {
	if d == nil || d.Parent != nil || (d.DoorModel != 100 && d.DoorModel != 112) ||
		d.ButtonMoved || d.Goal[2] >= -140 || p.elevator != nil || p.jump != nil ||
		!p.World.Geometry.MovementComplete() || !p.onBunk1BridgeDeck(s) {
		return false
	}
	_, supported := p.bunk1SupportedRouteStep(s.Self, quake.Vec3{0, 110, -80}, p.campaignDoorMovers(s), s.CollisionBodies)
	return supported
}

func (p *Planner) bunk1BridgeTraverse(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if p.World.Goal != "reach_level_exit" || p.jump != nil || !p.onBunk1BridgeDeck(s) {
		return cmd, false
	}
	target := quake.Vec3{-512, 447, 24.125}
	if d := p.campaignDependency; d != nil {
		if d.DoorModel != 93 || d.State != "activation_route_unavailable" ||
			p.World.Navigation != "unreachable" || campaignConfirmedThreat(s) || p.Nav == nil {
			return cmd, false
		}
		// The panel remains the goal. The open bridge lets the bot
		// get to the far bank, where its route to the panel resumes.
		target[1] = 450
		if _, ok := p.campaignDependencyNavigator(s).Route(target, d.Goal); !ok {
			return cmd, false
		}
	}
	return p.bunk1SupportedRouteMove(s, cmd, target, "bunk1_bridge_cross")
}

// Combat can push the player onto the lower strips beside the bridge.
// Rejoin the deck or the far doorway using supported steps.
func (p *Planner) bunk1BridgeEdgeRejoin(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	eastLip := x >= -488 && x <= -438 && y >= 408 && y <= 449
	westStrip := x >= -593 && x <= -534 && y >= 300 && y <= 449
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || p.campaignDestination != "ware1" ||
		p.World.Goal != "reach_level_exit" || p.World.Navigation != "unreachable" ||
		!s.OnGround || s.Health <= 0 || p.jump != nil || p.elevator != nil || p.Nav == nil ||
		!p.World.Geometry.MovementComplete() || (!westStrip && !eastLip) ||
		z < 14 || z > 26 || !p.bunk1BridgeOpen(s) || (!keepAim && campaignConfirmedThreat(s)) {
		return cmd, false
	}
	if eastLip {
		landing := quake.Vec3{-480, 450, 24.125}
		if _, ok := p.campaignDependencyNavigator(s).Route(landing, p.goalPoint); !ok {
			return cmd, false
		}
		target := landing
		if x > -474 {
			target[1], target[2] = y, z
		}
		const source = "bunk1_bridge_east_lip_rejoin"
		if keepAim {
			return p.bunk1SupportedCombatMove(s, cmd, target, source)
		}
		return p.bunk1SupportedRouteMove(s, cmd, target, source)
	}
	landing := quake.Vec3{-540, 450, 24.125}
	if _, ok := p.campaignDependencyNavigator(s).Route(landing, p.goalPoint); !ok {
		return cmd, false
	}
	if y < 417 {
		if x >= -550 {
			return cmd, false
		}
		target := quake.Vec3{-512, y, z}
		const source = "bunk1_bridge_deck_rejoin"
		if keepAim {
			return p.bunk1SupportedCombatMove(s, cmd, target, source)
		}
		return p.bunk1SupportedRouteMove(s, cmd, target, source)
	}
	if keepAim {
		return cmd, false
	}
	target := landing
	if math.Abs(x-landing[0]) > 4 {
		target[1], target[2] = y, z
	}
	return p.bunk1SupportedRouteMove(s, cmd, target, "bunk1_bridge_far_edge_rejoin")
}

func (p *Planner) bunk1BridgeCombatMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if move, ok := p.bunk1BridgeCloseMeleeRetreat(s, cmd); ok {
		return move, true
	}
	if move, ok := p.bunk1BridgeRearCombatMove(s, cmd); ok {
		return move, true
	}
	if move, ok := p.bunk1BridgeEdgeRejoin(s, cmd, true); ok {
		return move, true
	}
	extendedRetreat := os.Getenv("Q2_BUNK1_BRIDGE_MELEE_RETREAT") == "1"
	minY, rearLimit := 30.0, 96.0
	if extendedRetreat {
		minY, rearLimit = -112, -106
	}
	if os.Getenv("Q2_BUNK1_BRIDGE_MELEE") != "1" || !bunk1ReturnEnabled() || s.Map != "bunk1" ||
		p.campaignDestination != "ware1" || p.World.Goal != "reach_level_exit" || p.World.Geometry == nil ||
		p.jump != nil || p.elevator != nil || p.campaignDependency != nil || !s.OnGround ||
		s.Self[0] < -555 || s.Self[0] > -470 || s.Self[1] < minY || s.Self[1] > 568 ||
		s.Self[2] < 12 || s.Self[2] > 34 {
		return cmd, false
	}
	if !p.bunk1BridgeOpen(s) {
		return cmd, false
	}
	meleeY := math.Inf(1)
	for _, enemy := range s.Enemies {
		if enemy.ClearShot == nil || !*enemy.ClearShot || math.Abs(enemy.Origin[2]-s.Self[2]) >= 40 ||
			quake.Horizontal(s.Self, enemy.Origin) > 235 {
			continue
		}
		if enemy.Origin[1] <= s.Self[1] {
			rearLimit = max(rearLimit, enemy.Origin[1]+155)
		} else if enemy.Class == "monster_berserk" {
			meleeY = min(meleeY, enemy.Origin[1])
		}
	}
	if math.IsInf(meleeY, 1) {
		if s.Self[1] < 30 {
			return cmd, false
		}
		target := quake.Vec3{-512, 447, 24.125}
		if s.Self[1] >= 432 {
			// Follow the local walking reach through the doorway before
			// letting combat strafe freely on the wider floor.
			if len(p.World.Route) == 0 {
				return cmd, false
			}
			waypoint := p.World.Route[0]
			at := waypoint.Position
			if waypoint.Kind != 2 || math.Abs(at[2]-s.Self[2]) > 12 ||
				at[0] < -563 || at[0] > -469 || at[1] < s.Self[1]-8 || at[1] > 586 {
				return cmd, false
			}
			target = at
		}
		return p.bunk1SupportedCombatMove(s, cmd, target, "bunk1_bridge_combat_cross")
	}
	// Use the bridge's supported length to create room for the slow Blaster fight.
	// Recenter first so a retreat from either edge stays on the deck.
	const source = "bunk1_bridge_melee_spacing"
	target := quake.Vec3{-512, min(s.Self[1], max(rearLimit, meleeY-190)), s.Self[2]}
	if math.Abs(s.Self[0]-target[0]) > 12 {
		target[1] = s.Self[1]
	}
	if quake.Horizontal(s.Self, target) <= 4 {
		cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
		p.World.Command.MoveSource = source
		return cmd, true
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, source, 240)
}

// Use the approach behind the bridge when stopping at the usual retreat
// limit would leave a Berserker in striking distance.
func (p *Planner) bunk1BridgeCloseMeleeRetreat(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if os.Getenv("Q2_BUNK1_BRIDGE_CLOSE_RETREAT") != "1" || !bunk1ReturnEnabled() ||
		s.Map != "bunk1" || s.Teammate != nil || p.campaignDestination != "ware1" ||
		(p.World.Goal != "reach_level_exit" && p.World.Goal != "recover_health") ||
		p.World.Geometry == nil || p.jump != nil || p.elevator != nil || p.campaignDependency != nil ||
		!s.OnGround || s.Health <= 0 || math.Abs(s.Self[2]-24.125) > 8 ||
		math.Abs(s.Self[0]+512) > 62 || s.Self[1] < -112 || s.Self[1] > 170 || !p.bunk1BridgeOpen(s) {
		return cmd, false
	}
	var melee *quake.Object
	nearest := 150.0
	laneRetreat := os.Getenv("Q2_BUNK1_BRIDGE_RETREAT_LANE") == "1" && s.Self[1] <= 96 &&
		(s.SelfVelocity[1] <= -80 || s.Self[1] <= -24)
	if laneRetreat {
		// Maintain an ongoing retreat until the bot has slowed on the
		// rear landing, even if the pursuer briefly falls behind.
		nearest = 240
	}
	for i := range s.Enemies {
		enemy := &s.Enemies[i]
		if enemy.Class != "monster_berserk" || enemy.ClearShot == nil || !*enemy.ClearShot ||
			math.Abs(enemy.Origin[2]-s.Self[2]) > 32 {
			continue
		}
		if distance := quake.Horizontal(s.Self, enemy.Origin); distance < nearest {
			nearest, melee = distance, enemy
		}
	}
	if melee == nil {
		return cmd, false
	}
	target := quake.Vec3{-512, -96, 24.125}
	if melee.Origin[1] <= s.Self[1] {
		target[1] = 220
	}
	source := "bunk1_bridge_close_melee_retreat"
	if laneRetreat {
		source = "bunk1_bridge_retreat_lane"
	}
	speed := 240.0
	if laneRetreat && melee.Origin[1] > s.Self[1] {
		if s.Self[1] <= -84 && math.Abs(s.Self[0]+512) <= 24 && nearest >= 130 &&
			math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1]) <= 110 {
			cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
			p.World.Command.MoveSource = source
			return cmd, true
		}
		speed = min(speed, max(65, quake.Horizontal(s.Self, target)*5))
	}
	if quake.Horizontal(s.Self, target) < 8 || !bunk1MoveMaintainsEnemyDistance(s, target) {
		return cmd, false
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, source, speed)
}

// Keep the fight on supported floor if a melee hit pushed us back off the
// bridge approach. Ordinary combat strafing can enter either side pit here.
func (p *Planner) bunk1BridgeRearCombatMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if os.Getenv("Q2_BUNK1_BRIDGE_REAR_RECOVERY") != "1" || !bunk1ReturnEnabled() ||
		s.Map != "bunk1" || p.campaignDestination != "ware1" || p.World.Goal != "reach_level_exit" ||
		p.World.Geometry == nil || p.jump != nil || p.elevator != nil || p.campaignDependency != nil ||
		!s.OnGround || s.Health <= 20 || math.Abs(s.Self[2]-24.125) > 8 ||
		math.Abs(s.Self[0]+512) > 48 || s.Self[1] < -122 || s.Self[1] > 28 || !p.bunk1BridgeOpen(s) {
		return cmd, false
	}
	var nearest *quake.Object
	distance := 320.0
	for i := range s.Enemies {
		enemy := &s.Enemies[i]
		if enemy.Class != "monster_berserk" || enemy.ClearShot == nil || !*enemy.ClearShot ||
			math.Abs(enemy.Origin[2]-s.Self[2]) > 40 {
			continue
		}
		if d := quake.Distance(s.Self, enemy.Origin); d < distance {
			nearest, distance = enemy, d
		}
	}
	if nearest == nil {
		return cmd, false
	}
	target := quake.Vec3{-512, -96, 24.125}
	if nearest.Origin[1] <= s.Self[1] {
		target[1] = 38
	}
	if math.Abs(target[0]-s.Self[0]) > 12 {
		target[1] = s.Self[1]
	}
	const source = "bunk1_bridge_rear_recovery"
	if quake.Horizontal(s.Self, target) <= 8 {
		cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
		p.World.Command.MoveSource = source
		return cmd, true
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, source, 210)
}

func (p *Planner) bunk1BridgeOpen(s quake.Snapshot) bool {
	for _, mover := range s.Movers {
		if mover.Model == 99 {
			// A live position is authoritative even when this client joined
			// after the button press that opened the bridge.
			if mover.Origin[1] <= -247 {
				p.rememberCampaignDoor(mover)
				return true
			}
			return false
		}
	}
	mover, remembered := p.campaignOpenedDoors[99]
	return remembered && mover.Origin[1] <= -247
}

func (p *Planner) bunk1LeaveDisconnectedRamp(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	g := p.World.Geometry
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || p.campaignDestination != "ware1" ||
		!s.OnGround || s.Health <= 0 ||
		p.jump != nil || p.elevator != nil || p.Nav == nil || !g.MovementComplete() ||
		x < -895 || x > -798 || y < 996 || y >= 1063 || z < -34 || z > 0 {
		return cmd, false
	}
	if p.World.Navigation != "unreachable" {
		if p.World.Command.MoveLimitReason != "no_verified_landing" {
			return cmd, false
		}
		onRamp := false
		for _, mover := range s.Movers {
			if mover.Model == 78 && mover.SolidKnown && mover.Solid == 31 && mover.Angles == (quake.Vec3{}) {
				_, onRamp = g.MoverFooting(mover, s.Self, 8)
				break
			}
		}
		if !onRamp {
			return cmd, false
		}
	}
	// The lowered ramp can support the player inside an AAS area with
	// no usable departure. Its north edge meets a connected floor.
	landing := quake.Vec3{x, 1065, z + 24}
	below := landing
	below[2] -= 40
	floor := g.TracePlayerWithEntities(landing, below, false, s.Movers, nil)
	if !floor.Valid || floor.StartSolid || floor.Fraction == 1 || floor.Normal[2] < .7 {
		return cmd, false
	}
	landing = floor.End
	landing[2] += .125
	if _, ok := p.campaignDependencyNavigator(s).Route(landing, p.goalPoint); !ok {
		return cmd, false
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, landing, "bunk1_ramp_rejoin", 135)
}

func (p *Planner) bunk1SupportedRouteMove(s quake.Snapshot, cmd quake.UserCmd, target quake.Vec3, reason string) (quake.UserCmd, bool) {
	return p.bunk1SupportedRouteMoveAtSpeed(s, cmd, target, reason, false, 110)
}

func (p *Planner) bunk1SupportedRouteMoveAtSpeed(s quake.Snapshot, cmd quake.UserCmd, target quake.Vec3, reason string, keepAim bool, maxSpeed float64) (quake.UserCmd, bool) {
	movers := p.campaignDoorMovers(s)
	dx, dy := target[0]-s.Self[0], target[1]-s.Self[1]
	distance := math.Hypot(dx, dy)
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	p.World.Command = CommandDecision{MoveSource: "none", AimSource: "none", LimitReason: reason + "_blocked"}
	if distance < 1 {
		return cmd, true
	}
	speed := min(maxSpeed, distance*10)
	planar := quake.Vec3{dx / distance * speed, dy / distance * speed, -80}
	next, clear := p.bunk1SupportedRouteStep(s.Self, planar, movers, s.CollisionBodies)
	if !clear {
		return cmd, true
	}
	p.World.Command = CommandDecision{MoveSource: "route", AimSource: "route", LimitReason: reason}
	if quake.Horizontal(next, target) < 6 {
		p.routeKnown = false
	}
	return worldMove(cmd, s, dx, dy, speed, keepAim), true
}

func (p *Planner) bunk1SupportedRouteStep(from, velocity quake.Vec3, movers []quake.Mover, bodies []quake.Object) (quake.Vec3, bool) {
	return p.supportedCampaignStep(from, velocity, false, movers, bodies)
}

func (p *Planner) supportedCampaignStep(from, velocity quake.Vec3, ducked bool, movers []quake.Mover, bodies []quake.Object) (quake.Vec3, bool) {
	g := p.World.Geometry
	step, clear := g.StepSlidePlayerWithEntities(from, velocity, .1, ducked, movers, bodies)
	if !clear || quake.Horizontal(from, step.Position) < 1 {
		return from, false
	}
	floor := step.Position
	floor[2] -= 18
	support := g.TracePlayerWithEntities(step.Position, floor, ducked, movers, bodies)
	if !support.Valid || support.StartSolid || support.Fraction >= 1 || support.Normal[2] < .7 ||
		g.PlayerTouchesHazard(step.Position) || g.LaserMoveHazard(from, step.Position) {
		return from, false
	}
	return step.Position, true
}

func (p *Planner) bunk1ReturnLiftCommand(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if move, active := p.bunk1ReturnLiftRejoin(s, cmd, false); active {
		return move, true
	}
	return p.bunk1ReturnLiftCommandWithAim(s, cmd, false)
}

func (p *Planner) bunk1ReturnLiftRejoin(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || p.campaignDestination != "ware1" ||
		p.World.Goal != "reach_level_exit" || p.campaignDependency != nil || p.World.Geometry == nil ||
		p.jump != nil || !s.OnGround || math.Abs(s.Self[2]-24.125) > 4 || s.Self[1] > -126 {
		return cmd, false
	}
	for _, lift := range s.Movers {
		if lift.Model != 112 || lift.Origin[2] != 0 {
			continue
		}
		if _, supported := p.World.Geometry.MoverFooting(lift, s.Self, 3); !supported {
			return cmd, false
		}
		target := bunk1ReturnDock
		target[2] = 24.125
		if math.Abs(s.Self[0]-target[0]) > 24 {
			// The platform is wider than its exit. Line up along its deck
			// before crossing to the fixed floor.
			target[1] = s.Self[1]
		}
		const source = "bunk1_return_lift_rejoin"
		if keepAim {
			return p.bunk1SupportedCombatMove(s, cmd, target, source)
		}
		return p.bunk1SupportedRouteMove(s, cmd, target, source)
	}
	return cmd, false
}

func (p *Planner) bunk1ReturnLiftCommandWithAim(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	d := p.campaignDependency
	if s.Map != "bunk1" || !bunk1ReturnEnabled() || d == nil || d.DoorModel != 112 || !d.ButtonMoved {
		return cmd, false
	}
	g := p.World.Geometry
	var lift *quake.Mover
	for i := range s.Movers {
		if s.Movers[i].Model == 112 {
			lift = &s.Movers[i]
			break
		}
	}
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	wait := func(reason string) (quake.UserCmd, bool) {
		p.World.Command = CommandDecision{MoveSource: "bunk1_return_lift", AimSource: "none", LimitReason: reason}
		return cmd, true
	}
	if d.LiftBoarded {
		if lift == nil || lift.Origin[2] < -1 {
			return wait("bunk1_return_ride")
		}
		top := bunk1ReturnDock
		top[2] = 24.125
		if s.OnGround && s.Self[1] >= top[1]-4 && math.Abs(s.Self[2]-top[2]) <= 4 {
			p.campaignDependency = nil
			p.routeKnown = false
			return wait("bunk1_return_landed")
		}
		if !s.OnGround || math.Abs(s.Self[2]-top[2]) > 4 {
			return wait("bunk1_return_wait_top")
		}
		p.World.Command = CommandDecision{MoveSource: "bunk1_return_lift", AimSource: "route", LimitReason: "bunk1_return_exit"}
		return worldMove(cmd, s, top[0]-s.Self[0], top[1]-s.Self[1], 120, keepAim), true
	}
	if !d.LiftBoarding && (quake.Horizontal(s.Self, bunk1ReturnDock) > 18 || math.Abs(s.Self[2]-bunk1ReturnDock[2]) > 4) {
		return cmd, false
	}
	if lift == nil || lift.Origin[2] > -180 {
		d.LiftBoarding = false
		return wait("bunk1_return_wait_bottom")
	}
	center := quake.Vec3{-520, -169, 24.125 + lift.Origin[2]}
	if s.OnGround && quake.Horizontal(s.Self, center) <= 12 && math.Abs(s.Self[2]-center[2]) <= 4 {
		if drop, ok := g.MoverFooting(*lift, s.Self, 4); ok && drop <= 4 {
			d.LiftBoarded = true
			return wait("bunk1_return_boarded")
		}
	}
	d.LiftBoarding = true
	p.World.Command = CommandDecision{MoveSource: "bunk1_return_lift", AimSource: "route", LimitReason: "bunk1_return_board"}
	return worldMove(cmd, s, center[0]-s.Self[0], center[1]-s.Self[1], 120, keepAim), true
}
