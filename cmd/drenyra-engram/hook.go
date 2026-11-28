// Fiscal convention: monetary values in the Drenyra ecosystem are int64 cents;
// no float is ever used for money. This file only prints protocol text and
// reads or computes no monetary value.
//
// Agent hook surface (odd/tasks/agent-integration.md S2): `hook session-start`
// prints the accounting memory protocol to stdout. Agent runtimes that add a
// session-start hook's stdout to the model context (Claude Code SessionStart)
// load the protocol on every new, resumed, cleared, or compacted session, so
// the agent follows it without the user asking. The hook opens no store,
// touches no data, and authorizes nothing.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

// accountingMemoryProtocol is the condensed protocol injected at session
// start. The full version lives in the Claude Code plugin skill
// (plugin/claude-code/skills/accounting-memory/SKILL.md); both carry the same
// rules, pinned by protocolRules in agent_integration_test.go.
const accountingMemoryProtocol = `## Drenyra Engram — accounting memory protocol

Drenyra Engram is institutional accounting memory exposed as MCP tools
(engram_* and accounting_*). Memory guides. Evidence demonstrates. A
professional approves a memory review. Memory never authorizes operations.

1. Always pass the exact scope: organizationId, companyId, ruc, and period
   (YYYYMM). Missing scope fails; a wrong scope finds nothing, by design. Call
   accounting_current_context first to load the session scope and context.
2. Read before you write. Search the scope (accounting_search) and the topic
   history (accounting_timeline) first, so a new memory supersedes the right
   chain instead of forking it.
3. Record the why, not just the what. Content carries what, why, where, and
   learned; a reviewer months later must reconstruct the decision from it.
4. Propose; never decide. Judgments and reconciliations are proposals. Any
   fiscal effect other than none puts the memory in pending_review for a human
   professional. Never present a memory as approval of a journal entry,
   payment, declaration, or SUNAT filing: Drenyra Engram never authorizes.
5. Confidence is not evidence. Link evidence objects (accounting_link_evidence,
   accounting_object_store); receipts and evidence demonstrate, confidence only
   adds context.
6. Money is whole int64 cents. Never send or compute a float amount.
7. Under DRENYRA_FISCAL_RUNTIME_MODE=enforce, every protected write carries a
   strict v1 fiscalScope binding (contracts/fiscal-scope-v1.md). On
   SCOPE_BINDING_REQUIRED, add the binding; never ask to switch modes to get
   around it.

Decision tools (accounting_approve, accounting_judgment_confirm, review
reject/return) need an authenticated professional session; on stdio they fail
closed with AUTHENTICATION_REQUIRED. Do not retry them on the user's behalf.
`

// cmdHook dispatches agent runtime hook events.
func cmdHook(args []string) int {
	if len(args) == 0 {
		hookUsage(os.Stderr)
		return 2
	}
	switch args[0] {
	case "session-start":
		return cmdHookSessionStart(args[1:])
	default:
		hookUsage(os.Stderr)
		return 2
	}
}

// cmdHookSessionStart takes no flags or arguments; it still parses a real
// FlagSet so any flag (including override spellings) fails as an unknown flag.
func cmdHookSessionStart(args []string) int {
	fs := flag.NewFlagSet("hook session-start", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			hookUsage(os.Stdout)
			return 0
		}
		fmt.Fprintf(os.Stderr, "drenyra-engram: hook: %v\n", err)
		hookUsage(os.Stderr)
		return 2
	}
	if fs.NArg() != 0 {
		hookUsage(os.Stderr)
		return 2
	}
	return printProtocol(os.Stdout)
}

func printProtocol(w io.Writer) int {
	if _, err := io.WriteString(w, accountingMemoryProtocol); err != nil {
		return fail("hook session-start: write protocol: %v", err)
	}
	return 0
}

func hookUsage(w io.Writer) {
	fmt.Fprintln(w, `usage: drenyra-engram hook session-start

Prints the accounting memory protocol to stdout for agent session-start hooks
(Claude Code adds it to the session context). Opens no store and changes nothing.`)
}
