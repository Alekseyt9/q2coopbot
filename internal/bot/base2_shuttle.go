package bot

import (
	"math"
	"slices"

	"q2coopbot/internal/quake"
)

var base2WestJumpLanding = quake.Vec3{391, 245, 20.125}

func removeBase2UnsupportedLedgeReaches(nav *quake.Navigator, g *quake.MapInfo) {
	if !g.MovementComplete() || len(nav.Edges) <= 1278 {
		return
	}
	// Both reaches land over the same empty strip of the east ledge.
	// The lower floor is too far below their AAS landing height.
	for _, from := range [...]int{1275, 1278} {
		nav.Edges[from] = slices.DeleteFunc(nav.Edges[from], func(edge quake.Edge) bool {
			if edge.To != 1292 || (edge.Kind != 5 && edge.Kind != 7) {
				return false
			}
			above := edge.End
			above[2] += 2
			_, supported := g.GroundDrop(above, 18)
			return !supported
		})
	}
}

func (p *Planner) base2ShuttleGoal(s quake.Snapshot) (quake.Vec3, string) {
	for _, mover := range s.Movers {
		if mover.Model == 55 && mover.Origin[1] <= -65 || mover.Model == 56 && mover.Origin[1] >= 65 {
			p.rememberCampaignDoor(mover)
		}
	}
	_, southOpen := p.campaignOpenedDoors[55]
	_, northOpen := p.campaignOpenedDoors[56]
	if southOpen && northOpen {
		return quake.Vec3{692, -1760, 24.125}, "approach_base2_shuttle"
	}
	return quake.Vec3{596, -1888, 24.125}, "release_base2_shuttle_doors"
}

// After returning from Base3, retreating west can touch the exit back there.
// Keep the combat aim and shot while steering toward the shuttle side.
func (p *Planner) avoidBase2ShuttleBacktrack(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if s.Map != "base2" || p.campaignDestination != "bunk1" || !s.OnGround || s.Health <= 0 || p.World.Geometry == nil {
		return cmd, false
	}
	trigger, ok := p.World.Geometry.Model(37)
	if !ok || s.Self[0] < trigger.Min[0]-16 || s.Self[0] > trigger.Max[0]+72 ||
		s.Self[1] < trigger.Min[1]-24 || s.Self[1] > trigger.Max[1]+24 ||
		s.Self[2]+32 <= trigger.Min[2] || s.Self[2]-24 >= trigger.Max[2] {
		return cmd, false
	}
	step := predictCombatGroundStep(s, cmd)
	if step == nil || step.Displacement[0] >= 0 {
		return cmd, false
	}
	// Leave enough room to coast after the current command.
	if s.Self[0]+step.Displacement[0]*2 >= trigger.Max[0]+24 {
		return cmd, false
	}
	for _, side := range [...]float64{0, .5, -.5} {
		move := worldMove(cmd, s, 1, side, 220, true)
		move.Up = min(move.Up, 0)
		prediction := predictCombatGroundStep(s, move)
		if prediction != nil && prediction.Displacement[0] > 1 && p.ware1GroundMoveClear(s, move, s.Movers) {
			return move, true
		}
	}
	return cmd, false
}

func (p *Planner) base2ShuttleCombatStep(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	d := p.World.Campaign
	if s.Map != "base2" || d == nil || d.State != "release_base2_shuttle_doors" ||
		s.Self[0] < -112 || s.Self[0] > 128 || s.Self[1] < -864 || s.Self[1] > -727 || math.Abs(s.Self[2]-8.125) > 2 ||
		len(p.World.Route) == 0 || p.World.Route[0].Position[0] < -112 {
		return cmd
	}
	// The checked fallback retains the active shot and rejects nearby
	// threats. A distant visible enemy alone must not pin us to the wall.
	return p.checkedBlockedCombatRouteStep(s, cmd, "base2_shuttle_combat_step")
}

