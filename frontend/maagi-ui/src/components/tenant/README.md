# Tenant Components

This directory contains Vue 3 components specifically designed for tenant management and analytics in the MAAGI system's ADMIN_DASHBOARD UI profile.

## Components

### TenantUsageAnalytics.vue

Comprehensive usage analytics component that displays tenant activity, resource utilization, and growth metrics.

**Features:**
- **Growth Indicators**: Month-over-month growth percentages for users, properties, storage, and overall activity
- **Usage Trends Chart**: Line chart visualization showing trends over time for users, properties, and storage
- **Resource Utilization**: Visual breakdown of storage, API calls, and active sessions with progress bars
- **Top Users Table**: List of most active users with activity scores and last active timestamps

**Props:**
```typescript
interface TenantUsageAnalyticsProps {
  tenantId: string      // Required: Tenant identifier
  period?: string       // Optional: Time period for analytics (default: '30d')
}
```

**Usage Example:**
```vue
<template>
  <TenantUsageAnalytics
    :tenant-id="tenant.id"
    :period="selectedPeriod"
  />
</template>

<script setup lang="ts">
import { TenantUsageAnalytics } from '@/components/tenant'
import { ref } from 'vue'

const tenant = ref({ id: 'tenant-123' })
const selectedPeriod = ref('30d')
</script>
```

**Data Structure:**
```typescript
interface TenantUsageData {
  trends: {
    users: Array<{ date: string; count: number }>
    properties: Array<{ date: string; count: number }>
    storage: Array<{ date: string; gb: number }>
  }
  topUsers: Array<{
    id: string
    name: string
    email: string
    activityScore: number
    lastActive: string
  }>
  resources: {
    storageUsed: number
    storageLimit: number
    apiCalls: number
    apiLimit: number
    activeSessions: number
  }
  growth: {
    users: number        // Percentage
    properties: number   // Percentage
    storage: number      // Percentage
  }
}
```

**Accessibility:**
- Full WCAG 2.1 AA compliance
- Semantic HTML with proper ARIA labels
- Keyboard navigation support
- Screen reader friendly
- High contrast mode support
- Reduced motion support for animations

**Responsive Design:**
- Mobile-first approach
- Adaptive grid layouts (1/2/4 columns)
- Touch-friendly interface
- Responsive table with horizontal scroll
- Collapsible sections on small screens

**Styling:**
- Built with Tailwind CSS
- Consistent design system integration
- Custom SVG visualizations
- Smooth transitions and animations
- Loading skeletons for async data

## Integration with Tenant Detail View

The TenantUsageAnalytics component is integrated into the TenantDetailView's "Health & Analytics" tab:

```vue
<!-- In TenantDetailView.vue -->
<div v-else-if="activeTab === 'health'" class="space-y-6">
  <DetailedHealthMetricsCard ... />
  <HealthTrendChart ... />
  <TenantUsageAnalytics
    :tenant-id="tenant.id"
    :period="healthPeriod"
  />
  <HealthPredictionPanel ... />
</div>
```

## Future Components

The following components are planned for future implementation:

### TenantActivityLog.vue (Planned)
- Real-time activity feed
- Filterable by user, action type, date range
- Export functionality for audit trails

### TenantUserManagement.vue (Planned)
- User list with role assignments
- Bulk operations (invite, suspend, delete)
- Permission management interface

### TenantSettingsPanel.vue (Planned)
- Tenant configuration interface
- Feature flags management
- Security settings updates
- Branding customization

## API Integration

Components in this directory use the `healthApi` service for data fetching:

```typescript
import { healthApi } from '@/services/healthApi'

// Example API calls
const usageStats = await healthApi.getUsageStatistics('30d')
const tenantHealth = await healthApi.getTenantHealthScore(tenantId)
```

## Testing

Unit tests for tenant components should be placed in:
```
tests/unit/components/tenant/
```

E2E tests should cover:
- Data loading and visualization
- Responsive behavior across breakpoints
- Accessibility compliance
- Error state handling
- Loading state UX

## Best Practices

1. **Type Safety**: All components use TypeScript with proper interface definitions
2. **Error Handling**: Graceful error states with retry mechanisms
3. **Loading States**: Skeleton loaders for better UX
4. **Performance**: Lazy loading and virtualization where applicable
5. **Accessibility**: WCAG 2.1 AA compliance in all components
6. **Internationalization**: Use i18n for all user-facing text (future enhancement)

## Contributing

When adding new tenant components:

1. Follow the existing TypeScript patterns
2. Implement comprehensive accessibility features
3. Add responsive design for all breakpoints
4. Include loading and error states
5. Write unit tests covering key functionality
6. Update this README with component documentation
7. Export the component in `index.ts`

## Related Components

- **Health Components** (`@/components/health`): Used alongside tenant components for health monitoring
- **Adaptive Components** (`@/components/adaptive`): Role-aware UI components
- **Permission Guards** (`@/components/PermissionGuard.vue`): Access control wrappers

## License

Internal MAAGI component library - not for external distribution.
