<template>
  <div
    v-if="isOpen"
    class="fixed inset-0 z-50 overflow-y-auto"
    aria-labelledby="batch-wizard-title"
    role="dialog"
    aria-modal="true"
  >
    <div class="flex min-h-screen items-end justify-center px-4 pb-20 pt-4 text-center sm:block sm:p-0">
      <div
        class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity"
        aria-hidden="true"
        @click="closeWizard"
      ></div>

      <span class="hidden sm:inline-block sm:h-screen sm:align-middle" aria-hidden="true">&#8203;</span>

      <div class="inline-block w-full max-w-2xl transform overflow-hidden rounded-lg bg-white text-left align-bottom shadow-xl transition-all sm:my-8 sm:align-middle">
        <!-- Header -->
        <div class="border-b border-gray-200 px-6 py-4">
          <h3 id="batch-wizard-title" class="text-lg font-semibold text-gray-900">
            {{ $t('accounts.batchLedger.title') }}
          </h3>
          <!-- Step Indicator -->
          <div class="mt-3 flex items-center space-x-2">
            <template v-for="s in 4" :key="s">
              <div
                :class="[
                  'h-2 flex-1 rounded-full',
                  s <= step ? 'bg-indigo-600' : 'bg-gray-200'
                ]"
              ></div>
            </template>
          </div>
          <p class="mt-2 text-sm text-gray-500">
            {{ $t(`accounts.batchLedger.step${step}Title`) }}
          </p>
        </div>

        <!-- Content -->
        <div class="px-6 py-4 max-h-[60vh] overflow-y-auto">
          <!-- Step 1: Select Operation -->
          <div v-if="step === 1" class="space-y-3">
            <div
              v-for="op in operations"
              :key="op.value"
              :class="[
                'cursor-pointer rounded-lg border-2 p-4 transition-colors',
                selectedOperation === op.value
                  ? 'border-indigo-500 bg-indigo-50'
                  : 'border-gray-200 hover:border-gray-300'
              ]"
              @click="selectedOperation = op.value"
            >
              <div class="flex items-center justify-between">
                <div>
                  <p class="font-medium text-gray-900">{{ $t(`accounts.batchLedger.operations.${op.value}.label`) }}</p>
                  <p class="mt-1 text-sm text-gray-500">{{ $t(`accounts.batchLedger.operations.${op.value}.description`) }}</p>
                </div>
                <div
                  :class="[
                    'h-5 w-5 rounded-full border-2 flex items-center justify-center',
                    selectedOperation === op.value
                      ? 'border-indigo-500'
                      : 'border-gray-300'
                  ]"
                >
                  <div
                    v-if="selectedOperation === op.value"
                    class="h-3 w-3 rounded-full bg-indigo-500"
                  ></div>
                </div>
              </div>
            </div>
          </div>

          <!-- Step 2: Select Accounts -->
          <div v-else-if="step === 2" class="space-y-3">
            <!-- Select All -->
            <div class="flex items-center justify-between pb-3 border-b border-gray-200">
              <label class="flex items-center space-x-2 cursor-pointer">
                <input
                  type="checkbox"
                  :checked="allSelected"
                  class="h-4 w-4 rounded border-gray-300 text-indigo-600 focus:ring-indigo-500"
                  @change="toggleSelectAll"
                />
                <span class="text-sm font-medium text-gray-700">
                  {{ $t('accounts.batchLedger.selectAll') }}
                  ({{ availableAccounts.length }})
                </span>
              </label>
              <span class="text-sm text-gray-500">
                {{ selectedAccountIds.size }} {{ $t('accounts.batchLedger.selected') }}
              </span>
            </div>

            <!-- Account List -->
            <div v-if="availableAccounts.length === 0" class="text-center py-6 text-sm text-gray-500">
              {{ $t('accounts.batchLedger.noAccounts') }}
            </div>
            <div
              v-for="account in availableAccounts"
              :key="account.id"
              :class="[
                'flex items-center space-x-3 rounded-lg border p-3 cursor-pointer transition-colors',
                selectedAccountIds.has(account.id)
                  ? 'border-indigo-300 bg-indigo-50'
                  : 'border-gray-200 hover:bg-gray-50'
              ]"
              @click="toggleAccount(account.id)"
            >
              <input
                type="checkbox"
                :checked="selectedAccountIds.has(account.id)"
                class="h-4 w-4 rounded border-gray-300 text-indigo-600 focus:ring-indigo-500"
                @click.stop
                @change="toggleAccount(account.id)"
              />
              <div class="flex-1 min-w-0">
                <p class="text-sm font-medium text-gray-900 truncate">{{ accountName(account) }}</p>
                <p class="text-xs text-gray-500">
                  {{ $t(`accounts.status.${account.status}`) }}
                </p>
              </div>
              <div class="text-right">
                <p class="text-sm font-medium text-gray-900">{{ formatMoney(account.balance) }}</p>
              </div>
            </div>
          </div>

          <!-- Step 3: Entry Details -->
          <div v-else-if="step === 3" class="space-y-4">
            <!-- Amount Mode -->
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                {{ $t('accounts.batchLedger.amountMode') }}
              </label>
              <div class="flex gap-3">
                <button
                  type="button"
                  :class="[
                    'flex-1 rounded-md border px-3 py-2 text-sm font-medium',
                    amountMode === 'same'
                      ? 'border-indigo-500 bg-indigo-50 text-indigo-700'
                      : 'border-gray-300 text-gray-700 hover:bg-gray-50'
                  ]"
                  @click="amountMode = 'same'"
                >
                  {{ $t('accounts.batchLedger.sameForAll') }}
                </button>
                <button
                  type="button"
                  :class="[
                    'flex-1 rounded-md border px-3 py-2 text-sm font-medium',
                    amountMode === 'custom'
                      ? 'border-indigo-500 bg-indigo-50 text-indigo-700'
                      : 'border-gray-300 text-gray-700 hover:bg-gray-50'
                  ]"
                  @click="amountMode = 'custom'"
                >
                  {{ $t('accounts.batchLedger.customPerAccount') }}
                </button>
              </div>
            </div>

            <!-- Uniform Amount -->
            <div v-if="amountMode === 'same'">
              <label for="batch-amount" class="block text-sm font-medium text-gray-700">
                {{ $t('accounts.entryModal.amount') }} *
              </label>
              <div class="mt-1 relative rounded-md shadow-sm">
                <input
                  id="batch-amount"
                  v-model.number="uniformAmount"
                  type="number"
                  min="1"
                  :placeholder="$t('accounts.entryModal.amountPlaceholder')"
                  class="block w-full rounded-md border-0 py-1.5 pl-3 pr-16 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm"
                />
                <div class="absolute inset-y-0 right-0 flex items-center pr-3">
                  <span class="text-gray-500 sm:text-sm">XOF</span>
                </div>
              </div>
            </div>

            <!-- Custom Amounts -->
            <div v-else class="space-y-2">
              <div
                v-for="accountId in selectedAccountIds"
                :key="accountId"
                class="flex items-center gap-3"
              >
                <span class="text-sm text-gray-700 w-40 truncate">{{ accountNameById(accountId) }}</span>
                <div class="flex-1 relative rounded-md shadow-sm">
                  <input
                    v-model.number="customAmounts[accountId]"
                    type="number"
                    min="1"
                    class="block w-full rounded-md border-0 py-1.5 pl-3 pr-16 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm"
                  />
                  <div class="absolute inset-y-0 right-0 flex items-center pr-3">
                    <span class="text-gray-500 sm:text-sm">XOF</span>
                  </div>
                </div>
              </div>
            </div>

            <!-- Category -->
            <div>
              <label for="batch-category" class="block text-sm font-medium text-gray-700">
                {{ $t('accounts.entryModal.category') }}
              </label>
              <select
                id="batch-category"
                v-model="entryCategory"
                class="mt-1 block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-indigo-600 sm:text-sm"
              >
                <option value="">{{ $t('accounts.entryModal.categoryPlaceholder') }}</option>
                <option v-for="cat in availableCategories" :key="cat" :value="cat">
                  {{ $t(`accounts.entryModal.categories.${cat}`) }}
                </option>
              </select>
            </div>

            <!-- Description -->
            <div>
              <label for="batch-description" class="block text-sm font-medium text-gray-700">
                {{ $t('accounts.entryModal.description') }} *
              </label>
              <input
                id="batch-description"
                v-model="entryDescription"
                type="text"
                :placeholder="$t('accounts.entryModal.descriptionPlaceholder')"
                class="mt-1 block w-full rounded-md border-0 py-1.5 pl-3 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm"
              />
            </div>

            <!-- Date -->
            <div>
              <label for="batch-date" class="block text-sm font-medium text-gray-700">
                {{ $t('accounts.entryModal.date') }}
              </label>
              <input
                id="batch-date"
                v-model="entryDate"
                type="date"
                class="mt-1 block w-full rounded-md border-0 py-1.5 pl-3 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm"
              />
            </div>

            <!-- Notes -->
            <div>
              <label for="batch-notes" class="block text-sm font-medium text-gray-700">
                {{ $t('accounts.entryModal.notes') }}
              </label>
              <textarea
                id="batch-notes"
                v-model="entryNotes"
                rows="2"
                :placeholder="$t('accounts.entryModal.notesPlaceholder')"
                class="mt-1 block w-full rounded-md border-0 py-1.5 pl-3 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm"
              ></textarea>
            </div>

            <!-- Running Total -->
            <div class="rounded-md bg-gray-50 p-3 flex justify-between items-center">
              <span class="text-sm font-medium text-gray-700">{{ $t('accounts.batchLedger.runningTotal') }}</span>
              <span class="text-lg font-bold text-gray-900">{{ formatAmountDisplay(runningTotal) }} XOF</span>
            </div>
          </div>

          <!-- Step 4: Review & Confirm -->
          <div v-else-if="step === 4" class="space-y-4">
            <!-- Results (shown after submission) -->
            <template v-if="batchResult">
              <div
                :class="[
                  'rounded-md p-4',
                  batchResult.failureCount === 0 ? 'bg-green-50' : 'bg-yellow-50'
                ]"
              >
                <div class="flex items-center gap-2">
                  <svg
                    v-if="batchResult.failureCount === 0"
                    class="h-5 w-5 text-green-400"
                    viewBox="0 0 20 20"
                    fill="currentColor"
                  >
                    <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.857-9.809a.75.75 0 00-1.214-.882l-3.483 4.79-1.88-1.88a.75.75 0 10-1.06 1.061l2.5 2.5a.75.75 0 001.137-.089l4-5.5z" clip-rule="evenodd" />
                  </svg>
                  <svg
                    v-else
                    class="h-5 w-5 text-yellow-400"
                    viewBox="0 0 20 20"
                    fill="currentColor"
                  >
                    <path fill-rule="evenodd" d="M8.485 2.495c.673-1.167 2.357-1.167 3.03 0l6.28 10.875c.673 1.167-.17 2.625-1.516 2.625H3.72c-1.347 0-2.189-1.458-1.515-2.625L8.485 2.495zM10 5a.75.75 0 01.75.75v3.5a.75.75 0 01-1.5 0v-3.5A.75.75 0 0110 5zm0 9a1 1 0 100-2 1 1 0 000 2z" clip-rule="evenodd" />
                  </svg>
                  <p class="text-sm font-medium">
                    {{ $t('accounts.batchLedger.resultSummary', {
                      success: batchResult.successCount,
                      total: batchResult.totalCount
                    }) }}
                  </p>
                </div>
              </div>

              <!-- Per-entry results -->
              <div class="max-h-60 overflow-y-auto space-y-1">
                <div
                  v-for="(result, idx) in batchResult.results"
                  :key="idx"
                  :class="[
                    'flex items-center justify-between rounded px-3 py-2 text-sm',
                    result.success ? 'bg-green-50' : 'bg-red-50'
                  ]"
                >
                  <span class="truncate">{{ accountNameById(result.accountId) }}</span>
                  <span
                    :class="result.success ? 'text-green-700' : 'text-red-700'"
                    class="font-medium whitespace-nowrap ml-2"
                  >
                    {{ result.success ? $t('accounts.batchLedger.success') : result.error }}
                  </span>
                </div>
              </div>
            </template>

            <!-- Preview (before submission) -->
            <template v-else>
              <div class="rounded-md bg-indigo-50 p-4">
                <p class="text-sm font-medium text-indigo-900">
                  {{ $t(`accounts.batchLedger.operations.${selectedOperation}.label`) }}
                  &mdash;
                  {{ selectedAccountIds.size }} {{ $t('accounts.batchLedger.accounts') }}
                </p>
                <p class="text-sm text-indigo-700 mt-1">
                  {{ $t('accounts.batchLedger.totalAmount') }}: {{ formatAmountDisplay(runningTotal) }} XOF
                </p>
              </div>

              <!-- Summary Table -->
              <div class="border border-gray-200 rounded-lg overflow-hidden">
                <table class="min-w-full divide-y divide-gray-200">
                  <thead class="bg-gray-50">
                    <tr>
                      <th class="px-4 py-2 text-left text-xs font-medium text-gray-500 uppercase">
                        {{ $t('accounts.batchLedger.account') }}
                      </th>
                      <th class="px-4 py-2 text-right text-xs font-medium text-gray-500 uppercase">
                        {{ $t('accounts.entryModal.amount') }}
                      </th>
                    </tr>
                  </thead>
                  <tbody class="divide-y divide-gray-200">
                    <tr v-for="accountId in selectedAccountIds" :key="accountId">
                      <td class="px-4 py-2 text-sm text-gray-900">{{ accountNameById(accountId) }}</td>
                      <td class="px-4 py-2 text-sm text-right font-medium text-gray-900">
                        {{ formatAmountDisplay(getEntryAmount(accountId)) }} XOF
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </template>
          </div>
        </div>

        <!-- Footer -->
        <div class="border-t border-gray-200 px-6 py-4 flex items-center justify-between">
          <button
            v-if="step > 1 && !batchResult"
            type="button"
            class="rounded-md border border-gray-300 bg-white px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50"
            @click="step--"
          >
            {{ $t('accounts.batchLedger.back') }}
          </button>
          <div v-else></div>

          <div class="flex gap-3">
            <button
              type="button"
              class="rounded-md border border-gray-300 bg-white px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50"
              @click="closeWizard"
            >
              {{ batchResult ? $t('accounts.batchLedger.done') : $t('accounts.actions.cancel') }}
            </button>

            <button
              v-if="step < 4"
              type="button"
              :disabled="!canAdvance"
              class="rounded-md bg-indigo-600 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-indigo-500 disabled:opacity-50 disabled:cursor-not-allowed"
              @click="step++"
            >
              {{ $t('accounts.batchLedger.next') }}
            </button>
            <button
              v-else-if="!batchResult"
              type="button"
              :disabled="isSubmitting"
              class="rounded-md bg-indigo-600 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-indigo-500 disabled:opacity-50 disabled:cursor-not-allowed"
              @click="submitBatch"
            >
              {{ isSubmitting ? $t('accounts.batchLedger.submitting') : $t('accounts.batchLedger.submit') }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, reactive } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { accountApi } from '@/services/accountApi'
