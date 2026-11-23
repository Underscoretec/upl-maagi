<template>
  <div class="min-h-screen bg-gray-50">
    <!-- Header -->
    <div class="bg-white shadow-sm border-b border-gray-200">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="flex justify-between items-center py-6">
          <div>
            <h1 class="text-2xl font-bold text-gray-900">Platform Intelligence Dashboard</h1>
            <p class="mt-1 text-sm text-gray-600">
              Advanced platform analytics, service health monitoring, and optimization insights
            </p>
          </div>
          <div class="flex items-center space-x-4">
            <div v-if="lastUpdated" class="text-xs text-gray-500">
              Last updated: {{ formatTime(lastUpdated.toISOString()) }}
            </div>
            <button
              @click="refreshData"
              class="inline-flex items-center px-4 py-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 transition-colors duration-200"
              :disabled="loading"
            >
              <ArrowPathIcon class="h-4 w-4 mr-2" :class="{ 'animate-spin': loading }" />
              Refresh
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Main Content -->
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <!-- Service Health Indicators -->
      <div class="mb-8">
        <h2 class="text-lg font-semibold text-gray-900 mb-4">Service Health Indicators</h2>
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
          <div
            v-for="service in serviceHealth"
            :key="service.name"
            class="bg-white rounded-lg shadow-md p-4 hover:shadow-lg transition-shadow duration-300"
          >
            <div class="flex items-center justify-between mb-3">
              <div class="flex items-center space-x-2">
                <component
                  :is="getServiceIcon(service.name)"
                  class="h-5 w-5"
                  :class="getServiceIconColor(service.status)"
                />
                <h3 class="text-sm font-semibold text-gray-900">{{ service.name }}</h3>
              </div>
              <span
                class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium"
                :class="getHealthStatusClass(service.status)"
              >
                {{ service.status }}
              </span>
            </div>
            <div class="space-y-2">
              <div class="flex justify-between text-xs">
                <span class="text-gray-600">{{ service.metrics.primary.label }}:</span>
                <span class="font-semibold text-gray-900">
                  {{ service.metrics.primary.value }}{{ service.metrics.primary.unit }}
                </span>
              </div>
              <div class="flex justify-between text-xs">
                <span class="text-gray-600">{{ service.metrics.secondary.label }}:</span>
                <span class="font-semibold text-gray-900">
                  {{ service.metrics.secondary.value }}{{ service.metrics.secondary.unit }}
                </span>
              </div>
              <div class="flex justify-between text-xs">
                <span class="text-gray-600">{{ service.metrics.tertiary.label }}:</span>
                <span class="font-semibold text-gray-900">
                  {{ service.metrics.tertiary.value }}{{ service.metrics.tertiary.unit }}
                </span>
              </div>
              <div class="flex items-center justify-between pt-2 border-t border-gray-100">
                <div class="flex items-center text-xs text-gray-500">
                  <component :is="getTrendIcon(service.trend)" class="h-3 w-3 mr-1" />
                  {{ service.uptime }}% uptime
                </div>
                <button
                  class="text-xs text-blue-600 hover:text-blue-800 font-medium transition-colors duration-200 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-1 rounded px-1"
                  @click="viewServiceDetails(service.name)"
                >
                  Details
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Cost Analytics & Optimization Grid -->
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-6 mb-8">
        <!-- Cost Analytics (2/3) -->
        <div class="lg:col-span-2 bg-white shadow-md rounded-lg transition-shadow duration-300 hover:shadow-lg">
          <div class="px-6 py-5 border-b border-gray-200">
            <h3 class="text-lg leading-6 font-medium text-gray-900">Monthly Cost Analytics</h3>
          </div>
          <div class="p-6">
            <div class="mb-6">
              <div class="flex items-center justify-between mb-4">
                <div>
                  <p class="text-sm text-gray-600">Total Monthly Cost</p>
                  <p class="text-3xl font-bold text-gray-900">${totalMonthlyCost.toLocaleString()}</p>
                </div>
                <div class="text-right">
                  <div class="flex items-center space-x-1">
                    <component
                      :is="costTrend >= 0 ? ArrowTrendingUpIcon : ArrowTrendingDownIcon"
                      :class="costTrend >= 0 ? 'text-red-500' : 'text-green-500'"
                      class="h-5 w-5"
                    />
                    <span
                      :class="costTrend >= 0 ? 'text-red-600' : 'text-green-600'"
                      class="text-sm font-semibold"
                    >
                      {{ Math.abs(costTrend) }}%
                    </span>
                  </div>
                  <p class="text-xs text-gray-500">vs last month</p>
                </div>
              </div>

              <!-- Cost Breakdown Chart -->
              <div class="space-y-3">
                <div
                  v-for="cost in costBreakdown"
                  :key="cost.category"
                  class="relative"
                >
                  <div class="flex items-center justify-between mb-1">
                    <span class="text-sm text-gray-700">{{ cost.category }}</span>
                    <div class="flex items-center space-x-2">
                      <span class="text-sm font-semibold text-gray-900">
                        ${{ cost.amount.toLocaleString() }}
                      </span>
                      <span class="text-xs text-gray-500">{{ cost.percentage }}%</span>
                    </div>
                  </div>
                  <div class="w-full bg-gray-200 rounded-full h-2">
                    <div
                      class="bg-blue-600 h-2 rounded-full transition-all duration-300"
                      :style="{ width: `${cost.percentage}%` }"
                    ></div>
                  </div>
                </div>
              </div>
            </div>

            <div class="grid grid-cols-2 gap-4 pt-4 border-t border-gray-200">
              <div class="bg-blue-50 rounded-lg p-3">
                <p class="text-xs text-gray-600">Cost per Tenant</p>
                <p class="text-xl font-bold text-gray-900">${costPerTenant}</p>
              </div>
              <div class="bg-purple-50 rounded-lg p-3">
                <p class="text-xs text-gray-600">Cost per Active User</p>
                <p class="text-xl font-bold text-gray-900">${costPerUser}</p>
              </div>
            </div>
          </div>
        </div>

        <!-- Optimization Recommendations (1/3) -->
        <div class="bg-gradient-to-br from-green-500 to-green-600 rounded-lg shadow-lg overflow-hidden">
          <div class="p-6 text-white">
            <div class="flex items-center justify-between mb-4">
              <div>
                <p class="text-sm opacity-90 uppercase tracking-wide">Potential Savings</p>
                <p class="text-4xl font-bold mt-1">$450</p>
                <p class="text-xs opacity-90">per month</p>
              </div>
              <CurrencyDollarIcon class="h-16 w-16 opacity-80" />
            </div>
            <div class="space-y-2 mt-4">
              <div class="flex items-center justify-between text-sm">
                <span class="opacity-90">Opportunities:</span>
                <span class="font-semibold">{{ optimizationOpportunities.length }}</span>
              </div>
              <div class="flex items-center justify-between text-sm">
                <span class="opacity-90">High Priority:</span>
                <span class="font-semibold">
                  {{ optimizationOpportunities.filter(o => o.priority === 'high').length }}
                </span>
              </div>
            </div>
            <button
              @click="showOptimizations = !showOptimizations"
              class="mt-4 w-full bg-white bg-opacity-20 hover:bg-opacity-30 text-white font-medium py-2 px-4 rounded-md transition-all duration-200 focus:outline-none focus:ring-2 focus:ring-white focus:ring-offset-2 focus:ring-offset-green-600"
            >
              {{ showOptimizations ? 'Hide' : 'View' }} Recommendations
            </button>
          </div>
        </div>
      </div>

      <!-- Resource Optimization Insights (Expandable) -->
      <div v-if="showOptimizations" class="bg-white shadow-md rounded-lg mb-8 transition-shadow duration-300 hover:shadow-lg">
        <div class="px-6 py-5 border-b border-gray-200">
          <h3 class="text-lg leading-6 font-medium text-gray-900">Resource Optimization Insights</h3>
        </div>
        <div class="p-6">
          <div class="space-y-4">
            <div
              v-for="opportunity in optimizationOpportunities"
              :key="opportunity.id"
              class="border-l-4 pl-4"
              :class="getPriorityBorderClass(opportunity.priority)"
            >
              <div class="flex items-start justify-between">
                <div class="flex-1">
                  <div class="flex items-center space-x-2 mb-1">
                    <span
                      class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium"
                      :class="getPriorityBadgeClass(opportunity.priority)"
                    >
                      {{ opportunity.priority.toUpperCase() }}
                    </span>
                    <h4 class="text-sm font-semibold text-gray-900">{{ opportunity.title }}</h4>
                  </div>
                  <p class="text-sm text-gray-600 mb-2">{{ opportunity.description }}</p>
                  <div class="flex items-center space-x-4 text-xs text-gray-500">
                    <span>
                      Impact: <span class="font-medium text-gray-700">{{ opportunity.impact }}</span>
                    </span>
                    <span>
                      Estimated Savings:
                      <span class="font-medium text-green-600">
                        {{ opportunity.estimatedSavings.type === 'cost' ? '$' : '' }}{{ opportunity.estimatedSavings.amount }}{{ opportunity.estimatedSavings.type === 'time' ? ' hours' : '/mo' }}
                      </span>
                    </span>
                  </div>
                </div>
                <div class="flex flex-col space-y-1 ml-4">
                  <button class="text-xs text-blue-600 hover:text-blue-800 font-medium">
                    Implement
                  </button>
                  <button class="text-xs text-gray-600 hover:text-gray-800 font-medium">
                    Review
                  </button>
                  <button class="text-xs text-red-600 hover:text-red-800 font-medium">
                    Dismiss
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Capacity Planning Dashboard -->
      <div class="bg-white shadow-md rounded-lg mb-8 transition-shadow duration-300 hover:shadow-lg">
        <div class="px-6 py-5 border-b border-gray-200">
          <h3 class="text-lg leading-6 font-medium text-gray-900">Capacity Planning & Projections</h3>
        </div>
        <div class="p-6">
          <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            <div
              v-for="projection in capacityProjections"
              :key="projection.metric"
              class="bg-gray-50 rounded-lg p-4"
            >
              <h4 class="text-sm font-semibold text-gray-900 mb-3">{{ projection.metric }}</h4>
              <div class="space-y-2">
                <div class="flex justify-between text-sm">
                  <span class="text-gray-600">Current:</span>
                  <span class="font-semibold text-gray-900">
                    {{ projection.current }}{{ projection.unit }}
                  </span>
                </div>
                <div class="flex justify-between text-sm">
                  <span class="text-gray-600">3 months:</span>
                  <span class="font-semibold text-blue-600">
                    {{ projection.projected3m }}{{ projection.unit }}
                  </span>
                </div>
                <div class="flex justify-between text-sm">
                  <span class="text-gray-600">6 months:</span>
                  <span class="font-semibold text-purple-600">
                    {{ projection.projected6m }}{{ projection.unit }}
                  </span>
                </div>
                <div class="flex justify-between text-sm">
                  <span class="text-gray-600">12 months:</span>
                  <span class="font-semibold text-orange-600">
                    {{ projection.projected12m }}{{ projection.unit }}
                  </span>
                </div>
              </div>
              <div class="mt-3 pt-3 border-t border-gray-200">
                <div class="flex items-center justify-between text-xs">
                  <span class="text-gray-500">Capacity Limit:</span>
                  <span class="font-semibold text-gray-700">{{ projection.capacityLimit }}{{ projection.unit }}</span>
                </div>
                <div class="w-full bg-gray-200 rounded-full h-2 mt-2">
                  <div
                    class="h-2 rounded-full transition-all duration-300"
                    :class="getCapacityBarClass(projection.projected12m, projection.capacityLimit)"
                    :style="{ width: `${Math.min((projection.projected12m / projection.capacityLimit) * 100, 100)}%` }"
                  ></div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Performance Metrics Grid & System Resource Trends -->
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-8">
        <!-- Performance Metrics Grid -->
        <div class="bg-white shadow-md rounded-lg transition-shadow duration-300 hover:shadow-lg">
          <div class="px-6 py-5 border-b border-gray-200">
            <h3 class="text-lg leading-6 font-medium text-gray-900">Key Performance Indicators</h3>
          </div>
          <div class="p-6">
            <div class="grid grid-cols-2 gap-4">
              <div
                v-for="metric in performanceMetrics"
                :key="metric.name"
                class="bg-gray-50 rounded-lg p-3"
              >
                <div class="flex items-center justify-between mb-2">
                  <p class="text-xs text-gray-600">{{ metric.name }}</p>
                  <span
                    class="inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium"
                    :class="getMetricStatusClass(metric.status)"
                  >
                    {{ metric.status }}
                  </span>
                </div>
                <p class="text-xl font-bold text-gray-900">
                  {{ metric.currentValue }}{{ metric.unit }}
                </p>
                <div class="mt-2 flex items-center justify-between text-xs text-gray-500">
                  <span>Target: {{ metric.target }}{{ metric.unit }}</span>
                  <!-- Mini sparkline -->
                  <div class="flex items-end space-x-0.5 h-4">
                    <div
                      v-for="(val, idx) in metric.trend.slice(-7)"
                      :key="idx"
                      class="w-1 bg-blue-400 rounded-t"
                      :style="{ height: `${(val / Math.max(...metric.trend)) * 100}%` }"
                    ></div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- System Resource Trends -->
        <div class="bg-white shadow-md rounded-lg transition-shadow duration-300 hover:shadow-lg">
          <div class="px-6 py-5 border-b border-gray-200">
            <h3 class="text-lg leading-6 font-medium text-gray-900">System Resource Trends (7 Days)</h3>
          </div>
          <div class="p-6">
            <div class="space-y-6">
              <div
                v-for="resource in resourceTrends"
                :key="resource.name"
              >
                <div class="flex items-center justify-between mb-2">
                  <div class="flex items-center space-x-2">
                    <component :is="resource.icon" class="h-5 w-5 text-gray-400" />
                    <span class="text-sm font-medium text-gray-900">{{ resource.name }}</span>
                  </div>
                  <div class="flex items-center space-x-2">
                    <span class="text-sm font-semibold text-gray-900">{{ resource.current }}%</span>
                    <span class="text-xs text-gray-500">Avg: {{ resource.average }}%</span>
                  </div>
                </div>
                <div class="relative h-12">
                  <div class="flex items-end justify-between space-x-1 h-full">
                    <div
                      v-for="(value, idx) in resource.history"
                      :key="idx"
                      class="flex-1 bg-gradient-to-t from-blue-500 to-blue-400 rounded-t transition-all"
                      :style="{ height: `${value}%` }"
                      :title="`Day ${idx + 1}: ${value}%`"
                    ></div>
                  </div>
                  <div class="absolute inset-0 border-t border-dashed border-yellow-400 pointer-events-none" style="top: 30%">
                    <span class="absolute -top-4 right-0 text-xs text-yellow-600">Peak</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Data Analytics Summary -->
      <div class="bg-white shadow-md rounded-lg transition-shadow duration-300 hover:shadow-lg">
        <div class="px-6 py-5 border-b border-gray-200">
          <h3 class="text-lg leading-6 font-medium text-gray-900">Platform Data Analytics</h3>
        </div>
        <div class="p-6">
          <div class="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-6 gap-4">
            <div class="bg-gradient-to-br from-blue-50 to-blue-100 rounded-lg p-4">
              <div class="flex items-center space-x-2 mb-2">
                <CircleStackIcon class="h-5 w-5 text-blue-600" />
                <p class="text-xs text-gray-600">Total Data Stored</p>
              </div>
              <p class="text-2xl font-bold text-gray-900">{{ dataAnalytics.totalStored }}</p>
              <p class="text-xs text-gray-500 mt-1">{{ dataAnalytics.storageType }}</p>
            </div>
            <div class="bg-gradient-to-br from-green-50 to-green-100 rounded-lg p-4">
              <div class="flex items-center space-x-2 mb-2">
                <ArrowTrendingUpIcon class="h-5 w-5 text-green-600" />
                <p class="text-xs text-gray-600">Growth Rate</p>
              </div>
              <p class="text-2xl font-bold text-gray-900">{{ dataAnalytics.growthRate }}</p>
              <p class="text-xs text-gray-500 mt-1">per day</p>
            </div>
            <div class="bg-gradient-to-br from-purple-50 to-purple-100 rounded-lg p-4">
              <div class="flex items-center space-x-2 mb-2">
                <ChartBarIcon class="h-5 w-5 text-purple-600" />
                <p class="text-xs text-gray-600">Active Datasets</p>
              </div>
              <p class="text-2xl font-bold text-gray-900">{{ dataAnalytics.activeDatasets }}</p>
              <p class="text-xs text-gray-500 mt-1">in use</p>
            </div>
            <div class="bg-gradient-to-br from-yellow-50 to-yellow-100 rounded-lg p-4">
              <div class="flex items-center space-x-2 mb-2">
                <ShieldCheckIcon class="h-5 w-5 text-yellow-600" />
                <p class="text-xs text-gray-600">Backup Status</p>
              </div>
              <p class="text-xl font-bold text-gray-900">{{ dataAnalytics.backupStatus }}</p>
              <p class="text-xs text-gray-500 mt-1">last 24h</p>
            </div>
            <div class="bg-gradient-to-br from-orange-50 to-orange-100 rounded-lg p-4">
              <div class="flex items-center space-x-2 mb-2">
                <ClockIcon class="h-5 w-5 text-orange-600" />
                <p class="text-xs text-gray-600">Retention Policy</p>
              </div>
              <p class="text-xl font-bold text-gray-900">{{ dataAnalytics.retentionCompliance }}%</p>
              <p class="text-xs text-gray-500 mt-1">compliant</p>
            </div>
            <div class="bg-gradient-to-br from-red-50 to-red-100 rounded-lg p-4">
              <div class="flex items-center space-x-2 mb-2">
                <CloudIcon class="h-5 w-5 text-red-600" />
                <p class="text-xs text-gray-600">Archive Ready</p>
              </div>
              <p class="text-2xl font-bold text-gray-900">{{ dataAnalytics.archiveReady }}</p>
              <p class="text-xs text-gray-500 mt-1">datasets</p>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import {
  ServerIcon,
  CircleStackIcon,
  CurrencyDollarIcon,
  ChartBarIcon,
  BoltIcon,
  EnvelopeIcon,
  BellIcon,
  CloudIcon,
  ArrowPathIcon,
  CpuChipIcon,
  ShieldCheckIcon,
  ClockIcon,
  ArrowTrendingUpIcon,
  ArrowTrendingDownIcon,
  MinusIcon,
  SignalIcon,
  WifiIcon
} from '@heroicons/vue/24/outline'

