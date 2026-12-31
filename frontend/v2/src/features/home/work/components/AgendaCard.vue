<script setup lang="ts">
import { CalendarDays } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { formatDate, formatDateTime } from '@/lib/format'
import DashboardCard from '../../components/DashboardCard.vue'
import type { AgendaEvent } from '../types'

defineProps<{ events: AgendaEvent[]; loading?: boolean }>()

const { t, locale } = useI18n()

/** All day (a task's due date, a whole-day event) shows the day; the rest, day and time. */
function when(event: AgendaEvent) {
  if (!event.start_time) return event.all_day ? t('myWork.agenda.allDay') : ''
  return (event.all_day ? formatDate : formatDateTime)(event.start_time, locale.value)
}
</script>

<template>
  <DashboardCard :title="t('myWork.agenda.title')" :loading="loading" data-testid="work-agenda">
    <p v-if="!events.length" class="text-sm text-muted-foreground">
      {{ t('myWork.agenda.empty') }}
    </p>
    <ul v-else class="grid gap-3">
      <li v-for="(event, i) in events" :key="i" class="flex items-start gap-3">
        <span
          class="flex size-7 shrink-0 items-center justify-center rounded-md bg-primary/10 text-primary"
          aria-hidden="true"
        >
          <CalendarDays class="size-4" />
        </span>
        <div class="min-w-0">
          <p class="text-sm font-medium wrap-anywhere">{{ event.title }}</p>
          <p class="text-xs wrap-anywhere text-muted-foreground">
            {{ [when(event), event.location].filter(Boolean).join(' · ') }}
          </p>
        </div>
      </li>
    </ul>
  </DashboardCard>
</template>
