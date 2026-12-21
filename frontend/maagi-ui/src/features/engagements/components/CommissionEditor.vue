<template>
  <div>
    <!-- Commission type -->
    <fieldset v-if="allowedTypes.length > 1" :disabled="disabled">
      <legend class="sr-only">{{ t('engagements.commission.typeLegend') }}</legend>
      <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
        <label
          v-for="kind in allowedTypes"
          :key="kind"
          class="flex items-center gap-2 rounded-lg border px-3 py-2.5 cursor-pointer text-sm focus-within:ring-2 focus-within:ring-primary-500"
          :class="model.type === kind ? 'border-primary-500 bg-primary-50 text-primary-900' : 'border-gray-200 bg-white text-gray-700 hover:bg-gray-50'"
        >
          <input
            v-model="model.type"
            type="radio"
            :value="kind"
            name="commission-type"
            class="text-primary-600 focus:ring-primary-500"
          />
          <span>{{ t(`engagements.commission.typeOptions.${service}.${kind}`) }}</span>
        </label>
      </div>
    </fieldset>

    <!-- Tax: imported percent, read-only -->
    <div
      v-if="service === 'tax' && model.type === 'percent'"
      class="rounded-lg border border-amber-200 bg-amber-50 p-3 text-sm text-amber-900 flex flex-wrap items-center justify-between gap-3"
      data-testid="tax-imported-percent"
    >
      <span>{{ importedTaxText }}</span>
      <button type="button" class="btn-outline" :disabled="disabled" @click="switchToFixed">
        {{ t('engagements.commission.switchToFixed') }}
      </button>
    </div>

    <div class="mt-4">
      <!-- Percent -->
      <div v-if="model.type === 'percent' && service !== 'tax'">
        <label for="commission-rate" class="block text-sm font-medium text-gray-700 mb-1">
          {{ t(`engagements.commission.rateLabel.${service}`) }} <span aria-hidden="true">*</span>
        </label>
        <div class="relative w-full sm:w-56">
          <input
            id="commission-rate"
            v-model.number="model.rate"
            type="number"
            step="0.01"
            min="0"
            max="100"
            inputmode="decimal"
            :disabled="disabled"
            :aria-invalid="hasError('RATE_INVALID') || undefined"
            class="w-full rounded-md border-gray-300 shadow-sm focus:ring-primary-500 focus:border-primary-500 pr-8"
          />
          <span class="absolute right-3 top-1/2 -translate-y-1/2 text-gray-400 text-sm" aria-hidden="true">%</span>
        </div>
      </div>

      <!-- Fixed -->
      <div v-else-if="model.type === 'fixed'">
        <label for="commission-amount" class="block text-sm font-medium text-gray-700 mb-1">
          {{ t(`engagements.commission.amountLabel.${service}`) }} <span aria-hidden="true">*</span>
        </label>
        <div class="relative w-full sm:w-72">
          <input
            id="commission-amount"
            v-model.number="model.amount"
            type="number"
            step="any"
            min="0"
            inputmode="decimal"
            :disabled="disabled"
            :aria-invalid="hasError('AMOUNT_INVALID') || undefined"
            class="w-full rounded-md border-gray-300 shadow-sm focus:ring-primary-500 focus:border-primary-500 pr-16"
          />
          <span class="absolute right-3 top-1/2 -translate-y-1/2 text-gray-400 text-sm" aria-hidden="true">{{ currency }}</span>
        </div>
        <p v-if="service === 'tax'" class="mt-2 text-xs text-gray-500">{{ t('engagements.commission.taxHint') }}</p>
      </div>

      <!-- Tiered -->
      <div v-else-if="model.type === 'tiered'" data-testid="tier-editor">
        <div class="overflow-x-auto rounded-lg border border-gray-200">
          <table class="min-w-full text-sm">
            <caption class="sr-only">{{ t('engagements.commission.tiersCaption') }}</caption>
            <thead class="bg-gray-50 text-xs uppercase text-gray-500">
              <tr>
                <th scope="col" class="px-3 py-2 text-left font-medium">{{ t(`engagements.commission.tierColumn.${service}`) }}</th>
                <th scope="col" class="px-3 py-2 text-left font-medium w-36">{{ t('engagements.commission.rate') }}</th>
                <th scope="col" class="px-3 py-2 w-10"><span class="sr-only">{{ t('engagements.commission.removeTier') }}</span></th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-100">
              <tr v-for="(row, i) in model.tiers" :key="i">
                <td class="px-3 py-2">
                  <div v-if="i < model.tiers.length - 1" class="flex flex-wrap items-center gap-2">
                    <label :for="`tier-limit-${i}`" class="text-gray-600 whitespace-nowrap">
                      {{ i === 0 ? t('engagements.commission.upTo') : t('engagements.commission.upToFrom', { from: fmtPrev(i) }) }}
                    </label>
                    <div class="relative w-44">
                      <input
                        :id="`tier-limit-${i}`"
                        v-model.number="row.up_to"
                        type="number"
                        min="0"
                        step="any"
                        inputmode="decimal"
                        :disabled="disabled"
                        :aria-invalid="hasError('TIERS_NOT_ASCENDING') || hasError('TIER_OPEN_NOT_LAST') || undefined"
                        class="w-full rounded-md border-gray-300 shadow-sm focus:ring-primary-500 focus:border-primary-500 pr-14"
                      />
                      <span class="absolute right-3 top-1/2 -translate-y-1/2 text-gray-400 text-xs" aria-hidden="true">{{ currency }}</span>
                    </div>
                  </div>
                  <span v-else class="text-gray-700">{{ labels[i] }}</span>
                  <p v-if="i < model.tiers.length - 1" class="mt-1 text-xs text-gray-500">{{ labels[i] }}</p>
                </td>
                <td class="px-3 py-2">
                  <label :for="`tier-rate-${i}`" class="sr-only">{{ t('engagements.commission.tierRateFor', { band: labels[i] }) }}</label>
                  <div class="relative">
                    <input
                      :id="`tier-rate-${i}`"
                      v-model.number="row.rate"
                      type="number"
                      min="0"
                      max="100"
                      step="0.01"
                      inputmode="decimal"
                      :disabled="disabled"
                      :aria-invalid="hasError('TIER_RATE_INVALID') || undefined"
                      class="w-full rounded-md border-gray-300 shadow-sm focus:ring-primary-500 focus:border-primary-500 pr-7"
                    />
                    <span class="absolute right-3 top-1/2 -translate-y-1/2 text-gray-400 text-xs" aria-hidden="true">%</span>
                  </div>
                </td>
                <td class="px-3 py-2 text-right">
                  <button
                    v-if="model.tiers.length > 2 && i < model.tiers.length - 1"
                    type="button"
                    class="p-1 rounded text-gray-400 hover:text-red-600 focus:outline-none focus:ring-2 focus:ring-primary-500"
                    :disabled="disabled"
                    :aria-label="t('engagements.commission.removeTierN', { n: i + 1 })"
                    @click="removeTier(i)"
                  >
                    <TrashIcon class="h-4 w-4" aria-hidden="true" />
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <button
          type="button"
          class="mt-2 inline-flex items-center gap-1 text-sm font-medium text-primary-600 hover:text-primary-700 focus:outline-none focus:ring-2 focus:ring-primary-500 rounded"
          :disabled="disabled"
          @click="addTier"
        >
          <PlusIcon class="h-4 w-4" aria-hidden="true" />
          {{ t('engagements.commission.addTier') }}
        </button>

        <fieldset class="mt-4" :disabled="disabled">
          <legend class="text-sm font-medium text-gray-700 mb-2">{{ t('engagements.commission.modeLegend') }}</legend>
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <label
              v-for="mode in modes"
              :key="mode"
              class="flex items-start gap-2 rounded-lg border p-3 cursor-pointer text-sm focus-within:ring-2 focus-within:ring-primary-500"
              :class="model.mode === mode ? 'border-primary-500 bg-primary-50' : 'border-gray-200 bg-white hover:bg-gray-50'"
            >
              <input v-model="model.mode" type="radio" :value="mode" name="commission-tier-mode" class="mt-0.5 text-primary-600 focus:ring-primary-500" />
              <span>
                <span class="block font-medium text-gray-900">{{ t(`engagements.commission.mode.${mode}.title`) }}</span>
                <span class="block text-xs text-gray-600">{{ t(`engagements.commission.mode.${mode}.help`) }}</span>
              </span>
            </label>
          </div>
        </fieldset>
      </div>
    </div>

    <!-- Validation messages -->
    <ul v-if="errors.length" class="mt-3 space-y-1" role="alert" data-testid="commission-errors">
      <li v-for="code in errors" :key="code" class="text-sm text-red-600">
        {{ t(`engagements.apiErrors.${code.toLowerCase()}`) }}
      </li>
    </ul>

    <!-- Worked example -->
    <div
      v-if="service !== 'tax' && sampleDefault !== null"
      class="mt-5 rounded-lg bg-blue-50 border border-blue-100 p-3"
      data-testid="worked-example"
    >
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex flex-wrap items-center gap-2 text-sm text-gray-700">
          <label for="commission-sample">{{ t(`engagements.commission.example.on.${service}`) }}</label>
          <div class="relative w-44">
            <input
              id="commission-sample"
              @input="sampleTouched = true"
              v-model.number="sample"
              type="number"
              min="0"
              step="any"
              inputmode="decimal"
              class="w-full rounded-md border-gray-300 shadow-sm focus:ring-primary-500 focus:border-primary-500 pr-14 text-sm"
            />
            <span class="absolute right-3 top-1/2 -translate-y-1/2 text-gray-400 text-xs" aria-hidden="true">{{ currency }}</span>
          </div>
        </div>
        <p class="text-sm font-semibold text-primary-700" aria-live="polite" data-testid="example-result">
          <template v-if="exampleValid">{{ t('engagements.commission.example.result', { amount: fmt(exampleCommission) }) }}</template>
          <template v-else>{{ t('engagements.commission.example.incomplete') }}</template>
        </p>
      </div>

      <!-- Active leases of the property (rental) -->
      <div v-if="service === 'rental' && leases.length > 0" class="mt-3 border-t border-blue-100 pt-3">
        <p class="text-xs font-medium text-gray-600 mb-1">{{ t('engagements.commission.example.leasesTitle') }}</p>
        <ul class="divide-y divide-blue-100 text-sm">
          <li v-for="lease in leases" :key="lease.id" class="flex items-center justify-between gap-3 py-1">
            <span class="text-gray-700 truncate">{{ lease.label }}</span>
            <span class="text-gray-600 whitespace-nowrap">
              {{ fmt(lease.rent) }}
              <span aria-hidden="true">→</span>
              <span class="sr-only">{{ t('engagements.commission.example.commissionSr') }}</span>
              <span class="font-medium text-gray-900">{{ exampleValid ? fmt(computeCommission(terms, lease.rent)) : '-' }}</span>
            </span>
          </li>
        </ul>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { PlusIcon, TrashIcon } from '@heroicons/vue/24/outline'
