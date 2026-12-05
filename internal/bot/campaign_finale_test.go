package bot

import (
	"os"
	"path/filepath"
	"testing"

	"q2coopbot/internal/quake"
)

func TestBoss2CoverWaitHoldsViewOnlyWithoutAShotOrVisibleThreat(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "boss2")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("Q2_BOSS2_STEADY_COVER_AIM", "1")
	for _, trial := range []struct {
		name                string
		visible, fire, hold bool
	}{
		{"hidden_wait", false, false, true},
		{"visible_target", true, false, false},
		{"shooting", false, true, false},
	} {
		t.Run(trial.name, func(t *testing.T) {
			s := quake.Snapshot{Map: "boss2", Health: 80, OnGround: true, Frame: 101,
				ViewAngles: [3]int16{100, 500, 60}, DeltaAngles: [3]int16{20, -40, 0},
				Enemies: []quake.Object{{ModelPath: boss2MakronModel, ClearShot: &trial.visible}}}
			p := Planner{Campaign: true, World: World{Geometry: &g},
				boss2Cover: &boss2CoverRun{point: s.Self, started: 100}}
			cmd := quake.UserCmd{Pitch: -500, Yaw: -1000, Forward: 240, Msec: 100}
			if trial.fire {
				cmd.Buttons = 1
			}
			move, ok := p.boss2CoverMove(s, cmd)
			if trial.visible {
				if ok || move != cmd {
					t.Fatalf("the visible threat should end this cover wait: %+v, %v", move, ok)
				}
				return
			}
			if !ok || move.Forward != 0 || move.Buttons != cmd.Buttons {
				t.Fatalf("unexpected cover command %+v, %v", move, ok)
			}
			if trial.hold {
				if move.Pitch != 80 || move.Yaw != 540 || move.Roll != 60 {
					t.Fatalf("wanted to hold the observed view, got %+v", move)
				}
			} else if move.Pitch != cmd.Pitch || move.Yaw != cmd.Yaw {
				t.Fatalf("wanted original aim, got %+v", move)
			}
		})
	}
}

func TestBoss2BFGWallImpactHasTwoDamagePhases(t *testing.T) {
	if boss2BFGDamage(70, boss2BFGImpact) <= boss2BFGDamage(70, boss2BFGFlight) {
		t.Fatal("the core splash must outweigh a flying beam at the same distance")
	}
	if boss2BFGDamage(140, boss2BFGImpact) != 0 || boss2BFGDamage(140, boss2BFGExplosion) <= 0 {
		t.Fatal("the delayed explosion reaches past the core splash")
	}
	if boss2BFGDamage(300, boss2BFGExplosion) != 0 {
		t.Fatal("the wider blast must stop at its radius")
	}
}

func TestBoss2SouthLaneBypassesBlockedWaypoint(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "boss2")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{World: World{Geometry: &g, Route: []quake.Waypoint{
		{Position: quake.Vec3{-270.9, -821.588, 152}, Kind: 2, ToArea: 543},
	}}}
	s := quake.Snapshot{Self: quake.Vec3{-270.125, -593.25, 158.75}}
	cmd := quake.UserCmd{Forward: 400, Yaw: -16419, Msec: 100}
	move, ok := p.boss2SouthLaneMove(s, cmd, true)
	if !ok || move.Yaw != cmd.Yaw || p.World.Command.MoveSource != "boss2_rejoin_south_lane" {
		t.Fatalf("wanted a supported detour west with preserved aim, got %+v, %v", move, ok)
	}
	s.Self = quake.Vec3{-310, -600, 152.125}
	if _, ok := p.boss2SouthLaneMove(s, cmd, true); ok {
		t.Fatal("wanted the clear route segment to take over")
	}
}

func TestBoss2BFGFlightCanHitBetweenSamples(t *testing.T) {
	player := quake.Vec3{100, 100, 100}
	from, to := quake.Vec3{112, 82, 130}, quake.Vec3{112, 112, 130}
	if quake.Distance(to, quake.Vec3{100, 100, 104}) <= 28 {
		t.Fatal("fixture must lie outside the previous endpoint threshold")
	}
	if !quake.ProjectileCrossesPlayerHull(from, to, player, false) {
		t.Fatal("standing player should take a direct blast")
	}
	if quake.ProjectileCrossesPlayerHull(from, to, player, true) {
		t.Fatal("orb should pass above the ducked hull")
	}
}

