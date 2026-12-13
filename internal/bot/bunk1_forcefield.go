package bot

import (
	"math"
	"os"
	"slices"

	"q2coopbot/internal/quake"
)

func removeBunk1BlockedWallReaches(nav *quake.Navigator, g *quake.MapInfo) {
	const wallModel = 9
	if !g.MovementComplete() {
		return
	}
	for _, entity := range g.Entities {
		if entity.Model != wallModel || entity.Class != "func_wall" ||
			entity.TargetName != "" || entity.SpawnFlags&7 != 0 {
			continue
		}
		// The static west wall is a separate BSP model. The AAS has
		// walking reaches across its brush even though it never opens.
		wall := quake.Mover{Model: wallModel, Solid: 31, SolidKnown: true}
		for i, edges := range nav.Edges {
			nav.Edges[i] = slices.DeleteFunc(edges, func(edge quake.Edge) bool {
				return edge.Kind == 2 && !g.MoverHullClear(wall, edge.Start, edge.End)
			})
		}
		return
	}
}

func (p *Planner) bunk1ForcefieldGapCombatMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if os.Getenv("Q2_BUNK1_FORCEFIELD_JUMP") != "1" || !bunk1ReturnEnabled() ||
		s.Map != "bunk1" || p.campaignDestination != "ware1" || p.World.Geometry == nil {
		return cmd, false
	}
	input := quake.UserCmd{Msec: cmd.Msec}
	decision := p.World.Command
	var move quake.UserCmd
	var active bool
	if move, ok := p.bunk1ApproachWallThirdGap(s, cmd, p.World.Route); ok {
		return move, true
	}
	p.bunk1ResumeWallThirdGap(s, p.World.Route)
	if p.jump != nil {
		if p.jump.forcefieldStage == 0 {
			return cmd, false
		}
		move, active = p.jumpCommand(input)
	} else {
		d := p.campaignDependency
		route := p.bunk1DeckJumpRoute(s, p.World.Route)
		if d == nil || d.DoorModel != 93 || d.ButtonMoved {
			return cmd, false
		}
		if move, onDeck := p.bunk1ForcefieldDeckWalk(s, cmd, route); onDeck {
			return move, true
		}
		if move, atButton := p.bunk1WallButtonStand(s, cmd, d, route); atButton {
			return move, true
		}
		if !p.bunk1BypassJump(route) {
			return cmd, false
		}
		stage := 0
		switch route[0].ToArea {
		case 2992, 3029:
			stage = 1
			if route[0].ToArea == 3029 {
				stage = 3
			}
			start := route[0].Position
			distance := quake.Horizontal(s.Self, start)
			if s.OnGround && distance <= 36 && math.Abs(start[2]-s.Self[2]) <= 8 {
				if math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1]) > 75 {
					cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
					p.World.Command.MoveSource = "bunk1_forcefield_combat_jump"
					p.World.Command.MoveLimitReason = "jump_edge_braking"
					return cmd, true
				}
				if distance > bunk1JumpArrival(route[0].ToArea) {
					return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, start, "bunk1_forcefield_combat_jump", 60)
				}
			}
			move, active = p.bunk1BypassJumpCommand(s, input)
		case 3070:
			stage = 2
			move, active = p.bunk1BypassJumpCommand(s, input)
		default:
			return cmd, false
		}
		if p.jump != nil {
			p.jump.forcefieldStage = stage
		}
	}
	if !active {
		p.World.Command = decision
		return cmd, false
	}
	decision.MoveSource = "bunk1_forcefield_combat_jump"
	decision.MoveLimitReason = p.World.Command.LimitReason
	decision.Skill = p.World.Command.Skill
	p.World.Command = decision
	return copyRouteMovement(cmd, move, s), true
}

// Register the wall button when the upcoming exit route crosses the observed
// solid wall. The detour can begin before the bot is close enough to hit it.
func (p *Planner) bunk1WallButtonOnRoute(s quake.Snapshot) *CampaignDependency {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	northPocket := x >= -1456 && x <= -1416 && y >= 1110 && y <= 1138 && math.Abs(z-24.125) <= 2
	wallCorridor := x >= -1270 && x <= -900 && y >= 408 && y <= 820 && z >= -48 && z <= 30
	if !bunk1ReturnEnabled() ||
		s.Map != "bunk1" || s.Teammate != nil || p.campaignDestination != "ware1" ||
		p.bunk1ExplosiveCleared || p.Nav == nil || p.World.Geometry == nil || !s.OnGround || s.Health <= 0 ||
		p.World.Campaign == nil || p.World.Campaign.Exit == nil || s.Frame < p.campaignDependencyRetry ||
		!wallCorridor && !northPocket {
		return nil
	}
	// The goal route can lead up to the closed field without intersecting the
	// explosive wall. In that corridor, route to the observed wall release.
	fieldClosed, fieldObserved := false, false
	if s.Self[1] >= 680 {
		for _, mover := range s.Movers {
			if mover.Model == 139 && mover.SolidKnown {
				fieldObserved = true
				fieldClosed = mover.Solid != 0
			}
		}
	}
	// In the north pocket the field may be outside the visible set.
	// A solid pocket door can still block the planned exit route.
	pocketBlocked := false
	if northPocket && !fieldObserved {
		for _, mover := range s.Movers {
			if mover.Model != 8 || !mover.SolidKnown || mover.Solid == 0 {
				continue
			}
			route, _ := p.Nav.Route(s.Self, p.World.Campaign.Exit.Center)
			from := s.Self
			for _, step := range route {
				if step.Kind != 2 || math.Abs(step.Position[2]-z) > 4 || quake.Horizontal(s.Self, step.Position) > 160 {
					break
				}
				pocketBlocked = !p.World.Geometry.MoverHullClear(mover, from, step.Position)
				if pocketBlocked {
					break
				}
				from = step.Position
			}
			break
		}
	}
	lookAhead := wallCorridor && os.Getenv("Q2_BUNK1_WALL_ROUTE_LOOKAHEAD") == "1"
	if !fieldClosed && !pocketBlocked && !lookAhead {
		return nil
	}
	for _, mover := range s.Movers {
		if mover.Model != 93 || !mover.SolidKnown || mover.Solid == 0 {
			continue
		}
		if fieldClosed || pocketBlocked {
			if d := p.bunk1ButtonDependency(s, 93, mover); d != nil {
				d.ProbeFrom, d.ProbeTo = s.Self, s.Self
				return d
			}
		}
		if !lookAhead {
			return nil
		}
		route, ok := p.Nav.Route(s.Self, p.World.Campaign.Exit.Center)
		if !ok {
			return nil
		}
		from, length := s.Self, 0.0
		for _, step := range route {
			length += quake.Distance(from, step.Position)
			if length > 600 {
				break
			}
			if !p.World.Geometry.MoverHullClear(mover, from, step.Position) {
				if d := p.bunk1ButtonDependency(s, 93, mover); d != nil {
					d.ProbeFrom, d.ProbeTo = from, step.Position
					return d
				}
				return nil
			}
			from = step.Position
		}
		break
	}
	return nil
}

func (p *Planner) bunk1WallButtonFromDeck(s quake.Snapshot) *CampaignDependency {
	if os.Getenv("Q2_BUNK1_FORCEFIELD_JUMP") != "1" || !bunk1ReturnEnabled() ||
		s.Map != "bunk1" || p.campaignDestination != "ware1" || p.bunk1ExplosiveCleared ||
		p.Nav == nil || p.World.Geometry == nil || !s.OnGround || s.Frame < p.campaignDependencyRetry ||
		math.Abs(s.Self[2]-24.125) > 5 || s.Self[0] < -1360 || s.Self[0] > -1190 ||
		s.Self[1] < 590 || s.Self[1] > 920 {
		return nil
	}
	switch p.Nav.AreaFor(s.Self) {
	case 3065, 3066, 3070, 3029, 2963, 2961:
	default:
		return nil
	}
	for _, mover := range s.Movers {
		if mover.Model == 93 && (!mover.SolidKnown || mover.Solid != 0) {
			// A save or an expired request can leave us on the authored
			// button route. Reacquire it only from the observed solid wall.
			if d := p.bunk1ButtonDependency(s, 93, mover); d != nil {
				d.ProbeFrom, d.ProbeTo = s.Self, s.Self
				return d
			}
		}
	}
	return nil
}

// The panel and the explosive wall are separate locks. A panel activated
// during combat can leave the wall button pending after its route times out.
func (p *Planner) bunk1WallButtonAfterPanel(s quake.Snapshot) *CampaignDependency {
	if os.Getenv("Q2_BUNK1_WALL_RETRY_AFTER_PANEL") != "1" || !bunk1ReturnEnabled() ||
		s.Map != "bunk1" || s.Teammate != nil || p.campaignDestination != "ware1" || p.bunk1ExplosiveCleared ||
		p.Nav == nil || p.World.Geometry == nil || !s.OnGround || s.Health <= 0 ||
		s.Frame < p.campaignDependencyRetry || s.Self[0] < -1270 || s.Self[0] > -660 ||
		s.Self[1] < 420 || s.Self[1] > 1080 || s.Self[2] < -48 || s.Self[2] > 30 {
		return nil
	}
	var wall *quake.Mover
	panelPressed := false
	for i := range s.Movers {
		mover := &s.Movers[i]
		switch mover.Model {
		case 93:
			if mover.SolidKnown && mover.Solid != 0 {
				wall = mover
			}
		case 139:
			if !mover.SolidKnown || mover.Solid != 0 {
				return nil
			}
		case 149:
			panelPressed = mover.Origin[1] >= 10
		}
	}
	if wall == nil || !panelPressed {
		return nil
	}
	d := p.bunk1ButtonDependency(s, 93, *wall)
	if d != nil {
		d.ProbeFrom, d.ProbeTo = s.Self, s.Self
	}
	return d
}

func (p *Planner) bunk1ButtonEffectWait(s quake.Snapshot) string {
	d := p.campaignDependency
	if os.Getenv("Q2_BUNK1_FORCEFIELD_JUMP") != "1" || s.Map != "bunk1" || !s.OnGround || s.Health <= 15 ||
		d == nil || !d.ButtonMoved || d.buttonMovedAt <= 0 || s.Frame < d.buttonMovedAt ||
		quake.Horizontal(s.Self, d.Goal) > 68 || math.Abs(s.Self[2]-d.Goal[2]) > 4 {
		return ""
	}
	// Remain at the last observation point during the brief native effects
	// so disappearance is distinguishable from leaving PVS.
	age := s.Frame - d.buttonMovedAt
	if d.DoorModel == 93 && age < 16 {
		return "bunk1_wall_wait_for_explosion"
	}
	if d.DoorModel == 139 && age < 10 {
		return "bunk1_forcefield_wait_for_open"
	}
	return ""
}

// On the narrow landing decks between the jumps, keep the same checked
// route ownership after touching down. An ordinary combat strafe can step off.
func (p *Planner) bunk1ForcefieldDeckWalk(s quake.Snapshot, cmd quake.UserCmd, route []quake.Waypoint) (quake.UserCmd, bool) {
	if p.World.Goal != "reach_level_exit" || !s.OnGround || math.Abs(s.Self[2]-24.125) > 5 ||
		s.Self[0] < -1360 || s.Self[0] > -1197 || s.Self[1] < 454 || s.Self[1] > 887 ||
		len(route) == 0 || route[0].Kind != 2 {
		return cmd, false
	}
	target := route[0].Position
	if math.Abs(target[2]-s.Self[2]) > 10 || target[1] < s.Self[1]-12 ||
		quake.Horizontal(s.Self, target) > 105 {
		return cmd, false
	}
	const source = "bunk1_forcefield_combat_deck"
	if move, ok := p.bunk1SupportedCombatMove(s, cmd, target, source); ok {
		return move, true
	}
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	p.World.Command.MoveSource = source
	p.World.Command.MoveLimitReason = "deck_wait_for_support"
	return cmd, true
}

// Continue following the supported deck to the approach for the wall button
// after the final corner, while leaving its activation to the campaign logic.
func (p *Planner) bunk1WallButtonStand(s quake.Snapshot, cmd quake.UserCmd, d *CampaignDependency, route []quake.Waypoint) (quake.UserCmd, bool) {
	if os.Getenv("Q2_BUNK1_WALL_BUTTON_STAND") != "1" || p.World.Goal != "reach_level_exit" || !s.OnGround ||
		s.Self[0] < -1340 || s.Self[0] > -1248 || s.Self[1] < 881 || s.Self[1] > 937 ||
		math.Abs(s.Self[2]-24.125) > 5 || d.Activation.Trigger.Model != 94 {
		return cmd, false
	}
	target := d.Goal
	if len(route) > 0 {
		step := route[0]
		if step.Kind != 2 || math.Abs(step.Position[2]-s.Self[2]) > 8 || quake.Horizontal(s.Self, step.Position) > 80 {
			return cmd, false
		}
		if quake.Horizontal(s.Self, step.Position) > 6 {
			target = step.Position
		}
	}
	const source = "bunk1_wall_button_stand"
	if move, clear := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, source, 110); clear {
		return move, true
	}
	if quake.Horizontal(s.Self, d.Goal) > 28 {
		return cmd, false
	}
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	p.World.Command.MoveSource = source
	return cmd, true
}

