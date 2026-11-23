# Lease & Renter API Reference and Lifecycle Guide

**Date**: February 25, 2026
**Author**: Claude Code
**Status**: Reference
**Version**: 1.0

## Overview

This document covers the complete API payloads for creating renters and leases, the lease and unit status lifecycles, and the event-driven coordination between them.

---

## 1. Creating a Renter

### Endpoint

```
POST /api/v1/rental/renters
```

### Sample Payload — Individual Renter

```json
{
  "renter_type": "individual",
  "first_name": "Amadou",
  "last_name": "Diallo",
  "email": "amadou.diallo@example.com",
  "phone": "+221771234567",
  "secondary_phone": "+221771234568",
  "date_of_birth": "1990-05-15T00:00:00Z"
}
```

### Sample Payload — Company Renter

```json
{
  "renter_type": "company",
  "company_name": "Senegal Tech Solutions SARL",
  "registration_number": "SN12345678901234",
  "contact_person_name": "Moussa Diop",
  "email": "info@sentech.sn",
  "phone": "+221338001234"
}
```

### Field Reference

| Field | Type | Required | Default | Description |
|---|---|---|---|---|
| `user_id` | UUID | No | null | Link to existing user account; omit for standalone renter |
| `renter_type` | string | No | `individual` | `individual`, `company`, `association`, `government` |
| `first_name` | string | Yes (individual) | — | Required only for individual type |
| `last_name` | string | Yes (individual) | — | Required only for individual type |
| `company_name` | string | Yes (company types) | — | Required for company, association, government |
| `registration_number` | string | No | — | NINEA or equivalent company registration |
| `contact_person_name` | string | No | — | Contact person for company types |
| `email` | string | Yes | — | Must be unique per tenant; valid email format |
| `phone` | string | Yes | — | Must be unique per tenant; `+XXXXXXXXXXXX` or 8-10 local digits |
| `secondary_phone` | string | No | — | Alternative phone number |
| `date_of_birth` | ISO 8601 | No | — | For individual renters only |

### Validation Rules

