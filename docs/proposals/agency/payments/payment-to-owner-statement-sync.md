# Proposal: Payment-to-Owner Statement Synchronization

**Date:** 2026-03-17
**Status:** Shipped — code-verified 2026-08-08 (see docs/BACKLOG.md §B).
**Scope:** Backend (Go), Event Infrastructure, Database
**Modules:** `rental`, `owner`, `documents`

---

## Revision History

| Date | Change |
|------|--------|
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Draft — Awaiting Review"). Evidence: real HandlePaymentReceived in owner/.../rental_event_handler.go:89 + integration tests. Tracked in docs/BACKLOG.md §B. |

## 1. Problem Statement

The owner statement system currently has **two independent data paths** that produce divergent results:

| Path | Source of Truth | Used By | Status |
|------|----------------|---------|--------|
| **PDF Assembler** | `rental.rent_payments` (live queries) | `OwnerStatementAssembler.AssembleData()` | Working correctly |
| **Statement Service** | `owner.owner_rental_incomes` (snapshot table) | `OwnerStatementService.populateStatementData()` | Empty — event handler is a stub |

The `OwnerStatementAssembler` (in `documents` module) queries `rental.rent_payments` directly via `RentPaymentRepository.FindByLease()`, so **generated PDFs are accurate**. However, the `OwnerStatementService` (in `owner` module) reads from `owner.owner_rental_incomes`, which is **never populated** because the `RentalEventHandler.recordRentalIncome()` method is a stub that only logs.

### Concrete Consequences

1. **Empty statements**: `OwnerStatementService.GenerateStatement()` produces statements with `GrossRentalIncome = 0`, `AgencyCommission = 0`, `AmountDue = 0` because `GetRentalIncomesByPeriod()` returns no rows.
2. **Owner balance drift**: The `OwnerBalance.CurrentBalance` field is never updated by payment events, so the `balanceToRemit` calculation in the PDF assembler uses a stale (typically zero) previous balance.
3. **Duplicate source of truth risk**: When the sync is eventually wired, the PDF assembler and the statement service could disagree if the sync is not idempotent or if partial-payment handling differs.
4. **Mock data in event handler**: `getLeaseDetails()` and `getPropertyOwnership()` return hardcoded mock data (`uuid.New()`, `500,000 XOF`), meaning even if `recordRentalIncome()` was implemented, it would write garbage.

---

## 2. Current Architecture (As-Is)

### 2.1 Data Flow Diagram

```
                   ┌─────────────────────────────────┐
                   │       Rental Module              │
                   │                                  │
                   │  PaymentService.RecordPayment()  │
                   │       │                          │
                   │       ▼                          │
                   │  rental.rent_payments (DB)       │
                   │       │                          │
                   │       ├──► Outbox: PaymentReceivedEvent
                   │       │    (via OutboxStore)      │
                   │       │                          │
                   │       └──► EventBus.Publish()    │
                   │            (fallback/dual-pub)    │
                   └──────────┬──────────┬────────────┘
                              │          │
            ┌─────────────────┘          └─────────────────────┐
            ▼                                                  ▼
   ┌────────────────────────┐               ┌──────────────────────────────┐
   │  OwnerEventPublisher   │               │  RentalEventHandler (STUB)   │
   │  (rental infra layer)  │               │  (owner infra layer)         │
   │                        │               │                              │
   │  OnPaymentReceived()   │               │  HandlePaymentReceived()     │
   │    │                   │               │    │                         │
   │    ▼                   │               │    ▼                         │
   │  PublishRentCollected  │               │  getLeaseDetails() → MOCK   │
   │  Event to outbox       │               │  getPropertyOwnership()→MOCK│
   │    │                   │               │    │                         │
   │    ▼                   │               │    ▼                         │
   │  OwnerID = uuid.New()  │               │  recordRentalIncome()→LOG   │
   │  (MOCK - never resolved)│               │  (STUB - no DB write)       │
   └────────────────────────┘               └──────────────────────────────┘

                    MEANWHILE (working correctly):

   ┌────────────────────────────────────────────────┐
   │  OwnerStatementAssembler (documents module)    │
   │                                                │
   │  AssembleData() ──► propertyRepo.FindByOwner() │
   │                 ──► leaseRepo.FindByProperty()  │
   │                 ──► rentPaymentRepo.FindByLease()│  ◄── Reads rental.rent_payments directly
   │                 ──► financialRepo.GetExpenses()  │
   │                                                │
   │  Result: Accurate PDF with real payment data   │
   └────────────────────────────────────────────────┘
```

