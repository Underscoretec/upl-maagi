# Renter Portal UX Redesign — Implementation Plan

**Proposal**: B ("My Unit") + Proposal A urgency banner
**Branch**: `fix/agency-bugs`
**Design**: `docs/proposals/renter/ux-redesign-proposals.md`
**API Guidelines**: `CLAUDE-API-GUIDELINES.md`

---

## Scope

Enhance the renter portal with:
1. **Unit-enriched lease data** — add unit details (type, floor, bedrooms, bathrooms, area) to all lease responses
2. **Documents endpoint** — aggregated view of invoices, receipts, lease agreements scoped to the renter
3. **Document download endpoint** — pre-signed URLs for invoice/receipt/lease PDFs
4. **Unit-level maintenance filtering** — `unit_id` query param on `/me/maintenance`
5. **Urgency banner data** — include overdue/upcoming payment urgency info in dashboard response
6. **Database migration** — no schema changes needed (all fields already exist), but add migration for any missing indexes
7. **Unit tests** — full coverage for new service + repository methods
8. **OpenAPI spec** — update with new endpoints

---

## Phase 1: Backend — Unit Enrichment + Urgency Data

### 1.1 Enrich lease structs with unit details

**File**: `internal/modules/rental/infrastructure/repositories/renter_portal_repository.go`

Add to `RenterLeaseInfo` and `RenterLeaseDetail`:
```go
UnitType     *string  `json:"unit_type,omitempty"`
FloorNumber  *int     `json:"floor_number,omitempty"`
Bedrooms     *int     `json:"bedrooms,omitempty"`
Bathrooms    *int     `json:"bathrooms,omitempty"`
TotalArea    *float64 `json:"total_area,omitempty"`
```

Update SQL queries for dashboard leases and GetRenterLeases to include:
```sql
u.unit_type, u.floor_number, u.bedrooms, u.bathrooms, u.total_area
```

### 1.2 Add `days_until_expiry` to lease responses

Compute in SQL: `(l.end_date - CURRENT_DATE)::int AS days_until_expiry`

Add to both `RenterLeaseInfo` and `RenterLeaseDetail`:
```go
DaysUntilExpiry *int `json:"days_until_expiry,omitempty"`
```

### 1.3 Add urgency info to dashboard

**File**: `internal/modules/rental/infrastructure/repositories/renter_portal_repository.go`

Add to `RenterDashboardData`:
```go
UrgencyBanner *UrgencyBannerInfo `json:"urgency_banner,omitempty"`
```

New struct:
```go
type UrgencyBannerInfo struct {
    Type      string  `json:"type"`       // "overdue", "due_soon", "lease_expiring"
    Message   string  `json:"message"`
    Amount    float64 `json:"amount,omitempty"`
    Currency  string  `json:"currency,omitempty"`
    DueDate   string  `json:"due_date,omitempty"`
    DaysLeft  int     `json:"days_left"`
    LeaseID   string  `json:"lease_id,omitempty"`
    ActionURL string  `json:"action_url,omitempty"`
}
```

Populate from the next_payment query:
- If status = 'overdue' → type "overdue", days_left negative
- If due within 7 days → type "due_soon"
- If no payment urgency, check lease expiry within 30 days → type "lease_expiring"

### 1.4 Add `unit_id` filter to maintenance endpoint

**File**: `internal/modules/rental/infrastructure/repositories/renter_portal_repository.go`

Update `MaintenanceFilters`:
```go
type MaintenanceFilters struct {
    PropertyID *domain.ID
    UnitID     *domain.ID   // NEW
    Status     string
    Page       int
    Limit      int
}
```

Update `GetRenterMaintenance` WHERE clause to include `AND mr.unit_id = ?` when UnitID is set.

**File**: `internal/modules/rental/presentation/handlers/renter_portal_handler.go`

Parse `unit_id` query param in `GetMyMaintenance`.

---

## Phase 2: Backend — Documents Endpoint

### 2.1 Document result structs

**File**: `internal/modules/rental/infrastructure/repositories/renter_portal_repository.go`

```go
type RenterDocumentInfo struct {
    DocumentID   string   `json:"document_id"`
    DocumentType string   `json:"document_type"`  // invoice, receipt, lease_agreement, agency_document
    Title        string   `json:"title"`
    Amount       *float64 `json:"amount,omitempty"`
    Currency     *string  `json:"currency,omitempty"`
    Status       string   `json:"status"`
    DocumentDate string   `json:"document_date"`
    LeaseID      *string  `json:"lease_id,omitempty"`
    LeaseNumber  *string  `json:"lease_number,omitempty"`
    DownloadURL  *string  `json:"download_url,omitempty"`
}

type PaginatedRenterDocuments struct {
    Documents   []RenterDocumentInfo `json:"documents"`
    Page        int                  `json:"page"`
    Limit       int                  `json:"limit"`
    Total       int64                `json:"total"`
    TotalPages  int                  `json:"total_pages"`
    HasNext     bool                 `json:"has_next"`
    HasPrevious bool                 `json:"has_previous"`
}

type DocumentFilters struct {
    LeaseID      *domain.ID
    DocumentType string  // invoice, receipt, lease_agreement
    Page         int
    Limit        int
}
```

