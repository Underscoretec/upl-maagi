<template>
  <div class="space-y-6">
    <!-- Header -->
    <div class="flex items-center justify-between">
      <div>
        <h1 class="text-2xl font-semibold text-gray-900">{{ $t('tax.propertyTaxAccount.title') }}</h1>
        <p class="text-sm text-gray-600">{{ $t('tax.propertyTaxAccount.subtitle') }}</p>
      </div>
      <div class="flex gap-3">
        <!-- Add Property Tax Button -->
        <button
          @click="showCreateModal = true"
          class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
        >
          <svg class="-ml-1 mr-2 h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
          </svg>
          {{ $t('tax.propertyTaxAccount.actions.addPropertyTax') }}
        </button>
      </div>
    </div>

    <!-- Filters -->
    <div class="bg-white shadow rounded-lg p-4">
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
        <!-- Status Filter -->
        <div>
          <label for="status-filter" class="block text-sm font-medium text-gray-700">
            {{ $t('tax.propertyTaxAccount.filter.byStatus') }}
          </label>
          <select
            id="status-filter"
            v-model="filters.status"
            @change="applyFilters"
            class="mt-1 block w-full pl-3 pr-10 py-2 text-base border-gray-300 focus:outline-none focus:ring-blue-500 focus:border-blue-500 sm:text-sm rounded-md"
          >
            <option :value="undefined">{{ $t('tax.propertyTaxAccount.filter.allStatuses') }}</option>
            <option value="active">{{ $t('tax.propertyTaxAccount.status.active') }}</option>
            <option value="suspended">{{ $t('tax.propertyTaxAccount.status.suspended') }}</option>
            <option value="closed">{{ $t('tax.propertyTaxAccount.status.closed') }}</option>
          </select>
        </div>

        <!-- Jurisdiction Filter -->
        <div>
          <label for="jurisdiction-filter" class="block text-sm font-medium text-gray-700">
            {{ $t('tax.propertyTaxAccount.filter.byJurisdiction') }}
          </label>
          <select
            id="jurisdiction-filter"
            v-model="filters.jurisdiction_code"
            @change="applyFilters"
            class="mt-1 block w-full pl-3 pr-10 py-2 text-base border-gray-300 focus:outline-none focus:ring-blue-500 focus:border-blue-500 sm:text-sm rounded-md"
          >
            <option :value="undefined">{{ $t('tax.propertyTaxAccount.filter.allJurisdictions') }}</option>
            <option v-for="jurisdiction in jurisdictions" :key="jurisdiction.code" :value="jurisdiction.code">
              {{ jurisdiction.name }}
            </option>
          </select>
        </div>

        <!-- Clear Filters -->
        <div class="flex items-end">
          <button
            @click="clearFilters"
            class="w-full px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
          >
            {{ $t('tax.propertyTaxAccount.filter.clearFilters') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="flex justify-center items-center py-12">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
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
    <div v-else-if="!hasAccounts" class="text-center py-12 bg-white rounded-lg shadow">
      <svg class="mx-auto h-12 w-12 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
      </svg>
      <h3 class="mt-2 text-sm font-medium text-gray-900">
        {{ $t('tax.propertyTaxAccount.emptyState.title') }}
      </h3>
      <p class="mt-1 text-sm text-gray-500">
        {{ $t('tax.propertyTaxAccount.emptyState.description') }}
      </p>
    </div>

    <!-- Table Card -->
    <div v-else class="bg-white shadow rounded-lg overflow-hidden">
      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('tax.propertyTaxAccount.table.columns.ownerCode') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('tax.propertyTaxAccount.table.columns.jurisdiction') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('tax.propertyTaxAccount.table.columns.accountNumber') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('tax.propertyTaxAccount.table.columns.managedBy') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('tax.propertyTaxAccount.table.columns.status') }}
              </th>
              <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('tax.propertyTaxAccount.table.columns.actions') }}
              </th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr v-for="account in accounts" :key="account.id" class="hover:bg-gray-50">
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="flex flex-col">
                  <!-- Owner name with status badge -->
                  <div class="flex items-center gap-2">
                    <span class="text-sm font-medium text-gray-900 truncate max-w-[180px]" :title="getOwnerDisplayName(getOwnerById(account.owner_id))">
                      {{ getOwnerDisplayName(getOwnerById(account.owner_id)) || '-' }}
                    </span>
                    <!-- Owner status badge (if not active) -->
                    <span
                      v-if="getOwnerById(account.owner_id)?.status && getOwnerById(account.owner_id)?.status !== 'active'"
                      class="px-1.5 py-0.5 text-xs rounded-full"
                      :class="getOwnerById(account.owner_id)?.status === 'inactive' ? 'bg-gray-100 text-gray-600' : 'bg-red-100 text-red-600'"
                    >
                      {{ getOwnerById(account.owner_id)?.status === 'inactive' ? $t('owner.status.inactive') : $t('owner.status.suspended') }}
                    </span>
                  </div>
                  <!-- Owner code - clickable to copy -->
                  <button
                    v-if="account.owner_code"
                    @click.stop="copyToClipboard(account.owner_code)"
                    class="text-xs font-mono bg-primary-50 text-primary-700 hover:bg-primary-100 px-1.5 py-0.5 rounded transition-colors cursor-pointer w-fit mt-0.5"
                    :title="$t('common.clickToCopy')"
                  >
                    {{ account.owner_code }}
                  </button>
                  <span v-else class="text-xs text-gray-400">-</span>
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                <div>{{ account.jurisdiction_name }}</div>
                <div class="text-xs text-gray-400">{{ account.jurisdiction_code }}</div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                <span v-if="account.has_account_number" class="font-mono">****{{ account.account_number_last4 }}</span>
                <span v-else class="text-gray-400 italic">{{ $t('common.notSet') }}</span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span
                  :class="getManagementTypeBadgeClass(account.current_management_type)"
                  class="px-2 inline-flex text-xs leading-5 font-semibold rounded-full"
                >
                  {{ $t(`tax.propertyTaxAccount.managementType.${account.current_management_type || 'self'}`) }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span
                  :class="getStatusBadgeClass(account.status)"
                  class="px-2 inline-flex text-xs leading-5 font-semibold rounded-full"
                >
                  {{ $t(`tax.propertyTaxAccount.status.${account.status}`) }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                <div class="flex items-center justify-end gap-2">
                  <button
                    @click="viewAccount(account)"
                    class="text-blue-600 hover:text-blue-900"
                    :title="$t('tax.propertyTaxAccount.actions.view')"
                  >
                    <svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" />
                    </svg>
                  </button>
                  <button
                    @click="editAccount(account)"
                    class="text-gray-600 hover:text-gray-900"
                    :title="$t('tax.propertyTaxAccount.actions.edit')"
                  >
                    <svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z" />
                    </svg>
                  </button>
                  <button
                    @click="confirmDelete(account)"
                    class="text-red-600 hover:text-red-900"
                    :title="$t('tax.propertyTaxAccount.actions.delete')"
                  >
                    <svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
                    </svg>
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Pagination -->
      <div v-if="total > pageSize" class="bg-white px-4 py-3 border-t border-gray-200 sm:px-6">
        <div class="flex items-center justify-between">
          <div class="text-sm text-gray-700">
            {{ $t('tax.propertyTaxAccount.pagination.showing', {
              start: (currentPage - 1) * pageSize + 1,
              end: Math.min(currentPage * pageSize, total),
              total: total
            }) }}
          </div>
          <div class="flex gap-2">
            <button
              @click="goToPreviousPage"
              :disabled="!hasPrevPage"
              class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {{ $t('tax.propertyTaxAccount.pagination.previous') }}
            </button>
            <button
              @click="goToNextPage"
              :disabled="!hasNextPage"
              class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {{ $t('tax.propertyTaxAccount.pagination.next') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Modals -->
    <PropertyTaxAccountForm
      :visible="showCreateModal || showEditModal"
      :account="editingAccount"
      :require-owner-selection="true"
      @close="closeModals"
      @saved="handleAccountSaved"
    />

    <PropertyTaxAccountDetail
      :visible="showDetailModal"
      :account-id="selectedAccountId"
      @close="closeModals"
      @edit="editAccount"
      @deleted="handleAccountDeleted"
    />

    <!-- Confirmation Modal -->
    <ConfirmationModal
      :visible="showDeleteConfirm"
      :title="$t('tax.propertyTaxAccount.messages.deleteConfirm')"
      :message="$t('tax.propertyTaxAccount.messages.deleteWarning')"
      :confirm-text="$t('tax.propertyTaxAccount.actions.delete')"
      :cancel-text="$t('tax.propertyTaxAccount.actions.cancel')"
      variant="danger"
      @confirm="handleDelete"
      @cancel="showDeleteConfirm = false"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { usePropertyTaxAccount } from '@/composables/usePropertyTaxAccount'
import { TAX_JURISDICTIONS } from '@/types/propertyTaxAccount'
import type { PropertyTaxAccountResponse, PropertyTaxAccountFilters } from '@/types/propertyTaxAccount'
import PropertyTaxAccountForm from './PropertyTaxAccountForm.vue'
import PropertyTaxAccountDetail from './PropertyTaxAccountDetail.vue'
import ConfirmationModal from '@/components/common/ConfirmationModal.vue'
import { useToast } from '@/composables/useToast'
import { useI18n } from 'vue-i18n'
import { ownerService } from '@/services/ownerService'
import type { Owner } from '@/types/owner'

const { t } = useI18n()
const toast = useToast()

// Owner lookup map
const ownerMap = ref<Map<string, Owner>>(new Map())

// Composables
const {
  accounts,
  isLoading,
  error,
  total,
  currentPage,
  pageSize,
  hasAccounts,
  hasNextPage,
  hasPrevPage,
  getAccounts,
  deleteAccount
} = usePropertyTaxAccount()

// Local state
const showCreateModal = ref(false)
const showEditModal = ref(false)
const showDetailModal = ref(false)
const showDeleteConfirm = ref(false)
const editingAccount = ref<PropertyTaxAccountResponse | null>(null)
const selectedAccountId = ref<string>('')
const accountToDelete = ref<PropertyTaxAccountResponse | null>(null)

const filters = ref<PropertyTaxAccountFilters>({
  page: 1,
  limit: 10
})

const jurisdictions = computed(() => TAX_JURISDICTIONS)

// Methods
const fetchOwners = async () => {
  try {
    const response = await ownerService.getOwners({ limit: 500 })
    ownerMap.value.clear()
    for (const owner of response.owners || []) {
      ownerMap.value.set(owner.id, owner)
      // Also map by owner_code for lookup
      if (owner.owner_code) {
        ownerMap.value.set(owner.owner_code, owner)
      }
    }
  } catch (err) {
    console.error('Failed to fetch owners:', err)
  }
}

const getOwnerById = (ownerId: string): Owner | undefined => {
  return ownerMap.value.get(ownerId)
}

const getOwnerDisplayName = (owner: Owner | undefined): string => {
  if (!owner) return ''
  if (owner.owner_type === 'company' || owner.owner_type === 'partnership' || owner.owner_type === 'trust') {
    return owner.company_name || 'Unnamed Company'
  }
  const firstName = owner.first_name || ''
  const lastName = owner.last_name || ''
  const fullName = `${firstName} ${lastName}`.trim()
  return fullName || owner.email || 'Unnamed Owner'
}

const copyToClipboard = async (text: string) => {
  try {
    await navigator.clipboard.writeText(text)
    toast.success(t('common.copiedToClipboard'))
  } catch (err) {
    console.error('Failed to copy:', err)
    toast.error(t('common.copyFailed'))
  }
}

const loadAccounts = async () => {
  try {
    await getAccounts(filters.value)
  } catch (err: any) {
    toast.error(t('tax.propertyTaxAccount.messages.loadError'))
  }
}

const applyFilters = () => {
  filters.value.page = 1
  loadAccounts()
}

const clearFilters = () => {
  filters.value = {
    page: 1,
    limit: 10
  }
  loadAccounts()
}

const goToNextPage = () => {
  if (hasNextPage.value) {
    filters.value.page = (filters.value.page || 1) + 1
    loadAccounts()
  }
}

const goToPreviousPage = () => {
  if (hasPrevPage.value && filters.value.page && filters.value.page > 1) {
    filters.value.page -= 1
    loadAccounts()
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

const confirmDelete = (account: PropertyTaxAccountResponse) => {
  accountToDelete.value = account
  showDeleteConfirm.value = true
}

const handleDelete = async () => {
  if (!accountToDelete.value) return

  try {
    await deleteAccount(accountToDelete.value.id)
    toast.success(t('tax.propertyTaxAccount.messages.deleteSuccess'))
    showDeleteConfirm.value = false
    accountToDelete.value = null
  } catch (err: any) {
    toast.error(t('tax.propertyTaxAccount.messages.deleteError'))
  }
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

const getManagementTypeBadgeClass = (managementType: string) => {
  switch (managementType) {
    case 'agency':
      return 'bg-blue-100 text-blue-800'
    case 'self':
      return 'bg-gray-100 text-gray-800'
    case 'other':
      return 'bg-purple-100 text-purple-800'
    default:
      return 'bg-gray-100 text-gray-800'
  }
}

// Lifecycle
onMounted(async () => {
  await fetchOwners()
  loadAccounts()
})
</script>
