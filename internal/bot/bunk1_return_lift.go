package bot

import (
	"math"
	"os"

	"q2coopbot/internal/quake"
)

var bunk1ReturnDock = quake.Vec3{-520, -118, -167.875}
var bunk1SpawnLiftLanding = quake.Vec3{124, -798, 24.125}

func bunk1ReturnEnabled() bool {
	return os.Getenv("Q2_BUNK1_LIFT_RETURN") == "1"
}

func (p *Planner) bunk1SpawnLiftExitActive(s quake.Snapshot, lift quake.Mover) bool {
	return bunk1ReturnEnabled() && s.Map == "bunk1" && p.campaignDestination == "ware1" &&
		lift.Model == 143 && lift.Origin[2] == 0 && s.OnGround && s.Self[0] >= 88 && s.Self[0] <= 160 &&
		s.Self[1] >= -876 && s.Self[1] <= -790 && s.Self[2] >= 14 && s.Self[2] <= 27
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

// A rejected combat strafe can leave U1 standing on the raised platform.
// Keep its aim and attack while substituting the supported exit movement.
func (p *Planner) bunk1SpawnLiftCombatMove(cmd quake.UserCmd) (quake.UserCmd, bool) {
	s := p.World.Snapshot
	if p.World.Goal != "reach_level_exit" || p.jump != nil ||
		s.Weapon != "Blaster" || cmd.Forward != 0 || cmd.Side != 0 || cmd.Up > 0 || p.World.Geometry == nil {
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
	decision := p.World.Command
	move, _ := p.bunk1SupportedRouteMoveWithAim(s, cmd, target, source, true)
	p.World.Command = decision
	if move.Forward == 0 && move.Side == 0 {
		return cmd, false
	}
	p.World.Command.MoveSource = source
	p.World.Command.MoveLimitReason = ""
	return move, true
}

func (p *Planner) bunk1MainLiftCombatApproach(cmd quake.UserCmd) (quake.UserCmd, bool) {
	s := p.World.Snapshot
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || !p.campaignActive(s) || p.campaignDestination != "ware1" ||
		p.World.Goal != "reach_level_exit" || s.Weapon != "Blaster" || p.World.Geometry == nil || p.bunk1ExplosiveCleared {
		return cmd, false
	}
	d := p.campaignDependency
	if p.jump != nil {
		if d != nil && d.DoorModel == 100 && p.bunk1MainLiftDropPlanned() {
			return p.bunk1MainLiftCombatDescent(s, cmd)
		}
		return cmd, false
	}
	if !s.OnGround || p.elevator != nil || p.button != nil || len(p.World.Route) == 0 ||
		s.Self[0] < -1040 || s.Self[0] > -460 || s.Self[1] < -320 || s.Self[1] > 440 || math.Abs(s.Self[2]-24.125) > 10 ||
		d != nil && d.DoorModel != 100 {
		return cmd, false
	}
	upperThreat := false
	for _, enemy := range s.Enemies {
		if enemy.ClearShot == nil || !*enemy.ClearShot {
			continue
		}
		if enemy.Origin[2]-s.Self[2] < 128 || quake.Horizontal(s.Self, enemy.Origin) < 280 {
			return cmd, false
		}
		upperThreat = true
	}
	w := p.World.Route[0]
	if !upperThreat {
		return cmd, false
	}
	switch w.Kind {
	case 2:
		if math.Abs(w.Position[2]-s.Self[2]) <= 18 {
			return p.bunk1SupportedCombatMove(s, cmd, w.Position, "bunk1_main_lift_combat_approach")
		}
	case 7:
		if d != nil && p.planWalkOff() {
			if p.bunk1MainLiftDropPlanned() {
				return p.bunk1MainLiftCombatDescent(s, cmd)
			}
			p.jump = nil
		}
	case 11:
		if d == nil && w.Model == 100 && quake.Horizontal(s.Self, w.Position) <= 36 {
			for _, lift := range s.Movers {
				if lift.Model == 100 && lift.Origin[2] == 0 && p.resolveBunk1LiftWait(s, lift) {
					cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
					p.World.Command.MoveSource = "bunk1_main_lift_combat_call"
					return cmd, true
				}
			}
		}
	}
	return cmd, false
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
	mover, ok := p.campaignOpenedDoors[99]
	if !bunk1ReturnEnabled() || !ok || mover.Origin[1] > -247 || s.Map != "bunk1" || p.campaignDestination != "ware1" ||
		p.Nav == nil || p.campaignDependency != nil || s.Self[2] < 180 || s.Self[0] < -1030 || s.Self[0] > -145 || s.Self[1] > 55 {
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

func (p *Planner) bunk1BridgeEntryCommand(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	route := p.World.Route
	ledge := quake.Vec3{-512, 20, 240.125}
	if s.Map != "bunk1" || !bunk1ReturnEnabled() || p.jump != nil || len(route) < 2 || route[len(route)-2].Position != ledge ||
		!s.OnGround || s.Self[0] < -520 || s.Self[0] > -330 || s.Self[1] < -18 || s.Self[1] > 28 ||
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
	p.World.Command = CommandDecision{MoveSource: "none", AimSource: "none", LimitReason: "bunk1_bridge_ledge_blocked"}
	return cmd, true
}

func (p *Planner) bunk1BridgeTraverse(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	mover, ok := p.campaignOpenedDoors[99]
	if !bunk1ReturnEnabled() || !ok || mover.Origin[1] > -247 || s.Map != "bunk1" || p.campaignDestination != "ware1" ||
		p.World.Goal != "reach_level_exit" || p.jump != nil || p.campaignDependency != nil ||
		s.Self[0] < -550 || s.Self[0] > -475 || s.Self[1] < 25 || s.Self[1] >= 444 || s.Self[2] < 12 || s.Self[2] > 34 {
		return cmd, false
	}
	return p.bunk1SupportedRouteMove(s, cmd, quake.Vec3{-512, 447, 24.125}, "bunk1_bridge_cross")
}

func (p *Planner) bunk1SupportedRouteMove(s quake.Snapshot, cmd quake.UserCmd, target quake.Vec3, reason string) (quake.UserCmd, bool) {
	return p.bunk1SupportedRouteMoveWithAim(s, cmd, target, reason, false)
}

func (p *Planner) bunk1SupportedRouteMoveWithAim(s quake.Snapshot, cmd quake.UserCmd, target quake.Vec3, reason string, keepAim bool) (quake.UserCmd, bool) {
	g := p.World.Geometry
	movers := p.campaignDoorMovers(s)
	dx, dy := target[0]-s.Self[0], target[1]-s.Self[1]
	distance := math.Hypot(dx, dy)
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	p.World.Command = CommandDecision{MoveSource: "none", AimSource: "none", LimitReason: reason + "_blocked"}
	if distance < 1 {
		return cmd, true
	}
	speed := min(110, distance*10)
	planar := quake.Vec3{dx / distance * speed, dy / distance * speed, -80}
	step, clear := g.StepSlidePlayerWithEntities(s.Self, planar, .1, false, movers, s.CollisionBodies)
	if !clear || quake.Horizontal(s.Self, step.Position) < 1 {
		return cmd, true
	}
	floor := step.Position
	floor[2] -= 18
	support := g.TracePlayerWithEntities(step.Position, floor, false, movers, s.CollisionBodies)
	if !support.Valid || support.StartSolid || support.Fraction >= 1 || support.Normal[2] < .7 ||
		g.PlayerTouchesHazard(step.Position) || g.LaserMoveHazard(s.Self, step.Position) {
		return cmd, true
	}
	p.World.Command = CommandDecision{MoveSource: "route", AimSource: "route", LimitReason: reason}
	if quake.Horizontal(step.Position, target) < 6 {
		p.routeKnown = false
	}
	return worldMove(cmd, s, dx, dy, speed, keepAim), true
}

func (p *Planner) bunk1ReturnLiftCommand(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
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
		return worldMove(cmd, s, top[0]-s.Self[0], top[1]-s.Self[1], 120, false), true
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
	return worldMove(cmd, s, center[0]-s.Self[0], center[1]-s.Self[1], 120, false), true
}
