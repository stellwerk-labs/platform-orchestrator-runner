//go:build integration

package rollout

import (
	"encoding/json"
	"testing"

	"github.com/stellwerk-labs/platform-orchestrator-runner/internal/rolloutexec"
	"github.com/stretchr/testify/require"
)

func TestPostgresValidatesCapturedManifestBeforeOpenTofu(t *testing.T) {
	for _, test := range []struct {
		name, manifest, tool, phase string
	}{
		{"valid", `{"environment_id":"test","workloads":{"web":{"resources":{"db":{"type":"postgres","params":{"size":9007199254740993}}}}}}`, rolloutexec.ManifestValidationToolID, "awaiting_approval"},
		{"invalid", `{"environment_id":"test","workloads":{"web":{"resources":{"db":{}}}}}`, rolloutexec.ManifestValidationToolID, "failed"},
		{"legacy", `{"environment_id":"test","workloads":{"web":{"resources":{"db":{}}}}}`, "validate-manifest", "awaiting_approval"},
	} {
		t.Run(test.name, func(t *testing.T) {
			f, trace, _ := canonicalFixture(t, "reviewed", "opentofu")
			addTask(t, f, "pre_plan", "read_only", `import json,sys
r=json.load(sys.stdin)
print(json.dumps({'version':1,'task_id':r['task_id'],'effect_id':r['effect_id'],'decision':'allow','category':'ok','outputs':{}}))
`)
			f.config.Executor.Tools[0].ID = "validate-manifest"
			f.config.Executor.Capabilities = append(f.config.Executor.Capabilities, rolloutexec.ManifestValidationCapability)
			openPostgresFixture(t, f)
			f.command.RequiredCapabilities = append(f.command.RequiredCapabilities, rolloutexec.ManifestValidationCapability)
			f.command.Steps = []rolloutexec.Step{{ID: "manifest", ToolID: test.tool, Parameters: json.RawMessage(`{}`)}}
			f.command.Request.Manifest = json.RawMessage(test.manifest)
			_, err := f.engine.Submit(t.Context(), f.signed(t, f.command))
			require.NoError(t, err)
			progress := waitPhase(t, f.engine, f.command.ID, test.phase)
			require.Len(t, progress.Steps, 1)
			if test.phase == "failed" {
				require.Equal(t, "task_failed", progress.ErrorCode)
				require.NoFileExists(t, trace, "OpenTofu must not run after manifest validation fails")
			} else {
				require.Equal(t, "ok", progress.Steps[0].Status)
				require.Equal(t, 1, operationCount(t, trace, "plan"))
				require.Zero(t, operationCount(t, trace, "apply"))
			}
		})
	}
}
