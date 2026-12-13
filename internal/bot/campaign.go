package bot

import (
	"fmt"
	"q2coopbot/internal/quake"
	"regexp"
	"slices"
	"strings"
)

type CampaignDecision struct {
	Leader              bool                    `json:"leader,omitempty"`
	RememberedOpenDoors map[int]quake.Mover     `json:"remembered_open_doors,omitempty"`
	Objective           string                  `json:"objective"`
	State               string                  `json:"state"`
	Exit                *quake.MapExit          `json:"exit,omitempty"`
	Preparation         *ExitPreparation        `json:"preparation,omitempty"`
	Dependency          *CampaignDependency     `json:"dependency,omitempty"`
	RouteIndex          int                     `json:"route_index,omitempty"`
	CompletedLevels     int                     `json:"completed_levels,omitempty"`
	ExitApproach        string                  `json:"exit_approach,omitempty"`
	UnitTrip            *CampaignUnitTrip       `json:"unit_trip,omitempty"`
	TestGoalIndex       int                     `json:"test_goal_index,omitempty"`
	Button              *CampaignButtonDecision `json:"button,omitempty"`
	ButtonEffects       []ButtonEffect          `json:"button_effects,omitempty"`
}

// Leading preserves the observed teammate for combat safety while keeping
// route ownership. The default campaign still yields to a present teammate.
func (p *Planner) campaignActive(s quake.Snapshot) bool {
	return p.Campaign && (p.CampaignLeader || s.Teammate == nil)
}

func (p *Planner) campaignPlacedItemGoal(class string) (quake.Vec3, bool) {
	g := p.World.Geometry
	if g == nil || p.Nav == nil {
		return quake.Vec3{}, false
	}
	for _, entity := range g.Entities {
		if entity.Class != class {
			continue
		}
		at := entity.Origin
		at[2] += 24
		if drop, ok := g.GroundDrop(at, 96); ok {
			at[2] -= drop - .25
			if p.Nav.ExactAreaFor(at) > 0 && g.PlayerMoveClear(at, at) {
				return at, true
			}
		}
	}
	return quake.Vec3{}, false
}

// A route explicitly resolves forward exits, including maps with return exits.
// Revisits are permitted, but adjacent duplicates cannot represent a transition.
func validateCampaignRoute(route []string) error {
	if len(route) == 0 {
		return nil
	}
	if len(route) < 2 || len(route) > 64 {
		return fmt.Errorf("run.campaign_route requires 2..64 map names")
	}
	name := regexp.MustCompile(`^[a-zA-Z0-9_]{1,64}$`)
	for i, m := range route {
		if !name.MatchString(m) || i > 0 && route[i-1] == m {
			return fmt.Errorf("invalid run.campaign_route map or adjacent duplicate")
		}
	}
	return nil
}

// Before the exit, improve health using known useful kits. This is bounded
// by the ordinary route/progress budget, not an obligation to reach full HP.
func (p *Planner) preparingForExit(s quake.Snapshot) bool {
	return !p.exitPreparationDone() && p.campaignActive(s) && s.Health > 0 && s.Health < 75 &&
		p.World.Campaign != nil && p.World.Campaign.Exit != nil &&
		quake.Horizontal(s.Self, p.World.Campaign.Exit.Center) < 768
}

func (p *Planner) preparingSuppliesForExit(s quake.Snapshot) bool {
	if p.exitPreparationDone() || !p.campaignActive(s) || s.Health < 45 || p.World.Campaign == nil || p.World.Campaign.Exit == nil || quake.Horizontal(s.Self, p.World.Campaign.Exit.Center) >= 768 {
		return false
	}
	for _, enemy := range s.Enemies {
		if enemy.ClearShot != nil && *enemy.ClearShot {
			return false
		}
	}
	return true
}

