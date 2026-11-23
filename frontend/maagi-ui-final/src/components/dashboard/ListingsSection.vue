<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useTranslation } from 'i18next-vue'
import { Bed, Bath } from 'lucide-vue-next'
import Icon from '@/components/ui/Icon.vue'
import type { Property } from '@/types/property'
import { propertyApi } from '@/services/propertyApi'
import ImagePlaceholder from '@/components/ui/ImagePlaceholder.vue'
import { buildAuthenticatedFileUrl } from '@/utils/fileUrl'

const { t } = useTranslation()

const listings = ref<Property[]>([])
const isLoading = ref(true)
const filter = ref(t('features.dashboard.recent'))

// Fetch recent properties
const fetchListings = async () => {
  isLoading.value = true
  try {
    const response = await propertyApi.getProperties({
      status: 'available',
      page_size: 4,
      })
    listings.value = response.data.properties || []
  } catch (error) {
    console.error(' Failed to fetch listings:', error)
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  fetchListings()
})

const formatPrice = (amount: number, currency: string) => {
  const f = String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return (currency === 'XOF' || currency === 'XAF') ? f + ' FCFA' : f + ' ' + currency
}

const formatAddress = (property: Property) => {
  return `${property.address.street}, ${property.address.city}`
}
</script>

<template>
  <div class="bg-white rounded-3xl border border-zinc-100 shadow-sm p-4 sm:p-6">
    <div class="flex items-center justify-between mb-4">
      <h2 class="text-lg font-semibold text-zinc-900">{{ t('features.dashboard.listings') }}</h2>
      <select
        v-model="filter"
        class="text-sm border border-zinc-300 rounded-md shadow-sm focus:border-indigo-500 focus:ring-indigo-500 px-3 py-1.5"
      >
        <option>{{ t('features.dashboard.recent') }}</option>
        <option>{{ t('features.dashboard.featured') }}</option>
        <option>{{ t('features.dashboard.available') }}</option>
        <option>{{ t('features.dashboard.rented') }}</option>
      </select>
    </div>

    <div v-if="isLoading" class="space-y-3">
      <div v-for="i in 4" :key="i" class="animate-pulse">
        <div class="flex gap-4">
          <div class="w-32 h-32 bg-zinc-100 rounded-lg"></div>
          <div class="flex-1 space-y-2">
            <div class="h-6 bg-zinc-100 rounded"></div>
            <div class="h-4 bg-zinc-100 rounded"></div>
            <div class="h-5 bg-zinc-100 rounded"></div>
          </div>
        </div>
      </div>
    </div>

    <div v-else-if="listings.length === 0" class="text-center py-12">
      <div class="w-16 h-16 bg-primary-100 rounded-full flex items-center justify-center mx-auto mb-4">
        <Icon icon="mdi:home-outline" :size="32" class="text-primary" />
      </div>
      <h3 class="text-base font-semibold text-zinc-900 mb-2">{{ t('features.dashboard.noListings', 'No listings yet') }}</h3>
      <p class="text-sm text-zinc-500 mb-4">{{ t('features.dashboard.noListingsMessage', 'Add your first property to start managing listings.') }}</p>
    </div>

    <div v-else class="space-y-3 max-h-[600px] overflow-y-auto pr-2">
      <div
        v-for="property in listings"
        :key="property.id"
        class="flex gap-4 border border-zinc-100 rounded-xl p-3 cursor-pointer group"
      >
        <!-- Left Section: Image (1/3 width) -->
        <div class="w-32 h-32 sm:w-40 sm:h-40 shrink-0 relative">
          <!-- Image -->
          <div class="w-full h-full rounded-lg overflow-hidden">
            <img
              v-if="property.images && property.images.length > 0 && property.images[0]?.image_url"
              :src="buildAuthenticatedFileUrl(property.images[0].image_url)"
              :alt="property.title"
              class="w-full h-full object-cover"
            />
            <ImagePlaceholder
              v-else
              size="lg"
              width="100%"
              height="100%"
              icon="mdi:image-outline"
              class="rounded-lg"
            />
          </div>

          <!-- Featured Badge Overlay -->
          <div
            class="absolute bottom-2 left-2 bg-yellow-400 text-yellow-900 text-xs font-bold px-2 py-1 rounded"
          >
            {{ t('features.dashboard.featured') }}
          </div>
        </div>

        <!-- Right Section: Details (2/3 width) -->
        <div class="flex-1 flex flex-col justify-between min-w-0">
          <div>
            <!-- Status Badge -->
            <div class="flex justify-end mb-1">
              <span
                class="bg-zinc-100 text-zinc-800 text-xs font-semibold px-2 py-0.5 rounded uppercase"
              >
                {{ property.property_status }}
              </span>
            </div>

            <!-- Title -->
            <h3 class="text-base sm:text-lg font-bold text-zinc-900 truncate mb-1">
              {{ property.title }}
            </h3>

            <!-- Location -->
            <p class="text-sm text-zinc-600 truncate mb-2">{{ formatAddress(property) }}</p>

            <!-- Price -->
            <p
              v-if="property.current_value?.amount"
              class="text-xl sm:text-2xl font-bold text-zinc-900 mb-3"
            >
              {{
                formatPrice(property.current_value.amount, property.current_value.currency || 'XOF')
              }}
            </p>
            <p v-else class="text-xl sm:text-2xl font-bold text-zinc-900 mb-3">{{ $t('common.priceNotSet') }}</p>
          </div>

          <!-- Amenities -->
          <div class="flex items-center gap-2 flex-wrap">
            <div
              class="flex items-center gap-1 bg-zinc-100 text-zinc-700 text-xs px-2 py-1 rounded-full"
            >
              <Bath class="h-3 w-3" />
              <span
                >{{ property.characteristics.bedrooms }}
                {{ t('features.dashboard.bedrooms') }}</span
              >
            </div>
            <div
              class="flex items-center gap-1 bg-zinc-100 text-zinc-700 text-xs px-2 py-1 rounded-full"
            >
              <Bed class="h-3 w-3" />
              <span
                >{{ property.characteristics.bathrooms }}
                {{ t('features.dashboard.bathrooms') }}</span
              >
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped></style>
