<template>
  <router-link
    :to="{ name: 'properties-detail', params: { id: property.id } }"
    class="block card overflow-hidden hover:shadow-lg transition-shadow duration-300 cursor-pointer group"
    data-testid="owner-property-card"
  >
    <!-- Property Image -->
    <div class="relative h-48 bg-gray-200 overflow-hidden">
      <img
        v-if="primaryImage"
        :src="primaryImage.url"
        :alt="property.title"
        class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300"
      />
      <div
        v-else
        class="w-full h-full flex items-center justify-center bg-gray-100"
      >
        <BuildingOffice2Icon class="h-16 w-16 text-gray-400" />
      </div>

      <!-- Status Badge -->
      <div class="absolute top-3 left-3">
        <PropertyStatusBadge :status="property.status" />
      </div>

      <!-- Property Code Badge -->
      <div v-if="property.propertyCode" class="absolute top-3 right-3">
        <span class="inline-flex items-center px-2.5 py-1 rounded-md text-xs font-medium bg-white bg-opacity-90 text-gray-700">
          {{ property.propertyCode }}
        </span>
      </div>
    </div>

    <!-- Property Details -->
    <div class="p-4">
      <!-- Title -->
      <h3 class="text-lg font-semibold text-gray-900 mb-2 line-clamp-1 group-hover:text-primary-600 transition-colors">
        {{ property.title }}
      </h3>

      <!-- Type Badge -->
      <div class="mb-3">
        <span :class="typeClass">
          {{ $t(`property.type.${property.type}`) }}
        </span>
      </div>

      <!-- Price -->
      <div class="mb-3">
        <span class="text-2xl font-bold text-gray-900">
          {{ formatCurrency(property.price) }}
        </span>
        <span class="text-sm text-gray-500 ml-1">
          {{ property.status === 'rented' ? $t('owner.propertyCard.perMonth') : '' }}
        </span>
      </div>

      <!-- Specs -->
      <div class="flex items-center space-x-4 text-sm text-gray-600 mb-3">
        <div v-if="property.bedrooms > 0" class="flex items-center" :title="$t('property.bedrooms')">
          <span class="font-medium">{{ property.bedrooms }}</span>
          <span class="ml-1">{{ $t('property.br') }}</span>
        </div>
        <div v-if="property.bathrooms > 0" class="flex items-center" :title="$t('property.bathrooms')">
          <span class="font-medium">{{ property.bathrooms }}</span>
          <span class="ml-1">{{ $t('property.ba') }}</span>
        </div>
        <div class="flex items-center" :title="$t('property.area')">
          <span class="font-medium">{{ property.area }}</span>
          <span class="ml-1">m²</span>
        </div>
      </div>

      <!-- Location -->
      <div class="flex items-start text-sm text-gray-500">
        <MapPinIcon class="h-4 w-4 mr-1 flex-shrink-0 mt-0.5" />
        <div class="min-w-0">
          <div class="truncate">{{ locationDetail }}</div>
          <div v-if="property.region" class="truncate text-gray-400">{{ property.region }}</div>
        </div>
      </div>

      <!-- Quick Actions Bar -->
      <div class="mt-4 pt-4 border-t border-gray-100 flex items-center justify-between">
        <div class="flex items-center space-x-2">
          <button
            @click.prevent="handleViewDetails"
            class="text-primary-600 hover:text-primary-900 text-sm font-medium"
            :aria-label="$t('owner.propertyCard.viewDetails')"
          >
            {{ $t('owner.propertyCard.viewDetails') }}
          </button>
        </div>
        <div class="flex items-center text-gray-400">
          <ChevronRightIcon class="h-5 w-5" />
        </div>
      </div>
    </div>
  </router-link>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  BuildingOffice2Icon,
  MapPinIcon,
  ChevronRightIcon
} from '@heroicons/vue/24/outline'
import PropertyStatusBadge from '@/features/properties/components/PropertyStatusBadge.vue'
import type { Property } from '@/types/property'
import { getDefaultCurrency } from '@/utils/currency'

interface Props {
  property: Property
}

const props = defineProps<Props>()

const router = useRouter()
const { t } = useI18n()

// Computed properties
const primaryImage = computed(() => {
  if (!props.property.images || props.property.images.length === 0) return null
  return props.property.images.find(img => img.isPrimary) || props.property.images[0]
})

const locationDetail = computed(() => {
  const parts = [props.property.neighborhood, props.property.district, props.property.city].filter(Boolean)
  return parts.length > 0 ? parts.join(', ') : props.property.city || '-'
})

const typeClass = computed(() => {
  const baseClass = 'inline-flex items-center px-2.5 py-1 rounded-full text-xs font-medium'

  switch (props.property.type) {
    case 'apartment':
      return `${baseClass} bg-blue-100 text-blue-800`
    case 'house':
      return `${baseClass} bg-green-100 text-green-800`
    case 'commercial':
      return `${baseClass} bg-purple-100 text-purple-800`
    case 'land':
      return `${baseClass} bg-amber-100 text-amber-800`
    case 'office':
      return `${baseClass} bg-indigo-100 text-indigo-800`
    case 'warehouse':
      return `${baseClass} bg-gray-100 text-gray-800`
    default:
      return `${baseClass} bg-gray-100 text-gray-800`
  }
})

// Methods
function formatCurrency(amount: number): string {
  return new Intl.NumberFormat('fr-FR', {
    style: 'currency',
    currency: getDefaultCurrency(),
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(amount)
}

function handleViewDetails(event: Event) {
  event.stopPropagation()
  router.push({ name: 'properties-detail', params: { id: props.property.id } })
}
</script>

<style scoped>
.line-clamp-1 {
  display: -webkit-box;
  -webkit-line-clamp: 1;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
</style>
