<template>
    <div class="p-6">
      <!-- Header -->
      <div class="mb-8">
        <!-- Breadcrumb -->
        <nav class="flex mb-4" aria-label="Breadcrumb">
          <ol class="flex items-center space-x-2">
            <li>
              <router-link :to="{ name: 'properties-list' }" class="text-gray-500 hover:text-gray-700">
                {{ t('property.listTitle') }}
              </router-link>
            </li>
            <li>
              <ChevronRightIcon class="h-4 w-4 text-gray-400" />
            </li>
            <li v-if="property">
              <router-link 
                :to="{ name: 'properties-detail', params: { id: property.id } }" 
                class="text-gray-500 hover:text-gray-700"
              >
                {{ property.title }}
              </router-link>
            </li>
            <li>
              <ChevronRightIcon class="h-4 w-4 text-gray-400" />
            </li>
            <li class="text-gray-900 font-medium">{{ t('property.edit') }}</li>
          </ol>
        </nav>

        <h1 class="text-2xl font-bold text-gray-900">{{ t('property.edit') }}</h1>
        <p class="mt-1 text-sm text-gray-500">
          {{ t('property.updatePropertyDescription') }}
        </p>
      </div>

      <!-- Loading State -->
      <div v-if="propertyStore.isLoading" class="text-center py-12">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600 mx-auto"></div>
        <p class="mt-2 text-sm text-gray-500">{{ t('common.loading') }}</p>
      </div>

      <!-- Error State -->
      <div v-else-if="propertyStore.error" class="rounded-md bg-red-50 p-4">
        <div class="flex">
          <ExclamationTriangleIcon class="h-5 w-5 text-red-400" />
          <div class="ml-3">
            <p class="text-sm text-red-800">{{ propertyStore.error }}</p>
          </div>
        </div>
      </div>

      <!-- Property Not Found -->
      <div v-else-if="!property" class="text-center py-12">
        <ExclamationTriangleIcon class="mx-auto h-12 w-12 text-gray-400" />
        <h3 class="mt-2 text-sm font-medium text-gray-900">{{ t('property.notFound') }}</h3>
        <p class="mt-1 text-sm text-gray-500">{{ t('property.notFoundDescription') }}</p>
        <div class="mt-6">
          <router-link :to="{ name: 'properties-list' }" class="btn-primary">
            {{ t('property.backToList') }}
          </router-link>
        </div>
      </div>

      <!-- Edit Form -->
      <div v-else>
        <PropertyForm
          mode="edit"
          :property="property"
          @submit="handleSubmit"
          @cancel="handleCancel"
        />
      </div>
    </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { 
  ChevronRightIcon,
  ExclamationTriangleIcon 
} from '@heroicons/vue/24/outline'
import PropertyForm from '../components/PropertyForm.vue'
import { usePropertyStore } from '@/stores/property'
import type { CreatePropertyRequest, UpdatePropertyRequest } from '@/types/property'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const propertyStore = usePropertyStore()

// Component state
const isSubmitting = ref(false)

// Computed
const property = computed(() => propertyStore.currentProperty)

// Methods
async function fetchProperty() {
  const propertyId = route.params.id as string
  if (propertyId) {
    try {
      await propertyStore.fetchProperty(propertyId)
    } catch (error) {
      console.error('Failed to fetch property:', error)
    }
  }
}

async function handleSubmit(propertyData: CreatePropertyRequest | UpdatePropertyRequest) {
  console.log('PropertyEditView handleSubmit called')
  console.log('Received property data:', propertyData)
  
  if (!property.value) {
    console.log('No property value, returning')
    return
  }

  isSubmitting.value = true
  
  try {
    const updateData = { ...propertyData, id: property.value.id }
    console.log('Calling propertyStore.updateProperty with:', updateData)
    
    await propertyStore.updateProperty(updateData)
    
    // Show success message
    console.log('Property updated successfully')
    
    // Navigate back to property detail
    router.push({ 
      name: 'properties-detail', 
      params: { id: property.value.id } 
    })
  } catch (error: any) {
    console.error('Failed to update property:', error)
    // Error will be handled by the PropertyForm component
  } finally {
    isSubmitting.value = false
  }
}

function handleCancel() {
  // Navigate back to property detail or list
  if (property.value) {
    router.push({ 
      name: 'properties-detail', 
      params: { id: property.value.id } 
    })
  } else {
    router.push({ name: 'properties-list' })
  }
}

// Lifecycle
onMounted(() => {
  fetchProperty()
})
</script>