package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

func (p *Planner) jail2BlueKeyGoal(s quake.Snapshot) (quake.Vec3, string, bool) {
	g := p.World.Geometry
	if s.Teammate != nil || g == nil || p.Nav == nil || s.Health <= 0 {
		return quake.Vec3{}, "", false
	}
	for _, mover := range s.Movers {
		if mover.Model == 49 && mover.Origin[0] >= 90 || mover.Model == 50 && mover.Origin[0] <= -90 {
			p.rememberCampaignDoor(mover)
		}
	}
	_, eastOpen := p.campaignOpenedDoors[49]
	_, westOpen := p.campaignOpenedDoors[50]
	if eastOpen && westOpen {
		return quake.Vec3{}, "", false
	}
	if inventoryCount(s, "Blue Key") != 0 {
		for _, entity := range g.Entities {
			if entity.Model != 20 || entity.Class != "trigger_multiple" || entity.Target != "t143" {
				continue
			}
			bounds, ok := g.TouchBounds(entity)
			if !ok {
				break
			}
			center := quake.Vec3{(bounds.Min[0] + bounds.Max[0]) / 2, (bounds.Min[1] + bounds.Max[1]) / 2, (bounds.Min[2] + bounds.Max[2]) / 2}
			at, ok := p.campaignExitContact(quake.MapExit{Min: bounds.Min, Max: bounds.Max, Center: center}, s.Self)
			return at, "unlock_jail2_blue_doors", ok
		}
		return quake.Vec3{}, "", false
	}
	for _, entity := range g.Entities {
		if entity.Class != "key_blue_key" {
			continue
		}
		at := entity.Origin
		at[2] += 24
		if drop, ok := g.GroundDrop(at, 96); ok {
			at[2] -= drop - .25
			if p.Nav.ExactAreaFor(at) > 0 && g.PlayerMoveClear(at, at) {
				return at, "collect_jail2_blue_key", true
			}
		}
	}
	return quake.Vec3{}, "", false
}

func (p *Planner) jail2BlueKeyRamp(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	if s.Map != "jail2" || s.Teammate != nil || d == nil || p.World.Geometry == nil ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 || campaignConfirmedThreat(s) ||
		(d.State != "collect_jail2_blue_key" && d.State != "unlock_jail2_blue_doors") {
		return cmd, false
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	var dx, dy float64
	switch {
	case x >= -102 && x <= -50 && y >= -630 && y <= -585 && z >= -349 && z <= -326:
		dx, dy = -1, -.25
	case x >= -380 && x <= -184 && y >= -528 && y <= -496 && z >= -122 && z <= -37 &&
		len(p.World.Route) > 0 && p.World.Route[0].Position[0] < x:
		dx, dy = -1, 0
	case d.State == "collect_jail2_blue_key" && x >= -954 && x <= -770 &&
		y >= -786 && y <= -744 && z > -215 && z <= -117:
		dx, dy = -1, 0
	case d.State == "unlock_jail2_blue_doors" && x >= -1420 && x <= -1300 && y >= -552 && y <= -462 && z >= -266 && z <= -230:
		dx, dy = 1, 1
	default:
		return cmd, false
	}
	// Follow the local slope until the next AAS waypoint has a clear approach.
	move := worldMove(cmd, s, dx, dy, 110, false)
	move.Up = 0
	probe := move
	probe.Msec = 100
	ground := s
	ground.SelfVelocity[2] = 0
	step := predictCombatGroundStep(ground, probe)
	if step == nil {
		return cmd, false
	}
	velocity := step.Velocity
	velocity[2] = -80
	if _, clear := p.bunk1SupportedRouteStep(s.Self, velocity, s.Movers, s.CollisionBodies); !clear {
		return cmd, false
	}
	p.World.Command.MoveSource = "jail2_blue_key_ramp"
	return move, true
}

func (p *Planner) leaveJail2ReturnLift(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "jail2" || p.campaignDestination != "jail3" || s.Teammate != nil ||
		p.World.Geometry == nil || !s.OnGround || s.Health <= 0 ||
		x < -109 || x > 120 || y < -1552 || y > -1472 || z < 86 || z > 108 ||
		math.Abs(s.SelfVelocity[2]) > 12 {
		return cmd
	}
	for _, mover := range s.Movers {
		if mover.Model != 61 || mover.Origin != (quake.Vec3{0, 0, -402}) {
			continue
		}
		// At the lower stop, cross west toward the detention corridor.
		// Waiting or retreating north lets the lift carry us back to jail1.
		ground := s
		ground.SelfVelocity[2] = 0
		move := worldMove(cmd, ground, -130-x, -1536-y, 180, true)
		move.Up = min(move.Up, 0)
		probe := move
		probe.Msec = 100
		if p.ware1GroundMoveClear(ground, probe, s.Movers) || p.ware1StepUpClear(ground, probe) {
			p.World.Command.MoveSource = "jail2_return_lift_egress"
			return move
		}
		break
	}
	return cmd
}
