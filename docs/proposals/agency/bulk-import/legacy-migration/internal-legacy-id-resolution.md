# Internal Legacy-ID Resolution — removing the export/bundle round-trip

## Revision History

| Version | Date | Change |
|---|---|---|
| 0.1 | 2026-10-30 | Initial design. Server-side resolution of `legacy_*` ids via entity `metadata`, removing the export (steps 4–5) + `--bundle` from the re-import for same-platform migrations. |
| 0.2 | 2026-10-30 | Open questions resolved (product review): duplicate legacy ids → **reject + report** (never silent-pick); resolve **all** `legacy_*` refs per importer; support `legacy_lease_number` as a fallback to `legacy_lease_id` (often empty for KCRA); in-app entities with no legacy metadata correctly miss (reported unresolved). |
| 0.3 | 2026-10-30 | **Implemented across all six importers.** `LegacyEntityResolver` foundation + partial-index migration; wired into expenses, renter_payments, invoices, renter_payment_invoice, renter_opening_balances, owner_disbursements. Shared `legacyLeaseResolution` helper for the three invoice-client importers. Owner disbursements resolve the owner **and** a deterministic representative property (owner-level, no property in source) via the new `RepresentativePropertyByLegacyOwnerID` map. `reimport.sh` now defaults to server-side resolution (no export); `--with-bundle` restores the legacy flow as a rollback. Dev KCRA transform+coverage validated (payments 298/307, invoices 304/307, disbursements 77/80 distinct keys; misses are source data gaps the bundle can't resolve either). Pending: a full live end-to-end re-import on Dev. |
| 0.4 | 2026-10-30 | Full live no-bundle E2E on Dev KCRA (all six importers). Resolution confirmed working; remaining exceptions are source-data gaps / duplicate legacy ids / blank amounts, all cleanly rejected. Fixed a pre-resolution validator regression (`hasLegacyLeaseRef`). Backlogged two out-of-scope issues found during the run: the expense-import vendor-tx visibility bug (blocks `--with-expenses`) and schedule-mode `rent_payments` retirement. |
| 0.5 | 2026-10-30 | Fixed the expense-import vendor-tx bug (expense writer/reader + vendor reader → InTenantTx, enlisting via savepoint in the import's ambient tx). Full no-bundle E2E now green INCLUDING expenses (555/555; vendors dedupe to 43). Remaining backlog: schedule-mode rent_payments retirement. |

## Problem

The legacy re-import (`scripts/legacy-migrate/reimport.sh`) currently needs a **round-trip through the API** to map a legacy system's ids onto the freshly-created MAAGI entities:

1. Import the combo file → creates renters / properties / units / leases (each stamped with its `legacy_*` id in `metadata`).
2. **Export** leases (`GET /leases/export?include_legacy_ids=true`) and properties → two "bundle" CSVs that pair each `legacy_*` id with its new MAAGI id.
3. `transform.py --bundle <lease-bundle>` rewrites every `legacy_renter_id` / `legacy_lease_id` / `legacy_property_id` / `legacy_owner_id` in the payments / invoices / disbursements / balances files into MAAGI ids **before** upload.

That export → transform → import dance is the only reason the export steps exist. It is brittle (a stale bundle silently mis-maps — see the bundle-staleness contract in the mapping guide §10), adds two manual steps, and couples the client-side transform to a live API round-trip.

## Key enabler — the legacy ids are already persisted

Every imported entity already stores its source id in `metadata` (JSONB):

| Entity | Legacy id location |
|---|---|
| lease | `rental.leases.metadata ->> 'legacy_lease_id'` (+ `'legacy_lease_number'`, `'legacy_unit_id'`) |
| renter | `rental.renters.metadata ->> 'legacy_renter_id'` |
| property | `property.properties.import_metadata ->> 'legacy_property_id'` |
| owner | `owner.owners.metadata ->> 'legacy_owner_id'` |

The export reads exactly these. So the mapping the bundle carries **already lives in the database** — there is no need to export it to a file and feed it back.

## Transform vs importer — who does what

- **The transform does NOT query the database and does NOT emit MAAGI ids.** Its only remaining job is
  **column mapping** (rename/reshape source columns → canonical) and passing the **legacy** ids through
  (`legacy_renter_id`, `legacy_lease_id`, `legacy_property_id`, `legacy_owner_id`, `legacy_lease_number`).
  The output file carries legacy ids only.
- **The importer resolves `legacy_* → MAAGI entity` server-side**, at import time, inside the import
  transaction (RLS-scoped to the tenant) — via a `metadata->>'legacy_*'` prefetch map. This is the single
  place that touches the DB.
- Contrast with today: the **export** queries the DB to build a *bundle CSV*, and the transform reads that
  *file* (never the live DB). The new design deletes the export + bundle and moves resolution into the
  importer. For a same-platform migration where the operator can already produce canonical column names,
  the client-side transform can be skipped entirely (or its column mapping moved to an uploaded config).

## Design — resolve `legacy_*` ids at import time

Let the payment / invoice / expense / disbursement / opening-balance importers accept **raw `legacy_*` ids** and resolve them to the MAAGI entity **server-side**, inside the import transaction, via a `metadata ->> 'legacy_*'` lookup scoped to the tenant (RLS).

### A shared resolver port

```
// LegacyEntityResolver maps a legacy source id (as it appears in the uploaded file) to the MAAGI entity id,
// for the current tenant. One method per entity kind the importers reference.
type LegacyEntityResolver interface {
    LeaseByLegacyID(ctx, tenantID, legacyLeaseID string)       (domain.ID, bool, error)
    LeaseByLegacyNumber(ctx, tenantID, legacyLeaseNumber string)(domain.ID, bool, error)
    RenterByLegacyID(ctx, tenantID, legacyRenterID string)     (domain.ID, bool, error)
    PropertyByLegacyID(ctx, tenantID, legacyPropertyID string) (domain.ID, bool, error)
    OwnerByLegacyID(ctx, tenantID, legacyOwnerID string)       (domain.ID, bool, error)
}
```

- Backed by per-entity queries (`SELECT id FROM rental.leases WHERE tenant_id = $1 AND metadata->>'legacy_lease_id' = $2`), batch-prefetched per import job (one query per entity kind returning a `map[legacyID]maagiID`) so the per-row cost is a map hit, not a query.
- Lives in the import module (consumes the rental/property/owner read ports or a thin SQL reader on the pilot pool).

### Per-importer change

Each importer that today consumes a pre-resolved MAAGI id gains a small front-step: *if the row carries a `legacy_*` id and no MAAGI id, resolve it; unresolved → the existing "entity not found" rejection path*. The MAAGI-id path stays, so pre-resolved files (the bundle path) keep working during the transition.

**Status — all six importers wired (rev 0.3):**

| Importer | Legacy refs resolved | Notes |
|---|---|---|
| `expenses` | `legacy_owner_id` → owner (bearer), `legacy_property_id` → property | legacy-first, warns + falls through to `bearer_identifier`/`property_reference` on miss (both optional for an expense) |
| `renter_payments` | lease via `legacy_lease_id` → `legacy_lease_number` → (`legacy_renter_id`,`legacy_unit_id`) triangulation | additive — only when `lease_id` blank; present-but-unresolved is a hard reject |
| `invoices` | lease (same precedence) | via shared `legacyLeaseResolution` → `ResolveInvoiceClient` |
| `renter_payment_invoice` | lease (same precedence) | via shared `legacyLeaseResolution` |
| `renter_opening_balances` | lease (same precedence) | generic processor forwards to the strategy's optional `setLegacyResolver`/`prefetchLegacy` hooks |
| `owner_disbursements` | `legacy_owner_id` → owner **and** a deterministic representative property | owner-level statement, no property in source; representative property mirrors the bundle's "first property" choice (`RepresentativePropertyByLegacyOwnerID`) to keep the per-(property,owner,date) idempotency key stable |

The lease precedence (`legacy_lease_id` → `legacy_lease_number` → renter+unit triangulation) lives in `LegacyEntityMaps.ResolveLease`. Duplicate legacy ids within a tenant+kind are dropped and reported (`Duplicates`), so a referencing row fails rather than silently resolving to one candidate.

### Indexing

Add expression indexes so the prefetch is fast on big tenants:

```
CREATE INDEX IF NOT EXISTS idx_leases_legacy_lease_id   ON rental.leases      ((metadata->>'legacy_lease_id'))      WHERE metadata ? 'legacy_lease_id';
CREATE INDEX IF NOT EXISTS idx_renters_legacy_renter_id ON rental.renters     ((metadata->>'legacy_renter_id'))     WHERE metadata ? 'legacy_renter_id';
CREATE INDEX IF NOT EXISTS idx_props_legacy_property_id  ON property.properties((import_metadata->>'legacy_property_id')) WHERE import_metadata ? 'legacy_property_id';
CREATE INDEX IF NOT EXISTS idx_owners_legacy_owner_id    ON owner.owners       ((metadata->>'legacy_owner_id'))      WHERE metadata ? 'legacy_owner_id';
```

(Partial indexes keep them tiny — only imported rows carry the key.)

## What this removes

- **Export steps 4–5** of `reimport.sh` (and the `/leases/export` + `/properties/export` dependency for the re-import path).
- The `--bundle` requirement and the **bundle-staleness** failure mode.
- The transform's **id-rewriting** responsibility. Its *only* remaining job is **column mapping** (renaming/reshaping source columns → canonical). For a same-platform migration where the operator can supply files already in the canonical column shape, the client-side transform can be skipped entirely; otherwise column mapping can move to an uploaded mapping config so the API does it.

## Backward compatibility & rollout

- Additive: importers try the MAAGI id first (today's behaviour), then fall back to legacy-id resolution. No existing flow breaks.
- Ship the resolver + indexes + per-importer front-step behind the normal import entity-types; validate on the KCRA dry-run set (resolution-rate report: rows resolved via legacy id vs rejected).
- **Done (rev 0.3):** `reimport.sh` now defaults to server-side resolution — the export steps 4/5 and `--bundle`/`--owner-bundle` are skipped unless `--with-bundle` is passed (the rollback). Both flows land the same MAAGI entities and the importer prefers an explicit id when present, so they remain compatible.
- **Done (rev 0.4):** full live no-bundle E2E run on Dev KCRA (combo → invoices → opening-balances → payments → premier → disbursements → reconcile). Server-side legacy-id resolution confirmed working for all six importers. Remaining exceptions are source-data gaps (unresolved renters/owners never imported), source duplicate legacy ids, and blank amounts — all cleanly rejected, never mis-attributed. Fixed a validator regression the run surfaced (all invoice-client rows rejected pre-resolution; see `hasLegacyLeaseRef`).

### Backlog (found during the E2E — out of scope for legacy-id resolution)

- **Expense import vendor-tx visibility bug — FIXED (rev 0.5).** The expense importer creates a vendor then inserts the expense referencing it, within one ProcessRecord under the import's single ambient job tx. The vendor WRITE used `InTenantTx` (enlists via SAVEPOINT — correct) but the expense WRITE + vendor/expense READS used `RunInTenantTx` (a separate tx) → the FK couldn't see the in-flight vendor → `expenses_vendor_id_fkey` (23503) on every vendor-bearing expense. Fix: switch the expense writer/reader + vendor reader to `InTenantTx`, which the helper's own doc blesses for exactly this ("the legacy import … must continue past a bad record while still letting each record's writes see each other"): it enlists via savepoint when an ambient tx exists (intra-tx visibility + per-row rollback isolation) and opens its own tx otherwise (API callers unaffected). Verified: expenses import 555/555, vendors dedupe to 43 distinct (the vendor-list read now reuses in-flight vendors instead of creating one per row). The broader `RunInTenantTx`-vs-`InTenantTx` audit across other financial repos is a separate hygiene task.
- **Schedule-mode `rental.rent_payments` retirement.** The invoice-first path writes no `rent_payments` (confirmed 0 rows after a full re-import). The legacy schedule-mode `renter_payments` processor still writes it (`renter_payment_import_core.go:644,903`). Retire that path so `rental.rent_payments` is fully unused.

- **Done (rev 0.5):** fixed the expense vendor-tx bug (above); full no-bundle E2E on Dev KCRA now green **including** expenses (combo 727/730, invoices 1697/1740, opening-balances 98/274-non-zero, payments 1709/1778, premier 17/29, disbursements 439/446, expenses 555/555). All remaining per-row exceptions are source-data gaps / duplicate legacy ids / blank amounts.
- **Remaining:** schedule-mode `rent_payments` retirement (backlog above).

## Resolved decisions

- **Ambiguity / collisions** — **Reject + report.** A legacy id must be unique within a tenant+kind. The prefetch asserts uniqueness; a duplicate legacy id is **rejected** (its rows fail with a clear "ambiguous legacy id" reason) and surfaced in the import report — never silently resolved to one of the candidates.
- **Cross-entity references** — **Resolve all of them.** Each importer resolves its full set of `legacy_*` references (e.g. an invoice → lease; a payment → renter + lease). The per-importer reference set is enumerated when that importer is wired.
- **Lease number vs lease id** — **Support both, prefer the id.** When a row carries `legacy_lease_id` it wins; otherwise fall back to `legacy_lease_number` (→ `leases.metadata->>'legacy_lease_number'`). Note: for KCRA these are often **empty**, so the resolver must tolerate a missing legacy-number column and rely on the id (or the renter+unit triangulation the bundle used).
- **Non-import-created entities** — **Correct to miss.** Entities created in-app (not via import) carry no `legacy_*` metadata, so resolution simply doesn't find them. A legacy file should never reference them, so a miss is the right outcome (reported as unresolved, not an error to paper over).

## Scope note

This is for **same-platform migration** (legacy → MAAGI) where the combo import runs first and stamps the legacy ids. It does not change the generic bulk-import (non-legacy) paths.
