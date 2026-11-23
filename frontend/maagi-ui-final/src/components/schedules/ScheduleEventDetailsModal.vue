<script setup lang="ts">
import { computed } from 'vue'
import { useTranslation } from 'i18next-vue'
import { useRouter } from 'vue-router'
import type { TenantSchedule, ScheduleDefinition } from '@/types/schedule'
import { Calendar, Clock, MapPin, Repeat, Edit, FileText, CheckCircle, XCircle, AlertCircle } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'

interface Props {
  isOpen: boolean
  schedule: TenantSchedule | null
  scheduleDefinition?: ScheduleDefinition | null
}

const props = defineProps<Props>()
const emit = defineEmits<{
  close: []
  edit: [schedule: TenantSchedule]
}>()

const { t } = useTranslation()
const router = useRouter()

const formatDate = (dateString: string | null | undefined) => {
  if (!dateString) return '-'
  return new Date(dateString).toLocaleString('en-GB', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

const getCronDescription = (cronExpression: string | null | undefined): string => {
  if (!cronExpression || cronExpression.trim() === '') {
    return ''
  }

  const parts = cronExpression.trim().split(/\s+/)
  if (parts.length !== 5) {
    return ''
  }

  const [minute, hour, day, month, weekday] = parts

  // Validate all parts exist
  if (!minute || !hour || !day || !month || !weekday) {
    return ''
  }

  const hour24 = parseInt(hour)
  if (isNaN(hour24)) return ''

  const hour12 = hour24 === 0 ? 12 : hour24 > 12 ? hour24 - 12 : hour24
  const amPm = hour24 >= 12 ? 'PM' : 'AM'
  const min = parseInt(minute) || 0
  const timeStr = `${hour12}:${min.toString().padStart(2, '0')} ${amPm}`

  const weekdayNames = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday']
  const weekdayShortNames = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat']

  if (day === '*' && month === '*' && weekday === '*') {
    return `Daily at ${timeStr}`
  }

  if (day === '*' && month === '*' && weekday !== '*') {
    if (weekday.includes(',')) {
      const days = weekday.split(',').map(d => {
        const dayNum = parseInt(d.trim())
        return !isNaN(dayNum) && dayNum >= 0 && dayNum <= 6 ? weekdayShortNames[dayNum] : null
      }).filter(Boolean)
      return days.length > 0 ? `Weekly on ${days.join(', ')} at ${timeStr}` : `Weekly at ${timeStr}`
    } else {
      const dayNum = parseInt(weekday)
      if (!isNaN(dayNum) && dayNum >= 0 && dayNum <= 6) {
        return `Every ${weekdayNames[dayNum]} at ${timeStr}`
      }
      return `Weekly at ${timeStr}`
    }
  }

  if (day !== '*' && month === '*' && weekday === '*') {
    const dayNum = parseInt(day)
    if (!isNaN(dayNum)) {
      const suffix = dayNum >= 11 && dayNum <= 13 ? 'th' :
                     dayNum % 10 === 1 ? 'st' :
                     dayNum % 10 === 2 ? 'nd' :
                     dayNum % 10 === 3 ? 'rd' : 'th'
      return `Monthly on ${dayNum}${suffix} at ${timeStr}`
    }
    return `Monthly at ${timeStr}`
  }

  if (day !== '*' && month !== '*' && weekday === '*') {
    const monthNames = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec']
    const dayNum = parseInt(day)
    const monthNum = parseInt(month)
    if (!isNaN(dayNum) && !isNaN(monthNum) && monthNum >= 1 && monthNum <= 12) {
      const suffix = dayNum >= 11 && dayNum <= 13 ? 'th' :
                     dayNum % 10 === 1 ? 'st' :
                     dayNum % 10 === 2 ? 'nd' :
                     dayNum % 10 === 3 ? 'rd' : 'th'
      return `Yearly on ${monthNames[monthNum - 1]} ${dayNum}${suffix} at ${timeStr}`
    }
    return `Yearly at ${timeStr}`
  }

  return `Recurring at ${timeStr}`
}

const scheduleDefinitionName = computed(() => {
  if (props.scheduleDefinition) {
    return props.scheduleDefinition.name || props.scheduleDefinition.description || props.schedule?.schedule_type || 'general'
  }
  return props.schedule?.schedule_type || 'general'
})

const handleEdit = () => {
  if (props.schedule) {
    emit('edit', props.schedule)
  }
  emit('close')
}

const handleViewDetails = () => {
  if (props.schedule) {
    router.push(`/schedules/${props.schedule.id}`)
    emit('close')
  }
}
</script>

<template>
  <Dialog :open="isOpen" @update:open="(val) => !val && emit('close')">
    <DialogContent class="max-w-[600px] p-0 overflow-hidden gap-0 rounded-3xl">
      <!-- Header Section -->
      <div class="p-6 pb-4">
        <DialogHeader class="space-y-4">
          <DialogTitle class="text-2xl font-bold text-zinc-900">
            {{ schedule?.event_title || schedule?.name || t('schedules.details', 'Schedule Details') }}
          </DialogTitle>

          <div v-if="schedule" class="flex items-center gap-3">
            <!-- Status Badge -->
            <span
              :class="[
                'px-3 py-1 rounded-full text-sm font-medium',
                schedule.status === 'active' ? 'bg-primary-100 text-primary-700' :
                schedule.status === 'paused' ? 'bg-amber-100 text-amber-800' :
                schedule.status === 'completed' ? 'bg-primary-100 text-primary-700' :
                'bg-zinc-100 text-zinc-800'
              ]"
            >
              {{ t(`schedules.status.${schedule.status}`, schedule.status) }}
            </span>
            <!-- Type Badge -->
            <span class="px-3 py-1 rounded-full text-sm font-medium border border-zinc-200 text-zinc-600">
              {{ schedule.occurrence_type === 'recurring' ? t('schedules.recurring', 'Recurring') : t('schedules.oneTime', 'One-time') }}
            </span>
          </div>
        </DialogHeader>

        <!-- Info Grid -->
        <div v-if="schedule" class="grid grid-cols-2 gap-y-6 gap-x-4 mt-8">
          <!-- Type -->
          <div class="flex items-start gap-3">
            <div class="mt-0.5 text-zinc-400">
              <FileText class="w-5 h-5" />
            </div>
            <div>
              <div class="text-sm font-semibold text-zinc-900 mb-0.5">
                {{ t('schedules.type', 'Type de planification') }}
              </div>
              <div class="text-sm text-zinc-600">{{ scheduleDefinitionName }}</div>
            </div>
          </div>

          <!-- Timezone -->
          <div class="flex items-start gap-3">
            <div class="mt-0.5 text-zinc-400">
              <MapPin class="w-5 h-5" />
            </div>
            <div>
              <div class="text-sm font-semibold text-zinc-900 mb-0.5">
                {{ t('schedules.timezone', 'Fuseau horaire') }}
              </div>
              <div class="text-sm text-zinc-600">{{ schedule.timezone }}</div>
            </div>
          </div>

          <!-- Next Run -->
          <div v-if="schedule.next_run_at" class="flex items-start gap-3">
            <div class="mt-0.5 text-zinc-400">
              <Clock class="w-5 h-5" />
            </div>
            <div>
              <div class="text-sm font-semibold text-zinc-900 mb-0.5">
                {{ t('schedules.nextRun', 'Prochaine exécution') }}
              </div>
              <div class="text-sm text-zinc-600">{{ formatDate(schedule.next_run_at) }}</div>
            </div>
          </div>

          <!-- Recurrence (if applicable) -->
          <div v-if="schedule.cron_expression && schedule.occurrence_type === 'recurring'" class="flex items-start gap-3">
            <div class="mt-0.5 text-zinc-400">
              <Repeat class="w-5 h-5" />
            </div>
            <div>
              <div class="text-sm font-semibold text-zinc-900 mb-0.5">
                {{ t('schedules.recurrencePattern', 'Recurrence') }}
              </div>
              <div class="text-sm text-zinc-600">{{ getCronDescription(schedule.cron_expression) }}</div>
            </div>
          </div>
        </div>

        <!-- Execution Stats -->
        <div v-if="schedule" class="mt-8">
          <h3 class="text-sm font-semibold text-zinc-900 mb-4">
            {{ t('schedules.executionStats', 'Statistiques d\'exécution') }}
          </h3>
          <div class="grid grid-cols-4 gap-4">
            <!-- Total -->
            <div class="flex flex-col items-center justify-center p-4 rounded-xl bg-zinc-50/50">
              <span class="text-xs text-zinc-500 mb-1">{{ t('schedules.totalExecutions', 'Total') }}</span>
              <span class="text-2xl font-bold text-zinc-900">{{ schedule.total_executions }}</span>
            </div>

            <!-- Successful -->
            <div class="flex flex-col items-center justify-center p-4 rounded-xl bg-primary-50/50">
              <span class="text-xs text-zinc-500 mb-1">{{ t('schedules.successfulExecutions', 'Réussies') }}</span>
              <span class="text-2xl font-bold text-primary">{{ schedule.successful_executions }}</span>
            </div>

            <!-- Failed -->
            <div class="flex flex-col items-center justify-center p-4 rounded-xl bg-rose-50/50">
              <span class="text-xs text-zinc-500 mb-1">{{ t('schedules.failedExecutions', 'Échouées') }}</span>
              <span class="text-2xl font-bold text-rose-600">{{ schedule.failed_executions }}</span>
            </div>

            <!-- Success Rate -->
            <div class="flex flex-col items-center justify-center p-4 rounded-xl bg-primary-50/50">
              <span class="text-xs text-zinc-500 mb-1 text-center">{{ t('schedules.successRate', 'Taux de réussite') }}</span>
              <span class="text-2xl font-bold text-primary">{{ Math.round(schedule.success_rate) }}%</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Footer Actions -->
      <div class="p-6 pt-4 border-t border-zinc-100 flex items-center justify-end gap-3 bg-white">
        <Button variant="outline" class="border-zinc-200 text-zinc-700 hover:bg-zinc-50 h-10 px-4" @click="emit('close')">
          {{ t('common.close', 'Close') }}
        </Button>
        <Button variant="outline" class="border-zinc-200 text-zinc-700 hover:bg-zinc-50 h-10 px-4" @click="handleViewDetails">
          {{ t('common.viewDetails', 'View Details') }}
        </Button>
        <Button class="bg-primary hover:bg-primary-700 text-white h-10 px-4 gap-2" @click="handleEdit">
          <Edit class="w-4 h-4" />
          {{ t('schedules.actions.edit', 'Modifier') }}
        </Button>
      </div>
    </DialogContent>
  </Dialog>
</template>
