package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

var base3KeyLaserOrigins = [...]quake.Vec3{{-266, -400, -280}, {-266, -400, -232}}

// Fighting near the entrance can leave the bot below the AAS departure
// waypoint. Check the west side of the same landing area from that height.
func (p *Planner) planBase3EntryWalkOff(s quake.Snapshot) bool {
	route := p.World.Route
	if s.Map != "base3" || s.Teammate != nil || p.World.Campaign == nil || len(route) < 2 ||
		route[0].Kind != 7 || route[1].Kind != 7 || route[0].ToArea != 490 || route[1].ToArea != 490 ||
		quake.Horizontal(s.Self, quake.Vec3{1444, 1400, 0}) > 8 || math.Abs(s.Self[2]+807.875) > 2 {
		return false
	}
	return p.planWalkOffRoute([]quake.Waypoint{
		{Kind: 7, ToArea: 490, Position: s.Self},
		{Kind: 7, ToArea: 490, Position: quake.Vec3{1416, 1400, -839.875}},
	})
}

// After a fight below the gate, the first stair waypoint can be closer than
// the standard ground probe. Walk to that waypoint before turning uphill.
func (p *Planner) base3GateApproachStep(s quake.Snapshot, cmd quake.UserCmd, target quake.Vec3) (quake.UserCmd, bool) {
	d, route := p.World.Campaign, p.World.Route
	if s.Map != "base3" || d == nil || d.Exit == nil || d.Exit.Model != 35 ||
		(d.State != "approach_exit" && d.State != "activate_base3_key_gate") ||
		len(route) < 2 || route[0].Kind != 2 {
		return cmd, false
	}
	dx, dy := target[0]-s.Self[0], target[1]-s.Self[1]
	switch {
	case route[0].ToArea == 1538 && math.Abs(target[2]-s.Self[2]) <= 2 && quake.Horizontal(s.Self, target) <= 16:
	case d.State == "approach_exit" && route[0].ToArea == 885 && p.Nav.ExactAreaFor(s.Self) == 959 && math.Abs(s.Self[2]+447.875) < 2:
		// Leave the raised edge toward the lower hallway before turning east.
		dx, dy = 0, 1
	default:
		return cmd, false
	}
	if p.World.Geometry.GroundMoveHazardStep(p.Nav, s.Self, dx, dy, 8) != "" {
		return cmd, false
	}
	move := worldMove(cmd, s, dx, dy, 80, cmd.Buttons&1 != 0)
	probe := move
	probe.Msec = max(100, move.Msec)
	if !p.ware1GroundMoveClear(s, probe, p.campaignDoorMovers(s)) {
		return cmd, false
	}
	p.World.Command.MoveSource = "base3_gate_approach_step"
	return move, true
}

// On this reach the navigation probe sees the combined height of the ramp.
// Check the actual next grounded step along the ramp instead.
func (p *Planner) base3KeyGateDescent(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d, route := p.World.Campaign, p.World.Route
	if s.Map != "base3" || d == nil || (d.State != "activate_base3_key_gate" && !base3OpenedKeyExit(p.World)) ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 ||
		p.Nav == nil ||
		len(route) == 0 || route[0].Kind != 2 || route[0].ToArea != 1549 {
		return cmd, false
	}
	area := p.Nav.ExactAreaFor(s.Self)
	if area != 1620 && area != 1624 {
		return cmd, false
	}
	move := worldMove(cmd, s, 1, 0, 115, cmd.Buttons&1 != 0)
	move.Up = 0
	probe := move
	probe.Msec = 100
	step := predictCombatGroundStep(s, probe)
	if step == nil {
		return cmd, false
	}
	velocity := step.Velocity
	velocity[2] = -80
	next, ok := p.bunk1SupportedRouteStep(s.Self, velocity, p.campaignDoorMovers(s), s.CollisionBodies)
	if !ok || next[0] <= s.Self[0] || next[2] < s.Self[2]-18 {
		return cmd, false
	}
	p.World.Command.MoveSource = "base3_key_gate_descent"
	return move, true
}

func (p *Planner) base3GateGalleryRejoin(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d, route := p.World.Campaign, p.World.Route
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "base3" || s.Teammate != nil || d == nil || d.State != "activate_base3_key_gate" ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 ||
		len(route) == 0 || route[0].ToArea != 1600 ||
		x < 848 || x > 949 || y < 5 || y > 64 || math.Abs(z+423.875) > 2 {
		return cmd, false
	}
	target := quake.Vec3{968, 49, z}
	if x < 885 && y < 44 {
		target[0] = x
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "base3_gate_gallery_rejoin", 125)
}

