# Legacy-ID Persistence + Payment-File Pre-Processor

**Date:** 2026-05-10
**Status:** Draft — for review
**Companion:** [Renter Payments Import](./renter-payments-import.md), [Mapping Script Guide](./mapping-script-guide.md)
**Source-of-truth files:** `scripts/legacy-migrate/transform.py`, `scripts/legacy-migrate/mapping-template.json`

## Revision History

| Date | Change |
|------|--------|
| 2026-05-10 | Initial draft. Captures the design cleanup that came out of inspecting `Paiement_locataire_v4.csv` (Butler Homes payment export) — backend import processors stay canonical, all legacy-ID mapping work moves into the pre-processor; persisted legacy IDs on MAAGI entities become the auto-generated source for the mapping JSON. Supports both `legacy_lease_id` and `legacy_lease_number` when the customer can supply them; falls back to `(legacy_renter_id, legacy_property_id, payment_date)` triangulation otherwise. |
| 2026-10-10 | **Legacy ids now flow through to the generated output + per-payment id.** The transform emits `legacy_renter_id`/`legacy_unit_id`/`legacy_owner_id` (and `legacy_payment_id`) on `renter_payments` + `renter_opening_balances`, so an operator can trace each output row back to the source system. The per-payment id (`idr` in the KCRA export) is the **payment identity**: it keys `transaction_reference` (idempotency) and distinguishes the multiple payments of one appel, while `numero_appel`/`id_appel` is the shared **invoice** id. Duplicate `idr`s (same payment listed twice, or one receipt split across a `/00xx` + `/99xx` appel) correctly dedupe to one cash receipt. |
| 2026-05-10 | Confirmed `id_bien` in the Butler payment export is **property-level**, not unit-level. Quantified the ambiguity profile from Butler's MAAGI data: 26 renter+property pairs hold 2+ leases on the same property; 23 of those 26 have **overlapping** date ranges, so date triangulation alone cannot disambiguate them. Added a "disambiguator" subsection with three resolution paths and made `iddem` a candidate disambiguator pending customer confirmation. |
| 2026-05-10 | Customer clarified that `iddem` is the **legacy_renter_id** (not a per-lease key as previously speculated). Removed `iddem`-as-lease-bridge from the disambiguation options. Side benefit: the Butler payment file already carries every legacy ID the resolver needs (`iddem` for renter, `id_bien` for property, `idpro` for owner) — no customer re-export required for the renter side. The 23 overlapping multi-lease pairs still need a unit-level disambiguator OR fall through to the manual review pass. |
| 2026-05-10 | Replaced the DB-reaching `build_mapping.py` design (Phase B) with a file-bundle approach: the agency exports their own MAAGI data (owners / renters / leases / properties / units CSVs, each carrying the persisted `legacy_*_id` columns) and hands that bundle to the pre-processor alongside the legacy payment file. No DB credentials for the migration tool; no VPN access for ops; the export bundle becomes a versionable audit artefact for the migration. Existing list-export endpoints get an opt-in `include_legacy_ids` flag that surfaces the metadata-stored legacy IDs as columns. |
| 2026-05-10 | Collapsed the five-file bundle (owners/properties/units/renters/leases) into the **single denormalised lease export** at `GET /api/v1/rental/leases/export?include_owner=true&include_legacy_ids=true&active_only=true`. The lease-grain output already carries every joined column the resolver needs — one file is simpler to download, archive, and version than five, and the agency sees a single "Export leases for migration" action in the UI. See [`lease-export-proposal.md`](../../leases/lease-export-proposal.md) for the column inventory and SQL. |
| 2026-05-10 | Resolved all four open questions and promoted them into Decisions §7-§10. Confirmed bundle-staleness contract (`>24h` warn / `>7d` hard-error), pre-processor stays a local CLI, customer will add an **optional** unit-level identifier to the payment export (acknowledging that some renter+property pairs legitimately span multiple units with no breakdown available — those rows still fall through to the manual review pass), and `include_legacy_ids` is permission-gated on `tenant.bulk_import` and shown only in the export (never in the regular UI list views). Added a small note about the condo-model implication on the unit identifier, since `unit_legacy_owner_id` (already in the combo import spec) implies the legacy system can address units individually when the agency tracks them at that grain. |

---

## Design intent

