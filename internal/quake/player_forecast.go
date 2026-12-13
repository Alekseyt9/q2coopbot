package quake

import "math"

// PlayerForecast estimates one command from playerstate and two consecutive
// observations. FixedPosition holds movers fixed. Position additionally carries
// an observed platform's motion forward for one server tick. Neither
// prediction can see future impulses, scripted teleports or changed contacts.
type PlayerForecast struct {
	Kind                    string
	Position, FixedPosition Vec3
	Velocity                Vec3
	Ducked                  bool
	SupportModel            int
	waterTime               byte
}

// ForecastDryMove estimates one interval. It deliberately rejects
// timed movement, liquid, missing state and unverified collision traces.
// previous must be from the same spawn. Pass nil if it is unavailable.
func (m *MapInfo) ForecastDryMove(previous *Snapshot, s Snapshot, cmd UserCmd) (PlayerForecast, string) {
	return m.forecastMove(previous, s, cmd, false)
}

// ForecastPlayerMove also models shallow and deep water and timed
// water jumps. Other timed moves and harmful liquids remain excluded.
func (m *MapInfo) ForecastPlayerMove(previous *Snapshot, s Snapshot, cmd UserCmd) (PlayerForecast, string) {
	return m.forecastMove(previous, s, cmd, true)
}

func (m *MapInfo) forecastMove(previous *Snapshot, s Snapshot, cmd UserCmd, water bool) (PlayerForecast, string) {
	if s.Health <= 0 || s.PMType != 0 {
		return PlayerForecast{}, "inactive"
	}
	if !s.PMStateKnown || cmd.Msec == 0 || cmd.Msec > 100 || s.Gravity <= 0 {
		return PlayerForecast{}, "unknown_state"
	}
	timedSwim := water && s.PMTime != 0 && s.PMFlags&56 == 8
	if s.PMTime != 0 && s.PMFlags&56 != 0 && !timedSwim {
		return PlayerForecast{}, "timed_move"
	}
	foot := s.Self
	foot[2] -= 23
	contents, known := m.StaticPointContents(foot)
	if !known {
		return PlayerForecast{}, "unknown_contents"
	}
	if contents&56 != 0 && !water {
		return PlayerForecast{}, "liquid"
	}
	if contents&24 != 0 {
		return PlayerForecast{}, "hazardous_liquid"
	}
	dt := float64(cmd.Msec) / 1000
	crouch := cmd.Up < 0 && s.OnGround
	if !crouch && s.Ducked {
		hull := m.TracePlayerWithEntities(s.Self, s.Self, false, s.Movers, s.CollisionBodies)
		if !hull.Valid {
			return PlayerForecast{}, "unknown_hull"
		}
		crouch = hull.StartSolid || hull.AllSolid
	}
	origin := s.Self
	angles := func(a, b int16) float64 { return float64(int16(uint16(a)+uint16(b))) * 2 * math.Pi / 65536 }
	yaw := angles(cmd.Yaw, s.DeltaAngles[1])
	pitch := min(89*math.Pi/180, max(-89*math.Pi/180, angles(cmd.Pitch, s.DeltaAngles[0])))
	sy, cy := math.Sincos(yaw)
	face := Vec3{origin[0] + cy, origin[1] + sy, origin[2]}
	touch := m.TracePlayerWithEntities(origin, face, crouch, s.Movers, s.CollisionBodies)
	if !touch.Valid || touch.StartSolid {
		return PlayerForecast{}, "unknown_hull"
	}
	ladder := touch.Ladder && touch.Fraction < 1
	depth := 0
	if contents&32 != 0 || timedSwim {
		if ladder && !timedSwim {
			return PlayerForecast{}, "water_ladder"
		}
		var ok bool
		depth, ok = m.waterDepth(s.Self, crouch, contents)
		if !ok {
			return PlayerForecast{}, "unknown_water"
		}
		if timedSwim || depth >= 2 {
			return m.forecastSwim(s, cmd, crouch, depth, contents, pitch, sy, cy, dt)
		}
	}
	jump := s.OnGround && cmd.Up >= 10 && s.PMFlags&2 == 0
	ground := s.OnGround && !jump
	v := s.SelfVelocity
	if jump {
		v[2] = max(270, v[2]+270)
	}
	speed := Distance(Vec3{}, v)
	if speed < 1 {
		v[0], v[1] = 0, 0
	} else if ground || ladder || depth > 0 {
		drop := 0.
		if ground || ladder {
			drop = 6 * dt * max(100, speed)
		}
		if depth > 0 {
			drop += speed * dt
		}
		scale := max(0, speed-drop) / speed
		for i := range v {
			v[i] *= scale
		}
	}
	fwd := float64(cmd.Forward) * math.Cos(pitch/3)
	side := float64(cmd.Side)
	aim := Vec3{fwd*cy + side*sy, fwd*sy - side*cy, 0}
	kind, accel := "air", 1.
	switch {
	case ladder:
		kind, accel = "ladder", 10
		if math.Abs(v[2]) <= 200 {
			aim[0] = min(25, max(-25, aim[0]))
			aim[1] = min(25, max(-25, aim[1]))
			switch {
			case pitch <= -math.Pi/12 && cmd.Forward > 0:
				aim[2] = 200
			case pitch >= math.Pi/12 && cmd.Forward > 0:
				aim[2] = -200
			case cmd.Up > 0:
				aim[2] = 200
			case cmd.Up < 0:
				aim[2] = -200
			}
		}
	case ground:
		kind, accel = "walk", 10
		if crouch {
			kind = "crouch"
		}
		v[2] = 0
	case jump:
		kind = "takeoff"
	}
	if depth == 1 {
		current := 400.
		if ground {
			current = 200
		}
		addWaterCurrent(&aim, contents, current)
		aim[2] = 0
		kind = "wade"
	}
	if length := Distance(Vec3{}, aim); length > 0 {
		capSpeed := 300.
		if crouch {
			capSpeed = 100
		}
		target := min(capSpeed, length)
		along := 0.
		for i := range aim {
			aim[i] /= length
			along += aim[i] * v[i]
		}
		amount := min(max(0, target-along), target*dt*accel)
		for i := range v {
			v[i] += aim[i] * amount
		}
	}
	gravity := float64(s.Gravity) * dt
	if ladder {
		if aim[2] == 0 {
			v[2] = math.Copysign(max(0, math.Abs(v[2])-gravity), v[2])
		}
	} else if !ground {
		v[2] -= gravity
	}
	out, reason := m.forecastSlide(s, v, dt, crouch, kind, 0)
	if reason != "" {
		return PlayerForecast{}, reason
	}
	snapped := out.FixedPosition
	if ground && !ladder {
		if depth == 0 && math.Abs(snapped[2]-origin[2]) >= 2 {
			out.Kind = "step"
		}
		for _, platform := range s.Movers {
			if !platform.SolidKnown || platform.Solid != 31 {
				continue
			}
			if _, supported := m.MoverFooting(platform, origin, 1); !supported {
				continue
			}
			out.SupportModel = platform.Model
			if previous != nil && previous.Map == s.Map && previous.Frame+1 == s.Frame {
				for _, last := range previous.Movers {
					if last.ID != platform.ID || last.Model != platform.Model || last.Angles != platform.Angles || last.Origin == platform.Origin {
						continue
					}
					if Distance(last.Origin, platform.Origin) > 64 {
						continue
					}
					out.Kind = "platform"
					for i := range snapped {
						out.Position[i] += platform.Origin[i] - last.Origin[i]
					}
					if dz, known := m.forecastLiftDelta(last, platform); known {
						out.Position[2] = snapped[2] + dz
					}
					break
				}
			}
			break
		}
	}
	return out, ""
}

