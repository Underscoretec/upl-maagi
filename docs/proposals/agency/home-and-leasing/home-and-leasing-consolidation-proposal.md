# Home (Overview + My Work) & Renter/Lease Consolidation — Implementation Proposal

Assessment of two planned features against the **current** MAAGI implementation, with a build plan that
aligns to existing code and weaves into the in-flight re-org (see
[`../../architecture/re-org/IMPLEMENTATION-PROGRESS.md`](../../architecture/re-org/IMPLEMENTATION-PROGRESS.md)).

**Coverage wireframes:** [`mockups.html`](./mockups.html) (open in a browser) — Overview (with the retained
Mandates block + gated financials), My Work (editable tasks), and the consolidated Leasing workspace, with
annotations marking what is new/changed versus the source mockups.

## Revision History

| Date | Change |
|------|--------|
| 2026-09-28 | Initial proposal. Grounded in a three-part code recon of the reporting/rental/owner/financial/maintenance/user/scheduling/notifications modules. |
| 2026-09-28 (rev 2) | Follow-ups folded in: §7 API namespace resolution (reporting/reports/analytics + the two-module `/reporting` collision); §8 engagement/mandate KPIs retained on Overview; §9 prospect generalized to any engagement type (not rental-only) + LeaseParty-vs-Party clarification; §10 Party extended to a universal identity master (renter/owner/vendor/contractor); decisions resolved in §6 (financial:view; tasks editable day 1; computed lease gates; My-team = Agency) + full-Party pros/cons. |

---

## 0. Executive summary

Two features are in scope:

1. **Home** as a new top-level area with two sub-views — **Overview** (generic, agency-wide, financial
   KPIs permission-gated) and **My Work** (personal, role-aware daily plan).
2. **Renter & Lease Consolidation** — one "Leasing" work area (Renters / Leases / Calendar tabs), a single
   context-aware "New Lease" workflow, renter-as-a-role-of-a-Party, deposit custody on the lease, and
   conversion decoupled from activation.

**Headline finding: most of the backend these features need already exists in some form.** The work is
mostly *aggregation, naming, gating, and one genuinely new small domain* — not green-field. Concretely:

| Area | Reuse | Genuinely new |
|---|---|---|
| **Overview** | ~60% via `reporting` `KPIReader`/`GetKPIDashboard`; activity feed via `user_activities` | leasing-pipeline counts, collection %, reconcile count, "to watch", **financial permission-gating** |
| **My Work** | maintenance assignment model; calendar events (`tenant_schedules`); `user_activities`; notifications | **a thin Tasks aggregation domain** (owner-decision / collection / move-in-out / dispute have no assignable work item today) |
| **Renter/Lease** | org-capable renter, `LeaseParty` + roles, activation gate, deposit-on-lease, independent prospect | explicit lease sub-states, **deposit custody enum**, `Upcoming` renter state, **decouple conversion from activation**, unify entry flows |

**Weave-in thesis:** Home and the consolidated Leasing area are the **largest new cross-module read
consumers** on the roadmap. If built naively they would reach into six modules' `/domain` and blow up the
WS F coupling baseline. Built correctly they become the **demand driver** that pulls the WS F read-ports
into existence — and they map cleanly onto WS D (a portal/dashboard HTTP plane), WS G (per-module wiring),
and WS H (permission-gated financials). See §3.

---

## 1. Feature 1 — Home / Overview

**Intent:** agency-wide portfolio/leasing/operational snapshot, generic and accessible to all; financial
KPIs shown only with permission.

### 1.1 What exists

The tenant-wide composite `GET /api/v1/reporting/kpi-dashboard` (`KPITrackerService.GetKPIDashboard`)
already fans out across owner/property/rental/maintenance/financial via a **driver-free read port**
(`reporting/application/services/kpi_tracker_ports.go` → `KPIReader`, impl `PgxKPIReader` running each
metric in its own RLS tenant tx). It supplies the KPI cards and portfolio breakdown.

