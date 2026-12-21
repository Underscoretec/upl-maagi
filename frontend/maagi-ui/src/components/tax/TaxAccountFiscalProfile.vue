<template>
  <div class="bg-gray-50 rounded-lg p-4" data-testid="tax-fiscal-profile">
    <div class="flex items-start justify-between gap-3 mb-4">
      <div>
        <h4 class="text-sm font-semibold text-gray-900">{{ t('tax.fiscal.profile.title') }}</h4>
        <p class="mt-0.5 text-xs text-gray-500">{{ t('tax.fiscal.profile.subtitle') }}</p>
      </div>
      <button
        v-if="canManageTax && !editing"
        type="button"
        class="text-sm text-primary-600 hover:text-primary-700 font-medium"
        data-testid="fiscal-edit"
        @click="startEdit"
      >
        {{ t('common.edit') }}
      </button>
    </div>

    <!-- Read view -->
    <dl v-if="!editing" class="grid grid-cols-1 sm:grid-cols-2 gap-4">
      <div>
        <dt class="text-xs font-medium text-gray-500">{{ t('tax.fiscal.profile.taxpayerType') }}</dt>
        <dd class="mt-1 text-sm text-gray-900" data-testid="fiscal-taxpayer-type">
          <template v-if="account.taxpayer_type">{{ categoryLabel(account.taxpayer_type) }}</template>
          <span v-else class="text-gray-400 italic">{{ t('tax.fiscal.profile.notSet') }}</span>
        </dd>
      </div>
      <div>
        <dt class="text-xs font-medium text-gray-500">{{ t('tax.fiscal.profile.taxRegime') }}</dt>
        <dd class="mt-1 text-sm text-gray-900">
          <template v-if="account.tax_regime">{{ account.tax_regime }}</template>
          <span v-else class="text-gray-400 italic">{{ t('tax.fiscal.profile.notSet') }}</span>
        </dd>
      </div>
      <div v-if="showSubcategory">
        <dt class="text-xs font-medium text-gray-500">{{ t('tax.fiscal.profile.subcategory') }}</dt>
        <dd class="mt-1 text-sm text-gray-900" data-testid="fiscal-sector">
          <template v-if="account.taxpayer_subcategory">{{ subcategoryLabel(account.taxpayer_type, account.taxpayer_subcategory) }}</template>
          <span v-else class="text-gray-400 italic">{{ t('tax.fiscal.profile.notSet') }}</span>
        </dd>
      </div>
      <div>
        <dt class="text-xs font-medium text-gray-500">{{ t('tax.fiscal.profile.feePolicy') }}</dt>
        <dd class="mt-1 text-sm text-gray-900" data-testid="fiscal-fee-policy">
          {{ feePolicyLabel }}
        </dd>
      </div>
    </dl>
    <p v-if="!editing && account.origin" class="mt-3 text-xs text-gray-400" data-testid="fiscal-origin">
      {{ t(`tax.fiscal.origin.${account.origin}`) }}
    </p>

    <!-- Edit form -->
    <form v-else-if="editing" class="space-y-4" @submit.prevent="save">
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <div>
          <label for="fiscal-type" class="block text-xs font-medium text-gray-500">{{ t('tax.fiscal.profile.taxpayerType') }}</label>
          <select
            id="fiscal-type"
            v-model="form.taxpayer_type"
            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            data-testid="fiscal-type-select"
          >
            <option value="" disabled>{{ t('tax.fiscal.profile.choose') }}</option>
            <option v-for="c in categories" :key="c.code" :value="c.code" :data-testid="`fiscal-type-option-${c.code}`">{{ categoryLabel(c.code) }}</option>
          </select>
        </div>
        <div>
          <label for="fiscal-regime" class="block text-xs font-medium text-gray-500">{{ t('tax.fiscal.profile.taxRegime') }}</label>
          <input
            id="fiscal-regime"
            v-model="form.tax_regime"
            type="text"
            maxlength="100"
            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
          />
        </div>
        <div v-if="formSubcategories.length > 0">
          <label for="fiscal-sector" class="block text-xs font-medium text-gray-500">{{ t('tax.fiscal.profile.subcategory') }}</label>
          <select
            id="fiscal-sector"
            v-model="form.taxpayer_subcategory"
            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            data-testid="fiscal-sector-select"
          >
            <option value="">{{ t('tax.fiscal.profile.subcategoryNone') }}</option>
            <option v-for="s in formSubcategories" :key="s.code" :value="s.code">{{ packLabel(s.labels, locale, s.code) }}</option>
          </select>
          <p class="mt-1 text-xs text-gray-500">{{ t('tax.fiscal.profile.subcategoryHelp') }}</p>
        </div>
        <div>
          <label for="fiscal-policy" class="block text-xs font-medium text-gray-500">{{ t('tax.fiscal.profile.feePolicy') }}</label>
          <select
            id="fiscal-policy"
            v-model="form.declaration_fee_policy"
            class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            data-testid="fiscal-policy-select"
          >
            <option v-for="p in FEE_POLICY_CHOICES" :key="p" :value="p">{{ t(`tax.fiscal.feePolicy.${p}`) }}</option>
          </select>
        </div>
        <div v-if="form.declaration_fee_policy === 'discount'">
          <label for="fiscal-discount" class="block text-xs font-medium text-gray-500">{{ t('tax.fiscal.profile.discountPercent') }}</label>
          <div class="mt-1 flex items-center gap-2">
            <input
              id="fiscal-discount"
              v-model.number="form.declaration_fee_discount_percent"
              type="number"
              min="0"
              max="100"
              step="1"
              class="block w-24 rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
              data-testid="fiscal-discount-input"
            />
            <span class="text-sm text-gray-500">%</span>
          </div>
        </div>
      </div>

      <p v-if="errorMessage" class="text-sm text-red-600" role="alert" data-testid="fiscal-error">{{ errorMessage }}</p>

      <div class="flex justify-end gap-2">
        <button
          type="button"
          class="px-3 py-1.5 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50"
          :disabled="saving"
          @click="cancel"
        >
          {{ t('common.cancel') }}
        </button>
        <button
          type="submit"
          class="px-3 py-1.5 text-sm font-medium text-white bg-primary-600 rounded-md hover:bg-primary-700 disabled:opacity-50"
          :disabled="saving || !canSave"
          data-testid="fiscal-save"
        >
          {{ saving ? t('common.saving') : t('common.save') }}
        </button>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { apiClient, handleApiResponse } from '@/services/apiClient'
