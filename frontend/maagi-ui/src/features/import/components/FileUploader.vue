<template>
  <div class="space-y-4">
    <!-- Drag and Drop Zone -->
    <div
      v-if="!file"
      @drop.prevent="handleDrop"
      @dragover.prevent="isDragging = true"
      @dragleave.prevent="isDragging = false"
      @click="triggerFileInput"
      :class="[
        'border-2 border-dashed rounded-lg p-8 text-center cursor-pointer transition-all',
        isDragging
          ? 'border-blue-500 bg-blue-50'
          : 'border-gray-300 hover:border-blue-400 hover:bg-gray-50'
      ]"
      role="button"
      tabindex="0"
      :aria-label="isZipOnlyMode ? $t('import.fileUploader.dropZoneLabelZip') : isHybridMode ? $t('import.fileUploader.dropZoneLabelCsvOrZip') : $t('import.fileUploader.dropZoneLabel')"
      @keydown.enter="triggerFileInput"
      @keydown.space="triggerFileInput"
    >
      <div class="flex flex-col items-center space-y-4">
        <!-- Upload Icon -->
        <div
          :class="[
            'flex items-center justify-center w-16 h-16 rounded-full transition-colors',
            isDragging ? 'bg-blue-100' : 'bg-gray-100'
          ]"
        >
          <ArrowUpTrayIcon
            :class="[
              'h-8 w-8',
              isDragging ? 'text-blue-600' : 'text-gray-400'
            ]"
            aria-hidden="true"
          />
        </div>

        <!-- Instructions -->
        <div class="space-y-2">
          <p class="text-lg font-medium text-gray-900">
            {{ isZipOnlyMode ? $t('import.fileUploader.titleZip') : isHybridMode ? $t('import.fileUploader.titleCsvOrZip') : $t('import.fileUploader.title') }}
          </p>
          <p class="text-sm text-gray-500">
            {{ $t('import.fileUploader.dragAndDrop') }}
          </p>
          <p class="text-xs text-gray-400">
            {{ isZipOnlyMode ? $t('import.fileUploader.acceptedFormatsZip') : isHybridMode ? $t('import.fileUploader.acceptedFormatsCsvOrZip') : $t('import.fileUploader.acceptedFormats') }}
          </p>
        </div>

        <!-- Browse Button -->
        <button
          type="button"
          class="btn-primary"
          @click.stop="triggerFileInput"
          :aria-label="$t('import.fileUploader.browseFiles')"
        >
          {{ $t('import.fileUploader.browseFiles') }}
        </button>

        <!-- Max Size Info -->
        <p class="text-xs text-gray-400">
          {{ $t('import.fileUploader.maxSize', { size: formatFileSize(maxFileSize) }) }}
        </p>
      </div>
    </div>

    <!-- File Preview -->
    <div
      v-else
      class="border border-gray-200 rounded-lg p-6 bg-white"
    >
      <div class="flex items-start justify-between gap-4">
        <div class="flex items-start space-x-4 flex-1 min-w-0">
          <!-- File Icon -->
          <div class="flex-shrink-0">
            <div
              class="flex items-center justify-center w-12 h-12 rounded-lg bg-green-100"
            >
              <DocumentTextIcon class="h-6 w-6 text-green-600" aria-hidden="true" />
            </div>
          </div>

          <!-- File Info -->
          <div class="flex-1 min-w-0">
            <p class="text-sm font-medium text-gray-900 truncate">
              {{ file.name }}
            </p>
            <div class="mt-1 flex items-center space-x-4 text-xs text-gray-500">
              <span>{{ formatFileSize(file.size) }}</span>
              <span>{{ file.type || (file.name.endsWith('.zip') ? 'application/zip' : 'text/csv') }}</span>
            </div>

            <!-- Preview Data -->
            <div v-if="previewData && previewData.length > 0" class="mt-4">
              <p class="text-sm font-medium text-gray-700 mb-2">
                {{ $t('import.fileUploader.preview') }}
              </p>
              <div class="overflow-x-auto">
                <table class="min-w-full divide-y divide-gray-200 text-xs">
                  <thead class="bg-gray-50">
                    <tr>
                      <th
                        v-for="(header, index) in previewData[0]"
                        :key="index"
                        class="px-3 py-2 text-left text-xs font-medium text-gray-500 uppercase tracking-wider"
                      >
                        {{ header }}
                      </th>
                    </tr>
                  </thead>
                  <tbody class="bg-white divide-y divide-gray-200">
                    <tr v-for="(row, rowIndex) in previewData.slice(1, 6)" :key="rowIndex">
                      <td
                        v-for="(cell, cellIndex) in row"
                        :key="cellIndex"
                        class="px-3 py-2 whitespace-nowrap text-gray-900"
                      >
                        {{ cell }}
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
              <p class="mt-2 text-xs text-gray-500">
                {{ $t('import.fileUploader.showingFirst', { count: Math.min(5, previewData.length - 1) }) }}
              </p>
            </div>
          </div>

          <!-- Remove Button -->
          <button
            type="button"
            @click="removeFile"
            class="flex-shrink-0 text-gray-400 hover:text-red-500 transition-colors focus:outline-none focus:ring-2 focus:ring-red-500 rounded p-1"
            :aria-label="$t('import.fileUploader.removeFile')"
          >
            <XMarkIcon class="h-5 w-5" aria-hidden="true" />
          </button>
        </div>
      </div>

      <!-- Error Messages -->
      <div v-if="fileError" class="mt-4 p-3 bg-red-50 border border-red-200 rounded">
        <div class="flex">
          <ExclamationTriangleIcon class="h-5 w-5 text-red-400 flex-shrink-0" aria-hidden="true" />
          <p class="ml-3 text-sm text-red-800">
            {{ fileError }}
          </p>
        </div>
      </div>
    </div>

    <!-- Hidden File Input -->
    <input
      ref="fileInputRef"
      type="file"
      :accept="acceptedFormats"
      class="hidden"
      @change="handleFileSelect"
      :aria-label="$t('import.fileUploader.fileInput')"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ArrowUpTrayIcon,
  DocumentTextIcon,
  XMarkIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'