// ==================== TypeScript Interfaces ====================

interface ServiceHealth {
  name: string
  status: 'healthy' | 'degraded' | 'unhealthy'
  metrics: {
    primary: { label: string; value: string; unit: string }
    secondary: { label: string; value: string; unit: string }
    tertiary: { label: string; value: string; unit: string }
  }
  uptime: number
  lastChecked: string
  trend: 'up' | 'down' | 'stable'
}

interface CostBreakdown {
  category: string
  amount: number
  percentage: number
  trend: number
}

interface OptimizationOpportunity {
  id: string
  title: string
  description: string
  priority: 'high' | 'medium' | 'low'
  estimatedSavings: { amount: number; type: 'cost' | 'time' }
  impact: string
}

interface CapacityProjection {
  metric: string
  current: number
  projected3m: number
  projected6m: number
  projected12m: number
  unit: string
  capacityLimit: number
}

interface PerformanceMetric {
  name: string
  currentValue: number
  unit: string
  status: 'good' | 'warning' | 'critical'
  trend: number[]
  target: number
}

interface ResourceTrend {
  name: string
  icon: any
  current: number
  average: number
  peak: number
  history: number[]
}

interface DataAnalytics {
  totalStored: string
  storageType: string
  growthRate: string
  activeDatasets: number
  backupStatus: string
  retentionCompliance: number
  archiveReady: number
}

