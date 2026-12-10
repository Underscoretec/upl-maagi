<template>
  <Teleport to="body">
    <div
      v-if="show"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/50"
      role="dialog"
      aria-labelledby="generate-modal-title"
      aria-modal="true"
      @click.self="handleClose"
    >
      <div
        class="relative mx-4 flex flex-col rounded-lg bg-white shadow-xl"
        :class="pdfViewUrl || previewHtml ? 'h-[90vh] w-full max-w-4xl' : 'w-full max-w-lg'"
      >
        <!-- Header -->
        <div class="flex items-center justify-between border-b border-gray-200 px-4 py-3">
          <div class="min-w-0">
            <h3 class="truncate text-lg font-medium text-gray-900" id="generate-modal-title">
              <template v-if="pdfViewUrl">{{ generationResult?.document_number }}.pdf</template>
              <template v-else-if="previewHtml">{{ t('documents.templates.generate.preview') }}</template>
              <template v-else>{{ t('documents.templates.generate.title') }}</template>
            </h3>
            <p v-if="!pdfViewUrl && !previewHtml" class="mt-0.5 text-sm text-gray-500">
              {{ t('documents.templates.generate.description') }}
            </p>
          </div>
          <div class="flex items-center gap-2">
            <button
              v-if="pdfViewUrl"
              type="button"
              class="rounded p-1.5 text-gray-500 hover:bg-gray-100 hover:text-gray-700"
              title="Download"
              @click="openInNewTab"
            >
              <ArrowDownTrayIcon class="h-5 w-5" />
            </button>
            <button
              type="button"
              @click="handleClose"
              class="rounded p-1.5 text-gray-500 hover:bg-gray-100 hover:text-gray-700"
            >
              <XMarkIcon class="h-5 w-5" />
            </button>
          </div>
        </div>

        <!-- PDF Viewer (inline, same as lease receipt viewer) -->
        <div v-if="pdfViewUrl" class="relative flex-1 overflow-hidden bg-gray-50">
          <iframe
            :src="pdfViewUrl"
            class="absolute inset-0 h-full w-full border-0"
            :title="generationResult?.document_number"
          />
        </div>

        <!-- HTML Preview State -->
        <template v-else-if="previewHtml">
          <div class="relative flex-1 overflow-hidden bg-gray-50">
            <iframe
              :srcdoc="previewHtml"
              class="absolute inset-0 h-full w-full border-0"
              sandbox="allow-same-origin"
            />
          </div>
          <p v-if="errorMessage" class="border-t border-gray-200 px-4 py-2 text-sm text-red-700" role="alert">{{ errorMessage }}</p>
          <div class="flex justify-between border-t border-gray-200 px-4 py-3">
            <button
              type="button"
              @click="previewHtml = null"
              class="bg-white py-2 px-4 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 hover:bg-gray-50"
            >
              {{ t('common.back', 'Back') }}
            </button>
            <button
              type="button"
              data-testid="preview-print"
              @click="printPreview"
              class="bg-white py-2 px-4 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 hover:bg-gray-50"
            >
              {{ t('documents.preview.printOrSave') }}
            </button>
            <button
              type="button"
              @click="handleClose"
              class="bg-white py-2 px-4 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 hover:bg-gray-50"
            >
              {{ t('common.close') }}
            </button>
          </div>
        </template>

        <!-- Form -->
        <form v-else @submit.prevent="handleGenerate" class="flex-1 overflow-y-auto px-4 pb-4 pt-2">
          <div class="space-y-5">
            <!-- Template info -->
            <div v-if="template" class="bg-gray-50 rounded-md p-3">
              <p class="text-sm font-medium text-gray-900">{{ template.name }}</p>
              <p class="text-xs text-gray-500">{{ template.document_type }} &middot; v{{ template.version_number }}</p>
            </div>

            <!-- Document Title -->
            <div>
              <label for="doc-title" class="block text-sm font-medium text-gray-700">
                Document Title
                <span class="text-red-500">*</span>
              </label>
              <input
                id="doc-title"
                v-model="docTitle"
                type="text"
                required
                class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
                placeholder="e.g., Invoice #2026-001"
              />
            </div>

            <!-- Language -->
            <div>
              <label for="doc-language" class="block text-sm font-medium text-gray-700">
                Language
              </label>
              <select
                id="doc-language"
                v-model="docLanguage"
                class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
              >
                <option value="en">English</option>
                <option value="fr">French</option>
              </select>
            </div>

            <!-- Entity Reference -->
            <div>
              <label for="entity-ref" class="block text-sm font-medium text-gray-700">
                {{ t('documents.templates.generate.entityRef') }}
              </label>
              <input
                id="entity-ref"
                v-model="entityRef"
                type="text"
                class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
                :placeholder="t('documents.templates.generate.entityRefPlaceholder')"
              />
              <p class="mt-1 text-xs text-gray-500">{{ t('documents.templates.generate.entityRefHelp') }}</p>
            </div>

            <!-- Custom Data -->
            <div>
              <label for="custom-data" class="block text-sm font-medium text-gray-700">
                {{ t('documents.templates.generate.customData') }}
              </label>
              <textarea
                id="custom-data"
                v-model="customDataStr"
                rows="4"
                class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-blue-500 focus:border-blue-500 sm:text-sm font-mono text-xs"
                placeholder='{ "company_name": "ACME Corp", "amount": 1500 }'
              ></textarea>
              <p class="mt-1 text-xs text-gray-500">{{ t('documents.templates.generate.customDataHelp') }}</p>
              <p v-if="jsonError" class="mt-1 text-xs text-red-600">{{ jsonError }}</p>
            </div>

            <!-- Error -->
            <div v-if="infoMessage" class="rounded-md bg-primary-50 p-3" role="status">
              <p class="text-sm text-primary-800">{{ infoMessage }}</p>
            </div>
            <div v-if="errorMessage" class="rounded-md bg-red-50 p-3">
              <p class="text-sm text-red-700">{{ errorMessage }}</p>
            </div>

            <!-- Actions -->
            <div class="flex justify-between pt-4 border-t border-gray-200">
              <button
                type="button"
                @click="handlePreview"
                :disabled="submitting || !customDataStr.trim() || !!jsonError"
                class="inline-flex justify-center py-2 px-4 border border-gray-300 shadow-sm text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50"
              >
                <EyeIcon v-if="!previewing" class="-ml-1 mr-2 h-4 w-4" />
                <ArrowPathIcon v-else class="animate-spin -ml-1 mr-2 h-4 w-4" />
                {{ previewing ? t('documents.templates.generate.previewing', 'Previewing...') : t('documents.templates.generate.preview', 'Preview') }}
              </button>
              <div class="flex space-x-3">
                <button
                  type="button"
                  @click="handleClose"
                  class="bg-white py-2 px-4 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
                >
                  {{ t('common.cancel') }}
                </button>
                <button
                  type="submit"
                  :disabled="submitting"
                  class="inline-flex justify-center py-2 px-4 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50"
                >
                  <ArrowPathIcon v-if="submitting" class="animate-spin -ml-1 mr-2 h-4 w-4" />
                  {{ preparing ? t('documents.rendering.preparing') : submitting ? t('documents.templates.generate.submitting') : t('documents.templates.generate.submit') }}
                </button>
              </div>
            </div>
          </div>
        </form>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { printHtml } from '@/utils/printHtml'
