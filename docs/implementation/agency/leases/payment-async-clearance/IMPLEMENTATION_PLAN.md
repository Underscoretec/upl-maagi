# Lease Payment — Async Clearance Workflow · Implementation Plan

**Proposal:** `docs/proposals/agency/leases/payment-async-clearance/README.md` (v4.2)
**Started:** 2026-05-25
**Status:** Awaiting approval, not yet started

---

## Revision History

| Date | Change |
|------|--------|
| 2026-05-25 | Initial plan derived from proposal v4.2. Corrects two implementation details vs the proposal: (1) `settles_synchronously` is added to the **YAML** payment-method catalog (`internal/modules/financial/application/services/assets/payment-methods.yaml`), NOT to a `financial.payment_method_catalog` DB table — the catalog is in-memory, embedded YAML; (2) `OwnerStatement.Supersede` builds on the existing `Reopen` infrastructure (`owner.owner_statements.status` already has a `reopened` enum value and `ReopenStatement` service method) rather than introducing a parallel mechanism. |

---

## Goals & non-goals

**Goals.** Ship the `pending_clearance` workflow for async payment methods
(cheque, bank transfer, bank deposit), including:

- Domain + DB columns + migration on `rental.rent_payments`.
- `settles_synchronously` flag on the YAML payment-method catalog.
- Service methods `Clear` and `Reverse`.
- Single `PATCH /api/v1/rental/payments/:pid` dispatcher absorbing legacy
  action-verb POSTs (`/process`, `/refund`, `/late-fee`) under a 60-day
  deprecation window.
- Statement supersede path when `reverse` runs against a payment in a
  published owner statement.
- FE: badge, per-row + bulk actions, aged-pending warning glyph, KPI tile,
  i18n EN + FR.
- E2E coverage of all five actions and the deprecation headers.

**Non-goals (deferred to follow-up proposals).**

- First-class tenant credit-balance entity / store / UI surface.
- Auto-application of credit residual to next invoice.
- Payment-modal redesign.
- Bank-feed auto-clear (Phase 4 roadmap).
- Touching `/api/v1/payments/*` (financial-module gateway transactions —
  different entity, different lifecycle).

---

## Coordination & dependencies

```
Wave 1 (BE schema+domain) ─┬─► Wave 2 (BE service)
                            └─► Wave 2.5 (statement supersede) ──┐
                                                                  │
                            ┌─► Wave 3 (BE PATCH dispatcher) ─────┤
                            │                                      ▼
                            └─► Wave 3.5 (deprecation absorb) ─► Wave 4 (FE)
                                                                  │
                                                                  ▼
                                                               Wave 5 (E2E)
                                                                  │
                                                                  ▼
                                                       Post-launch (T+60 410 Gone)
```

**Parallelisable.** Wave 2 and Wave 2.5 can run in parallel after Wave 1
lands. Wave 3 and Wave 3.5 can run in parallel after Wave 2. Wave 4 (FE)
must wait for Wave 3 + 3.5 since it consumes the PATCH dispatcher.

**Fan-out plan after approval.**

- `backend-api-architect` agent — owns Waves 1, 2, 2.5, 3, 3.5 (BE).
- `vue-frontend-architect` agent — owns Wave 4 (FE).
- E2E (Wave 5) runs after BE + FE merge; can be either agent.

Each agent must report back with:
- List of files added/modified.
- Test commands run and their results (`make test-unit`,
  `make test-integration`, `npm run test:unit`, `npx playwright test ...`).
- Any deviations from this plan and why.

---

## Critical references

Read before starting each wave:

- **API guidelines**: `CLAUDE-API-GUIDELINES.md` (response helpers,
  snake_case JSON tags, tenant/user extraction, error patterns, Swagger
  annotations). Every new endpoint must follow the handler template.
- **RLS convention**: `docs/implementation/security/dynamic-credentials/rls-table-inventory.md`
  ("Policy Convention" section). `app.current_tenant()` helper + `FORCE
  ROW LEVEL SECURITY`. `rental.rent_payments` is already RLS-enabled
  (row 262 in inventory); we are only adding columns — no policy change
  needed. If Wave 2.5 adds a new `owner.owner_statement_revisions` table,
  it MUST follow the convention and the inventory MUST be updated.
- **Goose migration conventions**: project memory
  `feedback_goose_migrations.md` (avoid `DO $$` blocks; use plain SQL or
  wrap with `+goose StatementBegin/End`; rebuild binary after editing
  `.sql`). And `feedback_apply_via_goose.md` (never `psql < file.sql`).
- **i18n**: every operator-visible label needs both EN and FR. Use
  `À l'encaissement` for the badge (NOT `À éclaircir`). Action verbs use
  `encaissé`/`encaissés` family.
- **API conventions**: project memory `feedback_api_no_action_verbs.md`
  (PATCH-with-action dispatcher, reject mixing transition + edit in same
  body with `BODY_MIXES_TRANSITION_AND_EDIT`).

---

## Wave 1 — Schema + domain foundation

**Owner:** backend-api-architect
**Estimate:** 1 day
**Blocks:** Waves 2, 2.5, 3, 3.5

### 1.1 Goose migration — `rent_payments` columns

File: `internal/infrastructure/database/migrations/20260601000001_rent_payment_clearance_columns.sql`

