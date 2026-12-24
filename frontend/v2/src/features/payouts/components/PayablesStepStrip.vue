<script setup lang="ts">
import { computed } from 'vue'
import { Filter, PenLine, Receipt, Send, Signature } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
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
  <Card
    class="grid grid-cols-1 gap-0 divide-y py-0 sm:grid-cols-2 sm:divide-y-0 xl:grid-cols-4 xl:divide-x"
    role="group"
    :aria-label="t('payouts.tabs.payables')"
    data-testid="payables-steps"
  >
    <div
      v-for="card in steps"
      :key="card.id"
      class="flex flex-col gap-2 px-4 py-4"
      :class="step === card.id && 'bg-muted/50'"
      :data-testid="`payables-step-${card.id}`"
    >
      <div class="flex items-start justify-between gap-2">
        <p class="pt-1 text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
          {{ t(`payouts.payables.steps.${card.id}`) }}
        </p>
        <span
          class="flex size-7 shrink-0 items-center justify-center rounded-full bg-muted text-muted-foreground"
          aria-hidden="true"
        >
          <component :is="card.icon" class="size-3.5" />
        </span>
      </div>
      <Skeleton v-if="kpis.isPending.value" class="h-8 w-40" />
      <p
        v-else
        class="text-3xl leading-none tracking-tight tabular-nums"
        :class="card.count === 0 && 'text-muted-foreground'"
        :data-testid="`payables-step-${card.id}-value`"
      >
        {{ card.amount }}
      </p>
      <Button
        variant="link"
        size="xs"
        class="h-auto self-start p-0 text-xs font-normal text-muted-foreground hover:text-foreground"
        :aria-pressed="step === card.id"
        :aria-label="
          t('payouts.payables.steps.filterBy', { step: t(`payouts.payables.steps.${card.id}`) })
        "
        :data-testid="`payables-step-${card.id}-filter`"
        @click="toggleStep(card.id)"
      >
        {{ card.sub }}
        <Filter class="size-3" aria-hidden="true" />
      </Button>
    </div>
    <div class="flex flex-col gap-2 px-4 py-4" data-testid="payables-step-bills">
      <div class="flex items-start justify-between gap-2">
        <p class="pt-1 text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
          {{ t('payouts.payables.steps.bills') }}
        </p>
        <span
          class="flex size-7 shrink-0 items-center justify-center rounded-full bg-muted text-muted-foreground"
          aria-hidden="true"
        >
          <Receipt class="size-3.5" />
        </span>
      </div>
      <Skeleton v-if="bills.isPending.value" class="h-8 w-40" />
      <p
        v-else
        class="text-3xl leading-none tracking-tight tabular-nums"
        :class="billRows.length === 0 ? 'text-muted-foreground' : 'text-warning'"
        data-testid="payables-step-bills-value"
      >
        {{ money(billsTotal, billRows[0]?.total_amount.currency || kpiCurrency) }}
      </p>
      <Button
        variant="link"
        size="xs"
        class="h-auto self-start p-0 text-xs font-normal text-muted-foreground hover:text-foreground"
        data-testid="payables-step-bills-show"
        @click="emit('showBills')"
      >
        {{
          t(
            'payouts.payables.steps.billCount',
            { count: formatNumber(billRows.length, locale) },
            billRows.length,
          )
        }}
      </Button>
    </div>
  </Card>
</template>
