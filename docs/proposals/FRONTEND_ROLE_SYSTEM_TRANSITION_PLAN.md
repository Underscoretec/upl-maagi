# MAAGI Frontend Role-Based System Transition Plan

**Document Version**: 1.0  
**Date**: 2025-09-10  
**Author**: Claude Code Assistant  
**Status**: Draft  

## 📊 Current State Analysis

### Current Issues Found:
1. **Mixed Role Detection Logic**: The frontend uses both `userType` field and `roles` array inconsistently
2. **Hard-coded Role Names**: Multiple variations of role names exist (`System Admin`, `System Administrator`, `system_admin`)
3. **Legacy UserType Dependencies**: The `userType` field is still referenced but should be deprecated in favor of roles
4. **Inconsistent Permission Handling**: No centralized permission checking system
5. **Incomplete i18n Coverage**: Role-related translations are not comprehensive

### Current Frontend Architecture:
- **Types**: Two separate user type definitions (`src/types/auth.ts` and `src/types/user.ts`)
- **Authentication**: Uses authApi service with token-based auth
- **Role Detection**: Implemented in sidebar component with mixed logic
- **Navigation**: Role-specific navigation components exist but use inconsistent role checking

## 🎯 Transition Plan

### Phase 1: Foundation Updates

#### 1.1 Update Type Definitions
**File: `src/types/auth.ts`**
```typescript
// Remove userType field, rely on roles
export interface User {
  id: string
  email: string
  firstName: string
  lastName: string
  phone?: string
  status: UserStatus
  tenantId: string
  lastLoginAt?: string
  emailVerifiedAt?: string
  preferredLanguage: string
  roles: Role[]
  primaryRole?: Role  // New: primary role for UI determination
  permissions: Record<string, string[]>
}

export interface Role {
  id: string
  name: string
  slug: string  // New: standardized role identifier
  description: string
  permissions: Permission[]
  category: string  // New: role category for grouping
  uiProfile: string  // New: UI behavior profile
}

export interface Permission {
  id: string
  name: string
  slug: string  // New: standardized permission identifier
  resource: string
  action: string
  scope: string
  description?: string
}
```

#### 1.2 Update i18n Translations
**Update both `src/locales/en.json` and `src/locales/fr.json`**

**English additions:**
```json
{
  "roles": {
    "system_admin": "System Administrator",
    "property_manager": "Property Manager", 
    "property_owner": "Property Owner",
    "real_estate_agent": "Real Estate Agent",
    "finance_manager": "Finance Manager",
    "agency_admin": "Agency Administrator",
    "tenant": "Tenant/Renter",
    "unknown": "Unknown Role"
  },
  "permissions": {
    "users": {
      "create": "Create Users",
      "read": "View Users",
      "update": "Edit Users", 
      "delete": "Delete Users"
    },
    "properties": {
      "create": "Create Properties",
      "read": "View Properties",
      "update": "Edit Properties",
      "delete": "Delete Properties"
    },
    "listings": {
      "create": "Create Listings",
      "read": "View Listings", 
      "update": "Edit Listings",
      "delete": "Delete Listings"
    },
    "financial": {
      "create": "Create Financial Records",
      "read": "View Financial Data",
      "update": "Edit Financial Records",
      "delete": "Delete Financial Records"
    },
    "maintenance": {
      "create": "Create Maintenance Requests",
      "read": "View Maintenance Records",
      "update": "Update Maintenance Status"
    },
    "documents": {
      "upload": "Upload Documents",
      "read": "View Documents",
      "delete": "Delete Documents"
    },
    "roles": {
      "create": "Create Roles",
      "read": "View Roles",
      "update": "Edit Roles", 
      "delete": "Delete Roles"
    },
    "system": {
      "admin": "System Administration",
      "reports": "Generate Reports"
    }
  },
  "navigation": {
    "accessDenied": "Access not configured for your role",
    "insufficientPermissions": "You don't have permission to access this feature"
  }
}
```

