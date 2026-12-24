<script setup lang="ts">
import { ChevronRight, Lock } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { cn } from '@/lib/utils'
import type { StageKind } from './rules'
import { STEP_OFF_STYLE, STEP_STYLE } from './stepStyles'

/** The process from left to right, with what is off for this agency crossed out. */
defineProps<{ steps: { id: string; name: string; kind: StageKind; on: boolean }[] }>()

const { t } = useI18n()
</script>

<template>
  <ol class="flex flex-wrap items-center gap-y-2">
    <li v-for="(step, index) in steps" :key="step.id" class="flex items-center">
      <ChevronRight v-if="index" class="mx-1 size-3.5 text-muted-foreground" aria-hidden="true" />
      <Badge
        variant="outline"
        :class="cn('h-7 gap-1.5 px-3', STEP_STYLE[step.kind], !step.on && STEP_OFF_STYLE)"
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
