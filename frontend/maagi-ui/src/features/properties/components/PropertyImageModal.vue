<template>
  <Teleport to="body">
    <div class="fixed inset-0 z-50 overflow-y-auto">
      <!-- Backdrop -->
      <div 
        class="fixed inset-0 bg-black bg-opacity-90 transition-opacity"
        @click="$emit('close')"
      ></div>

      <!-- Modal Container -->
      <div class="relative min-h-screen flex items-center justify-center p-4">
        <!-- Close Button -->
        <button
          @click="$emit('close')"
          class="absolute top-4 right-4 z-10 p-2 rounded-full bg-black bg-opacity-50 text-white hover:bg-opacity-75 transition-all duration-200"
        >
          <XMarkIcon class="h-6 w-6" />
        </button>

        <!-- Image Counter -->
        <div class="absolute top-4 left-4 z-10 bg-black bg-opacity-75 text-white px-4 py-2 rounded-full text-sm font-medium">
          {{ currentIndex + 1 }} {{ t('common.of') }} {{ images.length }}
        </div>

        <!-- Navigation Buttons -->
        <button
          v-if="images.length > 1"
          @click="$emit('previous')"
          :disabled="currentIndex === 0"
          class="absolute left-4 top-1/2 transform -translate-y-1/2 z-10 p-3 rounded-full bg-black bg-opacity-50 text-white hover:bg-opacity-75 transition-all duration-200 disabled:opacity-50 disabled:cursor-not-allowed"
        >
          <ChevronLeftIcon class="h-8 w-8" />
        </button>

        <button
          v-if="images.length > 1"
          @click="$emit('next')"
          :disabled="currentIndex === images.length - 1"
          class="absolute right-4 top-1/2 transform -translate-y-1/2 z-10 p-3 rounded-full bg-black bg-opacity-50 text-white hover:bg-opacity-75 transition-all duration-200 disabled:opacity-50 disabled:cursor-not-allowed"
        >
          <ChevronRightIcon class="h-8 w-8" />
        </button>

        <!-- Main Image -->
        <div class="relative max-w-7xl max-h-full flex items-center justify-center">
          <img
            v-if="currentImage"
            :src="buildAuthenticatedFileUrl(currentImage.url)"
            :alt="currentImage.alt || `Image ${currentIndex + 1}`"
            class="max-w-full max-h-[90vh] object-contain rounded-lg shadow-2xl"
            @click.stop
          />
          
          <!-- Loading State -->
          <div v-else class="flex items-center justify-center w-96 h-96">
            <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-white"></div>
          </div>
        </div>

        <!-- Image Info -->
        <div v-if="currentImage" class="absolute bottom-4 left-4 right-4 z-10">
          <div class="bg-black bg-opacity-75 text-white p-4 rounded-lg max-w-md mx-auto">
            <h3 v-if="currentImage.title" class="text-lg font-semibold mb-2">
              {{ currentImage.title }}
            </h3>
            <p v-if="currentImage.description" class="text-sm text-gray-300 mb-3">
              {{ currentImage.description }}
            </p>
            <div class="flex items-center justify-between text-xs text-gray-400">
              <span v-if="currentImage.size">
                {{ formatFileSize(currentImage.size) }}
              </span>
              <span v-if="currentImage.uploadedAt">
                {{ formatDate(currentImage.uploadedAt) }}
              </span>
            </div>
          </div>
        </div>

        <!-- Thumbnail Strip -->
        <div v-if="images.length > 1" class="absolute bottom-4 left-1/2 transform -translate-x-1/2 z-10">
          <div class="flex space-x-2 bg-black bg-opacity-75 p-2 rounded-lg max-w-md overflow-x-auto">
            <button
              v-for="(image, index) in images"
              :key="image.id"
              @click="setCurrentImage(index)"
              :class="[
                'flex-shrink-0 w-16 h-16 rounded-md overflow-hidden border-2 transition-all duration-200',
                index === currentIndex 
                  ? 'border-white ring-2 ring-primary-500' 
                  : 'border-transparent hover:border-gray-300'
              ]"
            >
              <img
                :src="buildAuthenticatedFileUrl(image.thumbnailUrl || image.url)"
                :alt="`Thumbnail ${index + 1}`"
                class="w-full h-full object-cover"
              />
            </button>
          </div>
        </div>

        <!-- Actions -->
        <div class="absolute top-4 right-16 z-10 flex space-x-2">
          <!-- Download Button -->
          <button
            v-if="currentImage"
            @click="downloadImage"
            class="p-2 rounded-full bg-black bg-opacity-50 text-white hover:bg-opacity-75 transition-all duration-200"
            :title="t('common.download')"
          >
            <ArrowDownTrayIcon class="h-6 w-6" />
          </button>

          <!-- Share Button -->
          <button
            v-if="currentImage"
            @click="shareImage"
            class="p-2 rounded-full bg-black bg-opacity-50 text-white hover:bg-opacity-75 transition-all duration-200"
            :title="t('common.share')"
          >
            <ShareIcon class="h-6 w-6" />
          </button>

          <!-- Fullscreen Button -->
          <button
            @click="toggleFullscreen"
            class="p-2 rounded-full bg-black bg-opacity-50 text-white hover:bg-opacity-75 transition-all duration-200"
            :title="isFullscreen ? t('common.exitFullscreen') : t('common.fullscreen')"
          >
            <ArrowsPointingOutIcon v-if="!isFullscreen" class="h-6 w-6" />
            <ArrowsPointingInIcon v-else class="h-6 w-6" />
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatTimestamp } from '@/utils/date'
import {
  XMarkIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ArrowDownTrayIcon,
  ShareIcon,
  ArrowsPointingOutIcon,
  ArrowsPointingInIcon
} from '@heroicons/vue/24/outline'
import type { PropertyImage } from '@/types/property'
import { buildAuthenticatedFileUrl } from '@/utils/fileUrl'

