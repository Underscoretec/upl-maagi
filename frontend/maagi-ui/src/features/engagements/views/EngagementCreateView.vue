<template>
  <div class="p-6 engagement-create-view">
    <!-- Page Header -->
    <div class="mb-6">
      <div class="flex items-center gap-4">
        <button
          @click="goBack"
          class="p-2 rounded-lg hover:bg-gray-100"
          :aria-label="t('common.back')"
        >
          <ArrowLeftIcon class="h-6 w-6 text-gray-600" />
        </button>
        <div>
          <h1 class="text-2xl font-bold text-gray-900">{{ t('engagements.createEngagement') }}</h1>
          <p class="mt-1 text-sm text-gray-500">{{ t('engagements.subtitle') }}</p>
        </div>
      </div>
    </div>

    <!-- Create Form -->
    <div class="bg-white rounded-lg border p-6 max-w-2xl">
      <form @submit.prevent="handleSubmit">
        <!-- Required Fields -->
        <h3 class="text-lg font-medium text-gray-900 mb-4">{{ t('engagements.form.requiredFields') }}</h3>

        <div class="space-y-4 mb-6">
          <!-- Property Selector -->
          <div>
            <label for="property" class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('engagements.property') }} *
            </label>
            <div class="relative">
              <div class="relative">
                <input
                  id="property"
                  type="text"
                  v-model="propertySearch"
                  class="w-full rounded-md border-gray-300 shadow-sm focus:ring-primary-500 focus:border-primary-500 pr-10"
                  :placeholder="t('engagements.propertySearchPlaceholder')"
                  @focus="showPropertyDropdown = true"
                  @input="showPropertyDropdown = true"
                  autocomplete="off"
                />
                <!-- Clear button -->
                <button
                  v-if="form.property_id"
                  type="button"
                  class="absolute right-2 top-1/2 -translate-y-1/2 text-gray-400 hover:text-gray-600"
                  @click="clearProperty"
                >
                  <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
                  </svg>
                </button>
                <!-- Loading indicator -->
                <div v-if="isLoadingProperties" class="absolute right-2 top-1/2 -translate-y-1/2">
                  <svg class="animate-spin h-5 w-5 text-gray-400" fill="none" viewBox="0 0 24 24">
                    <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                    <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                  </svg>
                </div>
              </div>

              <!-- Property Dropdown -->
              <div
                v-if="showPropertyDropdown"
                class="absolute z-50 mt-1 w-full bg-white border border-gray-200 rounded-lg shadow-lg max-h-72 overflow-y-auto"
                @mousedown.prevent
              >
                <div v-if="filteredProperties.length === 0" class="px-4 py-3 text-sm text-gray-500">
                  {{ propertySearch ? t('engagements.noProperties') : t('engagements.propertySearchPlaceholder') }}
                </div>
                <div
                  v-for="property in filteredProperties"
                  :key="property.id"
                  class="px-4 py-3 hover:bg-blue-50 cursor-pointer border-b border-gray-100 last:border-b-0"
                  :class="{ 'bg-blue-50': form.property_id === property.id }"
                  @click="selectProperty(property)"
                >
                  <!-- Property Title -->
                  <div class="font-medium text-gray-900 flex items-center gap-2">
                    <span class="text-lg">{{ getPropertyIcon(property.type) }}</span>
                    <span>{{ property.title || property.name || 'Unnamed Property' }}</span>
                  </div>
                  <!-- Property Details -->
                  <div class="text-sm text-gray-500 mt-1 flex flex-wrap items-center gap-x-3 gap-y-1">
                    <span v-if="property.propertyCode" class="font-mono text-xs bg-gray-100 px-1.5 py-0.5 rounded">
                      {{ property.propertyCode }}
                    </span>
                    <span v-if="propertyLocation(property)">
                      {{ propertyLocation(property) }}
                    </span>
                    <span v-if="property.ownerName">
                      {{ property.ownerName }}
                    </span>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Auto-derived Owner (read-only) -->
          <div v-if="form.property_id">
            <label class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('engagements.autoOwner') }}
            </label>
            <div class="flex items-center gap-2 px-3 py-2 bg-gray-50 border border-gray-200 rounded-md text-sm text-gray-700">
              <span>{{ selectedOwnerName || '—' }}</span>
            </div>
          </div>

          <!-- Engagement Type -->
          <div>
            <label for="engagement_type" class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('engagements.type') }} *
            </label>
            <select
              id="engagement_type"
              v-model="form.engagement_type"
              required
              :disabled="!form.property_id || availableTypes.length === 0"
              class="w-full rounded-md border-gray-300 shadow-sm focus:ring-primary-500 focus:border-primary-500"
            >
              <option value="" disabled>{{ t('engagements.selectType') }}</option>
              <option v-for="et in availableTypes" :key="et" :value="et">
                {{ t(`engagements.types.${et}`) }}
              </option>
            </select>
            <p v-if="form.property_id && availableTypes.length === 0 && !isLoadingEngagements" class="mt-1 text-sm text-amber-600">
              {{ t('engagements.allTypesExist') }}
            </p>
            <p v-if="isLoadingEngagements" class="mt-1 text-sm text-gray-500">
              {{ t('engagements.loadingTypes') }}
            </p>
          </div>
        </div>

        <!-- Optional Fields -->
        <h3 class="text-lg font-medium text-gray-900 mb-4">{{ t('engagements.form.optionalFields') }}</h3>

        <div class="space-y-4 mb-6">
          <!-- Start Date -->
          <div>
            <label for="start_date" class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('engagements.startDate') }}
            </label>
            <input
              id="start_date"
              v-model="form.start_date"
              type="date"
              class="w-full rounded-md border-gray-300 shadow-sm focus:ring-primary-500 focus:border-primary-500"
            />
          </div>

          <!-- End Date -->
          <div>
            <label for="end_date" class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('engagements.endDate') }}
            </label>
            <input
              id="end_date"
              v-model="form.end_date"
              type="date"
              class="w-full rounded-md border-gray-300 shadow-sm focus:ring-primary-500 focus:border-primary-500"
            />
          </div>

          <!-- Commission Rate -->
          <div>
            <label for="commission_rate" class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('engagements.commissionRate') }}
            </label>
            <div class="relative">
              <input
                id="commission_rate"
                v-model.number="form.commission_rate"
                type="number"
                step="0.01"
                min="0"
                max="100"
                :placeholder="t('engagements.commissionPlaceholder')"
                class="w-full rounded-md border-gray-300 shadow-sm focus:ring-primary-500 focus:border-primary-500 pr-8"
              />
              <span class="absolute right-3 top-1/2 -translate-y-1/2 text-gray-400 text-sm">%</span>
            </div>
          </div>

          <!-- Notes -->
          <div>
            <label for="notes" class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('engagements.notes') }}
            </label>
            <textarea
              id="notes"
              v-model="form.notes"
              rows="3"
              :placeholder="t('engagements.notesPlaceholder')"
              class="w-full rounded-md border-gray-300 shadow-sm focus:ring-primary-500 focus:border-primary-500"
            ></textarea>
          </div>
        </div>

        <!-- Unit Rent Configuration (rental engagements for multi-unit properties) -->
        <div v-if="showUnitRents" class="mb-6">
          <h3 class="text-lg font-medium text-gray-900 mb-2">{{ t('engagements.unitRents.title') }}</h3>
          <p class="text-sm text-gray-500 mb-4">{{ t('engagements.unitRents.description') }}</p>

          <div class="border rounded-lg overflow-hidden">
            <table class="min-w-full divide-y divide-gray-200">
              <thead class="bg-gray-50">
                <tr>
                  <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ t('engagements.unitRents.unit') }}</th>
                  <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ t('engagements.unitRents.type') }}</th>
                  <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ t('engagements.unitRents.details') }}</th>
                  <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ t('engagements.unitRents.monthlyRent') }}</th>
                </tr>
              </thead>
              <tbody class="bg-white divide-y divide-gray-200">
                <tr v-for="unit in propertyUnits" :key="unit.id">
                  <td class="px-4 py-3 text-sm font-medium text-gray-900">
                    {{ unit.unitNumber }}
                  </td>
                  <td class="px-4 py-3 text-sm text-gray-600">
                    {{ formatUnitType(unit.unitType) }}
                  </td>
                  <td class="px-4 py-3 text-sm text-gray-500">
                    <span v-if="unit.bedrooms">{{ unit.bedrooms }} {{ t('engagements.unitRents.bed') }}</span>
                    <span v-if="unit.bedrooms && unit.area"> · </span>
                    <span v-if="unit.area">{{ unit.area }} m²</span>
                  </td>
                  <td class="px-4 py-3">
                    <div class="flex items-center gap-2">
                      <input
                        type="number"
                        min="0"
                        step="1000"
                        :value="getUnitRent(unit.id)"
                        @input="setUnitRent(unit.id, Number(($event.target as HTMLInputElement).value))"
                        class="w-32 rounded-md border-gray-300 shadow-sm focus:ring-primary-500 focus:border-primary-500 text-sm"
                        placeholder="0"
                      />
                      <span class="text-sm text-gray-500">XOF</span>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <div v-if="isLoadingUnits && form.engagement_type === 'rental'" class="mb-6">
          <div class="flex items-center gap-2 text-sm text-gray-500">
            <svg class="animate-spin h-4 w-4" fill="none" viewBox="0 0 24 24">
              <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
              <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
            </svg>
            {{ t('engagements.unitRents.loading') }}
          </div>
        </div>

        <!-- Form Actions -->
        <div class="flex items-center justify-end gap-3 pt-4 border-t">
          <button
            type="button"
            @click="goBack"
            class="btn-outline"
          >
            {{ t('engagements.form.cancel') }}
          </button>
          <button
            type="submit"
            class="btn-primary"
            :disabled="isCreating || !isFormValid"
          >
            <span v-if="isCreating" class="animate-spin h-4 w-4 border-2 border-white border-t-transparent rounded-full mr-2"></span>
            {{ t('engagements.form.submit') }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { ArrowLeftIcon } from '@heroicons/vue/24/outline'
import { useEngagement } from '../composables/useEngagement'
import { useEngagementNavigation } from '../composables/useEngagementNavigation'
import { propertyApi } from '@/services/propertyApi'
import { ownerService } from '@/services/ownerService'
import { engagementApi } from '@/services/engagementApi'
import { unitApi } from '@/services/unitApi'
import type { CreateEngagementRequest, EngagementType } from '@/types/engagement'
import type { Unit } from '@/types/property'

const ALL_TYPES: EngagementType[] = ['rental', 'sales', 'tax']

const { t } = useI18n()
const route = useRoute()

const { isCreating, createEngagement } = useEngagement()
const { navigateToEngagement, goBack } = useEngagementNavigation()

const form = ref<{
  property_id: string
  owner_id: string
  engagement_type: EngagementType | ''
  start_date: string
  end_date: string
  commission_rate: number | null
  notes: string
}>({
  property_id: '',
  owner_id: '',
  engagement_type: '',
  start_date: '',
  end_date: '',
  commission_rate: null,
  notes: ''
})

// Property search state
const properties = ref<any[]>([])
const isLoadingProperties = ref(false)
const propertySearch = ref('')
const showPropertyDropdown = ref(false)
const selectedOwnerName = ref('')

// Existing engagement types for selected property
const existingTypes = ref<Set<string>>(new Set())
const isLoadingEngagements = ref(false)

// Unit rent configuration (for multi-unit rental engagements)
const propertyUnits = ref<Unit[]>([])
const isLoadingUnits = ref(false)
const unitRents = ref<Map<string, number>>(new Map())

const showUnitRents = computed(() => {
  return form.value.engagement_type === 'rental' && propertyUnits.value.length > 0
})

const availableTypes = computed(() => {
  return ALL_TYPES.filter(t => !existingTypes.value.has(t))
})

const isFormValid = computed(() => {
  return form.value.property_id && form.value.engagement_type
})

// Filtered properties based on search
const filteredProperties = computed(() => {
  const search = propertySearch.value.toLowerCase().trim()

  // If no search and no selection, show first 15 properties
  if (!search && !form.value.property_id) {
    return properties.value.slice(0, 15)
  }

  // If no search but has selection, show selected + first 14
  if (!search) {
    const selected = properties.value.find(p => p.id === form.value.property_id)
    const others = properties.value.filter(p => p.id !== form.value.property_id).slice(0, 14)
    return selected ? [selected, ...others] : others
  }

  // Filter by search term across multiple fields
  return properties.value.filter(p => {
    const title = (p.title || p.name || '').toLowerCase()
    const code = (p.propertyCode || '').toLowerCase()
    const city = (p.city || '').toLowerCase()
    const neighborhood = (p.neighborhood || '').toLowerCase()
    const district = (p.district || '').toLowerCase()
    const address = (p.address || '').toLowerCase()
    const owner = (p.ownerName || '').toLowerCase()

    return title.includes(search) ||
           code.includes(search) ||
           city.includes(search) ||
           neighborhood.includes(search) ||
           district.includes(search) ||
           address.includes(search) ||
           owner.includes(search)
  }).slice(0, 20)
})

function getPropertyIcon(type: string): string {
  const icons: Record<string, string> = {
    'apartment': '\u{1F3E2}',
    'house': '\u{1F3E0}',
    'villa': '\u{1F3E1}',
    'commercial': '\u{1F3EA}',
    'office': '\u{1F3DB}\uFE0F',
    'land': '\u{1F30D}',
    'warehouse': '\u{1F3ED}',
    'retail': '\u{1F6D2}'
  }
  return icons[type?.toLowerCase()] || '\u{1F3E0}'
}

function propertyLocation(property: any): string {
  const parts = [property.neighborhood, property.district, property.city].filter(Boolean)
  if (parts.length > 0) return '\u{1F4CD} ' + parts.join(', ')
  if (property.address) return '\u{1F4CD} ' + property.address
  return ''
}

async function loadExistingEngagements(propertyId: string) {
  isLoadingEngagements.value = true
  try {
    const engagements = await engagementApi.getByProperty(propertyId)
    // Non-closed engagements occupy the type slot
    const taken = new Set<string>()
    for (const e of engagements) {
      if (e.status !== 'closed') {
        taken.add(e.engagement_type)
      }
    }
    existingTypes.value = taken

    // Reset selected type if it's no longer available
    if (form.value.engagement_type && taken.has(form.value.engagement_type)) {
      form.value.engagement_type = ''
    }
  } catch (error) {
    console.error('Failed to load existing engagements:', error)
    existingTypes.value = new Set()
  } finally {
    isLoadingEngagements.value = false
  }
}

async function loadPropertyUnits(propertyId: string) {
  isLoadingUnits.value = true
  try {
    const response = await unitApi.getUnits(propertyId, 1, 100)
    propertyUnits.value = response.units
    // Pre-fill unit rents with existing market rent values
    unitRents.value = new Map()
    for (const unit of response.units) {
      unitRents.value.set(unit.id, unit.marketRent?.amount || 0)
    }
  } catch (error) {
    console.error('Failed to load property units:', error)
    propertyUnits.value = []
    unitRents.value = new Map()
  } finally {
    isLoadingUnits.value = false
  }
}

function getUnitRent(unitId: string): number {
  return unitRents.value.get(unitId) || 0
}

function setUnitRent(unitId: string, amount: number) {
  const newMap = new Map(unitRents.value)
  newMap.set(unitId, amount)
  unitRents.value = newMap
}

function formatUnitType(type: string): string {
  return type.charAt(0).toUpperCase() + type.slice(1).replace('_', ' ')
}

async function selectProperty(property: any) {
  form.value.property_id = property.id
  form.value.owner_id = property.ownerId || property.owner_id || ''
  propertySearch.value = property.title || property.name || 'Unnamed Property'
  selectedOwnerName.value = property.ownerName || ''
  showPropertyDropdown.value = false
  await Promise.all([
    loadExistingEngagements(property.id),
    loadPropertyUnits(property.id)
  ])
}

function clearProperty() {
  form.value.property_id = ''
  form.value.owner_id = ''
  form.value.engagement_type = ''
  propertySearch.value = ''
  selectedOwnerName.value = ''
  existingTypes.value = new Set()
  showPropertyDropdown.value = false
  propertyUnits.value = []
  unitRents.value = new Map()
}

async function loadProperties() {
  isLoadingProperties.value = true
  try {
    const [propertiesResponse, ownersResponse] = await Promise.all([
      propertyApi.getProperties({ limit: 200 } as any),
      ownerService.getOwners({ limit: 200 })
    ])

    // Build owner lookup map
    const ownerMap = new Map<string, string>()
    for (const owner of ownersResponse.owners || []) {
      const displayName = owner.company_name || owner.companyName ||
        [owner.first_name || owner.firstName, owner.last_name || owner.lastName].filter(Boolean).join(' ') ||
        'Unknown Owner'
      ownerMap.set(owner.id, displayName)
    }

    // Enrich properties with owner names, filter to active properties only
    const enrichedProperties = (propertiesResponse.properties || [])
      .filter((prop: any) => {
        const status = (prop.status || '').toLowerCase()
        return status !== 'draft' && status !== 'archived'
      })
      .map((prop: any) => ({
        ...prop,
        ownerName: ownerMap.get(prop.ownerId) || ownerMap.get(prop.owner_id) || null
      }))

    properties.value = enrichedProperties
  } catch (error) {
    console.error('Failed to load properties:', error)
  } finally {
    isLoadingProperties.value = false
  }
}

// Click outside handler
function handleClickOutside(event: MouseEvent) {
  const target = event.target as HTMLElement
  if (!target.closest('.engagement-create-view .relative')) {
    showPropertyDropdown.value = false
  }
}

async function handleSubmit() {
  if (!isFormValid.value) return

  const toISODateTime = (dateStr: string): string | undefined => {
    if (!dateStr) return undefined
    if (dateStr.includes('T')) return dateStr
    return `${dateStr}T00:00:00Z`
  }

  const data: CreateEngagementRequest = {
    property_id: form.value.property_id,
    owner_id: form.value.owner_id || undefined,
    engagement_type: form.value.engagement_type as EngagementType,
    start_date: toISODateTime(form.value.start_date),
    end_date: toISODateTime(form.value.end_date),
    commission_rate: form.value.commission_rate ?? undefined,
    notes: form.value.notes || undefined
  }

  const engagement = await createEngagement(data)
  if (engagement) {
    // Update unit rents if this is a rental engagement with units
    if (form.value.engagement_type === 'rental' && propertyUnits.value.length > 0) {
      const updatePromises = propertyUnits.value
        .filter(unit => {
          const newRent = unitRents.value.get(unit.id) || 0
          const existingRent = unit.marketRent?.amount || 0
          return newRent > 0 && newRent !== existingRent
        })
        .map(unit => unitApi.updateUnit({
          id: unit.id,
          propertyId: unit.propertyId,
          unitNumber: unit.unitNumber,
          unitType: unit.unitType,
          status: unit.status,
          bedrooms: unit.bedrooms,
          bathrooms: unit.bathrooms,
          area: unit.area,
          marketRent: {
            amount: unitRents.value.get(unit.id) || 0,
            currency: unit.marketRent?.currency || 'XOF'
          }
        }))

      if (updatePromises.length > 0) {
        try {
          await Promise.all(updatePromises)
        } catch (error) {
          console.error('Failed to update some unit rents:', error)
        }
      }
    }

    navigateToEngagement(engagement.id)
  }
}

onMounted(async () => {
  document.addEventListener('click', handleClickOutside)

  await loadProperties()

  // Pre-fill property ID from query params
  if (route.query.propertyId) {
    const propertyId = route.query.propertyId as string
    const property = properties.value.find(p => p.id === propertyId)
    if (property) {
      await selectProperty(property)
    } else {
      form.value.property_id = propertyId
      await loadExistingEngagements(propertyId)
    }
  }

  // Pre-fill engagement type from query params
  if (route.query.type) {
    const type = route.query.type as string
    if (['rental', 'sales', 'tax'].includes(type) && !existingTypes.value.has(type as EngagementType)) {
      form.value.engagement_type = type as EngagementType
    }
  }
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>
