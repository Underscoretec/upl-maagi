<template>
  <Teleport to="body">
    <Transition
      enter-active-class="transition-opacity duration-200"
      enter-from-class="opacity-0"
      enter-to-class="opacity-100"
      leave-active-class="transition-opacity duration-150"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0"
    >
      <div
        v-if="modelValue"
        class="fixed inset-0 z-40 bg-black/40"
        data-testid="disbursement-detail-backdrop"
        @click="close"
      />
    </Transition>

    <Transition
      enter-active-class="transition-transform duration-200 ease-out"
      enter-from-class="translate-x-full"
      enter-to-class="translate-x-0"
      leave-active-class="transition-transform duration-150 ease-in"
      leave-from-class="translate-x-0"
      leave-to-class="translate-x-full"
    >
      <aside
        v-if="modelValue"
        class="fixed inset-y-0 right-0 z-50 w-full max-w-xl overflow-y-auto bg-white shadow-2xl"
        role="dialog"
        aria-modal="true"
        :aria-label="t('paymentCenter.detail.ariaLabel')"
        data-testid="disbursement-detail-drawer"
        @keydown.esc="close"
      >
        <!-- Header -->
        <header class="sticky top-0 z-10 flex items-start justify-between gap-3 border-b border-gray-200 bg-white px-6 py-4">
          <div class="min-w-0 flex-1">
            <p class="text-xs uppercase tracking-wide text-gray-500">
              {{ payeeTypeLabel }}
            </p>
            <h2 class="truncate text-lg font-semibold text-gray-900" data-testid="disbursement-detail-payee">
              {{ payeeDisplay }}
            </h2>
            <p v-if="disbursement" class="mt-1 inline-flex items-center gap-2">
              <span
                class="inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium"
                :class="statusBadgeClass"
                data-testid="disbursement-detail-status"
              >
                {{ t(`paymentCenter.filters.status.${disbursement.status}`) }}
              </span>
            </p>
          </div>
          <button
            type="button"
            class="rounded-md p-1.5 text-gray-400 hover:bg-gray-100 hover:text-gray-600 focus:outline-none focus:ring-2 focus:ring-blue-500"
            :aria-label="t('paymentCenter.detail.close')"
            data-testid="disbursement-detail-close"
            @click="close"
          >
            <svg class="h-5 w-5" viewBox="0 0 20 20" fill="currentColor">
              <path fill-rule="evenodd" d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z" clip-rule="evenodd" />
            </svg>
          </button>
        </header>

        <!-- Loading -->
        <div
          v-if="loading"
          class="flex items-center justify-center py-16 text-sm text-gray-500"
          data-testid="disbursement-detail-loading"
        >
          {{ t('paymentCenter.detail.loading') }}
        </div>

        <!-- Error -->
        <div
          v-else-if="error"
          class="m-6 rounded-md border border-red-200 bg-red-50 p-4 text-sm text-red-700"
          data-testid="disbursement-detail-error"
        >
          {{ errorText }}
        </div>

        <!-- Content -->
        <div v-else-if="disbursement" class="space-y-6 px-6 py-6">
          <!-- Amount -->
          <section data-testid="disbursement-detail-amount">
            <p class="text-xs uppercase tracking-wide text-gray-500">
              {{ t('paymentCenter.detail.amount') }}
            </p>
            <p class="mt-1 text-3xl font-semibold text-gray-900">
              {{ formattedAmount }}
            </p>
            <p class="mt-1 text-sm text-gray-500">
              {{ t('paymentCenter.detail.viaMethod', { method: methodLabel }) }}
            </p>
          </section>

          <!-- Funding: where the money comes from -->
          <section v-if="disbursement.funding" data-testid="disbursement-detail-funding">
            <h3 class="mb-2 text-sm font-medium text-gray-900">{{ t('paymentCenter.payables.funding') }}</h3>
            <span class="inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium" :class="FUNDING_STYLE[(disbursement.funding.source as FundingKey)]">
              {{ t(`paymentCenter.funding.${disbursement.funding.source}`) }}
            </span>
            <p v-if="disbursement.funding.advance" class="mt-1 text-sm text-amber-800">
              {{ t('paymentCenter.payables.plusAdvance', { amount: money(disbursement.funding.advance) }) }}
              · {{ t(`paymentCenter.batches.advanceStatus.${disbursement.funding.advanceStatus || 'requested'}`) }}
            </p>
            <p v-if="disbursement.funding.batchReference" class="mt-1 text-sm text-gray-600">
              {{ t('paymentCenter.detail.batch', { reference: disbursement.funding.batchReference }) }}
            </p>
          </section>

          <!-- Lifecycle timeline -->
          <section data-testid="disbursement-detail-timeline">
            <h3 class="mb-3 text-sm font-medium text-gray-900">
              {{ t('paymentCenter.detail.timeline') }}
            </h3>
            <ol class="space-y-3 border-l-2 border-gray-200 pl-4">
              <li
                v-for="event in timelineEvents"
                :key="event.key"
                class="relative"
                :data-testid="`timeline-${event.key}`"
              >
                <span
                  class="absolute -left-[1.4rem] mt-1 inline-block h-3 w-3 rounded-full border-2 border-white"
                  :class="event.dotClass"
                />
                <div class="flex items-baseline justify-between gap-3">
                  <p class="text-sm font-medium text-gray-700">{{ event.label }}</p>
                  <time v-if="event.at" class="shrink-0 text-xs text-gray-500">
                    {{ formatTimestamp(event.at) }}
                  </time>
                  <span v-else class="shrink-0 text-xs italic text-gray-400">
                    {{ t('paymentCenter.detail.pending') }}
                  </span>
                </div>
              </li>
            </ol>
            <p
              v-if="disbursement.failureReason"
              class="mt-3 rounded-md bg-red-50 p-3 text-xs text-red-700"
              data-testid="disbursement-detail-failure-reason"
            >
              {{ t('paymentCenter.detail.failureReasonLabel') }}: {{ disbursement.failureReason }}
            </p>
            <p
              v-if="disbursement.cancelReason"
              class="mt-3 rounded-md bg-gray-100 p-3 text-xs text-gray-700"
              data-testid="disbursement-detail-cancel-reason"
            >
              {{ t('paymentCenter.detail.cancelReasonLabel') }}: {{ disbursement.cancelReason }}
            </p>
          </section>

          <!-- Destination -->
          <section data-testid="disbursement-detail-destination">
            <h3 class="mb-2 text-sm font-medium text-gray-900">
              {{ t('paymentCenter.detail.destination') }}
            </h3>
            <div
              v-if="destinationLines.length > 0"
              class="rounded-md border border-gray-200 bg-gray-50 p-3 text-sm text-gray-700"
            >
              <p v-for="(line, i) in destinationLines" :key="i">{{ line }}</p>
            </div>
            <AccountNumberChangedChip
              v-if="destinationAccount"
              class="mt-2"
              :account-id="destinationAccount.id"
              :number-changed-at="destinationAccount.numberChangedAt"
              :title="destinationAccount.displayLabel"
            />
            <p v-else class="text-sm italic text-gray-400">
              {{ noDestinationText }}
            </p>
          </section>

          <!-- Proof of payment -->
          <section v-if="disbursement.depositReference || disbursement.confirmationReference" data-testid="disbursement-detail-proof">
            <h3 class="mb-2 text-sm font-medium text-gray-900">{{ t('paymentCenter.detail.proof') }}</h3>
            <dl class="grid grid-cols-3 gap-x-3 gap-y-1 text-sm">
              <template v-if="disbursement.depositReference">
                <dt class="col-span-1 text-gray-500">{{ t('paymentCenter.detail.sentReference') }}</dt>
                <dd class="col-span-2 break-words text-gray-800">{{ disbursement.depositReference }}</dd>
              </template>
              <template v-if="disbursement.confirmationReference">
                <dt class="col-span-1 text-gray-500">{{ t('paymentCenter.detail.confirmationReference') }}</dt>
                <dd class="col-span-2 break-words text-gray-800">{{ disbursement.confirmationReference }}</dd>
              </template>
            </dl>
          </section>

          <!-- Owner statement the payout is on -->
          <section v-if="disbursement.ownerStatement" data-testid="disbursement-detail-statement">
            <h3 class="mb-2 text-sm font-medium text-gray-900">{{ t('paymentCenter.detail.ownerStatement') }}</h3>
            <router-link
              :to="{ name: 'owner-statement-detail', params: { ownerId: disbursement.payeeId, statementId: disbursement.ownerStatement.id } }"
              class="text-sm font-medium text-primary-700 hover:underline"
            >
              {{ disbursement.ownerStatement.statementNumber || t('paymentCenter.detail.ownerStatement') }}
            </router-link>
            <p v-if="disbursement.ownerStatement.periodStart && disbursement.ownerStatement.periodEnd" class="text-xs text-gray-500">
              {{ formatCalendarDate(disbursement.ownerStatement.periodStart) }} – {{ formatCalendarDate(disbursement.ownerStatement.periodEnd) }}
            </p>
          </section>

          <!-- Ledger entries it posted -->
          <section v-if="disbursement.ledgerEntries.length" data-testid="disbursement-detail-ledger">
            <h3 class="mb-2 text-sm font-medium text-gray-900">{{ t('paymentCenter.detail.ledger.title') }}</h3>
            <div class="overflow-x-auto rounded-md border border-gray-200">
              <table class="min-w-full divide-y divide-gray-200 text-sm">
                <thead class="bg-gray-50">
                  <tr>
                    <th scope="col" class="px-3 py-2 text-left text-xs font-medium uppercase tracking-wider text-gray-500">{{ t('paymentCenter.detail.ledger.date') }}</th>
                    <th scope="col" class="px-3 py-2 text-left text-xs font-medium uppercase tracking-wider text-gray-500">{{ t('paymentCenter.detail.ledger.account') }}</th>
                    <th scope="col" class="px-3 py-2 text-right text-xs font-medium uppercase tracking-wider text-gray-500">{{ t('paymentCenter.detail.ledger.out') }}</th>
                    <th scope="col" class="px-3 py-2 text-right text-xs font-medium uppercase tracking-wider text-gray-500">{{ t('paymentCenter.detail.ledger.in') }}</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-gray-100 bg-white">
                  <tr v-for="(entry, i) in disbursement.ledgerEntries" :key="i" :data-testid="`ledger-entry-${i}`">
                    <td class="whitespace-nowrap px-3 py-2 text-gray-600">{{ formatCalendarDate(entry.occurredAt) }}</td>
                    <td class="px-3 py-2">
                      <p class="text-gray-800">{{ ledgerAccount(entry.accountType, entry.agencyBucket) }}</p>
                      <p class="text-xs text-gray-500">{{ ledgerCategory(entry.category) }}</p>
                    </td>
                    <td class="whitespace-nowrap px-3 py-2 text-right tabular-nums text-gray-800">{{ ledgerIn(entry) ? '' : money(Math.abs(entry.amount), entry.currency) }}</td>
                    <td class="whitespace-nowrap px-3 py-2 text-right tabular-nums text-gray-800">{{ ledgerIn(entry) ? money(Math.abs(entry.amount), entry.currency) : '' }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </section>

          <!-- Notes -->
          <section v-if="disbursement.notes" data-testid="disbursement-detail-notes">
            <h3 class="mb-2 text-sm font-medium text-gray-900">
              {{ t('paymentCenter.detail.notes') }}
            </h3>
            <p class="whitespace-pre-wrap rounded-md border border-gray-200 bg-gray-50 p-3 text-sm text-gray-700">
              {{ disbursement.notes }}
            </p>
          </section>

          <!-- Tax instalments a payment to the tax authority pays -->
          <DisbursementTaxAllocations
            v-if="disbursement.payeeType === 'tax_authority' && disbursement.taxAllocations.length > 0"
            :allocations="disbursement.taxAllocations"
          />

          <!-- Payments (partial / instalment payments) -->
          <DisbursementPaymentsSection
            v-if="showPayments"
            :disbursement="disbursement"
            @loaded="paymentCount = $event"
            @changed="onTransitioned"
          />

          <!-- Actions: reuse the transition menu -->
          <section
            v-if="!isTerminalStatus"
            class="border-t border-gray-200 pt-4"
            data-testid="disbursement-detail-actions"
          >
            <h3 class="mb-3 text-sm font-medium text-gray-900">
              {{ t('paymentCenter.detail.actions') }}
            </h3>
            <DisbursementTransitionMenu
              :disbursement="disbursement"
              :has-payments="paymentCount > 0"
              placement="left"
              @transitioned="onTransitioned"
            />
          </section>
        </div>
      </aside>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { useDisbursementsStore } from '@/stores/disbursements'
import type { Disbursement, DisbursementStatus } from '@/services/disbursementApi'
import DisbursementTransitionMenu from './DisbursementTransitionMenu.vue'
import DisbursementPaymentsSection from './DisbursementPaymentsSection.vue'
import DisbursementTaxAllocations from './DisbursementTaxAllocations.vue'
import { FUNDING_STYLE, type FundingKey } from '../payables/funding'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { paymentDestinationApi, type PaymentDestination } from '@/services/paymentDestinationApi'
import AccountNumberChangedChip from '../accounts/AccountNumberChangedChip.vue'

interface Props {
  modelValue: boolean
  disbursementId: string | null
}

const props = defineProps<Props>()
const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  transitioned: []
}>()

