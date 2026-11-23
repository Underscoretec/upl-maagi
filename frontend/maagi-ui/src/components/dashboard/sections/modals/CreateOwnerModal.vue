<template>
  <teleport to="body">
    <div class="fixed inset-0 bg-gray-600 bg-opacity-50 overflow-y-auto h-full w-full z-50">
      <div class="relative top-20 mx-auto p-5 border w-11/12 md:w-3/4 lg:w-1/2 shadow-lg rounded-md bg-white">
        <div class="mt-3">
          <!-- Header -->
          <div class="flex items-center justify-between pb-4 border-b border-gray-200">
            <h3 class="text-lg font-medium text-gray-900">
              {{ t('propertyOwners.modals.createOwner.title') }}
            </h3>
            <button
              @click="$emit('close')"
              class="text-gray-400 hover:text-gray-600 transition-colors"
            >
              <XMarkIcon class="h-6 w-6" />
            </button>
          </div>

          <!-- Form -->
          <form @submit.prevent="submitForm" class="mt-6 space-y-6">
            <!-- Owner Type Selection -->
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                {{ t('propertyOwners.form.ownerType') }}
              </label>
              <div class="flex space-x-4">
                <label class="flex items-center">
                  <input
                    v-model="form.owner_type"
                    type="radio"
                    value="individual"
                    class="mr-2 text-blue-600 focus:ring-blue-500"
                  />
                  <span class="text-sm text-gray-700">{{ t('propertyOwners.form.individual') }}</span>
                </label>
                <label class="flex items-center">
                  <input
                    v-model="form.owner_type"
                    type="radio"
                    value="corporate"
                    class="mr-2 text-blue-600 focus:ring-blue-500"
                  />
                  <span class="text-sm text-gray-700">{{ t('propertyOwners.form.corporate') }}</span>
                </label>
              </div>
            </div>

            <!-- Individual Fields -->
            <div v-if="form.owner_type === 'individual'" class="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">
                  {{ t('propertyOwners.form.firstName') }} <span class="text-red-500">*</span>
                </label>
                <input
                  v-model="form.first_name"
                  type="text"
                  required
                  class="w-full px-3 py-2 border border-gray-300 rounded-md focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                  :placeholder="t('propertyOwners.form.firstNamePlaceholder')"
                />
              </div>
              <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">
                  {{ t('propertyOwners.form.lastName') }} <span class="text-red-500">*</span>
                </label>
                <input
                  v-model="form.last_name"
                  type="text"
                  required
                  class="w-full px-3 py-2 border border-gray-300 rounded-md focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                  :placeholder="t('propertyOwners.form.lastNamePlaceholder')"
                />
              </div>
            </div>

            <!-- Corporate Fields -->
            <div v-else-if="form.owner_type === 'corporate'">
              <div class="mb-4">
                <label class="block text-sm font-medium text-gray-700 mb-1">
                  {{ t('propertyOwners.form.companyName') }} <span class="text-red-500">*</span>
                </label>
                <input
                  v-model="form.company_name"
                  type="text"
                  required
                  class="w-full px-3 py-2 border border-gray-300 rounded-md focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                  :placeholder="t('propertyOwners.form.companyNamePlaceholder')"
                />
              </div>
              <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">
                  {{ t('propertyOwners.form.managerName') }}
                </label>
                <input
                  v-model="form.manager_name"
                  type="text"
                  class="w-full px-3 py-2 border border-gray-300 rounded-md focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                  :placeholder="t('propertyOwners.form.managerNamePlaceholder')"
                />
              </div>
            </div>

            <!-- Common Fields -->
            <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">
                  {{ t('propertyOwners.form.email') }} <span class="text-red-500">*</span>
                </label>
                <input
                  v-model="form.email"
                  type="email"
                  required
                  class="w-full px-3 py-2 border border-gray-300 rounded-md focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                  :placeholder="t('propertyOwners.form.emailPlaceholder')"
                />
              </div>
              <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">
                  {{ t('propertyOwners.form.phone') }}
                </label>
                <input
                  v-model="form.phone"
                  type="tel"
                  class="w-full px-3 py-2 border border-gray-300 rounded-md focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                  :placeholder="t('propertyOwners.form.phonePlaceholder')"
                />
              </div>
            </div>

            <!-- Form Validation Errors -->
            <div v-if="validationErrors.length > 0" class="bg-red-50 border border-red-200 rounded-md p-4">
              <div class="flex">
                <ExclamationTriangleIcon class="h-5 w-5 text-red-400 mr-2 mt-0.5" />
                <div>
                  <h3 class="text-sm font-medium text-red-800 mb-2">
                    {{ t('common.validation.errors') }}
                  </h3>
                  <ul class="text-sm text-red-700 space-y-1">
                    <li v-for="error in validationErrors" :key="error">{{ error }}</li>
                  </ul>
                </div>
              </div>
            </div>

            <!-- Action Buttons -->
            <div class="flex justify-end space-x-3 pt-6 border-t border-gray-200">
              <button
                type="button"
                @click="$emit('close')"
                class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
                :disabled="isSubmitting"
              >
                {{ t('common.actions.cancel') }}
              </button>
              <button
                type="submit"
                class="px-4 py-2 text-sm font-medium text-white bg-blue-600 border border-transparent rounded-md hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50 disabled:cursor-not-allowed flex items-center space-x-2"
                :disabled="isSubmitting"
              >
                <ArrowPathIcon v-if="isSubmitting" class="h-4 w-4 animate-spin" />
                <span>{{ t('common.actions.create') }}</span>
              </button>
            </div>
          </form>
        </div>
      </div>
    </div>
  </teleport>
