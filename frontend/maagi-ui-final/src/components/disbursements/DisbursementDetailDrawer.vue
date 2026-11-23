<script setup lang="ts">
/**
 * DisbursementDetailDrawer — right-side panel showing a single disbursement.
 *
 * Sections:
 *   - Header: payee + status badge + short id
 *   - Amount (large) + method
 *   - Lifecycle timeline (created / signature_requested / deposited / confirmed / validated, plus cancelled/failed when present)
 *   - Destination snapshot
 *   - Linked artefact (when present)
 *   - Notes (when present)
 *   - Action bar (transition menu) — hidden for terminal states
 */
import { computed, watch } from 'vue'
import { useTranslation } from 'i18next-vue'
import { X } from 'lucide-vue-next'
import { useDisbursementsStore } from '@/stores/disbursements'
import type { Disbursement, DisbursementStatus } from '@/services/disbursementApi'
import { formatAmount } from '@/utils/currency'
import DisbursementTransitionMenu from './DisbursementTransitionMenu.vue'

const props = defineProps<{
  modelValue: boolean
  disbursementId: string | null
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'transitioned'): void
}>()

const { t, i18next } = useTranslation()
const store = useDisbursementsStore()

const disbursement = computed<Disbursement | null>(() => store.currentDisbursement)
const loading = computed(() => store.loading)
const error = computed(() => store.error)

watch(
  () => [props.modelValue, props.disbursementId] as const,
  async ([open, id]) => {
    if (open && id) await store.fetchById(id)
  },
  { immediate: true },
)

function close(): void {
  emit('update:modelValue', false)
}

function onTransitioned(): void {
  if (props.disbursementId) void store.fetchById(props.disbursementId)
  emit('transitioned')
}

const payeeTypeLabel = computed(() =>
  disbursement.value
    ? t(`disbursement.payeeType.${disbursement.value.payee_type}`, disbursement.value.payee_type)
    : '',
)

const payeeDisplay = computed(() => {
  const d = disbursement.value
  if (!d) return ''
  const snap = d.payee_snapshot ?? {}
  const name = (snap.name ?? snap.display_name ?? snap.first_name) as string | undefined
  const code = snap.code as string | undefined
  if (name && code) return `${name} • ${code}`
  if (name) return name
  if (code) return code
  return d.payee_id
})

const formattedAmount = computed(() => {
  const d = disbursement.value
  if (!d) return ''
  return formatAmount(d.amount.amount, d.amount.currency || 'XOF')
})

const methodLabel = computed(() =>
  disbursement.value
    ? t(`disbursement.method.${disbursement.value.method}`, disbursement.value.method)
    : '',
)

// Same Vue-template `{{...}}` nesting workaround applied in PaymentCenterPage.
const viaMethodLabel = computed(() =>
  t('paymentCenter.detail.viaMethod', 'via {{method}}', { method: methodLabel.value }),
)

const statusLabel = computed(() =>
  disbursement.value
    ? t(`disbursement.status.${disbursement.value.status}`, disbursement.value.status)
    : '',
)

const statusBadgeClass = computed(() => {
  const map: Record<DisbursementStatus, string> = {
    draft: 'bg-zinc-100 text-zinc-700',
    pending_signature: 'bg-amber-100 text-amber-800',
    deposited: 'bg-blue-100 text-blue-800',
    confirmed: 'bg-violet-100 text-violet-800',
    validated: 'bg-emerald-100 text-emerald-800',
    cancelled: 'bg-zinc-100 text-zinc-600',
    failed: 'bg-rose-100 text-rose-700',
  }
  return disbursement.value ? map[disbursement.value.status] : ''
})

