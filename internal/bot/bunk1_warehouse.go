package bot

import (
	"math"
	"os"

	"q2coopbot/internal/quake"
)

type bunk1WarehouseProgress struct {
	cubes               int
	powered             bool
	liftRunning         bool
	liftExited          bool
	liftZ               float64
	liftSeen, liftStill int
	recall              bool
}

var bunk1WarehouseLiftSwitch = quake.Vec3{-860, 1632, 296.125}
var bunk1WarehouseLiftDock = quake.Vec3{-860, 1732, 296.125}

func (p *Planner) guardBunk1WarehouseReturn(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	i := p.campaignRouteIndex
	if s.Map != "bunk1" || !p.campaignActive(s) || i < 1 || i+1 >= len(p.CampaignRoute) ||
		p.CampaignRoute[i-1] != "ware1" || p.CampaignRoute[i+1] != "ware2" || p.campaignUnitTrip != nil ||
		!s.OnGround || s.Health <= 0 || s.Self[0] > -2980 || !p.World.Geometry.MovementComplete() {
		return cmd
	}
	for _, exit := range p.World.Geometry.Exits() {
		if exit.Destination != "ware1" || s.Self[0] > exit.Max[0]+128 || s.Self[0] < exit.Min[0]-24 ||
			s.Self[1]+24 < exit.Min[1] || s.Self[1]-24 > exit.Max[1] ||
			s.Self[2]+32 <= exit.Min[2] || s.Self[2]-24 >= exit.Max[2] {
			continue
		}
		probe := cmd
		probe.Msec = 100
		if step := predictCombatGroundStep(s, probe); step != nil && step.Displacement[0] > 1 {
			return cmd
		}
		away := s.Self
		away[0] += 64
		if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, away, "bunk1_warehouse_return_egress", 280); ok {
			return move
		}
		break
	}
	return cmd
}

func (p *Planner) bunk1WarehouseGoal(s quake.Snapshot) (quake.Vec3, bool) {
	g := p.World.Geometry
	i := p.campaignRouteIndex
	if s.Map != "bunk1" || s.Teammate != nil || os.Getenv("Q2_WARE1_POWER_CUBE_ROUTE") != "1" ||
		i < 1 || i >= len(p.CampaignRoute) || p.CampaignRoute[i-1] != "ware1" || g == nil || p.Nav == nil {
		return quake.Vec3{}, false
	}
	progress := &p.bunk1Warehouse
	if progress.powered {
		return p.bunk1WarehouseLiftGoal(s)
	}
	if warehouseFusePresent(s, quake.Vec3{-1248, 1872, 343}) {
		progress.powered = true
		p.routeKnown = false
		return p.bunk1WarehouseLiftGoal(s)
	}
	for _, e := range g.Entities {
		if e.Model != 24 || e.Class != "trigger_multiple" || e.Target != "t163" {
			continue
		}
		bounds, ok := g.TouchBounds(e)
		if !ok {
			return quake.Vec3{}, false
		}
		center := quake.Vec3{
			(bounds.Min[0] + bounds.Max[0]) / 2,
			(bounds.Min[1] + bounds.Max[1]) / 2,
			(bounds.Min[2] + bounds.Max[2]) / 2,
		}
		if s.InventoryKnown && s.Health > 0 {
			count := inventoryCount(s, "Power Cube")
			if count < progress.cubes && quake.Distance(s.Self, center) < 56 {
				progress.powered = true
				p.routeKnown = false
				return p.bunk1WarehouseLiftGoal(s)
			}
			progress.cubes = count
		}
		goal, ok := p.campaignExitContact(quake.MapExit{Min: bounds.Min, Max: bounds.Max, Center: center}, s.Self)
		if ok {
			p.World.Campaign.State = "insert_warehouse_power_cube"
		}
		return goal, ok
	}
	return quake.Vec3{}, false
}

// Native relays show a fixed fuse in the socket after accepting a cube.
func warehouseFusePresent(s quake.Snapshot, at quake.Vec3) bool {
	for _, body := range s.CollisionBodies {
		if body.ModelPath == "models/items/keys/power/tris.md2" && quake.Distance(body.Origin, at) < 4 {
			return true
		}
	}
	return false
}

