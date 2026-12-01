package bot

import (
	"os"

	"q2coopbot/internal/quake"
)

func bunk1CombatFirstTrial(s quake.Snapshot) bool {
	return s.Map == "bunk1" && s.Teammate == nil && os.Getenv("Q2_BUNK1_COMBAT_FIRST") == "1"
}

func bunk1CombatFirstFighting(s quake.Snapshot) bool {
	if !bunk1CombatFirstTrial(s) {
		return false
	}
	radius := campaignCombatRadius(s)
	for _, enemy := range s.Enemies {
		if enemy.ClearShot != nil && *enemy.ClearShot && quake.Distance(s.Self, enemy.Origin) < radius {
			return true
		}
	}
	return false
}

// Keep an engagement's routing decision through brief losses of sight.
type campaignCombatPressure struct {
	life, lastSeen, started int
	peakHealth              int16
	fallingBack             bool
}

func (g *campaignCombatPressure) fallBack(s quake.Snapshot, life int, fighting bool) bool {
	if !bunk1CombatFirstTrial(s) || s.Health <= 0 || os.Getenv("Q2_BUNK1_COMBAT_ADAPTIVE") != "1" {
		*g = campaignCombatPressure{}
		return false
	}
	if g.life != life || g.lastSeen == 0 || s.Frame < g.lastSeen || s.Frame-g.lastSeen > 8 {
		*g = campaignCombatPressure{life: life, started: s.Frame, peakHealth: s.Health}
	}
	if !fighting {
		return false
	}
	g.lastSeen = s.Frame
	g.peakHealth = max(g.peakHealth, s.Health)
	if s.Frame-g.started >= 12 && g.peakHealth-s.Health >= 18 {
		g.fallingBack = true
	}
	return g.fallingBack
}

func campaignCombatRadius(s quake.Snapshot) float64 {
	if isRailgun(s.Weapon) {
		return 1000
	}
	return 650
}

// Give the planner quiet campaign frames while leaving U1 in control during
// fights. A short hold after danger prevents alternating controllers.
type campaignQuietTravel struct {
	mapName                string
	life, frame, waitUntil int
	health                 int16
}

func (g *campaignQuietTravel) ready(w World, life int) bool {
	s := w.Snapshot
	bunker := bunk1CombatFirstTrial(s)
	if w.Campaign == nil || s.Teammate != nil || s.Health <= 0 ||
		(s.Map != "base1" && s.Map != "base2" && !bunker) {
		*g = campaignQuietTravel{}
		return false
	}
	if g.mapName != s.Map || life != g.life || s.Frame <= g.frame || s.Frame-g.frame > 4 || s.Health < g.health {
		g.waitUntil = s.Frame + 8
	}
	g.mapName, g.life, g.frame, g.health = s.Map, life, s.Frame, s.Health
	radius := campaignCombatRadius(s)
	for _, enemy := range s.Enemies {
		visible := enemy.ClearShot != nil && *enemy.ClearShot || !bunker && enemy.ClearShot == nil
		if visible && quake.Distance(s.Self, enemy.Origin) < radius {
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
