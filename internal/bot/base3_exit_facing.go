package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

// The return exit in base3 is a directional trigger_multiple. Native
// contact checks the facing direction even when the player is stationary.
func (p *Planner) faceBase3Exit(cmd quake.UserCmd) (quake.UserCmd, bool) {
	w := &p.World
	s := w.Snapshot
	if s.Map != "base3" || s.Health <= 0 || !s.OnGround || w.Goal != "reach_level_exit" ||
		w.Command.LimitReason != "at_waypoint" || cmd.Forward != 0 || cmd.Side != 0 || cmd.Up != 0 || cmd.Buttons != 0 ||
		w.Campaign == nil || w.Campaign.State != "approach_exit" || w.Campaign.Exit == nil || w.Geometry == nil {
		return cmd, false
	}
	exit := w.Campaign.Exit
	if exit.Destination != "base2$base3b" || exit.Model != 35 ||
		s.Self[0]+16 <= exit.Min[0] || s.Self[0]-16 >= exit.Max[0] ||
		s.Self[1]+16 <= exit.Min[1] || s.Self[1]-16 >= exit.Max[1] ||
		s.Self[2]+32 <= exit.Min[2] || s.Self[2]-24 >= exit.Max[2] {
		return cmd, false
	}
	for _, entity := range w.Geometry.Entities {
		if entity.Class != "trigger_multiple" || entity.Model != exit.Model ||
			entity.Angles[0] != 0 || entity.Angles[1] <= 0 || entity.Angles[2] != 0 {
			continue
		}
		yaw := entity.Angles[1] * math.Pi / 180
		direction := quake.Vec3{math.Cos(yaw), math.Sin(yaw), 0}
		facing := quake.YawTo(quake.Vec3{}, direction, s.DeltaAngles[1])
		if absAngle(cmd.Yaw-facing) <= 8192 {
			return cmd, false
		}
		cmd.Yaw = facing
		return cmd, true
	}
	return cmd, false
}
