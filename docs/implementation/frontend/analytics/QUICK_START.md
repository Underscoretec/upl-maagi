# Platform Analytics Dashboard - Quick Start Guide

## 🚀 Quick Start

### 1. Basic Usage (Recommended)

```vue
<template>
  <PlatformAnalyticsDashboard />
</template>

<script setup lang="ts">
import { PlatformAnalyticsDashboard } from '@/components/analytics'
</script>
```

That's it! The dashboard handles everything internally.

---

## 📦 Import Options

### Import All Components

```typescript
import {
  PlatformAnalyticsDashboard,
  GrowthMetricsCard,
  TenantDistributionChart,
  UsageStatisticsPanel,
  AnalyticsExportModal
} from '@/components/analytics'
```

### Import Individual Components

```typescript
import PlatformAnalyticsDashboard from '@/components/analytics/PlatformAnalyticsDashboard.vue'
import GrowthMetricsCard from '@/components/analytics/GrowthMetricsCard.vue'
```

---

## 🔑 Required Permissions

The dashboard automatically checks for:
- `reports:view` OR `system:admin`

Users without these permissions will see an error message.

---

## 🎨 Component Props Quick Reference

### GrowthMetricsCard
```vue
<GrowthMetricsCard
  :growth-metrics="metrics"
  period="30d"
/>
```

### TenantDistributionChart
```vue
<TenantDistributionChart
  :distribution="distributionData"
/>
```

### UsageStatisticsPanel
```vue
<UsageStatisticsPanel
  :usage-stats="usageData"
/>
```

### AnalyticsExportModal
```vue
<AnalyticsExportModal
  v-if="showModal"
  :analytics-data="data"
  period="30d"
  @close="showModal = false"
/>
```

---

## 📊 Data Types (from healthApi.ts)

```typescript
import type {
  PlatformAnalyticsOverview,
  GrowthMetrics,
  TenantDistribution,
  UsageStatistics,
  PlatformTrendSummary
} from '@/services/healthApi'
```

---

## 🌍 i18n Keys

### Required Translation Keys

```json
{
  "analytics": {
    "platform": { "title": "Platform Analytics" },
    "period": "Period",
    "periods": { "7d": "Last 7 days", "30d": "Last 30 days" },
    "metrics": { "totalTenants": "Total Tenants" },
    "growth": { "title": "Growth Metrics" },
    "distribution": { "title": "Tenant Distribution" },
    "usage": { "title": "Usage Statistics" },
    "export": { "title": "Export Analytics" }
  }
}
```

See `en.json` for complete translations.

---

## 🔧 Configuration

### Auto-refresh

Default: **5 minutes** (configurable in component)

```typescript
// In PlatformAnalyticsDashboard.vue
const REFRESH_INTERVAL = 5 * 60 * 1000 // 5 minutes
```

### Period Options

- `'7d'` - Last 7 days
- `'30d'` - Last 30 days (default)
- `'90d'` - Last 90 days
- `'1y'` - Last year

---

## 🎯 Common Use Cases

### 1. Admin Dashboard Route

```vue
<!-- views/admin/AnalyticsDashboardView.vue -->
<template>
  <div class="container mx-auto px-4 py-8">
    <PlatformAnalyticsDashboard />
  </div>
</template>

<script setup lang="ts">
import { PlatformAnalyticsDashboard } from '@/components/analytics'
</script>
```

### 2. With Custom Layout

```vue
<template>
  <div class="admin-layout">
    <AdminSidebar />
    <main class="flex-1">
      <PlatformAnalyticsDashboard />
    </main>
  </div>
</template>
```

### 3. With Permission Guard (if available)

```vue
<template>
  <PermissionGuard requires-permission="reports:view">
    <PlatformAnalyticsDashboard />
  </PermissionGuard>
</template>
```

---

## 🐛 Troubleshooting

### Dashboard not loading?

1. Check API endpoint: `/health/platform/analytics-overview`
2. Verify user has `reports:view` permission
3. Check browser console for errors
4. Ensure `healthApi` service is configured

### Charts not rendering?

1. Verify data structure matches TypeScript types
2. Check for null/undefined values
3. Ensure numeric values are valid
4. Review browser console for warnings

### Export fails?

1. Check browser download settings
2. Verify data is loaded
3. Try different export format
4. Check file size (large exports may fail)

---

## 📱 Responsive Behavior

- **Mobile** (< 768px): Single column, stacked
- **Tablet** (768px - 1024px): Two columns
- **Desktop** (> 1024px): Multi-column grid

All charts and cards automatically adapt!

---

## ♿ Accessibility

All components are WCAG 2.1 AA compliant:

- ✅ Keyboard navigation
- ✅ Screen reader support
- ✅ ARIA labels
- ✅ Color contrast
- ✅ Focus indicators

---

## 🧪 Testing

### Quick Component Test

```typescript
import { mount } from '@vue/test-utils'
import { PlatformAnalyticsDashboard } from '@/components/analytics'

describe('PlatformAnalyticsDashboard', () => {
  it('renders correctly', () => {
    const wrapper = mount(PlatformAnalyticsDashboard)
    expect(wrapper.find('h1').text()).toContain('Platform Analytics')
  })
})
```

---

## 📚 Full Documentation

For complete documentation, see:
- `README.md` - Comprehensive component documentation
- `IMPLEMENTATION_SUMMARY.md` - Technical implementation details

---

## 🎨 Styling

Components use **Tailwind CSS** with dark mode support.

### Custom Styling

Override styles with scoped CSS:

```vue
<style scoped>
.platform-analytics-dashboard {
  /* Your custom styles */
}
</style>
```

---

## 🔗 Related Components

### Health Monitoring
```typescript
import {
  DetailedHealthMetricsCard,
  HealthTrendChart,
  HealthPredictionPanel
} from '@/components/health'
```

### Navigation
```typescript
import {
  AdaptiveNavigation,
  RoleAwareComponent
} from '@/components/adaptive'
```

---

## 💡 Pro Tips

1. **Use auto-refresh** for real-time dashboards
2. **Export regularly** for historical analysis
3. **Test all breakpoints** during development
4. **Check translations** in both languages
5. **Monitor performance** with large datasets

---

## 📞 Need Help?

1. Check the README.md
2. Review IMPLEMENTATION_SUMMARY.md
3. Inspect TypeScript types in healthApi.ts
4. Contact development team

---

**Version**: 1.0.0
**Last Updated**: 2025-09-30
**Status**: Production Ready
