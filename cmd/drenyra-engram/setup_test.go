// `setup claude-code` (odd/tasks/agent-integration.md S4): registers the MCP
// server and installs the plugin through the claude CLI. The tests replace the
// claude CLI with a recording fake via $DRENYRA_CLAUDE_BIN and point HOME at a
// temporary directory, so they never touch the real user configuration.
package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const validSetupScope = `{"kind":"company","organizationId":"org-1","companyId":"20100039201","ruc":"20100039201","period":"202611"}`

// fakeClaude writes a claude stand-in that records each invocation's
// arguments (NUL-separated, one invocation per line). `mcp remove` succeeds
// when registered is true and otherwise fails like the real CLI does for an
// absent server; the invocation whose first two arguments equal failOn fails
// with an unrelated error.
func fakeClaude(t *testing.T, failOn string, registered bool) (bin, log string) {
	t.Helper()
	dir := t.TempDir()
	log = filepath.Join(dir, "calls.log")
	bin = filepath.Join(dir, "claude")
	removeAbsent := "echo 'No MCP server named \"drenyra-engram\" in user scope' >&2; exit 1"
	if registered {
		removeAbsent = "exit 0"
	}
	script := "#!/bin/sh\n" +
		"for a in \"$@\"; do printf '%s\\0' \"$a\" >> '" + log + "'; done\n" +
		"printf '\\n' >> '" + log + "'\n" +
		"if [ \"$1 $2\" = '" + failOn + "' ]; then echo 'fake claude failure' >&2; exit 1; fi\n" +
		"if [ \"$1 $2\" = 'mcp remove' ]; then " + removeAbsent + "; fi\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake claude: %v", err)
	}
	return bin, log
}

func readCalls(t *testing.T, log string) [][]string {
	t.Helper()
	raw, err := os.ReadFile(log)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatalf("read calls: %v", err)
	}
	var calls [][]string
	for _, line := range strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n") {
		calls = append(calls, strings.Split(strings.TrimSuffix(line, "\x00"), "\x00"))
	}
	return calls
}

type mcpServerConfig struct {
	Type    string            `json:"type"`
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env"`
}

func decodeServerConfig(t *testing.T, raw string) mcpServerConfig {
	t.Helper()
	var cfg mcpServerConfig
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		t.Fatalf("MCP server config is not valid JSON: %v\n%s", err, raw)
	}
	return cfg
}

