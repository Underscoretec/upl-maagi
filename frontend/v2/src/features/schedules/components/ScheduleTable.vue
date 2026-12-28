<script setup lang="ts">
import { computed } from 'vue'
import { Ellipsis, Eye, Pause, Pencil, Play, Trash2, Zap, type LucideIcon } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Skeleton } from '@/components/ui/skeleton'
import { Spinner } from '@/components/ui/spinner'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import type { ScheduleAction } from '../api'
import { useScheduleRoutes } from '../composables/useScheduleRoutes'
import { formatLocalDateTime } from '../dates'
import {
  allowedActions,
  frequencyLabel,
  runCount,
  isEditable,
  label,
  statusVariant,
  successRate,
  typeLabel,
} from '../display'
import type { ApiSchedule, ApiScheduleDefinition } from '../types'

const props = defineProps<{
  schedules: ApiSchedule[]
  definitions: ApiScheduleDefinition[]
  /** Ids with an action being sent. */
  busy: ReadonlySet<string>
  loading?: boolean
}>()
const selected = defineModel<string[]>('selected', { required: true })
const emit = defineEmits<{
  action: [schedule: ApiSchedule, action: ScheduleAction]
  edit: [schedule: ApiSchedule]
}>()

const { t, te, locale } = useI18n()
const routes = useScheduleRoutes()

const COLUMNS = ['name', 'type', 'frequency', 'status', 'nextRun', 'success'] as const
const ICONS: Record<ScheduleAction, LucideIcon> = {
  run: Zap,
  pause: Pause,
  resume: Play,
  delete: Trash2,
}

const byId = computed(() => new Map(props.definitions.map((d) => [d.id, d])))
const allState = computed(() => {
  if (!selected.value.length) return false
  return selected.value.length >= props.schedules.length ? true : 'indeterminate'
})

function selectAll(on: boolean) {
  selected.value = on ? props.schedules.map((s) => s.id) : []
}
function select(id: string, on: boolean) {
  selected.value = on ? [...selected.value, id] : selected.value.filter((v) => v !== id)
}
const percent = (value: number) =>
  new Intl.NumberFormat(locale.value, { style: 'percent', maximumFractionDigits: 1 }).format(
    value / 100,
  )
</script>

<template>
  <div class="overflow-hidden rounded-xl border" data-testid="schedules-table">
    <Table>
      <TableHeader class="bg-muted/50">
        <TableRow class="hover:bg-transparent">
          <TableHead class="w-10 pl-4">
            <Checkbox
              :model-value="allState"
              :aria-label="t('schedules.table.selectAll')"
              :disabled="loading"
              @update:model-value="selectAll($event === true)"
            />
          </TableHead>
          <TableHead
            v-for="column in COLUMNS"
            :key="column"
            class="whitespace-nowrap text-muted-foreground"
          >
            {{ t(`schedules.columns.${column}`) }}
          </TableHead>
          <TableHead class="w-24">
            <span class="sr-only">{{ t('schedules.table.actions') }}</span>
          </TableHead>
        </TableRow>
      </TableHeader>

      <TableBody v-if="loading">
        <TableRow v-for="n in 5" :key="n" data-testid="schedule-row-skeleton">
          <TableCell class="pl-4"><Skeleton class="size-4" /></TableCell>
          <TableCell v-for="m in 6" :key="m"><Skeleton class="h-4 w-24" /></TableCell>
          <TableCell><Skeleton class="h-7 w-16" /></TableCell>
        </TableRow>
      </TableBody>

      <TableBody v-else>
        <TableRow v-for="s in schedules" :key="s.id" data-testid="schedule-row">
          <TableCell class="pl-4">
            <Checkbox
              :model-value="selected.includes(s.id)"
              :aria-label="t('schedules.table.select', { name: s.name })"
              @update:model-value="select(s.id, $event === true)"
            />
          </TableCell>
          <TableCell>
            <div class="grid max-w-72 min-w-44">
              <RouterLink
                :to="routes.detail(s.id)"
                class="truncate rounded-sm font-medium hover:underline focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
              >
                {{ s.name }}
              </RouterLink>
              <span v-if="s.description" class="truncate text-xs text-muted-foreground">
                {{ s.description }}
              </span>
            </div>
          </TableCell>
          <TableCell class="whitespace-nowrap">
            {{ typeLabel(t, te, byId.get(s.schedule_definition_id)) }}
          </TableCell>
          <TableCell class="whitespace-nowrap text-muted-foreground">
            {{ frequencyLabel(t, s.cron_expression) }}
          </TableCell>
          <TableCell>
            <div class="flex flex-wrap items-center gap-1">
              <Badge :variant="statusVariant(s.status)">
                {{ label(t, te, 'statuses', s.status) }}
              </Badge>
              <Badge v-if="s.consecutive_failures > 0" variant="destructive">
                {{ t('schedules.table.failing', s.consecutive_failures) }}
              </Badge>
            </div>
          </TableCell>
          <TableCell class="whitespace-nowrap tabular-nums">
            {{ formatLocalDateTime(s.next_run_at, locale) || '—' }}
          </TableCell>
          <TableCell class="whitespace-nowrap tabular-nums">
            <template v-if="successRate(s) !== null">
              {{ percent(successRate(s)!) }}
              <span class="text-xs text-muted-foreground">
                ({{ runCount(s.successful_executions) }}/{{ runCount(s.total_executions) }})
              </span>
            </template>
            <!-- A dash to see; the reason on hover and for screen readers. -->
            <span
              v-else
              class="text-muted-foreground"
              :title="
                t(`schedules.table.${runCount(s.total_executions) ? 'noResult' : 'neverRun'}`)
              "
              :data-testid="`schedule-no-rate-${s.id}`"
            >
              <span aria-hidden="true">—</span>
              <span class="sr-only">
                {{ t(`schedules.table.${runCount(s.total_executions) ? 'noResult' : 'neverRun'}`) }}
              </span>
            </span>
          </TableCell>
          <TableCell>
            <div class="flex items-center justify-end gap-1.5 pr-2">
              <Button variant="outline" size="icon-sm" as-child>
                <RouterLink
                  :to="routes.detail(s.id)"
                  :aria-label="t('schedules.table.view', { name: s.name })"
                >
                  <Eye />
                </RouterLink>
              </Button>
              <DropdownMenu>
                <DropdownMenuTrigger as-child>
                  <Button
                    variant="outline"
                    size="icon-sm"
                    :disabled="busy.has(s.id)"
                    :aria-label="t('schedules.table.actionsOf', { name: s.name })"
                    :data-testid="`schedule-actions-${s.id}`"
                  >
                    <Spinner v-if="busy.has(s.id)" />
                    <Ellipsis v-else />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end" class="min-w-44">
                  <DropdownMenuItem v-if="isEditable(s)" @select="emit('edit', s)">
                    <Pencil />
                    {{ t('schedules.actions.edit') }}
                  </DropdownMenuItem>
                  <template v-for="action in allowedActions(s)" :key="action">
                    <DropdownMenuSeparator v-if="action === 'delete'" />
                    <DropdownMenuItem
                      :variant="action === 'delete' ? 'destructive' : 'default'"
                      :data-testid="`schedule-action-${action}`"
                      @select="emit('action', s, action)"
                    >
                      <component :is="ICONS[action]" />
                      {{ t(`schedules.actions.${action}`) }}
                    </DropdownMenuItem>
                  </template>
                </DropdownMenuContent>
              </DropdownMenu>
            </div>
          </TableCell>
        </TableRow>
      </TableBody>
    </Table>
  </div>
</template>
