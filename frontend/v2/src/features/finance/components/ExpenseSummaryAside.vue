<script setup lang="ts">
import { computed } from 'vue'
import { ReceiptText } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { useExpenseSummary } from '../composables/useExpenseSummary'

/**
 * Beside the form on wide screens: what has been entered, filling in as you go.
 * A step not reached yet adds nothing, so defaults don't look like choices.
 */
const props = defineProps<{ reached: number }>()
const { t } = useI18n()
const sections = useExpenseSummary()

const rows = computed(() =>
  sections.value.filter((s) => s.step <= props.reached).flatMap((section) => section.rows),
)
const amount = computed(() => rows.value.find((row) => row.id === 'amount')?.value)
/** The amount stands on its own; the bearer alone (a default) is not "entered". */
const listed = computed(() =>
  rows.value.filter((row) => !['amount', 'description'].includes(row.id)),
)
const description = computed(() => rows.value.find((row) => row.id === 'description')?.value)
</script>

<template>
  <aside
    class="min-w-0 grid-cols-1 content-start gap-4 rounded-xl border bg-card p-4"
    aria-labelledby="expense-summary-title"
    data-testid="expense-summary"
  >
    <h2 id="expense-summary-title" class="flex items-center gap-2 text-table font-medium">
      <ReceiptText class="size-4 text-muted-foreground" aria-hidden="true" />
      {{ t('finance.create.summary.title') }}
    </h2>

    <div class="grid gap-1 rounded-lg bg-primary/5 p-3">
      <span v-if="amount" class="text-xl font-semibold wrap-anywhere tabular-nums">
        {{ amount }}
      </span>
      <span v-else class="text-table text-muted-foreground">
        {{ t('finance.create.summary.noAmount') }}
      </span>
      <span v-if="description" class="line-clamp-2 text-table wrap-anywhere text-muted-foreground">
        {{ description }}
      </span>
    </div>

    <p v-if="listed.length === 0" class="text-table text-muted-foreground">
      {{ t('finance.create.summary.empty') }}
    </p>
    <dl v-else class="grid gap-2.5 text-table">
      <div v-for="row in listed" :key="row.id" class="flex items-baseline justify-between gap-3">
        <dt class="shrink-0 text-muted-foreground">{{ row.label }}</dt>
        <dd class="min-w-0 text-right font-medium wrap-anywhere">{{ row.value }}</dd>
      </div>
    </dl>
  </aside>
</template>
