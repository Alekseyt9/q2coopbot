package bot

import (
	"math"
	"os"
	"q2coopbot/internal/quake"
	"strings"
)

type enemyMotion struct {
	origin, velocity quake.Vec3
	class            string
	frame            int
	stable           bool
	velocityKnown    bool
	velocityChange   float64
	steadyFrames     int
}

func projectileFixtureWeaponReady(fixture, weapon string) bool {
	return fixture == "projectile_blaster" && weapon == "Blaster" ||
		fixture == "projectile_hyper" && strings.Contains(weapon, "/v_hyperb/")
}

func (p *Planner) observeEnemyMotion(s quake.Snapshot) {
	next := make(map[int]enemyMotion, len(s.Enemies))
	for _, e := range s.Enemies {
		m := enemyMotion{origin: e.Origin, class: e.Class, frame: s.Frame}
		old, ok := p.enemyMotion[e.ID]
		if ok && p.World.Snapshot.Map == s.Map && s.Health > 0 && p.World.Snapshot.Health > 0 && old.class == e.Class && old.frame+1 == s.Frame {
			v := quake.Vec3{(e.Origin[0] - old.origin[0]) * 10, (e.Origin[1] - old.origin[1]) * 10, 0}
			if math.Hypot(v[0], v[1]) <= 400 && math.Abs(e.Origin[2]-old.origin[2]) <= 2 {
				m.velocity = v
				m.velocityKnown = true
				m.velocityChange = math.Hypot(v[0]-old.velocity[0], v[1]-old.velocity[1])
				m.stable = old.velocityKnown && m.velocityChange <= 80 && v[0]*old.velocity[0]+v[1]*old.velocity[1] >= 0
				m.steadyFrames = 1
				// Allow snapshot quantization, but restart the history on a turn
				// or acceleration instead of extrapolating a newly chosen course.
				if old.velocityKnown && m.velocityChange <= 8 {
					m.steadyFrames = min(old.steadyFrames+1, 8)
				}
			}
		}
		next[e.ID] = m
	}
	p.enemyMotion = next
}

// Both player blaster variants use speed 1000 in baseq2's Blaster_Fire.
// A bounded horizontal intercept is used only for stable, consecutive sightings.
func (p *Planner) projectileAim(s quake.Snapshot, e quake.Object) (quake.Vec3, float64) {
	point := e.AimPoint()
	if p.TestDisableProjectileLead {
		return point, 0
	}
	weapon := strings.ToLower(s.Weapon)
	if weapon != "blaster" && !strings.Contains(weapon, "/v_hyperb/") {
		return point, 0
	}
	m, ok := p.enemyMotion[e.ID]
	if !ok || !m.stable || m.frame != s.Frame || m.class != e.Class || math.Hypot(m.velocity[0], m.velocity[1]) < 10 {
		return point, 0
	}
	t, ok := interceptTime(s.EyePoint(), point, m.velocity, 1000)
	if !ok || t > 0.75 || math.Hypot(m.velocity[0], m.velocity[1])*t > 128 {
		return point, 0
	}
	// The same frame-to-frame speed change is much more uncertain at a long
	// flight time. Reject lead if that acceleration would add over eight units
	// of displacement. This is a conservative heuristic, not an error guarantee.
	if !projectileMotionReliable(m.velocityChange, t) {
		return point, 0
	}
	if !projectileHistoryReliable(m.steadyFrames, t) {
		return point, 0
	}
	lead := point
	lead[0] += m.velocity[0] * t
	lead[1] += m.velocity[1] * t
	g := p.World.Geometry
	if !g.HasCollision() || !g.ClearShot(point, lead) || !g.ClearShot(s.EyePoint(), lead) || g.DoorShotBlocked(s.Movers, point, lead) || g.DoorShotBlocked(s.Movers, s.EyePoint(), lead) {
		return point, 0
	}
	return lead, t
}

func projectileMotionReliable(velocityChange, flight float64) bool {
	return 0.5*(velocityChange*10)*flight*flight <= 8
}

func projectileHistoryReliable(steadyFrames int, flight float64) bool {
	// Stable observations already cover two intervals, with their acceleration
	// checked separately. Longer flights need a correspondingly steady course.
	return float64(max(2, steadyFrames))*0.1 >= flight
}

