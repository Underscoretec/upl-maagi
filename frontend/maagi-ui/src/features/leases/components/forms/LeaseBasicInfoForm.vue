<template>
  <div class="lease-basic-info-form">
    <div class="card p-6">
      <h2 class="text-lg font-semibold text-gray-900 mb-1">
        {{ t('leases.wizard.steps.basicInfo.title') }}
      </h2>
      <p class="text-sm text-gray-600 mb-6">
        {{ t('leases.wizard.steps.basicInfo.description') }}
      </p>

      <div class="space-y-6">
        <!-- Property & Unit Selection -->
        <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
          <!-- Property -->
          <div>
            <label for="property" class="label">
              {{ t('leases.wizard.basicInfo.property') }}
              <span class="text-red-500">*</span>
              <span v-if="isEditMode" class="text-gray-400 text-xs font-normal ml-1"
                >({{ t('common.readOnly') }})</span
              >
            </label>
            <!-- Edit Mode: Show read-only text (no API calls needed) -->
            <input
              v-if="isEditMode"
              type="text"
              :value="propertyName || t('common.unknown')"
              class="input bg-gray-100 cursor-not-allowed"
              disabled
              readonly
            />
            <!-- Create Mode: Searchable property selector -->
            <div v-else class="relative">
              <div class="relative">
                <input
                  id="property"
                  type="text"
                  v-model="propertySearch"
                  class="input pr-10"
                  :class="{ 'input-error': errors.propertyId }"
                  :placeholder="
                    t(
                      'leases.wizard.basicInfo.propertySearchPlaceholder',
                      'Search by name, code, or owner...',
                    )
                  "
                  @focus="showPropertyDropdown = true"
                  @input="showPropertyDropdown = true"
                  autocomplete="off"
                />
                <!-- Clear button -->
                <button
                  v-if="localData.propertyId"
                  type="button"
                  class="absolute right-2 top-1/2 -translate-y-1/2 text-gray-400 hover:text-gray-600"
                  @click="clearProperty"
                >
                  <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      stroke-width="2"
                      d="M6 18L18 6M6 6l12 12"
                    />
                  </svg>
                </button>
                <!-- Loading indicator -->
                <div v-if="isLoadingProperties" class="absolute right-2 top-1/2 -translate-y-1/2">
                  <svg class="animate-spin h-5 w-5 text-gray-400" fill="none" viewBox="0 0 24 24">
                    <circle
                      class="opacity-25"
                      cx="12"
                      cy="12"
                      r="10"
                      stroke="currentColor"
                      stroke-width="4"
                    ></circle>
                    <path
                      class="opacity-75"
                      fill="currentColor"
                      d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
                    ></path>
                  </svg>
                </div>
              </div>

              <!-- Property Dropdown -->
              <div
                v-if="showPropertyDropdown && !isEditMode"
                class="absolute z-50 mt-1 w-full bg-white border border-gray-200 rounded-lg shadow-lg max-h-72 overflow-y-auto"
                @mousedown.prevent
              >
                <div v-if="filteredProperties.length === 0" class="px-4 py-3 text-sm text-gray-500">
                  {{
                    propertySearch
                      ? t('common.noResults', 'No properties found')
                      : t('common.typeToSearch', 'Type to search...')
                  }}
                </div>
                <div
                  v-for="property in filteredProperties"
                  :key="property.id"
                  class="px-4 py-3 hover:bg-blue-50 cursor-pointer border-b border-gray-100 last:border-b-0"
                  :class="{ 'bg-blue-50': localData.propertyId === property.id }"
                  @click="selectProperty(property)"
                >
                  <!-- Property Title -->
                  <div class="font-medium text-gray-900 flex items-center gap-2">
                    <span class="text-lg">{{ getPropertyIcon(property.type) }}</span>
                    <span>{{
                      property.title ||
                      property.name ||
                      t('leases.wizard.basicInfo.unnamedProperty')
                    }}</span>
                  </div>
                  <!-- Property Details -->
                  <div
                    class="text-sm text-gray-500 mt-1 flex flex-wrap items-center gap-x-3 gap-y-1"
                  >
                    <span
                      v-if="property.propertyCode"
                      class="font-mono text-xs bg-gray-100 px-1.5 py-0.5 rounded"
                    >
                      {{ property.propertyCode }}
                    </span>
                    <span v-if="property.city || property.address">
                      📍 {{ property.city || property.address }}
                    </span>
                    <span v-if="property.ownerName"> 👤 {{ property.ownerName }} </span>
                  </div>
                </div>
              </div>
            </div>
            <p v-if="isEditMode" class="mt-1 text-sm text-gray-500">
              {{ t('leases.wizard.basicInfo.propertyCannotChange') }}
            </p>
            <p v-if="errors.propertyId" class="mt-1 text-sm text-red-600">
              {{ errors.propertyId }}
            </p>
          </div>

          <!-- Unit -->
          <div>
            <label for="unit" class="label">
              {{ t('leases.wizard.basicInfo.unit') }}
              <span class="text-red-500">*</span>
              <span v-if="isEditMode" class="text-gray-400 text-xs font-normal ml-1"
                >({{ t('common.readOnly') }})</span
              >
            </label>
            <!-- Edit Mode: Show read-only text (no API calls needed) -->
            <input
              v-if="isEditMode"
              type="text"
              :value="unitName || t('common.unknown')"
              class="input bg-gray-100 cursor-not-allowed"
              disabled
              readonly
            />
            <!-- Create Mode: Show select dropdown -->
            <select
              v-else
              id="unit"
              v-model="localData.unitId"
              class="input"
              :class="{ 'input-error': errors.unitId }"
              :disabled="!localData.propertyId || isLoadingUnits"
              @change="validateField('unitId')"
            >
              <option value="">{{ t('leases.wizard.basicInfo.unitPlaceholder') }}</option>
              <option v-for="unit in availableUnits" :key="unit.id" :value="unit.id">
                {{ unit.unit_number || unit.name }} - {{ unit.status }}
              </option>
            </select>
            <p v-if="isEditMode" class="mt-1 text-sm text-gray-500">
              {{ t('leases.wizard.basicInfo.unitCannotChange') }}
            </p>
            <p
              v-else-if="localData.propertyId && availableUnits.length === 0 && !isLoadingUnits"
              class="mt-1 text-sm text-amber-600"
            >
              {{ t('leases.wizard.basicInfo.noUnitsAvailable') }}
            </p>
            <p v-if="errors.unitId" class="mt-1 text-sm text-red-600">{{ errors.unitId }}</p>
          </div>
        </div>

        <!-- Lease Type and Status -->
        <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
          <!-- Lease Type -->
          <div>
            <label for="leaseType" class="label">
              {{ t('leases.wizard.basicInfo.leaseType') }}
              <span class="text-red-500">*</span>
            </label>
            <select
              id="leaseType"
              v-model="localData.type"
              class="input"
              :class="{ 'input-error': errors.type }"
              @change="validateField('type')"
            >
              <option value="">{{ t('leases.wizard.basicInfo.leaseTypePlaceholder') }}</option>
              <option value="residential">{{ t('properties.types.residential') }}</option>
              <option value="commercial">{{ t('properties.types.commercial') }}</option>
              <option value="fixed_term">{{ t('leases.wizard.basicInfo.fixedTerm') }}</option>
              <option value="month_to_month">
                {{ t('leases.wizard.basicInfo.monthToMonth') }}
              </option>
              <option value="short_term">{{ t('leases.wizard.basicInfo.shortTerm') }}</option>
            </select>
            <p v-if="errors.type" class="mt-1 text-sm text-red-600">{{ errors.type }}</p>
          </div>

          <!-- Residential regulatory track (first-invoice composition) -->
          <div v-if="localData.type === 'residential'">
            <label for="compositionChoice" class="label">
              {{ t('leases.wizard.basicInfo.compositionChoice') }}
            </label>
            <select
              id="compositionChoice"
              v-model="localData.compositionChoice"
              data-testid="composition-choice"
              class="input"
            >
              <option value="">{{ t('leases.wizard.basicInfo.compositionDefault') }}</option>
              <option value="enregistrement">
                {{ t('leases.wizard.basicInfo.trackRegistration') }}
              </option>
              <option value="legalisation" :disabled="(localData.rentAmount || 0) >= 500000">
                {{ t('leases.wizard.basicInfo.trackLegalization') }}
              </option>
            </select>
            <p class="mt-1 text-xs text-gray-500">
              {{
                (localData.rentAmount || 0) >= 500000
                  ? t('leases.wizard.basicInfo.compositionLegalUnavailable')
                  : t('leases.wizard.basicInfo.compositionHelp2')
              }}
            </p>
          </div>

          <!-- Lease Status -->
          <div>
            <label for="leaseStatus" class="label">
              {{ t('leases.wizard.basicInfo.status') }}
              <span class="text-red-500">*</span>
            </label>
            <select
              id="leaseStatus"
              v-model="localData.status"
              class="input"
              :class="{ 'input-error': errors.status }"
              @change="validateField('status')"
            >
              <option value="draft">{{ t('leases.draft') }}</option>
              <option value="pending">{{ t('leases.pending') }}</option>
              <option value="active">{{ t('leases.active') }}</option>
              <option value="expired">{{ t('leases.expired') }}</option>
              <option value="terminated">{{ t('leases.terminated') }}</option>
              <option value="cancelled">{{ t('leases.cancelled') }}</option>
            </select>
            <p class="mt-1 text-sm text-gray-500">{{ t('leases.wizard.basicInfo.statusHelp') }}</p>
            <p v-if="errors.status" class="mt-1 text-sm text-red-600">{{ errors.status }}</p>
          </div>
        </div>

        <!-- Date Range -->
        <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
          <div>
            <label for="startDate" class="label">
              {{ t('leases.wizard.basicInfo.startDate') }}
              <span class="text-red-500">*</span>
            </label>
            <input
              id="startDate"
              v-model="localData.startDate"
              type="date"
              class="input"
              :class="{ 'input-error': errors.startDate }"
              @change="onDateChange('startDate')"
            />
            <p v-if="errors.startDate" class="mt-1 text-sm text-red-600">{{ errors.startDate }}</p>
          </div>

          <div>
            <label for="endDate" class="label">
              {{ t('leases.wizard.basicInfo.endDate') }}
              <span class="text-red-500">*</span>
            </label>
            <input
              id="endDate"
              v-model="localData.endDate"
              type="date"
              class="input"
              :class="{ 'input-error': errors.endDate }"
              :min="localData.startDate"
              @change="onDateChange('endDate')"
            />
            <p v-if="errors.endDate" class="mt-1 text-sm text-red-600">{{ errors.endDate }}</p>
          </div>
        </div>

        <!-- Duration Display -->
        <div v-if="leaseDurationMonths > 0" class="bg-blue-50 p-4 rounded-lg">
          <p class="text-sm text-blue-800">
            <span class="font-medium">{{ t('leases.wizard.basicInfo.duration') }}:</span>
            {{ t('leases.wizard.basicInfo.durationMonths', { months: leaseDurationMonths }) }}
          </p>
        </div>

        <!-- Financial Details -->
        <div class="border-t border-gray-200 pt-6">
          <h3 class="text-md font-medium text-gray-900 mb-4">
            {{ t('leases.detail.financialDetails') }}
          </h3>

          <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
            <!-- Monthly Rent -->
            <div>
              <label for="rentAmount" class="label">
                {{ t('leases.wizard.basicInfo.rentAmount') }}
                <span class="text-red-500">*</span>
              </label>
              <div class="relative">
                <input
                  id="rentAmount"
                  v-model.number="localData.rentAmount"
                  type="number"
                  min="0"
                  step="1000"
                  class="input pr-16"
                  :class="{ 'input-error': errors.rentAmount }"
                  :placeholder="t('leases.wizard.basicInfo.rentAmountPlaceholder')"
                  @blur="validateField('rentAmount')"
                />
                <span class="absolute right-3 top-1/2 -translate-y-1/2 text-gray-500">XOF</span>
              </div>
              <p v-if="errors.rentAmount" class="mt-1 text-sm text-red-600">
                {{ errors.rentAmount }}
              </p>
            </div>

            <!-- Security Deposit -->
            <div>
              <label for="securityDeposit" class="label">
                {{ t('leases.wizard.basicInfo.securityDeposit') }}
              </label>
              <div class="relative">
                <input
                  id="securityDeposit"
                  v-model.number="localData.securityDeposit"
                  type="number"
                  min="0"
                  step="1000"
                  class="input pr-16"
                  :placeholder="t('leases.wizard.basicInfo.securityDepositPlaceholder')"
                  @input="onDepositInput"
                />
                <span class="absolute right-3 top-1/2 -translate-y-1/2 text-gray-500">XOF</span>
              </div>
              <p class="mt-1 text-xs text-gray-500">
                <span v-if="!depositDirty">{{
                  t('leases.wizard.basicInfo.depositAutoCalc', { months: depositMonths })
                }}</span>
                <button
                  v-else
                  type="button"
                  class="text-primary-600 hover:underline"
                  data-testid="deposit-reset-auto"
                  @click="resetDepositAuto()"
                >
                  {{ t('leases.wizard.basicInfo.depositResetAuto', { months: depositMonths }) }}
                </button>
              </p>
            </div>

            <!-- Deposit Custody -->
            <div>
              <label for="depositCustody" class="label">
                {{ t('leases.wizard.basicInfo.depositCustody') }}
              </label>
              <select id="depositCustody" v-model="localData.depositCustody" class="input">
                <option v-for="opt in depositCustodyOptions" :key="opt" :value="opt">
                  {{ t(`leases.wizard.basicInfo.depositCustodyOptions.${opt}`) }}
                </option>
              </select>
              <p class="mt-1 text-xs text-gray-500">
                {{ t('leases.wizard.basicInfo.depositCustodyHelp') }}
              </p>
            </div>

            <!-- Payment Day -->
            <div>
              <label for="paymentDay" class="label">
                {{ t('leases.wizard.basicInfo.paymentDay') }}
              </label>
              <select id="paymentDay" v-model.number="localData.paymentDay" class="input">
                <option v-for="day in 28" :key="day" :value="day">{{ day }}</option>
              </select>
              <p class="mt-1 text-sm text-gray-500">
                {{ t('leases.wizard.basicInfo.paymentDayHelp') }}
              </p>
            </div>

            <!-- Agency commission (optional per-lease override) -->
            <div class="sm:col-span-2">
              <label class="label flex items-center gap-2">
                <input
                  type="checkbox"
                  v-model="commissionOverrideOn"
                  data-testid="commission-override-toggle"
                  class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                  @change="syncCommission"
                />
                {{ t('leases.wizard.basicInfo.commissionOverride') }}
              </label>
              <div v-if="commissionOverrideOn" class="mt-2 flex items-center gap-2">
                <div class="inline-flex overflow-hidden rounded-md border border-gray-300">
                  <button
                    type="button"
                    data-testid="commission-type-percent"
                    :class="
                      commissionType === 'percent'
                        ? 'bg-primary-600 text-white'
                        : 'bg-white text-gray-600 hover:bg-gray-50'
                    "
                    class="px-3 py-1.5 text-sm font-medium"
                    @click="setCommissionType('percent')"
                  >
                    {{ t('leases.wizard.basicInfo.commissionPercent') }}
                  </button>
                  <button
                    type="button"
                    data-testid="commission-type-fixed"
                    :class="
                      commissionType === 'fixed'
                        ? 'bg-primary-600 text-white'
                        : 'bg-white text-gray-600 hover:bg-gray-50'
                    "
                    class="border-l border-gray-300 px-3 py-1.5 text-sm font-medium"
                    @click="setCommissionType('fixed')"
                  >
                    {{ t('leases.wizard.basicInfo.commissionFixed') }}
                  </button>
                </div>
                <div class="relative max-w-[200px] flex-1">
                  <input
                    type="number"
                    min="0"
                    step="0.01"
                    v-model.number="commissionValue"
                    data-testid="commission-value"
                    class="input pr-12"
                    @input="syncCommission"
                  />
                  <span
                    class="absolute right-3 top-1/2 -translate-y-1/2 text-xs font-medium text-gray-400"
                  >
                    {{ commissionType === 'percent' ? '%' : 'F CFA' }}
                  </span>
                </div>
              </div>
              <p class="mt-1 text-xs text-gray-500">
                {{ t('leases.wizard.basicInfo.commissionHelp') }}
              </p>
            </div>

            <!-- Billing cadence (frequency) — agency default, overridable per lease -->
            <div>
              <label for="paymentFrequency" class="label">
                {{ t('leases.wizard.basicInfo.cadence') }}
              </label>
              <select
                id="paymentFrequency"
                v-model="paymentFrequency"
                class="input"
                data-testid="lease-cadence"
              >
                <option v-for="f in frequencyOptions" :key="f" :value="f">
                  {{ t(`leases.wizard.basicInfo.cadenceOptions.${f}`) }}
                </option>
              </select>
              <p class="mt-1 text-xs text-gray-500">
                {{ t('leases.wizard.basicInfo.cadenceHelp') }}
              </p>
            </div>

            <!-- Payment mode (basis) — advance vs arrears -->
            <div>
              <label for="billingBasis" class="label">
                {{ t('leases.wizard.basicInfo.paymentMode') }}
              </label>
              <select
                id="billingBasis"
                v-model="billingBasis"
                class="input"
                data-testid="lease-payment-mode"
              >
                <option v-for="b in basisOptions" :key="b" :value="b">
                  {{ t(`leases.wizard.basicInfo.paymentModeOptions.${b}`) }}
                </option>
              </select>
              <p class="mt-1 text-xs text-gray-500">
                {{ t('leases.wizard.basicInfo.paymentModeHelp') }}
              </p>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted, nextTick } from 'vue'
