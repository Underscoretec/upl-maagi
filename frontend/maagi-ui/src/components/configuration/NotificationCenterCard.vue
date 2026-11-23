<template>
  <div class="bg-white shadow rounded-lg">
    <div class="px-6 py-5">
      <div class="flex items-center justify-between mb-4">
        <div class="flex items-center gap-3">
          <div class="p-2 bg-amber-50 rounded-lg">
            <svg class="w-6 h-6 text-amber-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 17h5l-1.405-1.405A2.032 2.032 0 0118 14.158V11a6.002 6.002 0 00-4-5.659V5a2 2 0 10-4 0v.341C7.67 6.165 6 8.388 6 11v3.159c0 .538-.214 1.055-.595 1.436L4 17h5m6 0v1a3 3 0 11-6 0v-1m6 0H9" />
            </svg>
          </div>
          <h3 class="text-lg font-semibold text-gray-900">{{ t('configuration.notifications.title') }}</h3>
        </div>
        <span
          v-if="activeSchedulesCount > 0"
          class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-green-100 text-green-800">
          ✅ {{ activeSchedulesCount }} {{ t('configuration.notifications.badgeActive') }}
        </span>
        <span
          v-else
          class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-gray-100 text-gray-800">
          ℹ️ {{ t('configuration.notifications.badgeNoSchedules') }}
        </span>
      </div>

      <div class="space-y-3">
        <div class="text-sm text-gray-600">
          <p v-if="scheduleStore.isLoadingSchedules">{{ t('configuration.notifications.loading') }}</p>
          <template v-else>
            <p>{{ t('configuration.notifications.activeSchedules', activeSchedulesCount) }}</p>
            <p>{{ t('configuration.notifications.pausedSchedules', pausedSchedulesCount) }}</p>
            <p>{{ t('configuration.notifications.totalSchedules', scheduleStore.totalSchedules) }}</p>
            <p v-if="successRate !== null">{{ t('configuration.notifications.successRate', { rate: successRate }) }}</p>
          </template>
        </div>
        <div class="pt-3 border-t border-gray-200">
          <p class="text-sm text-gray-600">
            <span v-if="totalExecutions > 0">{{ t('configuration.notifications.totalExecutions', totalExecutions) }}</span>
            <span v-else>{{ t('configuration.notifications.noExecutions') }}</span>
          </p>
        </div>
      </div>

      <div class="mt-5 pt-5 border-t border-gray-200 space-y-2">
        <button
          @click="configureSchedules"
          class="w-full inline-flex justify-center items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700">
          {{ t('configuration.notifications.configureSchedules') }}
        </button>
        <button
          @click="viewActivity"
          class="w-full text-sm font-medium text-blue-600 hover:text-blue-700 flex items-center justify-center gap-1">
          {{ t('configuration.notifications.viewActivity') }}
          <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
          </svg>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useScheduleStore } from '@/stores/scheduling'
import { useRouter } from 'vue-router'

const { t } = useI18n()

const scheduleStore = useScheduleStore()
const router = useRouter()

// Computed properties
const activeSchedulesCount = computed(() => scheduleStore.activeSchedules.length)
const pausedSchedulesCount = computed(() => scheduleStore.pausedSchedules.length)
const totalExecutions = computed(() => scheduleStore.totalExecutionCount)
const successRate = computed(() => {
  const rate = scheduleStore.overallSuccessRate
  return rate > 0 ? Math.round(rate * 100) / 100 : null
})

// Fetch schedules on mount
onMounted(async () => {
  try {
    await scheduleStore.fetchSchedules()
  } catch (error) {
    console.error('Failed to load schedules:', error)
  }
})

// Actions
const configureSchedules = () => {
  router.push({ name: 'schedules' })
}

const viewActivity = () => {
  router.push({ name: 'schedules' })
}
</script>
