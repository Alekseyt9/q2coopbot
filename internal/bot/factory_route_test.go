package bot

import (
	"os"
	"path/filepath"
	"testing"

	"q2coopbot/internal/quake"
)

func TestFactoryRouteUsesMachineryAndPowerExitControls(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	for _, trial := range []struct {
		level, next string
		spawn, goal quake.Vec3
		button      int
	}{
		{"fact2", "fact1", quake.Vec3{128, -480, -167.875}, fact2MachinerySwitch, 70},
		{"fact1", "power1", quake.Vec3{1088, -1376, 24.125}, fact1PowerExitStand, 85},
	} {
		t.Run(trial.level, func(t *testing.T) {
			g, err := quake.LoadMap(root, trial.level)
			if err != nil {
				t.Fatal(err)
			}
			nav, err := quake.LoadAAS(filepath.Join(root, "maps", trial.level+".aas"))
			if err != nil {
				t.Fatal(err)
			}
			s := quake.Snapshot{Map: trial.level, Self: trial.spawn, Health: 100, OnGround: true}
			p := Planner{Campaign: true, CampaignRoute: []string{trial.level, trial.next}, Nav: nav,
				World: World{Geometry: &g, Goal: "reach_level_exit"}}
			goal, ok := p.campaignGoal(s)
			if !ok || goal != trial.goal {
				t.Fatalf("want route to the authored button, got %v", goal)
			}
			if _, reachable := nav.Route(s.Self, goal); !reachable {
				t.Fatal("wanted a grounded waypoint reachable by AAS")
			}
			s.Self = goal
			s.Movers = []quake.Mover{{Model: trial.button, SolidKnown: true, Solid: 31}}
			fire := quake.UserCmd{Pitch: 240, Buttons: 1, Msec: 100}
			move, ok := p.factoryExitButtonMove(s, fire)
			if !ok || move.Forward == 0 && move.Side == 0 || move.Buttons != fire.Buttons || move.Pitch != fire.Pitch {
				t.Fatalf("want verified contact with the button while retaining the shot, got %+v", move)
			}
			if trial.level == "fact2" {
				s.Movers[0].Origin[1] = 4
				if goal, ok := p.campaignGoal(s); !ok || goal == trial.goal {
					t.Fatalf("want the Receiving Area after the switch moves, got %v", goal)
				}
			}
		})
	}
}
