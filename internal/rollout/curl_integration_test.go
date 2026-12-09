//go:build integration

package rollout

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stellwerk-labs/platform-orchestrator-runner/internal/rolloutexec"
	"github.com/stretchr/testify/require"
)

func curlFixture(t *testing.T, strategy string) (*fixture, string) {
	t.Helper()
	f, trace := publishedFixture(t, strategy, "opentofu")
	f.command.ID, f.command.EnvironmentID = uuid.NewString(), uuid.NewString()
	f.command.Request.ID, f.command.Request.EnvironmentID = f.command.ID, f.command.EnvironmentID
	f.command.Request.Manifest = json.RawMessage(`{"workloads":{"web":{}},"shared":{"number":9007199254740993}}`)
	f.command.RequiredCapabilities = append(f.command.RequiredCapabilities, rolloutexec.CurlCapability)
	f.config.Executor.Capabilities = append(f.config.Executor.Capabilities, rolloutexec.CurlCapability)
	openPostgresFixture(t, f)
	return f, trace
}

func curlStep(t *testing.T, id, tool string, parameters rolloutexec.CurlParameters) rolloutexec.Step {
	t.Helper()
	raw, err := json.Marshal(parameters)
	require.NoError(t, err)
	return rolloutexec.Step{ID: id, ToolID: tool, Parameters: raw}
}

func TestPostgresCurlWarningsAndPreAbort(t *testing.T) {
	for _, abort := range []bool{false, true} {
		name := "continue"
		if abort {
			name = "abort"
		}
		t.Run(name, func(t *testing.T) {
			f, trace := curlFixture(t, "apply")
			var preCalls atomic.Int32
			contexts := make(chan []byte, 1)
			endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/pre" {
					preCalls.Add(1)
					if r.URL.Query().Get("number") != "9007199254740993" {
						t.Error("pre curl lost exact manifest number")
					}
				} else {
					data, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
					if err != nil {
						t.Error(err)
					}
					contexts <- data
				}
				w.WriteHeader(http.StatusBadGateway)
				_, _ = w.Write([]byte("CURL_PRIVATE_RESPONSE"))
			}))
			defer endpoint.Close()
			f.command.Steps = []rolloutexec.Step{
				curlStep(t, "pre-http", rolloutexec.CurlPreDeploy, rolloutexec.CurlParameters{URL: endpoint.URL + "/pre", Timeout: 2, AbortOnError: abort, Query: map[string]string{"number": "/manifest/shared/number"}}),
				curlStep(t, "post-http", rolloutexec.CurlPostDeploy, rolloutexec.CurlParameters{URL: endpoint.URL + "/post", Timeout: 2, Method: http.MethodPost, SendContext: true}),
			}
			signed := f.signed(t, f.command)
			_, err := f.engine.Submit(t.Context(), signed)
			require.NoError(t, err)
			if abort {
				result := waitPhase(t, f.engine, f.command.ID, "failed")
				require.Equal(t, "curl_failed", result.ErrorCode)
				require.NoFileExists(t, trace)
				require.Empty(t, contexts)
			} else {
				result := waitPhase(t, f.engine, f.command.ID, "completed")
				require.True(t, result.InfrastructureApplied)
				require.Len(t, result.Steps, 2)
				require.Equal(t, "warning", result.Steps[0].Status)
				require.Equal(t, "warning", result.Steps[1].Status)
				require.Equal(t, "curl_http_error", result.Steps[1].Code)
				progressJSON, err := json.Marshal(result)
				require.NoError(t, err)
				require.NotContains(t, string(progressJSON), endpoint.URL)
				require.NotContains(t, string(progressJSON), "CURL_PRIVATE_RESPONSE")
				require.Equal(t, 1, operationCount(t, trace, "apply"))
				body := <-contexts
				require.Contains(t, string(body), f.command.ID)
				require.Contains(t, string(body), "PRIVATE_PIPELINE_VALUE")
				require.NotContains(t, string(body), "CURL_PRIVATE_RESPONSE")
			}
			_, err = f.engine.Submit(t.Context(), signed)
			require.NoError(t, err)
			require.EqualValues(t, 1, preCalls.Load(), "replaying the command must not send another HTTP request")
		})
	}
}

