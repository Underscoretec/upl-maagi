<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useTranslation } from 'i18next-vue'
import { Upload, Loader2, Check, X } from 'lucide-vue-next'
import { ocrApi, OcrFeatureDisabledError, OcrServiceUnavailableError } from '@/services/ocrApi'
import { useOcrFeatureFlag } from '@/composables/useOcrFeatureFlag'
import { bankApi, type BankCatalogEntry } from '@/services/bankApi'
import SearchableSelect from '@/components/ui/SearchableSelect.vue'

/**
 * Cheque-specific payment fields. Mirrors the OG POC's `ChequePaymentFields`:
 *
 *   - `cheque_bank`    — name of the issuing bank (free-text)
 *   - `cheque_number`  — the cheque's number
 *   - `cheque_scan_id` — uploaded file id of the cheque image (optional)
 *
 * When the OCR feature flag is on, picking a cheque image runs synchronous
 * extraction against the generic `/ocr/extract` endpoint and auto-fills bank
 * and number on the model. The user can always override the auto-filled
 * values manually. If OCR is off / fails, upload still works and just
 * stores the file id without auto-fill.
 */

interface ChequeFields {
  cheque_bank: string
  cheque_number: string
  cheque_scan_id?: string
}

const props = defineProps<{
  modelValue: ChequeFields
}>()

// Local-state mirrors of the v-model fields. We update these synchronously
// inside `update()` and always emit FROM them — `props.modelValue` is the
// previous-render snapshot and goes stale the instant the parent receives an
// emit but Vue hasn't pushed the new props down yet. Without this, a batch
// of OCR emits in the same tick (scan_id → number → bank) reads stale props
// each time and the last emit wins, clobbering earlier fields. This pattern
// mirrors the PoC's `emitField` (see ChequePaymentFields.vue PoC comment:
// "Always emit from local state — props may be stale when multiple emitField
// calls fire in sequence").
const localBank = ref(props.modelValue.cheque_bank || '')
const localNumber = ref(props.modelValue.cheque_number || '')
const localScanId = ref<string | undefined>(props.modelValue.cheque_scan_id)

// Keep local mirrors in sync when the parent mutates the v-model externally
// (e.g. resetting fields on modal open, switching to a new payment).
watch(
  () => props.modelValue,
  (v) => {
    localBank.value = v.cheque_bank || ''
    localNumber.value = v.cheque_number || ''
    localScanId.value = v.cheque_scan_id
  },
  { deep: true },
)

/**
 * OCR-extracted payload emitted to the parent. We split this from the cheque
 * fields v-model because the parent owns adjacent inputs (amount, date, notes)
 * that should also auto-fill from a successful scan.
 */
export interface ChequeOcrPayload {
  amount?: number
  currency?: string
  date?: string
  payer?: string
  payee?: string
}

const emit = defineEmits<{
  (e: 'update:modelValue', value: ChequeFields): void
  (e: 'ocr-extracted', value: ChequeOcrPayload): void
}>()

const { t } = useTranslation()
const { isEnabled: isOcrEnabled, markUnavailable: markOcrUnavailable } = useOcrFeatureFlag()

const fileInput = ref<HTMLInputElement | null>(null)
const isExtracting = ref(false)
const extractedFromOcr = ref(false)
const ocrError = ref<string | null>(null)

// Scan upload state machine — empty | uploading | extracting | done | failed.
// Mirrors the PoC for a clearer signal of where in the flow we are.
type ScanState = 'empty' | 'uploading' | 'extracting' | 'done' | 'failed'
const scanState = ref<ScanState>('empty')
const uploadProgress = ref(0)
const uploadedFileName = ref('')
const isDraggingFile = ref(false)

// "Other bank" mode — when the OCR'd bank or user's bank isn't in the catalog
// we still accept it as free text. Mirrors the PoC pattern (a `__other__`
// option in the dropdown that swaps the field for a text input).
const useOtherBank = ref(false)
const otherBankName = ref('')

// Per-field OCR confidence (0–1). Surfaced as ✓ / ⚠ / ✗ next to the field.
const bankConfidence = ref<number | null>(null)
const numberConfidence = ref<number | null>(null)
const OTHER_BANK_VALUE = '__other__'

