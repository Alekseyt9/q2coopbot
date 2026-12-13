package bot

import (
	"q2coopbot/internal/policy"
	"q2coopbot/internal/quake"
	"testing"
)

func TestCampaignCombatWallLowCeiling(t *testing.T) {
	g, n := loadMatrixLevel(t, "lab")
	p := Planner{Campaign: true, Nav: n, World: World{Geometry: g}}
	yes := true
	s := quake.Snapshot{Map: "lab", Self: quake.Vec3{-2014.25, 400.875, -431.875}, Health: 94, PMStateKnown: true, Gravity: 800, Ducked: true, OnGround: true, PMFlags: 5,
		Weapon: "Blaster", Enemies: []quake.Object{{ID: 89, Origin: quake.Vec3{-2120, 395, -432}, Class: "monster_parasite", ClearShot: &yes}}}
	s.DeltaAngles[1] = 25835
	stop := quake.UserCmd{Pitch: -405, Yaw: 11398, Msec: 100, Buttons: 1}
	wanted := stop
	wanted.Forward, wanted.Side = -43, 354
	reasons := []policy.Intervention{{Component: "movement", Reason: "static_hull_blocked"}}
	var h campaignCombatWall
	for i := 1; i <= 7; i++ {
		s.Frame = i
		got, why := h.choose(&p, s, 1, wanted, stop, reasons)
		if i < 7 {
			if got != stop || why != "" {
				t.Fatal("intervened early", i, got, why)
			}
			continue
		}
		move, blocked := g.ForecastDryMove(nil, s, got)
		if why != "campaign_wall_escape" || blocked != "" || quake.Horizontal(move.Position, s.Self) < 4 || got.Buttons != stop.Buttons || got.Pitch != stop.Pitch || got.Yaw != stop.Yaw || got.Up != 0 {
			t.Fatal("no checked lateral step", got, why, blocked, move)
		}
	}
	if got, why := h.choose(&p, s, 2, wanted, stop, reasons); got != stop || why != "" {
		t.Fatal("inherited a blocked fight")
	}
	wanted = worldMove(stop, s, 0, -1, 100, true)
	if got, why := h.choose(&p, s, 2, wanted, stop, reasons); got != wanted || why != "campaign_duck_motion" {
		t.Fatal("did not preserve usable release", got, why)
	}
	for _, why := range []string{"dynamic_door_blocked", "static_laser_hazard", "no_ground_support"} {
		if got, why := h.choose(&p, s, 1, wanted, stop, []policy.Intervention{{Component: "movement", Reason: why}}); got != stop || why != "" {
			t.Fatal("bypassed other guard", got, why)
		}
	}
}
