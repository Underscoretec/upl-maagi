<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { useEngagementStore } from '@/stores/engagementStore'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { toast } from '@/utils/toast'
import type { Engagement } from '@/types/engagement'
import PageHeader from '@/components/ui/PageHeader.vue'
import Button from '@/components/ui/Button.vue'
import { Briefcase, Plus, ChevronRight, Home, TrendingUp, Receipt, Calendar, CheckCircle2, PauseCircle, FileEdit, XCircle, AlertTriangle, Play, Pause, X } from 'lucide-vue-next'

const router = useRouter()
const route = useRoute()
const { t } = useTranslation()
const store = useEngagementStore()
const { can: _can } = useRolePermissions()
void _can
// Engagement management actions are intentionally open at the UI layer;
// backend authorizes each action. See EngagementDetailView for context.
const canManageEngagements = computed(() => true)

const propertyIdFromRoute = computed(() =>
  route.name === 'property-engagements' ? (route.params.id as string) : undefined,
)

onMounted(async () => {
  if (propertyIdFromRoute.value) {
    store.setFilters({ property_id: propertyIdFromRoute.value })
  }
  const typeFromQuery = route.query.type as string | undefined
  if (typeFromQuery && ['rental', 'sales', 'tax'].includes(typeFromQuery)) {
    store.setFilters({ engagement_type: typeFromQuery })
    selectedType.value = typeFromQuery
  }
  await Promise.all([store.fetchEngagements(), store.fetchStatistics()])
})

watch(propertyIdFromRoute, (id) => {
  if (id) store.setFilters({ property_id: id })
  store.fetchEngagements()
})

function setPage(p: number) {
  store.setPage(p)
  store.fetchEngagements()
}

function goToDetail(id: string) {
  router.push({ name: 'engagements-detail', params: { id } })
}

function goToCreate() {
  const q = propertyIdFromRoute.value ? { propertyId: propertyIdFromRoute.value } : {}
  router.push({ name: 'engagements-create', query: q })
}

const breadcrumbs = computed(() => {
  const base = [{ label: t('engagements.title', 'Engagements'), path: '/engagements' }]
  if (route.name === 'property-engagements') {
    base.unshift({ label: t('engagements.property', 'Property'), path: `/properties/${route.params.id}` })
  }
  return base
})

const statusOptions = computed(() => [
  { value: '', label: t('engagements.filters.all', 'All') },
  { value: 'draft', label: t('engagements.status.draft', 'Draft') },
  { value: 'active', label: t('engagements.status.active', 'Active') },
  { value: 'paused', label: t('engagements.status.paused', 'Paused') },
  { value: 'closed', label: t('engagements.status.closed', 'Closed') },
])

const typeOptions = computed(() => [
  { value: '', label: t('engagements.filters.allTypes', 'All types') },
  { value: 'rental', label: t('engagements.types.rental', 'Rental') },
  { value: 'sales', label: t('engagements.types.sales', 'Sales') },
  { value: 'tax', label: t('engagements.types.tax', 'Tax') },
])

const selectedStatus = ref(store.filters.status ?? '')
const selectedType = ref(store.filters.engagement_type ?? '')

watch(selectedStatus, (v) => {
  store.setFilters({ status: v || undefined })
  store.fetchEngagements()
})

watch(selectedType, (v) => {
  store.setFilters({ engagement_type: v || undefined })
  store.fetchEngagements()
})

const kpiRow1Styles = [
  { icon: Briefcase, iconBg: 'bg-zinc-100 dark:bg-zinc-800', iconColor: 'text-zinc-600 dark:text-zinc-300', bgCircle: 'bg-zinc-50 dark:bg-zinc-800', valueColor: 'text-zinc-900 dark:text-zinc-100' },
  { icon: CheckCircle2, iconBg: 'bg-primary-50 dark:bg-primary-700/20', iconColor: 'text-primary dark:text-primary-400', bgCircle: 'bg-primary-50 dark:bg-primary-700/10', valueColor: 'text-primary dark:text-primary-400' },
  { icon: PauseCircle, iconBg: 'bg-amber-50 dark:bg-amber-900/20', iconColor: 'text-amber-600 dark:text-amber-400', bgCircle: 'bg-amber-50 dark:bg-amber-900/10', valueColor: 'text-amber-600 dark:text-amber-400' },
  { icon: FileEdit, iconBg: 'bg-sky-50 dark:bg-sky-900/20', iconColor: 'text-sky-600 dark:text-sky-400', bgCircle: 'bg-sky-50 dark:bg-sky-900/10', valueColor: 'text-sky-600 dark:text-sky-400' },
  { icon: XCircle, iconBg: 'bg-zinc-100 dark:bg-zinc-800', iconColor: 'text-zinc-500 dark:text-zinc-400', bgCircle: 'bg-zinc-50 dark:bg-zinc-800', valueColor: 'text-zinc-500 dark:text-zinc-400' },
]

