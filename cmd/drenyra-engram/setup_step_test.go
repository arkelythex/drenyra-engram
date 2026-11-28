// In-process tests for runClaudeStep (odd/tasks/agent-integration.md S4): the
// per-step timeout must be hard even when the claude process leaves a child
// holding its output pipe open.
package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRunClaudeStepTimeoutIsHard(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "claude")
	// The child sleep inherits the output pipe, so only WaitDelay can bound Wait.
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nsleep 30 &\nsleep 30\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	saved := setupStepTimeout
	setupStepTimeout = 200 * time.Millisecond
	t.Cleanup(func() { setupStepTimeout = saved })

	var out strings.Builder
	start := time.Now()
	err := runClaudeStep(bin, []string{"mcp", "remove", "--scope", "user", "drenyra-engram"}, &out)
	elapsed := time.Since(start)
	if err == nil || !strings.Contains(err.Error(), "timed out after") {
		t.Fatalf("err = %v, want a timeout error", err)
	}
	if !strings.Contains(err.Error(), "claude mcp remove --scope user drenyra-engram") {
		t.Fatalf("timeout error must name the step, got %v", err)
	}
	if limit := setupStepTimeout + setupStepWaitDelay + 2*time.Second; elapsed > limit {
		t.Fatalf("runClaudeStep returned after %s, want under %s", elapsed, limit)
	}
}
