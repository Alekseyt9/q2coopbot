package bot

import (
	"os"
	"testing"

	"q2coopbot/internal/quake"
)

func TestJail5CollectsKeyBeforeReturning(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/pak0.pak"); os.IsNotExist(err) {
		t.Skip("requires jail5 BSP")
	}
	g, err := quake.LoadMap(root, "jail5")
	if err != nil {
		t.Fatal(err)
	}
	var exit quake.MapExit
	for _, e := range g.Exits() {
		if e.Model == 50 {
			exit = e
		}
	}
	p := Planner{Campaign: true, campaignDestination: "jail3", World: World{
		Geometry: &g, Goal: "reach_level_exit",
		Campaign: &CampaignDecision{State: "collect_jail5_pyramid_key", Exit: &exit},
	}}
	s := quake.Snapshot{Map: "jail5", Self: quake.Vec3{96, -620, 24.125}, OnGround: true, Health: 100}
	cmd := quake.UserCmd{Msec: 100, Yaw: 16384, Forward: -200, Buttons: 1}
	if move := p.guardJail5ReturnExit(s, cmd); move.Forward <= 0 || move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw {
		t.Fatalf("want movement back into prison retaining fire, got %+v", move)
	}
	s.Self = quake.Vec3{96, -487.875, 24.125}
	s.Movers = []quake.Mover{{Model: 58, Solid: 31, SolidKnown: true, Origin: quake.Vec3{0, 0, -122}}}
	if move := p.jail5EntryDoorStep(s, cmd); move.Forward <= 0 || move.Up >= 0 || move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw {
		t.Fatalf("want a crouched step across the lowered door, got %+v", move)
	}
	s.Self = quake.Vec3{96, -429, 30.125}
	if move := p.jail5EntryDoorStep(s, cmd); move.Forward <= 0 || move.Up >= 0 {
		t.Fatalf("want a continued step off the sill, got %+v", move)
	}
	nav, err := quake.LoadAAS(root + "/maps/jail5.aas")
	if err != nil {
		t.Fatal(err)
	}
	p.Nav, p.goalPoint = nav, quake.Vec3{480, 3040, -123.875}
	s.Self = quake.Vec3{96, 269.375, 232.125}
	ride := &elevatorRide{model: 53, exit: quake.Vec3{96, 214, 233}, stage: "landing_unconfirmed"}
	if route, ok := p.jail5KeyLiftLandingRoute(s, ride); !ok || len(route) == 0 {
		t.Fatalf("could not resume the key route from the upper floor: %v", route)
	}
	s.Self = quake.Vec3{99.125, 115.875, 24.125}
	lift := quake.Mover{Model: 53, Solid: 31, SolidKnown: true, Origin: quake.Vec3{0, 0, -22.5}}
	s.Movers = []quake.Mover{lift}
	ride.stage, ride.gate = "wait_bottom", quake.Vec3{96, 103.57, 25}
	model, _ := g.Model(53)
	if move, ok := p.jail5ClearLiftDescent(s, cmd, ride, model, lift); !ok || move.Forward <= 0 || move.Yaw != -16384 {
		t.Fatalf("want a step back clear of the descending platform, got %+v and %t", move, ok)
	}
	p.World.Campaign.State = "approach_exit"
	s.Self = quake.Vec3{96, -620, 24.125}
	if move := p.guardJail5ReturnExit(s, cmd); move != cmd {
		t.Fatal("blocked the intended return after collecting the key")
	}
}