func TestBoss2BFGDirectContactChecksAdjacentTicks(t *testing.T) {
	path := []boss2BFGSample{
		{from: quake.Vec3{80, 0, 0}, point: quake.Vec3{50, 0, 0}},
		{from: quake.Vec3{50, 0, 0}, point: quake.Vec3{20, 0, 0}},
		{from: quake.Vec3{20, 0, 0}, point: quake.Vec3{-10, 0, 0}},
		{point: quake.Vec3{0, 0, 0}, phase: boss2BFGExplosion},
	}
	if boss2BFGDirectContactNearTick(path, 0, quake.Vec3{}, false) {
		t.Fatal("contact outside the one-tick allowance must not be flagged")
	}
	if !boss2BFGDirectContactNearTick(path, 1, quake.Vec3{}, false) {
		t.Fatal("contact one tick early or late must remain a direct-hit risk")
	}
	if boss2BFGDirectContactNearTick(path[3:], 0, quake.Vec3{}, false) {
		t.Fatal("the resulting explosion is scored separately from direct contact")
	}
}

func TestBoss2SlugReserveOverridesLearnedWeaponRequest(t *testing.T) {
	t.Setenv("Q2_BOSS2_SPLIT_AMMO", "1")
	s := quake.Snapshot{Map: "boss2", Frame: 3200, Health: 90, InventoryKnown: true,
		Weapon: "models/weapons/v_rail/tris.md2", Ammo: 12,
		Inventory: []quake.InventoryItem{{Name: "Railgun", Count: 1}, {Name: "HyperBlaster", Count: 1},
			{Name: "Slugs", Count: 13}, {Name: "Cells", Count: 52}},
		Enemies: []quake.Object{{ModelPath: boss2JorgModel}}}
	if request, hold := boss2PreserveSlugsRequest(s, "use Railgun"); request != "use HyperBlaster" || !hold {
		t.Fatalf("expected to save the twelve live slugs, got %q with hold=%v", request, hold)
	}
	s.Enemies[0].ModelPath = boss2MakronModel
	if request, hold := boss2PreserveSlugsRequest(s, "use Railgun"); request != "use Railgun" || hold {
		t.Fatal("Makron must release the reserve")
	}
	s.Enemies[0].ModelPath = boss2JorgModel
	s.Inventory[3].Count = 0
	if request, hold := boss2PreserveSlugsRequest(s, "use Railgun"); request != "use Railgun" || hold {
		t.Fatal("empty cells must release the reserve")
	}
}

func TestBoss2HyperBlasterHoldsShotThroughArenaWall(t *testing.T) {
	root := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	if _, err := os.Stat(filepath.Join(root, "pak0.pak")); os.IsNotExist(err) {
		t.Skip("requires boss2 BSP")
	}
	g, err := quake.LoadMap(root, "boss2")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("Q2_BOSS2_HYPER_AIM", "1")
	p := Planner{World: World{Geometry: &g}}
	clearShot := false
	jorg := quake.Object{ID: 106, ModelPath: boss2JorgModel, Solid: 21546,
		Origin: quake.Vec3{-515.125, -1120.75, 128}, ClearShot: &clearShot}
	s := quake.Snapshot{Map: "boss2", Self: quake.Vec3{-521, -814.375, 152.125},
		Weapon: "models/weapons/v_hyperb/tris.md2", GunFrame: 6, Enemies: []quake.Object{jorg}}
	cmd := quake.UserCmd{Buttons: 1, Yaw: quake.YawTo(s.Self, jorg.AimPoint(), 0),
		Pitch: quake.PitchTo(s.Self, jorg.AimPoint(), 0)}
	for _, targetID := range []int{jorg.ID, 0} {
		if shot, reason := p.boss2VerifiedAim(s, targetID, cmd); shot.Buttons&1 != 0 || reason == "" {
			t.Fatalf("expected the blocked HyperBlaster shot to be held (target %d, reason %q)", targetID, reason)
		}
	}
}