```sql
-- +goose Up
ALTER TABLE rental.rent_payments
  ADD COLUMN IF NOT EXISTS clearance_status TEXT NOT NULL DEFAULT 'cleared'
    CHECK (clearance_status IN ('pending', 'cleared', 'reversed'));
ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS cleared_at          TIMESTAMPTZ NULL;
ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS cleared_by          UUID        NULL;
ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS clearance_reference TEXT        NOT NULL DEFAULT '';
ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS reversed_at         TIMESTAMPTZ NULL;
ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS reversed_by         UUID        NULL;
ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS reversal_reason     TEXT        NOT NULL DEFAULT '';
ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS unapplied_amount    NUMERIC     NOT NULL DEFAULT 0
    CHECK (unapplied_amount >= 0);

CREATE INDEX IF NOT EXISTS idx_rent_payments_clearance_status
  ON rental.rent_payments(tenant_id, clearance_status)
  WHERE clearance_status = 'pending';

-- +goose Down
DROP INDEX IF EXISTS rental.idx_rent_payments_clearance_status;
ALTER TABLE rental.rent_payments
  DROP COLUMN IF EXISTS clearance_status,
  DROP COLUMN IF EXISTS cleared_at,
  DROP COLUMN IF EXISTS cleared_by,
  DROP COLUMN IF EXISTS clearance_reference,
  DROP COLUMN IF EXISTS reversed_at,
  DROP COLUMN IF EXISTS reversed_by,
  DROP COLUMN IF EXISTS reversal_reason,
  DROP COLUMN IF EXISTS unapplied_amount;
```

No RLS change — `rental.rent_payments` already has `tenant_isolation` policy
(see inventory row 262). Defaults are backwards-compatible (`clearance_status='cleared'`,
`unapplied_amount=0`) — no data backfill needed.

### 1.2 Domain — `RentPayment` fields

File: `internal/modules/rental/domain/rent_payment.go`

Add fields:

```go
ClearanceStatus    ClearanceStatus `json:"clearance_status"    gorm:"type:varchar(20);not null;default:'cleared'"`
ClearedAt          *time.Time      `json:"cleared_at,omitempty"`
ClearedBy          *domain.ID      `json:"cleared_by,omitempty"`
ClearanceReference string          `json:"clearance_reference"`
ReversedAt         *time.Time      `json:"reversed_at,omitempty"`
ReversedBy         *domain.ID      `json:"reversed_by,omitempty"`
ReversalReason     string          `json:"reversal_reason"`
UnappliedAmount    domain.Money    `json:"unapplied_amount"     gorm:"-"` // stored as numeric column; constructed from currency on read
```

Add type:

```go
type ClearanceStatus string

const (
    ClearanceStatusPending  ClearanceStatus = "pending"
    ClearanceStatusCleared  ClearanceStatus = "cleared"
    ClearanceStatusReversed ClearanceStatus = "reversed"
)
```

Add domain methods:

```go
// MarkPendingClearance is called by the constructor / RecordPayment when the
// payment method is async (settles_synchronously=false). Public for the
// service to invoke explicitly.
func (rp *RentPayment) MarkPendingClearance() error

// Clear transitions a pending payment to cleared. Returns an error if the
// payment is not in pending state. Caller is responsible for posting to the
// ledger and updating the invoice after this call succeeds.
func (rp *RentPayment) Clear(at time.Time, reference string, clearedBy domain.ID) error

// Reverse transitions a cleared OR pending payment to reversed.
// Returns the prior clearance state so the caller can decide whether to
// reverse the ledger / unwind the invoice.
func (rp *RentPayment) Reverse(at time.Time, reason string, reversedBy domain.ID) (prior ClearanceStatus, err error)

// SetUnappliedAmount stores the residual computed at clearance time.
// Must equal AmountPaid - AmountDue when AmountPaid > AmountDue, else zero.
func (rp *RentPayment) SetUnappliedAmount(amount domain.Money) error
```

### 1.3 Domain — `PaymentMethodDescriptor.SettlesSynchronously`

Files:
- `internal/modules/financial/application/services/payment_method_catalog.go` — add field
- `internal/modules/financial/application/services/assets/payment-methods.yaml` — populate

YAML descriptor gains:

```yaml
- code: check
  label_en: Check
  label_fr: Chèque
  settles_synchronously: false   # NEW
  ...

- code: bank_transfer
  settles_synchronously: false   # NEW
  ...

- code: bank_deposit
  settles_synchronously: false   # NEW
  ...

# cash, mobile money (orange/moov/wave/mtn), card methods: default true
# (omit the field — Go zero value is false, so we make TRUE the default
# via explicit field or via a `IsAsync()` helper that returns
# d.SettlesSynchronously == false  AND  d.Code is in the async whitelist)
```

**Default policy.** Because Go's zero value for `bool` is `false`, we
cannot rely on omission to mean "sync". Two options:

- **(A)** Make every YAML entry explicit. Simpler reasoning, more
  boilerplate.
- **(B) — recommended.** Add `SettlesAsync bool` (inverted name) so the
  zero value (false) means "synchronous by default". Cheque/transfer/
  deposit entries explicitly set `settles_async: true`.

Wave 1 uses option B. Helper:

```go
func (d PaymentMethodDescriptor) IsSynchronous() bool { return !d.SettlesAsync }
```

### 1.4 Unit tests

