<template>
  <div class="fixed inset-0 z-50 overflow-y-auto">
    <div class="flex items-end justify-center min-h-screen pt-4 px-4 pb-20 text-center sm:block sm:p-0">
      <!-- Background overlay -->
      <div
        class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity"
        @click="$emit('cancel')"
      ></div>

      <!-- Center the modal -->
      <span class="hidden sm:inline-block sm:align-middle sm:h-screen" aria-hidden="true">&#8203;</span>

      <!-- Modal panel -->
      <div class="relative inline-block align-bottom bg-white rounded-lg px-4 pt-5 pb-4 text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-lg sm:w-full sm:p-6">
        <div class="sm:flex sm:items-start">
          <!-- Icon -->
          <div class="mx-auto flex-shrink-0 flex items-center justify-center h-12 w-12 rounded-full bg-red-100 sm:mx-0 sm:h-10 sm:w-10">
            <ExclamationTriangleIcon class="h-6 w-6 text-red-600" />
          </div>

          <!-- Content -->
          <div class="mt-3 text-center sm:mt-0 sm:ml-4 sm:text-left">
            <h3 class="text-lg font-medium text-gray-900" id="modal-title">
              {{ t('property.deleteConfirm') }}
            </h3>
            
            <div class="mt-2">
              <p class="text-sm text-gray-500">
                {{ t('property.deleteWarning') }}
              </p>
              
              <!-- Property Info -->
              <div v-if="property" class="mt-4 p-3 bg-gray-50 rounded-md">
                <div class="flex items-center">
                  <div class="h-10 w-10 flex-shrink-0">
                    <img
                      v-if="primaryImage"
                      class="h-10 w-10 rounded-md object-cover"
                      :src="primaryImage.url"
                      :alt="property.title"
                    />
                    <div
                      v-else
                      class="h-10 w-10 rounded-md bg-gray-200 flex items-center justify-center"
                    >
                      <BuildingOfficeIcon class="h-6 w-6 text-gray-400" />
                    </div>
                  </div>
                  <div class="ml-3">
                    <p class="text-sm font-medium text-gray-900">{{ property.title }}</p>
                    <p class="text-sm text-gray-500">
                      {{ property.city }}, {{ property.region }} • {{ formatPrice(property.price, property.currency) }}
                    </p>
                  </div>
                </div>
              </div>
              
              <p class="mt-3 text-sm text-red-600 font-medium">
                {{ t('property.deleteActionWarning') }}
              </p>
            </div>
          </div>
        </div>

        <!-- Actions -->
        <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse">
          <button
            type="button"
            @click="$emit('confirm')"
            :disabled="isDeleting"
            class="w-full inline-flex justify-center rounded-md border border-transparent shadow-sm px-4 py-2 bg-red-600 text-base font-medium text-white hover:bg-red-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-red-500 sm:ml-3 sm:w-auto sm:text-sm disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <span v-if="!isDeleting">{{ t('common.delete') }}</span>
            <span v-else class="flex items-center">
              <svg class="animate-spin -ml-1 mr-3 h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
              </svg>
              {{ t('common.deleting') }}
            </span>
          </button>
          
          <button
            type="button"
            @click="$emit('cancel')"
            :disabled="isDeleting"
            class="mt-3 w-full inline-flex justify-center rounded-md border border-gray-300 shadow-sm px-4 py-2 bg-white text-base font-medium text-gray-700 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 sm:mt-0 sm:w-auto sm:text-sm disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {{ t('common.cancel') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { ExclamationTriangleIcon, BuildingOfficeIcon } from '@heroicons/vue/24/outline'
import { usePropertyStore } from '@/stores/property'
import type { Property } from '@/types/property'
import { getDefaultCurrency } from '@/utils/currency'

interface Props {
  property: Property | null
}

interface Emits {
  (e: 'confirm'): void
  (e: 'cancel'): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()
const { t } = useI18n()
const propertyStore = usePropertyStore()

// Computed
const isDeleting = computed(() => propertyStore.isDeleting)

const primaryImage = computed(() => {
  if (!props.property) return null
  return props.property.images.find(img => img.isPrimary) || props.property.images[0]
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
</script>