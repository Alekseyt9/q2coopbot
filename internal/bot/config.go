package bot

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"q2coopbot/internal/quake"
	"regexp"
	"strings"
	"time"
)

// ConfigFile is the user-facing JSON format. Test-only controls are kept in a
// separate section so ordinary companion settings stay easy to read.
type ConfigFile struct {
	Combat struct {
		ExecutionContract    string `json:"execution_contract,omitempty"`
		Mode                 string `json:"mode"`
		ProviderFile         string `json:"provider_file"`
		ActionQualityGuard   bool   `json:"action_quality_guard,omitempty"`
		CheckedWallSlide     bool   `json:"checked_wall_slide,omitempty"`
		DiagnosticNominalAim bool   `json:"diagnostic_nominal_aim,omitempty"`
		LiveCompanion        bool   `json:"live_companion,omitempty"`
	} `json:"combat"`
	Server struct {
		Host string `json:"host"`
		Port int    `json:"port"`
	} `json:"server"`
	Client struct {
		MemoryFile    string `json:"memory_file"`
		MemorySession string `json:"memory_session"`
		Name          string `json:"name"`
		GameDir       string `json:"game_dir"`
		AASDir        string `json:"aas_dir"`
	} `json:"client"`
	Run struct {
		ConnectReadyFile   string   `json:"connect_ready_file,omitempty"`
		ConnectReleaseFile string   `json:"connect_release_file,omitempty"`
		CampaignLeader     bool     `json:"campaign_leader"`
		CampaignRoute      []string `json:"campaign_route"`
		CampaignUnitMaps   []string `json:"campaign_unit_maps"`
		Mode               string   `json:"mode"`
		NextMap            string   `json:"next_map"`
		Duration           string   `json:"duration"`
		FramePaced         bool     `json:"frame_paced"`
		GameFrames         int      `json:"game_frames"`
	} `json:"run"`
	Models struct {
		System1 string `json:"system1"`
		System2 string `json:"system2"`
	} `json:"models"`
	Output struct {
		CombatCapture   bool   `json:"combat_capture"`
		CampaignCompact bool   `json:"campaign_compact"`
		NavigationTrace bool   `json:"navigation_trace"`
		WorldJSON       string `json:"world_json"`
		TraceJSONL      string `json:"trace_jsonl"`
		DemoDM2         string `json:"demo_dm2"`
		RecordDemo      *bool  `json:"record_demo"`
		StopFile        string `json:"stop_file"`
	} `json:"output"`
	Test struct {
		CampaignCombatEvaluation           bool                   `json:"campaign_combat_evaluation"`
		CampaignCheckpointDiagnostic       bool                   `json:"campaign_checkpoint_diagnostic"`
		CheckpointControl                  string                 `json:"checkpoint_control"`
		CheckpointRestore                  string                 `json:"checkpoint_restore"`
		CheckpointMode                     string                 `json:"checkpoint_mode"`
		CheckpointSamplingStream           *int64                 `json:"checkpoint_sampling_stream"`
		CheckpointSamplingScope            string                 `json:"checkpoint_sampling_scope"`
		DisableProjectileLead              bool                   `json:"disable_projectile_lead"`
		ProjectileComparison               bool                   `json:"projectile_comparison"`
		CombatBarrier                      bool                   `json:"combat_barrier"`
		CombatOnly                         bool                   `json:"combat_only"`
		StoppedCrouchProbeFrame            int                    `json:"stopped_crouch_probe_frame,omitempty"`
		GrenadeReleaseProbeFrame           int                    `json:"grenade_release_probe_frame,omitempty"`
		RocketAimProbeFrame                int                    `json:"rocket_aim_probe_frame,omitempty"`
		RocketAimProbePoint                string                 `json:"rocket_aim_probe_point,omitempty"`
		EarlyRocketSpacing                 bool                   `json:"early_rocket_spacing,omitempty"`
		ForcedDuckProbeFrame               int                    `json:"forced_duck_probe_frame,omitempty"`
		CheckedGroundRequestProbeFrame     int                    `json:"checked_ground_request_probe_frame,omitempty"`
		CheckedGroundRequestProbeAllFrames bool                   `json:"checked_ground_request_probe_all_frames,omitempty"`
		StoppedCrouchProbeAllFrames        bool                   `json:"stopped_crouch_probe_all_frames,omitempty"`
		Synchronous                        bool                   `json:"synchronous"`
		HitscanGuardProbe                  bool                   `json:"hitscan_guard_probe"`
		CombatAdvice                       bool                   `json:"combat_advice"`
		TeacherVertical                    bool                   `json:"teacher_vertical"`
		Light                              *int                   `json:"light"`
		WeaponSwitchFixture                string                 `json:"weapon_switch_fixture"`
		Invulnerable                       bool                   `json:"invulnerable"`
		InitialHealth                      int                    `json:"initial_health"`
		InitialInventory                   []quake.InventoryItem  `json:"initial_inventory"`
		InitialWeapon                      string                 `json:"initial_weapon"`
		ChangeEntry                        string                 `json:"change_entry"`
		Session                            string                 `json:"session"`
		SessionRole                        string                 `json:"session_role"`
		ScenarioResult                     string                 `json:"scenario_result"`
		ScenarioTailFrames                 int                    `json:"scenario_tail_frames"`
		Scenario                           string                 `json:"scenario"`
		DisableSearch                      bool                   `json:"disable_search"`
		DisableProbe                       bool                   `json:"disable_probe"`
		SetupHoldFrames                    int                    `json:"setup_hold_frames"`
		HideHealthFrames                   []int                  `json:"hide_health_frames"`
		ScenarioFrameOrigin                int                    `json:"scenario_frame_origin"`
		WalkTarget                         string                 `json:"walk_target"`
		WalkRoute                          bool                   `json:"walk_route"`
		WalkRunIn                          bool                   `json:"walk_run_in"`
		WalkThenPlan                       bool                   `json:"walk_then_plan"`
		WalkAfterFrames                    int                    `json:"walk_after_frames"`
		WalkFrames                         int                    `json:"walk_frames"`
		RunInSpeed                         int                    `json:"run_in_speed"`
		Idle                               bool                   `json:"idle"`
		ExitOnReconnect                    bool                   `json:"exit_on_reconnect"`
		ChangeMap                          string                 `json:"change_map"`
		ChangeAfterFrames                  int                    `json:"change_after_frames"`
		TeleportMap                        string                 `json:"teleport_map"`
		Teleport                           string                 `json:"teleport"`
		CampaignGoal                       string                 `json:"campaign_goal"`
		TeleportAfter                      string                 `json:"teleport_after"`
		TeleportAfterFrames                int                    `json:"teleport_after_frames"`
		TeleportReturn                     string                 `json:"teleport_return"`
		TeleportReturnAfterFrames          int                    `json:"teleport_return_after_frames"`
		JumpAfterTeleportFrames            int                    `json:"jump_after_teleport_frames"`
		JumpAgainAfterTeleportFrames       int                    `json:"jump_again_after_teleport_frames"`
		SpawnMap                           string                 `json:"spawn_map"`
		SpawnSoldier                       string                 `json:"spawn_soldier"`
		SpawnClass                         string                 `json:"spawn_class"`
		ObservationGapStart                int                    `json:"observation_gap_start"`
		ObservationGapFrames               int                    `json:"observation_gap_frames"`
		LineCross                          bool                   `json:"line_cross"`
		HoldPosition                       bool                   `json:"hold_position"`
		HoldPositionMap                    string                 `json:"hold_position_map"`
		CampaignCaptureWindow              *CampaignCaptureWindow `json:"campaign_capture_window"`
		GroundEdgeProbe                    bool                   `json:"ground_edge_probe"`
		NoAAS                              bool                   `json:"no_aas"`
		DoorProbe                          bool                   `json:"door_probe"`
		DoorPassProbe                      bool                   `json:"door_pass_probe"`
		DoorPassSpeed                      int                    `json:"door_pass_speed"`
		ButtonProbe                        bool                   `json:"button_probe"`
		ButtonAutoGoal                     bool                   `json:"button_auto_goal"`
		NoBSP                              bool                   `json:"no_bsp"`
		PartialBSP                         bool                   `json:"partial_bsp"`
		HideDoor53                         bool                   `json:"hide_door_53"`
	} `json:"test"`
}

