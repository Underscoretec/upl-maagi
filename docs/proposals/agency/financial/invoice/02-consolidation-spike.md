# Invoice-Centric Consolidation — Scoping & Spike Plan

**Status:** Spike / scoping (write-up only — no code changes proposed here). Frames the go/no-go for the invoice-centric consolidation gated in [`06-invoice-centric-impact.md`](../../../../proposals/customizations/06-invoice-centric-impact.md).
**Owner:** Platform engineering
**Design origin:** [`docs/proposals/customizations/05-fee-calculation-engine.md`](../../../../proposals/customizations/05-fee-calculation-engine.md), [`06-invoice-centric-impact.md`](../../../../proposals/customizations/06-invoice-centric-impact.md), [`07-retire-invoice-module.md`](../../../../proposals/customizations/07-retire-invoice-module.md)
**Companion to:** [`00-implementation-plan.md`](../../../../implementation/agency/financial/invoice/00-implementation-plan.md), [`01-progress-update.md`](../../../../implementation/agency/financial/invoice/01-progress-update.md) (the now-completed `invoice`-module retirement).

---

## Revision History

| Date | Change | Author |
|---|---|---|
| 2026-08-02 | Initial spike/scoping draft. The `invoice`-module retirement (`00`/`01`, Phases 1–5b) is **done in production**; this doc scopes the next, larger question `06` gated: consolidating MAAGI's fragmented "money-owed" representations. Grounded in a fresh code + schema + live-DB survey (dev `maagi-postgres-dev`): confirms the `/invoices` REST resource is disconnected from real billing, maps the payment-import path in file:line detail (the crux), proposes three target-model options with a recommendation, and lays out a de-risking spike plan (prototype + measurements) rather than an implementation plan. | Platform engineering |
| 2026-08-02 | Incorporated agency feedback: **(1)** replaced the mis-named `invoice_type=first_payment` with the *simplest* fix — keep one flat `invoice_type`, add only `vendor` (covers **(3) vendor invoices**); the "First Invoice" is just the first `rental` invoice (its first-payment composition), not a type; direction is derived, not stored — new §1.7 (revised down from an earlier 3-axis `direction×category×sequence` draft, which encoded too much in the name). **(2)** Reframed the import path around the four real legacy-import activities (Legacy System Import → Renter Payments → Owner Disbursements → Expenses) — new §2.0. **(4)** Adopted a **parallel-processor / strangler** strategy — new invoice-aware processors behind a default-OFF switch, originals untouched for instant flag-flip fallback — new §2.6, threaded through the spike plan. Added a best-practice **target data-flow diagram** (§3); renumbered subsequent sections (options→4, spike→5, out-of-scope→6, grounding→7). | Platform engineering |

---

## Why this doc exists

The `invoice`-module retirement removed **World C** (the dead PDF-renderer `Invoice` entity) — see `00`/`01`. It deliberately left the **bigger** question open (`01` §"Remaining work"): the `/invoices` REST resource (`financial.invoices`) is disconnected from what agencies actually bill, which lives in `rental.rent_payments` + documents-module invoice PDFs.

`06` established that this consolidation is **one of two coherent end-states** and is **gated on appetite for a payment-import rewrite**, because production data is re-hydrated by clearing and re-importing — so *the import path is the migration mechanism*, and any change to the billing model must be expressed there first. `06` recommended **de-risking with a one-processor spike before committing**. This doc is the scoping for that spike: what to build, what to measure, and what decision it unblocks.

**This is not an implementation plan.** It is the evidence base + experiment plan that decides whether invoice-centric is worth scheduling at all.

---

## 1. Current state — the four "money-owed" representations

A fresh survey (code + schema + live dev DB) confirms four overlapping representations of "money owed / paid / rendered", with **one of them carrying essentially all real billing data** and the nominal receivable resource sitting empty for real tenants.

### 1.1 Live-DB evidence (dev, `maagi-postgres-dev` / `maagi_db`)

Read-only counts (`psql -c`), KCRA = `d0cfb0c3-…` (`CI`, an agency that actually bills):

| Representation | Table / resource | KCRA rows | All-tenant rows | Meaning |
|---|---|---|---|---|
| Operational rent sub-ledger | `rental.rent_payments` | **4 593** | 4 593 | Where KCRA's billing actually lives |
| Live receivable / REST resource | `financial.invoices` | **0** | 11 (all in *MAAGI Demo Company*, seed/test) | The `/invoices` resource — empty for the real agency |
| General-ledger movements | `financial.transactions` | — | 686 | Authoritative financial movements (fed by import + events) |
| Rendered artifact | `documents_management.documents` (`document_type='invoice'`) | **7** | — | The invoice PDFs KCRA actually hands to renters |

The headline: **`financial.invoices` has zero rows for the agency that bills the most.** The REST `/invoices` resource is real code with a real schema and no real data — the operational reality is `rent_payments` (obligation+settlement) rendered to PDF via the documents module.

### 1.2 Who owns each, and what it is source-of-truth for