const { t, te, locale } = useI18n()
const store = useDisbursementsStore()

const disbursement = computed<Disbursement | null>(() => store.currentDisbursement)
const loading = computed(() => store.loading)
const error = computed(() => store.error)
const errorText = computed(() => {
  // This endpoint sends codes in upper case (DISBURSEMENT_HAS_PAYMENTS).
  const key = `disbursement.transitions.errors.${(error.value ?? '').toLowerCase()}`
  return error.value && te(key) ? t(key) : t('disbursement.transitions.errors.generic')
})

// Fetch on open / id change. Skip when closed or id is empty so a stale fetch
// from a prior open doesn't fire when the drawer is hidden.
watch(
  () => [props.modelValue, props.disbursementId] as const,
  async ([open, id]) => {
    if (open && id) {
      await store.fetchById(id)
    }
  },
  { immediate: true },
)

function close(): void {
  emit('update:modelValue', false)
}

function onTransitioned(): void {
  // Re-fetch so the timeline reflects the new state immediately.
  if (props.disbursementId) {
    void store.fetchById(props.disbursementId)
  }
  emit('transitioned')
}

const payeeTypeLabel = computed(() => {
  if (!disbursement.value) return ''
  return t(`paymentCenter.filters.type.${disbursement.value.payeeType}`)
})

