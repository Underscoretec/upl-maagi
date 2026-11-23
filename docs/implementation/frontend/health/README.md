# Health Monitoring Components

Comprehensive Vue 3 components for tenant health monitoring, scoring, trend analysis, and predictive insights in the MAAGI platform.

## Overview

The health monitoring system provides real-time visibility into tenant health across five key dimensions:
- **Performance** - System response times and API performance
- **Resources** - Storage, user count, and resource utilization
- **Activity** - User engagement and platform usage
- **Security** - Security compliance and audit metrics
- **Business** - Revenue, payment health, and business metrics

## Components

### 1. DetailedHealthMetricsCard

Displays multi-dimensional health scores with visual indicators, trend data, and color-coded status.

#### Props

| Prop | Type | Required | Default | Description |
|------|------|----------|---------|-------------|
| `healthScore` | `HealthScore \| null` | Yes | - | Health score data from API |
| `loading` | `boolean` | No | `false` | Loading state indicator |
| `tenantName` | `string` | No | `'Tenant'` | Display name for the tenant |

#### Events

| Event | Payload | Description |
|-------|---------|-------------|
| `dimension-clicked` | `string` | Emitted when a dimension is clicked |

#### Usage

```vue
<template>
  <DetailedHealthMetricsCard
    :health-score="healthScore"
    :loading="loading"
    :tenant-name="tenantName"
    @dimension-clicked="handleDimensionClick"
  />
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { DetailedHealthMetricsCard } from '@/components/health'
import { healthApi } from '@/services/healthApi'
import type { HealthScore } from '@/services/healthApi'

const healthScore = ref<HealthScore | null>(null)
const loading = ref(false)
const tenantName = ref('Acme Properties')

const loadHealthScore = async () => {
  loading.value = true
  try {
    const response = await healthApi.getTenantHealthScore('tenant-id')
    healthScore.value = response.score
  } finally {
    loading.value = false
  }
}

const handleDimensionClick = (dimension: string) => {
  console.log('Clicked dimension:', dimension)
}
</script>
```

#### Features

- **Overall Health Score**: Large circular progress indicator (0-100)
- **Status Badge**: Color-coded status (healthy/warning/critical)
- **Trend Indicators**: Shows if health is improving/stable/declining
- **Dimension Breakdown**: Interactive cards for each health dimension
- **Progress Bars**: Visual representation of each dimension score
- **Responsive Design**: Adapts to mobile, tablet, and desktop
- **Accessibility**: Full ARIA support and keyboard navigation
- **Loading Skeletons**: Smooth loading state animations

---

### 2. HealthTrendChart

Line chart displaying health score trends over time with multi-dimensional data and interactive tooltips.

#### Props

| Prop | Type | Required | Default | Description |
|------|------|----------|---------|-------------|
| `trendData` | `HealthTrendDataPoint[]` | Yes | - | Time-series health data |
| `period` | `string` | No | `'7d'` | Selected time period |
| `loading` | `boolean` | No | `false` | Loading state indicator |

#### Events

| Event | Payload | Description |
|-------|---------|-------------|
| `period-changed` | `string` | Emitted when period selector changes |
| `dimension-selected` | `string` | Emitted when dimension is toggled |

#### Usage

```vue
<template>
  <HealthTrendChart
    :trend-data="trendData"
    :period="selectedPeriod"
    :loading="loading"
    @period-changed="handlePeriodChange"
    @dimension-selected="handleDimensionToggle"
  />
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { HealthTrendChart } from '@/components/health'
import { healthApi } from '@/services/healthApi'
import type { HealthTrendDataPoint } from '@/services/healthApi'

const trendData = ref<HealthTrendDataPoint[]>([])
const selectedPeriod = ref('7d')
const loading = ref(false)

const loadTrendData = async (period: string) => {
  loading.value = true
  try {
    const response = await healthApi.getHealthTrends('tenant-id', period)
    trendData.value = response.data_points
  } finally {
    loading.value = false
  }
}

const handlePeriodChange = async (newPeriod: string) => {
  selectedPeriod.value = newPeriod
  await loadTrendData(newPeriod)
}

const handleDimensionToggle = (dimension: string) => {
  console.log('Toggled dimension:', dimension)
}
</script>
```

