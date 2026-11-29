# Fiscal rollout and rollback

This guide is for operators moving a store from legacy, unbound company memory to
v1 fiscal scope bindings. It covers how records are classified, which runtime mode
to run in at each step, how to roll back, and what stays blocked.

> [!IMPORTANT]
> A fiscal scope binding proves which tenant, RUC, period, and source snapshot a
> write belongs to. It never authorizes a ledger entry, declaration, filing,
> payment, or business act. Every verification report ends with
> `Accounting correctness: NOT ASSERTED`.

Requirements of record: [`specs/fiscal-runtime-foundations/spec.md`](../specs/fiscal-runtime-foundations/spec.md).
Binding contract: [`contracts/fiscal-scope-v1.md`](../contracts/fiscal-scope-v1.md).

## How records are classified

Every company-scoped record is one of:

| Class | Meaning | What happens to it |
| --- | --- | --- |
| `legacy` | No complete, verified v1 binding | Stays readable under its original contract and is labelled legacy/unbound. It is never upgraded by inference. |
| `v1` | All ten scope elements, the version, and a verified binding hash | Protected writes require `enforce`. |
| unverifiable | Binding evidence is missing, inconsistent, or tampered | Never reported as a v1 pass. |

Migration to schema 18 is additive. It does not invent values, rewrite RUCs, delete
records, or alter receipts. A legacy record whose RUC fails the SUNAT checksum is
reported as a count plus an opaque identifier, never by its RUC, and stays legacy.
Fixing it needs a separate, audited operator decision.

## Runtime modes

`DRENYRA_FISCAL_RUNTIME_MODE` is read once when the store opens. It gates the
company-scoped protected writes: save, approve, supersede, linking evidence or rules,
and storing objects. Reads always work.

| Mode | Accepts | Refuses with |
| --- | --- | --- |
| `shadow` | No protected writes | `FISCAL_WRITE_GATE_CLOSED` |
| `enforce` | v1 writes carrying a strict fiscal scope binding | `SCOPE_BINDING_REQUIRED` for legacy writes |
| `legacy_compat` | Legacy, unbound writes | `FISCAL_WRITE_GATE_CLOSED` for v1 writes |
| `read_only` | No protected writes | `FISCAL_WRITE_GATE_CLOSED` |

No single mode accepts both legacy and v1 writes. Any other value stops every command
before the store opens: `invalid DRENYRA_FISCAL_RUNTIME_MODE "<value>"`.

Which default applies depends on how the engine starts:

- **The variable is unset:** the store runs in `shadow`, the fail-closed default, and
  the CLI prints a warning on stderr.
- **Installed with `drenyra-engram setup claude-code`:** setup writes `enforce` into
  the MCP server configuration unless you pass `--mode`. That is a value setup chooses
  for you, not the store's default.

`drenyra-engram doctor` reports the active mode as `fiscalRuntimeMode`.

## Rollout order

Run each step only after the one before it passes.

1. **Back up.** Copy the database file and the objects directory. Schema
   migrations have no downgrade path.
2. **Open under `shadow`.** Leave the variable unset. The additive migration runs
   and no protected write is accepted.
3. **Take the inventory.** This is read-only and changes no data:

   ```bash
   drenyra-engram doctor --fiscal-inventory --db engram.db
   ```

   ```json
   {"fiscalInventory":{"legacyCount":2,"v1Count":0,"unverifiableCount":0,"invalidLegacyRucCount":0,"invalidLegacyOpaqueIds":[],"truncated":false}}
   ```

   The inventory is available only from the CLI. `doctor` over HTTP and MCP does not
   include it, because the counts cover every tenant in the store file. When
   `truncated` is `true`, only the first 10,000 company-scoped records were scanned.
4. **Spot-check records.** `drenyra-engram verify memory <id>` runs offline: it reports
   v1 binding completeness and hash consistency, or labels the record legacy/unbound.
5. **Switch to `enforce`.** From here, writes must carry a v1 `fiscalScope` binding.
   Legacy data stays readable. Use `legacy_compat` only for a bounded local migration
   of legacy data, then switch back.

The frozen contracts behind these steps are guarded in CI.
`TestFrozenGoldenVectorsAreUnchanged` fails when a signed receipt vector or a fiscal
binding vector changes. Receipt payload formats are unchanged by the fiscal binding:
historical receipts verify under their original contract.

## Rollback

| State | Safe rollback |
| --- | --- |
| No v1 links exist yet | Restore the step 1 backup to run an older binary, or stay on a release that supports schema 18. |
| v1 links exist | Run `read_only`, or a release that supports schema 18. |

Never run a binary that predates schema 18 against a store with v1 links. An older
binary refuses a newer store with `unsupported store layout ... fail closed` (see
[Compatibility](COMPATIBILITY.md#sqlite-and-schema)). Never delete immutable evidence,
default an omitted review check to true, or relabel v1 records as legacy.

## Downstream consumers

`fiscal-onboarding-journey` depends on this rollout and stays blocked until this
specification's verification report passes. It exists only as planning documents.
It must consume the production binding persistence, the validator, and the public
professional approval path, not test substitutes. The verification report is
recorded in [`odd/tasks/fiscal-runtime-foundations.md`](../odd/tasks/fiscal-runtime-foundations.md).

The SUNAT SIRE compliance gates (`compliance:sire-gate`, `compliance:sire-repro`)
are defined in the `drenyra-gpui` repository, not in this one.
