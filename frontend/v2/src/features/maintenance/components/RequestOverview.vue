<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import { formatDateTime, formatMoney } from '@/lib/format'
import { categoryLabel } from '../display'
import type { RequestDetail } from '../requests/types'

/** What the request says: description and facts. Empty facts are left out. */
const props = defineProps<{ request: RequestDetail; contractor?: string }>()

const { t, te, locale } = useI18n()

const facts = computed(() => {
  const r = props.request
  const priority = `maintenance.requests.priorities.${r.priority}`
  const day = (value: string) => formatDateTime(value, locale.value)
  return Object.entries({
    category: r.category && categoryLabel(r.category, t),
    priority: te(priority) ? t(priority) : r.priority,
    location: r.location,
    accessInstructions: r.accessInstructions,
    requestedDate: day(r.reportedAt),
    preferredDate: day(r.preferredDate),
    preferredTime: r.preferredTime,
    estimatedCost: r.estimatedCost && formatMoney(r.estimatedCost, locale.value),
    actualCost: r.actualCost && formatMoney(r.actualCost, locale.value),
    approvedAt: day(r.approvedAt),
    completedAt: day(r.completedAt),
    contractor: props.contractor,
    completionNotes: r.completionNotes,
    updatedAt: day(r.updatedAt),
    requestId: r.id.slice(0, 8),
  }).filter((fact): fact is [string, string] => !!fact[1])
})
</script>

<template>
  <section
    class="@container grid gap-3 rounded-xl border bg-card p-3"
    data-testid="request-overview"
  >
    <h2 class="text-sm font-semibold">{{ t('maintenance.requests.detail.info') }}</h2>
    <p v-if="request.description" class="text-table whitespace-pre-line wrap-anywhere">
      {{ request.description }}
    </p>
    <dl class="grid gap-3 border-t pt-3 text-table @sm:grid-cols-2 @2xl:grid-cols-3">
      <div v-for="[key, value] in facts" :key="key" class="grid min-w-0 gap-0.5">
        <dt class="text-xs text-muted-foreground">
          {{ t(`maintenance.requests.detail.fields.${key}`) }}
        </dt>
        <dd class="font-medium wrap-anywhere">{{ value }}</dd>
      </div>
    </dl>
  </section>
</template>
