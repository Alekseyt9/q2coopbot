package bot

import (
	"math"
	"os"

	"q2coopbot/internal/quake"
)

func (p *Planner) guardBunk1DelayedBarrelShot(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	if os.Getenv("Q2_BUNK1_BARREL_LATENCY_GUARD") != "1" || s.Map != "bunk1" ||
		s.Weapon != "Blaster" || s.Health <= 0 || s.Health > 24 || cmd.Buttons&1 == 0 ||
		math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1]) < 220 || len(s.Barrels) == 0 {
		return cmd
	}
	axis, muzzles, _ := boltLaunchPaths(s, cmd)
	for _, barrel := range s.Barrels {
		if quake.Distance(s.Self, barrel.Origin) > 320 {
			continue
		}
		center := barrel.Origin
		center[2] += 20
		for _, muzzle := range muzzles {
			delta := quake.Vec3{center[0] - muzzle[0], center[1] - muzzle[1], center[2] - muzzle[2]}
			along := delta[0]*axis[0] + delta[1]*axis[1] + delta[2]*axis[2]
			if along <= 0 || along >= 320 {
				continue
			}
			// A latched command fired after the bot moved about 230 units
			// and turned across the starting pit. Cover this displacement
			// while keeping shots pointed away from the barrel available.
			lateral := quake.Vec3{delta[0] - along*axis[0], delta[1] - along*axis[1], delta[2] - along*axis[2]}
			if math.Hypot(lateral[0], lateral[1]) <= 272 && math.Abs(lateral[2]) <= 56 {
				cmd.Buttons &^= 1
				p.World.Command.LimitReason = "bunk1_delayed_barrel_risk"
				return cmd
			}
		}
	}
	return cmd
}
