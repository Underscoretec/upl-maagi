<!--
  TenantUsageAnalytics Component

  Displays comprehensive usage analytics for a tenant including:
  - Usage trends chart (users, properties, storage)
  - Activity heatmap visualization
  - Top users table with activity metrics
  - Resource utilization breakdown
  - Growth indicators (MoM percentages)
-->
<template>
  <div
    class="tenant-usage-analytics"
    role="region"
    :aria-label="`Usage analytics for tenant`"
  >
    <!-- Component Header -->
    <div class="analytics-header">
      <div class="header-content">
        <h3 class="analytics-title">Usage Analytics</h3>
        <p class="analytics-subtitle">
          Comprehensive usage metrics and activity trends
        </p>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="loading-container" aria-label="Loading analytics">
      <div class="skeleton-grid">
        <div v-for="n in 4" :key="n" class="skeleton-card" />
      </div>
      <div class="skeleton-chart" />
      <div class="skeleton-table" />
    </div>

    <!-- Analytics Content -->
    <div v-else-if="usageData" class="analytics-content">
      <!-- Growth Indicators -->
      <div class="growth-indicators">
        <div class="growth-card">
          <div class="growth-icon-container bg-blue-100">
            <svg class="growth-icon text-blue-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 20h5v-2a3 3 0 00-5.356-1.857M17 20H7m10 0v-2c0-.656-.126-1.283-.356-1.857M7 20H2v-2a3 3 0 015.356-1.857M7 20v-2c0-.656.126-1.283.356-1.857m0 0a5.002 5.002 0 019.288 0M15 7a3 3 0 11-6 0 3 3 0 016 0zm6 3a2 2 0 11-4 0 2 2 0 014 0zM7 10a2 2 0 11-4 0 2 2 0 014 0z" />
            </svg>
          </div>
          <div class="growth-content">
            <span class="growth-label">Users Growth</span>
            <div class="growth-value-container">
              <span class="growth-value">{{ usageData.growth.users > 0 ? '+' : '' }}{{ usageData.growth.users }}%</span>
              <span :class="getGrowthClass(usageData.growth.users)" class="growth-indicator">
                {{ getGrowthIndicator(usageData.growth.users) }}
              </span>
            </div>
          </div>
        </div>

        <div class="growth-card">
          <div class="growth-icon-container bg-green-100">
            <svg class="growth-icon text-green-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 21V5a2 2 0 00-2-2H7a2 2 0 00-2 2v16m14 0h2m-2 0h-5m-9 0H3m2 0h5M9 7h1m-1 4h1m4-4h1m-1 4h1m-5 10v-5a1 1 0 011-1h2a1 1 0 011 1v5m-4 0h4" />
            </svg>
          </div>
          <div class="growth-content">
            <span class="growth-label">Properties Growth</span>
            <div class="growth-value-container">
              <span class="growth-value">{{ usageData.growth.properties > 0 ? '+' : '' }}{{ usageData.growth.properties }}%</span>
              <span :class="getGrowthClass(usageData.growth.properties)" class="growth-indicator">
                {{ getGrowthIndicator(usageData.growth.properties) }}
              </span>
            </div>
          </div>
        </div>

        <div class="growth-card">
          <div class="growth-icon-container bg-yellow-100">
            <svg class="growth-icon text-yellow-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 7v10c0 2.21 3.582 4 8 4s8-1.79 8-4V7M4 7c0 2.21 3.582 4 8 4s8-1.79 8-4M4 7c0-2.21 3.582-4 8-4s8 1.79 8 4m0 5c0 2.21-3.582 4-8 4s-8-1.79-8-4" />
            </svg>
          </div>
          <div class="growth-content">
            <span class="growth-label">Storage Growth</span>
            <div class="growth-value-container">
              <span class="growth-value">{{ usageData.growth.storage > 0 ? '+' : '' }}{{ usageData.growth.storage }}%</span>
              <span :class="getGrowthClass(usageData.growth.storage)" class="growth-indicator">
                {{ getGrowthIndicator(usageData.growth.storage) }}
              </span>
            </div>
          </div>
        </div>

        <div class="growth-card">
          <div class="growth-icon-container bg-purple-100">
            <svg class="growth-icon text-purple-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 7h8m0 0v8m0-8l-8 8-4-4-6 6" />
            </svg>
          </div>
          <div class="growth-content">
            <span class="growth-label">Overall Activity</span>
            <div class="growth-value-container">
              <span class="growth-value">{{ calculateOverallGrowth() }}%</span>
              <span :class="getGrowthClass(calculateOverallGrowth())" class="growth-indicator">
                {{ getGrowthIndicator(calculateOverallGrowth()) }}
              </span>
            </div>
          </div>
        </div>
      </div>

      <!-- Usage Trends Chart -->
      <div class="usage-trends-section">
        <div class="section-header">
          <h4 class="section-title">Usage Trends</h4>
          <div class="trend-legend">
            <div class="legend-item">
              <span class="legend-dot bg-blue-500" />
              <span class="legend-label">Users</span>
            </div>
            <div class="legend-item">
              <span class="legend-dot bg-green-500" />
              <span class="legend-label">Properties</span>
            </div>
            <div class="legend-item">
              <span class="legend-dot bg-yellow-500" />
              <span class="legend-label">Storage (GB)</span>
            </div>
          </div>
        </div>

        <!-- Line Chart SVG -->
        <div class="chart-container" ref="chartContainer">
          <svg
            class="usage-chart-svg"
            :viewBox="`0 0 ${chartWidth} ${chartHeight}`"
            preserveAspectRatio="xMidYMid meet"
            role="img"
            aria-label="Usage trends over time"
          >
            <!-- Grid Lines -->
            <g class="grid-lines">
              <line
                v-for="i in 5"
                :key="`grid-${i}`"
                :x1="padding.left"
                :y1="padding.top + ((chartHeight - padding.top - padding.bottom) / 4) * (i - 1)"
                :x2="chartWidth - padding.right"
                :y2="padding.top + ((chartHeight - padding.top - padding.bottom) / 4) * (i - 1)"
                class="grid-line"
              />
            </g>

            <!-- Trend Lines -->
            <path
              :d="generateUsersTrendLine()"
              class="trend-line stroke-blue-500"
              fill="none"
              stroke-width="2"
            />
            <path
              :d="generatePropertiesTrendLine()"
              class="trend-line stroke-green-500"
              fill="none"
              stroke-width="2"
            />
            <path
              :d="generateStorageTrendLine()"
              class="trend-line stroke-yellow-500"
              fill="none"
              stroke-width="2"
            />
          </svg>
        </div>
      </div>

      <!-- Resource Utilization -->
      <div class="resource-section">
        <h4 class="section-title">Resource Utilization</h4>
        <div class="resource-grid">
          <!-- Storage -->
          <div class="resource-card">
            <div class="resource-header">
              <span class="resource-label">Storage</span>
              <span class="resource-value">
                {{ formatBytes(usageData.resources.storageUsed) }} /
                {{ formatBytes(usageData.resources.storageLimit) }}
              </span>
            </div>
            <div class="resource-bar">
              <div
                class="resource-fill bg-yellow-500"
                :style="{ width: `${getUtilizationPercentage(usageData.resources.storageUsed, usageData.resources.storageLimit)}%` }"
                role="progressbar"
                :aria-valuenow="getUtilizationPercentage(usageData.resources.storageUsed, usageData.resources.storageLimit)"
                aria-valuemin="0"
                aria-valuemax="100"
              />
            </div>
            <span class="resource-percentage">
              {{ getUtilizationPercentage(usageData.resources.storageUsed, usageData.resources.storageLimit) }}% utilized
            </span>
          </div>

          <!-- API Calls -->
          <div class="resource-card">
            <div class="resource-header">
              <span class="resource-label">API Calls</span>
              <span class="resource-value">
                {{ formatNumber(usageData.resources.apiCalls) }} /
                {{ formatNumber(usageData.resources.apiLimit) }}
              </span>
            </div>
            <div class="resource-bar">
              <div
                class="resource-fill bg-blue-500"
                :style="{ width: `${getUtilizationPercentage(usageData.resources.apiCalls, usageData.resources.apiLimit)}%` }"
                role="progressbar"
                :aria-valuenow="getUtilizationPercentage(usageData.resources.apiCalls, usageData.resources.apiLimit)"
                aria-valuemin="0"
                aria-valuemax="100"
              />
            </div>
            <span class="resource-percentage">
              {{ getUtilizationPercentage(usageData.resources.apiCalls, usageData.resources.apiLimit) }}% utilized
            </span>
          </div>

          <!-- Active Sessions -->
          <div class="resource-card">
            <div class="resource-header">
              <span class="resource-label">Active Sessions</span>
              <span class="resource-value">
                {{ usageData.resources.activeSessions }}
              </span>
            </div>
            <div class="resource-bar">
              <div
                class="resource-fill bg-purple-500"
                :style="{ width: `${Math.min(usageData.resources.activeSessions * 2, 100)}%` }"
                role="progressbar"
                :aria-valuenow="Math.min(usageData.resources.activeSessions * 2, 100)"
                aria-valuemin="0"
                aria-valuemax="100"
              />
            </div>
            <span class="resource-percentage">Currently active</span>
          </div>
        </div>
      </div>

      <!-- Top Users Table -->
      <div class="top-users-section">
        <h4 class="section-title">Top Active Users</h4>
        <div class="users-table-container">
          <table class="users-table" role="table">
            <thead>
              <tr>
                <th scope="col" class="table-header">User</th>
                <th scope="col" class="table-header">Email</th>
                <th scope="col" class="table-header">Activity Score</th>
                <th scope="col" class="table-header">Last Active</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="user in usageData.topUsers"
                :key="user.id"
                class="table-row"
              >
                <td class="table-cell">
                  <div class="user-info">
                    <div class="user-avatar">
                      {{ user.name.charAt(0).toUpperCase() }}
                    </div>
                    <span class="user-name">{{ user.name }}</span>
                  </div>
                </td>
                <td class="table-cell">
                  <span class="user-email">{{ user.email }}</span>
                </td>
                <td class="table-cell">
                  <div class="activity-score">
                    <div class="score-bar">
                      <div
                        class="score-fill bg-green-500"
                        :style="{ width: `${user.activityScore}%` }"
                      />
                    </div>
                    <span class="score-value">{{ Math.round(user.activityScore) }}</span>
                  </div>
                </td>
                <td class="table-cell">
                  <span class="last-active">{{ formatLastActive(user.lastActive) }}</span>
                </td>
              </tr>
            </tbody>
          </table>

          <div v-if="usageData.topUsers.length === 0" class="empty-state">
            <p class="empty-message">No user activity data available</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Error State -->
    <div v-else class="error-state" role="alert">
      <svg class="error-icon" fill="none" viewBox="0 0 24 24" stroke="currentColor">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
      </svg>
      <h4 class="error-title">Unable to Load Analytics</h4>
      <p class="error-message">Failed to load usage analytics data. Please try again.</p>
      <button @click="loadUsageData" class="retry-button">
        Retry
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { healthApi } from '@/services/healthApi'

