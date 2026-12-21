<template>
  <div class="space-y-4">
    <!-- Scan upload first — OCR can pre-fill the bank + number fields below -->
    <div>
      <label class="block text-sm font-medium leading-6 text-gray-900">
        {{ t('payments.cheque.scan') }}
      </label>
      <p class="text-xs text-gray-500 mt-0.5">{{ t('payments.cheque.scanHelp') }}</p>

      <div
        v-if="scanState === 'empty'"
        class="mt-1 border-2 border-dashed border-gray-300 rounded-lg p-4 text-center transition-colors hover:border-indigo-400 focus-within:border-indigo-500"
        :class="{ 'border-indigo-400 bg-indigo-50': isDraggingFile }"
        @dragover.prevent="isDraggingFile = true"
        @dragleave.prevent="isDraggingFile = false"
        @drop.prevent="handleFileDrop"
      >
        <input :id="scanInputId" ref="scanFileInput" type="file" accept="image/*,application/pdf" class="sr-only" :aria-label="t('payments.cheque.scan')" @change="handleFileSelect" />
        <label :for="scanInputId" class="flex flex-col items-center gap-1.5 cursor-pointer">
          <svg class="h-7 w-7 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor" aria-hidden="true">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M3 16.5v2.25A2.25 2.25 0 005.25 21h13.5A2.25 2.25 0 0021 18.75V16.5m-13.5-9L12 3m0 0l4.5 4.5M12 3v13.5" />
          </svg>
          <span class="text-sm text-gray-600"><span class="text-indigo-600 underline font-medium">{{ t('common.browse') || 'Parcourir' }}</span> {{ t('common.orDrop') || 'ou glisser-déposer' }}</span>
          <span class="text-xs text-gray-400">PNG, JPG, PDF</span>
        </label>
      </div>

      <div v-else-if="scanState === 'uploading'" class="mt-1 rounded-lg border border-gray-200 p-4 space-y-2" aria-live="polite">
        <p class="text-sm text-gray-700 font-medium">{{ t('payments.cheque.scanUploading') }}</p>
        <div class="w-full bg-gray-200 rounded-full h-2"><div class="bg-indigo-500 h-2 rounded-full transition-all" :style="{ width: uploadProgress + '%' }" /></div>
      </div>

      <div v-else-if="scanState === 'extracting'" class="mt-1 rounded-lg border border-gray-200 p-4 space-y-3" aria-live="polite">
        <div class="flex items-center gap-2">
          <svg class="h-4 w-4 animate-spin text-indigo-600" fill="none" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" /><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" /></svg>
          <p class="text-sm text-gray-700 font-medium">{{ t('payments.cheque.ocrProcessing') }}</p>
        </div>
      </div>

      <div v-else-if="scanState === 'done'" class="mt-1 rounded-lg border border-gray-200 p-3" aria-live="polite">
        <div class="flex items-center justify-between gap-2">
          <span class="text-sm text-gray-700 truncate">{{ uploadedFileName }}</span>
          <div class="flex items-center gap-2 shrink-0">
            <span v-if="ocrSuccess" class="inline-flex items-center gap-1 text-xs text-green-700 bg-green-50 px-2 py-0.5 rounded-full">&#10003; {{ t('payments.cheque.ocrSuccess') }}</span>
            <span v-else class="inline-flex items-center gap-1 text-xs text-amber-700 bg-amber-50 px-2 py-0.5 rounded-full">&#9888; {{ t('payments.cheque.ocrFailed') }}</span>
            <button type="button" class="text-xs text-gray-400 hover:text-gray-600" @click="resetScan">
              <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" /></svg>
            </button>
          </div>
        </div>
      </div>

      <div v-else-if="scanState === 'failed'" class="mt-1 rounded-lg border border-red-200 bg-red-50 p-3" aria-live="assertive">
        <p class="text-sm text-red-700">{{ t('payments.cheque.ocrFailed') }}</p>
        <button type="button" class="mt-1 text-xs text-red-600 underline" @click="resetScan">{{ t('ocr.uploader.tryAgain') || 'Réessayer' }}</button>
      </div>
    </div>

    <!-- Bank + Cheque Number fields -->
    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
      <!-- ---------------------------------------------------------------- -->
      <!-- Bank dropdown                                                     -->
      <!-- ---------------------------------------------------------------- -->
      <div class="sm:col-span-2 md:col-span-1">
        <label for="cheque-bank" class="block text-sm font-medium leading-6 text-gray-900">
          {{ t('payments.cheque.bank') }} <span class="text-red-500" aria-hidden="true">*</span>
        </label>

        <div class="mt-1">
          <!-- Native select — same pattern as payment method dropdown -->
          <select
            id="cheque-bank"
            :value="localBank"
            class="block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-indigo-600 sm:text-sm sm:leading-6"
            @change="onBankChange($event)"
          >
            <option value="" disabled>{{ banksLoading ? t('common.loading') : t('payments.cheque.bankPlaceholder') }}</option>
            <option v-for="bank in banks" :key="bank.id" :value="bank.short_name">
              {{ bank.short_name }} — {{ bank.full_name }}
            </option>
            <option value="__other__">{{ t('payments.cheque.bankOther') }}</option>
          </select>

          <!-- Free-text input when "Other" is selected -->
          <input
            v-if="useOtherBank"
            v-model="otherBankName"
            type="text"
            class="mt-2 block w-full rounded-md border-0 py-1.5 pl-3 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-indigo-600 sm:text-sm sm:leading-6"
            :placeholder="t('payments.cheque.bankOtherPlaceholder')"
            @input="emitField('cheque_bank', otherBankName)"
          />
        </div>

        <!-- OCR confidence for bank -->
        <div v-if="bankConfidence !== null" class="mt-1 flex items-center gap-1">
          <template v-if="bankConfidence > 0.9">
            <span class="text-green-500 text-xs" aria-label="t('payments.cheque.ocrConfidence.high')">&#10003;</span>
            <span class="text-xs text-green-600">{{ t('payments.cheque.ocrConfidence.high') }}</span>
          </template>
          <template v-else-if="bankConfidence > 0.6">
            <span class="text-amber-500 text-xs" aria-label="t('payments.cheque.ocrConfidence.medium')">&#9888;</span>
            <span class="text-xs text-amber-600">{{ t('payments.cheque.ocrConfidence.medium') }}</span>
          </template>
          <template v-else>
            <span class="text-red-500 text-xs" aria-label="t('payments.cheque.ocrConfidence.low')">&#10007;</span>
            <span class="text-xs text-red-600">{{ t('payments.cheque.ocrConfidence.low') }}</span>
          </template>
        </div>

        <!-- "Other bank" free-text input -->
        <div v-if="useOtherBank" class="mt-2">
          <input
            v-model="otherBankName"
            type="text"
            class="block w-full rounded-md border-0 py-1.5 pl-3 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6"
            :placeholder="t('payments.cheque.bankOtherPlaceholder')"
            @input="emitOtherBank"
          />
        </div>
      </div>

      <!-- ---------------------------------------------------------------- -->
      <!-- Cheque number                                                     -->
      <!-- ---------------------------------------------------------------- -->
      <div>
        <label for="cheque-number" class="block text-sm font-medium leading-6 text-gray-900">
          {{ t('payments.cheque.number') }} <span class="text-red-500" aria-hidden="true">*</span>
        </label>
        <div class="relative mt-1">
          <input
            id="cheque-number"
            :value="localNumberValue"
            type="text"
            class="block w-full rounded-md border-0 py-1.5 pl-3 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6"
            :placeholder="t('payments.cheque.numberPlaceholder')"
            @input="(e) => emitField('cheque_number', (e.target as HTMLInputElement).value)"
          />
          <!-- OCR confidence for cheque number -->
          <div v-if="numberConfidence !== null" class="absolute inset-y-0 right-0 flex items-center pr-3 pointer-events-none">
            <span v-if="numberConfidence > 0.9" class="text-green-500 text-xs" :title="t('payments.cheque.ocrConfidence.high')">&#10003;</span>
            <span v-else-if="numberConfidence > 0.6" class="text-amber-500 text-xs" :title="t('payments.cheque.ocrConfidence.medium')">&#9888;</span>
            <span v-else class="text-red-500 text-xs" :title="t('payments.cheque.ocrConfidence.low')">&#10007;</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { matchesSearch } from '@/utils/searchKey'
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { bankCatalogApi, type BankCatalogEntry } from '@/services/bankCatalogApi'
import { createApiClient, handleApiResponse } from '@/services/apiClient'

