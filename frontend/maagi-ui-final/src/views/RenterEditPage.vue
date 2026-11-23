<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import {
  X,
  User,
  Briefcase,
  PlusCircle,
} from 'lucide-vue-next'
import { renterApi } from '@/services/renterApi'
import { Sheet } from '@/components/ui/sheet'
import type { Renter, UpdateRenterInput, RenterAddress } from '@/types/renter'
import PageHeader from '@/components/ui/PageHeader.vue'
import FormFixedFooter from '@/components/ui/FormFixedFooter.vue'
import RequiredField from '@/components/ui/RequiredField.vue'
import Input from '@/components/ui/input/Input.vue'
import { useToast } from '@/composables/useToast'
import { normalizePhoneNumber } from '@/utils/phone'
const route = useRoute()
const router = useRouter()
const { t } = useTranslation()
const toast = useToast()

// State
const renter = ref<Renter | null>(null)
const isLoading = ref(true)
const isSaving = ref(false)
const showEmploymentSheet = ref(false)
const isSavingEmployment = ref(false)

// Form data
const formData = reactive<UpdateRenterInput & { renter_type?: string }>({
  first_name: '',
  last_name: '',
  company_name: '',
  email: '',
  phone: '',
  renter_type: 'individual',
  status: 'active',
  verification_status: 'pending',
  address: {
    street: '',
    city: '',
    district: '',
    region: '',
    postal_code: '',
    country: '',
  } as RenterAddress,
  date_of_birth: '',
  nationality: '',
  id_type: '',
  id_number: '',
  id_expiry: '',
  employment_status: '',
  employer_name: '',
  employer_phone: '',
  monthly_income: 0,
  income_currency: 'XOF',
  emergency_contact: {
    name: '',
    relationship: '',
    phone: '',
    email: '',
  },
  preferences: {
    property_types: [],
    max_budget: 0,
    budget_currency: 'XOF',
    preferred_locations: [],
    move_in_date: '',
    lease_duration: 12,
    number_of_occupants: 1,
    has_pets: false,
    pet_details: '',
  },
})

// Computed
const renterName = computed(() => {
  if (!renter.value) return ''
  if (renter.value.renter_type === 'corporate' && renter.value.company_name) {
    return renter.value.company_name
  }
  return `${renter.value.first_name} ${renter.value.last_name}`
})

// Methods
const fetchRenter = async () => {
  isLoading.value = true
  try {
    const id = route.params.id as string
    renter.value = await renterApi.getRenterById(id)

    // Populate form with renter data
    if (renter.value) {
      formData.first_name = renter.value.first_name || ''
      formData.last_name = renter.value.last_name || ''
      formData.company_name = renter.value.company_name || ''
      formData.email = renter.value.email || ''
      formData.phone = renter.value.phone || ''
      formData.renter_type = renter.value.renter_type || 'individual'
      formData.status = renter.value.status || 'active'
      formData.verification_status = renter.value.verification_status || 'pending'
      // Format dates for input fields (YYYY-MM-DD)
      formData.date_of_birth = renter.value.date_of_birth
        ? new Date(renter.value.date_of_birth).toISOString().split('T')[0]
        : ''
      formData.nationality = renter.value.nationality || ''
      formData.id_type = renter.value.id_type || ''
      formData.id_number = renter.value.id_number || ''
      formData.id_expiry = renter.value.id_expiry
        ? new Date(renter.value.id_expiry).toISOString().split('T')[0]
        : ''
      formData.employment_status = renter.value.employment_status || ''
      formData.employer_name = renter.value.employer_name || ''
      formData.employer_phone = renter.value.employer_phone || ''
      formData.monthly_income = renter.value.monthly_income || 0
      formData.income_currency = renter.value.income_currency || 'XOF'

      if (renter.value.address) {
        formData.address = {
          street: renter.value.address.street || '',
          city: renter.value.address.city || '',
          district: renter.value.address.district || '',
          region: renter.value.address.region || '',
          postal_code: renter.value.address.postal_code || '',
          country: renter.value.address.country || '',
        }
      }

      if (renter.value.emergency_contact) {
        formData.emergency_contact = {
          name: renter.value.emergency_contact.name || '',
          relationship: renter.value.emergency_contact.relationship || '',
          phone: renter.value.emergency_contact.phone || '',
          email: renter.value.emergency_contact.email || '',
        }
      }

      if (renter.value.preferences) {
        formData.preferences = {
          property_types: renter.value.preferences.property_types || [],
          max_budget: renter.value.preferences.max_budget || 0,
          budget_currency: renter.value.preferences.budget_currency || 'XOF',
          preferred_locations: renter.value.preferences.preferred_locations || [],
          move_in_date: renter.value.preferences.move_in_date
            ? new Date(renter.value.preferences.move_in_date).toISOString().split('T')[0]
            : '',
          lease_duration: renter.value.preferences.lease_duration || 12,
          number_of_occupants: renter.value.preferences.number_of_occupants || 1,
          has_pets: renter.value.preferences.has_pets || false,
          pet_details: renter.value.preferences.pet_details || '',
        }
      }
    }
  } catch (error) {
    console.error('Failed to fetch renter:', error)
    toast.error({
      key: 'renters.edit.loadError',
      fallback: 'Failed to load renter data',
    })
    router.push('/renter-management')
  } finally {
    isLoading.value = false
  }
}