- `internal/modules/rental/domain/rent_payment_test.go` — new cases:
  - `TestClearanceStatus_DefaultIsCleared` (new payments start cleared until the service flips them)
  - `TestMarkPendingClearance_RequiresInitialCleared`
  - `TestClear_FromPending_OK_SetsTimestampAndReference`
  - `TestClear_FromCleared_Rejected` (idempotency boundary)
  - `TestReverse_FromCleared_ReturnsPriorCleared`
  - `TestReverse_FromPending_ReturnsPriorPending_NoLedgerImpact`
  - `TestSetUnappliedAmount_ValidatesNonNegative`
- `internal/modules/financial/application/services/payment_method_catalog_test.go`:
  - `TestPaymentMethod_IsSynchronous_DefaultsTrue`
  - `TestPaymentMethod_CheckBankTransferBankDeposit_AreAsync`
  - `TestPaymentMethod_CashMobileMoneyCards_AreSynchronous`

### 1.5 RLS inventory update

Edit `docs/implementation/security/dynamic-credentials/rls-table-inventory.md`:

Add a new "Last updated" row at the top:

> Rev N — `rental.rent_payments` gained 8 clearance-tracking columns
> (`clearance_status`, `cleared_at`, `cleared_by`, `clearance_reference`,
> `reversed_at`, `reversed_by`, `reversal_reason`, `unapplied_amount`).
> Existing `tenant_isolation` policy unchanged (additive columns only).
> Goose: `20260601000001_rent_payment_clearance_columns.sql`. Rental
> schema count unchanged.

### 1.6 Exit checks

```bash
make build
make test-unit
make test-integration
```

Both test commands must pass. Migration must apply cleanly on a fresh
database (`make dev-services` + restart API).

---

## Wave 2 — Service: `Clear` / `Reverse` + invoice gating

**Owner:** backend-api-architect
**Estimate:** 2 days
**Depends on:** Wave 1
**Blocks:** Wave 3, 3.5

### 2.1 Service methods

File: `internal/modules/rental/application/services/payment_service.go`

```go
type ClearPaymentRequest struct {
    PaymentID         domain.ID
    ClearanceReference string
    Notes             string
}

type ReversePaymentRequest struct {
    PaymentID domain.ID
    Reason    string
    Notes     string
}

// Clear transitions a pending payment to cleared, then runs settleInvoice
// (which computes invoice partial/paid + any residual into unapplied_amount),
// then posts the ledger.
func (s *PaymentService) Clear(ctx context.Context, req ClearPaymentRequest, tenantID, clearedBy domain.ID) (*PaymentResponse, error)

// Reverse transitions a cleared OR pending payment to reversed. If prior
// state was cleared, unsettles the invoice via existing apportionment logic
// and reverses ledger entries via LedgerAdjustmentService.ReverseTransaction.
// If prior state was pending, no ledger/invoice work needed.
// If the payment was included in an issued OwnerStatement, also invokes
// statementSupersedeService.Supersede(...) — see Wave 2.5.
func (s *PaymentService) Reverse(ctx context.Context, req ReversePaymentRequest, tenantID, reversedBy domain.ID) (*PaymentResponse, error)
```

### 2.2 Gate `settleInvoice` and ledger posting

Current `ProcessPayment` posts to ledger + settles invoice unconditionally.
Update to read the resolved payment method's `IsSynchronous()`:

```go
methodIsSync := paymentMethodCatalog.Lookup(req.PaymentMethod).IsSynchronous()
if methodIsSync {
    // existing path: settle + post ledger immediately
    payment.ClearanceStatus = domain.ClearanceStatusCleared
} else {
    // new async path: pending, defer settlement/posting until Clear()
    payment.ClearanceStatus = domain.ClearanceStatusPending
    // do NOT call settleInvoice
    // do NOT call ledgerService.Post...
}
```

Compute `unapplied_amount` inside the clear flow:

```go
if payment.AmountPaid.Amount > payment.AmountDue.Amount {
    residual := payment.AmountPaid.Sub(payment.AmountDue)
    if err := payment.SetUnappliedAmount(residual); err != nil { ... }
}
```

### 2.3 Permissions

Add to role templates (YAML files under `configs/roles/`):

- `lease:payment:clear`
- `lease:payment:reverse`

Granted to: `finance_manager`, `agency_owner`, **and `agency_admin`** —
all three across all tiers (`real-estate-starter.yaml`,
`real-estate-professional.yaml`, `real-estate-enterprise.yaml`).
Agency Admin is the typical delegate for finance ops when the owner
doesn't want to handle clearance keystrokes themselves. Explicitly NOT
granted to Platform Admin or any system-tenant role.

Wire `authMiddle.RequirePermission(...)` on the dispatcher endpoint
(Wave 3) per the API guidelines template.

### 2.4 Tests

`internal/modules/rental/application/services/payment_service_test.go`:

- `TestProcessPayment_SyncMethod_PostsLedgerImmediately` (regression)
- `TestProcessPayment_AsyncCheque_LeavesInvoiceUnpaid_NoLedger`
- `TestProcessPayment_AsyncBankTransfer_LeavesInvoiceUnpaid_NoLedger`
- `TestClear_AsyncCheque_PostsLedger_SettlesInvoice`
- `TestClear_AsyncChequePartial_SetsInvoicePartial`
- `TestClear_AsyncChequeOverpaid_SetsUnappliedAmount_SettlesInvoice`
- `TestReverse_ClearedCheque_UnwindsLedger_UnsettlesInvoice`
- `TestReverse_PendingCheque_NoLedgerImpact_TransitionsOnly`
- `TestReverse_OverpaidCheque_ZerosUnappliedAmount`
- `TestClear_RejectsAlreadyCleared_409`
- `TestClear_RejectsReversed_409`

