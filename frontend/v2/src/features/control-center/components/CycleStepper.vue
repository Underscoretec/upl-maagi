<script setup lang="ts">
import { computed } from 'vue'
import { Check, TriangleAlert } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Card, CardContent } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { formatNumber } from '@/lib/format'
import { stepStates, type StepState } from '../display'
import type { CycleStep } from '../types'

/** The month's six steps, from invoices issued to payouts cleared (old app: the stepper). */
const props = defineProps<{ steps: CycleStep[]; loading?: boolean }>()

const { t, te, locale } = useI18n()

const rows = computed(() => stepStates(props.steps))
const name = (key: string) => {
  const path = `controlCenter.cycle.steps.${key}`
  return te(path) ? t(path) : key
}
const status = (state: StepState, count: number) =>
  state === 'done'
    ? t('controlCenter.cycle.done')
    : t(`controlCenter.cycle.${state}`, { count: formatNumber(count, locale.value) }, count)
</script>

<template>
  <Card class="gap-0 py-0" data-testid="control-cycle">
    <CardContent class="grid gap-4 p-5">
      <h2 class="text-sm font-semibold">{{ t('controlCenter.cycle.title') }}</h2>
      <div v-if="loading" class="grid grid-cols-2 gap-4 sm:grid-cols-6">
        <Skeleton v-for="i in 6" :key="i" class="h-14" />
      </div>
      <p v-else-if="rows.length === 0" class="text-sm text-muted-foreground">
        {{ t('controlCenter.cycle.empty') }}
      </p>
      <ol v-else class="grid grid-cols-1 gap-4 sm:grid-cols-3 lg:grid-cols-6">
        <li
          v-for="(step, index) in rows"
          :key="step.key"
          class="flex items-start gap-3 lg:flex-col lg:items-center lg:text-center"
          :data-testid="`control-step-${step.key}`"
          :data-state="step.state"
        >
          <span
            class="flex size-8 shrink-0 items-center justify-center rounded-full text-sm font-semibold"
            :class="{
              'bg-success/15 text-success': step.state === 'done',
              'bg-info/15 text-info ring-2 ring-info/40': step.state === 'current',
              'bg-warning/15 text-warning': step.state === 'attention',
            }"
            aria-hidden="true"
          >
            <Check v-if="step.state === 'done'" class="size-4" />
            <TriangleAlert v-else-if="step.state === 'attention'" class="size-4" />
            <span v-else>{{ index + 1 }}</span>
          </span>
          <div class="min-w-0">
            <p class="text-sm font-medium">{{ name(step.key) }}</p>
            <p
              class="text-xs"
              :class="{
                'text-success': step.state === 'done',
                'text-info': step.state === 'current',
                'text-warning': step.state === 'attention',
              }"
            >
              {{ status(step.state, step.count) }}
            </p>
          </div>
        </li>
      </ol>
    </CardContent>
  </Card>
</template>
