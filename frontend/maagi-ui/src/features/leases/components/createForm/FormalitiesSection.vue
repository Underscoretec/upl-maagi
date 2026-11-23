<template>
  <FormSection icon="bank" :title="t('leases.createForm.sections.formalities')" testid="section-composition">
    <div :class="['grid gap-x-5 gap-y-3 md:grid-cols-2', rowRulesMd]">
      <div>
        <span :class="labelCls">{{ t('leases.createForm.formality') }}</span>
        <div
          v-if="form.type === 'residential'"
          role="radiogroup"
          :aria-label="t('leases.createForm.formality')"
          class="grid grid-cols-2 gap-2"
        >
          <button
            v-for="opt in trackOptions"
            :key="opt.value"
            type="button"
            role="radio"
            :aria-checked="form.track === opt.value"
            :disabled="opt.disabled"
            :title="opt.title"
            class="flex h-9 min-w-0 items-center gap-2.5 rounded-md border px-3 text-left text-[13px] font-semibold focus:outline-none focus-visible:ring-2 focus-visible:ring-blue-500 disabled:cursor-not-allowed disabled:opacity-50"
            :class="
              form.track === opt.value
                ? 'border-blue-300 bg-blue-50 text-blue-900'
                : 'border-slate-300 bg-white text-slate-700 hover:bg-slate-50'
            "
            @click="form.track = opt.value"
          >
            <span
              class="flex h-[18px] w-[18px] shrink-0 items-center justify-center rounded-full border-2"
              :class="form.track === opt.value ? 'border-blue-600' : 'border-gray-400'"
            >
              <span v-if="form.track === opt.value" class="h-2 w-2 rounded-full bg-blue-600"></span>
            </span>
            {{ opt.label }}
          </button>
        </div>
        <div
          v-else
          class="flex h-9 items-center gap-2.5 rounded-md border border-blue-300 bg-blue-50 px-3 text-[13px] font-semibold text-blue-900"
          data-testid="registration-commercial"
        >
          <span class="flex h-[18px] w-[18px] items-center justify-center rounded-full border-2 border-blue-600">
            <span class="h-2 w-2 rounded-full bg-blue-600"></span>
          </span>
          {{ t('leases.createForm.trackProportional') }}
        </div>
        <p v-if="form.type === 'residential'" :class="hintCls" data-testid="track-hint">{{ trackHint }}</p>
        <p v-else :class="hintCls" data-testid="track-hint">{{ t('leases.createForm.proportionalHint') }}</p>
      </div>

      <div v-if="stampsVisible">
        <span :class="labelCls">{{ t('leases.createForm.stampDuty') }}</span>
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="mb-1 block text-[11px] font-semibold text-slate-600" for="cl-pages">
              {{ t('leases.createForm.pages') }}
            </label>
            <div class="flex h-9 items-stretch overflow-hidden rounded-md border border-slate-300 bg-white shadow-sm">
              <button
                type="button"
                class="px-3 text-slate-600 hover:bg-gray-50 focus:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-blue-500 disabled:opacity-40"
                :aria-label="t('leases.createForm.pagesLess')"
                :disabled="form.stampPages <= 1"
                data-testid="pages-minus"
                @click="form.stampPages = Math.max(1, (Number(form.stampPages) || 1) - 1)"
              >
                &minus;
              </button>
              <input
                id="cl-pages"
                v-model.number="form.stampPages"
                type="number"
                min="1"
                class="w-full min-w-0 border-0 text-center text-[13px] font-semibold focus:outline-none focus:ring-0"
              />
              <button
                type="button"
                class="px-3 text-slate-600 hover:bg-gray-50 focus:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-blue-500"
                :aria-label="t('leases.createForm.pagesMore')"
                data-testid="pages-plus"
                @click="form.stampPages = (Number(form.stampPages) || 0) + 1"
              >
                +
              </button>
            </div>
          </div>
          <div>
            <span class="mb-1 block text-[11px] font-semibold text-slate-600">
              {{ t('leases.createForm.unitPrice') }}
            </span>
            <div :class="[inputWrap, 'bg-slate-50']" data-testid="stamp-unit-price">
              <span class="w-full text-right text-[13px] tabular-nums text-slate-700">
                {{ stampUnitPrice == null ? '–' : money(stampUnitPrice) }}
              </span>
            </div>
          </div>
        </div>
        <p :class="hintCls">{{ t('leases.createForm.pagesHint') }}</p>
      </div>
    </div>
  </FormSection>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { showsStampPages } from '../../composables/createLeaseTerms'
import FormSection from './FormSection.vue'
import { useCreateLeaseForm } from './createLeaseFormContext'
import { rowRulesMd, hintCls, inputWrap, labelCls } from './formStyles'

const { form, money, stampUnitPrice, legalizationAllowed } = useCreateLeaseForm()
const { t } = useI18n()

const trackOptions = computed(() => [
  { value: 'enregistrement' as const, label: t('leases.createForm.trackRegistration'), disabled: false, title: undefined as string | undefined },
  {
    value: 'legalisation' as const,
    label: t('leases.createForm.trackLegalization'),
    disabled: !legalizationAllowed.value,
    title: legalizationAllowed.value ? undefined : t('leases.createForm.legalizationUnavailable'),
  },
])
const trackHint = computed(() => {
  if (!legalizationAllowed.value) return t('leases.createForm.legalizationUnavailable')
  return form.track === 'legalisation'
    ? t('leases.createForm.legalizationHint')
    : t('leases.createForm.registrationHint')
})
const stampsVisible = computed(() => showsStampPages(form.type, form.track))
</script>
