# Legacy Migration — Holistic Implementation Plan

**Status**: Awaiting approval
**Date created**: 2026-05-06
**Source specs**: [`docs/proposals/agency/bulk-import/legacy-migration/`](../../../../proposals/agency/bulk-import/legacy-migration/)
**Live progress**: [`PROGRESS_TRACKER.md`](./PROGRESS_TRACKER.md)
**API guidelines**: [`CLAUDE-API-GUIDELINES.md`](../../../../CLAUDE-API-GUIDELINES.md)

---

## 1. Scope

This plan covers the complete legacy migration pipeline — from data transformation to import, verification, and ledger posting. Five workstreams:

| # | Workstream | Priority | Status |
|:-:|-----------|:--------:|--------|
| A | Renter payment lease resolution (fix broken `renter_code` path) | P0 | Broken — blocks all renter_code imports |
| B | Owner disbursement validation & property code support | P1 | Mostly working — needs validation hardening |
| C | Expense import bearer resolution hardening | P1 | Working — needs verification |
| D | Data transformation script (generic ETL) | P2 | Does not exist |
| E | Sample data, documentation, verification tools | P2 | Partial — samples use broken renter_code path |

---

## 2. Current State Assessment

### Renter Payments Processor

| Feature | Status |
|---------|--------|
| `lease_id` resolution (UUID + lease number) | Working |
| `renter_code` resolution | **Broken** — returns "not yet implemented" |
| `property_id/code` for disambiguation | Not wired |
| `unit_id/number` for multi-unit disambiguation | Not supported |
| `opening_balance` handling | Working (added this session) |
| Duplicate detection | Working (added this session) |
| Validation rules | Working (added this session) |
| ZIP attachment linking | Working |

### Owner Disbursements Processor

| Feature | Status |
|---------|--------|
| `property_id` resolution (UUID + property code) | Working — wired in bootstrap |
| `owner_email` resolution (email + owner code) | Working — wired in bootstrap |
| `opening_balance` handling | Working (added this session) |
| Duplicate detection | Working (added this session) |
| Commission calculation | Working |
| ZIP attachment linking | Working |

### Expense Processor

| Feature | Status |
|---------|--------|
| `bearer_type=owner` + `bearer_identifier` | Working — owner email/code lookup |
| `property_reference` resolution | Working — property code lookup |
| Vendor auto-creation | Working |
| Status advancement (draft → approved → paid) | Working |
| ZIP attachment linking | Working |

### Ledger Posting

| Feature | Status |
|---------|--------|
| `post-ledger` endpoint for payments | Working (fixed this session to include expenses) |
| Reconciliation validation | Working (added this session) |

### Data Transformation

| Feature | Status |
|---------|--------|
| Mapping config schema | Documented (spec only) |
| Transform script | **Does not exist** |
| Opening balance auto-calculation | **Does not exist** |
| Validation report | **Does not exist** |

---

## 3. Phase Breakdown

### Phase 1: Shared Repository Methods [P0, 1.5h]

New query methods needed by the renter payment resolver.

| Task | File | Action |
|------|------|--------|
| 1.1 `FindActiveByRenterID` on LeaseRepository | `rental/domain/repositories.go` + `rental/infrastructure/repositories/lease_repository.go` | Returns active leases for a renter (status='active', deleted_at IS NULL) |
| 1.2 `FindByPropertyAndUnitNumber` on UnitRepository | `property/domain/repositories.go` + `property/infrastructure/repositories/unit_repository.go` | Finds unit by property + unit_number |
| 1.3 Unit tests for both methods | Test files | Happy path + not-found |
| 1.4 Add stubs to all mocks that implement these interfaces | Mock files across modules | Prevent compile errors |

### Phase 2: Renter Payment Lease Resolution [P0, 2.5h]

Full resolution chain replacing the broken `renter_code` TODO.

