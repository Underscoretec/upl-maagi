<template>
  <div class="p-6">
    <!-- Back Navigation — tab-aware breadcrumb (P4).
         Passes the originating tab so the list restores the correct tab on back. -->
    <div class="mb-4">
      <button
        class="flex items-center text-sm text-gray-500 hover:text-gray-700"
        @click="navigateBackToList()"
      >
        <svg class="h-4 w-4 mr-1" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7" />
        </svg>
        {{ $t('accounts.actions.backToList') }}
      </button>
    </div>

    <!-- Loading -->
    <div v-if="store.isLoading" class="flex justify-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-indigo-600"></div>
    </div>

    <!-- Account Header -->
    <template v-else-if="account">
      <div class="bg-white rounded-lg border border-gray-200 p-6 mb-6">
        <div class="flex items-start justify-between">
          <div>
            <h1 class="text-2xl font-bold text-gray-900">
              {{ accountName }}
            </h1>
            <p class="mt-1 text-sm text-gray-500">{{ accountEmail }}</p>
            <div class="mt-2 flex items-center gap-3">
              <span :class="statusBadgeClass(account.status)">
                {{ $t(`accounts.status.${account.status}`) }}
              </span>
              <span class="text-xs text-gray-400">
                {{ $t('accounts.detail.openedOn') }} {{ formatDate(account.openedAt) }}
              </span>
            </div>
          </div>
          <div class="text-right">
            <p class="text-sm text-gray-500">{{ $t('accounts.detail.currentBalance') }}</p>
            <p :class="['text-3xl font-bold', balanceTextClass]">
              {{ formatMoney(account.balance) }}
            </p>
          </div>
        </div>
      </div>

      <!-- Account Info Cards -->
      <div class="grid grid-cols-1 md:grid-cols-3 gap-4 mb-6">
        <!-- Renter-specific cards -->
        <template v-if="accountType === 'renter'">
          <div class="bg-white rounded-lg border border-gray-200 p-4">
            <p class="text-sm text-gray-500">{{ $t('accounts.detail.securityDeposit') }}</p>
            <p class="text-lg font-semibold text-gray-900">
              {{ formatMoney((account as RenterAccount).securityDepositHeld) }}
            </p>
          </div>
          <div class="bg-white rounded-lg border border-gray-200 p-4">
            <p class="text-sm text-gray-500">{{ $t('accounts.detail.leaseId') }}</p>
            <p class="text-sm font-mono text-gray-900 truncate">
              {{ (account as RenterAccount).leaseId }}
            </p>
          </div>
          <div class="bg-white rounded-lg border border-gray-200 p-4">
            <p class="text-sm text-gray-500">{{ $t('accounts.detail.currency') }}</p>
            <p class="text-lg font-semibold text-gray-900">{{ account.currency }}</p>
          </div>
        </template>

        <!-- Owner-specific cards -->
        <template v-else>
          <div class="bg-white rounded-lg border border-gray-200 p-4">
            <p class="text-sm text-gray-500">{{ $t('accounts.detail.commissionRate') }}</p>
            <p class="text-lg font-semibold text-gray-900">
              {{ (account as OwnerAccount).commissionRate }}%
              <span class="text-xs text-gray-500">({{ (account as OwnerAccount).commissionType || 'percentage' }})</span>
            </p>
          </div>
          <div class="bg-white rounded-lg border border-gray-200 p-4">
            <p class="text-sm text-gray-500">{{ $t('accounts.detail.lastPayout') }}</p>
            <p class="text-lg font-semibold text-gray-900">
              {{ (account as OwnerAccount).lastPayoutDate ? formatDate((account as OwnerAccount).lastPayoutDate!) : '-' }}
            </p>
          </div>
          <div class="bg-white rounded-lg border border-gray-200 p-4">
            <p class="text-sm text-gray-500">{{ $t('accounts.detail.taxManagement') }}</p>
            <p class="text-lg font-semibold text-gray-900 capitalize">
              {{ (account as OwnerAccount).taxManagement || 'owner' }}
            </p>
          </div>
        </template>
      </div>

      <!-- Ledger Action Buttons — REMOVED in Phase 2b (read-only ledger).
           Charges are created via rent invoices (automatic).
           Payments are recorded via the Payment Center.
           Credits/debits/payouts go through the approval-gated /ledger-adjustments flow.
           Direct ledger writes from this screen have been retired. -->
      <div class="bg-gray-50 border border-gray-200 rounded-lg p-3 mb-6">
        <p class="text-xs text-gray-500 italic">
          {{ $t('accounts.readOnlyLedgerHint') }}
        </p>
      </div>

      <!-- Renter Settlement Actions -->
      <div
        v-if="accountType === 'renter' && showSettlementActions"
        class="bg-yellow-50 border border-yellow-200 rounded-lg p-4 mb-6"
      >
        <h3 class="text-sm font-medium text-yellow-800 mb-3">{{ $t('accounts.settlement.title') }}</h3>
        <div class="flex gap-3">
          <button
            v-if="(account as RenterAccount).status === 'current' || (account as RenterAccount).status === 'in_arrears'"
            class="rounded-md bg-yellow-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-yellow-700"
            @click="showSettlementModal = true"
          >
            {{ $t('accounts.settlement.initiate') }}
          </button>
          <button
            v-if="(account as RenterAccount).status === 'settling'"
            class="rounded-md bg-green-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-green-700"
            @click="handleCompleteSettlement"
          >
            {{ $t('accounts.settlement.complete') }}
          </button>
          <button
            v-if="(account as RenterAccount).status === 'awaiting_payment'"
            class="rounded-md bg-red-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-red-700"
            @click="showEscalateModal = true"
          >
            {{ $t('accounts.settlement.escalate') }}
          </button>
        </div>
      </div>

      <!-- P10 LedgerFilterBar — new contract: v-model + activeTab.
           The detail view passes the per-account filter state and re-fetches
           on @update:modelValue. -->
      <LedgerFilterBar
        v-model="ledgerFilters"
        :active-tab="(accountType as 'renter' | 'owner' | 'agency')"
        @update:model-value="onLedgerFilterChange"
      />

      <!-- Ledger Timeline -->
      <div class="bg-white rounded-lg border border-gray-200">
        <div class="px-6 py-4 border-b border-gray-200 flex items-center justify-between">
          <h2 class="text-lg font-medium text-gray-900">{{ $t('accounts.ledger.title') }}</h2>
          <div class="flex items-center gap-2 text-sm text-gray-500">
            {{ $t('accounts.ledger.totalEntries', { count: filteredTotalCount }) }}
          </div>
        </div>

        <!-- Aggregate totals strip for the currently displayed entries.
             Each tile sums the absolute value of one entry type so a glance
             tells the operator how much was charged / paid / credited /
             debited / refunded for the filtered set. -->
        <div
          v-if="ledgerTotals.hasAny"
          class="px-6 py-3 border-b border-gray-100 bg-gray-50 grid grid-cols-2 md:grid-cols-4 gap-3"
        >
          <div v-if="ledgerTotals.charges > 0" class="min-w-0">
            <p class="text-xs uppercase tracking-wide text-gray-500">{{ $t('accounts.ledger.totals.charges') }}</p>
            <p class="text-base font-semibold text-gray-900 truncate" :title="formatLedgerTotal(ledgerTotals.charges)">
              {{ formatLedgerTotal(ledgerTotals.charges) }}
            </p>
          </div>
          <div v-if="ledgerTotals.payments > 0" class="min-w-0">
            <p class="text-xs uppercase tracking-wide text-gray-500">{{ $t('accounts.ledger.totals.payments') }}</p>
            <p class="text-base font-semibold text-green-700 truncate" :title="formatLedgerTotal(ledgerTotals.payments)">
              {{ formatLedgerTotal(ledgerTotals.payments) }}
            </p>
          </div>
          <div v-if="ledgerTotals.credits > 0" class="min-w-0">
            <p class="text-xs uppercase tracking-wide text-gray-500">{{ $t('accounts.ledger.totals.credits') }}</p>
            <p class="text-base font-semibold text-blue-700 truncate" :title="formatLedgerTotal(ledgerTotals.credits)">
              {{ formatLedgerTotal(ledgerTotals.credits) }}
            </p>
          </div>
          <div v-if="ledgerTotals.debits > 0" class="min-w-0">
            <p class="text-xs uppercase tracking-wide text-gray-500">{{ $t('accounts.ledger.totals.debits') }}</p>
            <p class="text-base font-semibold text-red-700 truncate" :title="formatLedgerTotal(ledgerTotals.debits)">
              {{ formatLedgerTotal(ledgerTotals.debits) }}
            </p>
          </div>
          <div v-if="ledgerTotals.refunds > 0" class="min-w-0">
            <p class="text-xs uppercase tracking-wide text-gray-500">{{ $t('accounts.ledger.totals.refunds') }}</p>
            <p class="text-base font-semibold text-orange-700 truncate" :title="formatLedgerTotal(ledgerTotals.refunds)">
              {{ formatLedgerTotal(ledgerTotals.refunds) }}
            </p>
          </div>
        </div>

        <!-- Standing credit (renter only): overpayments + opening-balance seeds.
             The AR payment lines above show only the amount APPLIED to each
             invoice; when a renter pays more than an invoice, the excess lands
             here as credit (it does not reduce AR below zero), so without this
             panel that money would appear "missing" from the ledger. -->
        <div
          v-if="accountType === 'renter' && hasCredit"
          class="px-6 py-4 border-b border-gray-100 bg-blue-50"
        >
          <div class="flex items-center justify-between">
            <div>
              <h3 class="text-sm font-semibold text-blue-900">{{ $t('accounts.ledger.credit.title') }}</h3>
              <p class="text-xs text-blue-700/80 mt-0.5">{{ $t('accounts.ledger.credit.hint') }}</p>
            </div>
            <span class="text-base font-semibold text-blue-700 whitespace-nowrap" :title="formatMoney(creditBalance || { amount: 0, currency: 'XOF' })">
              {{ formatMoney(creditBalance || { amount: 0, currency: 'XOF' }) }}
            </span>
          </div>
          <ul v-if="creditEntries.length" class="mt-3 divide-y divide-blue-100">
            <li
              v-for="ce in creditEntries"
              :key="ce.id"
              class="flex items-center justify-between py-1.5 text-sm"
            >
              <span class="text-gray-600 min-w-0 truncate">
                {{ ce.reason || $t('accounts.ledger.credit.overpayment') }}
                <span class="text-gray-400">· {{ formatDate(ce.createdAt) }}</span>
              </span>
              <span
                class="font-medium whitespace-nowrap ml-3"
                :class="ce.amount.amount >= 0 ? 'text-blue-700' : 'text-red-700'"
              >
                {{ ce.amount.amount >= 0 ? '+' : '' }}{{ formatMoney(ce.amount) }}
              </span>
            </li>
          </ul>
        </div>

        <!-- Loading ledger -->
        <div v-if="store.isLoadingLedger" class="flex justify-center py-8">
          <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-indigo-600"></div>
        </div>

        <!-- Empty ledger / no results -->
        <div v-else-if="store.ledgerEntries.length === 0" class="p-8 text-center text-gray-500">
          <p>{{ hasActiveFilters ? $t('accounts.ledger.filters.no_results') : $t('accounts.ledger.empty') }}</p>
        </div>

        <!-- Ledger entries list -->
        <div v-else class="divide-y divide-gray-100">
          <div
            v-for="entry in store.ledgerEntries"
            :key="entry.id"
            class="px-6 py-4 hover:bg-gray-50"
          >
            <div class="flex items-center justify-between">
              <div class="flex items-center gap-3">
                <div :class="entryIconClass(entry.entryType)">
                  <svg v-if="isDebitEntry(entry.entryType)" class="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 10l7-7m0 0l7 7m-7-7v18" />
                  </svg>
                  <svg v-else class="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 14l-7 7m0 0l-7-7m7 7V3" />
                  </svg>
                </div>
                <div>
                  <p class="text-sm font-medium text-gray-900" :title="entry.description">{{ ledgerEntryLabel(entry) }}</p>
                  <div class="flex items-center gap-2 mt-0.5">
                    <span class="text-xs text-gray-500">
                      {{ $t(`accounts.entryType.${entry.entryType}`, entry.entryType || '') }}
                    </span>
                    <span
                      v-if="entry.category"
                      class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-gray-100 text-gray-700"
                    >
                      {{ $t(`accounts.movementCategory.${entry.category}`, entry.category) }}
                    </span>
                    <span class="text-xs text-gray-400">
                      &middot; {{ formatDateTime(entry.occurredAt) }}
                    </span>
                  </div>
                  <div v-if="hasEntryMetadata(entry) || entry.occurredAt" class="flex flex-wrap items-center gap-x-3 gap-y-0.5 mt-1 text-xs text-gray-500">
                    <span v-if="entry.metadata?.payment_method">
                      {{ $t('accounts.entryMeta.paymentMethod') }}: {{ $t(`accounts.paymentMethod.${entry.metadata.payment_method}`, String(entry.metadata.payment_method)) }}
                    </span>
                    <span v-if="entry.metadata?.period_start || entry.metadata?.period_end">
                      {{ $t('accounts.entryMeta.period') }}: {{ entry.metadata.period_start || '…' }} → {{ entry.metadata.period_end || '…' }}
                    </span>
                    <span v-if="entry.metadata?.amount_due != null">
                      {{ $t('accounts.entryMeta.amountDue') }}: {{ formatMoney({ amount: Number(entry.metadata.amount_due), currency: entry.amount.currency }) }}
                    </span>
                    <span v-if="entry.metadata?.amount_paid != null">
                      {{ $t('accounts.entryMeta.amountPaid') }}: {{ formatMoney({ amount: Number(entry.metadata.amount_paid), currency: entry.amount.currency }) }}
                    </span>
                    <!-- P8 §4.7.1 — approval pill for owner-borne vendor_payment entries -->
                    <span
                      v-if="entry.metadata?.expense_approval_status === 'awaiting'"
                      class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-amber-100 text-amber-800"
                      data-testid="approval-pill-awaiting"
                    >
                      {{ $t('accounts.entryMeta.approvalAwaiting') }}
                    </span>
                    <span
                      v-if="entry.metadata?.expense_approval_status === 'approved'"
                      class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-green-100 text-green-800"
                      data-testid="approval-pill-approved"
                    >
                      {{ $t('accounts.entryMeta.approvalApproved') }}
                    </span>
                    <span
                      v-if="entry.metadata?.expense_approval_status === 'rejected'"
                      class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-red-100 text-red-800"
                      data-testid="approval-pill-rejected"
                    >
                      {{ $t('accounts.entryMeta.approvalRejected') }}
                    </span>
                    <!-- P8 §4.7.3 — statement-period hint derived from occurredAt -->
                    <span v-if="entry.occurredAt" class="text-gray-400">
                      {{ $t('accounts.entryMeta.statementPeriod') }}: {{ formatStatementPeriod(entry.occurredAt) }}
                    </span>
                  </div>
                </div>
              </div>
              <div class="text-right">
                <p :class="['text-sm font-medium', entryAmountClass(entry.amount.amount)]">
                  {{ entry.amount.amount >= 0 ? '+' : '' }}{{ formatMoney(entry.amount) }}
                </p>
                <p class="text-xs text-gray-400">
                  {{ $t('accounts.ledger.balanceAfter') }}: {{ formatMoney(entry.balance) }}
                </p>
              </div>
            </div>
            <div v-if="entry.counterpartyAccountId" class="mt-1 ml-10">
              <span class="text-xs text-gray-400">
                {{ counterpartyLabel(entry) }}
              </span>
            </div>
            <!-- P4 + P5: Entry-level cross-links (per the §4.2 matrix) -->
            <div class="mt-2 ml-10 flex items-center gap-2 flex-wrap">
              <!-- Renter account: "View owner side" on rent_collection entries -->
              <button
                v-if="accountType === 'renter' && entry.category === 'rent_collection' && entry.counterpartyAccountId"
                class="inline-flex items-center gap-1 px-2 py-0.5 text-xs font-medium text-purple-700 bg-purple-50 hover:bg-purple-100 rounded transition-colors"
                :title="$t('accounts.actions.viewOwnerSide')"
                data-testid="entry-view-owner-side-btn"
                @click.stop="navigateToOwnerSideFromEntry(entry)"
              >
                {{ $t('accounts.actions.viewOwnerSide') }}
              </button>
              <!-- Owner account: "View commissions" on owner_period_payout entries -->
              <button
                v-if="accountType === 'owner' && entry.category === 'owner_period_payout' && entry.counterpartyAccountId"
                class="inline-flex items-center gap-1 px-2 py-0.5 text-xs font-medium text-green-700 bg-green-50 hover:bg-green-100 rounded transition-colors"
                :title="$t('accounts.actions.viewCommissions')"
                data-testid="entry-view-commissions-btn"
                @click.stop="navigateToAgencyCommissionsFromEntry(entry.counterpartyAccountId)"
              >
                {{ $t('accounts.actions.viewCommissions') }}
              </button>
              <!-- P5: View transaction legs modal -->
              <button
                v-if="entry.transactionId"
                class="inline-flex items-center gap-1 px-2 py-0.5 text-xs font-medium text-indigo-700 bg-indigo-50 hover:bg-indigo-100 rounded transition-colors"
                :title="$t('accounts.actions.viewTransaction')"
                data-testid="entry-view-transaction-btn"
                @click.stop="openLegsModal(entry.transactionId)"
              >
                {{ $t('accounts.actions.viewTransaction') }}
              </button>
            </div>
          </div>
        </div>

        <!-- Ledger Pagination -->
        <div
          v-if="filteredTotalPages > 1"
          class="px-6 py-3 border-t border-gray-200 flex items-center justify-between"
        >
          <p class="text-sm text-gray-500">
            {{ $t('accounts.pagination.page', { page: filteredPage, total: filteredTotalPages }) }}
          </p>
          <div class="flex gap-2">
            <button
              :disabled="filteredPage <= 1"
              class="rounded-md border border-gray-300 bg-white px-2 py-1 text-xs text-gray-700 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
              @click="onLedgerPageChange(filteredPage - 1)"
            >
              {{ $t('accounts.pagination.previous') }}
            </button>
            <button
              :disabled="filteredPage >= filteredTotalPages"
              class="rounded-md border border-gray-300 bg-white px-2 py-1 text-xs text-gray-700 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
              @click="onLedgerPageChange(filteredPage + 1)"
            >
              {{ $t('accounts.pagination.next') }}
            </button>
          </div>
        </div>
      </div>
    </template>

    <!-- Not found -->
    <div v-else class="p-12 text-center text-gray-500">
      <p class="text-lg font-medium">{{ $t('accounts.detail.notFound') }}</p>
    </div>

    <!-- Settlement Date Modal -->
    <div
      v-if="showSettlementModal"
      class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50"
      @click.self="showSettlementModal = false"
    >
      <div class="bg-white rounded-lg p-6 w-full max-w-md">
        <h3 class="text-lg font-medium text-gray-900 mb-4">{{ $t('accounts.settlement.initiate') }}</h3>
        <label class="block text-sm font-medium text-gray-700 mb-1">
          {{ $t('accounts.settlement.dueDate') }}
        </label>
        <input
          v-model="settlementDueDate"
          type="date"
          class="w-full rounded-md border-gray-300 shadow-sm focus:border-indigo-500 focus:ring-indigo-500"
        />
        <div class="mt-4 flex justify-end gap-3">
          <button
            class="rounded-md border border-gray-300 px-4 py-2 text-sm text-gray-700 hover:bg-gray-50"
            @click="showSettlementModal = false"
          >
            {{ $t('accounts.actions.cancel') }}
          </button>
          <button
            :disabled="!settlementDueDate || store.isUpdating"
            class="rounded-md bg-yellow-600 px-4 py-2 text-sm font-medium text-white hover:bg-yellow-700 disabled:opacity-50"
            @click="handleInitiateSettlement"
          >
            {{ $t('accounts.settlement.confirm') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Escalate Modal -->
    <div
      v-if="showEscalateModal"
      class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50"
      @click.self="showEscalateModal = false"
    >
      <div class="bg-white rounded-lg p-6 w-full max-w-md">
        <h3 class="text-lg font-medium text-gray-900 mb-4">{{ $t('accounts.settlement.escalate') }}</h3>
        <label class="block text-sm font-medium text-gray-700 mb-1">
          {{ $t('accounts.settlement.reason') }}
        </label>
        <textarea
          v-model="escalateReason"
          rows="3"
          class="w-full rounded-md border-gray-300 shadow-sm focus:border-indigo-500 focus:ring-indigo-500"
        ></textarea>
        <div class="mt-4 flex justify-end gap-3">
          <button
            class="rounded-md border border-gray-300 px-4 py-2 text-sm text-gray-700 hover:bg-gray-50"
            @click="showEscalateModal = false"
          >
            {{ $t('accounts.actions.cancel') }}
          </button>
          <button
            :disabled="!escalateReason || store.isUpdating"
            class="rounded-md bg-red-600 px-4 py-2 text-sm font-medium text-white hover:bg-red-700 disabled:opacity-50"
            @click="handleEscalate"
          >
            {{ $t('accounts.settlement.confirmEscalate') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Post Ledger Entry Modal -->
    <PostLedgerEntryModal
      :is-open="showEntryModal"
      :account-type="accountType as 'renter' | 'owner'"
      :entry-type="activeEntryType"
      :enable-double-entry="isDoubleEntryMode"
      :owner-accounts="ownerAccountsList"
      :default-commission-rate="defaultCommissionRate"
      :currency="account?.currency"
      @close="closeEntryModal"
      @submit="handleEntrySubmit"
    />

    <!-- P5: Transaction legs modal -->
    <TransactionLegsModal
      :transaction-id="selectedTxId"
      :is-open="showLegsModal"
      @close="showLegsModal = false"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { useLedgerEntryLabel } from '@/features/financial/composables/useLedgerEntryLabel'
import { formatCalendarDate, formatDateTime as _formatDateTime } from '@/utils/date'
import { useAccountStore } from '@/stores/accountStore'
import { accountApi } from '@/services/accountApi'
import PostLedgerEntryModal from '@/features/financial/components/PostLedgerEntryModal.vue'
import LedgerFilterBar from '@/features/financial/components/LedgerFilterBar.vue'
import TransactionLegsModal from '@/features/financial/components/TransactionLegsModal.vue'
import type { RenterAccount, OwnerAccount, Money, LedgerEntry, LedgerEntryType, LedgerFilters, RenterCreditEntry } from '@/types/account'
import { formatMoney } from '@/utils/currency'

const { t, locale } = useI18n()
const { ledgerEntryLabel } = useLedgerEntryLabel()
const route = useRoute()
const router = useRouter()
const store = useAccountStore()

const showSettlementModal = ref(false)
const showEscalateModal = ref(false)
const settlementDueDate = ref('')
const escalateReason = ref('')

// Counterparty name cache: accountId → display name
const counterpartyNames = ref<Record<string, string>>({})

// P5: Transaction legs modal state
const showLegsModal = ref(false)
const selectedTxId = ref('')

function openLegsModal(transactionId: string) {
  selectedTxId.value = transactionId
  showLegsModal.value = true
}

// Ledger entry modal state
const showEntryModal = ref(false)
const activeEntryType = ref<'charge' | 'payment' | 'credit' | 'debit' | 'refund' | 'payout'>('charge')
const isDoubleEntryMode = ref(false)
const ownerAccountsList = ref<OwnerAccount[]>([])
const defaultCommissionRate = computed(() => {
  if (accountType.value === 'owner') {
    return (account.value as OwnerAccount)?.commissionRate || 0
  }
  return 0
})

const accountType = computed(() => (route.params.type as string) || 'renter')
const accountId = computed(() => route.params.id as string)

// ── Ledger totals strip ─────────────────────────────────────────────────────
// Sums the absolute amount of each LedgerEntryType across the currently
// displayed entries (= the filtered + paginated set the user is looking at).
// Each tile uses |amount| because the payment leg stores its amount NEGATED
// per legacy parity convention (see deriveRentCollection in the backend
// projector) — taking absolutes lets the operator read "this much was paid"
// without mentally flipping signs. Currency is sourced from the first entry
// that has one; mixed-currency tenants are out of scope per project memory.
const ledgerTotals = computed(() => {
  const totals = {
    charges: 0,
    payments: 0,
    credits: 0,
    debits: 0,
    refunds: 0,
    currency: '',
    hasAny: false,
  }
  for (const e of store.ledgerEntries) {
    if (!totals.currency && e.amount?.currency) {
      totals.currency = e.amount.currency
    }
    const amt = Math.abs(e.amount?.amount ?? 0)
    if (amt === 0) continue
    totals.hasAny = true
    switch (e.entryType) {
      case 'charge':  totals.charges += amt;  break
      case 'payment': totals.payments += amt; break
      case 'credit':  totals.credits += amt;  break
      case 'debit':   totals.debits += amt;   break
      case 'refund':  totals.refunds += amt;  break
    }
  }
  return totals
})

function formatLedgerTotal(amount: number): string {
  return formatMoney(amount, ledgerTotals.value.currency || 'XOF')
}

// ── P7 / B12 Ledger filter state ───────────────────────────────────────────
// B12 fix: switched from the narrow legacy /ledger/filtered endpoint (which
// only accepts date_from, date_to, property_id, entry_type, source,
// counterparty) to the full-featured /ledger endpoints that accept the
// complete LedgerFilters shape (category, entryType, sourceType, renterCode,
// propertyCode, q, amountMin, amountMax, status, counterpartyAccountId).
// All filter values are now forwarded to the backend.

/** Active filters — bound to P10 LedgerFilterBar (camelCase shape). */
const ledgerFilters = ref<LedgerFilters>({})
/** Filter-level error message (e.g. invalid entry_type from API) */
const ledgerFilterError = ref<string | undefined>(undefined)
/** Paginated response totals (separate from store.ledgerPagination for filtered view) */
const filteredTotalCount = ref(0)
const filteredTotalPages = ref(0)
const filteredPage = ref(1)
// Renter standing credit (overpayments + opening-balance seeds), surfaced so the
// amount a renter paid beyond an invoice isn't invisible in the AR ledger.
const creditBalance = ref<Money | null>(null)
const creditEntries = ref<RenterCreditEntry[]>([])
const hasCredit = computed(() => (creditBalance.value?.amount ?? 0) !== 0 || creditEntries.value.length > 0)

/** Parse the current URL query into a LedgerFilters object (camelCase). */
function filtersFromQuery(): LedgerFilters {
  const q = route.query
  const get = (key: string): string | undefined => {
    const v = q[key]
    return typeof v === 'string' && v ? v : undefined
  }
  const getNum = (key: string): number | undefined => {
    const v = get(key)
    if (!v) return undefined
    const n = Number(v)
    return isNaN(n) ? undefined : n
  }
  return {
    dateFrom:            get('date_from'),
    dateTo:              get('date_to'),
    propertyId:          get('property_id'),
    propertyCode:        get('property_code'),
    renterCode:          get('renter_code'),
    status:              get('status'),
    category:            get('category'),
    entryType:           get('entry_type'),
    sourceType:          get('source_type'),
    counterpartyAccountId: get('counterparty_account_id'),
    q:                   get('q'),
    amountMin:           getNum('amount_min'),
    amountMax:           getNum('amount_max'),
    page:                getNum('page'),
  }
}

/** Reflect current filter state into the URL (snake_case query params). */
function syncFiltersToQuery(filters: LedgerFilters) {
  const query: Record<string, string> = {}
  if (filters.dateFrom)              query.date_from              = filters.dateFrom
  if (filters.dateTo)                query.date_to                = filters.dateTo
  if (filters.propertyId)            query.property_id            = filters.propertyId
  if (filters.propertyCode)          query.property_code          = filters.propertyCode
  if (filters.renterCode)            query.renter_code            = filters.renterCode
  if (filters.status)                query.status                 = filters.status
  if (filters.category)              query.category               = filters.category
  if (filters.entryType)             query.entry_type             = filters.entryType
  if (filters.sourceType)            query.source_type            = filters.sourceType
  if (filters.counterpartyAccountId) query.counterparty_account_id = filters.counterpartyAccountId
  if (filters.q)                     query.q                      = filters.q
  if (filters.amountMin !== undefined) query.amount_min = String(filters.amountMin)
  if (filters.amountMax !== undefined) query.amount_max = String(filters.amountMax)
  if (filters.page && filters.page > 1) query.page = String(filters.page)
  router.replace({ query })
}

// fetchFilteredLedger now calls the full-featured ledger endpoint (getRenterLedger /
// getOwnerLedger) which accepts the complete LedgerFilters set. The old
// getAccountLedgerFiltered is retired from this code path — it only accepted a
// narrow subset and silently dropped category, entryType, sourceType, renterCode,
// propertyCode, q, amountMin, amountMax, and status.
async function fetchFilteredLedger(filters: LedgerFilters) {
  ledgerFilterError.value = undefined
  store.isLoadingLedger = true
  try {
    const effectiveFilters: LedgerFilters = { ...filters, page: filteredPage.value, pageSize: 20 }
    const result = accountType.value === 'renter'
      ? await accountApi.getRenterLedger(accountId.value, effectiveFilters)
      : await accountApi.getOwnerLedger(accountId.value, effectiveFilters)
    store.ledgerEntries = result.entries
    filteredTotalCount.value = result.totalCount
    filteredTotalPages.value = result.totalPages
    filteredPage.value = result.page
    // Renter ledger only: standing credit (overpayments + opening-balance seeds).
    creditBalance.value = result.creditBalance ?? null
    creditEntries.value = result.creditEntries ?? []
  } catch (err: any) {
    const code: string = err?.response?.data?.code || ''
    if (code === 'INVALID_ENTRY_TYPE') {
      ledgerFilterError.value = t('accounts.ledger.errors.invalid_entry_type')
    } else if (code === 'INVALID_SOURCE') {
      ledgerFilterError.value = t('accounts.ledger.errors.invalid_source')
    } else if (err?.message?.includes('date')) {
      ledgerFilterError.value = t('accounts.ledger.errors.invalid_date_range')
    } else {
      ledgerFilterError.value = t('accounts.ledger.errors.load_failed')
    }
  } finally {
    store.isLoadingLedger = false
  }
}

function onLedgerFilterChange(filters: LedgerFilters) {
  ledgerFilters.value = filters
  filteredPage.value = 1
  syncFiltersToQuery({ ...filters, page: 1 })
  fetchFilteredLedger(filters)
}

function onFilteredPageChange(page: number) {
  filteredPage.value = page
  syncFiltersToQuery({ ...ledgerFilters.value, page })
  fetchFilteredLedger(ledgerFilters.value)
}

/** True when at least one filter is active (drives "no results" vs "empty ledger" messaging) */
const hasActiveFilters = computed(() => {
  const f = ledgerFilters.value
  return !!(
    f.dateFrom || f.dateTo ||
    f.propertyId || f.propertyCode ||
    f.renterCode || f.status ||
    f.category || f.entryType ||
    f.sourceType || f.counterpartyAccountId ||
    f.q || f.amountMin !== undefined || f.amountMax !== undefined
  )
})

const account = computed(() =>
  accountType.value === 'renter'
    ? store.currentRenterAccount
    : store.currentOwnerAccount
)

const accountName = computed(() =>
  accountType.value === 'renter'
    ? titledName((account.value as RenterAccount)?.renterName, (account.value as RenterAccount)?.renterSalutation, t) || '-'
    : titledName((account.value as OwnerAccount)?.ownerName, (account.value as OwnerAccount)?.ownerSalutation, t) || '-'
)

const accountEmail = computed(() =>
  accountType.value === 'renter'
    ? (account.value as RenterAccount)?.renterEmail || ''
    : (account.value as OwnerAccount)?.ownerEmail || ''
)

const balanceTextClass = computed(() => {
  if (!account.value) return 'text-gray-900'
  const amt = account.value.balance.amount
  if (amt > 0) return accountType.value === 'renter' ? 'text-red-600' : 'text-green-600'
  if (amt < 0) return accountType.value === 'renter' ? 'text-green-600' : 'text-red-600'
  return 'text-gray-900'
})

const showSettlementActions = computed(() => {
  if (accountType.value !== 'renter') return false
  const status = (account.value as RenterAccount)?.status
  return ['current', 'in_arrears', 'settling', 'awaiting_payment'].includes(status || '')
})

// formatMoney imported from centralized utility — see @/utils/currency

function formatDate(dateStr: string): string {
  return formatCalendarDate(dateStr, { format: { year: 'numeric', month: 'short', day: 'numeric' } })
}

const formatDateTime = (dateStr: string) => _formatDateTime(dateStr, locale.value)

// P8 §4.7.3 — derive the statement-period label (month+year) from occurredAt.
// The month containing the entry's occurred_at determines which statement it lands on.
// Output: "May 2026" (en) / "mai 2026" (fr) using the active locale.
function formatStatementPeriod(occurredAt: string): string {
  if (!occurredAt) return ''
  const d = new Date(occurredAt)
  if (isNaN(d.getTime())) return ''
  return d.toLocaleDateString(locale.value, { year: 'numeric', month: 'long' })
}

function hasEntryMetadata(entry: LedgerEntry): boolean {
  const m = entry.metadata
  if (!m) return false
  return Boolean(
    m.payment_method || m.period_start || m.period_end ||
    m.amount_due != null || m.amount_paid != null
  )
}

function statusBadgeClass(status: string): string {
  const base = 'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium'
  const colors: Record<string, string> = {
    current: 'bg-green-100 text-green-800',
    active: 'bg-green-100 text-green-800',
    in_arrears: 'bg-red-100 text-red-800',
    settling: 'bg-yellow-100 text-yellow-800',
    awaiting_payment: 'bg-orange-100 text-orange-800',
    awaiting_refund: 'bg-blue-100 text-blue-800',
    in_collections: 'bg-red-100 text-red-800',
    settled: 'bg-gray-100 text-gray-800',
    written_off: 'bg-gray-100 text-gray-600',
    pending_payout: 'bg-yellow-100 text-yellow-800',
    payout_processing: 'bg-blue-100 text-blue-800',
    overpaid: 'bg-purple-100 text-purple-800',
    suspended: 'bg-red-100 text-red-800',
    closed: 'bg-gray-100 text-gray-600'
  }
  return `${base} ${colors[status] || 'bg-gray-100 text-gray-800'}`
}

function isDebitEntry(entryType: LedgerEntryType): boolean {
  return ['charge', 'debit'].includes(entryType)
}

function entryIconClass(entryType: LedgerEntryType): string {
  const base = 'flex-shrink-0 rounded-full p-1.5'
  if (['charge', 'debit'].includes(entryType)) {
    return `${base} bg-red-100 text-red-600`
  }
  if (['payment', 'credit', 'refund'].includes(entryType)) {
    return `${base} bg-green-100 text-green-600`
  }
  return `${base} bg-gray-100 text-gray-600`
}

function entryAmountClass(amount: number): string {
  if (amount > 0) return 'text-red-600'
  if (amount < 0) return 'text-green-600'
  return 'text-gray-900'
}

async function handleInitiateSettlement() {
  if (!settlementDueDate.value) return
  await store.initiateSettlement(accountId.value, {
    settlementDueDate: settlementDueDate.value
  })
  showSettlementModal.value = false
  settlementDueDate.value = ''
}

async function handleCompleteSettlement() {
  await store.completeSettlement(accountId.value)
}

async function handleEscalate() {
  if (!escalateReason.value) return
  await store.escalateToCollections(accountId.value, {
    reason: escalateReason.value
  })
  showEscalateModal.value = false
  escalateReason.value = ''
}

function openEntryModal(entryType: 'charge' | 'payment' | 'credit' | 'debit' | 'refund' | 'payout') {
  activeEntryType.value = entryType
  isDoubleEntryMode.value = false
  showEntryModal.value = true
}

async function openDoubleEntryModal() {
  activeEntryType.value = 'payment'
  isDoubleEntryMode.value = true
  // Auto-resolve owner from the renter account's ownerId (renter → lease → property → owner chain)
  try {
    const response = await accountApi.listOwnerAccounts({ pageSize: 200 })
    const renterAcct = account.value as RenterAccount
    if (renterAcct?.ownerId) {
      // Filter to only the owner linked via the lease — no manual selection needed
      const linked = response.accounts.filter(o => o.ownerId === renterAcct.ownerId)
      ownerAccountsList.value = linked.length > 0 ? linked : response.accounts
    } else {
      ownerAccountsList.value = response.accounts
    }
  } catch (err) {
    console.warn('Failed to load owner accounts for double-entry:', err)
  }
  showEntryModal.value = true
}

function closeEntryModal() {
  showEntryModal.value = false
  isDoubleEntryMode.value = false
}

async function handleEntrySubmit(data: any) {
  try {
    if (isDoubleEntryMode.value) {
      await store.postDoubleEntryPayment(accountId.value, {
        amount: data.amount,
        currency: data.currency,
        description: data.description,
        ownerAccountId: data.ownerAccountId,
        commissionRate: data.commissionRate,
        occurredAt: data.occurredAt
      })
    } else if (accountType.value === 'renter') {
      if (activeEntryType.value === 'charge') {
        await store.postCharge(accountId.value, {
          amount: data.amount,
          currency: data.currency,
          category: data.category,
          description: data.description,
          occurredAt: data.occurredAt,
          notes: data.notes
        })
      } else if (activeEntryType.value === 'payment') {
        await store.postPayment(accountId.value, {
          amount: data.amount,
          currency: data.currency,
          category: data.category,
          description: data.description,
          occurredAt: data.occurredAt,
          notes: data.notes
        })
      }
    } else {
      // Owner account entries
      if (activeEntryType.value === 'credit') {
        await store.postOwnerCredit(accountId.value, {
          amount: data.amount,
          currency: data.currency,
          category: data.category,
          description: data.description,
          occurredAt: data.occurredAt,
          notes: data.notes
        })
      } else if (activeEntryType.value === 'debit') {
        await store.postOwnerDebit(accountId.value, {
          amount: data.amount,
          currency: data.currency,
          category: data.category,
          description: data.description,
          occurredAt: data.occurredAt,
          notes: data.notes
        })
      } else if (activeEntryType.value === 'payout') {
        await store.postOwnerPayout(accountId.value, {
          amount: data.amount,
          currency: data.currency,
          payoutReference: data.payoutReference,
          notes: data.notes
        })
      }
    }
    closeEntryModal()
    // Refresh ledger and account to reflect updated balance
    await fetchFilteredLedger(ledgerFilters.value)
    if (accountType.value === 'renter') {
      await store.fetchRenterAccount(accountId.value)
    } else {
      await store.fetchOwnerAccount(accountId.value)
    }
  } catch (err: any) {
    console.warn('Failed to post ledger entry:', err.message)
  }
}

function onLedgerPageChange(page: number) {
  onFilteredPageChange(page)
}

async function resolveCounterpartyNames() {
  const entries = store.ledgerEntries
  // Collect unique counterparty IDs grouped by type
  const ownerIds = new Set<string>()
  const renterIds = new Set<string>()
  for (const entry of entries) {
    if (!entry.counterpartyAccountId) continue
    if (counterpartyNames.value[entry.counterpartyAccountId]) continue
    if (entry.counterpartyAccountType === 'owner') ownerIds.add(entry.counterpartyAccountId)
    if (entry.counterpartyAccountType === 'renter') renterIds.add(entry.counterpartyAccountId)
  }

  // Fetch owner names
  for (const id of ownerIds) {
    try {
      const acct = await accountApi.getOwnerAccount(id)
      counterpartyNames.value[id] = titledName(acct.ownerName, acct.ownerSalutation, t) || acct.ownerEmail || id.substring(0, 8)
    } catch {
      counterpartyNames.value[id] = id.substring(0, 8)
    }
  }

  // Fetch renter names
  for (const id of renterIds) {
    try {
      const acct = await accountApi.getRenterAccount(id)
      counterpartyNames.value[id] = titledName(acct.renterName, acct.renterSalutation, t) || acct.renterEmail || id.substring(0, 8)
    } catch {
      counterpartyNames.value[id] = id.substring(0, 8)
    }
  }
}

function counterpartyLabel(entry: any): string {
  const type = entry.counterpartyAccountType === 'owner'
    ? t('accounts.ledger.owner')
    : t('accounts.ledger.renter')
  const name = counterpartyNames.value[entry.counterpartyAccountId]
  if (name) return `${type}: ${name}`
  return `${type}: ${entry.counterpartyAccountId.substring(0, 8)}...`
}

// P4: Back-link that preserves the originating tab.
// If the user arrived via a cross-link from the renter tab, going back should restore 'renter'.
function navigateBackToList() {
  const originTab = (route.query.from_tab as string) || accountType.value
  router.push({ name: 'accounts-list', query: { tab: originTab } })
}

// P4: From a renter-ledger rent_collection entry — jump to the owner tab
// filtered to the counterparty (the owner account that received the credit).
function navigateToOwnerSideFromEntry(entry: any) {
  if (!entry.counterpartyAccountId) return
  router.push({
    name: 'accounts-list',
    query: { tab: 'owner', counterparty_account_id: entry.counterpartyAccountId }
  })
}

// P4: From an owner-ledger entry — jump to the agency tab
// filtered to rent_collection entries whose counterparty is this owner account.
function navigateToAgencyCommissionsFromEntry(ownerAccountId: string) {
  router.push({
    name: 'accounts-list',
    query: { tab: 'agency', counterparty_account_id: ownerAccountId, category: 'rent_collection' }
  })
}

async function loadAccount() {
  if (accountType.value === 'renter') {
    await store.fetchRenterAccount(accountId.value)
  } else {
    await store.fetchOwnerAccount(accountId.value)
  }
  // B12: seed filter state from URL (full LedgerFilters shape), then load ledger
  const seedFilters = filtersFromQuery()
  ledgerFilters.value = seedFilters
  filteredPage.value = seedFilters.page ?? 1
  await fetchFilteredLedger(ledgerFilters.value)
  resolveCounterpartyNames()
}

onMounted(loadAccount)

watch(() => route.params.id, () => {
  if (route.params.id) {
    loadAccount()
  }
})
</script>