func LoadConfig(path string) (Config, error) {
	var cfg Config
	absPath, err := filepath.Abs(path)
	if err != nil {
		return cfg, err
	}
	f, err := os.Open(absPath)
	if err != nil {
		return cfg, fmt.Errorf("open config: %w", err)
	}
	defer f.Close()
	decoder := json.NewDecoder(f)
	decoder.DisallowUnknownFields()
	var file ConfigFile
	if err := decoder.Decode(&file); err != nil {
		return cfg, fmt.Errorf("decode config: %w", err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		if err == nil {
			return cfg, fmt.Errorf("config contains more than one JSON value")
		}
		return cfg, fmt.Errorf("trailing config data: %w", err)
	}
	resolve := func(value string) string {
		if value == "" {
			return ""
		}
		if filepath.IsAbs(value) {
			return filepath.Clean(value)
		}
		return filepath.Join(filepath.Dir(absPath), value)
	}
	cfg.Host, cfg.Port, cfg.Name = file.Server.Host, file.Server.Port, file.Client.Name
	if cfg.Host == "" {
		cfg.Host = "127.0.0.1"
	}
	if cfg.Port == 0 {
		cfg.Port = 27910
	}
	if cfg.Name == "" {
		cfg.Name = "GoCoopMate"
	}
	cfg.GameDir, cfg.AASDir = resolve(file.Client.GameDir), resolve(file.Client.AASDir)
	cfg.MemoryFile = resolve(file.Client.MemoryFile)
	cfg.MemorySession = file.Client.MemorySession
	if cfg.MemoryFile != "" && cfg.MemorySession == "" {
		return cfg, fmt.Errorf("client.memory_file requires a server-lifetime memory_session")
	}
	cfg.WorldFile, cfg.TracePath, cfg.StopFile = resolve(file.Output.WorldJSON), resolve(file.Output.TraceJSONL), resolve(file.Output.StopFile)
	cfg.DemoPath = resolve(file.Output.DemoDM2)
	if cfg.DemoPath == "" && cfg.TracePath != "" && (file.Output.RecordDemo == nil || *file.Output.RecordDemo) {
		tracePath := cfg.TracePath
		if strings.HasSuffix(tracePath, ".jsonl.gz") {
			tracePath = strings.TrimSuffix(tracePath, ".gz")
		}
		cfg.DemoPath = strings.TrimSuffix(tracePath, filepath.Ext(tracePath)) + ".dm2"
	}
	if file.Output.RecordDemo != nil && !*file.Output.RecordDemo {
		cfg.DemoPath = ""
	}
	cfg.CheckpointControl = resolve(file.Test.CheckpointControl)
	cfg.CheckpointRestore, cfg.CheckpointMode = resolve(file.Test.CheckpointRestore), file.Test.CheckpointMode
	cfg.CheckpointSamplingStream = file.Test.CheckpointSamplingStream
	cfg.CheckpointSamplingScope = file.Test.CheckpointSamplingScope
	cfg.FramePaced, cfg.GameFrames = file.Run.FramePaced, file.Run.GameFrames
	cfg.ConnectReadyFile, cfg.ConnectReleaseFile = resolve(file.Run.ConnectReadyFile), resolve(file.Run.ConnectReleaseFile)
	if file.Run.Mode != "" && file.Run.Mode != "companion" && file.Run.Mode != "campaign" {
		return cfg, fmt.Errorf("run.mode must be companion or campaign")
	}
	cfg.Campaign = file.Run.Mode == "campaign"
	cfg.CampaignLeader = file.Run.CampaignLeader
	if cfg.CampaignLeader && !cfg.Campaign {
		return cfg, fmt.Errorf("run.campaign_leader requires campaign mode")
	}
	cfg.CampaignNextMap = file.Run.NextMap
	cfg.CampaignRoute = append([]string(nil), file.Run.CampaignRoute...)
	cfg.CampaignUnitMaps = append([]string(nil), file.Run.CampaignUnitMaps...)
	if len(cfg.CampaignUnitMaps) > 0 {
		if !cfg.Campaign || len(cfg.CampaignRoute) == 0 || len(cfg.CampaignUnitMaps) > 64 {
			return cfg, fmt.Errorf("run.campaign_unit_maps requires campaign_route and at most 64 maps")
		}
		seen := map[string]bool{}
		for _, name := range cfg.CampaignUnitMaps {
			if !regexp.MustCompile(`^[a-zA-Z0-9_]{1,64}$`).MatchString(name) || seen[name] {
				return cfg, fmt.Errorf("invalid run.campaign_unit_maps")
			}
			seen[name] = true
		}
	}
	if err := validateCampaignRoute(cfg.CampaignRoute); err != nil {
		return cfg, err
	}
	if len(cfg.CampaignRoute) > 0 && (!cfg.Campaign || cfg.CampaignNextMap != "") {
		return cfg, fmt.Errorf("run.campaign_route requires campaign and cannot be combined with next_map")
	}
	if cfg.CampaignNextMap != "" && (!cfg.Campaign || !regexp.MustCompile(`^[a-zA-Z0-9_]+$`).MatchString(cfg.CampaignNextMap)) {
		return cfg, fmt.Errorf("run.next_map requires campaign and a map name")
	}
	cfg.TestScenarioResult = resolve(file.Test.ScenarioResult)
	cfg.TestScenarioTailFrames = file.Test.ScenarioTailFrames
	if file.Run.Duration != "" {
		cfg.Duration, err = time.ParseDuration(file.Run.Duration)
		if err != nil || cfg.Duration < 0 {
			return Config{}, fmt.Errorf("invalid run.duration %q: expected a non-negative Go duration", file.Run.Duration)
		}
	}
	cfg.System1Model, cfg.System2Model = file.Models.System1, file.Models.System2
	cfg.CombatCapture = file.Output.CombatCapture
	cfg.CampaignCompact = file.Output.CampaignCompact
	cfg.NavigationTrace = file.Output.NavigationTrace
	cfg.CombatMode, cfg.CombatProviderFile = file.Combat.Mode, resolve(file.Combat.ProviderFile)
	cfg.CombatActionQualityGuard = file.Combat.ActionQualityGuard
	cfg.CombatCheckedWallSlide = file.Combat.CheckedWallSlide
	cfg.CombatExecutionContract = file.Combat.ExecutionContract
	cfg.CombatDiagnosticNominalAim = file.Combat.DiagnosticNominalAim
	cfg.CombatLiveCompanion = file.Combat.LiveCompanion
	cfg.TestCampaignCombatEvaluation = file.Test.CampaignCombatEvaluation
	cfg.TestCampaignCheckpointDiagnostic = file.Test.CampaignCheckpointDiagnostic
	cfg.Idle, cfg.ExitOnReconnect = file.Test.Idle, file.Test.ExitOnReconnect
	cfg.TestChangeMap, cfg.TestChangeAfter = file.Test.ChangeMap, file.Test.ChangeAfterFrames
	if cfg.TestChangeAfter == 0 {
		cfg.TestChangeAfter = 20
	}
	cfg.TestTeleportMap, cfg.TestTeleport = file.Test.TeleportMap, file.Test.Teleport
	cfg.TestCampaignGoal = file.Test.CampaignGoal
	cfg.TestScenario = resolve(file.Test.Scenario)
	cfg.TestSession = resolve(file.Test.Session)
	cfg.TestSessionRole = file.Test.SessionRole
	cfg.TestDisableSearch = file.Test.DisableSearch
	cfg.TestDisableProbe = file.Test.DisableProbe
	cfg.TestSetupHoldFrames = file.Test.SetupHoldFrames
	cfg.TestHideHealthFrames = file.Test.HideHealthFrames
	cfg.TestInitialHealth = file.Test.InitialHealth
	cfg.TestInitialInventory = file.Test.InitialInventory
	cfg.TestInitialWeapon = file.Test.InitialWeapon
	cfg.TestWeaponSwitchFixture = file.Test.WeaponSwitchFixture
	cfg.TestHitscanGuardProbe = file.Test.HitscanGuardProbe
	cfg.TestDisableProjectileLead = file.Test.DisableProjectileLead
	cfg.TestProjectileComparison = file.Test.ProjectileComparison
	cfg.TestCombatBarrier = file.Test.CombatBarrier
	cfg.TestSynchronous = file.Test.Synchronous
	cfg.TestEarlyRocketSpacing = file.Test.EarlyRocketSpacing
	cfg.TestCombatOnly = file.Test.CombatOnly
	cfg.TestStoppedCrouchProbeFrame = file.Test.StoppedCrouchProbeFrame
	cfg.TestForcedDuckProbeFrame = file.Test.ForcedDuckProbeFrame
	cfg.TestGrenadeReleaseProbeFrame = file.Test.GrenadeReleaseProbeFrame
	cfg.TestRocketAimProbeFrame = file.Test.RocketAimProbeFrame
	cfg.TestRocketAimProbePoint = file.Test.RocketAimProbePoint
	cfg.TestCheckedGroundRequestProbeFrame = file.Test.CheckedGroundRequestProbeFrame
	cfg.TestCheckedGroundRequestProbeAllFrames = file.Test.CheckedGroundRequestProbeAllFrames
	cfg.TestStoppedCrouchProbeAllFrames = file.Test.StoppedCrouchProbeAllFrames
	cfg.TestTeacherVertical = file.Test.TeacherVertical
	cfg.TestCombatAdvice = file.Test.CombatAdvice
	cfg.TestLight = file.Test.Light
	cfg.TestInvulnerable = file.Test.Invulnerable
	cfg.TestChangeEntry = file.Test.ChangeEntry
	cfg.TestScenarioFrameOrigin = file.Test.ScenarioFrameOrigin
	cfg.TestWalkTarget, cfg.TestWalkAfterFrames, cfg.TestWalkFrames = file.Test.WalkTarget, file.Test.WalkAfterFrames, file.Test.WalkFrames
	cfg.TestRunInSpeed = file.Test.RunInSpeed
	cfg.TestWalkRunIn = file.Test.WalkRunIn
	cfg.TestWalkThenPlan = file.Test.WalkThenPlan
	cfg.TestWalkRoute = file.Test.WalkRoute
	cfg.TestTeleportAfter, cfg.TestTeleportAfterFrames = file.Test.TeleportAfter, file.Test.TeleportAfterFrames
	cfg.TestTeleportReturn, cfg.TestTeleportReturnAfterFrames = file.Test.TeleportReturn, file.Test.TeleportReturnAfterFrames
	cfg.TestJumpAfterTeleportFrames = file.Test.JumpAfterTeleportFrames
	cfg.TestJumpAgainAfterTeleportFrames = file.Test.JumpAgainAfterTeleportFrames
	cfg.TestSpawnMap, cfg.TestSpawnSoldier, cfg.TestSpawnClass = file.Test.SpawnMap, file.Test.SpawnSoldier, file.Test.SpawnClass
	cfg.TestGapStart, cfg.TestGapFrames = file.Test.ObservationGapStart, file.Test.ObservationGapFrames
	cfg.TestLineCross, cfg.TestHoldPosition = file.Test.LineCross, file.Test.HoldPosition
	cfg.TestHoldPositionMap = file.Test.HoldPositionMap
	cfg.TestCampaignCaptureWindow = file.Test.CampaignCaptureWindow
	cfg.TestGroundEdgeProbe = file.Test.GroundEdgeProbe
	cfg.TestNoAAS = file.Test.NoAAS
	cfg.TestDoorProbe = file.Test.DoorProbe
	cfg.TestDoorPassProbe = file.Test.DoorPassProbe
	cfg.TestDoorPassSpeed = file.Test.DoorPassSpeed
	cfg.TestButtonProbe = file.Test.ButtonProbe
	cfg.TestButtonAutoGoal = file.Test.ButtonAutoGoal
	cfg.TestNoBSP, cfg.TestPartialBSP = file.Test.NoBSP, file.Test.PartialBSP
	cfg.TestHideDoor53 = file.Test.HideDoor53
	return cfg, nil
}
