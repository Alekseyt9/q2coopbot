package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

var fact2MachinerySwitch = quake.Vec3{-288, -28, -151.875}
var fact1PowerExitStand = quake.Vec3{2080, -288, -223.875}
var fact1LaserSwitch = quake.Vec3{224, 598, 24.125}
var fact1PipeSwitch = quake.Vec3{160, 342, 24.125}
var fact1PipeApproach = quake.Vec3{164, 416, 24.125}

func (p *Planner) fact1HazardDetour(s quake.Snapshot, goal quake.Vec3) ([]quake.Waypoint, bool) {
	// The AAS shortcut descends through a 200-damage trigger. Use the
	// upper factory route, which also avoids the second vat's hurt brush.
	nav := p.campaignNavigatorAvoiding([]quake.Mover{{Model: 9}, {Model: 52}}, 0)
	if !p.fact1LasersDisabled {
		for area, edges := range nav.Edges {
			kept := edges[:0]
			for _, edge := range edges {
				// This westward gap jump leaves the landing with enough
				// momentum to enter the full-height laser curtain.
				if edge.Kind != 5 || area != 1962 && edge.To != 1962 {
					kept = append(kept, edge)
				}
			}
			nav.Edges[area] = kept
		}
	}
	if route, ok := nav.Route(s.Self, goal); ok {
		return route, true
	}
	probe := *p
	probe.Nav = nav
	return probe.regroupEntryRoute(s, goal)
}

func (p *Planner) fact1LaserSwitchPending(s quake.Snapshot) bool {
	for _, mover := range s.Movers {
		if mover.Model == 56 && mover.SolidKnown && math.Abs(mover.Origin[1]) > 1 {
			// The switch stays pressed after it toggles both laser banks.
			p.fact1LasersDisabled = true
			break
		}
	}
	return !p.fact1LasersDisabled
}

func (p *Planner) fact1PipeSwitchPending(s quake.Snapshot) bool {
	for _, mover := range s.Movers {
		if mover.Model == 77 && mover.SolidKnown && math.Abs(mover.Origin[1]) > 1 {
			p.fact1PipeOpened = true
			break
		}
	}
	return !p.fact1PipeOpened
}

func (p *Planner) fact1PipeDescentPending(s quake.Snapshot) bool {
	if s.Self[0] >= 240 && s.Self[0] <= 320 && math.Abs(s.Self[1]-416) <= 24 && s.Self[2] < -575 {
		if contents, ok := p.World.Geometry.StaticPointContents(s.Self); ok && contents&32 != 0 && contents&24 == 0 {
			p.fact1PipeDescended = true
		}
	}
	return !p.fact1PipeDescended
}

func (p *Planner) fact1EnterPipe(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if s.Map != "fact1" || p.World.Campaign == nil || p.World.Campaign.State != "descend_fact1_pipe" ||
		p.World.Goal != "reach_level_exit" || s.Health <= 0 || !p.World.Geometry.MovementComplete() {
		return cmd, false
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !s.OnGround {
		if x >= 238 && x < 320 && math.Abs(y-416) <= 12 && z > -600 && z <= 42 {
			cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
			p.World.Command.MoveSource = "fact1_pipe_fall"
			return cmd, true
		}
		return cmd, false
	}
	if s.Ducked || x < 151 || x > 250 || math.Abs(y-416) > 16 || z < 22 || z > 42 {
		return cmd, false
	}
	openLeaves := 0
	for _, mover := range s.Movers {
		if mover.SolidKnown && (mover.Model == 78 && math.Abs(mover.Angles[2]-270) < 1 ||
			mover.Model == 79 && math.Abs(mover.Angles[2]-90) < 1) {
			openLeaves++
		}
	}
	if openLeaves != 2 {
		cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
		p.World.Command.MoveSource = "fact1_wait_pipe_hatch"
		return cmd, true
	}
	// Climb the successive low rims and slow before stepping off. The
	// residual horizontal velocity carries the player down the open shaft.
	dir := quake.Vec3{1, 0, 0}
	speed := 100.
	if x < 218 && math.Abs(y-416) > 3 {
		dir = quake.Vec3{0, math.Copysign(1, 416-y), 0}
		speed = min(70, 10*math.Abs(y-416))
	}
	if x >= 220 {
		speed = 44
	}
	velocity := quake.Vec3{dir[0] * speed, dir[1] * speed, -80}
	if _, clear := p.bunk1SupportedRouteStep(s.Self, velocity, s.Movers, s.CollisionBodies); !clear {
		if x < 229 || math.Abs(y-416) > 6 || math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1]) > 50 ||
			!p.fact1PipeDropClear(s) {
			return cmd, false
		}
	}
	cmd.Up = 0
	p.World.Command.MoveSource = "fact1_pipe_entry"
	return worldMove(cmd, s, dir[0], dir[1], speed, cmd.Buttons&1 != 0), true
}

