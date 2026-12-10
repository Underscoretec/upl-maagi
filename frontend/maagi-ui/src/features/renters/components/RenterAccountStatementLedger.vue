<!--
  RenterAccountStatementLedger

  Pure display component for the computed Renter Account Statement ledger
  (§4 of docs/proposals/agency/renter-statements-and-document-culture.md):
  header (renter + lease/property), the opening "Report à nouveau" row,
  transactions (Débit/Crédit/running Solde), totals, and the multi-lease note.

  Shared by the agency detail view (RenterAccountStatementView.vue) and the
  renter-portal self-service view (RenterPortalAccountStatementView.vue) — it
  owns no fetching/routing, just renders the ledger it's given.
-->
<template>
  <div class="space-y-6">
    <!-- Multi-lease note -->
    <div
      v-if="view.multi_lease_note"
      class="flex items-start gap-2 rounded-md border border-blue-200 bg-blue-50 p-3 text-sm text-blue-800"
      role="status"
    >
      <InformationCircleIcon class="h-5 w-5 flex-shrink-0 text-blue-500" aria-hidden="true" />
      <span>{{ multiLeaseNoteLabel }}</span>
    </div>

    <!-- Renter + Lease header -->
    <div class="card p-6">
      <div class="grid grid-cols-1 gap-6 md:grid-cols-2">
        <div>
          <h3 class="mb-3 text-sm font-semibold uppercase tracking-wide text-gray-500">
            {{ t('statements.accountStatement.renter') }}
          </h3>
          <dl class="space-y-1 text-sm">
            <div class="flex justify-between gap-4">
              <dt class="text-gray-500">{{ t('statements.accountStatement.name') }}</dt>
              <dd class="font-medium text-gray-900">{{ view.renter.display_name || view.renter.name || '-' }}</dd>
            </div>
            <div v-if="view.renter.code" class="flex justify-between gap-4">
              <dt class="text-gray-500">{{ t('statements.accountStatement.code') }}</dt>
              <dd class="text-gray-900">{{ view.renter.code }}</dd>
            </div>
            <div v-if="view.renter.phone" class="flex justify-between gap-4">
              <dt class="text-gray-500">{{ t('statements.accountStatement.phone') }}</dt>
              <dd class="text-gray-900">{{ view.renter.phone }}</dd>
            </div>
            <div v-if="view.renter.email" class="flex justify-between gap-4">
              <dt class="text-gray-500">{{ t('statements.accountStatement.email') }}</dt>
              <dd class="text-gray-900">{{ view.renter.email }}</dd>
            </div>
          </dl>
        </div>
        <div>
          <h3 class="mb-3 text-sm font-semibold uppercase tracking-wide text-gray-500">
            {{ t('statements.accountStatement.lease') }}
          </h3>
          <dl class="space-y-1 text-sm">
            <div class="flex justify-between gap-4">
              <dt class="text-gray-500">{{ t('statements.accountStatement.property') }}</dt>
              <dd class="text-right font-medium text-gray-900">{{ view.lease.property_location || '-' }}</dd>
            </div>
            <div class="flex justify-between gap-4">
              <dt class="text-gray-500">{{ t('statements.accountStatement.contractCode') }}</dt>
              <dd class="text-gray-900">{{ view.lease.contract_code || '-' }}</dd>
            </div>
            <div class="flex justify-between gap-4">
              <dt class="text-gray-500">{{ t('statements.accountStatement.monthlyRent') }}</dt>
              <dd class="text-gray-900">{{ money(view.lease.monthly_rent) }}</dd>
            </div>
            <div v-if="view.lease.charges" class="flex justify-between gap-4">
              <dt class="text-gray-500">{{ t('statements.accountStatement.charges') }}</dt>
              <dd class="text-gray-900">{{ money(view.lease.charges) }}</dd>
            </div>
            <div class="flex justify-between gap-4">
              <dt class="text-gray-500">{{ t('statements.accountStatement.startDate') }}</dt>
              <dd class="text-gray-900">{{ formatCalendarDate(view.lease.start_date) }}</dd>
            </div>
          </dl>
        </div>
      </div>
      <!--
        Localized, ISO-driven header (item #5 of the account-statement
        polish) — built entirely from period_start_iso/period_end_iso/
        as_of_iso via i18n + formatCalendarDate, per the active locale.
        The backend's French `period`/`statement_date` prose fields are
        PDF-only; never mix them into this web header.
      -->
      <p class="mt-4 text-xs text-gray-500">
        {{ periodRangeLabel }} ·
        {{ t('statements.accountStatement.statementDate') }}: {{ formatCalendarDate(view.as_of_iso) }}
      </p>
    </div>

    <!-- Ledger table -->
    <div class="card overflow-hidden">
      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200" :aria-label="t('statements.accountStatement.ariaLabel')">
          <thead class="bg-gray-50">
            <tr>
              <th scope="col" class="px-4 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
                {{ t('statements.accountStatement.table.date') }}
              </th>
              <th scope="col" class="px-4 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
                {{ t('statements.accountStatement.table.reference') }}
              </th>
              <th scope="col" class="px-4 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
                {{ t('statements.accountStatement.table.label') }}
              </th>
              <th scope="col" class="px-4 py-3 text-right text-xs font-medium uppercase tracking-wider text-gray-500">
                {{ t('statements.accountStatement.table.debit') }}
              </th>
              <th scope="col" class="px-4 py-3 text-right text-xs font-medium uppercase tracking-wider text-gray-500">
                {{ t('statements.accountStatement.table.credit') }}
              </th>
              <th scope="col" class="px-4 py-3 text-right text-xs font-medium uppercase tracking-wider text-gray-500">
                {{ t('statements.accountStatement.table.balance') }}
              </th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-200 bg-white">
            <!-- Opening balance ("Report à nouveau") -->
            <tr class="bg-gray-50 font-medium">
              <td class="px-4 py-3 text-sm text-gray-500" colspan="3">
                {{ t('statements.accountStatement.openingBalance') }}
              </td>
              <td class="px-4 py-3 text-right text-sm text-gray-500">—</td>
              <td class="px-4 py-3 text-right text-sm text-gray-500">—</td>
              <td class="px-4 py-3 text-right text-sm text-gray-900">{{ money(view.opening_balance) }}</td>
            </tr>

            <!-- Empty state -->
            <tr v-if="view.transactions.length === 0">
              <td colspan="6" class="px-4 py-10 text-center text-sm text-gray-500">
                {{ t('statements.accountStatement.noTransactions') }}
              </td>
            </tr>

            <!-- Transactions -->
            <tr
              v-for="(txn, idx) in view.transactions"
              :key="`${txn.reference}-${idx}`"
              class="hover:bg-gray-50"
              :class="txn.doc_type === 'credit_applied' ? 'bg-slate-50/60' : ''"
            >
              <td class="whitespace-nowrap px-4 py-3 text-sm text-gray-600">{{ formatCalendarDate(txn.date) }}</td>
              <td class="whitespace-nowrap px-4 py-3 text-sm text-gray-600">{{ txn.reference || '-' }}</td>
              <td class="px-4 py-3 text-sm" :class="txn.doc_type === 'credit_applied' ? 'italic text-gray-500' : 'text-gray-900'">
                <span
                  class="mr-2 inline-flex rounded-full px-2 py-0.5 text-xs font-medium"
                  :class="docTypeBadgeClass(txn.doc_type)"
                >
                  {{ t(`statements.accountStatement.docType.${txn.doc_type}`) }}
                </span>
                {{ txn.label }}
              </td>
              <td class="whitespace-nowrap px-4 py-3 text-right text-sm text-gray-900">
                {{ txn.debit ? money(txn.debit) : '' }}
              </td>
              <td class="whitespace-nowrap px-4 py-3 text-right text-sm text-gray-900">
                {{ txn.credit ? money(txn.credit) : '' }}
              </td>
              <td class="whitespace-nowrap px-4 py-3 text-right text-sm font-medium text-gray-900">
                {{ money(txn.balance) }}
              </td>
            </tr>
          </tbody>
          <tfoot class="bg-gray-50">
            <tr class="font-semibold">
              <td class="px-4 py-3 text-sm text-gray-700" colspan="3">
                {{ t('statements.accountStatement.totals') }}
              </td>
              <td class="whitespace-nowrap px-4 py-3 text-right text-sm text-gray-900">{{ money(view.total_charged) }}</td>
              <td class="whitespace-nowrap px-4 py-3 text-right text-sm text-gray-900">{{ money(view.total_paid) }}</td>
              <td class="whitespace-nowrap px-4 py-3 text-right text-sm text-gray-900">{{ money(view.closing_balance) }}</td>
            </tr>
          </tfoot>
        </table>
      </div>
    </div>

    <!-- Balance-due summary -->
    <div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
      <div class="card p-4">
        <dt class="text-xs font-medium uppercase tracking-wide text-gray-500">
          {{ t('statements.accountStatement.totalCharged') }}
        </dt>
        <dd class="mt-1 text-xl font-semibold text-gray-900">{{ money(view.total_charged) }}</dd>
      </div>
      <div class="card p-4">
        <dt class="text-xs font-medium uppercase tracking-wide text-gray-500">
          {{ t('statements.accountStatement.totalPaid') }}
        </dt>
        <dd class="mt-1 text-xl font-semibold text-green-600">{{ money(view.total_paid) }}</dd>
      </div>
      <div class="card p-4">
        <dt class="text-xs font-medium uppercase tracking-wide text-gray-500">
          {{ balanceLabel }}
        </dt>
        <dd class="mt-1 text-xl font-semibold" :class="balanceClass">{{ money(Math.abs(view.closing_balance)) }}</dd>
      </div>
    </div>

    <!-- Standing credit available — informational only, NOT part of the
         balance-due figures above (never netted into closing_balance). -->
    <div
      v-if="view.credit_available > 0"
      class="flex items-center justify-between gap-4 rounded-md border border-blue-200 bg-blue-50 p-3 text-sm"
      data-testid="credit-available-row"
    >
      <span class="text-blue-800">{{ t('statements.accountStatement.creditAvailable') }}</span>
      <span class="font-semibold text-blue-800">{{ money(view.credit_available) }}</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { InformationCircleIcon } from '@heroicons/vue/24/outline'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import type { RenterAccountStatementView } from '@/types/statements'

