<template>
  <div class="min-h-screen bg-gray-50">
    <div class="container mx-auto px-4 py-8">
      <!-- Header -->
      <div class="mb-8">
        <div class="flex items-center space-x-4">
          <router-link
            :to="{ name: 'renters-detail', params: { id: renterId } }"
            class="text-gray-400 hover:text-gray-600"
          >
            <ArrowLeftIcon class="h-6 w-6" />
          </router-link>
          <div>
            <h1 class="text-3xl font-bold text-gray-900">Edit Renter</h1>
            <p class="mt-2 text-gray-600">Update renter information</p>
          </div>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="isLoading" class="flex justify-center items-center py-12">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
      </div>

      <!-- Error State -->
      <div v-else-if="loadError" class="card p-6">
        <div class="text-center py-12">
          <ExclamationTriangleIcon class="mx-auto h-12 w-12 text-red-400" />
          <h3 class="mt-4 text-lg font-medium text-gray-900">Error Loading Renter</h3>
          <p class="mt-2 text-gray-500">{{ loadError }}</p>
          <div class="mt-6">
            <router-link :to="{ name: 'renters' }" class="btn-primary">
              Back to Renters
            </router-link>
          </div>
        </div>
      </div>

      <!-- Form -->
      <form v-else @submit.prevent="handleSubmit" class="space-y-6">
        <!-- Renter category -->
        <div class="card p-6">
          <h3 class="text-lg font-medium text-gray-900 mb-4">{{ $t('party_categories.label') }}</h3>
          <PartyCategorySelect
            v-model="formData.renter_type"
            role="renter"
            class="max-w-md"
            data-testid="renter-category-select"
          />
        </div>

        <!-- Personal/Company Information -->
        <div class="card p-6">
          <h3 class="text-lg font-medium text-gray-900 mb-4">
            {{ isNaturalPersonCategory(formData.renter_type) ? 'Personal Information' : 'Organization Information' }}
          </h3>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <!-- Individual Fields -->
            <template v-if="isNaturalPersonCategory(formData.renter_type)">
              <div class="flex gap-4">
                <div class="w-32 shrink-0">
                  <label for="renter-salutation" class="block text-sm font-medium text-gray-700 mb-1">{{ $t('salutation.label') }}</label>
                  <SalutationSelect id="renter-salutation" v-model="formData.salutation" class="input" data-testid="renter-salutation" />
                </div>
                <div class="min-w-0 flex-1">
                  <label class="block text-sm font-medium text-gray-700 mb-1">First Name *</label>
                  <input
                    v-model="formData.first_name"
                    type="text"
                    required
                    class="input"
                    placeholder="Enter first name"
                  />
                </div>
              </div>
              <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Last Name *</label>
                <input
                  v-model="formData.last_name"
                  type="text"
                  required
                  class="input"
                  placeholder="Enter last name"
                />
              </div>
              <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Date of Birth</label>
                <input
                  v-model="formData.date_of_birth"
                  type="date"
                  class="input"
                />
              </div>
            </template>

            <!-- Company Fields -->
            <template v-else>
              <div class="md:col-span-2">
                <label class="block text-sm font-medium text-gray-700 mb-1">{{ getCompanyNameLabel }} *</label>
                <input
                  v-model="formData.company_name"
                  type="text"
                  required
                  class="input"
                  :placeholder="`Enter ${getCompanyNameLabel.toLowerCase()}`"
                />
              </div>
              <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Registration Number</label>
                <input
                  v-model="formData.registration_number"
                  type="text"
                  class="input"
                  placeholder="Company registration / NINEA number"
                />
              </div>
              <div v-if="showTaxNumber" class="md:col-span-2">
                <TaxNumberInput id="renterTaxNumber" v-model="formData.tax_number" testid="renter-tax-number" />
              </div>
              <LegalFormSelect
                id="renterLegalForm"
                v-model="formData.legal_form"
                data-testid="renter-legal-form"
              />
              <div class="md:col-span-2 flex gap-4">
                <div class="w-32 shrink-0">
                  <label for="renter-contact-salutation" class="block text-sm font-medium text-gray-700 mb-1">{{ $t('salutation.label') }}</label>
                  <SalutationSelect id="renter-contact-salutation" v-model="formData.salutation" class="input" data-testid="renter-contact-salutation" />
                </div>
                <div class="flex-1">
                  <label class="block text-sm font-medium text-gray-700 mb-1">Contact Person Name</label>
                  <input
                    v-model="formData.contact_person_name"
                    type="text"
                    class="input"
                    placeholder="Name of primary contact"
                  />
                </div>
              </div>
            </template>
          </div>
        </div>

        <!-- Contact Information -->
        <div class="card p-6">
          <h3 class="text-lg font-medium text-gray-900 mb-4">Contact Information</h3>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">Phone Number *</label>
              <PhoneInput v-model="formData.phone" required />
              <p class="mt-1 text-xs text-gray-500">Primary contact number (Senegalese or international format)</p>
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">Secondary Phone</label>
              <PhoneInput v-model="formData.secondary_phone" />
            </div>
            <div v-if="asksPostalAddress" class="md:col-span-2" data-testid="renter-postal-address">
              <PostalAddressInput v-model="formData.postal_address" />
            </div>
            <div class="md:col-span-2">
              <label class="block text-sm font-medium text-gray-700 mb-1">Email</label>
              <input
                v-model="formData.email"
                type="email"
                class="input"
                placeholder="email@example.com"
              />
              <p class="mt-1 text-xs text-gray-500">Optional - used for notifications and lease linking</p>
            </div>
          </div>
        </div>

        <!-- Identity Documents (for individuals) -->
        <div v-if="isNaturalPersonCategory(formData.renter_type)" class="card p-6">
          <h3 class="text-lg font-medium text-gray-900 mb-4">Identity Documents</h3>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">ID Type</label>
              <select v-model="formData.id_type" class="input">
                <option value="">Select ID type</option>
                <option value="national_id">National ID (CNI)</option>
                <option value="passport">Passport</option>
                <option value="driver_license">Driver's License</option>
                <option value="voter_card">Voter Card</option>
                <option value="other">Other</option>
              </select>
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">ID Number</label>
              <input
                v-model="formData.id_number"
                type="text"
                class="input"
                placeholder="Enter ID number"
              />
            </div>
          </div>
        </div>

        <!-- Employment Information (for individuals) -->
        <div v-if="isNaturalPersonCategory(formData.renter_type)" class="card p-6">
          <h3 class="text-lg font-medium text-gray-900 mb-4">Employment Information</h3>

          <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">Employer Name</label>
              <input
                v-model="formData.employer_name"
                type="text"
                class="input"
                placeholder="Current employer"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">Job Title</label>
              <input
                v-model="formData.job_title"
                type="text"
                class="input"
                placeholder="Job title"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">Monthly Income (XOF)</label>
              <input
                v-model.number="formData.monthly_income"
                type="number"
                min="0"
                class="input"
                placeholder="500000"
              />
            </div>
          </div>
        </div>

        <!-- Emergency Contact -->
        <div class="card p-6">
          <h3 class="text-lg font-medium text-gray-900 mb-4">Emergency Contact</h3>

          <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">Contact Name</label>
              <input
                v-model="formData.emergency_contact_name"
                type="text"
                class="input"
                placeholder="Emergency contact name"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">Contact Phone</label>
              <PhoneInput v-model="formData.emergency_contact_phone" />
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">Relationship</label>
              <select v-model="formData.emergency_contact_relationship" class="input">
                <option value="">Select relationship</option>
                <option value="spouse">Spouse</option>
                <option value="parent">Parent</option>
                <option value="sibling">Sibling</option>
                <option value="child">Child</option>
                <option value="friend">Friend</option>
                <option value="colleague">Colleague</option>
                <option value="other">Other</option>
              </select>
            </div>
          </div>
        </div>

        <!-- Error Message -->
        <div v-if="submitError" class="bg-red-50 border border-red-200 rounded-md p-4">
          <div class="flex">
            <ExclamationTriangleIcon class="h-5 w-5 text-red-400" />
            <div class="ml-3">
              <h3 class="text-sm font-medium text-red-800">Error</h3>
              <p class="mt-1 text-sm text-red-700">{{ submitError }}</p>
            </div>
          </div>
        </div>

        <!-- Form Actions -->
        <div class="flex justify-end space-x-4">
          <router-link
            :to="{ name: 'renters-detail', params: { id: renterId } }"
            class="btn-secondary"
          >
            Cancel
          </router-link>
          <button
            type="submit"
            :disabled="isSubmitting"
            class="btn-primary"
            data-testid="save-button"
          >
            <span v-if="isSubmitting">Saving...</span>
            <span v-else>Save Changes</span>
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import PhoneInput from '@/shared/components/PhoneInput.vue'
import PostalAddressInput from '@/shared/components/PostalAddressInput.vue'
import { usePostalAddressSchema } from '@/composables/usePostalAddressSchema'
import { postalAddressFromWire, postalAddressToWire, type PostalAddress } from '@/utils/postalAddress'
import SalutationSelect from '@/components/common/SalutationSelect.vue'
import { salutationForUpdate, salutationFromApi } from '@/utils/salutation'
import PartyCategorySelect from '@/shared/components/PartyCategorySelect.vue'
import LegalFormSelect from '@/shared/components/LegalFormSelect.vue'
import TaxNumberInput from '@/shared/components/TaxNumberInput.vue'
import { normalizeTaxNumber, useTaxNumberField } from '@/composables/useTaxNumberField'
import { apiErrorMessage } from '@/utils/apiErrorMessage'
import { useI18n } from 'vue-i18n'
import { isNaturalPersonCategory, normalizePartyCategory } from '@/utils/partyCategory'
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  ArrowLeftIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'
import { renterService } from '@/services/renterService'
import { getDefaultCurrency } from '@/utils/currency'

