<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import { Card } from '@/components/ui/card'

/** The steps a payment goes through (old app: the side panel), for reading only. */
const { t } = useI18n()

const STEPS = ['flagged', 'received', 'reconciled', 'allocated', 'matched', 'compensated'] as const
</script>

<template>
  <Card class="gap-3 p-4" data-testid="collections-workflow">
    <h2 class="text-sm font-semibold">{{ t('collections.workflow.title') }}</h2>
    <ol class="grid gap-3">
      <li v-for="(step, index) in STEPS" :key="step" class="flex gap-3">
        <span
          class="flex size-6 flex-none items-center justify-center rounded-full bg-primary/10 text-xs font-semibold text-primary"
          aria-hidden="true"
        >
          {{ index + 1 }}
        </span>
        <div>
          <p class="text-sm font-medium">{{ t(`collections.workflow.steps.${step}`) }}</p>
          <p class="text-xs text-muted-foreground">{{ t(`collections.workflow.hints.${step}`) }}</p>
        </div>
      </li>
    </ol>
  </Card>
</template>
