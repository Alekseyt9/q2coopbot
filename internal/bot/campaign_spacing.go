package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

// Short, receding-horizon movement experiment. Only the next grounded
// command is applied. Every new observation must certify it independently.
type campaignSpacing struct {
	frame, target int
	level         string
	direction     float64
}

func (h *campaignSpacing) choose(p *Planner, s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g := p.World.Geometry
	if s.Map != "bunk1" && s.Map != "ware1" || s.Teammate != nil || !s.OnGround || s.Health <= 0 ||
		p.jump != nil || p.elevator != nil || p.button != nil || cmd.Up != 0 || s.Ducked || s.PMType != 0 ||
		s.PMTime != 0 || cmd.Msec != 100 || p.Nav == nil || g == nil || !g.MovementComplete() {
		return cmd, false
	}
	var closest *quake.Object
	dist := math.Inf(1)
	for i := range s.Enemies {
		e := &s.Enemies[i]
		if e.Class != "monster_berserk" || e.ClearShot == nil || !*e.ClearShot || math.Abs(s.Self[2]-e.Origin[2]) > 54 {
			continue
		}
		if d := quake.Horizontal(s.Self, e.Origin); d < dist {
			closest, dist = e, d
		}
	}
	if closest == nil || dist < 1 {
		return cmd, false
	}
	keep := h.level == s.Map && h.frame+1 == s.Frame && h.target == closest.ID
	low, _ := combatDistanceBand(s.Weapon, closest.Class)
	if dist > low+24 && (!keep || dist > low+56) || g.GroundFrictionStatus(s.Self) != "dry_flat" {
		return cmd, false
	}

	// Prefer a lane with room for three ticks over a short move into
	// a wall. A new lane has to improve on the actual guarded command.
	heading := math.Atan2(s.Self[1]-closest.Origin[1], s.Self[0]-closest.Origin[0])
	score := func(move quake.UserCmd) float64 {
		at := s
		total := 0.0
		for i := 0; i < 3; i++ {
			step := predictCombatGroundStep(at, move)
			if step == nil {
				break
			}
			end := at.Self
			end[0] += step.Displacement[0]
			end[1] += step.Displacement[1]
			if quake.Horizontal(at.Self, end) < 1 {
				break
			}
			path := g.TracePlayerWithEntities(at.Self, end, false, s.Movers, s.CollisionBodies)
			if !path.Valid || path.StartSolid || path.Fraction < 1 || g.MotionPathHazard(at.Self, end, false) != "" {
				break
			}
			// A straight retreat can run into a second actor. Score
			// the smallest separation, including a small lateral escape.
			separation := quake.Horizontal(end, closest.Origin)
			for _, other := range s.Enemies {
				if other.ID != closest.ID && other.ClearShot != nil && *other.ClearShot &&
					math.Abs(other.Origin[2]-end[2]) < 54 && other.Class == "monster_berserk" {
					separation = min(separation, quake.Horizontal(end, other.Origin))
				}
			}
			if i == 0 && separation < dist-2 {
				return -1
			}
			total += (separation - dist) / float64(i+1)
			at.Self, at.SelfVelocity = end, step.Velocity
		}
		return total
	}
	best := cmd
	value := max(0, score(cmd)) + 6
	chosen := heading
	for _, speed := range []float64{300, 150, 80} {
		for _, turn := range []float64{0, 30, -30, 60, -60, 90, -90, 120, -120} {
			a := heading + turn*math.Pi/180
			try := worldMove(cmd, s, math.Cos(a), math.Sin(a), speed, true)
			if try == cmd {
				continue
			}
			v := score(try)
			if v <= 0 {
				continue
			}
			if keep {
				v += 5 * math.Cos(a-h.direction)
			}
			if v <= value {
				continue
			}
			// The existing one-command checks still have final veto.
			guarded, _ := p.guardDirectCombatEnvironment(s, try, false, true)
			if guarded != try {
				continue
			}
			best, value, chosen = try, v, a
		}
		if value > 55 {
			break
		}
	}
	if best == cmd {
		return cmd, false
	}
	*h = campaignSpacing{frame: s.Frame, target: closest.ID, level: s.Map, direction: chosen}
	return best, true
}
