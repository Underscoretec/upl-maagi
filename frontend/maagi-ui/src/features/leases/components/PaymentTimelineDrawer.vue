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
        data-testid="payment-timeline-backdrop"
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
        v-if="modelValue && payment"
        class="fixed inset-y-0 right-0 z-50 w-full max-w-xl overflow-y-auto bg-white shadow-2xl"
        role="dialog"
        aria-modal="true"
        :aria-label="t('lease.payment.timeline.aria_label')"
        data-testid="payment-timeline-drawer"
        @keydown.esc="close"
      >
        <!-- Header -->
        <header class="sticky top-0 z-10 flex items-start justify-between gap-3 border-b border-gray-200 bg-white px-6 py-4">
          <div class="min-w-0 flex-1">
            <p class="text-xs uppercase tracking-wide text-gray-500">
              {{ t('lease.payment.timeline.due_label') }} {{ formatDate(payment.due_date) }}
            </p>
            <h2 class="truncate text-lg font-semibold text-gray-900">
              {{ formatCurrency(payment.amount_due?.amount || 0) }}
            </h2>
            <p class="mt-1 inline-flex items-center gap-2">
              <span
                class="inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium"
                :class="badgeClass"
              >
                {{ badgeLabel }}
              </span>
              <span v-if="payment.pending_amount && payment.pending_amount > 0" class="text-xs text-amber-700">
                {{ formatCurrency(payment.pending_amount) }} {{ t('lease.payment.timeline.pending_short') }}
              </span>
            </p>
          </div>
          <button
            type="button"
            class="rounded-md p-1.5 text-gray-400 hover:bg-gray-100 hover:text-gray-600 focus:outline-none focus:ring-2 focus:ring-indigo-500"
            :aria-label="t('lease.payment.timeline.close')"
            data-testid="payment-timeline-close"
            @click="close"
          >
            <svg class="h-5 w-5" viewBox="0 0 20 20" fill="currentColor">
              <path fill-rule="evenodd" d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z" clip-rule="evenodd" />
            </svg>
          </button>
        </header>

        <!-- Body -->
        <div class="px-6 py-5 space-y-6">
          <!-- Summary -->
          <section>
            <h3 class="text-xs font-semibold uppercase tracking-wide text-gray-500 mb-3">
              {{ t('lease.payment.timeline.summary') }}
            </h3>
            <dl class="grid grid-cols-2 gap-3 text-sm">
              <div>
                <dt class="text-gray-500">{{ t('lease.payment.timeline.amount_due') }}</dt>
                <dd class="font-medium text-gray-900">{{ formatCurrency(payment.amount_due?.amount || 0) }}</dd>
              </div>
              <div>
                <dt class="text-gray-500">{{ t('lease.payment.timeline.amount_paid') }}</dt>
                <dd :class="payment.amount_paid?.amount ? 'font-medium text-green-600' : 'text-gray-400'">
                  {{ payment.amount_paid?.amount ? formatCurrency(payment.amount_paid.amount) : '—' }}
                </dd>
              </div>
              <div v-if="payment.pending_amount && payment.pending_amount > 0">
                <dt class="text-gray-500">{{ t('lease.payment.timeline.pending_amount') }}</dt>
                <dd class="font-medium text-amber-700">{{ formatCurrency(payment.pending_amount) }}</dd>
              </div>
              <div v-if="payment.unapplied_amount && unappliedAmountValue > 0">
                <dt class="text-gray-500">{{ t('lease.payment.timeline.unapplied') }}</dt>
                <dd class="font-medium text-emerald-700">+{{ formatCurrency(unappliedAmountValue) }}</dd>
              </div>
              <div v-if="resolvedMethod">
                <dt class="text-gray-500">{{ t('lease.payment.timeline.method') }}</dt>
                <dd class="text-gray-900">{{ formatPaymentMethod(resolvedMethod) }}</dd>
              </div>
              <div v-if="showChequeDetails">
                <dt class="text-gray-500">{{ t('lease.payment.timeline.cheque_details') }}</dt>
                <dd class="text-gray-900">
                  <span v-if="chequeBank">{{ chequeBank }}</span>
                  <span v-if="chequeBank && chequeNumber"> · </span>
                  <span v-if="chequeNumber">#{{ chequeNumber }}</span>
                </dd>
              </div>
            </dl>
          </section>

          <!-- Timeline -->
          <section>
            <h3 class="text-xs font-semibold uppercase tracking-wide text-gray-500 mb-3">
              {{ t('lease.payment.timeline.history') }}
            </h3>
            <ol class="space-y-4">
              <li
                v-for="(event, idx) in timelineEvents"
                :key="idx"
                class="relative pl-8"
                :data-testid="`timeline-event-${event.kind}`"
              >
                <span
                  class="absolute left-0 top-1.5 inline-flex h-5 w-5 items-center justify-center rounded-full"
                  :class="event.iconClass"
                  :aria-hidden="true"
                >
                  <svg class="h-3 w-3" viewBox="0 0 20 20" fill="currentColor">
                    <component :is="event.iconPath" />
                  </svg>
                </span>
                <div class="flex flex-col gap-0.5">
                  <p class="text-sm font-medium text-gray-900">{{ event.label }}</p>
                  <p v-if="event.amount" class="text-sm" :class="event.amountClass || 'text-gray-700'">
                    {{ event.amount }}
                  </p>
                  <p v-if="event.detail" class="text-xs text-gray-500">{{ event.detail }}</p>
                  <p class="text-xs text-gray-400">{{ formatDateTime(event.at) }}<span v-if="event.actor"> · {{ event.actor }}</span></p>
                  <button
                    v-if="event.canClear"
                    type="button"
                    class="mt-1 self-start inline-flex items-center px-2 py-0.5 text-xs font-medium rounded text-indigo-700 bg-indigo-50 hover:bg-indigo-100"
                    :data-testid="`timeline-clear-event-${event.eventId}`"
                    @click="$emit('clearEvent', payment!, event.eventId!)"
                  >
                    {{ t('lease.payment.action.mark_this_cleared') }}
                  </button>
                </div>
              </li>
            </ol>
            <p v-if="hasMultiplePending" class="mt-3 text-xs text-gray-500 italic">
              {{ t('lease.payment.timeline.multi_pending_clear_all_note') }}
            </p>
          </section>

          <!-- Notes -->
          <section v-if="payment.payment_notes">
            <h3 class="text-xs font-semibold uppercase tracking-wide text-gray-500 mb-2">
              {{ t('lease.payment.timeline.notes') }}
            </h3>
            <p class="text-sm text-gray-700 whitespace-pre-wrap">{{ payment.payment_notes }}</p>
          </section>

          <!-- Actions -->
          <section
            v-if="canClear || canReverse"
            class="border-t border-gray-200 pt-4 flex flex-wrap gap-2"
            data-testid="payment-timeline-actions"
          >
            <button
              v-if="canClear"
              type="button"
              class="inline-flex items-center px-3 py-2 text-sm font-medium rounded-md bg-indigo-600 text-white hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-indigo-500"
              data-testid="timeline-action-clear"
              @click="$emit('clear', payment)"
            >
              {{ t('lease.payment.action.mark_cleared') }}
            </button>
            <button
              v-if="canReverse"
              type="button"
              class="inline-flex items-center px-3 py-2 text-sm font-medium rounded-md border border-red-300 text-red-700 hover:bg-red-50 focus:outline-none focus:ring-2 focus:ring-red-500"
              data-testid="timeline-action-reverse"
              @click="$emit('reverse', payment)"
            >
              {{ t('lease.payment.action.reverse') }}
            </button>
          </section>
        </div>
      </aside>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, h, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatCalendarDate as formatDate, formatDateTime as _formatDateTime } from '@/utils/date'