| Overview widget | Source | Status |
|---|---|---|
| Active owners / Managed properties / Active leases | `KPIReader.DashboardCounts` | reuse |
| Occupancy rate, rented/vacant units | `GetKPIDashboard.UnitStats` (property `UnitRepository`) | reuse |
| Overdue accounts (arrears) | `DashboardCounts.ArrearsCount` | reuse |
| Recent activity feed | `UserActivityService.GetActivitiesByFilters` (tenant-wide) | reuse |
| Active prospects / applications / planned move-ins | `rental` prospect pipeline (`ProspectStatus` + `CountProspectsByStatus`) | reuse (count per status) |
| Viewings this week | `ProspectStatusVisiting` exists; no date-scoped count | new query |
| Leases expiring ≤60d | `LeaseRepository.FindExpiringLeases` | reuse (add COUNT variant) |
| Rent collection % | `PaymentService.GetFinancialSummary.collection_rate` | reuse |
| Transactions to reconcile | `PaymentReconciliationReader.ListStuckPending` | reuse (add COUNT) |
| "To watch" (urgent maint., owner decisions, expiring, statements not distributed) | partial: maintenance/expiring exist; urgent-priority + owner-decisions + statements-not-distributed counts don't | mostly new count queries |
| Available-soon units | no `available_soon` unit status | new (derive) |

### 1.2 Gaps & the one correctness issue

- **Financial KPIs are currently leaked.** `GET /reporting/kpi-dashboard` is behind `RequireAuth()` only,
  yet returns `AgencyFinancials`/`Revenue`/`ArrearsCount` to any tenant user. Overview's "generic, gate
  financials" requirement is therefore a **real fix**, not just new UI. The precedent to apply is
  `authMiddleware.RequirePermission("reports","view")` (already used on the agency roll-up routes).
- The report-builder `Dashboard` domain (`reporting/domain/dashboard.go`) is **dead scaffolding** (routes/
  tables removed) — do not build on it. The analytics endpoints are backed by `NewMockDataAggregator()` —
  mock data, unusable.

### 1.3 Proposed design

- Add `GET /api/v1/reporting/agency-overview` (or extend `GetKPIDashboard`) that composes the existing
  `KPIReader` with the prospect/lease/statement/activity services, and **splits the response**: the
  financial-cycle block is computed and returned **only** when the caller holds the financial permission.
- Extend the existing driver-free `KPIReader` port with the missing COUNT queries (viewings-this-week,
  expiring-count, reconcile-count, urgent-maintenance, owner-decisions-pending, statements-not-distributed)
  rather than coupling the aggregator to each module's service. **This is a WS F read-port, done right.**
- Include a **Mandates block** (active mandates by type + expiring) sourced from the engagement module via
  the same port — see §8. Engagements remain first-class agency KPIs.

---

## 2. Feature 1 — Home / My Work

**Intent:** a personal, role-aware daily plan — task counts, "my day" task list, "my files" case counts,
"my agenda", "portfolio activity", quick actions. Financial values appear only for assigned cases.

### 2.1 What exists vs net-new

| Component | Status | Backing / gap |
|---|---|---|
| "My day" task list; task KPI counts; progress bar | **NET-NEW** | only `maintenance` has assignee+due+status; owner-decision/collection/move-in-out/dispute have no assignable work item (some have no entity at all) |
| "My files" — Maintenance | reuse | `MaintenanceRequestRepository.FindByAssignee` + `CountByStatus` |
| "My files" — Repairs/renovations | partial | `WorkOrderRepository` queries exist but are **contractor-scoped**, not staff |
| "My files" — Owner decisions | partial | pending statements/expenses/adjustments exist as actions; no assignee/due |
| "My files" — Move-ins/outs, Disputes | net-new | no entity today (only a `MoveInDate` field; dispute is only a status) |
| "My agenda" | reuse + filter | calendar-event subsystem exists (`shared/domain/scheduling` `TenantSchedule` + `GET /api/v1/schedules/calendar`); needs a **per-user attendee/creator filter** + typed event kinds |
| "Portfolio activity" | reuse + new query | `user_activities` exists; needs a **portfolio-scoped** read joining `property.properties.manager_id` |
| "Awaiting third party" / urgent counts | reuse | `notifications` (`GetUnreadByRecipient`/`GetUnreadCount`, `urgent` priority) |

**Portfolio scoping anchor:** `property.properties.manager_id` is the single "my portfolio" join key
(leases/invoices/maintenance reach it via `property_id`).