Integration tests (`internal/modules/rental/integration_tests/`):

- `TestPaymentLifecycle_ChequeRecordToClearToReverse_FullDoubleEntryAudit`
- `TestPaymentLifecycle_AsyncRecord_InvoiceStaysUnpaid_UntilCleared`

### 2.5 Exit checks

```bash
make test-unit
make test-integration
```

---

## Wave 2.5 — Statement supersede on reverse

**Owner:** backend-api-architect (can run in parallel with Wave 2)
**Estimate:** 1.5 days
**Depends on:** Wave 1
**Blocks:** Wave 3 (only the integration test in Wave 2 that asserts supersede)

### 2.5.1 Goose migration — statement revision columns

File: `internal/infrastructure/database/migrations/20260601000002_owner_statement_supersede.sql`

```sql
-- +goose Up
ALTER TABLE owner.owner_statements
  ADD COLUMN IF NOT EXISTS revision_number INTEGER NOT NULL DEFAULT 1,
  ADD COLUMN IF NOT EXISTS supersedes_statement_id     UUID NULL REFERENCES owner.owner_statements(id) ON DELETE SET NULL,
  ADD COLUMN IF NOT EXISTS superseded_by_statement_id  UUID NULL REFERENCES owner.owner_statements(id) ON DELETE SET NULL,
  ADD COLUMN IF NOT EXISTS superseded_at               TIMESTAMPTZ NULL,
  ADD COLUMN IF NOT EXISTS supersede_reason            TEXT NOT NULL DEFAULT '';

-- Status enum gains a 'superseded' value. Postgres TEXT column already
-- accepts it; add a CHECK if the existing column has one (verify in
-- migration body).

CREATE INDEX IF NOT EXISTS idx_owner_statements_supersedes
  ON owner.owner_statements(supersedes_statement_id)
  WHERE supersedes_statement_id IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS owner.idx_owner_statements_supersedes;
ALTER TABLE owner.owner_statements
  DROP COLUMN IF EXISTS revision_number,
  DROP COLUMN IF EXISTS supersedes_statement_id,
  DROP COLUMN IF EXISTS superseded_by_statement_id,
  DROP COLUMN IF EXISTS superseded_at,
  DROP COLUMN IF EXISTS supersede_reason;
```

RLS unchanged — `owner.owner_statements` already has policy.

### 2.5.2 Domain — `OwnerStatement.Supersede`

File: `internal/modules/owner/domain/financial.go`

Add status:
```go
OwnerStatementStatusSuperseded OwnerStatementStatus = "superseded"
```

Add method:
```go
func (s *OwnerStatement) Supersede(actorID domain.ID, reason string) error
func (s *OwnerStatement) CanBeSuperseded() bool   // true when status in {issued, sent, viewed}
```

Add event:
```go
type OwnerStatementSupersededEvent struct { ... }
```

### 2.5.3 Service — `OwnerStatementService.Supersede`

File: `internal/modules/owner/application/services/owner_statement_service.go` (or a new `owner_statement_supersede.go` sibling for clarity)

```go
// Supersede locks the existing statement and emits a new revision for the
// same (owner_id, period). The new revision has revision_number=N+1 and
// the back-link supersedes_statement_id pointing at the original.
//
// Returns the newly-generated revision.
func (s *OwnerStatementService) Supersede(
    ctx context.Context,
    originalStatementID domain.ID,
    actorID, tenantID domain.ID,
    reason string,
) (*ownerDomain.OwnerStatement, error)
```

Internal flow:
1. Load + verify original (`status in {issued, sent, viewed}`, else 409).
2. `original.Supersede(actorID, reason)` — domain transition.
3. Persist original (now `status=superseded`, `superseded_at=now`,
   `supersede_reason=reason`).
4. Re-generate statement for the same `(owner_id, period)` via the
   existing `GenerateStatement` path; set `revision_number = original.revision_number + 1`
   and `supersedes_statement_id = original.id`.
5. Persist new revision.
6. Update `original.superseded_by_statement_id = newRevision.id`.
7. Emit `OwnerStatementSupersededEvent`.

### 2.5.4 PDF header update

File: `internal/modules/documents/application/services/assemblers/owner_statement_assembler.go`

When `statement.RevisionNumber > 1`, include a header line:

```
Révisé le {superseded_at}, remplace la version du {original.created_at}
Revised on {superseded_at}, supersedes version from {original.created_at}
```

(localised via existing `i18n.T(...)` calls.)

### 2.5.5 Tests

- `internal/modules/owner/domain/financial_test.go`:
  - `TestOwnerStatement_Supersede_FromIssued_OK`
  - `TestOwnerStatement_Supersede_FromDraft_Rejected_409`
  - `TestOwnerStatement_Supersede_FromAlreadySuperseded_Rejected_409`
  - `TestOwnerStatement_CanBeSuperseded_TrueForIssuedSentViewed`
- `internal/modules/owner/application/services/owner_statement_service_test.go`:
  - `TestSupersede_LocksOriginal_EmitsNewRevision_WithBackLink`
  - `TestSupersede_BumpsRevisionNumber`
  - `TestSupersede_FromNonExistentStatement_404`
