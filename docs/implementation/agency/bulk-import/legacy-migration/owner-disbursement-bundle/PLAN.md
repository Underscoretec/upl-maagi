# Owner Disbursement & Expense Bundle — Implementation Plan

**Status**: Approved — Phase 1 ready to start
**Date created**: 2026-05-15
**Live progress**: [`PROGRESS_TRACKER.md`](./PROGRESS_TRACKER.md)
**Sibling work**: [`../legacy-id-persistence/IMPLEMENTATION_PLAN.md`](../legacy-id-persistence/IMPLEMENTATION_PLAN.md) — added `legacy_*_id` columns to entities.
**Trigger**: Butler customer's `Paiement_Proprietaire_17-01-01_26-05-06.csv` (~2,500 rows, 115 unique owners) cannot be imported because the disbursement processor requires `owner_email` and the customer's legacy data only carries `idpro` (legacy_owner_id). Manual mapping doesn't scale.

---

## 1. Overview

Extends the lease-bundle pattern (today: `renter_payments` only) to **`owner_disbursements`** and **`expenses`**. The customer exports MAAGI's properties + owners with their `legacy_*_id` columns, drops it next to their legacy disbursement / expense file, and runs `transform.py` (or the GAS variant). The script auto-resolves `legacy_owner_id` → `owner_code` and `legacy_property_id` → `property_code` — no manual `entity_map` maintenance.

**Key design decisions:**
- **Use `owner_code`, not `owner_email`, as the disbursement join key.** Email is missing for many legacy owners, churns, and is PII. `owner_code` is stable, always present, no PII.
- **Soft transition for backend processors** — accept either `owner_code` OR `owner_email` (one required); prefer code; log deprecation when only email is present. Avoids breaking current customers.
- **Reuse the existing `_VALIDATORS_BY_TYPE` registry** added by the bug #473 follow-up rejected-rows feature.

---

## 2. Engineering Principles (non-negotiable)

### 2.1 Test-backed code
Every backend change ships with unit + integration tests. Every script change ships with a unit test that uses a Butler-shape fixture. After each backend phase: `make test-unit && make test-integration` must pass.

### 2.2 API compliance
Property export endpoint must continue to comply with `CLAUDE-API-GUIDELINES.md` (snake_case, presentation helpers, tenant extraction). Adding columns to a CSV response is backward-compatible — old consumers ignore unknown columns.

### 2.3 Soft transitions
Both processor changes (Phase 2, Phase 3) keep accepting the legacy field (email-based identifier) while preferring the new code-based one. Never break existing customers who haven't migrated their tooling.

### 2.4 Python ↔ GAS parity
Whatever `transform.py` does, `Migration_Tool_Transform.gs` does. Same validators, same resolver, same outputs. Phase 5 must mirror Phase 4 line-for-line in behaviour.

### 2.5 Goose migrations
This Phase doesn't introduce schema changes — the necessary `legacy_*_id` columns already exist on `properties` and `owners` (added by `20260510000001_persist_legacy_ids.sql`). If any phase needs schema work, it goes through Goose.

---

## 3. Phase decomposition

```
Phase 1 — Backend export enhancement
    │
    ├──► Phase 2 — Disbursement processor (owner_code soft transition)
    ├──► Phase 3 — Expense processor (code-based identifiers)
    └──► Phase 4 — Python transform.py (--owner-bundle)
              │
              └──► Phase 5 — GAS port (mirror Phase 4)

After all of 2/3/4/5:
    │
    └──► Phase 6 — Final verification + docs
```

Phases 2, 3, 4 can run in parallel (no dependency between them once Phase 1 lands).

---

## Phase 1 — Backend property export adds `legacy_*_id`

### Scope
- Modify `internal/modules/property/presentation/handlers/property_handler.go:1348` (CSV export endpoint).
- Add **2 columns**: `legacy_property_id`, `legacy_owner_id`. Both pulled from `ImportMetadata` JSONB on the respective entity (set by legacy_combo importer per commit `8055307b`).
- **Do NOT add `owner_email`** (per user feedback — email is the wrong join key).
- Existing 18 columns unchanged. Position the new columns at the end.

