package bot

import (
	"os"

	"q2coopbot/internal/quake"
)

func (p *Planner) guardBunk1ExplosiveShot(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	g := p.World.Geometry
	if os.Getenv("Q2_BUNK1_EXPLOSIVE_SHOT_GUARD") != "1" || s.Map != "bunk1" ||
		s.Weapon != "Blaster" || s.Health <= 0 || cmd.Buttons&1 == 0 || g == nil {
		return cmd
	}
	var dangerous []int
	for _, e := range g.Entities {
		if e.Class != "func_explosive" || e.Damage <= 0 || e.Health <= 0 || e.TargetName != "" {
			continue
		}
		bounds, ok := g.Model(e.Model)
		if !ok {
			continue
		}
		for _, mover := range s.Movers {
			if mover.Model != e.Model || !mover.SolidKnown || mover.Solid != 31 {
				continue
			}
			var center quake.Vec3
			for i := range center {
				center[i] = (bounds.Min[i]+bounds.Max[i])/2 + mover.Origin[i]
			}
			// Yamagi uses damage + 40 for radius, measured from the brush
			// center. Include one command's worth of position uncertainty.
			if quake.Distance(center, s.Self) <= float64(e.Damage+72) {
				dangerous = append(dangerous, mover.ID)
			}
		}
	}
	if len(dangerous) == 0 {
		return cmd
	}
	axis, muzzles, _ := boltLaunchPaths(s, cmd)
	for _, muzzle := range muzzles {
		tip := quake.Vec3{muzzle[0] + 384*axis[0], muzzle[1] + 384*axis[1], muzzle[2] + 384*axis[2]}
		_, hit := g.TraceProjectileWithObservedMovers(muzzle, tip, s.Movers)
		for _, id := range dangerous {
			if hit != id {
				continue
			}
			cmd.Buttons &^= 1
			p.World.Command.LimitReason = "bunk1_explosive_blast_risk"
			return cmd
		}
	}
	return cmd
}