#### Features

- **Multi-line Chart**: Display multiple health dimensions simultaneously
- **Period Selection**: Switch between 24h, 7d, 30d, 90d views
- **Interactive Legend**: Toggle dimension visibility
- **Hover Tooltips**: Detailed information on hover
- **Hover Line**: Vertical line showing data points at cursor position
- **SVG-based**: Scalable vector graphics for crisp rendering
- **Grid Lines**: Y-axis grid for easy value reading
- **Responsive**: Adapts to different screen sizes
- **Accessible**: Proper ARIA labels and keyboard support

---

### 3. HealthPredictionPanel

Displays predictive health insights with trend forecasts, strength indicators, and actionable recommendations.

#### Props

| Prop | Type | Required | Default | Description |
|------|------|----------|---------|-------------|
| `prediction` | `HealthTrendAnalysis \| null` | Yes | - | Prediction data from API |
| `trendStrength` | `'strong' \| 'moderate' \| 'weak'` | No | `'moderate'` | Trend strength indicator |
| `currentScore` | `number` | No | `0` | Current health score for comparison |
| `loading` | `boolean` | No | `false` | Loading state indicator |

#### Events

| Event | Payload | Description |
|-------|---------|-------------|
| `recommendation-clicked` | `Recommendation` | Emitted when recommendation is clicked |

#### Usage

```vue
<template>
  <HealthPredictionPanel
    :prediction="prediction"
    :trend-strength="trendStrength"
    :current-score="currentScore"
    :loading="loading"
    @recommendation-clicked="handleRecommendationClick"
  />
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { HealthPredictionPanel } from '@/components/health'
import { healthApi } from '@/services/healthApi'
import type { HealthTrendAnalysis } from '@/services/healthApi'

const prediction = ref<HealthTrendAnalysis | null>(null)
const currentScore = ref(75)
const loading = ref(false)

const trendStrength = computed(() => prediction.value?.trend_strength || 'moderate')

const loadPrediction = async () => {
  loading.value = true
  try {
    const response = await healthApi.getHealthTrends('tenant-id', '30d')
    prediction.value = response.analysis
  } finally {
    loading.value = false
  }
}

const handleRecommendationClick = (recommendation: any) => {
  console.log('Recommendation clicked:', recommendation)
}
</script>
```

#### Features

- **Trend Strength Badge**: Visual indicator of prediction confidence
- **7-Day Prediction**: Short-term health forecast
- **30-Day Prediction**: Long-term health forecast
- **Change Indicators**: Shows predicted change from current score
- **Smart Recommendations**: Context-aware actionable suggestions
- **Priority Levels**: High/medium/low priority recommendations
- **Trend Direction Card**: Overall trend summary
- **Gradient Header**: Visually distinctive design
- **Responsive Layout**: Adapts to screen size
- **Accessible**: Full keyboard and screen reader support

---

## Type Definitions

All components use TypeScript interfaces from `@/services/healthApi.ts`:

```typescript
interface HealthScore {
  overall_score: number
  performance_score: number
  resource_score: number
  activity_score: number
  security_score: number
  business_score: number
  calculated_at: string
  trend_direction?: 'improving' | 'stable' | 'declining'
  trend_strength?: 'strong' | 'moderate' | 'weak'
}

interface HealthTrendDataPoint {
  timestamp: string
  overall_score: number
  performance_score: number
  resource_score: number
  activity_score: number
  security_score: number
  business_score: number
}

interface HealthTrendAnalysis {
  trend_direction: 'improving' | 'stable' | 'declining'
  trend_strength: 'strong' | 'moderate' | 'weak'
  change_rate: number
  prediction_7d: number
  prediction_30d: number
}
```

## Integration Example

See `HealthDashboardExample.vue` for a complete integration example showing how to use all three components together with the health API.

