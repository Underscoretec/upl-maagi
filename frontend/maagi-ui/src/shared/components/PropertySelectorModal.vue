<template>
  <Teleport to="body">
    <div
      v-if="isOpen"
      class="fixed inset-0 z-50 overflow-y-auto"
      role="dialog"
      aria-modal="true"
      :aria-label="t('properties.selector.title', 'Select Properties')"
    >
      <!-- Backdrop -->
      <div class="fixed inset-0 bg-black/50 transition-opacity" @click="handleClose" />

      <!-- Modal container -->
      <div class="relative min-h-full flex items-start justify-center p-4 pt-10 pb-20">
        <div class="relative w-full max-w-3xl bg-white rounded-xl shadow-xl flex flex-col max-h-[85vh]">

          <!-- Header -->
          <div class="flex items-center justify-between px-6 py-4 border-b border-gray-200 flex-shrink-0">
            <div>
              <h2 class="text-xl font-semibold text-gray-900">
                {{ t('properties.selector.title', 'Select Properties') }}
              </h2>
              <p v-if="maxSelections > 1" class="text-sm text-gray-500 mt-0.5">
                {{ t('properties.selector.maxReached', 'Maximum {max} properties can be selected', { max: maxSelections }) }}
              </p>
            </div>
            <button
              type="button"
              @click="handleClose"
              class="rounded-md p-2 text-gray-400 hover:text-gray-600 hover:bg-gray-100 transition-colors"
              :aria-label="t('common.close', 'Close')"
            >
              <XMarkIcon class="h-5 w-5" />
            </button>
          </div>

          <!-- Filters -->
          <div class="px-6 py-4 border-b border-gray-200 flex-shrink-0 space-y-3">
            <!-- Search -->
            <div class="relative">
              <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
                <MagnifyingGlassIcon class="h-4 w-4 text-gray-400" />
              </div>
              <input
                v-model="searchQuery"
                type="text"
                class="block w-full pl-9 pr-4 py-2 border border-gray-300 rounded-md text-sm placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500"
                :placeholder="t('properties.selector.search', 'Search properties...')"
              />
            </div>

            <!-- Filter row -->
            <div class="flex flex-wrap gap-2">
              <!-- Type filter -->
              <select
                v-model="filterType"
                class="text-sm border border-gray-300 rounded-md px-3 py-1.5 bg-white focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 text-gray-700"
              >
                <option value="">{{ t('properties.selector.allTypes', 'All Types') }}</option>
                <option v-for="pt in propertyTypeOptions" :key="pt.value" :value="pt.value">
                  {{ pt.label }}
                </option>
              </select>

              <!-- Status filter -->
              <select
                v-model="filterStatus"
                class="text-sm border border-gray-300 rounded-md px-3 py-1.5 bg-white focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 text-gray-700"
              >
                <option value="">{{ t('properties.selector.allStatuses', 'All Statuses') }}</option>
                <option value="available">{{ t('property.status.available', 'Available') }}</option>
                <option value="partially_rented">{{ t('property.status.partially_rented', 'Partially Rented') }}</option>
                <option value="rented">{{ t('property.status.rented', 'Rented') }}</option>
                <option value="maintenance">{{ t('property.status.maintenance', 'Maintenance') }}</option>
                <option value="draft">{{ t('property.status.draft', 'Draft') }}</option>
              </select>

              <!-- City filter -->
              <input
                v-model="filterCity"
                type="text"
                class="text-sm border border-gray-300 rounded-md px-3 py-1.5 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 text-gray-700"
                :placeholder="t('properties.selector.filterCity', 'City')"
              />
            </div>
          </div>

          <!-- Property list -->
          <div class="flex-1 overflow-y-auto min-h-0">
            <!-- Loading -->
            <div v-if="loading" class="flex flex-col items-center justify-center py-16">
              <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
              <p class="mt-3 text-sm text-gray-500">{{ t('common.loading', 'Loading...') }}</p>
            </div>

            <!-- No results -->
            <div v-else-if="filteredProperties.length === 0" class="flex flex-col items-center justify-center py-16 text-center px-6">
              <BuildingOfficeIcon class="h-12 w-12 text-gray-300 mb-3" />
              <p class="text-sm font-medium text-gray-700">{{ t('properties.selector.noResults', 'No properties found') }}</p>
              <p class="text-sm text-gray-400 mt-1">{{ t('properties.selector.noResultsHint', 'Try adjusting your search or filters') }}</p>
            </div>

            <!-- Property rows -->
            <ul v-else class="divide-y divide-gray-100" role="listbox" aria-multiselectable="true">
              <li
                v-for="property in filteredProperties"
                :key="property.id"
                :class="[
                  'transition-colors',
                  isSelected(property.id)
                    ? 'bg-primary-50 border-l-4 border-l-primary-500'
                    : 'border-l-4 border-l-transparent hover:bg-gray-50'
                ]"
              >
                <!-- Property header row -->
                <div
                  class="flex items-start gap-3 px-6 py-4 cursor-pointer"
                  @click="toggleProperty(property)"
                  role="option"
                  :aria-selected="isSelected(property.id)"
                >
                  <!-- Checkbox -->
                  <div class="flex-shrink-0 pt-0.5">
                    <input
                      type="checkbox"
                      :checked="isSelected(property.id)"
                      :disabled="!isSelected(property.id) && localSelected.length >= maxSelections"
                      class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded cursor-pointer"
                      @click.stop
                      @change="toggleProperty(property)"
                      :aria-label="`Select ${property.title}`"
                    />
                  </div>

                  <!-- Thumbnail -->
                  <div class="flex-shrink-0">
                    <img
                      v-if="property.images && property.images.length > 0"
                      :src="property.images[0].thumbnailUrl || property.images[0].url"
                      :alt="property.title"
                      class="h-12 w-12 rounded-lg object-cover"
                    />
                    <div v-else class="h-12 w-12 rounded-lg bg-gray-100 flex items-center justify-center">
                      <BuildingOfficeIcon class="h-6 w-6 text-gray-400" />
                    </div>
                  </div>

                  <!-- Property info -->
                  <div class="flex-1 min-w-0">
                    <div class="flex flex-wrap items-center gap-2">
                      <span class="text-sm font-semibold text-gray-900 truncate">{{ property.title }}</span>
                      <span
                        v-if="property.propertyCode"
                        class="inline-flex items-center px-1.5 py-0.5 rounded text-xs font-mono bg-gray-100 text-gray-600"
                      >
                        {{ property.propertyCode }}
                      </span>
                      <!-- Type badge -->
                      <span :class="['inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium', typeClasses(property.type)]">
                        {{ t(`properties.types.${property.type}`, property.type) }}
                      </span>
                      <!-- Status badge -->
                      <span :class="['inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium', statusClasses(property.status)]">
                        {{ t(`property.status.${property.status}`, property.status) }}
                      </span>
                    </div>

                    <!-- Location + details -->
                    <p class="text-xs text-gray-500 mt-0.5">
                      {{ [property.neighborhood, property.district, property.city].filter(Boolean).join(', ') || property.address }}
                    </p>

                    <div class="flex items-center gap-3 mt-1 flex-wrap">
                      <!-- Price -->
                      <span class="text-sm font-medium text-gray-700">
                        {{ formatPrice(property.price, property.currency) }}
                        <span class="font-normal text-gray-400">{{ t('properties.selector.perMonth', '/month') }}</span>
                      </span>

                      <!-- Unit count for multi-unit -->
                      <template v-if="property.isMultiUnit && property.totalUnits">
                        <span class="text-xs text-gray-500">
                          &middot;
                          {{ t('properties.selector.unitsAvailable', '{count} unit available | {count} units available', { count: property.totalUnits }) }}
                        </span>
                      </template>
                      <template v-else>
                        <span class="text-xs text-gray-500">&middot; {{ t('properties.selector.singleUnit', 'Single unit') }}</span>
                      </template>
                    </div>
                  </div>

                  <!-- Expand toggle for multi-unit -->
                  <button
                    v-if="property.isMultiUnit"
                    type="button"
                    class="flex-shrink-0 ml-2 p-1 text-gray-400 hover:text-gray-600 rounded transition-colors"
                    @click.stop="toggleExpand(property.id)"
                    :aria-expanded="expandedProperties.has(property.id)"
                    :aria-label="expandedProperties.has(property.id) ? t('properties.selector.collapse', 'Hide units') : t('properties.selector.expand', 'Show units')"
                  >
                    <ChevronDownIcon
                      class="h-4 w-4 transition-transform"
                      :class="{ 'rotate-180': expandedProperties.has(property.id) }"
                    />
                  </button>
                </div>

                <!-- Expanded unit list -->
                <div
                  v-if="property.isMultiUnit && expandedProperties.has(property.id)"
                  class="px-6 pb-4 pl-16"
                >
                  <!-- Units loading -->
                  <div v-if="unitsLoading.has(property.id)" class="flex items-center gap-2 py-2 text-sm text-gray-500">
                    <div class="animate-spin rounded-full h-4 w-4 border-b-2 border-primary-600"></div>
                    {{ t('common.loading', 'Loading...') }}
                  </div>

                  <!-- Unit rows -->
                  <ul v-else-if="propertyUnits.get(property.id)?.length" class="space-y-1.5">
                    <li
                      v-for="unit in propertyUnits.get(property.id)"
                      :key="unit.id"
                      :class="[
                        'flex items-center gap-3 px-3 py-2 rounded-md text-sm',
                        unit.status === 'available'
                          ? 'hover:bg-gray-100 cursor-pointer'
                          : 'opacity-50 cursor-not-allowed bg-gray-50'
                      ]"
                      @click="unit.status === 'available' && selectPropertyWithUnit(property, unit)"
                    >
                      <span class="text-gray-400 text-xs font-mono w-4">&#x2514;</span>
                      <span class="font-medium text-gray-800">{{ unit.unitNumber }}</span>
                      <span class="text-gray-500">&middot; {{ unit.unitType }}</span>
                      <span v-if="unit.area" class="text-gray-500">&middot; {{ unit.area }} m&sup2;</span>
                      <span v-if="unit.marketRent" class="text-gray-600 font-medium">
                        &middot; {{ formatPrice(unit.marketRent.amount, unit.marketRent.currency) }}
                      </span>
                      <span :class="['ml-auto px-1.5 py-0.5 rounded text-xs font-medium', unitStatusClasses(unit.status)]">
                        {{ t(`properties.unitStatus.${unit.status}`, unit.status) }}
                      </span>
                      <!-- Unit selected indicator -->
                      <span
                        v-if="isUnitSelected(property.id, unit.id)"
                        class="ml-1 text-primary-600"
                        aria-hidden="true"
                      >
                        <CheckIcon class="h-4 w-4" />
                      </span>
                    </li>
                  </ul>

                  <p v-else class="text-xs text-gray-400 py-2">
                    {{ t('properties.selector.noUnitsFound', 'No units found') }}
                  </p>
                </div>
              </li>
            </ul>
          </div>

          <!-- Selected summary + footer -->
          <div class="flex-shrink-0 border-t border-gray-200">
            <!-- Selected list -->
            <div v-if="localSelected.length > 0" class="px-6 py-3 bg-gray-50 border-b border-gray-200">
              <p class="text-xs font-semibold text-gray-500 uppercase tracking-wide mb-2">
                {{ t('properties.selector.selected', 'Selected') }} ({{ localSelected.length }}/{{ maxSelections }})
              </p>
              <ul class="space-y-1.5">
                <li
                  v-for="sel in localSelected"
                  :key="sel.propertyId"
                  class="flex items-center justify-between text-sm"
                >
                  <span class="text-gray-800 font-medium truncate flex-1 mr-2">
                    {{ sel.propertyTitle }}
                    <span v-if="sel.unitNumber" class="font-normal text-gray-500"> &mdash; {{ sel.unitNumber }}</span>
                  </span>
                  <button
                    type="button"
                    @click="removeSelected(sel.propertyId)"
                    class="flex-shrink-0 text-xs text-red-500 hover:text-red-700 font-medium"
                  >
                    {{ t('properties.selector.remove', 'Remove') }}
                  </button>
                </li>
              </ul>
            </div>

            <!-- Action buttons -->
            <div class="flex items-center justify-between px-6 py-4">
              <span v-if="localSelected.length >= maxSelections" class="text-xs text-amber-600 font-medium">
                {{ t('properties.selector.maxReached', 'Maximum {max} properties can be selected', { max: maxSelections }) }}
              </span>
              <span v-else class="text-xs text-gray-400">
                {{ localSelected.length === 0
                  ? t('properties.selector.noneSelected', 'No properties selected')
                  : `${localSelected.length}/${maxSelections} ${t('properties.selector.selected', 'selected')}`
                }}
              </span>

              <div class="flex gap-3">
                <button
                  type="button"
                  @click="handleClose"
                  class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50 transition-colors"
                >
                  {{ t('common.cancel', 'Cancel') }}
                </button>
                <button
                  type="button"
                  @click="handleConfirm"
                  :disabled="localSelected.length === 0"
                  class="px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-md hover:bg-primary-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                >
                  {{ t('properties.selector.confirm', 'Confirm Selection') }}
                </button>
              </div>
            </div>
          </div>

        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  MagnifyingGlassIcon,
  XMarkIcon,
  ChevronDownIcon,
  CheckIcon,
  BuildingOfficeIcon
} from '@heroicons/vue/24/outline'
import { propertyApi } from '@/services/propertyApi'
import { getDefaultCurrency } from '@/utils/currency'
import type { Property, Unit } from '@/types/property'

