<script setup lang="ts">
import { computed, ref, shallowRef, watch } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import {
  CalendarClock,
  CircleAlert,
  CirclePause,
  CirclePlay,
  Pause,
  Play,
  Plus,
  Trash2,
} from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ListPagination from '@/components/ListPagination.vue'
import ListSearch from '@/components/ListSearch.vue'
import StatCard from '@/components/StatCard.vue'
import ToolbarButton from '@/components/ToolbarButton.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@/components/ui/empty'
import {
  listDefinitions,
  scheduleErrorKey,
  scheduleKeys,
  SEARCH_MAX_LENGTH,
  type ScheduleAction,
} from '../api'
import ScheduleActionDialog from '../components/ScheduleActionDialog.vue'
import ScheduleFormDialog from '../components/ScheduleFormDialog.vue'
import ScheduleTable from '../components/ScheduleTable.vue'
import { useScheduleActions } from '../composables/useScheduleActions'
import { useScheduleList } from '../composables/useScheduleList'
import { useScheduleRoutes } from '../composables/useScheduleRoutes'
import { allowedActions } from '../display'
import CronStatusCard from '../operations/CronStatusCard.vue'
import RunDueButton from '../operations/RunDueButton.vue'
import UpcomingRunsCard from '../operations/UpcomingRunsCard.vue'
import { SCHEDULE_STATUSES, type ApiSchedule } from '../types'

/** Operations → Schedules: counts, status filter, the list and its actions. */
const { t } = useI18n()
// Run-due and the scheduler status are for platform admins only.
const { isAdmin } = useScheduleRoutes()
const { filters, query, counts, setPage, setSearch, setStatus } = useScheduleList()
const { data, isPending, isFetching, isError, error, refetch } = query

const definitions = useQuery({
  queryKey: scheduleKeys.definitions(),
  queryFn: ({ signal }) => listDefinitions(signal),
})

const selected = ref<string[]>([])
// What worked is unticked; what failed stays ticked, to try again.
const actions = useScheduleActions({
  onDone: (_action, done) => {
    const finished = new Set(done.map((s) => s.id))
    selected.value = selected.value.filter((id) => !finished.has(id))
  },
})

/** The form dialog: closed, creating, or editing a schedule. */
const form = shallowRef<{ schedule?: ApiSchedule } | null>(null)

watch(filters, () => {
  selected.value = []
})
const selectedSchedules = computed(() =>
  (data.value?.items ?? []).filter((s) => selected.value.includes(s.id)),
)

const BULK = [
  { action: 'pause', icon: Pause },
  { action: 'resume', icon: Play },
  { action: 'delete', icon: Trash2 },
] as const
const bulkCount = (action: ScheduleAction) =>
  selectedSchedules.value.filter((s) => allowedActions(s).includes(action)).length

const confirmPending = computed(
  () => !!actions.confirming.value?.targets.some((s) => actions.pending.value.has(s.id)),
)

/** Why the list is empty: a search, a status filter, or no schedules at all. */
const emptyKind = computed(() =>
  filters.value.search ? 'search' : filters.value.status ? 'filtered' : 'none',
)

const COUNTS = ['total', 'active', 'paused'] as const
const COUNT_ICONS = { total: CalendarClock, active: CirclePlay, paused: CirclePause } as const
const countValue = (name: (typeof COUNTS)[number]) => String(counts[name].data.value ?? '—')
</script>

