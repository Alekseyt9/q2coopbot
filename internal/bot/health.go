package bot

import (
	"math"
	"q2coopbot/internal/quake"
)

// Pickups use item origins, not the standing player's origin. The common
// health model rests nine units below the standing player's center.
func healthStand(p quake.Vec3) quake.Vec3 { p[2] += 9.125; return p }

// A two-HP stimpack is useful on the way, but does not justify leaving a
// fight for a distant recovery target. Larger and unknown kits retain the
// existing recovery policy, including at critical health.
func healthRecoveryUseful(s quake.Snapshot, item quake.Object) bool {
	if !usefulHealth(s, item) {
		return false
	}
	if item.HealthAmount != 2 || quake.Distance(s.Self, healthStand(item.Origin)) <= 96 {
		return true
	}
	for _, enemy := range s.Enemies {
		if enemy.ClearShot != nil && *enemy.ClearShot && quake.Distance(s.Self, enemy.Origin) <= 650 {
			return false
		}
	}
	return true
}

func (p *Planner) healthAllowed(at quake.Vec3, frame int) bool {
	return frame >= p.healthBanned[at].until
}

type healthRetry struct {
	until    int
	failures int
}

// Several unreachable kits can occupy the entire route by taking turns.
// Count time actually spent seeking health across target changes. A real
// gain, a new life or a new map clears the history. During a break the bot
// can still take a visible kit within a short, verified walk.
type campaignHealthSearch struct {
	frame, spent, window, until int
	hp                          int16
}

func (p *Planner) observeCampaignHealthSearch(s quake.Snapshot) {
	b := &p.healthSearch
	if !p.Campaign || s.Teammate != nil || s.Health <= 0 || s.PMType != 0 {
		*b = campaignHealthSearch{}
		return
	}
	if b.hp <= 0 || s.Frame < b.frame || s.Health > b.hp || s.Frame-b.frame > 25 {
		*b = campaignHealthSearch{frame: s.Frame, hp: s.Health, window: s.Frame}
		return
	}
	if s.Frame == b.frame {
		return
	}
	if b.until > 0 && s.Frame >= b.until || s.Frame-b.window >= 600 && b.until == 0 {
		b.window, b.spent, b.until = s.Frame, 0, 0
	}
	if b.until == 0 && p.World.Goal == "recover_health" {
		b.spent += s.Frame - b.frame
		if b.spent >= 220 {
			b.until = s.Frame + 350
			p.healthActive = false
			p.routeKnown = false
		}
	}
	b.frame, b.hp = s.Frame, s.Health
}

func (p *Planner) nearbyCampaignHealth(s quake.Snapshot) (quake.Vec3, bool) {
	if !p.World.Geometry.MovementComplete() || p.Nav == nil {
		return quake.Vec3{}, false
	}
	var best quake.Vec3
	limit := 145.0
	found := false
	for _, item := range s.Pickups {
		at := healthStand(item.Origin)
		if item.Class != "item_health" || !healthRecoveryUseful(s, item) || !p.healthAllowed(item.Origin, s.Frame) ||
			quake.Distance(s.Self, at) > 120 || math.Abs(s.Self[2]-at[2]) > 24 || !p.exitHealthAllowed(s, item, false) {
			continue
		}
		trace := p.World.Geometry.TracePlayerWithEntities(s.Self, at, s.Ducked, s.Movers, s.CollisionBodies)
		if !trace.Valid || trace.StartSolid || trace.Fraction < 1 {
			continue
		}
		if cost, ok := p.resourceWalkingRoute(s.Self, at); ok && cost < limit {
			best, limit, found = at, cost, true
		}
	}
	return best, found
}

// Ordinary baseq2 health is capped at 100. Don't spend a large kit on a
// scratch, including when a strategic recovery request overrides following.
// Critical health takes priority; unknown models use a conservative 25 HP.
func usefulHealth(s quake.Snapshot, item quake.Object) bool {
	if s.Health < 45 {
		return true
	}
	if s.Health >= 100 {
		return false
	}
	if item.HealthAmount == 2 || item.HealthAmount == 100 {
		// Stimpack and mega health can exceed the ordinary maximum.
		return true
	}
	amount := item.HealthAmount
	if amount <= 0 {
		amount = 25
	}
	return 100-int(s.Health) >= amount
}