func (p *Planner) base3KeyGalleryWallStep(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	route, g := p.World.Route, p.World.Geometry
	if !base3KeyRouteActive(p.World) ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 ||
		p.Nav == nil || !g.MovementComplete() || len(route) == 0 || route[0].Kind != 2 || route[0].ToArea != 1890 {
		return cmd, false
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if x < 684 || x > 752 || y < -70 || y > -48 || math.Abs(z+423.875) > 2 {
		return cmd, false
	}
	target := route[0].Position
	target[2] = z
	movers := p.campaignDoorMovers(s)
	path := g.TracePlayerWithEntities(s.Self, target, false, movers, s.CollisionBodies)
	if !path.Valid || path.StartSolid || path.Fraction >= 1 || path.Normal[1] > -.7 {
		return cmd, false
	}
	// This reach crosses the side of the crate. Follow its face west until
	// the walking connection opens, then let navigation resume.
	move := worldMove(cmd, s, -.45, 1, 120, cmd.Buttons&1 != 0)
	move.Up = 0
	probe := move
	probe.Msec = 100
	step := predictCombatGroundStep(s, probe)
	if step == nil {
		return cmd, false
	}
	velocity := step.Velocity
	velocity[2] = -80
	next, ok := p.bunk1SupportedRouteStep(s.Self, velocity, movers, s.CollisionBodies)
	if !ok || next[0] >= x-1 {
		return cmd, false
	}
	p.routeKnown = false
	p.World.Command.MoveSource = "base3_key_gallery_wall_step"
	return move, true
}

func (p *Planner) base3ProgressGoal(s quake.Snapshot) (quake.Vec3, string, bool) {
	g := p.World.Geometry
	if p.Nav == nil || g == nil || !s.InventoryKnown || s.Health <= 0 {
		return quake.Vec3{}, "", false
	}
	var key, lock, door quake.MapEntity
	for _, entity := range g.Entities {
		switch {
		case entity.Class == "key_blue_key":
			key = entity
		case entity.Class == "trigger_multiple" && entity.Target == "t137":
			lock = entity
		case entity.Class == "func_door" && entity.TargetName == "t138" && entity.Wait < 0:
			door = entity
		}
	}
	if key.Class == "" || lock.Model == 0 || door.Model == 0 {
		return quake.Vec3{}, "", false
	}
	// Inventory loses the key on use. The permanently moved gate confirms use.
	for _, mover := range s.Movers {
		if mover.Model == door.Model && quake.Distance(mover.Origin, door.Origin) > 1 {
			p.rememberCampaignDoor(mover)
			break
		}
	}
	if _, opened := p.campaignOpenedDoors[door.Model]; opened {
		return quake.Vec3{}, "", false
	}
	if inventoryCount(s, "Blue Key") > 0 {
		bounds, ok := g.TouchBounds(lock)
		if !ok {
			return quake.Vec3{}, "", false
		}
		var center quake.Vec3
		for axis := range center {
			center[axis] = (bounds.Min[axis] + bounds.Max[axis]) / 2
		}
		point, ok := p.campaignExitContact(quake.MapExit{Min: bounds.Min, Max: bounds.Max, Center: center}, s.Self)
		return point, "activate_base3_key_gate", ok
	}
	if point, ok := p.base3KeyLaserGoal(s); ok {
		return point, "clear_base3_key_lasers", true
	}
	point := key.Origin
	point[2] += 24
	drop, ok := g.GroundDrop(point, 96)
	if !ok {
		return quake.Vec3{}, "", false
	}
	point[2] -= drop - .5
	if p.Nav.ExactAreaFor(point) <= 0 || !g.PlayerMoveClear(point, point) {
		return quake.Vec3{}, "", false
	}
	return point, "collect_base3_blue_key", true
}

func (p *Planner) base3KeyLaserGoal(s quake.Snapshot) (quake.Vec3, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Teammate != nil || x < -800 || x > -282 || y < -730 || y > -420 || z < -304 || z > -248 {
		return quake.Vec3{}, false
	}
	g := p.World.Geometry
	off := p.laserOffOrigins(s.Frame)
	// If there is no remaining beam on the approach, the normal key route
	// can continue to the button instead of revisiting the ambush trigger.
	across := s.Self
	across[1] = -368
	if !g.LaserMoveHazardExcept(s.Self, across, off) {
		return quake.Vec3{}, false
	}
	for _, e := range g.Entities {
		if e.Model != 11 || e.Class != "trigger_once" || e.Target != "t142" {
			continue
		}
		bounds, ok := g.TouchBounds(e)
		if !ok {
			break
		}
		at := quake.Vec3{(bounds.Min[0] + bounds.Max[0]) / 2, (bounds.Min[1] + bounds.Max[1]) / 2, bounds.Max[2] + 24}
		drop, grounded := g.GroundDrop(at, 64)
		if !grounded {
			break
		}
		at[2] -= drop - .25
		if p.base3SafeRoute(s, at) {
			return at, true
		}
	}
	return quake.Vec3{}, false
}

func (p *Planner) base3SafeRoute(s quake.Snapshot, goal quake.Vec3) bool {
	g := p.World.Geometry
	route, ok := p.campaignDependencyNavigator(s).Route(s.Self, goal)
	if !ok {
		return false
	}
	off := p.laserOffOrigins(s.Frame)
	from := s.Self
	for _, step := range route {
		if g.LaserMoveHazardExcept(from, step.Position, off) {
			return false
		}
		from = step.Position
	}
	return !g.LaserMoveHazardExcept(from, goal, off)
}

func (p *Planner) base3KeyButtonDependency(s quake.Snapshot) *CampaignDependency {
	g := p.World.Geometry
	if s.Teammate != nil || s.Health <= 0 || !s.InventoryKnown || inventoryCount(s, "Blue Key") > 0 ||
		p.Nav == nil || g == nil || s.Frame < p.campaignDependencyRetry ||
		quake.Distance(s.Self, quake.Vec3{-544, -342, -264}) > 280 {
		return nil
	}
	button, action, ok := g.ButtonForDoor(21)
	if !ok || action != "touch" || button.Model != 45 {
		return nil
	}
	var closedDoor quake.Mover
	var available bool
	for _, mover := range s.Movers {
		if mover.Model == 45 && mover.Origin == button.Origin {
			available = true
		}
		if mover.Model == 21 && mover.Origin == (quake.Vec3{}) {
			closedDoor = mover
		}
	}
	if !available || closedDoor.Model == 0 {
		return nil
	}
	activation := quake.Activation{Trigger: button, Chain: g.ButtonDoorChain(button.Model, closedDoor.Model)}
	d := p.campaignTouchButtonDependency(s, closedDoor, activation, true)
	if d == nil || !p.base3SafeRoute(s, d.Goal) {
		return nil
	}
	d.ProbeFrom, d.ProbeTo = d.Goal, d.Goal
	return d
}

func base3KeyRouteActive(w World) bool {
	return w.Snapshot.Map == "base3" && w.Snapshot.Teammate == nil && w.Campaign != nil &&
		w.Campaign.State == "collect_base3_blue_key"
}

func (p *Planner) planBase3SouthDeckDescent(s quake.Snapshot) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	g, route := p.World.Geometry, p.World.Route
	if !base3KeyRouteActive(p.World) || p.World.Goal != "reach_level_exit" || !s.OnGround ||
		s.Health <= 0 || p.jump != nil || p.elevator != nil || p.Nav == nil || !g.MovementComplete() ||
		x < 1148 || x > 1165 || y < -928 || y > -913 || math.Abs(z+447.875) > 2 ||
		len(route) == 0 || route[0].Kind != 2 || route[0].ToArea != 2026 {
		return
	}
	// Leave the edge of the barrel and land on the deck north of it.
	landing := quake.Vec3{x, -880, -483.875}
	above := quake.Vec3{x, landing[1], z}
	path := g.TracePlayerWithEntities(s.Self, above, false, s.Movers, s.CollisionBodies)
	floor := landing
	floor[2] -= 2
	drop := g.TracePlayerWithEntities(above, floor, false, s.Movers, s.CollisionBodies)
	if !path.Valid || path.AllSolid || path.Fraction < 1 || !drop.Valid || drop.StartSolid ||
		drop.Fraction >= 1 || drop.Normal[2] < .7 || math.Abs(drop.End[2]-landing[2]) > 1 ||
		g.PlayerTouchesHazard(landing) || g.LaserMoveHazard(s.Self, above) || g.LaserMoveHazard(above, landing) {
		return
	}
	damage := estimatedDropDamage(z-landing[2], s.SelfVelocity[2], s.Gravity)
	if !affordableDrop(s.Health, damage) {
		return
	}
	if _, ok := p.Nav.Route(landing, p.goalPoint); !ok {
		return
	}
	p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, phase: 2, speed: 100, drop: true, expectedDamage: damage, base3SouthDeck: true}
}