func TestBoss2RiderTransitionReleasesLiftExitOnStaticFloor(t *testing.T) {
	root := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	if _, err := os.Stat(filepath.Join(root, "pak0.pak")); os.IsNotExist(err) {
		t.Skip("requires boss2 BSP")
	}
	g, err := quake.LoadMap(root, "boss2")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("Q2_BOSS2_RIDER_TRANSITION", "1")
	stage := &elevatorRide{model: 43, stage: "ride"}
	p := Planner{Campaign: true, elevator: stage, routeKnown: true, World: World{Geometry: &g}}
	s := quake.Snapshot{Map: "boss2", Frame: 2268, Health: 100, OnGround: true,
		Self:     quake.Vec3{-537.875, -1124.25, 152.125},
		Defeated: []quake.Object{{ModelPath: boss2JorgModel, Origin: quake.Vec3{-350.375, -981.375, 128}}}}
	if _, ok := p.boss2RiderTransition(s, quake.UserCmd{}); ok || p.elevator != stage {
		t.Fatal("an active ride must retain control")
	}
	stage.stage = "exit"
	if _, ok := p.boss2RiderTransition(s, quake.UserCmd{}); !ok || p.elevator != nil || p.routeKnown {
		t.Fatal("confirmed arena floor must release the stale exit")
	}
	s.Frame++
	s.Defeated = nil
	s.Enemies = []quake.Object{{ModelPath: boss2MakronModel, Origin: quake.Vec3{-401.875, -1024.875, 145}}}
	if _, ok := p.boss2RiderTransition(s, quake.UserCmd{}); !ok {
		t.Fatal("keep retreating across the first Makron observation")
	}
	s.Frame += 15
	if _, ok := p.boss2RiderTransition(s, quake.UserCmd{}); ok {
		t.Fatal("resume ordinary combat once the transition ends")
	}
}

func TestBoss2BFGForecastCanDodgeBeforeOrbAppears(t *testing.T) {
	root := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	if _, err := os.Stat(filepath.Join(root, "pak0.pak")); os.IsNotExist(err) {
		t.Skip("requires boss2 BSP")
	}
	g, err := quake.LoadMap(root, "boss2")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("Q2_BOSS2_BFG_FORECAST_WINDUP", "1")
	t.Setenv("Q2_BOSS2_MAKRON_BFG_WINDUP", "1")
	t.Setenv("Q2_BOSS2_BFG_SHORT_RUNS", "1")
	t.Setenv("Q2_BOSS2_BFG_SWEEP_FLIGHT", "1")
	p := Planner{Campaign: true, World: World{Geometry: &g}}
	s := quake.Snapshot{
		Map: "boss2", Health: 91, OnGround: true,
		Self: quake.Vec3{85.875, -1134.5, 152.125}, SelfVelocity: quake.Vec3{119.75, 8.25, 0},
		Enemies: []quake.Object{{ModelPath: boss2MakronModel, Frame: 201, Origin: quake.Vec3{-290.375, -1146.25, 128}}},
	}
	cmd := quake.UserCmd{Pitch: -51, Yaw: -32150, Forward: 136, Side: -290, Msec: 100, Buttons: 1}
	move, ok := p.boss2BFGAvoidance(s, cmd)
	if !ok || move.Forward == cmd.Forward && move.Side == cmd.Side {
		t.Fatalf("expected the forecast to divert an exposed path before release, got %+v", move)
	}
	if move.Pitch != cmd.Pitch || move.Yaw != cmd.Yaw || move.Buttons != cmd.Buttons || move.Msec != cmd.Msec {
		t.Fatalf("forecast changed aim, fire or timing: %+v", move)
	}
	s.Enemies[0].Frame = 200
	if _, ok := p.boss2BFGAvoidance(s, cmd); ok {
		t.Fatal("an idle Makron should not introduce an orb into the forecast")
	}
}

