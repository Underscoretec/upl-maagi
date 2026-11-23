<template>
  <div data-testid="country-tax-editor" class="space-y-6">
    <!-- Core settings -->
    <section class="rounded-lg border border-gray-100 bg-white p-5 shadow-sm">
      <label class="inline-flex items-center gap-2 text-sm font-medium text-gray-700">
        <input
          v-model="needsReview"
          type="checkbox"
          data-testid="cte-needs-review"
          class="rounded border-gray-300 text-primary-600 focus:ring-primary-500"
          @change="emitUpdate"
        />
        {{ t('admin.config.country.taxEditor.needsReview') }}
      </label>
      <p class="mt-1 text-xs text-gray-400">{{ t('admin.config.country.taxEditor.needsReviewHint') }}</p>

      <div class="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
        <div>
          <label for="cte-payment-schedule" class="block text-sm font-medium text-gray-700">{{ t('admin.config.country.taxEditor.paymentSchedule') }}</label>
          <input
            id="cte-payment-schedule"
            v-model="paymentSchedule"
            type="text"
            list="cte-payment-schedule-options"
            data-testid="cte-payment-schedule"
            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            @input="emitUpdate"
          />
          <datalist id="cte-payment-schedule-options">
            <option value="monthly" />
            <option value="quarterly" />
            <option value="biannual" />
            <option value="annual" />
          </datalist>
        </div>
        <div>
          <label for="cte-grace-period-days" class="block text-sm font-medium text-gray-700">{{ t('admin.config.country.taxEditor.gracePeriodDays') }}</label>
          <input
            id="cte-grace-period-days"
            v-model.number="gracePeriodDays"
            type="number"
            min="0"
            data-testid="cte-grace-period-days"
            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            @input="emitUpdate"
          />
        </div>
        <div>
          <label for="cte-penalty-rate" class="block text-sm font-medium text-gray-700">{{ t('admin.config.country.taxEditor.penaltyRate') }}</label>
          <input
            id="cte-penalty-rate"
            v-model.number="penaltyRate"
            type="number"
            step="0.001"
            min="0"
            data-testid="cte-penalty-rate"
            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            @input="emitUpdate"
          />
          <p class="mt-1 text-xs text-gray-400">{{ t('admin.config.country.taxEditor.penaltyRateHint') }}</p>
        </div>
        <div>
          <label for="cte-max-penalty-rate" class="block text-sm font-medium text-gray-700">{{ t('admin.config.country.taxEditor.maxPenaltyRate') }}</label>
          <input
            id="cte-max-penalty-rate"
            v-model.number="maxPenaltyRate"
            type="number"
            step="0.001"
            min="0"
            data-testid="cte-max-penalty-rate"
            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            @input="emitUpdate"
          />
          <p class="mt-1 text-xs text-gray-400">{{ t('admin.config.country.taxEditor.maxPenaltyRateHint') }}</p>
        </div>
        <div>
          <label for="cte-declaration-cycle" class="block text-sm font-medium text-gray-700">{{ t('admin.config.country.taxEditor.declarationCycle') }}</label>
          <input
            id="cte-declaration-cycle"
            v-model="declarationCycle"
            type="text"
            list="cte-declaration-cycle-options"
            data-testid="cte-declaration-cycle"
            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            @input="emitUpdate"
          />
          <datalist id="cte-declaration-cycle-options">
            <option value="annual" />
            <option value="quarterly" />
            <option value="biannual" />
            <option value="initial" />
            <option value="final" />
            <option value="amendment" />
          </datalist>
        </div>
        <div>
          <label for="cte-declaration-deadline" class="block text-sm font-medium text-gray-700">{{ t('admin.config.country.taxEditor.declarationDeadline') }}</label>
          <input
            id="cte-declaration-deadline"
            v-model="declarationDeadline"
            type="text"
            placeholder="MM-DD"
            data-testid="cte-declaration-deadline"
            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            @input="emitUpdate"
          />
          <p class="mt-1 text-xs text-gray-400">{{ t('admin.config.country.taxEditor.declarationDeadlineHint') }}</p>
        </div>
        <div>
          <label for="cte-amendment-period-days" class="block text-sm font-medium text-gray-700">{{ t('admin.config.country.taxEditor.amendmentPeriodDays') }}</label>
          <input
            id="cte-amendment-period-days"
            v-model.number="amendmentPeriodDays"
            type="number"
            min="0"
            data-testid="cte-amendment-period-days"
            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            @input="emitUpdate"
          />
        </div>
      </div>
    </section>

    <!-- Tax rates -->
    <section class="rounded-lg border border-gray-100 bg-white p-5 shadow-sm">
      <div class="flex items-center justify-between gap-3">
        <div>
          <h3 class="text-sm font-semibold text-gray-900">{{ t('admin.config.country.taxEditor.taxRatesTitle') }}</h3>
          <p class="mt-0.5 text-xs text-gray-500">{{ t('admin.config.country.taxEditor.taxRatesHint') }}</p>
        </div>
        <button
          type="button"
          data-testid="cte-rate-add"
          class="shrink-0 rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50"
          @click="addRateRow"
        >{{ t('admin.config.country.taxEditor.addRate') }}</button>
      </div>

      <p v-if="taxRates.length === 0" class="mt-4 text-sm text-gray-500">{{ t('admin.config.country.taxEditor.taxRatesEmpty') }}</p>
      <div v-else class="mt-4 overflow-x-auto">
        <table data-testid="cte-rate-table" class="min-w-full divide-y divide-gray-100 text-sm">
          <thead>
            <tr class="text-left text-xs font-medium uppercase tracking-wide text-gray-400">
              <th class="py-2 pr-3">{{ t('admin.config.country.taxEditor.rateKey') }}</th>
              <th class="py-2 pr-3">{{ t('admin.config.country.taxEditor.rateValue') }}</th>
              <th class="py-2"></th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-50">
            <tr v-for="(row, i) in taxRates" :key="i">
              <td class="py-2 pr-3">
                <input
                  :value="row.key"
                  type="text"
                  :data-testid="`cte-rate-key-${i}`"
                  class="block w-48 rounded border-gray-300 text-sm focus:border-primary-500 focus:ring-primary-500"
                  @input="updateRateRow(i, 'key', ($event.target as HTMLInputElement).value)"
                />
              </td>
              <td class="py-2 pr-3">
                <input
                  :value="row.value"
                  type="number"
                  step="0.001"
                  :data-testid="`cte-rate-value-${i}`"
                  class="block w-28 rounded border-gray-300 text-sm focus:border-primary-500 focus:ring-primary-500"
                  @input="updateRateRow(i, 'value', Number(($event.target as HTMLInputElement).value))"
                />
              </td>
              <td class="py-2 text-right">
                <button
                  type="button"
                  :data-testid="`cte-rate-remove-${i}`"
                  class="rounded-md border border-gray-200 bg-white px-2 py-1 text-xs font-medium text-gray-500 hover:bg-gray-50"
                  @click="removeRateRow(i)"
                >{{ t('admin.config.country.taxEditor.removeRate') }}</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>

    <!-- Exemption threshold -->
    <section class="rounded-lg border border-gray-100 bg-white p-5 shadow-sm">
      <h3 class="text-sm font-semibold text-gray-900">{{ t('admin.config.country.taxEditor.exemptionTitle') }}</h3>
      <div class="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2">
        <div>
          <label for="cte-exemption-amount" class="block text-sm font-medium text-gray-700">{{ t('admin.config.country.taxEditor.exemptionAmount') }}</label>
          <input
            id="cte-exemption-amount"
            v-model.number="exemptionAmount"
            type="number"
            min="0"
            data-testid="cte-exemption-amount"
            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            @input="emitUpdate"
          />
        </div>
        <div>
          <label for="cte-exemption-currency" class="block text-sm font-medium text-gray-700">{{ t('admin.config.country.taxEditor.exemptionCurrency') }}</label>
          <input
            id="cte-exemption-currency"
            v-model="exemptionCurrency"
            type="text"
            data-testid="cte-exemption-currency"
            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            @input="emitUpdate"
          />
        </div>
      </div>
    </section>

    <!-- Payment deadlines -->
    <section class="rounded-lg border border-gray-100 bg-white p-5 shadow-sm">
      <div class="flex items-center justify-between gap-3">
        <div>
          <h3 class="text-sm font-semibold text-gray-900">{{ t('admin.config.country.taxEditor.deadlinesTitle') }}</h3>
          <p class="mt-0.5 text-xs text-gray-500">{{ t('admin.config.country.taxEditor.deadlinesHint') }}</p>
        </div>
        <button
          type="button"
          data-testid="cte-deadline-add"
          class="shrink-0 rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50"
          @click="addDeadlineRow"
        >{{ t('admin.config.country.taxEditor.addDeadline') }}</button>
      </div>

      <p v-if="paymentDeadlines.length === 0" class="mt-4 text-sm text-gray-500">{{ t('admin.config.country.taxEditor.deadlinesEmpty') }}</p>
      <div v-else class="mt-4 overflow-x-auto">
        <table data-testid="cte-deadline-table" class="min-w-full divide-y divide-gray-100 text-sm">
          <thead>
            <tr class="text-left text-xs font-medium uppercase tracking-wide text-gray-400">
              <th class="py-2 pr-3">{{ t('admin.config.country.taxEditor.deadlineQuarter') }}</th>
              <th class="py-2 pr-3">{{ t('admin.config.country.taxEditor.deadlineMonth') }}</th>
              <th class="py-2 pr-3">{{ t('admin.config.country.taxEditor.deadlineDay') }}</th>
              <th class="py-2 pr-3">{{ t('admin.config.country.taxEditor.deadlineDescription') }}</th>
              <th class="py-2"></th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-50">
            <tr v-for="(d, i) in paymentDeadlines" :key="i">
              <td class="py-2 pr-3">
                <input
                  :value="d.quarter"
                  type="number"
                  :data-testid="`cte-deadline-quarter-${i}`"
                  class="block w-16 rounded border-gray-300 text-sm focus:border-primary-500 focus:ring-primary-500"
                  @input="updateDeadlineRow(i, 'quarter', Number(($event.target as HTMLInputElement).value))"
                />
              </td>
              <td class="py-2 pr-3">
                <input
                  :value="d.month"
                  type="number"
                  min="1"
                  max="12"
                  :data-testid="`cte-deadline-month-${i}`"
                  class="block w-16 rounded border-gray-300 text-sm focus:border-primary-500 focus:ring-primary-500"
                  @input="updateDeadlineRow(i, 'month', Number(($event.target as HTMLInputElement).value))"
                />
              </td>
              <td class="py-2 pr-3">
                <input
                  :value="d.day"
                  type="number"
                  min="1"
                  max="31"
                  :data-testid="`cte-deadline-day-${i}`"
                  class="block w-16 rounded border-gray-300 text-sm focus:border-primary-500 focus:ring-primary-500"
                  @input="updateDeadlineRow(i, 'day', Number(($event.target as HTMLInputElement).value))"
                />
              </td>
              <td class="py-2 pr-3">
                <input
                  :value="d.description"
                  type="text"
                  :data-testid="`cte-deadline-description-${i}`"
                  class="block w-48 rounded border-gray-300 text-sm focus:border-primary-500 focus:ring-primary-500"
                  @input="updateDeadlineRow(i, 'description', ($event.target as HTMLInputElement).value)"
                />
              </td>
              <td class="py-2 text-right">
                <button
                  type="button"
                  :data-testid="`cte-deadline-remove-${i}`"
                  class="rounded-md border border-gray-200 bg-white px-2 py-1 text-xs font-medium text-gray-500 hover:bg-gray-50"
                  @click="removeDeadlineRow(i)"
                >{{ t('admin.config.country.taxEditor.removeDeadline') }}</button>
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

