<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useTranslation } from 'i18next-vue'
import { X, Upload, Download, FileText, AlertCircle, CheckCircle, Loader2, ChevronDown, ChevronUp } from 'lucide-vue-next'
import { importApi } from '@/services/importApi'
import { toast } from '@/utils/toast'

const props = defineProps<{
  isOpen: boolean
}>()

const emit = defineEmits<{
  close: []
  success: [count: number]
}>()

const { t } = useTranslation()

// UI state
const showFormatGuide = ref(false)
const selectedFile = ref<File | null>(null)
const isUploading = ref(false)
const isProcessing = ref(false)
const uploadProgress = ref(0)
const validationError = ref<string | null>(null)
const parsedRows = ref<Record<string, string>[]>([])
const parsedHeaders = ref<string[]>([])
const successResult = ref<{ created: number; errors: string[]; total_rows: number } | null>(null)

const REQUIRED_HEADERS = ['Email', 'Nom et Prenoms', 'Contact']
const OPTIONAL_HEADER_ALIASES: Record<string, string> = {
  'Nom et Prenoms': 'Nom et Prenoms',
  'Contact': 'Contact',
  'Email': 'Email',
  'Code': 'Code',
  'CNI / Passeport/Attestation': 'CNI / Passeport/Attestation',
}

const csvTemplate = `Nom et Prenoms,Contact,Email,Code,CNI / Passeport/Attestation
Jean Dupont,+221771234567,jean.dupont@example.com,DOS-001,AB123456
Marie Diop,+221772345678,marie.diop@example.com,DOS-002,CD789012`

const requiredFields = [
  { name: 'Nom et Prenoms', description: 'Full name of the owner. Also accepts: Full Name, Name', required: true },
  { name: 'Contact', description: 'Phone number (international format). Also accepts: Phone, Telephone, Tel', required: true },
  { name: 'Email', description: 'Email address. Also accepts: Mail, Courriel', required: true },
  { name: 'Code', description: 'Owner code (optional). Also accepts: NCC, Numero, N°', required: false },
  { name: 'CNI / Passeport/Attestation', description: 'Identity document number (optional). Also accepts columns containing: CNI, Passeport, Attestation, National ID', required: false },
]

const previewRows = computed(() => parsedRows.value)
const hasFile = computed(() => !!selectedFile.value)
const progressComplete = computed(() => uploadProgress.value >= 100)
const showSuccess = computed(() => !!successResult.value)
const canUpload = computed(() => selectedFile.value && !validationError.value && !isUploading.value)

function parseCSVLine(line: string): string[] {
  const out: string[] = []
  let cur = ''
  let inQuotes = false
  for (let i = 0; i < line.length; i++) {
    const c = line[i]
    if (c === '"') inQuotes = !inQuotes
    else if (c === ',' && !inQuotes) {
      out.push(cur.trim())
      cur = ''
    } else cur += c
  }
  out.push(cur.trim())
  return out
}

function parseCSV(text: string): { headers: string[]; rows: Record<string, string>[] } {
  // Strip BOM so first header is exactly "Nom et Prenoms" (not "\ufeffNom et Prenoms")
  if (text.charCodeAt(0) === 0xFEFF) text = text.slice(1)
  const lines = text.trim().split(/\r?\n/).filter(Boolean)
  if (lines.length < 2) return { headers: [], rows: [] }
  const rawHeaders = parseCSVLine(lines[0]!)
  const headers = rawHeaders.map(h => h.replace(/^\uFEFF/, '').trim())
  const rows: Record<string, string>[] = []
  for (let i = 1; i < lines.length; i++) {
    const vals = parseCSVLine(lines[i]!)
    const row: Record<string, string> = {}
    headers.forEach((h, j) => { row[h] = vals[j] ?? '' })
    rows.push(row)
  }
  return { headers, rows }
}

