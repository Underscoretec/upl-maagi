<template>
  <TransitionRoot appear :show="isOpen" as="template">
    <Dialog as="div" @close="handleClose" class="relative z-50">
      <TransitionChild
        as="template"
        enter="duration-300 ease-out"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="duration-200 ease-in"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-black/30 backdrop-blur-sm" aria-hidden="true" />
      </TransitionChild>

      <div class="fixed inset-0 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4">
          <TransitionChild
            as="template"
            enter="duration-300 ease-out"
            enter-from="opacity-0 scale-95"
            enter-to="opacity-100 scale-100"
            leave="duration-200 ease-in"
            leave-from="opacity-100 scale-100"
            leave-to="opacity-0 scale-95"
          >
            <DialogPanel class="w-full max-w-4xl transform overflow-hidden rounded-2xl bg-white shadow-2xl transition-all">
              <!-- Header -->
              <div class="border-b border-gray-200 px-6 py-4">
                <div class="flex items-center justify-between">
                  <DialogTitle class="text-xl font-semibold text-gray-900">
                    {{ $t('import.wizard.title') }}
                  </DialogTitle>
                  <button
                    type="button"
                    @click="handleClose"
                    class="text-gray-400 hover:text-gray-500 transition-colors focus:outline-none focus:ring-2 focus:ring-blue-500 rounded"
                    :aria-label="$t('common.close')"
                  >
                    <XMarkIcon class="h-6 w-6" aria-hidden="true" />
                  </button>
                </div>

                <!-- Step Indicator -->
                <div class="mt-6">
                  <nav aria-label="Progress">
                    <ol class="flex items-center">
                      <li
                        v-for="(step, index) in steps"
                        :key="step.id"
                        :class="['relative flex-1', index !== steps.length - 1 && 'pr-8 sm:pr-20']"
                      >
                        <!-- Step Connector -->
                        <div
                          v-if="index !== steps.length - 1"
                          class="absolute top-9 left-[70%] right-[-30%] h-0.5"
                          :class="[
                            currentStepIndex > index
                              ? 'bg-blue-600'
                              : 'bg-gray-200'
                          ]"
                          aria-hidden="true"
                        />

                        <button
                          type="button"
                          @click="goToStep(index)"
                          :disabled="!canNavigateToStep(index)"
                          class="group relative flex items-center"
                          :aria-label="`${$t('import.wizard.step')} ${index + 1}: ${step.name}`"
                        >
                          <span class="flex items-center px-6 py-4 text-sm font-medium">
                            <span
                              :class="[
                                'flex-shrink-0 w-10 h-10 flex items-center justify-center rounded-full transition-colors',
                                currentStepIndex === index
                                  ? 'bg-blue-600'
                                  : currentStepIndex > index
                                  ? 'bg-blue-600'
                                  : 'bg-gray-200'
                              ]"
                            >
                              <CheckIcon
                                v-if="currentStepIndex > index"
                                class="w-6 h-6 text-white"
                                aria-hidden="true"
                              />
                              <span
                                v-else
                                :class="[
                                  currentStepIndex === index
                                    ? 'text-white'
                                    : 'text-gray-500'
                                ]"
                              >
                                {{ index + 1 }}
                              </span>
                            </span>
                            <span
                              :class="[
                                'ml-3 text-sm font-medium',
                                currentStepIndex === index
                                  ? 'text-blue-600'
                                  : currentStepIndex > index
                                  ? 'text-gray-900'
                                  : 'text-gray-500'
                              ]"
                            >
                              {{ step.name }}
                            </span>
                          </span>
                        </button>
                      </li>
                    </ol>
                  </nav>
                </div>
              </div>

              <!-- Content -->
              <div class="px-6 py-6 max-h-[calc(100vh-300px)] overflow-y-auto">
                <!-- Step 1: Select Import Type -->
                <div v-if="currentStep.id === 'select-type'" class="space-y-6">
                  <div>
                    <h3 class="text-lg font-medium text-gray-900 mb-4">
                      {{ $t('import.wizard.selectType.title') }}
                    </h3>
                    <p class="text-sm text-gray-500 mb-6">
                      {{ $t('import.wizard.selectType.description') }}
                    </p>
                  </div>

                  <!-- Data Import (CSV) Section -->
                  <div v-if="csvImportTypes.length > 0">
                    <h4 class="text-sm font-semibold text-gray-500 uppercase tracking-wider mb-3">
                      {{ $t('import.wizard.selectType.dataImportSection') }}
                    </h4>
                    <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                      <button
                        v-for="type in csvImportTypes"
                        :key="type.value"
                        type="button"
                        @click="selectImportType(type.value)"
                        :class="[
                          'relative rounded-lg border-2 p-6 text-left transition-all hover:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500',
                          selectedType === type.value
                            ? 'border-blue-600 bg-blue-50'
                            : 'border-gray-200 hover:bg-gray-50'
                        ]"
                      >
                        <div class="flex items-center justify-between">
                          <component :is="type.icon" class="h-8 w-8 text-blue-600" aria-hidden="true" />
                          <div
                            v-if="selectedType === type.value"
                            class="flex items-center justify-center w-6 h-6 rounded-full bg-blue-600"
                          >
                            <CheckIcon class="h-4 w-4 text-white" aria-hidden="true" />
                          </div>
                        </div>
                        <h4 class="mt-4 text-lg font-medium text-gray-900">
                          {{ type.label }}
                        </h4>
                        <p class="mt-2 text-sm text-gray-500">
                          {{ type.description }}
                        </p>
                      </button>
                    </div>
                  </div>

                  <!-- Document Import (ZIP) Section -->
                  <div v-if="zipImportTypes.length > 0">
                    <h4 class="text-sm font-semibold text-gray-500 uppercase tracking-wider mb-3">
                      {{ $t('import.wizard.selectType.documentImportSection') }}
                    </h4>
                    <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                      <button
                        v-for="type in zipImportTypes"
                        :key="type.value"
                        type="button"
                        @click="selectImportType(type.value)"
                        :class="[
                          'relative rounded-lg border-2 p-6 text-left transition-all hover:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500',
                          selectedType === type.value
                            ? 'border-blue-600 bg-blue-50'
                            : 'border-gray-200 hover:bg-gray-50'
                        ]"
                      >
                        <div class="flex items-center justify-between">
                          <component :is="type.icon" class="h-8 w-8 text-blue-600" aria-hidden="true" />
                          <div
                            v-if="selectedType === type.value"
                            class="flex items-center justify-center w-6 h-6 rounded-full bg-blue-600"
                          >
                            <CheckIcon class="h-4 w-4 text-white" aria-hidden="true" />
                          </div>
                        </div>
                        <h4 class="mt-4 text-lg font-medium text-gray-900">
                          {{ type.label }}
                        </h4>
                        <p class="mt-2 text-sm text-gray-500">
                          {{ type.description }}
                        </p>
                      </button>
                    </div>
                  </div>
                </div>

                <!-- Step 2: Download Template -->
                <div v-else-if="currentStep.id === 'download-template'" class="space-y-6">
                  <div>
                    <h3 class="text-lg font-medium text-gray-900 mb-4">
                      {{ $t('import.wizard.downloadTemplate.title') }}
                    </h3>
                    <p class="text-sm text-gray-500 mb-6">
                      {{ $t('import.wizard.downloadTemplate.description') }}
                    </p>
                  </div>

                  <div class="bg-blue-50 border border-blue-200 rounded-lg p-6">
                    <div class="flex items-start">
                      <InformationCircleIcon class="h-6 w-6 text-blue-600 flex-shrink-0 mt-0.5" aria-hidden="true" />
                      <div class="ml-3 flex-1">
                        <h4 class="text-sm font-medium text-blue-900">
                          {{ $t('import.wizard.downloadTemplate.infoTitle') }}
                        </h4>
                        <p class="mt-2 text-sm text-blue-800">
                          {{ $t('import.wizard.downloadTemplate.infoMessage') }}
                        </p>
                        <button
                          type="button"
                          @click="handleDownloadTemplate"
                          :disabled="importStore.isLoadingTemplates"
                          class="mt-4 btn-primary"
                          data-testid="import-download-template"
                        >
                          <ArrowDownTrayIcon class="h-5 w-5 mr-2" aria-hidden="true" />
                          {{ $t('import.wizard.downloadTemplate.button') }}
                        </button>
                      </div>
                    </div>
                  </div>

                  <TaxOpeningColumns v-if="selectedType === 'tax_records'" />

                  <div class="text-center">
                    <p class="text-sm text-gray-500">
                      {{ $t('import.wizard.downloadTemplate.skipMessage') }}
                    </p>
                  </div>
                </div>

                <!-- Step: ZIP Instructions (for document imports) -->
                <div v-else-if="currentStep.id === 'zip-instructions'" class="space-y-6">
                  <div>
                    <h3 class="text-lg font-medium text-gray-900 mb-4">
                      {{ $t('import.wizard.zipInstructions.title') }}
                    </h3>
                    <p class="text-sm text-gray-500 mb-6">
                      {{ $t('import.wizard.zipInstructions.description') }}
                    </p>
                  </div>

                  <!-- ZIP Structure Example -->
                  <div class="bg-gray-50 border border-gray-200 rounded-lg p-6">
                    <h4 class="text-sm font-medium text-gray-900 mb-3">
                      {{ $t('import.wizard.zipInstructions.structure') }}
                    </h4>
                    <pre class="text-sm text-gray-700 bg-white border border-gray-200 rounded p-4 font-mono whitespace-pre">{{ $t('import.wizard.zipInstructions.structureExample') }}</pre>
                  </div>

                  <!-- Manifest Columns -->
                  <div class="bg-blue-50 border border-blue-200 rounded-lg p-6">
                    <div class="flex items-start">
                      <InformationCircleIcon class="h-6 w-6 text-blue-600 flex-shrink-0 mt-0.5" aria-hidden="true" />
                      <div class="ml-3 flex-1">
                        <h4 class="text-sm font-medium text-blue-900">
                          {{ $t('import.wizard.zipInstructions.manifestColumns') }}
                        </h4>
                        <ul class="mt-2 text-sm text-blue-800 space-y-1">
                          <li>{{ $t('import.wizard.zipInstructions.requiredColumns') }}</li>
                          <li>{{ $t('import.wizard.zipInstructions.optionalColumns') }}</li>
                        </ul>
                        <p class="mt-2 text-sm text-blue-700">
                          {{ $t('import.wizard.zipInstructions.entityTypes') }}
                        </p>
                        <p class="mt-1 text-sm text-blue-700">
                          {{ $t('import.wizard.zipInstructions.maxSize') }}
                        </p>
                        <button
                          type="button"
                          @click="handleDownloadTemplate"
                          :disabled="importStore.isLoadingTemplates"
                          class="mt-4 btn-primary"
                        >
                          <ArrowDownTrayIcon class="h-5 w-5 mr-2" aria-hidden="true" />
                          {{ $t('import.wizard.zipInstructions.downloadManifest') }}
                        </button>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Step 3: Upload File -->
                <div v-else-if="currentStep.id === 'upload-file'" class="space-y-6">
                  <div>
                    <h3 class="text-lg font-medium text-gray-900 mb-4">
                      {{ isZipOnlyImport ? $t('import.fileUploader.titleZip') : $t('import.wizard.uploadFile.title') }}
                    </h3>
                    <p class="text-sm text-gray-500 mb-6">
                      {{ $t('import.wizard.uploadFile.description') }}
                    </p>
                  </div>

                  <FileUploader
                    v-model="uploadedFile"
                    :accepted-formats="fileAcceptedFormats"
                    :max-file-size="fileMaxSize"
                    @file-selected="handleFileSelected"
                    @file-removed="handleFileRemoved"
                  />

                  <!-- Lease resolution hint for renter payments + invoices -->
                  <div
                    v-if="selectedType === 'renter_payments' || selectedType === 'invoices'"
                    class="rounded-md bg-blue-50 p-3 mt-2"
                  >
                    <p class="text-sm text-blue-700">
                      <span class="font-medium">{{ $t('common.tip', 'Tip') }}:</span>
                      {{ $t('import.types.renter_payments.leaseResolutionHint') }}
                    </p>
                  </div>

                  <!-- Loading indicator while parsing CSV (not shown for ZIP imports) -->
                  <div v-if="isParsingCSV && !isZipOnlyImport" class="flex items-center justify-center py-4">
                    <svg class="animate-spin h-5 w-5 text-blue-600 mr-2" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                      <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                      <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                    </svg>
                    <span class="text-sm text-gray-600">{{ $t('import.wizard.uploadFile.parsing') }}</span>
                  </div>
                </div>

                <!-- Step: Map Columns (for tax imports) -->
                <div v-else-if="currentStep.id === 'map-columns'" class="space-y-6">
                  <FieldMapper
                    v-if="csvParseResult"
                    :source-headers="csvParseResult.headers"
                    :sample-rows="csvParseResult.sampleRows"
                    :entity-type="selectedType || 'tax_records'"
                    @update:mapping="handleMappingUpdate"
                    @update:options="handleMappingOptionsUpdate"
                    @validation-change="handleMappingValidationChange"
                  />
                </div>

                <!-- Step 4: Review & Start Import -->
                <div v-else-if="currentStep.id === 'review-import'" class="space-y-6">
                  <div>
                    <h3 class="text-lg font-medium text-gray-900 mb-4">
                      {{ $t('import.wizard.reviewImport.title') }}
                    </h3>
                    <p class="text-sm text-gray-500 mb-6">
                      {{ $t('import.wizard.reviewImport.description') }}
                    </p>
                  </div>

                  <div class="bg-gray-50 rounded-lg p-6 space-y-4">
                    <div class="grid grid-cols-2 gap-4">
                      <div>
                        <p class="text-sm font-medium text-gray-500">
                          {{ $t('import.wizard.reviewImport.importType') }}
                        </p>
                        <p class="mt-1 text-base font-medium text-gray-900">
                          {{ getImportTypeLabel(selectedType) }}
                        </p>
                      </div>
                      <div>
                        <p class="text-sm font-medium text-gray-500">
                          {{ $t('import.wizard.reviewImport.fileName') }}
                        </p>
                        <p class="mt-1 text-base font-medium text-gray-900 truncate">
                          {{ uploadedFile?.name }}
                        </p>
                      </div>
                      <div>
                        <p class="text-sm font-medium text-gray-500">
                          {{ $t('import.wizard.reviewImport.fileSize') }}
                        </p>
                        <p class="mt-1 text-base font-medium text-gray-900">
                          {{ uploadedFile ? formatFileSize(uploadedFile.size) : '-' }}
                        </p>
                      </div>
                    </div>
                  </div>

                  <!-- Legacy combo: payment schedule generation options -->
                  <LegacyComboOptionsPanel
                    v-if="selectedType === 'legacy_combo'"
                    v-model="paymentScheduleMode"
                    :from-date="paymentScheduleFromDate"
                    :dry-run="dryRun"
                    @update:from-date="paymentScheduleFromDate = $event"
                    @update:dry-run="dryRun = $event"
                  />

                  <!-- Info about async processing -->
                  <div class="bg-blue-50 border border-blue-200 rounded-lg p-4">
                    <div class="flex items-start">
                      <InformationCircleIcon class="h-6 w-6 text-blue-600 flex-shrink-0 mt-0.5" aria-hidden="true" />
                      <div class="ml-3">
                        <h4 class="text-sm font-medium text-blue-900">
                          {{ $t('import.wizard.reviewImport.asyncInfoTitle') }}
                        </h4>
                        <p class="mt-1 text-sm text-blue-800">
                          {{ $t('import.wizard.reviewImport.asyncInfoMessage') }}
                        </p>
                      </div>
                    </div>
                  </div>

                  <div class="bg-yellow-50 border border-yellow-200 rounded-lg p-4">
                    <div class="flex items-start">
                      <ExclamationTriangleIcon class="h-6 w-6 text-yellow-500 flex-shrink-0 mt-0.5" aria-hidden="true" />
                      <div class="ml-3">
                        <h4 class="text-sm font-medium text-yellow-800">
                          {{ $t('import.wizard.reviewImport.warningTitle') }}
                        </h4>
                        <p class="mt-1 text-sm text-yellow-700">
                          {{ $t('import.wizard.reviewImport.warningMessage') }}
                        </p>
                      </div>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Footer -->
              <div class="border-t border-gray-200 px-6 py-4 bg-gray-50">
                <div class="flex items-center justify-between">
                  <button
                    v-if="currentStepIndex > 0 && !isSubmitting"
                    type="button"
                    @click="previousStep"
                    class="btn-secondary"
                  >
                    <ChevronLeftIcon class="h-5 w-5 mr-2" aria-hidden="true" />
                    {{ $t('import.wizard.previous') }}
                  </button>
                  <div v-else></div>

                  <div class="flex space-x-3">
                    <button
                      v-if="!isSubmitting"
                      type="button"
                      @click="handleClose"
                      class="btn-secondary"
                    >
                      {{ $t('import.wizard.cancel') }}
                    </button>

                    <!-- Next button for steps before review -->
                    <button
                      v-if="showNextButton"
                      type="button"
                      @click="nextStep"
                      :disabled="!canProceed"
                      class="btn-primary"
                    >
                      {{ $t('import.wizard.next') }}
                      <ChevronRightIcon class="h-5 w-5 ml-2" aria-hidden="true" />
                    </button>

                    <!-- Start Import button on review step -->
                    <button
                      v-if="showStartImportButton"
                      type="button"
                      @click="handleStartImport"
                      :disabled="!canProceed || isSubmitting"
                      class="btn-primary"
                    >
                      <template v-if="isSubmitting">
                        <svg class="animate-spin -ml-1 mr-2 h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                        </svg>
                        {{ $t('import.wizard.starting') }}
                      </template>
                      <template v-else>
                        {{ $t('import.wizard.startImport') }}
                      </template>
                    </button>
                  </div>
                </div>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>

  <!-- Lease Numbering Confirmation Modal -->
  <ImportConfirmNumbering
    :is-open="showNumberingConfirm"
    @confirm="handleNumberingConfirmed"
    @close="handleNumberingConfirmClose"
  />
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionRoot,
  TransitionChild
} from '@headlessui/vue'
import {
  XMarkIcon,
  CheckIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ArrowDownTrayIcon,
  InformationCircleIcon,
  ExclamationTriangleIcon,
  HomeIcon,
  BuildingOfficeIcon,
  DocumentTextIcon as DocIcon,
  UserGroupIcon,
  BanknotesIcon,
  CircleStackIcon,
  ArchiveBoxIcon
} from '@heroicons/vue/24/outline'
import { useRouter } from 'vue-router'
import { useImportStore } from '@/stores/import'
import { useToast } from '@/composables/useToast'
import { useBulkImportRealtime } from '@/composables/useBulkImportRealtime'
import FileUploader from './FileUploader.vue'
import ImportProgress from './ImportProgress.vue'
import ImportConfirmNumbering from './ImportConfirmNumbering.vue'
import LegacyComboOptionsPanel from './LegacyComboOptionsPanel.vue'
import FieldMapper from '@/components/import/FieldMapper.vue'
import { parseCSVHeaders, type CSVParseResult } from '@/utils/csvParser'
import { headersMatchTemplate, formatMappingForBackend } from '@/utils/fieldMapping'
import TaxOpeningColumns from './TaxOpeningColumns.vue'
import type { ImportType } from '@/types/import'
import { leaseNumberingApi } from '@/services/leaseNumberingApi'

