<template>
  <FormSection
    icon="calendar"
    :title="
      form.type === 'commercial'
        ? t('leases.createForm.sections.paymentSchedule')
        : t('leases.createForm.sections.paymentTerms')
    "
    testid="section-payment"
  >
    <div :class="['grid gap-x-5 gap-y-3 sm:grid-cols-2 lg:grid-cols-4', rowRulesLg]">
      <div>
        <label :class="labelCls" for="cl-cadence">{{ t('leases.createForm.cadence') }}</label>
        <select id="cl-cadence" v-model="form.frequency" :class="selectCls">
          <option v-for="f in frequencyOptions" :key="f" :value="f">
            {{ t(`leases.createForm.frequency.${f}`) }}
          </option>
        </select>
      </div>
      <div>
        <label :class="labelCls" for="cl-basis">{{ t('leases.createForm.paymentMode') }}</label>
        <select id="cl-basis" v-model="form.basis" :class="selectCls">
          <option value="advance">{{ t('leases.createForm.basis.advance') }}</option>
          <option value="arrears">{{ t('leases.createForm.basis.arrears') }}</option>
        </select>
      </div>
      <div>
        <label :class="labelCls" for="cl-dueday">{{ t('leases.createForm.dueDay') }}</label>
        <select id="cl-dueday" v-model.number="form.dueDay" :class="selectCls">
          <option v-for="d in dueDayOptions" :key="d" :value="d">{{ d }}</option>
        </select>
      </div>
      <div>
        <label :class="labelCls" for="cl-grace">
          {{ t('leases.createForm.grace.label') }}
          <span
            class="ml-1 inline-flex cursor-help align-middle text-slate-400"
            :title="t('leases.createForm.grace.tooltip')"
            :aria-label="t('leases.createForm.grace.tooltip')"
            role="img"
          >
            <FormIcon name="info" size="h-3.5 w-3.5" />
          </span>
        </label>
        <div :class="inputWrap">
          <input
            id="cl-grace"
            v-model.number="form.graceDays"
            type="number"
            min="0"
            max="31"
            :class="bareInput"
            data-testid="grace-days"
          />
          <span class="whitespace-nowrap text-[12px] font-medium text-slate-500">
            {{ t('leases.createForm.grace.days') }}
          </span>
        </div>
        <p v-if="graceDefault != null" :class="hintCls">
          {{ t('leases.createForm.grace.default', { n: graceDefault }) }}
        </p>
      </div>
    </div>
  </FormSection>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { PaymentFrequency } from '@/services/leaseDefaultsApi'
import FormIcon from './FormIcon.vue'
import FormSection from './FormSection.vue'
import { useCreateLeaseForm } from './createLeaseFormContext'
import { rowRulesLg, bareInput, hintCls, inputWrap, labelCls, selectCls } from './formStyles'

const { form, graceDefault } = useCreateLeaseForm()
const { t } = useI18n()

const frequencyOptions: PaymentFrequency[] = [
  'monthly',
  'bimonthly',
  'quarterly',
  'quadrimonthly',
  'semi_annually',
  'annually',
]
const dueDayOptions = Array.from({ length: 28 }, (_, i) => i + 1)
</script>
