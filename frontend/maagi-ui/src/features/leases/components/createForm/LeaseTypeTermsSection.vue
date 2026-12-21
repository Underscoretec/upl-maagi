<template>
  <FormSection
    icon="document"
    :title="t('leases.createForm.sections.typeTerms')"
    testid="section-lease"
  >
    <div :class="['grid gap-x-5 gap-y-3 lg:grid-cols-[minmax(0,1.25fr)_minmax(0,0.9fr)_minmax(0,1.3fr)]', rowRulesLg]">
      <div>
        <span :class="labelCls">{{ t('leases.createForm.leaseType') }}<span :class="requiredMark">*</span></span>
        <div role="radiogroup" :aria-label="t('leases.createForm.leaseType')" class="grid grid-cols-2 gap-2">
          <button
            v-for="opt in typeOptions"
            :key="opt"
            type="button"
            role="radio"
            :aria-checked="form.type === opt"
            class="flex h-9 min-w-0 items-center gap-2.5 rounded-md border px-3 text-left text-[13px] font-semibold focus:outline-none focus-visible:ring-2 focus-visible:ring-blue-500"
            :class="
              form.type === opt
                ? 'border-blue-300 bg-blue-50 text-blue-900'
                : 'border-slate-300 bg-white text-slate-700 hover:bg-slate-50'
            "
            :data-testid="`type-${opt}`"
            @click="form.type = opt"
          >
            <span
              class="flex h-[18px] w-[18px] shrink-0 items-center justify-center rounded-full border-2"
              :class="form.type === opt ? 'border-blue-600' : 'border-slate-400'"
            >
              <span v-if="form.type === opt" class="h-2 w-2 rounded-full bg-blue-600"></span>
            </span>
            <span class="truncate">{{ t(`leases.createForm.${opt}`) }}</span>
          </button>
        </div>
      </div>
      <div>
        <label :class="labelCls" for="cl-start">{{ t('leases.createForm.startDate') }}<span :class="requiredMark">*</span></label>
        <DateField id="cl-start" v-model="form.startDate" :aria-label="t('leases.createForm.startDate')" />
      </div>
      <div>
        <span :class="labelCls">{{ t('leases.createForm.duration') }}<span :class="requiredMark">*</span></span>
        <SegmentedControl
          v-model="form.durationChoice"
          :options="durationOptions"
          :aria-label="t('leases.createForm.duration')"
        />
        <div v-if="form.durationChoice === 'custom'" class="mt-2">
          <DateField
            v-model="form.customEndDate"
            :min="form.startDate"
            :aria-label="t('leases.createForm.endDate')"
            testid="custom-end-date"
          />
          <p v-if="endDateInvalid" class="mt-1 text-[11px] text-red-600" role="alert">
            {{ t('leases.createForm.customEndHint') }}
          </p>
        </div>
        <p v-else-if="endDate" class="mt-1 text-[12px] font-semibold text-slate-800" data-testid="end-hint">
          {{ t('leases.createForm.endsOn', { date: formatIso(endDate) }) }}
        </p>
      </div>
    </div>
    <RentWithholdingField />
  </FormSection>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import FormSection from './FormSection.vue'
import SegmentedControl, { type SegmentOption } from './SegmentedControl.vue'
import { useCreateLeaseForm } from './createLeaseFormContext'
import DateField from './DateField.vue'
import RentWithholdingField from './RentWithholdingField.vue'
import { rowRulesLg, labelCls, requiredMark } from './formStyles'

const { form, endDate, endDateInvalid, formatIso } = useCreateLeaseForm()
const { t } = useI18n()

const typeOptions = ['residential', 'commercial'] as const
const durationOptions = computed<SegmentOption<12 | 24 | 36 | 'custom'>[]>(() => [
  { value: 12, label: t('leases.createForm.years', { n: 1 }, 1) },
  { value: 24, label: t('leases.createForm.years', { n: 2 }, 2) },
  { value: 36, label: t('leases.createForm.years', { n: 3 }, 3) },
  { value: 'custom', label: t('leases.createForm.custom') },
])
</script>
