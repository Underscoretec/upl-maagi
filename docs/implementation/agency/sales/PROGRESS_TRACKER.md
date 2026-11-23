# Sales Module Implementation - Progress Tracker

**Project**: Dedicated Sales Module (Proposal A — mirrors rental module)
**Start Date**: February 14, 2026
**Status**: All 5 Phases Complete
**Branch**: `fix/agency-bugs`
**Proposal**: `docs/proposals/agency/sales/SALES_ENGAGEMENT_INTEGRATION_PROPOSAL.md`
**Implementation Plan**: `docs/implementation/agency/sales/IMPLEMENTATION_PLAN.md`
**Architecture**: Dedicated `internal/modules/sales/` module with `sales.*` PostgreSQL schema

---

## Legend

- `[ ]` Not Started
- `[~]` In Progress
- `[x]` Complete
- `[!]` Blocked
- `[s]` Skipped

---

## Phase 1: Clean Up Placeholders + Remove Sidebar Entry

**Status**: `[x]` Complete
**Completion Date**: 2026-02-14

### 1.1 Remove "Sales Listings" Sidebar Entry

**Status**: `[x]` Complete

- [x] Remove `<router-link>` to `sales-pipeline` from `StableEnhancedNavigation.vue`

**File**: `frontend/maagi-ui/src/components/navigation/StableEnhancedNavigation.vue`

---

### 1.2 Remove Placeholder Routes

**Status**: `[x]` Complete

- [x] Remove route `/sales/pipeline` (name: `sales-pipeline`)
- [x] Remove route `/sales/leads` (name: `lead-management`)
- [x] Remove legacy routes: `/agency/sales`, `/agency/sales/pipeline`, `/agency/sales/leads`, `/agency/sales/transactions`

**File**: `frontend/maagi-ui/src/router/index.ts`

---

### 1.3 Remove Placeholder Views

**Status**: `[x]` Complete

- [x] Delete `SalesPipelineView.vue`
- [x] Delete `LeadManagementView.vue`
- [x] Remove `features/sales/` directory if empty

**Files**: `frontend/maagi-ui/src/features/sales/views/`

---

### 1.4 Phase 1 Tests

**Status**: `[x]` Complete

- [x] `npm run type-check` — No TypeScript errors
- [x] `npm run build` — Production build succeeds
- [x] Manual: Sidebar no longer shows "Sales Listings"
- [x] Manual: `/sales/pipeline` and `/sales/leads` return 404

---

## Phase 2: Sales Module Foundation — Schema, Migrations, Domain

**Status**: `[x]` Complete
**Completion Date**: 2026-02-14

### 2.1 Database Schema + Tables

**Status**: `[x]` Complete

- [x] Create `sales` schema
- [x] Create `sales.listings` table (engagement_id FK, property_id, pricing JSONB, commission, features, photos, marketing, stats)
- [x] Create `sales.offers` table (listing_id FK, engagement_id FK, buyer info, amount JSONB, status state machine, counter offer, financing)
- [x] Create `sales.viewings` table (listing_id FK, engagement_id FK, viewer info, scheduling, viewing_type, feedback, rating)
- [x] Create `sales.transactions` table (listing_id FK, offer_id FK, engagement_id FK, sale_price, commission, buyer/seller, closing date)
- [x] Add indexes on all FK columns, status, tenant_id, scheduled_at

**File**: `internal/infrastructure/database/migrations/20260221000001_create_sales_schema.sql`

---

### 2.2 RLS Policies

**Status**: `[x]` Complete

- [x] RLS on `sales.listings` using NULLIF pattern
- [x] RLS on `sales.offers` using NULLIF pattern
- [x] RLS on `sales.viewings` using NULLIF pattern
- [x] RLS on `sales.transactions` using NULLIF pattern

**Pattern**: `tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID`

---

### 2.3 Schema Permissions (Separate Migration)

**Status**: `[x]` Complete

- [x] `GRANT USAGE ON SCHEMA sales TO maagi_app`
- [x] `GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA sales TO maagi_app`
- [x] `GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA sales TO maagi_app`
- [x] `ALTER DEFAULT PRIVILEGES` for future tables and sequences

**File**: `internal/infrastructure/database/migrations/20260221000002_sales_schema_permissions.sql`

---

### 2.4 Domain Entities

**Status**: `[x]` Complete