func (p *Planner) bunk1WarehouseLiftGoal(s quake.Snapshot) (quake.Vec3, bool) {
	progress := &p.bunk1Warehouse
	g := p.World.Geometry
	if progress.liftExited {
		atBase := s.OnGround && s.Self[0] >= -960 && s.Self[0] <= -774 &&
			math.Abs(s.Self[1]-1732) < 112 && math.Abs(s.Self[2]-296.125) < 4
		if !atBase && s.OnGround && s.Self[2] < 918 {
			for _, mover := range s.Movers {
				if mover.Model == 37 {
					atBase = bunk1WarehouseLiftFooting(s, g, mover)
					break
				}
			}
		}
		if !atBase {
			return quake.Vec3{}, false
		}
		// If combat pushes the bot down the shaft, reacquire the lift
		// instead of keeping a route from the upper landing.
		progress.liftExited = false
		p.routeKnown = false
	}
	if s.OnGround && s.Self[0] < -847 && s.Self[2] >= 918 && p.Nav.ExactAreaFor(s.Self) > 0 {
		if _, supported := g.GroundDrop(s.Self, .5); supported {
			progress.liftExited = true
			p.routeKnown = false
			return quake.Vec3{}, false
		}
	}
	p.observeWarehouseLift(s)
	if progress.recall {
		p.World.Campaign.State = "resume_warehouse_lift"
		return bunk1WarehouseLiftSwitch, true
	}
	if progress.liftRunning {
		p.World.Campaign.State = "ride_warehouse_lift"
		return bunk1WarehouseLiftDock, true
	}
	p.World.Campaign.State = "call_warehouse_lift"
	return bunk1WarehouseLiftSwitch, true
}

// Train 37 is a toggle. Crossing the switch trigger during combat can
// pause it mid-shaft. Only approach the switch after a continuous period
// without vertical motion, off the platform, with the button released.
func (p *Planner) observeWarehouseLift(s quake.Snapshot) {
	w := &p.bunk1Warehouse
	var lift, button quake.Mover
	for _, m := range s.Movers {
		switch m.Model {
		case 37:
			lift = m
		case 36:
			button = m
		}
	}
	if lift.Model == 0 {
		w.liftSeen, w.liftStill = 0, 0
		w.recall = false
		return
	}
	z := lift.Origin[2]
	if !w.liftRunning && z < 610 {
		w.liftRunning = true
		p.routeKnown = false
	}
	reset := w.liftSeen == 0 || s.Frame < w.liftSeen || s.Frame-w.liftSeen > 4 || math.Abs(z-w.liftZ) > 0.5
	if reset {
		w.liftStill = s.Frame
		w.liftZ = z
	}
	w.liftSeen = s.Frame
	// Native end-of-travel waits last 20 frames. Avoid retriggering a
	// moving train on an ordinary stop or while the switch is returning.
	recall := w.liftRunning && s.Frame-w.liftStill >= 50 && z > 2 && z < 616 &&
		button.Model == 36 && button.Origin == (quake.Vec3{}) &&
		s.OnGround && math.Abs(s.Self[2]-296.125) < 3 && quake.Horizontal(s.Self, bunk1WarehouseLiftDock) < 210 &&
		!campaignConfirmedThreat(s)
	if w.recall != recall {
		p.routeKnown = false
		w.recall = recall
	}
}

