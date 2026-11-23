# 10 — Backend audit: financial module, billing side (prefix FBIL-)

## Status: complete

Commit audited: `4a1761f32` (main). Static review only. Boundaries: payment allocation/correlation and webhooks → `10-backend-financial-payments.md` (FPAY-*); ledger posting/payouts → `10-backend-financial-ledger.md` (FLED-*). Findings already filed there are referenced, not repeated.

## 1. Scope covered

- **Routes**: `/invoices` and `/recurring-schedules` groups in `financial/presentation/routes/financial_routes.go:104-133, 315-345`; `/renter-statements` + `/renters/me/statements` (`:818-866`); `/arrears` (`:746-772`); `/financial/reconciliation/invoice-ledger` (`:655-672`); route files `invoice_run_routes.go`, `invoice_reconcile_routes.go`, `first_invoice_preview_routes.go`, `country_first_invoice_preview_routes.go`, `renewal_preview_routes.go`, `numbering_routes.go`, `commission_rule_routes.go`.
- **AuthZ plumbing used by these routes**: `AuthMiddleware.RequirePermission` → `decidePermission` (legacy `CanAccessResource` / Casbin, scope non-deciding), `DataAccessMiddleware` + persona allow-list (`internal/shared/authz/persona/routes.yaml`), `AgencyAdminOnlyMiddleware`, role grants in `configs/reference/role_catalog.json` (DB-first catalog) and `configs/roles/real-estate-professional.yaml`.
- **Handlers**: invoice, invoice_run, invoice_settlement (thin; service is FPAY scope), invoice_reconcile, invoice_ledger_reconciliation, recurring_schedule, first/country/renewal previews, numbering, commission_rule, arrears, renter_statement.
- **Services/domain/repos**: `invoice_service*.go`, `domain/invoice.go`, `domain/invoice_composition.go`, `fee_composition.go`, `first_invoice_generator.go`, `recurring_invoice_generator.go`, `recurring_sweeper.go`, `recurring_invoice_generation_service.go` (legacy schedules), `domain/recurring_schedule.go`, `invoice_numberer.go`, `commission_rule_service.go` + `domain/commission_rule.go`, `renter_statement_issuer.go`, `arrears_reader.go`, invoice/recurring sqlc queries, `invoice_pgx_writer.go`.
- **Shared**: `internal/shared/feecalc`, `internal/shared/numbering` (invoice path), statements HTTP read.
- **Jobs/events**: River `recurring_invoice_sweep`, `invoice_schedule_reconcile`; `invoice.created` consumers (PDF, ledger posting, renter-statement issuing + rent-notice payment link).
- **Wiring**: `first_invoice_wiring.go`, `recurring_invoice_wiring.go`, `invoice_billing_wiring.go`, `fee_catalog_wiring.go`, `financial_invoice_adapters.go`, `renter_statement_wiring.go`, `invoice_import_wiring.go` (skimmed).
- **Migrations**: baseline DDL for `financial.invoices`, `invoice_items`, `recurring_invoice_schedules`, `renter_statements`, `tenant.numbering_*`; `20261109*` (CIV fee catalog), `20261112*` (engagement commission type, commission_rules), `20261114113432`, `20261115170207` (payment link ↔ rent notice).
- **Skipped / shallow**: rental-side planner internals (`rental/domain/recurring_schedule.go`, `effective_schedule.go`) read only for period/due-date semantics; late fees on `rent_payments` (rental-ops slice); documents renderer (documents slice); `PaymentCorrelationService` internals (FPAY).

## 2. Summary table

