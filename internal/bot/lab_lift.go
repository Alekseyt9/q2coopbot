package bot

import (
	"math"
	"q2coopbot/internal/quake"
)

// The lab's two upper galleries have no walking connection. Their freight
// lifts are func_train brushes with wall panels at each end. The lower
// corridor connects them. Reverse the trip after collecting the head.
type labFreight struct {
	model, up, down   int
	x, y, upperOffset float64
	aisle             int
}

var labEntryFreight = labFreight{29, 26, 25, -2048, -52, 449, 1}
var labRepairFreight = labFreight{27, 21, 22, -1664, 1124, 1, -1}

func (l labFreight) landing(lower bool) quake.Vec3 {
	z := 16.125
	if lower {
		z = -431.875
	}
	return quake.Vec3{l.x, l.y + float64(l.aisle)*164, z}
}
func (l labFreight) near(s quake.Snapshot) bool {
	d := (s.Self[1] - l.y) * float64(l.aisle)
	return math.Abs(s.Self[0]-l.x) < 84 && d >= -76 && d < 183
}
func (l labFreight) observe(s quake.Snapshot) (quake.Mover, bool) {
	for _, m := range s.Movers {
		if m.Model == l.model && m.SolidKnown && m.Solid == 31 && m.Angles == (quake.Vec3{}) &&
			math.Abs(m.Origin[0]-1) < 2 && math.Abs(m.Origin[1]-1) < 2 && m.Origin[2] >= l.upperOffset-450 && m.Origin[2] <= l.upperOffset+2 {
			return m, true
		}
	}
	return quake.Mover{}, false
}

func (p *Planner) labFreightGoal(s quake.Snapshot, back bool) (quake.Vec3, string, bool) {
	if s.Teammate != nil || p.Nav == nil || !p.World.Geometry.MovementComplete() {
		return quake.Vec3{}, "", false
	}
	down, up := labEntryFreight, labRepairFreight
	if back {
		down, up = up, down
	} else if s.Self[2] < -404 {
		if panel, ok := p.labPanels.next(); ok {
			return panel.at, panel.state, true
		}
	}
	for _, l := range []labFreight{down, up} {
		if !l.near(s) {
			continue
		}
		m, seen := l.observe(s)
		if !seen {
			continue
		}
		if l == down && s.Self[2] > -340 || l == down && m.Origin[2] > l.upperOffset-447 && s.Self[2] < -340 {
			return l.landing(false), "descend_lab_freight", true
		}
		if l == up && (s.Self[2] < -70 || m.Origin[2] < l.upperOffset-1 && s.Self[2] < 0) {
			return l.landing(true), "ascend_lab_freight", true
		}
	}
	if s.Self[2] < -300 {
		return up.landing(true), "approach_lab_lower_lift", true
	}
	// A route may exist on the final gallery or while the player is still
	// near the exit before entering the lab. Only cross when disconnected.
	if !back {
		if at, ok := p.campaignPlacedItemGoal("key_commander_head"); ok {
			if _, reachable := p.Nav.Route(s.Self, at); reachable {
				return quake.Vec3{}, "", false
			}
		}
	} else {
		if _, ok := p.Nav.Route(s.Self, labAccessPanel); ok {
			return quake.Vec3{}, "", false
		}
	}
	landing := down.landing(false)
	if _, ok := p.Nav.Route(s.Self, landing); ok {
		return landing, "approach_lab_upper_lift", true
	}
	// After respawn a step next to the central stairs can be a tiny
	// disconnected AAS island. Keep the correct intermediate objective
	// so rejoinCampaignWalk can validate a short walk off that island.
	if s.OnGround && math.Abs(s.Self[2]-landing[2]) <= 24 {
		reachable := p.Nav.ReachableStarts(landing)
		for _, offset := range [...]float64{12, 24, 36} {
			for i := 0; i < 8; i++ {
				a := float64(i) * math.Pi / 4
				pt := quake.Vec3{s.Self[0] + math.Cos(a)*offset, s.Self[1] + math.Sin(a)*offset, s.Self[2]}
				if area := p.Nav.ExactAreaFor(pt); area > 0 && area < len(reachable) && reachable[area] {
					return landing, "approach_lab_upper_lift", true
				}
			}
		}
	}
	return quake.Vec3{}, "", false
}

