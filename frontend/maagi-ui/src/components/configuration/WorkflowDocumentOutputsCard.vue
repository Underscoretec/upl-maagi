<template>
  <div class="bg-white shadow rounded-lg">
    <div class="px-6 py-5">
      <div class="flex items-center justify-between mb-4">
        <div class="flex items-center gap-3">
          <div class="p-2 bg-indigo-50 rounded-lg">
            <svg class="w-6 h-6 text-indigo-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6h16M4 10h16M4 14h16M4 18h16" />
            </svg>
          </div>
          <h3 class="text-lg font-semibold text-gray-900">{{ t('configuration.workflowOutputs.title', 'Document Outputs') }}</h3>
        </div>
      </div>

      <p class="text-sm text-gray-600 mb-4">
        {{ t('configuration.workflowOutputs.description', 'Configure which documents are automatically generated at each workflow stage.') }}
      </p>

      <div class="space-y-2 text-sm text-gray-600">
        <div class="flex items-center gap-2">
          <span class="w-2 h-2 rounded-full bg-blue-400"></span>
          {{ t('configuration.workflowOutputs.prospectWorkflow', 'Prospect to Renter') }}
        </div>
        <div class="flex items-center gap-2">
          <span class="w-2 h-2 rounded-full bg-green-400"></span>
          {{ t('configuration.workflowOutputs.leaseWorkflow', 'Lease Lifecycle') }}
        </div>
        <div class="flex items-center gap-2">
          <span class="w-2 h-2 rounded-full bg-amber-400"></span>
          {{ t('configuration.workflowOutputs.maintenanceWorkflow', 'Maintenance Request') }}
        </div>
      </div>

      <div class="mt-5 pt-5 border-t border-gray-200">
        <button
          @click="manageOutputs"
          class="w-full text-sm font-medium text-indigo-600 hover:text-indigo-700 flex items-center justify-center gap-1"
        >
          {{ t('configuration.workflowOutputs.manage', 'Configure Document Outputs') }}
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
import { useRouter } from 'vue-router'

const { t } = useI18n()
const router = useRouter()

const manageOutputs = () => {
  router.push({ name: 'document-workflow-outputs' })
}
</script>
