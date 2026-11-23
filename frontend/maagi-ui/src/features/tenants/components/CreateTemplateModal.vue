<template>
  <div
    v-if="show"
    class="fixed inset-0 z-50 overflow-y-auto"
    aria-labelledby="modal-title"
    role="dialog"
    aria-modal="true"
  >
    <div class="flex items-end justify-center min-h-screen pt-4 px-4 pb-20 text-center sm:block sm:p-0">
      <!-- Background overlay -->
      <div
        class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity"
        aria-hidden="true"
        @click="emit('close')"
      ></div>

      <!-- This element is to trick the browser into centering the modal contents. -->
      <span class="hidden sm:inline-block sm:align-middle sm:h-screen" aria-hidden="true">&#8203;</span>

      <!-- Modal panel -->
      <div
        class="relative inline-block align-bottom bg-white rounded-lg px-4 pt-5 pb-4 text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-3xl sm:w-full sm:p-6"
      >
        <!-- Header -->
        <div class="flex items-start justify-between mb-6">
          <div>
            <h3 class="text-lg leading-6 font-medium text-gray-900" id="modal-title">
              {{ $t('tenant.templates.actions.create') }}
            </h3>
            <p class="mt-1 text-sm text-gray-500">
              {{ $t('tenant.templates.createDescription') }}
            </p>
          </div>
          <button
            @click="emit('close')"
            class="bg-white rounded-md text-gray-400 hover:text-gray-600 focus:outline-none focus:ring-2 focus:ring-primary-500"
          >
            <span class="sr-only">Close</span>
            <XMarkIcon class="h-6 w-6" />
          </button>
        </div>

        <!-- Form -->
        <form @submit.prevent="createTemplate" class="space-y-6">
          <!-- Template Name -->
          <div>
            <label for="template-name" class="block text-sm font-medium text-gray-700">
              {{ $t('tenant.templates.form.name') }}
            </label>
            <input
              id="template-name"
              v-model="formData.name"
              type="text"
              required
              class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
              :placeholder="$t('tenant.templates.form.namePlaceholder')"
            />
          </div>

          <!-- Template Description -->
          <div>
            <label for="template-description" class="block text-sm font-medium text-gray-700">
              {{ $t('tenant.templates.form.description') }}
            </label>
            <textarea
              id="template-description"
              v-model="formData.description"
              rows="3"
              class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
              :placeholder="$t('tenant.templates.form.descriptionPlaceholder')"
            ></textarea>
          </div>

          <!-- Template Category -->
          <div>
            <label for="template-category" class="block text-sm font-medium text-gray-700">
              {{ $t('tenant.templates.form.category') }}
            </label>
            <select
              id="template-category"
              v-model="formData.category"
              required
              class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
            >
              <option value="">{{ $t('common.selectOption') }}</option>
              <option value="real-estate">{{ $t('tenant.templates.categories.realEstate') }}</option>
              <option value="property-management">{{ $t('tenant.templates.categories.propertyManagement') }}</option>
              <option value="custom">{{ $t('tenant.templates.categories.custom') }}</option>
            </select>
          </div>

          <!-- Features -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-3">
              {{ $t('tenant.templates.form.features') }}
            </label>
            <div class="space-y-2">
              <div
                v-for="feature in availableFeatures"
                :key="feature.id"
                class="flex items-center"
              >
                <input
                  :id="`feature-${feature.id}`"
                  v-model="formData.features"
                  :value="feature.id"
                  type="checkbox"
                  class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
                />
                <label :for="`feature-${feature.id}`" class="ml-2 block text-sm text-gray-900">
                  {{ feature.name }}
                </label>
              </div>
            </div>
          </div>

          <!-- Actions -->
          <div class="flex justify-end space-x-3 pt-4 border-t border-gray-200">
            <button
              type="button"
              @click="emit('close')"
              class="bg-white py-2 px-4 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
            >
              {{ $t('common.cancel') }}
            </button>
            <button
              type="submit"
              :disabled="loading"
              class="inline-flex justify-center py-2 px-4 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50"
            >
              <ArrowPathIcon v-if="loading" class="animate-spin -ml-1 mr-2 h-4 w-4" />
              {{ $t('tenant.templates.actions.create') }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useI18n } from 'vue-i18n'
import { XMarkIcon, ArrowPathIcon } from '@heroicons/vue/24/outline'

interface Props {
  show: boolean
}

interface Emits {
  (e: 'close'): void
  (e: 'created', template: any): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()
const { t } = useI18n()

// State
const loading = ref(false)
const formData = reactive({
  name: '',
  description: '',
  category: '',
  features: [] as string[]
})

const availableFeatures = [
  { id: 'property-listings', name: t('tenant.templates.features.propertyListings') },
  { id: 'client-management', name: t('tenant.templates.features.clientManagement') },
  { id: 'transaction-tracking', name: t('tenant.templates.features.transactionTracking') },
  { id: 'document-management', name: t('tenant.templates.features.documentManagement') },
  { id: 'financial-reporting', name: t('tenant.templates.features.financialReporting') },
  { id: 'tenant-portal', name: t('tenant.templates.features.tenantPortal') },
  { id: 'maintenance-tracking', name: t('tenant.templates.features.maintenanceTracking') },
  { id: 'rent-collection', name: t('tenant.templates.features.rentCollection') }
]

const createTemplate = async () => {
  loading.value = true

  try {
    // Simulate API call
    await new Promise(resolve => setTimeout(resolve, 1000))

    const newTemplate = {
      id: Date.now().toString(),
      name: formData.name,
      description: formData.description,
      category: formData.category,
      features: formData.features,
      usageCount: 0,
      rating: 0,
      featured: false,
      icon: 'CogIcon',
      createdAt: new Date().toISOString()
    }

    emit('created', newTemplate)

    // Reset form
    formData.name = ''
    formData.description = ''
    formData.category = ''
    formData.features = []

  } catch (error) {
    console.error('Failed to create template:', error)
  } finally {
    loading.value = false
  }
}
</script>