// ==================== State Management ====================

const loading = ref(false)
const lastUpdated = ref<Date | null>(null)
const showOptimizations = ref(false)

// Service Health
const serviceHealth = ref<ServiceHealth[]>([])

// Cost Analytics
const costBreakdown = ref<CostBreakdown[]>([])
const costTrend = ref(8.5)
const costPerTenant = ref(124)
const costPerUser = ref(19.90)

// Optimization Opportunities
const optimizationOpportunities = ref<OptimizationOpportunity[]>([])

// Capacity Projections
const capacityProjections = ref<CapacityProjection[]>([])

// Performance Metrics
const performanceMetrics = ref<PerformanceMetric[]>([])

// Resource Trends
const resourceTrends = ref<ResourceTrend[]>([])

// Data Analytics
const dataAnalytics = ref<DataAnalytics>({
  totalStored: '2.4 TB',
  storageType: 'Multi-region',
  growthRate: '12.5 GB',
  activeDatasets: 847,
  backupStatus: 'Healthy',
  retentionCompliance: 98,
  archiveReady: 23
})

// Auto-refresh interval
let healthCheckInterval: number | null = null

// ==================== Computed Properties ====================

const totalMonthlyCost = computed(() => {
  return costBreakdown.value.reduce((sum, cost) => sum + cost.amount, 0)
})

