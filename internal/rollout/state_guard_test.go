package rollout

import (
	"testing"

	"github.com/stellwerk-labs/platform-orchestrator-runner/internal/rolloutexec"
	"github.com/stretchr/testify/require"
)

func TestStateGuardNeedsTheNativeEngineAndADirectApply(t *testing.T) {
	native := &Engine{config: Config{Postgres: &PostgresConfig{}}}
	recorded := true
	guarded := func(strategy string, steps ...rolloutexec.Step) Command {
		return Command{Strategy: strategy, Steps: steps, StateGuard: &StateGuard{StepID: "state-guard", RecordedResources: &recorded}}
	}
	require.True(t, native.validStateGuard(guarded("apply")))
	require.True(t, native.validStateGuard(guarded("destroy")))
	for name, command := range map[string]Command{
		"reviewed":      guarded("reviewed"),
		"saved apply":   guarded("apply_saved"),
		"plan":          guarded("plan"),
		"step conflict": guarded("apply", rolloutexec.Step{ID: "state-guard", ToolID: "validate-manifest"}),
		"bad step id":   {Strategy: "apply", StateGuard: &StateGuard{StepID: "state guard", RecordedResources: &recorded}},
		"missing fact":  {Strategy: "apply", StateGuard: &StateGuard{StepID: "state-guard"}},
	} {
		require.False(t, native.validStateGuard(command), name)
	}
	require.False(t, (&Engine{}).validStateGuard(guarded("apply")), "the local engine has no signed approval gate")
}
