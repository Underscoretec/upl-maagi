# Invoice-First Close-Out — Sequenced Worklist

**Status:** Active plan. Go-forward is **activation-correct and reconciles delta-0**, but **not billing-complete** — `invoice_generation_enabled` stays **OFF for global go-forward auto-generation** until Phase 1 + backfill ship. (It is deliberately turned **ON** for an invoice-first **re-import**, a separate shipped track — see the [runbook](./invoice-first-reimport-runbook.md).)
**Architecture:** [`docs/architecture/invoice-first-architecture.md`](../../../../architecture/invoice-first-architecture.md) (durable design + §16 close-out).
**Register of record (state per item):** [`docs/BACKLOG.md §A`](../../../../BACKLOG.md) — IF-1..IF-14, code-verified.
**Readiness snapshot:** [`go-forward-readiness.md`](./go-forward-readiness.md). **Design proposals:** [`docs/proposals/agency/financial/invoice/`](../../../../proposals/agency/financial/invoice/).

This doc is the *actionable* view: the remaining work broken into buildable units with dependencies, sizing, and a done-when gate for each. `BACKLOG.md §A` stays the authority on per-item *state*; this doc carries the *sequence*.

---

## Revision History

| Date | Change |
|------|--------|
| 2026-08-16 | Initial sequenced worklist, derived from `BACKLOG.md §A` (IF-1..IF-14, code-verified 2026-08-08/09). Splits IF-5 into generator (G3) + composition (G5), and IF-4 into the shipped rent-only slice + the deposit/fee split remainder. Adds sizing, dependencies, done-when gates, and two open design decisions. |
| 2026-08-25 | Scoped the "flag OFF everywhere" status to global go-forward auto-generation (the invoice-first **re-import** track deliberately runs flag-ON and has shipped: standalone Invoices + `renter_payments_invoice` importers, `reimport.sh --invoice-first`). Noted that the invoice-native **read surfaces** (IF-11 G2–G9 + Financial Overview KPI) and the renter-AR **charge leg** (IF-4/G4, posting via the Alt-B `TransactionService`+`LedgerProjector` path) are shipped and live-smoked; import counters now reconcile (created + skipped + failed = total, duplicates counted as skips). Per-item state stays in `BACKLOG.md §A`. |

---

## Current state (one paragraph)

We are in **Phase-1 dual-run**: the legacy `rent_payments` schedule + 4-leg ledger is authoritative; the invoice side is a flag-OFF shadow applying to new leases only. The correctness core is **done and proven delta-0** — charge-on-issue + cash-basis owner/agency legs (IF-4, rent-only), per-lease feeder exclusivity (IF-9), first-invoice-on-activation + account ensure (IF-12/13), race-proof idempotency (IF-14), the reconciliation harness (IF-1, renter slice), and the flag plumbing (IF-6). What remains is mostly **breadth**: continuous generation, full fee composition, read re-pointing, and legacy backfill — plus cutover sequencing.

## Critical path

**IF-5a (rolling generator) → IF-5b (fee composition) → enable the flag in dev/staging.** Nothing enables the flag until these land — without a rolling generator an invoice-mode lease is billed once at activation and never again. Everything else (reads, convergence, cutover, backfill) comes after.

---

## IF-5a progress (branch `feat/invoice-first-if5a-rolling-generator`)

Engine confirmed: **River**. Building the engine-independent core first (fully tested), then the River trigger.