const payeeDisplay = computed(() => {
  const d = disbursement.value
  if (!d) return ''
  const snap = d.payeeSnapshot ?? {}
  const rawName = (snap.name ?? snap.display_name ?? snap.first_name) as string | undefined
  const name = rawName ? titledName(rawName, d.payeeSalutation, t) : undefined
  const code = snap.code as string | undefined
  if (name && code) return `${name} • ${code}`
  if (name) return name
  if (code) return code
  return d.payeeId
})

const formattedAmount = computed(() => {
  const d = disbursement.value
  if (!d) return ''
  try {
    return new Intl.NumberFormat(locale.value, {
      style: 'currency',
      currency: d.amount.currency || 'XOF',
      minimumFractionDigits: 0,
    }).format(d.amount.amount)
  } catch {
    return `${d.amount.amount.toLocaleString()} ${d.amount.currency}`
  }
})

const methodLabel = computed(() => {
  if (!disbursement.value) return ''
  return t(`paymentCenter.method.${disbursement.value.method}`)
})

const statusBadgeClass = computed(() => {
  const map: Record<DisbursementStatus, string> = {
    draft: 'bg-gray-100 text-gray-700',
    pending_signature: 'bg-yellow-100 text-yellow-800',
    deposited: 'bg-blue-100 text-blue-800',
    confirmed: 'bg-green-100 text-green-800',
    cancelled: 'bg-gray-100 text-gray-600',
    failed: 'bg-red-100 text-red-700',
  }
  return disbursement.value ? map[disbursement.value.status] : ''
})

