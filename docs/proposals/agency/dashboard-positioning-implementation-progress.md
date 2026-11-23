# Dashboard Positioning — Implementation Progress

Live status of executing the
[implementation plan](./dashboard-positioning-implementation-plan.md). Update after each unit/PR.
Branch: `feat/overview-cleanup` (Phase 0). Legend: ✅ done · 🟡 partial · ⏸️ deferred · ⬜ not started.

## Revision History

| Date | Change |
|------|--------|
| 2026-10-16 | **Phase 1 backend groundwork** — seeded the agency financial-visibility permission grants (migration `20261016174858` + YAML templates): `agency_financials:view` + finance control/collections/reconciliation/close/disbursement perms, per the review matrix. Unblocks the Insights (1b) + finance-nav (1e) gating; grants inert until consumed. |
| 2026-10-16 | **Phase 1 started** — Tax + Sales promoted to top-level service lines in the agency/property sidebar (`StableEnhancedNavigation`); deeper finance remap + owner-gated Insights scoped to dependent phases. |
| 2026-10-16 | Tracker created. Phase 0 started on `feat/overview-cleanup`: 0.3 (attention-band polish) ✅, 0.2 (retire old agency dashboard — agency-facing) ✅, 0.1 (ledger source_id) ⏸️ (IF-14 hazard), 0.4 (terminology) ⬜. |

## Phase 0 — Overview cleanup + finance correctness

| Unit | Status | Commit(s) | Notes |
|------|--------|-----------|-------|
| 0.1 Ledger `source_id` write-path fix | ⏸️ **deferred** | — (attempt reverted) | A blanket stamp in `LedgerProjector.newEntry` collides with the IF-14 unique index `uq_ledger_entries_tenant_source_idempotent` on any multi-leg category sharing an indexed `source_type` (invoice/payment_allocation/owner_rent_collection/agency_commission). Needs the orphan-remediation proposal's per-leg design + integration tests. See `BACKLOG.md §A "Ledger entries missing source_id"`. |
| 0.2 Retire old agency dashboard | ✅ **done (agency-facing)** | `7602c226d`, `0005b4bed` | `/agency` → redirect to `/agency/overview`; `/dashboard` → role dispatcher (keeps the name for ~30 guard fallbacks); `'/'` redirect no longer hops through `dashboard` (vendor→`vendor-messages`, default→`agency-overview`); deleted dead `SimpleDashboardView`/`DashboardViewAdaptive`; removed the duplicate **Dashboard** menu item from `StableEnhancedNavigation` (Overview + My Work remain). Specs green (OverviewView 13, NewFinalSidebar 14). |
| 0.3 Overview "Needs your attention" polish | ✅ **done** | `6530d6d99` | Full-colour pills → neutral chips with a tinted count badge; header bell softened; per-item icon dropped. Same links/data/testids. |
| 0.4 Terminology & bilingual guardrail | ⬜ not started | — | Fold "Collections/Payment Center" naming + the bilingual rule into the in-flight i18n sweep. |

## Phase 1 — Navigation IA + role gating

