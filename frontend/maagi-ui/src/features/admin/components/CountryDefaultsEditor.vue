<template>
  <div data-testid="country-defaults-editor" class="space-y-6">
    <!-- Payment profile -->
    <section class="rounded-lg border border-gray-100 bg-white p-5 shadow-sm">
      <h3 class="text-sm font-semibold text-gray-900">{{ t('admin.config.country.defaultsEditor.paymentProfileTitle') }}</h3>
      <div class="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
        <div>
          <label for="cde-basis" class="block text-sm font-medium text-gray-700">{{ t('admin.config.country.defaultsEditor.basis') }}</label>
          <select
            id="cde-basis"
            v-model="basis"
            data-testid="cde-basis"
            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            @change="emitUpdate"
          >
            <option value="advance">{{ t('admin.config.country.defaultsEditor.basisAdvance') }}</option>
            <option value="arrears">{{ t('admin.config.country.defaultsEditor.basisArrears') }}</option>
          </select>
        </div>
        <div>
          <label for="cde-frequency" class="block text-sm font-medium text-gray-700">{{ t('admin.config.country.defaultsEditor.frequency') }}</label>
          <select
            id="cde-frequency"
            v-model="frequency"
            data-testid="cde-frequency"
            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            @change="emitUpdate"
          >
            <option v-for="f in FREQUENCIES" :key="f" :value="f">{{ t(`admin.config.country.defaultsEditor.frequency${pascal(f)}`) }}</option>
          </select>
        </div>
        <div>
          <label for="cde-due-day" class="block text-sm font-medium text-gray-700">{{ t('admin.config.country.defaultsEditor.dueDay') }}</label>
          <input
            id="cde-due-day"
            v-model.number="dueDay"
            type="number"
            min="1"
            max="31"
            data-testid="cde-due-day"
            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            @input="emitUpdate"
          />
          <p class="mt-1 text-xs text-gray-400">{{ t('admin.config.country.defaultsEditor.dueDayHint') }}</p>
        </div>
        <div>
          <label for="cde-due-day-overflow" class="block text-sm font-medium text-gray-700">{{ t('admin.config.country.defaultsEditor.dueDayOverflow') }}</label>
          <select
            id="cde-due-day-overflow"
            v-model="dueDayOverflow"
            data-testid="cde-due-day-overflow"
            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            @change="emitUpdate"
          >
            <option value="clamp">{{ t('admin.config.country.defaultsEditor.dueDayOverflowClamp') }}</option>
            <option value="next_month">{{ t('admin.config.country.defaultsEditor.dueDayOverflowNextMonth') }}</option>
          </select>
        </div>
        <div>
          <label for="cde-grace-days" class="block text-sm font-medium text-gray-700">{{ t('admin.config.country.defaultsEditor.graceDays') }}</label>
          <input
            id="cde-grace-days"
            v-model="graceDays"
            type="number"
            min="0"
            data-testid="cde-grace-days"
            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            @input="emitUpdate"
          />
          <p class="mt-1 text-xs text-gray-400">{{ t('admin.config.country.defaultsEditor.graceDaysHint') }}</p>
        </div>
        <div>
          <label for="cde-lead-time-days" class="block text-sm font-medium text-gray-700">{{ t('admin.config.country.defaultsEditor.leadTimeDays') }}</label>
          <input
            id="cde-lead-time-days"
            v-model="leadTimeDays"
            type="number"
            min="0"
            data-testid="cde-lead-time-days"
            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            @input="emitUpdate"
          />
          <p class="mt-1 text-xs text-gray-400">{{ t('admin.config.country.defaultsEditor.leadTimeDaysHint') }}</p>
        </div>
      </div>

      <!-- First payment -->
      <h4 class="mt-6 text-sm font-semibold text-gray-900">{{ t('admin.config.country.defaultsEditor.firstPaymentTitle') }}</h4>
      <div class="mt-3 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
        <div>
          <label for="cde-deposit-months" class="block text-sm font-medium text-gray-700">{{ t('admin.config.country.defaultsEditor.depositMonths') }}</label>
          <input
            id="cde-deposit-months"
            v-model.number="depositMonths"
            type="number"
            min="0"
            max="12"
            data-testid="cde-deposit-months"
            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            @input="emitUpdate"
          />
        </div>
        <div>
          <label for="cde-prepaid-rent-months" class="block text-sm font-medium text-gray-700">{{ t('admin.config.country.defaultsEditor.prepaidRentMonths') }}</label>
          <input
            id="cde-prepaid-rent-months"
            v-model="prepaidRentMonths"
            type="number"
            min="0"
            data-testid="cde-prepaid-rent-months"
            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            @input="emitUpdate"
          />
          <p class="mt-1 text-xs text-gray-400">{{ t('admin.config.country.defaultsEditor.prepaidRentMonthsHint') }}</p>
        </div>
      </div>
      <div class="mt-4">
        <span class="block text-sm font-medium text-gray-700">{{ t('admin.config.country.defaultsEditor.feeCodes') }}</span>
        <p v-if="feeCatalog.length === 0" class="mt-1 text-xs text-gray-400">{{ t('admin.config.country.defaultsEditor.feeCodesEmpty') }}</p>
        <div v-else class="mt-2 flex flex-wrap gap-3">
          <label
            v-for="fee in feeCatalog"
            :key="fee.code"
            class="inline-flex items-center gap-1.5 text-sm text-gray-700"
          >
            <input
              type="checkbox"
              :data-testid="`cde-fee-code-${fee.code}`"
              :checked="feeCodes.includes(fee.code)"
              class="rounded border-gray-300 text-primary-600 focus:ring-primary-500"
              @change="toggleFeeCode(fee.code)"
            />
            {{ fee.code }}
          </label>
        </div>
      </div>
    </section>

    <!-- Country settings -->
    <section class="rounded-lg border border-gray-100 bg-white p-5 shadow-sm">
      <h3 class="text-sm font-semibold text-gray-900">{{ t('admin.config.country.defaultsEditor.scalarsTitle') }}</h3>
      <div class="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
        <div>
          <label for="cde-currency" class="block text-sm font-medium text-gray-700">{{ t('admin.config.country.defaultsEditor.currency') }}</label>
          <input
            id="cde-currency"
            v-model="currency"
            type="text"
            data-testid="cde-currency"
            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            @input="emitUpdate"
          />
          <p class="mt-1 text-xs text-gray-400">{{ t('admin.config.country.defaultsEditor.currencyHint') }}</p>
        </div>
        <div>
          <label for="cde-dial-code" class="block text-sm font-medium text-gray-700">{{ t('admin.config.country.defaultsEditor.dialCode') }}</label>
          <input
            id="cde-dial-code"
            v-model="defaultDialCode"
            type="text"
            data-testid="cde-dial-code"
            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            @input="emitUpdate"
          />
          <p class="mt-1 text-xs text-gray-400">{{ t('admin.config.country.defaultsEditor.dialCodeHint') }}</p>
        </div>
        <div>
          <label for="cde-preferred-phone-countries" class="block text-sm font-medium text-gray-700">{{ t('admin.config.country.defaultsEditor.preferredPhoneCountries') }}</label>
          <input
            id="cde-preferred-phone-countries"
            v-model="preferredPhoneCountries"
            type="text"
            data-testid="cde-preferred-phone-countries"
            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            @input="emitUpdate"
          />
          <p class="mt-1 text-xs text-gray-400">{{ t('admin.config.country.defaultsEditor.preferredPhoneCountriesHint') }}</p>
        </div>
        <div>
          <label for="cde-invoice-tax-line" class="block text-sm font-medium text-gray-700">{{ t('admin.config.country.defaultsEditor.invoiceTaxLine') }}</label>
          <select
            id="cde-invoice-tax-line"
            v-model="invoiceTaxLine"
            data-testid="cde-invoice-tax-line"
            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            @change="emitUpdate"
          >
            <option value="auto">{{ t('admin.config.country.defaultsEditor.invoiceTaxLineAuto') }}</option>
            <option value="hidden">{{ t('admin.config.country.defaultsEditor.invoiceTaxLineHidden') }}</option>
            <option value="always">{{ t('admin.config.country.defaultsEditor.invoiceTaxLineAlways') }}</option>
          </select>
        </div>
      </div>
    </section>

    <!-- Fee catalog -->
    <section class="rounded-lg border border-gray-100 bg-white p-5 shadow-sm">
      <div class="flex items-center justify-between gap-3">
        <div>
          <h3 class="text-sm font-semibold text-gray-900">{{ t('admin.config.country.defaultsEditor.feeCatalogTitle') }}</h3>
          <p class="mt-0.5 text-xs text-gray-500">{{ t('admin.config.country.defaultsEditor.feeCatalogHint') }}</p>
        </div>
        <button
          type="button"
          data-testid="cde-fee-add"
          class="shrink-0 rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50"
          @click="addFeeRow"
        >{{ t('admin.config.country.defaultsEditor.addFee') }}</button>
      </div>

      <p v-if="feeCatalog.length === 0" class="mt-4 text-sm text-gray-500">{{ t('admin.config.country.defaultsEditor.feeCatalogEmpty') }}</p>
      <div v-else class="mt-4 overflow-x-auto">
        <table data-testid="cde-fee-table" class="min-w-full divide-y divide-gray-100 text-sm">
          <thead>
            <tr class="text-left text-xs font-medium uppercase tracking-wide text-gray-400">
              <th class="py-2 pr-3">{{ t('admin.config.country.defaultsEditor.feeCode') }}</th>
              <th class="py-2 pr-3">{{ t('admin.config.country.defaultsEditor.feeLabelFr') }}</th>
              <th class="py-2 pr-3">{{ t('admin.config.country.defaultsEditor.feeLabelEn') }}</th>
              <th class="py-2 pr-3">{{ t('admin.config.country.defaultsEditor.feeKind') }}</th>
              <th class="py-2 pr-3">{{ t('admin.config.country.defaultsEditor.feeAmount') }}</th>
              <th class="py-2 pr-3">{{ t('admin.config.country.defaultsEditor.feeBase') }}</th>
              <th class="py-2"></th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-50">
            <tr v-for="(fee, i) in feeCatalog" :key="i">
              <td class="py-2 pr-3">
                <input
                  :value="fee.code"
                  type="text"
                  :data-testid="`cde-fee-code-input-${i}`"
                  class="block w-28 rounded border-gray-300 text-sm focus:border-primary-500 focus:ring-primary-500"
                  @input="updateFeeField(i, 'code', ($event.target as HTMLInputElement).value)"
                />
              </td>
              <td class="py-2 pr-3">
                <input
                  :value="feeTranslation(fee, 'fr')"
                  type="text"
                  :data-testid="`cde-fee-label-fr-${i}`"
                  class="block w-32 rounded border-gray-300 text-sm focus:border-primary-500 focus:ring-primary-500"
                  @input="updateFeeTranslation(i, 'fr', ($event.target as HTMLInputElement).value)"
                />
              </td>
              <td class="py-2 pr-3">
                <input
                  :value="feeTranslation(fee, 'en')"
                  type="text"
                  :data-testid="`cde-fee-label-en-${i}`"
                  class="block w-32 rounded border-gray-300 text-sm focus:border-primary-500 focus:ring-primary-500"
                  @input="updateFeeTranslation(i, 'en', ($event.target as HTMLInputElement).value)"
                />
              </td>
              <td class="py-2 pr-3">
                <select
                  :value="fee.default_kind"
                  :data-testid="`cde-fee-kind-${i}`"
                  class="block w-40 rounded border-gray-300 text-sm focus:border-primary-500 focus:ring-primary-500"
                  @change="updateFeeField(i, 'default_kind', ($event.target as HTMLSelectElement).value)"
                >
                  <option value="fixed">{{ t('admin.config.country.defaultsEditor.feeKindFixed') }}</option>
                  <option value="percent_of_monthly_rent">{{ t('admin.config.country.defaultsEditor.feeKindPercentOfMonthlyRent') }}</option>
                  <option value="percent_of_base">{{ t('admin.config.country.defaultsEditor.feeKindPercentOfBase') }}</option>
                  <option value="fixed_per_unit">{{ t('admin.config.country.defaultsEditor.feeKindFixedPerUnit') }}</option>
                  <option value="operator_input">{{ t('admin.config.country.defaultsEditor.feeKindOperatorInput') }}</option>
                </select>
              </td>
              <td class="py-2 pr-3">
                <input
                  :value="fee.default_amount"
                  type="text"
                  :title="t('admin.config.country.defaultsEditor.feeAmountHint')"
                  :data-testid="`cde-fee-amount-${i}`"
                  class="block w-24 rounded border-gray-300 text-sm focus:border-primary-500 focus:ring-primary-500"
                  @input="updateFeeField(i, 'default_amount', ($event.target as HTMLInputElement).value)"
                />
              </td>
              <td class="py-2 pr-3">
                <select
                  :value="fee.base ?? ''"
                  :data-testid="`cde-fee-base-${i}`"
                  class="block w-40 rounded border-gray-300 text-sm focus:border-primary-500 focus:ring-primary-500"
                  @change="updateFeeBase(i, ($event.target as HTMLSelectElement).value)"
                >
                  <option value="">{{ t('admin.config.country.defaultsEditor.feeBaseNone') }}</option>
                  <option value="monthly_rent">{{ t('admin.config.country.defaultsEditor.feeBaseMonthlyRent') }}</option>
                  <option value="monthly_rent_times_lease_months">{{ t('admin.config.country.defaultsEditor.feeBaseMonthlyRentTimesLeaseMonths') }}</option>
                  <option value="invoice_total">{{ t('admin.config.country.defaultsEditor.feeBaseInvoiceTotal') }}</option>
                </select>
              </td>
              <td class="py-2 text-right">
                <button
                  type="button"
                  :data-testid="`cde-fee-remove-${i}`"
                  class="rounded-md border border-gray-200 bg-white px-2 py-1 text-xs font-medium text-gray-500 hover:bg-gray-50"
                  @click="removeFeeRow(i)"
                >{{ t('admin.config.country.defaultsEditor.removeFee') }}</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>

    <!-- Payment methods -->
    <section class="rounded-lg border border-gray-100 bg-white p-5 shadow-sm">
      <div class="flex items-center justify-between gap-3">
        <div>
          <h3 class="text-sm font-semibold text-gray-900">{{ t('admin.config.country.defaultsEditor.paymentMethodsTitle') }}</h3>
          <p class="mt-0.5 text-xs text-gray-500">{{ t('admin.config.country.defaultsEditor.paymentMethodsHint') }}</p>
        </div>
        <button
          type="button"
          data-testid="cde-pm-add"
          class="shrink-0 rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50"
          @click="addPaymentMethodRow"
        >{{ t('admin.config.country.defaultsEditor.addPaymentMethod') }}</button>
      </div>

      <p v-if="paymentMethods.length === 0" class="mt-4 text-sm text-gray-500">{{ t('admin.config.country.defaultsEditor.paymentMethodsEmpty') }}</p>
      <div v-else class="mt-4 overflow-x-auto">
        <table data-testid="cde-pm-table" class="min-w-full divide-y divide-gray-100 text-sm">
          <thead>
            <tr class="text-left text-xs font-medium uppercase tracking-wide text-gray-400">
              <th class="py-2 pr-3">{{ t('admin.config.country.defaultsEditor.pmCode') }}</th>
              <th class="py-2 pr-3">{{ t('admin.config.country.defaultsEditor.pmLabelEn') }}</th>
              <th class="py-2 pr-3">{{ t('admin.config.country.defaultsEditor.pmLabelFr') }}</th>
              <th class="py-2 pr-3">{{ t('admin.config.country.defaultsEditor.pmSortOrder') }}</th>
              <th class="py-2"></th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-50">
            <tr v-for="(pm, i) in paymentMethods" :key="i">
              <td class="py-2 pr-3">
                <input
                  :value="pm.code"
                  type="text"
                  :data-testid="`cde-pm-code-${i}`"
                  class="block w-28 rounded border-gray-300 text-sm focus:border-primary-500 focus:ring-primary-500"
                  @input="updatePaymentMethodField(i, 'code', ($event.target as HTMLInputElement).value)"
                />
              </td>
              <td class="py-2 pr-3">
                <input
                  :value="pm.label_en"
                  type="text"
                  :data-testid="`cde-pm-label-en-${i}`"
                  class="block w-36 rounded border-gray-300 text-sm focus:border-primary-500 focus:ring-primary-500"
                  @input="updatePaymentMethodField(i, 'label_en', ($event.target as HTMLInputElement).value)"
                />
              </td>
              <td class="py-2 pr-3">
                <input
                  :value="pm.label_fr"
                  type="text"
                  :data-testid="`cde-pm-label-fr-${i}`"
                  class="block w-36 rounded border-gray-300 text-sm focus:border-primary-500 focus:ring-primary-500"
                  @input="updatePaymentMethodField(i, 'label_fr', ($event.target as HTMLInputElement).value)"
                />
              </td>
              <td class="py-2 pr-3">
                <input
                  :value="pm.sort_order"
                  type="number"
                  :data-testid="`cde-pm-sort-${i}`"
                  class="block w-20 rounded border-gray-300 text-sm focus:border-primary-500 focus:ring-primary-500"
                  @input="updatePaymentMethodField(i, 'sort_order', Number(($event.target as HTMLInputElement).value))"
                />
              </td>
              <td class="py-2 text-right">
                <button
                  type="button"
                  :data-testid="`cde-pm-remove-${i}`"
                  class="rounded-md border border-gray-200 bg-white px-2 py-1 text-xs font-medium text-gray-500 hover:bg-gray-50"
                  @click="removePaymentMethodRow(i)"
                >{{ t('admin.config.country.defaultsEditor.removePaymentMethod') }}</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

