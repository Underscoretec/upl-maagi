<template>
  <FormSection
    icon="coins"
    :title="
      form.type === 'commercial'
        ? t('leases.createForm.sections.financialTerms')
        : t('leases.createForm.sections.depositAdvance')
    "
    testid="section-financials"
  >
    <div :class="['grid gap-x-5 gap-y-3 md:grid-cols-2 xl:grid-cols-3', gridRules3Xl]">
      <!-- Rent -->
      <div>
        <label :class="labelCls" for="cl-rent">
          {{ t('leases.createForm.rent') }}<span :class="requiredMark">*</span>
          <span v-if="badges.rent" :class="needsBadge" data-testid="badge-rent">
            {{ t('leases.createForm.needsApproval') }}
          </span>
        </label>
        <MoneyInput id="cl-rent" v-model="form.rent" :suffix="currencyLabel" @edit="onRentInput" />
        <p v-if="listingRent" :class="hintCls">
          {{ t('leases.createForm.listedAt', { amount: money(listingRent) }) }}
        </p>
        <p v-else-if="rentSeededFromBudget" :class="hintCls" data-testid="rent-from-budget">
          {{ t('leases.createForm.rentFromBudget') }}
        </p>
      </div>

      <!-- Advance rent (first invoice: prospect flow only) -->
      <div v-if="isProspect">
        <span :class="labelCls">
          {{ t('leases.createForm.advance') }}<span :class="requiredMark">*</span>
          <span v-if="badges.advance" :class="needsBadge" data-testid="badge-advance">
            {{ t('leases.createForm.needsApproval') }}
          </span>
        </span>
        <MonthsSelector
          v-model="form.advanceMonths"
          :max="MAX_ADVANCE_MONTHS"
          :aria-label="t('leases.createForm.advance')"
          :custom-label="t('leases.createForm.advanceCustom')"
          :custom-hint="t('leases.createForm.advanceCustomHint')"
          testid="advance-custom"
        />
        <p :class="hintCls" data-testid="advance-total">
          <template v-if="form.advanceMonths === 0">
            {{ t('leases.createForm.waived') }}
          </template>
          <template v-else>
            {{ form.advanceMonths }} &times; {{ number(Number(form.rent) || 0) }} =
            <span class="font-semibold text-slate-800">{{ money(form.advanceMonths * (Number(form.rent) || 0)) }}</span>
          </template>
        </p>
      </div>

      <!-- Security deposit: [months] x [rent] = [total] -->
      <div>
        <span :class="labelCls">
          {{ t('leases.createForm.deposit') }}<span :class="requiredMark">*</span>
          <span v-if="badges.deposit" :class="needsBadge" data-testid="badge-deposit">
            {{ t('leases.createForm.needsApproval') }}
          </span>
        </span>
        <div class="grid grid-cols-[2.75rem_auto_minmax(0,1fr)_auto_auto] items-center gap-1.5">
          <input
            v-model.number="form.depositMonths"
            type="number"
            min="0"
            max="24"
            step="0.5"
            :class="[inputCls, 'px-1 text-center']"
            :aria-label="t('leases.createForm.depositMonths')"
            data-testid="deposit-months"
          />
          <span :class="opCls" aria-hidden="true">&times;</span>
          <span :class="operandCls">{{ number(Number(form.rent) || 0) }}</span>
          <span :class="opCls" aria-hidden="true">=</span>
          <span :class="computedCls" data-testid="deposit-total">{{ money(depositTotal) }}</span>
        </div>
        <p :class="hintCls" data-testid="deposit-hint">{{ depositHint }}</p>
      </div>

      <!-- Key money (commercial, prospect flow) -->
      <div v-if="showKeyMoney">
        <span :class="labelCls">{{ t('leases.createForm.keyMoney') }}</span>
        <div class="flex h-9 items-center gap-3">
          <button
            type="button"
            role="switch"
            :aria-checked="keyMoneyOn"
            :aria-label="t('leases.createForm.keyMoney')"
            class="relative h-5 w-9 shrink-0 rounded-full transition-colors focus:outline-none focus-visible:ring-2 focus-visible:ring-blue-500"
            :class="keyMoneyOn ? 'bg-blue-600' : 'bg-slate-300'"
            data-testid="key-money-toggle"
            @click="toggleKeyMoney"
          >
            <span
              class="absolute left-0.5 top-0.5 h-4 w-4 rounded-full bg-white shadow transition-transform"
              :class="keyMoneyOn ? 'translate-x-4' : ''"
            ></span>
          </button>
          <MoneyInput
            v-if="keyMoneyOn"
            v-model="form.keyMoney"
            class="flex-1"
            :suffix="currencyLabel"
            :aria-label="t('leases.createForm.keyMoneyAmount')"
            testid="key-money"
          />
          <span v-else class="text-[12px] text-slate-500">{{ t('leases.createForm.keyMoneyOff') }}</span>
        </div>
        <p :class="hintCls">{{ t('leases.createForm.keyMoneyHint') }}</p>
      </div>

      <!-- Deposit arrangement -->
      <div>
        <label :class="labelCls" for="cl-custody">{{ t('leases.createForm.custody') }}<span :class="requiredMark">*</span></label>
        <div class="relative">
          <FormIcon name="shield" size="h-4 w-4" class="pointer-events-none absolute left-2.5 top-2.5 text-blue-600" />
          <select id="cl-custody" v-model="form.depositCustody" :class="iconSelectCls" @change="onCustodyEdit">
            <option v-for="c in custodyOptions" :key="c" :value="c">
              {{ t(`leases.wizard.basicInfo.depositCustodyOptions.${c}`) }}
            </option>
          </select>
        </div>
      </div>

      <!-- Agency commission -->
      <div>
        <span :class="labelCls">
          {{ t('leases.createForm.commission') }}
          <span v-if="badges.commission" :class="needsBadge" data-testid="badge-commission">
            {{ t('leases.createForm.needsApproval') }}
          </span>
        </span>
        <div class="flex items-stretch gap-2">
          <SegmentedControl
            v-model="form.commissionType"
            :options="commissionTypeOptions"
            :aria-label="t('leases.createForm.commission')"
            @update:model-value="onCommissionEdit"
          />
          <MoneyInput
            v-model="form.commissionValue"
            class="min-w-0 flex-1"
            :step="form.commissionType === 'percent' ? 0.5 : 1000"
            :suffix="form.commissionType === 'percent' ? '%' : currencyLabel"
            :placeholder="commissionUnset ? t('leases.createForm.notSet') : ''"
            :aria-label="t('leases.createForm.commission')"
            testid="commission-value"
            @edit="onCommissionEdit"
          />
        </div>
        <p
          v-if="commissionUnset"
          class="mt-1 text-[11px] text-amber-700"
          data-testid="commission-unset"
        >
          {{ t('leases.createForm.commissionUnset') }}
        </p>
        <p v-else :class="hintCls">{{ t('leases.createForm.commissionHint') }}</p>
      </div>
    </div>
  </FormSection>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { DepositCustody } from '@/types/lease'