// ==================== Mock Data Generation ====================

function generateServiceHealth(): ServiceHealth[] {
  return [
    {
      name: 'API Gateway',
      status: 'healthy',
      metrics: {
        primary: { label: 'Response Time', value: '145', unit: 'ms' },
        secondary: { label: 'Requests/sec', value: '1,234', unit: '' },
        tertiary: { label: 'Uptime', value: '99.98', unit: '%' }
      },
      uptime: 99.98,
      lastChecked: new Date().toISOString(),
      trend: 'stable'
    },
    {
      name: 'Database Cluster',
      status: 'healthy',
      metrics: {
        primary: { label: 'Query Time', value: '12', unit: 'ms' },
        secondary: { label: 'Connections', value: '245/500', unit: '' },
        tertiary: { label: 'Replication Lag', value: '0.3', unit: 's' }
      },
      uptime: 99.99,
      lastChecked: new Date().toISOString(),
      trend: 'stable'
    },
    {
      name: 'NATS Messaging',
      status: 'healthy',
      metrics: {
        primary: { label: 'Throughput', value: '5.2K', unit: 'msg/s' },
        secondary: { label: 'Queue Depth', value: '124', unit: '' },
        tertiary: { label: 'Consumer Lag', value: '45', unit: 'ms' }
      },
      uptime: 99.95,
      lastChecked: new Date().toISOString(),
      trend: 'up'
    },
    {
      name: 'Redis Cache',
      status: 'degraded',
      metrics: {
        primary: { label: 'Hit Rate', value: '72', unit: '%' },
        secondary: { label: 'Memory Usage', value: '3.2/4', unit: 'GB' },
        tertiary: { label: 'Evictions/sec', value: '23', unit: '' }
      },
      uptime: 99.87,
      lastChecked: new Date().toISOString(),
      trend: 'down'
    },
    {
      name: 'Authentication',
      status: 'healthy',
      metrics: {
        primary: { label: 'Login Success', value: '99.2', unit: '%' },
        secondary: { label: 'Token Validation', value: '8', unit: 'ms' },
        tertiary: { label: 'Active Sessions', value: '1,456', unit: '' }
      },
      uptime: 99.99,
      lastChecked: new Date().toISOString(),
      trend: 'stable'
    },
    {
      name: 'Storage Service',
      status: 'healthy',
      metrics: {
        primary: { label: 'Upload Speed', value: '45', unit: 'MB/s' },
        secondary: { label: 'Download Speed', value: '78', unit: 'MB/s' },
        tertiary: { label: 'Usage', value: '67', unit: '%' }
      },
      uptime: 99.94,
      lastChecked: new Date().toISOString(),
      trend: 'stable'
    },
    {
      name: 'Email Service',
      status: 'healthy',
      metrics: {
        primary: { label: 'Delivery Rate', value: '98.5', unit: '%' },
        secondary: { label: 'Queue Size', value: '34', unit: '' },
        tertiary: { label: 'Bounce Rate', value: '1.2', unit: '%' }
      },
      uptime: 99.92,
      lastChecked: new Date().toISOString(),
      trend: 'stable'
    },
    {
      name: 'Notifications',
      status: 'healthy',
      metrics: {
        primary: { label: 'Push Success', value: '97.8', unit: '%' },
        secondary: { label: 'Delivery Latency', value: '320', unit: 'ms' },
        tertiary: { label: 'Active Channels', value: '2,145', unit: '' }
      },
      uptime: 99.89,
      lastChecked: new Date().toISOString(),
      trend: 'up'
    }
  ]
}