// ---------------------------------------------------------------------------
// Types
// ---------------------------------------------------------------------------
export interface ChequeFields {
  cheque_bank: string
  cheque_number: string
  cheque_scan_id?: string
}

type ScanState = 'empty' | 'uploading' | 'extracting' | 'done' | 'failed'

// ---------------------------------------------------------------------------
// Props & emits
// ---------------------------------------------------------------------------
const props = defineProps<{
  modelValue: ChequeFields
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: ChequeFields): void
  (e: 'ocr-amount', amount: number): void
}>()

// ---------------------------------------------------------------------------
// i18n
// ---------------------------------------------------------------------------
const { t, locale } = useI18n()

// ---------------------------------------------------------------------------
// Bank catalog state
// ---------------------------------------------------------------------------
const banks = ref<BankCatalogEntry[]>([])
const banksLoading = ref(false)
const useOtherBank = ref(false)
const otherBankName = ref('')

// Local state for both fields — avoids parent v-model reactivity issues.
// These are the source of truth for display; emitField syncs to parent.
const localBankValue = ref(props.modelValue.cheque_bank || '')
const localNumberValue = ref(props.modelValue.cheque_number || '')
const localScanId = ref(props.modelValue.cheque_scan_id || '')

const localBank = computed(() => {
  if (useOtherBank.value) return '__other__'
  return localBankValue.value
})