// Controlled field-level editor for a country's `defaults` config section
// (replaces a raw-JSON textarea). All wire keys stay snake_case — this
// component edits them directly rather than converting to camelCase.
//
// IMPORTANT: the emitted object is always built by spreading the current
// modelValue and overlaying only the keys this editor renders, so sibling
// keys it doesn't know about (e.g. charge_schedule, move_inspection_template,
// renter_document_culture) survive a save untouched.

type FeeRow = Record<string, unknown> & {
  code: string
  translations: Record<string, string>
  default_kind: string
  default_amount: string
  base?: string
}

type PaymentMethodRow = Record<string, unknown> & {
  code: string
  label_en: string
  label_fr: string
  sort_order: number
}

const props = defineProps<{ modelValue: Record<string, unknown> }>()
const emit = defineEmits<{ (e: 'update:modelValue', v: Record<string, unknown>): void }>()

const { t } = useI18n()

const FREQUENCIES = ['monthly', 'bimonthly', 'quarterly', 'quadrimonthly', 'semi_annually', 'annually'] as const

/** "semi_annually" -> "SemiAnnually" (matches the i18n key suffixes above). */
function pascal(s: string): string {
  return s.split('_').map(w => w.charAt(0).toUpperCase() + w.slice(1)).join('')
}

