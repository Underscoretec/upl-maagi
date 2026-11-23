<template>
  <div class="fixed inset-0 z-50 overflow-y-auto">
    <div class="flex min-h-screen items-center justify-center px-4 pt-4 pb-20 text-center sm:block sm:p-0">
      <!-- Background overlay -->
      <div
        class="fixed inset-0 bg-gray-900 bg-opacity-75 transition-opacity"
        @click="$emit('close')"
      ></div>

      <!-- Modal panel -->
      <div class="inline-block transform overflow-hidden rounded-lg bg-white text-left align-bottom shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-4xl sm:align-middle">
        <!-- Header -->
        <div class="bg-white px-4 pt-5 pb-4 sm:p-6 sm:pb-4">
          <div class="flex items-center justify-between">
            <div class="flex items-center">
              <component
                :is="getDocumentIcon(document.mimeType)"
                class="h-8 w-8 text-gray-400 mr-3"
              />
              <div>
                <h3 class="text-lg font-medium leading-6 text-gray-900">
                  {{ document.name }}
                </h3>
                <div class="mt-1 flex items-center text-sm text-gray-500">
                  <span>{{ formatFileSize(document.size) }}</span>
                  <span class="mx-1">•</span>
                  <span>{{ formatDate(document.uploadedAt) }}</span>
                  <span
                    v-if="document.type"
                    class="ml-2 inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                    :class="getTypeClass(document.type)"
                  >
                    {{ t(`property.documents.types.${document.type}`) }}
                  </span>
                </div>
              </div>
            </div>
            <div class="flex items-center space-x-2">
              <button
                @click="downloadDocument"
                class="inline-flex items-center px-3 py-2 border border-gray-300 shadow-sm text-sm leading-4 font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
              >
                <ArrowDownTrayIcon class="h-4 w-4 mr-2" />
                {{ t('property.documents.download') }}
              </button>
              <button
                @click="$emit('close')"
                class="inline-flex items-center p-2 border border-transparent rounded-md text-gray-400 hover:text-gray-500 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
              >
                <XMarkIcon class="h-6 w-6" />
              </button>
            </div>
          </div>
        </div>

        <!-- Content -->
        <div class="px-4 pb-4 sm:px-6 sm:pb-6">
          <!-- Loading state -->
          <div v-if="loading" class="flex justify-center items-center h-96">
            <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
          </div>

          <!-- Error state -->
          <div v-else-if="error" class="flex flex-col items-center justify-center h-96 text-center">
            <ExclamationTriangleIcon class="h-12 w-12 text-red-500 mb-4" />
            <h3 class="text-lg font-medium text-gray-900 mb-2">{{ t('property.documents.preview.error.title') }}</h3>
            <p class="text-sm text-gray-500 mb-4">{{ error }}</p>
            <button
              @click="retryPreview"
              class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
            >
              {{ t('common.retry') }}
            </button>
          </div>

          <!-- Preview content -->
          <div v-else class="max-h-[70vh] overflow-auto">
            <!-- Image preview -->
            <div v-if="isImage" class="flex justify-center">
              <img
                :src="previewUrl"
                :alt="document.name"
                class="max-w-full max-h-full object-contain rounded-lg shadow-lg"
                @load="loading = false"
                @error="handlePreviewError"
              />
            </div>

            <!-- PDF preview -->
            <div v-else-if="isPDF" class="w-full">
              <iframe
                :src="previewUrl"
                class="w-full h-[70vh] border-0 rounded-lg"
                @load="loading = false"
                @error="handlePreviewError"
              ></iframe>
            </div>

            <!-- Text preview -->
            <div v-else-if="isText" class="bg-gray-50 rounded-lg p-4">
              <pre class="whitespace-pre-wrap text-sm text-gray-900 font-mono">{{ textContent }}</pre>
            </div>

            <!-- Unsupported file type -->
            <div v-else class="flex flex-col items-center justify-center h-96 text-center">
              <component
                :is="getDocumentIcon(document.mimeType)"
                class="h-16 w-16 text-gray-300 mb-4"
              />
              <h3 class="text-lg font-medium text-gray-900 mb-2">
                {{ t('property.documents.preview.unsupported.title') }}
              </h3>
              <p class="text-sm text-gray-500 mb-4">
                {{ t('property.documents.preview.unsupported.description') }}
              </p>
              <button
                @click="downloadDocument"
                class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
              >
                <ArrowDownTrayIcon class="h-4 w-4 mr-2" />
                {{ t('property.documents.download') }}
              </button>
            </div>
          </div>

          <!-- Document metadata -->
          <div v-if="document.description || document.tags?.length" class="mt-6 border-t border-gray-200 pt-4">
            <div v-if="document.description" class="mb-4">
              <h4 class="text-sm font-medium text-gray-900 mb-2">{{ t('property.documents.description') }}</h4>
              <p class="text-sm text-gray-600">{{ document.description }}</p>
            </div>
            <div v-if="document.tags?.length" class="mb-4">
              <h4 class="text-sm font-medium text-gray-900 mb-2">{{ t('property.documents.tags') }}</h4>
              <div class="flex flex-wrap gap-2">
                <span
                  v-for="tag in document.tags"
                  :key="tag"
                  class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-gray-100 text-gray-800"
                >
                  {{ tag }}
                </span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatCalendarDate } from '@/utils/date'
