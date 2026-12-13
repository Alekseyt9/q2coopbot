package bot

import (
	"encoding/json"
	"fmt"

	"q2coopbot/internal/harness"
	"q2coopbot/internal/harness/checkpoint"
	"q2coopbot/internal/quake"
)

type checkpointRestoreReceipt struct {
	Version       int               `json:"version"`
	SourceID      string            `json:"source_id"`
	Mode          string            `json:"mode"`
	Participant   string            `json:"participant"`
	SourceFrame   int               `json:"source_frame"`
	Frame         int               `json:"frame"`
	Generation    int               `json:"generation"`
	SelfEntity    int               `json:"self_entity"`
	Planner       PlannerCheckpoint `json:"planner"`
	RunnerElapsed *int              `json:"runner_elapsed,omitempty"`
}

// Called before the first planner update or scripted command after signon.
func (c *Client) restoreCheckpointSnapshot(s quake.Snapshot) error {
	source := c.checkpointRestore
	if source == nil || c.checkpointRestored {
		return nil
	}
	if c.checkpointMode == "combat" {
		return c.restoreCombatCheckpointSnapshot(s)
	}
	if source.Boundary != "" || len(source.Combat) > 0 {
		return fmt.Errorf("combat checkpoint requires a dedicated combat restore mode")
	}
	if s.Map != source.Map || c.decoder.PlayerNumber != source.SelfEntity || c.spawncount == source.Generation {
		return fmt.Errorf("checkpoint restore native identity/generation mismatch")
	}
	var state PlannerCheckpoint
	if c.checkpointMode == "resume" {
		if err := json.Unmarshal(source.Planner, &state); err != nil {
			return err
		}
	}
	turbine := state.TurbineSwim && c.combatControl.campaignEvaluation && c.scenario == nil
	if s.Frame < 1 || !s.OnGround && !turbine {
		return nil
	}
	if s.Health <= 0 {
		return fmt.Errorf("checkpoint restore requires a living actor")
	}
	if c.checkpointMode != "resume" && c.checkpointMode != "fresh" {
		return fmt.Errorf("unknown checkpoint mode")
	}
	if c.checkpointMode == "fresh" && c.scenario != nil {
		return fmt.Errorf("fresh scenario would replay placement; use resume or omit scenario")
	}
	next := *c.planner
	var runner *harness.Runner
	receipt := checkpointRestoreReceipt{Version: 1, SourceID: source.ID, Mode: c.checkpointMode, Participant: c.name, SourceFrame: source.Frame, Frame: s.Frame, Generation: c.spawncount, SelfEntity: c.decoder.PlayerNumber}
	if c.checkpointMode == "resume" {
		if (len(source.Runner) > 0) != (c.scenario != nil) {
			return fmt.Errorf("runner checkpoint/config mismatch")
		}
		if c.scenario != nil {
			var state harness.RunnerCheckpoint
			if err := json.Unmarshal(source.Runner, &state); err != nil {
				return err
			}
			var err error
			runner, err = harness.RestoreRunnerCheckpoint(c.scenario.Scenario, state, harness.Input{Frame: s.Frame, Generation: c.spawncount, Map: s.Map, Self: s.Self, OnGround: s.OnGround, Health: s.Health})
			if err != nil {
				return err
			}
			receipt.RunnerElapsed = &state.Elapsed
		}
		if err := next.restorePlannerCheckpoint(state, s, c.root, turbine); err != nil {
			return err
		}
	} else {
		next.setMap(s.Map, c.root)
		next.World.Snapshot = s
	}
	var err error
	receipt.Planner, err = next.capturePlannerCheckpoint(turbine)
	if err != nil {
		return err
	}
	if err = checkpoint.WriteCapture(c.checkpointControl+".restored.json", receipt); err != nil {
		return err
	}
	c.planner = &next
	if c.testSynchronous && c.combatControl.campaignEvaluation && c.checkpointMode == "resume" {
		c.firstMoveFrame, c.lastMoveFrame = -1, s.Frame-1
		c.checkpointHeld = &checkpoint.CaptureRequest{Version: 1, ID: source.ID, Map: s.Map, Frame: s.Frame, Generation: c.spawncount, Boundary: checkpoint.CampaignResumeBoundary}
	}
	if runner != nil {
		c.scenario = runner
	}
	c.checkpointRestored = true
	return nil
}