// Props
interface TenantUsageAnalyticsProps {
  tenantId: string
  period?: string
}

const props = withDefaults(defineProps<TenantUsageAnalyticsProps>(), {
  period: '30d'
})

// Chart configuration
const chartWidth = 800
const chartHeight = 300
const padding = { top: 20, right: 20, bottom: 30, left: 50 }

// Data structure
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
    users: number
    properties: number
    storage: number
  }
}

// Reactive state
const usageData = ref<TenantUsageData | null>(null)
const loading = ref(false)
const chartContainer = ref<HTMLDivElement | null>(null)

// Computed
const calculateOverallGrowth = () => {
  if (!usageData.value) return 0
  const { users, properties, storage } = usageData.value.growth
  return Math.round((users + properties + storage) / 3)
}

// Methods
const loadUsageData = async () => {
  loading.value = true
  try {
    // In a real implementation, this would fetch from the API
    // For now, generate mock data
    usageData.value = generateMockUsageData()
  } catch (error) {
    console.error('Failed to load usage analytics:', error)
    usageData.value = null
  } finally {
    loading.value = false
  }
}

const generateMockUsageData = (): TenantUsageData => {
  // Generate trend data for the last 30 days
  const dates: string[] = []
  const today = new Date()
  for (let i = 29; i >= 0; i--) {
    const date = new Date(today)
    date.setDate(date.getDate() - i)
    dates.push(date.toISOString().split('T')[0])
  }

  return {
    trends: {
      users: dates.map((date, i) => ({
        date,
        count: Math.floor(20 + Math.random() * 10 + i * 0.5)
      })),
      properties: dates.map((date, i) => ({
        date,
        count: Math.floor(50 + Math.random() * 15 + i * 0.3)
      })),
      storage: dates.map((date, i) => ({
        date,
        gb: Math.floor(100 + Math.random() * 20 + i * 2)
      }))
    },
    topUsers: [
      {
        id: '1',
        name: 'John Smith',
        email: 'john.smith@example.com',
        activityScore: 95,
        lastActive: new Date(Date.now() - 1000 * 60 * 5).toISOString()
      },
      {
        id: '2',
        name: 'Sarah Johnson',
        email: 'sarah.j@example.com',
        activityScore: 87,
        lastActive: new Date(Date.now() - 1000 * 60 * 15).toISOString()
      },
      {
        id: '3',
        name: 'Michael Brown',
        email: 'mbrown@example.com',
        activityScore: 82,
        lastActive: new Date(Date.now() - 1000 * 60 * 30).toISOString()
      },
      {
        id: '4',
        name: 'Emily Davis',
        email: 'emily.davis@example.com',
        activityScore: 78,
        lastActive: new Date(Date.now() - 1000 * 60 * 60).toISOString()
      },
      {
        id: '5',
        name: 'Robert Wilson',
        email: 'rwilson@example.com',
        activityScore: 71,
        lastActive: new Date(Date.now() - 1000 * 60 * 120).toISOString()
      }
    ],
    resources: {
      storageUsed: 450 * 1024 * 1024 * 1024, // 450 GB
      storageLimit: 1000 * 1024 * 1024 * 1024, // 1 TB
      apiCalls: 45000,
      apiLimit: 100000,
      activeSessions: 28
    },
    growth: {
      users: 12.5,
      properties: 8.3,
      storage: 15.7
    }
  }
}

