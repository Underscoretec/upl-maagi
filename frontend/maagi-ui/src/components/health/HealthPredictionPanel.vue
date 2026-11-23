<!--
  HealthPredictionPanel Component

  Displays predictive health insights with trend forecasts,
  strength indicators, and actionable recommendations.
-->
<template>
  <div
    class="health-prediction-panel"
    role="region"
    :aria-label="tr('health.prediction.panelLabel')"
  >
    <!-- Panel Header -->
    <div class="panel-header">
      <div class="header-content">
        <Icon name="sparkles" class="header-icon" aria-hidden="true" />
        <div class="header-text">
          <h3 class="panel-title">{{ tr('health.prediction.title') }}</h3>
          <p class="panel-subtitle">{{ tr('health.prediction.subtitle') }}</p>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="loading-container" :aria-label="tr('common.loading')">
      <div class="skeleton-prediction">
        <div class="skeleton-label" />
        <div class="skeleton-value" />
      </div>
      <div class="skeleton-prediction">
        <div class="skeleton-label" />
        <div class="skeleton-value" />
      </div>
      <div class="skeleton-recommendations">
        <div v-for="n in 3" :key="n" class="skeleton-recommendation" />
      </div>
    </div>

    <!-- Prediction Content -->
    <div v-else-if="prediction" class="prediction-content">
      <!-- Trend Strength Indicator -->
      <div class="trend-strength-section">
        <div class="strength-header">
          <span class="strength-label">{{ tr('health.prediction.trendStrength') }}</span>
          <div class="strength-badge" :class="strengthBadgeClasses">
            <Icon :name="strengthIcon" class="strength-icon" aria-hidden="true" />
            <span class="strength-text">{{ tr(`health.trend.strength.${trendStrength}`) }}</span>
          </div>
        </div>

        <!-- Strength Progress Bar -->
        <div class="strength-progress">
          <div
            class="strength-bar"
            :class="strengthBarClasses"
            :style="{ width: `${strengthPercentage}%` }"
            role="progressbar"
            :aria-valuenow="strengthPercentage"
            aria-valuemin="0"
            aria-valuemax="100"
            :aria-label="tr('health.prediction.strengthLevel', { strength: trendStrength })"
          />
        </div>

        <p class="strength-description">
          {{ tr(`health.prediction.strengthDescription.${trendStrength}`) }}
        </p>
      </div>

      <!-- Predictions -->
      <div class="predictions-section">
        <h4 class="section-title">{{ tr('health.prediction.forecast') }}</h4>

        <div class="predictions-grid">
          <!-- 7-Day Prediction -->
          <div class="prediction-card">
            <div class="prediction-header">
              <Icon name="calendar" class="prediction-icon" aria-hidden="true" />
              <span class="prediction-label">{{ tr('health.prediction.7day') }}</span>
            </div>
            <div class="prediction-value-container">
              <span class="prediction-value" :class="getPredictionClasses(prediction.prediction_7d)">
                {{ Math.round(prediction.prediction_7d) }}
              </span>
              <span class="prediction-change" :class="getChangeClasses(prediction.prediction_7d)">
                <Icon :name="getChangeIcon(prediction.prediction_7d)" class="change-icon" aria-hidden="true" />
                {{ formatChange(prediction.prediction_7d) }}
              </span>
            </div>
            <div class="prediction-bar">
              <div
                class="prediction-fill"
                :class="getPredictionBarClasses(prediction.prediction_7d)"
                :style="{ width: `${Math.min(prediction.prediction_7d, 100)}%` }"
              />
            </div>
          </div>

          <!-- 30-Day Prediction -->
          <div class="prediction-card">
            <div class="prediction-header">
              <Icon name="calendar-days" class="prediction-icon" aria-hidden="true" />
              <span class="prediction-label">{{ tr('health.prediction.30day') }}</span>
            </div>
            <div class="prediction-value-container">
              <span class="prediction-value" :class="getPredictionClasses(prediction.prediction_30d)">
                {{ Math.round(prediction.prediction_30d) }}
              </span>
              <span class="prediction-change" :class="getChangeClasses(prediction.prediction_30d)">
                <Icon :name="getChangeIcon(prediction.prediction_30d)" class="change-icon" aria-hidden="true" />
                {{ formatChange(prediction.prediction_30d) }}
              </span>
            </div>
            <div class="prediction-bar">
              <div
                class="prediction-fill"
                :class="getPredictionBarClasses(prediction.prediction_30d)"
                :style="{ width: `${Math.min(prediction.prediction_30d, 100)}%` }"
              />
            </div>
          </div>
        </div>
      </div>

      <!-- Recommendations -->
      <div v-if="recommendations.length > 0" class="recommendations-section">
        <h4 class="section-title">
          <Icon name="light-bulb" class="section-icon" aria-hidden="true" />
          {{ tr('health.prediction.recommendations') }}
        </h4>

        <ul class="recommendations-list" role="list">
          <li
            v-for="(recommendation, index) in recommendations"
            :key="index"
            class="recommendation-item"
            :class="recommendationClasses(recommendation)"
          >
            <div class="recommendation-indicator" :class="recommendationIndicatorClasses(recommendation)" />
            <div class="recommendation-content">
              <div class="recommendation-header">
                <Icon :name="recommendation.icon" class="recommendation-icon" aria-hidden="true" />
                <span class="recommendation-title">{{ tr(recommendation.titleKey) }}</span>
              </div>
              <p class="recommendation-text">{{ tr(recommendation.messageKey) }}</p>
            </div>
          </li>
        </ul>
      </div>

      <!-- Trend Direction -->
      <div class="trend-direction-section">
        <div class="trend-direction-card" :class="trendDirectionClasses">
          <Icon :name="trendDirectionIcon" class="trend-direction-icon" aria-hidden="true" />
          <div class="trend-direction-content">
            <span class="trend-direction-label">{{ tr('health.prediction.overallTrend') }}</span>
            <span class="trend-direction-text">{{ tr(`health.trend.${prediction.trend_direction}`) }}</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Empty State -->
    <div v-else class="empty-state">
      <Icon name="bar-chart" class="empty-icon" aria-hidden="true" />
      <h4 class="empty-title">{{ tr('health.prediction.empty.title') }}</h4>
      <p class="empty-message">{{ tr('health.prediction.empty.message') }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import Icon from '@/components/BaseIcon.vue'
import type { HealthTrendAnalysis } from '@/services/healthApi'

// Props
interface HealthPredictionPanelProps {
  prediction: HealthTrendAnalysis | null
  trendStrength?: 'strong' | 'moderate' | 'weak'
  currentScore?: number
  loading?: boolean
}

const props = withDefaults(defineProps<HealthPredictionPanelProps>(), {
  trendStrength: 'moderate',
  currentScore: 0,
  loading: false
})

// Emits
interface HealthPredictionPanelEmits {
  'recommendation-clicked': [recommendation: Recommendation]
}

const emit = defineEmits<HealthPredictionPanelEmits>()

// Composables
const { tr } = useRoleAwareI18n()

// Recommendation interface
interface Recommendation {
  icon: string
  titleKey: string
  messageKey: string
  priority: 'high' | 'medium' | 'low'
  category: 'action' | 'warning' | 'info'
}

// Computed properties
const strengthPercentage = computed(() => {
  switch (props.trendStrength) {
    case 'strong':
      return 100
    case 'moderate':
      return 60
    case 'weak':
      return 30
    default:
      return 50
  }
})

const strengthIcon = computed(() => {
  switch (props.trendStrength) {
    case 'strong':
      return 'bolt'
    case 'moderate':
      return 'activity'
    case 'weak':
      return 'minus'
    default:
      return 'activity'
  }
})

const strengthBadgeClasses = computed(() => ({
  'strength-strong': props.trendStrength === 'strong',
  'strength-moderate': props.trendStrength === 'moderate',
  'strength-weak': props.trendStrength === 'weak'
}))

const strengthBarClasses = computed(() => ({
  'bar-strong': props.trendStrength === 'strong',
  'bar-moderate': props.trendStrength === 'moderate',
  'bar-weak': props.trendStrength === 'weak'
}))

const trendDirectionIcon = computed(() => {
  if (!props.prediction) return 'minus'
  switch (props.prediction.trend_direction) {
    case 'improving':
      return 'trending-up'
    case 'declining':
      return 'trending-down'
    default:
      return 'minus'
  }
})

const trendDirectionClasses = computed(() => {
  if (!props.prediction) return {}
  return {
    'trend-improving': props.prediction.trend_direction === 'improving',
    'trend-stable': props.prediction.trend_direction === 'stable',
    'trend-declining': props.prediction.trend_direction === 'declining'
  }
})

// Generate recommendations based on prediction data
const recommendations = computed((): Recommendation[] => {
  if (!props.prediction) return []

  const recs: Recommendation[] = []

  // Declining trend recommendations
  if (props.prediction.trend_direction === 'declining') {
    recs.push({
      icon: 'alert-triangle',
      titleKey: 'health.recommendations.declining.title',
      messageKey: 'health.recommendations.declining.message',
      priority: 'high',
      category: 'warning'
    })
  }

  // Low future score recommendations
  if (props.prediction.prediction_30d < 50) {
    recs.push({
      icon: 'exclamation-circle',
      titleKey: 'health.recommendations.lowScore.title',
      messageKey: 'health.recommendations.lowScore.message',
      priority: 'high',
      category: 'action'
    })
  }

  // Improving trend recommendations
  if (props.prediction.trend_direction === 'improving') {
    recs.push({
      icon: 'check-circle',
      titleKey: 'health.recommendations.improving.title',
      messageKey: 'health.recommendations.improving.message',
      priority: 'low',
      category: 'info'
    })
  }

  // Strong trend recommendations
  if (props.trendStrength === 'strong') {
    recs.push({
      icon: 'sparkles',
      titleKey: 'health.recommendations.strongTrend.title',
      messageKey: 'health.recommendations.strongTrend.message',
      priority: 'medium',
      category: 'info'
    })
  }

  return recs
})

// Methods
const getPredictionClasses = (score: number): string => {
  if (score >= 75) return 'prediction-healthy'
  if (score >= 50) return 'prediction-warning'
  return 'prediction-critical'
}

const getPredictionBarClasses = (score: number): string => {
  if (score >= 75) return 'fill-healthy'
  if (score >= 50) return 'fill-warning'
  return 'fill-critical'
}

const getChangeClasses = (predictedScore: number): string => {
  const change = predictedScore - props.currentScore
  if (change > 0) return 'change-positive'
  if (change < 0) return 'change-negative'
  return 'change-neutral'
}

const getChangeIcon = (predictedScore: number): string => {
  const change = predictedScore - props.currentScore
  if (change > 0) return 'arrow-up'
  if (change < 0) return 'arrow-down'
  return 'minus'
}

const formatChange = (predictedScore: number): string => {
  const change = predictedScore - props.currentScore
  if (change === 0) return '0'
  return change > 0 ? `+${Math.round(change)}` : `${Math.round(change)}`
}

const recommendationClasses = (rec: Recommendation): string => {
  return `recommendation-${rec.priority}`
}

const recommendationIndicatorClasses = (rec: Recommendation): string => {
  switch (rec.category) {
    case 'action':
      return 'indicator-action'
    case 'warning':
      return 'indicator-warning'
    case 'info':
      return 'indicator-info'
    default:
      return 'indicator-info'
  }
}
</script>

<style scoped>
.health-prediction-panel {
  @apply bg-white rounded-lg border border-gray-200 shadow-sm overflow-hidden;
}

/* Panel Header */
.panel-header {
  @apply p-6 bg-gradient-to-r from-blue-50 to-purple-50 border-b border-gray-200;
}

.header-content {
  @apply flex items-center space-x-3;
}

.header-icon {
  @apply w-8 h-8 text-purple-600;
}

.header-text {
  @apply flex-1;
}

.panel-title {
  @apply text-xl font-bold text-gray-900 mb-1;
}

.panel-subtitle {
  @apply text-sm text-gray-600;
}

/* Loading State */
.loading-container {
  @apply p-6 space-y-6 animate-pulse;
}

.skeleton-prediction {
  @apply space-y-2;
}

.skeleton-label {
  @apply h-4 w-24 bg-gray-300 rounded;
}

.skeleton-value {
  @apply h-8 w-16 bg-gray-300 rounded;
}

.skeleton-recommendations {
  @apply space-y-3 mt-6;
}

.skeleton-recommendation {
  @apply h-16 bg-gray-200 rounded;
}

/* Prediction Content */
.prediction-content {
  @apply p-6 space-y-6;
}

/* Trend Strength Section */
.trend-strength-section {
  @apply space-y-3 pb-6 border-b border-gray-200;
}

.strength-header {
  @apply flex items-center justify-between;
}

.strength-label {
  @apply text-sm font-semibold text-gray-700;
}

.strength-badge {
  @apply flex items-center space-x-1.5 px-3 py-1 rounded-full text-sm font-medium;
}

.strength-strong {
  @apply bg-green-100 text-green-800;
}

.strength-moderate {
  @apply bg-yellow-100 text-yellow-800;
}

.strength-weak {
  @apply bg-gray-100 text-gray-800;
}

.strength-icon {
  @apply w-4 h-4;
}

.strength-progress {
  @apply w-full h-2 bg-gray-200 rounded-full overflow-hidden;
}

.strength-bar {
  @apply h-full transition-all duration-500 ease-out;
}

.bar-strong {
  @apply bg-green-500;
}

.bar-moderate {
  @apply bg-yellow-500;
}

.bar-weak {
  @apply bg-gray-400;
}

.strength-description {
  @apply text-sm text-gray-600;
}

/* Predictions Section */
.predictions-section {
  @apply space-y-4;
}

.section-title {
  @apply flex items-center space-x-2 text-sm font-semibold text-gray-700 uppercase tracking-wider;
}

.section-icon {
  @apply w-4 h-4;
}

.predictions-grid {
  @apply grid grid-cols-1 md:grid-cols-2 gap-4;
}

.prediction-card {
  @apply p-4 bg-gray-50 rounded-lg border border-gray-200;
}

.prediction-header {
  @apply flex items-center space-x-2 mb-3;
}

.prediction-icon {
  @apply w-5 h-5 text-gray-600;
}

.prediction-label {
  @apply text-sm font-medium text-gray-700;
}

.prediction-value-container {
  @apply flex items-baseline space-x-3 mb-2;
}

.prediction-value {
  @apply text-3xl font-bold;
}

.prediction-healthy {
  @apply text-green-600;
}

.prediction-warning {
  @apply text-yellow-600;
}

.prediction-critical {
  @apply text-red-600;
}

.prediction-change {
  @apply flex items-center space-x-1 text-sm font-medium;
}

.change-positive {
  @apply text-green-600;
}

.change-negative {
  @apply text-red-600;
}

.change-neutral {
  @apply text-gray-600;
}

.change-icon {
  @apply w-3 h-3;
}

.prediction-bar {
  @apply w-full h-2 bg-gray-200 rounded-full overflow-hidden;
}

.prediction-fill {
  @apply h-full transition-all duration-500 ease-out;
}

.fill-healthy {
  @apply bg-green-500;
}

.fill-warning {
  @apply bg-yellow-500;
}

.fill-critical {
  @apply bg-red-500;
}

/* Recommendations Section */
.recommendations-section {
  @apply space-y-4;
}

.recommendations-list {
  @apply space-y-3;
}

.recommendation-item {
  @apply flex items-start space-x-3 p-4 rounded-lg border;
}

.recommendation-high {
  @apply bg-red-50 border-red-200;
}

.recommendation-medium {
  @apply bg-yellow-50 border-yellow-200;
}

.recommendation-low {
  @apply bg-blue-50 border-blue-200;
}

.recommendation-indicator {
  @apply w-1 h-full rounded-full;
}

.indicator-action {
  @apply bg-red-500;
}

.indicator-warning {
  @apply bg-yellow-500;
}

.indicator-info {
  @apply bg-blue-500;
}

.recommendation-content {
  @apply flex-1 space-y-1;
}

.recommendation-header {
  @apply flex items-center space-x-2;
}

.recommendation-icon {
  @apply w-5 h-5 text-gray-700;
}

.recommendation-title {
  @apply font-semibold text-gray-900;
}

.recommendation-text {
  @apply text-sm text-gray-700;
}

/* Trend Direction Section */
.trend-direction-section {
  @apply pt-6 border-t border-gray-200;
}

.trend-direction-card {
  @apply flex items-center space-x-4 p-4 rounded-lg;
}

.trend-improving {
  @apply bg-green-50 border-2 border-green-200;
}

.trend-stable {
  @apply bg-gray-50 border-2 border-gray-200;
}

.trend-declining {
  @apply bg-red-50 border-2 border-red-200;
}

.trend-direction-icon {
  @apply w-8 h-8;
}

.trend-improving .trend-direction-icon {
  @apply text-green-600;
}

.trend-stable .trend-direction-icon {
  @apply text-gray-600;
}

.trend-declining .trend-direction-icon {
  @apply text-red-600;
}

.trend-direction-content {
  @apply flex flex-col;
}

.trend-direction-label {
  @apply text-sm font-medium text-gray-600;
}

.trend-direction-text {
  @apply text-lg font-bold;
}

.trend-improving .trend-direction-text {
  @apply text-green-700;
}

.trend-stable .trend-direction-text {
  @apply text-gray-700;
}

.trend-declining .trend-direction-text {
  @apply text-red-700;
}

/* Empty State */
.empty-state {
  @apply flex flex-col items-center justify-center py-12 text-center;
}

.empty-icon {
  @apply w-16 h-16 text-gray-400 mb-4;
}

.empty-title {
  @apply text-lg font-semibold text-gray-900 mb-2;
}

.empty-message {
  @apply text-gray-600;
}

/* Responsive Adjustments */
@media (max-width: 640px) {
  .predictions-grid {
    @apply grid-cols-1;
  }

  .prediction-value {
    @apply text-2xl;
  }
}

/* Accessibility */
@media (prefers-reduced-motion: reduce) {
  .strength-bar,
  .prediction-fill {
    @apply transition-none;
  }
}

@media (prefers-contrast: high) {
  .health-prediction-panel {
    @apply border-2 border-black;
  }

  .recommendation-item {
    @apply border-2;
  }
}
</style>
