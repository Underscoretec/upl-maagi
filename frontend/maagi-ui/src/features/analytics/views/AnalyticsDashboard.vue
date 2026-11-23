<template>
  <div class="space-y-6">
    <!-- Page Header -->
    <div class="flex items-center justify-between">
      <div>
        <h1 class="text-2xl font-bold text-gray-900">Property Analytics</h1>
        <p class="mt-1 text-sm text-gray-500">
          Comprehensive insights and performance metrics for your properties
        </p>
      </div>
      <div class="flex items-center space-x-3">
        <select
          v-model="selectedPeriod"
          class="block rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
        >
          <option value="monthly">Monthly</option>
          <option value="quarterly">Quarterly</option>
          <option value="yearly">Yearly</option>
        </select>
        <button
          @click="exportData"
          class="inline-flex items-center px-4 py-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50"
        >
          <ArrowDownTrayIcon class="h-4 w-4 mr-2" />
          Export
        </button>
      </div>
    </div>

    <!-- Key Metrics Cards -->
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4 lg:gap-6">
      <MetricCard
        title="Total Properties"
        :value="metrics.totalProperties"
        :change="5"
        icon="building"
        color="blue"
      />
      <MetricCard
        title="Occupancy Rate"
        :value="`${metrics.occupancyRate}%`"
        :change="2.5"
        icon="chart"
        color="green"
      />
      <MetricCard
        title="Monthly Revenue"
        :value="`$${metrics.totalRevenue.toLocaleString()}`"
        :change="8.2"
        icon="currency"
        color="indigo"
      />
      <MetricCard
        title="Net Income"
        :value="`$${metrics.netIncome.toLocaleString()}`"
        :change="12.5"
        icon="trending"
        color="purple"
      />
    </div>

    <!-- Charts Row -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
      <!-- Revenue Trends Chart -->
      <div class="bg-white rounded-lg shadow p-6">
        <h2 class="text-lg font-medium text-gray-900 mb-4">Revenue Trends</h2>
        <RevenueChart :data="revenueTrends" :period="selectedPeriod" />
      </div>

      <!-- Occupancy Trends Chart -->
      <div class="bg-white rounded-lg shadow p-6">
        <h2 class="text-lg font-medium text-gray-900 mb-4">Occupancy Trends</h2>
        <OccupancyChart :data="occupancyTrends" />
      </div>
    </div>

    <!-- Property Performance Table -->
    <div class="bg-white rounded-lg shadow">
      <div class="px-6 py-4 border-b border-gray-200">
        <h2 class="text-lg font-medium text-gray-900">Property Performance</h2>
      </div>
      <PropertyPerformanceTable :properties="propertyPerformance" />
    </div>

    <!-- Maintenance & Financial Summary -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
      <!-- Maintenance Metrics -->
      <div class="bg-white rounded-lg shadow p-6">
        <h2 class="text-lg font-medium text-gray-900 mb-4">Maintenance Overview</h2>
        <MaintenanceMetrics :metrics="maintenanceMetrics" />
      </div>

      <!-- Financial Summary -->
      <div class="bg-white rounded-lg shadow p-6">
        <h2 class="text-lg font-medium text-gray-900 mb-4">Financial Summary</h2>
        <FinancialSummary :summary="financialSummary" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import { ArrowDownTrayIcon } from '@heroicons/vue/24/outline'
import { AnalyticsService } from '@/services/analyticsService'
import type {
  PropertyMetrics,
  RevenueData,
  OccupancyTrend,
  PropertyPerformance,
  MaintenanceMetrics as MaintenanceMetricsType,
  FinancialSummary as FinancialSummaryType
} from '@/services/analyticsService'
import MetricCard from '../components/MetricCard.vue'
import RevenueChart from '../components/RevenueChart.vue'
import OccupancyChart from '../components/OccupancyChart.vue'
import PropertyPerformanceTable from '../components/PropertyPerformanceTable.vue'
import MaintenanceMetrics from '../components/MaintenanceMetrics.vue'
import FinancialSummary from '../components/FinancialSummary.vue'

// State
const selectedPeriod = ref<'monthly' | 'quarterly' | 'yearly'>('monthly')
const metrics = ref<PropertyMetrics>({
  totalProperties: 0,
  occupiedProperties: 0,
  vacantProperties: 0,
  maintenanceProperties: 0,
  occupancyRate: 0,
  averageRent: 0,
  totalRevenue: 0,
  totalExpenses: 0,
  netIncome: 0,
  averagePropertyValue: 0
})
const revenueTrends = ref<RevenueData[]>([])
const occupancyTrends = ref<OccupancyTrend[]>([])
const propertyPerformance = ref<PropertyPerformance[]>([])
const maintenanceMetrics = ref<MaintenanceMetricsType | null>(null)
const financialSummary = ref<FinancialSummaryType | null>(null)

// Methods
async function loadAnalytics() {
  try {
    // Load all analytics data
    const [
      metricsData,
      revenueData,
      occupancyData,
      performanceData,
      maintenanceData,
      financialData
    ] = await Promise.all([
      AnalyticsService.getPropertyMetrics(),
      AnalyticsService.getRevenueTrends(selectedPeriod.value),
      AnalyticsService.getOccupancyTrends(),
      AnalyticsService.getPropertyPerformance(),
      AnalyticsService.getMaintenanceMetrics(),
      AnalyticsService.getFinancialSummary()
    ])

    metrics.value = metricsData
    revenueTrends.value = revenueData
    occupancyTrends.value = occupancyData
    propertyPerformance.value = performanceData
    maintenanceMetrics.value = maintenanceData
    financialSummary.value = financialData
  } catch (error) {
    console.error('Failed to load analytics:', error)
  }
}

async function exportData() {
  const exportData = {
    metrics: metrics.value,
    revenueTrends: revenueTrends.value,
    occupancyTrends: occupancyTrends.value,
    propertyPerformance: propertyPerformance.value,
    maintenanceMetrics: maintenanceMetrics.value,
    financialSummary: financialSummary.value
  }
  
  await AnalyticsService.exportAnalytics('csv', exportData)
}

// Watch for period changes
watch(selectedPeriod, async () => {
  revenueTrends.value = await AnalyticsService.getRevenueTrends(selectedPeriod.value)
})

// Lifecycle
onMounted(() => {
  loadAnalytics()
})
</script>