function generateCostBreakdown(): CostBreakdown[] {
  return [
    { category: 'Infrastructure', amount: 4200, percentage: 70, trend: 5.2 },
    { category: 'Third-party Services', amount: 850, percentage: 14, trend: 12.3 },
    { category: 'Data Transfer', amount: 320, percentage: 5, trend: -3.1 },
    { category: 'Support & Licenses', amount: 600, percentage: 11, trend: 0 }
  ]
}

function generateOptimizationOpportunities(): OptimizationOpportunity[] {
  return [
    {
      id: 'opt-1',
      title: 'Underutilized Servers Detected',
      description: '3 instances running at <20% CPU utilization. Consider downsizing or consolidating workloads.',
      priority: 'high',
      estimatedSavings: { amount: 180, type: 'cost' },
      impact: 'High cost reduction'
    },
    {
      id: 'opt-2',
      title: 'Database Query Optimization',
      description: 'Query optimization could improve response time by 15% and reduce database load.',
      priority: 'high',
      estimatedSavings: { amount: 8, type: 'time' },
      impact: 'Better user experience'
    },
    {
      id: 'opt-3',
      title: 'Cache Hit Rate Below Optimal',
      description: 'Current cache hit rate is 72%, target is 85%. Review caching strategy.',
      priority: 'medium',
      estimatedSavings: { amount: 95, type: 'cost' },
      impact: 'Reduced database load'
    },
    {
      id: 'opt-4',
      title: 'Storage Cost Reduction',
      description: 'Archive old data (90+ days inactive) to cold storage. 450GB eligible for archiving.',
      priority: 'medium',
      estimatedSavings: { amount: 125, type: 'cost' },
      impact: 'Lower storage costs'
    },
    {
      id: 'opt-5',
      title: 'API Rate Limiting Optimization',
      description: 'Implement smarter rate limiting to reduce 12% redundant API calls.',
      priority: 'low',
      estimatedSavings: { amount: 45, type: 'cost' },
      impact: 'Reduced API costs'
    },
    {
      id: 'opt-6',
      title: 'Email Batch Processing',
      description: 'Batch email processing during off-peak hours could save on email service costs.',
      priority: 'low',
      estimatedSavings: { amount: 50, type: 'cost' },
      impact: 'Email service savings'
    }
  ]
}

