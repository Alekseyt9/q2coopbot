package bot

import (
	"math"
	"q2coopbot/internal/quake"
)

// A short fallback for a verified ledge where the normal walk-off planner
// cannot get a standing hull through a duct. Simulate the command, braking
// and the landing. The next server observation owns the next decision.
type campaignDryLanding struct {
	level        string
	start, until int
	target       quake.Vec3
	area         int
	loweredGate  bool
}

func dryLandingBrake(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	vx, vy := s.SelfVelocity[0], s.SelfVelocity[1]
	if speed := math.Hypot(vx, vy); speed > 1 {
		cmd = worldMove(cmd, s, -vx, -vy, min(300, speed*10), true)
	}
	return cmd
}

// The crossing command is followed by braking until the first contact.
// Both planned drops and exploratory detours use the same simulation.
func (p *Planner) firstDryContact(s quake.Snapshot, cmd quake.UserCmd, low float64) (quake.Snapshot, bool) {
	g := p.World.Geometry
	at := s
	for i := 0; i < 12; i++ {
		if i > 0 {
			cmd = dryLandingBrake(at, cmd)
		}
		next, why := g.ForecastDryStep(at, cmd)
		if why != "" || next.Self[2] > at.Self[2]+.25 || next.Self[2] < low ||
			g.PlayerTouchesHazard(next.Self) || g.LaserMoveHazard(at.Self, next.Self) {
			break
		}
		if next.OnGround {
			return next, true
		}
		at = next
	}
	return quake.Snapshot{}, false
}

func (p *Planner) forecastLanding(s quake.Snapshot, cmd quake.UserCmd, plan campaignDryLanding) (quake.Vec3, bool) {
	g := p.World.Geometry
	next, ok := p.firstDryContact(s, cmd, plan.target[2]-5)
	if !ok {
		return quake.Vec3{}, false
	}
	// A lone walk-off followed by an ordinary walk has no
	// paired landing point. During search (area zero), prove
	// progress to the next walk on connected static ground.
	if plan.area == 0 {
		if math.Abs(next.Self[2]-plan.target[2]) > 14 ||
			quake.Horizontal(next.Self, plan.target)+8 >= quake.Horizontal(s.Self, plan.target) ||
			estimatedDropDamage(s.Self[2]-next.Self[2], s.SelfVelocity[2], s.Gravity) != 0 {
			return quake.Vec3{}, false
		}
	} else if math.Abs(next.Self[2]-plan.target[2]) > 4 || quake.Horizontal(next.Self, plan.target) > 34 {
		return quake.Vec3{}, false
	}
	// A temporary actor cannot serve as the floor.
	below := next.Self
	below[2]--
	floor := g.TracePlayer(next.Self, below, next.Ducked)
	if plan.loweredGate {
		lift, ok := jail1LoweredGateCab(s)
		if !ok {
			return quake.Vec3{}, false
		}
		if _, ok = g.MoverFooting(lift, next.Self, 1); !ok {
			return quake.Vec3{}, false
		}
		floor = g.TracePlayerWithEntities(next.Self, below, next.Ducked, []quake.Mover{lift}, nil)
	}
	if !floor.Valid || floor.StartSolid || floor.Fraction >= 1 || floor.Normal[2] < .7 {
		return quake.Vec3{}, false
	}
	area := p.Nav.ExactAreaFor(next.Self)
	if area <= 0 {
		return quake.Vec3{}, false
	}
	if plan.area == 0 {
		if _, ok := p.campaignDependencyNavigator(s).Route(next.Self, p.goalPoint); !ok {
			return quake.Vec3{}, false
		}
	} else if area != plan.area {
		if path, ok := p.Nav.Route(next.Self, plan.target); !ok || len(path) > 4 {
			return quake.Vec3{}, false
		}
	}
	return next.Self, true
}

func (p *Planner) continueDryLanding(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	v := p.dryLanding
	if v == nil {
		return cmd, false
	}
	if s.Map != v.level || s.Frame <= v.start || s.Frame > v.until || s.OnGround || s.Health <= 0 || s.Teammate != nil || p.Nav == nil || p.jump != nil || p.elevator != nil ||
		!p.Campaign || !p.World.Geometry.MovementComplete() || cmd.Msec != 100 {
		p.dryLanding = nil
		return cmd, false
	}
	move := dryLandingBrake(s, cmd)
	end, ok := p.forecastLanding(s, move, *v)
	if !ok {
		p.dryLanding = nil
		return cmd, false
	}
	p.recordDryLanding(end)
	return move, true
}

