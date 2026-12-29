<template>
  <div>
    <FileDropZone
      multiple
      accept="image/*,application/pdf"
      :max-size-mb="10"
      :label="t('expenses.receipts.dropHint')"
      :hint="t('expenses.receipts.allowedTypes')"
      :aria-label="t('expenses.receipts.dropzone')"
      @files="processFiles"
    />

    <!-- Upload queue -->
    <ul v-if="uploads.length" class="mt-3 space-y-2" :aria-label="t('expenses.receipts.uploadList')">
      <li
        v-for="upload in uploads"
        :key="upload.key"
        class="flex items-center gap-3 p-2 bg-white rounded border border-gray-200 text-sm"
      >
        <DocumentIcon class="h-5 w-5 text-gray-400 shrink-0" aria-hidden="true" />
        <span class="flex-1 truncate text-gray-700">{{ upload.name }}</span>
        <template v-if="upload.state === 'uploading'">
          <div
            class="w-20 h-1.5 bg-gray-200 rounded-full overflow-hidden"
            :aria-label="t('expenses.receipts.uploadProgress', { pct: upload.progress })"
            role="progressbar"
            :aria-valuenow="upload.progress"
            aria-valuemin="0"
            aria-valuemax="100"
          >
            <div
              class="h-full bg-primary-500 transition-all"
              :style="{ width: `${upload.progress}%` }"
            />
          </div>
        </template>
        <CheckCircleIcon
          v-else-if="upload.state === 'done'"
          class="h-4 w-4 text-green-500 shrink-0"
          aria-hidden="true"
        />
        <span v-else class="text-red-600 text-xs" role="alert">{{ t('expenses.receipts.uploadError') }}</span>
      </li>
    </ul>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { DocumentIcon, CheckCircleIcon } from '@heroicons/vue/24/outline'
import FileDropZone from '@/shared/components/ui/FileDropZone.vue'
import { useUploadQueue } from '@/composables/useUploadQueue'

const emit = defineEmits<{
  (e: 'fileUploaded', fileId: string): void
}>()

const { t } = useI18n()
const { items: uploads, add } = useUploadQueue({ endpoint: '/documents/upload' })

async function processFiles(files: File[]) {
  for (const file of files) {
    const item = await add(file)
    if (item.state === 'done' && item.id) emit('fileUploaded', item.id)
  }
}
</script>