function generateCapacityProjections(): CapacityProjection[] {
  return [
    {
      metric: 'Tenant Growth',
      current: 48,
      projected3m: 58,
      projected6m: 69,
      projected12m: 85,
      unit: '',
      capacityLimit: 150
    },
    {
      metric: 'User Growth',
      current: 1456,
      projected3m: 1820,
      projected6m: 2240,
      projected12m: 3050,
      unit: '',
      capacityLimit: 5000
    },
    {
      metric: 'Storage Requirements',
      current: 2.4,
      projected3m: 3.1,
      projected6m: 4.2,
      projected12m: 6.8,
      unit: 'TB',
      capacityLimit: 10
    },
    {
      metric: 'Database Capacity',
      current: 245,
      projected3m: 310,
      projected6m: 385,
      projected12m: 520,
      unit: ' conn',
      capacityLimit: 1000
    },
    {
      metric: 'API Request Volume',
      current: 1234,
      projected3m: 1580,
      projected6m: 1950,
      projected12m: 2680,
      unit: ' req/s',
      capacityLimit: 5000
    },
    {
      metric: 'Background Jobs',
      current: 340,
      projected3m: 425,
      projected6m: 520,
      projected12m: 710,
      unit: ' jobs/hr',
      capacityLimit: 1500
    }
  ]
}

