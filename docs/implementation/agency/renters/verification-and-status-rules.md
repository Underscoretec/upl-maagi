# Renter Verification & Status Business Rules

**Date**: 2026-03-15
**Module**: `rental` (backend), `renters` (frontend)

---

## Overview

Renters have two independent status fields:

- **Renter Status** (`status`): Operational lifecycle — whether the renter is currently active in the system.
- **Verification Status** (`verification_status`): Identity/profile verification — whether the renter's profile has been reviewed and approved.

These are distinct concepts. A renter can be `active` (operational) but `pending` verification (not yet reviewed). The system enforces business rules based on the combination of both fields.

---

## Status Values

### Renter Status (`status`)

| Value | Description |
|---|---|
| `active` | Currently renting or available for lease assignment. Default for new renters. |
| `inactive` | Profile maintained but not currently renting. |
| `suspended` | Temporarily suspended (e.g., payment issues, policy violations). |
| `blacklisted` | Permanently blocked from the platform. |
| `former` | Previously rented, no longer active. Historical record. |

### Verification Status (`verification_status`)

| Value | Description |
|---|---|
| `pending` | Default for newly created renters. Awaiting review. |
| `verified` | Profile reviewed and approved by an authorized user. |
| `incomplete` | Verification started but missing required documents. |
| `rejected` | Verification failed (e.g., invalid documents, failed checks). |
| `expired` | Previously verified but verification has lapsed and needs renewal. |

---

## Combination Matrix

### Lease Creation Rules

The **renter status** is the primary gate for lease operations. Verification status is informational and displayed in the UI but does not block lease creation for active renters.

| Verification ↓ \ Status → | **active** | **inactive** | **suspended** | **blacklisted** | **former** |
|---|---|---|---|---|---|
| **pending** | All lease types | No leases | No leases | No leases | No leases |
| **verified** | All lease types | No leases | No leases | No leases | No leases |
| **incomplete** | All lease types | No leases | No leases | No leases | No leases |
| **rejected** | All lease types | No leases | No leases | No leases | No leases |
| **expired** | All lease types | No leases | No leases | No leases | No leases |

**Rules**:
- Active renters can be assigned to any lease type (draft, pending, active, etc.) regardless of verification status.
- Non-active renters (inactive, suspended, blacklisted, former) cannot be assigned to new leases.
- Draft leases do not require a renter at all (renter can be assigned later).

### Valid Status Transitions

**Renter Status transitions**:
```
active → inactive     (deactivation)
active → suspended    (temporary suspension)
active → blacklisted  (permanent block)
active → former       (moved out / relationship ended)
inactive → active     (reactivation)
suspended → active    (reinstatement)
former → active       (returning renter)
```

**Verification Status transitions**:
```
pending → verified     (approved by authorized user)
pending → rejected     (failed verification)
pending → incomplete   (partial documents submitted)
incomplete → verified  (remaining documents submitted and approved)
incomplete → rejected  (verification failed)
rejected → pending     (re-submitted for review)
verified → expired     (verification lapsed)
expired → pending      (re-submitted for review)
expired → verified     (re-verified)
```

---

## Default Values

When a renter is created:
- `status` = `active`
- `verification_status` = `pending`

Exception: Renters converted from approved prospects are auto-verified:
- `status` = `active`
- `verification_status` = `verified`

---

## Backend Implementation

### Lease creation validation

**File**: `internal/modules/rental/application/services/lease_service.go`

```go
// Lease creation rules:
//   - Renter (if provided) must be active
//   - Non-draft lease requires a renter
//   - Draft lease: renter is optional
if renterIDPtr != nil && !renterIDPtr.IsZero() {
    renterProfile, err := s.renterRepo.GetByIDWithTenant(ctx, *renterIDPtr, tenantID)
    if !renterProfile.IsActive() {
        return nil, fmt.Errorf("renter is %s and cannot be assigned to new leases", renterProfile.Status)
    }
} else if !req.IsDraft() {
    return nil, errors.New("renter is required for non-draft leases")
}
```

### Verification endpoint

**Endpoint**: `POST /rental/renters/{id}/verify`

**File**: `internal/modules/rental/presentation/handlers/renter_handler.go`

Calls `RenterProfileService.VerifyRenter()` which invokes `renter.Verify(verifiedBy, notes)` on the domain entity.

### Domain methods

**File**: `internal/modules/rental/domain/renter.go`

```go
func (rp *Renter) IsVerified() bool {
    return rp.VerificationStatus == VerificationStatusVerified
}

func (rp *Renter) IsActive() bool {
    return rp.Status == RenterStatusActive
}

func (rp *Renter) Verify(verifiedBy domain.ID, notes string) error { ... }
func (rp *Renter) Reject(rejectedBy domain.ID, reason string) error { ... }
```

---

## Frontend Implementation

### Renter Detail View

**File**: `frontend/maagi-ui/src/features/renters/views/RenterDetailView.vue`

The renter detail page displays three badges:
1. **Renter type** (individual, company, association, government)
2. **Renter status** (active, inactive, suspended, blacklisted, former)
3. **Verification status** (pending, verified, incomplete, rejected, expired)

Verification badge colors:
| Status | Badge Color |
|---|---|
| `verified` | Green with shield icon |
| `pending` | Yellow with clock icon |
| `incomplete` | Orange with warning icon |
| `rejected` | Red with warning icon |
| `expired` | Gray with warning icon |

A **Verify** button appears when:
- `verification_status` is not `verified`
- `status` is `active`

Clicking Verify calls `POST /rental/renters/{id}/verify` and updates the badge immediately.

### Renter Service

**File**: `frontend/maagi-ui/src/services/renterService.ts`

```typescript
async verifyRenter(id: string, notes?: string): Promise<RenterProfileResponse> {
    // POST /rental/renters/{id}/verify
}
```

---

## Lease Creation Wizard

### Status propagation

The lease creation wizard (4-step flow) propagates the lease status selected in Step 1 (Basic Info) through to submission. The status is not overridden based on renter presence.

### Renter pre-population

When navigating from a renter detail page via "New Lease", the `renterId` is passed as a route query parameter and auto-populated in Step 3 (Parties).

### Portal invite default

The "Send Portal Invite" option defaults to **No** (unchecked). Users must explicitly opt in.
