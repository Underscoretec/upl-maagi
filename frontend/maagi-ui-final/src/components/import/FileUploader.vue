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
        'border-2 border-dashed rounded-xl p-8 text-center cursor-pointer transition-all',
        isDragging
          ? 'border-primary bg-primary/5'
          : 'border-slate-300 dark:border-slate-700 hover:border-primary/50 hover:bg-slate-50 dark:hover:bg-slate-800/40',
      ]"
      role="button"
      tabindex="0"
      :aria-label="isZipOnlyMode ? t('import.fileUploader.dropZoneLabelZip') : isHybridMode ? t('import.fileUploader.dropZoneLabelCsvOrZip') : t('import.fileUploader.dropZoneLabel')"
      @keydown.enter="triggerFileInput"
      @keydown.space="triggerFileInput"
    >
      <div class="flex flex-col items-center space-y-4">
        <div
          :class="[
            'flex items-center justify-center w-16 h-16 rounded-full transition-colors',
            isDragging ? 'bg-primary/10' : 'bg-slate-100 dark:bg-slate-800',
          ]"
        >
          <ArrowUpTrayIcon
            :class="['h-8 w-8', isDragging ? 'text-primary' : 'text-slate-400']"
            aria-hidden="true"
          />
        </div>

        <div class="space-y-2">
          <p class="text-lg font-semibold text-foreground">
            {{ isZipOnlyMode ? t('import.fileUploader.titleZip') : isHybridMode ? t('import.fileUploader.titleCsvOrZip') : t('import.fileUploader.title') }}
          </p>
          <p class="text-sm text-muted-foreground">{{ t('import.fileUploader.dragAndDrop') }}</p>
          <p class="text-xs text-slate-400">
            {{ isZipOnlyMode ? t('import.fileUploader.acceptedFormatsZip') : isHybridMode ? t('import.fileUploader.acceptedFormatsCsvOrZip') : t('import.fileUploader.acceptedFormats') }}
          </p>
        </div>

        <button
          type="button"
          class="inline-flex items-center px-4 py-2 text-sm font-semibold text-white bg-primary hover:bg-primary/90 rounded-lg shadow-sm transition-colors focus:outline-none focus:ring-2 focus:ring-primary focus:ring-offset-2"
          @click.stop="triggerFileInput"
          :aria-label="t('import.fileUploader.browseFiles')"
        >
          {{ t('import.fileUploader.browseFiles') }}
        </button>

        <p class="text-xs text-slate-400">
          {{ t('import.fileUploader.maxSize', { size: formatFileSize(maxFileSize) }) }}
        </p>
      </div>
    </div>

    <!-- File Preview: file card (header) + preview table (own section) -->
    <div v-else class="space-y-4">
      <!-- File header card -->
      <div class="border border-slate-200/70 dark:border-slate-700/60 rounded-xl bg-card overflow-hidden">
        <div class="flex items-center gap-4 px-5 py-4">
          <div class="flex-shrink-0 w-11 h-11 rounded-lg bg-emerald-50 dark:bg-emerald-900/20 flex items-center justify-center">
            <DocumentTextIcon class="h-5 w-5 text-emerald-600 dark:text-emerald-400" aria-hidden="true" />
          </div>
          <div class="flex-1 min-w-0">
            <p class="text-sm font-semibold text-foreground truncate">{{ file.name }}</p>
            <div class="mt-0.5 flex items-center gap-3 text-xs text-muted-foreground">
              <span class="tabular-nums">{{ formatFileSize(file.size) }}</span>
              <span class="w-1 h-1 rounded-full bg-slate-300 dark:bg-slate-600"></span>
              <span class="uppercase tracking-wide">{{ file.name.endsWith('.zip') ? 'ZIP' : 'CSV' }}</span>
            </div>
          </div>
          <button
            type="button"
            @click="removeFile"
            class="flex-shrink-0 inline-flex items-center justify-center w-8 h-8 rounded-lg text-muted-foreground hover:text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-900/20 transition-colors focus:outline-none focus:ring-2 focus:ring-rose-500"
            :aria-label="t('import.fileUploader.removeFile')"
          >
            <XMarkIcon class="h-4 w-4" aria-hidden="true" />
          </button>
        </div>

        <!-- Preview table (stacked below the header, full width) -->
        <div v-if="previewData && previewData.length > 0" class="border-t border-slate-200/70 dark:border-slate-700/60">
          <div class="px-5 py-3 bg-slate-50/60 dark:bg-slate-800/30 flex items-center justify-between">
            <span class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ t('import.fileUploader.preview') }}</span>
            <span class="text-[10px] text-muted-foreground">
              {{ t('import.fileUploader.showingFirst', { count: Math.min(5, previewData.length - 1) }) }}
            </span>
          </div>
          <div class="overflow-x-auto">
            <table class="min-w-full text-xs">
              <thead class="bg-slate-50/40 dark:bg-slate-800/20">
                <tr class="border-b border-slate-200/70 dark:border-slate-700/60">
                  <th
                    v-for="(header, index) in previewData[0]"
                    :key="index"
                    class="px-4 py-2.5 text-left text-[10px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider"
                  >
                    {{ header }}
                  </th>
                </tr>
              </thead>
              <tbody class="divide-y divide-slate-100 dark:divide-slate-700/40">
                <tr
                  v-for="(row, rowIndex) in previewData.slice(1, 6)"
                  :key="rowIndex"
                  class="hover:bg-slate-50/40 dark:hover:bg-slate-800/20 transition-colors"
                >
                  <td
                    v-for="(cell, cellIndex) in row"
                    :key="cellIndex"
                    class="px-4 py-2 whitespace-nowrap text-foreground tabular-nums"
                  >
                    <span v-if="cell" class="truncate">{{ cell }}</span>
                    <span v-else class="text-slate-300 dark:text-slate-600">—</span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>

      <div v-if="fileError" class="p-3 bg-rose-50 dark:bg-rose-900/10 border border-rose-200 dark:border-rose-800/40 rounded-lg">
        <div class="flex">
          <ExclamationTriangleIcon class="h-5 w-5 text-rose-500 flex-shrink-0" aria-hidden="true" />
          <p class="ml-3 text-sm text-rose-700 dark:text-rose-300">{{ fileError }}</p>
        </div>
      </div>
    </div>

    <input
      ref="fileInputRef"
      type="file"
      :accept="acceptedFormats"
      class="hidden"
      @change="handleFileSelect"
      :aria-label="t('import.fileUploader.fileInput')"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useTranslation } from 'i18next-vue'
