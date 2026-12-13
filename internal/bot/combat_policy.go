package bot

import (
	"fmt"
	"math"
	"os"
	"time"

	"q2coopbot/internal/policy"
	"q2coopbot/internal/quake"
)

type combatControl struct {
	campaignWall                       campaignCombatWall
	campaignSpacing                    campaignSpacing
	earlyRocketSpacing                 bool
	earlyRocketState                   earlyRocketSpacingState
	grenadeReleaseProbeFrame           int
	rocketAimProbeFrame                int
	rocketAimProbePoint                *quake.Vec3
	forcedDuckProbeFrame               int
	executionContract                  string
	weaponRequests                     weaponRequestHistory
	actionQualityGuard                 bool
	checkedWallSlide                   bool
	diagnosticNominalAim               bool
	stoppedCrouchProbeFrame            int
	checkedGroundRequestProbeFrame     int
	checkedGroundRequestProbeAllFrames bool
	stoppedCrouchProbeAllFrames        bool
	campaignEvaluation                 bool
	engagement                         combatEngagement
	history                            policy.History
	threatMemory                       policy.ThreatMemory
	memoryRoutes                       MemoryRouteObserver
	mode                               string
	provider                           policy.Provider
	last                               policy.Identity
	lastHealth                         int16
	life                               int
	previousTarget                     *policy.TargetIntent
	observation                        *policy.Observation
}

// In the released synchronous harness the server is paused at this observed
// frame until the next native command. Wall time spent computing is not world
// motion. Preserve invalid/stale ages so the existing safety rejection remains.
func combatObservationAge(wallAge int64, synchronous, released bool) int64 {
	if synchronous && released && wallAge >= 0 && wallAge <= 300 {
		return 0
	}
	return wallAge
}

func (c *Client) combatObservation(now time.Time) policy.Observation {
	s := c.planner.World.Snapshot
	id := policy.Identity{Map: s.Map, Connection: c.connection, Spawncount: c.spawncount, Actor: c.decoder.PlayerNumber, Frame: s.Frame}
	b := &c.combatControl
	previousID := b.last
	previousID.Life = 0
	if !policy.SameLife(previousID, id) || s.Frame < b.last.Frame {
		b.life = 1
	} else if s.Frame > b.last.Frame && b.lastHealth <= 0 && s.Health > 0 {
		b.life++
	}
	id.Life = b.life
	b.last, b.lastHealth = id, s.Health
	// Recurrent actions are cached per frame. Repeated callbacks must use the
	// same history/tracks/previous intent too, rather than advancing History
	// twice and invalidating the target of an already sampled action.
	if b.observation != nil && b.observation.Identity == id {
		o := *b.observation
		o.AgeMS = combatObservationAge(now.Sub(c.planner.World.Updated).Milliseconds(), c.testSynchronous, c.testCombatGo)
		return o
	}
	o := policy.Observe(s, id, c.previous)
	b.weaponRequests.enrich(&o)
	o.AgeMS = combatObservationAge(now.Sub(c.planner.World.Updated).Milliseconds(), c.testSynchronous, c.testCombatGo)
	policy.EnrichEnvironment(&o, s, c.planner.World.Geometry)
	o.Navigation = c.planner.combatNavigationContext()
	b.history.Enrich(&o)
	b.threatMemory.Enrich(&o, s.Defeated)
	if p, ok := b.provider.(interface{ UsesMemoryRoutes() bool }); ok && p.UsesMemoryRoutes() {
		b.memoryRoutes.Enrich(&o, c.planner.Nav, c.planner.World.Geometry)
	}
	if b.previousTarget != nil && policy.SameLife(b.previousTarget.Identity, id) && b.previousTarget.Identity.Frame+1 == id.Frame {
		o.PreviousTarget = b.previousTarget
	}
	b.observation = &o
	return o
}

