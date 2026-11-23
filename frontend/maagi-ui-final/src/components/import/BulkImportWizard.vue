<template>
  <TransitionRoot appear :show="isOpen" as="template">
    <Dialog as="div" @close="handleClose" class="relative z-50">
      <TransitionChild as="template" enter="duration-300 ease-out" enter-from="opacity-0" enter-to="opacity-100" leave="duration-200 ease-in" leave-from="opacity-100" leave-to="opacity-0">
        <div class="fixed inset-0 bg-zinc-900/40 backdrop-blur-sm" aria-hidden="true" />
      </TransitionChild>

      <div class="fixed inset-0 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4">
          <TransitionChild as="template" enter="duration-300 ease-out" enter-from="opacity-0 scale-95" enter-to="opacity-100 scale-100" leave="duration-200 ease-in" leave-from="opacity-100 scale-100" leave-to="opacity-0 scale-95">
            <DialogPanel class="w-full max-w-4xl transform overflow-hidden rounded-2xl bg-card shadow-2xl transition-all">
              <!-- Header -->
              <div class="border-b border-slate-200/70 dark:border-slate-700/60 px-6 py-4">
                <div class="flex items-center justify-between">
                  <DialogTitle class="text-xl font-semibold text-foreground">
                    {{ t('import.wizard.title') }}
                  </DialogTitle>
                  <button type="button" @click="handleClose" class="text-muted-foreground hover:text-foreground transition-colors focus:outline-none focus:ring-2 focus:ring-primary rounded" :aria-label="t('common.close', 'Close')">
                    <XMarkIcon class="h-6 w-6" aria-hidden="true" />
                  </button>
                </div>

                <!-- Step Indicator (circle on top, label below, connectors centered) -->
                <div class="mt-6">
                  <nav aria-label="Progress">
                    <ol class="flex items-start">
                      <template v-for="(step, index) in steps" :key="step.id">
                        <li class="flex flex-col items-center flex-1 min-w-0 px-1">
                          <button
                            type="button"
                            @click="goToStep(index)"
                            :disabled="!canNavigateToStep(index)"
                            class="flex flex-col items-center group focus:outline-none w-full"
                            :aria-label="`${t('import.wizard.step')} ${index + 1}: ${step.name}`"
                          >
                            <span
                              :class="[
                                'relative z-10 flex items-center justify-center w-10 h-10 rounded-full transition-colors shadow-sm',
                                currentStepIndex === index
                                  ? 'bg-primary ring-4 ring-primary/15'
                                  : currentStepIndex > index
                                    ? 'bg-primary'
                                    : 'bg-slate-200 dark:bg-slate-700',
                              ]"
                            >
                              <CheckIcon v-if="currentStepIndex > index" class="w-5 h-5 text-white" aria-hidden="true" />
                              <span
                                v-else
                                class="text-sm font-semibold"
                                :class="[currentStepIndex === index ? 'text-white' : 'text-muted-foreground']"
                              >{{ index + 1 }}</span>
                            </span>
                            <span
                              :class="[
                                'mt-2 text-xs sm:text-sm font-medium text-center leading-tight',
                                currentStepIndex === index
                                  ? 'text-primary'
                                  : currentStepIndex > index
                                    ? 'text-foreground'
                                    : 'text-muted-foreground',
                              ]"
                            >
                              {{ step.name }}
                            </span>
                          </button>
                        </li>
                        <li
                          v-if="index !== steps.length - 1"
                          aria-hidden="true"
                          class="flex-1 h-0.5 mt-5 rounded-full"
                          :class="[currentStepIndex > index ? 'bg-primary' : 'bg-slate-200 dark:bg-slate-700']"
                        />
                      </template>
                    </ol>
                  </nav>
                </div>
              </div>

              <!-- Content -->
              <div class="px-6 py-6 max-h-[calc(100vh-300px)] overflow-y-auto">
                <!-- Step 1: Select Import Type -->
                <div v-if="currentStep.id === 'select-type'" class="space-y-6">
                  <div>
                    <h3 class="text-lg font-semibold text-foreground mb-4">{{ t('import.wizard.selectType.title') }}</h3>
                    <p class="text-sm text-muted-foreground mb-6">{{ t('import.wizard.selectType.description') }}</p>
                  </div>

                  <div v-if="csvImportTypes.length > 0">
                    <h4 class="text-xs font-bold text-slate-400 uppercase tracking-widest mb-3">{{ t('import.wizard.selectType.dataImportSection') }}</h4>
                    <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                      <button v-for="type in csvImportTypes" :key="type.value" type="button" @click="selectImportType(type.value)" :class="['relative rounded-xl border-2 p-6 text-left transition-all hover:border-primary/50 focus:outline-none focus:ring-2 focus:ring-primary/50', selectedType === type.value ? 'border-primary bg-primary/5' : 'border-slate-200 dark:border-slate-700 hover:bg-slate-50 dark:hover:bg-slate-800/40']">
                        <div class="flex items-center justify-between">
                          <component :is="type.icon" class="h-8 w-8 text-primary" aria-hidden="true" />
                          <div v-if="selectedType === type.value" class="flex items-center justify-center w-6 h-6 rounded-full bg-primary">
                            <CheckIcon class="h-4 w-4 text-white" aria-hidden="true" />
                          </div>
                        </div>
                        <h4 class="mt-4 text-base font-semibold text-foreground">{{ type.label }}</h4>
                        <p class="mt-2 text-sm text-muted-foreground">{{ type.description }}</p>
                      </button>
                    </div>
                  </div>

                  <div v-if="zipImportTypes.length > 0">
                    <h4 class="text-xs font-bold text-slate-400 uppercase tracking-widest mb-3">{{ t('import.wizard.selectType.documentImportSection') }}</h4>
                    <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                      <button v-for="type in zipImportTypes" :key="type.value" type="button" @click="selectImportType(type.value)" :class="['relative rounded-xl border-2 p-6 text-left transition-all hover:border-primary/50 focus:outline-none focus:ring-2 focus:ring-primary/50', selectedType === type.value ? 'border-primary bg-primary/5' : 'border-slate-200 dark:border-slate-700 hover:bg-slate-50 dark:hover:bg-slate-800/40']">
                        <div class="flex items-center justify-between">
                          <component :is="type.icon" class="h-8 w-8 text-primary" aria-hidden="true" />
                          <div v-if="selectedType === type.value" class="flex items-center justify-center w-6 h-6 rounded-full bg-primary">
                            <CheckIcon class="h-4 w-4 text-white" aria-hidden="true" />
                          </div>
                        </div>
                        <h4 class="mt-4 text-base font-semibold text-foreground">{{ type.label }}</h4>
                        <p class="mt-2 text-sm text-muted-foreground">{{ type.description }}</p>
                      </button>
                    </div>
                  </div>
                </div>

                <!-- Step 2: Download Template -->
                <div v-else-if="currentStep.id === 'download-template'" class="space-y-6">
                  <div>
                    <h3 class="text-lg font-semibold text-foreground mb-4">{{ t('import.wizard.downloadTemplate.title') }}</h3>
                    <p class="text-sm text-muted-foreground mb-6">{{ t('import.wizard.downloadTemplate.description') }}</p>
                  </div>

                  <div class="bg-primary-50/60 dark:bg-primary-900/10 border border-primary-200/60 dark:border-primary-800/40 rounded-xl p-6">
                    <div class="flex items-start">
                      <InformationCircleIcon class="h-6 w-6 text-primary flex-shrink-0 mt-0.5" aria-hidden="true" />
                      <div class="ml-3 flex-1">
                        <h4 class="text-sm font-semibold text-primary-900 dark:text-primary-200">{{ t('import.wizard.downloadTemplate.infoTitle') }}</h4>
                        <p class="mt-2 text-sm text-primary-800 dark:text-primary-300">{{ t('import.wizard.downloadTemplate.infoMessage') }}</p>
                        <button type="button" @click="handleDownloadTemplate" :disabled="isDownloadingTemplate" class="mt-4 inline-flex items-center gap-2 px-4 py-2 text-sm font-semibold text-white bg-primary hover:bg-primary/90 disabled:opacity-50 disabled:cursor-not-allowed rounded-lg shadow-sm">
                          <ArrowDownTrayIcon class="h-5 w-5 mr-2" aria-hidden="true" />
                          {{ t('import.wizard.downloadTemplate.button') }}
                        </button>
                      </div>
                    </div>
                  </div>

                  <div class="text-center">
                    <p class="text-sm text-muted-foreground">{{ t('import.wizard.downloadTemplate.skipMessage') }}</p>
                  </div>
                </div>

                <!-- Step: ZIP Instructions -->
                <div v-else-if="currentStep.id === 'zip-instructions'" class="space-y-6">
                  <div>
                    <h3 class="text-lg font-semibold text-foreground mb-4">{{ t('import.wizard.zipInstructions.title') }}</h3>
                    <p class="text-sm text-muted-foreground mb-6">{{ t('import.wizard.zipInstructions.description') }}</p>
                  </div>

                  <div class="bg-slate-50 dark:bg-slate-800/40 border border-slate-200 dark:border-slate-700 rounded-xl p-6">
                    <h4 class="text-sm font-semibold text-foreground mb-3">{{ t('import.wizard.zipInstructions.structure') }}</h4>
                    <pre class="text-sm text-foreground bg-card border border-slate-200 dark:border-slate-700 rounded-lg p-4 font-mono whitespace-pre">{{ t('import.wizard.zipInstructions.structureExample') }}</pre>
                  </div>

                  <div class="bg-primary-50/60 dark:bg-primary-900/10 border border-primary-200/60 dark:border-primary-800/40 rounded-xl p-6">
                    <div class="flex items-start">
                      <InformationCircleIcon class="h-6 w-6 text-primary flex-shrink-0 mt-0.5" aria-hidden="true" />
                      <div class="ml-3 flex-1">
                        <h4 class="text-sm font-semibold text-primary-900 dark:text-primary-200">{{ t('import.wizard.zipInstructions.manifestColumns') }}</h4>
                        <ul class="mt-2 text-sm text-primary-800 dark:text-primary-300 space-y-1">
                          <li>{{ t('import.wizard.zipInstructions.requiredColumns') }}</li>
                          <li>{{ t('import.wizard.zipInstructions.optionalColumns') }}</li>
                        </ul>
                        <p class="mt-2 text-sm text-primary-700 dark:text-primary-300">{{ t('import.wizard.zipInstructions.entityTypes') }}</p>
                        <p class="mt-1 text-sm text-primary-700 dark:text-primary-300">{{ t('import.wizard.zipInstructions.maxSize') }}</p>
                        <button type="button" @click="handleDownloadTemplate" :disabled="isDownloadingTemplate" class="mt-4 inline-flex items-center gap-2 px-4 py-2 text-sm font-semibold text-white bg-primary hover:bg-primary/90 disabled:opacity-50 rounded-lg shadow-sm">
                          <ArrowDownTrayIcon class="h-5 w-5 mr-2" aria-hidden="true" />
                          {{ t('import.wizard.zipInstructions.downloadManifest') }}
                        </button>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Step 3: Upload File -->
                <div v-else-if="currentStep.id === 'upload-file'" class="space-y-6">
                  <div>
                    <h3 class="text-lg font-semibold text-foreground mb-4">
                      {{ isZipOnlyImport ? t('import.fileUploader.titleZip') : t('import.wizard.uploadFile.title') }}
                    </h3>
                    <p class="text-sm text-muted-foreground mb-6">{{ t('import.wizard.uploadFile.description') }}</p>
                  </div>

                  <FileUploader
                    v-model="uploadedFile"
                    :accepted-formats="fileAcceptedFormats"
                    :max-file-size="fileMaxSize"
                    @file-selected="handleFileSelected"
                    @file-removed="handleFileRemoved"
                  />

                  <div v-if="selectedType === 'renter_payments'" class="flex items-start gap-3 rounded-xl bg-primary-50/60 dark:bg-primary-900/10 border border-primary-200/60 dark:border-primary-800/40 px-4 py-3">
                    <InformationCircleIcon class="h-5 w-5 text-primary flex-shrink-0 mt-0.5" aria-hidden="true" />
                    <p class="text-sm text-primary-800 dark:text-primary-200">
                      <span class="font-semibold">{{ t('common.tip', 'Tip') }}:</span>
                      {{ t('import.types.renter_payments.leaseResolutionHint') }}
                    </p>
                  </div>
                </div>

                <!-- Step 4: Review & Start Import -->
                <div v-else-if="currentStep.id === 'review-import'" class="space-y-6">
                  <div>
                    <h3 class="text-lg font-semibold text-foreground mb-4">{{ t('import.wizard.reviewImport.title') }}</h3>
                    <p class="text-sm text-muted-foreground mb-6">{{ t('import.wizard.reviewImport.description') }}</p>
                  </div>

                  <div class="bg-slate-50 dark:bg-slate-800/40 border border-slate-200/70 dark:border-slate-700/60 rounded-xl p-6 space-y-4">
                    <div class="grid grid-cols-2 gap-4">
                      <div>
                        <p class="text-xs font-bold text-slate-400 uppercase tracking-widest">{{ t('import.wizard.reviewImport.importType') }}</p>
                        <p class="mt-1 text-base font-semibold text-foreground">{{ getImportTypeLabel(selectedType) }}</p>
                      </div>
                      <div>
                        <p class="text-xs font-bold text-slate-400 uppercase tracking-widest">{{ t('import.wizard.reviewImport.fileName') }}</p>
                        <p class="mt-1 text-base font-semibold text-foreground truncate">{{ uploadedFile?.name }}</p>
                      </div>
                      <div>
                        <p class="text-xs font-bold text-slate-400 uppercase tracking-widest">{{ t('import.wizard.reviewImport.fileSize') }}</p>
                        <p class="mt-1 text-base font-semibold text-foreground">{{ uploadedFile ? formatFileSize(uploadedFile.size) : '-' }}</p>
                      </div>
                    </div>
                  </div>

                  <div class="bg-primary-50/60 dark:bg-primary-900/10 border border-primary-200/60 dark:border-primary-800/40 rounded-xl p-4">
                    <div class="flex items-start">
                      <InformationCircleIcon class="h-6 w-6 text-primary flex-shrink-0 mt-0.5" aria-hidden="true" />
                      <div class="ml-3">
                        <h4 class="text-sm font-semibold text-primary-900 dark:text-primary-200">{{ t('import.wizard.reviewImport.asyncInfoTitle') }}</h4>
                        <p class="mt-1 text-sm text-primary-800 dark:text-primary-300">{{ t('import.wizard.reviewImport.asyncInfoMessage') }}</p>
                      </div>
                    </div>
                  </div>

                  <div class="bg-amber-50 dark:bg-amber-900/10 border border-amber-200 dark:border-amber-800/40 rounded-xl p-4">
                    <div class="flex items-start">
                      <ExclamationTriangleIcon class="h-6 w-6 text-amber-600 dark:text-amber-400 flex-shrink-0 mt-0.5" aria-hidden="true" />
                      <div class="ml-3">
                        <h4 class="text-sm font-semibold text-amber-900 dark:text-amber-200">{{ t('import.wizard.reviewImport.warningTitle') }}</h4>
                        <p class="mt-1 text-sm text-amber-800 dark:text-amber-300">{{ t('import.wizard.reviewImport.warningMessage') }}</p>
                      </div>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Footer -->
              <div class="border-t border-slate-200/70 dark:border-slate-700/60 px-6 py-4 bg-slate-50/60 dark:bg-slate-800/40">
                <div class="flex items-center justify-between">
                  <button v-if="currentStepIndex > 0 && !isSubmitting" type="button" @click="previousStep" class="inline-flex items-center px-4 py-2 text-sm font-semibold text-foreground bg-card border border-slate-300 dark:border-slate-700 hover:bg-slate-50 dark:hover:bg-slate-800 rounded-lg transition-colors">
                    <ChevronLeftIcon class="h-5 w-5 mr-2" aria-hidden="true" />
                    {{ t('import.wizard.previous') }}
                  </button>
                  <div v-else></div>

                  <div class="flex space-x-3">
                    <button v-if="!isSubmitting" type="button" @click="handleClose" class="inline-flex items-center px-4 py-2 text-sm font-semibold text-foreground bg-card border border-slate-300 dark:border-slate-700 hover:bg-slate-50 dark:hover:bg-slate-800 rounded-lg transition-colors">
                      {{ t('import.wizard.cancel') }}
                    </button>

                    <button v-if="showNextButton" type="button" @click="nextStep" :disabled="!canProceed" class="inline-flex items-center px-4 py-2 text-sm font-semibold text-white bg-primary hover:bg-primary/90 disabled:opacity-50 disabled:cursor-not-allowed rounded-lg shadow-sm transition-colors">
                      {{ t('import.wizard.next') }}
                      <ChevronRightIcon class="h-5 w-5 ml-2" aria-hidden="true" />
                    </button>

                    <button v-if="showStartImportButton" type="button" @click="handleStartImport" :disabled="!canProceed || isSubmitting" class="inline-flex items-center px-4 py-2 text-sm font-semibold text-white bg-primary hover:bg-primary/90 disabled:opacity-50 disabled:cursor-not-allowed rounded-lg shadow-sm transition-colors">
                      <template v-if="isSubmitting">
                        <svg class="animate-spin -ml-1 mr-2 h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                        </svg>
                        {{ t('import.wizard.starting') }}
                      </template>
                      <template v-else>{{ t('import.wizard.startImport') }}</template>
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
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useTranslation } from 'i18next-vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionRoot,
  TransitionChild,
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
  ArchiveBoxIcon,
} from '@heroicons/vue/24/outline'
import { useToast } from '@/composables/useToast'
import FileUploader from './FileUploader.vue'
import { bulkImportJobApi } from '@/services/bulkImportJobApi'
import type { ImportType } from '@/types/import'

