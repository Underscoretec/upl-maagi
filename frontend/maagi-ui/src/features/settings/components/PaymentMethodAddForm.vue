<template>
  <div class="w-full bg-gray-50 border border-gray-200 rounded-md p-3 space-y-3">
    <p class="text-xs font-medium text-gray-700">{{ t('paymentMethodCatalog.addForm.title') }}</p>

    <div>
      <label class="block text-xs font-medium text-gray-700">{{ t('paymentMethodCatalog.addForm.code') }}</label>
      <input
        v-model.trim="draft.code"
        type="text"
        data-testid="pmc-add-code"
        class="mt-1 block w-full font-mono text-sm rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
      />
      <p class="mt-1 text-xs text-gray-500">{{ t('paymentMethodCatalog.addForm.codeHelp') }}</p>
    </div>

    <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
      <div>
        <label class="block text-xs font-medium text-gray-700">{{ t('paymentMethodCatalog.addForm.labelEn') }}</label>
        <input
          v-model.trim="draft.label_en"
          type="text"
          data-testid="pmc-add-label-en"
          class="mt-1 block w-full text-sm rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
        />
      </div>
      <div>
        <label class="block text-xs font-medium text-gray-700">{{ t('paymentMethodCatalog.addForm.labelFr') }}</label>
        <input
          v-model.trim="draft.label_fr"
          type="text"
          data-testid="pmc-add-label-fr"
          class="mt-1 block w-full text-sm rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
        />
      </div>
    </div>
    <p class="text-xs text-gray-500 -mt-1">{{ t('paymentMethodCatalog.addForm.labelHelp') }}</p>

    <div v-if="validationError" data-testid="pmc-add-error" class="rounded-md bg-red-50 p-2 text-xs text-red-700">
      {{ validationError }}
    </div>

    <div class="flex justify-end gap-2 pt-1">
      <button
        type="button"
        data-testid="pmc-add-cancel"
        class="inline-flex justify-center rounded-md border border-gray-300 bg-white px-3 py-1.5 text-xs font-medium text-gray-700 hover:bg-gray-50"
        @click="$emit('cancel')"
      >
        {{ t('paymentMethodCatalog.addForm.cancel') }}
      </button>
      <button
        type="button"
        data-testid="pmc-add-save"
        class="inline-flex justify-center rounded-md border border-transparent bg-primary-600 px-3 py-1.5 text-xs font-medium text-white hover:bg-primary-700"
        @click="onSave"
      >
        {{ t('paymentMethodCatalog.addForm.save') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'

export interface NewPaymentMethodDraft {
  code: string
  label_en: string
  label_fr: string
}

const props = defineProps<{
  /** Codes already in use — the new code must not collide with any of these. */
  existingCodes: string[]
}>()

const emit = defineEmits<{
  (e: 'save', draft: NewPaymentMethodDraft): void
  (e: 'cancel'): void
}>()

const { t } = useI18n()

const draft = reactive<NewPaymentMethodDraft>({ code: '', label_en: '', label_fr: '' })
const validationError = ref('')

function onSave() {
  validationError.value = ''
  const code = draft.code.trim()
  if (!code) {
    validationError.value = t('paymentMethodCatalog.addForm.codeRequired')
    return
  }
  if (props.existingCodes.includes(code)) {
    validationError.value = t('paymentMethodCatalog.addForm.codeDuplicate')
    return
  }
  const label_en = draft.label_en.trim()
  const label_fr = draft.label_fr.trim()
  if (!label_en && !label_fr) {
    validationError.value = t('paymentMethodCatalog.addForm.labelHelp')
    return
  }
  emit('save', { code, label_en, label_fr })
}
</script>
