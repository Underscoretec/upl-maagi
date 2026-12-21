<template>
  <div class="property-units-tab">
    <!-- Unit Statistics Overview -->
    <div v-if="statistics" class="mb-6 grid grid-cols-1 md:grid-cols-4 gap-4">
      <div class="card p-4 bg-blue-50 border border-blue-200">
        <div class="flex items-center justify-between">
          <div>
            <p class="text-sm text-blue-600 font-medium">{{ $t('properties.units.totalUnits') }}</p>
            <p class="text-2xl font-bold text-blue-900">{{ statistics.totalUnits }}</p>
          </div>
          <BuildingOfficeIcon class="h-10 w-10 text-blue-400" />
        </div>
      </div>

      <div class="card p-4 bg-green-50 border border-green-200">
        <div class="flex items-center justify-between">
          <div>
            <p class="text-sm text-green-600 font-medium">{{ $t('properties.units.available') }}</p>
            <p class="text-2xl font-bold text-green-900">{{ statistics.availableUnits }}</p>
          </div>
          <CheckCircleIcon class="h-10 w-10 text-green-400" />
        </div>
      </div>

      <div class="card p-4 bg-yellow-50 border border-yellow-200">
        <div class="flex items-center justify-between">
          <div>
            <p class="text-sm text-yellow-600 font-medium">{{ $t('properties.units.rented') }}</p>
            <p class="text-2xl font-bold text-yellow-900">{{ statistics.rentedUnits }}</p>
          </div>
          <KeyIcon class="h-10 w-10 text-yellow-400" />
        </div>
      </div>

      <div class="card p-4 bg-purple-50 border border-purple-200">
        <div class="flex items-center justify-between">
          <div>
            <p class="text-sm text-purple-600 font-medium">{{ $t('properties.units.occupancyRate') }}</p>
            <p class="text-2xl font-bold text-purple-900">{{ formatOccupancyRate(statistics.occupancyRate) }}%</p>
          </div>
          <ChartBarIcon class="h-10 w-10 text-purple-400" />
        </div>
      </div>
    </div>

    <!-- Action Bar -->
    <div class="mb-6 flex items-center justify-between">
      <h3 class="text-lg font-semibold text-gray-900">
        {{ $t('properties.units.unitList') }}
      </h3>
      <button
        @click="showCreateModal = true"
        class="btn-primary flex items-center"
      >
        <PlusIcon class="h-5 w-5 mr-2" />
        {{ $t('properties.units.addUnit') }}
      </button>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center py-12">
      <div class="text-center">
        <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent mb-4"></div>
        <p class="text-gray-600">{{ $t('common.loading') }}</p>
      </div>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="bg-red-50 border border-red-200 rounded-lg p-6 text-center">
      <XCircleIcon class="h-12 w-12 text-red-600 mx-auto mb-4" />
      <h3 class="text-lg font-semibold text-red-900 mb-2">{{ $t('common.error') }}</h3>
      <p class="text-red-700">{{ error }}</p>
    </div>

    <!-- Units List -->
    <div v-else-if="units.length > 0" class="space-y-4">
      <div
        v-for="unit in units"
        :key="unit.id"
        class="card p-6 hover:shadow-md transition-shadow"
      >
        <div class="flex items-start justify-between">
          <!-- Unit Info -->
          <div class="flex-1">
            <div class="flex items-center mb-2">
              <h4 class="text-lg font-semibold text-gray-900 mr-3">
                {{ $t('properties.units.unitNumber') }}: {{ unit.unitNumber }}
              </h4>
              <span
                :class="getStatusClass(unit.status)"
                class="px-3 py-1 rounded-full text-xs font-medium"
              >
                {{ $t(`properties.units.status.${unit.status}`) }}
              </span>
            </div>

            <div class="grid grid-cols-2 md:grid-cols-5 gap-4 text-sm">
              <div>
                <p class="text-gray-600">{{ $t('properties.units.type') }}</p>
                <p class="font-medium text-gray-900">{{ $t(`properties.units.types.${unit.unitType}`) }}</p>
              </div>
              <div>
                <p class="text-gray-600">{{ $t('properties.units.floor') }}</p>
                <p class="font-medium text-gray-900">{{ unit.floor !== undefined && unit.floor !== null ? unit.floor : '—' }}</p>
              </div>
              <div>
                <p class="text-gray-600">{{ $t('properties.units.bedrooms') }}</p>
                <p class="font-medium text-gray-900">{{ unit.bedrooms }}</p>
              </div>
              <div>
                <p class="text-gray-600">{{ $t('properties.units.area') }}</p>
                <p class="font-medium text-gray-900">{{ unit.area }} m²</p>
              </div>
              <div>
                <p class="text-gray-600">{{ $t('properties.units.marketRent') }}</p>
                <p class="font-medium" :class="getUnitRent(unit) ? 'text-green-600' : 'text-gray-400'">
                  {{ getUnitRent(unit)
                    ? formatCurrency(getUnitRent(unit)!.amount, getUnitRent(unit)!.currency)
                    : '—' }}
                </p>
              </div>
            </div>

            <p v-if="unit.description" class="mt-3 text-sm text-gray-600">
              {{ unit.description }}
            </p>
          </div>

          <!-- Actions -->
          <div class="flex items-center space-x-2 ml-4">
            <button
              @click="editUnit(unit)"
              class="btn-outline text-sm py-1 px-3"
              :title="$t('common.edit')"
            >
              <PencilIcon class="h-4 w-4" />
            </button>
            <button
              @click="confirmDeleteUnit(unit)"
              class="btn-outline text-red-600 hover:bg-red-50 text-sm py-1 px-3"
              :title="$t('common.delete')"
            >
              <TrashIcon class="h-4 w-4" />
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Empty State -->
    <div v-else class="text-center py-12">
      <BuildingOfficeIcon class="h-16 w-16 text-gray-400 mx-auto mb-4" />
      <h3 class="text-lg font-medium text-gray-900 mb-2">
        {{ $t('properties.units.noUnits') }}
      </h3>
      <p class="text-gray-600 mb-6">
        {{ $t('properties.units.noUnitsDescription') }}
      </p>
      <button
        @click="showCreateModal = true"
        class="btn-primary"
      >
        <PlusIcon class="h-5 w-5 mr-2 inline" />
        {{ $t('properties.units.addFirstUnit') }}
      </button>
    </div>

    <!-- Create/Edit Unit Modal -->
    <TransitionRoot :show="showCreateModal || showEditModal" as="template">
      <Dialog as="div" class="relative z-50" @close="closeModal">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-10 overflow-y-auto">
          <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
            <TransitionChild
              as="template"
              enter="ease-out duration-300"
              enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
              enter-to="opacity-100 translate-y-0 sm:scale-100"
              leave="ease-in duration-200"
              leave-from="opacity-100 translate-y-0 sm:scale-100"
              leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            >
              <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-2xl sm:p-6">
                <div class="mb-4">
                  <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-gray-900">
                    {{ editingUnit ? $t('properties.units.editUnit') : $t('properties.units.createUnit') }}
                  </DialogTitle>
                </div>

                <form @submit.prevent="handleSubmit" class="space-y-4">
                  <!-- Unit Number and Type -->
                  <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                    <div>
                      <label for="unitNumber" class="label">{{ $t('properties.units.unitNumber') }} *</label>
                      <input
                        id="unitNumber"
                        v-model="unitForm.unitNumber"
                        type="text"
                        class="input"
                        required
                      />
                    </div>
                    <div>
                      <label for="unitType" class="label">{{ $t('properties.units.type') }} *</label>
                      <select
                        id="unitType"
                        v-model="unitForm.unitType"
                        class="input"
                        required
                      >
                        <option value="">{{ $t('properties.units.selectType') }}</option>
                        <option v-for="type in unitTypes" :key="type" :value="type">
                          {{ $t(`properties.units.types.${type}`) }}
                        </option>
                      </select>
                    </div>
                  </div>

                  <!-- Status and Floor -->
                  <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                    <div>
                      <label for="status" class="label">{{ $t('properties.units.statusLabel') }} *</label>
                      <select
                        id="status"
                        v-model="unitForm.status"
                        class="input"
                        required
                      >
                        <option value="">{{ $t('properties.units.selectStatus') }}</option>
                        <option v-for="status in unitStatuses" :key="status" :value="status">
                          {{ $t(`properties.units.status.${status}`) }}
                        </option>
                      </select>
                    </div>
                    <div>
                      <label for="floor" class="label">{{ $t('properties.units.floor') }}</label>
                      <input
                        id="floor"
                        v-model.number="unitForm.floor"
                        type="number"
                        class="input"
                      />
                    </div>
                  </div>

                  <!-- Bedrooms, Bathrooms, Area -->
                  <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
                    <div>
                      <label for="bedrooms" class="label">{{ $t('properties.units.bedrooms') }} *</label>
                      <input
                        id="bedrooms"
                        v-model.number="unitForm.bedrooms"
                        type="number"
                        min="0"
                        class="input"
                        required
                      />
                    </div>
                    <div>
                      <label for="bathrooms" class="label">{{ $t('properties.units.bathrooms') }} *</label>
                      <input
                        id="bathrooms"
                        v-model.number="unitForm.bathrooms"
                        type="number"
                        min="0"
                        step="0.5"
                        class="input"
                        required
                      />
                    </div>
                    <div>
                      <label for="area" class="label">{{ $t('properties.units.area') }} (m²) *</label>
                      <input
                        id="area"
                        v-model.number="unitForm.area"
                        type="number"
                        min="0"
                        step="0.01"
                        class="input"
                        required
                      />
                    </div>
                  </div>

                  <!-- Market Rent -->
                  <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                    <div>
                      <label for="marketRentAmount" class="label">{{ $t('properties.units.marketRent') }}</label>
                      <input
                        id="marketRentAmount"
                        v-model.number="marketRentAmount"
                        type="number"
                        min="0"
                        step="0.01"
                        class="input"
                      />
                      <p class="mt-1 text-xs text-gray-500">{{ $t('properties.units.marketRentDescription') }}</p>
                    </div>
                    <div>
                      <label for="marketRentCurrency" class="label">{{ $t('properties.units.currency') }}</label>
                      <select
                        id="marketRentCurrency"
                        v-model="marketRentCurrency"
                        class="input"
                      >
                        <option value="XOF">XOF (CFA)</option>
                        <option value="USD">USD ($)</option>
                        <option value="EUR">EUR (€)</option>
                      </select>
                    </div>
                  </div>

                  <!-- Description -->
                  <div>
                    <label for="description" class="label">{{ $t('properties.units.description') }}</label>
                    <textarea
                      id="description"
                      v-model="unitForm.description"
                      rows="3"
                      class="input"
                    ></textarea>
                  </div>

                  <!-- Form Actions -->
                  <div class="mt-5 sm:mt-6 sm:flex sm:flex-row-reverse gap-3">
                    <button
                      type="submit"
                      :disabled="isSubmitting"
                      class="btn-primary w-full sm:w-auto"
                    >
                      <span v-if="!isSubmitting">
                        {{ editingUnit ? $t('common.update') : $t('common.create') }}
                      </span>
                      <span v-else class="flex items-center">
                        <svg class="animate-spin h-5 w-5 mr-2" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                        </svg>
                        {{ $t('common.processing') }}
                      </span>
                    </button>
                    <button
                      type="button"
                      @click="closeModal"
                      class="btn-outline w-full sm:w-auto"
                    >
                      {{ $t('common.cancel') }}
                    </button>
                  </div>
                </form>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>
  </div>
