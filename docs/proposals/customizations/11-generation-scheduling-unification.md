# Generation-scheduling unification — River-only, separate renter/owner schedules

## Revision History

| Date | Version | Change |
|------|---------|--------|
| 2026-10-11 | 0.4 | **Deep current-state audit** (3 code-traced investigations, citations below). Corrects 0.3: renter double-gen verdict = **safe** (only `RecurringSweeper` writes invoice records; idempotent + default-off; the other two paths are document-only). **Owner has a real GAP**: the scheduled path renders a statement *document* but persists **no `owner.owner_statements` record** (never calls `GenerateStatement`); Temporal dormant; live cron is `0 8 1 * *`/previous-month; `statement_day_of_month` dead. **No auto-provisioner** for tenant schedules. Knob→cron seam identified in `CreateSchedule`. Re-scoped owner work accordingly. |
| 2026-10-11 | 0.3 | Current-state finding (superseded by 0.4): Temporal already out of the owner path; owner statements via docAutogen `BatchDocumentGenerationHandler`. |
| 2026-10-11 | 0.2 | Decisions locked: **D1** retire Temporal → River; **D2** owner default = **month-end (day 28)**; **D3** group = **Financial**; **D4** flip renter L0 default to **absolute day 25 now**. |
| 2026-10-11 | 0.1 | Refines config-reorg **axis F**. Two **separate** resolver-backed generation-schedule knobs (renter + owner), each absolute-or-relative; consolidate both generators onto **River** and retire the Temporal owner-statement Schedule. Grounded in the current two-scheduler code. Supersedes the "one shared knob" sketch in `08-config-reorganization-plan.md` §F. |

## Problem

Generation timing lives in two unrelated places, on two different engines, with two
different shapes — and only one of them is tenant-configurable in a UI:

| Concern | Knob | Default | Shape | Engine | Configurable |
|---|---|---|---|---|---|
| Renter invoices + statements | `PaymentProfile.LeadTimeDays` (`DefaultLeadTimeDays=14`) | 14 | **relative** (N days before due) | **River** `RecurringSweeper` | API only, no UI |
| Owner statements | `LeaseDefaults.StatementDayOfMonth` | 5 | **absolute** (day-of-month) | **Temporal** per-tenant Schedule → `StatementWorkflow` | API + settings |

Consequences:
- **No absolute option for renter generation.** The agency wants "generate on the 25th"
  (absolute); today renter generation is relative-only.
- **Two engines to operate** (River + a per-tenant Temporal Schedule). Temporal is pilot-gated
  and platform-admin-only here, so owner-statement scheduling carries infra the rest of the
  system doesn't need.
- **No shared config contract.** Neither knob routes through `customizations.Resolve[T]`, so
  neither gets L1 (country pack) / L3 (entity) for free, and the inventory can't govern them
  uniformly.

## Direction (user)

1. **Separate knobs for renter and owner** — they bill on different rhythms; one shared knob
   would couple them. Keep two.
2. **Both support absolute _or_ relative.** Renter default = **absolute day 25**. Owner default
   = TBD (decision D2).
3. **Consolidate on River.** Move owner-statement generation off Temporal onto a River periodic
   job, and retire the per-tenant Temporal Schedule. One scheduling engine.

## Proposed design

### 1. One shared value type, two distinct knobs
A single cohesive value type (resolved as a whole, later-layer-wins), used by both knobs:

```go
// internal/shared/customizations (or a shared scheduling domain pkg)
type GenerationScheduleMode string
const (
    GenerationModeAbsolute GenerationScheduleMode = "absolute" // fire on AbsoluteDay each period
    GenerationModeRelative GenerationScheduleMode = "relative" // fire LeadDays before the due date
)
type GenerationSchedule struct {
    Mode        GenerationScheduleMode `json:"mode"`
    AbsoluteDay int                    `json:"absolute_day,omitempty"` // 1..28 (month-safe)
    LeadDays    int                    `json:"lead_days,omitempty"`    // relative mode
}
```

Two resolver-backed knobs, each `Resolve[GenerationSchedule]` with L0 Initial + L2 tenant +
L1/L3 reserved:
- **`renter_generation_schedule`** — L0 = `{absolute, day 25}` *(the deliberate change)*.
- **`owner_generation_schedule`** — L0 = decision D2.

Backward-compat readers (behaviour-neutral transition):
- Renter: if no `renter_generation_schedule` set but `lead_time_days` is, resolve to
  `{relative, lead_days: lead_time_days}` — so nothing moves until a tenant/op opts in.
