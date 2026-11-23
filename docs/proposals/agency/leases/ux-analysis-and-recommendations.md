# Lease & Renter UX Analysis and Recommendations

**Date**: February 26, 2026
**Author**: Claude Code
**Status**: Analysis
**Version**: 1.0

---

## Overview

This document is a comprehensive UX analysis of the lease and renter management workflows across the backend API, agency-facing frontend, and renter portal. It identifies gaps, friction points, and actionable recommendations prioritized by impact.

---

## 1. Critical Issues (Blocks Functionality)

### 1.1 Invitation Routes Not Registered in Backend

The handlers for sending, resending, cancelling, validating, and accepting renter portal invitations all exist in `renter_handler.go` (lines 1414-1656) but are **never registered** in `rental_routes.go`. The frontend invitation acceptance view is fully implemented, and the backend service layer is complete — they're just not wired together.

**Impact**: The entire renter portal onboarding flow is broken. Staff cannot invite renters to create portal accounts.

**Missing route registrations** (in `internal/modules/rental/presentation/routes/rental_routes.go`):
```go
// Protected (require auth):
renters.POST("/:id/invite", handler.SendRenterInvitation)
renters.POST("/:id/invite/resend", handler.ResendRenterInvitation)
renters.DELETE("/:id/invite", handler.CancelRenterInvitation)

// Public (no auth, outside auth group):
publicAPI.GET("/rental/invitations/:token/validate", handler.ValidateRenterInvitation)
publicAPI.POST("/rental/invitations/:token/accept", handler.AcceptRenterInvitation)
```

**Fix effort**: ~10 minutes (5 lines of route registration).

---

### 1.2 No Invitation Management UI on Admin Side

Even once routes are registered, there is no button or action in the renter list view or renter detail view for staff to send, resend, or cancel portal invitations. The invitation status is not displayed on renter cards or the detail view.

**Impact**: Staff have no way to onboard renters to the self-service portal.

**Recommendation**: Add a "Send Portal Invite" action to the renter detail view's more-menu. Show invitation status as a badge (none / pending / accepted / expired / cancelled) on the renter list and detail views.

---

### 1.3 No Lease Fee Management UI

The domain model and API fully support one-time fees (cleaning fee, key deposit) and recurring fees (maintenance, garbage collection) with detailed attributes (refundable, mandatory, tax-exempt, frequency). However, neither the lease creation wizard nor the lease detail view exposes a form for configuring fees.

**Impact**: Agencies cannot add or manage lease fees through the UI. All fees must be set via bulk import or direct API calls.

**Recommendation**: Add a "Fees" step or section to the lease creation wizard (`LeaseCreationWizard.vue`) with add/remove controls for one-time and recurring fees.

---

### 1.4 No Lease Party Visibility After Creation

Co-renters, guarantors, and cosigners can be added during lease creation via `LeasePartiesForm.vue`, but the lease detail view does not display current parties. Staff cannot see who is on a lease or modify parties (add, remove, change role/share) after creation.

**Impact**: No visibility into multi-party leases. Cannot manage co-renter changes, add guarantors after the fact, or handle lease transfers.

**Recommendation**: Add a "Parties" tab or section to the lease detail view showing all active parties with their roles, responsibility shares, and signing status. Include add/edit/remove actions.

---

### 1.5 Unit View Doesn't Show Current Tenant

`PropertyUnitsTab.vue` displays unit number, status, type, floor, bedrooms, area, and market rent — but not which renter occupies it. Staff must navigate to the leases tab or search elsewhere to find who lives in a specific unit.

**Impact**: Extremely common lookup (which tenant is in unit X?) requires unnecessary navigation. This is a daily task for property managers.

**Recommendation**: Add a "Current Tenant" column to the unit list showing the primary renter's name (linked to their profile) and lease expiry date. For available units, show "Vacant" with a "Create Lease" action.

---

## 2. High Priority (Poor UX, Workarounds Exist)

### 2.1 No "Create Lease" Action from Unit View

The property leases tab has a "Create Lease" button, but the units tab does not. Staff managing units cannot start a lease directly from an available unit — they must go to the leases section and select the property and unit from dropdowns.

**Recommendation**: Add a "Create Lease" action button on each available/vacant unit row that pre-fills the property and unit in the lease creation wizard.

---

