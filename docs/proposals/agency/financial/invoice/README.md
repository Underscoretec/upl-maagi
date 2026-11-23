# Invoice-first billing — design proposals

Design/plan/spike docs for the **invoice-first** billing subsystem. This is the *design* tier; what has actually shipped is tracked in `docs/implementation/agency/financial/invoice/` (the `PROGRESS`/plan records).

**Lineage:** this subsystem was spawned by the customizations-framework decision to go invoice-first — see [`../../../customizations/06-invoice-centric-impact.md`](../../../customizations/06-invoice-centric-impact.md) (the go/no-go), [`../../../customizations/05-fee-calculation-engine.md`](../../../customizations/05-fee-calculation-engine.md) (fee engine), and [`../../../customizations/07-retire-invoice-module.md`](../../../customizations/07-retire-invoice-module.md). Those framework docs stay in `customizations/`; the detailed subsystem design lives here.

> ⚠️ Status headers drift. Each file's header carries a code-verified status as of the date shown; the authoritative "what's built" is the code + `docs/implementation/agency/financial/invoice/`. See `docs/BACKLOG.md` §A (invoice-first close-out IF-1..IF-14).

Status column is best-effort (rows 02–12 stamped 2026-08-08; rows 13–20 as of 2026-08-22..23); code is authoritative — see ⚠️ above.

| Doc | Type | Status |
|---|---|---|
| `02-consolidation-spike.md` | Spike / scoping | write-up only |
| `03-spike-findings.md` | Findings (go/no-go) | analysis only |
| `04-option-a-implementation-plan.md` | Plan | pre-implementation; projection = **legacy backfill only** |
| `05-invoice-first-target-model.md` | Design (target) | target model + close-out sequence (§9) |
| `06-invoice-domain-model.md` | Design | Phase-0 domain model |
| `07-go-forward-generation.md` | Design + decisions | approved; G1–G3 shipped (G3 = IF-5a rolling generator), G5 (fee composition) not started |
| `08-legacy-invoice-import.md` | Design | Phases 0/A/B/C/D shipped, E partial. Serves the re-import **Gap B** (arrears via standalone Invoices import) |
| `09-invoice-ledger-reconciliation.md` | Plan | IF-1/IF-1b **shipped** — reconciliation harness reconciles delta-0 (renter/owner/agency) |
| `10-target-accounting-model.md` | Design (principles) | GL = source of truth; `*_accounts` stay, feeder moves |
| `11-owner-agency-ledger-legs-decision.md` | Decision | **Decided: cash-basis** (Option A); shipped via IF-4-rem + IF-1b |
| `12-onboarding-existing-renters.md` | Design | inherited mid-lease renters bill recurring **without** a First Invoice — account decoupling + billing anchor + onboarding path |
| `13-owner-statement-resourcing.md` | Design | **Shipped** (IF-7 R6) — owner-statement aggregator sources invoice-mode figures from invoices |
| `14-outstanding-reads-and-reporting-resourcing.md` | Design | **Shipped** (IF-7 R10) — renter-balances/reporting re-sourced (summary + detail) |
| `15-owner-portal-remainder-resourcing.md` | Design | **Shipped** (IF-7 R7) — owner analytics re-pointed; R8 dormant, R9 non-money, R11 removed; owner cluster closed |
| `16-payment-convergence.md` | Design | Dead `PaymentWorkflowOrchestrator` retired; substantive convergence is **cutover-gated** (IF-10/IF-11 end-state) |
| `17-cutover.md` | Design | **IF-10 slices 1–3 shipped** (skip schedule for invoice-mode, importer record+flag, `CreateLease` zero-schedule assertion); shadow-row cleanup deferred to IF-11 |
| `18-payment-idempotency.md` | Scope / design | **Shipped** (slices 1–3): `CorrelatePayment` idempotent by receipt ref (app pre-check + DB partial-unique) + importer flags un-keyed settlements |
| `19-decommission.md` | Scope / design | IF-11 scope: retire the shadow `rent_payments` writes. Phase A (stop import shadow for invoice-mode + rehome unlinked worklist + payment-row dedup) safe now; Phase B (drop feeder/table) cutover-gated; legacy backfill separate |
| `20-remaining-read-surfaces-resourcing.md` | Design | Pre-re-import gap register close-out: invoice-native rebuilds for G2 (renter portal), G5 (agency payment lists), G9 (receipt PDF). Companion: [`../../../implementation/agency/financial/invoice/rent-payments-consumer-gap-register.md`](../../../implementation/agency/financial/invoice/rent-payments-consumer-gap-register.md) |
| `21-renter-payment-screen-invoice-first.md` | Design | Lease **Payments** tab revamp for invoice-first: gap inventory (mostly presentation, not missing data) + two alternatives (A — invoice-centric statement with expandable allocations; B — two-panel obligations + payments) + phasing |
| `22-invoice-payment-arrears-model.md` | Design | Canonical **charge · payment · ledger** model: invoice = period charge (same everywhere), avis = statement (current + arrears), arrears/credits live only on the ledger (derived) — corrects the invoice-detail-vs-list amount divergence |

**Implementation records:** [`../../../../implementation/agency/financial/invoice/`](../../../../implementation/agency/financial/invoice/) — `00-implementation-plan.md` + `01-progress-update.md` (the shipped `invoice`-module retirement) and the phase status.