// Go around the crate on the lower floor when approaching the wall button
// or the health kit above it.
func (p *Planner) bunk1WallCrateBypass(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	d := p.campaignDependency
	healthRoute := p.World.Goal == "recover_health" && p.goalPoint == (quake.Vec3{-1472, 760, 24.125})
	wallRoute := p.World.Goal == "reach_level_exit" && os.Getenv("Q2_BUNK1_WALL_CRATE_BYPASS") == "1" &&
		(d == nil || d.DoorModel == 93 && !d.ButtonMoved)
	if (!healthRoute && !wallRoute) || !bunk1ReturnEnabled() ||
		s.Map != "bunk1" || s.Teammate != nil || p.World.Geometry == nil || p.campaignDestination != "ware1" ||
		p.jump != nil || p.elevator != nil || !s.OnGround || s.Health <= 0 ||
		math.Abs(s.Self[2]+39.875) > 4 {
		return cmd, false
	}
	x, y := s.Self[0], s.Self[1]
	if x < -1480 || x > -1325 || y < 590 || y > 730 || x > -1427 && y > 614 {
		return cmd, false
	}
	blocked := false
	for _, mover := range s.Movers {
		if mover.Model == 95 && mover.SolidKnown && mover.Solid != 0 {
			blocked = true
			break
		}
	}
	if !blocked {
		return cmd, false
	}
	target := quake.Vec3{-1315, 610, -39.875}
	if y > 614 {
		target[0] = min(x, -1440)
		if x > -1436 {
			target[1] = y
		}
	}
	if x >= -1335 && y <= 614 {
		p.routeKnown = false
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "bunk1_wall_crate_bypass", 125)
}

func (p *Planner) bunk1WallLipDrop(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	const source = "bunk1_wall_lip_drop"
	if p.jump != nil {
		if p.jump.factoryCrossing == source {
			return p.factoryCrossingCommand(s, cmd)
		}
		return cmd, false
	}
	d := p.campaignDependency
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "bunk1" || p.campaignDestination != "ware1" || d == nil ||
		d.DoorModel != 93 || d.Activation.Trigger.Model != 94 || d.State != "approach_activation" ||
		p.World.Goal != "reach_level_exit" || p.Nav == nil || !s.OnGround || s.Health <= 0 ||
		x < -935 || x > -922 || y < 728 || y > 775 || math.Abs(z-24.125) > 2 {
		return cmd, false
	}
	// The AAS drop is beside the lower monster's route. Use the same
	// floor farther south when the fall and the onward route check out.
	landing := quake.Vec3{-974, 696, -39.875}
	area := p.Nav.ExactAreaFor(landing)
	if area <= 0 || !p.planWalkOffRoute([]quake.Waypoint{
		{Kind: 7, ToArea: area, Position: s.Self},
		{Kind: 7, ToArea: area, Position: landing},
	}) {
		return cmd, false
	}
	for _, enemy := range s.Enemies {
		if quake.Distance(p.jump.landing, enemy.Origin) < 88 {
			p.jump = nil
			return cmd, false
		}
	}
	p.jump.factoryCrossing = source
	return p.factoryCrossingCommand(s, cmd)
}

func (p *Planner) bunk1WallShelfRejoin(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g := p.World.Geometry
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "bunk1" || s.Teammate != nil || p.campaignDestination != "ware1" ||
		p.World.Goal != "reach_level_exit" || p.World.Navigation != "unreachable" ||
		p.Nav == nil || !g.MovementComplete() || !s.OnGround || s.Health <= 0 || p.jump != nil || p.elevator != nil ||
		x < -950 || x > -932 || y < 320 || y > 368 || math.Abs(z-40.125) > 2 {
		return cmd, false
	}
	// The lip sits above the AAS. Sweep west at the current height,
	// then check for solid, walkable floor within a single step down.
	edge := quake.Vec3{-966, y, z}
	path := g.TracePlayerWithEntities(s.Self, edge, true, s.Movers, s.CollisionBodies)
	low := edge
	low[2] -= 18.5
	floor := g.TracePlayerWithEntities(edge, low, true, s.Movers, nil)
	if !path.Valid || path.StartSolid || path.Fraction < 1 ||
		!floor.Valid || floor.StartSolid || floor.Fraction >= 1 || floor.Normal[2] < .7 ||
		p.Nav.ExactAreaFor(floor.End) <= 0 || g.PlayerTouchesHazard(floor.End) || g.LaserMoveHazard(s.Self, edge) {
		return cmd, false
	}
	if _, ok := p.campaignDependencyNavigator(s).Route(floor.End, p.goalPoint); !ok {
		return cmd, false
	}
	move := worldMove(cmd, s, edge[0]-x, 0, 100, true)
	move.Up = -200
	probe := move
	probe.Msec = max(100, move.Msec)
	if !p.ware1GroundMoveClear(s, probe, s.Movers) {
		return cmd, false
	}
	p.routeKnown = false
	p.World.Command.MoveSource = "bunk1_wall_shelf_rejoin"
	p.World.Command.MoveLimitReason = ""
	return move, true
}

// Back out along the lower wall while U1 continues to aim and fire.
func (p *Planner) bunk1WallLowerMeleeRetreat(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if !bunk1CombatFirstTrial(s) || os.Getenv("Q2_BUNK1_WALL_LOWER_MELEE") != "1" ||
		p.campaignDestination != "ware1" || p.World.Geometry == nil || p.jump != nil ||
		p.elevator != nil || !s.OnGround || s.Health <= 0 {
		return cmd, false
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if x < -1340 || x > -1190 || y < 791 || y > 834 || math.Abs(z+39.875) > 4 {
		return cmd, false
	}
	target := quake.Vec3{-1140, y, z}
	for _, enemy := range s.Enemies {
		if enemy.Class != "monster_berserk" || enemy.ClearShot == nil || !*enemy.ClearShot ||
			math.Abs(enemy.Origin[2]-z) > 32 || quake.Horizontal(s.Self, enemy.Origin) >= 205 {
			continue
		}
		if quake.Horizontal(target, enemy.Origin) <= quake.Horizontal(s.Self, enemy.Origin)+12 ||
			!bunk1MoveMaintainsEnemyDistance(s, target) {
			continue
		}
		return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "bunk1_wall_lower_melee_retreat", 260)
	}
	return cmd, false
}

// Choose a supported retreat around the corner when backing straight up
// would leave the bot against the wall. U1 retains the shot and aim.
func (p *Planner) bunk1WestMeleeRetreat(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if !bunk1CombatFirstTrial(s) || os.Getenv("Q2_BUNK1_WEST_SPACING") != "1" ||
		p.campaignDestination != "ware1" || p.World.Geometry == nil || p.jump != nil ||
		p.elevator != nil || !s.OnGround || s.Health <= 0 {
		return cmd, false
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	// Healing can lead through the lower hall, where the bot
	// can enter melee range before the normal movement guard reports a fault.
	lowerHealthRoute := p.World.Goal == "recover_health" && s.Health <= 40 &&
		x >= -960 && x <= -620 && y >= 650 && y <= 925 && math.Abs(z+39.875) <= 4
	earlySpacing := !lowerHealthRoute && os.Getenv("Q2_BUNK1_WEST_EARLY_SPACING") == "1"
	if !lowerHealthRoute {
		if p.World.Goal != "reach_level_exit" || x < -1900 || x > -1575 || y < 108 || y > 975 || math.Abs(z-24.125) > 6 {
			return cmd, false
		}
		switch p.World.Command.MoveLimitReason {
		case "static_hull_blocked", "unsupported_motion_guard", "no_ground_support":
		default:
			if !earlySpacing {
				return cmd, false
			}
		}
	}
	var nearest *quake.Object
	distance := 128.0
	if earlySpacing {
		distance = 176
	}
	for i := range s.Enemies {
		enemy := &s.Enemies[i]
		if enemy.Class == "monster_berserk" && enemy.ClearShot != nil && *enemy.ClearShot && math.Abs(enemy.Origin[2]-z) <= 32 {
			if span := quake.Horizontal(s.Self, enemy.Origin); span < distance {
				distance, nearest = span, enemy
			}
		}
	}
	if nearest == nil {
		return cmd, false
	}
	if earlySpacing {
		// Keep an action that is already opening space. Intervene before a
		// wall rejection only when the current action cannot sustain retreat.
		probe := cmd
		probe.Msec = 100
		if step := predictCombatGroundStep(s, probe); step != nil &&
			p.ware1GroundMoveClear(s, probe, s.Movers) {
			at := s.Self
			at[0] += step.Displacement[0]
			at[1] += step.Displacement[1]
			if quake.Horizontal(at, nearest.Origin) >= distance+16 {
				return cmd, false
			}
		}
	}
	return p.supportedMeleeRetreat(s, cmd, *nearest, 260, "bunk1_west_melee_retreat")
}

func (p *Planner) bunk1WestLedgeStep(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || !p.campaignActive(s) || p.campaignDestination != "ware1" ||
		p.World.Goal != "reach_level_exit" || p.jump != nil || p.elevator != nil || !s.OnGround || s.Health <= 0 ||
		!p.World.Geometry.MovementComplete() || x < -1952 || x > -1925 || y < 1500 || y > 1598 ||
		math.Abs(z-32.125) > 2 || len(p.World.Route) == 0 {
		return cmd, false
	}
	w := p.World.Route[0]
	if w.Kind != 2 || w.ToArea != 1774 || w.Position[1] < y+4 {
		return cmd, false
	}
	// The normal probe can reach past the narrow ledge into the drop.
	// Take a supported short step along the ledge before turning west.
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, w.Position, "bunk1_west_ledge_step", 130)
}

func (p *Planner) supportedMeleeRetreat(s quake.Snapshot, cmd quake.UserCmd, threat quake.Object, speed float64, source string) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	distance := quake.Horizontal(s.Self, threat.Origin)
	away := math.Atan2(y-threat.Origin[1], x-threat.Origin[0])
	movers := p.campaignDoorMovers(s)
	bestGain := 14.0
	var best quake.Vec3
	for _, offset := range []float64{0, math.Pi / 6, -math.Pi / 6, math.Pi / 3, -math.Pi / 3, math.Pi / 2, -math.Pi / 2} {
		dx, dy := math.Cos(away+offset), math.Sin(away+offset)
		velocity := quake.Vec3{dx * speed, dy * speed, -80}
		at := s.Self
		for i := 0; i < 3; i++ {
			next, clear := p.bunk1SupportedRouteStep(at, velocity, movers, s.CollisionBodies)
			if !clear || quake.Horizontal(at, next) < 6 {
				break
			}
			at = next
		}
		gain := quake.Horizontal(at, threat.Origin) - distance
		if gain > bestGain && bunk1MoveMaintainsEnemyDistance(s, at) {
			bestGain = gain
			best = quake.Vec3{x + dx*78, y + dy*78, z}
		}
	}
	if bestGain <= 14 {
		return cmd, false
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, best, source, speed)
}

// A narrow pocket on the north ramp has no route toward the exit. One
// supported step reconnects it to the neighboring area on the same ramp.
func (p *Planner) bunk1NorthRouteRejoin(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if !bunk1CombatFirstTrial(s) || os.Getenv("Q2_BUNK1_NORTH_ROUTE_REJOIN") != "1" ||
		p.campaignDestination != "ware1" || p.World.Navigation != "unreachable" || p.World.Goal != "reach_level_exit" ||
		p.Nav == nil || p.World.Geometry == nil || p.jump != nil || p.elevator != nil || !s.OnGround || s.Health <= 0 {
		return cmd, false
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if x < -981 || x > -955 || y < 1020 || y > 1041 || z < -39 || z > -26 {
		return cmd, false
	}
	at, clear := p.cornerGroundStep(s, s.Self, quake.Vec3{x, y + 12, z})
	if !clear || !bunk1MoveMaintainsEnemyDistance(s, at) {
		return cmd, false
	}
	if _, reachable := p.campaignDependencyNavigator(s).Route(at, p.goalPoint); !reachable {
		return cmd, false
	}
	move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, at, "bunk1_north_route_rejoin", 120)
	if ok {
		p.routeKnown = false
	}
	return move, ok
}