import type {
  RenterAccount,
  OwnerAccount,
  Money,
  BatchLedgerResponse,
  BatchLedgerRequest
} from '@/types/account'
import { formatMoney, getDefaultCurrency } from '@/utils/currency'

const { t } = useI18n()

const props = defineProps<{
  isOpen: boolean
  renterAccounts: RenterAccount[]
  ownerAccounts: OwnerAccount[]
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'submitted'): void
}>()

const step = ref(1)
const selectedOperation = ref('')
const selectedAccountIds = reactive(new Set<string>())
const amountMode = ref<'same' | 'custom'>('same')
const uniformAmount = ref(0)
const customAmounts = reactive<Record<string, number>>({})
const entryCategory = ref('')
const entryDescription = ref('')
const entryDate = ref(new Date().toISOString().split('T')[0])
const entryNotes = ref('')
const isSubmitting = ref(false)
const batchResult = ref<BatchLedgerResponse | null>(null)

const operations = [
  { value: 'charge', accountType: 'renter' },
  { value: 'payment', accountType: 'renter' },
  { value: 'credit', accountType: 'owner' },
  { value: 'debit', accountType: 'owner' },
  { value: 'payout', accountType: 'owner' }
]

const accountType = computed(() => {
  const op = operations.find((o) => o.value === selectedOperation.value)
  return op?.accountType || 'renter'
})

