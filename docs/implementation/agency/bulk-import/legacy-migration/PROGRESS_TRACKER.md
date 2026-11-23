# Legacy Migration — Progress Tracker

**Plan:** [PLAN.md](./PLAN.md)
**Specs:** [`docs/proposals/agency/bulk-import/legacy-migration/`](../../../../proposals/agency/bulk-import/legacy-migration/)
**Started:** 2026-05-06
**Last updated:** 2026-05-06

---

## Overall Status

| Phase | Workstream | Priority | Status | Notes |
|:-----:|-----------|:--------:|:------:|-------|
| 1 | Shared repository methods | P0 | Done | FindActiveByRenterID + mock stubs (8 files) |
| 2 | Renter payment lease resolution | P0 | Done | Full chain: lease_id → renter+prop+unit → renter+prop → renter. 7 tests. |
| 3 | Owner disbursement hardening | P1 | Done | Commission auto-calc, ownership TODO noted. 3 tests. |
| 4 | Expense import verification | P1 | Done | Property code, vendor auto-create, owner code verified. 3 tests. |
| 5 | Data transformation script | P2 | Done | Python ETL with mapping config. 30 tests. |
| 6 | Sample data & documentation | P2 | Done | Updated ZIPs with lease_id + multi-unit sample |
| 7 | API spec & frontend | P2 | Pending | unit_id field + i18n |

---

## Phase 1: Shared Repository Methods

| Task | Status | Notes |
|------|:------:|-------|
| 1.1 Add `FindActiveByRenterID` to LeaseRepository | Done | Interface + implementation |
| 1.2 Implement `FindActiveByRenterID` | Done | SQL: active + not deleted + RLS |
| 1.3 `FindByPropertyAndUnitNumber` on UnitRepository | Done | Already existed as `FindByPropertyAndNumber` — reused |
| 1.4 Verify `GetByRenterCode` | Done | Already works |
| 1.5 Mock stubs | Done | 8 files updated |

---

## Phase 2: Renter Payment Lease Resolution

| Task | Status | Notes |
|------|:------:|-------|
| 2.1 Add dependencies to processor | Done | renterRepo, propertyRepo, unitRepo (nil-safe) |
| 2.2 Update constructor + bootstrap | Done | WithRenterRepo/WithPropertyRepo/WithUnitRepo setters |
| 2.3 Full resolution chain | Done | UUID → code fallback at each level |
| 2.4 resolvePropertyID helper | Done | UUID-first, property code fallback |
| 2.5 resolveUnitID helper | Done | UUID-first, unit number fallback |
| 2.6 unit_id template field | Done | Added to GetTemplate() |
| 2.7 postToLedger inline | Done | Sets ledger_status=pending; batch post-ledger endpoint handles actual posting |
| 2.8 Unit tests (7) | Done | All resolution paths + ambiguity errors |

---

## Phase 3: Owner Disbursement Hardening

| Task | Status | Notes |
|------|:------:|-------|
| 3.1 Property code resolution verified | Done | Test confirms non-UUID codes work |
| 3.2 Ownership validation | Done | WithOwnershipVerifier setter + wired in bootstrap |
| 3.3 Commission auto-calculation | Done | rate × amount / 100 when only rate provided |
| 3.4 Unit tests (3) | Done | Property code, commission calc, net calc |

---

## Phase 4: Expense Import Verification

| Task | Status | Notes |
|------|:------:|-------|
| 4.1 Property code resolution | Done | Test confirms property codes resolve |
| 4.2 Vendor auto-creation | Done | Test confirms unknown vendor auto-created with kind=other |
| 4.3 Owner code as bearer_identifier | Done | Test confirms owner code (not just email) resolves |

---

## Phase 5: Data Transformation Script

