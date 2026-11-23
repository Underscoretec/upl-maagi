# Renter Portal UX Redesign — Progress Tracker

**Branch**: `fix/agency-bugs`
**Plan**: `docs/implementation/renter/ux-redesign/PLAN.md`
**Design**: `docs/proposals/renter/ux-redesign-proposals.md`

---

## Phase 1: Backend — Unit Enrichment + Urgency Data

| Task | Status | Files Changed | Notes |
|------|--------|---------------|-------|
| Add unit fields to `RenterLeaseInfo` struct | Done | `renter_portal_repository.go` | unit_type, floor_number, bedrooms, bathrooms, total_area, days_until_expiry |
| Add unit fields to `RenterLeaseDetail` struct | Done | `renter_portal_repository.go` | Same fields |
| Update dashboard lease SQL to JOIN unit details | Done | `renter_portal_repository.go` | SELECT u.unit_type, u.floor_number, u.bedrooms, u.bathrooms, u.total_area |
| Update GetRenterLeases SQL to JOIN unit details | Done | `renter_portal_repository.go` | Same |
| Add `days_until_expiry` to lease responses | Done | `renter_portal_repository.go` | `(l.end_date - CURRENT_DATE)::int` |
| Add `UrgencyBannerInfo` struct | Done | `renter_portal_repository.go` | type, message, amount, currency, due_date, days_left, lease_id |
| Add `urgency_banner` to `RenterDashboardData` | Done | `renter_portal_repository.go` | Optional field, computed from payments + lease expiry |
| Compute urgency banner in dashboard query | Done | `renter_portal_repository.go` | overdue > due_soon (7d) > lease_expiring (30d) |
| Add `unit_id` filter to `MaintenanceFilters` | Done | `renter_portal_repository.go` | New field + WHERE clause |
| Parse `unit_id` query param in handler | Done | `renter_portal_handler.go` | In GetMyMaintenance |

## Phase 2: Backend — Documents Endpoint

| Task | Status | Files Changed | Notes |
|------|--------|---------------|-------|
| Add `RenterDocumentInfo` struct | Done | `renter_portal_repository.go` | document_id, type, title, amount, currency, status, date, lease info |
| Add `PaginatedRenterDocuments` struct | Done | `renter_portal_repository.go` | Standard pagination wrapper |
| Add `DocumentFilters` struct | Done | `renter_portal_repository.go` | lease_id, document_type, page, limit |
| Implement `GetRenterDocuments` repository | Done | `renter_portal_repository.go` | UNION ALL across financial.invoices, rent_payments (receipts), leases (contracts) |
| Implement `GetDocumentDownloadURL` repository | Done | `renter_portal_repository.go` | Switch on document_type, returns receipt_url or contract_url |
| Add to `RenterPortalRepo` interface | Done | `renter_portal_service.go` | GetRenterDocuments + GetDocumentDownloadURL |
| Add `GetRenterDocuments` service method | Done | `renter_portal_service.go` | Validation + logging |
| Add `GetDocumentDownloadURL` service method | Done | `renter_portal_service.go` | Validation + logging |
| Add `GetMyDocuments` handler | Done | `renter_portal_handler.go` | Parses type, lease_id, page, limit filters |
| Add `DownloadDocument` handler | Done | `renter_portal_handler.go` | Returns download_url; requires type query param |
| Register `/me/documents` routes | Done | `renter_portal_routes.go` | GET /documents + GET /documents/:id/download |

## Phase 3: Testing

| Task | Status | Files Changed | Notes |
|------|--------|---------------|-------|
| Update mock with new interface methods | Done | `renter_portal_service_test.go` | GetRenterDocuments, GetDocumentDownloadURL |
| Add document service tests | Done | `renter_portal_service_test.go` | 10 new tests: success, error, empty IDs, filters, download |
| Verify all existing tests pass | Done | — | 178 tests pass |
| Verify build | Done | — | `go build ./cmd/api/...` passes |

## Phase 4: OpenAPI Spec Update

| Task | Status | Files Changed | Notes |
|------|--------|---------------|-------|
| Add document endpoint paths | Done | `openapi.yaml` | GET /me/documents, GET /me/documents/{id}/download |
| Add `RenterDocumentInfo` schema | Done | `openapi.yaml` | invoice, receipt, lease_agreement types |
| Add `UrgencyBannerInfo` schema | Done | `openapi.yaml` | overdue, due_soon, lease_expiring |
| Update lease schemas with unit fields | Done | `openapi.yaml` | unit_type, floor_number, bedrooms, bathrooms, total_area, days_until_expiry |
| Update dashboard schema with urgency_banner | Done | `openapi.yaml` | Nullable ref to UrgencyBannerInfo |
| Document `unit_id` param on maintenance | Done | `openapi.yaml` | Added to GET /me/maintenance |

## Phase 5: Frontend Service Updates

| Task | Status | Files Changed | Notes |
|------|--------|---------------|-------|
| Add `getMyDocuments()` method | Done | `renterService.ts` | Supports lease_id, type, page, limit params |
| Add `downloadDocument()` method | Done | `renterService.ts` | Returns download_url string |
| Add `urgency_banner` to getMyHome type | Done | `renterService.ts` | Typed urgency banner response |
| TypeScript compilation | Done | `npx vue-tsc --noEmit` | Passes |

## Phase 6: Frontend Restructure (Proposal B "My Unit")

