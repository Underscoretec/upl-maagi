<template>
  <div class="space-y-4">
    <!-- Upload Area -->
    <div
      ref="dropZone"
      @dragover.prevent="handleDragOver"
      @dragleave.prevent="handleDragLeave"
      @drop.prevent="handleDrop"
      @click="openFileDialog"
      :class="[
        'relative border-2 border-dashed rounded-lg p-8 text-center cursor-pointer transition-all duration-200',
        isDragOver ? 'border-primary-400 bg-primary-50' : 'border-gray-300 hover:border-gray-400',
        disabled ? 'opacity-50 cursor-not-allowed' : ''
      ]"
    >
      <!-- Upload Icon and Text -->
      <div class="space-y-4">
        <div class="mx-auto flex justify-center">
          <CloudArrowUpIcon 
            :class="[
              'h-16 w-16',
              isDragOver ? 'text-primary-500' : 'text-gray-400'
            ]" 
          />
        </div>
        
        <div>
          <h3 :class="['text-lg font-medium', isDragOver ? 'text-primary-700' : 'text-gray-900']">
            {{ isDragOver ? t('property.dropImagesHere') : t('property.uploadImages') }}
          </h3>
          <p class="text-sm text-gray-500 mt-1">
            {{ t('property.imageUploadHint') }}
          </p>
          <p class="text-xs text-gray-400 mt-2">
            {{ t('property.supportedFormats') }}: JPG, PNG, WebP ({{ t('property.maxFileSize') }}: {{ maxFileSizeMB }}MB)
          </p>
        </div>
        
        <button
          type="button"
          :disabled="disabled"
          class="btn-primary"
        >
          <PhotoIcon class="h-5 w-5 mr-2" />
          {{ t('property.selectImages') }}
        </button>
      </div>

      <!-- Hidden File Input -->
      <input
        ref="fileInput"
        type="file"
        multiple
        accept="image/*"
        @change="handleFileSelect"
        class="hidden"
        :disabled="disabled"
      />

      <!-- Loading Overlay -->
      <div v-if="isUploading || isOptimizing" class="absolute inset-0 bg-white bg-opacity-75 flex items-center justify-center rounded-lg">
        <div class="text-center">
          <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600 mx-auto mb-2"></div>
          <p class="text-sm text-gray-600">
            {{ isOptimizing ? 'Optimizing images...' : t('property.uploadingImages') }}...
          </p>
        </div>
      </div>
    </div>

    <!-- Upload Progress -->
    <div v-if="uploadProgress.length > 0" class="space-y-2">
      <h4 class="text-sm font-medium text-gray-900">{{ t('property.uploadProgress') }}</h4>
      <div class="space-y-2">
        <div
          v-for="progress in uploadProgress"
          :key="progress.id"
          class="flex items-center space-x-3 p-2 bg-gray-50 rounded-md"
        >
          <div class="flex-shrink-0">
            <img
              :src="progress.preview"
              :alt="progress.name"
              class="h-10 w-10 object-cover rounded-md"
            />
          </div>
          <div class="flex-1 min-w-0">
            <p class="text-sm font-medium text-gray-900 truncate">{{ progress.name }}</p>
            <div class="w-full bg-gray-200 rounded-full h-2 mt-1">
              <div
                class="bg-primary-600 h-2 rounded-full transition-all duration-300"
                :style="{ width: `${progress.progress}%` }"
              ></div>
            </div>
            <p class="text-xs text-gray-500 mt-1">
              {{ progress.progress }}% • {{ formatFileSize(progress.size) }}
            </p>
          </div>
          <div class="flex-shrink-0">
            <CheckCircleIcon v-if="progress.progress === 100" class="h-5 w-5 text-green-500" />
            <XMarkIcon v-else-if="progress.error" class="h-5 w-5 text-red-500" />
          </div>
        </div>
      </div>
    </div>

    <!-- Image Previews -->
    <div v-if="imagePrews.length > 0" class="space-y-4">
      <div class="flex items-center justify-between">
        <h4 class="text-sm font-medium text-gray-900">
          {{ t('property.selectedImages') }} ({{ imagePrews.length }})
        </h4>
        <button
          type="button"
          @click="clearAllImages"
          class="text-sm text-red-600 hover:text-red-700"
        >
          {{ t('property.clearAll') }}
        </button>
      </div>

      <div class="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-4">
        <div
          v-for="(preview, index) in imagePrews"
          :key="preview.id"
          class="relative group"
        >
          <div class="aspect-square bg-gray-100 rounded-lg overflow-hidden">
            <img
              :src="preview.thumbnailUrl || preview.url"
              :alt="`Preview ${index + 1}`"
              class="w-full h-full object-cover group-hover:opacity-75 transition-opacity duration-200"
            />
          </div>

          <!-- Image Actions Overlay -->
          <div class="absolute inset-0 flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity duration-200">
            <div class="flex space-x-2">
              <button
                @click="setAsPrimary(index)"
                :class="[
                  'p-2 rounded-full text-white transition-colors duration-200',
                  preview.isPrimary ? 'bg-primary-600' : 'bg-gray-600 hover:bg-primary-600'
                ]"
                :title="preview.isPrimary ? t('property.primaryImage') : t('property.setAsPrimary')"
              >
                <StarIcon class="h-4 w-4" />
              </button>
              <button
                @click="removeImage(index)"
                class="p-2 bg-red-600 hover:bg-red-700 rounded-full text-white transition-colors duration-200"
                :title="t('common.delete')"
              >
                <TrashIcon class="h-4 w-4" />
              </button>
            </div>
          </div>

          <!-- Primary Badge -->
          <div v-if="preview.isPrimary" class="absolute top-2 left-2">
            <span class="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-primary-600 text-white">
              <StarIcon class="h-3 w-3 mr-1" />
              {{ t('property.primaryImage') }}
            </span>
          </div>

          <!-- File Info -->
          <div class="mt-2">
            <p class="text-xs text-gray-900 font-medium truncate">{{ preview.file.name }}</p>
            <p class="text-xs text-gray-500">{{ formatFileSize(preview.file.size) }}</p>
            <p v-if="preview.dimensions" class="text-xs text-gray-400">
              {{ preview.dimensions.width }}×{{ preview.dimensions.height }}
            </p>
          </div>
        </div>
      </div>

      <!-- Reorder Instructions -->
      <div class="text-xs text-gray-500 text-center p-2 bg-gray-50 rounded-md">
        <InformationCircleIcon class="h-4 w-4 inline mr-1" />
        {{ t('property.imageReorderHint') }}
      </div>
    </div>

    <!-- Error Messages -->
    <div v-if="errors.length > 0" class="space-y-2">
      <div
        v-for="error in errors"
        :key="error.id"
        class="p-3 bg-red-50 border border-red-200 rounded-md"
      >
        <div class="flex">
          <ExclamationTriangleIcon class="h-5 w-5 text-red-400 mr-2 flex-shrink-0" />
          <div>
            <p class="text-sm text-red-800">
              <strong>{{ error.fileName }}:</strong> {{ error.message }}
            </p>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onBeforeUnmount } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  CloudArrowUpIcon,
  PhotoIcon,
  CheckCircleIcon,
  XMarkIcon,
  StarIcon,
  TrashIcon,
  ExclamationTriangleIcon,
  InformationCircleIcon
} from '@heroicons/vue/24/outline'
import ImageOptimizationService from '@/services/imageOptimization'