import { formatPaymentMethod as _formatPaymentMethod } from '@/utils/paymentMethod'
import { paymentApi } from '@/features/renters/services/paymentApi'
import type { RentPayment, RentPaymentEvent } from '@/types/payments'

const props = defineProps<{
  modelValue: boolean
  payment: RentPayment | null
  // Parent bumps this nonce after any mutation that affects payment state
  // (record / clear / reverse). Including it in the events-fetch watch
  // guarantees a refetch even if the payment object's identity or
  // updated_at didn't visibly change in the parent's reactivity graph.
  refreshKey?: number
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', v: boolean): void
  (e: 'clear', p: RentPayment): void
  (e: 'reverse', p: RentPayment): void
  (e: 'clearEvent', p: RentPayment, eventId: string): void
}>()

const { t, locale } = useI18n()

const formatDateTime = (dateString: string) => _formatDateTime(dateString, locale.value)

function close() {
  emit('update:modelValue', false)
}

const formatPaymentMethod = (method?: string | null) => _formatPaymentMethod(method ?? undefined, t)

// XOF has 0 fraction digits per ISO 4217; rounding here mirrors the table's
// formatCurrency helper.
function formatCurrency(amountMinor: number): string {
  const currency = props.payment?.amount_due?.currency || 'XOF'
  return new Intl.NumberFormat(locale.value === 'fr' ? 'fr-FR' : 'en-US', {
    style: 'currency',
    currency,
    maximumFractionDigits: 0,
  }).format(amountMinor)
}

