<script setup lang="ts">
import { computed, ref, shallowRef } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import {
  ArrowLeft,
  CircleAlert,
  CircleCheck,
  CircleX,
  History,
  Pause,
  Pencil,
  Percent,
  Play,
  Trash2,
  Zap,
} from '@lucide/vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import StatCard from '@/components/StatCard.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { isApiError } from '@/lib/api'
import {
  getSchedule,
  listDefinitions,
  scheduleErrorKey,
  scheduleKeys,
  type ScheduleAction,
} from '../api'
import ScheduleActionDialog from '../components/ScheduleActionDialog.vue'
import ScheduleFormDialog from '../components/ScheduleFormDialog.vue'
import ScheduleHistory from '../components/ScheduleHistory.vue'
import { configInputs, toFormValue } from '../config'
import { useScheduleActions } from '../composables/useScheduleActions'
import { useScheduleRoutes } from '../composables/useScheduleRoutes'
import { formatLocalDateTime } from '../dates'
import {
  allowedActions,
  frequencyLabel,
  runCount,
  isEditable,
  label,
  statusVariant,
  typeLabel,
  successRate,
} from '../display'

const props = defineProps<{ id: string }>()

const { t, te, locale } = useI18n()
const router = useRouter()
const routes = useScheduleRoutes()

const deleted = ref(false)
const {
  data: schedule,
  error,
  refetch,
} = useQuery({
  queryKey: computed(() => scheduleKeys.detail(props.id)),
  queryFn: ({ signal }) => getSchedule(props.id, signal),
  enabled: () => !deleted.value,
})
/** 400: the id is not one; 404: gone, or another agency's. */
const notFound = computed(
  () => isApiError(error.value) && (error.value.status === 404 || error.value.status === 400),
)

const definitions = useQuery({
  queryKey: scheduleKeys.definitions(),
  queryFn: ({ signal }) => listDefinitions(signal),
})
const definition = computed(() =>
  definitions.data.value?.find((d) => d.id === schedule.value?.schedule_definition_id),
)

const actions = useScheduleActions({
  onDone: (action) => {
    if (action !== 'delete') return
    deleted.value = true
    void router.replace(routes.list)
  },
})
const busy = computed(() => actions.pending.value.has(props.id))
const editing = shallowRef(false)

const ICONS = { run: Zap, pause: Pause, resume: Play, delete: Trash2 } as const
const start = (action: ScheduleAction) => {
  if (schedule.value) actions.start(action, [schedule.value])
}

const metrics = computed(() => {
  const s = schedule.value
  if (!s) return []
  const rate = successRate(s)
  const percent = new Intl.NumberFormat(locale.value, {
    style: 'percent',
    maximumFractionDigits: 1,
  })
  return [
    { id: 'total', icon: History, value: String(runCount(s.total_executions)) },
    { id: 'successful', icon: CircleCheck, value: String(runCount(s.successful_executions)) },
    { id: 'failed', icon: CircleX, value: String(runCount(s.failed_executions)) },
    { id: 'rate', icon: Percent, value: rate === null ? '—' : percent.format(rate / 100) },
  ]
})

const facts = computed(() => {
  const s = schedule.value
  if (!s) return []
  const date = (iso: string | null | undefined) => formatLocalDateTime(iso, locale.value) || '—'
  return [
    { id: 'type', value: typeLabel(t, te, definition.value) },
    { id: 'frequency', value: frequencyLabel(t, s.cron_expression) },
    { id: 'timezone', value: s.timezone },
    { id: 'start', value: date(s.start_date) },
    { id: 'end', value: date(s.end_date) },
    { id: 'nextRun', value: date(s.next_run_at) },
    { id: 'lastRun', value: date(s.last_run_at) },
    { id: 'created', value: date(s.created_at) },
  ]
})

const settings = computed(() => {
  const config = schedule.value?.config ?? {}
  return configInputs(definition.value)
    .filter((input) => config[input.name] !== undefined)
    .map((input) => {
      const value = toFormValue(input, config[input.name])
      const text = Array.isArray(value)
        ? value.map((v) => label(t, te, 'options', v, v)).join(', ')
        : typeof value === 'boolean'
          ? t(value ? 'schedules.detail.yes' : 'schedules.detail.no')
          : label(t, te, 'options', value, value)
      return { id: input.name, name: label(t, te, 'config', input.name), value: text || '—' }
    })
})
</script>

