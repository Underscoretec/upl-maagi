<script setup lang="ts">
import { computed } from 'vue'
import { PenLine, Receipt, Send, Signature } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import StatCard from '@/components/StatCard.vue'
import { formatMoney, formatNumber } from '@/lib/format'
import { getDisbursementKpis, listApprovedBills, payoutKeys } from '../api'
import { STEP_KPIS } from '../display'
import { PAYABLE_STATUSES, type PayableStatus } from '../types'

/**
 * Payables' figures, above the tabs like the Funds KPIs: what waits at each
 * step (GET /disbursements/kpis, for the payee type picked) and the supplier
 * bills to pay. A step card filters the table to that step; again, and it
 * stops. The bills card scrolls down to the bills.
 */
const step = defineModel<PayableStatus | null>('step', { default: null })
const props = defineProps<{ payeeType: string | null; currency: string }>()
const emit = defineEmits<{ showBills: [] }>()

const { t, locale } = useI18n()

const kpis = useQuery({
  queryKey: computed(() => payoutKeys.disbursementKpis(props.payeeType ?? '')),
  queryFn: ({ signal }) => getDisbursementKpis(props.payeeType ?? '', signal),
})
const bills = useQuery({
  queryKey: payoutKeys.approvedBills(),
  queryFn: ({ signal }) => listApprovedBills(signal),
})
const billRows = computed(() => bills.data.value ?? [])

const kpiCurrency = computed(() => kpis.data.value?.currency || props.currency)
const money = (amount: number, currency = kpiCurrency.value) =>
  formatMoney({ amount, currency }, locale.value)

const STEP_ICONS = { draft: PenLine, pending_signature: Signature, deposited: Send } as const
const steps = computed(() =>
  PAYABLE_STATUSES.map((id) => {
    const [countKey, totalKey] = STEP_KPIS[id]
    const count = kpis.data.value?.[countKey] ?? 0
    return {
      id,
      icon: STEP_ICONS[id],
      count,
      amount: money(kpis.data.value?.[totalKey] ?? 0),
      sub: t('payouts.payables.steps.count', { count: formatNumber(count, locale.value) }, count),
    }
  }),
)
const billsTotal = computed(() => billRows.value.reduce((s, b) => s + b.total_amount.amount, 0))
function toggleStep(id: PayableStatus) {
  step.value = step.value === id ? null : id
}
</script>

<template>
  <div
    class="grid grid-cols-2 gap-3 lg:grid-cols-4"
    role="group"
    :aria-label="t('payouts.tabs.payables')"
    data-testid="payables-steps"
  >
    <StatCard
      v-for="card in steps"
      :key="card.id"
      :label="t(`payouts.payables.steps.${card.id}`)"
      :value="card.amount"
      :icon="card.icon"
      :loading="kpis.isPending.value"
      :action-text="card.sub"
      :pressed="step === card.id"
      :link-label="
        t('payouts.payables.steps.filterBy', { step: t(`payouts.payables.steps.${card.id}`) })
      "
      :value-testid="`payables-step-${card.id}-value`"
      :action-testid="`payables-step-${card.id}-filter`"
      :data-testid="`payables-step-${card.id}`"
      @action="toggleStep(card.id)"
    />
    <StatCard
      :label="t('payouts.payables.steps.bills')"
      :value="money(billsTotal, billRows[0]?.total_amount.currency || kpiCurrency)"
      :icon="Receipt"
      :loading="bills.isPending.value"
      :action-text="
        t(
          'payouts.payables.steps.billCount',
          { count: formatNumber(billRows.length, locale) },
          billRows.length,
        )
      "
      value-testid="payables-step-bills-value"
      action-testid="payables-step-bills-show"
      data-testid="payables-step-bills"
      @action="emit('showBills')"
    />
  </div>
</template>
