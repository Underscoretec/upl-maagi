<template>
  <!-- Bulk actions toolbar -->
  <div
    v-if="selectedPendingIds.length > 0"
    class="flex items-center gap-3 mb-4 rounded-lg bg-amber-50 border border-amber-200 px-4 py-3"
  >
    <span class="text-sm text-amber-800 font-medium">
      {{ t('lease.payment.action.mark_cleared_bulk', { n: selectedPendingIds.length }) }}
    </span>
    <button
      class="ml-auto inline-flex items-center gap-1.5 rounded-md bg-amber-600 px-3 py-1.5 text-xs font-semibold text-white hover:bg-amber-700 disabled:opacity-50"
      :disabled="bulkClearing"
      @click="openBulkClear"
    >
      <span
        v-if="bulkClearing"
        class="h-3.5 w-3.5 animate-spin rounded-full border-2 border-white border-t-transparent"
        aria-hidden="true"
      />
      {{ t('lease.payment.action.mark_cleared_bulk', { n: selectedPendingIds.length }) }}
    </button>
  </div>

  <!-- Desktop Table -->
  <div class="overflow-x-auto">
    <table class="min-w-full divide-y divide-gray-200" aria-label="Payments">
      <thead class="bg-gray-50">
        <tr>
          <th class="px-3 py-3 text-left w-8">
            <span class="sr-only">{{ t('common.select', 'Select') }}</span>
          </th>
          <th class="px-2 py-3 text-left w-8">
            <span class="sr-only">{{ t('leases.payment.expand', 'Expand') }}</span>
          </th>
          <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ t('leases.payment.period', 'Period') }}</th>
          <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ t('leases.dueDate') }}</th>
          <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ t('common.status') }}</th>
          <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase">{{ t('leases.detail.amountDue') }}</th>
          <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase">{{ t('leases.detail.amountPaid') }}</th>
          <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ t('leases.detail.method') }}</th>
          <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ t('leases.detail.paidOn') }}</th>
          <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase">
            <span class="sr-only">{{ t('common.actionsTitle') }}</span>
          </th>
        </tr>
      </thead>
      <tbody class="divide-y divide-gray-200 bg-white">
        <template v-for="payment in payments" :key="payment.id">
        <tr class="hover:bg-gray-50">
          <!-- Row selection checkbox (only for pending clearance rows) -->
          <td class="px-3 py-3">
            <input
              v-if="payment.clearance_status === 'pending'"
              type="checkbox"
              class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
              :checked="selectedPendingIds.includes(payment.id)"
              :aria-label="t('lease.payment.action.mark_cleared')"
              @change="toggleRowSelection(payment.id)"
            />
          </td>

          <!-- Expand toggle -->
          <td class="px-2 py-3">
            <button
              v-if="canExpand(payment)"
              type="button"
              class="text-gray-400 hover:text-gray-700 focus:outline-none focus:ring-2 focus:ring-primary-500 rounded"
              :aria-expanded="expandedId === payment.id"
              :aria-controls="`row-drawer-${payment.id}`"
              :aria-label="expandedId === payment.id
                ? t('leases.payment.collapse', 'Collapse')
                : t('leases.payment.expand', 'Expand')"
              :data-testid="`lpt-expand-${payment.id}`"
              @click="toggleExpand(payment.id)"
            >
              <ChevronDownIcon
                v-if="expandedId === payment.id"
                class="h-4 w-4"
                aria-hidden="true"
              />
              <ChevronRightIcon v-else class="h-4 w-4" aria-hidden="true" />
            </button>
          </td>

          <!-- Period -->
          <td class="px-4 py-3 text-sm text-gray-700 whitespace-nowrap">
            <span v-if="payment.payment_kind === 'first_payment'" class="font-medium text-indigo-700">
              {{ t('leases.payment.firstPayment', 'First payment') }}
            </span>
            <span v-else-if="payment.period?.label" class="font-medium">{{ payment.period.label }}</span>
            <span v-else class="text-gray-400">—</span>
          </td>

          <!-- Due date -->
          <td class="px-4 py-3 text-sm text-gray-900 whitespace-nowrap">
            {{ formatDate(payment.due_date) }}
          </td>

          <!-- Status badge — Phase 5.2: paid (prepaid), Overdue Nd, partial, upcoming -->
          <td class="px-4 py-3 whitespace-nowrap">
            <div class="flex items-center gap-1.5">
              <span
                class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                :class="statusBadgeClass(payment)"
                :data-testid="`lpt-status-${payment.id}`"
              >
                {{ statusBadgeLabel(payment) }}
              </span>

              <!-- Aged-pending warning glyph -->
              <button
                v-if="isAgedPending(payment)"
                type="button"
                class="relative inline-flex rounded focus:outline-none focus:ring-2 focus:ring-amber-500"
                :aria-label="agedPendingTooltip(payment)"
                :title="agedPendingTooltip(payment)"
                tabindex="0"
              >
                <ExclamationTriangleIcon
                  class="h-4 w-4"
                  :class="elapsedBusinessDays(payment.created_at) > 10 ? 'text-red-500' : 'text-amber-500'"
                  aria-hidden="true"
                />
                <span class="sr-only">{{ agedPendingTooltip(payment) }}</span>
              </button>
            </div>
          </td>

          <!-- Amount due (no more sub-line for unapplied — moved to drawer) -->
          <td class="px-4 py-3 text-sm text-gray-900 text-right whitespace-nowrap">
            {{ formatCurrency(payment.amount_due?.amount || 0) }}
          </td>

          <!-- Amount paid -->
          <td
            class="px-4 py-3 text-sm text-right whitespace-nowrap"
            :class="payment.amount_paid?.amount ? 'text-green-600 font-medium' : 'text-gray-400'"
          >
            {{ payment.amount_paid?.amount ? formatCurrency(payment.amount_paid.amount) : '-' }}
          </td>

          <!-- Method -->
          <td class="px-4 py-3 text-sm text-gray-500 whitespace-nowrap">
            {{ formatPaymentMethodDisplay(payment.payment_method) }}
          </td>

          <!-- Paid on -->
          <td class="px-4 py-3 text-sm text-gray-500 whitespace-nowrap">
            {{ payment.paid_date ? formatDate(payment.paid_date) : '-' }}
          </td>

          <!-- Per-row kebab actions -->
          <td class="px-4 py-3 text-right whitespace-nowrap">
            <div class="relative inline-block text-left">
              <button
                type="button"
                class="inline-flex items-center rounded p-1 text-gray-400 hover:text-gray-600 focus:outline-none focus:ring-2 focus:ring-primary-500"
                :aria-label="t('common.actionsTitle')"
                @click="toggleKebab(payment.id)"
              >
                <EllipsisVerticalIcon class="h-5 w-5" aria-hidden="true" />
              </button>

              <div
                v-if="openKebabId === payment.id"
                class="absolute right-0 z-20 mt-1 w-52 rounded-md bg-white shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none"
                role="menu"
                @click.stop
              >
                <div class="py-1" role="none">
                  <!-- Mark cleared (pending only) -->
                  <button
                    v-if="payment.clearance_status === 'pending'"
                    type="button"
                    role="menuitem"
                    class="w-full text-left px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
                    @click="openClearDialog(payment)"
                  >
                    {{ t('lease.payment.action.mark_cleared') }}
                  </button>

                  <!-- Reverse payment (when not already reversed) -->
                  <button
                    v-if="payment.clearance_status !== 'reversed'"
                    type="button"
                    role="menuitem"
                    class="w-full text-left px-4 py-2 text-sm text-red-600 hover:bg-red-50"
                    @click="openReverseDialog(payment)"
                  >
                    {{ t('lease.payment.action.reverse') }}
                  </button>

                  <!-- Record payment fallback (legacy) -->
                  <button
                    v-if="canRecordPayment(payment.status)"
                    type="button"
                    role="menuitem"
                    class="w-full text-left px-4 py-2 text-sm text-indigo-700 hover:bg-indigo-50"
                    @click="emit('record-payment', payment); openKebabId = null"
                  >
                    {{ t('leases.detail.recordPayment') }}
                  </button>
                </div>
              </div>
            </div>
          </td>
        </tr>

        <!-- Expanded drawer row: applications timeline for recurring rows,
             composition breakdown for first_payment rows. -->
        <tr
          v-if="expandedId === payment.id && canExpand(payment)"
          :id="`row-drawer-${payment.id}`"
          class="bg-gray-50"
          :data-testid="`lpt-drawer-${payment.id}`"
        >
          <td :colspan="10" class="px-8 py-4">
            <!-- First-payment composition breakdown -->
            <div v-if="payment.payment_kind === 'first_payment' && payment.line_items?.length" class="space-y-2">
              <h4 class="text-xs font-semibold uppercase tracking-wide text-gray-500">
                {{ t('leases.payment.composition', 'Composition') }}
              </h4>
              <ul class="divide-y divide-gray-200 rounded border border-gray-200 bg-white">
                <li
                  v-for="(item, idx) in payment.line_items"
                  :key="`${payment.id}-line-${idx}`"
                  class="flex items-center justify-between px-3 py-2 text-sm"
                >
                  <span class="text-gray-700">{{ item.label || item.code }}</span>
                  <span class="font-medium text-gray-900">{{ formatCurrency(item.amount) }}</span>
                </li>
              </ul>
            </div>

            <!-- Recurring/first-payment applications timeline -->
            <div v-if="payment.applications?.length" class="mt-3 space-y-2">
              <h4 class="text-xs font-semibold uppercase tracking-wide text-gray-500">
                {{ t('leases.payment.applications', 'Receipts applied') }}
              </h4>
              <ul class="divide-y divide-gray-200 rounded border border-gray-200 bg-white">
                <li
                  v-for="app in payment.applications"
                  :key="app.receipt_id"
                  class="grid grid-cols-12 items-center gap-2 px-3 py-2 text-sm"
                >
                  <span class="col-span-2 text-gray-500 whitespace-nowrap">
                    {{ formatDate(app.received_at) }}
                  </span>
                  <span class="col-span-3 font-medium text-gray-900 text-right">
                    {{ formatCurrency(app.amount.amount) }}
                  </span>
                  <span class="col-span-2 text-gray-600">
                    {{ formatPaymentMethodDisplay(app.method) }}
                  </span>
                  <span class="col-span-3 text-xs text-gray-500 truncate">
                    <span v-if="app.cheque_number">
                      #{{ app.cheque_number }}{{ app.cheque_bank ? ' · ' + app.cheque_bank : '' }}
                    </span>
                    <span v-else-if="app.transaction_ref">{{ app.transaction_ref }}</span>
                  </span>
                  <span class="col-span-2 text-xs text-gray-400 truncate">
                    {{ app.notes || '' }}
                  </span>
                </li>
              </ul>
            </div>

            <!-- Empty drawer hint -->
            <p
              v-if="!payment.applications?.length && !(payment.payment_kind === 'first_payment' && payment.line_items?.length)"
              class="text-xs text-gray-500"
            >
              {{ t('leases.payment.noApplications', 'No receipts applied yet.') }}
            </p>
          </td>
        </tr>
        </template>
      </tbody>
    </table>
  </div>

  <!-- Mark Cleared dialog -->
  <Teleport to="body">
    <div
      v-if="clearDialogOpen"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/50"
      role="dialog"
      aria-modal="true"
      aria-labelledby="clear-dialog-title"
      @click.self="closeClearDialog"
    >
      <div class="mx-4 w-full max-w-sm rounded-lg bg-white p-6 shadow-xl">
        <h3 id="clear-dialog-title" class="mb-4 text-base font-semibold text-gray-900">
          {{ t('lease.payment.action.mark_cleared') }}
        </h3>
        <div class="space-y-4">
          <div>
            <label for="clear-reference" class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('lease.payment.dialog.clear.reference_label') }}
            </label>
            <input
              id="clear-reference"
              v-model="clearForm.reference"
              type="text"
              class="block w-full rounded-md border-gray-300 shadow-sm text-sm focus:border-primary-500 focus:ring-primary-500"
            />
          </div>
          <div>
            <label for="clear-notes" class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('lease.payment.dialog.clear.notes_label') }}
            </label>
            <textarea
              id="clear-notes"
              v-model="clearForm.notes"
              rows="2"
              class="block w-full rounded-md border-gray-300 shadow-sm text-sm focus:border-primary-500 focus:ring-primary-500"
            />
          </div>
        </div>
        <div class="mt-5 flex justify-end gap-2">
          <button
            type="button"
            class="rounded-md border border-gray-300 px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50"
            @click="closeClearDialog"
          >
            {{ t('common.cancel') }}
          </button>
          <button
            type="button"
            class="inline-flex items-center gap-1.5 rounded-md bg-amber-600 px-3 py-1.5 text-sm font-semibold text-white hover:bg-amber-700 disabled:opacity-60"
            :disabled="clearing"
            @click="submitClear"
          >
            <span
              v-if="clearing"
              class="h-3.5 w-3.5 animate-spin rounded-full border-2 border-white border-t-transparent"
              aria-hidden="true"
            />
            {{ t('lease.payment.action.mark_cleared') }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>

  <!-- Reverse payment dialog -->
  <Teleport to="body">
    <div
      v-if="reverseDialogOpen"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/50"
      role="dialog"
      aria-modal="true"
      aria-labelledby="reverse-dialog-title"
      @click.self="closeReverseDialog"
    >
      <div class="mx-4 w-full max-w-sm rounded-lg bg-white p-6 shadow-xl">
        <h3 id="reverse-dialog-title" class="mb-4 text-base font-semibold text-gray-900">
          {{ t('lease.payment.action.reverse') }}
        </h3>
        <div class="space-y-4">
          <div>
            <label for="reverse-reason" class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('lease.payment.dialog.reverse.reason_label') }}
              <span class="text-red-500">*</span>
            </label>
            <input
              id="reverse-reason"
              v-model="reverseForm.reason"
              type="text"
              required
              class="block w-full rounded-md border-gray-300 shadow-sm text-sm focus:border-primary-500 focus:ring-primary-500"
            />
          </div>
          <div>
            <label for="reverse-notes" class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('lease.payment.dialog.clear.notes_label') }}
            </label>
            <textarea
              id="reverse-notes"
              v-model="reverseForm.notes"
              rows="2"
              class="block w-full rounded-md border-gray-300 shadow-sm text-sm focus:border-primary-500 focus:ring-primary-500"
            />
          </div>
        </div>
        <div class="mt-5 flex justify-end gap-2">
          <button
            type="button"
            class="rounded-md border border-gray-300 px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50"
            @click="closeReverseDialog"
          >
            {{ t('common.cancel') }}
          </button>
          <button
            type="button"
            class="inline-flex items-center gap-1.5 rounded-md bg-red-600 px-3 py-1.5 text-sm font-semibold text-white hover:bg-red-700 disabled:opacity-60"
            :disabled="reversing || !reverseForm.reason.trim()"
            @click="submitReverse"
          >
            <span
              v-if="reversing"
              class="h-3.5 w-3.5 animate-spin rounded-full border-2 border-white border-t-transparent"
              aria-hidden="true"
            />
            {{ t('lease.payment.action.reverse') }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>

  <!-- Bulk clear reference dialog -->
  <Teleport to="body">
    <div
      v-if="bulkClearDialogOpen"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/50"
      role="dialog"
      aria-modal="true"
      aria-labelledby="bulk-clear-dialog-title"
      @click.self="closeBulkClearDialog"
    >
      <div class="mx-4 w-full max-w-sm rounded-lg bg-white p-6 shadow-xl">
        <h3 id="bulk-clear-dialog-title" class="mb-4 text-base font-semibold text-gray-900">
          {{ t('lease.payment.action.mark_cleared_bulk', { n: selectedPendingIds.length }) }}
        </h3>
        <div>
          <label for="bulk-reference" class="block text-sm font-medium text-gray-700 mb-1">
            {{ t('lease.payment.dialog.clear.reference_label') }}
          </label>
          <input
            id="bulk-reference"
            v-model="bulkClearReference"
            type="text"
            class="block w-full rounded-md border-gray-300 shadow-sm text-sm focus:border-primary-500 focus:ring-primary-500"
          />
        </div>
        <div class="mt-5 flex justify-end gap-2">
          <button
            type="button"
            class="rounded-md border border-gray-300 px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50"
            @click="closeBulkClearDialog"
          >
            {{ t('common.cancel') }}
          </button>
          <button
            type="button"
            class="inline-flex items-center gap-1.5 rounded-md bg-amber-600 px-3 py-1.5 text-sm font-semibold text-white hover:bg-amber-700 disabled:opacity-60"
            :disabled="bulkClearing"
            @click="submitBulkClear"
          >
            <span
              v-if="bulkClearing"
              class="h-3.5 w-3.5 animate-spin rounded-full border-2 border-white border-t-transparent"
              aria-hidden="true"
            />
            {{ t('lease.payment.action.mark_cleared_bulk', { n: selectedPendingIds.length }) }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ExclamationTriangleIcon,
  EllipsisVerticalIcon,
  ChevronDownIcon,
  ChevronRightIcon,
} from '@heroicons/vue/24/outline'
import type { RentPayment } from '@/types/payments'
import { paymentApi } from '@/features/renters/services/paymentApi'
import { elapsedBusinessDays } from '@/composables/useBusinessDays'
import { formatMoney } from '@/utils/currency'
import { useToast } from '@/composables/useToast'
import { getDefaultCurrency } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'

const AGED_PENDING_THRESHOLD_BUSINESS_DAYS = 5

defineProps<{
  payments: RentPayment[]
}>()

const emit = defineEmits<{
  (e: 'record-payment', payment: RentPayment): void
  (e: 'refresh'): void
}>()

const { t } = useI18n()
const toast = useToast()

// ---------------------------------------------------------------------------
// Selection
// ---------------------------------------------------------------------------
const selectedPendingIds = ref<string[]>([])

function toggleRowSelection(id: string) {
  const idx = selectedPendingIds.value.indexOf(id)
  if (idx === -1) {
    selectedPendingIds.value.push(id)
  } else {
    selectedPendingIds.value.splice(idx, 1)
  }
}

// ---------------------------------------------------------------------------
// Kebab menu
// ---------------------------------------------------------------------------
const openKebabId = ref<string | null>(null)

function toggleKebab(id: string) {
  openKebabId.value = openKebabId.value === id ? null : id
}

// ---------------------------------------------------------------------------
// Expandable row drawer — Phase 5.2.2 / 5.2.3
// ---------------------------------------------------------------------------
const expandedId = ref<string | null>(null)

function toggleExpand(id: string) {
  expandedId.value = expandedId.value === id ? null : id
}

function canExpand(payment: RentPayment): boolean {
  // First-payment rows expand to show composition even before any receipt
  // is applied. Recurring rows only expand once at least one application
  // has been recorded.
  if (payment.payment_kind === 'first_payment') {
    return !!(payment.line_items?.length || payment.applications?.length)
  }
  return !!payment.applications?.length
}

// ---------------------------------------------------------------------------
// Status helpers
// ---------------------------------------------------------------------------

function statusBadgeClass(payment: RentPayment): string {
  // Clearance states take precedence (they're operational, not financial).
  const cs = payment.clearance_status
  if (cs === 'pending') return 'bg-amber-100 text-amber-800'
  if (cs === 'reversed') return 'bg-red-100 text-red-800'

  // Overdue: any unpaid row past late_after.
  if (overdueDays(payment) > 0) return 'bg-red-100 text-red-800'
  // Paid + ahead of due (prepaid).
  if ((payment.status as string) === 'completed' || (payment.status as string) === 'paid') {
    if (isPrepaid(payment)) return 'bg-emerald-100 text-emerald-800 ring-1 ring-emerald-300'
  }
  return paymentStatusClass(payment.status)
}

function statusBadgeLabel(payment: RentPayment): string {
  const cs = payment.clearance_status
  if (cs === 'pending') return t('lease.payment.badge.pending_clearance')
  if (cs === 'reversed') return t('lease.payment.badge.reversed')

  const od = overdueDays(payment)
  if (od > 0) return t('leases.payment.badge.overdueDays', { n: od }, 'Overdue {n}d')

  if ((payment.status as string) === 'completed' || (payment.status as string) === 'paid') {
    if (isPrepaid(payment)) {
      return t('leases.payment.badge.paidPrepaid', 'paid (prepaid)')
    }
    if (cs === 'cleared') return t('lease.payment.badge.cleared')
  }
  if (payment.status === 'pending' && !payment.amount_paid?.amount) {
    return t('leases.payment.badge.upcoming', 'upcoming')
  }
  return paymentStatusLabel(payment.status)
}

function overdueDays(payment: RentPayment): number {
  // late_after is the cutoff date the backend computes from due_day + grace_days.
  // A row is overdue when today > late_after AND it's not yet fully paid.
  if (!payment.late_after) return 0
  const paid = (payment.amount_paid?.amount ?? 0)
  const due = (payment.amount_due?.amount ?? 0)
  if (paid >= due && due > 0) return 0
  const cutoff = new Date(payment.late_after)
  const now = new Date()
  const ms = now.getTime() - cutoff.getTime()
  if (ms <= 0) return 0
  return Math.floor(ms / (1000 * 60 * 60 * 24))
}

function isPrepaid(payment: RentPayment): boolean {
  // "Prepaid" = first application landed before the due_date — operator
  // paid ahead. Cheaper to derive from applications[0].received_at than
  // paid_date (which can be the latest application's date for split rows).
  const first = payment.applications?.[0]
  if (!first) return false
  return new Date(first.received_at) < new Date(payment.due_date)
}

function paymentStatusClass(status: string): string {
  const classes: Record<string, string> = {
    completed: 'bg-green-100 text-green-800',
    paid: 'bg-green-100 text-green-800',
    overpaid: 'bg-emerald-100 text-emerald-800 ring-1 ring-emerald-300',
    pending: 'bg-yellow-100 text-yellow-800',
    overdue: 'bg-red-100 text-red-800',
    partial: 'bg-orange-100 text-orange-800',
    failed: 'bg-red-100 text-red-800',
    processing: 'bg-blue-100 text-blue-800',
    cancelled: 'bg-gray-100 text-gray-800',
  }
  return classes[status] || 'bg-gray-100 text-gray-800'
}

function paymentStatusLabel(status: string): string {
  const key = `payments.${status}`
  const translated = t(key)
  return translated === key ? status : translated
}

function canRecordPayment(status: string): boolean {
  return ['pending', 'partial', 'overdue'].includes(status)
}

// ---------------------------------------------------------------------------
// Aged-pending helpers
// ---------------------------------------------------------------------------

function isAgedPending(payment: RentPayment): boolean {
  return (
    payment.clearance_status === 'pending' &&
    elapsedBusinessDays(payment.created_at) > AGED_PENDING_THRESHOLD_BUSINESS_DAYS
  )
}

function agedPendingTooltip(payment: RentPayment): string {
  const days = elapsedBusinessDays(payment.created_at)
  return t('lease.payment.aged_pending_tooltip', { n: days })
}

// ---------------------------------------------------------------------------
// Formatting helpers
// ---------------------------------------------------------------------------

function formatDate(dateStr: string): string {
  return formatCalendarDate(dateStr, { format: { day: '2-digit', month: '2-digit', year: 'numeric' } })
}

function formatCurrency(amount: number): string {
  return formatMoney(amount, getDefaultCurrency())
}

function formatPaymentMethodDisplay(method?: string): string {
  if (!method) return '-'
  const map: Record<string, string> = {
    cash: t('payments.cash', 'Cash'),
    check: t('payments.check', 'Chèque'),
    bank_transfer: t('payments.bankTransfer', 'Virement'),
    bank_deposit: t('leases.detail.paymentMethods.bank_deposit', 'Versement bancaire'),
    credit_card: t('payments.creditCard', 'Carte de crédit'),
    orange_money: 'Orange Money',
    wave: 'Wave',
    mtn_momo: 'MTN MoMo',
    moov_money: 'Moov Money',
    pispi: 'PI-SPI',
  }
  return map[method] || method
}

// ---------------------------------------------------------------------------
// Clear dialog
// ---------------------------------------------------------------------------

const clearDialogOpen = ref(false)
const clearTargetPayment = ref<RentPayment | null>(null)
const clearForm = ref({ reference: '', notes: '' })
const clearing = ref(false)

function openClearDialog(payment: RentPayment) {
  clearTargetPayment.value = payment
  clearForm.value = { reference: '', notes: '' }
  clearDialogOpen.value = true
  openKebabId.value = null
}

function closeClearDialog() {
  clearDialogOpen.value = false
  clearTargetPayment.value = null
}

async function submitClear() {
  if (!clearTargetPayment.value) return
  clearing.value = true
  try {
    await paymentApi.clearPayment(
      clearTargetPayment.value.id,
      clearForm.value.reference,
      clearForm.value.notes || undefined,
    )
    toast.success(t('lease.payment.action.mark_cleared'))
    closeClearDialog()
    emit('refresh')
  } catch {
    toast.error(t('common.error', 'Error'))
  } finally {
    clearing.value = false
  }
}

// ---------------------------------------------------------------------------
// Reverse dialog
// ---------------------------------------------------------------------------

const reverseDialogOpen = ref(false)
const reverseTargetPayment = ref<RentPayment | null>(null)
const reverseForm = ref({ reason: '', notes: '' })
const reversing = ref(false)

function openReverseDialog(payment: RentPayment) {
  reverseTargetPayment.value = payment
  reverseForm.value = { reason: '', notes: '' }
  reverseDialogOpen.value = true
  openKebabId.value = null
}

function closeReverseDialog() {
  reverseDialogOpen.value = false
  reverseTargetPayment.value = null
}

async function submitReverse() {
  if (!reverseTargetPayment.value || !reverseForm.value.reason.trim()) return
  reversing.value = true
  try {
    await paymentApi.reversePayment(
      reverseTargetPayment.value.id,
      reverseForm.value.reason.trim(),
      reverseForm.value.notes || undefined,
    )
    toast.success(t('lease.payment.action.reverse'))
    closeReverseDialog()
    emit('refresh')
  } catch {
    toast.error(t('common.error', 'Error'))
  } finally {
    reversing.value = false
  }
}

// ---------------------------------------------------------------------------
// Bulk clear dialog
// ---------------------------------------------------------------------------

const bulkClearDialogOpen = ref(false)
const bulkClearReference = ref('')
const bulkClearing = ref(false)

function openBulkClear() {
  bulkClearReference.value = ''
  bulkClearDialogOpen.value = true
}

function closeBulkClearDialog() {
  bulkClearDialogOpen.value = false
}

async function submitBulkClear() {
  if (selectedPendingIds.value.length === 0) return
  bulkClearing.value = true
  const ids = [...selectedPendingIds.value]
  const reference = bulkClearReference.value

  try {
    const results = await Promise.allSettled(
      ids.map((id) => paymentApi.clearPayment(id, reference))
    )
    const succeeded = results.filter((r) => r.status === 'fulfilled').length
    const failed = results.filter((r) => r.status === 'rejected').length

    if (failed === 0) {
      toast.success(t('lease.payment.action.mark_cleared_bulk', { n: succeeded }))
    } else {
      toast.warning(`${succeeded} OK, ${failed} ${t('common.error', 'error(s)')}`)
    }

    // Clear selection and refresh
    selectedPendingIds.value = []
    closeBulkClearDialog()
    emit('refresh')
  } catch {
    toast.error(t('common.error', 'Error'))
  } finally {
    bulkClearing.value = false
  }
}
</script>
