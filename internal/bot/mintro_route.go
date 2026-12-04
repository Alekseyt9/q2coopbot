package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

var mintroStairApproach = quake.Vec3{-1280, -272, 712.125}

func (p *Planner) mintroSouthCorridorMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "mintro" || d == nil || d.State != "approach_mintro_stairs" ||
		p.World.Geometry == nil || p.World.Goal != "reach_level_exit" || !s.OnGround ||
		s.Health <= 0 || p.jump != nil || p.elevator != nil ||
		x < -686 || x > -460 || y < -2456 || y > -2388 || z < 638 || z > 649 {
		return cmd, false
	}
	// Clear the inside corner before turning west across the low step.
	target := quake.Vec3{-696, -2440, z}
	if math.Abs(y-target[1]) > 5 {
		target[0] = x
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "mintro_south_corridor", 110)
}

func mintroStairsReady(s quake.Snapshot) bool {
	var ready [4]bool
	for _, mover := range s.Movers {
		switch mover.Model {
		case 32:
			ready[0] = mover.Origin[1] <= -119
		case 34:
			ready[1] = mover.Origin[1] <= -87
		case 35:
			ready[2] = mover.Origin[1] <= -55
		case 36:
			ready[3] = mover.Origin[1] <= -23
		}
	}
	return ready[0] && ready[1] && ready[2] && ready[3]
}

func (p *Planner) mintroStairButton(s quake.Snapshot) *buttonTask {
	d, g := p.World.Campaign, p.World.Geometry
	if s.Map != "mintro" || d == nil || d.State != "approach_mintro_stairs" || g == nil ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 ||
		quake.Distance(s.Self, mintroStairApproach) > 22 || campaignConfirmedThreat(s) ||
		mintroStairsReady(s) || s.Frame < p.buttonCooldown {
		return nil
	}
	button, action, ok := g.ButtonForDoor(32)
	if !ok || action != "shoot" || button.Model != 33 {
		return nil
	}
	return &buttonTask{campaign: true, action: action, phase: "shoot", buttonModel: 33, doorModel: 32,
		buttonInitial: button.Origin, started: s.Frame, aimSince: s.Frame, stand: mintroStairApproach,
		probeFrom: s.Self, probeTo: quake.Vec3{-1280, -120, 792.125}, chain: g.ButtonDoorChain(33, 32)}
}

func (p *Planner) mintroStairWalk(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "mintro" || d == nil || d.State != "approach_mintro_stairs" || p.World.Geometry == nil ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 || p.jump != nil ||
		campaignConfirmedThreat(s) || x < -1320 || x > -1232 || y < -292 || y > -120 ||
		z < 710 || z > 794 || !mintroStairsReady(s) {
		return cmd, false
	}
	move := worldMove(cmd, s, -.5*(x+1280), 85, 95, false)
	move.Up = 0
	probe := move
	probe.Msec = 100
	step := predictCombatGroundStep(s, probe)
	if step == nil {
		return cmd, false
	}
	velocity := step.Velocity
	velocity[2] = -80
	if next, clear := p.bunk1SupportedRouteStep(s.Self, velocity, s.Movers, s.CollisionBodies); !clear || next[1] <= y {
		return cmd, false
	}
	p.World.Command.MoveSource = "mintro_stair_walk"
	return move, true
}
