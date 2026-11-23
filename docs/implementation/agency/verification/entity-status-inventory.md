# Entity Status & Verification Inventory

**Created**: 2026-04-04
**Purpose**: Map all status and verification fields across Renter, Owner, and Property entities to identify overlaps, gaps, and harmonization opportunities.

---

## 1. Current State by Entity

### Renter — 4 status fields

| Field | Type | Values | Default | Purpose | Set by | API |
|-------|------|--------|---------|---------|--------|-----|
| `status` | string | `active`, `inactive`, `pending` | `active` | **Lifecycle** — is this renter record active in the system? | System on creation; agency deactivates departed tenants | Part of CRUD |
| `verification_status` | VerificationStatus | `pending`, `verified`, `rejected` | `pending` | **Profile vetting** — has the agency reviewed references, employment, eligibility? | Agency via `POST /renters/:id/verify` or `/reject` | `POST /rental/renters/:id/verify`, `POST /rental/renters/:id/reject` |
| `id_verification_status` | string | `pending`, `verified`, `rejected`, `expired` | `pending` | **Identity document** — has a government ID been submitted and validated? | Agency via `POST /renters/:id/identity/verify` or `/reject` | `POST /rental/renters/:id/identity/verify`, `POST /rental/renters/:id/identity/reject` |
| `invitation_status` | string | `none`, `pending`, `accepted`, `expired`, `cancelled` | `none` | **Portal access** — has the renter been invited to the self-service portal? | System when invitation sent; renter when accepted | `POST /rental/renters/:id/invite` |

**Domain file**: `internal/modules/rental/domain/renter.go`
**Identity fields**: `internal/modules/rental/domain/encrypted_renter_entities.go`

---

### Owner — 4 status fields

| Field | Type | Values | Default | Purpose | Set by | API |
|-------|------|--------|---------|---------|--------|-----|
| `status` | string | `active`, `inactive` | `active` | **Lifecycle** — is this owner record active? | System on creation; agency via activate/deactivate | Part of CRUD |
| `verification_status` | string | `pending`, `verified`, `rejected` | `pending` | **Profile vetting** — has the agency verified the owner's identity and legitimacy? | Agency via `POST /owners/:id/verify` or `/reject` | `POST /owners/:id/verify`, `POST /owners/:id/reject` |
| `id_verification_status` | string | `pending`, `verified`, `rejected`, `expired` | `pending` | **Identity document** — has a government ID been submitted and validated? | Agency via `POST /owners/:id/identity/verify` or `/reject` | `POST /owners/:id/identity/verify`, `POST /owners/:id/identity/reject` |
| `invitation_status` | string | `none`, `pending`, `accepted`, `expired` | `none` | **Portal access** — has the owner been invited to the owner portal? | System when invitation sent; owner when accepted | `POST /owners/:id/invite` |

**Domain file**: `internal/modules/owner/domain/owner.go`

---

### Property — 1 status field

| Field | Type | Values | Default | Purpose | Set by | API |
|-------|------|--------|---------|---------|--------|-----|
| `property_status` | PropertyStatus | `available`, `partially_rented`, `fully_rented`, `rented` (deprecated), `sold`, `under_construction`, `maintenance`, `terminated`, `inactive` | `available` | **Lifecycle + occupancy** — combines management status and rental occupancy into a single field | System (auto-calculated from unit occupancy for rental); agency for non-rental statuses | `PATCH /properties/:id/status` |

**Note**: Property has NO verification fields. No concept of "verified property" exists in the domain.

**Domain file**: `internal/modules/property/domain/property.go`

---

## 2. Comparison Matrix

| Concept | Renter | Owner | Property |
|---------|--------|-------|----------|
| **Lifecycle status** | `status` (`active`, `inactive`, `pending`) | `status` (`active`, `inactive`) | `property_status` (9 values) |
| **Profile verification** | `verification_status` (`pending`, `verified`, `rejected`) | `verification_status` (`pending`, `verified`, `rejected`) | None |
| **ID document verification** | `id_verification_status` (`pending`, `verified`, `rejected`, `expired`) | `id_verification_status` (`pending`, `verified`, `rejected`, `expired`) | N/A |
| **Portal invitation** | `invitation_status` (`none`, `pending`, `accepted`, `expired`, `cancelled`) | `invitation_status` (`none`, `pending`, `accepted`, `expired`) | N/A |

---

## 3. Inconsistencies

### 3.1 Resolved (2026-04-04)

| Issue | Resolution |
|-------|------------|
| Owner lacked `rejected` value for `verification_status` | Added `rejected` + `Reject()` domain method + `POST /owners/:id/reject` |
| No dedicated verification endpoint for owners | Added `POST /owners/:id/verify` and `/reject` with domain events |
| No ID verification for owners | Added `id_verification_status` field + `POST /owners/:id/identity/verify` and `/reject` |
| No list filter for verification statuses | Added `?verification_status=` and `?id_verification_status=` to both owner and renter list endpoints |
| API inconsistency between renter and owner verify | Both now follow identical pattern: `POST /:id/verify`, `POST /:id/reject`, `POST /:id/identity/verify`, `POST /:id/identity/reject` |

### 3.2 Remaining