### 2.2 The key decision — a thin Tasks aggregation domain

My Work's "my day" **cannot** be assembled purely by unioning existing "assigned-to-me + due" data,
because that data mostly does not exist: only maintenance qualifies, and work orders are vendor-scoped.
Owner decisions, collection follow-ups, move-in/out, and disputes have no assignable, due-dated work item.

**Proposed:** a new, small **`tasks` module** (a WS-G-clean leaf) that:
1. natively persists the task types with no home today — owner-decision, collection follow-up,
   move-in/out, dispute — as work items with `assigned_to`, `due_at`, `status`, `category`, and a
   related-entity reference; and
2. **aggregates** (does not duplicate) the module that already has assignment — maintenance — via its
   existing `FindByAssignee`/overdue queries through a read-port.

It does **not** retrofit an `assigned_to` column onto every module. It reads other modules through
read-ports (the WS F pattern) and owns only the genuinely-homeless task types. A **user-agenda domain is
NOT required** — the calendar subsystem already models user-facing events; it needs a per-user filter.

### 2.3 Proposed design

- New `tasks` module: `Task` aggregate (assignee, due, status, category, entity-ref), repository, and a
  `MyWorkService` that composes: own tasks + maintenance (via `MaintenanceAssignmentReader` port) +
  calendar (via a `UserAgendaReader` port over `TenantScheduleRepository`) + portfolio activity (via a
  new portfolio-scoped `user_activities` query) + notification counts.
- Add the per-user calendar filter (attendees/creator) and, ideally, typed calendar event kinds
  (visit / condition-assessment / key-handover).
- Add the portfolio-scoped activity query (`WHERE property_id IN (managed by :me)`).

---

## 3. Weave-in with the re-org (the core question)

These features are not a detour from the re-org — they are its **best forcing function**.

| Re-org workstream | How Home + Leasing weave in |
|---|---|
| **WS F (read-ports)** | Home/Overview and My Work are the biggest new cross-module read consumers (owner/property/rental/financial/maintenance/user). Built as aggregators over **driver-free read-ports** (the existing `KPIReader` is the template), they *pull the hub read-ports into existence demand-first* instead of us building them speculatively. This is the concrete realization of the earlier "hubs then features" decision — **the feature IS the hub consumer.** Do NOT let these aggregators import provider `/domain` (the ratchet forbids it); define ports. |
| **WS D (HTTP planes)** | Home (Overview + My Work) and the consolidated Leasing workspace are the "portal/dashboard" plane in WS D's taxonomy. The new `agency-overview` and `my-work` endpoints should land on that plane. |
| **WS G (per-module wiring)** | The new `tasks` module is a clean, dependency-light leaf — a good early WS-G candidate (declares its read-ports as `Deps`). Overview stays inside `reporting`, whose `KPIReader` port is already WS-G-shaped. |
| **WS H (identity + Casbin)** | Overview's permission-gated financial block and My Work's "financial only for assigned cases" are Casbin decisions. The financial-KPI leak (§1.2) is an S4-adjacent gap that this feature fixes. |
| **WS C (god-files)** | Already paid off for this work: the rental `lease_service`/`lease_handler`/`renter_handler` splits (WS C, merged) mean the consolidation changes (§4) land in cohesive slice files, not 2,500-line monoliths. |

**Net:** build the aggregation features *on* read-ports and they advance WS F for free; build them *through*
domain imports and they undo it. That is the single most important constraint for implementation.

---

## 4. Feature 2 — Renter & Lease Consolidation

**Intent:** one Leasing work area (Renters / Leases / Calendar tabs), single context-aware "New Lease"
workflow, renter = a role a Party acquires through a lease, deposit custody on the lease, conversion ≠
activation. Prospects stay independent.

### 4.1 Alignment matrix (proposal item → current code)

