package bot

import "q2coopbot/internal/quake"

// A direct swim trace can never reach the dry end of a sloping bank.
// Check the wet-to-dry transition with actual player hull movement. Keep
// the combat view, apply one command and recheck from the next observation.
func (p *Planner) campaignShoreMove(s quake.Snapshot, cmd quake.UserCmd, path []quake.Waypoint) (quake.UserCmd, bool) {
	g := p.World.Geometry
	if s.PMTime != 0 || s.Ducked || s.PMFlags&56 != 0 || s.SelfVelocity[2] < -250 || s.Map != "strike" || s.Teammate != nil {
		return cmd, false
	}
	above := s.Self
	above[2] += 46
	if c, ok := g.StaticPointContents(above); !ok || c&57 != 0 {
		return cmd, false
	}
	var last quake.Vec3
	tried := 0
	for _, w := range path[:min(22, len(path))] {
		if w.Kind != 2 && w.Kind != 8 && w.Kind != 7 || w.Model != 0 || w.Jump || quake.Horizontal(s.Self, w.Position) > 420 || tried >= 3 {
			break
		}
		target := w.Position
		if w.Kind != 2 || target[2] < s.Self[2]+3 || target[2] > s.Self[2]+108 ||
			quake.Horizontal(s.Self, target) < 58 || tried > 0 && quake.Horizontal(last, target) < 45 {
			continue
		}
		feet := target
		feet[2] -= 23
		if c, ok := g.StaticPointContents(feet); !ok || c&57 != 0 {
			continue
		}
		last = target
		tried++
		for _, up := range []int16{0, 200} {
			exit := campaignShoreExit{origin: s.Self, target: target, goal: p.goalPoint, up: up, steps: 10}
			if move, ok := p.checkShoreExit(s, cmd, exit); ok {
				return move, true
			}
		}
	}
	return cmd, false
}

// During the last step over the bank the feet may leave water before
// touching dry ground. Continue only while the observed trajectory agrees.
type campaignShoreExit struct {
	origin, target, goal, expected quake.Vec3
	frame, steps                   int
	up                             int16
}

func (p *Planner) checkShoreExit(s quake.Snapshot, cmd quake.UserCmd, exit campaignShoreExit) (quake.UserCmd, bool) {
	g := p.World.Geometry
	move := worldMove(cmd, s, exit.target[0]-exit.origin[0], exit.target[1]-exit.origin[1], 315, true)
	move.Up = exit.up
	player := s
	for i := 0; i < exit.steps; i++ {
		next, why := g.ForecastPlayerStep(player, move)
		if why != "" || next.Self == player.Self || next.Self[2] < exit.origin[2]-25 ||
			g.PlayerTouchesHazard(next.Self) || g.LaserMoveHazard(player.Self, next.Self) {
			break
		}
		if i == 0 {
			exit.expected = next.Self
		}
		player = next
		if !player.OnGround {
			continue
		}
		feet := player.Self
		feet[2] -= 23
		c, known := g.StaticPointContents(feet)
		if !known || c&25 != 0 {
			break
		}
		if c&32 != 0 {
			continue
		}
		if player.Self[2] < exit.origin[2]-3 || quake.Horizontal(player.Self, exit.target) >= quake.Horizontal(exit.origin, exit.target)-3 ||
			!p.staticCampaignFloor(player.Self, false) || p.Nav.ExactAreaFor(player.Self) < 1 {
			break
		}
		if _, ok := p.Nav.Route(player.Self, p.goalPoint); !ok {
			break
		}
		if i > 0 {
			exit.steps--
			exit.frame = s.Frame + 1
			p.shoreExit = &exit
		}
		landing := player.Self
		p.World.Command.MoveSource = "campaign_swim_shore"
		p.World.Command.MovePoint = &landing
		p.World.Command.MoveLimitReason = ""
		p.World.Command.LimitReason = ""
		return move, true
	}
	return cmd, false
}
