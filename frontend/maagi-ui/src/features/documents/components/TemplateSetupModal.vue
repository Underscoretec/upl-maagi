<template>
  <div
    v-if="show"
    class="fixed inset-0 z-50 overflow-y-auto"
    aria-labelledby="setup-modal-title"
    role="dialog"
    aria-modal="true"
  >
    <div class="flex items-end justify-center min-h-screen pt-4 px-4 pb-20 text-center sm:block sm:p-0">
      <!-- Background overlay -->
      <div
        class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity"
        aria-hidden="true"
        @click="handleClose"
      ></div>

      <span class="hidden sm:inline-block sm:align-middle sm:h-screen" aria-hidden="true">&#8203;</span>

      <!-- Modal panel -->
      <div
        class="relative inline-block align-bottom bg-white rounded-lg px-4 pt-5 pb-4 text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-2xl sm:w-full sm:p-6"
      >
        <!-- Header -->
        <div class="flex items-start justify-between mb-6">
          <div>
            <h3 class="text-lg leading-6 font-medium text-gray-900" id="setup-modal-title">
              {{ isVersionMode ? t('documents.templates.setup.uploadNewVersion') : t('documents.templates.setup.title') }}
            </h3>
            <!-- In version mode show the template name as read-only context -->
            <p v-if="isVersionMode" class="mt-1 text-sm font-medium text-blue-700">
              {{ editTemplate!.name }}
            </p>
            <p v-else class="mt-1 text-sm text-gray-500">
              {{ t('documents.templates.setup.description') }}
            </p>
          </div>
          <button
            @click="handleClose"
            class="bg-white rounded-md text-gray-400 hover:text-gray-600 focus:outline-none focus:ring-2 focus:ring-blue-500"
          >
            <span class="sr-only">Close</span>
            <XMarkIcon class="h-6 w-6" />
          </button>
        </div>

        <!-- Form -->
        <form @submit.prevent="handleSubmit" class="space-y-5">
          <!-- File Upload (always shown) -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('documents.templates.setup.templateFile') }}
              <span class="text-red-500">*</span>
            </label>
            <div
              class="mt-1 flex justify-center px-6 pt-5 pb-6 border-2 border-dashed rounded-md transition-colors"
              :class="[
                isDragging ? 'border-blue-400 bg-blue-50' : 'border-gray-300 hover:border-gray-400',
                selectedFile ? 'bg-green-50 border-green-300' : ''
              ]"
              @dragover.prevent="isDragging = true"
              @dragleave.prevent="isDragging = false"
              @drop.prevent="handleFileDrop"
            >
              <div class="space-y-1 text-center">
                <template v-if="selectedFile">
                  <DocumentTextIcon class="mx-auto h-10 w-10 text-green-500" />
                  <p class="text-sm font-medium text-green-700">{{ selectedFile.name }}</p>
                  <p class="text-xs text-gray-500">{{ formatFileSize(selectedFile.size) }}</p>
                  <button
                    type="button"
                    @click="selectedFile = null"
                    class="text-xs text-red-600 hover:text-red-800 underline"
                  >
                    Remove
                  </button>
                </template>
                <template v-else>
                  <ArrowUpTrayIcon class="mx-auto h-10 w-10 text-gray-400" />
                  <p class="text-sm text-gray-600">
                    {{ t('documents.templates.setup.dragDrop') }}
                  </p>
                  <p class="text-xs text-gray-500">
                    {{ t('documents.templates.setup.templateFileHelp') }}
                  </p>
                </template>
                <input
                  ref="fileInputRef"
                  type="file"
                  accept=".hbs,.handlebars,.html"
                  class="sr-only"
                  @change="handleFileSelect"
                />
                <button
                  v-if="!selectedFile"
                  type="button"
                  @click="fileInputRef?.click()"
                  class="text-sm font-medium text-blue-600 hover:text-blue-700"
                >
                  Browse files
                </button>
              </div>
            </div>
          </div>

          <!-- Change Notes (version mode only) -->
          <div v-if="isVersionMode">
            <label for="version-change-notes" class="block text-sm font-medium text-gray-700">
              {{ t('documents.templates.setup.changeNotes') }}
            </label>
            <textarea
              id="version-change-notes"
              v-model="changeNotes"
              rows="3"
              class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
              :placeholder="t('documents.templates.setup.changeNotesPlaceholder')"
            ></textarea>
          </div>

          <!-- Setup-only fields (hidden in version mode) -->
          <template v-if="!isVersionMode">
            <!-- Name -->
            <div>
              <label for="setup-name" class="block text-sm font-medium text-gray-700">
                {{ t('documents.templates.setup.name') }}
                <span class="text-red-500">*</span>
              </label>
              <input
                id="setup-name"
                v-model="formData.name"
                type="text"
                required
                class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
                :placeholder="t('documents.templates.setup.namePlaceholder')"
              />
            </div>

            <!-- Document Type -->
            <div>
              <label for="setup-doc-type" class="block text-sm font-medium text-gray-700">
                {{ t('documents.templates.setup.documentType') }}
                <span class="text-red-500">*</span>
              </label>
              <select
                id="setup-doc-type"
                v-model="formData.document_type"
                required
                class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
              >
                <option value="">{{ t('documents.templates.setup.documentTypePlaceholder') }}</option>
                <option value="invoice">{{ t('documents.templates.documentTypes.invoice') }}</option>
                <option value="lease">{{ t('documents.templates.documentTypes.lease') }}</option>
                <option value="receipt">{{ t('documents.templates.documentTypes.receipt') }}</option>
                <option value="notice">{{ t('documents.templates.documentTypes.notice') }}</option>
                <option value="report">{{ t('documents.templates.documentTypes.report') }}</option>
                <option value="contract">{{ t('documents.templates.documentTypes.contract') }}</option>
                <option value="letter">{{ t('documents.templates.documentTypes.letter') }}</option>
                <option value="statement">{{ t('documents.templates.documentTypes.statement') }}</option>
                <option value="work_order">{{ t('documents.templates.documentTypes.work_order') }}</option>
                <option value="inspection">{{ t('documents.templates.documentTypes.inspection') }}</option>
                <option value="proposal_invoice">{{ t('documents.templates.documentTypes.proposal_invoice') }}</option>
              </select>
            </div>

            <!-- Description -->
            <div>
              <label for="setup-description" class="block text-sm font-medium text-gray-700">
                {{ t('documents.templates.setup.description') }}
              </label>
              <textarea
                id="setup-description"
                v-model="formData.description"
                rows="2"
                class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
                :placeholder="t('documents.templates.setup.descriptionPlaceholder')"
              ></textarea>
            </div>

            <!-- Category + Languages row -->
            <div class="grid grid-cols-2 gap-4">
              <div>
                <label for="setup-category" class="block text-sm font-medium text-gray-700">
                  {{ t('documents.templates.setup.category') }}
                </label>
                <select
                  id="setup-category"
                  v-model="formData.category"
                  class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
                >
                  <option value="">{{ t('documents.templates.setup.categoryPlaceholder') }}</option>
                  <option value="rental">{{ t('documents.templates.categories.rental') }}</option>
                  <option value="financial">{{ t('documents.templates.categories.financial') }}</option>
                  <option value="legal">{{ t('documents.templates.categories.legal') }}</option>
                  <option value="maintenance">{{ t('documents.templates.categories.maintenance') }}</option>
                  <option value="general">{{ t('documents.templates.categories.general') }}</option>
                </select>
              </div>
              <div>
                <label for="setup-languages" class="block text-sm font-medium text-gray-700">
                  {{ t('documents.templates.setup.supportedLanguages') }}
                </label>
                <input
                  id="setup-languages"
                  v-model="formData.supported_languages"
                  type="text"
                  class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
                  placeholder="en,fr"
                />
                <p class="mt-1 text-xs text-gray-500">{{ t('documents.templates.setup.supportedLanguagesHelp') }}</p>
              </div>
            </div>

            <!-- Set as default checkbox -->
            <div class="flex items-center">
              <input
                id="setup-default"
                v-model="formData.set_default"
                type="checkbox"
                class="h-4 w-4 text-blue-600 focus:ring-blue-500 border-gray-300 rounded"
              />
              <label for="setup-default" class="ml-2 block text-sm text-gray-700">
                {{ t('documents.templates.setup.setDefault') }}
              </label>
            </div>
          </template>

          <!-- Error message -->
          <div v-if="errorMessage" class="rounded-md bg-red-50 p-3">
            <p class="text-sm text-red-700">{{ errorMessage }}</p>
          </div>

          <!-- Actions -->
          <div class="flex justify-end space-x-3 pt-4 border-t border-gray-200">
            <button
              type="button"
              @click="handleClose"
              class="bg-white py-2 px-4 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
            >
              {{ t('common.cancel') }}
            </button>
            <button
              type="submit"
              :disabled="submitting || !isValid"
              class="inline-flex justify-center py-2 px-4 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50"
            >
              <ArrowPathIcon v-if="submitting" class="animate-spin -ml-1 mr-2 h-4 w-4" />
              {{ submitLabel }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { XMarkIcon, ArrowPathIcon, ArrowUpTrayIcon, DocumentTextIcon } from '@heroicons/vue/24/outline'
import type { DocumentTemplate, SetupTemplatePayload, SetupTemplateResponse, CreateTemplateVersionResponse } from '@/services/documentTemplatesApi'

interface Props {
  show: boolean
  editTemplate?: DocumentTemplate | null
}

interface Emits {
  (e: 'close'): void
  (e: 'setup', response: SetupTemplateResponse): void
  (e: 'version-created', response: CreateTemplateVersionResponse): void
}

const props = withDefaults(defineProps<Props>(), {
  editTemplate: null,
})
const emit = defineEmits<Emits>()
const { t } = useI18n()

// Derived mode flag — true when we are uploading a new version of an existing template
const isVersionMode = computed(() => props.editTemplate != null)

// State
const submitting = ref(false)
const errorMessage = ref<string | null>(null)
const selectedFile = ref<File | null>(null)
const isDragging = ref(false)
const fileInputRef = ref<HTMLInputElement | null>(null)
const changeNotes = ref('')

const formData = reactive({
  name: '',
  document_type: '',
  description: '',
  category: '',
  supported_languages: '',
  set_default: false,
})

// Reset local state whenever the modal opens or switches mode
watch(
  () => props.show,
  (visible) => {
    if (!visible) return
    resetForm()
  }
)

// Computed validation
const isValid = computed(() => {
  if (!selectedFile.value) return false
  if (isVersionMode.value) return true
  return formData.name.trim() !== '' && formData.document_type !== ''
})

// Submit button label
const submitLabel = computed(() => {
  if (submitting.value) {
    return isVersionMode.value
      ? t('documents.templates.setup.uploadingVersion')
      : t('documents.templates.setup.submitting')
  }
  return isVersionMode.value
    ? t('documents.templates.setup.uploadNewVersion')
    : t('documents.templates.setup.submit')
})

// File handling
function handleFileDrop(event: DragEvent) {
  isDragging.value = false
  const files = event.dataTransfer?.files
  if (files && files.length > 0) {
    const file = files[0]
    if (isValidFile(file)) {
      selectedFile.value = file
      errorMessage.value = null
    } else {
      errorMessage.value = 'Please select a valid .hbs or .html template file'
    }
  }
}

function handleFileSelect(event: Event) {
  const input = event.target as HTMLInputElement
  if (input.files && input.files.length > 0) {
    const file = input.files[0]
    if (isValidFile(file)) {
      selectedFile.value = file
      errorMessage.value = null
    } else {
      errorMessage.value = 'Please select a valid .hbs or .html template file'
    }
  }
}

function isValidFile(file: File): boolean {
  const validExtensions = ['.hbs', '.handlebars', '.html']
  return validExtensions.some((ext) => file.name.toLowerCase().endsWith(ext))
}

function formatFileSize(bytes: number): string {
  if (bytes === 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB']
  const k = 1024
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  const size = bytes / Math.pow(k, i)
  return `${size.toFixed(i > 0 ? 1 : 0)} ${units[i]}`
}

// Read file content as text (used for version creation)
function readFileAsText(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = (e) => resolve(e.target?.result as string)
    reader.onerror = () => reject(new Error('Failed to read file'))
    reader.readAsText(file)
  })
}

