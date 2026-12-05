package bot

import (
	"os"
	"path/filepath"
	"q2coopbot/internal/quake"
	"testing"
	"time"
)

func TestPower2ChoosesReachableCoolingFacilityEntrance(t *testing.T) {
	root := filepath.Join("..", "..", "workspace", "runtime", "q2go", "baseq2")
	aas := filepath.Join(root, "maps", "power2.aas")
	if _, err := os.Stat(aas); os.IsNotExist(err) {
		t.Skip("requires power2 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "power2")
	if err != nil {
		t.Fatal(err)
	}
	nav, err := quake.LoadAAS(aas)
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{Campaign: true, CampaignRoute: []string{"power2", "cool1"},
		Nav: nav, World: World{Geometry: &g}}
	s := quake.Snapshot{Map: "power2", Self: quake.Vec3{64, -100, 88.125}, OnGround: true, Health: 100}
	goal, ok := p.campaignGoal(s)
	if !ok || p.World.Campaign.Exit == nil || p.World.Campaign.Exit.Destination != "cool1$cool1b" {
		t.Fatalf("want the reachable cooling facility entrance, got %+v", p.World.Campaign)
	}
	if _, reachable := nav.Route(s.Self, goal); !reachable {
		t.Fatalf("no route to selected entrance at %v", goal)
	}
	s.Self = quake.Vec3{-125.875, 681.125, -23.375}
	s.OnGround = false
	if _, ok := p.campaignGoal(s); !ok || p.World.Campaign.Exit == nil || p.World.Campaign.Exit.Destination != "cool1$cool1b" {
		t.Fatalf("want the selected cooling facility entrance while airborne, got %+v", p.World.Campaign)
	}
}

func TestCampaignExitSelectionAndActualMapCompletion(t *testing.T) {
	m := &quake.MapInfo{Models: []quake.BSPModel{{}, {Min: quake.Vec3{100, 0, -24}, Max: quake.Vec3{160, 64, 64}}}, Entities: []quake.MapEntity{{Class: "trigger_multiple", Model: 1, Target: "exit"}, {Class: "target_changelevel", TargetName: "exit", Map: "base2$base1"}}}
	p := &Planner{Campaign: true, World: World{Geometry: m}}
	s := quake.Snapshot{Map: "base1", Self: quake.Vec3{80, 32, 0}, Health: 100}
	goal, ok := p.campaignGoal(s)
	if !ok || goal != (quake.Vec3{130, 32, 0}) || p.World.Campaign.Exit.Destination != "base2$base1" {
		t.Fatal(goal, p.World.Campaign)
	}
	s.Self = goal
	if _, ok = p.campaignGoal(s); !ok || p.World.Campaign.State == "level_completed" {
		t.Fatal("touching coordinates is not completion")
	}
	s.Map = "base2"
	if _, ok = p.campaignGoal(s); ok || p.World.Campaign.State != "level_completed" {
		t.Fatal(p.World.Campaign)
	}
	s.Map = "base3"
	if _, ok = p.campaignGoal(s); ok || p.World.Campaign.State != "unexpected_map_change" {
		t.Fatal(p.World.Campaign)
	}
	m.Entities = append(m.Entities, quake.MapEntity{Class: "trigger_changelevel", Map: "base3", Model: 1})
	p = &Planner{World: World{Geometry: m}}
	s.Map = "base1"
	if _, ok = p.campaignGoal(s); ok || p.World.Campaign.State != "ambiguous_exits" {
		t.Fatal("ambiguous exit accepted")
	}
	p.CampaignNextMap = "base3"
	if _, ok = p.campaignGoal(s); !ok || p.World.Campaign.Exit.Destination != "base3" {
		t.Fatal("explicit destination ignored")
	}
}

func TestCampaignExitThroughCinematic(t *testing.T) {
	g := &quake.MapInfo{
		Models:   []quake.BSPModel{{}, {Min: quake.Vec3{100, 0, -24}, Max: quake.Vec3{160, 64, 64}}},
		Entities: []quake.MapEntity{{Class: "trigger_changelevel", Model: 1, Map: "eou2_.cin+*jail1"}},
	}
	p := &Planner{Campaign: true, CampaignRoute: []string{"ware2", "jail1"}, World: World{Geometry: g}}
	s := quake.Snapshot{Map: "ware2", Self: quake.Vec3{80, 32, 0}, Health: 100}
	if _, ok := p.campaignGoal(s); !ok || p.campaignDestination != "jail1" ||
		!p.campaignCinematicExpected("eou2_.cin") || p.campaignCinematicExpected("other.cin") {
		t.Fatal("declared cinematic exit was not resolved", p.World.Campaign)
	}
	if _, endsUnit := campaignExitDestination("eou2_.cin+*jail1"); !endsUnit {
		t.Fatal("lost the unit boundary")
	}
	if p.campaignRouteIndex != 0 {
		t.Fatal("route advanced before observing the destination")
	}
	s.Map = "jail1"
	if _, ok := p.campaignGoal(s); ok || p.campaignRouteIndex != 1 || p.campaignCinematicExpected("eou2_.cin") {
		t.Fatal("route did not clear the cinematic after observing jail1", p.World.Campaign)
	}
}

func TestCampaignReplaysPreviousLegAfterUnexpectedReturn(t *testing.T) {
	g := &quake.MapInfo{
		Models:   []quake.BSPModel{{}, {Min: quake.Vec3{100, 0, -24}, Max: quake.Vec3{160, 64, 64}}},
		Entities: []quake.MapEntity{{Class: "trigger_changelevel", Model: 1, Map: "bunk1$ware1"}},
	}
	p := &Planner{Campaign: true, CampaignRoute: []string{"ware1", "bunk1", "ware2"},
		campaignRouteIndex: 1, World: World{Geometry: g}}
	s := quake.Snapshot{Map: "ware1", Self: quake.Vec3{80, 32, 0}, Health: 100}
	if _, ok := p.campaignGoal(s); !ok || p.campaignRouteIndex != 0 || p.campaignDestination != "bunk1" {
		t.Fatalf("expected the return to replay ware1: %+v", p.World.Campaign)
	}
	s.Map = "ware2"
	if _, ok := p.campaignGoal(s); ok || p.World.Campaign.State != "unexpected_map_change" || p.campaignRouteIndex != 0 {
		t.Fatalf("a skipped level advanced the campaign: %+v", p.World.Campaign)
	}
	g.Entities[0].Map = "base2$base1"
	p.CampaignRoute = []string{"base1", "base2", "base3"}
	p.campaignRouteIndex = 1
	s.Map = "base1"
	if _, ok := p.campaignGoal(s); !ok || p.campaignRouteIndex != 0 || p.campaignDestination != "base2" {
		t.Fatalf("expected the return to replay base1: %+v", p.World.Campaign)
	}
}

func TestCampaignBase1HatchAndContact(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("requires local base1 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "base1")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(filepath.Join(root, "maps/base1.aas"))
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base1", Frame: 100, Self: quake.Vec3{-1718.5, 1533.875, 120.125}, Health: 100, OnGround: true, Gravity: 800, Movers: []quake.Mover{{Model: 31}, {Model: 34}, {Model: 32}, {Model: 33}, {Model: 19}}}
	p := &Planner{Campaign: true, CampaignNextMap: "base2", Nav: n, GameClock: true, World: World{Map: "base1", Geometry: &g, GeometryStatus: "ready", Snapshot: s}}
	p.update(s, root)
	if len(p.World.Route) != 2 || p.World.Route[0].Kind != 7 || p.goalPoint[2] > -55 {
		t.Fatalf("lost descent pair or wrong floor: %v %v", p.World.Route, p.goalPoint)
	}
	p.doorPrevious = s
	p.doorPrevious.Frame--
	task := p.selectButtonTask(s)
	if task == nil || !task.campaign || task.doorModel != 31 || task.buttonModel != 34 {
		t.Fatal("linked hatch button not selected", task)
	}
	p.button = task
	p.validateButtonOwner(s)
	if p.button == nil {
		t.Fatal("campaign subtask requires nonexistent teammate")
	}
	s.Self = quake.Vec3{-1821.875, 1536, 120.125}
	p.World.Snapshot = s
	p.World.Updated = time.Now()
	p.button.phase = "touch"
	cmd := p.command(quake.UserCmd{})
	if cmd.Forward == 0 && cmd.Side == 0 {
		t.Fatal("stopped before contact", p.World.Command)
	}
	if p.campaignButtonStep(s, -1, 0, 8) {
		t.Fatal("contact permission extends behind button")
	}
	p.doorPrevious.Frame = 98
	if p.campaignButtonStep(s, -1, 0, 1) {
		t.Fatal("unconfirmed stationary hatch accepted")
	}
}

func TestCampaignBase1ExitStairs(t *testing.T) {
	root := os.Getenv("Q2_SEARCH_SCAN_ROOT")
	if root == "" {
		t.Skip("requires local base1 BSP/AAS")
	}
	g, err := quake.LoadMap(root, "base1")
	if err != nil {
		t.Fatal(err)
	}
	n, err := quake.LoadAAS(filepath.Join(root, "maps/base1.aas"))
	if err != nil {
		t.Fatal(err)
	}
	s := quake.Snapshot{Map: "base1", Frame: 100, Self: quake.Vec3{-1619.625, 1872.125, -23.875}, Health: 104, OnGround: true, Gravity: 800}
	p := &Planner{Campaign: true, CampaignNextMap: "base2", Nav: n, GameClock: true, World: World{Map: "base1", Geometry: &g, GeometryStatus: "ready", Snapshot: s}}
	p.update(s, root)
	wp := p.World.Route[0].Position
	if g.GroundMoveHazardStep(n, s.Self, wp[0]-s.Self[0], wp[1]-s.Self[1], 8) != "static_hull_blocked" {
		t.Fatal("fixture no longer reproduces blocked stair corner")
	}
	dx, dy, ok := p.regroupCornerStep(s, wp)
	if !ok || g.GroundMoveHazardStep(n, s.Self, dx, dy, 16) != "" || g.DoorMoveHazard(s.Movers, s.Self, dx, dy) != "" {
		t.Fatal("no checked corner bypass", dx, dy, ok)
	}
	p.World.Updated = time.Now()
	cmd := p.command(quake.UserCmd{})
	if cmd.Forward == 0 && cmd.Side == 0 || (p.World.Command.MoveSource != "route_corner_bypass" && p.World.Command.MoveSource != "route_corner_detour") {
		t.Fatal("blocked exit stairs", p.World.Command, p.World.Route[:2])
	}
}
