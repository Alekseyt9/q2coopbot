package bot

import (
	"math"
	"os"

	"q2coopbot/internal/quake"
)

var bunk1ReturnDock = quake.Vec3{-520, -118, -167.875}

func bunk1ReturnEnabled() bool {
	return os.Getenv("Q2_BUNK1_LIFT_RETURN") == "1"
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
	return worldMove(cmd, s, dx, dy, speed, false), true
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