| ID | Severity | Area | Title | Confidence |
|---|---|---|---|---|
| FBIL-01 | High | AuthZ | `POST /recurring-schedules/generate-and-schedule` has no permission gate: any staff role creates invoices + recurring schedules | Confirmed |
| FBIL-02 | High | Money/Dates | Legacy recurring schedules compute the next run from the wall-clock of the last run minus `days_in_advance`: drift, month-end skew, and repeat billing when `days_in_advance` ≥ interval | Confirmed |
| FBIL-03 | Medium | Concurrency | Legacy schedule generation: invoice insert and schedule advance in separate transactions, no row lock, no (schedule, occurrence) uniqueness → duplicate invoices | Confirmed |
| FBIL-04 | Medium | AuthZ | `POST /recurring-schedules/trigger-generation` (a write) is gated on `financial:read` | Confirmed |
| FBIL-05 | Medium | Money | `mark-paid` and `PUT /invoices/:id/status` settle an invoice with no payment, allocation or ledger leg; mark-paid wipes invoice metadata; `PUT /status` drops domain events | Confirmed |
| FBIL-06 | Medium | Money/Events | Cancel leaves the renter-AR charge and any partial allocations in place, emits no event, and the period can never be re-billed (unique index counts cancelled invoices) | Confirmed |
| FBIL-07 | Medium | Money | Invoices in status `overdue` disappear from the arrears queue, promise outstanding, invoice stats and the overdue list | Confirmed |
| FBIL-08 | Medium | Money | float64 line math with truncation (qty × unit, tax %), and DB-generated numeric(15,2) item totals that diverge from the JSON minor-unit totals | Confirmed |
| FBIL-09 | Medium | Money | Fee catalog currency is ignored: catalog amounts (XOF) are applied as minor units of the lease currency | Confirmed |
| FBIL-10 | Medium | Validation | Invoice force-run accepts any future period: up to 600 periods per lease issued (and charged to the renter ledger) in one HTTP request | Confirmed |
| FBIL-11 | Medium | AuthZ/Money | Lease/unit/property/engagement-scope commission rules writable with `leases:write` (leasing agents, agency staff, property agents) — rules feed commission at posting | Confirmed |
| FBIL-12 | Medium | Concurrency | Rent notice (renter statement) issuance has no (lease, period) unique constraint: concurrent `invoice.created` deliveries issue duplicate notices + payment links | Likely |
| FBIL-13 | Medium | Concurrency | Invoice status writes are full-row rewrites with no version check or lock: cancel / mark-paid / send race settlement (extends FPAY-04) | Likely |
| FBIL-14 | Medium | Errors | Raw `err.Error()` returned in `details` on billing 4xx/5xx (DB/constraint text) | Confirmed |
| FBIL-15 | Low | Events | `SendInvoice` posts the renter charge in a fire-and-forget goroutine with `context.Background()` (lost on failure, check-then-insert race) | Confirmed |
| FBIL-16 | Low | Dates | "Overdue" means `due_date < now()` at UTC midnight: an invoice is overdue on its due day | Confirmed |
| FBIL-17 | Low | Numbering | `starting_number` can rewind an invoice counter → unique-violation failures on every new invoice in that scope; numbering clock is server-local `time.Now()` | Confirmed |
| FBIL-18 | Low | Validation | Domain statuses `viewed`/`disputed` violate the DB CHECK; currency only `len=3`; `client_email` validated without `omitempty`; first-invoice preview month counts unbounded | Confirmed |
| FBIL-19 | Low | Money | Commission `Compute` truncates although documented as rounding; fixed-amount currency never compared with rent currency | Confirmed |
| FBIL-20 | Low | AuthZ | Numbering `GET`/`history`/`preview` ungated (any staff); arrears mixes currencies via `MAX(currency)` | Confirmed |
| FBIL-21 | Info | AuthZ | `financial:read:own` (property_owner) satisfies `RequirePermission("financial","read")`; only the persona allow-list keeps owners out of `/invoices` | Confirmed |
| FBIL-22 | Info | Money | No late-penalty engine and no pro-rata in invoice-first billing; `late_fee_percentage` never written; feecalc truncates percent fees | Confirmed |
| FBIL-23 | Info | Positive | Go-forward recurring generation, invoice numbering and first-invoice generation are correctly idempotent/atomic | Confirmed |

Counts: **Critical 0 · High 2 · Medium 12 · Low 6 · Info 3** (23).

## 3. Findings

### FBIL-01 | High | AuthZ | `POST /recurring-schedules/generate-and-schedule` has no permission gate
**Evidence:** `internal/modules/financial/presentation/routes/financial_routes.go:322`
```go
recurringRoutes.POST("", authMiddle.RequirePermission("financial", "create"), recurringScheduleHandler.CreateSchedule)
// Generate invoice immediately and create recurring schedule: system_admin, manager, agent
recurringRoutes.POST("/generate-and-schedule", recurringScheduleHandler.GenerateImmediateAndSchedule)
```
Handler `recurring_schedule_handler.go:763-877` → `RecurringInvoiceGenerationService.GenerateImmediateInvoiceAndSchedule` (`recurring_invoice_generation_service.go:412-530`) creates an invoice via `InvoiceService.CreateInvoice` (numbered, outboxed `invoice.created`) and persists a recurring schedule. The `invoice.created` ledger subscriber posts the renter-AR charge **without checking invoice status** (`invoice_ledger_poster.go:190-240`), resolving the account from the request-supplied `contract_id` or `client_id` (`:534-551`), so even this draft invoice is charged to an invoice-mode renter's ledger. No role/permission check anywhere on the path; `client_id`, `client_email`, items and amounts are taken from the body without checking the client belongs to the tenant.
**Impact:** Any agency staff role — including roles with **no** financial grant in the catalog (`agency_staff`, `leasing_agent`, `property_agent`, `maintenance_coordinator`) — can create numbered agency invoices for arbitrary amounts, post the matching debit to any invoice-mode renter's ledger (renter balance, rent notices, arrears), and set up recurring billing. Renter/owner/vendor tokens are blocked by the persona allow-list (`data_access.go` → `persona.AllowRoute`); other-tenant objects are not reachable (RLS + tenant from JWT).
**Confidence:** Confirmed (route → handler → service traced).
**Suggested direction:** Gate it like `POST /recurring-schedules` (`financial:create`), and validate `client_id` against the tenant's renters/clients.

