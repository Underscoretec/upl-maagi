# Sales Engagement Integration — Implementation Plan

**Date**: February 14, 2026
**Status**: Approved — Proposal A: Dedicated Sales Module
**Branch**: `fix/agency-bugs`
**Proposal**: `docs/proposals/agency/sales/SALES_ENGAGEMENT_INTEGRATION_PROPOSAL.md`
**Architecture**: Dedicated `internal/modules/sales/` module with `sales.*` PostgreSQL schema (mirrors `rental` module pattern)

---

## Table of Contents

1. [Overview](#overview)
2. [Existing Code Audit](#existing-code-audit)
3. [Structural Inconsistency Analysis](#structural-inconsistency-analysis)
4. [Architectural Proposals](#architectural-proposals)
5. [Proposal Comparison Matrix](#proposal-comparison-matrix)
6. [Lifecycle Mapping](#lifecycle-mapping)
7. [Phase 1: Clean Up Placeholders + Remove Sidebar Entry](#phase-1-clean-up-placeholders--remove-sidebar-entry)
8. [Phase 2: Sales Module Foundation — Schema, Migrations, Domain](#phase-2-sales-module-foundation--schema-migrations-domain)
9. [Phase 3: Sales Listing Management](#phase-3-sales-listing-management)
10. [Phase 4: Viewings + Offers Management](#phase-4-viewings--offers-management)
11. [Phase 5: Account Ledger Integration, Frontend, Data Migration](#phase-5-account-ledger-integration-frontend-data-migration)
12. [NATS Event Stream Configuration](#nats-event-stream-configuration)
13. [Critical Files Reference](#critical-files-reference)
14. [Testing Strategy](#testing-strategy)
15. [Verification](#verification)

---

## Overview

The engagement module is fully operational with three types: rental, sales, tax. However, the sales workflow is incomplete:

- The sidebar has a "Sales Listings" entry pointing to a Phase 4 placeholder (`SalesPipelineView.vue`)
- `PropertySalesEngagementTab.vue` has three sub-tabs (Listing Details, Viewings, Offers) — all placeholders
- The **property module already contains a full sales listing implementation** (domain entities, repositories, services, handlers, routes, DB tables) that is not connected to the engagement system

**Important**: The original plan assumed no backend entities existed for listings, viewings, or offers. A code audit revealed this is incorrect — the property module has a substantial implementation that must be accounted for.

---

## Existing Code Audit

### What Already Exists in the Property Module

The property module (`internal/modules/property/`) contains a complete sales listing implementation:

#### Database Tables (in `property.*` schema)

| Table | Migration | Key Columns |
|-------|-----------|-------------|
| `property.sales_listings` | `20250913000006` | id, tenant_id, property_id, listing_type, status, price (JSONB), description, commission_rate, minimum_offer, contact_info (embedded), viewing_rules (embedded), marketing_channels, featured_until, view/inquiry/viewing counts |
| `property.sales_offers` | `20250913000006` | id, tenant_id, listing_id (FK to sales_listings), buyer_id, offer_amount (JSONB), status, conditions, cash_offer, financing_type, down_payment, counter_offer |
| `property.rental_listings` | `20250913000006` | id, tenant_id, property_id, monthly_rent, security_deposit, min/max_lease_term, utilities, pets/smoking |
| `property.rental_applications` | `20250913000006` | id, tenant_id, listing_id (FK to rental_listings), applicant_id, personal/financial/employment info |
| `property.property_viewings` | `20250913000006` | id, tenant_id, listing_id, viewer_id, scheduled_at, duration, status, viewing_type, viewer contact, rating, feedback |

#### Domain Entities

**File**: `internal/modules/property/domain/listing.go` (427 lines)

| Entity | Type | Description |
|--------|------|-------------|
| `SalesListing` | AggregateRoot | Full listing with price, commission, contact info, viewing rules, marketing, stats |
| `SalesOffer` | Entity | Offers with amount, financing, conditions, counter-offer support |
| `RentalListing` | AggregateRoot | Rental listing with rent, terms, deposit, utilities |
| `RentalApplication` | Entity | Full applicant profile with employment, references, rental history |
| `PropertyViewing` | Entity | Shared between sales and rental, with scheduling, rating, feedback |

**Enums and Value Objects**:
- `ListingType`: sale, rental
- `ListingStatus`: draft, active, paused, sold, rented, expired, withdrawn
- `OfferStatus`: pending, accepted, rejected, countered, expired, withdrawn
- `ViewingStatus`: scheduled, confirmed, completed, cancelled, no_show
- `ViewingType`: in_person, virtual, self_guided
- `ContactInfo`: name, phone, email, whatsapp, preferred_contact
- `ViewingRules`: days, time range, notice required, max group size, requires approval

#### Repository Interfaces

**File**: `internal/modules/property/domain/repositories.go`

| Interface | Methods |
|-----------|---------|
| `SalesListingRepository` | Save, FindByID, Delete, FindByProperty, FindByStatus, FindActive, FindExpiring, SearchListings, FindByPriceRange, FindByIDWithProperty, FindByIDWithOffers, GetListingStats, CountByAgent |
| `RentalListingRepository` | Save, FindByID, Delete, FindByProperty, FindByStatus, FindActive, FindExpiring, SearchListings, FindByRentRange, FindByIDWithProperty, FindByIDWithApplications, GetListingStats, CountByAgent |
| `PropertyViewingRepository` | Save, FindByID, Delete, FindByListing, FindByViewer, FindByDate, FindByStatus, FindConflicts, FindUpcoming, CountByProperty, GetViewingStats |

#### Application Service

**File**: `internal/modules/property/application/services/listing_service.go` (670 lines)

`ListingService` with methods:
- `CreateSalesListing`, `GetSalesListing`, `UpdateSalesListing`, `ListActiveSalesListings`, `SearchSalesListings`
- `CreateRentalListing`, `GetRentalListing`, `UpdateRentalListing`, `ListActiveRentalListings`, `SearchRentalListings`
- `ScheduleViewing`, `GetViewing`, `ConfirmViewing`, `CompleteViewing`, `CancelViewing`, `ListViewingsByListing`

#### Infrastructure (GORM Repositories)

| File | Table |
|------|-------|
| `property/infrastructure/repositories/sales_listing_repository.go` | `property.sales_listings` |
| `property/infrastructure/repositories/rental_listing_repository.go` | `property.rental_listings` |
| `property/infrastructure/repositories/property_viewing_repository.go` | `property.property_viewings` |

#### HTTP Handlers and Routes

**File**: `property/presentation/handlers/listing_handler.go`
**File**: `property/presentation/routes/property_routes.go`

| Route | Method | Handler |
|-------|--------|---------|
| `/api/v1/listings/sales` | POST | CreateSalesListing |
| `/api/v1/listings/sales` | GET | ListActiveSalesListings |
| `/api/v1/listings/sales/:id` | GET | GetSalesListing |
| `/api/v1/listings/sales/:id` | PUT | UpdateSalesListing |
| `/api/v1/listings/sales/search` | POST | SearchSalesListings |
| `/api/v1/listings/rentals` | POST | CreateRentalListing |
| `/api/v1/listings/rentals` | GET | ListActiveRentalListings |
| `/api/v1/listings/rentals/:id` | GET | GetRentalListing |
| `/api/v1/listings/rentals/:id` | PUT | UpdateRentalListing |
| `/api/v1/listings/rentals/search` | POST | SearchRentalListings |
| `/api/v1/viewings` | POST | ScheduleViewing |
| `/api/v1/viewings/:id/confirm` | POST | ConfirmViewing |
| `/api/v1/viewings/:id/complete` | POST | CompleteViewing |
| `/api/v1/viewings/:id/cancel` | POST | CancelViewing |
| `/api/v1/listings/:listing_id/viewings` | GET | ListViewingsByListing |

#### Bootstrap Wiring

**File**: `cmd/api/bootstrap/modules/property.go`

The `PropertyModule` bootstraps `SalesListingRepository`, `RentalListingRepository`, `PropertyViewingRepository`, `ListingService`, and `ListingHandler`. It exposes `GetSalesListingRepository()` and `GetListingService()` for cross-module access.

### What Does NOT Exist

- **No `engagement_id` FK** on `property.sales_listings` — unlike `rental.leases` which has `engagement_id`
- **No link** between `SalesListing` and `Engagement` in domain or DB
- **No sales-specific domain events** — unlike the engagement module which has `EngagementCreatedEvent`, etc.
- **No RLS policies** on the listing tables (unlike engagement tables which have `tenant_isolation` RLS)
- **No `sales` module** at `internal/modules/sales/` — sales code is embedded in the property module

---

## Structural Inconsistency Analysis

### Current Architecture

```
RENTAL WORKFLOW (engagement → separate module → separate schema):
  Engagement (engagement module, engagement.engagements)
      └── Lease (rental module, rental.leases)              ← SEPARATE MODULE + SCHEMA
          └── Renter Account (financial module, financial.*) ← SEPARATE MODULE + SCHEMA
          └── Ledger Entry (financial module, financial.*)   ← SEPARATE MODULE + SCHEMA
          └── Maintenance (maintenance module, maintenance.*)← SEPARATE MODULE + SCHEMA

TAX WORKFLOW (engagement → separate module → separate schema):
  Engagement (engagement module, engagement.engagements)
      └── Tax Account (tax module, tax.*)                   ← SEPARATE MODULE + SCHEMA

SALES WORKFLOW (what exists today — NO engagement link):
  SalesListing (property module, property.sales_listings)   ← NO engagement_id FK
  SalesOffer (property module, property.sales_offers)       ← FK to listing_id only
  PropertyViewing (property module, property.property_viewings) ← FK to listing_id only
```

### Key Observations

1. **Rental** has its own top-level module (`internal/modules/rental/`) with its own DB schema (`rental.*`), its own domain entities, and its own DDD layers. Leases link back to engagements via `engagement_id` FK.

2. **Tax** has its own top-level module (`internal/modules/tax/`) with its own DB schema (`tax.*`), its own domain entities, and its own DDD layers.

3. **Sales** has NO dedicated module. Its entities (SalesListing, SalesOffer, PropertyViewing) live inside the **property module** under the `property.*` schema. There is no `engagement_id` FK linking them to engagements.

4. The **property module** acts as a catch-all: it owns the property aggregate AND the listing/viewing/offer sub-aggregates for both sales and rental. Meanwhile, the actual rental workflow entities (leases, renters) live in a separate `rental` module.

5. **`PropertyViewing`** is shared/polymorphic — it references `listing_id` which can be either a sales listing or rental listing.

---

## Architectural Proposals

### Proposal A: Dedicated `sales` module with own schema (mirror `rental` pattern exactly)

Create `internal/modules/sales/` as a peer to `rental/` and `tax/`, with its own DB schema `sales.*`.

**Module structure:**
```
internal/modules/sales/
├── domain/
│   ├── listing.go              # SalesListing aggregate (move from property)
│   ├── offer.go                # Offer entity (move from property)
│   ├── viewing.go              # SalesViewing entity (move from property)
│   ├── listing_status.go       # Status enum + state machine
│   ├── offer_status.go         # Offer status enum + transitions
│   ├── events.go               # Sales domain events
│   └── repositories.go         # Repository interfaces
├── application/
│   └── services/
│       ├── listing_service.go  # Move + extend from property
│       ├── offer_service.go    # Offer lifecycle (new business logic)
│       └── viewing_service.go  # Move + extend from property
├── infrastructure/
│   └── repositories/
│       ├── listing_repository.go
│       ├── offer_repository.go
│       └── viewing_repository.go
└── presentation/
    ├── handlers/
    │   ├── listing_handler.go
    │   ├── offer_handler.go
    │   └── viewing_handler.go
    └── routes/
        └── sales_routes.go
```

**DB migration**: Create new tables in `sales.*` schema, migrate data from `property.sales_listings` / `property.sales_offers` / `property.property_viewings`, add `engagement_id` FK. Deprecate the old `property.*` tables.

**Pros:**
- Perfectly mirrors the `rental` module: each engagement type has its own module + schema
- Clean DDD boundaries — sales is its own bounded context with its own aggregate roots
- Consistent module topology: `engagement` is the parent, `sales`/`rental`/`tax` are the child modules
- Each module can evolve independently (sales might need marketing channels, syndication, etc.)
- Clear ownership of domain logic — no ambiguity about which module is canonical

**Cons:**
- **Most work** — requires moving domain entities, repositories, services, handlers out of property module
- Requires DB migration to either move tables or create new ones and backfill
- Duplicates some viewing logic that's shared between sales and rental (viewings in property are polymorphic today)
- Breaks existing `/api/v1/listings/sales/*` API routes (need deprecation or redirect)
- `PropertyViewing` is currently shared between sales and rental — splitting it creates two viewing entities

---

### Proposal B: Link existing property entities to engagement via `engagement_id` FK (minimal change)

Keep `SalesListing`, `SalesOffer`, and `PropertyViewing` in the `property` module where they already live. Add `engagement_id` FK to `property.sales_listings` (same pattern as `rental.leases.engagement_id`).

**Data flow after change:**
```
SALES WORKFLOW (after Proposal B):
  Engagement (engagement module, engagement.engagements)
      └── SalesListing (property module, property.sales_listings)  ← ADD engagement_id FK
          └── SalesOffer (property module, property.sales_offers)  ← already FK to listing_id
          └── PropertyViewing (property module, property.property_viewings) ← already FK to listing_id
```

**Changes:**
- Migration: `ALTER TABLE property.sales_listings ADD COLUMN engagement_id UUID REFERENCES engagement.engagements(id)`
- Add `EngagementID` field to `SalesListing` domain entity (same pattern as `Lease.EngagementID`)
- Update `ListingService.CreateSalesListing` to accept and set `engagement_id`
- Frontend: wire the property detail sales tab to use existing `/api/v1/listings/sales/*` APIs
- Remove placeholder views + sidebar entry (Phase 1 from existing plan)

**Pros:**
- **Least work** — reuses all existing code, just adds a FK column
- No table migrations, no entity moves, no API route changes
- Existing listing/viewing/offer code is already tested and wired
- Follows the exact same pattern as `rental.leases.engagement_id` — downstream entity in its own module gets a FK back to engagement
- `PropertyViewing` stays shared (polymorphic) — no duplication

**Cons:**
- Sales entities stay in the `property` module, not in a dedicated `sales` module — structural asymmetry with `rental` which has its own module
- The `property` module becomes a "catch-all" for listing-related concerns (it already has `MaintenanceRequest` in it too)
- No dedicated `sales.*` DB schema — tables stay in `property.*`
- Harder to add sales-specific domain events since the domain lives in property module
- The `rental` module is a first-class module with 20+ domain files; sales is tucked inside property with 3-4 files

---

### Proposal C: Create `sales` module as facade over existing property tables (hybrid)

Create `internal/modules/sales/` as a proper module, but instead of moving DB tables, have it use the existing `property.sales_listings`, `property.sales_offers`, and `property.property_viewings` tables. The sales module owns the domain logic and services; the property module retains the tables and basic repository implementations.

**Module structure:**
```
internal/modules/sales/
├── domain/
│   ├── listing.go              # Sales listing domain model (new, references property.SalesListing)
│   ├── offer.go                # Offer domain model with state machine
│   ├── viewing.go              # Sales viewing domain model
│   ├── events.go               # Sales-specific domain events
│   └── repositories.go         # Interfaces (implemented by adapters to property repos)
├── application/
│   └── services/
│       ├── listing_service.go  # Sales listing business logic
│       ├── offer_service.go    # Offer lifecycle (accept/reject/counter)
│       └── viewing_service.go  # Sales viewing scheduling
├── infrastructure/
│   ├── adapters/
│   │   └── property_adapter.go # Adapter to property module's repos
│   └── repositories/
│       ├── listing_repository.go  # Uses property.sales_listings table
│       ├── offer_repository.go    # Uses property.sales_offers table
│       └── viewing_repository.go  # Uses property.property_viewings table
└── presentation/
    ├── handlers/
    └── routes/
        └── sales_routes.go     # New routes under /api/v1/engagements/:id/...
```

**DB migration**: Add `engagement_id` FK to `property.sales_listings`. Tables stay in `property.*` schema.

**Pros:**
- Clean module structure mirrors `rental` — each engagement type has its own Go module
- No DB migration for table moves — repositories just point to `property.*` tables
- Sales domain logic is separated from property concerns
- Can add sales-specific domain events, state machines, and business rules
- API routes can be engagement-centric (`/api/v1/engagements/:id/listing`) while property module keeps its `/api/v1/listings/sales/*` for backward compatibility
- Gradual migration path: start with facade, optionally move tables to `sales.*` schema later

**Cons:**
- **Dual ownership**: the `property` module owns the tables, but the `sales` module owns the domain logic — creates confusion about which module is "canonical"
- Repository implementations reference another module's schema (`property.*`) — not clean DDD
- Two sets of domain entities for the same data: `property.SalesListing` (GORM model) and `sales.Listing` (domain model)
- Risk of the property module's `ListingService` and the sales module's `ListingService` both operating on the same tables
- More abstraction layers (adapters) for what could be simpler direct access

---

## Proposal Comparison Matrix

| Criterion | A: Dedicated module + schema | B: FK link, keep in property | C: Module facade, shared tables |
|-----------|:---:|:---:|:---:|
| **Structural consistency with rental** | Best | Partial | Good |
| **Implementation effort** | High | Low | Medium |
| **DB migration complexity** | High (move tables + backfill) | Low (add 1 column) | Low (add 1 column) |
| **API route changes** | Breaking (need deprecation) | None | Additive only |
| **DDD boundary clarity** | Best | Weakest | Mixed |
| **Risk of regression** | Medium | Lowest | Low |
| **Future extensibility** | Best | Adequate | Good |
| **Code duplication** | Some (viewing shared) | None | Some (domain models) |
| **Existing code reuse** | Must move/rewrite | Full reuse | Partial reuse |
| **Ownership clarity** | Clear (sales module owns all) | Clear (property module owns all) | Ambiguous (split ownership) |
| **Domain event support** | Native | Requires cross-module events | Native |
| **Schema isolation** | `sales.*` (own schema) | `property.*` (shared) | `property.*` (shared) |
| **Polymorphic viewings** | Must split or share | Stays shared naturally | Can share via adapter |
| **Backward compatibility** | Low (route changes) | Full | Full |
| **Time to first working feature** | Weeks | Days | ~1 week |

### Decision: Proposal A Selected

**Proposal A (Dedicated Sales Module)** has been selected for implementation. Phase 1 (cleanup) remains unchanged. Phases 2-5 below have been revised to implement Proposal A with:
- Dedicated `internal/modules/sales/` module mirroring the `rental` module structure
- New `sales.*` PostgreSQL schema with Goose migrations, RLS policies, and `maagi_app` grants
- Domain events following the rental event pattern with a `sales-events` NATS JetStream stream
- `engagement_id` FK linking sales listings to engagements
- Account ledger integration for sales commissions and financial tracking
- Data migration from existing `property.sales_listings`, `property.sales_offers`, `property.property_viewings` tables

---

## Lifecycle Mapping

| Status | Rental Meaning | Sales Meaning |
|--------|---------------|---------------|
| `draft` | Preparing lease documents | Preparing listing (photos, description, price) |
| `active` | Agency actively managing rentals | Property listed / on the market |
| `paused` | Temporarily not taking new tenants | Temporarily off-market |
| `closed` | Mandate ended | Property sold or listing withdrawn |

---

## Phase 1: Clean Up Placeholders + Remove Sidebar Entry

**Scope**: Remove dead code. No backend changes. Zero user impact.

### 1.1 Remove "Sales Listings" Sidebar Entry

**File**: `frontend/maagi-ui/src/components/navigation/StableEnhancedNavigation.vue`

- Remove the `<router-link>` block (lines 56-63) that links to `sales-pipeline`

### 1.2 Remove Placeholder Routes

**File**: `frontend/maagi-ui/src/router/index.ts`

- Remove route: `/sales/pipeline` (name: `sales-pipeline`)
- Remove route: `/sales/leads` (name: `lead-management`)
- Remove legacy routes: `/agency/sales`, `/agency/sales/pipeline`, `/agency/sales/leads`, `/agency/sales/transactions`

### 1.3 Remove Placeholder Views

**Files to delete**:
- `frontend/maagi-ui/src/features/sales/views/SalesPipelineView.vue`
- `frontend/maagi-ui/src/features/sales/views/LeadManagementView.vue`

If the `features/sales/` directory is empty after deletion, remove the directory.

### 1.4 Phase 1 Tests

- `npm run type-check` — No TypeScript errors (no dangling route references)
- `npm run build` — Production build succeeds
- Manual: Verify sidebar no longer shows "Sales Listings"
- Manual: Verify `/sales/pipeline` and `/sales/leads` return 404

### 1.5 Build Verification

```bash
cd frontend/maagi-ui
npm run type-check    # No TS errors
npm run build         # Production build clean
```

---

## Phase 2: Sales Module Foundation — Schema, Migrations, Domain

**Scope**: Create the dedicated `sales` module with its own PostgreSQL schema, Goose migrations (RLS + grants), domain entities, domain events, and repository interfaces. No application services or HTTP handlers yet — this phase establishes the foundation.

### 2.1 Module Directory Structure

Create `internal/modules/sales/` mirroring the `rental` module:

```
internal/modules/sales/
├── domain/
│   ├── listing.go              # SalesListing aggregate root
│   ├── listing_status.go       # ListingStatus enum + state machine
│   ├── offer.go                # SalesOffer entity
│   ├── offer_status.go         # OfferStatus enum + transitions
│   ├── viewing.go              # SalesViewing entity
│   ├── viewing_status.go       # ViewingStatus enum + transitions
│   ├── value_objects.go        # ContactInfo, ViewingRules, Price
│   ├── events.go               # Sales domain events (NATS)
│   └── repositories.go         # Repository interfaces
├── application/
│   └── services/
│       ├── listing_service.go  # Listing lifecycle service
│       ├── offer_service.go    # Offer lifecycle service
│       └── viewing_service.go  # Viewing scheduling service
├── infrastructure/
│   ├── repositories/
│   │   ├── listing_repository.go
│   │   ├── offer_repository.go
│   │   └── viewing_repository.go
│   └── events/
│       └── sales_event_handler.go  # Cross-module event handlers
└── presentation/
    ├── handlers/
    │   ├── listing_handler.go
    │   ├── offer_handler.go
    │   └── viewing_handler.go
    └── routes/
        └── sales_routes.go
```

### 2.2 Database Migration — Schema + Tables

**File**: `internal/infrastructure/database/migrations/20260215000001_create_sales_schema.sql`

Uses Goose directives (`+goose Up` / `+goose Down`) and follows the engagement module pattern.

```sql
-- +goose Up
-- +goose StatementBegin

-- Migration: Create sales schema and tables
-- Purpose: Dedicated sales module schema (Proposal A — mirrors rental module)
-- Date: 2026-02-15

-- ============================================================
-- 1. Create sales schema
-- ============================================================
CREATE SCHEMA IF NOT EXISTS sales;

-- ============================================================
-- 2. sales.listings — Sales listing aggregate root
-- ============================================================
CREATE TABLE IF NOT EXISTS sales.listings (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id           UUID NOT NULL,
    property_id         UUID NOT NULL,
    engagement_id       UUID REFERENCES engagement.engagements(id) ON DELETE SET NULL,

    -- Listing details
    listing_type        VARCHAR(20) NOT NULL DEFAULT 'sale',
    status              VARCHAR(20) NOT NULL DEFAULT 'draft'
                        CHECK (status IN ('draft', 'active', 'paused', 'sold', 'expired', 'withdrawn')),
    title               VARCHAR(500),
    description         TEXT,

    -- Pricing (JSONB for multi-currency support, same pattern as financial.ledger_entries)
    asking_price        JSONB DEFAULT '{"amount": 0, "currency": "XOF"}',
    minimum_offer       JSONB,

    -- Commission
    commission_rate     DECIMAL(5,2),
    commission_type     VARCHAR(20) DEFAULT 'percentage',

    -- Property features (denormalized for search)
    bedrooms            INTEGER,
    bathrooms           INTEGER,
    area_sqm            DECIMAL(10,2),
    year_built          INTEGER,
    features            JSONB DEFAULT '[]',
    photos              JSONB DEFAULT '[]',

    -- Publication
    published           BOOLEAN DEFAULT false,
    published_at        TIMESTAMP WITH TIME ZONE,

    -- Contact
    contact_info        JSONB DEFAULT '{}',
    viewing_rules       JSONB DEFAULT '{}',

    -- Marketing
    marketing_channels  JSONB DEFAULT '[]',
    featured_until      TIMESTAMP WITH TIME ZONE,

    -- Stats
    view_count          INTEGER DEFAULT 0,
    inquiry_count       INTEGER DEFAULT 0,
    viewing_count       INTEGER DEFAULT 0,

    -- Audit
    created_by          UUID NOT NULL,
    updated_by          UUID NOT NULL,
    created_at          TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at          TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    version             INTEGER DEFAULT 1
);

CREATE INDEX IF NOT EXISTS idx_sales_listings_tenant_id ON sales.listings(tenant_id);
CREATE INDEX IF NOT EXISTS idx_sales_listings_property_id ON sales.listings(property_id);
CREATE INDEX IF NOT EXISTS idx_sales_listings_engagement_id ON sales.listings(engagement_id);
CREATE INDEX IF NOT EXISTS idx_sales_listings_status ON sales.listings(status);
CREATE INDEX IF NOT EXISTS idx_sales_listings_published ON sales.listings(published) WHERE published = true;

COMMENT ON TABLE sales.listings IS 'Sales listings linked to sales engagements';
COMMENT ON COLUMN sales.listings.engagement_id IS 'FK to the sales engagement that mandates this listing';

-- ============================================================
-- 3. sales.offers — Purchase offers on a listing
-- ============================================================
CREATE TABLE IF NOT EXISTS sales.offers (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id           UUID NOT NULL,
    listing_id          UUID NOT NULL REFERENCES sales.listings(id) ON DELETE CASCADE,
    engagement_id       UUID REFERENCES engagement.engagements(id) ON DELETE SET NULL,

    -- Buyer info
    buyer_name          VARCHAR(255) NOT NULL,
    buyer_phone         VARCHAR(50),
    buyer_email         VARCHAR(255),
    buyer_id            UUID,

    -- Offer details
    offer_amount        JSONB NOT NULL DEFAULT '{"amount": 0, "currency": "XOF"}',
    status              VARCHAR(20) NOT NULL DEFAULT 'pending'
                        CHECK (status IN ('pending', 'accepted', 'rejected', 'countered', 'withdrawn', 'expired')),
    conditions          TEXT,
    cash_offer          BOOLEAN DEFAULT false,
    financing_type      VARCHAR(50),
    down_payment        JSONB,

    -- Counter offer
    counter_amount      JSONB,

    -- Timestamps
    submitted_at        TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    expires_at          TIMESTAMP WITH TIME ZONE,
    responded_at        TIMESTAMP WITH TIME ZONE,

    -- Notes
    agent_notes         TEXT,

    -- Audit
    created_by          UUID NOT NULL,
    updated_by          UUID NOT NULL,
    created_at          TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at          TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    version             INTEGER DEFAULT 1
);

CREATE INDEX IF NOT EXISTS idx_sales_offers_tenant_id ON sales.offers(tenant_id);
CREATE INDEX IF NOT EXISTS idx_sales_offers_listing_id ON sales.offers(listing_id);
CREATE INDEX IF NOT EXISTS idx_sales_offers_engagement_id ON sales.offers(engagement_id);
CREATE INDEX IF NOT EXISTS idx_sales_offers_status ON sales.offers(status);

COMMENT ON TABLE sales.offers IS 'Purchase offers linked to sales listings';

-- ============================================================
-- 4. sales.viewings — Property viewings for sales
-- ============================================================
CREATE TABLE IF NOT EXISTS sales.viewings (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id           UUID NOT NULL,
    listing_id          UUID NOT NULL REFERENCES sales.listings(id) ON DELETE CASCADE,
    engagement_id       UUID REFERENCES engagement.engagements(id) ON DELETE SET NULL,

    -- Viewer info
    viewer_name         VARCHAR(255) NOT NULL,
    viewer_phone        VARCHAR(50),
    viewer_email        VARCHAR(255),
    viewer_id           UUID,

    -- Scheduling
    scheduled_at        TIMESTAMP WITH TIME ZONE NOT NULL,
    duration_minutes    INTEGER DEFAULT 30,
    viewing_type        VARCHAR(20) DEFAULT 'in_person'
                        CHECK (viewing_type IN ('in_person', 'virtual', 'self_guided')),
    status              VARCHAR(20) NOT NULL DEFAULT 'scheduled'
                        CHECK (status IN ('scheduled', 'confirmed', 'completed', 'cancelled', 'no_show')),

    -- Feedback
    feedback            TEXT,
    rating              INTEGER CHECK (rating BETWEEN 1 AND 5),

    -- Notes
    agent_notes         TEXT,

    -- Audit
    created_by          UUID NOT NULL,
    updated_by          UUID NOT NULL,
    created_at          TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at          TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    version             INTEGER DEFAULT 1
);

CREATE INDEX IF NOT EXISTS idx_sales_viewings_tenant_id ON sales.viewings(tenant_id);
CREATE INDEX IF NOT EXISTS idx_sales_viewings_listing_id ON sales.viewings(listing_id);
CREATE INDEX IF NOT EXISTS idx_sales_viewings_engagement_id ON sales.viewings(engagement_id);
CREATE INDEX IF NOT EXISTS idx_sales_viewings_scheduled_at ON sales.viewings(scheduled_at);
CREATE INDEX IF NOT EXISTS idx_sales_viewings_status ON sales.viewings(status);

COMMENT ON TABLE sales.viewings IS 'Property viewings for sales listings';

-- ============================================================
-- 5. sales.transactions — Sale completion records
-- ============================================================
CREATE TABLE IF NOT EXISTS sales.transactions (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id           UUID NOT NULL,
    listing_id          UUID NOT NULL REFERENCES sales.listings(id) ON DELETE CASCADE,
    offer_id            UUID REFERENCES sales.offers(id) ON DELETE SET NULL,
    engagement_id       UUID REFERENCES engagement.engagements(id) ON DELETE SET NULL,

    -- Transaction details
    sale_price          JSONB NOT NULL DEFAULT '{"amount": 0, "currency": "XOF"}',
    commission_amount   JSONB DEFAULT '{"amount": 0, "currency": "XOF"}',
    commission_rate     DECIMAL(5,2),
    status              VARCHAR(20) NOT NULL DEFAULT 'pending'
                        CHECK (status IN ('pending', 'in_progress', 'completed', 'cancelled')),

    -- Parties
    buyer_name          VARCHAR(255),
    buyer_id            UUID,
    seller_id           UUID,

    -- Dates
    closing_date        TIMESTAMP WITH TIME ZONE,
    completed_at        TIMESTAMP WITH TIME ZONE,

    -- Notes
    notes               TEXT,

    -- Audit
    created_by          UUID NOT NULL,
    updated_by          UUID NOT NULL,
    created_at          TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at          TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    version             INTEGER DEFAULT 1
);

CREATE INDEX IF NOT EXISTS idx_sales_transactions_tenant_id ON sales.transactions(tenant_id);
CREATE INDEX IF NOT EXISTS idx_sales_transactions_listing_id ON sales.transactions(listing_id);
CREATE INDEX IF NOT EXISTS idx_sales_transactions_engagement_id ON sales.transactions(engagement_id);
CREATE INDEX IF NOT EXISTS idx_sales_transactions_status ON sales.transactions(status);

COMMENT ON TABLE sales.transactions IS 'Sale completion records linking listing, offer, and financial outcome';

-- ============================================================
-- 6. RLS Policies — Tenant isolation (standardized pattern)
-- ============================================================
ALTER TABLE sales.listings ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON sales.listings
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

ALTER TABLE sales.offers ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON sales.offers
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

ALTER TABLE sales.viewings ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON sales.viewings
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

ALTER TABLE sales.transactions ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON sales.transactions
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON sales.transactions;
DROP POLICY IF EXISTS tenant_isolation ON sales.viewings;
DROP POLICY IF EXISTS tenant_isolation ON sales.offers;
DROP POLICY IF EXISTS tenant_isolation ON sales.listings;
DROP TABLE IF EXISTS sales.transactions;
DROP TABLE IF EXISTS sales.viewings;
DROP TABLE IF EXISTS sales.offers;
DROP TABLE IF EXISTS sales.listings;
DROP SCHEMA IF EXISTS sales;
-- +goose StatementEnd
```

### 2.3 Database Migration — Schema Permissions (Separate)

**File**: `internal/infrastructure/database/migrations/20260215000002_sales_schema_permissions.sql`

Following the `20260213000002_engagement_schema_permissions.sql` pattern — put in a separate migration so grants don't roll back if a later statement fails.

```sql
-- +goose Up
-- +goose StatementBegin

-- Migration: Grant permissions on sales schema to maagi_app role
-- Purpose: App connects as maagi_app (non-superuser, subject to RLS)
-- Date: 2026-02-15

GRANT USAGE ON SCHEMA sales TO maagi_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA sales TO maagi_app;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA sales TO maagi_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA sales GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO maagi_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA sales GRANT USAGE, SELECT ON SEQUENCES TO maagi_app;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
REVOKE ALL ON ALL TABLES IN SCHEMA sales FROM maagi_app;
REVOKE ALL ON ALL SEQUENCES IN SCHEMA sales FROM maagi_app;
REVOKE USAGE ON SCHEMA sales FROM maagi_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA sales REVOKE ALL ON TABLES FROM maagi_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA sales REVOKE ALL ON SEQUENCES FROM maagi_app;
-- +goose StatementEnd
```

### 2.4 Domain Layer — Entities

**File**: `internal/modules/sales/domain/listing.go`

- `SalesListing` aggregate root with `sharedDomain.AggregateRoot` embedding
- Fields: PropertyID, EngagementID, Title, Description, AskingPrice (Money), MinimumOffer (Money), CommissionRate, ListingType, Status, Bedrooms, Bathrooms, AreaSqm, YearBuilt, Features, Photos, Published, PublishedAt, ContactInfo, ViewingRules, MarketingChannels, ViewCount, InquiryCount, ViewingCount
- Constructor: `NewSalesListing(propertyID, engagementID, tenantID, createdBy)` — sets engagement_id from creation
- Methods: `Publish(userID)`, `Pause(userID)`, `Withdraw(userID)`, `MarkSold(userID)`, `UpdateDetails(...)`, `SetAskingPrice(price)`, `IncrementViewCount()`
- Table name: `sales.listings`
- `EngagementID` FK is set at creation — every sales listing belongs to a sales engagement

**File**: `internal/modules/sales/domain/offer.go`

- `SalesOffer` entity with `sharedDomain.AggregateRoot` embedding
- Fields: ListingID, EngagementID, BuyerName, BuyerPhone, BuyerEmail, BuyerID, OfferAmount (Money), Status, Conditions, CashOffer, FinancingType, DownPayment, CounterAmount, SubmittedAt, ExpiresAt, RespondedAt, AgentNotes
- Constructor: `NewSalesOffer(listingID, engagementID, buyerName, offerAmount, tenantID, createdBy)`
- State machine:
  - `pending` → `accepted` | `rejected` | `countered` | `withdrawn` | `expired`
  - `countered` → `accepted` | `rejected` | `withdrawn`
  - `accepted`, `rejected`, `withdrawn`, `expired` → terminal
- Business rule: Only one `accepted` offer per listing/engagement
- Methods: `Accept(userID)`, `Reject(userID)`, `Counter(counterAmount, userID)`, `Withdraw(userID)`
- Table name: `sales.offers`

**File**: `internal/modules/sales/domain/viewing.go`

- `SalesViewing` entity with `sharedDomain.AggregateRoot` embedding
- Fields: ListingID, EngagementID, ViewerName, ViewerPhone, ViewerEmail, ViewerID, ScheduledAt, DurationMinutes, ViewingType, Status, Feedback, Rating, AgentNotes
- Constructor: `NewSalesViewing(listingID, engagementID, viewerName, scheduledAt, tenantID, createdBy)`
- State machine: `scheduled` → `confirmed` → `completed` | `cancelled` | `no_show`; `scheduled` → `cancelled`
- Methods: `Confirm(userID)`, `Complete(feedback, rating, userID)`, `Cancel(userID)`, `MarkNoShow(userID)`
- Table name: `sales.viewings`

**File**: `internal/modules/sales/domain/value_objects.go`

- `ListingStatus`: draft, active, paused, sold, expired, withdrawn
- `OfferStatus`: pending, accepted, rejected, countered, withdrawn, expired
- `ViewingStatus`: scheduled, confirmed, completed, cancelled, no_show
- `ViewingType`: in_person, virtual, self_guided
- `ContactInfo`: Name, Phone, Email, WhatsApp, PreferredContact
- `ViewingRules`: AllowedDays, TimeRange, NoticeRequired, MaxGroupSize, RequiresApproval

### 2.5 Domain Layer — Events (NATS Pattern)

**File**: `internal/modules/sales/domain/events.go`

Following the rental module's `DomainEvent` interface pattern (8 methods each) and the engagement event naming convention:

```go
// Event naming: sales.<aggregate>.<action>
// Each event implements sharedDomain.DomainEvent interface:
//   GetEventID, GetEventType, GetAggregateID, GetAggregateType,
//   GetOccurredAt, GetUserID, GetTenantID, GetPayload

// --- Listing Events ---

// ListingCreatedEvent — sales.listing.created
type ListingCreatedEvent struct {
    ListingID      sharedDomain.ID
    PropertyID     sharedDomain.ID
    EngagementID   sharedDomain.ID
    TenantID       sharedDomain.ID
    CreatedBy      sharedDomain.ID
    CreatedAt      time.Time
}

// ListingPublishedEvent — sales.listing.published
// Fired when listing status transitions to active + published = true
type ListingPublishedEvent struct {
    ListingID      sharedDomain.ID
    PropertyID     sharedDomain.ID
    EngagementID   sharedDomain.ID
    AskingPrice    sharedDomain.Money
    TenantID       sharedDomain.ID
    PublishedBy    sharedDomain.ID
    PublishedAt    time.Time
}

// ListingPausedEvent — sales.listing.paused
type ListingPausedEvent struct { ... }

// ListingWithdrawnEvent — sales.listing.withdrawn
type ListingWithdrawnEvent struct { ... }

// ListingSoldEvent — sales.listing.sold
// Fired when a sale completes — triggers engagement close + ledger entry
type ListingSoldEvent struct {
    ListingID      sharedDomain.ID
    PropertyID     sharedDomain.ID
    EngagementID   sharedDomain.ID
    SalePrice      sharedDomain.Money
    CommissionRate float64
    TenantID       sharedDomain.ID
    SoldBy         sharedDomain.ID
    SoldAt         time.Time
}

// --- Viewing Events ---

// ViewingScheduledEvent — sales.viewing.scheduled
type ViewingScheduledEvent struct {
    ViewingID      sharedDomain.ID
    ListingID      sharedDomain.ID
    EngagementID   sharedDomain.ID
    ViewerName     string
    ScheduledAt    time.Time
    TenantID       sharedDomain.ID
    ScheduledBy    sharedDomain.ID
    CreatedAt      time.Time
}

// ViewingCompletedEvent — sales.viewing.completed
type ViewingCompletedEvent struct {
    ViewingID      sharedDomain.ID
    ListingID      sharedDomain.ID
    EngagementID   sharedDomain.ID
    Rating         *int
    TenantID       sharedDomain.ID
    CompletedBy    sharedDomain.ID
    CompletedAt    time.Time
}

// ViewingCancelledEvent — sales.viewing.cancelled
type ViewingCancelledEvent struct { ... }

// --- Offer Events ---

// OfferSubmittedEvent — sales.offer.submitted
type OfferSubmittedEvent struct {
    OfferID        sharedDomain.ID
    ListingID      sharedDomain.ID
    EngagementID   sharedDomain.ID
    BuyerName      string
    OfferAmount    sharedDomain.Money
    TenantID       sharedDomain.ID
    SubmittedBy    sharedDomain.ID
    SubmittedAt    time.Time
}

// OfferAcceptedEvent — sales.offer.accepted
// Triggers: auto-reject other pending offers, close engagement, create ledger entries
type OfferAcceptedEvent struct {
    OfferID        sharedDomain.ID
    ListingID      sharedDomain.ID
    EngagementID   sharedDomain.ID
    OfferAmount    sharedDomain.Money
    TenantID       sharedDomain.ID
    AcceptedBy     sharedDomain.ID
    AcceptedAt     time.Time
}

// OfferRejectedEvent — sales.offer.rejected
type OfferRejectedEvent struct { ... }

// OfferCounteredEvent — sales.offer.countered
type OfferCounteredEvent struct {
    OfferID        sharedDomain.ID
    ListingID      sharedDomain.ID
    EngagementID   sharedDomain.ID
    OriginalAmount sharedDomain.Money
    CounterAmount  sharedDomain.Money
    TenantID       sharedDomain.ID
    CounteredBy    sharedDomain.ID
    CounteredAt    time.Time
}

// --- Transaction Events ---

// SaleCompletedEvent — sales.transaction.completed
// Triggers: engagement close, commission ledger entry, property status update
type SaleCompletedEvent struct {
    TransactionID  sharedDomain.ID
    ListingID      sharedDomain.ID
    EngagementID   sharedDomain.ID
    PropertyID     sharedDomain.ID
    SalePrice      sharedDomain.Money
    CommissionAmount sharedDomain.Money
    BuyerName      string
    TenantID       sharedDomain.ID
    CompletedBy    sharedDomain.ID
    CompletedAt    time.Time
}
```

Each event struct implements all 8 methods of the `DomainEvent` interface, with constructor functions following the engagement pattern:
```go
func NewListingCreatedEvent(l *SalesListing, userID sharedDomain.ID) ListingCreatedEvent { ... }
func NewOfferAcceptedEvent(o *SalesOffer, userID sharedDomain.ID) OfferAcceptedEvent { ... }
// etc.
```

### 2.6 Domain Layer — Repository Interfaces

**File**: `internal/modules/sales/domain/repositories.go`

```go
type SalesListingRepository interface {
    Save(ctx context.Context, listing *SalesListing) error
    FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*SalesListing, error)
    FindByEngagementID(ctx context.Context, engagementID, tenantID sharedDomain.ID) (*SalesListing, error)
    FindByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID) ([]*SalesListing, error)
    FindByStatus(ctx context.Context, status ListingStatus, tenantID sharedDomain.ID) ([]*SalesListing, error)
    FindActive(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*SalesListing, int64, error)
    SearchListings(ctx context.Context, query string, tenantID sharedDomain.ID, limit, offset int) ([]*SalesListing, int64, error)
    Delete(ctx context.Context, id, tenantID sharedDomain.ID) error
    GetListingStats(ctx context.Context, tenantID sharedDomain.ID) (*ListingStats, error)
}

type SalesOfferRepository interface {
    Save(ctx context.Context, offer *SalesOffer) error
    FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*SalesOffer, error)
    FindByListingID(ctx context.Context, listingID, tenantID sharedDomain.ID) ([]*SalesOffer, error)
    FindByEngagementID(ctx context.Context, engagementID, tenantID sharedDomain.ID) ([]*SalesOffer, error)
    FindPendingByListingID(ctx context.Context, listingID, tenantID sharedDomain.ID) ([]*SalesOffer, error)
    Delete(ctx context.Context, id, tenantID sharedDomain.ID) error
}

type SalesViewingRepository interface {
    Save(ctx context.Context, viewing *SalesViewing) error
    FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*SalesViewing, error)
    FindByListingID(ctx context.Context, listingID, tenantID sharedDomain.ID) ([]*SalesViewing, error)
    FindByEngagementID(ctx context.Context, engagementID, tenantID sharedDomain.ID) ([]*SalesViewing, error)
    FindUpcoming(ctx context.Context, tenantID sharedDomain.ID, limit int) ([]*SalesViewing, error)
    FindConflicts(ctx context.Context, listingID sharedDomain.ID, scheduledAt time.Time, duration int, tenantID sharedDomain.ID) ([]*SalesViewing, error)
    Delete(ctx context.Context, id, tenantID sharedDomain.ID) error
    GetViewingStats(ctx context.Context, tenantID sharedDomain.ID) (*ViewingStats, error)
}

type SalesTransactionRepository interface {
    Save(ctx context.Context, tx *SalesTransaction) error
    FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*SalesTransaction, error)
    FindByEngagementID(ctx context.Context, engagementID, tenantID sharedDomain.ID) (*SalesTransaction, error)
    FindByListingID(ctx context.Context, listingID, tenantID sharedDomain.ID) ([]*SalesTransaction, error)
}
```

### 2.7 Phase 2 Tests

**Backend**:
- `listing_test.go` — Domain entity tests (constructor, status transitions, publish/pause/withdraw/sold)
- `offer_test.go` — Domain entity tests (constructor, state machine, only-one-accepted invariant)
- `viewing_test.go` — Domain entity tests (constructor, status transitions, rating bounds)
- `events_test.go` — Event construction and interface compliance tests

### 2.8 Build Verification

```bash
go build ./internal/modules/sales/domain/...
# Migration tested via: podman exec -i maagi-postgres-dev psql -U maagi_user -d maagi_db < migration.sql
```

---

## Phase 3: Sales Listing Management

**Scope**: Application services, infrastructure repositories, HTTP handlers, routes, and bootstrap wiring for listings. Connect to engagement module. Frontend listing sub-tab.

### 3.1 Infrastructure — Repository Implementations

**Files** under `internal/modules/sales/infrastructure/repositories/`:

- `listing_repository.go` — GORM implementation of `SalesListingRepository`
  - Uses `database.GetDB(ctx, r.db)` for transaction propagation
  - All queries scoped by `tenant_id`
  - Table: `sales.listings`
- `offer_repository.go` — GORM implementation of `SalesOfferRepository`
- `viewing_repository.go` — GORM implementation of `SalesViewingRepository`
- `transaction_repository.go` — GORM implementation of `SalesTransactionRepository`

### 3.2 Application Layer — Listing Service

**File**: `internal/modules/sales/application/services/listing_service.go`

```go
type ListingService struct {
    listingRepo    domain.SalesListingRepository
    engagementRepo engagementDomain.EngagementRepository  // Cross-module: validate engagement
    eventPublisher sharedDomain.EventPublisher             // Publish domain events
}
```

Methods:
- `CreateListing(ctx, tenantID, userID, engagementID, req)` — validates engagement exists, is type `sales`, creates listing with `engagement_id` FK
- `GetListing(ctx, tenantID, listingID)` — single listing
- `GetListingByEngagement(ctx, tenantID, engagementID)` — listing for a specific engagement
- `UpdateListing(ctx, tenantID, listingID, userID, req)` — update listing details
- `PublishListing(ctx, tenantID, listingID, userID)` — set published=true, status=active, fires `ListingPublishedEvent`
- `PauseListing(ctx, tenantID, listingID, userID)` — status=paused, fires `ListingPausedEvent`
- `WithdrawListing(ctx, tenantID, listingID, userID)` — status=withdrawn, fires `ListingWithdrawnEvent`
- `SearchListings(ctx, tenantID, query, limit, offset)` — full-text search
- `GetListingStats(ctx, tenantID)` — aggregate statistics
- Request/Response DTOs: `CreateListingRequest`, `UpdateListingRequest`, `ListingResponse`

### 3.3 Presentation Layer — HTTP Handlers

**File**: `internal/modules/sales/presentation/handlers/listing_handler.go`

Follows the engagement handler pattern with `presentation.SendSuccessResponse()` / `presentation.SendErrorResponse()`.

**File**: `internal/modules/sales/presentation/routes/sales_routes.go`

API routes (nested under engagements for engagement-centric access):
- `POST /api/v1/engagements/:id/listing` — Create listing for engagement
- `GET /api/v1/engagements/:id/listing` — Get listing for engagement
- `PUT /api/v1/engagements/:id/listing` — Update listing
- `POST /api/v1/engagements/:id/listing/publish` — Publish listing
- `POST /api/v1/engagements/:id/listing/pause` — Pause listing
- `POST /api/v1/engagements/:id/listing/withdraw` — Withdraw listing

Standalone listing routes (for search/browse):
- `GET /api/v1/sales/listings` — List active listings (public/internal browse)
- `GET /api/v1/sales/listings/:id` — Get listing by ID
- `POST /api/v1/sales/listings/search` — Search listings

### 3.4 Module Bootstrap

**File**: `cmd/api/bootstrap/modules/sales.go`

```go
type SalesModule struct {
    // Repositories
    listingRepo     salesDomain.SalesListingRepository
    offerRepo       salesDomain.SalesOfferRepository
    viewingRepo     salesDomain.SalesViewingRepository
    transactionRepo salesDomain.SalesTransactionRepository

    // Services
    listingService  *salesServices.ListingService
    offerService    *salesServices.OfferService
    viewingService  *salesServices.ViewingService
}

func (m *SalesModule) Startup(ctx context.Context, app *bootstrap.Application) error {
    // 1. Initialize repositories
    // 2. Get engagement repo from EngagementModule for cross-module validation
    // 3. Initialize services with engagement repo dependency
    // 4. Register in RepositoryRegistry and ServiceRegistry
}

func (m *SalesModule) RegisterRoutes(app *bootstrap.Application, authMiddleware ...) error {
    // Create handlers, setup routes
}

func (m *SalesModule) RegisterEventHandlers(app *bootstrap.Application, eventBus ...) error {
    // Register cross-module event handlers (see Phase 5)
}
```

Register in `cmd/api/main.go` module startup sequence (after engagement module, before financial module).

### 3.5 Frontend — TypeScript Types

**File**: `frontend/maagi-ui/src/types/sales.ts`

```typescript
export interface SalesListing {
  id: string
  tenant_id: string
  property_id: string
  engagement_id: string
  listing_type: string
  status: 'draft' | 'active' | 'paused' | 'sold' | 'expired' | 'withdrawn'
  title?: string
  description?: string
  asking_price: { amount: number; currency: string }
  minimum_offer?: { amount: number; currency: string }
  commission_rate?: number
  bedrooms?: number
  bathrooms?: number
  area_sqm?: number
  year_built?: number
  features: string[]
  photos: string[]
  published: boolean
  published_at?: string
  contact_info: Record<string, string>
  viewing_rules: Record<string, any>
  view_count: number
  inquiry_count: number
  viewing_count: number
  created_at: string
  updated_at: string
}

export interface SalesOffer { ... }
export interface SalesViewing { ... }
export interface SalesTransaction { ... }
```

### 3.6 Frontend — API Service

**File**: `frontend/maagi-ui/src/services/salesApi.ts`

- `getListing(engagementId)` — `GET /engagements/:id/listing`
- `createListing(engagementId, data)` — `POST /engagements/:id/listing`
- `updateListing(engagementId, data)` — `PUT /engagements/:id/listing`
- `publishListing(engagementId)` — `POST /engagements/:id/listing/publish`
- `pauseListing(engagementId)` — `POST /engagements/:id/listing/pause`
- `withdrawListing(engagementId)` — `POST /engagements/:id/listing/withdraw`
- `searchListings(query, limit, offset)` — `POST /sales/listings/search`

### 3.7 Frontend — Sales Engagement Tab (Listing Details Sub-Tab)

**File**: `frontend/maagi-ui/src/features/properties/components/tabs/PropertySalesEngagementTab.vue`

Replace placeholder "Listing Details" sub-tab content with:
- Display mode: Listing card with asking price, description, photos, features, published status badge
- Edit mode: Form with all listing attributes
- Empty state: "No listing yet" with "Create Listing" button (engagement must be draft or active)
- Publish button: Available when listing exists but is not yet published
- Published indicator: Green badge when published, gray when draft

### 3.8 Frontend — Translations

**Files**: `src/locales/enhanced/{en,fr}/engagements.json`

Add keys under `sales` namespace:
- `sales.listing.*` — title, askingPrice, description, bedrooms, bathrooms, areaSqm, yearBuilt, photos, features, published, createListing, editListing, publishListing, pauseListing, withdrawListing, noListing, saveListing

### 3.9 Phase 3 Tests

**Backend**:
- `listing_repository_test.go` — Repository CRUD tests
- `listing_service_test.go` — Service tests with mocks
  - Create: success, engagement not found, wrong engagement type, duplicate listing
  - Update: success, not found
  - Publish: success, already published, engagement not active
  - Pause/Withdraw: success, invalid transitions

**Frontend**:
- `npm run type-check` — No TypeScript errors
- Manual: Create sales engagement → add listing → publish → verify on property tab

### 3.10 Build Verification

```bash
go build ./internal/modules/sales/...
go build ./cmd/api/...
go test ./internal/modules/sales/... -v

cd frontend/maagi-ui
npm run type-check && npm run build
```

---

## Phase 4: Viewings + Offers Management

**Scope**: Application services, HTTP handlers, and frontend UI for viewing scheduling and offer management.

### 4.1 Viewing Service

**File**: `internal/modules/sales/application/services/viewing_service.go`

```go
type ViewingService struct {
    viewingRepo  domain.SalesViewingRepository
    listingRepo  domain.SalesListingRepository
    eventPublisher sharedDomain.EventPublisher
}
```

Methods:
- `ScheduleViewing(ctx, tenantID, userID, engagementID, req)` — validates listing exists + is active, checks conflicts, fires `ViewingScheduledEvent`
- `ConfirmViewing(ctx, tenantID, viewingID, userID)` — confirms scheduled viewing
- `CompleteViewing(ctx, tenantID, viewingID, userID, feedback, rating)` — adds feedback, fires `ViewingCompletedEvent`, increments listing.viewing_count
- `CancelViewing(ctx, tenantID, viewingID, userID)` — fires `ViewingCancelledEvent`
- `MarkNoShow(ctx, tenantID, viewingID, userID)` — marks no-show
- `ListViewings(ctx, tenantID, engagementID)` — all viewings for engagement
- `GetUpcomingViewings(ctx, tenantID, limit)` — next N viewings across all listings
- `GetViewingStats(ctx, tenantID)` — aggregate stats
- DTOs: `ScheduleViewingRequest`, `ViewingResponse`

### 4.2 Offer Service

**File**: `internal/modules/sales/application/services/offer_service.go`

```go
type OfferService struct {
    offerRepo      domain.SalesOfferRepository
    listingRepo    domain.SalesListingRepository
    transactionRepo domain.SalesTransactionRepository
    engagementRepo engagementDomain.EngagementRepository
    eventPublisher sharedDomain.EventPublisher
}
```

Methods:
- `SubmitOffer(ctx, tenantID, userID, engagementID, req)` — validates listing is active, fires `OfferSubmittedEvent`
- `AcceptOffer(ctx, tenantID, offerID, userID)` — accepts offer, auto-rejects other pending offers, marks listing as sold, fires `OfferAcceptedEvent` + `ListingSoldEvent`
- `RejectOffer(ctx, tenantID, offerID, userID)` — rejects single offer, fires `OfferRejectedEvent`
- `CounterOffer(ctx, tenantID, offerID, userID, counterAmount)` — fires `OfferCounteredEvent`
- `WithdrawOffer(ctx, tenantID, offerID, userID)` — buyer withdraws
- `ListOffers(ctx, tenantID, engagementID)` — all offers for engagement
- `GetOffer(ctx, tenantID, offerID)` — single offer detail
- DTOs: `SubmitOfferRequest`, `CounterOfferRequest`, `OfferResponse`

### 4.3 Presentation Layer — Viewing + Offer Handlers

**Viewing endpoints** (under engagement):
- `POST /api/v1/engagements/:id/viewings` — Schedule viewing
- `GET /api/v1/engagements/:id/viewings` — List viewings
- `GET /api/v1/engagements/:id/viewings/:viewingId` — Get viewing
- `POST /api/v1/engagements/:id/viewings/:viewingId/confirm` — Confirm
- `POST /api/v1/engagements/:id/viewings/:viewingId/complete` — Complete with feedback
- `POST /api/v1/engagements/:id/viewings/:viewingId/cancel` — Cancel
- `POST /api/v1/engagements/:id/viewings/:viewingId/no-show` — No-show

**Offer endpoints** (under engagement):
- `POST /api/v1/engagements/:id/offers` — Submit offer
- `GET /api/v1/engagements/:id/offers` — List offers
- `GET /api/v1/engagements/:id/offers/:offerId` — Get offer
- `POST /api/v1/engagements/:id/offers/:offerId/accept` — Accept
- `POST /api/v1/engagements/:id/offers/:offerId/reject` — Reject
- `POST /api/v1/engagements/:id/offers/:offerId/counter` — Counter
- `POST /api/v1/engagements/:id/offers/:offerId/withdraw` — Withdraw

### 4.4 Frontend — Viewings Sub-Tab

**File**: `PropertySalesEngagementTab.vue`

Replace placeholder "Viewings" sub-tab:
- Viewings list with date, visitor name, type badge, status badge, rating
- "Schedule Viewing" button (only when listing is active)
- Viewing detail modal with feedback form
- Status actions: Confirm, Complete (with rating), Cancel, No-Show
- Stats: total, completed, upcoming, average rating

### 4.5 Frontend — Offers Sub-Tab

**File**: `PropertySalesEngagementTab.vue`

Replace placeholder "Offers" sub-tab:
- Offers list sorted by date, showing buyer name, amount, status
- "Record Offer" button (only when listing is active)
- Offer detail with buyer info, amount, conditions, expiry
- Status actions: Accept (confirmation dialog), Reject, Counter (amount input)
- Accepted offer highlighted at top; highest offer indicator
- Stats: total offers, pending count, highest vs. asking price

### 4.6 Phase 4 Tests

**Backend**:
- `viewing_service_test.go` — Schedule, confirm, complete, cancel, no-show, conflict detection
- `offer_service_test.go` — Submit, accept (auto-reject), reject, counter, withdraw
- Integration test: Accept offer → listing marked sold → engagement close event

**Frontend**:
- `npm run type-check`
- Manual: Full workflow: create listing → schedule viewing → complete → submit offer → accept → sold

### 4.7 Build Verification

```bash
go build ./internal/modules/sales/...
go build ./cmd/api/...
go test ./internal/modules/sales/... -v

cd frontend/maagi-ui
npm run type-check && npm run build
```

---

## Phase 5: Account Ledger Integration, Frontend, Data Migration

**Scope**: Connect sales module to financial account ledger, add NATS event stream, sales engagement detail view, data migration from property.* tables, deprecate old property listing code.

### 5.1 Account Ledger Integration

When a sale completes (offer accepted → transaction completed), the system must record financial entries in the account ledger, following the same pattern as rental rent payments.

#### 5.1.1 Sales-to-Financial Bridge

**File**: `internal/modules/sales/infrastructure/adapters/financial_adapter.go`

```go
// SalesFinancialAdapter bridges sales module to financial ledger
type SalesFinancialAdapter struct {
    ledgerService *financialServices.LedgerService
}

// PostSaleCommissionEntry creates a double-entry ledger record for a sale commission
// Mirrors the rental PostRentPaymentDoubleEntry pattern
func (a *SalesFinancialAdapter) PostSaleCommissionEntry(ctx context.Context, req PostSaleCommissionRequest) error {
    // 1. Create owner account ledger entry:
    //    - Category: "sale_commission"
    //    - EntryType: "debit" (commission deducted from sale proceeds)
    //    - Amount: commission_amount (negative for owner)
    //    - WithEngagement(engagementID)
    //    - WithProperty(propertyID)
    //
    // 2. Create agency account ledger entry:
    //    - Category: "sale_commission_income"
    //    - EntryType: "credit" (commission earned by agency)
    //    - Amount: commission_amount (positive for agency)
    //    - WithEngagement(engagementID)
    //
    // 3. Create owner account ledger entry:
    //    - Category: "sale_proceeds"
    //    - EntryType: "credit" (sale proceeds minus commission)
    //    - Amount: sale_price - commission
    //    - WithEngagement(engagementID)
    //    - WithProperty(propertyID)
    //
    // All entries share the same TransactionID for double-entry integrity
}
```

**Request DTO**:
```go
type PostSaleCommissionRequest struct {
    OwnerAccountID  sharedDomain.ID
    EngagementID    sharedDomain.ID
    PropertyID      sharedDomain.ID
    SalePrice       sharedDomain.Money
    CommissionRate  float64
    Description     string
    OccurredAt      time.Time
    PostedBy        sharedDomain.ID
}
```

#### 5.1.2 Event Handler — Sale Completed → Ledger Entry

**File**: `internal/modules/sales/infrastructure/events/sale_completed_handler.go`

Subscribes to `sales.transaction.completed` on the `sales-events` NATS stream:

```go
func (h *SaleCompletedHandler) Handle(ctx context.Context, event domain.SaleCompletedEvent) error {
    // 1. Look up owner account by property owner
    // 2. Calculate commission: sale_price * commission_rate / 100
    // 3. Call financialAdapter.PostSaleCommissionEntry(...)
    // 4. Close the engagement (via engagement service)
    // 5. Update property status if needed (via property service)
}
```

#### 5.1.3 Event Handler — Engagement Activated → Auto-Create Listing

**File**: `internal/modules/sales/infrastructure/events/engagement_handler.go`

Subscribes to `engagement.activated` on the `engagement-events` NATS stream:

```go
func (h *EngagementActivatedHandler) Handle(ctx context.Context, event engagementDomain.EngagementActivatedEvent) error {
    // Only handle sales engagements
    if event.EngagementType != "sales" { return nil }
    // Auto-create a draft listing linked to this engagement (if none exists)
}
```

#### 5.1.4 Event Handler — Offer Accepted → Close Engagement

Subscribes to `sales.offer.accepted`:

```go
func (h *OfferAcceptedHandler) Handle(ctx context.Context, event domain.OfferAcceptedEvent) error {
    // 1. Create SalesTransaction record
    // 2. Mark listing as "sold"
    // 3. Close the engagement (fire EngagementClosedEvent)
    // 4. Post commission to account ledger
}
```

### 5.2 Sales Engagement Detail View Enhancement

**File**: `frontend/maagi-ui/src/features/engagements/views/EngagementDetailView.vue`

When `engagement.engagement_type === 'sales'`, render a tabbed layout:
- **Overview** tab — current detail content (dates, commission, notes, metadata)
- **Listing** tab — listing detail card with edit/publish capability
- **Viewings** tab — viewings list with schedule/complete/cancel actions
- **Offers** tab — offers list with accept/reject/counter actions

For `rental` and `tax` engagement types, the detail view remains unchanged.

### 5.3 Engagement Statistics Enhancement

**File**: `internal/modules/sales/application/services/listing_service.go`

Add `GetSalesStatistics(ctx, tenantID)` returning:
- `active_listings` — count of published listings
- `upcoming_viewings` — scheduled viewings in next 7 days
- `pending_offers` — pending offers across active listings
- `total_sale_value` — sum of completed transaction values

**File**: `internal/modules/engagement/application/services/engagement_service.go`

Extend `EngagementStatisticsResponse` to include sales-specific metrics by querying the sales module.

### 5.4 Data Migration from Property Module

**File**: `internal/infrastructure/database/migrations/20260216000001_migrate_property_listings_to_sales.sql`

```sql
-- +goose Up
-- +goose StatementBegin

-- Migration: Copy existing property.sales_listings data to sales.listings
-- Purpose: Migrate sales listing data from property schema to dedicated sales schema
-- Date: 2026-02-16

-- 1. Copy sales listings (preserve IDs for FK integrity)
INSERT INTO sales.listings (
    id, tenant_id, property_id, listing_type, status, description,
    asking_price, minimum_offer, commission_rate,
    contact_info, viewing_rules, marketing_channels, featured_until,
    view_count, inquiry_count, viewing_count,
    created_by, updated_by, created_at, updated_at, version
)
SELECT
    id, tenant_id, property_id, listing_type,
    CASE WHEN status = 'rented' THEN 'sold' ELSE status END,
    description,
    COALESCE(price, '{"amount": 0, "currency": "XOF"}'),
    minimum_offer, commission_rate,
    COALESCE(contact_info, '{}'), COALESCE(viewing_rules, '{}'),
    COALESCE(marketing_channels, '[]'), featured_until,
    view_count, inquiry_count, viewing_count,
    created_by, updated_by, created_at, updated_at, version
FROM property.sales_listings
WHERE NOT EXISTS (SELECT 1 FROM sales.listings WHERE id = property.sales_listings.id);

-- 2. Copy sales offers
INSERT INTO sales.offers (
    id, tenant_id, listing_id, buyer_name, buyer_id,
    offer_amount, status, conditions, cash_offer, financing_type,
    down_payment, counter_amount,
    created_by, updated_by, created_at, updated_at, version
)
SELECT
    id, tenant_id, listing_id,
    COALESCE(buyer_name, 'Unknown'), buyer_id,
    COALESCE(offer_amount, '{"amount": 0, "currency": "XOF"}'),
    status, conditions, cash_offer, financing_type,
    down_payment, counter_offer,
    created_by, updated_by, created_at, updated_at, version
FROM property.sales_offers so
WHERE so.listing_id IN (SELECT id FROM sales.listings)
AND NOT EXISTS (SELECT 1 FROM sales.offers WHERE id = so.id);

-- 3. Copy sales-related viewings
INSERT INTO sales.viewings (
    id, tenant_id, listing_id,
    viewer_name, viewer_id,
    scheduled_at, duration_minutes, viewing_type, status,
    feedback, rating,
    created_by, updated_by, created_at, updated_at, version
)
SELECT
    pv.id, pv.tenant_id, pv.listing_id,
    COALESCE(pv.viewer_name, 'Unknown'), pv.viewer_id,
    pv.scheduled_at, pv.duration_minutes,
    COALESCE(pv.viewing_type, 'in_person'), pv.status,
    pv.feedback, pv.rating,
    pv.created_by, pv.updated_by, pv.created_at, pv.updated_at, pv.version
FROM property.property_viewings pv
WHERE pv.listing_id IN (SELECT id FROM sales.listings)
AND NOT EXISTS (SELECT 1 FROM sales.viewings WHERE id = pv.id);

-- 4. Backfill engagement_id on sales.listings from existing sales engagements
UPDATE sales.listings sl
SET engagement_id = e.id
FROM engagement.engagements e
WHERE e.tenant_id = sl.tenant_id
AND e.property_id = sl.property_id
AND e.engagement_type = 'sales'
AND e.status IN ('active', 'draft')
AND sl.engagement_id IS NULL;

-- 5. Backfill engagement_id on sales.offers from their listing
UPDATE sales.offers so
SET engagement_id = sl.engagement_id
FROM sales.listings sl
WHERE sl.id = so.listing_id
AND sl.engagement_id IS NOT NULL
AND so.engagement_id IS NULL;

-- 6. Backfill engagement_id on sales.viewings from their listing
UPDATE sales.viewings sv
SET engagement_id = sl.engagement_id
FROM sales.listings sl
WHERE sl.id = sv.listing_id
AND sl.engagement_id IS NOT NULL
AND sv.engagement_id IS NULL;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Data migration rollback: remove migrated data
-- Note: Only delete records that were copied (don't delete newly created records)
DELETE FROM sales.viewings WHERE id IN (SELECT id FROM property.property_viewings);
DELETE FROM sales.offers WHERE id IN (SELECT id FROM property.sales_offers);
DELETE FROM sales.listings WHERE id IN (SELECT id FROM property.sales_listings);
-- +goose StatementEnd
```

### 5.5 Deprecate Property Module Sales Code

After data migration is verified:

1. **Remove sales listing routes** from `property/presentation/routes/property_routes.go`
2. **Remove sales listing handler methods** from `property/presentation/handlers/listing_handler.go`
3. **Mark property.SalesListing domain entity as deprecated** (or remove if no longer referenced)
4. **Remove SalesListingRepository from property module bootstrap** (`cmd/api/bootstrap/modules/property.go`)
5. **Keep property.sales_listings table** as read-only archive (do not drop) — can be dropped in a later cleanup migration

### 5.6 Phase 5 Tests

**Backend**:
- `financial_adapter_test.go` — Commission ledger entry creation
- `sale_completed_handler_test.go` — Event handler: offer accepted → ledger + engagement close
- Integration test: Full flow — create engagement → create listing → accept offer → verify ledger entries
- Data migration: Run migration, verify row counts match between old and new tables

**Frontend**:
- Manual: Sales engagement detail shows tabs (Overview, Listing, Viewings, Offers)
- Manual: Rental engagement detail unchanged (flat layout)
- Manual: Accept offer → engagement auto-closes → commission visible in ledger
- `npm run type-check && npm run build`

### 5.7 Build Verification

```bash
go build ./internal/modules/sales/...
go build ./cmd/api/...
go test ./internal/modules/sales/... -v

cd frontend/maagi-ui
npm run type-check && npm run build

# Verify data migration
podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db -c \
  "SELECT COUNT(*) FROM sales.listings; SELECT COUNT(*) FROM property.sales_listings;"
```

---

## NATS Event Stream Configuration

### Sales Events Stream

Add to `configs/events/event_streams.json`:

```json
{
  "name": "sales-events",
  "description": "Sales lifecycle events: listings, viewings, offers, and transactions",
  "retention_policy": "interest",
  "max_messages": 1000000,
  "max_bytes": 2147483648,
  "max_age_hours": 48,
  "replicas": 1,
  "discard_policy": "old",
  "duplicate_window_seconds": 120,
  "subjects": [
    "sales.listing.created",
    "sales.listing.published",
    "sales.listing.paused",
    "sales.listing.withdrawn",
    "sales.listing.sold",
    "sales.viewing.scheduled",
    "sales.viewing.confirmed",
    "sales.viewing.completed",
    "sales.viewing.cancelled",
    "sales.offer.submitted",
    "sales.offer.accepted",
    "sales.offer.rejected",
    "sales.offer.countered",
    "sales.offer.withdrawn",
    "sales.transaction.completed",
    "sales.transaction.cancelled"
  ]
}
```

### Event Type Definitions

Add to the `event_types` section of `event_streams.json`:

| Event Type | Category | Stream | Description |
|-----------|----------|--------|-------------|
| `sales.listing.created` | sales | sales-events | New listing created for a sales engagement |
| `sales.listing.published` | sales | sales-events | Listing goes live on the market |
| `sales.listing.paused` | sales | sales-events | Listing temporarily off-market |
| `sales.listing.withdrawn` | sales | sales-events | Listing permanently removed |
| `sales.listing.sold` | sales | sales-events | Property marked as sold |
| `sales.viewing.scheduled` | sales | sales-events | Viewing scheduled for a listing |
| `sales.viewing.confirmed` | sales | sales-events | Viewing confirmed by agent |
| `sales.viewing.completed` | sales | sales-events | Viewing completed with feedback |
| `sales.viewing.cancelled` | sales | sales-events | Viewing cancelled |
| `sales.offer.submitted` | sales | sales-events | Purchase offer submitted |
| `sales.offer.accepted` | sales | sales-events | Offer accepted — triggers sale completion |
| `sales.offer.rejected` | sales | sales-events | Offer rejected |
| `sales.offer.countered` | sales | sales-events | Counter-offer made |
| `sales.offer.withdrawn` | sales | sales-events | Offer withdrawn by buyer |
| `sales.transaction.completed` | sales | sales-events | Sale completed — triggers ledger entries |
| `sales.transaction.cancelled` | sales | sales-events | Sale transaction cancelled |

### Cross-Module Event Subscriptions

| Subscriber | Listens To | Action |
|-----------|-----------|--------|
| `SaleCompletedHandler` (sales) | `sales.offer.accepted` | Create transaction, mark listing sold, close engagement |
| `SalesLedgerHandler` (sales) | `sales.transaction.completed` | Post commission to account ledger |
| `EngagementActivatedHandler` (sales) | `engagement.activated` | Auto-create draft listing for sales engagements |
| `PropertyStatusHandler` (property) | `sales.listing.sold` | Update property status to reflect sale |

---

## Critical Files Reference

### New Files (Sales Module)

| File | Phase | Purpose |
|------|-------|---------|
| `internal/modules/sales/domain/listing.go` | 2 | SalesListing aggregate root |
| `internal/modules/sales/domain/offer.go` | 2 | SalesOffer entity |
| `internal/modules/sales/domain/viewing.go` | 2 | SalesViewing entity |
| `internal/modules/sales/domain/value_objects.go` | 2 | Status enums, ContactInfo, ViewingRules |
| `internal/modules/sales/domain/events.go` | 2 | Sales domain events (16 events) |
| `internal/modules/sales/domain/repositories.go` | 2 | Repository interfaces |
| `internal/modules/sales/application/services/listing_service.go` | 3 | Listing lifecycle service |
| `internal/modules/sales/application/services/viewing_service.go` | 4 | Viewing scheduling service |
| `internal/modules/sales/application/services/offer_service.go` | 4 | Offer lifecycle service |
| `internal/modules/sales/infrastructure/repositories/listing_repository.go` | 3 | GORM listing repository |
| `internal/modules/sales/infrastructure/repositories/offer_repository.go` | 4 | GORM offer repository |
| `internal/modules/sales/infrastructure/repositories/viewing_repository.go` | 4 | GORM viewing repository |
| `internal/modules/sales/infrastructure/repositories/transaction_repository.go` | 4 | GORM transaction repository |
| `internal/modules/sales/infrastructure/adapters/financial_adapter.go` | 5 | Sales-to-ledger bridge |
| `internal/modules/sales/infrastructure/events/sale_completed_handler.go` | 5 | Event: offer accepted → ledger |
| `internal/modules/sales/infrastructure/events/engagement_handler.go` | 5 | Event: engagement activated → auto-listing |
| `internal/modules/sales/presentation/handlers/listing_handler.go` | 3 | Listing REST handlers |
| `internal/modules/sales/presentation/handlers/viewing_handler.go` | 4 | Viewing REST handlers |
| `internal/modules/sales/presentation/handlers/offer_handler.go` | 4 | Offer REST handlers |
| `internal/modules/sales/presentation/routes/sales_routes.go` | 3 | Route setup |
| `cmd/api/bootstrap/modules/sales.go` | 3 | Module bootstrap |
| `migrations/20260215000001_create_sales_schema.sql` | 2 | Schema + tables + RLS |
| `migrations/20260215000002_sales_schema_permissions.sql` | 2 | maagi_app grants |
| `migrations/20260216000001_migrate_property_listings_to_sales.sql` | 5 | Data migration |
| `frontend/.../types/sales.ts` | 3 | TypeScript types |
| `frontend/.../services/salesApi.ts` | 3 | API client |

### Modified Files

| File | Phase | Change |
|------|-------|--------|
| `StableEnhancedNavigation.vue` | 1 | Remove "Sales Listings" link |
| `router/index.ts` | 1 | Remove sales placeholder routes |
| `configs/events/event_streams.json` | 2 | Add `sales-events` stream + event types |
| `cmd/api/main.go` | 3 | Register SalesModule in startup sequence |
| `cmd/api/bootstrap/modules/property.go` | 5 | Remove sales listing bootstrap (deprecate) |
| `property/presentation/routes/property_routes.go` | 5 | Remove sales listing routes |
| `PropertySalesEngagementTab.vue` | 3-4 | Replace placeholder sub-tabs |
| `EngagementDetailView.vue` | 5 | Add tabbed layout for sales type |
| `locales/enhanced/{en,fr}/engagements.json` | 3-4 | Add sales translations |

### Deleted Files

| File | Phase | Reason |
|------|-------|--------|
| `features/sales/views/SalesPipelineView.vue` | 1 | Placeholder — replaced by engagement workflow |
| `features/sales/views/LeadManagementView.vue` | 1 | Placeholder — replaced by engagement workflow |

### Key Patterns Reused

| Pattern | Reference File |
|---------|---------------|
| Module bootstrap | `cmd/api/bootstrap/modules/rental.go` |
| Domain events (8-method interface) | `internal/modules/rental/domain/events.go` |
| NATS event stream config | `configs/events/event_streams.json` (rental-events) |
| RLS policy (NULLIF pattern) | `20260213000001_create_engagement_tables.sql` |
| Separate permissions migration | `20260213000002_engagement_schema_permissions.sql` |
| engagement_id FK pattern | `20260220000001_add_engagement_fks.sql` |
| Financial adapter (ledger bridge) | `rental/infrastructure/adapters/financial_service_adapter.go` |
| Ledger double-entry | `financial/application/services/ledger_service.go` |
| GORM repository with `database.GetDB()` | `engagement/infrastructure/repositories/engagement_repository.go` |
| REST handler with tenant context | `engagement/presentation/handlers/engagement_handler.go` |
| DDD service with DTOs | `engagement/application/services/engagement_service.go` |

---

## Testing Strategy

### Per-Phase Test Matrix

| Phase | Domain Tests | Service Tests | Event Tests | Frontend Type-Check | Manual E2E |
|-------|-------------|---------------|-------------|--------------------:|:----------:|
| 1 | — | — | — | Yes | Sidebar, 404 routes |
| 2 | Entity constructors, status machines, events | — | Event interface compliance | — | Migration runs |
| 3 | — | Listing CRUD (8+ tests) | — | Yes | Create/publish/pause listing |
| 4 | — | Viewing lifecycle (10+), Offer lifecycle (12+) | — | Yes | Schedule/complete, submit/accept/counter |
| 5 | — | Financial adapter (4+) | Event handlers (6+) | Yes | Full flow: listing → offer → sale → ledger |

### Test Naming Conventions

Follow existing patterns:
- `TestNewSalesListing_Success`
- `TestSalesListing_Publish_AlreadyPublished`
- `TestSalesOffer_Accept_AutoRejectsOthers`
- `TestViewingScheduled_ConflictDetection`
- `TestSaleCompleted_PostsCommissionToLedger`
- `TestEngagementActivated_AutoCreatesListing`

---

## Verification

### After Phase 1

```bash
cd frontend/maagi-ui
npm run type-check
npm run build
# Manual: sidebar no longer shows "Sales Listings"
```

### After Phase 2

```bash
go build ./internal/modules/sales/domain/...
# Run migration against dev DB
make run-local  # Verify migration runs on startup
# Verify schema exists:
podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db -c \
  "SELECT table_name FROM information_schema.tables WHERE table_schema = 'sales' ORDER BY table_name;"
```

### After Phase 3

```bash
go build ./internal/modules/sales/...
go build ./cmd/api/...
go test ./internal/modules/sales/... -v
cd frontend/maagi-ui && npm run type-check && npm run build
# Manual: create sales engagement → create listing → publish → verify on property tab
```

### After Phase 4

```bash
go test ./internal/modules/sales/... -v
cd frontend/maagi-ui && npm run type-check && npm run build
# Manual: full sales workflow — listing → viewings → offers → accept → sold
```

### After Phase 5

```bash
go test ./internal/modules/sales/... -v
cd frontend/maagi-ui && npm run type-check && npm run build
# Verify ledger entries:
podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db -c \
  "SELECT category, entry_type, amount FROM financial.ledger_entries WHERE engagement_id IS NOT NULL AND category LIKE 'sale_%';"
# Verify data migration:
podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db -c \
  "SELECT 'property' AS schema, COUNT(*) FROM property.sales_listings UNION ALL SELECT 'sales', COUNT(*) FROM sales.listings;"
# Manual: sales engagement detail shows tabs; rental detail unchanged
# Manual: accept offer → engagement closes → commission in ledger
```
