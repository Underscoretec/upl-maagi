<template>
  <div class="bg-white shadow rounded-lg">
    <div class="px-6 py-5">
      <div class="flex items-center justify-between mb-4">
        <div class="flex items-center gap-3">
          <div class="p-2 bg-cyan-50 rounded-lg">
            <svg class="w-6 h-6 text-cyan-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 4a2 2 0 114 0v1a1 1 0 001 1h3a1 1 0 011 1v3a1 1 0 01-1 1h-1a2 2 0 100 4h1a1 1 0 011 1v3a1 1 0 01-1 1h-3a1 1 0 01-1-1v-1a2 2 0 10-4 0v1a1 1 0 01-1 1H7a1 1 0 01-1-1v-3a1 1 0 00-1-1H4a2 2 0 110-4h1a1 1 0 001-1V7a1 1 0 011-1h3a1 1 0 001-1V4z" />
            </svg>
          </div>
          <h3 class="text-lg font-semibold text-gray-900">{{ t('configuration.integrations.title') }}</h3>
        </div>
        <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-gray-100 text-gray-800">
          ℹ️ {{ t('configuration.integrations.badgeOptional') }}
        </span>
      </div>

      <div class="space-y-3">
        <div class="text-sm text-gray-600">
          <p>{{ t('configuration.integrations.apiAccess') }}</p>
          <p>{{ t('configuration.integrations.webhooks') }}</p>
          <p>{{ t('configuration.integrations.thirdPartyApps') }}</p>
        </div>
        <div class="pt-3 border-t border-gray-200">
          <p class="text-sm text-gray-500 italic">{{ t('configuration.integrations.noIntegrations') }}</p>
        </div>
      </div>

      <div class="mt-5 pt-5 border-t border-gray-200">
        <button class="w-full text-sm font-medium text-blue-600 hover:text-blue-700 flex items-center justify-center gap-1">
          {{ t('configuration.integrations.exploreIntegrations') }}
          <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
          </svg>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
</script>
