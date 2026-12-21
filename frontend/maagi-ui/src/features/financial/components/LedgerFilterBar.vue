<template>
  <div class="bg-white border border-gray-200 rounded-lg mb-4">
    <!-- Header: toggle + applied-count badge + clear-all -->
    <div
      class="flex items-center justify-between px-4 py-3 cursor-pointer select-none"
      @click="panelOpen = !panelOpen"
    >
      <div class="flex items-center gap-2">
        <FunnelIcon class="h-4 w-4 text-gray-500" />
        <span class="text-sm font-medium text-gray-700">{{ $t('accounts.filters.title') }}</span>
        <span
          v-if="appliedCount > 0"
          class="inline-flex items-center rounded-full bg-indigo-100 px-2 py-0.5 text-xs font-semibold text-indigo-700"
          data-testid="filter-count-badge"
        >
          {{ appliedCount }}
        </span>
      </div>
      <div class="flex items-center gap-3">
        <button
          v-if="appliedCount > 0"
          type="button"
          class="text-xs font-medium text-red-500 hover:text-red-700"
          data-testid="clear-all-btn"
          @click.stop="clearAll"
        >
          {{ $t('accounts.filters.clearAll') }}
        </button>
        <ChevronDownIcon
          class="h-4 w-4 text-gray-400 transition-transform duration-150"
          :class="{ 'rotate-180': panelOpen }"
        />
      </div>
    </div>

    <!-- Collapsible body -->
    <div v-show="panelOpen" class="px-4 pb-4 border-t border-gray-100">

      <!-- Quick presets -->
      <div class="flex flex-wrap gap-2 pt-3 pb-3 border-b border-gray-100">
        <button
          v-for="preset in presets"
          :key="preset.label"
          type="button"
          class="rounded-full border border-gray-300 px-3 py-0.5 text-xs text-gray-600 hover:bg-gray-50 hover:border-gray-400"
          @click="applyPreset(preset)"
        >
          {{ $t(preset.label) }}
        </button>
      </div>

      <div class="mt-3 grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">

        <!-- Date from -->
        <div>
          <label class="block text-xs font-medium text-gray-600 mb-1">
            {{ $t('accounts.filters.dateFrom') }}
          </label>
          <input
            v-model="local.dateFrom"
            type="date"
            class="block w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-indigo-500 focus:ring-indigo-500"
            @change="emitChange"
          />
        </div>

        <!-- Date to -->
        <div>
          <label class="block text-xs font-medium text-gray-600 mb-1">
            {{ $t('accounts.filters.dateTo') }}
          </label>
          <input
            v-model="local.dateTo"
            type="date"
            class="block w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-indigo-500 focus:ring-indigo-500"
            @change="emitChange"
          />
        </div>

        <!-- Property code -->
        <div>
          <label class="block text-xs font-medium text-gray-600 mb-1">
            {{ $t('accounts.filters.propertyCode') }}
          </label>
          <input
            v-model="local.propertyCode"
            type="text"
            maxlength="50"
            :placeholder="$t('accounts.filters.propertyCodePlaceholder')"
            class="block w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-indigo-500 focus:ring-indigo-500"
            @input="emitChangeDebounced"
          />
        </div>

        <!-- Renter code (hidden on agency tab) -->
        <div v-if="activeTab !== 'agency'">
          <label class="block text-xs font-medium text-gray-600 mb-1">
            {{ $t('accounts.filters.renterCode') }}
          </label>
          <input
            v-model="local.renterCode"
            type="text"
            maxlength="50"
            :placeholder="$t('accounts.filters.renterCodePlaceholder')"
            class="block w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-indigo-500 focus:ring-indigo-500"
            @input="emitChangeDebounced"
          />
        </div>

        <!-- Status (hidden on agency tab) -->
        <div v-if="activeTab !== 'agency'">
          <label class="block text-xs font-medium text-gray-600 mb-1">
            {{ $t('accounts.filters.status') }}
          </label>
          <select
            v-model="local.status"
            class="block w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-indigo-500 focus:ring-indigo-500"
            @change="emitChange"
          >
            <option value="">{{ $t('accounts.filter.all') }}</option>
            <template v-if="activeTab === 'renter'">
              <option v-for="s in RENTER_STATUSES" :key="s" :value="s">
                {{ $t(`accounts.status.renter.${s}`, $t(`accounts.status.${s}`, s)) }}
              </option>
            </template>
            <template v-else>
              <option v-for="s in OWNER_STATUSES" :key="s" :value="s">
                {{ $t(`accounts.status.owner.${s}`, $t(`accounts.status.${s}`, s)) }}
              </option>
            </template>
          </select>
        </div>

        <!-- Category (movement category — renamed from entry_type in P10) -->
        <div>
          <label class="block text-xs font-medium text-gray-600 mb-1">
            {{ $t('accounts.filters.category') }}
          </label>
          <select
            v-model="local.category"
            class="block w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-indigo-500 focus:ring-indigo-500"
            @change="emitChange"
          >
            <option value="">{{ $t('accounts.filter.all') }}</option>
            <option v-for="cat in CATEGORIES" :key="cat" :value="cat">
              {{ $t(`accounts.movementCategory.${cat}`, cat) }}
            </option>
          </select>
        </div>

        <!-- True entry type -->
        <div>
          <label class="block text-xs font-medium text-gray-600 mb-1">
            {{ $t('accounts.filters.entryType') }}
          </label>
          <select
            v-model="local.entryType"
            class="block w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-indigo-500 focus:ring-indigo-500"
            @change="emitChange"
          >
            <option value="">{{ $t('accounts.filter.all') }}</option>
            <option v-for="et in ENTRY_TYPES" :key="et" :value="et">
              {{ $t(`accounts.entryType.${et}`, et) }}
            </option>
          </select>
        </div>

        <!-- Source type (hidden on renter tab) -->
        <div v-if="activeTab !== 'renter'">
          <label class="block text-xs font-medium text-gray-600 mb-1">
            {{ $t('accounts.filters.sourceType') }}
          </label>
          <select
            v-model="local.sourceType"
            class="block w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-indigo-500 focus:ring-indigo-500"
            @change="emitChange"
          >
            <option value="">{{ $t('accounts.filter.all') }}</option>
            <option v-for="st in SOURCE_TYPES" :key="st" :value="st">
              {{ $t(`accounts.filters.sourceType_options.${st}`, st) }}
            </option>
          </select>
        </div>

        <!-- Free-text search -->
        <div>
          <label class="block text-xs font-medium text-gray-600 mb-1">
            {{ $t('accounts.filters.search') }}
          </label>
          <input
            v-model="local.q"
            type="text"
            maxlength="200"
            :placeholder="$t('accounts.filters.searchPlaceholder')"
            class="block w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-indigo-500 focus:ring-indigo-500"
            @input="emitChangeDebounced"
          />
        </div>

        <!-- Amount min -->
        <div>
          <label class="block text-xs font-medium text-gray-600 mb-1">
            {{ $t('accounts.filters.amountMin') }}
          </label>
          <input
            v-model.number="local.amountMin"
            type="number"
            min="0"
            step="1"
            :placeholder="$t('accounts.filters.amountMin')"
            class="block w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-indigo-500 focus:ring-indigo-500"
            @input="emitChangeDebounced"
          />
        </div>

        <!-- Amount max -->
        <div>
          <label class="block text-xs font-medium text-gray-600 mb-1">
            {{ $t('accounts.filters.amountMax') }}
          </label>
          <input
            v-model.number="local.amountMax"
            type="number"
            min="0"
            step="1"
            :placeholder="$t('accounts.filters.amountMax')"
            class="block w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-indigo-500 focus:ring-indigo-500"
            @input="emitChangeDebounced"
          />
        </div>

      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { FunnelIcon, ChevronDownIcon } from '@heroicons/vue/24/outline'
