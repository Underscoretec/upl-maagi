<template>
  <aside
    class="rounded-lg border border-slate-200 bg-white p-5 lg:sticky lg:top-4 lg:self-start"
    aria-live="polite"
    data-testid="create-lease-panel"
  >
    <!-- ── Prospect flow: live proforma ─────────────────────────────── -->
    <template v-if="mode === 'prospect'">
      <div class="flex items-center gap-3">
        <span class="rounded-lg bg-blue-50 p-2.5 text-blue-600"><FormIcon name="document" size="h-7 w-7" /></span>
        <div class="min-w-0">
          <h3 class="text-[20px] font-bold leading-tight text-slate-900">{{ t('leases.createForm.panel.proformaPreview') }}</h3>
          <p class="truncate font-mono text-[10.5px] text-gray-400">
            {{ docNumber || t('leases.createForm.panel.docNumberPlaceholder') }}
          </p>
        </div>
        <span
          class="ml-auto whitespace-nowrap rounded-md px-3 py-1 text-[13px] font-semibold"
          :class="statusClass"
          data-testid="proforma-status"
        >
          {{ t(`leases.createForm.panel.status.${status}`) }}
        </span>
      </div>

      <div class="mt-4 flex flex-wrap gap-2 text-[13px] font-semibold text-slate-800">
        <span class="flex items-center gap-1.5 rounded-md border border-slate-200 px-3 py-1.5 shadow-sm" data-testid="chip-type">
          <FormIcon :name="leaseType === 'commercial' ? 'building' : 'home'" size="h-4 w-4" />
          {{ t(`leases.createForm.${leaseType}`) }}
        </span>
        <span class="rounded-md border border-slate-200 px-3 py-1.5 tabular-nums shadow-sm" data-testid="chip-rent">
          {{ t('leases.createForm.panel.rentChip', { amount: money(rent) }) }}
        </span>
      </div>

      <p
        v-if="status === 'draft'"
        class="mt-3 text-[11.5px] text-slate-500"
        data-testid="proforma-validity"
      >
        {{ t('leases.createForm.panel.validity', { n: validityDays }) }}
      </p>
      <div
        v-else-if="status === 'issued' && validUntil"
        class="mt-3 rounded-lg border border-gray-200 bg-gray-50 px-3 py-2 text-xs text-gray-600"
        data-testid="proforma-validity"
      >
        <div class="flex items-center justify-between gap-2">
          <span>
            {{ t('leases.createForm.panel.validUntil') }}
            <strong class="text-gray-900">{{ calendar(validUntil) }}</strong>
          </span>
          <button
            v-if="!extending"
            type="button"
            class="font-semibold text-blue-700 hover:underline focus:outline-none focus-visible:ring-2 focus-visible:ring-blue-500"
            data-testid="extend-open"
            @click="openExtend"
          >
            {{ t('leases.createForm.panel.extend') }}
          </button>
        </div>
        <p v-if="extendedFrom" class="mt-1 text-[11px] text-gray-500" data-testid="extend-note">
          {{
            t('leases.createForm.panel.extended', {
              from: calendar(extendedFrom),
              reason: extendReason || '–',
            })
          }}
        </p>
        <div v-if="extending" class="mt-2 space-y-2" data-testid="extend-form">
          <input
            v-model="extendDate"
            type="date"
            :min="extendMin"
            class="block w-full rounded-md border border-gray-300 px-2 py-1.5 text-xs"
            :aria-label="t('leases.createForm.panel.extendTo')"
            data-testid="extend-date"
          />
          <input
            v-model="extendReasonInput"
            type="text"
            class="block w-full rounded-md border border-gray-300 px-2 py-1.5 text-xs"
            :placeholder="t('leases.createForm.panel.extendReason')"
            data-testid="extend-reason"
          />
          <div class="flex justify-end gap-2">
            <button
              type="button"
              class="rounded-md border border-gray-300 bg-white px-2.5 py-1 text-xs font-semibold text-gray-600"
              @click="cancelExtend"
            >
              {{ t('common.cancel') }}
            </button>
            <button
              type="button"
              :disabled="!extendDate || busy"
              class="rounded-md bg-blue-600 px-2.5 py-1 text-xs font-semibold text-white disabled:opacity-50"
              data-testid="extend-save"
              @click="saveExtend"
            >
              {{ t('common.save') }}
            </button>
          </div>
        </div>
      </div>
      <slot name="proforma-actions" />

      <div v-if="rent <= 0 && !snapshot" class="py-4 text-xs text-gray-500">
        {{ t('leases.createForm.panel.enterRent') }}
      </div>
      <div
        v-else-if="previewFailed && !snapshot"
        class="mt-3 rounded-md bg-red-50 p-2 text-xs text-red-700"
        role="alert"
      >
        {{ t('leases.createForm.panel.previewError') }}
      </div>
      <template v-else>
        <p v-if="previewLoading && !preview" class="py-2 text-xs text-gray-400">
          {{ t('leases.createForm.panel.computing') }}
        </p>
        <div class="mt-3 overflow-hidden rounded-lg border border-gray-200">
          <div
            class="grid grid-cols-[minmax(0,1fr)_auto] gap-x-3 bg-gray-50 px-3 py-1.5 text-[10.5px] font-semibold uppercase tracking-wide text-gray-500"
          >
            <span>{{ t('leases.createForm.panel.designation') }}</span>
            <span class="text-right">{{ t('leases.createForm.panel.amount') }}</span>
          </div>
          <ul
            class="divide-y divide-gray-100"
            :class="{ 'opacity-60': previewLoading }"
            data-testid="proforma-lines"
          >
            <li
              v-for="row in lineRows"
              :key="row.key"
              class="flex items-start gap-2.5 px-3 py-2"
              data-testid="proforma-line"
            >
              <span class="mt-0.5 text-gray-500"><FormIcon :name="row.icon" size="h-4 w-4" /></span>
              <span class="min-w-0 flex-1">
                <span class="block text-[12.5px] font-semibold text-gray-800">{{ row.label }}</span>
                <span v-if="row.subtitle" class="block text-[11px] italic text-gray-500">
                  {{ row.subtitle }}
                </span>
              </span>
              <span
                class="whitespace-nowrap text-[12.5px] font-semibold tabular-nums"
                :class="
                  row.amount == null
                    ? 'font-normal italic text-gray-500'
                    : row.amount < 0
                      ? 'text-amber-700'
                      : 'text-gray-900'
                "
                :data-testid="row.waived ? 'line-waived' : undefined"
              >
                {{ row.amount == null ? row.amountText : money(row.amount) }}
              </span>
            </li>
          </ul>
          <div class="flex items-center justify-between gap-3 bg-blue-50 px-3 py-3">
            <span class="text-sm font-bold text-gray-900">{{ t('leases.createForm.panel.totalDue') }}</span>
            <span class="text-xl font-extrabold tabular-nums text-blue-700" data-testid="proforma-total">
              {{ money(minorToWhole(totalMinor)) }}
            </span>
          </div>
        </div>
      </template>

      <!-- Payment timeline -->
      <div v-if="rent > 0" class="mt-4 rounded-lg border border-gray-200 p-3" data-testid="timeline">
        <p class="mb-2 flex items-center gap-1.5 text-sm font-bold text-gray-900">
          <span class="text-blue-600"><FormIcon name="calendar" size="h-4 w-4" /></span>
          {{ t('leases.createForm.panel.paymentTimeline') }}
        </p>
        <ol class="ml-1.5 space-y-3 border-l-2 border-blue-100 pl-4">
          <li class="relative" data-testid="timeline-signature">
            <span class="absolute -left-[1.4rem] top-1 h-3 w-3 rounded-full border-2 border-blue-600 bg-blue-600"></span>
            <div class="flex items-baseline justify-between gap-2">
              <p class="text-xs font-bold text-gray-900">{{ t('leases.createForm.panel.atSignature') }}</p>
              <p v-if="startDate" class="text-[11px] tabular-nums text-gray-500">
                {{ t('leases.createForm.panel.effectiveOn', { date: date(startDate) }) }}
              </p>
            </div>
            <p class="text-sm font-bold tabular-nums text-blue-700">{{ money(minorToWhole(totalMinor)) }}</p>
            <p v-if="compositionText" class="text-[11px] leading-snug text-gray-500">{{ compositionText }}</p>
          </li>
          <li class="relative" data-testid="timeline-recurring">
            <span class="absolute -left-[1.4rem] top-1 h-3 w-3 rounded-full border-2 border-blue-600 bg-white"></span>
            <div class="flex items-baseline justify-between gap-2">
              <p class="text-xs font-bold text-gray-900">{{ t('leases.createForm.panel.recurring') }}</p>
              <p class="text-sm font-bold tabular-nums text-gray-900">{{ money(billedPerPeriod) }}</p>
            </div>
            <p class="text-[11px] text-gray-500">{{ cadenceText }}</p>
            <p v-if="nextPaymentDate" class="mt-0.5 flex items-center gap-1 text-[11px] text-gray-600">
              <FormIcon name="calendar" size="h-3.5 w-3.5" />
              {{ t('leases.createForm.panel.nextPayment', { date: date(nextPaymentDate) }) }}
            </p>
          </li>
        </ol>
        <p
          v-if="graceDays != null"
          class="mt-3 flex items-start gap-2 rounded-lg bg-blue-50 px-3 py-2 text-[11.5px] text-blue-900"
          data-testid="grace-note"
        >
          <span class="mt-0.5 text-blue-600"><FormIcon name="info" size="h-4 w-4" /></span>
          {{ t('leases.createForm.panel.graceNote', { n: graceDays }, graceDays) }}
        </p>
      </div>
    </template>

    <!-- ── Direct flow: lease summary ───────────────────────────────── -->
    <template v-else>
      <div class="flex items-center gap-3">
        <span class="rounded-lg bg-blue-50 p-2 text-blue-600"><FormIcon name="document" /></span>
        <h3 class="text-base font-bold text-gray-900">{{ t('leases.createForm.panel.leaseSummary') }}</h3>
      </div>
      <dl class="mt-3 divide-y divide-gray-100 text-[12.5px]" data-testid="lease-summary">
        <div class="flex justify-between gap-3 py-1.5">
          <dt class="text-gray-600">{{ t('leases.createForm.panel.rent') }}</dt>
          <dd class="font-semibold tabular-nums">{{ money(rent) }}</dd>
        </div>
        <div class="flex justify-between gap-3 py-1.5">
          <dt class="text-gray-600">{{ t('leases.createForm.panel.chargesAndFees') }}</dt>
          <dd class="font-semibold tabular-nums">{{ money(recurringTotal + serviceCharges) }}</dd>
        </div>
        <div class="flex justify-between gap-3 py-1.5">
          <dt class="text-gray-600">{{ t('leases.createForm.panel.commission') }}</dt>
          <dd class="font-semibold tabular-nums">
            {{ commissionAmount == null ? '–' : money(commissionAmount) }}
          </dd>
        </div>
        <div class="flex justify-between gap-3 py-1.5">
          <dt class="text-gray-600">
            {{ t('leases.createForm.panel.billed') }}
            <span class="text-[10.5px] text-gray-400">{{ frequencyLabel }}</span>
          </dt>
          <dd class="font-bold tabular-nums">{{ money(billedPerPeriod) }}</dd>
        </div>
      </dl>
      <div class="mt-4" data-testid="timeline">
        <p class="mb-2 text-[11px] font-bold uppercase tracking-wide text-gray-400">
          {{ t('leases.createForm.panel.timeline') }}
        </p>
        <ol class="ml-1 space-y-3 border-l-2 border-gray-100 pl-4">
          <li v-for="(item, i) in timeline" :key="item.key" class="relative">
            <span
              class="absolute -left-[1.4rem] top-0.5 h-3 w-3 rounded-full border-2 bg-white"
              :class="i === timeline.length - 1 ? 'border-green-600 bg-green-600' : 'border-blue-600'"
            ></span>
            <p class="text-xs font-semibold tabular-nums text-gray-900">
              {{ item.date ? date(item.date) : t('leases.createForm.panel.atSignature') }}
            </p>
            <p class="text-[11px] text-gray-600">
              {{ t(`leases.createForm.panel.timelineItems.direct.${item.key}.title`) }}
            </p>
            <p class="text-[10.5px] text-gray-400">
              {{ t(`leases.createForm.panel.timelineItems.direct.${item.key}.detail`) }}
            </p>
          </li>
        </ol>
      </div>
    </template>

    <!-- ── Withdraw (the prospect declined) ─────────────────────────── -->
    <div v-if="mode === 'prospect' && canWithdraw" class="mt-2" data-testid="withdraw">
      <button
        v-if="!confirmingWithdraw"
        type="button"
        class="text-[12px] font-semibold text-red-700 hover:underline focus:outline-none focus-visible:ring-2 focus-visible:ring-red-500"
        data-testid="withdraw-open"
        @click="confirmingWithdraw = true"
      >
        {{ t('leases.createForm.panel.withdraw.open') }}
      </button>
      <div v-else class="rounded-lg border border-red-200 bg-red-50 p-3" role="alertdialog" aria-labelledby="withdraw-title">
        <p id="withdraw-title" class="text-[12px] font-bold text-red-800">{{ t('leases.createForm.panel.withdraw.title', { v: version }) }}</p>
        <p class="mt-1 text-[11.5px] leading-snug text-red-900">{{ t('leases.createForm.panel.withdraw.body') }}</p>
        <div class="mt-2 flex justify-end gap-2">
          <button
            type="button"
            class="rounded-md border border-slate-300 bg-white px-3 py-1 text-[12px] font-semibold text-slate-700 hover:bg-slate-50"
            @click="confirmingWithdraw = false"
          >
            {{ t('leases.createForm.panel.withdraw.keep') }}
          </button>
          <button
            type="button"
            class="rounded-md bg-red-600 px-3 py-1 text-[12px] font-semibold text-white hover:bg-red-700"
            data-testid="withdraw-confirm"
            @click="onWithdraw"
          >
            {{ t('leases.createForm.panel.withdraw.confirm') }}
          </button>
        </div>
      </div>
    </div>

    <!-- ── Approval ─────────────────────────────────────────────────── -->
    <div
      v-if="mode === 'prospect' && (status === 'agreed' || status === 'pending')"
      class="mt-4 rounded-lg border p-3"
      :class="status === 'agreed' ? 'border-green-200 bg-green-50' : 'border-amber-300 bg-amber-50'"
      data-testid="approval-box"
    >
      <p class="text-xs font-bold" :class="status === 'agreed' ? 'text-green-800' : 'text-amber-800'">
        {{ status === 'agreed' ? t('leases.createForm.panel.status.agreed') : t('leases.createForm.panel.status.pending') }}
      </p>
      <p class="mt-1 text-[11px] leading-snug text-gray-600">
        {{ status === 'agreed' ? t('leases.createForm.panel.agreedBody') : t('leases.createForm.panel.pendingBody') }}
      </p>
      <ul v-if="approvalItems.length" class="mt-2 space-y-0.5 text-[11.5px] text-gray-700" data-testid="approval-diff">
        <li v-for="(d, i) in approvalItems" :key="i">&bull; {{ d.text }}</li>
      </ul>
      <RouterLink
        v-if="status === 'pending' && approvalLink"
        :to="approvalLink"
        class="mt-2 inline-block text-xs font-semibold text-blue-700 hover:underline"
        data-testid="approval-link"
      >
        {{ t('leases.createForm.panel.openApproval') }}
      </RouterLink>
    </div>
    <div
      v-else
      class="mt-4 rounded-lg border p-3"
      :class="approvalRequired ? 'border-amber-300 bg-amber-50' : 'border-green-200 bg-green-50'"
      data-testid="approval-box"
      :data-source="serverApproval ? 'server' : 'client'"
    >
      <p
        class="flex items-center gap-1.5 text-xs font-bold"
        :class="approvalRequired ? 'text-amber-800' : 'text-green-800'"
      >
        <span aria-hidden="true">{{ approvalRequired ? '!' : '&#10003;' }}</span>
        {{ approvalRequired ? t('leases.createForm.approval.required') : t('leases.createForm.approval.matchesDefaults') }}
      </p>
      <p class="mt-1 text-[11px] leading-snug text-gray-600">
        {{
          approvalRequired
            ? t('leases.createForm.approval.requiredBody', { count: approvalItems.length }, approvalItems.length)
            : t(`leases.createForm.approval.okBody.${mode}`)
        }}
      </p>
      <ul v-if="approvalRequired" class="mt-2 space-y-0.5 text-[11.5px] text-gray-700" data-testid="approval-diff">
        <li v-for="(d, i) in approvalItems" :key="i">&bull; {{ d.text }}</li>
      </ul>
      <div v-if="showJustification" class="mt-2">
        <label class="sr-only" for="proforma-justification">
          {{ t('leases.createForm.panel.justification') }}
        </label>
        <textarea
          id="proforma-justification"
          :value="justification"
          rows="3"
          class="block w-full rounded-md border px-2 py-1.5 text-xs"
          :class="justificationError ? 'border-red-400' : 'border-amber-300'"
          :placeholder="t('leases.createForm.panel.justification')"
          :aria-invalid="justificationError ? 'true' : undefined"
          data-testid="justification"
          @input="onJustificationInput"
        ></textarea>
        <p v-if="justificationError" class="mt-1 text-[11px] text-red-700" role="alert">
          {{ t('leases.createForm.panel.justificationRequired') }}
        </p>
      </div>
    </div>

    <!-- ── Versions ─────────────────────────────────────────────────── -->
    <div v-if="mode === 'prospect' && versions.length" class="mt-4" data-testid="versions">
      <p class="mb-1.5 text-[11px] font-bold uppercase tracking-wide text-gray-400">
        {{ t('leases.createForm.panel.versions') }}
      </p>
      <ul class="divide-y divide-gray-100 text-xs">
        <li
          v-for="v in versions"
          :key="v.id"
          class="flex items-baseline gap-2 py-1.5"
          :class="v.current ? 'font-semibold text-gray-900' : 'text-gray-500'"
          data-testid="version-row"
        >
          <span class="font-mono">v{{ v.version }}</span>
          <span class="min-w-0 flex-1">
            {{ t(`leases.createForm.panel.versionStatus.${v.status}`) }}
            <span v-if="v.note" class="text-gray-500"> &middot; {{ v.note }}</span>
          </span>
          <span class="whitespace-nowrap tabular-nums">
            {{ v.totalMinor == null ? '–' : money(minorToWhole(v.totalMinor)) }}
          </span>
        </li>
      </ul>
    </div>

    <p class="mt-3 text-[10.5px] leading-relaxed text-gray-400">
      {{ t(`leases.createForm.panel.note.${mode}`) }}
    </p>
  </aside>
