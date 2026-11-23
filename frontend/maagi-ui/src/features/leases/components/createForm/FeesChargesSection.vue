<template>
  <FormSection icon="percent" :title="t('leases.createForm.sections.fees')" testid="section-fees">
    <div class="space-y-3">
      <div :class="['grid gap-x-5 gap-y-3 md:grid-cols-2 xl:grid-cols-3', gridRules3Xl]">
        <!-- Recurring charges (charges locatives) -->
        <div v-if="showCharges">
          <label :class="labelCls" for="cl-charges">
            {{ t('leases.createForm.charges') }}
            <span
              class="ml-1 inline-flex cursor-help align-middle text-slate-400"
              role="img"
              :title="isProspect ? t('leases.createForm.chargesHintProspect') : t('leases.createForm.chargesHintDirect')"
              :aria-label="isProspect ? t('leases.createForm.chargesHintProspect') : t('leases.createForm.chargesHintDirect')"
            >
              <FormIcon name="info" size="h-3.5 w-3.5" />
            </span>
          </label>
          <div :class="basisCls">{{ t('leases.createForm.basis.amountPerMonth', { currency: currencyLabel }) }}</div>
          <MoneyInput
            id="cl-charges"
            v-model="form.chargesPerMonth"
            class="mt-1.5"
            :suffix="currencyLabel"
            testid="charges-per-month"
          />
        </div>

        <!-- Catalog fees offered to this tenant (agency fee, file fee...) -->
        <template v-if="isProspect">
          <div v-for="row in catalogRows" :key="row.code" :data-testid="`catalog-fee-${row.code}`">
            <span :class="[labelCls, 'flex items-center gap-2']">
              <span>
                {{ row.label }}<span v-if="!row.optional" :class="requiredMark">*</span>
                <span v-if="feeNeedsApproval(row.code)" :class="needsBadge" :data-testid="`badge-fee-${row.code}`">
                  {{ t('leases.createForm.needsApproval') }}
                </span>
              </span>
              <button
                v-if="row.optional"
                type="button"
                role="switch"
                :aria-checked="isOn(row)"
                :aria-label="t('leases.createForm.chargeThisFee', { fee: row.label })"
                class="relative ml-auto h-5 w-9 shrink-0 rounded-full transition-colors focus:outline-none focus-visible:ring-2 focus-visible:ring-blue-500"
                :class="isOn(row) ? 'bg-blue-600' : 'bg-slate-300'"
                :data-testid="`fee-toggle-${row.code}`"
                @click="toggleOptional(row)"
              >
                <span
                  class="absolute left-0.5 top-0.5 h-4 w-4 rounded-full bg-white shadow transition-transform"
                  :class="isOn(row) ? 'translate-x-4' : ''"
                ></span>
              </button>
            </span>
            <div :class="basisCls">{{ basisLabel(row) }}</div>
            <p v-if="!isOn(row)" class="mt-1.5 flex h-9 items-center text-[12px] text-slate-500">
              {{ t('leases.createForm.optionalFeeOff') }}
            </p>
            <MoneyInput
              v-else-if="row.mode === 'amount'"
              class="mt-1.5"
              :model-value="factorOf(row)"
              :suffix="currencyLabel"
              :aria-label="row.label"
              :testid="`fee-factor-${row.code}`"
              @update:model-value="(v) => setFactor(row, v)"
            />
            <div
              v-else
              class="mt-1.5 grid grid-cols-[2.75rem_auto_minmax(0,1fr)_auto_auto] items-center gap-1.5"
            >
              <input
                :value="factorOf(row)"
                type="number"
                min="0"
                :step="row.mode === 'multiple' ? 0.25 : 0.5"
                :class="[inputCls, 'px-1 text-center']"
                :aria-label="row.label"
                :data-testid="`fee-factor-${row.code}`"
                @input="(e) => setFactor(row, Number((e.target as HTMLInputElement).value) || 0)"
              />
              <span :class="opCls" aria-hidden="true">{{ row.mode === 'multiple' ? '×' : '% ×' }}</span>
              <span :class="operandCls">{{ number(Number(form.rent) || 0) }}</span>
              <span :class="opCls" aria-hidden="true">=</span>
              <span :class="computedCls" :data-testid="`fee-amount-${row.code}`">{{ money(amountOf(row)) }}</span>
            </div>
          </div>
        </template>
      </div>

      <!-- Custom one-off / recurring fees and discounts -->
      <div class="border-t border-slate-100 pt-2.5">
        <div class="flex items-center justify-between gap-3">
          <p
            class="text-[12px] font-semibold text-slate-800"
            :title="isProspect ? t('leases.createForm.fees.hint') : t('leases.createForm.fees.hintDirect')"
          >
            {{ isProspect ? t('leases.createForm.fees.title') : t('leases.createForm.fees.titleDirect') }}
            <span v-if="!form.fees.length" class="ml-1 font-normal text-slate-500">
              {{ t('leases.createForm.fees.none') }}
            </span>
          </p>
          <button
            type="button"
            class="rounded px-1.5 py-0.5 text-[12px] font-semibold text-blue-700 hover:bg-blue-50 focus:outline-none focus-visible:ring-2 focus-visible:ring-blue-500"
            data-testid="add-fee"
            @click="addFee"
          >
            {{ t('leases.createForm.fees.add') }}
          </button>
        </div>
        <div
          v-for="(row, i) in form.fees"
          :key="row.id"
          class="mt-2 grid grid-cols-2 items-center gap-2 sm:grid-cols-[minmax(0,1fr)_8rem_7rem_7.5rem_1.75rem]"
          data-testid="fee-row"
        >
          <input
            v-model="row.label"
            type="text"
            :class="[inputCls, 'col-span-2 sm:col-span-1']"
            :placeholder="t('leases.createForm.fees.label')"
            :aria-label="t('leases.createForm.fees.label')"
          />
          <MoneyInput
            v-model="row.amount"
            :suffix="currencyLabel"
            :aria-label="t('leases.createForm.fees.amount')"
          />
          <select v-model="row.kind" :class="selectCls" :aria-label="t('leases.createForm.fees.kind')">
            <option value="fee">{{ t('leases.createForm.fees.fee') }}</option>
            <option value="discount">{{ t('leases.createForm.fees.discount') }}</option>
          </select>
          <select
            v-model="row.recurrence"
            :disabled="!isProspect"
            :class="selectCls"
            :aria-label="t('leases.createForm.fees.recurrence')"
          >
            <option value="one_time">{{ t('leases.createForm.fees.oneTime') }}</option>
            <option value="recurring">{{ t('leases.createForm.fees.recurring') }}</option>
          </select>
          <button
            type="button"
            class="justify-self-end rounded p-1 text-slate-400 hover:text-red-600 focus:outline-none focus-visible:ring-2 focus-visible:ring-blue-500"
            :aria-label="t('leases.createForm.fees.remove')"
            @click="removeFee(i)"
          >
            <span aria-hidden="true">&#10005;</span>
          </button>
        </div>
      </div>
    </div>
  </FormSection>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { RECURRING_FEES_CODE } from '../../composables/createLeaseTerms'
