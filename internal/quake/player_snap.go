package quake

import "math"

// SnapPlayerPosition applies protocol 34's eighth-unit grid after pmove.
// Prefer truncation, then try the neighboring corner on each axis in the
// server's order. False tells the caller to keep the previous safe position.
func (m *MapInfo) SnapPlayerPosition(pos Vec3, ducked bool, movers []Mover, bodies []Object) (Vec3, bool) {
	var base, offset Vec3
	for axis, x := range pos {
		if math.IsNaN(x) || math.IsInf(x, 0) || x < -4096 || x >= 4096 {
			return Vec3{}, false
		}
		base[axis] = math.Trunc(x*8) / 8
		if x != base[axis] {
			offset[axis] = math.Copysign(.125, x)
		}
	}
	for _, mask := range [...]int{0, 4, 1, 2, 3, 5, 6, 7} {
		candidate := base
		for axis := range candidate {
			if mask&(1<<axis) != 0 {
				candidate[axis] += offset[axis]
			}
		}
		if candidate[0] >= 4096 || candidate[1] >= 4096 || candidate[2] >= 4096 {
			continue
		}
		tr := m.TracePlayerWithEntities(candidate, candidate, ducked, movers, bodies)
		if tr.Valid && !tr.AllSolid && !tr.StartSolid {
			return candidate, true
		}
	}
	return Vec3{}, false
}
