<template>
  <div data-testid="lease-payment-terms-card" class="bg-white shadow rounded-lg">
    <div class="px-4 py-5 sm:p-6">
      <div class="flex items-start justify-between gap-3 mb-4">
        <div>
          <h3 class="text-lg font-medium text-gray-900">{{ t('leasePaymentTerms.title') }}</h3>
          <p class="mt-1 text-sm text-gray-500 max-w-2xl">{{ t('leasePaymentTerms.subtitle') }}</p>
        </div>
        <button
          v-if="!editing"
          type="button"
          data-testid="lpt-edit-button"
          class="inline-flex items-center px-3 py-1.5 border border-gray-300 text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50"
          @click="startEdit"
        >
          {{ t('leasePaymentTerms.edit') }}
        </button>
      </div>

      <div v-if="loading" class="py-6 text-center text-gray-400">…</div>

      <!-- Read mode. Fields shown here are the NEW cadence knobs that don't
           appear on the Information tab. Payment frequency, due day, and
           security deposit (in money) are shown on the Information tab — we
           don't restate them here to avoid duplication. -->
      <dl v-else-if="!editing" class="grid grid-cols-1 sm:grid-cols-2 gap-x-6 gap-y-3 text-sm">
        <Row :label="t('leasePaymentTerms.fields.basis')"
             :value="t(`leasePaymentTerms.basis.${effective.basis || 'advance'}`)"
             :is-default="isInherited('basis')" />
        <Row :label="t('leasePaymentTerms.fields.overflow')"
             :value="t(`leasePaymentTerms.overflow.${effective.dueDayOverflow || 'clamp'}`)"
             :is-default="isInherited('dueDayOverflow')" />
        <Row :label="t('leasePaymentTerms.fields.graceDays')"
             :value="gracePreview"
             :is-default="isInherited('graceDays')"
             class="sm:col-span-2" />
        <Row :label="t('leasePaymentTerms.fields.prepaidMonths')"
             :value="prepaidDisplay"
             :is-default="isInherited('prepaidRentMonths')"
             class="sm:col-span-2" />
      </dl>

      <!-- Edit mode (sparse override) -->
      <form v-else class="space-y-4 text-sm" @submit.prevent="handleSave">
        <p class="text-xs text-gray-500">{{ t('leasePaymentTerms.editHelp') }}</p>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <SelectField :label="t('leasePaymentTerms.fields.basis')"
                       :placeholder="placeholderFor('basis')"
                       v-model="form.basis">
            <option value="">{{ t('leasePaymentTerms.useDefault') }}</option>
            <option value="advance">{{ t('leasePaymentTerms.basis.advance') }}</option>
            <option value="arrears">{{ t('leasePaymentTerms.basis.arrears') }}</option>
          </SelectField>

          <SelectField :label="t('leasePaymentTerms.fields.overflow')"
                       :placeholder="placeholderFor('overflow')"
                       v-model="form.dueDayOverflow">
            <option value="">{{ t('leasePaymentTerms.useDefault') }}</option>
            <option value="clamp">{{ t('leasePaymentTerms.overflow.clamp') }}</option>
            <option value="next_month">{{ t('leasePaymentTerms.overflow.next_month') }}</option>
          </SelectField>

          <NumberField :label="t('leasePaymentTerms.fields.graceDays')"
                       :placeholder="placeholderFor('graceDays')"
                       :min="0" :max="31"
                       v-model="form.graceDays" />

          <NumberField :label="t('leasePaymentTerms.fields.prepaidMonths')"
                       :placeholder="placeholderFor('prepaidMonths')"
                       :min="0" :max="12"
                       v-model="form.prepaidMonths"
                       class="sm:col-span-2" />
        </div>

        <div v-if="errorMessage" data-testid="lpt-error" class="rounded-md bg-red-50 p-3 text-xs text-red-700">
          {{ errorMessage }}
        </div>

        <div class="flex justify-end gap-2">
          <button
            type="button"
            data-testid="lpt-cancel"
            class="inline-flex items-center px-3 py-1.5 border border-gray-300 text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50"
            @click="editing = false"
          >
            {{ t('leasePaymentTerms.cancel') }}
          </button>
          <button
            type="submit"
            :disabled="saving"
            data-testid="lpt-save"
            class="inline-flex items-center px-3 py-1.5 border border-transparent text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 disabled:opacity-50"
          >
            {{ saving ? t('leasePaymentTerms.saving') : t('leasePaymentTerms.save') }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  leaseDefaultsApi,
  LeaseDefaultsApiError,
  type PaymentProfile,
  type PaymentFrequency,
  type LeaseDefaults,
} from '@/services/leaseDefaultsApi'
import Row from './LeasePaymentTermsRow.vue'
import SelectField from './LeasePaymentTermsSelectField.vue'
import NumberField from './LeasePaymentTermsNumberField.vue'