// Submit
async function handleSubmit() {
  if (!isValid.value || !selectedFile.value) return

  submitting.value = true
  errorMessage.value = null

  try {
    const { documentTemplatesApi } = await import('@/services/documentTemplatesApi')

    if (isVersionMode.value && props.editTemplate) {
      // Version creation path — read file as text, POST JSON
      const htmlContent = await readFileAsText(selectedFile.value)
      const result = await documentTemplatesApi.createTemplateVersion(props.editTemplate.id, {
        html_template: htmlContent,
        change_notes: changeNotes.value.trim() || undefined,
      })
      // Auto-publish the new version (also sets it as active)
      await documentTemplatesApi.publishVersion(props.editTemplate.id, result.version_id)
      emit('version-created', result)
    } else {
      // Original setup path — multipart upload
      const payload: SetupTemplatePayload = {
        template: selectedFile.value,
        document_type: formData.document_type,
        name: formData.name.trim(),
        description: formData.description.trim() || undefined,
        category: formData.category || undefined,
        supported_languages: formData.supported_languages.trim() || undefined,
        set_default: formData.set_default || undefined,
      }
      const response = await documentTemplatesApi.setupTemplate(payload)
      emit('setup', response)
    }

    resetForm()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : t('documents.templates.setup.error')
  } finally {
    submitting.value = false
  }
}

function handleClose() {
  resetForm()
  emit('close')
}

function resetForm() {
  selectedFile.value = null
  changeNotes.value = ''
  formData.name = ''
  formData.document_type = ''
  formData.description = ''
  formData.category = ''
  formData.supported_languages = ''
  formData.set_default = false
  errorMessage.value = null
  // Reset the hidden file input so the same file can be selected again after removal
  if (fileInputRef.value) {
    fileInputRef.value.value = ''
  }
}
</script>
