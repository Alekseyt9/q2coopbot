package quake

import "math"

// Water is sampled at feet, halfway up the view height and at the eyes.
// A crouched hull therefore submerges well before a standing one.
func (m *MapInfo) waterDepth(at Vec3, crouch bool, feet int) (int, bool) {
	if feet&56 != 32 {
		return 0, feet&56 == 0
	}
	view := 22.
	if crouch {
		view = -2
	}
	for i, h := range []float64{(view - 24) / 2, view} {
		q := at
		q[2] += h
		contents, ok := m.StaticPointContents(q)
		if !ok || contents&24 != 0 {
			return 0, false
		}
		if contents&32 == 0 {
			return i + 1, true
		}
	}
	return 3, true
}

func addWaterCurrent(aim *Vec3, contents int, speed float64) {
	// Quake II CONTENTS_CURRENT_0 through CONTENTS_CURRENT_DOWN.
	for i, axis := range [...]int{0, 1, 0, 1, 2, 2} {
		if contents&(0x40000<<i) == 0 {
			continue
		}
		if i == 2 || i == 3 || i == 5 {
			aim[axis] -= speed
		} else {
			aim[axis] += speed
		}
	}
}

func (m *MapInfo) forecastSwim(s Snapshot, cmd UserCmd, crouch bool, depth, contents int, pitch, sy, cy, dt float64) (PlayerForecast, string) {
	v := s.SelfVelocity
	// A water jump is triggered by the facing direction at the lip, even
	// with no movement buttons. Input has no effect until downward travel.
	timer := int(s.PMTime)
	if timer == 0 && depth == 2 {
		q := Vec3{s.Self[0] + 30*cy, s.Self[1] + 30*sy, s.Self[2] + 4}
		below, ok := m.StaticPointContents(q)
		if !ok {
			return PlayerForecast{}, "unknown_water_lip"
		}
		if below&1 != 0 {
			q[2] += 16
			above, known := m.StaticPointContents(q)
			if !known {
				return PlayerForecast{}, "unknown_water_lip"
			}
			if above == 0 {
				v = Vec3{50 * cy, 50 * sy, 350}
				timer = 255
			}
		}
	}
	if timer > 0 {
		if s.PMFlags&8 == 0 && s.PMTime != 0 {
			return PlayerForecast{}, "timed_move"
		}
		timer -= max(1, int(cmd.Msec)>>3)
		if timer <= 0 {
			return PlayerForecast{}, "expired_water_jump"
		}
		v[2] -= float64(s.Gravity) * dt
		if v[2] < 0 {
			timer = 0
		}
		return m.forecastSlide(s, v, dt, crouch, "water_jump", byte(timer))
	}
	ground := s.OnGround
	if cmd.Up >= 10 && s.PMFlags&2 == 0 {
		ground = false
		if v[2] > -300 {
			// SV_PointContents includes the player's own bounding box
			// (CONTENTS_MONSTER) at the foot sample. The server takes
			// PM_CheckJump's mixed-contents branch even in still water.
			v[2] = 50
		}
	}
	speed := Distance(Vec3{}, v)
	if speed < 1 {
		v[0], v[1] = 0, 0
	} else {
		drop := speed * dt * float64(depth)
		if ground {
			drop += max(100, speed) * 6 * dt
		}
		scale := max(0, speed-drop) / speed
		for i := range v {
			v[i] *= scale
		}
	}
	fwd, side, up := float64(cmd.Forward), float64(cmd.Side), float64(cmd.Up)
	if fwd == 0 && side == 0 && up == 0 {
		up = -60
	}
	sp, cp := math.Sincos(pitch)
	aim := Vec3{fwd*cp*cy + side*sy, fwd*cp*sy - side*cy, up - fwd*sp}
	addWaterCurrent(&aim, contents, 400)
	if length := Distance(Vec3{}, aim); length > 0 {
		target := min(300, length) * .5
		along := 0.
		for i := range aim {
			aim[i] /= length
			along += aim[i] * v[i]
		}
		amount := min(max(0, target-along), target*dt*10)
		for i := range v {
			v[i] += aim[i] * amount
		}
	}
	return m.forecastSlide(s, v, dt, crouch, "swim", 0)
}
