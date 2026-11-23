# Owner Portal Revamp — Implementation Progress

**Branch**: `fix/agency-bugs`
**Test User**: `francoisezorogou@gmail.com` / `password123` (tenant: `f71a4ee7-5a37-4dfa-9320-d487bd5d895a`)
**Proposal**: `docs/proposals/owner/portal-revamp/owner-portal-revamp.md`

---

## Phase 1: Unblock (Prerequisite Fixes)

| Task | Status | Files Changed | Notes |
|------|--------|---------------|-------|
| F1. Fix owner context resolution | Done | `owner_portal_handler.go` | Improved error messages with fmt.Errorf wrapping, nil owner check |
| F2. Fix payments view crash | Done | `OwnerPaymentsView.vue` | Dead route `owner-portal-home` → `owner-overview` |
| F3. Translate hardcoded strings | Done | `PropertyOwnerNavigation.vue`, `OwnerPortalSettingsView.vue`, `OwnerPaymentsView.vue`, `OwnerPortalHomeView.vue`, `en/owner.json`, `fr/owner.json` | ~30 hardcoded strings replaced with i18n |
| F4. Conditional tax center visibility | Done | `PropertyOwnerNavigation.vue`, `NewFinalSidebar.vue`, `useOwnerPortal.ts` | Props-based, fetched on sidebar mount |
| F5. Wire dashboard to real APIs | Done (verified) | Backend `/owners/me/home` already aggregates real data | Queries property_owners, rent_payments, activities, messages |
| F6. Owner-scoped tax dashboard | Done | `OwnerTaxCenterView.vue`, router, nav | Uses engagement endpoint for visibility |

## Phase 2: Core Redesign

