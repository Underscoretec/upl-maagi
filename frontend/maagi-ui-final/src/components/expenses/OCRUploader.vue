<script setup lang="ts">
/**
 * OCRUploader — generic receipt / document OCR dropzone.
 *
 * Port of the maagi-ui POC component, rewritten for maagi-ui-final conventions:
 *   • i18next-vue + design tokens (no heroicons, no `vue-i18n`).
 *   • Raw HTML + lucide icons, same "token button" class vocabulary as the
 *     rest of the expenses module (see ExpenseCreatePage.vue).
 *   • Visibility-gated via `useOcrFeatureFlag()` (runtime probe of
 *     `/api/v1/ocr/cache`) — callers should wrap this with
 *     `v-if="isOcrEnabled"`; the component itself stays dumb.
 *
 * Flow:
 *   1. User drops / picks a file.
 *   2. We POST /api/v1/files (multipart) → file_id.
 *   3. We POST /api/v1/ocr/extract (sync) → fields.
 *   4. We surface fields with confidence chips. User clicks Apply → emits.
 *
 * Quiet-fallback contract:
 *   If the backend answers 404 `feature_disabled` mid-flow, we emit
 *   `feature-disabled` and the parent should hide the component. No toast.
 */
import { ref, computed } from 'vue'
import { useTranslation } from 'i18next-vue'
import {
  UploadCloud,
  Loader2,
  CheckCircle2,
  AlertCircle,
  XCircle,
  RotateCcw,
  FileUp,
  Check,
  X,
} from 'lucide-vue-next'

import { ocrApi, OcrFeatureDisabledError, OcrServiceUnavailableError, type OcrField } from '@/services/ocrApi'
import { markOcrUnavailable } from '@/composables/useOcrFeatureFlag'

// ---------- Props & emits ----------
const props = withDefaults(
  defineProps<{
    documentType: string
    language?: 'fr' | 'en'
    confidenceThreshold?: number
  }>(),
  {
    language: 'fr',
    confidenceThreshold: 0.85,
  },
)

const emit = defineEmits<{
  (e: 'extracted', fields: OcrField[], raw: Record<string, unknown>): void
  (e: 'apply', fields: OcrField[]): void
  (e: 'feature-disabled'): void
  (e: 'file-uploaded', fileId: string): void
}>()

const { t } = useTranslation()

// ---------- State ----------
type UploadState = 'empty' | 'uploading' | 'extracting' | 'results' | 'failed'

const state = ref<UploadState>('empty')
const isDragging = ref(false)
const uploadProgress = ref(0)
const lastFileId = ref<string | null>(null)
const extractedFields = ref<OcrField[]>([])
const rawFields = ref<Record<string, unknown>>({})
const providerName = ref('')
const errorMessage = ref<string | null>(null)

// Per-field accept/reject. Users can dismiss noisy fields before applying —
// anything below the medium-confidence cutoff (0.6) starts rejected so a
// sloppy OCR pass never silently overwrites good manual input.
const rejectedFields = ref<Set<string>>(new Set())

function isRejected(name: string): boolean {
  return rejectedFields.value.has(name)
}
function toggleField(name: string) {
  const next = new Set(rejectedFields.value)
  if (next.has(name)) next.delete(name)
  else next.add(name)
  rejectedFields.value = next
}
function rejectAllLowConfidence() {
  const next = new Set(rejectedFields.value)
  for (const f of extractedFields.value) {
    if (f.confidence < props.confidenceThreshold) next.add(f.name)
  }
  rejectedFields.value = next
}

const fileInput = ref<HTMLInputElement | null>(null)
const inputId = `ocr-input-${Math.random().toString(36).slice(2, 9)}`
const acceptedTypes = 'image/jpeg,image/png,image/webp,application/pdf'

// ---------- i18n helpers ----------
const documentTypeLabel = computed(() =>
  t(`ocr.documentTypes.${props.documentType}`, props.documentType),
)

// i18next uses `{{var}}` for interpolation. When those placeholders live
// inside a Vue `{{ ... }}` template mustache the compiler crashes with
// "Unterminated string constant". Precompute the result in script setup so
// the template only sees a plain string.
const inputAriaLabel = computed(() =>
  t('ocr.uploader.inputLabel', 'Upload {{type}} file', { type: documentTypeLabel.value }),
)
const providerLabel = computed(() =>
  t('ocr.results.provider', 'via {{name}}', { name: providerName.value }),
)

