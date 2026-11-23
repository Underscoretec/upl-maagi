# Phase 4 Enhanced i18n Implementation Guide

This guide provides comprehensive instructions for implementing role-aware internationalization (i18n) in Phase 4 components (Properties, Sales, Operations) using the enhanced i18n framework.

## Overview

The enhanced i18n framework provides:
- **Role-aware translations** that adapt based on user context and UI profiles
- **Contextual fallback** for missing translations
- **Performance optimizations** with caching and efficient key resolution
- **Complete French translations** for all Phase 4 sections
- **Development debugging** tools for missing keys and translation resolution

## Quick Start

### 1. Import the Enhanced i18n Composable

```typescript
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'

// In your component setup
const { tr, trd, hasTranslation, currentContext } = useRoleAwareI18n({
  fallbackToDefault: true,
  enableContextualFallback: true,
  logMissingKeys: import.meta.env.DEV // Enable debugging in development
})
```

### 2. Use Role-Aware Translations in Templates

```vue
<template>
  <div>
    <!-- Role-aware title that adapts based on user's UI profile -->
    <h2>{{ tr('properties.title') }}</h2>

    <!-- Subtitle with user context -->
    <p>{{ tr('properties.subtitle') }}</p>

    <!-- Status translations -->
    <span class="status-badge">
      {{ tr(`properties.status.${property.status}`) }}
    </span>

    <!-- Action buttons with role-aware labels -->
    <button @click="handleAction('create')">
      {{ tr('properties.actions.create') }}
    </button>
  </div>
</template>
```

## Translation Structure

### English Translations (`/src/locales/enhanced/en/`)

#### Properties (`properties.json`)
```json
{
  "title": {
    "AGENCY_DASHBOARD": "Property Management",
    "ADMIN_DASHBOARD": "System Properties",
    "OWNER_PORTAL": "My Properties",
    "default": "Properties"
  },
  "workflow": {
    "title": "Property Workflow Status",
    "stages": {
      "acquisition": "Property Acquisition",
      "preparation": "Property Preparation",
      "marketing": "Marketing & Listing"
    }
  },
  "actions": {
    "create": "Add Property",
    "edit": "Edit Property",
    "assign": "Assign Agent"
  }
}
```

#### Sales (`sales.json`)
```json
{
  "title": {
    "AGENCY_DASHBOARD": "Sales Management",
    "ADMIN_DASHBOARD": "System Sales",
    "default": "Sales"
  },
  "pipeline": {
    "title": "Sales Pipeline",
    "stages": {
      "inquiry": "Initial Inquiry",
      "qualified": "Qualified Lead",
      "offer": "Offer Submitted"
    }
  }
}
```

#### Operations (`operations.json`)
```json
{
  "title": {
    "AGENCY_DASHBOARD": "Agency Operations",
    "ADMIN_DASHBOARD": "System Operations",
    "default": "Operations"
  },
  "staff": {
    "title": "Staff Management",
    "roles": {
      "agent": "Real Estate Agent",
      "manager": "Manager"
    }
  }
}
```

### French Translations (`/src/locales/enhanced/fr/`)

All translation files have complete French equivalents:
- `properties.json` - Complete French translations for property management
- `sales.json` - Complete French translations for sales management
- `operations.json` - Complete French translations for operations

## Implementation Patterns

### 1. Role-Aware Component Headers

```vue
<template>
  <header class="section-header">
    <div class="header-content">
      <!-- Title adapts based on UI profile -->
      <h2 class="section-title">
        {{ tr('properties.title') }}
      </h2>

      <!-- Subtitle provides context -->
      <p class="section-subtitle">
        {{ tr('properties.subtitle') }}
      </p>
    </div>
  </header>
</template>
```

**How it works:**
- `tr('properties.title')` will resolve to:
  - `"Property Management"` for AGENCY_DASHBOARD users
  - `"My Properties"` for OWNER_PORTAL users
  - `"System Properties"` for ADMIN_DASHBOARD users
  - `"Properties"` as default fallback

### 2. Dynamic Status and Type Translations

```vue
<template>
  <div>
    <!-- Property status -->
    <span class="status-badge" :class="`status-${property.status}`">
      {{ tr(`properties.status.${property.status}`) }}
    </span>

    <!-- Property type -->
    <div class="property-type">
      {{ tr(`properties.types.${property.type}`) }}
    </div>

    <!-- Assignment role -->
    <span class="role-badge">
      {{ tr(`properties.assignments.roles.${assignment.role}`) }}
    </span>
  </div>
</template>
```

### 3. Workflow Stage Management