// On the outer edge of the ramp, the westbound AAS waypoint sends the
// player diagonally down the slope. Rejoin the center of the upper ramp first.
func (p *Planner) bunk1NorthRampRejoin(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	route := p.World.Route
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || s.Teammate != nil || p.campaignDestination != "ware1" ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 ||
		p.Nav == nil || !p.World.Geometry.MovementComplete() || p.jump != nil || p.elevator != nil || p.campaignDependency != nil ||
		x < -815 || x > -725 || y < 980 || y > 1045 || z < -16 || z > 8 ||
		len(route) == 0 || route[0].Kind != 2 || (route[0].ToArea != 2305 && route[0].ToArea != 2306) ||
		route[0].Position[1] >= 1020 {
		return cmd, false
	}
	landing := quake.Vec3{-808, 1054, -7}
	if _, ok := p.campaignDependencyNavigator(s).Route(landing, p.goalPoint); !ok {
		return cmd, false
	}
	decision := p.World.Command
	move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, landing, "bunk1_north_ramp_rejoin", 140)
	if !ok || !p.ware1GroundMoveClear(s, move, p.campaignDoorMovers(s)) {
		p.World.Command = decision
		return cmd, false
	}
	p.routeKnown = false
	return move, true
}

// Walk the supported north side of the live explosive crate. The authored
// route through this corridor only considers the static floor.
func (p *Planner) bunk1WestCrateBypass(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	g, route := p.World.Geometry, p.World.Route
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || s.Teammate != nil || p.campaignDestination != "ware1" ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 || !g.MovementComplete() ||
		p.jump != nil || p.elevator != nil || len(route) == 0 || route[0].Kind != 2 || route[0].ToArea != 2340 ||
		math.Abs(s.Self[2]+39.875) > 2 || !keepAim && campaignConfirmedThreat(s) {
		return cmd, false
	}
	const crateModel = 96
	bounds, ok := g.Model(crateModel)
	if !ok || s.Self[0] <= bounds.Min[0]-20 || s.Self[0] > bounds.Max[0]+30 ||
		s.Self[1] < bounds.Max[1]-16 || s.Self[1] > bounds.Max[1]+28 {
		return cmd, false
	}
	for _, mover := range s.Movers {
		if mover.Model != crateModel || !mover.SolidKnown || mover.Solid != 31 ||
			mover.Origin != (quake.Vec3{}) || mover.Angles != (quake.Vec3{}) {
			continue
		}
		target := quake.Vec3{bounds.Min[0] - 22, bounds.Max[1] + 24, s.Self[2]}
		if s.Self[1] < target[1]-1 {
			target[0] = s.Self[0]
		}
		dx, dy := target[0]-s.Self[0], target[1]-s.Self[1]
		if keepAim && !bunk1MoveMaintainsEnemyDistance(s, target) {
			return cmd, false
		}
		move := worldMove(cmd, s, dx, dy, min(100, math.Hypot(dx, dy)*10), keepAim)
		move.Up = 0
		probe := move
		probe.Msec = max(100, move.Msec)
		if !p.ware1GroundMoveClear(s, probe, p.campaignDoorMovers(s)) {
			return cmd, false
		}
		p.World.Command.MoveSource = "bunk1_west_crate_bypass"
		return move, true
	}
	return cmd, false
}

func (p *Planner) bunk1ForcefieldCombatApproach(s quake.Snapshot, cmd quake.UserCmd, fallingBack, deferObjective bool) (quake.UserCmd, bool) {
	if os.Getenv("Q2_BUNK1_FORCEFIELD_TRAVEL") != "1" || !bunk1ReturnEnabled() ||
		s.Map != "bunk1" || p.campaignDestination != "ware1" || p.World.Goal != "reach_level_exit" ||
		!s.OnGround || p.World.Geometry == nil || p.jump != nil || p.elevator != nil || p.button != nil ||
		p.bunk1ForcefieldCrossed || s.Self[0] < -1380 || s.Self[0] > -460 ||
		s.Self[1] < 390 || s.Self[1] > 1115 || s.Self[2] < -48 || s.Self[2] > 36 {
		return cmd, false
	}
	if s.Self[1] < 500 && (s.Self[0] < -1135 || s.Self[0] > -900) {
		return cmd, false
	}
	if d := p.campaignDependency; d != nil && d.DoorModel != 93 && d.DoorModel != 139 {
		return cmd, false
	}
	if move, ok := p.bunk1WallCorridorMove(s, cmd); ok {
		return move, true
	}
	if d := p.campaignDependency; !deferObjective && d != nil && d.DoorModel == 139 && !d.ButtonMoved &&
		math.Abs(d.Goal[2]-s.Self[2]) <= 4 {
		distance := quake.Horizontal(s.Self, d.Goal)
		if distance > 8 && distance <= 64 {
			// The panel's firing stance and the bot can share one AAS area.
			return p.bunk1SupportedCombatMove(s, cmd, d.Goal, "bunk1_forcefield_panel_approach")
		}
	}
	if len(p.World.Route) == 0 {
		return cmd, false
	}
	reason := p.World.Command.MoveLimitReason
	needsDirection := fallingBack || reason == "static_hull_blocked" || reason == "no_ground_support" ||
		reason == "unsupported_motion_guard"
	if d := p.campaignDependency; d != nil && d.DoorModel == 93 && !d.ButtonMoved &&
		s.Self[0] >= -1035 && s.Self[0] <= -915 && s.Self[1] >= 395 && s.Self[1] <= 465 {
		needsDirection = true
	}
	if !needsDirection {
		for _, enemy := range s.Enemies {
			if enemy.Class == "monster_berserk" && enemy.ClearShot != nil && *enemy.ClearShot &&
				enemy.Origin[1] < s.Self[1] && quake.Distance(s.Self, enemy.Origin) <= 235 {
				needsDirection = true
				break
			}
		}
	}
	w := p.World.Route[0]
	if w.Kind == 2 && p.campaignDependency == nil {
		dx, dy := w.Position[0]-s.Self[0], w.Position[1]-s.Self[1]
		if p.bunk1ExplosiveBlock(s, dx, dy) != 0 {
			p.discoverCampaignDependency(s, dx, dy)
			if p.campaignDependency != nil {
				cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
				p.World.Command.MoveSource = "bunk1_forcefield_wait_for_route"
				return cmd, true
			}
		}
	}
	if deferObjective && !fallingBack || !needsDirection || w.Kind != 2 || math.Abs(w.Position[2]-s.Self[2]) > 64 ||
		!bunk1MoveMaintainsEnemyDistance(s, w.Position) {
		return cmd, false
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, w.Position, "bunk1_forcefield_combat_approach", 230)
}

// The north ramp has a shallow descending BSP plane that the ordinary
// look-ahead can miss. Verify each step with the standing hull and floor.
func (p *Planner) bunk1NorthRampStep(s quake.Snapshot, cmd quake.UserCmd, target quake.Vec3) (quake.UserCmd, bool) {
	if os.Getenv("Q2_BUNK1_NORTH_RAMP_STEP") != "1" || !bunk1ReturnEnabled() ||
		s.Map != "bunk1" || s.Teammate != nil || p.campaignDestination != "ware1" ||
		(p.World.Goal != "reach_level_exit" && p.World.Goal != "recover_health") ||
		p.World.Geometry == nil || !s.OnGround || s.Ducked || p.campaignDependency != nil ||
		p.jump != nil || p.elevator != nil || p.button != nil ||
		s.Self[0] < -950 || s.Self[0] > -790 || s.Self[1] < 1037 || s.Self[1] > 1066 ||
		s.Self[2] < -35 || s.Self[2] > 7 ||
		target[0] > s.Self[0]-18 || target[0] < -1120 || target[1] < 1035 || target[1] > 1070 ||
		len(p.World.Route) == 0 || p.World.Route[0].Kind != 2 {
		return cmd, false
	}
	decision := p.World.Command
	move, _ := p.bunk1SupportedRouteMoveAtSpeed(s, cmd, target, "bunk1_north_ramp_step", false, 150)
	if move.Forward == 0 && move.Side == 0 {
		p.World.Command = decision
		return cmd, false
	}
	return move, true
}

func (p *Planner) bunk1WestStairStep(s quake.Snapshot, cmd quake.UserCmd, target quake.Vec3) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "bunk1" || s.Teammate != nil || p.campaignDestination != "ware1" ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Ducked || p.campaignDependency != nil ||
		p.jump != nil || p.elevator != nil || p.button != nil ||
		x < -1008 || x > -912 || y < 395 || y > 510 || z < -25 || z > 25 ||
		target[1] < y+8 || math.Abs(target[0]-x) > 24 ||
		len(p.World.Route) == 0 || p.World.Route[0].Kind != 2 {
		return cmd, false
	}
	// A full look-ahead skips a stair tread and reads the drop as
	// unsupported. Check one grounded step down the stairs instead.
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, quake.Vec3{x, y + 18, z}, "bunk1_west_stair_step", 120)
}

func (p *Planner) planBunk1WestCorridorRise(s quake.Snapshot) bool {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "bunk1" || p.campaignDestination != "ware1" || p.World.Goal != "reach_level_exit" ||
		!s.OnGround || s.Ducked || s.Health <= 0 || p.jump != nil || p.elevator != nil || p.button != nil ||
		x < -1132 || x > -1118 || y < 1690 || y > 1703 || math.Abs(z+7.875) > 2 ||
		math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1]) > 25 ||
		len(p.World.Route) == 0 || p.World.Route[0].ToArea != 1712 {
		return false
	}
	// The AAS walking continuation skips a 32-unit riser. There is
	// room to clear it vertically, then move west into the corridor.
	return p.planVerticalRiserJump(s, quake.Vec3{-1150, 1696, 24.125})
}

// On the east side of the still-closed field, the wall-button route turns
// south through the lower corridor. This move creates distance from threats
// while keeping the combat policy's aim and fire.
func (p *Planner) bunk1WallCorridorMove(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if os.Getenv("Q2_BUNK1_WALL_CORRIDOR") != "1" || p.bunk1ExplosiveCleared || p.campaignDependency != nil {
		return cmd, false
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if x < -1140 || x > -924 || y < 865 || y > 1066 || z < -44 || z > -26 {
		return cmd, false
	}
	for _, field := range s.Movers {
		if field.Model != 139 || !field.SolidKnown || field.Solid == 0 {
			continue
		}
		target := quake.Vec3{-1072, 842, -39.875}
		if bunk1MoveMaintainsEnemyDistance(s, target) {
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "bunk1_wall_corridor", 195)
		}
		break
	}
	return cmd, false
}