interface Props {
  images: PropertyImage[]
  currentIndex: number
}

interface Emits {
  (e: 'close'): void
  (e: 'next'): void
  (e: 'previous'): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()
const { t } = useI18n()

// Component state
const isFullscreen = ref(false)

// Computed
const currentImage = computed(() => {
  return props.images[props.currentIndex]
})

// Methods
function setCurrentImage(index: number) {
  if (index < props.currentIndex) {
    for (let i = props.currentIndex; i > index; i--) {
      emit('previous')
    }
  } else if (index > props.currentIndex) {
    for (let i = props.currentIndex; i < index; i++) {
      emit('next')
    }
  }
}

function downloadImage() {
  if (currentImage.value) {
    const link = document.createElement('a')
    link.href = buildAuthenticatedFileUrl(currentImage.value.url)
    link.download = currentImage.value.title || `image-${props.currentIndex + 1}`
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
  }
}

function shareImage() {
  if (currentImage.value && navigator.share) {
    navigator.share({
      title: currentImage.value.title || 'Property Image',
      url: currentImage.value.url
    }).catch(console.error)
  } else if (currentImage.value) {
    // Fallback: copy URL to clipboard
    navigator.clipboard.writeText(currentImage.value.url).then(() => {
      console.log('Image URL copied to clipboard')
    }).catch(console.error)
  }
}

function toggleFullscreen() {
  if (!document.fullscreenElement) {
    document.documentElement.requestFullscreen().then(() => {
      isFullscreen.value = true
    }).catch(console.error)
  } else {
    document.exitFullscreen().then(() => {
      isFullscreen.value = false
    }).catch(console.error)
  }
}

function handleKeyPress(event: KeyboardEvent) {
  switch (event.key) {
    case 'Escape':
      if (document.fullscreenElement) {
        toggleFullscreen()
      } else {
        emit('close')
      }
      break
    case 'ArrowLeft':
      if (props.currentIndex > 0) {
        emit('previous')
      }
      break
    case 'ArrowRight':
      if (props.currentIndex < props.images.length - 1) {
        emit('next')
      }
      break
    case ' ':
      event.preventDefault()
      if (props.currentIndex < props.images.length - 1) {
        emit('next')
      }
      break
  }
}

function formatFileSize(bytes: number): string {
  const sizes = ['Bytes', 'KB', 'MB', 'GB']
  if (bytes === 0) return '0 Bytes'
  const i = Math.floor(Math.log(bytes) / Math.log(1024))
  return Math.round(bytes / Math.pow(1024, i) * 100) / 100 + ' ' + sizes[i]
}

function formatDate(date: string): string {
  return formatTimestamp(date, { format: { year: 'numeric', month: 'short', day: 'numeric' } })
}

// Event listeners
onMounted(() => {
  document.addEventListener('keydown', handleKeyPress)
  document.body.style.overflow = 'hidden'
  
  // Listen for fullscreen changes
  document.addEventListener('fullscreenchange', () => {
    isFullscreen.value = !!document.fullscreenElement
  })
})

onUnmounted(() => {
  document.removeEventListener('keydown', handleKeyPress)
  document.body.style.overflow = 'auto'
})
</script>

<style scoped>
/* Custom scrollbar for thumbnail strip */
.overflow-x-auto::-webkit-scrollbar {
  height: 4px;
}

.overflow-x-auto::-webkit-scrollbar-track {
  background: rgba(255, 255, 255, 0.1);
  border-radius: 2px;
}

.overflow-x-auto::-webkit-scrollbar-thumb {
  background: rgba(255, 255, 255, 0.3);
  border-radius: 2px;
}

.overflow-x-auto::-webkit-scrollbar-thumb:hover {
  background: rgba(255, 255, 255, 0.5);
}
</style>