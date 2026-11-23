<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useTranslation } from 'i18next-vue'
import { X, Upload, Download, FileText, AlertCircle, CheckCircle, Loader2, ChevronDown, ChevronUp } from 'lucide-vue-next'
import { importApi } from '@/services/importApi'
import { toast } from '@/utils/toast'
import { useBulkImportRealtime } from '@/composables/useBulkImportRealtime'

const props = withDefaults(
  defineProps<{
    isOpen: boolean
    entityType: 'owners' | 'properties'
    /** When set, modal will pre-load this file (e.g. from drop on card). */
    initialFile?: File | null
  }>(),
  { entityType: 'owners', initialFile: null }
)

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
// Properties: job-based import (WebSocket + polling fallback using data.polling_url)
const importJobId = ref<string | null>(null)
const importProgress = ref<{ processed: number; total: number; successful: number; failed: number } | null>(null)
let unsubscribe: (() => void) | null = null
let pollIntervalId: ReturnType<typeof setInterval> | null = null
const { connect, subscribe, isConnected } = useBulkImportRealtime()

// Owners: required headers and template
const OWNERS_REQUIRED_HEADERS = ['Email', 'Nom et Prenoms', 'Contact']
const ownersCsvTemplate = `Nom et Prenoms,Contact,Email,Code,CNI / Passeport/Attestation
Jean Dupont,+221771234567,jean.dupont@example.com,DOS-001,AB123456
Marie Diop,+221772345678,marie.diop@example.com,DOS-002,CD789012`

const ownersRequiredFields = [
  { name: 'Nom et Prenoms', description: 'Full name of the owner. Also accepts: Full Name, Name', required: true },
  { name: 'Contact', description: 'Phone number (international format). Also accepts: Phone, Telephone, Tel', required: true },
  { name: 'Email', description: 'Email address. Also accepts: Mail, Courriel', required: true },
  { name: 'Code', description: 'Owner code (optional). Also accepts: NCC, Numero, N°', required: false },
  { name: 'CNI / Passeport/Attestation', description: 'Identity document number (optional). Also accepts columns containing: CNI, Passeport, Attestation, National ID', required: false },
]

// Properties: required headers and sample template (must match backend property_import_processor: title, property_type, city, country, owner_email/owner_id/owner_code)
const PROPERTIES_REQUIRED_NORMALIZED = ['title', 'property_type', 'city', 'country']
const PROPERTIES_OWNER_IDENTIFIERS = ['owner_email', 'owner_id', 'owner_code']
const propertiesCsvTemplate = `title,property_type,city,country,address_street,total_area,owner_email
Modern 3BR Apartment,apartment,Dakar,Senegal,123 Avenue Bourguiba,120,owner@example.com
Beach House,house,Thiès,Senegal,45 Ocean Ave,200,owner2@example.com`

const propertiesRequiredFields = [
  { name: 'title', description: 'Property title or name', required: true },
  { name: 'property_type', description: 'One of: residential, apartment, studio, house, villa, building, concession, commercial, land, office, warehouse, retail, venue, unknown', required: true },
  { name: 'city', description: 'City where property is located (or use municipality)', required: true },
  { name: 'country', description: 'Country (e.g. Senegal)', required: true },
  { name: 'address_street', description: 'Street address (optional)', required: false },
  { name: 'total_area', description: 'Total area in m² (optional)', required: false },
  { name: 'owner_email', description: 'Owner email for lookup (provide owner_email, owner_id, or owner_code)', required: true },
]

const requiredFields = computed(() =>
  props.entityType === 'owners' ? ownersRequiredFields : propertiesRequiredFields
)
const csvTemplate = computed(() =>
  props.entityType === 'owners' ? ownersCsvTemplate : propertiesCsvTemplate
)

const previewRows = computed(() => parsedRows.value)
const hasFile = computed(() => !!selectedFile.value)
const progressComplete = computed(() => uploadProgress.value >= 100)
const showSuccess = computed(() => !!successResult.value)
const canUpload = computed(() => selectedFile.value && !validationError.value && !isUploading.value)

const modalTitle = computed(() =>
  props.entityType === 'owners'
    ? t('owners.bulkImport.title', 'Import Owners Only')
    : t('features.properties.bulkImport.title', 'Bulk Import Properties')
)
const modalSubtitle = computed(() =>
  props.entityType === 'owners'
    ? t('owners.bulkImport.uploadDescription', 'Import property owners without properties or renters')
    : t('features.properties.bulkImport.uploadDescription', 'Import multiple properties using a CSV file.')
)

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
  if (text.charCodeAt(0) === 0xFEFF) text = text.slice(1)
  const lines = text.trim().split(/\r?\n/).filter(Boolean)
  if (lines.length < 2) return { headers: [], rows: [] }
  const rawHeaders = parseCSVLine(lines[0]!)
  const headers = rawHeaders.map(h => h.replace(/^\uFEFF/, '').trim())
  const rows: Record<string, string>[] = []
  for (let i = 1; i < lines.length; i++) {
    const vals = parseCSVLine(lines[i]!)
    const row: Record<string, string> = {}
    headers.forEach((h, j) => {
      row[h] = vals[j] ?? ''
    })
    rows.push(row)
  }
  return { headers, rows }
}

