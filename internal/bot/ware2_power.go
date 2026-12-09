package bot

import (
	"math"

	"q2coopbot/internal/policy"
	"q2coopbot/internal/quake"
)

type ware2PowerProgress struct {
	cubes           int
	powered         bool
	unlocked        bool
	exitOpened      bool
	conveyorReached bool
}

func (p *Planner) ware2CloseParasiteRetreat(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	if s.Map != "ware2" || p.campaignDestination != "jail1" || !p.ware2Power.powered ||
		!s.OnGround || s.Health <= 0 || !p.World.Geometry.HasCollision() || p.jump != nil || p.elevator != nil || cmd.Buttons&1 == 0 {
		return cmd
	}
	step := predictCombatGroundStep(s, cmd)
	for _, enemy := range s.Enemies {
		if enemy.Class != "monster_parasite" || enemy.ClearShot == nil || !*enemy.ClearShot ||
			math.Abs(enemy.Origin[2]-s.Self[2]) > 24 || quake.Horizontal(s.Self, enemy.Origin) > 100 {
			continue
		}
		if step != nil {
			next := s.Self
			next[0] += step.Displacement[0]
			next[1] += step.Displacement[1]
			if quake.Horizontal(next, enemy.Origin) >= quake.Horizontal(s.Self, enemy.Origin)+8 {
				return cmd
			}
		}
		move, _ := p.supportedMeleeRetreat(s, cmd, enemy, 240, "ware2_close_parasite_retreat")
		return move
	}
	return cmd
}

func (p *Planner) guardWare2ReturnExit(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	g := p.World.Geometry
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "ware2" || p.campaignDestination != "jail1" || p.campaignUnitTrip != nil ||
		!s.OnGround || s.Health <= 0 || !g.MovementComplete() || x > -750 {
		return cmd
	}
	for _, exit := range g.Exits() {
		if exit.Destination != "bunk1$ware2" || y+24 < exit.Min[1] || y-24 > exit.Max[1] ||
			z+32 <= exit.Min[2] || z-24 >= exit.Max[2] {
			continue
		}
		probe := cmd
		probe.Msec, probe.Up = 100, min(0, probe.Up)
		step := predictCombatGroundStep(s, probe)
		if step == nil || step.Displacement[0] >= 0 || x+step.Displacement[0] > exit.Max[0]+80 {
			return cmd
		}
		// Reserve room to stop before the return trigger while keeping the shot.
		for _, lateral := range [...]float64{0, -.5, .5} {
			move := worldMove(cmd, s, 1, lateral, 220, true)
			move.Up = probe.Up
			probeMove := move
			probeMove.Msec = 100
			if p.ware1GroundMoveClear(s, probeMove, s.Movers) {
				p.World.Command.MoveSource = "ware2_return_exit_egress"
				return move
			}
		}
		cmd.Forward, cmd.Side, cmd.Up = 0, 0, probe.Up
		return cmd
	}
	return cmd
}

func (p *Planner) ware2LowerDoorButton(s quake.Snapshot, mover quake.Mover) *CampaignDependency {
	g := p.World.Geometry
	wantButton := ware2DoorButtonModel(mover.Model)
	if s.Map != "ware2" || p.campaignDestination != "jail1" || p.Nav == nil || g == nil ||
		wantButton == 0 || !mover.SolidKnown || mover.Solid == 0 {
		return nil
	}
	button, action, ok := g.ButtonForDoor(mover.Model)
	if !ok || action != "touch" || button.Model != wantButton {
		return nil
	}
	// Each door has a manual button reachable independently of the door it opens.
	activation := quake.Activation{Trigger: button, Chain: g.ButtonDoorChain(button.Model, mover.Model)}
	return p.campaignTouchButtonDependency(s, mover, activation, true)
}

func ware2DoorButtonModel(door int) int {
	switch door {
	case 9:
		return 7
	case 11:
		return 10
	case 101:
		return 102
	case 113, 114:
		return 103
	default:
		return 0
	}
}

func (p *Planner) ware2LowerExitButtonDependency(s quake.Snapshot) *CampaignDependency {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "ware2" || p.campaignDestination != "jail1" || s.Health <= 0 ||
		s.Frame < p.campaignDependencyRetry || x < 2304 || x > 2736 || y < -96 || y > 360 ||
		math.Abs(z+231.875) > 2 {
		return nil
	}
	// Open the north exit from the east room before a death can leave
	// the player on the wrong side of the already consumed floor trigger.
	for _, door := range s.Movers {
		if door.Model == 11 && door.Origin == (quake.Vec3{}) {
			return p.ware2LowerDoorButton(s, door)
		}
	}
	return nil
}

func (p *Planner) ware2LowerExitButtonBeforePickups(s quake.Snapshot) bool {
	d := p.campaignDependency
	return s.Map == "ware2" && d != nil && d.DoorModel == 11 && d.Activation.Trigger.Model == 10 &&
		s.Self[0] >= 2304 && !d.ButtonMoved
}

