package bot

import (
	"math"
	"q2coopbot/internal/quake"
)

// A fight on the entrance landing can send the player straight back to
// the previous map. Keep the mandatory objective active even when the
// combat policy has temporarily taken over locomotion.
func (p *Planner) guardUnfinishedReturn(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	d := p.World.Campaign
	if !p.Campaign || d == nil || d.Exit == nil || !s.OnGround || s.Health <= 0 || s.Teammate != nil ||
		!p.World.Geometry.MovementComplete() {
		return cmd
	}
	// Combat can retain an earlier descent while back on the waste3
	// spawn ramp. Never let a stale plan undo the current visit here.
	if (p.jump != nil || p.elevator != nil) && s.Map != "waste3" && s.Map != "jail4" && s.Map != "strike" {
		return cmd
	}
	axis := 0
	switch {
	case s.Map == "jail3" && d.Exit.Model != 24:
		// After bringing back the Pyramid Key, a retreat in the entry
		// corridor can activate the return to jail5 a second time.
		if s.Self[1] < 423 || s.Self[1] > 544 || s.Self[0] < -1670 || s.Self[0] > -1440 {
			return cmd
		}
		for _, x := range p.World.Geometry.Exits() {
			if x.Model == 24 && x.Destination == "jail5$jail3" {
				return p.guardEntranceTrigger(s, cmd, &x, 1)
			}
		}
		return cmd
	case s.Map == "strike" && d.Exit.Model == 4 && d.Exit.Destination == "eou8_.cin+*city1$unitstart":
		if s.Self[0] > -3760 || s.Self[0] < -3920 {
			return cmd
		}
		for _, x := range p.World.Geometry.Exits() {
			if x.Model == 34 && x.Destination == "command$exit" {
				return p.guardEntranceTrigger(s, cmd, &x, 0)
			}
		}
		return cmd
	case s.Map == "jail4" && d.Exit.Model == 57 && d.Exit.Destination == "jail3$jail4a":
		if inventoryCount(s, "Security Pass") > 0 || (d.State != "collect_jail4_cd" && d.State != "open_jail4_cell_block" && d.State != "collect_jail4_pass") {
			return cmd
		}
		axis = 1
	case s.Map == "jail2" && d.Exit.Model == 45 && d.Exit.Destination == "jail3$jail2b":
		if p.jail2YellowSwitchPressed || (d.State != "disable_jail2_yellow_lasers" && d.State != "unlock_jail2_red_door") {
			return cmd
		}
	case s.Map == "lab" && d.Exit.Model == 101 && d.Exit.Destination == "hangar1$lab":
		if inventoryCount(s, "Commander's Head") > 0 || d.State == "return_to_hangar_scanner" {
			return cmd
		}
		axis = 1
	case s.Map == "waste3" && d.Exit.Model == 36 && d.Exit.Destination == "waste1$waste3":
		if s.Self[1] < -564 || s.Self[1] > -440 {
			return cmd
		}
		for _, x := range p.World.Geometry.Exits() {
			if x.Model == 37 && x.Destination == "waste2$waste3" {
				return p.guardEntranceTrigger(s, cmd, &x, 1)
			}
		}
		return cmd
	case s.Map == "city2" && (d.Exit.Model == 118 || d.Exit.Model == 117):
		// Both entrances to the palace lead back to city1. The first
		// combat encounter can push the player into the low trigger.
		if s.Self[1] > -1860 || s.Self[1] < -2056 {
			return cmd
		}
		for _, x := range p.World.Geometry.Exits() {
			if (x.Model == 119 || x.Model == 120) && s.Self[2]+32 >= x.Min[2] && s.Self[2]-24 <= x.Max[2] {
				return p.guardEntranceTrigger(s, cmd, &x, 1)
			}
		}
		return cmd
	case s.Map == "city3" && d.Exit.Model == 155:
		// The upper entry faces the return trigger. A combat retreat
		// across it would undo the visit before we reach the reader.
		axis = 1
		if s.Self[1] > -880 || s.Self[1] < -1010 {
			return cmd
		}
		for _, x := range p.World.Geometry.Exits() {
			if x.Model == 150 {
				return p.guardEntranceTrigger(s, cmd, &x, axis)
			}
		}
		return cmd
	default:
		return cmd
	}
	return p.guardEntranceTrigger(s, cmd, d.Exit, axis)
}

func (p *Planner) guardEntranceTrigger(s quake.Snapshot, cmd quake.UserCmd, x *quake.MapExit, axis int) quake.UserCmd {
	other := 1 - axis
	// Most entrances start on the positive side of a thin exit trigger.
	// The chambers in waste3 and jail3 lie on the opposite side.
	sign, near, far := 1., x.Min[axis], x.Max[axis]
	if s.Map == "waste3" && x.Model == 37 || s.Map == "jail3" && x.Model == 24 {
		sign, near, far = -1, -x.Max[axis], -x.Min[axis]
	}
	at := sign * s.Self[axis]
	if s.Self[other] < x.Min[other]-52 || s.Self[other] > x.Max[other]+52 ||
		s.Self[2]+32 < x.Min[2] || s.Self[2]-24 > x.Max[2] ||
		at < near-16 || at > far+92 {
		return cmd
	}
	step := predictCombatGroundStep(s, cmd)
	margin := 24.
	if s.Map == "city2" || s.Map == "waste3" || s.Map == "jail3" || s.Map == "jail4" || s.Map == "strike" {
		margin = 62
	}
	if step == nil || sign*step.Displacement[axis] >= 0 ||
		at+sign*step.Displacement[axis] > far+margin+math.Min(36, step.NeutralStopDistance) {
		return cmd
	}
	p.World.Command.MoveSource = "campaign_avoid_early_exit"
	for _, side := range []float64{0, .5, -.5} {
		direction := quake.Vec3{}
		direction[axis], direction[other] = sign, side
		move := worldMove(cmd, s, direction[0], direction[1], 185, true)
		move.Up = min(cmd.Up, 0)
		if s.Map == "strike" && !s.Ducked {
			// A new crouch caps ground acceleration before the player
			// can reverse the approach to the entrance trigger.
			move.Up = 0
		}
		next := predictCombatGroundStep(s, move)
		if next == nil || sign*next.Displacement[axis] <= 0 || !p.ware1GroundMoveClear(s, move, s.Movers) {
			continue
		}
		v := next.Velocity
		v[2] = -80
		if _, ok := p.supportedCampaignStep(s.Self, v, move.Up < 0, s.Movers, s.CollisionBodies); ok {
			return move
		}
	}
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, min(cmd.Up, 0)
	return cmd
}
