<!--
  TaskBoard — Kanban-style board for the current user's tasks (Home > My Work).

  Renders tasks grouped into status columns (To do / In progress / Snoozed /
  Done) and exposes quick actions per card. It is a controlled component: it
  owns no data-fetching. The parent passes `tasks` and handles the emitted
  action events (start/complete/snooze/cancel), then refetches. Cancelled tasks
  are not shown (they leave the board once cancelled).
-->
<template>
  <div class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-4 gap-4">
    <div
      v-for="col in columns"
      :key="col.status"
      class="bg-gray-50 rounded-lg border border-gray-200 flex flex-col min-h-[8rem]"
      :data-testid="`task-column-${col.status}`"
    >
      <div class="px-3 py-2.5 border-b border-gray-200 flex items-center justify-between">
        <span class="flex items-center gap-2 text-sm font-medium text-gray-700">
          <span class="w-2 h-2 rounded-full" :class="col.dot" aria-hidden="true" />
          {{ col.label }}
        </span>
        <span class="text-xs font-semibold text-gray-400 bg-white border border-gray-200 rounded-full px-2 py-0.5">
          {{ col.tasks.length }}
        </span>
      </div>

      <div class="p-2 space-y-2 flex-1">
        <p v-if="!col.tasks.length" class="text-xs text-gray-400 text-center py-4">
          {{ t('home.myWork.board.emptyColumn') }}
        </p>

        <div
          v-for="task in col.tasks"
          :key="task.id"
          class="bg-white rounded-md border border-gray-200 shadow-sm p-3 space-y-2"
          :data-testid="`task-card-${task.id}`"
        >
          <div class="flex items-start justify-between gap-2">
            <p class="text-sm font-medium text-gray-900 leading-snug">{{ taskTitle(task, t) }}</p>
            <span
              v-if="priorityBadge(task)"
              class="shrink-0 inline-flex items-center gap-1 text-[10px] font-semibold uppercase tracking-wide rounded px-1.5 py-0.5 border"
              :class="priorityBadge(task)!.class"
            >
              {{ priorityBadge(task)!.label }}
            </span>
          </div>

          <p v-if="task.description" class="text-xs text-gray-500 line-clamp-2">{{ task.description }}</p>
          <p
            v-if="isSourcedTask(task) && task.status !== 'done'"
            class="text-xs text-gray-500"
            :data-testid="`task-closes-when-${task.id}`"
          >
            {{ taskClosesWhen(task, t) }}
            <router-link
              v-if="taskRecordLink(task)"
              :to="taskRecordLink(task)!"
              class="ml-1 font-medium text-blue-700 hover:text-blue-800"
            >{{ t('home.myWork.taxTasks.open') }}</router-link>
          </p>

          <div class="flex items-center flex-wrap gap-1.5">
            <span class="inline-flex items-center text-[11px] font-medium text-gray-600 bg-gray-100 rounded px-1.5 py-0.5">
              {{ t(`home.myWork.categories.${task.category}`) }}
            </span>
            <span
              v-if="task.due_at"
              class="inline-flex items-center gap-1 text-[11px] font-medium rounded px-1.5 py-0.5"
              :class="isOverdue(task) ? 'text-red-700 bg-red-50' : 'text-gray-600 bg-gray-100'"
            >
              <Icon name="clock" class="h-3 w-3" :aria-hidden="true" />
              {{ formatCalendarDate(task.due_at, { locale }) }}
            </span>
            <span
              v-if="task.status === 'snoozed' && task.snoozed_until"
              class="inline-flex items-center gap-1 text-[11px] font-medium text-amber-700 bg-amber-50 rounded px-1.5 py-0.5"
            >
              <Icon name="clock" class="h-3 w-3" :aria-hidden="true" />
              {{ t('home.myWork.board.until', { time: formatCalendarDate(task.snoozed_until, { locale }) }) }}
            </span>
          </div>

          <div v-if="canWrite && actionsFor(task).length" class="flex items-center flex-wrap gap-1.5 pt-1">
            <button
              v-for="act in actionsFor(task)"
              :key="act"
              type="button"
              class="text-xs font-medium rounded px-2 py-1 transition-colors"
              :class="actionClass(act)"
              :disabled="busyId === task.id"
              @click="emitAction(act, task)"
            >
              {{ t(`home.myWork.board.actions.${act}`) }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatCalendarDate } from '@/utils/date'
