package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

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

// Reposition on the key route when the hull guard cancels learned movement.
// Keep the policy's aim and trigger decision throughout the step.
func (p *Planner) base3KeyRouteCombatStep(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	if s.Map != "base3" || s.Teammate != nil || s.Health <= 0 || !s.OnGround ||
		p.World.Campaign == nil || p.World.Campaign.State != "collect_base3_blue_key" ||
		p.World.Command.MoveLimitReason != "static_hull_blocked" || cmd.Forward != 0 || cmd.Side != 0 ||
		p.World.Geometry == nil || p.jump != nil || p.elevator != nil || len(p.World.Route) == 0 {
		return cmd
	}
	waypoint := p.World.Route[0]
	dx, dy := waypoint.Position[0]-s.Self[0], waypoint.Position[1]-s.Self[1]
	distance := math.Hypot(dx, dy)
	if waypoint.Kind != 2 || math.Abs(waypoint.Position[2]-s.Self[2]) > 2 || distance < 8 || distance > 96 {
		return cmd
	}
	for _, enemy := range s.Enemies {
		if enemy.ClearShot != nil && *enemy.ClearShot && quake.Distance(s.Self, enemy.Origin) < 200 {
			return cmd
		}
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
	p.World.Command.MoveSource = "base3_key_route_combat_step"
	return move
}
