# Renter Portal `/me` Pattern — Implementation Plan

**Branch**: `fix/agency-bugs`
**Proposal**: `docs/proposals/renter/me-pattern-api.md`
**Date**: 2026-03-29

---

## Problem Statement

The renter portal currently requires a **2-step lookup** to fetch data:
1. `GET /rental/renters/by-user/{user_id}` → resolve renter profile ID
2. `GET /rental/leases?renter_id={renter_id}&status=active` → get leases

This is fragile (errors silently swallowed in `RenterDashboardView.vue:709-714`), inefficient, and inconsistent with the owner portal which uses `/owners/me/*` endpoints.

Additionally, the renter portal has:
- No SSE real-time updates (owner portal has full SSE via `useSSE` composable)
- No `/me` endpoint for maintenance requests (renters must go through generic `/maintenance/requests`)
- No `/me` endpoint for messaging with the agency
- Hardcoded mock data in recent activity feed (`RenterDashboardView.vue:734-753`)
- No payment history scoped to the renter

---

## Architecture Overview

### New API Surface: `/api/v1/rental/renters/me/*`

Following the owner portal pattern (`/api/v1/owners/me/*`), we create a dedicated `RenterPortalHandler` with `getRenterIDFromUserContext()` that resolves `user_id → renter.id` via `RenterProfileRepository.GetByUserID()`.

### Endpoints

| # | Method | Endpoint | Purpose | Priority |
|---|--------|----------|---------|----------|
| 1 | `GET` | `/rental/renters/me` | Renter profile | P0 |
| 2 | `GET` | `/rental/renters/me/home` | Aggregated dashboard (leases, payments, maintenance, messages) | P0 |
| 3 | `GET` | `/rental/renters/me/leases` | Active + historical leases with property info | P0 |
| 4 | `GET` | `/rental/renters/me/payments` | Payment history across all leases | P0 |
| 5 | `GET` | `/rental/renters/me/maintenance` | Maintenance requests across all leases | P1 |
| 6 | `POST` | `/rental/renters/me/maintenance` | Create maintenance request for a lease | P1 |
| 7 | `GET` | `/rental/renters/me/messages` | Messages with agency | P1 |
| 8 | `POST` | `/rental/renters/me/messages` | Send message to agency | P1 |
| 9 | `PUT` | `/rental/renters/me/messages/:id/read` | Mark message as read | P2 |
| 10 | `GET` | `/rental/renters/me/documents` | Lease documents, receipts | P2 |
| 11 | `GET` | `/rental/renters/me/activities` | Activity timeline (real data, not mock) | P2 |

### SSE Real-Time Updates

Reuse the generic `useSSE` composable (created during owner portal work) for:
- **Renter dashboard**: payment confirmations, maintenance status changes, new messages
- **Backend**: New `StreamRenterDashboard` handler in `sse_handler.go` subscribing to `payment.>`, `maintenance.request.>`, `notification.>` with renter-scoped tenant_id filtering

---

## Implementation Phases

### Phase 1: Backend — `/me` Handler + Core Endpoints (P0)

**New Files:**
| File | Purpose |
|------|---------|
| `internal/modules/rental/presentation/handlers/renter_portal_handler.go` | Handler with `getRenterIDFromUserContext()` + all `/me` endpoints |
| `internal/modules/rental/presentation/routes/renter_portal_routes.go` | Route registration for `/api/v1/rental/renters/me/*` |
| `internal/modules/rental/infrastructure/repositories/renter_portal_repository.go` | Optimized queries for portal (JOINs across leases, payments, properties) |
| `internal/modules/rental/application/services/renter_portal_service.go` | Service layer coordinating repository calls |

**Modified Files:**
| File | Change |
|------|--------|
| `cmd/api/bootstrap/modules/rental.go` | Instantiate `RenterPortalHandler`, call `SetupRenterPortalRoutes` |
| `internal/modules/rental/presentation/routes/rental_routes.go` | Import and wire new routes (or separate setup function) |

**Handler Pattern** (follows `owner_portal_handler.go`):
```go
type RenterPortalHandler struct {
    portalService *services.RenterPortalService
    renterRepo    rentalDomain.RenterProfileRepository
}

func (h *RenterPortalHandler) getRenterIDFromUserContext(c *gin.Context) (domain.ID, domain.ID, error) {
    userID := getUserIDFromContext(c)
    tenantID := getTenantIDFromContext(c)
    renter, err := h.renterRepo.GetByUserID(ctx, userID, tenantID)
    // Return renter.ID, tenantID — NO fallback to user_id == renter_id
}
```

**Endpoints for Phase 1:**

1. **`GET /rental/renters/me`** — Return renter profile with lease count, payment status
2. **`GET /rental/renters/me/home`** — Aggregated dashboard:
   - Active leases with property info (name, address, unit)
   - Next payment due (date, amount, lease)
   - Recent payments (last 5)
   - Active maintenance requests count
   - Unread messages count
