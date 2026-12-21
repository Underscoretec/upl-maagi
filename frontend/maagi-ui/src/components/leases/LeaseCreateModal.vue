<template>
  <TransitionRoot appear :show="isOpen" as="template">
    <Dialog as="div" class="relative z-50" @close="handleClose">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-black/30 backdrop-blur-sm" />
      </TransitionChild>

      <div class="fixed inset-0 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4">
          <TransitionChild
            as="template"
            enter="ease-out duration-300"
            enter-from="opacity-0 scale-95"
            enter-to="opacity-100 scale-100"
            leave="ease-in duration-200"
            leave-from="opacity-100 scale-100"
            leave-to="opacity-0 scale-95"
          >
            <DialogPanel class="w-full max-w-4xl transform overflow-hidden rounded-xl bg-white shadow-2xl transition-all">
              <!-- Header -->
              <div class="flex items-center justify-between px-6 py-4 border-b border-gray-200 bg-gray-50">
                <div>
                  <DialogTitle class="text-lg font-semibold text-gray-900">
                    {{ $t('leases.createLease') }}
                  </DialogTitle>
                  <p class="text-sm text-gray-500 mt-1">
                    {{ $t('leases.createLeaseDescription') }}
                  </p>
                </div>
                <button
                  type="button"
                  class="rounded-md p-2 text-gray-400 hover:text-gray-500 hover:bg-gray-100 transition-colors"
                  @click="handleClose"
                >
                  <XMarkIcon class="h-5 w-5" />
                </button>
              </div>

              <!-- Form Content -->
              <form @submit.prevent="handleSubmit" class="p-6 space-y-6 max-h-[70vh] overflow-y-auto">
                <!-- Step Indicator -->
                <div class="flex items-center justify-center space-x-4 mb-6">
                  <button
                    v-for="(step, index) in steps"
                    :key="step.id"
                    type="button"
                    @click="currentStep = index"
                    :class="[
                      'flex items-center space-x-2 px-4 py-2 rounded-lg text-sm font-medium transition-colors',
                      currentStep === index
                        ? 'bg-blue-100 text-blue-700'
                        : currentStep > index
                        ? 'bg-green-100 text-green-700'
                        : 'bg-gray-100 text-gray-500'
                    ]"
                  >
                    <span
                      :class="[
                        'w-6 h-6 rounded-full flex items-center justify-center text-xs',
                        currentStep === index
                          ? 'bg-blue-600 text-white'
                          : currentStep > index
                          ? 'bg-green-600 text-white'
                          : 'bg-gray-300 text-gray-600'
                      ]"
                    >
                      {{ index + 1 }}
                    </span>
                    <span>{{ step.label }}</span>
                  </button>
                </div>

                <!-- Step: Basic Information -->
                <div v-show="steps[currentStep]?.id === 'basic'" class="space-y-4">
                  <h3 class="text-base font-medium text-gray-900 mb-4">{{ $t('leases.basicInformation') }}</h3>

                  <!-- Property Info (readonly) -->
                  <div v-if="property" class="bg-gray-50 rounded-lg p-4">
                    <div class="flex items-start gap-3">
                      <HomeIcon class="h-5 w-5 text-gray-400 mt-0.5" />
                      <div>
                        <p class="text-sm font-medium text-gray-500">{{ $t('leases.propertyLabel') }}</p>
                        <p class="text-base text-gray-900">{{ property.title }}</p>
                        <p class="text-sm text-gray-500">{{ property.address }}</p>
                        <span v-if="isMultiUnit" class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-blue-100 text-blue-800 mt-1">
                          Multi-Unit Property
                        </span>
                      </div>
                    </div>
                  </div>

                  <!-- Lease Period -->
                  <div class="grid grid-cols-2 gap-4">
                    <div>
                      <label class="block text-sm font-medium text-gray-700 mb-1">
                        {{ $t('leases.startDate') }} <span class="text-red-500">*</span>
                      </label>
                      <input
                        type="date"
                        v-model="form.startDate"
                        class="w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500"
                        required
                      />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-gray-700 mb-1">
                        {{ $t('leases.endDate') }} <span class="text-red-500">*</span>
                      </label>
                      <input
                        type="date"
                        v-model="form.endDate"
                        class="w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500"
                        required
                      />
                    </div>
                  </div>

                  <!-- Payment Day -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">
                      {{ $t('leases.paymentDay') }} <span class="text-red-500">*</span>
                    </label>
                    <select
                      v-model.number="form.paymentDay"
                      class="w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500"
                      required
                    >
                      <option v-for="day in 28" :key="day" :value="day">
                        {{ getOrdinal(day) }} {{ $t('leases.ofEachMonth') }}
                      </option>
                    </select>
                  </div>
                </div>

                <!-- Step: Unit Selection (Multi-Unit Only) -->
                <div v-show="steps[currentStep]?.id === 'unit'" class="space-y-4">
                  <h3 class="text-base font-medium text-gray-900 mb-2">{{ $t('leases.selectUnit') }}</h3>
                  <p class="text-sm text-gray-500 mb-4">Select the unit for this lease. Only available units are shown.</p>

                  <!-- Unit Grid -->
                  <div v-if="availableUnitsForLease.length > 0" class="grid grid-cols-2 gap-3">
                    <button
                      v-for="unit in availableUnitsForLease"
                      :key="unit.id"
                      type="button"
                      @click="selectUnit(unit)"
                      :class="[
                        'p-4 rounded-lg border-2 text-left transition-all',
                        form.unitId === unit.id
                          ? 'border-blue-500 bg-blue-50 ring-2 ring-blue-200'
                          : 'border-gray-200 hover:border-gray-300 hover:bg-gray-50'
                      ]"
                    >
                      <div class="flex justify-between items-start">
                        <div>
                          <p class="font-semibold text-gray-900">{{ unit.unitNumber }}</p>
                          <p class="text-sm text-gray-500 capitalize">{{ unit.unitType }}</p>
                        </div>
                        <span class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-green-100 text-green-800">
                          Available
                        </span>
                      </div>
                      <div class="mt-2 grid grid-cols-3 gap-2 text-sm text-gray-600">
                        <div v-if="unit.floor">Floor {{ unit.floor }}</div>
                        <div>{{ unit.bedrooms }} bed</div>
                        <div>{{ unit.bathrooms }} bath</div>
                      </div>
                      <div v-if="unit.marketRent?.amount || unit.rentAmount" class="mt-2 text-sm font-medium text-blue-600">
                        {{ (unit.marketRent?.amount || unit.rentAmount)?.toLocaleString() }} {{ unit.marketRent?.currency || unit.currency || currency }}/mo
                      </div>
                    </button>
                  </div>

                  <!-- No Units Available -->
                  <div v-else class="text-center py-8 bg-gray-50 rounded-lg">
                    <HomeIcon class="mx-auto h-12 w-12 text-gray-400" />
                    <p class="mt-2 text-sm text-gray-500">No available units for this property.</p>
                    <p class="text-xs text-gray-400">All units may be currently rented or under maintenance.</p>
                  </div>
                </div>

                <!-- Step: Renter Selection -->
                <div v-show="steps[currentStep]?.id === 'renters'" class="space-y-4">
                  <h3 class="text-base font-medium text-gray-900 mb-4">{{ $t('leases.renters') }}</h3>

                  <!-- Primary Renter -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">
                      Primary Renter <span class="text-red-500">*</span>
                    </label>
                    <select
                      v-model="form.renterId"
                      class="w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500"
                      required
                    >
                      <option value="">Select a renter...</option>
                      <option v-for="renter in renters" :key="renter.id" :value="renter.id">
                        {{ titledPartyName(renter, t) }} ({{ renter.email }})
                      </option>
                    </select>
                    <p class="mt-1 text-xs text-gray-500">The primary renter is the main responsible party for this lease.</p>
                  </div>

                  <!-- Additional Parties Section -->
                  <div class="border-t border-gray-200 pt-4 mt-4">
                    <div class="flex items-center justify-between mb-3">
                      <div class="flex items-center gap-2">
                        <UserGroupIcon class="h-5 w-5 text-gray-400" />
                        <span class="text-sm font-medium text-gray-700">Additional Parties</span>
                      </div>
                      <button
                        type="button"
                        @click="showAddPartyForm = !showAddPartyForm"
                        class="inline-flex items-center px-3 py-1.5 text-sm font-medium text-blue-600 bg-blue-50 rounded-md hover:bg-blue-100"
                      >
                        <UserPlusIcon class="h-4 w-4 mr-1" />
                        Add Party
                      </button>
                    </div>

                    <!-- Add Party Form -->
                    <div v-if="showAddPartyForm" class="bg-gray-50 rounded-lg p-4 mb-3 space-y-3">
                      <div class="grid grid-cols-2 gap-3">
                        <div>
                          <label class="block text-xs font-medium text-gray-700 mb-1">Person</label>
                          <select v-model="newParty.renterId" class="w-full rounded-md border-gray-300 text-sm">
                            <option value="">Select...</option>
                            <option
                              v-for="renter in renters.filter(r => r.id !== form.renterId && !form.parties.find(p => p.renterId === r.id))"
                              :key="renter.id"
                              :value="renter.id"
                            >
                              {{ titledPartyName(renter, t) }}
                            </option>
                          </select>
                        </div>
                        <div>
                          <label class="block text-xs font-medium text-gray-700 mb-1">Role</label>
                          <select v-model="newParty.role" class="w-full rounded-md border-gray-300 text-sm">
                            <option v-for="role in partyRoleOptions" :key="role.value" :value="role.value">
                              {{ role.label }}
                            </option>
                          </select>
                        </div>
                      </div>
                      <div class="flex items-center gap-4">
                        <label class="flex items-center gap-2 text-sm">
                          <input type="checkbox" v-model="newParty.isFinanciallyResponsible" class="rounded border-gray-300" />
                          Financially responsible
                        </label>
                        <label class="flex items-center gap-2 text-sm">
                          <input type="checkbox" v-model="newParty.isOccupant" class="rounded border-gray-300" />
                          Will occupy unit
                        </label>
                      </div>
                      <div class="flex justify-end gap-2">
                        <button type="button" @click="showAddPartyForm = false" class="px-3 py-1.5 text-sm text-gray-600 hover:text-gray-800">
                          Cancel
                        </button>
                        <button type="button" @click="addParty" :disabled="!newParty.renterId" class="px-3 py-1.5 text-sm font-medium text-white bg-blue-600 rounded-md hover:bg-blue-700 disabled:opacity-50">
                          Add
                        </button>
                      </div>
                    </div>

                    <!-- Party List -->
                    <div v-if="form.parties.length > 0" class="space-y-2">
                      <div
                        v-for="(party, index) in form.parties"
                        :key="index"
                        class="flex items-center justify-between p-3 bg-white border border-gray-200 rounded-lg"
                      >
                        <div class="flex items-center gap-3">
                          <div>
                            <p class="text-sm font-medium text-gray-900">{{ getPartyRenterName(party.renterId) }}</p>
                            <div class="flex items-center gap-2 mt-1">
                              <span :class="['px-2 py-0.5 rounded text-xs font-medium', getRoleBadgeClass(party.role)]">
                                {{ party.role.replace('_', ' ') }}
                              </span>
                              <span v-if="party.isFinanciallyResponsible" class="text-xs text-gray-500">Financial</span>
                              <span v-if="party.isOccupant" class="text-xs text-gray-500">Occupant</span>
                            </div>
                          </div>
                        </div>
                        <button type="button" @click="removeParty(index)" class="p-1 text-gray-400 hover:text-red-500">
                          <TrashIcon class="h-4 w-4" />
                        </button>
                      </div>
                    </div>
                    <p v-else class="text-sm text-gray-500 italic">No additional parties added.</p>
                  </div>

                  <!-- Portal Invite Option -->
                  <div class="border-t border-gray-200 pt-4 mt-4">
                    <label class="flex items-center gap-3">
                      <input type="checkbox" v-model="form.sendPortalInvite" class="rounded border-gray-300 text-blue-600" />
                      <div>
                        <span class="text-sm font-medium text-gray-700">Send portal invite on activation</span>
                        <p class="text-xs text-gray-500">Renters will receive an email to access their portal.</p>
                      </div>
                    </label>
                  </div>
                </div>

                <!-- Step: Additional Fees -->
                <div v-show="steps[currentStep]?.id === 'fees'" class="space-y-4">
                  <h3 class="text-base font-medium text-gray-900 mb-4">{{ $t('leases.fees.title') }}</h3>

                  <!-- Rent & Deposit -->
                  <div class="grid grid-cols-2 gap-4 mb-4">
                    <div>
                      <label class="block text-sm font-medium text-gray-700 mb-1">
                        {{ $t('leases.rentAmount') }} <span class="text-red-500">*</span>
                      </label>
                      <div class="relative">
                        <input
                          type="number"
                          v-model.number="form.rentAmount"
                          class="w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 pr-16"
                          min="0"
                          required
                        />
                        <span class="absolute right-3 top-1/2 -translate-y-1/2 text-gray-500 text-sm">
                          {{ currency }}
                        </span>
                      </div>
                      <p v-if="selectedUnit?.marketRent?.amount" class="text-xs text-gray-500 mt-1">
                        Market rent: {{ selectedUnit.marketRent.amount.toLocaleString() }} {{ selectedUnit.marketRent.currency }}
                      </p>
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-gray-700 mb-1">
                        {{ $t('leases.securityDeposit') }} <span class="text-red-500">*</span>
                      </label>
                      <div class="relative">
                        <input
                          type="number"
                          v-model.number="form.securityDeposit"
                          class="w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 pr-16"
                          min="0"
                          required
                        />
                        <span class="absolute right-3 top-1/2 -translate-y-1/2 text-gray-500 text-sm">
                          {{ currency }}
                        </span>
                      </div>
                    </div>
                  </div>

                  <p class="text-sm text-gray-500 mb-4">{{ $t('leases.feesDescription') }}</p>

                  <LeaseFeeManager
                    v-model="form.fees"
                    :currency="currency"
                  />
                </div>

                <!-- Step: Summary -->
                <div v-show="steps[currentStep]?.id === 'summary'" class="space-y-4">
                  <h3 class="text-base font-medium text-gray-900 mb-4">{{ $t('leases.summary') }}</h3>

                  <!-- Lease Summary -->
                  <div class="bg-gray-50 rounded-lg p-4 space-y-3">
                    <div class="flex justify-between">
                      <span class="text-gray-600">{{ $t('leases.propertyLabel') }}</span>
                      <span class="font-medium">{{ property?.title }}</span>
                    </div>
                    <div v-if="selectedUnit" class="flex justify-between">
                      <span class="text-gray-600">Unit</span>
                      <span class="font-medium">{{ selectedUnit.unitNumber }} ({{ selectedUnit.unitType }})</span>
                    </div>
                    <div class="flex justify-between">
                      <span class="text-gray-600">Primary Renter</span>
                      <span class="font-medium">{{ selectedRenterName }}</span>
                    </div>
                    <div v-if="form.parties.length > 0" class="flex justify-between">
                      <span class="text-gray-600">Additional Parties</span>
                      <span class="font-medium">{{ form.parties.length }} added</span>
                    </div>
                    <div class="flex justify-between">
                      <span class="text-gray-600">{{ $t('leases.leasePeriod') }}</span>
                      <span class="font-medium">{{ form.startDate }} - {{ form.endDate }}</span>
                    </div>
                    <div class="flex justify-between">
                      <span class="text-gray-600">{{ $t('leases.paymentDay') }}</span>
                      <span class="font-medium">{{ getOrdinal(form.paymentDay) }} {{ $t('leases.ofEachMonth') }}</span>
                    </div>
                    <div v-if="form.sendPortalInvite" class="flex justify-between">
                      <span class="text-gray-600">Portal Invite</span>
                      <span class="font-medium text-green-600">Will be sent on activation</span>
                    </div>
                  </div>

                  <!-- Fee Summary -->
                  <LeaseFeeSummary
                    :monthly-rent="form.rentAmount"
                    :security-deposit="form.securityDeposit"
                    :security-deposit-refundable="true"
                    :fees="form.fees"
                    :currency="currency"
                  />
                </div>
              </form>

              <!-- Footer -->
              <div class="flex items-center justify-between px-6 py-4 border-t border-gray-200 bg-gray-50">
                <button
                  v-if="currentStep > 0"
                  type="button"
                  class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50 transition-colors"
                  @click="previousStep"
                >
                  {{ $t('common.previous') }}
                </button>
                <div v-else></div>

                <div class="flex space-x-3">
                  <button
                    type="button"
                    class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50 transition-colors"
                    @click="handleClose"
                  >
                    {{ $t('common.cancel') }}
                  </button>

                  <button
                    v-if="currentStep < steps.length - 1"
                    type="button"
                    class="px-4 py-2 text-sm font-medium text-white bg-blue-600 rounded-md hover:bg-blue-700 transition-colors"
                    @click="nextStep"
                  >
                    {{ $t('common.next') }}
                  </button>

                  <button
                    v-else
                    type="button"
                    class="px-4 py-2 text-sm font-medium text-white bg-blue-600 rounded-md hover:bg-blue-700 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
                    :disabled="isSubmitting"
                    @click="handleSubmit"
                  >
                    <span v-if="isSubmitting" class="flex items-center">
                      <svg class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                      </svg>
                      {{ $t('common.creating') }}
                    </span>
                    <span v-else>{{ $t('leases.createLease') }}</span>
                  </button>
                </div>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup lang="ts">
