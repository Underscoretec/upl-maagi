<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import { Card, CardContent } from '@/components/ui/card'
import { formatDate, formatMoney } from '@/lib/format'
import { cashFlowLabel } from '../display'
import type { PeriodSummary } from '../types'

/** Trust cash in and out over the period, from what was held at its start to its end. */
defineProps<{ summary: PeriodSummary }>()

const { t, te, locale } = useI18n()
</script>

<template>
  <Card v-if="summary.cash_flow" class="gap-0 py-0" data-testid="ledger-cash-flow">
    <CardContent class="grid gap-4 p-5">
      <div>
        <h2 class="text-sm font-semibold">{{ t('ledger.cashFlow.title') }}</h2>
        <p class="text-xs text-muted-foreground">{{ t('ledger.cashFlow.subtitle') }}</p>
      </div>
      <div class="grid gap-4 md:grid-cols-2">
        <div
          v-for="side in ['in', 'out'] as const"
          :key="side"
          class="grid content-start gap-2 rounded-lg border p-4"
          :data-testid="`ledger-cash-${side}`"
        >
          <div class="flex items-baseline justify-between gap-3">
            <p class="text-sm font-medium">
              {{ side === 'in' ? t('ledger.cashFlow.moneyIn') : t('ledger.cashFlow.moneyOut') }}
            </p>
            <p class="tabular-nums" :class="side === 'in' ? 'text-success' : 'text-destructive'">
              {{
                formatMoney(
                  side === 'in' ? summary.cash_flow.money_in : summary.cash_flow.money_out,
                  locale,
                )
              }}
            </p>
          </div>
          <ul
            v-if="
              (side === 'in' ? summary.cash_flow.in_lines : summary.cash_flow.out_lines)?.length
            "
            class="grid gap-1 text-sm"
          >
            <li
              v-for="line in side === 'in'
                ? summary.cash_flow.in_lines
                : summary.cash_flow.out_lines"
              :key="line.category"
              class="flex justify-between gap-3"
            >
              <span class="text-muted-foreground">{{ cashFlowLabel(t, te, line.category) }}</span>
              <span class="tabular-nums">{{ formatMoney(line.amount, locale) }}</span>
            </li>
          </ul>
          <p v-else class="text-sm text-muted-foreground">{{ t('ledger.cashFlow.none') }}</p>
        </div>
      </div>
      <dl
        class="grid grid-cols-2 gap-3 rounded-lg bg-muted/50 p-3 text-sm sm:grid-cols-4"
        data-testid="ledger-cash-strip"
      >
        <div>
          <dt class="text-xs text-muted-foreground">
            {{ t('ledger.cashFlow.heldOn', { date: formatDate(summary.period_start, locale) }) }}
          </dt>
          <dd class="tabular-nums">{{ formatMoney(summary.cash_flow.opening_cash, locale) }}</dd>
        </div>
        <div>
          <dt class="text-xs text-muted-foreground">{{ t('ledger.cashFlow.moneyIn') }}</dt>
          <dd class="text-success tabular-nums">
            + {{ formatMoney(summary.cash_flow.money_in, locale) }}
          </dd>
        </div>
        <div>
          <dt class="text-xs text-muted-foreground">{{ t('ledger.cashFlow.moneyOut') }}</dt>
          <dd class="text-destructive tabular-nums">
            − {{ formatMoney(summary.cash_flow.money_out, locale) }}
          </dd>
        </div>
        <div>
          <dt class="text-xs text-muted-foreground">
            {{ t('ledger.cashFlow.heldOn', { date: formatDate(summary.period_end, locale) }) }}
          </dt>
          <dd class="font-medium tabular-nums">
            {{ formatMoney(summary.cash_flow.closing_cash, locale) }}
          </dd>
        </div>
      </dl>
    </CardContent>
  </Card>
</template>
