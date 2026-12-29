<template>
  <Teleport to="body">
    <div v-if="isOpen" class="fixed inset-0 z-50 overflow-y-auto bg-gray-900/40 backdrop-blur-sm">
      <div class="flex min-h-full items-start justify-center p-4 sm:p-6">
        <div class="relative w-full max-w-5xl rounded-2xl bg-white shadow-2xl" @click.stop>
          <!-- Breadcrumb -->
          <div class="flex items-center gap-2 px-6 pt-5 text-sm text-gray-500">
            <span>{{ t('import.dataManagement.flow.breadcrumbSettings') }}</span>
            <ChevronRightIcon class="h-4 w-4 text-gray-300" aria-hidden="true" />
            <span>{{ t('import.dataManagement.title') }}</span>
            <template v-if="selectedType">
              <ChevronRightIcon class="h-4 w-4 text-gray-300" aria-hidden="true" />
              <span class="font-semibold text-gray-900">{{ typeName }}</span>
            </template>
          </div>

          <!-- ============ TYPE PICKER (only when no type given) ============ -->
          <div v-if="!selectedType" class="p-6">
            <h2 class="text-xl font-bold text-gray-900">{{ t('import.dataManagement.flow.pickTypeTitle') }}</h2>
            <p class="mt-1 text-sm text-gray-500">{{ t('import.dataManagement.flow.pickTypeSubtitle') }}</p>
            <div class="mt-5 grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
              <button
                v-for="opt in pickerTypes"
                :key="opt.type"
                type="button"
                class="flex items-center gap-3 rounded-xl border border-gray-200 bg-white p-3 text-left shadow-sm transition hover:border-primary-300 hover:shadow focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
                @click="chooseType(opt.type)"
              >
                <component :is="opt.icon" class="h-5 w-5 shrink-0 text-gray-400" aria-hidden="true" />
                <span class="truncate text-sm font-semibold text-gray-900">{{ cardTitle(opt.type) }}</span>
              </button>
            </div>
            <div class="mt-6 flex justify-end">
              <button type="button" class="btn-ghost" @click="close">{{ t('import.dataManagement.flow.buttons.cancel') }}</button>
            </div>
          </div>

          <!-- ============ IMPORT FLOW ============ -->
          <div v-else class="p-6">
            <!-- Title + type badge -->
            <div class="flex items-start justify-between gap-4">
              <div>
                <h2 class="text-xl font-bold text-gray-900">{{ t('import.dataManagement.flow.importTitle', { type: typeName }) }}</h2>
                <p class="mt-1 text-sm text-gray-500">{{ t('import.dataManagement.flow.upload.subtitle', { type: typeName.toLowerCase() }) }}</p>
              </div>
              <span class="inline-flex items-center rounded-full bg-primary-50 px-3 py-1 text-sm font-medium text-primary-700">{{ typeName }}</span>
            </div>

            <!-- Stepper -->
            <ol class="mt-6 flex items-center gap-2 border-b border-gray-200 pb-5">
              <li v-for="(s, i) in steps" :key="s" class="flex items-center gap-2">
                <span
                  :class="[
                    'flex h-8 w-8 items-center justify-center rounded-full text-sm font-semibold',
                    i + 1 < step ? 'bg-primary-600 text-white' : i + 1 === step ? 'bg-primary-600 text-white' : 'bg-gray-100 text-gray-500'
                  ]"
                >
                  <CheckIcon v-if="i + 1 < step" class="h-4 w-4" aria-hidden="true" />
                  <span v-else>{{ i + 1 }}</span>
                </span>
                <span :class="['text-sm font-medium', i + 1 === step ? 'text-primary-600' : 'text-gray-500']">{{ t(`import.dataManagement.flow.steps.${s}`) }}</span>
                <ChevronRightIcon v-if="i < steps.length - 1" class="mx-2 h-4 w-4 text-gray-300" aria-hidden="true" />
              </li>
            </ol>

            <!-- STEP 1 — UPLOAD -->
            <div v-if="step === 1" class="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-3">
              <div class="min-w-0 lg:col-span-2">
                <FileUploader
                  v-model="file"
                  :accepted-formats="acceptedFormats"
                  :max-file-size="maxSize"
                  :show-preview="true"
                />
                <p class="mt-2 text-xs text-gray-400">{{ acceptedLabel }}</p>
              </div>
              <div class="space-y-4">
                <div v-if="hasTemplate" class="rounded-xl border border-gray-200 p-4">
                  <p class="text-sm font-semibold text-gray-900">{{ t('import.dataManagement.flow.upload.startingFresh') }}</p>
                  <p class="mt-1 text-sm text-gray-500">{{ t('import.dataManagement.flow.upload.startingFreshBody') }}</p>
                  <button type="button" class="mt-3 inline-flex items-center gap-1.5 text-sm font-medium text-primary-600 hover:text-primary-700" @click="downloadTemplate">
                    <ArrowDownTrayIcon class="h-4 w-4" aria-hidden="true" />
                    {{ t('import.dataManagement.flow.upload.downloadTemplate') }}
                  </button>
                </div>
                <TaxOpeningColumns v-if="selectedType === 'tax_records'" />
                <div v-else class="rounded-xl border border-gray-200 p-4">
                  <p class="text-sm font-semibold text-gray-900">{{ t('import.dataManagement.flow.upload.includedFields') }}</p>
                  <p class="mt-1 text-sm text-gray-500">{{ includedFields || t('import.dataManagement.flow.upload.includedFieldsEmpty') }}</p>
                </div>
              </div>
            </div>

            <!-- STEP 2 — VALIDATE & MAP (informational for now; validation runs during import) -->
            <div v-else-if="step === 2" class="mt-6 min-h-[220px]">
              <div class="flex items-start gap-3 rounded-xl border border-primary-200 bg-primary-50 p-4">
                <InformationCircleIcon class="mt-0.5 h-5 w-5 shrink-0 text-primary-600" aria-hidden="true" />
                <div>
                  <p class="text-sm font-semibold text-gray-900">{{ t('import.dataManagement.flow.validate.autoTitle') }}</p>
                  <p class="mt-0.5 text-sm text-gray-600">{{ t('import.dataManagement.flow.validate.autoBody') }}</p>
                </div>
              </div>
              <p class="mt-3 text-xs text-gray-400">{{ t('import.dataManagement.flow.validate.noMapping') }}</p>
            </div>

            <!-- STEP 3 — REVIEW -->
            <div v-else-if="step === 3" class="mt-6 space-y-5">
              <dl class="grid grid-cols-1 gap-4 rounded-xl border border-gray-200 p-4 sm:grid-cols-3">
                <div class="min-w-0"><dt class="text-xs uppercase text-gray-400">{{ t('import.dataManagement.flow.review.file') }}</dt><dd class="mt-1 truncate text-sm font-medium text-gray-900">{{ file?.name }}</dd></div>
                <div><dt class="text-xs uppercase text-gray-400">{{ t('import.dataManagement.flow.review.type') }}</dt><dd class="mt-1 text-sm font-medium text-gray-900">{{ typeName }}</dd></div>
                <div><dt class="text-xs uppercase text-gray-400">{{ t('import.dataManagement.flow.review.size') }}</dt><dd class="mt-1 text-sm font-medium text-gray-900">{{ fileSize }}</dd></div>
              </dl>

              <div v-if="isFinancial" class="flex items-start gap-3 rounded-xl border border-primary-200 bg-primary-50 p-4">
                <InformationCircleIcon class="mt-0.5 h-5 w-5 text-primary-600" aria-hidden="true" />
                <p class="text-sm text-gray-700">{{ t('import.dataManagement.flow.review.financialNote') }}</p>
              </div>

              <!-- Legacy migration options (preserved from the existing implementation) -->
              <div v-if="isLegacy" class="rounded-xl border border-gray-200 p-4">
                <p class="mb-3 text-sm font-semibold text-gray-900">{{ t('import.dataManagement.flow.review.legacyOptions') }}</p>
                <LegacyComboOptionsPanel
                  v-model="paymentScheduleMode"
                  :from-date="generateFromDate"
                  :dry-run="legacyDryRun"
                  @update:from-date="generateFromDate = $event"
                  @update:dry-run="legacyDryRun = $event"
                />
              </div>

              <!-- Legacy invoice numbering (invoice-creating imports only) -->
              <div v-if="createsInvoices" class="rounded-xl border border-gray-200 p-4">
                <p class="mb-1 text-sm font-semibold text-gray-900">{{ t('import.dataManagement.flow.review.invoiceIds') }}</p>
                <p class="mb-3 text-xs text-gray-500">{{ t('import.dataManagement.flow.review.invoiceIdsHint') }}</p>
                <label class="mb-1 block text-xs font-medium text-gray-600">{{ t('import.dataManagement.flow.review.idMode') }}</label>
                <select v-model="legacyInvoiceIdMode" class="w-full max-w-sm rounded-md border-gray-300 text-sm focus:border-primary-500 focus:ring-primary-500">
                  <option value="regenerate">{{ t('import.dataManagement.flow.review.idRegenerate') }}</option>
                  <option value="preserve">{{ t('import.dataManagement.flow.review.idPreserve') }}</option>
                </select>
                <template v-if="legacyInvoiceIdMode === 'preserve'">
                  <label class="mb-1 mt-3 block text-xs font-medium text-gray-600">{{ t('import.dataManagement.flow.review.onCollision') }}</label>
                  <select v-model="onNumberCollision" class="w-full max-w-sm rounded-md border-gray-300 text-sm focus:border-primary-500 focus:ring-primary-500">
                    <option value="error">{{ t('import.dataManagement.flow.review.collisionError') }}</option>
                    <option value="skip">{{ t('import.dataManagement.flow.review.collisionSkip') }}</option>
                    <option value="suffix">{{ t('import.dataManagement.flow.review.collisionSuffix') }}</option>
                  </select>
                </template>
              </div>

              <div class="rounded-xl border border-gray-200 p-4">
                <p class="mb-2 text-sm font-semibold text-gray-900">{{ t('import.dataManagement.flow.review.options') }}</p>
                <label class="flex items-center gap-2 py-1 text-sm text-gray-700">
                  <input v-model="skipDuplicates" type="checkbox" class="rounded border-gray-300 text-primary-600 focus:ring-primary-500" />
                  {{ t('import.dataManagement.flow.review.skipDuplicates') }}
                </label>
                <label class="flex items-center gap-2 py-1 text-sm text-gray-700">
                  <input v-model="continueOnError" type="checkbox" class="rounded border-gray-300 text-primary-600 focus:ring-primary-500" />
                  {{ t('import.dataManagement.flow.review.continueOnError') }}
                </label>
              </div>
            </div>

            <!-- STEP 4 — IMPORT (async fire-and-forget, matches the legacy wizard) -->
            <div v-else-if="step === 4" class="mt-6 flex min-h-[220px] flex-col items-center justify-center py-12 text-center">
              <template v-if="importing">
                <ArrowPathIcon class="h-8 w-8 animate-spin text-primary-600" aria-hidden="true" />
                <p class="mt-3 text-sm text-gray-500">{{ t('import.dataManagement.flow.importStep.starting') }}</p>
              </template>
              <template v-else-if="importStarted">
                <CheckCircleIcon class="h-12 w-12 text-green-500" aria-hidden="true" />
                <h3 class="mt-3 text-lg font-semibold text-gray-900">{{ t('import.dataManagement.flow.importStep.startedTitle') }}</h3>
                <p class="mt-1 max-w-md text-sm text-gray-500">{{ t('import.dataManagement.flow.importStep.startedBody', { type: typeName }) }}</p>
                <p class="mt-3 text-xs text-gray-400">{{ t('import.dataManagement.flow.importStep.startedAutoClose') }}</p>
              </template>
            </div>

            <!-- Footer -->
            <div class="mt-6 flex items-center justify-between border-t border-gray-200 pt-5">
              <button type="button" class="btn-ghost" @click="close">{{ t('import.dataManagement.flow.buttons.cancel') }}</button>
              <div class="flex items-center gap-3">
                <button v-if="step > 1 && step < 4" type="button" class="btn-ghost" @click="back">{{ t('import.dataManagement.flow.buttons.back') }}</button>
                <button
                  v-if="step === 1"
                  type="button"
                  class="btn-primary"
                  :disabled="!file"
                  @click="step = 2"
                >{{ t('import.dataManagement.flow.buttons.continue') }} →</button>
                <button
                  v-else-if="step === 2"
                  type="button"
                  class="btn-primary"
                  @click="step = 3"
                >{{ t('import.dataManagement.flow.buttons.continue') }} →</button>
                <button
                  v-else-if="step === 3"
                  type="button"
                  class="btn-primary"
                  @click="startImport"
                >{{ t('import.dataManagement.flow.buttons.startImport') }}</button>
                <button
                  v-else-if="step === 4"
                  type="button"
                  class="btn-primary"
                  :disabled="importing"
                  @click="close"
                >{{ t('import.dataManagement.flow.buttons.done') }}</button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Lease numbering confirm (preserved) -->
    <ImportConfirmNumbering :is-open="showNumberingConfirm" @confirm="onNumberingConfirm" @close="showNumberingConfirm = false" />
  </Teleport>
