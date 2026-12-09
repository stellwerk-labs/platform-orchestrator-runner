package runner

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLocalCommandCancellationStopsChildProcesses(t *testing.T) {
	late := filepath.Join(t.TempDir(), "late-effect")
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	_, err := runLocalCommand(ctx, "/bin/sh", "-c", `trap '' INT; (sleep 1; touch "$1") & wait`, "sh", late)
	if err == nil {
		t.Fatal("canceled local command succeeded")
	}
	time.Sleep(800 * time.Millisecond)
	if _, err := os.Stat(late); !os.IsNotExist(err) {
		t.Fatal("child process survived local command cancellation")
	}
}

// The inputs are what `tofu show -json` prints for a state that is missing or
// destroyed, holds only root outputs, or holds a resource in a child module.
func TestStateEmptyCountsResourcesAndRootOutputs(t *testing.T) {
	for _, test := range []struct {
		name  string
		shown string
		empty bool
	}{
		{"missing or destroyed", `{"format_version":"1.0"}`, true},
		{"empty values", `{"format_version":"1.0","values":{"root_module":{}}}`, true},
		{"root outputs only", `{"format_version":"1.0","values":{"outputs":{"platform_orchestrator_metadata":{"sensitive":false,"value":{}}},"root_module":{}}}`, false},
		{"child module resource", `{"format_version":"1.0","values":{"root_module":{"child_modules":[{"address":"module.marker","resources":[{"address":"module.marker.terraform_data.marker","mode":"managed","type":"terraform_data","name":"marker"}]}]}}}`, false},
	} {
		empty, err := stateEmpty([]byte(test.shown))
		if err != nil || empty != test.empty {
			t.Fatalf("%s: got %v, %v", test.name, empty, err)
		}
	}
	if _, err := stateEmpty([]byte("Error: backend unreachable")); err == nil {
		t.Fatal("unreadable output counted as a state")
	}
}