func TestCLISetupClaudeCodeDefaults(t *testing.T) {
	home := t.TempDir()
	bin, log := fakeClaude(t, "", false)
	stdout, stderr, code := runCLIEnv(t, []string{"HOME=" + home, "DRENYRA_CLAUDE_BIN=" + bin}, "setup", "claude-code")
	if code != 0 {
		t.Fatalf("setup exit = %d, stderr = %q", code, stderr)
	}
	calls := readCalls(t, log)
	if len(calls) != 4 {
		t.Fatalf("setup must run 4 claude commands, got %d: %q", len(calls), calls)
	}
	if got := strings.Join(calls[0], " "); got != "mcp remove --scope user drenyra-engram" {
		t.Fatalf("first call = %q, want the user-scope removal attempt", got)
	}
	calls = calls[1:]
	wantDB := filepath.Join(home, ".drenyra-engram", "engram.db")
	add := calls[0]
	if len(add) != 6 || strings.Join(add[:5], " ") != "mcp add-json --scope user drenyra-engram" {
		t.Fatalf("first call = %q, want mcp add-json --scope user drenyra-engram <json>", add)
	}
	cfg := decodeServerConfig(t, add[5])
	if cfg.Type != "stdio" || cfg.Command != "drenyra-engram" {
		t.Fatalf("server config = %+v, want stdio drenyra-engram", cfg)
	}
	if strings.Join(cfg.Args, " ") != "mcp --db "+wantDB {
		t.Fatalf("server args = %q, want mcp --db %s", cfg.Args, wantDB)
	}
	if len(cfg.Env) != 1 || cfg.Env["DRENYRA_FISCAL_RUNTIME_MODE"] != "enforce" {
		t.Fatalf("server env = %v, want only DRENYRA_FISCAL_RUNTIME_MODE=enforce", cfg.Env)
	}
	if got := strings.Join(calls[1], " "); got != "plugin marketplace add arkelythex/drenyra-engram" {
		t.Fatalf("second call = %q", got)
	}
	if got := strings.Join(calls[2], " "); got != "plugin install drenyra-engram@drenyra-engram" {
		t.Fatalf("third call = %q", got)
	}
	info, err := os.Stat(filepath.Dir(wantDB))
	if err != nil {
		t.Fatalf("setup must create the data directory: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o700 {
		t.Fatalf("data directory mode = %o, want 700", perm)
	}
	if _, err := os.Stat(wantDB); !os.IsNotExist(err) {
		t.Fatalf("setup must not create the database itself (the store does on first open), stat err = %v", err)
	}
	if !strings.Contains(stdout, wantDB) {
		t.Fatalf("stdout must report the database path, got %q", stdout)
	}
}

func TestCLISetupClaudeCodeFlags(t *testing.T) {
	home := t.TempDir()
	work := t.TempDir()
	bin, log := fakeClaude(t, "", false)
	cmdEnv := []string{"HOME=" + home, "DRENYRA_CLAUDE_BIN=" + bin}
	_, stderr, code := runCLIEnvDir(t, work, cmdEnv,
		"setup", "claude-code", "--db", "data/books.db", "--mode", "legacy_compat", "--scope", validSetupScope, "--no-plugin")
	if code != 0 {
		t.Fatalf("setup exit = %d, stderr = %q", code, stderr)
	}
	calls := readCalls(t, log)
	if len(calls) != 2 {
		t.Fatalf("--no-plugin must run only the removal attempt and the MCP registration, got %q", calls)
	}
	cfg := decodeServerConfig(t, calls[1][5])
	wantDB := filepath.Join(work, "data", "books.db")
	if cfg.Args[2] != wantDB {
		t.Fatalf("--db must be made absolute: got %q, want %q", cfg.Args[2], wantDB)
	}
	if cfg.Env["DRENYRA_FISCAL_RUNTIME_MODE"] != "legacy_compat" {
		t.Fatalf("mode env = %q", cfg.Env["DRENYRA_FISCAL_RUNTIME_MODE"])
	}
	var scope map[string]string
	if err := json.Unmarshal([]byte(cfg.Env["DRENYRA_DEFAULT_SCOPE"]), &scope); err != nil {
		t.Fatalf("DRENYRA_DEFAULT_SCOPE must be JSON: %v", err)
	}
	if scope["ruc"] != "20100039201" || scope["period"] != "202611" || scope["organizationId"] != "org-1" {
		t.Fatalf("default scope = %v", scope)
	}
}

func TestCLISetupClaudeCodePrintExecutesNothing(t *testing.T) {
	home := t.TempDir()
	bin, log := fakeClaude(t, "", false)
	stdout, stderr, code := runCLIEnv(t, []string{"HOME=" + home, "DRENYRA_CLAUDE_BIN=" + bin}, "setup", "claude-code", "--print")
	if code != 0 {
		t.Fatalf("--print exit = %d, stderr = %q", code, stderr)
	}
	if calls := readCalls(t, log); len(calls) != 0 {
		t.Fatalf("--print must not run claude, got %q", calls)
	}
	if _, err := os.Stat(filepath.Join(home, ".drenyra-engram")); !os.IsNotExist(err) {
		t.Fatalf("--print must not create the data directory, stat err = %v", err)
	}
	for _, want := range []string{
		"claude mcp add-json --scope user drenyra-engram '",
		`"DRENYRA_FISCAL_RUNTIME_MODE":"enforce"`,
		"claude plugin marketplace add arkelythex/drenyra-engram",
		"claude plugin install drenyra-engram@drenyra-engram",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("--print output is missing %q:\n%s", want, stdout)
		}
	}
}