### 2.2 Money Input Lacks Formatting

Rent amount inputs use `v-model.number` with `step="1000"` and no visual formatting. For XOF amounts like 500,000, users type `500000` with no thousand separators, no currency symbol, and no formatted preview. Easy to accidentally enter the wrong order of magnitude.

**Current** (LeaseBasicInfoForm.vue, lines 255-264):
```html
<input type="number" v-model.number="form.rentAmount" step="1000" />
```

**Recommendation**: Add input masking with `Intl.NumberFormat` or a library like `vue-number-format`. Show a formatted preview below the input (e.g., "500,000 XOF"). Consider adding a currency label inline.

---

### 2.3 Renter-to-Lease Navigation Unclear

A `RenterLeaseSection.vue` component exists but its integration into the renter detail view is unclear. Staff should be able to click a renter and immediately see their active leases without navigating elsewhere.

**Recommendation**: Ensure `RenterLeaseSection` is wired into `RenterDetailView.vue` as a visible tab or section. Show lease status badges, rent amounts, and expiry dates. Link each lease to its detail view.

---

### 2.4 No Composite "Create Renter + Lease" Endpoint

Staff must make two separate API calls: first create the renter (`POST /rental/renters`), then create the lease (`POST /rental/leases`). If the lease creation fails, the renter is orphaned.

**Recommendation**: Either add a transactional `POST /rental/leases` variant that accepts inline renter creation, or have the lease creation wizard handle the two-step process with automatic cleanup on failure.

---

### 2.5 Lease Signing Workflow Has No UI

The backend has a complete signing model: `Sign()` moves a lease from draft to pending, `AllPartiesSigned()` checks multi-party signatures, and `CanActivate()` validates readiness. But there is no signing UI — no way for staff or renters to sign a lease, upload a signed contract, or track signing status across parties.

**Recommendation**: Add a "Sign Lease" action to the lease detail view (for pending leases) that captures the signed contract URL and triggers the status transition. For multi-party leases, show a signing checklist with each party's status.

---

## 3. Medium Priority (Friction Points)

### 3.1 No Payment Ledger in Lease Detail

The "View Account" button in the lease detail view navigates away to the accounts list. Staff reviewing a lease cannot see payment history inline.

**Recommendation**: Add a "Payments" tab to the lease detail view showing recent payments, outstanding balance, and overdue status.

---

### 3.2 Import Template Not Discoverable

The "Export as CSV" option in the bulk operations dropdown is ambiguous — it could mean exporting existing renters or downloading a blank import template. There's no dedicated "Download Template" link.

**Recommendation**: Add a "Download Import Template" option in the import wizard's first step, separate from the export function. Include sample data in the template with clear column headers.

---

### 3.3 Import Error Reporting is Opaque

There is no visible UI showing which CSV rows failed, why they failed, or a downloadable error report. The `ImportProgress` component exists but detailed error feedback is missing.

**Recommendation**: After import completion, show a summary (X succeeded, Y failed, Z skipped) with an expandable error list per row. Offer a "Download Error Report" CSV with row numbers and error messages.

---

### 3.4 Advanced Renter Filters Not Exposed

The type system defines rich filters (`lifecycle_stage`, `application_status`, `payment_status`, `lease_status`, `priority`) but the UI only exposes renter type and status dropdowns.

**Recommendation**: Add an "Advanced Filters" expandable panel to the renter list with filters for: has active lease, payment status (current/overdue), verification status, invitation status, and assigned property.

---

### 3.5 Generic Backend Error Messages

Many lease handlers return "Invalid lease data" without field-level specifics. The frontend cannot display targeted error messages for validation failures.

**Examples of generic errors** (lease_handler.go):
- Line 114: `"Invalid lease data"` — doesn't say which field
- Line 176-177: Only 2 business error cases handled

**Recommendation**: Return structured validation errors with field names so the frontend can highlight specific inputs. Example:
```json
{
  "error": "Validation failed",
  "fields": {
    "end_date": "Must be after start_date",
    "monthly_rent.amount": "Must be greater than 0"
  }
}
```

---

### 3.6 No Lease Transfer Endpoint

Transferring a lease requires 3 separate API calls (add new party as primary, demote old party, optionally remove old party). This is error-prone and non-atomic.

