<template>
  <div>
    <!-- Drop zone -->
    <div
      role="region"
      :aria-label="t('expenses.receipts.dropzone')"
      :class="[
        'flex flex-col items-center justify-center rounded-lg border-2 border-dashed p-6 text-center transition-colors cursor-pointer',
        isDragging
          ? 'border-primary-400 bg-primary-50'
          : 'border-gray-300 hover:border-primary-300 bg-gray-50',
      ]"
      @dragover.prevent="isDragging = true"
      @dragleave.prevent="isDragging = false"
      @drop.prevent="handleDrop"
      @click="triggerInput"
    >
      <CloudArrowUpIcon class="h-10 w-10 text-gray-400 mb-2" aria-hidden="true" />
      <p class="text-sm text-gray-600">
        {{ t('expenses.receipts.dropHint') }}
      </p>
      <p class="text-xs text-gray-400 mt-1">{{ t('expenses.receipts.allowedTypes') }}</p>
      <input
        ref="fileInput"
        type="file"
        multiple
        accept="image/*,application/pdf"
        class="sr-only"
        :aria-label="t('expenses.receipts.fileInputLabel')"
        @change="handleFileInput"
      />
    </div>

    <!-- Upload queue -->
    <ul v-if="uploads.length" class="mt-3 space-y-2" :aria-label="t('expenses.receipts.uploadList')">
      <li
        v-for="upload in uploads"
        :key="upload.name"
        class="flex items-center gap-3 p-2 bg-white rounded border border-gray-200 text-sm"
      >
        <DocumentIcon class="h-5 w-5 text-gray-400 shrink-0" aria-hidden="true" />
        <span class="flex-1 truncate text-gray-700">{{ upload.name }}</span>
        <template v-if="upload.progress < 100 && !upload.error">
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
          v-else-if="upload.progress === 100 && !upload.error"
          class="h-4 w-4 text-green-500 shrink-0"
          aria-hidden="true"
        />
        <span v-else-if="upload.error" class="text-red-600 text-xs">{{ upload.error }}</span>
      </li>
    </ul>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { CloudArrowUpIcon, DocumentIcon, CheckCircleIcon } from '@heroicons/vue/24/outline'
import { apiClient, handleApiResponse } from '@/services/apiClient'
import type { ApiResponse } from '@/types/api'

const emit = defineEmits<{
  (e: 'fileUploaded', fileId: string): void
}>()

const { t } = useI18n()
const fileInput = ref<HTMLInputElement | null>(null)
const isDragging = ref(false)

interface UploadItem {
  name: string
  progress: number
  error?: string
}

const uploads = ref<UploadItem[]>([])

function triggerInput() {
  fileInput.value?.click()
}

function handleDrop(event: DragEvent) {
  isDragging.value = false
  const files = Array.from(event.dataTransfer?.files ?? [])
  processFiles(files)
}

function handleFileInput(event: Event) {
  const input = event.target as HTMLInputElement
  const files = Array.from(input.files ?? [])
  processFiles(files)
  input.value = '' // reset so same file can be re-selected
}

async function processFiles(files: File[]) {
  for (const file of files) {
    const item = { name: file.name, progress: 0 }
    uploads.value.push(item)
    await uploadFile(file, item)
  }
}

async function uploadFile(file: File, item: UploadItem) {
  try {
    const formData = new FormData()
    formData.append('file', file)

    const response = await apiClient.post<ApiResponse<{ id: string }>>('/documents/upload', formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
      onUploadProgress(progressEvent) {
        item.progress = progressEvent.total
          ? Math.round((progressEvent.loaded * 100) / progressEvent.total)
          : 50
      },
    })
    const data = handleApiResponse(response)
    item.progress = 100
    emit('fileUploaded', data.id)
  } catch (err: unknown) {
    item.error = err instanceof Error ? err.message : t('expenses.receipts.uploadError')
  }
}
</script>
