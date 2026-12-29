<template>
  <div class="min-h-screen bg-gray-50">
    <div class="container mx-auto px-4 py-8">
      <!-- Header -->
      <div class="mb-8">
        <div class="flex items-center space-x-4">
          <router-link
            :to="{ name: 'renters' }"
            class="text-gray-400 hover:text-gray-600"
          >
            <ArrowLeftIcon class="h-6 w-6" />
          </router-link>
          <div>
            <h1 class="text-3xl font-bold text-gray-900">{{ $t('renters.create.title') }}</h1>
            <p class="mt-2 text-gray-600">{{ $t('renters.create.subtitle') }}</p>
          </div>
        </div>
      </div>

      <!-- Deprecation notice — renters are now added inline via the unified
           New Lease workflow. This standalone form still works (backend
           POST /renters is Sunset 2027-03-15) but is no longer the primary path. -->
      <div class="mb-8 rounded-lg border border-amber-200 bg-amber-50 p-4">
        <div class="flex items-start justify-between gap-4 flex-wrap">
          <div class="flex items-start gap-3">
            <InformationCircleIcon class="h-5 w-5 text-amber-500 mt-0.5 flex-shrink-0" aria-hidden="true" />
            <div>
              <p class="text-sm font-medium text-amber-900">{{ $t('renters.create.deprecationTitle') }}</p>
              <p class="mt-0.5 text-sm text-amber-700">{{ $t('renters.create.deprecationBody') }}</p>
            </div>
          </div>
          <router-link
            :to="{ name: 'leases-create' }"
            class="shrink-0 inline-flex items-center rounded-md bg-amber-600 px-3 py-2 text-sm font-medium text-white hover:bg-amber-700"
          >
            {{ $t('renters.create.deprecationCta') }}
          </router-link>
        </div>
      </div>

      <!-- Form -->
      <form @submit.prevent="handleSubmit" class="space-y-6">
        <!-- Renter Type Selection -->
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
            {{ isNaturalPersonCategory(formData.renter_type) ? $t('renters.create.personalInfo') : $t('renters.create.organizationInfo') }}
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
                  <label class="block text-sm font-medium text-gray-700 mb-1">{{ $t('renters.create.firstName') }} *</label>
                  <input
                    v-model="formData.first_name"
                    type="text"
                    required
                    class="input"
                    :placeholder="$t('renters.create.enterFirstName')"
                  />
                </div>
              </div>
              <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">{{ $t('renters.create.lastName') }} *</label>
                <input
                  v-model="formData.last_name"
                  type="text"
                  required
                  class="input"
                  :placeholder="$t('renters.create.enterLastName')"
                />
              </div>
              <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">{{ $t('renters.create.dateOfBirth') }}</label>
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
                  :placeholder="getCompanyNameLabel"
                />
              </div>
              <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">{{ $t('renters.create.registrationNumber') }}</label>
                <input
                  v-model="formData.registration_number"
                  type="text"
                  class="input"
                  :placeholder="$t('renters.create.registrationNumberPlaceholder')"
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
                  <label class="block text-sm font-medium text-gray-700 mb-1">{{ $t('renters.create.contactPersonName') }}</label>
                  <input
                    v-model="formData.contact_person_name"
                    type="text"
                    class="input"
                    :placeholder="$t('renters.create.contactPersonPlaceholder')"
                  />
                </div>
              </div>
            </template>
          </div>
        </div>

        <!-- Contact Information -->
        <div class="card p-6">
          <h3 class="text-lg font-medium text-gray-900 mb-4">{{ $t('renters.create.contactInfo') }}</h3>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">{{ $t('renters.create.phoneNumber') }} *</label>
              <PhoneInput v-model="formData.phone" required />
              <p class="mt-1 text-xs text-gray-500">{{ $t('renters.create.phoneHelp') }}</p>
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">{{ $t('renters.create.secondaryPhone') }}</label>
              <PhoneInput v-model="formData.secondary_phone" />
            </div>
            <div v-if="asksPostalAddress" class="md:col-span-2" data-testid="renter-postal-address">
              <PostalAddressInput v-model="formData.postal_address" />
            </div>
            <div class="md:col-span-2">
              <label class="block text-sm font-medium text-gray-700 mb-1">{{ $t('renters.create.email') }}</label>
              <input
                v-model="formData.email"
                type="email"
                class="input"
                :placeholder="$t('renters.create.emailPlaceholder')"
              />
              <p class="mt-1 text-xs text-gray-500">{{ $t('renters.create.emailHelp') }}</p>
            </div>
          </div>
        </div>

        <!-- Identity Documents (for individuals) -->
        <div v-if="isNaturalPersonCategory(formData.renter_type)" class="card p-6">
          <h3 class="text-lg font-medium text-gray-900 mb-4">{{ $t('renters.create.identityDocuments') }}</h3>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">{{ $t('renters.create.idType') }}</label>
              <select v-model="formData.id_type" class="input">
                <option value="">{{ $t('renters.create.selectIdType') }}</option>
                <option value="national_id">{{ $t('renters.create.idTypes.nationalId') }}</option>
                <option value="passport">{{ $t('renters.create.idTypes.passport') }}</option>
                <option value="driver_license">{{ $t('renters.create.idTypes.driverLicense') }}</option>
                <option value="voter_card">{{ $t('renters.create.idTypes.voterCard') }}</option>
                <option value="other">{{ $t('renters.create.idTypes.other') }}</option>
              </select>
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">{{ $t('renters.create.idNumber') }}</label>
              <input
                v-model="formData.id_number"
                type="text"
                class="input"
                :placeholder="$t('renters.create.enterIdNumber')"
              />
            </div>
          </div>
        </div>

        <!-- Employment Information (for individuals) -->
        <div v-if="isNaturalPersonCategory(formData.renter_type)" class="card p-6">
          <h3 class="text-lg font-medium text-gray-900 mb-4">{{ $t('renters.create.employmentInfo') }}</h3>

          <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">{{ $t('renters.create.employerName') }}</label>
              <input
                v-model="formData.employer_name"
                type="text"
                class="input"
                :placeholder="$t('renters.create.employerPlaceholder')"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">{{ $t('renters.create.jobTitle') }}</label>
              <input
                v-model="formData.job_title"
                type="text"
                class="input"
                :placeholder="$t('renters.create.jobTitlePlaceholder')"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">{{ $t('renters.create.monthlyIncome') }}</label>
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
          <h3 class="text-lg font-medium text-gray-900 mb-4">{{ $t('renters.create.emergencyContact') }}</h3>

          <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">{{ $t('renters.create.contactName') }}</label>
              <input
                v-model="formData.emergency_contact_name"
                type="text"
                class="input"
                :placeholder="$t('renters.create.contactNamePlaceholder')"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">{{ $t('renters.create.contactPhone') }}</label>
              <PhoneInput v-model="formData.emergency_contact_phone" />
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">{{ $t('renters.create.relationship') }}</label>
              <select v-model="formData.emergency_contact_relationship" class="input">
                <option value="">{{ $t('renters.create.selectRelationship') }}</option>
                <option value="spouse">{{ $t('renters.create.relationships.spouse') }}</option>
                <option value="parent">{{ $t('renters.create.relationships.parent') }}</option>
                <option value="sibling">{{ $t('renters.create.relationships.sibling') }}</option>
                <option value="child">{{ $t('renters.create.relationships.child') }}</option>
                <option value="friend">{{ $t('renters.create.relationships.friend') }}</option>
                <option value="colleague">{{ $t('renters.create.relationships.colleague') }}</option>
                <option value="other">{{ $t('renters.create.relationships.other') }}</option>
              </select>
            </div>
          </div>
        </div>

        <!-- Error Message -->
        <div v-if="error" class="bg-red-50 border border-red-200 rounded-md p-4">
          <div class="flex">
            <ExclamationTriangleIcon class="h-5 w-5 text-red-400" />
            <div class="ml-3">
              <h3 class="text-sm font-medium text-red-800">{{ $t('renters.create.errors.title') }}</h3>
              <p class="mt-1 text-sm text-red-700">{{ error }}</p>
            </div>
          </div>
        </div>

        <!-- Form Actions -->
        <div class="flex justify-end space-x-4">
          <router-link
            :to="{ name: 'renters' }"
            class="btn-secondary"
          >
            {{ $t('renters.create.cancel') }}
          </router-link>
          <button
            type="submit"
            :disabled="isSubmitting"
            class="btn-primary"
          >
            <span v-if="isSubmitting">{{ $t('renters.create.submitting') }}</span>
            <span v-else>{{ $t('renters.create.submit') }}</span>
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
import { salutationForCreate } from '@/utils/salutation'
import PartyCategorySelect from '@/shared/components/PartyCategorySelect.vue'
import LegalFormSelect from '@/shared/components/LegalFormSelect.vue'
import TaxNumberInput from '@/shared/components/TaxNumberInput.vue'
import { normalizeTaxNumber, useTaxNumberField } from '@/composables/useTaxNumberField'
import { apiErrorMessage } from '@/utils/apiErrorMessage'
import { isNaturalPersonCategory, normalizePartyCategory } from '@/utils/partyCategory'
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  ArrowLeftIcon,
  ExclamationTriangleIcon,
  InformationCircleIcon
} from '@heroicons/vue/24/outline'
import { renterService } from '@/services/renterService'
import { getDefaultCurrency } from '@/utils/currency'

