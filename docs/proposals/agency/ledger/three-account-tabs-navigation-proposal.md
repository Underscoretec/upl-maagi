# Three-Account-Tabs Navigation & Cross-Links (Audit-Ledger Model)

## Revision History

| Date       | Version | Change |
|------------|---------|--------|
| 2026-05-22 | 1.0     | Initial proposal — captures the conceptual model of the three ledger tabs (Renter, Owner, Agency), how they relate to the Payment Center / Expenses / Statements surfaces, and sketches the cross-link wiring. |
| 2026-05-22 | 1.1     | Adopt **Alternative B (audit-ledger model)** after review: the Account Ledger is positioned as a read/explore/audit surface, **not** an operational write spine. Removed per-tab write CTAs (former §4.3) and the `?action=…` Payment Center deep-link route. Cross-links are one-way (ledger row → source surface), not bidirectional. Fixed terminology: `Renter` (not `Tenant`, to avoid confusion with the multi-tenant organization concept). Added §3.5 noting that Payment Center + Aperçu Financier are currently broken (zero KPIs despite imported data) and must be fixed independently of this work. |
| 2026-05-22 | 1.2     | Four scope additions after review: (A) Payment Center batch-payouts UX improvements and auto-statement generation when a batch completes (new §4.6). (B) French tab name proposals added to §4.1. (C) New §3.6 documenting the data flow from ledger entries to receipts / invoices / owner statements, with explicit gap list (expense approval visibility, owner-borne vs agency-borne expense disambiguation, expense→statement cross-link, batch→statement auto-trigger). (D) Payment Center fixes and Aperçu Financier fixes promoted from out-of-scope to in-scope as P0a / P0b — they are pre-requisites the audit-ledger model depends on. §6 sequencing updated; §8 trimmed. |
| 2026-05-22 | 1.3     | Closed the §7 open questions: (1) Agency period default = month-to-date, plus new §4.8 promising a shared rich-filter component for all three tabs. (2) Cross-tenant agency view confirmed strictly per-tenant. (3) Owner statement scope expanded — `owner_account_statement_modern.hbs` (the agency-side template, distinct from the owner-portal proposal) requires per-property × per-tenant rows, arrears, months recovered, security deposits, previous balance carry-forward, and a remittance block. New §4.9 lays out the gap and recommends computing the template payload on-the-fly from `financial.ledger_entries` + `rental.*` rather than expanding `OwnerStatement`. (4) Mobile confirmed out of scope. Added new §4.10 fixing the Payment Center title collision (it shares `financial.dashboard.title` keys with Financial Overview today). §6 sequencing updated; §7 rewritten as Resolved Decisions. |
| 2026-05-22 | 1.4     | Two corrections from review against a real generated statement PDF: (a) §4.9 substantially trimmed — the per-property × per-tenant breakdown, arrears, recovered months, charges, expense block, previous-balance carry-forward and recap are **all already implemented**. The only real gaps are (i) the **actively-managed-properties filter** (PDF currently includes properties with all-zero rows) and (ii) the **remittance block fields** (method / bank / reference / payment_date) which should be sourced from the batch payout that produced the period's net. P9 shrinks from 4 d to 1.5 d as a result. (b) §4.8 expanded — formalised as a backend API contract modelled on the existing `GetAccountLedgerFiltered` endpoint (`account_handler.go:906`); pagination, filter shape, validation, error codes, and URL/API mirroring all explicit. New §5.6 documents the contract; §6 P10 effort adjusted (3 d → 2.5 d since the contract template already exists). |
| 2026-05-22 | 1.5     | Two refinements from review: (a) §4.9.1 — "actively managed" precisely defined as **properties with at least one `Lease.Status='active'` rental engagement** (using existing `LeaseStatus` enum, not `PropertyStatus`). The optional `?include_empty=false` flag is reframed as "exclude properties with zero active renters" (a stricter sub-filter on the same dimension). (b) §4.8 + §5.6 filter set extended with three search-friendly fields: **`status`** (account status — `RenterAccountStatus` on the renter tab, `OwnerAccountStatus` on the owner tab; not applicable to agency), **`property_code`** (case-insensitive partial match on the human-friendly P-XXXXX identifier), **`renter_code`** (case-insensitive partial match on the renter's human code). These match the natural ways an operator searches today ("show me all overdue renters", "find property P-M9K3Y", "what's renter R-AB12 up to"). P10 effort unchanged — these are additive query params on top of the existing filter infrastructure. |

---

## 1. Context

The financial module ships three account types backed by a single double-entry ledger:

| Tab | Whose money | Question the user is answering |
|-----|-------------|--------------------------------|
| **Renter accounts** (`financial.renter_accounts`, 1 per lease) | Renter's obligation to the agency | "Does Renter X owe rent? When did they last pay?" |
| **Owner accounts** (`financial.owner_accounts`, 1 per owner) | Agency's debt to each owner (trust position) | "How much do we owe Owner Y right now? What was disbursed last period?" |
| **Agency account** (`financial.agency_accounts`, 1 per agency) | Agency's own cash + commission P&L | "How much commission did we earn this month? What's our net cash position?" |

Every rent collection writes to all three at once (renter charge + renter payment + owner credit + agency commission). Every disbursement writes to owner debit + agency cash debit. The tabs are **not** independent systems — they are three audiences asking different questions of one ledger.

> **Terminology note.** This document uses `Renter` throughout. We deliberately avoid `Tenant` to prevent collision with the multi-tenant organization model.

Today the three are presented as plain tabs labelled with the technical account type, and the connection between them and the surrounding surfaces (Payment Center, Expenses, Owner Statement) is implicit. Users have to know the model to navigate it.

This proposal:

1. Restates the mental model in user-facing terms.
2. Positions the ledger as a **read / explore / audit surface** — not the place where write actions live (Alternative B, see §3.5 for the alternative considered and rejected).
3. Specifies the one-way cross-links from ledger rows out to source surfaces.
4. Lays out the wiring required so the work can be sequenced.

## 2. Mental model — what each tab is for

| Tab | Plain-English framing | Primary user |
|-----|----------------------|--------------|
| Renter accounts | **Consumer ledger** — one scorecard per renter | Property manager chasing arrears |
| Owner accounts | **Trust ledger** — what the agency holds on each owner's behalf | Owner-relations / accountant |
| Agency account | **P&L ledger** — agency's own cash and earnings | Agency principal / finance lead |

Renaming the tab headers to express this is the cheapest possible quality bump. The technical labels (`renter`/`owner`/`agency`) stay in the URL and data; the human labels go in the UI chrome.

The intent here is explicit: these tabs are where users come to **understand** the financial state, **reconcile** discrepancies, and **audit** a specific entity's history. They are not where users come to record new payments or expenses — those workflows live on the entity surfaces (see §3).

## 3. How the three tabs relate to the rest of the financial surfaces

```
   Lease / Renter      Owner detail          Expenses
   detail              "Initiate payout"    "Log expense"
   "Record rent              │                "Pay vendor"
    payment"           Payment Center                │
        │              "Batch payouts"               │
        │              "Vendor batch"                │
        │              "Refund renter"               │
        ▼                     ▼                      ▼
   ────────────────────── writes ──────────────────────
                            │
                            ▼
   ┌──────────────────────────────────────────────────┐
   │  Grand livre des comptes  (READ-ONLY audit)      │
   │  ┌────────────┐  ┌────────────┐  ┌────────────┐  │
   │  │  Renter    │  │   Owner    │  │  Agency    │  │
   │  │  ledgers   │  │  trust     │  │  cash+P&L  │  │
   │  └─────┬──────┘  └─────┬──────┘  └─────┬──────┘  │
   │        │ one-way deep-link             │         │
   └────────┼───────────────┼───────────────┼─────────┘
            ▼               ▼               ▼
       (Renter         (Owner Statement   (Expense
        / Lease         PDF, Owner          detail,
        detail)         detail)             Lease detail)
```

| Surface | Role |
|---------|------|
| **Account Ledger (3 tabs)** | Read-only audit / reconciliation / explore. No write CTAs. |
| Renter / lease detail | Where rent payments are recorded |
| Owner detail | Where single-owner payouts are initiated |
| Payment Center (`Centre de Paiement`) | Outbound flows only: batch owner payouts, vendor batches, renter refunds |
| Expenses (`Dépenses`) | Where operating costs are entered (posts to agency cash; optionally owner debit) |
| Owner Statement (`Relevés`) | Date-windowed slice of Owner tab, rendered as PDF deliverable |
| Vendors directory (`Fournisseurs`) | Reference data feeding expense entries |
| Tax Center (`Centre fiscal`) | Property-tax accounts with their own ledger — stays parallel |
| Aperçu Financier | Executive dashboard / daily-driver homepage for finance role |

The ledger never originates a write; it always **reflects** one. Click-through from a ledger row goes one way: to the source surface that created it.

### 3.1 Why this shape (Alternative B)

Two models were on the table:

| | A: Ledger-spine | **B: Audit-ledger (chosen)** |
|---|---|---|
| Daily driver | Account Ledger | Aperçu Financier + entity pages |
| Ledger has primary write CTAs? | Yes (Record / Initiate / Log) | No — read-only |
| Payment Center scope | Narrowed to batch payouts | Unchanged outbound scope |
| Refactor cost | Medium | Low |
| Risk of "where do I record X?" | Medium — two competing answers | Low — entity page is the answer |

We chose B because Payment Center and Aperçu Financier are not currently reliable enough to act as anchor surfaces, and the ledger work already pays off as an audit tool. Promoting the ledger to operational spine before the other surfaces stabilise would be premature.

### 3.2 In-scope pre-requisites: Payment Center & Aperçu Financier

The screenshot taken on 2026-05-22 shows the Payment Center (`Centre de Paiement`) rendering all-zero KPIs despite 7,207 imported rent payments and 2,266 imported disbursements in the KCRA tenant. The period filter defaults to "Janvier 2026" (a forward-looking month), and the aggregations may not be wired to the new transaction / ledger tables. Aperçu Financier likely has the same gap.

The audit-ledger model **depends on** both surfaces being reliable — Aperçu Financier as the daily-driver homepage, and Payment Center as the place owner payouts originate. Without them, the cross-link from the Owner tab → Payment Center dead-ends on a broken dashboard, and the user has no consistent overview surface to land on.

These fixes are therefore brought into scope as **P0a** and **P0b** in §6, ahead of the ledger renaming and cross-link work.

| Pre-req | What's broken | Fix scope |
|---------|--------------|-----------|
| **P0a — Payment Center hookup** | KPIs (Loyers totaux perçus, Commissions Totales, Dépenses totales, Revenu net) all read 0. Period filter defaults to the current calendar month with no historical data option. Aggregation queries don't appear to read from the post-Alt-B `financial.transactions` and `financial.ledger_entries` tables. | Re-point the KPI queries at the canonical ledger; default the period filter to a meaningful window (last completed month + month-to-date); show all-time view as a fallback when current period is empty. |
| **P0b — Aperçu Financier hookup** | Same broken-KPI pattern; not yet inspected in detail. | Inventory which KPIs are wrong, re-point queries at the ledger, verify period defaults. |
| **P0c — Batch payouts UX (Payment Center)** | The batch-payout flow exists but has no clear status feedback during a long run, no per-owner inclusion/exclusion preview, no rerun / partial-retry on failure, and no auto-statement trigger on completion. | See §4.6. |

### 3.3 The document chain: how ledger entries reach receipts, invoices, statements

A user-visible question that surfaced in review: "when I enter an expense, where does it show up downstream?" Today three customer-facing documents are produced. They each pull from a different slice of the data:

| Document | Audience | Source today | Includes expenses? |
|---|---|---|---|
| **Renter invoice** (`invoice.go`, recurring schedule) | Renter | Lease rent schedule | No — rent + scheduled fees only |
| **Renter receipt** (`receipt_generator_adapter.go`) | Renter | The `Payment` record after rent is recorded | No — "you paid X for month Y" |
| **Owner statement** (`owner_statement_service.go`) | Owner | `RentalIncomes` (per property) + `OwnerExpenses` (approved only) + `Adjustments`. `TotalExpenses` scalar is overridden by `ledgerRepo.SumOwnerExpensesByPeriod` for authoritativeness. | **Yes** — both as line items in the breakdown table AND as the authoritative total |

So expenses **only** appear on the owner statement. The flow when an owner-borne expense is recorded:

```
Expenses page → record expense
  ├─► owner.owner_expenses row (OwnerID, IsApproved=false by default)
  └─► financial.ledger_entries (owner trust debit + agency cash credit)

…manager approves the expense…
  └─► owner_expenses.IsApproved = true

Statement generation for owner Y, period P:
  ├─► GetExpensesByPeriod(ownerY, P)        → line items for the PDF breakdown
  └─► SumOwnerExpensesByPeriod(ledger, P)   → authoritative TotalExpenses scalar
  Net amount = Gross rent − Commission − TotalExpenses − Tax
```

**Gaps surfaced during review (addressed by this proposal — see §4.7):**

1. **Expense approval is invisible from the ledger.** An unapproved expense is filtered out of `AddExpense` (statement service line 708), so a user looking at the Owner tab sees the ledger debit but the statement won't show it. The Owner tab metadata needs to surface approval status, and ideally allow approval from the row.
2. **Owner-borne vs agency-borne expenses are not disambiguated visually.** Both can land in `owner_expenses`. The right disambiguator is the ledger debit pattern (owner trust account vs agency cash). Statement generation should filter strictly on owner-trust-account debits so agency operating costs don't leak onto owner statements.
3. **No `expense → statement period` cross-link.** Clicking an expense on the Owner tab today doesn't tell the user which statement period it will land on (or has already landed on).
4. **No auto-statement on batch payout completion.** Covered by §4.6.
5. **Receipts and invoices are silent about commission and expenses by design** — confirming this is intentional in the proposal so future "why doesn't expense X appear on receipt Y?" questions have a written answer.

## 4. Concrete recommendations

### 4.1 Reposition the tabs around the user, not the schema

Rename the three tab headers and add a one-line subtitle on each tab body.

**English:**

| Today | Proposed header | Subtitle |
|-------|----------------|----------|
| Renter accounts | Renter ledgers | What each renter owes and has paid |
| Owner accounts | Owner trust ledgers | What the agency holds on each owner's behalf |
| Agency account | Agency cash & P&L | Commissions earned and operating cash flow |

**French:**

| Aujourd'hui | Nouveau libellé | Sous-titre |
|-------------|-----------------|------------|
| Comptes locataires | Comptes locataires | Ce que chaque locataire doit et a payé |
| Comptes propriétaires | Comptes propriétaires (fiducie) | Ce que l'agence détient pour le compte de chaque propriétaire |
| Compte agence | Trésorerie & résultat agence | Commissions perçues et flux opérationnels |

URL slugs (`?tab=renter|owner|agency`) and the underlying account-type discriminator stay unchanged — pure presentation change. "Fiducie" makes the trust nature of the owner accounts explicit; "Trésorerie & résultat" reads better than "Caisse & P&L" for a French-speaking finance lead.

### 4.2 One-way cross-links from ledger rows to source surfaces

The audit-ledger model means clicks always flow **out** of the ledger to the surface that originated the entry. There are no inbound CTAs from action surfaces back into the ledger (those exist via the sidebar entry; we don't need to duplicate them).

| From | Click target | Goes to | Pre-filter |
|------|--------------|---------|-----------|
| Renter row | "Open lease" | Lease detail | this lease ID |
| Renter row | "View owner side" | Owner tab | counterparty = this lease's owner |
| Owner row | "Generate statement" | `Relevés` (`financial-statements`) | `owner=Y`, current period |
| Owner row | "View commissions" | Agency tab | filter source_id matching this owner's rent collections |
| Owner row | "Open owner profile" | Owner detail | this owner ID |
| Agency `vendor_payment` row | "Open expense" | Expenses detail | this expense ID (via `source_id`) |
| Agency `rent_collection` row | "View owner credit" | Owner tab | counterparty = owner |
| Any tab row | "View transaction" | (modal) | all 2/4 legs of the originating transaction |

These are `router.push({ name: …, query: { … } })` calls. The store + endpoints already support most filters; a few need new query params (Owner tab: `counterpartySourceId`; Agency tab: `ownerCounterpartyId`).

Notably **absent**: any CTA that opens a "record payment" or "log expense" modal directly. Those workflows stay on the entity surfaces. The ledger row, at most, deep-links to the entity page where the action can be initiated.

### 4.3 Promote the Owner Statement onto the Owner row

The sidebar entry `Relevés` stays (canonical place to bulk-generate statements). In addition, expose a per-row "Generate statement" button on each Owner card; click → land in `Relevés` with `owner=Y` and `period=…` pre-applied.

This is the one "action" the ledger does originate — but it's a **read** action (producing a deliverable from existing data), not a write. Consistent with the audit-ledger model.

### 4.4 Add a summary header to the Agency tab

The agency tab currently shows entries straight from row 1. The principal is asking three numbers:

- Commission earned (period)
- Operating cash outflow (period)
- Net position (period)

A 3-card summary on top of the entries list — same shape as `Solde net / Revenus du mois / Dépenses du mois` already on the page, but parameterised by period filter.

### 4.5 Inline metadata is already in place

The recent enrichment work (proposal `event-driven-ledger-followups.md` v1.2 → ledger-row metadata) gives every row `payment_method`, `period_start`, `period_end`, `amount_due`, `amount_paid`. Cross-link work assumes these are visible.

### 4.6 Payment Center batch payouts UX + auto-statement on completion

This sits in the Payment Center, not on the ledger, but is in scope because the audit-ledger model depends on completed payouts producing the right downstream artifacts.

Current state (`OwnerPaymentDashboard.vue` + `payment_batch_service.go`):

- The batch flow exists end-to-end but has weak feedback during a long run (no progress bar, no per-owner status).
- No "preview before commit" step: the user can't see which owners + amounts will be paid in this batch before clicking "Run".
- On failure, the only recovery is to re-run the whole batch — there's no partial-retry of the failed rows.
- On success, the batch ends. There is **no auto-trigger** that generates the owner statements covering the periods just paid out, nor any notification to the owners.

Proposed:

| Sub-step | What | Effort |
|----------|------|--------|
| 4.6.1 Preview step | New "Preview batch" panel showing the list of (owner, period, amount, statement-period-covered) rows. Confirm-to-run button. | 1 d |
| 4.6.2 Live status | Progress bar + per-owner status table while the batch executes. Driven off the existing `payment_batch` entity. | 0.5 d |
| 4.6.3 Partial retry | "Retry failed rows" button on a finished batch with mixed success. | 0.5 d |
| 4.6.4 Auto-statement on completion | When a batch transitions to `completed`, automatically call `OwnerStatementService.BulkGenerate` for the (owner, period) tuples that were paid. PDFs are queued; the batch summary shows "27 statements generated, 25 delivered, 2 awaiting review". | 1 d |
| 4.6.5 Optional auto-deliver | Toggle on the batch: "Send statements to owners on completion" — uses the existing statement-sent path. Off by default; principal opts in. | 0.5 d |

The backend already supports each sub-step's data needs: `payment_batch` has per-row state, `OwnerStatementService.BulkGenerate` exists, statement-sent state is tracked. The work is mostly UI + a small post-batch hook in `payment_batch_service.go`.

### 4.7 Expense ↔ owner-statement disambiguation

From §3.3 gaps 1–3. Three small additions:

| Sub-step | What | Effort |
|----------|------|--------|
| 4.7.1 Approval surfaced on the ledger row | Owner tab — for entries whose `category=vendor_payment` and counterpart is the owner trust account, render an "Awaiting approval" / "Approved" pill, sourced from the linked `owner_expenses.IsApproved`. | 0.5 d |
| 4.7.2 Owner-borne filter on statement generation | `SumOwnerExpensesByPeriod` and `GetExpensesByPeriod` filter strictly on entries whose debit hits an owner trust account — agency-borne expenses (debit on agency cash) never leak onto an owner statement. | 0.5 d (mostly a regression-test pass) |
| 4.7.3 Statement-period hint on the row | The Owner tab metadata block (`§4.5`) gains a derived `statement_period` field — month containing the entry's `occurred_at`, formatted "Jan 2026" — so the user knows which statement the expense will land on. | 0.5 d |

### 4.8 Richer, shared filtering across all three tabs

The agency tab today has a single period filter (and §4.4 adds month-to-date as the period default). The renter and owner tabs have ad-hoc filters that are inconsistent across views. The audit-ledger model raises filtering from "nice to have" to "core" — users come to these tabs specifically to slice the ledger.

**Frontend**: one shared `LedgerFilterBar` component mounted at the top of each tab. Filter state is reflected in URL query params so deep-linked filtered views are shareable. The bar collapses to a single "Filters" button with applied-count badge on smaller screens.

**Backend**: a single, consistent filter contract across all three ledger endpoints. The precedent already exists in `GetAccountLedgerFiltered` (`account_handler.go:906`) for renter/owner — this proposal generalises it and extends it to the agency endpoint and to the new filter dimensions. Full contract in §5.6.

#### Filter matrix

| Filter dimension | Renter tab | Owner tab | Agency tab |
|------------------|-----------|----------|-----------|
| Period (`date_from` / `date_to`) | ✅ default current month | ✅ default current month | ✅ **default month-to-date** |
| Property (`property_id`) | ✅ | ✅ | ✅ |
| **Property code** (`property_code`) | ✅ | ✅ | ✅ |
| **Renter code** (`renter_code`) | ✅ | ✅ | ✅ |
| **Account status** (`status` — see §5.6) | ✅ `RenterAccountStatus` | ✅ `OwnerAccountStatus` | — |
| Counterparty (`counterparty_account_id`) | owner only | renter only | renter or vendor |
| Movement category (`category` — `rent_collection`, `owner_period_payout`, `vendor_payment`, …) | restricted set | restricted set | full set |
| Entry type (`entry_type` — `charge`, `payment`, `credit`, `debit`, `refund`, `write_off`) | ✅ | ✅ | ✅ |
| Source type (`source_type` — `import_job`, `expense`, `rent_payment`, `manual`) | — | ✅ | ✅ |
| Free-text search (`q` — description / notes / metadata) | ✅ | ✅ | ✅ |
| Amount range (`amount_min` / `amount_max`) | ✅ | ✅ | ✅ |

The three new dimensions (`status`, `property_code`, `renter_code`) match the natural search patterns operators already use today:

- **`status`** — "show me all renters in arrears" or "owners pending payout" without scrolling through the list.
- **`property_code`** — operators routinely search by the human-friendly P-XXXXX identifier (visible at the top of the statement PDF, on lease documents, in conversations with owners).
- **`renter_code`** — same pattern for renters (R-XXXXX). Case-insensitive partial match so users can type a fragment.

> **Existing terminology mismatch to clean up.** The current `GetAccountLedgerFiltered` endpoint exposes a query param called `entry_type` whose allow-list is actually movement categories (`rent_payment`, `commission`, `payout`, `opening_balance`, `adjustment`) — these are not LedgerEntry.EntryType values. As part of P10, rename that param to `category` and add a separate `entry_type` param with the true entry-type allow-list (`charge`, `payment`, `credit`, `debit`, `refund`, `write_off`). Keep the old name accepted for one release with a deprecation warning header.

#### Pagination

Offset-based, consistent with the existing endpoints:

- Query params: `page` (1-based, default 1), `page_size` (default 20, max 100)
- Response envelope: `{ entries: [...], total_count: N, page: P, page_size: S, total_pages: ceil(N/S) }`
- Client increments `page` to navigate; total_pages drives the pagination control's enabled/disabled state

The agency ledger at scale is 9,000+ entries; offset pagination is acceptable since the user never deep-pages and filters typically narrow the result set significantly. Cursor-based pagination is **not** introduced — keeps the contract uniform across all three tabs and matches the existing `?page=N` URL shape.

#### URL ↔ API mirroring

Frontend route query params have the same names as the API query params. A URL like:

```
/financial/accounts?tab=agency&date_from=2026-05-01&category=vendor_payment&page=2
```

deserialises directly into the API call:

```
GET /api/v1/accounts/agency/ledger?date_from=2026-05-01&category=vendor_payment&page=2
```

This makes deep-linked filtered views shareable and makes the "back/forward" browser flow work naturally with filter state.

### 4.9 Owner statement — actively-managed filter + remittance block

> **v1.4 correction.** Initial v1.2 analysis incorrectly flagged most of the canonical template payload as missing. Review against a real generated statement PDF (`STMT-mon-202601_…`) confirms the per-property × per-tenant breakdown, arrears, recovered months, charges, expense block, previous-balance carry-forward and final recap are **all already wired**. Only two genuine gaps remain.

Verified-present fields, per the PDF:

| Template field | Status |
|----------------|--------|
| Per-property sections (`sites[]`) with header | ✅ "CONCESSION - Riviera M'Badon", "Immeuble R+3 (A/B) - 2 Plateaux Vallon", … |
| Per-tenant rows (`sites[].tenants[]`) with all numeric columns | ✅ LOYER MENSUEL, ARRIÉRÉ LOYER, LOYER DÛ, MONTANT RECOUVRÉ, MOIS, COMMISSION, IMPAYÉS, CHARGES |
| Per-property TOTAL row | ✅ |
| `DÉPENSES` block | ✅ (empty in sample) |
| `previousBalance` (Solde antérieur à reverser) | ✅ (field present; renders "—" when empty) |
| `RÉCAPITULATIF GÉNÉRAL` (Total loyers, cautions, dépenses, commission, Solde à reverser) | ✅ |
| Owner reference block + BIENS GÉRÉS count | ✅ |

#### Real gaps

**4.9.1 — Actively-managed property filter (1 d)**

The PDF for owner P-M9K3Y shows 7 properties; one (CONCESSION - Riviera M'Badon) has all-zero rows because it has no active rental engagement. For now we define "actively managed" as **the property has at least one `Lease.Status = 'active'` lease** (using the existing `LeaseStatus` enum in `internal/modules/rental/domain/lease.go`). This is a stricter, more useful filter than the broader `PropertyStatus` check — it excludes properties under management contract but currently between renters, which is the typical noise on the statement.

```sql
-- Property is actively managed for this owner ⇔ it has at least one active lease
SELECT p.* FROM property.properties p
WHERE p.owner_id = $owner_id
  AND EXISTS (
    SELECT 1 FROM rental.leases l
    WHERE l.property_id = p.id
      AND l.status = 'active'
      AND l.tenant_id = $tenant_id
  )
```

Optional sub-filter (configurable, off by default):

| Flag | Behavior |
|------|----------|
| `?include_empty=true` (default) | Active-lease properties appear even if no rent was recovered in the period (the zero-activity row is proof "we checked") |
| `?include_empty=false` | Drop active-lease properties that had zero MONTANT RECOUVRÉ during the period — terser statements for agencies that prefer signal over completeness |

Implementation: add the `EXISTS` predicate to the property selection inside the statement payload composer (likely `OwnerStatementService.GenerateStatement` or its PDF renderer). The `BIENS GÉRÉS` count at the top of the statement updates to reflect the filtered count. The flag is surfaced as a checkbox on the manual statement-generation form, and configurable as an agency-wide default.

**4.9.2 — Remittance block fields (0.5 d)**

PDF currently shows only `Solde à reverser au {date}: {amount}`. The template payload defines a full `remittance` object:

```json
"remittance": {
  "method": "Virement bancaire",
  "amount": 952000,
  "bank": "Bridge Bank CI",
  "reference": "VIR-2025-11-0042",
  "date": "05/12/2025"
}
```

These fields are not currently threaded into the statement payload. The natural source is the **batch payout** that produced the period's disbursement — P7 (auto-statement on batch completion) is where this gets wired:

- When the batch transitions to `completed`, the statement composer reads the batch's payment method, agency bank-account reference, batch-level external reference, and completion timestamp from `payment_batch` and threads them into the `remittance` block.
- For statements generated manually (no associated batch), the remittance block stays empty or shows a manual-entry form.

Effort: P9 shrinks from 4 d → **1.5 d total** (1 d filter + 0.5 d remittance threading, which dovetails with P7).

### 4.10 Payment Center title — disambiguate from Financial Overview

`OwnerPaymentDashboard.vue:7–11` uses `t('financial.dashboard.title')` and `t('financial.dashboard.subtitle')` — the same keys as the Financial Overview page (`FinancialDashboardView.vue:4–6`). Both surfaces literally render "**Résumé Financier — Aperçu de votre performance financière**" today, with no distinguishing chrome.

| Surface | Today's title (fr) | Proposed title (fr) | Subtitle (fr) |
|---------|-------------------|---------------------|---------------|
| Financial Overview (`/financial/dashboard`) | Résumé Financier | Aperçu Financier | Vue d'ensemble de votre performance financière |
| Payment Center (`/financial/payments`) | Résumé Financier | Centre de Paiement | Lots de versements aux propriétaires, dépenses et remboursements |

| Surface | Today's title (en) | Proposed title (en) | Subtitle (en) |
|---------|--------------------|---------------------|---------------|
| Financial Overview | Financial Summary | Financial Overview | Snapshot of your financial performance |
| Payment Center | Financial Summary | Payment Center | Owner payout batches, expenses, and refunds |

Implementation: switch `OwnerPaymentDashboard.vue:7–11` to use new keys `paymentCenter.title` / `paymentCenter.subtitle` (already namespaced via existing `paymentCenter.*` translations); rename `financial.dashboard.title` value to "Aperçu Financier" so the existing Financial Overview matches its sidebar entry. Effort: 0.25 d.

## 5. Cross-link wiring sketch

This section is the implementation map for §4.2 + §4.3. All cross-links flow **out** of the ledger; no new entry points are added to Payment Center or Expenses.

### 5.1 New router query params

| Route name | Existing params | New params | Used by |
|------------|----------------|-----------|---------|
| `accounts-list` | `tab` | `counterpartyAccountId`, `counterpartyOwnerId`, `sourceType`, `sourceId` | Inbound deep-links between tabs |
| `financial-statements` | `ownerId`, `year` | `period` (start–end) | Owner row → statement deep link |
| `expenses-detail` | `id` | — (existing route reused) | Agency `vendor_payment` row → expense detail |
| `lease-detail` | `id` | — (existing route reused) | Renter row → lease detail |
| `owner-detail` | `id` | — (existing route reused) | Owner row → owner profile |

All new params are **additive** and **optional**. No existing routes break.

**Explicitly not added:** any `?action=record-rent`, `?action=record-payout`, `?action=record-expense` deep-link to Payment Center or Expenses. The audit-ledger model says ledger rows never originate a write modal — the click target is the entity page, and the user initiates the action there.

### 5.2 Store wiring

In `frontend/maagi-ui/src/stores/accountStore.ts`:

- `LedgerFilters` gains `counterpartyAccountId?`, `counterpartyOwnerId?`, `sourceType?`, `sourceId?`.
- `fetchRenterLedger`, `fetchOwnerLedger`, `fetchAgencyLedgerEntries` forward these filters to the API as query params.
- A small `applyDeepLinkFilters(route.query)` helper runs in `onMounted` on the list/detail views and seeds the store filter state from the URL.

### 5.3 Backend filter support

The ledger endpoints already filter by date range, entry type, source. We need:

| Endpoint | New query param | Behavior |
|----------|----------------|----------|
| `GET /api/v1/accounts/renter/{id}/ledger` | `counterparty_owner_id` | restrict to entries whose counterparty owner = this id (defensive — usually a renter ledger only has one owner anyway) |
| `GET /api/v1/accounts/owner/{id}/ledger` | `counterparty_account_id` | restrict to entries whose counterparty = a specific renter account |
| `GET /api/v1/accounts/agency/ledger` | `source_type`, `source_id` | exact match — already supported for `import_job`; extend to `expense`, `rent_payment` |

All three already store `counterparty_account_id` and `source_*` on each entry; this is a query-only change (1 extra `WHERE` clause per filter).

### 5.4 UI components — concrete file list

| File | Change |
|------|--------|
| `AccountsListView.vue` | Rename tab headers + subtitles (§4.1). Wire renter / owner row click → detail view. Add the 3-card period summary above the agency entries table (§4.4). Add "Generate statement" button on each owner row (§4.3). |
| `AccountDetailView.vue` | Add "back to {tab}" breadcrumb. Add small link buttons next to the entry rows / header to cross-jump (Renter → Open lease, View owner side; Owner → Generate statement, View commissions, Open owner profile). |
| `AccountsListView.vue` (agency entries table) | Make `source_id` cell a link when `source_type === 'expense'` or `'rent_payment'`. |
| New component `TransactionLegsModal.vue` | "View transaction" opens a small read-only modal showing all 2/4 legs of the originating transaction (grouped by `transaction_id`). |
| `StatementsView.vue` | Honor `?ownerId=…&period=…` to pre-select. (Already partially supported — verify in P3.) |

**Not changed:** `OwnerPaymentDashboard.vue` (Payment Center), `ExpensesView.vue`. The audit-ledger model means these are unaffected by this proposal — their fixes are tracked separately (§3.5).

### 5.5 Translations

| Key namespace | Keys |
|---------------|------|
| `accounts.tabs` | `renterLedgers`, `renterLedgersSubtitle`, `ownerTrustLedgers`, `ownerTrustLedgersSubtitle`, `agencyCashAndPnl`, `agencyCashAndPnlSubtitle` |
| `accounts.actions` | `generateStatement`, `viewOwnerSide`, `viewOwnerCredit`, `viewCommissions`, `openLease`, `openOwnerProfile`, `openExpense`, `viewTransaction`, `backToList` |
| `accounts.agencySummary` | `commissionEarned`, `operatingOutflow`, `netPosition` |
| `accounts.entryMeta` (extend existing) | `statementPeriod`, `approvalAwaiting`, `approvalApproved` |
| `accounts.filters` (new — §4.8) | `period`, `property`, `propertyCode`, `propertyCodePlaceholder`, `renterCode`, `renterCodePlaceholder`, `status`, `counterparty`, `category`, `entryType`, `sourceType`, `search`, `amountMin`, `amountMax`, `clearAll`, `appliedBadge` |
| `accounts.status.renter` (new) | `current`, `in_arrears`, `settling`, `awaiting_payment`, `awaiting_refund`, `in_collections`, `settled`, `written_off` |
| `accounts.status.owner` (new) | `active`, `pending_payout`, `payout_processing`, `overpaid`, `suspended`, `closed` |
| `paymentCenter.title` / `paymentCenter.subtitle` (new — §4.10) | "Centre de Paiement" / "Lots de versements aux propriétaires, dépenses et remboursements" |
| `paymentCenter.batch` (new — §4.6) | `previewTitle`, `previewConfirm`, `runStatus`, `retryFailed`, `statementsGeneratedSummary`, `autoDeliverToggle` |
| `financial.dashboard.title` (rename — §4.10) | "Aperçu Financier" (was "Résumé Financier") |

All new keys land in both `en/accounts.json` / `fr/accounts.json` and `en/paymentCenter.json` / `fr/paymentCenter.json`. French wording for the tab headers / subtitles is fixed in §4.1.

### 5.6 Backend API contract — unified ledger filtering (P10)

Three endpoints are touched; all share the same query-param shape, validation rules, and response envelope. The precedent is `GetAccountLedgerFiltered` at `account_handler.go:906`.

#### Endpoints

| Method | Path | Notes |
|--------|------|-------|
| `GET` | `/api/v1/accounts/renter/{id}/ledger` | Existing — extend filter set |
| `GET` | `/api/v1/accounts/owner/{id}/ledger` | Existing — extend filter set |
| `GET` | `/api/v1/accounts/agency/ledger` | Existing (the one §3.2 fixes); add full filter set |

#### Query parameters

| Param | Type | Allowed values / format | Default | Notes |
|-------|------|-------------------------|---------|-------|
| `page` | int | ≥ 1 | 1 | 1-based |
| `page_size` | int | 1–100 | 20 | Clamped server-side |
| `date_from` | string | `YYYY-MM-DD` or RFC3339 | unset | Inclusive on `occurred_at`. Day-only inputs treated as 00:00 UTC. |
| `date_to` | string | `YYYY-MM-DD` or RFC3339 | unset | Inclusive on `occurred_at`. Day-only inputs treated as end-of-day (23:59:59.999999999). Must be ≥ `date_from` when both provided. |
| `property_id` | UUID | RFC 4122 | unset | 400 `INVALID_PROPERTY_ID` if malformed |
| `property_code` | string | max 32 chars, alnum + `-` | unset | Case-insensitive `ILIKE '%code%'` against `property.property_code`. Wildcard support so partial codes match. |
| `renter_code` | string | max 32 chars, alnum + `-` | unset | Case-insensitive `ILIKE '%code%'` against `rental.renter_profiles.renter_code`. Joins via the lease → renter chain. Not applicable to agency endpoint (no renter scope) — silently ignored if passed. |
| `status` | string | per-tab allow-list (see below) | unset | Renter tab: `current`, `in_arrears`, `settling`, `awaiting_payment`, `awaiting_refund`, `in_collections`, `settled`, `written_off`. Owner tab: `active`, `pending_payout`, `payout_processing`, `overpaid`, `suspended`, `closed`. Agency tab: parameter not supported (400 `STATUS_NOT_APPLICABLE`). |
| `counterparty_account_id` | UUID | RFC 4122 | unset | 400 `INVALID_COUNTERPARTY` if malformed |
| `category` | string | `rent_collection`, `owner_period_payout`, `owner_advance_disbursement`, `owner_advance_recoupment`, `agency_commission_earned`, `vendor_payment`, `sales_commission`, `renter_refund`, `manual_adjustment`, `unknown` | unset | Allow-listed; 400 `INVALID_CATEGORY` otherwise. Renames the old `entry_type` param. |
| `entry_type` | string | `charge`, `payment`, `credit`, `debit`, `refund`, `write_off` | unset | True LedgerEntry.EntryType allow-list. 400 `INVALID_ENTRY_TYPE` otherwise. **New name**; one-release deprecation alias for the legacy meaning. |
| `source_type` | string | `import_job`, `expense`, `rent_payment`, `manual`, `system` | unset | Allow-listed; 400 `INVALID_SOURCE_TYPE` otherwise. |
| `source_id` | UUID | RFC 4122 | unset | Typically used with `source_type` to deep-link to a specific source row |
| `q` | string | URL-encoded text, max 200 chars | unset | Case-insensitive `ILIKE` against `description`, `notes`, and `metadata::text`. Strips leading/trailing whitespace. |
| `amount_min` | int | ≥ 0, minor units | unset | Inclusive lower bound on `abs(amount->>'amount')::numeric` |
| `amount_max` | int | ≥ `amount_min` | unset | Inclusive upper bound; 400 `INVALID_AMOUNT_RANGE` if `amount_max < amount_min` |

All filter params are **optional and additive** — missing params produce an unfiltered query along that dimension.

#### Response envelope

```json
{
  "data": {
    "entries": [ { "id": "...", "category": "...", "amount": {...}, ... } ],
    "total_count": 1247,
    "page": 2,
    "page_size": 20,
    "total_pages": 63
  },
  "message": "Ledger entries retrieved",
  "status": "success"
}
```

Wrapped in the standard `presentation.SendSuccessResponse` shape — consistent with the rest of the API.

#### Error semantics

| Condition | HTTP | Error code |
|-----------|------|------------|
| Missing tenant context | 401 | `UNAUTHENTICATED` |
| Caller lacks `financial:read` | 403 | `FORBIDDEN` |
| `page < 1` or `page_size > 100` | 400 | `INVALID_PAGINATION` |
| `date_from > date_to` | 400 | `INVALID_DATE_RANGE` |
| `amount_max < amount_min` | 400 | `INVALID_AMOUNT_RANGE` |
| Unknown enum value | 400 | `INVALID_CATEGORY` / `INVALID_ENTRY_TYPE` / `INVALID_SOURCE_TYPE` / `INVALID_STATUS` |
| Malformed UUID | 400 | `INVALID_PROPERTY_ID` / `INVALID_COUNTERPARTY` / `INVALID_SOURCE_ID` |
| `status` passed on agency endpoint | 400 | `STATUS_NOT_APPLICABLE` |
| `renter_code` passed on agency endpoint | 400 (silent ignore as fallback) | `RENTER_CODE_NOT_APPLICABLE` (only when strict-mode header set) |
| `property_code` / `renter_code` too long | 400 | `INVALID_CODE_FORMAT` |

Codes follow the lowercase-snake convention (per project memory `feedback_backend_error_codes_not_i18n.md`) — frontend maps each code to its localized message.

#### Indexing

The agency endpoint will see queries combining `(tenant_id, date range, category)` and `(tenant_id, source_type, source_id)`. The existing `(tenant_id, occurred_at)` index covers most cases; add a partial index on `(tenant_id, source_type, source_id) WHERE source_type IS NOT NULL` if EXPLAIN shows a regression. Validate against the KCRA tenant (9,488 agency entries) before shipping.

For the new code-based filters:

- `property.properties.property_code` already has a `UNIQUE` index (per `property.go:58`); the `ILIKE '%code%'` partial match won't use it, but for the KCRA-scale property count (~140 properties) the seq-scan cost is negligible. If a tenant grows past ~10k properties, add a `gin_trgm_ops` index.
- `rental.renter_profiles.renter_code` similarly has a uniqueness check (per `renter_repository.go:122` — `UPPER(renter_code) = UPPER($1)`); the same trigram-index treatment applies at scale.
- `status` filters hit the existing `(tenant_id, status)` indexes on `renter_accounts` and `owner_accounts` (assumed; verify in P10 implementation).

#### Frontend URL ↔ API mirroring

`accounts-list` route query params have the same names and values as the API params. The `applyDeepLinkFilters(route.query)` helper (§5.2) parses the URL into the store's `LedgerFilters` shape and triggers a re-fetch; conversely, every interaction with the `LedgerFilterBar` calls `router.replace({ query: … })` so the URL always reflects the visible state. Pagination follows the same pattern (`?page=N`).

## 6. Sequencing

| Phase | Scope | Effort | Risk |
|-------|-------|--------|------|
| **P0a — Payment Center hookup** | §3.2 re-point KPI queries at the post-Alt-B `financial.transactions`+`ledger_entries`; sensible period defaults; per-tenant verification | 1.5 d | Medium — touches dashboard aggregation queries |
| **P0b — Aperçu Financier hookup** | §3.2 same pattern, separate surface; first an inventory pass to confirm what's broken | 1 d | Medium — depends on which KPIs are broken |
| **P0c — Surface title disambiguation** | §4.10 split `paymentCenter.title` from `financial.dashboard.title`; rename Financial Overview header to "Aperçu Financier" | 0.25 d | None |
| **P1 — Naming** | §4.1 rename + subtitles + new i18n keys (en + fr, including "fiducie" / "Trésorerie") | 0.5 d | None |
| **P2 — Agency summary header** | §4.4 three cards parameterised by period, default **month-to-date** | 0.5 d | None |
| **P3 — Owner row → statement deep link** | §4.3 button on each Owner card + `?ownerId&period` honored by `StatementsView` | 0.5 d | Low |
| **P4 — Row cross-links** | §4.2 wire renter↔owner, owner→agency, agency→expense, plus the new query params and backend filters | 2 d | Medium — backend filter additions touch 3 endpoints + store |
| **P5 — Transaction legs modal** | §4.2 last row "view transaction" | 1 d | Low — query by `transaction_id` already supported |
| **P6 — Batch payouts UX** | §4.6.1–4.6.3 preview, live status, partial retry | 2 d | Low — UI on existing backend |
| **P7 — Auto-statement on batch completion** | §4.6.4–4.6.5 post-batch hook + optional auto-deliver toggle | 1.5 d | Medium — coupling between Payment Center and OwnerStatementService; needs an idempotent trigger |
| **P8 — Expense ↔ statement disambiguation** | §4.7.1–4.7.3 approval pill, owner-borne filter, statement-period hint | 1.5 d | Low — small additions to existing services |
| **P9 — Statement: actively-managed filter + remittance block** | §4.9.1 add property-status filter on the statement composer; §4.9.2 thread batch payout metadata (method/bank/reference/date) into the `remittance` block during P7 | 1.5 d | Low — composer/template are already shipped; this is a targeted filter + field-mapping pass |
| **P10 — Shared `LedgerFilterBar` + unified API contract** | §4.8 + §5.6 build the filter component used by all three tabs; rename `entry_type`→`category` and add new `entry_type` (true entry-type) with one-release deprecation; extend agency endpoint with full filter set; URL ↔ API mirroring | 2.5 d | Medium — backend filter additions touch all 3 endpoints; deprecation alias adds care |

Total: ~16 days end-to-end, shippable in independent slices. Suggested cuts if pressed:

- **MVP (~3.25 d):** P0a + P0c + P1 + P2 — fixes the most-visible breakage, makes the audit-ledger model real and the two finance surfaces distinct.
- **+Cross-links (~5 d):** add P3 + P4. The ledger becomes navigable.
- **+Document chain (~4.5 d):** add P7 + P8 + P9. The "complete a batch → owners get correct statements" loop closes.
- **+Polish (~6 d):** add P0b + P5 + P6 + P10. Filter bar and Aperçu Financier round out the experience.

## 7. Resolved decisions

1. **Agency summary period default = month-to-date.** Implemented in P2. Additionally, P10 builds a shared `LedgerFilterBar` (§4.8) so all three tabs get consistent rich filtering — period, property, counterparty, category, entry type, source type, free-text search, amount range.
2. **Cross-tenant agency view = strictly per-tenant.** The top-of-page tenant selector remains the only way to switch tenants. No per-tab cross-tenant capability is added.
3. **Owner Statement scope = per-property × per-tenant breakdown.** The agency-side template (`docs/proposals/agency/templates/owner_account_statement_modern.hbs`) is the canonical contract. The owner-portal proposal (`docs/proposals/agency/financial/owner-revenue-data-flow-proposal.md`) is a separate concern. v1.4 verification against a real generated PDF confirms the per-property × per-tenant payload is already wired; P9 narrows to two real gaps — (i) actively-managed-properties filter and (ii) remittance-block field threading from the batch payout — see §4.9.
4. **Mobile = out of scope for v1.** Confirmed. Three-tab + cross-link experience is desktop-first; a future v2 will collapse to a single list with a "switch view" toggle.

## 8. Out of scope

- **Expanding Payment Center to host rent collection** — the team confirmed Payment Center is outbound-only today. Whether to consolidate inbound + outbound under one workflow surface is a separate, larger product decision (this was Alternative A; see §3.1).
- **Changing the receipt / invoice templates** to surface commission or expense breakdowns. Today these are deliberately silent on owner-side accounting (§3.3); this proposal does not change that.
- The negative owner balance / negative ledger sum question (separate parity investigation — see open thread on `deriveOwnerPayout` sign convention).
- The Tax Center; deliberately parallel infra.
- Reporting / dashboards built on top of these ledgers (separate proposals under `docs/proposals/agency/reporting/`).