import { useI18n } from 'vue-i18n'
import type { CreateLeaseRequest, LeaseType, DepositCustody } from '@/types/lease'
import { propertyApi } from '@/services/propertyApi'
import { ownerService } from '@/services/ownerService'
import { createApiClient, handleApiResponse } from '@/services/apiClient'
import {
  leaseDefaultsApi,
  type BillingBasis,
  type PaymentFrequency,
} from '@/services/leaseDefaultsApi'

const { t } = useI18n()

interface Props {
  modelValue: Partial<CreateLeaseRequest>
  errors?: Record<string, string>
  isEditMode?: boolean
  propertyName?: string // Display name for edit mode (avoids API call)
  unitName?: string // Display name for edit mode (avoids API call)
}

const props = withDefaults(defineProps<Props>(), {
  errors: () => ({}),
  isEditMode: false,
  propertyName: '',
  unitName: '',
})

const emit = defineEmits<{
  'update:modelValue': [value: Partial<CreateLeaseRequest>]
  valid: [isValid: boolean]
}>()

// Local form data
const localData = ref<Partial<CreateLeaseRequest>>({
  propertyId: '',
  unitId: '',
  type: '' as LeaseType,
  status: 'draft',
  startDate: '',
  endDate: '',
  rentAmount: 0,
  securityDeposit: 0,
  paymentDay: 1,
  ...props.modelValue,
})

