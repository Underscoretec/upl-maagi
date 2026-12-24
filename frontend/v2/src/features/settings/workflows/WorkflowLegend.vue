<script setup lang="ts">
import { Lock } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { cn } from '@/lib/utils'
import { STEP_OFF_STYLE, STEP_STYLE } from './stepStyles'

/** What the colours of the process steps mean. */
const { t } = useI18n()

const KEYS = [
  { id: 'milestone', style: STEP_STYLE.milestone },
  { id: 'optional', style: STEP_STYLE.optional },
  { id: 'state', style: STEP_STYLE.state },
  { id: 'off', style: cn(STEP_STYLE.optional, STEP_OFF_STYLE) },
] as const
</script>

<template>
  <ul
    class="flex flex-wrap gap-x-6 gap-y-2 rounded-xl border bg-card px-5 py-3 text-sm"
    :aria-label="t('settings.workflows.legend.label')"
    data-testid="workflow-legend"
  >
    <li v-for="{ id, style } in KEYS" :key="id" class="flex items-center gap-2">
      <!-- A sample of the step itself; the words beside it carry the meaning. -->
      <Badge variant="outline" :class="cn('h-6 w-10 justify-center', style)" aria-hidden="true">
        <Lock v-if="id === 'milestone'" />
        <template v-else>Aa</template>
      </Badge>
      {{ t(`settings.workflows.legend.${id}`) }}
    </li>
  </ul>
</template>