const { t } = useTranslation()
const toast = useToast()

interface Props {
  isOpen: boolean
  initialType?: ImportType
  allowedTypes?: ImportType[]
}

const props = withDefaults(defineProps<Props>(), {
  isOpen: false,
  allowedTypes: undefined,
})

const emit = defineEmits<{
  'update:isOpen': [value: boolean]
  'import-started': [jobId: string]
  'import-completed': [jobId: string]
}>()

const currentStepIndex = ref(0)
const selectedType = ref<ImportType | null>(props.initialType || null)
const uploadedFile = ref<File | null>(null)
const isSubmitting = ref(false)
const isDownloadingTemplate = ref(false)

const ZIP_SUPPORTED_TYPES = new Set(['documents', 'renter_payments', 'owner_disbursements', 'expenses'])

const isZipOnlyImport = computed(() => selectedType.value === 'documents')
const supportsZip = computed(() => ZIP_SUPPORTED_TYPES.has(selectedType.value || ''))

const fileAcceptedFormats = computed(() => {
  if (isZipOnlyImport.value) return '.zip,application/zip'
  if (supportsZip.value) return '.csv,.zip,text/csv,application/zip'
  return '.csv,text/csv'
})
const fileMaxSize = computed(() => {
  if (supportsZip.value) return 200 * 1024 * 1024
  return 10 * 1024 * 1024
})

