<!--
  WorkItemList — My Work's unified work queue (P1 of the unified-work-queue
  design). Renders one row per work item regardless of source: task rows act
  inline (Start / Complete / ⋯); maintenance rows are read-only overlays that
  link into the maintenance module. Driven by GET /reporting/my-work/items.
-->
<template>
  <div>
    <p v-if="!items.length" class="flex items-center gap-2 text-sm text-gray-500 px-2 py-10 justify-center">
      <CheckCircleIcon class="h-5 w-5 text-green-500" aria-hidden="true" />
      {{ t('home.myWork.board.empty', 'Nothing here — you’re all caught up.') }}
    </p>

    <div v-else class="overflow-x-auto">
      <table class="min-w-full text-sm">
        <thead>
          <tr class="text-left text-[11px] font-semibold uppercase tracking-wide text-gray-400 border-b border-gray-100">
            <th class="px-4 py-2.5">{{ t('home.myWork.board.col.task', 'Task') }}</th>
            <th class="px-4 py-2.5">{{ t('home.myWork.board.col.workType', 'Work type') }}</th>
            <th class="px-4 py-2.5">{{ t('home.myWork.board.col.property', 'Property / Unit') }}</th>
            <th class="px-4 py-2.5">{{ t('home.myWork.board.col.priority', 'Priority') }}</th>
            <th class="px-4 py-2.5">{{ t('home.myWork.board.col.due', 'Due date') }}</th>
            <th class="px-4 py-2.5 text-right">{{ t('home.myWork.board.col.actions', '') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="item in items"
            :key="item.id"
            class="border-b border-gray-50"
            :class="item.editable ? 'hover:bg-gray-50' : 'bg-indigo-50/30'"
            :data-testid="`work-item-${item.id}`"
          >
            <!-- Task + subtitle, with a source edge -->
            <td class="px-4 py-3" :class="item.editable ? 'border-l-2 border-primary-400' : 'border-l-2 border-indigo-300'">
              <div class="font-medium text-gray-900 flex items-center gap-2">
                <router-link
                  v-if="approvalLink(item)"
                  :to="approvalLink(item)!"
                  class="text-primary-700 hover:underline"
                  data-testid="approval-title-link"
                >{{ itemTitle(item) }}</router-link>
                <template v-else>{{ itemTitle(item) }}</template>
                <span
                  v-if="!item.editable && item.source !== 'approval'"
                  class="inline-flex items-center gap-1 text-[10px] font-semibold text-indigo-600 bg-indigo-50 rounded px-1.5 py-0.5"
                >
                  <span class="w-1 h-1 rounded-full bg-indigo-500" aria-hidden="true" />
                  {{ t('home.myWork.board.live', 'live') }}
                </span>
              </div>
              <div v-if="item.subtitle" class="text-xs text-gray-500 mt-0.5 capitalize">{{ item.subtitle }}</div>
            </td>

            <!-- Work-type chip -->
            <td class="px-4 py-3">
              <span
                class="inline-flex items-center gap-1.5 text-xs font-semibold px-2.5 py-0.5 rounded-full"
                :class="workTypeChip(item.work_type).cls"
              >
                <span class="w-1.5 h-1.5 rounded-full" :class="workTypeChip(item.work_type).dot" aria-hidden="true" />
                {{ workTypeChip(item.work_type).label }}
              </span>
            </td>

            <!-- Property / Unit -->
            <td class="px-4 py-3 text-gray-600">
              <span v-if="item.unit_label">{{ t('home.myWork.board.unit', { n: item.unit_label }) }}</span>
              <span v-else class="text-gray-300">—</span>
            </td>

            <!-- Priority -->
            <td class="px-4 py-3">
              <span class="text-xs font-bold px-2 py-0.5 rounded-full" :class="priorityPill(item.priority)">
                {{ t(`home.myWork.priority.${item.priority}`) }}
              </span>
            </td>

            <!-- Due date -->
            <td class="px-4 py-3 tabular-nums">
              <span v-if="item.due_at" :class="isOverdue(item.due_at) ? 'text-red-600 font-semibold' : 'text-gray-600'">
                {{ dueLabel(item.due_at) }}
              </span>
              <span v-else class="text-gray-300">—</span>
            </td>

            <!-- Actions (kebab menu) -->
            <td class="px-4 py-3">
              <div v-if="approvalLink(item)" class="flex justify-end">
                <router-link
                  :to="approvalLink(item)!"
                  class="inline-flex items-center gap-1 rounded-lg border border-primary-200 bg-primary-50 px-3 py-1 text-xs font-semibold text-primary-700 hover:bg-primary-100"
                  data-testid="approval-review-link"
                >
                  {{ t('leaseApprovals.workItem.review', 'Review') }}
                  <ArrowTopRightOnSquareIcon class="h-3 w-3" aria-hidden="true" />
                </router-link>
              </div>
              <div v-else class="relative flex justify-end">
                <button
                  type="button"
                  class="p-1.5 rounded-lg text-gray-400 hover:text-gray-700 hover:bg-gray-100 disabled:opacity-40"
                  :aria-label="t('home.myWork.board.menu', 'Actions')"
                  :aria-expanded="openMenu === item.id"
                  :disabled="busyId === item.id"
                  @click.stop="toggleMenu(item.id)"
                >
                  <EllipsisVerticalIcon class="h-4 w-4" aria-hidden="true" />
                </button>
                <div
                  v-if="openMenu === item.id"
                  class="absolute right-0 top-9 z-20 w-44 rounded-lg border border-gray-200 bg-white shadow-lg py-1"
                  role="menu"
                  @click.stop
                >
                  <template v-if="item.editable && canWrite">
                    <button
                      v-if="item.status === 'open' || item.status === 'snoozed'"
                      type="button" class="menu-item text-primary-600" role="menuitem"
                      @click="act('start', item)"
                    >{{ t('home.myWork.board.actions.start', 'Start') }}</button>
                    <button type="button" class="menu-item text-green-600" role="menuitem" @click="act('complete', item)">
                      {{ t('home.myWork.board.actions.complete', 'Complete') }}
                    </button>
                    <button type="button" class="menu-item text-gray-700" role="menuitem" @click="act('reassign', item)">
                      {{ t('home.myWork.board.actions.reassign', 'Reassign') }}
                    </button>
                    <button
                      v-if="item.source === 'task'"
                      type="button"
                      class="menu-item text-gray-700"
                      role="menuitem"
                      :data-testid="`work-item-time-${item.id}`"
                      @click="act('time', item)"
                    >{{ t('home.myWork.board.actions.time') }}</button>
                    <button type="button" class="menu-item text-amber-600" role="menuitem" @click="act('snooze', item)">
                      {{ t('home.myWork.board.actions.snooze', 'Snooze') }}
                    </button>
                    <div class="my-1 border-t border-gray-100"></div>
                    <button type="button" class="menu-item text-red-600" role="menuitem" @click="act('cancel', item)">
                      {{ t('home.myWork.board.actions.cancel', 'Cancel') }}
                    </button>
                  </template>
                  <router-link
                    v-else-if="!item.editable"
                    :to="maintenanceLink(item)"
                    class="menu-item flex items-center gap-1.5 text-primary-600"
                    role="menuitem"
                    @click="openMenu = null"
                  >
                    {{ t('home.myWork.board.actions.open', 'Open request') }}
                    <ArrowTopRightOnSquareIcon class="h-3 w-3" aria-hidden="true" />
                  </router-link>
                  <p v-else class="px-3 py-2 text-xs text-gray-400">{{ t('home.myWork.board.noActions', 'No actions') }}</p>
                </div>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- click-away backdrop -->
    <div v-if="openMenu" class="fixed inset-0 z-10" aria-hidden="true" @click="openMenu = null"></div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { RouteLocationRaw } from 'vue-router'
import { CheckCircleIcon, ArrowTopRightOnSquareIcon, EllipsisVerticalIcon } from '@heroicons/vue/24/outline'
import type { WorkItem } from '@/services/reportingApi'

defineProps<{
  items: WorkItem[]
  canWrite: boolean
  busyId?: string | null
}>()

const emit = defineEmits<{
  (e: 'start' | 'complete' | 'snooze' | 'cancel' | 'reassign' | 'time', item: WorkItem): void
}>()

const { t, te } = useI18n()

// Kebab menu — one open at a time; a fixed backdrop closes it on outside click.
const openMenu = ref<string | null>(null)
const toggleMenu = (id: string) => {
  openMenu.value = openMenu.value === id ? null : id
}
const act = (e: 'start' | 'complete' | 'snooze' | 'cancel' | 'reassign' | 'time', item: WorkItem) => {
  openMenu.value = null
  emit(e, item)
}

// work_type → chip. Maps the task categories + "maintenance" onto the agency's
// work-type vocabulary (Leasing / Maintenance / Finance / Collection / …).
const WORK_TYPE: Record<string, { key: string; fallback: string; cls: string; dot: string }> = {
  maintenance: { key: 'maintenance', fallback: 'Maintenance', cls: 'text-amber-700 bg-amber-50', dot: 'bg-amber-500' },
  lease_terms_approval: { key: 'leasing', fallback: 'Leasing', cls: 'text-blue-700 bg-blue-50', dot: 'bg-blue-500' },
  rental: { key: 'leasing', fallback: 'Leasing', cls: 'text-blue-700 bg-blue-50', dot: 'bg-blue-500' },
  move_in_out: { key: 'leasing', fallback: 'Leasing', cls: 'text-blue-700 bg-blue-50', dot: 'bg-blue-500' },
  owner_decision: { key: 'finance', fallback: 'Finance', cls: 'text-purple-700 bg-purple-50', dot: 'bg-purple-500' },
  owner_succession_review: { key: 'finance', fallback: 'Finance', cls: 'text-purple-700 bg-purple-50', dot: 'bg-purple-500' },
  collection: { key: 'collection', fallback: 'Collection', cls: 'text-green-700 bg-green-50', dot: 'bg-green-500' },
  dispute: { key: 'dispute', fallback: 'Dispute', cls: 'text-rose-700 bg-rose-50', dot: 'bg-rose-500' },
  general: { key: 'general', fallback: 'General', cls: 'text-slate-600 bg-slate-100', dot: 'bg-slate-400' }
}

const workTypeChip = (wt: string) => {
  const m = WORK_TYPE[wt] ?? (wt.startsWith('payment_') ? WORK_TYPE.owner_decision : WORK_TYPE.general)
  return { label: t(`home.myWork.workType.${m.key}`, m.fallback), cls: m.cls, dot: m.dot }
}

const priorityPill = (p: string): string => {
  switch (p) {
    case 'critical':
    case 'high':
      return 'text-red-700 bg-red-50'
    case 'medium':
      return 'text-amber-700 bg-amber-50'
    default:
      return 'text-slate-600 bg-slate-100'
  }
}

const isOverdue = (due: string): boolean => new Date(due).getTime() < Date.now()

const dueLabel = (due: string): string => {
  const d = new Date(due)
  const now = new Date()
  const sameDay = d.toDateString() === now.toDateString()
  if (sameDay) return t('home.myWork.board.today', 'Today')
  return d.toLocaleDateString(undefined, { month: 'short', day: 'numeric' })
}

// Approval rows open where the decision is made: a proforma on the approver screen, a payment
// exception in the Payment Center's approvals and exceptions queue.
const approvalLink = (item: WorkItem): RouteLocationRaw | null => {
  // A succession to confirm opens on the owner it concerns.
  if (item.link_entity_type === 'owner' && item.link_entity_id) return { name: 'owners-detail', params: { id: item.link_entity_id } }
  if (item.source !== 'approval' || !item.link_entity_id) return null
  if (item.link_entity_type === 'prospect') return { name: 'lease-approval-prospect', params: { prospectId: item.link_entity_id } }
  if (item.link_entity_type === 'payment_exception') return { name: 'payment-center', query: { tab: 'approvals' } }
  return null
}

// Payment Center items are titled in the reader's language from their kind.
const itemTitle = (item: WorkItem): string => {
  if (item.work_type === 'owner_succession_review') return t('home.myWork.ownerSuccessionReview')
  if (item.work_type.startsWith('payment_')) {
    const key = `home.myWork.payment.${item.work_type.slice('payment_'.length)}`
    if (te(key)) return t(key)
  }
  return item.title
}

const maintenanceLink = (item: WorkItem): RouteLocationRaw => ({
  name: 'agency-maintenance-request-detail',
  params: { id: item.link_entity_id || item.id }
})
</script>

<style scoped>
.menu-item {
  display: block;
  width: 100%;
  text-align: left;
  padding: 0.375rem 0.75rem;
  font-size: 0.8125rem;
  font-weight: 500;
}
.menu-item:hover {
  background-color: #f9fafb;
}
.menu-item:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}
</style>