```vue
<template>
  <div class="health-dashboard">
    <!-- Health Metrics -->
    <DetailedHealthMetricsCard
      :health-score="healthScore"
      :loading="loadingScore"
      :tenant-name="tenantName"
      @dimension-clicked="handleDimensionClick"
    />

    <!-- Trend Chart -->
    <HealthTrendChart
      :trend-data="trendData"
      :period="selectedPeriod"
      :loading="loadingTrends"
      @period-changed="handlePeriodChange"
    />

    <!-- Predictions -->
    <HealthPredictionPanel
      :prediction="prediction"
      :trend-strength="trendStrength"
      :current-score="healthScore?.overall_score || 0"
      :loading="loadingPrediction"
    />
  </div>
</template>
```

## Styling

All components use Tailwind CSS with:
- **Design System Colors**: Consistent color palette
- **Responsive Breakpoints**: Mobile-first approach
- **Dark Mode Support**: Ready for dark theme
- **Accessibility**: High contrast mode support
- **Animation**: Smooth transitions with reduced-motion support

## Internationalization

Components support role-aware translations through `useRoleAwareI18n` composable:

```typescript
const { tr } = useRoleAwareI18n()

// Usage in template
{{ tr('health.metrics.title') }}
```

### Required Translation Keys

```json
{
  "health": {
    "metrics": {
      "title": "Health Metrics",
      "subtitle": "Real-time health monitoring",
      "overallHealth": "Overall Health",
      "dimensions": "Health Dimensions"
    },
    "dimensions": {
      "performance": "Performance",
      "resources": "Resources",
      "activity": "Activity",
      "security": "Security",
      "business": "Business"
    },
    "status": {
      "healthy": "Healthy",
      "warning": "Warning",
      "critical": "Critical"
    },
    "trend": {
      "improving": "Improving",
      "stable": "Stable",
      "declining": "Declining",
      "strength": {
        "strong": "Strong",
        "moderate": "Moderate",
        "weak": "Weak"
      }
    },
    "prediction": {
      "title": "Health Predictions",
      "subtitle": "Forecasted health trends",
      "7day": "7-Day Forecast",
      "30day": "30-Day Forecast",
      "recommendations": "Recommendations"
    }
  }
}
```

## Accessibility Features

All components include:
- **ARIA Labels**: Descriptive labels for screen readers
- **Keyboard Navigation**: Full keyboard support
- **Focus Management**: Visible focus indicators
- **High Contrast**: Support for high contrast mode
- **Reduced Motion**: Respects user preference
- **Semantic HTML**: Proper element usage
- **Role Attributes**: Correct ARIA roles

## Browser Support

- Chrome 90+
- Firefox 88+
- Safari 14+
- Edge 90+

## Performance Considerations

- **Lazy Loading**: Components can be lazy loaded
- **Memoization**: Computed properties for efficiency
- **SVG Optimization**: Efficient chart rendering
- **Cache Support**: Translation caching
- **Event Debouncing**: Smooth interactions

## Testing

Components should be tested with:
- **Unit Tests**: Vitest for component logic
- **Component Tests**: Mount testing with user interactions
- **E2E Tests**: Playwright for full user journeys
- **Accessibility Tests**: axe-core integration

Example unit test:

```typescript
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import DetailedHealthMetricsCard from './DetailedHealthMetricsCard.vue'

describe('DetailedHealthMetricsCard', () => {
  it('renders health score correctly', () => {
    const wrapper = mount(DetailedHealthMetricsCard, {
      props: {
        healthScore: {
          overall_score: 85,
          performance_score: 90,
          resource_score: 80,
          activity_score: 85,
          security_score: 88,
          business_score: 82,
          calculated_at: new Date().toISOString()
        },
        tenantName: 'Test Tenant'
      }
    })

    expect(wrapper.find('.score-value').text()).toBe('85')
    expect(wrapper.find('.card-title').text()).toBe('Test Tenant')
  })
})
```

## License

Part of the MAAGI platform. See main project LICENSE for details.
