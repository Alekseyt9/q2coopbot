package bot

import "q2coopbot/internal/quake"

var (
	jail4UpperReader   = quake.Vec3{-279.875, 156, -743.875}
	jail4LowerReader   = quake.Vec3{-415.875, 92, -871.875}
	jail4PassStand     = quake.Vec3{-848, 936, -615.875}
	jail3PyramidReader = quake.Vec3{-512, 714, 568.125}
	jail3PassReader    = quake.Vec3{-490, 1512, 184.125}
)

// The return exit is directly behind the player at the Block A spawn.
// The Data CD opens Block B. Only the Security Pass can unlock the
// final gate in jail3. A press on an empty reader is not evidence.
func (p *Planner) prisonObjective(s quake.Snapshot, next string) (quake.Vec3, string, bool) {
	if s.Teammate != nil || p.Nav == nil || !p.World.Geometry.MovementComplete() || s.Health <= 0 {
		return quake.Vec3{}, "", false
	}
	if s.Map == "jail4" && next == "jail3" && inventoryCount(s, "Security Pass") == 0 {
		for _, m := range s.Movers {
			if (m.Model == 51 || m.Model == 52) && m.SolidKnown && m.Solid == 31 && m.Origin[2] < -1 {
				p.cellBlockOpen = true
			}
		}
		if !p.cellBlockOpen {
			if inventoryCount(s, "Data CD") == 0 {
				if point, ok := p.campaignPlacedItemGoal("key_data_cd"); ok {
					return point, "collect_jail4_cd", true
				}
			} else {
				if s.Self[2] < -806 {
					return jail4LowerReader, "open_jail4_cell_block", true
				}
				return jail4UpperReader, "open_jail4_cell_block", true
			}
		}
		return jail4PassStand, "collect_jail4_pass", true
	}
	if s.Map == "jail3" && next == "security" {
		if inventoryCount(s, "Pyramid Key") > 0 {
			return jail3PyramidReader, "use_jail3_pyramid_key", true
		}
		if inventoryCount(s, "Security Pass") > 0 {
			return jail3PassReader, "use_jail3_security_pass", true
		}
	}
	return quake.Vec3{}, "", false
}

func (p *Planner) prisonReaderMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	if !p.Campaign || d == nil || !s.OnGround || s.Teammate != nil || s.Health <= 0 || p.World.Goal != "reach_level_exit" || p.jump != nil || p.elevator != nil || !p.World.Geometry.MovementComplete() {
		return cmd, false
	}
	switch {
	case s.Map == "jail4" && d.State == "open_jail4_cell_block" && inventoryCount(s, "Data CD") > 0:
		for _, r := range []struct {
			at    quake.Vec3
			model int
		}{{jail4UpperReader, 59}, {jail4LowerReader, 60}} {
			if quake.Distance(s.Self, r.at) < 26 {
				return p.campaignTouchButtonModel(s, cmd, r.model, d.State, true)
			}
		}
	case s.Map == "jail3" && (d.State == "use_jail3_pyramid_key" || d.State == "use_jail3_security_pass"):
		at := jail3PassReader
		if d.State == "use_jail3_pyramid_key" {
			at = jail3PyramidReader
		}
		if quake.Distance(s.Self, at) < 30 && s.Self[1] < at[1] {
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, at, d.State, 80)
		}
	}
	return cmd, false
}