interface Props {
  modelValue: File[]
  maxFiles?: number
  maxFileSize?: number // in bytes
  acceptedTypes?: string[]
  disabled?: boolean
}

interface Emits {
  (e: 'update:modelValue', files: File[]): void
  (e: 'upload-start', files: File[]): void
  (e: 'upload-progress', progress: UploadProgress[]): void
  (e: 'upload-complete', results: UploadResult[]): void
  (e: 'error', error: UploadError): void
}

interface ImagePreview {
  id: string
  file: File
  url: string
  isPrimary: boolean
  thumbnailUrl?: string
  optimizedUrl?: string
  compressionRatio?: number
  dimensions?: {
    width: number
    height: number
  }
}

interface UploadProgress {
  id: string
  name: string
  size: number
  progress: number
  preview: string
  error?: string
}

interface UploadResult {
  id: string
  file: File
  url: string
  success: boolean
  error?: string
}

interface UploadError {
  id: string
  fileName: string
  message: string
}

const props = withDefaults(defineProps<Props>(), {
  maxFiles: 10,
  maxFileSize: 5 * 1024 * 1024, // 5MB
  acceptedTypes: () => ['image/jpeg', 'image/png', 'image/webp'],
  disabled: false
})

const emit = defineEmits<Emits>()
const { t } = useI18n()