const availableAccounts = computed(() => {
  if (accountType.value === 'renter') {
    return props.renterAccounts.filter((a) => a.status !== 'closed' && a.status !== 'settled' && a.status !== 'written_off')
  }
  return props.ownerAccounts.filter((a) => a.status !== 'closed')
})

const allSelected = computed(() => {
  if (availableAccounts.value.length === 0) return false
  return availableAccounts.value.every((a) => selectedAccountIds.has(a.id))
})

const availableCategories = computed(() => {
  if (accountType.value === 'renter') {
    if (selectedOperation.value === 'charge') return ['rent', 'late_fee', 'utility', 'maintenance', 'deposit', 'other']
    return ['rent_payment', 'deposit', 'other']
  }
  if (selectedOperation.value === 'credit') return ['rent', 'commission_income', 'other']
  if (selectedOperation.value === 'debit') return ['payout', 'management_fee', 'maintenance', 'other']
  return ['payout']
})

const runningTotal = computed(() => {
  if (amountMode.value === 'same') {
    return (uniformAmount.value || 0) * selectedAccountIds.size
  }
  let total = 0
  for (const id of selectedAccountIds) {
    total += customAmounts[id] || 0
  }
  return total
})

const canAdvance = computed(() => {
  switch (step.value) {
    case 1:
      return !!selectedOperation.value
    case 2:
      return selectedAccountIds.size > 0
    case 3:
      if (!entryDescription.value) return false
      if (amountMode.value === 'same') return uniformAmount.value > 0
      // All selected accounts must have a positive amount
      for (const id of selectedAccountIds) {
        if (!customAmounts[id] || customAmounts[id] <= 0) return false
      }
      return true
    default:
      return false
  }
})