const hasLowConfidenceFields = computed(() =>
  extractedFields.value.some((f) => f.confidence < props.confidenceThreshold),
)

const acceptedFields = computed(() =>
  extractedFields.value.filter((f) => !rejectedFields.value.has(f.name)),
)
const rejectedCount = computed(() => rejectedFields.value.size)
// Precompute to avoid i18next {{var}} vs Vue {{ }} interpolation clashes in template.
const skippedCountLabel = computed(() =>
  t('ocr.results.skippedCount', '{{count}} skipped', { count: rejectedCount.value }),
)

function fieldLabel(name: string): string {
  return t(`ocr.fields.${props.documentType}.${name}`, name.replace(/_/g, ' '))
}

function confidenceBadgeClass(confidence: number): string {
  if (confidence >= props.confidenceThreshold) {
    return 'bg-emerald-500/10 text-emerald-700 dark:text-emerald-400'
  }
  if (confidence >= 0.6) {
    return 'bg-amber-500/10 text-amber-700 dark:text-amber-400'
  }
  return 'bg-destructive/10 text-destructive'
}

function confidenceLabel(confidence: number): string {
  if (confidence >= props.confidenceThreshold) return t('ocr.confidence.high', 'High confidence')
  if (confidence >= 0.6) return t('ocr.confidence.medium', 'Medium confidence')
  return t('ocr.confidence.low', 'Low confidence')
}

function formatValue(v: unknown): string {
  if (v == null) return '—'
  if (typeof v === 'number') return String(v)
  if (typeof v === 'string') return v
  try {
    return JSON.stringify(v)
  } catch {
    return String(v)
  }
}

// ---------- File handling ----------
function handleDrop(event: DragEvent) {
  isDragging.value = false
  const file = event.dataTransfer?.files?.[0]
  if (file) void processFile(file)
}

function handleFileSelect(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (file) void processFile(file)
}

async function processFile(file: File) {
  state.value = 'uploading'
  uploadProgress.value = 0
  errorMessage.value = null
  extractedFields.value = []
  rawFields.value = {}

  try {
    const fileId = await ocrApi.uploadFile(file, {
      category: 'receipt',
      onProgress: (pct) => {
        uploadProgress.value = Math.min(90, pct)
      },
    })
    uploadProgress.value = 100
    lastFileId.value = fileId
    emit('file-uploaded', fileId)

    state.value = 'extracting'
    const result = await ocrApi.extractSync(fileId, props.documentType, props.language)

    rawFields.value = result.fields ?? {}
    extractedFields.value = ocrApi.parseOcrFields(result.fields)
    providerName.value = result.provider ?? 'OCR'

    // Default: pre-reject low-confidence fields so Apply doesn't clobber
    // carefully-typed manual entries. Users can opt each one back in.
    rejectedFields.value = new Set(
      extractedFields.value
        .filter((f) => f.confidence < 0.6)
        .map((f) => f.name),
    )

    if (extractedFields.value.length === 0) {
      state.value = 'failed'
      errorMessage.value = t('ocr.uploader.noFields', 'No fields could be extracted from this file.')
      return
    }

    state.value = 'results'
    emit('extracted', extractedFields.value, rawFields.value)
  } catch (err) {
    if (err instanceof OcrFeatureDisabledError) {
      emit('feature-disabled')
      resetToEmpty()
      return
    }
    if (err instanceof OcrServiceUnavailableError) {
      // Mark OCR off for the session so the parent's `v-if="isOcrEnabled"`
      // flips and we don't re-attempt extraction on the next upload. The
      // file itself already uploaded successfully (lastFileId is set), so
      // emit `feature-disabled` to keep the parent's UX consistent with a
      // backend-disabled scenario — the upload is preserved via the
      // earlier `file-uploaded` emit.
      markOcrUnavailable()
      emit('feature-disabled')
      resetToEmpty()
      return
    }
    const msg = err instanceof Error ? err.message : String(err)
    errorMessage.value = msg
    state.value = 'failed'
  }
}

function applyToForm() {
  emit('apply', acceptedFields.value)
}

function resetToEmpty() {
  state.value = 'empty'
  extractedFields.value = []
  rawFields.value = {}
  rejectedFields.value = new Set()
  uploadProgress.value = 0
  errorMessage.value = null
  if (fileInput.value) fileInput.value.value = ''
}

