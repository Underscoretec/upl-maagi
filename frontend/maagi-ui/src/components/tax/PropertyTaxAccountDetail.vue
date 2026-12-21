<template>
  <TransitionRoot as="template" :show="visible">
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
        <div class="fixed inset-0 bg-black bg-opacity-25 transition-opacity" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4 text-center">
          <TransitionChild
            as="template"
            enter="ease-out duration-300"
            enter-from="opacity-0 scale-95"
            enter-to="opacity-100 scale-100"
            leave="ease-in duration-200"
            leave-from="opacity-100 scale-100"
            leave-to="opacity-0 scale-95"
          >
            <DialogPanel class="w-full max-w-3xl transform overflow-hidden rounded-2xl bg-white text-left align-middle shadow-xl transition-all">
              <!-- Loading State -->
              <div v-if="isLoading" class="p-6">
                <div class="flex justify-center items-center py-12">
                  <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
                </div>
              </div>

              <!-- Error State -->
              <div v-else-if="error" class="p-6">
                <div class="bg-red-50 border border-red-200 rounded-lg p-4">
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
              </div>

              <!-- Content -->
              <div v-else-if="account" class="p-6">
                <!-- Header -->
                <div class="flex items-start justify-between mb-6">
                  <div>
                    <DialogTitle as="h3" class="text-lg font-medium leading-6 text-gray-900">
                      {{ $t('tax.propertyTaxAccount.singular') }}
                    </DialogTitle>
                    <p class="mt-1 text-sm text-gray-500">
                      {{ account.jurisdiction_name }}
                    </p>
                  </div>
                  <span
                    :class="getStatusBadgeClass(account.status)"
                    class="px-3 py-1 inline-flex text-sm leading-5 font-semibold rounded-full"
                  >
                    {{ $t(`tax.propertyTaxAccount.status.${account.status}`) }}
                  </span>
                </div>

                <!-- Account Details -->
                <div class="space-y-6">
                  <!-- Basic Information -->
                  <div class="bg-gray-50 rounded-lg p-4">
                    <h4 class="text-sm font-semibold text-gray-900 mb-4">
                      {{ $t('common.basicInfo') }}
                    </h4>
                    <dl class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                      <div>
                        <dt class="text-xs font-medium text-gray-500">
                          {{ $t('tax.propertyTaxAccount.fields.ownerCode') }}
                        </dt>
                        <dd class="mt-1 text-sm text-gray-900">
                          {{ ownerDisplayName }}
                        </dd>
                      </div>
                      <div>
                        <dt class="text-xs font-medium text-gray-500">
                          {{ $t('tax.propertyTaxAccount.fields.jurisdictionCode') }}
                        </dt>
                        <dd class="mt-1 text-sm text-gray-900">
                          {{ account.jurisdiction_code }}
                        </dd>
                      </div>
                      <div>
                        <dt class="text-xs font-medium text-gray-500">
                          {{ $t('tax.propertyTaxAccount.fields.managementType') }}
                        </dt>
                        <dd class="mt-1 text-sm text-gray-900">
                          {{ $t(`tax.propertyTaxAccount.managementType.${account.current_management_type || 'self'}`) }}
                        </dd>
                      </div>
                      <div>
                        <dt class="text-xs font-medium text-gray-500">
                          {{ $t('tax.propertyTaxAccount.fields.registrationDate') }}
                        </dt>
                        <dd class="mt-1 text-sm text-gray-900">
                          {{ formatDate(account.registration_date) }}
                        </dd>
                      </div>
                    </dl>
                  </div>

                  <!-- Fiscal profile: taxpayer category, regime, sector, declaration fee policy -->
                  <TaxAccountFiscalProfile :account="account" @updated="account = $event" />

                  <!-- Account Number Section -->
                  <div class="bg-gray-50 rounded-lg p-4">
                    <div class="flex items-center justify-between mb-4">
                      <h4 class="text-sm font-semibold text-gray-900 flex items-center gap-1.5">
                        {{ $t('tax.propertyTaxAccount.fields.accountNumber') }}
                        <svg class="h-3.5 w-3.5 text-amber-500" viewBox="0 0 20 20" fill="currentColor" :title="$t('common.sensitiveData')">
                          <path fill-rule="evenodd" d="M5 9V7a5 5 0 0110 0v2a2 2 0 012 2v5a2 2 0 01-2 2H5a2 2 0 01-2-2v-5a2 2 0 012-2zm8-2v2H7V7a3 3 0 016 0z" clip-rule="evenodd" />
                        </svg>
                      </h4>
                      <button
                        v-if="canViewSensitiveData && account.has_account_number && !showFullNumber"
                        @click="confirmViewFull"
                        class="text-sm text-primary-600 hover:text-primary-700 font-medium"
                      >
                        {{ $t('tax.propertyTaxAccount.actions.viewFull') }}
                      </button>
                    </div>
                    <div class="flex items-center gap-2">
                      <span class="font-mono text-lg text-gray-900">
                        <template v-if="showFullNumber && fullAccountNumber">
                          {{ fullAccountNumber }}
                        </template>
                        <template v-else-if="account.has_account_number">
                          ****{{ account.account_number_last4 }}
                        </template>
                        <template v-else>
                          <span class="text-gray-400 italic text-sm">{{ $t('common.notSelected') }}</span>
                        </template>
                      </span>
                      <button
                        v-if="canViewSensitiveData && showFullNumber && fullAccountNumber"
                        @click="copyToClipboard(fullAccountNumber)"
                        class="p-1 text-gray-500 hover:text-gray-700"
                        :title="$t('common.clickToCopy')"
                      >
                        <svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 16H6a2 2 0 01-2-2V6a2 2 0 012-2h8a2 2 0 012 2v2m-6 12h8a2 2 0 002-2v-8a2 2 0 00-2-2h-8a2 2 0 00-2 2v8a2 2 0 002 2z" />
                        </svg>
                      </button>
                    </div>
                    <p v-if="!canViewSensitiveData && account.has_account_number" class="mt-2 text-xs text-amber-600">
                      {{ $t('tax.propertyTaxAccount.help.insufficientPermission') }}
                    </p>
                    <p v-else-if="!showFullNumber" class="mt-2 text-xs text-gray-500">
                      {{ $t('tax.propertyTaxAccount.help.maskedNumber') }}
                    </p>
                    <p v-else class="mt-2 text-xs text-yellow-600">
                      {{ $t('tax.propertyTaxAccount.help.auditedAction') }}
                    </p>
                  </div>

                  <!-- Metadata -->
                  <div class="bg-gray-50 rounded-lg p-4">
                    <h4 class="text-sm font-semibold text-gray-900 mb-4">
                      {{ $t('common.metadata') }}
                    </h4>
                    <dl class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                      <div>
                        <dt class="text-xs font-medium text-gray-500">
                          {{ $t('tax.propertyTaxAccount.fields.createdAt') }}
                        </dt>
                        <dd class="mt-1 text-sm text-gray-900">
                          {{ formatDateTime(account.created_at) }}
                        </dd>
                      </div>
                      <div>
                        <dt class="text-xs font-medium text-gray-500">
                          {{ $t('tax.propertyTaxAccount.fields.updatedAt') }}
                        </dt>
                        <dd class="mt-1 text-sm text-gray-900">
                          {{ formatDateTime(account.updated_at) }}
                        </dd>
                      </div>
                    </dl>
                  </div>
                </div>

                <!-- Actions -->
                <div class="mt-6 flex items-center justify-between gap-3 pt-6 border-t border-gray-200">
                  <div class="flex gap-2">
                    <button
                      v-if="canManageTax && account.status === 'active'"
                      @click="confirmSuspend"
                      class="px-4 py-2 text-sm font-medium text-yellow-700 bg-yellow-50 border border-yellow-200 rounded-md hover:bg-yellow-100 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-yellow-500"
                    >
                      {{ $t('tax.propertyTaxAccount.actions.suspend') }}
                    </button>
                    <button
                      v-if="canManageTax && account.status === 'suspended'"
                      @click="confirmActivate"
                      class="px-4 py-2 text-sm font-medium text-green-700 bg-green-50 border border-green-200 rounded-md hover:bg-green-100 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-green-500"
                    >
                      {{ $t('tax.propertyTaxAccount.actions.activate') }}
                    </button>
                    <button
                      v-if="canManageTax"
                      @click="confirmDelete"
                      class="px-4 py-2 text-sm font-medium text-red-700 bg-red-50 border border-red-200 rounded-md hover:bg-red-100 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-red-500"
                    >
                      {{ $t('tax.propertyTaxAccount.actions.delete') }}
                    </button>
                  </div>
                  <div class="flex gap-2">
                    <button
                      v-if="canManageTax"
                      @click="handleEdit"
                      class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
                    >
                      {{ $t('tax.propertyTaxAccount.actions.edit') }}
                    </button>
                    <button
                      @click="handleClose"
                      class="px-4 py-2 text-sm font-medium text-white bg-primary-600 border border-transparent rounded-md hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
                    >
                      {{ $t('common.close') }}
                    </button>
                  </div>
                </div>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>

      <!-- Confirmation Modals -->
      <ConfirmationModal
        :visible="showViewFullConfirm"
        :title="$t('tax.propertyTaxAccount.messages.viewFullConfirm')"
        :message="$t('tax.propertyTaxAccount.messages.viewFullWarning')"
        :confirm-text="$t('common.general.yes')"
        :cancel-text="$t('common.general.no')"
        variant="warning"
        @confirm="handleViewFull"
        @cancel="showViewFullConfirm = false"
      />

      <ConfirmationModal
        :visible="showSuspendConfirm"
        :title="$t('tax.propertyTaxAccount.messages.suspendConfirm')"
        :message="$t('tax.propertyTaxAccount.messages.suspendConfirm')"
        :confirm-text="$t('tax.propertyTaxAccount.actions.suspend')"
        :cancel-text="$t('common.cancel')"
        variant="warning"
        @confirm="handleSuspend"
        @cancel="showSuspendConfirm = false"
      />

      <ConfirmationModal
        :visible="showActivateConfirm"
        :title="$t('tax.propertyTaxAccount.messages.activateConfirm')"
        :message="$t('tax.propertyTaxAccount.messages.activateConfirm')"
        :confirm-text="$t('tax.propertyTaxAccount.actions.activate')"
        :cancel-text="$t('common.cancel')"
        variant="success"
        @confirm="handleActivate"
        @cancel="showActivateConfirm = false"
      />

      <ConfirmationModal
        :visible="showDeleteConfirm"
        :title="$t('tax.propertyTaxAccount.messages.deleteConfirm')"
        :message="$t('tax.propertyTaxAccount.messages.deleteWarning')"
        :confirm-text="$t('tax.propertyTaxAccount.actions.delete')"
        :cancel-text="$t('common.cancel')"
        variant="danger"
        @confirm="handleDelete"
        @cancel="showDeleteConfirm = false"
      />
    </Dialog>
  </TransitionRoot>
