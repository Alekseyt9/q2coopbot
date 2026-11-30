package trainingepisodes

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"q2coopbot/internal/quake"
)

const campaignLocalRadius = 384

type CampaignLocalRosterReport struct {
	Version string             `json:"version"`
	Skill   int                `json:"skill"`
	Radius  int                `json:"radius"`
	Maps    []campaignLocalMap `json:"maps"`
}

type campaignLocalMap struct {
	Map              string                   `json:"map"`
	BSP              string                   `json:"bsp_source"`
	GeometrySHA      string                   `json:"geometry_sha256"`
	ActiveMonsters   map[string]int           `json:"active_monsters"`
	DeferredMonsters map[string]int           `json:"deferred_monsters"`
	Unsupported      map[string]int           `json:"unsupported"`
	SampledPositions int                      `json:"sampled_positions"`
	VisibleCount     map[int]int              `json:"visible_count"`
	LocalGroups      []campaignLocalEncounter `json:"local_groups"`
}

type campaignLocalEncounter struct {
	Player        quake.Vec3         `json:"player"`
	Monsters      []GeneratedMonster `json:"monsters"`
	EntityIndices []int              `json:"entity_indices"`
	StockHP       int                `json:"stock_hp"`
	Heavy         int                `json:"heavy_count"`
	Occurrences   int                `json:"sample_points"`
	Tier          string             `json:"tier"`
	Preflight     string             `json:"preflight"`
}

type authoredLocalMonster struct {
	actor   GeneratedMonster
	index   int
	profile MonsterProfile
}

// SurveyCampaignLocalRosters samples standing positions near authored monsters
// at skill 1. Its counts describe initial static visibility, not aggression,
// patrols, doors opened later, or groups activated by a script.
func SurveyCampaignLocalRosters(root string) (CampaignLocalRosterReport, error) {
	report := CampaignLocalRosterReport{Version: "stock_campaign_local_rosters_v1", Skill: 1, Radius: campaignLocalRadius}
	for _, name := range AllCombatMapNames() {
		world, err := loadGenerationWorld(root, name)
		if err != nil {
			return report, fmt.Errorf("campaign local roster %s: %w", name, err)
		}
		report.Maps = append(report.Maps, surveyCampaignLocalMap(&world))
	}
	return report, nil
}

func surveyCampaignLocalMap(world *quake.MapInfo) campaignLocalMap {
	result := campaignLocalMap{
		Map: world.Name, BSP: world.BSPSource, GeometrySHA: world.BSPSHA256,
		ActiveMonsters: map[string]int{}, DeferredMonsters: map[string]int{},
		Unsupported: map[string]int{}, VisibleCount: map[int]int{},
	}
	var monsters []authoredLocalMonster
	for i, e := range world.Entities {
		const notMedium, triggered = 0x200, 2
		if !strings.HasPrefix(e.Class, "monster_") || e.Class == "monster_insane" || e.SpawnFlags&notMedium != 0 {
			continue
		}
		if e.SpawnFlags&triggered != 0 {
			result.DeferredMonsters[e.Class]++
			continue
		}
		result.ActiveMonsters[e.Class]++
		profile, ok := monsterProfiles[e.Class]
		if !ok {
			result.Unsupported[e.Class]++
			continue
		}
		position := e.Origin
		if profile.Habitat == "ground" {
			probe := position
			probe[2] += 16
			if floor, ok := groundForHull(world, probe, profile.Min[2], 64); ok {
				position = floor
			}
		}
		monsters = append(monsters, authoredLocalMonster{GeneratedMonster{Class: e.Class, Position: position}, i, profile})
	}
	groups := map[string]int{}
	visited := map[quake.Vec3]bool{}
	for _, m := range monsters {
		for _, radius := range []float64{112, 176, 240} {
			for heading := range 8 {
				a := float64(heading) * math.Pi / 4
				p := m.actor.Position
				p[0] += radius * math.Cos(a)
				p[1] += radius * math.Sin(a)
				p[2] += 48
				p, ok := groundForHull(world, p, -24, 144)
				if !ok {
					continue
				}
				for i := range p {
					p[i] = math.Round(p[i]*8) / 8
				}
				if visited[p] {
					continue
				}
				visited[p] = true
				tr := world.TracePlayer(p, p, false)
				if !tr.Valid || tr.StartSolid || tr.AllSolid {
					continue
				}
				group := visibleAuthoredGroup(world, p, monsters)
				result.SampledPositions++
				result.VisibleCount[len(group.Monsters)]++
				if len(group.Monsters) == 0 {
					continue
				}
				key := fmt.Sprint(group.EntityIndices)
				i, found := groups[key]
				if !found {
					groups[key] = len(result.LocalGroups)
					group.Tier = campaignLocalTier(group)
					group.Occurrences = 1
					group.Preflight = "outside_curriculum"
					result.LocalGroups = append(result.LocalGroups, group)
					i = len(result.LocalGroups) - 1
				} else {
					result.LocalGroups[i].Occurrences++
				}
				current := &result.LocalGroups[i]
				if current.Tier == "stress" || current.Preflight == "passed" {
					continue
				}
				v := Instance{Map: world.Name, Player: p, Monsters: group.Monsters, MonsterGeometry: nativeProfileGeometry}
				if reason := checkProfileStart(v, world); reason == "" {
					current.Player = p
					current.Preflight = "passed"
				} else {
					current.Preflight = reason
				}
			}
		}
	}
	sort.SliceStable(result.LocalGroups, func(i, j int) bool {
		return result.LocalGroups[i].Occurrences > result.LocalGroups[j].Occurrences
	})
	return result
}

func visibleAuthoredGroup(world *quake.MapInfo, player quake.Vec3, monsters []authoredLocalMonster) campaignLocalEncounter {
	result := campaignLocalEncounter{Player: player}
	eye := player
	eye[2] += 22
	area, areaKnown := world.StaticArea(eye)
	for _, m := range monsters {
		center := m.actor.Position
		center[2] += (m.profile.Min[2] + m.profile.Max[2]) / 2
		if quake.Distance(eye, center) > campaignLocalRadius {
			continue
		}
		targetArea, known := world.StaticArea(center)
		if !areaKnown || !known || targetArea != area {
			continue
		}
		if visible, known := world.PointPVS(eye, center); known && !visible {
			continue
		}
		if !world.ClearShot(eye, center) || world.DoorShotBlocked(nil, eye, center) {
			continue
		}
		result.Monsters = append(result.Monsters, m.actor)
		result.EntityIndices = append(result.EntityIndices, m.index)
		result.StockHP += m.profile.Health
		if m.profile.Health >= 400 {
			result.Heavy++
		}
	}
	return result
}

func campaignLocalTier(g campaignLocalEncounter) string {
	switch {
	case len(g.Monsters) <= 2 && g.Heavy == 0 && g.StockHP <= 450:
		return "intro"
	case len(g.Monsters) <= 3 && g.Heavy <= 1 && g.StockHP <= 1000:
		return "intermediate"
	default:
		return "stress"
	}
}
