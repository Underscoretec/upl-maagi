<script setup lang="ts">
import { computed, nextTick, ref, useTemplateRef } from 'vue'
import { keepPreviousData, useQuery } from '@tanstack/vue-query'
import { CalendarClock, ClipboardList, Plus, TriangleAlert, Users } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import StatCard from '@/components/StatCard.vue'
import { Button } from '@/components/ui/button'
import { useAuthStore } from '@/features/auth/store'
import { onNotificationSignal } from '@/features/notifications'
import { formatDateTime, formatNumber } from '@/lib/format'
import DashboardError from '../components/DashboardError.vue'
import LiveBadge from '../components/LiveBadge.vue'
import QuickActionsCard from '../components/QuickActionsCard.vue'
import { useHomeLive } from '../composables/useHomeLive'
import { getMyWork, getWorkQueue, workKeys } from '../work/api'
import AgendaCard from '../work/components/AgendaCard.vue'
import NewTaskDialog from '../work/components/NewTaskDialog.vue'
import WorkQueueCard from '../work/components/WorkQueueCard.vue'
import { useWorkFilters } from '../work/useWorkFilters'

/** Home → My work: the signed-in person's queue, agenda and figures. */
const { t, locale } = useI18n()
const auth = useAuthStore()
const { scope } = useWorkFilters()

// Maintenance cases are on the board; a notification usually means new work.
const live = useHomeLive(
  [workKeys.all],
  [{ path: '/realtime/sse/maintenance', signals: ['maintenance_update'] }],
)
onNotificationSignal(live.signal)

const summary = useQuery({
  queryKey: workKeys.summary(),
  queryFn: ({ signal }) => getMyWork(signal),
})
// Same key as the queue card, so this is one request: every scope answers with all the counts.
const queue = useQuery({
  queryKey: computed(() => workKeys.queue(scope.value)),
  queryFn: ({ signal }) => getWorkQueue(scope.value, signal),
  // The figures stay while another tab loads.
  placeholderData: keepPreviousData,
})

const updated = computed(() => formatDateTime(summary.data.value?.last_updated ?? '', locale.value))

const figure = (value: number | undefined) =>
  value === undefined ? '—' : formatNumber(value, locale.value)
const kpis = computed(() => {
  const counts = queue.data.value?.counts
  const mine = summary.data.value
  return [
    { id: 'mine', icon: ClipboardList, value: counts?.mine, loading: queue.isPending.value },
    {
      id: 'overdue',
      icon: TriangleAlert,
      value: mine?.overdue,
      loading: summary.isPending.value,
      tone: mine?.overdue ? 'text-destructive' : undefined,
    },
    { id: 'today', icon: CalendarClock, value: mine?.due_today, loading: summary.isPending.value },
    { id: 'agency', icon: Users, value: counts?.agency, loading: queue.isPending.value },
  ]
})

const creating = ref(false)
const newTask = useTemplateRef('newTask')
/** The dialog has no trigger of its own to give the focus back to. */
async function closeNewTask() {
  creating.value = false
  await nextTick()
  // After the dialog has let go of the focus, which it does on a timer.
  setTimeout(() => newTask.value?.$el.focus())
}
</script>

<template>
  <div class="@container grid grid-cols-1 gap-4 py-2" data-testid="my-work-view">
    <header class="flex flex-wrap items-end justify-between gap-3">
      <div class="grid gap-1">
        <h1 class="text-2xl font-semibold tracking-tight">{{ t('myWork.title') }}</h1>
        <p class="text-sm text-muted-foreground">{{ t('myWork.subtitle') }}</p>
      </div>
      <div class="flex flex-wrap items-center gap-3">
        <LiveBadge v-if="live.connected.value" />
        <p v-if="updated" class="text-xs text-muted-foreground">
          {{ t('myWork.updated', { time: updated }) }}
        </p>
        <Button
          v-if="auth.can('tasks:write')"
          ref="newTask"
          shape="pill"
          data-testid="new-task"
          @click="creating = true"
        >
          <Plus aria-hidden="true" />{{ t('myWork.newTask') }}
        </Button>
      </div>
    </header>

    <DashboardError
      area="myWork"
      v-if="summary.isError.value"
      :error="summary.error.value"
      :stale="!!summary.data.value"
      :busy="summary.isFetching.value"
      @retry="summary.refetch()"
    />

    <div class="grid grid-cols-2 gap-4 @3xl:grid-cols-4">
      <StatCard
        v-for="kpi in kpis"
        :key="kpi.id"
        :label="t(`myWork.kpis.${kpi.id}`)"
        :value="figure(kpi.value)"
        :icon="kpi.icon"
        :loading="kpi.loading"
        :tone="kpi.tone"
        :value-testid="`work-kpi-${kpi.id}`"
      />
    </div>

    <div class="grid grid-cols-1 items-start gap-4 @5xl:grid-cols-[minmax(0,1fr)_20rem]">
      <WorkQueueCard />
      <div class="grid gap-4 @3xl:grid-cols-2 @5xl:grid-cols-1">
        <AgendaCard
          v-if="!summary.isError.value || summary.data.value"
          :events="summary.data.value?.agenda ?? []"
          :loading="summary.isPending.value"
        />
        <QuickActionsCard />
      </div>
    </div>

    <NewTaskDialog v-if="creating" @close="closeNewTask" />
  </div>
</template>