<template>
  <div class="grid grid-cols-1 gap-5 py-2">
    <Button variant="ghost" size="sm" class="justify-self-start" as-child>
      <RouterLink :to="routes.list">
        <ArrowLeft />
        {{ t('schedules.detail.back') }}
      </RouterLink>
    </Button>

    <Alert v-if="error && !schedule" variant="destructive" role="alert">
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        {{
          t(
            notFound
              ? 'schedules.errors.notFound'
              : scheduleErrorKey(error, 'schedules.errors.load'),
          )
        }}
        <Button v-if="!notFound" variant="outline" size="sm" @click="refetch()">
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>

    <div v-else-if="!schedule" class="grid gap-3" aria-busy="true">
      <Skeleton class="h-8 w-64" />
      <Skeleton class="h-24 w-full" />
      <Skeleton class="h-48 w-full" />
    </div>

    <template v-else>
      <header class="flex flex-wrap items-start justify-between gap-3">
        <div class="grid min-w-0 gap-1">
          <div class="flex flex-wrap items-center gap-2">
            <h1 class="text-xl font-semibold break-words">{{ schedule.name }}</h1>
            <Badge :variant="statusVariant(schedule.status)">
              {{ label(t, te, 'statuses', schedule.status) }}
            </Badge>
          </div>
          <p v-if="schedule.description" class="break-words text-muted-foreground">
            {{ schedule.description }}
          </p>
        </div>
        <div class="flex flex-wrap gap-2">
          <Button
            v-if="isEditable(schedule)"
            variant="outline"
            shape="pill"
            data-testid="schedule-edit"
            @click="editing = true"
          >
            <Pencil />
            {{ t('schedules.actions.edit') }}
          </Button>
          <Button
            v-for="action in allowedActions(schedule)"
            :key="action"
            :variant="action === 'delete' ? 'destructive' : 'outline'"
            shape="pill"
            :disabled="busy"
            :data-testid="`schedule-action-${action}`"
            @click="start(action)"
          >
            <component :is="ICONS[action]" />
            {{ t(`schedules.actions.${action}`) }}
          </Button>
        </div>
      </header>

      <Alert v-if="schedule.consecutive_failures > 0" variant="destructive">
        <CircleAlert />
        <AlertDescription>
          {{ t('schedules.table.failing', schedule.consecutive_failures) }}
        </AlertDescription>
      </Alert>

      <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <StatCard
          v-for="metric in metrics"
          :key="metric.id"
          :label="t(`schedules.metrics.${metric.id}`)"
          :icon="metric.icon"
          :value="metric.value"
        />
      </div>

      <div class="grid items-start gap-5 lg:grid-cols-2">
        <div class="grid gap-5">
          <Card>
            <CardHeader>
              <CardTitle>{{ t('schedules.detail.information') }}</CardTitle>
            </CardHeader>
            <CardContent>
              <dl class="grid gap-3 sm:grid-cols-2">
                <div v-for="fact in facts" :key="fact.id" class="min-w-0">
                  <dt class="text-xs text-muted-foreground">
                    {{ t(`schedules.facts.${fact.id}`) }}
                  </dt>
                  <dd class="break-words">{{ fact.value }}</dd>
                </div>
              </dl>
            </CardContent>
          </Card>
          <Card v-if="settings.length">
            <CardHeader>
              <CardTitle>{{ t('schedules.detail.settings') }}</CardTitle>
            </CardHeader>
            <CardContent>
              <dl class="grid gap-3 sm:grid-cols-2">
                <div v-for="setting in settings" :key="setting.id" class="min-w-0">
                  <dt class="text-xs text-muted-foreground">{{ setting.name }}</dt>
                  <dd class="break-words">{{ setting.value }}</dd>
                </div>
              </dl>
            </CardContent>
          </Card>
        </div>
        <ScheduleHistory :id="schedule.id" />
      </div>

      <ScheduleFormDialog v-if="editing" :schedule="schedule" @close="editing = false" />
    </template>

    <ScheduleActionDialog
      :request="actions.confirming.value"
      :pending="busy"
      @confirm="actions.confirm"
      @cancel="actions.cancel"
    />
  </div>
</template>
