# Flexible Address Model - Implementation Plan

## Overview

This document outlines the implementation plan for adding flexible address support to the property bulk import system, enabling cadastral data and alternative location formats commonly used in West Africa and other regions.

**Reference Document:** [PROPERTY_IMPORT_FLEXIBLE_ADDRESS.md](../../../proposals/refactor/bulk-import/PROPERTY_IMPORT_FLEXIBLE_ADDRESS.md)

**Progress Tracker:** [PROGRESS_TRACKER.md](./PROGRESS_TRACKER.md)

---

## Implementation Phases

### Phase 1: Database Schema Migration

**Objective:** Add new columns to support flexible address fields.

#### Tasks

| ID | Task | Description | Files |
|----|------|-------------|-------|
| 1.1 | Create Goose migration | Add new columns for flexible address | `internal/infrastructure/database/migrations/20251220000001_flexible_address_model.sql` |
| 1.2 | Update country constraint | Remove default, make NOT NULL | Same migration file |
| 1.3 | Add indexes | Create indexes for cadastral and municipality lookups | Same migration file |
| 1.4 | Test migration | Verify migration applies cleanly | Manual verification |

#### Acceptance Criteria
- [ ] Migration runs without errors
- [ ] All new columns exist in `property.properties` table
- [ ] `country` column has no default and is NOT NULL
- [ ] Indexes are created for `lot_number`, `section`, `parcel`, `municipality`, `country`
- [ ] Existing data is preserved (country values backfilled where NULL)

---

### Phase 2: Domain Model Update

**Objective:** Update Go domain models to include new address fields.

#### Tasks

| ID | Task | Description | Files |
|----|------|-------------|-------|
| 2.1 | Update Property entity | Add new fields to Property domain entity | `internal/modules/property/domain/property.go` |
| 2.2 | Create FlexibleAddress type | Add value object for flexible address | `internal/modules/property/domain/flexible_address.go` |
| 2.3 | Update Property repository | Ensure new fields are persisted/retrieved | `internal/modules/property/infrastructure/repositories/property_repository.go` |
| 2.4 | Add validation methods | Implement `IsValidLocation()` on FlexibleAddress | `internal/modules/property/domain/flexible_address.go` |
| 2.5 | Write unit tests | Test domain model and validation | `internal/modules/property/domain/property_test.go`, `internal/modules/property/domain/flexible_address_test.go` |

#### Acceptance Criteria
- [ ] Property entity includes all new address fields
- [ ] FlexibleAddress value object has `IsValid()` method implementing validation rules
- [ ] Repository correctly maps all new fields to/from database
- [ ] Unit tests pass for new fields and validation logic

---

### Phase 3: Import Processor Update

**Objective:** Update the property import processor to handle new fields and flexible validation.

#### Tasks

| ID | Task | Description | Files |
|----|------|-------------|-------|
| 3.1 | Update CSV field mapping | Add new fields to import processor | `internal/modules/import/infrastructure/processors/property_import_processor.go` |
| 3.2 | Implement flexible validation | Replace mandatory `address_street` with flexible location validation | Same file |
| 3.3 | Add metadata JSON parsing | Parse and validate `metadata` field as JSON | Same file |
| 3.4 | Update error messages | Provide clear error messages for validation failures | Same file |
| 3.5 | Maintain backward compatibility | Ensure old CSV format still works | Same file |
| 3.6 | Write unit tests | Test import processor with various CSV formats | `internal/modules/import/infrastructure/processors/property_import_processor_test.go` |

#### Acceptance Criteria
- [ ] New fields are recognized and mapped during import
- [ ] Flexible validation rules work (street OR cadastral OR GPS OR description+city)
- [ ] Old CSV format (with `address_street`) continues to work
- [ ] `metadata` field parses valid JSON and rejects invalid JSON
- [ ] `country` is required (import fails if missing)
- [ ] Clear error messages for validation failures
- [ ] Unit tests cover all validation scenarios

---

### Phase 4: API Layer Update

**Objective:** Expose new fields via REST API endpoints.

#### Tasks

