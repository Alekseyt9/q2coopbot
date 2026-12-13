package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

// Some walk links (notably under the bridge in mine1) have room for
// only the crouched hull. Verify the low ceiling, dry support and a
// connected landing before issuing the first crouch command.
func (p *Planner) findLowWalk(s quake.Snapshot, cmd quake.UserCmd) *campaignFloorPath {
	r, g := p.World.Route, p.World.Geometry
	if !p.canForecastWalk(s, cmd) || len(r) == 0 || r[0].Kind != 2 || r[0].ToArea < 1 ||
		math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1]) > 25 || p.goalPoint == (quake.Vec3{}) {
		return nil
	}
	target := r[0].Position
	if len(r) > 1 && r[1].Kind == 2 && r[1].ToArea == r[0].ToArea && quake.Distance(target, r[1].Position) < 8 {
		target = r[1].Position
	}
	dist := quake.Horizontal(target, s.Self)
	if dist < 18 || dist > 190 || math.Abs(target[2]-s.Self[2]) > 36 {
		return nil
	}
	angle := math.Atan2(target[1]-s.Self[1], target[0]-s.Self[0])
	low := false
	at := s
	var steps []campaignFloorStep
	for i := 0; i < 20; i++ {
		next, _, ok := p.crawlStep(at, cmd, angle)
		if !ok || math.Abs(next.Self[2]-s.Self[2]) > 36 {
			return nil
		}
		if !low {
			hit := g.TracePlayer(next.Self, next.Self, false)
			low = hit.Valid && hit.StartSolid
			if i >= 2 && !low {
				return nil
			}
		}
		steps = append(steps, campaignFloorStep{angle, next.Self})
		at = next
		if !low || len(steps) < 2 || !at.OnGround || quake.Horizontal(target, at.Self) > 12 ||
			!p.staticCampaignFloor(at.Self, true) || p.Nav.ExactAreaFor(at.Self) != r[0].ToArea {
			continue
		}
		if _, ok := p.campaignDependencyNavigator(s).Route(at.Self, p.goalPoint); ok {
			return &campaignFloorPath{steps: steps, crawl: true}
		}
	}
	return nil
}

func (p *Planner) crawlStep(s quake.Snapshot, cmd quake.UserCmd, angle float64) (quake.Snapshot, quake.UserCmd, bool) {
	g := p.World.Geometry
	if !p.Campaign || p.World.Goal != "reach_level_exit" || p.jump != nil || p.elevator != nil || p.button != nil || p.bridgeLink != nil || p.campaignDependency != nil ||
		s.Teammate != nil || s.Health <= 0 || s.PMType != 0 || cmd.Msec != 100 || cmd.Buttons != 0 || cmd.Up > 0 || len(s.Projectiles) > 0 || campaignConfirmedThreat(s) {
		return s, cmd, false
	}
	move := worldMove(cmd, s, math.Cos(angle), math.Sin(angle), 100, true)
	move.Up = -200
	at, why := g.ForecastDryStep(s, move)
	if why != "" || !at.Ducked || math.Abs(at.Self[2]-s.Self[2]) > 18.125 || quake.Horizontal(at.Self, s.Self) < 2 ||
		g.PlayerTouchesHazard(at.Self) || g.LaserMoveHazard(s.Self, at.Self) {
		return s, cmd, false
	}
	// A descending slope can leave the feet slightly above the ground
	// for one frame. Do not start a drop or rely on another actor.
	down := at.Self
	down[2] -= 18.125
	foot := g.TracePlayer(at.Self, down, true)
	if !foot.Valid || foot.StartSolid || foot.Fraction >= 1 || foot.Normal[2] < .7 || g.PlayerTouchesHazard(foot.End) {
		return s, cmd, false
	}
	return at, move, true
}