// Reset when modal opens/closes
watch(
  () => props.isOpen,
  (open) => {
    if (open) {
      step.value = 1
      selectedOperation.value = ''
      selectedAccountIds.clear()
      amountMode.value = 'same'
      uniformAmount.value = 0
      Object.keys(customAmounts).forEach((k) => delete customAmounts[k])
      entryCategory.value = ''
      entryDescription.value = ''
      entryDate.value = new Date().toISOString().split('T')[0]
      entryNotes.value = ''
      isSubmitting.value = false
      batchResult.value = null
    }
  }
)

// Clear selected accounts when operation changes (account type may switch)
watch(selectedOperation, () => {
  selectedAccountIds.clear()
  Object.keys(customAmounts).forEach((k) => delete customAmounts[k])
})

function toggleSelectAll() {
  if (allSelected.value) {
    selectedAccountIds.clear()
  } else {
    for (const a of availableAccounts.value) {
      selectedAccountIds.add(a.id)
    }
  }
}

function toggleAccount(id: string) {
  if (selectedAccountIds.has(id)) {
    selectedAccountIds.delete(id)
    delete customAmounts[id]
  } else {
    selectedAccountIds.add(id)
  }
}

function accountName(account: any): string {
  return (
    titledName(account.renterName, account.renterSalutation, t) ||
    titledName(account.ownerName, account.ownerSalutation, t) ||
    account.id.substring(0, 12)
  )
}

