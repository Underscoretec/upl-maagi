<template>
  <Teleport to="body">
    <div
      v-if="show"
      class="fixed inset-0 z-50 overflow-y-auto"
      aria-labelledby="modal-title"
      role="dialog"
      aria-modal="true"
    >
      <div class="flex items-end justify-center min-h-screen pt-4 px-4 pb-20 text-center sm:block sm:p-0">
        <!-- Backdrop -->
        <div
          class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity"
          @click="handleClose"
        ></div>

        <span class="hidden sm:inline-block sm:align-middle sm:h-screen">&#8203;</span>

        <!-- Modal Panel -->
        <div
          class="inline-block align-bottom bg-white rounded-lg text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-2xl sm:w-full"
        >
          <!-- Header -->
          <div class="bg-blue-600 px-6 py-4">
            <div class="flex items-center justify-between">
              <h3 class="text-lg font-semibold text-white">
                {{ isEditMode ? $t('maintenance.agency.contractor.edit') : $t('maintenance.agency.contractor.add') }}
              </h3>
              <button
                @click="handleClose"
                class="text-white hover:text-blue-100 focus:outline-none"
              >
                <XMarkIcon class="h-6 w-6" />
              </button>
            </div>
          </div>

          <!-- Form -->
          <form @submit.prevent="handleSubmit" class="px-6 py-4 max-h-[70vh] overflow-y-auto">
            <!-- Basic Information -->
            <div class="mb-6">
              <h4 class="text-sm font-semibold text-gray-900 mb-3 flex items-center">
                <UserIcon class="h-4 w-4 mr-2 text-gray-500" />
                {{ $t('common.basicInfo') || 'Basic Information' }}
              </h4>
              <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div>
                  <label class="block text-sm font-medium text-gray-700 mb-1">
                    {{ $t('common.name') }} <span class="text-red-500">*</span>
                  </label>
                  <input
                    v-model="form.name"
                    type="text"
                    required
                    class="w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                    :placeholder="$t('maintenance.agency.contractor.namePlaceholder') || 'John Smith'"
                  />
                </div>
                <div>
                  <label class="block text-sm font-medium text-gray-700 mb-1">
                    {{ $t('common.company') }} <span class="text-red-500">*</span>
                  </label>
                  <input
                    v-model="form.company"
                    type="text"
                    required
                    class="w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                    :placeholder="$t('maintenance.agency.contractor.companyPlaceholder') || 'ABC Services Inc.'"
                  />
                </div>
                <div>
                  <label class="block text-sm font-medium text-gray-700 mb-1">
                    {{ $t('maintenance.agency.contractor.businessType') }} <span class="text-red-500">*</span>
                  </label>
                  <select
                    v-model="form.businessType"
                    required
                    class="w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                  >
                    <option value="">{{ $t('common.select') }}</option>
                    <option value="individual">{{ $t('maintenance.agency.contractor.businessTypes.individual') }}</option>
                    <option value="corporation">{{ $t('maintenance.agency.contractor.businessTypes.corporation') }}</option>
                  </select>
                </div>
                <div>
                  <label class="block text-sm font-medium text-gray-700 mb-1">
                    {{ $t('common.email') }}
                  </label>
                  <input
                    v-model="form.email"
                    type="email"
                    class="w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                    placeholder="contractor@example.com"
                  />
                </div>
                <div>
                  <label for="contractor-phone" class="block text-sm font-medium text-gray-700 mb-1">
                    {{ $t('common.phone') }} <span class="text-red-500">*</span>
                  </label>
                  <PhoneInput
                    id="contractor-phone"
                    v-model="form.phone"
                    required
                    @update:valid="phoneValid = $event"
                  />
                </div>
                <div class="md:col-span-2">
                  <label class="block text-sm font-medium text-gray-700 mb-1">
                    {{ $t('common.address') }}
                  </label>
                  <input
                    v-model="form.address"
                    type="text"
                    class="w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                    :placeholder="$t('common.addressPlaceholder') || '123 Main St, City, State 12345'"
                  />
                </div>
              </div>
            </div>

            <!-- Specialties -->
            <div class="mb-6">
              <h4 class="text-sm font-semibold text-gray-900 mb-3 flex items-center">
                <WrenchScrewdriverIcon class="h-4 w-4 mr-2 text-gray-500" />
                {{ $t('maintenance.agency.contractor.specialties') || 'Specialties' }} <span class="text-red-500 ml-1">*</span>
              </h4>
              <div class="flex flex-wrap gap-2">
                <label
                  v-for="specialty in availableSpecialties"
                  :key="specialty"
                  class="inline-flex items-center px-3 py-1.5 rounded-full cursor-pointer transition-colors"
                  :class="form.specialties.includes(specialty)
                    ? 'bg-blue-100 text-blue-800 ring-2 ring-blue-500'
                    : 'bg-gray-100 text-gray-700 hover:bg-gray-200'"
                >
                  <input
                    type="checkbox"
                    :value="specialty"
                    v-model="form.specialties"
                    class="sr-only"
                  />
                  <span class="text-sm">{{ $t(`maintenance.${specialty}`) }}</span>
                </label>
              </div>
              <p v-if="form.specialties.length === 0" class="mt-1 text-sm text-red-500">
                {{ $t('common.validation.selectAtLeastOne') || 'Please select at least one specialty' }}
              </p>
            </div>

            <!-- Availability -->
            <div class="mb-6">
              <h4 class="text-sm font-semibold text-gray-900 mb-3 flex items-center">
                <CalendarIcon class="h-4 w-4 mr-2 text-gray-500" />
                {{ $t('maintenance.agency.contractor.availability') || 'Availability' }}
              </h4>
              <div class="flex flex-wrap gap-2 mb-3">
                <label
                  v-for="(label, day) in daysOfWeek"
                  :key="day"
                  class="inline-flex items-center px-3 py-1.5 rounded cursor-pointer transition-colors"
                  :class="form.availability[day as keyof typeof form.availability]
                    ? 'bg-green-100 text-green-800'
                    : 'bg-gray-100 text-gray-500'"
                >
                  <input
                    type="checkbox"
                    v-model="form.availability[day as keyof typeof form.availability]"
                    class="sr-only"
                  />
                  <span class="text-sm font-medium">{{ label }}</span>
                </label>
              </div>
              <div class="grid grid-cols-2 gap-4">
                <div>
                  <label class="block text-sm font-medium text-gray-700 mb-1">
                    {{ $t('common.startTime') || 'Start Time' }}
                  </label>
                  <input
                    v-model="form.availability.startTime"
                    type="time"
                    class="w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                  />
                </div>
                <div>
                  <label class="block text-sm font-medium text-gray-700 mb-1">
                    {{ $t('common.endTime') || 'End Time' }}
                  </label>
                  <input
                    v-model="form.availability.endTime"
                    type="time"
                    class="w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                  />
                </div>
              </div>
              <div class="mt-3">
                <label class="inline-flex items-center">
                  <input
                    v-model="form.emergencyAvailable"
                    type="checkbox"
                    class="rounded border-gray-300 text-red-600 focus:ring-red-500"
                  />
                  <span class="ml-2 text-sm text-gray-700">
                    {{ $t('maintenance.agency.contractor.emergencyAvailable') || 'Available for 24/7 emergency calls' }}
                  </span>
                </label>
              </div>
            </div>

            <!-- Insurance -->
            <div class="mb-6">
              <h4 class="text-sm font-semibold text-gray-900 mb-3 flex items-center">
                <ShieldCheckIcon class="h-4 w-4 mr-2 text-gray-500" />
                {{ $t('maintenance.agency.contractor.insurance') || 'Insurance' }}
              </h4>
              <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div>
                  <label class="inline-flex items-center">
                    <input
                      v-model="form.insuranceInfo.hasLiabilityInsurance"
                      type="checkbox"
                      class="rounded border-gray-300 text-blue-600 focus:ring-blue-500"
                    />
                    <span class="ml-2 text-sm text-gray-700">{{ $t('maintenance.agency.contractor.liabilityInsurance') || 'Has Liability Insurance' }}</span>
                  </label>
                </div>
                <div>
                  <label class="inline-flex items-center">
                    <input
                      v-model="form.insuranceInfo.hasWorkerCompensation"
                      type="checkbox"
                      class="rounded border-gray-300 text-blue-600 focus:ring-blue-500"
                    />
                    <span class="ml-2 text-sm text-gray-700">{{ $t('maintenance.agency.contractor.workersComp') || "Has Worker's Compensation" }}</span>
                  </label>
                </div>
                <div v-if="form.insuranceInfo.hasLiabilityInsurance">
                  <label class="block text-sm font-medium text-gray-700 mb-1">
                    {{ $t('maintenance.agency.contractor.liabilityAmount') || 'Liability Amount' }}
                  </label>
                  <div class="relative">
                    <span class="absolute left-3 top-1/2 -translate-y-1/2 text-gray-500">$</span>
                    <input
                      v-model.number="form.insuranceInfo.liabilityAmount"
                      type="number"
                      min="0"
                      class="w-full pl-7 rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                      placeholder="1000000"
                    />
                  </div>
                </div>
                <div v-if="form.insuranceInfo.hasLiabilityInsurance || form.insuranceInfo.hasWorkerCompensation">
                  <label class="block text-sm font-medium text-gray-700 mb-1">
                    {{ $t('maintenance.agency.contractor.insuranceCompany') || 'Insurance Company' }}
                  </label>
                  <input
                    v-model="form.insuranceInfo.insuranceCompany"
                    type="text"
                    class="w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                    placeholder="ABC Insurance Co."
                  />
                </div>
              </div>
            </div>

            <!-- Notes -->
            <div class="mb-6">
              <label class="block text-sm font-medium text-gray-700 mb-1">
                {{ $t('common.notes') || 'Notes' }}
              </label>
              <textarea
                v-model="form.notes"
                rows="3"
                class="w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                :placeholder="$t('maintenance.agency.contractor.notesPlaceholder') || 'Additional notes about the contractor...'"
              ></textarea>
            </div>
          </form>

          <!-- Footer -->
          <div class="bg-gray-50 px-6 py-4 flex justify-end space-x-3">
            <button
              type="button"
              @click="handleClose"
              class="px-4 py-2 border border-gray-300 rounded-md text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
            >
              {{ $t('common.cancel') }}
            </button>
            <button
              type="button"
              @click="handleSubmit"
              :disabled="!isValid || saving"
              class="px-4 py-2 border border-transparent rounded-md text-sm font-medium text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <span v-if="saving" class="flex items-center">
                <svg class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24">
                  <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                  <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                </svg>
                {{ $t('common.saving') || 'Saving...' }}
              </span>
              <span v-else>
                {{ isEditMode ? $t('common.save') : $t('common.create') }}
              </span>
            </button>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import PhoneInput from '@/shared/components/PhoneInput.vue'
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { Contractor, MaintenanceCategory, CreateContractorRequest, UpdateContractorRequest } from '@/types/maintenance'
import {
  XMarkIcon,
  UserIcon,
  WrenchScrewdriverIcon,
  CalendarIcon,
  ShieldCheckIcon
} from '@heroicons/vue/24/outline'