// Normalize header like backend: lowercase, strip accents, spaces/dashes -> underscore
function normalizeHeaderForBackend(h: string): string {
  let s = h.trim().toLowerCase()
  const accents: [string, string][] = [
    ['é', 'e'], ['è', 'e'], ['ê', 'e'], ['ë', 'e'],
    ['à', 'a'], ['â', 'a'], ['ô', 'o'], ['ö', 'o'],
    ['û', 'u'], ['ü', 'u'], ['î', 'i'], ['ï', 'i'], ['ç', 'c'],
  ]
  for (const [from, to] of accents) s = s.replace(new RegExp(from, 'g'), to)
  return s.replace(/-/g, '_').replace(/\s+/g, '_')
}

const NORMALIZED_TO_CANONICAL: Record<string, string> = {
  nom_et_prenoms: 'Nom et Prenoms',
  full_name: 'Nom et Prenoms',
  name: 'Nom et Prenoms',
  fullname: 'Nom et Prenoms',
  nom_et_prénoms: 'Nom et Prenoms',
  contact: 'Contact',
  phone: 'Contact',
  telephone: 'Contact',
  tel: 'Contact',
  téléphone: 'Contact',
  email: 'Email',
  mail: 'Email',
  courriel: 'Email',
  code: 'Code',
  ncc: 'Code',
  numero: 'Code',
  n: 'Code',
  'n°': 'Code',
}

function getCanonicalHeader(normalized: string): string | null {
  if (NORMALIZED_TO_CANONICAL[normalized]) return NORMALIZED_TO_CANONICAL[normalized]
  if (/cni|passeport|attestation|national_id|id_document|identity/.test(normalized)) {
    return 'CNI / Passeport/Attestation'
  }
  return null
}

function validateHeaders(headers: string[]): string | null {
  const hasNomEtPrenoms = headers.some(h => getCanonicalHeader(normalizeHeaderForBackend(h)) === 'Nom et Prenoms')
  const hasContact = headers.some(h => getCanonicalHeader(normalizeHeaderForBackend(h)) === 'Contact')
  const hasEmail = headers.some(h => getCanonicalHeader(normalizeHeaderForBackend(h)) === 'Email')
  if (!hasNomEtPrenoms) return 'Missing required column: Nom et Prenoms (or Full Name / Name)'
  if (!hasContact) return 'Missing required column: Contact (or Phone / Telephone)'
  if (!hasEmail) return 'Missing required column: Email (or Mail)'
  return null
}

function simulateProgress() {
  uploadProgress.value = 0
  const step = 8
  const id = setInterval(() => {
    uploadProgress.value = Math.min(uploadProgress.value + step, 100)
    if (uploadProgress.value >= 100) clearInterval(id)
  }, 40)
}

async function handleFileSelect(event: Event) {
  const target = event.target as HTMLInputElement
  const file = target.files?.[0]
  target.value = ''
  if (!file) return
  if (!file.name.endsWith('.csv')) {
    toast.error({ key: 'toasts.owner.invalidFile', fallback: 'Please select a CSV file' })
    return
  }
  selectedFile.value = file
  validationError.value = null
  parsedRows.value = []
  parsedHeaders.value = []

  try {
    const text = await file.text()
    const { headers, rows } = parseCSV(text)
    parsedHeaders.value = headers
    parsedRows.value = rows
    validationError.value = validateHeaders(headers)
    simulateProgress()
  } catch {
    validationError.value = 'Could not read file'
    uploadProgress.value = 100
  }
}

function updatePreviewCell(rowIndex: number, header: string, value: string) {
  if (rowIndex >= 0 && rowIndex < parsedRows.value.length) {
    parsedRows.value[rowIndex] = { ...parsedRows.value[rowIndex], [header]: value }
  }
}

// Canonical header order for our UI and mapping (Nom et Prenoms = name column)
const CANONICAL_HEADERS = ['Nom et Prenoms', 'Contact', 'Email', 'Code', 'CNI / Passeport/Attestation']

// Header names we send to the API: "Full Name" instead of "Nom et Prenoms" so backend does not partial-match "no" -> row_number
const canonicalToBackendHeader: Record<string, string> = {
  'Nom et Prenoms': 'Full Name',
  'Contact': 'Contact',
  'Email': 'Email',
  'Code': 'Code',
  'CNI / Passeport/Attestation': 'CNI / Passeport/Attestation',
}

