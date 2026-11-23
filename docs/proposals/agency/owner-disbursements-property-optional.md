# Owner Disbursements — Make `property_id` Optional

**Date:** 2026-05-27
**Status:** Proposal — awaiting confirmation
**Severity:** P2 — blocks legacy migrations where the source data carries owner-level
disbursement totals with no per-property breakdown (e.g. KCRA's `solde_a_reverser` columns).

## Revision History

| Date       | Change |
|------------|--------|
| 2026-05-27 | Initial proposal. Audit found the DB schema already permits NULL `property_id`; the constraint is purely a Go-domain field type + one validator line + ~6 placeholder workaround sites. Estimated ~0.5–0.75 day end-to-end. |

---

## Problem

Owner disbursements imported via the legacy-migrate transform script must currently
carry a `property_id`, even when the source data only knows the owner and the
disbursement total (a recurring pattern in legacy spreadsheets, including KCRA's).

Today's workaround in the codebase is **worse than honest**: when no property is
available, six call sites quietly write `tenantID` to `transaction.property_id` as a
placeholder. The most explicit example, with the comment intact:

```go
// internal/modules/financial/application/services/disbursement_service.go:401
PropertyID:      tenantID, // property_id is required; use tenantID as placeholder
```

This means production `financial.transactions` rows already contain meaningless
`property_id` values for owner payouts. The fix replaces those with honest `NULL`s.

## Why the constraint feels load-bearing but isn't

Audit of the full owner-disbursement write path:

| Layer | Current state | Constraint exists here? |
|---|---|---|
| DB — `financial.transactions.property_id` | `UUID,` (no `NOT NULL`) at `20250828120006_financial_tables.sql:136` | **No** |
| DB — `financial.payments.property_id` | Same, line 88 | No |
| DB — `financial.ledger_entries.property_id` | Same, `20260211000001_account_ledger_tables.sql:181` | No |
| Domain — `Transaction.PropertyID` | `sharedDomain.ID` (non-pointer) + `gorm:"not null"` tag | **Yes** — false constraint, DB doesn't enforce |
| Domain — `LedgerEntry.PropertyID` | Already `*sharedDomain.ID` (`ledger_entry.go:50`) | No |
| Ledger projector (`deriveOwnerPayout` etc.) | Guards on `if t.PropertyID != nil && !t.PropertyID.IsEmpty()` (`ledger_projector.go:1309`) | No |
| `LedgerService` request DTOs | All 5 already use `*sharedDomain.ID` | No |
| Owner statement assembler | Drives off `PropertyOwnership.PropertyID`, not `transaction.property_id` (`owner_statement_service.go:705-848`) | No |
| Disbursement import processor | Hard-rejects empty `property_id` at `owner_disbursement_import_processor.go:429`; dedup at line 802 uses `FindByPropertyOwnerDate` | **Yes** — needs relaxing + owner+date dedup fallback |
| `transform.py` | Writes `output["property_id"] = ...` unconditionally (line 381) | Yes — needs an "if present" branch |

So the substantive work is **only** in:
- The Go domain field type (one struct field)
- The import-processor validator (one branch)
- The dedup query (need a `FindByOwnerDate` variant when both rows lack property)
- The placeholder workaround sites (replace `tenantID` with `nil`)
- The transform script (skip output key when input is absent)

Everything downstream is already nullable-safe.

## Proposed change

### Phase 1 — Domain & write paths (Go)

1. `internal/modules/financial/domain/transaction.go`
   - `Transaction.PropertyID` → `*sharedDomain.ID`, drop `not null` tag, keep `index`.
   - Optional defensive update to the gorm tag on `PropertyTitle` (becomes optional too).
2. `internal/modules/financial/infrastructure/repositories/transaction_repository.go`
   - Add `FindByOwnerDate(ctx, ownerID, date, tenantID)` — used only when `property_id` is unknown on the imported row.
   - Existing `FindByPropertyOwnerDate` stays; processor picks the right one.
3. Six placeholder sites — swap `tenantID` to `nil`:
   - `disbursement_service.go:401`
   - `ledger_service.go:1009-1023, 1160`
   - `owner_account_service.go:441, 634, 760`

### Phase 2 — Import processor

`internal/modules/import/infrastructure/processors/owner_disbursement_import_processor.go`:
1. `ValidateRecord` — remove the `property_id is required` rejection.
2. `resolveProperty` — return `(nil, nil)` for empty input instead of error.
3. `verifyOwnership` — already skips when `propertyID == nil`; no change.
4. Dedup branch — when both legacy and existing row lack `property_id`, use `FindByOwnerDate` instead of `FindByPropertyOwnerDate`.

### Phase 3 — Legacy-migrate script

`scripts/legacy-migrate/transform.py`:
1. Line 381 — only emit `output["property_id"]` when the resolved entity actually carries one.
2. `mapping-template.json` — update the `_note` block on `owner_disbursements` to document that `property_ref` is optional when the source spreadsheet has no per-property breakdown.

### Phase 4 — Docs & tests

1. OpenAPI: `docs/api/components/schemas/financial.yaml` — `Transaction.property_id` → nullable, document the semantics.
2. CHANGELOG entry under `docs/api/CHANGELOG.md`.
3. Domain unit tests covering the nullable path.
4. Import-processor integration test: disbursement row without `property_id` succeeds; dedup catches re-import.
5. Owner-statement spot-check test: a disbursement with `property_id = NULL` shows up in the statement totals (it should — assembly is owner-scoped, not property-scoped).

## Effort estimate

| Slice | Hours | Confidence |
|---|---:|---|
| Domain: `Transaction.PropertyID` → `*sharedDomain.ID`, drop tag | 0.5 | High |
| Repository: nil-handling on write + `FindByOwnerDate` | 1.0 | High |
| Swap 6 `tenantID`-placeholder sites to `nil` | 0.5 | High |
| Import processor: validator + resolve + dedup fallback | 1.0 | Medium |
| `transform.py` + mapping-template note | 0.25 | High |
| Owner statement & dashboard read-only verification | 0.5 | Medium |
| Tests (domain + processor + 1 integration) | 1.5 | Medium |
| API spec + CHANGELOG + backlog | 0.25 | High |
| **Total** | **~5.5h** (~0.5–0.75 day) | |

## Risks & mitigations

- **Dedup ambiguity.** If a tenant has two disbursements for the same owner on the
  same date but for different properties (one with property data, one without), an
  owner+date-only dedup could merge them. *Mitigation:* keep property-aware dedup
  when `property_id` is present on either side; fall back to owner+date only when
  **both** sides are NULL.
- **"Unspecified property" buckets in owner reports.** Property-grouped income
  panels will surface a NULL bucket for legacy rows. *Mitigation:* surface as
  "Unspecified" with a localised label, document in CHANGELOG and the migration
  runbook.
- **gorm tag drift in production.** The current `gorm:"not null"` tag means
  AutoMigrate may have set NOT NULL in some environments. *Mitigation:* run
  `\d financial.transactions` against staging/prod before merge; if NOT NULL is
  set, ship a one-line migration that drops it.

## What this does **not** include

- Backfilling existing placeholder rows (where `property_id = tenant_id`) to NULL.
  Left as a follow-up backlog item — out of scope for the legacy-migrate unblock.
- Schema or domain changes to `Commission.PropertyID` (separate aggregate, not
  involved in owner disbursements).
- Any change to how owner statements **render** property-less disbursements (they
  already appear in totals because assembly is owner-scoped).

## Open question

The dedup fallback adds a small surface area. An alternative is to require the
transform script to **synthesize a deterministic property surrogate** (e.g. a
single "Owner Pool" property per tenant) and keep `property_id` truly required
end-to-end. This is uglier but avoids the dedup branch entirely. **Default
recommendation: nullable.** Synthesizing a fake property re-creates the same
honesty problem we're solving here.
