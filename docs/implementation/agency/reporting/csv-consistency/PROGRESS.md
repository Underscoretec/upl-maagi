# CSV Export Consistency — Progress Tracker

**Plan:** [`IMPLEMENTATION_PLAN.md`](./IMPLEMENTATION_PLAN.md)
**Started:** 2026-05-09
**Completed:** 2026-05-09 (same day — single sitting)

---

## Status by phase

| Phase | Title | Status |
|-------|-------|--------|
| 1 | CSV spec + writer infrastructure | ✅ done |
| 2 | Tenant locale lookup | ✅ done |
| 3 | Wire spec writer into rollup result_writer | ✅ done |
| 4 | Wire spec writer into detail mode | ✅ done |
| 5 | Frontend Export CSV button delegates to backend | ✅ done |
| 6 | End-to-end verification + docs | ✅ done |

---

## Changelog

| Date | Phase | Notes |
|------|-------|-------|
| 2026-05-09 | — | Plan + tracker created. Tasks #6 – #11 queued. |
| 2026-05-09 | 1 | New `internal/modules/reporting/api/csv/` package: `spec.go` (per-(report_type, granularity) column specs — 6 specs), `i18n.go` (server-side EN+FR catalog mirroring frontend `reports.*` keys), `writer.go` (BOM + 3-line preamble + 2-row header + spec-driven row loop). 7 unit tests, all green. |
| 2026-05-09 | 2 | New `services/tenant_locale.go` with `GORMTenantLocaleResolver` reading `tenant.organizations.localization->>'primary_language'` inside an RLS-wrapped transaction. Falls back to `"en"` on any error. |
| 2026-05-09 | 3-4 | Replaced `writeRollupCSV` and `writeDetailCSV` with spec-driven `buildRollupCSV` + `buildDetailCSV`. Deleted `rollupCSVHeader` and per-type detail header arrays. Subtotal rows preserved via the `scope` column. `NewResultWriter` now takes a `TenantLocaleResolver`. Bootstrap (`reporting_routes.go`) wires `NewGORMTenantLocaleResolver(db)`. Updated integration test to match the new signature. All reporting tests green. |
| 2026-05-09 | 3-4 | Fixed pre-existing detail-mode aggregator bugs uncovered during E2E verification: (a) `renter_balances` detail panicked scanning NULL `period_start`/`period_end`/`due_date` into `string` — now uses `sql.NullString`; (b) `owner_disbursements` detail SQL referenced non-existent `oa.owner_account_id` column — dropped the bad join and scope by `oa.tenant_id` directly; (c) both owner and expense detail SQL referenced non-existent `o.code` and `o.display_name` columns — switched to `o.owner_code` and the `owner_type`-aware `CASE WHEN o.owner_type='individual' THEN first+last ELSE company_name`. Same fix applied to expense detail's `o`/`r` joins. Snapshot goldens regenerated. |
| 2026-05-09 | 5 | New `composables/useExportCsv.ts` shared helper: `submitCsvFromActiveJob(store, router, toast, t)`. All three result views (renter / owner / expense) drop their client-side CSV builders + `csvCell` helper and call the shared function. Clicking Export CSV now submits a `format=csv` job mirroring the active JSON job's params and navigates to the new job's detail page. New i18n keys: `reports.action.export_csv_submit_toast`, `export_csv_no_active_job`, `export_csv_failed` in EN + FR. Type-check clean. |
| 2026-05-09 | 5 | UX polish: when the CSV job completes inline (the typical case for roll-up sizes seen in dev), the helper now fetches the presigned URL and triggers `window.location.href` to start the download FROM the JSON view — no detail-page navigation required. Detail-page navigation kept as a fallback for the rare jobs that timeout the inline cutoff. New i18n key `reports.action.export_csv_downloading` in EN + FR. |
| 2026-05-09 | 6 | E2E smoke-tested all 6 (report_type × granularity) combinations against live Butler Homes data — all returned status=completed. Sample rollup outputs captured below. |

---

## Sample outputs (verified end-to-end against Butler Homes / fr locale)

### renter_balances rollup

```csv
﻿# report_type=renter_balances; granularity=rollup; currency=XOF; period=2026-01-01..2026-05-09
# generated_at=2026-05-09T21:52:48Z; tenant=; submitted_by=
# rows=839
renter_name,renter_code,lease_number,scope,year,due,paid,outstanding
Locataire,Code,N° bail,Portée,Année,Dû,Payé,Impayé
N'Douffou Kamelan Patrice,R-9GVM9,LSE-20260404-707ff85c,year,2026,1025000,0,1025000
N'Douffou Kamelan Patrice,R-9GVM9,LSE-20260404-707ff85c,lease_total,,1025000,0,1025000
N'Douffou Kamelan Patrice,R-9GVM9,,renter_total,,1025000,0,1025000
```

### owner_disbursements rollup

```csv
﻿# report_type=owner_disbursements; granularity=rollup; currency=XOF; period=2000-01-01..2026-12-31
# generated_at=2026-05-09T21:54:41Z; tenant=; submitted_by=
# rows=2; mode=all
owner_name,owner_code,properties,scope,year,disbursed,advances,ledger_debits
Propriétaire,Code,Biens,Portée,Année,Versé,Avances,Débits du grand livre
Koutouan Tchimou,P-NCMTW,5,year,2026,-100000,0,1
Koutouan Tchimou,P-NCMTW,5,owner_total,,-100000,,
```

### expenses_by_bearer rollup

```csv
﻿# report_type=expenses_by_bearer; granularity=rollup; currency=XOF; period=2000-01-01..2026-12-31
# generated_at=2026-05-09T21:54:41Z; tenant=; submitted_by=
# rows=2
bearer_name,bearer_type,category,scope,year,amount
Responsable,Type,Catégorie,Portée,Année,Montant
Koutouan Tchimou,Propriétaire,Réparation,year_category,2026,100000
Koutouan Tchimou,Propriétaire,,bearer_total,,100000
```

---

## Known follow-ups (out of scope for this delivery)

1. **Empty `tenant=` and `submitted_by=` in the preamble.** The current `Preamble` struct accepts these fields but the writer caller (`buildRollupCSV` / `buildDetailCSV`) doesn't populate them yet. Cosmetic — the CSV is fully usable. To populate, the rollup service needs to look up the tenant name and submitter email at write time. ~30 LoC.
2. **Per-user locale override.** Decision 4 was "tenant-level locale only". If a use case appears for individual users to download CSVs in a different language, add an optional `language` field to the submit body and prefer it over the tenant default when set.
3. **`.xlsx` export.** Out of scope. The `Spec.Columns[].Align` field is already in place to feed a future xlsx writer; the spec is xlsx-ready.
