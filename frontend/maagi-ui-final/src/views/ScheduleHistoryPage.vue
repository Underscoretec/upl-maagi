<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { schedulesApi } from '@/services/schedulesApi'
import type { ScheduleExecution, TenantSchedule } from '@/types/schedule'
import { ArrowLeft, Clock, CheckCircle, XCircle, AlertCircle } from 'lucide-vue-next'
import Breadcrumb from '@/components/ui/Breadcrumb.vue'
import Button from '@/components/ui/Button.vue'
import PageTitle from '@/components/ui/PageTitle.vue'
import { toast } from '@/utils/toast'

const route = useRoute()
const router = useRouter()
const { t } = useTranslation()

const schedule = ref<TenantSchedule | null>(null)
const executions = ref<ScheduleExecution[]>([])
const totalExecutions = ref(0)
const isLoading = ref(true)
const currentPage = ref(1)
const pageSize = ref(20)

const scheduleId = computed(() => route.params.id as string)

const breadcrumbItems = computed(() => [
  { label: t('schedules.title', 'Schedules'), path: '/schedules' },
  { label: schedule.value?.name || t('schedules.executionHistory', 'Execution History'), path: `/schedules/${scheduleId.value}` },
  { label: t('schedules.executionHistory', 'History') },
])

const loadSchedule = async () => {
  try {
    const response = await schedulesApi.getScheduleById(scheduleId.value)
    schedule.value = response.data
  } catch (error) {
    console.error('Failed to load schedule:', error)
  }
}

const loadHistory = async () => {
  isLoading.value = true
  try {
    const response = await schedulesApi.getExecutionHistory(
      scheduleId.value,
      pageSize.value,
      (currentPage.value - 1) * pageSize.value,
    )
    executions.value = response.data.executions
    totalExecutions.value = response.data.total
  } catch (error) {
    console.error('Failed to load execution history:', error)
    toast.error(t('schedules.toasts.historyLoadFailed', 'Failed to load execution history'))
  } finally {
    isLoading.value = false
  }
}

const formatDate = (dateString: string | null | undefined) => {
  if (!dateString) return '-'
  return new Date(dateString).toLocaleString('en-GB', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  })
}

const formatDuration = (ms: number) => {
  if (ms < 1000) return `${ms}ms`
  if (ms < 60000) return `${(ms / 1000).toFixed(1)}s`
  return `${(ms / 60000).toFixed(1)}min`
}

const getStatusIcon = (status: string) => {
  switch (status) {
    case 'completed':
      return CheckCircle
    case 'failed':
      return XCircle
    case 'processing':
      return Clock
    default:
      return AlertCircle
  }
}

const getStatusColor = (status: string) => {
  switch (status) {
    case 'completed':
      return 'bg-green-100 text-green-800 border-green-200'
    case 'failed':
      return 'bg-red-100 text-red-800 border-red-200'
    case 'processing':
      return 'bg-primary-100 text-primary-700 border-primary-200'
    default:
      return 'bg-zinc-100 text-zinc-800 border-zinc-200'
  }
}

const totalPages = computed(() => Math.ceil(totalExecutions.value / pageSize.value))

onMounted(async () => {
  await loadSchedule()
  await loadHistory()
})
</script>