import propertyTaxApi from '@/services/propertyTaxApi'
import { useToast } from '@/composables/useToast'
import { useTaxPermissions } from '@/features/property-tax/composables/useTaxPermissions'
import {
  FEE_POLICY_CHOICES,
  categoriesInForce,
  fiscalErrorKey,
  packLabel,
  subcategoriesOf,
  type FeePolicyChoice,
  type TaxpayerCategory
} from '@/features/property-tax/utils/fiscal'
import type { PropertyTaxAccountResponse, UpdatePropertyTaxAccountRequest } from '@/types/propertyTaxAccount'

const props = defineProps<{ account: PropertyTaxAccountResponse }>()
const emit = defineEmits<{ (e: 'updated', account: PropertyTaxAccountResponse): void }>()

const { t, locale } = useI18n()
const toast = useToast()
const { canManageTax } = useTaxPermissions()

const editing = ref(false)
const saving = ref(false)
const errorMessage = ref('')

const form = reactive({
  taxpayer_type: '' as string,
  tax_regime: '',
  taxpayer_subcategory: '' as string,
  declaration_fee_policy: 'inherit' as FeePolicyChoice,
  declaration_fee_discount_percent: 0
})

// The country's taxpayer categories, from this year's rule set (country pack).
const categories = ref<TaxpayerCategory[]>([])

onMounted(async () => {
  try {
    categories.value = categoriesInForce(await propertyTaxApi.listTaxRuleSets(), new Date().getFullYear())
  } catch {
    categories.value = []
  }
})

function categoryLabel(code: string): string {
  const c = categories.value.find((x) => x.code === code)
  return c ? packLabel(c.labels, locale.value, code) : code
}

function subcategoryLabel(category: string | null | undefined, code: string): string {
  const s = subcategoriesOf(categories.value, category).find((x) => x.code === code)
  return s ? packLabel(s.labels, locale.value, code) : code
}

const showSubcategory = computed(
  () => !!props.account.taxpayer_subcategory || subcategoriesOf(categories.value, props.account.taxpayer_type).length > 0
)
const formSubcategories = computed(() => subcategoriesOf(categories.value, form.taxpayer_type))

const feePolicyLabel = computed(() => {
  const kind = props.account.declaration_fee_policy
  if (!kind) return t('tax.fiscal.feePolicy.inherit')
  if (kind === 'discount') {
    return t('tax.fiscal.feePolicy.discountWithPercent', { percent: props.account.declaration_fee_discount_percent ?? 0 })
  }
  return t(`tax.fiscal.feePolicy.${kind}`)
})

const canSave = computed(() => {
  if (!form.taxpayer_type) return false
  const pct = Number(form.declaration_fee_discount_percent)
  if (form.declaration_fee_policy === 'discount' && !(Number.isInteger(pct) && pct >= 0 && pct <= 100)) return false
  return true
})

function startEdit() {
  const a = props.account
  form.taxpayer_type = a.taxpayer_type ?? ''
  form.tax_regime = a.tax_regime ?? ''
  form.taxpayer_subcategory = a.taxpayer_subcategory ?? ''
  form.declaration_fee_policy = a.declaration_fee_policy ?? 'inherit'
  form.declaration_fee_discount_percent = a.declaration_fee_discount_percent ?? 0
  errorMessage.value = ''
  editing.value = true
}

function cancel() {
  editing.value = false
  errorMessage.value = ''
}

function buildPayload(): UpdatePropertyTaxAccountRequest {
  const payload: UpdatePropertyTaxAccountRequest = {
    taxpayer_type: form.taxpayer_type as UpdatePropertyTaxAccountRequest['taxpayer_type'],
    declaration_fee_policy: form.declaration_fee_policy
  }
  if (form.tax_regime.trim()) payload.tax_regime = form.tax_regime.trim()
  // A subcategory only belongs to a category that has it; otherwise it is cleared.
  const keepSub = formSubcategories.value.some((s) => s.code === form.taxpayer_subcategory)
  payload.taxpayer_subcategory = keepSub ? form.taxpayer_subcategory : ''
  if (form.declaration_fee_policy === 'discount') {
    payload.declaration_fee_discount_percent = Number(form.declaration_fee_discount_percent)
  }
  return payload
}

async function save() {
  if (!canSave.value) return
  saving.value = true
  errorMessage.value = ''
  try {
    const response = await apiClient.patch(`/tax/accounts/${props.account.id}`, buildPayload())
    const updated = handleApiResponse<PropertyTaxAccountResponse>(response)
    editing.value = false
    toast.success(t('tax.fiscal.profile.saved'))
    emit('updated', updated)
  } catch (err) {
    // Never show a code or a backend message: a translated sentence only.
    errorMessage.value = t(fiscalErrorKey(err))
  } finally {
    saving.value = false
  }
}
</script>