// Deposit custody — mirrors backend domain.DepositCustody. Defaults from the
// entered amount (positive → held by agency, zero → no deposit required); the
// operator can override (e.g. held_by_owner or previously_satisfied).
const depositCustodyOptions: DepositCustody[] = [
  'held_by_agency',
  'held_by_owner',
  'previously_satisfied',
  'no_deposit_required',
]
if (!localData.value.depositCustody) {
  localData.value.depositCustody =
    (localData.value.securityDeposit || 0) > 0 ? 'held_by_agency' : 'no_deposit_required'
}

// ── Billing cadence + mode and deposit auto-calc (agency-driven; overridable) ──
// The agency lease-defaults (tenant.LeaseDefaults.PaymentProfile) seed the
// cadence (frequency), payment mode (basis) and the deposit multiplier
// (deposit_months). Each is overridable per lease: cadence/mode persist into
// lease.settings.payment_profile; the deposit auto-fills from months × rent
// unless the operator edits it.
const billingBasis = ref<BillingBasis>(
  (localData.value.settings?.payment_profile?.basis as BillingBasis) || 'advance',
)
const paymentFrequency = ref<PaymentFrequency>(
  (localData.value.settings?.payment_profile?.frequency as PaymentFrequency) ||
    (localData.value.paymentFrequency as PaymentFrequency) ||
    'monthly',
)
// CIV norm: 2 months. Overwritten by the agency default on mount.
const depositMonths = ref<number>(2)
// True once the operator edits the deposit, so auto-calc stops clobbering it.
const depositDirty = ref<boolean>((localData.value.securityDeposit || 0) > 0)