function accountNameById(id: string): string {
  const renter = props.renterAccounts.find((a) => a.id === id)
  if (renter) return titledName(renter.renterName, renter.renterSalutation, t) || id.substring(0, 12)
  const owner = props.ownerAccounts.find((a) => a.id === id)
  if (owner) return titledName(owner.ownerName, owner.ownerSalutation, t) || id.substring(0, 12)
  return id.substring(0, 12)
}

function getEntryAmount(accountId: string): number {
  if (amountMode.value === 'same') return uniformAmount.value || 0
  return customAmounts[accountId] || 0
}

// formatMoney imported from @/utils/currency

function formatAmountDisplay(value: number): string {
  return new Intl.NumberFormat('fr-FR').format(value)
}

function closeWizard() {
  if (!isSubmitting.value) {
    if (batchResult.value) {
      emit('submitted')
    }
    emit('close')
  }
}

async function submitBatch() {
  if (isSubmitting.value) return
  isSubmitting.value = true

  try {
    const entries = Array.from(selectedAccountIds).map((accountId) => ({
      accountId,
      amount: getEntryAmount(accountId),
      category: entryCategory.value,
      description: entryDescription.value,
      occurredAt: entryDate.value ? new Date(entryDate.value).toISOString() : undefined,
      notes: entryNotes.value || undefined
    }))

    const request: BatchLedgerRequest = {
      entryType: selectedOperation.value,
      entries
    }

    if (accountType.value === 'renter') {
      batchResult.value = await accountApi.postBatchRenterEntries(request)
    } else {
      batchResult.value = await accountApi.postBatchOwnerEntries(request)
    }
  } catch (err: any) {
    batchResult.value = {
      totalCount: selectedAccountIds.size,
      successCount: 0,
      failureCount: selectedAccountIds.size,
      totalAmount: { amount: 0, currency: getDefaultCurrency() },
      results: Array.from(selectedAccountIds).map((id) => ({
        accountId: id,
        success: false,
        error: err.message || 'Unknown error'
      }))
    }
  } finally {
    isSubmitting.value = false
  }
}
</script>