**MAAGI's import processors only accept the canonical MAAGI format.** They do not know about legacy IDs, do not do fuzzy matching, do not call back into legacy systems. A payment row submitted to `RenterPaymentImportProcessor` carries a `lease_id` (UUID) or a `lease_number` (`LSE-…`) — never a `legacy_lease_id`.

**All legacy-to-MAAGI mapping happens in a pre-processing step** under `scripts/legacy-migrate/`. The customer (or a MAAGI ops engineer) runs the pre-processor against the raw legacy export and gets back a clean MAAGI-format CSV ready for import. This separation keeps the backend processors small, testable, and free of customer-specific quirks.

The persisted legacy IDs on MAAGI entities (added by this proposal) exist for ONE purpose: to let the pre-processor auto-generate the mapping JSON, instead of asking the customer to hand-write it for hundreds of renters / properties / leases.

---

## Problem (from the Butler Homes export)

`/tmp/Paiement_locataire_v4.csv` (945 rows) carries:
- `id_appel`, `id_recouvrement` — legacy payment-call IDs (per-row)
- `id_bien` — legacy property/unit ID (granularity TBD — see open question 1)
- `idpro` — legacy owner ID
- `iddem` — legacy demand ID
- `nom_locataire` — renter NAME (no legacy_renter_id in this particular export, but the customer can re-export with one — see Decisions §1)
- `nomp` — owner name
- Payment fields: `date_appel`, `montant_du`, `montant_paye`, `mode_paiement`, etc.

Per the customer: future exports will include **legacy_renter_id**, and **may** include `legacy_lease_id` or `legacy_lease_number` when their legacy system tracks leases as first-class entities. We must support both cases.

Three structural gaps surface when trying to map this through today's pipeline:

1. **MAAGI-side legacy index is empty for most entity types.** Only owners persist their `legacy_owner_id` (112/112 in Butler Homes); properties (0/187), leases (0/603), renters and units have no link back to the legacy IDs. The pre-processor has no way to look up a MAAGI entity by legacy ID even when the legacy ID is in the CSV.
2. **The pre-processor expects a hand-written `mapping-template.json`.** Asking the customer to maintain a 600-row JSON mapping is impractical. With persisted legacy IDs, the mapping JSON can be auto-generated.
3. **No support for `legacy_lease_id` / `legacy_lease_number` lookup paths.** The transform script today only resolves at the `renter_code` level; it doesn't know how to find a lease via legacy keys.

---

## Goals

1. **Backend (one-shot)** — extend `LegacyComboImportProcessor` to persist legacy IDs onto every entity it creates. Re-run the legacy combo import for tenants who haven't gone live yet; no backfill script needed.
2. **Pre-processor (`scripts/legacy-migrate/`)** — add a "mapping builder" CLI that reads the persisted legacy IDs from MAAGI and emits a tenant-specific mapping JSON. Extend `transform.py` to resolve leases via `legacy_lease_id` / `legacy_lease_number` when present, and fall back to `(legacy_renter_id, legacy_property_id, date)` triangulation when not.
3. **Backend payment import** — unchanged. `RenterPaymentImportProcessor` continues to accept only canonical MAAGI columns (`lease_id`, `lease_number`, `renter_code`).

---

## Non-goals