| # | Proposal item | Status | Evidence |
|---|---|---|---|
| 1 | Renter = role of a Party; Party is identity master; no standalone renter creation | **GAP** | no `Party` aggregate; `Renter` (`rental/domain/renter.go`) is the de-facto master and is created standalone (`CreateRenterProfile`, `POST /api/v1/renters`) |
| 2 | Individual AND Organization renters | **EXISTS** | `RenterType` (individual/company/association/government), `NewCompanyRenter`, company fields — but the **prospect funnel is individual-only** |
| 3 | `LeaseParty` links party↔lease with a role | **EXISTS** | `LeaseParty` + `PartyRole` (primary_renter/co_renter/occupant/guarantor/cosigner/authorized_agent) — superset of the proposal; references `RenterID` (not a generic Party) |
| 4 | Renter states Upcoming → Active → Former | **PARTIAL** | `active`/`former` exist; **`Upcoming` missing**; renters born `active` regardless of lease start |
| 5 | 8-state lease model (Ready-for-Signature, Awaiting-Initial-Payment, Ready-to-Activate…) | **PARTIAL** | current `draft/pending/active/expired/terminated/renewed/cancelled` collapses 4 proposal states into `pending`; **but the activation gate logic already exists** (`activateLeaseWithGate`: signed-date + first-payment paid; `ImportGrandfatheredAt` bypass) |
| 6 | Prospect independent; Approved-eligible; conversion after signature+payment, not at activation | **PARTIAL / CONFLICT** | prospect is independent with an approval gate; **but today conversion IS activation** — `ConvertToRenter` → `LinkRenterAndActivate` auto-signs + activates in one call |
| 7 | Single "New Lease" workflow (3 entry contexts); retire standalone Add Renter + Lease Dashboard | **GAP** | three separate flows today (`POST /renters`, `POST /leases`, `/prospects/:id/convert-to-renter`); Lease Dashboard is frontend-only (no backend route) |
| 8 | Deposit custody on lease (Held-by-Agency/Owner, Previously-Satisfied, No-Deposit) | **PARTIAL** | `SecurityDeposit` is a lease field with refund/move-in math; **no custody / "held by" concept** (`amount==0` is ambiguous) |

### 4.2 Genuine gaps & proposed changes (biggest first)

1. **Decouple conversion from activation** (the most material behavioral change). Split
   `LinkRenterAndActivate` (`rental/application/services/lease_lifecycle.go`) so the "New Lease" flow links
   the renter + captures signature + initial obligation and stops at **Ready to Activate**; activation
   becomes a distinct later transition governed by the effective date/policy. The precondition logic
   already exists in `activateLeaseWithGate` — this is re-sequencing, not new logic.
2. **Deposit custody enum** on the lease: `held_by_agency | held_by_owner | previously_satisfied |
   no_deposit_required`, with a migration; disambiguates `amount==0`. **Migration case:** an existing
   renter moving to a new agency = `previously_satisfied` (a known obligation satisfied elsewhere), which
   must be distinct from `no_deposit_required` so the new agency does not appear to hold funds it never
   received. Wire into `NewLease`, move-in/refund math, and first-payment composition.
3. **Explicit lease sub-states** — add `ready_for_signature`, `signed`, `awaiting_initial_payment`,
   `ready_to_activate` (either as real `LeaseStatus` values or as computed gates over `draft/pending` to
   avoid a disruptive enum migration). Surface the existing gate logic as named states.
4. **`Upcoming` renter state** + derive Active/Former from the lease relationship rather than setting
   `active` at construction.
5. **Unify entry flows** — one orchestrating "New Lease" endpoint accepting the 3 contexts (new-party-
   inline / existing-renter / approved-prospect); deprecate standalone `POST /api/v1/renters` as a primary
   entry (lease already accepts a nil `RenterID`, so "create lease then attach party" is structurally
   supported today).
6. **Prospect funnel org support** — extend the individual-only prospect→renter path to carry
   Organization identity (item 2 is done for direct creation, not through prospects).
7. **Party identity model** (deepest, optional/incremental) — introduce a `Party` (Individual|Organization)
   master and repoint `LeaseParty.RenterID → PartyID`, demoting renter to a role. Since `Renter` is already
   org-capable, the incremental path is to treat today's `Renter` as the Party and add the discriminator
   end-to-end before a full extraction. **Recommend deferring the full Party extraction**; do items 1–6
   first (they deliver the UX and domain correctness without the largest migration).

