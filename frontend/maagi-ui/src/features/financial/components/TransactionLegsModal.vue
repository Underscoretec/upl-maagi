<template>
  <div
    v-if="isOpen"
    class="fixed inset-0 z-50 overflow-y-auto"
    aria-labelledby="tx-legs-modal-title"
    role="dialog"
    aria-modal="true"
    @keydown.esc="$emit('close')"
  >
    <div class="flex min-h-screen items-center justify-center px-4 pb-20 pt-4 text-center sm:p-0">
      <!-- Backdrop -->
      <div
        class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity"
        aria-hidden="true"
        @click="$emit('close')"
      ></div>

      <!-- Panel -->
      <div
        class="relative inline-block w-full max-w-3xl transform overflow-hidden rounded-lg bg-white text-left align-middle shadow-xl transition-all sm:my-8"
      >
        <!-- Header -->
        <div class="flex items-center justify-between border-b border-gray-200 px-6 py-4">
          <h3 id="tx-legs-modal-title" class="text-lg font-semibold text-gray-900">
            {{ $t('accounts.transactionLegs.title') }}
          </h3>
          <button
            class="rounded-md p-1 text-gray-400 hover:text-gray-600 focus:outline-none focus:ring-2 focus:ring-indigo-500"
            :aria-label="$t('accounts.actions.dismiss')"
            @click="$emit('close')"
          >
            <svg class="h-5 w-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>

        <!-- Body -->
        <div class="px-6 py-4">
          <!-- Loading -->
          <div v-if="loading" class="flex justify-center py-8">
            <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-indigo-600"></div>
          </div>

          <!-- Error -->
          <div v-else-if="error" class="rounded-md bg-red-50 p-4 text-sm text-red-700">
            {{ $t('accounts.transactionLegs.error') }}
          </div>

          <!-- Empty -->
          <div v-else-if="!data || data.legs.length === 0" class="py-8 text-center text-sm text-gray-500">
            {{ $t('accounts.transactionLegs.empty') }}
          </div>

          <!-- Legs table -->
          <div v-else class="overflow-x-auto">
            <p class="mb-3 text-xs text-gray-400 font-mono">
              tx: {{ data.transactionId }}
            </p>
            <table class="min-w-full divide-y divide-gray-200 text-sm">
              <thead class="bg-gray-50">
                <tr>
                  <th class="px-4 py-2 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ $t('accounts.transactionLegs.columns.leg') }}
                  </th>
                  <th class="px-4 py-2 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ $t('accounts.transactionLegs.columns.account') }}
                  </th>
                  <th class="px-4 py-2 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ $t('accounts.transactionLegs.columns.entryType') }}
                  </th>
                  <th class="px-4 py-2 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ $t('accounts.transactionLegs.columns.amount') }}
                  </th>
                  <th class="px-4 py-2 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ $t('accounts.transactionLegs.columns.description') }}
                  </th>
                  <th class="px-4 py-2 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ $t('accounts.transactionLegs.columns.occurredAt') }}
                  </th>
                </tr>
              </thead>
              <tbody class="bg-white divide-y divide-gray-100">
                <tr
                  v-for="(leg, idx) in data.legs"
                  :key="leg.id"
                  class="hover:bg-gray-50"
                >
                  <td class="px-4 py-3 whitespace-nowrap text-gray-500 font-mono">
                    {{ leg.legIndex !== null ? leg.legIndex : idx }}
                  </td>
                  <td class="px-4 py-3 whitespace-nowrap">
                    <span :class="accountTypeBadgeClass(leg.accountType)">
                      {{ $t(`accounts.accountType.${leg.accountType}`, leg.accountType) }}
                    </span>
                  </td>
                  <td class="px-4 py-3 whitespace-nowrap text-gray-600">
                    {{ $t(`accounts.entryType.${leg.entryType}`, leg.entryType) }}
                  </td>
                  <td class="px-4 py-3 whitespace-nowrap text-right">
                    <span :class="amountClass(leg.amount.amount)">
                      {{ leg.amount.amount >= 0 ? '+' : '' }}{{ formatMoney(leg.amount) }}
                    </span>
                  </td>
                  <td class="px-4 py-3 text-gray-700 max-w-xs truncate" :title="leg.description">
                    {{ ledgerEntryLabel(leg) }}
                  </td>
                  <td class="px-4 py-3 whitespace-nowrap text-gray-500">
                    {{ formatDateTime(leg.occurredAt) }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- Footer -->
        <div class="border-t border-gray-200 px-6 py-3 flex justify-end">
          <button
            class="rounded-md bg-white px-4 py-2 text-sm font-medium text-gray-700 shadow-sm ring-1 ring-inset ring-gray-300 hover:bg-gray-50"
            @click="$emit('close')"
          >
            {{ $t('accounts.actions.dismiss') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useLedgerEntryLabel } from '@/features/financial/composables/useLedgerEntryLabel'
import { accountApi } from '@/services/accountApi'
import { formatMoney } from '@/utils/currency'
import { formatDateTime as _formatDateTime } from '@/utils/date'
import type { TransactionLegsData } from '@/types/account'

const props = defineProps<{
  transactionId: string
  isOpen: boolean
}>()

defineEmits<{
  (e: 'close'): void
}>()

const { t, locale } = useI18n()
const { ledgerEntryLabel } = useLedgerEntryLabel()

const loading = ref(false)
const error = ref(false)
const data = ref<TransactionLegsData | null>(null)

async function fetchLegs() {
  if (!props.transactionId) return
  loading.value = true
  error.value = false
  data.value = null
  try {
    data.value = await accountApi.getTransactionLegs(props.transactionId)
  } catch {
    error.value = true
  } finally {
    loading.value = false
  }
}

// Re-fetch whenever the modal opens or the transactionId changes while open.
watch(
  () => [props.isOpen, props.transactionId] as const,
  ([open]) => {
    if (open && props.transactionId) {
      fetchLegs()
    } else if (!open) {
      // Reset when closed so stale data doesn't flash on next open.
      data.value = null
      error.value = false
    }
  },
  { immediate: true }
)

const formatDateTime = (iso: string) => _formatDateTime(iso, locale.value)

function accountTypeBadgeClass(accountType: string): string {
  const base = 'inline-flex items-center px-2 py-0.5 rounded text-xs font-medium'
  const colors: Record<string, string> = {
    renter: 'bg-blue-100 text-blue-800',
    owner:  'bg-green-100 text-green-800',
    agency: 'bg-purple-100 text-purple-800',
    vendor: 'bg-orange-100 text-orange-800',
  }
  return `${base} ${colors[accountType] || 'bg-gray-100 text-gray-800'}`
}

function amountClass(amount: number): string {
  if (amount > 0) return 'text-sm font-medium text-green-600'
  if (amount < 0) return 'text-sm font-medium text-red-600'
  return 'text-sm font-medium text-gray-900'
}
</script>
