<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useTranslation } from 'i18next-vue'
import { useRouter } from 'vue-router'
import { schedulesApi } from '@/services/schedulesApi'
import type { UpcomingSchedule } from '@/types/schedule'
import { Clock, Calendar, Plus } from 'lucide-vue-next'
import { Skeleton } from '@/components/ui/skeleton'

const { t } = useTranslation()
const router = useRouter()

const upcomingSchedules = ref<UpcomingSchedule[]>([])
const isLoading = ref(true)

/**
 * Fetch with a large window (1 year) so we always get the next
 * upcoming schedule regardless of how far away it is.
 */
const loadUpcomingSchedules = async () => {
  isLoading.value = true
  try {
    const response = await schedulesApi.getUpcomingSchedules(24 * 365)
    upcomingSchedules.value = response.data.schedules || []
  } catch (error) {
    console.error('Failed to load upcoming schedules:', error)
    upcomingSchedules.value = []
  } finally {
    isLoading.value = false
  }
}

const formatTimeUntil = (timeUntil: string) => {
  return timeUntil || t('common.soon', 'Soon')
}

const formatDateTime = (dateString: string) => {
  const date = new Date(dateString)
  const now = new Date()
  const diffMs = date.getTime() - now.getTime()
  const diffMinutes = Math.floor(diffMs / (1000 * 60))
  const diffHours = Math.floor(diffMs / (1000 * 60 * 60))
  const diffDays = Math.floor(diffMs / (1000 * 60 * 60 * 24))

  if (diffMinutes <= 0) return t('common.now', 'Now')
  if (diffMinutes < 60) return t('common.inMinutes', 'In {{count}} min', { count: diffMinutes })
  if (diffHours < 24) return t('common.inHoursMinutes', 'In {{h}}h {{m}}m', { h: diffHours, m: diffMinutes % 60 })
  if (diffDays === 1) return t('common.tomorrow', 'Tomorrow')
  if (diffDays < 7) return t('common.inDays', 'In {{count}} days', { count: diffDays })
  return date.toLocaleDateString('en-GB', { day: '2-digit', month: 'short', year: 'numeric' })
}

const handleViewAll = () => {
  router.push('/schedules')
}

const handleScheduleClick = (scheduleId: string) => {
  router.push(`/schedules/${scheduleId}`)
}

onMounted(() => {
  loadUpcomingSchedules()
  const interval = setInterval(() => { loadUpcomingSchedules() }, 5 * 60 * 1000)
  return () => clearInterval(interval)
})
</script>

<template>
  <div class="flex flex-col h-full">
    <!-- Header -->
    <div class="flex justify-between items-center mb-4 shrink-0">
      <h3 class="text-lg font-semibold text-zinc-900">{{ t('schedules.upcoming', 'Schedules') }}</h3>
      <button
        @click="handleViewAll"
        class="text-sm font-medium text-primary hover:text-primary-700 transition-colors"
      >
        {{ t('common.viewAll', 'View All') }}
      </button>
    </div>

    <!-- White card body -->
    <div class="flex-1 bg-white rounded-3xl border border-zinc-100 shadow-sm p-6 flex flex-col">

      <!-- Loading state -->
      <div v-if="isLoading" class="flex-1 flex flex-col gap-4">
        <div v-for="i in 3" :key="i" class="flex items-center gap-3">
          <div class="h-10 w-10 rounded-xl bg-zinc-100 animate-pulse shrink-0" />
          <div class="flex-1 space-y-2">
            <div class="h-4 w-3/4 bg-zinc-100 rounded animate-pulse" />
            <div class="h-3 w-1/2 bg-zinc-100 rounded animate-pulse" />
          </div>
        </div>
      </div>

      <!-- Empty state -->
      <div v-else-if="upcomingSchedules.length === 0" class="flex-1 flex flex-col items-center justify-center text-center">
        <div class="w-14 h-14 bg-primary-50 border border-primary-100 rounded-2xl flex items-center justify-center mx-auto mb-5">
          <Calendar class="w-7 h-7 text-primary-500" />
        </div>
        <h4 class="text-zinc-900 font-semibold text-base mb-1">{{ t('schedules.emptyTitle', 'Clear Skies') }}</h4>
        <p class="text-zinc-400 text-xs leading-relaxed max-w-[200px] mx-auto mb-6">
          {{ t('schedules.noUpcomingMessage', 'You have no upcoming maintenance checks or tours scheduled.') }}
        </p>
        <button
          @click="handleViewAll"
          class="w-full py-3 bg-primary hover:bg-primary-700 text-white rounded-2xl text-sm font-medium transition-all flex items-center justify-center gap-2"
        >
          <Plus class="w-4 h-4" />
          {{ t('schedules.createSchedule', 'Create Schedule') }}
        </button>
      </div>

      <!-- Schedule list -->
      <div v-else class="flex-1 flex flex-col justify-between">
        <div class="space-y-1">
          <div
            v-for="schedule in upcomingSchedules.slice(0, 5)"
            :key="schedule.schedule_id"
            @click="handleScheduleClick(schedule.schedule_id)"
            class="flex items-center gap-3 p-3 rounded-xl cursor-pointer hover:bg-zinc-50 transition-colors"
          >
            <div class="w-9 h-9 rounded-xl bg-primary-50 text-primary flex items-center justify-center shrink-0">
              <Clock class="w-4 h-4" />
            </div>
            <div class="flex-1 min-w-0">
              <h4 class="text-sm font-medium text-zinc-900 leading-tight truncate">{{ schedule.schedule_name }}</h4>
              <p class="text-xs text-zinc-400 mt-0.5 truncate">{{ schedule.schedule_type }}</p>
            </div>
            <span class="shrink-0 px-2 py-1 bg-primary-50 text-primary text-[10px] font-medium rounded-lg ml-1">
              {{ formatTimeUntil(schedule.time_until_run) }}
            </span>
          </div>
        </div>

        <!-- Filler when few schedules -->
        <div v-if="upcomingSchedules.length < 3" class="flex-1 flex flex-col items-center justify-center py-4 gap-1">
          <Calendar class="w-5 h-5 text-zinc-300 mb-1" />
          <p class="text-[10px] text-zinc-400 font-medium text-center">
            {{ t('schedules.widget.noMoreUpcoming', 'No further events scheduled') }}
          </p>
        </div>

        <!-- CTA -->
        <button
          @click="handleViewAll"
          class="w-full py-3 bg-zinc-50 border border-zinc-200 text-zinc-700 rounded-2xl text-sm font-medium hover:bg-zinc-100 transition-all flex items-center justify-center gap-2 shrink-0 mt-4"
        >
          {{ t('schedules.viewAll', 'View All Schedules') }}
        </button>
      </div>
    </div>
  </div>
</template>