const { t, te } = useI18n()
const router = useRouter()
const importStore = useImportStore()
const toast = useToast()
const { subscribe, connect, isConnected } = useBulkImportRealtime()

// Props
interface Props {
  isOpen: boolean
  initialType?: ImportType
  allowedTypes?: ImportType[] // When provided, only shows these types in the selection
}

const props = withDefaults(defineProps<Props>(), {
  isOpen: false,
  allowedTypes: undefined
})

// Emits
const emit = defineEmits<{
  'update:isOpen': [value: boolean]
  'import-started': [jobId: string]
  'import-completed': [jobId: string]
}>()

// Component state
const currentStepIndex = ref(0)
const selectedType = ref<ImportType | null>(props.initialType || null)
const uploadedFile = ref<File | null>(null)
const isSubmitting = ref(false)

// Lease numbering confirmation modal state
const showNumberingConfirm = ref(false)

// Field mapping state (for tax imports)
const csvParseResult = ref<CSVParseResult | null>(null)
const fieldMapping = ref<Record<string, string>>({})
const mappingOptions = ref<{
  defaultTaxYear: number | null
  updateExisting: boolean
  skipNotFound: boolean
}>({
  defaultTaxYear: new Date().getFullYear(),
  updateExisting: false,
  skipNotFound: true
})
const isMappingValid = ref(false)
const isParsingCSV = ref(false)