import { rowAmount, rowFactor, type CatalogFeeRow } from '../../composables/feeCatalogRows'
import FormIcon from './FormIcon.vue'
import FormSection from './FormSection.vue'
import MoneyInput from './MoneyInput.vue'
import { useCreateLeaseForm } from './createLeaseFormContext'
import { formatFormNumber } from './formMoney'
import { gridRules3Xl,
  computedCls,
  inputCls,
  labelCls,
  needsBadge,
  opCls,
  operandCls,
  requiredMark,
  selectCls,
} from './formStyles'

const {
  form,
  currency,
  isProspect,
  currencyLabel,
  money,
  catalogRows,
  feeNeedsApproval,
  isOffered,
  addFee,
  removeFee,
} = useCreateLeaseForm()
const { t, locale } = useI18n()
const number = (n: number) => formatFormNumber(n, String(locale.value), currency)

/** Read-only basis of a fee row (how the catalog prices it). */
const basisCls =
  'flex h-9 items-center rounded-md border border-slate-200 bg-slate-50 px-2.5 text-[13px] text-slate-700'
function basisLabel(row: CatalogFeeRow): string {
  if (row.mode === 'multiple') return t('leases.createForm.basis.multipleOfRent')
  if (row.mode === 'percent') return t('leases.createForm.basis.percentOfRent')
  return t('leases.createForm.basis.fixed', { currency: currencyLabel })
}

// The charges widget follows the tenant's catalog on the first invoice; a direct lease always has it.
const showCharges = computed(() => !isProspect.value || isOffered(RECURRING_FEES_CODE))

const factorOf = (row: CatalogFeeRow) => rowFactor(row, form.feeOverrides[row.code], Number(form.rent) || 0)
const amountOf = (row: CatalogFeeRow) => rowAmount(row, form.feeOverrides[row.code], Number(form.rent) || 0)

/** An edit that lands back on the catalog default is not an override (it would be a deviation). An
 *  optional fee is charged only through its override, so it keeps one while turned on. */
function setFactor(row: CatalogFeeRow, value: number) {
  if (value === row.defaultFactor && !row.optional) delete form.feeOverrides[row.code]
  else form.feeOverrides[row.code] = { mode: row.mode, value }
}

const isOn = (row: CatalogFeeRow) => !row.optional || row.code in form.feeOverrides
function toggleOptional(row: CatalogFeeRow) {
  if (row.code in form.feeOverrides) delete form.feeOverrides[row.code]
  else form.feeOverrides[row.code] = { mode: row.mode, value: row.defaultFactor }
}
</script>
