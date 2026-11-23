<script setup lang="ts">
import { ref, computed, onUnmounted } from 'vue'
import { useTranslation } from 'i18next-vue'
import {
  X,
  Upload,
  Download,
  AlertCircle,
  CheckCircle,
  FileText,
  AlertTriangle,
  Loader2,
} from 'lucide-vue-next'
import { importApi, type ImportJobStatus, type EntityType } from '@/services/importApi'
import { toast } from '@/utils/toast'
import type { ImportType } from './ImportTypeSelectionModal.vue'

const props = defineProps<{
  isOpen: boolean
  importType?: ImportType
}>()

const emit = defineEmits<{
  close: []
  success: [count: number]
}>()

const { t } = useTranslation()

const currentStep = ref<'upload' | 'preview' | 'importing' | 'complete'>('upload')
const selectedFile = ref<File | null>(null)
const isProcessing = ref(false)
const isValidating = ref(false)
const errorMessage = ref('')
const importJobId = ref<string | null>(null)
const importStatus = ref<{
  status: ImportJobStatus
  progress: number
  total_rows: number
  processed_rows: number
  successful_rows: number
  failed_rows: number
} | null>(null)

const previewData = ref<{
  headers: string[]
  rows: Array<{
    rowNumber: number
    data: Record<string, string>
    isValid: boolean
    errors: Array<{ field: string; message: string }>
  }>
  summary: {
    total: number
    valid: number
    invalid: number
  }
} | null>(null)

// Extract valid rows with proper field mapping
const validRows = computed(() => {
  if (!previewData.value) return []
  return previewData.value.rows
    .filter(r => r.isValid)
    .map(r => {
      const row: Record<string, string> = {}
      const data = r.data

      // For owners-only import, map French headers
      if (props.importType === 'owners-only' || !props.importType) {
        // Map Nom et Prenoms to name
        row.name = data['Nom et Prenoms'] || data['nom et prenoms'] || data['Nom et Prénoms'] || ''
        // Map Contact to phone/contact
        row.contact = data['Contact'] || data['contact'] || data['Téléphone'] || data['telephone'] || ''
        // Map Email
        row.email = data['Email'] || data['email'] || data['Mail'] || data['mail'] || ''
        // Map Code
        row.code = data['Code'] || data['code'] || ''
        // Map CNI
        row.cni = data['CNI / Passeport/Attestation'] || data['cni / passeport/attestation'] || ''
        // Store all original data
        Object.keys(data).forEach(key => {
          row[key] = data[key] || ''
        })
      } else if (props.importType === 'owners-renters') {
        // For owners-renters import, map French headers
        row.proprietaire = data['Proprietaire'] || data['proprietaire'] || data['Propriétaire'] || ''
        row.contactProprietaire = data['Contact proprietaire'] || data['contact proprietaire'] || data['Contact propriétaire'] || ''
        row.emailProprietaire = data['Email proprietaire'] || data['email proprietaire'] || data['Email propriétaire'] || ''
        row.locataire = data['Locataire'] || data['locataire'] || ''
        row.contactRenter = data['Contact'] || data['contact'] || data['Contact locataire'] || ''
        row.emailRenter = data['Email'] || data['email'] || data['Email locataire'] || ''
        row.dateMise = data['Date mise a disposition'] || data['date mise a disposition'] || data['Date mise à disposition'] || ''
        row.loyer = data['Loyer'] || data['loyer'] || ''
        row.charge = data['Charge'] || data['charge'] || ''
        // Store all original data
        Object.keys(data).forEach(key => {
          row[key] = data[key] || ''
        })
      } else if (props.importType === 'owners-properties') {
        // For owners-properties import, map French headers
        row.proprietaire = data['Propriétaire'] || data['propriétaire'] || data['Proprietaire'] || data['proprietaire'] || ''
        row.biens = data['Biens'] || data['biens'] || ''
        row.commune = data['Commune'] || data['commune'] || ''
        row.quartier = data['Quartier'] || data['quartier'] || ''
        row.cite = data['Cité'] || data['cité'] || data['Cite'] || data['cite'] || ''
        row.ilot = data['Ilot'] || data['ilot'] || data['Îlot'] || data['îlot'] || ''
        row.lot = data['Lot'] || data['lot'] || ''
        row.section = data['Section'] || data['section'] || ''
        row.parcelle = data['Parcelle'] || data['parcelle'] || ''
        row.copropriete = data['Copropriété'] || data['copropriété'] || data['Copropriete'] || data['copropriete'] || ''
        row.centre = data['Centre'] || data['centre'] || ''
        row.posteComptable = data['Poste Comptable'] || data['poste comptable'] || data['Poste comptable'] || ''
        row.ncc = data['NCC'] || data['ncc'] || ''
        row.statut = data['Statut'] || data['statut'] || ''
        row.code = data['Code'] || data['code'] || ''
        // Store all original data
        Object.keys(data).forEach(key => {
          row[key] = data[key] || ''
        })
      } else {
        // For other import types, use original mapping
        Object.keys(data).forEach(key => {
          row[key] = data[key] || ''
        })
      }

      return row
    })
})
const invalidRows = computed(() => {
  if (!previewData.value) return []
  return previewData.value.rows
    .filter(r => !r.isValid)
    .map(r => ({
      row: r.rowNumber,
      data: r.data,
      errors: r.errors.map(e => e.message),
    }))
})
const parseErrors = ref<Array<{ row: number; field?: string; message: string }>>([])
const importResult = ref<{
  successful: number
  failed: number
  errors: Array<{ row: number; email: string; error: string }>
} | null>(null)

// Legacy WebSocket code kept for potential future use with other import types
let unsubscribe: (() => void) | null = null
let pollingInterval: ReturnType<typeof setInterval> | null = null