import { DocumentStillPreparingError, documentErrorMessage } from '@/services/documentRender'
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  XMarkIcon,
  ArrowPathIcon,
  ArrowDownTrayIcon,
  EyeIcon,
} from '@heroicons/vue/24/outline'
import type {
  DocumentTemplate,
  GenerateDocumentResponse,
} from '@/services/documentTemplatesApi'

interface Props {
  show: boolean
  template: DocumentTemplate | null
}

interface Emits {
  (e: 'close'): void
  (e: 'generated', response: GenerateDocumentResponse): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()
const { t } = useI18n()

// State
const submitting = ref(false)
const preparing = ref(false)
const infoMessage = ref<string | null>(null)
const previewing = ref(false)
const errorMessage = ref<string | null>(null)
const docTitle = ref('')
const docLanguage = ref('en')
const entityRef = ref('')
const customDataStr = ref('')
const generationResult = ref<GenerateDocumentResponse | null>(null)
const previewHtml = ref<string | null>(null)

// The preview prints from the browser (or saves as PDF there): no server render.
async function printPreview() {
  if (!previewHtml.value) return
  try {
    await printHtml(previewHtml.value)
  } catch {
    errorMessage.value = t('documents.preview.printFailed')
  }
}
const pdfViewUrl = ref<string | null>(null)

// JSON validation
const jsonError = computed(() => {
  if (!customDataStr.value.trim()) return null
  try {
    JSON.parse(customDataStr.value)
    return null
  } catch {
    return 'Invalid JSON format'
  }
})

async function handlePreview() {
  if (!props.template || !customDataStr.value.trim()) return

  previewing.value = true
  errorMessage.value = null

  try {
    let data: Record<string, any>
    try {
      data = JSON.parse(customDataStr.value)
    } catch {
      errorMessage.value = 'Invalid JSON in custom data field'
      previewing.value = false
      return
    }

    const { documentTemplatesApi } = await import('@/services/documentTemplatesApi')
    const result = await documentTemplatesApi.previewTemplate(props.template.id, {
      data,
      language: docLanguage.value,
    })

    previewHtml.value = result.html_preview
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Failed to generate preview'
  } finally {
    previewing.value = false
  }
}

async function handleGenerate() {
  if (!props.template) return

  submitting.value = true
  errorMessage.value = null
  infoMessage.value = null

  try {
    let data: Record<string, any> | undefined
    if (customDataStr.value.trim()) {
      try {
        data = JSON.parse(customDataStr.value)
      } catch {
        errorMessage.value = 'Invalid JSON in custom data field'
        submitting.value = false
        return
      }
    }

    const { documentTemplatesApi } = await import('@/services/documentTemplatesApi')
    const response = await documentTemplatesApi.generateDocument({
      document_type: props.template.document_type,
      title: docTitle.value.trim(),
      template_id: props.template.id,
      language: docLanguage.value,
      entity_ref: entityRef.value.trim() || undefined,
      data,
    }, { onPreparing: () => { preparing.value = true } })

    generationResult.value = response
    emit('generated', response)

    // Show PDF inline using the same streaming approach as the lease receipt viewer:
    // /api/v1/documents/:id/download redirects to the pre-signed S3 URL which the
    // iframe follows automatically. This streams the PDF inside the modal.
    pdfViewUrl.value = response.download_url
  } catch (err) {
    if (err instanceof DocumentStillPreparingError) infoMessage.value = t('documents.rendering.stillPreparing')
    else errorMessage.value = documentErrorMessage(err, t, 'documents.templates.generate.error')
  } finally {
    submitting.value = false
    preparing.value = false
  }
}

function openInNewTab() {
  if (generationResult.value?.download_url) {
    window.open(generationResult.value.download_url, '_blank')
  }
}

function handleClose() {
  docTitle.value = ''
  docLanguage.value = 'en'
  entityRef.value = ''
  customDataStr.value = ''
  errorMessage.value = null
  infoMessage.value = null
  generationResult.value = null
  previewHtml.value = null
  pdfViewUrl.value = null
  emit('close')
}
</script>
