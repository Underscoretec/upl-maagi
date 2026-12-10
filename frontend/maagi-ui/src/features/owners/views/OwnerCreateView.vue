<template>
  <div class="min-h-screen bg-gray-50">
    <div class="container mx-auto px-4 py-8">
      <!-- Header -->
      <div class="mb-8">
        <div class="flex items-center space-x-4">
          <router-link
            :to="{ name: 'owners-list' }"
            class="text-gray-400 hover:text-gray-600"
          >
            <ArrowLeftIcon class="h-6 w-6" />
          </router-link>
          <div>
            <h1 class="text-3xl font-bold text-gray-900">{{ $t('owner.create.title') }}</h1>
            <p class="mt-2 text-gray-600">{{ $t('owner.create.subtitle') }}</p>
          </div>
        </div>
      </div>

      <!-- Form -->
      <div class="max-w-7xl">
        <div class="card p-6">
          <form @submit.prevent="handleSubmit" class="space-y-6">
            <!-- Owner Type -->
            <div>
              <label class="label">{{ $t('owner.create.ownerTypeLabel') }} *</label>
              <div class="grid grid-cols-1 md:grid-cols-5 gap-4">
                <label class="flex items-center p-4 border border-gray-300 rounded-md cursor-pointer hover:bg-gray-50"
                       :class="form.ownerType === 'individual' ? 'border-primary-500 bg-primary-50' : ''">
                  <input
                    v-model="form.ownerType"
                    type="radio"
                    value="individual"
                    class="text-primary-600 focus:ring-primary-500"
                    data-testid="individual-radio"
                  />
                  <div class="ml-3">
                    <div class="flex items-center">
                      <UserIcon class="h-5 w-5 text-gray-400 mr-2" />
                      <span class="text-sm font-medium text-gray-900">{{ $t('owner.ownerType.individual') }}</span>
                    </div>
                    <p class="text-xs text-gray-500">{{ $t('owner.create.individualDesc') }}</p>
                  </div>
                </label>

                <label class="flex items-center p-4 border border-gray-300 rounded-md cursor-pointer hover:bg-gray-50"
                       :class="form.ownerType === 'company' ? 'border-primary-500 bg-primary-50' : ''">
                  <input
                    v-model="form.ownerType"
                    type="radio"
                    value="company"
                    class="text-primary-600 focus:ring-primary-500"
                    data-testid="company-radio"
                  />
                  <div class="ml-3">
                    <div class="flex items-center">
                      <BuildingOfficeIcon class="h-5 w-5 text-gray-400 mr-2" />
                      <span class="text-sm font-medium text-gray-900">{{ $t('owner.ownerType.company') }}</span>
                    </div>
                    <p class="text-xs text-gray-500">{{ $t('owner.create.companyDesc') }}</p>
                  </div>
                </label>

                <label class="flex items-center p-4 border border-gray-300 rounded-md cursor-pointer hover:bg-gray-50"
                       :class="form.ownerType === 'trust' ? 'border-primary-500 bg-primary-50' : ''">
                  <input
                    v-model="form.ownerType"
                    type="radio"
                    value="trust"
                    class="text-primary-600 focus:ring-primary-500"
                    data-testid="trust-radio"
                  />
                  <div class="ml-3">
                    <div class="flex items-center">
                      <ShieldCheckIcon class="h-5 w-5 text-gray-400 mr-2" />
                      <span class="text-sm font-medium text-gray-900">{{ $t('owner.ownerType.trust') }}</span>
                    </div>
                    <p class="text-xs text-gray-500">{{ $t('owner.create.trustDesc') }}</p>
                  </div>
                </label>

                <label class="flex items-center p-4 border border-gray-300 rounded-md cursor-pointer hover:bg-gray-50"
                       :class="form.ownerType === 'partnership' ? 'border-primary-500 bg-primary-50' : ''">
                  <input
                    v-model="form.ownerType"
                    type="radio"
                    value="partnership"
                    class="text-primary-600 focus:ring-primary-500"
                    data-testid="partnership-radio"
                  />
                  <div class="ml-3">
                    <div class="flex items-center">
                      <UserGroupIcon class="h-5 w-5 text-gray-400 mr-2" />
                      <span class="text-sm font-medium text-gray-900">{{ $t('owner.ownerType.partnership') }}</span>
                    </div>
                    <p class="text-xs text-gray-500">{{ $t('owner.create.partnershipDesc') }}</p>
                  </div>
                </label>

                <label class="flex items-center p-4 border border-gray-300 rounded-md cursor-pointer hover:bg-gray-50"
                       :class="form.ownerType === 'joint_tenancy' ? 'border-primary-500 bg-primary-50' : ''">
                  <input
                    v-model="form.ownerType"
                    type="radio"
                    value="joint_tenancy"
                    class="text-primary-600 focus:ring-primary-500"
                    data-testid="joint-tenancy-radio"
                  />
                  <div class="ml-3">
                    <div class="flex items-center">
                      <UsersIcon class="h-5 w-5 text-gray-400 mr-2" />
                      <span class="text-sm font-medium text-gray-900">{{ $t('owner.ownerType.joint_tenancy') }}</span>
                    </div>
                    <p class="text-xs text-gray-500">{{ $t('owner.create.jointTenancyDesc') }}</p>
                  </div>
                </label>
              </div>
              <div v-if="errors.ownerType" class="mt-1 text-sm text-red-600">
                {{ errors.ownerType }}
              </div>
            </div>

            <!-- Individual Information -->
            <div v-if="form.ownerType === 'individual'" class="space-y-6">
              <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
                <!-- Title -->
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
                      class="input"
                      :class="{ 'input-error': errors.firstName }"
                      :placeholder="$t('owner.create.enterFirstName')"
                      required
                    />
                    <div v-if="errors.firstName" class="mt-1 text-sm text-red-600">
                      {{ errors.firstName }}
                    </div>
                  </div>
                </div>

                <!-- Last Name -->
                <div>
                  <label for="lastName" class="label">{{ $t('owner.lastName') }} *</label>
                  <input
                    id="lastName"
                    v-model="form.lastName"
                    type="text"
                    class="input"
                    :class="{ 'input-error': errors.lastName }"
                    :placeholder="$t('owner.create.enterLastName')"
                    required
                  />
                  <div v-if="errors.lastName" class="mt-1 text-sm text-red-600">
                    {{ errors.lastName }}
                  </div>
                </div>
              </div>
            </div>

            <!-- Non-Individual Information (Company, Trust, Partnership, Joint Tenancy) -->
            <div v-if="isNonIndividualOwnerType(form.ownerType)" class="space-y-6">
              <!-- Entity Name -->
              <div>
                <label for="companyName" class="label">{{ getEntityNameLabel() }} *</label>
                <input
                  id="companyName"
                  v-model="form.companyName"
                  type="text"
                  class="input"
                  :class="{ 'input-error': errors.companyName }"
                  :placeholder="getEntityNamePlaceholder()"
                  required
                />
                <div v-if="errors.companyName" class="mt-1 text-sm text-red-600">
                  {{ errors.companyName }}
                </div>
              </div>
            </div>

            <!-- Contact Information -->
            <div class="space-y-6">
              <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
                <!-- Email -->
                <div>
                  <label for="email" class="label">{{ $t('owner.email') }} *</label>
                  <input
                    id="email"
                    v-model="form.email"
                    type="email"
                    class="input"
                    :class="{ 'input-error': errors.email }"
                    :placeholder="$t('owner.create.enterEmail')"
                    required
                  />
                  <div v-if="errors.email" class="mt-1 text-sm text-red-600">
                    {{ errors.email }}
                  </div>
                </div>

                <!-- Phone -->
                <div>
                  <label for="phone" class="label">{{ $t('owner.phone') }}</label>
                  <PhoneInput v-model="form.phone" id="phone" />
                  <div v-if="errors.phone" class="mt-1 text-sm text-red-600">
                    {{ errors.phone }}
                  </div>
                </div>
              </div>

              <!-- Secondary Phone and Designated Contact -->
              <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
                <!-- Secondary Phone -->
                <div>
                  <label for="secondaryPhone" class="label">{{ $t('owner.create.secondaryPhone') }}</label>
                  <PhoneInput v-model="form.secondaryPhone" id="secondaryPhone" />
                </div>

                <!-- Designated Contact Person (Individual) or Manager Name (Others) -->
                <div :class="isNonIndividualOwnerType(form.ownerType) ? 'flex gap-4' : ''">
                  <div v-if="isNonIndividualOwnerType(form.ownerType)" class="w-32 shrink-0">
                    <label for="managerSalutation" class="label">{{ $t('salutation.label') }}</label>
                    <SalutationSelect
                      id="managerSalutation"
                      v-model="form.managerSalutation"
                      class="input"
                      data-testid="manager-salutation-select"
                    />
                  </div>
                  <div class="flex-1">
                    <label for="designatedContact" class="label">
                      {{ form.ownerType === 'individual'
                        ? $t('owner.designatedContact')
                        : getRepresentativeLabel()
                      }}
                      <span v-if="form.ownerType === 'individual'" class="text-gray-500 font-normal ml-1">
                        ({{ $t('common.optional') }})
                      </span>
                      <span v-else>*</span>
                    </label>
                    <input
                      id="designatedContact"
                      v-model="form.managerName"
                      type="text"
                      class="input"
                      :class="{ 'input-error': errors.managerName }"
                      :placeholder="form.ownerType === 'individual'
                        ? $t('owner.designatedContactPlaceholder')
                        : getRepresentativePlaceholder()
                      "
                      :required="isNonIndividualOwnerType(form.ownerType)"
                      data-testid="designated-contact-input"
                    />
                    <p v-if="form.ownerType === 'individual'" class="mt-1 text-xs text-gray-500">
                      {{ $t('owner.designatedContactHelp') }}
                    </p>
                    <p v-else class="mt-1 text-xs text-gray-500">
                      {{ $t('owner.managerNameHelp') }}
                    </p>
                    <div v-if="errors.managerName" class="mt-1 text-sm text-red-600">
                      {{ errors.managerName }}
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <!-- Identity Documents Section -->
            <div class="border-t border-gray-200 pt-6">
              <div class="flex items-center mb-4">
                <IdentificationIcon class="h-5 w-5 text-gray-400 mr-2" />
                <h3 class="text-lg font-medium text-gray-900">{{ $t('owner.identityDocuments') }}</h3>
              </div>
              <p class="text-sm text-gray-500 mb-4">
                {{ $t('owner.identityDocumentsDescription') }}
              </p>

              <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
                <!-- Passport Number -->
                <div>
                  <label for="passportNumber" class="label">{{ $t('owner.passportNumber') }}</label>
                  <input
                    id="passportNumber"
                    v-model="form.passportNumber"
                    type="text"
                    class="input"
                    :placeholder="$t('owner.create.enterPassportNumber')"
                    data-testid="passport-number-input"
                  />
                </div>

                <!-- National ID -->
                <div>
                  <label for="nationalId" class="label">{{ $t('owner.nationalId') }}</label>
                  <input
                    id="nationalId"
                    v-model="form.nationalId"
                    type="text"
                    class="input"
                    :placeholder="$t('owner.create.enterNationalId')"
                    data-testid="national-id-input"
                  />
                </div>

                <!-- Tax ID -->
                <div>
                  <label for="taxId" class="label">{{ $t('owner.taxId') }}</label>
                  <input
                    id="taxId"
                    v-model="form.taxId"
                    type="text"
                    class="input"
                    :placeholder="$t('owner.create.enterTaxId')"
                    data-testid="tax-id-input"
                  />
                </div>
              </div>
            </div>

            <!-- Banking — operator can capture 0..N bank accounts at owner setup time.
                 Backend already exposes POST /owners/:id/bank-accounts; this section
                 finally surfaces it in the create flow (per spec §"The Owner's journey"
                 a.1: "The bank account must be registered in the application with all
                 associated references"). Accounts are persisted in a separate pass
                 AFTER the owner is created so each account post can stand alone. -->
            <div class="border-t border-gray-200 pt-6">
              <div class="flex items-center justify-between mb-3">
                <div>
                  <h3 class="text-lg font-medium text-gray-900">{{ $t('owner.create.banking.title') }}</h3>
                  <p class="text-sm text-gray-500">{{ $t('owner.create.banking.subtitle') }}</p>
                </div>
                <button
                  type="button"
                  class="inline-flex items-center gap-1.5 px-3 py-1.5 border border-transparent text-sm font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
                  data-testid="add-bank-account-button"
                  @click="addBankAccount"
                >
                  + {{ $t('owner.create.banking.addAccount') }}
                </button>
              </div>

              <p v-if="form.bankAccounts.length === 0" class="text-sm text-gray-400 italic">
                {{ $t('owner.create.banking.noneYet') }}
              </p>

              <div
                v-for="(account, index) in form.bankAccounts"
                :key="index"
                class="border border-gray-200 rounded-md p-4 mb-3 bg-gray-50"
                :data-testid="`bank-account-card-${index}`"
              >
                <div class="flex items-center justify-between mb-3">
                  <div class="flex items-center gap-3">
                    <span class="text-sm font-medium text-gray-700">
                      {{ $t('owner.create.banking.accountLabel', { n: index + 1 }) }}
                    </span>
                    <label class="flex items-center text-xs text-gray-600">
                      <input
                        v-model="account.isPrimary"
                        type="radio"
                        :value="true"
                        :name="`primary-account`"
                        class="text-primary-600 focus:ring-primary-500 mr-1"
                        :data-testid="`bank-account-primary-${index}`"
                        @change="setPrimaryAccount(index)"
                      />
                      {{ $t('owner.create.banking.markPrimary') }}
                    </label>
                  </div>
                  <button
                    type="button"
                    class="text-sm text-red-600 hover:text-red-800"
                    :data-testid="`bank-account-remove-${index}`"
                    @click="removeBankAccount(index)"
                  >
                    {{ $t('owner.create.banking.remove') }}
                  </button>
                </div>

                <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
                  <div>
                    <label class="label">{{ $t('owner.create.banking.bankName') }} *</label>
                    <input
                      v-model="account.bankName"
                      type="text"
                      class="input"
                      :placeholder="$t('owner.create.banking.bankNamePlaceholder')"
                      :data-testid="`bank-account-bankName-${index}`"
                    />
                    <p v-if="errors[`bankAccounts.${index}.bankName`]" class="mt-1 text-sm text-red-600">
                      {{ errors[`bankAccounts.${index}.bankName`] }}
                    </p>
                  </div>
                  <div>
                    <label class="label">{{ $t('owner.create.banking.accountHolder') }} *</label>
                    <input
                      v-model="account.accountHolderName"
                      type="text"
                      class="input"
                      :placeholder="$t('owner.create.banking.accountHolderPlaceholder')"
                      :data-testid="`bank-account-holder-${index}`"
                    />
                    <p v-if="errors[`bankAccounts.${index}.accountHolderName`]" class="mt-1 text-sm text-red-600">
                      {{ errors[`bankAccounts.${index}.accountHolderName`] }}
                    </p>
                  </div>
                  <div>
                    <label class="label">{{ $t('owner.create.banking.accountNumber') }} *</label>
                    <input
                      v-model="account.accountNumber"
                      type="text"
                      class="input"
                      :placeholder="$t('owner.create.banking.accountNumberPlaceholder')"
                      :data-testid="`bank-account-number-${index}`"
                    />
                    <p v-if="errors[`bankAccounts.${index}.accountNumber`]" class="mt-1 text-sm text-red-600">
                      {{ errors[`bankAccounts.${index}.accountNumber`] }}
                    </p>
                  </div>
                  <div>
                    <label class="label">{{ $t('owner.create.banking.iban') }}</label>
                    <input
                      v-model="account.iban"
                      type="text"
                      class="input"
                      :placeholder="$t('owner.create.banking.ibanPlaceholder')"
                      :data-testid="`bank-account-iban-${index}`"
                    />
                  </div>
                  <div>
                    <label class="label">{{ $t('owner.create.banking.swift') }}</label>
                    <input
                      v-model="account.swift"
                      type="text"
                      class="input"
                      :placeholder="$t('owner.create.banking.swiftPlaceholder')"
                      :data-testid="`bank-account-swift-${index}`"
                    />
                  </div>
                  <div>
                    <label class="label">{{ $t('owner.create.banking.currency') }}</label>
                    <input
                      v-model="account.currency"
                      type="text"
                      class="input"
                      placeholder="XOF"
                      :data-testid="`bank-account-currency-${index}`"
                    />
                  </div>
                </div>
              </div>

              <!-- Partial-failure warning: shown when owner created but at least one
                   account failed to persist. The owner row is good; operator can
                   retry the failed accounts later from the owner detail view. -->
              <div
                v-if="bankAccountErrors.length > 0"
                class="mt-3 rounded-md bg-amber-50 border border-amber-200 p-3"
              >
                <p class="text-sm font-medium text-amber-800">
                  {{ $t('owner.create.banking.partialFailureTitle') }}
                </p>
                <ul class="mt-1 text-xs text-amber-700 list-disc list-inside">
                  <li v-for="(err, i) in bankAccountErrors" :key="i">{{ err }}</li>
                </ul>
              </div>
            </div>

            <!-- Invitation Settings -->
            <div class="bg-blue-50 border border-blue-200 rounded-lg p-4">
              <div class="flex items-start">
                <InformationCircleIcon class="h-5 w-5 text-blue-600 mt-0.5 mr-3 flex-shrink-0" />
                <div>
                  <h3 class="text-sm font-medium text-blue-900">{{ $t('owner.portalAccess') }}</h3>
                  <p class="mt-1 text-sm text-blue-800">
                    {{ $t('owner.create.portalAccessDescription') }}
                  </p>
                  <div class="mt-3">
                    <label class="flex items-center">
                      <input
                        v-model="form.sendInvitation"
                        type="checkbox"
                        class="rounded border-gray-300 text-blue-600 focus:ring-blue-500"
                        data-testid="send-invitation-checkbox"
                      />
                      <span class="ml-2 text-sm text-blue-900">{{ $t('owner.create.sendInvitationImmediately') }}</span>
                    </label>
                  </div>
                </div>
              </div>
            </div>

            <!-- Form Actions -->
            <div class="flex justify-end space-x-4 pt-6 border-t border-gray-200">
              <router-link
                :to="{ name: 'owners-list' }"
                class="btn-outline"
              >
                {{ $t('owner.cancel') }}
              </router-link>

              <button
                type="submit"
                class="btn-primary"
                :disabled="isSubmitting"
                data-testid="create-owner-button"
              >
                <span v-if="!isSubmitting">{{ $t('owner.create.submit') }}</span>
                <span v-else class="flex items-center">
                  <svg class="animate-spin -ml-1 mr-3 h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                    <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                    <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                  </svg>
                  {{ $t('owner.create.submitting') }}
                </span>
              </button>
            </div>

            <!-- Error Display -->
            <div v-if="submitError" class="rounded-md bg-red-50 p-4">
              <div class="flex">
                <ExclamationTriangleIcon class="h-5 w-5 text-red-400" />
                <div class="ml-3">
                  <h3 class="text-sm font-medium text-red-800">{{ $t('common.error') }}</h3>
                  <div class="mt-2 text-sm text-red-700">
                    {{ submitError }}
                  </div>
                </div>
              </div>
            </div>
          </form>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import PhoneInput from '@/shared/components/PhoneInput.vue'
import SalutationSelect from '@/components/common/SalutationSelect.vue'
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  ArrowLeftIcon,
  UserIcon,
  BuildingOfficeIcon,
  ShieldCheckIcon,
  UserGroupIcon,
  UsersIcon,
  ExclamationTriangleIcon,
  InformationCircleIcon,
  IdentificationIcon
} from '@heroicons/vue/24/outline'
import { isNonIndividualOwnerType } from '@/stores/owner'
import { useOwnerStore } from '@/stores/owner'
import type { CreateOwnerRequest } from '@/stores/owner'
import { ownerService } from '@/services/ownerService'