```vue
<template>
  <div class="workflow-stages">
    <div
      v-for="stage in workflowStages"
      :key="stage.id"
      class="workflow-stage"
      :class="`stage-${stage.status}`"
    >
      <!-- Stage name -->
      <h4>{{ tr(`properties.workflow.stages.${stage.id}`) }}</h4>

      <!-- Stage status -->
      <span>{{ tr(`properties.workflow.status.${stage.status}`) }}</span>

      <!-- Available actions for this stage -->
      <div class="stage-actions">
        <button
          v-for="actionId in stage.availableActions"
          :key="actionId"
          @click="handleWorkflowAction(stage.id, actionId)"
        >
          {{ tr(`properties.workflow.actions.${actionId}`) }}
        </button>
      </div>
    </div>
  </div>
</template>
```

### 4. Sales Pipeline with Role-Aware Metrics

```vue
<template>
  <section class="sales-pipeline">
    <h3>{{ tr('sales.pipeline.title') }}</h3>

    <!-- Pipeline metrics -->
    <div class="pipeline-metrics">
      <div
        v-for="metric in pipelineMetrics"
        :key="metric.id"
        class="metric-card"
      >
        <div class="metric-value">{{ metric.value }}</div>
        <div class="metric-label">
          {{ tr(`sales.pipeline.metrics.${metric.id}`) }}
        </div>
      </div>
    </div>

    <!-- Pipeline stages -->
    <div class="pipeline-stages">
      <div
        v-for="stage in pipelineStages"
        :key="stage.id"
        class="pipeline-stage"
      >
        <h4>{{ tr(`sales.pipeline.stages.${stage.id}`) }}</h4>

        <!-- Stage-specific action -->
        <button @click="handleStageAction(stage.id)">
          {{ tr(`sales.pipeline.stageActions.${stage.id}`) }}
        </button>
      </div>
    </div>
  </section>
</template>
```

### 5. Operations Staff Management

```vue
<template>
  <section class="staff-management">
    <h3>{{ tr('operations.staff.title') }}</h3>

    <div class="staff-grid">
      <div
        v-for="staff in staffMembers"
        :key="staff.id"
        class="staff-card"
      >
        <!-- Staff role -->
        <div class="staff-role">
          {{ tr(`operations.staff.roles.${staff.role}`) }}
        </div>

        <!-- Staff status -->
        <div class="staff-status" :class="`status-${staff.status}`">
          {{ tr(`operations.staff.status.${staff.status}`) }}
        </div>

        <!-- Department -->
        <div class="staff-department">
          {{ tr(`operations.staff.departments.${staff.department}`) }}
        </div>

        <!-- Actions -->
        <div class="staff-actions">
          <button
            v-for="actionId in getStaffActions(staff.status)"
            :key="actionId"
            @click="handleStaffAction(staff.id, actionId)"
          >
            {{ tr(`operations.staff.actions.${actionId}`) }}
          </button>
        </div>
      </div>
    </div>
  </section>
</template>
```

## Advanced Features

### 1. Translation Result with Metadata

```typescript
// Get detailed translation result with metadata
const titleResult = trd('properties.title')
console.log(titleResult)
// Output:
// {
//   value: "Property Management",
//   resolvedKey: "properties.title.AGENCY_DASHBOARD",
//   context: { uiProfile: "AGENCY_DASHBOARD", ... },
//   fallbackUsed: false
// }
```

### 2. Check Translation Availability

```typescript
// Check if a role-specific translation exists
const hasCustomTitle = hasTranslation('properties.title')
// Returns true if any role-specific version exists

// Conditional rendering based on translation availability
if (hasTranslation('properties.customSection')) {
  // Show custom section
}
```

### 3. Pluralization with Context

```typescript
// Pluralization with role context (if implemented)
const propertyCount = tr('properties.contextual.managedProperties', {
  count: properties.length
})
// Result: "Managing 5 properties" or "Gérant 5 propriétés"
```

### 4. Current Translation Context

```vue
<template>
  <div>
    <!-- Debug information in development -->
    <div v-if="isDev" class="debug-info">
      <p>UI Profile: {{ currentContext.uiProfile }}</p>
      <p>Locale: {{ currentContext.locale }}</p>
      <p>Device: {{ currentContext.deviceType }}</p>
    </div>
  </div>
</template>

<script setup>
const isDev = import.meta.env.DEV
const { currentContext } = useRoleAwareI18n()
</script>
```

## Message Handling

### Success Messages

```typescript
const handleAction = (actionId: string) => {
  // Perform action...

  // Show contextual success message
  const actionLabel = tr(`properties.actions.${actionId}`)
  showToast(
    tr('properties.messages.success.created', { action: actionLabel }),
    'success'
  )
}
```

### Error Messages

