//go:build integration

package rollout

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
	"time"

	"github.com/dbos-inc/dbos-transact-golang/dbos"
	"github.com/google/uuid"
	"github.com/stellwerk-labs/platform-orchestrator-runner/internal/signedcontrol"
	"github.com/stretchr/testify/require"
)

// stateGuardFixture is a direct apply on the Native engine whose local state
// file does not exist yet, so OpenTofu shows an empty state.
func stateGuardFixture(t *testing.T, recorded bool) (*fixture, string) {
	t.Helper()
	f, trace, admin := postgresFixture(t, "apply")
	restrictControlRuntime(t, f, admin)
	f.command.ID, f.command.EnvironmentID = uuid.NewString(), uuid.NewString()
	f.command.Request.ID, f.command.Request.EnvironmentID = f.command.ID, f.command.EnvironmentID
	f.command.StateGuard = &StateGuard{StepID: "state-guard", RecordedResources: &recorded}
	return f, trace
}

func decideStateGuard(t *testing.T, f *fixture, execution SignedCommand, held Progress, action string) signedcontrol.Result {
	t.Helper()
	request := signedcontrol.Request{Version: signedcontrol.Version, ID: uuid.NewString(), RolloutID: f.command.ID, OrgID: f.command.OrgID, EnvironmentID: f.command.EnvironmentID, Target: signedcontrol.Target(*f.command.NativeTarget), ExecutionDigest: digest(execution.Payload), ActorID: uuid.NewString(), Action: action, Subject: held.Subject, IssuedAt: time.Now().UTC(), ExpiresAt: f.command.ExpiresAt}
	receipt, err := f.engine.AcceptControl(t.Context(), signNativeControl(t, f, request))
	require.NoError(t, err)
	return receiptResult(t, receipt)
}

func TestPostgresStateGuardHoldsAnEmptyStateUntilApproved(t *testing.T) {
	f, trace := stateGuardFixture(t, true)
	execution := f.signed(t, f.command)
	_, err := f.engine.Submit(t.Context(), execution)
	require.NoError(t, err)
	held := waitPhase(t, f.engine, f.command.ID, "awaiting_approval")
	require.Equal(t, []StepResult{{ID: "state-guard", Phase: "pre_plan", Status: "held", Code: "state_empty", Outcome: &StepOutcome{Verdict: "hold", Meaning: "State is empty although the platform recorded resources", ToolID: "state-guard", ToolName: "State guard"}}}, held.Steps)
	subject := sha256.Sum256([]byte("stellwerk.state-guard/v1\n" + digest(execution.Payload)))
	require.Equal(t, hex.EncodeToString(subject[:]), held.Subject, "the approval subject is bound to the signed command")
	require.NoError(t, f.engine.stateGuard(t.Context(), f.command.ID))
	again, err := f.engine.Get(t.Context(), f.command.ID)
	require.NoError(t, err)
	require.Equal(t, held.Steps, again.Steps, "a recorded guard ran again")
	require.Equal(t, 1, operationCount(t, trace, "show"), "a recorded guard read the state again")
	require.Never(t, func() bool { return operationCount(t, trace, "init") > 1 }, time.Second, 50*time.Millisecond, "a held rollout prepared its apply")
	require.Zero(t, operationCount(t, trace, "apply"), "a held state guard applied")

	result := decideStateGuard(t, f, execution, held, "approve")
	require.Equal(t, "applied", result.Outcome)
	completed := waitPhase(t, f.engine, f.command.ID, "completed")
	require.True(t, completed.InfrastructureApplied)
	require.Equal(t, 1, operationCount(t, trace, "apply"))
}

func TestPostgresStateGuardDenialEndsWithoutApply(t *testing.T) {
	f, trace := stateGuardFixture(t, true)
	execution := f.signed(t, f.command)
	_, err := f.engine.Submit(t.Context(), execution)
	require.NoError(t, err)
	held := waitPhase(t, f.engine, f.command.ID, "awaiting_approval")

	require.Equal(t, "denied", decideStateGuard(t, f, execution, held, "deny").Phase)
	require.Eventually(t, func() bool {
		rows, err := dbos.ListWorkflows(f.engine.durable, dbos.WithFilterWorkflowIDs(f.command.ID))
		return err == nil && len(rows) == 1 && rows[0].Status == dbos.WorkflowStatusSuccess
	}, 10*time.Second, 20*time.Millisecond, "the denied rollout's workflow never ended")
	denied := waitPhase(t, f.engine, f.command.ID, "denied")
	require.False(t, denied.InfrastructureApplied)
	require.Zero(t, operationCount(t, trace, "apply"), "a denied state guard applied")
	require.Equal(t, 1, operationCount(t, trace, "init"), "a denied rollout prepared an apply")
}

func TestPostgresStateGuardPassesWithoutHold(t *testing.T) {
	t.Run("nothing recorded", func(t *testing.T) {
		f, trace := stateGuardFixture(t, false)
		_, err := f.engine.Submit(t.Context(), f.signed(t, f.command))
		require.NoError(t, err)
		completed := waitPhase(t, f.engine, f.command.ID, "completed")
		require.Equal(t, "No recorded resources to protect", completed.Steps[0].Outcome.Meaning)
		require.Zero(t, operationCount(t, trace, "show"), "the guard read a state it does not need")
		require.Equal(t, 1, operationCount(t, trace, "apply"))
	})
	t.Run("state holds resources", func(t *testing.T) {
		f, trace := stateGuardFixture(t, true)
		earlier := f.command
		earlier.ID, earlier.StateGuard = uuid.NewString(), nil
		earlier.Request.ID = earlier.ID
		_, err := f.engine.Submit(t.Context(), f.signed(t, earlier))
		require.NoError(t, err)
		waitPhase(t, f.engine, earlier.ID, "completed")
		_, err = f.engine.Submit(t.Context(), f.signed(t, f.command))
		require.NoError(t, err)
		completed := waitPhase(t, f.engine, f.command.ID, "completed")
		require.Equal(t, StepResult{ID: "state-guard", Phase: "pre_plan", Status: "ok", Outcome: &StepOutcome{Verdict: "allow", Meaning: "State holds resources", ToolID: "state-guard", ToolName: "State guard"}}, completed.Steps[0])
		require.Equal(t, 1, operationCount(t, trace, "show"))
		require.Equal(t, 2, operationCount(t, trace, "apply"))
	})
}