const kpiRow2Styles = [
  { icon: Home, iconBg: 'bg-primary-50 dark:bg-primary-700/20', iconColor: 'text-primary dark:text-primary-400', bgCircle: 'bg-primary-50 dark:bg-primary-700/10', valueColor: 'text-primary dark:text-primary-400' },
  { icon: TrendingUp, iconBg: 'bg-primary-50 dark:bg-primary-700/20', iconColor: 'text-primary dark:text-primary-400', bgCircle: 'bg-primary-50 dark:bg-primary-700/10', valueColor: 'text-primary dark:text-primary-400' },
  { icon: Receipt, iconBg: 'bg-violet-50 dark:bg-violet-900/20', iconColor: 'text-violet-600 dark:text-violet-400', bgCircle: 'bg-violet-50 dark:bg-violet-900/10', valueColor: 'text-violet-600 dark:text-violet-400' },
  { icon: AlertTriangle, iconBg: 'bg-amber-50 dark:bg-amber-900/20', iconColor: 'text-amber-600 dark:text-amber-400', bgCircle: 'bg-amber-50 dark:bg-amber-900/10', valueColor: 'text-amber-600 dark:text-amber-400' },
]

const stats = computed(() => store.statistics)
const kpiRow1 = computed(() => [
  { label: t('engagements.dashboard.totalEngagements', 'Total'), value: stats.value?.total ?? 0 },
  { label: t('engagements.dashboard.activeEngagements', 'Active'), value: stats.value?.by_status?.active ?? 0 },
  { label: t('engagements.dashboard.pausedEngagements', 'Paused'), value: stats.value?.by_status?.paused ?? 0 },
  { label: t('engagements.dashboard.draftEngagements', 'Draft'), value: stats.value?.by_status?.draft ?? 0 },
  { label: t('engagements.dashboard.closedEngagements', 'Closed'), value: stats.value?.by_status?.closed ?? 0 },
])
const kpiRow2 = computed(() => [
  { label: t('engagements.dashboard.rentalEngagements', 'Rental'), value: stats.value?.by_type?.rental ?? 0 },
  { label: t('engagements.dashboard.salesEngagements', 'Sales'), value: stats.value?.by_type?.sales ?? 0 },
  { label: t('engagements.dashboard.taxEngagements', 'Tax'), value: stats.value?.by_type?.tax ?? 0 },
  { label: t('engagements.dashboard.expiringSoon', 'Expiring soon'), value: stats.value?.expiring_soon ?? 0 },
])

function propertyLabel(e: Engagement) {
  return e.property_title || e.property_city || e.property_id?.slice(-8) || e.property_id
}

function statusBadgeClass(status: string) {
  const map: Record<string, string> = {
    draft: 'bg-zinc-100 text-zinc-700 dark:bg-zinc-800 dark:text-zinc-300',
    active: 'bg-primary-100 text-primary-700 dark:bg-primary-700/30 dark:text-primary-400',
    paused: 'bg-amber-100 text-amber-800 dark:bg-amber-900/30 dark:text-amber-400',
    closed: 'bg-zinc-100 text-zinc-600 dark:bg-zinc-700 dark:text-zinc-400',
  }
  return map[status] ?? 'bg-zinc-100 text-zinc-700 dark:bg-zinc-800 dark:text-zinc-300'
}

function typeBadgeClass(type: string) {
  const map: Record<string, string> = {
    rental: 'bg-primary-50 text-primary-700 dark:bg-primary-700/30 dark:text-primary-400',
    sales: 'bg-primary-50 text-primary-700 dark:bg-primary-700/30 dark:text-primary-400',
    tax: 'bg-violet-50 text-violet-800 dark:bg-violet-900/30 dark:text-violet-400',
  }
  return map[type] ?? 'bg-zinc-100 text-zinc-600 dark:bg-zinc-700 dark:text-zinc-400'
}