### 4.3 Already matches — do NOT rebuild
Org-capable renter (item 2), `LeaseParty` + roles (item 3), the activation gate incl. grandfathering
(item 5 logic), prospect independence + approval gate (item 6), deposit-as-lease-field (item 8 field),
nullable `Lease.RenterID` (supports draft-lease-then-attach).

---

## 5. Sequencing recommendation

Ordered to deliver value early, keep PRs shippable, and advance the re-org rather than fight it:

1. **Overview aggregator + `financial:view` gate + Mandates block** (fixes the live financial leak; adds the
   engagement/mandate KPIs per §8; extends the `KPIReader` port → advances WS F). Low risk, high visibility.
2. **My Work read assembly** — agenda (calendar + per-user filter), portfolio activity (scoped query),
   maintenance "my files", notification counts.
3. **`tasks` module** (net-new, **editable from day 1** per §6) — owner-decision/collection/move-in-out/
   dispute work items + the unified "my day"; Me/My-team toggle scoped to the Agency. A WS-G leaf on read-ports.
4. **Leasing consolidation, domain-first** — (a) decouple conversion from activation; (b) deposit custody
   enum + migration; (c) lease sub-states as **computed gates** (per §6, no enum migration); (d) `Upcoming`
   renter state. Behavior-touching → integration tests, reusing the existing activation-gate logic.
5. **Unified "New Lease" endpoint + retire standalone Add Renter**; **prospect engagement-type dimension**
   (§9, default rental) so the pipeline generalizes to sales/tax.
6. **API namespace cleanup** (§7) — resolve the two-owner `/reporting` collision (financial reads behind the
   `KPIReader` port); track under WS D. Can move earlier if bundled with step 1.
7. **`Party` universal identity master** (§10, staged per §6.1) — additive create+backfill+dual-write first,
   then repoint LeaseParty + role tables. Largest migration; sequence after the additive Home work.

Steps 1–3 are additive (new read surfaces, no domain disruption) and can run alongside features/other
re-org work. Steps 4, 5, 7 touch the rental/identity core and ship behind the integration gate.

---

## 6. Decisions (resolved 2026-09-28)

- **Overview financial gate → dedicated `financial:view`.** The financial-cycle block is computed/returned
  only when the caller holds `financial:view` (a new Casbin permission, distinct from `reports:view`).
  Also fixes the current `/reporting/kpi-dashboard` leak.
- **Tasks module → editable from day one.** Tasks are real work items (create / assign / reassign /
  complete / snooze), not a read-only aggregate. The `tasks` module owns mutation for its native types and
  proxies actions to owning modules where appropriate (e.g. completing a maintenance task calls maintenance).
- **Lease sub-states → computed gates first** (no enum migration). Surface `ready_for_signature`,
  `awaiting_initial_payment`, `ready_to_activate` as computed states over `draft/pending` + the existing
  activation-gate logic; promote to real enum values only if needed later.
- **"My team" → the Agency (tenant) is the team for now.** The Me/My-team toggle scopes to the whole tenant
  agency; no manager→reports sub-hierarchy is modeled (a later enhancement).
- **Party extraction → decision pending; pros/cons below.** The user wants Party extended to owners,
  vendors and contractors too (see §10), which materially strengthens the case for the full master now.

### 6.1 Full `Party` master now vs incremental — pros/cons

Context: four party-like aggregates exist today with overlapping identity fields — `rental.Renter`,
`owner.Owner`, `financial.Vendor`, `maintenance.Contractor`. The user wants Party to be the shared identity
master for all of them (§10).

**Option A — build the full `Party` master now** (a `party` identity module; renter/owner/vendor/contractor
become role-profiles referencing a `party_id`):

| Pros | Cons |
|---|---|
| One identity record per real person/org → no duplicate/orphan identities across renter/owner/vendor/contractor (the exact problem the consolidation calls out) | Largest migration: backfill `parties` from 4 existing tables, dedup real-world overlaps (an owner who is also a vendor), repoint FKs, keep RLS/tenant isolation intact |
| A person who is owner **and** renter (common) is modeled once; cross-role views ("everything about this person") become possible | Touches 4 modules' domains + schemas at once — high blast radius; must land behind the integration gate |
| Aligns with WS H identity grouping and gives LeaseParty a real `PartyID` to point at (§9) — avoids reworking LeaseParty twice | Slower time-to-value for the *visible* features (Home, leasing UX) which don't strictly need it |
| Sets the contract once; later features (co-owners, guarantors who are vendors) inherit it | Requires a careful uniqueness/merge policy (when are two identities "the same party?") — a real product decision |
| Party-level dedup + KYC/contact data centralized (one place to fix a phone number) | Backfill correctness risk on live tenants; needs a reversible, staged migration |

