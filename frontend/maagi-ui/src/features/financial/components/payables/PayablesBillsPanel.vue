<template>
  <section v-if="loading || error || bills.length || paidMode" class="rounded-xl border border-gray-200 bg-white shadow-sm" data-testid="payables-bills">
    <header class="flex flex-wrap items-baseline justify-between gap-2 border-b border-gray-100 px-4 py-3">
      <div>
        <h2 class="text-sm font-semibold text-gray-900">{{ paidMode ? t('paymentCenter.history.bills.title') : t('paymentCenter.payables.bills.title') }}</h2>
        <p class="text-xs text-gray-500">{{ paidMode ? t('paymentCenter.history.bills.hint') : t('paymentCenter.payables.bills.hint') }}</p>
      </div>
      <p v-if="bills.length" class="text-sm font-semibold tabular-nums text-gray-900" data-testid="payables-bills-total">
        {{ t('paymentCenter.payables.bills.total', { count: total }, total) }} · {{ formatMoney(sum, currency) }}
      </p>
    </header>
    <p v-if="paidMode && !loading && !error && !bills.length" class="px-4 py-8 text-center text-sm text-gray-500" data-testid="payables-bills-empty">
      {{ t('paymentCenter.history.bills.empty') }}
    </p>
    <p v-if="loading" class="px-4 py-6 text-center text-sm text-gray-500">{{ t('paymentCenter.loading') }}</p>
    <p v-else-if="error" class="px-4 py-4 text-sm text-red-700" data-testid="payables-bills-error">{{ t('paymentCenter.payables.bills.loadFailed') }}</p>
    <div v-else-if="bills.length" class="overflow-x-auto">
      <table class="min-w-full divide-y divide-gray-100">
        <thead class="bg-gray-50">
          <tr>
            <th scope="col" :class="th('left', 'px-4')">{{ t('paymentCenter.payables.bills.col.supplier') }}</th>
            <th scope="col" :class="th('right')">{{ t('paymentCenter.table.amount') }}</th>
            <th scope="col" :class="th('left')">{{ t('paymentCenter.payables.funding') }}</th>
            <th scope="col" :class="th('left')">{{ paidMode ? t('paymentCenter.detail.paidOn') : t('paymentCenter.payables.bills.col.due') }}</th>
            <th scope="col" :class="th('right', 'px-4')"><span class="sr-only">{{ t('paymentCenter.table.actions') }}</span></th>
          </tr>
        </thead>
        <tbody class="divide-y divide-gray-100">
          <tr v-for="bill in bills" :key="bill.id" :data-testid="`payables-bill-${bill.id}`">
            <td class="px-4 py-2.5">
              <p class="text-sm font-medium text-gray-900">{{ billTitle(bill) }}</p>
              <p class="max-w-xs truncate text-xs text-gray-500" :title="bill.description">{{ bill.description }}</p>
            </td>
            <td class="whitespace-nowrap px-3 py-2.5 text-right text-sm font-semibold tabular-nums text-gray-900">
              {{ formatMoney(bill.total_amount.amount_major, bill.total_amount.currency) }}
            </td>
            <td class="px-3 py-2.5">
              <span class="inline-flex items-center gap-1.5 whitespace-nowrap text-sm text-gray-700" :data-testid="`payables-bill-funding-${bill.id}`">
                <span class="h-2 w-2 flex-none rounded-full" :class="FUNDING_DOT[billFunding(bill)]" aria-hidden="true" />
                {{ t(`paymentCenter.funding.${billFunding(bill)}`) }}
              </span>
            </td>
            <td v-if="paidMode" class="whitespace-nowrap px-3 py-2.5 text-sm text-gray-600">
              {{ bill.paid_date ? formatCalendarDate(bill.paid_date) : '—' }}
            </td>
            <td v-else class="whitespace-nowrap px-3 py-2.5 text-sm" :class="isOverdue(bill.due_date) ? 'font-medium text-red-700' : 'text-gray-600'">
              {{ bill.due_date ? formatCalendarDate(bill.due_date) : '—' }}
            </td>
            <td class="whitespace-nowrap px-4 py-2.5 text-right">
              <div class="flex items-center justify-end gap-3">
                <router-link :to="{ name: 'expenses-detail', params: { id: bill.id } }" class="text-sm text-gray-600 hover:underline" :data-testid="`payables-bill-open-${bill.id}`">
                  {{ t('paymentCenter.payables.bills.view') }}
                </router-link>
                <template v-if="!paidMode">
                  <!-- Being paid by a vendor payment: it can't be paid again. -->
                  <span v-if="bill.payment_in_progress" class="rounded-full bg-amber-50 px-2.5 py-0.5 text-xs font-medium text-amber-800" :data-testid="`payables-bill-in-progress-${bill.id}`">
                    {{ t('paymentCenter.payables.bills.inProgress', { status: statusLabel(bill.payment_in_progress.disbursement_status) }) }}
                  </span>
                  <div v-else class="relative">
                    <button type="button" class="btn-primary px-3 py-1 text-sm" :aria-expanded="bill.vendor_id ? menuFor === bill.id : undefined" :data-testid="`payables-bill-pay-${bill.id}`" @click="onPay(bill)">
                      {{ t('paymentCenter.payables.bills.pay') }}
                    </button>
                    <template v-if="menuFor === bill.id">
                      <button type="button" class="fixed inset-0 z-10 cursor-default" :aria-label="t('paymentCenter.payables.bills.closeMenu')" @click="menuFor = ''" />
                      <div class="absolute right-0 top-full z-20 mt-1.5 w-72 rounded-lg border border-gray-200 bg-white p-1 text-left shadow-lg" role="menu" :data-testid="`payables-bill-pay-menu-${bill.id}`">
                        <button type="button" role="menuitem" class="flex w-full gap-2.5 rounded-md p-2.5 text-left hover:bg-gray-50" :data-testid="`payables-bill-prepare-${bill.id}`" @click="prepare(bill)">
                          <DevicePhoneMobileIcon class="mt-0.5 h-5 w-5 flex-none text-gray-500" aria-hidden="true" />
                          <span class="whitespace-normal">
                            <span class="block text-sm font-medium text-gray-900">{{ t('paymentCenter.payables.bills.prepare') }}</span>
                            <span class="block text-xs text-gray-500">{{ t('paymentCenter.payables.bills.prepareHint') }}</span>
                          </span>
                        </button>
                        <button type="button" role="menuitem" class="flex w-full gap-2.5 rounded-md p-2.5 text-left hover:bg-gray-50" :data-testid="`payables-bill-already-paid-${bill.id}`" @click="menuFor = ''; startPay(bill)">
                          <CheckIcon class="mt-0.5 h-5 w-5 flex-none text-gray-500" aria-hidden="true" />
                          <span class="whitespace-normal">
                            <span class="block text-sm font-medium text-gray-900">{{ t('paymentCenter.payables.bills.alreadyPaid') }}</span>
                            <span class="block text-xs text-gray-500">{{ t('paymentCenter.payables.bills.alreadyPaidHint') }}</span>
                          </span>
                        </button>
                      </div>
                    </template>
                  </div>
                </template>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
      <div v-if="bills.length < total" class="border-t border-gray-100 px-4 py-3 text-center">
        <button type="button" class="text-sm font-medium text-primary-700 hover:underline" :disabled="loadingMore" data-testid="payables-bills-more" @click="loadMore">
          {{ t('paymentCenter.history.bills.more', { shown: bills.length, total }) }}
        </button>
      </div>
    </div>
    <ExpensePayDialog v-model="payOpen" :summary="paySummary" :submit="payBill" @paid="onPaid" />
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { expensesApiClient } from '@/features/expenses/services/expenseApi'
import type { Expense, ExpenseFilter } from '@/features/expenses/types/expense'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { FUNDING_DOT, type FundingKey } from './funding'
import ExpensePayDialog, { type ExpensePayDetails } from '@/features/expenses/components/ExpensePayDialog.vue'
import { useToast } from '@/composables/useToast'
import { CheckIcon, DevicePhoneMobileIcon } from '@heroicons/vue/24/outline'

