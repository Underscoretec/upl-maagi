<template>
  <section class="bg-white border border-gray-200 rounded-2xl shadow-sm" data-testid="cfg-attribution-panel">
    <div class="px-5 py-4 border-b border-gray-100 flex items-center gap-3">
      <span class="w-9 h-9 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center flex-shrink-0">
        <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7"><path d="M12 3v18M5 7h14M5 7l-2 6a3 3 0 0 0 6 0L7 7M19 7l-2 6a3 3 0 0 0 6 0l-2-6" /></svg>
      </span>
      <div>
        <h3 class="text-[15px] font-semibold text-gray-900">{{ t('accountingSettings.title') }}</h3>
        <p class="text-xs text-gray-500">{{ t('accountingSettings.subtitle') }}</p>
      </div>
    </div>

    <div v-if="loading" class="py-10 text-center"><div class="animate-spin rounded-full h-7 w-7 border-b-2 border-primary-600 mx-auto"></div></div>

    <div v-else class="px-5 py-4">
      <p class="text-sm font-medium text-gray-700 mb-2.5">{{ t('accountingSettings.attributionMode.label') }}</p>
      <div class="space-y-2.5">
        <button v-for="m in (['clearance','deposit'] as const)" :key="m" type="button" :data-testid="`cfg-attribution-${m}`"
          class="w-full text-left rounded-xl border px-4 py-3 flex items-start gap-3 transition"
          :class="mode === m ? 'border-primary-500 bg-primary-50/50 ring-1 ring-primary-200' : 'border-gray-200 hover:border-gray-300'"
          @click="mode = m">
          <span class="w-4 h-4 mt-0.5 rounded-full border-2 flex items-center justify-center flex-shrink-0" :class="mode === m ? 'border-primary-600' : 'border-gray-300'">
            <span v-if="mode === m" class="w-2 h-2 rounded-full bg-primary-600"></span>
          </span>
          <span>
            <span class="block text-sm font-medium text-gray-900">{{ t(`accountingSettings.attributionMode.options.${m}`) }}</span>
            <span class="block text-xs text-gray-500 mt-0.5 leading-relaxed">{{ t(`accountingSettings.attributionMode.help.${m}`) }}</span>
          </span>
        </button>
      </div>
    </div>

    <div class="px-5 py-3 border-t border-gray-100 flex items-center justify-end gap-3">
      <span v-if="saved" class="text-sm text-green-600" data-testid="cfg-attribution-saved">{{ t('accountingSettings.saveSuccess', 'Saved') }}</span>
      <span v-if="error" class="text-sm text-red-600">{{ error }}</span>
      <button type="button" class="inline-flex items-center gap-2 rounded-lg bg-primary-600 px-4 py-2 text-sm font-medium text-white hover:bg-primary-700 disabled:opacity-50"
        :disabled="saving || loading || !isDirty" data-testid="cfg-attribution-save" @click="save">
        <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7" /></svg>
        {{ saving ? t('accountingSettings.saving', 'Saving…') : t('accountingSettings.save', 'Save changes') }}
      </button>
    </div>
  </section>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { requestChangeReason } from '@/composables/useChangeReason'
import { accountingSettingsApi, type AttributionMode } from '@/services/accountingSettingsApi'

const { t } = useI18n()
const emit = defineEmits<{ (e: 'saved'): void }>()

const mode = ref<AttributionMode>('clearance')
const loaded = ref<AttributionMode>('clearance')
const loading = ref(true)
const saving = ref(false)
const saved = ref(false)
const error = ref('')

const isDirty = computed(() => mode.value !== loaded.value)

async function load() {
  try {
    mode.value = (await accountingSettingsApi.getAccountingSettings()).attributionMode
    loaded.value = mode.value
  } catch { /* default clearance */ }
}
onMounted(async () => { await load(); loading.value = false })

async function save() {
  const reason = await requestChangeReason({
    kind: 'save',
    summary: t('changeReason.summary.accounting'),
  })
  if (!reason) return
  saving.value = true
  saved.value = false
  error.value = ''
  try {
    const updated = await accountingSettingsApi.updateAccountingSettings(mode.value, reason)
    mode.value = updated.attributionMode
    loaded.value = mode.value
    saved.value = true
    emit('saved')
    setTimeout(() => { saved.value = false }, 3000)
  } catch (e) {
    error.value = (e as Error)?.message || t('accountingSettings.saveError', 'Failed to save')
  } finally {
    saving.value = false
  }
}
</script>