const canProceed = computed(() => validRows.value.length > 0 && !isProcessing.value)


const handleFileSelect = async (event: Event) => {
  const target = event.target as HTMLInputElement
  const file = target.files?.[0]

  if (!file) return

  if (!file.name.endsWith('.csv')) {
    toast.error({
      key: 'toasts.owner.invalidFile',
      fallback: 'Please select a CSV file',
    }, { timeout: 3000 })
    return
  }

  selectedFile.value = file
  await parseAndValidateCSV(file)
}

async function parseAndValidateCSV(file: File) {
  isValidating.value = true
  errorMessage.value = ''

  try {
    const text = await file.text()
    const lines = text.split(/\r?\n/)

    if (lines.length < 2) {
      throw new Error('CSV file must have at least a header row and one data row')
    }

    // Parse headers
    const firstLine = lines[0]
    if (!firstLine) {
      throw new Error('CSV file is empty')
    }
    const rawHeaders = firstLine.split(',').map(h => h.trim().replace(/^"|"$/g, ''))
    const headers = rawHeaders.map(h => h.toLowerCase().trim())

    const headerMap: Record<string, string> = {}
    rawHeaders.forEach((orig, idx) => {
      const headerKey = headers[idx]
      if (headerKey) {
        headerMap[headerKey] = orig
      }
    })

    const rows: Array<{
      rowNumber: number
      data: Record<string, string>
      isValid: boolean
      errors: Array<{ field: string; message: string }>
    }> = []

    for (let i = 1; i < lines.length; i++) {
      const line = lines[i]
      if (!line || !line.trim()) continue

      const values: string[] = []
      let current = ''
      let inQuotes = false

      for (let j = 0; j < line.length; j++) {
        const char = line[j]
        if (char === '"') {
          if (j + 1 < line.length && line[j + 1] === '"') {
            current += '"'
            j++
          } else {
            inQuotes = !inQuotes
          }
        } else if (char === ',' && !inQuotes) {
          values.push(current.trim())
          current = ''
        } else {
          current += char
        }
      }
      values.push(current.trim())

      const isEmptyRow = values.every(v => !v.trim().replace(/^"|"$/g, ''))
      if (isEmptyRow) continue

      const rowData: Record<string, string> = {}
      headers.forEach((header, index) => {
        const value = values[index]?.replace(/^"|"$/g, '').trim() || ''
        rowData[header] = value
        if (headerMap[header] && headerMap[header] !== header) {
          rowData[headerMap[header]] = value
        }
      })

      const validation = validateOwnerRowForPreview(rowData)

      rows.push({
        rowNumber: i + 1,
        data: rowData,
        isValid: validation.isValid,
        errors: validation.errors,
      })
    }

    if (rows.length === 0) {
      throw new Error('No valid rows found in the CSV file.')
    }

    const valid = rows.filter(r => r.isValid).length
    const invalid = rows.filter(r => !r.isValid).length

    previewData.value = {
      headers: rawHeaders,
      rows,
      summary: {
        total: rows.length,
        valid,
        invalid,
      },
    }

    currentStep.value = 'preview'
  } catch (error: unknown) {
    const errorMsg = error instanceof Error ? error.message : String(error)
    console.error('Failed to parse CSV:', error)
    errorMessage.value = errorMsg || t('owners.bulkImport.fileProcessingError')
    toast.error({
      key: 'toasts.owner.parseFailed',
      fallback: errorMsg || 'Failed to parse CSV file',
    }, { timeout: 5000 })
  } finally {
    isValidating.value = false
  }
}

