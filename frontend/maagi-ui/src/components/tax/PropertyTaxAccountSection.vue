<template>
  <div class="property-tax-account-section">
    <!-- Section Header -->
    <div class="flex items-center justify-between mb-4">
      <div>
        <h3 class="text-lg font-semibold text-gray-900">
          {{ $t('tax.propertyTaxAccount.plural') }}
        </h3>
        <p class="mt-1 text-sm text-gray-600">
          {{ $t('tax.propertyTaxAccount.subtitle') }}
        </p>
      </div>
      <button
        v-if="canManageTax && ownerAccounts.length === 0"
        @click="showCreateModal = true"
        class="inline-flex items-center px-3 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
        :aria-label="$t('tax.propertyTaxAccount.actions.create')"
      >
        <svg class="h-4 w-4 mr-1" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
        </svg>
        {{ $t('tax.propertyTaxAccount.actions.create') }}
      </button>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="flex justify-center items-center py-8">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="bg-red-50 border border-red-200 rounded-lg p-4">
      <div class="flex">
        <div class="flex-shrink-0">
          <svg class="h-5 w-5 text-red-400" viewBox="0 0 20 20" fill="currentColor">
            <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd" />
          </svg>
        </div>
        <div class="ml-3">
          <p class="text-sm text-red-700">{{ error }}</p>
        </div>
      </div>
    </div>

    <!-- Empty State -->
    <div v-else-if="ownerAccounts.length === 0" class="text-center py-8 bg-gray-50 rounded-lg border-2 border-dashed border-gray-300">
      <svg class="mx-auto h-10 w-10 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
      </svg>
      <h3 class="mt-2 text-sm font-medium text-gray-900">
        {{ $t('tax.propertyTaxAccount.noAccountsForOwner') }}
      </h3>
      <p class="mt-1 text-xs text-gray-500">
        {{ $t('tax.propertyTaxAccount.createFirst') }}
      </p>
      <div class="mt-4">
        <button
          v-if="canManageTax"
          @click="showCreateModal = true"
          class="inline-flex items-center px-3 py-2 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
        >
          <svg class="h-4 w-4 mr-1" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
          </svg>
          {{ $t('tax.propertyTaxAccount.actions.create') }}
        </button>
      </div>
    </div>

    <!-- Accounts List -->
    <div v-else class="space-y-3">
      <div
        v-for="account in ownerAccounts"
        :key="account.id"
        class="bg-white border border-gray-200 rounded-lg p-4 hover:shadow-md transition-shadow"
      >
        <div class="flex items-start justify-between">
          <div class="flex-1 min-w-0">
            <!-- Jurisdiction -->
            <div class="flex items-center gap-2 mb-2">
              <h4 class="text-sm font-semibold text-gray-900 truncate">
                {{ account.jurisdiction_name }}
              </h4>
              <span
                :class="getStatusBadgeClass(account.status)"
                class="px-2 py-0.5 inline-flex text-xs leading-4 font-semibold rounded"
              >
                {{ $t(`tax.propertyTaxAccount.status.${account.status}`) }}
              </span>
            </div>

            <!-- Details Grid -->
            <dl class="grid grid-cols-1 sm:grid-cols-2 gap-x-4 gap-y-2 text-xs">
              <div>
                <dt class="text-gray-500">
                  {{ $t('tax.propertyTaxAccount.fields.jurisdictionCode') }}
                </dt>
                <dd class="text-gray-900 font-medium">
                  {{ account.jurisdiction_code }}
                </dd>
              </div>
              <div>
                <dt class="text-gray-500">
                  {{ $t('tax.propertyTaxAccount.fields.managementType') }}
                </dt>
                <dd class="text-gray-900 font-medium">
                  {{ $t(`tax.propertyTaxAccount.managementType.${account.current_management_type || 'self'}`) }}
                </dd>
              </div>
              <div>
                <dt class="text-gray-500 flex items-center gap-1">
                  {{ $t('tax.propertyTaxAccount.fields.accountNumber') }}
                  <svg class="h-3 w-3 text-amber-500" viewBox="0 0 20 20" fill="currentColor" :title="$t('common.sensitiveData')">
                    <path fill-rule="evenodd" d="M5 9V7a5 5 0 0110 0v2a2 2 0 012 2v5a2 2 0 01-2 2H5a2 2 0 01-2-2v-5a2 2 0 012-2zm8-2v2H7V7a3 3 0 016 0z" clip-rule="evenodd" />
                  </svg>
                </dt>
                <dd class="text-gray-900 font-mono">
                  <span v-if="account.has_account_number">****{{ account.account_number_last4 }}</span>
                  <span v-else class="text-gray-400 italic">{{ $t('common.notSelected') }}</span>
                </dd>
              </div>
              <div v-if="account.registration_date">
                <dt class="text-gray-500">
                  {{ $t('tax.propertyTaxAccount.fields.registrationDate') }}
                </dt>
                <dd class="text-gray-900">
                  {{ formatDate(account.registration_date) }}
                </dd>
              </div>
            </dl>
          </div>

          <!-- Actions -->
          <div class="flex items-center gap-1 ml-4">
            <button
              @click="viewAccount(account)"
              class="p-2 text-gray-400 hover:text-primary-600 rounded-md hover:bg-gray-100"
              :title="$t('tax.propertyTaxAccount.actions.view')"
              :aria-label="$t('tax.propertyTaxAccount.actions.view')"
            >
              <svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" />
              </svg>
            </button>
            <button
              v-if="canManageTax"
              @click="editAccount(account)"
              class="p-2 text-gray-400 hover:text-gray-600 rounded-md hover:bg-gray-100"
              :title="$t('tax.propertyTaxAccount.actions.edit')"
              :aria-label="$t('tax.propertyTaxAccount.actions.edit')"
            >
              <svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z" />
              </svg>
            </button>
          </div>
        </div>
      </div>

      <!-- View All Link (if many accounts) -->
      <div v-if="ownerAccounts.length >= 3" class="text-center pt-2">
        <button
          @click="$emit('viewAll')"
          class="text-sm text-primary-600 hover:text-primary-700 font-medium"
        >
          {{ $t('tax.propertyTaxAccount.viewAll') }}
        </button>
      </div>
    </div>

    <!-- Modals -->
    <PropertyTaxAccountForm
      v-if="showCreateModal || showEditModal"
      :visible="showCreateModal || showEditModal"
      :account="editingAccount"
      :owner-id="ownerId"
      @close="closeModals"
      @saved="handleAccountSaved"
    />

    <PropertyTaxAccountDetail
      v-if="showDetailModal"
      :visible="showDetailModal"
      :account-id="selectedAccountId"
      @close="closeModals"
      @edit="editAccount"
      @deleted="handleAccountDeleted"
    />
  </div>
