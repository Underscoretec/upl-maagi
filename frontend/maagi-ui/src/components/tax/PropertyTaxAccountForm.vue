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
            <DialogPanel class="w-full max-w-2xl transform overflow-hidden rounded-lg bg-white p-6 text-left align-middle shadow-xl transition-all">
              <!-- Header -->
              <DialogTitle as="h3" class="text-lg font-medium leading-6 text-gray-900 mb-4">
                {{ isEditMode ? $t('tax.propertyTaxAccount.actions.edit') : $t('tax.propertyTaxAccount.actions.create') }}
              </DialogTitle>

              <!-- Form -->
              <form @submit.prevent="handleSubmit" class="space-y-6">
                <!-- Read-only Account Info (shown in edit mode) -->
                <div v-if="isEditMode && account" class="bg-gray-50 rounded-lg p-4 border border-gray-200">
                  <h4 class="text-sm font-medium text-gray-700 mb-3">{{ $t('tax.propertyTaxAccount.fields.accountInfo') }}</h4>
                  <dl class="grid grid-cols-2 gap-x-4 gap-y-2 text-sm">
                    <div>
                      <dt class="text-gray-500">{{ $t('tax.propertyTaxAccount.fields.ownerCode') }}</dt>
                      <dd class="font-medium text-gray-900">
                        <span v-if="editModeOwner">{{ getOwnerDisplayName(editModeOwner) }}<span v-if="account.owner_code"> ({{ account.owner_code }})</span></span>
                        <span v-else>{{ account.owner_code || '-' }}</span>
                      </dd>
                    </div>
                    <div>
                      <dt class="text-gray-500">{{ $t('tax.propertyTaxAccount.fields.accountNumber') }}</dt>
                      <dd class="font-medium text-gray-900 font-mono">
                        <span v-if="account.has_account_number">****{{ account.account_number_last4 }}</span>
                        <span v-else class="text-gray-400 italic">{{ $t('common.notSet') }}</span>
                      </dd>
                    </div>
                  </dl>
                </div>

                <!-- Owner Selection (shown when requireOwnerSelection is true or no ownerId provided) -->
                <div v-if="!isEditMode && (requireOwnerSelection || !ownerIdProp)">
                  <label for="owner-search" class="block text-sm font-medium text-gray-700">
                    {{ $t('tax.propertyTaxAccount.fields.ownerCode') }}
                    <span class="text-red-500">*</span>
                  </label>

                  <!-- Loading state -->
                  <div v-if="ownersLoading" class="mt-1 flex items-center text-sm text-gray-500">
                    <svg class="animate-spin h-4 w-4 mr-2 text-blue-500" fill="none" viewBox="0 0 24 24">
                      <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                      <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                    </svg>
                    {{ $t('common.loading') }}
                  </div>

                  <!-- Error state -->
                  <div v-else-if="ownersError" class="mt-1 text-sm text-red-600">
                    {{ ownersError }}
                    <button type="button" @click="fetchOwners" class="ml-2 underline hover:no-underline">
                      {{ $t('common.retry') }}
                    </button>
                  </div>

                  <!-- Searchable Owner Dropdown -->
                  <div v-else class="relative mt-1">
                    <input
                      id="owner-search"
                      v-model="ownerSearchQuery"
                      type="text"
                      :placeholder="selectedOwner ? '' : $t('tax.propertyTaxAccount.fields.searchOwnerPlaceholder')"
                      autocomplete="off"
                      @focus="showOwnerDropdown = true"
                      @blur="handleOwnerBlur"
                      class="block w-full pl-3 pr-10 py-2 text-base border-gray-300 focus:outline-none focus:ring-blue-500 focus:border-blue-500 sm:text-sm rounded-md"
                      :class="[
                        { 'border-red-300': errors.owner_id },
                        selectedOwner && !ownerSearchQuery ? 'text-transparent caret-gray-900' : ''
                      ]"
                    />
                    <!-- Dropdown arrow -->
                    <div class="absolute inset-y-0 right-0 flex items-center pr-2 pointer-events-none">
                      <svg class="h-5 w-5 text-gray-400" viewBox="0 0 20 20" fill="currentColor">
                        <path fill-rule="evenodd" d="M5.293 7.293a1 1 0 011.414 0L10 10.586l3.293-3.293a1 1 0 111.414 1.414l-4 4a1 1 0 01-1.414 0l-4-4a1 1 0 010-1.414z" clip-rule="evenodd" />
                      </svg>
                    </div>
                    <!-- Selected owner display -->
                    <div v-if="selectedOwner && !ownerSearchQuery" class="absolute inset-y-0 left-0 flex items-center pl-3 pr-10 pointer-events-none overflow-hidden">
                      <span class="text-gray-900 font-medium truncate">{{ getOwnerDisplayName(selectedOwner) }} ({{ selectedOwner.owner_code }})</span>
                    </div>
                    <!-- Dropdown list -->
                    <ul
                      v-if="showOwnerDropdown && filteredOwners.length > 0"
                      class="absolute z-10 mt-1 w-full bg-white shadow-lg max-h-60 rounded-md py-1 text-base ring-1 ring-black ring-opacity-5 overflow-auto focus:outline-none sm:text-sm"
                    >
                      <li
                        v-for="owner in filteredOwners"
                        :key="owner.id"
                        @mousedown.prevent="selectOwner(owner)"
                        class="cursor-pointer select-none relative py-2 pl-3 pr-9 text-gray-900 hover:bg-blue-600 hover:text-white"
                        :class="{ 'bg-blue-100': formData.owner_id === owner.id }"
                      >
                        <div class="flex items-center justify-between">
                          <span class="block truncate font-medium">
                            {{ getOwnerDisplayName(owner) }}
                            <span class="font-normal text-gray-600 ml-1">({{ owner.owner_code }})</span>
                          </span>
                          <span
                            v-if="owner.status !== 'active'"
                            class="ml-2 px-2 py-0.5 text-xs rounded-full"
                            :class="owner.status === 'inactive' ? 'bg-gray-100 text-gray-600' : 'bg-red-100 text-red-600'"
                          >
                            {{ owner.status === 'inactive' ? $t('owner.status.inactive') : $t('owner.status.suspended') }}
                          </span>
                        </div>
                        <span v-if="formData.owner_id === owner.id" class="absolute inset-y-0 right-0 flex items-center pr-4 text-blue-600">
                          <svg class="h-5 w-5" viewBox="0 0 20 20" fill="currentColor">
                            <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                          </svg>
                        </span>
                      </li>
                    </ul>
                    <!-- No results message -->
                    <div
                      v-if="showOwnerDropdown && ownerSearchQuery && filteredOwners.length === 0"
                      class="absolute z-10 mt-1 w-full bg-white shadow-lg rounded-md py-2 px-3 text-sm text-gray-500 ring-1 ring-black ring-opacity-5"
                    >
                      {{ $t('common.noResults') }}
                    </div>
                  </div>
                  <p v-if="errors.owner_id" class="mt-1 text-sm text-red-600">
                    {{ errors.owner_id }}
                  </p>
                </div>

                <!-- Jurisdiction -->
                <div>
                  <label for="jurisdiction" class="block text-sm font-medium text-gray-700">
                    {{ $t('tax.propertyTaxAccount.fields.jurisdiction') }}
                    <span class="text-red-500">*</span>
                  </label>
                  <select
                    id="jurisdiction"
                    v-model="formData.jurisdiction_code"
                    required
                    class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                    :class="{ 'border-red-300': errors.jurisdiction_code }"
                  >
                    <option value="">{{ $t('tax.propertyTaxAccount.fields.jurisdictionPlaceholder') }}</option>
                    <option v-for="jurisdiction in jurisdictions" :key="jurisdiction.code" :value="jurisdiction.code">
                      {{ jurisdiction.name }} ({{ jurisdiction.code }})
                    </option>
                  </select>
                  <p v-if="errors.jurisdiction_code" class="mt-1 text-sm text-red-600">
                    {{ errors.jurisdiction_code }}
                  </p>
                  <p class="mt-1 text-xs text-gray-500">
                    {{ $t('tax.propertyTaxAccount.help.jurisdiction') }}
                  </p>
                </div>

                <!-- Management Type -->
                <div>
                  <label for="management-type" class="block text-sm font-medium text-gray-700">
                    {{ $t('tax.propertyTaxAccount.fields.managementType') }}
                    <span class="text-gray-400 text-xs ml-1">({{ $t('common.optional') }})</span>
                  </label>
                  <select
                    id="management-type"
                    v-model="formData.current_management_type"
                    class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                  >
                    <option value="self">{{ $t('tax.propertyTaxAccount.managementType.self') }}</option>
                    <option value="agency">{{ $t('tax.propertyTaxAccount.managementType.agency') }}</option>
                    <option value="other">{{ $t('tax.propertyTaxAccount.managementType.other') }}</option>
                  </select>
                  <p class="mt-1 text-xs text-gray-500">
                    {{ $t('tax.propertyTaxAccount.help.managementType') }}
                  </p>
                </div>

                <!-- Status (edit mode only) -->
                <div v-if="isEditMode">
                  <label for="status" class="block text-sm font-medium text-gray-700">
                    {{ $t('tax.propertyTaxAccount.fields.status') }}
                  </label>
                  <select
                    id="status"
                    v-model="formData.status"
                    class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                  >
                    <option value="active">{{ $t('tax.propertyTaxAccount.status.active') }}</option>
                    <option value="suspended">{{ $t('tax.propertyTaxAccount.status.suspended') }}</option>
                    <option value="closed">{{ $t('tax.propertyTaxAccount.status.closed') }}</option>
                  </select>
                </div>

                <!-- Account Number (required on create) -->
                <div v-if="!isEditMode">
                  <label for="account-number" class="block text-sm font-medium text-gray-700">
                    {{ $t('tax.propertyTaxAccount.fields.accountNumber') }}
                    <span class="text-red-500">*</span>
                  </label>
                  <input
                    id="account-number"
                    v-model="formData.account_number"
                    type="text"
                    required
                    :placeholder="$t('tax.propertyTaxAccount.fields.accountNumberPlaceholder')"
                    class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                    :class="{ 'border-red-300': errors.account_number }"
                  />
                  <p v-if="errors.account_number" class="mt-1 text-sm text-red-600">
                    {{ errors.account_number }}
                  </p>
                  <p class="mt-1 text-xs text-gray-500">
                    {{ $t('tax.propertyTaxAccount.help.accountNumber') }}
                  </p>
                </div>

                <!-- Registration Date -->
                <div>
                  <label for="registration-date" class="block text-sm font-medium text-gray-700">
                    {{ $t('tax.propertyTaxAccount.fields.registrationDate') }}
                    <span class="text-gray-400 text-xs ml-1">({{ $t('common.optional') }})</span>
                  </label>
                  <input
                    id="registration-date"
                    v-model="formData.registration_date"
                    type="date"
                    class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                    :class="{ 'border-red-300': errors.registration_date }"
                  />
                  <p v-if="errors.registration_date" class="mt-1 text-sm text-red-600">
                    {{ errors.registration_date }}
                  </p>
                </div>

                <!-- Error Message -->
                <div v-if="formError" class="rounded-md bg-red-50 p-4">
                  <div class="flex">
                    <div class="flex-shrink-0">
                      <svg class="h-5 w-5 text-red-400" viewBox="0 0 20 20" fill="currentColor">
                        <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd" />
                      </svg>
                    </div>
                    <div class="ml-3">
                      <p class="text-sm text-red-700">{{ formError }}</p>
                    </div>
                  </div>
                </div>

                <!-- Actions -->
                <div class="mt-6 flex items-center justify-end gap-3">
                  <button
                    type="button"
                    @click="handleClose"
                    :disabled="isSubmitting"
                    class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50"
                  >
                    {{ $t('tax.propertyTaxAccount.actions.cancel') }}
                  </button>
                  <button
                    type="submit"
                    :disabled="isSubmitting"
                    class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    <div v-if="isSubmitting" class="flex items-center">
                      <div class="animate-spin h-4 w-4 border-2 border-white border-t-transparent rounded-full mr-2"></div>
                      {{ $t('tax.propertyTaxAccount.actions.saving') }}
                    </div>
                    <span v-else>{{ $t('tax.propertyTaxAccount.actions.save') }}</span>
                  </button>
                </div>
              </form>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import { usePropertyTaxAccount } from '@/composables/usePropertyTaxAccount'