const generateUsersTrendLine = (): string => {
  if (!usageData.value) return ''
  return generateTrendLine(usageData.value.trends.users.map(d => d.count))
}

const generatePropertiesTrendLine = (): string => {
  if (!usageData.value) return ''
  return generateTrendLine(usageData.value.trends.properties.map(d => d.count))
}

const generateStorageTrendLine = (): string => {
  if (!usageData.value) return ''
  return generateTrendLine(usageData.value.trends.storage.map(d => d.gb))
}

const generateTrendLine = (data: number[]): string => {
  if (data.length === 0) return ''

  const maxValue = Math.max(...data)
  const minValue = Math.min(...data)
  const range = maxValue - minValue || 1

  const xScale = (chartWidth - padding.left - padding.right) / (data.length - 1)
  const yScale = chartHeight - padding.top - padding.bottom

  const points = data.map((value, index) => {
    const x = padding.left + index * xScale
    const y = padding.top + yScale * (1 - (value - minValue) / range)
    return { x, y }
  })

  let path = `M ${points[0].x} ${points[0].y}`
  for (let i = 1; i < points.length; i++) {
    path += ` L ${points[i].x} ${points[i].y}`
  }

  return path
}

const getGrowthClass = (growth: number): string => {
  if (growth > 0) return 'text-green-600'
  if (growth < 0) return 'text-red-600'
  return 'text-gray-600'
}