const shouldSkipTypeSelection = computed(() => {
  return props.allowedTypes && props.allowedTypes.length === 1
})

const steps = computed(() => {
  const baseSteps: { id: string; name: string }[] = []
  if (!shouldSkipTypeSelection.value) {
    baseSteps.push({ id: 'select-type', name: t('import.wizard.steps.selectType') })
  }
  if (isZipOnlyImport.value) {
    baseSteps.push(
      { id: 'zip-instructions', name: t('import.wizard.steps.downloadTemplate') },
      { id: 'upload-file', name: t('import.wizard.steps.uploadFile') },
    )
  } else {
    baseSteps.push(
      { id: 'download-template', name: t('import.wizard.steps.downloadTemplate') },
      { id: 'upload-file', name: t('import.wizard.steps.uploadFile') },
    )
  }
  baseSteps.push({ id: 'review-import', name: t('import.wizard.steps.reviewImport') })
  return baseSteps
})

// `steps` always has at least one entry and `currentStepIndex` is clamped to
// the valid range — assert non-null so consumers don't need to chain `?.`
// on every access.
const currentStep = computed(() => steps.value[currentStepIndex.value]!)

const allImportTypes = computed(() => [
  { value: 'owners' as ImportType, label: t('import.types.owners.label'), description: t('import.types.owners.description'), icon: HomeIcon },
  { value: 'properties' as ImportType, label: t('import.types.properties.label'), description: t('import.types.properties.description'), icon: BuildingOfficeIcon },
  { value: 'properties_with_units' as ImportType, label: t('import.types.properties_with_units.label'), description: t('import.types.properties_with_units.description'), icon: BuildingOfficeIcon },
  { value: 'prospects' as ImportType, label: t('import.types.prospects.label'), description: t('import.types.prospects.description'), icon: UserGroupIcon },
  { value: 'renters' as ImportType, label: t('import.types.renters.label'), description: t('import.types.renters.description'), icon: UserGroupIcon },
  { value: 'leases' as ImportType, label: t('import.types.leases.label'), description: t('import.types.leases.description'), icon: DocIcon },
  { value: 'lease_onboarding' as ImportType, label: t('import.types.lease_onboarding.label'), description: t('import.types.lease_onboarding.description'), icon: DocIcon },
  { value: 'tax_records' as ImportType, label: t('import.types.tax_records.label'), description: t('import.types.tax_records.description'), icon: BanknotesIcon },
  { value: 'legacy_combo' as ImportType, label: t('import.types.legacy_combo.label'), description: t('import.types.legacy_combo.description'), icon: CircleStackIcon },
  { value: 'renter_payments' as ImportType, label: t('import.types.renter_payments.label'), description: t('import.types.renter_payments.description'), icon: BanknotesIcon },
  { value: 'owner_disbursements' as ImportType, label: t('import.types.owner_disbursements.label'), description: t('import.types.owner_disbursements.description'), icon: BanknotesIcon },
  { value: 'expenses' as ImportType, label: t('import.types.expenses.label'), description: t('import.types.expenses.description'), icon: BanknotesIcon },
  { value: 'documents' as ImportType, label: t('import.types.documents.label'), description: t('import.types.documents.description'), icon: ArchiveBoxIcon },
])