### FBIL-02 | High | Money/Dates | Legacy schedule next-run drifts and can re-bill
**Evidence:** `internal/modules/financial/domain/recurring_schedule.go:299-328`; `MarkGenerated` (`:187-214`) stamps `LastGeneratedAt = now` then recomputes.
```go
baseDate := s.StartDate
if s.LastGeneratedAt != nil { baseDate = *s.LastGeneratedAt }   // wall clock of the run
case FrequencyMonthly: nextDate = baseDate.AddDate(0, s.Interval, 0)
...
nextDate = nextDate.AddDate(0, 0, -s.DaysInAdvance)
```
**Impact:** (a) The schedule is anchored to *when generation ran*, not to `start_date + n×interval`, and `days_in_advance` is subtracted again every cycle: if runs happen as soon as due (e.g. an operator/cron hitting `trigger-generation` daily), each period starts `days_in_advance` earlier than the last (5 days/month → an extra invoice roughly every 6 months). (b) `days_in_advance` has `min=0` but no upper bound relative to the interval: with weekly + 7, or monthly + ≥28-31, `next ≤ now` immediately, so every trigger issues another invoice. (c) `AddDate` normalises month ends (Jan 31 + 1 month = Mar 3), shifting all later periods. (d) `MarkFailed` re-schedules at `now + 1h`, also off-calendar. Invoices carry no `period_start`, so nothing downstream detects the duplication. Reachability: these schedules are generated only via `POST /recurring-schedules/trigger-generation` (FBIL-04) and created via `POST /recurring-schedules` / `generate-and-schedule` (FBIL-01); the River sweep does not drive them (`recurring_sweeper.go:19-23`).
**Confidence:** Confirmed (arithmetic from code; frequency of manual triggering is operational).
**Suggested direction:** Compute occurrences from `start_date` + occurrence index with month-end clamping, store a period key on the generated invoice, and cap `days_in_advance` below the interval — or retire this legacy path in favour of the lease-based generator.

### FBIL-03 | Medium | Concurrency | Legacy schedule generation is not atomic or locked
**Evidence:** `recurring_invoice_generation_service.go:179` (`CreateInvoice` — its own tx) then `:208` (`scheduleRepo.Update` — a separate `RunInTenantTx`); failure path `:81` (`schedule.MarkFailed` → retry `now+1h`). Due schedules are read with `ListActiveRecurringInvoiceSchedulesDueBy` (no `FOR UPDATE`/`SKIP LOCKED`); invoices get `recurring_schedule_id` + `schedule_occurrence` but there is no unique index on them (baseline only has plain indexes `idx_invoices_recurring_schedule_id`, `idx_invoices_schedule_occurrence`).
**Impact:** Two concurrent `trigger-generation` calls (two users / double click / retry) both generate the same occurrence. If the schedule update fails after the invoice committed, `MarkFailed` re-arms the schedule for one hour later and the next trigger issues the same occurrence again. Duplicate receivables for the client.
**Confidence:** Confirmed (code path); duplicate frequency depends on usage.
**Suggested direction:** Do the invoice insert and schedule advance in one tx with the schedule row locked, and add a partial unique index on `(recurring_schedule_id, schedule_occurrence)`.

### FBIL-04 | Medium | AuthZ | `trigger-generation` is a write gated on `financial:read`
**Evidence:** `financial_routes.go:343-344`
```go
// Manual generation trigger: system_admin only (for testing)
recurringRoutes.POST("/trigger-generation", authMiddle.RequirePermission("financial", "read"), recurringScheduleHandler.TriggerGeneration)
```
Handler `recurring_schedule_handler.go:709-748` → `GenerateScheduledInvoices` creates invoices for every due schedule of the tenant.
**Impact:** Read-only finance roles (`collections_agent`, `property_manager`, `accountant`, `agency_manager`) can mass-issue invoices. Combined with FBIL-02/03 this is the only driver of legacy schedules, so it is also the duplicate-billing trigger. Personas blocked by the allow-list.
**Confidence:** Confirmed.
**Suggested direction:** Require `financial:create` (or agency admin), matching the comment, or remove the endpoint.

### FBIL-05 | Medium | Money | Manual "paid" paths bypass settlement and the ledger
**Evidence:** `domain/invoice.go:530-563` (`MarkAsPaid`): `i.PaidAmount = i.TotalAmount`, synthetic payment ID, and `i.Metadata = sharedDomain.JSONRaw(jsonBytes)` (`:559`) **replaces** the whole metadata map with `{payment_method, payment_reference, paid_at}`. `PATCH /invoices/:id {action:"mark-paid"}` → `InvoiceService.MarkInvoicePaid` (`invoice_service_write.go:346-399`). `PUT /invoices/:id/status` → `UpdateInvoiceStatus` (`:254-299`) calls `invoice.UpdateStatus` (allows `sent/overdue/partial → paid`, `paid → refunded`) then `s.invoiceRepo.Update` and a no-op `publishStatusChangeEvent` (`invoice_service.go:425-434`); the `invoice.paid` domain event raised by `UpdateStatus` is never written to the outbox on this path.
**Impact:** A user with `financial:update` (agency owner/admin, finance manager) can mark a partially paid or unpaid invoice paid with no `payment_allocations` row and no renter-AR credit leg: the invoice says paid, the renter ledger/statement still shows the debt, invoice↔ledger reconciliation breaks, owner commission/payout is not recognised. Metadata used by the PDF/avis path (document id, lease linkage keys) is lost on mark-paid. `PUT /status → refunded` flips status without any refund (see FPAY-16 for the payment side).
**Confidence:** Confirmed.
**Suggested direction:** Route "mark paid" through the settlement service (record a manual payment → allocation → ledger leg), merge rather than replace metadata, and restrict `PUT /status` to non-monetary transitions with outbox emission.