// Both shuttle buttons sit on moving brush floors outside the ordinary AAS
// path. Validate the walk with live mover geometry and touch the button face.
func (p *Planner) base2ShuttleStep(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	if s.Map != "base2" || !s.OnGround || d == nil || d.Exit == nil || d.Exit.Model != 54 || p.World.Geometry == nil {
		return cmd, false
	}
	button, speed := 59, 120.0
	anchor := quake.Vec3{596, -1888, 24.125}
	switch d.State {
	case "release_base2_shuttle_doors":
		if p.planBase2ShuttleWestLedgeJump(s) || p.planBase2ShuttleLowerLedgeDrop(s) {
			return p.jumpCommand(cmd)
		}
		if move, ok := p.leaveBase2ShuttleLedge(s, cmd); ok {
			return move, true
		}
		// Combat near the return spawn can leave U1 under a low brush just
		// outside the AAS. Rejoin the hallway before routing to the shuttle.
		entry := quake.Vec3{-64, -836, 8.125}
		if p.Nav != nil && p.Nav.ExactAreaFor(s.Self) <= 0 && math.Abs(s.Self[2]-entry[2]) < 2 &&
			quake.Horizontal(s.Self, entry) < 40 && p.World.Geometry.PlayerMoveClear(entry, entry) {
			move := worldMove(cmd, s, entry[0]-s.Self[0], entry[1]-s.Self[1], 100, cmd.Buttons&1 != 0)
			move.Up = -200
			probe := move
			probe.Msec = max(100, move.Msec)
			if p.ware1GroundMoveClear(s, probe, s.Movers) {
				p.World.Command.MoveSource = "base2_shuttle_entry_crouch"
				return move, true
			}
		}
		if quake.Horizontal(s.Self, anchor) > 28 {
			return cmd, false
		}
	case "approach_base2_shuttle":
		button, speed = 54, 140
		anchor = quake.Vec3{692, -1760, 24.125}
		if s.Self[0] < anchor[0]-8 || math.Abs(s.Self[1]-anchor[1]) > 24 {
			return cmd, false
		}
	default:
		return cmd, false
	}
	if math.Abs(s.Self[2]-24.125) > 2 {
		return cmd, false
	}
	if p.World.Goal != "reach_level_exit" {
		return cmd, false
	}
	movers := p.campaignDoorMovers(s)
	for i, mover := range movers {
		if mover.Model != button {
			continue
		}
		if mover.Origin != (quake.Vec3{}) {
			return cmd, true
		}
		bounds, ok := p.World.Geometry.Model(button)
		if !ok {
			return cmd, false
		}
		dx := bounds.Min[0] - 15 - s.Self[0]
		dy := (bounds.Min[1]+bounds.Max[1])/2 - s.Self[1]
		move := worldMove(cmd, s, dx, dy, min(speed, math.Hypot(dx, dy)*15), cmd.Buttons&1 != 0)
		probe := move
		probe.Msec = max(100, move.Msec)
		// The engine stops the hull against the intended button and fires its
		// touch callback. All other movers remain part of the safety check.
		withoutButton := append(append([]quake.Mover(nil), movers[:i]...), movers[i+1:]...)
		if p.ware1GroundMoveClear(s, probe, withoutButton) {
			p.World.Command.MoveSource = "campaign_shuttle"
			return move, true
		}
		break
	}
	return cmd, false
}

func (p *Planner) planBase2ShuttleWestLedgeJump(s quake.Snapshot) bool {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	route, g := p.World.Route, p.World.Geometry
	if p.World.Goal != "reach_level_exit" || s.Health <= 0 || !s.OnGround || s.Ducked || p.jump != nil ||
		p.elevator != nil || p.Nav == nil || !g.MovementComplete() ||
		x < 443 || x > 482 || y < 344 || y > 388 || math.Abs(z-20.125) > 1 ||
		len(route) == 0 || route[0].Kind != 5 || route[0].ToArea != 1293 {
		return false
	}
	launch := quake.Vec3{461, 351, 20.125}
	runup := quake.Vec3{476, 373, 20.125}
	landing := base2WestJumpLanding
	// The native floor is narrower than the AAS departure. Check both the
	// retreat and the run-up before jumping to the center of the far ledge.
	for _, from := range []quake.Vec3{s.Self, launch} {
		path := g.TracePlayerWithEntities(from, runup, false, s.Movers, s.CollisionBodies)
		if !path.Valid || path.StartSolid || path.Fraction < 1 || g.LaserMoveHazard(from, runup) {
			return false
		}
		for i := range 7 {
			u := float64(i) / 6
			at := quake.Vec3{from[0] + (runup[0]-from[0])*u, from[1] + (runup[1]-from[1])*u, launch[2]}
			below := quake.Vec3{at[0], at[1], at[2] - 2}
			floor := g.TracePlayerWithEntities(at, below, false, s.Movers, s.CollisionBodies)
			if !floor.Valid || floor.StartSolid || floor.Fraction >= 1 || floor.Normal[2] < .7 || g.PlayerTouchesHazard(at) {
				return false
			}
		}
	}
	below := quake.Vec3{landing[0], landing[1], landing[2] - 2}
	floor := g.TracePlayerWithEntities(landing, below, false, s.Movers, s.CollisionBodies)
	if !floor.Valid || floor.StartSolid || floor.Fraction >= 1 || floor.Normal[2] < .7 ||
		p.Nav.ExactAreaFor(landing) != 1293 || g.PlayerTouchesHazard(landing) ||
		!campaignJumpArcClear(g, s, launch, landing, 260) {
		return false
	}
	p.jump = &jumpFlight{from: launch, runup: runup, landing: landing, frame: s.Frame,
		speed: 220, takeoffRadius: 4, retreatSpeed: 85, motionMsec: 25, preciseTakeoff: true, steerVelocity: true}
	return true
}