```typescript
const handleError = (errorType: string) => {
  showToast(
    tr(`properties.messages.errors.${errorType}`),
    'error'
  )
}
```

### Confirmation Dialogs

```typescript
const handleDelete = async (propertyId: string) => {
  const confirmed = await confirm(
    tr('properties.messages.confirmations.delete')
  )

  if (confirmed) {
    await deleteProperty(propertyId)
    showToast(tr('properties.messages.success.deleted'), 'success')
  }
}
```

## Best Practices

### 1. Consistent Key Naming

- Use hierarchical keys: `section.subsection.item`
- Include role-aware alternatives: `title.AGENCY_DASHBOARD`
- Group related translations: `actions.*`, `status.*`, `messages.*`

### 2. Role-Aware Component Design

```typescript
// Consider role context when designing components
const availableActions = computed(() => {
  const actions = []

  if (userContext.value.hasPermission?.('properties', 'create')) {
    actions.push({
      id: 'create',
      label: tr('properties.actions.create'),
      icon: 'plus'
    })
  }

  return actions
})
```

### 3. Performance Optimization

```typescript
// Cache frequently used translations
const sectionTitle = computed(() => tr('properties.title'))
const actionLabels = computed(() => ({
  create: tr('properties.actions.create'),
  edit: tr('properties.actions.edit'),
  delete: tr('properties.actions.delete')
}))
```

### 4. Fallback Strategies

```typescript
// Always provide fallbacks for dynamic keys
const getStatusLabel = (status: string) => {
  const key = `properties.status.${status}`
  return hasTranslation(key) ? tr(key) : status.charAt(0).toUpperCase() + status.slice(1)
}
```

### 5. Development Debugging

```typescript
// Enable detailed logging in development
const { tr } = useRoleAwareI18n({
  logMissingKeys: import.meta.env.DEV,
  enableContextualFallback: true
})

// Check available translation keys
if (import.meta.env.DEV) {
  console.log('Available keys for properties.title:')
  console.log(getTranslationKeys?.('properties.title'))
}
```

## Component Integration Checklist

When adding i18n to Phase 4 components:

### ✅ Setup
- [ ] Import `useRoleAwareI18n` composable
- [ ] Configure appropriate options (fallback, logging, etc.)
- [ ] Replace all hardcoded strings with `tr()` calls

### ✅ Translations
- [ ] Add English translations to appropriate files
- [ ] Add complete French translations
- [ ] Include role-aware variations for titles/labels
- [ ] Add all status, type, and action translations

### ✅ Dynamic Content
- [ ] Use computed properties for frequently accessed translations
- [ ] Handle dynamic keys with fallbacks
- [ ] Implement proper pluralization where needed

### ✅ Messages
- [ ] Add success message translations
- [ ] Add error message translations
- [ ] Add confirmation dialog translations

### ✅ Testing
- [ ] Test with different UI profiles
- [ ] Test language switching
- [ ] Verify fallback behavior
- [ ] Check missing key logging in development

## File Structure

```
src/
├── locales/
│   └── enhanced/
│       ├── en/
│       │   ├── properties.json    ✅ Complete
│       │   ├── sales.json         ✅ Complete
│       │   ├── operations.json    ✅ Complete
│       │   ├── navigation.json    ✅ Existing
│       │   ├── dashboard.json     ✅ Existing
│       │   └── ...
│       └── fr/
│           ├── properties.json    ✅ Complete
│           ├── sales.json         ✅ Complete
│           ├── operations.json    ✅ Complete
│           ├── navigation.json    ✅ Existing
│           ├── dashboard.json     ✅ Existing
│           └── ...
├── components/
│   └── examples/
│       ├── AgencyPropertiesSection.vue  ✅ Reference implementation
│       ├── AgencySalesSection.vue       ✅ Reference implementation
│       └── AgencyOperationsSection.vue  (TODO)
└── composables/
    └── useRoleAwareI18n.ts         ✅ Enhanced framework
```

## Summary

The Phase 4 enhanced i18n implementation provides:

1. **Complete Translation Coverage**: All Properties, Sales, and Operations sections have full English and French translations
2. **Role-Aware Translations**: Titles and labels adapt based on user's UI profile
3. **Development Support**: Missing key logging and translation debugging tools
4. **Performance Optimized**: Efficient caching and key resolution
5. **Reference Implementations**: Complete example components demonstrating best practices

To implement i18n in your Phase 4 components:
1. Import the `useRoleAwareI18n` composable
2. Replace hardcoded strings with `tr()` calls
3. Use the comprehensive translation files provided
4. Follow the patterns demonstrated in the example components
5. Test across different UI profiles and languages

The framework handles role-based translation resolution automatically, ensuring users see contextually appropriate labels and content based on their role and UI profile.