// Controlled field-level editor for a country's `tax` config section
// (taxdomain.CountryTaxConfig shape, replacing a raw-JSON textarea). All wire
// keys stay snake_case — this component edits them directly rather than
// converting to camelCase.
//
// IMPORTANT: the emitted object is always built by spreading the current
// modelValue and overlaying only the keys this editor renders, so sibling
// keys it doesn't know about (e.g. country_code, created_at, or any
// not-yet-modeled field) survive a save untouched.

interface TaxRateRow {
  key: string
  value: number
}

interface PaymentDeadlineRow extends Record<string, unknown> {
  quarter: number
  month: number
  day: number
  description: string
}

const props = defineProps<{ modelValue: Record<string, unknown> }>()
const emit = defineEmits<{ (e: 'update:modelValue', v: Record<string, unknown>): void }>()

const { t } = useI18n()

const needsReview = ref(false)
const paymentSchedule = ref('')
const gracePeriodDays = ref(0)
const penaltyRate = ref(0)
const maxPenaltyRate = ref(0)
const declarationCycle = ref('')
const declarationDeadline = ref('')
const amendmentPeriodDays = ref(0)
const taxRates = ref<TaxRateRow[]>([])
const exemptionAmount = ref(0)
const exemptionCurrency = ref('')
const paymentDeadlines = ref<PaymentDeadlineRow[]>([])

