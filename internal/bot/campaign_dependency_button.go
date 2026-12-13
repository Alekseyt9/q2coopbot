package bot

import (
	"math"
	"os"

	"q2coopbot/internal/quake"
)

func (p *Planner) bunk1ButtonDependency(s quake.Snapshot, model int, mover quake.Mover) *CampaignDependency {
	if s.Map != "bunk1" || p.Nav == nil || os.Getenv("Q2_BUNK1_WARE1_BUTTON") != "1" {
		return nil
	}
	if (model == 99 || model == 112 || model == 143) && !bunk1ReturnEnabled() {
		return nil
	}
	g := p.World.Geometry
	activation, ok := bunk1ButtonActivation(g, model)
	if !ok {
		return nil
	}
	return p.campaignTouchButtonDependency(s, mover, activation, model == 93 || model == 99 || model == 112 || model == 143)
}

func (p *Planner) campaignTouchButtonDependency(s quake.Snapshot, mover quake.Mover, activation quake.Activation, requireContact bool) *CampaignDependency {
	g := p.World.Geometry
	bounds, ok := g.TouchBounds(activation.Trigger)
	if !ok {
		return nil
	}
	d := &CampaignDependency{
		State: "approach_activation", DoorModel: mover.Model, initial: mover.Origin, started: s.Frame,
		Activation: activation,
	}
	probe := *p
	probe.campaignDependency = d
	nav := probe.campaignDependencyNavigator(s)
	x, y, z := (bounds.Min[0]+bounds.Max[0])/2, (bounds.Min[1]+bounds.Max[1])/2, bounds.Max[2]+32
	best := math.Inf(1)
	for _, goal := range []quake.Vec3{{x, bounds.Max[1] + 30, z}, {x, bounds.Min[1] - 30, z}, {bounds.Min[0] - 30, y, z}, {bounds.Max[0] + 30, y, z}} {
		for _, height := range []float64{z, s.Self[2] + 2} {
			goal[2] = height
			drop, grounded := g.GroundDrop(goal, 96)
			if !grounded {
				continue
			}
			goal[2] += .25 - drop
			if goal[2]+32 <= bounds.Min[2] || goal[2]-24 >= bounds.Max[2] ||
				!g.PlayerMoveClear(goal, goal) || !g.MoverHullClear(mover, goal, goal) {
				continue
			}
			if requireContact {
				// Require a clear approach to actual hull contact before
				// choosing the shortest route to a recessed button.
				contact := goal
				for axis := 0; axis < 2; axis++ {
					contact[axis] = max(bounds.Min[axis]-15, min(bounds.Max[axis]+15, goal[axis]))
				}
				if !g.PlayerMoveClear(goal, contact) {
					continue
				}
			}
			if route, reachable := nav.Route(s.Self, goal); reachable {
				if cost := routeLength(s.Self, route, goal); cost < best {
					best, d.Goal = cost, goal
				}
			}
		}
	}
	if math.IsInf(best, 1) {
		return nil
	}
	return d
}