</template>

<script setup lang="ts">
import { confirmDialog } from '@/composables/useConfirmDialog'
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  BuildingOfficeIcon,
  CheckCircleIcon,
  KeyIcon,
  ChartBarIcon,
  PlusIcon,
  PencilIcon,
  TrashIcon,
  XCircleIcon
} from '@heroicons/vue/24/outline'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionRoot,
  TransitionChild
} from '@headlessui/vue'
import { unitApi } from '@/services/unitApi'
import { leaseApi } from '@/services/leaseApi'
import type { Property, Unit, CreateUnitRequest, UpdateUnitRequest, UnitStatistics } from '@/types/property'
import type { Lease } from '@/types/lease'
import { getDefaultCurrency } from '@/utils/currency'

interface Props {
  property: Property
}

const props = defineProps<Props>()
const { t } = useI18n()

// State
const units = ref<Unit[]>([])
const leases = ref<Lease[]>([])
const statistics = ref<UnitStatistics | null>(null)
const isLoading = ref(false)
const error = ref<string | null>(null)
const showCreateModal = ref(false)
const showEditModal = ref(false)
const isSubmitting = ref(false)
const editingUnit = ref<Unit | null>(null)

// Form data
const unitForm = ref<Partial<CreateUnitRequest>>({
  unitNumber: '',
  unitType: 'apartment' as any,
  status: 'available',
  bedrooms: 0,
  bathrooms: 0,
  area: 0,
  marketRent: { amount: 0, currency: getDefaultCurrency() }
})