const resolvedMethod = computed(() => props.payment?.payment_method || props.payment?.pending_payment_method || null)

const chequeBank = computed(() => {
  const meta = (props.payment as any)?.metadata
  return meta?.cheque_bank || null
})
const chequeNumber = computed(() => {
  const meta = (props.payment as any)?.metadata
  return meta?.cheque_number || null
})

// Cheque bank/number metadata sticks on the row even after non-cheque
// payments (cash, bank transfer, wave). Only show the cheque section when
// the *active* method is actually a cheque — i.e. the pending intent or the
// most-recent cleared payment used the cheque code.
const showChequeDetails = computed(() => {
  if (!chequeBank.value && !chequeNumber.value) return false
  const activeMethod = props.payment?.pending_payment_method || props.payment?.payment_method
  return activeMethod === 'check' || activeMethod === 'cheque'
})

const unappliedAmountValue = computed(() => {
  const raw = (props.payment as any)?.unapplied_amount
  if (typeof raw === 'number') return raw
  if (raw && typeof raw === 'object' && typeof raw.amount === 'number') return raw.amount
  return 0
})

const canClear = computed(() => props.payment?.clearance_status === 'pending')

// Reverse is only meaningful when there's actually something to reverse —
// either an already-applied amount (amount_paid > 0) OR a staged pending
// intent (pending_amount > 0). A pristine row with default clearance_status
// = 'cleared' but no payments has nothing for reverse to undo.
const canReverse = computed(() => {
  const p = props.payment
  if (!p || p.clearance_status === 'reversed') return false
  const paid = p.amount_paid?.amount ?? 0
  const pending = p.pending_amount ?? 0
  return paid > 0 || pending > 0
})