### FBIL-06 | Medium | Money/Events | Cancel has no financial reversal and blocks re-billing
**Evidence:** `domain/invoice.go:566-572` (`Cancel` only refuses `paid`, so `partial` invoices can be cancelled); `CancelInvoice` (`invoice_service_write.go:403-430`) only persists status; no `invoice.cancelled` event is ever emitted (only `invoice.paid` exists as a domain event; consumers in `financial/infrastructure/events` subscribe to `invoice.created` only). Charge legs are posted on `invoice.created`/`send` (`invoice_ledger_poster.go:135-250`, `invoice_service.go:362-424`) and there is no reversal path. `uq_invoice_lease_role_period` (baseline `:18195`) and the generator probe `RecurringInvoiceExistsForLeasePeriod` (`invoice.sql:82-89`) both count cancelled rows.
**Impact:** Cancelling a rent invoice (or a draft — drafts are already charged, see FBIL-01) leaves its charge on the renter account (renter appears to owe), leaves cash allocated to a cancelled invoice (no credit/refund), and the lease period can never be re-issued by the generator or force-run — the only correction path is a manual, lease-less invoice that the arrears queue, statements and reconciliation don't see. No credit-note concept exists.
**Confidence:** Confirmed.
**Suggested direction:** Introduce a credit-note/void flow that reverses the charge leg, re-routes allocations to credit, emits `invoice.cancelled`, and excludes voided rows from the period uniqueness (or re-issues under a new billing role).

### FBIL-07 | Medium | Money | `overdue` invoices vanish from arrears and overdue figures
**Evidence:** `arrears_reader.go:66-69, 92-95, 131-134, 151-153` and `invoice.sql:174, 542, 551` filter `status IN ('sent','partial')`; open-invoice/allocation queries use `IN ('sent','viewed','partial','overdue')` (`invoice.sql:436, 450`) and others `NOT IN ('draft','cancelled')`. Status `overdue` is set by `ProcessOverdueInvoices` (`invoice_service_write.go:475`; `AutoMarkOverdue` defaults to true, `invoice_service.go:159`) — reachable via `POST /invoices/process-overdue` by any role holding `*:*` (enterprise `agency_owner`/`agency_admin` in `role_catalog.json`; platform admins are blocked by `DataAccessMiddleware`) — and by `PUT /invoices/:id/status {"status":"overdue"}` (`dto/invoice_dto.go:280-281`).
**Impact:** Once an invoice is marked overdue, the arrears (impayés) case queue, its summary/ageing buckets, payment-promise outstanding (`scopedOutstandingSQL`), `GetInvoiceStats.overdue_amount` and `ListOverdueInvoices` all under-report — exactly the invoices collections should chase. Settlement still sees them, so money is collectable but invisible.
**Confidence:** Confirmed (filters and both setters traced).
**Suggested direction:** Use one shared "open" predicate (`NOT IN ('draft','cancelled','paid','refunded')` + outstanding > 0) for every receivable query.

### FBIL-08 | Medium | Money | Float line math and dual numeric/JSON storage
**Evidence:** `domain/invoice.go:296, 302` and `domain/invoice_composition.go:202, 206`:
```go
Amount: int64(float64(unitPrice.Amount) * quantity),          // truncates
Amount: int64(float64(totalPrice.Amount) * taxRate / 100),     // truncates
```
Same in the legacy preview (`recurring_invoice_generation_service.go:258, 263`). `quantity`, `tax_rate` are `float64` end to end (`dto/invoice_dto.go:31-33`, `TaxRate float64` with `validate:"min=0,max=100"` that is only run on `CreateInvoice`/preview). Items are stored twice: JSON minor units (`unit_price_json`, `total_price`, `tax_amount_json`) and `unit_price numeric(15,2)` = `UnitPrice.Float64()` (major units, `invoice_pgx_writer.go:417`) with **generated** `subtotal/tax_amount/total` columns (baseline `:4011-4024`) rounded by numeric(15,2). Invoice-level `subtotal/total_amount/paid_amount` numeric columns are never written, so `balance_amount` is always NULL.
**Impact:** Fractional quantities (e.g. 0.5 month, 2.5 pages) and percentage tax lose up to one minor unit per line by truncation (biased against the agency; for XOF one franc per line, for EUR one cent); the DB-generated item totals use round-half-up on major units and can differ from the JSON totals the app uses, so any SQL/report reading `invoice_items.total` or `invoices.balance_amount` disagrees with the API. Request comment `UnitPrice int64 // Price in cents` is wrong for XOF (exponent 0) and invites `×100` client bugs.
**Confidence:** Confirmed.
**Suggested direction:** Integer math with explicit rounding (quantity as integer or decimal scaled), drop or stop relying on the numeric mirror columns, and document minor units per ISO exponent.

### FBIL-09 | Medium | Money | Fee catalog currency ignored
**Evidence:** `fee_composition.go:16-19` (`CatalogFeeInput.Currency` populated in `first_invoice_wiring.go:359, 446, 768`) is never read; `domain.ComposeFeeLine` (`invoice_composition.go:139-150`) calls `feecalc.Calculate` with `Currency: monthlyRent.Currency`; `parseMinorUnits` (`fee_composition.go:209-222`) treats `"25000"` as minor units of whatever the lease currency is.
**Impact:** The CI pack's fixed fees (`registration_fee_fixed` 25 000, `legalization_fee` 5 000, `stamp_duty` 500 × 15 — all `"currency":"XOF"`, migration `20261109160914`) applied to a lease in EUR/USD (or any tenant using the CI pack with a non-XOF currency) become 250.00 / 50.00 / 5.00 — silent 100× under-billing on first and renewal invoices. Percent fees are unaffected.
**Confidence:** Confirmed (code); real impact needs verification of whether non-XOF leases use the CI pack.
**Suggested direction:** Reject or convert when catalog currency ≠ lease currency; express catalog amounts with their currency exponent.

