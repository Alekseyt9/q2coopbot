package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

var (
	ware1TrainEntrance = quake.Vec3{-800, -1924, -231.875}
	ware1TrainConsole  = quake.Vec3{-512, -2278, -167.875}
	ware1CubeConsole   = quake.Vec3{-128, -2422, -199.875}
)

func (p *Planner) ware1TrainConsoleDependency(s quake.Snapshot) *CampaignDependency {
	g := p.World.Geometry
	if !p.ware1Cubes.trainBankReached || p.ware1Cubes.trainActivated || p.Nav == nil || g == nil ||
		quake.Distance(s.Self, ware1TrainConsole) > 96 || s.Frame < p.campaignDependencyRetry {
		return nil
	}
	var button, relay, train quake.MapEntity
	for _, e := range g.Entities {
		switch {
		case e.Model == 55 && e.Class == "func_button" && e.Health == 0:
			button = e
		case e.Class == "trigger_relay" && e.TargetName == "t361" && e.Target == "t12":
			relay = e
		case e.Model == 98 && e.Class == "func_train":
			train = e
		}
	}
	if relay.TargetName == "" || button.Target != relay.TargetName || train.TargetName != relay.Target {
		return nil
	}
	for _, mover := range s.Movers {
		if mover.Model == train.Model {
			// The panel is recessed under the overhang. Its authored
			// center projects onto the upper floor in a vertical probe.
			if p.Nav.ExactAreaFor(ware1TrainConsole) <= 0 ||
				!g.PlayerMoveClear(ware1TrainConsole, ware1TrainConsole) {
				return nil
			}
			return &CampaignDependency{
				State: "approach_activation", DoorModel: mover.Model, initial: mover.Origin,
				started: s.Frame, Goal: ware1TrainConsole,
				Activation: quake.Activation{Trigger: button, Chain: []quake.MapEntity{button, relay, train}},
			}
		}
	}
	return nil
}

func (p *Planner) ware1CubeConsoleCommand(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if !ware1CubeTrial(s) || !p.ware1Cubes.trainActivated || p.World.Geometry == nil ||
		!s.OnGround || s.Health <= 0 || campaignConfirmedThreat(s) ||
		quake.Horizontal(s.Self, ware1CubeConsole) > 24 || math.Abs(s.Self[2]-ware1CubeConsole[2]) > 8 {
		return cmd, false
	}
	movers := make([]quake.Mover, 0, len(s.Movers))
	var visible bool
	for _, mover := range s.Movers {
		if mover.Model == 47 {
			visible = mover.Origin == (quake.Vec3{})
		} else {
			movers = append(movers, mover)
		}
	}
	if !visible {
		return cmd, false
	}
	// The lowered hatch supports the bot slightly above the BSP floor.
	// Probe the step at the actual height and let the native button stop it.
	target := quake.Vec3{-128, -2396, s.Self[2]}
	move := worldMove(cmd, s, target[0]-s.Self[0], target[1]-s.Self[1], 40, false)
	if !p.ware1GroundMoveClear(s, move, movers) {
		return cmd, false
	}
	p.World.Command.MoveSource = "ware1_cube_console"
	return move, true
}

func (p *Planner) ware1TrackJumpCommand(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if !ware1CubeTrial(s) || !p.ware1Cubes.floorDoorActivated || p.ware1Cubes.trainBankReached || s.Health <= 0 {
		return cmd, false
	}
	if p.jump != nil && p.jump.ware1TrackLeap == 1 && p.jump.airborne && s.OnGround &&
		math.Abs(s.Self[2]+231.875) < 2 && math.Abs(s.Self[1]+2048) <= 8 {
		p.jump = nil
	}
	if p.jump == nil && s.OnGround && math.Abs(s.Self[2]+231.875) < 2 {
		switch {
		case quake.Horizontal(s.Self, ware1TrainEntrance) < 10 && !campaignConfirmedThreat(s):
			p.ware1PlanTrackLeap(s, quake.Vec3{-800, -2048, -231.875}, 1)
		case math.Abs(s.Self[0]+800) < 24 && math.Abs(s.Self[1]+2048) <= 8:
			p.ware1PlanTrackLeap(s, quake.Vec3{-800, -2180, -199.875}, 2)
		}
	}
	if p.jump == nil || p.jump.ware1TrackLeap == 0 {
		return cmd, false
	}
	move, active := p.jumpCommand(cmd)
	p.World.Command.Skill = "ware1_track_jump"
	return move, active
}

func (p *Planner) ware1PlanTrackLeap(s quake.Snapshot, landing quake.Vec3, leg int) {
	g := p.World.Geometry
	if g == nil || p.Nav == nil || p.Nav.ExactAreaFor(landing) <= 0 || s.Gravity != 800 {
		return
	}
	trace := func(from, to quake.Vec3) quake.PlayerTrace {
		return g.TracePlayerWithEntities(from, to, false, s.Movers, s.CollisionBodies)
	}
	supported := func(at quake.Vec3) bool {
		below := at
		below[2] -= 2
		floor := trace(at, below)
		return floor.Valid && !floor.StartSolid && floor.Fraction < 1 && floor.Normal[2] >= .7
	}
	// The middle rail is narrow. Use exact player-hull support and
	// verify both jump arcs against observed brush and body poses.
	if !supported(landing) || g.PlayerTouchesHazard(landing) {
		return
	}
	dx, dy := landing[0]-s.Self[0], landing[1]-s.Self[1]
	distance := math.Hypot(dx, dy)
	for _, v := range []float64{250, 270} {
		duration := (v + math.Sqrt(v*v-1600*(landing[2]-s.Self[2]))) / 800
		from := s.Self
		for i := 1; i <= 24; i++ {
			u := float64(i) / 24
			t := u * duration
			at := quake.Vec3{s.Self[0] + dx*u, s.Self[1] + dy*u, s.Self[2] + v*t - 400*t*t}
			path := trace(from, at)
			if !path.Valid || path.StartSolid || path.Fraction < 1 {
				return
			}
			from = at
		}
	}
	jump := &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, phase: 2,
		speed: 260, steerVelocity: true, motionMsec: 25, ware1TrackLeap: leg}
	if leg == 1 {
		back := s.Self
		for d := 6.0; d <= 36; d += 6 {
			at := quake.Vec3{s.Self[0] - dx/distance*d, s.Self[1] - dy/distance*d, s.Self[2]}
			path := trace(back, at)
			if !path.Valid || path.StartSolid || path.Fraction < 1 || !supported(at) {
				return
			}
			back = at
		}
		jump.runup, jump.speed, jump.phase = back, distance/.65, 0
		jump.takeoffRadius, jump.preciseTakeoff, jump.retreatSpeed = 2, true, 80
	}
	p.jump = jump
}