### Files
| File | Action |
|---|---|
| `internal/modules/property/presentation/handlers/property_handler.go` | MODIFY — extend the header string + data-row format string + add `legacyOwnerIDs` map alongside existing `ownerCodes`/`ownerNames` lookups |
| `internal/modules/property/presentation/handlers/property_handler_test.go` (or sibling test file) | MODIFY/NEW — assert new columns appear in output, populated for legacy-imported tenants, blank for non-legacy ones |

### Tests
- Export endpoint test: properties without ImportMetadata → blank legacy columns. Properties with ImportMetadata → populated. Owners with ImportMetadata → populated `legacy_owner_id`.
- Header order regression test (new columns at the end; existing positions unchanged).

### Acceptance
- `make test-unit` passes.
- `make test-integration` passes.
- Manual: hit the export endpoint on dev DB after running a legacy_combo import; verify the new columns are populated for affected tenants.

---

## Phase 2 — Disbursement processor accepts `owner_code` (soft transition)

### Scope
- `owner_disbursement_import_processor.go`:
  - Validator: `owner_code` OR `owner_email` (one required). Prefer `owner_code` when both present.
  - When only `owner_email` provided: log deprecation warning ("owner_email-based disbursement identification is deprecated; please switch to owner_code") and continue.
  - `resolveOwner()` updated to take `(code, email string)` and try code first.
- New repository method `OwnerRepository.FindByCode(ctx, tenantID, code)` if not present (likely exists since owner_code is already used in API queries — verify).
- Update Schema introspection (`Fields()` method that lists known columns) to include `owner_code` with description "Stable owner identifier from MAAGI (preferred over owner_email for legacy data without registered emails)".

### Files
| File | Action |
|---|---|
| `internal/modules/import/infrastructure/processors/owner_disbursement_import_processor.go` | MODIFY |
| `internal/modules/owner/infrastructure/repositories/owner_repository.go` | MODIFY (add `FindByCode` if absent) |
| `internal/modules/owner/domain/repositories.go` | MODIFY (add interface method) |
| Repo mocks in test files | MODIFY |
| `internal/modules/import/infrastructure/processors/owner_disbursement_import_processor_test.go` | MODIFY — add tests for code-only, email-only, both-present (prefer code), neither-present (reject) |

### Tests
- `TestProcess_OwnerCodeOnly_Succeeds`
- `TestProcess_OwnerEmailOnly_StillWorks_WithDeprecationWarning`
- `TestProcess_BothProvided_PrefersCode`
- `TestProcess_NeitherProvided_Rejected`
- `TestProcess_OwnerCodeNotFound_Rejected`
- `TestFindByCode_*` repository tests

### Acceptance
- `make test-unit` passes.
- `make test-integration` passes.
- Existing email-based disbursement uploads still succeed (with deprecation log).

---

## Phase 3 — Expense processor accepts code-based identifiers (soft transition)

### Scope
- `expense_import_processor.go`:
  - When `bearer_type=owner`: `bearer_identifier` accepts owner_code OR email. Prefer code.
  - When `bearer_type=property`: a new optional `property_reference` column accepts property_code (already supported per the CSV header — verify).
  - When `bearer_type=renter`: `bearer_identifier` accepts renter_code OR email (a future improvement; document as TODO if owner-side scope is enough for this PR).
- Same deprecation-log pattern as Phase 2.

### Files
| File | Action |
|---|---|
| `internal/modules/import/infrastructure/processors/expense_import_processor.go` | MODIFY |
| `internal/modules/import/infrastructure/processors/expense_import_processor_test.go` | MODIFY — parallel test cases to Phase 2 |

### Acceptance
- `make test-unit` passes.
- `make test-integration` passes.

---

## Phase 4 — Python `transform.py` adds `--owner-bundle`

### Scope
- New CLI flag `--owner-bundle <path-to-properties_export.csv>`. Mutually compatible with existing `--bundle` (one is for lease export, the other for properties export — both can be present for combined imports).
- New module-level functions in `transform.py`:
  - `load_owner_bundle(properties_export_path) -> dict` returning lookup dicts:
    ```python
    {
        "owners_by_legacy_owner_id": {legacy_owner_id: {"owner_code", "owner_name"}},
        "properties_by_legacy_property_id": {legacy_property_id: {"property_code", "owner_code"}},
        "all_properties": [...],
    }
    ```
  - `resolve_owner_disbursement(legacy_row, owner_bundle, column_config) -> (output_row, reason)` — populates `owner_code` (replacing legacy field) and `property_id` (= property_code).
  - `resolve_expense_legacy_ids(legacy_row, owner_bundle, column_config)` — same for expenses.
