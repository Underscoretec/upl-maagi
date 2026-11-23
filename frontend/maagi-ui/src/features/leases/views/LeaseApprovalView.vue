<template>
  <div class="mx-auto max-w-7xl px-4 py-6 sm:px-6" data-testid="lease-approval-view">
    <!-- Breadcrumb -->
    <nav class="mb-4 text-sm text-gray-500" :aria-label="t('leaseApprovals.title')" data-testid="approval-breadcrumb">
      <ol class="flex flex-wrap items-center gap-1.5">
        <li>
          <router-link :to="{ name: 'agency-my-work' }" class="hover:text-primary-700 hover:underline">
            {{ t('leaseApprovals.breadcrumb.myWork') }}
          </router-link>
        </li>
        <li aria-hidden="true">&rsaquo;</li>
        <li>{{ t('leaseApprovals.breadcrumb.approvals') }}</li>
        <li aria-hidden="true">&rsaquo;</li>
        <li class="font-medium text-gray-900">
          {{ versionLabel }}<template v-if="prospectName"> &middot; {{ prospectName }}</template>
        </li>
      </ol>
    </nav>

    <div v-if="loading" class="py-16 text-center text-sm text-gray-500" role="status">
      <div class="mx-auto mb-3 h-7 w-7 animate-spin rounded-full border-b-2 border-primary-600"></div>
      {{ t('leaseApprovals.loading') }}
    </div>

    <div v-else-if="loadError" class="rounded-xl border border-red-200 bg-red-50 p-4 text-sm text-red-700" role="alert" data-testid="approval-load-error">
      {{ loadError }}
      <router-link :to="{ name: 'agency-my-work' }" class="ml-2 font-medium underline">{{ t('leaseApprovals.backToMyWork') }}</router-link>
    </div>

    <div v-else-if="target" class="grid grid-cols-1 gap-6 lg:grid-cols-[1fr_380px]">
      <!-- Left column: request + differences + decision -->
      <div class="space-y-6">
        <section class="rounded-2xl border border-gray-200 bg-white p-5 shadow-sm">
          <h1 class="text-lg font-semibold text-gray-900">{{ t('leaseApprovals.title') }}</h1>
          <p class="mt-1 text-xs text-gray-500" data-testid="approval-policy">{{ t('leaseApprovals.policy') }}</p>
          <dl class="mt-4 grid grid-cols-1 gap-4 text-sm sm:grid-cols-3">
            <div>
              <dt class="text-gray-500">{{ t('leaseApprovals.header.requestedBy') }}</dt>
              <dd class="font-medium text-gray-900" data-testid="approval-requested-by">{{ requestedBy || '—' }}</dd>
            </div>
            <div>
              <dt class="text-gray-500">{{ t('leaseApprovals.header.sentAt') }}</dt>
              <dd class="font-medium text-gray-900">{{ target.accepted_at ? formatDateTime(target.accepted_at, localeStr) : '—' }}</dd>
            </div>
            <div>
              <dt class="text-gray-500">{{ t('leaseApprovals.header.decideBefore') }}</dt>
              <dd class="font-medium text-gray-900">{{ target.valid_until ? formatDateTime(target.valid_until, localeStr) : '—' }}</dd>
            </div>
          </dl>
        </section>

        <section class="rounded-2xl border border-gray-200 bg-white p-5 shadow-sm" data-testid="approval-justification">
          <h2 class="text-sm font-semibold text-gray-900">{{ t('leaseApprovals.justification.title') }}</h2>
          <p v-if="target.justification" class="mt-2 whitespace-pre-line text-sm text-gray-700">{{ target.justification }}</p>
          <p v-else class="mt-2 text-sm text-gray-400">{{ t('leaseApprovals.justification.none') }}</p>
        </section>

        <!-- Default vs proposed -->
        <section v-if="comparison.length" class="rounded-2xl border border-gray-200 bg-white p-5 shadow-sm" data-testid="approval-comparison">
          <h2 class="text-sm font-semibold text-gray-900">{{ t('leaseApprovals.comparison.title') }}</h2>
          <div class="mt-3 grid grid-cols-1 gap-3 sm:grid-cols-3">
            <div v-for="c in comparison" :key="c.key" class="rounded-xl bg-gray-50 p-3">
              <div class="text-xs text-gray-500">{{ t(`leaseApprovals.comparison.${c.key}`) }}</div>
              <div class="mt-1 text-sm tabular-nums text-gray-500">
                {{ money(c.def) }} <span aria-hidden="true">&rarr;</span>
                <span class="font-semibold text-gray-900">{{ money(c.prop) }}</span>
              </div>
              <div class="mt-0.5 text-xs font-medium tabular-nums" :class="deltaClass(c.prop - c.def)">{{ signed(c.prop - c.def) }}</div>
            </div>
          </div>
        </section>

        <!-- What differs -->
        <section class="rounded-2xl border border-gray-200 bg-white shadow-sm" data-testid="approval-diff">
          <h2 class="px-5 pt-5 text-sm font-semibold text-gray-900">{{ t('leaseApprovals.diff.title') }}</h2>
          <p v-if="!diffGroups.length" class="px-5 py-4 text-sm text-gray-400">{{ t('leaseApprovals.diff.empty') }}</p>
          <div v-else class="overflow-x-auto px-2 pb-3 pt-2">
            <table class="min-w-full text-sm">
              <thead>
                <tr class="border-b border-gray-100 text-left text-[11px] font-semibold uppercase tracking-wide text-gray-400">
                  <th class="px-3 py-2">{{ t('leaseApprovals.diff.line') }}</th>
                  <th class="px-3 py-2 text-right">{{ t('leaseApprovals.diff.default') }}</th>
                  <th class="px-3 py-2 text-right">{{ t('leaseApprovals.diff.proposed') }}</th>
                  <th class="px-3 py-2 text-right">{{ t('leaseApprovals.diff.difference') }}</th>
                </tr>
              </thead>
              <tbody v-for="g in diffGroups" :key="g.section" :data-testid="`diff-group-${g.section}`">
                <tr class="bg-gray-50">
                  <th colspan="4" scope="colgroup" class="px-3 py-1.5 text-left text-xs font-semibold text-gray-600">
                    {{ sectionLabel(g.section) }}
                  </th>
                </tr>
                <tr v-for="l in g.lines" :key="l.code" class="border-b border-gray-50">
                  <td class="px-3 py-2 text-gray-900">
                    {{ feeLineLabel(l.code, l.label) }}
                    <span v-if="l.detail" class="block text-xs text-gray-400">{{ l.detail }}</span>
                  </td>
                  <td class="px-3 py-2 text-right tabular-nums text-gray-600">{{ cell(l.default) }}</td>
                  <td class="px-3 py-2 text-right tabular-nums font-medium text-gray-900">{{ cell(l.proposed) }}</td>
                  <td class="px-3 py-2 text-right tabular-nums font-medium" :class="deltaClass(lineDelta(l))">{{ signed(lineDelta(l)) }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>

        <!-- Context -->
        <section v-if="contextRows.length" class="rounded-2xl border border-gray-200 bg-white p-5 shadow-sm" data-testid="approval-context">
          <h2 class="text-sm font-semibold text-gray-900">{{ t('leaseApprovals.context.title') }}</h2>
          <dl class="mt-3 grid grid-cols-1 gap-3 text-sm sm:grid-cols-2">
            <div v-for="r in contextRows" :key="r.label">
              <dt class="text-gray-500">{{ r.label }}</dt>
              <dd class="font-medium text-gray-900">{{ r.value }}</dd>
            </div>
          </dl>
        </section>

        <!-- Offer history -->
        <section class="rounded-2xl border border-gray-200 bg-white shadow-sm" data-testid="approval-history">
          <h2 class="px-5 pt-5 text-sm font-semibold text-gray-900">{{ t('leaseApprovals.history.title') }}</h2>
          <div class="overflow-x-auto px-2 pb-3 pt-2">
            <table class="min-w-full text-sm">
              <thead>
                <tr class="border-b border-gray-100 text-left text-[11px] font-semibold uppercase tracking-wide text-gray-400">
                  <th class="px-3 py-2">{{ t('leaseApprovals.history.version') }}</th>
                  <th class="px-3 py-2">{{ t('leaseApprovals.history.status') }}</th>
                  <th class="px-3 py-2 text-right">{{ t('leaseApprovals.history.total') }}</th>
                  <th class="px-3 py-2">{{ t('leaseApprovals.history.notes') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="v in versions" :key="v.id" class="border-b border-gray-50 align-top" :data-testid="`history-v${v.version}`">
                  <td class="px-3 py-2 font-medium text-gray-900">
                    v{{ v.version }}
                    <span v-if="v.id === target.id" class="ml-1 rounded bg-primary-50 px-1.5 py-0.5 text-[10px] font-semibold text-primary-700">{{ t('leaseApprovals.history.current') }}</span>
                  </td>
                  <td class="px-3 py-2">
                    <span class="rounded-full px-2 py-0.5 text-xs font-semibold" :class="statusClass(versionStatus(v))">{{ statusLabel(versionStatus(v)) }}</span>
                  </td>
                  <td class="px-3 py-2 text-right tabular-nums text-gray-700">{{ versionTotal(v) }}</td>
                  <td class="px-3 py-2 text-xs text-gray-500">
                    <div v-if="v.justification">{{ v.justification }}</div>
                    <div v-if="v.approval?.note" class="italic">{{ v.approval.note }}</div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>

        <!-- Decision -->
        <section class="rounded-2xl border border-gray-200 bg-white p-5 shadow-sm" data-testid="approval-decision">
          <h2 class="text-sm font-semibold text-gray-900">{{ t('leaseApprovals.decision.title') }}</h2>
          <p v-if="!canDecide" class="mt-2 text-sm text-gray-500" data-testid="approval-not-pending">{{ t('leaseApprovals.nothingPending') }}</p>
          <template v-else>
            <label for="approval-note" class="mt-3 block text-sm font-medium text-gray-700">{{ t('leaseApprovals.decision.noteLabel') }}</label>
            <textarea
              id="approval-note"
              v-model="note"
              rows="3"
              maxlength="1000"
              class="mt-1 block w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:border-primary-500 focus:ring-primary-500"
              :placeholder="t('leaseApprovals.decision.notePlaceholder')"
              :aria-invalid="noteError ? 'true' : 'false'"
              data-testid="approval-note"
              @input="noteError = false"
            ></textarea>
            <p class="mt-1 text-xs text-gray-500">{{ t('leaseApprovals.decision.noteHintReject') }} {{ t('leaseApprovals.decision.noteHintApprove') }}</p>
            <p v-if="noteError" class="mt-1 text-sm text-red-600" role="alert" data-testid="approval-note-error">{{ t('leaseApprovals.decision.noteRequired') }}</p>
            <p v-if="!allowed" class="mt-2 text-sm text-amber-700" data-testid="approval-no-permission">{{ t('leaseApprovals.decision.noPermission') }}</p>
            <p v-if="actionError" class="mt-2 text-sm text-red-600" role="alert" data-testid="approval-action-error">{{ actionError }}</p>
            <div class="mt-4 flex justify-end gap-3">
              <button
                type="button"
                class="rounded-lg border border-red-300 bg-white px-4 py-2 text-sm font-medium text-red-700 hover:bg-red-50 disabled:opacity-50"
                :disabled="!!deciding || !allowed"
                data-testid="approval-reject"
                @click="decide('rejected')"
              >{{ deciding === 'rejected' ? t('leaseApprovals.decision.working') : t('leaseApprovals.decision.reject') }}</button>
              <button
                type="button"
                class="rounded-lg bg-primary-600 px-4 py-2 text-sm font-medium text-white hover:bg-primary-700 disabled:opacity-50"
                :disabled="!!deciding || !allowed"
                data-testid="approval-approve"
                @click="decide('approved')"
              >{{ deciding === 'approved' ? t('leaseApprovals.decision.working') : t('leaseApprovals.decision.approve') }}</button>
            </div>
          </template>
        </section>
      </div>

      <!-- Right column: proforma as accepted -->
      <aside class="self-start lg:sticky lg:top-4">
        <section class="rounded-2xl border border-gray-200 bg-white p-5 shadow-sm" data-testid="approval-accepted">
          <h2 class="text-sm font-semibold text-gray-900">{{ t('leaseApprovals.accepted.title') }}</h2>
          <table class="mt-3 w-full text-sm">
            <thead>
              <tr class="text-left text-[11px] font-semibold uppercase tracking-wide text-gray-400">
                <th class="py-1">{{ t('leaseApprovals.accepted.line') }}</th>
                <th class="py-1 text-right">{{ t('leaseApprovals.accepted.amount') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(l, i) in snapshotLines" :key="`${l.code}-${i}`" class="border-b border-dashed border-gray-100">
                <td class="py-1.5 text-gray-700">
                  {{ feeLineLabel(l.code, l.description, l.translations) }}
                  <span v-if="l.quantity > 1" class="text-xs text-gray-400">&times; {{ l.quantity }}</span>
                </td>
                <td class="py-1.5 text-right tabular-nums text-gray-900">{{ money(l.total_minor) }}</td>
              </tr>
              <tr class="border-t-2 border-gray-200">
                <td class="pt-2.5 font-bold text-gray-900">{{ t('leaseApprovals.accepted.total') }}</td>
                <td class="pt-2.5 text-right font-bold tabular-nums text-primary-700" data-testid="approval-accepted-total">{{ money(targetTotal) }}</td>
              </tr>
            </tbody>
          </table>
          <p v-if="target.snapshot?.monthly_rent_minor" class="mt-3 text-xs text-gray-500">
            {{ t('leaseApprovals.accepted.monthlyRent') }}: {{ money(target.snapshot.monthly_rent_minor) }}
          </p>
        </section>
      </aside>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useFeeLineLabel } from '../composables/feeLineLabel'
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import {
  leaseApprovalApi,
  LeaseApprovalError,
  type ApprovalDiffLine,
  type ApprovalVersion,
} from '@/services/leaseApprovalApi'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate, formatDateTime } from '@/utils/date'
import { useToast } from '@/composables/useToast'
import { useRolePermissions } from '@/composables/useRolePermissions'

const { t, te, locale } = useI18n()
const feeLineLabel = useFeeLineLabel()
const route = useRoute()
const router = useRouter()
const toast = useToast()
const { hasPermission } = useRolePermissions()

const localeStr = computed(() => String(locale.value))
const prospectId = computed(() => String(route.params.prospectId ?? ''))
const allowed = computed(() => hasPermission('leases', 'approve_terms'))

const loading = ref(true)
const loadError = ref('')
const versions = ref<ApprovalVersion[]>([])
const target = ref<ApprovalVersion | null>(null)
const prospect = ref<Record<string, any> | null>(null)
const lease = ref<Record<string, any> | null>(null)
const requestedBy = ref('')

const note = ref('')
const noteError = ref(false)
const actionError = ref('')
const deciding = ref<'' | 'approved' | 'rejected'>('')

const SECTION_ORDER = ['first_payment', 'each_period', 'commission']

const currency = computed(() => target.value?.snapshot?.currency || target.value?.currency || 'XOF')
const canDecide = computed(() => target.value?.status === 'pending_approval')
const targetTotal = computed(() => target.value?.snapshot?.total_minor ?? target.value?.total_minor ?? 0)
const snapshotLines = computed(() => target.value?.snapshot?.lines ?? [])

const prospectName = computed(() =>
  [prospect.value?.first_name, prospect.value?.last_name].filter(Boolean).join(' ').trim(),
)
const versionLabel = computed(() =>
  target.value?.number || t('leaseApprovals.breadcrumb.proformaVersion', { n: target.value?.version ?? '' }),
)

function money(minor: number | null | undefined): string {
  if (minor == null) return '—'
  return formatMoney(fromMinorUnits(minor, currency.value), currency.value)
}
function cell(minor: number | null | undefined): string {
  return minor == null ? t('leaseApprovals.diff.none') : money(minor)
}
function signed(delta: number | null): string {
  if (delta == null) return '—'
  if (delta === 0) return t('leaseApprovals.comparison.unchanged')
  return `${delta > 0 ? '+' : '−'}${money(Math.abs(delta))}`
}
function deltaClass(delta: number | null): string {
  if (delta == null || delta === 0) return 'text-gray-400'
  return delta > 0 ? 'text-amber-700' : 'text-emerald-700'
}
function lineDelta(l: ApprovalDiffLine): number {
  return (l.proposed ?? 0) - (l.default ?? 0)
}

const diffLines = computed<ApprovalDiffLine[]>(() => target.value?.approval?.diff ?? [])
const diffGroups = computed(() => {
  const bySection = new Map<string, ApprovalDiffLine[]>()
  for (const l of diffLines.value) {
    const key = SECTION_ORDER.includes(l.section) ? l.section : 'other'
    bySection.set(key, [...(bySection.get(key) ?? []), l])
  }
  return [...SECTION_ORDER, 'other']
    .filter((s) => bySection.has(s))
    .map((s) => ({ section: s, lines: bySection.get(s)! }))
})
function sectionLabel(s: string): string {
  const key = `leaseApprovals.diff.sections.${s}`
  return te(key) ? t(key) : s
}

// Default -> proposed for the headline amounts, derived from the stored diff so the
// UI never recomputes the policy: the proposed total is the version's own total and
// the default is that total minus the diff's net change.
const comparison = computed(() => {
  const rows: { key: string; def: number; prop: number }[] = []
  const sum = (section: string) => {
    const lines = diffLines.value.filter((l) => l.section === section)
    if (!lines.length) return null
    return {
      def: lines.reduce((a, l) => a + (l.default ?? 0), 0),
      prop: lines.reduce((a, l) => a + (l.proposed ?? 0), 0),
    }
  }
  const fp = sum('first_payment')
  if (fp) rows.push({ key: 'atSignature', def: targetTotal.value - (fp.prop - fp.def), prop: targetTotal.value })
  const ep = sum('each_period')
  if (ep) rows.push({ key: 'perPeriod', ...ep })
  const cm = sum('commission')
  if (cm) rows.push({ key: 'commission', ...cm })
  return rows
})

const contextRows = computed(() => {
  const rows: { label: string; value: string }[] = []
  const unit = [lease.value?.property_name, lease.value?.unit_number].filter(Boolean).join(' · ')
  if (unit) rows.push({ label: t('leaseApprovals.context.unit'), value: unit })
  if (prospectName.value) rows.push({ label: t('leaseApprovals.context.prospect'), value: prospectName.value })
  const b = prospect.value?.budget_range
  if (b?.min?.amount != null || b?.max?.amount != null) {
    const parts = [b.min, b.max].filter((m) => m?.amount != null).map((m) => formatMoney(m))
    rows.push({ label: t('leaseApprovals.context.budget'), value: parts.join(' – ') })
  }
  if (lease.value?.start_date) {
    rows.push({ label: t('leaseApprovals.context.leaseStart'), value: formatCalendarDate(lease.value.start_date, { locale: localeStr.value }) })
  }
  return rows
})

// A version that was approved and then replaced reads as "approved"; the stored decision
// is what the owner cares about in the history.
function versionStatus(v: ApprovalVersion): string {
  if (v.approval?.decision === 'rejected') return 'rejected'
  return v.status
}
function statusLabel(s: string): string {
  const key = `leaseApprovals.history.statuses.${s}`
  return te(key) ? t(key) : s
}
function statusClass(s: string): string {
  switch (s) {
    case 'agreed':
    case 'approved':
      return 'bg-emerald-50 text-emerald-700'
    case 'rejected':
      return 'bg-red-50 text-red-700'
    case 'pending_approval':
      return 'bg-amber-50 text-amber-700'
    default:
      return 'bg-gray-100 text-gray-600'
  }
}
function versionTotal(v: ApprovalVersion): string {
  const total = v.snapshot?.total_minor ?? v.total_minor
  return total == null ? '—' : money(total)
}

function errorMessage(e: unknown): string {
  const code = e instanceof LeaseApprovalError ? e.code : ''
  const key = `leaseApprovals.errors.${code}`
  return code && te(key) ? t(key) : t('leaseApprovals.errors.generic')
}

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const state = await leaseApprovalApi.getProforma(prospectId.value)
    const all: ApprovalVersion[] = []
    for (const v of [state.current, ...(state.history ?? [])]) {
      if (v && !all.some((x) => x.id === v.id)) all.push(v)
    }
    all.sort((a, b) => b.version - a.version)
    versions.value = all
    target.value = all.find((v) => v.status === 'pending_approval') ?? state.current ?? all[0] ?? null
    if (!target.value) loadError.value = t('leaseApprovals.loadError')
    const leaseId = state.lease_id ?? target.value?.lease_id
    const [p, l, who] = await Promise.all([
      leaseApprovalApi.getProspect(prospectId.value),
      leaseId ? leaseApprovalApi.getLease(leaseId) : Promise.resolve(null),
      target.value?.created_by ? leaseApprovalApi.getUserName(target.value.created_by) : Promise.resolve(null),
    ])
    prospect.value = p
    lease.value = l
    requestedBy.value = who ?? ''
  } catch (e) {
    loadError.value = errorMessage(e) === t('leaseApprovals.errors.generic') ? t('leaseApprovals.loadError') : errorMessage(e)
  } finally {
    loading.value = false
  }
}

async function decide(decision: 'approved' | 'rejected') {
  if (!target.value || deciding.value) return
  actionError.value = ''
  if (decision === 'rejected' && !note.value.trim()) {
    noteError.value = true
    return
  }
  deciding.value = decision
  try {
    await leaseApprovalApi.decide(prospectId.value, target.value.version, { decision, note: note.value })
    toast.success(t(decision === 'approved' ? 'leaseApprovals.decision.approved' : 'leaseApprovals.decision.rejected'))
    await router.push({ name: 'agency-my-work' })
  } catch (e) {
    actionError.value = errorMessage(e)
  } finally {
    deciding.value = ''
  }
}

onMounted(load)
</script>
