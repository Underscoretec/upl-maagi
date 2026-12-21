<template>
  <div class="bg-white rounded-lg shadow-sm border border-gray-200">
    <!-- Header -->
    <div class="px-6 py-4 bg-gradient-to-r from-primary-50 to-primary-100 border-b border-primary-200">
      <div class="flex items-center justify-between">
        <div>
          <h3 class="text-lg font-semibold text-gray-900">
            {{ t('owner.financial.createTransferOrder') }}
          </h3>
          <p class="text-sm text-gray-600 mt-1">
            {{ t('owner.financial.transferOrderDesc') }}
          </p>
        </div>
        <button
          v-if="showCloseButton"
          @click="$emit('close')"
          class="p-2 text-gray-600 hover:text-gray-900 hover:bg-gray-100 rounded-md transition-colors"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
          </svg>
        </button>
      </div>
    </div>

    <div class="p-6 space-y-6">
      <!-- Summary Card -->
      <div class="bg-gradient-to-r from-blue-50 to-indigo-50 border border-blue-200 rounded-lg p-6">
        <div class="grid grid-cols-3 gap-6">
          <div>
            <p class="text-sm text-gray-600 mb-1">{{ t('owner.financial.totalOwners') }}</p>
            <p class="text-2xl font-bold text-gray-900">{{ ownerCount }}</p>
          </div>
          <div>
            <p class="text-sm text-gray-600 mb-1">{{ t('owner.financial.totalAmount') }}</p>
            <p class="text-2xl font-bold text-gray-900">{{ formatCurrency(totalAmount) }}</p>
          </div>
          <div>
            <p class="text-sm text-gray-600 mb-1">{{ t('owner.financial.bankGroups') }}</p>
            <p class="text-2xl font-bold text-gray-900">{{ bankGroups.length }}</p>
          </div>
        </div>
      </div>

      <!-- Grouping Options -->
      <div class="space-y-3">
        <label class="block text-sm font-semibold text-gray-900">
          {{ t('owner.financial.groupingMethod') }}
        </label>
        <div class="grid grid-cols-2 gap-3">
          <button
            v-for="method in groupingMethods"
            :key="method.value"
            @click="groupingMethod = method.value"
            class="px-4 py-3 rounded-lg border-2 transition-all text-left"
            :class="
              groupingMethod === method.value
                ? 'border-primary-500 bg-primary-50 text-primary-900'
                : 'border-gray-200 hover:border-gray-300 text-gray-700'
            "
          >
            <div class="flex items-center justify-between">
              <div>
                <p class="font-medium">{{ method.label }}</p>
                <p class="text-xs text-gray-600 mt-1">{{ method.description }}</p>
              </div>
              <div
                v-if="groupingMethod === method.value"
                class="w-5 h-5 bg-primary-600 rounded-full flex items-center justify-center flex-shrink-0"
              >
                <svg class="w-3 h-3 text-white" fill="currentColor" viewBox="0 0 20 20">
                  <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                </svg>
              </div>
            </div>
          </button>
        </div>
      </div>

      <!-- Bank Groups Display -->
      <div class="space-y-3">
        <div class="flex items-center justify-between">
          <label class="text-sm font-semibold text-gray-900">
            {{ t('owner.financial.transferGroups') }}
          </label>
          <span class="text-xs text-gray-600">
            {{ bankGroups.length }} {{ t('owner.financial.groups') }}
          </span>
        </div>

        <div class="space-y-3">
          <div
            v-for="(group, index) in bankGroups"
            :key="group.id"
            class="border border-gray-200 rounded-lg overflow-hidden"
          >
            <!-- Group Header -->
            <div
              @click="toggleGroup(group.id)"
              class="px-4 py-3 bg-gray-50 cursor-pointer hover:bg-gray-100 transition-colors"
            >
              <div class="flex items-center justify-between">
                <div class="flex items-center gap-3">
                  <div class="w-10 h-10 bg-indigo-100 rounded-full flex items-center justify-center">
                    <svg class="w-6 h-6 text-indigo-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 10h18M7 15h1m4 0h1m-7 4h12a3 3 0 003-3V8a3 3 0 00-3-3H6a3 3 0 00-3 3v8a3 3 0 003 3z" />
                    </svg>
                  </div>
                  <div>
                    <p class="font-semibold text-gray-900">{{ group.bankName }}</p>
                    <p class="text-sm text-gray-600">
                      {{ group.owners.length }} {{ t('owner.financial.transfers') }}
                    </p>
                  </div>
                </div>
                <div class="flex items-center gap-4">
                  <div class="text-right">
                    <p class="text-lg font-bold text-gray-900">{{ formatCurrency(group.totalAmount) }}</p>
                  </div>
                  <svg
                    class="w-5 h-5 text-gray-400 transition-transform"
                    :class="{ 'rotate-180': expandedGroups.has(group.id) }"
                    fill="none"
                    stroke="currentColor"
                    viewBox="0 0 24 24"
                  >
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
                  </svg>
                </div>
              </div>
            </div>

            <!-- Group Details (Expandable) -->
            <div v-if="expandedGroups.has(group.id)" class="bg-white">
              <table class="min-w-full divide-y divide-gray-200">
                <thead class="bg-gray-50">
                  <tr>
                    <th class="px-4 py-2 text-left text-xs font-medium text-gray-600 uppercase">
                      {{ t('owner.name') }}
                    </th>
                    <th class="px-4 py-2 text-left text-xs font-medium text-gray-600 uppercase">
                      {{ t('owner.financial.accountNumber') }}
                    </th>
                    <th class="px-4 py-2 text-right text-xs font-medium text-gray-600 uppercase">
                      {{ t('owner.financial.amount') }}
                    </th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-gray-200">
                  <tr v-for="owner in group.owners" :key="owner.id" class="hover:bg-gray-50">
                    <td class="px-4 py-3 text-sm text-gray-900">{{ titledPartyName(owner, t) }}</td>
                    <td class="px-4 py-3 text-sm text-gray-600 font-mono">{{ owner.accountNumber }}</td>
                    <td class="px-4 py-3 text-sm text-gray-900 text-right font-medium">
                      {{ formatCurrency(owner.amount) }}
                    </td>
                  </tr>
                </tbody>
                <tfoot class="bg-gray-50">
                  <tr>
                    <td colspan="2" class="px-4 py-3 text-sm font-semibold text-gray-900">
                      {{ t('owner.financial.subtotal') }}
                    </td>
                    <td class="px-4 py-3 text-sm font-bold text-gray-900 text-right">
                      {{ formatCurrency(group.totalAmount) }}
                    </td>
                  </tr>
                </tfoot>
              </table>
            </div>
          </div>
        </div>
      </div>

      <!-- Export Format Options -->
      <div class="space-y-3">
        <label class="block text-sm font-semibold text-gray-900">
          {{ t('owner.financial.exportFormat') }}
        </label>
        <div class="grid grid-cols-2 gap-3">
          <label
            v-for="format in exportFormats"
            :key="format.value"
            class="flex items-center gap-3 p-4 border-2 rounded-lg cursor-pointer transition-all"
            :class="
              selectedExportFormats.includes(format.value)
                ? 'border-primary-500 bg-primary-50'
                : 'border-gray-200 hover:border-gray-300'
            "
          >
            <input
              v-model="selectedExportFormats"
              type="checkbox"
              :value="format.value"
              class="w-5 h-5 text-primary-600 border-gray-300 rounded focus:ring-primary-500"
            />
            <div class="flex items-center gap-3 flex-1">
              <svg class="w-6 h-6 text-gray-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" :d="format.icon" />
              </svg>
              <div>
                <p class="font-medium text-gray-900">{{ format.label }}</p>
                <p class="text-xs text-gray-600">{{ format.description }}</p>
              </div>
            </div>
          </label>
        </div>
      </div>

      <!-- Approval Workflow -->
      <div class="bg-yellow-50 border border-yellow-200 rounded-lg p-4">
        <div class="flex items-start gap-3">
          <svg class="w-6 h-6 text-yellow-600 flex-shrink-0 mt-1" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
          </svg>
          <div class="flex-1">
            <h5 class="font-semibold text-gray-900 mb-2">
              {{ t('owner.financial.approvalWorkflow') }}
            </h5>
            <p class="text-sm text-gray-700 mb-3">
              {{ t('owner.financial.approvalWorkflowDesc') }}
            </p>
            <div class="space-y-2">
              <label class="flex items-center gap-2 cursor-pointer">
                <input
                  v-model="requiresDirectorApproval"
                  type="checkbox"
                  class="w-5 h-5 text-primary-600 border-gray-300 rounded focus:ring-primary-500"
                />
                <span class="text-sm font-medium text-gray-900">
                  {{ t('owner.financial.requireDirectorSignature') }}
                </span>
              </label>
              <label class="flex items-center gap-2 cursor-pointer">
                <input
                  v-model="requiresFinanceApproval"
                  type="checkbox"
                  class="w-5 h-5 text-primary-600 border-gray-300 rounded focus:ring-primary-500"
                />
                <span class="text-sm font-medium text-gray-900">
                  {{ t('owner.financial.requireFinanceReview') }}
                </span>
              </label>
            </div>
          </div>
        </div>
      </div>

      <!-- Generation Progress -->
      <div v-if="generating" class="p-6 bg-blue-50 rounded-lg">
        <div class="flex items-center gap-3">
          <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
          <div class="flex-1">
            <p class="text-sm font-medium text-gray-900">
              {{ t('owner.financial.creatingTransferOrders') }}
            </p>
            <p class="text-xs text-gray-600 mt-1">
              {{ t('owner.financial.processingBankGroups') }}
            </p>
          </div>
        </div>
      </div>

      <!-- Success Message -->
      <div v-if="completed" class="p-4 bg-green-50 border border-green-200 rounded-lg">
        <div class="flex items-center justify-between">
          <div class="flex items-center gap-3">
            <svg class="w-6 h-6 text-green-600" fill="currentColor" viewBox="0 0 20 20">
              <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
            </svg>
            <div>
              <p class="text-sm font-medium text-green-900">
                {{ t('owner.financial.transferOrdersCreated') }}
              </p>
              <p class="text-xs text-green-700 mt-1">
                {{ generatedFiles.length }} {{ t('owner.financial.filesGenerated') }}
              </p>
            </div>
          </div>
          <button
            @click="downloadFiles"
            class="px-4 py-2 bg-green-600 text-white text-sm font-medium rounded-md hover:bg-green-700 transition-colors"
          >
            {{ t('owner.financial.downloadFiles') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Footer Actions -->
    <div class="px-6 py-4 bg-gray-50 border-t border-gray-200 flex items-center justify-between">
      <button
        @click="$emit('close')"
        class="px-4 py-2 text-gray-700 hover:text-gray-900 font-medium"
      >
        {{ t('common.cancel') }}
      </button>

      <button
        @click="createTransferOrders"
        :disabled="!canCreate || generating"
        class="px-6 py-2 bg-primary-600 text-white rounded-md hover:bg-primary-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors font-medium"
      >
        {{ generating ? t('owner.financial.creating') : t('owner.financial.createOrders') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { titledPartyName } from '@/utils/partyName'
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { ownerPaymentService } from '@/services/ownerPaymentService'
import type { TransferOrdersResponse } from '@/services/ownerPaymentService'
import { getDefaultCurrency } from '@/utils/currency'

// Props
const props = defineProps<{
  ownerIds: string[]
  paymentWave?: 1 | 2
  paymentWaveId?: string  // Optional: if the payment wave batch already exists
  showCloseButton?: boolean
}>()

// Emits
const emit = defineEmits<{
  close: []
  complete: [orders: TransferOrder[]]
  error: [error: string]
}>()

// Types
interface Owner {
  id: string
  name: string
  accountNumber: string
  bankName: string
  amount: number
}

interface BankGroup {
  id: string
  bankName: string
  totalAmount: number
  owners: Owner[]
}

interface TransferOrder {
  id: string
  bankName: string
  ownerCount: number
  totalAmount: number
  fileUrl: string
  format: string
}

// Composables
const { t } = useI18n()

// State
const groupingMethod = ref<string>('by_bank')
const selectedExportFormats = ref<string[]>(['csv', 'pdf'])
const requiresDirectorApproval = ref(true)
const requiresFinanceApproval = ref(true)
const expandedGroups = ref<Set<string>>(new Set())
const generating = ref(false)
const completed = ref(false)
const generatedFiles = ref<TransferOrder[]>([])
const loading = ref(false)
const error = ref<string | null>(null)
const transferOrdersResponse = ref<TransferOrdersResponse | null>(null)

// Owner data (to be loaded from backend or props)
const owners = ref<Owner[]>([])

// Load owner data on mount
onMounted(async () => {
  // For now, we'll use mock data
  // In a real implementation, you would fetch owner data from the backend
  // based on props.ownerIds or payment wave data
  await loadOwnerData()
})

async function loadOwnerData(): Promise<void> {
  try {
    loading.value = true
    error.value = null

    // Mock data for demonstration
    // In production, this would fetch actual owner data from the backend
    owners.value = [
      { id: '1', name: 'John Doe', accountNumber: '1234567890', bankName: 'Banque Atlantique', amount: 2100000 },
      { id: '2', name: 'Jane Smith', accountNumber: '0987654321', bankName: 'UBA Sénégal', amount: 1800000 },
      { id: '3', name: 'ABC Properties', accountNumber: '1122334455', bankName: 'Banque Atlantique', amount: 4200000 },
      { id: '4', name: 'Robert Johnson', accountNumber: '5544332211', bankName: 'Ecobank', amount: 950000 },
      { id: '5', name: 'Maria Garcia', accountNumber: '6677889900', bankName: 'UBA Sénégal', amount: 1750000 }
    ]
  } catch (err) {
    console.error('Failed to load owner data:', err)
    error.value = err instanceof Error ? err.message : 'Failed to load owner data'
    emit('error', error.value)
  } finally {
    loading.value = false
  }
}

// Computed
const ownerCount = computed(() => props.ownerIds.length)

const totalAmount = computed(() => {
  return owners.value.reduce((sum, owner) => sum + owner.amount, 0)
})

const bankGroups = computed((): BankGroup[] => {
  const groups = new Map<string, Owner[]>()

  owners.value.forEach(owner => {
    const key = groupingMethod.value === 'by_bank' ? owner.bankName : 'All Owners'
    if (!groups.has(key)) {
      groups.set(key, [])
    }
    groups.get(key)!.push(owner)
  })

  return Array.from(groups.entries()).map(([bankName, owners], index) => ({
    id: `group-${index}`,
    bankName,
    totalAmount: owners.reduce((sum, o) => sum + o.amount, 0),
    owners
  }))
})

const canCreate = computed(() => {
  return selectedExportFormats.value.length > 0 && bankGroups.value.length > 0
})

const groupingMethods = computed(() => [
  {
    value: 'by-bank',
    label: t('owner.financial.groupByBank'),
    description: t('owner.financial.groupByBankDesc')
  },
  {
    value: 'single',
    label: t('owner.financial.singleGroup'),
    description: t('owner.financial.singleGroupDesc')
  }
])

const exportFormats = computed(() => [
  {
    value: 'csv',
    label: t('owner.financial.csvForBank'),
    description: t('owner.financial.csvForBankDesc'),
    icon: 'M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z'
  },
  {
    value: 'pdf',
    label: t('owner.financial.pdfForSignature'),
    description: t('owner.financial.pdfForSignatureDesc'),
    icon: 'M7 21h10a2 2 0 002-2V9.414a1 1 0 00-.293-.707l-5.414-5.414A1 1 0 0012.586 3H7a2 2 0 00-2 2v14a2 2 0 002 2z'
  }
])

// Methods
function formatCurrency(amount: number): string {
  return new Intl.NumberFormat('fr-FR', {
    style: 'currency',
    currency: getDefaultCurrency(),
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(amount)
}

function toggleGroup(groupId: string): void {
  if (expandedGroups.value.has(groupId)) {
    expandedGroups.value.delete(groupId)
  } else {
    expandedGroups.value.add(groupId)
  }
}

async function createTransferOrders(): Promise<void> {
  try {
    generating.value = true
    error.value = null

    // Determine export format
    let format: 'csv' | 'pdf' | 'both' = 'both'
    if (selectedExportFormats.value.length === 1) {
      format = selectedExportFormats.value[0] as 'csv' | 'pdf'
    }

    // Call API to create transfer orders
    const response = await ownerPaymentService.createTransferOrders({
      payment_wave_id: props.paymentWaveId,
      owner_ids: props.ownerIds.length > 0 ? props.ownerIds : undefined,
      grouping: groupingMethod.value as 'by_bank' | 'single',
      format,
      require_approval: requiresDirectorApproval.value || requiresFinanceApproval.value
    })

    transferOrdersResponse.value = response

    // Convert response to display format
    generatedFiles.value = response.transfer_orders.map((order, index) => ({
      id: order.id || `order-${index}`,
      bankName: order.bank_name || 'Unknown Bank',
      ownerCount: 1, // Each order is per owner, groups are implicit
      totalAmount: order.amount.amount,
      fileUrl: '', // Will be filled from file_urls
      format: 'csv'
    }))

    generating.value = false
    completed.value = true
    emit('complete', generatedFiles.value)

  } catch (err) {
    console.error('Failed to create transfer orders:', err)
    error.value = err instanceof Error ? err.message : 'Failed to create transfer orders'
    emit('error', error.value)
    generating.value = false
  }
}

async function downloadFiles(): Promise<void> {
  try {
    if (!transferOrdersResponse.value) {
      throw new Error('No transfer orders to download')
    }

    // Download CSV if available
    if (transferOrdersResponse.value.file_urls.csv) {
      await ownerPaymentService.downloadTransferOrder(
        transferOrdersResponse.value.file_urls.csv,
        `transfer-orders-${new Date().toISOString().split('T')[0]}.csv`
      )
    }

    // Download PDF if available
    if (transferOrdersResponse.value.file_urls.pdf) {
      await ownerPaymentService.downloadTransferOrder(
        transferOrdersResponse.value.file_urls.pdf,
        `transfer-orders-${new Date().toISOString().split('T')[0]}.pdf`
      )
    }
  } catch (err) {
    console.error('Failed to download files:', err)
    error.value = err instanceof Error ? err.message : 'Failed to download files'
  }
}
</script>