// Keep an acquired pickup until it disappears or its progress budget expires.
// Reapplying the 300-unit acquisition radius every frame can alternate a
// downstairs pickup and an upstairs route on opposite sides of one step.
func (p *Planner) healthGoal(s quake.Snapshot) (quake.Vec3, bool) {
	if p.testSetupHold {
		return quake.Vec3{}, false
	}
	if p.exitPreparationDone() && p.nearCampaignExit(s) && s.Health >= 45 {
		p.healthActive = false
		return quake.Vec3{}, false
	}
	if p.Campaign && s.Teammate == nil && s.Frame < p.healthSearch.until {
		return p.nearbyCampaignHealth(s)
	}
	if at, ok := p.base2ClosedGateHealth(s); ok {
		return at, true
	}
	if p.healthActive {
		for _, item := range s.Pickups {
			if item.Class == "item_health" && healthRecoveryUseful(s, item) && healthStand(item.Origin) == p.healthTarget && p.healthAllowed(item.Origin, s.Frame) && p.exitHealthAllowed(s, item, false) {
				return p.healthTarget, true
			}
		}
	}
	if p.healthActive {
		for _, r := range p.resources {
			if r.State == "unknown" && r.Item.Class == "item_health" && healthStand(r.Item.Origin) == p.healthTarget && healthRecoveryUseful(s, r.Item) && p.healthAllowed(r.Item.Origin, s.Frame) && p.exitHealthAllowed(s, r.Item, true) {
				r.Attempted = true
				return p.healthTarget, true
			}
		}
	}
	if upper, ok := p.bunk1UpperBridgeHealth(s); ok {
		return upper, true
	}
	localAlternative := false
	if p.Nav != nil && p.World.Geometry.HasCollision() {
		for _, item := range s.Pickups {
			if item.Class == "item_health" && healthRecoveryUseful(s, item) && p.healthAllowed(item.Origin, s.Frame) && quake.Horizontal(s.Self, item.Origin) < 300 && math.Abs(healthStand(item.Origin)[2]-s.Self[2]) <= 64 {
				if _, ok := p.resourceWalkingRoute(s.Self, healthStand(item.Origin)); ok {
					localAlternative = true
					break
				}
			}
		}
	}
	for _, item := range s.Pickups {
		if item.Class == "item_health" && healthRecoveryUseful(s, item) && quake.Horizontal(s.Self, item.Origin) < 300 && p.healthAllowed(item.Origin, s.Frame) && p.exitHealthAllowed(s, item, false) {
			// A nearby kit far above us may actually require a long detour.
			// Keep existing stair/drop recovery; the walking-only pickup budget
			// must not reject those established health routes.
			if localAlternative && healthStand(item.Origin)[2]-s.Self[2] > 64 {
				if _, ok := p.resourceRoute(s.Self, healthStand(item.Origin)); !ok {
					continue
				}
			}
			return healthStand(item.Origin), true
		}
	}
	for _, item := range p.rememberedCandidates(s) {
		if item.Class == "item_health" && healthRecoveryUseful(s, item) && p.healthAllowed(item.Origin, s.Frame) && p.exitHealthAllowed(s, item, true) {
			at := healthStand(item.Origin)
			p.markResourceVisit(at)
			return at, true
		}
	}
	return quake.Vec3{}, false
}

// A tempting but inaccessible pickup must not indefinitely own the follow
// goal. Budget progress in game frames and suppress that location briefly.
func (p *Planner) budgetHealthGoal(s quake.Snapshot, goal quake.Vec3) quake.Vec3 {
	if p.World.Goal != "recover_health" {
		p.healthActive = false
		return goal
	}
	if !p.healthActive || goal != p.healthTarget {
		p.healthActive = true
		p.healthTarget = goal
		p.healthAt = s.Frame
		p.healthStarted = s.Frame
		p.healthLast = s.Self
	}
	if quake.Distance(s.Self, p.healthLast) > 16 {
		p.healthAt = s.Frame
		p.healthLast = s.Self
	}
	if s.Frame-p.healthAt < 25 && s.Frame-p.healthStarted < 100 {
		return goal
	}
	p.abandonHealthGoal(s, goal)
	if p.Campaign && p.World.Campaign != nil && p.World.Campaign.Exit != nil {
		if exit, ok := p.campaignGoal(s); ok {
			p.World.Goal = "reach_level_exit"
			return exit
		}
	}
	p.World.Goal = "follow_teammate"
	if s.Teammate != nil {
		return *s.Teammate
	}
	return goal
}

func (p *Planner) abandonHealthGoal(s quake.Snapshot, goal quake.Vec3) {
	if p.healthBanned == nil {
		p.healthBanned = map[quake.Vec3]healthRetry{}
	}
	origin := goal
	origin[2] -= 9.125
	retry := p.healthBanned[origin]
	delay := 150
	if p.Campaign && s.Teammate == nil && s.Health >= 20 {
		// An unreachable kit can come back into range every lap. Give
		// the exit or a different kit more time after repeat failures.
		delay <<= retry.failures
		retry.failures = min(retry.failures+1, 2)
	}
	retry.until = s.Frame + delay
	p.healthBanned[origin] = retry
	p.healthActive = false
	p.routeKnown = false
}
