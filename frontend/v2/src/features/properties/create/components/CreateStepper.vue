<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import { cn } from 'cn'
import type { Step } from '../schema'

/** The steps as bars; earlier steps can be revisited by clicking them. */
const props = defineProps<{ current: number; steps: readonly Step[] }>()
const emit = defineEmits<{ go: [step: number] }>()

const { t } = useI18n()

const label = (step: Step) => t(`properties.create.steps.${step}`)
</script>

<template>
  <nav :aria-label="t('properties.create.steps.label')">
    <ol
      class="grid gap-2"
      :style="{ gridTemplateColumns: `repeat(${props.steps.length}, minmax(0, 1fr))` }"
    >
      <li v-for="(step, index) in props.steps" :key="step">
        <button
          type="button"
          class="group grid w-full gap-2 text-left disabled:cursor-default"
          :disabled="index >= props.current"
          :aria-current="index === props.current ? 'step' : undefined"
          :data-testid="`step-${step}`"
          @click="emit('go', index)"
        >
          <span
            :class="
              cn(
                'truncate text-xs',
                index <= props.current ? 'text-foreground' : 'text-muted-foreground',
                index < props.current && 'group-hover:underline',
              )
            "
          >
            <span class="sr-only">{{ index + 1 }}. </span>{{ label(step) }}
          </span>
          <span
            :class="cn('h-1.5 rounded-full', index <= props.current ? 'bg-primary' : 'bg-muted')"
            aria-hidden="true"
          />
        </button>
      </li>
    </ol>
  </nav>
</template>