func (p *Planner) base3SouthDeckDescentCommand(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	p.planBase3SouthDeckDescent(s)
	if p.jump == nil || !p.jump.base3SouthDeck {
		return cmd
	}
	// The learned combat command can be blocked on the barrel.
	// Apply the verified descent for both ground departure and landing.
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	cmd.Buttons &^= 1
	move, _ := p.jumpCommand(cmd)
	if move.Forward != 0 || move.Side != 0 {
		p.World.Command.MoveSource = "base3_south_deck_descent"
	}
	return move
}

func base3OpenedKeyExit(w World) bool {
	d := w.Campaign
	if w.Snapshot.Map != "base3" || w.Snapshot.Teammate != nil || d == nil ||
		d.State != "approach_exit" || d.Exit == nil || d.Exit.Model != 35 || d.Exit.Destination != "base2$base3b" {
		return false
	}
	_, opened := d.RememberedOpenDoors[43]
	return opened
}

// The low ceiling at the end of the gate ledge forces the player to duck
// outside the AAS. Follow the ledge north to its connected floor.
func (p *Planner) rejoinBase3ExitLedge(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g := p.World.Geometry
	if !base3OpenedKeyExit(p.World) || p.World.Goal != "reach_level_exit" ||
		!s.OnGround || s.Health <= 0 || p.Nav == nil || g == nil || !g.MovementComplete() {
		return cmd, false
	}
	route := p.World.Route
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if x >= 1500 && x <= 1505 && y >= 576 && y <= 649 && math.Abs(z+447.875) <= 1 &&
		(len(route) == 0 && p.World.Navigation == "unreachable" ||
			len(route) > 0 && route[0].Kind == 2 && route[0].ToArea == 923) {
		// The hull can stay crouched over the single step down from the
		// western lip, including the seam with no outgoing AAS reach.
		move := worldMove(cmd, s, 1, 0, 100, true)
		move.Up = -200
		probe := move
		probe.Msec = max(100, move.Msec)
		if p.ware1GroundMoveClear(s, probe, p.campaignDoorMovers(s)) {
			p.World.Command.MoveSource = "base3_exit_gallery_step_down"
			return move, true
		}
	}
	if len(route) > 0 && route[0].Kind == 2 && route[0].ToArea == 885 &&
		math.Abs(s.Self[2]+463.875) <= 1 {
		area := p.Nav.ExactAreaFor(s.Self)
		if area == 951 || area == 952 {
			// The direct reach cuts the sloped wall at the gallery mouth.
			// Clear its corner before turning east toward the exit lift.
			return p.crouchedCampaignRouteRejoin(s, cmd, quake.Vec3{s.Self[0], 552, s.Self[2]}, "base3_exit_gallery_rejoin")
		}
	}
	if math.Abs(s.Self[0]-2159.875) > 8 || s.Self[1] < 573.75 || s.Self[1] > 618 || math.Abs(s.Self[2]+447.875) > 1 {
		return cmd, false
	}
	// The AAS may select the downstairs area under the crouched player
	// and offer a walking reach through the ledge.
	blockedReach := len(route) > 0 && route[0].Kind == 2 && route[0].ToArea == 923
	if !blockedReach && (p.World.Navigation != "unreachable" || p.Nav.ExactAreaFor(s.Self) > 0) {
		return cmd, false
	}
	landing := quake.Vec3{s.Self[0], 626, s.Self[2]}
	return p.crouchedCampaignRouteRejoin(s, cmd, landing, "base3_exit_ledge_rejoin")
}