- **Email uniqueness**: Per tenant. Returns `409 Conflict` if duplicate.
- **Phone uniqueness**: Per tenant. Returns `409 Conflict` if duplicate.
- **User ID uniqueness**: If provided, no renter profile can already exist for that user.
- **Email format**: `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
- **Phone format**: `^\+[0-9]{10,15}$|^[0-9]{8,10}$`

### Initial Renter State

| Field | Value |
|---|---|
| Status | `active` |
| Verification Status | `pending` |
| Invitation Status | `accepted` (if user_id provided), `none` (otherwise) |
| Renter Code | Auto-generated |

---

## 2. Creating a Lease with a Renter

### Endpoint

```
POST /api/v1/rental/leases
```

### Sample Payload — Minimal (Essentials Only)

```json
{
  "unit_id": "550e8400-e29b-41d4-a716-446655440001",
  "property_id": "550e8400-e29b-41d4-a716-446655440000",
  "renter_id": "550e8400-e29b-41d4-a716-446655440003",
  "monthly_rent": {
    "amount": 50000000,
    "currency": "XOF"
  },
  "security_deposit": {
    "amount": 100000000,
    "currency": "XOF"
  },
  "start_date": "2026-03-01T00:00:00Z",
  "end_date": "2027-02-28T00:00:00Z"
}
```

### Sample Payload — Full (With Lease Terms, Conditions, and Fees)

```json
{
  "unit_id": "550e8400-e29b-41d4-a716-446655440001",
  "property_id": "550e8400-e29b-41d4-a716-446655440000",
  "engagement_id": "550e8400-e29b-41d4-a716-446655440002",
  "renter_id": "550e8400-e29b-41d4-a716-446655440003",
  "monthly_rent": {
    "amount": 50000000,
    "currency": "XOF"
  },
  "security_deposit": {
    "amount": 100000000,
    "currency": "XOF"
  },
  "start_date": "2026-03-01T00:00:00Z",
  "end_date": "2027-02-28T00:00:00Z",
  "status": "draft",
  "lease_terms": {
    "payment_day": 5,
    "payment_frequency": "monthly",
    "grace_period_days": 5,
    "late_fee_grace_days": 5,
    "late_fee_percentage": 200,
    "renewable": true,
    "auto_renewal": false,
    "renewal_notice_period": 30,
    "termination_notice_days": 30,
    "early_termination_allowed": true,
    "security_deposit_refundable": true,
    "pets_allowed": false,
    "smoking_allowed": false,
    "max_occupants": 4,
    "sublet_allowed": false,
    "move_in_inspection_required": true,
    "move_out_inspection_required": true
  },
  "rental_conditions": {
    "parking_included": true,
    "parking_spaces": 1,
    "fees": {
      "one_time_fees": [
        {
          "id": "cleaning-fee",
          "name": "Cleaning Fee",
          "amount": { "amount": 5000000, "currency": "XOF" },
          "fee_type": "one_time",
          "refundable": false,
          "mandatory": true
        },
        {
          "id": "key-deposit",
          "name": "Key Deposit",
          "amount": { "amount": 2000000, "currency": "XOF" },
          "fee_type": "one_time",
          "refundable": true,
          "mandatory": true
        }
      ],
      "recurring_fees": [
        {
          "id": "maintenance-fee",
          "name": "Maintenance Fee",
          "amount": { "amount": 2500000, "currency": "XOF" },
          "fee_type": "recurring",
          "frequency": "monthly",
          "mandatory": true
        }
      ]
    }
  }
}
```

### Top-Level Fields

| Field | Type | Required | Default | Description |
|---|---|---|---|---|
| `unit_id` | UUID | **Yes** | — | Specific unit within property |
| `property_id` | UUID | No | Derived from unit | Property ID |
| `renter_id` | UUID | No (draft), **Yes** (other) | — | Must exist and be verified for non-draft |
| `engagement_id` | UUID | No | — | Links to a rental service engagement |
| `monthly_rent` | Money | **Yes** | — | `{amount, currency}` in minor units |
| `security_deposit` | Money | **Yes** | — | `{amount, currency}` in minor units |
| `start_date` | ISO 8601 | **Yes** | — | Lease start |
| `end_date` | ISO 8601 | **Yes** | — | Must be after start_date |
| `status` | string | No | `draft` | draft, pending, active, terminated, expired, renewed, cancelled |
| `lease_terms` | object | No | Defaults applied | Payment terms, renewal, property use rules |
| `rental_conditions` | object | No | Defaults applied | Amenities, fees, parking, pets |

### `lease_terms` Fields

| Field | Type | Default | Description |
|---|---|---|---|
| `payment_day` | int | 1 | Day of month rent is due (1-31) |
| `payment_frequency` | string | `monthly` | monthly, quarterly, annually |
| `grace_period_days` | int | 5 | Days before rent is considered late |
| `late_fee_grace_days` | int | 5 | Days before late fee is applied |
| `late_fee_percentage` | int | 200 | Late fee as basis points (200 = 2%) |
| `late_fee_amount` | Money | null | Fixed late fee (alternative to percentage) |
| `renewable` | bool | true | Can the lease be renewed |
| `auto_renewal` | bool | false | Auto-renew at expiry |
| `renewal_notice_period` | int | 30 | Days notice required for renewal |
| `rent_increase_on_renewal` | int | null | Percentage increase on renewal |
| `security_deposit_refundable` | bool | true | Is deposit refundable |
| `security_deposit_interest` | bool | false | Does deposit earn interest |
| `pets_allowed` | bool | false | |
| `smoking_allowed` | bool | false | |
| `max_occupants` | int | 4 | |
| `sublet_allowed` | bool | false | |
| `business_use_allowed` | bool | false | |
| `early_termination_allowed` | bool | true | |
| `early_termination_fee` | Money | null | Fee for early termination |
| `termination_notice_days` | int | 30 | Days notice to terminate |
| `move_in_inspection_required` | bool | true | |
| `move_out_inspection_required` | bool | true | |
| `property_condition_report_required` | bool | true | |
| `tenant_responsibilities` | []string | [] | |
| `utilities_included` | []string | [] | |
| `special_conditions` | []string | [] | |
| `required_insurance` | []string | [] | |
| `compliance_requirements` | []string | [] | |

### One-Time Fee Fields

| Field | Type | Required | Description |
|---|---|---|---|
| `id` | string | Yes | Unique fee identifier |
| `name` | string | Yes | Display name |
| `description` | string | No | Details |
| `amount` | Money | Yes | `{amount, currency}` |
| `fee_type` | string | Yes | `one_time` |
| `refundable` | bool | No | Is the fee refundable |
| `mandatory` | bool | No | Is it required |
| `tax_exempt` | bool | No | Tax exempt |

### Recurring Fee Fields

| Field | Type | Required | Description |
|---|---|---|---|
| `id` | string | Yes | Unique fee identifier |
| `name` | string | Yes | Display name |
| `description` | string | No | Details |
| `amount` | Money | Yes | `{amount, currency}` |
| `fee_type` | string | Yes | `recurring` |
| `frequency` | string | Yes | `monthly`, `quarterly`, `annually` |
| `refundable` | bool | No | Is the fee refundable |
| `mandatory` | bool | No | Is it required |
| `tax_exempt` | bool | No | Tax exempt |

---

## 3. Bulk Import — Lease Onboarding (Renter + Lease)

### Endpoint

```
POST /api/v1/import/bulk
```

Upload CSV with `entity_type: lease_onboarding`.

### Sample CSV

```csv
property_code,unit_number,renter_type,renter_first_name,renter_last_name,company_name,registration_number,contact_person_name,renter_email,renter_phone,monthly_rent,security_deposit,currency,start_date,end_date,payment_day,one_time_fees,recurring_fees
ABC12-XY345-K,A101,individual,Amadou,Diallo,,,,,+221771234567,50000000,100000000,XOF,2024-01-01,2024-12-31,1,Application Fee:5000000:false;Key Deposit:2000000:true,Maintenance:2500000:monthly
DEF45-AB678-L,,individual,Fatou,Sow,,,,fatou.sow@example.com,+221769876543,35000000,70000000,XOF,2024-02-01,2025-01-31,5,,
GHI23-CD456-N,B201,company,,,Senegal Tech SARL,SN12345678901234,Moussa Diop,info@sentech.sn,+221338001234,80000000,160000000,XOF,2024-04-01,2026-03-31,5,Legal Fee:10000000:false,Maintenance:5000000:monthly;Security:3000000:monthly
```

### CSV Field Reference

#### Property Identification

| Column | Required | Notes |
|---|---|---|
| `property_code` | Yes* | Either `property_code` or `property_id` (UUID) |
| `property_id` | Yes* | Alternative to property_code |
| `unit_number` | No | For multi-unit properties (e.g., "A101") |

#### Renter Fields

| Column | Required | Default | Notes |
|---|---|---|---|
| `renter_type` | No | `individual` | individual, company, association, government |
| `renter_first_name` | Yes (individual) | — | Note the `renter_` prefix vs direct API |
| `renter_last_name` | Yes (individual) | — | |
| `company_name` | Yes (company types) | — | |
| `registration_number` | No | — | Company registration (NINEA) |
| `contact_person_name` | No | — | |
| `renter_email` | No | Auto-generated | `{phone}@imported.local` if empty |
| `renter_phone` | **Yes** | — | Always required |

#### Lease Terms

| Column | Required | Default | Notes |
|---|---|---|---|
| `monthly_rent` | **Yes** | — | Minor units (50000000 = 500,000 XOF) |
| `security_deposit` | No | 0 | Minor units |
| `currency` | No | `XOF` | |
| `start_date` | **Yes** | — | Format: YYYY-MM-DD |
| `end_date` | **Yes** | — | Format: YYYY-MM-DD |
| `payment_day` | No | 1 | Day of month (1-28) |
| `one_time_fees` | No | — | `name:amount:refundable` separated by `;` |
| `recurring_fees` | No | — | `name:amount:frequency` separated by `;` |

### Key Behaviors

- **Renter dedup**: If email or phone already exists, the lease is attached to the existing renter.
- **No user account**: Imported renters have `user_id = NULL`.
- **Fee format**: One-time: `Application Fee:5000000:false`. Recurring: `Maintenance:2500000:monthly`. Multiple fees separated by `;`.

---

## 4. Lease Party Management (Co-Renters and Transfers)

### Add a Party

```
POST /api/v1/rental/leases/{lease_id}/parties
```

```json
{
  "renter_id": "550e8400-e29b-41d4-a716-446655440004",
  "role": "co_renter",
  "responsible_share": 50,
  "notes": "Roommate, equal responsibility"
}
```

### Party Field Reference

| Field | Type | Required | Description |
|---|---|---|---|
| `renter_id` | UUID | **Yes** | Renter to add |
| `role` | string | **Yes** | See roles below |
| `responsible_share` | int | No | Rent responsibility percentage (0-100) |
| `notes` | string | No | |

### Party Roles

| Role | Description |
|---|---|
| `primary_renter` | Main responsible party |
| `co_renter` | Joint tenant with equal responsibility |
| `occupant` | Lives there but not financially on lease |
| `guarantor` | Financial guarantor |
| `cosigner` | Co-signs but doesn't live there |
| `authorized_agent` | Can act on behalf of primary |

### All Party Endpoints

| Method | Endpoint | Description |
|---|---|---|
| `POST` | `/api/v1/rental/leases/{id}/parties` | Add a party |
| `GET` | `/api/v1/rental/leases/{id}/parties` | List all parties |
| `PATCH` | `/api/v1/rental/leases/{id}/parties/{partyId}` | Update role, share, signing status |
| `DELETE` | `/api/v1/rental/leases/{id}/parties/{partyId}?reason=...` | Remove party (soft delete) |

### Transferring a Lease to a Different Renter

There is no single "transfer lease" endpoint. The `renter_id` on a lease cannot be directly updated via `PATCH /leases/{id}`. Instead, use the multi-party system:

**Step 1 — Add new renter as primary:**

```
POST /api/v1/rental/leases/{lease_id}/parties
```
```json
{
  "renter_id": "new-renter-uuid",
  "role": "primary_renter",
  "responsible_share": 100
}
```

**Step 2 — Demote old renter (if keeping on lease):**

```
PATCH /api/v1/rental/leases/{lease_id}/parties/{old_party_id}
```
```json
{
  "role": "co_renter",
  "responsible_share": 0
}
```

**Step 3 — Or remove old renter entirely:**

```
DELETE /api/v1/rental/leases/{lease_id}/parties/{old_party_id}?reason=lease_transferred
```

---

## 5. Lease Status Lifecycle

### Status Values

| Status | Description |
|---|---|
| `draft` | Lease is being prepared, not yet signed |
| `pending` | Lease is signed, awaiting activation |
| `active` | Lease is in effect |
| `expired` | Lease reached its end date |
| `terminated` | Lease ended early |
| `renewed` | Lease was renewed (linked to new lease) |
| `cancelled` | Lease cancelled before activation |

### Valid Transitions

```
draft       --> pending      (via Sign)
draft       --> cancelled    (via Cancel)
pending     --> active       (via Activate)
pending     --> cancelled    (via Cancel)
active      --> expired      (automatic at end_date)
active      --> terminated   (via Terminate)
active      --> renewed      (via Renew)
expired     --> renewed      (via Renew)
terminated  --> (terminal)
cancelled   --> (terminal)
```

### Transition Methods

| Method | From | To | Requirements | Side Effects |
|---|---|---|---|---|
| `Sign(signedBy, contractURL)` | draft | pending | Renter or primary party required | Sets `SignedDate`, `SignedContractURL` |
| `Activate(activatedBy)` | pending | active | Must be signed, within lease dates | Sets `MoveInDate`, publishes `LeaseActivatedEvent` |
| `Terminate(by, reason, date, noticeDays)` | active | terminated | Reason required, date not in past | Sets `TerminationDate`, `MoveOutDate`, publishes `LeaseTerminatedEvent` |
| `Renew(by, newLeaseID, newEndDate)` | active/expired | renewed | Must be renewable per terms | Links to new lease via `RenewedToLeaseID`, publishes `LeaseRenewedEvent` |
| `Cancel(by, reason)` | draft/pending | cancelled | — | Sets `TerminationDate`, `TerminationReason` |

### Signing Workflow

1. Lease created in `draft` status
2. Staff calls `Sign()` with the signed contract URL
3. Lease moves to `pending`
4. `AllPartiesSigned()` checks if all financially responsible parties have signed
5. Once ready, `Activate()` moves lease to `active`

---

## 6. Unit Status Lifecycle

### Status Values

| Status | Description |
|---|---|
| `available` | Unit is available for rent |
| `rented` | Unit is occupied by an active lease |
| `owner_occupied` | Unit is occupied by the owner |
| `reserved` | Unit is held for a pending lease |
| `maintenance` | Unit is under maintenance |
| `renovation` | Unit is under renovation |
| `inactive` | Unit is deactivated |

### Valid Transitions

```
available       --> rented           (via MarkOccupied when lease activates)
available       --> reserved         (via Reserve for pending lease)
available       --> maintenance      (via MarkUnderMaintenance)
available       --> owner_occupied   (via MarkAsOwnerOccupied)
reserved        --> rented           (via MarkOccupied when lease activates)
reserved        --> available        (via CancelReservation)
rented          --> available        (via Vacate when lease terminates/expires)
maintenance     --> available        (via MarkAsAvailable)
renovation      --> available        (via MarkAsAvailable)
owner_occupied  --> available        (via MarkAsAvailable)
```

### Transition Methods

| Method | From | To | Side Effects |
|---|---|---|---|
| `MarkOccupied(leaseID, by)` | available / reserved | rented | Publishes `UnitOccupiedEvent`, `UnitStatusChangedEvent` |
| `Vacate(leaseID, by)` | rented | available | Publishes `UnitVacatedEvent`, `UnitStatusChangedEvent` |
| `Reserve(leaseID, by)` | available | reserved | Publishes `UnitStatusChangedEvent` |
| `CancelReservation(leaseID, by)` | reserved | available | Publishes `UnitStatusChangedEvent` |
| `MarkUnderMaintenance()` | any | maintenance | |
| `MarkAsAvailable()` | any | available | |
| `MarkAsOwnerOccupied()` | any | owner_occupied | |

---

## 7. Lease-Unit Coordination (Event-Driven)

The lease and unit aggregates are coordinated via domain events through the `UnitStatusEventHandler`. There is no direct dependency between them.

### What Happens at Each Lease Transition

| Lease Transition | Lease Status | Unit Status | Trigger |
|---|---|---|---|
| **Create** (draft) | `draft` | No change (stays `available`) | — |
| **Sign** (draft -> pending) | `pending` | No change | `LeaseSignedEvent` |
| **Activate** (pending -> active) | `active` | `available` -> `rented` | `LeaseActivatedEvent` triggers `unit.MarkOccupied()` |
| **Terminate** (active -> terminated) | `terminated` | `rented` -> `available` | `LeaseTerminatedEvent` triggers `unit.Vacate()` |
| **Expire** (active -> expired) | `expired` | `rented` -> `available` | Expiry event triggers `unit.Vacate()` |
| **Renew** (active -> renewed) | `renewed` | No direct change | New lease activation handles unit |
| **Cancel** (draft/pending -> cancelled) | `cancelled` | No change (was never occupied) | — |

### Coordination Flow (Activation Example)

```
1. Service calls lease.Activate(activatedBy)
2. Lease validates: signed, within dates, pending status
3. Lease sets MoveInDate, status -> active
4. Lease publishes LeaseActivatedEvent { lease_id, unit_id, renter_ids }
5. UnitStatusEventHandler receives event
6. Handler calls unit.MarkOccupied(leaseID, activatedBy)
7. Unit validates: must be available or reserved
8. Unit sets status -> rented
9. Unit publishes UnitOccupiedEvent, UnitStatusChangedEvent
```

### Coordination Flow (Termination Example)

```
1. Service calls lease.Terminate(by, reason, date, noticeDays)
2. Lease validates: active, reason provided, date valid
3. Lease sets TerminationDate, MoveOutDate, status -> terminated
4. Lease publishes LeaseTerminatedEvent { lease_id, unit_id, renter_ids }
5. UnitStatusEventHandler receives event
6. Handler calls unit.Vacate(leaseID, terminatedBy)
7. Unit validates: must be rented
8. Unit sets status -> available
9. Unit publishes UnitVacatedEvent, UnitStatusChangedEvent
```

### Idempotency

Event handlers use the **Inbox Pattern** (`inbox.ProcessIdempotent()`) to ensure unit status updates are applied exactly once per event.

---

## 8. All Renter Creation Paths (Summary)

| Path | User Account | Auto-Verified | Email Required | Use Case |
|---|---|---|---|---|
| Direct API (`POST /rental/renters`) | Optional | No | Yes | Manual creation by staff |
| Bulk CSV Import (type: `renters`) | No (null) | No | No (auto-generated) | Mass import |
| Lease Onboarding (type: `lease_onboarding`) | No (null) | No | No (auto-generated) | Import existing leases + renters |
| Prospect Conversion | Yes | Yes | Yes (from prospect) | Approved applicant becomes renter |
| Portal Invitation | No initially, linked on accept | No | Yes | Self-service onboarding |

---

## 9. Adding a Renter to a Draft Lease and Activating It

### Overview

Draft leases can be created without a renter (`renter_id = null`). There is **no** `SetRenterID()` method or `renter_id` field on `UpdateLeaseRequest`. Instead, renters are assigned via the **lease party system**. The lease status does NOT change when a renter is added — explicit Sign and Activate transitions are required.

Two renter models coexist on the Lease entity:
- **Legacy**: `Lease.RenterID` — a single denormalized UUID, set only at creation time via `NewLease()`.
- **Modern**: `Lease.Parties[]` — multi-party via the `rental.lease_parties` table, managed through the party API.

These are **NOT** automatically synchronized. A renter added via `AddLeaseParty` will NOT update `Lease.RenterID`.

### Step 1 — Create Draft Lease (No Renter)

```
POST /api/v1/rental/leases
```

```json
{
  "unit_id": "550e8400-e29b-41d4-a716-446655440001",
  "property_id": "550e8400-e29b-41d4-a716-446655440000",
  "monthly_rent": { "amount": 50000000, "currency": "XOF" },
  "security_deposit": { "amount": 100000000, "currency": "XOF" },
  "start_date": "2026-04-01T00:00:00Z",
  "end_date": "2027-03-31T00:00:00Z"
}
```

- `renter_id` is omitted — the lease is created in `draft` status with `renter_id = null`.
- The unit status does NOT change (stays `available`).

### Step 2 — Add Primary Renter to the Draft Lease

```
POST /api/v1/rental/leases/{lease_id}/parties
```

```json
{
  "renter_id": "550e8400-e29b-41d4-a716-446655440003",
  "role": "primary_renter",
  "responsible_share": 100,
  "notes": "Primary tenant assigned during lease preparation"
}
```

**Request fields:**

| Field | Type | Required | Description |
|---|---|---|---|
| `renter_id` | UUID | **Yes** | Must be an existing renter in the same tenant |
| `role` | string | **Yes** | `primary_renter`, `co_renter`, `occupant`, `guarantor`, `cosigner`, `authorized_agent` |
| `responsible_share` | int | No | Percentage of financial responsibility (0-100). Defaults to 100 for primary_renter |
| `notes` | string | No | Free text notes |

**Response** (`201 Created`):

```json
{
  "status": "success",
  "data": {
    "id": "a1b2c3d4-...",
    "lease_id": "550e8400-...",
    "renter_id": "550e8400-e29b-41d4-a716-446655440003",
    "role": "primary_renter",
    "responsible_share": 100,
    "is_active": true,
    "has_signed": false,
    "notes": "Primary tenant assigned during lease preparation",
    "created_at": "2026-03-03T10:00:00Z"
  }
}
```

**Error responses:**

| Status | Code | When |
|---|---|---|
| `404` | Lease not found | Invalid `lease_id` or wrong tenant |
| `409` | Renter is already a party | Same renter already added to this lease |
| `400` | Invalid party role | Unrecognized role string |
| `403` | Unauthorized | User lacks permission to modify this lease |

**After this step**: Lease status remains `draft`. No events are published. No unit status change.

### Step 3 — Sign the Lease

```
POST /api/v1/rental/leases/{lease_id}/sign
```

```json
{
  "signed_contract_url": "https://storage.example.com/contracts/lease-550e8400-signed.pdf"
}
```

**Request fields:**

| Field | Type | Required | Description |
|---|---|---|---|
| `signed_contract_url` | string | **Yes** | URL to the signed contract document (PDF) |

**What happens:**
1. Domain method `lease.Sign(signedBy, signedContractURL)` is called.
2. Validates lease is in `draft` or `pending` status.
3. Sets `SignedDate` to current time, stores contract URL.
4. Status transitions: `draft` → `pending`.
5. Lease is saved to the database.

**After this step**: Lease status is `pending`. No unit status change. No cross-module events are published yet.

### Step 4 — Activate the Lease

```
POST /api/v1/rental/leases/{lease_id}/activate
```

**No request body required.** The endpoint uses the authenticated user's ID as `activatedBy`.

**Preconditions (all must be true):**

| Condition | Error if not met |
|---|---|
| Lease status is `pending` | "Cannot activate lease with status {status}" |
| `SignedDate` is not null | "Lease must be signed before activation" |
| Current date ≥ `start_date` | "Cannot activate lease before start date" |
| Current date ≤ `end_date` | "Cannot activate expired lease" |

**What happens (synchronous, in `LeaseService.ActivateLease`):**

1. Domain method `lease.Activate(activatedBy)` is called.
2. Status transitions: `pending` → `active`.
3. `MoveInDate` is set to current time if not already set.
4. Lease is saved to the database.
5. **Unit status update** (direct call, NOT event-driven):
   - Looks up the unit via `unitRepo.FindByID(lease.UnitID)`.
   - Calls `unit.MarkOccupied(leaseID, activatedBy)`.
   - Unit transitions: `available` or `reserved` → `rented`.
   - Unit publishes `UnitOccupiedEvent` and `UnitStatusChangedEvent`.
6. **KPI tracker** notified for real-time dashboard updates.

**What happens (via `LeaseServiceWithIntegration` wrapper):**

After the core activation, the integration service (`NotifyLeaseActivated`) performs:
- **Property status update**: `property.ChangePropertyStatus(propertyID, "rented")`.
- **Rent payment schedule creation**: Generates the initial payment schedule entries.

**Error responses:**

| Status | Code | When |
|---|---|---|
| `404` | Lease not found | Invalid `lease_id` or wrong tenant |
| `400` | Cannot activate | Preconditions not met (not signed, wrong status, date issues) |
| `500` | Internal error | Database save failure |

### Event-Driven vs. Direct: Clarification

The activation flow uses a **hybrid approach**:

| Action | Mechanism | Details |
|---|---|---|
| Unit → `rented` | **Direct call** | `LeaseService.ActivateLease` calls `unit.MarkOccupied()` directly (lines 525-538 of `lease_service.go`) |
| Property → `rented` | **Direct call** | `LeaseServiceWithIntegration` calls `propertyService.ChangePropertyStatus()` via integration service |
| Payment schedule creation | **Direct call** | `NotifyLeaseActivated` calls `createRentPaymentSchedule()` |
| Renter status → `active` | **Event-driven** | `RenterStatusEventHandler.HandleLeaseActivated` listens for `rental.lease.activated` event, updates renter status via inbox pattern |
| Portal invite email | **Event-driven** | `PortalInviteEventHandler.HandleLeaseActivated` listens for `rental.lease.activated` event, sends portal invite if `SendPortalInvite` is true and renter has no user account |

> **Note**: The domain entity has `TODO: Publish LeaseActivatedEvent in application service layer` comments, indicating the event publishing infrastructure is still being finalized. The event handlers are wired but depend on the event being published through the outbox/NATS pipeline.

### Complete Flow Diagram

```
1. POST /leases                          → status: draft,    unit: available
2. POST /leases/{id}/parties             → status: draft,    unit: available    (renter added)
3. POST /leases/{id}/sign                → status: pending,  unit: available
4. POST /leases/{id}/activate            → status: active,   unit: rented
   ├── [direct]  unit.MarkOccupied()        → unit: rented
   ├── [direct]  property.ChangeStatus()    → property: rented
   ├── [direct]  createRentPaymentSchedule()
   ├── [event]   RenterStatusHandler        → renter: active
   └── [event]   PortalInviteHandler        → sends invite email (if enabled)
```

---

## 10. Domain Events Reference

### Lease Events

| Event | Trigger | Key Payload |
|---|---|---|
| `LeaseCreatedEvent` | `NewLease()` | lease_id, property_id, unit_id, renter_ids |
| `LeaseSignedEvent` | `lease.Sign()` | lease_id, signed_by, signed_at |
| `LeaseActivatedEvent` | `lease.Activate()` | lease_id, unit_id, renter_ids, activated_by |
| `LeaseTerminatedEvent` | `lease.Terminate()` | lease_id, unit_id, renter_ids, terminated_by |
| `LeaseRenewedEvent` | `lease.Renew()` | original_lease_id, new_lease_id, renewed_by |

### Unit Events

| Event | Trigger | Key Payload |
|---|---|---|
| `UnitOccupiedEvent` | `unit.MarkOccupied()` | unit_id, property_id, lease_id |
| `UnitVacatedEvent` | `unit.Vacate()` | unit_id, property_id, lease_id |
| `UnitStatusChangedEvent` | Any status change | unit_id, old_status, new_status, reason, lease_id |