func (p *Planner) ware2UpperExitDependency(s quake.Snapshot) *CampaignDependency {
	g := p.World.Geometry
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "ware2" || p.campaignDestination != "jail1" || p.Nav == nil || g == nil ||
		s.Health <= 0 || !s.OnGround || s.Frame < p.campaignDependencyRetry ||
		x < 1370 || x > 1416 || y < -555 || y > -472 || math.Abs(z-152.125) > 2 {
		return nil
	}
	var button, relay, charge, wall quake.MapEntity
	for _, e := range g.Entities {
		switch {
		case e.Model == 56 && e.Class == "func_button" && e.Health == 0:
			button = e
		case e.Class == "trigger_relay" && e.TargetName == "t38" && e.Target == "t42":
			relay = e
		case e.Model == 118 && e.Class == "func_explosive":
			charge = e
		case e.Model == 60 && e.Class == "func_explosive":
			wall = e
		}
	}
	if button.Model == 0 || wall.Model == 0 || charge.Model == 0 || relay.TargetName == "" ||
		button.Target != relay.TargetName || charge.TargetName != relay.Target ||
		charge.Target == "" || charge.Target != wall.TargetName {
		return nil
	}
	to := quake.Vec3{x + 48, y, z}
	for _, mover := range s.Movers {
		if mover.Model != wall.Model || !mover.SolidKnown || mover.Solid == 0 || g.MoverHullClear(mover, s.Self, to) {
			continue
		}
		activation := quake.Activation{Trigger: button, Chain: []quake.MapEntity{button, relay, charge, wall}}
		d := p.campaignTouchButtonDependency(s, mover, activation, true)
		if d != nil {
			d.ProbeFrom, d.ProbeTo = s.Self, to
		}
		return d
	}
	return nil
}

func ware2UpperExitCleared(s quake.Snapshot, d *CampaignDependency) bool {
	if s.Map != "ware2" || d.DoorModel != 60 || d.Activation.Trigger.Model != 56 ||
		!d.ButtonMoved || ware2UpperExitBlastPending(s, d) {
		return false
	}
	for _, mover := range s.Movers {
		if mover.Model == d.DoorModel {
			return mover.SolidKnown && mover.Solid == 0
		}
	}
	// The phase change can remove the model from the entity stream. Check
	// for its absence from the same side of the wall where we observed it.
	return quake.Distance(s.Self, d.ProbeFrom) <= 24
}

func ware2UpperExitBlastPending(s quake.Snapshot, d *CampaignDependency) bool {
	return s.Map == "ware2" && d.DoorModel == 60 && d.Activation.Trigger.Model == 56 &&
		d.ButtonMoved && s.Frame-d.buttonMovedAt < 95
}

func (p *Planner) ware2ShootExitCharge(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d, g := p.campaignDependency, p.World.Geometry
	if s.Map != "ware2" || s.Teammate != nil || d == nil || g == nil || !d.ButtonMoved ||
		d.DoorModel != 60 || d.Activation.Trigger.Model != 56 || !s.OnGround || s.Health <= 0 ||
		quake.Horizontal(s.Self, d.Goal) > 48 || math.Abs(s.Self[2]-d.Goal[2]) > 4 {
		return cmd, false
	}
	switch policy.EquippedWeaponName(s.Weapon) {
	case "Blaster", "Machinegun", "Shotgun", "Super Shotgun", "Chaingun", "HyperBlaster", "Railgun":
	default:
		return cmd, false
	}
	for _, mover := range s.Movers {
		if mover.Model != 118 || !mover.SolidKnown || mover.Solid != 31 {
			continue
		}
		box, ok := g.Model(mover.Model)
		if !ok {
			return cmd, false
		}
		target := mover.Origin
		for i := range target {
			target[i] += (box.Min[i] + box.Max[i]) / 2
		}
		// Shoot the spawned charge from the console, outside the blast.
		from := s.EyePoint()
		from[2] -= 8
		_, hit := g.TraceProjectileWithObservedMovers(from, target, s.Movers)
		if quake.Distance(s.Self, target) < 200 || mover.ID == 0 || hit != mover.ID {
			return cmd, false
		}
		cmd.Yaw = quake.YawTo(from, target, s.DeltaAngles[1])
		cmd.Pitch = quake.PitchTo(from, target, s.DeltaAngles[0])
		cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
		cmd.Buttons |= 1
		p.World.Command.MoveSource = "ware2_wait_for_exit_mechanism"
		p.World.Command.AimSource = "ware2_exit_charge"
		return cmd, true
	}
	return cmd, false
}