func TestCLISetupUsageErrorsRunNothing(t *testing.T) {
	home := t.TempDir()
	bin, log := fakeClaude(t, "", false)
	cmdEnv := []string{"HOME=" + home, "DRENYRA_CLAUDE_BIN=" + bin}
	cases := []struct {
		args    []string
		message string
	}{
		{[]string{"setup"}, "usage: drenyra-engram setup"},
		{[]string{"setup", "cursor"}, "usage: drenyra-engram setup"},
		{[]string{"setup", "claude-code", "extra"}, "usage: drenyra-engram setup"},
		{[]string{"setup", "claude-code", "--mode", "bogus"}, "--mode must be one of"},
		{[]string{"setup", "claude-code", "--scope", "{not json"}, "DRENYRA_DEFAULT_SCOPE"},
		{[]string{"setup", "claude-code", "--scope", `{"kind":"company","organizationId":"org-1","companyId":"20100039201","ruc":"20100039201"}`}, "YYYYMM period"},
		{[]string{"setup", "claude-code", "--db", ""}, "--db must not be empty"},
	}
	for _, tc := range cases {
		stdout, stderr, code := runCLIEnv(t, cmdEnv, tc.args...)
		if code != 2 {
			t.Errorf("%v exit = %d, want 2 (stderr %q)", tc.args, code, stderr)
		}
		if stdout != "" {
			t.Errorf("%v must not write stdout on a usage error, got %q", tc.args, stdout)
		}
		if !strings.Contains(stderr, tc.message) {
			t.Errorf("%v stderr = %q, want it to contain %q", tc.args, stderr, tc.message)
		}
	}
	if calls := readCalls(t, log); len(calls) != 0 {
		t.Fatalf("usage errors must not run claude, got %q", calls)
	}
	if _, err := os.Stat(filepath.Join(home, ".drenyra-engram")); !os.IsNotExist(err) {
		t.Fatalf("usage errors must not create the data directory, stat err = %v", err)
	}
}

func TestCLISetupClaudeMissing(t *testing.T) {
	home := t.TempDir()
	emptyPath := t.TempDir()
	stdout, stderr, code := runCLIEnv(t, []string{"HOME=" + home, "PATH=" + emptyPath, "DRENYRA_CLAUDE_BIN="}, "setup", "claude-code")
	if code != 1 {
		t.Fatalf("missing claude exit = %d, want 1 (stderr %q)", code, stderr)
	}
	if stdout != "" {
		t.Fatalf("missing claude must not write stdout, got %q", stdout)
	}
	if !strings.Contains(stderr, "claude CLI not found") || !strings.Contains(stderr, "--print") {
		t.Fatalf("stderr must explain the missing CLI and point at --print, got %q", stderr)
	}
	if _, err := os.Stat(filepath.Join(home, ".drenyra-engram")); !os.IsNotExist(err) {
		t.Fatalf("a missing claude CLI must not create the data directory, stat err = %v", err)
	}
}

func TestCLISetupStopsOnClaudeFailure(t *testing.T) {
	home := t.TempDir()
	bin, log := fakeClaude(t, "mcp add-json", false)
	_, stderr, code := runCLIEnv(t, []string{"HOME=" + home, "DRENYRA_CLAUDE_BIN=" + bin}, "setup", "claude-code")
	if code != 1 {
		t.Fatalf("claude failure exit = %d, want 1", code)
	}
	if !strings.Contains(stderr, "claude mcp add-json") || !strings.Contains(stderr, "fake claude failure") {
		t.Fatalf("stderr must name the failed step and relay its output, got %q", stderr)
	}
	if calls := readCalls(t, log); len(calls) != 2 {
		t.Fatalf("a failed MCP registration must stop before the plugin steps, got %q", calls)
	}
}

func TestCLISetupReplacesExistingRegistration(t *testing.T) {
	home := t.TempDir()
	bin, log := fakeClaude(t, "", true)
	_, stderr, code := runCLIEnv(t, []string{"HOME=" + home, "DRENYRA_CLAUDE_BIN=" + bin}, "setup", "claude-code", "--no-plugin")
	if code != 0 {
		t.Fatalf("re-running setup must succeed, exit %d stderr %q", code, stderr)
	}
	calls := readCalls(t, log)
	var got []string
	for _, c := range calls {
		got = append(got, strings.Join(c[:min(len(c), 5)], " "))
	}
	want := []string{"mcp remove --scope user drenyra-engram", "mcp add-json --scope user drenyra-engram"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("calls = %q, want %q", got, want)
	}
	if !strings.Contains(stderr, "replacing the existing drenyra-engram MCP server registration") {
		t.Fatalf("stderr must announce the replacement, got %q", stderr)
	}
}

