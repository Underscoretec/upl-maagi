<template>
  <div class="w-full bg-gray-50 border border-gray-200 rounded-md p-3 space-y-3">
    <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
      <div>
        <label class="block text-xs font-medium text-gray-700">{{ t('leaseDefaults.feeCatalog.feeForm.code') }}</label>
        <input
          v-model.trim="draft.code"
          type="text"
          :placeholder="'agency_fee'"
          data-testid="fee-form-code"
          class="mt-1 block w-full font-mono text-sm rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
        />
        <p class="mt-1 text-xs text-gray-500">{{ t('leaseDefaults.feeCatalog.feeForm.codeHelp') }}</p>
      </div>
      <div>
        <label class="block text-xs font-medium text-gray-700">{{ t('leaseDefaults.feeCatalog.feeForm.kind') }}</label>
        <select
          v-model="draft.defaultKind"
          data-testid="fee-form-kind"
          class="mt-1 block w-full text-sm rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
        >
          <option value="fixed">{{ t('leaseDefaults.feeCatalog.kind.fixed') }}</option>
          <option value="percent_of_monthly_rent">{{ t('leaseDefaults.feeCatalog.kind.percent_of_monthly_rent') }}</option>
        </select>
      </div>
    </div>

    <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
      <div>
        <label class="block text-xs font-medium text-gray-700">{{ t('leaseDefaults.feeCatalog.feeForm.labelEn') }}</label>
        <input
          v-model.trim="draft.translations.en"
          type="text"
          data-testid="fee-form-label-en"
          class="mt-1 block w-full text-sm rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
        />
      </div>
      <div>
        <label class="block text-xs font-medium text-gray-700">{{ t('leaseDefaults.feeCatalog.feeForm.labelFr') }}</label>
        <input
          v-model.trim="draft.translations.fr"
          type="text"
          data-testid="fee-form-label-fr"
          class="mt-1 block w-full text-sm rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
        />
      </div>
    </div>
    <p class="text-xs text-gray-500 -mt-1">{{ t('leaseDefaults.feeCatalog.feeForm.labelHelp') }}</p>

    <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
      <div>
        <label class="block text-xs font-medium text-gray-700">{{ t('leaseDefaults.feeCatalog.feeForm.amount') }}</label>
        <input
          v-model.trim="draft.defaultAmount"
          type="text"
          inputmode="decimal"
          data-testid="fee-form-amount"
          class="mt-1 block w-full text-sm rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
        />
      </div>
      <div>
        <label class="block text-xs font-medium text-gray-700">{{ t('leaseDefaults.feeCatalog.feeForm.currency') }}</label>
        <input
          v-model="currencyUpper"
          type="text"
          maxlength="3"
          data-testid="fee-form-currency"
          class="mt-1 block w-full text-sm uppercase rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
        />
      </div>
    </div>

    <div v-if="validationError" data-testid="fee-form-error" class="rounded-md bg-red-50 p-2 text-xs text-red-700">
      {{ validationError }}
    </div>

    <div class="flex justify-end gap-2 pt-1">
      <button
        type="button"
        data-testid="fee-form-cancel"
        class="inline-flex justify-center rounded-md border border-gray-300 bg-white px-3 py-1.5 text-xs font-medium text-gray-700 hover:bg-gray-50"
        @click="$emit('cancel')"
      >
        {{ t('leaseDefaults.feeCatalog.feeForm.cancel') }}
      </button>
      <button
        type="button"
        data-testid="fee-form-save"
        class="inline-flex justify-center rounded-md border border-transparent bg-primary-600 px-3 py-1.5 text-xs font-medium text-white hover:bg-primary-700"
        @click="onSave"
      >
        {{ t('leaseDefaults.feeCatalog.feeForm.save') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { CatalogFee } from '@/services/leaseDefaultsApi'

const props = defineProps<{
  modelValue: CatalogFee
}>()

const emit = defineEmits<{
  (e: 'save', fee: CatalogFee): void
  (e: 'cancel'): void
}>()

const { t } = useI18n()

const draft = reactive<CatalogFee>({
  code: '',
  translations: { en: '', fr: '' },
  defaultAmount: '0',
  currency: 'XOF',
  defaultKind: 'fixed',
})

const validationError = ref('')

watch(
  () => props.modelValue,
  (v) => {
    draft.code = v.code
    draft.translations = { en: '', fr: '', ...v.translations }
    draft.defaultAmount = v.defaultAmount
    draft.currency = v.currency
    draft.defaultKind = v.defaultKind
    validationError.value = ''
  },
  { immediate: true, deep: true }
)

const currencyUpper = computed({
  get: () => draft.currency,
  set: (v: string) => {
    draft.currency = (v || '').toUpperCase().slice(0, 3)
  },
})

const codeRegex = /^[a-z][a-z0-9_]{2,40}$/

function onSave() {
  validationError.value = ''
  if (!codeRegex.test(draft.code)) {
    validationError.value = t('leaseDefaults.feeCatalog.feeForm.codeHelp')
    return
  }
  const en = (draft.translations.en || '').trim()
  const fr = (draft.translations.fr || '').trim()
  if (!en && !fr) {
    validationError.value = t('leaseDefaults.feeCatalog.feeForm.labelHelp')
    return
  }
  if (!draft.defaultAmount || !/^[0-9]+(\.[0-9]+)?$/.test(draft.defaultAmount)) {
    validationError.value = t('leaseDefaults.feeCatalog.feeForm.amount')
    return
  }
  if (!draft.currency || draft.currency.length !== 3) {
    validationError.value = t('leaseDefaults.feeCatalog.feeForm.currency')
    return
  }
  emit('save', {
    code: draft.code,
    translations: { en, fr },
    defaultAmount: draft.defaultAmount,
    currency: draft.currency,
    defaultKind: draft.defaultKind,
  })
}
</script>