<template>
  <div class="grid grid-cols-1 gap-5 py-2">
    <h1 class="sr-only">{{ t('agency.nav.pages.schedules') }}</h1>

    <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
      <StatCard
        v-for="name in COUNTS"
        :key="name"
        :label="t(`schedules.counts.${name}`)"
        :icon="COUNT_ICONS[name]"
        :value="countValue(name)"
      />
    </div>

    <UpcomingRunsCard />
    <CronStatusCard v-if="isAdmin" />

    <div class="flex flex-wrap items-center justify-between gap-3">
      <ListSearch
        :model-value="filters.search ?? ''"
        :label="t('schedules.search.label')"
        :placeholder="t('schedules.search.placeholder')"
        :busy="isFetching && !!filters.search"
        :max-length="SEARCH_MAX_LENGTH"
        @update:model-value="setSearch"
      />
      <div
        class="mr-auto flex flex-wrap gap-2"
        role="group"
        :aria-label="t('schedules.filter.label')"
      >
        <ToolbarButton
          :active="!filters.status"
          :aria-pressed="!filters.status"
          @click="setStatus(null)"
        >
          {{ t('schedules.filter.all') }}
        </ToolbarButton>
        <ToolbarButton
          v-for="status in SCHEDULE_STATUSES"
          :key="status"
          :active="filters.status === status"
          :aria-pressed="filters.status === status"
          :data-testid="`schedules-filter-${status}`"
          @click="setStatus(status)"
        >
          {{ t(`schedules.statuses.${status}`) }}
        </ToolbarButton>
      </div>
      <RunDueButton v-if="isAdmin" />
      <ToolbarButton variant="default" data-testid="new-schedule" @click="form = {}">
        <Plus />
        {{ t('schedules.actions.new') }}
      </ToolbarButton>
    </div>

    <div
      v-if="selectedSchedules.length"
      class="flex flex-wrap items-center gap-2 rounded-xl border bg-muted/50 px-3 py-2 text-sm"
      data-testid="schedules-bulk"
    >
      <p class="mr-auto" aria-live="polite">
        {{ t('schedules.table.selected', selectedSchedules.length) }}
      </p>
      <Button
        v-for="item in BULK"
        :key="item.action"
        :variant="item.action === 'delete' ? 'destructive' : 'outline'"
        size="sm"
        :disabled="bulkCount(item.action) === 0 || actions.pending.value.size > 0"
        :data-testid="`bulk-${item.action}`"
        @click="actions.start(item.action, selectedSchedules)"
      >
        <component :is="item.icon" />
        {{ t(`schedules.actions.${item.action}`) }} ({{ bulkCount(item.action) }})
      </Button>
    </div>

    <Alert v-if="isError && !data" variant="destructive" role="alert" data-testid="schedules-error">
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        {{ t(scheduleErrorKey(error, 'schedules.errors.load')) }}
        <Button variant="outline" size="sm" data-testid="schedules-retry" @click="refetch()">
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>

    <Empty v-else-if="data && data.total === 0" class="border py-14" data-testid="schedules-empty">
      <EmptyHeader>
        <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
          <CalendarClock class="size-6" aria-hidden="true" />
        </EmptyMedia>
        <EmptyTitle class="text-base">{{ t(`schedules.empty.${emptyKind}Title`) }}</EmptyTitle>
        <EmptyDescription>{{ t(`schedules.empty.${emptyKind}Description`) }}</EmptyDescription>
      </EmptyHeader>
      <EmptyContent>
        <Button
          v-if="emptyKind === 'search'"
          variant="outline"
          data-testid="schedules-clear-search"
          @click="setSearch('')"
        >
          {{ t('common.search.clear') }}
        </Button>
        <Button v-else-if="emptyKind === 'filtered'" variant="outline" @click="setStatus(null)">
          {{ t('schedules.empty.showAll') }}
        </Button>
        <Button v-else class="rounded-full" @click="form = {}">
          {{ t('schedules.actions.new') }}
        </Button>
      </EmptyContent>
    </Empty>

    <template v-else>
      <div
        :aria-busy="isFetching"
        class="transition-opacity"
        :class="isFetching && !isPending && 'opacity-60'"
      >
        <ScheduleTable
          v-model:selected="selected"
          :schedules="data?.items ?? []"
          :definitions="definitions.data.value ?? []"
          :busy="actions.pending.value"
          :loading="isPending"
          @action="(schedule, action) => actions.start(action, [schedule])"
          @edit="(schedule) => (form = { schedule })"
        />
      </div>
      <ListPagination
        v-if="data"
        :page="data.page"
        :page-size="data.pageSize"
        :total="data.total"
        :total-pages="data.totalPages"
        @update:page="setPage"
      />
    </template>

    <ScheduleFormDialog v-if="form" :schedule="form.schedule" @close="form = null" />
    <ScheduleActionDialog
      :request="actions.confirming.value"
      :pending="confirmPending"
      @confirm="actions.confirm"
      @cancel="actions.cancel"
    />
  </div>
</template>