// Payments exist only once a payout is signed; draft/cancelled/failed never have any.
const showPayments = computed(() => {
  const s = disbursement.value?.status
  return s === 'pending_signature' || s === 'deposited' || s === 'confirmed'
})
const paymentCount = ref(0)

const isTerminalStatus = computed(() => {
  const s = disbursement.value?.status
  return s === 'confirmed' || s === 'cancelled' || s === 'failed'
})

interface TimelineEvent {
  key: string
  label: string
  at: string | null
  dotClass: string
}

const timelineEvents = computed<TimelineEvent[]>(() => {
  const d = disbursement.value
  if (!d) return []
  const events: TimelineEvent[] = [
    { key: 'created',           label: t('paymentCenter.detail.events.created'),           at: d.createdAt,          dotClass: 'bg-gray-400' },
    { key: 'pending_signature', label: t('paymentCenter.detail.events.signatureRequested'), at: d.pendingSignatureAt, dotClass: 'bg-yellow-500' },
    { key: 'deposited',         label: t('paymentCenter.detail.events.deposited'),         at: d.depositedAt,        dotClass: 'bg-blue-500' },
    { key: 'confirmed',         label: t('paymentCenter.detail.events.confirmed'),         at: d.confirmedAt,        dotClass: 'bg-green-500' },
  ]
  if (d.cancelledAt) {
    events.push({ key: 'cancelled', label: t('paymentCenter.detail.events.cancelled'), at: d.cancelledAt, dotClass: 'bg-gray-500' })
  }
  if (d.failedAt) {
    events.push({ key: 'failed', label: t('paymentCenter.detail.events.failed'), at: d.failedAt, dotClass: 'bg-red-500' })
  }
  return events
})

