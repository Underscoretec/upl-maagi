<template>
  <nav :aria-label="t('leases.createForm.stepsLabel')" class="px-6 py-3">
    <ol class="flex items-center overflow-x-auto text-sm">
      <template v-for="(step, i) in steps" :key="step.key">
        <li
          class="flex items-center gap-2.5 whitespace-nowrap rounded-lg px-3 py-2 text-[14px] font-bold"
          :class="
            step.state === 'active'
              ? 'bg-blue-50 text-blue-700 ring-1 ring-blue-100'
              : step.state === 'done'
                ? 'text-slate-900'
                : 'text-slate-600'
          "
          :aria-current="step.state === 'active' ? 'step' : undefined"
          :data-state="step.state"
          data-testid="step"
        >
          <span
            class="flex h-8 w-8 items-center justify-center rounded-full border-2 text-[13px] font-bold"
            :class="
              step.state === 'done'
                ? 'border-blue-600 bg-blue-600 text-white'
                : step.state === 'active'
                  ? 'border-blue-600 bg-blue-600 text-white'
                  : 'border-slate-300 bg-white text-slate-600'
            "
          >
            <FormIcon v-if="step.state === 'done'" name="check" size="h-[18px] w-[18px]" />
            <span v-else>{{ i + 1 }}</span>
          </span>
          <span>{{ step.label }}</span>
        </li>
        <li
          v-if="i < steps.length - 1"
          aria-hidden="true"
          class="mx-2 h-px min-w-[1.25rem] flex-1"
          :class="step.state === 'done' ? 'bg-blue-600' : 'bg-slate-300'"
        ></li>
      </template>
    </ol>
  </nav>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import FormIcon from './FormIcon.vue'

export type StepState = 'done' | 'active' | 'upcoming'
export interface StepperStep {
  key: string
  label: string
  state: StepState
}

defineProps<{ steps: StepperStep[] }>()
const { t } = useI18n()
</script>