- Owner: if no `owner_generation_schedule` set but `statement_day_of_month` is, resolve to
  `{absolute, day: statement_day_of_month}`.

### 2. Consolidate generation on River
- Keep the existing **River** `RecurringSweeper` for renter invoices; teach it to read
  `renter_generation_schedule` and compute the fire date for **both** modes (absolute: the
  configured day of the target period; relative: `due - lead_days`, today's behaviour).
- Add a **River periodic job** for owner statements that invokes the *same* statement
  generation logic the `StatementWorkflow` calls today (extract the core so Temporal and River
  share it during transition), gated on `owner_generation_schedule`.
- **Retire** the per-tenant Temporal Schedule once the River owner job is proven (decision D1);
  keep `StatementWorkflow`'s business logic, drop the Temporal *scheduling* wrapper.

### 3. Config-reorg fit (A/B)
- **A1:** both knobs land resolver-backed from day one (no legacy direct-read to migrate — new
  knobs built on `Resolve[T]`).
- **A2:** add `RenterGenerationSchedule` / `OwnerGenerationSchedule` settings fields to the
  guard watchlist so they can only be read via their getters.
- **B1:** group both under **Operations** (generation cadence) — or **Financial**; decision D3.
- **D (UI):** both knobs get a Settings control (mode toggle + day/lead input) — closes the
  current renter-generation UI gap too.

## Behaviour-neutrality & rollout

Each step is independently shippable and behaviour-neutral **until** a deliberate default flip:

1. ✅ **Foundation (neutral) — DONE** (commit `fdb0dbc05`): `GenerationSchedule` type + both
   resolvers (L0 renter `{absolute,25}` / owner `{absolute,28}`, L2 explicit-only) + B1 group +
   A2 guard + inventory. Nothing consumed it yet → zero behaviour change.
2. ✅ **Wire River renter — DONE**: the planner (`recurringPlanAdapter`) resolves
   `GetRenterGenerationSchedule` per tenant and the schedule walk uses it
   (`DuePeriodsToIssueWithSchedule`). This is where the renter default **flips to absolute-25**
   (D4). The relative path is byte-for-byte parity with the old `EffectiveLeadTimeDays` walk
   (proven by `TestDuePeriodsWithSchedule_RelativeParity`). **Gated:** the sweeper only runs when
   `invoice_generation_enabled` is ON (OFF in prod → zero prod impact today; Dev sees the 25th).
3. ✅ **Double-generation verification — DONE** (this audit): renter record-creation is singular,
   idempotent, default-off; universal-scheduler paths are document-only. Safe.
4. **Owner generation (re-scoped to the real gaps — see §current-state G1–G5):**
   - ✅ **G1 — DONE:** scheduled owner runs now persist a real statement. A dedicated
     `OwnerStatementScheduleActionHandler` (`owner/integration`) calls
     `OwnerStatementService.GenerateScheduledStatements` (list active owners → skip owners that
     already have a statement for the period → `GenerateStatement`, which persists the
     `owner.owner_statements` record **and** triggers the PDF). Registered in the cross-module phase
     (`init_modules.go`), **overriding** the document-only batch handler for `monthly_owner_statements`
     (batch handler stays as a safe fallback if the owner service is unavailable). Idempotent re-fire.
     Period still defaults to previous month (G3 revisits current-cycle).
   - ✅ **G4 — DONE (owner):** `ProvisionOwnerStatementSchedules` (bootstrap, run in the cross-module
     phase) enumerates active agency tenants via `tenant.list_tenants_for_workflow_reconciler()` and
     ensures each has a `monthly_owner_statements` schedule — idempotent + non-destructive (skips
     tenants that already have one, preserving Échéanciers UI edits). Best-effort; `service` role for
     the cross-tenant writes. (Renter needs no provisioner — the `RecurringSweeper` already reads the
     knob directly.)
   - ✅ **G2 — DONE (owner):** the provisioned schedule's cron is seeded from
     `GetOwnerGenerationSchedule` via `GenerationSchedule.ToCron()` (`0 8 {day} * *`), falling back to
     the definition default for relative/invalid knobs. Knob = default; the UI override is preserved
     (we never overwrite an existing schedule).
   - ✅ **G3 — DONE:** owner period is now chosen "smart" by fire date (`periodForFireDate`): on/after
     day 15 → current (closing) month; before → previous month. Correct for both the month-end default
     (current) and early-firing custom schedules (previous). Explicit config period still wins.
   - **G5 (cleanup):** delete the dormant Temporal `StatementWorkflow` + reconciler dead code; retire
     `statement_day_of_month`. *(next)*
5. ✅ **UI (axis D) — DONE:** backend `GET`/`PATCH /tenants/current/generation-schedules`
   (`tenant_settings_generation.go`, validated, tested) + the `GenerationScheduleEditor.vue` settings
   control (renter + owner cards, mode toggle + day/lead inputs) embedded in `AccountingSettings.vue`,
   with `generationSchedule` i18n (en + fr) and a `generationScheduleApi` adapter (+ vitest).
6. **Legacy cleanup:** one-time migrate any non-default `lead_time_days` into the renter knob; retire
   the vestigial fields.

## Discovered current state (2026-10-11, deep audit) — supersedes §Problem's engine assumptions

Three code-traced investigations. The scheduling subsystem is **already River-only**; the engine
question in §Problem is moot. Key facts, with citations:

### Engine & provisioning
- **River is the sole engine.** The `SCHEDULING_ENGINE` robfig/cron runtime was retired; the code
  unconditionally uses the River dispatcher-sweep (`scheduling.go:199-208`, `noopCronScheduler` at
  `:114-123`). robfig survives only as the cron *parser* in `scheduling/next_run.go`.
- **Universal scheduler** = `messaging.schedule_definitions` (global template: `schedule_type`,
  `default_cron_expression`, `default_config`) + `messaging.tenant_schedules` (per-tenant
  `cron_expression`, `config`, `next_run_at`). A River dispatch job (1-min, `schedule_dispatch.go:37`)
  reads due rows, atomically `ClaimDueSchedule`, enqueues execute jobs → `ScheduleExecutorImpl`
  looks up the handler by `schedule_type` and calls `Handle(...)` (`schedule_executor.go:195-199`).
- **A TenantSchedule's cron comes ONLY from the UI request** (`CreateSchedule` does
  `cronExpression := req.CronExpression`, `universal_scheduler_service.go:158`); the definition's
  `DefaultCronExpression` is **never read at creation**.
