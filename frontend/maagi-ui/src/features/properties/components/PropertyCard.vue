<template>
  <div class="card overflow-hidden hover:shadow-lg transition-shadow duration-200">
    <!-- Image -->
    <div class="relative h-48 bg-gray-200">
      <img
        v-if="primaryImage"
        :src="buildAuthenticatedFileUrl(primaryImage.url)"
        :alt="property.title"
        class="w-full h-full object-cover"
      />
      <div
        v-else
        class="w-full h-full flex items-center justify-center bg-gray-200"
      >
        <BuildingOfficeIcon class="h-12 w-12 text-gray-400" />
      </div>
      
      <!-- Status Badge -->
      <div class="absolute top-3 left-3">
        <PropertyStatusBadge :status="property.status" />
      </div>
      
      <!-- Price and Property Code -->
      <div class="absolute top-3 right-3 flex flex-col items-end gap-2">
        <!-- Property Code Badge -->
        <div v-if="property.propertyCode" class="bg-white bg-opacity-95 backdrop-blur-sm rounded-lg px-3 py-1.5 shadow-sm">
          <PropertyCodeDisplay
            :code="property.propertyCode"
            size="xs"
            :show-copy="false"
            :show-q-r="false"
            variant="plain"
          />
        </div>
        
        <!-- No Code Indicator (optional - can be removed if too cluttered) -->
        <div v-else class="bg-gray-100 bg-opacity-90 rounded-lg px-2 py-1 text-xs text-gray-500">
          {{ $t('property.noCode') }}
        </div>
        
        <!-- Price -->
        <div class="bg-white bg-opacity-90 rounded-md px-2 py-1">
          <span class="text-sm font-semibold text-gray-900">
            {{ formatPrice(property.price, property.currency) }}
          </span>
        </div>
      </div>
      
      <!-- Image Count -->
      <div v-if="property.images.length > 1" class="absolute bottom-3 right-3 bg-black bg-opacity-50 text-white text-xs px-2 py-1 rounded">
        <CameraIcon class="h-3 w-3 inline mr-1" />
        {{ property.images.length }}
      </div>
    </div>

    <!-- Content -->
    <div class="p-4">
      <!-- Title and Type -->
      <div class="flex items-start justify-between mb-2">
        <h3 class="text-lg font-semibold text-gray-900 line-clamp-1">
          <router-link
            :to="{ name: 'properties-detail', params: { id: property.id } }"
            class="hover:text-primary-600"
          >
            {{ property.title }}
          </router-link>
        </h3>
        <span class="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-blue-100 text-blue-800 ml-2 flex-shrink-0">
          {{ t(`property.type.${property.type}`) }}
        </span>
      </div>

      <!-- Description -->
      <p class="text-sm text-gray-600 mb-3 line-clamp-2">
        {{ property.description }}
      </p>

      <!-- Property Details -->
      <div class="flex items-center text-sm text-gray-500 mb-3 space-x-4">
        <div class="flex items-center">
          <span class="font-medium">{{ property.bedrooms }}</span>
          <span class="ml-1">{{ t('property.bedroomsShort') }}</span>
        </div>
        <div class="flex items-center">
          <span class="font-medium">{{ property.bathrooms }}</span>
          <span class="ml-1">{{ t('property.bathroomsShort') }}</span>
        </div>
        <div class="flex items-center">
          <span class="font-medium">{{ property.area }}</span>
          <span class="ml-1">m²</span>
        </div>
      </div>

      <!-- Location -->
      <div class="flex items-center text-sm text-gray-500 mb-4">
        <MapPinIcon class="h-4 w-4 mr-1 flex-shrink-0" />
        <span class="truncate">{{ property.city }}, {{ property.region }}</span>
      </div>

      <!-- Features -->
      <div v-if="featuredCharacteristics.length > 0" class="flex flex-wrap gap-2 mb-4">
        <span
          v-for="feature in featuredCharacteristics"
          :key="feature"
          class="inline-flex items-center px-2 py-1 rounded-full text-xs bg-gray-100 text-gray-700"
        >
          {{ t(`property.${feature}`) }}
        </span>
      </div>

      <!-- Actions -->
      <div class="flex items-center justify-between pt-3 border-t border-gray-200">
        <div class="flex items-center space-x-3">
          <button
            @click="$emit('view', property)"
            class="text-primary-600 hover:text-primary-700 text-sm font-medium"
          >
            {{ t('common.view') }}
          </button>
          <button
            @click="$emit('edit', property)"
            class="text-gray-600 hover:text-gray-700 text-sm font-medium"
          >
            {{ t('common.edit') }}
          </button>
        </div>
        
        <div class="flex items-center space-x-2">
          <!-- Favorite Button -->
          <button
            class="text-gray-400 hover:text-red-500"
            :title="t('common.favorite')"
          >
            <HeartIcon class="h-5 w-5" />
          </button>
          
          <!-- More Actions -->
          <div class="relative">
            <button
              @click="toggleActionsMenu"
              class="text-gray-400 hover:text-gray-600"
              :title="t('common.moreActions')"
            >
              <EllipsisVerticalIcon class="h-5 w-5" />
            </button>
            
            <!-- Dropdown Menu -->
            <div
              v-show="showActionsMenu"
              class="absolute right-0 mt-2 w-48 bg-white rounded-md shadow-lg ring-1 ring-black ring-opacity-5 z-10"
            >
              <div class="py-1">
                <button
                  @click="duplicateProperty"
                  class="block w-full text-left px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
                >
                  {{ t('property.duplicate') }}
                </button>
                <button
                  @click="shareProperty"
                  class="block w-full text-left px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
                >
                  {{ t('common.share') }}
                </button>
                <button
                  @click="$emit('delete', property)"
                  class="block w-full text-left px-4 py-2 text-sm text-red-600 hover:bg-gray-100"
                >
                  {{ t('common.delete') }}
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  BuildingOfficeIcon,
  CameraIcon,
  MapPinIcon,
  HeartIcon,
  EllipsisVerticalIcon
} from '@heroicons/vue/24/outline'
import PropertyStatusBadge from './PropertyStatusBadge.vue'
import PropertyCodeDisplay from '@/components/PropertyCodeDisplay.vue'
import type { Property } from '@/types/property'
import { buildAuthenticatedFileUrl } from '@/utils/fileUrl'
import { getDefaultCurrency } from '@/utils/currency'