import { titledPartyName } from '@/utils/partyName'
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { getDefaultCurrency } from '@/utils/currency'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionRoot,
  TransitionChild
} from '@headlessui/vue'
import { XMarkIcon, UserPlusIcon, TrashIcon } from '@heroicons/vue/24/outline'
import { HomeIcon, UserGroupIcon } from '@heroicons/vue/24/solid'
import LeaseFeeManager from './LeaseFeeManager.vue'
import LeaseFeeSummary from './LeaseFeeSummary.vue'
import type { Property, Unit } from '@/types/property'
import type { RentalFees, CreateLeaseRequest, LeaseType, AddLeasePartyRequest, PartyRole } from '@/types/lease'

// Renter interface (the person renting - NOT multi-tenancy tenant)
interface Renter {
  id: string
  name: string
  email: string
  phone?: string
}

interface Props {
  isOpen: boolean
  property?: Property | null
  availableUnits?: Unit[]        // Units for multi-unit properties
  availableRenters?: Renter[]    // Available renters to select
  availableTenants?: Renter[]    // @deprecated Alias for availableRenters
  currency?: string
}

const props = withDefaults(defineProps<Props>(), {
  isOpen: false,
  property: null,
  availableUnits: () => [],
  availableRenters: () => [],
  availableTenants: () => [],
  currency: getDefaultCurrency()
})

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'submit', data: CreateLeaseRequest): void
  (e: 'loadUnits', propertyId: string): void  // Request to load units for a property
}>()