func (p *Planner) base2LeaveWestJumpLedge(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	route := p.World.Route
	landedJump := p.jump != nil && p.jump.airborne && p.jump.landing == base2WestJumpLanding
	if s.Map != "base2" || (p.campaignDestination != "base3" && p.campaignDestination != "bunk1") ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 ||
		p.jump != nil && !landedJump || p.elevator != nil || !p.World.Geometry.MovementComplete() ||
		x < 366 || x > 422 || y < 208 || y > 267 || math.Abs(z-20.125) > 1 ||
		len(route) == 0 || route[0].Kind != 2 || route[0].ToArea != 1230 {
		return cmd, false
	}
	// Continue along the supported side of the landing. The next AAS
	// point lies inside the four-unit riser, so aim past it and step up.
	target := quake.Vec3{404, 197, 24.125}
	if y > 244 && x < 385 {
		target = quake.Vec3{390, 239, z}
	}
	move := worldMove(cmd, s, target[0]-x, target[1]-y, 135, true)
	move.Up = 0
	probe := move
	probe.Msec = max(100, move.Msec)
	if !p.ware1GroundMoveClear(s, probe, s.Movers) && !p.ware1StepUpClear(s, probe) {
		return cmd, false
	}
	if landedJump {
		p.jump = nil
	}
	p.World.Command.MoveSource = "base2_west_jump_ledge_exit"
	return move, true
}

// Drop north from the isolated shelf to the connected lower corridor.
func (p *Planner) planBase2ShuttleLowerLedgeDrop(s quake.Snapshot) bool {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if p.World.Navigation != "unreachable" || p.Nav == nil || p.jump != nil ||
		x < 400 || x > 496 || y < -960 || y > -932 || math.Abs(z+103.875) > 2 {
		return false
	}
	landing := quake.Vec3{x, -906, -167.875}
	area := p.Nav.ExactAreaFor(landing)
	return area > 0 && p.planWalkOffRoute([]quake.Waypoint{
		{Kind: 7, ToArea: area, Position: s.Self},
		{Kind: 7, ToArea: area, Position: landing},
	})
}

// Combat can push the player onto the lip under a low ceiling.
// Crouch west to the connected part of the floor before resuming the route.
func (p *Planner) leaveBase2ShuttleLedge(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if p.World.Goal != "reach_level_exit" || !s.Ducked || s.Health <= 0 || p.Nav == nil ||
		math.Abs(s.Self[2]-24.125) > 1 || s.Self[0] < 284 || s.Self[0] > 296 ||
		s.Self[1] < -876 || s.Self[1] > -683 {
		return cmd, false
	}
	area := p.Nav.ExactAreaFor(s.Self)
	if area != 2124 && area != 2561 {
		return cmd, false
	}
	movers := p.campaignDoorMovers(s)
	nav := p.campaignDependencyNavigator(s)
	target := quake.Vec3{596, -1888, 24.125}
	landing := quake.Vec3{s.Self[0] - 12, s.Self[1], s.Self[2]}
	below := landing
	below[2] -= 18
	floor := p.World.Geometry.TracePlayerWithMovers(landing, below, true, movers)
	if !floor.Valid || floor.StartSolid || floor.Fraction >= 1 || floor.Normal[2] < .7 ||
		p.World.Geometry.PlayerTouchesHazard(floor.End) {
		return cmd, false
	}
	landing[2] = floor.End[2] + .125
	if _, ok := nav.Route(landing, target); !ok {
		return cmd, false
	}
	move := worldMove(cmd, s, -1, 0, 100, cmd.Buttons&1 != 0)
	move.Up = -200
	probe := move
	probe.Msec = max(100, move.Msec)
	if !p.ware1GroundMoveClear(s, probe, movers) {
		return cmd, false
	}
	p.routeKnown = false
	p.World.Command.MoveSource = "base2_shuttle_ledge_rejoin"
	return move, true
}