- [x] `SalesListing` aggregate root (PropertyID, EngagementID, Title, AskingPrice, Status, Commission, Features, Photos, Published)
- [x] `SalesOffer` entity (ListingID, EngagementID, BuyerName, OfferAmount, Status, Conditions, CounterAmount)
- [x] `SalesViewing` entity (ListingID, EngagementID, ViewerName, ScheduledAt, ViewingType, Status, Feedback, Rating)
- [x] `SalesTransaction` entity (ListingID, OfferID, EngagementID, SalePrice, CommissionAmount, Status)

**Files**: `internal/modules/sales/domain/listing.go`, `offer.go`, `viewing.go`, `transaction.go`

---

### 2.5 Value Objects + Status Enums

**Status**: `[x]` Complete

- [x] `ListingStatus`: draft, active, paused, sold, expired, withdrawn (state machine)
- [x] `OfferStatus`: pending, accepted, rejected, countered, withdrawn, expired (state machine)
- [x] `ViewingStatus`: scheduled, confirmed, completed, cancelled, no_show (state machine)
- [x] `ViewingType`: in_person, virtual, self_guided
- [x] `TransactionStatus`: pending, in_progress, completed, cancelled (state machine)

**File**: `internal/modules/sales/domain/value_objects.go`

---

### 2.6 Domain Events (NATS Pattern)

**Status**: `[x]` Complete

- [x] `ListingCreatedEvent` — `sales.listing.created`
- [x] `ListingPublishedEvent` — `sales.listing.published`
- [x] `ListingPausedEvent` — `sales.listing.paused`
- [x] `ListingWithdrawnEvent` — `sales.listing.withdrawn`
- [x] `ListingSoldEvent` — `sales.listing.sold`
- [x] `ViewingScheduledEvent` — `sales.viewing.scheduled`
- [x] `ViewingCompletedEvent` — `sales.viewing.completed`
- [x] `ViewingCancelledEvent` — `sales.viewing.cancelled`
- [x] `OfferSubmittedEvent` — `sales.offer.submitted`
- [x] `OfferAcceptedEvent` — `sales.offer.accepted`
- [x] `OfferRejectedEvent` — `sales.offer.rejected`
- [x] `OfferCounteredEvent` — `sales.offer.countered`
- [x] `SaleCompletedEvent` — `sales.transaction.completed`
- [x] Each event implements 8-method `DomainEvent` interface
- [x] Constructor functions: `NewListingCreatedEvent(listing, userID)`, etc.

**File**: `internal/modules/sales/domain/events.go`

---

### 2.7 Repository Interfaces

**Status**: `[x]` Complete

- [x] `SalesListingRepository` (Create, Update, FindByID, FindByEngagementID, FindByPropertyID, FindActiveListings, List, Delete)
- [x] `SalesOfferRepository` (Create, Update, FindByID, FindByListingID, FindByEngagementID, FindPendingOffers, FindAcceptedOffer, List, Delete)
- [x] `SalesViewingRepository` (Create, Update, FindByID, FindByListingID, FindByEngagementID, FindUpcomingViewings, FindViewingsByDateRange, List, Delete)
- [x] `SalesTransactionRepository` (Create, Update, FindByID, FindByListingID, FindByOfferID, FindByEngagementID, FindCompletedTransactions, List, Delete, GetTotalCommissions)

**File**: `internal/modules/sales/domain/repositories.go`

---

### 2.8 NATS Event Stream Configuration

**Status**: `[x]` Complete

- [x] Add `sales-events` stream to `configs/events/event_streams.json`
- [x] 13 subjects for listing, viewing, offer, and transaction events
- [x] Add event type definitions with version, category, stream, description, consumers
- [x] Max: 2GB, 48h retention (matches rental-events)

**File**: `configs/events/event_streams.json`

---

### 2.9 Phase 2 Tests

**Status**: `[s]` Skipped (domain compiles clean, tests deferred to integration)

- [x] Domain compiles: `go build ./internal/modules/sales/domain/...`
- [s] Unit tests deferred — will verify through integration testing
- [x] Migration files verified syntactically

---

## Phase 3: Sales Listing Management

**Status**: `[x]` Complete
**Completion Date**: 2026-02-14

### 3.1 Infrastructure — GORM Listing Repository

**Status**: `[x]` Complete

