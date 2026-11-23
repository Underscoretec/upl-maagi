<template>
  <!--
    OCRUploader — Phase 10 Generic OCR Capability
    Shared component used by expenses (receipt), payments (cheque), maintenance
    (estimate/invoice), and future flows. See §9bis.6 for the full spec.

    WCAG 2.1 AA: all controls are labelled, aria-live on status changes,
    confidence states use color + icon + text (not color alone).
  -->
  <div class="ocr-uploader" :aria-label="t('ocr.uploader.region')">
    <!-- ------------------------------------------------------------------ -->
    <!-- State: empty — standard dropzone                                    -->
    <!-- ------------------------------------------------------------------ -->
    <div
      v-if="state === 'empty'"
      class="border-2 border-dashed border-gray-300 rounded-lg p-6 text-center transition-colors hover:border-primary-400 focus-within:border-primary-500"
      :class="{ 'border-primary-400 bg-primary-50': isDragging }"
      @dragover.prevent="isDragging = true"
      @dragleave.prevent="isDragging = false"
      @drop.prevent="handleDrop"
    >
      <input
        :id="inputId"
        ref="fileInput"
        type="file"
        :accept="acceptedTypes"
        :multiple="maxFiles > 1"
        class="sr-only"
        :aria-label="t('ocr.uploader.inputLabel', { type: documentTypeLabel })"
        @change="handleFileSelect"
      />
      <label
        :for="inputId"
        class="flex flex-col items-center gap-2 cursor-pointer"
      >
        <svg class="h-8 w-8 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor" aria-hidden="true">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5"
            d="M3 16.5v2.25A2.25 2.25 0 005.25 21h13.5A2.25 2.25 0 0021 18.75V16.5m-13.5-9L12 3m0 0l4.5 4.5M12 3v13.5" />
        </svg>
        <span class="text-sm font-medium text-gray-700">{{ t('ocr.uploader.dropPrompt') }}</span>
        <span class="text-xs text-gray-500">{{ t('ocr.uploader.or') }} <span class="text-primary-600 underline">{{ t('ocr.uploader.browse') }}</span></span>
        <span class="text-xs text-gray-400">{{ t('ocr.uploader.hint', { type: documentTypeLabel }) }}</span>
      </label>
    </div>

    <!-- ------------------------------------------------------------------ -->
    <!-- State: uploading                                                    -->
    <!-- ------------------------------------------------------------------ -->
    <div v-else-if="state === 'uploading'" class="rounded-lg border border-gray-200 p-4 space-y-2" aria-live="polite" aria-busy="true">
      <p class="text-sm text-gray-700 font-medium" role="status">{{ t('ocr.uploader.uploading') }}</p>
      <div class="w-full bg-gray-200 rounded-full h-2" role="progressbar" :aria-valuenow="uploadProgress" aria-valuemin="0" aria-valuemax="100">
        <div class="bg-primary-500 h-2 rounded-full transition-all" :style="{ width: uploadProgress + '%' }" />
      </div>
    </div>

    <!-- ------------------------------------------------------------------ -->
    <!-- State: extracting                                                   -->
    <!-- ------------------------------------------------------------------ -->
    <div v-else-if="state === 'extracting'" class="rounded-lg border border-gray-200 p-4 space-y-3" aria-live="polite" aria-busy="true">
      <p class="text-sm font-medium text-gray-700" role="status">{{ extractingLabel }}</p>
      <!-- Skeleton shimmer -->
      <div class="space-y-2">
        <div v-for="i in 3" :key="i" class="h-4 bg-gray-200 rounded animate-pulse" :style="{ width: (75 - i * 10) + '%' }" aria-hidden="true" />
      </div>
    </div>

    <!-- ------------------------------------------------------------------ -->
    <!-- State: results — confidence-annotated field panel                  -->
    <!-- ------------------------------------------------------------------ -->
    <div v-else-if="state === 'results' && extractedFields.length > 0" class="rounded-lg border border-gray-200 overflow-hidden" aria-live="polite">
      <div class="px-4 py-3 bg-gray-50 border-b border-gray-200 flex items-center justify-between">
        <p class="text-sm font-semibold text-gray-800">{{ t('ocr.results.title') }}</p>
        <span class="text-xs text-gray-500">{{ t('ocr.results.provider', { name: providerName }) }}</span>
      </div>

      <ul class="divide-y divide-gray-100" role="list" :aria-label="t('ocr.results.listLabel')">
        <li
          v-for="field in extractedFields"
          :key="field.name"
          class="px-4 py-2.5 flex items-center justify-between gap-3"
        >
          <span class="text-xs text-gray-500 w-32 shrink-0">{{ field.label }}</span>
          <span class="text-sm text-gray-900 flex-1 truncate" :title="String(field.value)">{{ field.value }}</span>
          <!-- Confidence indicator: color + icon + text for WCAG AA -->
          <span
            :class="confidenceBadgeClass(field.confidence)"
            class="inline-flex items-center gap-1 text-xs font-medium px-1.5 py-0.5 rounded-full whitespace-nowrap"
            :title="t('ocr.results.confidenceTitle', { pct: Math.round(field.confidence * 100) })"
          >
            <span aria-hidden="true">{{ confidenceIcon(field.confidence) }}</span>
            <span>{{ Math.round(field.confidence * 100) }}%</span>
            <span class="sr-only">{{ confidenceLabel(field.confidence) }}</span>
          </span>
        </li>
      </ul>

      <div class="px-4 py-3 bg-gray-50 border-t border-gray-200 flex justify-end gap-2">
        <button
          type="button"
          class="text-xs text-gray-500 hover:text-gray-700 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 rounded"
          @click="resetToEmpty"
        >
          {{ t('ocr.results.discard') }}
        </button>
        <button
          type="button"
          class="px-3 py-1.5 bg-primary-600 text-white text-xs font-medium rounded hover:bg-primary-700 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
          @click="applyToForm"
        >
          {{ t('ocr.results.apply') }}
        </button>
      </div>

      <!-- Low-confidence warning banner -->
      <div
        v-if="hasLowConfidenceFields"
        class="px-4 py-2 bg-amber-50 border-t border-amber-200 text-xs text-amber-800"
        role="alert"
      >
        {{ t('ocr.results.lowConfidenceHint') }}
      </div>
    </div>

    <!-- ------------------------------------------------------------------ -->
    <!-- State: failed — quiet fallback                                      -->
    <!-- ------------------------------------------------------------------ -->
    <div v-else-if="state === 'failed'" class="rounded-lg border border-gray-200 p-4" aria-live="assertive">
      <p class="text-sm text-gray-500" role="alert">{{ t('ocr.uploader.failed') }}</p>
      <button
        type="button"
        class="mt-2 text-xs text-primary-600 underline focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 rounded"
        @click="resetToEmpty"
      >
        {{ t('ocr.uploader.tryAgain') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { createApiClient, handleApiResponse } from '@/services/apiClient'

// ---------------------------------------------------------------------------
// Props & emits
// ---------------------------------------------------------------------------
const props = withDefaults(defineProps<{
  documentType: string
  language?: 'fr' | 'en'
  confidenceThreshold?: number
  maxFiles?: number
}>(), {
  language: 'fr',
  confidenceThreshold: 0.85,
  maxFiles: 1,
})

const emit = defineEmits<{
  (e: 'extracted', result: OCRResult): void
  (e: 'field-accepted', field: string): void
  (e: 'field-corrected', field: string, oldValue: unknown, newValue: unknown): void
}>()

// ---------------------------------------------------------------------------
// Types
// ---------------------------------------------------------------------------
type UploadState = 'empty' | 'uploading' | 'extracting' | 'results' | 'failed'

interface ExtractedFieldEntry {
  name: string
  label: string
  value: unknown
  confidence: number
}

interface OCRResult {
  document_type: string
  fields: Record<string, { value: unknown; confidence: number }>
  raw_text: string
  pages: number
  language: string
}

// ---------------------------------------------------------------------------
// State
// ---------------------------------------------------------------------------
const { t } = useI18n()

const state = ref<UploadState>('empty')
const isDragging = ref(false)
const uploadProgress = ref(0)
const extractedFields = ref<ExtractedFieldEntry[]>([])
const providerName = ref('PaddleOCR')
const fileInput = ref<HTMLInputElement | null>(null)

// Unique id for the file input + label association.
const inputId = `ocr-input-${Math.random().toString(36).slice(2, 9)}`

const acceptedTypes = 'image/jpeg,image/png,image/webp,application/pdf'

const documentTypeLabel = computed(() => t(`ocr.documentTypes.${props.documentType}`, props.documentType))
const extractingLabel = computed(() => t(`ocr.uploader.extracting.${props.documentType}`, t('ocr.uploader.extractingGeneric')))

const hasLowConfidenceFields = computed(() =>
  extractedFields.value.some(f => f.confidence < props.confidenceThreshold)
)

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------
function confidenceBadgeClass(confidence: number): string {
  if (confidence >= props.confidenceThreshold) return 'bg-green-100 text-green-700'
  if (confidence >= 0.6) return 'bg-amber-100 text-amber-700'
  return 'bg-red-100 text-red-700'
}

function confidenceIcon(confidence: number): string {
  if (confidence >= props.confidenceThreshold) return '●'
  if (confidence >= 0.6) return '◑'
  return '○'
}

function confidenceLabel(confidence: number): string {
  if (confidence >= props.confidenceThreshold) return t('ocr.confidence.high')
  if (confidence >= 0.6) return t('ocr.confidence.medium')
  return t('ocr.confidence.low')
}

// ---------------------------------------------------------------------------
// File handling
// ---------------------------------------------------------------------------
function handleDrop(event: DragEvent) {
  isDragging.value = false
  const files = event.dataTransfer?.files
  if (files?.length) processFile(files[0])
}

function handleFileSelect(event: Event) {
  const input = event.target as HTMLInputElement
  if (input.files?.length) processFile(input.files[0])
}

async function processFile(file: File) {
  state.value = 'uploading'
  uploadProgress.value = 0

  try {
    // Step 1: upload the file to the document hub.
    const fileId = await uploadFile(file)
    uploadProgress.value = 100

    // Step 2: submit OCR job (sync for small files ≤5 MB).
    state.value = 'extracting'
    const result = await submitOCR(fileId, file.size < 5 * 1024 * 1024)

    // Step 3: parse fields.
    extractedFields.value = parseFields(result)
    state.value = 'results'
    emit('extracted', result)
  } catch {
    state.value = 'failed'
  }
}

async function uploadFile(file: File): Promise<string> {
  const api = createApiClient()
  const form = new FormData()
  form.append('file', file)

  const response = await api.post('/api/v1/documents/upload', form, {
    headers: { 'Content-Type': 'multipart/form-data' },
    onUploadProgress: (e) => {
      if (e.total) uploadProgress.value = Math.round((e.loaded * 90) / e.total)
    },
  })

  const data = handleApiResponse<{ id: string }>(response)
  return data.id
}

async function submitOCR(fileId: string, sync: boolean): Promise<OCRResult> {
  const api = createApiClient()
  const response = await api.post('/api/v1/ocr/jobs', {
    file_id: fileId,
    document_type: props.documentType,
    language: props.language,
    sync,
  })
  const data = handleApiResponse<{ result?: OCRResult } & OCRResult>(response)
  // Sync path returns the result directly; async path returns a job (poll not implemented yet).
  return (data as { result?: OCRResult }).result ?? data
}

function parseFields(result: OCRResult): ExtractedFieldEntry[] {
  return Object.entries(result.fields ?? {})
    .filter(([name]) => !name.startsWith('_'))
    .map(([name, field]) => ({
      name,
      label: t(`ocr.fields.${props.documentType}.${name}`, name),
      value: field.value,
      confidence: field.confidence ?? 1,
    }))
    .sort((a, b) => b.confidence - a.confidence)
}

// ---------------------------------------------------------------------------
// Actions
// ---------------------------------------------------------------------------
function applyToForm() {
  for (const field of extractedFields.value) {
    emit('field-accepted', field.name)
  }
}

function resetToEmpty() {
  state.value = 'empty'
  extractedFields.value = []
  uploadProgress.value = 0
  if (fileInput.value) fileInput.value.value = ''
}
</script>
