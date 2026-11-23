<template>
  <ol class="relative border-l border-gray-200 space-y-4 pl-5" :aria-label="t('expenses.timeline.ariaLabel')">
    <li
      v-for="(event, idx) in timelineEvents"
      :key="idx"
      class="relative"
    >
      <!-- Dot -->
      <span
        class="absolute -left-6 flex h-5 w-5 items-center justify-center rounded-full"
        :class="event.dotClass"
        aria-hidden="true"
      >
        <component :is="event.icon" class="h-3 w-3" />
      </span>

      <div class="ml-1">
        <p class="text-sm font-medium text-gray-900">{{ event.label }}</p>
        <time
          class="text-xs text-gray-500"
          :datetime="event.timestamp"
        >
          {{ formatDate(event.timestamp) }}
        </time>
        <p v-if="event.note" class="text-xs text-gray-600 mt-0.5 italic">{{ event.note }}</p>
      </div>
    </li>
  </ol>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  PencilIcon,
  PaperAirplaneIcon,
  CheckCircleIcon,
  XCircleIcon,
  CurrencyDollarIcon,
  NoSymbolIcon,
} from '@heroicons/vue/24/outline'
import type { Expense } from '../types/expense'

const props = defineProps<{
  expense: Expense
}>()

const { t } = useI18n()

interface TimelineEvent {
  label: string
  timestamp: string
  dotClass: string
  icon: typeof PencilIcon
  note?: string
}

const timelineEvents = computed((): TimelineEvent[] => {
  const events: TimelineEvent[] = []
  const e = props.expense

  events.push({
    label: t('expenses.timeline.created'),
    timestamp: e.created_at,
    dotClass: 'bg-gray-200 text-gray-600',
    icon: PencilIcon,
  })

  if (e.status !== 'draft') {
    events.push({
      label: t('expenses.timeline.submitted'),
      timestamp: e.updated_at,
      dotClass: 'bg-amber-100 text-amber-700',
      icon: PaperAirplaneIcon,
    })
  }

  if (e.approved_at) {
    events.push({
      label: t('expenses.timeline.approved'),
      timestamp: e.approved_at,
      dotClass: 'bg-green-100 text-green-700',
      icon: CheckCircleIcon,
    })
  }

  if (e.rejected_at) {
    events.push({
      label: t('expenses.timeline.rejected'),
      timestamp: e.rejected_at,
      dotClass: 'bg-red-100 text-red-700',
      icon: XCircleIcon,
      note: e.rejection_note,
    })
  }

  if (e.paid_date) {
    events.push({
      label: t('expenses.timeline.paid'),
      timestamp: e.paid_date,
      dotClass: 'bg-blue-100 text-blue-700',
      icon: CurrencyDollarIcon,
    })
  }

  if (e.status === 'voided') {
    events.push({
      label: t('expenses.timeline.voided'),
      timestamp: e.updated_at,
      dotClass: 'bg-gray-300 text-gray-600',
      icon: NoSymbolIcon,
    })
  }

  return events
})

function formatDate(iso: string): string {
  return new Date(iso).toLocaleString(undefined, {
    dateStyle: 'medium',
    timeStyle: 'short',
  })
}
</script>
