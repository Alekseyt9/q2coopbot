package bot

import (
	"math"
	"os"

	"q2coopbot/internal/quake"
)

type CampaignDependency struct {
	Parent             *CampaignDependency   `json:"parent,omitempty"`
	State              string                `json:"state"`
	DoorModel          int                   `json:"door_model"`
	Activation         quake.Activation      `json:"activation"`
	Goal               quake.Vec3            `json:"goal"`
	UnitConditions     []quake.UnitCondition `json:"unit_conditions,omitempty"`
	ProbeFrom          quake.Vec3            `json:"probe_from"`
	ProbeTo            quake.Vec3            `json:"probe_to"`
	ButtonMoved        bool                  `json:"button_moved,omitempty"`
	LiftBoarding       bool                  `json:"lift_boarding,omitempty"`
	LiftBoarded        bool                  `json:"lift_boarded,omitempty"`
	initial            quake.Vec3
	started            int
	lastSolidAt        *quake.Vec3
	bunk1DeckStage     int
	buttonMovedAt      int
	activationCombatAt int
}

func (d *CampaignDependency) deferActivationTimeoutDuringCombat(s quake.Snapshot) {
	bunker := d.DoorModel == 93 && bunk1CombatFirstTrial(s) && os.Getenv("Q2_BUNK1_WALL_COMBAT_GRACE") == "1"
	warehouse := d.DoorModel == 95 && ware1CubeTrial(s)
	if !bunker && !warehouse {
		return
	}
	if d.ButtonMoved || !campaignConfirmedThreat(s) {
		d.activationCombatAt = 0
		return
	}
	// Preserve the approach budget across observed consecutive combat frames.
	if elapsed := s.Frame - d.activationCombatAt; d.activationCombatAt > 0 && elapsed > 0 && elapsed <= 4 {
		d.started += elapsed
	}
	d.activationCombatAt = s.Frame
}

// Discover goals only after an observed named door actually blocks movement.
func (p *Planner) discoverCampaignDependency(s quake.Snapshot, dx, dy float64) {
	if !p.campaignActive(s) || p.World.Goal != "reach_level_exit" || p.campaignUnitTrip != nil || s.Frame < p.campaignDependencyRetry {
		return
	}
	g := p.World.Geometry
	model, reason := g.DoorMoveBlock(s.Movers, s.Self, dx, dy)
	if reason != "dynamic_door_blocked" {
		model = p.bunk1ExplosiveBlock(s, dx, dy)
		if model == 0 {
			return
		}
	}
	depth := 0
	for d := p.campaignDependency; d != nil; d = d.Parent {
		depth++
		if d.DoorModel == model {
			return
		}
	}
	if depth >= 4 {
		return
	}
	parent := p.campaignDependency
	if parent != nil && parent.State != "approach_activation" {
		return
	}
	var live *quake.Mover
	for _, mover := range s.Movers {
		if mover.Model == model {
			value := mover
			live = &value
			break
		}
	}
	if live == nil {
		return
	}
	conditions := p.campaignUnitConditions(model)
	best := math.Inf(1)
	selected := p.ware2LowerDoorButton(s, *live)
	if selected != nil {
		selected.Parent = parent
	}
	var activations []quake.Activation
	if selected == nil {
		activations = g.TouchActivationsForDoor(model)
	}
	for _, activation := range activations {
		bounds, _ := g.TouchBounds(activation.Trigger)
		exit := quake.MapExit{Min: bounds.Min, Max: bounds.Max, Center: quake.Vec3{(bounds.Min[0] + bounds.Max[0]) / 2, (bounds.Min[1] + bounds.Max[1]) / 2, (bounds.Min[2] + bounds.Max[2]) / 2}}
		at, ok := p.campaignExitContact(exit, s.Self)
		if !ok {
			continue
		}
		if cost := quake.Distance(s.Self, at); cost < best {
			best = cost
			selected = &CampaignDependency{Parent: parent, State: "approach_activation", DoorModel: model, Activation: activation, Goal: at, UnitConditions: conditions, initial: live.Origin, started: s.Frame}
		}
	}
	if selected == nil && parent == nil {
		selected = p.bunk1ButtonDependency(s, model, *live)
		if selected == nil && s.Map == "ware2" && model == 80 && p.ware2Power.unlocked {
			button, action, ok := g.ButtonForDoor(model)
			if ok && action == "touch" && button.Model == 75 {
				activation := quake.Activation{Trigger: button, Chain: g.ButtonDoorChain(button.Model, model)}
				selected = p.campaignTouchButtonDependency(s, *live, activation, true)
			}
		}
	}
	if selected == nil && len(conditions) > 0 && parent == nil {
		selected = &CampaignDependency{State: "unit_activation_required", DoorModel: model, UnitConditions: conditions, initial: live.Origin, started: s.Frame}
	}
	if selected != nil {
		p.campaignDependency = selected
		p.campaignDependency.ProbeFrom = s.Self
		end := s.Self
		if distance := math.Hypot(dx, dy); distance > 0 {
			end[0] += dx / distance * 40
			end[1] += dy / distance * 40
		}
		p.campaignDependency.ProbeTo = end
		p.routeKnown = false
	}
}

