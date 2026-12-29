<template>
  <div
    v-if="withholdingAllowed"
    class="mt-3 flex flex-wrap items-start gap-x-5 gap-y-2 border-t border-slate-200 pt-3"
    data-testid="rent-withholding"
  >
    <label class="flex min-w-0 flex-1 items-start gap-2 text-[13px] text-slate-800">
      <input
        id="cl-withholds"
        v-model="form.withholds"
        type="checkbox"
        class="mt-0.5 h-4 w-4 rounded border-slate-300 text-blue-600 focus:ring-blue-500"
        data-testid="withholds-tax"
      />
      <span>
        <span class="font-semibold">{{ t('leases.withholding.switch') }}</span>
        <span :class="hintCls" class="block">{{ rateHint }}</span>
      </span>
    </label>
    <div v-if="form.withholds && withholdingRenterId" class="w-full">
      <RenterTaxNumberPrompt :renter-id="withholdingRenterId" input-id="cl-withholding-tax-number" />
    </div>
    <div v-if="form.withholds" class="w-44">
      <label :class="labelCls" for="cl-withholding-from">{{ t('leases.withholding.from') }}</label>
      <DateField
        id="cl-withholding-from"
        v-model="form.withholdingFrom"
        :min="form.startDate"
        :aria-label="t('leases.withholding.from')"
        testid="withholding-from"
      />
      <p :class="hintCls">{{ t('leases.withholding.fromHint') }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import DateField from './DateField.vue'
import RenterTaxNumberPrompt from '../RenterTaxNumberPrompt.vue'
import { useCreateLeaseForm } from './createLeaseFormContext'
import { hintCls, labelCls } from './formStyles'
import { withholdingRateHint } from '../../composables/rentWithholding'

const { form, withholdingRule, withholdingAllowed, withholdingRenterId } = useCreateLeaseForm()
const { t, locale } = useI18n()

const rateHint = computed(() => withholdingRateHint(withholdingRule.value, locale.value, t))
</script>