| Task | Status | Files Changed | Notes |
|------|--------|---------------|-------|
| Role-aware router + /my/* redirects | Done | `router/index.ts`, 12 view/auth files | `/owner/*` routes + `/my/*` redirects + all route name refs updated |
| Pinia store + SSE composable (frontend) | Done | `stores/ownerDashboard.ts`, `composables/useSSE.ts`, `composables/useOwnerDashboardSSE.ts` | Generic SSE composable + owner-specific wrapper |
| Unified dashboard view | Done | `OwnerDashboardView.vue` | 5 KPI cards, activity feed, quick actions, SSE integration |
| SSE owner-dashboard stream (backend) | Done | `sse_handler.go`, `realtime_routes.go` | `GET /realtime/sse/owner-dashboard` with NATS wildcard subscriptions |
| Consolidated finances view | Done | `OwnerFinancesView.vue` | Tabs: payments, statements, expenses |
| Maintenance view | Done | `OwnerMaintenanceView.vue` | Cross-property maintenance with filters, status cards, SSE auto-refresh |
| Property detail view fixes | Done | `PropertyOverviewTab.vue`, `PropertyDetailHeader.vue`, `PropertyStatusBadge.vue`, `PropertyRentersTab.vue`, `PropertyMaintenanceTab.vue` | Fixed: duplicate owner, computed status, wired renters/maintenance tabs |
| Responsive navigation | Deferred | `PropertyOwnerNavigation.vue` | Current nav works; full redesign deferred |

## Phase 3: Backend Enhancements

| Task | Status | Files Changed | Notes |
|------|--------|---------------|-------|
| GET /owners/me/analytics | Done | `owner_portal_handler.go`, `portal_repository.go`, `owner_portal_service.go`, `owner_portal_repository.go` | Revenue/occupancy trends |
| GET /owners/me/maintenance | Done | Same files as analytics | SQL-level property_id filtering (moved from in-memory) |
| GET /owners/me/engagements | Done | Same files | For tax visibility check |
| SSE /realtime/sse/owner-dashboard | Done | `sse_handler.go`, `realtime_routes.go` | Route registered in existing SSE group |
| Wire /owners/me/home to real data | Done (verified) | Already aggregates real data | No changes needed |

## Phase 4: Annual Account Statement

| Task | Status | Files Changed | Notes |
|------|--------|---------------|-------|
| Backend aggregation endpoint | Done | `owner_portal_handler.go`, `portal_repository.go`, `owner_portal_service.go`, `owner_portal_repository.go`, `owner_portal_routes.go` | GET /owners/me/reports/annual-statement |
| PDF export endpoint | Not Started | HBS template + handler | GET /owners/me/reports/annual-statement/export |
| Frontend components | Done | `AnnualStatement.vue`, `AnnualStatementPropertySection.vue`, `AnnualStatementExpenses.vue`, `AnnualStatementKPIs.vue` | Collapsible, expandable, responsive, year selector, export button |
| i18n for report | Done | `en/owner.json`, `fr/owner.json` | Full EN/FR translations for all report labels |
| Types + API service | Done | `ownerPortal.ts`, `ownerPortalService.ts` | TypeScript types + getAnnualStatement/exportAnnualStatement |
| Navigation + routing | Done | `PropertyOwnerNavigation.vue`, `router/index.ts` | Route + nav link added |

## Phase 5: Polish & Bug Fixes

| Task | Status | Files Changed | Notes |
|------|--------|---------------|-------|
| Complete i18n audit | Done | All new views use `$t()` | Both EN and FR for all new components |
| Functional settings | Done | `OwnerPortalSettingsView.vue` | Language switch, notification toggles, profile display |
| Remove old views + dead code | Done | `OwnerPortalHomeView.vue` removed | Replaced by OwnerDashboardView |
| Fix renter_payment_status queries | Done | `owner_portal_repository.go` | Removed invalid tenant_id refs from 9 queries |
| Fix i18n deepMerge crash | Done | `src/plugins/i18n.ts` | Stale variable bug in recursive merge |
| Fix owner-user backfill | Done | Migration `20260327000001` | Backfill NULL user_id via email+tenant_id join |
| E2E tests | Done | `owner-portal.spec.ts` | Full owner journey with amadou.diop |
| Performance testing | Not Started | SSE reconnection, load times | Target <3s dashboard |

## Phase 6: Production Bug Fixes (2026-03-28/29)

### Property Detail View

| Bug | Fix | Files Changed | Notes |
|-----|-----|---------------|-------|
| Maintenance section not rendering | Fixed route name `owner-portal-maintenance` → `owner-maintenance` | `OwnerPropertyDetailView.vue` | Vue Router threw on invalid route name, crashing entire template block |
| Agency admin sees "Property Not Found" on owner property link | Fixed route name `owner-portal-property-detail` → `properties-detail` | `OwnerPropertiesTab.vue`, `OwnerPropertyCard.vue` | Agency components incorrectly used owner portal route name |

### Annual Statement

| Bug | Fix | Files Changed | Notes |
|-----|-----|---------------|-------|
| Monthly payment columns showing dashes | Use `COALESCE(rp.due_date, rp.period_start, rp.created_at)` for NULL due_date handling | `owner_portal_repository.go` | LEFT JOIN filter and EXTRACT(MONTH) both needed COALESCE |
| Paid amounts showing 0 for imported records | Read from JSONB `amount_paid`/`amount_due` columns, not legacy numeric `rent_amount`/`paid_amount` | `owner_portal_repository.go` | Table has dual columns: JSONB (current) + numeric (legacy, zeroed). Used `COALESCE(NULLIF((rp.amount_paid->>'amount')::numeric, 0), NULLIF(rp.rent_amount, 0), monthly_rent)` |
| Arrears showing 600k instead of 0 | Changed from theoretical formula (`monthly_rent * 12 - paid`) to only summing `status = 'overdue'` records | `owner_portal_repository.go` | Pre-generated `pending` records from imports are not real arrears |

### Finances View

| Bug | Fix | Files Changed | Notes |
|-----|-----|---------------|-------|
| Showing >9000 rows | Changed date filter to use `rp.due_date` directly with year start/end bounds | `owner_portal_handler.go`, `owner_portal_repository.go` | `DATE_TRUNC('month', COALESCE(...))` was unreliable; added `endOfYear` bound |

### SSE Real-time Updates

| Bug | Fix | Files Changed | Notes |
|-----|-----|---------------|-------|
| SSE subscriptions never matched events | Replaced broken `owner.financial.{tenantID}.{userID}` subjects with actual NATS subjects (`maintenance.request.>`, `payment.>`, etc.) + tenant_id filtering from payload | `sse_handler.go` | Published subjects have no tenant/user ID; old subscriptions matched nothing |
| SSE returning empty response (0 bytes) | Added `c.Writer.WriteHeaderNow()` + initial `: connected\n\n` flush before stream loop | `sse_handler.go` | Gin's `c.Stream` only sends headers on first write; with no NATS messages, EventSource saw empty response |
| ERR_INCOMPLETE_CHUNKED_ENCODING | Added separate Vite proxy rule for SSE with `timeout: 0`; added 25s heartbeat in backend | `vite.config.ts`, `sse_handler.go` | Vite proxy's 10s timeout killed long-lived SSE connections |
| EventSource reconnect spam on error | Added exponential backoff (2s → 4s → 8s → max 30s) with manual reconnect | `useOwnerDashboardSSE.ts` | Browser's EventSource auto-reconnects immediately with no backoff |
| Maintenance view not updating in real-time | Added SSE subscription via `useSSE` composable | `OwnerMaintenanceView.vue` | View was using polling only, not subscribed to SSE events |

### i18n

| Bug | Fix | Files Changed | Notes |
|-----|-----|---------------|-------|
| Missing `owner.maintenance.status.assigned` | Added `"assigned": "Assigned"` / `"Assignée"` | `en/owner.json`, `fr/owner.json` | Status was missing from maintenance status map |

### Architecture Improvements

| Change | Files Changed | Notes |
|--------|---------------|-------|
| Generic `useSSE` composable | `composables/useSSE.ts` | Reusable for any SSE endpoint: owner dashboard, notifications, messaging, renter portal. Configurable endpoint, events, auto-connect, backoff reconnect |
| `useOwnerDashboardSSE` refactored to thin wrapper | `composables/useOwnerDashboardSSE.ts` | Backward-compat wrapper around `useSSE` |
| SQL-level property_id filtering for maintenance | `owner_portal_repository.go`, `owner_portal_handler.go`, `owner_portal_service.go`, `portal_repository.go` | Moved from in-memory filtering to SQL WHERE clause |

---

## Known Issues (Not Yet Fixed)

| Issue | Severity | Notes |
|-------|----------|-------|
| `StreamNotifications` SSE handler has broken NATS subjects | Low | Same pattern as owner-dashboard: subscribes to `notification.{tenantID}.{userID}` but nothing publishes to that subject |
| `StreamMessagingUpdates` SSE handler has broken NATS subjects | Low | Same pattern: `messaging.{tenantID}.{userID}.>` doesn't match actual published subjects |
| PDF export for annual statement | Medium | Not started — requires HBS template |
| NATS container health check shows unhealthy | Low | Container health check misconfigured; NATS monitoring endpoint returns `status: ok` |

---

## Build Status

| Check | Status | Date |
|-------|--------|------|
| `go build ./internal/modules/owner/...` | Pass | 2026-03-29 |
| `go build ./internal/modules/realtime/...` | Pass | 2026-03-29 |
| `go test ./internal/modules/owner/application/services/...` | Pass | 2026-03-29 |

## Key Commits (Phase 6)

| Date | Hash | Description |
|------|------|-------------|
| 2026-03-28 | `db97d021` | fix: misc fixes for the owner portal |
| 2026-03-28 | `ed2c5d72` | fix: continue fixing the owner portal |
| 2026-03-28 | `19cfe87b` | fix: restore agency behavior and continue to fix owner portal bugs |
| 2026-03-29 | `07377cf9` | fix: resolve sse errors (wip) |
| 2026-03-29 | `f55b1a54` | fix: improve sse support |