import type { LedgerFilters } from '@/types/account'

// ============================================================
// Props / emits
// ============================================================

const props = defineProps<{
  /** Which tab this filter bar is mounted on: 'renter' | 'owner' | 'agency' */
  activeTab: 'renter' | 'owner' | 'agency'
  /** Two-way binding for the filter state */
  modelValue: LedgerFilters
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', v: LedgerFilters): void
}>()

// ============================================================
// Router (for URL mirroring)
// ============================================================

const router = useRouter()
const route = useRoute()

// ============================================================
// Static option lists
// ============================================================

const RENTER_STATUSES = [
  'current',
  'in_arrears',
  'settling',
  'awaiting_payment',
  'awaiting_refund',
  'in_collections',
  'settled',
  'written_off',
] as const

const OWNER_STATUSES = [
  'active',
  'pending_payout',
  'payout_processing',
  'overpaid',
  'suspended',
  'closed',
] as const

const CATEGORIES = [
  'rent_collection',
  'owner_period_payout',
  'owner_advance_disbursement',
  'owner_advance_recoupment',
  'agency_commission_earned',
  'agency_fee',
  'vendor_payment',
  'sales_commission',
  'renter_refund',
  'manual_adjustment',
] as const

const ENTRY_TYPES = [
  'charge',
  'payment',
  'credit',
  'debit',
  'refund',
  'write_off',
] as const