const props = defineProps<{
  view: RenterAccountStatementView
}>()

const { t } = useI18n()

function money(amountMinor: number): string {
  return formatMoney(fromMinorUnits(amountMinor, props.view.currency), props.view.currency)
}

/** See the header `<!-- -->` comment above — built from the ISO fields, not the backend's French prose. */
const periodRangeLabel = computed(() =>
  t('statements.accountStatement.periodRangeSinceLeaseStart', {
    start: formatCalendarDate(props.view.period_start_iso),
    end: formatCalendarDate(props.view.period_end_iso),
  })
)

const multiLeaseNoteLabel = computed(() => {
  const code = props.view.multi_lease_note
  if (!code) return ''
  // Only "multiple_active_leases" is emitted today; fall back to the raw
  // machine code for forward compatibility (backend-error-codes convention —
  // the backend never sends localized prose here).
  if (code === 'multiple_active_leases') {
    return t('statements.accountStatement.multiLeaseNote.multiple_active_leases')
  }
  return code
})

const balanceLabel = computed(() => {
  if (props.view.closing_balance > 0) return t('statements.accountStatement.balanceDue')
  if (props.view.closing_balance < 0) return t('statements.accountStatement.creditBalance')
  return t('statements.accountStatement.settled')
})

const balanceClass = computed(() => {
  if (props.view.closing_balance > 0) return 'text-red-600'
  if (props.view.closing_balance < 0) return 'text-green-600'
  return 'text-gray-900'
})

function docTypeBadgeClass(docType: string): string {
  switch (docType) {
    case 'notice':
      return 'bg-orange-100 text-orange-700'
    case 'receipt':
      return 'bg-green-100 text-green-700'
    case 'credit':
      return 'bg-blue-100 text-blue-700'
    case 'adjustment':
      return 'bg-gray-100 text-gray-700'
    // A settlement allocation funded by standing credit, not a real cash
    // payment — deliberately muted/italic and visually distinct from the
    // green 'receipt' badge above, so real payments stand out at a glance.
    case 'credit_applied':
      return 'bg-slate-100 text-slate-500 italic'
    default:
      return 'bg-gray-100 text-gray-700'
  }
}
</script>
