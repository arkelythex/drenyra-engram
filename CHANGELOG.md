# Changelog

> Fiscal convention: monetary values in the Drenyra ecosystem are BigInt cents; no float is ever used for money; version/sequence numbers are JSON integers, never floats.

All notable changes to Drenyra Engram will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to the version policy in [RELEASING.md](RELEASING.md).

## How to read this file

- **`[Unreleased]`** lists changes merged after the latest tag. Nothing under it
  is available as a tagged release.
- **A dated `v…` heading with "tag" or "GitHub release"** is a Go engine release
  that exists as a git tag. The tags in this repository are `v0.2.0`, `v0.2.1`,
  `v0.9.0`, and `v0.10.0` (`git tag -l`).
- **A `v…` heading marked "not tagged"** records a milestone that was delivered
  but never tagged on its own; it shipped inside the first tag that follows it
  (see the `v0.9.0` entry).
- **`0.0.1-prealpha.x` headings** are the TypeScript reference package track
  (see [RELEASING.md](RELEASING.md) → Version policy), not engine tags.
- Entries below the `v0.9.0` heading keep their original wording. Where an
  original status statement ("released", "unreleased", "not yet released")
  contradicted the git tags, only that status wording changed.
- Milestone-by-milestone detail lives in [ROADMAP.md](ROADMAP.md) and the
  contracts under [`contracts/`](contracts/README.md).

## [Unreleased]

### Added

- `drenyra-engram version` (also `--version`, `-v`) prints the engine version,
  the same value the MCP `serverInfo` reports. The usage banner now shows that
  version instead of the stale "v0.2 Go foundation" text.

## [v0.10.0] — 2026-11-28 (GitHub release)

Fiscal runtime foundations (schema v18), Claude Code agent integration, and
installer provenance verification. Runtime writes now depend on
`DRENYRA_FISCAL_RUNTIME_MODE`: unset means `shadow`, which refuses every
company-scoped protected write. Choose a mode before upgrading; see
[docs/FISCAL-ROLLOUT.md](docs/FISCAL-ROLLOUT.md).

### Workflow

- Completed fiscal workflow retirement on the feature branch: the unique
  requirements now live in `specs/fiscal-runtime-foundations/`, unfinished work
  in `odd/tasks/fiscal-runtime-foundations.md`, and design/evidence records in
  `docs/decisions/`. No active `openspec/` tree remains. ODD is the only workflow;
  historical IDs, external program links, golden vectors, and contracts are
  unchanged. This does not assert that every fiscal PR is merged or complete.