func (m *MapInfo) forecastSlide(s Snapshot, v Vec3, dt float64, crouch bool, kind string, waterTime byte) (PlayerForecast, string) {
	end := s.Self
	if v != (Vec3{}) {
		slide, ok := m.StepSlidePlayerWithEntities(end, v, dt, crouch, s.Movers, s.CollisionBodies)
		if !ok {
			return PlayerForecast{}, "unverified_slide"
		}
		end = slide.Position
		if waterTime == 0 {
			v = slide.Velocity
		}
	}
	snapped, ok := m.SnapPlayerPosition(end, crouch, s.Movers, s.CollisionBodies)
	if !ok {
		return PlayerForecast{}, "snap_failed"
	}
	for i := range v {
		v[i] = math.Trunc(v[i]*8) / 8
	}
	return PlayerForecast{Kind: kind, FixedPosition: snapped, Position: snapped, Velocity: v, Ducked: crouch, waterTime: waterTime}, ""
}

// ForecastDryStep advances just the local player. The environment and all
// other actors stay at their initial poses. Do not silently use future
// observations between commands. Moving floors need a separate predictor.
func (m *MapInfo) ForecastDryStep(s Snapshot, cmd UserCmd) (Snapshot, string) {
	return m.forecastStep(s, cmd, false)
}

// ForecastPlayerStep advances one dry or wet command against frozen
// collision bodies. It never uses the actual next player observation.
func (m *MapInfo) ForecastPlayerStep(s Snapshot, cmd UserCmd) (Snapshot, string) {
	return m.forecastStep(s, cmd, true)
}

func (m *MapInfo) forecastStep(s Snapshot, cmd UserCmd, water bool) (Snapshot, string) {
	f, reason := m.forecastMove(nil, s, cmd, water)
	if reason != "" {
		return Snapshot{}, reason
	}
	if f.SupportModel != 0 {
		return Snapshot{}, "moving_support"
	}
	below := f.Position
	below[2] -= .25
	floor := m.TracePlayerWithEntities(f.Position, below, f.Ducked, s.Movers, s.CollisionBodies)
	if !floor.Valid || floor.StartSolid {
		return Snapshot{}, "unknown_floor"
	}
	ground := f.Velocity[2] <= 180 && floor.Fraction < 1 && floor.Normal[2] >= .7
	if f.Kind == "water_jump" {
		s.PMFlags &^= 8
		s.PMTime = 0
		if !ground && f.waterTime > 0 {
			s.PMFlags |= 8
			s.PMTime = f.waterTime
		}
	}
	if ground && !s.OnGround && f.Velocity[2] < -200 {
		// Mark a timed landing so the next estimate rejects it instead
		// of forecasting an unrestricted jump.
		s.PMFlags |= 16
		s.PMTime = 18
		if f.Velocity[2] < -400 {
			s.PMTime = 25
		}
	}
	if f.Kind != "water_jump" {
		if cmd.Up < 10 {
			s.PMFlags &^= 2
		} else if s.OnGround && f.Kind != "swim" {
			s.PMFlags |= 2
		}
	}
	s.PMFlags &^= 5
	if f.Ducked {
		s.PMFlags |= 1
	}
	if ground {
		s.PMFlags |= 4
	}
	s.OnGround, s.Ducked, s.Self, s.SelfVelocity = ground, f.Ducked, f.Position, f.Velocity
	s.Frame++
	return s, ""
}
