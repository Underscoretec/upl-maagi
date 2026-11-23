<!--
  Health Dashboard Example Component

  Example implementation showing how to use the health monitoring components together.
  This demonstrates the proper integration of DetailedHealthMetricsCard, HealthTrendChart,
  and HealthPredictionPanel with the health API.
-->
<template>
  <div class="health-dashboard-example">
    <div class="dashboard-header">
      <h1 class="dashboard-title">{{ tr('health.dashboard.title') }}</h1>
      <p class="dashboard-subtitle">{{ tr('health.dashboard.subtitle') }}</p>
    </div>

    <div class="dashboard-content">
      <!-- Health Metrics Card -->
      <div class="dashboard-section">
        <DetailedHealthMetricsCard
          :health-score="healthScore"
          :loading="loadingScore"
          :tenant-name="tenantName"
          @dimension-clicked="handleDimensionClick"
        />
      </div>

      <!-- Trend Chart -->
      <div class="dashboard-section">
        <HealthTrendChart
          :trend-data="trendData"
          :period="selectedPeriod"
          :loading="loadingTrends"
          @period-changed="handlePeriodChange"
          @dimension-selected="handleDimensionSelected"
        />
      </div>

      <!-- Prediction Panel -->
      <div class="dashboard-section">
        <HealthPredictionPanel
          :prediction="prediction"
          :trend-strength="trendStrength"
          :current-score="healthScore?.overall_score || 0"
          :loading="loadingPrediction"
          @recommendation-clicked="handleRecommendationClick"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import { useUserContext } from '@/composables/useUserContext'
import {
  DetailedHealthMetricsCard,
  HealthTrendChart,
  HealthPredictionPanel
} from '@/components/health'
import { healthApi } from '@/services/healthApi'
import type {
  HealthScore,
  TenantHealthScoreResponse,
  HealthTrendDataPoint,
  HealthTrendAnalysis
} from '@/services/healthApi'

// Composables
const { tr } = useRoleAwareI18n()
const { user } = useUserContext()

// Reactive state
const healthScore = ref<HealthScore | null>(null)
const trendData = ref<HealthTrendDataPoint[]>([])
const prediction = ref<HealthTrendAnalysis | null>(null)
const loadingScore = ref(false)
const loadingTrends = ref(false)
const loadingPrediction = ref(false)
const selectedPeriod = ref('7d')

// Computed properties
const tenantName = computed(() => {
  return user.value?.organizationContext?.organizationName || 'Current Tenant'
})

const trendStrength = computed((): 'strong' | 'moderate' | 'weak' => {
  return healthScore.value?.trend_strength || 'moderate'
})

// Methods
const loadHealthScore = async () => {
  if (!user.value?.tenantId) return

  loadingScore.value = true
  try {
    const response = await healthApi.getTenantHealthScore(user.value.tenantId)
    healthScore.value = response.score
  } catch (error) {
    console.error('Failed to load health score:', error)
    healthScore.value = null
  } finally {
    loadingScore.value = false
  }
}

const loadTrendData = async (period: string) => {
  if (!user.value?.tenantId) return

  loadingTrends.value = true
  try {
    const response = await healthApi.getHealthTrends(user.value.tenantId, period)
    trendData.value = response.data_points
    prediction.value = response.analysis
  } catch (error) {
    console.error('Failed to load trend data:', error)
    trendData.value = []
    prediction.value = null
  } finally {
    loadingTrends.value = false
  }
}

const handleDimensionClick = (dimension: string) => {
  console.log('Dimension clicked:', dimension)
  // Navigate to detailed dimension view or show modal
}

const handlePeriodChange = async (newPeriod: string) => {
  selectedPeriod.value = newPeriod
  await loadTrendData(newPeriod)
}

const handleDimensionSelected = (dimension: string) => {
  console.log('Dimension toggled in chart:', dimension)
}

const handleRecommendationClick = (recommendation: any) => {
  console.log('Recommendation clicked:', recommendation)
  // Handle recommendation action
}

const refreshData = async () => {
  await Promise.all([
    loadHealthScore(),
    loadTrendData(selectedPeriod.value)
  ])
}

// Lifecycle
onMounted(async () => {
  await refreshData()

  // Set up auto-refresh every 5 minutes
  const interval = setInterval(refreshData, 5 * 60 * 1000)

  // Cleanup on unmount
  return () => clearInterval(interval)
})
</script>

<style scoped>
.health-dashboard-example {
  @apply w-full max-w-7xl mx-auto px-4 py-8;
}

.dashboard-header {
  @apply mb-8;
}

.dashboard-title {
  @apply text-3xl font-bold text-gray-900 mb-2;
}

.dashboard-subtitle {
  @apply text-lg text-gray-600;
}

.dashboard-content {
  @apply space-y-6;
}

.dashboard-section {
  @apply w-full;
}

/* Responsive Adjustments */
@media (max-width: 640px) {
  .health-dashboard-example {
    @apply px-2 py-4;
  }

  .dashboard-title {
    @apply text-2xl;
  }

  .dashboard-subtitle {
    @apply text-base;
  }

  .dashboard-content {
    @apply space-y-4;
  }
}
</style>