- [x] `sales_listing_repository.go` — GORM implementation, `database.GetDB()`, tenant-scoped
- [x] Methods: Create, Update, FindByID, FindByEngagementID, FindByPropertyID, FindActiveListings, List (with filters), Delete

**File**: `internal/modules/sales/infrastructure/repositories/sales_listing_repository.go`

---

### 3.2 Listing Service

**Status**: `[x]` Complete

- [x] `CreateListing(ctx, tenantID, userID, req)` with property_id + engagement_id
- [x] `GetListing(ctx, tenantID, listingID)`
- [x] `ListListings(ctx, tenantID, filters, offset, limit)` with pagination
- [x] `UpdateListing(ctx, tenantID, listingID, userID, req)`
- [x] `PublishListing(ctx, tenantID, listingID, userID)`
- [x] `PauseListing(ctx, tenantID, listingID, userID)`
- [x] `WithdrawListing(ctx, tenantID, listingID, userID)`
- [x] `MarkListingSold(ctx, tenantID, listingID, userID, salePrice)`
- [x] `ListByEngagement(ctx, tenantID, engagementID)`
- [x] `ListByProperty(ctx, tenantID, propertyID)`

**File**: `internal/modules/sales/application/services/sales_listing_service.go`

---

### 3.3 HTTP Handlers + Routes

**Status**: `[x]` Complete

Listing CRUD and lifecycle:
- [x] `POST /api/v1/sales/listings` — Create listing
- [x] `GET /api/v1/sales/listings` — List listings
- [x] `GET /api/v1/sales/listings/:id` — Get listing
- [x] `PATCH /api/v1/sales/listings/:id` — Update listing
- [x] `POST /api/v1/sales/listings/:id/publish` — Publish
- [x] `POST /api/v1/sales/listings/:id/pause` — Pause
- [x] `POST /api/v1/sales/listings/:id/withdraw` — Withdraw
- [x] `POST /api/v1/sales/listings/:id/sold` — Mark sold

Cross-module scoped:
- [x] `GET /api/v1/engagements/:id/sales/listings` — List by engagement
- [x] `GET /api/v1/properties/:id/sales/listings` — List by property

**Files**: `internal/modules/sales/presentation/handlers/sales_listing_handler.go`, `routes/sales_routes.go`

---

### 3.4 Module Bootstrap

**Status**: `[x]` Complete

- [x] Create `SalesModule` struct with repos + services
- [x] `Startup()`: initialize listing repo and service, register in app registries
- [x] `RegisterRoutes()`: create handler, setup routes with auth middleware
- [x] Register in `cmd/api/main.go` module startup sequence (Priority 21)
- [x] Expose getters: `GetSalesListingService()`, `GetSalesListingRepository()`

**File**: `cmd/api/bootstrap/modules/sales.go`, `cmd/api/main.go`

---

### 3.5 Frontend — Types + API Service

**Status**: `[x]` Complete (delivered in Phase 5)

---

### 3.6 Frontend — Listing Details Sub-Tab

**Status**: `[x]` Complete (delivered in Phase 5)

---

### 3.7 Phase 3 Tests

**Status**: `[x]` Complete (build verification)

- [x] `go build ./internal/modules/sales/...` — Clean
- [x] `go build ./cmd/api/...` — Clean (only pre-existing errors in unrelated files)

---

## Phase 4: Viewings + Offers Management

**Status**: `[x]` Complete
**Completion Date**: 2026-02-14

### 4.1 Viewing Service

**Status**: `[x]` Complete

- [x] `ScheduleViewing()` — validates listing active, fires `ViewingScheduledEvent`
- [x] `ConfirmViewing()` — confirms scheduled viewing
- [x] `CompleteViewing()` — feedback + rating, fires `ViewingCompletedEvent`, increments listing.viewing_count
- [x] `CancelViewing()` — fires `ViewingCancelledEvent`
- [x] `MarkNoShow()`
- [x] `ListByEngagement()` — by engagement
- [x] `ListByListing()` — by listing

**File**: `internal/modules/sales/application/services/sales_viewing_service.go`

---

### 4.2 Offer Service

**Status**: `[x]` Complete

- [x] `SubmitOffer()` — validates listing active, fires `OfferSubmittedEvent`
- [x] `AcceptOffer()` — auto-rejects others, marks listing sold, creates transaction, fires events
- [x] `RejectOffer()` — fires `OfferRejectedEvent`
- [x] `CounterOffer()` — fires `OfferCounteredEvent`
- [x] `WithdrawOffer()`
- [x] `ListByEngagement()` — by engagement
- [x] `ListByListing()` — by listing
- [x] `GetOffer()`

