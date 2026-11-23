<template>
  <!-- Unified Role System Implementation (Future) -->
  <SmartRoleWrapper v-if="useUnifiedRoles" :profile="UIProfile.RENTER_PORTAL">
    <div class="renter-maintenance-request-unified p-6 max-w-4xl mx-auto">
      <!-- Enhanced unified role system maintenance request form will go here -->
      <div class="text-center py-12">
        <h2 class="text-lg font-medium text-gray-900">Enhanced Maintenance Request</h2>
        <p class="mt-1 text-sm text-gray-500">
          Unified role system maintenance request features coming soon.
        </p>
      </div>
    </div>
  </SmartRoleWrapper>

  <!-- Legacy Fallback Implementation (Current) -->
  <div v-else class="legacy-renter-maintenance-request p-6 max-w-4xl mx-auto">
    <!-- Header -->
    <div class="mb-8">
      <h1 class="text-2xl font-bold text-gray-900">{{ $t('maintenanceRequest.title') }}</h1>
      <p class="mt-1 text-sm text-gray-500">
        {{ $t('maintenanceRequest.description') }}
      </p>
      
      <!-- Property loading indicator -->
      <div v-if="propertyLoading" class="mt-2 text-sm text-blue-600">
        Loading property information...
      </div>
      
      <!-- Property error -->
      <div v-if="propertyError" class="mt-2 text-sm text-red-600">
        {{ propertyError }}
      </div>
    </div>

    <!-- Success Message -->
    <div v-if="submitSuccess" class="mb-6 bg-green-50 border border-green-200 rounded-md p-4">
      <div class="flex">
        <CheckCircleIcon class="h-5 w-5 text-green-400" />
        <div class="ml-3">
          <p class="text-sm font-medium text-green-800">
            {{ $t('maintenanceRequest.success.title') }}
          </p>
          <p class="mt-1 text-sm text-green-700">
            {{ $t('maintenanceRequest.success.message') }}
          </p>
        </div>
      </div>
    </div>

    <!-- Main Form -->
    <form @submit.prevent="submitRequest" class="space-y-8">
      <!-- Basic Information -->
      <div class="bg-white shadow-sm ring-1 ring-gray-900/5 sm:rounded-xl">
        <div class="px-4 py-6 sm:p-8">
          <div class="grid grid-cols-1 gap-x-6 gap-y-8 sm:grid-cols-6">
            <div class="sm:col-span-4">
              <h3 class="text-base font-semibold leading-7 text-gray-900 mb-6">
                Basic Information
              </h3>
            </div>

            <!-- Property/Lease Selector -->
            <div class="sm:col-span-6">
              <label class="block text-sm font-medium leading-6 text-gray-900">
                Property / Lease <span class="text-red-500">*</span>
              </label>
              <div class="mt-2">
                <select
                  v-model="selectedLeaseId"
                  required
                  :disabled="propertyLoading || activeLeases.length === 0"
                  class="block w-full rounded-md border-0 py-2.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-blue-600 sm:text-sm sm:leading-6 disabled:opacity-50 disabled:cursor-not-allowed"
                >
                  <option value="">
                    {{ propertyLoading ? 'Loading properties...' : 'Select a property...' }}
                  </option>
                  <option
                    v-for="lease in activeLeases"
                    :key="lease.id"
                    :value="lease.id"
                  >
                    {{ lease.propertyName || lease.propertyAddress || `Property ${lease.propertyId?.slice(-8)}` }}<template v-if="lease.unitNumber"> – {{ lease.unitNumber }}</template>
                    ({{ lease.leaseNumber || `Lease #${lease.id.slice(0, 8)}` }})
                  </option>
                </select>
              </div>
              <p v-if="propertyError" class="mt-2 text-sm text-red-600">
                {{ propertyError }}
              </p>
              <p v-else-if="activeLeases.length > 0 && selectedLeaseId" class="mt-2 text-sm text-gray-500">
                Selected: {{ activeLeases.find(l => l.id === selectedLeaseId)?.propertyAddress || 'Property' }}
              </p>
              <p v-else-if="!propertyLoading && activeLeases.length === 0" class="mt-2 text-sm text-red-600">
                No active leases found. Please contact your property manager.
              </p>
            </div>

            <!-- Title -->
            <div class="sm:col-span-6">
              <label class="block text-sm font-medium leading-6 text-gray-900">
                {{ $t('maintenanceRequest.form.requestTitle') }} <span class="text-red-500">*</span>
              </label>
              <div class="mt-2">
                <input
                  v-model="form.title"
                  type="text"
                  required
                  :placeholder="$t('maintenanceRequest.form.requestTitlePlaceholder')"
                  class="block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-blue-600 sm:text-sm sm:leading-6"
                />
              </div>
            </div>

            <!-- Category -->
            <div class="sm:col-span-3">
              <label class="block text-sm font-medium leading-6 text-gray-900">
                {{ $t('maintenanceRequest.form.category') }} <span class="text-red-500">*</span>
              </label>
              <div class="mt-2">
                <select
                  v-model="form.category"
                  required
                  class="block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-blue-600 sm:text-sm sm:leading-6"
                >
                  <option value="">{{ $t('maintenanceRequest.form.selectCategory') }}</option>
                  <option value="plumbing">{{ $t('maintenanceRequest.categories.plumbing') }}</option>
                  <option value="electrical">{{ $t('maintenanceRequest.categories.electrical') }}</option>
                  <option value="hvac">{{ $t('maintenanceRequest.categories.hvac') }}</option>
                  <option value="appliance">{{ $t('maintenanceRequest.categories.appliance') }}</option>
                  <option value="carpentry">{{ $t('maintenanceRequest.categories.carpentry') }}</option>
                  <option value="painting">{{ $t('maintenanceRequest.categories.painting') }}</option>
                  <option value="flooring">{{ $t('maintenanceRequest.categories.flooring') }}</option>
                  <option value="roofing">{{ $t('maintenanceRequest.categories.roofing') }}</option>
                  <option value="landscaping">{{ $t('maintenanceRequest.categories.landscaping') }}</option>
                  <option value="security">{{ $t('maintenanceRequest.categories.security') }}</option>
                  <option value="cleaning">{{ $t('maintenanceRequest.categories.cleaning') }}</option>
                  <option value="general">{{ $t('maintenanceRequest.categories.general') }}</option>
                  <option value="emergency">{{ $t('maintenanceRequest.categories.emergency') }}</option>
                </select>
              </div>
            </div>

            <!-- Priority -->
            <div class="sm:col-span-3">
              <label class="block text-sm font-medium leading-6 text-gray-900">
                {{ $t('maintenanceRequest.form.priority') }} <span class="text-red-500">*</span>
              </label>
              <div class="mt-2">
                <select
                  v-model="form.priority"
                  required
                  class="block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-blue-600 sm:text-sm sm:leading-6"
                >
                  <option value="">{{ $t('maintenanceRequest.form.selectPriority') }}</option>
                  <option value="low">{{ $t('maintenanceRequest.priorities.low') }}</option>
                  <option value="medium">{{ $t('maintenanceRequest.priorities.medium') }}</option>
                  <option value="high">{{ $t('maintenanceRequest.priorities.high') }}</option>
                  <option value="urgent">{{ $t('maintenanceRequest.priorities.urgent') }}</option>
                </select>
              </div>
            </div>

            <!-- Description -->
            <div class="sm:col-span-6">
              <label class="block text-sm font-medium leading-6 text-gray-900">
                {{ $t('maintenanceRequest.form.description') }} <span class="text-red-500">*</span>
              </label>
              <div class="mt-2">
                <textarea
                  v-model="form.description"
                  rows="4"
                  required
                  :placeholder="$t('maintenanceRequest.form.descriptionPlaceholder')"
                  class="block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-blue-600 sm:text-sm sm:leading-6"
                />
              </div>
            </div>

            <!-- Location -->
            <div class="sm:col-span-6">
              <label class="block text-sm font-medium leading-6 text-gray-900">
                {{ $t('maintenanceRequest.form.location') }}
              </label>
              <div class="mt-2">
                <input
                  v-model="form.location"
                  type="text"
                  :placeholder="$t('maintenanceRequest.form.locationPlaceholder')"
                  class="block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-blue-600 sm:text-sm sm:leading-6"
                />
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Contact & Scheduling -->
      <div class="bg-white shadow-sm ring-1 ring-gray-900/5 sm:rounded-xl">
        <div class="px-4 py-6 sm:p-8">
          <div class="grid grid-cols-1 gap-x-6 gap-y-8 sm:grid-cols-6">
            <div class="sm:col-span-4">
              <h3 class="text-base font-semibold leading-7 text-gray-900 mb-6">
                Contact & Scheduling
              </h3>
            </div>

            <!-- Preferred Contact Method -->
            <div class="sm:col-span-3">
              <label class="block text-sm font-medium leading-6 text-gray-900">
                {{ $t('maintenanceRequest.form.preferredContact') }}
              </label>
              <div class="mt-2">
                <select
                  v-model="form.preferredContactMethod"
                  class="block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-blue-600 sm:text-sm sm:leading-6"
                >
                  <option value="email">{{ $t('maintenanceRequest.contactMethods.email') }}</option>
                  <option value="phone">{{ $t('maintenanceRequest.contactMethods.phone') }}</option>
                  <option value="sms">{{ $t('maintenanceRequest.contactMethods.sms') }}</option>
                </select>
              </div>
            </div>

            <!-- Phone Number -->
            <div class="sm:col-span-3">
              <label class="block text-sm font-medium leading-6 text-gray-900">
                {{ $t('maintenanceRequest.form.contactPhone') }}
              </label>
              <div class="mt-2">
                <input
                  v-model="form.phoneNumber"
                  type="tel"
                  :placeholder="$t('maintenanceRequest.form.contactPhone')"
                  class="block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-blue-600 sm:text-sm sm:leading-6"
                />
              </div>
            </div>

            <!-- Preferred Time Slots -->
            <div class="sm:col-span-6">
              <label class="block text-sm font-medium leading-6 text-gray-900">
                Preferred Time Slots
              </label>
              <div class="mt-2 grid grid-cols-2 sm:grid-cols-4 gap-4">
                <label v-for="slot in timeSlots" :key="slot" class="flex items-center">
                  <input
                    v-model="form.preferredTimeSlots"
                    :value="slot"
                    type="checkbox"
                    class="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-500"
                  />
                  <span class="ml-2 text-sm text-gray-700">
                    {{ $t(`maintenanceRequest.timeSlots.${slot}`) }}
                  </span>
                </label>
              </div>
            </div>

            <!-- Permission to Enter -->
            <div class="sm:col-span-6">
              <div class="flex items-center">
                <input
                  v-model="form.permissionToEnter"
                  type="checkbox"
                  class="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-500"
                />
                <label class="ml-2 text-sm text-gray-700">
                  Permission to enter property when renter is not present
                </label>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Images Upload -->
      <div class="bg-white shadow-sm ring-1 ring-gray-900/5 sm:rounded-xl">
        <div class="px-4 py-6 sm:p-8">
          <div class="grid grid-cols-1 gap-x-6 gap-y-8">
            <div>
              <h3 class="text-base font-semibold leading-7 text-gray-900 mb-6">
                {{ $t('maintenanceRequest.form.images') }}
              </h3>
            </div>

            <div>
              <label class="block text-sm font-medium leading-6 text-gray-900">
                {{ $t('maintenanceRequest.form.images') }}
              </label>
              <div class="mt-2">
                <input
                  ref="fileInput"
                  type="file"
                  multiple
                  accept="image/*"
                  @change="handleFileSelect"
                  class="block w-full text-sm text-gray-500 file:mr-4 file:py-2 file:px-4 file:rounded-full file:border-0 file:text-sm file:font-semibold file:bg-blue-50 file:text-blue-700 hover:file:bg-blue-100"
                />
              </div>
              <p class="mt-2 text-sm text-gray-500">
                {{ $t('maintenanceRequest.form.imagesHelper') }}
              </p>
            </div>

            <!-- Image Preview -->
            <div v-if="imagePreview.length > 0" class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 gap-4">
              <div v-for="(image, index) in imagePreview" :key="index" class="relative">
                <img :src="image.url" :alt="image.name" class="h-24 w-24 object-cover rounded-lg" />
                <button
                  type="button"
                  @click="removeImage(index)"
                  class="absolute -top-2 -right-2 bg-red-500 text-white rounded-full p-1 hover:bg-red-600"
                >
                  <XMarkIcon class="h-4 w-4" />
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Error Message -->
      <div v-if="error" class="bg-red-50 border border-red-200 rounded-md p-4">
        <div class="flex">
          <XCircleIcon class="h-5 w-5 text-red-400" />
          <div class="ml-3">
            <p class="text-sm font-medium text-red-800">
              Error
            </p>
            <p class="mt-1 text-sm text-red-700">
              {{ error }}
            </p>
          </div>
        </div>
      </div>

      <!-- Submit Button -->
      <div class="flex items-center justify-end gap-x-6">
        <router-link
          :to="{ name: 'renter-dashboard' }"
          class="text-sm font-semibold leading-6 text-gray-900"
        >
          {{ $t('maintenanceRequest.form.cancel') }}
        </router-link>
        <button
          type="submit"
          :disabled="isSubmitting || propertyLoading || !selectedLeaseId || !form.title || !form.description"
          class="rounded-md bg-blue-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-blue-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600 disabled:opacity-50 disabled:cursor-not-allowed"
        >
          <span v-if="!isSubmitting">{{ $t('maintenanceRequest.form.submit') }}</span>
          <span v-else>{{ $t('maintenanceRequest.form.submitting') }}</span>
        </button>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { CheckCircleIcon, XCircleIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import { renterMaintenanceApi, type RenterCreateMaintenancePayload } from '../services/maintenanceApi'
import { loadMyActiveLeases } from '@/features/renters/composables/myActiveLeases'
import { apiErrorMessage } from '@/utils/apiErrorMessage'

// Phase 1-2 Enhancements: Unified Role System Integration
import SmartRoleWrapper from '@/components/adaptive/SmartRoleWrapper.vue'
import { UIProfile } from '@/types/roles'
import { useOptimizedRoleSystem } from '@/composables/useOptimizedRoleSystem'
import { useUserContext } from '@/composables/useUserContext'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'

// Component name for testing and debugging
const componentName = 'RenterMaintenanceRequestView'

// Unified Role System Integration
const { currentProfile } = useOptimizedRoleSystem()
const { userFullName, user } = useUserContext()
const { t } = useRoleAwareI18n()

// Feature flag: determine whether to use unified role system
const useUnifiedRoles = computed(() => {
  // Fallback to legacy system for now due to TypeScript compatibility issues
  // This will be enabled once the unified role system is fully stable
  return false
})

const router = useRouter()
const route = useRoute()
const { t: i18nT } = useI18n()

// Frontend form interface (without propertyId which is handled by backend)
interface MaintenanceRequestForm {
  title: string
  description: string
  category: string
  priority: string
  location: string
  phoneNumber?: string
  preferredContactMethod: string
  preferredTimeSlots: string[]
  permissionToEnter: boolean
  images: File[]
}

// Form state  
const form = reactive<MaintenanceRequestForm>({
  title: '',
  description: '',
  category: '',
  priority: '',
  location: '',
  phoneNumber: '',
  preferredContactMethod: 'email',
  preferredTimeSlots: [],
  permissionToEnter: false,
  images: []
})

// UI state
const isSubmitting = ref(false)
const submitSuccess = ref(false)
const error = ref('')
const fileInput = ref<HTMLInputElement>()
const imagePreview = ref<Array<{ url: string; name: string; file: File }>>([])

// Property/Lease state
const selectedLeaseId = ref<string>('')
const activeLeases = ref<any[]>([])
const propertyLoading = ref(false)
const propertyError = ref('')

// Computed property to get the selected property ID from the selected lease
const selectedPropertyId = computed(() => {
  const lease = activeLeases.value.find(l => l.id === selectedLeaseId.value)
  return lease?.propertyId || ''
})

// Time slots for scheduling
const timeSlots = [
  'morning',
  'afternoon', 
  'evening',
  'flexible'
]

// Fetch user's active leases for property selection
const fetchUserProperty = async () => {
  try {
    propertyLoading.value = true
    propertyError.value = ''

    const leases = await loadMyActiveLeases()

    if (leases.length > 0) {
      activeLeases.value = leases

      // Auto-select if only one lease
      if (leases.length === 1) {
        selectedLeaseId.value = leases[0].id
      }

      // If leaseId in query param, pre-select it
      const leaseIdFromQuery = route.query.leaseId as string
      if (leaseIdFromQuery) {
        const matchingLease = leases.find(l => l.id === leaseIdFromQuery)
        if (matchingLease) {
          selectedLeaseId.value = matchingLease.id
          console.log('Pre-selected lease from query param:', selectedLeaseId.value)
        } else {
          console.warn(`Query param leaseId ${leaseIdFromQuery} not found in active leases`)
        }
      }
    } else {
      propertyError.value = 'No active leases found. Please contact your property manager.'
      console.warn('No active leases found for user')
    }
  } catch (error: any) {
    console.error('Error fetching active leases:', error)
    propertyError.value = 'Unable to load your leases. Please try again.'
  } finally {
    propertyLoading.value = false
  }
}

// Handle file selection
const handleFileSelect = (event: Event) => {
  const target = event.target as HTMLInputElement
  const files = target.files
  
  if (files) {
    Array.from(files).forEach(file => {
      if (file.type.startsWith('image/')) {
        const url = URL.createObjectURL(file)
        imagePreview.value.push({
          url,
          name: file.name,
          file
        })
      }
    })
  }
}

// Remove image from preview
const removeImage = (index: number) => {
  const removed = imagePreview.value.splice(index, 1)[0]
  URL.revokeObjectURL(removed.url)
}

// Submit maintenance request
const submitRequest = async () => {
  try {
    isSubmitting.value = true
    error.value = ''

    // Validate property/lease selection
    if (!selectedLeaseId.value) {
      error.value = 'Please select a property/lease for this maintenance request.'
      return
    }

    // Get the selected lease and validate property ID
    const selectedLease = activeLeases.value.find(l => l.id === selectedLeaseId.value)
    if (!selectedLease || !selectedLease.propertyId) {
      error.value = 'Unable to find property information. Please try again.'
      return
    }

    // The server derives the requestor from the signed-in renter and checks the unit is theirs.
    const payload: RenterCreateMaintenancePayload = {
      property_id: selectedLease.propertyId,
      ...(selectedLease.unitId ? { unit_id: selectedLease.unitId } : {}),
      title: form.title.trim(),
      description: form.description.trim(),
      category: form.category,
      priority: form.priority,
      location: form.location.trim(),
      contact_info: {
        name: userFullName?.value || '',
        email: user?.value?.email || '',
        phone: form.phoneNumber || '',
        preferred_contact: form.preferredContactMethod || 'email'
      }
    }

    const photos = imagePreview.value.map((img) => img.file).filter((f): f is File => f instanceof File)
    await renterMaintenanceApi.submitRequest(payload, photos)

    submitSuccess.value = true
    
    // Reset form
    Object.assign(form, {
      title: '',
      description: '',
      category: '',
      priority: '',
      location: '',
      phoneNumber: '',
      preferredContactMethod: 'email',
      preferredTimeSlots: [],
      permissionToEnter: false,
      images: []
    })
    
    // Clear image previews
    imagePreview.value.forEach(img => URL.revokeObjectURL(img.url))
    imagePreview.value = []
    
    if (fileInput.value) {
      fileInput.value.value = ''
    }

    // Redirect to renter dashboard after 3 seconds
    setTimeout(() => {
      router.push({ name: 'renter-dashboard' })
    }, 3000)

  } catch (err: any) {
    console.error('Error submitting maintenance request:', err)
    error.value = apiErrorMessage(err, i18nT, 'maintenanceRequest.error.generic')
  } finally {
    isSubmitting.value = false
  }
}

// Initialize component
onMounted(async () => {
  // Fetch user's property from their active lease
  await fetchUserProperty()
  
  // Cleanup URLs on unmount
  return () => {
    imagePreview.value.forEach(img => URL.revokeObjectURL(img.url))
  }
})
</script>