// Fall back up the north ramp when multiple monsters pin U1 in the corridor.
// The combat policy keeps control of aim and fire throughout the retreat.
func (p *Planner) bunk1NorthCorridorRetreat(s quake.Snapshot, cmd quake.UserCmd, fallingBack bool) (quake.UserCmd, bool) {
	if !bunk1CombatFirstTrial(s) || os.Getenv("Q2_BUNK1_NORTH_CORRIDOR_RETREAT") != "1" ||
		p.campaignDestination != "ware1" || p.World.Geometry == nil || p.bunk1ExplosiveCleared ||
		p.jump != nil || p.elevator != nil || p.campaignDependency != nil || !s.OnGround || s.Health <= 0 {
		return cmd, false
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if x < -1175 || x > -875 || y < 980 || y > 1076 || z < -44 || z > 1 {
		return cmd, false
	}
	cover := quake.Vec3{-842, 1054, -11.25}
	target := cover
	if y < 1045 {
		target[0] = min(x+16, -1008)
	}
	dx, dy := target[0]-x, target[1]-y
	distance := math.Hypot(dx, dy)
	if distance < 1 {
		return cmd, false
	}
	step := quake.Vec3{x + dx*min(24, distance)/distance, y + dy*min(24, distance)/distance, z}
	coverEye := cover
	coverEye[2] += 22
	threats, closeThreats := 0, 0
	radius := campaignCombatRadius(s)
	for _, enemy := range s.Enemies {
		if enemy.ClearShot == nil || !*enemy.ClearShot {
			continue
		}
		distance := quake.Distance(s.Self, enemy.Origin)
		if distance < radius {
			threats++
		}
		if distance < 300 {
			closeThreats++
		}
		// The ramp hides the lower floor from the landing. Approaching a
		// distant enemy down there is acceptable only if the wall masks it.
		if distance <= 450 && quake.Distance(step, enemy.Origin) < distance-4 &&
			(distance < 260 || p.World.Geometry.ClearShot(coverEye, enemy.Origin)) {
			return cmd, false
		}
	}
	if threats < 2 || (!fallingBack && closeThreats < 2) {
		return cmd, false
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "bunk1_north_corridor_retreat", 240)
}

// Keep moving along the supported ramp while the pursuer is still outside
// melee range. The lower floor beside the ramp can trap combat strafing.
func (p *Planner) bunk1NorthRampKite(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if !bunk1CombatFirstTrial(s) || os.Getenv("Q2_BUNK1_NORTH_RAMP_KITE") != "1" ||
		p.campaignDestination != "ware1" || p.World.Geometry == nil || p.bunk1ExplosiveCleared ||
		p.jump != nil || p.elevator != nil || p.campaignDependency != nil || !s.OnGround || s.Health <= 0 {
		return cmd, false
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if x < -970 || x > -565 || y < 1041 || y > 1073 || z < -33 || z > 32 {
		return cmd, false
	}
	var pursuer *quake.Object
	nearest := 290.0
	for i := range s.Enemies {
		enemy := &s.Enemies[i]
		if enemy.Class == "monster_berserk" && enemy.ClearShot != nil && *enemy.ClearShot &&
			math.Abs(enemy.Origin[2]-z) <= 48 {
			if distance := quake.Distance(s.Self, enemy.Origin); distance < nearest {
				nearest, pursuer = distance, enemy
			}
		}
	}
	if pursuer == nil {
		return cmd, false
	}
	target := quake.Vec3{-970, 1054, -30}
	if pursuer.Origin[0] < x {
		target = quake.Vec3{-565, 1054, 24.125}
	}
	if quake.Horizontal(s.Self, target) < 12 || !bunk1MoveMaintainsEnemyDistance(s, target) {
		return cmd, false
	}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "bunk1_north_ramp_kite", 290)
}

// AAS routes can lead to kits through a still-solid campaign lock. Keep these
// kits eligible again as soon as the observed obstruction is removed.
func (p *Planner) bunk1HealthRouteAllowed(s quake.Snapshot, goal quake.Vec3) bool {
	if s.Teammate == nil && goal == (quake.Vec3{-232, 216, -103.75}) && p.onBunk1BridgeDeck(s) {
		// The pit kit sends the bot back to the unverified health
		// ledge and through the same lift loop. Finish the open bridge.
		return false
	}
	if s.Map == "bunk1" && s.Teammate == nil && p.campaignDestination == "ware1" &&
		p.bunk1LavaBridgeCrossed && p.bunk1PoolButtonPressed && !p.bunk1PoolLiftLanded &&
		s.Self[0] >= -225 && s.Self[0] <= 200 && s.Self[1] >= 508 && s.Self[1] <= 1080 &&
		math.Abs(s.Self[2]-88.125) <= 4 && goal[2]-s.Self[2] >= 64 {
		// The upper kits draw the player away from the pool lift's dock.
		// They become eligible once the lift supplies the upper route.
		return false
	}
	if s.Map == "bunk1" && s.Teammate == nil && p.campaignDestination == "ware1" &&
		p.bunk1DescentLanded && !p.bunk1PoolButtonPressed && p.Nav != nil &&
		bunk1EastBridgeDeck(s.Self) && goal[2] < s.Self[2]-48 {
		nav := p.campaignDependencyNavigator(s)
		deckRoute, deckOK := nav.Route(s.Self, bunk1PoolButtonStand)
		kitRoute, kitOK := nav.Route(goal, bunk1PoolButtonStand)
		if deckOK && (!kitOK || routeLength(goal, kitRoute, bunk1PoolButtonStand) >
			routeLength(s.Self, deckRoute, bunk1PoolButtonStand)+800) {
			// The ten-point kit below the bridge can send the bot through
			// a second drop and a much longer lift route back to the pool.
			return false
		}
	}
	if bunk1ReturnEnabled() && s.Map == "bunk1" && s.Teammate == nil && p.campaignDestination == "ware1" &&
		p.Nav != nil && bunk1UnderGalleryPosition(s) && goal[2]-s.Self[2] >= 48 {
		// Overhead kits appear nearby in XY, but the lower corridor can
		// only reach them by looping through the upper gallery.
		route, ok := p.Nav.Route(s.Self, goal)
		if !ok || routeLength(s.Self, route, goal) > 900 {
			return false
		}
	}
	if os.Getenv("Q2_BUNK1_HEALTH_ROUTE_LOCKS") != "1" || !bunk1ReturnEnabled() ||
		s.Map != "bunk1" || s.Teammate != nil || p.campaignDestination != "ware1" ||
		p.Nav == nil || p.World.Geometry == nil || !p.World.Geometry.HasCollision() ||
		s.Self[0] < -1480 || s.Self[0] > -700 || s.Self[1] < 355 || s.Self[1] > 1115 {
		return true
	}
	var locks []quake.Mover
	for _, mover := range s.Movers {
		if (mover.Model == 93 || mover.Model == 139) && mover.SolidKnown && mover.Solid != 0 {
			locks = append(locks, mover)
		}
	}
	if len(locks) == 0 {
		return true
	}
	route, ok := p.Nav.Route(s.Self, goal)
	if !ok {
		// During a brief airborne transition AAS can have no start area.
		// The direct pickup fallback must still respect the live locks.
		route = nil
	}
	from := s.Self
	for _, step := range route {
		for _, mover := range locks {
			if !p.World.Geometry.MoverHullClear(mover, from, step.Position) {
				return false
			}
		}
		from = step.Position
	}
	for _, mover := range locks {
		if !p.World.Geometry.MoverHullClear(mover, from, goal) {
			return false
		}
	}
	return true
}

func (p *Planner) bunk1ForcefieldDependency(s quake.Snapshot) *CampaignDependency {
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || p.campaignDestination != "ware1" ||
		!p.bunk1ExplosiveCleared || p.bunk1ForcefieldCleared || !s.OnGround || p.Nav == nil ||
		p.World.Geometry == nil || s.Frame < p.campaignDependencyRetry {
		return nil
	}
	stand := quake.Vec3{-1342, 1092, 24.125}
	if quake.Horizontal(s.Self, stand) > 280 || math.Abs(s.Self[2]-stand[2]) > 12 {
		return nil
	}
	g := p.World.Geometry
	var field, button quake.MapEntity
	for _, e := range g.Entities {
		switch {
		case e.Model == 139 && e.Class == "func_wall" && e.TargetName == "t21":
			field = e
		case e.Model == 149 && e.Class == "func_button" && e.Health > 0 && e.Wait < 0:
			button = e
		}
	}
	if field.Model == 0 || button.Model == 0 || field.TargetName != button.Target {
		return nil
	}
	var pressed bool
	for _, live := range s.Movers {
		if live.Model == field.Model && (!live.SolidKnown || live.Solid != 0) {
			return &CampaignDependency{State: "approach_activation", DoorModel: field.Model,
				Activation: quake.Activation{Trigger: button, Chain: []quake.MapEntity{button, field}},
				Goal:       stand, ProbeFrom: s.Self, ProbeTo: stand, initial: live.Origin, started: s.Frame}
		}
		if live.Model == button.Model && live.Origin[1]-button.Origin[1] >= 10 {
			pressed = true
		}
	}
	// This one-shot panel fires t21 at the end of its ten-unit stroke.
	// It can already be there when the previous wall objective finishes.
	if pressed {
		p.bunk1ForcefieldCleared = true
		p.routeKnown = false
	}
	return nil
}

func (p *Planner) bunk1ForcefieldButton(s quake.Snapshot) *buttonTask {
	d := p.campaignDependency
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || p.World.Goal != "reach_level_exit" ||
		!s.OnGround || s.Frame < p.buttonCooldown || d == nil || d.DoorModel != 139 || d.ButtonMoved ||
		quake.Horizontal(s.Self, d.Goal) > 10 || math.Abs(s.Self[2]-d.Goal[2]) > 4 {
		return nil
	}
	for _, live := range s.Movers {
		if live.Model == d.Activation.Trigger.Model && live.Origin == d.Activation.Trigger.Origin {
			return &buttonTask{action: "shoot", campaign: true, buttonModel: live.Model, doorModel: d.DoorModel,
				buttonInitial: live.Origin, initial: d.initial, chain: d.Activation.Chain,
				stand: d.Goal, phase: "shoot", aimSince: s.Frame, started: s.Frame}
		}
	}
	return nil
}

func (p *Planner) bunk1ForcefieldCombatShot(s quake.Snapshot, prev, cmd quake.UserCmd) (quake.UserCmd, bool) {
	// Quiet travel may already have run buttonShotCommand for this frame.
	// Calling it again would consume the shot budget and erase the attack.
	if p.World.Command.AimSource == "button" {
		return cmd, false
	}
	d := p.campaignDependency
	if os.Getenv("Q2_BUNK1_FORCEFIELD_JUMP") != "1" || s.Map != "bunk1" || s.Health <= 15 ||
		d == nil || d.DoorModel != 139 || d.ButtonMoved || !s.OnGround ||
		quake.Horizontal(s.Self, d.Goal) > 10 || math.Abs(s.Self[2]-d.Goal[2]) > 4 {
		return cmd, false
	}
	if p.button == nil {
		p.button = p.bunk1ForcefieldButton(s)
	}
	if p.button == nil || p.button.doorModel != 139 || p.button.buttonModel != 149 {
		return cmd, false
	}
	p.applyButtonTask(s)
	return p.buttonShotCommand(s, prev, cmd)
}

func (p *Planner) bunk1ForcefieldApproach(s quake.Snapshot) ([]quake.Waypoint, bool) {
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || p.campaignDestination != "ware1" ||
		!p.bunk1ForcefieldCleared || p.bunk1ForcefieldCrossed || p.bunk1CrateLaneReached || p.bunk1CrateRoomReached || p.campaignDependency != nil ||
		p.Nav == nil || math.Abs(s.Self[2]-24.125) > 4 {
		return nil, false
	}
	return p.Nav.Route(s.Self, quake.Vec3{-1210, 1008, 24.125})
}

func (p *Planner) bunk1ForcefieldCross(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || !p.bunk1ForcefieldCleared || p.bunk1ForcefieldCrossed ||
		p.World.Goal != "reach_level_exit" || p.campaignDependency != nil || p.jump != nil ||
		s.Self[0] < -1240 || s.Self[0] > -1064 || s.Self[1] < 975 || s.Self[1] > 1037 ||
		s.Self[2] < -44 || s.Self[2] > 28 {
		return cmd, false
	}
	if s.OnGround && s.Self[0] >= -1084 && s.Self[2] <= -35 {
		p.bunk1ForcefieldCrossed = true
		p.routeKnown = false
		p.World.Command = CommandDecision{MoveSource: "none", AimSource: "none", LimitReason: "bunk1_forcefield_crossed"}
		return cmd, true
	}
	return p.bunk1SupportedRouteMove(s, cmd, quake.Vec3{-1080, 1008, -39.875}, "bunk1_forcefield_cross")
}

// Move off the ramp into the first corridor before handing movement back.
// The combat policy can still track and fire while this short move runs.
func (p *Planner) bunk1ForcefieldEgress(s quake.Snapshot, cmd quake.UserCmd, fighting bool) (quake.UserCmd, bool) {
	if os.Getenv("Q2_BUNK1_FORCEFIELD_EGRESS") != "1" || !bunk1ReturnEnabled() ||
		s.Map != "bunk1" || p.campaignDestination != "ware1" || !p.bunk1ForcefieldCleared ||
		p.bunk1ForcefieldEgressed || p.campaignDependency != nil || p.World.Goal != "reach_level_exit" ||
		p.World.Geometry == nil || p.jump != nil || !s.OnGround {
		return cmd, false
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	descended := x >= -1084 && x <= -1036 && math.Abs(z+39.875) <= 4
	if descended && y >= 820 && y <= 865 {
		p.bunk1ForcefieldCrossed = true
		p.bunk1ForcefieldEgressed = true
		p.routeKnown = false
		p.World.Command.MoveLimitReason = "bunk1_forcefield_egress_complete"
		return cmd, true
	}
	if descended && y > 865 && y <= 1056 {
		if !p.bunk1ForcefieldCrossed {
			p.bunk1ForcefieldCrossed = true
			p.routeKnown = false
		}
		return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, quake.Vec3{-1072, 842, -39.875}, "bunk1_forcefield_egress", 195)
	}
	if x >= -1240 && x < -1084 && y >= 975 && y <= 1037 && z >= -44 && z <= 28 && (!fighting || x >= -1190) {
		return p.bunk1SupportedCombatMove(s, cmd, quake.Vec3{-1080, 1008, -39.875}, "bunk1_forcefield_ramp")
	}
	return cmd, false
}

var (
	bunk1CrateLiftButtonStand = quake.Vec3{-1560, 1824, -103.875}
	bunk1DescentButtonStand   = quake.Vec3{-2216, 1824, 296.125}
	bunk1DescentLip           = quake.Vec3{-2312, 1920, 296.125}
	bunk1DescentPlatform      = quake.Vec3{-2368, 1920, 296.125}
	bunk1LavaBridgeEntry      = quake.Vec3{-2072, 2304, 24.125}
	bunk1LavaBridgeExit       = quake.Vec3{-1448, 2304, 88.125}
	bunk1PoolButtonStand      = quake.Vec3{-1320, 1280, 88.125}
)

// Reserve stopping distance on the upper lane into the crate room. Falling
// into the trench drops the bot onto a floor with no AAS route back.
func (p *Planner) bunk1CrateLaneBrake(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "bunk1" || p.campaignDestination != "ware1" || s.Teammate != nil ||
		p.World.Goal != "reach_level_exit" || !s.OnGround || s.Health <= 0 ||
		p.jump != nil || p.elevator != nil || !p.World.Geometry.MovementComplete() ||
		x < -1950 || x > -1875 || y < 1040 || y >= 1504 || z < 22 || z > 34 {
		return cmd
	}
	if route := p.World.Route; len(route) > 0 && route[0].Kind == 2 &&
		route[0].ToArea == 1774 && route[0].Position[1] > y {
		// The northbound reach follows the rim of a dead-end trench.
		// Keep aim and fire while using the supported interior of the lane.
		target := quake.Vec3{math.Max(x, -1932), 1200, z}
		if y >= 1180 {
			target = quake.Vec3{-1932, 1512, z}
		}
		if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "bunk1_crate_lane_advance", 160); ok {
			return p.checkedCombatLedgeMove(s, move, true, "bunk1_crate_lane_brake")
		}
	}
	if y > 1180 || cmd.Up > 0 {
		return cmd
	}
	return p.checkedCombatLedgeMove(s, cmd, true, "bunk1_crate_lane_brake")
}

