<template>
  <div class="property-units-form">
    <div class="card p-6">
      <h2 class="text-lg font-semibold text-gray-900 mb-1">
        {{ $t('properties.wizard.steps.units.title') }}
      </h2>
      <p class="text-sm text-gray-600 mb-6">
        {{ $t('properties.wizard.steps.units.description') }}
      </p>

      <!-- Units List -->
      <div v-if="localUnits.length > 0" class="mb-6">
        <div class="space-y-4">
          <div
            v-for="(unit, index) in localUnits"
            :key="index"
            class="border border-gray-200 rounded-lg p-4 hover:border-blue-300 transition-colors"
          >
            <div class="flex items-start justify-between">
              <div class="flex-1 grid grid-cols-1 md:grid-cols-3 gap-4">
                <div>
                  <p class="text-sm font-medium text-gray-700">{{ $t('properties.units.unitNumber') }}</p>
                  <p class="text-base text-gray-900">{{ unit.unitNumber }}</p>
                </div>
                <div>
                  <p class="text-sm font-medium text-gray-700">{{ $t('properties.units.type') }}</p>
                  <p class="text-base text-gray-900">{{ $t(`properties.units.types.${unit.unitType}`) }}</p>
                </div>
                <div>
                  <p class="text-sm font-medium text-gray-700">{{ $t('properties.units.statusLabel') }}</p>
                  <span :class="getStatusClass(unit.status)" class="inline-flex px-2 py-1 text-xs font-medium rounded">
                    {{ $t(`properties.units.status.${unit.status}`) }}
                  </span>
                </div>
                <div>
                  <p class="text-sm font-medium text-gray-700">{{ $t('properties.units.floor') }}</p>
                  <p class="text-base text-gray-900">{{ unit.floor ?? '-' }}</p>
                </div>
                <div>
                  <p class="text-sm font-medium text-gray-700">{{ $t('properties.units.bedrooms') }} / {{ $t('properties.units.bathrooms') }}</p>
                  <p class="text-base text-gray-900">{{ unit.bedrooms }} / {{ unit.bathrooms }}</p>
                </div>
                <div>
                  <p class="text-sm font-medium text-gray-700">{{ $t('properties.units.area') }}</p>
                  <p class="text-base text-gray-900">{{ unit.area }} m²</p>
                </div>
                <div v-if="unit.marketRent?.amount">
                  <p class="text-sm font-medium text-gray-700">{{ $t('properties.units.marketRent') }}</p>
                  <p class="text-base text-gray-900 font-semibold text-green-600">
                    {{ formatCurrency(unit.marketRent.amount, unit.marketRent.currency) }}
                  </p>
                </div>
              </div>
              <button
                type="button"
                @click="removeUnit(index)"
                class="ml-4 text-red-600 hover:text-red-800"
                :title="$t('common.delete')"
              >
                <TrashIcon class="h-5 w-5" />
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Empty State -->
      <div v-else class="text-center py-12 border-2 border-dashed border-gray-300 rounded-lg">
        <BuildingOfficeIcon class="mx-auto h-12 w-12 text-gray-400" />
        <h3 class="mt-2 text-sm font-medium text-gray-900">{{ $t('properties.units.noUnits') }}</h3>
        <p class="mt-1 text-sm text-gray-500">{{ $t('properties.wizard.units.getStarted') }}</p>
      </div>

      <!-- Add Unit Form -->
      <div class="mt-6 border-t border-gray-200 pt-6">
        <h3 class="text-md font-medium text-gray-900 mb-4">
          {{ editingIndex !== null ? $t('properties.units.editUnit') : $t('properties.units.addUnit') }}
        </h3>

        <div class="space-y-4">
          <!-- Row 1: Unit Number, Type, Status -->
          <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
            <div>
              <label for="unit-number" class="label">
                {{ $t('properties.units.unitNumber') }}
                <span class="text-red-500">*</span>
              </label>
              <input
                id="unit-number"
                v-model="currentUnit.unitNumber"
                type="text"
                class="input"
                :class="{ 'input-error': unitErrors.unitNumber }"
                :placeholder="$t('properties.wizard.units.unitNumberPlaceholder')"
              />
              <p v-if="unitErrors.unitNumber" class="mt-1 text-sm text-red-600">{{ unitErrors.unitNumber }}</p>
            </div>

            <div>
              <label for="unit-type" class="label">
                {{ $t('properties.units.type') }}
                <span class="text-red-500">*</span>
              </label>
              <select
                id="unit-type"
                v-model="currentUnit.unitType"
                class="input"
                :class="{ 'input-error': unitErrors.unitType }"
              >
                <option value="">{{ $t('properties.units.selectType') }}</option>
                <option v-for="type in unitTypes" :key="type" :value="type">
                  {{ $t(`properties.units.types.${type}`) }}
                </option>
              </select>
              <p v-if="unitErrors.unitType" class="mt-1 text-sm text-red-600">{{ unitErrors.unitType }}</p>
            </div>

            <div>
              <label for="unit-status" class="label">
                {{ $t('properties.units.statusLabel') }}
              </label>
              <select
                id="unit-status"
                v-model="currentUnit.status"
                class="input"
              >
                <option v-for="status in unitStatuses" :key="status" :value="status">
                  {{ $t(`properties.units.status.${status}`) }}
                </option>
              </select>
            </div>
          </div>

          <!-- Row 2: Floor, Bedrooms, Bathrooms, Area -->
          <div class="grid grid-cols-1 md:grid-cols-4 gap-4">
            <div>
              <label for="unit-floor" class="label">
                {{ $t('properties.units.floor') }}
              </label>
              <input
                id="unit-floor"
                v-model.number="currentUnit.floor"
                type="number"
                class="input"
                :placeholder="$t('properties.wizard.units.floorPlaceholder')"
              />
            </div>

            <div>
              <label for="unit-bedrooms" class="label">
                {{ $t('properties.units.bedrooms') }}
              </label>
              <input
                id="unit-bedrooms"
                v-model.number="currentUnit.bedrooms"
                type="number"
                min="0"
                class="input"
                placeholder="0"
              />
            </div>

            <div>
              <label for="unit-bathrooms" class="label">
                {{ $t('properties.units.bathrooms') }}
              </label>
              <input
                id="unit-bathrooms"
                v-model.number="currentUnit.bathrooms"
                type="number"
                min="0"
                step="0.5"
                class="input"
                placeholder="0"
              />
            </div>

            <div>
              <label for="unit-area" class="label">
                {{ $t('properties.units.area') }} (m²)
              </label>
              <input
                id="unit-area"
                v-model.number="currentUnit.area"
                type="number"
                min="0"
                step="0.01"
                class="input"
                placeholder="0"
              />
            </div>
          </div>

          <!-- Row 3: Market Rent -->
          <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
            <div>
              <label for="unit-market-rent" class="label">
                {{ $t('properties.units.marketRent') }}
              </label>
              <input
                id="unit-market-rent"
                v-model.number="marketRentAmount"
                type="number"
                min="0"
                step="0.01"
                class="input"
                placeholder="0"
              />
              <p class="mt-1 text-xs text-gray-500">{{ $t('properties.units.marketRentDescription') }}</p>
            </div>
            <div>
              <label for="unit-currency" class="label">
                {{ $t('properties.units.currency') }}
              </label>
              <select
                id="unit-currency"
                v-model="marketRentCurrency"
                class="input"
              >
                <option value="XOF">XOF (CFA)</option>
                <option value="USD">USD ($)</option>
                <option value="EUR">EUR (€)</option>
              </select>
            </div>
            <div>
              <label for="unit-furnishing" class="label">
                {{ $t('properties.wizard.units.furnishing') }}
              </label>
              <select
                id="unit-furnishing"
                v-model="currentUnit.furnishing"
                class="input"
              >
                <option value="unfurnished">{{ $t('properties.wizard.units.furnishingTypes.unfurnished') }}</option>
                <option value="semi_furnished">{{ $t('properties.wizard.units.furnishingTypes.semiFurnished') }}</option>
                <option value="furnished">{{ $t('properties.wizard.units.furnishingTypes.furnished') }}</option>
              </select>
            </div>
          </div>

          <!-- Add/Update Button -->
          <div class="flex justify-end">
            <button
              v-if="editingIndex !== null"
              type="button"
              @click="cancelEdit"
              class="btn-outline mr-2"
            >
              {{ $t('common.cancel') }}
            </button>
            <button
              type="button"
              @click="addOrUpdateUnit"
              class="btn-primary"
            >
              {{ editingIndex !== null ? $t('common.update') : $t('properties.wizard.units.addUnitButton') }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { TrashIcon, BuildingOfficeIcon } from '@heroicons/vue/24/outline'
import type { CreateUnitRequest, UnitType, UnitStatus, UnitFurnishing, MoneyAmount } from '@/types/property'
import { getDefaultCurrency } from '@/utils/currency'

interface Props {
  modelValue: { units?: Partial<CreateUnitRequest>[] }
  errors?: Record<string, string>
}

interface Emits {
  (e: 'update:modelValue', value: { units: Partial<CreateUnitRequest>[] }): void
  (e: 'valid', payload: { stepId: string; isValid: boolean; errors?: Record<string, string> }): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

const { t } = useI18n()

// Local state
const localUnits = ref<Partial<CreateUnitRequest>[]>(props.modelValue.units || [])
const editingIndex = ref<number | null>(null)
const unitErrors = ref<Record<string, string>>({})

const currentUnit = ref<Partial<CreateUnitRequest>>({
  unitNumber: '',
  unitType: '' as UnitType,
  status: 'available' as UnitStatus,
  floor: undefined,
  bedrooms: 0,
  bathrooms: 0,
  area: 0,
  furnishing: 'unfurnished' as UnitFurnishing,
  marketRent: { amount: 0, currency: getDefaultCurrency() }
})

// Computed properties for market rent fields (for v-model binding)
const marketRentAmount = computed({
  get: () => currentUnit.value.marketRent?.amount ?? 0,
  set: (value: number) => {
    if (!currentUnit.value.marketRent) {
      currentUnit.value.marketRent = { amount: value, currency: getDefaultCurrency() }
    } else {
      currentUnit.value.marketRent = {
        ...currentUnit.value.marketRent,
        amount: value
      }
    }
  }
})

const marketRentCurrency = computed({
  get: () => currentUnit.value.marketRent?.currency ?? getDefaultCurrency(),
  set: (value: string) => {
    if (!currentUnit.value.marketRent) {
      currentUnit.value.marketRent = { amount: 0, currency: value }
    } else {
      currentUnit.value.marketRent = {
        ...currentUnit.value.marketRent,
        currency: value
      }
    }
  }
})

// Constants
const unitTypes: UnitType[] = [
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

const unitStatuses: UnitStatus[] = [
  'available',
  'rented',
  'owner_occupied',
  'maintenance',
  'renovation',
  'reserved',
  'inactive'
]

// Methods
const validateUnit = (): boolean => {
  unitErrors.value = {}

  if (!currentUnit.value.unitNumber?.trim()) {
    unitErrors.value.unitNumber = t('properties.wizard.units.validation.unitNumberRequired')
  }

  if (!currentUnit.value.unitType) {
    unitErrors.value.unitType = t('properties.wizard.units.validation.unitTypeRequired')
  }

  // Check for duplicate unit numbers
  const isDuplicate = localUnits.value.some(
    (unit, idx) =>
      unit.unitNumber?.trim().toLowerCase() === currentUnit.value.unitNumber?.trim().toLowerCase() &&
      idx !== editingIndex.value
  )

  if (isDuplicate) {
    unitErrors.value.unitNumber = t('properties.wizard.units.validation.unitNumberDuplicate')
  }

  return Object.keys(unitErrors.value).length === 0
}

const addOrUpdateUnit = () => {
  if (!validateUnit()) return

  if (editingIndex.value !== null) {
    // Update existing unit
    localUnits.value[editingIndex.value] = { ...currentUnit.value }
    editingIndex.value = null
  } else {
    // Add new unit
    localUnits.value.push({ ...currentUnit.value })
  }

  // Reset form
  resetCurrentUnit()

  // Emit updates
  emit('update:modelValue', { units: [...localUnits.value] })
  validateForm()
}

const removeUnit = (index: number) => {
  localUnits.value.splice(index, 1)
  // Emit updates
  emit('update:modelValue', { units: [...localUnits.value] })
  validateForm()
}

const resetCurrentUnit = () => {
  currentUnit.value = {
    unitNumber: '',
    unitType: '' as UnitType,
    status: 'available' as UnitStatus,
    floor: undefined,
    bedrooms: 0,
    bathrooms: 0,
    area: 0,
    furnishing: 'unfurnished' as UnitFurnishing,
    marketRent: { amount: 0, currency: getDefaultCurrency() }
  }
  unitErrors.value = {}
}

const cancelEdit = () => {
  editingIndex.value = null
  resetCurrentUnit()
}

const validateForm = () => {
  // For multi-unit properties, at least one unit should be added
  const isValid = localUnits.value.length > 0

  emit('valid', {
    stepId: 'units',
    isValid,
    errors: isValid ? {} : { units: t('properties.wizard.units.validation.atLeastOneUnit') }
  })
}

const getStatusClass = (status: UnitStatus): string => {
  const classes: Record<UnitStatus, string> = {
    available: 'bg-green-100 text-green-800',
    rented: 'bg-blue-100 text-blue-800',
    owner_occupied: 'bg-purple-100 text-purple-800',
    maintenance: 'bg-yellow-100 text-yellow-800',
    renovation: 'bg-orange-100 text-orange-800',
    reserved: 'bg-indigo-100 text-indigo-800',
    inactive: 'bg-gray-100 text-gray-800'
  }
  return classes[status] || 'bg-gray-100 text-gray-800'
}

const formatCurrency = (amount: number, currency: string = getDefaultCurrency()): string => {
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
  // Initial validation on mount
  validateForm()
})
</script>