const { t } = useI18n()

// State
const currentStep = ref(0)
const isSubmitting = ref(false)
const showAddPartyForm = ref(false)

// Computed: Check if property is multi-unit
const isMultiUnit = computed(() => props.property?.isMultiUnit === true)

// Computed: Available renters (prefer new prop, fallback to legacy)
const renters = computed(() =>
  props.availableRenters.length > 0 ? props.availableRenters : props.availableTenants
)

// Computed: Available units (only available ones)
const availableUnitsForLease = computed(() =>
  props.availableUnits.filter(u => u.status === 'available')
)

// Dynamic steps based on property type
const steps = computed(() => {
  const baseSteps = [
    { id: 'basic', label: t('leases.basicInformation') },
    { id: 'renters', label: t('leases.renters') },
    { id: 'fees', label: t('leases.fees.title') },
    { id: 'summary', label: t('leases.summary') }
  ]

  // Insert unit selection step for multi-unit properties
  if (isMultiUnit.value) {
    baseSteps.splice(1, 0, { id: 'unit', label: t('leases.selectUnit') })
  }

  return baseSteps
})

// Party role options
const partyRoleOptions: { value: PartyRole; label: string; description: string }[] = [
  { value: 'co_renter', label: 'Co-Renter', description: 'Joint tenant with equal responsibility' },
  { value: 'occupant', label: 'Occupant', description: 'Lives there but not financially responsible' },
  { value: 'guarantor', label: 'Guarantor', description: 'Financial guarantor (doesn\'t live there)' },
  { value: 'cosigner', label: 'Co-Signer', description: 'Co-signs but doesn\'t live there' }
]