<template>
  <div class="max-w-7xl mx-auto">
    <Breadcrumb :items="breadcrumbItems" />

    <div class="max-w-6xl mx-auto">
      <!-- Header -->
      <div class="mb-6">
        <Button variant="ghost" @click="router.back()" class="mb-4">
          <ArrowLeft class="w-4 h-4 mr-2" />
          {{ t('common.back', 'Back') }}
        </Button>
        <PageTitle
          :title="t('schedules.executionHistory', 'Execution History')"
          :description="schedule ? `${t('schedules.historyFor', 'Execution history for')}: ${schedule.name}` : undefined"
          size="lg"
        />
      </div>

      <!-- Executions Table -->
      <div class="bg-white border border-zinc-200 rounded-lg shadow-sm overflow-hidden">
        <div v-if="isLoading" class="flex items-center justify-center min-h-[400px]">
          <div class="animate-spin rounded-full h-12 w-12 border-4 border-zinc-200 border-t-primary"></div>
        </div>

        <div v-else-if="executions.length === 0" class="p-12 text-center">
          <Clock class="w-16 h-16 text-zinc-400 mx-auto mb-4" />
          <h3 class="text-lg font-medium text-zinc-900 mb-2">
            {{ t('schedules.noExecutions', 'No executions yet') }}
          </h3>
          <p class="text-zinc-600">
            {{ t('schedules.noExecutionsDescription', 'Execution history will appear here once the schedule runs') }}
          </p>
        </div>

        <div v-else class="overflow-x-auto">
          <table class="w-full">
            <thead class="bg-zinc-50 border-b border-zinc-200">
              <tr>
                <th class="px-6 py-3 text-left text-xs font-medium text-zinc-500 uppercase tracking-wider">
                  {{ t('schedules.history.executedAt', 'Executed At') }}
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-zinc-500 uppercase tracking-wider">
                  {{ t('schedules.history.status', 'Status') }}
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-zinc-500 uppercase tracking-wider">
                  {{ t('schedules.history.items', 'Items') }}
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-zinc-500 uppercase tracking-wider">
                  {{ t('schedules.history.duration', 'Duration') }}
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-zinc-500 uppercase tracking-wider">
                  {{ t('schedules.history.successRate', 'Success Rate') }}
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-zinc-500 uppercase tracking-wider">
                  {{ t('schedules.history.error', 'Error') }}
                </th>
              </tr>
            </thead>
            <tbody class="bg-white divide-y divide-zinc-200">
              <tr v-for="execution in executions" :key="execution.id" class="hover:bg-zinc-50">
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="text-sm text-zinc-900">{{ formatDate(execution.executed_at) }}</div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span
                    :class="[
                      'inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-xs font-medium border',
                      getStatusColor(execution.status),
                    ]"
                  >
                    <component :is="getStatusIcon(execution.status)" class="w-3 h-3" />
                    {{ t(`schedules.executionStatus.${execution.status}`, execution.status) }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="text-sm text-zinc-900">
                    {{ execution.items_processed }} {{ t('common.total', 'total') }},
                    {{ execution.items_successful }} {{ t('common.successful', 'successful') }},
                    {{ execution.items_failed }} {{ t('common.failed', 'failed') }}
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="text-sm text-zinc-900">{{ formatDuration(execution.duration_ms) }}</div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="flex items-center gap-2">
                    <div class="text-sm font-medium text-zinc-900">
                      {{ Math.round(execution.success_rate) }}%
                    </div>
                    <div class="flex-1 w-24 bg-zinc-200 rounded-full h-2">
                      <div
                        class="h-2 rounded-full transition-all"
                        :class="execution.success_rate >= 80 ? 'bg-green-500' : execution.success_rate >= 50 ? 'bg-yellow-500' : 'bg-red-500'"
                        :style="{ width: `${execution.success_rate}%` }"
                      ></div>
                    </div>
                  </div>
                </td>
                <td class="px-6 py-4">
                  <div v-if="execution.error_message" class="text-sm text-red-600 max-w-xs truncate" :title="execution.error_message">
                    {{ execution.error_message }}
                  </div>
                  <div v-else class="text-sm text-zinc-400">-</div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Pagination -->
        <div
          v-if="totalPages > 1"
          class="bg-zinc-50 px-6 py-4 border-t border-zinc-200 flex items-center justify-between"
        >
          <div class="text-sm text-zinc-700">
            {{ t('common.pagination.showing', 'Showing') }}
            <span class="font-medium">{{ (currentPage - 1) * pageSize + 1 }}</span>
            {{ t('common.pagination.to', 'to') }}
            <span class="font-medium">{{ Math.min(currentPage * pageSize, totalExecutions) }}</span>
            {{ t('common.pagination.of', 'of') }}
            <span class="font-medium">{{ totalExecutions }}</span>
            {{ t('common.pagination.results', 'results') }}
          </div>
          <div class="flex gap-2">
            <Button
              variant="outline"
              size="sm"
              @click="currentPage--; loadHistory()"
              :disabled="currentPage === 1"
            >
              {{ t('common.pagination.previous', 'Previous') }}
            </Button>
            <Button
              variant="outline"
              size="sm"
              @click="currentPage++; loadHistory()"
              :disabled="currentPage >= totalPages"
            >
              {{ t('common.pagination.next', 'Next') }}
            </Button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