3. **`GET /rental/renters/me/leases`** — All leases with:
   - Property name, address, unit
   - Lease dates, status, monthly rent
   - Payment day, next due date
   - Filters: `?status=active` (default), `?status=all`
4. **`GET /rental/renters/me/payments`** — Payment history:
   - Across all renter's leases
   - Property name, lease reference, amount, date, status
   - Filters: `?year=2026`, `?lease_id=...`, `?status=paid|pending|overdue`
   - Pagination: `?page=1&limit=20`

**SQL Strategy:**
- Use `database.GetDB(ctx, r.db)` for RLS-protected tables (rental.leases, rental.rent_payments, rental.renters)
- JOIN leases → rent_payments → property.properties → property.units
- Filter by renter_id from `getRenterIDFromUserContext()` (renter is a lease party)
- Read amounts from JSONB columns first: `COALESCE(NULLIF((rp.amount_due->>'amount')::numeric, 0), rp.rent_amount)`

**Tests:**
- Unit tests for `RenterPortalService`
- Integration tests for repository queries
- API tests for each endpoint (auth, tenant isolation, 404 for non-renter users)

---

### Phase 2: Backend — Maintenance + Messaging (P1)

**Endpoints:**

5. **`GET /rental/renters/me/maintenance`** — All maintenance requests where the renter is the requestor
   - Filter by lease/property
   - Include status, assigned contractor, last update
   - SQL: JOIN `maintenance_management.maintenance_requests` WHERE `requestor_id = renter_user_id` or `property_id IN (renter's leased properties)`

6. **`POST /rental/renters/me/maintenance`** — Create maintenance request
   - Validate renter has an active lease for the specified property
   - Auto-populate requestor from renter context
   - Fields: `property_id`, `unit_id` (optional), `title`, `description`, `category`, `priority`, `images[]`
   - Publishes `maintenance.request.created` NATS event

7. **`GET /rental/renters/me/messages`** — Messages between renter and agency
   - Similar to owner portal messaging pattern
   - Privacy: renter can only see messages in their threads
   - Include unread count

8. **`POST /rental/renters/me/messages`** — Send message to agency
   - Auto-set sender from renter context
   - Support `parent_id` for threading
   - Publishes `messaging.message.created` NATS event

---

### Phase 3: Frontend — Renter Service + Dashboard Refactor

**Modified Files:**
| File | Change |
|------|--------|
| `frontend/maagi-ui/src/services/renterService.ts` | Add `/me` methods: `getMyProfile()`, `getMyHome()`, `getMyLeases()`, `getMyPayments()`, `getMyMaintenance()`, `createMyMaintenanceRequest()`, `getMyMessages()`, `sendMyMessage()` |
| `frontend/maagi-ui/src/features/renters/views/RenterDashboardView.vue` | Replace 2-step fetch with single `renterService.getMyHome()` call |
| `frontend/maagi-ui/src/features/renters/views/RenterPaymentHistoryView.vue` | Use `renterService.getMyPayments()` |
| `frontend/maagi-ui/src/features/renters/views/RenterMaintenanceListView.vue` | Use `renterService.getMyMaintenance()` |
| `frontend/maagi-ui/src/features/renters/views/RenterMaintenanceRequestView.vue` | Use `renterService.createMyMaintenanceRequest()` |
| `frontend/maagi-ui/src/features/renters/views/RenterMessagesView.vue` | Use `renterService.getMyMessages()` + `sendMyMessage()` |

**Dashboard Changes:**
- Replace `fetchLeases()` 2-step pattern with single `renterService.getMyHome()`
- Replace hardcoded `recentActivity` with real data from `/me/activities` or `/me/home`
- Wire KPI cards to real data: active maintenance count, unread messages, payment status

---

### Phase 4: Frontend — SSE Real-Time Updates

**Backend:**
| File | Change |
|------|--------|
| `internal/modules/realtime/handlers/sse_handler.go` | Add `StreamRenterDashboard` handler |
| `internal/modules/realtime/routes/realtime_routes.go` | Register `GET /realtime/sse/renter-dashboard` |

**`StreamRenterDashboard` handler:**
- Subscribe to: `payment.>`, `maintenance.request.>`, `notification.>`, `messaging.message.>`
- Filter by tenant_id from event payload (same pattern as `StreamOwnerDashboard`)
- Additionally filter: only events where the renter is involved (renter_id, requestor_id, or recipient_id match)
- Event types: `payment-received`, `maintenance-update`, `message-received`, `notification`

**Frontend:**
| File | Change |
|------|--------|
| `frontend/maagi-ui/src/features/renters/views/RenterDashboardView.vue` | Add `useSSE({ endpoint: 'renter-dashboard', events: [...], onEvent: refresh })` |
| `frontend/maagi-ui/src/features/renters/views/RenterMaintenanceListView.vue` | Add SSE for maintenance updates |
| `frontend/maagi-ui/src/features/renters/views/RenterMessagesView.vue` | Add SSE for new messages |