**Recommendation**: Add `POST /rental/leases/{id}/transfer` accepting the new renter ID and optional reason. The backend handles the party swap atomically.

---

### 3.7 Renter Portal "Coming Soon" Sections

Several renter portal views are placeholder structures:

| View | Status |
|---|---|
| Documents (property docs, statements, receipts, upload) | Structure ready, needs backend integration |
| Messaging (direct messages, contact manager) | Full placeholder |
| Move-in checklist | Structure ready, needs task data |
| Move-out process | Structure ready, needs workflow |
| Lease modifications | Structure ready |
| Personal profile info editing | Preferences done, personal info placeholder |

**Recommendation**: Prioritize document viewing/download (connects to existing S3/Garage storage), then messaging, then move-in/out checklists.

---

## 4. Quick Wins — High Impact, Low Effort

| # | Recommendation | Effort | Impact |
|---|---|---|---|
| 1 | Register invitation routes in `rental_routes.go` | 10 min | Unblocks entire portal onboarding |
| 2 | Add "Send Invite" button to renter detail view | 1 hr | Enables staff to onboard renters |
| 3 | Show tenant name in unit list (`PropertyUnitsTab`) | 1 hr | Most common property manager lookup |
| 4 | Add "Create Lease" button to unit row (available units) | 1 hr | Natural workflow for filling vacancies |
| 5 | Add thousand separators to money inputs | 2 hr | Prevents costly data entry errors |
| 6 | Wire `RenterLeaseSection` into renter detail view | 1 hr | Enables renter-to-lease navigation |
| 7 | Show lease parties in detail view | 2 hr | Visibility into who's on each lease |
| 8 | Add "Download Template" link to import wizard | 30 min | Reduces import failures |

---

## 5. Renter Portal Completeness

### Feature Matrix

| Feature | Completeness | Notes |
|---|---|---|
| Invitation acceptance | 100% | Token validation, account creation, password setup |
| Dashboard | 100% | Properties, rent summary, quick actions, activity feed |
| Payments (dashboard, history, methods, make payment) | 100% | Full payment lifecycle |
| Maintenance (submit, track, history, emergency) | 100% | 13 categories, priority levels, photo upload |
| Lease overview (terms, fees, expiration) | 100% | Fee summary, policy display, days remaining |
| Documents (viewing, download, upload) | 40% | Structure ready, backend integration needed |
| Communications (announcements, notifications) | 40% | Framework ready, real-time updates missing |
| Messaging (direct messages, contact manager) | 0% | Full "Coming Soon" placeholder |
| Profile settings (preferences, personal info) | 60% | Preferences done, personal info coming soon |
| Move-in / move-out checklists | 30% | Structure exists, tasks not populated |
| i18n (English / French) | 100% | 665+ translation keys, both languages complete |
| Mobile responsiveness | 100% | All 36+ views mobile-optimized |

### Renter Portal Architecture

- **36+ dedicated views** under `src/features/renters/views/`
- **25+ routes** configured in `router/index.ts`
- **9 payment components**, 5 maintenance components, 5 navigation components
- **Full i18n** with role-aware translations (`renter.json`: 665 keys EN, complete FR mirror)
- **Responsive design** with Tailwind mobile-first approach throughout

---

## 6. Architecture Observations

### What Works Well

- **Event-driven lease-unit sync**: `LeaseActivatedEvent` triggers `unit.MarkOccupied()`, `LeaseTerminatedEvent` triggers `unit.Vacate()`. Clean cross-aggregate coordination via `UnitStatusEventHandler`.
- **Multi-party lease model**: Supports primary renter, co-renters, guarantors, cosigners, authorized agents. Domain is solid with role validation and responsible share tracking.
- **Inbox idempotency pattern**: Protects against duplicate event processing for lease-unit coordination.
- **Consistent API response format**: All handlers use `presentation.SendSuccessResponse()` / `SendErrorResponse()` with proper HTTP status codes.
- **Duplicate detection on renter creation**: Specific 409 Conflict responses for duplicate email, phone, and user_id.

### What Needs Improvement

