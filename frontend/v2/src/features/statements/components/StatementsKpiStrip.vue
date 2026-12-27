<script setup lang="ts">
import type { Component } from 'vue'
import { ArrowUpRight, FilePlus2, FileSearch, MailCheck, Send } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { formatNumber } from '@/lib/format'
import type { StatementBucket } from '../types'

/**
 * Where the month's statements stand (old app: the four count cards), in the
 * Payment center's strip style. Each card filters the table; a second click
 * clears it.
 */
defineProps<{
  counts: Record<StatementBucket, number>
  loading?: boolean
  active: StatementBucket | null
}>()
const emit = defineEmits<{ toggle: [bucket: StatementBucket] }>()

const { t, locale } = useI18n()

const CARDS: { id: StatementBucket; icon: Component; tone: string }[] = [
  { id: 'none', icon: FilePlus2, tone: 'text-foreground' },
  { id: 'review', icon: FileSearch, tone: 'text-warning' },
  { id: 'ready', icon: Send, tone: 'text-info' },
  { id: 'sent', icon: MailCheck, tone: 'text-success' },
]
</script>

<template>
  <Card
    class="grid grid-cols-1 gap-0 divide-y py-0 sm:grid-cols-2 sm:divide-y-0 xl:grid-cols-4 xl:divide-x"
    :aria-label="t('statements.kpi.label')"
    role="group"
    data-testid="statements-kpis"
  >
    <div
      v-for="card in CARDS"
      :key="card.id"
      class="flex flex-col gap-2 px-4 py-4"
      :class="active === card.id && 'bg-muted/50'"
      :data-testid="`statements-kpi-${card.id}`"
    >
      <div class="flex items-start justify-between gap-2">
        <p class="pt-1 text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
          {{ t(`statements.kpi.${card.id}`) }}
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
        :data-testid="`statements-kpi-${card.id}-value`"
      >
        {{ formatNumber(counts[card.id], locale) }}
      </p>
      <Button
        variant="link"
        size="xs"
        class="h-auto justify-start p-0 text-left text-xs font-normal whitespace-normal text-muted-foreground hover:text-foreground"
        :aria-pressed="active === card.id"
        :aria-label="t('statements.kpi.filterBy', { label: t(`statements.kpi.${card.id}`) })"
        :data-testid="`statements-kpi-${card.id}-filter`"
        @click="emit('toggle', card.id)"
      >
        {{ t(`statements.kpi.${card.id}Sub`) }}
        <ArrowUpRight class="size-3 shrink-0" aria-hidden="true" />
      </Button>
    </div>
  </Card>
</template>