func bunk1ButtonActivation(g *quake.MapInfo, model int) (quake.Activation, bool) {
	switch model {
	case 99:
		var bridge, button quake.MapEntity
		for _, entity := range g.Entities {
			switch {
			case entity.Model == model && entity.Class == "func_door":
				bridge = entity
			case entity.Model == 98 && entity.Class == "func_button" && entity.Health == 0:
				button = entity
			}
		}
		if bridge.Model != 0 && button.Model != 0 && bridge.TargetName != "" && bridge.TargetName == button.Target {
			return quake.Activation{Trigger: button, Chain: []quake.MapEntity{button, bridge}}, true
		}
	case 112:
		var lift, button, relay quake.MapEntity
		for _, entity := range g.Entities {
			switch {
			case entity.Model == model && entity.Class == "func_door":
				lift = entity
			case entity.Model == 111 && entity.Class == "func_button" && entity.Health == 0:
				button = entity
			case entity.Class == "trigger_relay" && entity.TargetName == "t82" && entity.Target == "t83":
				relay = entity
			}
		}
		if lift.Model != 0 && button.Model != 0 && relay.TargetName != "" && relay.TargetName == button.Target && relay.Target == lift.TargetName {
			return quake.Activation{Trigger: button, Chain: []quake.MapEntity{button, relay, lift}}, true
		}
	case 93:
		var wall, button, relay quake.MapEntity
		for _, entity := range g.Entities {
			switch {
			case entity.Model == model && entity.Class == "func_explosive":
				wall = entity
			case entity.Model == 94 && entity.Class == "func_button" && entity.Health == 0 && entity.TargetName == "":
				button = entity
			case entity.Class == "trigger_relay" && entity.TargetName == "t99" && entity.Target == "t19":
				relay = entity
			}
		}
		if button.Model != 0 && wall.Model != 0 && relay.TargetName != "" && relay.TargetName == button.Target && wall.TargetName == relay.Target {
			return quake.Activation{Trigger: button, Chain: []quake.MapEntity{button, relay, wall}}, true
		}
	case 100, 143:
		buttonModel := 104
		if model == 143 {
			buttonModel = 123
		}
		var platform, button quake.MapEntity
		for _, entity := range g.Entities {
			switch {
			case entity.Model == model && entity.Class == "func_plat":
				platform = entity
			case entity.Model == buttonModel && entity.Class == "func_button" && entity.Health == 0 && entity.TargetName == "":
				button = entity
			}
		}
		if platform.TargetName != "" && platform.TargetName == button.Target {
			return quake.Activation{Trigger: button, Chain: []quake.MapEntity{button, platform}}, true
		}
	case 125, 135:
		button, action, ok := g.ButtonForDoor(model)
		if ok && action == "touch" && button.Model == 126 {
			return quake.Activation{Trigger: button, Chain: g.ButtonDoorChain(button.Model, model)}, true
		}
	case 124, 134:
		// Native Use on a disabled trigger_multiple only enables its touch
		// volume. Keep the enabled trigger as a separate step in the chain.
		var button, trigger quake.MapEntity
		var doorName string
		for _, entity := range g.Entities {
			switch {
			case entity.Model == model && entity.Class == "func_door":
				doorName = entity.TargetName
			case entity.Model == 115 && entity.Class == "func_button" && entity.Health == 0 && entity.TargetName == "":
				button = entity
			case entity.Model == 7 && entity.Class == "trigger_multiple" && entity.SpawnFlags&6 == 4:
				trigger = entity
			}
		}
		if button.Model != 0 && trigger.Model != 0 && doorName != "" &&
			button.Target != "" && button.Target == trigger.TargetName && trigger.Target == doorName {
			return quake.Activation{Trigger: button, Chain: []quake.MapEntity{button, trigger}}, true
		}
	}
	return quake.Activation{}, false
}

func (p *Planner) bunk1ExplosiveBlock(s quake.Snapshot, dx, dy float64) int {
	if s.Map != "bunk1" || p.campaignDestination != "ware1" || p.World.Geometry == nil || os.Getenv("Q2_BUNK1_WARE1_BUTTON") != "1" {
		return 0
	}
	distance := math.Hypot(dx, dy)
	if distance < 1 {
		return 0
	}
	to := quake.Vec3{s.Self[0] + dx/distance*40, s.Self[1] + dy/distance*40, s.Self[2]}
	for _, mover := range s.Movers {
		if mover.Model == 93 && (!mover.SolidKnown || mover.Solid != 0) && !p.World.Geometry.MoverHullClear(mover, s.Self, to) {
			return mover.Model
		}
	}
	return 0
}

func confirmBunk1SolidGone(s quake.Snapshot, d *CampaignDependency) bool {
	if s.Map != "bunk1" {
		return false
	}
	for _, mover := range s.Movers {
		if mover.Model == d.DoorModel {
			if mover.SolidKnown && mover.Solid == 0 {
				return d.ButtonMoved
			}
			at := s.Self
			d.lastSolidAt = &at
			return false
		}
	}
	// A missing brush can simply be outside PVS. Verify its removal from
	// the original probe or from the same observation point after activation.
	return d.ButtonMoved && (d.DoorModel == 93 && quake.Distance(s.Self, d.ProbeFrom) <= 24 ||
		d.lastSolidAt != nil && quake.Distance(s.Self, *d.lastSolidAt) <= 2)
}