- **There is NO auto-provisioner.** The only writer to `tenant_schedules` is `CreateSchedule` via the
  Échéanciers UI handler (`tenant_schedule_handler.go:64-157`, `POST /api/v1/schedules`). A tenant has
  an owner/renter schedule **only if an agency created one**. Startup `NormalizeNextRun` only
  backfills NULL `next_run_at` on existing rows — it creates nothing.
- The `messaging.get_tenant_schedule_by_id` error seen on some envs was **drift**, self-healed by
  migration `20261005140000`; the code path is complete.

### Renter invoices — double-generation verdict: SAFE
- **Only `RecurringSweeper` writes `financial.invoices` records** (`recurring_invoice_generator.go:163`
  `CreateInvoice`), is **default-OFF** (`IsInvoiceGenerationEnabled`, gated at
  `recurring_invoice_wiring.go:263` + runtime `recurring_sweeper.go:143`), self-idempotent
  (in-tx `RecurringInvoiceExists` + partial unique index `uq_invoice_lease_role_period`,
  `schema.sql:14074`). It reads the renter knob **directly** (step 1) and runs as a **standalone**
  hourly River periodic job — *not* via the universal scheduler.
- The universal-scheduler paths **`invoice_generation`** (`DocumentScheduleActionHandler`) and
  **`monthly_rental_invoices`** (`BatchDocumentGenerationHandler`) are **document renderers only** —
  both terminate in `DocumentGenerationService.GenerateDocument` (`document_generation_lifecycle.go:218`),
  which writes only the `documents` table + a PDF, never an invoice record.
- **Verdict:** no scheduled double-generation of invoice *records*. Only residual risk is *cosmetic*
  duplicate `documents` rows if two document schedules target one lease under mismatched
  `related_entity` strings (bounded by the `FindLatestByRelatedEntity` guard).

### Owner statements — a real DATA GAP (bigger than "retire Temporal")
- The **live scheduled path** (`monthly_owner_statements` → `BatchDocumentGenerationHandler.
  handleOwnerStatements`, `batch_schedule_handler.go:97`) renders a `TypeStatement` **document** per
  active owner via the **read-only** `owner` assembler (`owner_statement_assembler.go:116,147`). It has
  **no `OwnerStatementService` dependency** and **never calls `GenerateStatement`** → **no
  `owner.owner_statements` record is persisted on schedule** (no status lifecycle, no line items, no
  remittance/payment-batch linkage).