// Form data - enhanced for unit-centric model
const form = ref({
  unitId: '' as string,              // Selected unit (for multi-unit)
  renterId: '',                       // Primary renter ID
  tenantId: '',                       // @deprecated - kept for backward compatibility
  landlordId: '',                     // Landlord reference
  parties: [] as AddLeasePartyRequest[],  // Additional parties
  sendPortalInvite: false,            // Send portal invite on activation
  startDate: '',
  endDate: '',
  rentAmount: 0,
  securityDeposit: 0,
  paymentDay: 1,
  fees: {
    oneTimeFees: [],
    recurringFees: []
  } as RentalFees
})

// New party form
const newParty = ref({
  renterId: '',
  role: 'co_renter' as PartyRole,
  isFinanciallyResponsible: true,
  isOccupant: true
})

// Computed: Selected unit details
const selectedUnit = computed(() =>
  props.availableUnits.find(u => u.id === form.value.unitId)
)

// Computed: Selected renter name
const selectedRenterName = computed(() => {
  const renter = renters.value.find(r => r.id === form.value.renterId)
  return (renter && titledPartyName(renter, t)) || t('common.notSelected')
})

// Legacy: Also compute tenant name for backward compatibility
const selectedTenantName = computed(() => selectedRenterName.value)

// Methods
function getOrdinal(n: number): string {
  const suffixes = ['th', 'st', 'nd', 'rd']
  const v = n % 100
  return n + (suffixes[(v - 20) % 10] || suffixes[v] || suffixes[0])
}