func (p *Planner) resolveBunk1LiftWait(s quake.Snapshot, platform quake.Mover) bool {
	// The pit floor is eight units lower under the raised spawn lift than
	// on the adjacent landing by its call button.
	spawnLift := platform.Model == 143 && bunk1ReturnEnabled() && math.Abs(s.Self[2]+103.875) <= 9
	if platform.Model != 100 && !spawnLift || p.campaignDestination != "ware1" || !p.campaignActive(s) ||
		p.World.Goal != "reach_level_exit" || !s.OnGround ||
		p.campaignDependency != nil || s.Frame < p.campaignDependencyRetry ||
		os.Getenv("Q2_BUNK1_WARE1_BUTTON") != "1" {
		return false
	}
	if platform.Model == 100 && os.Getenv("Q2_BUNK1_LIFT_BYPASS") == "1" {
		if _, ok := p.bunk1RouteWithoutLift(s, p.goalPoint); ok {
			p.bunk1AvoidLift = true
			p.elevator = nil
			p.routeKnown = false
			p.World.Elevator = "route_around_unavailable_lift"
			return true
		}
	}
	d := p.bunk1ButtonDependency(s, platform.Model, platform)
	if d == nil {
		return false
	}
	if _, ok := p.Nav.Route(d.Goal, s.Self); !ok {
		lower := s
		lower.Self = d.Goal
		if p.bunk1ReturnDependency(lower) == nil {
			return false
		}
	}
	// Any confirmed platform motion releases the button objective, unlike a
	// door opening which also needs a passable path. The elevator controller
	// then waits for the platform to reach the lower stop before boarding.
	d.ProbeFrom, d.ProbeTo = s.Self, s.Self
	p.campaignDependency = d
	p.elevator = nil
	p.routeKnown = false
	return true
}

func (p *Planner) bunk1RouteWithoutLift(s quake.Snapshot, goal quake.Vec3) ([]quake.Waypoint, bool) {
	if s.Map != "bunk1" || p.Nav == nil {
		return nil, false
	}
	nav := *p.Nav
	nav.Edges = make([][]quake.Edge, len(p.Nav.Edges))
	g := p.World.Geometry
	var walls []quake.Mover
	var hatch quake.Mover
	if g != nil {
		for _, entity := range g.Entities {
			// These permanent campaign walls are absent from this AAS graph.
			permanentWall := p.bunk1ExplosiveCleared && (entity.Model == 8 || entity.Model == 9) ||
				p.bunk1LavaBridgeCrossed && (entity.Model == 5 || entity.Model == 6) || p.bunk1PoolGateReady()
			if permanentWall && entity.Class == "func_wall" && entity.TargetName == "" && entity.SpawnFlags&7 == 0 {
				walls = append(walls, quake.Mover{Model: entity.Model, Origin: entity.Origin, Angles: entity.Angles})
			}
			if p.bunk1ExplosiveCleared && entity.Model == 27 && entity.Class == "func_door_rotating" && entity.TargetName == "t161" {
				hatch = quake.Mover{Model: entity.Model, Origin: entity.Origin, Angles: entity.Angles}
			}
		}
		for _, mover := range s.Movers {
			if hatch.Model != 0 && mover.Model == hatch.Model {
				hatch = mover
				break
			}
		}
	}
	for i, edges := range p.Nav.Edges {
		for _, edge := range edges {
			if edge.Model == 100 || !bunk1PermanentWallsClear(g, walls, edge) {
				continue
			}
			if hatch.Model != 0 && !bunk1LadderHatchClear(g, hatch, nav.Areas[i].Min[2], edge) {
				continue
			}
			nav.Edges[i] = append(nav.Edges[i], edge)
		}
	}
	return nav.Route(s.Self, goal)
}