function validateOwnerRowForPreview(rowData: Record<string, string>): {
  isValid: boolean
  errors: Array<{ field: string; message: string }>
} {
  const errors: Array<{ field: string; message: string }> = []

  // Normalize field names (case-insensitive lookup with French header support)
  const getField = (name: string, frenchNames?: string[]): string => {
    const lowerName = name.toLowerCase()
    // Try exact match first
    if (rowData[name]) return String(rowData[name])
    if (rowData[lowerName]) return String(rowData[lowerName])

    // Try French names if provided
    if (frenchNames) {
      for (const frName of frenchNames) {
        if (rowData[frName]) return String(rowData[frName])
        const frLower = frName.toLowerCase()
        if (rowData[frLower]) return String(rowData[frLower])
      }
    }

    // Case-insensitive search
    const key = Object.keys(rowData).find(k => k.toLowerCase() === lowerName)
    return key ? String(rowData[key] || '') : ''
  }

  // For owners-only import, validate French headers
  if (props.importType === 'owners-only' || !props.importType) {
    // Required: Nom et Prenoms
    const nomEtPrenoms = getField('nom_et_prenoms', ['Nom et Prenoms', 'nom et prenoms', 'Nom et Prénoms'])
    if (!nomEtPrenoms || !nomEtPrenoms.trim()) {
      errors.push({ field: 'Nom et Prenoms', message: 'Nom et Prenoms is required' })
    }

    // Required: Contact
    const contact = getField('contact', ['Contact', 'contact', 'Téléphone', 'telephone', 'phone'])
    if (!contact || !contact.trim()) {
      errors.push({ field: 'Contact', message: 'Contact is required' })
    }

    // Optional: Email (validate format if provided)
    const email = getField('email', ['Email', 'email', 'Mail', 'mail'])
    if (email && email.trim() && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email.trim())) {
      errors.push({ field: 'Email', message: 'Invalid email format' })
    }
  } else if (props.importType === 'owners-renters') {
    // For owners-renters import, validate French headers
    // Required: Proprietaire
    const proprietaire = getField('proprietaire', ['Proprietaire', 'proprietaire', 'Propriétaire', 'propriétaire'])
    if (!proprietaire || !proprietaire.trim()) {
      errors.push({ field: 'Proprietaire', message: 'Proprietaire is required' })
    }

    // Required: Contact proprietaire
    const contactProprietaire = getField('contact_proprietaire', ['Contact proprietaire', 'contact proprietaire', 'Contact propriétaire'])
    if (!contactProprietaire || !contactProprietaire.trim()) {
      errors.push({ field: 'Contact proprietaire', message: 'Contact proprietaire is required' })
    }

    // Optional: Email proprietaire (validate format if provided)
    const emailProprietaire = getField('email_proprietaire', ['Email proprietaire', 'email proprietaire', 'Email propriétaire'])
    if (emailProprietaire && emailProprietaire.trim() && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(emailProprietaire.trim())) {
      errors.push({ field: 'Email proprietaire', message: 'Invalid email format for proprietaire' })
    }

    // Required: Locataire
    const locataire = getField('locataire', ['Locataire', 'locataire'])
    if (!locataire || !locataire.trim()) {
      errors.push({ field: 'Locataire', message: 'Locataire is required' })
    }

    // Required: Contact (renter)
    const contactRenter = getField('contact', ['Contact', 'contact', 'Contact locataire'])
    if (!contactRenter || !contactRenter.trim()) {
      errors.push({ field: 'Contact', message: 'Contact (locataire) is required' })
    }

    // Optional: Email (renter) (validate format if provided)
    const emailRenter = getField('email', ['Email', 'email', 'Email locataire'])
    if (emailRenter && emailRenter.trim() && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(emailRenter.trim())) {
      errors.push({ field: 'Email', message: 'Invalid email format for locataire' })
    }

    // Required: Date mise a disposition
    const dateMise = getField('date_mise_a_disposition', ['Date mise a disposition', 'date mise a disposition', 'Date mise à disposition'])
    if (!dateMise || !dateMise.trim()) {
      errors.push({ field: 'Date mise a disposition', message: 'Date mise a disposition is required' })
    }

    // Required: Loyer
    const loyer = getField('loyer', ['Loyer', 'loyer'])
    if (!loyer || !loyer.trim()) {
      errors.push({ field: 'Loyer', message: 'Loyer is required' })
    }

    // Required: Charge
    const charge = getField('charge', ['Charge', 'charge'])
    if (!charge || !charge.trim()) {
      errors.push({ field: 'Charge', message: 'Charge is required' })
    }
  } else if (props.importType === 'owners-properties') {
    // For owners-properties import, validate French headers
    // Required: Propriétaire
    const proprietaire = getField('proprietaire', ['Propriétaire', 'propriétaire', 'Proprietaire', 'proprietaire'])
    if (!proprietaire || !proprietaire.trim()) {
      errors.push({ field: 'Propriétaire', message: 'Propriétaire is required' })
    }

    // Required: Biens
    const biens = getField('biens', ['Biens', 'biens'])
    if (!biens || !biens.trim()) {
      errors.push({ field: 'Biens', message: 'Biens is required' })
    }

    // Required: Commune
    const commune = getField('commune', ['Commune', 'commune'])
    if (!commune || !commune.trim()) {
      errors.push({ field: 'Commune', message: 'Commune is required' })
    }

    // Required: Quartier
    const quartier = getField('quartier', ['Quartier', 'quartier'])
    if (!quartier || !quartier.trim()) {
      errors.push({ field: 'Quartier', message: 'Quartier is required' })
    }

    // Required: Ilot
    const ilot = getField('ilot', ['Ilot', 'ilot', 'Îlot', 'îlot'])
    if (!ilot || !ilot.trim()) {
      errors.push({ field: 'Ilot', message: 'Ilot is required' })
    }

    // Required: Lot
    const lot = getField('lot', ['Lot', 'lot'])
    if (!lot || !lot.trim()) {
      errors.push({ field: 'Lot', message: 'Lot is required' })
    }

    // Required: Section
    const section = getField('section', ['Section', 'section'])
    if (!section || !section.trim()) {
      errors.push({ field: 'Section', message: 'Section is required' })
    }

    // Required: Centre
    const centre = getField('centre', ['Centre', 'centre'])
    if (!centre || !centre.trim()) {
      errors.push({ field: 'Centre', message: 'Centre is required' })
    }

    // Required: Poste Comptable
    const posteComptable = getField('poste_comptable', ['Poste Comptable', 'poste comptable', 'Poste comptable'])
    if (!posteComptable || !posteComptable.trim()) {
      errors.push({ field: 'Poste Comptable', message: 'Poste Comptable is required' })
    }

    // Required: NCC
    const ncc = getField('ncc', ['NCC', 'ncc'])
    if (!ncc || !ncc.trim()) {
      errors.push({ field: 'NCC', message: 'NCC is required' })
    }

    // Required: Statut
    const statut = getField('statut', ['Statut', 'statut'])
    if (!statut || !statut.trim()) {
      errors.push({ field: 'Statut', message: 'Statut is required' })
    }
  } else {
    // For other import types, use original validation
    const ownerType = getField('owner_type')
    if (!ownerType || !ownerType.trim()) {
      errors.push({ field: 'owner_type', message: 'Owner type is required' })
    } else {
      const validTypes = ['individual', 'company', 'trust', 'partnership']
      if (!validTypes.includes(ownerType.toLowerCase().trim())) {
        errors.push({ field: 'owner_type', message: `Owner type must be one of: ${validTypes.join(', ')}` })
      }
    }

    const email = getField('email')
    if (!email || !email.trim()) {
      errors.push({ field: 'email', message: 'Email is required' })
    } else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email.trim())) {
      errors.push({ field: 'email', message: 'Invalid email format' })
    }

    const phone = getField('phone')
    if (!phone || !phone.trim()) {
      errors.push({ field: 'phone', message: 'Phone is required' })
    }

    const status = getField('status')
    if (!status || !status.trim()) {
      errors.push({ field: 'status', message: 'Status is required' })
    } else {
      const validStatuses = ['active', 'inactive', 'suspended']
      if (!validStatuses.includes(status.toLowerCase().trim())) {
        errors.push({ field: 'status', message: `Status must be one of: ${validStatuses.join(', ')}` })
      }
    }

    if (ownerType && ownerType.toLowerCase().trim() === 'individual') {
      const firstName = getField('first_name')
      if (!firstName || !firstName.trim()) {
        errors.push({ field: 'first_name', message: 'First name is required for individual owners' })
      }
      const lastName = getField('last_name')
      if (!lastName || !lastName.trim()) {
        errors.push({ field: 'last_name', message: 'Last name is required for individual owners' })
      }
    } else if (ownerType && ['company', 'trust', 'partnership'].includes(ownerType.toLowerCase().trim())) {
      const companyName = getField('company_name')
      if (!companyName || !companyName.trim()) {
        errors.push({ field: 'company_name', message: `Company name is required for ${ownerType} owners` })
      }
      const managerName = getField('manager_name')
      if (!managerName || !managerName.trim()) {
        errors.push({ field: 'manager_name', message: `Manager name is required for ${ownerType} owners` })
      }
    }
  }

  return {
    isValid: errors.length === 0,
    errors,
  }
}

