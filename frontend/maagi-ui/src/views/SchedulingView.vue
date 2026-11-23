<template>
  <div class="scheduling-view min-h-screen bg-gray-50">
    <!-- Page Header -->
    <div class="bg-white border-b border-gray-200 sticky top-0 z-10">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-6">
        <div class="flex items-center justify-between">
          <div>
            <h1 class="text-3xl font-bold text-gray-900">
              {{ pageTitle }}
            </h1>
            <p class="mt-2 text-sm text-gray-600">
              {{ pageDescription }}
            </p>
          </div>

          <!-- Quick Stats -->
          <div v-if="currentView === 'list'" class="flex items-center gap-6">
            <div class="text-center">
              <div class="text-2xl font-bold text-blue-600">{{ scheduleStore.totalSchedules }}</div>
              <div class="text-xs text-gray-600">{{ t('schedules.stats.total') }}</div>
            </div>
            <div class="text-center">
              <div class="text-2xl font-bold text-green-600">{{ scheduleStore.activeSchedules.length }}</div>
              <div class="text-xs text-gray-600">{{ t('schedules.stats.active') }}</div>
            </div>
            <div class="text-center">
              <div class="text-2xl font-bold text-yellow-600">{{ scheduleStore.pausedSchedules.length }}</div>
              <div class="text-xs text-gray-600">{{ t('schedules.stats.paused') }}</div>
            </div>
            <div v-if="scheduleStore.failedSchedules.length > 0" class="text-center">
              <div class="text-2xl font-bold text-red-600">{{ scheduleStore.failedSchedules.length }}</div>
              <div class="text-xs text-gray-600">{{ t('schedules.stats.withFailures') }}</div>
            </div>
          </div>

          <!-- Back Button (Detail View) -->
          <button
            v-if="currentView === 'detail'"
            @click="navigateToList"
            class="inline-flex items-center px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-lg hover:bg-gray-50 transition-colors"
          >
            <svg class="w-4 h-4 mr-2" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7" />
            </svg>
            {{ t('schedules.detail.backToList') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Main Content -->
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <!-- List View -->
      <div v-if="currentView === 'list'">
        <ScheduleList
          @create="handleCreate"
          @edit="handleEdit"
          @view-details="handleViewDetails"
        />
      </div>

      <!-- Detail View -->
      <div v-else-if="currentView === 'detail' && selectedScheduleId">
        <ScheduleDetail
          :schedule-id="selectedScheduleId"
          @edit="handleEdit"
          @deleted="handleDeleted"
        />
      </div>

      <!-- Error State -->
      <div v-else class="bg-white rounded-lg shadow-sm border border-gray-200 p-12 text-center">
        <svg class="mx-auto h-12 w-12 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
        </svg>
        <p class="mt-4 text-gray-600">{{ t('common.somethingWentWrong') }}</p>
        <button
          @click="navigateToList"
          class="mt-4 px-4 py-2 text-sm font-medium text-white bg-blue-600 rounded-lg hover:bg-blue-700 transition-colors"
        >
          {{ t('schedules.detail.backToList') }}
        </button>
      </div>
    </div>

    <!-- Schedule Form Modal -->
    <ScheduleForm
      :is-open="isFormOpen"
      :schedule-id="editScheduleId"
      @close="handleFormClose"
      @success="handleFormSuccess"
    />

    <!-- Success Toast Notification -->
    <Transition
      enter-active-class="transform ease-out duration-300 transition"
      enter-from-class="translate-y-2 opacity-0 sm:translate-y-0 sm:translate-x-2"
      enter-to-class="translate-y-0 opacity-100 sm:translate-x-0"
      leave-active-class="transition ease-in duration-100"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0"
    >
      <div
        v-if="showSuccessToast"
        class="fixed bottom-0 right-0 mb-4 mr-4 max-w-sm w-full bg-white shadow-lg rounded-lg pointer-events-auto ring-1 ring-black ring-opacity-5 overflow-hidden z-50"
      >
        <div class="p-4">
          <div class="flex items-start">
            <div class="flex-shrink-0">
              <svg class="h-6 w-6 text-green-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
            </div>
            <div class="ml-3 w-0 flex-1 pt-0.5">
              <p class="text-sm font-medium text-gray-900">{{ successMessage }}</p>
            </div>
            <div class="ml-4 flex-shrink-0 flex">
              <button
                @click="showSuccessToast = false"
                class="bg-white rounded-md inline-flex text-gray-400 hover:text-gray-500 focus:outline-none"
              >
                <svg class="h-5 w-5" viewBox="0 0 20 20" fill="currentColor">
                  <path fill-rule="evenodd" d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z" clip-rule="evenodd" />
                </svg>
              </button>
            </div>
          </div>
        </div>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useScheduleStore } from '@/stores/scheduling'
import {
  ScheduleList,
  ScheduleForm,
  ScheduleDetail,
} from '@/components/scheduling'

// Router
const route = useRoute()
const router = useRouter()
const { t } = useI18n()

// Store
const scheduleStore = useScheduleStore()

// View state
type ViewMode = 'list' | 'detail'
const currentView = ref<ViewMode>('list')
const selectedScheduleId = ref<string | null>(null)

// Form state
const isFormOpen = ref(false)
const editScheduleId = ref<string | null>(null)

// Success notification
const showSuccessToast = ref(false)
const successMessage = ref('')
let toastTimeout: NodeJS.Timeout | null = null

// Computed
const pageTitle = computed(() => {
  if (currentView.value === 'detail') {
    const schedule = scheduleStore.currentSchedule
    return schedule?.name || t('schedules.detail.title', 'Schedule Details')
  }
  return t('schedules.title', 'Schedules')
})

const pageDescription = computed(() => {
  if (currentView.value === 'detail') {
    return t('schedules.detail.title', 'Schedule Details')
  }
  return t('schedules.subtitle', 'Manage automated notifications and recurring tasks')
})

// Navigation handlers
function navigateToList() {
  currentView.value = 'list'
  selectedScheduleId.value = null
  router.push({ name: 'schedules' })
}

function navigateToDetail(scheduleId: string) {
  currentView.value = 'detail'
  selectedScheduleId.value = scheduleId
  router.push({ name: 'schedule-detail', params: { id: scheduleId } })
}

// Action handlers
function handleCreate() {
  editScheduleId.value = null
  isFormOpen.value = true
}

function handleEdit(scheduleId: string) {
  editScheduleId.value = scheduleId
  isFormOpen.value = true
}

function handleViewDetails(scheduleId: string) {
  navigateToDetail(scheduleId)
}

function handleDeleted() {
  showSuccess(t('schedules.messages.deleteSuccess'))
  navigateToList()
}

function handleFormClose() {
  isFormOpen.value = false
  editScheduleId.value = null
}

function handleFormSuccess() {
  const message = editScheduleId.value
    ? t('schedules.messages.updateSuccess')
    : t('schedules.messages.createSuccess')

  showSuccess(message)

  // Refresh the list
  scheduleStore.fetchSchedules()

  // If we're in detail view and editing the current schedule, refresh it
  if (currentView.value === 'detail' && editScheduleId.value === selectedScheduleId.value) {
    if (selectedScheduleId.value) {
      scheduleStore.fetchSchedule(selectedScheduleId.value)
    }
  }
}

function showSuccess(message: string) {
  successMessage.value = message
  showSuccessToast.value = true

  // Auto-hide after 5 seconds
  if (toastTimeout) {
    clearTimeout(toastTimeout)
  }
  toastTimeout = setTimeout(() => {
    showSuccessToast.value = false
  }, 5000)
}

// Route handling
function handleRouteChange() {
  const routeName = route.name
  const scheduleId = route.params.id as string | undefined

  if (routeName === 'schedule-detail' && scheduleId) {
    navigateToDetail(scheduleId)
  } else {
    currentView.value = 'list'
    selectedScheduleId.value = null
  }
}

// Lifecycle
onMounted(() => {
  // Load initial data
  scheduleStore.fetchDefinitions()
  scheduleStore.fetchSchedules()

  // Handle initial route
  handleRouteChange()
})

// Watch route changes
import { watch } from 'vue'
watch(() => route.params.id, () => {
  handleRouteChange()
})

// Cleanup
import { onUnmounted } from 'vue'
onUnmounted(() => {
  if (toastTimeout) {
    clearTimeout(toastTimeout)
  }
})
</script>

<style scoped>
/* Additional styles if needed */
</style>
