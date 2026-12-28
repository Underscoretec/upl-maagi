<script setup lang="ts">
import { Check } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { cn } from 'cn'
import { Stepper, StepperItem, StepperTitle, StepperTrigger } from '@/components/ui/stepper'
import { EXPENSE_STEPS } from '../composables/useExpenseWizard'

/**
 * The four steps: numbered, joined by a line, ticked once passed; across the
 * top on a narrow screen, down the side on a wide one. A step already reached
 * can be opened by clicking it.
 */
defineProps<{ current: number; reached: number }>()
const emit = defineEmits<{ go: [step: number] }>()

const { t } = useI18n()
</script>

<template>
  <nav :aria-label="t('finance.create.steps.label')">
    <p class="sr-only" role="status" data-testid="expense-step-count">
      {{ t('finance.create.steps.count', { current: current + 1, total: EXPENSE_STEPS.length }) }}
    </p>
    <!-- Stepper steps count from 1; the form's from 0. -->
    <Stepper
      :model-value="current + 1"
      :linear="false"
      :announce="false"
      class="grid w-full grid-cols-4 gap-0 @3xl:grid-cols-1 @3xl:gap-5"
      @update:model-value="(step) => step && emit('go', step - 1)"
    >
      <StepperItem
        v-for="(id, index) in EXPENSE_STEPS"
        :key="id"
        :step="index + 1"
        :disabled="index > reached"
        class="relative flex min-w-0 flex-col items-stretch gap-0"
        :aria-current="index === current ? 'step' : undefined"
      >
        <!-- The line from the step before. -->
        <span
          v-if="index > 0"
          aria-hidden="true"
          :class="
            cn(
              'absolute top-4 right-[calc(50%+1.5rem)] left-[calc(-50%+1.5rem)] h-0.5 rounded-full transition-colors',
              '@3xl:-top-5 @3xl:right-auto @3xl:left-4 @3xl:h-4 @3xl:w-0.5',
              index <= reached ? 'bg-primary' : 'bg-border',
            )
          "
        />
        <StepperTrigger
          class="group flex w-full flex-col items-center gap-2 rounded-md p-0 focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none disabled:cursor-default @3xl:flex-row @3xl:gap-3 @3xl:text-left"
          :data-testid="`expense-step-${id}`"
        >
          <span
            aria-hidden="true"
            :class="
              cn(
                'flex size-8 shrink-0 items-center justify-center rounded-full border-2 text-table font-medium transition-colors',
                index === current
                  ? 'border-primary bg-primary text-primary-foreground ring-4 ring-primary/15'
                  : index < current
                    ? 'border-primary bg-primary/10 text-primary-accent'
                    : 'border-border bg-card text-muted-foreground',
              )
            "
          >
            <Check v-if="index < current" class="size-4" />
            <template v-else>{{ index + 1 }}</template>
          </span>
          <StepperTitle
            :class="
              cn(
                'max-w-full truncate px-1 text-xs @3xl:text-table',
                index === current
                  ? 'font-medium'
                  : 'font-normal text-muted-foreground max-sm:sr-only',
                index !== current && index <= reached && 'group-hover:underline',
              )
            "
          >
            <span class="sr-only">{{ index + 1 }}. </span>{{ t(`finance.create.steps.${id}`) }}
          </StepperTitle>
        </StepperTrigger>
      </StepperItem>
    </Stepper>
  </nav>
</template>