const handleSave = async () => {
  if (!renter.value) return

  isSaving.value = true
  try {
    const id = renter.value.id || (route.params.id as string)

    // 1. Basic profile (PUT /rental/renters/:id)
    // Backend only accepts: first_name, last_name, company_name, email, phone, secondary_phone, date_of_birth
    const updatePayload: UpdateRenterInput = {}
    const isIndividual = formData.renter_type === 'individual' || renter.value.renter_type === 'individual'
    if (isIndividual) {
      if (formData.first_name?.trim()) updatePayload.first_name = formData.first_name.trim()
      if (formData.last_name?.trim()) updatePayload.last_name = formData.last_name.trim()
    }
    const isCorporate = formData.renter_type === 'corporate' || renter.value.renter_type === 'corporate'
    if (isCorporate && formData.company_name?.trim()) {
      updatePayload.company_name = formData.company_name.trim()
    }
    if (formData.email?.trim()) updatePayload.email = formData.email.trim()
    if (formData.phone?.trim()) updatePayload.phone = normalizePhoneNumber(formData.phone.trim())
    if (formData.date_of_birth?.trim()) updatePayload.date_of_birth = formData.date_of_birth.trim()

    if (Object.keys(updatePayload).length > 0) {
      await renterApi.updateRenter(id, updatePayload)
    }

    // 2. Employment (PUT .../employment) – separate endpoint with required fields
    const hasEmployment =
      (formData.employment_status === 'employed' || formData.employment_status === 'self_employed') &&
      (formData.employer_name?.trim() || formData.employer_phone?.trim())
    if (hasEmployment) {
      try {
        await renterApi.setEmploymentInfo(id, {
          employer_name: formData.employer_name?.trim() || 'N/A',
          job_title: 'Not specified',
          employment_type: formData.employment_status === 'employed' ? 'full_time' : 'self_employed',
          start_date: new Date().toISOString(),
          employer_contact: formData.employer_phone?.trim() || '',
          employer_address: '',
          years_employed: 0,
          is_current_job: true,
        })
      } catch (empErr) {
        console.warn('Failed to save employment info:', empErr)
      }
    }

    // 3. Financial (PUT .../financial) when monthly income is set
    if (formData.monthly_income != null && formData.monthly_income > 0) {
      await renterApi.setFinancialInfo(id, {
        monthly_income: {
          amount: formData.monthly_income,
          currency: formData.income_currency || 'XOF',
        },
        credit_score: null,
        bank_info: {
          bank_name: '',
          account_type: '',
          account_exists: false,
        },
      })
    }

    // 4. Preferences (PUT .../preferences) when section has data
    const prefs = formData.preferences
    const hasPreferences =
      prefs && ((prefs.max_budget != null && prefs.max_budget > 0) || (prefs.preferred_locations && prefs.preferred_locations.length > 0) || prefs.move_in_date)
    if (hasPreferences && prefs) {
      await renterApi.setRentalPreferences(id, {
        max_rent: prefs.max_budget ?? 0,
        currency: prefs.budget_currency || 'XOF',
        preferred_areas: prefs.preferred_locations || [],
        min_bedrooms: 0,
        min_bathrooms: 0,
        pet_friendly: prefs.has_pets ?? false,
        furnished_required: false,
        parking_required: false,
        preferred_move_in: prefs.move_in_date ? new Date(prefs.move_in_date).toISOString() : undefined,
      })
    }

    // 5. Emergency contact (POST .../references) – stored as a reference
    if (formData.emergency_contact?.name?.trim() && formData.emergency_contact?.phone?.trim()) {
      try {
        await renterApi.addReference(id, {
          name: formData.emergency_contact.name.trim(),
          relationship: formData.emergency_contact.relationship?.trim() || 'Emergency Contact',
          phone: formData.emergency_contact.phone.trim(),
          email: formData.emergency_contact.email?.trim() || '',
          years_known: 1,
        })
      } catch (refErr) {
        console.warn('Failed to save emergency contact reference:', refErr)
      }
    }

    // 6. Identity (PUT .../identity) – separate encrypted endpoint
    if (formData.id_type?.trim() || formData.id_number?.trim()) {
      try {
        await renterApi.updateRenterIdentity(id, {
          id_type: formData.id_type?.trim() || undefined,
          national_id: formData.id_number?.trim() || undefined,
          id_expiry_date: formData.id_expiry?.trim() ? new Date(formData.id_expiry.trim()).toISOString() : undefined,
        })
      } catch (idErr) {
        console.warn('Failed to save identity info:', idErr)
      }
    }

    toast.success({
      key: 'renters.edit.successMessage',
      fallback: 'Renter updated successfully',
    })
    router.push(`/renter-management/${id}`)
  } catch (err) {
    console.error('Failed to update renter:', err)
    const errorMessage = err instanceof Error ? err.message : 'Failed to update renter'
    toast.error({
      key: 'renters.edit.errorMessage',
      fallback: errorMessage,
    })
  } finally {
    isSaving.value = false
  }
}

