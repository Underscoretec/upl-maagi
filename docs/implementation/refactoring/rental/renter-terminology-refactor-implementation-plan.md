# Renter Terminology & Architecture Refactor - Implementation Plan

**Proposal Reference**: [tenant-to-renter-terminology-proposal.md](../../../proposals/refactor/rental/tenant-to-renter-terminology-proposal.md)
**Progress Tracker**: [renter-terminology-refactor-progress.md](./renter-terminology-refactor-progress.md)

---

## Overview

This implementation plan addresses:
1. **Terminology cleanup**: Replace "tenant" (person) terminology with "renter"
2. **Architecture fix**: Change Lease/Invoice to reference `Renter.ID` instead of `User.ID`
3. **Entity simplification**: Rename `RenterProfile` to `Renter`

---

## Implementation Phases

### Phase 1: Database Migrations & Domain Entity Rename

**Objective**: Rename table/columns and fix FK relationships

#### 1.1 Create Migration: Rename renter_profiles to renters
- [ ] Create `20251217000001_rename_renter_profiles_to_renters.sql`
- [ ] Rename table `rental.renter_profiles` → `rental.renters`
- [ ] Drop duplicate `tenant_user_id` column
- [ ] Rename `tenant_references` → `references`
- [ ] Update indexes
- [ ] Add unique constraint on `(user_id, tenant_id)`

#### 1.2 Create Migration: Lease references Renter.ID
- [ ] Create `20251217000002_lease_reference_renter_id.sql`
- [ ] Add `renter_id` column
- [ ] Populate from `tenant_id_ref` → lookup renter by user_id
- [ ] Add FK constraint
- [ ] Drop old `tenant_id_ref` column

#### 1.3 Create Migration: Invoice references Renter.ID
- [ ] Create `20251217000003_invoice_reference_renter_id.sql`
- [ ] Add `renter_id` column
- [ ] Populate from lease or user_id lookup
- [ ] Add FK constraint
- [ ] Drop old `tenant_user_id` column

#### 1.4 Create Migration: Rename JSONB field
- [ ] Create `20251217000004_rename_tenant_responsibilities.sql`
- [ ] Rename `tenant_responsibilities` → `renter_responsibilities` in lease_terms

#### 1.5 Update Domain Entities
- [ ] Rename `renter_profile.go` → `renter.go`
- [ ] Rename struct `RenterProfile` → `Renter`
- [ ] Update `TableName()` to `rental.renters`
- [ ] Remove duplicate `TenantUserID` field
- [ ] Update GORM tags for renamed columns

#### 1.6 Update Lease Entity
- [ ] Rename `TenantUserID` → `RenterID`
- [ ] Update GORM column tag to `renter_id`
- [ ] Add `Renter` relationship field
- [ ] Update `NewLease()` function signature

#### 1.7 Update Invoice Entity
- [ ] Rename `TenantUserID` → `RenterID`
- [ ] Update GORM column tag to `renter_id`
- [ ] Add `Renter` relationship field

#### 1.8 Run Tests
- [ ] Run `go build ./...`
- [ ] Run `go test ./internal/modules/rental/...`
- [ ] Fix any compilation errors

**Deliverables**:
- 4 migration files
- Updated domain entities
- All tests passing

---

### Phase 2: Repository & Service Layer Updates

**Objective**: Update data access and business logic layers

#### 2.1 Rename Repository Files
- [ ] Rename `renter_profile_repository.go` → `renter_repository.go`
- [ ] Rename interface `RenterProfileRepository` → `RenterRepository`
- [ ] Rename implementation `RenterProfileRepositoryImpl` → `RenterRepositoryImpl`

#### 2.2 Update Repository Methods
- [ ] Rename `GetByTenantUserID` → `GetByUserID`
- [ ] Update column references from `tenant_user_id` to `user_id`
- [ ] Update column references from `tenant_id_ref` to `renter_id`
- [ ] Add `GetByIDWithRenter()` preload method to lease repository

#### 2.3 Rename Service Files
- [ ] Rename `renter_profile_service.go` → `renter_service.go`
- [ ] Rename `RenterProfileService` → `RenterService`

#### 2.4 Update Service Types
- [ ] Rename `CreateRenterProfileRequest` → `CreateRenterRequest`
- [ ] Rename `RenterProfileResponse` → `RenterResponse`
- [ ] Rename `RenterProfilesResponse` → `RentersResponse`
- [ ] Update JSON tags: `tenant_profile` → `renter`, `tenant_profiles` → `renters`

#### 2.5 Update Lease Service
- [ ] Change `TenantUserID` → `RenterID` in request types
- [ ] Update validation to check renter exists (not user)
- [ ] Update `NewLease()` calls

#### 2.6 Update Events
- [ ] Rename `TenantUserID` → `RenterID` in all event structs
- [ ] Update event publisher

#### 2.7 Update Search Criteria
- [ ] Rename `TenantUserID` → `RenterID` in all search criteria structs

#### 2.8 Run Tests
- [ ] Run `go build ./...`
- [ ] Run `go test ./internal/modules/rental/...`
- [ ] Fix any failing tests

**Deliverables**:
- Renamed repository and service files
- Updated types and methods
- All tests passing

---

### Phase 3: Handler & Routes Updates

**Objective**: Update API layer

#### 3.1 Rename Handler Files
- [ ] Rename `renter_profile_handler.go` → `renter_handler.go`
- [ ] Rename `RenterProfileHandler` → `RenterHandler`

#### 3.2 Update Handler Methods
- [ ] Rename all `*RenterProfile*` methods to `*Renter*`
- [ ] Update request/response type references

#### 3.3 Update Routes
- [ ] Change `/renter-profiles` → `/renters`
- [ ] Update handler references
- [ ] Keep `/renter-profiles` as deprecated alias (backward compatibility)

