<template>
  <div
    v-if="isOpen"
    class="fixed inset-0 z-50 overflow-y-auto"
    aria-labelledby="modal-title"
    role="dialog"
    aria-modal="true"
  >
    <div class="flex min-h-screen items-end justify-center px-4 pb-20 pt-4 text-center sm:block sm:p-0">
      <div
        class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity"
        aria-hidden="true"
        @click="closeModal"
      ></div>

      <span class="hidden sm:inline-block sm:h-screen sm:align-middle" aria-hidden="true">&#8203;</span>

      <div class="inline-block w-full max-w-lg transform overflow-hidden rounded-lg bg-white px-4 pb-4 pt-5 text-left align-bottom shadow-xl transition-all sm:my-8 sm:p-6 sm:align-middle">
        <!-- Header -->
        <div class="mb-4">
          <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full" :class="headerIconBgClass">
            <svg class="h-6 w-6" :class="headerIconClass" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" d="M12 6v12m-3-2.818l.879.659c1.171.879 3.07.879 4.242 0 1.172-.879 1.172-2.303 0-3.182C13.536 12.219 12.768 12 12 12c-.725 0-1.45-.22-2.003-.659-1.106-.879-1.106-2.303 0-3.182s2.9-.879 4.006 0l.415.33M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
          </div>
          <div class="mt-3 text-center sm:mt-5">
            <h3 id="modal-title" class="text-lg font-semibold leading-6 text-gray-900">
              {{ $t('accounts.entryModal.title', { entryType: $t(`accounts.entryType.${entryType}`) }) }}
            </h3>
          </div>
        </div>

        <!-- Error message -->
        <div v-if="errorMessage" class="mb-4 rounded-md bg-red-50 p-3">
          <p class="text-sm text-red-700">{{ errorMessage }}</p>
        </div>

        <form @submit.prevent="handleSubmit" class="space-y-4">
          <!-- Amount -->
          <div>
            <label for="entry-amount" class="block text-sm font-medium leading-6 text-gray-900">
              {{ $t('accounts.entryModal.amount') }} *
            </label>
            <div class="mt-1 relative rounded-md shadow-sm">
              <input
                id="entry-amount"
                v-model.number="form.amount"
                type="number"
                min="1"
                required
                :placeholder="$t('accounts.entryModal.amountPlaceholder')"
                class="block w-full rounded-md border-0 py-1.5 pl-3 pr-16 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6"
              />
              <div class="absolute inset-y-0 right-0 flex items-center pr-3">
                <span class="text-gray-500 sm:text-sm">{{ form.currency || 'XOF' }}</span>
              </div>
            </div>
          </div>

          <!-- Category -->
          <div>
            <label for="entry-category" class="block text-sm font-medium leading-6 text-gray-900">
              {{ $t('accounts.entryModal.category') }}
            </label>
            <select
              id="entry-category"
              v-model="form.category"
              class="mt-1 block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-indigo-600 sm:text-sm sm:leading-6"
            >
              <option value="">{{ $t('accounts.entryModal.categoryPlaceholder') }}</option>
              <option v-for="cat in availableCategories" :key="cat" :value="cat">
                {{ $t(`accounts.entryModal.categories.${cat}`) }}
              </option>
            </select>
          </div>

          <!-- Description -->
          <div>
            <label for="entry-description" class="block text-sm font-medium leading-6 text-gray-900">
              {{ $t('accounts.entryModal.description') }} *
            </label>
            <input
              id="entry-description"
              v-model="form.description"
              type="text"
              required
              :placeholder="$t('accounts.entryModal.descriptionPlaceholder')"
              class="mt-1 block w-full rounded-md border-0 py-1.5 pl-3 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6"
            />
          </div>

          <!-- Date -->
          <div>
            <label for="entry-date" class="block text-sm font-medium leading-6 text-gray-900">
              {{ $t('accounts.entryModal.date') }}
            </label>
            <input
              id="entry-date"
              v-model="form.occurredAt"
              type="date"
              class="mt-1 block w-full rounded-md border-0 py-1.5 pl-3 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6"
            />
          </div>

          <!-- Payout Reference (only for payout type) -->
          <div v-if="entryType === 'payout'">
            <label for="payout-ref" class="block text-sm font-medium leading-6 text-gray-900">
              {{ $t('accounts.entryModal.payoutReference') }}
            </label>
            <input
              id="payout-ref"
              v-model="form.payoutReference"
              type="text"
              :placeholder="$t('accounts.entryModal.payoutReferencePlaceholder')"
              class="mt-1 block w-full rounded-md border-0 py-1.5 pl-3 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6"
            />
          </div>

          <!-- Double-entry fields -->
          <template v-if="enableDoubleEntry">
            <div>
              <label for="owner-account" class="block text-sm font-medium leading-6 text-gray-900">
                {{ $t('accounts.entryModal.ownerAccount') }} *
              </label>
              <select
                id="owner-account"
                v-model="form.ownerAccountId"
                required
                class="mt-1 block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-indigo-600 sm:text-sm sm:leading-6"
              >
                <option value="">{{ $t('accounts.entryModal.ownerAccountPlaceholder') }}</option>
                <option v-for="owner in ownerAccounts" :key="owner.id" :value="owner.id">
                  {{ titledName(owner.ownerName, owner.ownerSalutation, t) || owner.id.substring(0, 8) }}
                </option>
              </select>
            </div>

            <div>
              <div class="flex items-center justify-between">
                <label for="commission-rate" class="block text-sm font-medium leading-6 text-gray-900">
                  {{ $t('accounts.entryModal.commissionRate') }}
                </label>
                <label class="inline-flex items-center gap-1.5 cursor-pointer">
                  <input
                    v-model="commissionOverride"
                    type="checkbox"
                    class="h-3.5 w-3.5 rounded border-gray-300 text-indigo-600 focus:ring-indigo-600"
                  />
                  <span class="text-xs text-gray-500">{{ $t('accounts.entryModal.overrideCommission') }}</span>
                </label>
              </div>
              <input
                id="commission-rate"
                v-model.number="form.commissionRate"
                type="number"
                min="0"
                max="100"
                step="0.1"
                :disabled="!commissionOverride"
                :class="[
                  'mt-1 block w-full rounded-md border-0 py-1.5 pl-3 text-gray-900 ring-1 ring-inset ring-gray-300 sm:text-sm sm:leading-6',
                  commissionOverride
                    ? 'focus:ring-2 focus:ring-inset focus:ring-indigo-600'
                    : 'bg-gray-50 text-gray-500 cursor-not-allowed'
                ]"
              />
              <p v-if="selectedOwnerName && !commissionOverride" class="mt-1 text-xs text-gray-400">
                {{ $t('accounts.entryModal.commissionFromOwner', { owner: selectedOwnerName }) }}
              </p>
            </div>

            <!-- Commission Preview -->
            <div v-if="form.amount > 0 && form.commissionRate > 0" class="rounded-md bg-blue-50 p-3">
              <p class="text-sm font-medium text-blue-800">{{ $t('accounts.entryModal.commissionPreview') }}</p>
              <div class="mt-1 flex justify-between text-sm text-blue-700">
                <span>{{ $t('accounts.entryModal.ownerReceives') }}:</span>
                <span class="font-medium">{{ formatAmount(ownerReceivesAmount) }} {{ form.currency || 'XOF' }}</span>
              </div>
              <div class="flex justify-between text-sm text-blue-700">
                <span>{{ $t('accounts.entryModal.agencyCommission') }}:</span>
                <span class="font-medium">{{ formatAmount(commissionAmount) }} {{ form.currency || 'XOF' }}</span>
              </div>
            </div>
          </template>

          <!-- Notes -->
          <div>
            <label for="entry-notes" class="block text-sm font-medium leading-6 text-gray-900">
              {{ $t('accounts.entryModal.notes') }}
            </label>
            <textarea
              id="entry-notes"
              v-model="form.notes"
              rows="2"
              :placeholder="$t('accounts.entryModal.notesPlaceholder')"
              class="mt-1 block w-full rounded-md border-0 py-1.5 pl-3 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6"
            ></textarea>
          </div>

          <!-- Actions -->
          <div class="mt-5 sm:mt-6 sm:grid sm:grid-flow-row-dense sm:grid-cols-2 sm:gap-3">
            <button
              type="submit"
              :disabled="!isValid || isSubmitting"
              class="btn-primary w-full justify-center disabled:opacity-50 disabled:cursor-not-allowed sm:col-start-2"
            >
              {{ isSubmitting ? $t('accounts.entryModal.submitting') : $t('accounts.entryModal.submit') }}
            </button>
            <button
              type="button"
              class="btn-outline w-full justify-center sm:col-start-1 mt-3 sm:mt-0"
              @click="closeModal"
            >
              {{ $t('accounts.entryModal.cancel') }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import type { OwnerAccount, Money } from '@/types/account'
import { formatMoney } from '@/utils/currency'

const { t } = useI18n()

const props = defineProps<{
  isOpen: boolean
  accountType: 'renter' | 'owner' | 'agency'
  entryType: 'charge' | 'payment' | 'credit' | 'debit' | 'refund' | 'payout'
  enableDoubleEntry?: boolean
  ownerAccounts?: OwnerAccount[]
  defaultCommissionRate?: number
  currency?: string
  errorMessage?: string
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'submit', data: any): void
}>()