import type { Task, TaskStatus, TaskPriority } from '@/services/tasksApi'
import Icon from '@/components/BaseIcon.vue'
import { isSourcedTask, taskClosesWhen, taskRecordLink, taskTitle } from '../utils/taskDisplay'

const props = defineProps<{
  tasks: Task[]
  canWrite: boolean
  /** id of a task with an action in flight, to disable its buttons */
  busyId?: string | null
}>()

const emit = defineEmits<{
  (e: 'start', task: Task): void
  (e: 'complete', task: Task): void
  (e: 'snooze', task: Task): void
  (e: 'cancel', task: Task): void
  (e: 'reassign', task: Task): void
}>()

const { t, locale } = useI18n()

const emitAction = (act: Action, task: Task) => {
  switch (act) {
    case 'start':
      emit('start', task)
      break
    case 'complete':
      emit('complete', task)
      break
    case 'snooze':
      emit('snooze', task)
      break
    case 'cancel':
      emit('cancel', task)
      break
    case 'reassign':
      emit('reassign', task)
      break
  }
}

// Priority chip — shown for elevated priorities (high/critical) that need
// attention; low/medium render no chip to keep the card quiet.
const priorityBadge = (task: Task): { label: string; class: string } | null => {
  const styles: Partial<Record<TaskPriority, string>> = {
    high: 'text-amber-700 bg-amber-50 border-amber-200',
    critical: 'text-red-700 bg-red-50 border-red-200'
  }
  const cls = styles[task.priority]
  if (!cls) return null
  return { label: t(`home.myWork.priorities.${task.priority}`), class: cls }
}

type ColumnStatus = Extract<TaskStatus, 'open' | 'in_progress' | 'snoozed' | 'done'>

const byStatus = (status: ColumnStatus) => props.tasks.filter((task) => task.status === status)

const columns = computed(() => [
  { status: 'open' as const, label: t('home.myWork.board.columns.open'), dot: 'bg-blue-500', tasks: byStatus('open') },
  { status: 'in_progress' as const, label: t('home.myWork.board.columns.in_progress'), dot: 'bg-amber-500', tasks: byStatus('in_progress') },
  { status: 'snoozed' as const, label: t('home.myWork.board.columns.snoozed'), dot: 'bg-gray-400', tasks: byStatus('snoozed') },
  { status: 'done' as const, label: t('home.myWork.board.columns.done'), dot: 'bg-teal-500', tasks: byStatus('done') }
])

const isOverdue = (task: Task): boolean => {
  if (!task.due_at || task.status === 'done' || task.status === 'cancelled') return false
  return new Date(task.due_at).getTime() < Date.now()
}

type Action = 'start' | 'complete' | 'snooze' | 'cancel' | 'reassign'

// A task a module opened is completed and cancelled by that module only (its record decides when the work is done).
const actionsFor = (task: Task): Action[] => {
  const all = actionsByStatus(task)
  return isSourcedTask(task) ? all.filter((a) => a !== 'complete' && a !== 'cancel') : all
}

const actionsByStatus = (task: Task): Action[] => {
  switch (task.status) {
    case 'open':
      return ['start', 'complete', 'reassign', 'snooze', 'cancel']
    case 'in_progress':
      return ['complete', 'reassign', 'snooze', 'cancel']
    case 'snoozed':
      return ['start', 'reassign', 'cancel']
    default:
      return []
  }
}

const actionClass = (act: Action): string => {
  switch (act) {
    case 'complete':
      return 'text-teal-700 bg-teal-50 hover:bg-teal-100'
    case 'start':
      return 'text-blue-700 bg-blue-50 hover:bg-blue-100'
    case 'reassign':
      return 'text-indigo-700 bg-indigo-50 hover:bg-indigo-100'
    case 'cancel':
      return 'text-gray-500 bg-gray-100 hover:bg-gray-200'
    default:
      return 'text-amber-700 bg-amber-50 hover:bg-amber-100'
  }
}
</script>