**Option B — incremental ("Renter-as-Party + discriminator", extract later):** ship the leasing UX treating
today's `Renter` as the party (already org-capable), defer the cross-module master.

| Pros | Cons |
|---|---|
| Fast; unblocks Home + leasing UX without a 4-module migration | Doesn't solve cross-role duplication (owner-who-is-renter still two records) — the very problem raised |
| Low blast radius; each step shippable | Risks building LeaseParty/prospect against `RenterID` then reworking to `PartyID` later (double work) |
| Buys time to design the merge/uniqueness policy | The "extend Party to owners/vendors/contractors" goal (§10) stays unrealized |

**Recommendation given the §10 goal:** since Party is now wanted platform-wide (not just renters), do the
**full master, but staged**: (1) create the `party` identity module + `parties` table with a clean
uniqueness policy; (2) backfill + add nullable `party_id` to renter/owner/vendor/contractor and dual-write;
(3) repoint LeaseParty + reads to `party_id`; (4) flip role tables to reference party and drop duplicated
identity columns. Steps 1–2 are additive and low-risk; 3–4 are the migration. This gets the contract right
once (avoiding the double-work in Option B) while keeping each step shippable. Sequence it **after** the
additive Home work (§5 steps 1–3) so visible value lands first.

---

## 7. API namespace resolution — `reporting` vs `reports` vs `analytics`

**The concern is real and measurable.** Today the read/reporting surface is fragmented and, worse,
**collides across modules**:

- `/api/v1/reporting/*` is registered by **two** modules — `reporting` (`kpi-dashboard`, `health`, `jobs`)
  **and** `financial` (`financial-report`, `financial-summary`, `transaction-stats`, `commission-stats`,
  `agent-performance`, `anomalies` — `financial/presentation/routes/financial_routes.go:287`). Two owners
  on one prefix is the core smell.
- `/api/v1/reports*` — generated-report templates/catalogue (reporting) + `route_config` + owner-portal
  `/reports` + maintenance `/reports`.
- `/api/v1/analytics/*` — BI overviews, currently backed by `NewMockDataAggregator()` (mock).

The existing api-simplification review (§9, `rest_api_review_and_optimization_recommendations.md`) already
flags reporting as fragmented and leans toward a unified `/reports` engine. This proposal aligns with and
sharpens that into **three distinct concerns, three single-owner namespaces:**

| Namespace | Concern | Owner | Notes |
|---|---|---|---|
| `/api/v1/reports` | **Generated report documents** (create/list/export a report artifact) | reporting | the "unified reporting engine" from api-simplification §9; maintenance/owner report generation folds in here or stays module-local by exception |
| `/api/v1/reporting` | **Live aggregation / KPI reads** (dashboards, summaries) incl. the new **`GET /reporting/agency-overview`** | reporting (single owner) | **Fix the collision:** financial's parked `/reporting/*` routes move under `/api/v1/financial/*` (they are financial reads) **or** are absorbed into the reporting aggregator via the `KPIReader` port. `/reporting` must have exactly one registering module. |
| `/api/v1/analytics` | **BI / trends** (exploratory) | reporting | out of scope here; still mock-backed — do not build Overview on it |

**Recommendation:** keep `/reporting` for live KPI/dashboard reads (least churn; the new Overview lives at
`GET /api/v1/reporting/agency-overview`), reserve `/reports` for generated documents, and **resolve the
two-owner collision by moving financial's reporting-read routes out of `/reporting`** — either to
`/financial/*` or (preferred, and it advances WS F) by having the reporting aggregator read financial via
the `KPIReader` port instead of financial registering routes under another module's namespace. This is a
WS D ("one tree per module" / plane taxonomy) item and should be tracked there; the Overview work will
naturally pull the financial metrics behind the port.

