package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

func (p *Planner) bunk1PoolStepCommand(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g := p.World.Geometry
	if !p.bunk1PoolButtonPressed || s.Map != "bunk1" || p.World.Goal != "reach_level_exit" || p.jump != nil ||
		g == nil || !s.OnGround || s.Self[0] < -523 || s.Self[0] > -415 || s.Self[1] < 1258 || s.Self[1] > 1378 {
		return cmd, false
	}

	var takeoff, landing quake.Vec3
	switch {
	case math.Abs(s.Self[2]+7.875) <= 2:
		takeoff, landing = quake.Vec3{-500, 1310, -7.875}, quake.Vec3{-500, 1280, 24.125}
		// The southwest corner of the lower shelf overhangs the pool.
		// Follow the shelf north before moving west to the takeoff.
		if s.Self[1] > 1318 && s.Self[0] > -478 {
			align := quake.Vec3{s.Self[0], 1312, takeoff[2]}
			return p.bunk1SupportedRouteMove(s, cmd, align, "bunk1_pool_step_corner")
		}
	case math.Abs(s.Self[2]-24.125) <= 2:
		takeoff, landing = quake.Vec3{-495, 1280, 24.125}, quake.Vec3{-450, 1280, 56.125}
	case math.Abs(s.Self[2]-56.125) <= 2:
		takeoff, landing = quake.Vec3{-453, 1280, 56.125}, quake.Vec3{-411, 1280, 88.125}
	default:
		return cmd, false
	}
	if quake.Horizontal(s.Self, takeoff) > 3 {
		return p.bunk1SupportedRouteMove(s, cmd, takeoff, "bunk1_pool_step_align")
	}

	distance := quake.Horizontal(s.Self, landing)
	dx, dy := (landing[0]-s.Self[0])/distance, (landing[1]-s.Self[1])/distance
	runup := quake.Vec3{s.Self[0] - 12*dx, s.Self[1] - 12*dy, s.Self[2]}
	clear := func(from, to quake.Vec3) bool {
		tr := g.TracePlayerWithEntities(from, to, false, s.Movers, s.CollisionBodies)
		return tr.Valid && !tr.StartSolid && tr.Fraction == 1
	}
	supported := func(at quake.Vec3) bool {
		below := at
		below[2] -= 2
		tr := g.TracePlayerWithEntities(at, below, false, s.Movers, s.CollisionBodies)
		return tr.Valid && !tr.StartSolid && tr.Fraction < 1 && tr.Normal[2] >= .7 && !g.PlayerTouchesHazard(at)
	}
	if !clear(s.Self, runup) || !supported(runup) || !supported(landing) {
		return cmd, false
	}
	// The vertical face is 32 units high. Check the full jump hull from
	// the actual takeoff to the measured floor on the next ledge.
	impulse := 260.0
	duration := (impulse + math.Sqrt(impulse*impulse-1600*(landing[2]-s.Self[2]))) / 800
	previous := s.Self
	for i := 1; i <= 16; i++ {
		u := float64(i) / 16
		t := duration * u
		at := quake.Vec3{s.Self[0] + distance*u*dx, s.Self[1] + distance*u*dy, s.Self[2] + impulse*t - 400*t*t}
		if !clear(previous, at) {
			return cmd, false
		}
		previous = at
	}
	p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, speed: distance / duration,
		runup: runup, takeoffRadius: 2, motionMsec: 25, preciseTakeoff: true}
	return p.jumpCommand(cmd)
}