- Closed the fiscal runtime foundations feature: Slices 1–6 are in `main`
  (#57, #68–#71) and Slice 7 adds rollout evidence. The final verification run,
  the slice-to-merge boundaries, and a trace from each requirement to its tests
  are in `docs/decisions/fiscal-runtime-foundations-verification-history.md`.
  `fiscal-onboarding-journey` is unblock-ready, not implemented.

### Added

- `drenyra-engram doctor --fiscal-inventory` prints the read-only legacy/v1
  fiscal classification inventory (counts and opaque identifiers, never RUCs).
  It is CLI-only: `doctor` over HTTP and MCP is unchanged.
- [`docs/FISCAL-ROLLOUT.md`](docs/FISCAL-ROLLOUT.md): record classification,
  runtime modes and their defaults, rollout order, rollback, and the blocked
  onboarding consumer.
- `TestFrozenGoldenVectorsAreUnchanged` pins the SHA-256 of the signed receipt
  and fiscal binding golden vectors.
- `scripts/install.sh` verifies the archive's Sigstore-signed SLSA provenance
  with `gh attestation verify` when an authenticated `gh` CLI is available
  (`DRENYRA_ENGRAM_VERIFY_PROVENANCE=auto|required|off`); a failed check
  installs nothing (#84).

- `drenyra-engram setup claude-code`: registers the MCP server with Claude Code
  at user scope and installs the Drenyra Engram plugin through the official
  `claude` CLI. Defaults to `~/.drenyra-engram/engram.db` and `enforce`;
  validates every flag before any side effect; `--print` executes nothing.
- Claude Code plugin and marketplace (`plugin/claude-code`,
  `.claude-plugin/marketplace.json`): the `accounting-memory` skill and a
  SessionStart hook.
- `drenyra-engram hook session-start`: prints the accounting memory protocol
  for agent session-start hooks; opens no store.
- `scripts/install.sh`: one-line installer for Linux and macOS. HTTPS only;
  verifies the archive SHA-256 against `checksums.txt` and installs nothing on
  any failure.
- `golangci-lint` gate (`.golangci.yml`, Go Lint CI job) with a zero-issue
  baseline.

- **Schema v18 (additive).** `fiscal_scope_bindings` and `fiscal_binding_links`
  tables. The tagged `v0.9.0` engine is schema v17.
- **Fiscal operation scope binding v1.** A ten-element, canonically hashed
  binding (tenant, organization, company, fiscal period, ledger book, operation
  type, source snapshot, policy version, actor, authority level) with SUNAT
  modulo-11 RUC validation and tri-state review acknowledgement types, specified
  in [`contracts/fiscal-scope-v1.md`](contracts/fiscal-scope-v1.md). Go and
  TypeScript implementations share the `fiscal-ruc-v1` and `fiscal-scope-v1`
  vectors under `testdata/golden/`.
- **Immutable act-evidence linkage.** Save, supersede, evidence/rule linking,
  and evidence-object storage persist one immutable `fiscal_binding_links` row
  atomically with the act; a v1-bound subject's envelope hash commits to it.
  Direct store bypass fails closed with no partial state.
- **Protected write paths accept the strict v1 binding** on the CLI `approve`
  command, the HTTP approval route, and the `engram_save` MCP tool.

### Fixed

- MCP `tools/list` advertised `"inputSchema": {"properties": null}` for
  `engram_doctor`, `engram_relations`, `engram_transitions`, and
  `accounting_doctor`. Claude Code rejects the whole catalog on that, so no tool
  was usable from it. Argument-free tools now advertise `"properties": {}`;
  `TestMCPInputSchemasAreClientValid` pins it.
- TypeScript receipt signing failed on Node 26 with `TypeError: Invalid JWK
  OKP key`: the Ed25519 private key was imported as a JWK carrying the seed as
  both `d` and `x`. It is now imported as RFC 8410 PKCS#8 DER, so OpenSSL
  derives the public key itself; the Go golden vectors still match byte for
  byte (#45). The `test` CI job now pins Node 26 explicitly; `package` keeps
  Node 22.

- **MCP `inputSchema` now matches the argument decoders.** `accounting_approve`,
  `accounting_review_detail`, `accounting_review_reject`, and
  `accounting_review_return` advertised camelCase properties (`memoryId`,
  `expectedEnvelopeHash`, `requestId`) that their decoders rejected (`-32602`)
  or silently dropped. They now advertise the snake_case names specified in
  `contracts/approval.md`; clients already sending snake_case are unaffected.
  `TestMCPInputSchemaMatchesDecoder` pins every advertised property of every
  tool to its decoder.
- **Sync and search tests select `legacy_compat` explicitly**, so
  `go test ./...` no longer fails closed under the default `shadow` runtime mode.

### Changed

- **`DRENYRA_FISCAL_RUNTIME_MODE` gates company-scoped protected writes** (save,
  approve, supersede, link evidence, store object). Values: `shadow`, `enforce`,
  `legacy_compat`, `read_only`. **When unset, the mode is `shadow` and every
  company-scoped protected write fails closed with `FISCAL_WRITE_GATE_CLOSED`**;
  the CLI prints a warning on stderr naming the mode. `enforce` accepts only
  writes carrying a v1 binding (legacy writes fail with
  `SCOPE_BINDING_REQUIRED`); `legacy_compat` accepts only legacy writes;
  `read_only` accepts none. `doctor` reports `fiscalRuntimeMode`. Deployments
  upgrading from `v0.9.0` must set the mode explicitly to keep writing. See
  [docs/TROUBLESHOOTING.md](docs/TROUBLESHOOTING.md#runtime-mode).

### Documentation

- Landing-page README, task-oriented guides (`docs/GETTING-STARTED.md`,
  `docs/PRODUCT.md`, `docs/DATA-SECURITY-PRIVACY.md`,
  `docs/TROUBLESHOOTING.md`), and runnable synthetic-data `examples/`.
- `ROADMAP.md` refocused on future outcomes and readiness gates; `CONTRIBUTING.md`
  gains a first-contribution path and a contract-change flow.

## [v0.9.0] — 2026-10-27 (GitHub release)

First tagged Go engine release since `v0.2.1`. It ships every milestone
delivered on `main` since then: v0.3.0 Accounting Memory Kernel, v0.4.0
Evidence, Conflict and Judgment, v0.5.0 Close Intelligence, v0.6.0 Fiscal Policy
Memory, v0.7.0 Evidence Objects, v0.8.0 Evidence Lifecycle, and v0.9.0 Review
Workspace, plus the 2026-08-19 slices listed below. Those milestones were
recorded here as "released-on-main" or "unreleased" but were never tagged, so
`v0.2.1` was the last installable engine until now.

> **Breaking for v0.2.1 consumers — lifecycle model.** The observation lifecycle
> changed from `draft → reviewed → promoted → superseded` (contract `lifecycle`
> 0.1) to the approval-gated model in `contracts/lifecycle.md` 0.5 (frozen-for-0.5):
> `pending_review → approved | rejected | returned`, plus `voided` and
> `superseded`. Under the 0.x version policy (`RELEASING.md`) this ships as a
> MINOR. Consumers that only read through `engram_context` or `engram_search`
> are unaffected. The read-only consumer Drenyra Shell was probed against this
> build before it re-pinned.

### Fixed — the engine reports its real version

- The MCP `serverInfo.version` was a hard-coded `const` (`0.3.0`; the
  `0.2.1` snapshot reported `0.2.0`), and goreleaser stamped
  `-X main.version`, a symbol that does not exist, so no build ever reported
  its tag. `engineVersion` is now a `var` (default `0.9.0`), and `.goreleaser.yml`
  stamps `internal/server.engineVersion` with the tag.

The TypeScript reference package keeps its own `0.0.1-prealpha.x` track
(`RELEASING.md` → Version policy) and is not part of this tag.

### Workflow — SDD/OpenSpec retired, ODD is the only workflow

- `openspec/` is removed. The 7 archived changes keep their requirements as
  `specs/<change>/spec.md` (verbatim); their other artifacts stay in git history.
- The conventions and verification order from `openspec/config.yaml` move to the
  new `AGENTS.md`. `CONTRIBUTING.md` points to ODD feature documents under
  `odd/tasks/`. See `odd/tasks/sdd-to-odd-migration.md`.

> Milestone-by-milestone detail: [ROADMAP.md](ROADMAP.md) Phases 3–6f.

### v0.7.0 — Evidence Objects (local-first slice)

Content-addressed WORM object bytes (`objects/<sha[0:2]>/<sha[2:4]>/<sha256>`),
schema-v8 immutable metadata, `object_stored` receipts, scoped store/get,
object-level rehash verification, CLI/HTTP/MCP surfaces.

### v0.8.0 — Evidence Lifecycle (retention, holds, purge, export)

Versioned retention policies (put/resolve/evaluate), object-level legal holds
(place/lift/list), the approved purge pipeline (request → approval → physical
execution), and the deterministic lifecycle export. Schema v12.

### v0.9.0 — Review Workspace (engine-side slice)

Scope-first review queue over `pending_review` (deterministic ordering,
bounded pagination), review-detail assembly (structured diff, evidence WORM
availability, rule refs/vigencia, open judgments, envelope H1, boundary
notice), AUTHENTICATED reject-with-reason and the non-terminal `return`
decision, SoD + review-checks anti-rubber-stamp gates, per-principal velocity
alerts, MCP/HTTP/CLI surfaces. Schema v13. Contracts extended (lifecycle,
receipts, approval). Design: docs/architecture/review-workspace-v0.9.md.

### Phase 6 — Fiscal Policy Memory (v0.6.0, delivered 2026-08-10)

Versioned rules with temporal vigencia + jurisdiction (`policyRule`), schema
v14 structured rule links (`rule_links.version` + `effective_at`), the
`RuleImpact` regulatory-change read (CLI/MCP/HTTP), and the pure
`ResolveRuleVersionFromChain` + `rule version/vigencia` verification layer
(Go↔TS mirrored). Contracts: memory.md, verification.md.

### Search baseline benchmark + FTS5/BM25 decision

Deterministic 25.5k-memory corpus, 203 labeled queries + 14 leakage probes:
Recall@10 0.931, MRR@10 0.931, warm p95 31ms, leakage 0 — the baseline MEETS
every §8.3 target; FTS5/BM25 NOT adopted (§8.4). docs/benchmark/search-baseline-v0.1.md.

### Comprobante ingestion adapter contract (§7.3)

`core.ParseComprobanteXML` (minimal UBL 2.1, SUNAT mod-11 RUC checksum, whole
cents), `core.ParseCDRXML`, `server.IngestComprobante` (WORM store), CLI
`object ingest`. Explicit NON-integration boundary (no SUNAT credentials).

### Identity — first production slice: stateless OIDC access tokens

`drenyra-engram serve` can now validate OpenID Connect access tokens as a first
production identity slice on the HTTP surface, alongside the session-based CLI
path. Implemented but not yet released when first recorded here; shipped in
`v0.9.0`.

- **Stateless RS256 access-token validation** ([internal/auth/oidc.go](internal/auth/oidc.go)): `alg` pinned to RS256 (no algorithm confusion); `kid` required and resolved from an in-memory JWKS cache (unknown `kid` triggers exactly ONE refresh, then fails closed); the `iss` and `aud` claims must match the configured settings exactly; `sub` and the tenant/company custom claims are required; `exp`, `nbf` and `iat` are enforced with a bounded clock skew. Raw tokens are never persisted, logged or hashed.
- **DB membership/scope cross-check**: the verified `(sub, tenant, company)` tuple must exist in `memberships` (`LookupMembershipByScope`); missing → `PRINCIPAL_INVALID`, inactive → `MEMBERSHIP_INACTIVE`. Claims alone never mint membership.
- **Standard assurance only**: no ACR/MFA elevation — `acr` and `amr` are ignored; no ID tokens, no browser/refresh flows, no user provisioning; the engine remains a resource server. Token revocation is bounded to DB membership state.
- **Fail closed at startup**: a partial or invalid `DRENYRA_OIDC_*` set aborts `serve`; OIDC stays disabled by default (`EnableOIDC`); the shared `--token` guard remains a transport guard, never identity.
- **Surfaces**: `serve` routes JWT-shaped credentials to OIDC when enabled; session/service credentials keep the existing path. CLI `auth login` is unchanged.
- **Configuration**: `DRENYRA_OIDC_ISSUER` and `DRENYRA_OIDC_AUDIENCE` enable it; optional `DRENYRA_OIDC_JWKS_URL`, `DRENYRA_OIDC_CLAIM_TENANT`, `DRENYRA_OIDC_CLAIM_COMPANY`, `DRENYRA_OIDC_CLOCK_SKEW`. See [docs/architecture/oidc-access-token-identity.md](docs/architecture/oidc-access-token-identity.md).

### Scope-param-rollout — identity→scope binding (delivered 2026-08-19)

Identity→scope binding at the three adapter surfaces (schema-param rollout,
`contracts/scope.md` v1 section): when a verified approval principal is present,
the effective scope MUST exactly match the principal's membership scope before
the operation proceeds — `TENANT_SCOPE_MISMATCH` / `COMPANY_SCOPE_DENIED`, no
fallback, no rewrite. Shared-token/reference and institutional surfaces are
unchanged; `requireToken` stays the shared-token guard. HTTP (`httpQueryScope`
choke point), MCP (`HandleMessageContext` + `decodeScope` + the five
`core.Scope` tools) and CLI (`cliBindScope` on search/context). No schema,
policy, store or `DRENYRA_DEFAULT_SCOPE` change; cross-tenant matrix +
exhaustiveness guard green.

### SDD-060 tenant surface — tenant list + consolidate (delivered 2026-08-19)

Operator tenant CLI (SDD-060 Fases 1 y 3): `tenant list` enumerates tenants
from identities + observations — ids/counts only, never per-tenant content.
`tenant consolidate --ruc <RUC> [--period] [--dry-run | --apply]` detects
topic-key drift within one RUC via the golden-parity `FoldTopicKey` (Go↔TS
byte-identical vectors, contract `topic-fold`); `--apply` merges each drifted
chain into the canonical chain through the existing audited supersede path
(`memory_superseded` receipts + transition log). Dry-run is the default with
ZERO writes; adversarial cross-RUC isolation tested. No schema change.

### Legacy re-encryption — `encrypt` command (delivered 2026-08-19)

`drenyra-engram encrypt [--dry-run | --apply]` re-encrypts legacy plaintext
content of company-scope observations under `DRENYRA_ENCRYPTION_MASTER_KEY`
(per-tenant derived keys, same envelope semantics as new writes). Dry-run is
the default (ZERO writes, per-tenant report); `--apply` runs in ONE
transaction (fail closed, no partial batch) and is idempotent. Hashes,
receipts, relations and the transition log are untouched (the decrypted
memory is byte-identical). Schema v16 refines the immutability trigger to
permit ONLY the exact legacy-plaintext → encrypted-at-rest transition —
institutional and already-encrypted rows are never touched.

### Confidence required on every memory (delivered 2026-08-19)

`confidence` is now a REQUIRED 0..1 field on every observation (SDD-060
criterion 3): `AccountingMemory.Confidence` and `SaveInput.Confidence` are
non-pointer `float64` (always serialized; `INVALID_CONFIDENCE` range
validation runs on every write). Schema advances v16->v17 additively with two
`observations_confidence_required_*` triggers (BEFORE INSERT; BEFORE UPDATE OF
confidence) that abort `CONFIDENCE_REQUIRED` on a NULL-confidence write -
defense in depth for writers that bypass core validation. Legacy rows are
PRESERVED unchanged (NULLs read back as confidence 0; no re-hash, no
backfill): the column has been nullable since v1->v2, so failing on legacy
NULLs would strand every pre-v17 store. The authority boundary is unchanged -
memory is never evidence (already enforced by `drenyra-ai` `MEMORY_SHAPED`).

### At-rest content encryption + sync guard (delivered 2026-08-19)

Opt-in per-tenant at-rest content encryption (SDD-060 §5):
`DRENYRA_ENCRYPTION_MASTER_KEY` (32 bytes, hex/base64) derives a per-tenant
AES-256-GCM key via HKDF-SHA256 (separable keys — right-to-delete posture);
company-scope CONTENT narrative is encrypted at rest (schema v15 additive:
`content_cipher`/`content_nonce`/`content_algo`). Reads fail closed: no key →
`ENCRYPTION_REQUIRED`, wrong key → `DECRYPTION_FAILED` (GCM), never partial.
Legacy rows stay plaintext and readable in both modes (default OFF — existing
deployments unchanged). `sync` refuses to copy an encrypted source into a
plaintext sink (`SYNC_ENCRYPTION_MISMATCH`); both-encrypted sync re-encrypts
on the target via `ImportObservation`.

### Delivery references and readiness evidence (moved from ROADMAP.md)

These facts were recorded only in `ROADMAP.md` before it was refocused on future
outcomes. They are kept here unchanged in substance.

- **Implementation commit ranges.** v0.4.0 Step 1 `9d4211c..65af686`, Step 2
  `0333a29..b49436f`, Step 3 `5e07d90..1eb9055`, Step 4 `c1ddfee..36b39f1`;
  v0.5.0 `3eab1e1..2fe6a7e`.
- **v0.4.0 acceptance criteria (12, all closed).** 1 an agent proposes a
  contradiction but cannot confirm it · 2 an authenticated human without
  company access cannot approve · 3 an authorized accountant approves exactly
  the envelope reviewed · 4 the memory changes between review and approval →
  optimistic conflict · 5 the approval emits an offline-verifiable Ed25519
  receipt · 6 a modified signature fails · 7 a removed evidence is detected by
  verification · 8 a confirmed judgment can be superseded, never edited · 9 Go
  signs and TS verifies · 10 TS canonicalizes and Go verifies · 11 an approved
  superseded memory produces a new `pending_review` revision · 12 the verifier
  never presents cryptographic integrity as accounting correctness.
- **v0.6.0 rule links and impact.** `SaveInput.ruleLinks[]` pins the exact rule
  revision at the decision instant (schema v14: `rule_links.version` +
  `effective_at` + `idx_rule_links_ref`) with `RULE_LINK_VERSION_CONFLICT`
  idempotency and the closed-period gate; `RuleImpact` unions structured pins
  with legacy bare refs and fails with `RULE_CHAIN_AMBIGUOUS` on an ambiguous
  chain; `ResolveRuleVersionFromChain` returns `RULE_NOT_IN_FORCE`,
  `RULE_VIGENCIA_OVERLAP`, `RULE_VERSION_MISMATCH`, or `RULE_STATUS_INVALID`;
  legacy refs are skipped by the `rule version/vigencia` verification layer and
  an invalid pin fails it. Design: docs/architecture/fiscal-policy-memory-v0.6.md.
- **v0.7.0 object store behavior.** The object id is the SHA-256 hex of the
  bytes; storing identical bytes again is a no-op (`created=false`, no
  receipt); there is no overwrite or delete API; a path escape fails closed as
  corruption with no silent repair. The v7→v8 migration runs in one
  transaction and copies and swaps `receipts` to extend the subject and action
  CHECK constraints. Architecture: docs/architecture/evidence-object-v0.7.md.
- **Reconstructible-close demo fixture (2026-08-10).** The deterministic
  fictional drill `TestReconstructibleCloseFixture` proves the chain balance →
  ledger ref → entry → evidence object → rule + vigencia → judgment → approval
  → offline verification without the original agent
  (docs/demo/reconstructible-close.md). It advanced gate G-2 to PARTIAL; a real
  or anonymized close is still required. It also fixed a verifier gap:
  `evidence_linked` provenance now resolves by (memory, timestamp, ref), so
  same-second XML+CDR pairs are unambiguous.
- **v1-readiness engineering evidence (2026-08-11).** G-6: Go fuzz targets
  (comprobante XML, receipt payload canonicalization, search tokenizer), 21
  committed seeds, `make fuzz-ci` (3×30s bounded), doctor SQLite health checks
  (quick, integrity drill-only, foreign-key, cell-size), a copy-only corruption
  drill (marked copy, detection-required, `STORE_WRITE_FROZEN` retry-proof
  latch, byte-preserved evidence), and a restore drill (`VACUUM INTO` + 4-check
  verify + 6-case negative matrix); the fuzz harnesses found and fixed a parser
  bug that silently accepted trailing garbage in amounts. G-7:
  docs/security/key-compromise-response.md (NIST SP 800-57, 8 steps), a gap
  analysis showing implementation matches the contract, and the FZ-3 cutoff
  boundary matrix as a permanent regression. G-10: the read-only
  reconstructibility surface (CLI/MCP/HTTP) scoring material decisions
  reconstructible to evidence + rule + approval, with frozen
  eligibility/classifier semantics and golden Go↔TS vectors.
- **Test counts at the time of delivery** (not current): v0.2.0 foundation 40 Go
  tests; v0.3.0 kernel 280 Go tests; v0.6.0 Go 9/9 packages and 360 TS tests;
  v0.7.0 360 TS tests in 25 files; v0.9.0 Go 9/9 packages and 352 TS tests.

## v0.4.0 — Evidence, Conflict and Judgment (not tagged; shipped in v0.9.0)

### Step 1 — ApprovalPrincipal autenticado (DONE)

Approval no longer trusts the text `"human"`: it derives an authenticated,
pre-verified principal from the session and authorizes with a versioned,
reproducible policy against the exact envelope version that was reviewed.

- **Principal is never caller-declared**: `approveMemory({ memoryId, reason,
  expectedEnvelopeHash, requestId }, authenticatedPrincipal)` — the principal
  is a separate verified argument built only inside `internal/auth` via
  `Resolver.Authenticate`; no public arbitrary-input constructor. HTTP body,
  MCP arguments and CLI flags can never supply `actorKind`/`subjectId`/`roles`
  (strict surfaces reject them with `DisallowUnknownFields`).
- **Two envelope hashes**: status participates in the envelope hash, so
  approving changes it. The immutable `approval_events` row records
  `reviewedEnvelopeHash` (H1, what the human examined) AND
  `resultingEnvelopeHash` (H2, the approved state). A memory that changed
  after review (evidence/rule linked, status moved) fails with
  `ENVELOPE_MISMATCH` carrying only the two hashes.
- **Atomic transition**: one SQLite `BEGIN IMMEDIATE` transaction (write
  intent before race-sensitive reads) — idempotency resolution → locked
  re-read → scope/status checks → fresh H1 recompute → pure policy → guarded
  status flip + H2 → immutable event → completed reservation. Concurrent
  approvals produce exactly ONE transition; retries replay the committed
  result (`idempotentReplay: true`).
- **Versioned policy `approval-policy/v0.4.0`** (`internal/authz`, pure): base
  role matrix by fiscal effect, declared `materialityLevel` raises the
  accounting ladder, minimum assurance `standard` (`strong` for
  `sunat_filing`); frozen reason codes and check order.
- **Identity storage (schema v3, additive migration)**: `companies`,
  `memberships`, `membership_roles`, `sessions` (token hashes only),
  `approval_events` (immutable triggers), `idempotency_keys`;
  `observations.materiality_level`.
- **Surfaces**: HTTP `POST /accounting/memories/{id}/approve` (legacy route
  compiled but disabled by default, removed in v0.5.0) · MCP
  `accounting_approve(memory_id, expected_envelope_hash, reason, request_id)`
  fails closed `AUTHENTICATION_REQUIRED` without a session binding · CLI
  `auth login` + `auth seed-local-dev` (DRENYRA_ENV=local_dev only) +
  authenticated `approve` (caller-supplied `--actor` removed).
- **Parity**: shared golden protocol extended with a `contract`
  discriminator; six new vectors (authorized/unauthorized closing,
  cross-tenant, stale-envelope, approved-result-envelope,
  canonical-principal-role-order) pass identically in Go and TS.

### Frozen decisions

- The **principal never travels in the payload** (ADR-003 corrected command
  shape): `approveMemory` takes the principal as a separate verified
  argument. External JSON declaring `{ actorKind, subjectId, roles }` is
  rejected, not ignored.
- **Service assertions are opaque stored bearer credentials** (token hash in
  `sessions`, `authentication_method='service_assertion'`); no self-declared
  JWT claims until a signed-assertion trust contract exists. OIDC recognized
  but not resolvable in Step 1 — superseded by the stateless OIDC
  access-token slice in the v0.9.0 section above.
- **Materiality is a declared level** (`materialityLevel`: normal | material |
  critical, set by the writing agent); the policy never reinterprets the
  `Materiality *int64` threshold field.
- **Legacy HTTP approval route**: compiled for one release, disabled by
  default, removed in v0.5.0.

### Step 2 — Conflictos adjudicables / AccountingJudgment (DONE)

An agent may PROPOSE a contradiction but never confirm it. Only an
authenticated principal adjudicates; a confirmed judgment is immutable and a
correction is a NEW judgment that supersedes it.

- **First-class entity**: `AccountingJudgment` (schema v4 `judgments` +
  immutable `judgment_events` + `judgment_idempotency_keys` +
  `judgment_relations`; additive v3→v4 migration, fail-closed).
  `proposed → confirmed|rejected|withdrawn|superseded`;
  `confirmed → superseded` only. Confirmed rows are immutable (SQLite
  triggers) — the only legal update is the atomic confirmed→superseded
  routing of a correction.
- **Authority never caller-declared**: agents/systems propose and withdraw
  (provenance only — the same proposer identity is enforced); only a
  `VerifiedApprovalPrincipal` confirms/rejects under the frozen
  `judgment-policy/v0.4.0` (senior_accountant minimum via ladder, assurance ≥
  standard, exact tenant, company in scope).
- **Atomic adjudication**: one `BEGIN IMMEDIATE` transaction — idempotency →
  locked re-read → status → fresh `ComputeJudgmentHash` vs
  `expectedJudgmentHash` (mismatch carries only the two hashes) → pure policy
  → guarded status flip + immutable event + relation projection → completed
  reservation. Two concurrent confirms produce exactly one transition.
- **Corrections**: a new proposed judgment with `predecessorId`; confirming it
  atomically supersedes the confirmed predecessor and routes readers
  (`judgment_relations` + `JudgmentSuccessorOf`).
- **Confirmation does not approve**: the related observations keep their
  status — adjudication and approval are separate acts (contracts/approval.md).
- **Legacy gap closed**: `accounting_judge` (caller-supplied `actorId`) is
  REMOVED from MCP; `API.Judge` fails closed `AUTHENTICATION_REQUIRED` and no
  longer writes (removed in v0.5.0).
- **Surfaces**: HTTP `POST /accounting/judgments` + `/confirm` + `/reject` +
  `/withdraw` (strict bodies, Idempotency-Key) · MCP
  `accounting_judgment_propose/confirm/reject/withdraw` (confirm/reject fail
  closed without a session) · CLI `judge propose|confirm|reject|withdraw|show`
  (confirm/reject bound to the 0600 auth session).
- **Parity**: golden protocol `contract: "judgment"` — five vectors
  (proposed-confirmed, agent-cannot-confirm, cross-tenant-adjudicator,
  superseded-judgment-corrects-confirmed, immutable-confirmed) pass
  byte-identically in Go and TS.

### Step 3 — Receipts Ed25519 (DONE)

Every immutable act emits a canonical, offline-verifiable Ed25519 receipt,
atomically inside the act's transaction.

- **Canonical signed envelope** (`SignedReceipt`): subjectType, subjectId,
  action, tenantId, companyId, fiscalPeriodId, payloadHash,
  previousReceiptHash, principalId, membershipId, policyVersion, algorithm,
  keyId, signature, issuedAt. Byte-identical canonicalization in Go and
  TypeScript (compact JSON, fixed property order, no HTML escaping); an
  approval signs reviewedEnvelopeHash (H1) + resultingEnvelopeHash (H2) +
  principal identity + action + reason + policyVersion + timestamp.
- **8 acts covered**: memory_recorded, memory_approved, memory_rejected,
  memory_voided, relation_confirmed, relation_rejected, evidence_linked,
  memory_superseded — each emitted inside its own transaction (signing failure
  rolls back the act), with the transaction's captured timestamp.
- **Per-subject chain**: `previousReceiptHash` = ReceiptHash of the prior
  receipt of the same subject; genesis empty. The writer lock prevents chain
  forks.
- **Key lifecycle** (schema v5): private seed in a user-only file (0600,
  `keys init|show|rotate`); SQLite stores public keys only (`signing_keys`,
  revocation one-way); `keyId = ed25519:<sha256(pubkey)>`; rotation is
  explicit; revoked keys never sign; historical acts are never backfilled.
- **Parity**: golden vector `receipt-ed25519-v1.json` proves Go signs / TS
  verifies AND TS canonicalizes/signs / Go verifies (RFC 8032 deterministic
  Ed25519; Node key derivation via JWK import, byte-identical to Go).
- **Boundary**: receipts prove an act happened unaltered — they NEVER imply
  accounting correctness. Cross-product authorization gates remain in
  `drenyra-ai`; Engram's act receipts are its own immutable record
  (ecosystem-boundaries.md and trust-model.md reconciled).

### Step 4 — Verificación offline (DONE)

`drenyra-engram verify memory|judgment|receipt` answers per layer and always
ends with **"Accounting correctness: NOT ASSERTED"**.

- **Pure layer logic** (internal/core/verify.go) with an exact TypeScript
  mirror (core/verify.ts) and a shared Go↔TS parity fixture: payload
  canonicalization (strict, byte-equal), envelope integrity (ReceiptHash
  recompute), signature (Ed25519 over the canonical unsigned envelope),
  signing-key validity (historical timing: issued before revocation passes,
  at/after fails), tenant/company scope (against the stored subject, not
  self-consistency), chain link (genesis + predecessor hash), principal
  provenance (verified acts vs immutable event snapshots; claimed acts =
  attribution continuity), supersession chain (SuccessorOf walk), evidence and
  rule availability (envelope recompute from current links — a removed link,
  even via direct SQL, is detected), judgment hash (ComputeJudgmentHash vs the
  decision receipt).
- **CLI**: `verify memory|judgment|receipt` with exit 0 (passed) / 1 (layer
  failure, report still emitted) / 2 (usage/store errors); `receipt` accepts a
  64-hex hash (portable identity) or a decimal row id.
- **AC7 proven**: a memory whose evidence link row is removed fails the
  evidence-availability layer and the current-envelope recompute diverges from
  the receipt's resultingEnvelopeHash.
- **AC12 proven**: every report — all-pass AND failed — ends with exactly
  `Accounting correctness: NOT ASSERTED`. The verifier never presents
  cryptographic integrity as accounting correctness.

## Milestone v0.4.0 COMPLETE — Evidence, Conflict and Judgment

All four verticals and all 12 acceptance criteria are closed:

1. ApprovalPrincipal autenticado (contracts/approval.md)
2. Conflictos adjudicables / AccountingJudgment (contracts/judgment.md)
3. Receipts Ed25519 (contracts/receipts.md)
4. Verificación offline (contracts/verification.md)

Drenyra ya no confía en el texto `"human"`: confía en una identidad
autenticada, una autorización reproducible, la versión exacta que fue
revisada, y una cadena de receipts Ed25519 verificable offline que prueba que
ningún acto fue alterado — sin jamás afirmar que la decisión contable sea
correcta.

## v0.5.0 — Close Intelligence (not tagged; shipped in v0.9.0)

Monthly close with an ENFORCEABLE period gate, first-class adjudicated
reconciliations, period-over-period comparison and automatic agent context.

- **Monthly close (cierre)**: `CreateClose` builds the canonical
  `closing/CIERRE-YYYYMM` summary memory (frozen CloseSnapshot: counts, signed
  cents totals with same-scope source memories, pending-item digest,
  summaryHash). Controller approval projects `period_closures` and **blocks all
  period-scoped mutations** (save, transitions, links, judgments,
  reconciliations) until an explicit controller `ReopenPeriod` — the gate lives
  INSIDE the write transaction (PERIOD_CLOSED, no adapter bypass, no TOCTOU).
  Receipts `memory_closed` / `memory_reopened` (schema v6).
- **First-class reconciliations**: adjudicated `Reconciliation` entities
  mirroring the judgment pattern — propose/confirm/reject/withdraw/supersede,
  `ComputeReconciliationHash` guard, `reconciliation-policy/v0.5.0`
  (controller), confirmed projects the `reconciles` observation edge,
  `varianceCents` engine-derived, cross-period entities keep fiscalPeriodId
  NULL. Receipts `reconciliation_confirmed` / `reconciliation_rejected`.
- **Period-over-period comparison**: `ComparePeriods` (pure read) with chain
  deltas (new/removed/changed by topic key, period-stripped content
  comparison), status changes, pending-item delta by chain topic, close state;
  HTTP `/accounting/periods/compare`, MCP `accounting_compare_periods`, CLI
  `compare-periods`.
- **Automatic agent context**: `DRENYRA_DEFAULT_SCOPE` (exact scope, never
  inferred) → `initialize._meta["drenyra/currentContext"]` +
  `accounting_current_context`; PeriodSummary extended with latestClose /
  closureState / pendingItems; stale MCP lifecycle text replaced.
- Contracts frozen: contracts/closing.md, contracts/reconciliation.md,
  contracts/period-comparison.md; contracts/lifecycle.md updated to 0.5.

## v0.3.0 — Accounting Memory Kernel (not tagged; shipped in v0.9.0)

> **Nomenclature note:** the original vision's "V0.2 Evidence and Judgment" is
> NOT closed by this release — adjudicated contradictions, cryptographic
> receipts and offline verification are `v0.4.0` (Evidence, Conflict and
> Judgment). The numbering continues: `v0.5.0` Close Intelligence, `v0.6.0`
> Fiscal Policy Memory, `v1.0.0` Institutional Accounting Brain.

### Frozen decisions (v0.3.0 review round 2)

- **Evidence/rule refs are SETS**: `canonicalRefs` (sort + unique) runs before
  the envelope hash in Go and TS — `[XML, CDR]` and `[CDR, XML]` now produce
  the SAME envelope hash. Two runtimes loading the same links in different SQL
  orders can no longer diverge. When ordinal or role matters, an explicit
  EvidenceLink entity is the vehicle, not a bare ref list. Golden vectors
  `evidence-order-1/2` were re-pinned to the same envelope.
- **Vigencia provenance is recorded**: `Validity.Source` distinguishes
  `"declared"` (written explicitly by a v2 caller) from
  `"migrated_from_effective_at_v1"` (inferred during the v1→v2 migration — the
  v1 `effective_at` doubled as the vigencia start). An audit never mistakes an
  inferred vigencia for originally confirmed data.
- **Fix (carried from bed2ecd)**: the v1→v2 migration backfill now writes
  `identity_hash` and `envelope_hash` (it calculated them but the SQL did not
  persist them — the import fallback masked it).

### Post-release fixes (review follow-ups)

- **P0.1 — persist `Validity.EffectiveAt`**: the vigencia start of a rule
  (published 1 Aug, effective 1 Jul, known 4 Aug) is now persisted in
  `validity_effective_at`, migrated from v1 stores and scanned back; the Go
  store no longer loses it (mirror TS already preserved it).
- **P0.2 — separate content/identity/envelope hashes**: `identityHash` (domain
  identity: scope + topicKey + effectiveAt + source reference) and
  `envelopeHash` (everything signable: identity + content + fiscal effect +
  source + evidence/rule refs + timestamps + supersession) join the canonical
  `contentHash`. `ImportObservation` decides on the envelope: matching envelope
  → exact duplicate (no-op); same identity + different envelope → immutable
  conflict; same content + different scope → independent memories.
- **P0.3 — terminal-state supersession policy**: the TS mirror no longer
  supersedes terminal heads (rejected/superseded/voided never reopen) and a
  new revision never inherits the previous approval (a fiscal effect lands it
  `pending_review` behind the human gate) — matching the Go store.
- **Shared golden vectors**: `testdata/golden/*.json` run from BOTH Go and
  TypeScript with FIXED expected hashes (content/identity/envelope), the
  approval gate and the initial status. Go creates → TS verifies the same
  hash; divergence fails one runner, never silently. 10 vectors: unicode,
  timezone offsets, materiality 0, evidence order, cross-tenant, late
  documents, system/agent/human actors, gated vs informative memories.
- **Known harness defect (P0.4, external)**: the gentle-ai review capture
  requires a provider-owned finding-id format inaccessible from this
  environment, and the client guard blocks repository commits without an
  exception for review-mode off. Commits for this release were executed by
  the maintainer from a terminal. Not fixable from the repository.

### Added

- **AccountingMemory v2 model** (`internal/core`): eight accounting kinds
  (`fact`, `evidence`, `decision`, `rule`, `exception`, `control`,
  `obligation`, `summary`), six statuses (`active`, `pending_review`,
  `approved`, `rejected`, `superseded`, `voided`), eight fiscal effects
  (`none`, `journal_entry`, `declaration`, `closing`, `adjustment`,
  `reclassification`, `approval`, `sunat_filing`), structured `Source`
  (`system`, `reference`, `actorId`, `actorKind`, `model`, `session`), triple
  timestamps (`effectiveAt`/`recordedAt`/`observedAt`), canonical
  `contentHash` (SHA-256 of the immutable content), `confidence`,
  `materiality` (int64 cents), `evidenceRefs`/`ruleRefs` and `receiptId`.
- **Human approval gate**: a memory with fiscal effect lands `pending_review`
  and only a human actor (`actorKind == human`) can `approve`/`reject` it;
  machine approval fails closed with `GATE_REQUIRES_HUMAN`. Voiding admits
  human/system, never agents. Supersession is explicit and atomic (status +
  `supersedesId` + `supersedes` relation in one transaction).
- **17 relations** (6 legacy + `supports`, `contradicts`, `explains`,
  `derived_from`, `posted_as`, `reconciles`, `reverses`, `requires`,
  `violates`, `approved_by`, `rejected_by`).
- **Store schema v2** with additive v1→v2 migration (legacy `type`→`kind`,
  `authority_status`→`status`, provenance→`source_json`; original columns
  preserved), `evidence_links`/`rule_links` tables, `receipt_id` column and
  sync import surfaces (`ImportObservation`, `ImportTransition`,
  `ApplyImportedStatus`, `SupersedeExplicit`).
- **Search filters**: kind/status/fiscal-effect filters over the mandatory
  scope-first isolation.
- **API v2**: `Approve`, `Reject`, `Void`, `Supersede`, `Judge` (documented
  professional adjudication with `explains` relation), `LinkEvidence`,
  `LinkRules`, `PeriodSummary` (the explainable period narrative — the killer
  demo: why did account 4011 end with this balance).
- **MCP**: 10 new `accounting_*` tools (`record`, `get`, `search`, `timeline`,
  `compare`, `judge`, `link_evidence`, `period_summary`, `context`, `doctor`)
  alongside the adapted `engram_*` surface (approve/reject/void replacing
  review/promote) — 24 tools total.
- **CLI**: `approve`, `reject`, `void`, `link-evidence`, `period-summary`,
  `timeline` commands; `save`/`supersede` adapted to the v2 model.
- **HTTP**: `/v1/observations/{id}/approve|reject|void` replacing
  review/promote; supersede with structured source.
- **Contracts**: `memory.md`, `lifecycle.md`, `provenance.md`, `scope.md`
  frozen-for-0.2 (kinds, gate, triple timestamps, source, hash, relations).
- **TypeScript reference mirror updated to v2**: `core/types.ts`
  (AccountingMemory, kinds, statuses, fiscal effects, source, canonical hash
  via WebCrypto), `lifecycle/transitions.ts` (approval-gated machine),
  `store/memory-store.ts` (v2 save with supersession + gate), `search/
  scope-first.ts` (kind/status/effect filters), `index.ts` and `lifecycle/
  index.ts` re-exported; reference tests rewritten to the v2 semantics.
- 280 Go tests green (was 106); `go test -race ./...` clean; 29 TS reference
  tests green (typecheck clean).

### Fixed

- **SQLite connection deadlock**: `queryMemories` resolved evidence/rule links
  while the scan `Rows` was still open, deadlocking under `MaxOpenConns(1)`;
  links are now resolved after the rows close.
- **modernc.org/sqlite tx quirks**: `defer tx.Rollback()` over an already
  committed transaction and indexed reads sharing a write transaction could
  hang the next connection use; transactions now use a conditional rollback
  and chain reads run before the write transaction.

### Removed

- The v1 lifecycle surface (`review`/`promote`, `draft`/`reviewed`/`promoted`
  statuses) is replaced by the v2 approval-gated machine. Legacy JSON reads
  and the migration preserve historical data.

## [v0.2.1] — 2026-08-03 (tag)

- Tag annotation: "chore(docker): publish engine image to GHCR (Dockerfile +
  workflow)". No changelog entry was written when this tag was cut. The
  `v0.9.0` entry records `v0.2.1` as the last installable engine before it.

## [v0.2.0] — 2026-08-03 (GitHub release)

### Released — Go engine Phase 2 complete (ADR-001)

- **v0.2.0 tag + GitHub release** with static binaries (linux/darwin/windows x
  amd64/arm64, CGO=0, pure Go) and release notes. The Go module is
  go-gettable at `github.com/arkelythex/drenyra-engram@v0.2.0`.
- 106 Go tests green; `go test -race ./...` clean; non-authorization boundary
  intact; Drenyra adapter live-tested 12/12 against the released binary.
- Note: the `0.0.1-prealpha.x` npm policy applies to the TypeScript REFERENCE
  package (unchanged since prealpha.1, destined to be retired per ADR-001).
  The Go engine ships via the GitHub release, not npm.

## 0.0.1-prealpha.4 — 2026-08-02

### Added — Full chain revision history (GET /v1/chain, engram_chain)

- **`GET /v1/chain?topicKey=<key>&ruc=&period=&organizationId=`** — the full
  revision history of a (topicKey, exact scope) chain, ordered by revision
  ascending (the counterpart of context/get_by_topic which return only the
  latest). Store `FindChain` (additive to the Store interface), server API
  `Chain`, and the 13th MCP tool `engram_chain`.
- Needed by the Drenyra fiscal-memory adapter (`findById`/`findRevisions`
  map to this surface) — the first consumer that requires every revision of
  a topic key, not just the current one.
- 4 new Go tests (API history + structural isolation, HTTP route + fail
  closed, MCP tool) — total 104 Go tests green; `go test -race ./...`
  clean on all 6 packages; build + vet clean.

## 0.0.1-prealpha.3 — 2026-08-02

### Added — Local/cloud sync (ADR-001 v0.2, Phase 2 complete)

- **`drenyra-engram sync --from <src-db> --to <dst-db>`** — additive,
  provenance-preserving, conflict-visible reconciliation
  (docs/SYSTEM-BOUNDARIES.md sync semantics). Imports the source's FULL revision
  history, relations and lifecycle audit trail into the sink with original
  ids, revisions and provenance (store `ImportObservation`/`TransitionExists`
  — verbatim, validated, idempotent; never a re-save that would fabricate
  ids). Lifecycle propagates via TRANSITION REPLAY through the lifecycle
  machine (the imported audit record is the row — nothing is duplicated).
- **Conflict-visible, never silently resolved**: divergent (topicKey, scope)
  chain heads are preserved in BOTH stores and linked with a `conflicts_with`
  relation plus a report entry; an id existing with different immutable bytes
  is skipped (IMPORT_CONFLICT surfaced); an illegal transition replay is
  reported. Re-running the same pair is a no-op.
- Cloud is out of scope (ROADMAP non-goals — deferred to drenyra-cloud); this
  closes Phase 2 of the standalone Go engine.
- Corrected during review (fresh-eyes verification found two real bugs,
  fixed with regression tests): (1) a first full sync into an empty sink
  imported observations at their final status, making earlier audit records
  look "backward" — phantom transition conflicts on every run and an empty
  sink audit trail; sync now imports records verbatim and converges status
  FORWARD-ONLY (log-less, because the imported record IS the audit row), so
  the trail is complete with no duplication. (2) a LAGGING sink (source
  advanced the chain after a prior sync) was misreported as a divergent
  conflict with a permanent conflicts_with relation; divergence is now only
  detected when the sink's head is NOT an ancestor in the source's chain.
- 13 new Go tests (sync engine 12, CLI smoke 1) — total 100 Go tests green;
  build + vet + gofmt clean; live smoke: A→B round trip, idempotent re-run,
  full-lifecycle one-shot sync (0 phantom conflicts), fast-forward (0 false
  conflicts), divergent-chain conflict surfaced with conflicts_with relation.

## 0.0.1-prealpha.2 — 2026-08-02

### Added — MCP + HTTP surfaces (ADR-001 v0.2, Phase 2)

- **Shared domain services** (`internal/server/api.go`): one semantic surface
  for every transport — save/get/search/context/compare/doctor/review/promote/
  supersede/relations/transitions with a single error classification
  (not-found/invalid/conflict). The CLI now delegates compare/review/promote/
  supersede to it, so verdicts and lifecycle semantics are byte-identical on
  every surface (no re-derived logic, no drift risk).
- **MCP server** (`drenyra-engram mcp`): Model Context Protocol over stdio
  (JSON-RPC 2.0, newline-delimited) plus POST /mcp on the HTTP port. 12
  `engram_*` tools (save/get/get_by_topic/search/context/compare/doctor/review/
  promote/supersede/relations/transitions) with JSON-schema input validation
  (-32602 on shape errors); domain failures return in-band tool results with
  isError=true and the engine's stable error codes. initialize handshake,
  notifications, ping, tools/list supported.
- **HTTP API** (`drenyra-engram serve`): REST /v1/* surface bound to
  127.0.0.1 by default (fail closed), optional bearer token
  (DRENYRA_ENGRAM_TOKEN / --token) required on every request when set, and
  status mapping 400/404/409/500 with a machine-readable error envelope.
- **Non-authorization boundary kept on every surface**: no authorize/approve/
  allow tool, endpoint, or command — enforced by tests (catalog reflection,
  route 404s, CLI help).
- 42 new Go tests (server API 14, HTTP 10, MCP 15, CLI smoke 3) — total 87 Go tests green;
  build + vet clean; live smoke: CLI save → HTTP doctor/context/search → MCP
  over HTTP → MCP stdio round trip.

## 0.0.1-prealpha.1 — 2026-08-01

### Added — CLI complete (ADR-001 v0.2)

- `compare` (identity/scope/content deltas + relation verdict: supersedes /
  related / not_conflict — supersedes checks the SOURCE status, the successor
  stays draft/promoted), `review` (draft→reviewed), `promote` (reviewed→promoted),
  `supersede` (promoted→superseded with required target + relation). 45 Go tests
  green; non-authorization boundary kept (authorize/approve/allow rejected).

### Added — v0.2 standalone Go engine foundation (ADR-001)

- Go module + core types/validators, lifecycle machine, SQLite store (pure Go,
  immutable history, schema guards), scope-first search with cross-tenant
  isolation, and the `drenyra-engram` CLI (save/search/context/doctor). 40 Go
  tests green; the non-authorization boundary is enforced (no authorize commands).

### Added

- Repository identity scaffolding: README, LICENSE, SECURITY, CONTRIBUTING, CODEOWNERS, architecture and roadmap docs.
- Draft contract index (`contracts/`): `memory`, `scope`, `lifecycle`, `provenance`.
- **Memory core** — the observation model defined by the contracts: structured observations with type, scope (company/RUC/period), topic keys, lifecycle states (draft → reviewed → promoted → superseded), vigencia, and provenance.
  - **Non-authorization boundary** — documented and carried in the provenance contract: memory guides, it never authorizes.
  - **PR 1 — Functional vertical:** in-memory store with immutable revisions, scope-first search with the REQUIRED cross-tenant isolation property (company A memory never retrievable from company B, even with identical text/topic key), lifecycle transitions, and the compile-time `NonAuthorizing` guard (31 tests).
  - **Strategy freeze + packaging:**
    - ADR-001 (engine strategy: standalone Go engine long-term; v0.1 TS contracts + in-memory reference + PostgreSQL adapter; contracts stay neutral) and ADR-002 (storage authority: PostgreSQL transactional authority; in-memory = reference only).
    - Frozen-for-0.1 semantics in `contracts/`: immutable revision model, write idempotency (updated/conflict/unknown outcomes), scope-filter-before-ranking, UNKNOWN fail-closed, migration policy.
    - Build to `dist/` (tsc, NodeNext, declarations), `engines >= 22`, complete `files` manifest, subpath `exports`, `verify:package` + `verify-packed-install` + prepack/prepublishOnly gates + CI package job.

  ### Notes

  - Pre-alpha: contracts beyond the frozen-for-0.1 semantics are not frozen; relations, sync, and surfaces (MCP/CLI/HTTP/TUI) are planned in the ROADMAP.
  - Version policy: `0.0.1-prealpha.x` until the first frozen contract, then `0.1.0`.

[Unreleased]: https://github.com/arkelythex/drenyra-engram/compare/v0.10.0...HEAD
[v0.10.0]: https://github.com/arkelythex/drenyra-engram/compare/v0.9.0...v0.10.0
[v0.9.0]: https://github.com/arkelythex/drenyra-engram/compare/v0.2.1...v0.9.0
[v0.2.1]: https://github.com/arkelythex/drenyra-engram/compare/v0.2.0...v0.2.1
[v0.2.0]: https://github.com/arkelythex/drenyra-engram/releases/tag/v0.2.0