// Direct mode does not call Planner.command on a valid policy-controlled frame.
// Rules own setup, death and explicitly marked failures. Noncombat travel also
// belongs to rules unless the model explicitly owns the full encounter.
func (c *Client) combatCommand(o policy.Observation, now time.Time) (quake.UserCmd, quake.UserCmd, *policy.Selection, bool) {
	b := &c.combatControl
	sel := &policy.Selection{Mode: b.mode, Owner: "rules"}
	rules := func() (quake.UserCmd, quake.UserCmd, *policy.Selection, bool) {
		b.previousTarget = nil
		cmd := c.planner.command(c.previous)
		return cmd, c.planner.World.Command.proposedCommand, sel, false
	}
	if b.mode == "" || b.mode == "rules" {
		return rules()
	}
	if b.provider == nil {
		sel.Fallback = "provider_unavailable"
		return rules()
	}
	sel.ProviderVersion = b.provider.Version()
	if o.Health <= 0 || o.AgeMS < 0 || o.AgeMS > 300 || o.Identity.Frame != c.latestFrame {
		sel.Fallback = "dead_or_stale"
		return rules()
	}
	if c.idle || c.planner.testSetupHold || c.testCombatBarrier && !c.testCombatGo || c.testHoldPosition || c.shouldHoldOnMap() || c.testTeleportSent && c.latestFrame-c.testTeleportSentFrame < 3 {
		sel.Fallback = "setup_or_harness_override"
		return rules()
	}
	snapshot := c.planner.World.Snapshot
	if b.campaignEvaluation && b.mode == "learned" && c.planner.campaignActive(snapshot) && isHandGrenade(snapshot.Weapon) {
		// The native hand grenade fires on release. Let the sampled throw
		// guard own the cycle even when a new enemy activates learned combat.
		sel.Fallback = "campaign_hand_grenade_cycle"
		return rules()
	}
	grace := combatOcclusionFrames
	if p, ok := b.provider.(*policy.PPO); ok && p.UsesThreatMemory() {
		grace = policy.ThreatMemoryFrames
	}
	active, continuation, fallback := b.engagement.observe(o, c.planner.World.Snapshot.Defeated, grace)
	if p, ok := b.provider.(interface{ OwnsFullEncounter() bool }); ok && p.OwnsFullEncounter() {
		// The explicit model scope owns search as well as visible combat. Never
		// add hidden targets or supervisor outcome counters to the observation.
		active, continuation = true, len(o.Enemies) == 0
	}
	sel.CombatContinuation = continuation
	if !active {
		sel.Fallback = fallback
		return rules()
	}
	supportedFixture := c.testWeaponSwitchFixture == "parasite_blaster" || c.testWeaponSwitchFixture == "parasite_machinegun" || c.testWeaponSwitchFixture == "parasite_shotgun" || multiWeaponFixture(c.testWeaponSwitchFixture)
	fixtureWeapon := (c.testSynchronous || c.testHitscanGuardProbe) && supportedFixture && directHitscanWeapon(o.Weapon)
	stockFixtureWeapon := b.executionContract == policy.StockWeaponsFireCombatExecution && (b.campaignEvaluation || c.testSynchronous && supportedFixture) && directStockWeapon(o.Weapon)
	weaponPolicy, choosesWeapons := b.provider.(interface{ WeaponHeadVersion() string })
	// An equipped pickup must not prevent a weapon-enabled policy from
	// requesting its own replacement. Unsupported firing remains blocked by
	// guardDirectCombat; this does not choose a weapon or enable new projectiles.
	weaponRecovery := (b.campaignEvaluation || (c.testSynchronous || c.testHitscanGuardProbe) && supportedFixture) &&
		choosesWeapons && weaponPolicy.WeaponHeadVersion() == policy.WeaponHeadVersion
	if o.Weapon != "Blaster" && !(b.campaignEvaluation && directHitscanWeapon(o.Weapon)) && !fixtureWeapon && !stockFixtureWeapon && !weaponRecovery {
		sel.Fallback = "pilot_equip_not_ready"
		return rules()
	}
	if c.planner.World.Geometry == nil || c.planner.World.GeometryStatus != "ready" && c.planner.World.GeometryStatus != "available" {
		sel.Fallback = "geometry_unavailable"
		return rules()
	}
	start := time.Now()
	a, focused, err := decideBunk1CombatTarget(b.provider, o, b.campaignEvaluation && b.mode == "learned")
	if p, ok := b.provider.(interface{ LastSample() *policy.Sample }); ok && !focused {
		sel.Sample = p.LastSample()
	}
	sel.Candidate = &a
	var proposed quake.UserCmd
	if err == nil {
		proposed, err = policy.Command(o, a, c.planner.World.Snapshot.DeltaAngles)
	}
	if err != nil {
		sel.Fallback = "invalid_provider: " + err.Error()
		sel.ElapsedUS = time.Since(start).Microseconds()
		return rules()
	}
	occlusionTravel := b.campaignEvaluation && b.mode == "learned" && campaignOcclusionTravel(c.planner.World)
	if b.campaignEvaluation && b.mode == "learned" &&
		(os.Getenv("Q2_CAMPAIGN_QUIET_TRAVEL") == "1" ||
			bunk1CombatFirstTrial(c.planner.World.Snapshot) || ware1CubeTrial(c.planner.World.Snapshot) ||
			c.planner.World.Snapshot.Map == "ware2" || occlusionTravel) &&
		c.quietTravel.ready(c.planner.World, o.Identity.Life) {
		sel.Fallback = "quiet_campaign_navigation"
		sel.ElapsedUS = time.Since(start).Microseconds()
		return rules()
	}
	limited := proposed
	var changes []policy.Intervention
	if b.actionQualityGuard {
		limited, changes = c.planner.guardLearnedCombatAim(o, c.planner.World.Snapshot, a, proposed)
	}
	if occlusionTravel && limited.Buttons&1 != 0 && campaignTargetsOccluded(c.planner.World.Snapshot) {
		limited.Buttons &^= 1
		changes = append(changes, policy.Intervention{Component: "attack", Reason: "campaign_route_occluded"})
	}
	if b.campaignEvaluation && b.mode == "learned" {
		if aimed, ok := c.planner.base3BlasterAim(c.planner.World.Snapshot, a.TargetEntity, limited); ok {
			limited = aimed
			changes = append(changes, policy.Intervention{Component: "aim", Reason: "base3_blaster_clear_launch"})
		} else if aimed, ok := c.planner.base2UphillBlasterAim(c.planner.World.Snapshot, a.TargetEntity, limited); ok {
			limited = aimed
			changes = append(changes, policy.Intervention{Component: "aim", Reason: "base2_blaster_uphill_launch"})
		} else if aimed, ok := c.planner.bunk1GalleryBlasterAim(c.planner.World.Snapshot, a.TargetEntity, limited); ok {
			limited = aimed
			changes = append(changes, policy.Intervention{Component: "aim", Reason: "bunk1_blaster_gallery_launch"})
		} else if checked, reason := c.planner.boss2VerifiedAim(c.planner.World.Snapshot, a.TargetEntity, limited); reason != "" {
			component := "aim"
			if checked.Buttons&1 == 0 {
				component = "attack"
			}
			limited = checked
			changes = append(changes, policy.Intervention{Component: component, Reason: reason})
		}
	}
	if focused {
		changes = append(changes, policy.Intervention{Component: "target", Reason: "bunk1_corridor_focus"})
	}
	if b.diagnosticNominalAim {
		var diagnosticChanges []policy.Intervention
		limited, diagnosticChanges = diagnosticNominalCombatAim(o, a, limited, c.planner.World.Snapshot.DeltaAngles)
		changes = append(changes, diagnosticChanges...)
	}
	guarded, safetyChanges := c.planner.guardDirectCombatEnvironment(c.planner.World.Snapshot, limited, b.checkedWallSlide, b.executionContract == policy.StockWeaponsFireCombatExecution)
	changes = append(changes, safetyChanges...)
	if b.campaignEvaluation && b.mode == "learned" && os.Getenv("Q2_CAMPAIGN_COMBAT_BARREL_ESCAPE") == "1" {
		for _, change := range safetyChanges {
			if change.Reason == "barrel_blast_risk" {
				if move, ok := c.planner.retreatFromCombatBarrel(snapshot, guarded); ok {
					guarded = move
					changes = append(changes, policy.Intervention{Component: "movement", Reason: "combat_barrel_escape"})
				}
				break
			}
		}
	}
	if (b.executionContract == policy.CheckedGroundCombatExecution || b.checkedGroundRequestProbeAllFrames || b.checkedGroundRequestProbeFrame > 0 && o.Identity.Frame == b.checkedGroundRequestProbeFrame) && c.testSynchronous && c.testCombatGo && b.life == 1 {
		var probeChanges []policy.Intervention
		guarded, probeChanges = c.planner.diagnosticCheckedGroundRequest(c.planner.World.Snapshot, limited, guarded, safetyChanges)
		changes = append(changes, probeChanges...)
	}
	if (b.executionContract == policy.CheckedGroundCombatExecution || b.checkedGroundRequestProbeAllFrames || b.stoppedCrouchProbeAllFrames || b.stoppedCrouchProbeFrame > 0 && o.Identity.Frame == b.stoppedCrouchProbeFrame) && c.testSynchronous && c.testCombatGo && b.life == 1 {
		var probeChanges []policy.Intervention
		guarded, probeChanges = c.planner.diagnosticStoppedCrouch(c.planner.World.Snapshot, limited, guarded)
		changes = append(changes, probeChanges...)
	}
	if b.forcedDuckProbeFrame != 0 && (b.forcedDuckProbeFrame == -1 || o.Identity.Frame == b.forcedDuckProbeFrame) && c.testSynchronous && c.testCombatGo && b.life == 1 {
		var probeChanges []policy.Intervention
		guarded, probeChanges = c.planner.diagnosticForcedDuckRequest(c.planner.World.Snapshot, limited, guarded, safetyChanges)
		changes = append(changes, probeChanges...)
	}
	if b.grenadeReleaseProbeFrame > 0 && o.Identity.Frame == b.grenadeReleaseProbeFrame && c.testSynchronous && c.testCombatGo && b.life == 1 {
		var probeChanges []policy.Intervention
		guarded, probeChanges = diagnosticGrenadeRelease(c.planner.World.Snapshot, guarded)
		changes = append(changes, probeChanges...)
	}
	converted := policy.FromCommand(o, proposed, c.planner.World.Snapshot.DeltaAngles, "")
	if b.rocketAimProbeFrame > 0 && o.Identity.Frame == b.rocketAimProbeFrame && b.rocketAimProbePoint != nil && c.testSynchronous && c.testCombatGo && b.life == 1 {
		var probeChanges []policy.Intervention
		guarded, probeChanges = diagnosticRocketSurfaceAim(o, c.planner.World.Snapshot, c.planner.World.Geometry, guarded, *b.rocketAimProbePoint)
		changes = append(changes, probeChanges...)
	}
	if b.earlyRocketSpacing && b.mode == "learned" {
		var spacingChanges []policy.Intervention
		guarded, spacingChanges = c.guardEarlyRocketSpacing(o, guarded)
		changes = append(changes, spacingChanges...)
	}
	spaced := false
	wallMove := ""
	if b.campaignEvaluation && b.mode == "learned" && b.executionContract == policy.StockWeaponsFireCombatExecution && os.Getenv("Q2_CAMPAIGN_COMBAT_WALL") == "1" {
		if next, reason := b.campaignWall.choose(c.planner, snapshot, b.life, limited, guarded, safetyChanges); reason != "" {
			guarded, wallMove = next, reason
			changes = append(changes, policy.Intervention{Component: "movement", Reason: reason})
		}
	}
	if b.campaignEvaluation && b.mode == "learned" && os.Getenv("Q2_CAMPAIGN_CLOSE_SPACING") == "1" {
		if next, ok := b.campaignSpacing.choose(c.planner, snapshot, guarded); ok {
			guarded, spaced = next, true
			changes = append(changes, policy.Intervention{Component: "movement", Reason: "campaign_close_spacing"})
		}
	}
	if math.Abs(converted.PitchDelta-a.PitchDelta) > .01 {
		changes = append(changes, policy.Intervention{Component: "pitch", Reason: "protocol_pitch_limit"})
	}
	sel.CandidateCommand, sel.GuardedCommand, sel.Interventions = &proposed, &guarded, changes
	sel.ElapsedUS = time.Since(start).Microseconds()
	budget := 5 * time.Millisecond
	// Natural Quake II advances at 10 Hz. Reserve half a server tick for
	// local learned inference plus geometry validation; the historical 5 ms
	// pilot budget spuriously replaces valid temporal-policy commands.
	if _, local := b.provider.(*policy.PPO); local && b.campaignEvaluation {
		budget = 50 * time.Millisecond
	}
	enforceBudget := !c.testSynchronous
	if remote, ok := b.provider.(*policy.Remote); ok && c.testSynchronous {
		budget = remote.DecisionBudget()
		enforceBudget = true
	}
	if sel.ElapsedUS > budget.Microseconds() {
		sel.InferenceBudgetExceeded = true
		// Local inference finishes while a synchronous test world is held.
		// Scheduler/GC delays must not inject a rules command into that rollout.
		if enforceBudget {
			sel.Fallback = "inference_budget_exceeded"
			return rules()
		}
	}
	if b.mode == "learned-shadow" {
		return rules()
	}
	sel.Owner = "provider"
	b.previousTarget = nil
	if a.TargetEntity > 0 {
		b.previousTarget = &policy.TargetIntent{Identity: o.Identity, Entity: a.TargetEntity, Track: a.TargetTrack}
	}
	c.planner.World.Command = CommandDecision{MoveSource: "policy", AimSource: "policy", proposedCommand: proposed}
	if wallMove != "" {
		c.planner.World.Command.MoveSource = wallMove
	}
	if spaced {
		c.planner.World.Command.MoveSource = "campaign_close_spacing"
	}
	for _, change := range changes {
		if change.Component == "movement" {
			c.planner.World.Command.MoveLimitReason = change.Reason
		} else {
			c.planner.World.Command.LimitReason = change.Reason
		}
	}
	return guarded, proposed, sel, true
}

