# Lease Amendments, Transfers & Party Changes — Recommendations

## Current State Summary

Today the MAAGI lease lifecycle supports:

| Operation | Supported | Mechanism |
|-----------|-----------|-----------|
| **Create** lease (draft) | Yes | `POST /rental/leases` |
| **Sign / Activate / Terminate / Cancel** | Yes | Status transitions on the same lease record |
| **Renew** | Yes | Creates a **new** lease; old lease becomes status `renewed` |
| **Add / Remove / Update parties** | Yes | `LeaseParty` sub-entities (co-renter, guarantor, etc.) |
| **Amend terms** mid-lease | **No** | — |
| **Transfer** to a different primary renter | **No** | — |

### Key architectural facts

- `lease.RenterID` is a denormalized FK that always points to the **active primary renter**. It auto-syncs when parties are added, promoted, demoted, or removed.
- Renewal creates a **separate lease record** linked via `RenewedFromLeaseID` / `RenewedToLeaseID`. The old lease is terminal (status `renewed`).
- Terminal statuses (`renewed`, `terminated`, `cancelled`) allow no further transitions.
- Party roles: `primary_renter`, `co_renter`, `occupant`, `guarantor`, `cosigner`, `authorized_agent`.

---

## 1. Lease Amendments (Modifying Active Lease Terms)

### Problem

Once a lease is `active`, there is no way to modify its financial or contractual terms (rent amount, payment day, deposit, amenities, etc.) without terminating and creating a new lease. In practice, landlords and tenants frequently agree to mid-term changes: rent adjustments, added parking, updated pet policies, etc.

### Recommendation: Amendment Trail

Create a **LeaseAmendment** entity that records changes to an active lease while preserving the original terms for audit.

#### Domain Model

```
LeaseAmendment
  ID                UUID
  TenantID          UUID          -- multi-tenancy
  LeaseID           UUID          -- FK to lease
  AmendmentNumber   string        -- "AMD-001", auto-generated
  EffectiveDate     date          -- when change takes effect
  Description       string        -- human-readable summary
  AmendmentType     enum          -- rent_change | term_extension | term_modification | party_change | other

  -- Structured change record (nullable fields, set only what changed)
  PreviousRent      Money?
  NewRent           Money?
  PreviousEndDate   date?
  NewEndDate        date?
  TermChanges       JSONB?        -- e.g. {"pets_allowed": true, "max_occupants": 5}

  -- Approval / Signing
  Status            enum          -- draft | pending_approval | approved | rejected | superseded
  ApprovedBy        UUID?
  ApprovedAt        timestamp?
  SignedContractURL string?       -- URL to the amendment addendum

  -- Audit
  CreatedBy         UUID
  CreatedAt         timestamp
  UpdatedBy         UUID
  UpdatedAt         timestamp
```

