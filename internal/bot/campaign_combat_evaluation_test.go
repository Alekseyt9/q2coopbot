package bot

import "testing"

func TestCampaignCombatEvaluationIsolation(t *testing.T) {
	base := Config{Host: "127.0.0.1", Campaign: true, FramePaced: true, CombatCapture: true, TracePath: "trace", CombatMode: "learned", CombatProviderFile: "weights", GameFrames: 1800}
	if err := validateCampaignCombatEvaluation(base); err != nil {
		t.Fatal(err)
	}
	for _, mutate := range []func(*Config){
		func(c *Config) { c.Host = "192.168.1.1" },
		func(c *Config) { c.Campaign = false },
		func(c *Config) { c.CombatCapture = false },
		func(c *Config) { c.TestTeleport = "0,0,0" },
		func(c *Config) { c.TestInvulnerable = true },
		func(c *Config) { c.TestWeaponSwitchFixture = "parasite_weapons" },
		func(c *Config) { c.CombatProviderFile = "" },
		func(c *Config) { c.System1Model = "llm" },
		func(c *Config) { c.GameFrames = 0 },
		func(c *Config) { c.TestDisableSearch = true },
		func(c *Config) { c.TestDoorProbe = true },
		func(c *Config) { c.CheckpointControl = "control" },
		func(c *Config) { c.CheckpointRestore = "save" },
		func(c *Config) { c.TestCampaignCheckpointDiagnostic = true },
	} {
		c := base
		mutate(&c)
		if validateCampaignCombatEvaluation(c) == nil {
			t.Fatalf("invalid configuration accepted: %+v", c)
		}
	}
}

func TestCampaignCheckpointDiagnosticIsolation(t *testing.T) {
	base := Config{Host: "127.0.0.1", Campaign: true, CampaignRoute: []string{"base1", "base2", "base3"},
		CombatMode: "learned", CombatProviderFile: "weights", CombatCapture: true, FramePaced: true, GameFrames: 500,
		TracePath: "trace", TestCampaignCheckpointDiagnostic: true, CheckpointControl: "control", TestHoldPositionMap: "base2"}
	if err := validateCampaignCheckpointDiagnostic(base); err != nil {
		t.Fatal(err)
	}
	restore := base
	restore.TestHoldPositionMap, restore.CheckpointRestore, restore.CheckpointMode = "", "save", "resume"
	if err := validateCampaignCheckpointDiagnostic(restore); err != nil {
		t.Fatal(err)
	}
	restore.TestSynchronous = true
	if err := validateCampaignCheckpointDiagnostic(restore); err != nil {
		t.Fatal(err)
	}
	for _, mutate := range []func(*Config){
		func(c *Config) { c.TestSynchronous = true },
		func(c *Config) { *c = restore; c.TestCombatBarrier = true },
		func(c *Config) { *c = restore; c.TestCampaignCaptureWindow = &CampaignCaptureWindow{RouteIndex: 1} },
		func(c *Config) { c.TestCampaignCombatEvaluation = true },
		func(c *Config) { c.Host = "192.168.1.1" },
		func(c *Config) { c.TestHoldPositionMap = "base3" },
		func(c *Config) { c.CheckpointControl = "" },
		func(c *Config) { c.TestTeleport = "0,0,0" },
		func(c *Config) { c.TestInvulnerable = true },
		func(c *Config) { c.CheckpointRestore = "save"; c.CheckpointMode = "resume" },
		func(c *Config) { *c = restore; c.CheckpointMode = "fresh" },
	} {
		c := base
		mutate(&c)
		if validateCampaignCheckpointDiagnostic(c) == nil {
			t.Fatal("invalid diagnostic accepted", c)
		}
	}
}
