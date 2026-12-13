package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

func (p *Planner) deckExitGoal(s quake.Snapshot) bool {
	return p.World.Goal == "reach_level_exit" || p.World.Goal == "recover_health" && s.Map == "jail5" && p.campaignDestination == "jail3" &&
		s.Self[0] >= -540 && s.Self[0] <= -350 && s.Self[1] > 685 && s.Self[1] < 965
}

// The AAS encodes the floor beneath these brushes. The actual exit is
// a sequence of supported steps, sometimes across two levels of the
// same deck. Simulate through to a connected static floor before moving.
func (p *Planner) findDeckExit(s quake.Snapshot, cmd quake.UserCmd) *campaignFloorPath {
	if !p.deckExitGoal(s) || !p.forecastWalkReady(s, cmd) || s.Ducked || math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1]) > 25 || p.goalPoint == (quake.Vec3{}) {
		return nil
	}
	g := p.World.Geometry
	for _, m := range s.Movers {
		if !m.SolidKnown || m.Solid != 31 {
			continue
		}
		direction := math.Pi / 2
		turn := 0
		edge := 0.
		switch {
		case s.Map == "jail5" && m.Model == 43 && m.Angles == (quake.Vec3{}) && m.Origin == (quake.Vec3{-450, 772, -24}) && s.Self[1] >= 750:
			direction = -math.Pi / 2
			edge = 750
		case s.Map == "ware1" && m.Model == 12 && m.Origin == (quake.Vec3{0, 0, -250}) && s.Self[1] < -1660:
			edge = -1654
		case s.Map == "cool1" && m.Model == 27 && m.Origin == (quake.Vec3{}) && s.Self[1] < -172:
			edge = -172
		case s.Map == "waste3" && m.Model == 6 && m.Origin == (quake.Vec3{}) && s.Self[1] < -2300 && s.Self[0] > -195:
			// Two barrels can block the center. Round the east side.
			blocked := false
			for _, obj := range s.CollisionBodies {
				if obj.Solid > 0 && math.Abs(obj.Origin[0]-s.Self[0]) < 34 && obj.Origin[1] < s.Self[1] &&
					obj.Origin[1] > -2441 && math.Abs(obj.Origin[2]-s.Self[2]) < 55 {
					blocked = true
					break
				}
			}
			if !blocked {
				continue
			}
			direction = -math.Pi / 2
			turn = max(0, int(math.Ceil((-120-s.Self[0])/13.5)))
			edge = -2425
		default:
			continue
		}
		if _, ok := g.MoverFooting(m, s.Self, 1); !ok {
			// The deployed bridge in jail5 is sloped, so its bounding
			// box top cannot confirm support. Trace the actual brush.
			if s.Map != "jail5" || m.Model != 43 || p.staticCampaignFloor(s.Self, false) {
				continue
			}
			down := s.Self
			down[2] -= .5
			t := g.TracePlayerWithEntities(s.Self, down, false, []quake.Mover{m}, nil)
			if !t.Valid || t.StartSolid || t.Fraction >= 1 || t.Normal[2] < .7 {
				continue
			}
		}
		nav := p.campaignDependencyNavigator(s)
		for _, delta := range []float64{0, .20, -.20, .38, -.38} {
			at := s
			steps := make([]campaignFloorStep, 0, 24)
			for i := 0; i < 24; i++ {
				angle := direction + delta
				if i < turn {
					angle = 0
				}
				next, _, ok := p.deckStep(at, cmd, angle, m)
				if !ok || s.Self[2]-next.Self[2] > 85 || next.Self[2]-s.Self[2] > 20 {
					break
				}
				at = next
				steps = append(steps, campaignFloorStep{angle, at.Self})
				if (at.Self[1]-edge)*direction < 0 || !at.OnGround || !p.staticCampaignFloor(at.Self, at.Ducked) ||
					nav.ExactAreaFor(at.Self) < 1 {
					continue
				}
				if _, ok := nav.Route(at.Self, p.goalPoint); ok {
					return &campaignFloorPath{deck: &m, steps: steps}
				}
			}
		}
	}
	return nil
}

func (p *Planner) deckStep(s quake.Snapshot, cmd quake.UserCmd, angle float64, deck quake.Mover) (quake.Snapshot, quake.UserCmd, bool) {
	g := p.World.Geometry
	if !p.Campaign || !p.deckExitGoal(s) || p.jump != nil || p.elevator != nil || p.button != nil || p.bridgeLink != nil || p.campaignDependency != nil ||
		s.Teammate != nil || s.Health <= 0 || s.PMType != 0 || s.Ducked || cmd.Msec != 100 || cmd.Buttons != 0 || len(s.Projectiles) > 0 || campaignConfirmedThreat(s) {
		return s, cmd, false
	}
	still := false
	for _, m := range s.Movers {
		if m.ID == deck.ID && m.Model == deck.Model && m.Origin == deck.Origin && m.Angles == deck.Angles && m.SolidKnown && m.Solid == 31 {
			still = true
			break
		}
	}
	if !still {
		return s, cmd, false
	}
	move := worldMove(cmd, s, math.Cos(angle), math.Sin(angle), 135, true)
	move.Up = 0
	if !s.OnGround {
		move = dryLandingBrake(s, cmd)
	}
	f, why := g.ForecastDryMove(nil, s, move)
	if why != "" || f.Kind == "ladder" || f.SupportModel != 0 && f.SupportModel != deck.Model ||
		quake.Distance(s.Self, f.Position) < 1 || f.Position[2]-s.Self[2] > 18.125 || f.Velocity[2] < -400 ||
		g.PlayerTouchesHazard(f.Position) || g.LaserMoveHazard(s.Self, f.Position) {
		return s, cmd, false
	}
	below := f.Position
	below[2] -= .25
	floor := g.TracePlayerWithEntities(f.Position, below, false, s.Movers, nil)
	if !floor.Valid || floor.StartSolid {
		return s, cmd, false
	}
	ground := floor.Fraction < 1 && floor.Normal[2] >= .7
	if ground && !p.staticCampaignFloor(f.Position, false) {
		// Near the lip the hull still rests on the deck even when
		// its center is outside the support polygon.
		only := g.TracePlayerWithEntities(f.Position, below, false, []quake.Mover{deck}, nil)
		if !only.Valid || only.StartSolid || only.Fraction >= 1 || only.Normal[2] < .7 {
			return s, cmd, false
		}
	}
	s.Frame++
	s.Self, s.SelfVelocity, s.OnGround = f.Position, f.Velocity, ground
	return s, move, true
}