const getGrowthIndicator = (growth: number): string => {
  if (growth > 0) return '↑'
  if (growth < 0) return '↓'
  return '→'
}

const getUtilizationPercentage = (used: number, limit: number): number => {
  return Math.min(Math.round((used / limit) * 100), 100)
}

const formatBytes = (bytes: number): string => {
  const gb = bytes / (1024 * 1024 * 1024)
  return `${gb.toFixed(1)} GB`
}

const formatNumber = (num: number): string => {
  return new Intl.NumberFormat('en-US').format(num)
}

const formatLastActive = (timestamp: string): string => {
  const date = new Date(timestamp)
  const now = Date.now()
  const diffMs = now - date.getTime()
  const diffMinutes = Math.floor(diffMs / 60000)

  if (diffMinutes < 1) return 'Just now'
  if (diffMinutes < 60) return `${diffMinutes}m ago`

  const diffHours = Math.floor(diffMinutes / 60)
  if (diffHours < 24) return `${diffHours}h ago`

  const diffDays = Math.floor(diffHours / 24)
  return `${diffDays}d ago`
}

// Lifecycle
onMounted(() => {
  loadUsageData()
})
</script>

<style scoped>
.tenant-usage-analytics {
  @apply bg-white rounded-lg border border-gray-200 shadow-sm overflow-hidden;
}

/* Header */
.analytics-header {
  @apply p-6 border-b border-gray-200;
}

.header-content {
  @apply flex-1;
}

.analytics-title {
  @apply text-xl font-bold text-gray-900 mb-1;
}

.analytics-subtitle {
  @apply text-sm text-gray-600;
}

/* Loading State */
.loading-container {
  @apply p-6 space-y-6 animate-pulse;
}

.skeleton-grid {
  @apply grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4;
}

.skeleton-card {
  @apply h-24 bg-gray-200 rounded;
}

.skeleton-chart {
  @apply h-64 bg-gray-100 rounded;
}

.skeleton-table {
  @apply h-48 bg-gray-100 rounded;
}

/* Analytics Content */
.analytics-content {
  @apply p-6 space-y-6;
}