import {
  ArrowDownTrayIcon,
  XMarkIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'
import {
  DocumentTextIcon,
  PhotoIcon,
  DocumentChartBarIcon,
  DocumentIcon as DocumentSolidIcon
} from '@heroicons/vue/24/solid'
import { DocumentService } from '@/services/documentService'
import type { PropertyDocument, DocumentType } from '@/types/property'

interface Props {
  document: PropertyDocument
}

interface Emits {
  (e: 'close'): void
}

const props = defineProps<Props>()
defineEmits<Emits>()
const { t } = useI18n()

// State
const loading = ref(true)
const error = ref<string | undefined>(undefined)
const previewUrl = ref<string | undefined>(undefined)
const textContent = ref<string>('')

// Computed
const isImage = computed(() => props.document.mimeType.startsWith('image/'))
const isPDF = computed(() => props.document.mimeType.includes('pdf'))
const isText = computed(() => {
  return props.document.mimeType.startsWith('text/') ||
         props.document.mimeType.includes('json') ||
         props.document.name.endsWith('.txt') ||
         props.document.name.endsWith('.md')
})

// Methods
function getDocumentIcon(mimeType: string) {
  if (mimeType.startsWith('image/')) {
    return PhotoIcon
  }
  if (mimeType.includes('pdf') || mimeType.includes('document')) {
    return DocumentTextIcon
  }
  if (mimeType.includes('spreadsheet') || mimeType.includes('excel')) {
    return DocumentChartBarIcon
  }
  return DocumentSolidIcon
}

function getTypeClass(type: DocumentType): string {
  const classes = {
    legal: 'bg-red-100 text-red-800',
    financial: 'bg-green-100 text-green-800',
    technical: 'bg-blue-100 text-blue-800',
    photos: 'bg-purple-100 text-purple-800',
    other: 'bg-gray-100 text-gray-800'
  }
  return classes[type] || classes.other
}

function formatFileSize(bytes: number): string {
  const sizes = ['Bytes', 'KB', 'MB', 'GB']
  if (bytes === 0) return '0 Byte'
  const i = Math.floor(Math.log(bytes) / Math.log(1024))
  return Math.round(bytes / Math.pow(1024, i) * 100) / 100 + ' ' + sizes[i]
}

function formatDate(dateString: string): string {
  return formatCalendarDate(dateString)
}

async function loadPreview() {
  loading.value = true
  error.value = undefined

  try {
    if (isImage.value || isPDF.value) {
      // Get preview URL for images and PDFs
      previewUrl.value = await DocumentService.getPreviewUrl(props.document.id)
    } else if (isText.value) {
      // Load text content for text files
      textContent.value = await DocumentService.getTextContent(props.document.id)
    }
    
    // Set loading to false for text files immediately
    if (isText.value) {
      loading.value = false
    }
  } catch (err) {
    error.value = t('property.documents.preview.error.loadFailed')
    loading.value = false
  }
}

function handlePreviewError() {
  error.value = t('property.documents.preview.error.displayFailed')
  loading.value = false
}

function retryPreview() {
  loadPreview()
}

async function downloadDocument() {
  try {
    await DocumentService.downloadDocument(props.document.id)
  } catch (error) {
    console.error('Download failed:', error)
  }
}

// Lifecycle
onMounted(() => {
  loadPreview()
})
</script>