<template>
  <div class="space-y-6">
    <!-- Engagement CTA (shows available engagement types not yet created) -->
    <EngagementCTA
      :property="property"
      :engagements="engagements"
    />

    <!-- Property Details Section -->
    <div>
      <h3 class="text-lg font-semibold text-gray-900 mb-4">{{ t('properties.detail.sections.details') }}</h3>
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        <div>
          <dt class="text-sm font-medium text-gray-500 mb-1">{{ t('properties.basic.type') }}</dt>
          <dd class="text-base text-gray-900">
            <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-blue-100 text-blue-800">
              {{ t(`properties.types.${property.type}`) }}
            </span>
          </dd>
        </div>

        <div>
          <dt class="text-sm font-medium text-gray-500 mb-1">{{ t('properties.basic.area') }}</dt>
          <dd class="text-base text-gray-900">{{ property.area }} m²</dd>
        </div>

        <div>
          <dt class="text-sm font-medium text-gray-500 mb-1">{{ t('properties.basic.bedrooms') }}</dt>
          <dd class="text-base text-gray-900">{{ property.bedrooms }}</dd>
        </div>

        <div>
          <dt class="text-sm font-medium text-gray-500 mb-1">{{ t('properties.basic.bathrooms') }}</dt>
          <dd class="text-base text-gray-900">{{ property.bathrooms }}</dd>
        </div>

        <div v-if="property.yearBuilt">
          <dt class="text-sm font-medium text-gray-500 mb-1">{{ t('properties.detail.yearBuilt') }}</dt>
          <dd class="text-base text-gray-900">{{ property.yearBuilt }}</dd>
        </div>

        <div v-if="property.characteristics.floor !== null && property.characteristics.floor !== undefined">
          <dt class="text-sm font-medium text-gray-500 mb-1">{{ t('properties.detail.floor') }}</dt>
          <dd class="text-base text-gray-900">{{ property.characteristics.floor }}</dd>
        </div>

        <div v-if="property.characteristics.totalFloors">
          <dt class="text-sm font-medium text-gray-500 mb-1">{{ t('properties.detail.totalFloors') }}</dt>
          <dd class="text-base text-gray-900">{{ property.characteristics.totalFloors }}</dd>
        </div>

        <div>
          <dt class="text-sm font-medium text-gray-500 mb-1">{{ t('properties.detail.condition') }}</dt>
          <dd class="text-base text-gray-900">{{ t('properties.detail.goodCondition') }}</dd>
        </div>
      </div>
    </div>

    <!-- Address Section -->
    <div>
      <h3 class="text-lg font-semibold text-gray-900 mb-4">{{ t('properties.basic.address') }}</h3>
      <div class="bg-gray-50 rounded-lg p-4">
        <div class="flex items-start">
          <MapPinIcon class="h-5 w-5 text-gray-400 mt-0.5 mr-3" />
          <div>
            <p class="text-gray-900">{{ property.address }}</p>
            <p class="text-gray-600 text-sm mt-1">
              {{ property.city }}, {{ property.region }} {{ property.postalCode }}
            </p>
          </div>
        </div>
        <!-- Map Placeholder -->
        <div class="mt-4 h-48 bg-gray-200 rounded-lg flex items-center justify-center">
          <div class="text-center text-gray-500">
            <MapIcon class="h-12 w-12 mx-auto mb-2 text-gray-400" />
            <p class="text-sm">{{ t('properties.detail.mapPlaceholder') }}</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Features & Amenities Section -->
    <div>
      <h3 class="text-lg font-semibold text-gray-900 mb-4">{{ t('properties.features.title') }}</h3>
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
        <div v-if="property.characteristics.furnished">
          <div class="flex items-center">
            <CheckCircleIcon class="h-5 w-5 text-green-500 mr-2" />
            <span class="text-gray-700">{{ t('properties.detail.furnished') }}</span>
          </div>
        </div>

        <div v-if="property.characteristics.hasParking">
          <div class="flex items-center">
            <CheckCircleIcon class="h-5 w-5 text-green-500 mr-2" />
            <span class="text-gray-700">{{ t('properties.detail.parking') }}</span>
          </div>
        </div>

        <div v-if="property.characteristics.hasGarden">
          <div class="flex items-center">
            <CheckCircleIcon class="h-5 w-5 text-green-500 mr-2" />
            <span class="text-gray-700">{{ t('properties.detail.garden') }}</span>
          </div>
        </div>

        <div v-if="property.characteristics.hasPool">
          <div class="flex items-center">
            <CheckCircleIcon class="h-5 w-5 text-green-500 mr-2" />
            <span class="text-gray-700">{{ t('properties.detail.pool') }}</span>
          </div>
        </div>

        <div v-if="property.characteristics.hasBalcony">
          <div class="flex items-center">
            <CheckCircleIcon class="h-5 w-5 text-green-500 mr-2" />
            <span class="text-gray-700">{{ t('properties.detail.balcony') }}</span>
          </div>
        </div>

        <div v-if="property.characteristics.hasElevator">
          <div class="flex items-center">
            <CheckCircleIcon class="h-5 w-5 text-green-500 mr-2" />
            <span class="text-gray-700">{{ t('properties.detail.elevator') }}</span>
          </div>
        </div>

        <div v-if="property.characteristics.hasAirConditioning">
          <div class="flex items-center">
            <CheckCircleIcon class="h-5 w-5 text-green-500 mr-2" />
            <span class="text-gray-700">{{ t('properties.detail.airConditioning') }}</span>
          </div>
        </div>

        <div v-if="property.characteristics.hasHeating">
          <div class="flex items-center">
            <CheckCircleIcon class="h-5 w-5 text-green-500 mr-2" />
            <span class="text-gray-700">{{ t('properties.detail.heating') }}</span>
          </div>
        </div>

        <div v-if="property.characteristics.hasFireplace">
          <div class="flex items-center">
            <CheckCircleIcon class="h-5 w-5 text-green-500 mr-2" />
            <span class="text-gray-700">{{ t('properties.detail.fireplace') }}</span>
          </div>
        </div>

        <div v-if="property.characteristics.hasBasement">
          <div class="flex items-center">
            <CheckCircleIcon class="h-5 w-5 text-green-500 mr-2" />
            <span class="text-gray-700">{{ t('properties.detail.basement') }}</span>
          </div>
        </div>

        <div v-if="property.characteristics.hasAttic">
          <div class="flex items-center">
            <CheckCircleIcon class="h-5 w-5 text-green-500 mr-2" />
            <span class="text-gray-700">{{ t('properties.detail.attic') }}</span>
          </div>
        </div>
      </div>

      <div v-if="!hasAnyFeatures" class="text-gray-500 text-sm">
        {{ t('properties.detail.noFeatures') }}
      </div>
    </div>

    <!-- Quick Statistics Section -->
    <div>
      <h3 class="text-lg font-semibold text-gray-900 mb-4">{{ t('properties.detail.quickStats') }}</h3>
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        <div class="bg-blue-50 rounded-lg p-4">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-blue-600">{{ t('properties.detail.totalRentCollected') }}</p>
              <p class="text-2xl font-bold text-blue-900 mt-1">0 XOF</p>
            </div>
            <CurrencyDollarIcon class="h-8 w-8 text-blue-600" />
          </div>
        </div>

        <div class="bg-green-50 rounded-lg p-4">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-green-600">{{ t('properties.detail.occupancyRate') }}</p>
              <p class="text-2xl font-bold text-green-900 mt-1">0%</p>
            </div>
            <HomeIcon class="h-8 w-8 text-green-600" />
          </div>
        </div>

        <div class="bg-orange-50 rounded-lg p-4">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-orange-600">{{ t('properties.detail.maintenanceRequests') }}</p>
              <p class="text-2xl font-bold text-orange-900 mt-1">0</p>
            </div>
            <WrenchScrewdriverIcon class="h-8 w-8 text-orange-600" />
          </div>
        </div>

        <div class="bg-purple-50 rounded-lg p-4">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-purple-600">{{ t('properties.detail.lastInspection') }}</p>
              <p class="text-sm font-bold text-purple-900 mt-1">{{ t('common.notAvailable') }}</p>
            </div>
            <CalendarIcon class="h-8 w-8 text-purple-600" />
          </div>
        </div>
      </div>
    </div>

    <!-- Description Section -->
    <div>
      <h3 class="text-lg font-semibold text-gray-900 mb-4">{{ t('properties.basic.description') }}</h3>
      <div class="prose max-w-none text-gray-700 bg-gray-50 rounded-lg p-4">
        <p>{{ property.description }}</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  MapPinIcon,
  MapIcon,
  CheckCircleIcon,
  CurrencyDollarIcon,
  HomeIcon,
  WrenchScrewdriverIcon,
  CalendarIcon
} from '@heroicons/vue/24/outline'
import EngagementCTA from '../EngagementCTA.vue'
import type { Property } from '@/types/property'
import type { Engagement } from '@/types/engagement'

interface Props {
  property: Property
  engagements: Engagement[]
}

const props = defineProps<Props>()
const { t } = useI18n()

// Computed
const hasAnyFeatures = computed(() => {
  const chars = props.property.characteristics
  return chars.furnished || chars.hasParking || chars.hasGarden || chars.hasPool ||
    chars.hasBalcony || chars.hasElevator || chars.hasAirConditioning ||
    chars.hasHeating || chars.hasFireplace || chars.hasBasement || chars.hasAttic
})
</script>

<style scoped>
/* Add any custom styles here */
</style>
