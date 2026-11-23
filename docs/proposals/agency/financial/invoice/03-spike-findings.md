# Invoice-Centric Consolidation — Spike Findings (Analytical Pass)

**Status:** Findings (read-only analytical spike — no code changes, no DB writes). Executes the plan in [`02-consolidation-spike.md`](./02-consolidation-spike.md) §5 (questions Q1–Q6) and delivers the Option A-vs-B go/no-go.
**Companion to:** [`02-consolidation-spike.md`](./02-consolidation-spike.md) (the plan), [`00-implementation-plan.md`](../../../../implementation/agency/financial/invoice/00-implementation-plan.md) / [`01-progress-update.md`](../../../../implementation/agency/financial/invoice/01-progress-update.md) (the completed `invoice`-module retirement).

---

## Revision History

| Date | Change | Author |
|---|---|---|
| 2026-08-02 | Initial findings. Analytical pass over the `02` spike plan: three read-only research streams (Q1 reconciliation feasibility + KCRA data profiling; Q2/Q3/Q4 model fit; Q5/Q6 + blast-radius) against code + the live dev DB. Verdict: **ship Option A now (S–M, no importer risk); Option B feasible-with-caveats but its reconciliation gate is currently un-testable on dev data — hold until a settlement-bearing clone spike.** No production code, no DB mutations. | Platform engineering |
| 2026-08-02 | **Settlement-bearing re-measurement** after renter payments were imported into dev (resolves blocker #2). The reconciliation gate is now testable and **passes on real data**: 15 258/15 262 rows reconcile (`SUM(applications)` = JSONB `amount_paid`), including 307 multi-receipt rows → the append-only journal *is* an allocation ledger. Option B's data feasibility is now **proven**; its condition narrows from *feasibility* to *cost*. Blocker #1 (JSONB-not-numeric) reinforced. New "Update" section + expanded "condition on B". | Platform engineering |

---

## Executive summary + go/no-go

The analytical spike **confirms `02`'s recommendation with evidence, and surfaces two facts that change how any future Option-B spike must be run.**

- **GO — Option A (project `financial.Invoice` from `rent_payments`).** S–M effort, **zero import write-path change**, no reconciliation risk on real data. Delivers the outcomes `05`/`06` care about: real `/invoices` data, an immutable *issued* invoice, per-document dunning, proforma→First Invoice, and the closed charge-leg. Recommend proceeding (a SPIKE-5-style prototype or straight to build).
- **HOLD → DE-RISKED — Option B (invoices become the obligation).** *Model-wise* it is feasible: every KCRA construct maps losslessly to invoices + payment/allocation **if** (a) schedule/first invoices stay **draft-until-settled** and (b) installments/multi-receipts become **allocations, not in-place mutation** — which dissolves the immutability tension. B is still **L–XL**. Originally its reconciliation gate was un-testable (dev had no settlement rows). **→ Update: renter payments have since been imported, and the gate now PASSES on real data (15 258/15 262 rows reconcile) — see the [Update](#update--settlement-bearing-re-measurement-renter-payments-now-imported) section.** B's condition therefore narrows from *feasibility* (proven) to *cost/ROI* (the L–XL importer rewrite) + the unshipped allocation table.

**Two hard measurement blockers for any future code spike (independent of the model choice):**

1. **Reconcile on the JSONB `amount_due`/`amount_paid` family, never the numeric `total_amount`/`paid_amount` columns.** For KCRA the numeric family is **uniformly zero**; a harness reading it would report a false "perfect zero" reconciliation. (This also corrects `02` §1.3, which cited `total_amount − paid_amount` as the outstanding formula — true by convention, but on KCRA data both operands are 0 and the truth is in JSONB.)
2. **The dev clone contains only the obligation leg.** `source='import'` = 0, `import_job_id` = 0, `applications` all empty. Settlement-side reconciliation (the whole point of the gate) **cannot be measured on the current dev DB**.

---

## Update — settlement-bearing re-measurement (renter payments now imported)

Renter payments have since been imported into the dev DB, adding the activity-2 settlement leg that was missing (blocker #2). Re-measured read-only:

| Metric | Obligation-only (original) | After renter-payment import |
|---|---|---|
| rows / leases | 4 593 / 640 | **15 262 / 640** |
| rows with `applications` | 0 | **12 143** (1 receipt → 11 836; 2 → 297; 3 → 10) |
| status paid / partial / pending | 4 / 0 / 4 589 | **10 615 / 1 532 / 3 115** |
| multi-row `(lease,due_date)` periods | 0 | **101** |
| JSONB due / paid (XOF) | 1.64B / 1.05M | **4 403 687 250 / 4 038 510 391** (~91.7% collected) |
| numeric `total_amount` / `paid_amount` | 0 / 0 | **still 0 / 0** |
| `source='import'` / `financial_transaction_id` | 0 / 0 | **still 0 / 0** |

**Decisive reconciliation — the allocation mapping is lossless on real data.** Per row, `SUM(applications[].amount)` vs JSONB `amount_paid`: **15 258 / 15 262 match exactly**. The **4** mismatches are the pre-import manual settlements (net gap **1 050 000 XOF** = the original paid total) that predate the journal; **partial and pending rows have 0 mismatches**. So the append-only `applications` journal **is** a normalized allocation ledger — each entry → one Payment+Allocation, including the **307 multi-receipt** rows. This is exactly Option B's settlement model, now validated on 15 258 real KCRA rows rather than argued from code.

**Blocker #1 stands (reinforced):** numeric money columns are **still 0** even after a full settlement import — truth remains in the JSONB `amount_due`/`amount_paid` family. Any harness or new importer must read JSONB, never `total_amount`/`paid_amount`.

**Blocker #2 resolved — informatively.** This import settled via the **matcher / `applications`** path (`source` stayed `manual`, `import_job_id`/`financial_transaction_id` still 0) — i.e. the **modern append-only path**, not the legacy in-place-mutation paths. That is favorable for B (append-only maps to allocations without mutating the obligation), but it means three legacy paths remain **unexercised** here (see B2 below).

### The condition on B, expanded

B was held for two reasons: it is (a) **L–XL** and (b) its **settlement reconciliation gate was un-testable** (0 settlement rows). Decomposed into concrete gates, with status after the import:

| Gate | What it asks | Status now |
|---|---|---|
| **B1 — Data feasibility (the Q1 decider)** | Can invoices + allocations represent KCRA's real obligation **and settlement** losslessly? | **GREEN.** Obligation leg proven earlier; settlement leg now proven — 15 258/15 262 reconcile; 307 multi-receipt → N allocations; only 4 legacy pre-journal rows excepted. |
| **B2 — Legacy in-place-mutation paths** | opening-balance, placeholder-overwrite (money reset), installment-summing on `source='import'` rows | **AMBER — unexercised.** This import used the append-only path (`source='manual'`), so these three weren't triggered. Either they are vestigial for current imports, or a `legacy_combo`/import-stamped run is needed to confirm they too map cleanly. |
| **B3 — Immutability / re-import** | Can obligations stay immutable under clear-and-re-import? | **GREEN-ish.** Settlement is append-only → allocations, no obligation mutation observed; draft-until-settled + cancel+reissue-only-for-post-issue-corrections holds and is now empirically consistent (no in-place money resets in the data). |
| **B4 — Importer rewrite (SPIKE-1, code)** | Can a *new* invoice-aware processor **produce** the reconciling shape cheaply? | **RED — unbuilt.** The reconciliation proves the target is representable, **not** that the rewrite is cheap. This is now the **binding** gate. |
| **B5 — `financial.payment_allocations` table** | The normalized allocation ledger (proposal #12) | **RED — unshipped.** Prerequisite for per-invoice settlement, dunning, and B. |

**Net shift:** B was gated on *feasibility ∧ cost*. **Feasibility is now largely established on real data** (B1 green, B3 green). The binding condition narrows to **cost/ROI** (B4 — the importer rewrite) plus the **allocation table** (B5), with a small residual to confirm the **legacy import-stamped paths** (B2). Option B is **no longer a feasibility gamble** — it is an ROI decision: pay an L–XL importer rewrite (+ allocation table) for the last ~20% (single obligation record, true obligation/settlement split, authoritative immutable invoice) that Option A does not deliver.

### Does this change the proposal?

**Same shape, higher confidence:**
- **Ship Option A now** — unchanged; the settlement data doesn't affect A's low-risk, high-value profile.
- **Option B is materially de-risked** — the data feasibility the spike existed to test is proven. Schedule it on **ROI grounds** when the L–XL importer rewrite is worth the remaining ~20%. Before committing, still: build `payment_allocations` (B5), prototype the parallel processor and re-reconcile (B4), and run one `legacy_combo`/import-stamped pass to exercise the three legacy paths (B2).

---

## Method & the data caveat (read this first)

Three read-only streams: **(1)** Q1 reconciliation + KCRA profiling (code + `psql`), **(2)** Q2/Q3/Q4 model fit (code), **(3)** Q5/Q6 + blast-radius (code + one `psql` count). DB access was SELECT-only via `podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db` (dev double-g; superuser bypasses RLS). Nothing was written; no files outside this doc.

**Caveat that framed the initial numbers below (now partly superseded):** at the time of the initial pass the dev KCRA snapshot was the output of **activity 1 only** (Legacy System Import → `CreateLease` → schedule + first-payment rows); activity 2 (Renter Payments import) had not been run, so the settlement edge cases had zero rows and had to be reasoned from code. **This has since changed** — renter payments were imported and the settlement leg was re-measured on real data (see the [Update](#update--settlement-bearing-re-measurement-renter-payments-now-imported) section above, which supersedes the "settlement leg un-testable" conclusions in Q1). The obligation-leg numbers below remain accurate.

---

## Q1 (DECIDER) — Can invoices + allocation reproduce KCRA's `rent_payments`?

### KCRA profile (tenant `d0cfb0c3-…`, XOF exponent 0 — no ×100)

| Metric | Value |
|---|---|
| Total rows / distinct leases | **4 593 / 640** |
| `payment_kind` | recurring **3 953**, first_payment **640** |
| `source` | manual **4 593** · import **0** · import_job_id **0** |
| `status` | pending **4 589**, paid **4** |
| Opening-balance rows | **0** |
| Placeholder rows (`manual ∧ pending ∧ paid_amount=0`) | **4 589** |
| Installment groups (`(lease,due_date)` >1) | **0** |
| Multi-application (`jsonb_array_length(applications)>1`) | **0** (every row `applications=[]`) |
| first_payment rows carrying `line_items` | **640 / 640** |
| `financial_transaction_id` / `payment_id` populated | **0 / 0** |
| **Numeric money** `SUM(total_amount)`, `SUM(paid_amount)` | **0 / 0** |
| **JSONB money** `SUM(amount_due)` / `SUM(amount_paid)` | **1 637 487 750 / 1 050 000 XOF** |
| — of which recurring due / first_payment due | 1 212 481 250 / 425 006 500 |

640 leases each have exactly one first-payment row (composition e.g. `security_deposit 6 500 000` + zero-valued fee lines — fees stubbed pending the fee-catalog reader); 308 leases are first-payment-only (grandfathered / schedule suppressed); the rest carry 2–55 recurring periods. Only **4 rows** are settled (manual app-path, not import).

### Per-edge-case mapping (Invoice = obligation · Payment = receipt · Allocation = link)

| Construct | KCRA rows | Maps to | Verdict |
|---|---|---|---|
| First-payment composition | 640 | one `Invoice(type=rental)` + `line_items` 1:1; settlement → Payment+Allocation | **Lossless** (the row already *is* an invoice-with-lines) |
| Recurring schedule | 3 953 | one recurring `Invoice` per period; `period_index` → invoice period | **Lossless** (obligation leg) |
| Opening-balance | **0** | distinct unpaid `Invoice` | Lossless in code; **data-absent in dev** |
| Placeholder-overwrite | 4 589 (pre-overwrite) | draft invoice edited to actuals | **Lossless iff draft-until-settled**; lossy (cancel+reissue) if issued eagerly |
| Installment-summing | **0** | one invoice + **N allocations** (not in-place mutation) | **Lossless & cleaner**; **data-absent** — this is the case that once dropped ~1 440 rows / ~478M XOF |
| Multi-application | **0** | each `applications[]` entry → one allocation | **Lossless** (allocation table = normalized `applications`); data-absent |

### Q1 rating: **FEASIBLE-WITH-CAVEATS**, and the dev-data gate is presently **half-testable**

Obligation leg (present in dev): reconciles, largely lossless — 4 593 obligations, grand total **1 637 487 750 XOF** reproducible exactly via `NewMoney`. Settlement leg (the edge cases): **0 instances in this clone**, so the reconciliation gate is only half-testable here. B's sign-off requires re-running on a clone seeded with real import-sourced settlement — especially the installment-summing case that caused the prior regression.

> **Superseded — settlement leg now measured.** Renter payments were subsequently imported; the settlement leg reconciles losslessly on real data (15 258/15 262 rows). See the [Update](#update--settlement-bearing-re-measurement-renter-payments-now-imported) section, which upgrades this rating from FEASIBLE-WITH-CAVEATS to **feasibility proven** for the dominant (append-only/matcher) settlement path.

*Code anchors:* `renter_payment_import_processor.go` opening-balance `:862-909`, placeholder detect `:944-946`/adopt `:993-1001`, installment `:951-992` + status relaxation `:1079-1083`, matcher `:1492-1610` (`AppendApplication:1571`); `rent_payment.go` `LineItem:65-83`, dual money `:93-94`, applications `:175-180`; mint `lease_service.go:823,830,834,1647,1691,1698`.

---

## Q2 — Where do period-matching + `applications` + clearance live under an invoice model?

Today all fused on the `rent_payments` row: `period_index` (`rent_payment.go:168-173`), append-only `applications` JSONB (`:175-180`; `20260605162704`), and clearance (`clearance_status ∈ {pending,cleared,reversed}`, `unapplied_amount`, pending-intent trio — `:140-158`, `20260601000003`). **Note:** the trigger that maintained `paid_amount = SUM(applications)` was **later dropped** (`20260606151009`, per the processor comment ~`:1583`) because it clobbered the manual modal flow — recompute is now manual in app code. Any allocation model must re-implement that recompute, not lean on a trigger.

**Target home:** period → the **Invoice** (reuse `period_start/end` + a `sequence_no`); `applications` + `paid_amount` → a **new `financial.payment_allocations`** table (append-only `payment_id, invoice_id, amount, applied_at, receipt_id, method`); clearance/pending → the **Payment** record; `unapplied_amount` → **credit balance** via the existing `OverpaymentPolicy` + `Lease.HoldCredit`.

**Structural blocker:** there is **no allocation table** and `financial.payments` has a **single `invoice_id` FK** (`20250828120006:87`) — many-receipts-to-one-period and one-payment-across-periods have no home today. The allocation table is designed-but-unshipped (framework proposal item #12, `01-framework-proposal.md:2608`). Credit balance currently lives on `rental.leases`, invisible to the leaf `financial` module.

---

## Q3 — First-payment immutability vs mutable re-import

Two mutating behaviours both **mutate a `rent_payments` row in place**: placeholder-overwrite resets `amount_due`/`amount_paid`/`status` (`:993-1001`); installment-summing accumulates with a transient paid→partial demotion (`:951-992`, `:1079-1083`). Domain immutability is enforced: `AddItem`/`RemoveItem` require `Status==Draft` (`invoice.go:301-303,340-342`); `Cancel` rejected once `Paid` (`:499-505`).

**Verdict — draft-until-settled + narrow cancel+reissue:**
- Because prod is **cleared and re-imported** (not incremental), the migration never mutates an *issued* invoice — it recreates the world. Issue schedule/first invoices in **`Draft`**; while draft, placeholder-overwrite is a legal line-item edit (fits the data — 4 589/4 593 rows are exactly these unsettled placeholders). Finalise/issue at end of activity-1 or lazily on first render.
- **Installment-summing needs no invoice mutation** under the target model — it becomes append-only Payment+Allocation rows; the `:1079-1083` demotion hack disappears. The sharpest tension `02` flagged **dissolves**: don't mutate, allocate.
- **Cancel+reissue** is required only for the narrow "amount corrected *after* an invoice was issued" case — real but not on the migration path; plumbing that doesn't exist today.

---

## Q4 — First Invoice composition + render parity

**(a) Composition — GREEN.** `financial.Invoice` already carries `Items []InvoiceItem` (`invoice.go:78,300`; table `20250828120006:55-78`); `invoice_type='rental'` is already valid (CHECK `:18`) — the "First Invoice" needs **no new type value** (confirms `02` §1.7). Source builder exists (`BuildFirstPaymentLineItems`, `lease_settings_resolver.go:269-315`). Gaps (definable, not blockers): rental `LineItem.Code/Kind` → invoice `item_type/category` mapping; `int64` minor-units → `Money` (XOF exp 0, no precision risk); fee amounts currently stubbed to 0 pending the fee-catalog reader (pre-existing).

**(b) Render — AMBER; do NOT switch to the generic assembler.** Rendering a CI invoice via the generic `InvoiceAssembler` (`invoice_assembler.go`) **regresses**: it hardcodes ISO dates (`:62-63,93-96`) with no `TenantCountryReader` — undoing `01` Follow-up #1 (DD/MM/YYYY for CI) — and omits the Avis d'Échéance field set (tenant/property/owner codes, `period`, amount-in-words, signature block, arrears, `__entity_context` naming) that only `RentalInvoiceAssembler` produces (`rental_invoice_assembler.go:200-269`). **Recommendation:** keep `RentalInvoiceAssembler` + its shipped country-aware template and **re-point its data source from `rent_payments` to `financial.Invoice`** (arrears from sibling invoices) — do not adopt the generic assembler.

---

## Q5 — Two recurring stacks: which is the real recurring receivable?

- **Stack (a)** — `rental` schedule via `generatePaymentSchedule` (`lease_service.go:1647,1691,1698`), cadence from the lease profile, runs for **every** lease at creation, writes `rent_payments`. **This is the real engine.**
- **Stack (b)** — `financial` recurring-invoice cron `0 0 6 * * *` (`bootstrap/modules/financial.go:508-517`) → `RecurringInvoiceGenerationService` (`:183`, hard-coded `Type:"rental"` `:149`), fires only when a `financial.recurring_invoice_schedules` row exists. Those rows are created **only** via `POST /recurring-schedules` — **no rental/import code ever creates one**.

**Live evidence:** all **7** `recurring_invoice_schedules` belong to *MAAGI Demo* (`550e8400-…`); **KCRA has 0**. Stack (b) is **demo-only**. **Verdict:** stack (a) becomes the recurring receivable (A: projector issues one invoice per period row; B: the new activity-1 processor emits recurring invoices). Stack (b)'s cron is redundant for rent — narrow it to genuine ad-hoc non-rent recurring AR or deprecate it.

---

## Q6 — The dead `rental→financial` seam: rebuild vs event

`InvoiceServiceAdapter.CreateRentInvoice` (`financial_service_adapter.go:237-252`, lossy per its own comment `:249`) and `MarkInvoiceAsPaid` (`:268` no-op) are constructed only inside `IntegrationConfig` (`integration_config.go:201`), which is a "legacy path not wired into production" (`:157-168`) — **confirmed dead on this branch** (no callers of `NewIntegrationConfig`/`Get*WithIntegration`).

**Verdict — use a domain event (`lease.agreed`/`rent.scheduled` → `financial`), not a rebuilt adapter.** It matches the repo's event-driven norm (outbox/inbox; the `rent_payments`→`financial.payments` link is already event-bridged; `CreateInvoice` already emits `invoice.created`), and it **preserves `financial` as the compile-time leaf** (no new `financial→rental` import). **Wiring caveats:** the new event type **must be bound to a JetStream stream subject in `event_streams.json`** or publishes silently time out; add a `financial` inbox consumer that calls `CreateInvoice`; and **delete the dead adapter + integration config** under either option (the no-op `MarkInvoiceAsPaid` is a trap).

---

## Option A vs B — blast-radius & effort

| | **Option A — invoice-as-projection** | **Option B — invoice-as-obligation** |
|---|---|---|
| New code | one projector (or `rental`-event consumer): `rent_payments` → issue `financial.Invoice` idempotently | 2 parallel processors behind `import.invoice_model_enabled` (§2.6) + **new `payment_allocations` model** + re-homed period/clearance |
| Changed code | documents re-point to render from `financial.Invoice` (with fallback); charge-leg posting on issue | 4 supporting services (`classifier`, `validator`, `matcher`, `ledger_posting_service`) re-pointed; edge cases re-expressed; immutability/re-import plumbing |
| Import write path | **untouched** | fully re-expressed (the dominant cost) |
| Migration | **one line** `invoice_type += vendor` (+ optional `sequence_no`, `rent_payment_id` link); no backfill | `+= vendor` + new allocation table + invoice line/period/linkage cols; "migration" = clear-and-re-import **after** reconciliation proven |
| Reconciliation gate | none (re-projectable) | **mandatory** on a settlement-bearing clone (currently un-testable — Q1) |
| Seam (Q6) | projector can subscribe to the event | event handler issues invoices in the live app too |
| **Effort** | **S–M** | **L–XL** |

**What only B delivers (honest trade-off):** a single obligation record (A persists two — sub-ledger row + issued snapshot, which can drift); true obligation/settlement separation (§3 rule 1); an immutable *authoritative* invoice (A's invoice is a snapshot over the still-authoritative row); ledger completeness by construction. **A buys ~80% of the business outcomes at a fraction of the blast radius; B's remaining ~20% costs an L–XL importer rewrite whose viability is exactly what the settlement-bearing spike must prove.**

---

## Recommendation & the next gate

1. **Proceed with Option A** (build, or a bounded SPIKE-5 prototype first): projector + charge-leg-on-issue + documents re-point (re-sourced `RentalInvoiceAssembler`, Q4b) + the one-line `invoice_type += vendor`. Low risk, real `/invoices` data, keeps the shipped sub-ledger machinery intact.
2. **Do not commit to Option B** until a code spike runs SPIKE-1/2/3 on a **settlement-bearing (prod-shaped) clone** — the dev DB cannot exercise opening-balance / placeholder-overwrite / installment-summing / multi-application (all 0 rows). Any such spike **must** reconcile on the JSONB money family and must key invoices on `(lease, period)` + allocations on receipt id to stay re-import-safe.
3. **Independent of A/B:** build the **`financial.payment_allocations`** table (proposal #12) — it is the prerequisite for per-invoice settlement, dunning, and B; and **delete the dead `financial_service_adapter` + `integration_config`** path.
4. **Design outputs to carry forward:** immutability resolves via **draft-until-settled + allocations** (cancel+reissue only for post-issue amount corrections); recurring receivable = stack (a); rental→financial via a **`lease.agreed` event** (bound in `event_streams.json`), not the adapter.

---

## Grounding index

**Live dev DB (read-only):** KCRA `d0cfb0c3-…` — 4 593 `rental.rent_payments` (640 leases; 640 first_payment + 3 953 recurring; 4 589 placeholder; 0 opening-balance/installment/multi-application; numeric money 0, JSONB due 1 637 487 750 / paid 1 050 000 XOF); `financial.recurring_invoice_schedules` 7 rows all in MAAGI Demo, **0 for KCRA**.

**Import:** `import/infrastructure/processors/renter_payment_import_processor.go` (`:862-909`, `:944-1020`, `:951-992`, `:1079-1083`, `:1155-1161`, `:1492-1610`); `import/application/services/{ledger_posting_service,matcher_import_hook,payment_kind_classifier,first_payment_composition_validator}.go`.

**Rental:** `domain/rent_payment.go` (`:65-83,93-94,109-113,140-180`); `application/services/lease_service.go` (`:823,830,834,1647,1691,1698`); `lease_settings_resolver.go:269-315`; `domain/applications.go:87-97`; `infrastructure/adapters/financial_service_adapter.go` (`:237-275`) + `integration_config.go` (`:157-168,201`).

**Financial:** `domain/invoice.go` (`:17,44-45,78,300-342,410-432,499-552`); `application/services/recurring_invoice_generation_service.go` (`:51,149,183`); `bootstrap/modules/financial.go:508-517`; routes `financial_routes.go:242-248`.

**Documents:** `assemblers/rental_invoice_assembler.go` (`:187-269`), `assemblers/invoice_assembler.go` (`:31-96`); `bootstrap/modules/documents.go:370,400-414`.

**Migrations:** `20250828120006_financial_tables.sql` (`:18` invoice_type CHECK, `:55-78` items, `:87` payments FK); `20250828120007` (rent_payments); `20260605162704`/`…162705` (applications + retired trigger); `20260606151009` (trigger drop); `20260601000003` (pending-intent).

**Prior docs:** `02-consolidation-spike.md`, `05-fee-calculation-engine.md`, `06-invoice-centric-impact.md`; `01-framework-proposal.md:1557,2608` (#12 allocations, credit balance).
