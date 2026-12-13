package bot

import (
	"math"
	"slices"

	"q2coopbot/internal/quake"
)

// Model 57 closes the opening above the canal in the stock campaign.
// The AAS lists a walk through the wall followed by a drop into area 571.
// Check the actual brush so that a modified or switchable door is left alone.
func removeJail1SealedPassage(nav *quake.Navigator, g *quake.MapInfo) {
	if nav == nil || !g.MovementComplete() {
		return
	}
	for _, e := range g.Entities {
		if e.Class != "func_wall" || e.TargetName != "" || e.SpawnFlags & ^2048 != 0 {
			continue
		}
		wall := quake.Mover{Model: e.Model, Origin: e.Origin, Angles: e.Angles, Solid: 31, SolidKnown: true}
		if e.Model == 9 && len(nav.Edges) > 616 {
			// The AAS combines the two sides of the bars in area 605.
			// Each reach by itself is clear. The south ledge can only
			// lead back down. Check its connection to every other exit.
			nav.Edges[616] = slices.DeleteFunc(nav.Edges[616], func(in quake.Edge) bool {
				if in.To != 605 || in.End[1] >= -1018 {
					return false
				}
				blocked := false
				for _, out := range nav.Edges[in.To] {
					if out.To == 616 {
						continue
					}
					if g.MoverHullClear(wall, in.End, out.Start) {
						return false
					}
					blocked = true
				}
				return blocked
			})
		}
		if e.Model != 57 {
			continue
		}
		for i, edges := range nav.Edges {
			nav.Edges[i] = slices.DeleteFunc(edges, func(edge quake.Edge) bool {
				return !g.MoverHullClear(wall, edge.Start, edge.End)
			})
		}
	}
}

// Combat can place the player on the ledge even after removal of its
// incoming reach. Only filter the side we are actually on for this route.
func (p *Planner) jail1BarsRoute(nav *quake.Navigator, s quake.Snapshot) *quake.Navigator {
	if nav == nil || !p.Campaign || s.Map != "jail1" || len(nav.Edges) <= 605 || nav.ExactAreaFor(s.Self) != 605 {
		return nav
	}
	for _, m := range s.Movers {
		if m.Model != 9 || !m.SolidKnown || m.Solid != 31 || !p.World.Geometry.MovementComplete() {
			continue
		}
		n := *nav
		n.Edges = slices.Clone(nav.Edges)
		n.Edges[605] = slices.DeleteFunc(slices.Clone(nav.Edges[605]), func(e quake.Edge) bool {
			return !p.World.Geometry.MoverHullClear(m, s.Self, e.Start)
		})
		return &n
	}
	return nav
}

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
	bend := x >= -1410 && x <= -1340 && y >= -2074 && y <= -1984 &&
		len(route) > 0 && route[0].Kind == 8 && route[0].ToArea == 4172
	if s.Map != "jail1" || !p.campaignActive(s) || p.campaignDestination != "jail2" || s.Health <= 0 ||
		(!entryCanal && !exitBasin) || (z > -135 && !divider && !bend) || !g.MovementComplete() {
		return cmd, false
	}
	const water, dangerousLiquid = 32, 24
	// PM_CheckWaterLevel takes its second sample a unit below a standing
	// player's origin. At the divider the player can float at z=-123.5
	// with that sample still in water, while the origin itself is dry.
	waist := s.Self
	if (divider || bend) && !s.Ducked {
		waist[2]--
	}
	if contents, ok := g.StaticPointContents(waist); !ok || contents&water == 0 || contents&dangerousLiquid != 0 {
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
	if bend {
		// The rounded west wall overhangs the underwater turn. The
		// surface route runs into its ceiling before reaching area 4172.
		// Dive in place, then follow the submerged reach to the north.
		delta = quake.Vec3{0, 0, -160 - z}
		if math.Abs(delta[2]) < 8 {
			delta[0], delta[1] = route[0].Position[0]-x, route[0].Position[1]-y
			if quake.Horizontal(s.Self, route[0].Position) < 10 {
				delta[0], delta[1] = 0, 32
			}
		}
	} else if divider {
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
		if divider || bend {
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
