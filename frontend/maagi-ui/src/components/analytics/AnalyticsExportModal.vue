<!--
  Analytics Export Modal Component

  Provides export functionality for analytics data in multiple formats.
  Supports JSON, CSV, and optional date range selection.
-->
<template>
  <Teleport to="body">
    <div
      class="export-modal-overlay fixed inset-0 bg-black bg-opacity-50 z-50 flex items-center justify-center p-4"
      @click.self="closeModal"
      role="dialog"
      aria-modal="true"
      aria-labelledby="export-modal-title"
    >
      <div
        class="export-modal bg-white dark:bg-gray-800 rounded-lg shadow-xl max-w-2xl w-full max-h-[90vh] overflow-y-auto"
        @click.stop
      >
        <!-- Header -->
        <div class="sticky top-0 bg-white dark:bg-gray-800 border-b border-gray-200 dark:border-gray-700 px-6 py-4 z-10">
          <div class="flex items-center justify-between">
            <h2 id="export-modal-title" class="text-xl font-semibold text-gray-900 dark:text-white">
              {{ tr('analytics.export.title') }}
            </h2>
            <button
              type="button"
              class="text-gray-400 hover:text-gray-600 dark:hover:text-gray-300 transition-colors"
              @click="closeModal"
              :aria-label="tr('actions.close')"
            >
              <Icon name="x" size="md" />
            </button>
          </div>
        </div>

        <!-- Content -->
        <div class="p-6 space-y-6">
          <!-- Format Selection -->
          <div>
            <label class="block text-sm font-medium text-gray-900 dark:text-white mb-3">
              {{ tr('analytics.export.format') }}
            </label>
            <div class="grid grid-cols-2 gap-3">
              <button
                type="button"
                :class="[
                  'flex items-center justify-center gap-2 px-4 py-3 rounded-lg border-2 transition-all',
                  selectedFormat === 'json'
                    ? 'border-blue-500 bg-blue-50 dark:bg-blue-900/20'
                    : 'border-gray-300 dark:border-gray-600 hover:border-blue-300 dark:hover:border-blue-700'
                ]"
                @click="selectedFormat = 'json'"
              >
                <Icon name="document-text" size="md" />
                <span class="font-medium">JSON</span>
                <Icon
                  v-if="selectedFormat === 'json'"
                  name="check-circle"
                  size="sm"
                  class="text-blue-600 dark:text-blue-400"
                />
              </button>
              <button
                type="button"
                :class="[
                  'flex items-center justify-center gap-2 px-4 py-3 rounded-lg border-2 transition-all',
                  selectedFormat === 'csv'
                    ? 'border-blue-500 bg-blue-50 dark:bg-blue-900/20'
                    : 'border-gray-300 dark:border-gray-600 hover:border-blue-300 dark:hover:border-blue-700'
                ]"
                @click="selectedFormat = 'csv'"
              >
                <Icon name="document-duplicate" size="md" />
                <span class="font-medium">CSV</span>
                <Icon
                  v-if="selectedFormat === 'csv'"
                  name="check-circle"
                  size="sm"
                  class="text-blue-600 dark:text-blue-400"
                />
              </button>
            </div>
          </div>

          <!-- Date Range (Optional) -->
          <div>
            <label class="block text-sm font-medium text-gray-900 dark:text-white mb-3">
              {{ tr('analytics.export.dateRange') }}
            </label>
            <div class="grid grid-cols-2 gap-3">
              <div>
                <label for="start-date" class="block text-xs text-gray-600 dark:text-gray-400 mb-1">
                  {{ tr('analytics.export.startDate') }}
                </label>
                <input
                  id="start-date"
                  v-model="startDate"
                  type="date"
                  class="w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white text-sm focus:border-blue-500 focus:ring-blue-500"
                />
              </div>
              <div>
                <label for="end-date" class="block text-xs text-gray-600 dark:text-gray-400 mb-1">
                  {{ tr('analytics.export.endDate') }}
                </label>
                <input
                  id="end-date"
                  v-model="endDate"
                  type="date"
                  class="w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white text-sm focus:border-blue-500 focus:ring-blue-500"
                />
              </div>
            </div>
          </div>

          <!-- Metrics Selection -->
          <div>
            <label class="block text-sm font-medium text-gray-900 dark:text-white mb-3">
              {{ tr('analytics.export.selectMetrics') }}
            </label>
            <div class="space-y-2">
              <label
                v-for="metric in availableMetrics"
                :key="metric.key"
                class="flex items-center gap-2 p-3 rounded-lg hover:bg-gray-50 dark:hover:bg-gray-700 cursor-pointer transition-colors"
              >
                <input
                  v-model="selectedMetrics"
                  type="checkbox"
                  :value="metric.key"
                  class="rounded border-gray-300 text-blue-600 focus:ring-blue-500 dark:border-gray-600 dark:bg-gray-700"
                />
                <span class="text-sm text-gray-900 dark:text-white">{{ metric.label }}</span>
              </label>
            </div>
          </div>

          <!-- Preview -->
          <div v-if="exportPreview" class="bg-gray-50 dark:bg-gray-900 rounded-lg p-4">
            <div class="flex items-center justify-between mb-2">
              <span class="text-sm font-medium text-gray-900 dark:text-white">
                {{ tr('analytics.export.preview') }}
              </span>
              <span class="text-xs text-gray-600 dark:text-gray-400">
                {{ tr('analytics.export.estimatedSize', { size: estimatedSize }) }}
              </span>
            </div>
            <pre
              class="text-xs text-gray-700 dark:text-gray-300 overflow-x-auto max-h-32"
            >{{ exportPreview }}</pre>
          </div>

          <!-- Export Progress -->
          <div v-if="isExporting" class="bg-blue-50 dark:bg-blue-900/20 rounded-lg p-4">
            <div class="flex items-center gap-3">
              <Icon name="refresh-cw" size="md" class="text-blue-600 dark:text-blue-400 animate-spin" />
              <span class="text-sm font-medium text-blue-900 dark:text-blue-100">
                {{ tr('analytics.export.preparing') }}
              </span>
            </div>
            <div class="mt-3 w-full bg-blue-200 dark:bg-blue-800 rounded-full h-2">
              <div
                class="bg-blue-600 dark:bg-blue-400 h-2 rounded-full transition-all duration-300"
                :style="{ width: `${exportProgress}%` }"
              ></div>
            </div>
          </div>

          <!-- Error Message -->
          <div v-if="exportError" class="bg-red-50 dark:bg-red-900/20 border border-red-200 dark:border-red-800 rounded-lg p-4">
            <div class="flex items-start gap-3">
              <Icon name="alert-triangle" size="md" class="text-red-600 dark:text-red-400 flex-shrink-0 mt-0.5" />
              <div>
                <h3 class="text-sm font-medium text-red-800 dark:text-red-200">
                  {{ tr('analytics.export.error') }}
                </h3>
                <p class="mt-1 text-sm text-red-700 dark:text-red-300">{{ exportError }}</p>
              </div>
            </div>
          </div>
        </div>

        <!-- Footer -->
        <div class="sticky bottom-0 bg-gray-50 dark:bg-gray-900 border-t border-gray-200 dark:border-gray-700 px-6 py-4">
          <div class="flex items-center justify-end gap-3">
            <button
              type="button"
              class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50 dark:bg-gray-800 dark:text-gray-300 dark:border-gray-600 dark:hover:bg-gray-700 transition-colors"
              @click="closeModal"
              :disabled="isExporting"
            >
              {{ tr('actions.cancel') }}
            </button>
            <button
              type="button"
              class="inline-flex items-center gap-2 px-4 py-2 text-sm font-medium text-white bg-blue-600 rounded-md hover:bg-blue-700 dark:bg-blue-700 dark:hover:bg-blue-600 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
              @click="handleExport"
              :disabled="isExporting || selectedMetrics.length === 0"
            >
              <Icon name="download" size="sm" />
              {{ tr('actions.export') }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import type { PlatformAnalyticsOverview } from '@/services/healthApi'
import Icon from '@/components/BaseIcon.vue'

// Props
interface Props {
  analyticsData: PlatformAnalyticsOverview
  period: string
}

const props = defineProps<Props>()

// Emits
const emit = defineEmits<{
  close: []
}>()

// Composables
const { tr } = useRoleAwareI18n()

// State
const selectedFormat = ref<'json' | 'csv'>('json')
const startDate = ref<string>('')
const endDate = ref<string>(new Date().toISOString().split('T')[0])
const selectedMetrics = ref<string[]>(['growth', 'distribution', 'usage', 'trends'])
const isExporting = ref<boolean>(false)
const exportProgress = ref<number>(0)
const exportError = ref<string | null>(null)

// Available metrics
const availableMetrics = [
  { key: 'growth', label: tr('analytics.export.metrics.growth') || 'Growth Metrics' },
  { key: 'distribution', label: tr('analytics.export.metrics.distribution') || 'Tenant Distribution' },
  { key: 'usage', label: tr('analytics.export.metrics.usage') || 'Usage Statistics' },
  { key: 'trends', label: tr('analytics.export.metrics.trends') || 'Platform Trends' }
]

// Computed
const exportPreview = computed(() => {
  if (selectedMetrics.value.length === 0) return ''

  const data = buildExportData()

  if (selectedFormat.value === 'json') {
    return JSON.stringify(data, null, 2).substring(0, 500) + '...'
  } else {
    return convertToCSVPreview(data)
  }
})

const estimatedSize = computed(() => {
  const data = buildExportData()
  const size = new Blob([selectedFormat.value === 'json' ? JSON.stringify(data) : convertToCSV(data)]).size
  return formatBytes(size)
})

// Methods
const closeModal = () => {
  if (!isExporting.value) {
    emit('close')
  }
}

const buildExportData = () => {
  const data: any = {
    period: props.period,
    exported_at: new Date().toISOString(),
    date_range: {
      start: startDate.value || 'N/A',
      end: endDate.value
    }
  }

  if (selectedMetrics.value.includes('growth') && props.analyticsData.growth_metrics) {
    data.growth_metrics = props.analyticsData.growth_metrics
  }

  if (selectedMetrics.value.includes('distribution') && props.analyticsData.tenant_distribution) {
    data.tenant_distribution = props.analyticsData.tenant_distribution
  }

  if (selectedMetrics.value.includes('usage') && props.analyticsData.usage_statistics) {
    data.usage_statistics = props.analyticsData.usage_statistics
  }

  if (selectedMetrics.value.includes('trends') && props.analyticsData.platform_trends) {
    data.platform_trends = props.analyticsData.platform_trends
  }

  return data
}

const convertToCSV = (data: any): string => {
  const rows: string[] = []

  // Header
  rows.push('Category,Metric,Value')

  // Growth Metrics
  if (data.growth_metrics) {
    rows.push(`Growth,New Tenants,${data.growth_metrics.tenant_growth.new_tenants}`)
    rows.push(`Growth,Tenant Growth Rate,${(data.growth_metrics.tenant_growth.growth_rate * 100).toFixed(2)}%`)
    rows.push(`Growth,New Users,${data.growth_metrics.user_growth.new_users}`)
    rows.push(`Growth,User Growth Rate,${(data.growth_metrics.user_growth.growth_rate * 100).toFixed(2)}%`)
    rows.push(`Growth,New Properties,${data.growth_metrics.property_growth.new_properties}`)
    rows.push(`Growth,Property Growth Rate,${(data.growth_metrics.property_growth.growth_rate * 100).toFixed(2)}%`)
  }

  // Distribution
  if (data.tenant_distribution) {
    Object.entries(data.tenant_distribution.by_health_status).forEach(([key, value]) => {
      rows.push(`Distribution,${key},${value}`)
    })
  }

  // Usage Statistics
  if (data.usage_statistics) {
    rows.push(`Usage,Total Storage,${data.usage_statistics.storage.total_bytes}`)
    rows.push(`Usage,Active Users (Monthly),${data.usage_statistics.active_users.monthly_average}`)
    rows.push(`Usage,Total Properties,${data.usage_statistics.properties.total_count}`)
    rows.push(`Usage,Active Leases,${data.usage_statistics.leases.active_count}`)
    rows.push(`Usage,Payment Transactions,${data.usage_statistics.payments.transaction_count}`)
  }

  return rows.join('\n')
}

const convertToCSVPreview = (data: any): string => {
  const csv = convertToCSV(data)
  const lines = csv.split('\n')
  return lines.slice(0, 10).join('\n') + (lines.length > 10 ? '\n...' : '')
}

const handleExport = async () => {
  if (selectedMetrics.value.length === 0) {
    exportError.value = 'Please select at least one metric to export'
    return
  }

  isExporting.value = true
  exportProgress.value = 0
  exportError.value = null

  try {
    // Simulate progress
    const progressInterval = setInterval(() => {
      exportProgress.value = Math.min(exportProgress.value + 10, 90)
    }, 100)

    // Build export data
    const data = buildExportData()
    let content: string
    let mimeType: string
    let extension: string

    if (selectedFormat.value === 'json') {
      content = JSON.stringify(data, null, 2)
      mimeType = 'application/json'
      extension = 'json'
    } else {
      content = convertToCSV(data)
      mimeType = 'text/csv'
      extension = 'csv'
    }

    // Create and download file
    const blob = new Blob([content], { type: mimeType })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `maagi-analytics-${props.period}-${new Date().toISOString().split('T')[0]}.${extension}`
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    URL.revokeObjectURL(url)

    clearInterval(progressInterval)
    exportProgress.value = 100

    // Close modal after short delay
    setTimeout(() => {
      closeModal()
    }, 500)
  } catch (error: any) {
    exportError.value = error.message || 'Failed to export analytics data'
    console.error('Export error:', error)
  } finally {
    isExporting.value = false
  }
}

const formatBytes = (bytes: number): string => {
  const units = ['B', 'KB', 'MB', 'GB']
  let size = bytes
  let unitIndex = 0

  while (size >= 1024 && unitIndex < units.length - 1) {
    size /= 1024
    unitIndex++
  }

  return `${size.toFixed(1)} ${units[unitIndex]}`
}

// Initialize date range
watch(
  () => props.period,
  (newPeriod) => {
    const today = new Date()
    endDate.value = today.toISOString().split('T')[0]

    const daysMap: Record<string, number> = {
      '7d': 7,
      '30d': 30,
      '90d': 90,
      '1y': 365
    }

    const days = daysMap[newPeriod] || 30
    const start = new Date(today)
    start.setDate(start.getDate() - days)
    startDate.value = start.toISOString().split('T')[0]
  },
  { immediate: true }
)
</script>

<style scoped>
/* Modal overlay animation */
.export-modal-overlay {
  animation: fadeIn 0.2s ease-out;
}

@keyframes fadeIn {
  from {
    opacity: 0;
  }
  to {
    opacity: 1;
  }
}

/* Modal content animation */
.export-modal {
  animation: slideUp 0.3s ease-out;
}

@keyframes slideUp {
  from {
    opacity: 0;
    transform: translateY(20px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

/* Spin animation */
.animate-spin {
  animation: spin 1s linear infinite;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}
</style>
