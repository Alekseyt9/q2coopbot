package bot

import (
	"os"
	"path/filepath"
	"testing"

	"q2coopbot/internal/quake"
)

func TestBase3CampaignUsesBlueKeyBeforeExit(t *testing.T) {
	assets := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	aas := filepath.Join(assets, "maps", "base3.aas")
	if _, err := os.Stat(aas); os.IsNotExist(err) {
		t.Skip("requires base3 BSP/AAS")
	}
	nav, err := quake.LoadAAS(aas)
	if err != nil {
		t.Fatal(err)
	}
	geometry, err := quake.LoadMap(assets, "base3")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{Campaign: true, CampaignRoute: []string{"base3", "base2"}, Nav: nav,
		World: World{Geometry: &geometry}}
	s := quake.Snapshot{Map: "base3", Self: quake.Vec3{1720, 1412, -807.875}, Health: 100, InventoryKnown: true}
	point, ok := p.campaignGoal(s)
	if !ok || p.World.Campaign.State != "collect_base3_blue_key" {
		t.Fatalf("expected blue key objective, got %v %+v", point, p.World.Campaign)
	}
	if _, reachable := nav.Route(s.Self, point); !reachable {
		t.Fatalf("blue key at %v is unreachable from the entrance", point)
	}
	s.Inventory = []quake.InventoryItem{{Name: "Blue Key", Count: 1}}
	if _, ok := p.campaignGoal(s); !ok || p.World.Campaign.State != "activate_base3_key_gate" {
		t.Fatalf("expected gate objective, got %+v", p.World.Campaign)
	}
	s.Inventory = nil
	s.Self = quake.Vec3{1586.5, 326.625, -463.875}
	s.Movers = []quake.Mover{{Model: 43, Origin: quake.Vec3{0, -120, 0}}}
	point, ok = p.campaignGoal(s)
	if !ok || p.World.Campaign.State != "approach_exit" {
		t.Fatalf("expected exit objective after gate opened, got %+v", p.World.Campaign)
	}
	exit := p.World.Campaign.Exit
	if point[0]+16 <= exit.Min[0] || point[0] >= exit.Center[0] || nav.ExactAreaFor(point) <= 0 {
		t.Fatalf("expected a standing contact west of the trigger center, got %v", point)
	}
	route, reachable := nav.Route(s.Self, point)
	usesLift := false
	for _, waypoint := range route {
		usesLift = usesLift || waypoint.Model == 41 && waypoint.ElevatorPhase == "board"
	}
	if !reachable || !usesLift {
		t.Fatalf("expected the authored lift route from the key gate to %v, got %v", point, route)
	}

	s.Self = quake.Vec3{1490, 150.625, -487.875}
	s.OnGround, s.PMStateKnown, s.PMFlags, s.Gravity = true, true, 4, 800
	s.DeltaAngles[1] = -32768
	if p.World.Route, reachable = nav.Route(s.Self, point); !reachable {
		t.Fatal("expected the approach route after the fight below the gate")
	}
	cmd := quake.UserCmd{Yaw: 13052, Msec: 100, Buttons: 1}
	move, ok := p.base3GateApproachStep(s, cmd, p.World.Route[0].Position)
	if !ok || move.Forward == 0 && move.Side == 0 || move.Buttons != cmd.Buttons || move.Yaw != cmd.Yaw {
		t.Fatalf("expected a short step preserving the original shot, got %+v and %t", move, ok)
	}
	s.Self = quake.Vec3{1507.125, 528.75, -447.875}
	s.DeltaAngles = [3]int16{}
	p.World.Route = []quake.Waypoint{
		{Position: quake.Vec3{1920, 661.1, -464}, Kind: 2, ToArea: 885},
		{Position: quake.Vec3{1920, 666, -463.875}, Kind: 2, ToArea: 885},
	}
	cmd.Yaw = 0
	move, ok = p.base3GateApproachStep(s, cmd, p.World.Route[0].Position)
	if !ok || move.Forward != 0 || move.Side >= 0 || move.Buttons != cmd.Buttons {
		t.Fatalf("expected a checked northward step off the raised edge, got %+v and %t", move, ok)
	}
	s.Self = quake.Vec3{1119, 1476, -807.875}
	s.Movers = []quake.Mover{{ID: 244, Model: 23, Solid: 31, SolidKnown: true}}
	p.World.Route = []quake.Waypoint{{Position: quake.Vec3{1118.9, 1364, -808}, ToArea: 523, Kind: 2}}
	move, ok = p.base3KeyHallCorner(s, cmd)
	if !ok || move.Forward <= 0 || move.Buttons != cmd.Buttons {
		t.Fatalf("expected to rejoin the exit route after respawning with the gate already open, got %+v and %t", move, ok)
	}

	s.Self, s.Health, s.Movers = quake.Vec3{1443.875, 1399.75, -807.625}, 24, nil
	p.World.Snapshot, p.World.Goal = s, "reach_level_exit"
	p.goalPoint = quake.Vec3{-416, -312, -327.625}
	p.World.Route = []quake.Waypoint{
		{Kind: 7, ToArea: 490, Position: quake.Vec3{1441, 1371, -780}},
		{Kind: 7, ToArea: 490, Position: quake.Vec3{1439, 1371, -840}},
	}
	if !p.planBase3EntryWalkOff(s) || p.jump == nil || p.jump.landing[0] >= s.Self[0] || p.jump.expectedDamage != 0 {
		t.Fatalf("expected a verified westward descent from the entrance shelf, got %+v", p.jump)
	}
}