func (p *Planner) recordDryLanding(end quake.Vec3) {
	p.World.Command.MoveSource = "campaign_forecast_landing"
	p.World.Command.MovePoint = &end
	p.World.Command.MoveLimitReason = ""
	p.World.Command.LimitReason = ""
	p.routeKnown = false
}

// A stationary player can be snapped exactly flush with the top of
// a barrel. The convex clipper then sees a solid start. Probe from one
// coordinate quantum higher only for an observed, matching top contact.
func barrelTopContact(s quake.Snapshot) bool {
	for _, barrel := range s.Barrels {
		for _, body := range s.CollisionBodies {
			if barrel.ID <= 0 || barrel.ID != body.ID || barrel.Origin != body.Origin {
				continue
			}
			_, hi, ok := body.SolidBounds()
			if ok && s.Self[2]-24 == body.Origin[2]+hi[2] &&
				math.Abs(s.Self[0]-body.Origin[0]) < hi[0]+16 && math.Abs(s.Self[1]-body.Origin[1]) < hi[1]+16 {
				return true
			}
		}
	}
	return false
}

func (p *Planner) forecastUnpairedLedge(s quake.Snapshot, cmd quake.UserCmd, target quake.Vec3, barrel bool) (quake.UserCmd, bool) {
	drop := s.Self[2] - target[2]
	dist := quake.Horizontal(target, s.Self)
	if drop < 24 || drop > 124 || dist < 24 || dist > 180 || p.goalPoint == (quake.Vec3{}) || s.Ducked ||
		len(s.Projectiles) > 0 || !s.OnGround {
		return cmd, false
	}
	speeds := []float64{55, 80, 110, 145}
	if barrel {
		s.Self[2] += .125
		speeds = []float64{225, 250, 275, 300}
	}
	plan := campaignDryLanding{level: s.Map, start: s.Frame, until: s.Frame + 10, target: target}
	heading := math.Atan2(target[1]-s.Self[1], target[0]-s.Self[0])
	for _, delta := range []float64{0, -15, 15, -30, 30, -45, 45, -60, 60} {
		a := heading + delta*math.Pi/180
		for _, speed := range speeds {
			move := worldMove(cmd, s, math.Cos(a), math.Sin(a), speed, true)
			if end, ok := p.forecastLanding(s, move, plan); ok {
				plan.area = p.Nav.ExactAreaFor(end)
				plan.target = end
				p.dryLanding = &plan
				p.recordDryLanding(end)
				return move, true
			}
		}
	}
	return cmd, false
}

func (p *Planner) canStartDryLanding(s quake.Snapshot, cmd quake.UserCmd) bool {
	r := p.World.Route
	if !p.Campaign || p.World.Goal != "reach_level_exit" || p.Nav == nil || !p.World.Geometry.MovementComplete() || !s.OnGround || s.Teammate != nil ||
		!s.PMStateKnown || s.PMType != 0 || s.PMTime != 0 || s.Gravity != 800 || s.Health <= 0 || p.elevator != nil || p.jump != nil || p.button != nil || p.bridgeLink != nil || p.campaignDependency != nil ||
		cmd.Msec != 100 || cmd.Buttons != 0 || cmd.Forward != 0 || cmd.Side != 0 || cmd.Up != 0 || math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1]) > 5 ||
		s.SelfVelocity[2] < -30 || s.SelfVelocity[2] > 5 || campaignConfirmedThreat(s) || len(r) < 2 ||
		p.World.Geometry.PlayerTouchesHazard(s.Self) {
		return false
	}
	return true
}

