package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

const boss2VictoryTransition = "end.cin+victory.pcx"

type campaignFinalBoss struct {
	jorgDefeated   bool
	makronDefeated bool
	searching      bool
	searchPoint    int
}

func (p *Planner) campaignBoss2Goal(s quake.Snapshot, decision *CampaignDecision) (quake.Vec3, bool) {
	decision.Objective = "win_campaign"
	decision.State = "boss2_fight"
	g := p.World.Geometry
	if g == nil || p.Nav == nil {
		return quake.Vec3{}, false
	}
	var arena quake.Vec3
	var hasJorg, hasVictory bool
	for _, entity := range g.Entities {
		switch {
		case entity.Class == "monster_jorg" && entity.Target == "t26":
			arena, hasJorg = entity.Origin, true
		case entity.Class == "target_changelevel" && entity.Map == boss2VictoryTransition:
			hasVictory = true
		}
	}
	if !hasJorg || !hasVictory {
		decision.State = "boss2_objective_unavailable"
		return quake.Vec3{}, false
	}
	makron := false
	for _, defeated := range s.Defeated {
		switch defeated.ModelPath {
		case boss2JorgModel:
			p.campaignFinalBoss.jorgDefeated = true
		case "models/monsters/boss3/rider/tris.md2":
			makron = true
		}
	}
	p.campaignFinalBoss.makronDefeated = p.campaignFinalBoss.makronDefeated ||
		p.campaignFinalBoss.jorgDefeated && makron
	if p.campaignFinalBoss.makronDefeated {
		if p.campaignDestination != "victory.pcx" {
			// The route to the pod starts from the actual position after
			// the fight. An arena lift ride cannot own that new route.
			p.elevator = nil
			p.routeKnown = false
		}
		p.campaignMap, p.campaignDestination, p.campaignTransition = "boss2", "victory.pcx", boss2VictoryTransition
		decision.State = "boss2_escape_pod"
		if p.campaignDependency == nil {
			p.campaignDependency = p.boss2EscapeButton(s)
		}
		if dependency := p.campaignDependency; dependency != nil {
			decision.Dependency = dependency
			return dependency.Goal, true
		}
	}
	arena[2] += 48
	drop, grounded := g.GroundDrop(arena, 96)
	if !grounded {
		return quake.Vec3{}, false
	}
	arena[2] -= drop - .25
	if !p.campaignFinalBoss.makronDefeated && s.OnGround {
		if search, ok := p.boss2SearchArena(s, arena); ok {
			decision.State = "boss2_search"
			return search, true
		}
	}
	return arena, true
}

// Jorg and Makron can move behind the arena walls, leaving the bot at the
// original encounter waypoint with no target. Search reachable firing lanes.
func (p *Planner) boss2SearchArena(s quake.Snapshot, arena quake.Vec3) (quake.Vec3, bool) {
	boss := &p.campaignFinalBoss
	for _, enemy := range s.Enemies {
		if enemy.ClearShot != nil && *enemy.ClearShot {
			boss.searching = false
			return quake.Vec3{}, false
		}
	}
	g := p.World.Geometry
	nav := p.campaignDependencyNavigator(s)
	for _, enemy := range s.Enemies {
		if enemy.ModelPath != boss2MakronModel || enemy.Origin[1] > -1300 {
			continue
		}
		// The usual arena circuits pass north of the rear wall.
		// A rider behind it can be reacquired from the south gallery.
		for _, point := range [...]quake.Vec3{{-384, -1456, 152.125}, {0, -1456, 152.125}} {
			eye := point
			eye[2] += 22
			aim := enemy.AimPoint()
			if quake.Distance(s.Self, point) <= 24 || !g.ClearShot(eye, aim) ||
				g.DoorShotBlocked(s.Movers, eye, aim) || g.ObservedMoverShotBlocked(s.Movers, eye, aim) {
				continue
			}
			if route, ok := nav.Route(s.Self, point); ok && len(route) > 0 {
				boss.searching = true
				return point, true
			}
		}
	}
	if !boss.searching && quake.Distance(s.Self, arena) > 24 {
		return quake.Vec3{}, false
	}
	boss.searching = true
	lanes := [...]quake.Vec3{{48, -1040, 152.125}, {-518, -972, 152.125}, {-545, -535, 152.125}, {55, -475, 152.125}}
	for range lanes {
		point := lanes[boss.searchPoint]
		if quake.Distance(s.Self, point) > 24 && !g.PlayerTouchesHazard(point) {
			if route, ok := nav.Route(s.Self, point); ok && len(route) > 0 {
				return point, true
			}
		}
		boss.searchPoint = (boss.searchPoint + 1) % len(lanes)
	}
	return quake.Vec3{}, false
}