// Legacy combo payment schedule options
const paymentScheduleMode = ref<'generateAll' | 'skip' | 'fromDate'>('generateAll')
const paymentScheduleFromDate = ref<string>('')
const dryRun = ref<boolean>(false)

// Types that support ZIP file uploads (with attachments)
const ZIP_SUPPORTED_TYPES = new Set(['documents', 'renter_payments', 'owner_disbursements', 'expenses'])

// Check if this is a ZIP-only import (documents) vs a hybrid CSV+ZIP import
const isZipOnlyImport = computed(() => selectedType.value === 'documents')
const supportsZip = computed(() => ZIP_SUPPORTED_TYPES.has(selectedType.value || ''))

// Computed accepted formats and max file size for the FileUploader
const fileAcceptedFormats = computed(() => {
  if (isZipOnlyImport.value) return '.zip,application/zip'
  if (supportsZip.value) return '.csv,.zip,text/csv,application/zip'
  return '.csv,text/csv'
})
const fileMaxSize = computed(() => {
  if (supportsZip.value) return 200 * 1024 * 1024 // 200MB for ZIP-capable types
  return 10 * 1024 * 1024 // 10MB for CSV-only
})

// Check if we should skip the type selection step (only one type allowed)
const shouldSkipTypeSelection = computed(() => {
  return props.allowedTypes && props.allowedTypes.length === 1
})

