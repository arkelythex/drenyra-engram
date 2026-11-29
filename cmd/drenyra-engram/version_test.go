package main

import (
	"strings"
	"testing"

	"github.com/arkelythex/drenyra-engram/internal/server"
)

// TestCLIVersion pins the version command: every spelling prints the same
// engine version the MCP serverInfo reports, on stdout, with exit 0.
func TestCLIVersion(t *testing.T) {
	want := "drenyra-engram " + server.EngineVersion() + "\n"
	for _, arg := range []string{"version", "--version", "-v"} {
		stdout, stderr, code := runCLI(t, arg)
		if code != 0 {
			t.Fatalf("%s: exit %d, want 0 (stderr %q)", arg, code, stderr)
		}
		if stdout != want {
			t.Fatalf("%s: stdout %q, want %q", arg, stdout, want)
		}
		if stderr != "" {
			t.Fatalf("%s: stderr %q, want empty", arg, stderr)
		}
	}
}

// TestCLIVersionRejectsArguments keeps the command strict: extra arguments
// are a usage error, not silently ignored.
func TestCLIVersionRejectsArguments(t *testing.T) {
	stdout, stderr, code := runCLI(t, "version", "extra")
	if code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	if stdout != "" {
		t.Fatalf("stdout %q, want empty", stdout)
	}
	if !strings.Contains(stderr, "version takes no arguments") {
		t.Fatalf("stderr %q, want usage error", stderr)
	}
}

// TestCLIUsageShowsCurrentVersion guards against a stale hard-coded banner.
func TestCLIUsageShowsCurrentVersion(t *testing.T) {
	stdout, _, code := runCLI(t, "help")
	if code != 0 {
		t.Fatalf("help exit %d, want 0", code)
	}
	first := strings.SplitN(stdout, "\n", 2)[0]
	if !strings.Contains(first, "v"+server.EngineVersion()) {
		t.Fatalf("usage banner %q does not show v%s", first, server.EngineVersion())
	}
	if !strings.Contains(stdout, "drenyra-engram version") {
		t.Fatal("usage does not list the version command")
	}
}