// Minimal shape mirroring the backend CreateBankAccountRequest DTO (snake_case
// is applied at the service layer; we keep camelCase here for Vue ergonomics).
interface BankAccountForm {
  bankName: string
  accountHolderName: string
  accountNumber: string
  iban: string
  swift: string
  currency: string
  isPrimary: boolean
}

function emptyBankAccount(): BankAccountForm {
  return {
    bankName: '',
    accountHolderName: '',
    accountNumber: '',
    iban: '',
    swift: '',
    currency: 'XOF',
    isPrimary: false,
  }
}

// i18n
const { t } = useI18n()

// Router
const router = useRouter()

// Store
const ownerStore = useOwnerStore()

// Form state
const form = reactive<CreateOwnerRequest & { sendInvitation: boolean; bankAccounts: BankAccountForm[] }>({
  firstName: '',
  lastName: '',
  companyName: '',
  managerName: '',
  salutation: '',
  managerSalutation: '',
  email: '',
  phone: '',
  secondaryPhone: '',
  ownerType: 'individual',
  sendInvitation: true,
  // Identity documents (encrypted at rest)
  passportNumber: '',
  nationalId: '',
  taxId: '',
  // Banking — 0..N accounts captured at setup time.
  bankAccounts: [],
})

const errors = ref<Record<string, string>>({})
const isSubmitting = ref(false)
const submitError = ref('')
/** Per-account error messages surfaced after a partial-failure persist. */
const bankAccountErrors = ref<string[]>([])