interface Props {
  property: Property
}

interface Emits {
  (e: 'view', property: Property): void
  (e: 'edit', property: Property): void
  (e: 'delete', property: Property): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()
const { t } = useI18n()

const showActionsMenu = ref(false)

// Computed
const primaryImage = computed(() => {
  return props.property.images.find(img => img.isPrimary) || props.property.images[0]
})

const featuredCharacteristics = computed(() => {
  const features: string[] = []
  const chars = props.property.characteristics
  
  if (chars.hasParking) features.push('hasParking')
  if (chars.hasGarden) features.push('hasGarden')
  if (chars.hasPool) features.push('hasPool')
  if (chars.furnished) features.push('furnished')
  
  return features.slice(0, 3) // Show max 3 features
})

// Methods
function formatPrice(price: number, currency: string): string {
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: currency || getDefaultCurrency(),
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(price)
}

function toggleActionsMenu() {
  showActionsMenu.value = !showActionsMenu.value
}

function duplicateProperty() {
  showActionsMenu.value = false
  // TODO: Implement duplicate functionality
  console.log('Duplicate property:', props.property.id)
}

function shareProperty() {
  showActionsMenu.value = false
  // TODO: Implement share functionality
  console.log('Share property:', props.property.id)
}

// Click outside to close menu
function handleClickOutside(event: Event) {
  const target = event.target as HTMLElement
  if (!target.closest('.relative')) {
    showActionsMenu.value = false
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>

<style scoped>
.line-clamp-1 {
  display: -webkit-box;
  -webkit-line-clamp: 1;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.line-clamp-2 {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
</style>