| Task | Status | Files Changed | Notes |
|------|--------|---------------|-------|
| Rewrite RenterDashboardView with tabs | Done | `RenterDashboardView.vue` | Overview, Payments, Maintenance, Documents tabs |
| Add urgency banner component | Done | `RenterDashboardView.vue` | Styled per type: overdue (red), due_soon (orange), lease_expiring (yellow) |
| Add unit-centric lease summary card | Done | `RenterDashboardView.vue` | Shows unit_type, bedrooms, bathrooms, floor, rent, lease expiry |
| Add multi-lease selector | Done | `RenterDashboardView.vue` | Pill buttons to switch active lease |
| Wire Payments tab to /me/payments | Done | `RenterDashboardView.vue` | Lazy-loaded with lease_id filter, Pay Rent button, summary cards |
| Wire Maintenance tab to /me/maintenance | Done | `RenterDashboardView.vue` | Shows requests with status + priority badges, Submit Request button |
| Wire Documents tab to /me/documents | Done | `RenterDashboardView.vue` | Type filter (All/Invoice/Receipt/Lease), download support |
| Simplify RenterNavigation to 4 items | Done | `RenterNavigation.vue` | Dashboard, Messages, Notifications, Profile |
| Add i18n keys for tabs + unit details | Done | `en/renter.json`, `fr/renter.json` | tabs.*, unit.*, documents.invoices/noDocuments |
| TypeScript compilation | Done | `npx vue-tsc --noEmit` | Passes |

## Phase 7: Bug Fixes & Polish

| Task | Status | Files Changed | Notes |
|------|--------|---------------|-------|
| Fix sidebar: use RenterNavigation instead of Enhanced | Done | `NewFinalSidebar.vue` | Changed import + template reference |
| Fix rent amount mapping (0 F CFA) | Done | `RenterDashboardView.vue` | Fallback chain: monthly_rent_amount \|\| rent_amount \|\| monthly_rent |
| Fix lease expiry for expired leases (-453 days) | Done | `RenterDashboardView.vue` | leaseExpiryLabel + leaseExpiryClass computed props |
| Fix unit_type display ("Whole_property") | Done | `RenterDashboardView.vue` | formatUnitType() replaces underscores, capitalizes words |
| Fix Documents 500 error (issued_at column) | Done | `renter_portal_repository.go` | Changed i.issued_at → i.issue_date |
| Fix empty Payments tab (lazy load) | Done | `RenterDashboardView.vue` | paymentsFetched flag + proper data mapping |
| Fix empty Maintenance tab (lazy load) | Done | `RenterDashboardView.vue` | maintenanceFetched flag + proper data mapping |
| Fix navigation.myProfile i18n key | Done | `en/navigation.json`, `fr/navigation.json` | Added myProfile at top-level scope |
| Add missing FR translations (maintenance) | Done | `fr/renter.json` | dashboard.*, activeRequests, noPending, pendingRequests, etc. |
| Add missing FR translations (notifications) | Done | `fr/renter.json` | notifications.title/subtitle/recent/markAllRead/empty |
| Add missing FR translations (profile) | Done | `fr/renter.json` | profile.title/subtitle/profileSettings/personalInfo |
| Add missing FR translations (dashboard) | Done | `fr/renter.json` | dashboard.noRecentActivity |

---

## Build Status

| Check | Status | Date |
|-------|--------|------|
| `go build ./internal/modules/rental/...` | Pass | 2026-03-29 |
| `go build ./cmd/api/...` | Pass | 2026-03-29 |
| `go test ./internal/modules/rental/application/services/...` | Pass (178 tests) | 2026-03-29 |
| `npx vue-tsc --noEmit` | Pass | 2026-03-29 |

---

## Files Changed

| File | Changes |
|------|---------|
| `internal/modules/rental/infrastructure/repositories/renter_portal_repository.go` | Unit fields on lease structs, days_until_expiry, UrgencyBannerInfo, urgency banner computation, unit_id maintenance filter, document structs + queries |
| `internal/modules/rental/application/services/renter_portal_service.go` | Extended RenterPortalRepo interface, added GetRenterDocuments + GetDocumentDownloadURL service methods |
| `internal/modules/rental/application/services/renter_portal_service_test.go` | Added mock methods + 10 new document tests |
| `internal/modules/rental/presentation/handlers/renter_portal_handler.go` | GetMyDocuments + DownloadDocument handlers, unit_id param parsing |
| `internal/modules/rental/presentation/routes/renter_portal_routes.go` | Registered /me/documents and /me/documents/:id/download |
| `docs/api/openapi.yaml` | New paths, schemas (UrgencyBannerInfo, RenterDocumentInfo), updated lease + dashboard schemas |
| `frontend/maagi-ui/src/services/renterService.ts` | getMyDocuments() + downloadDocument() + urgency_banner type |
| `frontend/maagi-ui/src/features/renters/views/RenterDashboardView.vue` | Complete rewrite: tab-based "My Unit" dashboard with urgency banner, unit card, lazy-loaded tabs, unit_type formatter |
| `frontend/maagi-ui/src/shared/components/navigation/RenterNavigation.vue` | Simplified from 12 items to 4: Dashboard, Messages, Notifications, Profile |
| `frontend/maagi-ui/src/shared/components/NewFinalSidebar.vue` | Changed renter nav from EnhancedRenterNavigation to RenterNavigation |
| `frontend/maagi-ui/src/locales/enhanced/en/renter.json` | Added tabs.*, unit.*, documents.title/type/invoices/noDocuments keys |
| `frontend/maagi-ui/src/locales/enhanced/en/navigation.json` | Added top-level myProfile key |
| `frontend/maagi-ui/src/locales/enhanced/fr/renter.json` | FR translations: tabs, unit, documents, maintenance dashboard, notifications, profile, dashboard |
| `frontend/maagi-ui/src/locales/enhanced/fr/navigation.json` | Added top-level myProfile key |
