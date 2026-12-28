<script setup lang="ts">
import { computed } from 'vue'
import { Lock } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Card, CardContent } from '@/components/ui/card'
import { Checkbox } from '@/components/ui/checkbox'
import { Progress } from '@/components/ui/progress'
import { Skeleton } from '@/components/ui/skeleton'
import { formatDateTime, formatPercent } from '@/lib/format'
import { taskLabel } from '../display'
import type { CloseTask, MonthEndClose } from '../types'

/**
 * The month-end checklist. Automatic tasks are worked out by the backend and
 * only shown; the others are ticked by hand, for this month only (the backend
 * keeps them per current month), by a user who can.
 */
const props = defineProps<{
  close: MonthEndClose
  blocking: number
  /** Ticking is allowed: this month, and the user may. */
  editable: boolean
  /** The task being saved. */
  busy: string
  loading?: boolean
}>()
const emit = defineEmits<{ toggle: [task: CloseTask, done: boolean] }>()

const { t, te, locale } = useI18n()
const percent = computed(() => Math.max(0, Math.min(100, Math.round(props.close.percent_complete))))
</script>

<template>
  <Card class="gap-0 py-0" data-testid="control-close">
    <CardContent class="grid gap-4 p-5">
      <div class="grid gap-2">
        <div class="flex items-baseline justify-between gap-3">
          <h2 class="text-sm font-semibold">{{ t('controlCenter.close.title') }}</h2>
          <span class="text-sm font-medium tabular-nums" data-testid="control-close-percent">
            {{ formatPercent(percent, locale) }}
          </span>
        </div>
        <Progress
          :model-value="percent"
          class="h-1.5"
          :aria-label="t('controlCenter.close.progress', { percent })"
        />
        <p
          v-if="blocking > 0"
          class="text-xs font-medium text-warning"
          data-testid="control-close-blocking"
        >
          {{ t('controlCenter.close.blocking', { count: blocking }, blocking) }}
        </p>
      </div>

      <div v-if="loading" class="grid gap-2">
        <Skeleton v-for="i in 4" :key="i" class="h-6" />
      </div>
      <p v-else-if="close.tasks.length === 0" class="text-sm text-muted-foreground">
        {{ t('controlCenter.close.noTasks') }}
      </p>
      <ul v-else class="divide-y" data-testid="control-close-tasks">
        <li
          v-for="task in close.tasks"
          :key="task.key"
          class="flex items-center justify-between gap-3 py-2"
          :data-testid="`control-task-${task.key}`"
        >
          <label
            class="flex min-w-0 items-center gap-2.5 text-sm"
            :class="task.auto || !editable ? 'cursor-default' : 'cursor-pointer'"
          >
            <Checkbox
              :model-value="task.done"
              :disabled="task.auto || !editable || busy !== ''"
              :data-testid="`control-task-${task.key}-toggle`"
              @update:model-value="(value) => emit('toggle', task, value === true)"
            />
            <span :class="task.done && 'text-muted-foreground line-through'">
              {{ taskLabel(t, te, task.key) }}
            </span>
          </label>
          <Badge v-if="task.auto" variant="muted" class="shrink-0 gap-1">
            <Lock aria-hidden="true" />
            {{ t('controlCenter.close.auto') }}
          </Badge>
          <span
            v-else-if="task.done && task.done_by"
            class="shrink-0 truncate text-xs text-muted-foreground"
            :title="task.done_at ? formatDateTime(task.done_at, locale) : undefined"
          >
            {{ t('controlCenter.close.doneBy', { name: task.done_by }) }}
          </span>
        </li>
      </ul>
      <p
        v-if="!editable && close.tasks.some((task) => !task.auto)"
        class="text-xs text-muted-foreground"
      >
        {{ t('controlCenter.close.readOnly') }}
      </p>
    </CardContent>
  </Card>
</template>