import { TAX_JURISDICTIONS } from '@/types/propertyTaxAccount'
import type {
  PropertyTaxAccountResponse,
  CreatePropertyTaxAccountRequest,
  UpdatePropertyTaxAccountRequest
} from '@/types/propertyTaxAccount'
import { useToast } from '@/composables/useToast'
import { useI18n } from 'vue-i18n'
import { ownerService } from '@/services/ownerService'
import type { Owner } from '@/types/owner'

interface Props {
  visible: boolean
  account?: PropertyTaxAccountResponse | null
  ownerId?: string // If provided, pre-fill owner_id
  requireOwnerSelection?: boolean // If true, show owner dropdown
}

interface Emits {
  (event: 'close'): void
  (event: 'saved', account: PropertyTaxAccountResponse): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

const { t } = useI18n()
const toast = useToast()
const { createAccount, updateAccount, suspendAccount, activateAccount, closeAccount } = usePropertyTaxAccount()

// Owner state
const owners = ref<Owner[]>([])
const ownersLoading = ref(false)
const ownersError = ref<string | null>(null)
const ownerSearchQuery = ref('')
const showOwnerDropdown = ref(false)

// Helper to compute owner display name
const getOwnerDisplayName = (owner: Owner): string => {
  if (owner.owner_type === 'company' || owner.owner_type === 'partnership' || owner.owner_type === 'trust') {
    return owner.company_name || 'Unnamed Company'
  }
  const firstName = owner.first_name || ''
  const lastName = owner.last_name || ''
  const fullName = `${firstName} ${lastName}`.trim()
  return fullName || owner.email || 'Unnamed Owner'
}

// Filtered owners based on search query
const filteredOwners = computed(() => {
  if (!ownerSearchQuery.value) {
    return owners.value
  }
  const query = ownerSearchQuery.value.toLowerCase()
  return owners.value.filter(owner => {
    const displayName = getOwnerDisplayName(owner).toLowerCase()
    const ownerCode = (owner.owner_code || '').toLowerCase()
    return displayName.includes(query) || ownerCode.includes(query)
  })
})

// Selected owner for display
const selectedOwner = computed(() => {
  if (!formData.value.owner_id) return null
  return owners.value.find(o => o.id === formData.value.owner_id) || null
})

// Select an owner from dropdown
const selectOwner = (owner: Owner) => {
  formData.value.owner_id = owner.id
  ownerSearchQuery.value = ''
  showOwnerDropdown.value = false
}

// Handle blur on owner search input
const handleOwnerBlur = () => {
  // Delay to allow click on dropdown item
  setTimeout(() => {
    showOwnerDropdown.value = false
  }, 200)
}

// Fetch owners when component mounts or when visible changes
const fetchOwners = async () => {
  ownersLoading.value = true
  ownersError.value = null
  try {
    // Fetch all owners (not just active) so we can show owner info in edit mode
    const response = await ownerService.getOwners({ limit: 200 })
    owners.value = response.owners || []
  } catch (error: any) {
    ownersError.value = error.message || 'Failed to load owners'
    console.error('Failed to fetch owners:', error)
  } finally {
    ownersLoading.value = false
  }
}

// Get owner for edit mode display
const editModeOwner = computed(() => {
  if (!isEditMode.value || !props.account?.owner_id) return null
  return owners.value.find(o => o.id === props.account?.owner_id) || null
})

// Watch for visibility to fetch owners
watch(() => props.visible, (isVisible) => {
  if (isVisible) {
    fetchOwners()
  }
}, { immediate: true })

// Local state
const isSubmitting = ref(false)
const formError = ref<string>('')
const errors = ref<Record<string, string>>({})

const formData = ref<CreatePropertyTaxAccountRequest & UpdatePropertyTaxAccountRequest & { status?: string }>({
  owner_id: props.ownerId || '',
  jurisdiction_code: '',
  account_number: '',
  registration_date: '',
  current_management_type: 'self',
  status: 'active'
})

const jurisdictions = computed(() => TAX_JURISDICTIONS)
const isEditMode = computed(() => !!props.account)
const ownerIdProp = computed(() => props.ownerId)
const requireOwnerSelection = computed(() => props.requireOwnerSelection)

// Watch for account changes (edit mode)
watch(() => props.account, (newAccount) => {
  if (newAccount) {
    formData.value = {
      owner_id: newAccount.owner_id,
      jurisdiction_code: newAccount.jurisdiction_code,
      registration_date: newAccount.registration_date || '',
      current_management_type: newAccount.current_management_type || 'self',
      status: newAccount.status || 'active'
    }
  }
}, { immediate: true })

// Watch for ownerId prop
watch(() => props.ownerId, (newOwnerId) => {
  if (newOwnerId && !isEditMode.value) {
    formData.value.owner_id = newOwnerId
  }
}, { immediate: true })

// Methods
const validateForm = (): boolean => {
  errors.value = {}
  formError.value = ''

  if (!formData.value.owner_id && !isEditMode.value) {
    errors.value.owner_id = t('tax.propertyTaxAccount.validation.ownerRequired')
  }

  if (!formData.value.jurisdiction_code) {
    errors.value.jurisdiction_code = t('tax.propertyTaxAccount.validation.jurisdictionRequired')
  }

  // Account number is required on create
  if (!isEditMode.value && !formData.value.account_number?.trim()) {
    errors.value.account_number = t('tax.propertyTaxAccount.validation.accountNumberRequired')
  }

  return Object.keys(errors.value).length === 0
}

const handleSubmit = async () => {
  if (!validateForm()) {
    return
  }

  isSubmitting.value = true
  formError.value = ''

  try {
    let savedAccount: PropertyTaxAccountResponse

    if (isEditMode.value && props.account) {
      // Update existing account
      const updateData: UpdatePropertyTaxAccountRequest = {
        jurisdiction_code: formData.value.jurisdiction_code,
        registration_date: formData.value.registration_date || undefined,
        current_management_type: formData.value.current_management_type || undefined
      }

      savedAccount = await updateAccount(props.account.id, updateData)

      // Handle status change if different
      const currentStatus = props.account.status
      const newStatus = formData.value.status

      if (newStatus && newStatus !== currentStatus) {
        if (newStatus === 'suspended') {
          savedAccount = await suspendAccount(props.account.id)
        } else if (newStatus === 'active') {
          savedAccount = await activateAccount(props.account.id)
        } else if (newStatus === 'closed') {
          savedAccount = await closeAccount(props.account.id)
        }
      }

      toast.success(t('tax.propertyTaxAccount.messages.updateSuccess'))
    } else {
      // Create new account
      const createData: CreatePropertyTaxAccountRequest = {
        owner_id: formData.value.owner_id,
        jurisdiction_code: formData.value.jurisdiction_code,
        account_number: formData.value.account_number || undefined,
        registration_date: formData.value.registration_date || undefined,
        current_management_type: formData.value.current_management_type || undefined
      }

      savedAccount = await createAccount(createData)
      toast.success(t('tax.propertyTaxAccount.messages.createSuccess'))
    }

    emit('saved', savedAccount)
  } catch (err: any) {
    formError.value = err.message || (isEditMode.value
      ? t('tax.propertyTaxAccount.messages.updateError')
      : t('tax.propertyTaxAccount.messages.createError'))
  } finally {
    isSubmitting.value = false
  }
}

const handleClose = () => {
  if (!isSubmitting.value) {
    emit('close')
    // Reset form
    formData.value = {
      owner_id: props.ownerId || '',
      jurisdiction_code: '',
      account_number: '',
      registration_date: '',
      current_management_type: 'self',
      status: 'active'
    }
    ownerSearchQuery.value = ''
    showOwnerDropdown.value = false
    errors.value = {}
    formError.value = ''
  }
}
</script>

<style scoped>
/* Loading spinner animation */
@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

.animate-spin {
  animation: spin 1s linear infinite;
}

/* Focus styles for accessibility */
button:focus {
  outline: 2px solid currentColor;
  outline-offset: 2px;
}

input:focus,
select:focus {
  outline: 2px solid #3b82f6;
  outline-offset: 2px;
}
</style>
