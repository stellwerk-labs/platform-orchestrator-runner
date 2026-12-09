package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stellwerk-labs/platform-orchestrator-runner/internal/rollout"
	"github.com/stretchr/testify/require"
)

// The Data Plane refuses every pipeline, the default one included, for a
// Runner that does not announce the recipe capability. An example that ships
// an empty list produces an agent that registers fine and never deploys.
func TestNativeExamplesAnnounceTheRecipeCapability(t *testing.T) {
	examples, err := filepath.Glob("../../docs/examples/native/*.json")
	require.NoError(t, err)
	require.NotEmpty(t, examples)
	for _, example := range examples {
		t.Run(filepath.Base(example), func(t *testing.T) {
			raw, err := os.ReadFile(example)
			require.NoError(t, err)
			var cfg rolloutConfig
			decoder := json.NewDecoder(bytes.NewReader(raw))
			decoder.DisallowUnknownFields()
			require.NoError(t, decoder.Decode(&cfg))
			require.Contains(t, cfg.Capabilities, rollout.RecipeCapability)
		})
	}
}