// Bank dropdown — populated from /banks?country=CI on mount. Falls back to
// a free-text input if the catalog endpoint fails so cheques can still be
// recorded. Country is hardcoded to CI for now (matches the PoC); a future
// enhancement would read the tenant's localization/country setting.
const banks = ref<BankCatalogEntry[]>([])
const banksLoaded = ref(false)
const bankApiAvailable = ref(true)
const bankOptions = computed(() => {
  const opts = banks.value.map((b) => ({
    value: b.short_name || b.full_name,
    label: b.short_name ? `${b.short_name} — ${b.full_name}` : b.full_name,
    description: b.swift_code || '',
  }))
  // Trailing "Other" entry so users can type a bank not in the catalog
  // without losing the dropdown affordance (PoC parity).
  opts.push({
    value: OTHER_BANK_VALUE,
    label: t('features.payments.cheque.bankOther', 'Other (type manually)'),
    description: '',
  })
  return opts
})

/**
 * The dropdown's currently-selected value: the catalog entry's
 * `short_name||full_name`, or `__other__` when the user picked manual entry.
 */
const dropdownBankValue = computed(() =>
  useOtherBank.value ? OTHER_BANK_VALUE : props.modelValue.cheque_bank,
)

function onBankDropdownChange(value: string) {
  if (value === OTHER_BANK_VALUE) {
    useOtherBank.value = true
    otherBankName.value = ''
    update({ cheque_bank: '' })
  } else {
    useOtherBank.value = false
    otherBankName.value = ''
    update({ cheque_bank: value })
  }
  bankConfidence.value = null
}

// Promise the OCR flow can await so bank-name auto-detect doesn't race the
// `/banks?country=CI` fetch — if the catalog isn't loaded yet, matchBankToCatalog
// would return null and we'd fall into the "Other" free-text path even when
// the OCR'd name (e.g. SGBCI) is in the catalog.
let banksReadyResolve: (() => void) | null = null
const banksReady = new Promise<void>((resolve) => {
  banksReadyResolve = resolve
})

onMounted(async () => {
  // Hard safety net: even if the /banks request hangs (DNS, timeout, etc.)
  // resolve banksReady after 5s so the OCR flow can complete with a
  // free-text fallback rather than blocking the bank dropdown forever.
  const safetyTimeout = setTimeout(() => {
    if (!banksLoaded.value) {
      bankApiAvailable.value = false
      banksLoaded.value = true
      banksReadyResolve?.()
    }
  }, 5000)
  try {
    banks.value = await bankApi.listBanks('CI')
  } catch (err) {
    console.warn('Bank catalog unavailable; falling back to free-text:', err)
    bankApiAvailable.value = false
  } finally {
    clearTimeout(safetyTimeout)
    banksLoaded.value = true
    banksReadyResolve?.()
  }
})

function update(patch: Partial<ChequeFields>): void {
  // Apply to local mirrors synchronously…
  if ('cheque_bank' in patch) localBank.value = patch.cheque_bank ?? ''
  if ('cheque_number' in patch) localNumber.value = patch.cheque_number ?? ''
  if ('cheque_scan_id' in patch) localScanId.value = patch.cheque_scan_id
  // …then emit the full snapshot. Critical when multiple update() calls fire
  // in the same tick (OCR pre-fills scan_id + number + bank back-to-back) —
  // emitting `{ ...props.modelValue, ...patch }` re-reads stale props each
  // time and the last emit wins, blanking earlier fields. Emitting from
  // local state preserves every field across the tick.
  emit('update:modelValue', {
    cheque_bank: localBank.value,
    cheque_number: localNumber.value,
    cheque_scan_id: localScanId.value,
  })
}

/**
 * Map an OCR'd bank string (e.g. "BANQUE ATLANTIQUE COTE D'IVOIRE") to a
 * catalog entry's stored value (`short_name || full_name`) so the dropdown
 * actually selects an option rather than holding an unmatched free string.
 * Falls back to null when the catalog hasn't loaded or no entry matches.
 */
