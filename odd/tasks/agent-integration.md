# Agent Integration

Objective: make AI agents use Drenyra Engram correctly without being asked — one-command Claude Code setup, a
Claude Code plugin carrying the accounting memory protocol, and a session hook. Branch: `feat/agent-integration`
(off `origin/main` @ `c1944e0`). Delivery: `ask-on-risk`. Test runner: `go test ./...` (CLI tests build the binary).

## Specs

- **S1 — Gap being closed (from the comparison with Engram).** "Integración con agentes (la brecha principal)"
  and "Instalación sin fricción": the five "For agents" rules must live in a skill + hooks the agent loads
  automatically, and setup must be one command (`drenyra-engram setup claude-code`).
- **S2 — `drenyra-engram hook session-start`.** Prints the accounting memory protocol to stdout (Claude Code adds
  SessionStart hook stdout to the session context). Exit 0. Unknown hook name → usage error, exit 2.
- **S3 — Claude Code plugin.** `plugin/claude-code/` with `.claude-plugin/plugin.json`, `hooks/hooks.json`
  (SessionStart on `startup|resume|clear|compact` → `drenyra-engram hook session-start`), and
  `skills/accounting-memory/SKILL.md`. Root `.claude-plugin/marketplace.json` lists it. Every manifest is valid
  JSON and every hook command resolves to a real CLI subcommand (tested).
- **S4 — `drenyra-engram setup claude-code`.** Registers the MCP server at user scope through
  `claude mcp add-json --scope user drenyra-engram <json>` and installs the plugin
  (`claude plugin marketplace add arkelythex/drenyra-engram`, `claude plugin install drenyra-engram@drenyra-engram`).
  Flags: `--db` (default `~/.drenyra-engram/engram.db`, always made absolute, parent created `0700`), `--mode`
  (default `enforce`; one of `enforce|legacy_compat|shadow|read_only`), `--scope` (optional exact company scope JSON
  with period, validated before anything runs → `DRENYRA_DEFAULT_SCOPE`), `--no-plugin`, `--print` (print the MCP
  JSON and the exact commands, execute nothing). `claude` resolved from `$DRENYRA_CLAUDE_BIN` or `PATH`; missing →
  exit 1 with a hint to use `--print`. Invalid flag values → exit 2 before any side effect.
  Assumption: `enforce` default matches README guidance ("Deployments choose `enforce`").
- **S5 — Docs.** Usage text, `DOCS.md`, README "For agents", `docs/CONSUMING.md`, `CHANGELOG.md` updated in the same
  change.
- **S6 — Repo quality gate.** Add a `golangci-lint` config and CI job (deferred decision recorded in Log if the
  baseline is too noisy to land in this feature).
- **S7 — One-line installer.** `scripts/install.sh` downloads the latest (or `DRENYRA_ENGRAM_VERSION`) release
  archive for the host OS/arch, verifies its SHA-256 against `checksums.txt` and fails closed on mismatch or a
  missing entry, then installs the binary into `$DRENYRA_ENGRAM_INSTALL_DIR` (default `~/.local/bin`). Risk:
  item 5 (installer) → independent verifier.

## Tasks

| ID | Specs | Route | Status | Commit |
| --- | --- | --- | --- | --- |
| T1 | S2 | inline | done (RED→GREEN observed) | c2ee67e |
| T2 | S3 | inline | done (RED→GREEN; `claude plugin validate` passed) | c2ee67e |
| T3 | S4 | inline | done (RED→GREEN) | c2ee67e |
| T4 | S5 | inline | done | c2ee67e, 54d9e74 |
| T5 | S6 | inline | done (38 → 0 issues) | c2c3602 |
| T6 | S7 | inline + verifier (item 5) | done (RED→GREEN; real v0.9.0 smoke install passed; verifier S1–S7 PASS, no blockers) | 54d9e74, see L8 |

Route evidence: no writer trigger (units are sequential and depend on each other; no parallel disjoint units of
several minutes each). T3 touches no high-risk item (new command only; existing `mcp` defaults unchanged).

## Log

- L1 (2026-11-28, user, verbatim): "te autorizo todo y avanza de forma autonoma , quiero que mi proyecto tenga
  calidad 10/10 al 100%" — in reply to the proposal "¿Querés que arranque con el `setup` + skill de protocolo como
  feature ODD?" after the Engram gap analysis.
- L2: Branch created off `origin/main`; previous branch `chore/project-excellence-foundations` was fully merged.
  Two pre-existing uncommitted user edits (`internal/store/doctor_test.go`,
  `internal/store/fiscal_binding_enforcement_test.go`) are preserved untouched and never staged.
- L3: Corrected assumption: `gh repo view` reports the repository PUBLIC, so a one-line installer is viable
  (S7/T6). Homebrew tap stays deferred (needs a separate tap repository, a publishing decision).
- L4: Evidence. `go vet`, `gofmt`, `golangci-lint run` (0 issues), `go test ./...` (all packages ok), `npm run
  typecheck` ok. `npm test`/`bun run test`: 34 failures, all `TypeError: Invalid JWK OKP key` in
  `store/__tests__/receipt-emission.test.ts` — environmental (local Node v26.13.1; CI pins Node 22); this feature
  changes no TypeScript file. `claude plugin validate` passed for the marketplace and the plugin (advice: no icon;
  no square PNG exists in `assets/`).
- L5: Discovery folded into S4/skill: `enforce` accepts only writes with a strict v1 `fiscalScope` binding
  (contracts/fiscal-scope-v1.md); the protocol and skill now instruct agents to add the binding and never ask to
  switch modes.
