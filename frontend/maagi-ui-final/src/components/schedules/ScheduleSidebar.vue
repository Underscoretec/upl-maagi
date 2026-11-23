<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useTranslation } from 'i18next-vue'
import { useRouter } from 'vue-router'
import { schedulesApi } from '@/services/schedulesApi'
import type { UpcomingSchedule, ScheduleDefinition } from '@/types/schedule'
import { Clock, Calendar, CheckSquare, Square } from 'lucide-vue-next'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import Button from '@/components/ui/Button.vue'

const props = defineProps<{
  scheduleDefinitions: ScheduleDefinition[]
  selectedTypes: string[]
}>()

const emit = defineEmits<{
  (e: 'update:selectedTypes', types: string[]): void
}>()

const { t } = useTranslation()
const router = useRouter()

const upcomingSchedules = ref<UpcomingSchedule[]>([])
const isLoading = ref(true)
const hours = ref(168) // Show schedules for next 7 days

const loadUpcomingSchedules = async () => {
  isLoading.value = true
  try {
    const response = await schedulesApi.getUpcomingSchedules(hours.value)
    upcomingSchedules.value = response.data.schedules || []
  } catch (error) {
    console.error('Failed to load upcoming schedules:', error)
    upcomingSchedules.value = []
  } finally {
    isLoading.value = false
  }
}

const formatTimeUntil = (timeUntil: string) => {
  return timeUntil || 'Soon'
}

const formatDateTime = (dateString: string) => {
  const date = new Date(dateString)
  return date.toLocaleString('en-GB', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

const handleScheduleClick = (scheduleId: string) => {
  router.push(`/schedules/${scheduleId}`)
}

const toggleType = (typeId: string) => {
  const newTypes = props.selectedTypes.includes(typeId)
    ? props.selectedTypes.filter(id => id !== typeId)
    : [...props.selectedTypes, typeId]
  emit('update:selectedTypes', newTypes)
}

const toggleAll = () => {
  if (props.selectedTypes.length === props.scheduleDefinitions.length) {
    emit('update:selectedTypes', [])
  } else {
    emit('update:selectedTypes', props.scheduleDefinitions.map(d => d.id))
  }
}

onMounted(() => {
  loadUpcomingSchedules()
})
</script>

<template>
  <div class="space-y-6 h-full flex flex-col">
    <!-- Upcoming & Overdue Panel -->
    <Card class="border border-zinc-200 shadow-sm rounded-xl overflow-hidden flex-1 flex flex-col min-h-[300px]">
      <CardHeader class="pb-3 border-b border-zinc-100 bg-zinc-50/50">
        <CardTitle class="text-sm font-semibold text-zinc-900 flex items-center gap-2">
          <Clock class="w-4 h-4 text-primary" />
          {{ t('schedules.sidebar.upcomingTitle', 'Upcoming & Overdue') }}
        </CardTitle>
      </CardHeader>
      <CardContent class="p-0 flex-1 overflow-y-auto custom-scrollbar">
        <div v-if="isLoading" class="p-4 space-y-3">
          <div v-for="i in 3" :key="i" class="flex gap-3">
            <Skeleton class="h-10 w-10 rounded-lg" />
            <div class="flex-1 space-y-2">
              <Skeleton class="h-4 w-3/4" />
              <Skeleton class="h-3 w-1/2" />
            </div>
          </div>
        </div>

        <div v-else-if="upcomingSchedules.length === 0" class="p-8 text-center">
          <Calendar class="w-10 h-10 text-zinc-300 mx-auto mb-3" />
          <p class="text-sm text-zinc-500">{{ t('schedules.sidebar.noUpcoming', 'No upcoming events') }}</p>
        </div>

        <div v-else class="divide-y divide-zinc-100">
          <div
            v-for="schedule in upcomingSchedules"
            :key="schedule.schedule_id"
            @click="handleScheduleClick(schedule.schedule_id)"
            class="p-4 hover:bg-zinc-50 cursor-pointer transition-colors group relative"
          >
            <!-- Left accent border on hover -->
            <div class="absolute left-0 top-0 bottom-0 w-1 bg-primary-500 opacity-0 group-hover:opacity-100 transition-opacity"></div>

            <div class="flex items-start gap-3 pl-2">
              <div class="flex-1 min-w-0">
                <h4 class="text-sm font-medium text-zinc-900 truncate group-hover:text-primary-700 transition-colors">
                  {{ schedule.schedule_name }}
                </h4>
                <p v-if="schedule.schedule_type" class="text-xs text-zinc-500 mt-1 flex items-center gap-1">
                  {{ t(`schedules.types.${schedule.schedule_type}`, schedule.schedule_type) }}
                </p>
              </div>
              <div class="text-right shrink-0">
                <span class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-primary-50 text-primary-700">
                  {{ formatTimeUntil(schedule.time_until_run) }}
                </span>
                <p class="text-[10px] text-zinc-400 mt-1">
                  {{ formatDateTime(schedule.next_run_at) }}
                </p>
              </div>
            </div>
          </div>
        </div>
      </CardContent>
    </Card>

    <!-- Filter Checklist -->
    <Card class="border border-zinc-200 shadow-sm rounded-xl overflow-hidden">
      <CardHeader class="pb-3 border-b border-zinc-100 bg-zinc-50/50 flex flex-row items-center justify-between">
        <CardTitle class="text-sm font-semibold text-zinc-900">
          {{ t('schedules.sidebar.filtersTitle', 'Filter Types') }}
        </CardTitle>
        <button
          @click="toggleAll"
          class="text-xs text-primary hover:text-primary-700 font-medium"
        >
          {{ selectedTypes.length === scheduleDefinitions.length ? t('common.unselectAll', 'Unselect All') : t('common.selectAll', 'Select All') }}
        </button>
      </CardHeader>
      <CardContent class="p-2">
        <div class="space-y-1">
          <div
            v-for="def in scheduleDefinitions"
            :key="def.id"
            @click="toggleType(def.id)"
            class="flex items-center gap-3 p-2 rounded-lg hover:bg-zinc-50 cursor-pointer transition-colors"
          >
            <div
              class="w-4 h-4 rounded border flex items-center justify-center transition-colors"
              :class="selectedTypes.includes(def.id) ? 'bg-primary border-primary' : 'border-zinc-300 bg-white'"
            >
              <CheckSquare v-if="selectedTypes.includes(def.id)" class="w-3 h-3 text-white" />
            </div>

            <div class="flex items-center gap-2 flex-1">
              <div
                class="w-2 h-2 rounded-full shrink-0"
                :style="{ backgroundColor: (def.metadata as any)?.color || '#3B82F6' }"
              ></div>
              <span class="text-sm text-zinc-700 truncate">{{ t(`schedules.types.${def.schedule_type}`, def.name) }}</span>
            </div>
          </div>
        </div>
      </CardContent>
    </Card>
  </div>
</template>

<style scoped>
.custom-scrollbar::-webkit-scrollbar {
  width: 4px;
}
.custom-scrollbar::-webkit-scrollbar-track {
  background: transparent;
}
.custom-scrollbar::-webkit-scrollbar-thumb {
  background-color: #cbd5e1;
  border-radius: 20px;
}
</style>