const basis = ref('advance')
const frequency = ref('monthly')
const dueDay = ref(1)
const dueDayOverflow = ref('clamp')
const graceDays = ref('')
const leadTimeDays = ref('')
const depositMonths = ref(0)
const prepaidRentMonths = ref('')
const feeCodes = ref<string[]>([])
const currency = ref('')
const defaultDialCode = ref('')
// Countries listed first in phone pickers, typed as ISO codes: "CI, SN, FR".
const preferredPhoneCountries = ref('')
const invoiceTaxLine = ref('auto')
const feeCatalog = ref<FeeRow[]>([])
const paymentMethods = ref<PaymentMethodRow[]>([])

function asRecord(v: unknown): Record<string, unknown> {
  return v && typeof v === 'object' && !Array.isArray(v) ? (v as Record<string, unknown>) : {}
}

function initFromModelValue() {
  const mv = props.modelValue ?? {}
  const pp = asRecord(mv.payment_profile)
  basis.value = typeof pp.basis === 'string' ? pp.basis : 'advance'
  frequency.value = typeof pp.frequency === 'string' ? pp.frequency : 'monthly'
  dueDay.value = typeof pp.due_day === 'number' ? pp.due_day : 1
  dueDayOverflow.value = typeof pp.due_day_overflow === 'string' ? pp.due_day_overflow : 'clamp'
  graceDays.value = pp.grace_days !== undefined && pp.grace_days !== null ? String(pp.grace_days) : ''
  leadTimeDays.value = pp.lead_time_days !== undefined && pp.lead_time_days !== null ? String(pp.lead_time_days) : ''

  const fp = asRecord(pp.first_payment)
  depositMonths.value = typeof fp.deposit_months === 'number' ? fp.deposit_months : 0
  prepaidRentMonths.value = fp.prepaid_rent_months !== undefined && fp.prepaid_rent_months !== null ? String(fp.prepaid_rent_months) : ''
  feeCodes.value = Array.isArray(fp.fee_codes) ? [...(fp.fee_codes as string[])] : []

  currency.value = typeof mv.currency === 'string' ? mv.currency : ''
  defaultDialCode.value = typeof mv.default_dial_code === 'string' ? mv.default_dial_code : ''
  preferredPhoneCountries.value = Array.isArray(mv.preferred_phone_countries) ? (mv.preferred_phone_countries as string[]).join(', ') : ''
  invoiceTaxLine.value = typeof mv.invoice_tax_line === 'string' ? mv.invoice_tax_line : 'auto'

  feeCatalog.value = Array.isArray(mv.fee_catalog)
    ? (mv.fee_catalog as Record<string, unknown>[]).map(f => ({ ...f }) as FeeRow)
    : []
  paymentMethods.value = Array.isArray(mv.payment_methods)
    ? (mv.payment_methods as Record<string, unknown>[]).map(m => ({ ...m }) as PaymentMethodRow)
    : []
}

