---
name: accounting-memory
description: Use Drenyra Engram accounting memory correctly. Trigger whenever work touches accounting, tax, SUNAT, a RUC, a fiscal period, a monthly close, reconciliations, evidence, or the engram_* / accounting_* MCP tools.
---

# Accounting memory with Drenyra Engram

Drenyra Engram is institutional accounting memory. It keeps the context around
an accounting decision (who, what, when, why, and the evidence) after the agent,
session, or contributor is gone.

> **Memory guides. Evidence demonstrates. A professional approves a memory
> review. Drenyra Engram never authorizes operations.**

## Hard rules

1. **Always pass the exact scope.** Every read and write takes
   `organizationId`, `companyId`, `ruc` (11 digits), and `period` (`YYYYMM`).
   Missing scope fails; a wrong scope finds nothing, by design. Never widen,
   guess, or reuse a scope from another client.
2. **Load context first.** Call `accounting_current_context` with the exact
   scope at the start of the work. When the server was started with a default
   scope, the context is already in `_meta.drenyra/currentContext`; refresh it
   with the same tool.
3. **Read before you write.** Search the scope (`accounting_search`) and the
   topic history (`accounting_timeline`) before recording. A new memory must
   supersede the right chain, never fork it.
4. **Record the why, not just the what.** `content` carries `what`, `why`,
   `where`, and `learned`. A reviewer six months later must reconstruct the
   decision from the memory alone.
5. **Propose; never decide.** Judgments and reconciliations are proposals. Any
   fiscal effect other than `none` puts the memory in `pending_review` for a
   human professional. Drenyra Engram never authorizes a journal entry,
   payment, declaration, or SUNAT filing, and you must never describe a memory
   as such an authorization.
6. **Confidence is not evidence.** Confidence is context. Evidence objects
   (`accounting_object_store`, `accounting_link_evidence`) and receipts are
   what demonstrate.
7. **Money is whole int64 cents.** Never send, compute, or round a float amount.
8. **Bind fiscal writes under `enforce`.** With
   `DRENYRA_FISCAL_RUNTIME_MODE=enforce`, every protected write (record,
   supersede, evidence store/link, close create) carries a strict v1
   `fiscalScope` binding: `version` `v1` plus `tenant`, `organization`,
   `company` (checksum-valid RUC), `fiscalPeriod`, `ledgerBook`,
   `operationType` (for example `memory.save`), `sourceSnapshot` (lowercase
   SHA-256 hex), `policyVersion`, `actor`, and `authorityLevel` (`PREPARE` for
   writes). See `contracts/fiscal-scope-v1.md`. The binding states scope
   intent only and never grants authority.

## Workflow

| Step | Tool |
| --- | --- |
| Load the session scope and context | `accounting_current_context` |
| Find what is already known | `accounting_search`, `accounting_context`, `accounting_timeline` |
| Record a fact, decision, rule, or exception | `accounting_record` |
| Attach the supporting document | `accounting_object_store`, then `accounting_link_evidence` |
| Flag a conflict between two memories | `accounting_judgment_propose` |
| Propose a match between two amounts | `accounting_reconciliation_propose` |
| Explain a period | `accounting_period_summary`, `accounting_compare_periods` |
| Check engine health | `accounting_doctor` |

## Human gates

`accounting_approve`, `accounting_judgment_confirm`,
`accounting_reconciliation_confirm`, `accounting_review_reject`, and
`accounting_review_return` are professional decisions. They derive the
principal only from an authenticated session; over MCP stdio they fail closed
with `AUTHENTICATION_REQUIRED`. Do not retry them, do not work around them, and
tell the user a professional must act through an authenticated surface.

## Failure handling

- `INVALID_SCOPE` or an empty result: confirm the exact scope with the user;
  never retry with a broader one.
- `FISCAL_WRITE_GATE_CLOSED` on write: the store is in `shadow` or
  `read_only` mode. Report it; do not change the mode yourself.
- `SCOPE_BINDING_REQUIRED` or `SCOPE_BINDING_INVALID` under `enforce`: add or
  fix the `fiscalScope` binding. Never ask to switch to `legacy_compat` to get
  around it.
- Never swallow an error. Report the stable error code to the user.
