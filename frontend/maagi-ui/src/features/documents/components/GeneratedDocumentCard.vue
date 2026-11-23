<template>
  <div class="bg-white border border-green-200 rounded-lg p-4">
    <div class="flex items-start gap-3">
      <div class="flex-shrink-0 p-2 bg-green-50 rounded">
        <svg class="w-5 h-5 text-green-600" fill="none" viewBox="0 0 24 24" stroke="currentColor" aria-hidden="true">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
        </svg>
      </div>
      <div class="flex-1 min-w-0">
        <p class="text-sm font-medium text-gray-900 truncate">{{ displayName }}</p>
        <p class="text-xs text-gray-500 mt-0.5">{{ formatDocType(document.file_category) }}</p>
      </div>
    </div>
    <div class="mt-3 flex items-center gap-2">
      <button
        v-if="downloadUrl"
        @click="viewDocument"
        class="inline-flex items-center px-3 py-1.5 text-xs font-medium text-blue-700 bg-blue-50 rounded-md hover:bg-blue-100 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-1"
      >
        {{ t('documents.workflowOutputs.viewPdf', 'View PDF') }}
      </button>
      <button
        v-if="downloadUrl"
        @click="downloadDocument"
        class="inline-flex items-center px-3 py-1.5 text-xs font-medium text-gray-700 bg-gray-50 rounded-md hover:bg-gray-100 focus:outline-none focus:ring-2 focus:ring-gray-500 focus:ring-offset-1"
      >
        {{ t('documents.workflowOutputs.download', 'Download') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import type { EntityFile } from '@/services/entityFileApi'
import { entityFileApi } from '@/services/entityFileApi'

interface Props {
  document: EntityFile
}

const props = defineProps<Props>()

const { t } = useI18n()

const downloadUrl = ref<string | null>(null)

onMounted(async () => {
  try {
    downloadUrl.value = await entityFileApi.getDownloadUrl(props.document.id)
  } catch {
    // Non-critical: download URL may not be available
  }
})

const displayName = computed(() => {
  return props.document.original_name || props.document.file_name || props.document.id
})

function formatDocType(category: string): string {
  // Map file_category values to human-readable labels using i18n when available
  const key = `documents.browser.filter.${category}`
  const translated = t(key)
  // If translation key not found, vue-i18n returns the key itself; fall back to formatted slug
  if (translated === key) {
    return category
      .split('_')
      .map((w) => w.charAt(0).toUpperCase() + w.slice(1))
      .join(' ')
  }
  return translated
}

function viewDocument() {
  if (downloadUrl.value) {
    window.open(downloadUrl.value, '_blank', 'noopener,noreferrer')
  }
}

function downloadDocument() {
  if (!downloadUrl.value) return
  const anchor = document.createElement('a')
  anchor.href = downloadUrl.value
  anchor.download = displayName.value
  anchor.rel = 'noopener noreferrer'
  document.body.appendChild(anchor)
  anchor.click()
  document.body.removeChild(anchor)
}
</script>