func bunk1LadderHatchClear(g *quake.MapInfo, hatch quake.Mover, areaFloor float64, edge quake.Edge) bool {
	if !g.MoverHullClear(hatch, edge.Start, edge.End) {
		return false
	}
	if edge.Kind != 6 {
		return true
	}
	// A ladder area can span several floors. Also sweep the unlisted climb
	// from its bottom to the start of the actual AAS reach.
	bottom := edge.Start
	bottom[2] = min(bottom[2], areaFloor+.125)
	return g.MoverHullClear(hatch, bottom, edge.Start)
}

func bunk1PermanentWallsClear(g *quake.MapInfo, walls []quake.Mover, edge quake.Edge) bool {
	for _, wall := range walls {
		if !g.MoverHullClear(wall, edge.Start, edge.End) {
			return false
		}
	}
	return true
}

func (p *Planner) campaignButtonVerificationPoint(s quake.Snapshot, d *CampaignDependency) quake.Vec3 {
	if d.Activation.Trigger.Model == 115 && len(d.Activation.Chain) == 2 {
		if bounds, ok := p.World.Geometry.TouchBounds(d.Activation.Chain[1]); ok {
			center := quake.Vec3{}
			for i := range center {
				center[i] = (bounds.Min[i] + bounds.Max[i]) / 2
			}
			exit := quake.MapExit{Min: bounds.Min, Max: bounds.Max, Center: center}
			if point, ok := p.campaignExitContact(exit, s.Self); ok {
				return point
			}
		}
	}
	return d.ProbeFrom
}

// Only the selected button is excluded from the hull sweep. Its native
// collision must still execute so that the server presses the button.
func (p *Planner) campaignDependencyButtonCommand(cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.campaignDependency
	s := p.World.Snapshot
	if d != nil && d.ButtonMoved && d.DoorModel == 63 && bunk1RouteButtonDoor(s, d) && p.campaignDestination == "ware1" &&
		s.OnGround && s.Health > 0 && s.Teammate == nil && p.jump == nil && p.elevator == nil && s.Frame-d.buttonMovedAt > 12 &&
		quake.Distance(s.Self, bunk1CrateLiftButtonStand) < 24 && bunk1DoorPairClosed(s, 63) {
		for _, button := range s.Movers {
			if button.Model != 65 || !button.SolidKnown || button.Solid != 31 {
				continue
			}
			// Contact with the partly returned button can pin it halfway
			// after the doors close. Give it room to reset, then require a
			// fresh press. Never count that motion as a passable door.
			if button.Origin == (quake.Vec3{}) {
				d.ButtonMoved = false
				d.buttonMovedAt = 0
				break
			}
			if button.Origin == (quake.Vec3{4, 0, 0}) && s.Self[0] > -1567 && cmd.Msec == 100 && p.World.Geometry.MovementComplete() {
				move := worldMove(cmd, s, -1, 0, 110, true)
				move.Up = 0
				next, why := p.World.Geometry.ForecastDryStep(s, move)
				if why == "" && next.OnGround && next.Self[0] < s.Self[0]-4 && math.Abs(next.Self[2]-s.Self[2]) < 1 &&
					!p.World.Geometry.PlayerTouchesHazard(next.Self) {
					return move, true
				}
			}
			break
		}
	}
	if d != nil && d.DoorModel == 106 && d.Activation.Trigger.Model == 104 && d.ButtonMoved && ware1CubeTrial(s) {
		return p.ware1EnterReturnAirlock(s, cmd)
	}
	if d != nil && d.DoorModel == 95 && !d.ButtonMoved && d.Activation.Trigger.Model == 100 && ware1CubeTrial(s) {
		return p.ware1TouchShortcutButton(s, cmd)
	}
	if d != nil && d.DoorModel == 98 && ware1CubeTrial(s) && campaignConfirmedThreat(s) {
		return cmd, false
	}
	if d == nil || d.ButtonMoved || d.Activation.Trigger.Class != "func_button" || d.Activation.Trigger.Health > 0 ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 ||
		p.jump != nil || p.elevator != nil || quake.Horizontal(s.Self, d.Goal) > 30 ||
		math.Abs(s.Self[2]-d.Goal[2]) > 4 {
		return cmd, false
	}
	return p.campaignTouchButtonCommand(s, cmd, d.Activation.Trigger, false)
}