| Unit | Status | Commit(s) | Notes |
|------|--------|-----------|-------|
| 1a Tax + Sales as top-level service lines | ✅ **done** | `98a1d235a` | New top-level **Tax/Fiscalité** group (Tax Center moved out of Finance, same `property-tax-dashboard` route) + **Sales/Vente** placeholder ("Soon", disabled). i18n `groups.sales/tax` + `comingSoon` (en/fr). Live sidebar = `StableEnhancedNavigation` (agency + property-manager). Specs green (14). |
| 1-grants **Permission grants seeded** (backend groundwork) | ✅ **done** | `b75075a30` | Migration `20261016174858` seeds 7 permissions (`agency_financials:view`, `financial_control:view`, `collections:view`, `reconciliation:manage`, `financial_close:manage`, `disbursements:prepare`, `disbursements:approve`) + backfills existing tenants (verified: 1043 grants). YAML templates (professional + enterprise) updated. Matrix: leadership = all 7; accountant = operational subset; managers = view-only; owner/admin via `*:*`. Migration-runnable guard green. **Grants are inert until consumed by 1b/1e.** |
| 1b Owner-gated **Insights** group (Agency/Financial Performance, Reports) | 🟡 **grant ready; group = Phase 4** | — | The gate (`agency_financials:view`) now exists. The Insights group + Performance screens are Phase 4; build the group then, gated on `agency_financials:view` (owner/admin/finance leadership pass; operational roles don't). |
| 1c Finance remap (Collections / Arrears / General Ledger naming + sub-tabs) | ⏸️ **deferred → Phase 2/3** | — | The target Finance destinations are Phase 2/3 screens — renaming/linking now would create dead links. Remap as those screens land. |
| 1d Settings top-level | ⬜ not changed | — | Settings is a bottom group with two real sub-items (Data Management, Configuration); kept as a group. Revisit if a Settings landing is added. |
| 1e Per-role finance-nav visibility gating | 🟡 **grants ready; FE gating pending** | — | Grants seeded (1-grants). Remaining: wrap the Finance nav items in `v-if hasPermission(...)` per the matrix (small FE step) once the finance screens firm up. |

## Phase 2 — Statements workspace (feat/renter-account-statements)

| Unit | Status | Notes |
|------|--------|-------|
| Shared read seam | ✅ done | `internal/shared/statements` — party-agnostic `Statement` DTO + `Source` + aggregating `Reader`. |
| Owner Source + `GET /api/v1/statements` | ✅ done | tenant-wide owner read (`GetStatementsByTenant` + sqlc); owner adapter; `/:party_type/:id`; `agency_financials:view`. |
| Computed **Renter Account Statement** | ✅ done | `RenterAccountStatementReader.ComputeLedger` (soft tie-out vs `OutstandingByLease`); agency `GET /renters/:id/account-statement` + portal `/renters/me/account-statement`; renter Source into the unified list; PDF assembler → `renter_account_statement_modern.hbs`. |
| Gap A — owner statement numbering | ✅ done | onto shared `numbering` (`owner_statement` type, `STMT-{OWNER_CODE}-{YYYY}-{SEQ}`, gap-free); 3 call sites rewired. |
| Gap B — explicit renter document-culture flag | ✅ done | `notice_first`/`invoice_first`, L0→L1(country pack)→L2(tenant); `GET /tenants/current/renter-document-culture`; config/resolver/read only. |
| FE Statements workspace | ✅ done | agency workspace (All/Owners/Renters) + renter ledger detail + renter-portal self-service; nav under Finance gated `agency_financials:view`; EN/FR; 27 vitest green. |

**Nav scope decision (2026-10-16):** **Portfolio & Leasing stay as-is** — the live nav already conforms to §11 (no reshuffle). See `renter-statements-and-document-culture.md` and the review §11 status note. Remaining §11: Finance remap + Insights (Phase 4) + Operations/Settings + finance-nav `v-if` gating — all after their destination screens exist.

## Follow-ups (deferred by decision / out of Phase-0 scope)

- **Full `DashboardView` deletion.** The old generic dashboard component still backs 4 **non-agency /
  placeholder** routes: `system-performance` (linked in the System-Admin menu), `platform-usage`,
  `agency-operations` (only in the *legacy* `AdaptiveNavigation`, not the live sidebar),
  `agency-operations-analytics`. **Clean path (confirmed):** give each route its own thin view that
  imports the shared cards it needs (`WideStatCard`, etc.), then delete `DashboardView.vue` +
  the orphaned `components/dashboard/AgencyDashboard.vue`. Gated on a System-Admin decision for
  `system-performance`. *(User chose to leave as-is for now.)*
- **Ledger `source_id` (0.1)** — see above; a dedicated, integration-tested increment.

## Verification

- `feat/overview-cleanup`: unit specs run for touched areas (OverviewView, NewFinalSidebar) — green.
- **Pre-push gate not yet run** (full FE unit lane) — do before opening the Phase-0 PR.
- Nothing pushed (per user instruction).

## Next step

Phase 0 is user-complete; Phase 1's pure-FE nav step (Tax + Sales service lines, 1a) is done. The
remaining Phase-1 gating items (1b Insights, 1e finance visibility) are **backend-gated** — they need
the Casbin grants (`agency_financials.view` + the review's visibility matrix: `financial_control.view`,
`collections.view`, `reconciliation.manage`, `financial_close.manage`, `disbursements.prepare/approve`)
seeded via YAML + a Goose catalog migration. So the meaningful next milestones are either:
- **Phase-1 backend groundwork** — add those permission grants (unblocks 1b/1e nav gating), or
- **Phase 2 — Statements workspace** (the unified relevés; B-statements-generalization), which also
  benefits from the deferred 0.1 ledger `source_id` fix for coherence/drill-to-source.

Pre-push gate (full FE unit lane) still to run before the eventual PR. Nothing pushed.