function buildCSVFromRows(): string {
  if (parsedHeaders.value.length === 0 || parsedRows.value.length === 0) return ''
  const headers = parsedHeaders.value
  const canonicalToSource = new Map<string, string>()
  const passThroughHeaders: string[] = []
  for (const h of headers) {
    const norm = normalizeHeaderForBackend(h)
    const canon = getCanonicalHeader(norm)
    if (canon && !canonicalToSource.has(canon)) {
      canonicalToSource.set(canon, h)
    } else if (!canon) {
      passThroughHeaders.push(h)
    }
  }
  const outputCanonical = [...CANONICAL_HEADERS.filter(c => canonicalToSource.has(c)), ...passThroughHeaders]
  const headerLine = outputCanonical.map(c => canonicalToBackendHeader[c] ?? c).join(',')
  const dataLines = parsedRows.value.map(row => {
    return outputCanonical.map(outH => {
      const sourceKey = canonicalToSource.get(outH) ?? outH
      const v = row[sourceKey] ?? ''
      return v.includes(',') || v.includes('"') ? `"${v.replace(/"/g, '""')}"` : v
    }).join(',')
  })
  return [headerLine, ...dataLines].join('\n')
}

const downloadTemplate = () => {
  const blob = new Blob([csvTemplate], { type: 'text/csv;charset=utf-8;' })
  const link = document.createElement('a')
  link.href = URL.createObjectURL(blob)
  link.download = 'owners_only_template.csv'
  link.style.visibility = 'hidden'
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  URL.revokeObjectURL(link.href)
}

const handleUpload = async () => {
  if (!selectedFile.value || validationError.value) return

  isUploading.value = true
  isProcessing.value = true

  try {
    const csvContent = buildCSVFromRows()
    const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' })
    const fileToSend = new File([blob], selectedFile.value.name, { type: 'text/csv' })

    const result = await importApi.bulkImportOwnersDirect(fileToSend)

    if (result.created > 0 || result.total_rows > 0) {
      successResult.value = result
      emit('success', result.created)
    } else {
      throw new Error(result.errors?.[0] || 'No owners were imported. Please check your CSV file.')
    }
  } catch (error: unknown) {
    const msg = error instanceof Error ? error.message : 'Failed to import owners'
    toast.error({ key: 'owners.bulkImport.importFailed', fallback: msg })
  } finally {
    isUploading.value = false
    isProcessing.value = false
  }
}

const handleClose = () => {
  selectedFile.value = null
  isUploading.value = false
  isProcessing.value = false
  uploadProgress.value = 0
  validationError.value = null
  parsedRows.value = []
  parsedHeaders.value = []
  successResult.value = null
  emit('close')
}

watch(() => props.isOpen, (open) => {
  if (!open) {
    selectedFile.value = null
    uploadProgress.value = 0
    validationError.value = null
    successResult.value = null
  }
})
</script>