const { t } = useI18n()

// Props
interface Props {
  modelValue?: File | null
  maxFileSize?: number
  showPreview?: boolean
  acceptedFormats?: string
  formatLabel?: string
}

const props = withDefaults(defineProps<Props>(), {
  modelValue: null,
  maxFileSize: 10 * 1024 * 1024, // 10MB
  showPreview: true,
  acceptedFormats: '.csv,text/csv',
  formatLabel: ''
})

const isZipOnlyMode = computed(() => props.acceptedFormats.includes('.zip') && !props.acceptedFormats.includes('.csv'))
const isHybridMode = computed(() => props.acceptedFormats.includes('.zip') && props.acceptedFormats.includes('.csv'))

// Emits
const emit = defineEmits<{
  'update:modelValue': [file: File | null]
  'file-selected': [file: File]
  'file-removed': []
  'error': [error: string]
}>()

// Component state
const isDragging = ref(false)
const file = ref<File | null>(props.modelValue)
const fileError = ref<string | null>(null)
const fileInputRef = ref<HTMLInputElement | null>(null)
const previewData = ref<string[][] | null>(null)

// Watch for prop changes
watch(() => props.modelValue, (newValue) => {
  file.value = newValue
  const isCsv = newValue && (newValue.name.endsWith('.csv') || newValue.type === 'text/csv')
  if (isCsv) {
    loadPreview(newValue)
  } else {
    previewData.value = null
  }
})

// Methods
function triggerFileInput() {
  fileInputRef.value?.click()
}

function handleFileSelect(event: Event) {
  const target = event.target as HTMLInputElement
  const selectedFile = target.files?.[0]

  if (selectedFile) {
    validateAndSetFile(selectedFile)
  }
}

function handleDrop(event: DragEvent) {
  isDragging.value = false

  const droppedFile = event.dataTransfer?.files[0]

  if (droppedFile) {
    validateAndSetFile(droppedFile)
  }
}

function validateAndSetFile(selectedFile: File) {
  fileError.value = null

  // Validate file type based on accepted formats
  if (isHybridMode.value) {
    const isCSV = selectedFile.name.endsWith('.csv') || selectedFile.type === 'text/csv'
    const isZIP = selectedFile.name.endsWith('.zip') || selectedFile.type === 'application/zip'
    if (!isCSV && !isZIP) {
      fileError.value = t('import.fileUploader.errors.invalidTypeCsvOrZip')
      emit('error', fileError.value)
      return
    }
  } else if (isZipOnlyMode.value) {
    if (!selectedFile.name.endsWith('.zip') && selectedFile.type !== 'application/zip') {
      fileError.value = t('import.fileUploader.errors.invalidTypeZip')
      emit('error', fileError.value)
      return
    }
  } else {
    if (!selectedFile.name.endsWith('.csv') && selectedFile.type !== 'text/csv') {
      fileError.value = t('import.fileUploader.errors.invalidType')
      emit('error', fileError.value)
      return
    }
  }

  // Validate file size
  if (selectedFile.size > props.maxFileSize) {
    fileError.value = t('import.fileUploader.errors.fileTooLarge', {
      size: formatFileSize(props.maxFileSize)
    })
    emit('error', fileError.value)
    return
  }

  // Validate file is not empty
  if (selectedFile.size === 0) {
    fileError.value = t('import.fileUploader.errors.emptyFile')
    emit('error', fileError.value)
    return
  }

  file.value = selectedFile
  emit('update:modelValue', selectedFile)
  emit('file-selected', selectedFile)

  // Only load CSV preview for actual CSV files (not ZIPs, even in hybrid mode)
  const isActualCsv = selectedFile.name.endsWith('.csv') || selectedFile.type === 'text/csv'
  if (props.showPreview && isActualCsv) {
    loadPreview(selectedFile)
  }
}

function removeFile() {
  file.value = null
  previewData.value = null
  fileError.value = null
  emit('update:modelValue', null)
  emit('file-removed')

  // Reset file input
  if (fileInputRef.value) {
    fileInputRef.value.value = ''
  }
}

async function loadPreview(csvFile: File) {
  try {
    const text = await csvFile.text()
    const lines = text.split('\n').filter(line => line.trim() !== '')

    // Parse CSV (simple parsing, assumes no escaped commas)
    const rows = lines.slice(0, 6).map(line => {
      return line.split(',').map(cell => cell.trim().replace(/^"|"$/g, ''))
    })

    previewData.value = rows
  } catch (err) {
    console.error('Failed to load preview:', err)
    previewData.value = null
  }
}

function formatFileSize(bytes: number): string {
  if (bytes === 0) return '0 Bytes'

  const k = 1024
  const sizes = ['Bytes', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))

  return Math.round(bytes / Math.pow(k, i) * 100) / 100 + ' ' + sizes[i]
}

// Initialize preview if file is provided (CSV only)
if (props.modelValue && props.showPreview && (props.modelValue.name.endsWith('.csv') || props.modelValue.type === 'text/csv')) {
  loadPreview(props.modelValue)
}
</script>

<style scoped>
.btn-primary {
  @apply inline-flex items-center px-4 py-2 text-sm font-medium text-white bg-blue-600 hover:bg-blue-700 rounded-md transition-colors focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2;
}
</style>
