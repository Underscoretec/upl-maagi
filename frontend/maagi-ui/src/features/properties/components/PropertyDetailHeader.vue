<template>
  <div class="bg-white rounded-lg shadow p-6">
    <div class="flex flex-col lg:flex-row lg:items-start lg:justify-between gap-4">
      <!-- Left Side: Property Info -->
      <div class="flex-1">
        <!-- Title and Status -->
        <div class="flex items-start gap-3 mb-3">
          <h1 class="text-3xl font-bold text-gray-900">{{ property.title }}</h1>
          <PropertyStatusBadge v-if="showStatus" :status="effectiveStatus" />
        </div>

        <!-- Property Code -->
        <div class="mb-3">
          <PropertyCodeDisplay
            v-if="property.propertyCode"
            :code="property.propertyCode"
            size="sm"
            variant="filled"
            :show-copy="true"
          />
          <span v-else class="inline-flex items-center bg-gray-100 text-gray-500 px-3 py-1 rounded-md text-xs">
            {{ t('properties.noCode') }}
          </span>
        </div>

        <!-- Location -->
        <div class="flex items-center text-gray-600 mb-2">
          <MapPinIcon class="h-5 w-5 mr-2 flex-shrink-0" />
          <span>{{ formattedLocation }}</span>
        </div>

        <!-- Owner Information (right below location) -->
        <div v-if="ownerDisplayName" class="flex items-center text-sm mb-4">
          <UserCircleIcon class="h-5 w-5 text-gray-400 mr-2" />
          <span class="text-gray-600">{{ t('properties.detail.owner') }}:</span>
          <router-link
            v-if="property.ownerId"
            :to="{ name: 'owners-detail', params: { id: property.ownerId } }"
            class="ml-2 text-primary-600 hover:text-primary-700 font-medium"
          >
            {{ ownerDisplayName }}
          </router-link>
          <span v-else class="ml-2 text-gray-900 font-medium">
            {{ ownerDisplayName }}
          </span>
        </div>

        <!-- Price and Quick Stats -->
        <div class="flex flex-wrap items-center gap-6">
          <div>
            <div class="text-2xl font-bold text-gray-900">
              {{ formatPrice(property.price, property.currency) }}
            </div>
            <div class="text-sm text-gray-500">{{ t('properties.basic.rent') }}</div>
          </div>

          <div class="flex items-center gap-4 text-gray-700">
            <div class="flex items-center">
              <span class="font-semibold mr-1">{{ property.bedrooms }}</span>
              <span class="text-sm">{{ t('properties.basic.bedrooms') }}</span>
            </div>
            <span class="text-gray-300">•</span>
            <div class="flex items-center">
              <span class="font-semibold mr-1">{{ property.bathrooms }}</span>
              <span class="text-sm">{{ t('properties.basic.bathrooms') }}</span>
            </div>
            <span class="text-gray-300">•</span>
            <div class="flex items-center">
              <span class="font-semibold mr-1">{{ property.area }}</span>
              <span class="text-sm">m²</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Right Side: Action Buttons (hidden for external portals like owners/renters) -->
      <div v-if="!isExternalPortal" class="flex flex-col gap-2 lg:items-end">
        <div class="flex flex-wrap gap-2">
          <button
            @click="$emit('edit')"
            class="inline-flex items-center px-4 py-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 transition-colors"
          >
            <PencilIcon class="h-4 w-4 mr-2" />
            {{ t('common.edit') }}
          </button>

          <button
            @click="$emit('share')"
            class="inline-flex items-center px-4 py-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 transition-colors"
          >
            <ShareIcon class="h-4 w-4 mr-2" />
            {{ t('common.share') }}
          </button>

          <button
            @click="$emit('delete')"
            class="inline-flex items-center px-4 py-2 border border-red-300 rounded-md shadow-sm text-sm font-medium text-red-700 bg-white hover:bg-red-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 transition-colors"
          >
            <TrashIcon class="h-4 w-4 mr-2" />
            {{ t('common.delete') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  MapPinIcon,
  UserCircleIcon,
  PencilIcon,
  ShareIcon,
  TrashIcon
} from '@heroicons/vue/24/outline'
import PropertyStatusBadge from './PropertyStatusBadge.vue'
import PropertyCodeDisplay from '@/components/PropertyCodeDisplay.vue'
import type { Property, PropertyStatus } from '@/types/property'
import type { Engagement } from '@/types/engagement'
import { getDefaultCurrency } from '@/utils/currency'
import { useUserContext } from '@/composables/useUserContext'

interface Props {
  property: Property
  ownerName?: string
  engagements?: Engagement[]
  hasActiveLeases?: boolean
}

interface Emits {
  (e: 'edit'): void
  (e: 'delete'): void
  (e: 'share'): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()
const { t } = useI18n()
const { uiProfile } = useUserContext()

// Hide management actions for external portal users (owners, renters, vendors)
const isExternalPortal = computed(() => {
  const profile = uiProfile.value
  return profile === 'OWNER_PORTAL' || profile === 'RENTER_PORTAL' || profile === 'VENDOR_PORTAL'
})

const ownerDisplayName = computed(() => {
  return props.ownerName || props.property.ownerName || ''
})

const showStatus = computed(() => true)

const effectiveStatus = computed<PropertyStatus>(() => {
  const engagements = props.engagements || []
  if (engagements.length === 0) return props.property.status

  const hasRental = engagements.some(e => e.engagement_type === 'rental' && e.status === 'active')
  const hasTaxOnly = !hasRental && engagements.some(e => e.engagement_type === 'tax' && e.status === 'active')

  if (hasTaxOnly) {
    // Tax-only management — show dedicated "managed" status
    return 'managed'
  }

  if (hasRental) {
    // Has rental engagement — check if there are actual active leases
    if (props.hasActiveLeases) {
      return props.property.status
    }
    // Rental engagement but no active leases — property is available
    return 'available'
  }

  return props.property.status
})

const formattedLocation = computed(() => {
  const parts: string[] = []
  if (props.property.address) parts.push(props.property.address)
  if (props.property.neighborhood) parts.push(props.property.neighborhood)
  if (props.property.district) parts.push(props.property.district)
  if (props.property.city) parts.push(props.property.city)
  if (props.property.region) parts.push(props.property.region)
  return parts.join(', ') || t('properties.noLocation')
})

function formatPrice(price: number, currency: string): string {
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: currency || getDefaultCurrency(),
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(price)
}
</script>