// Owners: normalize header for backend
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
  if (props.entityType === 'owners') {
    const hasNomEtPrenoms = headers.some(h => getCanonicalHeader(normalizeHeaderForBackend(h)) === 'Nom et Prenoms')
    const hasContact = headers.some(h => getCanonicalHeader(normalizeHeaderForBackend(h)) === 'Contact')
    const hasEmail = headers.some(h => getCanonicalHeader(normalizeHeaderForBackend(h)) === 'Email')
    if (!hasNomEtPrenoms) return 'Missing required column: Nom et Prenoms (or Full Name / Name)'
    if (!hasContact) return 'Missing required column: Contact (or Phone / Telephone)'
    if (!hasEmail) return 'Missing required column: Email (or Mail)'
    return null
  }
  // Properties: backend expects title, property_type, city (or municipality), country (or address_country), and at least one of owner_email/owner_id/owner_code
  const normalizedSet = new Set(headers.map(h => normalizeHeaderForBackend(h)))
  for (const req of PROPERTIES_REQUIRED_NORMALIZED) {
    if (!normalizedSet.has(req)) {
      if (req === 'city' && normalizedSet.has('municipality')) continue
      if (req === 'country' && normalizedSet.has('address_country')) continue
      return `Missing required column: ${req}`
    }
  }
  const hasOwnerIdentifier = PROPERTIES_OWNER_IDENTIFIERS.some((id) => normalizedSet.has(id))
  if (!hasOwnerIdentifier) {
    return 'At least one owner identifier is required: owner_email, owner_id, or owner_code'
  }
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

async function applyFile(file: File) {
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

async function handleFileSelect(event: Event) {
  const target = event.target as HTMLInputElement
  const file = target.files?.[0]
  target.value = ''
  if (!file) return
  if (!file.name.endsWith('.csv')) {
    toast.error({
      key: props.entityType === 'owners' ? 'toasts.owner.invalidFile' : 'toasts.property.invalidFile',
      fallback: 'Please select a CSV file',
    })
    return
  }
  await applyFile(file)
}

watch(
  () => [props.isOpen, props.initialFile] as const,
  async ([isOpen, file]) => {
    if (isOpen && file) await applyFile(file)
  },
  { immediate: true }
)

function updatePreviewCell(rowIndex: number, header: string, value: string) {
  if (rowIndex >= 0 && rowIndex < parsedRows.value.length) {
    parsedRows.value[rowIndex] = { ...parsedRows.value[rowIndex], [header]: value }
  }
}

function escapeCSV(val: string): string {
  const v = String(val ?? '')
  return v.includes(',') || v.includes('"') ? `"${v.replace(/"/g, '""')}"` : v
}

// Owners: build CSV with canonical header mapping
const CANONICAL_HEADERS = ['Nom et Prenoms', 'Contact', 'Email', 'Code', 'CNI / Passeport/Attestation']
const canonicalToBackendHeader: Record<string, string> = {
  'Nom et Prenoms': 'Full Name',
  'Contact': 'Contact',
  'Email': 'Email',
  'Code': 'Code',
  'CNI / Passeport/Attestation': 'CNI / Passeport/Attestation',
}

function buildCSVFromRows(): string {
  if (parsedHeaders.value.length === 0 || parsedRows.value.length === 0) return ''

  if (props.entityType === 'properties') {
    const headers = parsedHeaders.value
    const headerLine = headers.map(h => escapeCSV(h)).join(',')
    const dataLines = parsedRows.value.map(row =>
      headers.map(h => escapeCSV(row[h] ?? '')).join(',')
    )
    return [headerLine, ...dataLines].join('\n')
  }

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
    return outputCanonical
      .map(outH => {
        const sourceKey = canonicalToSource.get(outH) ?? outH
        const v = row[sourceKey] ?? ''
        return escapeCSV(v)
      })
      .join(',')
  })
  return [headerLine, ...dataLines].join('\n')
}