func (p *Planner) ware2VerifyWallApproach(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.campaignDependency
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "ware2" || d == nil || d.DoorModel != 60 || d.Activation.Trigger.Model != 56 ||
		!d.ButtonMoved || ware2UpperExitBlastPending(s, d) || !s.OnGround || s.Health <= 0 ||
		p.World.Goal != "reach_level_exit" || !p.World.Geometry.MovementComplete() ||
		p.jump != nil || p.elevator != nil || x < 1280 || x > 1410 || y < -572 || y > -418 ||
		z < 150 || z > 164 {
		return cmd, false
	}
	// Turn toward the wall from the supported center of the upper
	// gallery. A combat retreat here can carry the bot into the shaft.
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, d.ProbeFrom, "ware2_wall_verify_approach", 150)
}

func (p *Planner) ware2ExitStairsDependency(s quake.Snapshot) *CampaignDependency {
	g := p.World.Geometry
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "ware2" || p.campaignDestination != "jail1" || p.Nav == nil || g == nil ||
		s.Health <= 0 || !s.OnGround || s.Frame < p.campaignDependencyRetry ||
		x < 1640 || x > 1760 || y < -245 || y > -125 || math.Abs(z-152.125) > 2 {
		return nil
	}
	button, action, ok := g.ButtonForDoor(45)
	if !ok || action != "touch" || button.Model != 44 {
		return nil
	}
	chain := g.ButtonDoorChain(button.Model, 45)
	for _, mover := range s.Movers {
		if mover.Model == 45 && mover.SolidKnown && mover.Solid != 0 && mover.Origin == (quake.Vec3{}) {
			activation := quake.Activation{Trigger: button, Chain: chain}
			return p.campaignTouchButtonDependency(s, mover, activation, true)
		}
	}
	return nil
}

func ware2ExitStairsTask(s quake.Snapshot, d *CampaignDependency) bool {
	return s.Map == "ware2" && d.DoorModel == 45 && d.Activation.Trigger.Model == 44
}

func ware2ExitStairsReady(s quake.Snapshot, d *CampaignDependency) bool {
	return ware2ExitStairsTask(s, d) && d.ButtonMoved && ware2ExitTreadsLowered(s)
}

func ware2ExitTreadsLowered(s quake.Snapshot) bool {
	var ready [9]bool
	for _, mover := range s.Movers {
		if mover.Model >= 45 && mover.Model <= 53 && mover.SolidKnown && mover.Solid != 0 {
			// Native brush sizes include the two-unit bounds expansion.
			depth := 18.0
			if mover.Model > 45 {
				depth = float64(55-mover.Model)*16 + 2
			}
			ready[mover.Model-45] = math.Abs(mover.Origin[2]+depth) < 1
		}
	}
	for _, observed := range ready {
		if !observed {
			return false
		}
	}
	return true
}

func (p *Planner) planWare2ExitRampRiser(s quake.Snapshot) bool {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	route := p.World.Route
	if s.Map != "ware2" || p.campaignDestination != "jail1" || !p.ware2Power.exitOpened ||
		p.World.Goal != "reach_level_exit" || p.Nav == nil || !p.World.Geometry.HasCollision() ||
		!s.OnGround || s.Ducked || s.Health <= 0 || p.jump != nil || p.elevator != nil || p.button != nil ||
		x < 1258 || x > 1264 || y < -788 || y > -780 || math.Abs(z-128.75) > 2 ||
		math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1]) > 25 ||
		len(route) == 0 || route[0].Kind != 2 || route[0].ToArea != 1827 {
		return false
	}
	// The walking reach cuts through the side of the upper ramp bank.
	landing := quake.Vec3{1292, -780, 152.125}
	if _, reachable := p.Nav.Route(landing, p.goalPoint); !reachable {
		return false
	}
	return p.planVerticalRiserJump(s, landing)
}

func (p *Planner) ware2ExitStairsMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "ware2" || p.campaignDestination != "jail1" || p.World.Goal != "reach_level_exit" ||
		p.World.Geometry == nil || !s.OnGround || s.Health <= 0 || p.jump != nil || p.elevator != nil ||
		x < 1490 || x > 1740 || y < -221 || y > 25 || z < 18 || z > 155 || !ware2ExitTreadsLowered(s) {
		return cmd, false
	}
	treads := [...]quake.Vec3{
		{1672, -190, 152.125}, {1624, -194, 134.125}, {1568, -187, 118.125},
		{1544, -139, 102.125}, {1530, -91, 86.125}, {1547, -39, 70.125},
		{1600, -18, 54.125}, {1647, -11, 38.125}, {1691, 9, 22.125},
	}
	for _, step := range treads {
		if math.Abs(step[2]-z) > 2 {
			continue
		}
		move := worldMove(cmd, s, step[0]-x, step[1]-y, min(100, 10*quake.Horizontal(s.Self, step)), true)
		move.Up = 0
		probe := move
		probe.Msec = 100
		prediction := predictCombatGroundStep(s, probe)
		if prediction == nil {
			return cmd, false
		}
		g := p.World.Geometry
		velocity := prediction.Velocity
		velocity[2] = -80
		next, ok := g.StepSlidePlayerWithEntities(s.Self, velocity, .1, false, s.Movers, s.CollisionBodies)
		if !ok || quake.Horizontal(s.Self, next.Position) < 1 {
			return cmd, false
		}
		below := next.Position
		below[2] -= 18.5
		floor := g.TracePlayerWithEntities(next.Position, below, false, s.Movers, s.CollisionBodies)
		if !floor.Valid || floor.StartSolid || floor.Fraction == 1 || floor.Normal[2] < .7 ||
			g.PlayerTouchesHazard(floor.End) || g.LaserMoveHazard(s.Self, floor.End) {
			return cmd, false
		}
		p.World.Command.MoveSource = "ware2_exit_stair_walk"
		p.World.Command.MoveLimitReason = ""
		return move, true
	}
	return cmd, false
}