function asRecord(v: unknown): Record<string, unknown> {
  return v && typeof v === 'object' && !Array.isArray(v) ? (v as Record<string, unknown>) : {}
}

function initFromModelValue() {
  const mv = props.modelValue ?? {}
  needsReview.value = mv._needs_review === true
  paymentSchedule.value = typeof mv.payment_schedule === 'string' ? mv.payment_schedule : ''
  gracePeriodDays.value = typeof mv.grace_period_days === 'number' ? mv.grace_period_days : 0
  penaltyRate.value = typeof mv.penalty_rate === 'number' ? mv.penalty_rate : 0
  maxPenaltyRate.value = typeof mv.max_penalty_rate === 'number' ? mv.max_penalty_rate : 0
  declarationCycle.value = typeof mv.declaration_cycle === 'string' ? mv.declaration_cycle : ''
  declarationDeadline.value = typeof mv.declaration_deadline === 'string' ? mv.declaration_deadline : ''
  amendmentPeriodDays.value = typeof mv.amendment_period_days === 'number' ? mv.amendment_period_days : 0

  const rates = asRecord(mv.tax_rates)
  taxRates.value = Object.entries(rates).map(([key, value]) => ({ key, value: typeof value === 'number' ? value : Number(value) || 0 }))

  const exemption = asRecord(mv.exemption_threshold)
  exemptionAmount.value = typeof exemption.amount === 'number' ? exemption.amount : 0
  exemptionCurrency.value = typeof exemption.currency === 'string' ? exemption.currency : ''

  paymentDeadlines.value = Array.isArray(mv.payment_deadlines)
    ? (mv.payment_deadlines as Record<string, unknown>[]).map(d => ({
        quarter: typeof d.quarter === 'number' ? d.quarter : 0,
        month: typeof d.month === 'number' ? d.month : 0,
        day: typeof d.day === 'number' ? d.day : 0,
        description: typeof d.description === 'string' ? d.description : '',
      }))
    : []
}

