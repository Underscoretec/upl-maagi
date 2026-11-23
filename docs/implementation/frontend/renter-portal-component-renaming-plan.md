# Phase 3: Component Renaming Plan - Tenant User → Renter

**Migration Phase**: 3 of 5  
**Status**: In Progress  
**Date Created**: September 12, 2025  
**Purpose**: Systematic renaming of tenant user components to renter terminology

## 🎯 Renaming Strategy

### Core Principle
**Rename tenant USER components to renter, preserve tenant ORGANIZATION references for multi-tenancy**

### Renaming Rules
- `TenantDashboardView` → `RenterDashboardView` (user interface)
- `TenantNavigation` → `RenterNavigation` ✅ (completed in Phase 2)
- `tenant.ts` (user types) → `renter.ts` 
- `tenantService.ts` (user service) → `renterService.ts`
- **PRESERVE**: `TenantSwitcher`, `TenantOnboarding`, `tenant-*` routes referring to organization context

## 📋 Files Requiring Renaming

### 🔄 Primary User Components (High Priority)
```
src/features/tenants/views/
├── TenantDashboardView.vue     → RenterDashboardView.vue
├── TenantDetailView.vue        → RenterDetailView.vue  
├── TenantEditView.vue          → RenterEditView.vue
└── TenantMaintenanceRequestView.vue → RenterMaintenanceRequestView.vue
```

### 🔄 User Services & Types
```
src/features/tenants/
├── types/tenant.ts             → types/renter.ts
├── services/tenantService.ts   → services/renterService.ts
├── services/tenantApiService.ts → services/renterApiService.ts
└── stores/tenant.ts            → stores/renter.ts
```

### 🔄 Router & Guards (User Context)
```
src/router/guards/
└── tenantGuard.ts              → renterGuard.ts (user authentication)
```

### ✅ Already Completed (Phase 2)
```
src/shared/components/navigation/
├── TenantNavigation.vue        → RenterNavigation.vue ✅
└── NewFinalSidebar.vue         → Updated imports ✅
```

### ⚠️ Files to PRESERVE (Organization Context)
```
src/features/tenants/components/
├── TenantSwitcher.vue          → KEEP (organization switching)

src/features/onboarding/
├── components/TenantOnboardingWorkflow.vue → KEEP (org onboarding)
└── views/TenantOnboardingView.vue → KEEP (org onboarding)

src/features/onboarding/components/__tests__/
└── TenantOnboardingWorkflow.test.ts → KEEP (org test)
```

## 🔧 Implementation Steps

### Step 1: TenantDashboardView → RenterDashboardView
1. Create new `RenterDashboardView.vue` based on `TenantDashboardView.vue`
2. Update internal references and component name
3. Update router imports in `src/router/index.ts`
4. Preserve existing functionality and Phase 1-2 enhancements
5. Write comprehensive unit tests

### Step 2: Additional Component Renames
1. `TenantDetailView.vue` → `RenterDetailView.vue`
2. `TenantEditView.vue` → `RenterEditView.vue` 
3. `TenantMaintenanceRequestView.vue` → `RenterMaintenanceRequestView.vue`

### Step 3: Services & Types Migration
1. Rename TypeScript files and update exports
2. Update all import statements across the codebase
3. Update Pinia store references

### Step 4: Router Updates
1. Update route definitions to use new component names
2. Update guard logic and naming
3. Preserve existing route paths for backward compatibility

### Step 5: Testing Implementation
1. Write unit tests for all new components
2. Write E2E tests for renter portal functionality
3. Update existing test files to reference new components
4. Ensure 100% test coverage for renamed components

## 📊 Impact Analysis

### Files Affected: 15+ files
### Import Updates Required: ~25-30 locations
### Route Updates Required: ~8 routes
### Test Files to Create/Update: ~10 files

### Risk Assessment:
- **Low Risk**: Component renaming with preserved functionality
- **Medium Risk**: Import statement updates across multiple files
- **High Risk**: Router configuration changes affecting navigation

### Mitigation Strategy:
1. Systematic step-by-step renaming
2. Comprehensive testing after each step
3. Preserve Phase 1-2 enhancements during migration
4. Feature flag protection for gradual rollout

## 🧪 Testing Requirements

### Unit Tests Required:
- `RenterDashboardView.test.ts` - Complete component testing
- `RenterDetailView.test.ts` - CRUD operations testing
- `RenterEditView.test.ts` - Form validation and submission
- `RenterMaintenanceRequestView.test.ts` - Request flow testing
- `renterService.test.ts` - API service testing
- `renter.test.ts` - Type definitions testing

### E2E Tests Required:
- `renter-portal-navigation.spec.ts` - Full navigation flow
- `renter-dashboard-functionality.spec.ts` - Dashboard interactions
- `renter-maintenance-workflow.spec.ts` - Maintenance request flow
- `renter-profile-management.spec.ts` - Profile editing workflow

### Integration Tests:
- Router integration with new components
- Service integration with renamed API calls
- Store integration with new state management

## ✅ Success Criteria

1. **Functionality Preservation**: All existing functionality works identically
2. **Phase 1-2 Enhancements**: SmartRoleWrapper and RenterNavigation integration preserved
3. **Test Coverage**: ≥95% coverage for all new components
4. **E2E Validation**: Complete user journey testing passes
5. **Performance**: No degradation in load times or responsiveness
6. **TypeScript Compliance**: Zero TypeScript errors
7. **Hot Reload**: Development server continues working seamlessly

## 📝 Implementation Checklist

### Pre-Implementation
- [ ] Verify current frontend and backend servers are running
- [ ] Confirm Phase 1-2 functionality is working
- [ ] Create backup of current working state
- [ ] Set up test environment for validation

### Implementation Order
1. [ ] Create `RenterDashboardView.vue` with full functionality
2. [ ] Update router configuration for new component
3. [ ] Write and run unit tests for `RenterDashboardView`
4. [ ] Create additional renter view components
5. [ ] Migrate services and types
6. [ ] Update all import statements
7. [ ] Write comprehensive E2E tests
8. [ ] Run full test suite and fix any issues
9. [ ] Validate hot reload and development workflow

### Post-Implementation
- [ ] Document all changes and new file locations
- [ ] Update migration progress to 60% complete
- [ ] Prepare for Phase 4: Enhanced Role Integration
- [ ] Clean up any temporary files or unused imports

---

**Next Phase Preview**: Phase 4 will focus on enhanced role integration and unified system activation when TypeScript compatibility issues are resolved.