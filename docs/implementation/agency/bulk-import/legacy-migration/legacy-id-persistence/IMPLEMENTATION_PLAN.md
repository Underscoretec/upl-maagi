# Legacy ID Persistence + Payment Pre-Processor — Implementation Plan

**Reference Proposal:** [`docs/proposals/agency/bulk-import/legacy-migration/legacy-id-persistence-and-payment-resolver.md`](../../../../../proposals/agency/bulk-import/legacy-migration/legacy-id-persistence-and-payment-resolver.md)
**Companion Lease Export:** [`docs/proposals/agency/leases/lease-export-proposal.md`](../../../../../proposals/agency/leases/lease-export-proposal.md)
**Companion Doc:** [`PROGRESS.md`](./PROGRESS.md) — live status tracker; updated after each phase.
**Parent plan (other migration workstreams):** [`../PLAN.md`](../PLAN.md)
**API guidelines:** [`CLAUDE-API-GUIDELINES.md`](../../../../../../CLAUDE-API-GUIDELINES.md)
**Created:** 2026-05-10
**Status:** AWAITING APPROVAL

---

## Revision History

| Date | Change |
|------|--------|
| 2026-05-10 | Initial plan covering 4 phases (Persistence → Lease export bundle → Pre-processor transform → File-format pre-flight). Mirrors the proposal's resolved Decisions §1-§10 verbatim. |

---

## Goals

