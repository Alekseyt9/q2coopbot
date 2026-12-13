package bot

import "q2coopbot/internal/quake"

// LaserEvidence describes the network observation behind the laser guard.
// An absent beam is unknown unless its entity was removed in a stable view.
type LaserEvidence struct {
	Origin quake.Vec3 `json:"origin"`
	State  string     `json:"state"`
	Reason string     `json:"reason,omitempty"`
	Frame  int        `json:"frame"`
}

type laserMemory struct {
	pendingFrame int
	pendingSelf  quake.Vec3
	offUntil     int
	lastOn       int
	offReason    string
}

func sameNearbyMovers(a, b []quake.Mover, self, emitter quake.Vec3) bool {
	relevant := func(m quake.Mover) bool {
		return quake.Distance(m.Origin, self) < 320 || quake.Distance(m.Origin, emitter) < 320
	}
	for _, x := range a {
		if !relevant(x) {
			continue
		}
		found := false
		for _, y := range b {
			if x.ID == y.ID && x.Model == y.Model && quake.Distance(x.Origin, y.Origin) < 1 {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	for _, y := range b {
		if !relevant(y) {
			continue
		}
		found := false
		for _, x := range a {
			if x.ID == y.ID && x.Model == y.Model && quake.Distance(x.Origin, y.Origin) < 1 {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func beamAt(beams []quake.BeamObservation, origin quake.Vec3) (quake.BeamObservation, bool) {
	for _, beam := range beams {
		if quake.Distance(beam.Origin, origin) < 1 {
			return beam, true
		}
	}
	return quake.BeamObservation{}, false
}

func removedID(ids []int, id int) bool {
	for _, removed := range ids {
		if removed == id {
			return true
		}
	}
	return false
}

func (p *Planner) observeLasers(previous, s quake.Snapshot) {
	p.World.LaserEvidence = nil
	if p.World.Geometry == nil || !p.World.Geometry.HasStaticLethalLasers() {
		return
	}
	// A repeated observation of the current native frame is not a map
	// restart. Keep one-shot relay evidence, but an observed live beam
	// below still revokes the corresponding clearance immediately.
	if previous.Frame > s.Frame || previous.Map != "" && previous.Map != s.Map {
		p.laserEvidence = nil
		p.base3KeyGunnerID = 0
	}
	if p.laserEvidence == nil {
		p.laserEvidence = make(map[quake.Vec3]*laserMemory)
	}
	fuseTransition := p.ware1FuseLaserTransition(previous, s)
	base3Transition := p.base3KeyLaserTransition(previous, s)
	yellowLaserOff := p.prisonYellowLaserEvidence(s)
	for _, origin := range p.World.Geometry.StaticLethalLaserOrigins() {
		continuous := previous.Map == s.Map && previous.Frame > 0 && s.Frame == previous.Frame+1 &&
			previous.Suppressed == 0 && s.Suppressed == 0 && sameNearbyMovers(previous.Movers, s.Movers, s.Self, origin)
		stable := continuous && quake.Distance(previous.Self, s.Self) < 4
		memory := p.laserEvidence[origin]
		if memory == nil {
			memory = &laserMemory{}
			p.laserEvidence[origin] = memory
		}
		if !continuous {
			memory.pendingFrame, memory.offUntil = 0, 0
		}
		state := "unknown"
		reason := "unstable_view"
		if _, on := beamAt(s.Beams, origin); on {
			memory.pendingFrame, memory.offUntil, memory.lastOn = 0, 0, s.Frame
			memory.offReason = ""
			state = "on"
			reason = "network_beam"
		} else if yellowLaserOff[origin] {
			state, reason = "off", "jail2_yellow_laser_switch"
		} else if fuseTransition[origin] || base3Transition[origin] || memory.offReason != "" {
			if fuseTransition[origin] {
				memory.offReason = "ware1_fuse_relay"
			}
			if base3Transition[origin] {
				memory.offReason = "base3_key_gunner_defeated"
			}
			state, reason = "off", memory.offReason
		} else if stable && memory.pendingFrame == previous.Frame && quake.Distance(memory.pendingSelf, s.Self) < 4 {
			memory.pendingFrame = 0
			memory.offUntil = s.Frame + 6
			state = "off"
			reason = "stable_absence"
		} else {
			if memory.pendingFrame > 0 && (!stable || s.Frame > memory.pendingFrame+1) {
				memory.pendingFrame = 0
			}
			if stable {
				reason = "no_complete_absence"
				if old, seen := beamAt(previous.Beams, origin); seen && (removedID(s.RemovedEntities, old.ID) || s.DeltaFrame <= 0) {
					memory.pendingFrame, memory.pendingSelf = s.Frame, s.Self
					reason = "pending_absence"
				}
			}
			if memory.offUntil >= s.Frame && memory.offUntil > 0 {
				state = "off"
				reason = "recent_absence"
			}
		}
		p.World.LaserEvidence = append(p.World.LaserEvidence, LaserEvidence{Origin: origin, State: state, Reason: reason, Frame: s.Frame})
	}
}

func (p *Planner) laserOffOrigins(frame int) []quake.Vec3 {
	var off []quake.Vec3
	for origin, memory := range p.laserEvidence {
		if memory.offReason != "" || memory.offUntil >= frame && memory.offUntil > 0 {
			off = append(off, origin)
		}
	}
	for _, evidence := range p.World.LaserEvidence {
		if evidence.Frame == frame && evidence.State == "off" && evidence.Reason == "jail2_yellow_laser_switch" {
			off = append(off, evidence.Origin)
		}
	}
	return off
}

func (p *Planner) prisonYellowLaserEvidence(s quake.Snapshot) map[quake.Vec3]bool {
	if !p.jail2YellowSwitchPressed || !p.campaignActive(s) || s.Map != "jail2" && s.Map != "jail3" {
		return nil
	}
	// The native cross-level targets run after the beams spawn. Keep the
	// ordinary hazard guard during the first second of the destination map.
	if s.Map == "jail3" && s.Frame < 24 {
		return nil
	}
	off := make(map[quake.Vec3]bool)
	for _, entity := range p.World.Geometry.Entities {
		if entity.Class != "target_laser" || entity.SpawnFlags&1 == 0 {
			continue
		}
		targeted := s.Map == "jail2" && entity.TargetName == "t149" ||
			s.Map == "jail3" && (entity.TargetName == "t68" || entity.TargetName == "t69")
		if !targeted {
			continue
		}
		if _, on := beamAt(s.Beams, entity.Origin); on {
			p.jail2YellowSwitchPressed = false
			return nil
		}
		off[entity.Origin] = true
	}
	return off
}

// On base3 the key-corridor gunner can pursue the player outside the corridor.
// Match its death to the loss of both beams across consecutive observations.
func (p *Planner) base3KeyLaserTransition(previous, s quake.Snapshot) map[quake.Vec3]bool {
	if s.Map == "base3" && p.base3KeyGunnerDefeated(s) {
		return map[quake.Vec3]bool{base3KeyLaserOrigins[0]: true, base3KeyLaserOrigins[1]: true}
	}
	if s.Map != "base3" || previous.Map != s.Map || previous.Frame+1 != s.Frame ||
		previous.Suppressed != 0 || s.Suppressed != 0 {
		return nil
	}
	deadNearSpawn, diedThisFrame := false, false
	for _, enemy := range s.Defeated {
		if enemy.Class != "monster_gunner" {
			continue
		}
		deadNearSpawn = deadNearSpawn || quake.Distance(enemy.Origin, quake.Vec3{-536, -472, -272}) <= 144
		for _, alive := range previous.Enemies {
			diedThisFrame = diedThisFrame || alive.ID == enemy.ID && alive.Class == enemy.Class
		}
	}
	diedThisFrame = diedThisFrame && quake.Distance(previous.Self, s.Self) <= 32
	stable := deadNearSpawn && quake.Distance(previous.Self, s.Self) < 4
	if !stable && !diedThisFrame {
		return nil
	}
	off := make(map[quake.Vec3]bool, 2)
	for _, origin := range base3KeyLaserOrigins {
		memory := p.laserEvidence[origin]
		_, on := beamAt(s.Beams, origin)
		before, wasOn := beamAt(previous.Beams, origin)
		removedOnDeath := diedThisFrame && wasOn && (s.DeltaFrame <= 0 || removedID(s.RemovedEntities, before.ID))
		confirmedStable := stable && memory != nil &&
			memory.pendingFrame == previous.Frame && memory.lastOn == previous.Frame-1
		if on || !sameNearbyMovers(previous.Movers, s.Movers, s.Self, origin) ||
			(!removedOnDeath && !confirmedStable) {
			return nil
		}
		off[origin] = true
	}
	return off
}

// The authored gunner toggles this laser pair on death. Remember the entity
// seen at its spawn so a kill outside the lasers' visibility can count.
func (p *Planner) base3KeyGunnerDefeated(s quake.Snapshot) bool {
	if p.base3KeyGunnerID < 0 || p.World.Geometry == nil {
		return false
	}
	if p.base3KeyGunnerID == 0 {
		spawn := quake.Vec3{-536, -472, -272}
		for _, gunner := range s.Enemies {
			if gunner.Class != "monster_gunner" || quake.Distance(gunner.Origin, spawn) > 24 {
				continue
			}
			authoredGunner, beams := false, 0
			for _, e := range p.World.Geometry.Entities {
				authoredGunner = authoredGunner || e.Class == gunner.Class && e.Origin == spawn &&
					e.TargetName == "t142" && e.Target == "t145"
				if e.Class == "target_laser" && e.TargetName == "t145" && e.SpawnFlags&1 != 0 &&
					(e.Origin == base3KeyLaserOrigins[0] || e.Origin == base3KeyLaserOrigins[1]) {
					beams++
				}
			}
			if authoredGunner && beams == len(base3KeyLaserOrigins) {
				p.base3KeyGunnerID = gunner.ID
			}
			break
		}
	}
	for _, enemy := range s.Defeated {
		if p.base3KeyGunnerID > 0 && enemy.ID == p.base3KeyGunnerID && enemy.Class == "monster_gunner" {
			for _, origin := range base3KeyLaserOrigins {
				if _, on := beamAt(s.Beams, origin); on {
					return false
				}
			}
			p.base3KeyGunnerID = -1
			return true
		}
	}
	return false
}

// The fuse's one-shot pickup fires a delayed relay. In the native corridor,
// all of its beams disappear together while the bot is still beside them.
func (p *Planner) ware1FuseLaserTransition(previous, s quake.Snapshot) map[quake.Vec3]bool {
	if !ware1CubeTrial(s) || !p.ware1Cubes.fusePicked || previous.Map != s.Map ||
		previous.Frame+1 != s.Frame || previous.Suppressed != 0 || s.Suppressed != 0 ||
		len(previous.Beams) == 0 || len(s.Beams) >= len(previous.Beams) {
		return nil
	}
	origins := p.ware1FuseOrigins()
	removed := make(map[quake.Vec3]bool)
	for _, origin := range origins {
		beam, wasOn := beamAt(previous.Beams, origin)
		_, stillOn := beamAt(s.Beams, origin)
		if !wasOn || stillOn || (s.DeltaFrame > 0 && !removedID(s.RemovedEntities, beam.ID)) {
			return nil
		}
		removed[origin] = true
	}
	if len(removed) != 8 {
		return nil
	}
	return removed
}

func (p *Planner) ware1FuseOrigins() []quake.Vec3 {
	g := p.World.Geometry
	if g == nil || g.Name != "ware1" {
		return nil
	}
	sources, fuseRelay := 0, false
	var origins []quake.Vec3
	for _, e := range g.Entities {
		if e.Target == "t290" {
			sources++
			fuseRelay = e.Class == "trigger_relay" && e.TargetName == "t287"
		}
		if e.Class == "target_laser" && e.TargetName == "t290" && e.SpawnFlags&1 != 0 {
			origins = append(origins, e.Origin)
		}
	}
	if sources != 1 || !fuseRelay || len(origins) != 8 {
		return nil
	}
	return origins
}

func (p *Planner) ware1FuseConfirmed() bool {
	if !p.ware1Cubes.fusePicked {
		return false
	}
	origins := p.ware1FuseOrigins()
	for _, o := range origins {
		if m := p.laserEvidence[o]; m == nil || m.offReason != "ware1_fuse_relay" {
			return false
		}
	}
	return len(origins) == 8
}

func (p *Planner) restoreWare1Fuse(s quake.Snapshot) {
	if s.Map != "ware1" || !p.ware1Cubes.fusePicked {
		return
	}
	origins := p.ware1FuseOrigins()
	for _, o := range origins {
		if _, live := beamAt(s.Beams, o); live {
			return
		}
	}
	if p.laserEvidence == nil {
		p.laserEvidence = make(map[quake.Vec3]*laserMemory)
	}
	for _, o := range origins {
		p.laserEvidence[o] = &laserMemory{offReason: "ware1_fuse_relay"}
	}
}