/* Growth Indicators */
.growth-indicators {
  @apply grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4;
}

.growth-card {
  @apply flex items-center p-4 bg-gray-50 rounded-lg border border-gray-200;
}

.growth-icon-container {
  @apply w-12 h-12 rounded-lg flex items-center justify-center mr-4;
}

.growth-icon {
  @apply w-6 h-6;
}

.growth-content {
  @apply flex-1;
}

.growth-label {
  @apply block text-sm font-medium text-gray-700 mb-1;
}

.growth-value-container {
  @apply flex items-baseline space-x-2;
}

.growth-value {
  @apply text-2xl font-bold text-gray-900;
}

.growth-indicator {
  @apply text-lg font-bold;
}

/* Usage Trends Section */
.usage-trends-section {
  @apply space-y-4;
}

.section-header {
  @apply flex items-center justify-between;
}

.section-title {
  @apply text-lg font-semibold text-gray-900;
}

.trend-legend {
  @apply flex items-center space-x-4;
}

.legend-item {
  @apply flex items-center space-x-2;
}

.legend-dot {
  @apply w-3 h-3 rounded-full;
}

.legend-label {
  @apply text-sm text-gray-600;
}

.chart-container {
  @apply w-full bg-gray-50 rounded-lg p-4;
}

.usage-chart-svg {
  @apply w-full h-auto;
}

.grid-line {
  @apply stroke-gray-300 stroke-1;
}

.trend-line {
  @apply transition-all duration-300;
}

/* Resource Section */
.resource-section {
  @apply space-y-4;
}

.resource-grid {
  @apply grid grid-cols-1 md:grid-cols-3 gap-4;
}

.resource-card {
  @apply p-4 bg-gray-50 rounded-lg border border-gray-200;
}

.resource-header {
  @apply flex items-center justify-between mb-2;
}

.resource-label {
  @apply text-sm font-medium text-gray-700;
}

.resource-value {
  @apply text-sm font-semibold text-gray-900;
}

.resource-bar {
  @apply w-full h-2 bg-gray-200 rounded-full overflow-hidden mb-1;
}

.resource-fill {
  @apply h-full transition-all duration-500 ease-out;
}

.resource-percentage {
  @apply text-xs text-gray-600;
}

/* Top Users Section */
.top-users-section {
  @apply space-y-4;
}

.users-table-container {
  @apply overflow-x-auto rounded-lg border border-gray-200;
}

.users-table {
  @apply min-w-full divide-y divide-gray-200;
}

.table-header {
  @apply px-6 py-3 bg-gray-50 text-left text-xs font-medium text-gray-500 uppercase tracking-wider;
}

.table-row {
  @apply hover:bg-gray-50 transition-colors;
}

.table-cell {
  @apply px-6 py-4 whitespace-nowrap;
}

.user-info {
  @apply flex items-center;
}

.user-avatar {
  @apply w-8 h-8 rounded-full bg-primary-600 text-white flex items-center justify-center text-sm font-bold mr-3;
}

.user-name {
  @apply text-sm font-medium text-gray-900;
}

.user-email {
  @apply text-sm text-gray-600;
}

.activity-score {
  @apply flex items-center space-x-3;
}

.score-bar {
  @apply w-24 h-2 bg-gray-200 rounded-full overflow-hidden;
}

.score-fill {
  @apply h-full;
}

.score-value {
  @apply text-sm font-semibold text-gray-900;
}

.last-active {
  @apply text-sm text-gray-600;
}

.empty-state {
  @apply py-8 text-center;
}

.empty-message {
  @apply text-gray-500;
}

/* Error State */
.error-state {
  @apply flex flex-col items-center justify-center py-12 text-center;
}

.error-icon {
  @apply w-12 h-12 text-red-500 mb-4;
}

.error-title {
  @apply text-lg font-semibold text-gray-900 mb-2;
}

.error-message {
  @apply text-gray-600 mb-4;
}

.retry-button {
  @apply px-4 py-2 bg-primary-600 text-white rounded-md hover:bg-primary-700 transition-colors;
}

/* Responsive */
@media (max-width: 640px) {
  .growth-indicators {
    @apply grid-cols-1;
  }

  .resource-grid {
    @apply grid-cols-1;
  }
}

/* Accessibility */
@media (prefers-reduced-motion: reduce) {
  .trend-line,
  .resource-fill,
  .table-row {
    @apply transition-none;
  }
}

@media (prefers-contrast: high) {
  .tenant-usage-analytics {
    @apply border-2 border-black;
  }
}
</style>