</template>

<script setup lang="ts">
import { ref, computed, watch, onBeforeUnmount } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ChevronRightIcon, CheckIcon, CheckCircleIcon, InformationCircleIcon,
  ArrowDownTrayIcon, ArrowPathIcon,
  UsersIcon, BuildingOffice2Icon, UserPlusIcon, DocumentTextIcon, CurrencyDollarIcon, UserGroupIcon,
  ClipboardDocumentListIcon, BuildingLibraryIcon, CloudArrowUpIcon, DocumentDuplicateIcon
} from '@heroicons/vue/24/outline'
import { importApi, type EntityType } from '@/services/importApi'
import TaxOpeningColumns from './TaxOpeningColumns.vue'
import type { ImportType } from '@/types/import'
import { useToast } from '@/composables/useToast'
import { useBulkImportRealtime } from '@/composables/useBulkImportRealtime'
import FileUploader from './FileUploader.vue'
import LegacyComboOptionsPanel from './LegacyComboOptionsPanel.vue'
import ImportConfirmNumbering from './ImportConfirmNumbering.vue'

const props = defineProps<{ isOpen: boolean; initialType?: ImportType }>()
const emit = defineEmits<{ 'update:isOpen': [boolean]; 'import-completed': [] }>()

const { t, te } = useI18n()
const toast = useToast()
const { subscribe, connect, isConnected } = useBulkImportRealtime()

