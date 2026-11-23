<script setup lang="ts">
/**
 * PropertyPickerSheet — selection modal that fits MAAGI's visual language.
 *
 * vs. PoC's dense-row design we ship:
 *  • Card grid (1 col mobile, 2 col md+) for scannability
 *  • Design-system `FilterChipGroup` for Type / Status instead of native selects
 *  • Numbered selection badges (1, 2, 3) on selected cards in multi mode
 *  • Single canonical card chassis (`bg-card border rounded-xl shadow-sm`)
 *  • Selected pane removed — cards are visually distinct enough; confirm CTA
 *    bakes the count in ("Confirm 3 properties")
 *
 * Used by:
 *  • Schedule Visit  → multi
 *  • Submit Application → single ("Property to Apply For")
 *  • Promote to Renter → single
 *  • Recovery / Assign Property on create_lease
 */
import { ref, computed, watch } from 'vue'
import { useTranslation } from 'i18next-vue'
import { X, Search, Check, ChevronDown, SlidersHorizontal } from 'lucide-vue-next'
import { propertyApi } from '@/services/propertyApi'
import type { Property } from '@/types/property'
import FilterChipGroup, { type ChipOption } from '@/components/ui/FilterChipGroup.vue'

interface Props {
  isOpen: boolean
  mode?: 'single' | 'multi'
  modelValue?: string[]
  /** Cap on selections in multi mode. Default 3 (PoC parity). */
  maxSelections?: number
  title?: string
  subtitle?: string
  confirmLabel?: string
  engagementType?: 'rental' | 'sale'
}

const props = withDefaults(defineProps<Props>(), {
  mode: 'single',
  modelValue: () => [],
  maxSelections: 3,
  title: undefined,
  subtitle: undefined,
  confirmLabel: undefined,
  engagementType: 'rental',
})

const emit = defineEmits<{
  'update:modelValue': [ids: string[]]
  close: []
  confirm: [props: Property[]]
}>()

const { t } = useTranslation()

// ─── State ───────────────────────────────────────────────────────────────────
const properties = ref<Property[]>([])
const isLoading = ref(false)
const search = ref('')
// Chip filters use sentinel 'all' for the cleared state (FilterChipGroup default)
const typeFilter = ref<string>('all')
const statusFilter = ref<string>('all')
const cityFilter = ref('')
const localSelected = ref<string[]>([])
// Filters collapsed by default — agents browse real-estate volumes, so the
// list should dominate. Opens automatically when the operator already has a
// filter applied.
const isFiltersOpen = ref(false)

// ─── Derived ─────────────────────────────────────────────────────────────────
const isMulti = computed(() => props.mode === 'multi')

const typeChips = computed<ChipOption[]>(() => {
  const seen = new Set<string>()
  for (const p of properties.value) if (p.property_type) seen.add(p.property_type)
  const all: ChipOption = { value: 'all', label: t('properties.picker.allTypes', 'All') }
  return [
    all,
    ...Array.from(seen).sort().map((v) => ({
      value: v,
      label: t(`features.properties.${v}`, { defaultValue: v }) as string,
      dot: 'neutral' as const,
    })),
  ]
})

const statusChips = computed<ChipOption[]>(() => {
  const seen = new Set<string>()
  for (const p of properties.value) if (p.property_status) seen.add(p.property_status)
  const all: ChipOption = { value: 'all', label: t('properties.picker.allStatuses', 'All') }
  const dotByStatus: Record<string, ChipOption['dot']> = {
    available: 'blue',
    partially_rented: 'slate',
    rented: 'slate',
    inactive: 'red',
  }
  return [
    all,
    ...Array.from(seen).sort().map((v) => ({
      value: v,
      label: t(`features.properties.status.${v}`, { defaultValue: v }) as string,
      dot: dotByStatus[v] ?? 'neutral',
    })),
  ]
})