function generatePerformanceMetrics(): PerformanceMetric[] {
  return [
    {
      name: 'API Response Time',
      currentValue: 145,
      unit: 'ms',
      status: 'good',
      trend: [138, 142, 145, 148, 143, 140, 145],
      target: 200
    },
    {
      name: 'Database Query Time',
      currentValue: 12,
      unit: 'ms',
      status: 'good',
      trend: [10, 11, 12, 13, 11, 12, 12],
      target: 20
    },
    {
      name: 'Page Load Time',
      currentValue: 2.3,
      unit: 's',
      status: 'good',
      trend: [2.1, 2.2, 2.4, 2.3, 2.2, 2.3, 2.3],
      target: 3.0
    },
    {
      name: 'Error Rate',
      currentValue: 0.8,
      unit: '%',
      status: 'good',
      trend: [0.9, 0.7, 0.8, 1.0, 0.7, 0.8, 0.8],
      target: 1.0
    },
    {
      name: 'Request Throughput',
      currentValue: 1234,
      unit: ' req/s',
      status: 'good',
      trend: [1180, 1220, 1250, 1210, 1240, 1230, 1234],
      target: 2000
    },
    {
      name: 'Concurrent Users',
      currentValue: 456,
      unit: '',
      status: 'good',
      trend: [420, 435, 448, 460, 445, 450, 456],
      target: 1000
    },
    {
      name: 'Cache Efficiency',
      currentValue: 72,
      unit: '%',
      status: 'warning',
      trend: [78, 75, 73, 70, 72, 71, 72],
      target: 85
    },
    {
      name: 'Background Jobs',
      currentValue: 340,
      unit: ' jobs/hr',
      status: 'good',
      trend: [320, 335, 345, 338, 342, 336, 340],
      target: 500
    },
    {
      name: 'WebSocket Stability',
      currentValue: 99.2,
      unit: '%',
      status: 'good',
      trend: [99.0, 99.1, 99.3, 99.2, 99.1, 99.2, 99.2],
      target: 99.0
    },
    {
      name: 'File Upload Speed',
      currentValue: 45,
      unit: 'MB/s',
      status: 'good',
      trend: [42, 44, 46, 45, 43, 45, 45],
      target: 50
    },
    {
      name: 'Email Delivery Time',
      currentValue: 8.5,
      unit: 's',
      status: 'good',
      trend: [8.2, 8.4, 8.6, 8.3, 8.5, 8.4, 8.5],
      target: 10.0
    },
    {
      name: 'SMS Success Rate',
      currentValue: 98.5,
      unit: '%',
      status: 'good',
      trend: [98.2, 98.4, 98.6, 98.3, 98.5, 98.4, 98.5],
      target: 95.0
    }
  ]
}

function generateResourceTrends(): ResourceTrend[] {
  return [
    {
      name: 'CPU Usage',
      icon: CpuChipIcon,
      current: 45,
      average: 42,
      peak: 68,
      history: [38, 42, 45, 48, 52, 46, 45]
    },
    {
      name: 'Memory Usage',
      icon: ServerIcon,
      current: 62,
      average: 58,
      peak: 75,
      history: [55, 58, 60, 65, 68, 64, 62]
    },
    {
      name: 'Network I/O',
      icon: SignalIcon,
      current: 38,
      average: 35,
      peak: 52,
      history: [32, 35, 38, 42, 45, 40, 38]
    },
    {
      name: 'Disk I/O',
      icon: CircleStackIcon,
      current: 28,
      average: 26,
      peak: 42,
      history: [24, 26, 28, 32, 35, 30, 28]
    }
  ]
}

// ==================== Helper Functions ====================

