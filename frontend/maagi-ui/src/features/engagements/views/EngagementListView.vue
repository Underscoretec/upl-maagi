<template>
  <div class="p-6">
    <!-- Page Header -->
    <div class="mb-6 flex items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold text-gray-900">{{ t('engagements.title') }}</h1>
        <p class="mt-1 text-sm text-gray-500">{{ t('engagements.subtitle') }}</p>
      </div>
      <router-link :to="{ name: 'engagements-create' }" class="btn-primary flex items-center gap-2">
        <PlusIcon class="h-5 w-5" aria-hidden="true" />
        {{ t('engagements.createEngagement') }}
      </router-link>
    </div>

    <!-- KPI cards: what needs attention (click to filter) -->
    <section
      class="mb-4 grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3"
      :aria-label="t('engagements.list.kpiLabel')"
      data-testid="kpi-cards"
    >
      <component
        :is="card.apply ? 'button' : 'div'"
        v-for="card in kpiCards"
        :key="card.key"
        v-bind="card.apply ? { type: 'button', 'aria-pressed': card.active } : {}"
        class="text-left rounded-lg border px-4 py-3 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
        :class="[card.tint, card.active ? 'ring-2 ring-primary-300' : '', card.apply ? 'hover:shadow-sm' : '']"
        :data-testid="`kpi-${card.key}`"
        @click="card.apply && card.apply()"
      >
        <span class="block text-xs font-medium text-gray-600">{{ card.label }}</span>
        <span class="block text-3xl font-bold leading-tight" :class="card.color" data-testid="kpi-value">{{ card.value }}</span>
        <span v-if="card.sub" class="block text-xs text-gray-500" data-testid="kpi-sub">{{ card.sub }}</span>
      </component>
    </section>

    <!-- Toolbar -->
    <div class="mb-4 flex flex-col lg:flex-row lg:items-center gap-3">
      <div role="group" :aria-label="t('engagements.list.viewMode')" class="inline-flex rounded-lg border border-gray-300 bg-white p-0.5 self-start">
        <button
          v-for="m in modes"
          :key="m"
          type="button"
          :aria-pressed="mode === m"
          class="px-4 py-1.5 text-sm font-medium rounded-md focus:outline-none focus:ring-2 focus:ring-primary-500"
          :class="mode === m ? 'bg-primary-600 text-white' : 'text-gray-700 hover:bg-gray-100'"
          @click="setMode(m)"
        >
          {{ t(`engagements.list.mode.${m}`) }}
        </button>
      </div>

      <div class="relative flex-1 min-w-0">
        <MagnifyingGlassIcon class="h-5 w-5 text-gray-400 absolute left-3 top-1/2 -translate-y-1/2" aria-hidden="true" />
        <input
          v-model="search"
          type="search"
          data-testid="engagement-search"
          :aria-label="t('engagements.list.searchLabel')"
          :placeholder="t('engagements.list.searchPlaceholder')"
          class="w-full rounded-md border-gray-300 pl-10 text-sm focus:ring-primary-500 focus:border-primary-500"
          @input="onSearchInput"
        />
      </div>

      <select
        v-model="typeFilter"
        :aria-label="t('engagements.list.serviceFilter')"
        class="rounded-md border-gray-300 text-sm focus:ring-primary-500 focus:border-primary-500"
        @change="applyFilters"
      >
        <option value="">{{ t('engagements.list.allServices') }}</option>
        <option v-for="kind in services" :key="kind" :value="kind">{{ t(`engagements.types.${kind}`) }}</option>
      </select>

      <OwnerFilter v-model="ownerFilter" @update:model-value="applyFilters" />
    </div>

    <!-- Status pills with counts -->
    <div role="group" :aria-label="t('engagements.list.statusFilter')" class="mb-4 flex flex-wrap items-center gap-2" data-testid="status-pills">
      <button
        v-for="pill in statusPills"
        :key="pill.key"
        type="button"
        :aria-pressed="pill.active"
        class="px-3 py-1.5 text-sm font-medium rounded-full border focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
        :class="pill.active ? pill.activeClass : 'bg-white border-gray-200 text-gray-700 hover:bg-gray-50'"
        :data-testid="`pill-${pill.key}`"
        @click="pill.apply()"
      >
        {{ pill.label }} <span class="opacity-75">({{ pill.count }})</span>
      </button>

      <span class="mx-1 h-5 w-px bg-gray-200" aria-hidden="true"></span>

      <button
        type="button"
        :aria-pressed="expiringFilter"
        class="px-3 py-1.5 text-sm font-medium rounded-full border focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
        :class="expiringFilter ? 'bg-amber-100 border-amber-300 text-amber-900' : 'bg-white border-gray-200 text-gray-700 hover:bg-gray-50'"
        data-testid="chip-expiring"
        @click="toggleExpiring"
      >
        {{ t('engagements.list.kpi.expiring') }} <span class="opacity-75">({{ statistics.expiring_soon || 0 }})</span>
      </button>
      <button
        v-if="mode === 'property' && (statistics.properties_without_active_rental || 0) > 0"
        type="button"
        :aria-pressed="withoutRentalFilter"
        class="px-3 py-1.5 text-sm font-medium rounded-full border focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
        :class="withoutRentalFilter ? 'bg-primary-100 border-primary-300 text-primary-900' : 'bg-white border-gray-200 text-gray-700 hover:bg-gray-50'"
        data-testid="chip-without-rental"
        @click="toggleWithoutRental"
      >
        {{ t('engagements.list.withoutActiveRental') }} <span class="opacity-75">({{ statistics.properties_without_active_rental }})</span>
      </button>
    </div>

    <!-- Loading -->
    <div v-if="loading" class="text-center py-12" role="status">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600 mx-auto"></div>
      <p class="mt-4 text-gray-600">{{ t('common.loading') }}</p>
    </div>

    <!-- Error -->
    <div v-else-if="failed" class="text-center py-12 bg-white rounded-lg border">
      <ExclamationTriangleIcon class="h-12 w-12 text-red-400 mx-auto mb-4" aria-hidden="true" />
      <p class="text-gray-600 mb-4">{{ t('engagements.errors.fetchFailed') }}</p>
      <button type="button" class="btn-outline" @click="load()">{{ t('common.retry') }}</button>
    </div>

    <template v-else>
      <!-- Counts matching the current view -->
      <p v-if="countLine" class="mb-2 text-sm text-gray-600" data-testid="count-line">{{ countLine }}</p>

      <!-- By property -->
      <EngagementsByProperty v-if="mode === 'property' && propertyRows.length > 0" :rows="displayRows" @add="addEngagement" @action="handleAction" />

      <!-- All engagements -->
      <div v-else-if="mode === 'all' && engagements.length > 0" class="bg-white rounded-lg border overflow-hidden">
        <EngagementTable :engagements="engagements" @row-click="e => navigateToEngagement(e.id)" @action="handleAction" />
      </div>

      <!-- Empty -->
      <div v-else class="text-center py-12 bg-white rounded-lg border">
        <DocumentTextIcon class="h-16 w-16 text-gray-300 mx-auto mb-4" aria-hidden="true" />
        <h2 class="text-lg font-medium text-gray-900 mb-2">{{ t('engagements.empty.title') }}</h2>
        <p class="text-gray-500 mb-6">{{ hasFilters ? t('engagements.empty.filtered') : t('engagements.empty.description') }}</p>
        <router-link v-if="!hasFilters" :to="{ name: 'engagements-create' }" class="btn-primary inline-flex items-center gap-2">
          <PlusIcon class="h-5 w-5" aria-hidden="true" />
          {{ t('engagements.createEngagement') }}
        </router-link>
      </div>

      <!-- Shared pagination -->
      <ListPagination v-model:page="page" :total="total" :limit="PAGE_SIZE" />
    </template>

    <ReplaceConfirmDialog
      v-if="flow.confirming.value && activating"
      :decision="flow.decision.value"
      :busy="isUpdating"
      @confirm="runActivation"
      @cancel="cancelActivation"
    />
    <CloseEngagementDialog :engagement="closing" :busy="isUpdating" @confirm="runClose" @cancel="closing = null" />
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import {
  PlusIcon,
  MagnifyingGlassIcon,
  ExclamationTriangleIcon,
  DocumentTextIcon
} from '@heroicons/vue/24/outline'
import OwnerFilter from '../components/OwnerFilter.vue'
import ListPagination from '@/components/common/ListPagination.vue'
import EngagementTable from '../components/EngagementTable.vue'
import ReplaceConfirmDialog from '../components/ReplaceConfirmDialog.vue'
import CloseEngagementDialog from '../components/CloseEngagementDialog.vue'
import EngagementsByProperty from '../components/EngagementsByProperty.vue'
import { useEngagement } from '../composables/useEngagement'
import { useEngagementNavigation } from '../composables/useEngagementNavigation'
import { useEngagementStore } from '@/stores/engagementStore'
import { engagementApi } from '@/services/engagementApi'
import { STATUS_ORDER, STATUS_STYLES } from '../engagementStatusStyles'
import { filterRowEngagements, statusPillCounts } from '../engagementRows'
import { useActivationFlow } from '../composables/useActivationFlow'
import { todayInputValue } from '@/features/commissions/commissionDisplay'
import type { Engagement, EngagementStatus, EngagementType, PropertyEngagements } from '@/types/engagement'

