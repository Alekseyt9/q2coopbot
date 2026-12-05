package bot

import (
	"os"
	"path/filepath"
	"testing"

	"q2coopbot/internal/quake"
)

func TestCampaignKeepsPrisonersOutOfCombatTargets(t *testing.T) {
	prisoner := quake.Object{ID: 146, Class: "monster_insane"}
	hostile := quake.Object{ID: 339, Class: "monster_berserk"}
	s := quake.Snapshot{Map: "jail3", Health: 100,
		Enemies: []quake.Object{prisoner, hostile}, CollisionBodies: []quake.Object{prisoner}}
	p := Planner{Campaign: true}
	p.update(s, t.TempDir())
	got := p.World.Snapshot
	if len(got.Enemies) != 1 || got.Enemies[0].ID != hostile.ID {
		t.Fatalf("unexpected combat targets: %v", got.Enemies)
	}
	if len(got.CollisionBodies) != 1 || got.CollisionBodies[0].ID != prisoner.ID || s.Enemies[0].ID != prisoner.ID {
		t.Fatal("filter must preserve collision bodies and the input snapshot")
	}
}

func TestJail3CollectsRedKeyBeforeLaserSwitchTrip(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/jail3.aas"); os.IsNotExist(err) {
		t.Skip("requires jail3 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "jail3")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(root + "/maps/jail3.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "jail3", Self: quake.Vec3{-384, 200, 840.125}, Health: 100, InventoryKnown: true}
	p := Planner{Campaign: true, CampaignRoute: []string{"jail3", "jail2", "jail3", "jail5"}, Nav: nav,
		World: World{Geometry: &g}}
	goal, ok := p.campaignGoal(s)
	if !ok || p.World.Campaign.State != "collect_jail3_red_key" || goal != (quake.Vec3{-384, 240, 852.125}) {
		t.Fatalf("expected the native red key before returning, got %v and %+v", goal, p.World.Campaign)
	}
	s.Inventory = []quake.InventoryItem{{Name: "Red Key", Count: 1}}
	if _, ok := p.campaignGoal(s); !ok || p.World.Campaign.State != "approach_exit" || p.campaignDestination != "jail2" {
		t.Fatalf("expected return to jail2 with the red key, got %+v", p.World.Campaign)
	}
}

func TestJail3YellowLasersRequireSwitchEvidence(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/jail3.aas"); os.IsNotExist(err) {
		t.Skip("requires jail3 BSP/AAS")
	}
	p := Planner{Campaign: true, jail2YellowSwitchPressed: true, World: World{Map: "jail2"}}
	p.setMap("", root)
	p.setMap("jail3", root)
	s := quake.Snapshot{Map: "jail3", Frame: 10, Beams: []quake.BeamObservation{{ID: 9, Origin: quake.Vec3{-1492, -468, 834}}}}
	from, to := quake.Vec3{-1554.625, -512.375, 840.125}, quake.Vec3{-1554.625, -446, 840.125}
	p.observeLasers(quake.Snapshot{}, s)
	if !p.jail2YellowSwitchPressed || !p.World.Geometry.LaserMoveHazardExcept(from, to, p.laserOffOrigins(s.Frame)) {
		t.Fatal("signon should preserve switch evidence while a startup beam remains hazardous")
	}
	previous := s
	s.Frame, s.Beams = 25, nil
	p.observeLasers(previous, s)
	if !p.World.Geometry.LaserMoveHazard(from, to) || p.World.Geometry.LaserMoveHazardExcept(from, to, p.laserOffOrigins(s.Frame)) {
		t.Fatal("the switch must clear the authored west passage after returning from jail2")
	}
	previous = s
	s.Frame++
	s.Beams = []quake.BeamObservation{{ID: 9, Origin: quake.Vec3{-1492, -468, 834}}}
	p.observeLasers(previous, s)
	if p.jail2YellowSwitchPressed || !p.World.Geometry.LaserMoveHazardExcept(from, to, p.laserOffOrigins(s.Frame)) {
		t.Fatal("an observed live beam must invalidate the switch evidence")
	}
}