- Backfill of already-imported tenant data (Butler Homes' existing 187 properties + 603 leases). Per customer: re-run the combo import once the persistence is in place.
- Fuzzy matching by name / address. Out of scope — adds risk without solving the actual problem.
- Direct DB lookups from the backend payment import processor. The processor stays canonical.
- A new legacy-aware payment endpoint. We do not add one.

---

## Proposal

### Phase A — Backend: persist legacy IDs during the combo import

**Schema additions** (one migration, idempotent):

```sql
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
```

(Owner already has `metadata` and is populated. The pattern is consistent across all five entity types after this migration.)

**`LegacyComboImportProcessor` changes** (`internal/modules/import/infrastructure/processors/legacy_combo_import_processor.go`):

- Accept four new optional columns on the combo CSV: `legacy_renter_id`, `legacy_unit_id`, `legacy_lease_id`, `legacy_lease_number` (the last two when the customer's legacy system tracks leases).
- On entity create, write `{import_source: "legacy_combo_import", legacy_<n>_id: "..."}` to the entity's `metadata` (renter, lease) or `import_metadata` (property, unit). Owner persistence is already in place — no change.
- For leases: persist whichever of `legacy_lease_id` / `legacy_lease_number` the row carries (or both).

**Done when:** a new combo import populates the metadata key for every created row, and the indexes above let the pre-processor look up MAAGI entities by legacy ID in O(log n).

### Phase B — Agency-exported denormalised lease bundle (one file, no DB access in the pre-processor)

The pre-processor never touches MAAGI's database. Instead, the agency runs **one** export — the existing lease export endpoint extended per [`lease-export-proposal.md`](../../leases/lease-export-proposal.md) — and hands the resulting CSV to the pre-processor alongside the legacy payment file.

```
GET /api/v1/rental/leases/export
    ?include_owner=true
    &include_legacy_ids=true
    &active_only=true
```

The lease-grain CSV is naturally denormalised — every row already carries the lease + renter + property + unit + owner. With `include_legacy_ids=true`, every entity's `legacy_*_id` lands in the same row. The pre-processor builds five lookup dicts in memory (one per entity type) by scanning the file once.

Sample headers when all flags are set:

```
lease_id, lease_number, status, start_date, end_date, monthly_rent, currency, ...
renter_id, renter_code, renter_name, renter_email, ...
property_id, property_code, property_name, ...
unit_id, unit_number,
owner_id, owner_code, owner_name, owner_email, ...
legacy_lease_id, legacy_lease_number, legacy_renter_id,
legacy_property_id, legacy_unit_id, legacy_owner_id
```

The agency feeds the file to the pre-processor:

```bash
python transform.py \
  --bundle ./butler-homes-leases-export-2026-05-10.csv \
  --input ./Paiement_locataire_v4.csv \
  --output-dir ./output/ \
  --type renter_payments
```

`transform.py` reads the bundle into in-memory lookup dicts (Python stdlib only — no SQL client) keyed on the legacy IDs and uses them to resolve every legacy ID encountered in the payment file.

**Why a single denormalised export beats the five-file alternative:**
- **One click for the agency.** A "Export leases for migration" button in the UI hits one endpoint with the right query string preset. No coordination across five separate export workflows.
- **Atomic snapshot.** All entities come from the same DB transaction (the JOIN in the lease export's SQL). With five separate exports, a new entity created mid-bundle could appear in one file but not another.
- **Smaller archive.** ~600 lease rows for Butler vs. 600 + 187 + ~600 + ~600 + 112 ≈ 2,100 rows across five files. Same data, less redundancy on the wire.
- **Same simplicity for the pre-processor.** `csv.DictReader` over one file → five dicts; not meaningfully different from the multi-file load.

**Why this beats the DB-reaching design:**
- **No credentials shipped with the migration tool.** No read-only role to provision, no VPN tunnel for ops, no environment-specific config files.
- **Self-service.** The agency runs the export themselves through their normal MAAGI session; MAAGI ops doesn't need to touch the migration.
- **Audit trail.** The exact bundle used for each migration run is a versionable artefact — drop it next to the legacy CSV in long-term storage and you can re-run the transform months later and get bit-for-bit the same output.
- **Data sovereignty.** The agency controls which subset of their data leaves their tenant.

**Tradeoff: stale bundles.** If the agency creates new MAAGI entities (e.g. a new lease) between exporting and running the transform, those entities won't be in the lookup dicts and will land in `unresolved-payments.csv`. Mitigation: re-export immediately before each transform run, and document this in the runbook.

**Done when:** the lease export endpoint accepts `include_owner=true&include_legacy_ids=true&active_only=true` per `lease-export-proposal.md`; `transform.py` accepts `--bundle <file.csv>` and resolves legacy IDs from the file without any DB access.

### Phase C — Pre-processor: lease resolver in `transform.py`

Three resolution strategies in priority order, all driven by the mapping JSON from Phase B (no DB calls during transform):

1. **By `legacy_lease_id`** — direct lookup against `entity_map.leases`. Most reliable. Used when the customer's legacy system tracks leases as first-class entities.
2. **By `legacy_lease_number`** — same direct lookup, different key. Used when the legacy system carries human-readable lease numbers but no UUID.
3. **By `(legacy_renter_id, legacy_property_id, payment_date)` triangulation** — for legacy systems (like Butler's) that track payment-calls but not leases as standalone entities, and where `id_bien` is **property-level** (confirmed for Butler — see Decisions §5). Algorithm:
   1. Resolve renter → MAAGI `renter_id` via `entity_map.renters[legacy_renter_id]`.
   2. Resolve property → MAAGI `property_id` via `entity_map.properties[legacy_property_id]`.
   3. Filter `entity_map.leases` to leases where `renter_id == X AND property_id == Y AND start_date <= payment_date <= end_date`.
   4. Outcome:
      - **1 match** → emit `lease_number` in the output row.
      - **0 matches** → emit row to `unresolved-payments.csv` with the failure reason (`renter not found`, `property not found`, `no active lease on date`).
      - **2+ matches** → emit row to `ambiguous-payments.csv` with all candidate lease_numbers; see "Disambiguating multi-lease overlaps" below.

#### Disambiguating multi-lease overlaps (property-level `id_bien`)

Empirical baseline from Butler Homes' MAAGI data:

| Metric | Count |
|---|---|
| Renter+property pairs with 2+ leases on the same property | 26 |
| Of those, with **time-overlapping** lease date ranges | **23** |
| Distinct renters affected | 26 (~4% of the renter base) |

23 / 26 means strict date-range filtering will leave most multi-lease pairs in the ambiguous bucket. Two resolution paths in priority order:

1. **Customer adds a unit-level identifier to the export.** Even a free-text `unit_label` or `id_unit` column is enough — the pre-processor maps it to a MAAGI `unit_id` via `entity_map.units` and the lease lookup becomes `(renter_id, property_id, unit_id, date)` which is deterministic. **Strongly preferred** when the legacy system stores it. For the Butler file specifically, the legacy system tracks payment-calls against properties only, so this would be a new column the customer would need to source.
2. **Manual review pass on `ambiguous-payments.csv`.** Acceptable fallback — the file ships with all candidate `lease_number` values per row, and an operator picks the right one. Bounded effort: at ~4% of renters and an avg ~30 payments per affected renter, that's ~700-800 rows for Butler, ~1-2 hours of manual work for the operator. Not free, but not blocking either.

(Earlier drafts speculated that `iddem` could serve as a per-lease key. Customer confirmed `iddem` is the **legacy_renter_id** — same identifier that maps to the MAAGI renter via `entity_map.renters`. It does not help disambiguate within a renter+property pair.)

**Output of `transform.py`** (unchanged shape, three files instead of two):

```
output/
├── renter-payments.csv          # canonical MAAGI format, ready to import
├── renter-payments-report.json  # validation summary + counts per outcome
├── unresolved-payments.csv      # rows that couldn't be mapped at all
└── ambiguous-payments.csv       # rows where multiple leases matched
```

The unresolved + ambiguous files include the original legacy row PLUS the failure reason and any partial matches, so an operator can hand-edit and re-run.

### Phase D — File-format pre-flight (Butler-specific quirks)

Add to `transform.py`:

- `--encoding latin-1` (already supported, just document for francophone exports).
- `--skip-rows N` to skip the leading blank lines (Butler's file has 2).
- `--csv-dialect` flag with sane defaults for excel-fr (semicolon delimiter, UTF-8 BOM tolerance).

These are CLI flags, not new code paths — documented in the `mapping-script-guide.md`.

---

## Decisions resolved with the customer

1. **Pre-processing model** — confirmed. Customer per-tenant only ever submits canonical MAAGI files; mapping work happens upstream in `scripts/legacy-migrate/`.
2. **No backfill** — confirmed. We re-run the legacy combo import for tenants whose data was loaded before Phase A lands. Live tenants would use the new path on next reload.
3. **Customer can provide `legacy_renter_id`** — confirmed. Adding it to the combo import CSV is a one-line change for the customer.
4. **`legacy_lease_id` / `legacy_lease_number` are optional** — confirmed. Some customers have them, some (like Butler) don't. Both code paths must be supported.
5. **`id_bien` granularity** — confirmed **property-level** for the Butler export. Unit information is not present in the payment file, so the resolver MUST fall back to date-range filtering for the (renter, property) tuple, AND will land 23 of 26 multi-lease pairs in the `ambiguous-payments.csv` bucket unless the customer adds a unit-level identifier to the export.
6. **`iddem` semantics** — confirmed by the customer to be the **legacy_renter_id**. The Butler payment file therefore already carries every legacy ID the resolver needs (`iddem` → renter, `id_bien` → property, `idpro` → owner) — no customer-side re-export required for the renter mapping. The pre-processor's column mapping config maps `iddem → legacy_renter_id` for Butler.
7. **Bundle staleness** — `transform.py` checks the bundle CSV's mtime against the current run time. **Warn** if older than 24h (operator can proceed if they're confident no entities were created in that window). **Hard-error** if older than 7d (force a re-export). One-line file-mtime comparison; no DB roundtrip required.
8. **Pre-processor location** — stays a local CLI under `scripts/legacy-migrate/` for the foreseeable future. A UI flow (upload legacy CSV + bundle → see preview → click Import) is acknowledged as a useful long-term direction but explicitly out of scope for this proposal.
9. **Unit-level identifier on the payment export** — **optional** column on the legacy payment export (e.g. `id_unit` or `unit_label`), per customer guidance. When present, the resolver collapses the multi-lease ambiguity to a single deterministic `(renter, property, unit)` lookup. When absent — explicitly accepted as a valid case for renters with multiple units and no breakdown in the legacy system — the row falls through to the same date-range filter and lands in `ambiguous-payments.csv` for manual review. Aligns with the existing combo-import spec which already supports the condo model via `unit_legacy_owner_id` (different scenario, same underlying granularity).
10. **Permission gating on legacy IDs** — `include_legacy_ids=true` on the lease export is gated on the `tenant.bulk_import` permission. The `legacy_*_id` columns are an internal data-migration artefact and are **not** surfaced anywhere in the regular UI list views — only the migration export emits them. Reduces blast radius if a property manager fat-fingers the export URL.

## Open questions

All four prior open questions resolved in Decisions §7-§10. No outstanding open questions at this time.

---

## Affected code

| File | Change | Phase |
|---|---|---|
| `internal/infrastructure/database/migrations/202605xxxxxx_persist_legacy_ids.sql` | NEW — adds `metadata`/`import_metadata` columns + indexes to renters, units, properties, leases. | A |
| `internal/modules/import/infrastructure/processors/legacy_combo_import_processor.go` | Accept four new columns; persist legacy IDs into entity metadata at create time. | A |
| `internal/modules/rental/api/handlers/lease_export_handler.go` | Per [`lease-export-proposal.md`](../../leases/lease-export-proposal.md): add `include_owner`, `include_legacy_ids`, and `active_only` query params; LEFT JOIN `owner.owners` via `properties.owner_id`; emit the six `legacy_*_id` columns from `metadata`/`import_metadata` JSONB. Permission-gate `include_legacy_ids` on `tenant.bulk_import`. | B |
| `scripts/legacy-migrate/transform.py` | Drop the DB-reaching design; accept `--bundle <file.csv>`; load the single denormalised lease export into five in-memory lookup dicts (lease, renter, property, unit, owner) keyed on `legacy_*_id`; add `legacy_lease_id` / `legacy_lease_number` lookup paths; add date-triangulation fallback; emit `unresolved-payments.csv` + `ambiguous-payments.csv`. | B + C |
| `scripts/legacy-migrate/transform.py` | Add `--skip-rows`, `--csv-dialect=excel-fr` flags. | D |
| `scripts/legacy-migrate/test_transform.py` | Add fixtures for each of the resolver strategies + the unresolved/ambiguous outcomes; add a fixture for a sample agency-export bundle. | B + C |
| `docs/proposals/agency/bulk-import/legacy-migration/mapping-script-guide.md` | Document the bundle-export workflow: which exports to run, in what order, and how to feed them to `transform.py`. | B + D |

## Effort estimate

- Phase A — 2-3 hours (one migration + four metadata writes in the processor + tests).
- Phase B — 2-3 hours (one lease-export endpoint extension per `lease-export-proposal.md`; transform.py reads the single CSV into in-memory dicts; CLI + unit tests). Down from the earlier 4-6 hour estimate because there's only one export to extend, not five.
- Phase C — 3-4 hours (resolver strategies + ambiguous/unresolved files + transform tests; lower than the DB version because all the data is already in memory from the bundle).
- Phase D — 1 hour (document the existing flags, add `--skip-rows`).

Total: **~1.5 days** of focused work; can ship A first, then B+C+D in a follow-up. The single-export bundle is meaningfully cheaper than both the DB-reaching design and the earlier five-file bundle.