function formatStartDate(dateStr: string | undefined) {
  if (!dateStr) return '—'
  // DD/MM/YYYY across both EN and FR — matches the rest of the app's date pattern.
  return new Date(dateStr).toLocaleDateString('en-GB', { day: '2-digit', month: '2-digit', year: 'numeric' })
}

const transitioningId = ref<string | null>(null)
const closeConfirmId = ref<string | null>(null)

async function handleActivate(e: Engagement) {
  transitioningId.value = e.id
  try {
    await store.activate(e.id)
    toast.success(t('engagements.actions.activateSuccess', 'Engagement activated successfully'))
    await Promise.all([store.fetchEngagements(), store.fetchStatistics()])
  } catch (err) {
    toast.error(t('engagements.actions.activateError', 'Failed to activate engagement'))
  } finally {
    transitioningId.value = null
  }
}

async function handlePause(e: Engagement) {
  transitioningId.value = e.id
  try {
    await store.pause(e.id)
    toast.success(t('engagements.actions.pauseSuccess', 'Engagement paused'))
    await Promise.all([store.fetchEngagements(), store.fetchStatistics()])
  } catch (err) {
    toast.error(t('engagements.actions.pauseError', 'Failed to pause engagement'))
  } finally {
    transitioningId.value = null
  }
}

function requestClose(e: Engagement) {
  closeConfirmId.value = e.id
}

function cancelClose() {
  closeConfirmId.value = null
}

async function confirmClose() {
  const eid = closeConfirmId.value
  if (!eid) return
  closeConfirmId.value = null
  transitioningId.value = eid
  try {
    await store.close(eid)
    toast.success(t('engagements.actions.closeSuccess', 'Engagement closed'))
    await Promise.all([store.fetchEngagements(), store.fetchStatistics()])
  } catch (err) {
    toast.error(t('engagements.actions.closeError', 'Failed to close engagement'))
  } finally {
    transitioningId.value = null
  }
}
</script>

