package trainingepisodes

import (
	"testing"

	"q2coopbot/internal/quake"
)

func TestCampaignLocalRosterFiltersNormalSkill(t *testing.T) {
	world := quake.MapInfo{Entities: []quake.MapEntity{
		{Class: "monster_tank"},
		{Class: "monster_tank", SpawnFlags: 0x200},
		{Class: "monster_tank", SpawnFlags: 2, TargetName: "ambush"},
		{Class: "monster_soldier", SpawnFlags: 0x100},
		{Class: "monster_insane"},
	}}
	report := surveyCampaignLocalMap(&world)
	if len(report.ActiveMonsters) != 2 || report.ActiveMonsters["monster_tank"] != 1 || report.ActiveMonsters["monster_soldier"] != 1 {
		t.Fatalf("active normal-skill roster = %v", report.ActiveMonsters)
	}
	if report.DeferredMonsters["monster_tank"] != 1 {
		t.Fatalf("deferred roster = %v", report.DeferredMonsters)
	}
}
