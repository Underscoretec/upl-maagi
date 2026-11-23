<template>
  <div class="relative">
    <!-- No Images State -->
    <div v-if="!images || images.length === 0" class="h-96 bg-gray-200 rounded-lg flex items-center justify-center">
      <div class="text-center">
        <PhotoIcon class="mx-auto h-16 w-16 text-gray-400 mb-4" />
        <p class="text-gray-500 text-lg">{{ t('property.noImages') }}</p>
      </div>
    </div>

    <!-- Single Image -->
    <div v-else-if="images.length === 1" class="relative h-96">
      <img
        :src="buildAuthenticatedFileUrl(images[0].url)"
        :alt="title"
        class="w-full h-full object-cover rounded-lg cursor-pointer"
        @click="$emit('image-click', 0)"
      />
      <div class="absolute inset-0 bg-black bg-opacity-0 hover:bg-opacity-10 transition-all duration-200 rounded-lg"></div>
    </div>

    <!-- Multiple Images Grid -->
    <div v-else class="grid grid-cols-4 gap-2 h-96">
      <!-- Main Image -->
      <div class="col-span-2 row-span-2 relative group">
        <img
          :src="buildAuthenticatedFileUrl(primaryImage.url)"
          :alt="title"
          class="w-full h-full object-cover rounded-lg cursor-pointer"
          @click="$emit('image-click', primaryImageIndex)"
        />
        <div class="absolute inset-0 bg-black bg-opacity-0 group-hover:bg-opacity-10 transition-all duration-200 rounded-lg"></div>
        
        <!-- Primary Badge -->
        <div class="absolute top-2 left-2 bg-white bg-opacity-90 px-2 py-1 rounded text-xs font-medium text-gray-700">
          {{ t('property.primaryImage') }}
        </div>
      </div>

      <!-- Secondary Images -->
      <div v-for="(image, index) in secondaryImages.slice(0, 3)" :key="image.id" class="relative group">
        <img
          :src="buildAuthenticatedFileUrl(image.url)"
          :alt="`${title} - Image ${index + 2}`"
          class="w-full h-full object-cover rounded-lg cursor-pointer"
          @click="$emit('image-click', getImageIndex(image))"
        />
        <div class="absolute inset-0 bg-black bg-opacity-0 group-hover:bg-opacity-10 transition-all duration-200 rounded-lg"></div>
      </div>

      <!-- More Images Overlay -->
      <div 
        v-if="images.length > 4"
        class="relative group cursor-pointer"
        @click="$emit('image-click', 4)"
      >
        <img
          :src="buildAuthenticatedFileUrl(images[4].url)"
          :alt="`${title} - More images`"
          class="w-full h-full object-cover rounded-lg"
        />
        <div class="absolute inset-0 bg-black bg-opacity-60 flex items-center justify-center rounded-lg group-hover:bg-opacity-70 transition-all duration-200">
          <div class="text-center text-white">
            <PlusIcon class="h-8 w-8 mx-auto mb-1" />
            <span class="text-sm font-medium">+{{ images.length - 4 }}</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Image Navigation (for single/main image) -->
    <div v-if="images.length > 1" class="absolute inset-y-0 left-0 flex items-center">
      <button
        @click.stop="previousImage"
        class="ml-2 p-2 rounded-full bg-white bg-opacity-75 hover:bg-opacity-100 text-gray-800 transition-all duration-200"
        :disabled="currentIndex === 0"
      >
        <ChevronLeftIcon class="h-5 w-5" />
      </button>
    </div>

    <div v-if="images.length > 1" class="absolute inset-y-0 right-0 flex items-center">
      <button
        @click.stop="nextImage"
        class="mr-2 p-2 rounded-full bg-white bg-opacity-75 hover:bg-opacity-100 text-gray-800 transition-all duration-200"
        :disabled="currentIndex === images.length - 1"
      >
        <ChevronRightIcon class="h-5 w-5" />
      </button>
    </div>

    <!-- Image Counter -->
    <div v-if="images.length > 1" class="absolute bottom-4 right-4 bg-black bg-opacity-75 text-white px-3 py-1 rounded-full text-sm">
      {{ currentIndex + 1 }} / {{ images.length }}
    </div>

    <!-- View All Button -->
    <div v-if="images.length > 1" class="absolute bottom-4 left-4">
      <button
        @click="$emit('image-click', 0)"
        class="bg-white hover:bg-gray-50 text-gray-900 px-4 py-2 rounded-md text-sm font-medium border border-gray-200 transition-colors duration-200"
      >
        <PhotoIcon class="h-4 w-4 inline mr-2" />
        {{ t('property.viewAllImages') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  PhotoIcon,
  PlusIcon,
  ChevronLeftIcon,
  ChevronRightIcon
} from '@heroicons/vue/24/outline'
import type { PropertyImage } from '@/types/property'
import { buildAuthenticatedFileUrl } from '@/utils/fileUrl'

interface Props {
  images: PropertyImage[]
  title: string
}

interface Emits {
  (e: 'image-click', index: number): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()
const { t } = useI18n()

// Component state
const currentIndex = ref(0)

// Computed
const primaryImage = computed(() => {
  return props.images.find(img => img.isPrimary) || props.images[0]
})

const primaryImageIndex = computed(() => {
  return props.images.findIndex(img => img.isPrimary) || 0
})

const secondaryImages = computed(() => {
  return props.images.filter(img => img !== primaryImage.value)
})

// Methods
function getImageIndex(image: PropertyImage): number {
  return props.images.findIndex(img => img.id === image.id)
}

function nextImage() {
  if (currentIndex.value < props.images.length - 1) {
    currentIndex.value++
  }
}

function previousImage() {
  if (currentIndex.value > 0) {
    currentIndex.value--
  }
}

// Reset current index when images change
watch(() => props.images, () => {
  currentIndex.value = 0
})
</script>