function addBankAccount() {
  const isFirst = form.bankAccounts.length === 0
  form.bankAccounts.push({ ...emptyBankAccount(), isPrimary: isFirst })
}

function removeBankAccount(index: number) {
  const wasPrimary = form.bankAccounts[index]?.isPrimary
  form.bankAccounts.splice(index, 1)
  // If we removed the primary and there's at least one left, promote the first.
  if (wasPrimary && form.bankAccounts.length > 0) {
    form.bankAccounts[0].isPrimary = true
  }
}

function setPrimaryAccount(index: number) {
  form.bankAccounts.forEach((account, i) => {
    account.isPrimary = i === index
  })
}

// Helper functions for dynamic labels based on owner type
function getEntityNameLabel(): string {
  switch (form.ownerType) {
    case 'company':
      return t('owner.create.entityName.company')
    case 'trust':
      return t('owner.create.entityName.trust')
    case 'partnership':
      return t('owner.create.entityName.partnership')
    case 'joint_tenancy':
      return t('owner.create.entityName.jointTenancy')
    default:
      return t('owner.create.entityName.default')
  }
}

function getEntityNamePlaceholder(): string {
  switch (form.ownerType) {
    case 'company':
      return t('owner.create.entityPlaceholder.company')
    case 'trust':
      return t('owner.create.entityPlaceholder.trust')
    case 'partnership':
      return t('owner.create.entityPlaceholder.partnership')
    case 'joint_tenancy':
      return t('owner.create.entityPlaceholder.jointTenancy')
    default:
      return t('owner.create.entityPlaceholder.default')
  }
}