// ─── Types ──────────────────────────────────────────────────────────────────

export interface SelectedProperty {
  propertyId: string
  unitId?: string
  propertyTitle: string
  unitNumber?: string
}

interface Props {
  isOpen: boolean
  selectedPropertyIds?: string[]
  maxSelections?: number
  filterStatus?: string[]
  /**
   * Restrict results to properties that have at least one active engagement
   * of this type. Passed through to the backend as `?has_active_engagement=<type>`.
   *
   * Use for flows where the downstream action will fail without an engagement:
   *  - 'rental'  → prospect-to-renter / lease creation
   *  - 'sales'   → sales-prospect flows
   * Omit (undefined) to keep the previous behaviour (no engagement filter).
   */
  engagementType?: string
}

// ─── Props / Emits ──────────────────────────────────────────────────────────

const props = withDefaults(defineProps<Props>(), {
  selectedPropertyIds: () => [],
  maxSelections: 3,
  // Empty by default: a property's status is property-level (active/draft/…), not
  // the unit-occupancy values (available/partially_rented) this used to filter on,
  // so the old default excluded every property. Eligibility is gated server-side
  // by engagementType (has_active_engagement); per-unit availability shows on expand.
  filterStatus: () => [],
  engagementType: undefined
})

const emit = defineEmits<{
  close: []
  confirm: [selectedProperties: SelectedProperty[]]
}>()

