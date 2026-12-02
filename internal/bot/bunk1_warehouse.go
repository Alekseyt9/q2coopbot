package bot

import (
	"math"
	"os"

	"q2coopbot/internal/quake"
)

type bunk1WarehouseProgress struct {
	cubes       int
	powered     bool
	liftRunning bool
	liftExited  bool
}

var bunk1WarehouseLiftSwitch = quake.Vec3{-860, 1632, 296.125}
var bunk1WarehouseLiftDock = quake.Vec3{-860, 1732, 296.125}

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

func (p *Planner) bunk1WarehouseLiftGoal(s quake.Snapshot) (quake.Vec3, bool) {
	progress := &p.bunk1Warehouse
	if progress.liftExited {
		return quake.Vec3{}, false
	}
	g := p.World.Geometry
	if s.OnGround && s.Self[0] < -847 && s.Self[2] >= 918 && p.Nav.ExactAreaFor(s.Self) > 0 {
		if _, supported := g.GroundDrop(s.Self, .5); supported {
			progress.liftExited = true
			p.routeKnown = false
			return quake.Vec3{}, false
		}
	}
	if !progress.liftRunning {
		for _, mover := range s.Movers {
			if mover.Model == 37 && mover.Origin[2] < 610 {
				progress.liftRunning = true
				p.routeKnown = false
				break
			}
		}
	}
	if progress.liftRunning {
		p.World.Campaign.State = "ride_warehouse_lift"
		return bunk1WarehouseLiftDock, true
	}
	p.World.Campaign.State = "call_warehouse_lift"
	return bunk1WarehouseLiftSwitch, true
}

func (p *Planner) bunk1WarehouseLiftMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	g := p.World.Geometry
	progress := &p.bunk1Warehouse
	if s.Map != "bunk1" || !progress.powered || progress.liftExited || g == nil ||
		s.Health <= 0 || !s.OnGround || campaignConfirmedThreat(s) {
		return cmd, false
	}
	target := bunk1WarehouseLiftSwitch
	speed := 90.0
	if !progress.liftRunning {
		if quake.Distance(s.Self, target) > 16 {
			return cmd, false
		}
		target[0] = -855
		speed = 50
	} else {
		if x < -872 || x > -774 || math.Abs(y-1732) > 18 || z < 294 || z > 932 {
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
		_, riding := g.MoverFooting(lift, s.Self, 2)
		target = bunk1WarehouseLiftDock
		switch {
		case lift.Origin[2] >= 616 && z > 918 && (riding || x >= -847):
			target[0] = -872
		case lift.Origin[2] <= 2 && z < 316:
			target[0] = -802
			speed = 125
		case riding:
			target = s.Self
		}
	}
	move := worldMove(cmd, s, target[0]-x, target[1]-y, min(speed, quake.Horizontal(s.Self, target)*10), false)
	probe := move
	probe.Msec = 100
	if (move.Forward != 0 || move.Side != 0) &&
		!p.ware1GroundMoveClear(s, probe, s.Movers) && !p.ware1StepUpClear(s, probe) {
		move.Forward, move.Side = 0, 0
	}
	p.World.Command.MoveSource = "bunk1_warehouse_lift"
	return move, true
}

func (p *Planner) bunk1WarehouseLandingBrake(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	g := p.World.Geometry
	if s.Map != "bunk1" || !p.bunk1Warehouse.liftExited || g == nil ||
		x < -1120 || x > -847 || y < 1620 || y > 1810 || math.Abs(z-920.125) > 2 ||
		g.GroundFrictionStatus(s.Self) != "dry_flat" {
		return cmd
	}
	ground := cmd
	ground.Up = 0
	step := diagnoseGroundStep(s, ground, g)
	if step == nil || step.CommandThenStopPath != "uneven_or_missing_support" {
		return cmd
	}
	ground.Forward, ground.Side = 0, 0
	if brake, ok := brakeGroundCoast(s, ground, g); ok {
		ground = brake
	}
	p.World.Command.MoveSource = "bunk1_warehouse_landing_brake"
	return ground
}
