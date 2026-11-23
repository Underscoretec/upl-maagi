<script setup lang="ts">
/**
 * ExpenseTimeline — chronological audit view of an expense's lifecycle.
 *
 * Ported from maagi-ui POC, rewritten for maagi-ui-final conventions
 * (i18next-vue + lucide + design tokens).
 *
 * The backend does not (yet) return a full event log, so we reconstruct the
 * timeline from the timestamps already on `Expense`:
 *   created_at → submitted (if status ≠ draft)
 *              → approved_at / rejected_at
 *              → paid_date / voided (via status)
 */
import { computed, type Component } from 'vue'
import { useTranslation } from 'i18next-vue'
import {
  FilePen,
  Send,
  CheckCircle2,
  XCircle,
  DollarSign,
  Ban,
} from 'lucide-vue-next'

import { formatDateTime } from '@/utils/formatDateTime'
import type { Expense } from '@/types/expense'

const props = defineProps<{
  expense: Expense
}>()

const { t } = useTranslation()

interface TimelineEvent {
  label: string
  timestamp: string
  dotClass: string
  icon: Component
  note?: string
}

const timelineEvents = computed((): TimelineEvent[] => {
  const events: TimelineEvent[] = []
  const e = props.expense

  events.push({
    label: t('expenses.timeline.created', 'Draft created'),
    timestamp: e.created_at,
    dotClass: 'bg-muted text-muted-foreground',
    icon: FilePen,
  })

  if (e.status !== 'draft') {
    events.push({
      label: t('expenses.timeline.submitted', 'Submitted for approval'),
      timestamp: e.updated_at,
      dotClass: 'bg-amber-500/15 text-amber-700 dark:text-amber-400',
      icon: Send,
    })
  }

  if (e.approved_at) {
    events.push({
      label: t('expenses.timeline.approved', 'Approved'),
      timestamp: e.approved_at,
      dotClass: 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-400',
      icon: CheckCircle2,
    })
  }

  if (e.rejected_at) {
    events.push({
      label: t('expenses.timeline.rejected', 'Rejected'),
      timestamp: e.rejected_at,
      dotClass: 'bg-destructive/15 text-destructive',
      icon: XCircle,
      note: e.rejection_note,
    })
  }

  if (e.paid_date) {
    events.push({
      label: t('expenses.timeline.paid', 'Marked paid'),
      timestamp: e.paid_date,
      dotClass: 'bg-primary-700/15 text-primary-700',
      icon: DollarSign,
    })
  }

  if (e.status === 'voided') {
    const voidReason =
      typeof e.metadata?.void_reason === 'string' ? e.metadata.void_reason : undefined
    events.push({
      label: t('expenses.timeline.voided', 'Voided'),
      timestamp: e.updated_at,
      dotClass: 'bg-muted text-muted-foreground',
      icon: Ban,
      note: voidReason,
    })
  }

  return events
})

function formatTimestamp(iso: string | undefined | null): string {
  if (!iso) return '—'
  const { date, time } = formatDateTime(iso)
  return `${date} · ${time}`
}
</script>

<template>
  <ol
    class="relative space-y-4 border-l border-border pl-5"
    :aria-label="t('expenses.timeline.ariaLabel', 'Expense lifecycle timeline')"
  >
    <li
      v-for="(event, idx) in timelineEvents"
      :key="idx"
      class="relative"
    >
      <span
        class="absolute -left-[1.4rem] top-0 flex h-5 w-5 items-center justify-center rounded-full ring-2 ring-card"
        :class="event.dotClass"
        aria-hidden="true"
      >
        <component :is="event.icon" class="h-3 w-3" />
      </span>
      <div class="pl-1">
        <p class="text-sm font-medium text-foreground">{{ event.label }}</p>
        <time class="block text-xs text-muted-foreground" :datetime="event.timestamp">
          {{ formatTimestamp(event.timestamp) }}
        </time>
        <p
          v-if="event.note"
          class="mt-0.5 text-xs italic text-muted-foreground"
        >
          {{ event.note }}
        </p>
      </div>
    </li>
  </ol>
</template>