function matchBankToCatalog(raw: string): string | null {
  if (!banks.value.length) return null
  const norm = (s: string) => s.toLowerCase().replace(/[^a-z0-9]/g, '')
  const target = norm(raw)
  if (!target) return null
  for (const b of banks.value) {
    const stored = b.short_name || b.full_name
    if (norm(stored) === target) return stored
  }
  for (const b of banks.value) {
    const stored = b.short_name || b.full_name
    const long = norm(b.full_name)
    const shortN = b.short_name ? norm(b.short_name) : ''
    if ((long && (target.includes(long) || long.includes(target))) ||
        (shortN && (target.includes(shortN) || shortN.includes(target)))) {
      return stored
    }
  }
  return null
}

function pickFile(): void {
  fileInput.value?.click()
}

async function handleFileChange(event: Event): Promise<void> {
  const target = event.target as HTMLInputElement
  const file = target.files?.[0]
  if (!file) return
  await processFile(file)
}

function handleFileDrop(event: DragEvent): void {
  isDraggingFile.value = false
  const file = event.dataTransfer?.files?.[0]
  if (file) void processFile(file)
}

async function processFile(file: File): Promise<void> {
  uploadedFileName.value = file.name
  scanState.value = 'uploading'
  uploadProgress.value = 0
  isExtracting.value = true
  ocrError.value = null
  extractedFromOcr.value = false

  try {
    // Pseudo-progress: ocrApi.uploadFile doesn't expose progress yet, so tick
    // up to 90% over a few seconds for visual feedback. The final 10% lands
    // when the call resolves.
    let progressTimer: ReturnType<typeof setInterval> | null = setInterval(() => {
      if (uploadProgress.value < 90) uploadProgress.value += 5
    }, 120)
    let fileId: string
    try {
      fileId = await ocrApi.uploadFile(file, { category: 'cheque', entityType: 'rental_payment' })
    } finally {
      if (progressTimer) clearInterval(progressTimer)
      progressTimer = null
    }
    uploadProgress.value = 100
    scanState.value = 'extracting'
    update({ cheque_scan_id: fileId })

    // Best-effort OCR — always attempt, mirror POC behaviour. If the backend
    // has OCR off or extraction fails, the catch block degrades to a plain
    // attachment + manual entry.
    {
      try {
        const result = await ocrApi.extractSync(fileId, 'check', 'fr')
        const fields = ocrApi.parseOcrFields(result.fields)
        const patch: Partial<ChequeFields> = {}
        const ocrPayload: ChequeOcrPayload = {}

        // Explicit lookups for canonical field names FIRST (mirrors POC).
        // This avoids `account_number` (a non-cheque-specific field that the
        // OCR template emits) overwriting `cheque_number` via the fuzzy regex.
        const byName = new Map(fields.map((f) => [f.name.toLowerCase(), f]))

        // ── Cheque number ─────────────────────────────────────────────────
        // Push immediately so a slow /banks fetch can't block the number
        // from reaching the form. We've been bitten by an `await banksReady`
        // further down silently swallowing this update.
        const chequeNumberField =
          byName.get('cheque_number') ?? byName.get('check_number')
        if (!props.modelValue.cheque_number && chequeNumberField) {
          const raw = chequeNumberField.value
          const str = typeof raw === 'string' ? raw : String(raw ?? '')
          if (str.trim()) {
            patch.cheque_number = str.replace(/\s+/g, '')
            numberConfidence.value =
              typeof chequeNumberField.confidence === 'number' ? chequeNumberField.confidence : null
            update({ cheque_number: patch.cheque_number })
            extractedFromOcr.value = true
          }
        }

        // ── Bank name ──────────────────────────────────────────────────────
        const bankField =
          byName.get('cheque_bank') ?? byName.get('bank_name') ?? byName.get('bank')
        if (!props.modelValue.cheque_bank && bankField) {
          const raw = bankField.value
          const str = typeof raw === 'string' ? raw : String(raw ?? '')
          if (str.trim()) {
            // Wait for the catalog so a fast OCR response doesn't race the
            // /banks fetch and fall through to the "Other" free-text branch.
            // If the catalog hard-fails we still fall back to free-text.
            await banksReady
            const matched = matchBankToCatalog(str)
            if (matched) {
              useOtherBank.value = false
              patch.cheque_bank = matched
            } else {
              useOtherBank.value = true
              otherBankName.value = str
              patch.cheque_bank = str
            }
            bankConfidence.value =
              typeof bankField.confidence === 'number' ? bankField.confidence : null
          }
        }

        for (const f of fields) {
          const name = f.name.toLowerCase()
          const raw = f.value
          const str = typeof raw === 'string' ? raw : String(raw ?? '')
          if (!str.trim() && typeof raw !== 'number') continue

          // ---- Cheque-specific fields (model-bound) — fuzzy fallback only -
          // Only consult the fuzzy regex if the explicit canonical lookup
          // above didn't already populate the field. Skip `account_number`
          // explicitly — it's noisy junk from the cheque OCR template.
          if (name === 'account_number') continue
          if (!props.modelValue.cheque_bank && !patch.cheque_bank && /(^|_)(banque|drawer|drawee|issuer|emetteur|émetteur)(_|$)/.test(name)) {
            const matched = matchBankToCatalog(str)
            if (matched) {
              useOtherBank.value = false
              patch.cheque_bank = matched
            } else {
              useOtherBank.value = true
              otherBankName.value = str
              patch.cheque_bank = str
            }
            bankConfidence.value = typeof f.confidence === 'number' ? f.confidence : null
          } else if (!props.modelValue.cheque_number && !patch.cheque_number && /(^|_)(numero|numéro)(_|$)/.test(name)) {
            patch.cheque_number = str.replace(/\s+/g, '')
            numberConfidence.value = typeof f.confidence === 'number' ? f.confidence : null
          }

          // ---- Adjacent fields (emit upward) ------------------------------
          // Amount is deliberately NOT auto-filled from OCR: handwritten
          // amounts on cheques are too unreliable (the OCR has historically
          // confused the cheque number with the amount in figures). The
          // operator must enter the amount themselves so they verify it
          // against the cheque face. We still capture currency, date,
          // payer, and payee — those are safer signals.
          if (/(^|_)(currency|devise)(_|$)/.test(name)) {
            ocrPayload.currency = str.toUpperCase()
          } else if (/(^|_)(date|issued|emission|émission)(_|$)/.test(name)) {
            ocrPayload.date = str
          } else if (/(^|_)(payer|payeur|drawer|tireur)(_|$)/.test(name)) {
            ocrPayload.payer = str
          } else if (/(^|_)(payee|beneficiaire|bénéficiaire)(_|$)/.test(name)) {
            ocrPayload.payee = str
          }
        }

        if (Object.keys(patch).length > 0) update(patch)
        if (Object.keys(ocrPayload).length > 0) emit('ocr-extracted', ocrPayload)
        if (Object.keys(patch).length > 0 || Object.keys(ocrPayload).length > 0) {
          extractedFromOcr.value = true
        }
      } catch (err) {
        if (err instanceof OcrFeatureDisabledError) {
          // Backend says OCR is off — silent fallback, file still attached.
        } else if (err instanceof OcrServiceUnavailableError) {
          // Backend has OCR on but the worker (PaddleOCR sidecar) isn't
          // reachable. Mark unavailable for the session so subsequent
          // uploads skip the doomed extract call. Surface a clear message.
          markOcrUnavailable()
          ocrError.value = t(
            'features.payments.cheque.ocrUnavailable',
            'Auto-fill is temporarily unavailable. The cheque is attached — please enter the details manually.',
          )
        } else {
          ocrError.value = t(
            'features.payments.cheque.ocrFailed',
            'Could not auto-read the cheque. Please enter the details manually.',
          )
        }
      }
    }
    // Upload + (best-effort) extraction succeeded.
    scanState.value = 'done'
  } catch (err) {
    ocrError.value = err instanceof Error ? err.message : t('features.payments.cheque.uploadFailed', 'Upload failed')
    scanState.value = 'failed'
  } finally {
    isExtracting.value = false
    if (fileInput.value) fileInput.value.value = ''
  }
}