import { formatMoney, getDefaultCurrency } from '@/utils/currency'
import {
  allowedCommissionTypes,
  commissionTermsFromForm,
  computeCommission,
  summarizeCommission,
  tierLabels,
  validateCommission,
  type CommissionErrorCode,
  type CommissionFormState
} from '../engagementCommission'
import type { CommissionTierMode, EngagementType } from '@/types/engagement'

export interface SampleLease {
  id: string
  label: string
  rent: number
}

const props = withDefaults(
  defineProps<{
    service: EngagementType
    /** Error codes to display (already filtered by the parent: shown after a save attempt). */
    errors?: CommissionErrorCode[]
    leases?: SampleLease[]
    /** Default value of the editable sample amount (null hides the example). */
    sampleDefault?: number | null
    disabled?: boolean
  }>(),
  { errors: () => [], leases: () => [], sampleDefault: 750000, disabled: false }
)

const model = defineModel<CommissionFormState>({ required: true })

const { t } = useI18n()
const modes: CommissionTierMode[] = ['flat_by_band', 'progressive']
const currency = getDefaultCurrency()

const allowedTypes = computed(() => allowedCommissionTypes(props.service))
const fmt = (n: number) => formatMoney(n)

const terms = computed(() => commissionTermsFromForm(model.value))
const exampleValid = computed(() => validateCommission(terms.value, props.service).length === 0 && sample.value !== null && Number(sample.value) >= 0)

