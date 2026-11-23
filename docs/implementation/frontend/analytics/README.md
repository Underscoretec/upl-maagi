# Platform Analytics Dashboard Components

Comprehensive analytics dashboard components for the MAAGI platform administrator interface. These components provide real-time insights into platform growth, tenant distribution, usage statistics, and system health.

## Components

### 1. PlatformAnalyticsDashboard.vue

Main dashboard component that orchestrates all analytics visualizations and data management.

**Features:**
- Real-time analytics overview with auto-refresh capability
- Period selection (7 days, 30 days, 90 days, 1 year)
- Overview cards showing key metrics (tenants, users, properties, leases)
- Comprehensive error handling with retry functionality
- Export functionality for analytics data
- Responsive grid layout adapting to all screen sizes
- Role-based access control integration

**Props:** None (standalone component)

**Usage:**
```vue
<template>
  <PlatformAnalyticsDashboard />
</template>

<script setup lang="ts">
import { PlatformAnalyticsDashboard } from '@/components/analytics'
</script>
```

**Permissions Required:**
- `reports:view` OR `system:admin`

---

### 2. GrowthMetricsCard.vue

Displays growth metrics for tenants, users, and properties with trend indicators.

**Features:**
- Visual growth rate indicators (up/down arrows)
- Activation rate statistics
- Mini sparkline charts for trend visualization
- Color-coded performance indicators
- Period context display

**Props:**
```typescript
interface Props {
  growthMetrics: GrowthMetrics  // From healthApi types
  period: string                // e.g., '7d', '30d', '90d', '1y'
}
```

**Usage:**
```vue
<template>
  <GrowthMetricsCard
    :growth-metrics="analyticsData.growth_metrics"
    period="30d"
  />
</template>

<script setup lang="ts">
import { GrowthMetricsCard } from '@/components/analytics'
import type { GrowthMetrics } from '@/services/healthApi'

const growthMetrics: GrowthMetrics = {
  tenant_growth: {
    new_tenants: 15,
    active_tenants: 120,
    growth_rate: 0.125
  },
  user_growth: {
    new_users: 45,
    active_users: 850,
    growth_rate: 0.053
  },
  property_growth: {
    new_properties: 32,
    total_properties: 450,
    growth_rate: 0.071
  },
  activation_rates: {
    tenant_activation_rate: 0.85,
    user_activation_rate: 0.92,
    property_activation_rate: 0.88
  }
}
</script>
```

---

### 3. TenantDistributionChart.vue

Interactive donut chart showing tenant distribution across different dimensions.

**Features:**
- Three distribution types:
  - Health status (healthy, warning, critical, inactive)
  - Tenant size (small, medium, large, enterprise)
  - Activity level (high, medium, low, inactive)
- Interactive legend with click-to-filter
- Hover tooltips with exact values and percentages
- Smooth animations and transitions
- Color-coded segments with accessible color schemes

**Props:**
```typescript
interface Props {
  distribution: TenantDistribution  // From healthApi types
}
```

**Usage:**
```vue
<template>
  <TenantDistributionChart :distribution="tenantDistribution" />
</template>

<script setup lang="ts">
import { TenantDistributionChart } from '@/components/analytics'
import type { TenantDistribution } from '@/services/healthApi'

const tenantDistribution: TenantDistribution = {
  by_health_status: {
    healthy: 85,
    warning: 20,
    critical: 5,
    inactive: 10
  },
  by_size: {
    small: 60,
    medium: 40,
    large: 15,
    enterprise: 5
  },
  by_activity_level: {
    high: 70,
    medium: 35,
    low: 10,
    inactive: 5
  }
}
</script>
```

---

### 4. UsageStatisticsPanel.vue

Displays platform usage metrics with visual progress indicators.

**Features:**
- Storage usage with utilization percentage
- Active users (daily and monthly averages)
- Property and lease counts
- Payment transaction statistics
- Color-coded progress bars (green, yellow, red thresholds)
- Growth rate indicators for each metric
- Overall platform health score

**Props:**
```typescript
interface Props {
  usageStats: UsageStatistics  // From healthApi types
}
```