- The **DATA path** that *would* persist a statement (`OwnerStatementService.GenerateStatement` →
  `CreateStatement` INSERT, `owner_statement_generation.go:13,79`) is only triggered **manually**
  (HTTP `owner_financial_handler.go:126`), by the **payment-batch P7 hook**
  (`payment_batch_service.go:482`), gRPC, or bulk — **never by a schedule**. (Note: that INSERT
  persists the statement *header* with recalculated totals; line items are in-memory inputs there,
  rowed separately only via `financial_integration_service`.)
- **Temporal `StatementWorkflow` is dormant on both ends**: activities are nil no-ops
  (`temporal.go:818-819`, `statement.go:173`) and the per-tenant Schedule is cleanup-only/deleted
  (`temporal.go:865`).
- **Live cron:** the seeded definition is `0 8 1 * *` — **1st of month, 08:00**, for the **previous**
  month (`previousMonthPeriod()`, `batch_schedule_handler.go:286`). Not day-5, not day-28.
- **`statement_day_of_month` is dead** as a cron driver — read only by the retired Temporal
  reconciler, then ignored (`shouldHaveSchedule=false`). Still stored/validated via the settings API.

### Knob → cron seam (for the "knob = default, UI overrides" decision)
Cleanest seam = seed `TenantSchedule.CronExpression` from the knob **at creation** in
`UniversalSchedulerService.CreateSchedule` (`:158`): when `req.CronExpression` is empty **and** the
type is `monthly_owner_statements` / `monthly_rental_invoices` / `invoice_generation`, derive the cron
from `GetOwnerGenerationSchedule` / `GetRenterGenerationSchedule` (new `GenerationSchedule → cron`
helper, e.g. `0 8 {AbsoluteDay} * *`), else fall back to `definition.DefaultCronExpression`. An
explicit UI cron always wins; `UpdateSchedule` keeps the override path. **Caveat:** with no
auto-provisioner, this only affects schedules created *after* the change — "every tenant tracks the
knob" additionally needs a reconciler/auto-provisioner (or a UI default).

### Implication for axis F
"Retire Temporal" is effectively **already done**. The real owner-side work is: **(G1)** close the
DATA gap — make scheduled owner runs persist an `owner.owner_statements` record (wire the batch
handler to `GenerateStatement`, or add a dedicated statement action handler), **before** worrying
about cron day; **(G2)** knob→cron seeding at `CreateSchedule`; **(G3)** owner period = current cycle
when month-end; **(G4)** auto-provisioner so every active tenant has the two schedules; **(G5)**
delete the dormant Temporal `StatementWorkflow`. G1 + G4 are the substantive gaps; G2/G3 are the
config-timing polish; G5 is cleanup.

## Decisions (locked 2026-10-11)
- **D1 — Temporal:** ✅ **Retire** the owner-statement Temporal Schedule; owner statements move
  to a River periodic job over the shared statement core. One scheduling engine.
- **D2 — Owner default:** ✅ **Month-end, day 28** (month-safe). This changes owner behaviour
  from day 5 → 28 when the River owner job goes live.
- **D3 — Group:** ✅ **Financial** (both knobs).
- **D4 — Renter default:** ✅ **Flip now** — L0 renter default = `{absolute, 25}`. The effective
  change lands when the River renter sweeper reads the knob.

### Consequence of flip-now (D4 + D2)
Because both L0 defaults deliberately change (renter → absolute 25, owner → absolute 28), the
L2 layer contributes **only an explicitly-set new knob** — the legacy `lead_time_days` /
`statement_day_of_month` values are **not** auto-promoted (promoting them would re-pin the old
defaults and defeat the flip). Tenants that genuinely need the old timing set the new knob
explicitly; a one-time migration of any **non-default** legacy values into the new knobs is a
follow-up (tracked in rollout step 1). Both legacy fields become vestigial for generation once
the River jobs read the new knobs, and are retired in a later cleanup.

## Non-goals
- The statement *content* / numbering (owned by `renter-statement-numbered-doc` +
  `owner-statements-unification`).
- Proration policy (separate knob).
- Per-renter cadence variance within a tenant (handled by frequency + the schedule anchor, not
  this knob).

## References
- `08-config-reorganization-plan.md` §F (the sketch this supersedes).
- `10-config-axes-ab-implementation-plan.md` (A1/A2/B1 recipe this follows).
- `agency/invoice-first/schedule-reconciliation-with-import.md` v0.4 (generation vs import reconcile).
- Code: `financial/application/services/recurring_sweeper.go` (River renter),
  `workflows/owner/statement.go` (Temporal owner), `rental/domain/payment_profile.go`
  (`LeadTimeDays`), `tenant/domain/lease_defaults.go` (`StatementDayOfMonth`).
