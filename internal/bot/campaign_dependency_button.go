package bot

import (
	"math"
	"os"

	"q2coopbot/internal/quake"
)

func (p *Planner) bunk1DoorButton(s quake.Snapshot, model int, mover quake.Mover) *CampaignDependency {
	if s.Map != "bunk1" || p.Nav == nil || os.Getenv("Q2_BUNK1_WARE1_BUTTON") != "1" {
		return nil
	}
	g := p.World.Geometry
	activation, ok := bunk1ButtonActivation(g, model)
	if !ok {
		return nil
	}
	bounds, ok := g.TouchBounds(activation.Trigger)
	if !ok {
		return nil
	}
	d := &CampaignDependency{
		State: "approach_activation", DoorModel: model, initial: mover.Origin, started: s.Frame,
		Activation: activation,
	}
	probe := *p
	probe.campaignDependency = d
	nav := probe.campaignDependencyNavigator(s)
	x, y, z := (bounds.Min[0]+bounds.Max[0])/2, (bounds.Min[1]+bounds.Max[1])/2, bounds.Max[2]+32
	best := math.Inf(1)
	for _, goal := range []quake.Vec3{{x, bounds.Max[1] + 30, z}, {x, bounds.Min[1] - 30, z}, {bounds.Min[0] - 30, y, z}, {bounds.Max[0] + 30, y, z}} {
		for _, height := range []float64{z, s.Self[2] + 2} {
			goal[2] = height
			drop, grounded := g.GroundDrop(goal, 96)
			if !grounded {
				continue
			}
			goal[2] += .25 - drop
			if goal[2]+32 <= bounds.Min[2] || goal[2]-24 >= bounds.Max[2] ||
				!g.PlayerMoveClear(goal, goal) || !g.MoverHullClear(mover, goal, goal) {
				continue
			}
			if route, reachable := nav.Route(s.Self, goal); reachable {
				if cost := routeLength(s.Self, route, goal); cost < best {
					best, d.Goal = cost, goal
				}
			}
		}
	}
	if math.IsInf(best, 1) {
		return nil
	}
	return d
}

func bunk1ButtonActivation(g *quake.MapInfo, model int) (quake.Activation, bool) {
	switch model {
	case 125, 135:
		button, action, ok := g.ButtonForDoor(model)
		if ok && action == "touch" && button.Model == 126 {
			return quake.Activation{Trigger: button, Chain: g.ButtonDoorChain(button.Model, model)}, true
		}
	case 124, 134:
		// Native Use on a disabled trigger_multiple only enables its touch
		// volume. Keep the enabled trigger as a separate step in the chain.
		var button, trigger quake.MapEntity
		var doorName string
		for _, entity := range g.Entities {
			switch {
			case entity.Model == model && entity.Class == "func_door":
				doorName = entity.TargetName
			case entity.Model == 115 && entity.Class == "func_button" && entity.Health == 0 && entity.TargetName == "":
				button = entity
			case entity.Model == 7 && entity.Class == "trigger_multiple" && entity.SpawnFlags&6 == 4:
				trigger = entity
			}
		}
		if button.Model != 0 && trigger.Model != 0 && doorName != "" &&
			button.Target != "" && button.Target == trigger.TargetName && trigger.Target == doorName {
			return quake.Activation{Trigger: button, Chain: []quake.MapEntity{button, trigger}}, true
		}
	}
	return quake.Activation{}, false
}

func (p *Planner) campaignButtonVerificationPoint(s quake.Snapshot, d *CampaignDependency) quake.Vec3 {
	if d.Activation.Trigger.Model == 115 && len(d.Activation.Chain) == 2 {
		if bounds, ok := p.World.Geometry.TouchBounds(d.Activation.Chain[1]); ok {
			center := quake.Vec3{}
			for i := range center {
				center[i] = (bounds.Min[i] + bounds.Max[i]) / 2
			}
			exit := quake.MapExit{Min: bounds.Min, Max: bounds.Max, Center: center}
			if point, ok := p.campaignExitContact(exit, s.Self); ok {
				return point
			}
		}
	}
	return d.ProbeFrom
}

// Only the selected button is excluded from the hull sweep. Its native
// collision must still execute so that the server presses the button.
func (p *Planner) campaignDependencyButtonCommand(cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.campaignDependency
	s := p.World.Snapshot
	if d == nil || d.ButtonMoved || d.Activation.Trigger.Class != "func_button" ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 ||
		p.jump != nil || p.elevator != nil || quake.Horizontal(s.Self, d.Goal) > 30 ||
		math.Abs(s.Self[2]-d.Goal[2]) > 4 {
		return cmd, false
	}
	g := p.World.Geometry
	button := d.Activation.Trigger
	bounds, ok := g.TouchBounds(button)
	if !ok {
		return cmd, false
	}
	dx := (bounds.Min[0]+bounds.Max[0])/2 - s.Self[0]
	dy := (bounds.Min[1]+bounds.Max[1])/2 - s.Self[1]
	move := worldMove(cmd, s, dx, dy, 40, true)
	move.Up = 0
	step := predictCombatGroundStep(s, move)
	if step == nil {
		return cmd, false
	}
	to := s.Self
	to[0] += step.Displacement[0]
	to[1] += step.Displacement[1]
	movers := make([]quake.Mover, 0, len(s.Movers))
	observed := false
	for _, mover := range s.Movers {
		if mover.Model == button.Model {
			observed = mover.Origin == button.Origin
			continue
		}
		movers = append(movers, mover)
	}
	if !observed {
		return cmd, false
	}
	trace := g.TracePlayerWithEntities(s.Self, to, false, movers, s.CollisionBodies)
	if !trace.Valid || trace.StartSolid || trace.Fraction < 1 ||
		g.GroundMoveHazardStep(p.Nav, s.Self, step.Displacement[0], step.Displacement[1], quake.Horizontal(s.Self, to)) != "" ||
		g.LaserMoveHazard(s.Self, to) || g.PlayerTouchesHazard(to) {
		return cmd, false
	}
	return move, true
}

// The two leaves permanently slide in opposite directions. A diagonal
// probe from the original approach can still meet an opened leaf.
func (p *Planner) confirmBunk1DoorPair(s quake.Snapshot, d *CampaignDependency) bool {
	if s.Map != "bunk1" || d.Activation.Trigger.Class != "func_button" ||
		d.Activation.Trigger.Model != 126 || (d.DoorModel != 125 && d.DoorModel != 135) {
		return false
	}
	var left, right *quake.Mover
	for i := range s.Movers {
		mover := &s.Movers[i]
		switch {
		case mover.Model == 125 && mover.Origin[0] <= -48:
			left = mover
		case mover.Model == 135 && mover.Origin[0] >= 48:
			right = mover
		}
	}
	if left == nil || right == nil {
		return false
	}
	p.rememberCampaignDoor(*left)
	p.rememberCampaignDoor(*right)
	return true
}