initFromModelValue()
watch(() => props.modelValue, initFromModelValue)

function addRateRow() {
  taxRates.value.push({ key: '', value: 0 })
  emitUpdate()
}

function updateRateRow(i: number, field: 'key' | 'value', value: string | number) {
  taxRates.value[i] = { ...taxRates.value[i], [field]: value } as TaxRateRow
  emitUpdate()
}

function removeRateRow(i: number) {
  taxRates.value.splice(i, 1)
  emitUpdate()
}

function addDeadlineRow() {
  paymentDeadlines.value.push({ quarter: paymentDeadlines.value.length + 1, month: 1, day: 1, description: '' })
  emitUpdate()
}

function updateDeadlineRow(i: number, field: keyof PaymentDeadlineRow, value: string | number) {
  paymentDeadlines.value[i] = { ...paymentDeadlines.value[i], [field]: value }
  emitUpdate()
}

function removeDeadlineRow(i: number) {
  paymentDeadlines.value.splice(i, 1)
  emitUpdate()
}

function emitUpdate() {
  const taxRatesMap: Record<string, number> = {}
  for (const row of taxRates.value) taxRatesMap[row.key] = row.value

  emit('update:modelValue', {
    ...props.modelValue,
    _needs_review: needsReview.value,
    payment_schedule: paymentSchedule.value,
    grace_period_days: gracePeriodDays.value,
    penalty_rate: penaltyRate.value,
    max_penalty_rate: maxPenaltyRate.value,
    declaration_cycle: declarationCycle.value,
    declaration_deadline: declarationDeadline.value,
    amendment_period_days: amendmentPeriodDays.value,
    tax_rates: taxRatesMap,
    exemption_threshold: {
      ...asRecord(props.modelValue?.exemption_threshold),
      amount: exemptionAmount.value,
      currency: exemptionCurrency.value,
    },
    payment_deadlines: paymentDeadlines.value.map(d => ({ ...d })),
  })
}
</script>