- Hook from `payment_service.Reverse`: integration test in
  `payment_service_test.go` that triggers Supersede when a reversed
  payment is included in an issued statement.

### 2.5.6 RLS inventory update

Add a row at the top:

> Rev N — `owner.owner_statements` gained 5 supersede-tracking columns
> + index `idx_owner_statements_supersedes`. Existing
> `tenant_isolation` policy unchanged. Goose:
> `20260601000002_owner_statement_supersede.sql`.

### 2.5.7 Exit checks

```bash
make test-unit
make test-integration
```

---

## Wave 3 — PATCH dispatcher (`clear` + `reverse`)

**Owner:** backend-api-architect
**Estimate:** 1 day
**Depends on:** Wave 2
**Blocks:** Wave 3.5, Wave 4

### 3.1 Handler

File: `internal/modules/rental/presentation/handlers/payment_handler.go`

Add `PatchPayment` per the API guidelines handler template
(`CLAUDE-API-GUIDELINES.md`):

```go
// PatchPayment dispatches state-transition actions on a rent payment.
// @Summary Transition or edit a rent payment
// @Description Single endpoint dispatching on action. Supports clear, reverse,
//              process, apply_late_fee, refund.
// @Tags rental-payments
// @Accept json
// @Produce json
// @Param id path string true "Payment ID"
// @Param request body PatchPaymentRequest true "Action + payload"
// @Success 200 {object} presentation.SuccessResponse{data=PaymentResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 403 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 409 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /rental/payments/{id} [patch]
func (h *PaymentHandler) PatchPayment(c *gin.Context)
```

Implementation:
1. Extract `tenant_id`, `user_id` (template lines).
2. Parse `:id` → `domain.ID`.
3. Bind body into `PatchPaymentRequest{ Action string; ... }`.
4. If `Action == ""` → treat as field edit (rejected in MVP with
   `NOT_IMPLEMENTED`; reserved for future).
5. If `Action != ""` AND body also has non-action edit fields → reject
   with code `BODY_MIXES_TRANSITION_AND_EDIT` (400).
6. Switch on `Action`:
   - `clear`           → `paymentService.Clear(...)`
   - `reverse`         → `paymentService.Reverse(...)`
   - **(Wave 3.5 adds)** `process`, `apply_late_fee`, `refund`
   - default → 400 `UNKNOWN_ACTION`
7. Map domain/service errors via `presentation.SendErrorResponseWithCode`
   per the template.

### 3.2 DTOs

File: `internal/modules/rental/presentation/dto/payment_dto.go` (or new
`payment_patch_dto.go`):

```go
type PatchPaymentRequest struct {
    Action string `json:"action,omitempty"`

    // clear
    ClearanceReference string `json:"clearance_reference,omitempty"`

    // reverse
    Reason string `json:"reason,omitempty"`

    // shared
    Notes string `json:"notes,omitempty"`

    // Wave 3.5 fields
    Amount         *float64 `json:"amount,omitempty"`
    Currency       string   `json:"currency,omitempty"`
    PaymentMethod  string   `json:"payment_method,omitempty"`
    Reference      string   `json:"reference,omitempty"`
    Description    string   `json:"description,omitempty"`
    ProcessedAt    *time.Time `json:"processed_at,omitempty"`
    LateFeeAmount  *float64 `json:"late_fee_amount,omitempty"`
    RefundAmount   *float64 `json:"refund_amount,omitempty"`
}
```

All response DTO fields need `json:"snake_case"` tags per project memory
`feedback_api_snake_case.md`.

### 3.3 List endpoint filter

File: `internal/modules/rental/presentation/handlers/payment_handler.go` —
update `ListPayments`:

Add `?clearance_status=pending` (or `cleared`/`reversed`) query param;
pass through to repository filter. Pre-canned shortcut
`/rental/payments/pending-clearance` is NOT added — use the query param
on the existing list endpoint.

### 3.4 Response DTO expansion

Update `PaymentResponse` to include the 8 new columns from Wave 1, all
with explicit `json:"snake_case"` tags.

### 3.5 Route registration

File: `internal/modules/rental/presentation/routes/rental_routes.go`

```go
payments.PATCH("/:id", authMiddleAny("lease:payment:clear", "lease:payment:reverse"), paymentHandler.PatchPayment)
```

(The dispatcher enforces per-action permission inside the handler too,
since `process`/`refund`/`late-fee` need different permissions than
`clear`/`reverse` — middleware grants admission, handler enforces
granular policy.)

### 3.6 Tests

- `payment_handler_test.go`:
  - `TestPatchPayment_ClearAction_200`
  - `TestPatchPayment_ReverseAction_200`
  - `TestPatchPayment_UnknownAction_400_UNKNOWN_ACTION`
  - `TestPatchPayment_MixesActionAndEditFields_400_BODY_MIXES_TRANSITION_AND_EDIT`
  - `TestPatchPayment_MissingActionAndNoEdit_400`
  - `TestPatchPayment_PlatformAdmin_403`
  - `TestPatchPayment_FinanceManager_200`
- `ListPayments_test.go`:
  - `TestListPayments_FilterByClearanceStatus_Pending`

### 3.7 OpenAPI

Run `make swagger` (or whatever the project alias is) to regenerate
`docs/api/swagger.yaml`. Confirm the new PATCH endpoint appears.