initFromModelValue()
watch(() => props.modelValue, initFromModelValue)

function feeTranslation(fee: FeeRow, locale: 'fr' | 'en'): string {
  return fee.translations?.[locale] ?? ''
}

function updateFeeField(i: number, field: string, value: unknown) {
  feeCatalog.value[i] = { ...feeCatalog.value[i], [field]: value }
  emitUpdate()
}

function updateFeeTranslation(i: number, locale: 'fr' | 'en', value: string) {
  const fee = feeCatalog.value[i]
  feeCatalog.value[i] = { ...fee, translations: { ...(fee.translations ?? {}), [locale]: value } }
  emitUpdate()
}

function updateFeeBase(i: number, value: string) {
  const fee = { ...feeCatalog.value[i] } as FeeRow
  if (value === '') delete fee.base
  else fee.base = value
  feeCatalog.value[i] = fee
  emitUpdate()
}

function addFeeRow() {
  feeCatalog.value.push({
    code: '',
    translations: { fr: '', en: '' },
    default_kind: 'fixed',
    default_amount: '0',
  })
  emitUpdate()
}

function removeFeeRow(i: number) {
  const removed = feeCatalog.value[i]
  feeCatalog.value.splice(i, 1)
  // Drop the removed code from the first-payment fee selection too.
  if (removed && feeCodes.value.includes(removed.code)) {
    feeCodes.value = feeCodes.value.filter(c => c !== removed.code)
  }
  emitUpdate()
}