// Steps configuration - Simplified: removed validation step for non-blocking flow
// Using computed to ensure i18n is ready when translations are accessed
// Map-columns step is shown only for tax_records imports when headers don't match template
// Type selection step is skipped when only one type is allowed
const steps = computed(() => {
  const baseSteps: { id: string; name: string }[] = []

  // Only add type selection step if multiple types are available
  if (!shouldSkipTypeSelection.value) {
    baseSteps.push({ id: 'select-type', name: t('import.wizard.steps.selectType') })
  }

  // ZIP-only imports (documents) show "Instructions" instead of "Download Template"
  if (isZipOnlyImport.value) {
    baseSteps.push(
      { id: 'zip-instructions', name: t('import.wizard.steps.downloadTemplate') },
      { id: 'upload-file', name: t('import.wizard.steps.uploadFile') }
    )
  } else {
    baseSteps.push(
      { id: 'download-template', name: t('import.wizard.steps.downloadTemplate') },
      { id: 'upload-file', name: t('import.wizard.steps.uploadFile') }
    )

    // Add map-columns step for tax imports when mapping is needed
    if (showMappingStep.value) {
      baseSteps.push({ id: 'map-columns', name: t('import.wizard.steps.mapColumns') })
    }
  }

  baseSteps.push({ id: 'review-import', name: t('import.wizard.steps.reviewImport') })

  return baseSteps
})