</template>

<script setup lang="ts">
import { RouterLink, type RouteLocationRaw } from 'vue-router'
import { useFeeLineLabel } from '../../composables/feeLineLabel'
import { formatFormMoney } from './formMoney'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { FirstInvoicePreview } from '@/services/configApi'
import type {
  ProformaApprovalEvaluation,
  ProformaSnapshot,
  ProformaStatus as WireStatus,
} from '@/services/proformaApi'
import { fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import type {
  CreateLeaseMode,
  CreateLeaseType,
  TimelineItem,
} from '../../composables/createLeaseTerms'
import type { ApprovalHint } from '../../composables/useCreateLeaseApproval'
import FormIcon, { type FormIconName } from './FormIcon.vue'

export type ProformaStatus = 'draft' | 'issued' | 'pending' | 'agreed' | 'created'

export interface ProformaVersionRow {
  id: string
  version: number
  status: WireStatus
  totalMinor: number | null
  note: string
  current: boolean
}

interface RecurringRow {
  key: string
  label: string
  /** Signed monthly amount in whole currency units (discounts are negative). */
  amount: number
}

interface LineRow {
  key: string
  icon: FormIconName
  label: string
  subtitle: string
  /** Whole currency units; null = no amount to show (see amountText). */
  amount: number | null
  amountText: string
  waived?: boolean
}

const props = withDefaults(
  defineProps<{
    mode: CreateLeaseMode
    currency: string
    rent: number
    leaseType?: CreateLeaseType
    startDate?: string
    /** Advance rent months of the form: 0 is shown as "Waived" on the first invoice. */
    advanceMonths?: number
    graceDays?: number | null
    recurringRows: RecurringRow[]
    serviceCharges?: number
    commissionAmount?: number | null
    frequencyLabel?: string
    /** e.g. "in advance" / "in arrears", appended to the cadence. */
    basisLabel?: string
    billedPerPeriod?: number
    timeline: TimelineItem[]
    hint: ApprovalHint
    /** Server approval evaluation of the saved draft; null = fall back to the client hint. */
    serverApproval?: ProformaApprovalEvaluation | null
    preview?: FirstInvoicePreview | null
    previewLoading?: boolean
    previewFailed?: boolean
    status?: ProformaStatus
    docNumber?: string | null
    /** Current proforma version number. */
    version?: number
    validUntil?: string | null
    extendedFrom?: string | null
    extendReason?: string
    /** Issued figures of a locked version; replace the live preview when present. */
    snapshot?: ProformaSnapshot | null
    versions?: ProformaVersionRow[]
    showJustification?: boolean
    /** Agency proforma validity in days (also the idle time after which an unsent draft lapses). */
    validityDays?: number
    /** Route to the agency-owner approval screen while the version is pending. */
    approvalLink?: RouteLocationRaw | null
    justification?: string
    justificationError?: boolean
    busy?: boolean
  }>(),
  {
    version: 1,
    validityDays: 15,
    leaseType: 'residential',
    startDate: '',
    advanceMonths: 1,
    graceDays: null,
    serviceCharges: 0,
    commissionAmount: null,
    frequencyLabel: '',
    basisLabel: '',
    billedPerPeriod: 0,
    serverApproval: null,
    preview: null,
    previewLoading: false,
    previewFailed: false,
    status: 'draft',
    docNumber: null,
    validUntil: null,
    extendedFrom: null,
    extendReason: '',
    snapshot: null,
    versions: () => [],
    showJustification: false,
    justification: '',
    justificationError: false,
    busy: false,
  },
)

const emit = defineEmits<{
  (e: 'extend', payload: { date: string; reason: string }): void
  (e: 'withdraw'): void
  (e: 'update:justification', value: string): void
}>()

const { t, locale } = useI18n()

interface PanelLine {
  code: string
  description: string
  kind?: string
  quantity: number
  unitPriceMinor?: number
  totalMinor: number
  translations?: Record<string, string>
}

const lines = computed<PanelLine[]>(() => {
  if (props.snapshot) {
    return (props.snapshot.lines ?? []).map((l) => ({
      code: l.code,
      description: l.description,
      kind: l.kind,
      quantity: l.quantity,
      unitPriceMinor: l.unit_price_minor,
      totalMinor: l.total_minor,
      translations: l.translations,
    }))
  }
  return props.preview?.lines ?? []
})
const totalMinor = computed(() => props.snapshot?.total_minor ?? props.preview?.totalMinor ?? 0)

function minorToWhole(minor: number): number {
  return fromMinorUnits(minor, props.currency)
}
function money(amount: number): string {
  return formatFormMoney(amount, String(locale.value), props.currency)
}
function date(iso: string): string {
  return formatCalendarDate(`${iso}T00:00:00Z`)
}
function calendar(iso: string): string {
  return formatCalendarDate(iso)
}
const round = (n: number) => Number(n.toFixed(2))

function iconOf(l: PanelLine): FormIconName {
  if (l.code.startsWith('prepaid_rent')) return 'calendar'
  if (l.code === 'security_deposit') return 'shield'
  if (l.code === 'recurring_fees') return 'coins'
  if (l.code === 'key_money') return 'key'
  if (l.code === 'stamp_duty') return 'tag'
  if (/^(registration|legalization)/.test(l.code)) return 'bank'
  if (/percent/.test(feeKind(l.code))) return 'percent'
  return 'document'
}
function feeKind(code: string): string {
  return props.preview?.feeRules?.find((r) => r.code === code)?.kind ?? ''
}

/** Muted line under the label that explains how the amount was computed. */
function subtitleOf(l: PanelLine): string {
  const q = round(l.quantity || 0)
  if (l.code.startsWith('prepaid_rent')) return t('leases.createForm.panel.lines.advance', { n: q }, q)
  if (l.code === 'security_deposit') return t('leases.createForm.panel.lines.deposit', { n: q }, q)
  if (l.code === 'key_money') return t('leases.createForm.panel.lines.keyMoney')
  // Registration duty is set by law, not a multiple of rent: name the rule instead of a ratio.
  if (l.code === 'registration_fee_fixed') return t('leases.createForm.panel.lines.registrationFixed')
  if (l.code === 'registration_fee') return t('leases.createForm.panel.lines.registrationProportional')
  if (l.code === 'legalization_fee') return t('leases.createForm.panel.lines.legalization')
  if (l.code === 'recurring_fees')
    return t('leases.createForm.panel.lines.charges', { n: q }, q)
  if (l.code === 'stamp_duty' || (l.kind === 'fee' && q > 1 && l.unitPriceMinor)) {
    return t('leases.createForm.panel.lines.perUnit', {
      n: q,
      price: money(minorToWhole(l.unitPriceMinor ?? 0)),
    })
  }
  if (l.code.startsWith('custom_fee')) {
    return t(
      l.totalMinor < 0 ? 'leases.createForm.fees.discount' : 'leases.createForm.fees.fee',
    )
  }
  const kind = feeKind(l.code)
  if (props.rent > 0 && l.totalMinor > 0 && kind.startsWith('percent')) {
    const ratio = minorToWhole(l.totalMinor) / props.rent
    return kind === 'percent_of_monthly_rent'
      ? t('leases.createForm.panel.lines.percentOfRent', { p: round(ratio * 100) })
      : t('leases.createForm.panel.lines.multipleOfRent', { x: round(ratio) })
  }
  return ''
}

const feeLineLabel = useFeeLineLabel()
const lineLabel = (l: PanelLine) => feeLineLabel(l.code, l.description, l.translations)

const lineRows = computed<LineRow[]>(() => {
  const rows: LineRow[] = lines.value.map((l, i) => {
    const byRules = l.totalMinor === 0 && /^(registration|legalization)/.test(l.code)
    return {
      key: `${l.code}-${i}`,
      icon: iconOf(l),
      label: lineLabel(l),
      subtitle: byRules ? '' : subtitleOf(l),
      amount: byRules ? null : minorToWhole(l.totalMinor),
      amountText: t('leases.createForm.panel.calculatedByRules'),
    }
  })
  // A waived advance has no server line: say so explicitly (live preview only).
  if (!props.snapshot && props.advanceMonths === 0 && props.rent > 0) {
    const waived: LineRow = {
      key: 'advance-waived',
      icon: 'calendar',
      label: t('leases.createForm.panel.lines.advanceWaivedLabel'),
      subtitle: t('leases.createForm.panel.lines.advanceWaivedHint'),
      amount: null,
      amountText: t('leases.createForm.waived'),
      waived: true,
    }
    const at = rows.findIndex((r) => r.key.startsWith('security_deposit'))
    rows.splice(at >= 0 ? at + 1 : 0, 0, waived)
  }
  return rows
})

const compositionText = computed(() =>
  lines.value
    .filter((l) => l.totalMinor !== 0)
    .map((l) => lineLabel(l))
    .join(' + '),
)
const nextPaymentDate = computed(() => props.timeline.find((i) => i.key === 'firstRent')?.date ?? '')
const cadenceText = computed(() =>
  [props.frequencyLabel, props.basisLabel].filter(Boolean).join(' · '),
)

// ── Approval: the server's evaluation when there is one, else the client hint ──
const approvalRequired = computed(() =>
  props.serverApproval ? props.serverApproval.required : props.hint.required,
)
const approvalItems = computed<{ text: string }[]>(() => {
  if (props.serverApproval) {
    return (props.serverApproval.diff ?? []).map((d) => {
      const label = d.label || d.code
      if (d.detail) return { text: `${label}: ${d.detail}` }
      const fmt = (v: number | null | undefined) => (v == null ? '–' : money(minorToWhole(v)))
      return { text: `${label}: ${fmt(d.default)} → ${fmt(d.proposed)}` }
    })
  }
  return props.hint.differences.map((d) => ({
    text:
      t(`leases.createForm.approval.differences.${d.key}`) + (d.label ? ` (${d.label})` : ''),
  }))
})

const extending = ref(false)
// Withdraw: offered once the proforma was sent (issued / awaiting approval / agreed), after a confirmation.
const canWithdraw = computed(() => props.status === 'issued' || props.status === 'pending' || props.status === 'agreed')
const confirmingWithdraw = ref(false)
function onWithdraw() {
  confirmingWithdraw.value = false
  emit('withdraw')
}
const extendDate = ref('')
const extendReasonInput = ref('')
const extendMin = computed(() => new Date(Date.now() + 86_400_000).toISOString().slice(0, 10))

function openExtend() {
  const base = props.validUntil ? new Date(props.validUntil).getTime() : Date.now()
  extendDate.value = new Date(base + 7 * 86_400_000).toISOString().slice(0, 10)
  extendReasonInput.value = ''
  extending.value = true
}
function cancelExtend() {
  extending.value = false
}
function saveExtend() {
  emit('extend', { date: extendDate.value, reason: extendReasonInput.value })
  extending.value = false
}
function onJustificationInput(event: Event) {
  emit('update:justification', (event.target as HTMLTextAreaElement).value)
}
const recurringTotal = computed(() => props.recurringRows.reduce((s, r) => s + r.amount, 0))

const statusClass = computed(
  () =>
    ({
      draft: 'bg-blue-50 text-blue-700',
      issued: 'bg-blue-100 text-blue-800',
      pending: 'bg-amber-50 text-amber-700',
      agreed: 'bg-green-50 text-green-700',
      created: 'bg-green-50 text-green-700',
    })[props.status],
)
</script>