func (p *Planner) bunk1WarehouseLiftMove(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	g := p.World.Geometry
	progress := &p.bunk1Warehouse
	if s.Map == "bunk1" && p.jump != nil && p.jump.warehouseRoof && keepAim {
		return p.warehouseRoofDropCommand(s, cmd, true)
	}
	if s.Map != "bunk1" || progress.liftExited || g == nil ||
		s.Health <= 0 || !s.OnGround || !keepAim && campaignConfirmedThreat(s) {
		return cmd, false
	}
	route := p.World.Route
	warehouseRoute := progress.powered || (p.World.Campaign != nil && p.World.Campaign.State == "insert_warehouse_power_cube")
	if warehouseRoute && p.World.Goal == "reach_level_exit" && p.jump == nil && p.elevator == nil &&
		len(route) > 0 && route[0].Kind == 2 && (route[0].ToArea == 2044 || route[0].ToArea == 2039) &&
		x >= -2880 && x <= -2805 && y >= 1436 && y <= 1490 && z >= 150 && z <= 176 {
		// Returning through the warehouse exit or respawning there can
		// leave the player beside the ramp. Align before going uphill.
		target := quake.Vec3{x, 1463, z}
		if math.Abs(y-target[1]) <= 4 {
			target[0] += 24
		}
		const source = "bunk1_warehouse_return_ramp"
		if keepAim {
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, source, 90)
		}
		return p.bunk1SupportedRouteMoveAtSpeed(s, cmd, target, source, false, 90)
	}
	if !progress.powered {
		if p.World.Goal != "reach_level_exit" || p.World.Campaign == nil ||
			p.World.Campaign.State != "insert_warehouse_power_cube" {
			return cmd, false
		}
		if keepAim {
			return cmd, false
		}
		// The AAS arrival radius can stop short of the narrow trigger.
		// Follow the native brush center once the player is close enough
		// to take a checked step on the same floor.
		for _, entity := range g.Entities {
			if entity.Model != 24 || entity.Class != "trigger_multiple" || entity.Target != "t163" {
				continue
			}
			bounds, ok := g.TouchBounds(entity)
			if !ok {
				return cmd, false
			}
			center := quake.Vec3{(bounds.Min[0] + bounds.Max[0]) / 2, (bounds.Min[1] + bounds.Max[1]) / 2, z}
			if quake.Horizontal(s.Self, center) > 24 || z-24 > bounds.Max[2] || z+32 < bounds.Min[2] ||
				inventoryCount(s, "Power Cube") == 0 {
				return cmd, false
			}
			return p.bunk1SupportedRouteMoveAtSpeed(s, cmd, center, "bunk1_warehouse_cube_contact", false, 65)
		}
		return cmd, false
	}
	target := bunk1WarehouseLiftSwitch
	speed := 90.0
	if !progress.liftRunning || progress.recall {
		if keepAim || quake.Distance(s.Self, target) > 16 {
			return cmd, false
		}
		target[0] = -855
		speed = 50
	} else {
		if x < -872 || x > -710 || z < 294 || z > 986 {
			return cmd, false
		}
		var lift quake.Mover
		for _, mover := range s.Movers {
			if mover.Model == 37 {
				lift = mover
				break
			}
		}
		if lift.Model == 0 {
			return cmd, false
		}
		// Native footing also covers the roof's outer strip, beyond
		// the alignment window used to board from the lower floor.
		riding := bunk1WarehouseLiftFooting(s, g, lift)
		if !riding && (keepAim || x > -774 || math.Abs(y-1732) > 18 || z > 932) {
			return cmd, false
		}
		target = bunk1WarehouseLiftDock
		switch {
		case riding && lift.Origin[2] >= 616 && z >= 950:
			return p.bunk1LeaveWarehouseLiftRoof(s, cmd, keepAim)
		case lift.Origin[2] >= 616 && z > 918 && (riding || x >= -847):
			target[0] = -872
		case keepAim:
			return cmd, false
		case lift.Origin[2] <= 2 && z < 316:
			target[0] = -802
			speed = 125
		case riding:
			target = s.Self
		}
	}
	move := worldMove(cmd, s, target[0]-x, target[1]-y, min(speed, quake.Horizontal(s.Self, target)*10), keepAim)
	probe := move
	probe.Msec = 100
	if (move.Forward != 0 || move.Side != 0) &&
		!p.ware1GroundMoveClear(s, probe, s.Movers) && !p.ware1StepUpClear(s, probe) {
		if keepAim {
			return cmd, false
		}
		move.Forward, move.Side = 0, 0
	}
	p.World.Command.MoveSource = "bunk1_warehouse_lift"
	return move, true
}