func boundedDecision(p policy.Provider, o policy.Observation) (a policy.Action, err error) {
	defer func() {
		if v := recover(); v != nil {
			err = fmt.Errorf("provider panic: %v", v)
		}
	}()
	return p.Decide(o)
}

func machinegunWeapon(weapon string) bool {
	return weapon == "Machinegun" || weapon == "models/weapons/v_machn/tris.md2"
}

// The isolated pilot supports stock Blaster and checked hitscan/ground motion.
// Constraints stop components; they never aim, create a route or add firing.
func (p *Planner) guardDirectCombat(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, []policy.Intervention) {
	return p.guardDirectCombatMotion(s, cmd, false)
}

func (p *Planner) guardDirectCombatMotion(s quake.Snapshot, cmd quake.UserCmd, checkedWallSlide bool) (quake.UserCmd, []policy.Intervention) {
	return p.guardDirectCombatEnvironment(s, cmd, checkedWallSlide, false)
}

func (p *Planner) guardDirectCombatEnvironment(s quake.Snapshot, cmd quake.UserCmd, checkedWallSlide, stockWeapons bool) (quake.UserCmd, []policy.Intervention) {
	changes := []policy.Intervention{}
	stopMove := func(reason string) {
		cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
		changes = append(changes, policy.Intervention{Component: "movement", Reason: reason})
	}
	stopFire := func(reason string) {
		cmd.Buttons &^= 1
		changes = append(changes, policy.Intervention{Component: "attack", Reason: reason})
	}
	g := p.World.Geometry
	if g == nil || !g.HasCollision() {
		stopMove("bsp_unavailable")
		if cmd.Buttons&1 != 0 {
			stopFire("bsp_unavailable")
		}
		return cmd, changes
	}
	probe := cmd
	probe.Up = 0
	predicted := predictCombatGroundStep(s, cmd)
	if predicted != nil {
		dx, dy := predicted.Displacement[0], predicted.Displacement[1]
		step := math.Hypot(dx, dy)
		if hazard := g.GroundMoveHazardStep(p.Nav, s.Self, dx, dy, step); hazard != "" {
			if hazard == "static_hull_blocked" && checkedWallSlide && p.checkedCombatWallMotion(s, cmd) {
				// Preserve the requested command; the engine performs the checked slide.
			} else if reduced, ok := p.checkedCombatMovementComponent(s, cmd, hazard); ok {
				cmd = reduced
				changes = append(changes, policy.Intervention{Component: "movement", Reason: "static_hull_component_clipped"})
			} else {
				stopMove(hazard)
			}
		} else if _, hazard := g.DoorMoveBlockStep(s.Movers, s.Self, dx, dy, step); hazard != "" {
			if reduced, ok := p.checkedCombatMovementComponent(s, cmd, hazard); ok {
				cmd = reduced
				changes = append(changes, policy.Intervention{Component: "movement", Reason: "dynamic_door_component_clipped"})
			} else {
				stopMove(hazard)
			}
		} else if g.HasStaticLethalLasers() && p.laserCommandUnsafe(s, probe) {
			stopMove("static_laser_hazard")
		}
		if cmd.Up > 0 {
			top := s.Self
			top[2] += 32
			if !g.PlayerMoveClear(s.Self, top) {
				cmd.Up = 0
				changes = append(changes, policy.Intervention{Component: "vertical", Reason: "jump_headroom"})
			}
		}
	} else if cmd.Forward != 0 || cmd.Side != 0 || cmd.Up != 0 {
		// Airborne dynamics require a checked trajectory guard before
		// the pilot permits new acceleration there; existing momentum is real.
		stopMove("unsupported_motion_guard")
	}
	if cmd.Forward == 0 && cmd.Side == 0 && cmd.Up == 0 {
		if escape, ok := p.recoverLaserMovement(s, cmd); ok {
			cmd = escape
			changes = append(changes, policy.Intervention{Component: "movement", Reason: "static_laser_escape"})
		}
	}
	if cmd.Buttons&1 != 0 {
		if stockWeapons && stockWeaponNeedsSolo(s.Weapon) && (s.Teammate != nil || s.LastTeammate != nil) {
			// New projectile firing is admitted only in isolated solo training.
			// This contract does not claim multiplayer blast/rail penetration safety.
			stopFire("stock_weapons_solo_only")
		} else if s.Weapon != "Blaster" && !directHitscanWeapon(s.Weapon) && !(stockWeapons && directStockWeapon(s.Weapon)) {
			stopFire("pilot_fixed_weapon")
		} else {
			yaw := float64(int16(uint16(cmd.Yaw)+uint16(s.DeltaAngles[1]))) * 2 * math.Pi / 65536
			pitch := float64(int16(uint16(cmd.Pitch)+uint16(s.DeltaAngles[0]))) * 2 * math.Pi / 65536
			from := s.EyePoint()
			to := from
			to[0] += 1024 * math.Cos(pitch) * math.Cos(yaw)
			to[1] += 1024 * math.Cos(pitch) * math.Sin(yaw)
			to[2] -= 1024 * math.Sin(pitch)
			trace := g.TraceProjectile(from, to)
			if trace.Valid {
				to = trace.End
			}
			if machinegunWeapon(s.Weapon) && hitscanTeammateRisk(s, cmd) {
				stopFire("machinegun_partner_guard")
			}
			if shotgunWeapon(s.Weapon) && hitscanTeammateRisk(s, cmd) {
				stopFire("shotgun_partner_guard")
			}
			if superShotgunWeapon(s.Weapon) && hitscanTeammateRisk(s, cmd) {
				stopFire("supershotgun_partner_guard")
			}
			recentPartner := s.LastTeammate != nil && s.TeammateAgeFrames != nil && *s.TeammateAgeFrames <= 10 && teammateBlocksShot(from, to, *s.LastTeammate)
			if s.Teammate != nil && teammateBlocksShot(from, to, *s.Teammate) || recentPartner || p.teammateEntersProjectile(s, from, to) {
				stopFire("friendly_line_of_fire")
			}
			before := cmd
			saved := p.World.Command
			cmd = p.guardBoltTeammate(s, p.guardBarrelShot(s, cmd))
			if before.Buttons != cmd.Buttons {
				changes = append(changes, policy.Intervention{Component: "attack", Reason: p.World.Command.LimitReason})
			}
			p.World.Command = saved
		}
	}
	return cmd, changes
}