#### 3.4 Update Lease Handler
- [ ] Update request binding for `renter_id`
- [ ] Update response serialization

#### 3.5 Run Tests
- [ ] Run `go build ./...`
- [ ] Run `go test ./internal/modules/rental/...`
- [ ] Test API endpoints manually or via integration tests

**Deliverables**:
- Renamed handler files
- Updated routes with backward compatibility
- All tests passing

---

### Phase 4: Cross-Module Updates

**Objective**: Update Invoice, Maintenance, Import, Messaging modules

#### 4.1 Invoice Module
- [ ] Update `invoice.go`: `TenantUserID` → `RenterID`
- [ ] Update `repositories.go`: search criteria
- [ ] Update `events.go`: event structs
- [ ] Update `invoice_service.go`: field references
- [ ] Update `types.go`: request/response types

#### 4.2 Maintenance Module
- [ ] Update `rental_integration_service.go`
  - Rename `TenantUserID` → `RenterID`
  - Rename `TenantProfile` → `RenterInfo`
  - Rename `GetTenantProfile` → `GetRenterInfo`
  - Rename `TenantResponsibilities` → `RenterResponsibilities`
- [ ] Update `rental_service_adapter.go`

#### 4.3 Import Module
- [ ] Update `lease_import_processor.go`
  - Change column `tenant_user_id` → `renter_id`
  - Update processor logic

#### 4.4 Messaging Module
- [ ] Update `email_notification_adapter.go`
  - Update `TenantUserID` references

#### 4.5 Run Tests
- [ ] Run `go build ./...`
- [ ] Run `go test ./internal/modules/invoice/...`
- [ ] Run `go test ./internal/modules/maintenance/...`
- [ ] Run `go test ./internal/modules/import/...`

**Deliverables**:
- All cross-module files updated
- All tests passing

---

### Phase 5: Test File Updates

**Objective**: Update all test files

#### 5.1 Rename Test Files
- [ ] Rename `renter_profile_test.go` → `renter_test.go`
- [ ] Rename `renter_profile_service_test.go` → `renter_service_test.go`
- [ ] Rename `renter_profile_repository_integration_test.go` → `renter_repository_integration_test.go`

#### 5.2 Update Test Content
- [ ] Update all `RenterProfile` references → `Renter`
- [ ] Update all `TenantUserID` references → `RenterID` (where applicable)
- [ ] Update test assertions for new field names

#### 5.3 Run Full Test Suite
- [ ] Run `go test ./...`
- [ ] Fix any failing tests

**Deliverables**:
- All test files renamed and updated
- Full test suite passing

---

### Phase 6: gRPC/Proto Updates

**Objective**: Update Protocol Buffer definitions

#### 6.1 Update Proto Files
- [ ] Update `proto/rental/v1/activation.proto`
  - Rename `tenant_user_id` → `renter_id`
  - Update message types

#### 6.2 Regenerate Code
- [ ] Run `make proto-gen`
- [ ] Verify generated code compiles

#### 6.3 Run Tests
- [ ] Run `go build ./...`
- [ ] Run gRPC-related tests

**Deliverables**:
- Updated proto files
- Regenerated Go code
- All tests passing

---

### Phase 7: Frontend Updates

**Objective**: Update Vue.js frontend

#### 7.1 Update API Services
- [ ] Update `renterApi.ts`
  - Change URL to `/renters`
  - Update response types
  - Update field names
- [ ] Update `leaseApi.ts`
  - Change `tenant_user_id` → `renter_id`
- [ ] Update `rentalPaymentApi.ts`

#### 7.2 Update Type Definitions
- [ ] Rename `RenterProfile` → `Renter`
- [ ] Update field names in interfaces

#### 7.3 Update Views
- [ ] Update `LeaseManagementPage.vue`
- [ ] Update `CreateLeasePage.vue`
- [ ] Update `RenterDetailPage.vue`
- [ ] Update `GenerateTerminationPage.vue`

#### 7.4 Update E2E Tests
- [ ] Update `renters-crud.spec.ts`

#### 7.5 Run Frontend Tests
- [ ] Run `npm run type-check`
- [ ] Run `npm run test:unit`
- [ ] Run `npm run build`

**Deliverables**:
- Updated frontend services and components
- Frontend builds successfully
- Frontend tests passing

---

### Phase 8: Documentation & Cleanup

**Objective**: Final cleanup and documentation

#### 8.1 Remove Deprecated Code
- [ ] Remove backward compatibility aliases (after transition period)
- [ ] Remove any TODO comments related to this refactor

#### 8.2 Update Documentation
- [ ] Update API documentation/Swagger
- [ ] Update README if needed
- [ ] Mark progress tracker as complete

#### 8.3 Final Verification
- [ ] Run full backend test suite
- [ ] Run full frontend test suite
- [ ] Manual smoke test of key flows

**Deliverables**:
- Clean codebase
- Updated documentation
- All tests passing

---

## Verification Checklist

After each phase:
- [ ] `go build ./...` passes
- [ ] `go test ./internal/modules/rental/...` passes
- [ ] No new linting errors

After all phases:
- [ ] `go test ./...` passes (full test suite)
- [ ] Frontend `npm run build` passes
- [ ] Frontend `npm run type-check` passes
- [ ] API endpoints respond correctly
- [ ] Database migrations run successfully

---

## Rollback Plan

If issues are encountered:

1. **Database**: Migrations have `-- +goose Down` sections
2. **Code**: Git revert to previous commit
3. **Frontend**: Git revert to previous commit

---

## Notes

- Run migrations on a staging environment first
- Ensure database backup before running migrations
- Coordinate frontend/backend deployment
- Monitor for errors after deployment
