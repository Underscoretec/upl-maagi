<template>
  <TransitionRoot as="template" :show="visible">
    <Dialog as="div" class="relative z-50" @close="handleClose">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-black bg-opacity-25 transition-opacity" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4 text-center">
          <TransitionChild
            as="template"
            enter="ease-out duration-300"
            enter-from="opacity-0 scale-95"
            enter-to="opacity-100 scale-100"
            leave="ease-in duration-200"
            leave-from="opacity-100 scale-100"
            leave-to="opacity-0 scale-95"
          >
            <DialogPanel class="w-full max-w-lg transform rounded-2xl bg-white p-6 text-left align-middle shadow-xl transition-all">
              <!-- Header -->
              <div class="flex items-start justify-between mb-6">
                <div class="flex items-center space-x-3">
                  <div class="p-2 bg-blue-100 rounded-lg">
                    <DocumentArrowDownIcon class="h-6 w-6 text-blue-600" />
                  </div>
                  <div>
                    <DialogTitle as="h3" class="text-lg font-semibold text-gray-900">
                      {{ t('documents.templates.generate.title') }}
                    </DialogTitle>
                    <p class="text-sm text-gray-500 mt-0.5">
                      {{ entityLabel }}
                    </p>
                  </div>
                </div>
                <button
                  @click="handleClose"
                  class="text-gray-400 hover:text-gray-500 rounded-lg p-1 hover:bg-gray-100"
                >
                  <XMarkIcon class="h-5 w-5" />
                </button>
              </div>

              <!-- Success State -->
              <div v-if="successResult" class="text-center py-6">
                <CheckCircleIcon class="h-12 w-12 text-green-500 mx-auto mb-3" />
                <h4 class="text-lg font-medium text-gray-900 mb-1">
                  {{ t('documents.templates.generate.success') }}
                </h4>
                <p class="text-sm text-gray-500 mb-4">
                  {{ successResult.document_number }}
                </p>
                <a
                  :href="successResult.download_url"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="inline-flex items-center px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition-colors"
                >
                  <ArrowDownTrayIcon class="h-4 w-4 mr-2" />
                  {{ t('documents.templates.generate.successDownload') }}
                </a>
              </div>

              <!-- Form -->
              <form v-else @submit.prevent="handleGenerate" class="space-y-5">
                <!-- Entity Reference (read-only) -->
                <div>
                  <label class="block text-sm font-medium text-gray-700 mb-1">
                    {{ t('documents.templates.generate.entityReference') }}
                  </label>
                  <div class="px-3 py-2 bg-gray-50 border border-gray-200 rounded-lg text-sm text-gray-600 font-mono">
                    {{ entityRef }}
                  </div>
                </div>

                <!-- Document Type -->
                <div>
                  <label for="doc-type" class="block text-sm font-medium text-gray-700 mb-1">
                    {{ t('documents.templates.generate.documentType') }}
                  </label>
                  <select
                    id="doc-type"
                    v-model="form.documentType"
                    required
                    class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                  >
                    <option value="" disabled>{{ t('documents.templates.generate.documentTypePlaceholder') }}</option>
                    <option
                      v-for="docType in availableDocumentTypes"
                      :key="docType.value"
                      :value="docType.value"
                    >
                      {{ docType.label }}
                    </option>
                  </select>
                </div>

                <!-- Billing Period -->
                <div>
                  <label for="billing-period" class="block text-sm font-medium text-gray-700 mb-1">
                    {{ t('documents.templates.generate.billingPeriod') }}
                  </label>
                  <input
                    id="billing-period"
                    v-model="form.billingPeriod"
                    type="month"
                    required
                    class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                  />
                  <p class="mt-1 text-xs text-gray-500">
                    {{ t('documents.templates.generate.billingPeriodHelp') }}
                  </p>
                </div>

                <!-- Language -->
                <div>
                  <label for="doc-lang" class="block text-sm font-medium text-gray-700 mb-1">
                    {{ t('documents.templates.generate.language') }}
                  </label>
                  <select
                    id="doc-lang"
                    v-model="form.language"
                    class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                  >
                    <option value="fr">Fran\u00E7ais</option>
                    <option value="en">English</option>
                  </select>
                </div>

                <!-- Title -->
                <div>
                  <label for="doc-title" class="block text-sm font-medium text-gray-700 mb-1">
                    {{ t('documents.templates.generate.titleLabel') }}
                  </label>
                  <input
                    id="doc-title"
                    v-model="form.title"
                    type="text"
                    required
                    :placeholder="t('documents.templates.generate.titlePlaceholder')"
                    class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                  />
                </div>

                <!-- Error -->
                <div v-if="errorMessage" class="p-3 bg-red-50 border border-red-200 rounded-lg">
                  <p class="text-sm text-red-700">{{ errorMessage }}</p>
                </div>

                <!-- Actions -->
                <div class="flex justify-end space-x-3 pt-2">
                  <button
                    type="button"
                    @click="handleClose"
                    :disabled="isGenerating"
                    class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-lg hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-gray-500 disabled:opacity-50"
                  >
                    {{ t('common.cancel') }}
                  </button>
                  <button
                    type="submit"
                    :disabled="isGenerating || !isFormValid"
                    class="inline-flex items-center px-4 py-2 text-sm font-medium text-white bg-blue-600 rounded-lg hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50"
                  >
                    <template v-if="isGenerating">
                      <div class="animate-spin h-4 w-4 border-2 border-white border-t-transparent rounded-full mr-2" />
                      {{ t('documents.templates.generate.submitting') }}
                    </template>
                    <template v-else>
                      <DocumentArrowDownIcon class="h-4 w-4 mr-2" />
                      {{ t('documents.templates.generate.submit') }}
                    </template>
                  </button>
                </div>
              </form>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionChild,
  TransitionRoot
} from '@headlessui/vue'
import {
  DocumentArrowDownIcon,
  XMarkIcon,
  CheckCircleIcon,
  ArrowDownTrayIcon
} from '@heroicons/vue/24/outline'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import type { GenerateDocumentPayload, GenerateDocumentResponse } from '@/services/documentTemplatesApi'

