<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { ChevronRight, Plus, Receipt as ReceiptIcon } from 'lucide-vue-next'
import Icon from '@/components/ui/Icon.vue'
import { expenseApi } from '@/services/expenseApi'
import type { Expense, ExpenseStatus } from '@/types/expense'
import { useRolePermissions } from '@/composables/useRolePermissions'

interface Props {
  /** Owner whose expenses we're listing. */
  ownerId: string
  /** Cap on rows shown in the inline card. Operators expand via "View all". */
  limit?: number
}

const props = withDefaults(defineProps<Props>(), { limit: 5 })

const { t } = useTranslation()
const router = useRouter()
const { record403Permission, isDenied } = useRolePermissions()

const isLoading = ref(true)
const expenses = ref<Expense[]>([])
const totalCount = ref(0)

const fetchExpenses = async () => {
  if (!props.ownerId) return
  isLoading.value = true
  try {
    // Pull expenses where this owner is the bearer (directly billed to them).
    // Limit to a small page — the operator can hit "View all" to open the
    // full expenses list filtered by this bearer.
    const res = await expenseApi.listExpenses({ bearer_id: props.ownerId }, 1, props.limit + 1)
    expenses.value = (res.expenses || []).slice(0, props.limit)
    totalCount.value = res.total ?? expenses.value.length
  } catch (err: unknown) {
    const e = err as { response?: { status?: number } }
    if (e?.response?.status === 403) record403Permission('expenses:read')
    else console.error('Failed to load owner expenses:', err)
    expenses.value = []
    totalCount.value = 0
  } finally {
    isLoading.value = false
  }
}

onMounted(fetchExpenses)
watch(() => props.ownerId, fetchExpenses)

defineExpose({ refresh: fetchExpenses })

// ── Display helpers ───────────────────────────────────────────────────────

/** Tenant-default currency formatting. */
function formatAmount(amount: number, currency = 'XOF'): string {
  const rounded = Math.round(amount)
  const f = String(rounded).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return currency === 'XOF' || currency === 'XAF' ? `${f} FCFA` : `${f} ${currency}`
}

function formatDate(dateStr?: string): string {
  if (!dateStr) return '—'
  try {
    return new Date(dateStr).toLocaleDateString(undefined, {
      day: '2-digit', month: 'short', year: 'numeric',
    })
  } catch { return '—' }
}

/** Pill styling for the expense status. Kept in sync with the wave-4
 *  payment-clearance palette so the same status colours read consistently
 *  across the app. */
function statusPillClass(status: ExpenseStatus): string {
  switch (status) {
    case 'paid':
      return 'bg-emerald-50 text-emerald-700 ring-1 ring-emerald-200 dark:bg-emerald-900/20 dark:text-emerald-300 dark:ring-emerald-800/60'
    case 'approved':
      return 'bg-sky-50 text-sky-700 ring-1 ring-sky-200 dark:bg-sky-900/20 dark:text-sky-300 dark:ring-sky-800/60'
    case 'pending_approval':
      return 'bg-amber-50 text-amber-800 ring-1 ring-amber-200 dark:bg-amber-900/20 dark:text-amber-300 dark:ring-amber-800/60'
    case 'rejected':
    case 'voided':
      return 'bg-rose-50 text-rose-700 ring-1 ring-rose-200 dark:bg-rose-900/20 dark:text-rose-300 dark:ring-rose-800/60'
    case 'draft':
    default:
      return 'bg-slate-100 text-slate-700 ring-1 ring-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:ring-slate-700'
  }
}

function statusLabel(status: ExpenseStatus): string {
  // Existing i18n namespace is `expenses.statuses.*` (plural). Reuse so we
  // don't drift across the app.
  return t(`expenses.statuses.${status}`, status.replace('_', ' '))
}

function amountOf(e: Expense): number {
  const m = e.total_amount ?? e.amount
  if (!m) return 0
  return (m as { amount_major?: number; amount: number }).amount_major ?? m.amount
}

function currencyOf(e: Expense): string {
  return e.total_amount?.currency ?? e.amount?.currency ?? 'XOF'
}

const totalSpend = computed(() =>
  expenses.value
    .filter((e) => e.status === 'paid' || e.status === 'approved')
    .reduce((sum, e) => sum + amountOf(e), 0),
)

const totalCurrency = computed(() => currencyOf(expenses.value[0] ?? ({} as Expense)) || 'XOF')

const denied = computed(() => isDenied('expenses:read'))

function handleRecordExpense() {
  router.push({ name: 'expense-create', query: { owner_id: props.ownerId } })
}

function handleViewAll() {
  router.push({ name: 'expenses', query: { bearer_id: props.ownerId } })
}

function handleRowClick(expense: Expense) {
  router.push({ name: 'expense-detail', params: { id: expense.id } })
}
</script>