### 2.2 Stub Inventory

| Location | Method | Current Behavior | Impact |
|----------|--------|-----------------|--------|
| `owner/infra/events/rental_event_handler.go:226` | `recordRentalIncome()` | Logs only | No `owner_rental_incomes` rows written |
| `owner/infra/events/rental_event_handler.go:247` | `recordLateFeeAdjustment()` | Logs only | No late fee adjustments tracked |
| `owner/infra/events/rental_event_handler.go:258` | `checkStatementGeneration()` | Logs only | No auto-generation of monthly statements |
| `owner/infra/events/rental_event_handler.go:268` | `generateFinalStatement()` | Logs only | No final statement on lease termination |
| `owner/infra/events/rental_event_handler.go:274` | `getLeaseDetails()` | Returns mock `LeaseDetails` with `NewID()` | Wrong property/tenant resolution |
| `owner/infra/events/rental_event_handler.go:286` | `getPropertyOwnership()` | Returns mock `PropertyOwnership` with `uuid.New()` | Wrong owner resolution |
| `rental/infra/events/owner_event_publisher.go:199` | `OnPaymentReceived()` | Sets `OwnerID = uuid.New()` | Publishes event with wrong owner |

### 2.3 Key Observation

The `FinancialIntegrationService.OnRentPaymentReceived()` method (line 499) is actually **well-implemented** — it resolves owners via `ownerRepo.GetOwnersByProperty()`, finds/creates draft statements, calculates commission, and calls `RecordRentalIncome()` to persist to `owner_rental_incomes`. The problem is that **nothing calls it**. The `RentalEventHandler` has a commented-out call to it (lines 65-73) with the note "integration pending."

---

## 3. Proposed Solution Options

### Option A: Wire the Existing FinancialIntegrationService (Recommended)

**Effort:** Medium (2-3 days)
**Risk:** Low — leverages existing, tested code

The `FinancialIntegrationService.OnRentPaymentReceived()` already implements the full flow. The work is to:

1. Replace the stub event handler with a real one that calls the integration service
2. Resolve the missing cross-module lookups (lease → property, property → owner)
3. Wire event subscription in the bootstrap layer

#### 3.1 Implementation Steps

**Step 1: Add cross-module query interfaces**

The `RentalEventHandler` needs to resolve lease and property data. Instead of the mock helpers, inject repository interfaces:

```go
// owner/application/interfaces/rental_query_interface.go
type RentalQueryServiceInterface interface {
    GetLeaseByID(ctx context.Context, leaseID, tenantID domain.ID) (*LeaseInfo, error)
}

type LeaseInfo struct {
    LeaseID     domain.ID
    PropertyID  domain.ID
    RenterID    domain.ID
    TenantID    domain.ID
    MonthlyRent domain.Money
    Status      string
}
```

The rental module implements this interface via an adapter that wraps `LeaseRepository`.

**Step 2: Replace RentalEventHandler stub**

Replace `getLeaseDetails()` and `getPropertyOwnership()` with calls through the injected ports. Replace `recordRentalIncome()` with a call to `FinancialIntegrationService.OnRentPaymentReceived()`.

```go
func (h *RentalEventHandler) HandlePaymentReceived(ctx context.Context, event PaymentReceivedEvent) error {
    // Resolve lease → property
    lease, err := h.rentalQuery.GetLeaseByID(ctx, event.LeaseID, event.TenantID)
    if err != nil {
        return fmt.Errorf("resolve lease: %w", err)
    }

    // Delegate to the integration service (already implemented)
    return h.integrationService.OnRentPaymentReceived(
        ctx,
        event.PaymentID, event.LeaseID, lease.PropertyID, event.TenantID,
        event.AmountPaid,
        event.PaymentMethod, event.TransactionID,
        event.PaidAt,
        event.TenantID, // tenantContextID
    )
}
```

**Step 3: Fix OwnerEventPublisher mock**

In `rental/infra/events/owner_event_publisher.go:199`, replace `data.OwnerID = uuid.New()` with an actual owner lookup, or remove this publisher entirely since the flow goes through the `RentalEventHandler` → `FinancialIntegrationService` path instead.

