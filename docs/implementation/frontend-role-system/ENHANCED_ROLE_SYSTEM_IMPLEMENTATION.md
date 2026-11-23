# Enhanced Frontend Role System Implementation

This document provides comprehensive documentation for the enhanced unified role-based frontend system implemented in MAAGI, covering all components, composables, patterns, and integration guidelines.

## Table of Contents

1. [System Overview](#system-overview)
2. [Core Components](#core-components)
3. [Composables](#composables)
4. [Role-Aware Patterns](#role-aware-patterns)
5. [Translation System](#translation-system)
6. [Testing Strategy](#testing-strategy)
7. [Integration Guidelines](#integration-guidelines)
8. [Performance Considerations](#performance-considerations)
9. [Best Practices](#best-practices)
10. [Migration Guide](#migration-guide)

## System Overview

The enhanced frontend role system provides a comprehensive, performance-optimized solution for role-based UI adaptation across all 7 UI profiles:

- **ADMIN_DASHBOARD**: System administration with full platform control
- **AGENCY_DASHBOARD**: Agency management with client oversight
- **PROPERTY_DASHBOARD**: Property-specific operations and maintenance
- **FINANCIAL_DASHBOARD**: Financial operations and reporting
- **OWNER_PORTAL**: Property owner self-service interface
- **VENDOR_PORTAL**: Service provider work management
- **RENTER_PORTAL**: Tenant self-service portal

### Key Features

- **Universal Role Adaptation**: Components automatically adapt based on user role context
- **Performance Optimization**: Intelligent caching and memoization for high-frequency role checks
- **Comprehensive Testing**: Full test coverage for all components and composables
- **i18n Integration**: Role-specific translations with contextual content
- **Type Safety**: Complete TypeScript integration with proper type definitions

## Core Components

### SmartRoleWrapper

The `SmartRoleWrapper` is a universal component that provides zero-configuration role-based adaptation for any child component.

#### Features

- **Automatic Role Detection**: Adapts behavior based on current user role context
- **Permission Guards**: Built-in access control with fallback rendering
- **Adaptive Props**: Automatically modifies component props based on role
- **Role-Specific Actions**: Dynamic action buttons with permission checking
- **Layout Adaptation**: Multiple layout modes (card, panel, inline, modal)
- **Custom Adaptation**: Support for custom adaptation functions

#### Usage Example

```vue
<template>
  <SmartRoleWrapper
    :component="PropertyForm"
    :component-props="{ propertyId: '123' }"
    :requires-permissions="['properties:update']"
    :show-header="true"
    :title="{
      ADMIN_DASHBOARD: 'System Property Configuration',
      AGENCY_DASHBOARD: 'Client Property Management',
      OWNER_PORTAL: 'My Property Details'
    }"
    :actions="[
      {
        id: 'save',
        labelKey: 'actions.save',
        permission: 'properties:update',
        handler: handleSave
      }
    ]"
    layout-mode="card"
    density="comfortable"
  >
    <template #default="{ roleContext, adaptedProps }">
      <!-- Content automatically receives role context -->
    </template>
  </SmartRoleWrapper>
</template>
```

#### Props

- **component**: Component to wrap and adapt
- **componentProps**: Base props for the wrapped component
- **requiresPermissions**: Array of required permissions
- **requiresRoles**: Array of required roles
- **requiresUIProfiles**: Array of required UI profiles
- **adaptiveLayout**: Enable layout adaptation
- **adaptiveProps**: Enable prop adaptation
- **adaptiveClasses**: Enable CSS class adaptation
- **title/subtitle**: Role-specific titles (string or object)
- **actions**: Array of role-specific actions
- **customAdaptation**: Custom adaptation function

### AdaptiveNavigation

Enhanced navigation component with role-aware menus, badges, and contextual content.

#### Features

- **Role-Based Navigation**: Different navigation structures for each UI profile
- **Dynamic Badges**: Real-time badge updates for notifications and status
- **Quick Actions**: Role-specific quick action buttons
- **Contextual Titles**: Dynamic titles based on user context and data
- **Permission Filtering**: Automatic filtering of navigation items based on permissions
- **Responsive Design**: Mobile-optimized navigation patterns

#### Configuration Structure

```typescript
const navigationConfig = {
  [UIProfile.ADMIN_DASHBOARD]: {
    sections: [
      {
        id: 'system_management',
        titleKey: 'navigation.sections.systemAdmin',
        priority: 1,
        requiresPermission: 'system:admin',
        items: [
          {
            id: 'dashboard',
            route: 'admin-dashboard',
            labelKey: 'navigation.dashboard.ADMIN_DASHBOARD',
            icon: 'ViewfinderCircleIcon',
            permission: 'system:read',
            badge: () => getSystemAlertCount()
          }
        ]
      }
    ]
  }
  // ... other profiles
}
```

## Composables

### useOptimizedRoleSystem

Performance-optimized role checking with intelligent caching and memoization.

#### Features

- **Intelligent Caching**: Caches role and permission checks with configurable timeouts
- **Batch Operations**: Efficient batch permission checking
- **Context-Aware**: Supports contextual permission checking
- **Performance Monitoring**: Built-in cache statistics and debug modes
- **Automatic Cache Management**: Intelligent cache invalidation on role changes

#### API

```typescript
const {
  hasPermissionOptimized,
  hasRoleOptimized,
  shouldShowComponentOptimized,
  batchCheckPermissions,
  preloadPermissions,
  getCacheStats,
  clearExpiredCaches
} = useOptimizedRoleSystem({
  cacheTimeout: 30000,
  debugMode: false,
  preloadCommonPermissions: true
})

// Optimized permission check
const canEdit = hasPermissionOptimized('properties', 'update')

// Component visibility check
const shouldShow = shouldShowComponentOptimized('property-form', {
  permissions: ['properties:update'],
  uiProfiles: [UIProfile.ADMIN_DASHBOARD, UIProfile.AGENCY_DASHBOARD]
})

// Batch permission check
const permissions = batchCheckPermissions([
  'properties:read',
  'properties:update',
  'properties:delete'
])
```

### useRoleAwareForms

Advanced form composable with role-based field visibility and validation.

#### Features

- **Dynamic Field Visibility**: Fields show/hide based on user roles and permissions
- **Role-Specific Configuration**: Different field configurations per role
- **Contextual Validation**: Validation rules that adapt to user context
- **Field Groups**: Organize fields into role-aware groups
- **Form Modifications**: Role-based form structure changes

#### Configuration Example

```typescript
const formConfig: RoleAwareFormConfig = {
  formId: 'property-form',
  fields: [
    {
      name: 'title',
      type: 'text',
      labelKey: 'fields.title',
      required: true,
      roleConfig: {
        [UIProfile.ADMIN_DASHBOARD]: {
          readonly: false,
          placeholder: 'System property name'
        },
        [UIProfile.OWNER_PORTAL]: {
          readonly: true
        }
      }
    },
    {
      name: 'adminNotes',
      type: 'textarea',
      labelKey: 'fields.adminNotes',
      requiresPermission: 'properties:admin'
    }
  ],
  roleModifications: {
    [UIProfile.ADMIN_DASHBOARD]: {
      layout: 'two-column',
      additionalFields: [
        {
          name: 'systemId',
          type: 'text',
          labelKey: 'fields.systemId'
        }
      ]
    }
  }
}

const form = useRoleAwareForms(formConfig)
```

### useRoleAwareData

Optimized data fetching with role-specific queries and caching.

#### Features

- **Role-Specific Queries**: Different data queries for different roles
- **Permission-Based Access**: Automatic access control for data fetching
- **Intelligent Caching**: Role-aware cache keys and management
- **Auto-Refresh**: Configurable auto-refresh with role context
- **Error Handling**: Graceful error handling and recovery

#### Usage Example

```typescript
const { data, loading, error, refresh } = useRoleAwareData({
  baseQuery: () => api.getProperties(),
  roleQueries: {
    [UIProfile.ADMIN_DASHBOARD]: () => api.getAllSystemProperties(),
    [UIProfile.OWNER_PORTAL]: () => api.getMyProperties(),
    [UIProfile.RENTER_PORTAL]: () => api.getMyRentalInfo()
  },
  permissions: {
    read: 'properties:read'
  },
  cacheKey: 'properties-data',
  autoRefresh: true,
  refreshInterval: 300000 // 5 minutes
})
```

## Role-Aware Patterns

### Component Development Patterns

#### 1. Permission Guards

Always use permission guards for sensitive components:

```vue
<template>
  <PermissionGuard requires-permission="properties:update">
    <PropertyEditForm />
  </PermissionGuard>
</template>
```

#### 2. Role-Aware Rendering

Use role context for conditional rendering:

```vue
<template>
  <div>
    <AdminControls v-if="uiProfile === UIProfile.ADMIN_DASHBOARD" />
    <OwnerInfo v-else-if="uiProfile === UIProfile.OWNER_PORTAL" />
  </div>
</template>

<script setup>
const { uiProfile } = useUserContext()
</script>
```

#### 3. Adaptive Components

Create components that adapt to different roles:

```vue
<template>
  <div :class="adaptiveClasses">
    <h2>{{ adaptiveTitle }}</h2>
    <component 
      :is="adaptiveComponent" 
      v-bind="adaptiveProps"
    />
  </div>
</template>

<script setup>
const adaptiveClasses = computed(() => ({
  'admin-enhanced': uiProfile === UIProfile.ADMIN_DASHBOARD,
  'simplified-ui': uiProfile === UIProfile.OWNER_PORTAL
}))

const adaptiveTitle = computed(() => {
  const titles = {
    [UIProfile.ADMIN_DASHBOARD]: 'System Configuration',
    [UIProfile.OWNER_PORTAL]: 'Your Property'
  }
  return titles[uiProfile] || 'Property Details'
})
</script>
```

### Form Development Patterns

#### 1. Role-Based Field Configuration

```typescript
const fieldConfig: RoleAwareFieldConfig = {
  name: 'propertyType',
  type: 'select',
  labelKey: 'fields.propertyType',
  options: [
    { value: 'residential', labelKey: 'options.residential' },
    { 
      value: 'commercial', 
      labelKey: 'options.commercial',
      requiresPermission: 'properties:commercial'
    }
  ],
  roleConfig: {
    [UIProfile.ADMIN_DASHBOARD]: {
      required: false,
      helpKey: 'help.propertyType.admin'
    },
    [UIProfile.AGENCY_DASHBOARD]: {
      required: true,
      helpKey: 'help.propertyType.agency'
    }
  }
}
```

#### 2. Dynamic Validation Rules

```typescript
const validation = {
  custom: (value: string, context: FormRoleContext) => {
    if (context.uiProfile === UIProfile.ADMIN_DASHBOARD && !value) {
      return 'This field is required for system administrators'
    }
    return null
  }
}
```

### Data Fetching Patterns

#### 1. Role-Specific API Endpoints

```typescript
const dataConfig: RoleAwareQueryConfig = {
  baseQuery: () => api.getBasicData(),
  roleQueries: {
    [UIProfile.ADMIN_DASHBOARD]: () => api.getAdminData(),
    [UIProfile.FINANCIAL_DASHBOARD]: () => api.getFinancialData(),
    [RoleCategory.EXTERNAL]: () => api.getExternalData()
  }
}
```

#### 2. Permission-Based Data Filtering

```typescript
const filteredData = computed(() => {
  if (!data.value) return null
  
  return data.value.filter(item => {
    if (item.sensitive && !hasPermissionOptimized('data', 'sensitive')) {
      return false
    }
    return true
  })
})
```

## Translation System

The enhanced translation system provides role-specific content and contextual translations.

### Structure

```
src/locales/enhanced/
├── en/
│   ├── navigation.json      # Role-specific navigation labels
│   ├── actions.json         # Role-aware action buttons
│   ├── dashboard.json       # Dashboard-specific content
│   ├── errors.json          # Contextual error messages
│   └── common.json          # Shared content
└── fr/
    ├── navigation.json      # French translations
    ├── actions.json
    ├── dashboard.json
    ├── errors.json
    └── common.json
```

### Role-Specific Content

#### Navigation Translations

```json
{
  "dashboard": {
    "ADMIN_DASHBOARD": "System Administration",
    "AGENCY_DASHBOARD": "Agency Management",
    "OWNER_PORTAL": "Property Overview",
    "default": "Dashboard"
  },
  "quickActions": {
    "ADMIN_DASHBOARD": {
      "createUser": "Add User",
      "viewSystemHealth": "System Health"
    },
    "OWNER_PORTAL": {
      "viewStatement": "View Statement",
      "scheduleVisit": "Schedule Visit"
    }
  }
}
```

#### Contextual Titles

```json
{
  "contextualTitles": {
    "ADMIN_DASHBOARD": {
      "welcome": "System Administration Console",
      "workingOn": "Managing {organizationCount} Organizations"
    },
    "OWNER_PORTAL": {
      "welcome": "Welcome, {ownerName}",
      "workingOn": "Monitoring {propertyCount} Properties"
    }
  }
}
```

### Usage in Components

```typescript
// Role-aware translation composable
const { tr } = useRoleAwareI18n()

// Get role-specific translation
const title = tr('navigation.dashboard') // Returns role-specific dashboard title

// Get translation with parameters
const welcome = tr('contextualTitles.welcome', { ownerName: 'John Doe' })

// Get contextual action label
const actionLabel = tr('actions.create') // Returns role-appropriate create action label
```

## Testing Strategy

### Test Coverage

The enhanced role system includes comprehensive test coverage:

1. **Component Tests**: Full component testing with role simulation
2. **Composable Tests**: Unit tests for all composables with caching validation
3. **Integration Tests**: End-to-end role behavior testing
4. **Performance Tests**: Cache performance and optimization validation

### Component Testing Example

```typescript
describe('SmartRoleWrapper', () => {
  beforeEach(() => {
    // Setup role context
    mockUserContext.uiProfile.value = UIProfile.ADMIN_DASHBOARD
    mockRolePermissions.hasPermission.mockReturnValue(true)
  })

  it('adapts props based on UI profile', () => {
    const wrapper = mount(SmartRoleWrapper, {
      props: {
        component: 'div',
        adaptiveProps: true,
        componentProps: { 'data-test': 'base' }
      }
    })

    // Should apply admin-specific adaptations
    const component = wrapper.find('[data-test="base"]')
    expect(component.exists()).toBe(true)
  })

  it('filters actions based on permissions', () => {
    mockOptimizedRole.hasPermissionOptimized
      .mockReturnValueOnce(true)  // First action allowed
      .mockReturnValueOnce(false) // Second action denied

    const wrapper = mount(SmartRoleWrapper, {
      props: {
        showHeader: true,
        actions: [
          { id: 'view', labelKey: 'actions.view', permission: 'properties:read', handler: vi.fn() },
          { id: 'delete', labelKey: 'actions.delete', permission: 'properties:delete', handler: vi.fn() }
        ]
      }
    })

    const buttons = wrapper.findAll('button')
    expect(buttons).toHaveLength(1)
    expect(buttons[0].text()).toBe('actions.view')
  })
})
```

### Composable Testing Example

```typescript
describe('useOptimizedRoleSystem', () => {
  it('caches permission check results', () => {
    mockRolePermissions.hasPermission.mockReturnValue(true)
    
    const optimizedRole = useOptimizedRoleSystem()
    
    // First call
    const result1 = optimizedRole.hasPermissionOptimized('properties', 'read')
    expect(result1).toBe(true)
    expect(mockRolePermissions.hasPermission).toHaveBeenCalledTimes(1)
    
    // Second call should use cache
    const result2 = optimizedRole.hasPermissionOptimized('properties', 'read')
    expect(result2).toBe(true)
    expect(mockRolePermissions.hasPermission).toHaveBeenCalledTimes(1)
  })

  it('handles high-frequency permission checks efficiently', () => {
    mockRolePermissions.hasPermission.mockReturnValue(true)
    
    const optimizedRole = useOptimizedRoleSystem()
    const permissions = ['properties:read', 'users:read', 'financial:read']
    
    // Simulate 1000 rapid checks
    const start = performance.now()
    for (let i = 0; i < 1000; i++) {
      permissions.forEach(permission => {
        const [resource, action] = permission.split(':')
        optimizedRole.hasPermissionOptimized(resource, action)
      })
    }
    const end = performance.now()
    
    expect(end - start).toBeLessThan(100) // Should complete quickly due to caching
    expect(mockRolePermissions.hasPermission).toHaveBeenCalledTimes(3) // Only first calls
  })
})
```

## Integration Guidelines

### Backend Integration

#### Role Data Structure

Ensure the backend provides role data in the expected format:

```typescript
interface UnifiedRole {
  id: string
  name: string
  slug: string
  category: RoleCategory
  uiProfile: UIProfile
  organizationLevel: number
  permissions: Permission[]
  parentRole?: UnifiedRole
  childRoles?: UnifiedRole[]
  isSystemRole: boolean
  metadata: RoleMetadata
}
```

#### API Endpoints

Implement role-aware API endpoints:

```typescript
// Different endpoints for different roles
GET /api/v1/admin/properties      // Admin view
GET /api/v1/agency/properties     // Agency view
GET /api/v1/owner/properties      // Owner view
GET /api/v1/renter/property       // Renter view

// Or use role-aware filtering
GET /api/v1/properties?role=admin
GET /api/v1/properties?role=owner&userId=123
```

### Component Integration

#### Migrating Existing Components

1. **Wrap with SmartRoleWrapper**:
```vue
<!-- Before -->
<PropertyForm :property="property" @save="handleSave" />

<!-- After -->
<SmartRoleWrapper
  :component="PropertyForm"
  :component-props="{ property }"
  :requires-permissions="['properties:update']"
  @save="handleSave"
/>
```

2. **Use Role-Aware Composables**:
```typescript
// Before
const { data } = useApi('/api/properties')

// After
const { data } = useRoleAwareData({
  baseQuery: () => api.getProperties(),
  roleQueries: {
    [UIProfile.OWNER_PORTAL]: () => api.getMyProperties()
  },
  permissions: { read: 'properties:read' }
})
```

3. **Update Forms**:
```typescript
// Before
const { form } = useForm(fields)

// After
const form = useRoleAwareForms({
  formId: 'property-form',
  fields: adaptedFields,
  roleModifications: {
    [UIProfile.ADMIN_DASHBOARD]: {
      additionalFields: adminFields
    }
  }
})
```

## Performance Considerations

### Caching Strategy

1. **Permission Caching**: 30-second cache for permission checks
2. **Role Caching**: Component-level role context caching
3. **Translation Caching**: Role-specific translation caching
4. **Data Caching**: Role-aware API response caching

### Optimization Techniques

1. **Intelligent Updates**: Only re-render when role context changes
2. **Batch Operations**: Batch permission checks for efficiency
3. **Preloading**: Preload common permissions on app initialization
4. **Memoization**: Memoize expensive computations

### Performance Monitoring

```typescript
// Get cache statistics
const stats = optimizedRole.getCacheStats()
console.log('Permission cache size:', stats.permissionCacheSize)
console.log('Role cache size:', stats.roleCacheSize)
console.log('Component cache size:', stats.componentCacheSize)

// Enable debug mode for performance monitoring
const optimizedRole = useOptimizedRoleSystem({ debugMode: true })
```

## Best Practices

### Component Development

1. **Always Use Permission Guards**: Protect sensitive components
2. **Leverage SmartRoleWrapper**: Use for universal role adaptation
3. **Design Mobile-First**: Consider role behavior on different devices
4. **Test All Roles**: Ensure components work across all UI profiles
5. **Use Semantic Classes**: Apply role-specific CSS classes

### Form Development

1. **Plan Field Visibility**: Consider which fields each role should see
2. **Use Dynamic Validation**: Validate based on user context
3. **Group Related Fields**: Use field groups for better organization
4. **Provide Role-Specific Help**: Context-appropriate help text
5. **Test Form Behavior**: Verify forms work for all applicable roles

### Data Management

1. **Use Role-Specific Queries**: Optimize data fetching per role
2. **Implement Permission Checking**: Verify data access rights
3. **Cache Intelligently**: Use role-aware cache keys
4. **Handle Errors Gracefully**: Provide role-appropriate error messages
5. **Monitor Performance**: Track cache hit rates and optimization

### Translation Management

1. **Maintain Consistency**: Keep translations consistent across roles
2. **Use Contextual Content**: Provide role-appropriate terminology
3. **Test All Languages**: Verify translations for all supported languages
4. **Plan for Growth**: Structure translations for easy expansion
5. **Use Parameterization**: Support dynamic content in translations

## Migration Guide

### From Legacy Role System

1. **Update Type Definitions**:
```typescript
// Before
interface User {
  userType: string
  roles: string[]
}

// After
interface EnhancedUser {
  primaryRole: UnifiedRole
  allRoles: UnifiedRole[]
  effectivePermissions: Record<string, string[]>
}
```

2. **Update Component Usage**:
```vue
<!-- Before -->
<div v-if="userType === 'admin'">
  <AdminPanel />
</div>

<!-- After -->
<SmartRoleWrapper
  :component="AdminPanel"
  :requires-ui-profiles="[UIProfile.ADMIN_DASHBOARD]"
/>
```

3. **Update Permission Checks**:
```typescript
// Before
if (user.roles.includes('admin')) {
  // Show admin content
}

// After
if (hasRoleOptimized('admin')) {
  // Show admin content
}
```

4. **Update Data Fetching**:
```typescript
// Before
const endpoint = userType === 'admin' ? '/api/admin/data' : '/api/user/data'
const { data } = useApi(endpoint)

// After
const { data } = useRoleAwareData({
  roleQueries: {
    [UIProfile.ADMIN_DASHBOARD]: () => api.getAdminData(),
    [UIProfile.OWNER_PORTAL]: () => api.getUserData()
  }
})
```

### Testing Migration

1. **Update Test Setup**:
```typescript
// Before
const mockUser = { userType: 'admin', roles: ['admin'] }

// After
const mockUser = {
  primaryRole: {
    id: 'admin',
    uiProfile: UIProfile.ADMIN_DASHBOARD,
    category: RoleCategory.SYSTEM
  }
}
```

2. **Update Component Tests**:
```typescript
// Before
wrapper.setData({ userType: 'admin' })

// After
mockUserContext.uiProfile.value = UIProfile.ADMIN_DASHBOARD
```

3. **Add Role-Specific Tests**:
```typescript
describe.each([
  UIProfile.ADMIN_DASHBOARD,
  UIProfile.AGENCY_DASHBOARD,
  UIProfile.OWNER_PORTAL
])('Component behavior for %s', (uiProfile) => {
  beforeEach(() => {
    mockUserContext.uiProfile.value = uiProfile
  })
  
  it('renders appropriate content', () => {
    // Test role-specific behavior
  })
})
```

### Deployment Considerations

1. **Feature Flags**: Use feature flags for gradual rollout
2. **Backwards Compatibility**: Maintain legacy API support during transition
3. **Performance Monitoring**: Monitor cache performance and hit rates
4. **Error Handling**: Implement graceful fallbacks for role loading failures
5. **User Training**: Provide documentation for role-specific features

## Conclusion

The enhanced frontend role system provides a comprehensive, performance-optimized solution for role-based UI adaptation in MAAGI. With intelligent caching, comprehensive testing, and flexible architecture, it supports all 7 UI profiles while maintaining excellent performance and developer experience.

The system is designed to be:

- **Scalable**: Easily add new roles and permissions
- **Performant**: Optimized for high-frequency role checks
- **Maintainable**: Clear patterns and comprehensive testing
- **Flexible**: Adaptable to changing business requirements
- **User-Friendly**: Intuitive for both developers and end users

For additional support or questions about the enhanced role system, refer to the test files and component examples provided in the implementation.