const basisOptions: BillingBasis[] = ['advance', 'arrears']
const frequencyOptions: PaymentFrequency[] = [
  'monthly',
  'bimonthly',
  'quarterly',
  'quadrimonthly',
  'semi_annually',
  'annually',
]

// Keep the per-lease cadence override in localData.settings so it is emitted and
// sent to the backend (merged over the tenant/platform default there).
function syncPaymentProfile() {
  localData.value.settings = {
    ...(localData.value.settings || {}),
    payment_profile: {
      basis: billingBasis.value,
      frequency: paymentFrequency.value,
      due_day: localData.value.paymentDay || 1,
    },
  }
  localData.value.paymentFrequency = paymentFrequency.value
}

// ── Agency commission override (optional) ──────────────────────────────────
// Off by default = the lease inherits the engagement's commission (resolved by
// the backend; the whole point of the override is to deviate from it). When on,
// the value travels in commissionOverride and the backend writes a lease-scope
// commission rule applied to this lease's future rent.
const commissionOverrideOn = ref<boolean>(!!localData.value.commissionOverride)
const commissionType = ref<'percent' | 'fixed'>(
  localData.value.commissionOverride?.type || 'percent',
)
const commissionValue = ref<number>(
  localData.value.commissionOverride?.type === 'fixed'
    ? localData.value.commissionOverride?.amount || 0
    : localData.value.commissionOverride?.ratePercent || 0,
)
function syncCommission() {
  if (commissionOverrideOn.value && commissionValue.value > 0) {
    localData.value.commissionOverride =
      commissionType.value === 'fixed'
        ? { type: 'fixed', amount: commissionValue.value }
        : { type: 'percent', ratePercent: commissionValue.value }
  } else {
    localData.value.commissionOverride = undefined
  }
}

