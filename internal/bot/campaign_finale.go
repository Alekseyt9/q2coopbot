package bot

import (
	"math"

	"q2coopbot/internal/quake"
)

const boss2VictoryTransition = "end.cin+victory.pcx"

type campaignFinalBoss struct {
	jorgDefeated   bool
	makronDefeated bool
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
		case "models/monsters/boss3/jorg/tris.md2":
			p.campaignFinalBoss.jorgDefeated = true
		case "models/monsters/boss3/rider/tris.md2":
			makron = true
		}
	}
	p.campaignFinalBoss.makronDefeated = p.campaignFinalBoss.makronDefeated ||
		p.campaignFinalBoss.jorgDefeated && makron
	if p.campaignFinalBoss.makronDefeated {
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
	if _, ok := p.Nav.Route(s.Self, arena); !ok {
		return quake.Vec3{}, false
	}
	return arena, true
}

func (c *Client) observeCampaignFinale(name string) bool {
	if c.finalCinematic && name == "victory.pcx" {
		c.campaignWon = true
		return true
	}
	c.finalCinematic = name == "end.cin" &&
		c.planner.campaignTransition == boss2VictoryTransition &&
		c.planner.campaignCinematicExpected(name) && c.planner.campaignFinalBoss.makronDefeated
	return false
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