func TestJail5CollectsPyramidKeyBeforeReturning(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/jail5.aas"); os.IsNotExist(err) {
		t.Skip("requires jail5 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "jail5")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(root + "/maps/jail5.aas")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "jail5", Self: quake.Vec3{96, -504, 34}, Health: 100, InventoryKnown: true}
	p := Planner{Campaign: true, CampaignRoute: []string{"jail5", "jail3"}, Nav: nav, World: World{Geometry: &g}}
	goal, ok := p.campaignGoal(s)
	if !ok || p.World.Campaign.State != "collect_jail5_pyramid_key" || goal[0] != 480 || goal[1] != 3040 ||
		!g.PlayerMoveClear(goal, goal) || nav.ExactAreaFor(goal) <= 0 {
		t.Fatalf("expected the native Pyramid Key pickup point, got %v and %+v", goal, p.World.Campaign)
	}
	s.Inventory = []quake.InventoryItem{{Name: "Pyramid Key", Count: 1}}
	s.Self = goal
	if goal, ok = p.campaignGoal(s); !ok || p.World.Campaign.State != "approach_exit" || p.World.Campaign.Exit.Destination != "jail3$jail5" {
		t.Fatalf("expected the jail3 return after inventory confirms pickup, got %v and %+v", goal, p.World.Campaign)
	}
	if _, ok := nav.Route(s.Self, goal); !ok {
		t.Fatalf("the return contact must be reachable from the key, got %v", goal)
	}
}

func TestJail3SecurityExitRoutesFromJail2Arrival(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	geometry, err := quake.LoadMap(root, "jail3")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(filepath.Join(root, "maps", "jail3.aas"))
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{
		Nav: nav, World: World{Geometry: &geometry},
		Campaign: true, CampaignRoute: []string{"jail3", "security"},
	}
	s := quake.Snapshot{Map: "jail3", Self: quake.Vec3{-832, -1640, 840.125}, Health: 100, OnGround: true}
	goal, ok := p.campaignGoal(s)
	if !ok {
		t.Fatal("expected a campaign goal")
	}
	if route, reachable := nav.Route(s.Self, goal); !reachable || len(route) == 0 {
		t.Fatalf("no route from jail2 arrival to security contact %v", goal)
	}
}

func TestJail3ReturnGuardKeepsAimAndAttack(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "jail3")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{Campaign: true, campaignDestination: "security", World: World{Geometry: &g}}
	s := quake.Snapshot{Map: "jail3", Self: quake.Vec3{-822.5, -1726.125, 840.125}, Health: 94, OnGround: true,
		SelfVelocity: quake.Vec3{-20, -145, 0}}
	cmd := quake.UserCmd{Yaw: 16384, Pitch: 950, Forward: -190, Buttons: 1, Msec: 100}
	move := p.guardJail3ReturnExit(s, cmd)
	if move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch || move.Buttons != cmd.Buttons || move.Forward <= 0 {
		t.Fatalf("expected a step away from the trigger with the shot intact: %+v", move)
	}
	if next := p.guardJail3ReturnExit(s, move); next != move {
		t.Fatalf("guard changed a command already moving into the corridor: %+v", next)
	}
	p.campaignDestination = "jail5"
	if got := p.guardJail3ReturnExit(s, cmd); got != move {
		t.Fatal("the jail5 leg must also avoid the jail2 return trigger")
	}
	p.campaignDestination = "jail2"
	if got := p.guardJail3ReturnExit(s, cmd); got != cmd {
		t.Fatal("guard blocked an intentional return to jail2")
	}
}