</template>

<script setup lang="ts">
import { useTaxPermissions } from '@/features/property-tax/composables/useTaxPermissions'
import { ref, onMounted, computed } from 'vue'
import { usePropertyTaxAccount } from '@/composables/usePropertyTaxAccount'
import type { PropertyTaxAccountResponse } from '@/types/propertyTaxAccount'
import PropertyTaxAccountForm from './PropertyTaxAccountForm.vue'
import PropertyTaxAccountDetail from './PropertyTaxAccountDetail.vue'
import { useToast } from '@/composables/useToast'
import { useI18n } from 'vue-i18n'
import { formatCalendarDate } from '@/utils/date'

interface Props {
  ownerId: string
  limit?: number // Limit number of accounts to show (default: all)
}

interface Emits {
  (event: 'viewAll'): void
  (event: 'accountsLoaded', count: number): void
}

const props = withDefaults(defineProps<Props>(), {
  limit: 0 // 0 means no limit
})

const emit = defineEmits<Emits>()

const { t } = useI18n()
const toast = useToast()
const { canManageTax } = useTaxPermissions()

// Composables
const {
  isLoading,
  error,
  getAccountsByOwner
} = usePropertyTaxAccount()

// Local state
const ownerAccounts = ref<PropertyTaxAccountResponse[]>([])
const showCreateModal = ref(false)
const showEditModal = ref(false)
const showDetailModal = ref(false)
const editingAccount = ref<PropertyTaxAccountResponse | null>(null)
const selectedAccountId = ref<string>('')

// Methods
const loadAccounts = async () => {
  try {
    const result = await getAccountsByOwner(props.ownerId)

    // Apply limit if specified
    ownerAccounts.value = props.limit > 0
      ? result.accounts.slice(0, props.limit)
      : result.accounts

    emit('accountsLoaded', result.total)
  } catch (err: any) {
    toast.error(t('tax.propertyTaxAccount.messages.loadError'))
  }
}

const formatDate = (dateStr?: string) => {
  return formatCalendarDate(dateStr)
}

const getStatusBadgeClass = (status: string) => {
  switch (status) {
    case 'active':
      return 'bg-green-100 text-green-800'
    case 'suspended':
      return 'bg-yellow-100 text-yellow-800'
    case 'closed':
      return 'bg-gray-100 text-gray-800'
    default:
      return 'bg-gray-100 text-gray-800'
  }
}

const viewAccount = (account: PropertyTaxAccountResponse) => {
  selectedAccountId.value = account.id
  showDetailModal.value = true
}

const editAccount = (account: PropertyTaxAccountResponse) => {
  editingAccount.value = account
  showEditModal.value = true
  showDetailModal.value = false
}

const closeModals = () => {
  showCreateModal.value = false
  showEditModal.value = false
  showDetailModal.value = false
  editingAccount.value = null
  selectedAccountId.value = ''
}

const handleAccountSaved = () => {
  closeModals()
  loadAccounts()
}

const handleAccountDeleted = () => {
  closeModals()
  loadAccounts()
}

// Lifecycle
onMounted(() => {
  loadAccounts()
})
</script>

<style scoped>
.property-tax-account-section {
  @apply space-y-4;
}
</style>