func (p *Planner) rejoinBase3UnderStairs(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !base3KeyRouteActive(p.World) || p.World.Goal != "reach_level_exit" || !s.OnGround ||
		s.Health <= 0 || p.Nav == nil || !p.World.Geometry.MovementComplete() {
		return cmd, false
	}
	if x >= -16 && x <= 23 && y >= 495 && y <= 514 && math.Abs(z+663.875) <= 1 {
		// The crouched hull can move east along the tread to the standing AAS.
		return p.crouchedCampaignRouteRejoin(s, cmd, quake.Vec3{32, y, z}, "base3_under_stairs_rejoin")
	}
	route := p.World.Route
	if math.Abs(z+839.875) <= 1 && x >= 1310 && x <= 1320 && y >= 1514 && y < 1524 &&
		len(route) > 0 && route[0].ToArea == 557 && route[0].Kind == 2 {
		// The horizontal hull sweep stops at the foot of the incline.
		// Native pmove can step up the ramp when approached straight on.
		move := worldMove(cmd, s, -1, 0, 110, cmd.Buttons&1 != 0)
		move.Up = 0
		probe := move
		probe.Msec = 100
		if step := predictCombatGroundStep(s, probe); step != nil {
			velocity := step.Velocity
			velocity[2] = -80
			g := p.World.Geometry
			next, ok := g.StepSlidePlayerWithEntities(s.Self, velocity, .1, false, p.campaignDoorMovers(s), s.CollisionBodies)
			if ok && next.Position[0] <= x-4 && next.Position[2] > z+2 && next.Position[2] <= z+18 &&
				p.Nav.ExactAreaFor(next.Position) == 557 && !g.PlayerTouchesHazard(next.Position) &&
				!g.LaserMoveHazard(s.Self, next.Position) {
				p.routeKnown = false
				p.World.Command.MoveSource = "base3_key_ramp_step"
				return move, true
			}
		}
	}
	if math.Abs(z+839.875) <= 1 && x >= 1312 && x <= 1328 && y >= 1524 && y <= 1558 &&
		len(route) > 0 && route[0].ToArea == 557 {
		// The shortest reach clips the side of the ramp from this bank.
		// Align with its entrance before walking west up the ramp.
		return p.crouchedCampaignRouteRejoin(s, cmd, quake.Vec3{x, 1518, z}, "base3_key_ramp_align")
	}
	if math.Abs(z+807.875) <= 1 && x >= 831 && x <= 855 && y >= 1178 && y <= 1212 &&
		len(route) > 0 && route[0].Position[1] < y && route[0].Position[0] <= x+12 {
		// The low beam intersects the standing hull at the AAS reach.
		// Crouch south into the open gallery before following the route.
		return p.crouchedCampaignRouteRejoin(s, cmd, quake.Vec3{x, 1167, z}, "base3_under_beam_rejoin")
	}
	return cmd, false
}

// Walking reaches only account for the static floor. Bypass the live crate
// on the lower approach before resuming the reach through the key gate.
func (p *Planner) skirtBase3ExitCrate(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g, route := p.World.Geometry, p.World.Route
	if !base3OpenedKeyExit(p.World) || p.World.Goal != "reach_level_exit" || !s.OnGround ||
		s.Health <= 0 || !g.MovementComplete() || len(route) == 0 || route[0].Kind != 2 || route[0].ToArea != 1600 {
		return cmd, false
	}
	const crateModel = 16
	bounds, ok := g.Model(crateModel)
	if !ok || s.Self[0] < bounds.Min[0]-56 || s.Self[0] > bounds.Min[0]-15 ||
		s.Self[1] < bounds.Min[1] || math.Abs(s.Self[2]-bounds.Min[2]-24) > 2 {
		return cmd, false
	}
	for _, mover := range s.Movers {
		if mover.Model != crateModel || !mover.SolidKnown || mover.Solid != 31 ||
			mover.Origin != (quake.Vec3{}) || mover.Angles != (quake.Vec3{}) {
			continue
		}
		to := route[0].Position
		to[2] = s.Self[2]
		block := g.TracePlayerWithMovers(s.Self, to, false, []quake.Mover{mover})
		if !block.Valid || block.StartSolid || block.Fraction >= 1 || block.Normal[0] > -.7 {
			return cmd, false
		}
		move := worldMove(cmd, s, 0, 1, 100, cmd.Buttons&1 != 0)
		move.Up = 0
		probe := move
		probe.Msec = max(100, move.Msec)
		if !p.ware1GroundMoveClear(s, probe, p.campaignDoorMovers(s)) {
			return cmd, false
		}
		p.World.Command.MoveSource = "base3_exit_crate_skirt"
		return move, true
	}
	return cmd, false
}

