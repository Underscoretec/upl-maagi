<template>
  <div class="bg-white shadow rounded-lg">
    <div class="px-6 py-5">
      <div class="flex items-center gap-3 mb-4">
        <div class="p-2 bg-primary-50 rounded-lg">
          <svg class="w-6 h-6 text-primary-600" fill="none" viewBox="0 0 24 24" stroke="currentColor" aria-hidden="true">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 7h6m0 10v-3m-3 3h.01M9 17h.01M9 11h.01M12 11h.01M15 11h.01M4 19h16a1 1 0 001-1V6a1 1 0 00-1-1H4a1 1 0 00-1 1v12a1 1 0 001 1z" />
          </svg>
        </div>
        <h3 class="text-lg font-semibold text-gray-900">{{ t('accountingSettings.title') }}</h3>
      </div>

      <div class="space-y-3">
        <div class="flex justify-between items-center">
          <span class="text-sm text-gray-600">{{ t('accountingSettings.attributionMode.label') }}</span>
          <span class="text-sm font-medium text-gray-900">
            {{ currentMode ? t(`accountingSettings.attributionMode.options.${currentMode}`) : '—' }}
          </span>
        </div>
        <div class="pt-3 border-t border-gray-200">
          <p class="text-xs text-gray-500">{{ t('accountingSettings.card.description') }}</p>
        </div>
      </div>

      <div class="mt-5 pt-5 border-t border-gray-200">
        <button
          type="button"
          class="w-full text-sm font-medium text-primary-600 hover:text-primary-700 flex items-center justify-center gap-1"
          @click="navigateToSettings"
        >
          {{ t('accountingSettings.card.configure') }}
          <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" aria-hidden="true">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
          </svg>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { accountingSettingsApi } from '@/services/accountingSettingsApi'
import type { AttributionMode } from '@/services/accountingSettingsApi'

const { t } = useI18n()
const router = useRouter()

const currentMode = ref<AttributionMode | null>(null)

onMounted(async () => {
  try {
    const settings = await accountingSettingsApi.getAccountingSettings()
    currentMode.value = settings.attributionMode
  } catch {
    // Card still renders with a dash for the mode value
  }
})

function navigateToSettings() {
  router.push({ name: 'settings-accounting' })
}
</script>