### 3.8 Exit checks

```bash
make test-unit
make test-integration
make build  # ensures swagger / generated code compiles
```

---

## Wave 3.5 — Dispatcher absorbs legacy POSTs + deprecation

**Owner:** backend-api-architect
**Estimate:** 1 day
**Depends on:** Wave 3
**Blocks:** Wave 4 (FE consumes both)

### 3.5.1 Dispatcher action handlers

Extend `PatchPayment` switch to include:

- `process`           → delegates to `paymentService.ProcessPayment(...)`
- `apply_late_fee`    → delegates to `paymentService.ApplyLateFee(...)`
- `refund`            → delegates to `paymentService.RefundPayment(...)`

No service-layer code change — these methods already exist. Only the
dispatcher gains case branches that translate the PATCH body into the
existing request structs.

### 3.5.2 Legacy POST deprecation headers

File: `internal/modules/rental/presentation/handlers/payment_handler.go`

Add a middleware (or per-handler helper):

```go
func deprecate(c *gin.Context, action string) {
    c.Header("Deprecation", "@1748736000")               // Unix ts of T+0 = 2026-06-01
    c.Header("Sunset",      "Fri, 31 Jul 2026 00:00:00 GMT")
    c.Header("Link",        fmt.Sprintf(`</api/v1/rental/payments/%s>; rel="successor-version"; type="PATCH"`, c.Param("id")))
    legacyActionVerbCounter.WithLabelValues(action).Inc()
}
```

Invoke at the top of `ProcessPayment`, `ApplyLateFee`, `RefundPayment`.

### 3.5.3 OpenAPI deprecation flag

Add `// @Deprecated true` to the three legacy Swagger annotations; include
a `@Description` line pointing to the PATCH equivalent and the sunset
date.

### 3.5.4 Metric

File: `internal/modules/rental/presentation/metrics/payment_metrics.go`
(create if absent):

```go
var legacyActionVerbCounter = promauto.NewCounterVec(prometheus.CounterOpts{
    Name: "rental_legacy_action_verb_calls_total",
    Help: "Calls to deprecated POST /rental/payments/:id/{process|refund|late-fee}",
}, []string{"action"})
```

### 3.5.5 Tests

- `payment_handler_test.go`:
  - `TestPatchPayment_ProcessAction_DelegatesAndReturns200`
  - `TestPatchPayment_RefundAction_DelegatesAndReturns200`
  - `TestPatchPayment_ApplyLateFeeAction_DelegatesAndReturns200`
  - `TestLegacyProcess_200_WithDeprecationHeaders`
  - `TestLegacyRefund_200_WithDeprecationHeaders`
  - `TestLegacyApplyLateFee_200_WithDeprecationHeaders`
  - `TestLegacyEndpoint_IncrementsMetricCounter`

### 3.5.6 CHANGELOG entry

Add to `CHANGELOG.md`:

```
### Deprecated
- POST /api/v1/rental/payments/:id/process
- POST /api/v1/rental/payments/:id/refund
- POST /api/v1/rental/payments/:id/late-fee

These return Deprecation + Sunset response headers (RFC 8594). Migrate
to PATCH /api/v1/rental/payments/:id with {"action": "<verb>"} in the
body. Sunset: 2026-07-31. After that date the legacy routes return 410
Gone.
```

### 3.5.7 Exit checks

```bash
make test-unit
make test-integration
```

---

## Wave 4 — Frontend

**Owner:** vue-frontend-architect
**Estimate:** 3 days
**Depends on:** Wave 3, Wave 3.5

### 4.1 API service

File: `frontend/maagi-ui/src/features/renters/services/paymentApi.ts`

Replace existing methods with PATCH calls:

```ts
async processPayment(paymentId: string, data: ProcessPaymentInput) {
  return apiClient.patch(`/rental/payments/${paymentId}`, { action: 'process', ...data })
}
async refundPayment(paymentId: string, data: RefundPaymentInput) {
  return apiClient.patch(`/rental/payments/${paymentId}`, { action: 'refund', ...data })
}
async applyLateFee(paymentId: string, data: ApplyLateFeeInput) {
  return apiClient.patch(`/rental/payments/${paymentId}`, { action: 'apply_late_fee', ...data })
}
async clearPayment(paymentId: string, clearanceReference: string, notes?: string) {
  return apiClient.patch(`/rental/payments/${paymentId}`, { action: 'clear', clearance_reference: clearanceReference, notes })
}
async reversePayment(paymentId: string, reason: string, notes?: string) {
  return apiClient.patch(`/rental/payments/${paymentId}`, { action: 'reverse', reason, notes })
}
```

### 4.2 Lease-payment row UI

Files:
- `frontend/maagi-ui/src/features/leases/components/LeasePaymentsTable.vue` (or wherever the existing table is — locate at build time)
- `frontend/maagi-ui/src/features/leases/components/LeasePaymentRowActions.vue`

Changes:
- Status column: render `À l'encaissement` / `Pending clearance` amber
  badge when `payment.clearance_status === 'pending'`.
- Aged-pending warning glyph: when `pending` AND
  `now - created_at > 5 business days`, append a small amber→red icon
  with tooltip "En attente depuis N jours ouvrés" / "Pending for N
  business days". Use a `useBusinessDays` composable (new utility).
- Per-row kebab: add "Marquer comme encaissé" (when pending) and
  "Annuler le paiement" (when not reversed) entries.