const filteredProperties = computed(() => {
  const q = search.value.trim().toLowerCase()
  const city = cityFilter.value.trim().toLowerCase()
  return properties.value.filter((p) => {
    if (typeFilter.value !== 'all' && p.property_type !== typeFilter.value) return false
    if (statusFilter.value !== 'all' && p.property_status !== statusFilter.value) return false
    if (city) {
      const addrCity = (p.address?.city || p.city || '').toLowerCase()
      if (!addrCity.includes(city)) return false
    }
    if (q) {
      const title = (p.title || '').toLowerCase()
      const code = (p.property_code || '').toLowerCase()
      const street = (p.address?.street || '').toLowerCase()
      if (!title.includes(q) && !code.includes(q) && !street.includes(q)) return false
    }
    return true
  })
})

const selectedObjects = computed(() =>
  localSelected.value
    .map((id) => properties.value.find((p) => p.id === id))
    .filter((p): p is Property => Boolean(p)),
)

const atCap = computed(
  () => isMulti.value && localSelected.value.length >= props.maxSelections,
)

const canConfirm = computed(() => localSelected.value.length > 0)

const resolvedTitle = computed(
  () => props.title || t('properties.picker.title', 'Select Properties'),
)
const resolvedSubtitle = computed(() => {
  if (props.subtitle) return props.subtitle
  if (!isMulti.value) {
    return t('properties.picker.subtitleSingle', 'Pick one property to continue.')
  }
  return t('properties.picker.subtitleMulti', {
    max: props.maxSelections,
    defaultValue: 'Up to {{max}} properties can be selected.',
  }) as string
})
const resolvedConfirmLabel = computed(() => {
  if (props.confirmLabel) return props.confirmLabel
  const n = localSelected.value.length
  if (n === 0) return t('properties.picker.confirm', 'Confirm Selection')
  if (n === 1) {
    return t('properties.picker.confirmOne', 'Confirm 1 property')
  }
  return t('properties.picker.confirmMany', {
    count: n,
    defaultValue: 'Confirm {{count}} properties',
  }) as string
})

const resultCountLabel = computed(() =>
  t('properties.picker.resultCount', {
    count: filteredProperties.value.length,
    total: properties.value.length,
    defaultValue: '{{count}} of {{total}}',
  }) as string,
)

const capHintLabel = computed(() =>
  isMulti.value
    ? (t('properties.picker.capHint', {
        max: props.maxSelections,
        defaultValue: 'Up to {{max}} properties can be selected',
      }) as string)
    : '',
)

const capReachedLabel = computed(() =>
  t('properties.picker.capReached', {
    max: props.maxSelections,
    defaultValue: 'Maximum {{max}} reached.',
  }) as string,
)

// ─── Fetch + open/close ──────────────────────────────────────────────────────
async function load() {
  isLoading.value = true
  try {
    properties.value = await propertyApi.getLeasableProperties({
      has_active_engagement: props.engagementType,
      has_available_unit: true,
      page_size: 200,
    })
  } catch (e) {
    console.error('Failed to load properties for picker:', e)
    properties.value = []
  } finally {
    isLoading.value = false
  }
}

watch(
  () => props.isOpen,
  (open) => {
    if (open) {
      localSelected.value = [...props.modelValue]
      search.value = ''
      typeFilter.value = 'all'
      statusFilter.value = 'all'
      cityFilter.value = ''
      isFiltersOpen.value = false
      if (properties.value.length === 0) void load()
    }
  },
  { immediate: true },
)

const activeFilterCount = computed(() => {
  let n = 0
  if (typeFilter.value !== 'all') n++
  if (statusFilter.value !== 'all') n++
  if (cityFilter.value.trim()) n++
  return n
})

function togglePick(p: Property) {
  if (!isMulti.value) {
    localSelected.value = [p.id]
    return
  }
  const i = localSelected.value.indexOf(p.id)
  if (i >= 0) {
    localSelected.value.splice(i, 1)
    return
  }
  if (localSelected.value.length >= props.maxSelections) return
  localSelected.value.push(p.id)
}

