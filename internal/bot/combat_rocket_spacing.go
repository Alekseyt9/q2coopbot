package bot

import (
	"fmt"
	"math"

	"q2coopbot/internal/policy"
	"q2coopbot/internal/quake"
)

type rocketSpacingRisk struct {
	contact quake.Vec3
	kind    string
	barrel  int
}

func predictRocketSpacingRisk(world *quake.MapInfo, o policy.Observation, s quake.Snapshot, cmd quake.UserCmd) rocketSpacingRisk {
	if world == nil || !world.HasCollision() {
		return rocketSpacingRisk{}
	}
	owner := s.Self
	if p := predictCombatGroundStep(s, cmd); p != nil {
		for axis := range owner {
			owner[axis] += p.Displacement[axis]
		}
	}
	const angle = 2 * math.Pi / 65536
	yaw := float64(int16(uint16(cmd.Yaw)+uint16(s.DeltaAngles[1]))) * angle
	pitch := float64(int16(uint16(cmd.Pitch)+uint16(s.DeltaAngles[0]))) * angle
	forward := quake.Vec3{math.Cos(pitch) * math.Cos(yaw), math.Cos(pitch) * math.Sin(yaw), -math.Sin(pitch)}
	muzzle := owner
	muzzle[2] += s.EyePoint()[2] - s.Self[2] - 8
	tip := muzzle
	for i, axis := range forward {
		muzzle[i] += 8 * axis
		tip[i] = muzzle[i] + 260*axis
	}
	static := world.TraceProjectile(muzzle, tip)
	if !static.Valid {
		return rocketSpacingRisk{}
	}
	time, contact := static.Fraction, static.Fraction < 1 && !static.Sky
	if static.StartSolid {
		time, contact = 0, true
	}
	for _, e := range o.Enemies {
		if e.Solid == nil || e.ClearShot == nil || !*e.ClearShot {
			continue
		}
		body := quake.Object{Solid: *e.Solid}
		lo, hi, ok := body.SolidBounds()
		if !ok {
			continue
		}
		flight := e.Distance / 650
		for i, v := range e.Relative {
			position := o.Position[i] + v
			shift := 0.
			if e.Velocity != nil {
				shift = (*e.Velocity)[i] * min(.35, flight)
			}
			lo[i] += position + min(0, shift) - 3
			hi[i] += position + max(0, shift) + 3
		}
		if f, ok := learnedRayBox(muzzle, tip, lo, hi); ok && f <= time {
			time, contact = f, true
		}
	}
	for _, prop := range s.Barrels {
		lo, hi := prop.Origin, prop.Origin
		lo[0], lo[1], lo[2] = lo[0]-24, lo[1]-24, lo[2]-8
		hi[0], hi[1], hi[2] = hi[0]+24, hi[1]+24, hi[2]+48
		if f, ok := learnedRayBox(muzzle, tip, lo, hi); ok && f <= time {
			time, contact = f, true
		}
	}
	if !contact {
		return rocketSpacingRisk{}
	}
	at := muzzle
	for i, axis := range forward {
		at[i] += 260 * time * axis
	}
	self := min(quake.Distance(owner, at), quake.Distance(s.Self, at))
	if self <= 120 {
		return rocketSpacingRisk{contact: at, kind: "rocket_splash"}
	}
	for _, barrel := range s.Barrels {
		center := barrel.Origin
		center[2] += 20
		d := min(quake.Distance(s.Self, center), quake.Distance(owner, center))
		if d <= 190 && quake.Distance(at, center) <= 140 {
			return rocketSpacingRisk{contact: at, kind: "barrel_splash", barrel: barrel.ID}
		}
	}
	return rocketSpacingRisk{}
}

type earlyRocketSpacingState struct {
	life     policy.Identity
	last     int
	ammo     int16
	equipped bool
	until    int
	done     bool
}

const earlyRocketSpacingTicks = 12

func validateEarlyRocketSpacing(cfg Config, contract string) error {
	if !cfg.TestEarlyRocketSpacing {
		return nil
	}
	if !cfg.TestSynchronous || !cfg.TestCombatBarrier || !cfg.TestCombatOnly ||
		cfg.Host != "127.0.0.1" || cfg.CombatMode != "learned" || !cfg.CombatCapture ||
		!cfg.CombatCheckedWallSlide || contract != policy.StockWeaponsFireCombatExecution ||
		cfg.CheckpointRestore != "" || cfg.CheckpointControl != "" || cfg.CombatDiagnosticNominalAim ||
		cfg.TestRocketAimProbeFrame != 0 || cfg.TestForcedDuckProbeFrame != 0 {
		return fmt.Errorf("early rocket spacing requires a captured local synchronous stock-weapon combat fixture")
	}
	return nil
}

