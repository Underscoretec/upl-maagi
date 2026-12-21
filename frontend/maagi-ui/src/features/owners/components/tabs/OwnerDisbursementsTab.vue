<template>
  <div class="space-y-4" data-testid="owner-disbursements">
    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
      <PaymentCenterKpiCard
        :label="t('owner.disbursements.cards.available')"
        :value="money(summary?.available ?? 0)"
        :sub="t('owner.disbursements.cards.availableSub')"
        :icon="BanknotesIcon"
        tone="green"
        tone-value
        read-only
        data-testid="owner-disb-available"
      />
      <PaymentCenterKpiCard
        :label="t('owner.disbursements.cards.inProgress')"
        :value="money(summary?.inProgress ?? 0)"
        :sub="t('owner.disbursements.cards.inProgressSub')"
        :icon="PaperAirplaneIcon"
        tone="blue"
        :active="view === 'open'"
        data-testid="owner-disb-in-progress"
        @click="setView('open')"
      />
      <PaymentCenterKpiCard
        :label="t('owner.disbursements.cards.paid')"
        :value="money(paidTotal)"
        :sub="t('owner.disbursements.cards.paidSub', { count: paidCount }, paidCount)"
        :icon="CheckCircleIcon"
        tone="indigo"
        :active="view === 'paid'"
        data-testid="owner-disb-paid"
        @click="setView('paid')"
      />
      <PaymentCenterKpiCard
        :label="t('owner.disbursements.cards.advance')"
        :value="money(advanceOutstanding)"
        :sub="t('owner.disbursements.cards.advanceSub')"
        :icon="ArrowsRightLeftIcon"
        tone="amber"
        tone-value
        read-only
        data-testid="owner-disb-advance"
      />
    </div>

    <!-- Recovery plan: the running or waiting plan, or a way to set one up when the owner owes now. -->
    <section
      v-if="currentPlan || owesNow || pastPlans.length"
      class="rounded-xl border border-gray-200 bg-white p-4 shadow-sm"
      data-testid="owner-recovery"
    >
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div class="min-w-0">
          <h3 class="text-sm font-semibold text-gray-900">{{ t('paymentCenter.recovery.panel.sectionTitle') }}</h3>
          <p class="text-xs text-gray-500">{{ t('paymentCenter.recovery.panel.sectionHint') }}</p>
        </div>
        <button
          v-if="!currentPlan && owesNow"
          type="button"
          class="btn-secondary px-3 py-1 text-sm"
          data-testid="owner-recovery-create"
          @click="planDialog = true"
        >
          {{ t('paymentCenter.recovery.create.menu') }}
        </button>
      </div>
      <div class="mt-3 space-y-3">
        <RecoveryPlanPanel v-if="currentPlan" :plan="currentPlan" @changed="reload" />
        <p v-else class="text-sm text-gray-500">{{ t('paymentCenter.recovery.panel.none') }}</p>
        <details v-if="pastPlans.length" class="text-sm" data-testid="owner-recovery-history">
          <summary class="cursor-pointer text-xs font-medium text-gray-600">{{ t('paymentCenter.recovery.panel.history') }} ({{ pastPlans.length }})</summary>
          <div class="mt-2 space-y-2">
            <RecoveryPlanPanel v-for="p in pastPlans" :key="p.id" :plan="p" />
          </div>
        </details>
      </div>
    </section>
    <RecoveryPlanDialog
      v-if="summary"
      v-model="planDialog"
      :owner-id="ownerId"
      :owner-name="titledName(summary.ownerName, summary.ownerSalutation, t)"
      :owed="-(summary.balance + summary.deferred)"
      :currency="currency"
      @created="reload"
    />

    <div v-if="loading && !rows.length" class="rounded-xl border border-gray-200 bg-white py-12 text-center text-sm text-gray-500">
      {{ t('owner.disbursements.loading') }}
    </div>
    <div v-else-if="error" class="rounded-xl bg-red-50 p-4 text-sm text-red-700" data-testid="owner-disb-error">
      {{ t('owner.disbursements.loadFailed') }}
    </div>
    <div v-else-if="!rows.length" class="rounded-xl border border-dashed border-gray-300 bg-white py-12 text-center text-sm text-gray-500" data-testid="owner-disb-empty">
      {{ t('owner.disbursements.empty') }}
    </div>
    <div v-else class="overflow-x-auto rounded-xl border border-gray-200 bg-white shadow-sm">
      <table class="min-w-full divide-y divide-gray-200" data-testid="owner-disb-table">
        <thead class="bg-gray-50">
          <tr>
            <th scope="col" :class="th('left', 'px-4')">{{ t('owner.disbursements.col.date') }}</th>
            <th scope="col" :class="th('right')">{{ t('owner.disbursements.col.amount') }}</th>
            <th scope="col" :class="th('right')">{{ t('owner.disbursements.col.advance') }}</th>
            <th scope="col" :class="th('left')">{{ t('owner.disbursements.col.method') }}</th>
            <th scope="col" :class="th('left')">{{ t('owner.disbursements.col.proof') }}</th>
            <th scope="col" :class="th('left', 'px-4')">{{ t('owner.disbursements.col.status') }}</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-gray-100">
          <tr
            v-for="d in rows"
            :key="d.id"
            class="cursor-pointer hover:bg-gray-50"
            :data-testid="`owner-disb-row-${d.id}`"
            @click="open(d.id)"
          >
            <td class="whitespace-nowrap px-4 py-2.5 text-sm text-gray-700">
              {{ formatCalendarDate(dateOf(d)) }}
              <p v-if="d.funding?.batchReference" class="text-xs text-gray-500">{{ t('paymentCenter.detail.batch', { reference: d.funding.batchReference }) }}</p>
            </td>
            <td class="whitespace-nowrap px-3 py-2.5 text-right text-sm font-semibold tabular-nums text-gray-900">{{ minor(d.amount.amount, d.amount.currency) }}</td>
            <td class="whitespace-nowrap px-3 py-2.5 text-right text-sm tabular-nums" :class="d.funding?.advance ? 'text-amber-800' : 'text-gray-400'">
              {{ d.funding?.advance ? minor(d.funding.advance, d.amount.currency) : '—' }}
            </td>
            <td class="px-3 py-2.5 text-sm text-gray-700">
              {{ t(`disbursement.method.${d.method}`) }}
              <p v-if="destinationLabel(d)" class="text-xs text-gray-500">{{ destinationLabel(d) }}</p>
            </td>
            <td class="max-w-[12rem] truncate px-3 py-2.5 text-sm text-gray-600" :title="d.depositReference">{{ d.depositReference || '—' }}</td>
            <td class="px-4 py-2.5">
              <span class="inline-flex whitespace-nowrap rounded-full px-2 py-0.5 text-xs font-medium" :class="STATUS_STYLE[d.status] ?? 'bg-gray-100 text-gray-700'">
                {{ t(`paymentCenter.filters.status.${d.status}`) }}
              </span>
            </td>
          </tr>
        </tbody>
      </table>
      <div v-if="rows.length < total" class="border-t border-gray-100 px-4 py-3 text-center">
        <button type="button" class="text-sm font-medium text-primary-700 hover:underline" :disabled="loading" data-testid="owner-disb-more" @click="loadMore">
          {{ t('paymentCenter.history.bills.more', { shown: rows.length, total }) }}
        </button>
      </div>
    </div>

    <DisbursementDetailDrawer v-model="drawerOpen" :disbursement-id="drawerId" @transitioned="reload" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { ArrowsRightLeftIcon, BanknotesIcon, CheckCircleIcon, PaperAirplaneIcon } from '@heroicons/vue/24/outline'