**Usage:**
```vue
<template>
  <UsageStatisticsPanel :usage-stats="usageStatistics" />
</template>

<script setup lang="ts">
import { UsageStatisticsPanel } from '@/components/analytics'
import type { UsageStatistics } from '@/services/healthApi'

const usageStatistics: UsageStatistics = {
  storage: {
    total_bytes: 549755813888, // ~512 GB
    average_per_tenant: 4580000000,
    growth_rate: 0.045
  },
  active_users: {
    daily_average: 320,
    monthly_average: 850,
    growth_rate: 0.053
  },
  properties: {
    total_count: 450,
    average_per_tenant: 3.75,
    growth_rate: 0.071
  },
  leases: {
    active_count: 380,
    average_per_tenant: 3.17,
    growth_rate: 0.062
  },
  payments: {
    transaction_count: 1250,
    average_per_tenant: 10.42,
    growth_rate: 0.089
  }
}
</script>
```

---

### 5. AnalyticsExportModal.vue

Modal dialog for exporting analytics data in multiple formats.

**Features:**
- Format selection (JSON, CSV)
- Date range picker
- Selective metrics export
- Export preview with size estimation
- Progress indicator during export
- Automatic file download
- Error handling

**Props:**
```typescript
interface Props {
  analyticsData: PlatformAnalyticsOverview  // From healthApi types
  period: string                             // Current period (e.g., '30d')
}
```

**Emits:**
- `close` - Emitted when modal should be closed

**Usage:**
```vue
<template>
  <AnalyticsExportModal
    v-if="showExportModal"
    :analytics-data="analyticsData"
    :period="selectedPeriod"
    @close="showExportModal = false"
  />
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { AnalyticsExportModal } from '@/components/analytics'
import type { PlatformAnalyticsOverview } from '@/services/healthApi'

const showExportModal = ref(false)
const selectedPeriod = ref('30d')
const analyticsData = ref<PlatformAnalyticsOverview | null>(null)
</script>
```

---

## API Integration

All components integrate with the `healthApi` service for data fetching:

```typescript
import { healthApi } from '@/services/healthApi'

// Fetch complete analytics overview
const analytics = await healthApi.getPlatformAnalyticsOverview('30d')

// Fetch individual metrics
const growthMetrics = await healthApi.getGrowthMetrics('30d')
const distribution = await healthApi.getTenantDistribution()
const usageStats = await healthApi.getUsageStatistics('30d')
const trends = await healthApi.getPlatformTrendSummary('30d')
```

## Internationalization

All components support role-aware i18n translations. Required translation keys:

### English (en/analytics.json)
```json
{
  "analytics": {
    "platform": {
      "title": "Platform Analytics",
      "subtitle": "Comprehensive platform performance and usage insights"
    },
    "period": "Period",
    "periods": {
      "7d": "Last 7 days",
      "30d": "Last 30 days",
      "90d": "Last 90 days",
      "1y": "Last year"
    },
    "autoRefresh": "Auto-refresh",
    "lastUpdated": "Last updated",
    "vsLastPeriod": "vs last period",
    "metrics": {
      "totalTenants": "Total Tenants",
      "activeUsers": "Active Users",
      "totalProperties": "Total Properties",
      "activeLeases": "Active Leases",
      "avgPerTenant": "avg per tenant"
    },
    "growth": {
      "title": "Growth Metrics",
      "tenants": "Tenant Growth",
      "users": "User Growth",
      "properties": "Property Growth",
      "active": "Active",
      "total": "Total",
      "activationRate": "Activation Rate",
      "periodContext": "Growth metrics for {period}",
      "sparkline": "{type} growth trend"
    },
    "distribution": {
      "title": "Tenant Distribution",
      "type": "Distribution Type",
      "byHealth": "By Health Status",
      "bySize": "By Size",
      "byActivity": "By Activity Level",
      "total": "Total",
      "chartLabel": "Tenant distribution {type}"
    },
    "usage": {
      "title": "Usage Statistics",
      "storage": "Storage Usage",
      "activeUsers": "Active Users",
      "properties": "Properties",
      "leases": "Leases",
      "payments": "Payment Transactions",
      "avgPerTenant": "avg per tenant",
      "dailyAvg": "Daily Average",
      "monthlyAvg": "Monthly Average",
      "overallGrowth": "Overall Growth",
      "healthStatus": "Health Status"
    },
    "platformTrends": {
      "title": "Platform Health Trends"
    },
    "dimensions": {
      "performance": "Performance",
      "resources": "Resources",
      "activity": "Activity",
      "security": "Security",
      "business": "Business"
    },
    "export": {
      "title": "Export Analytics",
      "format": "Export Format",
      "dateRange": "Date Range",
      "startDate": "Start Date",
      "endDate": "End Date",
      "selectMetrics": "Select Metrics to Export",
      "preview": "Preview",
      "estimatedSize": "Estimated size: {size}",
      "preparing": "Preparing export...",
      "error": "Export Failed",
      "metrics": {
        "growth": "Growth Metrics",
        "distribution": "Tenant Distribution",
        "usage": "Usage Statistics",
        "trends": "Platform Trends"
      }
    }
  },
  "actions": {
    "refresh": "Refresh",
    "export": "Export",
    "retry": "Retry",
    "close": "Close",
    "cancel": "Cancel"
  },
  "errors": {
    "loadFailed": "Failed to load analytics data"
  }
}
```