---

## 8. Engagements/mandates stay first-class on Overview

**Concern addressed:** engagements (management **mandates**) must NOT disappear from the agency view — they
are core agency KPIs. The earlier recon correctly noted that engagements are *not* the leasing pipeline
(prospects/viewings), but that is a separate point: the **mandate portfolio** absolutely belongs on
Overview.

The `engagement` module already exposes what's needed: `EngagementType` = **rental / sales / tax**, and
`EngagementStatistics{ Total, ByType, ByTypeAndStatus }` plus `ExpiringSoon`. Overview gains a dedicated
**"Mandates" block**:

- Active mandates total + **breakdown by type** (rental / sales / tax) — from `EngagementStatistics.ByType`.
- Mandates **expiring soon** (renewal risk) — from `ExpiringSoon`.
- New / recently-signed mandates (optional) — from engagement events.

This reads engagement via a read-port (the KPIReader pattern), keeping Overview port-based. The leasing
pipeline block (prospects/viewings/applications/move-ins) stays sourced from the rental prospect pipeline —
the two blocks are complementary, not duplicative.

---

## 9. Prospect generalized to any engagement type (not rental-only)

**Concern addressed:** today a `Prospect` lives in `rental/domain` and is implicitly a *rental* prospect —
it has **no engagement reference** (confirmed: no `engagement_id`/`EngagementType` on the aggregate). Long
term a prospect could pursue a **sales** engagement (or tax), not just a lease.

**Proposed direction:** give the prospect an **engagement-type dimension** so the pre-deal pipeline is
generic:

- Add an `EngagementType` (rental / sales / …) — and, where applicable, a target engagement/property
  reference — to the prospect, defaulting to `rental` for back-compat. The prospect's *outcome* then
  branches by type: an approved **rental** prospect starts a **New Lease** (Feature 2 flow B); an approved
  **sales** prospect would start the corresponding sales workflow.
- Keep prospects self-contained (per Feature 2) — the engagement-type is a classification, not a coupling
  into the sales module's internals.
- The prospect→renter conversion (Feature 2 §4.2) is then specifically the *rental* branch; other engagement
  types get their own conversion outcome. This keeps "renter is a role acquired via a (rental) lease" intact
  while the *pipeline* becomes reusable across engagement types.

**LeaseParty vs Party — clarification (per your note):** `LeaseParty` was introduced for **multiple renters
in a unit** (co-renters/guarantors on one lease) and stays exactly that — the join of parties to a *lease*
with a role. The universal **`Party`** (§10) is the identity master. So: `Party` = who someone is;
`LeaseParty` = a party's role *on a specific lease*. After §10, `LeaseParty` references `PartyID` (in the
renter/co-renter/guarantor role) instead of `RenterID` — which is why doing Party before finalizing
LeaseParty avoids reworking it twice.

---

## 10. `Party` as a universal identity master (renter / owner / vendor / contractor)

**Direction (per your note): extend Party beyond renters.** Four aggregates today carry overlapping
identity data (name, individual/organization, email, phone, address, registration number):

| Aggregate | Module | Becomes |
|---|---|---|
| `Renter` | rental | a **renter role/profile** on a Party |
| `Owner` | owner | an **owner role/profile** on a Party |
| `Vendor` | financial | a **vendor role/profile** on a Party |
| `Contractor` | maintenance | a **contractor role/profile** on a Party |

**Target model:** a `party` identity module owns `Party` (type = Individual | Organization) + shared
contact/identity data. Each module keeps its **role-specific** data (owner commission %, vendor kind,
contractor specialties, renter classification) in its own table, now referencing `party_id`. A real person
who is both an owner and a renter is **one Party** with two role-profiles — eliminating the duplicate/orphan
identities the consolidation set out to fix, and enabling "everything about this person" views.

**Ties to the re-org:** this is the identity backbone WS H (identity grouping: auth+user+tenant) will want,
and it gives `LeaseParty` (§9) a real `PartyID`. It's the deepest change here — see §6.1 for the staged
migration and the full-vs-incremental trade-off. Recommended **after** the additive Home work so visible
value isn't blocked by a 4-module identity migration.