- Hook into `run_transform`: when `--owner-bundle` provided AND import_type is owner_disbursements or expenses, call the resolver before passing to validation.
- Update `_VALIDATORS_BY_TYPE` if needed (likely no change — validators already check the resolved fields).

### Files
| File | Action |
|---|---|
| `scripts/legacy-migrate/transform.py` | MODIFY |
| `scripts/legacy-migrate/test_transform.py` | MODIFY/NEW |

### Tests
- `TestLoadOwnerBundle_*` — header parsing, missing columns, empty rows.
- `TestResolveOwnerDisbursement_*` — known legacy_owner_id → resolved owner_code; unknown → unresolved with reason; unknown legacy_property_id → unresolved with reason.
- `TestEndToEnd_OwnerDisbursementsWithBundle` — Butler-shape fixture (15 rows, ~5 owners) → 100% resolved or correctly bucketed into unresolved.

### Acceptance
- All transform tests pass (`python3 test_transform.py`).
- Smoke test against Butler's actual `Paiement_Proprietaire_17-01-01_26-05-06.csv` + a synthetic enriched-export → expected ~115 owners auto-resolved, ~2,400 disbursement rows ready to import (excluding the corrupted free-text rows).

---

## Phase 5 — GAS port

### Scope
- Mirror Phase 4 in `scripts/Migration_Tool_Transform.gs`.
- New sheet convention: `_PropertiesBundle` (parallel to existing `_Bundle` for leases).
- New JS functions: `mttLoadOwnerBundleFromRows`, `mttResolveOwnerDisbursement`, `mttResolveExpenseLegacyIds`.
- Modal dialog updates: owner_disbursements and expenses dialogs now accept an optional `_PropertiesBundle` sheet name.
- Smoke test via Node harness against Butler data (mirrors the Phase 4 verification).

### Files
| File | Action |
|---|---|
| `scripts/Migration_Tool_Transform.gs` | MODIFY |

### Acceptance
- Node syntax check passes.
- Node harness reproduces Phase 4's resolved/rejected/unresolved counts byte-for-byte.

---

## Phase 6 — Final verification + docs

### Scope
- `make test-unit && make test-integration` — all green.
- Manual smoke against dev: trigger the new property export, paste the CSV into a sheet, run the GAS owner_disbursement transform, confirm output sheets populated correctly.
- Update `scripts/legacy-migrate/README.md` (or create one) describing:
  - When to use `--bundle` (lease export, for renter_payments)
  - When to use `--owner-bundle` (properties export, for owner_disbursements + owner-bearer expenses)
  - The owner_code soft-transition story
- Update `Migration_Tool_Transform.gs` header comment with the new sheet convention.
- Open follow-up tickets: renter-bundle for renter-bearer expenses (Phase 3 deferred this).

---

## 4. Out of scope (explicit)

- **Renter-bearer expenses** — uses the same lease bundle but Phase 3 only addresses owner-bearer for now. Tracked as a follow-up if a customer hits it.
- **Bulk renter export endpoint** — would parallel the property export change. Defer until renter-bearer expenses are needed.
- **Removal of `owner_email` validator path** — soft transition keeps it indefinitely. Hard cutover decision is a separate proposal.
- **Unit-level disbursements** — current Butler data is owner-only (`idpro`, no unit ref). Add `legacy_unit_id` to the property export only when a customer asks.

---

## 5. Risks

| Risk | Likelihood | Mitigation |
|---|---|---|
| Adding columns to property export breaks a downstream consumer that parses by position | Low | Position new columns at the end; old consumers reading first 18 columns unaffected |
| Backend `FindByCode` returns multiple owners in a tenant (data-quality issue) | Low | Owner codes are unique-per-tenant by schema; if duplicates exist that's a separate data fix |
| Soft transition makes the validator more permissive — could let bad uploads through | Low | Validator still requires ONE of the two; logs deprecation; no degradation for code-based uploads |
| Python ↔ GAS drift between phases | Medium | Phase 5 deliberately runs the same Butler smoke test as Phase 4; counts must match byte-for-byte |
| Customer's properties_export contains `legacy_owner_id` from MULTIPLE legacy systems with collisions | Medium | First-match-wins in the bundle (matches the Python lease bundle behaviour); document the precedence rule in README |
