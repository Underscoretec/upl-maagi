<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import {
  User,
  Scale,
  Plus,
  Trash2,
  Users as UsersIcon,
} from 'lucide-vue-next'
import { ownerApi } from '@/services/ownerApi'
import type { Owner, UpdateOwnerInput, OwnerAddress, TaxInfo, BankAccount, CreateBankAccountInput } from '@/types/owner'
import PageHeader from '@/components/ui/PageHeader.vue'
import FormFixedFooter from '@/components/ui/FormFixedFooter.vue'
import RequiredField from '@/components/ui/RequiredField.vue'
import Icon from '@/components/ui/Icon.vue'
import PhoneInputWithCountry from '@/components/owners/PhoneInputWithCountry.vue'
import { useToast } from '@/composables/useToast'
import { normalizePhoneNumber } from '@/utils/phone'
const route = useRoute()
const router = useRouter()
const { t } = useTranslation()
const { success, error: showError } = useToast()

// State
const owner = ref<Owner | null>(null)
const isLoading = ref(true)
const isSaving = ref(false)
const bankAccounts = ref<BankAccount[]>([])
const isLoadingBank = ref(false)
const showAddBankForm = ref(false)
const isAddingBank = ref(false)
const deletingBankId = ref<string | null>(null)
const newBankAccountData = reactive<CreateBankAccountInput & { currency?: string }>({
  account_holder_name: '',
  bank_name: '',
  account_number: '',
  bank_code: '',
  iban: '',
  swift: '',
  account_type: 'bank',
  currency: 'XOF',
  is_primary: true,
  notes: '',
})

// Form data
const formData = reactive<UpdateOwnerInput & { owner_type?: string; tax_info?: TaxInfo & { tax_jurisdiction?: string } }>({
  first_name: '',
  last_name: '',
  company_name: '',
  manager_name: '',
  email: '',
  phone: '',
  owner_type: 'individual',
  status: 'active',
  address: {
    street: '',
    city: '',
    region: '',
    postal_code: '',
    country: '',
  } as OwnerAddress,
  tax_info: {
    tax_id: '',
    tax_type: '',
    tax_rate: undefined,
    tax_jurisdiction: '',
  } as TaxInfo & { tax_jurisdiction?: string },
  metadata: {},
})

// Computed
const ownerName = computed(() => {
  if (!owner.value) return ''
  if (owner.value.owner_type === 'company' && owner.value.company_name) {
    return owner.value.company_name
  }
  return `${owner.value.first_name} ${owner.value.last_name}`
})

// Methods
const fetchOwner = async () => {
  isLoading.value = true
  try {
    const id = route.params.id as string
    owner.value = await ownerApi.getOwnerById(id)

    // Populate form with owner data
    if (owner.value) {
      formData.first_name = owner.value.first_name || ''
      formData.last_name = owner.value.last_name || ''
      formData.company_name = owner.value.company_name || ''
      formData.manager_name = owner.value.manager_name || ''
      formData.email = owner.value.email || ''
      formData.phone = owner.value.phone || ''
      formData.owner_type = owner.value.owner_type || 'individual'
      formData.status = owner.value.status || 'active'

      if (owner.value.address) {
        formData.address = {
          street: owner.value.address.street || '',
          city: owner.value.address.city || '',
          region: owner.value.address.region || '',
          postal_code: owner.value.address.postal_code || '',
          country: owner.value.address.country || '',
        }
      }

      if (owner.value.tax_info) {
        formData.tax_info = {
          tax_id: owner.value.tax_info.tax_id || '',
          tax_type: owner.value.tax_info.tax_type || '',
          tax_rate: owner.value.tax_info.tax_rate,
          tax_jurisdiction: ((owner.value.tax_info as unknown) as { tax_jurisdiction?: string }).tax_jurisdiction || '',
        }
      }

      formData.metadata = owner.value.metadata || {}
    }
    if (owner.value) {
      isLoadingBank.value = true
      try {
        bankAccounts.value = await ownerApi.getBankAccounts(owner.value.id)
      } catch {
        bankAccounts.value = []
      } finally {
        isLoadingBank.value = false
      }
    }
  } catch (error) {
    console.error('Failed to fetch owner:', error)
    showError('Failed to load owner data')
    router.push('/owner-management')
  } finally {
    isLoading.value = false
  }
}

const refreshBankAccounts = async () => {
  if (!owner.value) return
  isLoadingBank.value = true
  try {
    bankAccounts.value = await ownerApi.getBankAccounts(owner.value.id)
  } catch {
    bankAccounts.value = []
  } finally {
    isLoadingBank.value = false
  }
}