<template>
  <div class="bg-zinc-50">
    <div class="max-w-7xl mx-auto space-y-6">
      <PageHeader
        :title="t('engagements.title', 'Engagements')"
        :breadcrumbs="breadcrumbs"
      />

      <!-- KPI row: Portfolio + Type breakdown + Pending ops -->
      <div v-if="!store.isLoadingStats" class="grid grid-cols-1 md:grid-cols-4 gap-4">
        <!-- Total Portfolio -->
        <div class="bg-white p-6 rounded-3xl border border-zinc-100 shadow-sm flex items-center justify-between">
          <div>
            <span class="text-xs font-medium text-zinc-500 uppercase">{{ t('engagements.dashboard.totalEngagements', 'Total Portfolio') }}</span>
            <div class="text-3xl font-semibold tracking-tight text-zinc-900 mt-1">{{ stats?.total ?? 0 }}</div>
          </div>
          <div class="flex flex-col items-end gap-1">
            <span v-if="(stats?.by_status?.active ?? 0) > 0" class="px-2 py-1 bg-primary-50 text-primary-700 text-[10px] font-medium rounded-lg border border-primary-100">
              {{ stats?.by_status?.active ?? 0 }} {{ t('engagements.status.active', 'Active') }}
            </span>
            <span v-if="(stats?.expiring_soon ?? 0) > 0" class="px-2 py-1 bg-rose-50 text-rose-600 text-[10px] font-medium rounded-lg border border-rose-100">
              {{ stats?.expiring_soon ?? 0 }} {{ t('engagements.dashboard.expiringSoon', 'Expiring') }}
            </span>
          </div>
        </div>

        <!-- Type breakdown -->
        <div class="bg-white p-6 rounded-3xl border border-zinc-100 shadow-sm col-span-1 md:col-span-2 flex items-center justify-around">
          <div class="text-center">
            <span class="text-xs font-medium text-zinc-500 uppercase">{{ t('engagements.types.rental', 'Rental') }}</span>
            <div class="text-xl font-semibold text-primary mt-1">{{ stats?.by_type?.rental ?? 0 }}</div>
          </div>
          <div class="w-[1px] h-8 bg-zinc-100"></div>
          <div class="text-center">
            <span class="text-xs font-medium text-zinc-500 uppercase">{{ t('engagements.types.tax', 'Tax') }}</span>
            <div class="text-xl font-semibold text-violet-600 mt-1">{{ stats?.by_type?.tax ?? 0 }}</div>
          </div>
          <div class="w-[1px] h-8 bg-zinc-100"></div>
          <div class="text-center" :class="(stats?.by_type?.sales ?? 0) === 0 ? 'opacity-40' : ''">
            <span class="text-xs font-medium text-zinc-500 uppercase">{{ t('engagements.types.sales', 'Sales') }}</span>
            <div class="text-xl font-semibold text-zinc-900 mt-1">{{ stats?.by_type?.sales ?? 0 }}</div>
          </div>
        </div>

        <!-- Pending ops -->
        <div class="bg-amber-50 p-6 rounded-3xl border border-amber-100 flex items-center justify-between overflow-hidden relative">
          <div class="z-10">
            <span class="text-xs font-medium text-amber-700 uppercase">{{ t('engagements.dashboard.pendingOps', 'Pending Ops') }}</span>
            <div class="flex items-baseline gap-2 mt-1">
              <span class="text-2xl font-semibold text-zinc-900">{{ (stats?.by_status?.draft ?? 0) + (stats?.by_status?.paused ?? 0) }}</span>
              <span class="text-xs text-amber-600 font-medium">{{ t('engagements.dashboard.draftsPaused', 'Drafts / Paused') }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Filters -->
      <div class="flex flex-col md:flex-row justify-between items-center gap-4 bg-white p-4 rounded-3xl border border-zinc-100 shadow-sm">
        <div class="flex items-center gap-3">
          <span class="text-xs  text-zinc-400 uppercase ml-2">{{ t('engagements.filters.filterBy', 'Filters') }}</span>
          <select
            v-model="selectedType"
            class="bg-zinc-50 border border-zinc-200 text-sm  rounded-xl px-4 py-2 focus:ring-2 focus:ring-primary/20 outline-none cursor-pointer"
          >
            <option v-for="opt in typeOptions" :key="opt.value" :value="opt.value">{{ opt.label }}</option>
          </select>
          <select
            v-model="selectedStatus"
            class="bg-zinc-50 border border-zinc-200 text-sm  rounded-xl px-4 py-2 focus:ring-2 focus:ring-primary/20 outline-none cursor-pointer"
          >
            <option v-for="opt in statusOptions" :key="opt.value" :value="opt.value">{{ opt.label }}</option>
          </select>
        </div>
        <Button v-if="canManageEngagements" class="gap-2 shrink-0" @click="goToCreate">
          <Plus class="w-4 h-4" />
          {{ t('engagements.createEngagement', 'Add engagement') }}
        </Button>
      </div>

      <!-- Table -->
      <div class="bg-white rounded-2xl border border-zinc-100 shadow-sm overflow-hidden">
        <div v-if="store.isLoading" class="flex items-center justify-center py-16">
          <div class="animate-spin rounded-full h-10 w-10 border-2 border-primary border-t-transparent" />
        </div>
        <template v-else>
          <div class="overflow-x-auto">
            <table class="w-full text-left border-collapse">
              <thead>
                <tr class="bg-zinc-50/50 border-b border-zinc-100">
                  <th class="px-8 py-5 text-[10px]  text-zinc-400 uppercase ">{{ t('engagements.table.property', 'Property Details') }}</th>
                  <th class="px-6 py-5 text-[10px]  text-zinc-400 uppercase  hidden sm:table-cell">{{ t('engagements.table.type', 'Category') }}</th>
                  <th class="px-6 py-5 text-[10px]  text-zinc-400 uppercase ">{{ t('engagements.table.status', 'Status') }}</th>
                  <th class="px-6 py-5 text-[10px]  text-zinc-400 uppercase  text-center hidden md:table-cell">{{ t('engagements.table.commission', 'Commission') }}</th>
                  <th class="px-6 py-5 text-[10px]  text-zinc-400 uppercase  hidden sm:table-cell">{{ t('engagements.table.startDate', 'Start') }}</th>
                  <th class="px-6 py-5 text-[10px]  text-zinc-400 uppercase ">{{ t('engagements.table.actions', 'Actions') }}</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-zinc-50">
                <tr
                  v-for="e in store.engagements"
                  :key="e.id"
                  class="hover:bg-zinc-50 transition-all duration-200 group"
                >
                  <td class="px-8 py-6">
                    <div class="flex flex-col">
                      <span class="text-sm  text-zinc-900">{{ propertyLabel(e) }}</span>
                      <span v-if="e.property_city" class="text-[11px] text-zinc-400 mt-0.5 font-medium ">{{ e.property_city }}</span>
                    </div>
                  </td>
                  <td class="px-6 py-6 hidden sm:table-cell">
                    <span
                      class="px-3 py-1 text-[10px]  rounded-lg border text-zinc-400"
                      :class="
                        e.engagement_type === 'rental' ? 'bg-primary-50 text-primary border-primary-100' :
                        e.engagement_type === 'tax' ? 'bg-purple-50 text-purple-600 border-purple-100' :
                        'bg-primary-50 text-primary border-primary-100'
                      "
                    >
                      {{ t(`engagements.types.${e.engagement_type}`, e.engagement_type).toUpperCase() }}
                    </span>
                  </td>
                  <td class="px-6 py-6">
                    <div class="flex items-center gap-2">
                      <div
                        class="w-1.5 h-1.5 rounded-full"
                        :class="
                          e.status === 'active' ? 'bg-primary-700 animate-pulse' :
                          e.status === 'paused' ? 'bg-amber-500' :
                          e.status === 'draft' ? 'bg-sky-400' :
                          'bg-zinc-300'
                        "
                      ></div>
                      <span class="text-xs  text-zinc-700">{{ t(`engagements.status.${e.status}`, e.status) }}</span>
                    </div>
                  </td>
                  <td class="px-6 py-6 text-center hidden md:table-cell">
                    <span class="text-sm " :class="e.commission_rate != null ? 'text-zinc-900' : 'text-zinc-300'">
                      {{ e.commission_rate != null ? `${e.commission_rate}%` : '—' }}
                    </span>
                  </td>
                  <td class="px-6 py-6 text-zinc-500 text-sm hidden sm:table-cell">
                    {{ formatStartDate(e.start_date) }}
                  </td>
                  <td class="px-6 py-6">
                    <div class="flex items-center gap-2">
                      <button
                        v-if="canManageEngagements && (e.status === 'active')"
                        type="button"
                        :disabled="transitioningId === e.id"
                        class="inline-flex items-center gap-1.5 px-4 py-2 bg-amber-50 text-amber-700 text-xs  rounded-lg border border-amber-200 hover:bg-amber-100 transition-colors disabled:opacity-50"
                        @click.stop="handlePause(e)"
                      >
                        <Pause class="w-3.5 h-3.5" />
                        {{ t('engagements.actions.pause', 'Pause') }}
                      </button>
                      <button
                        v-if="canManageEngagements && (e.status === 'draft' || e.status === 'paused')"
                        type="button"
                        :disabled="transitioningId === e.id"
                        class="inline-flex items-center gap-1.5 px-4 py-2 bg-primary-50 text-primary-700 text-xs  rounded-lg border border-primary-200 hover:bg-primary-100 transition-colors disabled:opacity-50"
                        @click.stop="handleActivate(e)"
                      >
                        <Play class="w-3.5 h-3.5" />
                        {{ e.status === 'paused' ? t('engagements.actions.reactivate', 'Resume') : t('engagements.actions.activate', 'Activate') }}
                      </button>
                      <button
                        v-if="canManageEngagements && e.status !== 'closed'"
                        type="button"
                        :disabled="transitioningId === e.id"
                        class="inline-flex items-center gap-1.5 px-4 py-2 bg-rose-50 text-rose-700 text-xs font-semibold rounded-lg border border-rose-200 hover:bg-rose-100 transition-colors disabled:opacity-50"
                        @click.stop="requestClose(e)"
                      >
                        <X class="w-3.5 h-3.5" />
                        {{ t('engagements.actions.close', 'Close') }}
                      </button>
                      <button
                        class="inline-flex items-center gap-1 px-3 py-2 text-primary text-xs font-semibold hover:bg-primary-50 rounded-lg transition-colors border border-transparent hover:border-primary-100"
                        @click="goToDetail(e.id)"
                      >
                        {{ t('common.buttons.viewDetails', 'View') }}
                        <ChevronRight class="w-4 h-4" />
                      </button>
                    </div>
                  </td>
                </tr>
                <tr v-if="store.engagements.length === 0">
                  <td colspan="6" class="py-16 text-center">
                    <div class="flex flex-col items-center gap-3">
                      <div class="flex h-12 w-12 items-center justify-center rounded-full bg-zinc-100">
                        <Briefcase class="w-6 h-6 text-zinc-400" />
                      </div>
                      <p class="text-sm font-medium text-zinc-900">{{ t('engagements.empty.title', 'No engagements found.') }}</p>
                      <p class="text-sm text-zinc-500 max-w-sm">{{ t('engagements.empty.subtitle', 'Create an engagement to get started.') }}</p>
                      <Button v-if="canManageEngagements" size="sm" class="gap-2 mt-1" @click="goToCreate">
                        <Plus class="w-4 h-4" />
                        {{ t('engagements.createEngagement', 'Add engagement') }}
                      </Button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- Pagination -->
          <div
            v-if="store.totalPages > 1"
            class="px-8 py-4 bg-zinc-50/30 border-t border-zinc-100 flex justify-between items-center"
          >
            <span class="text-[10px]  text-zinc-400 uppercase">
              {{ t('accounts.showing', 'Showing') }} {{ (store.page - 1) * store.pageSize + 1 }}–{{ Math.min(store.page * store.pageSize, store.totalItems) }} {{ t('accounts.of', 'of') }} {{ store.totalItems }}
            </span>
            <div class="flex gap-2">
              <button
                :disabled="store.page <= 1"
                class="p-2 border border-zinc-200 rounded-lg bg-white disabled:opacity-50 disabled:cursor-not-allowed hover:bg-zinc-50"
                @click="setPage(store.page - 1)"
              >
                <svg class="w-4 h-4" fill="currentColor" viewBox="0 0 20 20"><path d="M12.707 5.293a1 1 0 010 1.414L9.414 10l3.293 3.293a1 1 0 01-1.414 1.414l-4-4a1 1 0 010-1.414l4-4a1 1 0 011.414 0z"/></svg>
              </button>
              <button
                :disabled="store.page >= store.totalPages"
                class="p-2 border border-zinc-200 rounded-lg bg-white disabled:opacity-50 disabled:cursor-not-allowed hover:bg-zinc-50"
                @click="setPage(store.page + 1)"
              >
                <svg class="w-4 h-4" fill="currentColor" viewBox="0 0 20 20"><path d="M7.293 14.707a1 1 0 010-1.414L10.586 10 7.293 6.707a1 1 0 011.414-1.414l4 4a1 1 0 010 1.414l-4 4a1 1 0 01-1.414 0z"/></svg>
              </button>
            </div>
          </div>
        </template>
      </div>
    </div>

    <!-- Close confirmation dialog -->
    <Teleport to="body">
      <div v-if="closeConfirmId" class="fixed inset-0 z-50 flex items-center justify-center">
        <div class="absolute inset-0 bg-zinc-900/30" @click="cancelClose" />
        <div
          role="dialog"
          aria-modal="true"
          aria-labelledby="close-engagement-title"
          class="relative bg-white dark:bg-zinc-900 rounded-xl shadow-xl p-6 max-w-md w-full mx-4 border border-zinc-200 dark:border-zinc-700"
        >
          <h3 id="close-engagement-title" class="text-lg  text-zinc-900 mb-2">
            {{ t('engagements.actions.closeConfirmTitle', 'Close engagement?') }}
          </h3>
          <p class="text-sm text-zinc-500 mb-6">
            {{ t('engagements.actions.closeConfirmMessage', 'This action is permanent. A closed engagement cannot be reopened.') }}
          </p>
          <div class="flex justify-end gap-3">
            <Button variant="outline" size="sm" @click="cancelClose">
              {{ t('common.buttons.cancel', 'Cancel') }}
            </Button>
            <Button variant="destructive" size="sm" @click="confirmClose">
              {{ t('engagements.actions.confirmClose', 'Close engagement') }}
            </Button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>
