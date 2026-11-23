<template>
  <div class="bg-white shadow rounded-lg">
    <div class="px-6 py-5">
      <div class="flex items-center justify-between mb-4">
        <div class="flex items-center gap-3">
          <div class="p-2 bg-primary-50 rounded-lg">
            <svg class="w-6 h-6 text-primary-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2m-3 7h3m-3 4h3m-6-4h.01M9 16h.01" />
            </svg>
          </div>
          <h3 class="text-lg font-semibold text-gray-900">{{ t('configuration.workflows.title') }}</h3>
        </div>
        <span
          v-if="!isLoading"
          class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-primary-100 text-primary-800"
          data-testid="workflow-count-badge"
        >
          {{ t('configuration.workflows.activeBadge', { count: workflowCount }) }}
        </span>
        <span
          v-else
          class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-gray-100 text-gray-500"
        >
          ...
        </span>
      </div>

      <div class="space-y-3">
        <div class="flex justify-between items-center">
          <span class="text-sm text-gray-600">{{ t('configuration.workflows.activeWorkflows') }}</span>
          <span class="text-sm font-medium text-gray-900" data-testid="active-workflow-count">
            {{ isLoading ? '...' : workflowCount }}
          </span>
        </div>
        <div class="flex justify-between items-center">
          <span class="text-sm text-gray-600">{{ t('configuration.workflows.regulatoryProfile') }}</span>
          <span class="text-sm font-medium text-gray-900">{{ t('configuration.workflows.defaultProfile') }}</span>
        </div>
        <div class="flex justify-between items-center">
          <span class="text-sm text-gray-600">{{ t('configuration.workflows.customOverrides') }}</span>
          <span class="text-sm font-medium text-gray-900" data-testid="custom-overrides-count">
            {{ isLoading ? '...' : customOverridesCount }}
          </span>
        </div>
        <div class="pt-3 border-t border-gray-200">
          <p class="text-xs text-gray-500">{{ t('configuration.workflows.description') }}</p>
        </div>
      </div>

      <div class="mt-5 pt-5 border-t border-gray-200">
        <button
          class="w-full text-sm font-medium text-primary-600 hover:text-primary-700 flex items-center justify-center gap-1"
          data-testid="configure-workflows-btn"
          @click="navigateToSettings"
        >
          {{ t('configuration.workflows.configure') }}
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
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { workflowConfigApi } from '@/services/workflowConfigApi'

const { t } = useI18n()
const router = useRouter()

const workflowCount = ref(0)
const customOverridesCount = ref(0)
const isLoading = ref(true)

onMounted(async () => {
  try {
    const workflows = await workflowConfigApi.listWorkflows()
    workflowCount.value = workflows.length
  } catch (error) {
    console.error('Failed to load workflow count:', error)
  } finally {
    isLoading.value = false
  }
})

function navigateToSettings() {
  router.push({ name: 'workflow-settings' })
}
</script>