func (p *Planner) ware2ConsoleCombatMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.campaignDependency
	if s.Map != "ware2" || p.World.Goal != "reach_level_exit" || p.World.Geometry == nil ||
		!s.OnGround || s.Health <= 0 || p.jump != nil {
		return cmd, false
	}
	if move, ok := p.ware2LeaveUpperPowerLift(s, cmd); ok {
		return move, true
	}
	if p.elevator != nil {
		return cmd, false
	}
	if d == nil {
		if move, ok := p.ware2PowerConsoleMove(s, cmd); ok {
			return move, true
		}
		return p.ware2LowerWestCombatMove(s, cmd)
	}
	if move, ok := p.ware2VerifyWallApproach(s, cmd); ok {
		return move, true
	}
	if math.Abs(s.Self[2]-d.Goal[2]) > 4 {
		return cmd, false
	}
	if shot, ok := p.ware2ShootExitCharge(s, cmd); ok {
		return shot, true
	}
	button := ware2DoorButtonModel(d.DoorModel)
	lower := button != 0 && d.Activation.Trigger.Model == button
	switch {
	case ware2ExitStairsTask(s, d), d.DoorModel == 60 && d.Activation.Trigger.Model == 56, lower:
	default:
		return cmd, false
	}
	if !d.ButtonMoved && quake.Horizontal(s.Self, d.Goal) <= 30 {
		if lower {
			if move, ok := p.campaignDependencyButtonCommand(cmd); ok {
				p.World.Command.MoveSource = "campaign_dependency_button"
				return move, true
			}
		}
		return cmd, false
	}
	if (ware2UpperExitBlastPending(s, d) || ware2ExitStairsTask(s, d) && d.ButtonMoved) &&
		quake.Horizontal(s.Self, d.Goal) <= 32 {
		cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
		p.World.Command.MoveSource = "ware2_wait_for_exit_mechanism"
		return cmd, true
	}
	for _, step := range p.World.Route {
		target := step.Position
		if step.Kind != 2 || math.Abs(target[2]-s.Self[2]) > 4 {
			return cmd, false
		}
		if quake.Horizontal(s.Self, target) < 10 {
			continue
		}
		return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "ware2_console_combat_route", 220)
	}
	// A route within one AAS area has no intermediate waypoints. Keep
	// walking the checked final leg while the combat policy owns aim.
	if lower && !d.ButtonMoved && p.World.Navigation == "ready" && quake.Horizontal(s.Self, d.Goal) <= 180 {
		if d.DoorModel == 9 {
			// A tank can occupy the button's approach. Use the clear
			// side of the room instead of walking into its hull.
			for _, enemy := range s.Enemies {
				if enemy.Class != "monster_tank" || enemy.ClearShot == nil || !*enemy.ClearShot ||
					enemy.Origin[0] >= s.Self[0] || enemy.Origin[0] <= d.Goal[0] ||
					quake.Horizontal(s.Self, enemy.Origin) > 112 || math.Abs(s.Self[1]-enemy.Origin[1]) >= 56 {
					continue
				}
				target := quake.Vec3{s.Self[0], enemy.Origin[1] + 64, s.Self[2]}
				if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "ware2_console_tank_detour", 180); ok {
					return move, true
				}
			}
		}
		return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, d.Goal, "ware2_console_combat_final_leg", 180)
	}
	return cmd, false
}