function handleConfirm() {
  if (!canConfirm.value) return
  emit('update:modelValue', [...localSelected.value])
  emit('confirm', selectedObjects.value)
  emit('close')
}

function handleClose() {
  emit('close')
}

function clearFilters() {
  search.value = ''
  typeFilter.value = 'all'
  statusFilter.value = 'all'
  cityFilter.value = ''
}

// ─── Card display helpers ────────────────────────────────────────────────────
function isSelected(id: string): boolean {
  return localSelected.value.includes(id)
}
function selectionIndex(id: string): number {
  return localSelected.value.indexOf(id) + 1
}
function propertyLocality(p: Property): string {
  const addr = p.address as { street?: string; city?: string; region?: string } | undefined
  const street = addr?.street?.trim()
  const city = addr?.city?.trim() || (p as Property & { city?: string }).city?.trim()
  const region = addr?.region?.trim() || (p as Property & { region?: string }).region?.trim()
  return [street, city, region].filter(Boolean).join(', ')
}
function propertyTypeLabel(type?: string): string {
  if (!type) return ''
  return t(`features.properties.${type}`, { defaultValue: type })
}
function propertyStatusLabel(status?: string): string {
  if (!status) return ''
  return t(`features.properties.status.${status}`, { defaultValue: status })
}
function statusDotClass(status?: string): string {
  switch (status) {
    case 'available': return 'bg-emerald-500'
    case 'partially_rented': return 'bg-amber-500'
    case 'rented': return 'bg-sky-500'
    default: return 'bg-muted-foreground/50'
  }
}
function unitSummary(p: Property): string {
  const total = p.total_units
  if (typeof total === 'number' && total > 1) {
    return t('properties.picker.unitsAvailable', {
      count: total,
      defaultValue: '{{count}} units',
    }) as string
  }
  return t('properties.picker.singleUnit', 'Single unit')
}
</script>