func (c *Client) guardEarlyRocketSpacing(o policy.Observation, cmd quake.UserCmd) (quake.UserCmd, []policy.Intervention) {
	b := &c.combatControl
	// The test barrier opens two frames before the fixed fixture release.
	if !b.earlyRocketSpacing || !c.testSynchronous || !c.testCombatGo || c.checkpointRestored ||
		o.Identity.Life != 1 || o.Identity.Frame <= c.testCombatGoFrame+2 {
		return cmd, nil
	}
	state := &b.earlyRocketState
	frame := o.Identity.Frame
	if !policy.SameLife(state.life, o.Identity) || frame < state.last {
		*state = earlyRocketSpacingState{life: o.Identity}
	}
	hasRocket := policy.EquippedWeaponName(o.Weapon) == "Rocket Launcher"
	if hasRocket && state.equipped && frame == state.last+1 && o.Ammo < state.ammo {
		state.done = true
	}
	state.last, state.ammo, state.equipped = frame, o.Ammo, hasRocket
	if state.done || state.until != 0 && frame >= state.until ||
		!hasRocket || o.Health <= 0 || o.Ammo <= 0 || o.GunFrame < 7 || o.GunFrame > 50 {
		return cmd, nil
	}
	target := nearestSpacingEnemy(o)
	if target == nil {
		return cmd, nil
	}
	ready := policy.ObservedWeaponTriggerPhase(o.Weapon, o.GunFrame, int(o.Ammo))
	if ready && cmd.Buttons&1 == 0 {
		return cmd, nil
	}
	risk := predictRocketSpacingRisk(c.planner.World.Geometry, o, c.planner.World.Snapshot, cmd)
	if risk.kind == "" {
		return cmd, nil
	}
	if state.until == 0 {
		state.until = frame + earlyRocketSpacingTicks
	}

	original := cmd
	if ready {
		cmd.Buttons &^= 1
	}
	cmd = c.chooseRocketSpacingMove(*target, cmd, risk)
	var changes []policy.Intervention
	if cmd.Forward != original.Forward || cmd.Side != original.Side {
		changes = append(changes, policy.Intervention{Component: "movement", Reason: "early_rocket_separation"})
	}
	if cmd.Buttons != original.Buttons {
		changes = append(changes, policy.Intervention{Component: "attack", Reason: risk.kind})
	}
	return cmd, changes
}

func nearestSpacingEnemy(o policy.Observation) *policy.Enemy {
	var target *policy.Enemy
	for i := range o.Enemies {
		e := &o.Enemies[i]
		if e.Class != "monster_insane" && e.ClearShot != nil && *e.ClearShot &&
			(target == nil || e.Distance < target.Distance) {
			target = e
		}
	}
	return target
}

func checkedRocketDisplacement(p *Planner, s quake.Snapshot, cmd quake.UserCmd, danger quake.Vec3) (float64, bool) {
	path := predictPmoveGround(s, cmd, p.World.Geometry)
	if path == nil || !p.checkedCombatMotionPaths(s, cmd, path) {
		return 0, false
	}
	before := quake.Distance(s.Self, danger)
	gain := quake.Distance(path.Position, danger) - before
	if path.Alternative != nil {
		gain = min(gain, quake.Distance(path.Alternative.Position, danger)-before)
	}
	return gain, true
}

// Search a small set of grounded ways to gain distance from the predicted
// contact. Leave aiming and firing control to their existing stages.
func (c *Client) chooseRocketSpacingMove(target policy.Enemy, cmd quake.UserCmd, risk rocketSpacingRisk) quake.UserCmd {
	p := c.planner
	s := p.World.Snapshot
	if !s.OnGround || cmd.Up > 0 || p.World.Geometry == nil || !p.World.Geometry.MovementComplete() {
		return cmd
	}
	danger := risk.contact
	if risk.barrel != 0 {
		for _, barrel := range s.Barrels {
			if barrel.ID == risk.barrel {
				danger = barrel.Origin
				danger[2] += 20
				break
			}
		}
	}
	en := s.Self
	for i := range en {
		en[i] += target.Relative[i]
	}
	heading := math.Atan2(s.Self[1]-danger[1], s.Self[0]-danger[0])
	current, known := checkedRocketDisplacement(p, s, cmd, danger)
	if !known {
		current = 0
	}
	best, gain := cmd, max(0, current)
	for _, turn := range []float64{0, -.25, .25, -.5, .5} {
		a := heading + math.Pi*turn
		try := worldMove(cmd, s, math.Cos(a), math.Sin(a), 320, true)
		try, _ = p.guardDirectCombatEnvironment(s, try, c.combatControl.checkedWallSlide, true)
		if try.Forward == cmd.Forward && try.Side == cmd.Side {
			continue
		}
		value, ok := checkedRocketDisplacement(p, s, try, danger)
		if !ok || value < gain+1 {
			continue
		}
		if keep, ok := checkedRocketDisplacement(p, s, try, en); !ok || keep < -2 {
			continue
		}
		best, gain = try, value
	}
	return best
}