const getEntityType = (): EntityType => {
  // If importType is not set, default to 'owners' for backward compatibility
  if (!props.importType || props.importType === 'owners-only') {
    return 'owners'
  }
  switch (props.importType) {
    case 'owners-properties':
      return 'owners-and-properties'
    case 'owners-renters':
      return 'owners-and-renters'
    default:
      return 'owners'
  }
}

const getTemplateFileName = (): string => {
  switch (props.importType) {
    case 'owners-properties':
      return 'owners-properties-import-template.csv'
    case 'owners-renters':
      return 'owners-renters-import-template.csv'
    case 'owners-only':
    default:
      return 'owners-import-template.csv'
  }
}

const downloadTemplate = async () => {
  try {
    const entityType = getEntityType()
    const blob = await importApi.downloadTemplate(entityType)
    const url = window.URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = getTemplateFileName()
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    window.URL.revokeObjectURL(url)
  } catch (error) {
    console.error('Failed to download template:', error)
    toast.error({
      key: 'owners.bulkImport.templateDownloadFailed',
      fallback: 'Failed to download template',
    })
  }
}

const handleImport = async () => {
  if (!canProceed.value || !selectedFile.value) return

  isProcessing.value = true
  currentStep.value = 'importing'
  errorMessage.value = ''

  importStatus.value = {
    status: 'processing' as ImportJobStatus,
    progress: 0,
    total_rows: 0,
    processed_rows: 0,
    successful_rows: 0,
    failed_rows: 0,
  }

  try {
    let result: { created: number; errors: string[]; total_rows: number }

    // Use different endpoints based on import type
    if (props.importType === 'owners-properties') {
      // For owners-properties, use the combined endpoint
      const formData = new FormData()
      formData.append('file', selectedFile.value)
      const { apiClient } = await import('@/services/apiClient')
      const response = await apiClient.post<{
        created: number
        errors: string[]
        total_rows: number
      }>('/imports/owners-properties', formData, {
        headers: { 'Content-Type': 'multipart/form-data' },
      })
      result = response.data
    } else if (props.importType === 'owners-renters') {
      // For owners-renters, use the combined endpoint
      const formData = new FormData()
      formData.append('file', selectedFile.value)
      const { apiClient } = await import('@/services/apiClient')
      const response = await apiClient.post<{
        owners_created: number
        renters_created: number
        errors: string[]
        total_rows: number
      }>('/imports/owners-renters', formData, {
        headers: { 'Content-Type': 'multipart/form-data' },
      })
      const data = response.data
      result = {
        created: (data.owners_created || 0) + (data.renters_created || 0),
        errors: data.errors || [],
        total_rows: data.total_rows || 0,
      }
    } else {
      // Default to owners-only
      result = await importApi.bulkImportOwnersDirect(selectedFile.value)
    }

    // Update status with results
    const failed = result.total_rows - result.created
    importStatus.value = {
      status: 'completed' as ImportJobStatus,
      progress: 100,
      total_rows: result.total_rows,
      processed_rows: result.total_rows,
      successful_rows: result.created,
      failed_rows: failed,
    }

    // Parse errors to extract row numbers and messages
    const parsedErrors = result.errors.map((errorMsg) => {
      // Error format is typically "Row X: error message"
      const rowMatch = errorMsg.match(/row\s+(\d+)/i)
      const row = rowMatch && rowMatch[1] ? parseInt(rowMatch[1], 10) : 0
      return {
        row,
        email: '', // Backend doesn't provide email in error message
        error: errorMsg,
      }
    })

    importResult.value = {
      successful: result.created,
      failed,
      errors: parsedErrors,
    }

    currentStep.value = 'complete'
    isProcessing.value = false

    if (result.created > 0) {
      emit('success', result.created)
      toast.success({
        key: 'owners.bulkImport.importComplete',
        fallback: `Successfully imported ${result.created} owners`,
      })
    }

    if (failed > 0) {
      toast.warning({
        key: 'owners.bulkImport.importPartial',
        fallback: `Imported ${result.created} owners, ${failed} failed`,
      })
    }
  } catch (error: unknown) {
    console.error('Bulk import failed:', error)

    const errorObj = error as Error
    const errorMessageText = errorObj?.message || t('owners.bulkImport.importFailed')

    errorMessage.value = errorMessageText
    currentStep.value = 'preview'
    isProcessing.value = false

    importStatus.value = {
      status: 'failed' as ImportJobStatus,
      progress: 0,
      total_rows: 0,
      processed_rows: 0,
      successful_rows: 0,
      failed_rows: 0,
    }

    toast.error({
      key: 'owners.bulkImport.importFailed',
      fallback: errorMessageText,
    })

    if (unsubscribe) {
      unsubscribe()
      unsubscribe = null
    }

    if (pollingInterval) {
      clearInterval(pollingInterval)
      pollingInterval = null
    }
  }
}