/**
 * Supplier bills in the Payment Center. to_pay (Payables): approved bills not paid yet, soonest due
 * first, each with Pay. paid (History): bills paid between paidFrom and paidTo.
 */
const props = withDefaults(defineProps<{
  mode?: 'to_pay' | 'paid'
  paidFrom?: string
  paidTo?: string
}>(), { mode: 'to_pay', paidFrom: '', paidTo: '' })

const emit = defineEmits<{
  (e: 'loaded', count: number): void
  (e: 'summary', summary: { count: number; total: number }): void
  (e: 'paid'): void
  /** Pay a vendor's bill through a vendor payment (New Disbursement, on this bill). */
  (e: 'prepare', bill: Expense): void
}>()
const { t, te } = useI18n()

/** The supplier, else what the bill is for (imported bills often name no supplier). */
function billTitle(bill: Expense): string {
  if (bill.vendor_name || bill.recipient_name) return (bill.vendor_name || bill.recipient_name) as string
  const key = `expenses.category.${bill.category}`
  return te(key) ? t(key) : t('paymentCenter.payables.bills.noSupplier')
}

const PAGE = 50
const paidMode = computed(() => props.mode === 'paid')
const bills = ref<Expense[]>([])
const total = ref(0)
const page = ref(1)
const loading = ref(false)
const loadingMore = ref(false)
const error = ref(false)
// The server's total over every matching bill (minor units), not just the rows shown.
const amountTotal = ref<number | null>(null)
const serverCurrency = ref('')