const handleCancel = () => {
  router.push(`/renter-management/${route.params.id}`)
}

const openEmploymentSheet = () => {
  showEmploymentSheet.value = true
}

const saveEmploymentDetails = async () => {
  if (!renter.value?.id) return
  const hasEmployment =
    (formData.employment_status === 'employed' || formData.employment_status === 'self_employed') &&
    (formData.employer_name?.trim() || formData.employer_phone?.trim())
  if (!hasEmployment) {
    toast.error({
      key: 'renters.employment.required',
      fallback: 'Select employed or self-employed and enter employer name or phone.',
    })
    return
  }
  isSavingEmployment.value = true
  try {
    await renterApi.setEmploymentInfo(renter.value.id, {
      employer_name: formData.employer_name?.trim() || 'N/A',
      job_title: 'Not specified',
      employment_type: formData.employment_status === 'employed' ? 'full_time' : 'self_employed',
      start_date: new Date().toISOString(),
      employer_contact: formData.employer_phone?.trim() || '',
      employer_address: '',
      years_employed: 0,
      is_current_job: true,
    })
    toast.success({
      key: 'renters.employment.saved',
      fallback: 'Employment details saved.',
    })
    await fetchRenter()
    showEmploymentSheet.value = false
  } catch (err) {
    console.error('Failed to save employment:', err)
    toast.error({
      key: 'renters.employment.saveFailed',
      fallback: err instanceof Error ? err.message : 'Failed to save employment details.',
    })
  } finally {
    isSavingEmployment.value = false
  }
}

onMounted(() => {
  fetchRenter()
})
</script>