// Combat can carry the player onto the raised power lift while navigation
// still expects to board below. The upper deck has no outgoing walking reach.
func (p *Planner) ware2LeaveUpperPowerLift(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	g := p.World.Geometry
	if s.Map != "ware2" || p.campaignDestination != "jail1" || !p.ware2Power.powered ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 ||
		p.jump != nil || p.Nav == nil || !g.MovementComplete() ||
		x < 78 || x > 178 || y < -1080 || y > -956 || math.Abs(z-216.125) > 2 {
		return cmd, false
	}
	if ride := p.elevator; ride != nil && ride.model != 93 {
		return cmd, false
	}
	for _, mover := range s.Movers {
		if mover.Model != 93 || mover.Origin != (quake.Vec3{}) || !mover.SolidKnown || mover.Solid != 31 {
			continue
		}
		const speed = 140.0
		at := s.Self
		for range 10 {
			next, ok := p.bunk1SupportedRouteStep(at, quake.Vec3{0, speed, -80}, s.Movers, s.CollisionBodies)
			if !ok || next[1] < at[1]+4 || math.Abs(next[2]-z) > 4 {
				break
			}
			at = next
			at[2] += .01
			if at[1] > -967 {
				if _, ok := p.Nav.Route(at, p.goalPoint); ok {
					if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, at, "ware2_upper_power_lift_rejoin", speed); ok {
						// Learned combat can take ownership before the elevator
						// command advances from ride to exit at the upper stop.
						p.elevator = nil
						p.World.Elevator = ""
						p.routeKnown = false
						return move, true
					}
				}
			}
		}
	}
	return cmd, false
}

// Walk the short, supported approach to the console while preserving aim.
func (p *Planner) ware2PowerConsoleMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if s.Map != "ware2" || p.campaignDestination != "jail1" || p.World.Campaign == nil ||
		p.World.Goal != "reach_level_exit" || p.World.Navigation != "ready" || !s.OnGround ||
		p.jump != nil || p.elevator != nil || s.Health < 32 || !p.World.Geometry.MovementComplete() {
		return cmd, false
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if p.World.Campaign.State == "unlock_ware2_cargo_doors" &&
		x >= 602 && x <= 639 && y >= 400 && y <= 505 && math.Abs(z+471.875) < 2 {
		// The cargo aisle turns at the end of the wall. The AAS waypoint
		// lies just east of the wall and a straight approach clips it.
		target := quake.Vec3{x, 487, z}
		if y >= 477 {
			target = quake.Vec3{651, max(y, 487), -487.875}
		}
		if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "ware2_cargo_aisle_corner", 125); ok {
			return move, true
		}
	}
	if math.Abs(z-p.goalPoint[2]) > 1 {
		return cmd, false
	}
	source, near, far, speed := "ware2_detention_console_combat", 8.0, 120.0, 270.0
	switch p.World.Campaign.State {
	case "unlock_ware2_cargo_doors":
		// In the lower cargo bay AAS can point back toward the lift even
		// when the switch is a few steps away across the same floor.
		if s.Self[2] > -486 || p.goalPoint[0] < 968 || p.goalPoint[0] > 1000 ||
			p.goalPoint[1] < 528 || p.goalPoint[1] > 624 {
			return cmd, false
		}
		source, near, far, speed = "ware2_cargo_console", 3, 64, 200
	case "open_ware2_detention_route":
	default:
		return cmd, false
	}
	distance := quake.Horizontal(s.Self, p.goalPoint)
	if distance < near || distance > far {
		return cmd, false
	}
	path := p.World.Geometry.TracePlayerWithEntities(s.Self, p.goalPoint, false, s.Movers, s.CollisionBodies)
	if !path.Valid || path.StartSolid || path.Fraction < 1 {
		return cmd, false
	}
	mid := quake.Vec3{(s.Self[0] + p.goalPoint[0]) / 2, (s.Self[1] + p.goalPoint[1]) / 2, s.Self[2]}
	if !coverWalkClear(p.World, s.Self, mid) || !coverWalkClear(p.World, mid, p.goalPoint) {
		return cmd, false
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, p.goalPoint, source, speed)
}

func (p *Planner) ware2LowerWestCombatMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "ware2" || p.campaignDestination != "jail1" || p.World.Campaign == nil ||
		p.World.Campaign.State != "approach_exit" || math.Abs(z+231.875) > 2 || !ware2NorthLowerDoorOpen(s) {
		return cmd, false
	}
	if x >= 1860 && x <= 2244 && y >= 224 && y <= 306 && p.World.Goal == "reach_level_exit" &&
		s.OnGround && s.Health > 0 && p.jump == nil && p.elevator == nil {
		for _, enemy := range s.Enemies {
			if enemy.ClearShot != nil && *enemy.ClearShot && quake.Distance(s.Self, enemy.Origin) < 225 {
				return cmd, false
			}
		}
		// Finish the turn past the north door under distant fire. The
		// policy still aims while navigation crosses the open corridor.
		if move, ok := p.campaignFollowWalkingReaches(s, cmd, "ware2_lower_north_corridor", 185, 150); ok {
			return move, true
		}
	}
	if x < 2112 || x > 2244 || y < -64 || y > 235 {
		return cmd, false
	}
	// Once the north door is raised, cross toward it while the policy
	// fires. Retreating east can lead back to the closed one-shot door.
	for _, step := range p.World.Route {
		if step.Kind != 2 || math.Abs(step.Position[2]-z) > 4 || step.Position[0] > 2244 {
			return cmd, false
		}
		if quake.Horizontal(s.Self, step.Position) >= 10 {
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, step.Position, "ware2_lower_west_exit", 210)
		}
	}
	return cmd, false
}

