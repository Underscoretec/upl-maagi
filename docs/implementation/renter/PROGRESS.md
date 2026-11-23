# Renter Portal `/me` Pattern — Implementation Progress

**Branch**: `fix/agency-bugs`
**Plan**: `docs/implementation/renter/PLAN.md`
**Proposal**: `docs/proposals/renter/me-pattern-api.md`
**Test User**: `renter@maagi-demo.com` / `password123` (tenant: `550e8400-e29b-41d4-a716-446655440001`)

---

## Phase 1: Backend — `/me` Handler + Core Endpoints

| Task | Status | Files Changed | Notes |
|------|--------|---------------|-------|
| Create `RenterPortalHandler` with `getRenterIDFromUserContext()` | Done | `renter_portal_handler.go` (NEW) | Follows owner_portal_handler.go pattern, NO user_id==renter_id fallback |
| Create `renter_portal_routes.go` | Done | `renter_portal_routes.go` (NEW) | Route group: `/api/v1/rental/renters/me` with Auth+Tenant+DataAccess middleware |
| Create `RenterPortalRepository` | Done | `renter_portal_repository.go` (NEW) | 7 methods with optimized JOINs, JSONB-aware amount extraction, RLS context |
| Create `RenterPortalService` | Done | `renter_portal_service.go` (NEW) | Interface-based service with validation + logging |
| Wire into `RentalModule` bootstrap | Done | `cmd/api/bootstrap/modules/rental.go` | Instantiate handler + call SetupRenterPortalRoutes after existing route setup |
| `GET /rental/renters/me` | Done | Handler + repository | Renter profile |
| `GET /rental/renters/me/home` | Done | Handler + repository | Aggregated dashboard: leases, next payment, recent payments, maintenance count, message count |
| `GET /rental/renters/me/leases` | Done | Handler + repository | Active leases with property info, pagination |
| `GET /rental/renters/me/payments` | Done | Handler + repository | Payment history with JSONB amounts, filters, pagination |
| Unit tests for service layer | Done | `renter_portal_service_test.go` (NEW) | 34 tests: dashboard, leases, payments, maintenance, messages, validation |
| API integration tests | Deferred | — | Will add with E2E tests in Phase 5 |

## Phase 2: Backend — Maintenance + Messaging

| Task | Status | Files Changed | Notes |
|------|--------|---------------|-------|
| `GET /rental/renters/me/maintenance` | Done | Handler + repository | Requests where renter is requestor, with pagination |
| `POST /rental/renters/me/maintenance` | Done | Handler + repository | Create request with active lease validation |
| `GET /rental/renters/me/messages` | Done | Handler + repository | Renter-agency messages via owner.owner_messages table |
| `POST /rental/renters/me/messages` | Done | Handler + repository | Send message to agency admin, auto-resolved recipient |
| `PUT /rental/renters/me/messages/:id/read` | Deferred | — | Lower priority, can add later |

## Phase 3: Frontend — Service + Dashboard Refactor

| Task | Status | Files Changed | Notes |
|------|--------|---------------|-------|
| Add `/me` methods to `renterService.ts` | Done | `renterService.ts` | 8 new methods: getMyProfile, getMyHome, getMyLeases, getMyPayments, getMyMaintenance, createMyMaintenanceRequest, getMyMessages, sendMyMessage |
| Refactor `RenterDashboardView.vue` | Done | `RenterDashboardView.vue` | Replaced 2-step fetch with single getMyHome() call + backwards-compatible fallback |
| Replace hardcoded `recentActivity` | Done | `RenterDashboardView.vue` | Now a computed from real dashboardRecentPayments data |
| Replace hardcoded `notificationCount` | Done | `RenterDashboardView.vue` | Changed from `ref(3)` to `ref(0)`, wired to API data |
| Wire payment history view | Not Started | `RenterPaymentHistoryView.vue` | Use getMyPayments() |
| Wire maintenance list view | Not Started | `RenterMaintenanceListView.vue` | Use getMyMaintenance() |
| Wire maintenance request form | Not Started | `RenterMaintenanceRequestView.vue` | Use createMyMaintenanceRequest() |
| Wire messages view | Not Started | `RenterMessagesView.vue` | Use getMyMessages() + sendMyMessage() |

## Phase 4: SSE Real-Time Updates