// Determine if mapping step should be shown
const showMappingStep = computed(() => {
  // Only show for tax_records imports
  if (selectedType.value !== 'tax_records') return false

  // If CSV has been parsed and headers don't match template, show mapping
  if (csvParseResult.value) {
    return !headersMatchTemplate(csvParseResult.value.headers, 'tax_records')
  }

  // Default to showing mapping step for tax imports (until we parse the CSV)
  return true
})

const currentStep = computed(() => steps.value[currentStepIndex.value])

// All import types - Full list of supported import types
// Using computed to ensure i18n is ready when translations are accessed
const allImportTypes = computed(() => [
  {
    value: 'owners' as ImportType,
    label: t('import.types.owners.label'),
    description: t('import.types.owners.description'),
    icon: HomeIcon
  },
  {
    value: 'properties' as ImportType,
    label: t('import.types.properties.label'),
    description: t('import.types.properties.description'),
    icon: BuildingOfficeIcon
  },
  {
    value: 'properties_with_units' as ImportType,
    label: t('import.types.properties_with_units.label'),
    description: t('import.types.properties_with_units.description'),
    icon: BuildingOfficeIcon
  },
  {
    value: 'prospects' as ImportType,
    label: t('import.types.prospects.label'),
    description: t('import.types.prospects.description'),
    icon: UserGroupIcon
  },
  {
    value: 'renters' as ImportType,
    label: t('import.types.renters.label'),
    description: t('import.types.renters.description'),
    icon: UserGroupIcon
  },
  {
    value: 'leases' as ImportType,
    label: t('import.types.leases.label'),
    description: t('import.types.leases.description'),
    icon: DocIcon
  },
  {
    value: 'lease_onboarding' as ImportType,
    label: t('import.types.lease_onboarding.label'),
    description: t('import.types.lease_onboarding.description'),
    icon: DocIcon
  },
  {
    value: 'tax_records' as ImportType,
    label: t('import.types.tax_records.label'),
    description: t('import.types.tax_records.description'),
    icon: BanknotesIcon
  },
  {
    value: 'legacy_combo' as ImportType,
    label: t('import.types.legacy_combo.label'),
    description: t('import.types.legacy_combo.description'),
    icon: CircleStackIcon
  },
  {
    value: 'invoices' as ImportType,
    label: t('import.types.invoices.label'),
    description: t('import.types.invoices.description'),
    icon: DocIcon
  },
  {
    value: 'renter_payments' as ImportType,
    label: t('import.types.renter_payments.label'),
    description: t('import.types.renter_payments.description'),
    icon: BanknotesIcon
  },
  {
    value: 'owner_disbursements' as ImportType,
    label: t('import.types.owner_disbursements.label'),
    description: t('import.types.owner_disbursements.description'),
    icon: BanknotesIcon
  },
  {
    value: 'expenses' as ImportType,
    label: t('import.types.expenses.label'),
    description: t('import.types.expenses.description'),
    icon: BanknotesIcon
  },
  {
    value: 'documents' as ImportType,
    label: t('import.types.documents.label'),
    description: t('import.types.documents.description'),
    icon: ArchiveBoxIcon
  }
])