func ware2NorthLowerDoorOpen(s quake.Snapshot) bool {
	for _, mover := range s.Movers {
		if mover.Model == 11 && mover.SolidKnown && mover.Origin[2] >= 100 {
			return true
		}
	}
	return false
}

func (p *Planner) ware2LowerDoorSuperseded(s quake.Snapshot, d *CampaignDependency) bool {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "ware2" || d == nil || d.DoorModel != 9 || d.Activation.Trigger.Model != 7 ||
		p.Nav == nil || p.World.Geometry == nil || x < 2070 || x > 2240 || y < -72 || y > 280 ||
		math.Abs(z+231.875) > 2 || !ware2NorthLowerDoorOpen(s) {
		return false
	}
	for _, exit := range p.World.Geometry.Exits() {
		if exit.Model == 100 {
			to, ok := p.campaignExitContact(exit, s.Self)
			if ok {
				_, reachable := p.campaignDependencyNavigator(s).Route(s.Self, to)
				return reachable
			}
		}
	}
	return false
}

func (p *Planner) ware2BreakJumpApproach(s quake.Snapshot, prev, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g := p.World.Geometry
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "ware2" || p.campaignDestination != "jail1" || p.World.Goal != "reach_level_exit" ||
		g == nil || !s.OnGround || s.Health <= 0 || s.Teammate != nil || campaignConfirmedThreat(s) ||
		x < 1640 || x > 1674 || y < 533 || y > 571 || math.Abs(z+223.875) > 4 {
		return cmd, false
	}
	switch policy.EquippedWeaponName(s.Weapon) {
	case "Blaster", "Machinegun", "Shotgun", "Super Shotgun", "Chaingun", "HyperBlaster", "Railgun":
	default:
		return cmd, false
	}
	for _, e := range g.Entities {
		if e.Model != 23 || e.Class != "func_explosive" || e.Damage != 0 || e.Health <= 0 || e.TargetName != "" {
			continue
		}
		for _, mover := range s.Movers {
			if mover.Model != e.Model || !mover.SolidKnown || mover.Solid != 31 {
				continue
			}
			from := s.EyePoint()
			from[2] -= 8
			target := quake.Vec3{1696, y, from[2]}
			_, hit := g.TraceProjectileWithObservedMovers(from, target, s.Movers)
			if hit != mover.ID || hit == 0 {
				return cmd, false
			}
			cmd.Yaw = quake.YawTo(from, target, s.DeltaAngles[1])
			cmd.Pitch = quake.PitchTo(from, target, s.DeltaAngles[0])
			cmd.Forward, cmd.Side, cmd.Up, cmd.Buttons = 0, 0, 0, 0
			if absAngle(cmd.Yaw-prev.Yaw) <= 256 && absAngle(cmd.Pitch-prev.Pitch) <= 256 {
				cmd.Buttons = 1
			}
			p.World.Command.AimSource = "ware2_break_jump_approach"
			p.World.Command.AimPoint = &target
			return cmd, true
		}
	}
	return cmd, false
}

func (p *Planner) ware2PowerGoal(s quake.Snapshot) (quake.Vec3, bool) {
	g := p.World.Geometry
	progress := &p.ware2Power
	if s.Map != "ware2" || s.Teammate != nil || progress.exitOpened || g == nil || p.Nav == nil || s.Health <= 0 {
		return quake.Vec3{}, false
	}
	model, target, state := 95, "t254", "insert_ware2_power_cube"
	fuse := quake.Vec3{-96, -1168, 71}
	if progress.powered {
		model, target, state = 74, "t276", "unlock_ware2_cargo_doors"
		fuse = quake.Vec3{1040, 576, -440.875}
	}
	if progress.unlocked {
		model, target, state = 54, "t299", "open_ware2_detention_route"
		fuse = quake.Vec3{1216, 16, -120}
	}
	powered := warehouseFusePresent(s, fuse)
	if !s.InventoryKnown && !powered {
		return quake.Vec3{}, false
	}
	for _, e := range g.Entities {
		if e.Model != model || e.Class != "trigger_multiple" || e.Target != target {
			continue
		}
		bounds, ok := g.TouchBounds(e)
		if !ok {
			break
		}
		center := quake.Vec3{
			(bounds.Min[0] + bounds.Max[0]) / 2,
			(bounds.Min[1] + bounds.Max[1]) / 2,
			(bounds.Min[2] + bounds.Max[2]) / 2,
		}
		count := inventoryCount(s, "Power Cube")
		if powered || count < progress.cubes && quake.Distance(s.Self, center) < 56 {
			if s.InventoryKnown {
				progress.cubes = count
			}
			p.routeKnown = false
			switch {
			case progress.unlocked:
				progress.exitOpened = true
			case progress.powered:
				progress.unlocked = true
			default:
				progress.powered = true
			}
			return p.ware2PowerGoal(s)
		}
		progress.cubes = count
		if count == 0 {
			break
		}
		goal, ok := p.campaignExitContact(quake.MapExit{Min: bounds.Min, Max: bounds.Max, Center: center}, s.Self)
		if ok {
			p.World.Campaign.State = state
		}
		return goal, ok
	}
	return quake.Vec3{}, false
}