**Step 4: Wire in bootstrap**

Register the `RentalEventHandler` as a subscriber for `rental.payment.received` events in the application bootstrap (`cmd/api/bootstrap/`). Inject the `FinancialIntegrationService` and the `RentalQueryServiceInterface` adapter.

**Step 5: Fill missing fields in OnRentPaymentReceived**

The existing `OnRentPaymentReceived` has two TODOs:
- `PropertyAddress` and `PropertyReference` are empty strings (line 553-554)
- `TenantName` is empty (line 563)

Add property and renter lookups to fill these. These are display-only fields so they're non-blocking but important for accurate statements.

**Step 6: Backfill existing payments**

Write a one-time migration or admin command to populate `owner_rental_incomes` from existing `rental.rent_payments` data. This covers the gap period where the sync was not active.

#### 3.2 Files Modified

| File | Change |
|------|--------|
| `internal/modules/owner/application/interfaces/rental_query_interface.go` | **New** — Interface for cross-module lease queries |
| `internal/modules/rental/infrastructure/adapters/owner_query_adapter.go` | **New** — Implements `RentalQueryServiceInterface` using `LeaseRepository` |
| `internal/modules/owner/infrastructure/events/rental_event_handler.go` | **Modify** — Replace stubs with real integration service calls |
| `internal/modules/rental/infrastructure/events/owner_event_publisher.go` | **Modify** — Fix or remove mock owner resolution |
| `internal/modules/owner/application/services/financial_integration_service.go` | **Modify** — Add property/tenant name resolution |
| `cmd/api/bootstrap/modules/owner.go` | **Modify** — Wire event handler with proper dependencies |
| `scripts/backfill-owner-incomes.go` or migration | **New** — One-time backfill |

---

### Option B: Eliminate the Snapshot Table — Use Live Queries Everywhere

**Effort:** Medium (2-3 days)
**Risk:** Medium — changes statement service behavior

Instead of syncing payments to `owner_rental_incomes`, make `OwnerStatementService.populateStatementData()` query `rental.rent_payments` directly, the same way the PDF assembler does.

#### Approach

1. Add `RentPaymentRepository` and `LeaseRepository` as dependencies of `OwnerStatementService`
2. Rewrite `populateStatementData()` to query live payment data (similar to `assembleSiteData()` in the PDF assembler)
3. When generating a statement, compute rental incomes on-the-fly and write them to `owner_rental_incomes` as a frozen snapshot at that point
4. Remove the event-driven sync entirely — the statement generation step becomes the sync

#### Pros
- No event handler complexity
- Single code path for computing rental income
- No eventual-consistency concerns

#### Cons
- Tight coupling between `owner` and `rental` modules (cross-schema queries)
- Statement generation becomes a heavier operation
- No real-time income tracking outside of statement generation
- Breaks DDD module boundaries (owner module directly depends on rental repositories)

---

### Option C: Hybrid — Live Query for PDF, Event-Driven for Statement Service

**Effort:** Low (1 day)
**Risk:** Low — minimal change, accepts current divergence

Accept the current architecture where the PDF assembler uses live data and the statement service uses the snapshot table. Focus only on wiring the event handler so the snapshot table gets populated going forward.

This is essentially Option A but without addressing the PDF assembler / statement service divergence. The two paths would eventually converge once the snapshot table is fully populated.

---

## 4. Recommendation

**Option A is recommended.** The implementation effort is bounded because `FinancialIntegrationService.OnRentPaymentReceived()` already handles 90% of the logic. The remaining work is plumbing: injecting dependencies, replacing mocks, and wiring event subscriptions.

### Migration Path

```
Phase 1 (Immediate):  Wire event handler → FinancialIntegrationService
                       New payments automatically create owner_rental_incomes rows

Phase 2 (Follow-up):  Backfill historical data
                       Run backfill script for payments made before the sync was active

Phase 3 (Future):     Unify PDF assembler to read from owner_rental_incomes
                       Replace direct rental.rent_payments queries in OwnerStatementAssembler
                       with owner_rental_incomes queries (single source of truth)

Phase 4 (Future):     Wire remaining stubs
                       - checkStatementGeneration() → auto-generate monthly statements
                       - recordLateFeeAdjustment() → late fee tracking
                       - generateFinalStatement() → end-of-lease statements
```