| Task | File | Action |
|------|------|--------|
| 2.1 Add dependencies to processor struct | `renter_payment_import_processor.go` | Add `renterRepo`, `propertyRepo`, `unitRepo` fields |
| 2.2 Update constructor | Same file + `import.go` bootstrap | Accept new repos, pass from bootstrap |
| 2.3 Implement `resolveLease` with full chain | Same file | lease_id → renter_code+property+unit → renter_code+property → renter_code |
| 2.4 Add `resolvePropertyID` helper | Same file | UUID-first, fallback to property code |
| 2.5 Add `resolveUnitID` helper | Same file | UUID-first, fallback to unit number within property |
| 2.6 Add `unit_id` to template and validation | Same file, `GetTemplate()` + `ValidateRecord()` | New optional field |
| 2.7 Fix `postToLedger` TODO | Same file, line 921 | Wire owner account lookup via property ownership |
| 2.8 Unit tests (6+) | `renter_payment_import_processor_test.go` | Resolution by lease_id, renter+property+unit, renter+property, renter alone, ambiguity errors |

### Phase 3: Owner Disbursement Hardening [P1, 1h]

The processor mostly works. Add validation and property code confirmation.

| Task | File | Action |
|------|------|--------|
| 3.1 Verify property code resolution works end-to-end | Integration test | Import with property codes, confirm records linked |
| 3.2 Add owner-property ownership validation | `owner_disbursement_import_processor.go` | Verify the owner actually owns the property (warning if not) |
| 3.3 Add commission auto-calculation when only `commission_rate` provided | Same file | If `commission_amount` empty but `commission_rate` provided, compute it |
| 3.4 Unit tests | `owner_disbursement_import_processor_test.go` | Test ownership validation, commission calc |

### Phase 4: Expense Import Verification [P1, 30min]

The processor is functional. Verify edge cases and add missing tests.

| Task | File | Action |
|------|------|--------|
| 4.1 Verify property_reference accepts property codes | Test | Import with property codes |
| 4.2 Verify vendor auto-creation | Test | Import with unknown vendor → confirm created |
| 4.3 Verify bearer_identifier accepts owner codes (not just email) | Test | Import with owner code |

### Phase 5: Data Transformation Script [P2, 4h]

Generic Python ETL script driven by per-customer JSON mapping config.

| Task | File | Action |
|------|------|--------|
| 5.1 Create script skeleton | `scripts/legacy-migrate/transform.py` | CLI: `--config`, `--input`, `--output-dir`, `--type` |
| 5.2 Implement column mapping | Same file | Read legacy CSV, map columns per config |
| 5.3 Implement entity lookup mapping | Same file | Resolve legacy IDs → MAAGI codes using `entity_map` |
| 5.4 Implement value mapping | Same file | Translate legacy enums via `value_maps` |
| 5.5 Implement date format conversion | Same file | Parse per `date_format`, output YYYY-MM-DD |
| 5.6 Implement opening balance calculation | Same file | Group by renter/owner, sum before cutoff |
| 5.7 Implement ZIP packaging | Same file | Combine output CSV + attachment folder → ZIP |
| 5.8 Generate validation report | Same file | Counts, warnings, balance summary |
| 5.9 Create mapping template JSON | `scripts/legacy-migrate/mapping-template.json` | Starter config for new customers |
| 5.10 Tests (pytest) | `scripts/legacy-migrate/test_transform.py` | Column mapping, entity resolution, date parsing, balance calc |

### Phase 6: Sample Data & Documentation [P2, 1.5h]

Fix existing samples and add multi-unit examples.

| Task | File | Action |
|------|------|--------|
| 6.1 Regenerate `renter-payments-5renters.zip` | `test/fixtures/sample-imports/` | Add `lease_id` column (using lease numbers), keep `renter_code` for readability |
| 6.2 Create `renter-payments-multiunit.zip` | Same folder | Example with 1 renter, 2 leases on same building (apt + parking) |
| 6.3 Verify `owner-disbursements-5owners.zip` works | Test | Import against dev, confirm records |
| 6.4 Verify `expenses-5owners.zip` works | Test | Import against dev, confirm records |
| 6.5 Update README | Same folder | Document all samples, resolution patterns, multi-unit |
| 6.6 Create migration checklist template | `docs/proposals/agency/bulk-import/legacy-migration/migration-checklist-template.md` | Per-customer checklist for migration projects |