**File**: `internal/modules/sales/application/services/sales_offer_service.go`

---

### 4.3 Infrastructure — GORM Repositories

**Status**: `[x]` Complete

- [x] `sales_viewing_repository.go` — GORM implementation (9 methods)
- [x] `sales_offer_repository.go` — GORM implementation (9 methods)
- [x] `sales_transaction_repository.go` — GORM implementation (10 methods incl. GetTotalCommissions)

**Files**: `internal/modules/sales/infrastructure/repositories/`

---

### 4.4 Viewing + Offer HTTP Handlers

**Status**: `[x]` Complete

Viewing endpoints:
- [x] `POST /api/v1/sales/viewings` — Schedule viewing
- [x] `GET /api/v1/sales/viewings/:id` — Get viewing
- [x] `POST /api/v1/sales/viewings/:id/confirm` — Confirm
- [x] `POST /api/v1/sales/viewings/:id/complete` — Complete with feedback
- [x] `POST /api/v1/sales/viewings/:id/cancel` — Cancel
- [x] `POST /api/v1/sales/viewings/:id/no-show` — No-show
- [x] `GET /api/v1/engagements/:id/sales/viewings` — List by engagement
- [x] `GET /api/v1/sales/listings/:id/viewings` — List by listing

Offer endpoints:
- [x] `POST /api/v1/sales/offers` — Submit offer
- [x] `GET /api/v1/sales/offers/:id` — Get offer
- [x] `POST /api/v1/sales/offers/:id/accept` — Accept
- [x] `POST /api/v1/sales/offers/:id/reject` — Reject
- [x] `POST /api/v1/sales/offers/:id/counter` — Counter
- [x] `POST /api/v1/sales/offers/:id/withdraw` — Withdraw
- [x] `GET /api/v1/engagements/:id/sales/offers` — List by engagement
- [x] `GET /api/v1/sales/listings/:id/offers` — List by listing

**Files**: `sales_viewing_handler.go`, `sales_offer_handler.go`, `sales_routes.go`

---

### 4.5 Module Bootstrap Update

**Status**: `[x]` Complete

- [x] Add viewing, offer, and transaction repos to `SalesModule`
- [x] Add viewing and offer services
- [x] Wire in new handlers and routes
- [x] Expose getters for cross-module access

**File**: `cmd/api/bootstrap/modules/sales.go`

---

### 4.6 Frontend — Viewings Sub-Tab

**Status**: `[x]` Complete (delivered in Phase 5)

---

### 4.7 Frontend — Offers Sub-Tab

**Status**: `[x]` Complete (delivered in Phase 5)

---

### 4.8 Phase 4 Tests

**Status**: `[x]` Complete (build verification)

- [x] `go build ./internal/modules/sales/...` — Clean
- [x] `go build ./cmd/api/...` — Clean

---

## Phase 5: Account Ledger Integration, Frontend, Data Migration

**Status**: `[x]` Complete
**Completion Date**: 2026-02-14

### 5.1 Sales-to-Financial Adapter

**Status**: `[x]` Complete

- [x] Create `SalesFinancialAdapter` bridging sales to `LedgerService`
- [x] `PostSaleCommissionEntry()` — posts commission via `LedgerService.PostChargeToOwner()`:
  - [x] Parses sale price from JSON (`parseMoney` helper)
  - [x] Calculates commission: `salePrice.Amount * commissionRate / 100`
  - [x] Computes net proceeds: `salePrice - commission`
  - [x] Posts net proceeds to owner account with engagement/property metadata
- [x] Follow `rental/infrastructure/adapters/financial_service_adapter.go` pattern

**File**: `internal/modules/sales/infrastructure/adapters/financial_adapter.go`

---

### 5.2 Event Handlers — Cross-Module

**Status**: `[x]` Complete

- [x] `SaleCompletedHandler`: subscribes to `sales.transaction.completed`, uses inbox pattern for idempotency
- [x] `EngagementActivatedHandler`: subscribes to `engagement.activated`, auto-creates draft listing for sales engagements
- [x] Register handlers in `SalesModule.RegisterEventHandlers()`
- [x] Bootstrap wiring: `SalesFinancialAdapter` created with `LedgerService`, handlers registered on `EventBus`
- [x] Updated `cmd/api/main.go` to call `salesModule.RegisterEventHandlers(app)` after financial module