| Task | Status | Files Changed | Notes |
|------|--------|---------------|-------|
| `StreamRenterDashboard` backend handler | Done | `sse_handler.go` | NATS wildcards: payment.>, maintenance.request.>, messaging.message.>, notification.> with tenant filtering |
| Register SSE route | Done | `realtime_routes.go` | `GET /realtime/sse/renter-dashboard` |
| Dashboard SSE integration | Done | `RenterDashboardView.vue` | useSSE composable: payment-received, maintenance-update, message-received events |
| Maintenance list SSE | Not Started | `RenterMaintenanceListView.vue` | Auto-refresh on status changes |
| Messages SSE | Not Started | `RenterMessagesView.vue` | Auto-refresh on new messages |

## Phase 5: Polish + i18n + Tests

| Task | Status | Files Changed | Notes |
|------|--------|---------------|-------|
| i18n audit (EN + FR) | Not Started | `en/renter.json`, `fr/renter.json` | All new UI strings |
| E2E Playwright tests | Not Started | `renter-portal.spec.ts` (NEW) | Full renter journey |
| Error handling | Not Started | All views | Clear 404 for non-renter users |
| Loading skeletons | Not Started | All views | Consistent loading states |

---

## Issues Resolved

| Issue | Resolution | Notes |
|-------|-----------|-------|
| 2-step renter profile lookup | Fixed | `fetchDashboardData()` uses single `/me/home` call with fallback |
| Hardcoded mock activity feed | Fixed | `recentActivity` now computed from real API data |
| No SSE for renter portal | Fixed | `StreamRenterDashboard` + useSSE composable integration |
| No `/me` maintenance creation | Fixed | `POST /rental/renters/me/maintenance` with lease validation |
| No `/me` messaging | Fixed | `GET/POST /rental/renters/me/messages` endpoints |
| Dashboard KPIs partially mock | Fixed | `notificationCount` and `maintenanceActiveCount` wired to API |

---

## Build Status

| Check | Status | Date |
|-------|--------|------|
| `go build ./internal/modules/rental/...` | Pass | 2026-03-29 |
| `go build ./internal/modules/realtime/...` | Pass | 2026-03-29 |
| `go build ./cmd/api/...` | Pass | 2026-03-29 |
| `go test ./internal/modules/rental/application/services/...` | Pass (34 tests) | 2026-03-29 |
| `npx vue-tsc --noEmit` | Pass | 2026-03-29 |

---

## New Files Created

| File | Purpose |
|------|---------|
| `internal/modules/rental/presentation/handlers/renter_portal_handler.go` | Handler with getRenterIDFromUserContext + 8 endpoint methods |
| `internal/modules/rental/presentation/routes/renter_portal_routes.go` | Route setup for `/api/v1/rental/renters/me/*` |
| `internal/modules/rental/infrastructure/repositories/renter_portal_repository.go` | SQL queries with JSONB amount extraction, RLS context |
| `internal/modules/rental/application/services/renter_portal_service.go` | Service layer with interface + validation |
| `internal/modules/rental/application/services/renter_portal_service_test.go` | 34 unit tests covering all service methods |

## Files Modified

| File | Change |
|------|--------|
| `cmd/api/bootstrap/modules/rental.go` | Added RenterPortalHandler instantiation + SetupRenterPortalRoutes call |
| `internal/modules/realtime/handlers/sse_handler.go` | Added StreamRenterDashboard method |
| `internal/modules/realtime/routes/realtime_routes.go` | Registered `/renter-dashboard` SSE route |
| `frontend/maagi-ui/src/services/renterService.ts` | Added 8 new `/me` portal methods |
| `frontend/maagi-ui/src/features/renters/views/RenterDashboardView.vue` | Refactored to single API call + SSE + real data |

---

## Key Reference Files

| Component | File Path |
|-----------|-----------|
| Renter Portal Handler | `internal/modules/rental/presentation/handlers/renter_portal_handler.go` |
| Renter Portal Routes | `internal/modules/rental/presentation/routes/renter_portal_routes.go` |
| Renter Portal Repository | `internal/modules/rental/infrastructure/repositories/renter_portal_repository.go` |
| Renter Portal Service | `internal/modules/rental/application/services/renter_portal_service.go` |
| Renter Portal Tests | `internal/modules/rental/application/services/renter_portal_service_test.go` |
| SSE Handler | `internal/modules/realtime/handlers/sse_handler.go` |
| SSE Routes | `internal/modules/realtime/routes/realtime_routes.go` |
| Frontend Service | `frontend/maagi-ui/src/services/renterService.ts` |
| Dashboard View | `frontend/maagi-ui/src/features/renters/views/RenterDashboardView.vue` |
| Rental Module Bootstrap | `cmd/api/bootstrap/modules/rental.go` |
