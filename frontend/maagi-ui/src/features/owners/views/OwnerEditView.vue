<template>
  <div class="min-h-screen bg-gray-50">
    <div class="container mx-auto px-4 py-8">
      <!-- Header -->
      <div class="mb-8">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <router-link
              :to="{ name: 'owners-detail', params: { id: ownerId } }"
              class="text-gray-400 hover:text-gray-600"
            >
              <ArrowLeftIcon class="h-6 w-6" />
            </router-link>
            <div>
              <h1 class="text-3xl font-bold text-gray-900">{{ $t('owner.edit') }}</h1>
              <p class="mt-2 text-gray-600">{{ $t('owner.editSubtitle') }}</p>
            </div>
          </div>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="ownerStore.isLoading" class="flex justify-center items-center py-12">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
      </div>

      <!-- Error State -->
      <div v-else-if="ownerStore.error" class="card p-6">
        <div class="text-center py-12">
          <ExclamationTriangleIcon class="mx-auto h-12 w-12 text-red-400" />
          <h3 class="mt-4 text-lg font-medium text-gray-900">{{ $t('common.error') }}</h3>
          <p class="mt-2 text-gray-500">{{ ownerStore.error }}</p>
          <div class="mt-6">
            <button @click="loadOwner" class="btn-primary">
              {{ $t('common.retry') }}
            </button>
          </div>
        </div>
      </div>

      <!-- Owner Not Found -->
      <div v-else-if="!originalOwner" class="card p-6">
        <div class="text-center py-12">
          <UserIcon class="mx-auto h-12 w-12 text-gray-400" />
          <h3 class="mt-4 text-lg font-medium text-gray-900">{{ $t('owner.notFound') }}</h3>
          <p class="mt-2 text-gray-500">{{ $t('owner.notFoundMessage') }}</p>
          <div class="mt-6">
            <router-link :to="{ name: 'owners-list' }" class="btn-primary">
              {{ $t('owner.backToList') }}
            </router-link>
          </div>
        </div>
      </div>

      <!-- Edit Form -->
      <form v-else @submit.prevent="handleSubmit" class="space-y-6">
        <!-- Basic Information -->
        <div class="card p-6">
          <h2 class="text-xl font-semibold text-gray-900 mb-6">{{ $t('owner.basicInfo') }}</h2>
          
          <!-- Owner Type (read-only) -->
          <div class="mb-6">
            <label class="block text-sm font-medium text-gray-700 mb-2">
              {{ $t('owner.ownerType.title') }}
            </label>
            <div class="p-3 bg-gray-50 border border-gray-200 rounded-md">
              <span class="text-sm text-gray-600">
                {{ $t(`owner.ownerType.${originalOwner.ownerType}`) }}
                <span class="text-xs text-gray-500 ml-2">({{ $t('common.readonly') }})</span>
              </span>
            </div>
          </div>

          <div class="space-y-6">
            <!-- Individual Fields -->
            <template v-if="originalOwner.ownerType === 'individual'">
              <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
                <div class="flex gap-4">
                  <div class="w-32 shrink-0">
                    <label for="salutation" class="label">{{ $t('salutation.label') }}</label>
                    <SalutationSelect
                      id="salutation"
                      v-model="form.salutation"
                      class="input"
                      data-testid="salutation-select"
                    />
                  </div>
                  <div class="min-w-0 flex-1">
                    <label for="firstName" class="label">{{ $t('owner.firstName') }} *</label>
                    <input
                      id="firstName"
                      v-model="form.firstName"
                      type="text"
                      required
                      class="input"
                      :class="{ 'border-red-500': errors.firstName }"
                      data-testid="first-name-input"
                    />
                    <div v-if="errors.firstName" class="error-message">
                      {{ errors.firstName }}
                    </div>
                  </div>
                </div>

                <div>
                  <label for="lastName" class="label">{{ $t('owner.lastName') }} *</label>
                  <input
                    id="lastName"
                    v-model="form.lastName"
                    type="text"
                    required
                    class="input"
                    :class="{ 'border-red-500': errors.lastName }"
                    data-testid="last-name-input"
                  />
                  <div v-if="errors.lastName" class="error-message">
                    {{ errors.lastName }}
                  </div>
                </div>

                <div>
                  <label for="profession" class="label">{{ $t('owner.profession') }}</label>
                  <input
                    id="profession"
                    v-model="form.profession"
                    type="text"
                    class="input"
                    data-testid="profession-input"
                  />
                </div>

                <div>
                  <label for="nationality" class="label">{{ $t('owner.nationality') }}</label>
                  <input
                    id="nationality"
                    v-model="form.nationality"
                    type="text"
                    class="input"
                    data-testid="nationality-input"
                  />
                </div>

                <div>
                  <label for="dateOfBirth" class="label">{{ $t('owner.dateOfBirth') }}</label>
                  <input
                    id="dateOfBirth"
                    v-model="form.dateOfBirth"
                    type="date"
                    class="input"
                    data-testid="date-of-birth-input"
                  />
                </div>

                <div>
                  <label for="placeOfBirth" class="label">{{ $t('owner.placeOfBirth') }}</label>
                  <input
                    id="placeOfBirth"
                    v-model="form.placeOfBirth"
                    type="text"
                    class="input"
                    data-testid="place-of-birth-input"
                  />
                </div>
              </div>

              <!-- Designated Contact Person (Optional for individuals) -->
              <div>
                <label for="designatedContact" class="label">
                  {{ $t('owner.designatedContact') }}
                  <span class="ml-2 text-xs text-gray-500">({{ $t('common.optional') || 'Optional' }})</span>
                </label>
                <input
                  id="designatedContact"
                  v-model="form.managerName"
                  type="text"
                  class="input"
                  :placeholder="$t('owner.designatedContactPlaceholder')"
                  data-testid="designated-contact-input"
                />
                <p class="mt-1 text-xs text-gray-500">
                  {{ $t('owner.designatedContactHelp') }}
                </p>
              </div>
            </template>

            <!-- Corporate Fields -->
            <template v-else>
              <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
                <div>
                  <label for="companyName" class="label">{{ $t('owner.companyName') }} *</label>
                  <input
                    id="companyName"
                    v-model="form.companyName"
                    type="text"
                    required
                    class="input"
                    :class="{ 'border-red-500': errors.companyName }"
                    data-testid="company-name-input"
                  />
                  <div v-if="errors.companyName" class="error-message">
                    {{ errors.companyName }}
                  </div>
                </div>

                <div class="flex gap-4">
                  <div class="w-32 shrink-0">
                    <label for="managerSalutation" class="label">{{ $t('salutation.label') }}</label>
                    <SalutationSelect
                      id="managerSalutation"
                      v-model="form.managerSalutation"
                      class="input"
                      data-testid="manager-salutation-select"
                    />
                  </div>
                  <div class="flex-1">
                    <label for="managerName" class="label">{{ $t('owner.managerName') }} *</label>
                    <input
                      id="managerName"
                      v-model="form.managerName"
                      type="text"
                      required
                      class="input"
                      :class="{ 'border-red-500': errors.managerName }"
                      :placeholder="$t('owner.managerNamePlaceholder')"
                      data-testid="manager-name-input"
                    />
                    <p class="mt-1 text-xs text-gray-500">
                      {{ $t('owner.managerNameHelp') }}
                    </p>
                    <div v-if="errors.managerName" class="error-message">
                      {{ errors.managerName }}
                    </div>
                  </div>
                </div>
              </div>
            </template>

            <!-- Common Fields -->
            <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div>
              <label for="email" class="label">{{ $t('common.email') }} *</label>
              <input
                id="email"
                v-model="form.email"
                type="email"
                required
                class="input"
                :class="{ 'border-red-500': errors.email }"
                data-testid="email-input"
              />
              <div v-if="errors.email" class="error-message">
                {{ errors.email }}
              </div>
            </div>

            <div>
              <label for="phone" class="label">{{ $t('common.phone') }}</label>
              <PhoneInput v-model="form.phone" id="phone" />
            </div>

            <div>
              <label for="secondaryPhone" class="label">{{ $t('common.secondaryPhone') }}</label>
              <PhoneInput v-model="form.secondaryPhone" id="secondaryPhone" />
            </div>

            <div>
              <label for="status" class="label">{{ $t('owner.status.title') }} *</label>
              <select
                id="status"
                v-model="form.status"
                required
                class="input"
                data-testid="status-select"
              >
                <option value="active">{{ $t('owner.status.active') }}</option>
                <option value="inactive">{{ $t('owner.status.inactive') }}</option>
                <option value="pending">{{ $t('owner.status.pending') }}</option>
              </select>
            </div>

            <div>
              <label for="verificationStatus" class="label">{{ $t('owner.verificationStatus.title') }}</label>
              <select
                id="verificationStatus"
                v-model="form.verificationStatus"
                class="input"
                data-testid="verification-status-select"
              >
                <option value="">{{ $t('common.select') }}</option>
                <option value="pending">{{ $t('owner.verificationStatus.pending') }}</option>
                <option value="verified">{{ $t('owner.verificationStatus.verified') }}</option>
                <option value="rejected">{{ $t('owner.verificationStatus.rejected') }}</option>
              </select>
            </div>
          </div>
          </div>
        </div>

        <!-- Address Information -->
        <div class="card p-6">
          <h2 class="text-xl font-semibold text-gray-900 mb-6">{{ $t('owner.address') }}</h2>
          
          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div class="md:col-span-2">
              <label for="street" class="label">{{ $t('common.street') }}</label>
              <input
                id="street"
                v-model="form.address.street"
                type="text"
                class="input"
                data-testid="street-input"
              />
            </div>

            <div>
              <label for="city" class="label">{{ $t('common.city') }}</label>
              <input
                id="city"
                v-model="form.address.city"
                type="text"
                class="input"
                data-testid="city-input"
              />
            </div>

            <div>
              <label for="region" class="label">{{ $t('common.region') }}</label>
              <input
                id="region"
                v-model="form.address.region"
                type="text"
                class="input"
                data-testid="region-input"
              />
            </div>

            <div>
              <label for="postalCode" class="label">{{ $t('common.postalCode') }}</label>
              <input
                id="postalCode"
                v-model="form.address.postalCode"
                type="text"
                class="input"
                data-testid="postal-code-input"
              />
            </div>

            <div>
              <label for="country" class="label">{{ $t('common.country') }}</label>
              <input
                id="country"
                v-model="form.address.country"
                type="text"
                class="input"
                data-testid="country-input"
              />
            </div>
          </div>
        </div>

        <!-- Identity Documents (Editable) -->
        <div class="card p-6">
          <div class="flex items-center justify-between mb-6">
            <div class="flex items-center">
              <IdentificationIcon class="h-6 w-6 text-gray-400 mr-2" />
              <h2 class="text-xl font-semibold text-gray-900">{{ $t('owner.identityDocuments') }}</h2>
            </div>
            <div class="flex items-center text-xs text-amber-600">
              <LockClosedIcon class="h-4 w-4 mr-1" />
              {{ $t('owner.sensitiveInfo') }}
            </div>
          </div>
          <p class="text-sm text-gray-500 mb-4">{{ $t('owner.identityDocumentsEditDescription') }}</p>

          <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
            <!-- Passport Number -->
            <div>
              <label for="passportNumber" class="label">{{ $t('owner.passportNumber') }}</label>
              <div class="relative">
                <input
                  id="passportNumber"
                  v-model="form.passportNumber"
                  type="text"
                  class="input pr-8"
                  :placeholder="originalOwner?.passportNumber ? $t('owner.leaveBlankToKeep') : $t('owner.enterPassportNumber')"
                  data-testid="passport-number-input"
                />
                <LockClosedIcon class="absolute right-3 top-1/2 -translate-y-1/2 h-4 w-4 text-gray-400" />
              </div>
              <p v-if="originalOwner?.passportNumber" class="text-xs text-gray-500 mt-1">
                {{ $t('owner.currentValue') }}: {{ originalOwner.passportNumber }}
              </p>
            </div>

            <!-- National ID -->
            <div>
              <label for="nationalId" class="label">{{ $t('owner.nationalId') }}</label>
              <div class="relative">
                <input
                  id="nationalId"
                  v-model="form.nationalId"
                  type="text"
                  class="input pr-8"
                  :placeholder="originalOwner?.nationalId ? $t('owner.leaveBlankToKeep') : $t('owner.enterNationalId')"
                  data-testid="national-id-input"
                />
                <LockClosedIcon class="absolute right-3 top-1/2 -translate-y-1/2 h-4 w-4 text-gray-400" />
              </div>
              <p v-if="originalOwner?.nationalId" class="text-xs text-gray-500 mt-1">
                {{ $t('owner.currentValue') }}: {{ originalOwner.nationalId }}
              </p>
            </div>

            <!-- Tax ID -->
            <div>
              <label for="taxId" class="label">{{ $t('owner.taxId') }}</label>
              <div class="relative">
                <input
                  id="taxId"
                  v-model="form.taxId"
                  type="text"
                  class="input pr-8"
                  :placeholder="originalOwner?.taxId ? $t('owner.leaveBlankToKeep') : $t('owner.enterTaxId')"
                  data-testid="tax-id-input"
                />
                <LockClosedIcon class="absolute right-3 top-1/2 -translate-y-1/2 h-4 w-4 text-gray-400" />
              </div>
              <p v-if="originalOwner?.taxId" class="text-xs text-gray-500 mt-1">
                {{ $t('owner.currentValue') }}: {{ originalOwner.taxId }}
              </p>
            </div>
          </div>

          <div class="mt-4 p-3 bg-amber-50 border border-amber-200 rounded-md">
            <p class="text-xs text-amber-700">
              <ExclamationTriangleIcon class="inline-block h-4 w-4 mr-1" />
              {{ $t('owner.identityDocumentsWarning') }}
            </p>
          </div>
        </div>

        <!-- Bank Accounts — uses the dedicated owner bank-account API
             (POST/GET/PATCH/DELETE on /owners/:id/bank-accounts). The
             component carries its own "Sensible" badge and audit warning
             so operators get the same treatment as identity documents. -->
        <div class="card p-6">
          <OwnerBankAccounts :owner-id="ownerId" />
        </div>

        <!-- Tax Information -->
        <div class="card p-6">
          <h2 class="text-xl font-semibold text-gray-900 mb-6">{{ $t('owner.taxInfo') }}</h2>
          
          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div>
              <label for="taxManagementPreference" class="label">{{ $t('owner.taxManagementPreference.title') }}</label>
              <select
                id="taxManagementPreference"
                v-model="form.taxInfo.taxManagementPreference"
                class="input"
                data-testid="tax-management-preference-select"
              >
                <option value="">{{ $t('common.select') }}</option>
                <option value="agency_managed">{{ $t('owner.taxManagementPreference.agency_managed') }}</option>
                <option value="self_managed">{{ $t('owner.taxManagementPreference.self_managed') }}</option>
              </select>
            </div>

            <div>
              <label for="defaultCommissionType" class="label">{{ $t('owner.defaultCommissionType') }}</label>
              <select
                id="defaultCommissionType"
                v-model="form.taxInfo.defaultCommissionType"
                class="input"
                data-testid="commission-type-select"
              >
                <option value="">{{ $t('common.select') }}</option>
                <option value="percentage">{{ $t('owner.commissionType.percentage') }}</option>
                <option value="fixed">{{ $t('owner.commissionType.fixed') }}</option>
              </select>
            </div>

            <div v-if="form.taxInfo.defaultCommissionType">
              <label for="defaultCommissionValue" class="label">
                {{ $t('owner.defaultCommissionValue') }}
                <span v-if="form.taxInfo.defaultCommissionType === 'percentage'">(%)</span>
              </label>
              <input
                id="defaultCommissionValue"
                v-model.number="form.taxInfo.defaultCommissionValue"
                type="number"
                :step="form.taxInfo.defaultCommissionType === 'percentage' ? '0.01' : '1'"
                :min="0"
                :max="form.taxInfo.defaultCommissionType === 'percentage' ? 100 : undefined"
                class="input"
                data-testid="commission-value-input"
              />
            </div>
          </div>
        </div>

        <!-- Form Actions -->
        <div class="flex justify-end space-x-4">
          <router-link
            :to="{ name: 'owners-list' }"
            class="btn-secondary"
            data-testid="cancel-button"
          >
            {{ $t('common.cancel') }}
          </router-link>
          <button
            type="submit"
            :disabled="isSubmitting"
            class="btn-primary"
            data-testid="save-button"
          >
            <span v-if="isSubmitting" class="inline-flex items-center">
              <svg class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
              </svg>
              {{ $t('owner.updating') }}
            </span>
            <span v-else>{{ $t('common.save') }}</span>
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import PhoneInput from '@/shared/components/PhoneInput.vue'
import SalutationSelect from '@/components/common/SalutationSelect.vue'
import { ref, reactive, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  ArrowLeftIcon,
  UserIcon,
  ExclamationTriangleIcon,
  IdentificationIcon,
  LockClosedIcon
} from '@heroicons/vue/24/outline'
import { useOwnerStore, type Owner, type UpdateOwnerRequest } from '@/stores/owner'
import OwnerBankAccounts from '@/features/owners/components/OwnerBankAccounts.vue'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const ownerStore = useOwnerStore()