func TestBase3BlasterCorrectionUsesVisibleTarget(t *testing.T) {
	assets := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	if _, err := os.Stat(filepath.Join(assets, "maps", "base3.aas")); os.IsNotExist(err) {
		t.Skip("requires base3 BSP")
	}
	geometry, err := quake.LoadMap(assets, "base3")
	if err != nil {
		t.Fatal(err)
	}
	clear := true
	target := quake.Object{ID: 365, Class: "monster_infantry", Origin: quake.Vec3{873.375, 741.75, -807.875},
		Solid: 8290, ClearShot: &clear}
	s := quake.Snapshot{Map: "base3", Frame: 144, Self: quake.Vec3{891.625, 1367.25, -807.875},
		Health: 100, Weapon: "Blaster", OnGround: true, DeltaAngles: [3]int16{0, -32768},
		Movers: []quake.Mover{{ID: 245, Model: 23, Solid: 31, SolidKnown: true}}, Enemies: []quake.Object{target}}
	p := Planner{World: World{Geometry: &geometry, Snapshot: s, Campaign: &CampaignDecision{State: "collect_base3_blue_key"}}}
	cmd := quake.UserCmd{Pitch: 699, Yaw: 16403, Forward: -70, Side: 98, Buttons: 1, Msec: 100}
	distance := quake.Distance(s.Self, target.AimPoint())
	if clearBase3Bolt(&geometry, s, cmd, distance) {
		t.Fatal("original blaster launch no longer reproduces the obstruction")
	}
	corrected, ok := p.base3BlasterAim(s, target.ID, cmd)
	if !ok || !clearBase3Bolt(&geometry, s, corrected, distance) || corrected.Buttons != cmd.Buttons ||
		corrected.Forward == 0 && corrected.Side == 0 {
		t.Fatalf("expected corrected launch while moving and firing, got %+v and %t", corrected, ok)
	}
	clear = false
	if got, ok := p.base3BlasterAim(s, target.ID, cmd); ok || got != cmd {
		t.Fatalf("occluded target attracted an aim correction: %+v", got)
	}
}