async function downloadTemplate() {
  if (props.entityType === 'properties') {
    try {
      const blob = await importApi.downloadTemplate('properties')
      const url = window.URL.createObjectURL(blob)
      const link = document.createElement('a')
      link.href = url
      link.download = 'property-import-template.csv'
      document.body.appendChild(link)
      link.click()
      document.body.removeChild(link)
      window.URL.revokeObjectURL(url)
    } catch (err) {
      toast.error({
        key: 'features.properties.bulkImport.templateDownloadFailed',
        fallback: 'Failed to download template',
      })
    }
    return
  }
  const blob = new Blob([ownersCsvTemplate], { type: 'text/csv;charset=utf-8;' })
  const link = document.createElement('a')
  link.href = URL.createObjectURL(blob)
  link.download = 'owners_only_template.csv'
  link.style.visibility = 'hidden'
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  URL.revokeObjectURL(link.href)
}

async function handleUpload() {
  if (!selectedFile.value || validationError.value) return

  isUploading.value = true
  isProcessing.value = true
  importJobId.value = null
  importProgress.value = null
  if (unsubscribe) {
    unsubscribe()
    unsubscribe = null
  }
  if (pollIntervalId !== null) {
    clearInterval(pollIntervalId)
    pollIntervalId = null
  }

  try {
    const csvContent = buildCSVFromRows()
    const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' })
    const fileToSend = new File([blob], selectedFile.value.name, { type: 'text/csv' })

    if (props.entityType === 'owners') {
      // Owners: use direct synchronous API (working endpoint)
      const result = await importApi.bulkImportOwnersDirect(fileToSend)
      successResult.value = {
        created: result.created,
        errors: result.errors ?? [],
        total_rows: result.total_rows,
      }
      emit('success', result.created)
      isProcessing.value = false
      isUploading.value = false
      toast.success({
        key: 'owners.bulkImport.importComplete',
        fallback: `Successfully imported ${result.created} owners`,
      })
      return
    }

    // Properties: use job API (only backend option for properties)
    const entityType = 'properties'
    if (!isConnected.value) connect()
    const createResponse = await importApi.createImportJob(fileToSend, entityType, {
      skipDuplicates: true,
      continueOnError: true,
      validateOnly: false,
    })
    const jobId =
      createResponse.data?.job?.id ||
      (createResponse as { id?: string }).id ||
      (createResponse as { job?: { id: string } }).job?.id
    if (!jobId) throw new Error('Failed to get job ID from import response')
    const totalRows = createResponse.data?.job?.total_rows ?? parsedRows.value.length
    importJobId.value = jobId
    importProgress.value = { processed: 0, total: totalRows, successful: 0, failed: 0 }

    function finishPropertiesImport(status: string, processed: number, successful: number, failed: number) {
      successResult.value = { created: successful, errors: [], total_rows: totalRows }
      emit('success', successful)
      isProcessing.value = false
      isUploading.value = false
      if (unsubscribe) {
        unsubscribe()
        unsubscribe = null
      }
      if (pollIntervalId !== null) {
        clearInterval(pollIntervalId)
        pollIntervalId = null
      }
      if (status === 'completed') {
        toast.success({
          key: 'features.properties.bulkImport.importComplete',
          fallback: `Successfully imported ${successful} properties`,
        })
      }
    }

    unsubscribe = subscribe(jobId, (update: { total_rows?: number; processed_records?: number; successful_records?: number; failed_records?: number; new_status?: string }) => {
      const total = update.total_rows ?? totalRows
      const processed = update.processed_records ?? 0
      const successful = update.successful_records ?? 0
      const failed = update.failed_records ?? 0
      importProgress.value = { processed, total, successful, failed }
      if (update.new_status === 'completed' || update.new_status === 'failed' || update.new_status === 'cancelled') {
        finishPropertiesImport(update.new_status, processed, successful, failed)
      }
    })

    // Polling fallback: use polling_url from response when WebSocket may not deliver updates
    const pollMs = 2500
    pollIntervalId = setInterval(async () => {
      if (!jobId) return
      try {
        const res = await importApi.getImportJobStatus(jobId)
        const job = res.data ?? (res as { job?: typeof res.data }).job
        if (!job) return
        const processed = job.processed_records ?? 0
        const successful = job.successful_records ?? 0
        const failed = job.failed_records ?? 0
        const total = job.total_rows ?? totalRows
        importProgress.value = { processed, total, successful, failed }
        const status = job.status
        if (status === 'completed' || status === 'failed' || status === 'cancelled') {
          finishPropertiesImport(status, processed, successful, failed)
        }
      } catch {
        // Ignore poll errors; WebSocket or next poll may succeed
      }
    }, pollMs)
  } catch (error: unknown) {
    const msg = error instanceof Error ? error.message : 'Import failed'
    toast.error({
      key: props.entityType === 'owners' ? 'owners.bulkImport.importFailed' : 'features.properties.bulkImport.importFailed',
      fallback: msg,
    })
    isProcessing.value = false
    isUploading.value = false
    if (unsubscribe) {
      unsubscribe()
      unsubscribe = null
    }
    if (pollIntervalId !== null) {
      clearInterval(pollIntervalId)
      pollIntervalId = null
    }
  }
}