// ─── i18n ───────────────────────────────────────────────────────────────────

const { t } = useI18n()

// ─── State ──────────────────────────────────────────────────────────────────

const loading = ref(false)
const allProperties = ref<Property[]>([])
const localSelected = ref<SelectedProperty[]>([])

// Filters
const searchQuery = ref('')
const filterType = ref('')
const filterStatus = ref('')
const filterCity = ref('')

// Expansion state
const expandedProperties = ref<Set<string>>(new Set())
const propertyUnits = ref<Map<string, Unit[]>>(new Map())
const unitsLoading = ref<Set<string>>(new Set())

// Debounce timer
let searchTimer: ReturnType<typeof setTimeout> | null = null

// ─── Computed ────────────────────────────────────────────────────────────────

const filteredProperties = computed<Property[]>(() => {
  let list = allProperties.value

  // Text search (client-side on loaded set)
  if (searchQuery.value.trim()) {
    const q = searchQuery.value.toLowerCase()
    list = list.filter(p =>
      p.title.toLowerCase().includes(q) ||
      (p.propertyCode?.toLowerCase().includes(q)) ||
      (p.address?.toLowerCase().includes(q)) ||
      (p.city?.toLowerCase().includes(q)) ||
      (p.neighborhood?.toLowerCase().includes(q))
    )
  }

  if (filterType.value) {
    list = list.filter(p => p.type === filterType.value)
  }

  if (filterStatus.value) {
    list = list.filter(p => p.status === filterStatus.value)
  }

  if (filterCity.value.trim()) {
    const c = filterCity.value.toLowerCase()
    list = list.filter(p => p.city?.toLowerCase().includes(c))
  }

  return list
})

