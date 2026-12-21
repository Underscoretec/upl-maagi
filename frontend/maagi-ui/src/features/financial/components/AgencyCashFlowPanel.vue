<template>
  <section
    v-if="cashFlow"
    data-testid="agency-cash-flow"
    class="mb-6 bg-white rounded-lg border border-gray-200 p-4"
  >
    <div class="mb-3">
      <h3 class="text-sm font-semibold text-gray-900">{{ $t('accounts.cashFlow.title') }}</h3>
      <p class="text-xs text-gray-500">{{ $t('accounts.cashFlow.subtitle') }}</p>
    </div>

    <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
      <div v-for="side in sides" :key="side.key" :data-testid="`cash-flow-${side.key}`">
        <div class="flex items-baseline justify-between border-b border-gray-200 pb-1 mb-1">
          <p class="text-sm font-medium" :class="side.labelClass">{{ side.label }}</p>
          <p class="text-sm font-semibold tabular-nums" :class="side.labelClass">
            {{ side.sign }}{{ formatMoney(side.total) }}
          </p>
        </div>
        <ul v-if="side.lines.length" class="divide-y divide-gray-100">
          <li
            v-for="line in side.lines"
            :key="line.category"
            class="flex items-baseline justify-between py-1 text-sm"
          >
            <span class="text-gray-600">{{ categoryLabel(line.category) }}</span>
            <span class="tabular-nums text-gray-900">{{ formatMoney(line.amount) }}</span>
          </li>
        </ul>
        <p v-else class="py-1 text-sm text-gray-400">{{ $t('accounts.cashFlow.none') }}</p>
      </div>
    </div>

    <!-- Opening + in − out = closing -->
    <dl
      data-testid="cash-flow-reconciliation"
      class="mt-4 grid grid-cols-2 sm:grid-cols-4 gap-3 rounded-md bg-gray-50 px-3 py-2 text-sm"
    >
      <div>
        <dt class="text-xs text-gray-500">{{ $t('accounts.cashFlow.cashHeldOn', { date: formatDay(periodStart) }) }}</dt>
        <dd class="tabular-nums text-gray-900">{{ formatMoney(cashFlow.openingCash) }}</dd>
      </div>
      <div>
        <dt class="text-xs text-gray-500">{{ $t('accounts.cashFlow.moneyIn') }}</dt>
        <dd class="tabular-nums text-green-800">+{{ formatMoney(cashFlow.moneyIn) }}</dd>
      </div>
      <div>
        <dt class="text-xs text-gray-500">{{ $t('accounts.cashFlow.moneyOut') }}</dt>
        <dd class="tabular-nums text-red-800">−{{ formatMoney(cashFlow.moneyOut) }}</dd>
      </div>
      <div>
        <dt class="text-xs text-gray-500">{{ $t('accounts.cashFlow.cashHeldOn', { date: formatDay(periodEnd) }) }}</dt>
        <dd data-testid="cash-flow-closing" class="font-semibold tabular-nums text-gray-900">
          {{ formatMoney(cashFlow.closingCash) }}
        </dd>
      </div>
    </dl>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatMoney } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import type { AgencyCashFlow } from '@/types/account'

const props = defineProps<{
  cashFlow?: AgencyCashFlow | null
  periodStart: string
  periodEnd: string
}>()

const { t, te } = useI18n()

const sides = computed(() => {
  const cf = props.cashFlow
  if (!cf) return []
  return [
    { key: 'in', label: t('accounts.cashFlow.moneyIn'), sign: '+', total: cf.moneyIn, lines: cf.inLines, labelClass: 'text-green-700' },
    { key: 'out', label: t('accounts.cashFlow.moneyOut'), sign: '−', total: cf.moneyOut, lines: cf.outLines, labelClass: 'text-red-700' }
  ]
})

// Known cash categories have their own label; any other falls back to the ledger
// movement label, then to the category itself.
function categoryLabel(category: string): string {
  for (const key of [`accounts.cashFlow.category.${category}`, `accounts.movementCategory.${category}`]) {
    if (te(key)) return t(key)
  }
  return category.replace(/_/g, ' ')
}

function formatDay(day: string): string {
  return formatCalendarDate(day)
}
</script>