func bunk1WarehouseLiftFooting(s quake.Snapshot, g *quake.MapInfo, lift quake.Mover) bool {
	below := s.Self
	below[2] -= 2
	static := g.TracePlayer(s.Self, below, s.Ducked)
	live := g.TracePlayerWithMovers(s.Self, below, s.Ducked, []quake.Mover{lift})
	return static.Valid && static.Fraction == 1 && live.Valid && !live.StartSolid &&
		live.Fraction < 1 && live.Normal[2] >= .7
}

func (p *Planner) bunk1LeaveWarehouseLiftRoof(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	g := p.World.Geometry
	if p.jump != nil || p.Nav == nil {
		return cmd, false
	}
	// A fall can leave the bot riding on the roof of the native lift.
	// At the top stop, the west gallery is one short drop below it.
	above := quake.Vec3{-862, s.Self[1], s.Self[2]}
	below := above
	below[2] = 900
	path := g.TracePlayerWithEntities(s.Self, above, false, s.Movers, s.CollisionBodies)
	floor := g.TracePlayerWithEntities(above, below, false, s.Movers, s.CollisionBodies)
	if !path.Valid || path.StartSolid || path.Fraction < 1 || !floor.Valid || floor.StartSolid ||
		floor.Fraction == 1 || floor.Normal[2] < .7 || math.Abs(floor.End[2]-920.125) > 2 ||
		g.PlayerTouchesHazard(floor.End) {
		return cmd, false
	}
	landing := floor.End
	landing[2] += .125
	damage := estimatedDropDamage(s.Self[2]-landing[2], s.SelfVelocity[2], s.Gravity)
	if !affordableDrop(s.Health, damage) || p.Nav.ExactAreaFor(landing) <= 0 {
		return cmd, false
	}
	p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, phase: 2,
		speed: 140, drop: true, warehouseRoof: true, expectedDamage: damage}
	return p.warehouseRoofDropCommand(s, cmd, keepAim)
}

func (p *Planner) warehouseRoofDropCommand(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	move, ok := p.jumpCommand(quake.UserCmd{Msec: cmd.Msec})
	p.World.Command.MoveSource = "bunk1_warehouse_lift_roof_exit"
	if keepAim {
		p.World.Command.AimSource = "policy"
		return copyRouteMovement(cmd, move, s), ok
	}
	return move, ok
}

func (p *Planner) bunk1WarehouseLandingBrake(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	g := p.World.Geometry
	if s.Map != "bunk1" || !p.bunk1Warehouse.liftExited || g == nil ||
		x < -1120 || x > -800 || y < 1620 || y > 1810 || math.Abs(z-920.125) > 2 {
		return cmd
	}
	ground := cmd
	ground.Up = 0
	if x > -847 && y >= 1680 && y <= 1790 && s.OnGround && p.jump == nil {
		// Move off the east lip before another hit can knock the bot
		// into the shaft. Keep the shot while stepping toward the gallery.
		target := quake.Vec3{-880, y, z}
		if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, ground, target, "bunk1_warehouse_landing_rejoin", 160); ok {
			return move
		}
	}
	step := diagnoseGroundStep(s, ground, g)
	if step == nil || step.CommandThenStopPath != "uneven_or_missing_support" {
		return cmd
	}
	ground.Forward, ground.Side = 0, 0
	if brake, ok := brakeGroundCoast(s, ground, g); ok {
		ground = brake
	} else if y <= 1680 {
		// The south edge may already read as uneven by the time the
		// combat guard cuts acceleration. Counter the remaining coast
		// with a checked step back toward the gallery.
		targetX, speed := x, 120.0
		if x >= -986 {
			targetX, speed = -1024, 180
		}
		move := worldMove(ground, s, targetX-x, 1686-y, speed, true)
		probe := move
		probe.Msec = 100
		if p.ware1GroundMoveClear(s, probe, s.Movers) {
			ground = move
		}
	}
	p.World.Command.MoveSource = "bunk1_warehouse_landing_brake"
	return ground
}
