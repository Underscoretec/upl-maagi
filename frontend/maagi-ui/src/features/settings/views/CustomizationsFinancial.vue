<template>
  <div class="p-6 max-w-5xl mx-auto" data-testid="customizations-financial">
    <!-- Page Header -->
    <div class="mb-6">
      <router-link
        :to="{ name: 'customizations' }"
        class="text-sm text-gray-500 hover:text-gray-700"
        data-testid="back-to-customizations"
      >
        {{ t('customizations.financial.back') }}
      </router-link>
      <div class="flex items-center gap-3 mt-2">
        <h1 class="text-2xl font-bold text-gray-900">
          {{ t('customizations.financial.title') }}
        </h1>
        <span
          class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-amber-100 text-amber-800 border border-amber-200"
        >
          {{ t('customizations.previewBadge') }}
        </span>
      </div>
      <p class="text-sm text-gray-500 mt-1 max-w-3xl">
        {{ t('customizations.financial.subtitle') }}
      </p>
      <p class="text-xs text-gray-500 mt-2">
        {{ t('customizations.financial.actionsHint') }}
      </p>
    </div>

    <!-- Loading -->
    <p
      v-if="loading"
      class="text-sm text-gray-500 italic py-6 text-center"
      data-testid="financial-loading"
    >
      {{ t('customizations.financial.loading') }}
    </p>

    <!-- Error -->
    <div
      v-else-if="error"
      class="rounded-md bg-red-50 border border-red-200 text-red-700 px-4 py-3 text-sm"
      data-testid="financial-error"
    >
      {{ t('customizations.financial.error') }}
      <span class="ml-2 text-xs text-red-500">{{ error }}</span>
    </div>

    <template v-else-if="data">
      <!-- Save error banner (last action's error, sticky until next action) -->
      <div
        v-if="actionError"
        class="rounded-md bg-red-50 border border-red-200 text-red-700 px-4 py-3 text-sm mb-4"
        data-testid="action-error"
      >
        {{ t('customizations.financial.saveError', { error: actionError }) }}
      </div>

      <!-- Fee catalog -->
      <section
        class="bg-white shadow-sm rounded-lg ring-1 ring-gray-200/60 mb-6"
        data-testid="section-fee-catalog"
      >
        <div class="px-5 py-5 sm:px-6">
          <div class="mb-4 flex items-start justify-between gap-3">
            <div>
              <h2 class="text-base font-semibold text-gray-900">
                {{ t('customizations.financial.feeCatalog.title') }}
              </h2>
              <p class="mt-1 text-sm text-gray-500 max-w-2xl">
                {{ t('customizations.financial.feeCatalog.subtitle') }}
              </p>
            </div>
            <div class="text-xs text-gray-500 shrink-0 mt-1">
              {{ t('customizations.financial.feeCatalog.totalCount', data.feeCatalog.length) }}
            </div>
          </div>

          <p
            v-if="data.feeCatalog.length === 0"
            class="text-sm text-gray-500 italic py-6 text-center"
            data-testid="fee-catalog-empty"
          >
            {{ t('customizations.financial.feeCatalog.empty') }}
          </p>

          <ul
            v-else
            class="divide-y divide-gray-100"
            data-testid="fee-catalog-list"
          >
            <li
              v-for="fee in data.feeCatalog"
              :key="fee.code"
              :data-testid="`fee-row-${fee.code}`"
              class="py-4 flex items-center justify-between gap-4 text-sm"
            >
              <div class="flex-1 min-w-0">
                <div class="text-gray-900 font-medium">
                  {{ feeLabel(fee.translations) || fee.code }}
                </div>
                <div class="mt-1 text-xs text-gray-500">
                  <span class="font-mono text-gray-700">{{ fee.defaultAmount }} {{ fee.currency }}</span>
                  <span class="mx-1.5 text-gray-300">·</span>
                  <span>{{ kindLabel(fee.defaultKind) }}</span>
                </div>
              </div>
              <div class="flex items-center gap-2 shrink-0">
                <OriginBadge :origin="fee.origin" :data-testid="`fee-origin-${fee.code}`" />
                <div class="flex items-center gap-0.5">
                  <IconButton
                    v-if="fee.origin === 'inherited'"
                    :icon="ICON_OVERRIDE"
                    :label="t('customizations.financial.actions.override')"
                    :busy="busyKey === `fee:${fee.code}`"
                    :data-testid="`fee-override-${fee.code}`"
                    @click="openOverrideInheritedFee(fee)"
                  />
                  <template v-else>
                    <IconButton
                      :icon="ICON_EDIT"
                      :label="t('customizations.financial.actions.edit')"
                      :busy="busyKey === `fee:${fee.code}`"
                      :data-testid="`fee-edit-${fee.code}`"
                      @click="openEditFee(fee)"
                    />
                    <IconButton
                      :icon="ICON_REMOVE"
                      :label="t('customizations.financial.actions.remove')"
                      variant="danger"
                      :busy="busyKey === `fee:${fee.code}`"
                      :data-testid="`fee-remove-${fee.code}`"
                      @click="askRemoveFee(fee.code)"
                    />
                  </template>
                </div>
              </div>
            </li>
          </ul>

          <div class="mt-4 pt-3 border-t border-gray-100 flex justify-end">
            <button
              type="button"
              data-testid="fee-add"
              class="inline-flex items-center gap-1.5 text-sm text-primary-600 hover:text-primary-800"
              @click="openAddFee"
            >
              <svg
                xmlns="http://www.w3.org/2000/svg"
                fill="none"
                viewBox="0 0 24 24"
                stroke-width="2"
                stroke="currentColor"
                class="w-4 h-4"
              >
                <path stroke-linecap="round" stroke-linejoin="round" d="M12 4.5v15m7.5-7.5h-15" />
              </svg>
              {{ t('customizations.financial.actions.add').replace(/^\+\s*/, '') }}
            </button>
          </div>
        </div>
      </section>

      <!-- Payment cadence -->
      <section
        class="bg-white shadow-sm rounded-lg ring-1 ring-gray-200/60 mb-6"
        data-testid="section-payment-cadence"
      >
        <div class="px-5 py-5 sm:px-6">
          <h2 class="text-base font-semibold text-gray-900">
            {{ t('customizations.financial.paymentCadence.title') }}
          </h2>
          <p class="mt-1 text-sm text-gray-500">
            {{ t('customizations.financial.paymentCadence.subtitle') }}
          </p>

          <ul class="mt-4 divide-y divide-gray-100">
            <template v-for="field in cadenceFields" :key="field.key">
              <li
                :data-testid="`cadence-row-${field.key}`"
                class="py-4 flex items-center justify-between gap-4 text-sm"
              >
                <div class="flex-1 min-w-0">
                  <div class="text-gray-900 font-medium">
                    {{ t(`customizations.financial.paymentCadence.fields.${field.key}`) }}
                  </div>
                  <div class="mt-0.5 text-xs text-gray-500" :data-testid="`cadence-value-${field.key}`">
                    {{ field.displayValue }}
                  </div>
                </div>
                <FieldAffordance
                  :origin="field.origin"
                  :busy="busyKey === `pp:${field.key}`"
                  :data-testid-prefix="`cadence-${field.key}`"
                  @override="openCadenceEditor(field.key)"
                  @reset="askResetField('pp', field.key, field.fullKey)"
                />
              </li>
              <li v-if="editor && editor.section === 'cadence' && editor.key === field.key" class="pb-4">
                <CustomizationFieldEditor
                  v-bind="cadenceEditorProps(field.key)"
                  :busy="busyKey === `pp:${field.key}`"
                  :error="actionError"
                  @save="onSaveCadenceField($event)"
                  @cancel="closeEditor"
                />
              </li>
            </template>
          </ul>
        </div>
      </section>

      <!-- First-payment composition -->
      <section
        class="bg-white shadow-sm rounded-lg ring-1 ring-gray-200/60 mb-6"
        data-testid="section-first-payment"
      >
        <div class="px-5 py-5 sm:px-6">
          <h2 class="text-base font-semibold text-gray-900">
            {{ t('customizations.financial.firstPayment.title') }}
          </h2>
          <p class="mt-1 text-sm text-gray-500">
            {{ t('customizations.financial.firstPayment.subtitle') }}
          </p>

          <ul class="mt-4 divide-y divide-gray-100">
            <template v-for="field in firstPaymentFields" :key="field.key">
              <li
                :data-testid="`first-payment-row-${field.key}`"
                class="py-4 flex items-center justify-between gap-4 text-sm"
              >
                <div class="flex-1 min-w-0">
                  <div class="text-gray-900 font-medium">
                    {{ t(`customizations.financial.firstPayment.fields.${field.key}`) }}
                  </div>
                  <div class="mt-0.5 text-xs text-gray-500" :data-testid="`first-payment-value-${field.key}`">
                    {{ field.displayValue }}
                  </div>
                  <p
                    v-if="field.key === 'prepaid_rent_months' && field.displayValue === '—'"
                    class="mt-1 text-xs text-gray-400 italic"
                  >
                    {{ t('customizations.financial.firstPayment.prepaidAutoHint') }}
                  </p>
                </div>
                <FieldAffordance
                  :origin="field.origin"
                  :busy="busyKey === `fp:${field.key}`"
                  :data-testid-prefix="`first-payment-${field.key}`"
                  @override="openFirstPaymentEditor(field.key)"
                  @reset="askResetField('fp', field.key, field.fullKey)"
                />
              </li>
              <li
                v-if="editor && editor.section === 'first_payment' && editor.key === field.key"
                class="pb-4"
              >
                <CustomizationFieldEditor
                  v-bind="firstPaymentEditorProps(field.key)"
                  :busy="busyKey === `fp:${field.key}`"
                  :error="actionError"
                  @save="onSaveFirstPaymentField($event)"
                  @cancel="closeEditor"
                />
              </li>
            </template>
          </ul>
        </div>
      </section>

      <!-- Stubs for future framework surfaces -->
      <section class="grid grid-cols-1 md:grid-cols-3 gap-4 mb-6">
        <div
          v-for="stub in stubs"
          :key="stub.id"
          :data-testid="`stub-${stub.id}`"
          class="bg-white rounded-lg ring-1 ring-dashed ring-gray-300 p-5 opacity-70"
        >
          <div class="flex items-start justify-between mb-2">
            <h3 class="text-sm font-semibold text-gray-700">{{ stub.title }}</h3>
            <span
              class="text-[10px] uppercase font-medium text-gray-400 px-1.5 py-0.5 border border-gray-300 rounded"
            >
              {{ t('customizations.financial.stubs.stubBadge') }}
            </span>
          </div>
          <p class="text-xs text-gray-500">{{ stub.body }}</p>
        </div>
      </section>
    </template>

    <!-- Fee modal — Add / Edit / Override-inherited -->
    <CustomizationFeeModal
      v-if="feeModal"
      :open="!!feeModal"
      :title="feeModal.title"
      :subtitle="feeModal.subtitle"
      :mode="feeModal.mode"
      :seed="feeModal.seed"
      :primary-locale="primaryLocale"
      :busy="busyKey === 'fee:modal'"
      :error="actionError"
      @save="onSaveFee($event)"
      @cancel="closeFeeModal"
    />

    <!-- Confirm dialog — Reset / Remove -->
    <ConfirmDialog
      v-if="confirmDialog"
      :open="!!confirmDialog"
      :title="confirmDialog.title"
      :body="confirmDialog.body"
      :action-label="confirmDialog.actionLabel"
      :variant="confirmDialog.variant"
      :busy="!!busyKey"
      @confirm="confirmDialog.onConfirm"
      @cancel="closeConfirmDialog"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { requestChangeReason } from '@/composables/useChangeReason'
import {
  customizationsApi,
  type FeeInput,
  type FinancialEffective,
  type Origin,
  type PaymentProfileFieldKey,
  type SectionEffective,
} from '@/services/customizationsApi'
import CustomizationFieldEditor from '@/features/settings/components/CustomizationFieldEditor.vue'
import CustomizationFeeModal from '@/features/settings/components/CustomizationFeeModal.vue'
import ConfirmDialog from '@/features/settings/components/ConfirmDialog.vue'

const { t, locale } = useI18n()

const data = ref<FinancialEffective | null>(null)
const loading = ref(true)
const error = ref<string | null>(null)
const actionError = ref<string | null>(null)

// Single busy key — only one action can run at a time. Format:
//   "pp:<field_key>"        — cadence override/reset
//   "fp:<field_key>"        — first-payment override/reset
//   "fee:<code>"            — per-row fee action
//   "fee:modal"             — modal save
const busyKey = ref<string | null>(null)

onMounted(() => {
  void refetch()
})

async function refetch() {
  try {
    loading.value = true
    data.value = await customizationsApi.getFinancialEffective()
    error.value = null
  } catch (e: any) {
    error.value = e?.code ?? e?.message ?? 'unknown'
  } finally {
    loading.value = false
  }
}

// ─── Locale helpers ──────────────────────────────────────────────────────────

const primaryLocale = computed(() => (locale.value === 'en' ? 'en' : 'fr'))
const secondaryLocale = computed<string | null>(() =>
  primaryLocale.value === 'en' ? 'fr' : 'en',
)

function feeLabel(translations: Record<string, string>): string {
  return (
    translations[locale.value] ||
    translations.fr ||
    translations.en ||
    Object.values(translations)[0] ||
    ''
  )
}

function kindLabel(kind: string): string {
  const key = `customizations.financial.feeCatalog.kind.${kind}`
  const translated = t(key)
  return translated === key ? kind : translated
}

// ─── Origin badge + icons ────────────────────────────────────────────────────

const ORIGIN_CLASSES: Record<Origin, string> = {
  inherited:
    'inline-flex items-center px-2 py-0.5 rounded-full text-[11px] font-medium bg-blue-50 text-blue-700 ring-1 ring-inset ring-blue-200',
  custom:
    'inline-flex items-center px-2 py-0.5 rounded-full text-[11px] font-medium bg-emerald-50 text-emerald-700 ring-1 ring-inset ring-emerald-200',
}

const OriginBadge = (props: { origin: Origin; dataTestid?: string }) => {
  return h(
    'span',
    { class: ORIGIN_CLASSES[props.origin], 'data-testid': props.dataTestid },
    t(`customizations.financial.origin.${props.origin}`),
  )
}

const ICON_EDIT =
  'M16.862 4.487l1.687-1.688a1.875 1.875 0 112.652 2.652L10.582 16.07a4.5 4.5 0 01-1.897 1.13L6 18l.8-2.685a4.5 4.5 0 011.13-1.897l8.932-8.931zm0 0L19.5 7.125M18 14v4.75A2.25 2.25 0 0115.75 21H5.25A2.25 2.25 0 013 18.75V8.25A2.25 2.25 0 015.25 6H10'

const ICON_REMOVE =
  'm14.74 9-.346 9m-4.788 0L9.26 9m9.968-3.21c.342.052.682.107 1.022.166m-1.022-.165L18.16 19.673a2.25 2.25 0 01-2.244 2.077H8.084a2.25 2.25 0 01-2.244-2.077L4.772 5.79m14.456 0a48.108 48.108 0 00-3.478-.397m-12 .562c.34-.059.68-.114 1.022-.165m0 0a48.11 48.11 0 013.478-.397m7.5 0v-.916c0-1.18-.91-2.164-2.09-2.201a51.964 51.964 0 00-3.32 0c-1.18.037-2.09 1.022-2.09 2.201v.916m7.5 0a48.667 48.667 0 00-7.5 0'

const ICON_OVERRIDE =
  'M6.429 9.75L2.25 12l4.179 2.25m0-4.5l5.571 3 5.571-3m-11.142 0L2.25 7.5 12 2.25l9.75 5.25-4.179 2.25m0 0L21.75 12l-4.179 2.25m0 0l4.179 2.25L12 21.75 2.25 16.5l4.179-2.25m11.142 0l-5.571 3-5.571-3'

const ICON_RESET = 'M9 15L3 9m0 0l6-6M3 9h12a6 6 0 010 12h-3'

const ICON_BUTTON_BASE =
  'inline-flex items-center justify-center w-8 h-8 rounded-md transition disabled:opacity-50 disabled:cursor-not-allowed'

const ICON_BUTTON_VARIANT: Record<'neutral' | 'danger', string> = {
  neutral: 'text-gray-500 hover:text-gray-700 hover:bg-gray-100',
  danger: 'text-gray-500 hover:text-red-600 hover:bg-red-50',
}

interface IconButtonProps {
  icon: string
  label: string
  dataTestid?: string
  variant?: 'neutral' | 'danger'
  busy?: boolean
  onClick?: () => void
}

const IconButton = (props: IconButtonProps) => {
  const variant = props.variant ?? 'neutral'
  return h(
    'button',
    {
      type: 'button',
      'aria-label': props.label,
      title: props.label,
      class: [ICON_BUTTON_BASE, ICON_BUTTON_VARIANT[variant]],
      'data-testid': props.dataTestid,
      disabled: !!props.busy,
      onClick: props.onClick,
    },
    h(
      'svg',
      {
        xmlns: 'http://www.w3.org/2000/svg',
        fill: 'none',
        viewBox: '0 0 24 24',
        'stroke-width': '1.75',
        stroke: 'currentColor',
        class: 'w-4 h-4',
        'aria-hidden': 'true',
      },
      h('path', {
        'stroke-linecap': 'round',
        'stroke-linejoin': 'round',
        d: props.icon,
      }),
    ),
  )
}

const FieldAffordance = (props: {
  origin: Origin
  busy?: boolean
  dataTestidPrefix: string
  onOverride?: () => void
  onReset?: () => void
}) => {
  const action =
    props.origin === 'inherited'
      ? {
          icon: ICON_OVERRIDE,
          label: t('customizations.financial.actions.override'),
          handler: props.onOverride,
        }
      : {
          icon: ICON_RESET,
          label: t('customizations.financial.actions.reset'),
          handler: props.onReset,
        }
  return h(
    'div',
    { class: 'flex items-center gap-2 shrink-0' },
    [
      h(OriginBadge, {
        origin: props.origin,
        dataTestid: `${props.dataTestidPrefix}-origin`,
      }),
      h(IconButton, {
        icon: action.icon,
        label: action.label,
        busy: props.busy,
        dataTestid: `${props.dataTestidPrefix}-action`,
        onClick: action.handler,
      }),
    ],
  )
}

// ─── Cadence + first-payment field rows ──────────────────────────────────────

interface FieldRow {
  key: string
  fullKey: PaymentProfileFieldKey
  displayValue: string
  origin: Origin
}

function pickOrigin(section: SectionEffective, key: string): Origin {
  return section.fieldOrigins[key] === 'custom' ? 'custom' : 'inherited'
}

function valueOf(section: SectionEffective, key: string): unknown {
  return section.effective[key]
}

function cadenceValueLabel(key: string, value: unknown): string {
  if (value === undefined || value === null || value === '') return '—'
  if (key === 'basis' || key === 'frequency' || key === 'due_day_overflow') {
    const slot = `customizations.financial.paymentCadence.values.${key}.${value}`
    const translated = t(slot)
    return translated === slot ? String(value) : translated
  }
  return String(value)
}

const cadenceFields = computed<FieldRow[]>(() => {
  if (!data.value) return []
  const keys: PaymentProfileFieldKey[] = [
    'basis',
    'frequency',
    'due_day',
    'due_day_overflow',
    'grace_days',
  ]
  const section = data.value.paymentProfile
  return keys.map((key) => ({
    key,
    fullKey: key,
    displayValue: cadenceValueLabel(key, valueOf(section, key)),
    origin: pickOrigin(section, key),
  }))
})

const labelByCode = computed<Record<string, string>>(() => {
  const out: Record<string, string> = {}
  for (const fee of data.value?.feeCatalog ?? []) {
    out[fee.code] = feeLabel(fee.translations) || fee.code
  }
  return out
})

function firstPaymentValueLabel(key: string, value: unknown): string {
  if (value === undefined || value === null) return '—'
  if (key === 'fee_codes' && Array.isArray(value)) {
    const codes = value as string[]
    if (codes.length === 0) return '—'
    const map = labelByCode.value
    return codes.map((c) => map[c] || c).join(', ')
  }
  return String(value)
}

const firstPaymentFields = computed<FieldRow[]>(() => {
  if (!data.value) return []
  const keys = ['deposit_months', 'prepaid_rent_months', 'fee_codes']
  const section = data.value.firstPayment
  return keys.map((key) => ({
    key,
    fullKey: `first_payment.${key}` as PaymentProfileFieldKey,
    displayValue: firstPaymentValueLabel(key, valueOf(section, key)),
    origin: pickOrigin(section, key),
  }))
})

const stubs = computed(() => [
  {
    id: 'commission',
    title: t('customizations.financial.stubs.commissionTitle'),
    body: t('customizations.financial.stubs.commissionBody'),
  },
  {
    id: 'allocation',
    title: t('customizations.financial.stubs.allocationTitle'),
    body: t('customizations.financial.stubs.allocationBody'),
  },
  {
    id: 'credit',
    title: t('customizations.financial.stubs.creditTitle'),
    body: t('customizations.financial.stubs.creditBody'),
  },
])

// ─── Inline editor state (single editor open at a time) ──────────────────────

interface EditorState {
  section: 'cadence' | 'first_payment'
  key: string
}

const editor = ref<EditorState | null>(null)

function openCadenceEditor(key: string) {
  actionError.value = null
  editor.value = { section: 'cadence', key }
}

function openFirstPaymentEditor(key: string) {
  actionError.value = null
  editor.value = { section: 'first_payment', key }
}

function closeEditor() {
  editor.value = null
}

// Map field key → editor props (control, options, initial value).
function cadenceEditorProps(key: string) {
  const section = data.value?.paymentProfile
  const initial = section ? section.effective[key] : undefined
  switch (key) {
    case 'basis':
      return {
        label: t('customizations.financial.paymentCadence.fields.basis'),
        control: 'select' as const,
        initialValue: (initial as string) ?? '',
        options: [
          { value: 'advance', label: t('customizations.financial.paymentCadence.values.basis.advance') },
          { value: 'arrears', label: t('customizations.financial.paymentCadence.values.basis.arrears') },
        ],
      }
    case 'frequency':
      return {
        label: t('customizations.financial.paymentCadence.fields.frequency'),
        control: 'select' as const,
        initialValue: (initial as string) ?? '',
        options: (
          ['monthly', 'bimonthly', 'quarterly', 'quadrimonthly', 'semi_annually', 'annually'] as const
        ).map((v) => ({
          value: v,
          label: t(`customizations.financial.paymentCadence.values.frequency.${v}`),
        })),
      }
    case 'due_day':
      return {
        label: t('customizations.financial.paymentCadence.fields.due_day'),
        control: 'number' as const,
        initialValue: (initial as number) ?? 1,
        min: 1,
        max: 31,
      }
    case 'due_day_overflow':
      return {
        label: t('customizations.financial.paymentCadence.fields.due_day_overflow'),
        control: 'select' as const,
        initialValue: (initial as string) ?? 'clamp',
        options: [
          { value: 'clamp', label: t('customizations.financial.paymentCadence.values.due_day_overflow.clamp') },
          {
            value: 'next_month',
            label: t('customizations.financial.paymentCadence.values.due_day_overflow.next_month'),
          },
        ],
      }
    case 'grace_days':
      return {
        label: t('customizations.financial.paymentCadence.fields.grace_days'),
        control: 'number' as const,
        initialValue: (initial as number) ?? 0,
        min: 0,
        max: 31,
      }
  }
  return {
    label: key,
    control: 'select' as const,
    initialValue: '',
    options: [],
  }
}

function firstPaymentEditorProps(key: string) {
  const section = data.value?.firstPayment
  const initial = section ? section.effective[key] : undefined
  switch (key) {
    case 'deposit_months':
      return {
        label: t('customizations.financial.firstPayment.fields.deposit_months'),
        control: 'number' as const,
        initialValue: (initial as number) ?? 0,
        min: 0,
        max: 12,
      }
    case 'prepaid_rent_months':
      return {
        label: t('customizations.financial.firstPayment.fields.prepaid_rent_months'),
        control: 'number' as const,
        initialValue: (initial as number) ?? 0,
        min: 0,
        max: 12,
        hint: t('customizations.financial.firstPayment.prepaidAutoHint'),
      }
    case 'fee_codes':
      return {
        label: t('customizations.financial.firstPayment.fields.fee_codes'),
        control: 'fee-codes' as const,
        initialValue: Array.isArray(initial) ? (initial as string[]) : [],
        availableFeeCodes: (data.value?.feeCatalog ?? []).map((f) => ({
          code: f.code,
          label: feeLabel(f.translations) || f.code,
        })),
      }
  }
  return {
    label: key,
    control: 'number' as const,
    initialValue: 0,
  }
}

// ─── Action handlers — Override / Reset (cadence + first-payment) ────────────

async function onSaveCadenceField(value: string | number | string[]) {
  if (!editor.value || editor.value.section !== 'cadence') return
  const key = editor.value.key as PaymentProfileFieldKey
  const reason = await requestChangeReason({
    kind: 'save',
    summary: t('changeReason.summary.fieldOverride', { field: key }),
  })
  if (!reason) return
  busyKey.value = `pp:${key}`
  actionError.value = null
  try {
    await customizationsApi.overridePaymentProfileField(key, value, reason)
    closeEditor()
    await refetch()
  } catch (e: any) {
    actionError.value = e?.message ?? e?.code ?? 'unknown'
  } finally {
    busyKey.value = null
  }
}

async function onSaveFirstPaymentField(value: string | number | string[]) {
  if (!editor.value || editor.value.section !== 'first_payment') return
  const key = editor.value.key
  const fullKey = `first_payment.${key}` as PaymentProfileFieldKey
  const reason = await requestChangeReason({
    kind: 'save',
    summary: t('changeReason.summary.fieldOverride', { field: key }),
  })
  if (!reason) return
  busyKey.value = `fp:${key}`
  actionError.value = null
  try {
    await customizationsApi.overridePaymentProfileField(fullKey, value, reason)
    closeEditor()
    await refetch()
  } catch (e: any) {
    actionError.value = e?.message ?? e?.code ?? 'unknown'
  } finally {
    busyKey.value = null
  }
}

function askResetField(section: 'pp' | 'fp', key: string, fullKey: PaymentProfileFieldKey) {
  actionError.value = null
  confirmDialog.value = {
    title: t('customizations.financial.confirmReset.title'),
    body: t('customizations.financial.confirmReset.body'),
    actionLabel: t('customizations.financial.confirmReset.action'),
    variant: 'primary',
    onConfirm: async () => {
      closeConfirmDialog()
      const reason = await requestChangeReason({
        kind: 'reset',
        summary: t('changeReason.summary.fieldReset', { field: fullKey }),
      })
      if (!reason) return
      busyKey.value = `${section}:${key}`
      try {
        await customizationsApi.resetPaymentProfileField(fullKey, reason)
        await refetch()
      } catch (e: any) {
        actionError.value = e?.message ?? e?.code ?? 'unknown'
        closeConfirmDialog()
      } finally {
        busyKey.value = null
      }
    },
  }
}

// ─── Fee modal state + handlers ──────────────────────────────────────────────

interface FeeModalState {
  mode: 'add' | 'edit' | 'override'
  title: string
  subtitle?: string
  seed: FeeInput
}

const feeModal = ref<FeeModalState | null>(null)

function openAddFee() {
  actionError.value = null
  feeModal.value = {
    mode: 'add',
    title: t('customizations.financial.feeModal.addTitle'),
    subtitle: t('customizations.financial.feeModal.addSubtitle'),
    seed: {
      // Add mode → seed with an empty label; the modal binds its Name
      // input to `label` and posts the label-only wire shape.
      label: '',
      defaultAmount: '0',
      currency: tenantCurrencyGuess(),
      defaultKind: 'fixed',
    },
  }
}

function openEditFee(fee: {
  code: string
  translations: Record<string, string>
  defaultAmount: string
  currency: string
  defaultKind: string
}) {
  actionError.value = null
  feeModal.value = {
    mode: 'edit',
    title: t('customizations.financial.feeModal.editTitle'),
    seed: {
      code: fee.code,
      translations: { ...fee.translations },
      defaultAmount: fee.defaultAmount,
      currency: fee.currency,
      defaultKind: fee.defaultKind,
    },
  }
}

function openOverrideInheritedFee(fee: {
  code: string
  translations: Record<string, string>
  defaultAmount: string
  currency: string
  defaultKind: string
}) {
  actionError.value = null
  feeModal.value = {
    mode: 'override',
    title: t('customizations.financial.feeModal.overrideTitle'),
    subtitle: t('customizations.financial.feeModal.overrideSubtitle'),
    seed: {
      code: fee.code,
      translations: { ...fee.translations },
      defaultAmount: fee.defaultAmount,
      currency: fee.currency,
      defaultKind: fee.defaultKind,
    },
  }
}

function closeFeeModal() {
  feeModal.value = null
}

async function onSaveFee(fee: FeeInput) {
  const reason = await requestChangeReason({
    kind: 'save',
    summary: t('changeReason.summary.feeUpsert', { code: fee.code || fee.label || '' }),
  })
  if (!reason) return
  busyKey.value = 'fee:modal'
  actionError.value = null
  try {
    // Existing catalog entries always round-trip in the "full" shape
    // (code + translations) — they already have a code the backend
    // assigned at creation time.
    const currentCatalog: FeeInput[] = (data.value?.feeCatalog ?? []).map((f) => ({
      code: f.code,
      translations: f.translations,
      defaultAmount: f.defaultAmount,
      currency: f.currency,
      defaultKind: f.defaultKind,
    }))
    await customizationsApi.upsertFee(currentCatalog, fee, reason)
    closeFeeModal()
    await refetch()
  } catch (e: any) {
    actionError.value = e?.message ?? e?.code ?? 'unknown'
  } finally {
    busyKey.value = null
  }
}

function askRemoveFee(code: string) {
  actionError.value = null
  confirmDialog.value = {
    title: t('customizations.financial.confirmRemoveFee.title'),
    body: t('customizations.financial.confirmRemoveFee.body'),
    actionLabel: t('customizations.financial.confirmRemoveFee.action'),
    variant: 'danger',
    onConfirm: async () => {
      closeConfirmDialog()
      const reason = await requestChangeReason({
        kind: 'delete',
        summary: t('changeReason.summary.feeRemove', { code }),
      })
      if (!reason) return
      busyKey.value = `fee:${code}`
      try {
        const currentCatalog: FeeInput[] = (data.value?.feeCatalog ?? []).map((f) => ({
          code: f.code,
          translations: f.translations,
          defaultAmount: f.defaultAmount,
          currency: f.currency,
          defaultKind: f.defaultKind,
        }))
        await customizationsApi.removeFee(currentCatalog, code, reason)
        closeConfirmDialog()
        await refetch()
      } catch (e: any) {
        actionError.value = e?.message ?? e?.code ?? 'unknown'
        closeConfirmDialog()
      } finally {
        busyKey.value = null
      }
    },
  }
}

function tenantCurrencyGuess(): string {
  const first = data.value?.feeCatalog[0]
  return first?.currency || 'XOF'
}

// ─── Confirm dialog state ────────────────────────────────────────────────────

interface ConfirmDialogState {
  title: string
  body: string
  actionLabel: string
  variant: 'danger' | 'primary'
  onConfirm: () => void
}

const confirmDialog = ref<ConfirmDialogState | null>(null)

function closeConfirmDialog() {
  confirmDialog.value = null
}
</script>