// A respawn loses the bot's position and temporary lift access. Permanent
// changes such as the opened pool gate belong to the level.
func (p *Planner) resetBunk1Ware1Traversal() {
	p.bunk1ForcefieldCrossed = false
	p.bunk1ForcefieldEgressed = false
	p.bunk1CrateLaneReached = false
	p.bunk1CrateRoomReached = false
	p.bunk1CrateLiftOpened = false
	p.bunk1DescentDoorOpened = false
	p.bunk1DescentLanded = false
	p.bunk1LavaBridgeCrossed = false
	p.bunk1PoolSubmergedAt = 0
	p.bunk1PoolLiftLanded = false
}

func (p *Planner) bunk1PoolGateReady() bool {
	return p.bunk1LavaBridgeCrossed && p.bunk1PoolButtonPressed
}

func (p *Planner) bunk1RejoinCrateLane(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || p.campaignDestination != "ware1" ||
		p.World.Geometry == nil || p.World.Goal != "reach_level_exit" ||
		p.campaignDependency != nil || p.elevator != nil || p.jump != nil || !s.OnGround || s.Health <= 0 {
		return cmd, false
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if x >= -995 && x <= -845 && y >= 1024 && y <= 1041 && z >= -40 && z <= -14 &&
		p.goalPoint == (quake.Vec3{-2184, 1536, 24.125}) {
		for _, mover := range s.Movers {
			if mover.Model == 78 && mover.SolidKnown && mover.Solid == 31 {
				// The tilted brush is continuous footing. Follow its slope
				// west when the route mistakes it for a drop to the floor below.
				target := quake.Vec3{-1008, y, z}
				return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "bunk1_crate_lane_ramp", 120)
			}
		}
	}
	if p.World.Navigation != "unreachable" {
		return cmd, false
	}
	if p.Nav != nil && x >= -1720 && x <= -1660 && y >= 1432 && y <= 1500 && math.Abs(z-24.125) <= 2 {
		// The AAS area above the hatch can be disconnected by the live
		// mover. West of its footprint the yard has continuous support.
		rejoin := quake.Vec3{-1760, y, 24.125}
		if _, ok := p.campaignDependencyNavigator(s).Route(rejoin, p.goalPoint); ok {
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, rejoin, "bunk1_west_crate_lane_rejoin", 135)
		}
		return cmd, false
	}
	if x < -2160 || x > -2110 || y < 1039 || y > 1145 || math.Abs(z+103.875) > 2 {
		return cmd, false
	}
	rejoin := quake.Vec3{-2152, 1174, -103.875}
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, rejoin, "bunk1_lower_crate_lane_rejoin", 135)
}

func (p *Planner) planBunk1CrateDeckRejoin(s quake.Snapshot) {
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || p.campaignDestination != "ware1" ||
		p.World.Goal != "reach_level_exit" || p.goalPoint != bunk1DescentButtonStand ||
		!s.OnGround || s.Health <= 0 || p.jump != nil || p.Nav == nil ||
		s.Self[0] < -2230 || s.Self[0] > -1912 || s.Self[1] < 1728 || s.Self[1] > 1780 ||
		s.Self[2] < 320 || s.Self[2] > 346 || campaignConfirmedThreat(s) {
		return
	}
	if math.Abs(s.Self[0]+2064) > 24 || math.Abs(s.Self[1]-1758) > 12 || math.Abs(s.Self[2]-330.25) > 3 {
		// Different points on the sloping cover share the gallery's AAS
		// area. Find a supported landing from the actual resting height.
		p.planSupportedWalkOff(s, bunk1DescentButtonStand)
		return
	}
	// A combat strafe can land on the sloped crate above the gallery.
	// The open north edge has a short drop onto the route to the switch.
	landing := quake.Vec3{-2104, 1800, 296.125}
	if area := p.Nav.ExactAreaFor(landing); area > 0 {
		p.planWalkOffRoute([]quake.Waypoint{
			{Position: s.Self, Kind: 7, ToArea: area},
			{Position: landing, Kind: 7, ToArea: area},
		})
	}
}

// A route after respawn can reach the west lane without passing the
// forcefield controller. At the bend an exit search otherwise turns
// south again every time it refreshes. Use the local walk to the crate
// room without claiming a switch or forcefield was actually traversed.
func (p *Planner) bunk1AtCrateLane(s quake.Snapshot) bool {
	if !p.Campaign || p.Nav == nil || !s.OnGround || s.Health <= 0 || s.Teammate != nil ||
		p.World.Goal != "reach_level_exit" || s.Self[0] < -2186 || s.Self[0] > -1874 ||
		s.Self[1] < 1096 || s.Self[1] > 1616 || math.Abs(s.Self[2]-32.125) > 1 ||
		!p.World.Geometry.MovementComplete() || !p.staticCampaignFloor(s.Self, s.Ducked) {
		return false
	}
	route, ok := p.campaignDependencyNavigator(s).Route(s.Self, bunk1CrateLaneEnd)
	if !ok || len(route) == 0 || len(route) > 12 {
		return false
	}
	for _, step := range route {
		if step.Kind != 2 || step.Model != 0 || step.Jump || step.Position[1] < s.Self[1]-64 {
			return false
		}
	}
	return true
}

var bunk1CrateLaneEnd = quake.Vec3{-2184, 1536, 24.125}

func (p *Planner) bunk1CrateRoomGoal(s quake.Snapshot) (quake.Vec3, bool) {
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || p.campaignDestination != "ware1" || p.campaignDependency != nil {
		return quake.Vec3{}, false
	}
	// A fall from the upper route can put us back on the crate lane
	// without a respawn. The pool gate stays open, but the platform,
	// descent and bridge are once again ahead of us.
	backOnLane := (p.bunk1CrateRoomReached && s.Self[1] < 1300) || p.bunk1DescentLanded || p.bunk1LavaBridgeCrossed || p.bunk1PoolLiftLanded
	if (backOnLane || !p.bunk1ForcefieldCrossed && !p.bunk1CrateLaneReached && !p.bunk1CrateRoomReached) && p.bunk1AtCrateLane(s) {
		if backOnLane {
			p.resetBunk1Ware1Traversal()
			p.elevator = nil
		}
		p.bunk1CrateLaneReached = true
		p.routeKnown = false
	}
	if (p.bunk1ForcefieldCrossed || p.bunk1CrateLaneReached) && s.OnGround && s.Self[0] < -2100 && s.Self[1] > 1300 && s.Self[1] < 1660 &&
		(s.Self[2] < -100 || math.Abs(s.Self[2]-24.125) <= 8) {
		p.bunk1CrateRoomReached = true
	}
	lowerFloor := p.Nav != nil && s.Self[0] < -1880 && s.Self[1] > 1100 && s.Self[2] < -70
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	// A fall from the pool approach returns us to the trench, behind
	// the descent and bridge. The pool button stays pressed, but the
	// route must go through the crate room again.
	if p.Nav != nil && p.World.Goal == "reach_level_exit" && s.OnGround && s.Health > 0 &&
		x >= -2080 && x <= -1728 && y >= 1100 && y < 1328 && math.Abs(z+103.875) <= 2 &&
		p.World.Geometry.MovementComplete() && p.staticCampaignFloor(s.Self, s.Ducked) {
		entry := quake.Vec3{-2144, 1430, -103.875}
		if _, ok := p.campaignDependencyNavigator(s).Route(s.Self, entry); ok {
			if p.bunk1DescentLanded || p.bunk1LavaBridgeCrossed || p.bunk1PoolLiftLanded ||
				p.bunk1DescentDoorOpened || p.bunk1CrateLiftOpened || p.bunk1CrateRoomReached {
				p.resetBunk1Ware1Traversal()
				p.elevator = nil
				p.routeKnown = false
			}
			return entry, true
		}
	}
	if !p.bunk1PoolGateReady() && s.Health > 0 && x >= -650 && x <= 180 && y >= 508 && y <= 1490 && z >= -105 && z <= 92 {
		// After a respawn the map can retain its open pool gate while the
		// bot loses its traversal state. Recover it from the live brush.
		for _, gate := range s.Movers {
			if gate.Model == 107 && gate.SolidKnown && gate.Solid == 31 && gate.Origin == (quake.Vec3{0, -58, 0}) {
				p.bunk1DescentLanded, p.bunk1LavaBridgeCrossed, p.bunk1PoolButtonPressed = true, true, true
				p.routeKnown = false
				break
			}
		}
	}
	inRoom := lowerFloor && y >= 1328 && y <= 1850
	atLift := x >= -1900 && x <= -1502 && y >= 1780 && y <= 2036
	if !p.bunk1CrateRoomReached && p.Nav != nil && s.OnGround && (inRoom || atLift) && math.Abs(z+103.875) <= 2 {
		// The player is already inside the room on its lower floor.
		// A route to the lift confirms the room can be entered this way.
		_, p.bunk1CrateRoomReached = p.campaignDependencyNavigator(s).Route(s.Self, bunk1CrateLiftButtonStand)
	}
	if (!p.bunk1DescentLanded || p.bunk1LavaBridgeCrossed) && p.Nav != nil && s.OnGround && s.Health > 0 &&
		x >= -2420 && x <= -2290 && y >= 1988 && y <= 2115 && math.Abs(z-24.125) <= 2 &&
		p.World.Geometry.MovementComplete() {
		// Momentum can carry the bot off the descending platform before its
		// final stop. The fixed north floor already leads to the lava bridge.
		below := s.Self
		below[2] -= 4
		floor := p.World.Geometry.TracePlayer(s.Self, below, s.Ducked)
		if floor.Valid && !floor.StartSolid && floor.Fraction < 1 && floor.Normal[2] >= .7 {
			if _, reachable := p.campaignDependencyNavigator(s).Route(s.Self, bunk1LavaBridgeEntry); reachable {
				p.bunk1DescentLanded = true
				p.bunk1LavaBridgeCrossed = false
				p.bunk1PoolLiftLanded = false
				p.routeKnown = false
			}
		}
	}
	if p.bunk1DescentLanded && !p.bunk1LavaBridgeCrossed && s.OnGround && s.Health > 0 &&
		x >= -1460 && bunk1EastBridgeDeck(s.Self) && p.World.Geometry.MovementComplete() {
		// The next usable observation can already be beyond the bridge
		// controller's arrival window. Confirm the fixed east deck here.
		below := s.Self
		below[2] -= 4
		floor := p.World.Geometry.TracePlayerWithEntities(s.Self, below, s.Ducked, nil, nil)
		if floor.Valid && !floor.StartSolid && floor.Fraction < 1 && floor.Normal[2] >= .7 {
			p.bunk1LavaBridgeCrossed = true
			p.routeKnown = false
		}
	}
	if p.World.Goal != "reach_level_exit" {
		return quake.Vec3{}, false
	}
	if p.bunk1LavaBridgeCrossed {
		if p.bunk1PoolLiftLanded {
			x, y, z := s.Self[0], s.Self[1], s.Self[2]
			// Combat can take the bot back to the lower floor after a
			// successful ascent. Allow the same lift to be called again.
			if !s.OnGround || x < -160 || x > 190 || y < 516 || y > 860 || math.Abs(z-88.125) > 4 {
				return quake.Vec3{}, false
			}
			p.bunk1PoolLiftLanded = false
			p.routeKnown = false
		}
		if p.bunk1PoolButtonPressed {
			return bunk1PoolLiftStand, true
		}
		return bunk1PoolButtonStand, true
	}
	if p.bunk1DescentLanded {
		return bunk1LavaBridgeEntry, true
	}
	if p.bunk1DescentDoorOpened && s.OnGround && x >= -2290 && x <= -1480 &&
		y >= 1720 && y <= 2060 && math.Abs(z-296.125) <= 2 && bunk1DoorPairClosed(s, 66) {
		p.bunk1DescentDoorOpened = false
		p.routeKnown = false
	}
	if (p.bunk1CrateLiftOpened || p.bunk1DescentDoorOpened) && p.bunk1CrateLiftNeedsReopen(s) {
		// A fall from the gallery can strand the player outside the lower
		// lift doors after the descent door above has already been opened.
		if p.elevator != nil {
			p.elevator = nil
			p.routeKnown = false
		}
		return bunk1CrateLiftButtonStand, true
	}
	if p.bunk1DescentDoorOpened {
		return bunk1DescentLip, true
	}
	if p.bunk1CrateLiftOpened {
		return bunk1DescentButtonStand, true
	}
	if p.bunk1CrateRoomReached {
		return bunk1CrateLiftButtonStand, true
	}
	// The lower floor reached from the trench also leads into the crate
	// room. Use its entrance when the bot can reach it from below.
	// A sidestep in combat can leave us on the trench lip, before
	// the drop to the same lower-floor entrance. Area 2760 continues
	// under a low overhang, so check the observed hull there too.
	trenchLip := p.Nav != nil && s.OnGround && s.Health > 0 && x >= -1987 && (x <= -1943 || x <= -1920 && p.Nav.ExactAreaFor(s.Self) == 2760) &&
		y >= 1039 && y <= 1112 && math.Abs(z+39.875) <= 1 && p.World.Geometry.MovementComplete() && p.staticCampaignFloor(s.Self, s.Ducked)
	if lowerFloor || trenchLip {
		floorEntrance := quake.Vec3{-2144, 1430, -103.875}
		if _, ok := p.campaignDependencyNavigator(s).Route(s.Self, floorEntrance); ok {
			return floorEntrance, true
		}
	}
	if !p.bunk1ForcefieldCrossed && !p.bunk1CrateLaneReached {
		return quake.Vec3{}, false
	}
	// The stock route past the blasted wall enters the crate room at floor
	// level. The ladder shortcut in the AAS ends underneath a locked hatch.
	return bunk1CrateLaneEnd, true
}