// Filtered import types - If allowedTypes prop is provided, only show those types
const importTypes = computed(() => {
  if (props.allowedTypes && props.allowedTypes.length > 0) {
    return allImportTypes.value.filter(type => props.allowedTypes!.includes(type.value))
  }
  return allImportTypes.value
})

// Split import types into CSV data imports and ZIP document imports for section headers
// Hybrid types (renter_payments, owner_disbursements) go in the CSV section since they're primarily data imports
const csvImportTypes = computed(() => importTypes.value.filter(t => t.value !== 'documents'))
const zipImportTypes = computed(() => importTypes.value.filter(t => t.value === 'documents'))

// Computed
const canProceed = computed(() => {
  switch (currentStep.value.id) {
    case 'select-type':
      return selectedType.value !== null
    case 'download-template':
    case 'zip-instructions':
      return true
    case 'upload-file':
      return uploadedFile.value !== null && !isParsingCSV.value
    case 'map-columns':
      return isMappingValid.value
    case 'review-import':
      return !isSubmitting.value
    default:
      return false
  }
})

const showNextButton = computed(() => {
  // Show next button for all steps except the last one (review-import)
  return currentStepIndex.value < steps.value.length - 1
})

const showStartImportButton = computed(() => {
  // Show start import button only on the review-import step
  return currentStep.value.id === 'review-import'
})

// Methods
function selectImportType(type: ImportType) {
  selectedType.value = type
}

function getImportTypeLabel(type: ImportType | null): string {
  if (!type) return ''
  const importType = importTypes.value.find(t => t.value === type)
  return importType?.label || ''
}

function formatFileSize(bytes: number): string {
  if (bytes < 1024) return bytes + ' B'
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB'
  return (bytes / (1024 * 1024)).toFixed(1) + ' MB'
}