func TestBase3KeyStairBrakeKeepsFiring(t *testing.T) {
	assets := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	if _, err := os.Stat(filepath.Join(assets, "maps", "base3.aas")); os.IsNotExist(err) {
		t.Skip("requires base3 BSP")
	}
	g, err := quake.LoadMap(assets, "base3")
	if err != nil {
		t.Fatal(err)
	}
	// Native frame immediately before falling two floors during combat.
	s := quake.Snapshot{Map: "base3", Self: quake.Vec3{113.375, 416, -615.875}, OnGround: true,
		Health: 67, SelfVelocity: quake.Vec3{-193.625, 1, 0}, DeltaAngles: [3]int16{0, -32768}}
	p := Planner{World: World{Geometry: &g, Snapshot: s, Campaign: &CampaignDecision{State: "collect_base3_blue_key"}}}
	cmd := quake.UserCmd{Pitch: -1291, Yaw: 19725, Forward: -90, Side: -258, Buttons: 1, Msec: 100}
	got := p.base3KeyLedgeBrake(s, cmd)
	if got == cmd || got.Pitch != cmd.Pitch || got.Yaw != cmd.Yaw || got.Buttons != cmd.Buttons ||
		p.World.Command.MoveSource != "base3_key_ledge_brake" {
		t.Fatalf("expected a supported step with the original shot, got %+v", got)
	}
	p.World.Campaign.State = "approach_exit"
	if got := p.base3KeyLedgeBrake(s, cmd); got != cmd {
		t.Fatalf("stair brake changed a command outside the key objective: %+v", got)
	}
	s.Self = quake.Vec3{573, -804.5, -471.875}
	s.SelfVelocity = quake.Vec3{44.25, -92.625, 0}
	s.DeltaAngles = [3]int16{0, 31814}
	s.Ducked = true
	p.World.Snapshot = s
	p.World.Campaign.State = "collect_base3_blue_key"
	cmd = quake.UserCmd{Pitch: 2490, Yaw: -16814, Forward: -220, Side: 289, Msec: 100}
	if got := p.base3KeyLedgeBrake(s, cmd); got == cmd || got.Pitch != cmd.Pitch || got.Yaw != cmd.Yaw || got.Buttons != cmd.Buttons {
		t.Fatalf("expected braking before momentum carries the bot into the lower room, got %+v", got)
	}
	s.Self = quake.Vec3{722.125, -632.625, -231.875}
	s.SelfVelocity = quake.Vec3{-53.5, -248.25, 0}
	s.DeltaAngles = [3]int16{0, 2994}
	s.Ducked = false
	p.World.Snapshot = s
	p.World.Campaign.State = "activate_base3_key_gate"
	cmd = quake.UserCmd{Pitch: 45, Yaw: 12308, Forward: -193, Side: -121, Buttons: 1, Msec: 100}
	if got := p.base3KeyLedgeBrake(s, cmd); got == cmd || got.Pitch != cmd.Pitch || got.Yaw != cmd.Yaw || got.Buttons != cmd.Buttons {
		t.Fatalf("expected braking on the upper deck while taking the key to the gate, got %+v", got)
	}
	s.Self = quake.Vec3{872, -1026, -471.875}
	s.SelfVelocity = quake.Vec3{-226.125, 132.5, 0}
	s.DeltaAngles = [3]int16{0, -32768}
	p.World.Snapshot = s
	p.World.Campaign.State = "collect_base3_blue_key"
	cmd = quake.UserCmd{Pitch: -33, Yaw: -23924, Forward: -89, Side: -360, Buttons: 1, Msec: 100}
	if got := p.base3KeyLedgeBrake(s, cmd); got == cmd || got.Pitch != cmd.Pitch || got.Yaw != cmd.Yaw || got.Buttons != cmd.Buttons {
		t.Fatalf("expected braking before the south lip while retaining the shot, got %+v", got)
	}
}