import PaymentCenterKpiCard from '@/features/financial/components/PaymentCenterKpiCard.vue'
import DisbursementDetailDrawer from '@/features/financial/components/disbursements/DisbursementDetailDrawer.vue'
import { disbursementApi, type Disbursement, type DisbursementStatus } from '@/services/disbursementApi'
import { ownerFundsApi, type OwnerFundsSummary } from '@/services/ownerFundsApi'
import { ownerAdvanceApi } from '@/services/ownerAdvanceApi'
import { recoveryPlansApi, type RecoveryPlan } from '@/services/recoveryPlansApi'
import RecoveryPlanDialog from '@/features/financial/components/recovery/RecoveryPlanDialog.vue'
import RecoveryPlanPanel from '@/features/financial/components/recovery/RecoveryPlanPanel.vue'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'

/**
 * Owner page › Disbursements: every payment to this owner, newest first, with what is available now,
 * in progress, already paid and still to recover from an agency advance. The cards "In progress" and
 * "Paid" filter the list; a row opens the payment's detail (funding, proof, ledger, statement).
 * An owner who owes the agency can be put on a recovery plan from here.
 */
const props = defineProps<{ ownerId: string }>()
const { t } = useI18n()

const OPEN: DisbursementStatus[] = ['draft', 'pending_signature', 'deposited']
const PAID: DisbursementStatus[] = ['confirmed']
const PAGE = 25

