package rollout

import (
	"context"
	"database/sql"
	"time"

	"github.com/stellwerk-labs/platform-orchestrator-runner/internal/rolloutexec"
)

const curlToolName = "curl"

func (e *Engine) runCurlTask(ctx context.Context, command Command, step rolloutexec.Step, tool rolloutexec.Tool, outputs []byte) error {
	if command.Strategy == "plan" {
		return nil
	}
	parameters, err := rolloutexec.ParseCurlParameters(step.Parameters)
	if err != nil {
		return refused("steps_refused")
	}
	read, cancelRead := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	progress, err := e.Get(read, command.ID)
	cancelRead()
	if err != nil {
		return err
	}
	if result, settled := curlStepResult(progress, step.ID); settled {
		return curlTaskError(result)
	}
	abort := tool.Phase == "pre_plan" && parameters.AbortOnError
	code := "curl_not_sent"
	if now := time.Now(); command.ExpiresAt.After(now) && ctx.Err() == nil {
		status, err := e.claim(ctx, command.ID, "task:"+step.ID, false)
		if err != nil {
			return err
		}
		code = "curl_outcome_unknown"
		if status == "new" {
			wait := min(int64(parameters.Timeout), command.ExecutionLimits.TaskSeconds)
			deadline := now.Add(time.Duration(wait) * time.Second)
			if command.ExpiresAt.Before(deadline) {
				deadline = command.ExpiresAt
			}
			requestContext, cancel := context.WithDeadline(ctx, deadline)
			code = rolloutexec.ExecuteCurl(requestContext, command.Request, parameters, outputs)
			cancel()
		}
	}
	// The HTTP timeout does not cancel the transaction that settles its claim.
	store, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	result, err := e.settleCurlStep(store, command.ID, curlResult(step.ID, tool.Phase, code, abort))
	if err != nil {
		return err
	}
	return curlTaskError(result)
}

func curlStepResult(progress Progress, id string) (StepResult, bool) {
	for _, result := range progress.Steps {
		if result.ID == id {
			return result, true
		}
	}
	return StepResult{}, false
}

func curlTaskError(result StepResult) error {
	if result.Status == "failed" {
		return refused("curl_failed")
	}
	return nil
}

func (e *Engine) settleCurlStep(ctx context.Context, id string, result StepResult) (StepResult, error) {
	tx, err := e.beginCommand(ctx, id)
	if err != nil {
		return result, err
	}
	defer func() { _ = tx.Rollback() }()
	progress, err := readProgress(ctx, tx, id)
	if err != nil {
		return result, err
	}
	if previous, settled := curlStepResult(progress, result.ID); settled {
		return previous, nil
	}
	result, err = settleCurlEffect(ctx, tx, id, result)
	if err != nil {
		return result, err
	}
	if !terminal(progress.Phase) {
		setStepResult(&progress, result)
		if err = saveProgress(ctx, tx, &progress); err != nil {
			return result, err
		}
	}
	return result, tx.Commit()
}

func settleCurlEffect(ctx context.Context, tx *sql.Tx, id string, result StepResult) (StepResult, error) {
	effect, err := tx.ExecContext(ctx, `UPDATE rollout_effects SET status='done' WHERE rollout=$1 AND step=$2`, id, "task:"+result.ID)
	if err != nil {
		return result, err
	}
	started, err := effect.RowsAffected()
	if err != nil {
		return result, err
	}
	if started > 0 && result.Code == "curl_not_sent" {
		result = curlResult(result.ID, result.Phase, "curl_outcome_unknown", result.Status == "failed")
	}
	return result, nil
}

func curlResult(id, phase, code string, abort bool) StepResult {
	result := StepResult{ID: id, Phase: phase, Status: "ok", Code: code,
		Outcome: &StepOutcome{Verdict: "allow", Meaning: "HTTP endpoint accepted the request", ToolID: curlToolName, ToolName: "Curl", ToolVersion: "1"}}
	if code != "" {
		result.Status, result.Outcome.Verdict, result.Outcome.Meaning = "warning", "warning", "The HTTP request did not confirm success"
		if abort {
			result.Status, result.Outcome.Verdict, result.Outcome.Meaning = "failed", "error", "The HTTP request did not confirm success. Apply stopped."
		}
	}
	return result
}