onUnmounted(() => {
  if (unsubscribe) {
    unsubscribe()
    unsubscribe = null
  }
  if (pollingInterval) {
    clearInterval(pollingInterval)
    pollingInterval = null
  }
})

const handleClose = () => {
  if (!isProcessing.value) {
    resetModal()
    emit('close')
  }
}

const resetModal = () => {
  currentStep.value = 'upload'
  selectedFile.value = null
  previewData.value = null
  parseErrors.value = []
  importResult.value = null
  errorMessage.value = ''
  importJobId.value = null
  importStatus.value = null

  if (pollingInterval) {
    clearInterval(pollingInterval)
    pollingInterval = null
  }

  if (unsubscribe) {
    unsubscribe()
    unsubscribe = null
  }
}


const goBack = () => {
  if (currentStep.value === 'preview') {
    currentStep.value = 'upload'
    selectedFile.value = null
    previewData.value = null
    parseErrors.value = []
  }
}
</script>

<template>
      <div
        v-if="isOpen"
        class="fixed inset-0 z-50 flex items-center justify-center bg-black/50"
        @click.self="handleClose"
      >
        <div
          class="bg-card border border-zinc-200/60 rounded-2xl shadow-xl w-full max-w-4xl max-h-[90vh] overflow-hidden flex flex-col"
        >
          <!-- Header -->
          <div class="flex items-center justify-between px-6 py-4 border-b border-border">
            <h2 class="text-xl font-semibold text-foreground">
              {{ t('owners.bulkImport.title') }}
            </h2>
            <button @click="handleClose" class="text-muted-foreground hover:text-foreground transition-colors">
              <X class="w-6 h-6" />
            </button>
          </div>

      <!-- Content -->
      <div class="flex-1 overflow-y-auto p-6">
        <!-- Step 1: Upload -->
        <div v-if="currentStep === 'upload'">
          <div class="text-center">
            <Upload class="w-16 h-16 text-zinc-400 mx-auto mb-4" />
            <h3 class="text-lg font-medium text-zinc-900 mb-2">
              {{ t('owners.bulkImport.uploadCSV') }}
            </h3>
            <p class="text-sm text-zinc-600 mb-6">
              {{ t('owners.bulkImport.uploadDescription') }}
            </p>

            <!-- Download Template Button -->
            <button
              @click="downloadTemplate"
              class="inline-flex items-center px-4 py-2 mb-6 text-sm font-medium text-foreground bg-card border border-zinc-200/60 rounded-2xl hover:bg-accent transition-colors"
            >
              <Download class="w-4 h-4 mr-2" />
              {{ t('owners.bulkImport.downloadTemplate') }}
            </button>

            <!-- File Upload Area -->
            <div
              class="border-2 border-dashed border-border rounded-2xl p-8 hover:border-primary transition-colors"
            >
              <input
                type="file"
                accept=".csv"
                @change="handleFileSelect"
                class="hidden"
                id="csv-upload"
              />
              <label
                for="csv-upload"
                class="cursor-pointer inline-flex items-center px-6 py-3 text-sm font-medium text-primary-foreground bg-primary rounded-2xl hover:bg-primary/90 transition-colors"
              >
                <FileText class="w-5 h-5 mr-2" />
                {{ t('owners.bulkImport.selectFile') }}
              </label>
              <p v-if="selectedFile" class="mt-4 text-sm text-muted-foreground">
                {{ selectedFile.name }}
              </p>
            </div>

            <!-- Error Message -->
            <div v-if="errorMessage" class="mt-4 p-4 bg-card border border-zinc-200/60 rounded-2xl">
              <div class="flex items-start">
                <AlertCircle class="w-5 h-5 text-muted-foreground mt-0.5 mr-3 shrink-0" />
                <p class="text-sm text-foreground">{{ errorMessage }}</p>
              </div>
            </div>
          </div>
        </div>

        <!-- Step 2: Preview -->
        <div v-if="currentStep === 'preview'">
          <div class="mb-6">
            <h3 class="text-lg font-medium text-foreground mb-4">
              {{ t('owners.bulkImport.preview') }}
            </h3>

            <!-- Summary Cards - Simplified Design -->
            <div class="grid grid-cols-1 md:grid-cols-2 gap-4 mb-6">
              <div class="bg-primary-50 dark:bg-primary-700/20 border border-primary-200 dark:border-primary-800 rounded-2xl p-5">
                <div class="flex items-center gap-3">
                    <div class="shrink-0">
                    <CheckCircle class="w-10 h-10 text-primary dark:text-primary-400" />
                  </div>
                  <div>
                    <p class="text-sm font-medium text-primary-700 dark:text-primary-100 mb-1">
                      {{ t('owners.bulkImport.validRows') }}
                    </p>
                    <p class="text-3xl font-bold text-primary-700 dark:text-primary-300">{{ validRows.length }}</p>
                  </div>
                </div>
              </div>

              <div
                v-if="invalidRows.length > 0"
                class="bg-red-50 dark:bg-red-950/20 border border-red-200 dark:border-red-800 rounded-2xl p-5"
              >
                <div class="flex items-center gap-3">
                    <div class="shrink-0">
                    <AlertCircle class="w-10 h-10 text-red-600 dark:text-red-400" />
                  </div>
                  <div>
                    <p class="text-sm font-medium text-red-900 dark:text-red-100 mb-1">
                      {{ t('owners.bulkImport.invalidRows') }}
                    </p>
                    <p class="text-3xl font-bold text-red-700 dark:text-red-300">{{ invalidRows.length }}</p>
                  </div>
                </div>
              </div>
            </div>

            <!-- Valid Rows Table -->
            <div v-if="validRows.length > 0" class="mb-6">
              <h4 class="text-sm font-medium text-foreground mb-3">
                {{ t('owners.bulkImport.readyToImport') }}
              </h4>
              <div class="border border-zinc-200/60 rounded-2xl overflow-hidden">
                <div class="overflow-x-auto max-h-64">
                  <table class="min-w-full divide-y divide-border">
                    <thead class="bg-muted/50">
                      <tr>
                        <!-- For owners-only, show simplified columns -->
                        <template v-if="importType === 'owners-only' || !importType">
                          <th class="px-4 py-2 text-left text-xs font-medium text-muted-foreground uppercase">
                            Name
                          </th>
                          <th class="px-4 py-2 text-left text-xs font-medium text-muted-foreground uppercase">
                            Contact
                          </th>
                          <th class="px-4 py-2 text-left text-xs font-medium text-muted-foreground uppercase">
                            Email
                          </th>
                          <th class="px-4 py-2 text-left text-xs font-medium text-muted-foreground uppercase">
                            Code
                          </th>
                        </template>
                        <!-- For owners-renters, show combined columns -->
                        <template v-else-if="importType === 'owners-renters'">
                          <th class="px-4 py-2 text-left text-xs font-medium text-muted-foreground uppercase">
                            Proprietaire
                          </th>
                          <th class="px-4 py-2 text-left text-xs font-medium text-muted-foreground uppercase">
                            Contact Proprietaire
                          </th>
                          <th class="px-4 py-2 text-left text-xs font-medium text-muted-foreground uppercase">
                            Locataire
                          </th>
                          <th class="px-4 py-2 text-left text-xs font-medium text-muted-foreground uppercase">
                            Contact Locataire
                          </th>
                          <th class="px-4 py-2 text-left text-xs font-medium text-muted-foreground uppercase">
                            Loyer
                          </th>
                        </template>
                        <!-- For owners-properties, show property columns -->
                        <template v-else-if="importType === 'owners-properties'">
                          <th class="px-4 py-2 text-left text-xs font-medium text-muted-foreground uppercase">
                            Propriétaire
                          </th>
                          <th class="px-4 py-2 text-left text-xs font-medium text-muted-foreground uppercase">
                            Biens
                          </th>
                          <th class="px-4 py-2 text-left text-xs font-medium text-muted-foreground uppercase">
                            Commune
                          </th>
                          <th class="px-4 py-2 text-left text-xs font-medium text-muted-foreground uppercase">
                            Quartier
                          </th>
                          <th class="px-4 py-2 text-left text-xs font-medium text-muted-foreground uppercase">
                            Statut
                          </th>
                        </template>
                        <!-- For other import types, show full columns -->
                        <template v-else>
                          <th class="px-4 py-2 text-left text-xs font-medium text-muted-foreground uppercase">
                            {{ t('owners.table.type') }}
                          </th>
                          <th class="px-4 py-2 text-left text-xs font-medium text-muted-foreground uppercase">
                            {{ t('owners.table.name') }}
                          </th>
                          <th class="px-4 py-2 text-left text-xs font-medium text-muted-foreground uppercase">
                            {{ t('owners.table.email') }}
                          </th>
                          <th class="px-4 py-2 text-left text-xs font-medium text-muted-foreground uppercase">
                            {{ t('owners.table.status') }}
                          </th>
                        </template>
                      </tr>
                    </thead>
                    <tbody class="bg-card divide-y divide-border">
                      <tr
                        v-for="(row, index) in validRows"
                        :key="row.email || row.contact || row.proprietaire || index"
                        class="hover:bg-accent/50"
                      >
                        <!-- For owners-only, show simplified data -->
                        <template v-if="importType === 'owners-only' || !importType">
                          <td class="px-4 py-2 text-sm text-foreground font-medium">
                            {{ row.name || row['Nom et Prenoms'] || row['nom et prenoms'] || '-' }}
                          </td>
                          <td class="px-4 py-2 text-sm text-muted-foreground">
                            {{ row.contact || row['Contact'] || row['contact'] || '-' }}
                          </td>
                          <td class="px-4 py-2 text-sm text-muted-foreground">
                            {{ row.email || row['Email'] || row['email'] || '-' }}
                          </td>
                          <td class="px-4 py-2 text-sm text-muted-foreground">
                            {{ row.code || row['Code'] || row['code'] || '-' }}
                          </td>
                        </template>
                        <!-- For owners-renters, show combined data -->
                        <template v-else-if="importType === 'owners-renters'">
                          <td class="px-4 py-2 text-sm text-foreground font-medium">
                            {{ row.proprietaire || row['Proprietaire'] || row['proprietaire'] || row['Propriétaire'] || '-' }}
                          </td>
                          <td class="px-4 py-2 text-sm text-muted-foreground">
                            {{ row.contactProprietaire || row['Contact proprietaire'] || row['contact proprietaire'] || '-' }}
                          </td>
                          <td class="px-4 py-2 text-sm text-foreground font-medium">
                            {{ row.locataire || row['Locataire'] || row['locataire'] || '-' }}
                          </td>
                          <td class="px-4 py-2 text-sm text-muted-foreground">
                            {{ row.contactRenter || row['Contact'] || row['contact'] || '-' }}
                          </td>
                          <td class="px-4 py-2 text-sm text-muted-foreground">
                            {{ row.loyer || row['Loyer'] || row['loyer'] || '-' }}
                          </td>
                        </template>
                        <!-- For owners-properties, show property data -->
                        <template v-else-if="importType === 'owners-properties'">
                          <td class="px-4 py-2 text-sm text-foreground font-medium">
                            {{ row.proprietaire || row['Propriétaire'] || row['propriétaire'] || row['Proprietaire'] || row['proprietaire'] || '-' }}
                          </td>
                          <td class="px-4 py-2 text-sm text-foreground">
                            {{ row.biens || row['Biens'] || row['biens'] || '-' }}
                          </td>
                          <td class="px-4 py-2 text-sm text-muted-foreground">
                            {{ row.commune || row['Commune'] || row['commune'] || '-' }}
                          </td>
                          <td class="px-4 py-2 text-sm text-muted-foreground">
                            {{ row.quartier || row['Quartier'] || row['quartier'] || '-' }}
                          </td>
                          <td class="px-4 py-2 text-sm text-muted-foreground">
                            {{ row.statut || row['Statut'] || row['statut'] || '-' }}
                          </td>
                        </template>
                        <!-- For other import types, show full data -->
                        <template v-else>
                          <td class="px-4 py-2 text-sm text-foreground">
                            {{ row.owner_type ? t(`owners.ownerType.${row.owner_type}`) : '-' }}
                          </td>
                          <td class="px-4 py-2 text-sm text-foreground">
                            <span v-if="row.owner_type === 'individual'">
                              {{ row.first_name }} {{ row.last_name }}
                            </span>
                            <span v-else>{{ row.company_name || '-' }}</span>
                          </td>
                          <td class="px-4 py-2 text-sm text-muted-foreground">{{ row.email || '-' }}</td>
                          <td class="px-4 py-2">
                            <span
                              :class="[
                                'inline-flex px-2 py-1 text-xs font-medium rounded-full',
                                'bg-muted text-muted-foreground',
                              ]"
                            >
                              {{ row.status ? t(`owners.status.${row.status}`) : '-' }}
                            </span>
                          </td>
                        </template>
                      </tr>
                    </tbody>
                  </table>
                </div>
              </div>
            </div>

            <!-- Invalid Rows - Cleaner Design -->
            <div v-if="invalidRows.length > 0" class="mb-6">
              <div class="flex items-center gap-2 mb-4">
                <AlertCircle class="w-5 h-5 text-red-600 dark:text-red-400" />
                <h4 class="text-base font-semibold text-foreground">
                  Invalid Rows (will be skipped)
                </h4>
              </div>
              <div class="space-y-3">
                <div
                  v-for="invalid in invalidRows"
                  :key="invalid.row"
                  class="bg-red-50 dark:bg-red-950/20 border border-red-200 dark:border-red-800 rounded-2xl p-4"
                >
                  <p class="text-sm font-semibold text-red-900 dark:text-red-100 mb-2">
                    Row {{ invalid.row }}: {{
                      invalid.data['Email'] ||
                      invalid.data['email'] ||
                      invalid.data['Nom et Prenoms'] ||
                      invalid.data['nom et prenoms'] ||
                      'No identifier'
                    }}
                  </p>
                  <ul class="space-y-1">
                    <li
                      v-for="(error, idx) in invalid.errors"
                      :key="idx"
                      class="text-sm text-red-700 dark:text-red-300 flex items-start gap-2"
                    >
                      <span class="text-red-500 mt-1">•</span>
                      <span>{{ error }}</span>
                    </li>
                  </ul>
                </div>
              </div>
            </div>

            <!-- Parse Errors -->
            <div v-if="parseErrors.length > 0" class="mb-6">
              <h4 class="text-sm font-medium text-foreground mb-3 flex items-center gap-2">
                <AlertTriangle class="w-4 h-4 text-amber-600 dark:text-amber-400" />
                {{ t('owners.bulkImport.fileErrors') }}
              </h4>
              <div class="space-y-2">
                <div
                  v-for="error in parseErrors"
                  :key="error.row"
                  class="bg-card border border-zinc-200/60 rounded-2xl p-3"
                >
                  <p class="text-sm text-muted-foreground">
                    {{ t('owners.bulkImport.row') }} {{ error.row }}: {{ error.message }}
                  </p>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Step 3: Importing -->
        <div v-if="currentStep === 'importing' || (importStatus && importStatus.status !== 'completed' && importStatus.status !== 'failed' && importStatus.status !== 'cancelled')" class="text-center py-12">
          <Loader2 class="w-16 h-16 text-primary-600 mx-auto mb-4 animate-spin" />
          <h3 class="text-lg font-medium text-foreground mb-2">
            {{ t('owners.bulkImport.importing') }}
          </h3>
          <p class="text-sm text-muted-foreground mb-4">
            {{ t('owners.bulkImport.importingDescription') }}
          </p>
          <div v-if="importStatus" class="mt-6 space-y-4">
            <div>
              <div class="flex justify-between text-sm mb-2">
                <span class="text-muted-foreground">Progress</span>
                <span class="text-foreground font-medium">
                  <template v-if="importStatus.total_rows > 0">
                    {{ importStatus.processed_rows }} / {{ importStatus.total_rows }} rows
                  </template>
                  <template v-else>
                    Initializing...
                  </template>
                </span>
              </div>
              <div class="w-full bg-zinc-200 rounded-full h-2.5">
                <div
                  class="bg-primary-700 h-2.5 rounded-full transition-all duration-300"
                  :style="{ width: `${Math.max(importStatus.progress, 5)}%` }"
                ></div>
              </div>
            </div>

            <div class="grid grid-cols-2 gap-4 text-sm">
              <div>
                <span class="text-muted-foreground">Successful:</span>
                <span class="ml-2 text-foreground font-medium">
                  {{ importStatus.successful_rows || 0 }}
                </span>
              </div>
              <div>
                <span class="text-muted-foreground">Failed:</span>
                <span class="ml-2 text-foreground font-medium">
                  {{ importStatus.failed_rows || 0 }}
                </span>
              </div>
            </div>

            <div class="text-sm">
              <span class="text-muted-foreground">Status:</span>
              <span class="ml-2 text-foreground font-medium capitalize">
                {{ importStatus.status || 'pending' }}
              </span>
            </div>
          </div>
          <div v-else class="text-center py-8">
            <Loader2 class="w-8 h-8 text-primary-600 mx-auto mb-2 animate-spin" />
            <p class="text-sm text-muted-foreground">Starting import...</p>
          </div>
        </div>

        <!-- Step 4: Complete -->
        <Transition name="fade-slide" appear>
          <div v-if="importStatus && (importStatus.status === 'completed' || importStatus.status === 'failed' || importStatus.status === 'cancelled') && currentStep === 'complete'" class="text-center py-8">
            <Transition name="zoom" appear>
              <CheckCircle class="w-16 h-16 text-primary dark:text-primary-400 mx-auto mb-4" />
            </Transition>
            <Transition name="fade-slide" appear>
              <h3 class="text-lg font-medium text-foreground mb-2">
                {{ t('owners.bulkImport.importComplete') }}
              </h3>
            </Transition>

            <div v-if="importResult" class="mt-6 space-y-4">
              <Transition name="slide-left" appear>
                <div class="bg-card border border-zinc-200/60 rounded-2xl p-4">
                  <p class="text-sm text-foreground">
                    <span class="font-medium">{{ importResult.successful }}</span>
                    {{ t('owners.bulkImport.successfulImports') }}
                  </p>
                </div>
              </Transition>

              <Transition v-if="importResult.successful === 0 && importResult.failed === 0" name="slide-left" appear>
                <div class="bg-yellow-50 dark:bg-yellow-900/20 border border-yellow-200 dark:border-yellow-800 rounded-2xl p-4">
                  <p class="text-sm text-yellow-800 dark:text-yellow-200">
                    {{ t('owners.bulkImport.noOwnersImported', 'No owners were imported. This may be due to duplicates being skipped or validation errors.') }}
                  </p>
                </div>
              </Transition>

              <Transition name="slide-right" appear>
                <div
                  v-if="importResult.failed > 0"
                  class="bg-card border border-zinc-200/60 rounded-2xl p-4"
                >
                  <p class="text-sm text-foreground mb-2">
                    <span class="font-medium">{{ importResult.failed }}</span>
                    {{ t('owners.bulkImport.failedImports') }}
                  </p>
                  <ul class="text-xs text-muted-foreground text-left list-disc list-inside">
                    <li
                      v-for="(error, idx) in importResult.errors"
                      :key="idx"
                      class="opacity-0 animate-[fadeIn_0.3s_ease-in-out_forwards]"
                      :style="{ animationDelay: `${(idx + 1) * 100}ms` }"
                    >
                      {{ t('owners.bulkImport.row') }} {{ error.row }}: {{ error.error }}
                    </li>
                  </ul>
                </div>
              </Transition>
            </div>
          </div>
        </Transition>
      </div>

      <!-- Footer -->
      <div class="flex items-center justify-between px-6 py-4 border-t border-border bg-muted/50">
        <button
          v-if="currentStep === 'preview'"
          @click="goBack"
          class="px-4 py-2 text-sm font-medium text-foreground bg-card border border-zinc-200/60 rounded-2xl hover:bg-accent transition-colors"
        >
          {{ t('common.buttons.back') }}
        </button>
        <div v-else></div>

        <div class="flex items-center gap-3">
          <button
            @click="handleClose"
            class="px-4 py-2 text-sm font-medium text-foreground bg-card border border-zinc-200/60 rounded-2xl hover:bg-accent transition-colors"
          >
            {{
              currentStep === 'complete' ? t('common.buttons.close') : t('common.buttons.cancel')
            }}
          </button>

          <button
            v-if="currentStep === 'preview'"
            @click="handleImport"
            :disabled="!canProceed"
            :class="[
              'px-6 py-2 text-sm font-medium text-primary-foreground rounded-2xl transition-colors',
              canProceed ? 'bg-primary hover:bg-primary/90' : 'bg-muted cursor-not-allowed opacity-50',
            ]"
          >
            {{ t('owners.bulkImport.import') }} ({{ validRows.length }})
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.fade-slide-enter-active,
.fade-slide-leave-active {
  transition: all 0.5s ease-out;
}

.fade-slide-enter-from {
  opacity: 0;
  transform: translateY(1rem);
}

.fade-slide-leave-to {
  opacity: 0;
  transform: translateY(-1rem);
}

.zoom-enter-active,
.zoom-leave-active {
  transition: all 0.7s ease-out;
}

.zoom-enter-from {
  opacity: 0;
  transform: scale(0.5);
}

.zoom-leave-to {
  opacity: 0;
  transform: scale(0.5);
}

.slide-left-enter-active,
.slide-left-leave-active {
  transition: all 0.5s ease-out;
}

.slide-left-enter-from {
  opacity: 0;
  transform: translateX(-2rem);
}

.slide-left-leave-to {
  opacity: 0;
  transform: translateX(-2rem);
}

.slide-right-enter-active,
.slide-right-leave-active {
  transition: all 0.5s ease-out;
}

.slide-right-enter-from {
  opacity: 0;
  transform: translateX(2rem);
}

.slide-right-leave-to {
  opacity: 0;
  transform: translateX(2rem);
}

@keyframes fadeIn {
  from {
    opacity: 0;
  }
  to {
    opacity: 1;
  }
}
</style>