const route = useRoute()
const router = useRouter()

const renterId = computed(() => route.params.id as string)

const formData = ref({
  renter_type: 'individual',
  legal_form: '',
  first_name: '',
  last_name: '',
  company_name: '',
  registration_number: '',
  tax_number: '',
  contact_person_name: '',
  salutation: '',
  phone: '',
  secondary_phone: '',
  postal_address: null as PostalAddress | null,
  email: '',
  date_of_birth: '',
  id_type: '',
  id_number: '',
  employer_name: '',
  job_title: '',
  monthly_income: null as number | null,
  income_currency: getDefaultCurrency(),
  emergency_contact_name: '',
  emergency_contact_phone: '',
  emergency_contact_relationship: '',
  status: 'active'
})

const { t } = useI18n()
const taxNumberField = useTaxNumberField()
const originalTaxNumber = ref('')
// Never for a private individual; every other category (sole proprietors included) may carry one.
const showTaxNumber = computed(() => normalizePartyCategory(formData.value.renter_type) !== 'individual')

const isLoading = ref(true)
const loadError = ref<string | null>(null)
const isSubmitting = ref(false)
const submitError = ref<string | null>(null)

const getCompanyNameLabel = computed(() => {
  switch (normalizePartyCategory(formData.value.renter_type)) {
    case 'company': return 'Company Name'
    case 'nonprofit': return 'Association Name'
    case 'public_body': return 'Government Entity Name'
    default: return 'Organization Name'
  }
})