func TestCLISetupContinuesWhenRemovalFailsUnrecognized(t *testing.T) {
	// A failed removal removed nothing, so setup must not depend on the claude
	// CLI's wording: it warns with the raw output and lets add-json decide.
	home := t.TempDir()
	bin, log := fakeClaude(t, "mcp remove", false)
	_, stderr, code := runCLIEnv(t, []string{"HOME=" + home, "DRENYRA_CLAUDE_BIN=" + bin}, "setup", "claude-code", "--no-plugin")
	if code != 0 {
		t.Fatalf("exit = %d, want 0 (stderr %q)", code, stderr)
	}
	if !strings.Contains(stderr, "warning: could not remove") || !strings.Contains(stderr, "fake claude failure") {
		t.Fatalf("stderr must warn with the raw removal output, got %q", stderr)
	}
	if strings.Contains(stderr, "replacing the existing") {
		t.Fatalf("a failed removal must not be reported as a replacement, got %q", stderr)
	}
	calls := readCalls(t, log)
	if len(calls) != 2 || strings.Join(calls[1][:5], " ") != "mcp add-json --scope user drenyra-engram" {
		t.Fatalf("setup must still attempt the registration, got %q", calls)
	}
}

func TestCLISetupSilentWhenServerAbsent(t *testing.T) {
	home := t.TempDir()
	bin, _ := fakeClaude(t, "", false)
	_, stderr, code := runCLIEnv(t, []string{"HOME=" + home, "DRENYRA_CLAUDE_BIN=" + bin}, "setup", "claude-code", "--no-plugin")
	if code != 0 || strings.Contains(stderr, "warning: could not remove") {
		t.Fatalf("an absent server is the normal first run and must not warn: exit %d stderr %q", code, stderr)
	}
}

func TestCLISetupReportsLostRegistrationWhenReAddFails(t *testing.T) {
	home := t.TempDir()
	bin, _ := fakeClaude(t, "mcp add-json", true)
	_, stderr, code := runCLIEnv(t, []string{"HOME=" + home, "DRENYRA_CLAUDE_BIN=" + bin}, "setup", "claude-code", "--no-plugin")
	if code != 1 {
		t.Fatalf("exit = %d, want 1 (stderr %q)", code, stderr)
	}
	for _, want := range []string{"previous drenyra-engram MCP server registration was removed", "drenyra-engram setup claude-code"} {
		if !strings.Contains(stderr, want) {
			t.Fatalf("stderr must explain the lost registration and how to restore it (%q), got %q", want, stderr)
		}
	}
}

func TestCLISetupRejectsMissingClaudeBin(t *testing.T) {
	home := t.TempDir()
	missing := filepath.Join(t.TempDir(), "no-such-claude")
	_, stderr, code := runCLIEnv(t, []string{"HOME=" + home, "DRENYRA_CLAUDE_BIN=" + missing}, "setup", "claude-code")
	if code != 1 || !strings.Contains(stderr, "DRENYRA_CLAUDE_BIN") {
		t.Fatalf("a missing DRENYRA_CLAUDE_BIN must fail with exit 1 naming it: exit %d stderr %q", code, stderr)
	}
	if _, err := os.Stat(filepath.Join(home, ".drenyra-engram")); !os.IsNotExist(err) {
		t.Fatalf("an unusable claude CLI must not create the data directory, stat err = %v", err)
	}
}

func TestCLISetupPrintQuotingRoundTrips(t *testing.T) {
	home := t.TempDir()
	bin, log := fakeClaude(t, "", false)
	db := filepath.Join(t.TempDir(), "it's $x `d`", "e.db")
	stdout, stderr, code := runCLIEnv(t, []string{"HOME=" + home}, "setup", "claude-code", "--print", "--no-plugin", "--db", db)
	if code != 0 {
		t.Fatalf("--print exit = %d, stderr %q", code, stderr)
	}
	var line string
	for _, l := range strings.Split(stdout, "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "claude mcp add-json") {
			line = strings.TrimSpace(l)
		}
	}
	if line == "" {
		t.Fatalf("--print must show the add-json command:\n%s", stdout)
	}
	cmd := exec.Command("sh", "-c", "'"+bin+"'"+strings.TrimPrefix(line, "claude"))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("printed command must run in sh: %v\n%s", err, out)
	}
	calls := readCalls(t, log)
	if len(calls) != 1 || len(calls[0]) != 6 {
		t.Fatalf("printed command produced %q", calls)
	}
	if cfg := decodeServerConfig(t, calls[0][5]); cfg.Args[2] != db {
		t.Fatalf("db path did not round-trip through the shell: got %q, want %q", cfg.Args[2], db)
	}
}