func TestJail3GalleryCornerUsesSupportedDiagonal(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "jail3")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{Campaign: true, campaignDestination: "security",
		World: World{Geometry: &g, Goal: "reach_level_exit"}}
	s := quake.Snapshot{Map: "jail3", Self: quake.Vec3{-890.625, -937.25, 912.125}, Health: 100, OnGround: true}
	move, ok := p.jail3GalleryCorner(s, quake.UserCmd{Msec: 100, Up: 200})
	if !ok || move.Yaw != 8192 || move.Forward <= 0 || move.Up != 0 ||
		p.World.Command.MoveSource != "jail3_gallery_corner" {
		t.Fatalf("want supported diagonal out of gallery corner, got %+v (accepted=%t)", move, ok)
	}
	for _, trial := range []struct {
		self quake.Vec3
		yaw  int16
	}{
		{quake.Vec3{-767.5, -935.875, 912.125}, -32768},
		{quake.Vec3{-665.875, -653.125, 792.125}, 0},
	} {
		s.Self = trial.self
		move, ok := p.jail3GalleryCorner(s, quake.UserCmd{Msec: 100, Up: 200})
		if !ok || move.Yaw != trial.yaw || move.Forward <= 0 || move.Up != 0 {
			t.Fatalf("want supported stair movement from %v, got %+v (accepted=%t)", trial.self, move, ok)
		}
	}
	for _, trial := range []struct {
		self        quake.Vec3
		destination string
		state       string
	}{
		{quake.Vec3{-847.375, -746.625, 872.125}, "jail2", "collect_jail3_red_key"},
		{quake.Vec3{-407.625, -363, 800.125}, "jail2", "approach_exit"},
		{quake.Vec3{-910.375, -987.5, 886.875}, "jail5", "approach_exit"},
	} {
		s.Self = trial.self
		p.campaignDestination = trial.destination
		p.World.Campaign = &CampaignDecision{State: trial.state}
		move, ok := p.jail3GalleryCorner(s, quake.UserCmd{Msec: 100, Up: 200})
		if !ok || move.Forward <= 0 || move.Up != 0 {
			t.Fatalf("want a grounded gallery step toward %s from %v, got %+v and %t", trial.destination, trial.self, move, ok)
		}
	}
}

func TestJail3SupportedStairStepChecksLanding(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "jail3")
	if err != nil {
		t.Fatal(err)
	}
	target := quake.Vec3{-512, -268, 728}
	p := Planner{Campaign: true, campaignDestination: "security",
		World: World{Geometry: &g, Goal: "reach_level_exit", Route: []quake.Waypoint{{Position: target, Kind: 2}}}}
	s := quake.Snapshot{Map: "jail3", Self: quake.Vec3{-512.75, -278.25, 744.125}, Health: 100, OnGround: true}
	move, ok := p.jail3SupportedStairStep(s, quake.UserCmd{Msec: 100}, target)
	if !ok || move.Forward <= 0 || move.Up != 0 {
		t.Fatalf("expected a grounded step onto the next tread, got %+v and %t", move, ok)
	}
	target[2] = s.Self[2] - 64
	if _, ok := p.jail3SupportedStairStep(s, quake.UserCmd{Msec: 100}, target); ok {
		t.Fatal("accepted a drop beyond the stair step height")
	}
	p.campaignDestination = "jail2"
	p.World.Campaign = &CampaignDecision{State: "collect_jail3_red_key"}
	s.Self = quake.Vec3{-837.375, -771.625, 888.125}
	target = quake.Vec3{-832, -760.9, 888}
	p.World.Route[0].Position = target
	if _, ok := p.jail3SupportedStairStep(s, quake.UserCmd{Msec: 100}, target); !ok {
		t.Fatal("rejected the gallery stair on the route to the red key")
	}
}

func TestJail3ReturnStepsAroundInmateWithoutFiring(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "jail3")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{Campaign: true, campaignDestination: "jail2", World: World{
		Geometry: &g, Goal: "reach_level_exit", Campaign: &CampaignDecision{State: "approach_exit"},
	}}
	s := quake.Snapshot{Map: "jail3", Self: quake.Vec3{-829.125, -1371.375, 840.125}, Health: 100, OnGround: true,
		CollisionBodies: []quake.Object{{ModelPath: "models/monsters/insane/tris.md2", Origin: quake.Vec3{-832, -1403.375, 840}, Solid: 8290}},
	}
	move, ok := p.jail3BypassInmate(s, quake.UserCmd{Msec: 100})
	if !ok || move.Buttons&1 != 0 || move.Up != 0 || p.World.Command.MoveSource != "jail3_bypass_inmate" {
		t.Fatalf("want a grounded bypass without firing, got %+v and %t", move, ok)
	}
	p.World.Campaign.State = "collect_jail3_red_key"
	if _, ok := p.jail3BypassInmate(s, quake.UserCmd{Msec: 100}); ok {
		t.Fatal("southbound bypass activated during northbound key collection")
	}
}