// Legalization is residential-only and only below 500,000 — if the rent is
// raised past the cap while legalization is selected, fall back to registration
// (matches the backend/config rule; the option is also disabled in the select).
watch(
  () => localData.value.rentAmount,
  (rent) => {
    if ((rent || 0) >= 500000 && localData.value.compositionChoice === 'legalisation') {
      localData.value.compositionChoice = 'enregistrement'
    }
  },
)

function onDepositInput() {
  depositDirty.value = true
}

function recomputeDeposit() {
  if (depositDirty.value) return
  const rent = localData.value.rentAmount || 0
  localData.value.securityDeposit = Math.max(0, Math.round((depositMonths.value || 0) * rent))
}

watch(
  () => localData.value.rentAmount,
  () => recomputeDeposit(),
)
watch([billingBasis, paymentFrequency], () => syncPaymentProfile())
watch(
  () => localData.value.paymentDay,
  () => syncPaymentProfile(),
)

// Property and unit data
const properties = ref<any[]>([])
const units = ref<any[]>([])
const isLoadingProperties = ref(false)
const isLoadingUnits = ref(false)

// Property search state
const propertySearch = ref('')
const showPropertyDropdown = ref(false)

// Computed
const selectedProperty = computed(() => {
  return properties.value.find((p) => p.id === localData.value.propertyId)
})