- **Route registration discipline**: Handlers exist but aren't wired. Need a verification step (test or lint) to catch unregistered handlers.
- **Error message granularity**: Many handlers return generic messages. Structured field-level errors would dramatically improve form UX.
- **Lease lifecycle UI coverage**: Backend has a complete state machine (draft -> pending -> active -> terminated/expired/renewed) but the UI doesn't expose the signing step or show lifecycle progress.
- **Unit-lease-renter cross-navigation**: Each entity view is self-contained. The linking exists in the lease detail (quick nav cards to property/unit/renter) but is inconsistent across other views (unit doesn't show lease, renter doesn't reliably show leases).

---

## 7. Recommended Implementation Order

### Phase 1 — Unblock Core Flows (1-2 days)
1. Register invitation routes (10 min)
2. Add invitation management UI to renter detail (1 hr)
3. Show invitation status badge on renter list/detail (1 hr)
4. Show tenant name in unit list (1 hr)

### Phase 2 — Improve Daily Workflows (3-5 days)
5. Wire renter-lease navigation (renter detail shows leases)
6. Add "Create Lease" from unit row
7. Show lease parties in lease detail view
8. Add thousand separators to money inputs
9. Add payment ledger tab to lease detail

### Phase 3 — Complete Lease Lifecycle UI (1-2 weeks)
10. Add lease fee management to creation wizard
11. Add lease signing workflow UI
12. Add lease transfer endpoint and UI
13. Improve backend error messages with field-level detail

### Phase 4 — Renter Portal Completion (2-3 weeks)
14. Document viewing/download (connect to S3/Garage)
15. Direct messaging system
16. Move-in/move-out checklists with task data
17. Personal profile info editing
18. Real-time notification updates

---

## 8. Proposal: Lease Query by Party Membership

### Problem

The `GET /api/v1/rental/leases?renter_id={uuid}` filter only queries the primary `rental.leases.renter_id` column. It does **not** join the `rental.lease_parties` table, meaning co-renters, guarantors, cosigners, and other non-primary parties are invisible to renter-based queries.

This breaks:
- **Renter portal**: A co-renter logging in cannot see leases they're party to.
- **Admin lookups**: Staff searching for "all leases involving renter X" miss leases where X is a co-renter or guarantor.
- **Guarantor visibility**: Guarantors cannot be found via any lease query.

### Current Implementation

```go
// lease_repository.go — only checks primary renter
if filters.RenterID != nil {
    query = query.Where("rental.leases.renter_id = ?", *filters.RenterID)
}
```

The `rental.lease_parties` table exists and is populated with party data:

| Column | Type | Notes |
|---|---|---|
| `lease_id` | UUID | FK to leases (indexed) |
| `renter_id` | UUID | FK to renters (indexed) |
| `role` | VARCHAR(30) | primary_renter, co_renter, occupant, guarantor, cosigner, authorized_agent |
| `is_active` | BOOLEAN | Soft delete flag |
| `responsible_share` | INTEGER | Rent responsibility % (0-100) |

Parties are preloaded when fetching a single lease (`GetByID`), but there is no reverse query — "give me all leases where renter X is a party."

### Proposed Changes

#### Option A: Extend Existing Filter (Minimal Change)

Modify `ListWithFilters` in `lease_repository.go` so the `RenterID` filter checks both tables:

```go
if filters.RenterID != nil {
    query = query.
        Joins("LEFT JOIN rental.lease_parties lp ON rental.leases.id = lp.lease_id AND lp.is_active = true").
        Where("rental.leases.renter_id = ? OR lp.renter_id = ?", *filters.RenterID, *filters.RenterID).
        Distinct()
}
```

**Pros**: No new endpoints, no interface changes, existing `?renter_id=` param works for all party roles.
**Cons**: Changes existing query behavior (now returns more results). Callers that expected "primary only" would need a separate filter.

#### Option B: New Repository Method (Additive)

Add a dedicated method to the repository interface (`domain/repositories.go`):

```go
FindByPartyRenterID(ctx context.Context, renterID, tenantID domain.ID) ([]*Lease, error)
```

Implementation:

```sql
SELECT DISTINCT l.* FROM rental.leases l
LEFT JOIN rental.lease_parties lp ON l.id = lp.lease_id AND lp.is_active = true
WHERE (l.renter_id = ? OR lp.renter_id = ?)
AND l.tenant_id = ?
ORDER BY l.start_date DESC
```

**Pros**: No change to existing behavior. Explicit method name makes intent clear.
**Cons**: New method to maintain. Callers must know to use it.