- Unapplied amount: when `unapplied_amount > 0`, render
  `+N FCFA crédit` indicator under the amount.

### 4.3 Bulk clear action

Same table file:

When ≥ 1 row with `clearance_status === 'pending'` is selected, show
"Marquer N comme encaissés" in the bulk-actions toolbar. Implement as
PATCH-per-row with `Promise.allSettled`; aggregate success/failure into
a toast.

### 4.4 KPI tile

File: `frontend/maagi-ui/src/features/leases/components/LeaseDetailHeader.vue`

Add tile alongside existing rent/balance summary:

```vue
<div class="tile" v-if="pendingClearanceCount > 0">
  <div class="label">{{ $t('lease.pending_clearance.label') }}</div>
  <div class="value">{{ pendingClearanceCount }} {{ $t('lease.pending_clearance.payments') }} · {{ formatMoney(pendingClearanceTotal) }}</div>
</div>
```

### 4.5 Statement-history UI surfaces revision chain

File: `frontend/maagi-ui/src/features/owners/views/OwnerStatementsView.vue`
(or equivalent — locate at build time).

When a statement has `revision_number > 1`, render with a small
"Révision N" chip; clicking expands a vertical timeline of prior
revisions linked via `supersedes_statement_id` chain. Original is
labelled "Version originale" / "Original version".

### 4.6 i18n — EN + FR

Files:
- `frontend/maagi-ui/src/locales/en.json` — add `lease.pending_clearance.*`, `lease.actions.mark_cleared`, `lease.actions.reverse_payment`, `lease.aged_pending_tooltip`, `statement.revision`, etc.
- `frontend/maagi-ui/src/locales/fr.json` — mirror.
- `frontend/maagi-ui/src/locales/enhanced/{en,fr}/*.json` if role-aware
  keys are needed (per project structure).

**Key labels (FR)**:
- Badge: `À l'encaissement`
- Action: `Marquer comme encaissé` / `Marquer {n} comme encaissés` (bulk)
- Reverse: `Annuler le paiement`
- KPI: `À l'encaissement` / `{n} paiements · {amount}`
- Aged warning: `En attente depuis {n} jours ouvrés`
- Revision: `Révisé le {date}, remplace la version du {date}`

**Key labels (EN)**:
- Badge: `Pending clearance`
- Action: `Mark cleared` / `Mark {n} cleared` (bulk)
- Reverse: `Reverse payment`
- KPI: `Pending clearance` / `{n} payments · {amount}`
- Aged warning: `Pending for {n} business days`
- Revision: `Revised on {date}, supersedes version from {date}`

### 4.7 Component tests (Vitest)

Files under `frontend/maagi-ui/src/features/leases/components/__tests__/`:

- `LeasePaymentsTable.spec.ts`:
  - renders amber badge for pending_clearance
  - renders +unapplied indicator
  - aged-pending warning appears past 5 business days
  - bulk clear button appears only when pending rows are selected
- `LeaseDetailHeader.spec.ts`:
  - KPI tile renders count and total when pendingClearanceTotal > 0
  - KPI tile hidden when 0
- `paymentApi.spec.ts`:
  - processPayment hits PATCH with correct action
  - refundPayment hits PATCH with correct action
  - applyLateFee hits PATCH with correct action
  - clearPayment hits PATCH with correct payload shape
  - reversePayment hits PATCH with correct payload shape

### 4.8 Exit checks

```bash
cd frontend/maagi-ui
npm run lint
npm run type-check
npm run test:unit
npm run build
```

All must pass with zero errors. Start the dev server (`npm run dev`)
and verify in browser:

- Operator records a cheque → row appears with amber badge.
- Click "Mark cleared" → row flips to green; lease balance updates.
- Click "Reverse" on a cleared payment → row flips to reversed; balance
  rolls back.
- Select two pending rows → "Mark 2 cleared" appears in toolbar; click
  → both rows clear with a single toast.

---

## Wave 5 — E2E + integration

**Owner:** backend-api-architect or vue-frontend-architect
**Estimate:** 2 days
**Depends on:** Wave 4

### 5.1 Playwright scenarios

File: `frontend/maagi-ui/tests/e2e/leases/payment-async-clearance.spec.ts`

Run against `finance@maagi-demo.com` (Finance Manager) and KCRA users
per project memory `feedback_test_with_real_tenant_user.md`.

Scenarios (mandatory):

(a) **Exact cheque → pending → clear → paid**:
- Record 100k cheque on a 100k invoice.
- Assert badge = amber, invoice balance unchanged.
- Click "Mark cleared".
- Assert badge = green, invoice balance = 0, owner-statement preview
  includes the payment.

(b) **Partial cheque → clear → invoice partial**:
- Record 80k cheque on a 100k invoice.
- Clear it.
- Assert invoice status = partial, remaining = 20k.

(c) **Overpaid cheque → clear → invoice paid + residual**:
- Record 120k cheque on a 100k invoice.
- Clear it.
- Assert invoice = paid, `unapplied_amount = 20k`, badge shows
  "+20 000 FCFA crédit".

(d) **Bounce: clear then reverse → full unwind including residual rollback
   + supersede on already-published statement**:
- Record 120k cheque, clear, generate owner statement, publish it (set
  status to `issued`).
- Reverse the payment.
- Assert invoice rolled back to unpaid, `unapplied_amount = 0`, ledger
  reversal entries posted.