func TestBase3KeyLiftConfirmsActualDeck(t *testing.T) {
	assets := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	aas := filepath.Join(assets, "maps", "base3.aas")
	if _, err := os.Stat(aas); os.IsNotExist(err) {
		t.Skip("requires base3 BSP/AAS")
	}
	nav, err := quake.LoadAAS(aas)
	if err != nil {
		t.Fatal(err)
	}
	g, err := quake.LoadMap(assets, "base3")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base3", Self: quake.Vec3{832.875, 189.625, -231.875}, OnGround: true, Health: 66}
	p := Planner{Nav: nav, goalPoint: quake.Vec3{-416, -312, -327.625},
		World: World{Geometry: &g, Snapshot: s, Campaign: &CampaignDecision{State: "collect_base3_blue_key"}}}
	ride := &elevatorRide{model: 37, exit: quake.Vec3{832, 267, -161}, stage: "landing_unconfirmed"}
	if route, ok := p.base3KeyLiftLandingRoute(s, ride); !ok || len(route) == 0 {
		t.Fatalf("expected a route from the grounded deck")
	}
	s.Self = quake.Vec3{830.75, 366, -231.875}
	if _, ok := p.base3KeyLiftLandingRoute(s, ride); ok {
		t.Fatal("accepted the platform as the static deck")
	}
}

func TestBase3KeyRejoinsUpperDeckAfterCombat(t *testing.T) {
	assets := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	aas := filepath.Join(assets, "maps", "base3.aas")
	if _, err := os.Stat(aas); os.IsNotExist(err) {
		t.Skip("requires base3 BSP/AAS")
	}
	nav, err := quake.LoadAAS(aas)
	if err != nil {
		t.Fatal(err)
	}
	g, err := quake.LoadMap(assets, "base3")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base3", Self: quake.Vec3{304.5, -304.625, -231.875}, OnGround: true, Health: 100}
	p := Planner{Nav: nav, routeKnown: true, goalPoint: quake.Vec3{-416, -312, -327.625}, World: World{
		Geometry: &g, Snapshot: s, Campaign: &CampaignDecision{State: "collect_base3_blue_key"},
		Route: []quake.Waypoint{{Position: quake.Vec3{335.1, -288, -488}, Kind: 2, ToArea: 3214}}}}
	cmd := quake.UserCmd{Msec: 100}
	if got, ok := p.rejoinBase3KeyDeck(s, cmd); !ok || got.Side <= 0 || got.Up != 0 || p.routeKnown {
		t.Fatalf("expected a supported step and replanning from the upper deck, got %+v", got)
	}
}

func TestBase3KeyMovesThroughShallowWaterAtSwimReach(t *testing.T) {
	assets := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	if _, err := os.Stat(filepath.Join(assets, "maps", "base3.aas")); os.IsNotExist(err) {
		t.Skip("requires base3 BSP")
	}
	g, err := quake.LoadMap(assets, "base3")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base3", Self: quake.Vec3{975.75, 947.125, -871.875}, OnGround: true,
		Health: 67, Movers: []quake.Mover{{ID: 245, Model: 23, Solid: 31, SolidKnown: true}}}
	p := Planner{World: World{Geometry: &g, Snapshot: s, Campaign: &CampaignDecision{State: "collect_base3_blue_key"},
		Route: []quake.Waypoint{{Position: quake.Vec3{975, 929, -880}, Kind: 8, ToArea: 1114}}}}
	cmd := quake.UserCmd{Msec: 100}
	if got, ok := p.base3KeyShallowWater(s, cmd); !ok || got.Forward >= 0 || got.Side >= 0 || got.Up != 0 {
		t.Fatalf("expected a checked west-north wading command, got %+v", got)
	}
	p.World.Route[0].ToArea = 523
	if _, ok := p.base3KeyShallowWater(s, cmd); ok {
		t.Fatal("applied the water corridor detour to an unrelated reach")
	}
}