function getServiceIcon(serviceName: string) {
  const icons: Record<string, any> = {
    'API Gateway': BoltIcon,
    'Database Cluster': CircleStackIcon,
    'NATS Messaging': WifiIcon,
    'Redis Cache': ServerIcon,
    'Authentication': ShieldCheckIcon,
    'Storage Service': CloudIcon,
    'Email Service': EnvelopeIcon,
    'Notifications': BellIcon
  }
  return icons[serviceName] || ServerIcon
}

function getServiceIconColor(status: string): string {
  const colors = {
    healthy: 'text-green-600',
    degraded: 'text-yellow-600',
    unhealthy: 'text-red-600'
  }
  return colors[status as keyof typeof colors] || 'text-gray-600'
}

function getHealthStatusClass(status: string): string {
  const classes = {
    healthy: 'bg-green-100 text-green-800',
    degraded: 'bg-yellow-100 text-yellow-800',
    unhealthy: 'bg-red-100 text-red-800'
  }
  return classes[status as keyof typeof classes] || 'bg-gray-100 text-gray-800'
}

function getTrendIcon(trend: string) {
  const icons = {
    up: ArrowTrendingUpIcon,
    down: ArrowTrendingDownIcon,
    stable: MinusIcon
  }
  return icons[trend as keyof typeof icons] || MinusIcon
}

function getPriorityBorderClass(priority: string): string {
  const classes = {
    high: 'border-red-500',
    medium: 'border-yellow-500',
    low: 'border-blue-500'
  }
  return classes[priority as keyof typeof classes] || 'border-gray-300'
}

function getPriorityBadgeClass(priority: string): string {
  const classes = {
    high: 'bg-red-100 text-red-800',
    medium: 'bg-yellow-100 text-yellow-800',
    low: 'bg-blue-100 text-blue-800'
  }
  return classes[priority as keyof typeof classes] || 'bg-gray-100 text-gray-800'
}

function getCapacityBarClass(projected: number, limit: number): string {
  const percentage = (projected / limit) * 100
  if (percentage >= 90) return 'bg-red-500'
  if (percentage >= 75) return 'bg-yellow-500'
  return 'bg-green-500'
}

function getMetricStatusClass(status: string): string {
  const classes = {
    good: 'bg-green-100 text-green-800',
    warning: 'bg-yellow-100 text-yellow-800',
    critical: 'bg-red-100 text-red-800'
  }
  return classes[status as keyof typeof classes] || 'bg-gray-100 text-gray-800'
}

function formatTime(dateString: string): string {
  return new Date(dateString).toLocaleString()
}

function viewServiceDetails(serviceName: string): void {
  console.log('Viewing details for:', serviceName)
  // Navigate to service details page or show modal
}

// ==================== Data Management ====================

async function loadPlatformIntelligence(): Promise<void> {
  loading.value = true

  try {
    // Simulate API call
    await new Promise(resolve => setTimeout(resolve, 1500))

    // Load mock data
    serviceHealth.value = generateServiceHealth()
    costBreakdown.value = generateCostBreakdown()
    optimizationOpportunities.value = generateOptimizationOpportunities()
    capacityProjections.value = generateCapacityProjections()
    performanceMetrics.value = generatePerformanceMetrics()
    resourceTrends.value = generateResourceTrends()

    lastUpdated.value = new Date()
    console.log('✅ Platform Intelligence data loaded successfully')
  } catch (error) {
    console.error('❌ Failed to load platform intelligence data:', error)
  } finally {
    loading.value = false
  }
}

async function refreshData(): Promise<void> {
  await loadPlatformIntelligence()
}

function startHealthChecks(): void {
  // Auto-refresh service health every 30 seconds
  healthCheckInterval = window.setInterval(() => {
    // Update service health with slight variations
    serviceHealth.value = serviceHealth.value.map(service => ({
      ...service,
      lastChecked: new Date().toISOString(),
      metrics: {
        primary: {
          ...service.metrics.primary,
          value: String(Math.max(0, parseInt(service.metrics.primary.value.replace(/,/g, '')) + Math.floor(Math.random() * 10 - 5)))
        },
        secondary: service.metrics.secondary,
        tertiary: service.metrics.tertiary
      }
    }))
    lastUpdated.value = new Date()
  }, 30000)
}

function stopHealthChecks(): void {
  if (healthCheckInterval) {
    clearInterval(healthCheckInterval)
    healthCheckInterval = null
  }
}

// ==================== Lifecycle Hooks ====================

onMounted(async () => {
  await loadPlatformIntelligence()
  startHealthChecks()
})

onUnmounted(() => {
  stopHealthChecks()
})
</script>