function canNavigateToStep(index: number): boolean {
  // Can only navigate to completed steps or current step
  return index <= currentStepIndex.value
}

function goToStep(index: number) {
  if (canNavigateToStep(index)) {
    currentStepIndex.value = index
  }
}

async function nextStep() {
  if (!canProceed.value) return
  currentStepIndex.value++
}

function previousStep() {
  if (currentStepIndex.value > 0) {
    currentStepIndex.value--
  }
}

async function handleDownloadTemplate() {
  if (!selectedType.value) return

  try {
    const nameKey = `import.types.${selectedType.value}.fileName`
    await importStore.downloadTemplate(selectedType.value, te(nameKey) ? t(nameKey) : undefined)
  } catch (error) {
    console.error('Failed to download template:', error)
  }
}

async function handleFileSelected(file: File) {
  uploadedFile.value = file

  // Skip CSV parsing for ZIP files and ZIP-only imports
  if (isZipOnlyImport.value || file.name.endsWith('.zip')) return

  // Parse CSV headers for tax imports to determine if mapping is needed
  if (selectedType.value === 'tax_records') {
    isParsingCSV.value = true
    try {
      csvParseResult.value = await parseCSVHeaders(file)
      console.log('[BulkImportWizard] Parsed CSV headers:', csvParseResult.value.headers)

      // Check if headers match expected template
      if (headersMatchTemplate(csvParseResult.value.headers, 'tax_records')) {
        console.log('[BulkImportWizard] Headers match template, skipping mapping step')
        // Set mapping valid since headers match
        isMappingValid.value = true
      } else {
        console.log('[BulkImportWizard] Headers do not match template, mapping step required')
        // Wait for user to complete mapping
        isMappingValid.value = false
      }
    } catch (error) {
      console.error('[BulkImportWizard] Failed to parse CSV:', error)
      toast.error(t('import.errors.csvParseFailed'))
      csvParseResult.value = null
    } finally {
      isParsingCSV.value = false
    }
  }
}

function handleFileRemoved() {
  uploadedFile.value = null
  csvParseResult.value = null
  fieldMapping.value = {}
  isMappingValid.value = false
}

// Field mapping handlers
function handleMappingUpdate(mapping: Record<string, string>) {
  fieldMapping.value = mapping
}

function handleMappingOptionsUpdate(options: typeof mappingOptions.value) {
  mappingOptions.value = options
}

function handleMappingValidationChange(valid: boolean) {
  isMappingValid.value = valid
}

/**
 * Start import job - Non-blocking async pattern
 *
 * 1. Call createImportJob API (returns 202 Accepted)
 * 2. Show toast notification to user
 * 3. Close wizard immediately - don't block user
 * 4. Subscribe to WebSocket for real-time status updates
 * 5. Show toast when job completes or fails
 */
// Lease import types that require numbering scheme confirmation
const LEASE_IMPORT_TYPES = new Set<ImportType>(['leases', 'lease_onboarding', 'legacy_combo'])

async function handleStartImport() {
  if (!uploadedFile.value || !selectedType.value) return

  // For lease-related imports, check if the numbering scheme has been confirmed
  if (LEASE_IMPORT_TYPES.has(selectedType.value)) {
    try {
      const scheme = await leaseNumberingApi.getActiveScheme()
      if (!scheme.confirmed) {
        showNumberingConfirm.value = true
        return
      }
    } catch {
      // If we can't fetch the scheme, show the confirmation modal to be safe
      showNumberingConfirm.value = true
      return
    }
  }

  await doStartImport()
}

async function handleNumberingConfirmed() {
  showNumberingConfirm.value = false
  await doStartImport()
}

function handleNumberingConfirmClose() {
  showNumberingConfirm.value = false
}

async function doStartImport() {
  if (!uploadedFile.value || !selectedType.value) return

  isSubmitting.value = true
  const fileName = uploadedFile.value.name

  try {
    // Build import options
    const options: Record<string, any> = {
      skipDuplicates: true,
      continueOnError: true
    }

    // Add field mapping for tax imports
    if (selectedType.value === 'tax_records' && Object.keys(fieldMapping.value).length > 0) {
      options.fieldMapping = formatMappingForBackend(fieldMapping.value)
      options.defaultTaxYear = mappingOptions.value.defaultTaxYear
      options.updateExisting = mappingOptions.value.updateExisting
      options.skipNotFound = mappingOptions.value.skipNotFound
    }

    // Add payment schedule options for legacy combo imports
    if (selectedType.value === 'legacy_combo') {
      if (paymentScheduleMode.value === 'skip') {
        options.skipPaymentSchedule = true
      } else if (paymentScheduleMode.value === 'fromDate' && paymentScheduleFromDate.value) {
        options.generateScheduleFromDate = paymentScheduleFromDate.value
      }
      // 'generateAll' emits NEITHER key — preserves backward compatibility
      if (dryRun.value) {
        options.dryRun = true
      }
    }

    const result = await importStore.startImportJob(
      uploadedFile.value,
      selectedType.value,
      options
    )

    // Show toast notification
    toast.info(
      t('import.toast.importStarted', {
        fileName: fileName,
        entityType: getImportTypeLabel(selectedType.value)
      }),
      t('import.toast.importStartedTitle')
    )

    // Emit event for parent components
    emit('import-started', result.jobId)

    // Close wizard immediately - non-blocking
    emit('update:isOpen', false)

    // Reset wizard after animation completes
    setTimeout(resetWizard, 300)

    // Subscribe to WebSocket for real-time job status updates
    subscribeToJobUpdates(result.jobId, fileName)

  } catch (error: any) {
    toast.error(
      error.message || t('import.toast.importFailed'),
      t('import.toast.importFailedTitle')
    )
    console.error('Import failed:', error)
  } finally {
    isSubmitting.value = false
  }
}

