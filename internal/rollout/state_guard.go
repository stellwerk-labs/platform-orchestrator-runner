package rollout

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"slices"
)

// stateGuard runs the built-in state guard step once. When the Data Plane
// recorded resources but the state this apply would write is empty, it holds
// the rollout in the ordinary approval gate, bound to this exact command.
func (e *Engine) stateGuard(ctx context.Context, id string) error {
	command, err := e.checkedCommand(ctx, id)
	if err != nil {
		return err
	}
	guard := *command.StateGuard
	p, err := e.Get(ctx, id)
	if err != nil || hasStep(p, guard.StepID) {
		return err
	}
	empty := false
	if guard.RecordedResources {
		if empty, err = e.executor.StateEmpty(ctx, command.Request); err != nil {
			return refused("state_guard_failed")
		}
	}
	tx, err := e.beginCommand(ctx, id)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if p, err = readProgress(ctx, tx, id); err != nil || hasStep(p, guard.StepID) {
		return err
	}
	if terminal(p.Phase) {
		return refused("rollout_stopped")
	}
	result := StepResult{ID: guard.StepID, Phase: "pre_plan", Status: "ok", Outcome: &StepOutcome{Verdict: "allow", Meaning: "State holds resources", ToolID: "state-guard", ToolName: "State guard"}}
	if !guard.RecordedResources {
		result.Outcome.Meaning = "No recorded resources to protect"
	}
	if empty {
		var commandDigest string
		if err = tx.QueryRowContext(ctx, `SELECT digest FROM rollout_commands WHERE id=$1`, id).Scan(&commandDigest); err != nil {
			return err
		}
		subject := sha256.Sum256([]byte("stellwerk.state-guard/v1\n" + commandDigest))
		result.Status, result.Code = "held", "state_empty"
		result.Outcome.Verdict, result.Outcome.Meaning = "hold", "State is empty although the platform recorded resources"
		p.Phase, p.Subject = "awaiting_approval", hex.EncodeToString(subject[:])
	}
	p.Steps = append(p.Steps, result)
	if err = saveProgress(ctx, tx, &p); err != nil {
		return err
	}
	return tx.Commit()
}

func hasStep(p Progress, id string) bool {
	return slices.ContainsFunc(p.Steps, func(step StepResult) bool { return step.ID == id })
}

func stateGuardHeld(p Progress) bool {
	return slices.ContainsFunc(p.Steps, func(step StepResult) bool { return step.Status == "held" })
}