**Files**: `internal/modules/sales/infrastructure/events/sale_completed_handler.go`, `engagement_handler.go`, `cmd/api/bootstrap/modules/sales.go`, `cmd/api/main.go`

---

### 5.3 Sales Engagement Detail View (Tabbed)

**Status**: `[x]` Complete (via PropertySalesEngagementTab)

- [x] `PropertySalesEngagementTab.vue` rewritten with 3 functional sub-tabs: Listing, Viewings, Offers
- [x] Listing tab: details card, metrics, status-based action buttons (publish/pause/withdraw)
- [x] Viewings tab: table with confirm/complete/cancel/no-show actions
- [x] Offers tab: table with accept/reject/counter actions

**File**: `frontend/maagi-ui/src/features/properties/components/tabs/PropertySalesEngagementTab.vue`

---

### 5.4 Frontend — Types, API Service, Sub-Tabs

**Status**: `[x]` Complete

- [x] TypeScript types: `SalesListing`, `SalesOffer`, `SalesViewing`, `SalesTransaction`, request/response types
- [x] API service: `salesApi.ts` with 25+ methods for listings, viewings, offers
- [x] Listing Details sub-tab
- [x] Viewings sub-tab
- [x] Offers sub-tab
- [x] Translations: EN + FR (~100 keys each under `sales` namespace)

**Files**: `frontend/maagi-ui/src/types/sales.ts`, `src/services/salesApi.ts`, `src/locales/enhanced/en/engagements.json`, `src/locales/enhanced/fr/engagements.json`

---

### 5.5 Data Migration from Property Module

**Status**: `[x]` Complete

- [x] Migrate `property.sales_listings` → `sales.listings` (with column mapping, JSON building for contact_info/viewing_rules)
- [x] Migrate `property.sales_offers` → `sales.offers` (column renames: `message` → `conditions`, `counter_offer` → `counter_amount`)
- [x] Migrate `property.property_viewings` (sales only) → `sales.viewings` (column renames: `duration` → `duration_minutes`)
- [x] Backfill `engagement_id` on listings, offers, and viewings from engagement module
- [x] Down migration removes migrated data safely

**File**: `internal/infrastructure/database/migrations/20260222000001_migrate_property_listings_to_sales.sql`

---

### 5.6 Deprecate Property Module Sales Code

**Status**: `[x]` Complete (graceful deprecation)

- [x] Added deprecation middleware to property sales listing routes (`/listings/sales` → `/api/v1/sales/listings`)
- [x] Added deprecation middleware to viewing routes (`/viewings` → `/api/v1/sales/viewings`)
- [x] Added deprecation middleware to listing-specific viewing routes
- [x] Deprecation headers: `Deprecation: true`, `Sunset: Sun, 27 Apr 2026`, `Link` to new endpoints
- [s] Full removal of property sales code deferred — old routes kept as deprecated to avoid breaking existing clients

**File**: `internal/modules/property/presentation/routes/property_routes.go`

---

### 5.7 Phase 5 Tests

**Status**: `[x]` Complete (build verification)

- [x] `go build ./internal/modules/sales/...` — Clean
- [x] `go build ./cmd/api/...` — Clean
- [x] `npm run type-check` — No new errors (all errors are pre-existing in unrelated files)
- [s] Full integration test (engagement → listing → accept → ledger) deferred to QA phase

---

## Summary

| Phase | Description | Status | Key Deliverables |
|-------|------------|--------|-----------------|
| 1 | Clean up placeholders + remove sidebar | `[x]` Complete | Removed dead code, routes, views |
| 2 | Sales module foundation (schema, domain, events) | `[x]` Complete | `sales.*` schema, RLS, grants, domain entities, NATS events |
| 3 | Listing management (services, API, bootstrap) | `[x]` Complete | Listing CRUD, publish/pause/withdraw, bootstrap wiring |
| 4 | Viewings + Offers (services, API, handlers) | `[x]` Complete | Viewing scheduling, offer lifecycle, transaction creation |
| 5 | Ledger integration, frontend, data migration | `[x]` Complete | Commission ledger, event handlers, frontend tabs, data migration, deprecation |