const isSubmitting = ref(false)
const commissionOverride = ref(false)

const selectedOwnerName = computed(() => {
  if (!form.value.ownerAccountId || !props.ownerAccounts) return ''
  const owner = props.ownerAccounts.find(o => o.id === form.value.ownerAccountId)
  return titledName(owner?.ownerName, owner?.ownerSalutation, t)
})

const form = ref({
  amount: 0,
  currency: props.currency || 'XOF',
  category: '',
  description: '',
  occurredAt: new Date().toISOString().split('T')[0],
  notes: '',
  payoutReference: '',
  ownerAccountId: '',
  commissionRate: props.defaultCommissionRate || 0
})

// Reset form when modal opens
watch(() => props.isOpen, (open) => {
  if (open) {
    // Auto-select owner if exactly one is available (resolved via lease chain)
    const autoOwnerId = props.ownerAccounts?.length === 1 ? props.ownerAccounts[0].id : ''
    const autoCommission = props.ownerAccounts?.length === 1
      ? (props.ownerAccounts[0].commissionRate ?? props.defaultCommissionRate ?? 0)
      : (props.defaultCommissionRate || 0)
    form.value = {
      amount: 0,
      currency: props.currency || 'XOF',
      category: '',
      description: '',
      occurredAt: new Date().toISOString().split('T')[0],
      notes: '',
      payoutReference: '',
      ownerAccountId: autoOwnerId,
      commissionRate: autoCommission
    }
    isSubmitting.value = false
    commissionOverride.value = false
  }
})