import { MAX_ADVANCE_MONTHS } from '../../composables/createLeaseTerms'
import { isCodeOffered } from '../../composables/feeCatalogRows'
import FormSection from './FormSection.vue'
import MoneyInput from './MoneyInput.vue'
import MonthsSelector from './MonthsSelector.vue'
import SegmentedControl, { type SegmentOption } from './SegmentedControl.vue'
import { useCreateLeaseForm } from './createLeaseFormContext'
import FormIcon from './FormIcon.vue'
import { formatFormNumber } from './formMoney'
import { gridRules3Xl,
  computedCls,
  hintCls,
  inputCls,
  labelCls,
  needsBadge,
  opCls,
  operandCls,
  requiredMark,
  iconSelectCls,
} from './formStyles'

const props = defineProps<{ depositDefault: number; selectedFeeCodes: string[] | null }>()

const {
  form,
  currency,
  isProspect,
  badges,
  currencyLabel,
  money,
  listingRent,
  rentSeededFromBudget,
  commissionUnset,
  onRentInput,
  onCommissionEdit,
  onCustodyEdit,
} = useCreateLeaseForm()
const { t, locale } = useI18n()
const number = (n: number) => formatFormNumber(n, String(locale.value), currency)

const custodyOptions: DepositCustody[] = [
  'held_by_agency',
  'held_by_owner',
  'previously_satisfied',
  'no_deposit_required',
]
const commissionTypeOptions = computed<SegmentOption<'percent' | 'fixed'>[]>(() => [
  { value: 'percent', label: t('leases.createForm.commissionPercent') },
  { value: 'fixed', label: t('leases.createForm.commissionFixed') },
])

const depositTotal = computed(() =>
  Math.max(0, Math.round((Number(form.depositMonths) || 0) * (Number(form.rent) || 0))),
)
const depositHint = computed(() => {
  const def = props.depositDefault
  if (form.depositMonths === 0 && def === 0) return t('leases.createForm.noDepositDefault')
  return def === 0
    ? t('leases.createForm.depositDefaultNone')
    : t('leases.createForm.depositDefault', { n: def })
})

// Key money: commercial leases of the prospect flow, when the tenant's catalog offers it.
const showKeyMoney = computed(
  () =>
    isProspect.value &&
    form.type === 'commercial' &&
    isCodeOffered('key_money', props.selectedFeeCodes),
)
const keyMoneyOn = ref(form.keyMoney > 0)
watch(
  () => form.keyMoney,
  (v) => {
    if (v > 0) keyMoneyOn.value = true
  },
)
function toggleKeyMoney() {
  keyMoneyOn.value = !keyMoneyOn.value
  if (!keyMoneyOn.value) form.keyMoney = 0
}
</script>