</template>

<script setup lang="ts">
import { ref, reactive, computed } from 'vue'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import { ownerService } from '@/services/ownerService'
import type { CreateOwnerData, OwnerSelectorItem } from '@/types/owner'
import {
  XMarkIcon,
  ExclamationTriangleIcon,
  ArrowPathIcon
} from '@heroicons/vue/24/outline'

const emit = defineEmits<{
  close: []
  created: [owner: OwnerSelectorItem]
}>()

const { t } = useRoleAwareI18n()

// Form state
const form = reactive<CreateOwnerData>({
  first_name: '',
  last_name: '',
  company_name: '',
  manager_name: '',
  email: '',
  phone: '',
  owner_type: 'individual'
})

const isSubmitting = ref(false)
const validationErrors = ref<string[]>([])

// Form validation
const validateForm = (): boolean => {
  validationErrors.value = []

  // Required fields validation
  if (!form.email) {
    validationErrors.value.push(t('propertyOwners.validation.emailRequired'))
  } else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.email)) {
    validationErrors.value.push(t('propertyOwners.validation.emailInvalid'))
  }

  if (form.owner_type === 'individual') {
    if (!form.first_name) {
      validationErrors.value.push(t('propertyOwners.validation.firstNameRequired'))
    }
    if (!form.last_name) {
      validationErrors.value.push(t('propertyOwners.validation.lastNameRequired'))
    }
  } else if (form.owner_type === 'corporate') {
    if (!form.company_name) {
      validationErrors.value.push(t('propertyOwners.validation.companyNameRequired'))
    }
  }

  // Phone validation (optional but if provided, should be valid)
  if (form.phone && !/^[\+]?[0-9\s\-\(\)]+$/.test(form.phone)) {
    validationErrors.value.push(t('propertyOwners.validation.phoneInvalid'))
  }

  return validationErrors.value.length === 0
}

// Submit form
const submitForm = async () => {
  if (!validateForm()) {
    return
  }

  isSubmitting.value = true

  try {
    // Clean up form data based on owner type
    const submitData: CreateOwnerData = {
      email: form.email,
      phone: form.phone || undefined,
      owner_type: form.owner_type
    }

    if (form.owner_type === 'individual') {
      submitData.first_name = form.first_name
      submitData.last_name = form.last_name
    } else {
      submitData.company_name = form.company_name
      submitData.manager_name = form.manager_name || undefined
    }

    const newOwner = await ownerService.createOwner(submitData)
    
    // Transform the created owner for the selector
    const ownerForSelector = ownerService.transformForOwnerSelector([newOwner])[0]
    
    emit('created', ownerForSelector)
    
  } catch (error: any) {
    validationErrors.value = [
      error.message || t('propertyOwners.errors.createFailed')
    ]
  } finally {
    isSubmitting.value = false
  }
}
</script>

<style scoped>
/* Add any additional styling if needed */
input:focus {
  outline: none;
}
</style>