type Mode = 'property' | 'all'

const PAGE_SIZE = 20
const modes: Mode[] = ['property', 'all']
const services: EngagementType[] = ['rental', 'sales', 'tax']

const { t } = useI18n()
const router = useRouter()
const store = useEngagementStore()
const { navigateToEngagement, navigateToEngagementEdit } = useEngagementNavigation()
const { engagements, pagination, statistics, isUpdating, activateEngagement, pauseEngagement, closeEngagement, unscheduleEngagement } = useEngagement()

const mode = ref<Mode>('property')
const search = ref('')
const typeFilter = ref<EngagementType | ''>('')
const statusFilter = ref<EngagementStatus | ''>('')
const ownerFilter = ref('')
const expiringFilter = ref(false)
const withoutRentalFilter = ref(false)
const page = ref(1)

const loading = ref(false)
const failed = ref(false)
const propertyRows = ref<PropertyEngagements[]>([])
const propertyTotal = ref(0)
const propertyMatching = ref(0)
const today = todayInputValue()

const total = computed(() => (mode.value === 'property' ? propertyTotal.value : pagination.value.totalItems))
const hasFilters = computed(
  () => !!(search.value || typeFilter.value || statusFilter.value || ownerFilter.value || expiringFilter.value || withoutRentalFilter.value)
)

