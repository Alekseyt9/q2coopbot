package bot

import (
	"q2coopbot/internal/quake"
	"testing"
)

func TestCampaignCoverageBeyondQuietTravel(t *testing.T) {
	for _, kind := range []string{"stalled_lift", "combat_stalemate", "repeated_deaths", "revisited_area"} {
		t.Run(kind, func(t *testing.T) {
			var w CampaignCoverage
			f := travelSample()
			for i := 1; i <= 1801; i++ {
				f.Frame = i
				switch kind {
				case "stalled_lift":
					f.Elevator = "wait_bottom"
				case "combat_stalemate":
					f.Decision.MoveSource = "policy"
					f.Command.Buttons = 1
				case "repeated_deaths":
					f.Health = 100
					if i%110 == 0 {
						f.Health = -7
					}
				case "revisited_area":
					f.Self[0] = float64((i - 1) % 64)
				}
				event := w.Observe(f)
				if i == 601 || i == 1801 {
					if event == nil || !event.Advisory || event.Threshold != i-1 || event.Kind != kind {
						t.Fatalf("frame %d: %+v", i, event)
					}
				} else if event != nil {
					t.Fatalf("unexpected at %d: %+v", i, event)
				}
				if w.Observe(f) != nil {
					t.Fatal("duplicate observation")
				}
			}
		})
	}
}

func TestCampaignCoverageDistinguishesRealProgress(t *testing.T) {
	var w CampaignCoverage
	f := travelSample()
	for i := 1; i <= 4200; i++ {
		f.Frame = i
		switch i {
		case 550:
			f.Self[0] = 85
		case 1100:
			f.Campaign.State = "acquire_key"
		case 1650:
			f.Campaign.RememberedOpenDoors = map[int]quake.Mover{91: {Model: 91}}
		case 2200:
			f.Defeated = []quake.Object{{ID: 29}}
		case 2750:
			f.InventoryKnown = true
			f.Inventory = []quake.InventoryItem{{Name: "Power Cube", Count: 1}}
		case 3300:
			f.Inventory[0].Count = 2
		case 3850:
			f.Spawn++
		}
		if i%2 == 0 {
			f.Goal = "recover_health"
		} else {
			f.Goal = "reach_level_exit"
		}
		if got := w.Observe(f); got != nil {
			t.Fatalf("false alert at frame %d: %+v", i, got)
		}
	}
}