// The lower doors close on a timer while the bot can be diverted by combat
// or supplies. Revisit their button if the bot is still outside the lift.
func (p *Planner) bunk1CrateLiftNeedsReopen(s quake.Snapshot) bool {
	if math.Abs(s.Self[2]+103.875) > 2 ||
		s.Self[0] < -1900 || s.Self[0] > -1502 || s.Self[1] < 1780 || s.Self[1] > 2036 {
		return false
	}
	if ride := p.elevator; ride != nil && (ride.model != 62 ||
		(ride.stage != "approach" && ride.stage != "wait_bottom" && ride.stage != "board")) {
		return false
	}
	return bunk1DoorPairClosed(s, 63)
}

func bunk1DoorPairClosed(s quake.Snapshot, firstModel int) bool {
	left, right := false, false
	for _, mover := range s.Movers {
		if !mover.SolidKnown || mover.Solid != 31 || mover.Origin != (quake.Vec3{}) {
			continue
		}
		switch mover.Model {
		case firstModel:
			left = true
		case firstModel + 1:
			right = true
		}
	}
	return left && right
}

// Lower doors can close after the bot enters the lift recess. The button
// is then on the other side, while the platform is still reachable.
func (p *Planner) bunk1BoardCrateLiftFromRecess(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g := p.World.Geometry
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || p.campaignDestination != "ware1" ||
		!p.bunk1CrateRoomReached || p.bunk1DescentLanded || p.World.Goal != "reach_level_exit" ||
		p.jump != nil || !s.OnGround || s.Health <= 0 || !g.MovementComplete() ||
		s.Self[0] < -1473 || s.Self[0] > -1406 || math.Abs(s.Self[1]-1920) > 48 ||
		math.Abs(s.Self[2]+97.875) > 2 {
		return cmd, false
	}
	left, right, bottom := false, false, false
	for _, mover := range s.Movers {
		if !mover.SolidKnown || mover.Solid != 31 || mover.Angles != (quake.Vec3{}) {
			continue
		}
		switch mover.Model {
		case 62:
			bottom = mover.Origin == (quake.Vec3{0, 0, -394})
			if bottom && math.Abs(s.Self[1]-1920) > 28 {
				// The player's center is outside the car at the rim.
				// Check the contact of the actual hull, including its sides.
				to := s.Self
				to[2]--
				floor := g.TracePlayerWithEntities(s.Self, to, s.Ducked, []quake.Mover{mover}, nil)
				bottom = floor.Valid && !floor.StartSolid && floor.Fraction < 1 && floor.Normal[2] > .99
			}
		case 63:
			left = mover.Origin == (quake.Vec3{})
		case 64:
			right = mover.Origin == (quake.Vec3{})
		}
	}
	if !bottom || !left || !right {
		return cmd, false
	}
	move, ok := p.bunk1SupportedRouteMove(s, cmd, quake.Vec3{-1408, 1920, -97.875}, "bunk1_crate_lift_reboard")
	if move.Forward != 0 || move.Side != 0 {
		p.bunk1CrateLiftOpened = true
	}
	return move, ok
}

// The AAS area over the lift shaft belongs to the lower floor. Walk onto
// the upper west gallery while the live lift still supports the crossing.
func (p *Planner) bunk1LeaveCrateLift(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	const galleryX = -1552
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || p.campaignDestination != "ware1" ||
		!p.bunk1CrateLiftOpened || p.bunk1DescentLanded || (!keepAim && p.World.Goal != "reach_level_exit") ||
		!s.OnGround || s.Health <= 0 || p.Nav == nil || !p.World.Geometry.MovementComplete() ||
		(p.elevator != nil && p.elevator.model != 62) || p.jump != nil ||
		s.Self[0] < galleryX-8 || math.Abs(s.Self[1]-1920) > 52 ||
		math.Abs(s.Self[2]-296.125) > 2 {
		return cmd, false
	}
	if s.Self[0] <= galleryX+4 {
		if p.elevator != nil {
			p.elevator, p.routeKnown = nil, false
		}
		return cmd, false
	}
	// Continue through the upper doors before handing movement back to
	// combat. The lip outside the lift still borders the shaft.
	if s.Self[0] > -1464 {
		atUpperStop := false
		for _, lift := range s.Movers {
			if lift.Model == 62 && lift.SolidKnown && lift.Solid == 31 &&
				lift.Origin == (quake.Vec3{}) && lift.Angles == (quake.Vec3{}) {
				atUpperStop = true
				if s.Self[0] > -1368 {
					// The native deck supports the player past the inset
					// in the AAS shaft. Confirm the brush before moving.
					_, atUpperStop = p.World.Geometry.MoverFooting(lift, s.Self, 2)
				}
				break
			}
		}
		if !atUpperStop {
			return cmd, false
		}
	}
	landing := quake.Vec3{galleryX, s.Self[1], 296.125}
	if math.Abs(s.Self[1]-1920) > 20 {
		landing[1] = 1920
	}
	next, ok := p.campaignDependencyNavigator(s).Route(landing, bunk1DescentButtonStand)
	if !ok || len(next) == 0 || math.Abs(next[0].Position[2]-landing[2]) > 4 {
		return cmd, false
	}
	moveTo := landing
	if math.Abs(s.Self[1]-1920) > 20 {
		// Align on the live deck before walking toward the door jamb.
		moveTo[0] = s.Self[0]
	}
	const source = "bunk1_crate_lift_upper_exit"
	if keepAim {
		if move, ok := p.bunk1SupportedCombatMove(s, cmd, moveTo, source); ok {
			return move, true
		}
		cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
		p.World.Command.MoveSource = source + "_hold"
		return cmd, true
	}
	return p.bunk1SupportedRouteMove(s, cmd, moveTo, source)
}

// The low crate and the descent button can share an AAS area, so routing
// gives no waypoint even though the crate's lip interrupts the direct walk.
func (p *Planner) planBunk1GalleryWalkOff(s quake.Snapshot) bool {
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || p.campaignDestination != "ware1" ||
		!p.bunk1CrateLiftOpened || p.jump != nil || p.Nav == nil {
		return false
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if p.bunk1DescentDoorOpened && p.goalPoint == bunk1DescentLip &&
		x >= -2096 && x <= -1944 && y >= 1728 && y <= 1760 && math.Abs(z-344) <= 2 {
		// The long AAS walk starts below the crate the bot is on.
		// Step toward the checked floor next to the open descent route.
		landing := quake.Vec3{-2016, 1800, 296.125}
		if x < -2028 {
			landing[0] = -2096
		}
		area := p.Nav.ExactAreaFor(landing)
		return area > 0 && p.planWalkOffRoute([]quake.Waypoint{
			{Position: s.Self, Kind: 7, ToArea: area},
			{Position: landing, Kind: 7, ToArea: area},
		})
	}
	if p.bunk1DescentDoorOpened ||
		p.goalPoint != bunk1DescentButtonStand || len(p.World.Route) != 0 ||
		x < -2100 || x > -2024 || y < 1752 || y > 1776 || math.Abs(z-320.875) > 2 {
		return false
	}
	landing := quake.Vec3{s.Self[0] - 40, s.Self[1] + 52, 296}
	area := p.Nav.ExactAreaFor(quake.Vec3{landing[0], landing[1], landing[2] + .125})
	if area != 1476 {
		return false
	}
	return p.planWalkOffRoute([]quake.Waypoint{
		{Position: s.Self, Kind: 7, ToArea: area},
		{Position: landing, Kind: 7, ToArea: area},
	})
}

// Combat on the west bank can carry the bot past the lip before a neutral
// command stops it. Reserve braking distance on the approach to the bridge.
func (p *Planner) bunk1LavaBankBrake(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "bunk1" || !p.bunk1DescentLanded || p.bunk1LavaBridgeCrossed ||
		!s.OnGround || s.Health <= 0 || p.jump != nil || !p.World.Geometry.MovementComplete() ||
		x < -2240 || x > -2000 || y < 2272 || y > 2464 || math.Abs(z-24.125) > 2 {
		return cmd
	}
	cmd.Up = min(cmd.Up, 0)
	return p.checkedCombatLedgeMove(s, cmd, true, "bunk1_lava_bank_brake")
}

func (p *Planner) bunk1LavaBridgeCommand(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	x, yOffset := s.Self[0], math.Abs(s.Self[1]-2304)
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || !p.bunk1DescentLanded ||
		p.bunk1PoolLiftLanded ||
		(!keepAim && p.World.Goal != "reach_level_exit") || p.jump != nil || p.World.Geometry == nil ||
		x < -2080 || x > -1390 || yOffset > 80 || s.Self[2] < 20 {
		return cmd, false
	}
	if move, ok := p.bunk1LavaBridgeCombatSpacing(s, cmd); ok {
		return move, true
	}
	if p.bunk1LavaBridgeCrossed && (x < -2040 || x >= -1460 ||
		p.World.Navigation != "unreachable" && (x < -1572 || s.Self[2] < 84)) {
		return cmd, false
	}
	if keepAim && x < -2040 {
		// Leave the decision to combat if a low enemy can contest the
		// entrance. Distant fire from above need not hold up the crossing.
		if p.World.Goal != "reach_level_exit" {
			return cmd, false
		}
		for _, enemy := range s.Enemies {
			if enemy.ClearShot != nil && *enemy.ClearShot &&
				math.Abs(enemy.Origin[2]-s.Self[2]) < 96 && quake.Distance(s.Self, enemy.Origin) < 280 {
				return cmd, false
			}
		}
	}
	if s.OnGround && x >= -1460 && yOffset <= 18 && math.Abs(s.Self[2]-bunk1LavaBridgeExit[2]) < 4 {
		p.bunk1LavaBridgeCrossed = true
		p.routeKnown = false
		return cmd, true
	}
	const source = "bunk1_lava_bridge_cross"
	for _, bridge := range s.Movers {
		if bridge.Model == 30 && bridge.SolidKnown && bridge.Solid == 31 &&
			bridge.Origin == (quake.Vec3{}) && bridge.Angles == (quake.Vec3{}) {
			if yOffset > 18 {
				// Knockback can move the bot away from the centerline
				// without losing contact with the bridge's wider deck.
				below := s.Self
				below[2] -= .5
				floor := p.World.Geometry.TracePlayerWithEntities(s.Self, below, s.Ducked, []quake.Mover{bridge}, nil)
				if !s.OnGround || !floor.Valid || floor.StartSolid || floor.Fraction >= 1 || floor.Normal[2] < .7 {
					return cmd, false
				}
			}
			if !keepAim {
				return p.bunk1SupportedRouteMove(s, cmd, bunk1LavaBridgeExit, source)
			}
			if move, ok := p.bunk1SupportedCombatMove(s, cmd, bunk1LavaBridgeExit, source); ok {
				return move, true
			}
			break
		}
	}
	if yOffset > 18 {
		return cmd, false
	}
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	if keepAim {
		p.World.Command.MoveSource = "bunk1_lava_bridge_wait"
	} else {
		p.World.Command = CommandDecision{MoveSource: "none", AimSource: "none", LimitReason: "bunk1_lava_bridge_wait"}
	}
	return cmd, true
}

// Keep a Berserker in front of the bot while it can retreat along the
// bridge. Closing the gap on arrival exposes the bot to lethal knockback.
func (p *Planner) bunk1LavaBridgeCombatSpacing(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !s.OnGround || s.Health <= 0 || x < -2016 || x > -1440 || math.Abs(y-2304) > 24 ||
		!p.World.Geometry.MovementComplete() {
		return cmd, false
	}
	nearest := math.Inf(1)
	for _, enemy := range s.Enemies {
		// The raised treads can briefly block the muzzle without moving
		// the monster out of the corridor. Its observed position still
		// constrains movement while the normal firing guard checks aim.
		if enemy.Class == "monster_berserk" && enemy.Origin[0] > x &&
			math.Abs(enemy.Origin[1]-y) < 70 && math.Abs(enemy.Origin[2]-z) < 24 &&
			quake.Horizontal(s.Self, enemy.Origin) < 180 {
			nearest = min(nearest, enemy.Origin[0])
		}
	}
	if math.IsInf(nearest, 1) {
		return cmd, false
	}
	target := quake.Vec3{max(-2040, min(x-12, nearest-180)), 2304, z}
	const source = "bunk1_lava_bridge_spacing"
	if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, source, 200); ok {
		return move, true
	}
	cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
	p.World.Command.MoveSource = source
	return cmd, true
}