function getRepresentativeLabel(): string {
  switch (form.ownerType) {
    case 'company':
      return t('owner.create.representative.company')
    case 'trust':
      return t('owner.create.representative.trust')
    case 'partnership':
      return t('owner.create.representative.partnership')
    case 'joint_tenancy':
      return t('owner.create.representative.jointTenancy')
    default:
      return t('owner.create.representative.default')
  }
}

function getRepresentativePlaceholder(): string {
  switch (form.ownerType) {
    case 'company':
      return t('owner.create.representativePlaceholder.company')
    case 'trust':
      return t('owner.create.representativePlaceholder.trust')
    case 'partnership':
      return t('owner.create.representativePlaceholder.partnership')
    case 'joint_tenancy':
      return t('owner.create.representativePlaceholder.jointTenancy')
    default:
      return t('owner.create.representativePlaceholder.default')
  }
}

// Methods
function validateForm() {
  errors.value = {}

  // Validate based on owner type
  if (form.ownerType === 'individual') {
    if (!form.firstName.trim()) {
      errors.value.firstName = t('owner.create.errors.firstNameRequired')
    }

    if (!form.lastName.trim()) {
      errors.value.lastName = t('owner.create.errors.lastNameRequired')
    }
  } else if (isNonIndividualOwnerType(form.ownerType)) {
    // Validate for company, trust, partnership, joint_tenancy
    if (!form.companyName?.trim()) {
      errors.value.companyName = t('owner.create.errors.entityNameRequired', { name: getEntityNameLabel() })
    }

    if (!form.managerName?.trim()) {
      errors.value.managerName = t('owner.create.errors.representativeRequired', { name: getRepresentativeLabel() })
    }
  }

  if (!form.email.trim()) {
    errors.value.email = t('owner.create.errors.emailRequired')
  } else if (!/\S+@\S+\.\S+/.test(form.email)) {
    errors.value.email = t('owner.create.errors.emailInvalid')
  }

  if (!form.ownerType) {
    errors.value.ownerType = t('owner.create.errors.ownerTypeRequired')
  }

  // Banking section — only validate populated accounts. Empty list is allowed
  // (operators can add accounts later from the owner detail view).
  form.bankAccounts.forEach((account, index) => {
    if (!account.bankName.trim()) {
      errors.value[`bankAccounts.${index}.bankName`] = t('owner.create.banking.errors.bankNameRequired')
    }
    if (!account.accountHolderName.trim()) {
      errors.value[`bankAccounts.${index}.accountHolderName`] = t('owner.create.banking.errors.accountHolderRequired')
    }
    if (!account.accountNumber.trim()) {
      errors.value[`bankAccounts.${index}.accountNumber`] = t('owner.create.banking.errors.accountNumberRequired')
    }
  })
}