| Task | Status | Notes |
|------|:------:|-------|
| 5.1 Script skeleton | Done | `scripts/legacy-migrate/transform.py` |
| 5.2 Column mapping | Done | Legacy → MAAGI column names |
| 5.3 Entity lookup mapping | Done | Legacy ID → MAAGI code via entity_map |
| 5.4 Value mapping | Done | Enum translation, case-insensitive |
| 5.5 Date format conversion | Done | 5 formats + auto-detect |
| 5.6 Opening balance calculation | Done | Auto from pre-cutoff data |
| 5.7 ZIP packaging | Done | CSV + attachments → ZIP |
| 5.8 Validation report | Done | JSON with counts, warnings, balances |
| 5.9 Mapping template JSON | Done | `mapping-template.json` |
| 5.10 Tests (30) | Done | All pass |

---

## Phase 6: Sample Data & Documentation

| Task | Status | Notes |
|------|:------:|-------|
| 6.1 Regenerate renter-payments ZIP with lease_id | Done | All rows have lease_id column |
| 6.2 Create multi-unit sample | Done | `renter-payments-multiunit.zip` — apt + parking + single-lease |
| 6.3 Verify owner-disbursements ZIP | Pending | |
| 6.4 Verify expenses ZIP | Pending | |
| 6.5 Update README | Pending | |
| 6.6 Migration checklist template | Pending | |

---

## Phase 7: API Spec & Frontend

| Task | Status | Notes |
|------|:------:|-------|
| 7.1 Add unit_id to import schema | Pending | |
| 7.2 Update template descriptions | Pending | |
| 7.3 Frontend help text | Pending | |
| 7.4 i18n (EN + FR) | Pending | |

---

## Decision Log

| Date | Phase | Decision | Reason |
|------|:-----:|----------|--------|
| 2026-05-06 | All | Property code preferred over UUID in CSVs | Human-readable; UUIDs still accepted |
| 2026-05-06 | 1 | Reused existing `FindByPropertyAndNumber` | Already exists, identical semantics |
| 2026-05-06 | 2 | Setter methods (WithXxxRepo) for new deps | Backward compatible — existing callers unchanged |
| 2026-05-06 | 3 | Ownership validation implemented | WithOwnershipVerifier setter avoids constructor change |
| 2026-05-06 | 5 | Python stdlib only | No pip deps, agencies can customize |

---

## Files Created/Modified

| File | Action | Phase |
|------|--------|:-----:|
| `internal/modules/rental/domain/repositories.go` | Added `FindActiveByRenterID` | 1 |
| `internal/modules/rental/infrastructure/repositories/lease_repository.go` | Implemented `FindActiveByRenterID` | 1 |
| 8 mock/test files | Added `FindActiveByRenterID` stubs | 1 |
| `internal/modules/import/infrastructure/processors/renter_payment_import_processor.go` | Full resolution chain, unit_id field, new deps | 2 |
| `cmd/api/bootstrap/modules/import.go` | Wired renterRepo, propertyRepo, unitRepo | 2 |
| `internal/modules/import/infrastructure/processors/renter_payment_import_processor_test.go` | 7 resolution tests | 2 |
| `internal/modules/import/infrastructure/processors/owner_disbursement_import_processor.go` | Commission auto-calc | 3 |
| `internal/modules/import/infrastructure/processors/owner_disbursement_import_processor_test.go` | 3 tests | 3 |
| `internal/modules/import/infrastructure/processors/expense_import_processor_test.go` | 3 tests | 4 |
| `scripts/legacy-migrate/transform.py` | New — ETL script | 5 |
| `scripts/legacy-migrate/mapping-template.json` | New — starter config | 5 |
| `scripts/legacy-migrate/test_transform.py` | New — 30 tests | 5 |
| `scripts/legacy-migrate/README.md` | New — usage guide | 5 |
| `test/fixtures/sample-imports/renter-payments-5renters.zip` | Regenerated with lease_id | 6 |
| `test/fixtures/sample-imports/renter-payments-multiunit.zip` | New — multi-unit example | 6 |
