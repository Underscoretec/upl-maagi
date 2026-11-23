<template>
  <div class="template-download space-y-6">
    <h3 class="text-lg font-semibold text-gray-900">
      {{ $t('import.templates.title') }}
    </h3>

    <div class="grid gap-4">
      <div
        v-for="template in importStore.templates"
        :key="template.id"
        class="border border-gray-200 rounded-lg p-6 hover:border-blue-500 transition-colors"
      >
        <div class="flex items-start justify-between">
          <div>
            <h4 class="font-medium text-gray-900">
              {{ $t(`import.templates.types.${template.type}`) }}
            </h4>
            <p class="text-sm text-gray-600 mt-1">
              {{ $t(`import.templates.descriptions.${template.type}`) }}
            </p>
          </div>
          <button
            @click="handleDownload(template)"
            :disabled="importStore.isLoadingTemplates"
            class="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 disabled:opacity-50 flex items-center gap-2"
          >
            <svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-4l-4 4m0 0l-4-4m4 4V4"
              />
            </svg>
            {{ $t('import.templates.download.button') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { useImportStore } from '@/stores/import'
import type { ImportTemplate } from '@/types/import'

const emit = defineEmits<{ 'template-selected': [type: string] }>()

const importStore = useImportStore()

const handleDownload = async (template: ImportTemplate) => {
  try {
    await importStore.downloadTemplate(template.type)
    emit('template-selected', template.type)
  } catch (err) {
    console.error('Failed to download template:', err)
  }
}

onMounted(() => {
  importStore.fetchTemplates()
})
</script>
