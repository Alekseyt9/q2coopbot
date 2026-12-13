package bot

import (
	"math"
	"q2coopbot/internal/quake"
)

// A static AAS may route under a temporary floor or straight through a
// fallen object. Compare short ground paths, including a bend around the
// obstruction. Revalidate each command against the next real snapshot.
type campaignFloorPath struct {
	key   travelKey
	goal  quake.Vec3
	frame int
	steps []campaignFloorStep
	deck  *quake.Mover
	crawl bool
}

type campaignFloorStep struct {
	angle float64
	at    quake.Vec3
}

func (p *Planner) canForecastWalk(s quake.Snapshot, cmd quake.UserCmd) bool {
	return p.World.Goal == "reach_level_exit" && p.forecastWalkReady(s, cmd)
}

func (p *Planner) forecastWalkReady(s quake.Snapshot, cmd quake.UserCmd) bool {
	return p.Campaign && p.Nav != nil && p.World.Geometry.MovementComplete() &&
		s.OnGround && s.Health > 0 && s.PMStateKnown && s.PMType == 0 && s.PMTime == 0 && s.Gravity == 800 && s.Teammate == nil &&
		cmd.Msec == 100 && cmd.Buttons == 0 && cmd.Up == 0 && p.jump == nil && p.elevator == nil && p.bridgeLink == nil && p.campaignDependency == nil && p.button == nil &&
		!p.World.Geometry.PlayerTouchesHazard(s.Self) && !campaignConfirmedThreat(s) && len(s.Projectiles) == 0
}

func (p *Planner) forecastFloorStep(s quake.Snapshot, cmd quake.UserCmd, angle float64, support int) (quake.Snapshot, quake.UserCmd, bool) {
	g := p.World.Geometry
	move := worldMove(cmd, s, math.Cos(angle), math.Sin(angle), 135, true)
	if s.Ducked {
		move.Up = -200
	}
	f, e := g.ForecastDryMove(nil, s, move)
	if e != "" || f.Kind == "ladder" || (f.SupportModel != 0 && f.SupportModel != support) || quake.Horizontal(f.Position, s.Self) < 2 ||
		math.Abs(f.Position[2]-s.Self[2]) > 18.125 || g.PlayerTouchesHazard(f.Position) || g.LaserMoveHazard(s.Self, f.Position) {
		return s, cmd, false
	}
	if _, why := g.DoorMoveBlockStep(s.Movers, s.Self, f.Position[0]-s.Self[0], f.Position[1]-s.Self[1], quake.Horizontal(s.Self, f.Position)); why != "" {
		return s, cmd, false
	}
	// Actors can obstruct the step but can never count as supporting ground.
	down := f.Position
	down[2] -= .25
	ground := g.TracePlayerWithEntities(f.Position, down, f.Ducked, s.Movers, nil)
	if !ground.Valid || ground.StartSolid || ground.Fraction >= 1 || ground.Normal[2] < .7 {
		return s, cmd, false
	}
	if !p.staticCampaignFloor(f.Position, f.Ducked) {
		ok := false
		for _, m := range s.Movers {
			if support != 0 && m.Model == support && m.SolidKnown && m.Solid == 31 {
				_, ok = g.MoverFooting(m, f.Position, 1)
				if ok {
					break
				}
			}
		}
		if !ok {
			return s, cmd, false
		}
	}
	s.Self, s.SelfVelocity, s.Ducked = f.Position, f.Velocity, f.Ducked
	s.Frame++
	return s, move, true
}

func (p *Planner) staticCampaignFloor(at quake.Vec3, duck bool) bool {
	down := at
	down[2] -= .25
	f := p.World.Geometry.TracePlayer(at, down, duck)
	return f.Valid && !f.StartSolid && f.Fraction < 1 && f.Normal[2] >= .7
}

func (p *Planner) floorWalkSupport(s quake.Snapshot) int {
	g := p.World.Geometry
	for _, m := range s.Movers {
		if !m.SolidKnown || m.Solid != 31 {
			continue
		}
		if _, ok := g.MoverFooting(m, s.Self, 1); !ok {
			continue
		}
		for _, e := range g.Entities {
			upperCab := e.Class == "func_plat" && m.Origin == e.Origin && (s.Map == "ware1" && m.Model == 73 || s.Map == "command" && m.Model == 11)
			// In city2 the platform replaces the temporary bridge after the trigger.
			raisedPanel := s.Map == "city2" && m.Model == 104 && e.Class == "func_door" && m.Origin == e.Origin
			if e.Model == m.Model && (e.Class == "func_explosive" || e.Class == "func_wall" || upperCab || raisedPanel) {
				return m.Model
			}
		}
	}
	return 0
}