func TestBoss2BFGStandingEscapeCanReleaseCrouch(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("assets")
	}
	g, err := quake.LoadMap(root, "boss2")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("Q2_BOSS2_BFG_SHORT_RUNS", "1")
	t.Setenv("Q2_BOSS2_BFG_SWEEP_FLIGHT", "1")
	t.Setenv("Q2_BOSS2_BFG_STANDING_ESCAPE", "1")
	p := Planner{Campaign: true, World: World{Geometry: &g}}
	s := quake.Snapshot{Map: "boss2", Health: 72, OnGround: true,
		Self: quake.Vec3{-590, -1011.125, 152.125},
		Projectiles: []quake.Object{{Class: "bfg_ball", Origin: quake.Vec3{-449.375, -1049.5, 188},
			Angles: quake.Vec3{5.625, 163.125, 0}}}}
	cmd := quake.UserCmd{Pitch: -4089, Yaw: 12918, Msec: 100, Buttons: 1, Up: -400}
	move, ok := p.boss2BFGAvoidance(s, cmd)
	if !ok || move.Up != 0 || move.Forward == 0 && move.Side == 0 ||
		move.Yaw != cmd.Yaw || move.Pitch != cmd.Pitch || move.Buttons != cmd.Buttons {
		t.Fatalf("want to release crouch to dodge while retaining the shot, got %+v", move)
	}
}

func TestBoss2BFGForecastIncludesMakronRailShot(t *testing.T) {
	root := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	if _, err := os.Stat(filepath.Join(root, "pak0.pak")); os.IsNotExist(err) {
		t.Skip("requires boss2 BSP")
	}
	g, err := quake.LoadMap(root, "boss2")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("Q2_BOSS2_BFG_SHORT_RUNS", "1")
	t.Setenv("Q2_BOSS2_BFG_SWEEP_FLIGHT", "1")
	t.Setenv("Q2_BOSS2_BFG_RAIL_JOINT", "1")
	clear := true
	makron := quake.Object{ModelPath: boss2MakronModel, Frame: 242, Origin: quake.Vec3{-420.5, -1085.375, 128},
		Angles: quake.Vec3{0, 75.9375, 0}, ClearShot: &clear}
	s := quake.Snapshot{
		Map: "boss2", Health: 19, OnGround: true,
		Self: quake.Vec3{-281.5, -462.375, 152.125}, SelfVelocity: quake.Vec3{299.875, -.25, 0},
		DeltaAngles: [3]int16{4185, -30417, 0}, Enemies: []quake.Object{makron},
		Projectiles: []quake.Object{{Class: "bfg_ball", Origin: quake.Vec3{-557.875, -521.25, 175.625},
			Angles: quake.Vec3{1.40625, 101.25, 0}}},
	}
	cmd := quake.UserCmd{Pitch: -4314, Yaw: 11858, Up: -400, Buttons: 1, Msec: 100}
	p := Planner{Campaign: true, World: World{Geometry: &g}}
	if !boss2MakronRailHits(&g, nil, makron, boss2PlayerEye(s.Self, false), s.Self, false) {
		t.Fatal("the captured stationary hull must be exposed to the locked shot")
	}
	move, ok := p.boss2BFGAvoidance(s, cmd)
	if !ok || p.World.Command.MoveSource != "boss2_bfg_rail_path" {
		t.Fatalf("expected a joint decision, got %+v and %q", move, p.World.Command.MoveSource)
	}
	step := predictCombatGroundStep(s, move)
	if step == nil {
		t.Fatal("joint dodge must produce a predictable ground step")
	}
	velocity := step.Velocity
	velocity[2] = -80
	landing, ok := p.bunk1SupportedRouteStep(s.Self, velocity, nil, nil)
	if !ok || boss2MakronRailHits(&g, nil, makron, boss2PlayerEye(s.Self, false), landing, move.Up < 0) {
		t.Fatalf("joint dodge must move the hull off the locked shot, got %+v at %v", move, landing)
	}
	if move.Pitch != cmd.Pitch || move.Yaw != cmd.Yaw || move.Buttons != cmd.Buttons || move.Msec != cmd.Msec {
		t.Fatalf("joint dodge changed aim, fire or timing: %+v", move)
	}
}