const { asks: asksPostal } = usePostalAddressSchema()
const asksPostalAddress = computed(() => asksPostal('renter', !isNaturalPersonCategory(formData.value.renter_type)))

async function loadRenter() {
  if (!renterId.value) return

  isLoading.value = true
  loadError.value = null

  try {
    const renter = await renterService.getRenter(renterId.value)

    // Populate form with existing data
    formData.value = {
      renter_type: renter.renter_type || 'individual',
      legal_form: renter.legal_form || '',
      first_name: renter.first_name || '',
      last_name: renter.last_name || '',
      company_name: renter.company_name || '',
      registration_number: renter.registration_number || '',
      tax_number: renter.tax_number || '',
      contact_person_name: renter.contact_person_name || '',
      salutation: salutationFromApi(renter.salutation),
      phone: renter.phone || '',
      secondary_phone: renter.secondary_phone || '',
      postal_address: postalAddressFromWire((renter as any).postal_address),
      email: renter.email || '',
      date_of_birth: renter.date_of_birth ? renter.date_of_birth.split('T')[0] : '',
      id_type: renter.id_type || '',
      id_number: renter.id_number || '',
      employer_name: renter.employer_name || '',
      job_title: renter.job_title || '',
      monthly_income: renter.monthly_income || null,
      income_currency: renter.income_currency || getDefaultCurrency(),
      emergency_contact_name: renter.emergency_contact_name || '',
      emergency_contact_phone: renter.emergency_contact_phone || '',
      emergency_contact_relationship: renter.emergency_contact_relationship || '',
      status: renter.status || 'active'
    }
    originalTaxNumber.value = renter.tax_number || ''
  } catch (err: any) {
    loadError.value = err.message || 'Failed to load renter'
    console.error('Failed to load renter:', err)
  } finally {
    isLoading.value = false
  }
}

