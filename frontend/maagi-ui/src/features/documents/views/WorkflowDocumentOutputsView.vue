<template>
  <div class="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
    <!-- Page header -->
    <div class="mb-8">
      <nav class="flex items-center gap-2 text-sm text-gray-500 mb-3" aria-label="Breadcrumb">
        <router-link
          to="/configuration"
          class="hover:text-gray-700 focus:outline-none focus:underline"
        >
          {{ t('navigation.configuration', 'Configuration') }}
        </router-link>
        <span aria-hidden="true">/</span>
        <span class="text-gray-900">{{ t('documents.workflowOutputs.title') }}</span>
      </nav>

      <h1 class="text-2xl font-bold text-gray-900">
        {{ t('documents.workflowOutputs.title') }}
      </h1>
      <p class="mt-1 text-sm text-gray-500">
        {{ t('documents.workflowOutputs.description') }}
      </p>
    </div>

    <WorkflowDocumentOutputsSettings />
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import WorkflowDocumentOutputsSettings from '@/features/documents/components/WorkflowDocumentOutputsSettings.vue'

const { t } = useI18n()
</script>