function onBankChange(event: Event) {
  const value = (event.target as HTMLSelectElement).value
  if (value === '__other__') {
    useOtherBank.value = true
    otherBankName.value = ''
    emitField('cheque_bank', '')
  } else {
    useOtherBank.value = false
    otherBankName.value = ''
    emitField('cheque_bank', value)
  }
}

// ---------------------------------------------------------------------------
// OCR confidence indicators
// ---------------------------------------------------------------------------
const bankConfidence = ref<number | null>(null)
const numberConfidence = ref<number | null>(null)

// ---------------------------------------------------------------------------
// Scan upload state
// ---------------------------------------------------------------------------
const scanState = ref<ScanState>('empty')
const isDraggingFile = ref(false)
const uploadProgress = ref(0)
const uploadedFileName = ref('')
const ocrSuccess = ref(false)
const scanFileInput = ref<HTMLInputElement | null>(null)
const scanInputId = `cheque-scan-${Math.random().toString(36).slice(2, 9)}`

// ---------------------------------------------------------------------------
// Lifecycle
// ---------------------------------------------------------------------------
onMounted(async () => {
  banksLoading.value = true
  try {
    banks.value = await bankCatalogApi.listBanks()
  } catch {
    // Silently fail — user can still type manually via "Other"
  } finally {
    banksLoading.value = false
  }
})

// ---------------------------------------------------------------------------
// (Bank selection is now handled by native <select> — no custom dropdown helpers needed)

// ---------------------------------------------------------------------------
// Emit helpers
// ---------------------------------------------------------------------------
function emitField(field: keyof ChequeFields, value: string) {
  // Update local state immediately
  if (field === 'cheque_bank') localBankValue.value = value
  if (field === 'cheque_number') localNumberValue.value = value
  if (field === 'cheque_scan_id') localScanId.value = value
  // Always emit from local state — props may be stale when multiple
  // emitField calls fire in sequence (e.g., OCR pre-fills bank + number + scan_id)
  emit('update:modelValue', {
    cheque_bank: localBankValue.value,
    cheque_number: localNumberValue.value,
    cheque_scan_id: localScanId.value || undefined,
  })
}

