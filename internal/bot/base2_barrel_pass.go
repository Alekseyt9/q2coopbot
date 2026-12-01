package bot

import "q2coopbot/internal/quake"

// A stationary barrel is a potential blast source. Allow a checked walking
// step past it after a quiet interval longer than the native barrel fuse.
type base2BarrelPass struct {
	frame, quiet int
	health       int16
}

func (b *base2BarrelPass) observe(s quake.Snapshot, geometry *quake.MapInfo, barrels []quake.Vec3) bool {
	if s.Frame != b.frame+1 || s.Health < b.health || len(s.Projectiles) != 0 {
		b.quiet = 0
	}
	b.frame, b.health = s.Frame, s.Health
	if len(s.Projectiles) != 0 {
		return false
	}
	visible := func(from, to quake.Vec3) bool {
		return geometry.ClearShot(from, to) && !geometry.DoorShotBlocked(s.Movers, from, to)
	}
	for _, enemy := range s.Enemies {
		from := enemy.AimPoint()
		if visible(from, s.EyePoint()) {
			b.quiet = 0
			return false
		}
		for _, barrel := range barrels {
			if visible(from, barrel) {
				b.quiet = 0
				return false
			}
		}
	}
	b.quiet = min(b.quiet+1, 10)
	return b.quiet == 10
}