const SOURCE_TYPES = [
  'import_job',
  'expense',
  'rent_payment',
  'manual',
  'system',
] as const

// ============================================================
// Date quick presets
// ============================================================

interface Preset {
  label: string
  build: () => { dateFrom: string; dateTo: string }
}

function toISO(d: Date): string {
  return d.toISOString().slice(0, 10)
}

const presets: Preset[] = [
  {
    label: 'accounts.filters.presetMTD',
    build() {
      const now = new Date()
      return {
        dateFrom: toISO(new Date(now.getFullYear(), now.getMonth(), 1)),
        dateTo: toISO(now),
      }
    },
  },
  {
    label: 'accounts.filters.presetLastMonth',
    build() {
      const now = new Date()
      const first = new Date(now.getFullYear(), now.getMonth() - 1, 1)
      const last = new Date(now.getFullYear(), now.getMonth(), 0)
      return { dateFrom: toISO(first), dateTo: toISO(last) }
    },
  },
  {
    label: 'accounts.filters.presetYTD',
    build() {
      const now = new Date()
      return {
        dateFrom: toISO(new Date(now.getFullYear(), 0, 1)),
        dateTo: toISO(now),
      }
    },
  },
  {
    label: 'accounts.filters.presetAllTime',
    build() {
      return { dateFrom: '', dateTo: '' }
    },
  },
]

// ============================================================
// Local reactive state — mirrors modelValue
// ============================================================

const local = reactive<{
  dateFrom: string
  dateTo: string
  propertyCode: string
  renterCode: string
  status: string
  category: string
  entryType: string
  sourceType: string
  q: string
  amountMin: number | null
  amountMax: number | null
}>({
  dateFrom: props.modelValue.dateFrom ?? '',
  dateTo: props.modelValue.dateTo ?? '',
  propertyCode: props.modelValue.propertyCode ?? '',
  renterCode: props.modelValue.renterCode ?? '',
  status: props.modelValue.status ?? '',
  category: props.modelValue.category ?? '',
  entryType: props.modelValue.entryType ?? '',
  sourceType: props.modelValue.sourceType ?? '',
  q: props.modelValue.q ?? '',
  amountMin: props.modelValue.amountMin ?? null,
  amountMax: props.modelValue.amountMax ?? null,
})

// Sync external modelValue changes into local state (e.g. deep-link or store reset)
watch(
  () => props.modelValue,
  (v) => {
    local.dateFrom = v.dateFrom ?? ''
    local.dateTo = v.dateTo ?? ''
    local.propertyCode = v.propertyCode ?? ''
    local.renterCode = v.renterCode ?? ''
    local.status = v.status ?? ''
    local.category = v.category ?? ''
    local.entryType = v.entryType ?? ''
    local.sourceType = v.sourceType ?? ''
    local.q = v.q ?? ''
    local.amountMin = v.amountMin ?? null
    local.amountMax = v.amountMax ?? null
  },
  { deep: true }
)