#### API Surface

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/rental/leases/{id}/amendments` | Create a draft amendment |
| `GET` | `/rental/leases/{id}/amendments` | List amendments for a lease |
| `GET` | `/rental/leases/{id}/amendments/{amdId}` | Get amendment detail |
| `PATCH` | `/rental/leases/{id}/amendments/{amdId}` | Update draft amendment |
| `POST` | `/rental/leases/{id}/amendments/{amdId}/approve` | Approve and apply |
| `POST` | `/rental/leases/{id}/amendments/{amdId}/reject` | Reject amendment |

#### Behavior on Approval

When an amendment is approved:

1. The amendment's `Status` becomes `approved`.
2. The **lease record itself is updated** with the new values (rent, end date, terms).
3. If `NewRent` is set and the amendment includes an effective date in the future, the payment schedule regenerates from that date forward.
4. If `NewEndDate` extends the lease, the end date on the lease is updated directly (no new lease created).
5. The amendment record serves as the **audit trail** — the original values are preserved in `PreviousRent`, `PreviousEndDate`, etc.

#### Why not "just edit the lease"?

Direct editing loses history. With an amendment trail:
- Auditors can see **what changed, when, and who approved it**.
- Financial reports can reconcile rent amounts against the effective date of each amendment.
- Legal disputes have a clear paper trail.

---

## 2. Lease Transfers (Changing the Primary Renter)

### Problem

A lease transfer (also called lease assignment) occurs when the current primary renter hands off their lease obligations to a new renter. Common scenarios:

- Tenant relocating and wants to assign the lease to someone else.
- Corporate lease where the employee changes.
- Roommate becomes the new primary after original renter leaves.

Today, the only workaround is: terminate the old lease, create a new one. This loses the lease history, resets the deposit handling, and creates an awkward gap.

### Recommendation: LeaseTransfer Entity + Workflow

#### Domain Model

```
LeaseTransfer
  ID                   UUID
  TenantID             UUID
  LeaseID              UUID           -- the lease being transferred
  TransferNumber       string         -- "TRF-001", auto-generated

  -- Parties
  OutgoingRenterID     UUID           -- current primary renter
  IncomingRenterID     UUID           -- new primary renter

  -- Terms
  EffectiveDate        date           -- when transfer takes effect
  TransferReason       string         -- relocation, assignment, corporate_change, other
  TermsModified        bool           -- whether lease terms change on transfer
  NewMonthlyRent       Money?         -- if rent changes (null = same rent)
  NewEndDate           date?          -- if end date changes (null = same end date)

  -- Deposit Handling
  DepositAction        enum           -- transfer_to_incoming | refund_and_collect | retain
  DepositSettlement    Money?         -- amount settled with outgoing renter

  -- Approval Workflow
  Status               enum           -- draft | pending_approval | approved | completed | rejected | cancelled
  RequiresOwnerApproval bool          -- whether property owner must approve
  OwnerApprovedAt      timestamp?

  -- Documents
  AssignmentDocURL     string?        -- signed assignment agreement

  -- Audit
  CreatedBy            UUID
  CreatedAt            timestamp
  CompletedAt          timestamp?
```

#### API Surface

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/rental/leases/{id}/transfers` | Initiate a transfer |
| `GET` | `/rental/leases/{id}/transfers` | List transfers for a lease |
| `GET` | `/rental/leases/{id}/transfers/{trfId}` | Get transfer detail |
| `POST` | `/rental/leases/{id}/transfers/{trfId}/approve` | Approve the transfer |
| `POST` | `/rental/leases/{id}/transfers/{trfId}/complete` | Execute the transfer |
| `POST` | `/rental/leases/{id}/transfers/{trfId}/cancel` | Cancel the transfer |

#### What Happens on Transfer Completion

When a transfer is completed, in a single transaction:

1. **Outgoing renter's party** is deactivated:
   - `LeaseParty.IsActive = false`
   - `LeaseParty.LeftAt = effectiveDate`
   - `LeaseParty.LeaveReason = "lease_transfer"`

2. **Incoming renter's party** is created:
   - Role: `primary_renter`
   - `JoinedAt = effectiveDate`
   - `IsActive = true`

3. **`lease.RenterID`** is updated to the incoming renter (automatic via the existing party sync logic).

4. **Terms updated** (if `TermsModified`):
   - Rent, end date, etc. are updated on the lease.
   - An `LeaseAmendment` is auto-created for the audit trail.

5. **Deposit handling**:
   - `transfer_to_incoming`: No money moves; incoming renter "inherits" the deposit.
   - `refund_and_collect`: A settlement record is created for the outgoing renter; a new deposit charge is created for the incoming renter.
   - `retain`: Deposit stays with the property; outgoing renter forfeits (or a separate settlement handles it).

6. **The lease itself stays `active`** — no new lease record, no status change. The lease number, property, unit, and timeline remain the same.

### What Happens to the Old Renter?

| Aspect | Outcome |
|--------|---------|
| **Party record** | Deactivated (`is_active = false`, `left_at` set, `leave_reason = "lease_transfer"`) |
| **RenterID on lease** | Updated to new renter |
| **Payment history** | Preserved — payments made by the old renter remain attributed to them |
| **Deposit** | Handled per `DepositAction` (refund, transfer, or retain) |
| **Portal access** | Revoked for this lease (they are no longer an active party) |
| **Renter profile** | Unchanged — the `RenterProfile` entity persists independently. They can be on other leases or be re-assigned in the future |
| **Audit trail** | The `LeaseTransfer` record documents who transferred to whom, when, and why |

---

## 3. Party Changes on Active Leases

### Current Capabilities (Already Supported)

These operations are already functional:

| Operation | Endpoint | Notes |
|-----------|----------|-------|
| Add co-renter | `POST /leases/{id}/parties` | Role: `co_renter` |
| Add guarantor | `POST /leases/{id}/parties` | Role: `guarantor` |
| Remove party | `DELETE /leases/{id}/parties/{partyId}` | Soft-delete (marks inactive) |
| Update party role | `PATCH /leases/{id}/parties/{partyId}` | Can promote co-renter to primary |
| Track signing | `PATCH /leases/{id}/parties/{partyId}` | `HasSigned`, `SignedAt` |

### Recommended Enhancements

#### 3a. Party Change History

Currently, removing a party sets `is_active = false` and `left_at` but there's no structured log of **all** party changes over time (adds, role changes, removals). Consider adding a `LeasePartyEvent` table:

```
LeasePartyEvent
  ID           UUID
  LeaseID      UUID
  PartyID      UUID
  EventType    enum     -- added | role_changed | removed | signed | share_updated
  OldValue     string?  -- e.g. old role
  NewValue     string?  -- e.g. new role
  Reason       string?
  PerformedBy  UUID
  PerformedAt  timestamp
```

This provides a complete audit trail for compliance and dispute resolution.

#### 3b. Promoting a Co-Renter to Primary

This already works via `UpdateLeaseParty` with `role: "primary_renter"`, which auto-syncs `lease.RenterID`. No changes needed. However, the API should validate:

- Only **one** active `primary_renter` per lease at any time.
- If there's already an active primary renter, the existing primary must be demoted first (or automatically demoted to `co_renter`).

The current code handles this correctly — when a party is promoted to primary, `lease.RenterID` syncs. When demoted, `lease.RenterID` clears or re-points. No gaps here.

---

## 4. Renewal vs. Amendment vs. Transfer — When to Use Each

| Scenario | Use | Rationale |
|----------|-----|-----------|
| Lease expiring, same renter, same or updated terms | **Renewal** | Creates a new lease record with fresh timeline |
| Mid-lease rent increase agreed by both parties | **Amendment** | Same lease, different rent from effective date |
| Adding a pet policy or parking spot mid-lease | **Amendment** | Terms change, lease continues |
| Extending end date by 3 months | **Amendment** | Simple date extension, no new lease needed |
| Tenant leaving, friend taking over | **Transfer** | Same lease continues with new primary renter |
| Corporate tenant changes employee occupant | **Transfer** | Same corporate lease, different occupant |
| Adding a roommate | **Add Party** | Existing functionality, role: `co_renter` |
| Roommate leaving | **Remove Party** | Existing functionality, soft-delete |
| Complete change of property or unit | **Terminate + New Lease** | Different property = different lease |

---

## 5. Implementation Priority

| Priority | Feature | Effort | Business Value |
|----------|---------|--------|----------------|
| **P1** | Lease Amendments | Medium | High — addresses the most common mid-lease change scenario |
| **P2** | Lease Transfers | Medium-High | High — currently impossible without terminate + recreate |
| **P3** | Party Change History | Low | Medium — audit trail for compliance |

### Suggested Implementation Order

1. **Phase 1 — Amendments**: Domain entity, repository, service, API endpoints, migration. Can be done without touching existing lease logic.
2. **Phase 2 — Transfers**: Domain entity, transfer workflow, deposit handling, API endpoints. Builds on the existing party management system.
3. **Phase 3 — Party Audit Log**: Simple event logging table, emitted from existing party operations.

---

## 6. Domain Events to Emit

Each new operation should publish domain events for cross-module integration:

```
LeaseAmended       → triggers: payment schedule recalculation, notification to renter
LeaseTransferInitiated → triggers: notification to outgoing + incoming renter, owner approval request
LeaseTransferCompleted → triggers: portal access update, deposit settlement, notification
PartyChanged       → triggers: audit log entry, notification
```

These events integrate with the existing NATS JetStream infrastructure.

---

## 7. Auto-Renewals: Do They Require an Amendment?

### What Exists Today

The `LeaseTerms` struct already carries the fields needed for auto-renewal:

```go
Renewable                bool  // Whether lease can be renewed
AutoRenewal              bool  // Whether lease auto-renews
RenewalNoticePeriodDays  int   // Days notice required for renewal (default 30)
RentIncreaseOnRenewal    *int  // Percentage increase in basis points (e.g. 200 = 2%)
```