<template>
  <div class="bg-white border border-slate-100 rounded-xl shadow-sm overflow-hidden">
    <!-- Header -->
    <div class="px-6 py-4 border-b border-slate-100 flex items-center justify-between gap-3">
      <h3 class="text-base font-semibold text-slate-900 flex items-center gap-2 min-w-0">
        <Icon icon="mdi:cash-multiple" :size="16" class="text-slate-400 shrink-0" />
        <span class="truncate">{{ t('owners.detail.expenses.title', 'Expenses') }}</span>
        <span
          v-if="!isLoading && totalCount > 0"
          class="inline-flex items-center justify-center min-w-[24px] h-5 px-1.5 rounded-full bg-slate-100 text-slate-600 text-[11px] font-semibold tabular-nums"
        >
          {{ totalCount }}
        </span>
      </h3>
      <button
        type="button"
        v-if="!denied"
        @click="handleRecordExpense"
        class="inline-flex items-center gap-1 text-sm font-medium text-primary-700 hover:underline shrink-0"
      >
        <Plus class="w-3.5 h-3.5" />
        {{ t('owners.detail.expenses.record', 'Record expense') }}
      </button>
    </div>

    <!-- Locked (403) -->
    <div v-if="denied" class="p-6 text-center">
      <Icon icon="mdi:lock-outline" :size="24" class="text-slate-300 mx-auto mb-2" />
      <p class="text-sm text-slate-500">{{ t('common.askManagerToSetUp', 'You don\'t have access to this. Ask your manager to set it up.') }}</p>
    </div>

    <!-- Loading -->
    <div v-else-if="isLoading" class="p-5 space-y-3">
      <div v-for="i in 3" :key="i" class="flex items-center gap-3 animate-pulse">
        <div class="w-9 h-9 rounded-lg bg-slate-100 shrink-0" />
        <div class="flex-1 space-y-1.5">
          <div class="h-3.5 bg-slate-100 rounded w-2/3" />
          <div class="h-3 bg-slate-100 rounded w-1/2" />
        </div>
        <div class="h-4 w-16 bg-slate-100 rounded" />
      </div>
    </div>

    <!-- Empty -->
    <div v-else-if="expenses.length === 0" class="p-8 text-center">
      <div class="w-10 h-10 rounded-lg bg-slate-100 flex items-center justify-center mx-auto mb-3">
        <ReceiptIcon class="w-5 h-5 text-slate-400" />
      </div>
      <p class="text-sm font-semibold text-slate-900">
        {{ t('owners.detail.expenses.emptyTitle', 'No expenses yet') }}
      </p>
      <p class="text-xs text-slate-500 mt-1 max-w-xs mx-auto leading-snug">
        {{ t('owners.detail.expenses.emptyHint', 'Record an expense to start tracking what gets deducted from the owner\'s next statement.') }}
      </p>
      <button
        type="button"
        @click="handleRecordExpense"
        class="mt-4 inline-flex items-center gap-1.5 rounded-lg bg-primary-700 px-4 py-2 text-xs font-semibold text-white transition hover:bg-primary-700/90"
      >
        <Plus class="w-3.5 h-3.5" />
        {{ t('owners.detail.expenses.record', 'Record expense') }}
      </button>
    </div>

    <!-- List -->
    <template v-else>
      <!-- Spend summary (paid + approved only) -->
      <div class="px-6 py-3 bg-slate-50/60 border-b border-slate-100 flex items-center justify-between text-xs">
        <span class="text-slate-500">
          {{ t('owners.detail.expenses.totalApproved', 'Paid + approved') }}
        </span>
        <span class="font-semibold text-slate-900 tabular-nums">{{ formatAmount(totalSpend, totalCurrency) }}</span>
      </div>

      <ul class="divide-y divide-slate-100">
        <li v-for="expense in expenses" :key="expense.id">
          <button
            type="button"
            class="w-full flex items-center gap-3 px-6 py-3 text-left hover:bg-slate-50 transition-colors"
            @click="handleRowClick(expense)"
          >
            <span class="inline-flex items-center justify-center w-9 h-9 rounded-lg bg-slate-100 text-slate-500 shrink-0">
              <Icon icon="mdi:receipt-text-outline" :size="16" />
            </span>
            <div class="min-w-0 flex-1">
              <p class="text-sm font-semibold text-slate-900 truncate">
                {{ expense.description || t(`expenses.categories.${expense.category}`, expense.category) }}
              </p>
              <p class="text-[11px] text-slate-500 mt-0.5 flex items-center gap-1.5 truncate">
                <span class="tabular-nums">{{ formatDate(expense.incurred_date) }}</span>
                <span class="text-slate-300" aria-hidden>·</span>
                <span class="truncate">{{ t(`expenses.categories.${expense.category}`, expense.category) }}</span>
              </p>
            </div>
            <div class="flex flex-col items-end gap-1 shrink-0">
              <span class="text-sm font-semibold text-slate-900 tabular-nums">
                {{ formatAmount(amountOf(expense), currencyOf(expense)) }}
              </span>
              <span :class="['inline-flex items-center px-2 py-0.5 rounded-full text-[10px] font-semibold', statusPillClass(expense.status)]">
                {{ statusLabel(expense.status) }}
              </span>
            </div>
            <ChevronRight class="w-4 h-4 text-slate-300 shrink-0" />
          </button>
        </li>
      </ul>

      <!-- View all -->
      <button
        v-if="totalCount > expenses.length"
        type="button"
        @click="handleViewAll"
        class="w-full px-6 py-3 border-t border-slate-100 text-xs font-medium text-slate-500 hover:text-slate-900 transition-colors flex items-center justify-center gap-1"
      >
        {{ t('owners.detail.expenses.viewAll', 'View all expenses') }}
        <ChevronRight class="w-3.5 h-3.5" />
      </button>
    </template>
  </div>
</template>