// ---------- Token-based classes ----------
const btnPrimary =
  'inline-flex items-center justify-center gap-2 rounded-lg bg-primary-700 px-3 py-1.5 text-xs font-medium text-white shadow-sm transition hover:bg-primary-700/90 active:scale-95 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60'

const btnGhost =
  'inline-flex items-center gap-1.5 rounded-md px-2.5 py-1.5 text-xs font-medium text-muted-foreground transition hover:bg-muted hover:text-foreground focus:outline-none focus:ring-2 focus:ring-ring'
</script>

<template>
  <div class="ocr-uploader space-y-2" :aria-label="t('ocr.uploader.region', 'Document OCR uploader')">
    <!-- ━━━ Empty: dropzone ━━━ -->
    <div
      v-if="state === 'empty'"
      class="relative rounded-lg border-2 border-dashed border-input bg-background px-6 py-8 text-center transition-colors hover:border-primary-700/50 focus-within:border-primary-700"
      :class="{ 'border-primary-700 bg-primary-700/5': isDragging }"
      @dragover.prevent="isDragging = true"
      @dragleave.prevent="isDragging = false"
      @drop.prevent="handleDrop"
    >
      <input
        :id="inputId"
        ref="fileInput"
        type="file"
        :accept="acceptedTypes"
        class="sr-only"
          :aria-label="inputAriaLabel"
        @change="handleFileSelect"
      />
      <label
        :for="inputId"
        class="flex cursor-pointer flex-col items-center gap-2"
      >
        <UploadCloud class="h-8 w-8 text-muted-foreground" aria-hidden="true" />
        <span class="text-sm font-medium text-foreground">
          {{ t('ocr.uploader.dropPrompt', 'Drop a file or click to scan') }}
        </span>
        <span class="text-xs text-muted-foreground">
          {{ t('ocr.uploader.hint', 'PDF, JPEG, PNG, WebP up to 32 MB') }}
        </span>
      </label>
    </div>

    <!-- ━━━ Uploading ━━━ -->
    <div
      v-else-if="state === 'uploading'"
      class="rounded-lg border border-border bg-card p-4"
      aria-live="polite"
      aria-busy="true"
    >
      <div class="flex items-center gap-2 text-sm font-medium text-foreground">
        <FileUp class="h-4 w-4 text-primary-700" />
        {{ t('ocr.uploader.uploading', 'Uploading file...') }}
      </div>
      <div
        class="mt-2 h-1.5 w-full overflow-hidden rounded-full bg-muted"
        role="progressbar"
        :aria-valuenow="uploadProgress"
        aria-valuemin="0"
        aria-valuemax="100"
      >
        <div
          class="h-full bg-primary-700 transition-all"
          :style="{ width: uploadProgress + '%' }"
        />
      </div>
    </div>

    <!-- ━━━ Extracting ━━━ -->
    <div
      v-else-if="state === 'extracting'"
      class="rounded-lg border border-border bg-card p-4 space-y-3"
      aria-live="polite"
      aria-busy="true"
    >
      <div class="flex items-center gap-2 text-sm font-medium text-foreground">
        <Loader2 class="h-4 w-4 animate-spin text-primary-700" />
        {{ t('ocr.uploader.extracting', 'Reading document...') }}
      </div>
      <div class="space-y-2" aria-hidden="true">
        <div v-for="i in 3" :key="i" class="h-3 rounded bg-muted animate-pulse" :style="{ width: 85 - i * 10 + '%' }" />
      </div>
    </div>

    <!-- ━━━ Results ━━━ -->
    <div
      v-else-if="state === 'results' && extractedFields.length > 0"
      class="overflow-hidden rounded-lg border border-border bg-card"
      aria-live="polite"
    >
      <div class="flex items-center justify-between border-b border-border bg-muted/40 px-4 py-2">
        <div class="flex items-center gap-2 text-sm font-semibold text-foreground">
          <CheckCircle2 class="h-4 w-4 text-emerald-600" />
          {{ t('ocr.results.title', 'Extracted fields') }}
        </div>
        <span v-if="providerName" class="text-xs text-muted-foreground">
          {{ providerLabel }}
        </span>
      </div>

      <ul class="divide-y divide-border" role="list">
        <li
          v-for="field in extractedFields"
          :key="field.name"
          class="flex items-center justify-between gap-3 px-4 py-2.5 transition"
          :class="{ 'opacity-50': isRejected(field.name) }"
        >
          <span
            class="w-32 shrink-0 truncate text-xs font-medium text-muted-foreground"
            :class="{ 'line-through': isRejected(field.name) }"
          >
            {{ fieldLabel(field.name) }}
          </span>
          <span
            class="flex-1 truncate text-sm text-foreground"
            :class="{ 'line-through': isRejected(field.name) }"
            :title="formatValue(field.value)"
          >
            {{ formatValue(field.value) }}
          </span>
          <span
            :class="[
              'inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-medium whitespace-nowrap',
              confidenceBadgeClass(field.confidence),
            ]"
            :title="confidenceLabel(field.confidence)"
          >
            {{ Math.round(field.confidence * 100) }}%
          </span>
          <button
            type="button"
            class="inline-flex h-7 w-7 items-center justify-center rounded-md border border-border text-muted-foreground transition hover:bg-muted focus:outline-none focus:ring-2 focus:ring-ring"
            :class="isRejected(field.name)
              ? 'border-emerald-200 text-emerald-700 hover:bg-emerald-500/10'
              : 'border-destructive/30 text-destructive hover:bg-destructive/10'"
            :aria-pressed="isRejected(field.name)"
            :title="isRejected(field.name)
              ? t('ocr.results.includeField', 'Include this field')
              : t('ocr.results.excludeField', 'Skip this field')"
            @click="toggleField(field.name)"
          >
            <Check v-if="isRejected(field.name)" class="h-3.5 w-3.5" />
            <X v-else class="h-3.5 w-3.5" />
          </button>
        </li>
      </ul>

      <div
        v-if="hasLowConfidenceFields"
        class="flex items-start justify-between gap-2 border-t border-amber-200 bg-amber-50 px-4 py-2 text-xs text-amber-800 dark:border-amber-900 dark:bg-amber-950/30 dark:text-amber-300"
        role="alert"
      >
        <div class="flex items-start gap-2">
          <AlertCircle class="mt-0.5 h-3.5 w-3.5 shrink-0" aria-hidden="true" />
          <span>
            {{ t('ocr.results.lowConfidenceHint', 'Some fields have low confidence — please double-check before submitting.') }}
          </span>
        </div>
        <button
          type="button"
          class="shrink-0 rounded-md border border-amber-300 bg-amber-100/60 px-2 py-0.5 text-[11px] font-medium text-amber-900 transition hover:bg-amber-100 dark:border-amber-800 dark:bg-amber-900/40 dark:text-amber-200"
          @click="rejectAllLowConfidence"
        >
          {{ t('ocr.results.skipLowConfidence', 'Skip low-confidence fields') }}
        </button>
      </div>

      <div class="flex items-center justify-between gap-2 border-t border-border bg-muted/40 px-4 py-2">
        <p class="text-xs text-muted-foreground">
          <span v-if="rejectedCount > 0">{{ skippedCountLabel }}</span>
          <span v-else>
            {{ t('ocr.results.allSelected', 'All fields will be applied') }}
          </span>
        </p>
        <div class="flex items-center gap-2">
          <button type="button" :class="btnGhost" @click="resetToEmpty">
            <XCircle class="h-3.5 w-3.5" />
            {{ t('ocr.results.discard', 'Discard') }}
          </button>
          <button
            type="button"
            :class="btnPrimary"
            :disabled="acceptedFields.length === 0"
            @click="applyToForm"
          >
            <CheckCircle2 class="h-3.5 w-3.5" />
            {{ t('ocr.results.apply', 'Apply to form') }}
          </button>
        </div>
      </div>
    </div>

    <!-- ━━━ Failed ━━━ -->
    <div
      v-else-if="state === 'failed'"
      class="rounded-lg border border-destructive/30 bg-destructive/5 p-4 space-y-2"
      aria-live="assertive"
    >
      <div class="flex items-center gap-2 text-sm text-destructive">
        <XCircle class="h-4 w-4 shrink-0" />
        <span>
          {{ errorMessage ?? t('ocr.uploader.failed', 'OCR failed. You can still enter fields manually.') }}
        </span>
      </div>
      <button type="button" :class="btnGhost" @click="resetToEmpty">
        <RotateCcw class="h-3.5 w-3.5" />
        {{ t('ocr.uploader.tryAgain', 'Try another file') }}
      </button>
    </div>
  </div>
</template>
