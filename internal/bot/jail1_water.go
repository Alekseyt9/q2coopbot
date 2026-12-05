package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

// The prison canals have ordinary AAS walk reaches below the surface.
// Swim along those reaches while staying high enough to breathe.
func (p *Planner) jail1CanalSwim(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g := p.World.Geometry
	if p.World.Campaign != nil && p.World.Campaign.State == "cross_jail1_turbine" {
		return cmd, false
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	entryCanal := x >= -1480 && x <= -440 && y >= -2135 && y <= -1550
	exitBasin := x >= -1880 && x <= -1670 && y >= -1535 && y <= -1330
	route := p.World.Route
	divider := x >= -1118 && x <= -1054 && y >= -2060 && y <= -1968 &&
		len(route) > 0 && route[0].Kind == 8 && route[0].ToArea == 4376
	if s.Map != "jail1" || !p.campaignActive(s) || p.campaignDestination != "jail2" || s.Health <= 0 ||
		(!entryCanal && !exitBasin) || (z > -135 && !divider) || !g.MovementComplete() {
		return cmd, false
	}
	const water, dangerousLiquid = 32, 24
	if contents, ok := g.StaticPointContents(s.Self); !ok || contents&water == 0 || contents&dangerousLiquid != 0 {
		return cmd, false
	}
	eye := s.EyePoint()
	contents, eyeKnown := g.StaticPointContents(eye)
	submerged := eyeKnown && contents&water != 0
	var delta quake.Vec3
	if p.World.Goal == "reach_level_exit" || p.World.Goal == "recover_health" {
		for _, step := range route {
			if quake.Horizontal(s.Self, step.Position) >= 10 {
				delta = quake.Vec3{step.Position[0] - x, step.Position[1] - y, 0}
				if exitBasin {
					delta[2] = max(0, step.Position[2]-z)
				}
				break
			}
		}
	}
	if divider {
		// At the surface the straight reach hits the canal divider.
		// Align with its submerged opening before swimming west.
		delta = quake.Vec3{0, -2016 - y, -160 - z}
		if math.Abs(delta[1]) <= 10 && math.Abs(delta[2]) <= 8 {
			delta[0] = -1132 - x
		}
	} else if submerged {
		delta[2] = max(delta[2], 30, quake.Horizontal(quake.Vec3{}, delta))
	}
	for _, direction := range []quake.Vec3{delta, {0, 0, delta[2]}, {delta[0], delta[1], 0}} {
		distance := quake.Distance(quake.Vec3{}, direction)
		if distance < 1 {
			continue
		}
		probe := s.Self
		for axis := range probe {
			probe[axis] += direction[axis] * min(1, 24/distance)
		}
		path := g.TracePlayerWithEntities(s.Self, probe, false, s.Movers, s.CollisionBodies)
		if !path.Valid || path.StartSolid || path.Fraction < 1 || g.PlayerTouchesHazard(probe) {
			continue
		}
		speed := 220.0
		if divider {
			speed = min(160, distance*10)
		}
		if move, ok := swimToward(s, cmd, direction, speed/distance); ok {
			p.World.Command.MoveSource = "jail1_canal_swim"
			p.World.Command.MoveLimitReason = ""
			return move, true
		}
	}
	return cmd, false
}
