<script setup lang="ts">
import type { Component } from 'vue'
import { FilePlus2, FileSearch, MailCheck, Send } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import StatCard from '@/components/StatCard.vue'
import { formatNumber } from '@/lib/format'
import type { StatementBucket } from '../types'

/**
 * Where the month's statements stand (old app: the four count cards). Each card
 * filters the table; a second click clears it.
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
  <div
    class="grid grid-cols-2 gap-3 xl:grid-cols-4"
    :aria-label="t('statements.kpi.label')"
    role="group"
    data-testid="statements-kpis"
  >
    <StatCard
      v-for="card in CARDS"
      :key="card.id"
      :label="t(`statements.kpi.${card.id}`)"
      :value="formatNumber(counts[card.id], locale)"
      :icon="card.icon"
      :tone="counts[card.id] === 0 ? 'text-muted-foreground' : card.tone"
      :loading="loading"
      :pressed="active === card.id"
      :action-text="t(`statements.kpi.${card.id}Sub`)"
      :action-testid="`statements-kpi-${card.id}-filter`"
      :link-label="t('statements.kpi.filterBy', { label: t(`statements.kpi.${card.id}`) })"
      :value-testid="`statements-kpi-${card.id}-value`"
      :data-testid="`statements-kpi-${card.id}`"
      @action="emit('toggle', card.id)"
    />
  </div>
</template>
