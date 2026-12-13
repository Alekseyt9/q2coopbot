package bot

import (
	"fmt"
	"os"

	"q2coopbot/internal/policy"
	"q2coopbot/internal/quake"
)

func bunk1CombatFirstTrial(s quake.Snapshot) bool {
	return s.Map == "bunk1" && s.Teammate == nil && os.Getenv("Q2_BUNK1_COMBAT_FIRST") == "1"
}

func bunk1CombatFirstFighting(s quake.Snapshot) bool {
	return bunk1CombatFirstTrial(s) && campaignConfirmedThreat(s)
}

func campaignConfirmedThreat(s quake.Snapshot) bool {
	radius := campaignCombatRadius(s)
	for _, enemy := range s.Enemies {
		if enemy.ClearShot != nil && *enemy.ClearShot && quake.Distance(s.Self, enemy.Origin) < radius {
			return true
		}
	}
	return false
}

func decideBunk1CombatTarget(provider policy.Provider, o policy.Observation, enabled bool) (a policy.Action, focused bool, err error) {
	local, ok := provider.(*policy.PPO)
	if !enabled || !ok || os.Getenv("Q2_BUNK1_CORRIDOR_FOCUS") != "1" {
		a, err = boundedDecision(provider, o)
		return a, false, err
	}
	target := bunk1CorridorFocus(o)
	if target == nil {
		a, err = boundedDecision(provider, o)
		return a, false, err
	}
	defer func() {
		if v := recover(); v != nil {
			err = fmt.Errorf("provider panic: %v", v)
		}
	}()
	a, err = local.DecideWithTarget(o, target)
	return a, err == nil && a.TargetEntity == target.Entity && a.TargetTrack == target.Track, err
}

func bunk1CorridorFocus(o policy.Observation) *policy.TargetIntent {
	x, y, z := o.Position[0], o.Position[1], o.Position[2]
	target := o.PreviousTarget
	if o.Identity.Map != "bunk1" || o.Teammate != nil || o.Weapon != "Blaster" ||
		x < -1250 || x > -780 || y < 470 || y > 1075 || z < -50 || z > 25 ||
		target == nil || !policy.SameLife(target.Identity, o.Identity) || target.Identity.Frame+1 != o.Identity.Frame {
		return nil
	}
	nearest, held := 650.0, 0.0
	for _, enemy := range policy.TargetEnemies(o) {
		if enemy.ClearShot == nil || !*enemy.ClearShot {
			continue
		}
		nearest = min(nearest, enemy.Distance)
		if enemy.ID == target.Entity && enemy.Track != nil && *enemy.Track == target.Track {
			held = enemy.Distance
		}
	}
	if held <= 0 || held > 430 || nearest < 165 && nearest+120 < held {
		return nil
	}
	return target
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

func campaignOcclusionTravel(w World) bool {
	s := w.Snapshot
	if s.Teammate != nil || w.Campaign == nil {
		return false
	}
	if s.Map == "base3" {
		return base3KeyRouteActive(w) || base3OpenedKeyExit(w) || w.Campaign.State == "activate_base3_key_gate" ||
			w.Campaign.State == "clear_base3_key_lasers" ||
			w.Campaign.Dependency != nil && w.Campaign.Dependency.Activation.Trigger.Model == 45
	}
	if s.Map == "jail1" {
		return w.Campaign.State == "approach_exit"
	}
	if s.Map == "jail2" {
		_, eastOpen := w.Campaign.RememberedOpenDoors[49]
		_, westOpen := w.Campaign.RememberedOpenDoors[50]
		return w.Campaign.State == "collect_jail2_blue_key" || w.Campaign.State == "unlock_jail2_blue_doors" ||
			w.Campaign.State == "unlock_jail2_red_door" || w.Campaign.State == "disable_jail2_yellow_lasers" ||
			w.Campaign.State == "approach_exit" && eastOpen && westOpen
	}
	if s.Map == "lab" || s.Map == "hangar1" {
		return true
	}
	if s.Map == "jail3" {
		return w.Campaign.State == "collect_jail3_red_key"
	}
	if s.Map == "mintro" {
		return w.Campaign.State == "approach_mintro_stairs" || w.Campaign.State == "approach_exit"
	}
	if s.Map == "mine1" {
		return w.Campaign.State == "start_mine1_operations" || w.Campaign.State == "approach_exit"
	}
	if s.Map == "mine2" {
		return w.Campaign.State == "activate_mine2_machinery" || w.Campaign.State == "return_mine2_lift" ||
			w.Campaign.State == "descend_mine2_lower_lift"
	}
	if s.Map == "mine3" {
		return w.Campaign.State == "lower_mine3_access_bridge" || w.Campaign.State == "approach_mine3_factory_elevator" ||
			w.Campaign.State == "return_mine3_to_borehole"
	}
	if s.Map == "fact2" {
		return w.Campaign.State == "stop_fact2_machinery" ||
			w.Campaign.Exit != nil && w.Campaign.Exit.Destination == "fact1$fact1_2"
	}
	if s.Map == "fact1" {
		return w.Campaign.State == "approach_fact1_power_exit" ||
			w.Campaign.Exit != nil && w.Campaign.Exit.Destination == "fact2"
	}
	if s.Map == "cool1" {
		return w.Campaign.State == "start_cool1_pump" || w.Campaign.State == "open_cool1_pump_gate"
	}
	if s.Map == "power1" {
		x, y, z := s.Self[0], s.Self[1], s.Self[2]
		// Give the planner the reactor descent and elevator between fights.
		return w.Campaign.State == "approach_exit" && w.Campaign.Exit != nil &&
			w.Campaign.Exit.Destination == "power2$power1" &&
			(z <= -480 || x >= 18 && x <= 115 && y >= 1318 && y <= 1410 && z >= -105 && z <= -85 ||
				x >= -5 && x <= 196 && y >= 1850 && y <= 2520 && z >= 86 && z <= 90)
	}
	if s.Map != "base2" || w.Campaign.Exit == nil {
		return false
	}
	switch w.Campaign.State {
	case "approach_exit":
		return w.Campaign.Exit.Destination == "base3$base2a" || w.Campaign.Exit.Destination == "base3$base2b"
	case "release_base2_shuttle_doors", "approach_base2_shuttle":
		return w.Campaign.Exit.Model == 54
	default:
		return false
	}
}

func campaignTargetsOccluded(s quake.Snapshot) bool {
	if len(s.Enemies) == 0 {
		return false
	}
	for _, enemy := range s.Enemies {
		if enemy.ClearShot == nil || *enemy.ClearShot {
			return false
		}
	}
	return true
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
	requireClearShot := bunk1CombatFirstTrial(s) || ware1CubeTrial(s) || s.Map == "ware2" ||
		s.Map != "base2" && campaignOcclusionTravel(w)
	if w.Campaign == nil || s.Teammate != nil || s.Health <= 0 ||
		(s.Map != "base1" && s.Map != "base2" && !requireClearShot) {
		*g = campaignQuietTravel{}
		return false
	}
	if g.mapName != s.Map || life != g.life || s.Frame <= g.frame || s.Frame-g.frame > 4 || s.Health < g.health {
		g.waitUntil = s.Frame + 8
	}
	g.mapName, g.life, g.frame, g.health = s.Map, life, s.Frame, s.Health
	radius := campaignCombatRadius(s)
	for _, enemy := range s.Enemies {
		visible := enemy.ClearShot != nil && *enemy.ClearShot || !requireClearShot && enemy.ClearShot == nil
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