const STATUS_STYLE: Partial<Record<DisbursementStatus, string>> = {
  draft: 'bg-gray-100 text-gray-700',
  pending_signature: 'bg-amber-50 text-amber-800',
  deposited: 'bg-blue-50 text-blue-700',
  confirmed: 'bg-green-50 text-green-700',
  cancelled: 'bg-gray-100 text-gray-500',
  failed: 'bg-red-50 text-red-700',
}

const summary = ref<OwnerFundsSummary | null>(null)
const rows = ref<Disbursement[]>([])
const total = ref(0)
const page = ref(1)
const paidTotal = ref(0)
const paidCount = ref(0)
const advanceOutstanding = ref(0)
const view = ref<'' | 'open' | 'paid'>('')
const loading = ref(false)
const error = ref(false)
const drawerOpen = ref(false)
const drawerId = ref<string | null>(null)
const plans = ref<RecoveryPlan[]>([])
const planDialog = ref(false)

const currency = computed(() => summary.value?.currency || 'XOF')
// The plan waiting for approval or still running; the others are history.
const currentPlan = computed(() => plans.value.find(p => p.status === 'requested' || p.status === 'approved') ?? null)
const pastPlans = computed(() => plans.value.filter(p => p !== currentPlan.value))
// Owes the agency now: a debt on a recovery plan only counts for the instalments due.
const owesNow = computed(() => !!summary.value && summary.value.balance + summary.value.deferred < 0)

function th(align: 'left' | 'right', x = 'px-3'): string {
  return `${x} py-2.5 text-${align} text-xs font-medium uppercase tracking-wider text-gray-500`
}

function money(amount: number): string {
  return formatMoney(amount, currency.value)
}

function minor(amount: number, cur: string): string {
  return formatMoney(fromMinorUnits(amount, cur), cur)
}

/** The day the money left, else the day the payment was created. */
function dateOf(d: Disbursement): string {
  return d.depositedAt ?? d.confirmedAt ?? d.cancelledAt ?? d.failedAt ?? d.createdAt
}

function destinationLabel(d: Disbursement): string {
  const label = (d.destinationSnapshot as Record<string, unknown> | null)?.label
  return typeof label === 'string' ? label : ''
}

function statusesFor(v: typeof view.value): DisbursementStatus[] | undefined {
  if (v === 'open') return OPEN
  if (v === 'paid') return PAID
  return undefined
}

async function loadList(append = false): Promise<void> {
  const res = await disbursementApi.list({
    payeeType: 'owner', payeeId: props.ownerId, statuses: statusesFor(view.value), page: page.value, pageSize: PAGE,
  })
  rows.value = append ? [...rows.value, ...res.items] : res.items
  total.value = res.total
}

async function reload(): Promise<void> {
  loading.value = true
  error.value = false
  page.value = 1
  try {
    const [sheet, paid, advances] = await Promise.all([
      ownerFundsApi.sheet(props.ownerId),
      disbursementApi.list({ payeeType: 'owner', payeeId: props.ownerId, statuses: PAID, pageSize: 1 }),
      ownerAdvanceApi.listForOwner(props.ownerId, 1, 100),
      loadList(),
      // Plans are extra: the tab still shows the payments when they cannot be read.
      recoveryPlansApi.list(props.ownerId).then(list => { plans.value = list }, () => { plans.value = [] }),
    ])
    summary.value = sheet.summary
    paidCount.value = paid.total
    paidTotal.value = paid.amountTotal != null ? fromMinorUnits(paid.amountTotal, paid.currency || currency.value) : 0
    advanceOutstanding.value = advances.items
      .filter(a => a.status === 'disbursed' || a.status === 'partially_recouped')
      .reduce((sum, a) => sum + (a.outstanding_amount?.amount_major ?? 0), 0)
  } catch {
    error.value = true
  } finally {
    loading.value = false
  }
}

async function loadMore(): Promise<void> {
  loading.value = true
  try {
    page.value += 1
    await loadList(true)
  } catch {
    error.value = true
  } finally {
    loading.value = false
  }
}

async function setView(v: 'open' | 'paid'): Promise<void> {
  view.value = view.value === v ? '' : v
  page.value = 1
  loading.value = true
  try {
    await loadList()
  } catch {
    error.value = true
  } finally {
    loading.value = false
  }
}

function open(id: string): void {
  drawerId.value = id
  drawerOpen.value = true
}

defineExpose({ reload })
onMounted(reload)
</script>
