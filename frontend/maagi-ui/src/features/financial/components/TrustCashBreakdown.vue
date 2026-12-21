<template>
  <!-- Trust cash held (Model B): client money the agency holds = collections −
       disbursements. Distinct from Net Balance (commission/P&L). A negative value
       is a data-integrity signal (disbursed more than collected in the records). -->
  <div
    data-testid="trust-cash"
    class="bg-white rounded-lg border p-4"
    :class="negative ? 'border-amber-300 bg-amber-50' : 'border-gray-200'"
  >
    <div class="flex items-center justify-between">
      <p class="text-sm text-gray-600">{{ $t('accounts.stats.trustCash') }}</p>
      <span v-if="negative" class="text-xs font-medium text-amber-700">
        {{ $t('accounts.stats.trustCashWarning') }}
      </span>
    </div>
    <p class="text-2xl font-bold tabular-nums" :class="negative ? 'text-amber-800' : 'text-gray-900'">
      {{ formatMoney(trustCash) }}
    </p>

    <div
      v-if="breakdown"
      data-testid="trust-breakdown"
      class="mt-4 grid grid-cols-1 md:grid-cols-2 gap-6 border-t border-gray-100 pt-3"
    >
      <div v-for="group in groups" :key="group.key" :data-testid="`trust-${group.key}`">
        <p class="mb-1 text-xs font-medium uppercase tracking-wide text-gray-500">{{ group.title }}</p>
        <ul class="divide-y divide-gray-100 text-sm">
          <li
            v-for="row in group.rows"
            :key="row.key"
            :data-testid="`trust-row-${row.key}`"
            class="flex items-baseline justify-between py-1"
            :class="row.key === 'unexplained' ? 'text-amber-800 font-medium' : ''"
          >
            <span :class="row.key === 'unexplained' ? '' : 'text-gray-600'">{{ row.label }}</span>
            <span class="tabular-nums" :class="row.key === 'unexplained' ? '' : 'text-gray-900'">
              {{ row.amount < 0 ? '−' : '' }}{{ formatMoney({ amount: Math.abs(row.amount), currency }) }}
            </span>
          </li>
          <li class="flex items-baseline justify-between py-1 font-semibold">
            <span class="text-gray-900">= {{ $t('accounts.trustBreakdown.total') }}</span>
            <span class="tabular-nums text-gray-900">{{ formatMoney(trustCash) }}</span>
          </li>
        </ul>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatMoney } from '@/utils/currency'
import type { AgencyTrustBreakdown, Money } from '@/types/account'

const props = defineProps<{
  trustCash: Money
  breakdown?: AgencyTrustBreakdown
}>()

const { t } = useI18n()

const negative = computed(() => (props.trustCash?.amount || 0) < 0)
const currency = computed(() => props.trustCash?.currency)

interface Row {
  key: string
  label: string
  amount: number
}

const groups = computed(() => {
  const b = props.breakdown
  if (!b) return []
  const row = (key: keyof AgencyTrustBreakdown, sign = 1): Row => ({
    key,
    label: t(`accounts.trustBreakdown.${key}`),
    amount: sign * (b[key]?.amount || 0)
  })
  // Lines that are zero and usually absent (other payments, other held amounts,
  // the difference) are left out so the common case stays short.
  const optional = (r: Row) => r.amount !== 0
  return [
    {
      key: 'came-from',
      title: t('accounts.trustBreakdown.cameFrom'),
      rows: [row('collected'), row('paidToOwners', -1), ...[row('otherPaidOut', -1)].filter(optional)]
    },
    {
      key: 'held-for',
      title: t('accounts.trustBreakdown.heldFor'),
      rows: [
        row('ownersInCredit'),
        ...[row('ownersOwing')].filter(optional),
        row('agencyEarnings'),
        row('renterCredit'),
        row('depositsHeld'),
        ...[row('otherHeld')].filter(optional),
        ...[row('ownerOpeningBalances', -1)].filter(optional),
        ...[row('lentToOwners', -1)].filter(optional),
        ...[row('underReview', -1)].filter(optional),
        ...[row('unexplained')].filter(optional)
      ]
    }
  ]
})
</script>