// Computed properties for market rent fields (for v-model binding)
const marketRentAmount = computed({
  get: () => unitForm.value.marketRent?.amount ?? 0,
  set: (value: number) => {
    if (!unitForm.value.marketRent) {
      unitForm.value.marketRent = { amount: value, currency: getDefaultCurrency() }
    } else {
      unitForm.value.marketRent = {
        ...unitForm.value.marketRent,
        amount: value
      }
    }
  }
})

const marketRentCurrency = computed({
  get: () => unitForm.value.marketRent?.currency ?? getDefaultCurrency(),
  set: (value: string) => {
    if (!unitForm.value.marketRent) {
      unitForm.value.marketRent = { amount: 0, currency: value }
    } else {
      unitForm.value.marketRent = {
        ...unitForm.value.marketRent,
        currency: value
      }
    }
  }
})

// Constants
const unitTypes = [
  'apartment',
  'studio',
  'penthouse',
  'loft',
  'duplex',
  'retail',
  'office',
  'warehouse',
  'parking',
  'storage',
  'commercial'
]

const unitStatuses = [
  'available',
  'rented',
  'owner_occupied',
  'maintenance',
  'renovation',
  'reserved',
  'inactive'
]

// Methods
// Get effective rent for a unit: lease rent > market rent > unit rent
function getUnitRent(unit: Unit): { amount: number; currency: string } | null {
  // First check for active lease rent
  const lease = leases.value.find(l => l.unitId === unit.id && l.status === 'active')
  if (lease && lease.rentAmount > 0) {
    return { amount: lease.rentAmount, currency: lease.rentCurrency || getDefaultCurrency() }
  }
  // Then check unit market rent
  if (unit.marketRent?.amount) {
    return { amount: unit.marketRent.amount, currency: unit.marketRent.currency || getDefaultCurrency() }
  }
  // Legacy fallback
  if (unit.rentAmount) {
    return { amount: unit.rentAmount, currency: unit.currency || getDefaultCurrency() }
  }
  return null
}