func (p *Planner) ware2NorthStairsMove(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "ware2" || !p.ware2Power.powered || p.campaignDestination != "jail1" ||
		p.World.Geometry == nil || !s.OnGround || s.Health <= 0 ||
		x < -314 || math.Abs(y-272) > 18 || z < 34 || z > 218 {
		return cmd, false
	}
	if keepAim {
		if x > 132 || p.World.Campaign == nil || p.World.Campaign.State != "unlock_ware2_cargo_doors" ||
			p.World.Goal != "reach_level_exit" || p.elevator != nil || p.jump != nil {
			return cmd, false
		}
		// Follow the stair entrance while retaining combat aim and fire.
		// Unrestricted retreat here can fall into the yard below.
		move := worldMove(cmd, s, -326-x, 272-y, 180, true)
		move.Up = 0
		probe := move
		probe.Msec = 100
		step := predictCombatGroundStep(s, probe)
		if step == nil {
			return cmd, false
		}
		velocity := step.Velocity
		velocity[2] = -80
		next, clear := p.bunk1SupportedRouteStep(s.Self, velocity, s.Movers, s.CollisionBodies)
		if !clear || next[0] >= x {
			return cmd, false
		}
		p.World.Command.MoveSource = "ware2_north_stairs_combat"
		p.World.Command.MoveLimitReason = ""
		return move, true
	}
	if x > 80 || math.Abs(y-272) > 16 || campaignConfirmedThreat(s) {
		return cmd, false
	}
	move := worldMove(cmd, s, -326-x, 272-y, 85, false)
	probe := move
	probe.Msec = 100
	if !p.ware1GroundMoveClear(s, probe, s.Movers) {
		return cmd, false
	}
	p.World.Command.MoveSource = "ware2_north_stairs"
	return move, true
}

func (p *Planner) ware2CargoStairWalk(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.World.Campaign
	if s.Map != "ware2" || s.Teammate != nil || d == nil ||
		(d.State != "unlock_ware2_cargo_doors" && d.State != "open_ware2_detention_route") ||
		p.World.Geometry == nil || p.World.Goal != "reach_level_exit" || !s.OnGround ||
		s.Health <= 0 || campaignConfirmedThreat(s) ||
		p.jump != nil && (p.jump.airborne || p.jump.phase != 0) {
		return cmd, false
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if x < -420 || x > -345 || y < 417 || y > 585 || z <= -100 || z > -20 {
		return cmd, false
	}
	// The AAS rejoin crosses multiple shallow treads. Walk along the stairs
	// and check support at each step before discarding a planned jump.
	move := worldMove(cmd, s, 0, 1, 110, false)
	move.Up = 0
	probe := move
	probe.Msec = 100
	step := predictCombatGroundStep(s, probe)
	if step == nil {
		return cmd, false
	}
	velocity := step.Velocity
	velocity[2] = -80
	next, clear := p.bunk1SupportedRouteStep(s.Self, velocity, s.Movers, s.CollisionBodies)
	if !clear || next[1] <= y {
		return cmd, false
	}
	p.jump = nil
	p.World.Command.MoveSource = "ware2_cargo_stair_walk"
	return move, true
}

func (p *Planner) ware2CargoLiftStairRejoin(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "ware2" || p.campaignDestination != "jail1" || p.Nav == nil ||
		!s.OnGround || s.Health <= 0 || x < 480 || x > 625 || y < 350 || y > 490 || z < -490 || z > -424 {
		return cmd, false
	}
	// Below the lift dock, the straight boarding vector runs into the
	// wall. The AAS walking route climbs around its east end.
	dock := quake.Vec3{412, 576, -407.875}
	route, ok := p.Nav.Route(s.Self, dock)
	if !ok {
		return cmd, false
	}
	for _, step := range route {
		if step.Kind != 2 {
			return cmd, false
		}
		if quake.Horizontal(s.Self, step.Position) < 8 {
			continue
		}
		move, active := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, step.Position, "ware2_cargo_lift_stairs", 155)
		if active {
			p.World.Elevator = "cargo_lift_stair_rejoin"
		}
		return move, active
	}
	return cmd, false
}