const isMultiUnitProperty = computed(() => {
  return selectedProperty.value?.is_multi_unit === true
})

const availableUnits = computed(() => {
  // Show all units - for editing, the current unit may be occupied
  // Also include vacant/available units for new leases
  return units.value.filter(
    (u) => u.status === 'vacant' || u.status === 'available' || u.id === localData.value.unitId, // Always include the currently selected unit
  )
})

const selectedUnitDisplayName = computed(() => {
  const unit = units.value.find((u) => u.id === localData.value.unitId)
  return unit ? unit.unit_number || unit.name || 'Unit' : 'Single unit'
})

const leaseDurationMonths = computed(() => {
  if (!localData.value.startDate || !localData.value.endDate) return 0
  const start = new Date(localData.value.startDate)
  const end = new Date(localData.value.endDate)
  const months =
    (end.getFullYear() - start.getFullYear()) * 12 + (end.getMonth() - start.getMonth())
  return Math.max(0, months)
})

// Filtered properties based on search
const filteredProperties = computed(() => {
  const search = propertySearch.value.toLowerCase().trim()

  // If no search and no selection, show first 15 properties
  if (!search && !localData.value.propertyId) {
    return properties.value.slice(0, 15)
  }

  // If no search but has selection, show selected + first 14
  if (!search) {
    const selected = properties.value.find((p) => p.id === localData.value.propertyId)
    const others = properties.value.filter((p) => p.id !== localData.value.propertyId).slice(0, 14)
    return selected ? [selected, ...others] : others
  }

  // Filter by search term across multiple fields
  return properties.value
    .filter((p) => {
      const title = (p.title || p.name || '').toLowerCase()
      const code = (p.propertyCode || '').toLowerCase()
      const city = (p.city || '').toLowerCase()
      const address = (p.address || '').toLowerCase()
      const owner = (p.ownerName || '').toLowerCase()
      const type = (p.type || '').toLowerCase()

      return (
        title.includes(search) ||
        code.includes(search) ||
        city.includes(search) ||
        address.includes(search) ||
        owner.includes(search) ||
        type.includes(search)
      )
    })
    .slice(0, 20) // Limit results for performance
})