func (p *Planner) base3KeyLedgeRejoin(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !base3KeyRouteActive(p.World) || p.World.Goal != "reach_level_exit" || p.World.Geometry == nil ||
		!s.OnGround || s.Health <= 0 || p.jump != nil || p.elevator != nil ||
		x < 1004 || x > 1168 || y < 28 || y > 141 || z < -434 || z > -421 ||
		(y > 37 && x < 1090) {
		return cmd, false
	}
	// The first AAS point heads towards the exposed edge. Approach the
	// next tread diagonally, then follow it west before yielding to AAS.
	target := quake.Vec3{1000, 32, -423.875}
	speed := 100.0
	switch {
	case y > 89:
		target = quake.Vec3{1155, 85, -423.875}
	case y > 72:
		target = quake.Vec3{1155, 70, -431.875}
	case y > 37:
		target = quake.Vec3{1126, 32, -431.875}
	default:
		speed = 180
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "base3_key_ledge_rejoin", speed)
}

// On the upper key deck, a wall-clipped retreat can leave the learned policy
// firing in place while a parasite closes. Find supported lateral movement.
func (p *Planner) base3KeyParasiteRetreat(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	if !base3KeyRouteActive(p.World) || !s.OnGround || s.Health <= 0 ||
		math.Abs(s.Self[2]+231.875) > 4 || p.elevator != nil || p.jump != nil ||
		!p.World.Geometry.HasCollision() || math.Hypot(float64(cmd.Forward), float64(cmd.Side)) > 64 {
		return cmd
	}
	switch p.World.Command.MoveLimitReason {
	case "static_hull_blocked", "static_hull_component_clipped", "no_ground_support", "unsupported_motion_guard":
	default:
		return cmd
	}
	profile := combatSpacing(s)
	if profile == nil || !profile.NeedSpace || profile.Enemy != "monster_parasite" {
		return cmd
	}
	for _, enemy := range s.Enemies {
		if enemy.ID == profile.Target && math.Abs(enemy.Origin[2]-s.Self[2]) <= 24 {
			move, _ := p.supportedMeleeRetreat(s, cmd, enemy, 240, "base3_key_parasite_retreat")
			return move
		}
	}
	return cmd
}

// On exposed sections of the key route, slow combat movement before its
// momentum can carry the player over an edge into the room below.
func (p *Planner) base3KeyLedgeBrake(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	g := p.World.Geometry
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	stairs := x >= -8 && x <= 168 && y >= 376 && y <= 640 && z >= -740 && z <= -606
	lowerEdge := z >= -486 && z <= -468 &&
		(x >= 535 && x <= 900 && y >= -850 && y <= -700 ||
			x >= 830 && x <= 930 && y >= -1075 && y <= -990)
	upperEdge := math.Abs(z+231.875) <= 2 &&
		(x >= 635 && x <= 785 && y >= -670 && y <= -575 ||
			x >= 730 && x <= 910 && y >= 80 && y <= 275)
	keyRoute := base3KeyRouteActive(p.World) || s.Map == "base3" && s.Teammate == nil &&
		p.World.Campaign != nil && p.World.Campaign.State == "activate_base3_key_gate"
	if !keyRoute || !s.OnGround || s.Health <= 0 ||
		(!stairs && !lowerEdge && !upperEdge) ||
		cmd.Up > 0 || !g.MovementComplete() || p.jump != nil || p.elevator != nil {
		return cmd
	}
	return p.checkedCombatLedgeMove(s, cmd, !stairs, "base3_key_ledge_brake")
}

func (p *Planner) checkedCombatLedgeMove(s quake.Snapshot, cmd quake.UserCmd, checkCoast bool, source string) quake.UserCmd {
	g := p.World.Geometry
	step := func(from quake.Snapshot, candidate quake.UserCmd) (quake.Snapshot, bool) {
		estimate := predictCombatGroundStep(from, candidate)
		if estimate == nil {
			return from, false
		}
		ducked := candidate.Up < 0
		slide, ok := g.StepSlidePlayerWithEntities(from.Self, estimate.Velocity, float64(candidate.Msec)/1000,
			ducked, from.Movers, from.CollisionBodies)
		if !ok {
			return from, false
		}
		foot := slide.Position
		// Native pmove loses grounded control before falling even one riser.
		// Use a small margin for network quantization around its 0.25 probe.
		foot[2] -= .5
		floor := g.TracePlayerWithEntities(slide.Position, foot, ducked, from.Movers, nil)
		from.Self, from.SelfVelocity, from.Ducked = slide.Position, slide.Velocity, ducked
		return from, floor.Valid && !floor.StartSolid && floor.Fraction < 1 && floor.Normal[2] >= .7
	}
	safe := func(candidate quake.UserCmd) bool {
		next, ok := step(s, candidate)
		if !ok || !checkCoast {
			return ok
		}
		// At the broad approach a neutral command may still carry the bot
		// across the edge. Reserve the next two deceleration steps.
		candidate.Forward, candidate.Side = 0, 0
		next, ok = step(next, candidate)
		if !ok {
			return false
		}
		_, ok = step(next, candidate)
		return ok
	}
	if safe(cmd) {
		return cmd
	}
	half := cmd
	half.Forward, half.Side = half.Forward/2, half.Side/2
	neutral := cmd
	neutral.Forward, neutral.Side = 0, 0
	brake := worldMove(cmd, s, -s.SelfVelocity[0], -s.SelfVelocity[1],
		math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1])*.4, true)
	for _, candidate := range []quake.UserCmd{half, neutral, brake} {
		if candidate != cmd && safe(candidate) {
			p.World.Command.MoveSource = source
			return candidate
		}
	}
	return cmd
}

