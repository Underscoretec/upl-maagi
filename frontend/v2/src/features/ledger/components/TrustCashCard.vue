<script setup lang="ts">
import { computed } from 'vue'
import { TriangleAlert } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Card, CardContent } from '@/components/ui/card'
import { formatMoney, type Money } from '@/lib/format'
import type { TrustBreakdown } from '../types'

/**
 * The cash held in trust, read two ways (old app: the trust breakdown): where
 * it came from, and for whom it is held. Lines that are usually zero show only
 * when they are not.
 */
const props = defineProps<{ trustCash: Money; breakdown?: TrustBreakdown }>()

const { t, locale } = useI18n()
type Line = { id: keyof TrustBreakdown; minus?: boolean; always?: boolean; warn?: boolean }
const CAME_FROM: Line[] = [
  { id: 'collected', always: true },
  { id: 'paid_to_owners', minus: true, always: true },
  { id: 'other_paid_out', minus: true },
]
const HELD_FOR: Line[] = [
  { id: 'owners_in_credit', always: true },
  { id: 'owners_owing' },
  { id: 'agency_earnings', always: true },
  { id: 'renter_credit', always: true },
  { id: 'deposits_held', always: true },
  { id: 'other_held' },
  { id: 'owner_opening_balances', minus: true },
  { id: 'lent_to_owners', minus: true },
  { id: 'under_review', minus: true },
  { id: 'unexplained', warn: true },
]
const shown = (lines: Line[]) =>
  lines.filter((line) => line.always || (props.breakdown?.[line.id]?.amount ?? 0) !== 0)
const groups = computed(() =>
  props.breakdown
    ? [
        { id: 'cameFrom', lines: shown(CAME_FROM) },
        { id: 'heldFor', lines: shown(HELD_FOR) },
      ]
    : [],
)
const negative = computed(() => props.trustCash.amount < 0)
const amount = (line: Line) => {
  const value = props.breakdown?.[line.id] ?? { amount: 0, currency: props.trustCash.currency }
  const text = formatMoney(
    { amount: Math.abs(value.amount), currency: value.currency },
    locale.value,
  )
  return line.minus ? `− ${text}` : text
}
</script>

<template>
  <Card class="gap-0 py-0" data-testid="ledger-trust">
    <CardContent class="grid gap-4 p-5">
      <div class="flex items-baseline justify-between gap-3">
        <h2 class="text-sm font-semibold">{{ t('ledger.trust.total') }}</h2>
        <p
          class="text-xl tabular-nums"
          :class="negative ? 'text-warning' : 'text-foreground'"
          data-testid="ledger-trust-total"
        >
          {{ formatMoney(trustCash, locale) }}
        </p>
      </div>
      <p
        v-if="negative"
        class="flex items-center gap-1.5 text-xs text-warning"
        data-testid="ledger-trust-warning"
      >
        <TriangleAlert class="size-3.5" aria-hidden="true" />
        {{ t('ledger.trust.warning') }}
      </p>
      <div v-if="groups.length" class="grid gap-4 md:grid-cols-2">
        <div v-for="group in groups" :key="group.id" class="grid content-start gap-1.5 text-sm">
          <p class="text-xs font-medium tracking-wide text-muted-foreground uppercase">
            {{ t(`ledger.trust.${group.id}`) }}
          </p>
          <div
            v-for="line in group.lines"
            :key="line.id"
            class="flex justify-between gap-3"
            :class="line.warn && 'text-warning'"
            :data-testid="`ledger-trust-${line.id}`"
          >
            <span :class="!line.warn && 'text-muted-foreground'">
              {{ t(`ledger.trust.lines.${line.id}`) }}
            </span>
            <span class="tabular-nums">{{ amount(line) }}</span>
          </div>
          <div class="mt-1 flex justify-between gap-3 border-t pt-1.5 font-medium">
            <span>= {{ t('ledger.trust.total') }}</span>
            <span class="tabular-nums">{{ formatMoney(trustCash, locale) }}</span>
          </div>
        </div>
      </div>
    </CardContent>
  </Card>
</template>
