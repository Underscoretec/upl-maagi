<template>
  <div class="bg-white shadow rounded-lg">
    <div class="px-4 py-5 sm:p-6">
      <div class="flex items-center justify-between mb-6">
        <div>
          <h3 class="text-lg font-medium text-gray-900">{{ t('property.documents.title') }}</h3>
          <p class="mt-1 text-sm text-gray-500">{{ t('property.documents.description') }}</p>
        </div>
        <button
          @click="openUploadDialog"
          type="button"
          class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
        >
          <PlusIcon class="-ml-1 mr-2 h-4 w-4" />
          {{ t('property.documents.add') }}
        </button>
      </div>

      <!-- Upload Area -->
      <div
        v-if="showUploadArea"
        @drop="handleDrop"
        @dragover.prevent
        @dragenter.prevent
        class="mb-6 border-2 border-dashed border-gray-300 rounded-lg p-6 text-center hover:border-gray-400 transition-colors duration-200"
        :class="{ 'border-primary-500 bg-primary-50': isDragOver }"
        @dragenter="isDragOver = true"
        @dragleave="isDragOver = false"
      >
        <DocumentIcon class="mx-auto h-12 w-12 text-gray-400" />
        <div class="mt-4">
          <label for="document-upload" class="cursor-pointer">
            <span class="mt-2 block text-sm font-medium text-gray-900">
              {{ t('property.documents.dropZone.title') }}
            </span>
            <span class="mt-1 block text-sm text-gray-500">
              {{ t('property.documents.dropZone.subtitle') }}
            </span>
            <input
              id="document-upload"
              name="document-upload"
              type="file"
              class="sr-only"
              multiple
              accept=".pdf,.doc,.docx,.xls,.xlsx,.txt,.jpg,.jpeg,.png"
              @change="handleFileSelect"
            />
          </label>
        </div>
        <p class="mt-2 text-xs text-gray-500">
          {{ t('property.documents.supportedFormats') }}
        </p>
      </div>

      <!-- Upload Progress -->
      <div v-if="uploadingFiles.length > 0" class="mb-6">
        <h4 class="text-sm font-medium text-gray-900 mb-3">{{ t('property.documents.uploading') }}</h4>
        <div class="space-y-3">
          <div
            v-for="file in uploadingFiles"
            :key="file.id"
            class="bg-gray-50 rounded-lg p-3"
          >
            <div class="flex items-center justify-between mb-2">
              <div class="flex items-center">
                <component
                  :is="getDocumentIcon(file.file.type)"
                  class="h-5 w-5 text-gray-400 mr-2"
                />
                <span class="text-sm font-medium text-gray-900">{{ file.file.name }}</span>
              </div>
              <span class="text-sm text-gray-500">{{ formatFileSize(file.file.size) }}</span>
            </div>
            <div class="w-full bg-gray-200 rounded-full h-2">
              <div
                class="bg-primary-600 h-2 rounded-full transition-all duration-300"
                :style="{ width: `${file.progress}%` }"
              ></div>
            </div>
            <div class="flex items-center justify-between mt-2">
              <span class="text-xs text-gray-500">{{ file.progress }}%</span>
              <button
                v-if="file.progress < 100"
                @click="cancelUpload(file.id)"
                class="text-xs text-red-600 hover:text-red-700"
              >
                {{ t('common.cancel') }}
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Documents List -->
      <div v-if="documents.length > 0">
        <div class="mb-4 flex items-center justify-between">
          <h4 class="text-sm font-medium text-gray-900">
            {{ t('property.documents.list') }} ({{ documents.length }})
          </h4>
          <div class="flex items-center space-x-2">
            <!-- Filter by type -->
            <select
              v-model="filterType"
              class="text-sm border-gray-300 rounded-md focus:ring-primary-500 focus:border-primary-500"
            >
              <option value="">{{ t('property.documents.filter.all') }}</option>
              <option value="legal">{{ t('property.documents.types.legal') }}</option>
              <option value="financial">{{ t('property.documents.types.financial') }}</option>
              <option value="technical">{{ t('property.documents.types.technical') }}</option>
              <option value="photos">{{ t('property.documents.types.photos') }}</option>
              <option value="other">{{ t('property.documents.types.other') }}</option>
            </select>
            <!-- Sort by -->
            <select
              v-model="sortBy"
              class="text-sm border-gray-300 rounded-md focus:ring-primary-500 focus:border-primary-500"
            >
              <option value="name">{{ t('property.documents.sort.name') }}</option>
              <option value="date">{{ t('property.documents.sort.date') }}</option>
              <option value="size">{{ t('property.documents.sort.size') }}</option>
              <option value="type">{{ t('property.documents.sort.type') }}</option>
            </select>
          </div>
        </div>

        <div class="grid grid-cols-1 gap-3">
          <div
            v-for="document in filteredAndSortedDocuments"
            :key="document.id"
            class="border border-gray-200 rounded-lg p-4 hover:bg-gray-50 transition-colors duration-200"
          >
            <div class="flex items-center justify-between">
              <div class="flex items-center flex-1 min-w-0">
                <component
                  :is="getDocumentIcon(document.mimeType)"
                  class="h-8 w-8 text-gray-400 flex-shrink-0"
                />
                <div class="ml-3 flex-1 min-w-0">
                  <div class="flex items-center">
                    <p class="text-sm font-medium text-gray-900 truncate">
                      {{ document.name }}
                    </p>
                    <span
                      class="ml-2 inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                      :class="getTypeClass(document.type)"
                    >
                      {{ t(`property.documents.types.${document.type}`) }}
                    </span>
                  </div>
                  <div class="flex items-center mt-1 text-sm text-gray-500">
                    <span>{{ formatFileSize(document.size) }}</span>
                    <span class="mx-1">•</span>
                    <span>{{ formatDate(document.uploadedAt) }}</span>
                    <span v-if="document.description" class="mx-1">•</span>
                    <span v-if="document.description" class="truncate">{{ document.description }}</span>
                  </div>
                </div>
              </div>
              <div class="flex items-center space-x-2 ml-4">
                <button
                  @click="downloadDocument(document)"
                  class="p-2 text-gray-400 hover:text-gray-500 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 rounded-md"
                  :title="t('property.documents.download')"
                >
                  <ArrowDownTrayIcon class="h-4 w-4" />
                </button>
                <button
                  @click="previewDocument(document)"
                  class="p-2 text-gray-400 hover:text-gray-500 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 rounded-md"
                  :title="t('property.documents.preview')"
                >
                  <EyeIcon class="h-4 w-4" />
                </button>
                <button
                  @click="editDocument(document)"
                  class="p-2 text-gray-400 hover:text-gray-500 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 rounded-md"
                  :title="t('property.documents.edit')"
                >
                  <PencilIcon class="h-4 w-4" />
                </button>
                <button
                  @click="deleteDocument(document)"
                  class="p-2 text-red-400 hover:text-red-500 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-red-500 rounded-md"
                  :title="t('property.documents.delete')"
                >
                  <TrashIcon class="h-4 w-4" />
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Empty State -->
      <div v-else class="text-center py-12">
        <DocumentIcon class="mx-auto h-12 w-12 text-gray-400" />
        <h3 class="mt-2 text-sm font-medium text-gray-900">{{ t('property.documents.empty.title') }}</h3>
        <p class="mt-1 text-sm text-gray-500">{{ t('property.documents.empty.description') }}</p>
        <div class="mt-6">
          <button
            @click="openUploadDialog"
            type="button"
            class="inline-flex items-center px-4 py-2 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
          >
            <PlusIcon class="-ml-1 mr-2 h-4 w-4" />
            {{ t('property.documents.add') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Document Edit Modal -->
    <DocumentEditModal
      v-if="editingDocument"
      :document="editingDocument"
      @save="handleDocumentUpdate"
      @cancel="editingDocument = null"
    />

    <!-- Document Preview Modal -->
    <DocumentPreviewModal
      v-if="previewingDocument"
      :document="previewingDocument"
      @close="previewingDocument = null"
    />
  </div>
</template>

<script setup lang="ts">
import { confirmDialog } from '@/composables/useConfirmDialog'
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatCalendarDate } from '@/utils/date'
import {
  PlusIcon,
  DocumentIcon,
  ArrowDownTrayIcon,
  EyeIcon,
  PencilIcon,
  TrashIcon
} from '@heroicons/vue/24/outline'
import {
  DocumentTextIcon,
  PhotoIcon,
  DocumentChartBarIcon,
  DocumentIcon as DocumentSolidIcon
} from '@heroicons/vue/24/solid'
import DocumentEditModal from './DocumentEditModal.vue'
import DocumentPreviewModal from './DocumentPreviewModal.vue'
import { DocumentService } from '@/services/documentService'
import type { PropertyDocument, DocumentType } from '@/types/property'

interface Props {
  propertyId: string
}

const props = defineProps<Props>()
const { t } = useI18n()

// Reactive state
const documents = ref<PropertyDocument[]>([])
const uploadingFiles = ref<Array<{
  id: string
  file: File
  progress: number
  type: DocumentType
  description: string
}>>([])
const showUploadArea = ref(false)
const isDragOver = ref(false)
const filterType = ref<DocumentType | ''>('')
const sortBy = ref<'name' | 'date' | 'size' | 'type'>('date')
const editingDocument = ref<PropertyDocument | null>(null)
const previewingDocument = ref<PropertyDocument | null>(null)

// Computed
const filteredAndSortedDocuments = computed(() => {
  let filtered = documents.value

  // Filter by type
  if (filterType.value) {
    filtered = filtered.filter(doc => doc.type === filterType.value)
  }

  // Sort
  filtered.sort((a, b) => {
    switch (sortBy.value) {
      case 'name':
        return a.name.localeCompare(b.name)
      case 'date':
        return new Date(b.uploadedAt).getTime() - new Date(a.uploadedAt).getTime()
      case 'size':
        return b.size - a.size
      case 'type':
        return a.type.localeCompare(b.type)
      default:
        return 0
    }
  })

  return filtered
})

// Methods
function openUploadDialog() {
  showUploadArea.value = !showUploadArea.value
}

function handleFileSelect(event: Event) {
  const target = event.target as HTMLInputElement
  if (target.files) {
    handleFiles(Array.from(target.files))
  }
}

function handleDrop(event: DragEvent) {
  event.preventDefault()
  isDragOver.value = false
  
  if (event.dataTransfer?.files) {
    handleFiles(Array.from(event.dataTransfer.files))
  }
}

async function handleFiles(files: File[]) {
  for (const file of files) {
    const uploadId = `upload-${Date.now()}-${Math.random()}`
    const uploadFile = {
      id: uploadId,
      file,
      progress: 0,
      type: detectDocumentType(file),
      description: ''
    }

    uploadingFiles.value.push(uploadFile)

    try {
      // Simulate upload progress
      const progressInterval = setInterval(() => {
        const fileIndex = uploadingFiles.value.findIndex(f => f.id === uploadId)
        if (fileIndex !== -1) {
          uploadingFiles.value[fileIndex].progress += Math.random() * 20
          if (uploadingFiles.value[fileIndex].progress >= 100) {
            uploadingFiles.value[fileIndex].progress = 100
            clearInterval(progressInterval)
          }
        }
      }, 500)

      // Actual upload
      const uploadedDocument = await DocumentService.uploadDocument(
        props.propertyId,
        file,
        uploadFile.type,
        uploadFile.description
      )

      // Add to documents list
      documents.value.unshift(uploadedDocument)

      // Remove from uploading list
      uploadingFiles.value = uploadingFiles.value.filter(f => f.id !== uploadId)
    } catch (error) {
      console.error('Upload failed:', error)
      // Remove failed upload
      uploadingFiles.value = uploadingFiles.value.filter(f => f.id !== uploadId)
    }
  }
}

function cancelUpload(uploadId: string) {
  uploadingFiles.value = uploadingFiles.value.filter(f => f.id !== uploadId)
}

function detectDocumentType(file: File): DocumentType {
  const fileName = file.name.toLowerCase()
  const mimeType = file.type.toLowerCase()

  if (mimeType.startsWith('image/')) {
    return 'photos'
  }
  
  if (fileName.includes('contract') || fileName.includes('deed') || fileName.includes('legal')) {
    return 'legal'
  }
  
  if (fileName.includes('invoice') || fileName.includes('financial') || fileName.includes('tax')) {
    return 'financial'
  }
  
  if (fileName.includes('inspection') || fileName.includes('technical') || fileName.includes('report')) {
    return 'technical'
  }
  
  return 'other'
}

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

async function downloadDocument(document: PropertyDocument) {
  try {
    await DocumentService.downloadDocument(document.id)
  } catch (error) {
    console.error('Download failed:', error)
  }
}

function previewDocument(document: PropertyDocument) {
  previewingDocument.value = document
}

function editDocument(document: PropertyDocument) {
  editingDocument.value = document
}

async function handleDocumentUpdate(updatedDocument: PropertyDocument) {
  try {
    await DocumentService.updateDocument(updatedDocument.id, updatedDocument)
    const index = documents.value.findIndex(d => d.id === updatedDocument.id)
    if (index !== -1) {
      documents.value[index] = updatedDocument
    }
    editingDocument.value = null
  } catch (error) {
    console.error('Update failed:', error)
  }
}

async function deleteDocument(document: PropertyDocument) {
  if (await confirmDialog({ message: t('property.documents.confirmDelete', { name: document.name }), tone: 'danger' })) {
    try {
      await DocumentService.deleteDocument(document.id, props.propertyId)
      documents.value = documents.value.filter(d => d.id !== document.id)
    } catch (error) {
      console.error('Delete failed:', error)
    }
  }
}

// Lifecycle
onMounted(async () => {
  try {
    documents.value = await DocumentService.getPropertyDocuments(props.propertyId)
  } catch (error) {
    console.error('Failed to load documents:', error)
  }
})
</script>