const importTypes = computed(() => {
  if (props.allowedTypes && props.allowedTypes.length > 0) {
    return allImportTypes.value.filter((type) => props.allowedTypes!.includes(type.value))
  }
  return allImportTypes.value
})

const csvImportTypes = computed(() => importTypes.value.filter((tt) => tt.value !== 'documents'))
const zipImportTypes = computed(() => importTypes.value.filter((tt) => tt.value === 'documents'))

const canProceed = computed(() => {
  switch (currentStep.value.id) {
    case 'select-type':
      return selectedType.value !== null
    case 'download-template':
    case 'zip-instructions':
      return true
    case 'upload-file':
      return uploadedFile.value !== null
    case 'review-import':
      return !isSubmitting.value
    default:
      return false
  }
})

const showNextButton = computed(() => currentStepIndex.value < steps.value.length - 1)
const showStartImportButton = computed(() => currentStep.value.id === 'review-import')

function selectImportType(type: ImportType) {
  selectedType.value = type
}

function getImportTypeLabel(type: ImportType | null): string {
  if (!type) return ''
  return importTypes.value.find((tt) => tt.value === type)?.label || ''
}

function formatFileSize(bytes: number): string {
  if (bytes < 1024) return bytes + ' B'
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB'
  return (bytes / (1024 * 1024)).toFixed(1) + ' MB'
}

