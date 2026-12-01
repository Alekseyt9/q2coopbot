package bot

import "q2coopbot/internal/quake"

// Give the planner quiet campaign frames while leaving U1 in control during
// fights. A short hold after danger prevents alternating controllers.
type campaignQuietTravel struct {
	mapName                string
	life, frame, waitUntil int
	health                 int16
}

func (g *campaignQuietTravel) ready(w World, life int) bool {
	s := w.Snapshot
	if w.Campaign == nil || s.Teammate != nil || s.Health <= 0 ||
		(s.Map != "base1" && s.Map != "base2") {
		*g = campaignQuietTravel{}
		return false
	}
	if g.mapName != s.Map || life != g.life || s.Frame <= g.frame || s.Frame-g.frame > 4 || s.Health < g.health {
		g.waitUntil = s.Frame + 8
	}
	g.mapName, g.life, g.frame, g.health = s.Map, life, s.Frame, s.Health
	radius := 650.0
	if isRailgun(s.Weapon) {
		radius = 1000
	}
	for _, enemy := range s.Enemies {
		if (enemy.ClearShot == nil || *enemy.ClearShot) && quake.Distance(s.Self, enemy.Origin) < radius {
			g.waitUntil = s.Frame + 8
			return false
		}
	}
	for _, projectile := range s.Projectiles {
		if quake.Distance(s.Self, projectile.Origin) < 192 &&
			(projectile.Class != "blaster_bolt" || len(s.Enemies) != 0) {
			g.waitUntil = s.Frame + 8
			return false
		}
	}
	if s.Frame < g.waitUntil || (w.Navigation != "ready" && w.Navigation != "direct_clear") {
		return false
	}
	switch w.Goal {
	case "reach_level_exit", "recover_health", "collect_item":
		return true
	default:
		return false
	}
}