// The API narrows the properties, not each property's engagement list: narrow the engagements shown too.
const displayRows = computed(() =>
  propertyRows.value.map(row => ({
    ...row,
    engagements: filterRowEngagements(
      row.engagements,
      { type: typeFilter.value, status: statusFilter.value, expiring: expiringFilter.value },
      today
    )
  }))
)

const countLine = computed(() => {
  if (mode.value === 'property') {
    if (propertyTotal.value === 0) return ''
    return `${t('engagements.list.propertiesCount', { count: propertyTotal.value }, propertyTotal.value)} · ${t('engagements.list.matchingCount', { count: propertyMatching.value }, propertyMatching.value)}`
  }
  const n = pagination.value.totalItems
  return n > 0 ? t('engagements.list.engagementsCount', { count: n }, n) : ''
})

// Ignore responses that arrive after a newer request was made.
let requestSeq = 0

// quiet: refresh in place after an action, without the spinner, so the list
// (and the property rows the user expanded) stays mounted.
async function load({ quiet = false }: { quiet?: boolean } = {}) {
  const seq = ++requestSeq
  if (!quiet) {
    loading.value = true
    failed.value = false
  }
  try {
    if (mode.value === 'property') {
      const res = await engagementApi.getPropertiesWithEngagements({
        q: search.value.trim() || undefined,
        type: typeFilter.value || undefined,
        status: statusFilter.value || undefined,
        owner_id: ownerFilter.value || undefined,
        expiring: expiringFilter.value || undefined,
        without_active_rental: withoutRentalFilter.value || undefined,
        page: page.value,
        page_size: PAGE_SIZE
      })
      if (seq !== requestSeq) return
      propertyRows.value = res.items
      propertyTotal.value = res.total
      propertyMatching.value = res.matching_engagements
    } else {
      store.pagination.page = page.value
      store.pagination.pageSize = PAGE_SIZE
      await store.fetchEngagements({
        search: search.value.trim() || undefined,
        engagement_type: typeFilter.value || undefined,
        status: statusFilter.value || undefined,
        owner_id: ownerFilter.value || undefined,
        expiring: expiringFilter.value || undefined,
        preset: 'all'
      })
      if (seq !== requestSeq) return
    }
  } catch {
    // A failed quiet refresh keeps the rows already shown.
    if (seq === requestSeq && !quiet) failed.value = true
  } finally {
    if (seq === requestSeq) loading.value = false
  }
}