func (p *Planner) ware2SouthRampMove(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	if move, ok := p.ware2ConveyorBankMove(s, cmd); ok {
		return move, true
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	upperTurn := x >= 1256 && x < 1414 && y >= -580 && y <= -420 && math.Abs(z-152.125) < 2
	if s.Map != "ware2" || p.campaignDestination != "jail1" || p.World.Goal != "reach_level_exit" ||
		p.World.Geometry == nil || !s.OnGround || s.Health <= 0 || p.jump != nil || p.elevator != nil ||
		p.campaignDependency != nil {
		return cmd, false
	}
	if !upperTurn && (x < 710 || x > 1344 || y < -850 || y > -580 || z < 22 || z > 161 ||
		y > -716 && (x < 1270 || z < 149)) {
		return cmd, false
	}
	// Align on the south bank before going east. The route edge starts
	// on the ramp, but combat retreat can cross the adjacent lower bay.
	targetX, targetY := 1328.0, -787.0
	if x < 850 && math.Abs(y+787) > 14 {
		targetX = min(x+16, 796)
	}
	if (x >= 1318 || y > -772) && x >= 1270 && z >= 143 {
		targetX, targetY = 1297, -574
		if y < -770 {
			targetX, targetY = 1328, -752
		}
	}
	if upperTurn {
		targetX, targetY = 1428, max(-535, min(y, -486))
	}
	move := worldMove(cmd, s, targetX-x, targetY-y, 145, keepAim)
	move.Up = 0
	probe := move
	probe.Msec = 100
	step := predictCombatGroundStep(s, probe)
	if step == nil {
		return cmd, false
	}
	velocity := step.Velocity
	velocity[2] = -80
	next, clear := p.bunk1SupportedRouteStep(s.Self, velocity, s.Movers, s.CollisionBodies)
	if !clear || next[1] < -850 || (next[1] > -716 && next[2] < 149) {
		return cmd, false
	}
	p.World.Command.MoveSource = "ware2_south_ramp"
	p.World.Command.MoveLimitReason = ""
	return move, true
}

func (p *Planner) ware2CargoDescent(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if s.Map != "ware2" || p.World.Campaign == nil || p.World.Campaign.State != "unlock_ware2_cargo_doors" ||
		p.World.Geometry == nil || p.Nav == nil || p.jump != nil || !s.OnGround ||
		s.Health <= 0 || campaignConfirmedThreat(s) {
		return cmd, false
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	route := p.World.Route
	if x >= 980 && x <= 1020 && y >= 452 && y < 490 && z >= -110 && z <= -101 &&
		len(route) > 0 && (route[0].ToArea == 1533 || route[0].ToArea == 1547) {
		// The cargo approach has a shallow raised lip. Use the same
		// step-slide check as the native hull before descending the shaft.
		move := worldMove(cmd, s, max(-8, min(8, 1009-x)), 24, 90, false)
		move.Up = 0
		probe := move
		probe.Msec = 100
		step := predictCombatGroundStep(s, probe)
		if step == nil {
			return cmd, false
		}
		velocity := step.Velocity
		velocity[2] = -80
		next, ok := p.bunk1SupportedRouteStep(s.Self, velocity, s.Movers, s.CollisionBodies)
		if !ok || next[1] <= y || next[2] < z-2 {
			return cmd, false
		}
		p.World.Command.MoveSource = "ware2_cargo_descent_approach"
		return move, true
	}
	if x < 980 || x > 1020 || y < 490 || y > 510 || math.Abs(z+103.875) > 2 {
		return cmd, false
	}
	// The AAS walk-off ends in midair. Check the actual lower shelf
	// under the doorway and let the normal walk-off skill steer to it.
	above := quake.Vec3{x, 532, z}
	below := above
	below[2] -= 224
	g := p.World.Geometry
	path := g.TracePlayerWithEntities(s.Self, above, false, s.Movers, s.CollisionBodies)
	floor := g.TracePlayerWithEntities(above, below, false, s.Movers, s.CollisionBodies)
	if !path.Valid || path.StartSolid || path.Fraction < 1 || !floor.Valid || floor.StartSolid ||
		floor.Fraction == 1 || floor.Normal[2] < .7 || math.Abs(floor.End[2]+296) > 2 {
		return cmd, false
	}
	landing := floor.End
	landing[2] += .125
	damage := estimatedDropDamage(z-landing[2], s.SelfVelocity[2], s.Gravity)
	if !affordableDrop(s.Health, damage) || g.PlayerTouchesHazard(landing) ||
		g.LaserMoveHazard(s.Self, above) || g.LaserMoveHazard(above, landing) {
		return cmd, false
	}
	if _, ok := p.Nav.Route(landing, p.goalPoint); !ok {
		return cmd, false
	}
	p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, phase: 2,
		speed: 40, drop: true, expectedDamage: damage}
	move, active := p.jumpCommand(quake.UserCmd{Yaw: cmd.Yaw})
	p.World.Command.MoveSource = "ware2_cargo_descent"
	return move, active
}