However, **nothing reads `AutoRenewal` today**. The existing `RenewLease` service method is entirely manual — it requires an explicit API call with a `RenewLeaseRequest` payload. The scheduler runs lease-expiry reminders but takes no action on auto-renewable leases.

### Answer: No, Auto-Renewals Should NOT Create Amendments

An auto-renewal is a **renewal** (new lease record), not an amendment to the existing one. Here's why:

| Aspect | Amendment | Renewal |
|--------|-----------|---------|
| Lease record | Same record, modified in place | New record linked to old one |
| Lease number | Unchanged | New number generated |
| Status of old lease | Stays `active` | Becomes `renewed` (terminal) |
| Payment schedule | Regenerated from effective date | Fresh schedule on new lease |
| Audit trail | Amendment entity tracks the diff | Two linked lease records |
| Signing | May require addendum | May require new contract |

An auto-renewal with a rent increase is functionally identical to a manual renewal — it creates a new lease with updated terms. The only difference is that it happens automatically. Using an amendment for this would be semantically wrong: the old lease has ended and a new one begins, even if the transition is invisible to the renter.

**Exception**: If the auto-renewal simply extends the end date without changing rent or terms (a "tacit reconduction" in civil law jurisdictions), then an **amendment** makes more sense because no new lease is really being created — the existing one just keeps going. This is configurable per scenario below.

### Recommended Design: Event-Driven Auto-Renewal

Auto-renewals should be fully automated via the existing scheduler + NATS event infrastructure. No explicit API call required.

#### Flow Overview

```
                  ┌──────────────────────┐
                  │  ReminderScheduler   │
                  │  (daily cron job)    │
                  └──────────┬───────────┘
                             │ finds leases expiring within
                             │ RenewalNoticePeriodDays where
                             │ AutoRenewal = true
                             ▼
                  ┌──────────────────────┐
                  │ Publish event:       │
                  │ LeaseAutoRenewalDue  │
                  └──────────┬───────────┘
                             │
              ┌──────────────┼──────────────┐
              ▼              ▼              ▼
     ┌────────────┐  ┌────────────┐  ┌────────────┐
     │ Handler A  │  │ Handler B  │  │ Handler C  │
     │ Execute    │  │ Notify     │  │ Notify     │
     │ renewal    │  │ renter     │  │ agency     │
     └────────────┘  └────────────┘  └────────────┘
              │
              ▼
     ┌───────────────────────────┐
     │ LeaseAutoRenewalService   │
     │                           │
     │ 1. Check no opt-out       │
     │ 2. Compute new rent       │
     │ 3. Create new lease       │
     │ 4. Mark old as "renewed"  │
     │ 5. Generate payment sched │
     │ 6. Publish LeaseRenewed   │
     └───────────────────────────┘
```

#### Step 1: New Scheduled Job — `processAutoRenewals`

Add a new cron job to the existing `ReminderScheduler`:

```go
// SchedulerConfig addition:
AutoRenewalProcessingCron string // Default: "0 1 * * *" (daily at 1 AM)
EnableAutoRenewalProcessing bool

// New job in NewReminderScheduler():
if config.EnableAutoRenewalProcessing {
    scheduler.scheduleJob("auto_renewal_processing",
        config.AutoRenewalProcessingCron,
        scheduler.processAutoRenewals)
}
```

This job runs daily and finds leases that:
- Are `active`
- Have `AutoRenewal = true`
- Have `EndDate` within the `RenewalNoticePeriodDays` window
- Have NOT already been renewed (`RenewedToLeaseID == nil`)

#### Step 2: New Domain Event — `LeaseAutoRenewalDueEvent`

```go
type LeaseAutoRenewalDueEvent struct {
    LeaseID              domain.ID   `json:"lease_id"`
    PropertyID           domain.ID   `json:"property_id"`
    TenantID             domain.ID   `json:"tenant_id"`
    RenterID             domain.ID   `json:"renter_id"`
    CurrentEndDate       time.Time   `json:"current_end_date"`
    RentIncreasePercent  *int        `json:"rent_increase_percent"` // basis points
    CurrentMonthlyRent   domain.Money `json:"current_monthly_rent"`
    DaysUntilExpiry      int         `json:"days_until_expiry"`
    CreatedAt            time.Time   `json:"created_at"`
}

func (e LeaseAutoRenewalDueEvent) EventName() string {
    return "rental.lease.auto_renewal_due"
}
```

