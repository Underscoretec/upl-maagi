# Engagement Module - Design and Architecture Document

## Version 1.4 - December 2026

### Changelog

| Version | Date | Changes |
|---|---|---|
| 1.4 | December 2026 | **Engagement events are published.** Until now the domain events were recorded on the aggregate but never written to the outbox, so no `engagement.*` event reached the bus and every handler below had never run. `EngagementService` now writes them to the outbox in the same transaction as each change (`WithOutbox`). With that, the handlers were reviewed: the sales handlers are kept; the financial `EngagementClosedFinancialHandler` (a zero-amount ledger entry, its status change never saved) and the tax `TaxEngagementClosedHandler` (closed all the owner's taxpayer profiles, which the tax files reference, and generated a statement with the pre-redesign service) are removed; the financial `EngagementTerminatedOwnerAccountHandler` acts only when the owner's last active engagement closes. Activation opens the owner's ledger account through a direct call (see the account ledger doc). |

### Table of Contents
1. [Executive Summary](#executive-summary)
2. [Architecture Overview](#architecture-overview)
3. [Domain Model](#domain-model)
4. [Data Model Design](#data-model-design)
5. [API Design](#api-design)
6. [Application Services](#application-services)
7. [Event-Driven Integration](#event-driven-integration)
8. [Cross-Module Integration](#cross-module-integration)
9. [Frontend Architecture](#frontend-architecture)
10. [Security Architecture](#security-architecture)
11. [Testing Strategy](#testing-strategy)
12. [Migration Strategy](#migration-strategy)
13. [File Reference](#file-reference)

---

## Executive Summary

The Engagement module is a core DDD aggregate in the MAAGI real estate management system. An **engagement** represents the formal contractual relationship between an agency, a property, and a specific service type — rental management, sales brokerage, or tax administration. It is the authoritative source of truth for "what services does the agency provide for this property?"

### Key Objectives
- Model the agency-property-service relationship as a first-class domain entity
- Enforce business invariants (one active engagement per type per property)
- Provide lifecycle management with auditable state transitions
- Link downstream entities (leases, accounts, ledger entries, maintenance) to their engagement context
- Surface aggregated statistics for operational dashboards
- Support automatic engagement creation during bulk data imports
- Enable event-driven cross-module integration (e.g., sales engagement activation triggers auto-creation of draft listing)

### Business Value
Before the engagement module, the relationship between an agency and a property was implicit — inferred from the existence of leases or listings. This created data integrity gaps where financial records had no formal mandate context. The engagement module makes this relationship explicit, traceable, and auditable.

The engagement now drives downstream entity creation — when a sales engagement is activated, a draft listing is automatically created in the sales module via event-driven integration. This ensures workflow consistency and eliminates manual provisioning steps.

---

## Architecture Overview

### System Architecture

```mermaid
graph TB
    subgraph "Frontend Layer"
        A[Vue.js Engagement UI] --> B[List View]
        A --> C[Detail View]
        A --> D[Create/Edit Forms]
        A --> E[Statistics Dashboard]
    end

    subgraph "API Gateway"
        F[JWT Authentication] --> G[Tenant Context Middleware]
        G --> H[Data Access Middleware]
        H --> I[Gin Router]
    end

    subgraph "Application Layer"
        J[EngagementService]
        J --> K[EngagementRepository Interface]
    end

    subgraph "Domain Layer"
        L[Engagement Aggregate Root]
        L --> M[EngagementType Value Object]
        L --> N[EngagementStatus Value Object]
        L --> O[Domain Events]
    end

    subgraph "Infrastructure Layer"
        P[GORM Repository] --> Q[(PostgreSQL - engagement schema)]
        R[NATS JetStream] --> S[engagement-events stream]
    end

    subgraph "Cross-Module References"
        T[rental.leases]
        U[financial.renter_accounts]
        V[financial.ledger_entries]
        W[maintenance.maintenance_requests]
        X[sales.listings]
        Y[sales.viewings]
        Z[sales.offers]
    end

    A --> F
    I --> J
    J --> L
    K --> P
    L --> R
    Q --> T
    Q --> U
    Q --> V
    Q --> W
    Q --> X
    Q --> Y
    Q --> Z
```

### Component Architecture

```
internal/modules/engagement/
├── domain/
│   ├── engagement.go            # Aggregate root entity
│   ├── engagement_type.go       # EngagementType value object (rental|sales|tax)
│   ├── engagement_status.go     # EngagementStatus value object + state machine
│   ├── events.go                # Domain events (Created, Activated, Paused, Closed)
│   ├── repositories.go          # Repository interface + EngagementStatistics struct
│   ├── engagement_test.go       # 20 domain tests
│   ├── engagement_type_test.go  # Type validation tests
│   └── engagement_status_test.go # Status transition tests
├── application/
│   └── services/
│       ├── engagement_service.go      # Application service + DTOs
│       └── engagement_service_test.go # 21 service tests with mocks
├── infrastructure/
│   └── repositories/
│       └── engagement_repository.go   # GORM implementation
└── presentation/
    ├── handlers/
    │   └── engagement_handler.go      # Gin HTTP handlers
    └── routes/
        └── engagement_routes.go       # Route registration
```

### Module Bootstrap

The engagement module is registered in `cmd/api/main.go` at **priority 8** (after Property at 7, before Owner at 9). Bootstrap is handled by `cmd/api/bootstrap/modules/engagement.go`:

```go
// Startup sequence:
1. Initialize EngagementRepository (GORM)
2. Register in RepositoryRegistry as "engagement.engagement"
3. Initialize EngagementService
4. Register in ServiceRegistry as "engagement.engagementService"

// Route registration:
5. Create EngagementHandler
6. SetupEngagementRoutes (with auth middleware chain)
```

The module exports `GetEngagementService()` and `GetEngagementRepository()` for cross-module consumption (e.g., the import processor uses the service to auto-create engagements during CSV imports).

---

## Domain Model

### Aggregate Root: Engagement

The `Engagement` entity extends `sharedDomain.AggregateRoot` which provides `ID`, `TenantID`, `CreatedBy`, `UpdatedBy`, `CreatedAt`, `UpdatedAt`, `Version`, and domain event collection.

```go
type Engagement struct {
    sharedDomain.AggregateRoot

    PropertyID     sharedDomain.ID     // FK → property.properties
    OwnerID        sharedDomain.ID     // FK → owner.owners
    EngagementType EngagementType      // rental | sales | tax
    Status         EngagementStatus    // draft | active | paused | closed
    StartDate      *time.Time          // Optional engagement start
    EndDate        *time.Time          // Optional engagement end
    CommissionRate *float64            // Percentage (0-100), type-specific
    Metadata       sharedDomain.JSONMap // Extensible key-value pairs (JSONB)
    Notes          string              // Free-text notes

    // Transient fields populated by JOINs (not persisted)
    PropertyTitle        string  // From property.properties.title
    PropertyNeighborhood string  // From property.properties.neighborhood
    PropertyDistrict     string  // From property.properties.district
    PropertyCity         string  // From property.properties.city
    OwnerName            string  // From owner.owners (company_name or first+last)
}
```

### Value Objects

#### EngagementType
Represents the category of management service:

| Value    | Description                         |
|----------|-------------------------------------|
| `rental` | Rental management (leases, tenants) |
| `sales`  | Sales brokerage (listings, offers)  |
| `tax`    | Tax administration                  |

Methods: `IsValid()`, `String()`, `ParseEngagementType(s string)`

#### EngagementStatus
Represents the lifecycle state with enforced transitions:

| Value    | Description                          |
|----------|--------------------------------------|
| `draft`  | Created but not yet active           |
| `active` | Currently in effect                  |
| `paused` | Temporarily suspended                |
| `closed` | Terminated (terminal — no exit)      |

### State Machine

```
                 ┌──────────────┐
                 │              │
    ┌───────────►│    active    ├───────────┐
    │            │              │           │
    │            └──────┬───────┘           │
    │                   │                   │
    │              pause│                   │close
    │                   │                   │
    │            ┌──────▼───────┐           │
    │            │              │           │
    │  activate  │    paused    ├───────┐   │
    │            │              │ close │   │
    │            └──────┬───────┘       │   │
    │                   │               │   │
    │              activate             │   │
    │                   │               │   │
┌───┴───────────┐       │       ┌───────▼───▼──┐
│               │       │       │              │
│     draft     ├───────┘       │    closed    │
│               │  close        │  (terminal)  │
│               ├──────────────►│              │
└───────────────┘               └──────────────┘
```

**Transition rules** (enforced by `CanTransitionTo()`):
- `draft` → `active`, `closed`
- `active` → `paused`, `closed`
- `paused` → `active`, `closed`
- `closed` → *(none — terminal state)*

Each transition increments `Version`, updates `UpdatedBy`/`UpdatedAt`, and emits a domain event.

### Business Invariants

1. **Uniqueness**: Only one `active` engagement per `(tenant_id, property_id, engagement_type)` tuple. Enforced at:
   - **Domain layer**: Service checks before `Create` and `Activate`
   - **Database layer**: Unique partial index `idx_engagements_unique_active`

2. **Required fields**: `PropertyID`, `OwnerID`, `EngagementType`, `TenantID`, `CreatedBy` — validated in the `NewEngagement()` constructor. Note: `OwnerID` is required at the domain level but **optional in the API request** — if omitted, the service layer auto-derives it from `property.properties.owner_id` via `LookupPropertyOwner()`.

3. **Foreign key integrity**: Property and owner must exist (enforced by FK constraints with `ON DELETE RESTRICT`).

4. **Pagination cap**: List queries enforce `limit ≤ 100` at the service layer.

---

## Data Model Design

### Database Schema

**Schema name**: `engagement`
**Table name**: `engagement.engagements`

```sql
CREATE TABLE engagement.engagements (
    id                UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id         UUID NOT NULL,
    property_id       UUID NOT NULL,
    owner_id          UUID NOT NULL,
    engagement_type   VARCHAR(20) NOT NULL CHECK (engagement_type IN ('rental', 'sales', 'tax')),
    status            VARCHAR(20) NOT NULL DEFAULT 'draft'
                      CHECK (status IN ('draft', 'active', 'paused', 'closed')),
    start_date        DATE,
    end_date          DATE,
    commission_rate   DECIMAL(5,2),
    metadata          JSONB DEFAULT '{}',
    notes             TEXT,
    created_by        UUID NOT NULL,
    updated_by        UUID NOT NULL,
    created_at        TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at        TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    version           INTEGER DEFAULT 1
);
```

### Indexes

| Index Name | Columns | Type | Purpose |
|---|---|---|---|
| `idx_engagements_tenant_id` | `(tenant_id)` | B-tree | RLS and tenant-scoped queries |
| `idx_engagements_property_id` | `(property_id)` | B-tree | Property-scoped lookups |
| `idx_engagements_owner_id` | `(owner_id)` | B-tree | Owner-scoped queries |
| `idx_engagements_type_status` | `(engagement_type, status)` | B-tree Composite | Statistics and filtered listing |
| `idx_engagements_unique_active` | `(tenant_id, property_id, engagement_type)` | Unique Partial (`WHERE status = 'active'`) | Business invariant enforcement |

### Foreign Keys

| Constraint | Target | On Delete |
|---|---|---|
| `fk_engagements_property` | `property.properties(id)` | RESTRICT |
| `fk_engagements_owner` | `owner.owners(id)` | RESTRICT |

### Row-Level Security

```sql
ALTER TABLE engagement.engagements ENABLE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON engagement.engagements
    FOR ALL USING (
        tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID
    );
```

The `NULLIF` wrapper prevents empty-string-to-UUID cast errors when the session variable is unset.

### Permissions

Grants are issued to both `CURRENT_USER` (migration runner) and `maagi_app` (API runtime role):

```sql
GRANT USAGE ON SCHEMA engagement TO maagi_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA engagement TO maagi_app;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA engagement TO maagi_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA engagement
    GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO maagi_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA engagement
    GRANT USAGE, SELECT ON SEQUENCES TO maagi_app;
```

### Entity-Relationship Diagram

```
┌──────────────────────┐
│  property.properties │
│  (id, title, ...)    │
└──────────┬───────────┘
           │ 1
           │
           │ N
┌──────────▼───────────┐         ┌─────────────────┐
│ engagement.engagements│◄────────┤  owner.owners    │
│                       │    N:1  │  (id, name, ...) │
│  id                   │         └─────────────────┘
│  property_id (FK)     │
│  owner_id (FK)        │
│  engagement_type      │
│  status               │
│  commission_rate      │
└──────────┬───────────┘
           │ 1
           │
     ┌─────┼──────────┬──────────────┐
     │ N   │ N        │ N            │ N            │ N          │ N          │ N
┌────▼──┐ ┌▼────────┐ ┌▼───────────┐ ┌▼──────────┐ ┌▼──────────┐ ┌▼──────────┐ ┌▼──────────┐
│leases │ │renter   │ │ledger      │ │maintenance│ │sales      │ │sales      │ │sales      │
│       │ │accounts │ │entries     │ │requests   │ │listings   │ │viewings   │ │offers     │
│(FK)   │ │(FK)     │ │(FK)        │ │(FK)       │ │(FK)       │ │(FK)       │ │(FK)       │
└───────┘ └─────────┘ └────────────┘ └───────────┘ └───────────┘ └───────────┘ └───────────┘
```

---

## API Design

### Endpoints

All endpoints require `Authorization: Bearer <JWT>` and operate within the tenant context extracted from the token.

#### Engagement CRUD

| Method | Path | Handler | Description |
|--------|------|---------|-------------|
| `POST` | `/api/v1/engagements` | `CreateEngagement` | Create in draft status |
| `GET` | `/api/v1/engagements` | `ListEngagements` | Paginated list with filters |
| `GET` | `/api/v1/engagements/statistics` | `GetStatistics` | SQL-aggregated counts |
| `GET` | `/api/v1/engagements/:id` | `GetEngagement` | Single engagement detail |
| `PATCH` | `/api/v1/engagements/:id` | `UpdateEngagement` | Update mutable fields |

#### Lifecycle Transitions

| Method | Path | Handler | Description |
|--------|------|---------|-------------|
| `POST` | `/api/v1/engagements/:id/activate` | `ActivateEngagement` | draft/paused → active |
| `POST` | `/api/v1/engagements/:id/pause` | `PauseEngagement` | active → paused |
| `POST` | `/api/v1/engagements/:id/close` | `CloseEngagement` | any → closed (terminal) |

#### Property-Scoped

| Method | Path | Handler | Description |
|--------|------|---------|-------------|
| `GET` | `/api/v1/properties/:id/engagements` | `ListByProperty` | All engagements for a property |

### Route Registration Order

The `/statistics` route **must** be registered before `/:id` to prevent Gin from matching the literal string "statistics" as a UUID parameter:

```go
engagements.GET("/statistics", handler.GetStatistics)  // ← BEFORE /:id
engagements.GET("/:id", handler.GetEngagement)
```

### Middleware Chain

```
RequireAuth() → TenantContextMiddleware() → DataAccessMiddleware()
```

- **RequireAuth**: Validates JWT, extracts user claims
- **TenantContextMiddleware**: Sets `tenant_id` in Gin context from JWT
- **DataAccessMiddleware**: Enforces RBAC whitelist for restricted roles

### Request/Response DTOs

#### CreateEngagementRequest
```json
{
  "property_id": "uuid (required)",
  "owner_id": "uuid (optional — auto-derived from property if omitted)",
  "engagement_type": "rental | sales | tax (required)",
  "start_date": "2026-03-01 (optional)",
  "end_date": "2027-02-28 (optional)",
  "commission_rate": 5.00,
  "metadata": { "contract_ref": "CTR-2026-001" },
  "notes": "Exclusive rental mandate"
}
```

If `owner_id` is omitted, the service layer queries `property.properties.owner_id` to auto-derive it. The domain constructor still requires a non-empty owner ID — the auto-derivation happens before the constructor call.

#### UpdateEngagementRequest
Only provided fields are updated; omitted fields remain unchanged:
```json
{
  "start_date": "2026-04-01",
  "end_date": "2027-03-31",
  "commission_rate": 6.50,
  "notes": "Updated terms"
}
```

#### EngagementResponse
```json
{
  "id": "uuid",
  "tenant_id": "uuid",
  "property_id": "uuid",
  "owner_id": "uuid",
  "engagement_type": "rental",
  "status": "active",
  "start_date": "2026-03-01",
  "end_date": "2027-02-28",
  "commission_rate": 5.00,
  "metadata": {},
  "notes": "...",
  "property_title": "Villa duplex",
  "property_neighborhood": "Cocody",
  "property_district": "Riviera 3",
  "property_city": "Abidjan",
  "owner_name": "N'Dri Hélène Kouassi",
  "created_at": "2026-01-15T10:30:00Z",
  "updated_at": "2026-02-13T14:20:00Z",
  "created_by": "uuid",
  "updated_by": "uuid"
}
```

#### EngagementStatisticsResponse
```json
{
  "total": 304,
  "by_status": { "active": 280, "draft": 10, "paused": 8, "closed": 6 },
  "by_type": { "rental": 200, "sales": 60, "tax": 44 },
  "by_type_and_status": {
    "rental": { "active": 185, "draft": 5, "paused": 6, "closed": 4 },
    "sales": { "active": 55, "draft": 3, "paused": 1, "closed": 1 },
    "tax": { "active": 40, "draft": 2, "paused": 1, "closed": 1 }
  },
  "expiring_soon": 12,
  "drafts_count": 10
}
```

### List Query Parameters

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| `offset` | int | 0 | Pagination offset |
| `limit` | int | 20 | Page size (max 100) |
| `type` | string | — | Filter: `rental`, `sales`, `tax` |
| `status` | string | — | Filter: `draft`, `active`, `paused`, `closed` |
| `property_id` | uuid | — | Filter by property |
| `owner_id` | uuid | — | Filter by owner |

### Standard Response Wrapper

All responses follow MAAGI's standard envelope:

```json
{
  "success": true,
  "message": "Engagement created successfully",
  "data": { ... }
}
```

Error responses use `presentation.SendErrorResponse()` with appropriate HTTP status codes.

---

## Application Services

### EngagementService

The service layer orchestrates domain operations and enforces application-level business rules.

#### Create Flow
```
1. Parse and validate EngagementType
2. Check for existing active engagement of same type on same property
   → If exists: return error "an active {type} engagement already exists"
3. If owner_id is empty, auto-derive via LookupPropertyOwner(propertyID, tenantID)
   → Queries property.properties.owner_id
   → If property not found or has no owner: return error
4. Call NewEngagement() constructor (validates invariants, emits CreatedEvent)
5. Persist via repository.Create()
6. Return EngagementResponse DTO
```

#### Activate Flow
```
1. FindByID (with property/owner joins)
2. Check for another active engagement of same type for same property
   → If exists and different ID: return error
3. Call engagement.Activate(userID) (validates state machine, emits ActivatedEvent)
4. Persist via repository.Update()
5. Return EngagementResponse DTO
```

#### Statistics Flow
```
1. Query 1: SELECT engagement_type, status, COUNT(*) GROUP BY engagement_type, status
   → Computes: Total, ByStatus, ByType, ByTypeAndStatus, DraftsCount
2. Query 2: SELECT COUNT(*) WHERE status='active' AND end_date BETWEEN NOW() AND NOW()+30 days
   → Computes: ExpiringSoon
3. Convert domain maps (typed keys) to string maps for JSON serialization
4. Return EngagementStatisticsResponse DTO
```

### Repository Implementation

The GORM repository uses `database.GetDB(ctx, r.db)` to support transaction propagation from the application layer. All queries are tenant-scoped by `tenant_id`.

#### JOIN Strategy
The `FindByID` and `List` methods perform LEFT JOINs to populate transient fields:

```sql
SELECT e.*,
       p.title AS property_title,
       p.neighborhood AS property_neighborhood,
       p.district AS property_district,
       p.city AS property_city,
       COALESCE(NULLIF(o.company_name, ''), CONCAT(o.first_name, ' ', o.last_name)) AS owner_name
FROM engagement.engagements e
LEFT JOIN property.properties p ON p.id = e.property_id
LEFT JOIN owner.owners o ON o.id = e.owner_id
WHERE e.tenant_id = ?
```

The owner name resolution uses `COALESCE(NULLIF(company_name, ''), first+last)` to handle both corporate and individual owners.

#### LookupPropertyOwner

The `LookupPropertyOwner(ctx, propertyID, tenantID)` method queries `property.properties` to resolve the owner for a given property. Used by the service layer to auto-derive `owner_id` when not provided in the create request:

```sql
SELECT owner_id FROM property.properties WHERE id = ? AND tenant_id = ?
```

---

## Event-Driven Integration

### NATS JetStream Configuration

Defined in `configs/events/event_streams.json`:

```json
{
  "name": "engagement-events",
  "description": "Engagement lifecycle events (rental, sales, tax management)",
  "retention_policy": "interest",
  "max_messages": 1000000,
  "max_bytes": 1073741824,
  "max_age_hours": 24,
  "replicas": 1,
  "subjects": [
    "engagement.created",
    "engagement.activated",
    "engagement.paused",
    "engagement.closed"
  ]
}
```

### Domain Events

All events implement the `sharedDomain.DomainEvent` interface with methods: `GetEventID()`, `GetEventType()`, `GetAggregateID()`, `GetAggregateType()`, `GetOccurredAt()`, `GetUserID()`, `GetTenantID()`, `GetPayload()`.

| Event | Subject | Trigger | Consumers | Payload Fields |
|-------|---------|---------|-----------|----------------|
| `EngagementCreatedEvent` | `engagement.created` | `NewEngagement()` | — | engagement_id, property_id, owner_id, tenant_id, engagement_type, created_by |
| `EngagementActivatedEvent` | `engagement.activated` | `Activate()` | `sales.EngagementActivatedHandler` (auto-creates draft listing for sales type) | engagement_id, property_id, owner_id, tenant_id, engagement_type, activated_by |
| `EngagementPausedEvent` | `engagement.paused` | `Pause()` | `sales.EngagementPausedHandler` (pauses the engagement's listings, cancels scheduled viewings) | engagement_id, property_id, tenant_id, engagement_type, paused_by |
| `EngagementClosedEvent` | `engagement.closed` | `Close()` | `sales.EngagementClosedHandler` (withdraws listings, cancels viewings, rejects pending offers); `financial.EngagementTerminatedOwnerAccountHandler` (when the owner has no active engagement left: owner account closed, pending payout or overpaid from its balance) | engagement_id, property_id, tenant_id, engagement_type, closed_by |

Events are added to the aggregate root via `AddEvent()`; `EngagementService` writes them to `messaging.event_outbox` in the same transaction as the change (`create`/`update` helpers, wired with `WithOutbox`) and clears them, and the outbox relay publishes them to NATS. Every engagement change goes through the service (the hierarchy import and the daily scheduled handover included). Before December 2026 the events were never written to the outbox.

---

## Engagement Lifecycle Impact on Downstream Modules

This section defines how engagement state transitions affect leases, maintenance requests, financial operations, and sales workflows. The engagement is the **mandate** — the formal authorization for the agency to act on behalf of the property owner. Its lifecycle directly governs what downstream operations are permitted.

### Impact Matrix

| Downstream Entity | Engagement Type | On `active` | On `paused` | On `closed` |
|---|---|---|---|---|
| **Leases** | `rental` | New leases can be created | **No new leases**; existing leases continue until their own end date | **No new leases**; existing leases must be terminated or transferred |
| **Rent collection** | `rental` | Normal rent invoicing and payment processing | **Invoicing continues** for existing leases (agency still manages active leases) | **Invoicing stops**; final settlement required |
| **Maintenance requests** | `rental` | Tenants and agents can create requests | **New requests allowed** (duty of care for existing tenants) | **No new requests**; pending requests must be resolved or transferred |
| **Owner financial accounts** | `rental` / `tax` | Normal commission deductions and disbursements | **Disbursements continue** for existing obligations | **Final reconciliation**; outstanding balance settled and account frozen |
| **Tax administration** | `tax` | Normal tax filing and payment operations | **No new filings**; in-progress filings continue | **No new operations**; final filing and handover |
| **Sales listings** | `sales` | Draft listing auto-created on activation; can be published | **Listing auto-paused**; no new viewings or offers accepted | **Listing withdrawn**; all pending offers rejected |
| **Viewings** | `sales` | Can be scheduled and conducted | **No new viewings**; existing confirmed viewings honored | **All viewings cancelled** |
| **Offers** | `sales` | Can be submitted and negotiated | **No new offers**; existing negotiations can continue | **All pending offers rejected** |

### Detailed Lifecycle Rules

#### Rental Engagement (`rental`)

**Active → Paused**
- **Leases**: No new leases can be created under this engagement. Existing active leases remain in effect — the agency continues to manage them (collect rent, handle maintenance) until the engagement resumes or the lease reaches its natural end date. The pause represents a temporary suspension of the mandate to onboard new tenants, not an abandonment of existing obligations.
- **Rent collection**: Continues for all active leases. Invoices are generated, payments are processed, and commissions are deducted as normal. The agency's financial obligations to existing tenants and the owner persist.
- **Maintenance**: New maintenance requests are still accepted for properties with active leases — the agency has a duty of care to existing tenants regardless of engagement status.
- **Financial**: Commission deductions and owner disbursements continue for active leases. No new financial accounts are created.

**Active → Closed** / **Paused → Closed**
- **Leases**: No new leases can be created. Existing active leases must follow one of:
  1. **Natural expiry** — lease runs until its end date, then is not renewed.
  2. **Early termination** — lease is terminated with proper notice per the lease terms.
  3. **Transfer** — if the owner engages a new agency, leases are transferred to the new engagement.
- **Rent collection**: Final rent collection for the current billing period. A settlement process calculates outstanding commissions, pending disbursements, and any deposits held. The owner receives a final statement.
- **Maintenance**: No new requests accepted. All pending/in-progress requests must be resolved (completed or cancelled with tenant notification) before the engagement can be fully wound down.
- **Financial**: Final reconciliation of the owner's financial account. Outstanding balance is disbursed, commission adjustments are finalized, and the account is marked as settled.

#### Tax Engagement (`tax`)

**Active → Paused**
- **Tax filings**: No new tax filings can be initiated. Filings already in progress (submitted but not yet processed by tax authorities) continue to completion — the agency remains responsible for their outcome.
- **Tax payments**: Scheduled tax payments for in-progress filings proceed as normal.
- **Financial**: No new tax-related charges or commission deductions. Existing obligations are honored.

**Active → Closed** / **Paused → Closed**
- **Tax filings**: No new filings. A handover report is generated summarizing all filings made, their statuses, and any outstanding obligations. The property owner (or their new agent) receives the full filing history.
- **Tax payments**: All pending tax payments must be settled. No new payment schedules are created.
- **Financial**: Final reconciliation of tax-related financial entries. Outstanding tax commission fees are settled.

#### Sales Engagement (`sales`)

**Active → Paused**
- **Listings**: Active/published listings are automatically paused (status → `paused`). They remain in the system but are hidden from public search and no longer accept inquiries.
- **Viewings**: No new viewings can be scheduled. Already-confirmed viewings (with a scheduled date in the future) are honored — cancelling confirmed viewings could damage the agency's reputation.
- **Offers**: No new offers are accepted. Existing offers in negotiation (status `pending` or `countered`) can continue to their resolution (accepted, rejected, or expired). This prevents the disruption of active deal-making.
- **Transactions**: In-progress transactions (offer accepted, awaiting closing) continue to completion.

**Active → Closed** / **Paused → Closed**
- **Listings**: Listing is withdrawn (status → `withdrawn`). Removed from all public channels.
- **Viewings**: All future viewings are cancelled. Completed viewings remain in history.
- **Offers**: All pending offers are rejected with a system-generated reason ("Engagement terminated"). Accepted offers that have progressed to a transaction continue to closing (contractual obligation).
- **Transactions**: In-progress transactions must be completed — the agency has a contractual obligation to close deals already under contract. The engagement cannot be fully wound down until all transactions reach a terminal state (completed, cancelled, or failed).

### Current Implementation Status

> **Updated March 31, 2026**: All 10 downstream enforcement rules are now implemented. Downstream modules consume `engagement.paused` and `engagement.closed` events. Lease creation and maintenance request creation validate engagement status via the `EngagementStatusAdapter`. Sales module cascades pause/close to listings, viewings, and offers. Financial module posts reconciliation entries and freezes owner accounts on closure. Tax module generates handover reports and closes tax accounts on closure.

| Capability | Status | Implementation Notes |
|---|---|---|
| Events published | ✅ Implemented (December 2026) | Written to the outbox with each change; before, recorded but never published, so the handlers below had never run |
| Sales auto-creates listing on activate | ✅ Implemented | `EngagementActivatedHandler` in sales module |
| Lease creation checks engagement status | ✅ Implemented | `LeaseService.CreateLease()` validates active rental engagement via `EngagementStatusChecker` interface |
| Sales listing auto-paused on pause | ✅ Implemented | `EngagementPausedHandler` pauses active listings; skips draft, sold, expired, withdrawn |
| Sales listing withdrawn on close | ✅ Implemented | `EngagementClosedHandler` withdraws all non-terminal listings (active, paused, draft) |
| Offers rejected on close | ✅ Implemented | `EngagementClosedHandler` rejects pending and countered offers; accepted offers are preserved (contractual obligation) |
| Viewings cancelled on close | ✅ Implemented | `EngagementClosedHandler` cancels scheduled and confirmed viewings; `EngagementPausedHandler` cancels only unconfirmed (scheduled) viewings |
| Owner account on close | ✅ Implemented | `EngagementTerminatedOwnerAccountHandler`: when the owner's last active engagement closes, the owner account becomes `closed` (balance 0), `pending_payout` (> 0) or `overpaid` (< 0); another active engagement leaves it as is |
| Maintenance freeze on close | ✅ Implemented | `MaintenanceRequestService.CreateMaintenanceRequest()` rejects requests when rental engagement is closed; paused engagements still allow requests (duty of care) |
| Tax on close | Not an event handler | An ended tax engagement gets no new tax files: opening a fiscal year only covers active engagements. The owner statement at the end of an engagement is planned with the property tax redesign (P1.3d). The former `TaxEngagementClosedHandler` was removed |

### Implementation Details (March 2026)

**Lease module** — `LeaseService` now accepts an optional `EngagementStatusChecker` via `WithEngagementChecker()`. When wired, `CreateLease()` calls `HasActiveEngagement()` and returns `ErrNoActiveRentalEngagement` if no active rental engagement exists. The checker is implemented by `EngagementStatusAdapter` which delegates to `EngagementRepository.FindActiveByPropertyAndType()`.

**Sales module** — Two new event handlers registered in `SalesModule.RegisterEventHandlers()`:
- `EngagementPausedHandler` (`engagement.paused`) — pauses active listings, cancels scheduled viewings. Offers in negotiation are left untouched per business rules.
- `EngagementClosedHandler` (`engagement.closed`) — withdraws all non-terminal listings, cancels all future viewings (scheduled + confirmed), rejects pending/countered offers. Accepted offers are contractual obligations and are preserved.

Both handlers use the inbox idempotency pattern and process items individually — a single failed listing/viewing/offer does not block processing of the remaining items.

**Maintenance module** — `MaintenanceRequestService` now accepts an optional `EngagementStatusChecker` via `WithEngagementChecker()`. When wired, `CreateMaintenanceRequest()` calls `IsEngagementClosed()` and returns `ErrEngagementClosed` for properties with a closed rental engagement. Uses a fail-open strategy: if the engagement check itself fails, the request is allowed (maintenance should not be blocked by infrastructure issues).

**Adapter** — `EngagementStatusAdapter` in `rental/infrastructure/adapters/` implements both the lease and maintenance checker interfaces. It wraps the `EngagementRepository` and provides:
- `HasActiveEngagement()` — checks for `status = 'active'` engagement of the given type
- `IsEngagementClosed()` — checks if the engagement for the property/type has `status = 'closed'`

**Financial module** — `EngagementTerminatedOwnerAccountHandler` (`engagement.closed`, rental and tax engagements): the owner account spans all the owner's properties, so it acts only when the owner has no other active engagement (`OwnerEngagementLister`, the engagement repository). The account then becomes `closed` (balance 0), `pending_payout` (> 0) or `overpaid` (< 0); an already closed account is left alone. The former `EngagementClosedFinancialHandler` (a zero-amount `engagement_closure` ledger entry, and a status change that was never saved) was removed.

**Tax module** — no handler on `engagement.closed`. The former `TaxEngagementClosedHandler` closed every taxpayer profile of the owner on any tax engagement closing (the tax files reference them, and the owner may keep other properties) and generated a statement with the pre-redesign service; it was removed. An ended tax engagement simply gets no new tax files.

---

## Cross-Module Integration

### Foreign Key References

Migration `20260220000001_add_engagement_fks.sql` adds `engagement_id` columns to four tables in other modules:

| Table | FK Column | Constraint | On Delete |
|-------|-----------|------------|-----------|
| `rental.leases` | `engagement_id` | `fk_leases_engagement` | SET NULL |
| `financial.renter_accounts` | `engagement_id` | `fk_renter_accounts_engagement` | SET NULL |
| `financial.ledger_entries` | `engagement_id` | `fk_ledger_entries_engagement` | SET NULL |
| `maintenance.maintenance_requests` | `engagement_id` | `fk_maintenance_requests_engagement` | SET NULL |
| `sales.listings` | `engagement_id` | `fk_sales_listings_engagement` | SET NULL |
| `sales.offers` | `engagement_id` | `fk_sales_offers_engagement` | SET NULL |
| `sales.viewings` | `engagement_id` | `fk_sales_viewings_engagement` | SET NULL |

All use `ON DELETE SET NULL` to avoid cascading data loss — if an engagement is removed, the downstream records become orphaned but are not deleted.

### Data Backfill Strategy

The FK migration includes a multi-step backfill to retroactively link existing data:

```
Step 1: INSERT INTO engagement.engagements
        → Create rental engagements for all properties with active/pending leases
        → Owner ID resolved from property.properties.owner_id

Step 2: UPDATE rental.leases SET engagement_id = ...
        → Match via (tenant_id, property_id, type='rental', status='active')

Step 3: UPDATE financial.renter_accounts SET engagement_id = ...
        → Propagate from lease via lease_id

Step 4: UPDATE financial.ledger_entries SET engagement_id = ...
        → Renter entries: propagate from renter_account
        → Owner entries: match via property_id
```

### Import Processor Integration

The `LegacyComboProcessor` in the import module is wired with `EngagementService` at bootstrap time via the `WithEngagementService()` setter. During CSV imports, engagements are created automatically.

#### Engagement Type Resolution

The processor supports two modes for determining which engagement types to create:

**Mode 1: Explicit (via `engagement_type` column)**

When the CSV contains an `engagement_type` column with pipe-delimited values, only those types are created:

| CSV Value | Engagements Created |
|-----------|-------------------|
| `rental` | Rental only |
| `rental\|tax` | Rental + Tax |
| `rental\|tax\|sales` | All three |
| `sales` | Sales only |

**Mode 2: Auto-derived (when `engagement_type` is empty)**

Falls back to the original heuristic:
- **Rental**: Always created (for non-"sold" properties)
- **Tax**: Created when `owner_tax_id` is present
- **Sales**: Created when `property_status` = "sold"

#### Commission Rate Columns

Two dedicated commission rate columns control the rate passed to `CreateEngagementRequest`:

| Column | Maps To | Default |
|--------|---------|---------|
| `rental_commission_rate` | Rental engagement `commission_rate` + owner account `commission_rate` | 5.0 |
| `tax_commission_rate` | Tax engagement `commission_rate` | 5.0 |

The `rental_commission_rate` is also used when creating the owner's financial account (`financialServices.CreateOwnerAccountRequest.CommissionRate`).

#### Template Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `engagement_type` | string | No | Pipe-delimited: `rental\|tax\|sales` |
| `rental_commission_rate` | number | No | Agency commission % for rental (default: 5.0) |
| `tax_commission_rate` | number | No | Agency commission % for tax (default: 5.0) |

### Sales Module Event Integration

The sales module subscribes to engagement domain events for automated workflow:

#### EngagementActivatedHandler (`engagement.activated`)
When a sales engagement is activated, the `EngagementActivatedHandler` in `internal/modules/sales/infrastructure/events/engagement_handler.go`:

1. Filters for `engagement_type === "sales"` — skips rental/tax activations
2. Checks if a listing already exists for this engagement (idempotency)
3. Auto-creates a **draft listing** via `SalesListingService.CreateListing()` with:
   - `property_id` from the engagement
   - `engagement_id` linking the listing to its engagement
   - `listing_type: "sale"`
   - `title: "Draft listing"` (agent can update later)
4. Uses the inbox pattern (`InboxStore.ProcessIdempotent()`) for at-least-once delivery guarantees

This means activating a sales engagement automatically provisions the listing infrastructure, allowing agents to immediately fill in pricing details and publish.

#### SaleCompletedHandler (`sales.transaction.completed`)
When a sale transaction completes, the `SaleCompletedHandler` in `internal/modules/sales/infrastructure/events/sale_completed_handler.go` posts commission entries to the financial ledger via `SalesFinancialAdapter`:

1. Parses sale price and commission rate from the transaction
2. Calculates commission amount and net proceeds
3. Posts ledger entry to owner account via `LedgerService.PostChargeToOwner()`
4. Uses inbox pattern for idempotent processing

#### Bootstrap Wiring
Event handlers are registered in `cmd/api/bootstrap/modules/sales.go` via `RegisterEventHandlers()`, which is called from `cmd/api/main.go` after the financial module is initialized (to ensure ledger service is available).

---

## Frontend Architecture

### Component Tree

```
frontend/maagi-ui/src/
├── types/engagement.ts                    # TypeScript interfaces
├── types/sales.ts                         # Sales TypeScript interfaces
├── services/engagementApi.ts              # HTTP client service
├── services/salesApi.ts                   # Sales API client (25+ methods)
├── stores/engagementStore.ts              # Pinia state management
├── features/engagements/
│   ├── composables/
│   │   ├── useEngagement.ts               # Business logic + i18n + toasts
│   │   └── useEngagementNavigation.ts     # Route navigation helpers
│   ├── components/
│   │   ├── EngagementTable.vue            # Sortable data table
│   │   ├── EngagementFilters.vue          # Preset chips + type dropdown + search
│   │   ├── EngagementStatusBadge.vue      # Color-coded status pills
│   │   └── EngagementTypeBadge.vue        # Color-coded type pills
│   └── views/
│       ├── EngagementListView.vue         # List + stats + filters + pagination
│       ├── EngagementDetailView.vue       # Detail + actions + related entities
│       ├── EngagementCreateView.vue       # Create form with rich property dropdown + auto-derived owner
│       └── EngagementEditView.vue         # Edit form (mutable fields only)
└── features/properties/components/tabs/
    ├── PropertySalesEngagementTab.vue     # Sales engagement sub-tabs (listing, viewings, offers)
    └── EngagementHeader.vue               # Engagement header with type/status/commission
```

### Routes

| Path | Name | View | Auth |
|------|------|------|------|
| `/engagements` | `engagements` | `EngagementListView` | Required |
| `/engagements/create` | `engagements-create` | `EngagementCreateView` | Required |
| `/engagements/:id` | `engagements-detail` | `EngagementDetailView` | Required |
| `/engagements/:id/edit` | `engagements-edit` | `EngagementEditView` | Required |

All routes use `meta: { requiresAuth: true }` enforced by the global navigation guard. The "Engagements" menu item appears under the **Portfolio** section in the sidebar navigation.

### State Management (Pinia)

```typescript
// Store: 'engagement'
State:
  engagements: Engagement[]          // Current page of list results
  currentEngagement: Engagement|null // Selected engagement for detail/edit
  statistics: EngagementStatistics   // Aggregated counts from /statistics
  isLoading / isLoadingStats / isCreating / isUpdating: boolean
  error: string|null
  pagination: { page, pageSize, totalItems, totalPages, hasNext, hasPrev }
  filters: EngagementListFilters

Getters:
  hasEngagements      // engagements.length > 0
  activeEngagements   // filtered by status === 'active'
  engagementsByType   // grouped Record<type, Engagement[]>
  engagementsByStatus // grouped Record<status, Engagement[]>
```

### API Service

The `EngagementApiService` class wraps `createApiClient()` with a 15-second timeout and provides typed methods for every backend endpoint. The `getStatistics()` method calls `GET /engagements/statistics` directly — no client-side computation.

### UI Design

#### List View
Two rows of KPI cards:
- **Row 1 — Status Overview** (5 cards): Total | Active (green) | Paused (yellow) | Draft (gray) | Closed (red)
- **Row 2 — Type Breakdown + Attention** (4 cards): Rental (blue) | Sales (purple) | Tax (amber) | Expiring Soon (amber accent border)

Below the cards: filter bar with preset chips (with counts), type dropdown, search input, and table/card view toggle. The table shows property title with location subtitle (neighborhood, district, city) matching the property list view pattern.

#### Create View
Rich searchable property dropdown (matching the `LeaseBasicInfoForm.vue` pattern) replaces the previous plain-text UUID inputs. Features:
- **Property dropdown**: On mount, loads properties (via `propertyApi.getProperties()`) and owners (via `ownerService.getOwners()`) in parallel, enriches properties with owner display names
- **Active filter**: Only non-draft, non-archived properties appear in the dropdown
- **Search**: Filters across title, property code, city, neighborhood, district, address, and owner name
- **Dropdown items**: Property type icon, title, property code badge, expanded location (neighborhood + district + city), owner name
- **Auto-derived owner**: On property selection, the owner is auto-populated and shown as a read-only info field. The `owner_id` is sent in the request if available; the backend will auto-derive from the property if empty.
- **Query param pre-fill**: Supports `?propertyId=<uuid>` to pre-select a property (e.g., from the property detail page)
- **Click-outside handler** and **clear button** for dropdown management

#### Detail View
Header with ID, status badge, type badge, and context-aware action buttons (Activate, Pause, Edit, Close — visibility depends on current status). Quick-nav cards for property and owner. Detail sections for dates, commission, notes, and metadata.

#### Sales Engagement Integration
When a property has a sales engagement, the property detail page shows a **Sales** tab (`PropertySalesEngagementTab.vue`) with three sub-tabs:

- **Listing**: Draft mode shows editable form (asking price, currency, commission rate, description). Published mode shows read-only details with metrics (views, inquiries, viewings). Action buttons: Publish, Pause (amber with PauseIcon), Withdraw (red with XCircleIcon).
- **Viewings**: Inline scheduling form (viewer name, phone, date/time, viewing type, agent notes). Table view with styled action buttons: Confirm (green, CheckCircleIcon), Complete (primary, CheckIcon), Cancel (red, XMarkIcon), No-Show (amber, ExclamationTriangleIcon).
- **Offers**: Table view with buyer info, offer amount, counter amount, status badges. Action buttons: Accept, Reject, Counter.

The `EngagementHeader` component shows engagement type badge, status badge, commission rate, and date range with a "View Details" link to the engagement detail page.

### Internationalization

Translations in both English and French under `src/locales/enhanced/{en,fr}/engagements.json`:
- Status labels, type labels, filter presets, action buttons
- Dashboard KPI labels, form labels, error messages, success toasts
- Table column headers, empty state text

---

## Security Architecture

### Authentication & Authorization

- **JWT Authentication**: All endpoints require valid Bearer token
- **Tenant Isolation**: RLS policy on `engagement.engagements` restricts all queries to the current tenant
- **RBAC**: `DataAccessMiddleware` uses a whitelist for restricted roles (system admin, financial manager, property owner, tenant/renter). Agency admins and property managers have unrestricted access to engagement endpoints.
- **User Audit Trail**: `created_by` and `updated_by` track which user performed each operation

### Data Protection

- **FK Constraints**: `ON DELETE RESTRICT` on property and owner references prevents orphaning engagements
- **Optimistic Concurrency**: `version` field incremented on every state transition; can be used for conflict detection
- **Input Validation**: Engagement type and status values are validated against closed enums at both domain and database levels (CHECK constraints)

---

## Testing Strategy

### Backend Tests (42 total, all passing)

#### Domain Tests (24 tests)

**`engagement_test.go`** (20 tests):
- Constructor validation: empty property ID, empty owner ID, invalid type, empty tenant ID, empty created-by
- All 3 engagement types created successfully
- State transitions: Activate from draft, Pause from active, Close from active
- Invalid transitions: Activate from closed, Pause from draft, Pause from closed
- Full lifecycle: draft → active → paused → active → closed
- Version increment on each transition

**`engagement_status_test.go`** (2 tests):
- `IsValid()` for all 4 statuses + invalid strings
- `CanTransitionTo()` for all 16 status pair combinations
- `ParseEngagementStatus()` valid + invalid

**`engagement_type_test.go`** (2 tests):
- `IsValid()` for all 3 types + invalid strings
- `ParseEngagementType()` valid + invalid

#### Service Tests (21 tests)

**`engagement_service_test.go`** with mock repository:
- Create: success, optional fields, invalid type, duplicate active, repo error
- Activate: success, blocked by existing active, not found
- Pause: success, invalid transition (from draft)
- Close: success, from closed (error), from draft, from paused
- Get: success, not found
- GetByPropertyAndType: success, not found
- List: success, limit clamping (200 → 100)
- ListByProperty, ListByOwner: success
- Update: success, not found

### Frontend Tests

Currently manual testing only. E2E test coverage recommended for:
- Engagement list view with statistics
- Create/edit forms with validation
- Lifecycle transitions (activate, pause, close)
- Filter preset interaction
- Pagination

---

## Migration Strategy

### Migration Files

| # | File | Purpose |
|---|------|---------|
| 1 | `20260213000001_create_engagement_tables.sql` | Schema creation, table, indexes, unique constraint, FK to property/owner, RLS, permissions |
| 2 | `20260213000002_engagement_schema_permissions.sql` | Dedicated `maagi_app` role grants (safety net if migration 1 partially fails) |
| 3 | `20260220000001_add_engagement_fks.sql` | Add `engagement_id` FK to leases, renter_accounts, ledger_entries, maintenance_requests; backfill data |
| 4 | `20260220000002_fix_engagement_rls_policy.sql` | Standardize RLS policy to use `NULLIF` pattern |

### Rollback Support

All migrations include `-- +goose Down` sections:
- Migration 1: Drops table and schema
- Migration 3: Drops FK constraints, indexes, columns, and best-effort cleanup of backfilled engagements

### Idempotency

All migrations use `IF NOT EXISTS` / `IF EXISTS` guards:
- `CREATE SCHEMA IF NOT EXISTS engagement`
- `ADD COLUMN IF NOT EXISTS engagement_id`
- Conditional FK creation checking `information_schema.table_constraints`

---

## File Reference

### Backend

| File | Description |
|------|-------------|
| `internal/modules/engagement/domain/engagement.go` | Aggregate root entity |
| `internal/modules/engagement/domain/engagement_type.go` | Type value object |
| `internal/modules/engagement/domain/engagement_status.go` | Status value object + state machine |
| `internal/modules/engagement/domain/events.go` | 4 domain events |
| `internal/modules/engagement/domain/repositories.go` | Repository interface (incl. `LookupPropertyOwner`) + statistics struct |
| `internal/modules/engagement/application/services/engagement_service.go` | Service + DTOs |
| `internal/modules/engagement/infrastructure/repositories/engagement_repository.go` | GORM implementation |
| `internal/modules/engagement/presentation/handlers/engagement_handler.go` | HTTP handlers |
| `internal/modules/engagement/presentation/routes/engagement_routes.go` | Route registration |
| `cmd/api/bootstrap/modules/engagement.go` | Module bootstrap |
| `configs/events/event_streams.json` | NATS stream config |
| `internal/modules/import/infrastructure/processors/legacy_combo_import_processor.go` | Legacy combo CSV import with engagement auto-creation |
| `internal/modules/sales/domain/listing.go` | Sales listing aggregate root |
| `internal/modules/sales/domain/offer.go` | Sales offer entity |
| `internal/modules/sales/domain/viewing.go` | Sales viewing entity |
| `internal/modules/sales/domain/transaction.go` | Sales transaction entity |
| `internal/modules/sales/domain/events.go` | 13 sales domain events |
| `internal/modules/sales/domain/repositories.go` | 4 repository interfaces |
| `internal/modules/sales/application/services/sales_listing_service.go` | Listing service |
| `internal/modules/sales/application/services/sales_viewing_service.go` | Viewing service |
| `internal/modules/sales/application/services/sales_offer_service.go` | Offer service |
| `internal/modules/sales/infrastructure/repositories/sales_listing_repository.go` | GORM listing repository |
| `internal/modules/sales/infrastructure/repositories/sales_viewing_repository.go` | GORM viewing repository |
| `internal/modules/sales/infrastructure/repositories/sales_offer_repository.go` | GORM offer repository |
| `internal/modules/sales/infrastructure/repositories/sales_transaction_repository.go` | GORM transaction repository |
| `internal/modules/sales/infrastructure/adapters/financial_adapter.go` | Sales-to-financial ledger adapter |
| `internal/modules/sales/infrastructure/events/sale_completed_handler.go` | Sale completed event handler |
| `internal/modules/sales/infrastructure/events/engagement_handler.go` | Engagement activated handler |
| `internal/modules/sales/presentation/handlers/sales_listing_handler.go` | Listing HTTP handlers |
| `internal/modules/sales/presentation/handlers/sales_viewing_handler.go` | Viewing HTTP handlers |
| `internal/modules/sales/presentation/handlers/sales_offer_handler.go` | Offer HTTP handlers |
| `internal/modules/sales/presentation/routes/sales_routes.go` | Sales route registration |
| `cmd/api/bootstrap/modules/sales.go` | Sales module bootstrap |

### Frontend

| File | Description |
|------|-------------|
| `frontend/maagi-ui/src/types/engagement.ts` | TypeScript interfaces |
| `frontend/maagi-ui/src/types/sales.ts` | Sales TypeScript interfaces |
| `frontend/maagi-ui/src/services/engagementApi.ts` | API client |
| `frontend/maagi-ui/src/services/salesApi.ts` | Sales API client |
| `frontend/maagi-ui/src/stores/engagementStore.ts` | Pinia store |
| `frontend/maagi-ui/src/features/engagements/composables/useEngagement.ts` | Business composable |
| `frontend/maagi-ui/src/features/engagements/composables/useEngagementNavigation.ts` | Navigation composable |
| `frontend/maagi-ui/src/features/engagements/components/EngagementTable.vue` | Data table |
| `frontend/maagi-ui/src/features/engagements/components/EngagementFilters.vue` | Filter bar |
| `frontend/maagi-ui/src/features/engagements/components/EngagementStatusBadge.vue` | Status badge |
| `frontend/maagi-ui/src/features/engagements/components/EngagementTypeBadge.vue` | Type badge |
| `frontend/maagi-ui/src/features/engagements/views/EngagementListView.vue` | List view |
| `frontend/maagi-ui/src/features/engagements/views/EngagementDetailView.vue` | Detail view |
| `frontend/maagi-ui/src/features/engagements/views/EngagementCreateView.vue` | Create form |
| `frontend/maagi-ui/src/features/engagements/views/EngagementEditView.vue` | Edit form |
| `frontend/maagi-ui/src/features/properties/components/tabs/PropertySalesEngagementTab.vue` | Sales engagement tab |
| `frontend/maagi-ui/src/features/properties/components/tabs/EngagementHeader.vue` | Engagement header |
| `frontend/maagi-ui/src/locales/enhanced/en/engagements.json` | English translations |
| `frontend/maagi-ui/src/locales/enhanced/fr/engagements.json` | French translations |

### Migrations

| File | Description |
|------|-------------|
| `internal/infrastructure/database/migrations/20260213000001_create_engagement_tables.sql` | Schema + table |
| `internal/infrastructure/database/migrations/20260213000002_engagement_schema_permissions.sql` | Role permissions |
| `internal/infrastructure/database/migrations/20260220000001_add_engagement_fks.sql` | FK columns + backfill |
| `internal/infrastructure/database/migrations/20260220000002_fix_engagement_rls_policy.sql` | RLS policy fix |
| `internal/infrastructure/database/migrations/20260221000001_create_sales_schema.sql` | Sales schema + 4 tables + indexes + RLS |
| `internal/infrastructure/database/migrations/20260221000002_sales_schema_permissions.sql` | Sales schema maagi_app grants |
| `internal/infrastructure/database/migrations/20260222000001_migrate_property_listings_to_sales.sql` | Data migration from property to sales |

### Tests

| File | Tests | Description |
|------|-------|-------------|
| `internal/modules/engagement/domain/engagement_test.go` | 20 | Aggregate root tests |
| `internal/modules/engagement/domain/engagement_status_test.go` | 2 | Status validation + transitions |
| `internal/modules/engagement/domain/engagement_type_test.go` | 2 | Type validation |
| `internal/modules/engagement/application/services/engagement_service_test.go` | 21 | Service tests with mocks |

### Documentation

| File | Description |
|------|-------------|
| `docs/architecture/engagement-module-design.md` | This document |
| `docs/api/openapi.yaml` | OpenAPI 3.0 spec (v1.6.0) |
| `docs/implementation/agency/engagement/IMPLEMENTATION_PLAN.md` | Phased implementation plan |
| `docs/implementation/agency/engagement/PROGRESS_TRACKER.md` | Phase completion tracking |
| `docs/implementation/agency/engagement/PHASE_5_FRONTEND_CHANGES.md` | Frontend change proposals |
