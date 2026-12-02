package bot

import (
	"os"
	"path/filepath"
	"testing"

	"q2coopbot/internal/quake"
)

func TestCampaignBoss2ArrivalStartsFight(t *testing.T) {
	root := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	aas := filepath.Join(root, "maps", "boss2.aas")
	if _, err := os.Stat(aas); os.IsNotExist(err) {
		t.Skip("requires boss2 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "boss2")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(aas)
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{Campaign: true, CampaignRoute: []string{"boss1", "boss2"},
		campaignMap: "boss1", campaignDestination: "boss2", Nav: nav, World: World{Geometry: &g}}
	s := quake.Snapshot{Map: "boss2", Self: quake.Vec3{696, -964, -131.875}, OnGround: true, Health: 100}
	if point, ok := p.campaignGoal(s); !ok || point[2] <= s.Self[2] ||
		p.World.Campaign.State != "boss2_fight" || p.World.Campaign.CompletedLevels != 1 {
		t.Fatalf("expected to continue to the arena after arrival, got %v %+v", point, p.World.Campaign)
	}
	s.Defeated = []quake.Object{{ModelPath: "models/monsters/boss3/jorg/tris.md2"}}
	p.campaignGoal(s)
	if p.World.Campaign.State != "boss2_fight" {
		t.Fatal("Jorg alone advanced to the escape phase")
	}
	s.Defeated = []quake.Object{{ModelPath: "models/monsters/boss3/rider/tris.md2"}}
	p.campaignGoal(s)
	if p.World.Campaign.State != "boss2_escape_pod" || !p.campaignCinematicExpected("end.cin") {
		t.Fatal("both bosses defeated did not advance to the escape phase")
	}
}

func TestCampaignVictoryRequiresNativeFinaleSequence(t *testing.T) {
	p := Planner{Campaign: true, campaignMap: "boss2", campaignDestination: "victory.pcx",
		campaignTransition: boss2VictoryTransition}
	c := Client{planner: &p}
	if c.observeCampaignFinale("victory.pcx") || c.observeCampaignFinale("end.cin") || c.observeCampaignFinale("victory.pcx") {
		t.Fatal("accepted final screen without both boss deaths")
	}
	p.campaignFinalBoss.makronDefeated = true
	if c.observeCampaignFinale("end.cin") || c.campaignWon {
		t.Fatal("accepted victory before the final screen")
	}
	if c.observeCampaignFinale("other.cin") || c.observeCampaignFinale("victory.pcx") {
		t.Fatal("accepted victory after an unrelated map transition")
	}
	c.observeCampaignFinale("end.cin")
	if !c.observeCampaignFinale("victory.pcx") || !c.campaignWon {
		t.Fatal("native final screen after the end cinematic did not win")
	}
}