const propertyTypeOptions = computed(() => [
  { value: 'apartment', label: t('properties.types.apartment', 'Apartment') },
  { value: 'villa', label: t('properties.types.villa', 'Villa') },
  { value: 'house', label: t('properties.types.house', 'House') },
  { value: 'building', label: t('properties.types.building', 'Building') },
  { value: 'studio', label: t('properties.types.studio', 'Studio') },
  { value: 'commercial', label: t('properties.types.commercial', 'Commercial') },
  { value: 'office', label: t('properties.types.office', 'Office') },
  { value: 'land', label: t('properties.types.land', 'Land') },
  { value: 'warehouse', label: t('properties.types.warehouse', 'Warehouse') },
  { value: 'retail', label: t('properties.types.retail', 'Retail') },
  { value: 'concession', label: t('properties.types.concession', 'Concession') },
  { value: 'residential', label: t('properties.types.residential', 'Residential') },
  { value: 'venue', label: t('properties.types.venue', 'Venue') }
])

// ─── Watch ───────────────────────────────────────────────────────────────────

watch(() => props.isOpen, (open) => {
  if (open) {
    initializeModal()
  } else {
    resetModal()
  }
})

// Debounced search — triggers API refetch for broader search
watch(searchQuery, () => {
  if (searchTimer) clearTimeout(searchTimer)
  searchTimer = setTimeout(() => {
    // Client-side filter is sufficient for the loaded set (50 items).
    // Nothing else needed — filteredProperties computed handles it.
  }, 300)
})

