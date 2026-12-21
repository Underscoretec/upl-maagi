<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import { cn } from 'cn'
import { Stepper, StepperItem, StepperTitle, StepperTrigger } from '@/components/ui/stepper'
import type { Step } from '../schema'

/**
 * The steps as bars (the shadcn Stepper, restyled for the mockup); earlier
 * steps can be revisited by clicking them, later ones can't be reached yet.
 */
const props = defineProps<{ current: number; steps: readonly Step[] }>()
const emit = defineEmits<{ go: [step: number] }>()

const { t } = useI18n()

const label = (step: Step) => t(`properties.create.steps.${step}`)
</script>

<template>
  <nav :aria-label="t('properties.create.steps.label')">
    <!-- Stepper steps count from 1; the form's from 0. -->
    <Stepper
      :model-value="current + 1"
      :linear="false"
      class="grid gap-2"
      :style="{ gridTemplateColumns: `repeat(${props.steps.length}, minmax(0, 1fr))` }"
      @update:model-value="(step) => step && emit('go', step - 1)"
    >
      <StepperItem
        v-for="(step, index) in props.steps"
        :key="step"
        :step="index + 1"
        :disabled="index >= current"
        class="min-w-0"
      >
        <StepperTrigger
          class="group grid w-full gap-2 rounded-sm p-0 text-left focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none disabled:cursor-default"
          :data-testid="`step-${step}`"
        >
          <StepperTitle
            :class="
              cn(
                'truncate text-xs font-normal',
                index <= current ? 'text-foreground' : 'text-muted-foreground',
                index < current && 'group-hover:underline',
              )
            "
          >
            <span class="sr-only">{{ index + 1 }}. </span>{{ label(step) }}
          </StepperTitle>
          <span
            :class="cn('h-1.5 rounded-full', index <= current ? 'bg-primary' : 'bg-muted')"
            aria-hidden="true"
          />
        </StepperTrigger>
      </StepperItem>
    </Stepper>
  </nav>
</template>