const steps = ['upload', 'validate', 'review', 'import'] as const
const step = ref(1)
const selectedType = ref<ImportType | null>(props.initialType ?? null)
const file = ref<File | null>(null)

const ZIP_CAPABLE: ImportType[] = ['documents', 'renter_payments', 'owner_disbursements', 'expenses']
const FINANCIAL: ImportType[] = ['invoices', 'renter_payments', 'owner_disbursements', 'expenses', 'tax_records']
const LEASE: ImportType[] = ['leases', 'lease_onboarding']
// Import types that create legacy invoices: the standalone Invoices import and
// the renter_payments inline invoice block. (legacy_combo creates base entities
// only — no invoices — so the id-mode option isn't shown for it.)
const INVOICE_CREATING: ImportType[] = ['invoices', 'renter_payments']

const pickerTypes: { type: ImportType; icon: any }[] = [
  { type: 'owners', icon: UsersIcon },
  { type: 'properties_with_units', icon: BuildingOffice2Icon },
  { type: 'prospects', icon: UserPlusIcon },
  { type: 'lease_onboarding', icon: DocumentTextIcon },
  { type: 'invoices', icon: DocumentTextIcon },
  { type: 'renter_payments', icon: CurrencyDollarIcon },
  { type: 'owner_disbursements', icon: UserGroupIcon },
  { type: 'expenses', icon: ClipboardDocumentListIcon },
  { type: 'tax_records', icon: BuildingLibraryIcon },
  { type: 'legacy_combo', icon: CloudArrowUpIcon },
  { type: 'documents', icon: DocumentDuplicateIcon },
]