// Only remove a component of the policy's own ground command. Never add speed,
// reverse a direction or invent a detour. Recompute inertia and all movement
// hazards for each candidate; a safe destination alone is insufficient.
func (p *Planner) checkedCombatMovementComponent(s quake.Snapshot, cmd quake.UserCmd, hazard string) (quake.UserCmd, bool) {
	if (hazard != "static_hull_blocked" && hazard != "dynamic_door_blocked") || cmd.Up > 0 || cmd.Forward == 0 || cmd.Side == 0 {
		return cmd, false
	}
	candidates := [2]quake.UserCmd{cmd, cmd}
	candidates[0].Side = 0
	candidates[1].Forward = 0
	// Prefer the smallest change to the requested action when both are safe.
	if math.Abs(float64(cmd.Side)) > math.Abs(float64(cmd.Forward)) {
		candidates[0], candidates[1] = candidates[1], candidates[0]
	}
	g := p.World.Geometry
	for _, candidate := range candidates {
		prediction := predictCombatGroundStep(s, candidate)
		if prediction == nil {
			continue
		}
		dx, dy := prediction.Displacement[0], prediction.Displacement[1]
		step := math.Hypot(dx, dy)
		_, doorHazard := g.DoorMoveBlockStep(s.Movers, s.Self, dx, dy, step)
		if step < .125 || g.GroundMoveHazardStep(p.Nav, s.Self, dx, dy, step) != "" ||
			doorHazard != "" ||
			g.HasStaticLethalLasers() && p.laserCommandUnsafe(s, candidate) {
			continue
		}
		return candidate, true
	}
	return cmd, false
}

// PM_CheckDuck runs before ground acceleration. A grounded negative Up command
// selects the 100-unit crouch speed immediately. On release, use standing speed
// conservatively even if headroom might prevent standing. Geometry checks retain
// the standing hull; this does not authorize passage under a low ceiling.
func predictCombatGroundStep(s quake.Snapshot, cmd quake.UserCmd) *GroundPrediction {
	s.Ducked = cmd.Up < 0
	cmd.Up = 0
	return predictGroundStep(s, cmd)
}
