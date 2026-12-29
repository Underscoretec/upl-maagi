<!--
  MyWorkView — Home > My Work (the operator's personal work queue).

  Composes two sources into a focused, actionable queue:
    - GET /reporting/my-work        → personal KPI strip, My agenda, Open files
    - GET /reporting/my-work/items  → the unified work board (open tasks +
                                      non-terminal maintenance cases), scoped
                                      mine|all|unassigned with per-scope counts

  Realtime: subscribes to the existing per-tenant SSE streams (maintenance,
  notifications) and debounce-refetches both sources on any event; also reuses
  the shared useDashboardRealtimeKPIs.v2 WS singleton for live counters. Task
  mutations refetch the board immediately. Connections are intentionally left
  open on unmount (shared singleton / useSSE handles its own teardown).
-->
<template>
  <div v-if="isInitialLoading" class="min-h-screen flex items-center justify-center">
    <div class="text-center">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600 mx-auto"></div>
      <p class="mt-4 text-gray-600">{{ t('home.myWork.loading') }}</p>
    </div>
  </div>

  <div v-else class="p-6">
    <!-- Header -->
    <div class="flex items-start justify-between flex-wrap gap-3 mb-6">
      <div>
        <h1 class="text-2xl font-bold text-gray-900">{{ t('home.myWork.title') }}</h1>
        <p class="mt-1 text-sm text-gray-500">{{ t('home.myWork.subtitle') }}</p>
      </div>
      <div class="flex items-center gap-3">
        <span
          v-if="isLive"
          class="inline-flex items-center gap-1.5 text-xs font-medium text-green-700 bg-green-50 border border-green-200 rounded-full px-2.5 py-1"
        >
          <span class="w-1.5 h-1.5 rounded-full bg-green-500 animate-pulse" aria-hidden="true" />
          {{ t('home.myWork.live') }}
        </span>
        <span v-if="myWork?.last_updated" class="text-xs text-gray-400">
          {{ t('home.myWork.lastUpdated', { time: formattedLastUpdated }) }}
        </span>
        <button
          v-if="canWriteTasks"
          type="button"
          class="btn btn-primary inline-flex items-center gap-1.5"
          data-testid="new-task-button"
          @click="showNewTask = true"
        >
          <Icon name="plus" class="h-4 w-4" :aria-hidden="true" />
          {{ t('home.myWork.newTask.create') }}
        </button>
      </div>
    </div>

    <!-- Work queue (left main) + agenda & quick actions (right rail) -->
    <div class="grid grid-cols-1 xl:grid-cols-[minmax(0,1fr)_320px] gap-6">
      <!-- LEFT MAIN -->
      <div class="space-y-6 min-w-0">
        <!-- KPI tiles — titles wrap (not truncated), matching the mockup -->
        <div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
          <div v-for="tile in kpiTiles" :key="tile.id" class="card p-4" :data-testid="`kpi-${tile.id}`">
            <div class="flex items-start gap-2.5">
              <span class="h-9 w-9 rounded-lg flex items-center justify-center flex-shrink-0" :class="tile.iconBg">
                <Icon :name="tile.icon" class="h-4 w-4" :class="tile.iconColor" :aria-hidden="true" />
              </span>
              <h3 class="text-sm font-semibold text-gray-600 leading-snug">{{ tile.title }}</h3>
            </div>
            <p class="mt-3 text-3xl font-bold tabular-nums" :class="tile.valueColor">{{ tile.value }}</p>
          </div>
        </div>

        <!-- Work queue card -->
        <div class="card">
          <!-- scope tabs -->
          <div class="px-5 py-3 border-b border-gray-200 flex items-center justify-between flex-wrap gap-3">
            <div class="inline-flex items-center rounded-lg bg-gray-100 p-0.5" role="tablist" :aria-label="t('home.myWork.board.title')">
              <button
                type="button" role="tab" :aria-selected="scope === 'mine'" data-testid="scope-mine"
                class="text-xs font-medium rounded-md px-3 py-1.5 transition-colors"
                :class="scope === 'mine' ? 'bg-white text-gray-900 shadow-sm' : 'text-gray-600 hover:text-gray-900'"
                @click="setScope('mine')"
              >
                {{ t('home.myWork.board.scope.mine') }}
                <span class="ml-1 tabular-nums text-gray-400">{{ scopeCount('mine') }}</span>
              </button>
              <button
                type="button" role="tab" :aria-selected="scope === 'all'" data-testid="scope-all"
                class="text-xs font-medium rounded-md px-3 py-1.5 transition-colors"
                :class="scope === 'all' ? 'bg-white text-gray-900 shadow-sm' : 'text-gray-600 hover:text-gray-900'"
                @click="setScope('all')"
              >
                {{ t('home.myWork.board.scope.all') }}
                <span class="ml-1 tabular-nums text-gray-400">{{ scopeCount('all') }}</span>
              </button>
              <button
                type="button" role="tab" :aria-selected="scope === 'unassigned'" data-testid="scope-unassigned"
                class="text-xs font-medium rounded-md px-3 py-1.5 transition-colors"
                :class="scope === 'unassigned' ? 'bg-white text-gray-900 shadow-sm' : 'text-gray-600 hover:text-gray-900'"
                @click="setScope('unassigned')"
              >
                {{ t('home.myWork.board.scope.unassigned') }}
                <span class="ml-1 tabular-nums text-gray-400">{{ scopeCount('unassigned') }}</span>
              </button>
            </div>
            <p class="text-xs text-gray-500">{{ t(`home.myWork.board.scope.${scope}Hint`) }}</p>
          </div>

          <!-- filter bar -->
          <div class="px-5 py-3 border-b border-gray-100 flex items-center gap-2 flex-wrap">
            <select
              v-model="filterWorkType"
              class="text-sm rounded-lg border border-gray-300 bg-white px-2.5 py-1.5 text-gray-700 focus:outline-none focus:ring-1 focus:ring-primary-400"
              :aria-label="t('home.myWork.filters.allWorkTypes')"
            >
              <option value="">{{ t('home.myWork.filters.allWorkTypes') }}</option>
              <option v-for="o in workTypeOptions" :key="o.value" :value="o.value">{{ o.label }}</option>
            </select>
            <select
              v-model="filterPriority"
              class="text-sm rounded-lg border border-gray-300 bg-white px-2.5 py-1.5 text-gray-700 focus:outline-none focus:ring-1 focus:ring-primary-400"
              :aria-label="t('home.myWork.filters.allPriorities')"
            >
              <option value="">{{ t('home.myWork.filters.allPriorities') }}</option>
              <option value="critical">{{ t('home.myWork.priority.critical') }}</option>
              <option value="high">{{ t('home.myWork.priority.high') }}</option>
              <option value="medium">{{ t('home.myWork.priority.medium') }}</option>
              <option value="low">{{ t('home.myWork.priority.low') }}</option>
            </select>
            <div class="relative ml-auto">
              <MagnifyingGlassIcon class="h-4 w-4 text-gray-400 absolute left-2.5 top-1/2 -translate-y-1/2" aria-hidden="true" />
              <input
                v-model="search"
                type="search"
                :placeholder="t('home.myWork.filters.search')"
                class="text-sm rounded-lg border border-gray-300 bg-white pl-8 pr-3 py-1.5 w-full sm:w-56 focus:outline-none focus:ring-1 focus:ring-primary-400"
              />
            </div>
          </div>

          <!-- list -->
          <p v-if="tasksError" class="text-sm text-red-600 px-5 py-3">{{ tasksError }}</p>
          <div v-if="tasksLoading && !items.length" class="text-sm text-gray-500 py-10 text-center">
            {{ t('home.myWork.board.loading') }}
          </div>
          <template v-else>
            <WorkItemList
              :items="pagedItems"
              :can-write="canWriteTasks"
              :busy-id="busyTaskId"
              @start="onStart"
              @complete="onComplete"
              @snooze="onSnooze"
              @cancel="onCancel"
              @reassign="onReassign"
              @time="onTime"
            />
            <!-- pagination -->
            <div v-if="filteredItems.length" class="flex items-center justify-between gap-3 px-5 py-3 border-t border-gray-100">
              <p class="text-xs text-gray-500 tabular-nums">
                {{ t('home.myWork.board.showing') }} {{ rangeFrom }}–{{ rangeTo }} {{ t('home.myWork.board.of') }} {{ filteredItems.length }}
              </p>
              <div class="flex items-center gap-2">
                <button
                  type="button"
                  class="inline-flex items-center gap-1 rounded-lg border border-gray-300 px-2.5 py-1 text-xs font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-40"
                  :disabled="page <= 1"
                  @click="goPage(page - 1)"
                >
                  {{ t('common.prev', 'Prev') }}
                </button>
                <span class="text-xs text-gray-500 tabular-nums">{{ page }} / {{ pageCount }}</span>
                <button
                  type="button"
                  class="inline-flex items-center gap-1 rounded-lg border border-gray-300 px-2.5 py-1 text-xs font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-40"
                  :disabled="page >= pageCount"
                  @click="goPage(page + 1)"
                >
                  {{ t('common.next', 'Next') }}
                </button>
              </div>
            </div>
          </template>
        </div>
      </div>

      <!-- RIGHT RAIL -->
      <div class="space-y-6">
        <!-- My agenda -->
        <div class="card">
          <div class="px-5 py-4 border-b border-gray-200">
            <h3 class="text-base font-semibold text-gray-900">{{ t('home.myWork.agenda.title') }}</h3>
          </div>
          <div class="p-4">
            <p v-if="!agenda.length" class="text-sm text-gray-500 px-1 py-2">{{ t('home.myWork.agenda.empty') }}</p>
            <ul v-else class="space-y-3">
              <li v-for="(ev, i) in agenda" :key="i" class="flex items-start gap-3">
                <span class="mt-0.5 h-8 w-8 rounded-full bg-primary-50 flex items-center justify-center flex-shrink-0">
                  <Icon name="calendar" class="h-4 w-4 text-primary-600" :aria-hidden="true" />
                </span>
                <div class="min-w-0 flex-1">
                  <p class="text-sm font-medium text-gray-900 truncate">{{ ev.title }}</p>
                  <p class="text-xs text-gray-500">{{ agendaTime(ev) }}<span v-if="ev.location"> · {{ ev.location }}</span></p>
                </div>
              </li>
            </ul>
          </div>
        </div>

        <!-- Quick actions (shared card, same as the Dashboard) -->
        <QuickActionsCard :actions="quickActions" />
      </div>
    </div>

    <NewTaskModal v-if="showNewTask" @created="onTaskCreated" @close="showNewTask = false" />
    <AssignTaskModal
      v-if="reassignTarget"
      :task="reassignTarget"
      @assigned="onReassigned"
      @close="reassignTarget = null"
    />
  </div>
</template>

<script setup lang="ts">
import { matchesSearch } from '@/utils/searchKey'
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import type { RouteLocationRaw } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { useDashboardRealtimeKPIs } from '@/composables/useDashboardRealtimeKPIs.v2'
import { useSSE } from '@/composables/useSSE'
import {
  reportingApi,
  type MyWorkResponse,
  type AgendaEvent,
  type WorkItem,
  type WorkItemCounts,
  type WorkItemScope
} from '@/services/reportingApi'
import { tasksApi, type Task } from '@/services/tasksApi'
import { promptDialog } from '@/composables/useConfirmDialog'
import {
  MagnifyingGlassIcon,
  UsersIcon,
  BuildingOfficeIcon,
  DocumentTextIcon,
  BanknotesIcon,
  WrenchIcon
} from '@heroicons/vue/24/outline'
import { formatTimestamp } from '@/utils/date'
import WorkItemList from '@/features/home/components/WorkItemList.vue'
import QuickActionsCard from '@/features/home/components/QuickActionsCard.vue'
import NewTaskModal from '@/features/home/components/NewTaskModal.vue'
import AssignTaskModal from '@/features/home/components/AssignTaskModal.vue'
import Icon from '@/components/BaseIcon.vue'

const { t, locale } = useI18n()
const { hasPermission } = useRolePermissions()

const canWriteTasks = computed(() => hasPermission('tasks', 'write'))

// Realtime — shared singleton, deliberately not disconnected on unmount.
const {
  isConnected: isRealtimeConnected,
  maintenanceCounts: realtimeMaintenanceCounts,
  monthlyRevenue: realtimeMonthlyRevenue,
  renterCount: realtimeRenterCount
} = useDashboardRealtimeKPIs()

const isInitialLoading = ref(true)
const statsLoading = ref(true)
const myWork = ref<MyWorkResponse | null>(null)

const items = ref<WorkItem[]>([])
const counts = ref<WorkItemCounts>({ mine: 0, agency: 0, unassigned: 0 })
const tasksLoading = ref(true)
const tasksError = ref<string | null>(null)
const busyTaskId = ref<string | null>(null)

const scope = ref<WorkItemScope>('mine')
// Per-scope badge counts for the tabs — the SAME union the board renders, so
// the tab counts and the board can never disagree.
const scopeCount = (s: WorkItemScope): number =>
  s === 'mine' ? counts.value.mine : s === 'all' ? counts.value.agency : counts.value.unassigned
const showNewTask = ref(false)
const reassignTarget = ref<Task | null>(null)

const formattedLastUpdated = computed(() =>
  myWork.value?.last_updated ? formatTimestamp(myWork.value.last_updated, { locale: locale.value }) : ''
)

const agenda = computed(() => myWork.value?.my_agenda ?? [])

// KPI tiles (the mockup's four): My open work and the Agency-queue size come
// from the unified-queue counts, so they move with the board; Overdue and Due
// today come from the personal KPI aggregation.
const kpiTiles = computed(() => {
  const k = myWork.value?.kpi_counts
  return [
    { id: 'my-open', title: t('home.myWork.kpis.myOpen'), icon: 'clipboard-list', iconBg: 'bg-blue-50', iconColor: 'text-blue-600', valueColor: 'text-gray-900', value: counts.value.mine },
    { id: 'overdue', title: t('home.myWork.kpis.overdue'), icon: 'alert-triangle', iconBg: 'bg-red-50', iconColor: 'text-red-600', valueColor: 'text-red-600', value: k?.overdue ?? 0 },
    { id: 'due-today', title: t('home.myWork.kpis.dueToday'), icon: 'calendar', iconBg: 'bg-indigo-50', iconColor: 'text-indigo-600', valueColor: 'text-gray-900', value: k?.to_do_today ?? 0 },
    { id: 'agency-queue', title: t('home.myWork.kpis.agencyQueue'), icon: 'users', iconBg: 'bg-purple-50', iconColor: 'text-purple-600', valueColor: 'text-gray-900', value: counts.value.agency }
  ]
})

// Quick actions (right rail) — the same raised-button card the Dashboard uses,
// reusing its translated labels (home.overview.quickActions.*).
const quickActions = [
  { id: 'add-owner', label: t('home.overview.quickActions.addOwner'), icon: UsersIcon, to: { name: 'owners-create' } as RouteLocationRaw },
  { id: 'add-property', label: t('home.overview.quickActions.addProperty'), icon: BuildingOfficeIcon, to: { name: 'properties-create' } as RouteLocationRaw },
  { id: 'new-lease', label: t('home.overview.quickActions.newLease'), icon: DocumentTextIcon, to: { name: 'leases-create' } as RouteLocationRaw },
  { id: 'record-payment', label: t('home.overview.quickActions.recordPayment'), icon: BanknotesIcon, to: { name: 'accounts-list' } as RouteLocationRaw },
  { id: 'create-work-order', label: t('home.overview.quickActions.createWorkOrder'), icon: WrenchIcon, to: { name: 'agency-maintenance-request-create' } as RouteLocationRaw }
]

// --- Filters + pagination (client-side over the fetched scope) -------------
const PAGE_SIZE = 8
const filterWorkType = ref('')
const filterPriority = ref('')
const search = ref('')
const page = ref(1)

// A work item's chip group (leasing / maintenance / finance / …). Two raw types
// (rental, move_in_out) share the Leasing group, so the filter groups by this.
const workGroup = (wt: string): string => {
  switch (wt) {
    case 'maintenance': return 'maintenance'
    case 'rental':
    case 'move_in_out': return 'leasing'
    case 'owner_decision':
    case 'owner_succession_review': return 'finance'
    case 'collection': return 'collection'
    case 'dispute': return 'dispute'
    default: return 'general'
  }
}
// Work-type options = the distinct chip groups present in the current scope, so
// the dropdown never offers an empty filter.
const workTypeOptions = computed(() => {
  const seen = new Map<string, string>()
  for (const it of items.value) {
    const g = workGroup(it.work_type)
    if (!seen.has(g)) seen.set(g, t(`home.myWork.workType.${g}`, g))
  }
  return [...seen.entries()].map(([value, label]) => ({ value, label }))
})

const filteredItems = computed(() => {
  const q = search.value.trim().toLowerCase()
  return items.value.filter((it) => {
    if (filterWorkType.value && workGroup(it.work_type) !== filterWorkType.value) return false
    if (filterPriority.value && it.priority !== filterPriority.value) return false
    if (q && !matchesSearch(`${it.title} ${it.subtitle ?? ''} ${it.unit_label ?? ''}`, q)) return false
    return true
  })
})
const pageCount = computed(() => Math.max(1, Math.ceil(filteredItems.value.length / PAGE_SIZE)))
const pagedItems = computed(() => filteredItems.value.slice((page.value - 1) * PAGE_SIZE, page.value * PAGE_SIZE))
const rangeFrom = computed(() => (filteredItems.value.length === 0 ? 0 : (page.value - 1) * PAGE_SIZE + 1))
const rangeTo = computed(() => Math.min(page.value * PAGE_SIZE, filteredItems.value.length))
const goPage = (p: number) => {
  if (p >= 1 && p <= pageCount.value) page.value = p
}
// Any filter/scope/data change resets to the first page.
watch([filterWorkType, filterPriority, search, scope, items], () => { page.value = 1 })

const agendaTime = (ev: AgendaEvent): string => {
  if (ev.start_time) {
    // All-day entries (e.g. a task due-date) show the date; timed events show time.
    return ev.all_day
      ? formatTimestamp(ev.start_time, { locale: locale.value, format: { month: 'short', day: 'numeric' } })
      : formatTimestamp(ev.start_time, { locale: locale.value })
  }
  return ev.all_day ? t('home.myWork.agenda.allDay') : ''
}

const fetchMyWork = async (opts?: { silent?: boolean }) => {
  if (!opts?.silent) statsLoading.value = true
  try {
    myWork.value = await reportingApi.getMyWork()
  } catch (err) {
    console.error('[MyWorkView] Failed to load my-work:', err)
  } finally {
    statsLoading.value = false
  }
}

// The board is now the unified work queue (tasks + maintenance). Both the items
// and the per-scope tab counts come from one endpoint, so maintenance cases show
// up and the Agency-Queue count can't contradict the board.
const fetchItems = async (opts?: { silent?: boolean }) => {
  if (!opts?.silent) tasksLoading.value = true
  tasksError.value = null
  try {
    const res = await reportingApi.getMyWorkItems(scope.value, 100)
    items.value = res.items ?? []
    counts.value = res.counts ?? { mine: 0, agency: 0, unassigned: 0 }
  } catch (err) {
    console.error('[MyWorkView] Failed to load work items:', err)
    if (!items.value.length) tasksError.value = err instanceof Error ? err.message : String(err)
  } finally {
    tasksLoading.value = false
  }
}

const setScope = (next: WorkItemScope) => {
  if (scope.value === next) return
  scope.value = next
  fetchItems()
}

// --- Work-item actions (task-source rows only) -----------------------------
// After any mutation we refetch the unified list + the KPI strip so the board,
// its counts, and the KPIs stay in lock-step (the item shape differs from the
// Task the mutation returns, so a refetch is cleaner than an in-place splice).
const runAction = async (item: WorkItem, fn: () => Promise<Task>) => {
  if (busyTaskId.value) return
  busyTaskId.value = item.id
  tasksError.value = null
  try {
    await fn()
    await fetchItems({ silent: true })
    fetchMyWork({ silent: true })
  } catch (err) {
    console.error('[MyWorkView] Work-item action failed:', err)
    tasksError.value = err instanceof Error ? err.message : String(err)
    fetchItems({ silent: true })
  } finally {
    busyTaskId.value = null
  }
}

const onStart = (item: WorkItem) => runAction(item, () => tasksApi.startTask(item.id))
const onComplete = (item: WorkItem) => runAction(item, () => tasksApi.completeTask(item.id))
const onCancel = (item: WorkItem) => runAction(item, () => tasksApi.cancelTask(item.id))
const onSnooze = (item: WorkItem) => {
  const until = new Date(Date.now() + 24 * 60 * 60 * 1000).toISOString()
  runAction(item, () => tasksApi.snoozeTask(item.id, until))
}

// Time spent on a task (minutes, or hours and minutes as 1h30 or 1:30): the tax service report adds it up per owner.
const parseMinutes = (raw: string): number | null => {
  const s = raw.trim().toLowerCase().replace(/\s+/g, '')
  if (/^\d+$/.test(s)) return Number(s)
  const m = /^(\d+)[h:](\d{0,2})(?:min|m)?$/.exec(s)
  if (m) return Number(m[1]) * 60 + Number(m[2] || 0)
  return null
}

const onTime = async (item: WorkItem) => {
  const answer = await promptDialog({
    title: t('home.myWork.time.title'),
    message: t('home.myWork.time.message'),
    inputLabel: t('home.myWork.time.label'),
    placeholder: '1h30',
    confirmLabel: t('common.save')
  })
  if (answer === null) return
  const minutes = parseMinutes(answer)
  if (minutes === null || minutes > 24 * 60 * 31) {
    tasksError.value = t('home.myWork.time.invalid')
    return
  }
  runAction(item, () => tasksApi.patchTask(item.id, { action: 'set_time_spent', time_spent_minutes: minutes }))
}

// Reassign targets the task modal, which expects a Task — carry the fields it
// uses (id, title, current assignee) from the work item.
const onReassign = (item: WorkItem) => {
  reassignTarget.value = {
    id: item.id,
    title: item.title,
    assignee_user_id: item.assignee_user_id
  } as Task
}

const onReassigned = () => {
  reassignTarget.value = null
  fetchItems({ silent: true })
  fetchMyWork({ silent: true })
}

const onTaskCreated = () => {
  showNewTask.value = false
  fetchItems({ silent: true })
  fetchMyWork({ silent: true })
}

// --- Realtime debounced refetch --------------------------------------------
let refetchTimer: ReturnType<typeof setTimeout> | null = null
const scheduleRefetch = () => {
  if (refetchTimer) clearTimeout(refetchTimer)
  refetchTimer = setTimeout(() => {
    fetchMyWork({ silent: true })
    fetchItems({ silent: true })
  }, 1500)
}

const realtimeSnapshot = computed(() =>
  JSON.stringify([realtimeMaintenanceCounts.value, realtimeMonthlyRevenue.value, realtimeRenterCount.value])
)

const stopRealtimeWatch = watch(realtimeSnapshot, () => {
  if (!isRealtimeConnected.value) return
  scheduleRefetch()
})

// SSE — keep personal counts, agenda and the agency queue live on real events
// (existing per-tenant streams in internal/modules/realtime). Maintenance and
// notification events back the file/KPI counts; any event silently refetches.
const { isConnected: sseMaintenance } = useSSE({ endpoint: 'maintenance', events: ['maintenance_update'], onEvent: () => scheduleRefetch() })
const { isConnected: sseNotifications } = useSSE({ endpoint: 'notifications', events: ['message'], onEvent: () => scheduleRefetch() })
const isLive = computed(() => sseMaintenance.value || sseNotifications.value || isRealtimeConnected.value)

onMounted(async () => {
  await Promise.all([fetchMyWork(), fetchItems()])
  isInitialLoading.value = false
})

onUnmounted(() => {
  if (refetchTimer) clearTimeout(refetchTimer)
  stopRealtimeWatch()
  // The realtime connection is a shared singleton — intentionally left open.
})
</script>