// Ambiguous destinations require next_map; do not guess a return transition.
func (p *Planner) campaignGoal(s quake.Snapshot) (quake.Vec3, bool) {
	d := &CampaignDecision{Leader: p.CampaignLeader, Objective: "complete_level", State: "exit_unknown"}
	p.campaignDoorMovers(s)
	d.RememberedOpenDoors = p.campaignOpenedDoors
	p.World.Campaign = d
	p.updateButtonEffects(s)
	d.ButtonEffects = p.buttonEffectDecisions()
	if len(p.testCampaignGoals) > 0 {
		d.Objective = "reach_test_waypoint"
		d.State = "approach_test_waypoint"
		d.TestGoalIndex = p.testCampaignGoalIndex
		if goal, ok, active := p.campaignDependencyGoal(s); active {
			return goal, ok
		}
		goal := p.testCampaignGoals[p.testCampaignGoalIndex]
		if s.OnGround && quake.Distance(s.Self, goal) < 12 {
			if p.testCampaignGoalIndex+1 < len(p.testCampaignGoals) {
				p.testCampaignGoalIndex++
				p.routeKnown = false
				d.TestGoalIndex = p.testCampaignGoalIndex
				return p.testCampaignGoals[p.testCampaignGoalIndex], true
			}
			d.State = "test_waypoint_reached"
			d.TestGoalIndex = p.testCampaignGoalIndex
			return quake.Vec3{}, false
		}
		d.TestGoalIndex = p.testCampaignGoalIndex
		return goal, true
	}
	next := p.CampaignNextMap
	if p.campaignUnitTrip == nil && p.campaignDependency != nil && p.campaignDependency.State == "unit_activation_required" {
		p.startCampaignUnitTrip(s)
	}
	unitTravel := false
	if p.campaignUnitTrip != nil {
		goal, ok, handled, destination := p.campaignUnitGoal(s, d)
		if handled {
			return goal, ok
		}
		next = destination
		unitTravel = destination != ""
	}
	if unitTravel {
		d.RouteIndex, d.CompletedLevels = p.campaignRouteIndex, p.campaignRouteIndex
	} else if len(p.CampaignRoute) > 0 {
		index := p.campaignRouteIndex
		if index < 0 || index >= len(p.CampaignRoute) {
			d.State = "invalid_campaign_progress"
			return quake.Vec3{}, false
		}
		if s.Map != p.CampaignRoute[index] {
			forward := index+1 < len(p.CampaignRoute) && s.Map == p.CampaignRoute[index+1] &&
				p.campaignMap == p.CampaignRoute[index] && p.campaignDestination == s.Map
			switch {
			case forward:
				index++
			case index > 0 && s.Map == p.CampaignRoute[index-1] && slices.ContainsFunc(p.World.Geometry.Exits(), func(exit quake.MapExit) bool {
				destination, endsUnit := campaignExitDestination(exit.Destination)
				return !endsUnit && destination == p.CampaignRoute[index]
			}):
				// A retreat can touch the previous map's transition. Replay
				// the leg when the map has a native path back.
				index--
			default:
				d.State = "unexpected_map_change"
				return quake.Vec3{}, false
			}
			p.campaignRouteIndex = index
			p.campaignMap, p.campaignDestination, p.campaignTransition = "", "", ""
		}
		d.RouteIndex, d.CompletedLevels = index, index
		if index == len(p.CampaignRoute)-1 {
			if s.Map == "boss2" {
				return p.campaignBoss2Goal(s, d)
			}
			d.State = "campaign_completed"
			return quake.Vec3{}, false
		}
		next = p.CampaignRoute[index+1]
	} else if p.campaignMap != "" && s.Map != p.campaignMap {
		d.State = "unexpected_map_change"
		if s.Map == p.campaignDestination {
			d.State = "level_completed"
		}
		return quake.Vec3{}, false
	} else if s.Map == "boss2" && next == "" {
		return p.campaignBoss2Goal(s, d)
	}
	// These objectives may own the entire visit before the normal exit
	// selection below. Bind the real native destination while collecting
	// items, including when a diagnostic snapshot interrupts the route.
	if !unitTravel && p.campaignMap == "" && len(p.CampaignRoute) != 0 &&
		(s.Map == "ware1" && next == "bunk1" || s.Map == "bunk1" && next == "ware2" ||
			s.Map == "ware2" && next == "jail1" || s.Map == "jail1" && next == "jail2") {
		for _, x := range p.World.Geometry.Exits() {
			if to, _ := campaignExitDestination(x.Destination); to == next {
				p.campaignMap, p.campaignDestination, p.campaignTransition = s.Map, to, x.Destination
				break
			}
		}
	}
	if !unitTravel && next == "ware2" {
		if goal, ok := p.bunk1WarehouseGoal(s); ok {
			return goal, true
		}
	}
	if !unitTravel && next == "jail1" && s.Map == "ware2" {
		p.ware2RecoverDetentionLift(s)
		if p.campaignDependency == nil {
			if button := p.ware2LowerExitButtonDependency(s); button != nil {
				p.campaignDependency = button
				p.routeKnown = false
			}
		}
		if p.campaignDependency != nil {
			if goal, ok, active := p.campaignDependencyGoal(s); active {
				return goal, ok
			}
		}
		if goal, ok := p.ware2PowerGoal(s); ok {
			return goal, true
		}
		if goal, ok := p.ware2DetentionLiftGoal(s, d); ok {
			return goal, true
		}
	}
	if !unitTravel && next == "jail2" && s.Map == "jail1" {
		if goal, ok := jail1LadderHatchGoal(s, d); ok {
			return goal, true
		}
		if goal, ok := p.jail1TurbineGoal(s, d); ok {
			return goal, true
		}
	}
	if !unitTravel && p.ware1CubeRequired(s) {
		if p.campaignDependency == nil {
			p.campaignDependency = p.ware1ShortcutDependency(s)
			if p.campaignDependency == nil {
				p.campaignDependency = p.ware1CargoDependency(s)
			}
			if p.campaignDependency == nil {
				p.campaignDependency = p.ware1FloorDoorDependency(s)
			}
			if p.campaignDependency == nil {
				p.campaignDependency = p.ware1TrainConsoleDependency(s)
			}
			if p.campaignDependency == nil {
				p.campaignDependency = p.ware1EastTrackDoorDependency(s)
			}
			if p.campaignDependency != nil {
				p.routeKnown = false
			}
		}
		if p.campaignDependency != nil {
			if goal, ok, active := p.campaignDependencyGoal(s); active {
				return goal, ok
			}
		}
		d.State = "collect_ware1_power_cube"
		return p.ware1CubeGoal()
	}
	exits := p.World.Geometry.Exits()
	var selected *quake.MapExit
	destination := ""
	matching := 0
	mineExit := p.drillingAreaExitModel(s.Map, next)
	palaceExit := p.palaceExitModel(s.Map, next, unitTravel)
	for i := range exits {
		x := &exits[i]
		if palaceExit != 0 && x.Model != palaceExit {
			continue
		}
		if mineExit != 0 && x.Model != mineExit {
			continue
		}
		base, endsUnit := campaignExitDestination(x.Destination)
		if base == "" || unitTravel && endsUnit {
			continue
		}
		if next != "" && base != next {
			continue
		}
		if destination != "" && destination != base {
			d.State = "ambiguous_exits"
			return quake.Vec3{}, false
		}
		destination = base
		matching++
		if selected == nil || quake.Distance(s.Self, x.Center) < quake.Distance(s.Self, selected.Center) {
			selected = x
		}
	}
	if selected == nil {
		return quake.Vec3{}, false
	}
	// Multiple triggers may lead to the same map. Prefer a supported contact
	// over a closer trigger suspended above a lower room. Keep the existing
	// button/drop approach when no standing contact is available.
	var contact *quake.Vec3
	if len(p.CampaignRoute) > 0 && matching > 1 {
		best := 1e30
		power2Transit := s.Map == "power2" && (destination == "waste1" || destination == "cool1")
		routeStart := s.Self
		if landing, ok := power2CoolingDetourPoint(s); destination == "cool1" && ok {
			// Compare the exits from the walkable aisle next to the wall.
			routeStart = landing
		}
		var previous *quake.MapExit
		for i := range exits {
			x := &exits[i]
			base, endsUnit := campaignExitDestination(x.Destination)
			if base != destination || unitTravel && endsUnit {
				continue
			}
			if x.Destination == p.campaignTransition {
				previous = x
			}
			if at, ok := p.campaignExitContact(*x, routeStart); ok {
				if unitTravel || power2Transit {
					if _, reachable := p.campaignDependencyNavigator(s).Route(routeStart, at); !reachable {
						continue
					}
				}
				cost := quake.Distance(s.Self, at)
				if cost < best {
					best, selected = cost, x
					point := at
					contact = &point
				}
			}
		}
		// During a fall the navigator can briefly lose both contacts. Hold
		// the selected door until the bot lands and can compare routes again.
		if power2Transit && !s.OnGround && contact == nil && previous != nil &&
			p.campaignMap == s.Map && p.campaignDestination == destination {
			selected = previous
		}
	}
	d.Exit = selected
	if !unitTravel && p.campaignExitOverride == 0 {
		if p.campaignDependency != nil && p.campaignDependency.State == "activation_route_unavailable" {
			p.tryCampaignFallExit(s, destination, p.campaignDependencyNavigator(s), p.campaignDependency)
		} else if p.campaignDependency == nil && contact != nil {
			p.planBase2AlternateExit(s, destination, *contact)
		}
	}
	var fallGoal *quake.Vec3
	if !unitTravel && p.campaignExitOverride != 0 {
		for i := range exits {
			if exits[i].Model == p.campaignExitOverride {
				if at, ok := p.campaignFallContact(exits[i]); ok {
					selected, contact, fallGoal = &exits[i], nil, &at
					d.ExitApproach = "fall_through_trigger"
				}
			}
		}
	}
	d.Exit = selected
	d.State = "approach_exit"
	if unitTravel {
		d.State = p.campaignUnitTrip.State
	} else {
		p.campaignMap = s.Map
		p.campaignDestination = destination
		p.campaignTransition = selected.Destination
		if p.campaignDependency == nil {
			p.campaignDependency = p.securityGateDependency(s)
			if p.campaignDependency != nil {
				p.routeKnown = false
			}
		}
		if goal, ok, active := p.campaignDependencyGoal(s); active {
			return goal, ok
		}
	}
	if !unitTravel && s.Teammate == nil {
		if at, state, ok := p.campaignPumpGoal(s, destination); ok {
			d.State = state
			return at, true
		}
		if at, state, ok := p.campaignFinalUnitGoal(s, *selected, destination); ok {
			d.State = state
			return at, true
		}
	}
	if !unitTravel && s.Map == "hangar1" && destination == "lab" {
		if p.hangarBridgeNeedsPlate(s) {
			d.State = "extend_hangar_bridge"
			return hangarBridgePlate, true
		}
		if at, ok := p.campaignExitContact(*selected, s.Self); ok {
			d.State = "enter_research_lab"
			return at, true
		}
	}
	if !unitTravel && s.Map == "lab" && destination == "hangar1" {
		goal, state, ok := p.researchLabGoal(s, *selected)
		d.State = state
		return goal, ok
	}
	if !unitTravel && s.Map == "hangar1" && destination == "hangar2" && s.Teammate == nil {
		if inventoryCount(s, "Commander's Head") > 0 && p.Nav != nil && p.Nav.ExactAreaFor(hangarScanner) > 0 {
			d.State = "use_hangar_scanner"
			return hangarScanner, true
		}
		if at, ok := p.campaignExitContact(*selected, s.Self); ok {
			d.State = "approach_hangar_exit"
			return at, true
		}
	}
	if !unitTravel && destination == "bunk1" && p.ware1ReturnViaCargoHoist(s) {
		return ware1HoistStaging, true
	}
	if !unitTravel && s.Map == "power1" && destination == "power2" {
		if goal, state, ok := p.power1RedKeyGoal(s); ok {
			d.State = state
			return goal, true
		}
	}
	if !unitTravel && s.Map == "cool1" && destination == "power2" {
		if goal, state, ok := p.cool1PumpGoal(s); ok {
			d.State = state
			return goal, true
		}
	}
	if !unitTravel && s.Map == "base3" && destination == "base2" {
		if dependency := p.base3KeyButtonDependency(s); dependency != nil {
			p.campaignDependency = dependency
			p.routeKnown = false
			if goal, ok, active := p.campaignDependencyGoal(s); active {
				return goal, ok
			}
		}
		if goal, state, ok := p.base3ProgressGoal(s); ok {
			d.State = state
			return goal, true
		}
		// The return trigger's center is beyond the AAS boundary. A standing
		// hull on the west side can still touch it from the lift corridor.
		if selected.Model == 35 && contact == nil {
			if at, ok := p.campaignExitContact(*selected, s.Self); ok {
				contact = &at
			}
		}
	}
	if !unitTravel && s.Map == "base2" && destination == "bunk1" && selected.Model == 54 {
		goal, state := p.base2ShuttleGoal(s)
		d.State = state
		p.updateExitPreparation(s)
		return goal, true
	}
	if !unitTravel && s.Map == "jail1" && destination == "jail2" {
		if goal, ok := p.jail1ExitGoal(s, d); ok {
			return goal, true
		}
	}
	if !unitTravel && s.Map == "jail2" && destination == "jail3" {
		redKeyTrip := p.campaignRouteIndex > 0 && p.campaignRouteIndex < len(p.CampaignRoute) &&
			p.CampaignRoute[p.campaignRouteIndex-1] == "jail3"
		var goal quake.Vec3
		var state string
		var ok bool
		if redKeyTrip {
			goal, state, ok = p.jail2YellowLaserGoal(s)
		} else {
			goal, state, ok = p.jail2BlueKeyGoal(s)
		}
		if ok {
			d.State = state
			return goal, true
		}
	}
	if !unitTravel && (s.Map == "jail4" || s.Map == "jail3") {
		if point, state, ok := p.prisonObjective(s, destination); ok {
			d.State = state
			return point, true
		}
	}
	if !unitTravel && s.Map == "jail5" && destination == "jail3" && s.Teammate == nil &&
		s.Health > 0 && inventoryCount(s, "Pyramid Key") == 0 {
		if p.jail5NeedsWallButton(s) {
			d.State = "open_jail5_key_corridor"
			return jail5WallStand, true
		}
		if at, ok := p.campaignPlacedItemGoal("key_pyramid"); ok {
			d.State = "collect_jail5_pyramid_key"
			return at, true
		}
	}
	if !unitTravel && s.Map == "jail3" && destination == "jail2" && s.Teammate == nil && s.Health > 0 &&
		p.campaignRouteIndex+2 < len(p.CampaignRoute) && p.CampaignRoute[p.campaignRouteIndex+2] == "jail3" &&
		inventoryCount(s, "Red Key") == 0 {
		if at, ok := p.campaignPlacedItemGoal("key_red_key"); ok {
			d.State = "collect_jail3_red_key"
			return at, true
		}
	}
	if s.Map == "jail3" && destination == "security" || s.Map == "jail5" && destination == "jail3" {
		// The trigger's center sits outside the accessible floor area.
		if at, ok := p.campaignExitContact(*selected, s.Self); ok {
			contact = &at
		}
	}
	if !unitTravel && s.Map == "security" && destination == "mintro" && selected.Model == 15 {
		if goal, state, ok := p.securityPreparationGoal(s); ok {
			d.State = state
			return goal, true
		}
		if goal, ok := p.securityGridGoal(s); ok {
			d.State = securityGridGoalState
			return goal, true
		}
		d.State = "approach_security_exit_deck"
		return securityExitDeckApproach, true
	}
	if !unitTravel && s.Map == "mintro" && destination == "mine1" {
		if s.Self[0] > -1330 && s.Self[0] < -1220 && s.Self[1] >= -130 && s.Self[2] >= 790 {
			p.mintroStairsClimbed = true
		}
		if !p.mintroStairsClimbed {
			d.State = "approach_mintro_stairs"
			return mintroStairApproach, true
		}
		if at, ok := p.campaignExitContact(*selected, s.Self); ok {
			contact = &at
		}
	}
	if !unitTravel && s.Map == "mine2" && destination == "mine3" && mineExit != 44 {
		if goal, ok := p.mine2MachineryGoal(s); ok {
			d.State = "activate_mine2_machinery"
			return goal, true
		}
		p.mine2LiftExited = p.mine2LiftExited || p.mine2ReachedMiddleLanding(s)
		if !p.mine2LiftExited {
			d.State = "return_mine2_lift"
			return mine2LiftDock, true
		}
	}
	if mineExit == 44 && s.Map == "mine2" {
		if goal, waiting := p.mine2LowerLiftGoal(s); waiting {
			d.State = "descend_mine2_lower_lift"
			return goal, true
		}
	}
	if !unitTravel && s.Map == "mine1" && destination == "mine2" && p.mine1OperationsPending(s) {
		d.State = "start_mine1_operations"
		return mine1OperationsSwitch, true
	}
	if !unitTravel && s.Map == "mine3" && (destination == "fact1" || mineExit == 42) {
		if goal, pending := p.mine3BridgeGoal(s); pending && !p.mine3AtFactoryElevator(s) {
			d.State = "lower_mine3_access_bridge"
			return goal, true
		}
		if destination == "fact1" {
			d.State = "approach_mine3_factory_elevator"
			return mine3FactoryStand, true
		}
		d.State = "return_mine3_to_borehole"
		if at, ok := p.campaignExitContact(*selected, s.Self); ok {
			contact = &at
		}
	}
	if s.Map == "mine3" && mineExit == 41 {
		if goal, state, ok := p.mine3LowerEntranceGoal(s); ok {
			d.State = state
			return goal, true
		}
		goal, state := p.mine3DrillGoal(s)
		d.State = state
		return goal, true
	}
	if !unitTravel && s.Map == "mine4" && destination == "mine3" {
		if goal, state, ok := p.mine4RailGoal(s); ok {
			d.State = state
			return goal, true
		}
		if goal, ok := mine4UpperPassageGoal(s); ok {
			d.State = mine4UpperPassageState
			return goal, true
		}
		if goal, ok := mine4CavernDescentGoal(s); ok {
			d.State = mine4CavernDescentState
			return goal, true
		}
		if goal, ok := p.mine4DrillTunnelGoal(s); ok {
			d.State = mine4DrillTunnelState
			return goal, true
		}
		if goal, ok := mine4DrillApproachGoal(s); ok {
			d.State = mine4DrillApproachState
			return goal, true
		}
		if selected.Model == 65 {
			// The trigger's center is inside the exit wall. Aim at its
			// accessible west face so AAS can route through the final lift.
			d.ExitApproach = "west_face"
			if mine4ExitHallActive(s.Self) {
				d.State = mine4ExitHallState
			} else if mine4ExitLiftApproachActive(s.Self) {
				d.State = mine4ExitLiftApproachState
			} else if mine4ExitUpperActive(s.Self) {
				d.State = mine4ExitUpperState
			}
			return mine4ExitStand, true
		}
	}
	if !unitTravel && s.Map == "fact2" && destination == "fact1" {
		if goal, ok := p.fact2MachineryGoal(s); ok {
			if entry, pending := p.fact2EntryGoal(s, d); pending {
				return entry, true
			}
			d.State = "stop_fact2_machinery"
			return goal, true
		}
	}
	if !unitTravel && s.Map == "fact1" && destination == "fact2" && p.fact1LaserSwitchPending(s) {
		if fact1UseUpperLaserApproach(s) {
			d.State = "disable_fact1_lasers"
			return fact1LaserSwitch, true
		}
		if p.fact1PipeSwitchPending(s) {
			d.State = "open_fact1_pipe"
			return fact1PipeSwitch, true
		}
		if p.fact1PipeDescentPending(s) {
			d.State = "descend_fact1_pipe"
			return fact1PipeApproach, true
		}
		if p.fact1LavaBridgePending(s) {
			d.State = "call_fact1_lava_bridge"
			return fact1LavaBridgeSwitch, true
		}
		if p.fact1LavaBridgeCrossingPending(s) {
			d.State = "cross_fact1_lava_bridge"
			return fact1LavaBridgeBoard, true
		}
		if p.fact1LavaDrainPending(s) {
			d.State = "drain_fact1_lava"
			return fact1LavaDrain, true
		}
		if p.fact1LadderSwitchPending(s) {
			d.State = "open_fact1_ladder"
			return fact1LadderSwitch, true
		}
		if p.fact1GalleryPlatformSwitchPending(s) {
			d.State = "call_fact1_gallery_platforms"
			return fact1GalleryPlatformSwitch, true
		}
		if p.fact1GalleryPlatformRidePending(s) {
			d.State = "ride_fact1_gallery_platform"
			return fact1GalleryPlatformDock, true
		}
		d.State = "disable_fact1_lasers"
		return fact1LaserSwitch, true
	}
	if !unitTravel && s.Map == "fact1" && destination == "power1" && selected.Model == 85 {
		d.State = "approach_fact1_power_exit"
		return fact1PowerExitStand, true
	}
	if !unitTravel && s.Map == "fact1" && destination == "fact2" {
		if p.fact1ExitBridgeApproachPending(s) {
			d.State = "approach_fact1_exit_bridge"
			return fact1ExitBridgeDock, true
		}
		if goal, ok := p.fact1ExitVatGoal(s); ok {
			d.State = "cross_fact1_exit_vat"
			return goal, true
		}
	}
	if !unitTravel && s.Map == "boss1" && destination == "boss2" {
		if goal, ok := p.boss1HangarGoal(s, d); ok {
			return goal, true
		}
	}
	p.updateExitPreparation(s)
	if fallGoal != nil {
		return *fallGoal, true
	}
	if contact != nil {
		return *contact, true
	}
	goal := selected.Center
	if s.Self[2]+32 >= selected.Min[2] && s.Self[2]-24 <= selected.Max[2] {
		goal[2] = s.Self[2]
	}
	// A trigger center may float above the floor. Route to a supported player
	// origin whose hull touches the trigger, rather than a nearer upper deck.
	if drop, ok := p.World.Geometry.GroundDrop(selected.Center, 256); ok {
		standing := selected.Center
		standing[2] -= drop
		standing[2] += 0.25
		if standing[2]+32 > selected.Min[2] && standing[2]-24 < selected.Max[2] && p.World.Geometry.PlayerMoveClear(standing, standing) {
			goal = standing
		}
	}
	return goal, true
}