<template>
  <Transition
    enter-active-class="transition ease-out duration-150"
    enter-from-class="opacity-0"
    enter-to-class="opacity-100"
    leave-active-class="transition ease-in duration-100"
    leave-from-class="opacity-100"
    leave-to-class="opacity-0"
  >
    <div
      v-if="isOpen"
      class="fixed inset-0 z-[80] flex items-end sm:items-center justify-center bg-black/50 backdrop-blur-sm p-2 sm:p-4"
      @click.self="handleClose"
    >
      <div
        class="relative w-full max-w-5xl max-h-[92vh] bg-card rounded-t-2xl sm:rounded-2xl shadow-xl border border-border overflow-hidden flex flex-col"
      >
        <!-- Header -->
        <div class="flex items-start justify-between gap-3 px-6 py-4 border-b border-border">
          <div class="min-w-0">
            <h2 class="text-base font-semibold text-foreground leading-snug">{{ resolvedTitle }}</h2>
            <p class="text-sm text-muted-foreground mt-0.5">{{ resolvedSubtitle }}</p>
          </div>
          <button
            type="button"
            class="p-2 -m-1 rounded-md hover:bg-muted transition-colors shrink-0"
            @click="handleClose"
          >
            <X class="w-5 h-5 text-muted-foreground" />
          </button>
        </div>

        <!-- Search + filters (filters collapsed by default) -->
        <div class="px-6 pt-3 pb-3 border-b border-border space-y-2">
          <div class="flex items-center gap-2">
            <div class="relative flex-1">
              <Search class="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-muted-foreground" />
              <input
                v-model="search"
                type="search"
                :placeholder="t('properties.picker.searchPlaceholder', 'Search title, code, street…')"
                class="w-full h-9 pl-9 pr-3 rounded-lg border border-input bg-background text-sm focus:outline-none focus:ring-2 focus:ring-ring focus:border-input"
              />
            </div>
            <button
              type="button"
              :aria-expanded="isFiltersOpen"
              class="inline-flex items-center gap-1.5 h-9 px-2.5 rounded-lg border border-input bg-background text-xs font-medium text-foreground hover:bg-muted transition-colors"
              @click="isFiltersOpen = !isFiltersOpen"
            >
              <SlidersHorizontal class="w-3.5 h-3.5" />
              <span
                v-if="activeFilterCount > 0"
                class="inline-flex items-center justify-center min-w-4 h-4 px-1 rounded-full bg-primary/10 text-primary text-[10px] font-semibold"
              >
                {{ activeFilterCount }}
              </span>
              <ChevronDown
                class="w-3.5 h-3.5 transition-transform"
                :class="isFiltersOpen ? 'rotate-180' : ''"
              />
            </button>
            <span class="text-[11px] text-muted-foreground tabular-nums">
              {{ resultCountLabel }}
            </span>
          </div>

          <Transition
            enter-active-class="transition ease-out duration-150"
            enter-from-class="opacity-0 -translate-y-1"
            enter-to-class="opacity-100 translate-y-0"
            leave-active-class="transition ease-in duration-100"
            leave-from-class="opacity-100 translate-y-0"
            leave-to-class="opacity-0 -translate-y-1"
          >
            <div v-if="isFiltersOpen" class="space-y-2 pt-1">
              <FilterChipGroup
                v-if="typeChips.length > 2"
                :model-value="typeFilter"
                :options="typeChips"
                :label="t('properties.picker.typeLabel', 'Type')"
                size="sm"
                @update:model-value="(v) => (typeFilter = v)"
              />
              <FilterChipGroup
                v-if="statusChips.length > 2"
                :model-value="statusFilter"
                :options="statusChips"
                :label="t('properties.picker.statusLabel', 'Status')"
                size="sm"
                @update:model-value="(v) => (statusFilter = v)"
              />
              <input
                v-model="cityFilter"
                type="text"
                :placeholder="t('properties.picker.cityPlaceholder', 'City')"
                class="h-9 px-3 rounded-lg border border-input bg-background text-sm focus:outline-none focus:ring-2 focus:ring-ring focus:border-input w-40"
              />
            </div>
          </Transition>
        </div>

        <!-- Grid body -->
        <div class="flex-1 overflow-y-auto px-6 py-4 bg-muted/20">
          <div v-if="isLoading" class="grid grid-cols-2 lg:grid-cols-3 gap-2.5">
            <div v-for="i in 6" :key="i" class="h-20 rounded-lg bg-card border border-border animate-pulse" />
          </div>

          <!-- Empty -->
          <div
            v-else-if="filteredProperties.length === 0"
            class="flex flex-col items-center justify-center py-16 text-center gap-2"
          >
            <p class="text-sm font-medium text-foreground">
              {{ t('properties.picker.empty', 'No properties match your filters.') }}
            </p>
            <p class="text-xs text-muted-foreground max-w-md">
              {{ t('properties.picker.emptyHint', 'Try clearing search/filters, or check that the property has an active rental engagement and at least one available unit.') }}
            </p>
            <button
              type="button"
              class="mt-2 text-xs font-semibold text-primary hover:underline"
              @click="clearFilters"
            >
              {{ t('properties.picker.clearFilters', 'Clear filters') }}
            </button>
          </div>

          <!-- Card grid — dense; lets the agent browse real-estate volumes -->
          <ul v-else class="grid grid-cols-2 lg:grid-cols-3 gap-2.5">
            <li v-for="p in filteredProperties" :key="p.id">
              <button
                type="button"
                :disabled="!isSelected(p.id) && atCap"
                :class="[
                  'relative w-full text-left rounded-lg border bg-card px-3 py-2.5 transition-all duration-150 ease-out',
                  'focus:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background',
                  'active:scale-[0.98]',
                  isSelected(p.id)
                    ? 'border-primary ring-1 ring-primary/30 shadow-sm'
                    : 'border-border hover:border-primary/30 hover:bg-muted/40 hover:shadow-sm',
                  !isSelected(p.id) && atCap ? 'opacity-50 cursor-not-allowed hover:border-border hover:bg-card hover:shadow-none' : '',
                ]"
                @click="togglePick(p)"
              >
                <!-- Selected indicator (top-right) — pops in on selection -->
                <Transition
                  enter-active-class="transition ease-out duration-200"
                  enter-from-class="opacity-0 scale-50"
                  enter-to-class="opacity-100 scale-100"
                  leave-active-class="transition ease-in duration-100"
                  leave-from-class="opacity-100 scale-100"
                  leave-to-class="opacity-0 scale-75"
                >
                  <span
                    v-if="isSelected(p.id)"
                    class="absolute top-2 right-2 inline-flex items-center justify-center w-5 h-5 rounded-full bg-primary text-white text-[10px] font-bold shadow"
                  >
                    <template v-if="isMulti">{{ selectionIndex(p.id) }}</template>
                    <Check v-else class="w-3 h-3" />
                  </span>
                </Transition>

                <!-- Title + code -->
                <div class="flex items-center gap-1.5 min-w-0 pr-6">
                  <h3 class="text-sm font-medium text-foreground truncate">{{ p.title || p.property_code }}</h3>
                </div>
                <div class="flex items-center gap-1.5 mt-0.5 text-[10px] text-muted-foreground">
                  <span
                    v-if="p.property_status"
                    class="inline-flex items-center gap-1"
                  >
                    <span :class="['w-1.5 h-1.5 rounded-full', statusDotClass(p.property_status)]" />
                    {{ propertyStatusLabel(p.property_status) }}
                  </span>
                  <span v-if="p.property_status && p.property_code" class="opacity-40">·</span>
                  <span v-if="p.property_code" class="font-mono uppercase truncate">{{ p.property_code }}</span>
                </div>

                <!-- Locality -->
                <p
                  v-if="propertyLocality(p)"
                  class="mt-1.5 text-[11px] text-muted-foreground truncate"
                >
                  {{ propertyLocality(p) }}
                </p>

                <div class="mt-0.5 text-[10px] text-muted-foreground">
                  <span v-if="p.property_type" class="capitalize">{{ propertyTypeLabel(p.property_type) }}</span>
                  <span v-if="p.property_type" class="opacity-40 mx-1">·</span>
                  <span>{{ unitSummary(p) }}</span>
                </div>
              </button>
            </li>
          </ul>
        </div>

        <!-- Footer: cap banner (when at cap) + actions -->
        <div
          v-if="atCap"
          class="px-6 py-2 border-t border-amber-200 dark:border-amber-800/60 bg-amber-50 dark:bg-amber-900/20 text-xs font-medium text-amber-800 dark:text-amber-300 flex items-center gap-2"
        >
          <span class="w-1.5 h-1.5 rounded-full bg-amber-500 shrink-0" />
          {{ capReachedLabel }}
        </div>
        <div class="flex items-center justify-between gap-3 px-6 py-3 border-t border-border bg-card">
          <p v-if="!atCap" class="text-xs text-muted-foreground">
            {{ capHintLabel }}
          </p>
          <div class="flex items-center gap-2 ml-auto">
            <button
              type="button"
              class="px-4 py-2 rounded-lg border border-border bg-card hover:bg-muted text-sm font-medium transition-colors"
              @click="handleClose"
            >
              {{ t('common.buttons.cancel', 'Cancel') }}
            </button>
            <button
              type="button"
              :disabled="!canConfirm"
              class="inline-flex items-center gap-1.5 px-4 py-2 rounded-lg bg-primary text-white hover:bg-primary/90 text-sm font-semibold transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
              @click="handleConfirm"
            >
              <Check class="w-4 h-4" />
              {{ resolvedConfirmLabel }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </Transition>
</template>
