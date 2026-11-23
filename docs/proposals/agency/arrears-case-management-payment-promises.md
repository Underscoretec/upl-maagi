# Arrears Case Management — Payment Promises

> **Scope.** First slice of the **arrears case-management** phase (the drawer actions
> shown as *"Coming soon"* in the Arrears/Impayés view shipped in PR #1200). This slice
> adds **payment promises** — a renter's recorded commitment to pay an overdue amount by
> a date. **Disputes**, **communication history**, **assignees**, and **reminder
> campaigns** are later slices (out of scope here).

## Revision History

| Date | Rev | Notes |
|---|---|---|
| 2026-10-18 | 0.1 (draft) | Initial design — domain model, data model, lifecycle, API, authz, FE, events, rollout. For review before implementation. |
| 2026-10-19 | 0.2 | Decisions signed off: **P1** daily sweep only (defer payment-event path), **P2** new `collections:manage`, **P3** exact-zero kept threshold. Implementation started. |
| 2026-10-19 | 0.3 | Increments 1–5 shipped on `feat/arrears-payment-promises` (stacked on the RBAC branch). P3 refined during build: "kept" = amount paid since the promise ≥ promised amount (not whole-balance zero), so a partial commitment against a larger balance resolves correctly. Increment 6 (payment-event fast path + events) deferred. |

## Problem / Context

The Arrears view (`ArrearsView.vue`, `GET /api/v1/arrears`) is a prioritized, renter-grouped
recovery cockpit. Its case drawer offers recovery actions, but the commitment-tracking ones
(*Record a promise*, *Open a dispute*, *Send a reminder*) are inert "Coming soon" placeholders
because no backing data model exists.

The single highest-value piece — the user's stated driver for the whole phase ("track payment
commitments") — is the **payment promise**: a collections/legal agent speaks to a renter, the
renter commits to pay *X* by *date Y*, and the agency needs to (1) record that, (2) see at a
glance who has an open commitment, and (3) know when a promise is **kept** or **broken** so the
case can be escalated. Today this lives in spreadsheets or agents' heads.

## Goals

- Record a payment promise against an arrears case (renter), optionally scoped to a lease/invoice.
- Surface open promises in the Arrears view — in the case drawer and as a row indicator — so an
  agent sees who has committed and by when.
- Automatically resolve promises to **kept** / **broken** against the renter's actual outstanding
  balance, so the list stays truthful without manual bookkeeping.
- Fit the existing grain, conventions, and authz of the Arrears/Collections surface.

## Non-goals (later slices)

- Disputes (a renter contests an amount), communication/timeline history, case assignees, and
  automated reminder campaigns. This doc reserves hooks for them but builds none.
- A general CRM. Promises are strictly recovery commitments tied to arrears.

## Domain model

A **PaymentPromise** is a renter's commitment, taken by an agent, to pay an amount by a date.

- **Grain:** per **renter** (matches the Arrears case grain — a renter with several leases is one
  case), optionally narrowed to a `lease_id` and/or `invoice_id` for context.
- **Money:** `promised_amount` is a Money value object (minor units + currency), stored as JSONB —
  same representation as `financial.invoices.outstanding_amount` and `financial.receipts.amount`.
  Never a bare integer; never a ×100 conversion in code.
- **Snapshot:** `outstanding_at_creation` captures the renter's overdue balance when the promise
  was made, so the promise is interpretable later even as the balance moves.

### Lifecycle

```mermaid
stateDiagram-v2
    [*] --> pending: agent records promise
    pending --> kept: outstanding cleared on or before promised_date
    pending --> partially_kept: paid down but not cleared by promised_date
    pending --> broken: promised_date passed, still outstanding
    pending --> cancelled: agent voids (wrong entry, renegotiated)
    partially_kept --> kept: remainder cleared
    partially_kept --> broken: promised_date passed, still outstanding
    kept --> [*]
    broken --> [*]
    cancelled --> [*]
```

- **pending** — recorded, `promised_date` not yet passed.
- **kept** — the scoped outstanding (invoice if set, else lease, else the renter's overdue total)
  dropped to zero on or before `promised_date`.
- **partially_kept** — outstanding fell by ≥ a threshold but is not zero at `promised_date`
  (interim state; a reminder/escalation candidate).
- **broken** — `promised_date` passed with outstanding still above the kept threshold.
- **cancelled** — manually voided by an agent; terminal, excluded from metrics.

### How status transitions are driven (recommended)

A **daily River sweep** (`promise_evaluation` job — River is already the scheduler, per
`project_river_vs_custom_scheduler`) walks non-terminal promises and, comparing
`promised_amount`/scope against the renter's current outstanding, flips them to kept /
partially_kept / broken. This keeps the list truthful with **no new event wiring** and is the
MVP's only automation.

**Enhancement (phase 2 of promises, deferred):** also react to `payment.completed` to mark a
promise kept the moment the renter pays, rather than waiting for the nightly sweep. The sweep
remains the backstop. Listed as out-of-scope for the first slice to keep it shippable.

> **Decision P1 — status automation for the MVP.** Recommend: **daily sweep only** (manual
> *mark kept* / *cancel* also available to agents); defer the payment-event fast path. Alternative:
> wire the payment-event path now (more moving parts, needs a new JetStream binding).

## Data model

New table `financial.payment_promises` (conventions mirror `financial.receipts`):

| Column | Type | Notes |
|---|---|---|
| `id` | UUID PK | `uuid_generate_v4()` |
| `tenant_id` | UUID NOT NULL | RLS key |
| `renter_id` | UUID NOT NULL | `rental.renters.id` — the case grain |
| `lease_id` | UUID NULL | optional scope |
| `invoice_id` | UUID NULL | optional scope (a specific overdue invoice) |
| `promised_amount` | JSONB NOT NULL | Money {amount, currency} |
| `promised_date` | DATE NOT NULL | when the renter will pay |
| `status` | VARCHAR(20) NOT NULL DEFAULT 'pending' | pending / partially_kept / kept / broken / cancelled (CHECK) |
| `outstanding_at_creation` | JSONB NULL | Money snapshot of overdue balance at creation |
| `channel` | VARCHAR(20) NOT NULL DEFAULT '' | phone / email / in_person / sms / other (how the promise was taken) |
| `notes` | TEXT NOT NULL DEFAULT '' | free text |
| `resolved_at` | TIMESTAMPTZ NULL | set when it reaches kept/broken/cancelled |
| `created_at` / `updated_at` | TIMESTAMPTZ DEFAULT NOW() | |
| `created_by` / `updated_by` | UUID NOT NULL | the agent |

**Indexes:** `(tenant_id)`, `(tenant_id, renter_id)`, `(tenant_id, status)`,
`(tenant_id, promised_date)` (the sweep's scan). **RLS:** `ENABLE` + `FORCE` +
`CREATE POLICY tenant_isolation ... USING (tenant_id = app.current_tenant())`. **Grants:** the
Arrears/Collections readers use the RLS-fenced **pilot pool**, so the migration must
`GRANT SELECT, INSERT, UPDATE ON financial.payment_promises TO app_user`
(per `feedback_pilot_pool_grants_target_app_user` — app_user, not maagi_app). Migration must be
`migration_role`-runnable (`feedback_post_phase1_migrations_must_be_migration_role_runnable`).

## API

Promises are a sub-resource of the Arrears/Collections surface. Snake_case bodies; no action verbs
in URLs — status changes use **PATCH-with-action** (`feedback_api_no_action_verbs`); standard
success/error envelopes (`presentation.SendSuccessResponse`/`SendErrorResponse`).

| Method | Path | Gate | Purpose |
|---|---|---|---|
| `GET` | `/api/v1/arrears/promises?renter_id=&status=&page=&page_size=` | `collections:view` | List promises (filter by renter/status); pagination follows the Arrears pattern |
| `POST` | `/api/v1/arrears/promises` | `collections:manage` | Create (`renter_id`, `lease_id?`, `invoice_id?`, `promised_amount`, `promised_date`, `channel`, `notes`) |
| `GET` | `/api/v1/arrears/promises/{id}` | `collections:view` | Detail |
| `PATCH` | `/api/v1/arrears/promises/{id}` | `collections:manage` | Edit fields, or `{"action":"mark_kept"\|"cancel"}` to force a terminal state |

The Arrears list response (`GET /api/v1/arrears`) gains an optional per-case
`active_promise` summary (amount, promised_date, status) so the table can show the indicator
without an N+1 fetch — one extra LEFT JOIN LATERAL on the newest non-terminal promise.

## Authorization

- **Read** → `collections:view` — already held by the right roles after the RBAC increments:
  `collections_agent`, `legal_manager`, `property_manager`, finance leadership, admins.
- **Write** → **new `collections:manage`** permission. Recommend granting it to `collections_agent`,
  `legal_manager`, `finance_manager`, `accountant`, `agency_manager`, `agency_admin`, `agency_owner`
  (not `property_manager` — view-only per the matrix). Added to the enterprise YAML + a grant
  migration for existing tenants (same pattern as the RBAC increments).

> **Decision P2 — write permission.** Recommend a dedicated **`collections:manage`** (clear intent,
> clean matrix row). Alternative: reuse the existing **`reconciliation:manage`** (already held by
> `collections_agent`/finance) to avoid a new slug — but it muddies "reconciliation" with
> "collections case work."

## Frontend (ArrearsView)

- **Drawer:** replace the inert *Record a promise* button with a real form (amount defaulted to the
  case's outstanding, date picker, channel select, notes). Below it, list the renter's promises with
  a status badge and *Mark kept* / *Cancel* actions (shown only with `collections:manage`, via
  `PermissionGuard`). Use the existing drawer color tokens (the consistency fix from PR #1200), the
  shared `formatMoney`/`fromMinorUnits` and `utils/date` helpers.
- **Case row:** a compact indicator (e.g. a handshake glyph + promised date, colored by status) when
  an active promise exists, so agents triage by commitment at a glance.
- **i18n:** EN + FR in `locales/enhanced/{en,fr}/arrears.json` (promise form, statuses, channels);
  French tenant default stays French. Backend returns status/channel **codes**, FE localizes
  (`feedback_backend_error_codes_not_i18n`).

## Events (optional in MVP)

`PaymentPromiseRecorded` / `…Kept` / `…Broken` / `…Cancelled` domain events, each bound to a
JetStream stream subject (`feedback_new_event_type_needs_stream_subject_binding`) for later
notifications/audit. **MVP may defer all of these** (the daily sweep + synchronous writes need no
events); revisit when the reminder-campaign slice lands. Recording nothing in the first slice is
acceptable and keeps scope tight.

## Verification & rollout

- **Unit:** promise lifecycle transitions (kept/partial/broken thresholds), money handling.
- **Integration** (`internal/modules/financial/integration_tests/`, existing framework): create →
  list by renter → sweep flips pending→broken/kept against seeded invoices/payments; RLS isolation.
- **Live smoke** on the populated dev DB (`feedback_smoke_on_populated_db_not_testcontainer`) as a
  real-tenant collections user (`feedback_test_with_real_tenant_user`): record a promise on a KCRA
  arrears case, see it in the drawer + row, run the sweep, confirm resolution.
- **Lanes:** `make test-unit` + targeted `make test-integration` green before push; pre-push hook
  compiles both lanes. No push until "push it."
- **Branch:** fresh off main (e.g. `feat/arrears-payment-promises`).

## Delivery increments

1. ✅ **DONE** — migration `financial.payment_promises` (RLS + app_user default-priv grants) + domain `PaymentPromise` (lifecycle) + pgx pilot-pool repository.
2. ✅ **DONE** — `collections:manage` permission + grants (migration `20261019071133` + enterprise YAML); accountant `collections:view` backfill.
3. ✅ **DONE** — `PaymentPromiseService` + handler + routes `/api/v1/arrears/promises` (read `collections:view`, write `collections:manage`); `active_promise` LEFT JOIN LATERAL on `GET /arrears`. Live-smoked on KCRA (create/list/edit/cancel + permission gate).
4. ✅ **DONE** — daily River sweep (`PaymentPromiseEvaluator`) on the always-on financial sweep runtime; SECDEF `financial.list_tenants_with_open_promises`. Refined kept rule to "paid ≥ promised". Live-verified a past-due promise → broken.
5. ✅ **DONE** — FE: drawer record form + promise list + mark-kept/cancel (gated `collections:manage`) + per-row promise indicator + EN/FR strings.
6. ⏳ **DEFERRED** — payment-event fast path (`payment.completed` → mark kept immediately) + `PaymentPromise*` domain events for notifications/audit. The daily sweep is the backstop; revisit with the reminder-campaign slice.

### Follow-ups / notes
- A formal repository integration test (create → sweep flips kept/broken against seeded invoices) is a nice-to-have; the behaviour is covered by domain + evaluator unit tests and extensive live KCRA smoke.
- `accountant` and several template roles are under-provisioned in existing tenants (a broader re-provisioning gap, tracked with the RBAC backlog) — grants no-op where a role is absent.

## Decisions — RESOLVED 2026-10-19

- **P1 — status automation: daily sweep only.** The River `promise_evaluation` sweep resolves
  kept/partially_kept/broken; agents also get manual *mark kept* / *cancel*. The payment-event fast
  path and domain events are deferred to a later slice (increment 6).
- **P2 — write permission: new `collections:manage`.** Dedicated slug, granted to `collections_agent`,
  `legal_manager`, `finance_manager`, `accountant`, `agency_manager`, `agency_admin`, `agency_owner`
  (not `property_manager`). YAML + grant migration, same pattern as the RBAC increments.
- **P3 — "kept" threshold: exact-zero.** A promise is kept only when the scoped outstanding
  (invoice → else lease → else renter overdue total) reaches zero; `partially_kept` covers any
  non-zero reduction by `promised_date`.