const { t } = useI18n()

const props = defineProps<{
  show: boolean
  contractor?: Contractor | null
}>()

const emit = defineEmits<{
  close: []
  save: [data: CreateContractorRequest | UpdateContractorRequest]
}>()

const saving = ref(false)

const isEditMode = computed(() => !!props.contractor)

const availableSpecialties: MaintenanceCategory[] = [
  'plumbing',
  'electrical',
  'hvac',
  'appliance',
  'carpentry',
  'painting',
  'flooring',
  'roofing',
  'landscaping',
  'security',
  'cleaning',
  'general',
  'emergency'
]

const daysOfWeek = computed(() => ({
  monday: t('common.daysOfWeek.mon'),
  tuesday: t('common.daysOfWeek.tue'),
  wednesday: t('common.daysOfWeek.wed'),
  thursday: t('common.daysOfWeek.thu'),
  friday: t('common.daysOfWeek.fri'),
  saturday: t('common.daysOfWeek.sat'),
  sunday: t('common.daysOfWeek.sun')
}))

const defaultForm = () => ({
  name: '',
  company: '',
  businessType: '' as '' | 'individual' | 'corporation',
  email: '',
  phone: '',
  address: '',
  specialties: [] as MaintenanceCategory[],
  emergencyAvailable: false,
  rates: {
    hourlyRate: 0,
    emergencyRate: 0,
    minimumCharge: 0,
    travelFee: 0,
    materialMarkup: 0
  },
  availability: {
    monday: true,
    tuesday: true,
    wednesday: true,
    thursday: true,
    friday: true,
    saturday: false,
    sunday: false,
    startTime: '08:00',
    endTime: '17:00',
    timeZone: 'America/New_York',
    blackoutDates: [] as string[]
  },
  insuranceInfo: {
    hasLiabilityInsurance: false,
    liabilityAmount: 0,
    hasWorkerCompensation: false,
    policyNumber: '',
    expiryDate: '',
    insuranceCompany: ''
  },
  paymentTerms: '',
  notes: ''
})