### French (fr/analytics.json)
```json
{
  "analytics": {
    "platform": {
      "title": "Analytique de la plateforme",
      "subtitle": "Aperçu complet des performances et de l'utilisation de la plateforme"
    },
    "period": "Période",
    "periods": {
      "7d": "7 derniers jours",
      "30d": "30 derniers jours",
      "90d": "90 derniers jours",
      "1y": "Dernière année"
    },
    "autoRefresh": "Actualisation automatique",
    "lastUpdated": "Dernière mise à jour",
    "vsLastPeriod": "vs période précédente",
    "metrics": {
      "totalTenants": "Total des locataires",
      "activeUsers": "Utilisateurs actifs",
      "totalProperties": "Total des propriétés",
      "activeLeases": "Baux actifs",
      "avgPerTenant": "moy. par locataire"
    }
    // ... (complete French translations)
  }
}
```

## Accessibility

All components follow WCAG 2.1 AA accessibility standards:

- **ARIA Labels**: Proper labeling for all interactive elements
- **Keyboard Navigation**: Full keyboard support for all interactions
- **Screen Reader Support**: Semantic HTML and ARIA attributes
- **Color Contrast**: Minimum 4.5:1 contrast ratios
- **Focus Management**: Clear focus indicators
- **Alternative Text**: Descriptive labels for charts and icons

## Responsive Design

Components are fully responsive using Tailwind CSS breakpoints:

- **Mobile (< 768px)**: Single column layout, stacked cards
- **Tablet (768px - 1024px)**: Two-column grid, compact spacing
- **Desktop (> 1024px)**: Multi-column layout, full features

## Performance Considerations

- **Auto-refresh**: Default 5-minute interval, can be toggled on/off
- **Loading States**: Skeleton loaders for improved perceived performance
- **Error Boundaries**: Graceful degradation with partial data display
- **Caching**: Component-level caching for translation lookups
- **Lazy Loading**: Charts render only when visible in viewport

## Testing

Example test setup using Vitest:

```typescript
import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { PlatformAnalyticsDashboard } from '@/components/analytics'
import { healthApi } from '@/services/healthApi'

vi.mock('@/services/healthApi')

describe('PlatformAnalyticsDashboard', () => {
  it('renders analytics dashboard with data', async () => {
    const mockData = {
      period: '30d',
      growth_metrics: { /* ... */ },
      tenant_distribution: { /* ... */ },
      usage_statistics: { /* ... */ }
    }

    vi.mocked(healthApi.getPlatformAnalyticsOverview).mockResolvedValue(mockData)

    const wrapper = mount(PlatformAnalyticsDashboard)
    await wrapper.vm.$nextTick()

    expect(wrapper.find('h1').text()).toContain('Platform Analytics')
    expect(wrapper.findComponent(GrowthMetricsCard).exists()).toBe(true)
  })

  it('handles export functionality', async () => {
    const wrapper = mount(PlatformAnalyticsDashboard)
    await wrapper.find('[aria-label="Export"]').trigger('click')

    expect(wrapper.findComponent(AnalyticsExportModal).exists()).toBe(true)
  })
})
```

## Browser Support

- **Chrome/Edge**: Latest 2 versions
- **Firefox**: Latest 2 versions
- **Safari**: Latest 2 versions
- **Mobile Browsers**: iOS Safari 14+, Chrome Mobile

## Dependencies

- **Vue 3**: Composition API with `<script setup>`
- **TypeScript**: Full type safety
- **Tailwind CSS**: Utility-first styling
- **@heroicons/vue**: Icon library
- **vue-i18n**: Internationalization

## Contributing

When adding new analytics features:

1. Follow Vue 3 Composition API patterns
2. Ensure TypeScript type safety
3. Add comprehensive ARIA labels
4. Include both English and French translations
5. Write unit tests for new components
6. Update this README with usage examples

## License

Part of the MAAGI platform - proprietary software.
