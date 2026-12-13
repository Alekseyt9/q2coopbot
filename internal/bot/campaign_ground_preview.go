package bot

import (
	"math"
	"q2coopbot/internal/quake"
)

type campaignGroundPreview struct {
	next      quake.Vec3
	stop      quake.Vec3
	hazardous bool
	supported bool
}

// North of the jail5 ambush the rock against the wall is too steep
// to stand on. Releasing input while strafing can still carry the player
// into the seam. Brake on the walkway before the first unsupported tick.
func (p *Planner) guardJail5RockEdge(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	if s.Map != "jail5" || !p.Campaign || s.Teammate != nil || !s.OnGround || s.Health <= 0 ||
		s.Self[0] < 1096 || s.Self[0] > 1176 || s.Self[1] < 1940 || s.Self[1] > 2180 ||
		math.Abs(s.Self[2]+215.875) > 2 || p.elevator != nil || p.jump != nil || cmd.Msec != 100 || cmd.Up > 0 ||
		!p.World.Geometry.MovementComplete() {
		return cmd
	}
	check := p.previewCampaignStop(s, cmd)
	if check.supported || check.stop[0] <= s.Self[0] || check.stop[0] < 1175 {
		return cmd
	}
	for _, dy := range []float64{0, 1, -1} {
		move := worldMove(cmd, s, -1, dy, 135, true)
		test := p.previewCampaignStop(s, move)
		if test.supported && test.stop[0] < s.Self[0] {
			p.World.Command.MoveSource = "jail5_rock_brake"
			p.World.Command.MovePoint = &test.next
			p.World.Command.MoveLimitReason = ""
			return move
		}
	}
	return cmd
}

// Apply the command once, then release movement. Combining acceleration,
// step-slide and a downward hull trace distinguishes a dry walkable floor
// from a lower floor under liquid. The latter is legal AAS support.
func (p *Planner) previewCampaignStop(s quake.Snapshot, cmd quake.UserCmd) (out campaignGroundPreview) {
	g := p.World.Geometry
	if !s.OnGround || cmd.Msec != 100 || !g.MovementComplete() {
		return
	}
	for i := 0; i < 4; i++ {
		step := predictCombatGroundStep(s, cmd)
		if step == nil {
			return
		}
		v := step.Velocity
		v[2] = -80
		slide, ok := g.StepSlidePlayerWithEntities(s.Self, v, .1, cmd.Up < 0, s.Movers, s.CollisionBodies)
		if !ok {
			return
		}
		if i == 0 {
			out.next = slide.Position
		}
		out.stop = slide.Position
		below := slide.Position
		below[2] -= 96
		floor := g.TracePlayerWithMovers(slide.Position, below, cmd.Up < 0, s.Movers)
		if !floor.Valid || floor.StartSolid {
			return
		}
		if g.PlayerTouchesHazard(slide.Position) || g.PlayerTouchesHazard(floor.End) {
			out.hazardous = true
			return
		}
		if floor.Fraction >= 1 || floor.Normal[2] < .7 || slide.Position[2]-floor.End[2] > 10 || g.LaserMoveHazard(s.Self, slide.Position) {
			return
		}
		if math.Hypot(slide.Velocity[0], slide.Velocity[1]) < 1 {
			out.supported = true
			return
		}
		s.Self, s.SelfVelocity = slide.Position, slide.Velocity
		s.Self[2] = floor.End[2] + .095
		s.SelfVelocity[2] = 0
		cmd.Forward, cmd.Side = 0, 0
	}
	out.supported = true
	return
}

// The starting gallery in mintro borders shallow lava. A zero command
// can carry the player over its edge. Preserve aim and prefer braking
// against the residual velocity before trying a supported side step.
func (p *Planner) guardMineApproachLava(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	if s.Map != "mintro" || !p.Campaign || p.World.Campaign == nil || p.jump != nil || p.elevator != nil || !s.OnGround || s.Teammate != nil ||
		s.Health <= 0 || cmd.Msec != 100 || !p.World.Geometry.MovementComplete() || p.World.Geometry.PlayerTouchesHazard(s.Self) {
		return cmd
	}
	predicted := p.previewCampaignStop(s, cmd)
	if !predicted.hazardous {
		return cmd
	}
	p.World.Command.MoveSource = "mintro_lava_brake"
	brake := cmd
	brake.Forward, brake.Side, brake.Up = 0, 0, min(cmd.Up, 0)
	if check := p.previewCampaignStop(s, brake); check.supported {
		return brake
	}
	dx, dy := -s.SelfVelocity[0], -s.SelfVelocity[1]
	if math.Hypot(dx, dy) < 1 {
		dx = s.Self[0] - predicted.stop[0]
		dy = s.Self[1] - predicted.stop[1]
	}
	angle := math.Atan2(dy, dx)
	for _, speed := range []float64{125, 220} {
		for _, turn := range []float64{0, -45, 45, -90, 90} {
			dir := angle + turn*math.Pi/180
			candidate := worldMove(brake, s, math.Cos(dir), math.Sin(dir), speed, true)
			if check := p.previewCampaignStop(s, candidate); check.supported {
				p.World.Command.MovePoint = &check.next
				return candidate
			}
		}
	}
	return brake
}