func (p *Planner) campaignDependencyGoal(s quake.Snapshot) (quake.Vec3, bool, bool) {
	d := p.campaignDependency
	if p.ware2LowerDoorSuperseded(s, d) {
		p.campaignDependency = nil
		p.routeKnown = false
		return quake.Vec3{}, false, false
	}
	if p.bunk1PitLiftSuperseded(s, d) {
		if p.button != nil && p.button.campaign && p.button.doorModel == d.DoorModel {
			p.button = nil
		}
		p.campaignDependency = nil
		p.routeKnown = false
		return quake.Vec3{}, false, false
	}
	if d == nil {
		d = p.ware1ReturnDoorDependency(s)
		if d == nil {
			d = p.ware1EastTrackDoorDependency(s)
		}
		if d == nil {
			d = p.bunk1ReturnDependency(s)
		}
		if d == nil {
			d = p.bunk1WallButtonOnRoute(s)
		}
		if d == nil {
			d = p.bunk1WallButtonFromDeck(s)
		}
		if d == nil {
			d = p.bunk1WallButtonAfterPanel(s)
		}
		if d == nil {
			d = p.bunk1ForcefieldDependency(s)
		}
		if d == nil {
			d = p.bunk1RouteButtonDependency(s)
		}
		if d == nil {
			d = p.ware2UpperExitDependency(s)
		}
		if d == nil {
			d = p.ware2ExitStairsDependency(s)
		}
		if d == nil {
			return quake.Vec3{}, false, false
		}
		p.campaignDependency = d
		p.routeKnown = false
	}
	explosiveCleared := d.DoorModel == 93 && confirmBunk1SolidGone(s, d)
	forcefieldCleared := d.DoorModel == 139 && bunk1ReturnEnabled() && confirmBunk1SolidGone(s, d)
	routeButtonActivated := p.bunk1RouteButtonConfirmed(s, d)
	if p.confirmBunk1DoorPair(s, d) || p.confirmWare1ReturnDoors(s, d) ||
		explosiveCleared || forcefieldCleared || routeButtonActivated ||
		ware2UpperExitCleared(s, d) || ware2ExitStairsReady(s, d) || securityGateOpened(s, d) {
		p.bunk1ExplosiveCleared = p.bunk1ExplosiveCleared || explosiveCleared
		p.bunk1CrateLiftOpened = p.bunk1CrateLiftOpened || routeButtonActivated && d.DoorModel == 63
		p.bunk1DescentDoorOpened = p.bunk1DescentDoorOpened || routeButtonActivated && d.DoorModel == 66
		p.bunk1PoolButtonPressed = p.bunk1PoolButtonPressed || routeButtonActivated && d.DoorModel == 107
		if routeButtonActivated {
			p.button = nil
			p.buttonCooldown = s.Frame + 30
		}
		if forcefieldCleared {
			p.bunk1ForcefieldCleared = true
			p.button = nil
		}
		p.campaignDependency = nil
		p.routeKnown = false
		return quake.Vec3{}, false, false
	}
	bunk1Return := s.Map == "bunk1" && bunk1ReturnEnabled()
	returnLift := bunk1Return && d.DoorModel == 112
	poolLift := bunk1Return && d.DoorModel == 79 && d.Activation.Trigger.Model == 80
	routeButton := bunk1RouteButtonDoor(s, d)
	for _, mover := range s.Movers {
		if bunk1Return && d.DoorModel == 99 && mover.Model == 99 && mover.Origin[1] > -247 {
			continue
		}
		if !returnLift && !poolLift && !routeButton && !(bunk1Return && bunk1TriggerDoorPair(d)) &&
			!ware1ReturnDoorPair(s, d) && !ware2ExitStairsTask(s, d) &&
			mover.Model == d.DoorModel && quake.Distance(mover.Origin, d.initial) > 1 && p.campaignDependencyPassable(s, d, mover) {
			if ware1CubeTrial(s) && d.DoorModel == 53 && d.Activation.Trigger.Model == 51 {
				p.ware1Cubes.floorDoorActivated = true
			}
			if ware1CubeTrial(s) && d.DoorModel == 98 && d.Activation.Trigger.Model == 55 {
				p.ware1Cubes.trainActivated = true
			}
			p.rememberCampaignDoor(mover)
			p.campaignDependency = d.Parent
			if d.Parent != nil {
				d.Parent.started += s.Frame - d.started
				p.routeKnown = false
				return p.campaignDependencyGoal(s)
			}
			p.routeKnown = false
			if d.DoorModel == 100 && bunk1Return {
				return p.campaignDependencyGoal(s)
			}
			return quake.Vec3{}, false, false
		}
	}
	p.World.Campaign.Dependency = d
	if d.State == "unit_activation_required" {
		// A remote map's coordinates are not a local navigation goal.
		// Unit travel/return needs an explicit itinerary and native proof.
		p.World.Campaign.State = "unit_activation_required"
		return quake.Vec3{}, false, true
	}
	d.deferActivationTimeoutDuringCombat(s)
	// The ware1 button permanently enables a separate floor trigger.
	// Keep the verified activation through a delayed descent.
	shortcutActivated := d.DoorModel == 95 && d.Activation.Trigger.Model == 100 && d.ButtonMoved && ware1CubeTrial(s)
	if !shortcutActivated && s.Frame-d.started > 300 {
		d.State = "activation_timeout"
		// Failed nested attempts remain explicit; don't loop between parents.
		if d.Parent != nil && !(s.Map == "ware2" && d.DoorModel == 9 && d.Activation.Trigger.Model == 7) {
			return quake.Vec3{}, false, true
		}
		p.campaignDependency = nil
		p.campaignDependencyRetry = s.Frame + 100
		return quake.Vec3{}, false, true
	}
	p.World.Campaign.State = "unlock_exit_route"
	if d.Activation.Trigger.Class == "func_button" {
		button := d.Activation.Trigger
		for _, mover := range s.Movers {
			if mover.Model == button.Model && quake.Distance(mover.Origin, button.Origin) > 1 {
				if !d.ButtonMoved {
					d.buttonMovedAt = s.Frame
				}
				d.ButtonMoved = true
				break
			}
		}
		if d.ButtonMoved {
			// The ware2 button starts a timed explosion at the wall.
			// Stay by the distant console until its sequence finishes.
			if ware2UpperExitBlastPending(s, d) {
				p.World.Campaign.State = "wait_for_ware2_exit_blast"
				return d.Goal, true, true
			}
			if ware2ExitStairsTask(s, d) {
				p.World.Campaign.State = "wait_for_ware2_exit_stairs"
				return d.Goal, true, true
			}
			if p.bunk1ButtonEffectWait(s) != "" {
				return s.Self, true, true
			}
			if poolLift {
				if p.rearmBunk1PoolLift(s, d) {
					return d.Goal, true, true
				}
				return bunk1PoolLiftDock, true, true
			}
			if returnLift {
				return bunk1ReturnDock, true, true
			}
			if routeButton || bunk1Return && d.DoorModel == 139 || securityGateTask(s, d) {
				return d.Goal, true, true
			}
			return p.campaignButtonVerificationPoint(s, d), true, true
		}
	}
	return d.Goal, true, true
}