func interceptTime(from, to, velocity quake.Vec3, speed float64) (float64, bool) {
	r := quake.Vec3{to[0] - from[0], to[1] - from[1], to[2] - from[2]}
	a, b, c := -speed*speed, 0.0, 0.0
	for i := 0; i < 3; i++ {
		a += velocity[i] * velocity[i]
		b += 2 * r[i] * velocity[i]
		c += r[i] * r[i]
	}
	if speed <= 0 || c <= 0 {
		return 0, false
	}
	if math.Abs(a) < 1e-9 {
		if b >= 0 {
			return 0, false
		}
		return -c / b, true
	}
	d := b*b - 4*a*c
	if d < 0 {
		return 0, false
	}
	t1, t2 := (-b-math.Sqrt(d))/(2*a), (-b+math.Sqrt(d))/(2*a)
	t := math.Inf(1)
	if t1 > 0 {
		t = t1
	}
	if t2 > 0 && t2 < t {
		t = t2
	}
	return t, !math.IsInf(t, 1) && !math.IsNaN(t)
}

func (p *Planner) base3BlasterAim(s quake.Snapshot, targetID int, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if !base3KeyRouteActive(p.World) {
		return cmd, false
	}
	return p.correctCampaignBlasterAim(s, targetID, cmd, 16, 0)
}

func (p *Planner) base2UphillBlasterAim(s quake.Snapshot, targetID int, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "base2" || p.World.Goal != "reach_level_exit" ||
		p.World.Campaign == nil || p.World.Campaign.State != "approach_exit" || !campaignOcclusionTravel(p.World) ||
		x < 395 || x > 680 || y < 2300 || y > 2600 || math.Abs(z+231.875) > 4 {
		return cmd, false
	}
	return p.correctCampaignBlasterAim(s, targetID, cmd, 24, 128)
}

func (p *Planner) bunk1GalleryBlasterAim(s quake.Snapshot, targetID int, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !bunk1CombatFirstTrial(s) || p.World.Campaign == nil || p.World.Goal != "reach_level_exit" ||
		x < -860 || x > -460 || y < -300 || y > -80 || math.Abs(z-24.125) > 4 {
		return cmd, false
	}
	return p.correctCampaignBlasterAim(s, targetID, cmd, 24, 200)
}

// Correct a blocked blaster launch toward the same visible target. Preserve
// the policy's movement and fire decision. Run before the movement guards.
func (p *Planner) correctCampaignBlasterAim(s quake.Snapshot, targetID int, cmd quake.UserCmd, maxTurn, minRise float64) (quake.UserCmd, bool) {
	g := p.World.Geometry
	if targetID <= 0 || s.Weapon != "Blaster" || cmd.Buttons&1 == 0 || s.Ducked != (cmd.Up < 0) ||
		!g.HasCollision() {
		return cmd, false
	}
	for _, target := range s.Enemies {
		if target.ID != targetID || target.ClearShot == nil || !*target.ClearShot {
			continue
		}
		point, _ := p.projectileAim(s, target)
		distance := quake.Distance(s.Self, point)
		if minRise > 0 && point[2]-s.Self[2] < minRise || distance < 48 || distance > campaignCombatRadius(s) ||
			clearCampaignBolt(g, s, cmd, distance) {
			return cmd, false
		}
		adjusted := cmd
		for i := 0; i < 2; i++ {
			_, muzzles, _ := boltLaunchPaths(s, adjusted)
			adjusted.Yaw = quake.YawTo(muzzles[0], point, s.DeltaAngles[1])
			adjusted.Pitch = quake.PitchTo(muzzles[0], point, s.DeltaAngles[0])
		}
		yaw := float64(int16(uint16(adjusted.Yaw) - uint16(cmd.Yaw)))
		pitch := float64(int16(uint16(adjusted.Pitch) - uint16(cmd.Pitch)))
		turn := math.Hypot(yaw, pitch) * 360 / 65536
		if turn < .1 || turn > maxTurn || !clearCampaignBolt(g, s, adjusted, distance) {
			return cmd, false
		}
		return copyRouteMovement(adjusted, cmd, s), true
	}
	return cmd, false
}

func clearCampaignBolt(g *quake.MapInfo, s quake.Snapshot, cmd quake.UserCmd, distance float64) bool {
	axis, muzzles, _ := boltLaunchPaths(s, cmd)
	muzzle := muzzles[0]
	end := muzzle
	for i := range end {
		end[i] += axis[i] * (distance - 24)
	}
	launch := g.TraceProjectile(s.Self, muzzle)
	flight := g.TraceProjectile(muzzle, end)
	return launch.Valid && !launch.StartSolid && launch.Fraction == 1 &&
		flight.Valid && !flight.StartSolid && flight.Fraction == 1 &&
		!g.DoorShotBlocked(s.Movers, s.Self, muzzle) && !g.DoorShotBlocked(s.Movers, muzzle, end)
}