const isTerminalStatus = computed(() => {
  const s = disbursement.value?.status
  return s === 'validated' || s === 'cancelled' || s === 'failed'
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
    { key: 'created',           label: t('paymentCenter.detail.events.created', 'Created'),                       at: d.created_at,             dotClass: 'bg-zinc-400' },
    { key: 'pending_signature', label: t('paymentCenter.detail.events.signatureRequested', 'Signature requested'), at: d.signature_requested_at, dotClass: 'bg-amber-500' },
    { key: 'deposited',         label: t('paymentCenter.detail.events.deposited', 'Deposited'),                   at: d.deposited_at,           dotClass: 'bg-blue-500' },
    { key: 'confirmed',         label: t('paymentCenter.detail.events.confirmed', 'Confirmed'),                   at: d.confirmed_at,           dotClass: 'bg-violet-500' },
    { key: 'validated',         label: t('paymentCenter.detail.events.validated', 'Validated'),                   at: d.validated_at,           dotClass: 'bg-emerald-500' },
  ]
  if (d.cancelled_at) events.push({ key: 'cancelled', label: t('paymentCenter.detail.events.cancelled', 'Cancelled'), at: d.cancelled_at, dotClass: 'bg-zinc-500' })
  if (d.failed_at) events.push({ key: 'failed', label: t('paymentCenter.detail.events.failed', 'Failed'), at: d.failed_at, dotClass: 'bg-rose-500' })
  return events
})

const destinationLines = computed<string[]>(() => {
  const d = disbursement.value
  if (!d?.destination_snapshot) return []
  const snap = d.destination_snapshot
  const lines: string[] = []
  const label = (snap.label ?? snap.display_label ?? snap.name) as string | undefined
  if (label) lines.push(label)
  const details = (snap.details ?? {}) as Record<string, unknown>
  for (const key of ['bank_name', 'account_number', 'iban', 'provider', 'phone', 'pickup_location', 'payable_to'] as const) {
    const v = details[key]
    if (typeof v === 'string' && v.length > 0) lines.push(`${key.replace('_', ' ')}: ${v}`)
  }
  return lines
})

function shortId(id: string): string {
  return id.length > 12 ? `${id.slice(0, 8)}…` : id
}