const resetNewBankForm = () => {
  newBankAccountData.account_holder_name = ''
  newBankAccountData.bank_name = ''
  newBankAccountData.account_number = ''
  newBankAccountData.bank_code = ''
  newBankAccountData.iban = ''
  newBankAccountData.swift = ''
  newBankAccountData.account_type = 'bank'
  newBankAccountData.currency = 'XOF'
  newBankAccountData.is_primary = true
  newBankAccountData.notes = ''
  showAddBankForm.value = false
}

const handleAddBankAccount = async () => {
  if (!owner.value || !newBankAccountData.bank_name?.trim() || !newBankAccountData.account_number?.trim()) {
    showError(t('owners.edit.bankAccountRequired', 'Bank name and account number are required'))
    return
  }
  isAddingBank.value = true
  try {
    const validAccountTypes = ['bank', 'mobile_money', 'cash', 'other'] as const
    const accountType = validAccountTypes.includes(newBankAccountData.account_type as typeof validAccountTypes[number])
      ? newBankAccountData.account_type
      : 'bank'
    await ownerApi.createBankAccount(owner.value.id, {
      ...newBankAccountData,
      account_type: accountType,
    })
    success(t('owners.edit.bankAccountAdded', 'Bank account added'))
    resetNewBankForm()
    await refreshBankAccounts()
  } catch (err) {
    console.error('Failed to add bank account:', err)
    showError(t('owners.edit.bankAccountAddFailed', 'Failed to add bank account'))
  } finally {
    isAddingBank.value = false
  }
}

const handleDeleteBankAccount = async (account: BankAccount) => {
  if (!owner.value || !account.id) return
  const confirmed = window.confirm(
    t('owners.edit.deleteBankConfirm', 'Remove this bank account? This cannot be undone.')
  )
  if (!confirmed) return
  deletingBankId.value = account.id
  try {
    await ownerApi.deleteBankAccount(owner.value.id, account.id)
    success(t('owners.edit.bankAccountDeleted', 'Bank account removed'))
    await refreshBankAccounts()
  } catch (err) {
    console.error('Failed to delete bank account:', err)
    showError(t('owners.edit.bankAccountDeleteFailed', 'Failed to remove bank account'))
  } finally {
    deletingBankId.value = null
  }
}

const maskAccountNumber = (num: string | undefined) => {
  if (!num || num.length < 4) return '****'
  return `****${num.slice(-4)}`
}

const handleSave = async () => {
  if (!owner.value) return

  isSaving.value = true
  try {
    // Normalize phone number before sending (remove formatting characters)
    const normalizedFormData = {
      ...formData,
      phone: formData.phone ? normalizePhoneNumber(formData.phone) : undefined,
    }

    await ownerApi.updateOwner(owner.value.id, normalizedFormData)
    success(t('owners.edit.successMessage'))
    router.push(`/owner-management/${owner.value.id}`)
  } catch (err) {
    console.error('Failed to update owner:', err)
    showError(t('owners.edit.errorMessage'))
  } finally {
    isSaving.value = false
  }
}

const handleCancel = () => {
  router.push(`/owner-management/${route.params.id}`)
}

const getOwnerTypeIcon = (type: string) => {
  switch (type) {
    case 'individual':
      return User
    case 'company':
      return 'mdi:office-building-outline'
    case 'trust':
      return Scale
    case 'partnership':
      return UsersIcon
    default:
      return User
  }
}

onMounted(() => {
  fetchOwner()
})
</script>