| ID | Task | Description | Files |
|----|------|-------------|-------|
| 4.1 | Update Property DTOs | Add new fields to request/response DTOs | `internal/modules/property/interfaces/http/dto/` |
| 4.2 | Update Property handlers | Ensure handlers map new fields | `internal/modules/property/interfaces/http/handlers/` |
| 4.3 | Update OpenAPI/Swagger docs | Document new fields in API spec | `docs/api/` or annotations |
| 4.4 | Write API tests | Test API with new fields | `internal/modules/property/interfaces/http/handlers/*_test.go` |

#### Acceptance Criteria
- [ ] GET /properties returns new address fields
- [ ] POST/PUT /properties accepts new address fields
- [ ] API documentation updated
- [ ] API tests pass

---

### Phase 5: Frontend Update

**Objective:** Update Vue.js frontend to display and edit new address fields.

#### Tasks

| ID | Task | Description | Files |
|----|------|-------------|-------|
| 5.1 | Update Property types | Add new fields to TypeScript interfaces | `frontend/maagi-ui/src/types/property.ts` |
| 5.2 | Update PropertyForm | Add form fields for cadastral data | `frontend/maagi-ui/src/features/properties/components/PropertyForm.vue` |
| 5.3 | Update PropertyDetail | Display new address fields | `frontend/maagi-ui/src/features/properties/views/PropertyDetailView.vue` |
| 5.4 | Update import template | Add new columns to CSV template download | `frontend/maagi-ui/src/features/import/` |
| 5.5 | Add conditional field display | Show cadastral fields based on context | PropertyForm.vue |
| 5.6 | Update translations | Add i18n keys for new fields (EN/FR) | `frontend/maagi-ui/src/locales/` |
| 5.7 | Write E2E tests | Test property form with new fields | `frontend/maagi-ui/tests/e2e/` |

#### Acceptance Criteria
- [ ] Property form includes new address fields
- [ ] Property detail view shows all address information
- [ ] CSV template includes new columns
- [ ] Translations available in English and French
- [ ] E2E tests pass

---

### Phase 6: Integration Testing & Documentation

**Objective:** End-to-end testing and documentation updates.

#### Tasks

| ID | Task | Description | Files |
|----|------|-------------|-------|
| 6.1 | Integration test - full import | Test CSV import with all new fields | Manual + automated |
| 6.2 | Integration test - backward compat | Test old CSV format still works | Manual + automated |
| 6.3 | Integration test - validation | Test all validation scenarios | Manual + automated |
| 6.4 | Update user documentation | Document new import format | `docs/user-guide/` |
| 6.5 | Update CLAUDE.md if needed | Add any new patterns/conventions | `CLAUDE.md` |
| 6.6 | Final review | Code review and cleanup | All files |

#### Acceptance Criteria
- [ ] Full import workflow works with new fields
- [ ] Backward compatibility verified
- [ ] All validation rules working as documented
- [ ] User documentation updated
- [ ] Code review complete

---

## Testing Strategy

### Unit Tests
- Domain model validation
- Import processor field mapping
- Flexible validation logic

### Integration Tests
- Database migration verification
- Repository persistence/retrieval
- Full import workflow

### E2E Tests
- Property form with new fields
- CSV import via UI
- Property detail display

### Test Data
Sample CSV files for testing will be created:
1. `test_flexible_address_full.csv` - All new fields populated
2. `test_flexible_address_cadastral.csv` - Cadastral-only (no street)
3. `test_flexible_address_gps.csv` - GPS coordinates only
4. `test_flexible_address_legacy.csv` - Old format (backward compat)
5. `test_flexible_address_invalid.csv` - Invalid scenarios

---

## Rollback Plan

If issues arise:
1. Migration includes `-- +goose Down` section for rollback
2. New columns are nullable (except `country` which has backfill)
3. Import processor checks field existence before processing

---

## Timeline

| Phase | Estimated Duration |
|-------|-------------------|
| Phase 1: Database | 1 task block |
| Phase 2: Domain Model | 1 task block |
| Phase 3: Import Processor | 1-2 task blocks |
| Phase 4: API Layer | 1 task block |
| Phase 5: Frontend | 1-2 task blocks |
| Phase 6: Integration Testing | 1 task block |

---

*Document created: 2025-12-20*
*Status: Ready for Implementation*