const router = useRouter()
const { t } = useI18n()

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
  emergency_contact_relationship: ''
})

const taxNumberField = useTaxNumberField()
const { asks: asksPostal } = usePostalAddressSchema()
const asksPostalAddress = computed(() => asksPostal('renter', !isNaturalPersonCategory(formData.value.renter_type)))
// Never for a private individual; every other category (sole proprietors included) may carry one.
const showTaxNumber = computed(() => normalizePartyCategory(formData.value.renter_type) !== 'individual')

const isSubmitting = ref(false)
const error = ref<string | null>(null)

const getCompanyNameLabel = computed(() => {
  switch (normalizePartyCategory(formData.value.renter_type)) {
    case 'company': return t('renters.create.companyName')
    case 'nonprofit': return t('renters.create.associationName')
    case 'public_body': return t('renters.create.governmentEntityName')
    default: return t('renters.create.organizationName')
  }
})

async function handleSubmit() {
  error.value = null
  isSubmitting.value = true

  try {
    // Validate required fields
    if (isNaturalPersonCategory(formData.value.renter_type)) {
      if (!formData.value.first_name || !formData.value.last_name) {
        throw new Error(t('renters.create.errors.individualNameRequired'))
      }
    } else {
      if (!formData.value.company_name) {
        throw new Error(t('renters.create.errors.organizationNameRequired'))
      }
    }

    if (!formData.value.phone) {
      throw new Error(t('renters.create.errors.phoneRequired'))
    }

    if (showTaxNumber.value && !taxNumberField.isValid(formData.value.tax_number)) {
      throw new Error(t('errors.api.invalid_tax_number'))
    }

    // Prepare data for submission
    const submitData: any = {
      renter_type: formData.value.renter_type,
      phone: formData.value.phone,
      status: 'active'
    }

    if (isNaturalPersonCategory(formData.value.renter_type)) {
      submitData.first_name = formData.value.first_name
      submitData.last_name = formData.value.last_name
      if (formData.value.salutation) submitData.salutation = salutationForCreate(formData.value.salutation)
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
      if (formData.value.legal_form) submitData.legal_form = formData.value.legal_form
      if (formData.value.registration_number) submitData.registration_number = formData.value.registration_number
      if (formData.value.contact_person_name) submitData.contact_person_name = formData.value.contact_person_name
      if (formData.value.salutation) submitData.salutation = salutationForCreate(formData.value.salutation)
    }

    if (showTaxNumber.value && formData.value.tax_number.trim()) {
      submitData.tax_number = normalizeTaxNumber(formData.value.tax_number)
    }

    // Optional fields for all types
    if (asksPostalAddress.value && formData.value.postal_address) {
      const wire = postalAddressToWire(formData.value.postal_address)
      if ('fields' in wire) submitData.postal_address = wire
    }
    if (formData.value.secondary_phone) submitData.secondary_phone = formData.value.secondary_phone
    if (formData.value.email) submitData.email = formData.value.email
    if (formData.value.emergency_contact_name) submitData.emergency_contact_name = formData.value.emergency_contact_name
    if (formData.value.emergency_contact_phone) submitData.emergency_contact_phone = formData.value.emergency_contact_phone
    if (formData.value.emergency_contact_relationship) submitData.emergency_contact_relationship = formData.value.emergency_contact_relationship

    const newRenter = await renterService.createRenter(submitData)
    router.push({ name: 'renters-detail', params: { id: newRenter.id } })
  } catch (err: any) {
    error.value = err?.code || err?.response?.data?.code
      ? apiErrorMessage(err, t, 'renters.create.errors.submitFailed')
      : err.message || t('renters.create.errors.submitFailed')
    console.error('Failed to create renter:', err)
  } finally {
    isSubmitting.value = false
  }
}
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