const destinationLines = computed<string[]>(() => {
  const d = disbursement.value
  if (!d?.destinationSnapshot) return []
  const snap = d.destinationSnapshot
  const lines: string[] = []
  const label = (snap.label ?? snap.name) as string | undefined
  if (label) lines.push(label)
  const details = (snap.details ?? {}) as Record<string, unknown>
  for (const key of ['bank_name', 'account_number', 'iban', 'provider', 'phone'] as const) {
    const v = details[key]
    if (typeof v === 'string' && v.length > 0) lines.push(`${key.replace('_', ' ')}: ${v}`)
  }
  if (typeof snap.number_tail === 'string' && snap.number_tail) lines.push(snap.number_tail)
  return lines
})

/**
 * The account a payout not sent yet will go to, read for its number_changed_at:
 * a recent number change is flagged before anyone signs or sends. Once sent,
 * the snapshot is what counts.
 */
const destinationAccount = ref<PaymentDestination | null>(null)
watch(
  () => [disbursement.value?.id, disbursement.value?.destinationId, disbursement.value?.status] as const,
  async ([, destinationId, status]) => {
    destinationAccount.value = null
    if (!destinationId || !status || !['draft', 'pending_signature'].includes(status)) return
    try {
      const account = await paymentDestinationApi.getById(destinationId)
      if (disbursement.value?.destinationId === destinationId) destinationAccount.value = account
    } catch {
      // The warning is a help, not a gate: without the account the drawer shows the snapshot only.
    }
  },
  { immediate: true },
)

// Without an account: cash, cheque and other methods have none; a payment
// already sent without one (imported history) went to an account never recorded.
const noDestinationText = computed(() => {
  const d = disbursement.value
  if (!d || !['bank_transfer', 'mobile_money', 'wire_swift'].includes(d.method)) {
    return t('paymentCenter.detail.noAccountForMethod')
  }
  return ['draft', 'pending_signature'].includes(d.status)
    ? t('paymentCenter.detail.noDestination')
    : t('paymentCenter.detail.accountNotRecorded')
})

/** A minor-unit amount in the disbursement's currency (or the one given). */
function money(minor: number, currency?: string): string {
  const cur = currency || disbursement.value?.amount.currency || 'XOF'
  return formatMoney(fromMinorUnits(minor, cur), cur)
}

function ledgerAccount(type: string, bucket: string): string {
  const key = `paymentCenter.detail.ledger.accounts.${type}`
  const account = te(key) ? t(key) : t('paymentCenter.detail.ledger.accounts.other')
  const bucketKey = `paymentCenter.detail.ledger.buckets.${bucket}`
  return bucket && te(bucketKey) ? `${account} · ${t(bucketKey)}` : account
}

/**
 * Ledger convention (as the owner funds read): a negative amount always takes from the account; a
 * positive one adds only on a credit. So only a positive credit is money in.
 */
function ledgerIn(entry: { entryType: string; amount: number }): boolean {
  return entry.entryType === 'credit' && entry.amount >= 0
}

function ledgerCategory(category: string): string {
  const key = `paymentCenter.detail.ledger.categories.${category}`
  return te(key) ? t(key) : t('paymentCenter.detail.ledger.categories.other')
}

function formatTimestamp(iso: string | null): string {
  if (!iso) return ''
  try {
    return new Intl.DateTimeFormat(locale.value, {
      dateStyle: 'medium',
      timeStyle: 'short',
    }).format(new Date(iso))
  } catch {
    return iso
  }
}
</script>
