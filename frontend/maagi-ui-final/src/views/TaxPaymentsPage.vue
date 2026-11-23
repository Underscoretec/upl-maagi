<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useTranslation } from 'i18next-vue'
import { taxApi } from '@/services/taxApi'
import type { TaxPaymentResponse, Money, PropertyTaxAccountListResponse } from '@/types/tax'
import Breadcrumb from '@/components/ui/Breadcrumb.vue'
import PageTitle from '@/components/ui/PageTitle.vue'
import LockOverlay from '@/components/ui/LockOverlay.vue'
import { Wallet, Plus } from 'lucide-vue-next'
import { useToast } from '@/composables/useToast'
import { useRolePermissions } from '@/composables/useRolePermissions'
import DatePicker from '@/components/ui/DatePicker.vue'

const { t } = useTranslation()
const toast = useToast()
const { record403Permission } = useRolePermissions()

const payments = ref<TaxPaymentResponse[]>([])
const total = ref(0)
const selectedYear = ref<number | ''>('')
const loading = ref(true)
const error = ref('')
const showRecordModal = ref(false)
const recordSubmitting = ref(false)

const accounts = ref<Array<{ id: string; label: string }>>([])

const recordForm = ref({
  tax_account_id: '',
  tax_year: new Date().getFullYear(),
  amount: '',
  payment_date: new Date().toISOString().slice(0, 10),
  reference: '',
  notes: '',
})

const breadcrumbItems = computed(() => [
  { label: t('tax.propertyTax', 'Property tax'), to: { name: 'property-tax-dashboard' } },
  { label: t('tax.taxPayments', 'Tax payments') },
])