function handleClose() {
  selectedFile.value = null
  isUploading.value = false
  isProcessing.value = false
  uploadProgress.value = 0
  validationError.value = null
  parsedRows.value = []
  parsedHeaders.value = []
  successResult.value = null
  importJobId.value = null
  importProgress.value = null
  if (unsubscribe) {
    unsubscribe()
    unsubscribe = null
  }
  if (pollIntervalId !== null) {
    clearInterval(pollIntervalId)
    pollIntervalId = null
  }
  emit('close')
}

watch(
  () => props.isOpen,
  (open) => {
    if (!open) {
      selectedFile.value = null
      uploadProgress.value = 0
      validationError.value = null
      successResult.value = null
      importJobId.value = null
      importProgress.value = null
      if (pollIntervalId !== null) {
        clearInterval(pollIntervalId)
        pollIntervalId = null
      }
    }
  }
)
</script>

<template>
  <Teleport to="body">
    <div
      v-if="isOpen"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-sm p-4"
      @click.self="handleClose"
    >
      <div
        class="bg-white dark:bg-card border border-[#F1F5F9] dark:border-slate-700 rounded-xl shadow-xl w-full max-w-3xl max-h-[90vh] overflow-hidden flex flex-col"
      >
        <!-- Header -->
        <div class="flex items-center justify-between px-6 pt-6 pb-4 border-b border-zinc-200 dark:border-slate-700">
          <div>
            <h2 class="text-xl font-bold text-zinc-900">{{ modalTitle }}</h2>
            <p class="text-sm text-zinc-500 mt-1">
              {{ modalSubtitle }}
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
        <div
          v-if="showSuccess && successResult"
          class="flex-1 overflow-y-auto p-8 flex flex-col items-center justify-center text-center"
        >
          <div class="w-20 h-20 rounded-full bg-primary flex items-center justify-center mb-6">
            <CheckCircle class="w-10 h-10 text-white" stroke-width="2.5" />
          </div>
          <h3 class="text-xl font-bold text-zinc-900 mb-2">
            {{
              entityType === 'owners'
                ? t('owners.bulkImport.importComplete', 'Import complete')
                : t('features.properties.bulkImport.importComplete', 'Import complete')
            }}
          </h3>
          <p class="text-sm text-zinc-500 mb-6">
            {{ entityType === 'owners'
              ? t('owners.bulkImport.successImportedOwners', { count: successResult.created })
              : t('features.properties.bulkImport.successImported', { count: successResult.created })
            }}
            <span v-if="successResult.errors?.length">
              {{ t('common.import.rowsSkipped', { count: successResult.errors.length }) }}
            </span>
          </p>
          <button
            @click="handleClose"
            class="px-5 py-2.5 text-sm font-semibold text-white bg-primary dark:bg-primary rounded-2xl hover:bg-primary-700 dark:hover:bg-primary/90 transition-colors"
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
                    :id="`csv-upload-${entityType}`"
                  />
                  <label
                    :for="`csv-upload-${entityType}`"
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
            <div
              v-if="progressComplete && parsedRows.length > 0 && parsedHeaders.length > 0"
              class="mb-6"
            >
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

            <!-- Show import progress when job is running (owners and properties use jobs) -->
            <div
              v-if="importProgress && isProcessing"
              class="mb-6 p-4 bg-zinc-50 border border-zinc-200 rounded-2xl"
            >
              <p class="text-sm font-medium text-zinc-900 mb-2">{{ t('common.import.importing', 'Importing...') }}</p>
              <div class="h-2 bg-[#E2E8F0] rounded-full overflow-hidden">
                <div
                  class="h-full bg-primary rounded-full transition-all duration-300"
                  :style="{
                    width: `${importProgress.total ? (importProgress.processed / importProgress.total) * 100 : 0}%`,
                  }"
                />
              </div>
              <p class="text-xs text-zinc-500 mt-2">
                {{ importProgress.processed }} / {{ importProgress.total }} rows · {{ importProgress.successful }} successful, {{ importProgress.failed }} failed
              </p>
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
              {{
                isProcessing
                  ? entityType === 'owners'
                    ? t('owners.bulkImport.readingRows', 'Reading Rows…')
                    : t('common.import.importing', 'Importing...')
                  : t('common.import.uploadAndImport', 'Upload & Import')
              }}
            </button>
          </div>
        </template>
      </div>
    </div>
  </Teleport>
</template>