const sample = ref<number | null>(props.sampleDefault)
const sampleTouched = ref(false)
// Follow the default (lease rents load later) until the user types an amount.
watch(
  () => props.sampleDefault,
  v => {
    if (!sampleTouched.value) {
      sample.value = v
    }
  }
)

const exampleCommission = computed(() => computeCommission(terms.value, Number(sample.value) || 0))

const labels = computed(() =>
  tierLabels(
    model.value.tiers.map((row, i, arr) => ({ up_to: i === arr.length - 1 ? null : row.up_to, rate: row.rate ?? 0 })),
    fmt,
    t
  )
)

const importedTaxText = computed(() =>
  summarizeCommission(
    { engagement_type: 'tax', commission_type: 'percent', commission_rate: model.value.rate ?? undefined },
    t,
    fmt
  )
)

function fmtPrev(i: number): string {
  const prev = model.value.tiers[i - 1]?.up_to
  return prev != null ? fmt(prev) : '…'
}

function hasError(suffix: string): boolean {
  return props.errors.some(c => c.endsWith(suffix))
}

function addTier() {
  // New band goes before the open-ended last one.
  model.value.tiers.splice(model.value.tiers.length - 1, 0, { up_to: null, rate: null })
}

function removeTier(i: number) {
  if (model.value.tiers.length > 2) model.value.tiers.splice(i, 1)
}

function switchToFixed() {
  model.value.type = 'fixed'
  model.value.amount = 0
}
</script>