func (p *Planner) tryDryLanding(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if !p.canStartDryLanding(s, cmd) {
		return cmd, false
	}
	r := p.World.Route
	if r[0].Kind == 2 && r[1].Kind == 2 && barrelTopContact(s) {
		return p.forecastUnpairedLedge(s, cmd, r[0].Position, true)
	}
	// A walk portal can be across a depression which starts directly
	// under the leading edge of the player hull. The near side of the
	// portal gives the actual floor height, even at a distant stair.
	if r[0].Kind == 2 && r[1].Kind == 2 && r[0].ToArea > 0 && r[0].ToArea == r[1].ToArea &&
		quake.Horizontal(s.Self, r[0].Position) > 60 && s.Self[2]-r[0].Position[2] <= 80 &&
		r[1].Position[2]-r[0].Position[2] >= 8 && r[1].Position[2]-r[0].Position[2] <= 18.125 {
		if move, ok := p.forecastUnpairedLedge(s, cmd, r[0].Position, false); ok {
			return move, true
		}
	}
	// On the seam of two slopes (cool1), the first portal is lower
	// than the actual tread on its far side. Approach the far tread
	// only if simulation confirms a short, damage-free landing.
	if r[0].Kind == 2 && r[1].Kind == 2 && r[0].ToArea > 0 && r[0].ToArea == r[1].ToArea &&
		quake.Horizontal(r[0].Position, r[1].Position) < 8 && r[1].Position[2]-r[0].Position[2] > 8 &&
		quake.Horizontal(s.Self, r[1].Position) <= 60 && s.Self[2]-r[1].Position[2] <= 56 {
		if move, ok := p.forecastUnpairedLedge(s, cmd, r[1].Position, false); ok {
			return move, true
		}
	}
	if r[0].Kind == 7 && r[1].Kind == 2 && quake.Horizontal(s.Self, r[0].Position) < 32 &&
		math.Abs(s.Self[2]-r[0].Position[2]) < 8 {
		return p.forecastUnpairedLedge(s, cmd, r[1].Position, false)
	}
	if quake.Horizontal(s.Self, r[0].Position) > 20 {
		return cmd, false
	}
	dir := r[0].Position
	target := dir
	area := r[0].ToArea
	switch {
	case r[0].Kind == 7 && r[1].Kind == 7 && r[0].ToArea == r[1].ToArea:
		target = r[1].Position
		for i := 0; i < 2; i++ {
			dir[i] = s.Self[i] + target[i] - r[0].Position[i]
		}
	case r[0].Kind == 2 && r[1].Kind == 2:
		if math.Abs(dir[2]-s.Self[2]) < 10 {
			target = r[1].Position
			area = r[1].ToArea
		}
	default:
		return cmd, false
	}
	drop := s.Self[2] - target[2]
	if s.Map == "jail1" && area == 1932 && drop > 380 && drop < 395 && p.World.Campaign != nil && p.World.Campaign.State == "leave_jail1_gate_gallery" {
		return p.jail1MissedCabLanding(s, cmd)
	}
	// At the palace the one-way ledge descends to static ground east
	// of the trap. Only commit after observing the gate switch and
	// verifying the landing, with a reserve for the street crossing.
	street := s.Map == "city1" && area == 3600 && r[0].Kind == 7 && r[1].Kind == 7 &&
		p.palace.StreetGateEnabled && p.campaignDestination == "city2" && drop > 445 && drop < 450 &&
		target[0] > -890 && target[0] < -840 && math.Abs(target[1]+1920) < 70
	if area <= 0 || drop < 24 || drop > 205 && !street || quake.Horizontal(s.Self, target) > 42 {
		return cmd, false
	}
	damage := estimatedDropDamage(drop, s.SelfVelocity[2], s.Gravity)
	vent := s.Map == "ware1" && s.Ducked && area == 2318 && math.Abs(target[1]+1455) < 2
	if !affordableDrop(s.Health, damage) && !(vent && damage <= 6 && int(s.Health) > damage+1) &&
		!(street && damage <= 29 && int(s.Health)-damage >= 30) {
		return cmd, false
	}
	plan := campaignDryLanding{level: s.Map, start: s.Frame, until: s.Frame + 10, area: area, target: target}
	if street {
		plan.until = s.Frame + 12
	}
	angle := math.Atan2(dir[1]-s.Self[1], dir[0]-s.Self[0])
	for _, delta := range []float64{0, -30, 30, -60, 60, -90, 90} {
		a := angle + delta*math.Pi/180
		for _, speed := range []float64{30, 55, 80, 110, 145} {
			move := worldMove(cmd, s, math.Cos(a), math.Sin(a), speed, true)
			if s.Ducked {
				move.Up = -200
			}
			if end, ok := p.forecastLanding(s, move, plan); ok {
				if street && (end[0] < -907 || p.Nav.ExactAreaFor(end) != area) {
					continue
				}
				p.dryLanding = &plan
				p.recordDryLanding(end)
				return move, true
			}
		}
	}
	return cmd, false
}
