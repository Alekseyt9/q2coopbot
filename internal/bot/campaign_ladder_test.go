package bot

import (
	"os"
	"q2coopbot/internal/quake"
	"testing"
)

func TestCampaignLadderReplanAboveStart(t *testing.T) {
	g, _ := loadMatrixLevel(t, "ware1")
	s := quake.Snapshot{Map: "ware1", Self: quake.Vec3{-312.125, -1344.125, -110.125}, Health: 9}
	p := Planner{Campaign: true, World: World{Geometry: g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: "collect_ware1_power_cube"},
		Route: []quake.Waypoint{
			{Kind: 2, Position: quake.Vec3{-319.1, -1351, -232}, ToArea: 2329},
			{Kind: 2, Position: quake.Vec3{-324, -1351, -231.875}, ToArea: 2329},
			{Kind: 6, Position: quake.Vec3{-324, -1343, -48}, ToArea: 2305},
		}}}
	cmd := quake.UserCmd{Msec: 100, Yaw: -17062}
	if move, ok := p.climbObservedCampaignLadder(s, cmd); !ok || move.Yaw != 16384 || move.Forward <= 0 {
		t.Fatal("abandoned ladder after a replan", move)
	}
	p.World.Route[1].Position[0] -= 50
	if _, ok := p.climbObservedCampaignLadder(s, cmd); ok {
		t.Fatal("skipped an actual detour to another ladder")
	}
	p.World.Route[1].Position[0] += 50
	s.Self = quake.Vec3{-318, -1344.125, -32.25}
	if move, ok := p.climbObservedCampaignLadder(s, cmd); !ok || move.Pitch >= 0 {
		t.Fatal("left the last rung below the vent", move)
	}
}

func TestCampaignLadderDescendToObservedFloor(t *testing.T) {
	g, _ := loadMatrixLevel(t, "bunk1")
	p := Planner{Campaign: true, World: World{Geometry: g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: "approach_exit"}, Route: []quake.Waypoint{
		{Kind: 2, Position: quake.Vec3{-1727.1, -3, 24}},
		{Kind: 2, Position: quake.Vec3{-1732, -3, 24.125}},
	}}}
	s := quake.Snapshot{Map: "bunk1", Self: quake.Vec3{-1725.625, -3.75, 306.5}, Health: 36}
	cmd := quake.UserCmd{Msec: 100}
	if move, ok := p.descendObservedCampaignLadder(s, cmd); !ok || move.Pitch != 8192 || move.Forward <= 0 || move.Yaw != -16384 {
		t.Fatal("did not descend continuous ladder", move)
	}
	s.Self[1] += 6
	if _, ok := p.descendObservedCampaignLadder(s, cmd); ok {
		t.Fatal("risked free fall")
	}
}

func TestCampaignLadderContactFacingAndRelease(t *testing.T) {
	const base = "../../workspace/runtime/q2go/baseq2"
	if _, e := os.Stat(base + "/maps/jail1.aas"); os.IsNotExist(e) {
		t.Skip("requires local jail1 assets")
	}
	g, e := quake.LoadMap(base, "jail1")
	if e != nil {
		t.Fatal(e)
	}
	s := quake.Snapshot{Map: "jail1", Self: quake.Vec3{-2970.75, -954.125, 2.75}, Health: 57}
	s.DeltaAngles[0], s.DeltaAngles[1] = 1024, -3210
	p := Planner{Campaign: true, World: World{Geometry: &g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: "approach_exit"}, Route: []quake.Waypoint{{Kind: 6, Position: quake.Vec3{-2968, -950, 88}}}}}
	cmd := quake.UserCmd{Msec: 100, Pitch: -3785, Yaw: -16895, Buttons: 1}
	move, ok := p.climbObservedCampaignLadder(s, cmd)
	if !ok || move.Pitch+s.DeltaAngles[0] != -8192 || move.Yaw+s.DeltaAngles[1] != 16384 || move.Forward <= 0 || move.Side != 0 || move.Buttons&1 != 0 || p.World.Command.MoveSource != "campaign_ladder" {
		t.Fatalf("expected upward movement facing north, got %+v %v", move, ok)
	}
	for _, test := range []string{"ground", "fall", "wall", "descent", "ordinary route", "away"} {
		t.Run(test, func(t *testing.T) {
			q, a := p, s
			q.World.Route = append([]quake.Waypoint{}, p.World.Route...)
			switch test {
			case "ground":
				a.OnGround = true
			case "fall":
				a.SelfVelocity[2] = -230
			case "wall":
				a.Self = quake.Vec3{-1373.875, -2013.875, -131.125}
			case "descent":
				q.World.Route[0].Position[2] = -1
			case "ordinary route":
				q.World.Route[0].Kind = 2
			case "away":
				a.Self[1] -= 10
			}
			if got, ok := q.climbObservedCampaignLadder(a, cmd); ok || got != cmd {
				t.Fatalf("unexpected movement: %+v", got)
			}
		})
	}
}