**Reuse Pattern:**
```typescript
import { useSSE } from '@/composables/useSSE'

// In RenterDashboardView.vue
useSSE({
  endpoint: 'renter-dashboard',
  events: ['payment-received', 'maintenance-update', 'message-received'],
  onEvent: (event) => {
    if (event.type === 'payment-received') refreshPayments()
    if (event.type === 'maintenance-update') refreshMaintenance()
    if (event.type === 'message-received') refreshMessages()
  }
})
```

---

### Phase 5: Polish + i18n + Tests

| Task | Details |
|------|---------|
| i18n audit | Ensure all new UI strings use `$t()` with keys in both `en/renter.json` and `fr/renter.json` |
| E2E tests | Playwright tests for renter journey: login → dashboard → view leases → make payment → submit maintenance → send message |
| API tests | Go test for each `/me` endpoint with auth, 404, pagination |
| Remove mock data | Replace `recentActivity` hardcoded array with real API data |
| Error handling | Clear 404 for users without renter profile ("No renter account linked") |
| Loading states | Skeleton loaders for dashboard, payment history, maintenance list |

---

## Key Patterns to Follow

### From Owner Portal (reference implementation)

| Pattern | Owner Portal File | Renter Portal Equivalent |
|---------|-------------------|-------------------------|
| `/me` context resolution | `owner_portal_handler.go:47-72` | `renter_portal_handler.go` — same pattern, NO `user_id == renter_id` fallback |
| Portal routes setup | `owner_portal_routes.go` | `renter_portal_routes.go` |
| Optimized portal queries | `owner_portal_repository.go` | `renter_portal_repository.go` |
| Service layer | `owner_portal_service.go` | `renter_portal_service.go` |
| SSE handler | `sse_handler.go:StreamOwnerDashboard` | `sse_handler.go:StreamRenterDashboard` |
| Frontend SSE | `useSSE.ts` (generic) | Same composable, different endpoint |
| API response format | `presentation.SendSuccessResponse()` | Same — MUST follow API guidelines |

### SQL Patterns (from owner portal fixes)

- **JSONB amounts**: `COALESCE(NULLIF((rp.amount_paid->>'amount')::numeric, 0), NULLIF(rp.rent_amount, 0), (l.monthly_rent->>'amount')::numeric, 0)`
- **NULL due_date**: `COALESCE(rp.due_date, rp.period_start, rp.created_at)`
- **RLS-aware**: `database.GetDB(ctx, r.db)` for all RLS-protected tables
- **Arrears**: Only sum `status = 'overdue'` records (not 'pending')
- **Currency**: XOF, whole units, 0 decimal places

### API Guidelines Compliance

All endpoints MUST:
- Use `presentation.SendSuccessResponse()` / `presentation.SendErrorResponse()`
- Extract `tenant_id` and `user_id` from JWT context
- Scope all queries by tenant
- Include Swagger/OpenAPI annotations
- Return standard pagination metadata
- Handle domain errors with appropriate status codes

---

## Verification Checklist

- [ ] `go build ./internal/modules/rental/...` passes
- [ ] `go test ./internal/modules/rental/application/services/...` passes
- [ ] `npm run type-check` passes
- [ ] `npm run build` passes
- [ ] Manual: Renter login → dashboard loads from single API call
- [ ] Manual: Renter sees real lease data, payment history, maintenance requests
- [ ] Manual: Renter can create maintenance request through `/me` endpoint
- [ ] Manual: Renter can send message to agency
- [ ] Manual: SSE events trigger dashboard refresh (payment, maintenance, message)
- [ ] Manual: Non-renter user gets clear 404 ("No renter account linked")
- [ ] Manual: All UI strings translated (EN + FR)

---

## Risk Assessment

| Risk | Mitigation |
|------|-----------|
| Renter profile not linked to user account | Clear 404 error + backfill migration if needed (like owner portal `20260327000001`) |
| JSONB amount columns may be NULL for old records | COALESCE chain with fallback to numeric columns then lease monthly_rent |
| SSE event filtering (renter sees others' events) | Filter by both tenant_id AND renter involvement (property_id, requestor_id) |
| Maintenance creation without active lease | Validate renter has active lease for the property before accepting request |
| Message privacy | Renter can only message agency, not other renters or owners (same constraint as owner portal) |

---

## Dependencies

- Generic `useSSE` composable (already created in Phase 6 owner portal work)
- `RenterProfileRepository.GetByUserID()` (already exists)
- Auth middleware chain (RequireAuth + TenantContext + DataAccess) (already exists)
- NATS event publishing for maintenance and messaging (already exists)