function formatTimestamp(iso: string | null): string {
  if (!iso) return ''
  try {
    return new Intl.DateTimeFormat(i18next.language || 'en', {
      dateStyle: 'medium',
      timeStyle: 'short',
    }).format(new Date(iso))
  } catch {
    return iso
  }
}
</script>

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
      <div v-if="modelValue" class="fixed inset-0 z-[60] bg-black/40" @click="close" />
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
        class="fixed inset-y-0 right-0 z-[70] w-full max-w-xl overflow-y-auto border-l border-border bg-card shadow-2xl"
        role="dialog"
        aria-modal="true"
        :aria-label="t('paymentCenter.detail.ariaLabel', 'Disbursement detail')"
        @keydown.esc="close"
      >
        <!-- Header -->
        <header
          class="sticky top-0 z-10 flex items-start justify-between gap-3 border-b border-border bg-card px-6 py-4"
        >
          <div class="min-w-0 flex-1">
            <p class="text-xs uppercase tracking-wide text-muted-foreground">{{ payeeTypeLabel }}</p>
            <h2 class="truncate text-lg font-semibold text-foreground">{{ payeeDisplay }}</h2>
            <p v-if="disbursement" class="mt-1 inline-flex items-center gap-2">
              <span
                class="inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium"
                :class="statusBadgeClass"
              >
                {{ statusLabel }}
              </span>
              <span class="text-xs text-muted-foreground font-mono">
                {{ t('paymentCenter.detail.idLabel', 'ID') }}: {{ shortId(disbursement.id) }}
              </span>
            </p>
          </div>
          <button
            type="button"
            class="rounded-md p-1.5 text-muted-foreground hover:bg-muted/40 hover:text-foreground focus:outline-none focus:ring-2 focus:ring-ring"
            :aria-label="t('paymentCenter.detail.close', 'Close')"
            @click="close"
          >
            <X class="h-5 w-5" />
          </button>
        </header>

        <!-- Loading -->
        <div v-if="loading && !disbursement" class="flex items-center justify-center py-16 text-sm text-muted-foreground">
          {{ t('paymentCenter.detail.loading', 'Loading…') }}
        </div>

        <!-- Error -->
        <div
          v-else-if="error && !disbursement"
          class="m-6 rounded-md border border-rose-200 bg-rose-50 p-4 text-sm text-rose-700"
        >
          {{ t(`disbursement.errors.${error}`, error) }}
        </div>

        <!-- Content -->
        <div v-else-if="disbursement" class="space-y-6 px-6 py-6">
          <!-- Amount -->
          <section>
            <p class="text-xs uppercase tracking-wide text-muted-foreground">
              {{ t('paymentCenter.detail.amount', 'Amount') }}
            </p>
            <p class="mt-1 text-3xl font-semibold text-foreground tabular-nums">{{ formattedAmount }}</p>
            <p class="mt-1 text-sm text-muted-foreground">{{ viaMethodLabel }}</p>
          </section>

          <!-- Lifecycle timeline -->
          <section>
            <h3 class="mb-3 text-sm font-semibold text-foreground">
              {{ t('paymentCenter.detail.timeline', 'Timeline') }}
            </h3>
            <ol class="space-y-3 border-l-2 border-border pl-4">
              <li v-for="event in timelineEvents" :key="event.key" class="relative">
                <span
                  class="absolute -left-[1.4rem] mt-1 inline-block h-3 w-3 rounded-full border-2 border-card"
                  :class="event.dotClass"
                />
                <div class="flex items-baseline justify-between gap-3">
                  <p class="text-sm font-medium text-foreground">{{ event.label }}</p>
                  <time v-if="event.at" class="shrink-0 text-xs text-muted-foreground">
                    {{ formatTimestamp(event.at) }}
                  </time>
                  <span v-else class="shrink-0 text-xs italic text-muted-foreground">
                    {{ t('paymentCenter.detail.pending', 'Pending') }}
                  </span>
                </div>
              </li>
            </ol>
            <p
              v-if="disbursement.failure_reason"
              class="mt-3 rounded-md bg-rose-50 p-3 text-xs text-rose-700"
            >
              {{ t('paymentCenter.detail.failureReasonLabel', 'Failure reason') }}:
              {{ disbursement.failure_reason }}
            </p>
            <p
              v-if="disbursement.cancellation_reason"
              class="mt-3 rounded-md bg-muted/40 p-3 text-xs text-muted-foreground"
            >
              {{ t('paymentCenter.detail.cancelReasonLabel', 'Cancellation reason') }}:
              {{ disbursement.cancellation_reason }}
            </p>
          </section>

          <!-- Destination -->
          <section>
            <h3 class="mb-2 text-sm font-semibold text-foreground">
              {{ t('paymentCenter.detail.destination', 'Destination') }}
            </h3>
            <div
              v-if="destinationLines.length > 0"
              class="rounded-md border border-border bg-muted/30 p-3 text-sm text-foreground space-y-1"
            >
              <p v-for="(line, i) in destinationLines" :key="i">{{ line }}</p>
            </div>
            <p v-else class="text-sm italic text-muted-foreground">
              {{ t('paymentCenter.detail.noDestination', 'No destination snapshot') }}
            </p>
          </section>

          <!-- Linked artefact -->
          <section v-if="disbursement.linked_artefact_id">
            <h3 class="mb-2 text-sm font-semibold text-foreground">
              {{ t('paymentCenter.detail.source', 'Source') }}
            </h3>
            <dl class="grid grid-cols-3 gap-x-3 gap-y-1 text-sm">
              <dt class="col-span-1 text-muted-foreground">
                {{ t('paymentCenter.detail.linkedArtefact', 'Linked artefact') }}
              </dt>
              <dd class="col-span-2 font-mono text-xs text-foreground">
                {{ disbursement.linked_artefact_type }} / {{ shortId(disbursement.linked_artefact_id) }}
              </dd>
            </dl>
          </section>

          <!-- Notes -->
          <section v-if="disbursement.notes">
            <h3 class="mb-2 text-sm font-semibold text-foreground">
              {{ t('paymentCenter.detail.notes', 'Notes') }}
            </h3>
            <p
              class="whitespace-pre-wrap rounded-md border border-border bg-muted/30 p-3 text-sm text-foreground"
            >
              {{ disbursement.notes }}
            </p>
          </section>

          <!-- Actions — inline buttons (no kebab) since the drawer has room
               for clear, labelled CTAs. -->
          <section v-if="!isTerminalStatus" class="border-t border-border pt-4">
            <h3 class="mb-3 text-sm font-semibold text-foreground">
              {{ t('paymentCenter.detail.actions', 'Actions') }}
            </h3>
            <DisbursementTransitionMenu
              :disbursement="disbursement"
              variant="inline"
              @transitioned="onTransitioned"
            />
          </section>
        </div>
      </aside>
    </Transition>
  </Teleport>
</template>