// Methods
async function loadProperties() {
  isLoadingProperties.value = true
  try {
    // Fetch properties and owners in parallel for better performance
    const [propertiesResponse, ownersResponse] = await Promise.all([
      // has_active_engagement=rental hides properties without an active rental
      // engagement, which the backend rejects at lease creation with
      // ErrNoActiveRentalEngagement.
      // has_available_unit=true hides properties with no unit currently in
      // 'available' status, which would dead-end the wizard's unit picker.
      propertyApi.getProperties({
        limit: 200,
        has_active_engagement: 'rental',
        has_available_unit: true,
      } as any),
      ownerService.getOwners({ limit: 200 }),
    ])

    // Build owner lookup map for efficient name resolution
    const ownerMap = new Map<string, string>()
    for (const owner of ownersResponse.owners || []) {
      const displayName =
        owner.company_name ||
        owner.companyName ||
        [owner.first_name || owner.firstName, owner.last_name || owner.lastName]
          .filter(Boolean)
          .join(' ') ||
        'Unknown Owner'
      ownerMap.set(owner.id, displayName)
    }

    // Enrich properties with owner names
    const enrichedProperties = (propertiesResponse.properties || []).map((prop) => ({
      ...prop,
      ownerName: ownerMap.get(prop.ownerId) || ownerMap.get(prop.owner_id) || null,
    }))

    properties.value = enrichedProperties
    console.log('Loaded properties:', properties.value.length, 'with owner enrichment')
  } catch (error) {
    console.error('Failed to load properties:', error)
  } finally {
    isLoadingProperties.value = false
  }
}

async function loadUnits(propertyId: string) {
  if (!propertyId) {
    units.value = []
    return
  }

  isLoadingUnits.value = true
  try {
    // Use apiClient which handles auth automatically
    const client = createApiClient()
    const response = await client.get(`/properties/${propertyId}/units`)
    const data = handleApiResponse(response)
    units.value = data.units || []
  } catch (error) {
    console.error('Failed to load units:', error)
  } finally {
    isLoadingUnits.value = false
  }
}

function handlePropertyChange() {
  localData.value.unitId = ''
  validateField('propertyId')
  if (localData.value.propertyId) {
    loadUnits(localData.value.propertyId)
  } else {
    units.value = []
  }
}

function selectProperty(property: any) {
  localData.value.propertyId = property.id
  propertySearch.value = property.title || property.name || 'Unnamed Property'
  showPropertyDropdown.value = false
  handlePropertyChange()
}

function clearProperty() {
  localData.value.propertyId = ''
  propertySearch.value = ''
  localData.value.unitId = ''
  units.value = []
  showPropertyDropdown.value = false
  validateField('propertyId')
}

function getPropertyIcon(type: string): string {
  const icons: Record<string, string> = {
    apartment: '🏢',
    house: '🏠',
    villa: '🏡',
    commercial: '🏪',
    office: '🏛️',
    land: '🌍',
    warehouse: '🏭',
    retail: '🛒',
  }
  return icons[type?.toLowerCase()] || '🏠'
}

function validateField(field: string) {
  // Emit update to trigger parent validation, include display names for review step
  emit('update:modelValue', {
    ...localData.value,
    _propertyName: propertySearch.value,
    _unitName: selectedUnitDisplayName.value,
  })
}

function updateDuration() {
  // Duration is computed automatically
}

// Single-call handlers for the inline @change/@click events. Kept as methods
// (not inline multi-statement template expressions) so prettier can't reformat
// them into an invalid two-statement expression that fails template compilation.
function onDateChange(field: string) {
  validateField(field)
  updateDuration()
}

function resetDepositAuto() {
  depositDirty.value = false
  recomputeDeposit()
}

function setCommissionType(type: 'percent' | 'fixed') {
  commissionType.value = type
  syncCommission()
}

