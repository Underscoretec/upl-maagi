# Entity Resolvers for Document Import & Renter Code

## Context

The document import system (ZIP archive with manifest.csv) currently only supports **UUID-based** entity resolution for property, lease, and tax entities, while **owner** supports email + owner code + UUID and **renter** supports email + UUID. Users need to reference entities by human-readable identifiers (property code, lease number, renter code, declaration number, notice number) in the manifest, not just UUIDs.

This change adds **4 new resolvers** (property, lease, tax_declaration, tax_notice), introduces a new **renter code** feature (similar to owner code), and updates the existing renter resolver to support code lookup.

## Part 1: Property Resolver (by property code)

Property already has `PropertyCode` field and `FindByPropertyCode` repo method. Only needs a resolver + wiring.

### New file: `internal/modules/import/application/services/resolvers/property_resolver.go`

Follow the `OwnerResolver` pattern:
```go
type PropertyResolver struct {
    findByCode func(ctx, tenantID, code) (*domain.ID, error)
}
```
- Resolution order: UUID -> property code
- `EntityType()` returns `"property"`

### Wire in `cmd/api/bootstrap/modules/import.go`

Register after entity resolver registry creation, using:
```go
entityResolverRegistry.Register(importResolvers.NewPropertyResolver(
    func(ctx context.Context, tenantID domain.ID, code string) (*domain.ID, error) {
        resp, err := propertyService.FindPropertyByCode(ctx, code)
        if err != nil || resp == nil { return nil, ... }
        return &resp.Property.ID, nil
    },
))
```

Uses existing `PropertyService.FindPropertyByCode()`.

---

## Part 2: Lease Resolver (by lease number)

Lease has `LeaseNumber` field (unique index, format `LSE-YYYYMMDD-XXXXXXXX`) but needed `FindByLeaseNumber` in the repository.

### Changes:
- Added `FindByLeaseNumber` to `LeaseRepository` interface
- Implemented in `LeaseRepositoryImpl` with case-insensitive matching
- Added `GetLeaseByNumber` to `LeaseService`
- Created `lease_resolver.go` with UUID -> lease number resolution

---

## Part 3: Renter Code (new feature)

Added a `renter_code` field to the `Renter` entity, following the **owner code pattern**.

### Changes:
- **DB Migration**: `20260217000001_add_renter_code.sql` - adds `renter_code` and `renter_code_version` columns
- **Domain**: Added `RenterCode` and `RenterCodeVersion` fields to `Renter` struct
- **Repository**: Added `GetByRenterCode` and `RenterCodeExists` methods
- **RenterCodeService**: New service following `OwnerCodeService` pattern (prefix: `R-`, format: `R-XXXXX`)
- **RenterProfileService**: Auto-generates renter code on creation, added `GetRenterByCode`
- **RenterResolver**: Updated to support UUID -> email -> renter code resolution

---

## Part 4: Tax Resolvers

### Tax Account Resolver
- Resolves by UUID -> tax_identifier (NCC)
- Added `FindByTaxIdentifier` to `ConsolidatedTaxRepository`
- Added `FindTaxAccountByIdentifier` wrapper to `ConsolidatedTaxService`

### Tax Declaration Resolver
- Resolves by UUID -> declaration_number -> filing_reference
- Added `FindByDeclarationNumber` to `TaxDeclarationRepository` interface and implementation
- Added `FindTaxDeclarationByNumber` to `ConsolidatedTaxService`

### Tax Notice Resolver
- Resolves by UUID -> notice_number
- Uses existing `FindByNoticeNumber` on `GormTaxNoticeRepository`
- Added `noticeRepo` field to `ConsolidatedTaxService`
- Added `FindTaxNoticeByNumber` wrapper

---

## Files Summary

| Action | File |
|--------|------|
| **Create** | `internal/infrastructure/database/migrations/20260217000001_add_renter_code.sql` |
| **Create** | `internal/modules/rental/application/services/renter_code_service.go` |
| **Create** | `internal/modules/import/application/services/resolvers/property_resolver.go` |
| **Create** | `internal/modules/import/application/services/resolvers/lease_resolver.go` |
| **Create** | `internal/modules/import/application/services/resolvers/tax_account_resolver.go` |
| **Create** | `internal/modules/import/application/services/resolvers/tax_declaration_resolver.go` |
| **Create** | `internal/modules/import/application/services/resolvers/tax_notice_resolver.go` |
| **Modify** | `internal/modules/rental/domain/renter.go` (add renter_code fields) |
| **Modify** | `internal/modules/rental/domain/repositories.go` (add repo methods) |
| **Modify** | `internal/modules/rental/infrastructure/repositories/renter_repository.go` (implement) |
| **Modify** | `internal/modules/rental/infrastructure/repositories/lease_repository.go` (add FindByLeaseNumber) |
| **Modify** | `internal/modules/rental/application/services/renter_service.go` (add code service, GetRenterByCode) |
| **Modify** | `internal/modules/rental/application/services/lease_service.go` (add GetLeaseByNumber) |
| **Modify** | `internal/modules/tax/application/interfaces/repositories.go` (add FindByDeclarationNumber) |
| **Modify** | `internal/modules/tax/infrastructure/repositories/tax_declaration_repository.go` (implement) |
| **Modify** | `internal/modules/tax/infrastructure/repositories/consolidated_tax_repository.go` (add FindByTaxIdentifier) |
| **Modify** | `internal/modules/tax/application/services/consolidated_tax_service.go` (add noticeRepo + lookup methods) |
| **Modify** | `internal/modules/import/application/services/resolvers/renter_resolver.go` (add findByCode) |
| **Modify** | `cmd/api/bootstrap/modules/import.go` (wire all resolvers) |
| **Modify** | `cmd/api/bootstrap/modules/rental.go` (wire renter code service) |
| **Modify** | `frontend/maagi-ui/src/services/entityFileApi.ts` (add tax_account to DocumentEntityType) |
| **Modify** | `internal/modules/rental/application/services/test_mocks.go` (update mocks) |
| **Modify** | `internal/modules/tax/application/services/tax_account_service_test.go` (add FindByDeclarationNumber mock) |
