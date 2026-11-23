# Dashboard Positioning & Financial Operations — Implementation Plan

Phased program plan to deliver the adopted recommendations from the
[Dashboard Positioning review](./dashboard-positioning-and-financial-operations-review.md).
Companion artifact: the clickable navigation/screens mockup (FR/EN, role-aware).

**Status:** Planning — **Phases 0–2 shipped** (merged to `main`); Phase 3, Phase 4, and the **Finance remap** detailed below from a 2026-10-17 current-state survey; Phase 5 spike-first.

## Revision History

| Date | Version | Change |
|------|---------|--------|
| 2026-10-17 | 0.4 | **Finance remap corrected from the mockup (`PMS_Dashboard_Positioning_Detailed_Companion` p31–32):** the **Control Center is a new monthly-cycle supervision cockpit** (cycle KPIs + 6-step stepper + receivables/payables/statements/close summary cards + cross-type priority-exceptions table + deadlines calendar) that **restructures finance data around the cycle** — NOT a relabel of Financial Overview; and **Collections carries a real clearance workflow** (Flagged→…→Compensated; the #3 "only compensated funds disbursable" gate = a domain addition). Finance remap re-scoped: **F1** cheap relabels/sub-tabs/gating **plus two real med–large builds** — **Collections+clearance** and the **Control Center cockpit** (dependency: Collections/clearance → Control Center). |
| 2026-10-17 | 0.3 | **Phase 2 shipped** (PRs #1193/#1194 merged: unified Statements workspace + computed Renter Account Statement + `rent_notice`/`renter_account_statement` doc-type split + owner numbering + document-culture flag). **Phase 3 & 4 detailed** + a **Finance remap** breakdown added from a current-state survey: tax *tracking* is already shipped (the §11 delegated-owner-tax *vision* — funding source + tax→Payment-Center execution — is the unbuilt, design-first part); most of the §11 Finance IA is relabel/reorg over shipped surfaces (reversements/refunds/tax already unified as one `Disbursement`), with a Collections + Reconciliation UI the real build; **My Work is already built**; Insights is gated on bug #254. Prioritization recommendation added (Finance first). |
| 2026-10-16 | 0.2 | Re-aligned to the **new Overview** (`features/home`, `/agency/overview`): it already does collections≠revenue naming ("Financial cycle"), `financial:view` gating, and mandates by_type rental/sales/tax — so #1 is dropped from Phase 0. Phase 0 re-scoped to ledger `source_id` fix, **retiring the old `features/dashboard`**, an Overview polish (subtler "Needs your attention" band), and the terminology guardrail. |
| 2026-10-16 | 0.1 | Initial phased program plan across the 11 review recommendations, with dependencies, backlog alignment, delivery/test gates, and Phase 0 broken into buildable units. |

## Guiding principles (carried from the review)

1. **Thread into existing efforts — no parallel "dashboard" epic.** Each phase annotates or
   extends a tracked backlog item where one exists (see the review's Alignment table).
2. **Collections ≠ agency revenue.** Every surface distinguishes money *collected on owners'
   behalf* (client funds/liabilities) from *agency-earned* commissions/fees.
3. **One primary job per screen; context-carrying drill-downs** (period/tenant/status/filter/return).
4. **Least-privilege, nav-level.** Navigation is presentation; authorization is enforced in the
   API/DB (Casbin). Don't render inaccessible nav (e.g. Insights hidden for non-owners).
5. **Bilingual = presentation only.** Translate labels; keep routes, permission slugs, document
   types, statuses and audit codes language-neutral and stable.
6. **Flag-gated, safe-by-default.** Behaviour-changing work ships behind a flag, OFF in prod until
   soaked. No push until unit + integration are green locally and explicitly authorized.

## Phase overview

| Phase | Theme | Recs | Depends on | Backlog alignment | Risk / size |
|---|---|---|---|---|---|
| **0** | Overview cleanup + finance correctness | #8, #10 | — | ledger `source_id` §A; i18n sweep; retire old dashboard | Low–Med / S |
| **1** | Navigation IA + role gating | #11, #5, #4 | 0 (naming) | re-org WS D; authz gaps §A; (new) Sales/Tax nav | Med / M |
| **2** | Statements workspace | #2 | 1 (nav), 0 (source_id) | B-statements-generalization §A | **✅ SHIPPED 2026-10-17 (#1193/#1194)** |
| **3** | Tax service line (Fiscalité) + clearance gate | #3 (incoming/outgoing), Tax | 1 (nav), 0 | Payment Center Ph3/4; `tax` module + `EngagementTypeTax`; (new) Tax surfacing | Med–High / L (**vision design-first; tracking already shipped**) |
| **4** | Agency Performance + My Work | #7, #6 | 1 (gating), 0 (naming) | owner-revenue #254 §A; Home & Leasing | Med / M (**My Work built; Insights gated on #254**) |
| **F** | Finance remap (§11 Finance IA) | #3, #11 | 1 (nav) | Payment Center; invoice-ledger recon §A | F1 cheap reorg **+ two Med–Large builds**: Collections+clearance, Control Center cockpit (**detailed below**) |
| **5** | Sales placeholder + prospect/party identity | #9, Sales | 1 (nav) | Party master DEFERRED; prospect→renter (shipped) | High / L (strategic) |

> Phases 0–1 are the foundation (correctness + the IA/gating everything else lands in). Phases 2–4
> are the product surfaces. Phase 5 is the strategic party-master revisit — plan it as a design
> spike first, not a build.

## Cross-cutting workstreams (every phase)

- **Permissions (Casbin):** each phase adds its grants to `configs/roles/*.yaml` (all plan
  templates) **and** a Goose catalog migration (global seed + backfill existing tenants) — the
  two-place rule. New slugs land disabled-by-visibility until wired.
- **i18n:** every new/renamed label added to `locales/enhanced/{en,fr}` with stable keys.
- **Feature flags:** behaviour-changing phases gated; default OFF in prod.
- **Tests:** unit + the touched integration packages locally before each PR; arch guards when sqlc
  file sets change.

---

## Phase 0 — Finance clarity, correctness & dashboard retirement (detailed)

> **Re-alignment (2026-10-16):** the earlier draft assumed the *old* dashboard. The **new Overview**
> (`frontend/maagi-ui/src/features/home/views/OverviewView.vue`, route `/agency/overview`) already
> implements the **collections≠revenue naming** ("Financial cycle", not "Revenue Pulse"), **gates**
> the financial card behind `financial:view`, and surfaces **mandates by_type rental/sales/tax**. So
> recommendation #1's naming/split is **already shipped on the live Overview** — dropped from Phase 0.
> What remains is retiring the *old* `features/dashboard`, a small Overview polish, and the
> correctness/terminology units.

**Goal:** make the finance numbers trusted + traceable, retire the legacy dashboard, and polish the
Overview — all low-risk, no new screens. De-risks every later finance surface.

### Unit 0.1 — Ledger `source_id` write-path fix (#8)
- **Problem:** the Alt-B `LedgerProjector.newEntry` (`internal/modules/financial/infrastructure/
  events/ledger_projector.go:687`) builds each derived `ledger_entries` row **without** stamping
  `source_type`/`source_id`, even though the event payload carries them
  (`buildPayloadFromTransaction:859`). So derived entries are orphaned and the startup invariant
  WARNs (~1 558 on dev); re-import re-creates them.
- **Change:** pass `t.SourceType`/`t.SourceID` into the entry when building it (extend
  `NewLedgerEntry` call or add `entry.WithSource(...)`), for the derived-projection path. Keep the
  partial unique index (`uq_ledger_entries_tenant_source_idempotent`, IF-14) working — it relies on
  these columns.
- **Tests:** unit on the projector (derived entries carry source); integration asserting a posted
  transaction's ledger entries have `source_type`/`source_id`, and the startup invariant orphan
  count is 0 for newly-posted activity.
- **Done-when:** new activity (and a fresh re-import) produce traceable entries; the Grand livre's
  "drill to source" has data. **Legacy backfill is a separate, later migration** (gated on this fix
  — see the §A "Ledger entries missing source_id" row), not part of 0.1.
- **Risk:** low (additive metadata; no amount/balance change). No flag needed (bugfix).

### Unit 0.2 — Retire the old dashboard (`features/dashboard`)
- **Problem:** agency users already redirect to `agency-overview` (router `:124`), but the legacy
  `/dashboard` route (`DashboardView`, `:366`) survives as a **fallback** for many route guards
  (`next({ name: 'dashboard' })`) and the vendor landing (`TenantSwitcher.vue`). The review's premise
  ("remove the old Dashboard") lands here.
- **Change:** repoint each fallback + vendor landing + `/dashboard` to the role-appropriate overview
  (agency → `agency-overview`; others to their portal home); delete
  `features/dashboard/views/{DashboardView,SimpleDashboardView,DashboardViewAdaptive}.vue` and the
  now-orphaned `features/dashboard` widgets. **Keep** `useDashboardRealtimeKPIs` — the new Overview
  reuses it.
- **Tests:** router-guard tests (no reference to the removed route); FE build/type-check; smoke each
  role's landing.
- **Done-when:** no route resolves to the old dashboard; `features/dashboard` views deleted.
- **Risk:** low–med (touches many guard fallbacks — do it as one careful sweep).

### Unit 0.3 — Overview polish
- **"Needs your attention" band** (`OverviewView.vue:77-91`): today each item is a fully-filled
  red/amber pill (`toneChipClass`) with a `text-lg font-bold` value — reads loud. **Change to a
  subtler treatment:** neutral chips (`border-gray-200 bg-white hover:bg-gray-50`) with the tone
  carried only by a small **tinted count badge** (`toneBadge`: red→`bg-red-100 text-red-700`,
  amber→`bg-amber-100 text-amber-700`); soften the header bell to `text-gray-400`; drop the per-item
  icon. Behaviour unchanged (same links/data).
- **Audit remaining finance surfaces** (`FinancialDashboardView` etc.) for any label that presents
  *collections* as *revenue*; rename presentation only.
- *(Optional)* a **Quick Actions** card on the Overview (the companion's A1 had one; the live
  Overview doesn't).
- **Tests:** update `OverviewView.spec.ts` for the chip markup (the `attention-*` testids are kept).
- **Risk:** low (presentation).

### Unit 0.4 — Terminology & bilingual guardrail (#10)
- **Change:** adopt the naming guardrail as a documented convention — **Collections** for Encaissements
  (EN), **Payment Center** reserved for outgoing; keys/routes/slugs language-neutral, translate
  presentation only. Fold into the in-flight i18n sweep (batches 3–6), not a separate pass.
- **Risk:** minimal.

**Phase 0 delivery:** one branch (e.g. `feat/overview-cleanup`). 0.1 (ledger) backend + test as its
own commit(s); 0.2 (dashboard retirement) as a careful router+delete sweep; 0.3/0.4 as FE/i18n
commits. Unit + financial integration green locally. No prod flag needed (correctness + cleanup +
presentation). Ships independently of the nav work.

---

## Phase 1 — Navigation IA + role gating (outline)

**Deliverables:** the target left-nav (Home · Portfolio · Leasing · Sales · Tax · Finance · Insights
· Operations, Settings top-level) per review §11; Collections/Payment Center as destinations with
internal tabs; Business/Agency Performance relocated under **Insights**; **Insights hidden** for
non-owners; **Sales** + **Tax** placeholders reserved.
**Scope note (2026-10-16):** **Portfolio and Leasing do NOT change** — the live nav already conforms to
§11 (Leasing = Prospects · Leases · Renters, no Units; Portfolio = Owners · Properties · Engagements).
User decision; see [[project_dashboard_nav_portfolio_leasing_unchanged]]. This phase's nav work is the
Finance remap + Insights/Operations grouping + Settings + gating, not a Portfolio/Leasing reshuffle.
**Key units:** (a) FE nav model + routes restructured (no route path churn — stable internal paths;
labels via i18n); (b) role→nav visibility driven by permissions (`agency_financials.view` for
Insights, etc.); (c) Casbin grants added (`financial_control.view`, `collections.view`,
`reconciliation.manage`, `financial_close.manage`, `disbursements.prepare/approve`,
`agency_financials.view`) via YAML + Goose; (d) route guards so hidden nav is also API-enforced
(not just presentation). **Depends on:** Phase 0 naming. **Risk:** medium (touches the nav shell +
permissions); behaviour-neutral for existing screens — mostly relocation + gating.

## Phase 2 — Statements workspace (outline)

**Deliverables:** the unified **Relevés/Statements** workspace (renter + owner tabs; generate →
validate → approve → distribute; versioned snapshots at a cutoff; coherence checks `closing =
opening + debits − credits`; immutable delivered docs). Realizes **B-statements-generalization**
(Option B read-layer first: shared `Statement` DTO + `StatementReader` port + `/statements`,
`/{party}/:id/statements`, `/me/statements`) and folds in the cumulative-statement direction.
**Depends on:** Phase 1 (nav home), Phase 0 (source_id for coherence/drill). **Risk:** med–high
(two existing statement implementations to bridge — owner mutable aggregate vs renter immutable
snapshot). Start with the read layer, not a domain merge.

## Phase 3 — Tax service line (Fiscalité) + clearance gate (detailed, 2026-10-17 survey)

**Already shipped — do NOT rebuild.** The tax *tracking* product is complete end-to-end and gorm-free
(sqlc/pgx; the prior schema-drift is resolved — see
`proposals/architecture/gorm-exit/tax-gorm-to-sqlc-migration.md`): `TaxAccount`/`PropertyTaxAssessment`,
`TaxInstallment` (pending→due→paid/overdue/partial), a quarterly schedule
(`PaymentScheduleQuarterly`), declarations/payments/notices/legal; a broad HTTP surface
(`tax_routes.go`: accounts/assessments/dashboard/declarations/payments/legal/reports/statements); a daily
River `MarkInstallmentsDue` sweep + reminders; and extensive live FE (`features/property-tax/*` incl. the
real quarterly dashboard, owner `OwnerTaxCenterView`). A tax→Expense loop already exists
(installment-due → auto `property_tax` Expense → paid → installment settled). The Tax nav slot is already
top-level (Phase 1a).

**The §11 vision gap — the unbuilt, design-first part** ("agency collects/remits owner tax, funded from
held rent or owner funds, executed via Payment Center"):
- **Funding-source model** (rent-proceeds-held vs owner-provided) — does not exist anywhere. *Large,
  design-first.*
- **Tax → Payment Center execution** — `disbursement.PayeeTypeTaxAuthority` exists but is **unwired**;
  tax currently flows through Expense, not Disbursement. *Medium, after funding is modeled.*
- **Delegation/mandate terms** on `EngagementTypeTax` (today only an enum; no funding/schedule on the
  engagement aggregate). *Medium.*
- **Clearance gate** (#3: only cleared/*compensé* funds disbursable) — pairs with Payment Center;
  formalize across Collections → Payment Center.

**Quick wins (small, independent of the vision):** (a) an agency UI to create/edit assessments
(`POST /tax/assessments` exists, no FE form — the gap called out in
`proposals/owner/tax/OWNER_TAX_CENTER_PRODUCT_DECISION.md`); (b) a "Tax payables" lens over the
already-auto-created tax expenses.

**Read:** the vision is **design-first — spike the funding/clearance/accounting model before building**;
it is **not** a quick win. Tracking is shipped, so there is no urgency. **Depends on:** Phase 1 (done).
**Risk:** med–high / L.

## Phase 4 — Insights (Agency/Financial Performance) + My Work (detailed, 2026-10-17 survey)

- **My Work — already built (do NOT rebuild).** `features/home/views/MyWorkView.vue` (route
  `agency-my-work`, in Home nav): to-do/this-week/overdue/awaiting-third-party KPIs, dossiers
  (maintenance, work orders, owner decisions, collection, move-in/out, disputes), an agenda, and a real
  **tasks module** (`tasksApi`, `GET /tasks`) with new-task/reassign.
- **Insights is gated on one data fix — bug #254.** `property_service.go:918` hardcodes
  `monthly_revenue = 0` ("cross-module data"); this blocks **both** Agency/Financial Performance *and*
  owner portfolio Insights. **Fixing #254 is the high-leverage unlock** (medium; one cross-module revenue
  data-flow). `PerformanceAnalyticsView.vue` is a "Coming Soon" placeholder; `AgencyDashboard`'s
  "Revenue Pulse" card is stubbed on the same gap.
- **Agency / Financial Performance screens** (after #254): built on true agency economics
  (commissions/fees/margin), **not** collections; owner-first + permission-gated (`agency_financials:view`,
  seeded). Reusable scaffolding under `features/analytics/*`. *Medium–large (new screens).*
- **Insights nav group + Reports home** — not built (gate seeded); consolidate existing reporting
  (`analytics-reports`, tax reports, owner reports). *Medium.*

**Depends on:** Phase 1 (gating, done). **Risk:** medium (the #254 prerequisite).

## Finance remap — detailed (the §11 Finance IA; near-term, user-prioritized)

> **Build-ready design + viability assessment:** [`finance-control-center-and-clearance.md`](./finance-control-center-and-clearance.md) — specs the clearance gate (reuses the shipped `rent_payments.clearance_status`), the Control Center aggregation (per-KPI sources), and a viability verdict per mockup idea (notably: model the 6-state pipeline as a *derived view*, and **defer the formal month-end close** — ship derived cycle-progress first).

**Correction (2026-10-17, from the mockup `PMS_Dashboard_Positioning_Detailed_Companion` p31–32):** the
**Control Center is NOT a relabel** of the current Financial Overview — it is a new monthly-financial-cycle
**supervision cockpit** that *restructures finance data around the cycle*; and Collections carries a real
**clearance workflow** (p32). So the remap is a few genuinely-cheap relabels/reorg (**F1**) **plus two real
med–large builds** — **Collections + clearance (F2)** and the **Control Center cockpit** — with a
dependency: Collections/clearance + Payment Center are the sources the Control Center aggregates.

Current live Finance nav (`StableEnhancedNavigation.vue:127-207`): Financial Overview, Account Ledger,
Invoices, Expenses, Vendors, Payment Center, Statement-of-Account, Statements-workspace (✓ done).

### Control Center — NEW supervision cockpit (mockup p31) · Med–Large · NOT a relabel
"Monitor the monthly cycle, from receivables to outgoing payments" — reserved for financial profiles /
authorized managers. Restructures finance data around the **monthly cycle**, aggregating across
Collections, Payment Center, Statements, and month-end close. Needs a new cross-module aggregation +
screen:
- **Cycle KPIs:** Expected rental income (period invoices); Reconciled receipts (amount + % of expected);
  Funds in transit (count); Amount to pay (owners + suppliers, count).
- **Cycle stepper** — 6 steps with per-step counts/warnings: Tenant statements → Receivables → Matching →
  Payables → Outgoing payments → Month-end close.
- **Summary cards:** Receivables to finalize (fund-transfers-to-process / to-match / awaiting-recon →
  *Open Receivables*); Payments to prepare (owners/suppliers ready / batches awaiting approval / blocked
  anomalies → *Open Payment Center*); Tenant statements (verified / to-correct / sending-errors); Monthly
  close (% complete + blocking exceptions).
- **Priority exceptions** table (cross-type: fund transfer / receipt / owner payment / supplier invoice /
  tenant statement) with amount, responsible, SLA, action.
- **Upcoming deadlines** calendar (statement distribution, deposit close, batch approval, monthly close).

**Capstone** — build it after Collections/clearance + Payment Center are structured (it aggregates them).

### F1 — Genuinely cheap relabels + reorg (fast, low risk)
- Relabel **Account Ledger → General Ledger** (exists).
- **Payment Center sub-tabs** (Payables / Owners / Vendors / Batches / Approvals / Blocked / History) as
  filter chips over the existing **polymorphic `Disbursement` list** — reversements/refunds/vendor/tax are
  already one aggregate (`disbursement.go` `PayeeType`), so "Reversements/Refunds → Payment Center" are
  already true in data (relabel only). *Caveat:* no `blocked`/`approvals` lifecycle state (map to
  `pending_signature` or add two).
- Wire the finance-nav `v-if` **gating** (grants seeded in Phase 1).

### F2 — Collections + clearance workflow + Reconciliation UI (mockup p32) · Med–Large
The collection-lifecycle surface: tabs (All / Follow-up & reminders / Reconciliation / Partial /
Exceptions / Import history); KPIs (Received this month / In transit / To be matched / Reconciled / Ready
to pay); and the **clearance workflow** Flagged → Received → Reconciled → Allocated → Matched →
**Compensated**. Embeds the **#3 clearance gate** — "only compensated funds are eligible for outgoing
payments" — a **domain addition** (payment clearance states) + enforcement in Payment Center, **not just
UI**. Reconciliation is a tab here; its **backend exists** (`/invoices/reconciliations`, IF-1 harness,
`reconcile_worker.go`), the UI is net-new.

### F3 — Arrears screen · small–medium
Dedicated arrears view (data already in the ledger / account-detail).

**Reviewer note:** F1 is the only cheap part. **Control Center** and **Collections+clearance** are two real
med–large builds (the mockup's core), not reorg — the earlier "mostly relabel" read was wrong for the
Control Center.

## Prioritization — recommended next (2026-10-17)

1. **F1 first** (relabels + Payment Center sub-tabs + nav gating) — the genuinely cheap, immediately
   visible win.
2. **F2 — Collections + clearance** next: it's the **data foundation** (the clearance-state model + the
   receivables surface) the Control Center aggregates, and it carries the **#3 clearance gate**. Med–Large.
3. **Control Center cockpit** as the **capstone** once Collections/clearance + Payment Center are
   structured (it aggregates them). Med–Large — a new cross-module aggregation + screen, **not a relabel**.
4. **F3 Arrears** and **bug #254** (unlocks Phase 4 Insights, agency + owner) slot in alongside.
5. **Tax: defer the vision to a design spike** (funding/remittance/clearance model). Tracking is shipped →
   no urgency; do the two small tax gap-fills only on demand.

**Revised rationale:** the Finance remap is **more than reorg** — F1 is cheap, but **Collections+clearance**
and the **Control Center cockpit** are two real med–large builds (the mockup's core), with a clear
dependency (Collections/clearance → Control Center). Still **Finance first over Tax** (tax's remaining
scope is large/design-first with no quick win) and Phase 4 is mostly pre-done except the #254 unlock.

## Phase 5 — Sales placeholder + prospect/party identity (outline, spike-first)

**Deliverables:** reserve the **Sales/Vente** top-level (stub screen); and a **design spike** on the
prospect→renter **party-identity** model (§20–25 of the companion): same party acquires the renter
role on one record, engagement as the workflow container, the DEBT RULE, lease-activation timing.
This is the trigger to **revisit the deferred party master** (`portal-party-isolation` shipped
instead). **Output of the spike:** a decision doc — adopt a party master for the prospect↔renter
link vs keep deferred. **Risk:** high/strategic — do not build before the spike decides scope.

---

## Delivery & test gates (all phases)

- Branch per phase off fresh `main` (descriptive name, not phase numbers). Tracker/plan doc moves to
  the implementation branch once a phase starts.
- `make test-unit` + the touched `make test-integration PKGS=…` green locally before each PR;
  capture `MAKE_EXIT`. Arch guards (size/coupling/sqlc) when relevant.
- Behaviour-changing phases flag-gated, default OFF in prod.
- No push until green and explicitly authorized; no `Co-Authored-By`/generation footer.

## Open decisions (to confirm before the relevant phase)

- **Phase 1:** exact permission→nav mapping per role (the review's visibility matrix is the
  starting point); whether agency *leadership* (not just the single agency owner) gets Insights.
- **Phase 2:** read-layer-only (Option B) vs phased convergence of the two statement stores.
- **Phase 3:** tax funding policy specifics (fee on tax handling; what happens when owner funds are
  short); which tax types in scope first.
- **Phase 5:** party-master scope — go/no-go after the spike.