function validate(): boolean {
  let isValid = true

  if (!localData.value.propertyId) isValid = false
  if (!localData.value.unitId) isValid = false // Unit is always required
  if (!localData.value.type) isValid = false
  if (!localData.value.status) isValid = false // Status is required
  if (!localData.value.startDate) isValid = false
  if (!localData.value.endDate) isValid = false
  if (!localData.value.rentAmount || localData.value.rentAmount <= 0) isValid = false

  if (localData.value.startDate && localData.value.endDate) {
    const start = new Date(localData.value.startDate)
    const end = new Date(localData.value.endDate)
    if (end <= start) isValid = false
  }

  emit('valid', isValid)
  return isValid
}

// Flag to prevent recursive updates
const isUpdatingFromParent = ref(false)

// Watch for changes and emit (skip if updating from parent to prevent recursion)
watch(
  localData,
  (newVal) => {
    if (isUpdatingFromParent.value) return
    emit('update:modelValue', {
      ...newVal,
      _propertyName: propertySearch.value,
      _unitName: selectedUnitDisplayName.value,
    })
    validate()
  },
  { deep: true },
)

// Watch for external modelValue changes (e.g., when loading lease data for edit)
watch(
  () => props.modelValue,
  (newVal) => {
    if (!newVal) return

    // Prevent recursive updates
    isUpdatingFromParent.value = true

    const oldPropertyId = localData.value.propertyId
    const hasNewPropertyId = newVal.propertyId && newVal.propertyId !== oldPropertyId

    // Update local data with new values
    localData.value = { ...localData.value, ...newVal }

    // In create mode only: load units if propertyId changed
    if (!props.isEditMode && hasNewPropertyId && properties.value.length > 0) {
      loadUnits(newVal.propertyId!)
    }

    // Reset flag after a tick to allow future local changes to emit
    nextTick(() => {
      isUpdatingFromParent.value = false
    })
  },
  { deep: true, immediate: true },
)

// Watch for propertyId changes in localData to load units (CREATE mode only)
watch(
  () => localData.value.propertyId,
  (newPropertyId, oldPropertyId) => {
    // Skip in edit mode - we don't need to load units since fields are read-only
    if (props.isEditMode) return
    if (newPropertyId && newPropertyId !== oldPropertyId) {
      loadUnits(newPropertyId)
    }
  },
)

// Click outside handler for property dropdown
function handleClickOutside(event: MouseEvent) {
  const target = event.target as HTMLElement
  if (!target.closest('.lease-basic-info-form')) {
    showPropertyDropdown.value = false
  }
}

// Lifecycle
onMounted(async () => {
  // Sync initial data from parent
  if (props.modelValue) {
    localData.value = { ...localData.value, ...props.modelValue }
  }

  // Add click outside listener
  document.addEventListener('click', handleClickOutside)

  // In edit mode: skip API calls - property/unit are read-only and displayed via props
  if (props.isEditMode) {
    // Just validate the form with the loaded data
    validate()
    return
  }

  // Seed cadence / mode / deposit multiplier from the agency lease-defaults.
  // Non-fatal: fall back to the CIV norms already set above on any error.
  try {
    const defaults = await leaseDefaultsApi.get()
    const pp = defaults?.paymentProfile
    if (pp) {
      if (!localData.value.settings?.payment_profile?.basis && pp.basis) {
        billingBasis.value = pp.basis as BillingBasis
      }
      if (!localData.value.settings?.payment_profile?.frequency && pp.frequency) {
        paymentFrequency.value = pp.frequency as PaymentFrequency
      }
      const months = pp.firstPayment?.depositMonths
      if (typeof months === 'number' && months >= 0) depositMonths.value = months
    }
  } catch {
    // keep defaults
  }
  syncPaymentProfile()
  recomputeDeposit()

  // In create mode: load properties and units for selection
  await loadProperties()

  // Initialize property search field if a property is pre-selected
  if (localData.value.propertyId) {
    const selectedProp = properties.value.find((p) => p.id === localData.value.propertyId)
    if (selectedProp) {
      propertySearch.value = selectedProp.title || selectedProp.name || ''
    }
    await loadUnits(localData.value.propertyId)
  }
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})

// Expose validate method
defineExpose({ validate })
</script>

<style scoped>
.label {
  @apply block text-sm font-medium text-gray-700 mb-1;
}

.input {
  @apply block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm;
}

.input-error {
  @apply border-red-300 focus:border-red-500 focus:ring-red-500;
}

.card {
  @apply bg-white rounded-lg shadow;
}
</style>