async function loadUnits() {
  isLoading.value = true
  error.value = null
  try {
    const [unitsResponse, statsResponse, leaseResponse] = await Promise.all([
      unitApi.getUnits(props.property.id),
      unitApi.getUnitStatistics(props.property.id),
      leaseApi.getLeases({ propertyId: props.property.id }).catch(() => ({ leases: [] }))
    ])
    units.value = unitsResponse.units
    statistics.value = statsResponse
    leases.value = leaseResponse.leases || (Array.isArray(leaseResponse) ? leaseResponse : [])
  } catch (err: any) {
    error.value = err.message || t('properties.units.errorLoading')
    console.error('Failed to load units:', err)
  } finally {
    isLoading.value = false
  }
}

function editUnit(unit: Unit) {
  editingUnit.value = unit
  unitForm.value = {
    unitNumber: unit.unitNumber,
    unitType: unit.unitType,
    status: unit.status,
    floor: unit.floor,
    bedrooms: unit.bedrooms,
    bathrooms: unit.bathrooms,
    area: unit.area,
    // Use marketRent if available, otherwise fall back to legacy rentAmount/currency
    marketRent: unit.marketRent ?? {
      amount: unit.rentAmount ?? 0,
      currency: unit.currency ?? getDefaultCurrency()
    },
    description: unit.description
  }
  showEditModal.value = true
}