func (p *Planner) campaignTouchButtonCommand(s quake.Snapshot, cmd quake.UserCmd, button quake.MapEntity, checkHullSupport bool) (quake.UserCmd, bool) {
	g := p.World.Geometry
	bounds, ok := g.TouchBounds(button)
	if !ok {
		return cmd, false
	}
	dx := (bounds.Min[0]+bounds.Max[0])/2 - s.Self[0]
	dy := (bounds.Min[1]+bounds.Max[1])/2 - s.Self[1]
	move := worldMove(cmd, s, dx, dy, 40, true)
	move.Up = 0
	step := predictCombatGroundStep(s, move)
	if step == nil {
		return cmd, false
	}
	to := s.Self
	to[0] += step.Displacement[0]
	to[1] += step.Displacement[1]
	movers := make([]quake.Mover, 0, len(s.Movers))
	observed := false
	for _, mover := range s.Movers {
		if mover.Model == button.Model {
			observed = mover.Origin == button.Origin
			continue
		}
		movers = append(movers, mover)
	}
	if !observed {
		return cmd, false
	}
	trace := g.TracePlayerWithEntities(s.Self, to, false, movers, s.CollisionBodies)
	if !trace.Valid || trace.StartSolid || trace.Fraction < 1 ||
		g.LaserMoveHazard(s.Self, to) || g.PlayerTouchesHazard(to) {
		return cmd, false
	}
	if checkHullSupport {
		velocity := step.Velocity
		velocity[2] = -80
		if _, supported := p.bunk1SupportedRouteStep(s.Self, velocity, movers, s.CollisionBodies); !supported {
			return cmd, false
		}
	} else if g.GroundMoveHazardStep(p.Nav, s.Self, step.Displacement[0], step.Displacement[1], quake.Horizontal(s.Self, to)) != "" {
		return cmd, false
	}
	return move, true
}

func (p *Planner) campaignTouchButtonModel(s quake.Snapshot, cmd quake.UserCmd, model int, source string, checkHullSupport bool) (quake.UserCmd, bool) {
	for _, entity := range p.World.Geometry.Entities {
		if entity.Model == model && entity.Class == "func_button" && entity.Health == 0 {
			move, ok := p.campaignTouchButtonCommand(s, cmd, entity, checkHullSupport)
			if ok {
				p.World.Command.MoveSource = source
			}
			return move, ok
		}
	}
	return cmd, false
}

// The two leaves permanently slide in opposite directions. A diagonal
// probe from the original approach can still meet an opened leaf.
func (p *Planner) confirmBunk1DoorPair(s quake.Snapshot, d *CampaignDependency) bool {
	if s.Map != "bunk1" || d.Activation.Trigger.Class != "func_button" {
		return false
	}
	var negativeModel, positiveModel, axis int
	switch {
	case d.Activation.Trigger.Model == 126 && (d.DoorModel == 125 || d.DoorModel == 135):
		negativeModel, positiveModel = 125, 135
	case bunk1TriggerDoorPair(d):
		// The enabled floor trigger opens a pair that slides along Y.
		// A probe made during combat may still intersect a parked leaf.
		negativeModel, positiveModel, axis = 124, 134, 1
	default:
		return false
	}
	var negative, positive *quake.Mover
	for i := range s.Movers {
		mover := &s.Movers[i]
		switch {
		case mover.Model == negativeModel && mover.Origin[axis] <= -48:
			negative = mover
		case mover.Model == positiveModel && mover.Origin[axis] >= 48:
			positive = mover
		}
	}
	if negative == nil || positive == nil {
		return false
	}
	p.rememberCampaignDoor(*negative)
	p.rememberCampaignDoor(*positive)
	return true
}

func bunk1TriggerDoorPair(d *CampaignDependency) bool {
	return d.Activation.Trigger.Model == 115 && (d.DoorModel == 124 || d.DoorModel == 134)
}