// The portal's west edge leads directly into the wall when approached from
// the north. Follow the open side of the hallway before taking the turn.
func (p *Planner) base3KeyHallCorner(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	_, gateOpen := p.campaignOpenedDoors[43]
	returnRoute := s.Map == "base3" && s.Teammate == nil && gateOpen && d != nil &&
		d.State == "approach_exit" && d.Exit != nil && d.Exit.Model == 35
	if !(base3KeyRouteActive(p.World) || returnRoute) || !s.OnGround || s.Health <= 0 || p.World.Geometry == nil ||
		len(p.World.Route) == 0 || p.World.Route[0].ToArea != 523 || p.World.Route[0].Kind != 2 ||
		s.Self[0] < 1106 || s.Self[0] > 1152 || s.Self[1] < 1370 || s.Self[1] > 1510 || math.Abs(s.Self[2]+807.875) > 2 {
		return cmd, false
	}
	dx, dy := 0.0, -1.0
	if s.Self[0] < 1134 {
		dx, dy = 1, 0
	}
	move := worldMove(cmd, s, dx, dy, 100, cmd.Buttons&1 != 0)
	probe := move
	probe.Msec = max(100, move.Msec)
	if !p.ware1GroundMoveClear(s, probe, s.Movers) {
		return cmd, false
	}
	p.World.Command.MoveSource = "base3_key_hall_corner"
	return move, true
}

// On this side of the corridor the AAS swim reach starts beneath a ramp.
// Follow the shallows around it to the paired landing on the west bank.
func (p *Planner) base3KeyShallowWater(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g := p.World.Geometry
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !base3KeyRouteActive(p.World) || s.Health <= 0 || !g.HasCollision() ||
		x < 902 || x > 992 || y < 931 || y > 987 || z < -891 || z > -864 ||
		len(p.World.Route) == 0 {
		return cmd, false
	}
	next := p.World.Route[0]
	if next.ToArea != 1114 && next.ToArea != 1101 && next.ToArea != 1100 {
		return cmd, false
	}
	foot := s.Self
	foot[2] -= 23
	if contents, ok := g.StaticPointContents(foot); !ok || contents&32 == 0 || contents&24 != 0 {
		return cmd, false
	}
	target := quake.Vec3{944, 964, z}
	if x <= 948 && y >= 956 {
		target = quake.Vec3{896, 972, z}
	}
	dx, dy := target[0]-x, target[1]-y
	distance := math.Hypot(dx, dy)
	if distance < 3 {
		return cmd, false
	}
	probe := s.Self
	probe[0] += dx * min(24, distance) / distance
	probe[1] += dy * min(24, distance) / distance
	path := g.TracePlayerWithEntities(s.Self, probe, false, s.Movers, s.CollisionBodies)
	if !path.Valid || path.StartSolid || path.Fraction < 1 ||
		g.PlayerTouchesHazard(probe) || g.LaserMoveHazardExcept(s.Self, probe, p.laserOffOrigins(s.Frame)) {
		return cmd, false
	}
	move := worldMove(cmd, s, dx, dy, min(100, 8*distance), true)
	move.Up = 0
	p.World.Command.MoveSource = "base3_key_shallow_water"
	return move, true
}

// Combat can push the bot to the upper deck's north lip, where the nearest
// navigation reach belongs to the lower floor. Rejoin the upper deck.
func (p *Planner) rejoinBase3KeyDeck(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g := p.World.Geometry
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !base3KeyRouteActive(p.World) || !s.OnGround || s.Health <= 0 || p.Nav == nil || g == nil ||
		x < 260 || x > 318 || y < -320 || y > -292 || math.Abs(z+231.875) > 2 ||
		len(p.World.Route) == 0 || p.World.Route[0].Position[2] > z-100 {
		return cmd, false
	}
	target := quake.Vec3{x, -336, z}
	if _, ok := g.GroundDrop(target, .5); !ok || !g.PlayerMoveClear(s.Self, target) {
		return cmd, false
	}
	route, ok := p.Nav.Route(target, p.goalPoint)
	if !ok || len(route) == 0 || math.Abs(route[0].Position[2]-z) > 16 {
		return cmd, false
	}
	move := worldMove(cmd, s, 0, -1, 100, true)
	probe := move
	probe.Msec = max(100, move.Msec)
	if !p.ware1GroundMoveClear(s, probe, s.Movers) {
		return cmd, false
	}
	p.routeKnown = false
	p.World.Command.MoveSource = "base3_key_deck_rejoin"
	return move, true
}

func (p *Planner) rejoinBase3EastKeyShelf(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d, g := p.World.Campaign, p.World.Geometry
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "base3" || !p.campaignActive(s) || d == nil || d.State != "collect_base3_blue_key" ||
		p.World.Navigation != "unreachable" || !s.OnGround || s.Health <= 0 ||
		p.Nav == nil || g == nil || p.jump != nil || p.elevator != nil || campaignConfirmedThreat(s) ||
		x < 848 || x > 860 || y < -118 || y > -57 || math.Abs(z+231.875) > 2 {
		return cmd, false
	}
	// This strip has an AAS area without a route onward. A short step
	// west stays on the same floor and rejoins the connected gallery.
	target := quake.Vec3{x - 20, y, z}
	if area := p.Nav.ExactAreaFor(target); area != 1851 {
		return cmd, false
	}
	if route, ok := p.Nav.Route(target, p.goalPoint); !ok || len(route) == 0 {
		return cmd, false
	}
	move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "base3_east_key_shelf_rejoin", 100)
	if ok {
		p.routeKnown = false
	}
	return move, ok
}

