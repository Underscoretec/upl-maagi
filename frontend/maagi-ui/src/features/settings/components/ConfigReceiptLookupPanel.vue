<template>
  <section class="rounded-2xl border border-gray-200 bg-white shadow-sm" data-testid="cfg-receipt-lookup-panel">
    <div class="border-b border-gray-100 px-5 py-4">
      <h3 class="text-[15px] font-semibold text-gray-900">{{ t('tax.receipts.settings.title') }}</h3>
      <p class="text-xs text-gray-500">{{ t('tax.receipts.settings.subtitle') }}</p>
    </div>

    <div v-if="loading" class="py-8 text-center"><div class="mx-auto h-6 w-6 animate-spin rounded-full border-b-2 border-primary-600"></div></div>

    <fieldset v-else class="px-5 py-4" :disabled="!canManageSettings">
      <legend class="sr-only">{{ t('tax.receipts.settings.title') }}</legend>
      <label class="flex cursor-pointer items-start gap-3">
        <input v-model="enabled" type="checkbox" class="mt-0.5 h-4 w-4 rounded text-primary-600 focus:ring-primary-500" data-testid="cfg-receipt-lookup" />
        <span>
          <span class="block text-sm font-medium text-gray-900">{{ t('tax.receipts.settings.label') }}</span>
          <span class="block text-xs text-gray-500">{{ t('tax.receipts.settings.help') }}</span>
        </span>
      </label>
    </fieldset>

    <div class="flex items-center justify-end gap-3 border-t border-gray-100 px-5 py-3">
      <span v-if="saved" class="text-sm text-green-600" data-testid="cfg-receipt-lookup-saved">{{ t('tax.receipts.settings.saved') }}</span>
      <span v-if="error" class="text-sm text-red-600" role="alert">{{ error }}</span>
      <button
        v-if="canManageSettings"
        type="button"
        class="rounded-lg bg-primary-600 px-4 py-2 text-sm font-medium text-white hover:bg-primary-700 disabled:opacity-50"
        :disabled="saving || loading || enabled === loadedEnabled"
        data-testid="cfg-receipt-lookup-save"
        @click="save"
      >{{ saving ? t('common.saving') : t('common.save') }}</button>
    </div>
  </section>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { requestChangeReason } from '@/composables/useChangeReason'
import { configApi } from '@/services/configApi'
import { useTaxPermissions } from '@/features/property-tax/composables/useTaxPermissions'

const emit = defineEmits<{ (e: 'saved'): void }>()
const { t } = useI18n()
// The same gate as the other tax settings panel.
const { canManageTax: canManageSettings } = useTaxPermissions()

const KEY = 'tax.receipts.dgi_lookup'
const enabled = ref(true)
const loadedEnabled = ref(true)
const loading = ref(true)
const saving = ref(false)
const saved = ref(false)
const error = ref('')

async function load() {
  try {
    const eff = await configApi.getEffective()
    const v = eff.knobs.find((k) => k.key === KEY)?.value
    enabled.value = loadedEnabled.value = typeof v === 'boolean' ? v : true
  } catch {
    error.value = t('tax.receipts.settings.loadError')
  } finally {
    loading.value = false
  }
}
onMounted(load)

async function save() {
  const reason = await requestChangeReason({ kind: 'save', summary: t('tax.receipts.settings.changeSummary') })
  if (!reason) return
  saving.value = true
  saved.value = false
  error.value = ''
  try {
    await configApi.setKnobs([{ key: KEY, value: enabled.value }], reason)
    loadedEnabled.value = enabled.value
    saved.value = true
    emit('saved')
    setTimeout(() => { saved.value = false }, 3000)
  } catch {
    error.value = t('tax.receipts.settings.saveError')
  } finally {
    saving.value = false
  }
}
</script>