// ============================================================
// Panel open/close — auto-expand when filters are applied
// ============================================================

const panelOpen = ref(false)

// ============================================================
// Applied count
// ============================================================

const appliedCount = computed(() => {
  let n = 0
  if (local.dateFrom) n++
  if (local.dateTo) n++
  if (local.propertyCode.trim()) n++
  if (local.renterCode.trim() && props.activeTab !== 'agency') n++
  if (local.status && props.activeTab !== 'agency') n++
  if (local.category) n++
  if (local.entryType) n++
  if (local.sourceType && props.activeTab !== 'renter') n++
  if (local.q.trim()) n++
  if (local.amountMin !== null) n++
  if (local.amountMax !== null) n++
  return n
})

// Auto-expand when any filter is applied
watch(appliedCount, (n) => {
  if (n > 0) panelOpen.value = true
})

// ============================================================
// Emit + URL mirror
// ============================================================

function buildFilters(): LedgerFilters {
  const f: LedgerFilters = {}
  if (local.dateFrom) f.dateFrom = local.dateFrom
  if (local.dateTo) f.dateTo = local.dateTo
  if (local.propertyCode.trim()) f.propertyCode = local.propertyCode.trim()
  if (local.renterCode.trim() && props.activeTab !== 'agency') f.renterCode = local.renterCode.trim()
  if (local.status && props.activeTab !== 'agency') f.status = local.status
  if (local.category) f.category = local.category
  if (local.entryType) f.entryType = local.entryType
  if (local.sourceType && props.activeTab !== 'renter') f.sourceType = local.sourceType
  if (local.q.trim()) f.q = local.q.trim()
  if (local.amountMin !== null && local.amountMin >= 0) f.amountMin = local.amountMin
  if (local.amountMax !== null && local.amountMax >= 0) f.amountMax = local.amountMax
  return f
}

function pushToURL(filters: LedgerFilters) {
  const q: Record<string, string> = { ...route.query as Record<string, string> }
  // Remove old filter params then re-add active ones
  const FILTER_KEYS = [
    'date_from', 'date_to', 'property_code', 'renter_code', 'status',
    'category', 'entry_type', 'source_type', 'q', 'amount_min', 'amount_max',
  ]
  FILTER_KEYS.forEach((k) => delete q[k])

  if (filters.dateFrom) q.date_from = filters.dateFrom
  if (filters.dateTo) q.date_to = filters.dateTo
  if (filters.propertyCode) q.property_code = filters.propertyCode
  if (filters.renterCode) q.renter_code = filters.renterCode
  if (filters.status) q.status = filters.status
  if (filters.category) q.category = filters.category
  if (filters.entryType) q.entry_type = filters.entryType
  if (filters.sourceType) q.source_type = filters.sourceType
  if (filters.q) q.q = filters.q
  if (filters.amountMin !== undefined) q.amount_min = String(filters.amountMin)
  if (filters.amountMax !== undefined) q.amount_max = String(filters.amountMax)

  router.replace({ query: q })
}

function emitChange() {
  const filters = buildFilters()
  emit('update:modelValue', filters)
  pushToURL(filters)
}

let debounceTimer: ReturnType<typeof setTimeout> | null = null

function emitChangeDebounced() {
  if (debounceTimer !== null) clearTimeout(debounceTimer)
  debounceTimer = setTimeout(() => {
    emitChange()
  }, 300)
}

// ============================================================
// Preset application
// ============================================================

function applyPreset(preset: Preset) {
  const { dateFrom, dateTo } = preset.build()
  local.dateFrom = dateFrom
  local.dateTo = dateTo
  emitChange()
}

// ============================================================
// Clear all
// ============================================================

function clearAll() {
  local.dateFrom = ''
  local.dateTo = ''
  local.propertyCode = ''
  local.renterCode = ''
  local.status = ''
  local.category = ''
  local.entryType = ''
  local.sourceType = ''
  local.q = ''
  local.amountMin = null
  local.amountMax = null
  if (debounceTimer !== null) clearTimeout(debounceTimer)
  emitChange()
}
</script>
