// Fiscal convention: monetary values in the Drenyra ecosystem are int64 cents;
// no float is ever used for money. This file configures agent runtimes and
// reads or computes no monetary value.
//
// Agent setup surface (odd/tasks/agent-integration.md S4): `setup claude-code`
// registers the MCP server with Claude Code at user scope and installs the
// Drenyra Engram plugin (accounting memory skill + session hook), all through
// the official claude CLI. It never edits Claude Code's configuration files
// directly. Every flag is validated before any side effect; --print executes
// nothing. Setup configures memory access only and authorizes nothing.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/arkelythex/drenyra-engram/internal/server"
	"github.com/arkelythex/drenyra-engram/internal/store"
)

const (
	setupServerName      = "drenyra-engram"
	setupMarketplaceRepo = "arkelythex/drenyra-engram"
	setupPluginID        = "drenyra-engram@drenyra-engram"
	setupDataDirName     = ".drenyra-engram"
	setupDefaultMode     = "enforce"
)

// setupModes are the DRENYRA_FISCAL_RUNTIME_MODE values setup accepts, taken
// from the store constants so a rename cannot drift silently.
var setupModes = []string{
	string(store.FiscalRuntimeEnforce),
	string(store.FiscalRuntimeLegacyCompat),
	string(store.FiscalRuntimeShadow),
	string(store.FiscalRuntimeReadOnly),
}

// setupStepTimeout bounds each claude CLI step; `plugin marketplace add`
// fetches a repository and must not hang setup on a stalled network. It is a
// variable only so tests can shorten it.
var setupStepTimeout = 3 * time.Minute

// setupStepWaitDelay bounds how long a timed-out step may keep its output
// pipes open (a lingering child process) before Wait gives up.
const setupStepWaitDelay = 2 * time.Second

// setupStepLabelArgs is how many leading argv elements name a claude step in
// error messages; it stops before the add-json JSON payload.
const setupStepLabelArgs = 5

// setupServerConfig is the JSON claude mcp add-json receives.
type setupServerConfig struct {
	Type    string            `json:"type"`
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env"`
}

func cmdSetup(args []string) int {
	if len(args) == 0 {
		setupUsage(os.Stderr)
		return 2
	}
	switch args[0] {
	case "claude-code":
		return cmdSetupClaudeCode(args[1:])
	default:
		setupUsage(os.Stderr)
		return 2
	}
}

func cmdSetupClaudeCode(args []string) int {
	fs := flag.NewFlagSet("setup claude-code", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dbPath := fs.String("db", "", "SQLite database path (default ~/.drenyra-engram/engram.db)")
	mode := fs.String("mode", setupDefaultMode, "DRENYRA_FISCAL_RUNTIME_MODE for the MCP server")
	scopeJSON := fs.String("scope", "", "default exact company scope JSON (DRENYRA_DEFAULT_SCOPE)")
	noPlugin := fs.Bool("no-plugin", false, "register the MCP server only; skip the plugin")
	printOnly := fs.Bool("print", false, "print the configuration and commands; execute nothing")
	if err := fs.Parse(reorderFlags(args, map[string]bool{"--db": true, "--mode": true, "--scope": true})); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			setupUsage(os.Stdout)
			return 0
		}
		return setupUsageError("%v", err)
	}
	if fs.NArg() != 0 {
		setupUsage(os.Stderr)
		return 2
	}

	dbSet := false
	fs.Visit(func(f *flag.Flag) { dbSet = dbSet || f.Name == "db" })
	if dbSet && strings.TrimSpace(*dbPath) == "" {
		return setupUsageError("--db must not be empty")
	}
	if !contains(setupModes, *mode) {
		return setupUsageError("--mode must be one of %s, got %q", strings.Join(setupModes, ", "), *mode)
	}
	scope, scopeSet, err := server.ParseDefaultScope(*scopeJSON)
	if err != nil {
		return setupUsageError("--scope: %v", err)
	}

	db, err := resolveSetupDB(*dbPath)
	if err != nil {
		return fail("setup: %v", err)
	}
	cfg := setupServerConfig{
		Type:    "stdio",
		Command: setupServerName,
		Args:    []string{"mcp", "--db", db},
		Env:     map[string]string{"DRENYRA_FISCAL_RUNTIME_MODE": *mode},
	}
	if scopeSet {
		encoded, err := json.Marshal(scope)
		if err != nil {
			return fail("setup: encode scope: %v", err)
		}
		cfg.Env["DRENYRA_DEFAULT_SCOPE"] = string(encoded)
	}
	cfgJSON, err := json.Marshal(cfg)
	if err != nil {
		return fail("setup: encode MCP server config: %v", err)
	}

	steps := [][]string{{"mcp", "add-json", "--scope", "user", setupServerName, string(cfgJSON)}}
	if !*noPlugin {
		steps = append(steps,
			[]string{"plugin", "marketplace", "add", setupMarketplaceRepo},
			[]string{"plugin", "install", setupPluginID},
		)
	}

	if *printOnly {
		fmt.Printf("MCP server config (%s):\n%s\n\nRun:\n", setupServerName, cfgJSON)
		for _, step := range steps {
			fmt.Println("  " + shellJoin(append([]string{"claude"}, step...)))
		}
		fmt.Printf("\nIf %s is already registered, run first:\n  claude mcp remove --scope user %s\n", setupServerName, setupServerName)
		fmt.Printf("\nThe database directory %s must exist (mode 0700).\n", filepath.Dir(db))
		return 0
	}

	claude, err := resolveClaudeCLI()
	if err != nil {
		return fail("setup: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(db), 0o700); err != nil {
		return fail("setup: create data directory: %v", err)
	}
	if _, err := exec.LookPath(setupServerName); err != nil {
		fmt.Fprintf(os.Stderr, "drenyra-engram: warning: %s is not on PATH; Claude Code launches the MCP server and hooks by that name, so add its directory to PATH\n", setupServerName)
	}
	// claude mcp add-json refuses a name that already exists, so a re-run first
	// removes the user-scope registration. Only that scope is touched; a
	// project or local registration is left alone.
	replaced := removeUserRegistration(claude)
	for i, step := range steps {
		if err := runClaudeStep(claude, step, os.Stderr); err != nil {
			if i == 0 && replaced {
				return fail("setup: %v\nthe previous %s MCP server registration was removed; fix the error and re-run drenyra-engram setup claude-code to register it again", err, setupServerName)
			}
			return fail("setup: %v", err)
		}
	}

	fmt.Printf("Claude Code configured.\n  MCP server: %s (user scope)\n  database:   %s\n  mode:       %s\n",
		setupServerName, db, *mode)
	if scopeSet {
		fmt.Printf("  scope:      %s / %s / %s\n", scope.OrganizationID, scope.RUC, scope.Period)
	}
	if !*noPlugin {
		fmt.Printf("  plugin:     %s (accounting-memory skill + session hook)\n", setupPluginID)
	}
	fmt.Println("Restart Claude Code to load the server and plugin.")
	return 0
}

