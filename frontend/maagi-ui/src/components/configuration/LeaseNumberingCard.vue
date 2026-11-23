<template>
  <div class="bg-white shadow rounded-lg">
    <div class="px-6 py-5">
      <div class="flex items-center justify-between mb-4">
        <div class="flex items-center gap-3">
          <div class="p-2 bg-primary-50 rounded-lg">
            <svg class="w-6 h-6 text-primary-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M7 20l4-16m2 16l4-16M6 9h14M4 15h14" />
            </svg>
          </div>
          <h3 class="text-lg font-semibold text-gray-900">{{ t('leaseNumbering.title') }}</h3>
        </div>
        <span
          v-if="activeScheme"
          class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
          :class="activeScheme.confirmed ? 'bg-green-100 text-green-800' : 'bg-amber-100 text-amber-800'"
        >
          {{ activeScheme.confirmed ? t('leaseNumbering.card.confirmed') : t('leaseNumbering.card.notConfirmed') }}
        </span>
      </div>

      <div class="space-y-3">
        <div class="flex justify-between items-center">
          <span class="text-sm text-gray-600">{{ t('leaseNumbering.templateBuilder.template') }}</span>
          <code class="text-sm font-mono text-gray-900 bg-gray-50 px-2 py-0.5 rounded">
            {{ activeScheme?.template || 'LSE-{YYYY}{MM}{DD}-{RAND}' }}
          </code>
        </div>
        <div v-if="activeScheme?.samples?.length" class="flex justify-between items-center">
          <span class="text-sm text-gray-600">{{ t('leaseNumbering.preview.title') }}</span>
          <span class="text-sm font-medium text-gray-900">{{ activeScheme.samples[0] }}</span>
        </div>
        <div class="flex justify-between items-center">
          <span class="text-sm text-gray-600">{{ t('leaseNumbering.templateBuilder.seqResetMode') }}</span>
          <span class="text-sm font-medium text-gray-900">
            {{ activeScheme ? t(`leaseNumbering.templateBuilder.resetModes.${activeScheme.seq_reset_mode}`) : t('leaseNumbering.templateBuilder.resetModes.yearly') }}
          </span>
        </div>
        <div class="pt-3 border-t border-gray-200">
          <p class="text-xs text-gray-500">{{ t('leaseNumbering.card.description') }}</p>
        </div>
      </div>

      <div class="mt-5 pt-5 border-t border-gray-200">
        <button
          class="w-full text-sm font-medium text-primary-600 hover:text-primary-700 flex items-center justify-center gap-1"
          @click="navigateToSettings"
        >
          {{ t('leaseNumbering.card.configure') }}
          <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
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
import { leaseNumberingApi } from '@/services/leaseNumberingApi'

const { t } = useI18n()
const router = useRouter()

const activeScheme = ref<any>(null)

onMounted(async () => {
  try {
    activeScheme.value = await leaseNumberingApi.getActiveScheme()
  } catch {
    // Fallback — card still renders with defaults
  }
})

function navigateToSettings() {
  router.push({ name: 'settings-lease-numbering' })
}
</script>
