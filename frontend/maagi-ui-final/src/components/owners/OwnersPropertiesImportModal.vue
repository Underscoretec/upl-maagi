<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useTranslation } from 'i18next-vue'
import { X, Upload, Download, FileText, AlertCircle, CheckCircle, Loader2, ChevronDown, ChevronUp } from 'lucide-vue-next'
import { importApi } from '@/services/importApi'
import { toast } from '@/utils/toast'
import { parseCSV } from '@/utils/csvParser'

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
const successResult = ref<{ created: number; skipped: number } | null>(null)

// Required columns for Owners & Properties CSV (French headers)
const REQUIRED_HEADERS = [
  'Propriétaire',
  'Biens',
  'Commune',
  'Quartier',
  'Ilot',
  'Lot',
  'Section',
  'Centre',
  'Poste Comptable',
  'NCC',
  'Statut',
]

const csvTemplate = `N°,Code,Propriétaire,Biens,Commune,Quartier,Cité,Ilot,Lot,Section,Parcelle,Copropriété,Centre,Poste Comptable,NCC,Statut
1,DOS-001,Jean Dupont,Villa,Dakar,Plateau,Cité des fonctionnaires,12,45B,S3,P-09,Non,Centre-ville,PC-001,NCC123456,Déclaré
2,DOS-002,Marie Diop,Appartement,Thiès,Centre,,8,23A,S2,,Oui,Centre-Thiès,PC-002,NCC789012,Déclaré`

const requiredFields = [
  { name: 'Propriétaire', description: 'Owner name (full name)', required: true },
  { name: 'Biens', description: 'Property type/description', required: true },
  { name: 'Commune', description: 'Municipality/city', required: true },
  { name: 'Quartier', description: 'Neighborhood', required: true },
  { name: 'Ilot', description: 'Cadastral reference (îlot)', required: true },
  { name: 'Lot', description: 'Cadastral reference (lot)', required: true },
  { name: 'Section', description: 'Cadastral section', required: true },
  { name: 'Centre', description: 'Tax center', required: true },
  { name: 'Poste Comptable', description: 'Accounting post', required: true },
  { name: 'NCC', description: 'Taxpayer account number', required: true },
  { name: 'Statut', description: 'Declaration status', required: true },
  { name: 'Code', description: 'Owner code (optional)', required: false },
  { name: 'Cité', description: 'Cité name (optional)', required: false },
  { name: 'Parcelle', description: 'Parcel number (optional)', required: false },
  { name: 'Copropriété', description: 'Co-ownership indicator (optional)', required: false },
]

const previewRows = computed(() => parsedRows.value)
const hasFile = computed(() => !!selectedFile.value)
const progressComplete = computed(() => uploadProgress.value >= 100)
const showSuccess = computed(() => !!successResult.value)
const canUpload = computed(() => selectedFile.value && !validationError.value && !isUploading.value)

function validateHeaders(headers: string[]): string | null {
  const lower = (s: string) => s.trim().toLowerCase()
  const headerSet = new Set(headers.map(lower))
  for (const req of REQUIRED_HEADERS) {
    const key = lower(req)
    const found = [...headerSet].some(h => h === key || h.includes(key) || key.includes(h))
    if (!found) return `Missing required column: ${req}`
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
    const { data } = parseCSV(text)
    if (data.length === 0) {
      validationError.value = 'CSV has no data rows'
      uploadProgress.value = 100
      return
    }
    parsedHeaders.value = Object.keys(data[0]!)
    parsedRows.value = data.map(row => ({ ...row }))
    validationError.value = validateHeaders(parsedHeaders.value)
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

function buildCSVFromRows(): string {
  if (parsedHeaders.value.length === 0 || parsedRows.value.length === 0) return ''
  const headerLine = parsedHeaders.value.join(',')
  const dataLines = parsedRows.value.map(row =>
    parsedHeaders.value.map(h => {
      const v = row[h] ?? ''
      return v.includes(',') ? `"${v}"` : v
    }).join(',')
  )
  return [headerLine, ...dataLines].join('\n')
}

const downloadTemplate = () => {
  const blob = new Blob([csvTemplate], { type: 'text/csv;charset=utf-8;' })
  const link = document.createElement('a')
  link.href = URL.createObjectURL(blob)
  link.download = 'owners_properties_template.csv'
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
    if (!csvContent.trim()) {
      throw new Error('No data to import. Check required columns and data.')
    }
    const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' })
    const fileToSend = new File([blob], selectedFile.value?.name ?? 'owners_properties.csv', { type: 'text/csv' })

    const result = await importApi.bulkImportOwnersAndPropertiesDirect(fileToSend)

    const created = (result.owners_created ?? 0) + (result.properties_created ?? 0)
    successResult.value = { created, skipped: result.errors?.length ?? 0 }
    emit('success', created)
  } catch (error: unknown) {
    const msg = error instanceof Error ? error.message : 'Failed to import owners and properties'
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
        class="bg-white rounded-xl shadow-xl w-full max-w-4xl max-h-[90vh] overflow-hidden flex flex-col"
      >
        <!-- Header -->
        <div class="flex items-center justify-between px-6 pt-6 pb-4 border-b border-zinc-200">
          <div>
            <h2 class="text-xl font-bold text-zinc-900">{{ t('owners.bulkImport.importOwnersProperties', 'Import Owners & Properties') }}</h2>
            <p class="text-sm text-zinc-500 mt-1">
              {{ t('owners.bulkImport.importOwnersPropertiesDescription', 'Import owners together with their properties in one file') }}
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
            {{ t('owners.bulkImport.successImportedOwnersProperties', { count: successResult.created }) }}
            <span v-if="successResult.skipped"> {{ t('common.import.rowsSkipped', { count: successResult.skipped }) }}</span>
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
                    id="csv-upload-owners-properties"
                  />
                  <label
                    for="csv-upload-owners-properties"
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
                <table class="w-full text-left text-xs font-sans min-w-[600px]">
                  <thead>
                    <tr class="bg-zinc-50 border-b border-zinc-200">
                      <th class="px-3 py-2 font-semibold text-zinc-500 w-10">#</th>
                      <th
                        v-for="h in parsedHeaders"
                        :key="h"
                        class="px-3 py-2 font-semibold text-zinc-500 whitespace-nowrap"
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