function nextStep() {
  if (currentStep.value < steps.value.length - 1) {
    currentStep.value++
  }
}

function previousStep() {
  if (currentStep.value > 0) {
    currentStep.value--
  }
}

function handleClose() {
  if (!isSubmitting.value) {
    emit('close')
    resetForm()
  }
}

function resetForm() {
  currentStep.value = 0
  showAddPartyForm.value = false
  form.value = {
    unitId: '',
    renterId: '',
    tenantId: '',
    landlordId: '',
    parties: [],
    sendPortalInvite: false,
    startDate: '',
    endDate: '',
    rentAmount: 0,
    securityDeposit: 0,
    paymentDay: 1,
    fees: {
      oneTimeFees: [],
      recurringFees: []
    }
  }
  newParty.value = {
    renterId: '',
    role: 'co_renter',
    isFinanciallyResponsible: true,
    isOccupant: true
  }
}

// Party management
function addParty() {
  if (!newParty.value.renterId) return

  form.value.parties.push({
    renterId: newParty.value.renterId,
    role: newParty.value.role,
    isFinanciallyResponsible: newParty.value.isFinanciallyResponsible,
    isOccupant: newParty.value.isOccupant
  })

  // Reset new party form
  newParty.value = {
    renterId: '',
    role: 'co_renter',
    isFinanciallyResponsible: true,
    isOccupant: true
  }
  showAddPartyForm.value = false
}