<template>
  <div class="bg-zinc-50">
    <!-- Header -->
    <div
      class="sticky -top-6 z-10 bg-white border-b border-zinc-200 -mx-4 sm:-mx-6 lg:-mx-8 px-4 sm:px-6 lg:px-8 pt-6 pb-4"
    >
      <PageHeader
        :title="t('owners.edit.title')"
        :description="owner ? `${t('owners.edit.subtitle')} ${ownerName}` : ''"
        :breadcrumbs="[{ label: t('owners.title', 'Owners'), path: '/owners' }, { label: t('owners.edit.title') }]"
      >
        <template #actions>
          <button
            @click="handleCancel"
            class="px-4 py-2 text-sm font-semibold uppercase tracking-wider text-zinc-500 bg-white border border-zinc-200 rounded-lg hover:bg-zinc-50 hover:text-zinc-900 transition-colors"
          >
            {{ t('owners.edit.backToDetails') }}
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
    <div v-else-if="owner" class="max-w-4xl mx-auto px-6 py-8 pb-32">
      <form @submit.prevent="handleSave" class="space-y-6">
        <!-- Owner Type (same card style as onboarding step 1) -->
        <div class="bg-white border border-zinc-200 rounded-xl shadow-sm overflow-hidden">
          <div class="px-6 py-5 border-b border-zinc-100">
            <h2 class="text-xl font-bold text-zinc-900">
              {{ t('owners.edit.ownerTypeSection') }}
            </h2>
          </div>
          <div class="p-6">
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <button
                v-for="type in ['individual', 'company', 'trust', 'partnership']"
                :key="type"
                type="button"
                @click="formData.owner_type = type as any"
                :class="[
                  'p-6 border-2 rounded-lg text-left transition-all',
                  formData.owner_type === type
                    ? 'border-zinc-900 bg-zinc-50'
                    : 'border-zinc-200 hover:border-zinc-300',
                ]"
              >
                <component
                  v-if="typeof getOwnerTypeIcon(type) !== 'string'"
                  :is="getOwnerTypeIcon(type)"
                  :class="[
                    'h-8 w-8 mb-3',
                    formData.owner_type === type ? 'text-zinc-900' : 'text-zinc-400',
                  ]"
                />
                <Icon
                  v-else
                  :icon="typeof getOwnerTypeIcon(type) === 'string' ? getOwnerTypeIcon(type) as string : 'lucide:user'"
                  :size="32"
                  :class="`mb-3 ${formData.owner_type === type ? 'text-zinc-900' : 'text-zinc-400'}`"
                />
                <h3 class="font-semibold text-zinc-900 mb-1">
                  {{ t(`owners.onboarding.ownerTypeSelect.${type}.title`) }}
                </h3>
                <p class="text-sm text-zinc-500">
                  {{ t(`owners.onboarding.ownerTypeSelect.${type}.description`) }}
                </p>
              </button>
            </div>
          </div>
        </div>

        <!-- Basic Information (same as onboarding step 2) -->
        <div class="bg-white border border-zinc-200 rounded-xl shadow-sm overflow-hidden">
          <div class="px-6 py-5 border-b border-zinc-100">
            <h2 class="text-xl font-bold text-zinc-900">
              {{ t('owners.edit.basicInfoSection') }}
            </h2>
          </div>
          <div class="p-6 space-y-6">
            <template v-if="formData.owner_type === 'individual'">
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-6">
                <div>
                  <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                    {{ t('owners.onboarding.basicInfo.firstName') }}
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
                    {{ t('owners.onboarding.basicInfo.lastName') }}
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
                  {{ t('owners.onboarding.basicInfo.companyName') }}
                  <RequiredField :required="true" />
                </label>
                <input
                  v-model="formData.company_name"
                  type="text"
                  required
                  class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
                />
              </div>
              <div>
                <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                  {{ t('owners.onboarding.basicInfo.managerName') }}
                </label>
                <input
                  v-model="formData.manager_name"
                  type="text"
                  class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
                />
              </div>
            </template>

            <div class="grid grid-cols-1 sm:grid-cols-2 gap-6">
              <div>
                <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                  {{ t('owners.onboarding.basicInfo.email') }}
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
                  {{ t('owners.onboarding.basicInfo.phone') }}
                  <RequiredField :required="true" />
                </label>
                <PhoneInputWithCountry
                  :model-value="formData.phone ?? ''"
                  :required="true"
                  @update:model-value="formData.phone = $event"
                />
              </div>
            </div>

            <div class="pt-2 border-t border-zinc-100">
              <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                {{ t('owners.onboarding.basicInfo.status') }}
                <RequiredField :required="true" />
              </label>
              <select
                v-model="formData.status"
                class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
              >
                <option value="active">{{ t('owners.status.active') }}</option>
                <option value="inactive">{{ t('owners.status.inactive') }}</option>
                <option value="suspended">{{ t('owners.status.suspended') }}</option>
              </select>
            </div>
          </div>
        </div>

        <!-- Address (same as onboarding step 3) -->
        <div class="bg-white border border-zinc-200 rounded-xl shadow-sm overflow-hidden">
          <div class="px-6 py-5 border-b border-zinc-100">
            <h2 class="text-xl font-bold text-zinc-900">
              {{ t('owners.edit.addressSection') }}
            </h2>
          </div>
          <div class="p-6 space-y-6">
            <div>
              <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                {{ t('owners.onboarding.contactInfo.street') }}
              </label>
              <input
                v-model="formData.address!.street"
                type="text"
                class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
              />
            </div>
            <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
              <div>
                <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                  {{ t('owners.onboarding.contactInfo.city') }}
                </label>
                <input
                  v-model="formData.address!.city"
                  type="text"
                  class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
                />
              </div>
              <div>
                <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                  {{ t('owners.onboarding.contactInfo.region') }}
                </label>
                <input
                  v-model="formData.address!.region"
                  type="text"
                  class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
                />
              </div>
              <div>
                <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                  {{ t('owners.onboarding.contactInfo.postalCode') }}
                </label>
                <input
                  v-model="formData.address!.postal_code"
                  type="text"
                  class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
                />
              </div>
            </div>
            <div class="pt-2 border-t border-zinc-100">
              <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                {{ t('owners.onboarding.contactInfo.country') }}
              </label>
              <input
                v-model="formData.address!.country"
                type="text"
                class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
              />
            </div>
          </div>
        </div>

        <!-- Tax Information (same as onboarding step 4) -->
        <div class="bg-white border border-zinc-200 rounded-xl shadow-sm overflow-hidden">
          <div class="px-6 py-5 border-b border-zinc-100">
            <h2 class="text-xl font-bold text-zinc-900">
              {{ t('owners.edit.taxSection') }}
            </h2>
            <p class="text-sm text-zinc-500 mt-1">
              {{ t('owners.onboarding.taxInfo.optional') }}
            </p>
          </div>
          <div class="p-6">
            <div class="grid grid-cols-1 sm:grid-cols-3 gap-6">
              <div class="sm:col-span-2">
                <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                  {{ t('owners.onboarding.taxInfo.taxId') }}
                </label>
                <input
                  v-model="formData.tax_info!.tax_id"
                  type="text"
                  class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
                />
              </div>
              <div>
                <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                  {{ t('owners.onboarding.taxInfo.taxType') }}
                </label>
                <input
                  v-model="formData.tax_info!.tax_type"
                  type="text"
                  class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
                />
              </div>
            </div>
            <div class="grid grid-cols-1 sm:grid-cols-3 gap-6 mt-6">
              <div>
                <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                  {{ t('owners.onboarding.taxInfo.taxRate') }} (%)
                </label>
                <input
                  v-model.number="formData.tax_info!.tax_rate"
                  type="number"
                  step="0.01"
                  min="0"
                  max="100"
                  class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
                />
              </div>
              <div class="sm:col-span-2">
                <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                  {{ t('owners.edit.taxJurisdiction') }}
                </label>
                <input
                  v-model="formData.tax_info!.tax_jurisdiction"
                  type="text"
                  class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
                />
              </div>
            </div>
          </div>
        </div>

        <!-- Bank Accounts (same card style as onboarding step 5/6) -->
        <div class="bg-white border border-zinc-200 rounded-xl shadow-sm overflow-hidden">
          <div class="px-6 py-5 border-b border-zinc-100 flex items-center justify-between">
            <h2 class="text-xl font-bold text-zinc-900">
              {{ t('owners.edit.bankAccountsSection', 'Bank accounts') }}
            </h2>
            <button
              v-if="!showAddBankForm"
              type="button"
              @click="showAddBankForm = true"
              class="inline-flex items-center gap-2 px-4 py-2 text-sm font-semibold uppercase tracking-wider text-primary bg-white border border-zinc-200 rounded-lg hover:bg-zinc-50 transition-colors"
            >
              <Plus class="w-4 h-4" />
              {{ t('owners.edit.addBankAccount', 'Add bank account') }}
            </button>
          </div>
          <div class="p-6 space-y-4">
            <div v-if="isLoadingBank" class="text-sm text-zinc-500 py-2">
              {{ t('common.labels.loading', 'Loading...') }}
            </div>
            <template v-else-if="bankAccounts.length === 0 && !showAddBankForm">
              <p class="text-sm text-zinc-500">
                {{ t('owners.edit.noBankAccounts', 'No bank accounts. Add one for payouts.') }}
              </p>
            </template>
            <ul v-else-if="bankAccounts.length > 0" class="space-y-3">
              <li
                v-for="acc in bankAccounts"
                :key="acc.id"
                class="flex items-center justify-between py-2 px-3 rounded-lg border border-zinc-200 bg-zinc-50"
              >
                <div class="text-sm">
                  <span class="font-medium text-zinc-900">{{ acc.bank_name || '—' }}</span>
                  <span class="text-zinc-500 ml-2">{{ maskAccountNumber(acc.account_number) }}</span>
                  <span v-if="acc.account_type" class="text-zinc-500 ml-2 text-xs">({{ acc.account_type }})</span>
                </div>
                <button
                  type="button"
                  @click="handleDeleteBankAccount(acc)"
                  :disabled="deletingBankId === acc.id"
                  class="p-2 text-red-600 hover:bg-red-50 rounded-lg transition-colors disabled:opacity-50"
                  :title="t('owners.edit.deleteBankAccount', 'Remove bank account')"
                >
                  <Trash2 class="w-4 h-4" />
                </button>
              </li>
            </ul>

            <!-- Add bank account form (onboarding-style labels and inputs) -->
            <div
              v-if="showAddBankForm"
              class="mt-4 p-6 rounded-xl border border-zinc-200 bg-zinc-50 space-y-4"
            >
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-6">
                <div>
                  <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">{{ t('owners.onboarding.bankAccount.accountHolderName') }}</label>
                  <input
                    v-model="newBankAccountData.account_holder_name"
                    type="text"
                    class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
                  />
                </div>
                <div>
                  <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">{{ t('owners.onboarding.bankAccount.bankName') }}</label>
                  <input
                    v-model="newBankAccountData.bank_name"
                    type="text"
                    class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
                  />
                </div>
              </div>
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-6">
                <div>
                  <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">{{ t('owners.onboarding.bankAccount.accountNumber') }}</label>
                  <input
                    v-model="newBankAccountData.account_number"
                    type="text"
                    class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white font-mono"
                  />
                </div>
                <div>
                  <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">{{ t('owners.onboarding.bankAccount.accountType') }}</label>
                  <select
                    v-model="newBankAccountData.account_type"
                    class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
                  >
                    <option value="bank">{{ t('owners.onboarding.bankAccount.accountTypeBank') }}</option>
                    <option value="mobile_money">{{ t('owners.onboarding.bankAccount.accountTypeMobileMoney') }}</option>
                    <option value="cash">{{ t('owners.onboarding.bankAccount.accountTypeCash') }}</option>
                    <option value="other">{{ t('owners.onboarding.bankAccount.accountTypeOther') }}</option>
                  </select>
                </div>
              </div>
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-6">
                <div>
                  <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">{{ t('owners.onboarding.bankAccount.iban') }}</label>
                  <input
                    v-model="newBankAccountData.iban"
                    type="text"
                    class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white font-mono"
                  />
                </div>
                <div>
                  <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">{{ t('owners.onboarding.bankAccount.currency') }}</label>
                  <input
                    v-model="newBankAccountData.currency"
                    type="text"
                    class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
                  />
                </div>
              </div>
              <div>
                <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">{{ t('owners.onboarding.bankAccount.notes') }}</label>
                <textarea
                  v-model="newBankAccountData.notes"
                  rows="2"
                  class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white resize-y"
                />
              </div>
              <div class="flex items-center gap-2 pt-2">
                <button
                  type="button"
                  @click="handleAddBankAccount"
                  :disabled="isAddingBank || !newBankAccountData.bank_name?.trim() || !newBankAccountData.account_number?.trim()"
                  class="inline-flex items-center gap-2 px-6 py-2.5 rounded-lg text-sm font-semibold bg-primary text-white hover:bg-primary-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                >
                  {{ isAddingBank ? t('common.buttons.creating', 'Adding…') : t('owners.edit.saveBankAccount', 'Save bank account') }}
                </button>
                <button
                  type="button"
                  @click="resetNewBankForm"
                  :disabled="isAddingBank"
                  class="inline-flex items-center gap-2 px-4 py-2.5 rounded-lg text-sm font-semibold uppercase tracking-wider text-zinc-500 bg-white border border-zinc-200 hover:bg-zinc-50 disabled:opacity-50 transition-colors"
                >
                  {{ t('common.buttons.cancel', 'Cancel') }}
                </button>
              </div>
            </div>
          </div>
        </div>

        <FormFixedFooter
          :left-label="t('owners.edit.backToDetails')"
          :right-label="isSaving ? t('owners.edit.saving') : t('owners.edit.saveChanges')"
          :right-loading="isSaving"
          :right-disabled="isSaving"
          @left-click="handleCancel"
          @right-click="handleSave"
        />
      </form>
    </div>
  </div>
</template>

<style scoped>
.onboarding-input:focus {
  outline: none;
  box-shadow: 0 0 0 2px rgb(6 44 37 / 0.2);
  border-color: #2563EB;
}
</style>