const form = ref(defaultForm())

// Watch for contractor changes to populate form in edit mode
watch(() => props.contractor, (newContractor) => {
  if (newContractor) {
    // Convert address object to string if needed
    let addressStr = ''
    if (newContractor.address) {
      if (typeof newContractor.address === 'string') {
        addressStr = newContractor.address
      } else if (typeof newContractor.address === 'object') {
        const addr = newContractor.address
        addressStr = [addr.street, addr.city, addr.state, addr.zip_code, addr.country]
          .filter(Boolean)
          .join(', ')
      }
    }

    form.value = {
      name: newContractor.name || newContractor.contactName || '',
      company: newContractor.company || newContractor.companyName || '',
      businessType: (newContractor.businessType || 'individual') as any,
      email: newContractor.email || '',
      phone: newContractor.phone || '',
      address: addressStr,
      specialties: [...(newContractor.specialties || [])],
      emergencyAvailable: newContractor.emergencyAvailable || false,
      rates: {
        hourlyRate: newContractor.rates?.hourlyRate || 0,
        emergencyRate: newContractor.rates?.emergencyRate || 0,
        minimumCharge: newContractor.rates?.minimumCharge || 0,
        travelFee: newContractor.rates?.travelFee || 0,
        materialMarkup: newContractor.rates?.materialMarkup || 0
      },
      availability: {
        monday: newContractor.availability?.monday ?? true,
        tuesday: newContractor.availability?.tuesday ?? true,
        wednesday: newContractor.availability?.wednesday ?? true,
        thursday: newContractor.availability?.thursday ?? true,
        friday: newContractor.availability?.friday ?? true,
        saturday: newContractor.availability?.saturday ?? false,
        sunday: newContractor.availability?.sunday ?? false,
        startTime: newContractor.availability?.startTime || '08:00',
        endTime: newContractor.availability?.endTime || '17:00',
        timeZone: newContractor.availability?.timeZone || 'America/New_York',
        blackoutDates: [...(newContractor.availability?.blackoutDates || [])]
      },
      insuranceInfo: {
        hasLiabilityInsurance: newContractor.insuranceInfo?.hasLiabilityInsurance || false,
        liabilityAmount: newContractor.insuranceInfo?.liabilityAmount || 0,
        hasWorkerCompensation: newContractor.insuranceInfo?.hasWorkerCompensation || false,
        policyNumber: newContractor.insuranceInfo?.policyNumber || '',
        expiryDate: newContractor.insuranceInfo?.expiryDate || '',
        insuranceCompany: newContractor.insuranceInfo?.insuranceCompany || ''
      },
      paymentTerms: newContractor.paymentTerms || '',
      notes: newContractor.notes || ''
    }
  } else {
    form.value = defaultForm()
  }
}, { immediate: true })