function removeParty(index: number) {
  form.value.parties.splice(index, 1)
}

function getPartyRenterName(renterId: string): string {
  const renter = renters.value.find(r => r.id === renterId)
  return renter?.name || 'Unknown'
}

function getRoleBadgeClass(role: PartyRole): string {
  const classes: Record<PartyRole, string> = {
    'primary_renter': 'bg-blue-100 text-blue-800',
    'co_renter': 'bg-green-100 text-green-800',
    'occupant': 'bg-gray-100 text-gray-800',
    'guarantor': 'bg-purple-100 text-purple-800',
    'cosigner': 'bg-yellow-100 text-yellow-800',
    'authorized_agent': 'bg-orange-100 text-orange-800'
  }
  return classes[role] || 'bg-gray-100 text-gray-800'
}

// Unit selection handler
function selectUnit(unit: Unit) {
  form.value.unitId = unit.id

  // Pre-fill rent from unit's market rent
  if (unit.marketRent?.amount) {
    form.value.rentAmount = unit.marketRent.amount
  } else if (unit.rentAmount) {
    form.value.rentAmount = unit.rentAmount
  }
}

async function handleSubmit() {
  if (isSubmitting.value) return

  isSubmitting.value = true

  try {
    const leaseData: CreateLeaseRequest = {
      propertyId: props.property?.id || '',
      unitId: isMultiUnit.value ? form.value.unitId : undefined,
      renterId: form.value.renterId,
      landlordId: form.value.landlordId || undefined,
      tenantId: form.value.renterId, // Backward compatibility
      parties: form.value.parties.length > 0 ? form.value.parties : undefined,
      sendPortalInvite: form.value.sendPortalInvite,
      startDate: form.value.startDate,
      endDate: form.value.endDate,
      rentAmount: form.value.rentAmount,
      securityDeposit: form.value.securityDeposit,
      paymentDay: form.value.paymentDay,
      type: 'fixed_term' as LeaseType,
      terms: {
        duration: 12,
        autoRenewal: false,
        noticePeriod: 30,
        utilities: { included: [], tenantResponsible: [] },
        maintenance: { landlordResponsible: [], tenantResponsible: [] },
        pets: { allowed: false },
        subletting: { allowed: false, requiresApproval: true }
      },
      fees: form.value.fees
    }

    emit('submit', leaseData)
  } finally {
    isSubmitting.value = false
  }
}

// Reset form when modal opens
watch(() => props.isOpen, (isOpen) => {
  if (isOpen) {
    // Pre-fill landlord from property owner if available
    if (props.property?.ownerId) {
      form.value.landlordId = props.property.ownerId
    }

    // For single-unit properties, pre-fill rent from property
    if (!isMultiUnit.value && props.property?.price) {
      form.value.rentAmount = props.property.price
    }

    // Request units for multi-unit properties
    if (isMultiUnit.value && props.property?.id) {
      emit('loadUnits', props.property.id)
    }
  }
})
</script>