async function handleSubmit() {
  submitError.value = null
  isSubmitting.value = true

  try {
    // Validate required fields
    if (isNaturalPersonCategory(formData.value.renter_type)) {
      if (!formData.value.first_name || !formData.value.last_name) {
        throw new Error('First name and last name are required for individual renters')
      }
    } else {
      if (!formData.value.company_name) {
        throw new Error('Organization name is required')
      }
    }

    if (!formData.value.phone) {
      throw new Error('Phone number is required')
    }

    if (showTaxNumber.value && !taxNumberField.isValid(formData.value.tax_number)) {
      throw new Error(t('errors.api.invalid_tax_number'))
    }

    // Prepare data for submission
    const submitData: any = {
      renter_type: formData.value.renter_type,
      phone: formData.value.phone,
      status: formData.value.status
    }

    if (isNaturalPersonCategory(formData.value.renter_type)) {
      submitData.first_name = formData.value.first_name
      submitData.legal_form = ''
      submitData.last_name = formData.value.last_name
      submitData.salutation = salutationForUpdate(formData.value.salutation)
      if (formData.value.date_of_birth) submitData.date_of_birth = formData.value.date_of_birth + 'T00:00:00Z'
      if (formData.value.id_type) submitData.id_type = formData.value.id_type
      if (formData.value.id_number) submitData.id_number = formData.value.id_number
      if (formData.value.employer_name) submitData.employer_name = formData.value.employer_name
      if (formData.value.job_title) submitData.job_title = formData.value.job_title
      if (formData.value.monthly_income) {
        submitData.monthly_income = formData.value.monthly_income
        submitData.income_currency = formData.value.income_currency
      }
    } else {
      submitData.company_name = formData.value.company_name
      submitData.legal_form = formData.value.legal_form || ''
      if (formData.value.registration_number) submitData.registration_number = formData.value.registration_number
      if (formData.value.contact_person_name) submitData.contact_person_name = formData.value.contact_person_name
      submitData.salutation = salutationForUpdate(formData.value.salutation)
    }

    // Tax number: omitted = unchanged, "" = cleared
    if (showTaxNumber.value) {
      const typed = normalizeTaxNumber(formData.value.tax_number)
      if (typed !== originalTaxNumber.value) submitData.tax_number = typed
    }

    // Optional fields for all types
    // {} clears the postal address
    if (asksPostalAddress.value) submitData.postal_address = postalAddressToWire(formData.value.postal_address)
    if (formData.value.secondary_phone) submitData.secondary_phone = formData.value.secondary_phone
    if (formData.value.email) submitData.email = formData.value.email
    if (formData.value.emergency_contact_name) submitData.emergency_contact_name = formData.value.emergency_contact_name
    if (formData.value.emergency_contact_phone) submitData.emergency_contact_phone = formData.value.emergency_contact_phone
    if (formData.value.emergency_contact_relationship) submitData.emergency_contact_relationship = formData.value.emergency_contact_relationship

    await renterService.updateRenter(renterId.value, submitData)
    router.push({ name: 'renters-detail', params: { id: renterId.value } })
  } catch (err: any) {
    submitError.value = err?.code || err?.response?.data?.code
      ? apiErrorMessage(err, t, 'renters.create.errors.submitFailed')
      : err.message || 'Failed to update renter'
    console.error('Failed to update renter:', err)
  } finally {
    isSubmitting.value = false
  }
}

onMounted(() => {
  loadRenter()
})
</script>

<style scoped>
.input {
  @apply block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm;
}

.btn-primary {
  @apply inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed;
}

.btn-secondary {
  @apply inline-flex items-center px-4 py-2 border border-gray-300 text-sm font-medium rounded-md shadow-sm text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500;
}

.card {
  @apply bg-white rounded-lg shadow;
}
</style>