func (p *Planner) labFreightMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if !p.Campaign || s.Map != "lab" || s.Teammate != nil || s.Health <= 0 || p.World.Campaign == nil || p.jump != nil || p.elevator != nil ||
		!p.World.Geometry.MovementComplete() {
		return cmd, false
	}
	if p.World.Campaign.State == "seek_lab_lift_health" {
		return cmd, false
	}
	down, up := labEntryFreight, labRepairFreight
	if inventoryCount(s, "Commander's Head") > 0 {
		down, up = up, down
	}
	for _, l := range []labFreight{down, up} {
		if !l.near(s) {
			continue
		}
		m, seen := l.observe(s)
		if !seen {
			continue
		}
		top := math.Abs(m.Origin[2]-l.upperOffset) < 1
		bottom := math.Abs(m.Origin[2]-(l.upperOffset-448)) < 1
		toward := (s.Self[1] - l.y) * float64(l.aisle)
		aboard := math.Abs(s.Self[0]-l.x) < 72 && toward < 86
		ascending := l == up
		if l == labRepairFreight && ascending {
			if _, pending := p.labPanels.next(); pending {
				return cmd, false
			}
			for _, body := range s.Movers {
				if body.Model == 100 && body.SolidKnown && body.Solid == 31 && body.Origin == (quake.Vec3{}) {
					return cmd, false
				}
			}
		}
		atDestination := ascending && top || !ascending && bottom
		if !ascending && bottom && s.Self[2] > -340 {
			return p.labLoweredCab(s, cmd, l, m, toward)
		}
		if !s.OnGround || s.Ducked {
			return cmd, false
		}
		if atDestination && !aboard && toward > 150 {
			return cmd, false
		}
		// Never board across an empty shaft.
		if top && s.Self[2] < -100 || bottom && s.Self[2] > -300 {
			return cmd, false
		}
		target := quake.Vec3{l.x, l.y, s.Self[2]}
		source := "lab_lift_board"
		speed := 145.
		switch {
		case !top && !bottom:
			if !aboard {
				return cmd, false
			}
			source = "lab_lift_center"
		case atDestination:
			source = "lab_lift_leave"
			if math.Abs(s.Self[0]-l.x) < 20 || toward > 48 {
				target = l.landing(!ascending)
			}
		case math.Abs(s.Self[1]-l.y) > 9:
			if toward > 90 && math.Abs(s.Self[0]-l.x) > 30 {
				target[1] = s.Self[1]
			}
		default:
			// Panels face the cab. Move across the low rim, then immediately
			// return to the center when the platform starts to travel.
			sign := float64(l.aisle)
			panel := l.down
			if ascending {
				sign = -sign
				panel = l.up
			}
			source = "lab_lift_panel"
			if (s.Self[0]-l.x)*sign >= 55 {
				if move, ok := p.campaignTouchButtonModel(s, cmd, panel, source, true); ok {
					return move, true
				}
			}
			target[0] += sign * 64
			speed = 95
		}
		if quake.Horizontal(s.Self, target) < 2 {
			cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
			p.World.Command.MoveSource = source
			return cmd, true
		}
		if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, source, speed); ok {
			p.routeKnown = false
			return move, true
		}
	}
	return cmd, false
}

// The upper panel sends the train down and cannot recall it. After
// respawning, the only way back can be onto the already lowered cab.
// Check the entire shaft and the cab floor, and budget the fall before
// stepping off the lip. Never use this for the first descent.
func (p *Planner) labLoweredCab(s quake.Snapshot, cmd quake.UserCmd, l labFreight, m quake.Mover, along float64) (quake.UserCmd, bool) {
	if l != labEntryFreight || s.Ducked || cmd.Msec != 100 || s.Gravity != 800 || math.Abs(s.Self[0]-l.x) > 40 ||
		p.World.Campaign.State != "descend_lab_freight" {
		return cmd, false
	}
	if !s.OnGround {
		if along < 0 || along > 86 || s.SelfVelocity[2] > 0 {
			return cmd, false
		}
		cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
		p.World.Command.MoveSource = "lab_lowered_cab"
		return cmd, true
	}
	if s.Self[2] < 15 || s.Self[2] > 26 || campaignConfirmedThreat(s) || s.SelfVelocity[2] != 0 {
		return cmd, false
	}
	g := p.World.Geometry
	sign := float64(l.aisle)
	shaft := quake.Vec3{l.x, l.y + sign*48, 24.125}
	to := shaft
	to[2] = -445
	floor := g.TracePlayerWithEntities(shaft, to, false, s.Movers, s.CollisionBodies)
	if !floor.Valid || floor.StartSolid || floor.Fraction == 1 || floor.Normal[2] < .99 ||
		math.Abs(floor.End[2]+435) > 1 || g.PlayerTouchesHazard(floor.End) || g.LaserMoveHazard(shaft, floor.End) {
		return cmd, false
	}
	if _, ok := g.MoverFooting(m, floor.End, 1); !ok {
		return cmd, false
	}
	damage := estimatedDropDamage(shaft[2]-floor.End[2], 0, s.Gravity)
	// Keep a 30 HP reserve when possible. Only after exhausting all
	// reachable supply sites on the upper floor allow a smaller margin.
	reserve := 30
	if p.labReserve.exhausted && s.Health >= 35 {
		reserve = 5
	}
	if damage > 30 || int(s.Health)-damage < reserve {
		return cmd, false
	}
	if along > 72 || math.Abs(s.Self[0]-l.x) > 3 {
		aim := quake.Vec3{l.x, l.y + sign*67, s.Self[2]}
		return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, aim, "lab_cab_edge", 95)
	}
	if along < 48 || math.Abs(s.SelfVelocity[0]) > 25 {
		return cmd, false
	}
	// At 50 u/s the remaining flight carries the player about 55
	// units. Check the far end of that footprint as well as the lip.
	end := floor.End
	end[1] -= sign * 65
	if _, ok := g.MoverFooting(m, end, 1); !ok {
		return cmd, false
	}
	if path := g.TracePlayerWithEntities(shaft, end, false, s.Movers, s.CollisionBodies); !path.Valid || path.StartSolid || path.Fraction < .999 {
		return cmd, false
	}
	move := worldMove(cmd, s, 0, -sign, 50, true)
	move.Up = 0
	p.World.Command.MoveSource = "lab_lowered_cab"
	p.World.Command.MoveLimitReason = ""
	return move, true
}
