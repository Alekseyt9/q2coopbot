package bot

import (
	"os"
	"testing"

	"q2coopbot/internal/quake"
)

func TestBase2ShuttleCrouchRimRecoversWithoutFlag(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/base2.aas"); os.IsNotExist(err) {
		t.Skip("requires base2 BSP")
	}
	g, err := quake.LoadMap(root, "base2")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("Q2_BASE2_SHUTTLE_WALL_RECOVERY", "")
	s := quake.Snapshot{Map: "base2", Frame: 3128, Self: quake.Vec3{289.375, -924.125, 24.125},
		Health: 25, Gravity: 800, Ducked: true, OnGround: true, PMStateKnown: true, PMFlags: 5}
	p := Planner{World: World{Geometry: &g, Snapshot: s, Goal: "reach_level_exit",
		Campaign: &CampaignDecision{State: "release_base2_shuttle_doors"},
		Route:    []quake.Waypoint{{Kind: 2, ToArea: 2569, Position: quake.Vec3{288.9, -710, 24}}},
		Command:  CommandDecision{MoveLimitReason: "static_hull_blocked"}}}
	c := Client{planner: &p}
	cmd := quake.UserCmd{Msec: 100, Yaw: 16384, Buttons: 1}
	for range 4 {
		if got := c.recoverBase2ShuttleWall(cmd); got != cmd {
			t.Fatalf("recovery triggered before the obstruction was persistent: %+v", got)
		}
		p.World.Snapshot.Frame++
	}
	move := c.recoverBase2ShuttleWall(cmd)
	if move.Up >= 0 || move.Forward <= 0 || move.Yaw != cmd.Yaw || move.Buttons != cmd.Buttons ||
		p.World.Command.MoveSource != "campaign_wall_recovery" {
		t.Fatalf("want a crouched move along the rim with aim and fire preserved, got %+v", move)
	}
}