// Auto-update commission rate when owner selection changes (unless overridden)
watch(() => form.value.ownerAccountId, (newOwnerId) => {
  if (!newOwnerId || !props.ownerAccounts || commissionOverride.value) return
  const owner = props.ownerAccounts.find(o => o.id === newOwnerId)
  if (owner) {
    form.value.commissionRate = owner.commissionRate ?? props.defaultCommissionRate ?? 0
  }
})

const availableCategories = computed(() => {
  if (props.accountType === 'renter') {
    switch (props.entryType) {
      case 'charge': return ['rent', 'late_fee', 'utility', 'maintenance', 'deposit', 'other']
      case 'payment': return ['rent_payment', 'deposit', 'other']
      case 'refund': return ['refund', 'deposit', 'other']
      default: return ['other']
    }
  } else if (props.accountType === 'agency') {
    switch (props.entryType) {
      case 'credit': return ['commission_income', 'management_fee', 'other']
      case 'debit': return ['office_expense', 'marketing', 'insurance', 'legal_fees', 'maintenance', 'other']
      default: return ['other']
    }
  } else {
    switch (props.entryType) {
      case 'credit': return ['rent', 'commission_income', 'other']
      case 'debit': return ['payout', 'management_fee', 'maintenance', 'other']
      case 'payout': return ['payout']
      default: return ['other']
    }
  }
})

const headerIconBgClass = computed(() => {
  if (['charge', 'debit'].includes(props.entryType)) return 'bg-red-100'
  if (['payment', 'credit', 'refund'].includes(props.entryType)) return 'bg-green-100'
  return 'bg-blue-100'
})

const headerIconClass = computed(() => {
  if (['charge', 'debit'].includes(props.entryType)) return 'text-red-600'
  if (['payment', 'credit', 'refund'].includes(props.entryType)) return 'text-green-600'
  return 'text-blue-600'
})

const commissionAmount = computed(() => {
  if (!form.value.amount || !form.value.commissionRate) return 0
  return Math.round(form.value.amount * (form.value.commissionRate / 100))
})

const ownerReceivesAmount = computed(() => {
  return form.value.amount - commissionAmount.value
})

const isValid = computed(() => {
  if (!form.value.amount || form.value.amount <= 0) return false
  if (!form.value.description) return false
  if (props.enableDoubleEntry && !form.value.ownerAccountId) return false
  return true
})

// formatMoney imported from @/utils/currency

function formatAmount(value: number): string {
  return new Intl.NumberFormat('fr-FR').format(value)
}

function closeModal() {
  if (!isSubmitting.value) {
    emit('close')
  }
}

async function handleSubmit() {
  if (!isValid.value || isSubmitting.value) return
  isSubmitting.value = true
  try {
    emit('submit', { ...form.value })
  } finally {
    isSubmitting.value = false
  }
}
</script>
