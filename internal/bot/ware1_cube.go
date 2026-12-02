package bot

import (
	"math"
	"os"

	"q2coopbot/internal/quake"
)

func ware1CubeTrial(s quake.Snapshot) bool {
	return s.Map == "ware1" && s.Teammate == nil && os.Getenv("Q2_WARE1_POWER_CUBE_ROUTE") == "1"
}

func (p *Planner) ware1CubeLiftLandingRoute(s quake.Snapshot, ride *elevatorRide, model quake.BSPModel, mover quake.Mover) ([]quake.Waypoint, bool) {
	if !ware1CubeTrial(s) || ride.model != 96 || !s.OnGround || p.Nav == nil || p.World.Geometry == nil ||
		(ride.stage != "exit" && ride.stage != "landing_probe" && ride.stage != "landing_unconfirmed") ||
		math.Abs(s.Self[2]-ride.exit[2]) > 8 || quake.Horizontal(s.Self, ride.exit) > 100 ||
		!elevatorHullClear(s.Self, model, mover.Origin) || p.Nav.ExactAreaFor(s.Self) <= 0 {
		return nil, false
	}
	if _, ok := p.World.Geometry.GroundDrop(s.Self, .5); !ok {
		return nil, false
	}
	// The cube is on another floor. Confirm this landing against the lift
	// exit height and a usable continuation, rather than the cube's height.
	route, ok := p.Nav.Route(s.Self, p.goalPoint)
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
		(!s.InventoryKnown || inventoryCount(s, "Power Cube") == 0)
}

func (p *Planner) ware1CubeGoal() (quake.Vec3, bool) {
	g := p.World.Geometry
	if g == nil || p.Nav == nil {
		return quake.Vec3{}, false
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
	for _, e := range g.Entities {
		if e.Class != "key_power_cube" || e.Target != flagTarget {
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
	}
	return quake.Vec3{}, false
}

func (p *Planner) ware1CubeRoute(s quake.Snapshot, goal quake.Vec3) ([]quake.Waypoint, bool) {
	if !ware1CubeTrial(s) || p.World.Campaign == nil || p.World.Campaign.State != "collect_ware1_power_cube" {
		return nil, false
	}
	// The shortest AAS path crosses a one-way shortcut. Its trigger stays
	// disabled until a remote button is pressed. Keep the route on this side
	// of the observed brush, or its authored closed position when hidden.
	for _, door := range p.World.Geometry.Entities {
		if door.Model != 95 || door.Class != "func_door" {
			continue
		}
		blocker := quake.Mover{Model: door.Model, Origin: door.Origin}
		for _, mover := range s.Movers {
			if mover.Model == door.Model {
				blocker = mover
				break
			}
		}
		return p.campaignNavigatorAvoiding([]quake.Mover{blocker}, 0).Route(s.Self, goal)
	}
	return nil, false
}

func (p *Planner) ware1ShortcutDependency(s quake.Snapshot) *CampaignDependency {
	g := p.World.Geometry
	if !ware1CubeTrial(s) || g == nil || p.Nav == nil || s.Frame < p.campaignDependencyRetry {
		return nil
	}
	nearDoor := math.Abs(s.Self[2]+103.875) <= 5 && quake.Horizontal(s.Self, quake.Vec3{-1472, -500, 0}) <= 80
	if !nearDoor && !ware1ButtonLedge(s) {
		return nil
	}
	var live quake.Mover
	for _, mover := range s.Movers {
		if mover.Model == 95 && mover.SolidKnown && mover.Solid != 0 && mover.Origin == (quake.Vec3{}) {
			live = mover
			break
		}
	}
	if live.Model == 0 {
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
	d := p.campaignTouchButtonDependency(s, live, quake.Activation{
		Trigger: button, Chain: []quake.MapEntity{button, relay, trigger, door},
	}, false)
	if d == nil {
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