func (p *Planner) boss2VerifiedAim(s quake.Snapshot, targetID int, cmd quake.UserCmd) (quake.UserCmd, string) {
	g := p.World.Geometry
	if s.Map != "boss2" || s.Teammate != nil || cmd.Buttons&1 == 0 || !g.HasCollision() {
		return cmd, ""
	}
	muzzle, reason := boss2HyperMuzzle, "boss2_hyper_launch"
	reserveRail := false
	verifyHyper := strings.Contains(s.Weapon, "/v_hyperb/") && os.Getenv("Q2_BOSS2_HYPER_AIM") == "1"
	if isRailgun(s.Weapon) && os.Getenv("Q2_BOSS2_RAIL_AIM") == "1" {
		muzzle, reason = boss2RailMuzzle, "boss2_rail_launch"
		reserveRail = os.Getenv("Q2_BOSS2_RAIL_RESERVE") == "1"
	} else if !verifyHyper {
		return cmd, ""
	}
	for _, target := range s.Enemies {
		if target.ID != targetID || (target.ModelPath != boss2JorgModel && target.ModelPath != boss2MakronModel) ||
			target.Solid == 31 || target.Solid&31 == 0 ||
			!reserveRail && !verifyHyper && (target.ClearShot == nil || !*target.ClearShot) {
			continue
		}
		radius := float64(target.Solid&31) * 8
		bottom := -float64((target.Solid>>5)&31) * 8
		top := float64((target.Solid>>10)&63)*8 - 32
		if top <= bottom {
			break
		}
		low, high := target.Origin, target.Origin
		low[0], low[1], low[2] = low[0]-radius, low[1]-radius, low[2]+bottom
		high[0], high[1], high[2] = high[0]+radius, high[1]+radius, high[2]+top
		clear := func(shot quake.UserCmd) bool {
			from, axis := muzzle(s, shot)
			end := from
			for i := range end {
				end[i] += 8192 * axis[i]
			}
			fraction, hit := learnedRayBox(from, end, low, high)
			if !hit {
				return false
			}
			for i := range end {
				end[i] = from[i] + (end[i]-from[i])*fraction
			}
			launch, _ := g.TraceProjectileWithObservedMovers(s.Self, from, s.Movers)
			flight, _ := g.TraceProjectileWithObservedMovers(from, end, s.Movers)
			return launch.Valid && launch.Fraction == 1 && flight.Valid && flight.Fraction == 1
		}
		if clear(cmd) {
			return cmd, ""
		}
		adjusted, point := cmd, target.AimPoint()
		for i := 0; i < 2; i++ {
			from, _ := muzzle(s, adjusted)
			adjusted.Yaw = quake.YawTo(from, point, s.DeltaAngles[1])
			adjusted.Pitch = quake.PitchTo(from, point, s.DeltaAngles[0])
		}
		yaw := float64(int16(uint16(adjusted.Yaw) - uint16(cmd.Yaw)))
		pitch := float64(int16(uint16(adjusted.Pitch) - uint16(cmd.Pitch)))
		if math.Hypot(yaw, pitch)*360/65536 <= 25 && clear(adjusted) {
			return copyRouteMovement(adjusted, cmd, s), reason
		}
		cmd.Buttons &^= 1
		return cmd, reason
	}
	if reserveRail {
		// Hold the limited slugs until a live boss has a usable collision
		// box and the shot can be verified from the weapon's muzzle.
		cmd.Buttons &^= 1
		return cmd, "boss2_rail_hold"
	}
	if verifyHyper {
		cmd.Buttons &^= 1
		return cmd, "boss2_hyper_hold"
	}
	return cmd, ""
}

func boss2RailMuzzle(s quake.Snapshot, cmd quake.UserCmd) (quake.Vec3, quake.Vec3) {
	axis, muzzles, _ := boltLaunchPaths(s, cmd)
	start := muzzles[0]
	yaw := float64(int16(uint16(cmd.Yaw)+uint16(s.DeltaAngles[1]))) * 2 * math.Pi / 65536
	for i := range start {
		start[i] -= 24 * axis[i]
	}
	start[0] -= math.Sin(yaw)
	start[1] += math.Cos(yaw)
	return start, axis
}

func boss2HyperMuzzle(s quake.Snapshot, cmd quake.UserCmd) (quake.Vec3, quake.Vec3) {
	axis, muzzles, _ := boltLaunchPaths(s, cmd)
	start := muzzles[0]
	rotation := float64(s.GunFrame-5) * 2 * math.Pi / 6
	for i := range start {
		start[i] -= 4 * math.Sin(rotation) * axis[i]
	}
	start[2] += 4 * math.Cos(rotation)
	return start, axis
}
