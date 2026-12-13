package bot

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
)

// This is a local evaluation opt-in, independent of the isolated training fixtures.
// Navigation and explicitly logged fallbacks remain under the campaign planner.
func validateCampaignCombatEvaluation(c Config) error {
	if !c.Campaign || c.GameFrames <= 0 {
		return fmt.Errorf("campaign combat evaluation requires campaign mode and a finite game frame budget")
	}
	return validateNaturalCombat(c)
}

// Keep checkpoint experiments separate from uninterrupted evaluation.
// Validate the explicitly permitted controls, then check every remaining
// field against the same isolation rules as a regular campaign.
func validateCampaignCheckpointDiagnostic(c Config) error {
	if c.TestCampaignCombatEvaluation || c.CombatLiveCompanion || c.CheckpointControl == "" ||
		len(c.CampaignRoute) < 2 || c.CombatMode != "learned" || c.MemoryFile != "" {
		return fmt.Errorf("campaign checkpoint diagnostic requires a separate learned campaign route and checkpoint control")
	}
	if c.CheckpointRestore == "" {
		if c.CheckpointMode != "" || !slices.Contains(c.CampaignRoute[:len(c.CampaignRoute)-1], c.TestHoldPositionMap) {
			return fmt.Errorf("capture requires a nonterminal map on the campaign route")
		}
		if w := c.TestCampaignCaptureWindow; w != nil {
			if err := w.validate(c.CampaignRoute, c.TestHoldPositionMap); err != nil {
				return err
			}
		}
	} else if c.CheckpointMode != "resume" || c.TestHoldPositionMap != "" || c.TestCampaignCaptureWindow != nil {
		return fmt.Errorf("campaign diagnostic restore requires resume without a hold")
	}
	if c.CheckpointRestore != "" {
		// In lockstep the restored client must wait for the broker's
		// release notification before sending its first user command.
		c.TestSynchronous = false
	}
	c.TestCampaignCheckpointDiagnostic = false
	c.TestCampaignCaptureWindow = nil
	c.TestHoldPositionMap, c.CheckpointControl, c.CheckpointRestore, c.CheckpointMode = "", "", "", ""
	return validateCampaignCombatEvaluation(c)
}

// Explicit human-session opt-in keeps the ordinary companion planner for
// following the teammate; learned combat alone owns active engagements.
func validateLiveLearnedCompanion(c Config) error {
	if c.Campaign || c.TestCampaignCombatEvaluation || c.CombatMode != "learned" {
		return fmt.Errorf("live learned companion requires companion mode and direct learned combat")
	}
	return validateNaturalCombat(c)
}

func validateNaturalCombat(c Config) error {
	fields := reflect.ValueOf(c)
	for i := 0; i < fields.NumField(); i++ {
		name := fields.Type().Field(i).Name
		if !strings.HasPrefix(name, "Test") || name == "TestCampaignCombatEvaluation" || name == "TestRCONPassword" {
			continue
		}
		// The config loader supplies this inert default even without change_map.
		if name == "TestChangeAfter" && (c.TestChangeAfter == 0 || c.TestChangeAfter == 20) {
			continue
		}
		if !fields.Field(i).IsZero() {
			return fmt.Errorf("campaign combat evaluation forbids fixture override %s", name)
		}
	}
	if c.Host != "127.0.0.1" || !c.FramePaced || !c.CombatCapture || c.TracePath == "" || c.System1Model != "" || c.System2Model != "" || c.Idle || c.TestSynchronous || c.TestCombatBarrier || c.TestTeleport != "" || c.TestTeleportAfter != "" || c.TestTeleportReturn != "" || c.TestSpawnSoldier != "" || c.TestSpawnClass != "" || c.TestCampaignGoal != "" || c.TestWalkTarget != "" || c.TestScenario != "" || c.TestSession != "" || c.TestHoldPosition || c.TestHoldPositionMap != "" || c.TestInvulnerable || c.TestInitialHealth != 0 || c.TestWeaponSwitchFixture != "" || c.TestChangeMap != "" || c.TestLight != nil || c.TestLineCross || c.CheckpointRestore != "" || c.CheckpointControl != "" {
		return fmt.Errorf("campaign combat evaluation requires an isolated loopback campaign, capture, frame pacing and natural gameplay without fixture overrides or LLMs")
	}
	if c.CombatMode != "rules" && (c.CombatMode != "learned" || c.CombatProviderFile == "") {
		return fmt.Errorf("campaign combat evaluation requires rules or direct learned with a provider")
	}
	return nil
}