function toggleFeeCode(code: string) {
  feeCodes.value = feeCodes.value.includes(code)
    ? feeCodes.value.filter(c => c !== code)
    : [...feeCodes.value, code]
  emitUpdate()
}

function updatePaymentMethodField(i: number, field: string, value: unknown) {
  paymentMethods.value[i] = { ...paymentMethods.value[i], [field]: value }
  emitUpdate()
}

function addPaymentMethodRow() {
  paymentMethods.value.push({ code: '', label_en: '', label_fr: '', sort_order: paymentMethods.value.length })
  emitUpdate()
}

function removePaymentMethodRow(i: number) {
  paymentMethods.value.splice(i, 1)
  emitUpdate()
}

function emitUpdate() {
  const basePP = asRecord(props.modelValue?.payment_profile)
  const baseFP = asRecord(basePP.first_payment)

  const firstPayment: Record<string, unknown> = {
    ...baseFP,
    deposit_months: depositMonths.value,
    fee_codes: [...feeCodes.value],
  }
  if (prepaidRentMonths.value.trim() !== '') firstPayment.prepaid_rent_months = Number(prepaidRentMonths.value)
  else delete firstPayment.prepaid_rent_months

  const paymentProfile: Record<string, unknown> = {
    ...basePP,
    basis: basis.value,
    frequency: frequency.value,
    due_day: dueDay.value,
    due_day_overflow: dueDayOverflow.value,
    first_payment: firstPayment,
  }
  if (graceDays.value.trim() !== '') paymentProfile.grace_days = Number(graceDays.value)
  else delete paymentProfile.grace_days
  if (leadTimeDays.value.trim() !== '') paymentProfile.lead_time_days = Number(leadTimeDays.value)
  else delete paymentProfile.lead_time_days

  emit('update:modelValue', {
    ...props.modelValue,
    payment_profile: paymentProfile,
    currency: currency.value,
    default_dial_code: defaultDialCode.value,
    preferred_phone_countries: preferredPhoneCountries.value
      .split(/[\s,;]+/)
      .map((c) => c.trim().toUpperCase())
      .filter((c) => /^[A-Z]{2}$/.test(c)),
    invoice_tax_line: invoiceTaxLine.value,
    fee_catalog: feeCatalog.value.map(f => ({ ...f })),
    payment_methods: paymentMethods.value.map(m => ({ ...m })),
  })
}
</script>