const props = defineProps<{
  leaseId: string
  /** Per-lease override from lease.Settings (already loaded by the parent view). */
  leaseOverride?: PaymentProfile | null
}>()

const emit = defineEmits<{
  (e: 'updated', profile: PaymentProfile): void
}>()

const { t } = useI18n()

const frequencies: PaymentFrequency[] = ['monthly', 'bimonthly', 'quarterly', 'quadrimonthly', 'semi_annually', 'annually']

const tenantDefaults = ref<LeaseDefaults>({ paymentProfile: undefined, feeCatalog: [] })
const loading = ref(true)
const editing = ref(false)
const saving = ref(false)
const errorMessage = ref('')

// Form holds the sparse override (empty = inherit).
const form = reactive({
  basis: '' as PaymentProfile['basis'] | '',
  frequency: '' as PaymentProfile['frequency'] | '',
  dueDay: null as number | null,
  dueDayOverflow: '' as PaymentProfile['dueDayOverflow'] | '',
  graceDays: null as number | null,
  depositMonths: null as number | null,
  prepaidMonths: null as number | null,
  feeCodes: '',
})

// Platform defaults baked in for the inherited-display fallback. Mirror of
// rentalDomain.DefaultPaymentProfile().
const platformDefault: PaymentProfile = {
  basis: 'advance',
  frequency: 'monthly',
  dueDay: 1,
  dueDayOverflow: 'clamp',
  graceDays: 0,
  firstPayment: { depositMonths: 2, prepaidRentMonths: null, feeCodes: [] },
}

// Effective = merged platform → tenant → lease.
const effective = computed<PaymentProfile>(() => {
  const t1 = tenantDefaults.value.paymentProfile ?? {}
  const l = props.leaseOverride ?? {}
  const ftPlatform = platformDefault.firstPayment!
  const ftTenant = t1.firstPayment ?? {}
  const ftLease = l.firstPayment ?? {}
  return {
    basis: pickProfile('basis', l, t1, platformDefault) as PaymentProfile['basis'],
    frequency: pickProfile('frequency', l, t1, platformDefault) as PaymentProfile['frequency'],
    dueDay: pickProfile('dueDay', l, t1, platformDefault) as number,
    dueDayOverflow: pickProfile('dueDayOverflow', l, t1, platformDefault) as PaymentProfile['dueDayOverflow'],
    graceDays: pickProfile('graceDays', l, t1, platformDefault) as number,
    firstPayment: {
      depositMonths: (ftLease.depositMonths ?? ftTenant.depositMonths ?? ftPlatform.depositMonths) as number,
      prepaidRentMonths: ftLease.prepaidRentMonths ?? ftTenant.prepaidRentMonths ?? ftPlatform.prepaidRentMonths ?? null,
      feeCodes: (ftLease.feeCodes && ftLease.feeCodes.length > 0)
        ? ftLease.feeCodes
        : (ftTenant.feeCodes && ftTenant.feeCodes.length > 0)
          ? ftTenant.feeCodes
          : ftPlatform.feeCodes ?? [],
    },
  }
})

function pickProfile<K extends 'basis' | 'frequency' | 'dueDay' | 'dueDayOverflow' | 'graceDays'>(
  key: K,
  lease: Partial<PaymentProfile>,
  tenant: Partial<PaymentProfile>,
  platform: PaymentProfile,
): PaymentProfile[K] {
  if (lease[key] != null && lease[key] !== '') return lease[key] as PaymentProfile[K]
  if (tenant[key] != null && tenant[key] !== '') return tenant[key] as PaymentProfile[K]
  return platform[key] as PaymentProfile[K]
}

