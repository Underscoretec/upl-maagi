# Dashboard Positioning & Financial Operations — Review & Recommendations

**Status:** Review — recommendations for adoption, not yet scheduled.
**Source:** *PMS Dashboard Positioning — Detailed Companion* (companion to "PMS Dashboards
and Financial Operations Proposal", Sept 2026) — a MAAGI-specific workflow/positioning
blueprint for the six core screens and the finance sub-workspaces.
**Purpose:** assess what to fold into the current design, ranked by impact, each tied to a
concrete current-state fact (pain surfaced, backlog item, or code anchor).

## Revision History

| Date | Version | Change |
|------|---------|--------|
| 2026-10-16 | 0.4 | Review feedback on §11 nav: Leases stay under Leasing (not Portfolio); dropped the "Units" item (keep Prospects · Leases · Renters); added **Sales · Vente** (placeholder) and **Tax · Fiscalité** (agency-managed owner tax) as top-level service lines; Insights is permission-gated (owner-first). Added the **Alignment with the existing backlog** section. |
| 2026-10-16 | 0.3 | Fixed broken references — replaced memory-slug `[[wiki-links]]` with real in-repo relative links (all verified to resolve). Expanded §11 with the full recommended top-level navigation (EN/FR), the Collections/Payment Center sub-tabs, and the changes-from-current-nav. |
| 2026-10-16 | 0.2 | **Completed coverage — the companion is 40 pages, not 20.** Added recommendations 9–11 for the second half: the prospect-to-renter lifecycle + party-identity model (§20–25, A12), the terminology/bilingual guardrails (Appendix A), and the canonical finance IA / menu placement (Decision summary, p27). |
| 2026-10-16 | 0.1 | Initial review of the Dashboard Positioning companion (first 20 pages). Ranked 8 recommendations with reasoning + current-state anchors; "already aligned" list; suggested sequencing. |

## What the source proposes

A positioning blueprint for six core screens — **Agency Overview**, **Financial Control
Center** (Centre de contrôle financier), **Encaissements** (incoming money), **Centre de
paiement** (owner/vendor outflows), **Business Performance**, **My Work** — plus the finance
sub-workspaces (Suivi & délais, Rapprochement, Impayés, Relevés, Grand livre). The **second
half (§20–25, A12)** adds the full **prospect-to-renter lifecycle and party-identity model**;
**Appendix A** carries the English UI mockups plus terminology/bilingual guardrails and a
decision summary with recommended menu placement. Its three load-bearing principles:
1. **Collections ≠ agency revenue** — rent/deposits/owner funds are client funds/liabilities
   until an accounting event makes an amount agency revenue.
2. **One primary job per screen, with context-carrying drill-downs** — every aggregate/
   exception opens the responsible workspace pre-filtered (period, tenant, status, records,
   return path); screens must not become competing top-level modules.
3. **Least-privilege financial visibility** — navigation is presentation; authorization is
   enforced in the API/DB; a role sees only what its job needs.

## Recommendations (ranked by impact)

### 1. Collections ≠ revenue — rename + split the financial surfaces · **highest**
**Adopt:** split **Financial Cycle / Cycle financier** (current-month cash movement) from
**Business Performance** (agency-earned commissions/fees, multi-period); rename any "revenue"
KPI that includes rent collected for owners (the companion's NAMING + ACCOUNTING RULE).
**Why:** this is exactly the *"Trust cash held = 230M looks wrong"* confusion raised in the
field — a surface conflated collections with agency money. The ledger already models this
(renter/owner funds are liabilities until the accounting event), so the fix is presentation +
naming, not accounting. The companion's own mockups already apply it (Overview shows "Cycle
financier"; Performance shows "Revenus agence" with collections/owner funds explicitly
excluded) — adopt it in the live surfaces. See the
[invoice-first architecture](../../architecture/invoice-first-architecture.md) and `BACKLOG.md`
§Invoice-first.

### 2. Unified "Relevés / Statements" workspace — versioned ledger snapshots · **high**
**Adopt:** one generate→validate→approve→distribute workspace for renter + owner statements;
each delivered statement an immutable, versioned snapshot at an explicit cutoff, with
coherence checks (`closing = opening + debits − credits`); delivered documents never silently
changed.
**Why:** concrete realization of `BACKLOG.md` **B-statements-generalization** *and* the
cumulative-statement direction already started (the renter avis is a per-period document; the
statement is the running account). Resolves the renter-statement-vs-invoice confusion and the
"no place to see the renter's remaining balance" gap. See
[renter-statement on-demand generation](invoice-first/renter-statement-on-demand-generation.md)
and the [avis template notes](templates/avis-credit-carried-forward-line.md).

### 3. Incoming vs outgoing separation + Reçu→Compensé disbursement gate · **high**
**Adopt:** Encaissements owns incoming (receipt→custody→allocation→match→clear); Centre de
paiement owns outgoing; **only Compensé/Cleared funds feed owner/vendor payout eligibility**;
a "Suivi & délais" custody tab so no incoming money is invisible between teams.
**Why:** the correct, auditable trust-accounting model for *when* held funds become
disbursable — pairs with the deposit-return/owner-payout and owner-disbursement work already
in the system.

### 4. Context-carrying drill-downs + strict workspace boundaries · **high leverage, lower cost**
**Adopt:** every KPI/exception opens the responsible workspace pre-filtered by
period/tenant/status/records with a return path (companion DESIGN RULE + SHARED RULE); each
screen keeps one primary job per the "definitive main-screen catalog" ("must not become …").
**Why:** cheap, high-return discipline that stops the finance screens drifting into
overlapping dashboards. Enforceable as a convention now.

### 5. Role-aware landing + least-privilege financial-visibility matrix · **medium, cheap now**
**Adopt:** role-based default landing ("the best landing page is where that role makes its next
decision, not the one with the most KPIs") + the visibility matrix (a leasing/property agent
sees *"renter paid"*, never agency totals, commissions, or payout exposure). Suggested backend
grants: `financial_control.view`, `collections.view`, `reconciliation.manage`,
`financial_close.manage`, `disbursements.prepare/approve`, `agency_financials.view`.
**Why:** Casbin is now enforcing by default (see
[authorization architecture](../../architecture/authorization.md)) and the permission vocabulary
exists, so this is largely configuration — and it closes gaps already catalogued in the
[permission matrix](home-and-leasing/permission-matrix.md) (the unscoped `financial:read`
over-grant on ~75 owner roles; portal per-party isolation).

### 6. "My Work / Mon travail" personal workspace · **medium — already roadmap**
**Adopt:** a personal daily plan (tasks, agenda, cases, scoped activity), financial values
shown only for an assigned case; the recommended mobile/small-screen default.
**Why:** already the Home & Leasing demand-driver
([home-and-leasing-consolidation-proposal](./home-and-leasing/home-and-leasing-consolidation-proposal.md));
building it pulls the hub read-ports into existence
(helps re-org WS F→G). The companion gives a finished spec.

### 7. Business Performance = true agency economics; fix owner-revenue data-flow (#254) · **medium**
**Adopt:** build the leadership view on commission revenue/margin/trends, not collections.
**Why:** blocked by the **`monthly_revenue` hardcoded 0** bug (#254,
`property_service.go:918`, in `BACKLOG.md §A`) — that's the data prerequisite. Build on the
commission ledger legs invoice-first now posts, not on gross collections.

### 8. Complete ledger `source_id` stamping — deliver the Grand livre's source traceability · **small**
**Adopt:** the companion positions the ledger as immutable + source-linked + reversal-only;
make the drill-to-source actually work.
**Why:** the "source link" column is the `source_id` the Alt-B `LedgerProjector.newEntry`
currently drops (the write-path fix noted in `BACKLOG.md §A` "Ledger entries missing
`source_id`"). Fixing the write path populates the traceability the Grand livre view promises.

### 9. Prospect-to-renter as a durable engagement lifecycle + party identity · **high, strategic**
**Adopt:** §20–25 model the pipeline explicitly — prospect **party** → **engagement**
(workflow container; one prospect → many engagements → many candidate units) → visit →
application → vetting → owner decision → lease candidate; a prospect is a *party* that may
later **acquire the renter role on the same underlying record** (no duplicate person). Plus the
state machines (§21–22) with explicit commands + guards, the **DEBT RULE** (terminate the lease
but keep the renter account + debt open until resolved/written off), lease-activation timing
(signed ≠ financially-ready ≠ delivered ≠ active; auto-activate at the effective timestamp when
guards pass), **Temporal only for durable timers** (expiry/reminders/multi-step), and
**stricter permissions + retention on sensitive vetting data** (identity docs, income evidence,
risk findings).
**Why:** prospect→renter conversion and PATCH-on-action prospects already shipped — but the
**party-identity** piece ("same party acquires the renter role; avoid duplicate records") is
exactly what's **deferred** today: the party master is parked in favour of portal-level
isolation (see [portal party isolation](../architecture/authz/portal-party-isolation.md) and
re-org WS H in
[re-org/IMPLEMENTATION-PROGRESS](../architecture/re-org/IMPLEMENTATION-PROGRESS.md)). This is the
strongest argument to revisit the party master, at least for the prospect↔renter identity link.
The DEBT RULE maps to move-out/deposit-return + arrears (see
[deposit final settlement](ledger/deposit-application-final-settlement-statement.md)); activation
timing to the confirmed [lease activation flow](home-and-leasing/lease-activation-flow-design.md);
Temporal scoping to the gated pilot
([Temporal orchestration](../../architecture/temporal-workflow-orchestration.md)); vetting privacy
to the shipped sensitive-data protection + `vetting.view/manage` scopes.

### 10. Terminology & bilingual guardrails · **small, high-clarity**
**Adopt:** Appendix A's naming guardrail — **"Collections" for Encaissements** (incoming) and
reserve **"Payment Center" for outgoing** owner/vendor payments — and the **BILINGUAL RULE**:
language is a *presentation* concern only; workflow states, permissions, accounting events,
identifiers and audit records stay language-neutral with stable internal codes.
**Why:** reinforces recommendation #1 (collections≠revenue) and directly governs the in-flight
i18n sweep (batches 3–6) and the avis/statement labeling done this session — translate the
presentation, never the internal `document_type`/status/permission codes. Validates the
existing EN/FR enhanced-locale approach.

### 11. Canonical finance IA / menu placement · **medium**
**Adopt:** the companion's Decision-summary menu (p27) + the English/French mapping (Appendix A,
p28) as the target navigation contract. The guiding rule: **top-level items are destinations with
one primary job; alternate projections of the same records are internal tabs, never new top-level
modules** (ties to recommendation #4).

#### Recommended top-level navigation (EN · FR)

| Group | Items (EN · FR) |
|---|---|
| **Home · Accueil** | Agency Overview · Vue d'ensemble — ·  My Work · Mon travail |
| **Portfolio · Portefeuille** | Owners · Propriétaires — ·  Properties · Biens — ·  Mandates · Mandats |
| **Leasing · Location** | Prospects · Prospects — ·  Leases · Baux — ·  Renters · Locataires |
| **Sales · Vente** | *(placeholder — reserve the slot; see note)* |
| **Tax · Fiscalité** | *(agency-managed owner tax; see note)* |
| **Finance · Finances** | Control Center · Centre de contrôle — ·  Collections · Encaissements — ·  Arrears · Impayés — ·  Payment Center · Centre de paiement — ·  Statements · Relevés — ·  General Ledger · Grand livre — ·  Expenses · Dépenses |
| **Insights · Pilotage** | Portfolio Performance · Performance du portefeuille — ·  Financial Performance · Performance financière — ·  Reports · Rapports *(permission-gated; see note)* |
| **Operations · Opérations** | Maintenance · Maintenance — ·  Move-ins / Move-outs · Entrées / sorties |
| **Settings · Paramètres** | Settings · Paramètres |

#### Service lines and cross-cutting groups

The agency offers three **service lines** — **Leasing/Rental** (the mature one), **Sales · Vente**
and **Tax · Fiscalité** — while **Finance**, **Insights** and **Operations** are **cross-cutting**
(they serve all service lines). Corrections from the companion's menu, per review feedback:

- **Leases stay under Leasing** (with Prospects and Renters), not Portfolio. Portfolio holds the
  standing assets/parties: Owners, Properties, Mandates.
- **No "Units" item** — it added no distinct job over Properties; keep the current Leasing triplet
  **Prospects · Leases · Renters**.

> **Status (2026-10-16) — the live nav already conforms; Portfolio & Leasing do NOT change.** The two
> bullets above were corrections to the external *companion* proposal, not to the current app. The live
> `StableEnhancedNavigation` already has **Leasing = Prospects · Leases · Renters** (no Units) and
> **Portfolio = Owners · Properties · Engagements** — "Engagements" is the owner-mandate/agreement
> concept this table labels "Mandates" (and it covers tax engagements, so the broader label is kept).
> **User decision: leave Portfolio and Leasing exactly as shipped** (including the "Engagements"
> label). There is **no pending Portfolio/Leasing reshuffle.** See [[project_dashboard_nav_portfolio_leasing_unchanged]].
- **Sales · Vente** — add as a top-level service line, **placeholder for now** (reserve the slot; a
  stub screen until the sales offering is built out). Lower priority than Rental.
- **Tax · Fiscalité** — add as a top-level service line. This is **agency-managed owner tax**: an
  owner delegates their quarterly tax payments to the agency, funded either from **rental proceeds
  held** or from **funds the owner provides**. The foundation already exists (the `tax` module +
  the `engagement` `EngagementTypeTax` mandate). It connects to **Payment Center** (the outgoing tax
  payment execution) and **Finance** (funding source + ledger). Lower priority than Rental, but a
  **core service**, not a placeholder.
- **Insights is permission-gated** — it is **not** shown to roles without the grant (don't tease
  inaccessible navigation). The **property owner is the first consumer**, scoped to *their own*
  portfolio (the OWNER_PORTAL view); agency leadership/finance get the agency-wide version with the
  grant; operational roles (leasing/property/maintenance/collections agents) **do not see the
  option at all**. This is the nav-level expression of recommendations #5 and #7.

#### Finance sub-tabs (internal — not top-level)

- **Collections · Encaissements** → All · Tous · — Tracking & Delays · Suivi & délais · — Reconciliation · Rapprochement · — Partials · Partiels · — Anomalies · Anomalies · — Import History · Historique d'import.
- **Payment Center · Centre de paiement** → Payables · À payer · — Owners · Propriétaires · — Vendors · Fournisseurs · — Batches · Lots · — Approvals · Approbations · — Blocked · Bloqués · — History · Historique.

#### Changes from the current navigation (what moves)

- **Reconciliation / Rapprochement** becomes a **tab inside Collections**, not a top-level Finance
  item — it is a projection of incoming receipts, not a separate source of truth.
- **Reversements / owner payouts** fold into **Payment Center** (the single outgoing-money
  destination); **Refunds** likewise execute there.
- **Business / Agency Performance** moves **out of Finance into Insights** (recommendation #7) so
  Finance stays the current-month control cockpit and leadership economics live separately.
- **Collections ≠ Payment Center**: the incoming vs outgoing split (recommendation #3) is the IA's
  backbone — never a single "Payments" node that mixes both.
- **Statements** and **General Ledger** are first-class Finance destinations (not buried under a
  reconciliation or reports menu).

**Bilingual guardrail (recommendation #10):** the labels above are presentation only; route paths,
permission slugs and internal codes stay language-neutral and stable across EN/FR.

**Why:** a concrete target information architecture that aligns with re-org **WS D** (HTTP
structure / nav) and the home-and-leasing nav consolidation; adopting it as the finance-nav
contract keeps every screen one-job-each and stops the finance menu drifting back into overlapping
modules.

## Already aligned — do not rebuild
Immutable/reversal-only ledger (IF-14 idempotency indexes), invoice-first charge/collection
legs, P0.3 + IF-1 reconciliation, the 7-profile role-aware UI shell, the avis-as-numbered-
document model. The companion validates these.

## Suggested sequencing
1. **#1 (naming/split) + #10 (terminology/bilingual) + #8 (source_id write-path)** — small; fix active confusion/correctness.
2. **#5 (visibility matrix)** — cheap now that Casbin enforces; closes real least-privilege gaps.
3. **#11 (finance IA / menu)** — settle the nav contract before larger surface work.
4. **#2 (statements workspace)** — the active thread; folds in the cumulative-statement work.
5. **#3, #7, #6** — larger; feed off the above.
6. **#9 (prospect lifecycle + party identity)** — largest/strategic; the trigger to revisit the deferred party master.

## Alignment with the existing backlog

**Guiding principle: thread these into the efforts already tracked — do NOT open a parallel
"dashboard" epic.** Most recommendations map onto existing `BACKLOG.md`/re-org/home-and-leasing
work; a few are net-new. This review is the *design rationale* the backlog rows point to.

| # | Recommendation | Existing backlog / effort | Alignment action |
|---|---|---|---|
| 1 | Collections ≠ revenue (naming/split) | — (relates to invoice-first trust-accounting) | **New** §A entry — small FE naming + surface split |
| 2 | Statements workspace | §A **B-statements-generalization** | Adopt Option B there; link this review as rationale |
| 3 | Incoming/outgoing + Reçu→Compensé gate | **Payment Center disbursements Phase 3/4**; deposit-return settlement | Annotate those rows with the clearance-state gate |
| 4 | Context drill-downs + workspace boundaries | — (UX principle) | Transcribe the screen-contract table into finance design notes; convention, not a ticket |
| 5 | Visibility matrix | §A authz gaps + `home-and-leasing/permission-matrix.md` | Fold the matrix + suggested grants into that work |
| 6 | My Work | **Home & Leasing** (in progress) | Already on the roadmap; use the companion's spec |
| 7 | Business Performance (owner economics) | §A **owner-revenue data-flow #254** | Link #254 as the data prerequisite |
| 8 | Ledger `source_id` | §A **Ledger entries missing `source_id`** (reframed this session) | Done — this is the write-path fix |
| 9 | Prospect lifecycle + party identity | **Party master DEFERRED** (portal-party-isolation shipped); prospect→renter + PATCH-on-action (shipped) | **New** strategic entry — revisit the party master for the prospect↔renter identity link |
| 10 | Terminology / bilingual | §A **i18n FE sweep** | Add the naming guardrail to that effort |
| 11 | Finance IA / nav (+ Sales, Tax) | re-org **WS D** (HTTP/nav); `tax` module + `EngagementTypeTax` foundation | Annotate WS D; **new** entries for the Sales placeholder + the Tax service-line surfacing |

**Net-new backlog entries to create:** #1 (naming/split), #9 (party-identity revisit), and #11's
**Sales placeholder** + **Tax service-line surfacing**. Everything else annotates an existing row or
effort and points back here for rationale.

**Also worth transcribing:** the companion's six-screen catalog + workspace-boundary table (owns /
does not own / key handoff) belongs in the finance module's design notes as the canonical screen
contract (recommendation #4).