// ─── Methods ─────────────────────────────────────────────────────────────────

async function initializeModal() {
  // Seed pre-selected IDs from props — we may need to build SelectedProperty objects
  // from the properties we load. We rebuild after fetch.
  await fetchProperties()

  // Build localSelected from pre-selected IDs
  localSelected.value = props.selectedPropertyIds
    .map(id => {
      const found = allProperties.value.find(p => p.id === id)
      if (!found) return null
      return { propertyId: found.id, propertyTitle: found.title }
    })
    .filter((s): s is SelectedProperty => s !== null)
}

function resetModal() {
  searchQuery.value = ''
  filterType.value = ''
  filterStatus.value = ''
  filterCity.value = ''
  expandedProperties.value = new Set()
  propertyUnits.value = new Map()
  unitsLoading.value = new Set()
  localSelected.value = []
}

async function fetchProperties() {
  loading.value = true
  try {
    // Build filters. has_active_engagement (when set) is enforced server-side
    // so flows that REQUIRE an engagement type (e.g. rental → lease creation)
    // never surface ineligible properties in the picker.
    const apiFilters: Record<string, any> = { limit: 100 }
    if (props.engagementType) {
      apiFilters.has_active_engagement = props.engagementType
    }
    const result = await propertyApi.getProperties(apiFilters)
    // Client-side filter by allowed statuses
    const allowedStatuses = new Set(props.filterStatus)
    allProperties.value = allowedStatuses.size > 0
      ? result.properties.filter(p => allowedStatuses.has(p.status))
      : result.properties
  } catch (err) {
    console.error('PropertySelectorModal: failed to fetch properties', err)
    allProperties.value = []
  } finally {
    loading.value = false
  }
}

async function toggleExpand(propertyId: string) {
  if (expandedProperties.value.has(propertyId)) {
    expandedProperties.value = new Set([...expandedProperties.value].filter(id => id !== propertyId))
  } else {
    expandedProperties.value = new Set([...expandedProperties.value, propertyId])
    if (!propertyUnits.value.has(propertyId)) {
      await loadUnits(propertyId)
    }
  }
}

async function loadUnits(propertyId: string) {
  unitsLoading.value = new Set([...unitsLoading.value, propertyId])
  try {
    const units = await propertyApi.getPropertyUnits(propertyId)
    propertyUnits.value = new Map([...propertyUnits.value, [propertyId, units]])
  } catch (err) {
    console.error('PropertySelectorModal: failed to load units for', propertyId, err)
    propertyUnits.value = new Map([...propertyUnits.value, [propertyId, []]])
  } finally {
    unitsLoading.value = new Set([...unitsLoading.value].filter(id => id !== propertyId))
  }
}