- L6: Lint findings that were real: `main_test.go` never asserted the `supersede` exit code (now asserted); dead
  helpers and an unused store error removed; Close/Setenv/Sscanf errors now handled. Style-only checks (QF1001,
  QF1003, QF1008) and S1016 (canonical encoders keep explicit literals) are excluded with reasons in `.golangci.yml`.
- L7: Follow-up needing a human decision: v0.9.0 predates `setup`, so `install.sh | sh` followed by
  `setup claude-code` works only after the next tagged release (release is the user's decision).
- L8: Independent verifier (odd-verify, read-only): S1–S7 PASS, no blockers; ParseDefaultScope refactor and lint
  fixes change no existing behavior. Non-blocking observations fixed with RED→GREEN in one correction batch:
  `setup` re-run failed because `claude mcp add-json` refuses an existing name (reproduced in an isolated
  CLAUDE_CONFIG_DIR) → setup now checks `mcp get` and replaces the user-scope registration; marketplace add and
  plugin install proved idempotent (same isolated run, which also installed the plugin from the local repo
  successfully); `DRENYRA_CLAUDE_BIN` must be an executable before any side effect; installer refuses a directory
  target, rejects a bare `v` version, and removes the staged binary on every exit path. Verifier probes pinned as
  regression tests (HTTPS→HTTP redirect refusal, read-only install dir, `--print` shell-quoting round-trip).
- L9: Native RDD review of `c1944e0..c9929bc` (4 lenses, consent `granted` by the user): approved, acknowledged,
  authority burned (lineage `review-edfb8c60271af9ff`). 12 advisory findings, all non-blocking. Fixed as separate
  follow-up work (new candidate): hook now uses one shell `command` string instead of an undocumented `args` field
  (R2-002/R3-hook-args-field); setup drops the unscoped, health-checking `mcp get` probe and removes only the
  user-scope registration, telling the user when a re-add fails after removal (R4-001/R4-002/R2-001/R3-scope);
  bounded 3-minute timeout per `claude` step (R4-003); modes derived from store constants (R2-003); named label
  constant (R2-004). Deferred, recorded: release signature/attestation verification in the installer (R1-001,
  needs a release-signing decision); R2-005/R2-006 cosmetic.
- L10: Second native review (`c9929bc..5855df5`, 3 lenses, consent `granted`): approved, acknowledged, authority
  burned (lineage `review-89ad40a93f34993e`). Advisories fixed as follow-up: removal no longer depends on the claude
  CLI's English wording (a failed remove removed nothing, so setup warns with the raw output and lets add-json
  decide); `cmd.WaitDelay` makes the per-step timeout hard; `TestRunClaudeStepTimeoutIsHard` pins it.
- L11: Real smoke run (isolated HOME and CLAUDE_CONFIG_DIR, real claude 2.1.332): `setup claude-code` twice
  succeeded (second run replaced the registration), but `claude mcp list` showed "tools fetch failed — Invalid
  result for tools/list: tools.7/11/12/57.inputSchema.properties: expected record, received null". PRE-EXISTING
  engine bug: `objectSchema(nil)` emitted `"properties": null`, so Claude Code could not use ANY tool. Fixed in
  `objectSchema` (RED `TestMCPInputSchemasAreClientValid` → GREEN); re-run shows "✔ Connected".
- L12: RDD per slice — `c1944e0..c9929bc`: high, reviewed (granted, approved, burned). `c9929bc..5855df5`: high,
  reviewed (granted, approved, burned). `5855df5..ed9343b`: medium, `under_budget`, not auto-reviewed; boundary
  stays pending. Final checks on `ed9343b`: gofmt clean, `go vet` ok, `golangci-lint` 0 issues, `go test ./...` all
  ok, `claude plugin validate` passed, real isolated Claude Code smoke: setup ×2 ok, server "✔ Connected".
  Known environmental failure unchanged: 34 TS tests (`Invalid JWK OKP key`, local Node 26).
  Open human decisions: push and PR; cut a release so `install.sh | sh` → `setup claude-code` works end to end;
  release signing (enables R1-001 signature verification in the installer).
- L13 (2026-11-28, user, verbatim): "yes autorizo todo and continue" — authorizing push and chained PRs.
  Delivery: stacked PRs to main (each slice lands independently). Issue #76 (approved). Unpublished history was
  rebuilt into cohesive work units in worktree `drenyra-engram-worktrees/chain`; the final tree is byte-identical
  to the verified and reviewed `feat/agent-integration` tree (kept locally as backup). Slices:
  #77 `8996e83` MCP schema fix (43) · #78 `ec3b1ed` lint gate (205) · #79 `b27a6f3` plugin + hook (440) ·
  #80 `dc3069d` setup (818, size:exception: one behavior, tests travel with it) · #81 `5bc430a` installer (502,
  size:exception) · #82 this document. Merge order #77 → #82; retarget each child to main after its parent merges.
- L14: Correction of L4. The TS failures are NOT local-only: CI's `test` job fails with the same
  `Invalid JWK OKP key` on every open PR, including unrelated dependabot #75 against main, so it is pre-existing on
  main and not caused by this feature. Root cause (issue #45): the Ed25519 private key JWK carried the seed as both
  `d` and `x`; Node 26 validates `x`. Fixed separately in #83 (RFC 8410 PKCS#8 DER import; TS 408/408 on Node 26,
  golden parity green). The chain's `test` check turns green once #83 is on main and each branch is rebased.