// The AAS exit marker for lift 37 is above the walkable deck. Confirm the
// actual deck contact and replace the old ride with a route from that floor.
func (p *Planner) base3KeyLiftLandingRoute(s quake.Snapshot, ride *elevatorRide) ([]quake.Waypoint, bool) {
	if !base3KeyRouteActive(p.World) || ride.model != 37 || !s.OnGround || s.Health <= 0 ||
		p.Nav == nil || p.World.Geometry == nil || math.Abs(s.Self[2]+231.875) > 2 ||
		quake.Horizontal(s.Self, ride.exit) > 112 ||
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

// Picking up the key raises the floor underneath it, leaving the bot on
// a mover outside the static navigation areas. Step onto the south deck.
func (p *Planner) leaveBase3KeyPlatform(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g := p.World.Geometry
	d := p.World.Campaign
	if s.Map != "base3" || s.Teammate != nil || !s.OnGround || s.Health <= 0 ||
		d == nil || d.State != "activate_base3_key_gate" || p.Nav == nil || g == nil ||
		math.Abs(s.Self[2]+261.875) > 2 || p.World.Navigation == "ready" {
		return cmd, false
	}
	model, ok := g.Model(20)
	if !ok {
		return cmd, false
	}
	for _, mover := range s.Movers {
		if mover.Model != 20 || mover.Origin != (quake.Vec3{0, 0, 50}) {
			continue
		}
		target := quake.Vec3{(model.Min[0] + model.Max[0]) / 2, model.Min[1] - 24, s.Self[2]}
		distance := quake.Horizontal(s.Self, target)
		if math.Abs(target[0]-s.Self[0]) > 36 || s.Self[1] > model.Max[1]+16 || distance < 2 || distance > 92 {
			return cmd, false
		}
		drop, supported := g.GroundDrop(target, 8)
		if !supported || g.LaserMoveHazardExcept(s.Self, target, p.laserOffOrigins(s.Frame)) {
			return cmd, false
		}
		target[2] -= drop - .25
		if _, ok := p.Nav.Route(target, p.goalPoint); !ok {
			return cmd, false
		}
		move := worldMove(cmd, s, target[0]-s.Self[0], target[1]-s.Self[1], min(100, distance*8), true)
		probe := move
		probe.Msec = max(100, move.Msec)
		if p.ware1GroundMoveClear(s, probe, s.Movers) {
			p.World.Command.MoveSource = "base3_blue_key_platform_exit"
			return move, true
		}
		return cmd, false
	}
	return cmd, false
}

// On the way back from the key, the lower waypoint can lie directly under
// the rider. Clear the lift so its occupancy trigger lets it descend.
func (p *Planner) leaveBase3ReturnLift(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g := p.World.Geometry
	d := p.World.Campaign
	if s.Map != "base3" || s.Teammate != nil || !s.OnGround || s.Health <= 0 ||
		d == nil || d.State != "activate_base3_key_gate" || g == nil ||
		math.Abs(s.Self[2]+231.875) > 2 || s.Self[1] < 260 || s.Self[1] > 392 ||
		len(p.World.Route) == 0 || p.World.Route[0].Position[2] > s.Self[2]-150 ||
		quake.Horizontal(s.Self, p.World.Route[0].Position) > 110 {
		return cmd, false
	}
	for _, mover := range s.Movers {
		if mover.Model != 37 || mover.Origin != (quake.Vec3{}) {
			continue
		}
		if _, ok := g.MoverFooting(mover, s.Self, .5); !ok {
			return cmd, false
		}
		// Near the east wall, the straight south exit crosses the jamb.
		// Aim through the middle of the opening while still on the deck.
		to := quake.Vec3{min(s.Self[0], 864), 259, s.Self[2]}
		if _, ok := g.GroundDrop(to, .5); !ok || !g.PlayerMoveClear(s.Self, to) {
			return cmd, false
		}
		move := worldMove(cmd, s, to[0]-s.Self[0], to[1]-s.Self[1], 100, true)
		probe := move
		probe.Msec = max(100, move.Msec)
		if p.ware1GroundMoveClear(s, probe, s.Movers) {
			p.routeKnown = false
			p.World.Command.MoveSource = "base3_return_lift_clear"
			return move, true
		}
	}
	return cmd, false
}

// The ramp at the key gate lies above the lower AAS floor. Walk along
// the ramp until the planner can route from the upper area.
func (p *Planner) rejoinBase3KeyGateRamp(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g, d := p.World.Geometry, p.World.Campaign
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "base3" || s.Teammate != nil || d == nil || d.State != "activate_base3_key_gate" ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 ||
		p.Nav == nil || !g.MovementComplete() || x < 1488 || x >= 1518 || y < 176 || y > 183 ||
		math.Abs(z+458.75) > 2 {
		return cmd, false
	}
	landing := quake.Vec3{1524, y, z}
	below := landing
	below[2] -= 4
	movers := p.campaignDoorMovers(s)
	path := g.TracePlayerWithEntities(s.Self, landing, false, movers, s.CollisionBodies)
	floor := g.TracePlayerWithEntities(landing, below, false, movers, nil)
	if !path.Valid || path.StartSolid || path.Fraction < 1 ||
		!floor.Valid || floor.StartSolid || floor.Fraction >= 1 || floor.Normal[2] < .7 ||
		g.PlayerTouchesHazard(landing) || g.LaserMoveHazard(s.Self, landing) {
		return cmd, false
	}
	landing = floor.End
	landing[2] += .125
	if _, ok := p.campaignDependencyNavigator(s).Route(landing, p.goalPoint); !ok {
		return cmd, false
	}
	move := worldMove(cmd, s, 1, 0, 100, cmd.Buttons&1 != 0)
	move.Up = 0
	probe := move
	probe.Msec = max(100, move.Msec)
	if !p.ware1GroundMoveClear(s, probe, movers) {
		return cmd, false
	}
	p.routeKnown = false
	p.World.Command.MoveSource = "base3_key_gate_ramp_rejoin"
	return move, true
}

// Reposition on the key route when the hull guard cancels learned movement.
// Keep the policy's aim and trigger decision throughout the step.
func (p *Planner) base3KeyRouteCombatStep(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	if s.Map != "base3" || p.World.Campaign == nil {
		return cmd
	}
	if base3OpenedKeyExit(p.World) && (p.World.Goal == "reach_level_exit" || p.World.Goal == "recover_health") {
		return p.checkedBlockedCombatRouteStep(s, cmd, "base3_open_gate_combat_step")
	}
	if p.World.Campaign.State == "activate_base3_key_gate" && p.World.Goal == "reach_level_exit" {
		return p.checkedBlockedCombatRouteStep(s, cmd, "base3_key_return_combat_step")
	}
	if p.World.Campaign.State != "collect_base3_blue_key" {
		return cmd
	}
	if p.World.Goal == "recover_health" && s.Health <= 40 {
		return p.checkedBlockedCombatRouteStep(s, cmd, "base3_health_route_combat_step")
	}
	return p.checkedBlockedCombatRouteStep(s, cmd, "base3_key_route_combat_step")
}

func (p *Planner) checkedBlockedCombatRouteStep(s quake.Snapshot, cmd quake.UserCmd, source string) quake.UserCmd {
	recovering := s.Map == "base3" && p.World.Goal == "recover_health" && s.Health <= 40
	returning := base3OpenedKeyExit(p.World) ||
		s.Map == "base3" && p.World.Goal == "reach_level_exit" && p.World.Campaign != nil &&
			p.World.Campaign.State == "activate_base3_key_gate"
	reason := p.World.Command.MoveLimitReason
	blocked := reason == "static_hull_blocked" ||
		(recovering || returning) && (reason == "no_ground_support" || reason == "unsupported_motion_guard")
	if s.Teammate != nil || s.Health <= 0 || !s.OnGround ||
		!blocked || cmd.Forward != 0 || cmd.Side != 0 ||
		p.World.Geometry == nil || p.jump != nil || p.elevator != nil || len(p.World.Route) == 0 {
		return cmd
	}
	waypoint := p.World.Route[0]
	dx, dy := waypoint.Position[0]-s.Self[0], waypoint.Position[1]-s.Self[1]
	distance := math.Hypot(dx, dy)
	limit := 96.0
	if recovering || returning {
		// A walking reach may be long. Authorize only the next move
		// against the current hull, its support, and observed threats.
		limit = 280
	}
	if waypoint.Kind != 2 || math.Abs(waypoint.Position[2]-s.Self[2]) > 2 || distance < 8 || distance > limit {
		return cmd
	}
	move := worldMove(cmd, s, dx, dy, 100, true)
	move.Up = min(0, move.Up)
	probe := move
	probe.Msec = max(100, move.Msec)
	step := predictCombatGroundStep(s, probe)
	if step == nil || dx*step.Displacement[0]+dy*step.Displacement[1] <= 0 {
		return cmd
	}
	end := s.Self
	end[0] += step.Displacement[0]
	end[1] += step.Displacement[1]
	for _, enemy := range s.Enemies {
		if enemy.ClearShot == nil || !*enemy.ClearShot {
			continue
		}
		before := quake.Distance(s.Self, enemy.Origin)
		if before < 200 && (!recovering || quake.Distance(end, enemy.Origin) < before-2) {
			return cmd
		}
	}
	g := p.World.Geometry
	if !p.ware1GroundMoveClear(s, probe, s.Movers) {
		// Network snapping can put a grounded origin just inside a wall.
		// Accept only a sweep out of the overlap to clear, supported ground.
		ducked := move.Up < 0
		path := g.TracePlayerWithEntities(s.Self, end, ducked, s.Movers, s.CollisionBodies)
		foot := end
		foot[2] -= .5
		support := g.TracePlayerWithEntities(end, foot, ducked, s.Movers, s.CollisionBodies)
		if !path.Valid || !path.StartSolid || path.AllSolid || path.Fraction < 1 ||
			!support.Valid || support.StartSolid || support.Fraction == 1 || support.Normal[2] < .7 {
			return cmd
		}
	}
	if g.LaserMoveHazardExcept(s.Self, end, p.laserOffOrigins(s.Frame)) || g.PlayerTouchesHazard(end) {
		return cmd
	}
	p.World.Command.MoveSource = source
	return move
}
