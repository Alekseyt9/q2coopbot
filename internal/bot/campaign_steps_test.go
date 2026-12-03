package bot

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"q2coopbot/internal/quake"
)

func TestCampaignGroundedApproaches(t *testing.T) {
	root := "../../workspace/runtime/q2go/baseq2"
	for _, tc := range []struct {
		mapName, destination, moveSource string
		self, goal, waypoint             quake.Vec3
		area                             int
		movers                           []quake.Mover
	}{
		{
			mapName: "base1", destination: "base2", moveSource: "base1_wall_exit_step",
			self: quake.Vec3{-427.875, 70.625, -15.875}, goal: quake.Vec3{-1776, 1544, -55.875},
			waypoint: quake.Vec3{-429.1, 0, -24}, area: 3053,
			movers: []quake.Mover{{Model: 9}, {Model: 10}, {Model: 20}},
		},
		{
			mapName: "base2", destination: "base3", moveSource: "base2_ramp_step",
			self: quake.Vec3{-218, 559.75, -154.625}, goal: quake.Vec3{-140, -784, 8.125},
			waypoint: quake.Vec3{-240, 561.1, -148.3125}, area: 1630,
			movers: []quake.Mover{{Model: 40, Origin: quake.Vec3{450, -958, -18}}, {Model: 7}},
		},
		{
			mapName: "base2", destination: "base3", moveSource: "base2_ramp_step",
			self: quake.Vec3{-240, 559.875, -147.875}, goal: quake.Vec3{-140, -784, 8.125},
			waypoint: quake.Vec3{-240, 566, -136}, area: 1630,
			movers: []quake.Mover{{Model: 40, Origin: quake.Vec3{450, -958, -18}}, {Model: 7}},
		},
		{
			mapName: "base2", destination: "bunk1", moveSource: "base2_ramp_step",
			self: quake.Vec3{-240, 559.875, -147.875}, goal: quake.Vec3{596, -1888, 24.125},
			waypoint: quake.Vec3{-240, 566, -136}, area: 1630,
			movers: []quake.Mover{{Model: 40, Origin: quake.Vec3{450, -958, -18}}, {Model: 7}},
		},
	} {
		t.Run(tc.mapName, func(t *testing.T) {
			aas := filepath.Join(root, "maps", tc.mapName+".aas")
			if _, err := os.Stat(aas); os.IsNotExist(err) {
				t.Skip("requires local BSP/AAS")
			}
			nav, err := quake.LoadAAS(aas)
			if err != nil {
				t.Fatal(err)
			}
			geometry, err := quake.LoadMap(root, tc.mapName)
			if err != nil {
				t.Fatal(err)
			}
			now := time.Now()
			snapshot := quake.Snapshot{Map: tc.mapName, Frame: 100, Self: tc.self, Health: 100,
				Gravity: 800, OnGround: true, Movers: tc.movers}
			planner := Planner{Campaign: true, Nav: nav, hasGoal: true, goalPoint: tc.goal,
				campaignDestination: tc.destination, World: World{
					Map: tc.mapName, Geometry: &geometry, Goal: "reach_level_exit", Snapshot: snapshot,
					Navigation: "ready", Updated: now,
					Route: []quake.Waypoint{{Kind: 2, Position: tc.waypoint, ToArea: tc.area}},
				}}
			move := planner.commandAt(quake.UserCmd{}, now)
			if planner.World.Command.MoveSource != tc.moveSource || move.Forward == 0 && move.Side == 0 {
				t.Fatalf("expected checked movement, got %+v and %+v", move, planner.World.Command)
			}
		})
	}
}