// Watch for modal close to reset form
watch(() => props.show, (isShown) => {
  if (!isShown) {
    form.value = defaultForm()
  }
})

// PhoneInput reports whether the number fits the chosen country.
const phoneValid = ref(true)

const isValid = computed(() => {
  return (
    form.value.name.trim() !== '' &&
    form.value.company.trim() !== '' &&
    form.value.businessType !== '' &&
    form.value.phone.trim() !== '' &&
    phoneValid.value &&
    form.value.specialties.length > 0
  )
})

function handleClose() {
  if (!saving.value) {
    emit('close')
  }
}

async function handleSubmit() {
  if (!isValid.value || saving.value) return

  saving.value = true
  try {
    // Transform field names to match backend expectations
    // Convert address string to object if provided
    let addressObj = undefined
    if (form.value.address && typeof form.value.address === 'string' && form.value.address.trim()) {
      addressObj = {
        street: form.value.address.trim(),
        city: '',
        state: '',
        zip_code: '',
        country: 'Senegal'
      }
    } else if (typeof form.value.address === 'object') {
      addressObj = form.value.address
    }

    const data: CreateContractorRequest | UpdateContractorRequest = {
      // Backend field names (snake_case)
      company_name: form.value.company,
      contact_name: form.value.name,
      business_type: form.value.businessType,
      email: form.value.email,
      phone: form.value.phone,
      // Keep frontend field names for backward compatibility
      name: form.value.name,
      company: form.value.company,
      businessType: form.value.businessType,
      address: addressObj,
      specialties: form.value.specialties,
      emergencyAvailable: form.value.emergencyAvailable,
      rates: form.value.rates,
      availability: form.value.availability,
      insuranceInfo: form.value.insuranceInfo,
      paymentTerms: form.value.paymentTerms || undefined,
      notes: form.value.notes || undefined
    } as any

    emit('save', data)
  } finally {
    saving.value = false
  }
}
</script>