func (p *Planner) fact1PipeDropClear(s quake.Snapshot) bool {
	g := p.World.Geometry
	entry := quake.Vec3{256, s.Self[1], s.Self[2]}
	trace := g.TracePlayerWithEntities(s.Self, entry, false, s.Movers, s.CollisionBodies)
	if !trace.Valid || trace.StartSolid || trace.Fraction < 1 {
		return false
	}
	for _, x := range []float64{256, 284, 312} {
		entry[0] = x
		water := quake.Vec3{x, entry[1], -600}
		contents, known := g.StaticPointContents(water)
		trace := g.TracePlayerWithEntities(entry, water, false, s.Movers, nil)
		if !known || contents&32 == 0 || contents&24 != 0 || !trace.Valid || trace.StartSolid || trace.Fraction < 1 {
			return false
		}
	}
	return true
}

func (p *Planner) fact2MachineryGoal(s quake.Snapshot) (quake.Vec3, bool) {
	for _, mover := range s.Movers {
		if mover.Model == 70 && mover.SolidKnown && math.Abs(mover.Origin[1]) > 1 {
			// This switch stays pressed and sets the flag consumed on
			// re-entering the Receiving Area from the Processing Plant.
			p.fact2MachineryStopped = true
			break
		}
	}
	return fact2MachinerySwitch, !p.fact2MachineryStopped
}

func (p *Planner) factoryExitButtonMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	if d == nil || p.World.Geometry == nil || p.World.Goal != "reach_level_exit" || !s.OnGround ||
		s.Health <= 0 || p.jump != nil || p.elevator != nil {
		return cmd, false
	}
	switch {
	case s.Map == "fact1" && d.State == "open_fact1_pipe":
		if quake.Horizontal(s.Self, fact1PipeSwitch) <= 24 && math.Abs(s.Self[2]-fact1PipeSwitch[2]) <= 4 {
			return p.campaignTouchButtonModel(s, cmd, 77, "fact1_pipe_switch", true)
		}
	case s.Map == "fact1" && d.State == "disable_fact1_lasers":
		if quake.Horizontal(s.Self, fact1LaserSwitch) <= 24 && math.Abs(s.Self[2]-fact1LaserSwitch[2]) <= 4 {
			return p.campaignTouchButtonModel(s, cmd, 56, "fact1_laser_switch", true)
		}
	case s.Map == "fact2" && d.State == "stop_fact2_machinery":
		if quake.Horizontal(s.Self, fact2MachinerySwitch) <= 24 && math.Abs(s.Self[2]-fact2MachinerySwitch[2]) <= 4 {
			return p.campaignTouchButtonModel(s, cmd, 70, "fact2_machinery_switch", false)
		}
	case s.Map == "fact1" && d.State == "approach_fact1_power_exit":
		if quake.Horizontal(s.Self, fact1PowerExitStand) <= 32 && math.Abs(s.Self[2]-fact1PowerExitStand[2]) <= 4 {
			if move, ok := p.campaignTouchButtonModel(s, cmd, 85, "fact1_power_exit_button", true); ok {
				return move, true
			}
			// A low bevel separates the AAS landing from the console.
			// The native step check can traverse it with support.
			contact := quake.Vec3{2096, -288, -221.875}
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, contact, "fact1_power_exit_step", 80)
		}
	}
	return cmd, false
}
