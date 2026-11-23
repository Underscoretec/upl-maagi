<template>
  <div class="rounded-lg border border-gray-200 bg-gray-50 p-6 space-y-4">
    <h4 class="text-sm font-semibold text-gray-900">
      {{ $t('import.wizard.legacyCombo.paymentScheduleHeading') }}
    </h4>

    <fieldset class="space-y-3">
      <legend class="sr-only">{{ $t('import.wizard.legacyCombo.paymentScheduleHeading') }}</legend>

      <!-- Option 1: Generate full schedule (default) -->
      <label class="flex cursor-pointer items-start gap-3">
        <input
          type="radio"
          name="payment-schedule-mode"
          value="generateAll"
          :checked="modelValue === 'generateAll'"
          class="mt-0.5 h-4 w-4 flex-shrink-0 border-gray-300 text-blue-600 focus:ring-blue-500"
          @change="$emit('update:modelValue', 'generateAll')"
        />
        <span class="text-sm text-gray-900">
          {{ $t('import.wizard.legacyCombo.paymentScheduleGenerateAll') }}
        </span>
      </label>

      <!-- Option 2: Skip -->
      <div class="space-y-1">
        <label class="flex cursor-pointer items-start gap-3">
          <input
            type="radio"
            name="payment-schedule-mode"
            value="skip"
            :checked="modelValue === 'skip'"
            class="mt-0.5 h-4 w-4 flex-shrink-0 border-gray-300 text-blue-600 focus:ring-blue-500"
            @change="$emit('update:modelValue', 'skip')"
          />
          <span class="text-sm text-gray-900">
            {{ $t('import.wizard.legacyCombo.paymentScheduleSkip') }}
          </span>
        </label>
        <p
          v-if="modelValue === 'skip'"
          class="ml-7 text-xs text-gray-500"
        >
          {{ $t('import.wizard.legacyCombo.paymentScheduleHelpSkip') }}
        </p>
      </div>

      <!-- Option 3: Generate from a specific date -->
      <div class="space-y-2">
        <label class="flex cursor-pointer items-start gap-3">
          <input
            type="radio"
            name="payment-schedule-mode"
            value="fromDate"
            :checked="modelValue === 'fromDate'"
            class="mt-0.5 h-4 w-4 flex-shrink-0 border-gray-300 text-blue-600 focus:ring-blue-500"
            @change="$emit('update:modelValue', 'fromDate')"
          />
          <span class="text-sm text-gray-900">
            {{ $t('import.wizard.legacyCombo.paymentScheduleFromDate') }}
          </span>
        </label>
        <p
          v-if="modelValue === 'fromDate'"
          class="ml-7 text-xs text-gray-500"
        >
          {{ $t('import.wizard.legacyCombo.paymentScheduleHelpFromDate') }}
        </p>
        <div v-if="modelValue === 'fromDate'" class="ml-7">
          <label
            :for="dateInputId"
            class="block text-xs font-medium text-gray-700 mb-1"
          >
            {{ $t('import.wizard.legacyCombo.paymentScheduleFromDateLabel') }}
          </label>
          <input
            :id="dateInputId"
            type="date"
            :value="fromDate"
            class="block w-48 rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm text-gray-900 shadow-sm focus:border-blue-500 focus:outline-none focus:ring-1 focus:ring-blue-500"
            @input="$emit('update:fromDate', ($event.target as HTMLInputElement).value)"
          />
        </div>
      </div>
    </fieldset>

    <!-- Dry-run toggle -->
    <hr class="my-4 border-gray-200" />
    <div>
      <label class="flex cursor-pointer items-start gap-3">
        <input
          type="checkbox"
          :checked="dryRun"
          class="mt-0.5 h-4 w-4 flex-shrink-0 rounded border-gray-300 text-blue-600 focus:ring-blue-500"
          :aria-describedby="`${dryRunHelpId}`"
          @change="$emit('update:dryRun', ($event.target as HTMLInputElement).checked)"
        />
        <span class="text-sm font-medium text-gray-900">
          {{ $t('import.wizard.legacyCombo.dryRunLabel') }}
        </span>
      </label>
      <p :id="dryRunHelpId" class="ml-7 text-xs text-gray-500 mt-1">
        {{ $t('import.wizard.legacyCombo.dryRunHelp') }}
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
type PaymentScheduleMode = 'generateAll' | 'skip' | 'fromDate'

withDefaults(
  defineProps<{
    modelValue: PaymentScheduleMode
    fromDate: string
    dryRun: boolean
  }>(),
  {
    modelValue: 'generateAll',
    fromDate: '',
    dryRun: false
  }
)

defineEmits<{
  (e: 'update:modelValue', value: PaymentScheduleMode): void
  (e: 'update:fromDate', value: string): void
  (e: 'update:dryRun', value: boolean): void
}>()

// Static ids for label association
const dateInputId = 'legacy-combo-schedule-from-date'
const dryRunHelpId = 'legacy-combo-dry-run-help'
</script>