func (p *Planner) findFloorWalk(s quake.Snapshot, cmd quake.UserCmd) []campaignFloorStep {
	if !p.canForecastWalk(s, cmd) || math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1]) > 25 || len(p.World.Route) == 0 {
		return nil
	}
	route := p.World.Route
	support := p.floorWalkSupport(s)
	// Regrouping can prepend short walking points on the same deck.
	// Look through these synthetic points to the first actual AAS reach.
	if support != 0 {
		for len(route) > 1 && route[0].ToArea == 0 && route[0].Kind == 2 && math.Abs(route[0].Position[2]-s.Self[2]) < 2 && quake.Horizontal(s.Self, route[0].Position) < 111 {
			route = route[1:]
		}
	}
	r := route[0]
	if r.Kind != 2 && r.Kind != 7 {
		return nil
	}
	deck := r.Position[2] < s.Self[2]-24 || r.Kind == 7 && len(route) > 1 && route[1].Position[2] < s.Self[2]-24
	target := r.Position
	if deck {
		if support == 0 {
			return nil
		}
		// Keep the intended horizontal direction to cross a solid deck.
		if r.Kind == 7 && len(route) > 1 && route[1].Kind == 7 {
			target = route[1].Position
		}
		if s.Map == "waste3" && support == 6 && r.ToArea == 760 {
			// The AAS assumes the floor panel is gone. If still solid,
			// approach the south side across the panel's clear east half.
			target = quake.Vec3{-156, -2385, 100.125}
		}
	} else if math.Abs(target[2]-s.Self[2]) > 18.125 {
		return nil
	}
	dist := quake.Horizontal(target, s.Self)
	if dist < 3 || dist > 260 {
		return nil
	}
	nav := p.campaignDependencyNavigator(s)
	connected := nav.ReachableStarts(p.goalPoint)
	if len(connected) == 0 {
		return nil
	}
	heading := math.Atan2(target[1]-s.Self[1], target[0]-s.Self[0])
	var result []campaignFloorStep
	best := math.Inf(1)
	for _, degrees := range []float64{0, -30, 30, -55, 55, -80, 80, -100, 100} {
		a := heading + degrees*math.Pi/180
		for _, turn := range []int{9, 3, 5} {
			if deck && (turn != 9 || math.Abs(degrees) > 55) {
				continue
			}
			at := s
			var path [9]campaignFloorStep
			for i := range path {
				angle := a
				if i >= turn {
					angle = math.Atan2(target[1]-at.Self[1], target[0]-at.Self[0])
				}
				next, _, ok := p.forecastFloorStep(at, cmd, angle, support)
				if !ok {
					break
				}
				at = next
				path[i] = campaignFloorStep{angle, at.Self}
				if i < 1 || !p.staticCampaignFloor(at.Self, at.Ducked) {
					continue
				}
				area := nav.ExactAreaFor(at.Self)
				if area <= 0 || area >= len(connected) || !connected[area] {
					continue
				}
				cost := quake.Horizontal(at.Self, target) + float64(i+1)*1.5
				if deck {
					along := (at.Self[0]-s.Self[0])*math.Cos(heading) + (at.Self[1]-s.Self[1])*math.Sin(heading)
					if along < dist+12 || math.Abs(at.Self[2]-s.Self[2]) > 18.125 {
						continue
					}
					cost = math.Abs(degrees) + float64(i+1)*4
				} else if quake.Horizontal(at.Self, target) > dist-16 {
					continue
				}
				if cost < best {
					best = cost
					result = append(result[:0], path[:i+1]...)
				}
				if deck || quake.Horizontal(at.Self, target) < 12 {
					break
				}
			}
			if degrees == 0 {
				break
			}
		}
	}
	return result
}

func (c *Client) walkForecastPath(f CampaignProgressFrame, k travelKey, start bool) (quake.UserCmd, bool) {
	cmd, s, p := f.Command, f.Snapshot, c.planner
	path := c.floorPath
	c.floorPath = nil
	if start {
		path = p.findDeckExit(s, cmd)
		if path == nil {
			path = p.findLowWalk(s, cmd)
		}
		if path == nil {
			steps := p.findFloorWalk(s, cmd)
			if len(steps) < 2 {
				return cmd, false
			}
			path = &campaignFloorPath{steps: steps}
		}
		path.key, path.goal, path.frame = k, p.goalPoint, s.Frame
	}
	if path == nil || path.key != k || path.goal != p.goalPoint || s.Frame != path.frame {
		return cmd, false
	}
	step := path.steps[0]
	var next quake.Snapshot
	var move quake.UserCmd
	var ok bool
	if path.crawl {
		next, move, ok = p.crawlStep(s, cmd, step.angle)
	} else if path.deck != nil {
		next, move, ok = p.deckStep(s, cmd, step.angle, *path.deck)
	} else if p.canForecastWalk(s, cmd) {
		next, move, ok = p.forecastFloorStep(s, cmd, step.angle, p.floorWalkSupport(s))
	}
	if !ok || quake.Distance(next.Self, step.at) > 4 {
		return cmd, false
	}
	path.steps = path.steps[1:]
	path.frame++
	if len(path.steps) > 0 {
		c.floorPath = path
	}
	p.routeKnown = false
	p.cornerDetour = nil
	p.World.Command.MoveSource = "campaign_forecast_walk"
	if path.crawl {
		p.World.Command.MoveSource = "campaign_low_walk"
	}
	if path.deck != nil {
		p.World.Command.MoveSource = "campaign_deck_exit"
	}
	p.World.Command.MoveLimitReason = ""
	p.World.Command.LimitReason = ""
	p.World.Command.MovePoint = &next.Self
	return move, true
}