func TestBase3BlueKeyPlatformExit(t *testing.T) {
	assets := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	aas := filepath.Join(assets, "maps", "base3.aas")
	if _, err := os.Stat(aas); os.IsNotExist(err) {
		t.Skip("requires base3 BSP/AAS")
	}
	nav, err := quake.LoadAAS(aas)
	if err != nil {
		t.Fatal(err)
	}
	g, err := quake.LoadMap(assets, "base3")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base3", Self: quake.Vec3{-417, -313, -261.875}, OnGround: true, Health: 52,
		Movers: []quake.Mover{{ID: 20, Model: 20, Origin: quake.Vec3{0, 0, 50}, Solid: 31, SolidKnown: true}}}
	p := Planner{Nav: nav, goalPoint: quake.Vec3{1588, 368, -463.875}, World: World{
		Geometry: &g, Navigation: "unreachable", Campaign: &CampaignDecision{State: "activate_base3_key_gate"}}}
	cmd := quake.UserCmd{Msec: 100}
	if got, ok := p.leaveBase3KeyPlatform(s, cmd); !ok || got.Side <= 0 || got.Up != 0 {
		t.Fatalf("expected a walking step south from the raised key platform, got %+v", got)
	}
	s.Movers[0].Origin[2] = 45
	if _, ok := p.leaveBase3KeyPlatform(s, cmd); ok {
		t.Fatal("moved off the platform before the upper stop")
	}
}

func TestBase3ReturnLiftClearsUpperStop(t *testing.T) {
	assets := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	if _, err := os.Stat(filepath.Join(assets, "maps", "base3.aas")); os.IsNotExist(err) {
		t.Skip("requires base3 BSP")
	}
	g, err := quake.LoadMap(assets, "base3")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base3", Self: quake.Vec3{835.375, 289, -231.875}, OnGround: true, Health: 71,
		Movers: []quake.Mover{{ID: 37, Model: 37, Solid: 31, SolidKnown: true}}}
	p := Planner{routeKnown: true, World: World{Geometry: &g,
		Campaign: &CampaignDecision{State: "activate_base3_key_gate"},
		Route:    []quake.Waypoint{{Position: quake.Vec3{832, 287.9, -432}, Kind: 2, ToArea: 1734}}}}
	cmd := quake.UserCmd{Msec: 100}
	if got, ok := p.leaveBase3ReturnLift(s, cmd); !ok || got.Side <= 0 || p.routeKnown {
		t.Fatalf("expected a short step onto the upper landing, got %+v", got)
	}
}

func TestBase3KeyRouteTriggersGunnerThenApproachesButton(t *testing.T) {
	assets := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	aas := filepath.Join(assets, "maps", "base3.aas")
	if _, err := os.Stat(aas); os.IsNotExist(err) {
		t.Skip("requires base3 BSP/AAS")
	}
	nav, err := quake.LoadAAS(aas)
	if err != nil {
		t.Fatal(err)
	}
	g, err := quake.LoadMap(assets, "base3")
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base3", Frame: 530, Self: quake.Vec3{-317.625, -431.25, -279.875},
		OnGround: true, Health: 65, InventoryKnown: true,
		Movers: []quake.Mover{{Model: 45, Solid: 31, SolidKnown: true}, {Model: 21, Solid: 31, SolidKnown: true}}}
	p := Planner{Nav: nav, World: World{Geometry: &g}}
	goal, state, ok := p.base3ProgressGoal(s)
	if !ok || state != "clear_base3_key_lasers" || goal[1] < -680 || goal[1] > -672 {
		t.Fatalf("expected a safe touch route to the gunner trigger, got %v %q %t", goal, state, ok)
	}
	if d := p.base3KeyButtonDependency(s); d != nil {
		t.Fatal("sent the bot across active lasers to the key button")
	}
	p.laserEvidence = map[quake.Vec3]*laserMemory{
		base3KeyLaserOrigins[0]: {offReason: "base3_key_gunner_defeated"},
		base3KeyLaserOrigins[1]: {offReason: "base3_key_gunner_defeated"},
	}
	if d := p.base3KeyButtonDependency(s); d == nil || d.DoorModel != 21 || d.Activation.Trigger.Model != 45 {
		t.Fatalf("expected the native key button after clearing the lasers, got %+v", d)
	}
	s.Movers[0].Origin[1] = 10
	if d := p.base3KeyButtonDependency(s); d != nil {
		t.Fatal("tried to press the already moved key button")
	}
}