// Badge logic mirrors the lease detail table (LeaseDetailView.vue's
// `clearanceBadgeClass` / `clearanceBadgeLabel`). When clearance_status is
// 'cleared' (the default for new rows AND for fully-settled ones), defer to
// the row's `status` so a pristine pending row, a partial, an overpaid, or
// an overdue row each render their proper badge instead of a blanket "Payé".
const statusBadgeClasses: Record<string, string> = {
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

const badgeClass = computed(() => {
  const cs = props.payment?.clearance_status
  if (cs === 'pending') return 'bg-amber-100 text-amber-800'
  if (cs === 'reversed') return 'bg-red-100 text-red-800'
  return statusBadgeClasses[props.payment?.status || ''] || 'bg-gray-100 text-gray-800'
})

const badgeLabel = computed(() => {
  const cs = props.payment?.clearance_status
  if (cs === 'pending') return t('lease.payment.badge.pending_clearance')
  if (cs === 'reversed') return t('lease.payment.badge.reversed')
  // Cleared OR any other state: defer to the row's `status` so the drawer
  // header and the table row always agree.
  const status = props.payment?.status
  if (!status) return ''
  const key = `payments.${status}`
  const translated = t(key)
  return translated === key ? status : translated
})

// True when more than one pending_recorded event is staged. The current Clear
// action settles ALL pending intent on the row in one go — there's no
// per-cheque selective clearance yet. Surfacing the note as an honest UX
// caveat so operators don't expect cheque-by-cheque marking.
const hasMultiplePending = computed(() => {
  return serverEvents.value.filter((e) => e.event_type === 'pending_recorded').length > 1
})

// Icon stubs — Heroicons-style inline SVG paths
const iconCheck = () => h('path', { 'fill-rule': 'evenodd', d: 'M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z', 'clip-rule': 'evenodd' })
const iconClock = () => h('path', { 'fill-rule': 'evenodd', d: 'M10 18a8 8 0 100-16 8 8 0 000 16zm1-12a1 1 0 10-2 0v4a1 1 0 00.293.707l2.828 2.829a1 1 0 101.415-1.415L11 9.586V6z', 'clip-rule': 'evenodd' })
const iconX = () => h('path', { 'fill-rule': 'evenodd', d: 'M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z', 'clip-rule': 'evenodd' })
const iconPlus = () => h('path', { 'fill-rule': 'evenodd', d: 'M10 5a1 1 0 011 1v3h3a1 1 0 110 2h-3v3a1 1 0 11-2 0v-3H6a1 1 0 110-2h3V6a1 1 0 011-1z', 'clip-rule': 'evenodd' })

type TimelineEvent = {
  kind: string
  at: string
  label: string
  amount?: string
  amountClass?: string
  detail?: string
  actor?: string | null
  iconClass: string
  iconPath: () => any
  // Per-event selective clearance: when canClear is true, the "Mark this
  // cleared" button is shown and eventId carries the source pending_recorded
  // event id to pass through to the API.
  canClear?: boolean
  eventId?: string
}

// Server events take precedence — they're the per-transition audit log
// (rental.rent_payment_events). When unavailable (legacy payments, network
// error, or pre-Wave-2 rows), the drawer falls back to row-derived events
// composed from the rent_payment columns.
const serverEvents = ref<RentPaymentEvent[]>([])
const eventsLoading = ref(false)
const eventsError = ref<string | null>(null)

// In-flight version guard: when multiple fetches race (rapid clicks +
// refreshes), only the most recent one is allowed to mutate state. Without
// this, an earlier slow response can overwrite a later fresh one and the
// timeline shows stale data even though we fetched correctly.
let fetchVersion = 0

async function loadServerEvents(paymentId: string) {
  const myVersion = ++fetchVersion
  eventsLoading.value = true
  eventsError.value = null
  try {
    const events = await paymentApi.getPaymentEvents(paymentId)
    if (myVersion !== fetchVersion) return // stale; ignore
    serverEvents.value = events
  } catch (err: any) {
    if (myVersion !== fetchVersion) return
    serverEvents.value = []
    eventsError.value = err?.message || 'fetch failed'
    console.warn('[payment-timeline] failed to fetch server events:', err)
  } finally {
    if (myVersion === fetchVersion) {
      eventsLoading.value = false
    }
  }
}

// Public — parent calls this after any mutation to guarantee a refetch
// regardless of whether Vue's prop reactivity caught the change.
function refresh() {
  if (props.payment?.id) {
    loadServerEvents(props.payment.id)
  }
}

defineExpose({ refresh })

// Refetch when the drawer opens, when the payment row updates (updated_at
// bumps on every transition), OR when the parent bumps refreshKey (e.g.
// after loadPayments() returns following a sibling modal's submit). The
// refreshKey hop is a safety net for cases where Vue's reactivity doesn't
// detect the underlying payment-object change quickly enough.
watch(
  () => [
    props.modelValue,
    props.payment?.id,
    props.payment?.updated_at,
    props.refreshKey,
  ] as const,
  ([open, id]) => {
    if (open && typeof id === 'string' && id) {
      loadServerEvents(id)
    }
  },
  { immediate: true },
)

// ---- Server-event → TimelineEvent mapping ----

function mapServerEvent(ev: RentPaymentEvent): TimelineEvent {
  const formatAmt = (n: number) => formatCurrency(n)
  switch (ev.event_type) {
    case 'payment_recorded':
      return {
        kind: 'payment_recorded',
        at: ev.occurred_at,
        label: t('lease.payment.timeline.event.payment_recorded_with_method', { method: formatPaymentMethod(ev.payment_method) }),
        amount: formatAmt(ev.amount),
        amountClass: 'text-green-700 font-medium',
        detail: chequeDetailForEvent(ev),
        actor: null,
        iconClass: 'bg-green-100 text-green-700',
        iconPath: iconCheck,
      }
    case 'pending_recorded':
      return {
        kind: 'pending_recorded',
        at: ev.occurred_at,
        label: t('lease.payment.timeline.event.pending_recorded_with_method', { method: formatPaymentMethod(ev.payment_method) }),
        amount: formatAmt(ev.amount),
        amountClass: 'text-amber-700 font-medium',
        detail: chequeDetailForEvent(ev),
        actor: null,
        iconClass: 'bg-amber-100 text-amber-700',
        iconPath: iconClock,
        // Only unsettled pending events can be cleared individually. The BE
        // stamps cleared_at on the event when the operator clears it.
        canClear: !ev.cleared_at,
        eventId: ev.id,
      }
    case 'cleared':
      return {
        kind: 'cleared',
        at: ev.occurred_at,
        label: t('lease.payment.timeline.event.cleared'),
        amount: formatAmt(ev.amount),
        amountClass: 'text-green-700 font-medium',
        detail: ev.clearance_reference ? t('lease.payment.timeline.event.reference', { ref: ev.clearance_reference }) : undefined,
        actor: null,
        iconClass: 'bg-green-100 text-green-700',
        iconPath: iconCheck,
      }
    case 'reversed':
      return {
        kind: 'reversed',
        at: ev.occurred_at,
        label: t('lease.payment.timeline.event.reversed'),
        detail: ev.reversal_reason || undefined,
        actor: null,
        iconClass: 'bg-red-100 text-red-700',
        iconPath: iconX,
      }
    case 'refunded':
      return {
        kind: 'refunded',
        at: ev.occurred_at,
        label: t('lease.payment.timeline.event.refunded'),
        amount: formatAmt(ev.amount),
        amountClass: 'text-red-700 font-medium',
        detail: ev.reversal_reason || undefined,
        actor: null,
        iconClass: 'bg-red-100 text-red-700',
        iconPath: iconX,
      }
    case 'late_fee_applied':
      return {
        kind: 'late_fee_applied',
        at: ev.occurred_at,
        label: t('lease.payment.timeline.event.late_fee_applied'),
        amount: formatAmt(ev.amount),
        amountClass: 'text-orange-700 font-medium',
        actor: null,
        iconClass: 'bg-orange-100 text-orange-700',
        iconPath: iconPlus,
      }
    default:
      return {
        kind: ev.event_type,
        at: ev.occurred_at,
        label: ev.event_type,
        actor: null,
        iconClass: 'bg-gray-100 text-gray-600',
        iconPath: iconPlus,
      }
  }
}

function chequeDetailForEvent(ev: RentPaymentEvent): string | undefined {
  if (!ev.cheque_bank && !ev.cheque_number) return undefined
  const parts: string[] = []
  if (ev.cheque_bank) parts.push(ev.cheque_bank)
  if (ev.cheque_number) parts.push('#' + ev.cheque_number)
  return parts.join(' ')
}

const timelineEvents = computed<TimelineEvent[]>(() => {
  const p = props.payment
  if (!p) return []

  // Always prepend a "created" event from the row (server log doesn't capture
  // payment creation since the row exists before any transition).
  const created: TimelineEvent = {
    kind: 'created',
    at: p.created_at || new Date().toISOString(),
    label: t('lease.payment.timeline.event.created'),
    amount: t('lease.payment.timeline.event.due_amount', { amount: formatCurrency(p.amount_due?.amount || 0) }),
    actor: (p as any).created_by_name || null,
    iconClass: 'bg-gray-100 text-gray-600',
    iconPath: iconPlus,
  }

  // Prefer server events when available (per-transition audit, multi-payment).
  if (serverEvents.value.length > 0) {
    const mapped = serverEvents.value.map(mapServerEvent)
    return [created, ...mapped].sort((a, b) => new Date(a.at).getTime() - new Date(b.at).getTime())
  }

  // Invoice-mode rows carry their settlement journal in applications[] (there
  // are no per-transition server events for an invoice id). Render one
  // payment-received event per allocation — date, amount, method, reference —
  // so clicking an invoice row shows how it was settled.
  if ((p.applications?.length ?? 0) > 0) {
    const appEvents: TimelineEvent[] = p.applications!.map((a) => ({
      kind: 'applied',
      at: a.received_at || a.recorded_at || p.created_at || new Date().toISOString(),
      label: t('lease.payment.timeline.event.payment_recorded_with_method', { method: formatPaymentMethod(a.method) }),
      amount: formatCurrency(a.amount?.amount || 0),
      amountClass: 'text-green-700 font-medium',
      detail: a.transaction_ref ? t('lease.payment.timeline.event.reference', { ref: a.transaction_ref }) : undefined,
      iconClass: 'bg-green-100 text-green-700',
      iconPath: iconCheck,
    }))
    return [created, ...appEvents].sort((a, b) => new Date(a.at).getTime() - new Date(b.at).getTime())
  }

  // Fallback: derive from row state (older payments or audit-log unavailable).
  // This collapses multi-payment scenarios into single aggregate events —
  // intentional degradation, not a bug.
  const fallback: TimelineEvent[] = [created]

  if (p.clearance_status === 'pending' && (p.pending_amount ?? 0) > 0) {
    fallback.push({
      kind: 'pending',
      at: p.updated_at || p.created_at || new Date().toISOString(),
      label: t('lease.payment.timeline.event.pending_recorded_with_method', { method: formatPaymentMethod(p.pending_payment_method) }),
      amount: formatCurrency(p.pending_amount ?? 0),
      amountClass: 'text-amber-700 font-medium',
      actor: (p as any).updated_by_name || null,
      iconClass: 'bg-amber-100 text-amber-700',
      iconPath: iconClock,
    })
  }
  if (p.cleared_at) {
    fallback.push({
      kind: 'cleared',
      at: p.cleared_at,
      label: t('lease.payment.timeline.event.cleared'),
      amount: formatCurrency(p.amount_paid?.amount || 0),
      amountClass: 'text-green-700 font-medium',
      detail: p.clearance_reference ? t('lease.payment.timeline.event.reference', { ref: p.clearance_reference }) : undefined,
      iconClass: 'bg-green-100 text-green-700',
      iconPath: iconCheck,
    })
  }
  if (p.reversed_at) {
    fallback.push({
      kind: 'reversed',
      at: p.reversed_at,
      label: t('lease.payment.timeline.event.reversed'),
      detail: p.reversal_reason || undefined,
      iconClass: 'bg-red-100 text-red-700',
      iconPath: iconX,
    })
  }
  return fallback.sort((a, b) => new Date(a.at).getTime() - new Date(b.at).getTime())
})
</script>
