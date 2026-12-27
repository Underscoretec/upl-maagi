<script setup lang="ts">
import { ArrowUpRight, CircleCheck, HandCoins, Wallet, type LucideIcon } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { formatMoney, formatNumber } from '@/lib/format'
import type { RenterBucket, StatementMoney } from '../types'

/**
 * The renters' balances today (old app: the Renters tab's count cards), in
 * the owners' strip style: who owes and who is up to date (each filters the
 * table) and how much is owed in all.
 */
defineProps<{
  counts: Record<RenterBucket, number>
  owed: StatementMoney
  loading?: boolean
  active: RenterBucket | null
}>()
const emit = defineEmits<{ toggle: [bucket: RenterBucket] }>()

const { t, locale } = useI18n()

const CARDS: { id: RenterBucket; icon: LucideIcon; tone: string }[] = [
  { id: 'owes', icon: HandCoins, tone: 'text-warning' },
  { id: 'upToDate', icon: CircleCheck, tone: 'text-success' },
]
</script>

<template>
  <Card
    class="grid grid-cols-1 gap-0 divide-y py-0 sm:grid-cols-3 sm:divide-x sm:divide-y-0"
    :aria-label="t('statements.renters.kpi.label')"
    role="group"
    data-testid="renter-statements-kpis"
  >
    <div
      v-for="card in CARDS"
      :key="card.id"
      class="flex flex-col gap-2 px-4 py-4"
      :class="active === card.id && 'bg-muted/50'"
      :data-testid="`renter-statements-kpi-${card.id}`"
    >
      <div class="flex items-start justify-between gap-2">
        <p class="pt-1 text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
          {{ t(`statements.renters.kpi.${card.id}`) }}
        </p>
        <span
          class="flex size-7 shrink-0 items-center justify-center rounded-full bg-muted text-muted-foreground"
          aria-hidden="true"
        >
          <component :is="card.icon" class="size-3.5" />
        </span>
      </div>
      <Skeleton v-if="loading" class="h-8 w-16" />
      <p
        v-else
        class="text-3xl leading-none tracking-tight tabular-nums"
        :class="counts[card.id] === 0 ? 'text-muted-foreground' : card.tone"
        :data-testid="`renter-statements-kpi-${card.id}-value`"
      >
        {{ formatNumber(counts[card.id], locale) }}
      </p>
      <Button
        variant="link"
        size="xs"
        class="h-auto justify-start p-0 text-left text-xs font-normal whitespace-normal text-muted-foreground hover:text-foreground"
        :aria-pressed="active === card.id"
        :aria-label="
          t('statements.kpi.filterBy', { label: t(`statements.renters.kpi.${card.id}`) })
        "
        :data-testid="`renter-statements-kpi-${card.id}-filter`"
        @click="emit('toggle', card.id)"
      >
        {{ t(`statements.renters.kpi.${card.id}Sub`) }}
        <ArrowUpRight class="size-3 shrink-0" aria-hidden="true" />
      </Button>
    </div>

    <div class="flex flex-col gap-2 px-4 py-4" data-testid="renter-statements-kpi-owed">
      <div class="flex items-start justify-between gap-2">
        <p class="pt-1 text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
          {{ t('statements.renters.kpi.owed') }}
        </p>
        <span
          class="flex size-7 shrink-0 items-center justify-center rounded-full bg-muted text-muted-foreground"
          aria-hidden="true"
        >
          <Wallet class="size-3.5" />
        </span>
      </div>
      <Skeleton v-if="loading" class="h-8 w-28" />
      <p
        v-else
        class="text-3xl leading-none tracking-tight tabular-nums"
        :class="owed.amount > 0 ? 'text-foreground' : 'text-muted-foreground'"
        data-testid="renter-statements-kpi-owed-value"
      >
        {{ formatMoney(owed, locale) }}
      </p>
      <p class="text-xs text-muted-foreground">{{ t('statements.renters.kpi.owedSub') }}</p>
    </div>
  </Card>
</template>