const originalOwner = ref<Owner | null>(null)
const isSubmitting = ref(false)
const errors = reactive<Record<string, string>>({})

const ownerId = computed(() => route.params.id as string)

const form = reactive<{
  firstName: string
  lastName: string
  companyName: string
  managerName: string
  salutation: string
  managerSalutation: string
  email: string
  phone: string
  secondaryPhone: string
  status: string
  verificationStatus: string
  profession: string
  nationality: string
  dateOfBirth: string
  placeOfBirth: string
  // Identity documents (encrypted at rest)
  passportNumber: string
  nationalId: string
  taxId: string
  address: {
    street: string
    city: string
    region: string
    postalCode: string
    country: string
  }
  taxInfo: {
    taxManagementPreference: string
    defaultCommissionType: string
    defaultCommissionValue: number | null
  }
}>({
  firstName: '',
  lastName: '',
  companyName: '',
  managerName: '',
  salutation: '',
  managerSalutation: '',
  email: '',
  phone: '',
  secondaryPhone: '',
  status: 'active',
  verificationStatus: '',
  profession: '',
  nationality: '',
  dateOfBirth: '',
  placeOfBirth: '',
  // Identity documents - empty means "keep current value"
  passportNumber: '',
  nationalId: '',
  taxId: '',
  address: {
    street: '',
    city: '',
    region: '',
    postalCode: '',
    country: ''
  },
  taxInfo: {
    taxManagementPreference: '',
    defaultCommissionType: '',
    defaultCommissionValue: null
  }
})