async function handleSubmit() {
  validateForm()

  if (Object.keys(errors.value).length > 0) {
    return
  }

  isSubmitting.value = true
  submitError.value = ''
  bankAccountErrors.value = []

  try {
    // Step 1: create the owner. The store strips fields it doesn't recognise
    // (e.g. our bankAccounts list) before posting to the backend, so this
    // call only persists the owner identity.
    const owner = await ownerStore.createOwner(form)

    // Step 2: persist each bank account in a separate POST. We tolerate
    // partial failures — the owner already exists, and the operator can
    // retry failed accounts later from the owner detail view. We collect
    // per-account errors so the operator sees what to retry.
    const ownerId = (owner as { id?: string } | undefined)?.id
    if (ownerId && form.bankAccounts.length > 0) {
      for (let i = 0; i < form.bankAccounts.length; i++) {
        const account = form.bankAccounts[i]
        try {
          await ownerService.createBankAccount(ownerId, account)
        } catch (err: any) {
          bankAccountErrors.value.push(
            t('owner.create.banking.errors.persistFailed', {
              n: i + 1,
              detail: err?.message || 'unknown error',
            }),
          )
        }
      }
    }

    // Navigate even on partial bank-account failure — the owner exists and
    // bankAccountErrors is rendered in the form so the operator sees the gap.
    if (bankAccountErrors.value.length === 0) {
      router.push({ name: 'owners-list' })
    }
  } catch (error: any) {
    submitError.value = error.message || t('owner.create.errors.submitFailed')
  } finally {
    isSubmitting.value = false
  }
}
</script>