| Gap | Entity | Impact |
|-----|--------|--------|
| No verification for properties | Property | Cannot mark a property as "agency-verified" (address confirmed, photos validated, etc.) — defer to future if needed |
| Renter `status` has 3 values (`pending`); owner has 2 | Both | Minor inconsistency — `pending` on owner can be added if workflow requires it |

---

## 4. Harmonization Proposal

### Option A: Minimal — Fix naming and add missing filters (Low effort)

Keep the current structure but:

1. **Add list filters** for both entities:
   - `GET /owners?verification_status=pending`
   - `GET /rental/renters?verification_status=pending`
   - `GET /rental/renters?id_verification_status=pending`

2. **Add dedicated owner verification endpoint**:
   - `POST /owners/:id/verify` (mirrors renter pattern)
   - `POST /owners/:id/reject` with `rejected` as new valid value

3. **Add `pending` to owner `status`** for consistency with renter lifecycle

### Option B: Harmonize — Unified verification model (Medium effort)

Standardize all entities on a common verification pattern:

```
Entity
├── status                  (lifecycle: pending → active → inactive)
├── verification_status     (agency vetting: pending → verified / rejected)
├── id_verification_status  (ID document: pending → verified / rejected / expired)  [optional per entity]
└── invitation_status       (portal access: none → pending → accepted / expired)    [optional per entity]
```

Changes required:

| Entity | Change |
|--------|--------|
| **Owner** | Add `rejected` to `verification_status`. Add `pending` to `status`. Add dedicated `POST /owners/:id/verify` and `/reject` endpoints. |
| **Owner** | Optionally add `id_verification_status` if government ID checks are needed for owners. |
| **Property** | Optionally add `verification_status` (`pending`, `verified`) if agency needs to mark properties as inspected/confirmed. |
| **Renter** | No changes needed — already has the most complete model. |

### Option C: Full — Unified verification service (High effort)

Extract verification into a shared domain service that all entities use:

```go
type VerifiableEntity interface {
    GetVerificationStatus() VerificationStatus
    Verify(verifierID ID) error
    Reject(verifierID ID, reason string) error
}
```

This would centralize verification logic, audit trails, and events. Likely overkill for current needs.

---

## 5. Recommendation

**Option A (Minimal)** — IMPLEMENTED (2026-04-04):
- [x] List filters: `GET /owners?verification_status=pending&id_verification_status=pending`
- [x] List filters: `GET /rental/renters?verification_status=pending&id_verification_status=pending`
- [x] Dedicated `POST /owners/:id/verify` and `POST /owners/:id/reject` endpoints
- [x] Added `rejected` as valid value for owner `verification_status`
- [x] Domain events: `OwnerRejectedEvent`

**Option B (Harmonize)** — IMPLEMENTED (2026-04-04):
- [x] Added `id_verification_status` column to `owner.owners` (migration `20260404000002`)
- [x] Domain field + methods: `VerifyIdentity()`, `RejectIdentity()` on Owner entity
- [x] Domain events: `OwnerIdentityVerifiedEvent`, `OwnerIdentityRejectedEvent`
- [x] Endpoints: `POST /owners/:id/identity/verify` and `POST /owners/:id/identity/reject`
- [x] DTO updated: `OwnerResponse` includes `id_verification_status`
- [x] Service facade: `VerifyOwner`, `RejectOwner`, `VerifyOwnerIdentity`, `RejectOwnerIdentity`

### New Owner Endpoints

| Method | Path | Purpose |
|--------|------|---------|
| `POST` | `/owners/:id/verify` | Agency verifies owner profile |
| `POST` | `/owners/:id/reject` | Agency rejects owner profile |
| `POST` | `/owners/:id/identity/verify` | Agency verifies owner government ID |
| `POST` | `/owners/:id/identity/reject` | Agency rejects owner government ID |

### New List Filters

| Endpoint | New Params |
|----------|-----------|
| `GET /owners` | `?verification_status=pending&id_verification_status=pending` |
| `GET /rental/renters` | `?verification_status=pending&id_verification_status=pending` |

---

## 6. Typical Lifecycle Flows

### Renter onboarding

```
                        status    verification    id_verification    invitation
                        ──────    ────────────    ───────────────    ──────────
Agency creates renter    active    pending         pending            none
Agency reviews profile   active    verified        pending            none
Renter uploads ID        active    verified        pending            none
Agency validates ID      active    verified        verified           none
Agency sends invite      active    verified        verified           pending
Renter accepts invite    active    verified        verified           accepted
Renter departs           inactive  verified        verified           accepted
```

### Owner onboarding

```
                        status    verification    id_verification    invitation
                        ──────    ────────────    ───────────────    ──────────
Agency creates owner     active    pending         pending            none
Agency reviews profile   active    verified        pending            none
Owner submits ID         active    verified        pending            none
Agency validates ID      active    verified        verified           none
Agency sends invite      active    verified        verified           pending
Owner accepts invite     active    verified        verified           accepted
Owner leaves agency      inactive  verified        verified           accepted
```

### Property lifecycle

```
                              property_status
                              ───────────────
Agency adds property           available
Lease signed for some units    partially_rented
All units occupied             fully_rented
Tenant moves out               partially_rented / available
Major renovation               maintenance
Property sold                  sold
Contract terminated            terminated
Soft delete                    inactive
```