function canNavigateToStep(index: number): boolean {
  return index <= currentStepIndex.value
}

function goToStep(index: number) {
  if (canNavigateToStep(index)) currentStepIndex.value = index
}

function nextStep() {
  if (!canProceed.value) return
  currentStepIndex.value++
}

function previousStep() {
  if (currentStepIndex.value > 0) currentStepIndex.value--
}

async function handleDownloadTemplate() {
  if (!selectedType.value) return
  isDownloadingTemplate.value = true
  try {
    const blob = await bulkImportJobApi.downloadTemplate(selectedType.value)
    const url = window.URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `${selectedType.value}_template.csv`
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    window.URL.revokeObjectURL(url)
  } catch (error) {
    console.error('Failed to download template:', error)
    toast.error('Failed to download template')
  } finally {
    isDownloadingTemplate.value = false
  }
}

function handleFileSelected(file: File) {
  uploadedFile.value = file
}

function handleFileRemoved() {
  uploadedFile.value = null
}

async function handleStartImport() {
  if (!uploadedFile.value || !selectedType.value) return

  isSubmitting.value = true
  const fileName = uploadedFile.value.name

  try {
    const result = await bulkImportJobApi.createImportJob({
      file: uploadedFile.value,
      entityType: selectedType.value,
      options: { skipDuplicates: true, continueOnError: true },
    })

    toast.success(
      t('import.toast.importStarted', {
        fileName,
        entityType: getImportTypeLabel(selectedType.value),
      }),
    )

    emit('import-started', result.jobId)
    emit('update:isOpen', false)
    setTimeout(resetWizard, 300)

    // Poll for job status updates (non-WS fallback)
    pollJobUpdates(result.jobId, fileName)
  } catch (error: any) {
    toast.error(error?.message || t('import.toast.importFailed'))
    console.error('Import failed:', error)
  } finally {
    isSubmitting.value = false
  }
}