// Native doors can retain a small lip after opening. Use the same bounded
// step clearance as movement, rather than waiting for a level hull sweep.
func (p *Planner) campaignDependencyPassable(s quake.Snapshot, d *CampaignDependency, mover quake.Mover) bool {
	if d.ProbeFrom == d.ProbeTo {
		return true
	}
	g := p.World.Geometry
	if g == nil {
		return false
	}
	if g.MoverHullClear(mover, d.ProbeFrom, d.ProbeTo) {
		return true
	}
	// A horizontal stair probe cannot validate a descending hatch corridor.
	if math.Abs(d.ProbeTo[2]-d.ProbeFrom[2]) > 2 {
		return false
	}
	dx, dy := d.ProbeTo[0]-d.ProbeFrom[0], d.ProbeTo[1]-d.ProbeFrom[1]
	distance := math.Hypot(dx, dy)
	if distance == 0 {
		return false
	}
	_, reason := g.DoorMoveBlockStep(s.Movers, d.ProbeFrom, dx, dy, distance)
	return reason == ""
}

// Remove edges intersecting the observed blocking door. Ordinary guards still
// validate all actual movement; this never makes a closed door passable.
func (p *Planner) campaignDependencyNavigator(s quake.Snapshot) *quake.Navigator {
	d := p.campaignDependency
	if p.campaignUnitTrip != nil {
		if s.Map == p.campaignUnitTrip.OriginMap {
			d = p.campaignUnitTrip.Dependency
		} else {
			return p.Nav
		}
	}
	if d == nil {
		d = p.campaignExitBlock
	}
	if d == nil || p.Nav == nil {
		return p.Nav
	}
	blockers := []quake.Mover{}
	for node := d; node != nil; node = node.Parent {
		mover := quake.Mover{Model: node.DoorModel, Origin: node.initial}
		for _, m := range s.Movers {
			if m.Model == node.DoorModel {
				mover = m
				break
			}
		}
		blockers = append(blockers, mover)
	}
	unavailableLift := 0
	if ware1CubeTrial(s) && d.DoorModel == 95 && !d.ButtonMoved {
		// The same button enables door 95 and calls platform 99. Its
		// activation route has to reach the button independently.
		unavailableLift = 99
	}
	if ware1CubeTrial(s) && d.DoorModel == 85 {
		unavailableLift = 85
	}
	if ware1ReturnDoorPair(s, d) && d.DoorModel == 78 {
		// Avoid the other closed leaf and the wall south of the cube
		// while finding an independent route to the release button.
		blockers = append(blockers, quake.Mover{Model: 2}, quake.Mover{Model: 88})
	}
	if ware1ReturnDoorPair(s, d) && d.DoorModel == 106 {
		blockers = append(blockers, quake.Mover{Model: 105})
	}
	return p.campaignNavigatorAvoiding(blockers, unavailableLift)
}

