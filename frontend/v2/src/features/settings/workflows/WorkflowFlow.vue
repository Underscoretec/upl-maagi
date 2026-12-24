<script setup lang="ts">
import { ChevronRight, Lock } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { cn } from '@/lib/utils'
import type { StageKind } from './rules'

/** The process from left to right, with what is off for this agency crossed out. */
defineProps<{ steps: { id: string; name: string; kind: StageKind; on: boolean }[] }>()

const { t } = useI18n()

const STYLE: Record<StageKind, string> = {
  milestone: 'border-transparent bg-foreground text-background',
  optional: 'border-primary/30 bg-primary/10 text-primary-accent',
  state: 'border-border bg-background text-muted-foreground',
}
</script>

<template>
  <ol class="flex flex-wrap items-center gap-y-2">
    <li v-for="(step, index) in steps" :key="step.id" class="flex items-center">
      <ChevronRight v-if="index" class="mx-1 size-3.5 text-muted-foreground" aria-hidden="true" />
      <Badge
        variant="outline"
        :class="
          cn(
            'h-7 gap-1.5 px-3',
            STYLE[step.kind],
            !step.on && 'border-dashed bg-transparent text-muted-foreground line-through',
          )
        "
        :data-testid="`workflow-flow-${step.id}`"
        :data-on="step.on"
      >
        <Lock v-if="step.kind === 'milestone'" aria-hidden="true" />
        {{ step.name }}
        <span v-if="!step.on" class="sr-only">({{ t('settings.workflows.off') }})</span>
      </Badge>
    </li>
  </ol>
</template>