### Phase 7: API Spec & Frontend Updates [P2, 1h]

| Task | File | Action |
|------|------|--------|
| 7.1 Add `unit_id` to import template spec | `docs/api/components/schemas/imports.yaml` | New field |
| 7.2 Update renter_payments template description | `docs/api/paths/imports.yaml` | Document resolution chain |
| 7.3 Update import wizard help text (frontend) | `BulkImportWizard.vue` or template download | Note about lease_id vs renter_code |
| 7.4 i18n for any new UI strings | `en/import.json`, `fr/import.json` | EN + FR |

---

## 4. Dependency Graph

```
Phase 1 (repo methods)
    │
    ▼
Phase 2 (renter payment resolution) ──→ Phase 6 (samples)
    │                                        │
    ▼                                        ▼
Phase 3 (owner disbursement)           Phase 7 (API spec + frontend)
    │
    ▼
Phase 4 (expense verification)

Phase 5 (transform script) ← independent, can start anytime
```

**Parallelizable groups:**
- Group A: Phases 1+2 (sequential — repo methods then resolution)
- Group B: Phases 3+4 (parallel — independent processor hardening)
- Group C: Phase 5 (independent — Python script)
- Group D: Phases 6+7 (after A completes — samples need working resolution)

**Critical path:** Phase 1 → Phase 2 (blocks all renter_code imports)

---

## 5. Estimated Effort

| Phase | Description | Effort | Priority |
|:-----:|-------------|:------:|:--------:|
| 1 | Shared repository methods | 1.5h | P0 |
| 2 | Renter payment lease resolution | 2.5h | P0 |
| 3 | Owner disbursement hardening | 1h | P1 |
| 4 | Expense import verification | 30min | P1 |
| 5 | Data transformation script | 4h | P2 |
| 6 | Sample data & documentation | 1.5h | P2 |
| 7 | API spec & frontend updates | 1h | P2 |
| **Total** | | **~12h** | |

---

## 6. Key Design Decisions

### Property code vs UUID

All `property_id` fields in CSV accept **both** property codes (`P-VILLA1`) and UUIDs. The resolver tries UUID parse first, falls back to property code lookup via `FindByPropertyCode`. Same for `unit_id` (UUID first, then unit number). This is already the pattern used by the owner disbursement processor.

### Lease resolution chain

```
lease_id (UUID or lease number)
  → renter_code + property_code + unit_number
    → renter_code + property_code
      → renter_code alone (1 active lease only)
```

Each level returns a clear error if ambiguous, guiding the user to provide more specific identifiers.

### Transform script language

Python (not Go) for the ETL script because:
- Agencies may need to customize it
- Python is the standard for data transformation work
- No compilation needed — runs anywhere
- Libraries: `csv`, `json`, `zipfile` (all stdlib)
- Separate from the main Go codebase

### Opening balance calculation

The transform script calculates opening balances automatically from the full legacy data:
- Group by renter/owner
- Sum all records before cutoff → `opening_balance = total_due - total_paid`
- Only output records on/after cutoff
- Set `opening_balance` on the first output row per entity

---

## 7. Risk Mitigation

| Risk | Mitigation |
|------|-----------|
| Renter with 10+ active leases | Resolution chain handles any number; error message lists count |
| Legacy data has no lease/property identifiers | Transform script's entity_map handles manual mapping |
| Property code collisions across tenants | All lookups are tenant-scoped |
| Unit number not unique across properties | `FindByPropertyAndUnitNumber` scopes by property |
| Transform script misses edge cases | Validation report highlights skipped/warning rows before import |
| Large CSV (10k+ rows) performance | Existing async import processing handles this |