const loadOwner = async () => {
  if (ownerId.value) {
    const owner = await ownerStore.getOwnerById(ownerId.value)
    if (owner) {
      originalOwner.value = owner
      populateForm(owner)
    }
  }
}

const populateForm = (owner: Owner) => {
  form.firstName = owner.firstName || ''
  form.lastName = owner.lastName || ''
  form.companyName = owner.companyName || ''
  form.managerName = owner.managerName || ''
  form.salutation = owner.salutation || ''
  form.managerSalutation = owner.managerSalutation || ''
  form.email = owner.email
  form.phone = owner.phone || ''
  form.secondaryPhone = owner.secondaryPhone || ''
  form.status = owner.status
  form.verificationStatus = owner.verificationStatus || ''
  form.profession = owner.profession || ''
  form.nationality = owner.nationality || ''
  form.dateOfBirth = owner.dateOfBirth || ''
  form.placeOfBirth = owner.placeOfBirth || ''
  
  if (owner.address) {
    form.address.street = owner.address.street || ''
    form.address.city = owner.address.city || ''
    form.address.region = owner.address.region || ''
    form.address.postalCode = owner.address.postalCode || ''
    form.address.country = owner.address.country || ''
  }

  if (owner.taxInfo) {
    form.taxInfo.taxManagementPreference = owner.taxInfo.taxManagementPreference || ''
    form.taxInfo.defaultCommissionType = owner.taxInfo.defaultCommissionType || ''
    form.taxInfo.defaultCommissionValue = owner.taxInfo.defaultCommissionValue || null
  }
}

