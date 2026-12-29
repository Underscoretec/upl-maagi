<template>
  <nav :aria-label="t('owner.create.wizard.stepsLabel')" data-testid="owner-wizard-stepper">
    <!-- Compact indicator on narrow screens -->
    <p class="text-sm font-medium text-primary-700 sm:hidden" data-testid="owner-wizard-stepper-compact">
      {{ t('owner.create.wizard.stepOf', { current: current + 1, total: steps.length }) }}
      <span class="text-gray-600">· {{ steps[current] }}</span>
    </p>

    <ol class="hidden items-center sm:flex">
      <li
        v-for="(label, index) in steps"
        :key="index"
        class="flex items-center"
        :class="index < steps.length - 1 ? 'flex-1' : ''"
        :aria-current="index === current ? 'step' : undefined"
        :data-testid="`owner-wizard-step-${index + 1}`"
        :data-state="index < current ? 'done' : index === current ? 'current' : 'todo'"
      >
        <span
          class="flex h-7 w-7 flex-none items-center justify-center rounded-full border text-xs font-semibold"
          :class="
            index < current
              ? 'border-primary-600 bg-primary-600 text-white'
              : index === current
                ? 'border-primary-600 bg-white text-primary-600'
                : 'border-gray-300 bg-gray-100 text-gray-500'
          "
        >
          <CheckIcon v-if="index < current" class="h-4 w-4" aria-hidden="true" />
          <span v-else>{{ index + 1 }}</span>
        </span>
        <span
          class="ml-2 whitespace-nowrap text-sm"
          :class="index === current ? 'font-semibold text-primary-700' : index < current ? 'text-gray-800' : 'text-gray-500'"
        >
          {{ label }}
        </span>
        <span
          v-if="index < steps.length - 1"
          class="mx-4 h-0.5 flex-1 rounded"
          :class="index < current ? 'bg-primary-600' : 'bg-gray-200'"
          aria-hidden="true"
        />
      </li>
    </ol>
  </nav>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { CheckIcon } from '@heroicons/vue/24/solid'

defineProps<{ steps: string[]; current: number }>()
const { t } = useI18n()
</script>
