# IF-5a — Rolling Recurring-Invoice Generator (River) — Progress

**Status:** Code-complete, unit + integration tested, and **live-smoke-validated on the populated dev DB**. Ships behind `invoice_generation_enabled` (default OFF); stays OFF in prod until G5 (full fee composition) + IF-11 (legacy backfill).
**Branch:** `feat/invoice-first-if5a-rolling-generator`
**Related:** [`close-out-worklist.md`](./close-out-worklist.md), [`go-forward-readiness.md`](./go-forward-readiness.md), architecture [`../../../../architecture/invoice-first-architecture.md`](../../../../architecture/invoice-first-architecture.md), design [`../../../../proposals/agency/financial/invoice/07-go-forward-generation.md`](../../../../proposals/agency/financial/invoice/07-go-forward-generation.md).

## Revision History

| Date | Change |
|------|--------|
| 2026-08-17 | Initial record. Full IF-5a build (lead_time + planner + generator + River + sweeper + bootstrap/lifecycle) and the live flag-ON smoke on the populated dev DB that found + fixed 4 prod-blockers. |

---

## What was built (bottom → top)

1. **`lead_time_days` — tenant-configurable knob** (`rentalDomain.PaymentProfile.LeadTimeDays *int`, `DefaultLeadTimeDays=14`, `EffectiveLeadTimeDays`, 0..90 validation). Resolves L0 platform → L1 country pack → L2 tenant `lease_defaults` → L3 lease via the resolver + `tenant.PaymentProfileSnapshot` + `SnapshotToPaymentProfile`. Editable via `PATCH /api/v1/tenants/current/lease-defaults` (`payment_profile.lead_time_days`, sparse-merge + clear). Documented as a first-class dimension in `01-framework-proposal.md`.
2. **Period planner** — `rentalDomain.EffectiveSchedule.DuePeriodsToIssue(leaseStart, leaseEnd, now, leadTimeDays, issuedStarts)`: pure function reusing the canonical-anchor math (invoice periods align 1:1 with legacy schedule periods). Returns unissued periods due within lead-time (`dueDate <= now + lead`), oldest-first (arrears catch-up), bounded by lease end.
3. **Recurring generator** — `financialServices.RecurringInvoiceGenerator`: composes one rent line (months × monthly rent), `billing_role=recurring`, idempotent on `(lease_id, recurring, period_start)` (`RecurringInvoiceExists` + the `uq_invoice_lease_role_period` DB index), emits `invoice.created` in-tx so the G4 renter-AR charge + Facture render fire.
4. **River infra** — `github.com/riverqueue/river v0.43.0` + `riverpgxv5`; River schema vendored into Goose migration `20260817031729_river_schema` (self-contained; `NO TRANSACTION` + `StatementBegin/End`); `RiverRuntime` (dedicated capped pgx pool + client + Start/Stop). App stays on lib/pq+GORM; River pool is job-queue-only.
5. **Sweeper** — `financialServices.RecurringSweeper` (River-free, unit-tested): enumerate tenants (system ctx) → per tenant (RLS) → `TenantRecurringPlanner` → generator. Idempotent, per-lease error isolation, flag-gated no-op. Thin River adapter: `SweepWorker` + hourly periodic job (`INVOICE_SWEEP_INTERVAL` override).
6. **Bootstrap + lifecycle** — `recurringPlanAdapter` (resolves rent/renter/profile + `DuePeriodsToIssue`); `wireRecurringInvoiceGeneration` (flag-gated — River not built/started when the flag is OFF); `FinancialModule.Start/Stop`.

**Tests:** 8 planner unit + 5 sweeper unit + 13 lead_time unit + 2 real-Postgres generator integration; River migration verified via Goose in a testcontainer.

**Scheduler directive honored:** the sweeper only issues `billing_role=recurring` for `invoice`-mode leases; with the flag OFF there are none → no overlap with the robfig/cron `financial_scheduler`. Consolidate cron→River later ([[project_river_vs_custom_scheduler]]).

---

## Live smoke on the populated dev DB (2026-08-17) — found + fixed 4 prod-blockers

Ran the branch binary flag-ON (`INVOICE_GENERATION_ENABLED=true`) against `maagi-postgres-dev` (4 weeks of real data, **never a fresh DB**). All four bugs below were invisible to unit + testcontainer tests because testcontainers run as a single superuser on an empty schema (see [[feedback_smoke_on_populated_db_not_testcontainer]]).

| # | Symptom | Root cause | Fix |
|---|---|---|---|
| 1 | `permission denied for table river_queue`; app fails to boot with flag ON | River tables owned by the migrating role; runtime connects as `app_user` with no grant | Grant migration `20260817214615` (`GRANT` CRUD + sequence usage to `app_user`, mirrors `numbering_schemes`) |
| 2 | `tenants_swept=0` | `FindActive` under `RunInSystemContext` hits RLS on `tenant.organizations` → 0 rows | Enumerate via SECURITY DEFINER `tenant.list_tenants_for_workflow_reconciler()` |
| 3 | Tenant `lead_time_days` ignored → nothing ever due | Planner resolved `Default<countryPack<lease`, skipping the tenant **L2** layer | Chain L0<L1<L2<L3 via `GetLeaseDefaults` |
| 4 | KCRA leases never swept | Tenant-status filter allowed only `active`; KCRA is `onboarding` | Exclude only terminal states (`suspended`/`deleted`/`cancelled`/`archived`) |

**End-to-end result (after fixes):** River starts → sweep enumerates 50 tenants → issues the next recurring invoice for each invoice-mode lease (**4 issued**, Oct-2026 period, correct `FACT-…` numbers, `sent`). Repeat sweeps issue **0** (planner excludes already-issued periods = efficient idempotency). Charges post to the ledger for fully-activated leases (renter_account balance moved).

**Reconciliation caveat (resolved):** the reused Aug-9 test leases carry a **pre-IF-14 duplicate first-invoice charge** (600k), so their reconciliation shows a mismatch that is *pre-existing contamination, not the sweep*.

**Clean delta-0 proof (2026-08-17):** created + activated a fresh KCRA lease via `scripts/ops/smoke-e2e-lease-creation.sh` (flag ON → `billing_mode=invoice`). Reconciliation:

| Stage | ledger | invoice outstanding | delta | status |
|---|---|---|---|---|
| Activation → first invoice (deposit+prepaid) | 600,000 | 600,000 | **0** | `match` |
| Rolling sweep → + recurring (Oct rent) | 750,000 | 750,000 | **0** | `match` |

The sweep added the 150k recurring rent to **both** the invoice and ledger sides, holding delta-0. Go-forward activation + rolling generation both reconcile clean end-to-end (IF-13 account + IF-4 charge + IF-14 no-double + IF-5a recurring).

---

## Follow-ups
- FE `lead_time_days` control in `AccountingSettings.vue`.
- First-invoice adapter has the same L2-skip gap (documented; its own fix).
- **Inherited/existing renters** (mid-lease onboarding, no First Invoice): the rolling generator does not require a First Invoice, but account-creation is coupled to it and period anchoring would replay paid history — design in [`../../../../proposals/agency/financial/invoice/12-onboarding-existing-renters.md`](../../../../proposals/agency/financial/invoice/12-onboarding-existing-renters.md).
- Enable the flag in dev/staging only after G5 + IF-11 (flag stays OFF in prod).
- Test entities from the clean-proof run are left in KCRA (lease `28a055d9`); harmless (flag OFF ⇒ no further generation) — clean up via the script's printed SQL if desired.
- Prod: run the IF-14 dup-check query before deploying `20260809031929`; confirm `app_user` grants apply under the prod migration role.