func TestPostgresCurlSavedApplyRunsAfterApproval(t *testing.T) {
	f, trace := curlFixture(t, "plan")
	var calls atomic.Int32
	endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer endpoint.Close()
	f.command.PlanBase = &PlanBase{BaseDeploymentID: emptyPlanBase}
	f.command.Approval = Approval{Mode: "local", PolicyID: f.command.Recipe.ID, PolicyVersion: "1"}
	f.command.Steps = []rolloutexec.Step{curlStep(t, "pre-http", rolloutexec.CurlPreDeploy, rolloutexec.CurlParameters{URL: endpoint.URL, Timeout: 2})}
	_, err := f.engine.Submit(t.Context(), f.signed(t, f.command))
	require.NoError(t, err)
	waitPhase(t, f.engine, f.command.ID, "completed")
	require.Zero(t, calls.Load(), "a plan is read-only")
	child := savedCommand(t, f, f.command, uuid.NewString())
	f.command = child
	signed := f.signed(t, child)
	_, err = f.engine.Submit(t.Context(), signed)
	require.NoError(t, err)
	held := waitPhase(t, f.engine, child.ID, "awaiting_approval")
	require.Zero(t, calls.Load())
	decideStateGuard(t, f, signed, held, "approve")
	result := waitPhase(t, f.engine, child.ID, "completed")
	require.True(t, result.InfrastructureApplied)
	require.EqualValues(t, 1, calls.Load())
	require.Equal(t, 1, operationCount(t, trace, "apply"))
}

func TestPostgresCurlAbandonedClaimIsNeverResent(t *testing.T) {
	t.Run("live", func(t *testing.T) { testAbandonedCurlClaim(t, false) })
	t.Run("expired", func(t *testing.T) { testAbandonedCurlClaim(t, true) })
}

func testAbandonedCurlClaim(t *testing.T, expired bool) {
	t.Helper()
	f, _ := curlFixture(t, "apply")
	var calls atomic.Int32
	endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer endpoint.Close()
	step := curlStep(t, "pre-http", rolloutexec.CurlPreDeploy, rolloutexec.CurlParameters{URL: endpoint.URL, Timeout: 2, AbortOnError: true})
	f.command.Steps = []rolloutexec.Step{step}
	if expired {
		f.command.ExpiresAt = time.Now().Add(-time.Second)
	}
	command, err := f.engine.verify(f.signed(t, f.command))
	require.NoError(t, err)
	storeNativeLogCommand(t, f, command)
	status, err := f.engine.claim(t.Context(), command.ID, "task:"+step.ID, false)
	require.NoError(t, err)
	require.Equal(t, "new", status)
	reopenPostgres(t, f)
	tool, ok := f.engine.toolForStep(command, step.ID)
	require.True(t, ok)
	requireCode(t, f.engine.runCurlTask(t.Context(), command, step, tool, nil), "curl_failed")
	requireCode(t, f.engine.runCurlTask(t.Context(), command, step, tool, nil), "curl_failed")
	require.Zero(t, calls.Load())
	result, err := f.engine.Get(t.Context(), command.ID)
	require.NoError(t, err)
	require.Equal(t, "curl_outcome_unknown", result.Steps[0].Code)
}

func TestPostgresCurlSettlementDoesNotOverwritePriorDecision(t *testing.T) {
	f, _ := curlFixture(t, "apply")
	step := curlStep(t, "pre-http", rolloutexec.CurlPreDeploy, rolloutexec.CurlParameters{URL: "https://example.test", Timeout: 2, AbortOnError: true})
	f.command.Steps = []rolloutexec.Step{step}
	command, err := f.engine.verify(f.signed(t, f.command))
	require.NoError(t, err)
	storeNativeLogCommand(t, f, command)
	first, err := f.engine.settleCurlStep(t.Context(), command.ID, curlResult(step.ID, "pre_plan", "curl_outcome_unknown", true))
	require.NoError(t, err)
	late, err := f.engine.settleCurlStep(t.Context(), command.ID, curlResult(step.ID, "pre_plan", "", false))
	require.NoError(t, err)
	require.Equal(t, first, late)
	requireCode(t, curlTaskError(late), "curl_failed")
}

func TestPostgresCurlExpiredAfterApplyEndsWithWarning(t *testing.T) {
	f, _ := curlFixture(t, "apply")
	step := curlStep(t, "post-http", rolloutexec.CurlPostDeploy, rolloutexec.CurlParameters{URL: "https://example.test", Timeout: 2})
	f.command.Steps = []rolloutexec.Step{step}
	f.command.ExpiresAt = time.Now().UTC().Add(3 * time.Second)
	storedPostApply(t, f)
	require.Eventually(t, func() bool { return time.Now().After(f.command.ExpiresAt) }, 4*time.Second, 20*time.Millisecond)
	require.NoError(t, f.engine.runStage(t.Context(), f.command.ID, "post-tasks", f.engine.post))
	result, err := f.engine.Get(t.Context(), f.command.ID)
	require.NoError(t, err)
	require.Equal(t, "completed", result.Phase)
	require.True(t, result.InfrastructureApplied)
	require.Len(t, result.Steps, 1)
	require.Equal(t, "curl_not_sent", result.Steps[0].Code)
}