### 2.2 Document aggregation query

**File**: `internal/modules/rental/infrastructure/repositories/renter_portal_repository.go`

New method `GetRenterDocuments` — UNION query across:
1. `financial.invoices` WHERE `renter_id = ?` → type "invoice"
2. `rental.rent_payments` WHERE `receipt_url IS NOT NULL` → type "receipt"
3. `rental.leases` WHERE `contract_url IS NOT NULL` → type "lease_agreement"

All filtered by tenant_id + renter lease scope.

### 2.3 Handler + routes

**File**: `internal/modules/rental/presentation/handlers/renter_portal_handler.go`

New methods:
- `GetMyDocuments` — `GET /rental/renters/me/documents`
- `DownloadDocument` — `GET /rental/renters/me/documents/:id/download`

**File**: `internal/modules/rental/presentation/routes/renter_portal_routes.go`

Add:
```go
renterPortal.GET("/documents", portalHandler.GetMyDocuments)
renterPortal.GET("/documents/:id/download", portalHandler.DownloadDocument)
```

### 2.4 Service layer

**File**: `internal/modules/rental/application/services/renter_portal_service.go`

Add to `RenterPortalRepo` interface:
```go
GetRenterDocuments(ctx context.Context, renterID, tenantID domain.ID, filters repositories.DocumentFilters) (*repositories.PaginatedRenterDocuments, error)
GetDocumentDownloadURL(ctx context.Context, renterID, tenantID domain.ID, documentID string, documentType string) (string, error)
```

Add service methods `GetRenterDocuments` and `GetDocumentDownloadURL`.

### 2.5 DataAccessMiddleware update

**File**: `internal/shared/presentation/middleware/data_access.go`

Already covered — `/api/v1/rental/renters/me` prefix matches all sub-paths including `/me/documents`.

---

## Phase 3: Testing

### 3.1 Update existing service tests

**File**: `internal/modules/rental/application/services/renter_portal_service_test.go`

Add tests:
- `TestGetRenterDocuments_Success`
- `TestGetRenterDocuments_RepoError`
- `TestGetRenterDocuments_EmptyIDs`
- `TestGetDocumentDownloadURL_Success`
- `TestGetDocumentDownloadURL_NotFound`

Update mock to include new interface methods.

### 3.2 Build verification

- `go build ./internal/modules/rental/...`
- `go build ./cmd/api/...`
- `go test ./internal/modules/rental/application/services/... -count=1`

---

## Phase 4: OpenAPI Spec Update

**File**: `docs/api/openapi.yaml`

- Add `GET /rental/renters/me/documents` path
- Add `GET /rental/renters/me/documents/{id}/download` path
- Add `RenterDocumentInfo` schema
- Add `UrgencyBannerInfo` schema
- Update `RenterLeaseDetail` and `RenterDashboardLease` schemas with unit fields
- Update `RenterDashboardData` schema with `urgency_banner`
- Update `MaintenanceFilters` to document `unit_id` param

---

## Phase 5: Frontend Service Updates

**File**: `frontend/maagi-ui/src/services/renterService.ts`

Add:
```typescript
getMyDocuments(params?: { lease_id?: string; type?: string; page?: number; limit?: number })
downloadDocument(documentId: string, documentType: string)
```

Update response types to include unit fields and urgency banner.

---

## Implementation Order

1. Phase 1 (unit enrichment + urgency) — backend-only, no breaking changes
2. Phase 2 (documents endpoint) — new endpoint, no breaking changes
3. Phase 3 (tests) — parallel with Phase 1+2
4. Phase 4 (OpenAPI) — after Phase 1+2
5. Phase 5 (frontend service) — after Phase 1+2

Phases 1+2 can be parallelized. Phase 3 runs after to validate.

---

## Key Files

| File | Action |
|------|--------|
| `renter_portal_repository.go` | Enrich leases, add urgency, add documents query |
| `renter_portal_handler.go` | Add GetMyDocuments, DownloadDocument, unit_id filter |
| `renter_portal_routes.go` | Register `/me/documents` routes |
| `renter_portal_service.go` | Add document methods to interface + service |
| `renter_portal_service_test.go` | Add document tests, update mock |
| `data_access.go` | No change needed (prefix already covers) |
| `openapi.yaml` | Add document endpoints + updated schemas |
| `renterService.ts` | Add getMyDocuments, downloadDocument |