function formatMoneyFromObj(m?: Money): string {
  if (!m) return '—'
  const cur = m.currency === 'XAF' ? 'XAF' : 'XOF'
  const f = String(Math.round(m.amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return (cur === 'XOF' || cur === 'XAF') ? `${f} FCFA` : `${f} ${cur}`
}

function formatDate(s?: string): string {
  if (!s) return '—'
  return new Date(s).toLocaleDateString(undefined, { dateStyle: 'medium' })
}

async function loadAccounts() {
  try {
    const res: PropertyTaxAccountListResponse = await taxApi.listAccounts({ limit: 100 })
    const list = res.accounts ?? []
    accounts.value = list.map((a) => ({
      id: a.id,
      label: `${a.jurisdiction_name || a.id}${a.owner_code ? ` (${a.owner_code})` : ''}`,
    }))
  } catch (e: unknown) {
    const err = e as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('tax:read')
    accounts.value = []
  }
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const res = await taxApi.listPayments({
      limit: 50,
      offset: 0,
      tax_year: selectedYear.value === '' ? undefined : selectedYear.value,
    })
    payments.value = res.payments ?? []
    total.value = res.total ?? 0
  } catch (e: unknown) {
    const err = e as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('tax:read')
    error.value = e instanceof Error ? (e as Error).message : 'Failed to load payments'
    payments.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

async function submitRecord() {
  const amount = Number(recordForm.value.amount)
  if (!recordForm.value.tax_account_id || !amount || amount <= 0) {
    toast.error(t('tax.recordPaymentInvalid', 'Please select an account and enter a valid amount.'))
    return
  }
  recordSubmitting.value = true
  try {
    await taxApi.recordPayment({
      tax_account_id: recordForm.value.tax_account_id,
      tax_year: recordForm.value.tax_year,
      amount: { amount, currency: 'XOF' },
      payment_date: recordForm.value.payment_date,
      reference: recordForm.value.reference || undefined,
      notes: recordForm.value.notes || undefined,
    })
    toast.success(t('tax.recordPaymentSuccess', 'Payment recorded successfully.'))
    showRecordModal.value = false
    recordForm.value = {
      tax_account_id: '',
      tax_year: new Date().getFullYear(),
      amount: '',
      payment_date: new Date().toISOString().slice(0, 10),
      reference: '',
      notes: '',
    }
    await load()
  } catch (e) {
    toast.error(e instanceof Error ? e.message : 'Failed to record payment')
  } finally {
    recordSubmitting.value = false
  }
}

onMounted(() => {
  load()
  loadAccounts()
})
watch(selectedYear, load)
</script>

<template>
  <div class="relative max-w-7xl mx-auto">
    <LockOverlay permission="tax:read" />
    <Breadcrumb :items="breadcrumbItems" />
    <div class="mt-2 mb-6 flex flex-wrap items-center justify-between gap-4">
      <PageTitle
        :title="t('tax.taxPayments', 'Tax payments')"
        subtitle="Record and view property tax payments."
      />
      <div class="flex items-center gap-3">
        <select
          v-model="selectedYear"
          class="rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm text-zinc-900 focus:border-primary focus:outline-none focus:ring-2 focus:ring-primary/20"
        >
          <option :value="''">{{ t('tax.allYears', 'All years') }}</option>
          <option
            v-for="y in [new Date().getFullYear(), new Date().getFullYear() - 1, new Date().getFullYear() - 2]"
            :key="y"
            :value="y"
          >
            {{ y }}
          </option>
        </select>
        <button
          type="button"
          class="inline-flex items-center gap-2 rounded-lg bg-primary px-4 py-2 text-sm font-medium text-white hover:bg-primary-700"
          @click="showRecordModal = true"
        >
          <Plus class="h-4 w-4" />
          {{ t('tax.recordPayment', 'Record payment') }}
        </button>
      </div>
    </div>

    <div v-if="loading" class="flex items-center justify-center min-h-[200px]">
      <div class="h-10 w-10 animate-spin rounded-full border-4 border-zinc-200 border-t-primary" />
    </div>
    <div v-else-if="error" class="rounded-xl border border-red-200 bg-red-50 p-6 text-center">
      <p class="text-sm font-medium text-red-700">{{ error }}</p>
      <button type="button" class="mt-3 rounded-lg bg-primary px-4 py-2 text-sm font-medium text-white hover:bg-primary-700" @click="load">
        {{ t('common.retry', 'Retry') }}
      </button>
    </div>
    <div v-else class="rounded-xl border border-zinc-100 bg-white shadow-sm overflow-hidden">
      <template v-if="payments.length === 0">
        <div class="flex flex-col items-center justify-center py-16 text-center px-6">
          <Wallet class="h-12 w-12 text-zinc-400 mb-3" />
          <p class="text-sm font-medium text-zinc-500">{{ t('tax.noPayments', 'No payments found') }}</p>
          <button
            type="button"
            class="mt-3 inline-flex items-center gap-2 rounded-lg bg-primary px-4 py-2 text-sm font-medium text-white hover:bg-primary-700"
            @click="showRecordModal = true"
          >
            <Plus class="h-4 w-4" />
            {{ t('tax.recordPayment', 'Record payment') }}
          </button>
        </div>
      </template>
      <div v-else class="overflow-x-auto">
        <table class="w-full text-sm">
          <thead>
            <tr class="border-b border-zinc-100 bg-zinc-50 text-left">
              <th class="px-6 py-3 font-medium text-zinc-600">{{ t('tax.paymentDate', 'Date') }}</th>
              <th class="px-6 py-3 font-medium text-zinc-600">{{ t('tax.reference', 'Reference') }}</th>
              <th class="px-6 py-3 font-medium text-zinc-600">{{ t('tax.taxYear', 'Year') }}</th>
              <th class="px-6 py-3 font-medium text-zinc-600">{{ t('tax.amount', 'Amount') }}</th>
              <th class="px-6 py-3 font-medium text-zinc-600">{{ t('tax.method', 'Method') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="p in payments"
              :key="p.id"
              class="border-b border-zinc-100 hover:bg-zinc-50"
            >
              <td class="px-6 py-3 text-zinc-900">{{ formatDate(p.payment_date) }}</td>
              <td class="px-6 py-3 text-zinc-600">{{ p.payment_reference || p.receipt_number || '—' }}</td>
              <td class="px-6 py-3 text-zinc-600">{{ p.tax_year }}</td>
              <td class="px-6 py-3 font-medium tabular-nums text-primary">{{ formatMoneyFromObj(p.amount) }}</td>
              <td class="px-6 py-3 text-zinc-600">{{ p.payment_method || '—' }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Record payment modal -->
    <Teleport to="body">
      <div
        v-if="showRecordModal"
        class="fixed inset-0 z-50 flex items-center justify-center bg-zinc-900/30 p-4"
        @click.self="showRecordModal = false"
      >
        <div class="w-full max-w-md rounded-xl border border-zinc-200 bg-white shadow-xl">
          <div class="border-b border-zinc-100 px-6 py-4">
            <h2 class="text-lg font-semibold text-zinc-900">{{ t('tax.recordPayment', 'Record payment') }}</h2>
          </div>
          <form class="p-6 space-y-4" @submit.prevent="submitRecord">
            <div>
              <label class="block text-sm font-medium text-zinc-600 mb-1">{{ t('tax.taxAccount', 'Tax account') }}</label>
              <select
                v-model="recordForm.tax_account_id"
                required
                class="w-full rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm text-zinc-900 focus:border-primary focus:outline-none focus:ring-2 focus:ring-primary/20"
              >
                <option value="">{{ t('common.select', 'Select...') }}</option>
                <option v-for="a in accounts" :key="a.id" :value="a.id">{{ a.label }}</option>
              </select>
            </div>
            <div class="grid grid-cols-2 gap-4">
              <div>
                <label class="block text-sm font-medium text-zinc-600 mb-1">{{ t('tax.taxYear', 'Year') }}</label>
                <input
                  v-model.number="recordForm.tax_year"
                  type="number"
                  min="2020"
                  max="2050"
                  required
                  class="w-full rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm text-zinc-900 focus:border-primary focus:outline-none"
                />
              </div>
              <div>
                <label class="block text-sm font-medium text-zinc-600 mb-1">{{ t('tax.amount', 'Amount') }}</label>
                <input
                  v-model="recordForm.amount"
                  type="number"
                  min="1"
                  step="1"
                  required
                  class="w-full rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm text-zinc-900 focus:border-primary focus:outline-none"
                />
              </div>
            </div>
            <div>
              <label class="block text-sm font-medium text-zinc-600 mb-1">{{ t('tax.paymentDate', 'Date') }}</label>
              <DatePicker v-model="recordForm.payment_date" required />
            </div>
            <div>
              <label class="block text-sm font-medium text-zinc-600 mb-1">{{ t('tax.reference', 'Reference') }}</label>
              <input
                v-model="recordForm.reference"
                type="text"
                class="w-full rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm text-zinc-900 focus:border-primary focus:outline-none"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-zinc-600 mb-1">{{ t('common.notes', 'Notes') }}</label>
              <textarea
                v-model="recordForm.notes"
                rows="2"
                class="w-full rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm text-zinc-900 focus:border-primary focus:outline-none"
              />
            </div>
            <div class="flex justify-end gap-3 pt-2">
              <button
                type="button"
                class="rounded-lg border border-zinc-200 bg-white px-4 py-2 text-sm font-medium text-zinc-600 hover:bg-zinc-50"
                @click="showRecordModal = false"
              >
                {{ t('common.cancel', 'Cancel') }}
              </button>
              <button
                type="submit"
                :disabled="recordSubmitting"
                class="rounded-lg bg-primary px-4 py-2 text-sm font-medium text-white hover:bg-primary-700 disabled:opacity-50"
              >
                {{ recordSubmitting ? t('common.saving', 'Saving...') : t('tax.recordPayment', 'Record payment') }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </Teleport>
  </div>
</template>