import {
  ArrowUpTrayIcon,
  DocumentTextIcon,
  XMarkIcon,
  ExclamationTriangleIcon,
} from '@heroicons/vue/24/outline'

const { t } = useTranslation()

interface Props {
  modelValue?: File | null
  maxFileSize?: number
  showPreview?: boolean
  acceptedFormats?: string
  formatLabel?: string
}

const props = withDefaults(defineProps<Props>(), {
  modelValue: null,
  maxFileSize: 10 * 1024 * 1024,
  showPreview: true,
  acceptedFormats: '.csv,text/csv',
  formatLabel: '',
})

const isZipOnlyMode = computed(
  () => props.acceptedFormats.includes('.zip') && !props.acceptedFormats.includes('.csv'),
)
const isHybridMode = computed(
  () => props.acceptedFormats.includes('.zip') && props.acceptedFormats.includes('.csv'),
)

const emit = defineEmits<{
  'update:modelValue': [file: File | null]
  'file-selected': [file: File]
  'file-removed': []
  error: [error: string]
}>()

const isDragging = ref(false)
const file = ref<File | null>(props.modelValue)
const fileError = ref<string | null>(null)
const fileInputRef = ref<HTMLInputElement | null>(null)
const previewData = ref<string[][] | null>(null)

watch(
  () => props.modelValue,
  (newValue) => {
    file.value = newValue
    const isCsv = newValue && (newValue.name.endsWith('.csv') || newValue.type === 'text/csv')
    if (isCsv) {
      loadPreview(newValue!)
    } else {
      previewData.value = null
    }
  },
)

function triggerFileInput() {
  fileInputRef.value?.click()
}

function handleFileSelect(event: Event) {
  const target = event.target as HTMLInputElement
  const selectedFile = target.files?.[0]
  if (selectedFile) validateAndSetFile(selectedFile)
}

function handleDrop(event: DragEvent) {
  isDragging.value = false
  const droppedFile = event.dataTransfer?.files[0]
  if (droppedFile) validateAndSetFile(droppedFile)
}

function validateAndSetFile(selectedFile: File) {
  fileError.value = null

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

  if (selectedFile.size > props.maxFileSize) {
    fileError.value = t('import.fileUploader.errors.fileTooLarge', {
      size: formatFileSize(props.maxFileSize),
    })
    emit('error', fileError.value)
    return
  }

  if (selectedFile.size === 0) {
    fileError.value = t('import.fileUploader.errors.emptyFile')
    emit('error', fileError.value)
    return
  }

  file.value = selectedFile
  emit('update:modelValue', selectedFile)
  emit('file-selected', selectedFile)

  const isActualCsv = selectedFile.name.endsWith('.csv') || selectedFile.type === 'text/csv'
  if (props.showPreview && isActualCsv) loadPreview(selectedFile)
}

function removeFile() {
  file.value = null
  previewData.value = null
  fileError.value = null
  emit('update:modelValue', null)
  emit('file-removed')
  if (fileInputRef.value) fileInputRef.value.value = ''
}

async function loadPreview(csvFile: File) {
  try {
    const text = await csvFile.text()
    const lines = text.split('\n').filter((line) => line.trim() !== '')
    const rows = lines.slice(0, 6).map((line) =>
      line.split(',').map((cell) => cell.trim().replace(/^"|"$/g, '')),
    )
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
  return Math.round((bytes / Math.pow(k, i)) * 100) / 100 + ' ' + sizes[i]
}

if (
  props.modelValue &&
  props.showPreview &&
  (props.modelValue.name.endsWith('.csv') || props.modelValue.type === 'text/csv')
) {
  loadPreview(props.modelValue)
}
</script>