// A cinematic may precede the playable map in an authored changelevel value.
func campaignExitDestination(value string) (string, bool) {
	endsUnit := false
	for value != "" {
		part, rest, _ := strings.Cut(value, "+")
		endsUnit = endsUnit || strings.HasPrefix(part, "*")
		name, _, _ := strings.Cut(strings.TrimPrefix(part, "*"), "$")
		if !strings.HasSuffix(name, ".cin") {
			return name, endsUnit
		}
		value = rest
	}
	return "", endsUnit
}

func (p *Planner) campaignCinematicExpected(name string) bool {
	if !p.Campaign || p.campaignMap == "" || p.campaignDestination == "" || !strings.HasSuffix(name, ".cin") {
		return false
	}
	for _, part := range strings.Split(p.campaignTransition, "+") {
		level, _, _ := strings.Cut(strings.TrimPrefix(part, "*"), "$")
		if !strings.HasSuffix(level, ".cin") {
			break
		}
		if level == name {
			return true
		}
	}
	return false
}

func (p *Planner) campaignExitContact(exit quake.MapExit, from quake.Vec3) (quake.Vec3, bool) {
	g := p.World.Geometry
	if g == nil || !g.HasCollision() || p.Nav == nil {
		return quake.Vec3{}, false
	}
	best, found := 1e30, false
	var chosen quake.Vec3
	for _, dx := range []float64{0, -8, 8, -16, 16} {
		for _, dy := range []float64{0, -8, 8, -16, 16} {
			at := exit.Center
			at[0] += dx
			at[1] += dy
			at[2] = exit.Max[2] + 24
			drop, ok := g.GroundDrop(at, 320)
			if !ok {
				continue
			}
			at[2] -= drop
			at[2] += 0.25
			if at[0]+16 <= exit.Min[0] || at[0]-16 >= exit.Max[0] || at[1]+16 <= exit.Min[1] || at[1]-16 >= exit.Max[1] || at[2]+32 <= exit.Min[2] || at[2]-24 >= exit.Max[2] || !g.PlayerMoveClear(at, at) || p.Nav.AreaFor(at) < 0 {
				continue
			}
			cost := quake.Distance(from, at)
			if cost < best {
				best, chosen, found = cost, at, true
			}
		}
	}
	return chosen, found
}