</template>

<script setup lang="ts">
import { useTaxPermissions } from '@/features/property-tax/composables/useTaxPermissions'
import { titledPartyName } from '@/utils/partyName'
import { ref, computed, watch, onMounted } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import { usePropertyTaxAccount } from '@/composables/usePropertyTaxAccount'
import { useRolePermissions } from '@/composables/useRolePermissions'
import type { PropertyTaxAccountResponse, PropertyTaxAccountFullResponse } from '@/types/propertyTaxAccount'
import ConfirmationModal from '@/components/common/ConfirmationModal.vue'
import TaxAccountFiscalProfile from '@/components/tax/TaxAccountFiscalProfile.vue'
import { useToast } from '@/composables/useToast'
import { useI18n } from 'vue-i18n'
import { ownerService } from '@/services/ownerService'
import type { Owner } from '@/types/owner'
import { formatCalendarDate, formatDateTime as _formatDateTime } from '@/utils/date'

interface Props {
  visible: boolean
  accountId: string
}

interface Emits {
  (event: 'close'): void
  (event: 'edit', account: PropertyTaxAccountResponse): void
  (event: 'deleted'): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

const { t } = useI18n()
const toast = useToast()
const { isAgencyAdmin, isFinanceManager, canManageFinancials } = useRolePermissions()
const { canManageTax } = useTaxPermissions()

const {
  isLoading,
  error,
  getAccount,
  getAccountFull,
  suspendAccount,
  activateAccount,
  deleteAccount
} = usePropertyTaxAccount()

// Permission: only agency admins, finance managers, or users with financial permissions can unmask
const canViewSensitiveData = computed(() =>
  isAgencyAdmin.value || isFinanceManager.value || canManageFinancials.value
)

// Local state
const account = ref<PropertyTaxAccountResponse | null>(null)
const owner = ref<Owner | null>(null)
const showFullNumber = ref(false)
const fullAccountNumber = ref<string>('')
const showViewFullConfirm = ref(false)
const showSuspendConfirm = ref(false)
const showActivateConfirm = ref(false)
const showDeleteConfirm = ref(false)

// Owner display name
const ownerDisplayName = computed(() => {
  if (owner.value) {
    return titledPartyName(owner.value, t) || owner.value.email || 'Unnamed Owner'
  }
  return account.value?.owner_code || '-'
})

// Load account data
const loadAccount = async () => {
  if (!props.accountId) return

  try {
    account.value = await getAccount(props.accountId)
    // Fetch owner details
    if (account.value?.owner_id) {
      try {
        owner.value = await ownerService.getOwner(account.value.owner_id)
      } catch {
        // Fallback to owner_code if owner fetch fails
        owner.value = null
      }
    }
  } catch (err: any) {
    toast.error(t('tax.propertyTaxAccount.messages.loadError'))
  }
}

// Methods
const formatDate = (dateStr?: string) => {
  return formatCalendarDate(dateStr)
}

const formatDateTime = (dateStr?: string) => _formatDateTime(dateStr)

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

const confirmViewFull = () => {
  showViewFullConfirm.value = true
}

const handleViewFull = async () => {
  showViewFullConfirm.value = false

  try {
    const fullAccount = await getAccountFull(props.accountId)
    fullAccountNumber.value = fullAccount.account_number
    showFullNumber.value = true
  } catch (err: any) {
    toast.error(t('tax.propertyTaxAccount.messages.loadError'))
  }
}

const copyToClipboard = async (text: string) => {
  try {
    await navigator.clipboard.writeText(text)
    toast.success(t('common.copiedToClipboard'))
  } catch (err) {
    toast.error(t('common.copyFailed'))
  }
}

const confirmSuspend = () => {
  showSuspendConfirm.value = true
}

const handleSuspend = async () => {
  showSuspendConfirm.value = false

  try {
    account.value = await suspendAccount(props.accountId)
    toast.success(t('tax.propertyTaxAccount.messages.suspendSuccess'))
  } catch (err: any) {
    toast.error(t('tax.propertyTaxAccount.messages.suspendError'))
  }
}

const confirmActivate = () => {
  showActivateConfirm.value = true
}

const handleActivate = async () => {
  showActivateConfirm.value = false

  try {
    account.value = await activateAccount(props.accountId)
    toast.success(t('tax.propertyTaxAccount.messages.activateSuccess'))
  } catch (err: any) {
    toast.error(t('tax.propertyTaxAccount.messages.activateError'))
  }
}

const confirmDelete = () => {
  showDeleteConfirm.value = true
}

const handleDelete = async () => {
  showDeleteConfirm.value = false

  try {
    await deleteAccount(props.accountId)
    toast.success(t('tax.propertyTaxAccount.messages.deleteSuccess'))
    emit('deleted')
  } catch (err: any) {
    toast.error(t('tax.propertyTaxAccount.messages.deleteError'))
  }
}

const handleEdit = () => {
  if (account.value) {
    emit('edit', account.value)
  }
}

const handleClose = () => {
  showFullNumber.value = false
  fullAccountNumber.value = ''
  owner.value = null
  emit('close')
}

// Watch for accountId changes
watch(() => props.accountId, (newId) => {
  if (newId && props.visible) {
    loadAccount()
  }
}, { immediate: true })

// Watch for visibility changes
watch(() => props.visible, (isVisible) => {
  if (isVisible && props.accountId) {
    loadAccount()
  } else {
    showFullNumber.value = false
    fullAccountNumber.value = ''
    owner.value = null
  }
})
</script>
