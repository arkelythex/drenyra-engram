// Agent integration surface (odd/tasks/agent-integration.md S2–S3): the
// `hook session-start` command that injects the accounting memory protocol into
// an agent session, and the Claude Code plugin manifests that call it.
package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// protocolRules are the non-negotiable rules the injected protocol must carry;
// each one mirrors a README "For agents" rule or the non-authorization boundary.
var protocolRules = []string{
	"organizationId",
	"companyId",
	"ruc",
	"period",
	"accounting_current_context",
	"never authorizes",
	"pending_review",
	"why",
	"Read before you write",
	"Confidence is not evidence",
	"fiscalScope",
	"SCOPE_BINDING_REQUIRED",
}

func TestCLIHookSessionStartPrintsProtocol(t *testing.T) {
	stdout, stderr, code := runCLI(t, "hook", "session-start")
	if code != 0 {
		t.Fatalf("hook session-start exit = %d, stderr = %q", code, stderr)
	}
	if stderr != "" {
		t.Fatalf("hook session-start must not write to stderr, got %q", stderr)
	}
	for _, rule := range protocolRules {
		if !strings.Contains(stdout, rule) {
			t.Errorf("protocol output is missing %q:\n%s", rule, stdout)
		}
	}
}

func TestCLIHookUsageErrors(t *testing.T) {
	cases := [][]string{
		{"hook"},
		{"hook", "unknown-event"},
		{"hook", "session-start", "extra"},
	}
	for _, args := range cases {
		stdout, stderr, code := runCLI(t, args...)
		if code != 2 {
			t.Errorf("%v exit = %d, want 2", args, code)
		}
		if stdout != "" {
			t.Errorf("%v must not write to stdout on a usage error, got %q", args, stdout)
		}
		if !strings.Contains(stderr, "usage: drenyra-engram hook") {
			t.Errorf("%v stderr must show hook usage, got %q", args, stderr)
		}
	}
}

func readJSONFile(t *testing.T, rel string, into any) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(repoRoot, rel))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	if err := json.Unmarshal(raw, into); err != nil {
		t.Fatalf("%s is not valid JSON: %v", rel, err)
	}
}

type pluginManifest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Version     string `json:"version"`
	License     string `json:"license"`
}

type marketplaceManifest struct {
	Name    string `json:"name"`
	Plugins []struct {
		Name    string `json:"name"`
		Source  string `json:"source"`
		Version string `json:"version"`
	} `json:"plugins"`
}

type hookCommand struct {
	Type    string          `json:"type"`
	Command string          `json:"command"`
	Args    json.RawMessage `json:"args"`
}

type hooksManifest struct {
	Hooks map[string][]struct {
		Matcher string        `json:"matcher"`
		Hooks   []hookCommand `json:"hooks"`
	} `json:"hooks"`
}

func TestClaudeCodePluginManifests(t *testing.T) {
	var market marketplaceManifest
	readJSONFile(t, ".claude-plugin/marketplace.json", &market)
	if market.Name != "drenyra-engram" || len(market.Plugins) != 1 {
		t.Fatalf("marketplace must list exactly the drenyra-engram plugin, got %+v", market)
	}
	entry := market.Plugins[0]
	if entry.Name != "drenyra-engram" || entry.Source != "./plugin/claude-code" {
		t.Fatalf("marketplace entry = %+v, want drenyra-engram from ./plugin/claude-code", entry)
	}

	var plugin pluginManifest
	readJSONFile(t, "plugin/claude-code/.claude-plugin/plugin.json", &plugin)
	if plugin.Name != entry.Name {
		t.Fatalf("plugin name %q must match the marketplace entry %q", plugin.Name, entry.Name)
	}
	if plugin.Version == "" || plugin.Version != entry.Version {
		t.Fatalf("plugin version %q must be set and match the marketplace entry %q", plugin.Version, entry.Version)
	}
	if plugin.License != "Apache-2.0" {
		t.Fatalf("plugin license = %q, want Apache-2.0", plugin.License)
	}
}

func TestClaudeCodePluginHooksResolveToRealCommands(t *testing.T) {
	var manifest hooksManifest
	readJSONFile(t, "plugin/claude-code/hooks/hooks.json", &manifest)
	starts := manifest.Hooks["SessionStart"]
	if len(starts) == 0 {
		t.Fatal("hooks.json must register a SessionStart hook")
	}
	matchers := map[string]bool{}
	for _, group := range starts {
		for _, m := range strings.Split(group.Matcher, "|") {
			matchers[m] = true
		}
		for _, hook := range group.Hooks {
			// Claude Code runs a command hook's `command` as one shell command
			// string; a separate args field is not part of the documented schema.
			if hook.Args != nil {
				t.Fatalf("hook must not rely on an args field, got %s", hook.Args)
			}
			fields := strings.Fields(hook.Command)
			if hook.Type != "command" || len(fields) == 0 || fields[0] != "drenyra-engram" {
				t.Fatalf("hook must invoke the drenyra-engram binary, got %+v", hook)
			}
			stdout, stderr, code := runCLI(t, fields[1:]...)
			if code != 0 || stdout == "" {
				t.Fatalf("hook command %q must run successfully and print context: exit %d, stderr %q", hook.Command, code, stderr)
			}
		}
	}
	for _, want := range []string{"startup", "resume", "clear", "compact"} {
		if !matchers[want] {
			t.Errorf("SessionStart matcher must include %q, got %v", want, matchers)
		}
	}
}

func TestClaudeCodePluginSkill(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot, "plugin/claude-code/skills/accounting-memory/SKILL.md"))
	if err != nil {
		t.Fatalf("read skill: %v", err)
	}
	text := string(raw)
	if !strings.HasPrefix(text, "---\nname: accounting-memory\ndescription: ") {
		t.Fatalf("SKILL.md must open with frontmatter name and description, got %q", text[:min(len(text), 80)])
	}
	for _, rule := range protocolRules {
		if !strings.Contains(text, rule) {
			t.Errorf("SKILL.md is missing protocol rule %q", rule)
		}
	}
}