const currency = computed(() => serverCurrency.value || bills.value[0]?.total_amount.currency || 'XOF')
const sum = computed(() => amountTotal.value !== null
  ? fromMinorUnits(amountTotal.value, currency.value)
  : bills.value.reduce((acc, b) => acc + (b.total_amount.amount_major ?? 0), 0))

function filter(): ExpenseFilter {
  if (!paidMode.value) return { status: 'approved' }
  return { status: 'paid', ...(props.paidFrom ? { paid_from: props.paidFrom } : {}), ...(props.paidTo ? { paid_to: props.paidTo } : {}) }
}

// Bills to pay: soonest due first, none last. Paid bills: most recent first.
function order(list: Expense[]): Expense[] {
  return paidMode.value
    ? [...list].sort((a, b) => (b.paid_date ?? '').localeCompare(a.paid_date ?? ''))
    : [...list].sort((a, b) => (a.due_date ?? '9999').localeCompare(b.due_date ?? '9999'))
}

function th(align: 'left' | 'right', x = 'px-3'): string {
  return `${x} py-2.5 text-${align} text-xs font-medium uppercase tracking-wider text-gray-500`
}

/** Who pays an approved bill: the owner (from their funds or by an agency advance), the agency, or the renter. */
function billFunding(bill: Expense): FundingKey {
  switch (bill.bearer_type) {
    case 'owner':
      return bill.funded_by === 'agency_advance' || bill.funded_by === 'agency_loan' ? 'advance' : 'owner_funds'
    case 'agency':
      return 'agency_funds'
    case 'renter':
      return 'renter'
    default:
      return 'passthrough'
  }
}

function isOverdue(due?: string): boolean {
  return !!due && new Date(due).getTime() < Date.now()
}

async function load(): Promise<void> {
  loading.value = true
  error.value = false
  page.value = 1
  try {
    const res = await expensesApiClient.listExpenses(filter(), 1, PAGE)
    bills.value = order(res.expenses)
    total.value = res.total
    amountTotal.value = res.amount_total ?? null
    serverCurrency.value = res.currency ?? ''
    emit('loaded', res.total)
    emit('summary', { count: res.total, total: sum.value })
  } catch {
    error.value = true
  } finally {
    loading.value = false
  }
}

async function loadMore(): Promise<void> {
  loadingMore.value = true
  try {
    const res = await expensesApiClient.listExpenses(filter(), page.value + 1, PAGE)
    page.value += 1
    bills.value = order([...bills.value, ...res.expenses])
  } catch {
    error.value = true
  } finally {
    loadingMore.value = false
  }
}

watch(() => [props.mode, props.paidFrom, props.paidTo], () => { void load() })

// Paying a bill records the payment on the expense (day, method, reference); it then leaves
// Payables and appears in History under supplier bills.
const notify = useToast()
const paying = ref<Expense | null>(null)
const payOpen = ref(false)
const paySummary = computed(() => paying.value
  ? `${billTitle(paying.value)} · ${formatMoney(paying.value.total_amount.amount_major, paying.value.total_amount.currency)}`
  : '')

function startPay(bill: Expense): void {
  paying.value = bill
  payOpen.value = true
}

async function payBill(paidAt: string, details: ExpensePayDetails): Promise<void> {
  if (!paying.value) return
  await expensesApiClient.markExpensePaid(paying.value.id, paidAt, details)
}

async function onPaid(): Promise<void> {
  notify.success(t('paymentCenter.payables.bills.paid'))
  paying.value = null
  emit('paid')
  await load()
}

// A vendor's bill is paid one of two ways: through a vendor payment (signature, account, proof),
// or recorded as already paid. A bill with no vendor can only be recorded as paid.
const menuFor = ref('')
function onPay(bill: Expense): void {
  if (!bill.vendor_id) {
    startPay(bill)
    return
  }
  menuFor.value = menuFor.value === bill.id ? '' : bill.id
}
function prepare(bill: Expense): void {
  menuFor.value = ''
  emit('prepare', bill)
}
function statusLabel(status: string): string {
  const key = `disbursement.status.${status}`
  return te(key) ? t(key) : ''
}

defineExpose({ reload: load })
onMounted(load)
</script>