| # | Representation | Module (owner) | Source of truth for | Key schema / API |
|---|---|---|---|---|
| **1** | `rental.rent_payments` | `rental` | **Amount owed AND amount paid for rent** (fused), per period; first-payment composition; receipts-applied; clearance; arrears | Table `rental.rent_payments` (`20250828120007_rental_tables.sql:122`); domain `internal/modules/rental/domain/rent_payment.go:85` |
| **2** | `financial.invoices` | `financial` | The **receivable-of-record** *as designed* — but unused by real agencies | Table `financial.invoices` (`20250828120006_financial_tables.sql:6`); routes `financial/presentation/routes/financial_routes.go:66-96` |
| **3** | `financial.transactions` → `financial.ledger_entries` | `financial` | Every **financial movement** (transactions = truth, immutable; ledger = derived projection) | `transactions-ledger-event-driven-architecture.md`; P4 writer audit `docs/implementation/agency/bulk-import/legacy-migration/transactions-and-payment-center/P4-writer-audit.md` |
| **4** | `documents_management.documents` | `documents` | The **rendered artifact** (invoice/receipt PDF) — no financial authority | Table cols incl. `related_entity`, `entity_context`, `pdf_path`, `document_type`; assembler `documents/application/services/assemblers/rental_invoice_assembler.go` |

`financial` is the compile-time **leaf** (it imports neither `rental` nor the retired `invoice`) — the reason the canonical receivable + ledger were designed to live there (`06` §"Dependency direction"; `05` §"How … interact today").

### 1.3 The fused row (representation #1) in detail

`rental.rent_payments` is **not** an accidental fused row; it has been heavily invested in and now carries obligation, settlement, composition, and clearance in one aggregate:

- **Fused obligation+settlement, dual-column:** numeric `rent_amount` / `total_amount` / `paid_amount` / `late_fee` coexist with JSONB `amount_due` / `amount_paid` (domain `rent_payment.go:93-94`). Outstanding is computed as `total_amount − paid_amount` (the generated `balance` column was dropped; per repo convention compute it, don't read a column). All `Money` is ISO-4217-exponent-aware via `NewMoney` — **XOF exponent = 0, so no ×100 scaling** (`05` §"The engine"; repo convention).
- **Composition:** `line_items` JSONB + `payment_kind ∈ {recurring, first_payment}` (`rent_payment.go:60-83, 160-166`). First-payment rows carry deposit + prepaid-rent + fee lines — i.e. `rent_payments` **already models invoice-like line items**.
- **Period matching / allocation trail:** `period_index` + append-only `applications` JSONB (`20260605162704_add_applications_to_rent_payments.sql`; `paid_amount` denormalised from `SUM(applications[].amount)` by trigger `20260605162705`).
- **Async clearance:** `unapplied_amount`, `pending_amount`, `clearance_status ∈ {pending, cleared, reversed}` (`rent_payment.go:136-158`).
- **Cross-links to `financial`:** `financial_transaction_id` and `payment_id` (FK to `financial.payments`, populated by the event bridge) (`rent_payment.go:109-113`).

So representation #1 is a purpose-built **operational sub-ledger** that already contains obligation, composition, settlement, and a link to the GL. `05` §"Source-of-truth layering" and `06` §"The three modules" call this the deliberate design, not an anti-pattern to be undone lightly.

### 1.4 The live receivable (#2) and how it is (dis)connected

- **Writers of `financial.invoices`:** the HTTP create handler (`financial/presentation/handlers/invoice_handler.go:149`), the recurring-invoice cron (`recurring_invoice_generation_service.go:183,456`; cron `0 0 6 * * *`, `EnableRecurringInvoiceGeneration: true` — `cmd/api/bootstrap/modules/financial.go:509-510`), and the **dead** `rental→financial` adapter (`rental/infrastructure/adapters/financial_service_adapter.go:252`, never instantiated — no `IntegrationConfig` in `cmd/`; `MarkInvoiceAsPaid` at `:268` is still a no-op stub). Confirmed still dead on this branch.
- **Schema gap:** `invoice_type` CHECK is `('rental','maintenance','utility','penalty','deposit','other')` — **no `first_payment`** (`20250828120006_financial_tables.sql:18`), the very type `05` needs.
- **Net:** real agencies never create `financial.invoices`; the schedule/first-payment obligation is `rent_payments`, and the recurring-invoice cron (World B) runs on its **own** schedule independent of the rental rent schedule — so the two never align for a real tenant. This is `05` §"The integrity gap" (charges without a matching invoice on the live path) and `06`'s "disconnected `/invoices` resource".

### 1.5 The rendered artifact (#4) and how billing is actually delivered

KCRA's 7 invoice PDFs are produced by the **documents** module's `RentalInvoiceAssembler` (the lease "Générer une Facture" / *Avis d'Échéance*), assembled **from `rent_payments`**, not from `financial.invoices` — verified end-to-end during the retirement (`01` §"Phase 5a" + "Follow-up #1": `entity_ref=rental_invoice:<lease>` → `INV-R-…` PDF, country-aware dates via `FormatDateForCountry`). Documents link back via `related_entity` (varchar) + `entity_context` (jsonb); they hold no financial authority.

### 1.6 Where they diverge (the crux of the problem)

```
                     OBLIGATION            SETTLEMENT          GL MOVEMENT         RENDERED PDF
                     (amount owed)         (amount paid)       (truth)             (artifact)
Real agency (KCRA):  rent_payments  ─────  rent_payments  ──▶  transactions  ──▶  documents(invoice)
                     (fused, 4 593 rows)   (same row)          (686 rows)         (7 PDFs)

Designed receivable: financial.invoices ── financial.payments ──▶ ledger_entries ──▶ documents(invoice)
                     (0 rows for KCRA)      (settlement)          (projection)        (financial path)
```

Two parallel stacks describe the same money. The **operational** one (top) has all the data and is what agencies see; the **designed receivable** one (bottom) is where the fee engine (`05`), immutable first-invoice, proforma→invoice lifecycle, and per-document dunning were meant to live — and it is empty. Consolidation = collapsing these two stacks into one coherent obligation→settlement→render pipeline **without losing the sub-ledger's hard-won period/clearance/composition machinery**.

### 1.7 Naming — one simple invoice type (fixes `first_payment`)

The only genuine naming problem is `first_payment` (§1.4): it names an *invoice* after a *payment*. The fix is **not** a richer taxonomy — it is **less** encoding. An invoice's type should say only *what kind of thing it is*; composition, lifecycle, and direction are separate concerns the product **already models elsewhere** (see the Accounting / Financial Settings screens: *First-payment composition*, *Payment cadence*, *Fee catalog*, and the *Payment allocation* / *Renter credit balance* cards).

**Keep one flat type, extended by exactly one value:**

`invoice_type ∈ { rental, vendor, maintenance, utility, penalty, deposit, other }` — today's set (§1.4) **+ `vendor`**. That is the entire schema change (**not** `+= first_payment`; no new `direction`/`sequence` columns).

- **The "first invoice" is not a type.** It is simply the **first `rental` invoice** of a lease. What makes it special is its **composition** — deposit + prepaid rent + fees — which the product *already* models as **"First-payment composition"** in settings (deposit, prepaid rent, fee codes; screenshots). Display it as **"First Invoice"**; store it as `invoice_type='rental'`. If reporting ever needs "first vs recurring" explicitly, add a plain `sequence_no` (or an `is_first` bool) — a value, not an identity axis, and not needed for the spike.
- **Vendor invoices** (feedback #3) are just `invoice_type='vendor'`. Whether an invoice is a **receivable or a payable is derivable from the type** (vendor = payable; everything else = receivable) — don't store a redundant `direction`. Add one only if/when vendor-AP reporting must span both, which is out of scope for the rent spike regardless.
- **Proforma** stays what it already is — a **lifecycle stage** (draft → issued) rendered as the documents `proposal_invoice` type — not an `invoice_type` value.

| Concept | `05` draft | This doc | Display |
|---|---|---|---|
| First invoice of a lease | `invoice_type='first_payment'` | `invoice_type='rental'` (first on the lease; carries first-payment composition) | **First Invoice** |
| Regular monthly rent | `invoice_type='rental'` | `invoice_type='rental'` | Rent Invoice |
| Vendor bill | (none) | `invoice_type='vendor'` | Vendor Invoice |
| Proforma | documents `proposal_invoice` | lifecycle stage (unchanged) | Proforma |

Net: the `financial.invoices` schema delta shrinks to **one new enum value (`vendor`)**. Everything the old taxonomy tried to encode in the name — first vs recurring, composition, direction — is either derivable or already lives in the settings the screenshots show. Keep the name simple.

---

## 2. The payment-import path (the gating crux)

`06` is explicit: because prod is rebuilt by **clear-and-re-import**, *the import path is the migration mechanism* — nothing consolidates without the import emitting the new shape. This section maps that path in file:line detail so the spike can be scoped honestly. **Correction to `06`'s table:** the three *lease* processors do **not** write `rent_payments` directly — they all funnel through `rental.lease_service.CreateLease`, which mints the schedule; only `renter_payment_import_processor.go` writes rent rows directly. And **no import processor ever creates a `financial.invoices` row** (grep-confirmed across the whole `internal/modules/import` tree; corroborated by the P4 writer audit — every import write goes to `rent_payments`, `financial.transactions`/`ledger_entries`, or account rows, never `invoices`).

### 2.0 The four legacy-import activities (the operator model)

Legacy data is loaded as **four sequential, single-purpose import activities** — each import job is *one* activity, run in order, because obligations must exist before settlements can match against them:

| # | Activity | What it stages / writes | Rent-obligation relevance | Code today |
|---|---|---|---|---|
| 1 | **Legacy System Import** | owners → properties → units → renters → leases; **generates the payment schedule / placeholders** from each lease's start date + rules (first vs regular, arrears, frequency, cadence overrides) | **Mints the rent obligations** — the thing that would become invoices | the three lease processors (§2.2), all via `CreateLease` (§2.1) |
| 2 | **Renter Payments** | received payments recorded **against scheduled periods** from step 1 | **Settlement** against those obligations | `renter_payment_import_processor` (§2.3) + matcher/classifier/installment logic |
| 3 | **Owner Disbursements** | historical disbursements to owners | none (posts to ledger/accounts, not the rent receivable) | ledger-eligible job type `owner_disbursements` |
| 4 | **Expenses** | historical expenses | none (posts to ledger/accounts) | ledger-eligible job type `expenses` |

**This sharpens the whole question.** Only activities **1 (obligation)** and **2 (settlement)** touch the rent obligation model; **3 and 4 are out of scope** — they feed the ledger, not the rent receivable. So invoice-centric consolidation reduces to two questions: *can activity 1 issue **invoices** (First / Recurring) instead of (or alongside) schedule rows, and can activity 2 **allocate** payments against those invoices?* Because the two run in order, a new activity-1 processor can be validated in full **before** activity 2 is touched — which is exactly what the parallel-processor strategy (§2.6) exploits.

### 2.1 Where rent obligations are actually minted

All three lease processors build a `CreateLeaseRequest` and call `leaseService.CreateLease`; the rows are created inside `rental/application/services/lease_service.go`:

1. **First-payment row** — `rentalDomain.NewFirstPaymentRow(...)` (`lease_service.go:830`) → `paymentRepo.Create` (`:834`); one `rent_payments` row tagged `payment_kind='first_payment'` with deposit/prepaid/fee composition in `line_items` (built by `BuildFirstPaymentLineItems`, `:823`). Gated on `leaseSettingsResolver != nil` (`:785`).
2. **Recurring schedule** — `generatePaymentSchedule(...)` (`:842`, defined `:1647`) loops periods → `NewRentPayment(...)` (`:1698`) + `paymentRepo.Create` (dedup via `FindByLeaseAndDueDate`, `:1691`), unless `SuppressPaymentGeneration` (`:841`).

### 2.2 The three lease processors — what each does, why three exist

| Processor | File | Role | Schedule control | Distinct behaviour |
|---|---|---|---|---|
| **LeaseImportProcessor** | `lease_import_processor.go` | Plain lease-per-row; renter resolved/optionally created (`resolveRenterID:675`→`CreateRenterProfile:899`) → `convertToCreateRequest:1037` → `CreateLease:699` | Full schedule (does not suppress); `ImportGrandfathered:1043`; `Settings=ParseCadenceOverride:1134` | Renter expected to pre-exist/resolve |
| **LeaseOnboardingImportProcessor** | `lease_onboarding_import_processor.go` | Combined lease+renter in one CSV; `findOrCreateRenter:638` + can auto-create a unit (`:613`) → `buildLeaseRequest:739` → `CreateLease:517` | Full schedule; `ImportGrandfathered:790` | Always find-or-create renter inline; auto-unit; `EntityTypeLeaseOnboarding:45` |
| **LegacyComboImportProcessor** | `legacy_combo_import_processor.go` (3 842 lines) | Full historical migration of the whole graph (owner→property/unit→engagement→tax→renter→lease→accounts) per row; DryRun preview; terminated-lease settlement | **Only one that bounds schedule:** `SuppressPaymentGeneration=SkipPaymentSchedule` + `GenerateScheduleFromDate` (`:3474-3475`) so historical leases don't get a wall of back-dated pendings; `ImportGrandfathered:3476` | DryRun twin `PreviewPaymentSchedule:3535`; import-only overlap guard `:3585`; settles terminated leases `:2217` |

They differ by **input shape / object-graph breadth**, not payment logic — all share `CreateLease` and the 6 cadence/first-payment CSV columns via `cadence_import_helpers.go` (`CadenceTemplateFields:61`, `ValidateCadenceFields:132`, `ParseCadenceOverride:207`).

### 2.3 The rent writer — `renter_payment_import_processor.go` (the real edge-case magnet)

Writes `rent_payments` directly (repo at `:24`). Entry `ProcessRecord:782`, dispatch at `:832` (new matcher path vs legacy path). The hard-won logic `06` warned about:

- **Opening-balance rows** (`:862-912`): first-row-per-lease guard (seen-map reset in `PreProcess:1275`); dedup via `FindOpeningBalanceByLease:868`; `NewRentPayment:875`; `PaymentType=opening_balance:885`; `Create:901`.
- **Placeholder-overwrite** (`:917-1020`): lookup `(lease,due_date)` via `FindByLeaseAndDueDate:940`; a row is a placeholder when `Source=="manual" && Status==pending && AmountPaid==0` (`:944-946`); placeholder branch adopts the row and resets money to imported actuals (`:993-1001`).
- **Installment-summing keyed on `(lease,due_date)`** (`:951-992`): existing `Source=="import"` row → `isInstallmentSum` (currency-mismatch rejected `:956`); `RecordPayment:1085` with an import-only relaxation that transiently demotes paid/overpaid→partial (`:1079-1083`) so the domain double-record guard allows a second installment. (This is the logic added after KCRA silently dropped ~1 440 rows.)
- **Write:** `paymentRepo.Update` when a row was adopted, else `Create` (`:1155-1161`); new rows stamped `Source="import":1023`, `PaymentType=rent:1024`, `LedgerStatus` per `skip_ledger`, `ImportJobID`.
- **Matcher path** (`processViaMatcherHook:1492`): builds `HookInput` (`ExplicitPaymentKind:1533`) → `matcherHook.EvaluateRow:1539`; recurring apply/drift → `AppendApplication:1571` + recompute + `Update:1610`; first-payment clean/partial applies the receipt to the row `CreateLease` already made (never creates it).

### 2.4 The supporting services

- **`payment_kind_classifier.go`** — classifies only two kinds, `first_payment` / `recurring` (`:17-20`); decision tree `Classify:108` (explicit column → prior-in-batch → DB `FindFirstPaymentByLease:134` → default first_payment). Requires batch pre-sorted by `(lease_id, paid_at ASC)`.
- **`first_payment_composition_validator.go`** — `Validate:133` checks receipt vs `SecurityDeposit + MonthlyRent×PrepaidMonths + OneOffFees` (`:141-144`); five outcomes (Clean/Excess/Partial/LikelyMisclassified). Writes nothing.
- **`matcher_import_hook.go`** — pure per-row decision `EvaluateRow:218` (no state mutation); recurring period-matching `evaluateRecurring:269` (`DerivePeriodIndex:316`, `FindRecurringByIndex:325`, drift fallback `FindOldestUnpaidRecurring:343`, bootstrap `EnsurePeriodGenerated:371`); first-payment `evaluateFirstPayment:395`. Runs **inline per row**, only when the row carries matcher columns.
- **`ledger_posting_service.go`** — the end-of-job drain (`PostToLedger:434`, auto-invoked by the orchestrator). Iterates `rent_payments` one row at a time (`:445`); **one cumulative `financial.transactions` per row** (Alt-B `:607-686`, `PaymentAmount=AmountPaid`, idempotency `import:<job>:<payment>`), category `CategoryRentCollection` (`:638`); opening-balance intercepted (`postOpeningBalance:799`, category `opening_balance`). Per-installment posting exists (`PostInstallment:194`, one tx per CSV installment) but is called inline by the processor, not the drain. **Touches no invoices.**
- **`import_orchestrator.go`** — `ProcessImportJob:357`: PreProcess → per-row loop (`ProcessRecord`, where rows + inline classifier/matcher/installment-posts happen) → PostProcess → auto ledger drain (`ledgerEligibleJobTypes` = `renter_payments`/`owner_disbursements`/`expenses`, `:769`) → Complete. Idempotency keys + `posted`/`skipped` guards make clear-and-re-import safe.

### 2.5 What would have to change under consolidation

If rent obligations become `financial.Invoice` (+ payment/allocation), every write above must be re-expressed as **create Invoice (obligation) + Payment/allocation (settlement)** and the four edge-case behaviours re-implemented against invoices+allocations:

1. `CreateLease`'s first-payment row → issue the lease's first `rental` invoice (a **First Invoice**) carrying the first-payment composition as line items (§1.7 — `invoice_type='rental'`, no new type value).
2. `generatePaymentSchedule` → generate recurring invoices (or invoice + schedule) instead of `rent_payments` rows.
3. `renter_payment_import_processor` → re-implement opening-balance, placeholder-overwrite, installment-summing, and period-matching against **invoices + a payment/allocation model** — the largest, most edge-case-laden change.
4. Supporting services: classifier/validator/matcher/`ledger_posting_service` re-pointed at invoices+allocations (the drain currently keys on `rent_payments`).
5. The dead `financial_service_adapter.CreateRentInvoice` seam would have to be **rebuilt non-lossy** (its own comment admits "LineItems … may not be supported", `:249`) or replaced by a `lease.agreed`→financial flow.

This is `06`'s "dominant cost and risk … larger than the domain/service/engine changes combined," now confirmed in file:line detail. The **silver lining** also holds: because prod is clear-and-re-imported, **the import rewrite *is* the data migration** — no risky in-place backfill, and the whole re-architecture can be priced by spiking **one** processor. **How** it is built matters as much as what changes — see §2.6.

### 2.6 Implementation strategy — parallel processors, not in-place edits

**Principle (operator preference, feedback #4): leave every existing processor untouched.** Build **new** invoice-aware processors (and supporting services) *alongside* the current ones, selected by a default-OFF switch, so fallback is a **flag flip** — no revert, no redeploy of the old path, no partial-state risk to the shipped, bug-fixed legacy logic.

- **Shape:** new siblings — e.g. `InvoiceAwareLegacySystemImportProcessor` (activity 1: issues First/Recurring **invoices** instead of/alongside schedule rows) and `InvoiceAwareRenterPaymentImportProcessor` (activity 2: **allocates** receipts to invoices) — register with the same `import_orchestrator`. A flag `import.invoice_model_enabled` (default **OFF**, per repo convention for new flags) routes a job to the new or the legacy processor. The legacy processors stay the default and the safety net.
- **Why it de-risks the spike:** (a) fallback = flip the flag; (b) new and legacy paths can run against the **same DB clone** and be **diffed row-for-row** — this *is* the reconciliation gate (§5.1); (c) zero risk to `renter_payment_import_processor`'s hard-won opening-balance / placeholder-overwrite / installment-summing logic while we experiment; (d) matches repo norms (default-OFF flags; re-import/self-healing over backfill scripts).
- **Consequently:** this doc does **not** propose editing `renter_payment_import_processor` or `lease_service` in place. Everywhere §2.5 says "re-express write X", read it as "a new parallel processor emits the invoice shape; the original is untouched and reachable by flag." The switch is also the permanent kill-switch if invoice-centric is later reverted.

---

## 3. Best-practice target data flow (the "right way")

Before weighing the pragmatic options (§4), here is the clean separation of concerns the model *should* have — the yardstick the options approximate. Five layers, each the single source of truth for exactly one fact, data flowing one way:

```mermaid
flowchart TB
  subgraph Ingest["Ingestion — 4 sequential legacy-import activities (or, in steady state, the live app's lease/payment flows)"]
    A1["1 · Legacy System Import<br/>owners→properties→units→renters→leases<br/>+ generate schedule from rules"]
    A2["2 · Renter Payments<br/>receipts vs scheduled periods"]
    A3["3 · Owner Disbursements"]
    A4["4 · Expenses"]
  end

  subgraph Obl["Obligation layer — immutable once issued"]
    INV["financial.Invoice<br/>invoice_type: rental (First / Recurring), vendor, …<br/>receivable or payable — derived from type"]
  end

  subgraph Settle["Settlement layer"]
    PAY["Payment + Allocation<br/>(a payment allocates to invoice/period)"]
  end

  subgraph GL["General ledger"]
    TX["financial.transactions<br/>(immutable — source of truth)"]
    LE["ledger_entries<br/>(derived projection / running balance)"]
  end

  subgraph Render["Rendering — read-only projections"]
    DOC["documents<br/>invoice / receipt / statement PDF"]
  end

  A1 -->|issues| INV
  A2 -->|creates & allocates| PAY
  A3 --> TX
  A4 --> TX
  PAY -->|settles| INV
  INV -->|charge posted on issue| TX
  PAY -->|payment posted on receipt| TX
  TX --> LE
  INV --> DOC
  PAY --> DOC
  LE --> DOC
```

**Reading the diagram — the best-practice rules it encodes:**

1. **Obligation and settlement are separate records.** An `Invoice` (what is owed) is never mutated by a payment; a `Payment`+`Allocation` (what was received, applied to which invoice/period) is its own record. This is the one line `rental.rent_payments` fuses today.
2. **The ledger is *derived*, never authored directly.** Issuing an invoice posts a charge transaction; receiving a payment posts a payment transaction; `ledger_entries` is a projection of `transactions`. Nothing writes `ledger_entries` by hand (already the shipped GL design — `docs/architecture/account-ledger-swad.md` + `transactions-ledger-event-driven-architecture.md`).
3. **Documents are read-only.** PDFs are assembled *from* invoice + settlement + ledger; they hold no financial authority (already true — §1.5).
4. **Imports feed the *same* domain flows as the live app.** Activity 1 issues invoices the same way the live "activate lease" flow would; activity 2 records payments the same way the live payment flow would. No import-only shape — the importer is just a bulk driver of the normal domain, which is why the parallel importer (§2.6) is a faithful test of the model.
5. **One model spans receivables and payables.** A **Vendor Invoice** (`invoice_type='vendor'`, a payable) flows the identical obligation→settlement→ledger→render pipeline, just with the agency as payer — so the single-type model (§1.7) already generalises beyond rent with no extra machinery. (Vendor AP *import* is out of scope for the rent spike — §6 — but the model must not preclude it.)

The three options in §4 are graded by **how closely each reaches this ideal** versus how much of the shipped sub-ledger machinery it must disturb to get there.

---

## 4. Target-model options

Three concrete end-states. All share the pure `feecalc.Calculate` engine (`05` §"The engine") and all assume World C is already gone (`00`/`01`). Amounts are `Money`/`NewMoney` (ISO-4217-exponent-aware; XOF exponent 0 → no ×100).

### Option A — Grain-aligned: `rent_payments` stays the sub-ledger, `financial.invoices` becomes the receivable-of-record *generated from it*

Keep `rent_payments` as the operational sub-ledger (obligation+settlement+clearance+composition, exactly as today). Project a `financial.Invoice` **from** each obligation (first-payment row and/or recurring period) as the receivable-of-record and the thing the documents module renders — i.e. make representation #2 a **derived, issued document over** representation #1, not a competing writer.

- **Pros:** keeps the entire shipped importer + sub-ledger machinery (period_index, applications, clearance, arrears) untouched — **no import rewrite of the write path**; delivers the `/invoices` resource *with real data*; gives per-document dunning + immutable issued invoice; closes the charge-leg gap (`05` §"integrity gap") by posting the charge when the invoice issues. Lowest blast radius.
- **Cons:** two persisted representations of the obligation still coexist (sub-ledger row + issued invoice) — the projection must be kept consistent (a real "which is truth for `amount owed`?" question — the row remains truth, the invoice is the *issued snapshot*); doesn't fully "collapse into one".
- **Migration/backfill:** import still writes `rent_payments`; invoices are generated (idempotently) from rows at/after import — reconcilable by re-projection (aligns with repo pref for re-import/self-healing over backfill scripts). Blast radius mostly in a new projector + the §1.7 schema delta (`invoice_type += vendor`) + documents re-point.
- **Relation to shipped design:** this is essentially `06`'s **grain-aligned** end-state made receivable-visible, and matches `05` §"Source-of-truth layering" (invoice = issued obligation snapshot; ledger = projection).

### Option B — Invoice-centric: `financial.Invoice` becomes the obligation, `rent_payments` demoted to settlement

`05`'s original target. Rent obligations (first payment + each recurring period) become immutable `financial.Invoice` rows; payments allocate against them; `rent_payments` (if kept at all) records only settlement.

- **Pros:** textbook-clean single receivable; ledger completeness by construction; per-invoice and account-level settlement both natural; the fee engine and proforma→first-invoice lifecycle land where designed.
- **Cons:** **the full import rewrite** (§2.5) — 1 processor + 3 supporting services of bug-fixed logic re-expressed against invoices+allocations; must re-home or rebuild period-matching, clearance (`pending/cleared/reversed`), `applications`, opening-balance, placeholder-overwrite, installment-summing. Highest blast radius; highest risk of a reconciliation regression on real KCRA data.
- **Migration/backfill:** clear-and-re-import *is* the migration — but only after the importer emits invoices+allocations that **reconcile** to today's `rent_payments` totals. This is exactly what the spike must prove.
- **Relation to shipped design:** fights the deliberate sub-ledger/GL split (`06`); worth it only if the spike shows the rewrite is cheap.

### Option C — Collapse into one unified obligation-ledger (`rent_payments` absorbs the receivable role; retire `financial.invoices` as a resource)

Given that `rent_payments` **already** carries line items, composition, period matching, clearance, and a GL link — and `financial.invoices` is empty for real agencies — make `rent_payments` the single obligation-ledger for rent, add the missing "issued/immutable" semantics to it, render from it (already the case, §1.5), and **retire the `/invoices` REST resource** for the rent domain (keeping `financial.invoices` only for genuinely non-rent AR: maintenance/utility/penalty/deposit).

- **Pros:** removes a whole representation instead of reconciling two; zero import rewrite (importer already targets `rent_payments`); matches operational reality and what agencies already see; smallest net entity count.
- **Cons:** inverts the shipped intent that the receivable-of-record lives in the leaf `financial` module; `rent_payments` grows more invoice-like (immutability/issue semantics on a mutable operational row is awkward); accounting/reporting that expects a `financial.invoices` receivable must read the sub-ledger instead; sunk design cost in the `financial` invoice stack (routes, recurring cron, handlers).
- **Migration/backfill:** minimal data movement; mostly deprecating/retargeting the `/invoices` resource and formalising issue/immutability in `rental`.

### Recommendation

**Ship Option A (grain-aligned, invoice-as-issued-projection), and run the Option B spike (§5) before ever committing to B.** Rationale:

- A delivers every business outcome `05`/`06` care about — real `/invoices` data, immutable issued invoice, proforma→first-invoice, per-document dunning, closed charge-leg — **without** touching the import write path, so it is schedulable now at low risk. It is `06`'s recommended grain-aligned path made receivable-visible.
- B remains attractive for its cleanliness but is **gated on the spike**: only if the one-processor spike shows the importer can emit invoices+allocations that reconcile to KCRA's `rent_payments` totals cheaply does B become viable. If the spike is expensive, A already delivered the outcomes.
- C is the fallback if A's dual-representation consistency proves more painful than expected — it is the "reduce representations, not add" move `05` §"Duplication to avoid" argues for, but it is the most disruptive to the shipped `financial`-as-receivable intent, so it should be a deliberate reversal, not a default.

Do **not** re-propose retiring the `invoice` module — that is done (`00`/`01`, PR #591 + 5b in prod). Do **not** re-propose the fee engine — it is shared by all options and specced in `05`.

---

## 5. Open questions, risks, and the spike plan

### 5.1 Questions the spike must resolve before any implementation is scheduled

1. **Reconciliation feasibility (the decider).** Can the `renter_payment` importer emit invoices + payment/allocations that reproduce today's `rent_payments` totals **row-for-row and total-for-total** on real KCRA data, including opening-balance, placeholder-overwrite, and installment-summing? If not cheaply, B is out.
2. **Where do period-matching + `applications` + clearance live** under an invoice model — on the invoice, on a new allocation table, or still on a settlement row? (`05` Open Q3: per-invoice vs account-level settlement — both are needed for dunning + terminated-lease reporting.)
3. **First-payment immutability vs mutability.** `rent_payments` first-payment rows are mutated by import (placeholder-overwrite, installment-summing). An immutable `financial.Invoice` cannot be mutated — how does re-import reconcile? (Re-issue? Cancel+reissue? This is the sharpest tension between B and the existing importer.)
4. **First Invoice composition on `financial.Invoice`.** Carrying the first-payment composition as line items on `invoice_type='rental'` (`05` §Impact A; §1.7 — no new type value); does the documents render path work from a `financial.Invoice` for a CI tenant with no regression vs the `rental_invoice` assembler KCRA uses today (`01` Follow-up #1)?
5. **Two recurring stacks** — the `rent_payments` schedule vs the `recurring_invoice_generation_service` cron. Which becomes the recurring receivable? (`05` Open Q5.) They currently run independently; consolidation must pick one.
6. **Dead seam decision** — rebuild `financial_service_adapter.CreateRentInvoice` (synchronous, dependency-correct) or a `lease.agreed`→financial event? (`05` Open Q2.)

### 5.2 Risks

| Risk | Why it matters | Signal to watch |
|---|---|---|
| Reconciliation regression on real data | KCRA already lost ~1 440 rows once; the summing logic is load-bearing | Spike must diff invoice+allocation totals vs `rent_payments` per lease |
| Immutability ↔ mutable-import collision (Q3) | Re-import mutates rows; invoices can't be mutated | Whether re-import needs cancel+reissue plumbing |
| Losing sub-ledger machinery | period_index/applications/clearance are shipped features | Feature parity checklist against `rent_payment.go` |
| Money mis-scaling | XOF exponent 0 — any ×100 assumption corrupts totals | All amounts via `NewMoney`; assert on XOF totals |
| Dual-representation drift (Option A) | Sub-ledger row vs issued invoice can diverge | Reconciliation query row=invoice |

### 5.3 Proposed spike experiments (prototype + measure — NOT ship)

Run on a throwaway branch against a **clone** of the dev DB; read-only against prod. Each experiment has an explicit measurement and exit criterion.

1. **SPIKE-1 — Parallel invoice emission (the core bet).** Build **new** invoice-aware activity-1 + activity-2 processors behind `import.invoice_model_enabled` (§2.6; legacy processors untouched): activity 1 issues **First / Recurring Invoices**, activity 2 creates payments + allocations against them. Run the legacy and invoice paths over the **same KCRA DB clone** and diff. **Measure:** per-lease and grand-total obligation & paid amounts, invoices vs today's `rent_payments` (must match exactly, XOF via `NewMoney`). **Exit:** reconciles for opening-balance, placeholder-overwrite, and installment-summed leases, or a quantified list of what doesn't.
2. **SPIKE-2 — Edge-case matrix.** Drive the three known-hard cases (opening balance; manual placeholder later absorbed by an imported actual; multi-installment `(lease,due_date)` sum) through SPIKE-1. **Measure:** count of rows/invoices produced + final status per case vs the legacy path. **Exit:** each case reproducible under invoices+allocations, or documented as a blocker.
3. **SPIKE-3 — Immutability reconciliation (Q3).** Re-run the import twice (clear-and-re-import) against the invoice model. **Measure:** does re-import produce duplicate invoices, mutate immutable ones, or need cancel+reissue? **Exit:** a concrete re-import strategy for immutable invoices, with its cost.
4. **SPIKE-4 — Render parity (Q4).** Render a KCRA invoice PDF from a **First Invoice** (`financial.Invoice`, §1.7) via the documents path and diff against today's `rental_invoice` assembler output (dates DD/MM/YYYY, XOF, line items). **Measure:** field-level diff. **Exit:** no regression, or a list of template gaps.
5. **SPIKE-5 (Option A control) — Invoice-as-projection.** Prototype generating a `financial.Invoice` **from** existing `rent_payments` rows (no import change). **Measure:** effort + consistency-maintenance cost vs SPIKE-1's rewrite cost. **Exit:** a head-to-head cost comparison A vs B — the input to the go/no-go.

**Decision gate:** if SPIKE-1/2/3 reconcile cheaply → B is viable; else ship A (SPIKE-5 path) and shelve B. Either way the fee engine (`05`) and the completed World-C retirement (`00`/`01`) stand.

---

## 6. Out of scope for this spike

- **Any production code change, migration, or data mutation.** This is scoping + prototyping-in-a-scratch-branch only; measurements come from a DB clone, prod access is read-only.
- **The fee-calculation engine** (`feecalc.Calculate`, `CatalogFee` extensions) — designed in `05`, shared by all options, not re-litigated here.
- **The `invoice`-module retirement** — done (`00`/`01`, PR #591 + 5b in prod). Not reopened.
- **Non-rent AR** (maintenance/utility/penalty/deposit invoices) — those legitimately stay in `financial.invoices` regardless of the rent decision.
- **Vendor invoices / accounts payable** (feedback #3) — the *model* must accommodate them (just `invoice_type='vendor'`, §1.7) and the target data flow (§3) already shows they ride the same pipeline; but **vendor-AP import + workflow are not prototyped by this rent spike**. They are a separate lane that the naming decision here simply must not preclude.
- **Conditional composition, discounts, discretionary commission, `operator_parameters`/`fixed_per_unit`, per-composition override, `recurring_fees` auto-attach** — deferred in `05` §"Scope boundary".
- **Owner-disbursement / expense import paths** — import activities 3 & 4 (§2.0); separate ledger-eligible job types; not part of the rent-obligation question.
- **Picking the final target model** — this doc recommends A + a B-spike; the *commitment* to A, B, or C is the decision the spike unblocks, not a decision made here.
- **Frontend / `/invoices` UI changes** — follow the model decision.

---

## 7. Grounding index (what this doc was verified against)

**Schema / migrations:** `20250828120007_rental_tables.sql:122` (rent_payments base); `20260605162704_add_applications_to_rent_payments.sql` (+`…162705` trigger); `20260504000001_add_payment_type_to_rent_payments.sql`; `20260601000003_rent_payment_pending_intent_columns.sql`; `20250828120006_financial_tables.sql:6` (financial.invoices, `invoice_type` CHECK `:18`).

**Live dev DB (read-only, `maagi-postgres-dev`/`maagi_db`):** KCRA (`d0cfb0c3-…`) 4 593 `rental.rent_payments`, **0** `financial.invoices`, 7 `documents_management.documents(document_type='invoice')`; all-tenant 11 invoices (MAAGI Demo only), 686 `financial.transactions`, 7 `financial.recurring_invoice_schedules`.

**Domain / services:** `rental/domain/rent_payment.go:60-173` (fused row, line items, kind, period_index, clearance, FK links); `rental/application/services/lease_service.go:785,823,830,834,841-842,1647,1691,1698`; `rental/infrastructure/adapters/financial_service_adapter.go:249,252,268` (dead seam).

**Import path:** `import/infrastructure/processors/{lease_import,lease_onboarding_import,legacy_combo_import,renter_payment_import}_processor.go` + `cadence_import_helpers.go`; `import/application/services/{ledger_posting_service,matcher_import_hook,payment_kind_classifier,first_payment_composition_validator,import_orchestrator}.go` (file:line in §2). Grep-confirmed: no `financial.invoices` write anywhere in `internal/modules/import`.

**Financial receivable / render:** `financial/presentation/routes/financial_routes.go:66-96` (invoice routes); `financial/presentation/handlers/invoice_handler.go:149`; `financial/application/services/recurring_invoice_generation_service.go:183,456`; `cmd/api/bootstrap/modules/financial.go:509-510` (cron); `documents/application/services/assemblers/rental_invoice_assembler.go`.

**Prior docs (cited, not re-proposed):** `05-fee-calculation-engine.md`, `06-invoice-centric-impact.md`, `07-retire-invoice-module.md`; `00-implementation-plan.md`, `01-progress-update.md`; `docs/architecture/{transactions-ledger-event-driven-architecture,account-ledger-swad,rental-management-architecture}.md`; `docs/implementation/agency/bulk-import/legacy-migration/transactions-and-payment-center/P4-writer-audit.md`.