#### Step 3: New Service — `LeaseAutoRenewalService`

This service handles the actual renewal logic. It is invoked either by the event handler or directly by the scheduler.

```go
type AutoRenewalConfig struct {
    DefaultRenewalDurationMonths int  // Default: 12 (same as original lease duration)
    MaxConsecutiveAutoRenewals   int  // Safety cap, e.g. 5
    RequireAgencyConfirmation    bool // If true, create in "pending" instead of auto-activating
}

func (s *LeaseAutoRenewalService) ProcessAutoRenewal(ctx context.Context, leaseID, tenantID domain.ID) (*AutoRenewalResult, error) {
    // 1. Load the lease
    // 2. Validate: AutoRenewal == true, status == active, not already renewed
    // 3. Check opt-out window hasn't been exercised (see Step 5 below)

    // 4. Compute new rent:
    //    If RentIncreaseOnRenewal != nil:
    //        newRent = currentRent * (1 + *RentIncreaseOnRenewal / 10000)
    //    Else:
    //        newRent = currentRent (no change)

    // 5. Compute new end date:
    //    newEndDate = currentEndDate + original lease duration
    //    (e.g. if original was 12 months, new one is also 12 months)

    // 6. Call existing RenewLease service method
    //    This creates the new lease, links them, generates payment schedule

    // 7. If !RequireAgencyConfirmation:
    //        Auto-sign and activate the new lease
    //    Else:
    //        Leave as draft for agency to review

    // 8. Publish LeaseAutoRenewedEvent (different from manual LeaseRenewed)

    // 9. Return result with old lease ID, new lease ID, rent change details
}
```

#### Step 4: New Domain Event — `LeaseAutoRenewedEvent`

```go
type LeaseAutoRenewedEvent struct {
    OldLeaseID       domain.ID    `json:"old_lease_id"`
    NewLeaseID       domain.ID    `json:"new_lease_id"`
    PropertyID       domain.ID    `json:"property_id"`
    TenantID         domain.ID    `json:"tenant_id"`
    RenterID         domain.ID    `json:"renter_id"`
    PreviousRent     domain.Money `json:"previous_rent"`
    NewRent          domain.Money `json:"new_rent"`
    RentChanged      bool         `json:"rent_changed"`
    NewStartDate     time.Time    `json:"new_start_date"`
    NewEndDate       time.Time    `json:"new_end_date"`
    WasAutoActivated bool         `json:"was_auto_activated"`
    CreatedAt        time.Time    `json:"created_at"`
}
```

Event handlers for `LeaseAutoRenewedEvent`:

| Handler | Action |
|---------|--------|
| **NotificationHandler** | Emails renter: "Your lease has been auto-renewed. New rent: X. New end date: Y." |
| **AgencyNotificationHandler** | Notifies agency dashboard of the auto-renewal |
| **OwnerNotificationHandler** | Emails property owner about the renewal |
| **DocumentHandler** | Generates a renewal confirmation document (PDF) |

#### Step 5: Opt-Out Mechanism

Auto-renewal must allow either party to opt out before the renewal executes. This uses the existing `RenewalNoticePeriodDays` field.

```
Timeline for a lease ending June 30 with RenewalNoticePeriodDays = 30:

May 1  ───────────── May 31 ─── June 30
  │                      │          │
  │  Opt-out window      │          │
  │  (30 days)           │          │
  │                      │          │
  └── LeaseAutoRenewalDue event     │
      published here                │
      Renter/agency can opt out ────┘
      via API before this date
```

