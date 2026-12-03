package bot

import (
	"math"
	"q2coopbot/internal/quake"
)

// The protocol exposes position, not owner or fuse. React only to current
// observed grenades; do not invent a ballistic trajectory or explosion time.
func grenadeClearance(s quake.Snapshot, at quake.Vec3) float64 {
	d := math.Inf(1)
	for _, o := range s.Projectiles {
		if o.Class == "grenade" || o.Class == "hand_grenade" {
			d = math.Min(d, quake.Distance(at, o.Origin))
		}
	}
	return d
}

func (p *Planner) combatGrenadeEvade(cmd quake.UserCmd, profile *CombatSpacing, keepAim bool) (quake.UserCmd, bool) {
	s := p.World.Snapshot
	if s.Health <= 0 || !s.OnGround || !p.World.Geometry.MovementComplete() || p.jump != nil || p.elevator != nil || p.button != nil || p.testSetupHold {
		return cmd, false
	}
	d := grenadeClearance(s, s.Self)
	if d >= 160 {
		return cmd, false
	}
	var best quake.Vec3
	score := d + 8
	for i := 0; i < 16; i++ {
		a := float64(i) * 2 * math.Pi / 16
		to := quake.Vec3{s.Self[0] + 24*math.Cos(a), s.Self[1] + 24*math.Sin(a), s.Self[2]}
		if grenadeClearance(s, to) <= score || !coverWalkClear(p.World, s.Self, to) {
			continue
		}
		if s.Teammate != nil && (quake.Horizontal(to, *s.Teammate) < 48 || quake.Distance(to, *s.Teammate) > combatLeash(profile)) {
			continue
		}
		// Reuse the already bounded detour budget, otherwise avoid moving
		// closer to any nearby observed monster while evading a grenade.
		floors := map[int]float64(nil)
		target := -1
		if p.cornerEscape != nil && p.cornerEscape.threatFloors != nil {
			floors, target = p.cornerEscape.threatFloors, p.cornerEscape.target
		}
		if !cornerDetourThreatClear(s, s.Self, to, target, 0, floors) {
			continue
		}
		best, score = to, grenadeClearance(s, to)
	}
	if score <= d+8 {
		return cmd, false
	}
	p.cornerEscape = nil // replan from the new position after this maneuver
	p.World.Command.MoveSource = "combat_grenade_evade"
	p.World.Command.MovePoint = &best
	p.World.Command.MoveLimitReason = ""
	return worldMove(cmd, s, (best[0]-s.Self[0])/24, (best[1]-s.Self[1])/24, 240, keepAim), true
}

// If the corridor offers no verified escape step, brake a command that
// would close distance to a nearby grenade. Inertia still carries the
// player forward, so compare both predicted steps before applying it.
func (p *Planner) ware1GrenadeBrake(cmd quake.UserCmd) quake.UserCmd {
	s := p.World.Snapshot
	if p.jump != nil || p.elevator != nil || p.button != nil || p.testSetupHold {
		return cmd
	}
	distance := grenadeClearance(s, s.Self)
	if distance >= 120 {
		return cmd
	}
	step := predictGroundStep(s, cmd)
	if step == nil {
		return cmd
	}
	to := s.Self
	to[0] += step.Displacement[0]
	to[1] += step.Displacement[1]
	pending := grenadeClearance(s, to)
	if pending >= distance-8 {
		return cmd
	}
	brake := cmd
	brake.Forward, brake.Side = 0, 0
	step = predictGroundStep(s, brake)
	if step == nil {
		return cmd
	}
	to = s.Self
	to[0] += step.Displacement[0]
	to[1] += step.Displacement[1]
	if grenadeClearance(s, to) <= pending+4 || !coverWalkClear(p.World, s.Self, to) {
		return cmd
	}
	p.World.Command.MoveSource = "ware1_grenade_brake"
	p.World.Command.MoveLimitReason = "grenade_approach"
	return brake
}