async function pollJobUpdates(jobId: string, fileName: string) {
  const maxAttempts = 150 // ~5 minutes at 2s intervals
  for (let i = 0; i < maxAttempts; i++) {
    await new Promise((r) => setTimeout(r, 2000))
    try {
      const job = await bulkImportJobApi.getJobStatus(jobId)
      if (job.status === 'completed') {
        const successCount = job.successfulRecords || 0
        const failedCount = job.failedRecords || 0
        if (failedCount > 0) {
          toast.warning(
            t('import.toast.importCompletedWithErrors', {
              fileName,
              successCount,
              failedCount,
            }),
          )
        } else {
          toast.success(
            t('import.toast.importCompleted', { fileName, count: successCount }),
          )
        }
        emit('import-completed', jobId)
        return
      }
      if (job.status === 'failed' || job.status === 'cancelled') {
        toast.error(
          t('import.toast.importJobFailed', {
            fileName,
            error: t('import.toast.importFailed'),
          }),
        )
        return
      }
    } catch (err) {
      console.warn('[BulkImportWizard] Poll iteration failed:', err)
    }
  }
}

function handleClose() {
  if (!isSubmitting.value) {
    emit('update:isOpen', false)
    setTimeout(resetWizard, 300)
  }
}

function resetWizard() {
  currentStepIndex.value = 0
  selectedType.value = props.initialType || null
  uploadedFile.value = null
  isSubmitting.value = false
}

watch(
  () => props.initialType,
  (newType) => {
    if (newType) selectedType.value = newType
  },
)

watch(
  () => props.allowedTypes,
  (newAllowedTypes) => {
    if (newAllowedTypes && newAllowedTypes.length === 1) {
      selectedType.value = newAllowedTypes[0] ?? null
    }
  },
  { immediate: true },
)
</script>
