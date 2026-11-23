<template>
  <form
    data-testid="commission-rate-form"
    class="rounded-lg border border-gray-200 bg-gray-50 p-4 space-y-3"
    @submit.prevent="submit"
  >
    <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
      <label class="block">
        <span class="text-sm font-medium text-gray-700">{{ t('commissions.form.calcType') }}</span>
        <select
          v-model="calcType"
          data-testid="commission-calc-type"
          class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
        >
          <option value="percentage">{{ t('commissions.calc.percentage') }}</option>
          <option value="fixed">{{ t('commissions.calc.fixed') }}</option>
        </select>
      </label>

      <label v-if="calcType === 'percentage'" class="block">
        <span class="text-sm font-medium text-gray-700">{{ t('commissions.form.ratePercent') }}</span>
        <input
          v-model.number="ratePercent"
          type="number"
          min="0"
          max="100"
          step="0.01"
          data-testid="commission-rate"
          class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
        />
      </label>

      <template v-else>
        <label class="block">
          <span class="text-sm font-medium text-gray-700">{{ t('commissions.form.amount') }}</span>
          <input
            v-model.number="amount"
            type="number"
            min="0"
            step="any"
            data-testid="commission-amount"
            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
          />
        </label>
        <label class="block">
          <span class="text-sm font-medium text-gray-700">{{ t('commissions.form.currency') }}</span>
          <input
            v-model.trim="currency"
            type="text"
            maxlength="3"
            data-testid="commission-currency"
            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm uppercase focus:border-primary-500 focus:ring-primary-500"
          />
        </label>
      </template>
    </div>

    <fieldset class="space-y-2">
      <legend class="text-sm font-medium text-gray-700">{{ t('commissions.form.from') }}</legend>
      <label v-if="allowAllPeriods" class="flex items-center gap-2 text-sm text-gray-700">
        <input
          v-model="allPeriods"
          type="checkbox"
          data-testid="commission-all-periods"
          class="rounded border-gray-300 text-primary-600 focus:ring-primary-500"
        />
        {{ t('commissions.form.allPeriods') }}
      </label>
      <input
        v-if="!allPeriods"
        v-model="from"
        type="date"
        data-testid="commission-from"
        :aria-label="t('commissions.form.from')"
        class="block w-full sm:w-56 rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
      />
      <p class="text-xs text-gray-500">
        {{ allPeriods ? t('commissions.form.allPeriodsHint') : t('commissions.form.fromHint') }}
      </p>
    </fieldset>

    <div
      v-if="localError || error"
      role="alert"
      data-testid="commission-form-error"
      class="rounded-md bg-red-50 p-3 text-sm text-red-700"
    >
      {{ localError || error }}
    </div>

    <div class="flex items-center justify-end gap-2">
      <button
        v-if="cancellable"
        type="button"
        data-testid="commission-cancel"
        class="px-3 py-1.5 text-sm font-medium rounded-md border border-gray-300 bg-white text-gray-700 hover:bg-gray-50"
        @click="emit('cancel')"
      >
        {{ t('commissions.form.cancel') }}
      </button>
      <button
        type="submit"
        data-testid="commission-save"
        :disabled="saving"
        class="px-3 py-1.5 text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 disabled:opacity-50"
      >
        {{ saving ? t('commissions.form.saving') : submitLabel }}
      </button>
    </div>
  </form>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { CommissionCalcType, CommissionRuleInput } from '@/services/commissionRuleApi'
import { getDefaultCurrency, toMinorUnits } from '@/utils/currency'
import { toRFC3339 } from '@/utils/date'
import { todayInputValue } from '../commissionDisplay'

const props = withDefaults(
  defineProps<{
    /** When true the rate may apply to all periods (no start date) — the default for a first rate. */
    allowAllPeriods?: boolean
    submitLabel: string
    saving?: boolean
    error?: string
    cancellable?: boolean
  }>(),
  { allowAllPeriods: false, saving: false, error: '', cancellable: false },
)

const emit = defineEmits<{
  (e: 'submit', input: CommissionRuleInput): void
  (e: 'cancel'): void
}>()

const { t } = useI18n()

const calcType = ref<CommissionCalcType>('percentage')
const ratePercent = ref<number | null>(null)
const amount = ref<number | null>(null)
const currency = ref<string>(getDefaultCurrency())
const allPeriods = ref(props.allowAllPeriods)
const from = ref(todayInputValue())
const localError = ref('')

function submit() {
  localError.value = ''
  const input: CommissionRuleInput = { calcType: calcType.value }

  if (calcType.value === 'percentage') {
    const r = ratePercent.value
    // 0% is a valid rate (no commission); empty or negative is not.
    if (r === null || (r as unknown) === '' || Number.isNaN(r) || r < 0) {
      localError.value = t('commissions.errors.COMMISSION_RULE_RATE_REQUIRED')
      return
    }
    if (r > 100) {
      localError.value = t('commissions.errors.COMMISSION_RULE_RATE_TOO_HIGH')
      return
    }
    input.ratePercent = r
  } else {
    const a = amount.value
    const cur = (currency.value || getDefaultCurrency()).toUpperCase()
    if (!a || a <= 0) {
      localError.value = t('commissions.errors.COMMISSION_RULE_AMOUNT_REQUIRED')
      return
    }
    input.amount = { amount: toMinorUnits(a, cur), currency: cur }
  }

  if (!allPeriods.value) {
    if (!from.value) {
      localError.value = t('commissions.errors.COMMISSION_RULE_FROM_REQUIRED')
      return
    }
    input.effectiveFrom = toRFC3339(from.value) as string
  }
  emit('submit', input)
}
</script>
