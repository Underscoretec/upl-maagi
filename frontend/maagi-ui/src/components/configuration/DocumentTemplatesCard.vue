<template>
  <div class="bg-white shadow rounded-lg">
    <div class="px-6 py-5">
      <div class="flex items-center justify-between mb-4">
        <div class="flex items-center gap-3">
          <div class="p-2 bg-orange-50 rounded-lg">
            <svg class="w-6 h-6 text-orange-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
            </svg>
          </div>
          <h3 class="text-lg font-semibold text-gray-900">{{ t('configuration.documents.title') }}</h3>
        </div>
        <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-green-100 text-green-800">
          ✅ {{ t('configuration.documents.badgeTemplates', totalTemplates) }}
        </span>
      </div>

      <div class="space-y-3">
        <div v-if="isLoading" class="text-sm text-gray-600">{{ t('configuration.documents.loading') }}</div>
        <template v-else>
          <div class="flex items-center justify-between">
            <span class="text-sm text-gray-600">{{ t('configuration.documents.systemTemplates', systemTemplatesCount) }}</span>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-sm text-gray-600">{{ t('configuration.documents.customTemplates', customTemplatesCount) }}</span>
          </div>
          <div class="pt-3 border-t border-gray-200">
            <p class="text-sm text-gray-600">{{ t('configuration.documents.activeInactive', { active: activeTemplatesCount, inactive: inactiveTemplatesCount }) }}</p>
          </div>
        </template>
      </div>

      <div class="mt-5 pt-5 border-t border-gray-200 space-y-2">
        <button
          @click="createTemplate"
          class="w-full inline-flex justify-center items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700">
          {{ t('configuration.documents.createTemplate') }}
        </button>
        <button
          @click="manageTemplates"
          class="w-full text-sm font-medium text-blue-600 hover:text-blue-700 flex items-center justify-center gap-1">
          {{ t('configuration.documents.manageTemplates') }}
          <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
          </svg>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { documentTemplatesApi } from '@/services/documentTemplatesApi'

const { t } = useI18n()

const router = useRouter()

// State
const isLoading = ref(true)
const templates = ref<any[]>([])

// Computed
const systemTemplatesCount = computed(() => templates.value.filter(t => t.is_system_template).length)
const customTemplatesCount = computed(() => templates.value.filter(t => !t.is_system_template).length)
const activeTemplatesCount = computed(() => templates.value.filter(t => t.is_active).length)
const inactiveTemplatesCount = computed(() => templates.value.filter(t => !t.is_active).length)
const totalTemplates = computed(() => templates.value.length)

// Fetch templates on mount
onMounted(async () => {
  try {
    const response = await documentTemplatesApi.listTemplates({ limit: 100 })
    templates.value = response.templates || []
  } catch (error) {
    console.error('Failed to load templates:', error)
  } finally {
    isLoading.value = false
  }
})

// Actions
const createTemplate = () => {
  router.push({ name: 'document-templates', query: { action: 'create' } })
}

const manageTemplates = () => {
  router.push({ name: 'document-templates' })
}
</script>