#### Option C: Add `include_parties` Filter Flag (Backward Compatible)

Add a boolean to `LeaseListFilters`:

```go
type LeaseListFilters struct {
    // ... existing fields ...
    IncludePartyMembership *bool `json:"include_party_membership,omitempty"`
}
```

When `include_party_membership=true` and `renter_id` is set, join the parties table. Otherwise, keep the current primary-only behavior.

API usage:

```
GET /api/v1/rental/leases?renter_id={uuid}&include_party_membership=true
```

**Pros**: Fully backward compatible. Opt-in behavior.
**Cons**: More complex filter logic. Extra query param to document.

### Renter Portal Endpoint

Regardless of which option above is chosen, add a convenience endpoint for the renter portal:

```
GET /api/v1/rental/leases/my-leases
```

This uses the authenticated user's linked renter ID and queries both `leases.renter_id` and `lease_parties.renter_id`. No parameters needed — the renter sees all leases they're involved in.

**Route registration** (in `rental_routes.go`, inside the authenticated leases group):
```go
leases.GET("/my-leases", leaseHandler.GetMyLeases)
```

**Handler logic**:
1. Extract user ID from JWT context
2. Look up renter profile by user ID
3. Call `FindByPartyRenterID(renterID, tenantID)`
4. Return leases with party role info (so the UI can show "You are a co-renter on this lease")

### Recommendation

**Option A** (extend existing filter) is the simplest and covers all use cases. The `?renter_id=` query returning all leases a renter is involved in (not just primary) is the expected behavior for most callers. Add the `/my-leases` convenience endpoint for the renter portal.

### Files to Modify

| File | Change |
|---|---|
| `internal/modules/rental/infrastructure/repositories/lease_repository.go` | Add LEFT JOIN on lease_parties when RenterID filter is set |
| `internal/modules/rental/presentation/handlers/lease_handler.go` | Add `GetMyLeases` handler |
| `internal/modules/rental/presentation/routes/rental_routes.go` | Register `/my-leases` route |
| `internal/modules/rental/application/services/lease_service.go` | Add `GetLeasesForRenter` service method (optional, can reuse ListWithFilters) |

---

## Appendix: Key File References

### Backend
| File | Purpose |
|---|---|
| `internal/modules/rental/presentation/routes/rental_routes.go` | Route registration (invitation routes missing) |
| `internal/modules/rental/presentation/handlers/renter_handler.go` | Renter CRUD + invitation handlers (lines 1414-1656) |
| `internal/modules/rental/presentation/handlers/lease_handler.go` | Lease CRUD + lifecycle transitions |
| `internal/modules/rental/application/services/lease_service.go` | Lease service with request DTOs |
| `internal/modules/rental/application/services/renter_invitation_service.go` | Invitation service (fully implemented) |
| `internal/modules/rental/domain/lease.go` | Lease entity with lifecycle methods |
| `internal/modules/rental/domain/lease_status.go` | Status transitions |
| `internal/modules/rental/domain/lease_party.go` | Multi-party model |
| `internal/modules/property/domain/unit.go` | Unit status lifecycle (lines 282-430) |

### Frontend
| File | Purpose |
|---|---|
| `frontend/maagi-ui/src/features/renters/views/RenterListView.vue` | Renter list (missing invite button) |
| `frontend/maagi-ui/src/features/renters/views/RenterDetailView.vue` | Renter detail (missing lease section, invite action) |
| `frontend/maagi-ui/src/features/renters/views/RenterInvitationAcceptView.vue` | Portal invitation acceptance (complete) |
| `frontend/maagi-ui/src/features/leases/views/LeaseListView.vue` | Lease list (comprehensive) |
| `frontend/maagi-ui/src/features/leases/views/LeaseDetailView.vue` | Lease detail (missing parties, fees, payments) |
| `frontend/maagi-ui/src/features/leases/components/LeaseCreationWizard.vue` | 5-step wizard (missing fees step) |
| `frontend/maagi-ui/src/features/properties/components/tabs/PropertyUnitsTab.vue` | Unit list (missing tenant display) |
| `frontend/maagi-ui/src/features/properties/components/tabs/PropertyLeasesTab.vue` | Property leases (working well) |
| `frontend/maagi-ui/src/features/renters/components/RenterLeaseSection.vue` | Renter's leases (exists, wiring unclear) |