function setMode(m: Mode) {
  if (mode.value === m) return
  mode.value = m
  if (m === 'all') withoutRentalFilter.value = false
  applyFilters()
}

function applyFilters() {
  if (page.value !== 1) {
    page.value = 1 // the page watcher reloads
    return
  }
  load()
}

let searchTimer: ReturnType<typeof setTimeout> | undefined
function onSearchInput() {
  clearTimeout(searchTimer)
  searchTimer = setTimeout(applyFilters, 300)
}

// The shared pager drives `page`; any filter change resets it to 1 first.
watch(page, () => load())

async function loadStatistics() {
  try {
    await store.fetchStatistics()
  } catch {
    /* the cards simply keep their last figures */
  }
}

interface KpiCard {
  key: string
  label: string
  value: number
  sub?: string
  color: string
  tint: string
  active: boolean
  apply?: () => void
}

function toggleExpiring() {
  expiringFilter.value = !expiringFilter.value
  applyFilters()
}

function toggleWithoutRental() {
  withoutRentalFilter.value = !withoutRentalFilter.value
  applyFilters()
}

function setFilter(kind: 'status' | 'type', value: string) {
  if (kind === 'status') {
    statusFilter.value = !value || statusFilter.value === value ? '' : (value as EngagementStatus)
  } else {
    typeFilter.value = typeFilter.value === value ? '' : (value as EngagementType)
  }
  applyFilters()
}

const kpiCards = computed<KpiCard[]>(() => {
  const st = statistics.value
  const byStatus = (k: string) => st.by_status?.[k] || 0
  const activeByService = services
    .map(k => ({ k, n: st.by_type_and_status?.[k]?.active || 0 }))
    .filter(x => x.n > 0)
    .map(x => `${x.n} ${t(`engagements.types.${x.k}`).toLowerCase()}`)
    .join(' · ')
  const scheduled = byStatus('scheduled')
  const expiring = st.expiring_soon || 0
  return [
    {
      key: 'active',
      label: t('engagements.list.kpi.active'),
      value: byStatus('active'),
      sub: activeByService,
      color: 'text-green-700',
      tint: 'bg-white border-gray-200',
      active: statusFilter.value === 'active',
      apply: () => setFilter('status', 'active')
    },
    {
      key: 'scheduled',
      label: t('engagements.list.kpi.scheduled'),
      value: scheduled,
      color: scheduled > 0 ? 'text-blue-700' : 'text-gray-400',
      tint: 'bg-white border-gray-200',
      active: statusFilter.value === 'scheduled',
      apply: () => setFilter('status', 'scheduled')
    },
    {
      key: 'expiring',
      label: t('engagements.list.kpi.expiring'),
      value: expiring,
      color: expiring > 0 ? 'text-amber-700' : 'text-gray-400',
      tint: expiring > 0 ? 'bg-amber-50 border-amber-200' : 'bg-white border-gray-200',
      active: expiringFilter.value,
      // The shortcut is only offered when there is something to look at.
      apply: expiring > 0 || expiringFilter.value ? toggleExpiring : undefined
    },
    {
      key: 'draft',
      label: t('engagements.list.kpi.draft'),
      value: byStatus('draft'),
      color: byStatus('draft') > 0 ? 'text-gray-800' : 'text-gray-400',
      tint: 'bg-white border-gray-200',
      active: statusFilter.value === 'draft',
      apply: () => setFilter('status', 'draft')
    }
  ]
})