**French additions (abbreviated):**
```json
{
  "roles": {
    "system_admin": "Administrateur Système",
    "property_manager": "Gestionnaire Immobilier",
    "property_owner": "Propriétaire",
    "real_estate_agent": "Agent Immobilier", 
    "finance_manager": "Responsable Financier",
    "agency_admin": "Administrateur Agence",
    "tenant": "Locataire",
    "unknown": "Rôle Inconnu"
  }
  // ... continue with French translations
}
```

### Phase 2: Core Service Updates

#### 2.1 Create Role & Permission Service
**New file: `src/services/rolePermissionService.ts`**
```typescript
import { computed } from 'vue'
import { useAuthStore } from '@/stores/auth'
import type { Role, Permission } from '@/types/auth'

export const useRolePermissions = () => {
  const authStore = useAuthStore()

  // Role checking by slug (standardized)
  const hasRole = (roleSlug: string): boolean => {
    const userRoles = authStore.user?.roles || []
    return userRoles.some(role => role.slug === roleSlug)
  }

  // Permission checking by resource:action
  const hasPermission = (resource: string, action: string): boolean => {
    const permissions = authStore.user?.permissions || {}
    const resourcePermissions = permissions[resource] || []
    return resourcePermissions.includes(action)
  }

  // Get user's primary role
  const getPrimaryRole = (): Role | null => {
    const user = authStore.user
    if (!user) return null
    
    // Use primaryRole if set, otherwise use first role
    return user.primaryRole || user.roles[0] || null
  }

  // Role category helpers
  const isSystemAdmin = computed(() => hasRole('system_admin'))
  const isPropertyManager = computed(() => hasRole('property_manager'))
  const isPropertyOwner = computed(() => hasRole('property_owner'))
  const isRealEstateAgent = computed(() => hasRole('real_estate_agent'))
  const isFinanceManager = computed(() => hasRole('finance_manager'))
  const isAgencyAdmin = computed(() => hasRole('agency_admin'))
  const isTenant = computed(() => hasRole('tenant'))

  return {
    hasRole,
    hasPermission,
    getPrimaryRole,
    isSystemAdmin,
    isPropertyManager,
    isPropertyOwner,
    isRealEstateAgent,
    isFinanceManager,
    isAgencyAdmin,
    isTenant
  }
}
```

#### 2.2 Update Auth Store
**File: `src/stores/auth.ts`**
```typescript
// Update userRole getter to use primary role
const userRole = computed(() => {
  const primaryRole = user.value?.primaryRole || user.value?.roles?.[0]
  return primaryRole?.slug || null
})

// Update permission checking methods
function hasPermission(resource: string, action: string): boolean {
  const permissions = user.value?.permissions || {}
  const resourcePermissions = permissions[resource] || []
  return resourcePermissions.includes(action)
}

function hasRole(...roleSlugs: string[]): boolean {
  const userRoles = user.value?.roles || []
  return roleSlugs.some(slug => 
    userRoles.some(role => role.slug === slug)
  )
}
```

### Phase 3: UI Component Updates

#### 3.1 Update Sidebar Component
**File: `src/shared/components/NewFinalSidebar.vue`**
```vue
<script setup lang="ts">
import { useRolePermissions } from '@/services/rolePermissionService'

const { 
  isSystemAdmin,
  isPropertyManager, 
  isPropertyOwner,
  isRealEstateAgent,
  isFinanceManager,
  isAgencyAdmin,
  isTenant
} = useRolePermissions()

// Remove all the old role detection logic - now handled by the service
</script>
```

