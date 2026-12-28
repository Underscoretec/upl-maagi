<script setup lang="ts">
import { cn } from 'cn'
import { useI18n } from 'vue-i18n'
import { Stepper, StepperItem, StepperTitle } from '@/components/ui/stepper'

/**
 * How far a record has got: the shadcn Stepper as bars, for reading only.
 * `current` counts from 0; the steps before it are done.
 */
defineProps<{ label: string; current: number; steps: { id: string; label: string }[] }>()

const { t } = useI18n()
/** The stepper's own announcement is in English only. */
const announce = (step: number, total: number) => t('common.stepOf', { step, total })
</script>

<template>
  <nav :aria-label="label">
    <Stepper
      :model-value="current + 1"
      :announce="announce"
      class="grid gap-2"
      :style="{ gridTemplateColumns: `repeat(${steps.length}, minmax(0, 1fr))` }"
    >
      <StepperItem
        v-for="(step, index) in steps"
        :key="step.id"
        :step="index + 1"
        class="grid min-w-0 content-start gap-2"
        :aria-current="index === current ? 'step' : undefined"
        :data-testid="`progress-${step.id}`"
      >
        <span
          :class="cn('h-1.5 rounded-full', index <= current ? 'bg-primary' : 'bg-muted')"
          aria-hidden="true"
        />
        <StepperTitle
          :class="
            cn(
              'truncate text-xs',
              index === current
                ? 'font-medium text-foreground'
                : 'font-normal text-muted-foreground',
            )
          "
        >
          {{ step.label }}
        </StepperTitle>
      </StepperItem>
    </Stepper>
  </nav>
</template>