async function confirmDeleteUnit(unit: Unit) {
  if (await confirmDialog({ message: t('properties.units.confirmDelete', { unitNumber: unit.unitNumber }), tone: 'danger' })) {
    deleteUnit(unit.id)
  }
}

async function deleteUnit(unitId: string) {
  try {
    await unitApi.deleteUnit(unitId)
    await loadUnits()
  } catch (err: any) {
    error.value = err.message || t('properties.units.errorDeleting')
    console.error('Failed to delete unit:', err)
  }
}

async function handleSubmit() {
  isSubmitting.value = true
  try {
    if (editingUnit.value) {
      // Update existing unit
      const updateRequest: UpdateUnitRequest = {
        id: editingUnit.value.id,
        ...unitForm.value
      } as UpdateUnitRequest
      await unitApi.updateUnit(updateRequest)
    } else {
      // Create new unit
      const createRequest: CreateUnitRequest = {
        propertyId: props.property.id,
        ...unitForm.value
      } as CreateUnitRequest
      await unitApi.createUnit(createRequest)
    }
    closeModal()
    await loadUnits()
  } catch (err: any) {
    error.value = err.message || t('properties.units.errorSaving')
    console.error('Failed to save unit:', err)
  } finally {
    isSubmitting.value = false
  }
}

function closeModal() {
  showCreateModal.value = false
  showEditModal.value = false
  editingUnit.value = null
  unitForm.value = {
    unitNumber: '',
    unitType: 'apartment' as any,
    status: 'available',
    bedrooms: 0,
    bathrooms: 0,
    area: 0,
    marketRent: { amount: 0, currency: getDefaultCurrency() }
  }
}

// Helper to safely format occupancy rate
function formatOccupancyRate(rate: number | undefined | null): string {
  if (rate === undefined || rate === null || typeof rate !== 'number') {
    return '0.0'
  }
  return rate.toFixed(1)
}

function getStatusClass(status: string): string {
  const statusClasses: Record<string, string> = {
    available: 'bg-green-100 text-green-800',
    rented: 'bg-yellow-100 text-yellow-800',
    owner_occupied: 'bg-blue-100 text-blue-800',
    maintenance: 'bg-orange-100 text-orange-800',
    renovation: 'bg-purple-100 text-purple-800',
    reserved: 'bg-indigo-100 text-indigo-800',
    inactive: 'bg-gray-100 text-gray-800'
  }
  return statusClasses[status] || 'bg-gray-100 text-gray-800'
}

function formatCurrency(amount: number, currency: string = getDefaultCurrency()): string {
  const formatter = new Intl.NumberFormat('fr-FR', {
    style: 'currency',
    currency: currency,
    minimumFractionDigits: 0,
    maximumFractionDigits: 2
  })
  return formatter.format(amount)
}

// Lifecycle
onMounted(() => {
  loadUnits()
})
</script>

<style scoped>
/* Add any custom styles here */
</style>
