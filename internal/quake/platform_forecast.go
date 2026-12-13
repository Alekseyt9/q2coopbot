package quake

import "math"

// forecastLiftDelta predicts vertical doors and platforms from the two last
// origins. At a stop, linear extrapolation can place the player beyond
// the shaft, or inside the floor. A func_train can have additional stops
// and is deliberately left to the ordinary translation estimate.
func (m *MapInfo) forecastLiftDelta(last, live Mover) (float64, bool) {
	model, ok := m.Model(live.Model)
	if !ok || last.Origin[0] != live.Origin[0] || last.Origin[1] != live.Origin[1] ||
		last.Model != live.Model || last.ID != live.ID || last.Origin[2] == live.Origin[2] {
		return 0, false
	}
	for _, e := range m.Entities {
		door := e.Class == "func_door" && (e.Angles == (Vec3{0, -1, 0}) || e.Angles == (Vec3{0, -2, 0}))
		if e.Model != live.Model || e.Class != "func_plat" && !door {
			continue
		}
		rise := e.Height
		if rise == 0 || door {
			lip := e.Lip
			if lip == 0 {
				lip = 8
			}
			// CM_LoadSubmodels expands both extremes of the BSP model by 1.
			rise = model.Max[2] - model.Min[2] + 2 - lip
		}
		top := e.Origin[2]
		if door && e.Angles[1] == -1 {
			top += rise
		}
		bottom := top - rise
		pos, prev := live.Origin[2], last.Origin[2]
		if !(rise > 0 && rise < 65536) || pos < bottom-1 || pos > top+1 || prev < bottom-1 || prev > top+1 {
			return 0, false
		}
		speed := math.Abs(pos - prev)
		remaining := top - pos
		if pos < prev {
			remaining = pos - bottom
		}
		if remaining <= .25 {
			return 0, true
		}
		if door {
			return math.Copysign(min(remaining, speed), pos-prev), true
		}
		// The game stores these as units per 100 ms tick. Braking starts at
		// the sum of the remaining discrete deceleration steps, not v²/2a.
		vmax, acc, dec := e.Speed*.1, e.Accel*.1, e.Decel*.1
		if vmax == 0 {
			vmax = 20
		}
		if acc == 0 {
			acc = 5
		}
		if dec == 0 {
			dec = 5
		}
		if !(vmax > 0 && acc > 0 && dec > 0) {
			return 0, false
		}
		braking := vmax * (1 + vmax/dec) * .5
		accelerating := vmax * (1 + vmax/acc) * .5
		next := speed
		// For a full ramp with no intervening block we know both the
		// acceleration and the crossing fraction of the braking boundary.
		if rise >= accelerating+braking && speed <= vmax+.25 {
			switch {
			case remaining < braking-.25:
				part := min(1, (braking-remaining)/speed)
				if speed > dec || part < 1 {
					next = max(0, speed-dec*part)
				}
			case remaining > braking+.25 && rise-remaining < accelerating-.25:
				next = min(vmax, speed+acc)
			}
		}
		return math.Copysign(min(remaining, math.Round(next*8)/8), pos-prev), true
	}
	return 0, false
}