const validateForm = (): boolean => {
  // Clear previous errors
  Object.keys(errors).forEach(key => delete errors[key])

  if (!originalOwner.value) return false

  if (originalOwner.value.ownerType === 'individual') {
    if (!form.firstName.trim()) {
      errors.firstName = t('validation.required', { field: t('owner.firstName') })
    }
    if (!form.lastName.trim()) {
      errors.lastName = t('validation.required', { field: t('owner.lastName') })
    }
  } else {
    if (!form.companyName.trim()) {
      errors.companyName = t('validation.required', { field: t('owner.companyName') })
    }
    if (!form.managerName.trim()) {
      errors.managerName = t('validation.required', { field: t('owner.managerName') })
    }
  }

  if (!form.email.trim()) {
    errors.email = t('validation.required', { field: t('common.email') })
  } else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.email)) {
    errors.email = t('validation.email')
  }

  return Object.keys(errors).length === 0
}

const handleSubmit = async () => {
  if (!validateForm() || !originalOwner.value) return

  isSubmitting.value = true

  try {
    const updateData: UpdateOwnerRequest = {}

    // Only include changed fields
    if (form.firstName !== (originalOwner.value.firstName || '')) {
      updateData.firstName = form.firstName
    }
    if (form.lastName !== (originalOwner.value.lastName || '')) {
      updateData.lastName = form.lastName
    }
    if (form.companyName !== (originalOwner.value.companyName || '')) {
      updateData.companyName = form.companyName
    }
    if (form.managerName !== (originalOwner.value.managerName || '')) {
      updateData.managerName = form.managerName
    }
    if (form.salutation !== (originalOwner.value.salutation || '')) {
      updateData.salutation = form.salutation
    }
    if (form.managerSalutation !== (originalOwner.value.managerSalutation || '')) {
      updateData.managerSalutation = form.managerSalutation
    }
    if (form.email !== originalOwner.value.email) {
      updateData.email = form.email
    }
    if (form.phone !== (originalOwner.value.phone || '')) {
      updateData.phone = form.phone
    }
    if (form.secondaryPhone !== (originalOwner.value.secondaryPhone || '')) {
      updateData.secondaryPhone = form.secondaryPhone
    }
    if (form.status !== originalOwner.value.status) {
      updateData.status = form.status
    }
    if (form.verificationStatus !== (originalOwner.value.verificationStatus || '')) {
      updateData.verificationStatus = form.verificationStatus
    }
    if (form.profession !== (originalOwner.value.profession || '')) {
      updateData.profession = form.profession
    }
    if (form.nationality !== (originalOwner.value.nationality || '')) {
      updateData.nationality = form.nationality
    }
    if (form.dateOfBirth !== (originalOwner.value.dateOfBirth || '')) {
      updateData.dateOfBirth = form.dateOfBirth
    }
    if (form.placeOfBirth !== (originalOwner.value.placeOfBirth || '')) {
      updateData.placeOfBirth = form.placeOfBirth
    }

    // Identity documents - only include if user entered a new value (non-empty)
    // Empty string means "keep current value"
    if (form.passportNumber.trim()) {
      updateData.passportNumber = form.passportNumber.trim()
    }
    if (form.nationalId.trim()) {
      updateData.nationalId = form.nationalId.trim()
    }
    if (form.taxId.trim()) {
      updateData.taxId = form.taxId.trim()
    }

    // Address comparison
    const addressChanged = !originalOwner.value.address || 
      form.address.street !== (originalOwner.value.address.street || '') ||
      form.address.city !== (originalOwner.value.address.city || '') ||
      form.address.region !== (originalOwner.value.address.region || '') ||
      form.address.postalCode !== (originalOwner.value.address.postalCode || '') ||
      form.address.country !== (originalOwner.value.address.country || '')

    if (addressChanged) {
      updateData.address = form.address
    }

    // Tax info comparison
    const taxInfoChanged = !originalOwner.value.taxInfo ||
      form.taxInfo.taxManagementPreference !== (originalOwner.value.taxInfo.taxManagementPreference || '') ||
      form.taxInfo.defaultCommissionType !== (originalOwner.value.taxInfo.defaultCommissionType || '') ||
      form.taxInfo.defaultCommissionValue !== (originalOwner.value.taxInfo.defaultCommissionValue || null)

    if (taxInfoChanged) {
      updateData.taxInfo = form.taxInfo
    }

    const updatedOwner = await ownerStore.updateOwner(ownerId.value, updateData)
    
    if (updatedOwner) {
      router.push({ name: 'owners-detail', params: { id: ownerId.value } })
    }
  } catch (error) {
    console.error('Failed to update owner:', error)
  } finally {
    isSubmitting.value = false
  }
}

onMounted(() => {
  loadOwner()
})
</script>