- Assert the original statement is now `superseded` and a new revision
  exists with `revision_number = 2` and `supersedes_statement_id`
  pointing at the original.

(e) **Permission denial as Platform Admin**:
- Log in as `sysadmin@maagi.com`.
- Attempt PATCH with action=clear via the UI (or directly via API).
- Assert 403; UI hides the kebab actions for system-admin role.

(f) **PATCH dispatcher accepts all five actions; legacy POSTs still
    200 OK but return Deprecation + Sunset headers**:
- For each of `process`, `refund`, `apply_late_fee`:
  - PATCH with `{action: "<verb>"}` → 200.
  - POST to the legacy verb URL → 200 with response headers
    `Deprecation`, `Sunset`, `Link: rel="successor-version"`.

### 5.2 Aged-pending warning visual regression

Add a screenshot test (or DOM-attribute test) for the aged-pending
glyph: seed a `pending_clearance` row with `created_at = NOW() -
INTERVAL '7 business days'`, assert the warning glyph renders.

### 5.3 Exit checks

```bash
cd frontend/maagi-ui
npx playwright test tests/e2e/leases/payment-async-clearance.spec.ts
```

All scenarios must pass.

```bash
# from repo root
make test-unit
make test-integration
```

Final full-suite pass to confirm no regressions.

---

## Post-launch (T+60)

**Owner:** backend-api-architect
**Estimate:** 0.5 day per step, two separate PRs

### Step 1 — Legacy POSTs return 410 Gone (T+60 = 2026-07-31)

Replace the three legacy handlers with a stub that returns:

```go
presentation.SendErrorResponseWithCode(c, http.StatusGone,
    "ENDPOINT_REMOVED",
    "This endpoint was deprecated on 2026-06-01 and removed on 2026-07-31. Use PATCH /api/v1/rental/payments/:id with {\"action\": \"<verb>\"}.",
    nil)
```

Keep the route registered (returns 410, not 404) so callers get the
explanatory message instead of a generic 404.

### Step 2 — Remove route registrations (T+60 + 1 release = ~2026-08-15)

Delete the three POST routes and their handlers entirely. Remove the
deprecation middleware. Remove the metric counter (if confirmed 0 in
production).

---

## Feature flag

**Name:** `async_payment_clearance_enabled`
**Default:** `false` initially. Flipped to `true` per tenant as part of
agency opt-in.

**Scope of the flag.**

- Wave 2 service: with flag off, `ProcessPayment` ignores
  `settles_synchronously` and always sets `clearance_status='cleared'` —
  i.e. behaves exactly like today.
- Wave 3 PATCH dispatcher: NOT behind the flag. Available immediately
  for the deprecation migration regardless of clearance rollout. With
  flag off, `clear` and `reverse` still work but they're effectively
  no-ops (payments are already cleared) — handler still returns 200 with
  the current state, no error.

**Implementation.** Add `async_payment_clearance_enabled` to
`configs/features/feature_flags.json` and read via the existing feature
flag service. Check in `PaymentService.ProcessPayment` and
`PaymentService.Clear`.

---

## Risks

| Risk | Mitigation |
|------|------------|
| Legacy ledger flows assume payment is always cleared at record time | Wave 2 keeps the existing path as the default for sync methods; only async methods are gated. Comprehensive unit + integration tests in Wave 2. |
| Statement supersede generates duplicate documents if reverse fires twice | `OwnerStatement.Supersede` is idempotent — second call on a `superseded` statement returns 409. Tested in Wave 2.5. |
| Frontend deprecation migration introduces regressions in payment recording | Wave 4 migrates `paymentApi.ts` in the same wave so all internal calls flip atomically; component tests cover all three action verbs. |
| Operators forget to clear async payments → invoices stay unpaid indefinitely | Wave 4 KPI tile + aged-pending warning glyph (>5 business days) make backlog visible at a glance. Phase 4 bank-feed auto-clear (out of scope) is the long-term solution. |
| Permission misconfig grants Platform Admin access to financial transitions | Wave 5 E2E (e) explicitly tests denial. Code review checklist item: confirm `lease:payment:clear` and `lease:payment:reverse` appear ONLY in `finance_manager` + `agency_owner` role YAML files. |

---

## Acceptance criteria

- [ ] All `make test-unit` and `make test-integration` pass.
- [ ] All `npm run test:unit` pass.
- [ ] All Playwright scenarios in `payment-async-clearance.spec.ts` pass.
- [ ] RLS inventory updated with both new migrations.
- [ ] Goose migrations apply cleanly on a fresh database AND on a
      database with existing data (defaults preserve current behavior).
- [ ] OpenAPI docs include the new PATCH endpoint with all five actions
      documented; legacy POSTs marked deprecated.
- [ ] CHANGELOG entry describes the deprecation window.
- [ ] FR + EN i18n keys present for every operator-visible label.
- [ ] No new endpoints use action verbs in URLs.
- [ ] No new endpoints use `c.JSON(...)` directly — all use
      `presentation.SendSuccessResponse` / `presentation.SendErrorResponse`.
- [ ] All response struct fields have explicit `json:"snake_case"` tags.
- [ ] Permission codes added to `finance_manager` and `agency_owner` role
      templates; NOT in Platform Admin templates.
- [ ] Feature flag `async_payment_clearance_enabled` ships defaulted to
      `false`.