func bunk1EastBridgeDeck(at quake.Vec3) bool {
	return at[0] >= -1490 && at[0] <= -1040 && at[1] >= 2240 && at[1] <= 2380 && math.Abs(at[2]-88.125) < 3
}

func (p *Planner) bunk1LeaveEastBridgeDeck(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	if s.Map != "bunk1" || !p.bunk1LavaBridgeCrossed || p.bunk1PoolButtonPressed || p.Nav == nil ||
		p.jump != nil || p.elevator != nil || !s.OnGround || s.Health <= 0 ||
		!p.World.Geometry.MovementComplete() || !bunk1EastBridgeDeck(s.Self) {
		return cmd, false
	}
	var nearest *quake.Object
	for i := range s.Enemies {
		enemy := &s.Enemies[i]
		if enemy.Class == "monster_berserk" && enemy.ClearShot != nil && *enemy.ClearShot &&
			math.Abs(enemy.Origin[2]-s.Self[2]) < 32 && quake.Horizontal(s.Self, enemy.Origin) < 176 &&
			(nearest == nil || quake.Horizontal(s.Self, enemy.Origin) < quake.Horizontal(s.Self, nearest.Origin)) {
			nearest = enemy
		}
	}
	if nearest != nil {
		return p.supportedMeleeRetreat(s, cmd, *nearest, 290, "bunk1_east_bridge_deck_retreat")
	}
	if p.World.Goal != "reach_level_exit" || p.goalPoint != bunk1PoolButtonStand {
		return cmd, false
	}
	for _, enemy := range s.Enemies {
		if enemy.ClearShot != nil && *enemy.ClearShot && math.Abs(enemy.Origin[2]-s.Self[2]) < 96 &&
			quake.Distance(s.Self, enemy.Origin) < 240 {
			return cmd, false
		}
	}
	for _, w := range p.World.Route {
		if w.Kind != 2 || math.Abs(w.Position[2]-s.Self[2]) > 4 {
			break
		}
		if quake.Horizontal(s.Self, w.Position) >= 12 {
			return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, w.Position, "bunk1_east_bridge_deck_advance", 180)
		}
	}
	return cmd, false
}

// Combat can push the bot below the east gallery. The connected lower
// corridor starts a few steps north, under the same low ceiling.
func (p *Planner) bunk1RejoinPoolHall(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	g := p.World.Geometry
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "bunk1" || !p.bunk1LavaBridgeCrossed || p.bunk1PoolLiftLanded ||
		(p.World.Goal != "reach_level_exit" && (!keepAim || p.World.Goal != "recover_health")) ||
		!s.OnGround || !s.Ducked || s.Health <= 0 || p.jump != nil || p.Nav == nil || !g.MovementComplete() ||
		x < -1464 || x > -1432 || y < 2190 || y >= 2226 || math.Abs(z+7.875) > 2 {
		return cmd, false
	}
	landing := quake.Vec3{x, 2228, z}
	movers := p.campaignDoorMovers(s)
	path := g.TracePlayerWithEntities(s.Self, landing, true, movers, s.CollisionBodies)
	if !path.Valid || path.StartSolid || path.Fraction < 1 || g.PlayerTouchesHazard(landing) ||
		g.LaserMoveHazard(s.Self, landing) {
		return cmd, false
	}
	goal := bunk1PoolButtonStand
	if p.bunk1PoolGateReady() {
		goal = bunk1PoolLiftStand
	}
	if _, ok := p.campaignDependencyNavigator(s).Route(landing, goal); !ok {
		return cmd, false
	}
	move := worldMove(cmd, s, 0, 1, 100, keepAim)
	move.Up = -200
	probe := move
	probe.Msec = max(100, move.Msec)
	if !p.ware1GroundMoveClear(s, probe, movers) {
		return cmd, false
	}
	p.routeKnown = false
	p.World.Command.MoveSource = "bunk1_pool_hall_rejoin"
	return move, true
}

// Keep combat movement on the upper approach until the checked jump takes over.
func (p *Planner) bunk1PoolTakeoffBrake(s quake.Snapshot, cmd quake.UserCmd) quake.UserCmd {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "bunk1" || !p.bunk1LavaBridgeCrossed || p.bunk1PoolLiftLanded ||
		!s.OnGround || s.Health <= 0 || p.jump != nil || !p.World.Geometry.MovementComplete() ||
		x < -1124 || x > -1016 || y < 1500 || y > 1680 || math.Abs(z-88.125) > 3 {
		return cmd
	}
	cmd.Up = min(cmd.Up, 0)
	return p.checkedCombatLedgeMove(s, cmd, true, "bunk1_pool_takeoff_brake")
}

func (p *Planner) bunk1PoolCrateCommand(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g := p.World.Geometry
	if !p.bunk1PoolGateReady() || s.Map != "bunk1" || p.World.Goal != "reach_level_exit" || p.jump != nil ||
		g == nil || !s.OnGround || s.Self[0] < -720 || s.Self[0] > -646 || s.Self[1] < 1280 || s.Self[1] > 1344 ||
		s.Self[2] < -12 || s.Self[2] > 18 {
		return cmd, false
	}
	// The moving crate has no AAS area at its deck height. Use the clear
	// diagonal into the water reach on its east side.
	from := s.Self
	from[2] += 2
	to := quake.Vec3{-607, 1386, from[2]}
	trace := g.TracePlayerWithEntities(from, to, false, s.Movers, s.CollisionBodies)
	if !trace.Valid || trace.StartSolid || trace.Fraction < 1 || g.PlayerTouchesHazard(to) {
		return cmd, false
	}
	move := worldMove(cmd, s, to[0]-s.Self[0], to[1]-s.Self[1], 200, false)
	move.Up = 0
	p.World.Command = CommandDecision{MoveSource: "route", AimSource: "route", LimitReason: "bunk1_pool_crate_exit"}
	return move, true
}

func (p *Planner) bunk1DescentCommand(s quake.Snapshot, cmd quake.UserCmd, keepAim bool) (quake.UserCmd, bool) {
	if move, ok := p.bunk1DescentButtonRamp(s, cmd); ok {
		return move, true
	}
	if p.planBunk1MissedDescent(s) {
		move, active := p.jumpCommand(quake.UserCmd{Msec: cmd.Msec})
		if keepAim {
			return copyRouteMovement(cmd, move, s), active
		}
		return move, active
	}
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || !p.bunk1DescentDoorOpened || p.bunk1DescentLanded ||
		(!keepAim && p.World.Goal != "reach_level_exit") || p.jump != nil || p.World.Geometry == nil ||
		s.Self[0] > -2296 || s.Self[0] < -2423 {
		return cmd, false
	}
	nearCenter := math.Abs(s.Self[1]-bunk1DescentLip[1]) <= 30
	for _, lift := range s.Movers {
		if lift.Model != 59 || !lift.SolidKnown || lift.Solid != 31 {
			continue
		}
		floor := bunk1DescentPlatform[2] + lift.Origin[2]
		edge := s.Self[0] < -2410 || s.Self[1] < 1915
		if !nearCenter || s.Self[0] > -2346 || edge {
			// A player can ride on the rim of the deck.
			// Use the moving brush as evidence and align before clearing it.
			if _, riding := p.World.Geometry.MoverFooting(lift, s.Self, 2); s.OnGround && riding {
				// On the northern rim the standing hull can snag the
				// entrance as the lift cycles. Align during the ride.
				target := bunk1DescentPlatform
				target[2] = s.Self[2]
				if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "bunk1_descent_center_deck", 120); ok {
					return move, true
				}
				cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
				p.World.Command.MoveSource = "bunk1_descent_ride"
				return cmd, true
			}
			if edge && p.planBunk1DescentRimDrop(s, lift, floor) {
				move, active := p.jumpCommand(quake.UserCmd{Msec: cmd.Msec})
				if keepAim {
					return copyRouteMovement(cmd, move, s), active
				}
				return move, active
			}
			if !nearCenter || edge {
				return cmd, false
			}
		}
		if s.Self[0] <= -2346 && math.Abs(s.Self[2]-floor) <= 32 {
			if s.OnGround && lift.Origin[2] <= -270 && math.Abs(s.Self[2]-floor) <= 3 {
				p.bunk1DescentLanded = true
				p.routeKnown = false
			}
			cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
			if keepAim {
				p.World.Command.MoveSource = "bunk1_descent_ride"
				p.World.Command.MoveLimitReason = ""
			} else {
				p.World.Command = CommandDecision{MoveSource: "elevator", AimSource: "none", LimitReason: "bunk1_descent_ride"}
			}
			return cmd, true
		}
		if s.Self[2]-floor >= 0 && s.Self[2]-floor <= 60 {
			across := bunk1DescentPlatform
			across[2] = s.Self[2]
			g := p.World.Geometry
			trace := g.TracePlayerWithEntities(s.Self, across, false, s.Movers, s.CollisionBodies)
			below := across
			below[2] = floor - 4
			support := g.TracePlayerWithEntities(across, below, false, s.Movers, s.CollisionBodies)
			if trace.Valid && !trace.StartSolid && trace.Fraction == 1 && support.Valid && !support.StartSolid &&
				support.Fraction < 1 && support.Normal[2] >= .7 && !g.PlayerTouchesHazard(support.End) {
				move := worldMove(cmd, s, across[0]-s.Self[0], across[1]-s.Self[1], 260, keepAim)
				move.Up = 0
				if keepAim {
					p.World.Command.MoveSource = "bunk1_descent_board"
				} else {
					p.World.Command = CommandDecision{MoveSource: "elevator", AimSource: "route", LimitReason: "bunk1_descent_board"}
				}
				return move, true
			}
		}
		break
	}
	if nearCenter && s.OnGround && s.Self[0] > -2308 && math.Abs(s.Self[2]-bunk1DescentLip[2]) < 2 {
		// The AAS arrival tolerance can leave the standing hull inside
		// the closing leaves. Finish the step onto the fixed west lip.
		return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, bunk1DescentLip, "bunk1_descent_clear_door", 85)
	}
	return cmd, false
}