---

## 5. Detailed Technical Design (Option A)

### 5.1 Cross-Module Query Port

```go
// internal/modules/owner/application/interfaces/rental_query_interface.go
package interfaces

import (
    "context"
    "maagi/internal/shared/domain"
)

// RentalQueryServiceInterface provides read-only access to rental data for the owner module.
// This follows the Ports & Adapters pattern — the owner module defines what it needs,
// and the rental module provides an adapter implementation.
type RentalQueryServiceInterface interface {
    // GetLeaseByID returns lease details needed for owner income recording.
    GetLeaseByID(ctx context.Context, leaseID, tenantID domain.ID) (*LeaseInfo, error)

    // GetRenterName returns the display name for a renter.
    GetRenterName(ctx context.Context, renterID, tenantID domain.ID) (string, error)
}

// LeaseInfo contains the subset of lease data needed by the owner module.
type LeaseInfo struct {
    LeaseID     domain.ID
    PropertyID  domain.ID
    RenterID    domain.ID
    MonthlyRent domain.Money
    Status      string
}
```

### 5.2 Rental Adapter Implementation

```go
// internal/modules/rental/infrastructure/adapters/owner_query_adapter.go
package adapters

import (
    "context"
    "fmt"
    ownerInterfaces "maagi/internal/modules/owner/application/interfaces"
    rentalDomain "maagi/internal/modules/rental/domain"
    "maagi/internal/shared/domain"
)

type OwnerQueryAdapter struct {
    leaseRepo  rentalDomain.LeaseRepository
    renterRepo rentalDomain.RenterProfileRepository
}

func NewOwnerQueryAdapter(
    leaseRepo rentalDomain.LeaseRepository,
    renterRepo rentalDomain.RenterProfileRepository,
) *OwnerQueryAdapter {
    return &OwnerQueryAdapter{leaseRepo: leaseRepo, renterRepo: renterRepo}
}

func (a *OwnerQueryAdapter) GetLeaseByID(ctx context.Context, leaseID, tenantID domain.ID) (*ownerInterfaces.LeaseInfo, error) {
    lease, err := a.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
    if err != nil {
        return nil, fmt.Errorf("lease not found: %w", err)
    }

    info := &ownerInterfaces.LeaseInfo{
        LeaseID:     lease.ID,
        PropertyID:  lease.PropertyID,
        MonthlyRent: lease.MonthlyRent,
        Status:      string(lease.Status),
    }
    if lease.RenterID != nil {
        info.RenterID = *lease.RenterID
    }
    return info, nil
}

func (a *OwnerQueryAdapter) GetRenterName(ctx context.Context, renterID, tenantID domain.ID) (string, error) {
    renter, err := a.renterRepo.GetByIDWithTenant(ctx, renterID, tenantID)
    if err != nil {
        return "", err
    }
    return renter.GetFullName(), nil
}
```

### 5.3 Revised RentalEventHandler

```go
// Revised struct — inject real dependencies instead of using mock helpers
type RentalEventHandler struct {
    integrationService *ownerServices.FinancialIntegrationService
    rentalQuery        interfaces.RentalQueryServiceInterface
    ownerRepo          ownerDomain.OwnerRepository
    logger             domain.Logger
}

func (h *RentalEventHandler) HandlePaymentReceived(ctx context.Context, event rentalEvents.PaymentReceivedEvent) error {
    // 1. Resolve lease to get property ID
    lease, err := h.rentalQuery.GetLeaseByID(ctx, event.LeaseID, event.TenantID)
    if err != nil {
        return fmt.Errorf("resolve lease %s: %w", event.LeaseID, err)
    }

    // 2. Delegate to the integration service (handles owner resolution,
    //    statement find/create, commission calculation, and DB write)
    err = h.integrationService.OnRentPaymentReceived(
        ctx,
        event.PaymentID,
        event.LeaseID,
        lease.PropertyID,
        lease.RenterID,
        event.AmountPaid,
        event.PaymentMethod,
        event.TransactionID,
        event.PaidAt,
        event.TenantID,
    )
    if err != nil {
        return fmt.Errorf("record payment for owner: %w", err)
    }

    return nil
}
```

### 5.4 Event Wiring in Bootstrap