function isInherited(field: 'basis' | 'frequency' | 'dueDay' | 'dueDayOverflow' | 'graceDays' | 'depositMonths' | 'prepaidRentMonths' | 'feeCodes'): boolean {
  const l = props.leaseOverride
  if (!l) return true
  switch (field) {
    case 'basis': return !l.basis
    case 'frequency': return !l.frequency
    case 'dueDay': return l.dueDay == null
    case 'dueDayOverflow': return !l.dueDayOverflow
    case 'graceDays': return l.graceDays == null
    case 'depositMonths': return l.firstPayment?.depositMonths == null
    case 'prepaidRentMonths': return l.firstPayment?.prepaidRentMonths == null
    case 'feeCodes': return !l.firstPayment?.feeCodes || l.firstPayment.feeCodes.length === 0
  }
}

const prepaidDisplay = computed(() => {
  const v = effective.value.firstPayment?.prepaidRentMonths
  return v == null ? t('leasePaymentTerms.prepaidAuto') : String(v)
})

const gracePreview = computed(() => {
  const due = effective.value.dueDay ?? 1
  const grace = effective.value.graceDays ?? 0
  const late = Math.min(due + grace, 31)
  return t('leasePaymentTerms.gracePreview', { graceDays: grace, dueDay: due, lateAfter: late })
})

function placeholderFor(field: string): string {
  // Show the inherited default's value as the placeholder so operators
  // can see what they're falling back to before they override.
  const e = effective.value
  switch (field) {
    case 'basis': return t(`leasePaymentTerms.basis.${e.basis || 'advance'}`)
    case 'frequency': return t(`leasePaymentTerms.frequency.${e.frequency || 'monthly'}`)
    case 'dueDay': return String(e.dueDay ?? 1)
    case 'overflow': return t(`leasePaymentTerms.overflow.${e.dueDayOverflow || 'clamp'}`)
    case 'graceDays': return String(e.graceDays ?? 0)
    case 'depositMonths': return String(e.firstPayment?.depositMonths ?? 0)
    case 'prepaidMonths': return prepaidDisplay.value
    case 'feeCodes': return (e.firstPayment?.feeCodes ?? []).join(', ') || ''
  }
  return ''
}

async function load() {
  loading.value = true
  try {
    tenantDefaults.value = await leaseDefaultsApi.get()
  } catch {
    tenantDefaults.value = { paymentProfile: undefined, feeCatalog: [] }
  } finally {
    loading.value = false
  }
}

function startEdit() {
  const l = props.leaseOverride ?? {}
  form.basis = (l.basis ?? '') as PaymentProfile['basis'] | ''
  form.frequency = (l.frequency ?? '') as PaymentProfile['frequency'] | ''
  form.dueDay = l.dueDay ?? null
  form.dueDayOverflow = (l.dueDayOverflow ?? '') as PaymentProfile['dueDayOverflow'] | ''
  form.graceDays = l.graceDays ?? null
  form.depositMonths = l.firstPayment?.depositMonths ?? null
  form.prepaidMonths = l.firstPayment?.prepaidRentMonths ?? null
  form.feeCodes = (l.firstPayment?.feeCodes ?? []).join(', ')
  errorMessage.value = ''
  editing.value = true
}

async function handleSave() {
  saving.value = true
  errorMessage.value = ''
  try {
    const payload: PaymentProfile = {}
    if (form.basis) payload.basis = form.basis
    if (form.frequency) payload.frequency = form.frequency
    if (form.dueDay != null) payload.dueDay = form.dueDay
    if (form.dueDayOverflow) payload.dueDayOverflow = form.dueDayOverflow
    if (form.graceDays != null) payload.graceDays = form.graceDays

    const fp: PaymentProfile['firstPayment'] = {}
    if (form.depositMonths != null) fp.depositMonths = form.depositMonths
    if (form.prepaidMonths != null) fp.prepaidRentMonths = form.prepaidMonths
    const codes = form.feeCodes.split(',').map(s => s.trim()).filter(Boolean)
    if (codes.length > 0) fp.feeCodes = codes
    if (Object.keys(fp).length > 0) payload.firstPayment = fp

    await leaseDefaultsApi.updateLeasePaymentProfile(props.leaseId, payload)
    editing.value = false
    emit('updated', payload)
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

onMounted(load)
</script>
