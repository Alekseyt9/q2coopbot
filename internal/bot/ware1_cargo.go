package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

var ware1CargoDock = quake.Vec3{-31, -95, 5}

func (p *Planner) ware1CargoHatchLowered(s quake.Snapshot, model int) bool {
	if model != 12 || !ware1CubeTrial(s) || p.campaignDependency == nil || p.campaignDependency.DoorModel != 67 {
		return false
	}
	for _, mover := range s.Movers {
		if mover.Model == model && mover.SolidKnown && mover.Origin[2] <= -245 {
			return true
		}
	}
	return false
}

// Walk off the lowered hatch onto the fixed floor. The AAS approach
// to the cargo button can run into the hatch's rim at its lower stop.
func (p *Planner) ware1LeaveLoweredHatch(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d, g := p.campaignDependency, p.World.Geometry
	if !ware1CubeTrial(s) || d == nil || d.DoorModel != 67 || p.Nav == nil || !g.MovementComplete() ||
		p.jump != nil || p.elevator != nil || !s.OnGround || s.Health <= 0 ||
		math.Abs(s.Self[2]+161.875) > 2 {
		return cmd, false
	}
	landing := quake.Vec3{-1089, -1651, -167.875}
	for _, mover := range s.Movers {
		if mover.Model != 12 || !mover.SolidKnown || mover.Solid == 0 || mover.Origin[2] > -245 {
			continue
		}
		// Pmove can stand on the rim with the hull extending over the
		// hatch even when the player's center is outside its footprint.
		below := s.Self
		below[2]--
		foot := g.TracePlayerWithMovers(s.Self, below, s.Ducked, []quake.Mover{mover})
		if !foot.Valid || foot.StartSolid || foot.Fraction >= 1 || foot.Normal[2] < .7 {
			return cmd, false
		}
		if _, reachable := p.campaignDependencyNavigator(s).Route(landing, d.Goal); !reachable {
			return cmd, false
		}
		return p.bunk1SupportedCombatMove(s, cmd, landing, "ware1_lowered_hatch_exit")
	}
	return cmd, false
}

func (p *Planner) ware1CargoDependency(s quake.Snapshot) *CampaignDependency {
	g := p.World.Geometry
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !p.ware1Cubes.fusePicked || x < -1330 || x > -955 || y < -1770 || y > -1110 ||
		z < -172 || z > -72 || !s.OnGround || g == nil || p.Nav == nil || s.Frame < p.campaignDependencyRetry {
		return nil
	}
	var live quake.Mover
	gateClosed := false
	for _, mover := range s.Movers {
		switch mover.Model {
		case 67:
			live = mover
		case 69:
			gateClosed = mover.SolidKnown && mover.Solid == 31 && mover.Origin[2] < 100
		}
	}
	if live.Model == 0 {
		p.ware1Cubes.cargoTrainKnown = false
		return nil
	}
	progress := &p.ware1Cubes
	if !progress.cargoTrainKnown || progress.cargoTrainOrigin != live.Origin {
		progress.cargoTrainKnown = true
		progress.cargoTrainOrigin = live.Origin
		progress.cargoTrainSeenAt = s.Frame
	}
	// The repeatable button toggles the train. If a stopped train is
	// blocking access to the gate, return to its actual control.
	if live.Origin != ware1CargoDock && (!gateClosed || progress.flagPicked || s.Frame-progress.cargoTrainSeenAt < 45) {
		return nil
	}
	var button, train quake.MapEntity
	for _, entity := range g.Entities {
		switch {
		case entity.Model == 66 && entity.Class == "func_button" && entity.Health == 0:
			button = entity
		case entity.Model == 67 && entity.Class == "func_train":
			train = entity
		}
	}
	if train.TargetName == "" || button.Target != train.TargetName {
		return nil
	}
	d := p.campaignTouchButtonDependency(s, live, quake.Activation{
		Trigger: button, Chain: []quake.MapEntity{button, train},
	}, true)
	if d != nil {
		// Native train motion confirms the button. The exit door is then
		// opened by the train's path corners as it reaches the corridor.
		d.ProbeFrom, d.ProbeTo = s.Self, s.Self
		progress.cargoTrainSeenAt = s.Frame
	}
	return d
}