<template>
  <Teleport to="body">
    <div
      v-if="isOpen"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4"
      @click.self="handleClose"
    >
      <div
        class="bg-white rounded-xl shadow-xl w-full max-w-3xl max-h-[90vh] overflow-hidden flex flex-col"
      >
        <!-- Header -->
        <div class="flex items-center justify-between px-6 pt-6 pb-4 border-b border-zinc-200">
          <div>
            <h2 class="text-xl font-bold text-zinc-900">{{ t('owners.bulkImport.importOwnersOnly', 'Import Owners Only') }}</h2>
            <p class="text-sm text-zinc-500 mt-1">
              {{ t('owners.bulkImport.importOwnersOnlyDescription', 'Import property owners without properties or renters') }}
            </p>
          </div>
          <button
            v-if="!showSuccess"
            @click="handleClose"
            class="p-2 text-zinc-500 hover:text-zinc-900 hover:bg-zinc-100 rounded-2xl transition-colors"
          >
            <X class="w-5 h-5" />
          </button>
        </div>

        <!-- Success state -->
        <div v-if="showSuccess && successResult" class="flex-1 overflow-y-auto p-8 flex flex-col items-center justify-center text-center">
          <div class="w-20 h-20 rounded-full bg-primary flex items-center justify-center mb-6">
            <CheckCircle class="w-10 h-10 text-white" stroke-width="2.5" />
          </div>
          <h3 class="text-xl font-bold text-zinc-900 mb-2">
            {{ t('owners.bulkImport.importComplete', 'Import complete') }}
          </h3>
          <p class="text-sm text-zinc-500 mb-6">
            {{ t('owners.bulkImport.successImportedOwners', { count: successResult.created }) }}
            <span v-if="successResult.errors?.length">
              {{ t('common.import.rowsSkipped', { count: successResult.errors.length }) }}
            </span>
          </p>
          <button
            @click="handleClose"
            class="px-5 py-2.5 text-sm font-semibold text-white bg-primary rounded-2xl hover:bg-primary-700 transition-colors"
          >
            {{ t('common.import.done', 'Done') }}
          </button>
        </div>

        <!-- Main content (upload flow) -->
        <template v-else>
          <div class="flex-1 overflow-y-auto p-6">
            <!-- Formatting guide: compact toggle -->
            <div class="mb-6">
              <button
                type="button"
                @click="showFormatGuide = !showFormatGuide"
                class="flex items-center gap-2 text-sm font-medium text-zinc-500 hover:text-zinc-900 transition-colors"
              >
                {{ showFormatGuide ? t('common.import.hideFormattingGuide', 'Hide Formatting Guide') : t('common.import.viewFormattingGuide', 'View Formatting Guide') }}
                <ChevronDown v-if="!showFormatGuide" class="w-4 h-4" />
                <ChevronUp v-else class="w-4 h-4" />
              </button>
              <div
                v-show="showFormatGuide"
                class="mt-3 p-4 bg-zinc-50 border border-zinc-200 rounded-2xl"
              >
                <p class="text-xs text-zinc-500 mb-2">
                  {{ t('common.import.formattingGuideHint', 'Use the column names below, or any accepted alternative — your file will be normalized before import.') }}
                </p>
                <div class="space-y-1.5 text-sm">
                  <div
                    v-for="field in requiredFields"
                    :key="field.name"
                    class="flex items-start gap-2"
                  >
                    <span :class="field.required ? 'text-zinc-900 font-medium' : 'text-zinc-500'">
                      {{ field.name }}
                      <span v-if="field.required" class="text-red-500">*</span>
                    </span>
                    <span class="text-[#94A3B8]">–</span>
                    <span class="text-zinc-500">{{ field.description }}</span>
                  </div>
                </div>
                <button
                  type="button"
                  @click="downloadTemplate"
                  class="mt-3 inline-flex items-center gap-2 px-3 py-1.5 text-sm font-medium text-zinc-900 bg-white border border-zinc-200 rounded-2xl hover:bg-zinc-50 transition-colors"
                >
                  <Download class="w-4 h-4" />
                  {{ t('common.import.downloadTemplate', 'Download Template') }}
                </button>
              </div>
            </div>

            <!-- Upload zone -->
            <div class="mb-6">
              <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-2">
                {{ t('common.import.uploadCsvFile', 'Upload CSV File') }}
              </label>
              <div
                class="border-2 border-dashed rounded-xl p-8 text-center transition-colors"
                :class="hasFile ? 'border-zinc-200 bg-zinc-50' : 'border-zinc-200 hover:border-primary-300 hover:bg-primary-50/30'"
              >
                <template v-if="!hasFile">
                  <input
                    type="file"
                    accept=".csv"
                    @change="handleFileSelect"
                    class="hidden"
                    id="csv-upload-owners-only"
                  />
                  <label
                    for="csv-upload-owners-only"
                    class="cursor-pointer inline-flex flex-col items-center"
                  >
                    <Upload class="w-10 h-10 text-[#94A3B8] mb-3" />
                    <span class="text-sm font-medium text-zinc-900 mb-1">
                      {{ t('common.import.clickToUpload', 'Click to upload or drag and drop') }}
                    </span>
                    <span class="text-xs text-zinc-500">{{ t('common.import.csvFilesOnly', 'CSV files only') }}</span>
                  </label>
                </template>
                <template v-else>
                  <!-- Progress or file result -->
                  <div v-if="!progressComplete" class="space-y-3">
                    <p class="text-sm font-medium text-zinc-900">{{ t('common.import.processingFile', 'Processing file…') }}</p>
                    <div class="h-2 bg-[#E2E8F0] rounded-full overflow-hidden max-w-xs mx-auto">
                      <div
                        class="h-full bg-primary rounded-full transition-all duration-300"
                        :style="{ width: `${uploadProgress}%` }"
                      />
                    </div>
                  </div>
                  <div v-else class="flex flex-col items-center gap-2">
                    <div class="flex items-center gap-2">
                      <FileText class="w-5 h-5 text-zinc-500" />
                      <span class="text-sm font-medium text-zinc-900">{{ selectedFile?.name }}</span>
                      <AlertCircle
                        v-if="validationError"
                        class="w-5 h-5 text-amber-500 shrink-0"
                        title="Validation warning"
                      />
                      <CheckCircle
                        v-else
                        class="w-5 h-5 text-primary shrink-0"
                      />
                    </div>
                    <p v-if="validationError" class="text-xs text-amber-600">
                      {{ validationError }}
                    </p>
                  </div>
                </template>
              </div>
            </div>

            <!-- Preview grid (all rows, editable) -->
            <div v-if="progressComplete && parsedRows.length > 0 && parsedHeaders.length > 0" class="mb-6">
              <h3 class="text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-2">
                {{ parsedRows.length === 1 ? t('common.import.previewRow', 'Preview (1 row) — edit if needed') : t('common.import.previewRows', { count: parsedRows.length }) }}
              </h3>
              <div class="border border-zinc-200 rounded-2xl overflow-auto max-h-[min(400px,50vh)]">
                <table class="w-full text-left text-xs font-sans">
                  <thead>
                    <tr class="bg-zinc-50 border-b border-zinc-200">
                      <th class="px-3 py-2 font-semibold text-zinc-500 w-10">#</th>
                      <th
                        v-for="h in parsedHeaders"
                        :key="h"
                        class="px-3 py-2 font-semibold text-zinc-500"
                      >
                        {{ h }}
                      </th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr
                      v-for="(row, ri) in previewRows"
                      :key="ri"
                      class="border-b border-zinc-200 last:border-b-0 hover:bg-zinc-50/50"
                    >
                      <td class="px-3 py-2 text-zinc-500">{{ ri + 1 }}</td>
                      <td
                        v-for="h in parsedHeaders"
                        :key="h"
                        class="px-3 py-2"
                      >
                        <input
                          type="text"
                          :value="row[h]"
                          @input="(e) => updatePreviewCell(ri, h, (e.target as HTMLInputElement).value)"
                          class="w-full min-w-[80px] px-2 py-1 border border-zinc-200 rounded text-zinc-900 focus:ring-2 focus:ring-primary/20 focus:border-primary"
                        />
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>

            <!-- Sample data -->
            <div class="mb-2">
              <h3 class="text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-2">
                {{ t('common.import.sampleData', 'Sample Data') }}
              </h3>
              <div class="bg-zinc-50 border border-zinc-200 rounded-2xl p-4 overflow-x-auto">
                <pre class="text-xs text-[#475569] font-sans whitespace-pre">{{ csvTemplate }}</pre>
              </div>
            </div>
          </div>

          <!-- Footer -->
          <div class="px-6 py-4 border-t border-zinc-200 bg-zinc-50 flex items-center justify-end gap-3">
            <button
              @click="handleClose"
              class="px-4 py-2 text-sm font-medium text-zinc-500 bg-white border border-zinc-200 rounded-2xl hover:bg-zinc-100 transition-colors"
            >
              {{ t('common.buttons.cancel', 'Cancel') }}
            </button>
            <button
              @click="handleUpload"
              :disabled="!canUpload"
              class="px-5 py-2.5 text-sm font-semibold text-white bg-primary rounded-2xl hover:bg-primary-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors inline-flex items-center gap-2"
            >
              <Loader2 v-if="isProcessing" class="w-4 h-4 animate-spin" />
              <Upload v-else class="w-4 h-4" />
              {{ isProcessing ? t('owners.bulkImport.readingRows', 'Reading Rows…') : t('common.import.uploadAndImport', 'Upload & Import') }}
            </button>
          </div>
        </template>
      </div>
    </div>
  </Teleport>
</template>