// ---------------------------------------------------------------------------
// File upload & OCR
// ---------------------------------------------------------------------------
function handleFileDrop(event: DragEvent) {
  isDraggingFile.value = false
  const files = event.dataTransfer?.files
  if (files?.length) processFile(files[0])
}

function handleFileSelect(event: Event) {
  const input = event.target as HTMLInputElement
  if (input.files?.length) processFile(input.files[0])
}

async function processFile(file: File) {
  uploadedFileName.value = file.name
  scanState.value = 'uploading'
  uploadProgress.value = 0
  ocrSuccess.value = false

  try {
    // Step 1: upload to /api/v1/files
    const fileId = await uploadFile(file)
    uploadProgress.value = 100

    if (!fileId) {
      throw new Error('File upload returned no ID')
    }

    // Emit scan id immediately so the parent has the file reference
    emitField('cheque_scan_id', fileId)

    // Step 2: OCR extraction
    scanState.value = 'extracting'
    await runOCR(fileId)

    scanState.value = 'done'
  } catch (err: any) {
    console.error('Cheque scan/OCR failed:', err?.message || err, err?.response?.data || '')
    scanState.value = 'failed'
  }
}

async function uploadFile(file: File): Promise<string> {
  const api = createApiClient()
  const form = new FormData()
  form.append('file', file)

  const response = await api.post('/files', form, {
    headers: { 'Content-Type': 'multipart/form-data' },
    onUploadProgress: (e) => {
      if (e.total) uploadProgress.value = Math.round((e.loaded * 90) / e.total)
    },
  })

  const data = handleApiResponse<any>(response)
  // Upload response wraps the file under data.file.id
  return data?.file?.id ?? data?.id ?? data?.file_id
}

async function runOCR(fileId: string): Promise<void> {
  const api = createApiClient()

  try {
    const response = await api.post('/ocr/extract', {
      file_id: fileId,
      document_type: 'check',
      language: locale.value === 'fr' ? 'fr' : 'en',
    })

    const data = handleApiResponse<any>(response)
    const fields: Record<string, { value: unknown; confidence: number }> = data?.fields ?? {}

    // Pre-fill bank
    const bankField = fields['cheque_bank'] ?? fields['bank_name']
    if (bankField?.value && typeof bankField.value === 'string') {
      bankConfidence.value = bankField.confidence ?? null
      const matchedBank = banks.value.find(
        (b) =>
          b.short_name.toLowerCase() === (bankField.value as string).toLowerCase() ||
          matchesSearch(b.full_name, bankField.value as string)
      )
      if (matchedBank) {
        useOtherBank.value = false
        emitField('cheque_bank', matchedBank.short_name)
      } else {
        useOtherBank.value = true
        otherBankName.value = bankField.value as string
        emitField('cheque_bank', bankField.value as string)
      }
    }

    // Pre-fill cheque number
    const numberField = fields['cheque_number']
    if (numberField?.value !== undefined && numberField.value !== null) {
      numberConfidence.value = numberField.confidence ?? null
      emitField('cheque_number', String(numberField.value))
    }

    // Note: amount extraction is available in the OCR response (fields.amount_numeric)
    // but not auto-filled yet — the accuracy is not reliable enough for automated changes.
    // Focus on bank name and cheque number pre-fill only.

    ocrSuccess.value = !!(bankField || numberField)
  } catch {
    // OCR failure is non-fatal — the scan is still uploaded, user fills manually
    ocrSuccess.value = false
  }
}

function resetScan() {
  scanState.value = 'empty'
  uploadedFileName.value = ''
  ocrSuccess.value = false
  uploadProgress.value = 0
  bankConfidence.value = null
  numberConfidence.value = null
  if (scanFileInput.value) scanFileInput.value.value = ''
  emit('update:modelValue', { ...props.modelValue, cheque_scan_id: undefined })
}
</script>
