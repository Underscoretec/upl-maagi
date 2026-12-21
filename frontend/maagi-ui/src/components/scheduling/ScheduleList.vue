<template>
  <div class="schedule-list">
    <!-- Header -->
    <div class="mb-6 flex items-center justify-between gap-4">
      <div>
        <h2 class="text-2xl font-bold text-gray-900">{{ t('schedules.list.title') }}</h2>
        <p class="mt-1 text-sm text-gray-600">
          {{ t('schedules.list.subtitle') }}
        </p>
      </div>

      <button
        @click="openCreateDialog"
        class="inline-flex items-center px-4 py-2 bg-blue-600 text-white text-sm font-medium rounded-lg hover:bg-blue-700 transition-colors"
      >
        <svg class="w-5 h-5 mr-2" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
        </svg>
        {{ t('schedules.list.createButton') }}
      </button>
    </div>

    <!-- Filters and Search -->
    <div class="mb-6 space-y-4">
      <!-- Status Filter Buttons -->
      <div class="flex items-center gap-2">
        <button
          @click="filterByStatus(null)"
          class="px-4 py-2 rounded-lg text-sm font-medium transition-colors"
          :class="{
            'bg-blue-600 text-white': selectedStatus === null,
            'bg-gray-100 text-gray-700 hover:bg-gray-200': selectedStatus !== null
          }"
        >
          {{ t('schedules.list.filters.all') }}
        </button>
        <button
          @click="filterByStatus('active')"
          class="px-4 py-2 rounded-lg text-sm font-medium transition-colors"
          :class="{
            'bg-green-600 text-white': selectedStatus === 'active',
            'bg-gray-100 text-gray-700 hover:bg-gray-200': selectedStatus !== 'active'
          }"
        >
          {{ t('schedules.filter.active', { count: activeSchedules.length }) }}
        </button>
        <button
          @click="filterByStatus('paused')"
          class="px-4 py-2 rounded-lg text-sm font-medium transition-colors"
          :class="{
            'bg-yellow-600 text-white': selectedStatus === 'paused',
            'bg-gray-100 text-gray-700 hover:bg-gray-200': selectedStatus !== 'paused'
          }"
        >
          {{ t('schedules.filter.paused', { count: pausedSchedules.length }) }}
        </button>
        <button
          v-if="failedSchedules.length > 0"
          @click="showFailedOnly"
          class="px-4 py-2 rounded-lg text-sm font-medium transition-colors bg-red-100 text-red-700 hover:bg-red-200"
        >
          {{ t('schedules.filter.failed', { count: failedSchedules.length }) }}
        </button>
      </div>

      <!-- Search -->
      <div class="flex items-center gap-4">
        <div class="flex-1">
          <input
            v-model="searchQuery"
            type="text"
            :placeholder="t('schedules.list.searchPlaceholder')"
            class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
          />
        </div>

        <!-- Bulk Actions -->
        <div v-if="selectedScheduleIds.size > 0" class="flex items-center gap-2">
          <span class="text-sm text-gray-600">{{ t('schedules.selection.selected', { count: selectedScheduleIds.size }) }}</span>
          <button
            @click="handleBulkPause"
            class="px-3 py-2 bg-yellow-100 text-yellow-700 text-sm font-medium rounded-lg hover:bg-yellow-200 transition-colors"
          >
            {{ t('schedules.list.actions.pause') }}
          </button>
          <button
            @click="handleBulkResume"
            class="px-3 py-2 bg-green-100 text-green-700 text-sm font-medium rounded-lg hover:bg-green-200 transition-colors"
          >
            {{ t('schedules.list.actions.resume') }}
          </button>
          <button
            @click="handleBulkDelete"
            class="px-3 py-2 bg-red-100 text-red-700 text-sm font-medium rounded-lg hover:bg-red-200 transition-colors"
          >
            {{ t('schedules.list.actions.delete') }}
          </button>
          <button
            @click="clearSelection"
            class="px-3 py-2 bg-gray-100 text-gray-700 text-sm font-medium rounded-lg hover:bg-gray-200 transition-colors"
          >
            {{ t('schedules.selection.clear') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="text-center py-12">
      <svg
        class="animate-spin h-8 w-8 mx-auto text-blue-600"
        xmlns="http://www.w3.org/2000/svg"
        fill="none"
        viewBox="0 0 24 24"
      >
        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
        <path
          class="opacity-75"
          fill="currentColor"
          d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
        ></path>
      </svg>
      <p class="mt-2 text-sm text-gray-600">{{ t('schedules.loading') }}</p>
    </div>

    <!-- Empty State -->
    <div v-else-if="filteredSchedules.length === 0 && !isLoading" class="text-center py-12">
      <svg
        class="mx-auto h-12 w-12 text-gray-400"
        fill="none"
        viewBox="0 0 24 24"
        stroke="currentColor"
      >
        <path
          stroke-linecap="round"
          stroke-linejoin="round"
          stroke-width="2"
          d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z"
        />
      </svg>
      <h3 class="mt-2 text-sm font-medium text-gray-900">{{ t('schedules.list.noSchedules') }}</h3>
      <p class="mt-1 text-sm text-gray-500">{{ t('schedules.list.getStarted') }}</p>
      <button
        @click="openCreateDialog"
        class="mt-4 inline-flex items-center px-4 py-2 bg-blue-600 text-white text-sm font-medium rounded-lg hover:bg-blue-700"
      >
        {{ t('schedules.list.createButton') }}
      </button>
    </div>

    <!-- Schedules Table -->
    <div v-else class="overflow-hidden border border-gray-200 rounded-lg">
      <table class="min-w-full divide-y divide-gray-200">
        <thead class="bg-gray-50">
          <tr>
            <th class="px-6 py-3 text-left">
              <input
                type="checkbox"
                @change="toggleSelectAll"
                :checked="allSelected"
                class="h-4 w-4 text-blue-600 focus:ring-blue-500 border-gray-300 rounded"
              />
            </th>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              {{ t('schedules.table.name') }}
            </th>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              {{ t('schedules.table.type') }}
            </th>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              {{ t('schedules.table.schedule') }}
            </th>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              {{ t('schedules.table.status') }}
            </th>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              {{ t('schedules.table.nextRun') }}
            </th>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              {{ t('schedules.table.successRate') }}
            </th>
            <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
              {{ t('schedules.table.actions') }}
            </th>
          </tr>
        </thead>
        <tbody class="bg-white divide-y divide-gray-200">
          <tr
            v-for="schedule in paginatedSchedules"
            :key="schedule.id"
            class="hover:bg-gray-50 transition-colors"
          >
            <td class="px-6 py-4 whitespace-nowrap">
              <input
                type="checkbox"
                :checked="selectedScheduleIds.has(schedule.id)"
                @change="toggleScheduleSelection(schedule.id)"
                class="h-4 w-4 text-blue-600 focus:ring-blue-500 border-gray-300 rounded"
              />
            </td>
            <td class="px-6 py-4">
              <div class="flex items-center">
                <div>
                  <button
                    @click="openViewDetails(schedule.id)"
                    class="text-sm font-medium text-blue-600 hover:text-blue-900 text-left"
                  >
                    {{ schedule.name }}
                  </button>
                  <div v-if="schedule.description" class="text-sm text-gray-500">
                    {{ schedule.description }}
                  </div>
                </div>
              </div>
            </td>
            <td class="px-6 py-4 whitespace-nowrap">
              <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-blue-100 text-blue-800">
                {{ schedule.schedule_type || t('schedules.table.custom') }}
              </span>
            </td>
            <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
              <div class="flex items-center">
                <svg class="w-4 h-4 mr-1 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
                </svg>
                <code class="text-xs">{{ schedule.cron_expression }}</code>
              </div>
            </td>
            <td class="px-6 py-4 whitespace-nowrap">
              <ScheduleStatusBadge :status="schedule.status" :consecutive-failures="schedule.consecutive_failures" />
            </td>
            <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
              <div v-if="schedule.next_run_at">
                {{ formatRelativeTime(schedule.next_run_at) }}
              </div>
              <div v-else class="text-gray-400">{{ t('schedules.table.notScheduled') }}</div>
            </td>
            <td class="px-6 py-4 whitespace-nowrap">
              <div class="flex items-center">
                <div class="flex-1">
                  <div class="text-sm font-medium text-gray-900">
                    {{ (schedule.success_rate * 100).toFixed(1) }}%
                  </div>
                  <div class="text-xs text-gray-500">
                    {{ schedule.successful_executions }}/{{ schedule.total_executions }}
                  </div>
                </div>
              </div>
            </td>
            <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
              <div class="flex items-center justify-end gap-2">
                <button
                  v-if="schedule.status === 'active'"
                  @click="pauseSchedule(schedule.id)"
                  class="text-yellow-600 hover:text-yellow-900"
                  :title="t('schedules.list.actions.pause')"
                >
                  <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 9v6m4-6v6m7-3a9 9 0 11-18 0 9 9 0 0118 0z" />
                  </svg>
                </button>
                <button
                  v-else-if="schedule.status === 'paused'"
                  @click="resumeSchedule(schedule.id)"
                  class="text-green-600 hover:text-green-900"
                  :title="t('schedules.list.actions.resume')"
                >
                  <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M14.752 11.168l-3.197-2.132A1 1 0 0010 9.87v4.263a1 1 0 001.555.832l3.197-2.132a1 1 0 000-1.664z" />
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                  </svg>
                </button>
                <button
                  @click="openEditDialog(schedule.id)"
                  class="text-blue-600 hover:text-blue-900"
                  :title="t('schedules.list.actions.edit')"
                >
                  <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z" />
                  </svg>
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Pagination -->
    <div v-if="totalPages > 1" class="mt-6 flex items-center justify-between">
      <div class="text-sm text-gray-700">
        {{ t('schedules.pagination.showing', {
          from: ((currentPage - 1) * pageSize) + 1,
          to: Math.min(currentPage * pageSize, totalSchedules),
          total: totalSchedules
        }) }}
      </div>
      <div class="flex items-center gap-2">
        <button
          @click="previousPage"
          :disabled="currentPage === 1"
          class="px-3 py-2 border border-gray-300 rounded-lg text-sm font-medium transition-colors disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-50"
        >
          {{ t('schedules.pagination.previous') }}
        </button>
        <span class="px-3 py-2 text-sm text-gray-700">
          {{ t('schedules.pagination.page', { current: currentPage, total: totalPages }) }}
        </span>
        <button
          @click="nextPage"
          :disabled="currentPage === totalPages"
          class="px-3 py-2 border border-gray-300 rounded-lg text-sm font-medium transition-colors disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-50"
        >
          {{ t('schedules.pagination.next') }}
        </button>
      </div>
    </div>

    <!-- Success/Error Messages -->
    <div v-if="successMessage" class="mt-4 p-4 bg-green-50 border border-green-200 rounded-lg">
      <p class="text-sm text-green-800">{{ successMessage }}</p>
    </div>
    <div v-if="errorMessage" class="mt-4 p-4 bg-red-50 border border-red-200 rounded-lg">
      <p class="text-sm text-red-800">{{ errorMessage }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { confirmDialog } from '@/composables/useConfirmDialog'
import { matchesSearch } from '@/utils/searchKey'
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSchedules } from '@/composables/scheduling'
import ScheduleStatusBadge from './components/ScheduleStatusBadge.vue'

const { t } = useI18n()

// Composables
const {
  schedules,
  isLoading,
  activeSchedules,
  pausedSchedules,
  failedSchedules,
  totalSchedules,
  currentPage,
  totalPages,
  successMessage,
  errorMessage,
  loadSchedules,
  pauseSchedule,
  resumeSchedule,
  bulkPause,
  bulkResume,
  bulkDelete,
  nextPage,
  previousPage,
  filterByStatus: applyStatusFilter,
} = useSchedules()

// Emit events to parent component
const emit = defineEmits<{
  (e: 'create'): void
  (e: 'edit', scheduleId: string): void
  (e: 'view-details', scheduleId: string): void
}>()

// Dialog handlers that emit to parent
const openCreateDialog = () => {
  emit('create')
}

const openEditDialog = (scheduleId: string) => {
  emit('edit', scheduleId)
}

const openViewDetails = (scheduleId: string) => {
  emit('view-details', scheduleId)
}

// Local state
const searchQuery = ref('')
const selectedStatus = ref<string | null>(null)
const selectedScheduleIds = ref(new Set<string>())
const pageSize = 20

// Computed
const filteredSchedules = computed(() => {
  let result = schedules.value

  // Apply search filter
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    result = result.filter(s =>
      matchesSearch(s.name, query) ||
      matchesSearch(s.description, query) ||
      matchesSearch(s.schedule_type, query)
    )
  }

  return result
})

const paginatedSchedules = computed(() => {
  const start = (currentPage.value - 1) * pageSize
  const end = start + pageSize
  return filteredSchedules.value.slice(start, end)
})

const allSelected = computed(() => {
  return paginatedSchedules.value.length > 0 &&
    paginatedSchedules.value.every(s => selectedScheduleIds.value.has(s.id))
})

// Methods
function filterByStatus(status: string | null) {
  selectedStatus.value = status
  if (status) {
    applyStatusFilter(status as any)
  } else {
    loadSchedules()
  }
}

function showFailedOnly() {
  // Custom filter for failed schedules
  selectedStatus.value = 'failed'
}

function toggleScheduleSelection(id: string) {
  if (selectedScheduleIds.value.has(id)) {
    selectedScheduleIds.value.delete(id)
  } else {
    selectedScheduleIds.value.add(id)
  }
}

function toggleSelectAll() {
  if (allSelected.value) {
    paginatedSchedules.value.forEach(s => selectedScheduleIds.value.delete(s.id))
  } else {
    paginatedSchedules.value.forEach(s => selectedScheduleIds.value.add(s.id))
  }
}

function clearSelection() {
  selectedScheduleIds.value.clear()
}

async function handleBulkPause() {
  await bulkPause(Array.from(selectedScheduleIds.value))
  clearSelection()
}

async function handleBulkResume() {
  await bulkResume(Array.from(selectedScheduleIds.value))
  clearSelection()
}

async function handleBulkDelete() {
  if (await confirmDialog({ message: t('schedules.bulkDelete.confirm', { count: selectedScheduleIds.value.size }), tone: 'danger' })) {
    await bulkDelete(Array.from(selectedScheduleIds.value))
    clearSelection()
  }
}

function formatRelativeTime(timestamp: string): string {
  const date = new Date(timestamp)
  const now = new Date()
  const diff = date.getTime() - now.getTime()
  const days = Math.floor(diff / (1000 * 60 * 60 * 24))
  const hours = Math.floor((diff % (1000 * 60 * 60 * 24)) / (1000 * 60 * 60))
  const minutes = Math.floor((diff % (1000 * 60 * 60)) / (1000 * 60))

  if (diff < 0) return t('schedules.table.overdue')
  if (days > 0) return `in ${days}d ${hours}h`
  if (hours > 0) return `in ${hours}h ${minutes}m`
  return `in ${minutes}m`
}

// Lifecycle
onMounted(() => {
  loadSchedules()
})
</script>

<style scoped>
/* Add any custom styles here */
</style>
