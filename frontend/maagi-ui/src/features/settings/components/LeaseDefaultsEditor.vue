<template>
  <div data-testid="lease-defaults-editor" class="bg-white shadow rounded-lg">
    <div class="px-4 py-5 sm:p-6">
      <div class="mb-5">
        <h3 class="text-lg font-medium text-gray-900">{{ t('leaseDefaults.profile.title') }}</h3>
        <p class="mt-1 text-sm text-gray-500 max-w-2xl">{{ t('leaseDefaults.profile.subtitle') }}</p>
      </div>

      <!-- Inheritance banner: values come from country defaults unless overridden -->
      <div
        v-if="hasInheritance"
        data-testid="ldp-inheritance-banner"
        class="mb-5 flex items-start gap-2 rounded-md bg-emerald-50 p-3 text-sm text-emerald-800"
      >
        <span aria-hidden="true">🌍</span>
        <span>{{ t('leaseDefaults.profile.inheritanceBanner') }}</span>
      </div>

      <form class="space-y-5" @submit.prevent="handleSave">
        <!-- Basis -->
        <div>
          <label for="ldp-basis" class="flex items-center text-sm font-medium text-gray-700">
            {{ t('leaseDefaults.profile.basis.label') }}
            <OriginPill :origin="ppOrigin('basis')" />
          </label>
          <select
            id="ldp-basis"
            v-model="profile.basis"
            data-testid="ldp-basis"
            class="mt-1 block w-full max-w-md rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
          >
            <option value="advance">{{ t('leaseDefaults.profile.basis.advance') }}</option>
            <option value="arrears">{{ t('leaseDefaults.profile.basis.arrears') }}</option>
          </select>
        </div>

        <!-- Frequency -->
        <div>
          <label for="ldp-frequency" class="flex items-center text-sm font-medium text-gray-700">
            {{ t('leaseDefaults.profile.frequency.label') }}
            <OriginPill :origin="ppOrigin('frequency')" />
          </label>
          <select
            id="ldp-frequency"
            v-model="profile.frequency"
            data-testid="ldp-frequency"
            class="mt-1 block w-full max-w-md rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
          >
            <option v-for="f in frequencies" :key="f" :value="f">
              {{ t(`leaseDefaults.profile.frequency.${f}`) }}
            </option>
          </select>
        </div>

        <!-- Due day + grace days + overflow -->
        <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
          <div>
            <label for="ldp-due-day" class="flex items-center text-sm font-medium text-gray-700">
              {{ t('leaseDefaults.profile.dueDay.label') }}
              <OriginPill :origin="ppOrigin('due_day')" />
            </label>
            <input
              id="ldp-due-day"
              v-model.number="profile.dueDay"
              type="number"
              min="1"
              max="31"
              data-testid="ldp-due-day"
              class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            />
            <p class="mt-1 text-xs text-gray-500">{{ t('leaseDefaults.profile.dueDay.help') }}</p>
          </div>
          <div>
            <label for="ldp-grace-days" class="flex items-center text-sm font-medium text-gray-700">
              {{ t('leaseDefaults.profile.graceDays.label') }}
              <OriginPill :origin="ppOrigin('grace_days')" />
            </label>
            <input
              id="ldp-grace-days"
              v-model.number="profile.graceDays"
              type="number"
              min="0"
              max="31"
              data-testid="ldp-grace-days"
              class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            />
            <p class="mt-1 text-xs text-gray-500">{{ t('leaseDefaults.profile.graceDays.help') }}</p>
          </div>
          <div>
            <label for="ldp-overflow" class="flex items-center text-sm font-medium text-gray-700">
              {{ t('leaseDefaults.profile.overflow.label') }}
              <OriginPill :origin="ppOrigin('due_day_overflow')" />
            </label>
            <select
              id="ldp-overflow"
              v-model="profile.dueDayOverflow"
              data-testid="ldp-overflow"
              class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            >
              <option value="clamp">{{ t('leaseDefaults.profile.overflow.clamp') }}</option>
              <option value="next_month">{{ t('leaseDefaults.profile.overflow.next_month') }}</option>
            </select>
          </div>
        </div>

        <p
          v-if="gracePreview"
          data-testid="ldp-grace-preview"
          class="text-xs text-gray-600 -mt-2"
        >
          {{ gracePreview }}
        </p>

        <!-- First-payment composition -->
        <div class="border-t pt-4">
          <h4 class="text-sm font-semibold text-gray-700 uppercase tracking-wide">
            {{ t('leaseDefaults.profile.firstPayment.title') }}
          </h4>
          <p class="mt-1 text-xs text-gray-500">{{ t('leaseDefaults.profile.firstPayment.subtitle') }}</p>

          <div class="mt-4 grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label for="ldp-deposit-months" class="flex items-center text-sm font-medium text-gray-700">
                {{ t('leaseDefaults.profile.firstPayment.depositMonths') }}
                <OriginPill :origin="fpOrigin('deposit_months')" />
              </label>
              <input
                id="ldp-deposit-months"
                v-model.number="depositMonthsInput"
                type="number"
                min="0"
                max="12"
                data-testid="ldp-deposit-months"
                class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
              />
              <p class="mt-1 text-xs text-gray-500">{{ t('leaseDefaults.profile.firstPayment.depositMonthsHelp') }}</p>
            </div>
            <div>
              <label for="ldp-prepaid-months" class="flex items-center text-sm font-medium text-gray-700">
                {{ t('leaseDefaults.profile.firstPayment.prepaidRentMonths') }}
                <OriginPill :origin="fpOrigin('prepaid_rent_months')" />
              </label>
              <input
                id="ldp-prepaid-months"
                v-model="prepaidMonthsInput"
                type="number"
                min="0"
                max="12"
                data-testid="ldp-prepaid-months"
                class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                placeholder="auto"
              />
              <p class="mt-1 text-xs text-gray-500">{{ t('leaseDefaults.profile.firstPayment.prepaidRentMonthsHelp') }}</p>
            </div>
          </div>

          <div class="mt-4">
            <label for="ldp-fee-codes" class="flex items-center text-sm font-medium text-gray-700">
              {{ t('leaseDefaults.profile.firstPayment.feeCodes') }}
              <OriginPill :origin="fpOrigin('fee_codes')" />
            </label>
            <input
              id="ldp-fee-codes"
              v-model="feeCodesInput"
              type="text"
              data-testid="ldp-fee-codes"
              placeholder="agency_fee, registration_fee"
              class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            />
            <p class="mt-1 text-xs text-gray-500">{{ t('leaseDefaults.profile.firstPayment.feeCodesHelp') }}</p>
            <!-- Available-but-unselected country fees, so it's clear the fee list
                 is a full-replacement selection from the catalog, not additive. -->
            <p
              v-if="availableUnselectedFees.length"
              data-testid="ldp-fee-codes-available"
              class="mt-1 text-xs text-gray-500"
            >
              {{ t('leaseDefaults.profile.firstPayment.feeCodesAvailable', { codes: availableUnselectedFees.join(', ') }) }}
            </p>
          </div>
        </div>

        <!-- Error -->
        <div v-if="errorMessage" data-testid="ldp-error" class="rounded-md bg-red-50 p-3 text-sm text-red-700">
          {{ errorMessage }}
        </div>

        <!-- Save -->
        <div class="flex justify-end pt-2">
          <button
            type="submit"
            :disabled="saving"
            data-testid="ldp-save"
            class="inline-flex justify-center rounded-md border border-transparent bg-primary-600 px-4 py-2 text-sm font-medium text-white shadow-sm hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 disabled:opacity-50"
          >
            {{ saving ? t('leaseDefaults.profile.saving') : t('leaseDefaults.profile.save') }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, h, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { requestChangeReason } from '@/composables/useChangeReason'
import {
  leaseDefaultsApi,
  LeaseDefaultsApiError,
  type PaymentProfile,
  type PaymentFrequency,
  type FieldOrigin,
  type EffectiveSection,
} from '@/services/leaseDefaultsApi'

const props = defineProps<{
  initial: PaymentProfile | undefined
}>()

const emit = defineEmits<{
  (e: 'saved', profile: PaymentProfile): void
}>()

const { t } = useI18n()

// Small inline pill rendered next to each field label to show whether the
// effective value is inherited (country/platform default) or a custom agency
// override. Nothing renders when the origin is unknown (no country pack).
const OriginPill = (p: { origin?: FieldOrigin }) => {
  if (!p.origin) return null
  const inherited = p.origin === 'inherited'
  return h(
    'span',
    {
      'data-testid': `ldp-origin-${p.origin}`,
      class: [
        'ml-2 inline-flex items-center rounded px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-wide',
        inherited ? 'bg-emerald-100 text-emerald-700' : 'bg-amber-100 text-amber-700',
      ],
    },
    t(`leaseDefaults.origin.${p.origin}`)
  )
}

const frequencies: PaymentFrequency[] = [
  'monthly', 'bimonthly', 'quarterly', 'quadrimonthly', 'semi_annually', 'annually',
]

const profile = reactive<PaymentProfile>({
  basis: 'advance',
  frequency: 'monthly',
  dueDay: 1,
  dueDayOverflow: 'clamp',
  graceDays: 0,
  firstPayment: { depositMonths: 0, prepaidRentMonths: null, feeCodes: [] },
})

const depositMonthsInput = ref<number>(0)
const prepaidMonthsInput = ref<string>('')  // empty string = inherit
const feeCodesInput = ref<string>('')

const saving = ref(false)
const errorMessage = ref('')

// Resolved provenance from GET /settings/financial/effective.
const ppOrigins = ref<Record<string, FieldOrigin>>({})
const fpOrigins = ref<Record<string, FieldOrigin>>({})
const availableFeeCodes = ref<string[]>([])

const hasInheritance = computed(
  () => Object.keys(ppOrigins.value).length > 0 || Object.keys(fpOrigins.value).length > 0
)

function ppOrigin(field: string): FieldOrigin | undefined {
  return ppOrigins.value[field]
}
function fpOrigin(field: string): FieldOrigin | undefined {
  return fpOrigins.value[field]
}

// Catalog fee codes not currently selected for the first invoice — surfaced so
// it's clear the fee list is a full-replacement selection, not additive.
const availableUnselectedFees = computed(() =>
  availableFeeCodes.value.filter(c => !parsedFeeCodes.value.includes(c))
)

/** Prefill the form from the resolved effective section (so inherited country
 *  values are visible, not just the tenant's sparse override). */
function prefillFromEffective(pp: EffectiveSection, fp: EffectiveSection) {
  const pe = pp.effective
  if (typeof pe.basis === 'string') profile.basis = pe.basis as PaymentProfile['basis']
  if (typeof pe.frequency === 'string') profile.frequency = pe.frequency as PaymentProfile['frequency']
  if (typeof pe.due_day === 'number') profile.dueDay = pe.due_day
  if (typeof pe.due_day_overflow === 'string') profile.dueDayOverflow = pe.due_day_overflow as PaymentProfile['dueDayOverflow']
  if (typeof pe.grace_days === 'number') profile.graceDays = pe.grace_days

  const fe = fp.effective
  if (typeof fe.deposit_months === 'number') depositMonthsInput.value = fe.deposit_months
  if (typeof fe.prepaid_rent_months === 'number') prepaidMonthsInput.value = String(fe.prepaid_rent_months)
  if (Array.isArray(fe.fee_codes)) feeCodesInput.value = (fe.fee_codes as string[]).join(', ')
}

watch(
  () => props.initial,
  (incoming) => {
    if (incoming) {
      profile.basis = (incoming.basis || 'advance') as PaymentProfile['basis']
      profile.frequency = (incoming.frequency || 'monthly') as PaymentProfile['frequency']
      profile.dueDay = incoming.dueDay ?? 1
      profile.dueDayOverflow = (incoming.dueDayOverflow || 'clamp') as PaymentProfile['dueDayOverflow']
      profile.graceDays = incoming.graceDays ?? 0
      depositMonthsInput.value = incoming.firstPayment?.depositMonths ?? 0
      prepaidMonthsInput.value = incoming.firstPayment?.prepaidRentMonths == null
        ? ''
        : String(incoming.firstPayment.prepaidRentMonths)
      feeCodesInput.value = (incoming.firstPayment?.feeCodes ?? []).join(', ')
    }
  },
  { immediate: true }
)

// Overlay the resolved effective view (incl. inherited country defaults) +
// provenance badges on top of whatever the parent passed as the raw override.
onMounted(async () => {
  try {
    const eff = await leaseDefaultsApi.getFinancialEffective()
    ppOrigins.value = eff.paymentProfile.fieldOrigins
    fpOrigins.value = eff.firstPayment.fieldOrigins
    availableFeeCodes.value = eff.feeCatalog.map(f => f.code)
    prefillFromEffective(eff.paymentProfile, eff.firstPayment)
  } catch {
    // Non-fatal: the editor still works off the raw override (props.initial);
    // we simply don't show inheritance badges when the effective read fails.
  }
})

const parsedFeeCodes = computed(() =>
  feeCodesInput.value
    .split(',')
    .map(s => s.trim())
    .filter(Boolean)
)

const gracePreview = computed(() => {
  const due = profile.dueDay
  const grace = profile.graceDays ?? 0
  if (typeof due !== 'number' || due < 1 || due > 31) return ''
  const late = Math.min(due + grace, 31)
  return t('leaseDefaults.profile.graceDays.preview', { dueDay: due, lateAfter: late })
})

async function handleSave() {
  const reason = await requestChangeReason({
    kind: 'save',
    summary: t('changeReason.summary.leaseDefaults'),
  })
  if (!reason) return
  saving.value = true
  errorMessage.value = ''
  try {
    const payload: PaymentProfile = {
      basis: profile.basis,
      frequency: profile.frequency,
      dueDay: profile.dueDay,
      dueDayOverflow: profile.dueDayOverflow,
      graceDays: profile.graceDays ?? 0,
      firstPayment: {
        depositMonths: Number(depositMonthsInput.value) || 0,
        ...(prepaidMonthsInput.value !== ''
          ? { prepaidRentMonths: Number(prepaidMonthsInput.value) }
          : {}),
        feeCodes: parsedFeeCodes.value,
      },
    }
    const updated = await leaseDefaultsApi.updatePaymentProfile(payload, reason)
    emit('saved', updated.paymentProfile ?? payload)
    // Refresh provenance so saved fields flip to the "custom" badge.
    try {
      const eff = await leaseDefaultsApi.getFinancialEffective()
      ppOrigins.value = eff.paymentProfile.fieldOrigins
      fpOrigins.value = eff.firstPayment.fieldOrigins
      availableFeeCodes.value = eff.feeCatalog.map(f => f.code)
    } catch {
      /* keep prior badges on refresh failure */
    }
  } catch (err) {
    if (err instanceof LeaseDefaultsApiError) {
      const key = `leaseDefaults.errors.${err.code}`
      const localised = t(key)
      errorMessage.value = localised === key ? err.message : localised
    } else {
      errorMessage.value = t('leaseDefaults.save.error')
    }
  } finally {
    saving.value = false
  }
}
</script>