| Piece | State | Evidence |
|---|---|---|
| `lead_time_days` (L0 default 14 → tenant → lease via resolver) | ✅ Done (resolver-level) | `PaymentProfile.LeadTimeDays`/`EffectiveLeadTimeDays`/validation; merged in `mergeProfile` + tenant `PaymentProfileSnapshot` + `SnapshotToPaymentProfile`. Unit-tested. *Deferred: tenant-settings HTTP field.* |
| Period planner (which periods are due-soon-and-unissued) | ✅ Done | `EffectiveSchedule.DuePeriodsToIssue` — pure, reuses canonical-anchor math; 8 unit tests (advance/arrears, arrears catch-up, horizon boundary, lease-end bound). |
| Recurring invoice generator (issue one period) | ✅ Done | `RecurringInvoiceGenerator` (billing_role=recurring, single rent line, idempotent, emits `invoice.created`) + `RecurringInvoiceExists` repo method. Real-Postgres integration tests GREEN. |
| Tenant-configurable `lead_time_days` (HTTP) | ✅ Done | `PATCH /tenants/current/lease-defaults` `payment_profile.lead_time_days` (0..90, clearable); documented in `01-framework-proposal.md`. 5 unit tests. *Remaining: FE control in AccountingSettings.vue.* |
| River infra (dep + vendored migration + pgxpool + client + lifecycle) | ✅ Done | River v0.43.0 + riverpgxv5; schema vendored into Goose `20260817031729` (verified applies via Goose); `RiverRuntime` (capped dedicated pool + client + Start/Stop). |
| Rolling sweeper service (`RecurringSweeper`) + River sweep worker + periodic job | ✅ Done | Enumerate tenants (system ctx) → per tenant under RLS → plan due periods → generate; idempotent, flag-gated no-op, per-lease error isolation, no cron overlap. 5 unit tests (fakes). |
| Bootstrap adapters (real tenant/lease/RLS resolution) + FinancialModule lifecycle wiring | ✅ Done (code) | `recurringPlanAdapter` resolves rent/renter/profile + `DuePeriodsToIssue`; flag-gated River build (not started when flag OFF); `riverRuntime` Start/Stop in the module. `cmd/api` builds; vet clean. |
| **Live smoke on the populated dev DB** (flag ON) | ✅ Done — found + fixed 4 prod-blockers | Ran flag-ON against the real dev DB (not a fresh one): River starts, sweep enumerates tenants, issues the next recurring invoice per invoice-mode lease (4 issued, correct period + numbers, idempotent — repeat sweeps issue 0). Fixed: (1) GRANT river tables to app_user, (2) SECURITY DEFINER tenant enumeration, (3) tenant L2 lead_time resolution, (4) tenant-status filter incl. onboarding. |

