package bot

import (
	"math"
	"testing"

	"q2coopbot/internal/quake"
)

func TestJail1TurbineNarrowChannel(t *testing.T) {
	g, n := loadMatrixLevel(t, "jail1")
	fan := quake.Mover{ID: 91, Model: 26, Origin: quake.Vec3{-1632, -1334, -332}, SolidKnown: true, Solid: 31}
	for _, pt := range []quake.Vec3{{-1638.875, -1358.125, -342.5}, {-1629.125, -1358.125, -314.375}} {
		p := Planner{Campaign: true, Nav: n, World: World{Geometry: g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: "cross_jail1_turbine"}}}
		s := quake.Snapshot{Map: "jail1", Self: pt, Health: 75, Frame: 100, PMStateKnown: true, Gravity: 800, Movers: []quake.Mover{fan}}
		if _, ok := p.jail1TurbineLane(s); ok {
			t.Fatal("unconfirmed stop")
		}
		p.jail1Turbine.stopped = true
		cmd := quake.UserCmd{Msec: 100, Yaw: 9750}
		for i := 0; i < 36 && s.Self[1] < -1284; i++ {
			m, ok := p.jail1TurbineSwim(s, cmd)
			if !ok || !p.jail1Turbine.narrow || m.Up >= 10 || m.Buttons != 0 || p.World.Command.MoveSource != "jail1_turbine_align" {
				t.Fatal("lost passage", i, s.Self, p.jail1Turbine, m)
			}
			next, reason := steadyTurbineStep(g, s, m)
			if reason != "" {
				t.Fatal(reason, i, s.Self)
			}
			s = next
			cmd = m
		}
		if s.Self[1] < -1284 {
			t.Fatal("did not traverse", pt, s.Self, s.SelfVelocity, p.jail1Turbine.passThrough)
		}
	}
}

// Independent check for a fully submerged, current-free 100ms command.
// Use the actual observed brushes for the slide and 1/8-unit coordinate snap.
func steadyTurbineStep(g *quake.MapInfo, s quake.Snapshot, cmd quake.UserCmd) (quake.Snapshot, string) {
	yaw := float64(cmd.Yaw) * 2 * math.Pi / 65536
	pitch := float64(cmd.Pitch) * 2 * math.Pi / 65536
	sy, cy := math.Sincos(yaw)
	sp, cp := math.Sincos(pitch)
	f, r := float64(cmd.Forward), float64(cmd.Side)
	v := quake.Vec3{cp*cy*f + sy*r, cp*sy*f - cy*r, float64(cmd.Up) - sp*f}
	speed := quake.Distance(v, quake.Vec3{})
	if speed == 0 {
		return s, "zero input"
	}
	dot := 0.
	for j := range v {
		v[j] /= speed
		s.SelfVelocity[j] *= .7
		dot += s.SelfVelocity[j] * v[j]
	}
	wish := math.Min(300, speed) / 2
	for j := range v {
		v[j] = s.SelfVelocity[j] + v[j]*math.Min(wish, math.Max(0, wish-dot))
	}
	hit, ok := g.StepSlidePlayerWithEntities(s.Self, v, .1, false, s.Movers, nil)
	if !ok {
		return s, "slide"
	}
	s.Self, ok = g.SnapPlayerPosition(hit.Position, false, s.Movers, nil)
	if !ok {
		return s, "snap"
	}
	for j, x := range hit.Velocity {
		s.SelfVelocity[j] = math.Trunc(x*8) / 8
	}
	s.Frame++
	return s, ""
}

func TestBunk1DistantStepStartsAtTheEdge(t *testing.T) {
	g, n := loadMatrixLevel(t, "bunk1")
	p := Planner{Campaign: true, Nav: n, goalPoint: quake.Vec3{-3128, 1464, 152.125}, World: World{Geometry: g, Goal: "reach_level_exit", Route: []quake.Waypoint{
		{Position: quake.Vec3{-1038.9, 479, -40}, ToArea: 2594, Kind: 2},
		{Position: quake.Vec3{-1034, 479, -24}, ToArea: 2594, Kind: 2},
	}}}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-1200.75, 494.75, 24.125}, Health: 20, OnGround: true, Frame: 10686, PMStateKnown: true, Gravity: 800, PMFlags: 4}
	if _, ok := p.tryDryLanding(s, quake.UserCmd{Msec: 100}); !ok || p.dryLanding == nil || math.Abs(p.dryLanding.target[2]+39.875) > 1 {
		t.Fatal(p.dryLanding)
	}
}

func TestCampaignRisingLiftKeepsCombatAim(t *testing.T) {
	g, n := loadMatrixLevel(t, "bunk1")
	p := Planner{Campaign: true, Nav: n, campaignDestination: "ware1", elevator: &elevatorRide{model: 62, stage: "board"}, World: World{Geometry: g, Goal: "reach_level_exit", Command: CommandDecision{MoveSource: "policy"}}}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-1419.5, 1925.875, -97.875}, SelfVelocity: quake.Vec3{297, -49.875, 0}, Health: 44, OnGround: true, Frame: 23349, PMStateKnown: true, Gravity: 800, PMFlags: 4, Movers: []quake.Mover{{ID: 1, Model: 62, Origin: quake.Vec3{0, 0, -394}, SolidKnown: true, Solid: 31}}}
	cmd := quake.UserCmd{Msec: 100, Yaw: 16803, Pitch: -2617, Buttons: 1, Forward: -171, Side: 153, Up: -400}
	for i := 0; i < 10; i++ {
		p.World.Command.MoveSource = "policy"
		move := p.holdCampaignLift(s, cmd)
		if move == cmd || move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch || move.Buttons != cmd.Buttons || move.Up >= 0 {
			t.Fatal(i, move, s.Self)
		}
		next, why := g.ForecastDryMove(nil, s, move)
		if why != "" || next.SupportModel != 62 {
			t.Fatal(why, next.SupportModel)
		}
		s.Self, s.SelfVelocity, s.Ducked = next.Position, next.Velocity, next.Ducked
		s.PMFlags = 5
		s.Frame++
	}
	if quake.Horizontal(s.Self, quake.Vec3{-1430, 1920, 0}) > 7 {
		t.Fatal("not centered", s.Self)
	}
	s.Movers[0].Origin[2] = 0
	p.World.Command.MoveSource = "policy"
	if got := p.holdCampaignLift(s, cmd); got != cmd {
		t.Fatal("stale support", got)
	}
}