function isSelected(propertyId: string): boolean {
  return localSelected.value.some(s => s.propertyId === propertyId)
}

function isUnitSelected(propertyId: string, unitId: string): boolean {
  return localSelected.value.some(s => s.propertyId === propertyId && s.unitId === unitId)
}

function toggleProperty(property: Property) {
  if (isSelected(property.id)) {
    removeSelected(property.id)
  } else {
    if (localSelected.value.length >= props.maxSelections) return
    localSelected.value = [
      ...localSelected.value,
      { propertyId: property.id, propertyTitle: property.title }
    ]
  }
}

function selectPropertyWithUnit(property: Property, unit: Unit) {
  // If property already selected, update unit selection; otherwise add it
  const existing = localSelected.value.find(s => s.propertyId === property.id)
  if (existing) {
    // Toggle unit: if same unit clicked, clear it
    if (existing.unitId === unit.id) {
      localSelected.value = localSelected.value.map(s =>
        s.propertyId === property.id
          ? { ...s, unitId: undefined, unitNumber: undefined }
          : s
      )
    } else {
      localSelected.value = localSelected.value.map(s =>
        s.propertyId === property.id
          ? { ...s, unitId: unit.id, unitNumber: unit.unitNumber }
          : s
      )
    }
  } else {
    if (localSelected.value.length >= props.maxSelections) return
    localSelected.value = [
      ...localSelected.value,
      {
        propertyId: property.id,
        propertyTitle: property.title,
        unitId: unit.id,
        unitNumber: unit.unitNumber
      }
    ]
  }
}

function removeSelected(propertyId: string) {
  localSelected.value = localSelected.value.filter(s => s.propertyId !== propertyId)
}

function handleClose() {
  emit('close')
}

function handleConfirm() {
  emit('confirm', [...localSelected.value])
  emit('close')
}

// ─── Styling helpers ──────────────────────────────────────────────────────────

function typeClasses(type: string): string {
  const map: Record<string, string> = {
    villa: 'bg-emerald-100 text-emerald-800',
    apartment: 'bg-purple-100 text-purple-800',
    residential: 'bg-blue-100 text-blue-800',
    building: 'bg-amber-100 text-amber-800',
    commercial: 'bg-rose-100 text-rose-800',
    concession: 'bg-teal-100 text-teal-800',
    house: 'bg-sky-100 text-sky-800',
    studio: 'bg-indigo-100 text-indigo-800',
    land: 'bg-lime-100 text-lime-800',
    office: 'bg-slate-100 text-slate-800',
    warehouse: 'bg-orange-100 text-orange-800',
    retail: 'bg-pink-100 text-pink-800',
    venue: 'bg-cyan-100 text-cyan-800'
  }
  return map[type] || 'bg-gray-100 text-gray-800'
}

function statusClasses(status: string): string {
  const map: Record<string, string> = {
    available: 'bg-green-100 text-green-800',
    partially_rented: 'bg-blue-100 text-blue-800',
    rented: 'bg-gray-100 text-gray-700',
    maintenance: 'bg-amber-100 text-amber-800',
    draft: 'bg-gray-100 text-gray-500',
    terminated: 'bg-red-100 text-red-800',
    sold: 'bg-purple-100 text-purple-800',
    pending: 'bg-yellow-100 text-yellow-800'
  }
  return map[status] || 'bg-gray-100 text-gray-700'
}

function unitStatusClasses(status: string): string {
  const map: Record<string, string> = {
    available: 'bg-green-100 text-green-700',
    rented: 'bg-gray-200 text-gray-600',
    owner_occupied: 'bg-blue-100 text-blue-700',
    maintenance: 'bg-amber-100 text-amber-700',
    renovation: 'bg-orange-100 text-orange-700',
    reserved: 'bg-purple-100 text-purple-700',
    inactive: 'bg-gray-100 text-gray-500'
  }
  return map[status] || 'bg-gray-100 text-gray-600'
}

function formatPrice(price: number, currency: string): string {
  try {
    return new Intl.NumberFormat('fr-FR', {
      style: 'currency',
      currency: currency || getDefaultCurrency(),
      maximumFractionDigits: 0
    }).format(price)
  } catch {
    return `${price} ${currency || getDefaultCurrency()}`
  }
}
</script>