// Component state
const dropZone = ref<HTMLElement>()
const fileInput = ref<HTMLInputElement>()
const isDragOver = ref(false)
const isUploading = ref(false)
const isOptimizing = ref(false)
const imagePrews = ref<ImagePreview[]>([])
const uploadProgress = ref<UploadProgress[]>([])
const errors = ref<UploadError[]>([])

// Computed
const maxFileSizeMB = computed(() => Math.round(props.maxFileSize / (1024 * 1024)))

// Methods
function generateId(): string {
  return Math.random().toString(36).substring(2) + Date.now().toString(36)
}

function openFileDialog() {
  if (!props.disabled && fileInput.value) {
    fileInput.value.click()
  }
}

function handleDragOver(event: DragEvent) {
  if (props.disabled) return
  isDragOver.value = true
}

function handleDragLeave(event: DragEvent) {
  if (props.disabled) return
  isDragOver.value = false
}

async function handleDrop(event: DragEvent) {
  if (props.disabled) return
  isDragOver.value = false
  
  const files = Array.from(event.dataTransfer?.files || [])
  await processFiles(files)
}

async function handleFileSelect(event: Event) {
  if (props.disabled) return
  
  const files = Array.from((event.target as HTMLInputElement).files || [])
  await processFiles(files)
  
  // Reset file input
  if (fileInput.value) {
    fileInput.value.value = ''
  }
}

async function processFiles(files: File[]) {
  errors.value = []
  
  // Validate files
  const validFiles: File[] = []
  
  files.forEach(file => {
    const error = validateFile(file)
    if (error) {
      errors.value.push(error)
    } else {
      validFiles.push(file)
    }
  })
  
  // Check total file count
  if (imagePrews.value.length + validFiles.length > props.maxFiles) {
    errors.value.push({
      id: generateId(),
      fileName: '',
      message: t('property.tooManyFiles', { max: props.maxFiles })
    })
    return
  }
  
  // Create previews and optimize images
  await createPreviewsWithOptimization(validFiles)
  
  // Emit updated files
  updateModelValue()
  
  // Start upload simulation (replace with actual upload logic)
  if (validFiles.length > 0) {
    simulateUpload(validFiles)
  }
}

function validateFile(file: File): UploadError | null {
  // Check file type
  if (!props.acceptedTypes.includes(file.type)) {
    return {
      id: generateId(),
      fileName: file.name,
      message: t('property.invalidFileType')
    }
  }
  
  // Check file size
  if (file.size > props.maxFileSize) {
    return {
      id: generateId(),
      fileName: file.name,
      message: t('property.fileTooLarge', { max: maxFileSizeMB.value })
    }
  }
  
  return null
}

async function createPreviewsWithOptimization(files: File[]) {
  isOptimizing.value = true
  
  try {
    for (const file of files) {
      try {
        // Get basic image info
        const imageInfo = await ImageOptimizationService.getImageInfo(file)
        
        // Generate thumbnail
        const thumbnailResult = await ImageOptimizationService.generateThumbnail(file, {
          width: 300,
          height: 300,
          quality: 0.8
        })
        
        // Create preview with optimization data
        const preview: ImagePreview = {
          id: generateId(),
          file,
          url: URL.createObjectURL(file),
          thumbnailUrl: thumbnailResult.url,
          isPrimary: imagePrews.value.length === 0, // First image is primary by default
          dimensions: {
            width: imageInfo.width,
            height: imageInfo.height
          }
        }
        
        imagePrews.value.push(preview)
      } catch (error) {
        console.error('Failed to optimize image:', file.name, error)
        
        // Fallback: create preview without optimization
        const preview: ImagePreview = {
          id: generateId(),
          file,
          url: URL.createObjectURL(file),
          isPrimary: imagePrews.value.length === 0
        }
        imagePrews.value.push(preview)
        
        // Add error
        errors.value.push({
          id: generateId(),
          fileName: file.name,
          message: 'Image optimization failed, using original'
        })
      }
    }
  } finally {
    isOptimizing.value = false
  }
}