func (p *Planner) ware1LeaveCargoTrain(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d, g := p.campaignDependency, p.World.Geometry
	if !ware1CubeTrial(s) || d == nil || d.DoorModel != 67 || g == nil || p.Nav == nil || s.Health <= 0 {
		return cmd, false
	}
	if p.jump == nil {
		for _, mover := range s.Movers {
			if mover.Model != 67 || mover.Origin != ware1CargoDock || !s.OnGround {
				continue
			}
			// The hull can be grounded on the lip while its center is
			// outside the train's footprint.
			below := s.Self
			below[2] -= .6
			foot := g.TracePlayerWithMovers(s.Self, below, s.Ducked, []quake.Mover{mover})
			if !foot.Valid || foot.StartSolid || foot.Fraction >= 1 || foot.Normal[2] < .7 {
				break
			}
			box, _ := g.Model(67)
			at := quake.Vec3{box.Max[0] + mover.Origin[0] + 24, s.Self[1], d.Goal[2]}
			area := p.Nav.ExactAreaFor(at)
			probe := *p
			probe.goalPoint, probe.World.Goal = d.Goal, "reach_level_exit"
			if area > 0 && probe.planWalkOffRoute([]quake.Waypoint{
				{Kind: 7, ToArea: area, Position: s.Self},
				{Kind: 7, ToArea: area, Position: at},
			}) && elevatorHullClear(probe.jump.landing, box, mover.Origin) {
				p.jump = probe.jump
				p.jump.ware1CargoDrop = true
			}
			break
		}
	}
	if p.jump == nil || !p.jump.ware1CargoDrop {
		return cmd, false
	}
	decision := p.World.Command
	move, active := p.jumpCommand(quake.UserCmd{Msec: cmd.Msec})
	if !active {
		return cmd, false
	}
	decision.MoveSource = "ware1_cargo_drop"
	decision.MoveLimitReason = p.World.Command.LimitReason
	p.World.Command = decision
	return copyRouteMovement(cmd, move, s), true
}

func (p *Planner) ware1CargoGate(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	g := p.World.Geometry
	if !ware1CubeTrial(s) || !p.ware1Cubes.fusePicked || p.ware1Cubes.flagPicked ||
		p.campaignDependency != nil || !s.OnGround || s.Health <= 0 || g == nil ||
		x < -1020 || x > -887 || y < -1332 || y > -1188 || math.Abs(z+167.875) > 2 {
		return cmd, false
	}
	var train, gate quake.Mover
	for _, mover := range s.Movers {
		switch mover.Model {
		case 67:
			train = mover
		case 69:
			gate = mover
		}
	}
	box, ok := g.Model(67)
	if !ok || train.Model == 0 || gate.Model == 0 || train.Origin == ware1CargoDock {
		return cmd, false
	}
	// The train opens the door as it enters the throat. Wait off its track
	// until the back of the train clears the crossing, then use the open door.
	target, speed := quake.Vec3{-988, -1290, z}, 105.0
	source := "ware1_cargo_gate_wait"
	if gate.Origin[2] >= 100 && box.Min[0]+train.Origin[0] > -868 {
		target, speed = quake.Vec3{-887, -1240, z}, 280
		source = "ware1_cargo_gate_cross"
		if x < -953 && math.Abs(y-target[1]) > 7 {
			target[0] = -975
			speed = 180
		}
	}
	move := cmd
	move.Forward, move.Side, move.Up = 0, 0, 0
	if distance := quake.Horizontal(s.Self, target); distance > 3 {
		proposed := worldMove(move, s, target[0]-x, target[1]-y, min(speed, distance*10), true)
		if p.ware1GroundMoveClear(s, proposed, s.Movers) {
			move = proposed
		}
	}
	p.World.Command.MoveSource = source
	return move, true
}