const isZipOnly = computed(() => selectedType.value === 'documents')
const supportsZip = computed(() => !!selectedType.value && ZIP_CAPABLE.includes(selectedType.value))
const isLegacy = computed(() => selectedType.value === 'legacy_combo')
const isLease = computed(() => !!selectedType.value && LEASE.includes(selectedType.value))
const isFinancial = computed(() => !!selectedType.value && FINANCIAL.includes(selectedType.value))
const createsInvoices = computed(() => !!selectedType.value && INVOICE_CREATING.includes(selectedType.value))
const hasTemplate = computed(() => !!selectedType.value && !isLegacy.value && !isZipOnly.value)

const acceptedFormats = computed(() =>
  isZipOnly.value ? '.zip,application/zip'
  : supportsZip.value ? '.csv,.zip,text/csv,application/zip'
  : '.csv,text/csv')
const maxSize = computed(() => (supportsZip.value ? 200 * 1024 * 1024 : 20 * 1024 * 1024))
const sizeLabel = computed(() => (supportsZip.value ? '200 MB' : '20 MB'))
const acceptedLabel = computed(() =>
  isZipOnly.value ? t('import.dataManagement.flow.upload.acceptedZip', { size: sizeLabel.value })
  : supportsZip.value ? t('import.dataManagement.flow.upload.acceptedCsvZip', { size: sizeLabel.value })
  : t('import.dataManagement.flow.upload.accepted', { size: sizeLabel.value }))