const statusPills = computed(() => {
  // Pills count engagements: for the selected service when there is one, else everything.
  const counts = statusPillCounts(statistics.value, typeFilter.value)
  const pills = [
    {
      key: 'all',
      label: t('engagements.filters.all'),
      count: counts.all,
      active: !statusFilter.value,
      activeClass: 'bg-primary-600 border-primary-600 text-white',
      apply: () => setFilter('status', '')
    }
  ]
  for (const s of STATUS_ORDER) {
    pills.push({
      key: s,
      label: t(`engagements.status.${s}`),
      count: counts.byStatus[s],
      active: statusFilter.value === s,
      activeClass: `${STATUS_STYLES[s].badge} border-transparent ring-2 ring-offset-0 ring-current`,
      apply: () => setFilter('status', s)
    })
  }
  return pills
})

function addEngagement(propertyId: string) {
  router.push({ name: 'engagements-create', query: { property_id: propertyId } })
}

// ---- activation in place: schedule, replace after a confirm, or activate directly ----
const activating = ref<Engagement | null>(null)
const activationSiblings = ref<Engagement[]>([])
const flow = useActivationFlow({
  id: computed(() => activating.value?.id),
  engagementType: computed(() => activating.value?.engagement_type),
  startDate: computed(() => activating.value?.start_date || ''),
  siblings: activationSiblings
})

async function siblingsOf(e: Engagement): Promise<Engagement[]> {
  const row = propertyRows.value.find(r => r.property_id === e.property_id)
  if (row) return row.engagements
  try {
    return (await engagementApi.getEngagements({ property_id: e.property_id, limit: 100, page: 1 })).engagements
  } catch {
    return []
  }
}

async function activateInPlace(e: Engagement) {
  activating.value = e
  flow.reset()
  activationSiblings.value = await siblingsOf(e)
  if (!flow.proceed()) return // another one is active and the start is today or past: the dialog asks first
  await runActivation()
}

async function runActivation() {
  const e = activating.value
  if (!e) return
  try {
    await activateEngagement(e.id, { replaceActive: flow.replaceActive.value, silentErrors: true })
  } catch (err) {
    flow.handleError(err)
  } finally {
    activating.value = null
    flow.reset()
  }
}

function cancelActivation() {
  activating.value = null
  flow.reset()
}

// Every mutation (here, detail or form) bumps the store's version: refresh statistics and the page.
watch(
  () => store.mutationVersion,
  () => {
    load({ quiet: true })
    loadStatistics()
  }
)

// ---- close: a dialog asks for the end date (default today) ----
const closing = ref<Engagement | null>(null)

async function runClose(endDate: string | undefined) {
  const e = closing.value
  if (!e) return
  try {
    await closeEngagement(e.id, endDate)
    closing.value = null
  } catch {
    /* a translated toast was already shown; the dialog stays open to pick another date */
  }
}

async function handleAction(action: string, engagement: Engagement) {
  switch (action) {
    case 'view':
      navigateToEngagement(engagement.id)
      return
    case 'edit':
      navigateToEngagementEdit(engagement.id)
      return
    case 'activate':
      await activateInPlace(engagement)
      return
    case 'close':
      closing.value = engagement
      return
    case 'viewProperty':
      router.push({ name: 'properties-detail', params: { id: engagement.property_id } })
      return
    case 'viewOwner':
      router.push({ name: 'owners-detail', params: { id: engagement.owner_id } })
      return
  }
  try {
    if (action === 'unschedule') await unscheduleEngagement(engagement.id)
    else if (action === 'pause') await pauseEngagement(engagement.id)
  } catch {
    /* a translated toast was already shown */
  }
}

onMounted(() => {
  store.reset()
  load()
  loadStatistics()
})

onBeforeUnmount(() => clearTimeout(searchTimer))
</script>
