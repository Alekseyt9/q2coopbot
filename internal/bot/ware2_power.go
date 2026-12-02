package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

type ware2PowerProgress struct {
	cubes      int
	powered    bool
	unlocked   bool
	exitOpened bool
}

func (p *Planner) ware2PowerGoal(s quake.Snapshot) (quake.Vec3, bool) {
	g := p.World.Geometry
	progress := &p.ware2Power
	if s.Map != "ware2" || s.Teammate != nil || progress.exitOpened || g == nil || p.Nav == nil ||
		!s.InventoryKnown || s.Health <= 0 {
		return quake.Vec3{}, false
	}
	model, target, state := 95, "t254", "insert_ware2_power_cube"
	if progress.powered {
		model, target, state = 74, "t276", "unlock_ware2_cargo_doors"
	}
	if progress.unlocked {
		model, target, state = 54, "t299", "open_ware2_detention_route"
	}
	for _, e := range g.Entities {
		if e.Model != model || e.Class != "trigger_multiple" || e.Target != target {
			continue
		}
		bounds, ok := g.TouchBounds(e)
		if !ok {
			break
		}
		center := quake.Vec3{
			(bounds.Min[0] + bounds.Max[0]) / 2,
			(bounds.Min[1] + bounds.Max[1]) / 2,
			(bounds.Min[2] + bounds.Max[2]) / 2,
		}
		count := inventoryCount(s, "Power Cube")
		if count < progress.cubes && quake.Distance(s.Self, center) < 56 {
			progress.cubes = count
			p.routeKnown = false
			switch {
			case progress.unlocked:
				progress.exitOpened = true
			case progress.powered:
				progress.unlocked = true
			default:
				progress.powered = true
			}
			return p.ware2PowerGoal(s)
		}
		progress.cubes = count
		if count == 0 {
			break
		}
		goal, ok := p.campaignExitContact(quake.MapExit{Min: bounds.Min, Max: bounds.Max, Center: center}, s.Self)
		if ok {
			p.World.Campaign.State = state
		}
		return goal, ok
	}
	return quake.Vec3{}, false
}

func (p *Planner) ware2NorthStairsMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "ware2" || !p.ware2Power.powered || p.campaignDestination != "jail1" ||
		p.World.Geometry == nil || !s.OnGround || s.Health <= 0 || campaignConfirmedThreat(s) ||
		x < -314 || x > 80 || math.Abs(y-272) > 16 || z < 34 || z > 218 {
		return cmd, false
	}
	move := worldMove(cmd, s, -326-x, 272-y, 85, false)
	probe := move
	probe.Msec = 100
	if !p.ware1GroundMoveClear(s, probe, s.Movers) {
		return cmd, false
	}
	p.World.Command.MoveSource = "ware2_north_stairs"
	return move, true
}

func (p *Planner) ware2CargoDescent(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if s.Map != "ware2" || p.World.Campaign == nil || p.World.Campaign.State != "unlock_ware2_cargo_doors" ||
		p.World.Geometry == nil || p.Nav == nil || p.jump != nil || !s.OnGround ||
		s.Health <= 0 || campaignConfirmedThreat(s) {
		return cmd, false
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if x < 980 || x > 1020 || y < 490 || y > 510 || math.Abs(z+103.875) > 2 {
		return cmd, false
	}
	// The AAS walk-off ends in midair. Check the actual lower shelf
	// under the doorway and let the normal walk-off skill steer to it.
	above := quake.Vec3{x, 532, z}
	below := above
	below[2] -= 224
	g := p.World.Geometry
	path := g.TracePlayerWithEntities(s.Self, above, false, s.Movers, s.CollisionBodies)
	floor := g.TracePlayerWithEntities(above, below, false, s.Movers, s.CollisionBodies)
	if !path.Valid || path.StartSolid || path.Fraction < 1 || !floor.Valid || floor.StartSolid ||
		floor.Fraction == 1 || floor.Normal[2] < .7 || math.Abs(floor.End[2]+296) > 2 {
		return cmd, false
	}
	landing := floor.End
	landing[2] += .125
	damage := estimatedDropDamage(z-landing[2], s.SelfVelocity[2], s.Gravity)
	if !affordableDrop(s.Health, damage) || g.PlayerTouchesHazard(landing) ||
		g.LaserMoveHazard(s.Self, above) || g.LaserMoveHazard(above, landing) {
		return cmd, false
	}
	if _, ok := p.Nav.Route(landing, p.goalPoint); !ok {
		return cmd, false
	}
	p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, phase: 2,
		speed: 40, drop: true, expectedDamage: damage}
	move, active := p.jumpCommand(quake.UserCmd{Yaw: cmd.Yaw})
	p.World.Command.MoveSource = "ware2_cargo_descent"
	return move, active
}