### FBIL-10 | Medium | Validation | Force-run accepts any future period
**Evidence:** `invoice_run_handler.go` `CreateRun`: `period` only has to parse as `YYYY-MM`; `asOf` = end of that month; `RecurringSweeper.RunForTenant` (`recurring_sweeper.go:226-262`) runs synchronously in the request; the planner issues every period whose generation date ≤ `asOf`, bounded only by lease end and `maxRecurringPeriods = 600` (`rental/domain/recurring_schedule.go:24, 130-150`).
**Impact:** `POST /invoices/runs {"period":"2075-12"}` by a `financial:create` user issues every future rent invoice up to lease end (up to 600 per open-ended lease), each numbered, charged to the renter ledger synchronously (#498) and announced via `invoice.created` (PDF render, rent notice, payment link per notice). Long-running request, request timeout mid-way, renter balances inflated with future charges. Not reversible without FBIL-06's missing void flow.
**Confidence:** Confirmed.
**Suggested direction:** Bound `period` to the current month (+ the configured lead window), and move large runs to the River job.

### FBIL-11 | Medium | AuthZ/Money | Non-tenant commission rules writable with `leases:write`
**Evidence:** `commission_rule_routes.go` — `canWrite := RequireAnyPermission({leases, write}, {commissions, write})`; `commission_rule_handler.go:382-389` only restricts `scope=tenant` to agency admins. Catalog grants `leases:write` to `agency_staff`, `leasing_agent`, `property_agent`, `property_manager`, `agency_manager` (`configs/reference/role_catalog.json`). Rules are consumed by `CommissionResolver` in `invoice_ledger_poster.go:69-83` and `payment_service.go:898` (contrary to the migration's "No consumer reads it yet").
**Impact:** A leasing agent can create/patch/delete a property- or engagement-level rule (e.g. 0 % or 100 %, or a fixed amount in any currency) that overrides the negotiated management commission for every lease under it, shifting money between the agency and owners on the next posting. `DELETE` removes history (grandfathering windows). Personas blocked by the allow-list.
**Confidence:** Confirmed (gate + consumers); whether agents are meant to set lease-level overrides at lease creation is a product decision — property/engagement scope looks unintended.
**Suggested direction:** Require `commissions:write` for property/unit/engagement scopes (keep `leases:write` only for the lease-scope override written by the lease flow) and audit-log rule changes.

### FBIL-12 | Medium | Concurrency | Duplicate rent notices on concurrent delivery
**Evidence:** `renter_statement_issuer.go:209-245` — probe `FindByLeasePeriodCtx` then insert, in one READ COMMITTED tx without lock; baseline has only `uq_renter_statements_tenant_number` (`:18267`), no unique on `(tenant_id, lease_id, period_start)`. Handler `renter_statement_issuing_event_handler.go` issues via `inbox.ProcessIdempotent` (messageID = invoice id) but the payment-link send runs after and outside it; `uq_payment_links_statement` is per statement id.
**Impact:** Two concurrent handlers for the same period (NATS redelivery while the first is still running, or two invoices for one period — first + recurring, opening balance + recurring) can both pass the probe and issue two avis d'échéance with two numbers and two payment links sent to the renter. Inbox dedup narrows but does not close the window (depends on inbox claim semantics — not verified).
**Confidence:** Likely.
**Suggested direction:** Add a unique index on `(tenant_id, lease_id, period_start)` and treat the violation as an idempotent skip.

### FBIL-13 | Medium | Concurrency | Invoice status writes are last-writer-wins
**Evidence:** `invoice.sql:832-875` `UpdateInvoice` rewrites every mutable column `WHERE id AND tenant_id` (no `version` predicate although the column exists); reads (`GetInvoiceByID`, `ListOpenInvoicesByClient*`) take no `FOR UPDATE`; Send/MarkPaid/Cancel load-modify-save (`invoice_service_write.go:300-430`).
**Impact:** Beyond the payment-vs-payment race already filed as **FPAY-04**, a cancel or mark-paid racing a settlement silently overwrites `paid_amount_json`/`status` of the other: e.g. a cancelled invoice that has cash allocations, or a paid invoice reverted to `cancelled`. `UpdateInvoiceMetadata` shows the team already hit this for the PDF path.
**Confidence:** Likely.
**Suggested direction:** Optimistic `version` check (or `SELECT … FOR UPDATE`) on every invoice state transition.

### FBIL-14 | Medium | Errors | Raw error text in billing responses
**Evidence:** `presentation.SendErrorResponse` puts `err.Error()` in `details` (`internal/shared/presentation/errors.go:53-64`); billing handlers pass DB/service errors on 500s, e.g. `invoice_handler.go:184, 240, 307, 476, 570`, `recurring_schedule_handler.go:729, 842`, `numbering_handler.go` (`UpdateScheme` echoes `err.Error()` in the message), `invoice_run_handler.go`, `renter_statement_handler.go` (renter-facing `/renters/me/statements/*` 500s). Count in the 13 slice handlers: ~165 call sites pass an error object (4xx and 5xx).
**Impact:** Constraint names, SQL fragments, internal IDs and RLS errors reach clients — including renters on the `/me` statement endpoints. Same systemic issue as FLED-19.
**Confidence:** Confirmed.
**Suggested direction:** Log the error server-side and return a stable error code.

### FBIL-15 | Low | Events | Fire-and-forget charge posting on send
**Evidence:** `invoice_service_write.go` `SendInvoice`: `go s.autoPostChargeForInvoice(invoice, tenantID, userID)`; `invoice_service.go:362-424` uses `context.Background()`, `ExistsBySource` then `PostChargeToRenter` (check-then-insert), errors only logged.
**Impact:** On failure (no tenant in ctx for ctx-scoped repos, DB blip, process exit) the charge for a manually sent invoice is never posted and nothing retries; two concurrent sends cannot both pass `Send()` (status guard), but the goroutine can race the `invoice.created` ledger subscriber. Outbox atomicity is lost for this leg.
**Confidence:** Confirmed (code); runtime effect of the background ctx needs verification.
**Suggested direction:** Post the charge in the same tx (as the generators do, #498) or via the outbox subscriber only.

### FBIL-16 | Low | Dates | Due day counts as overdue
**Evidence:** `domain/invoice.go:575-581` `time.Now().UTC().After(i.DueDate)` with `due_date` a DATE (midnight UTC); SQL `inv.due_date < now()` (`arrears_reader.go:67`, `invoice.sql:174, 639, 675`). Periods/due dates are UTC midnight (`rental/domain/recurring_schedule.go:29-45`).
**Impact:** An invoice due on the 5th is "overdue" from 00:00 UTC on the 5th — shown as an impayé/overdue to renters and collections a full day early (more for agencies east of UTC). Côte d'Ivoire (UTC+0) is not shifted further, but the off-by-one applies everywhere.
**Confidence:** Confirmed.
**Suggested direction:** Compare `due_date < current_date` in the agency time zone.

### FBIL-17 | Low | Numbering | Counter rewind and server-local clock
**Evidence:** `internal/shared/numbering/service.go:72-80` — `StartingNumber > 0` → `SetSequenceValue` (`pgx_pool_repository.go:143-155`, `DO UPDATE SET next_value = EXCLUDED.next_value`) with no lower bound; `scheme.go:338` `now := time.Now()` (server TZ) for `{YYYY}/{MM}` and the reset scope.
**Impact:** Setting a starting number below the current counter makes every subsequent invoice in that scope fail on `uq_invoices_tenant_number` until the counter passes the old high-water mark (billing outage; other document types without a unique index get duplicate numbers). Year/month rollover follows the server's zone, not the agency's. Gated `financial:update`.
**Confidence:** Confirmed.
**Suggested direction:** Reject a starting number ≤ the highest issued number; use UTC/agency TZ explicitly.

### FBIL-18 | Low | Validation | Assorted validation gaps
**Evidence:** domain transitions include `viewed`/`disputed` (`domain/invoice.go:619-660`) that the DB `invoices_status_check` rejects (500 with constraint text); `CreateInvoiceRequest.Currency binding:"required,len=3"` — no ISO/tenant-currency check (`dto/invoice_dto.go:18`); `ClientEmail validate:"email"` without `omitempty` (empty email fails `validator.Struct`); `first_invoice_preview_handler.go` / `renewal_preview_handler.go` accept unbounded `term_months`, `deposit_months`, `prepaid_rent_months` (int64 overflow in `monthly_rent × lease_months`, preview only).
**Impact:** 500s instead of 400s; invoices in arbitrary 3-letter currencies; nonsense previews.
**Confidence:** Confirmed.
**Suggested direction:** Align the domain status set with the DB check, validate currency against the tenant/lease, bound month counts.

### FBIL-19 | Low | Money | Commission computation rounding/currency
**Evidence:** `domain/commission_rule.go:250-282` — doc says `min(fixed, round(fixed × recovered / rentDue))`, code does `int64(float64(...))` (truncation) for fixed, tiered and percentage; `Amount` currency (from request `moneyDTO`, `commission_rule_handler.go`) never compared with rent currency. Overlaps FLED-16/FPAY-19 (rounding in commission paths).
**Impact:** One-minor-unit under-recognition per posting; a fixed rule entered as EUR applied numerically to XOF rent.
**Confidence:** Confirmed.
**Suggested direction:** Integer math with a stated rounding mode; validate rule currency.

### FBIL-20 | Low | AuthZ | Ungated numbering reads; arrears currency mixing
**Evidence:** `numbering_routes.go` — `GET /numbering/:documentType`, `GET …/history`, `POST …/preview` have no permission middleware (personas blocked by allow-list). `arrears_reader.go:44, 116` sum outstanding across invoices and pick `MAX(currency)`.
**Impact:** Any staff role reads numbering templates/history (low sensitivity). A tenant with multi-currency leases gets meaningless arrears totals.
**Confidence:** Confirmed.
**Suggested direction:** Gate reads on `financial:read`; group arrears by currency.

### FBIL-21 | Info | AuthZ | Owner scope grant passes `financial:read`
**Evidence:** `internal/shared/authz/model.conf` matcher and `policy.go:55-78` (`splitSlug` drops `:own` into a non-deciding scope); legacy `CachedPermissions.HasPermission` (`unified_authorization.go:63-72`) ignores scope too. `property_owner` holds `financial:read:own`.
**Impact:** A property_owner token passes every `RequirePermission("financial","read")` gate (`GET /invoices`, `/invoices/:id`, `/renter-statements`, `trigger-generation`, …). Today the persona allow-list in `DataAccessMiddleware` stops owners before the gate on every billing group (verified: all billing route groups apply `DataAccessMiddleware`; the admin country preview uses `SystemAdminOnlyMiddleware`). Any route group that forgets `DataAccessMiddleware` would expose all tenant invoices to owners.
**Confidence:** Confirmed.
**Suggested direction:** Make scope deciding (deny unscoped resources for `:own` grants) so the gate is safe on its own.

### FBIL-22 | Info | Money | Penalties and pro-rata not implemented on the invoice-first side
**Evidence:** No code computes late penalties for invoices (`LineKindPenalty` only rendered/ordered: `invoice_service_render.go:83-96`, `invoice.sql:436-439`); `invoices.late_fee_percentage` is never written; late fees exist only on rental `rent_payments` (`rental/domain/rent_payment.go:327`). First invoice bills whole prepaid months (`first_invoice_generator.go:347-366`), recurring periods are calendar months (`CanonicalPeriodStart`) — no partial-month pro-rata. `feecalc.percentOf` truncates toward zero (`feecalc.go:118-127`).
**Impact:** No daily/monthly penalty accrual, compounding or cap logic to audit; agencies must add penalties as manual lines. A lease starting mid-month is billed a full month (likely intended for CI practice). Percent fees truncate (e.g. 2.5 % registration on 333 333 = 8 333.325 → 8 333).
**Confidence:** Confirmed.
**Suggested direction:** Document the intended policy; if penalties are required, implement them as idempotent `billing_role=penalty` invoices keyed by (invoice, period).

### FBIL-23 | Info | Positive | What is correct
**Evidence:** `recurring_invoice_generator.go:157-215` (probe + number + insert + synchronous charge + outbox on one `WithinTenantTx`, backed by `uq_invoice_lease_role_period`); `invoice_service_write.go:183-219` (number, invoice, items, outbox in one tx); `numbering/pgx_repository.go` `INSERT … ON CONFLICT DO UPDATE … RETURNING` inside the invoice tx (gap-free on rollback, serialised per tenant/scope); `uq_invoices_tenant_number`; `uq_numbering_schemes_active`; `feecalc` integer minor-unit math; rental planner uses canonical month starts and due-day overflow handling; renter `/me` statement and `/renters/me/invoices` endpoints resolve the renter from the JWT and compare `ClientID`.
**Impact:** The go-forward (invoice-first) rent cycle is idempotent under sweep retries, overlapping sweeps and force-runs; invoice numbers are per-tenant, unique and gap-free.
**Confidence:** Confirmed.
**Suggested direction:** Keep; migrate the legacy schedule path (FBIL-02/03) onto the same pattern.

## 4. AuthZ matrix

Legend: ✅ blocked · ❌ reachable · ⚠️ partial. "Persona AL" = `DataAccessMiddleware` persona allow-list (`internal/shared/authz/persona/routes.yaml`), applied to every group below except the admin country preview. Other-tenant: tenant always from JWT; repos run under `RunInTenantTx` RLS (+ explicit `tenant_id` checks in services).

| Route group | Route-level gate | Handler/service check | renter | owner | vendor | other-tenant |
|---|---|---|---|---|---|---|
| `POST /invoices` | `financial:create` (`financial_routes.go:108`) | tenant from ctx | ✅ AL | ✅ AL | ✅ AL | ✅ |
| `GET /invoices`, `/:id`, `/:id/preview`, `POST /preview`, `GET /stats` | `financial:read` (`:111-129`) | `GetInvoice` tenant compare + RLS | ✅ AL | ✅ AL (gate alone would pass, FBIL-21) | ✅ AL | ✅ |
| `PUT /invoices/:id/status`, `PATCH /invoices/:id` | `financial:update` (`:119, 123`) | tenant compare | ✅ | ✅ | ✅ | ✅ |
| `POST /invoices/process-overdue` | `system:admin` (`:132`) | — | ✅ | ✅ | ✅ | ✅ (platform admin blocked by DataAccess; reachable only by `*:*` enterprise owner/admin — feeds FBIL-07) |
| `POST /invoices/runs` | `financial:create` (`invoice_run_routes.go`) | none (FBIL-10) | ✅ | ✅ | ✅ | ✅ |
| `POST/GET /invoices/reconciliations` | `AgencyAdminOnlyMiddleware` | tenant from ctx | ✅ | ✅ | ✅ | ✅ |
| `POST /recurring-schedules`, `GET`, `/:id`, `PUT/PATCH /:id`, `/:id/preview`, `/stats` | `financial:create/read/update` (`:319-341`) | tenant compare + RLS | ✅ | ✅ | ✅ | ✅ |
| `POST /recurring-schedules/generate-and-schedule` | **none** (`:322`) | none | ✅ AL | ✅ AL | ✅ AL | ✅ — but ❌ any staff role (FBIL-01) |
| `POST /recurring-schedules/trigger-generation` | `financial:read` (`:344`) | none | ✅ | ✅ | ✅ | ✅ — ⚠️ read-only roles can write (FBIL-04) |
| `GET /settings/config/first-invoice` | `financial:read` OR `leases:create` | RLS lease read | ✅ | ✅ | ✅ | ✅ |
| `GET /settings/config/renewal` | `financial:read` | RLS | ✅ | ✅ | ✅ | ✅ |
| `GET /admin/config/countries/:code/first-invoice` | `SystemAdminOnlyMiddleware` | — | ✅ | ✅ | ✅ | n/a (country config) |
| `/numbering/:documentType` GET, `/history`, `POST /preview` | **none** | managed doc type allow-list | ✅ AL | ✅ AL | ✅ AL | ✅ — ⚠️ any staff (FBIL-20) |
| `PUT /numbering/:documentType`, `POST …/confirm` | `financial:update` | — | ✅ | ✅ | ✅ | ✅ |
| `/commission-rules` read | `leases:read` OR `commissions:read` | RLS | ✅ | ✅ | ✅ | ✅ |
| `/commission-rules` write | `leases:write` OR `commissions:write` | tenant scope → agency admin only | ✅ | ✅ | ✅ | ✅ — ⚠️ non-tenant scopes by leasing staff (FBIL-11) |
| `GET /arrears`, promises | `collections:view/manage` (`:763-771`) | explicit `tenant_id` + RLS | ✅ | ✅ | ✅ | ✅ |
| `GET /financial/reconciliation/invoice-ledger` | `financial:read` (`:672`) | RLS | ✅ | ✅ | ✅ | ✅ |
| `GET /renter-statements`, `/:id/document(/content)`, `PATCH /:id` | `financial:read/update` (`:861-865`) | `FindByID(id, tenant)` | ✅ AL | ✅ AL | ✅ AL | ✅ |
| `GET /renters/me/statements(/:id/document(/content))`, deprecated `/renter-statements/me/*` | none (persona-allowed) | renter resolved from JWT, `statement.ClientID == renterID` (`renter_statement_handler.go:550, 756`) | ✅ own only | ✅ AL | ✅ AL | ✅ |
| `GET /renters/me/invoices` (rental routes) | none (persona-allowed) | renter profile from JWT (`renter_handler_invoices.go:199-254`) | ✅ own only | ✅ AL | ✅ AL | ✅ |
| `GET /renters/:id/invoices` (rental routes) | none | reads `c.Param("renter_id")` on a `:id` route → always 400 (lead) | ✅ AL | ✅ AL | ✅ AL | ✅ |

## 5. Cross-module leads

- **rental**: `GET /renters/:id/invoices` (`rental_routes.go:309`) reads `c.Param("renter_id")` (`renter_handler_invoices.go:34`) → always 400; its role checks use names (`agency_admin`, `financial_manager`) that don't match catalog slugs (`finance_manager`, `agency_owner`, `accountant`).
- **documents**: invoice previews are served as `text/html` from the API origin (`invoice_handler.go` `PreviewInvoice`/`PreviewInvoiceDraft`) via the Handlebars renderer with user-controlled fields (client name, notes, item descriptions) — verify no triple-stash/`SafeString` in rent-notice templates (stored XSS on API origin).
- **auth/authz**: scope qualifiers (`:own`, `:assigned`) are non-deciding in both engines (FBIL-21) — systemic, affects every `RequirePermission` gate.
- **payments**: FPAY-04 + FBIL-13 share the root cause (no invoice row lock/version); fix together.
- **ledger**: cancel/void (FBIL-06) and mark-paid (FBIL-05) need ledger reversal/payment legs; owner commission recognition depends on allocations that these paths skip.
- **rental-ops**: late fees exist only on `rental.rent_payments`; invoice-first leases have none (FBIL-22) — check product expectation for CI arrears penalties.
- **shared/middleware**: `DataAccessMiddleware` role matchers use names (`"Financial Manager"`, `"Property Manager"`) — `finance_manager` (name "Finance Manager") is not matched, `property_manager` is; the path allow-lists there are inconsistent with the route map.

## 6. Doc vs code mismatches

1. `financial_routes.go:343` comment "Manual generation trigger: system_admin only" — gate is `financial:read` (FBIL-04); `:321` comment "system_admin, manager, agent" for generate-and-schedule — no gate (FBIL-01).
2. `recurring_sweeper.go:19-23` says the legacy `RecurringInvoiceGenerationService` is driven by robfig/cron — no scheduler drives it; it runs only on `trigger-generation`.
3. Migration `20261112150456_commission_rules.sql` header "No consumer reads it yet (Phase 1)" — `CommissionResolver` is wired into `InvoiceLedgerPoster` and `PaymentService`.
4. `domain/commission_rule.go:236-248` documents `round(...)`; code truncates (FBIL-19).
5. `dto/invoice_dto.go:32` `UnitPrice int64 // Price in cents` — amounts are ISO minor units (XOF has none).
6. `invoice_service_write.go` comments describe `publishStatusChangeEvent` as publishing; it is a no-op (FBIL-05).

## 7. Not verified statically

- Inbox `ProcessIdempotent` claim semantics (whether a concurrent second delivery blocks or proceeds) — decides FBIL-12 severity.
- Whether any tenant uses the CI fee pack with a non-XOF lease currency (FBIL-09 impact).
- Whether the background-context goroutine in FBIL-15 can resolve tenant-scoped repos at runtime.
- Whether operators call `trigger-generation` on a schedule (drives FBIL-02/03 duplicate frequency).
- Deployed role assignments (DB catalog vs YAML) — matrix uses `configs/reference/role_catalog.json`.
- Documents renderer escaping for the HTML previews (lead above).