The `PaymentReceivedEvent` is published to the outbox by `PaymentService.RecordPayment()` (line 212 of payment_service.go). The outbox relay delivers it to NATS JetStream. The `RentalEventHandler` needs to be registered as a consumer for this event type.

```go
// cmd/api/bootstrap/modules/owner.go (event registration section)

// Create the rental query adapter
rentalQueryAdapter := rentalAdapters.NewOwnerQueryAdapter(leaseRepo, renterRepo)

// Create the event handler with real dependencies
rentalEventHandler := ownerEvents.NewRentalEventHandler(
    financialIntegrationService,
    rentalQueryAdapter,
    ownerRepo,
    logger,
)

// Subscribe to rental payment events
eventBus.Subscribe("rental.payment.received", rentalEventHandler.HandlePaymentReceived)
```

### 5.5 Backfill Script

A one-time script or management command that:

1. Queries all `rental.rent_payments` with `status = 'paid'`
2. For each payment, resolves lease → property → owner
3. Calls `FinancialIntegrationService.OnRentPaymentReceived()` for each
4. Skips payments that already have a corresponding `owner_rental_incomes` row (idempotency via payment reference)
5. Logs a summary of backfilled vs. skipped records

This should be run once after the event wiring is deployed.

---

## 6. Testing Strategy

### Unit Tests

- `RentalEventHandler.HandlePaymentReceived()` — mock the integration service and rental query port
- Verify that partial payments, full payments, and multi-owner (co-ownership) scenarios are handled
- Verify idempotency — processing the same event twice should not create duplicate income rows

### Integration Tests

- End-to-end: `PaymentService.RecordPayment()` → outbox → NATS → `RentalEventHandler` → `owner_rental_incomes` row exists
- Verify `OwnerStatementService.GenerateStatement()` produces non-zero amounts after sync
- Verify the PDF assembler and statement service agree on totals for the same period

### Backfill Verification

- Run backfill in staging
- Compare `owner_rental_incomes` row count against `rental.rent_payments` (paid) count
- Spot-check commission calculations against owner `DefaultCommissionValue`

---

## 7. Risks and Mitigations

| Risk | Likelihood | Impact | Mitigation |
|------|-----------|--------|------------|
| Duplicate income rows from event replay | Medium | High | Add unique constraint on `(statement_id, property_id, payment_reference)` in `owner_rental_incomes` |
| Event ordering — payment events arrive before lease data is committed | Low | Medium | The payment and lease are in the same module; payment can only be recorded for an existing lease |
| Co-ownership split calculation errors | Low | High | Current `OnRentPaymentReceived` iterates over all owners from `GetOwnersByProperty()` — verify ownership percentage is applied |
| Backfill script performance on large datasets | Low | Low | Process in batches of 100, with progress logging |
| PDF assembler and statement service divergence during transition | Medium | Low | Accept divergence until Phase 3 unification; both paths produce correct data from their respective sources |

---

## 8. Out of Scope (Future Work)

These items are related but should be addressed in separate proposals:

1. **Auto-generation of monthly statements** (`checkStatementGeneration()` stub) — Requires a scheduler or cron trigger to run at month-end
2. **Late fee tracking** (`recordLateFeeAdjustment()` stub) — Depends on `PaymentOverdueEvent` being published (currently has a `// TODO` in payment_service.go:335)
3. **Final statement on lease termination** (`generateFinalStatement()` stub) — Depends on `LeaseTerminatedEvent` wiring
4. **Unifying PDF assembler to use `owner_rental_incomes`** (Phase 3) — Should only happen after the sync is proven reliable in production
5. **Owner balance tracking** — `OwnerBalance.CurrentBalance` needs to be updated on payment receipt and statement payment
6. **OwnerEventPublisher cleanup** — The `rental/infra/events/owner_event_publisher.go` has mock owner resolution (`uuid.New()`) that should be either fixed or removed if the `RentalEventHandler` path is the canonical one

---

## 9. Decision Required

1. **Which option?** — A (wire existing), B (live queries), or C (hybrid)?
2. **Backfill scope** — Should we backfill all historical payments, or only from a specific date?
3. **Phase 3 timeline** — Should we plan to unify the PDF assembler path, or is the dual-path acceptable long-term?
4. **OwnerEventPublisher** — Remove it (simplify to one event flow), or fix it (two parallel flows for redundancy)?