func (p *Planner) campaignNavigatorAvoiding(blockers []quake.Mover, unavailableLift int) *quake.Navigator {
	n := *p.Nav
	n.Edges = make([][]quake.Edge, len(p.Nav.Edges))
	for area, list := range p.Nav.Edges {
		for _, edge := range list {
			if unavailableLift != 0 && edge.Model == unavailableLift {
				continue
			}
			clear := true
			for _, mover := range blockers {
				if !p.World.Geometry.MoverHullClear(mover, edge.Start, edge.End) {
					clear = false
					break
				}
			}
			if clear {
				n.Edges[area] = append(n.Edges[area], edge)
			}
		}
	}
	return &n
}

func (p *Planner) campaignDependencyRoute(s quake.Snapshot, goal quake.Vec3) ([]quake.Waypoint, bool) {
	n := p.campaignDependencyNavigator(s)
	if n == nil {
		return nil, false
	}
	if route, ok := n.Route(s.Self, goal); ok {
		p.campaignDependency.State = "approach_activation"
		if detour, ok := p.bunk1RouteAroundClosedHatch(s, goal, route, n); ok {
			return detour, true
		}
		return route, true
	}
	if route, ok := p.checkedCampaignGroundRoute(s, goal); ok {
		p.campaignDependency.State = "approach_activation"
		return route, true
	}
	p.campaignDependency.State = "activation_route_unavailable"
	if len(p.campaignDependency.UnitConditions) > 0 {
		p.campaignDependency.State = "unit_activation_required"
	}
	return nil, false
}

func (p *Planner) campaignUnitConditions(model int) []quake.UnitCondition {
	conditions := p.World.Geometry.UnitDoorConditions(model)
	if len(conditions) == 0 {
		return nil
	}
	// Only explicitly configured campaign maps are inspected. Names and
	// target chains remain scoped to each map; flags bridge the maps.
	maps := []*quake.MapInfo{p.World.Geometry}
	seen := map[string]bool{p.World.Map: true}
	if p.campaignAssetRoot != "" {
		for _, name := range append(append([]string(nil), p.CampaignRoute...), p.CampaignUnitMaps...) {
			if seen[name] {
				continue
			}
			seen[name] = true
			if info, err := quake.LoadMap(p.campaignAssetRoot, name); err == nil {
				maps = append(maps, &info)
			}
		}
	}
	for i := range conditions {
		paths := quake.UnitMapPaths(p.World.Map, maps)
		for _, info := range maps {
			path, sameUnit := paths[info.Name]
			if !sameUnit {
				continue
			}
			for _, action := range info.UnitActions(conditions[i].RequiredFlags) {
				action.TravelMaps = path
				action.ReturnMaps = quake.UnitMapPaths(info.Name, maps)[p.World.Map]
				conditions[i].Activations = append(conditions[i].Activations, action)
			}
		}
	}
	return conditions
}