function cardTitle(type: ImportType): string {
  const k = `import.dataManagement.cards.${type}.title`
  const v = t(k)
  if (v !== k) return v
  const k2 = `import.types.${type}.label`
  const v2 = t(k2)
  return v2 === k2 ? type : v2
}
const typeName = computed(() => (selectedType.value ? cardTitle(selectedType.value) : ''))

// Included fields (from template metadata)
const includedFields = ref('')
async function loadTemplate() {
  includedFields.value = ''
  if (!selectedType.value || !hasTemplate.value) return
  try {
    const tpl = await importApi.getTemplate(selectedType.value as EntityType)
    const fields = [...(tpl.requiredFields || []), ...(tpl.optionalFields || [])]
    includedFields.value = fields.slice(0, 12).join(', ')
  } catch { /* template metadata optional */ }
}

function chooseType(type: ImportType) {
  selectedType.value = type
  step.value = 1
  loadTemplate()
}

// ---- Validate & import options ----
const skipDuplicates = ref(true)
const continueOnError = ref(true)
const paymentScheduleMode = ref<'generateAll' | 'skip' | 'fromDate'>('generateAll')
const generateFromDate = ref('')
const legacyDryRun = ref(false)
// Legacy-invoice id policy (only shown/sent for invoice-creating imports).
const legacyInvoiceIdMode = ref<'preserve' | 'regenerate'>('regenerate')
const onNumberCollision = ref<'error' | 'skip' | 'suffix'>('error')

// File size label for the Review step.
const fileSize = computed(() => {
  const b = file.value?.size ?? 0
  if (!b) return '—'
  if (b < 1024) return `${b} B`
  if (b < 1024 * 1024) return `${(b / 1024).toFixed(1)} KB`
  return `${(b / 1024 / 1024).toFixed(2)} MB`
})

// ---- Import step ----
const importing = ref(false)
const importStarted = ref(false)
const showNumberingConfirm = ref(false)

function startImport() {
  if (isLease.value) { showNumberingConfirm.value = true; return }
  proceedImport()
}
function onNumberingConfirm() {
  showNumberingConfirm.value = false
  proceedImport()
}
async function proceedImport() {
  step.value = 4
  await runImport()
}
async function runImport() {
  if (!file.value || !selectedType.value) return
  importing.value = true
  importStarted.value = false
  const fileName = file.value.name
  try {
    const res = await importApi.createImportJob({
      file: file.value,
      entityType: selectedType.value as EntityType,
      options: {
        skipDuplicates: skipDuplicates.value,
        continueOnError: continueOnError.value,
        ...(isLegacy.value ? {
          dryRun: legacyDryRun.value,
          skipPaymentSchedule: paymentScheduleMode.value === 'skip',
          generateScheduleFromDate: paymentScheduleMode.value === 'fromDate' ? generateFromDate.value : undefined,
        } : {}),
        ...(createsInvoices.value ? {
          legacyInvoiceIdMode: legacyInvoiceIdMode.value,
          onNumberCollision: legacyInvoiceIdMode.value === 'preserve' ? onNumberCollision.value : undefined,
        } : {}),
      },
    })
    // Async pattern (matches the legacy wizard): the backend accepts the job
    // (HTTP 202) and processes it in the background via NATS. We do NOT block
    // or poll here — confirm it started, toast, and let the operator leave.
    // A WebSocket subscription fires the completion toast; the durable record
    // lives in Import history.
    importStarted.value = true
    toast.info(
      t('import.toast.importStarted', { fileName }),
      t('import.toast.importStartedTitle'),
    )
    subscribeToJobUpdates(res.jobId, fileName)
    emit('import-completed')
    // Auto-dismiss: the job is queued and now tracked via the toast + the
    // completion WebSocket + Import history, so there's nothing to keep the
    // operator here for. Show the confirmation briefly, then close — no manual
    // "Done" click required (the button remains as a close-now affordance).
    scheduleAutoClose()
  } catch (e: any) {
    console.error('Import failed', e)
    toast.error(
      e?.message || t('import.toast.importFailed'),
      t('import.toast.importFailedTitle'),
    )
  } finally {
    importing.value = false
  }
}