interface Props {
  visible: boolean
  entityType: 'lease' | 'owner' | 'invoice'
  entityId: string
  entityLabel: string
  defaultLanguage?: string
}

interface Emits {
  (e: 'close'): void
  (e: 'generated', response: GenerateDocumentResponse): void
  (e: 'generate', payload: GenerateDocumentPayload): void
}

const props = withDefaults(defineProps<Props>(), {
  defaultLanguage: 'fr'
})

const emit = defineEmits<Emits>()
const { t } = useRoleAwareI18n()

const isGenerating = ref(false)
const errorMessage = ref<string | null>(null)
const successResult = ref<GenerateDocumentResponse | null>(null)

const form = ref({
  documentType: '',
  billingPeriod: getCurrentMonth(),
  language: props.defaultLanguage,
  title: ''
})

function getCurrentMonth(): string {
  const now = new Date()
  return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}`
}

const entityRef = computed(() => {
  const prefix = props.entityType === 'lease' ? 'lease' : 'owner'
  return `${prefix}:${props.entityId}`
})

const availableDocumentTypes = computed(() => {
  if (props.entityType === 'lease') {
    return [
      { value: 'receipt', label: t('documents.templates.generate.documentTypes.receipt') },
      { value: 'invoice', label: t('documents.templates.generate.documentTypes.invoice') }
    ]
  }
  if (props.entityType === 'owner') {
    return [
      { value: 'statement', label: t('documents.templates.generate.documentTypes.statement') }
    ]
  }
  return []
})

const isFormValid = computed(() => {
  return form.value.documentType && form.value.billingPeriod && form.value.title
})

// Auto-generate title when document type or billing period changes
watch(
  () => [form.value.documentType, form.value.billingPeriod],
  ([docType, period]) => {
    if (docType && period) {
      const typeLabel = availableDocumentTypes.value.find(d => d.value === docType)?.label || docType
      form.value.title = `${typeLabel} - ${props.entityLabel} - ${period}`
    }
  }
)

// Reset form when modal opens
watch(() => props.visible, (visible) => {
  if (visible) {
    form.value = {
      documentType: availableDocumentTypes.value.length === 1 ? availableDocumentTypes.value[0].value : '',
      billingPeriod: getCurrentMonth(),
      language: props.defaultLanguage,
      title: ''
    }
    errorMessage.value = null
    successResult.value = null
    isGenerating.value = false

    // Auto-generate title for single-option types
    if (availableDocumentTypes.value.length === 1) {
      const typeLabel = availableDocumentTypes.value[0].label
      form.value.title = `${typeLabel} - ${props.entityLabel} - ${form.value.billingPeriod}`
    }
  }
})

const handleGenerate = async () => {
  if (!isFormValid.value) return

  isGenerating.value = true
  errorMessage.value = null

  const payload: GenerateDocumentPayload = {
    document_type: form.value.documentType,
    title: form.value.title,
    language: form.value.language,
    entity_ref: entityRef.value,
    data: {
      billing_period: form.value.billingPeriod
    }
  }

  emit('generate', payload)
}

const handleClose = () => {
  if (!isGenerating.value) {
    emit('close')
  }
}

// Expose for parent to call on generation result
defineExpose({
  setGenerating: (val: boolean) => { isGenerating.value = val },
  setError: (msg: string | null) => { errorMessage.value = msg },
  setSuccess: (result: GenerateDocumentResponse) => { successResult.value = result }
})
</script>
