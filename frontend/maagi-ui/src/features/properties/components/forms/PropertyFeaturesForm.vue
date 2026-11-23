<template>
  <div class="property-features-form">
    <div class="card p-6">
      <h2 class="text-lg font-semibold text-gray-900 mb-1">
        {{ $t('properties.wizard.steps.features.title') }}
      </h2>
      <p class="text-sm text-gray-600 mb-6">
        {{ $t('properties.wizard.steps.features.description') }}
      </p>

      <div class="space-y-8">
        <!-- Features & Amenities -->
        <div>
          <h3 class="text-md font-medium text-gray-900 mb-4">
            {{ $t('properties.wizard.features.amenitiesTitle') }}
          </h3>

          <!-- Feature Categories -->
          <div class="space-y-6">
            <!-- Interior Features -->
            <div>
              <h4 class="text-sm font-medium text-gray-700 mb-3">
                {{ $t('properties.wizard.features.interior') }}
              </h4>
              <div class="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-4">
                <label
                  v-for="feature in interiorFeatures"
                  :key="feature.key"
                  class="flex items-center p-3 border rounded-lg cursor-pointer transition-colors"
                  :class="[
                    localData.characteristics?.[feature.key]
                      ? 'border-blue-500 bg-blue-50'
                      : 'border-gray-200 hover:border-gray-300'
                  ]"
                >
                  <input
                    type="checkbox"
                    v-model="localData.characteristics![feature.key]"
                    class="h-5 w-5 rounded border-2 border-gray-400 text-blue-600 focus:ring-2 focus:ring-blue-500 focus:ring-offset-1 checked:bg-blue-600 checked:border-blue-600"
                  />
                  <span class="ml-2 text-sm text-gray-900">
                    {{ t(feature.label) }}
                  </span>
                </label>
              </div>
            </div>

            <!-- Exterior Features -->
            <div>
              <h4 class="text-sm font-medium text-gray-700 mb-3">
                {{ $t('properties.wizard.features.exterior') }}
              </h4>
              <div class="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-4">
                <label
                  v-for="feature in exteriorFeatures"
                  :key="feature.key"
                  class="flex items-center p-3 border rounded-lg cursor-pointer transition-colors"
                  :class="[
                    localData.characteristics?.[feature.key]
                      ? 'border-blue-500 bg-blue-50'
                      : 'border-gray-200 hover:border-gray-300'
                  ]"
                >
                  <input
                    type="checkbox"
                    v-model="localData.characteristics![feature.key]"
                    class="h-5 w-5 rounded border-2 border-gray-400 text-blue-600 focus:ring-2 focus:ring-blue-500 focus:ring-offset-1 checked:bg-blue-600 checked:border-blue-600"
                  />
                  <span class="ml-2 text-sm text-gray-900">
                    {{ t(feature.label) }}
                  </span>
                </label>
              </div>
            </div>

            <!-- Accessibility & Comfort -->
            <div>
              <h4 class="text-sm font-medium text-gray-700 mb-3">
                {{ $t('properties.wizard.features.accessibility') }}
              </h4>
              <div class="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-4">
                <label
                  v-for="feature in accessibilityFeatures"
                  :key="feature.key"
                  class="flex items-center p-3 border rounded-lg cursor-pointer transition-colors"
                  :class="[
                    localData.characteristics?.[feature.key]
                      ? 'border-blue-500 bg-blue-50'
                      : 'border-gray-200 hover:border-gray-300'
                  ]"
                >
                  <input
                    type="checkbox"
                    v-model="localData.characteristics![feature.key]"
                    class="h-5 w-5 rounded border-2 border-gray-400 text-blue-600 focus:ring-2 focus:ring-blue-500 focus:ring-offset-1 checked:bg-blue-600 checked:border-blue-600"
                  />
                  <span class="ml-2 text-sm text-gray-900">
                    {{ t(feature.label) }}
                  </span>
                </label>
              </div>
            </div>
          </div>

          <!-- Selected Features Summary -->
          <div v-if="selectedFeaturesCount > 0" class="mt-4 p-3 bg-blue-50 rounded-lg">
            <p class="text-sm text-blue-800">
              {{ selectedFeaturesCount }} {{ $t('properties.wizard.features.featuresSelected') }}
            </p>
          </div>
        </div>

        <!-- Property Media Upload -->
        <div class="border-t border-gray-200 pt-8">
          <h3 class="text-md font-medium text-gray-900 mb-2">
            {{ $t('properties.wizard.features.photos') }}
          </h3>
          <p class="text-sm text-gray-600 mb-4">
            {{ $t('properties.wizard.features.photosDescription') }}
          </p>

          <!-- TODO: This is a placeholder for photo upload functionality -->
          <!-- Backend API endpoint for photo upload needs to be implemented -->
          <div class="space-y-4">
            <!-- Upload Area -->
            <div
              @dragover.prevent="isDragging = true"
              @dragleave.prevent="isDragging = false"
              @drop.prevent="handleDrop"
              :class="[
                'border-2 border-dashed rounded-lg p-8 text-center transition-colors',
                isDragging
                  ? 'border-blue-500 bg-blue-50'
                  : 'border-gray-300 hover:border-gray-400'
              ]"
            >
              <input
                ref="fileInput"
                type="file"
                multiple
                accept="image/*"
                class="hidden"
                @change="handleFileSelect"
              />

              <div class="space-y-2">
                <PhotoIcon class="mx-auto h-12 w-12 text-gray-400" />
                <div class="text-sm text-gray-600">
                  <button
                    type="button"
                    @click="$refs.fileInput?.click()"
                    class="font-medium text-blue-600 hover:text-blue-500"
                  >
                    {{ $t('properties.wizard.features.uploadPhotos') }}
                  </button>
                  {{ $t('properties.wizard.features.orDragDrop') }}
                </div>
                <p class="text-xs text-gray-500">
                  {{ $t('properties.wizard.features.photoRequirements') }}
                </p>
              </div>
            </div>

            <!-- Preview Grid -->
            <div v-if="previewImages.length > 0" class="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-4">
              <div
                v-for="(preview, index) in previewImages"
                :key="index"
                class="relative group"
              >
                <img
                  :src="preview.url"
                  :alt="`Preview ${index + 1}`"
                  class="w-full h-32 object-cover rounded-lg border border-gray-200"
                />

                <!-- Primary Badge -->
                <div
                  v-if="index === 0"
                  class="absolute top-2 left-2 px-2 py-1 bg-blue-600 text-white text-xs font-medium rounded"
                >
                  {{ $t('properties.wizard.features.primary') }}
                </div>

                <!-- Actions -->
                <div class="absolute inset-0 bg-black bg-opacity-0 group-hover:bg-opacity-40 transition-opacity rounded-lg flex items-center justify-center opacity-0 group-hover:opacity-100">
                  <div class="flex space-x-2">
                    <button
                      v-if="index !== 0"
                      type="button"
                      @click="setPrimaryImage(index)"
                      class="p-2 bg-white rounded-full hover:bg-gray-100 transition-colors"
                      :title="$t('properties.wizard.features.setPrimary')"
                    >
                      <StarIcon class="h-4 w-4 text-gray-700" />
                    </button>
                    <button
                      type="button"
                      @click="removeImage(index)"
                      class="p-2 bg-white rounded-full hover:bg-gray-100 transition-colors"
                      :title="$t('common.delete')"
                    >
                      <TrashIcon class="h-4 w-4 text-red-600" />
                    </button>
                  </div>
                </div>

                <!-- File info -->
                <div class="mt-1 text-xs text-gray-500 truncate">
                  {{ preview.file.name }}
                </div>
              </div>
            </div>

            <!-- Upload Note -->
            <div class="bg-yellow-50 border border-yellow-200 rounded-lg p-4">
              <div class="flex">
                <ExclamationTriangleIcon class="h-5 w-5 text-yellow-600 mr-2 flex-shrink-0 mt-0.5" />
                <div class="text-sm text-yellow-800">
                  <p class="font-medium mb-1">{{ $t('properties.wizard.features.uploadNote') }}</p>
                  <p>{{ $t('properties.wizard.features.uploadNoteDescription') }}</p>
                </div>
              </div>
            </div>
          </div>

          <!-- Virtual Tour URL (Optional) -->
          <div class="mt-6">
            <label for="virtual-tour" class="label">
              {{ $t('properties.wizard.features.virtualTour') }}
              <span class="text-sm font-normal text-gray-500 ml-2">{{ $t('common.optional') }}</span>
            </label>
            <input
              id="virtual-tour"
              v-model="virtualTourUrl"
              type="url"
              class="input"
              :placeholder="$t('properties.wizard.features.virtualTourPlaceholder')"
            />
            <p class="mt-1 text-xs text-gray-500">
              {{ $t('properties.wizard.features.virtualTourHelp') }}
            </p>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  PhotoIcon,
  StarIcon,
  TrashIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'