func (p *Planner) planBunk1DescentRimDrop(s quake.Snapshot, lift quake.Mover, floor float64) bool {
	g := p.World.Geometry
	if !s.OnGround || s.Health <= 0 || !g.MovementComplete() || lift.Origin[2] > -270 ||
		s.Self[2]-floor < 24 || s.Self[2]-floor > 48 || math.Abs(s.Self[1]-1920) > 40 {
		return false
	}
	above := quake.Vec3{-2378, 1918, s.Self[2]}
	below := above
	below[2] = floor - 4
	entry := g.TracePlayerWithEntities(s.Self, above, false, s.Movers, s.CollisionBodies)
	landing := g.TracePlayerWithEntities(above, below, false, s.Movers, s.CollisionBodies)
	if !entry.Valid || entry.StartSolid || entry.Fraction < 1 || !landing.Valid ||
		landing.StartSolid || landing.Fraction >= 1 || landing.Normal[2] < .7 ||
		math.Abs(landing.End[2]-floor) > 1 || g.PlayerTouchesHazard(landing.End) {
		return false
	}
	at := landing.End
	at[2] += .125
	if _, supported := g.MoverFooting(lift, at, 2); !supported {
		return false
	}
	damage := estimatedDropDamage(s.Self[2]-at[2], s.SelfVelocity[2], s.Gravity)
	if !affordableDrop(s.Health, damage) {
		return false
	}
	p.jump = &jumpFlight{from: s.Self, landing: at, frame: s.Frame, phase: 2, speed: 110, drop: true, expectedDamage: damage}
	return true
}

func (p *Planner) planBunk1MissedDescent(s quake.Snapshot) bool {
	g := p.World.Geometry
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if s.Map != "bunk1" || !bunk1ReturnEnabled() || p.campaignDestination != "ware1" ||
		p.World.Goal != "reach_level_exit" || p.bunk1DescentLanded || p.jump != nil || p.Nav == nil ||
		!g.MovementComplete() || !s.OnGround || x < -2317 || x > -2304 ||
		math.Abs(y-1920) > 12 || math.Abs(z-296.125) > 2 {
		return false
	}
	// A player left on the lip can keep the descent trigger occupied.
	// Check the lowered deck and its full landing column before stepping off.
	for _, lift := range s.Movers {
		if lift.Model != 59 || !lift.SolidKnown || lift.Solid != 31 || lift.Origin != (quake.Vec3{0, 0, -272}) {
			continue
		}
		above := quake.Vec3{bunk1DescentPlatform[0], y, z}
		below := quake.Vec3{above[0], y, 20}
		entry := g.TracePlayerWithEntities(s.Self, above, false, s.Movers, s.CollisionBodies)
		floor := g.TracePlayerWithEntities(above, below, false, s.Movers, s.CollisionBodies)
		if !entry.Valid || entry.StartSolid || entry.Fraction < 1 ||
			!floor.Valid || floor.StartSolid || floor.Fraction >= 1 || floor.Normal[2] < .7 ||
			math.Abs(floor.End[2]-24.125) > 1 || g.PlayerTouchesHazard(floor.End) {
			return false
		}
		landing := floor.End
		landing[2] += .125
		damage := estimatedDropDamage(z-landing[2], s.SelfVelocity[2], s.Gravity)
		if !affordableDrop(s.Health, damage) {
			return false
		}
		if _, ok := p.Nav.Route(landing, bunk1LavaBridgeEntry); !ok {
			return false
		}
		p.bunk1DescentDoorOpened = true
		p.jump = &jumpFlight{from: s.Self, landing: landing, frame: s.Frame, phase: 2, speed: 110, drop: true, expectedDamage: damage}
		return true
	}
	return false
}

func (p *Planner) bunk1DescentButtonRamp(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || p.campaignDestination != "ware1" ||
		!p.bunk1CrateLiftOpened || p.bunk1DescentDoorOpened || p.goalPoint != bunk1DescentButtonStand ||
		!s.OnGround || s.Ducked || s.Health <= 0 || p.jump != nil || p.elevator != nil ||
		len(p.World.Route) != 0 || !p.World.Geometry.MovementComplete() ||
		x < -2120 || x > -2024 || y < 1756 || y > 1792 || z <= 300 || z >= 334 {
		return cmd, false
	}
	// This slope is in the same AAS area as the switch. Descend toward
	// the flat landing before aiming movement at the switch to the west.
	return p.bunk1SupportedCombatMoveAtSpeed(s, cmd, quake.Vec3{x, 1800, 296.125}, "bunk1_descent_button_ramp", 70)
}

func (p *Planner) bunk1LeaveDescentGallery(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	gallery := x >= -2420 && x <= -2290 && y >= 1915 && y <= 2115 && z >= 14 && z <= 28
	bank := x >= -2260 && x <= -2036 && y >= 2100 && y <= 2310 && math.Abs(z-24.125) < 2
	if s.Map != "bunk1" || !p.bunk1DescentLanded || p.bunk1LavaBridgeCrossed ||
		p.World.Goal != "reach_level_exit" || p.jump != nil || p.elevator != nil || !s.OnGround || s.Health <= 0 ||
		!p.World.Geometry.MovementComplete() || !gallery && !bank {
		return cmd, false
	}
	if gallery {
		var threat *quake.Object
		distance := 112.0
		for i := range s.Enemies {
			enemy := &s.Enemies[i]
			if enemy.Class != "monster_berserk" || enemy.ClearShot == nil || !*enemy.ClearShot ||
				math.Abs(enemy.Origin[2]-z) > 32 {
				continue
			}
			if span := quake.Horizontal(s.Self, enemy.Origin); span < distance {
				threat, distance = enemy, span
			}
		}
		if threat != nil {
			if move, ok := p.supportedMeleeRetreat(s, cmd, *threat, 260, "bunk1_descent_gallery_spacing"); ok {
				return move, true
			}
		}
	}
	if gallery && x >= -2355 && x <= -2320 && y >= 1998 && y <= 2050 && math.Abs(z-24.125) <= 2 {
		for _, leaf := range s.Movers {
			if leaf.Model != 50 || !leaf.SolidKnown || leaf.Solid != 31 || leaf.Origin[0] < 50 {
				continue
			}
			// The AAS waypoint aims north across the swung leaf. Use
			// the open west side of the door before resuming the route.
			target := quake.Vec3{-2348, 2070, z}
			path := p.World.Geometry.TracePlayerWithEntities(s.Self, target, false, s.Movers, s.CollisionBodies)
			if path.Valid && !path.StartSolid && path.Fraction == 1 && bunk1MoveMaintainsEnemyDistance(s, target) {
				if move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "bunk1_descent_gallery_door_rejoin", 150); ok {
					return move, true
				}
			}
			break
		}
	}
	route := p.World.Route
	refresh := p.Nav != nil && y >= 1988 && (len(route) == 0 || route[0].Position[1] < y-16)
	if refresh {
		// The descending mover can leave the cached route pointing back
		// under the platform after the player reaches the north floor.
		var reachable bool
		route, reachable = p.campaignDependencyNavigator(s).Route(s.Self, bunk1LavaBridgeEntry)
		if !reachable || len(route) > 0 && route[0].Position[1] < y-4 {
			return cmd, false
		}
	}
	maxDistance := 140.0
	if bank && len(route) == 0 && p.Nav != nil {
		area := p.Nav.ExactAreaFor(s.Self)
		if area > 0 && area == p.Nav.ExactAreaFor(bunk1LavaBridgeEntry) {
			route = []quake.Waypoint{{Kind: 2, Position: bunk1LavaBridgeEntry, ToArea: area}}
			maxDistance = 235
		}
	}
	for _, waypoint := range route {
		distance := quake.Horizontal(s.Self, waypoint.Position)
		if waypoint.Kind != 2 || math.Abs(waypoint.Position[2]-z) > 16 || distance > maxDistance {
			break
		}
		if distance < 10 {
			continue
		}
		// Follow the gallery while firing. A Berserker close enough to
		// intercept the first step still takes priority over navigation.
		target := waypoint.Position
		for _, enemy := range s.Enemies {
			if enemy.Class == "monster_berserk" && math.Abs(enemy.Origin[2]-z) <= 32 &&
				quake.Horizontal(s.Self, enemy.Origin) < 150 &&
				quake.Horizontal(target, enemy.Origin) < quake.Horizontal(s.Self, enemy.Origin) &&
				enemy.ClearShot != nil && *enemy.ClearShot {
				return cmd, false
			}
		}
		move, ok := p.bunk1SupportedCombatMoveAtSpeed(s, cmd, target, "bunk1_descent_gallery_advance", 180)
		if ok && refresh {
			p.routeKnown = false
		}
		return move, ok
	}
	return cmd, false
}

func (p *Planner) bunk1RouteButtonDependency(s quake.Snapshot) *CampaignDependency {
	g := p.World.Geometry
	if !bunk1ReturnEnabled() || s.Map != "bunk1" || p.campaignDestination != "ware1" ||
		(!p.bunk1CrateRoomReached && !p.bunk1LavaBridgeCrossed) || p.bunk1PoolLiftLanded || !s.OnGround || g == nil ||
		s.Frame < p.campaignDependencyRetry {
		return nil
	}
	stand, doorModel, buttonModel := bunk1CrateLiftButtonStand, 63, 65
	from, to := quake.Vec3{-1550, 1920, -103.875}, quake.Vec3{-1466, 1920, -103.875}
	if p.bunk1PoolGateReady() {
		stand, doorModel, buttonModel = bunk1PoolLiftStand, 79, 80
		from, to = stand, stand
	} else if p.bunk1LavaBridgeCrossed {
		stand, doorModel, buttonModel = bunk1PoolButtonStand, 107, 106
		from, to = quake.Vec3{-270, 1344, 88.125}, quake.Vec3{-180, 1344, 88.125}
	} else if !p.bunk1CrateLiftNeedsReopen(s) {
		if p.bunk1DescentDoorOpened {
			return nil
		}
		if p.bunk1CrateLiftOpened {
			stand, doorModel, buttonModel = bunk1DescentButtonStand, 66, 58
			from, to = quake.Vec3{-2224, 1920, 296.125}, quake.Vec3{-2320, 1920, 296.125}
		}
	}
	if quake.Distance(s.Self, stand) > 24 {
		return nil
	}
	button, mode, ok := g.ButtonForDoor(doorModel)
	if !ok || mode != "touch" || button.Model != buttonModel {
		return nil
	}
	for _, mover := range s.Movers {
		observedModel := doorModel
		if doorModel == 107 {
			observedModel = buttonModel
		}
		if mover.Model == observedModel && mover.Origin == (quake.Vec3{}) {
			return &CampaignDependency{State: "approach_activation", DoorModel: doorModel,
				Activation: quake.Activation{Trigger: button, Chain: g.ButtonDoorChain(button.Model, doorModel)},
				Goal:       stand, ProbeFrom: from, ProbeTo: to, started: s.Frame}
		}
	}
	return nil
}

func bunk1RouteButtonDoor(s quake.Snapshot, d *CampaignDependency) bool {
	return s.Map == "bunk1" && bunk1ReturnEnabled() &&
		(d.DoorModel == 63 && d.Activation.Trigger.Model == 65 || d.DoorModel == 66 && d.Activation.Trigger.Model == 58 ||
			d.DoorModel == 107 && d.Activation.Trigger.Model == 106)
}

func (p *Planner) bunk1RouteButtonConfirmed(s quake.Snapshot, d *CampaignDependency) bool {
	if !bunk1RouteButtonDoor(s, d) || !d.ButtonMoved || p.World.Geometry == nil {
		return false
	}
	if d.DoorModel == 107 {
		// The door is across the pool and outside the button's PVS. The
		// movement guard will check the live door hulls near the gate.
		return true
	}
	left, right := false, false
	for _, mover := range s.Movers {
		switch mover.Model {
		case d.DoorModel:
			left = p.World.Geometry.MoverHullClear(mover, d.ProbeFrom, d.ProbeTo)
		case d.DoorModel + 1:
			right = p.World.Geometry.MoverHullClear(mover, d.ProbeFrom, d.ProbeTo)
		}
	}
	return left && right
}
