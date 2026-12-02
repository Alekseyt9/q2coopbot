package quake

import "math"

type laserBeam struct {
	start, end Vec3
	damage     int
}

// Lasers with START_ON are treated as hazards until live state can prove they
// are off. A switchable beam may therefore be conservatively blocked.
func (m *MapInfo) initStaticLasers() {
	if m == nil || !m.HasCollision() {
		return
	}
	for _, e := range m.Entities {
		if e.Class != "target_laser" || e.SpawnFlags&1 == 0 || e.Damage < 50 {
			continue
		}
		yaw, pitch := e.Angles[1]*math.Pi/180, e.Angles[0]*math.Pi/180
		direction := Vec3{math.Cos(pitch) * math.Cos(yaw), math.Cos(pitch) * math.Sin(yaw), -math.Sin(pitch)}
		if e.Target != "" {
			// A path corner is a stationary point. Other targets can move,
			// so their authored position cannot establish a static beam.
			var target *MapEntity
			for i := range m.Entities {
				candidate := &m.Entities[i]
				if candidate.TargetName != e.Target {
					continue
				}
				if candidate.Class != "path_corner" || target != nil {
					target = nil
					break
				}
				target = candidate
			}
			if target == nil {
				continue
			}
			length := Distance(target.Origin, e.Origin)
			if length < 1 {
				continue
			}
			for axis := range direction {
				direction[axis] = (target.Origin[axis] - e.Origin[axis]) / length
			}
		}
		full := Vec3{e.Origin[0] + 2048*direction[0], e.Origin[1] + 2048*direction[1], e.Origin[2] + 2048*direction[2]}
		length := 2048.0
		if !m.ClearShot(e.Origin, full) {
			lo, hi := 0.0, length
			for i := 0; i < 14; i++ {
				mid := (lo + hi) / 2
				point := Vec3{e.Origin[0] + mid*direction[0], e.Origin[1] + mid*direction[1], e.Origin[2] + mid*direction[2]}
				if m.ClearShot(e.Origin, point) {
					lo = mid
				} else {
					hi = mid
				}
			}
			length = lo
		}
		if length < 8 {
			continue
		}
		m.laserBeams = append(m.laserBeams, laserBeam{start: e.Origin, end: Vec3{e.Origin[0] + length*direction[0], e.Origin[1] + length*direction[1], e.Origin[2] + length*direction[2]}, damage: e.Damage})
	}
}

func (m *MapInfo) HasStaticLethalLasers() bool { return m != nil && len(m.laserBeams) > 0 }

func (m *MapInfo) StaticLethalLaserOrigins() []Vec3 {
	if m == nil {
		return nil
	}
	result := make([]Vec3, 0, len(m.laserBeams))
	for _, beam := range m.laserBeams {
		result = append(result, beam.start)
	}
	return result
}

// LaserMoveHazard checks the standing player's full hull plus a small margin
// along a planned ground segment. It is conservative near a beam end.
func (m *MapInfo) LaserMoveHazard(from, to Vec3) bool {
	return m.LaserMoveHazardExcept(from, to, nil)
}

// LaserMoveHazardExcept omits only emitters with fresh off evidence. Unknown
// emitters remain hazardous, including start-on beams outside the PVS.
func (m *MapInfo) LaserMoveHazardExcept(from, to Vec3, off []Vec3) bool {
	if m == nil {
		return false
	}
	distance := Horizontal(from, to)
	steps := int(math.Ceil(distance / 4))
	if steps < 1 {
		steps = 1
	}
	for _, beam := range m.laserBeams {
		skipped := false
		for _, origin := range off {
			if Distance(beam.start, origin) < 1 {
				skipped = true
				break
			}
		}
		if skipped {
			continue
		}
		for i := 0; i <= steps; i++ {
			t := float64(i) / float64(steps)
			p := Vec3{from[0] + t*(to[0]-from[0]), from[1] + t*(to[1]-from[1]), from[2] + t*(to[2]-from[2])}
			dx, dy := beam.end[0]-beam.start[0], beam.end[1]-beam.start[1]
			den := dx*dx + dy*dy
			if den < 1 {
				continue
			}
			u := math.Max(0, math.Min(1, ((p[0]-beam.start[0])*dx+(p[1]-beam.start[1])*dy)/den))
			x, y, z := beam.start[0]+u*dx, beam.start[1]+u*dy, beam.start[2]+u*(beam.end[2]-beam.start[2])
			if math.Abs(p[0]-x) <= 22 && math.Abs(p[1]-y) <= 22 && z >= p[2]-28 && z <= p[2]+36 {
				return true
			}
		}
	}
	return false
}

func laserOverlapDepth(p Vec3, beam laserBeam) float64 {
	dx, dy := beam.end[0]-beam.start[0], beam.end[1]-beam.start[1]
	den := dx*dx + dy*dy
	if den < 1 {
		return 0
	}
	u := math.Max(0, math.Min(1, ((p[0]-beam.start[0])*dx+(p[1]-beam.start[1])*dy)/den))
	x, y, z := beam.start[0]+u*dx, beam.start[1]+u*dy, beam.start[2]+u*(beam.end[2]-beam.start[2])
	return max(0, min(22-math.Abs(p[0]-x), 22-math.Abs(p[1]-y), z-p[2]+28, p[2]+36-z))
}

func (m *MapInfo) laserEscapeProgress(from, to Vec3, off []Vec3) (float64, bool) {
	steps := max(1, int(math.Ceil(Distance(from, to))))
	gain := 0.0
	for _, beam := range m.laserBeams {
		inactive := false
		for _, origin := range off {
			if Distance(beam.start, origin) < 1 {
				inactive = true
				break
			}
		}
		if inactive {
			continue
		}
		start := laserOverlapDepth(from, beam)
		last := start
		for i := 1; i <= steps; i++ {
			fraction := float64(i) / float64(steps)
			point := Vec3{from[0] + fraction*(to[0]-from[0]), from[1] + fraction*(to[1]-from[1]), from[2] + fraction*(to[2]-from[2])}
			depth := laserOverlapDepth(point, beam)
			if depth > last+1e-6 {
				return 0, false
			}
			last = depth
		}
		gain += start - last
	}
	return gain, gain > 0
}
