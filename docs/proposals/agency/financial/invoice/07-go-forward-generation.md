# Go-Forward Invoice Generation — Proposal

**Status:** ✅ **Approved 2026-08-03 — implementation in progress (G1).** All 10 decisions resolved (§7); credit home = **`financial` credit balance**.
**Branch:** `feat/invoice-projection`
**Builds on:** Phase 0 (settlement + flexible composition model, all shipped on this branch): [`06-invoice-domain-model.md`](./06-invoice-domain-model.md), and the target model [`05-invoice-first-target-model.md`](./05-invoice-first-target-model.md). Rules from `docs/proposals/customizations/`.

---

## Revision History

| Date | Change | Author |
|---|---|---|
| 2026-08-03 | Initial proposal for the go-forward generation phase: First Invoice at lease activation + rolling recurring generation, with worked examples for both. Awaiting approval. | Platform engineering |
| 2026-08-03 | Expanded §1 with a **CIV scenario catalogue** (§1.3) grounded in `03-civ-agency-validation.md`: 4 worked scenarios (residential<500k Registration/advance, residential<500k Legalization/arrears, residential≥500k quarterly/advance, commercial+key-money/advance) with full composition tables, totals, and a prioritized **feecalc extension roadmap** the scenarios imply. Added billing-basis + prepaid/arrears decisions. | Platform engineering |
| 2026-08-03 | Agency review applied: **(a)** corrected the Légalisation track — **no registration fee** (flat 5,000 F only), Scenario 2 total 1,075,000→**1,015,000** (and corrected `03`'s matrix + Update H). **(b)** Added a **"next invoice" timeline** to all 4 scenarios per billing basis (advance = before period start; **arrears = before period _end_**, per answer #8). **(c)** Recorded answers to all 10 decisions (§7) — resolved: River, ledger-neutral, lead_time 14 + per-lease override, event-driven trigger, issue-on-generation, first payment always due at contract start (#9). Added River recommendation and the credit-vs-discount clarification (#4). Still awaiting final go + credit-home confirmation. | Platform engineering |

---

## Summary

Phase 0 built the pieces (compose a line via `feecalc` → `AddComposedItem`; settle via `ApplySettlement`/`AllocatePayment`/`PaymentCorrelationService`). This phase **wires them into the live flow** so that, for **new leases** (behind a default-OFF flag):

1. **A First Invoice is issued at lease activation** (deposit + prepaid rent + fees).
2. **Recurring invoices are issued on a rolling basis** — the *next* period's invoice, `lead_time_days` before its due date (no pre-programmed full schedule).
3. **Payments correlate to the issued invoices** (partial / multi-installment / overpayment→credit — already working from Phase 0).

Everything is driven by the customization rules (fee catalog, composition, cadence) via one assembly path, so first vs recurring vs business vs residential vs country differ only by inputs.

---

## 1. The two flows — worked examples

The examples use one lease throughout:

> **Lease L** — residential, Côte d'Ivoire (XOF). Monthly rent **200,000**. Cadence: monthly, due day **1**, grace 3 days, **`lead_time_days` = 14**. Start **2026-09-01**.
> Agency first-payment composition (CIV defaults): **deposit 2 months**, **prepaid rent 2 months**, fee codes **`agency_fee`** (percent, 50% of rent) + **`registration_fee`** (fixed, 25,000). *(Values are whatever the agency's fee catalog resolves — shown here to make the math concrete; both `feecalc` kinds are exercised.)*

### 1.1 First Invoice (`billing_role = first`)

Issued when the lease is **activated** (say 2026-08-25). The assembly engine resolves the composition → `FeeSpec`s → `ComposeFeeLine` (via `feecalc`) → `AddComposedItem`:

| # | code | kind | calc_kind | computation | amount (XOF) |
|---|---|---|---|---|---|
| 1 | `prepaid_rent` | prepaid_rent | fixed | 2 × 200,000 | **400,000** |
| 2 | `security_deposit` | deposit | fixed | 2 × 200,000 | **400,000** |
| 3 | `agency_fee` | fee | percent_of_monthly_rent | 200,000 × 50% | **100,000** |
| 4 | `registration_fee` | fee | fixed | 25,000 | **25,000** |
| | | | | **Total** | **925,000** |

- `invoice_type = rental`, `billing_role = first`, `lease_id = L`, `period_start = 2026-09-01`, `country = CI`, `lease_type = residential`.
- Issued (status `sent`) so it's a real receivable; `AutoGenerate = false` (no PDF stampede — the CI *Facture* renders on demand).
- **The prepaid rent covers Sep + Oct 2026** (2 months) — this is what shifts the first *recurring* invoice to November (see 1.2).
- `rule_set_snapshot` freezes the pack version + resolved fee amounts/labels, so later catalog edits don't change this invoice.

**Settlement (multi-installment — the case you flagged):**
- Renter pays **500,000** at activation → `AllocatePayment` → 1 allocation (500,000) → invoice **partial**, outstanding **425,000**.
- Renter pays **425,000** a week later → 1 allocation (425,000) → invoice **paid**.
- `paid_amount = SUM(allocations) = 925,000`. Two allocations, one invoice.

### 1.2 Recurring Invoice (`billing_role = recurring`)

The rolling generator issues the **next** period's invoice `lead_time_days` (14) before its due date. Because 2 months were prepaid, recurring billing starts **November 2026**:

**Timeline (only the "next" invoice is ever materialized):**

| Period | Covered by | Recurring invoice issued | Due |
|---|---|---|---|
| Sep 2026 | First Invoice (prepaid) | — | — |
| Oct 2026 | First Invoice (prepaid) | — | — |
| **Nov 2026** | recurring | **2026-10-18** (14 days ahead) | 2026-11-01 |
| Dec 2026 | recurring | 2026-11-17 | 2026-12-01 |
| … | | issued rolling, one at a time | |

The Nov invoice:

| # | code | kind | calc_kind | amount (XOF) |
|---|---|---|---|---|
| 1 | `rent` | rent | fixed | **200,000** |
| | | | **Total** | **200,000** |

*(If the agency configures a recurring fee — e.g. a monthly service charge — it appears as an extra `fee` line, same as the First Invoice fees; nothing else changes.)*

- `billing_role = recurring`, `period_start = 2026-11-01`, `due_date = 2026-11-01`, issued `sent`, `AutoGenerate = false`.
- **Idempotent** on `(lease_id, billing_role, period_start)` — a double sweep / redelivery can't create two Nov invoices.
- **Arrears are preserved without pre-issuing the future:** if Nov goes unpaid, it stays an open invoice; Dec is still issued when its lead-time arrives. "Previous balance" = Σ outstanding of prior open invoices (a derived rollup on the statement, never folded into the Dec amount).

**Settlement (overpayment → credit, apply-to-next):**
- Renter pays **250,000** against the Nov invoice (200,000) → allocation 200,000 (Nov **paid**) + **50,000 credit**.
- When Dec (200,000) is issued, the **50,000 credit auto-applies** → renter owes **150,000**.

### 1.3 CIV scenario catalogue (grounded in [`03-civ-agency-validation.md`](../../../../proposals/customizations/03-civ-agency-validation.md))

§1.1/1.2 above are a simplified illustration. The four scenarios below use the **authoritative CIV composition matrix** (`03` §"Canonical composition matrix" + Update H + the round-2 agency answers), so the assembly engine has concrete targets.

**Shared assumptions** (representative — real amounts come from each agency's resolved fee catalog): `deposit_months = 2`, `prepaid_rent_months = 2` (CIV L1); prepaid for a non-monthly cadence = **one billing period**. `agency_fee` = **1 month's rent** (percent_of_monthly_rent, 100%); `application_fee` = 10,000 (fixed, per-agency placeholder — Answer 6); `stamp_duty` = 500 × **5 pages** × **3 copies** = 7,500; `registration_fee` proportional = **2.5%** × rent × **lease-term months** (residential term 12 mo, commercial 36 mo); `registration_fee` fixed = 25,000; `legalization_fee` = 5,000. `recurring_fees` (charges locatives) auto-attach to every cycle incl. cycle #1 (Answer 5) — omitted below for clarity.

**feecalc coverage legend:** ✅ in the Phase-0 slice (`fixed`, `percent_of_monthly_rent`) · ⏳ needs a feecalc extension before this line computes automatically.

#### Scenario 1 — Residential < 500k (200,000), monthly, **Registration (Enregistrement)** track, billing basis **advance**

`invoice_type=rental, billing_role=first, lease_type=residential`. Composition = `03` Update H rule 3 (residential<500k Enregistrement).

| code | kind | calc_kind | computation | amount | feecalc |
|---|---|---|---|---|---|
| prepaid_rent | prepaid_rent | fixed | 2 × 200,000 | 400,000 | ✅ |
| security_deposit | deposit | fixed | 2 × 200,000 | 400,000 | ✅ |
| agency_fee | fee | percent_of_monthly_rent | 200,000 × 100% | 200,000 | ✅ |
| application_fee | fee | fixed | — | 10,000 | ✅ |
| registration_fee | fee | fixed (25 000, Enregistrement) | 25,000 | 25,000 | ✅ |
| stamp_duty | fee | fixed_per_unit | 500 × 5 × 3 | 7,500 | ⏳ |
| | | | **First Invoice total** | **1,042,500** | |

**Recurring timeline (advance, monthly)** — lease start 2026-09-01; prepaid covers Sep + Oct; under **advance** the recurring invoice is issued `lead_time_days` (14) **before the period _start_**, due at the start. First Invoice due at contract start.

| Period | Covered by | Recurring invoice issued | Due |
|---|---|---|---|
| Sep 2026 | First Invoice (prepaid) | — | — |
| Oct 2026 | First Invoice (prepaid) | — | — |
| **Nov 2026** | recurring (advance) | **2026-10-18** (14 days before Nov 1) | 2026-11-01 |
| Dec 2026 | recurring (advance) | 2026-11-17 | 2026-12-01 |

Line: `rent` 200,000 (fixed ✅).

#### Scenario 2 — Residential < 500k (200,000), monthly, **Legalization (Légalisation)** track, billing basis **arrears**

Composition = `03` Update H rule 2 (residential<500k Légalisation) — note it carries **both** `legalization_fee` **and** proportional `registration_fee` (the matrix corrects the text rule; Answer 4).

| code | kind | calc_kind | computation | amount | feecalc |
|---|---|---|---|---|---|
| prepaid_rent | prepaid_rent | fixed | 2 × 200,000 | 400,000 | ✅ |
| security_deposit | deposit | fixed | 2 × 200,000 | 400,000 | ✅ |
| agency_fee | fee | percent_of_monthly_rent | 200,000 × 100% | 200,000 | ✅ |
| application_fee | fee | fixed | — | 10,000 | ✅ |
| legalization_fee | fee | fixed | 5,000 | 5,000 | ✅ |
| | | | **First Invoice total** | **1,015,000** | |

The Légalisation track is a **flat 5,000 F légalisation fee — no registration, no stamp duty** (agency correction 2026-08-03; `03` matrix + Update H corrected). The **First Invoice is due at contract start** regardless of billing basis (decision #9).

**Recurring timeline (arrears, monthly)** — lease start 2026-09-01; prepaid covers Sep + Oct; under **arrears** the recurring invoice is issued `lead_time_days` (14) **before the period _end_** (decision #8), due at/after period end:

| Period | Covered by | Recurring invoice issued | Due |
|---|---|---|---|
| Sep 2026 | First Invoice (prepaid) | — | — |
| Oct 2026 | First Invoice (prepaid) | — | — |
| **Nov 2026** | recurring (arrears) | **2026-11-16** (14 days before Nov 30) | ~2026-11-30 |
| Dec 2026 | recurring (arrears) | 2026-12-17 | ~2026-12-31 |

Line: `rent` 200,000 (fixed ✅).

#### Scenario 3 — Residential ≥ 500k (800,000), **quarterly**, billing basis **advance**

Composition = `03` Update H rule 4 (residential≥500k) = same as commercial minus key money. Prepaid = **one quarter (3 months)**.

| code | kind | calc_kind | computation | amount | feecalc |
|---|---|---|---|---|---|
| prepaid_rent | prepaid_rent | fixed | 3 × 800,000 | 2,400,000 | ✅ |
| security_deposit | deposit | fixed | 2 × 800,000 | 1,600,000 | ✅ |
| agency_fee | fee | percent_of_monthly_rent | 800,000 × 100% | 800,000 | ✅ |
| application_fee | fee | fixed | — | 10,000 | ✅ |
| registration_fee | fee | percent_of_base (2.5% × rent × 12) | 0.025 × 800,000 × 12 | 240,000 | ⏳ |
| stamp_duty | fee | fixed_per_unit | 500 × 5 × 3 | 7,500 | ⏳ |
| | | | **First Invoice total** | **5,057,500** | |

**Recurring timeline (advance, quarterly)** — lease start 2026-09-01; prepaid covers Q1 (Sep–Nov); under **advance** the quarterly invoice is issued 14 days before the quarter start, due at start. First Invoice due at contract start.

| Period | Covered by | Recurring invoice issued | Due |
|---|---|---|---|
| Q1 (Sep–Nov 2026) | First Invoice (prepaid) | — | — |
| **Q2 (Dec 2026–Feb 2027)** | recurring (advance) | **2026-11-17** (14 days before Dec 1) | 2026-12-01 |
| Q3 (Mar–May 2027) | recurring (advance) | 2027-02-15 | 2027-03-01 |

Line: `rent` = 3 × 800,000 = **2,400,000** per quarter (fixed ✅).

#### Scenario 4 — Commercial (400,000/mo), **key money 1,000,000**, monthly, billing basis **advance**

Composition = `03` Update H rule 1 (commercial) — includes `key_money` (operator-entered) + proportional registration + stamp. Commercial term 36 mo.

| code | kind | calc_kind | computation | amount | feecalc |
|---|---|---|---|---|---|
| prepaid_rent | prepaid_rent | fixed | 2 × 400,000 | 800,000 | ✅ |
| security_deposit | deposit | fixed | 2 × 400,000 | 800,000 | ✅ |
| agency_fee | fee | percent_of_monthly_rent | 400,000 × 100% | 400,000 | ✅ |
| application_fee | fee | fixed | — | 10,000 | ✅ |
| registration_fee | fee | percent_of_base (2.5% × rent × 36) | 0.025 × 400,000 × 36 | 360,000 | ⏳ |
| stamp_duty | fee | fixed_per_unit | 500 × 5 × 3 | 7,500 | ⏳ |
| key_money | fee | operator_input | operator enters | 1,000,000 | ⏳ |
| | | | **First Invoice total** | **3,377,500** | |

**Key-money commission** (Rule 5): the operator picks {10% / 5% / 0} on the pas-de-porte — e.g. 10% × 1,000,000 = **100,000 agency revenue** (a commission/ledger entry, not necessarily a renter line; payer configurable).

**Recurring timeline (advance, monthly)** — lease start 2026-09-01; prepaid covers Sep + Oct; First Invoice due at contract start.

| Period | Covered by | Recurring invoice issued | Due |
|---|---|---|---|
| Sep 2026 | First Invoice (prepaid) | — | — |
| Oct 2026 | First Invoice (prepaid) | — | — |
| **Nov 2026** | recurring (advance) | **2026-10-18** (14 days before Nov 1) | 2026-11-01 |
| Dec 2026 | recurring (advance) | 2026-11-17 | 2026-12-01 |

Line: `rent` 400,000 (fixed ✅).

#### What these scenarios tell us about feecalc

The Phase-0 slice (`fixed`, `percent_of_monthly_rent`) covers deposit, prepaid, agency_fee (as 100%-of-rent), application_fee, fixed registration, and legalization. To compute the **full** CIV set automatically, feecalc must grow (in this rough order):

1. **`percent_of_base` with base `monthly_rent_times_lease_months`** — the 2.5% proportional registration (Scenarios 3, 4). *Highest priority — 2 of 4 scenarios need it.*
2. **`fixed_per_unit` + `operator_parameters`** — stamp_duty (500 × pages × copies), Gap 2.
3. **`operator_input`** — key_money + recurring_fees + negotiated amounts, Gap 3.

Until then, those ⏳ lines are supplied as operator-entered / pre-computed `fixed` values (the doc's documented interim). This gives a concrete, prioritized feecalc roadmap driven by real scenarios.

---

## 2. Generation mechanism

| Aspect | Design |
|---|---|
| **First Invoice trigger** | **Event-driven** — a `lease.activated` handler in `financial` (decided #6). The First Invoice is due at contract start regardless of billing basis (decided #9). |
| **Recurring trigger** | **Rolling generator on River** (decided #1) = the repurposed recurring-invoice service. A periodic sweep finds each lease's next unissued period and issues one invoice — **advance:** `lead_time_days` before the period **start**; **arrears:** `lead_time_days` before the period **end** (decided #8). Self-healing (a missed run recovers next sweep). |
| **Idempotency** | Unique `(lease_id, billing_role, period_start)` (shipped in Phase 0) + River unique jobs. |
| **Lifecycle** | Composed in `draft`, transitioned to `sent` (issued) at generation so it's a dunnable receivable (decided #7). |
| **No PDF stampede** | `AutoGenerate = false`; documents render the *Facture* on demand from the invoice (the country-aware assembler). |
| **Ledger** | **Ledger-neutral** (decided #2) — the projector/generator posts nothing; charge-on-issue is deferred to G4. |

---

## 3. Composition (which fees apply)

- The **assembly engine** resolves, for a `(lease_type, rent band, country, billing_role)`, *which* fee codes + deposit/prepaid apply, using the **shipped 4-layer resolvers** (`FeeCatalogResolver`, `LeaseSettingsResolver`), producing `FeeSpec`s.
- Each `FeeSpec` → `ComposeFeeLine` (Phase 0) → real amount via `feecalc`.
- **First slice:** drive the composition from the lease's already-resolved first-payment settings (deposit/prepaid/fee codes) — the minimal resolver. The full `applies_when` predicate engine (per-composition overrides, `alternative_of` tracks) is a later increment; the model already carries the fields.

---

## 4. Settlement wiring (Phase 0 ports → real adapters)

`PaymentCorrelationService` is done; this phase provides the concrete adapters:
- **`OpenInvoiceRepository`** → invoice repo: `FindOpenByClient` (issued + `partial`/`overdue`, ordered by due date asc = FIFO) + `Save`.
- **`RenterCreditPort`** → the renter credit balance. **Decision point** (§7): credit currently lives on `rental.leases`; wire via an adapter to the lease, or introduce a `financial` credit ledger.
- **`Transactor`** → wraps `database.RunInTransaction`.
- Hooked to the existing **payment received** flow so a recorded payment auto-correlates.

---

## 5. Feature flag + transition

- **`financial.invoice_generation_enabled`** — default **OFF**; enable per-env.
- **New leases only.** Old leases stay on `rent_payments` until the legacy backfill (separate phase). No flag-day.
- **Dual-run** initially (invoices generated alongside the existing `rent_payments` write) so nothing breaks while read surfaces are re-pointed (per `05` transition). Cutover (stop writing `rent_payments` for new leases) is a later step after the rental invoice assembler + arrears views read from invoices.

---

## 6. Phased, test-first plan (once approved)

| Step | Scope | Status |
|---|---|---|
| **G1** | First Invoice at activation: minimal composition resolver → `ComposeFeeLine`/`AddComposedItem` → issue; behind flag; new leases. | ✅ **Done** — generator + `payment_allocations` repo + orchestration + thin `rental.lease.activated` handler + bootstrap wiring + `financial.invoice_generation_enabled` flag (default OFF). Unit-tested; generation path integration-verified against real Postgres; **live full-stack e2e passed** (sign→activate a demo lease → `financial.FirstInvoiceOnLeaseActivatedHandler` issued a First Invoice `billing_role=first`, deposit+prepaid = 800,000 XOF; idempotent on event redelivery). Catalog-driven fees are G5. |
| **G2** | Settlement adapters (`OpenInvoiceRepository`, `RenterCreditPort` → `financial` credit balance, `Transactor`) wired to the payment-received flow. | ✅ **Done** — adapters: `InvoiceRepository.FindOpenByClient`/`Save`; `financial.renter_credit_entries` (RLS) + `RenterCreditRepository` (`RenterCreditPort`, decision #4); compile-time port assertions. Full correlation integration-verified against real Postgres. **Trigger wired via the invoice-first payment-recording path** — `POST /api/v1/payments/invoice-settlement` (`InvoicePaymentService` → record payment + `PaymentCorrelationService`). **Live e2e passed** (renter01 800k → payment recorded → invoice paid → allocation, credit 0). |
| **G3** | Rolling recurring generator (River sweeper) + `lead_time_days` setting. | Not started |
| **G4** | Charge-leg on issue (ledger). | Not started |
| **G5** | Assembly engine: `applies_when` fee resolution from the catalog (deeper composition) + tenant L2 override. | Not started |

---

## 7. Decisions — resolved (agency answers, 2026-08-03)

| # | Decision | Resolution |
|---|---|---|
| 1 | Rolling engine — River vs Temporal | **River** (see recommendation below). |
| 2 | Ledger — charge-on-issue vs neutral first | **Ledger-neutral first**; charge-on-issue is G4. |
| 3 | `lead_time_days` default + scope | **14**, per-agency default **+ per-lease override**. |
| 4 | Renter credit home | **`financial` credit balance** (confirmed 2026-08-03). Note **credit ≠ discount** — clarified below. |
| 5 | Prepaid → first-recurring offset | **Yes** — prepaid months shift the first recurring period. |
| 6 | First Invoice trigger | **Event-driven** (`lease.activated`). |
| 7 | Recurring: issue-on-generation vs draft | **Issue at generation** (a dunnable receivable). |
| 8 | Billing basis timing | **Advance** = issue `lead_time_days` before the period **start** (due at start). **Arrears** = issue `lead_time_days` before the period **end** (due at/after end). |
| 9 | prepaid_rent + arrears | **The first payment (First Invoice) is due at contract start, regardless of billing basis.** Billing basis only shifts *recurring* timing; prepaid is always collected up front. |
| 10 | feecalc extension order | **Confirmed:** `percent_of_base`/`monthly_rent_times_lease_months` → `fixed_per_unit`+`operator_parameters` → `operator_input`. |

### Recommendation on #1 (River vs Temporal)

**Use River for invoice generation.** Rationale, given your point that Temporal's value is in question when its interface isn't in the control plane:

- The rolling "issue the next invoice" job is a **bounded, scheduled Postgres write** — River's sweet spot (in-process, transactional enqueue, unique jobs, no infra gate, fits the 4 vCPU/8 GB envelope). It does **not** need Temporal's heavyweight durable-workflow machinery (multi-day human-in-the-loop orchestration, replay, signals).
- Temporal earns its cost when you have **complex, long-running, visibility-critical orchestration**. If that value isn't being realized — and especially if its operator surface isn't exposed in the control plane — then coupling **core billing** to an un-exposed, prod-gated dependency adds risk without upside.
- There's a small existing investment (`PaymentCycleWorkflow` consumes `rental.payment.scheduled`), but that's not a reason to route new billing through it.

**My take:** adopt River for invoicing now; keep Temporal only for work that genuinely needs durable orchestration; and treat "does Temporal justify its footprint overall" as a **separate platform decision** — the invoice work shouldn't wait on it, and shouldn't deepen the dependency.

### Clarification on #4 (credit vs discount)

They are **different** and both are already in the model:

- **Discount** — a reduction applied **at invoice creation**: a first-class negative **line item** (`kind = discount`) that lowers the invoice total. Part of composition (`03` Gap 5 `discount_lines`). This is "the agency shows a discount on the invoice."
- **Renter credit** — an **overpayment surplus** from settlement (`AllocatePayment` returns it as `Excess`), held and **applied to a future invoice**. Not a discount; it's the renter's own money carried forward.

So "show discounts on the invoice" is handled by discount **line items** (composition), independent of the credit balance. The **open question that remains** is only *where the credit balance lives* — an adapter to the existing `rental.leases` credit, or a new `financial` credit balance. Recommend a **`financial` credit balance** (aligns with invoice-first; keeps settlement in one module) — please confirm.

---

## 8. Grounding

CIV rules: `docs/proposals/customizations/03-civ-agency-validation.md` (composition matrix §"Canonical composition matrix", Update H worked compositions, round-2 agency answers). Phase 0 code: `financial/domain/{invoice.go,invoice_composition.go,payment_allocation.go}`; `financial/application/services/payment_correlation_service.go`; `financial/infrastructure/repositories/payment_allocation_repository.go`; `internal/shared/feecalc`. Rules: `docs/proposals/customizations/{01,03,04,05}`. Recurring service to repurpose: `financial/application/services/recurring_invoice_generation_service.go` + `cmd/api/bootstrap/modules/financial.go:509-510`. Resolvers: `tenant/.../{fee_catalog_resolver,lease_settings_resolver}.go`. River: `github.com/riverqueue/river` (not yet a dep).