// Fire the start toast + a completion/failure toast via the shared WebSocket,
// mirroring the legacy wizard so operators get feedback after they close.
function subscribeToJobUpdates(jobId: string, fileName: string) {
  if (!isConnected.value) connect()
  const unsubscribe = subscribe(jobId, (update: any) => {
    const status = update?.new_status
    if (status === 'completed') {
      const successCount = update.success_count || 0
      const failedCount = update.failed_count || 0
      if (failedCount > 0) {
        toast.warning(
          t('import.toast.importCompletedWithErrors', { fileName, successCount, failedCount }),
          t('import.toast.importCompletedTitle'),
        )
      } else {
        toast.success(
          t('import.toast.importCompleted', { fileName, count: successCount }),
          t('import.toast.importCompletedTitle'),
        )
      }
      emit('import-completed')
      unsubscribe()
    } else if (status === 'failed') {
      toast.error(
        t('import.toast.importJobFailed', { fileName, error: update?.message || t('import.toast.importFailed') }),
        t('import.toast.importFailedTitle'),
      )
      unsubscribe()
    }
  })
}

// ---- Downloads ----
async function downloadTemplate() {
  if (!selectedType.value) return
  try {
    const blob = await importApi.downloadTemplate(selectedType.value as EntityType)
    const nameKey = `import.types.${selectedType.value}.fileName`
    triggerDownload(blob, te(nameKey) ? t(nameKey) : `maagi-${selectedType.value}-template.csv`)
  } catch (e) { console.error('Template download failed', e) }
}
function triggerDownload(blob: Blob, name: string) {
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url; link.download = name
  document.body.appendChild(link); link.click(); document.body.removeChild(link)
  URL.revokeObjectURL(url)
}

// ---- Navigation ----
function back() { if (step.value > 1) step.value-- }

// Auto-close after an async import is queued (see runImport). Stored so a manual
// close / unmount cancels the pending timer.
let autoCloseTimer: ReturnType<typeof setTimeout> | null = null
const AUTO_CLOSE_MS = 1800
function scheduleAutoClose() {
  clearAutoClose()
  autoCloseTimer = setTimeout(() => { close() }, AUTO_CLOSE_MS)
}
function clearAutoClose() {
  if (autoCloseTimer) { clearTimeout(autoCloseTimer); autoCloseTimer = null }
}
onBeforeUnmount(clearAutoClose)

function close() {
  clearAutoClose()
  emit('update:isOpen', false)
}
function reset() {
  step.value = 1
  selectedType.value = props.initialType ?? null
  file.value = null
  importStarted.value = false
  importing.value = false
  skipDuplicates.value = true
  continueOnError.value = true
  paymentScheduleMode.value = 'generateAll'
  generateFromDate.value = ''
  legacyDryRun.value = false
  legacyInvoiceIdMode.value = 'regenerate'
  onNumberCollision.value = 'error'
  showNumberingConfirm.value = false
}

watch(() => props.isOpen, (open) => {
  if (open) {
    reset()
    if (selectedType.value) loadTemplate()
  }
})
watch(() => props.initialType, (ty) => { selectedType.value = ty ?? null })
</script>

<style scoped>
.btn-primary {
  @apply inline-flex items-center gap-1.5 rounded-lg bg-primary-600 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50;
}
.btn-ghost {
  @apply inline-flex items-center rounded-lg border border-gray-300 px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2;
}
</style>