import type { CreatePropertyRequest } from '@/types/property'

interface Props {
  modelValue: Partial<CreatePropertyRequest>
  errors?: Record<string, string>
}

interface Emits {
  (e: 'update:modelValue', value: Partial<CreatePropertyRequest>): void
  (e: 'valid', payload: { stepId: string; isValid: boolean; errors?: Record<string, string> }): void
}

interface ImagePreview {
  file: File
  url: string
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

const { t } = useI18n()

// Local form data
const localData = ref<Partial<CreatePropertyRequest>>({
  ...props.modelValue,  // Preserve all previous data (including ownerId)
  characteristics: props.modelValue.characteristics || {
    hasParking: false,
    hasGarden: false,
    hasBalcony: false,
    hasPool: false,
    hasElevator: false,
    hasAirConditioning: false,
    hasHeating: false,
    hasFireplace: false,
    hasBasement: false,
    hasAttic: false,
    furnished: false
  },
  images: props.modelValue.images || []
})

const fileInput = ref<HTMLInputElement | null>(null)
const isDragging = ref(false)
const previewImages = ref<ImagePreview[]>([])
const virtualTourUrl = ref('')

// Feature definitions
const interiorFeatures = [
  { key: 'furnished', label: 'properties.features.interior.furnished' },
  { key: 'hasAirConditioning', label: 'properties.features.interior.airConditioning' },
  { key: 'hasHeating', label: 'properties.features.interior.heating' },
  { key: 'hasFireplace', label: 'properties.features.interior.fireplace' },
  { key: 'hasBalcony', label: 'properties.features.interior.balcony' },
  { key: 'hasBasement', label: 'properties.features.interior.basement' },
  { key: 'hasAttic', label: 'properties.features.interior.attic' }
]

const exteriorFeatures = [
  { key: 'hasParking', label: 'properties.features.exterior.parking' },
  { key: 'hasGarden', label: 'properties.features.exterior.garden' },
  { key: 'hasPool', label: 'properties.features.exterior.pool' },
  { key: 'hasGym', label: 'properties.features.exterior.gym' },
  { key: 'hasPlayground', label: 'properties.features.exterior.playground' }
]

const accessibilityFeatures = [
  { key: 'hasElevator', label: 'properties.features.accessibility.elevator' },
  { key: 'hasDisabilityAccess', label: 'properties.features.accessibility.disabilityAccess' },
  { key: 'hasSecurity', label: 'properties.features.accessibility.security' },
  { key: 'hasIntercom', label: 'properties.features.accessibility.intercom' },
  { key: 'hasSolarPanels', label: 'properties.features.accessibility.solarPanels' },
  { key: 'hasPetFriendly', label: 'properties.features.accessibility.petFriendly' }
]

// Computed
const selectedFeaturesCount = computed(() => {
  if (!localData.value.characteristics) return 0
  return Object.values(localData.value.characteristics).filter(v => v === true).length
})

// Methods
function handleFileSelect(event: Event) {
  const target = event.target as HTMLInputElement
  if (target.files) {
    addFiles(Array.from(target.files))
  }
}

function handleDrop(event: DragEvent) {
  isDragging.value = false
  if (event.dataTransfer?.files) {
    addFiles(Array.from(event.dataTransfer.files))
  }
}

function addFiles(files: File[]) {
  // Validate files
  const validFiles = files.filter(file => {
    // Check file type
    if (!file.type.startsWith('image/')) {
      console.warn(`File ${file.name} is not an image`)
      return false
    }

    // Check file size (max 5MB)
    const maxSize = 5 * 1024 * 1024
    if (file.size > maxSize) {
      console.warn(`File ${file.name} exceeds maximum size of 5MB`)
      return false
    }

    return true
  })

  // Check total count (max 10 images)
  const totalCount = previewImages.value.length + validFiles.length
  if (totalCount > 10) {
    console.warn('Maximum 10 images allowed')
    validFiles.splice(10 - previewImages.value.length)
  }

  // Create previews
  validFiles.forEach(file => {
    const url = URL.createObjectURL(file)
    previewImages.value.push({ file, url })
  })

  validateForm()
}

function removeImage(index: number) {
  const preview = previewImages.value[index]
  URL.revokeObjectURL(preview.url)
  previewImages.value.splice(index, 1)
  validateForm()
}

function setPrimaryImage(index: number) {
  const image = previewImages.value.splice(index, 1)[0]
  previewImages.value.unshift(image)
}

function validateForm() {
  // This step is always valid - features and photos are optional
  const isValid = true

  emit('valid', {
    stepId: 'features',
    isValid,
    errors: {}
  })

  return isValid
}

// Watch for changes
watch([localData, previewImages, virtualTourUrl], () => {
  const mergedData = {
    ...props.modelValue,  // Preserve data from other steps
    ...localData.value,
    images: previewImages.value.map(p => p.file) as any,
    metadata: {
      ...props.modelValue.metadata,  // Preserve existing metadata
      ...localData.value.metadata,
      virtualTourUrl: virtualTourUrl.value
    }
  }

  emit('update:modelValue', mergedData)
  validateForm()
}, { deep: true })

// Initialize
onMounted(() => {
  validateForm()
})
</script>