function removeScan(): void {
  // Removing the cheque clears the whole form — the bank + number were
  // OCR-derived from the scan, so they must reset alongside it. Otherwise the
  // operator could end up submitting bank/number values that belong to a
  // cheque they decided not to attach.
  update({ cheque_scan_id: undefined, cheque_bank: '', cheque_number: '' })
  useOtherBank.value = false
  otherBankName.value = ''
  extractedFromOcr.value = false
  bankConfidence.value = null
  numberConfidence.value = null
  scanState.value = 'empty'
  uploadedFileName.value = ''
  uploadProgress.value = 0
  ocrError.value = null
}

function retryScan(): void {
  removeScan()
  pickFile()
}
</script>

<template>
  <div class="space-y-3 p-4 rounded-lg border border-amber-200 bg-amber-50/40">
    <p class="text-[10px] font-bold text-amber-700 uppercase tracking-wider">
      {{ t('features.payments.cheque.title', 'Cheque details') }}
    </p>

    <!-- Cheque scan upload (drag-and-drop dropzone with state machine) -->
    <div>
      <input
        ref="fileInput"
        type="file"
        class="hidden"
        accept="image/*,application/pdf"
        @change="handleFileChange"
      />

      <!-- empty: dropzone -->
      <div
        v-if="scanState === 'empty'"
        class="rounded-lg border-2 border-dashed transition-colors p-4 text-center cursor-pointer"
        :class="isDraggingFile
            ? 'border-amber-500 bg-amber-100/60'
            : 'border-amber-300 bg-white hover:border-amber-400 hover:bg-amber-50'"
        role="button"
        tabindex="0"
        @click="pickFile"
        @keydown.enter.prevent="pickFile"
        @keydown.space.prevent="pickFile"
        @dragover.prevent="isDraggingFile = true"
        @dragenter.prevent="isDraggingFile = true"
        @dragleave.prevent="isDraggingFile = false"
        @drop.prevent="handleFileDrop"
      >
        <Upload class="w-5 h-5 text-amber-600 mx-auto mb-1.5" />
        <p class="text-xs font-medium text-amber-900">
          <span class="underline">{{ t('common.browse', 'Browse') }}</span>
          {{ t('common.orDrop', 'or drag and drop') }}
        </p>
        <p class="text-[11px] text-amber-700 mt-1">
          <template v-if="isOcrEnabled">
            {{ t('features.payments.cheque.ocrHint', 'Upload a photo of the cheque to auto-fill bank and number.') }}
          </template>
          <template v-else>
            {{ t('features.payments.cheque.scanHint', 'Optionally attach a photo of the cheque for the record.') }}
          </template>
        </p>
        <p class="text-[10px] text-amber-600/70 mt-1">PNG · JPG · PDF</p>
      </div>

      <!-- uploading: progress bar -->
      <div
        v-else-if="scanState === 'uploading'"
        class="rounded-lg border border-amber-200 bg-white p-3 space-y-2"
        aria-live="polite"
      >
        <div class="flex items-center gap-2 text-xs text-amber-900">
          <Loader2 class="w-3.5 h-3.5 animate-spin" />
          <span class="font-medium">{{ t('features.payments.cheque.scanUploading', 'Uploading cheque…') }}</span>
          <span class="ml-auto text-amber-700 tabular-nums">{{ uploadProgress }}%</span>
        </div>
        <div class="w-full bg-amber-100 rounded-full h-1.5 overflow-hidden">
          <div
            class="bg-amber-500 h-full rounded-full transition-all duration-150"
            :style="{ width: uploadProgress + '%' }"
          />
        </div>
      </div>

      <!-- extracting: OCR running -->
      <div
        v-else-if="scanState === 'extracting'"
        class="rounded-lg border border-amber-200 bg-white p-3 flex items-center gap-2 text-xs text-amber-900"
        aria-live="polite"
      >
        <Loader2 class="w-3.5 h-3.5 animate-spin text-amber-600" />
        <span class="font-medium">{{ t('features.payments.cheque.ocrProcessing', 'Reading cheque…') }}</span>
      </div>

      <!-- done: attached + ✓/⚠ banner -->
      <div
        v-else-if="scanState === 'done'"
        class="flex items-center justify-between gap-3 rounded-md border border-amber-200 bg-white px-3 py-2"
        aria-live="polite"
      >
        <div class="flex items-center gap-2 min-w-0">
          <Check class="w-4 h-4 text-emerald-600 shrink-0" />
          <span class="text-xs text-amber-900 truncate">
            {{ extractedFromOcr
                ? t('features.payments.cheque.extracted', 'Cheque attached — fields auto-filled below.')
                : t('features.payments.cheque.attached', 'Cheque attached.') }}
            <span v-if="uploadedFileName" class="text-amber-600 font-normal">· {{ uploadedFileName }}</span>
          </span>
        </div>
        <button
          type="button"
          class="text-amber-700 hover:text-amber-900 shrink-0"
          :aria-label="t('common.remove', 'Remove')"
          @click="removeScan"
        >
          <X class="w-4 h-4" />
        </button>
      </div>

      <!-- failed: error + retry -->
      <div
        v-else-if="scanState === 'failed'"
        class="rounded-md border border-rose-200 bg-rose-50 p-3 space-y-1.5"
        aria-live="assertive"
      >
        <p class="text-xs text-rose-700 font-medium">
          {{ ocrError || t('features.payments.cheque.uploadFailed', 'Upload failed') }}
        </p>
        <div class="flex gap-2">
          <button
            type="button"
            class="text-[11px] font-medium text-rose-700 underline hover:text-rose-900"
            @click="retryScan"
          >
            {{ t('common.retry', 'Retry') }}
          </button>
          <button
            type="button"
            class="text-[11px] font-medium text-rose-600 hover:text-rose-800"
            @click="removeScan"
          >
            {{ t('common.dismiss', 'Dismiss') }}
          </button>
        </div>
      </div>

      <!-- non-fatal extraction warning (e.g. OCR failed but file uploaded) -->
      <p v-if="scanState === 'done' && ocrError" class="text-[11px] text-amber-700 mt-1">
        {{ ocrError }}
      </p>

      <!-- Verification advisory — shown whenever OCR populated any field, so
           the operator is explicitly reminded to read the cheque face and
           confirm the auto-filled bank / number / and the amount they type
           by hand. Mirrors the PoC's "Vérification recommandée" pattern. -->
      <div
        v-if="extractedFromOcr"
        role="status"
        aria-live="polite"
        class="mt-2 rounded-md border border-amber-300 bg-amber-50 px-3 py-2 flex items-start gap-2"
      >
        <span aria-hidden="true" class="text-amber-600 mt-0.5">⚠</span>
        <div class="text-[11px] leading-snug">
          <p class="font-semibold text-amber-900">
            {{ t('features.payments.cheque.verifyTitle', 'Verification recommended') }}
          </p>
          <p class="text-amber-800">
            {{
              t(
                'features.payments.cheque.verifyHint',
                'Please double-check the bank and cheque number against the scan, and enter the amount yourself — handwritten amounts are not auto-filled.',
              )
            }}
          </p>
        </div>
      </div>
    </div>

    <!-- Bank + number fields (manual / auto-filled) -->
    <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
      <div>
        <label class="block text-xs font-medium text-amber-900 mb-1">
          {{ t('features.payments.cheque.bank', 'Issuing bank') }}
          <span class="text-rose-500" aria-hidden="true">*</span>
        </label>
        <!-- Catalog-backed dropdown (REQUIRED, per product). Banks are seeded
             per country to prevent typos and dirty data. While the catalog is
             loading, show a disabled placeholder. If it loads empty or the
             endpoint errors, surface an explicit warning + free-text fallback
             so QA / admins notice the gap instead of silently accumulating
             unstructured input. -->
        <div v-if="!banksLoaded" class="flex items-center gap-2 px-3 py-2 border border-amber-200 rounded-md bg-white text-xs text-amber-700">
          <Loader2 class="w-3.5 h-3.5 animate-spin" />
          {{ t('features.payments.cheque.bankLoading', 'Loading bank catalog…') }}
        </div>
        <template v-else-if="bankApiAvailable && banks.length > 0">
          <SearchableSelect
            :model-value="dropdownBankValue"
            :options="bankOptions"
            :placeholder="t('features.payments.cheque.bankPlaceholder', 'Select issuing bank…')"
            :search-placeholder="t('common.search', 'Search…')"
            class="w-full"
            @update:model-value="onBankDropdownChange"
          />
          <!-- Free-text input shown when "Other" is picked or OCR returned an
               unmatched bank name. Mirrors the PoC's __other__ pattern. -->
          <input
            v-if="useOtherBank"
            v-model="otherBankName"
            type="text"
            class="mt-2 w-full px-3 py-2 border border-amber-200 rounded-md text-sm bg-white focus:outline-none focus:ring-2 focus:ring-amber-300"
            :placeholder="t('features.payments.cheque.bankOtherPlaceholder', 'Type the bank name')"
            @input="update({ cheque_bank: ($event.target as HTMLInputElement).value })"
          />
          <!-- OCR confidence indicator for the bank field -->
          <div v-if="bankConfidence !== null" class="mt-1 flex items-center gap-1 text-[11px]">
            <template v-if="bankConfidence >= 0.85">
              <span class="text-emerald-600 font-bold">✓</span>
              <span class="text-emerald-700">{{ t('features.payments.cheque.confidenceHigh', 'High confidence') }}</span>
            </template>
            <template v-else-if="bankConfidence >= 0.6">
              <span class="text-amber-600 font-bold">⚠</span>
              <span class="text-amber-700">{{ t('features.payments.cheque.confidenceMedium', 'Verify bank') }}</span>
            </template>
            <template v-else>
              <span class="text-rose-600 font-bold">✗</span>
              <span class="text-rose-700">{{ t('features.payments.cheque.confidenceLow', 'Low confidence — please verify') }}</span>
            </template>
          </div>
        </template>
        <template v-else>
          <p class="text-[11px] font-medium text-amber-800 bg-amber-100 border border-amber-300 rounded px-2 py-1.5 mb-1.5">
            {{ bankApiAvailable
                ? t('features.payments.cheque.bankCatalogEmpty', 'Bank catalog is empty for this country. Please contact your administrator to seed it. Manual entry temporarily allowed.')
                : t('features.payments.cheque.bankCatalogUnavailable', 'Bank catalog unavailable. Please verify with your administrator. Manual entry temporarily allowed.') }}
          </p>
          <input
            :value="modelValue.cheque_bank"
            type="text"
            class="w-full px-3 py-2 border border-amber-200 rounded-md text-sm bg-white focus:outline-none focus:ring-2 focus:ring-amber-300"
            :placeholder="t('features.payments.cheque.bankPlaceholderFreeText', 'e.g. SGBCI')"
            @input="update({ cheque_bank: ($event.target as HTMLInputElement).value })"
          />
        </template>
      </div>
      <div>
        <label class="block text-xs font-medium text-amber-900 mb-1">
          {{ t('features.payments.cheque.number', 'Cheque number') }}
          <span class="text-rose-500" aria-hidden="true">*</span>
        </label>
        <input
          :value="modelValue.cheque_number"
          type="text"
          class="w-full px-3 py-2 border border-amber-200 rounded-md text-sm bg-white focus:outline-none focus:ring-2 focus:ring-amber-300 font-mono"
          :placeholder="t('features.payments.cheque.numberPlaceholder', 'e.g. 0123456')"
          @input="update({ cheque_number: ($event.target as HTMLInputElement).value })"
        />
        <!-- OCR confidence indicator for the cheque-number field -->
        <div v-if="numberConfidence !== null" class="mt-1 flex items-center gap-1 text-[11px]">
          <template v-if="numberConfidence >= 0.85">
            <span class="text-emerald-600 font-bold">✓</span>
            <span class="text-emerald-700">{{ t('features.payments.cheque.confidenceHigh', 'High confidence') }}</span>
          </template>
          <template v-else-if="numberConfidence >= 0.6">
            <span class="text-amber-600 font-bold">⚠</span>
            <span class="text-amber-700">{{ t('features.payments.cheque.confidenceMedium', 'Verify number') }}</span>
          </template>
          <template v-else>
            <span class="text-rose-600 font-bold">✗</span>
            <span class="text-rose-700">{{ t('features.payments.cheque.confidenceLow', 'Low confidence — please verify') }}</span>
          </template>
        </div>
      </div>
    </div>
  </div>
</template>