<template>
  <div class="bg-zinc-50">
    <!-- Header -->
    <div
      class="sticky -top-6 z-10 bg-white border-b border-zinc-200 -mx-4 sm:-mx-6 lg:-mx-8 px-4 sm:px-6 lg:px-8 pt-6 pb-4"
    >
      <PageHeader
        :title="t('renters.edit.title')"
        :description="renter ? `${t('renters.edit.subtitle')} ${renterName}` : ''"
        :breadcrumbs="[{ label: t('renters.title', 'Renters'), path: '/renters' }, { label: t('renters.edit.title') }]"
      >
        <template #actions>
          <button
            @click="handleCancel"
            class="px-4 py-2 text-sm font-semibold uppercase tracking-wider text-zinc-500 bg-white border border-zinc-200 rounded-lg hover:bg-zinc-50 hover:text-zinc-900 transition-colors"
          >
            {{ t('renters.edit.backToDetails') }}
          </button>
        </template>
      </PageHeader>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center py-12">
      <div
        class="animate-spin rounded-full h-12 w-12 border-4 border-zinc-200 border-t-primary"
      ></div>
    </div>

    <!-- Edit Form (onboarding-style layout) -->
    <div v-else-if="renter" class="max-w-4xl mx-auto px-6 py-8 pb-32">
      <form @submit.prevent="handleSave" class="space-y-6">
        <!-- Renter Type (same card style as onboarding step 1) -->
        <div class="bg-white border border-zinc-200 rounded-xl shadow-sm overflow-hidden">
          <div class="px-6 py-5 border-b border-zinc-100">
            <h2 class="text-xl font-bold text-zinc-900">
              {{ t('renters.edit.renterTypeSection') }}
            </h2>
          </div>
          <div class="p-6">
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <button
                v-for="type in ['individual', 'corporate']"
                :key="type"
                type="button"
                @click="formData.renter_type = type as 'individual' | 'corporate'"
                :class="[
                  'p-6 border-2 rounded-lg text-left transition-all',
                  formData.renter_type === type
                    ? 'border-zinc-900 bg-zinc-50'
                    : 'border-zinc-200 hover:border-zinc-300',
                ]"
              >
                <User
                  :class="['h-8 w-8 mb-3', formData.renter_type === type ? 'text-zinc-900' : 'text-zinc-400']"
                />
                <h3 class="font-semibold text-zinc-900 mb-1">
                  {{ t(`renters.renterType.${type}`) }}
                </h3>
              </button>
            </div>
          </div>
        </div>

        <!-- Basic Information (same as onboarding step 2) -->
        <div class="bg-white border border-zinc-200 rounded-xl shadow-sm overflow-hidden">
          <div class="px-6 py-5 border-b border-zinc-100">
            <h2 class="text-xl font-bold text-zinc-900">
              {{ t('renters.edit.basicInfoSection') }}
            </h2>
          </div>
          <div class="p-6 space-y-6">
            <template v-if="formData.renter_type === 'individual'">
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-6">
                <div>
                  <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                    {{ t('renters.onboarding.personalInfo.firstName') }}
                    <RequiredField :required="true" />
                  </label>
                  <input
                    v-model="formData.first_name"
                    type="text"
                    required
                    class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
                  />
                </div>
                <div>
                  <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                    {{ t('renters.onboarding.personalInfo.lastName') }}
                    <RequiredField :required="true" />
                  </label>
                  <input
                    v-model="formData.last_name"
                    type="text"
                    required
                    class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
                  />
                </div>
              </div>
            </template>
            <template v-else>
              <div>
                <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                  {{ t('renters.onboarding.personalInfo.companyName') }}
                  <RequiredField :required="true" />
                </label>
                <input
                  v-model="formData.company_name"
                  type="text"
                  required
                  class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
                />
              </div>
            </template>

            <div class="grid grid-cols-1 sm:grid-cols-2 gap-6">
              <div>
                <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                  {{ t('renters.onboarding.personalInfo.email') }}
                  <RequiredField :required="true" />
                </label>
                <input
                  v-model="formData.email"
                  type="email"
                  required
                  class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
                />
              </div>
              <div>
                <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                  {{ t('renters.onboarding.personalInfo.phone') }}
                  <RequiredField :required="true" />
                </label>
                <input
                  v-model="formData.phone"
                  type="tel"
                  required
                  class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
                />
              </div>
            </div>

            <div class="pt-2 border-t border-zinc-100 grid grid-cols-1 sm:grid-cols-2 gap-6">
              <div>
                <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                  {{ t('renters.table.status') }}
                </label>
                <select
                  v-model="formData.status"
                  class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
                >
                  <option value="active">{{ t('renters.status.active') }}</option>
                  <option value="inactive">{{ t('renters.status.inactive') }}</option>
                  <option value="pending">{{ t('renters.status.pending') }}</option>
                  <option value="former">{{ t('renters.status.former') }}</option>
                  <option value="suspended">{{ t('renters.status.suspended') }}</option>
                  <option value="blacklisted">{{ t('renters.status.blacklisted') }}</option>
                </select>
              </div>
              <div>
                <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                  {{ t('renters.table.verification') }}
                </label>
                <select
                  v-model="formData.verification_status"
                  class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
                >
                  <option value="pending">{{ t('renters.verificationStatus.pending') }}</option>
                  <option value="verified">{{ t('renters.verificationStatus.verified') }}</option>
                  <option value="expired">{{ t('renters.verificationStatus.expired') }}</option>
                </select>
              </div>
            </div>
          </div>
        </div>

        <!-- Employment & Income (separate flow: Add employment details) -->
        <div class="bg-white border border-zinc-200 rounded-xl shadow-sm overflow-hidden">
          <div class="px-6 py-5 border-b border-zinc-100 flex items-center justify-between">
            <h2 class="text-xl font-bold text-zinc-900">
              {{ t('renters.edit.employmentSection') }}
            </h2>
            <button
              type="button"
              @click="openEmploymentSheet"
              class="inline-flex items-center gap-2 px-4 py-2 text-sm font-semibold uppercase tracking-wider text-primary bg-white border border-zinc-200 rounded-lg hover:bg-zinc-50 transition-colors"
            >
              <PlusCircle class="w-4 h-4" />
              {{ formData.employment_status && (formData.employer_name || formData.employer_phone)
                ? t('renters.edit.editEmploymentDetails')
                : t('renters.edit.addEmploymentDetails') }}
            </button>
          </div>
          <div class="p-6">
            <template v-if="formData.employment_status && (formData.employer_name || formData.employer_phone)">
              <p class="text-sm text-zinc-500 mb-1">
                {{ t('renters.onboarding.employment.employmentStatus') }}:
                <span class="font-medium text-zinc-900">
                  {{ t(`renters.employmentStatus.${formData.employment_status}`) }}
                </span>
              </p>
              <p v-if="formData.employer_name" class="text-sm text-zinc-500 mb-1">
                {{ t('renters.onboarding.employment.employerName') }}:
                <span class="font-medium text-zinc-900">{{ formData.employer_name }}</span>
              </p>
              <p v-if="formData.employer_phone" class="text-sm text-zinc-500">
                {{ t('renters.onboarding.employment.employerPhone') }}:
                <span class="font-medium text-zinc-900">{{ formData.employer_phone }}</span>
              </p>
            </template>
            <p v-else class="text-sm text-zinc-500">
              {{ t('renters.employment.noDetails') }}
            </p>
            <div class="mt-4 pt-4 border-t border-zinc-100">
              <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                {{ t('renters.onboarding.employment.monthlyIncome') }}
              </label>
              <div class="flex gap-2">
                <input
                  v-model.number="formData.monthly_income"
                  type="number"
                  min="0"
                  class="onboarding-input flex-1 px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
                />
                <select
                  v-model="formData.income_currency"
                  class="onboarding-input px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
                >
                  <option value="XOF">XOF</option>
                  <option value="USD">USD</option>
                  <option value="EUR">EUR</option>
                </select>
              </div>
            </div>
          </div>
        </div>

        <!-- Emergency Contact (same as onboarding) -->
        <div class="bg-white border border-zinc-200 rounded-xl shadow-sm overflow-hidden">
          <div class="px-6 py-5 border-b border-zinc-100">
            <h2 class="text-xl font-bold text-zinc-900">
              {{ t('renters.edit.emergencyContactSection') }}
            </h2>
          </div>
          <div class="p-6 space-y-6">
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-6">
              <div>
                <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                  {{ t('renters.onboarding.emergencyContact.name') }}
                </label>
                <input
                  v-model="formData.emergency_contact!.name"
                  type="text"
                  class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
                />
              </div>
              <div>
                <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                  {{ t('renters.onboarding.emergencyContact.relationship') }}
                </label>
                <input
                  v-model="formData.emergency_contact!.relationship"
                  type="text"
                  class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
                />
              </div>
            </div>
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-6">
              <div>
                <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                  {{ t('renters.onboarding.emergencyContact.phone') }}
                </label>
                <input
                  v-model="formData.emergency_contact!.phone"
                  type="tel"
                  class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
                />
              </div>
              <div>
                <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                  {{ t('renters.onboarding.emergencyContact.email') }}
                </label>
                <input
                  v-model="formData.emergency_contact!.email"
                  type="email"
                  class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
                />
              </div>
            </div>
          </div>
        </div>

        <FormFixedFooter
          :left-label="t('renters.edit.backToDetails')"
          :right-label="isSaving ? t('renters.edit.saving') : t('renters.edit.saveChanges')"
          :right-loading="isSaving"
          :right-disabled="isSaving"
          @left-click="handleCancel"
          @right-click="handleSave"
        />
      </form>
    </div>
  </div>

  <!-- Employment details sheet (separate flow – PUT .../employment) -->
  <Sheet
    :open="showEmploymentSheet"
    direction="right"
    @update:open="(v: boolean) => { if (!v) showEmploymentSheet = false }"
  >
    <div class="flex h-full flex-col sm:max-w-lg p-4">
      <div class="flex shrink-0 items-center justify-between border-b border-border pb-4 mb-4">
        <h2 class="text-lg font-semibold text-foreground flex items-center gap-2">
          <Briefcase class="w-5 h-5 text-green-600" />
          {{ t('renters.employment.addDetails', 'Add employment details') }}
        </h2>
        <button
          type="button"
          class="rounded-md p-1.5 text-muted-foreground hover:bg-accent hover:text-foreground"
          @click="showEmploymentSheet = false"
        >
          <X class="w-5 h-5" />
        </button>
      </div>
      <div class="flex-1 space-y-4 overflow-y-auto">
        <div>
          <label class="block text-sm font-medium text-foreground mb-2">
            {{ t('renters.onboarding.employment.employmentStatus', 'Employment Status') }} *
          </label>
          <select
            v-model="formData.employment_status"
            class="w-full px-4 py-2.5 rounded-lg border border-input bg-background text-foreground focus:outline-none focus:ring-2 focus:ring-primary/50"
          >
            <option value="">{{ t('common.placeholders.select', 'Select...') }}</option>
            <option value="employed">{{ t('renters.employmentStatus.employed', 'Employed') }}</option>
            <option value="self_employed">{{ t('renters.employmentStatus.self_employed', 'Self Employed') }}</option>
            <option value="unemployed">{{ t('renters.employmentStatus.unemployed', 'Unemployed') }}</option>
            <option value="student">{{ t('renters.employmentStatus.student', 'Student') }}</option>
            <option value="retired">{{ t('renters.employmentStatus.retired', 'Retired') }}</option>
          </select>
        </div>
        <div>
          <label class="block text-sm font-medium text-foreground mb-2">
            {{ t('renters.onboarding.employment.employerName', 'Employer Name') }} *
          </label>
          <Input v-model="formData.employer_name" type="text" class="w-full" />
        </div>
        <div>
          <label class="block text-sm font-medium text-foreground mb-2">
            {{ t('renters.onboarding.employment.employerPhone', 'Employer Phone') }}
          </label>
          <Input v-model="formData.employer_phone" type="tel" class="w-full" />
        </div>
      </div>
      <div class="flex shrink-0 gap-2 pt-4 border-t border-border mt-4">
        <button type="button" class="flex-1 px-6 py-2.5 rounded-xl font-semibold text-sm bg-card border-2 border-border text-foreground hover:bg-accent hover:border-primary/30 transition-all duration-200 shadow-sm" @click="showEmploymentSheet = false">
          {{ t('common.buttons.cancel', 'Cancel') }}
        </button>
        <button type="button" class="flex-1 px-6 py-2.5 rounded-xl font-semibold text-sm bg-linear-to-r from-primary to-primary/90 text-primary-foreground hover:from-primary/90 hover:to-primary/80 transition-all duration-200 shadow-md hover:shadow-lg disabled:opacity-50 disabled:cursor-not-allowed" :disabled="isSavingEmployment" @click="saveEmploymentDetails">
          {{ isSavingEmployment ? t('common.processing', 'Processing...') : t('common.buttons.save', 'Save') }}
        </button>
      </div>
    </div>
  </Sheet>
</template>

<style scoped>
.onboarding-input:focus {
  outline: none;
  box-shadow: 0 0 0 2px rgb(6 44 37 / 0.2);
  border-color: #2563EB;
}
</style>