/**
 * Subscribe to WebSocket for real-time job status updates
 * Shows toast notification when job completes or fails
 */
function subscribeToJobUpdates(jobId: string, fileName: string) {
  // Ensure WebSocket is connected
  if (!isConnected.value) {
    connect()
  }

  // Subscribe to job-specific updates
  const unsubscribe = subscribe(jobId, (update) => {
    console.log('[BulkImportWizard] Received job update:', update)

    const status = update.new_status

    if (status === 'completed') {
      const successCount = update.success_count || 0
      const failedCount = update.failed_count || 0

      if (failedCount > 0) {
        // Show warning toast with action to view errors
        toast.warning(
          t('import.toast.importCompletedWithErrors', {
            fileName,
            successCount,
            failedCount
          }),
          t('import.toast.importCompletedTitle'),
          {
            duration: 10000, // Show longer for errors
            action: {
              label: t('import.toast.viewErrors'),
              onClick: () => navigateToImportHistory(jobId)
            }
          }
        )
      } else {
        toast.success(
          t('import.toast.importCompleted', {
            fileName,
            count: successCount
          }),
          t('import.toast.importCompletedTitle')
        )
      }
      emit('import-completed', jobId)
      unsubscribe() // Clean up subscription
    }

    if (status === 'failed') {
      const errorMsg = update.message || t('import.toast.importFailed')
      toast.error(
        t('import.toast.importJobFailed', { fileName, error: errorMsg }),
        t('import.toast.importFailedTitle'),
        {
          duration: 10000,
          action: {
            label: t('import.toast.viewErrors'),
            onClick: () => navigateToImportHistory(jobId)
          }
        }
      )
      unsubscribe() // Clean up subscription
    }
  })

  // Set a timeout to unsubscribe if no updates received (fallback)
  setTimeout(() => {
    // Check if job is still being tracked (subscription still active)
    // If we haven't received a terminal status after 5 minutes, warn user
    console.log('[BulkImportWizard] Timeout reached for job:', jobId)
  }, 5 * 60 * 1000) // 5 minutes
}

/**
 * Navigate to Import History page to view job details and errors
 */
function navigateToImportHistory(jobId: string) {
  router.push({ name: 'import-history', query: { jobId } })
}

function handleClose() {
  if (!isSubmitting.value) {
    emit('update:isOpen', false)
    // Reset wizard after animation completes
    setTimeout(resetWizard, 300)
  }
}

function resetWizard() {
  currentStepIndex.value = 0
  selectedType.value = props.initialType || null
  uploadedFile.value = null
  isSubmitting.value = false
  // Reset field mapping state
  csvParseResult.value = null
  fieldMapping.value = {}
  mappingOptions.value = {
    defaultTaxYear: new Date().getFullYear(),
    updateExisting: false,
    skipNotFound: true
  }
  isMappingValid.value = false
  isParsingCSV.value = false
  // Reset legacy combo payment schedule state
  paymentScheduleMode.value = 'generateAll'
  paymentScheduleFromDate.value = ''
  dryRun.value = false
  importStore.reset()
}

// Watch for initial type changes
watch(() => props.initialType, (newType) => {
  if (newType) {
    selectedType.value = newType
  }
})

// Auto-select when only one type is allowed
watch(() => props.allowedTypes, (newAllowedTypes) => {
  if (newAllowedTypes && newAllowedTypes.length === 1) {
    selectedType.value = newAllowedTypes[0]
  }
}, { immediate: true })
</script>

<style scoped>
.btn-primary {
  @apply inline-flex items-center px-4 py-2 text-sm font-medium text-white bg-blue-600 hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed rounded-md transition-colors focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2;
}

.btn-secondary {
  @apply inline-flex items-center px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 hover:bg-gray-50 rounded-md transition-colors focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2;
}
</style>