// removeUserRegistration removes an existing user-scope drenyra-engram MCP
// registration and reports whether one was removed. A failed removal removed
// nothing, so it never stops setup: add-json then registers the server, or
// fails on its own if one still exists. The normal "absent" answer stays
// quiet; any other failure is surfaced as a warning with the raw output, so
// setup does not depend on the claude CLI's wording to work.
func removeUserRegistration(claude string) bool {
	var out strings.Builder
	err := runClaudeStep(claude, []string{"mcp", "remove", "--scope", "user", setupServerName}, &out)
	if err == nil {
		fmt.Fprintf(os.Stderr, "drenyra-engram: replacing the existing %s MCP server registration (user scope)\n", setupServerName)
		return true
	}
	if !strings.Contains(out.String(), "No MCP server named") {
		fmt.Fprintf(os.Stderr, "drenyra-engram: warning: could not remove an existing %s registration (%v): %s\n",
			setupServerName, err, strings.TrimSpace(out.String()))
	}
	return false
}

// runClaudeStep runs one claude CLI step with a bounded timeout. Its output
// goes to errOut, never stdout, which carries setup's own report.
func runClaudeStep(claude string, step []string, errOut io.Writer) error {
	ctx, cancel := context.WithTimeout(context.Background(), setupStepTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, claude, step...)
	cmd.Stdout = errOut
	cmd.Stderr = errOut
	cmd.WaitDelay = setupStepWaitDelay
	label := shellJoin(append([]string{"claude"}, step[:min(len(step), setupStepLabelArgs)]...))
	if err := cmd.Run(); err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return fmt.Errorf("%s timed out after %s", label, setupStepTimeout)
		}
		return fmt.Errorf("%s failed: %w", label, err)
	}
	return nil
}

// resolveSetupDB returns the absolute database path: the explicit --db value,
// or ~/.drenyra-engram/engram.db. A relative path resolves against the working
// directory, never against wherever Claude Code later starts the server.
func resolveSetupDB(explicit string) (string, error) {
	if explicit != "" {
		return filepath.Abs(explicit)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory for the default database (pass --db): %w", err)
	}
	return filepath.Join(home, setupDataDirName, "engram.db"), nil
}

// resolveClaudeCLI returns $DRENYRA_CLAUDE_BIN when set (it must be an
// executable), otherwise claude from PATH. It runs before any side effect.
func resolveClaudeCLI() (string, error) {
	if bin := os.Getenv("DRENYRA_CLAUDE_BIN"); bin != "" {
		path, err := exec.LookPath(bin)
		if err != nil {
			return "", fmt.Errorf("DRENYRA_CLAUDE_BIN %q is not an executable: %w", bin, err)
		}
		return path, nil
	}
	bin, err := exec.LookPath("claude")
	if err != nil {
		return "", errors.New("claude CLI not found on PATH (set DRENYRA_CLAUDE_BIN, or run with --print and apply the commands yourself)")
	}
	return bin, nil
}

// shellJoin renders argv as a POSIX shell command line, single-quoting any
// argument that is not plainly safe.
func shellJoin(argv []string) string {
	quoted := make([]string, len(argv))
	for i, arg := range argv {
		if arg != "" && strings.Trim(arg, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_./@:") == "" {
			quoted[i] = arg
			continue
		}
		quoted[i] = "'" + strings.ReplaceAll(arg, "'", `'\''`) + "'"
	}
	return strings.Join(quoted, " ")
}

func setupUsageError(format string, args ...any) int {
	fmt.Fprintf(os.Stderr, "drenyra-engram: setup: "+format+"\n", args...)
	setupUsage(os.Stderr)
	return 2
}

func setupUsage(w io.Writer) {
	fmt.Fprintln(w, `usage: drenyra-engram setup claude-code [--db <path>] [--mode <mode>] [--scope <json>] [--no-plugin] [--print]

Registers the drenyra-engram MCP server with Claude Code (user scope) and
installs the Drenyra Engram plugin (accounting-memory skill + session hook)
through the claude CLI.

  --db <path>      SQLite database (default ~/.drenyra-engram/engram.db; made absolute)
  --mode <mode>    DRENYRA_FISCAL_RUNTIME_MODE: enforce (default), legacy_compat, shadow, read_only
  --scope <json>   default exact company scope with period (DRENYRA_DEFAULT_SCOPE)
  --no-plugin      register the MCP server only
  --print          print the configuration and commands; execute nothing

The claude CLI comes from $DRENYRA_CLAUDE_BIN or PATH.`)
}