func (c *Client) rememberCampaignFinale() {
	p := c.planner
	c.finaleReady = c.finaleReady ||
		p.campaignFinalBoss.makronDefeated && p.campaignTransition == boss2VictoryTransition &&
			p.campaignCinematicExpected("end.cin")
}

func (c *Client) observeCampaignFinale(name string) bool {
	if c.finalCinematic && name == "victory.pcx" {
		c.campaignWon = true
		return true
	}
	if name == "end.cin" {
		c.rememberCampaignFinale()
		c.finalCinematic = c.finaleReady
	} else {
		c.finaleReady, c.finalCinematic = false, false
	}
	return false
}

func (p *Planner) boss2WaitForArenaLift(s quake.Snapshot, cmd quake.UserCmd, ride *elevatorRide, model quake.BSPModel, mover quake.Mover) (quake.UserCmd, bool) {
	if !p.Campaign || s.Map != "boss2" || s.Teammate != nil || !s.OnGround || ride.model != 43 ||
		math.Abs(s.Self[2]-ride.gate[2]) > 8 || quake.Horizontal(s.Self, ride.gate) > 60 {
		return cmd, false
	}
	// After dropping from the arena the player's hull can overlap the
	// platform's descent path and make the lift reverse on every attempt.
	waitY := model.Max[1] + mover.Origin[1] + 26
	dy := waitY - s.Self[1]
	if dy <= 2 {
		return cmd, true
	}
	move := worldMove(cmd, s, 0, dy, min(140, dy*8), false)
	move.Up = 0
	probe := move
	probe.Msec = 100
	if !p.ware1GroundMoveClear(s, probe, s.Movers) {
		return cmd, false
	}
	return move, true
}

// Combat retreat can send the bot back onto the platform as Jorg appears.
// Clear the lift onto the supported arena approach before resuming strafing.
func (p *Planner) boss2LeaveArenaLift(s quake.Snapshot, cmd quake.UserCmd) (quake.UserCmd, bool) {
	g := p.World.Geometry
	if !p.Campaign || s.Map != "boss2" || s.Teammate != nil || !s.OnGround || s.Health <= 0 ||
		p.elevator == nil || p.elevator.model != 43 || p.elevator.stage != "exit" ||
		!g.HasCollision() || math.Abs(s.Self[2]-152.125) > 2 || s.Self[1] <= -315 {
		return cmd, false
	}
	movers := p.campaignDoorMovers(s)
	for _, mover := range movers {
		if mover.Model == 43 && mover.SolidKnown && mover.Solid == 31 && math.Abs(mover.Origin[2]) <= 1 {
			// The AAS exit marker still overlaps the mover. Continue south
			// until the entire hull is on the fixed upper floor.
			const speed = 180
			if _, clear := p.bunk1SupportedRouteStep(s.Self, quake.Vec3{0, -speed, -80}, movers, s.CollisionBodies); !clear {
				return cmd, false
			}
			move := worldMove(cmd, s, 0, -1, speed, true)
			move.Up = 0
			p.World.Command.MoveSource = "boss2_arena_lift_exit"
			p.World.Command.LimitReason = ""
			return move, true
		}
	}
	return cmd, false
}

func (p *Planner) boss2EscapeButton(s quake.Snapshot) *CampaignDependency {
	g := p.World.Geometry
	best := math.Inf(1)
	var chosen *CampaignDependency
	for _, pair := range [][2]int{{42, 41}, {46, 47}} {
		for _, mover := range s.Movers {
			if mover.Model != pair[1] || mover.Angles == (quake.Vec3{}) {
				continue
			}
			for _, entity := range g.Entities {
				if entity.Model != pair[0] || entity.Class != "func_button" || entity.Target != "t3" {
					continue
				}
				chain := g.ButtonDoorChain(entity.Model, mover.Model)
				if len(chain) == 0 {
					continue
				}
				activation := quake.Activation{Trigger: entity, Chain: chain}
				dependency := p.campaignTouchButtonDependency(s, mover, activation, true)
				if dependency == nil {
					continue
				}
				route, ok := p.Nav.Route(s.Self, dependency.Goal)
				if !ok {
					continue
				}
				if distance := routeLength(s.Self, route, dependency.Goal); distance < best {
					chosen, best = dependency, distance
				}
			}
		}
	}
	return chosen
}