**IF-5a status: code-complete, unit/integration-tested, AND live-smoke-validated on the populated dev DB — merged (PR #638).** The live smoke caught 4 prod-blockers testcontainers missed (see [[feedback_smoke_on_populated_db_not_testcontainer]]). The flag stays OFF until G5 fee composition + IF-11 backfill (per the memory). Follow-ups: FE `lead_time_days` control; first-invoice adapter's L2 gap; inherited-renters onboarding (proposal `12-onboarding-existing-renters.md`).

## IF-5b / G5 progress (branch `feat/invoice-first-if5b-fee-composition`)

Full fee composition — replacing today's deposit+prepaid-only first invoice with the catalog fee set. Built in tested slices.

| Piece | State | Evidence |
|---|---|---|
| feecalc engine growth | ✅ Done | `percent_of_base` (base: monthly_rent / monthly_rent_times_lease_months / invoice_total), `fixed_per_unit`, `operator_input` + `Base`/`LeaseMonths`/`OperatorAmount` on `FeeSpec`/`ComposeFeeLine`. 11 feecalc unit + 3 CIV worked-scenario composition tests (agency 200k, registration 240k/360k, stamp 7.5k, key money 1M). |
| `applies_when` predicate evaluator | ✅ Done | `customizations.Predicate.Matches` — closed vocabulary (lease_type, monthly_rent bands, billing_role, composition_choice, any_of/all_of/not); parses country-pack JSON; 7 unit tests (CIV rent-band + Enregistrement/Legalisation split). |
| Widen `CatalogFee` model (base, default_quantity, calc_kind >2, applies_when, commission_eligible/taxable/refundable, display_order, category) + `Validate()` | ✅ Done | Backward-compat (omitempty); tenant tests green. |
| Fee-composition resolver `ComposeFees` (catalog + applies_when → `[]FeeSpec`) + wire into first-invoice adapter (`tenant.feeCatalogResolver` port) | ✅ Done | 3 resolver unit tests (gating + calc mapping + operator_input skip); `leaseCompositionAdapter` composes fees (was nil). Nil-safe fallback. |
| Per-lease `first_payment_composition_choice` (track) | ✅ Done | 'enregistrement' default \| 'legalisation'; migration 20260818023855 + threaded into FeeCompositionContext. |
| **CIV seed migration** (full catalog + correct calc kinds + applies_when) | ✅ Done | migration 20260818042916 — 7-fee design catalog (agency 100%, application, registration proportional + registration_fee_fixed, stamp_duty, legalization, key_money); dual-mode registration = two applies_when-gated codes (decision); notary_fee dropped. Applies via Goose. |
| **Live fresh-lease delta-0 with composed fees** (populated dev DB) | ✅ Done | Flag-ON on dev: fresh residential<500k Enregistrement lease composed prepaid 300k + deposit 300k + agency 150k (percent_of_base) + application 10k + registration_fixed 25k + stamp 7,500 (fixed_per_unit) = 792,500 → **reconciles delta-0**. applies_when gating verified (proportional-reg/legalization/key_money excluded); 4-layer resolution verified (KCRA L2 override wins, cleared for the L1-design run). Env restored. |
| `rule_set_snapshot` freeze on the composed invoice | ⏳ Follow-up | provenance already on line items; header snapshot pending. |

**IF-5b / G5 status: code-complete, unit + integration tested, AND live-validated (composed fees reconcile delta-0 on the populated dev DB) — merged (PR #640).** Follow-ups: `rule_set_snapshot` header freeze; composition-rule override (one registration code, two modes); FE fee-catalog editor for the new fields; recurring-fee auto-attach (recurring_fees).

## IF-11 / inherited-renters onboarding (branch `feat/invoice-first-if11-inherited-renters`)

Design: [`../../../../proposals/agency/financial/invoice/12-onboarding-existing-renters.md`](../../../../proposals/agency/financial/invoice/12-onboarding-existing-renters.md). The last gate before enabling the flag broadly.

| Piece | State | Evidence |
|---|---|---|
| **P2 — billing anchor** (no back-billing of pre-onboarding periods) | ✅ Done | `DuePeriodsToIssue` billingAnchor param (skips periods before the anchor's month) + `rental.leases.billing_anchor_date` (migration 20260818050644) + threaded through the sweeper. Unit test: old lease + Sept anchor bills only Sept-forward. |
| **P1 — decouple renter_account ensure** from the first invoice | ✅ Done | `EnsureRenterAccount` is idempotent get-or-create; when the account already exists it **flips billing_mode to invoice** (else the IF-9 gate no-ops and charges never post for an inherited lease). |
| **P3 — onboarding routine + convert action** | ✅ Done | `ConvertToInvoiceBilling` sets billing_mode=invoice + anchor + ensures the account, NO first invoice; `PATCH /rental/leases/:id action=convert_to_invoice_billing`; cross-module port + bootstrap adapter (rental never imports financial). |
| **P4 — opening balance** (optional) | ✅ Done | New `billing_role=opening_balance` + `OpeningBalanceGenerator` (single atomic arrears line, non-commissionable → no owner/agency legs, idempotent per lease, emits invoice.created so the renter-AR charge posts). `convert_to_invoice_billing` takes an optional `opening_balance`; wired cross-module (rental port + bootstrap adapter). Live: converted a 2017 lease with a 500k opening balance → account balance 0→500,000 == Σ invoice lines (**delta-0**). Non-positive / already-seeded → no-op. Owner-side arrears treatment deferred (IF-4-rem / policy). |
| Live delta-0 on a converted inherited lease | ✅ Done | Flag-ON on dev: converted a **2017** KCRA-Homes schedule lease (rent 70k) → lease+account flip to invoice, anchor=today; sweep issued **only 2026-08** (no back-bill of 100+ prior months) → `InvoiceLedgerPostingHandler` posted the 70k AR charge → account balance 0→70,000 = invoice total (**delta-0**). Env restored (leases/accounts/invoices reverted). |

`cmd/api` builds clean throughout; all new + existing unit/integration tests pass.

---

## Remaining work items

| ID | Task | Depends on | Size | Done-when (gate) |
|---|---|---|---|---|
| **IF-5a** | **Rolling next-invoice generator (G3)** — River periodic sweeper: for each `invoice`-mode lease, find the next unissued period and issue that invoice before it is due. Idempotent via River unique job + DB unique `(lease_id, billing_role, period_start)`. Add the `lead_time_days` setting (per-agency + per-lease). | — | **L** | A running lease produces the *next* invoice on schedule; double-sweep / redelivery still yields one invoice; in-process (no sidecar); behind the flag. |
| **IF-5b** | **Full fee composition (G5)** — grow `feecalc` (`percent_of_base`, `fixed_per_unit` + operator params, `operator_input`); compose catalog fees via `applies_when` + tenant L2 override. Today only deposit + prepaid compose. | — (parallel to IF-5a) | **L** | The CIV worked scenarios (registration 2.5%, stamp duty, agency fee, key money) compose to the expected totals — not just deposit + prepaid. |
| **IF-4-rem** ✅ | **Deposit/fee ledger split** — DONE. `postOwnerAgencyLegsForAllocation` no longer skips mixed invoices: it posts the owner/agency legs on the **rent portion** of the allocation (rent + prepaid_rent, proportional to amount collected). Deposit = held liability, standalone fee = agency revenue booked separately (both excluded); opening-balance invoices excluded (owner-side deferred). Callers preload `Items`, so the split sees real lines. 8 unit + 5 integration tests (real-schema double-entry balances). | IF-5b | **M** | ✅ A mixed invoice posts owner/agency on the rent slice + reconciles; deposit/fee excluded per doc 10/11. |
| **IF-1b** ✅ | **Owner/agency reconciliation slices** — DONE. `WithOwnerAgencySlices` adds per-lease Owner + Agency slices to the reconciliation: because those legs are cash-basis, it re-derives the expected split from each allocation (owner = rentPortion−commission, agency = commission) and compares to the legs actually posted (`SumBySource` by owner_rent_collection / agency_commission), isolating the invoice-first rent slice from cross-lease P&L. Opening-balance excluded. 4 unit + 1 integration test: a go-forward invoice-mode lease reconciles delta-0 across **renter, owner, agency**. | IF-4-rem | **M** | ✅ Per-account rows; go-forward lease delta-0 across all three account types. |
| **IF-6-en** ◑ | **Enable the flag** in dev → staging via the GHA-variable pattern (never hand-edit `.env`); prod stays OFF. **Plumbing DONE, not yet enabled** (deliberate — enabling is the gated go-decision): `INVOICE_GENERATION_ENABLED` is now a first-class knob in `env.template` (default `false`), the prod workflow (`\|\| 'false'`, prod stays OFF), and the self-hosted staging workflow (sed-override from `vars.INVOICE_GENERATION_ENABLED`, default `false`). To enable a env: set the `INVOICE_GENERATION_ENABLED` repo/environment variable to `true` + redeploy — **on a fresh DB** (idempotency migration `20260809031929` fails over pre-existing duplicate postings). | IF-5a, IF-5b | **S** | Flag flippable per-env via a GHA variable, defaults OFF; actual enablement pending go-decision. |
| **IF-3** ✅ | **Reader census** — DONE. [`03-if3-rent-payments-reader-census.md`](./03-if3-rent-payments-reader-census.md): **11 read surfaces** (R1–R11) across rental/documents/owner/reporting/financial + 4 writers (retired by IF-10/11) + a re-runnable count command. Sequenced handoff to IF-7 (R1 repo first → rental invoice assembler → reporting → owner cluster gated on owner-statement re-sourcing). | — | **S** | ✅ Checklist of every read surface (rental invoice assembler, arrears, payment-application UI, owner statements, KPI/reporting) — the input to IF-7. |
| **IF-7** | **Re-point reads** onto invoices + allocations, incl. **owner-statement re-sourcing** (now **designed** — [`13-owner-statement-resourcing.md`](../../../../proposals/agency/financial/invoice/13-owner-statement-resourcing.md)). | IF-3, IF-1b | **L** | Rental invoice assembler / arrears / payment-application UI / owner statements read from invoices; legacy leases still work via fallback. |
| **IF-8** | **Converge payment endpoints** onto `/payments/invoice-settlement`; retire `payment_service.ProcessPayment`→4-leg. (Endpoint exists; legacy routes still live.) | IF-7 | **M** | One settlement path; `ProcessPayment`→4-leg removed; the `financial.payments` join point preserved. |
| **IF-10** | **Cutover (Phase 3)** — stop `generatePaymentSchedule` + the schedule 4-leg for new leases; import `write_rent_payments=false`; promote the inline bridge to authoritative. Per-lease, no flag-day. | IF-1b (green), IF-4-rem, IF-9 ✓ | **M** | New leases stop writing schedules; invoices authoritative; reconciliation stays delta-0. |
| **IF-11** | **Backfill + decommission (Phase 4)** — Profile-1 projection for legacy leases (KCRA 368/636 `no_invoice`); retire `rent_payments` writes; remove dual-run scaffolding. | IF-10 | **L** | Whole portfolio invoice-native; `rent_payments` writes gone; scaffolding removed. |

Sizing is rough: **S** ≈ ≤1 day, **M** ≈ a few days, **L** ≈ 1–2 weeks. IF-2 from the register is intentionally absent — it was the Phase-0 "decide the feeder" decision, now superseded by IF-4 being built.

---

## Suggested execution order

1. **Now, in parallel:** IF-5a + IF-5b (both L, independent) and IF-3 (S, no deps).
2. Then IF-4-rem → IF-1b → **enable the flag in dev/staging (IF-6-en)** — this is the "billing-complete, provably delta-0" milestone.
3. Then IF-7 → IF-8.
4. Then IF-10 (cutover) → IF-11 (backfill + decommission).

```mermaid
flowchart LR
  subgraph P1["Phase 1 — billing complete"]
    A["IF-5a rolling generator"]
    B["IF-5b fee composition"]
    C["IF-4-rem deposit/fee split"]
    D["IF-1b owner/agency recon"]
    E["IF-6-en enable flag (dev/staging)"]
    A --> C
    B --> C --> D --> E
    A --> E
  end
  subgraph P2["Phase 2 — reads + writes"]
    F["IF-3 reader census"] --> G["IF-7 re-point reads"] --> H["IF-8 converge payments"]
  end
  subgraph P3["Phase 3-4 — cutover + backfill"]
    I["IF-10 cutover"] --> J["IF-11 backfill + decommission"]
  end
  D --> G
  E --> I
  H --> I
```

---

## Open design decisions

1. ~~**Deposit/fee ledger split (blocks IF-4-rem).**~~ **RESOLVED + shipped (IF-4-rem).** Per docs 10/11: owner/agency legs post on the rent portion only (proportional to collection); deposit = held liability, standalone fee = agency revenue booked separately — both outside the G4 rent slice. Owner-side treatment of carried-forward arrears (opening balance) remains deferred to policy.
2. ~~**Owner-statement re-sourcing (blocks IF-7).**~~ **RESOLVED — designed in [`13-owner-statement-resourcing.md`](../../../../proposals/agency/financial/invoice/13-owner-statement-resourcing.md).** Hybrid: accrual figures (RentDue, Arrears) from invoices; collected-net + commission from the already-reconciled owner/agency ledger rent slice; per-lease `billing_mode` routing with legacy `rent_payments` fallback, gated on IF-1b reconciliation.

## Definition of done (whole effort)

- `invoice_generation_enabled` ON in prod; new leases are invoice-mode.
- Reconciliation delta-0 across renter / owner / agency for all invoice-mode leases.
- All read surfaces sourced from invoices + allocations; owner statements re-sourced.
- Legacy leases backfilled (portfolio invoice-native); `rent_payments` writes and dual-run scaffolding removed.
</content>