#### 3.2 Create Permission Guard Component
**New file: `src/shared/components/PermissionGuard.vue`**
```vue
<template>
  <div v-if="hasAccess">
    <slot />
  </div>
  <div v-else-if="showFallback" class="permission-denied">
    <slot name="fallback">
      <p>{{ $t('navigation.insufficientPermissions') }}</p>
    </slot>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRolePermissions } from '@/services/rolePermissionService'

interface Props {
  roles?: string[]
  permissions?: string[]
  requireAll?: boolean
  showFallback?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  requireAll: false,
  showFallback: true
})

const { hasRole, hasPermission } = useRolePermissions()

const hasAccess = computed(() => {
  let roleAccess = true
  let permissionAccess = true

  if (props.roles && props.roles.length > 0) {
    if (props.requireAll) {
      roleAccess = props.roles.every(role => hasRole(role))
    } else {
      roleAccess = props.roles.some(role => hasRole(role))
    }
  }

  if (props.permissions && props.permissions.length > 0) {
    if (props.requireAll) {
      permissionAccess = props.permissions.every(perm => {
        const [resource, action] = perm.split(':')
        return hasPermission(resource, action)
      })
    } else {
      permissionAccess = props.permissions.some(perm => {
        const [resource, action] = perm.split(':')
        return hasPermission(resource, action)
      })
    }
  }

  return roleAccess && permissionAccess
})
</script>
```

### Phase 4: API Integration Updates

#### 4.1 Update AuthApi Service
**File: `src/services/authApi.ts`**
```typescript
// Update login response processing to handle new role structure
private processLoginResponse(response: any): LoginResponse {
  const user = {
    ...response.user,
    permissions: this.extractPermissionsFromRoles(response.user.roles),
    primaryRole: this.determinePrimaryRole(response.user.roles)
  }
  
  return {
    ...response,
    user
  }
}

private determinePrimaryRole(roles: Role[]): Role | undefined {
  // Logic to determine primary role based on role hierarchy
  const roleHierarchy = [
    'system_admin',
    'agency_admin', 
    'property_manager',
    'finance_manager',
    'real_estate_agent',
    'property_owner',
    'tenant'
  ]
  
  for (const roleSlug of roleHierarchy) {
    const role = roles.find(r => r.slug === roleSlug)
    if (role) return role
  }
  
  return roles[0] // Fallback to first role
}
```

### Phase 5: Implementation Steps

#### Step 1: Backend API Alignment
1. ✅ **Verify API endpoints support new role structure**
2. ✅ **Ensure API returns role slugs and permissions correctly**
3. ✅ **Test API responses match new type definitions**

#### Step 2: Type System Migration  
1. **Update type definitions** (`auth.ts`, `user.ts`)
2. **Create role permission service**
3. **Fix TypeScript compilation errors**

#### Step 3: Store and Service Updates
1. **Update auth store** to use new role system
2. **Update authApi service** to process new response format
3. **Create permission checking utilities**

#### Step 4: UI Component Migration
1. **Update sidebar component** to use new role service
2. **Create PermissionGuard component**
3. **Update navigation components** to use standardized role checking
4. **Update all components** that reference userType

#### Step 5: Translation Updates
1. **Add role translations** to en.json and fr.json
2. **Add permission translations**
3. **Update navigation translations**
4. **Validate translation completeness**

#### Step 6: Testing and Validation
1. **Unit tests** for role permission service
2. **Integration tests** for auth flow
3. **E2E tests** for role-based navigation
4. **i18n validation** for both languages
5. **Accessibility testing** for new components

## 🔧 Implementation Priority

### High Priority (Immediate)
1. **Type definitions update** - Foundation for all other changes
2. **Role permission service** - Core functionality
3. **Auth store updates** - Critical for authentication flow

### Medium Priority (Week 1)
1. **Sidebar component migration** - Most visible user impact
2. **Permission guard component** - Enables secure UI
3. **Translation updates** - User experience

### Low Priority (Week 2)
1. **Navigation component updates** - Polish and consistency
2. **Testing and validation** - Quality assurance
3. **Documentation updates** - Maintenance

## 🚨 Migration Considerations

### Breaking Changes
- `userType` field will be deprecated
- Role checking logic will change from string comparison to slug-based
- Some existing routes may need permission updates

### Backward Compatibility
- Keep `userType` field during transition period
- Provide fallback logic in role detection
- Maintain existing navigation patterns during migration

### Risk Mitigation
- Implement feature flags for new role system
- Gradual rollout of new components
- Comprehensive testing before full deployment
- Rollback plan for each migration step

This plan ensures a smooth transition to the role-based system while maintaining functionality and user experience throughout the migration process.