func TestBoss2BFGShortRunEscapesWallImpact(t *testing.T) {
	root := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	if _, err := os.Stat(filepath.Join(root, "pak0.pak")); os.IsNotExist(err) {
		t.Skip("requires boss2 BSP")
	}
	g, err := quake.LoadMap(root, "boss2")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("Q2_BOSS2_BFG_SHORT_RUNS", "1")
	p := Planner{Campaign: true, World: World{Geometry: &g}}
	s := quake.Snapshot{
		Map: "boss2", Health: 72, OnGround: true,
		Self: quake.Vec3{-590, -1011.125, 152.125},
		Projectiles: []quake.Object{{
			Class: "bfg_ball", Origin: quake.Vec3{-449.375, -1049.5, 188},
			Angles: quake.Vec3{5.625, 163.125, 0},
		}},
	}
	cmd := quake.UserCmd{Pitch: -4089, Yaw: 12918, Msec: 100, Buttons: 1}
	move, ok := p.boss2BFGAvoidance(s, cmd)
	if !ok || move.Forward == 0 && move.Side == 0 {
		t.Fatalf("expected a short escape from the impact, got %+v", move)
	}
	if move.Pitch != cmd.Pitch || move.Yaw != cmd.Yaw || move.Buttons != cmd.Buttons || move.Msec != cmd.Msec {
		t.Fatalf("dodge changed aim, fire or timing: %+v", move)
	}
}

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

func TestBoss2QuietFinalEscapeKeepsPodGoalAtLowHealth(t *testing.T) {
	root := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	if _, err := os.Stat(filepath.Join(root, "maps", "boss2.aas")); os.IsNotExist(err) {
		t.Skip("requires boss2 BSP/AAS")
	}
	p := Planner{Campaign: true, CampaignRoute: []string{"boss2"}}
	p.setMap("boss2", root)
	s := quake.Snapshot{Map: "boss2", Frame: 4090, Health: 7, OnGround: true,
		Self:    quake.Vec3{287.125, -984.875, 152.125},
		Pickups: []quake.Object{{ID: 1, Class: "item_health", Origin: quake.Vec3{264, -980, 152.125}}},
	}
	p.update(s, root)
	if p.World.Goal != "recover_health" {
		t.Fatalf("health should be reachable in this fixture, got %q", p.World.Goal)
	}
	p.campaignFinalBoss.jorgDefeated = true
	p.campaignFinalBoss.makronDefeated = true
	s.Frame++
	p.update(s, root)
	if p.World.Campaign == nil || p.World.Campaign.State != "boss2_escape_pod" || p.World.Goal != "reach_level_exit" {
		t.Fatalf("wanted escape pod goal at low health, got %q %+v", p.World.Goal, p.World.Campaign)
	}
}

func TestBoss2SearchReacquiresMakronBehindSouthWall(t *testing.T) {
	root := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	if _, err := os.Stat(filepath.Join(root, "maps", "boss2.aas")); os.IsNotExist(err) {
		t.Skip("requires boss2 BSP/AAS")
	}
	p := Planner{Campaign: true}
	p.setMap("boss2", root)
	hidden := false
	s := quake.Snapshot{Map: "boss2", Self: quake.Vec3{-265.125, -822.5, 152.125}, OnGround: true,
		Enemies: []quake.Object{{ModelPath: boss2MakronModel, Origin: quake.Vec3{-185.75, -1375.875, 128}, ClearShot: &hidden}},
	}
	point, ok := p.boss2SearchArena(s, quake.Vec3{0, -690, 152.125})
	if !ok || point != (quake.Vec3{-384, -1456, 152.125}) {
		t.Fatalf("wanted the reachable south gallery, got %v, %v", point, ok)
	}
}

func TestCampaignFinaleSurvivesMapSignonReset(t *testing.T) {
	p := Planner{Campaign: true, campaignMap: "boss2", campaignDestination: "victory.pcx",
		campaignTransition: boss2VictoryTransition, World: World{Map: "boss2"},
		campaignFinalBoss: campaignFinalBoss{jorgDefeated: true, makronDefeated: true}}
	c := Client{planner: &p, decoder: quake.NewDecoder(), seenCommands: make(map[string]bool)}
	packet := append([]byte{1, 0, 0, 0, 0, 0, 0, 0, 11}, []byte("changing\n\x00")...)
	c.handle(packet)
	if p.World.Map != "" || p.campaignFinalBoss.makronDefeated {
		t.Fatal("the changing message must reset the map planner")
	}
	if c.observeCampaignFinale("end.cin") || c.observeCampaignFinale("end.cin") || c.campaignWon {
		t.Fatal("the end cinematic alone must not count as victory")
	}
	if !c.observeCampaignFinale("victory.pcx") || !c.campaignWon {
		t.Fatal("native victory should survive the signon reset and a repeated cinematic packet")
	}
}