Deliver the legacy-ID persistence + payment-resolver slice as specified in the proposal, in a way that supports BOTH legacy systems with `legacy_lease_id`/`legacy_lease_number` AND systems (like Butler's) that only track payment-calls against properties.

- **Phase A — Backend persistence**: extend `LegacyComboImportProcessor` to write `legacy_*_id` into every entity it creates. New JSONB columns on renters + units (owners already covered). One Goose migration. Re-runnable for tenants whose data was loaded before this lands.
- **Phase B — Lease export bundle**: extend `GET /api/v1/rental/leases/export` per `lease-export-proposal.md` — adds `include_owner`, `include_legacy_ids`, `active_only` query params; LEFT JOIN `owner.owners`; emits the six `legacy_*_id` columns from JSONB. Permission-gated on `tenant.bulk_import`.
- **Phase C — Pre-processor (`scripts/legacy-migrate/transform.py`)**: load the single denormalised lease export into in-memory dicts; three resolver strategies in priority order (legacy_lease_id → legacy_lease_number → date triangulation); emit `unresolved-payments.csv` + `ambiguous-payments.csv`; bundle-staleness mtime check (warn >24h, hard-error >7d).
- **Phase D — File-format pre-flight**: `--skip-rows`, `--csv-dialect=excel-fr`, `--encoding latin-1` documented and validated against `Paiement_locataire_v4.csv`.

---

## Non-Goals (Explicitly Out of Scope)

- **Backfill of pre-existing tenant data.** Customer will re-run the legacy combo import once Phase A ships. No SQL-only backfill script.
- **DB-reaching pre-processor.** Earlier draft proposed `build_mapping.py` with read-only DB credentials — rejected in favour of the file-bundle approach.
- **UI-wrapped migration flow** (upload bundle → see preview → click Import). Pre-processor stays a local CLI under `scripts/legacy-migrate/`.
- **`legacy_*_id` columns surfaced anywhere in the regular UI list views.** Only the migration export emits them, gated on `tenant.bulk_import`.
- **Backend payment-import processor changes.** `RenterPaymentImportProcessor` continues to accept only canonical MAAGI columns (`lease_id` / `lease_number` / `renter_code`). All legacy mapping happens upstream in `transform.py`.
- **`.xlsx` bundle export.** CSV only.

---

## Phases

### Phase A — Backend persistence (`LegacyComboImportProcessor` + Goose migration)

**A.1 — Goose migration `2026MMDDHHMMSS_persist_legacy_ids.sql`** (`internal/infrastructure/database/migrations/`):

```sql
-- +goose Up
ALTER TABLE rental.renters
  ADD COLUMN IF NOT EXISTS metadata JSONB NOT NULL DEFAULT '{}';
CREATE INDEX IF NOT EXISTS idx_renters_legacy_id
  ON rental.renters ((metadata->>'legacy_renter_id'))
  WHERE metadata ? 'legacy_renter_id';

ALTER TABLE property.units
  ADD COLUMN IF NOT EXISTS import_metadata JSONB NOT NULL DEFAULT '{}';
CREATE INDEX IF NOT EXISTS idx_units_legacy_id
  ON property.units ((import_metadata->>'legacy_unit_id'))
  WHERE import_metadata ? 'legacy_unit_id';

CREATE INDEX IF NOT EXISTS idx_properties_legacy_id
  ON property.properties ((import_metadata->>'legacy_property_id'))
  WHERE import_metadata ? 'legacy_property_id';

CREATE INDEX IF NOT EXISTS idx_leases_legacy_id
  ON rental.leases ((metadata->>'legacy_lease_id'))
  WHERE metadata ? 'legacy_lease_id';

CREATE INDEX IF NOT EXISTS idx_leases_legacy_lease_number
  ON rental.leases ((metadata->>'legacy_lease_number'))
  WHERE metadata ? 'legacy_lease_number';

-- +goose Down
DROP INDEX IF EXISTS rental.idx_leases_legacy_lease_number;
DROP INDEX IF EXISTS rental.idx_leases_legacy_id;
DROP INDEX IF EXISTS property.idx_properties_legacy_id;
DROP INDEX IF EXISTS property.idx_units_legacy_id;
DROP INDEX IF EXISTS rental.idx_renters_legacy_id;
ALTER TABLE property.units DROP COLUMN IF EXISTS import_metadata;
ALTER TABLE rental.renters DROP COLUMN IF EXISTS metadata;
```

Memory `feedback_goose_migrations`: avoid `DO $$` blocks; ALTER TABLE on existing tables. `idx_leases_legacy_*` already partial — guards against bloating the index for non-legacy leases.

**A.2 — `LegacyComboImportProcessor` changes** (`internal/modules/import/infrastructure/processors/legacy_combo_import_processor.go`):

Accept four new optional CSV columns (template fields):
- `legacy_renter_id` — on renter rows
- `legacy_unit_id` — on unit rows
- `legacy_lease_id` — on lease rows
- `legacy_lease_number` — on lease rows (alternative to `legacy_lease_id`)

Existing column `legacy_owner_id` already persisted to `owner.owners.metadata` (verified 112/112 for Butler) — no change there. Existing column `legacy_property_id` not persisted today — add the write to `property.properties.import_metadata`.

Persistence pattern (same shape already used for owners):
```go
metadata := map[string]interface{}{
    "import_source": "legacy_combo_import",
    "legacy_renter_id": legacyRenterID,
}
// thread through CreateRenterRequest.Metadata or equivalent
```

For leases, persist whichever of `legacy_lease_id` / `legacy_lease_number` the row carries (or both).

**A.3 — Tests**:
- Unit test for the migration's `Up` against a live test DB (existing pattern in `internal/modules/*/infrastructure/repositories/*_repository_test.go`).
- Unit test for the processor's persistence — feed a CSV with all four new columns, assert `metadata` / `import_metadata` contains the expected keys after import.
- Update existing `legacy_combo_import_processor_test.go` golden fixtures.

**Acceptance**: migration applies cleanly on a fresh dev DB; combo import on a CSV containing the four new columns produces rows whose `metadata`/`import_metadata` JSONB contains `legacy_*_id` for every entity type.

---

### Phase B — Lease export bundle (`GET /api/v1/rental/leases/export`)

Per [`lease-export-proposal.md`](../../../../../proposals/agency/leases/lease-export-proposal.md). Three changes to the existing endpoint:

**B.1 — Three new query params**:
- `include_owner=true|false` (default `false`) — LEFT JOIN `owner.owners` via `properties.owner_id`; emit owner column family.
- `include_legacy_ids=true|false` (default `false`) — emit the six `legacy_*_id` columns. **Permission-gated on `tenant.bulk_import`** (return 403 with `presentation.SendErrorResponse` if missing per CLAUDE-API-GUIDELINES).
- `active_only=true|false` (default `false`) — shorthand for `status=active`. If both `status` and `active_only` are set, `status` wins.

**B.2 — SQL extension**: add the LEFT JOIN to `owner.owners` (only when `include_owner=true` to avoid the cost on the common case) and the six `metadata->>'legacy_*_id'` expressions.

**B.3 — Tests**:
- Existing endpoint tests pass unchanged (default params behave as before).
- New tests covering: `include_owner=true` shape, `include_legacy_ids=true` permission gating (403 without permission), `include_legacy_ids=true` shape with permission, `active_only=true` filter behaviour, mutually-exclusive `status`+`active_only`.

**Acceptance**: a single `GET /api/v1/rental/leases/export?include_owner=true&include_legacy_ids=true&active_only=true` (with `tenant.bulk_import`) returns one CSV containing every column the pre-processor needs.

---

### Phase C — Pre-processor (`scripts/legacy-migrate/transform.py`)

**C.1 — Bundle loading**:
- New CLI flag `--bundle <file.csv>` accepting the lease export CSV from Phase B.
- Load the bundle into five in-memory dicts (lease, renter, property, unit, owner) keyed on `legacy_*_id`.
- Bundle-staleness mtime check: warn `>24h`, hard-error `>7d`.

**C.2 — Three resolver strategies in priority order** (per Decisions §3 of the proposal):
1. Direct lookup by `legacy_lease_id` against the lease dict.
2. Direct lookup by `legacy_lease_number` against the lease dict.
3. Triangulation: `legacy_renter_id` → renter dict, `legacy_property_id` → property dict, then filter the lease dict for `(renter_id, property_id, start_date <= payment_date <= end_date)`. With `legacy_unit_id` (optional column on the legacy payment file per Decision §9), narrow further by unit.

Outcome buckets:
- **1 match** → emit row to `renter-payments.csv` with the resolved `lease_number`.
- **0 matches** → emit row + reason to `unresolved-payments.csv`.
- **≥2 matches** → emit row + candidate `lease_number`s to `ambiguous-payments.csv` for manual review.

**C.3 — Tests** (`scripts/legacy-migrate/test_transform.py`):
- Fixture for each of the three resolver strategies (single-match success).
- Fixture for the unresolved bucket (renter not found, property not found, no active lease on date).
- Fixture for the ambiguous bucket (multi-lease overlapping renter+property pair with no `legacy_unit_id`).
- Fixture for the disambiguator path (with `legacy_unit_id` collapsing the ambiguous case).
- Bundle-staleness contract: warn >24h, error >7d.
- Existing tests stay green.

**Acceptance**: running `transform.py --bundle <file.csv> --input Paiement_locataire_v4.csv` produces three output files; `renter-payments.csv` contains every row that resolved to exactly one MAAGI lease; the unresolved + ambiguous files contain the failure reason / candidates.

---

### Phase D — File-format pre-flight (`transform.py` CLI flags)

**D.1 — Flags**:
- `--skip-rows N` — skip leading blank lines (Butler's file has 2).
- `--csv-dialect excel-fr` — preset for francophone exports (semicolon delimiter tolerance, BOM tolerance).
- `--encoding latin-1` — already supported, just add an example to the documented runbook.

**D.2 — Documentation update** in `mapping-script-guide.md` covering:
- The new `--bundle` flag (Phase B)
- The three pre-flight flags (this phase)
- A worked example end-to-end against the Butler payment file

**Acceptance**: the Butler `Paiement_locataire_v4.csv` runs through `transform.py` with documented flags only — no manual pre-processing.

---

## Test strategy

- **Backend**: each Phase A change has a unit test (processor) + integration test (migration applies, end-to-end import populates the JSONB keys). Phase B has handler tests covering each query param + permission gate.
- **Pre-processor**: every resolver strategy has a Python unit test fixture; the staleness contract has its own; the three output buckets are asserted by reading the produced CSVs.
- **End-to-end smoke**: against Butler Homes' real data after Phase A re-runs the combo import, verify the pre-processor produces the expected resolved/unresolved/ambiguous splits.
- All reporting + import test packages stay green (`go test ./internal/modules/...`).

---

## Internationalisation

This slice does **not** add UI surfaces — the pre-processor is CLI-only and the lease export is an existing endpoint. Decision §10 explicitly keeps `legacy_*_id` columns out of regular UI list views.

If/when a future "Export leases for migration" button is added to the lease-list view, it must be in EN + FR per project convention.

---

## Rollout strategy

- Phases A and B can ship independently — A unblocks the persistence story, B unblocks the export story; both must be live before C is useful.
- Phase C (transform.py) ships locally — no production rollout needed.
- Phase D is documentation + CLI ergonomics — ships with C.
- No feature flag required: B's `include_legacy_ids` flag is permission-gated, A's processor changes are additive (existing imports without the new columns continue to work).

---

## Fan-out plan (post-approval)

Three independent agent slices once approval lands:

| Agent | Owns | Files |
|-------|------|-------|
| **backend-api-architect** | Phase A (migration + processor) + Phase B (lease export endpoint) | `internal/infrastructure/database/migrations/`, `internal/modules/import/infrastructure/processors/legacy_combo_import_processor.go`, `internal/modules/rental/api/handlers/lease_handler.go` (or wherever the export lives), tests |
| **general-purpose** | Phase C + D (Python pre-processor) | `scripts/legacy-migrate/transform.py`, `scripts/legacy-migrate/test_transform.py`, `docs/proposals/agency/bulk-import/legacy-migration/mapping-script-guide.md` |
| **(coordinator)** | Status reconciliation, PROGRESS.md updates, end-to-end Butler smoke test | `docs/implementation/agency/bulk-import/legacy-migration/legacy-id-persistence/PROGRESS.md` |

Backend agent runs first (A then B sequentially). Pre-processor agent can start in parallel using fixture bundles. End-to-end smoke + final PROGRESS.md update happens after both ship.