Add an opt-out endpoint:

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/rental/leases/{id}/opt-out-renewal` | Renter or agency opts out of auto-renewal |

When opt-out is exercised:
- Set `lease.LeaseTerms.AutoRenewal = false` on the current lease
- The scheduler skips this lease on next run
- Publish `LeaseAutoRenewalOptedOutEvent` to notify all parties
- The lease expires normally at `EndDate`

#### Step 6: Tacit Reconduction (Date Extension Without New Lease)

In some jurisdictions (common in West Africa / OHADA law), an auto-renewal doesn't create a new contract — the existing one simply continues month-to-month or for another fixed term. For this scenario:

Add a new field to `LeaseTerms`:

```go
AutoRenewalMode string `json:"auto_renewal_mode"` // "new_lease" (default) | "extend_in_place"
```

When `AutoRenewalMode == "extend_in_place"`:
- The scheduler creates a **LeaseAmendment** (not a new lease) with:
  - `AmendmentType = "auto_renewal_extension"`
  - `NewEndDate = currentEndDate + renewal duration`
  - `NewRent` = adjusted rent if `RentIncreaseOnRenewal` is set
  - `Status = "approved"` (auto-approved since the lease terms authorized it)
- The amendment is applied to the existing lease
- The lease stays `active` with the same ID and lease number
- Publish `LeaseExtendedByAutoRenewalEvent`

This is the **only scenario where auto-renewal creates an amendment**.

### Summary: Auto-Renewal Decision Tree

```
Lease with AutoRenewal = true approaching EndDate
│
├── AutoRenewalMode = "new_lease" (default)
│   │
│   ├── Renter/agency opted out?
│   │   ├── Yes → Lease expires normally, no action
│   │   └── No  → Create new lease (same as manual renewal)
│   │            ├── Apply RentIncreaseOnRenewal if set
│   │            ├── Copy parties from old lease to new lease
│   │            ├── Generate payment schedule
│   │            └── Publish LeaseAutoRenewedEvent
│   │
│   └── Does NOT create an amendment
│
└── AutoRenewalMode = "extend_in_place"
    │
    ├── Renter/agency opted out?
    │   ├── Yes → Lease expires normally, no action
    │   └── No  → Create a LeaseAmendment on the existing lease
    │            ├── Extend EndDate
    │            ├── Apply RentIncreaseOnRenewal if set
    │            ├── Auto-approve the amendment
    │            └── Publish LeaseExtendedByAutoRenewalEvent
    │
    └── DOES create an amendment (this is the only case)
```

### Why Events Instead of Explicit APIs?

| Concern | Explicit API approach | Event-driven approach |
|---------|----------------------|----------------------|
| **Who triggers it** | Agency must remember to call `POST /leases/{id}/renew` before expiry | Scheduler fires automatically; agency is notified |
| **Missed renewals** | If agency forgets, lease expires — renter loses coverage | Impossible to miss; scheduler runs daily |
| **Scalability** | One API call per lease, agency must track them all | Batch processing across all tenants automatically |
| **Auditability** | No record that it was supposed to auto-renew | `LeaseAutoRenewalDue` event proves the system detected it |
| **Opt-out** | N/A — no auto-renewal exists | Clean opt-out window with deadline enforcement |
| **Notification** | Manual — agency must notify renter | Automatic — event handlers email all parties |
| **Override** | N/A | Agency can still call manual `RenewLease` API if they want custom terms |

The event-driven approach aligns with the existing architecture (`ReminderScheduler` + NATS JetStream + event handlers) and requires no new infrastructure.

---

## 8. Updated Implementation Priority

| Priority | Feature | Effort | Business Value |
|----------|---------|--------|----------------|
| **P1** | Lease Amendments | Medium | High — required for `extend_in_place` auto-renewal and mid-lease changes |
| **P2** | Auto-Renewal (event-driven) | Medium | High — eliminates missed renewals, reduces agency workload |
| **P3** | Lease Transfers | Medium-High | High — currently impossible without terminate + recreate |
| **P4** | Party Change History | Low | Medium — audit trail for compliance |

### Updated Implementation Order

1. **Phase 1 — Amendments**: Domain entity, repository, service, API endpoints, migration. Prerequisite for `extend_in_place` auto-renewal mode.
2. **Phase 2 — Auto-Renewal**: New scheduler job, `LeaseAutoRenewalService`, events, opt-out endpoint. Depends on Phase 1 only for the `extend_in_place` mode; the `new_lease` mode can ship independently using the existing `RenewLease` method.
3. **Phase 3 — Transfers**: Domain entity, transfer workflow, deposit handling, API endpoints.
4. **Phase 4 — Party Audit Log**: Simple event logging table, emitted from existing party operations.