function simulateUpload(files: File[]) {
  isUploading.value = true
  emit('upload-start', files)
  
  // Create progress tracking
  const progressTracking: UploadProgress[] = files.map(file => ({
    id: generateId(),
    name: file.name,
    size: file.size,
    progress: 0,
    preview: URL.createObjectURL(file)
  }))
  
  uploadProgress.value = progressTracking
  
  // Simulate upload progress
  progressTracking.forEach((progress, index) => {
    const interval = setInterval(() => {
      progress.progress += Math.random() * 20
      if (progress.progress >= 100) {
        progress.progress = 100
        clearInterval(interval)
        
        // Check if all uploads are complete
        if (progressTracking.every(p => p.progress === 100)) {
          isUploading.value = false
          
          // Clear progress after delay
          setTimeout(() => {
            uploadProgress.value = []
          }, 2000)
          
          // Emit completion
          const results: UploadResult[] = progressTracking.map(p => ({
            id: p.id,
            file: files[progressTracking.indexOf(p)],
            url: p.preview,
            success: true
          }))
          
          emit('upload-complete', results)
        }
      }
    }, 100)
  })
}

function removeImage(index: number) {
  const preview = imagePrews.value[index]
  
  // Revoke object URLs to prevent memory leaks
  URL.revokeObjectURL(preview.url)
  if (preview.thumbnailUrl) {
    URL.revokeObjectURL(preview.thumbnailUrl)
  }
  if (preview.optimizedUrl) {
    URL.revokeObjectURL(preview.optimizedUrl)
  }
  
  // Remove from previews
  imagePrews.value.splice(index, 1)
  
  // If removed image was primary, set first image as primary
  if (preview.isPrimary && imagePrews.value.length > 0) {
    imagePrews.value[0].isPrimary = true
  }
  
  updateModelValue()
}

function setAsPrimary(index: number) {
  // Remove primary flag from all images
  imagePrews.value.forEach(preview => {
    preview.isPrimary = false
  })
  
  // Set selected image as primary
  imagePrews.value[index].isPrimary = true
  
  updateModelValue()
}

function clearAllImages() {
  // Revoke all object URLs
  imagePrews.value.forEach(preview => {
    URL.revokeObjectURL(preview.url)
    if (preview.thumbnailUrl) {
      URL.revokeObjectURL(preview.thumbnailUrl)
    }
    if (preview.optimizedUrl) {
      URL.revokeObjectURL(preview.optimizedUrl)
    }
  })
  
  // Clear arrays
  imagePrews.value = []
  uploadProgress.value = []
  errors.value = []
  
  updateModelValue()
}

function updateModelValue() {
  const files = imagePrews.value.map(preview => preview.file)
  emit('update:modelValue', files)
}

function formatFileSize(bytes: number): string {
  const sizes = ['Bytes', 'KB', 'MB', 'GB']
  if (bytes === 0) return '0 Bytes'
  const i = Math.floor(Math.log(bytes) / Math.log(1024))
  return Math.round(bytes / Math.pow(1024, i) * 100) / 100 + ' ' + sizes[i]
}

// Cleanup
onBeforeUnmount(() => {
  // Revoke all object URLs to prevent memory leaks
  imagePrews.value.forEach(preview => {
    URL.revokeObjectURL(preview.url)
    if (preview.thumbnailUrl) {
      URL.revokeObjectURL(preview.thumbnailUrl)
    }
    if (preview.optimizedUrl) {
      URL.revokeObjectURL(preview.optimizedUrl)
    }
  })
  
  uploadProgress.value.forEach(progress => {
    URL.revokeObjectURL(progress.preview)
  })
})
</script>

<style scoped>
/* Add any specific styles here if needed */
</style>