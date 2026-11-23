<template>
  <TransitionRoot as="template" :show="true">
    <Dialog as="div" class="relative z-50" @close="$emit('close')">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-black bg-opacity-25 transition-opacity" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4 text-center">
          <TransitionChild
            as="template"
            enter="ease-out duration-300"
            enter-from="opacity-0 scale-95"
            enter-to="opacity-100 scale-100"
            leave="ease-in duration-200"
            leave-from="opacity-100 scale-100"
            leave-to="opacity-0 scale-95"
          >
            <DialogPanel class="w-full max-w-2xl transform rounded-2xl bg-white p-6 text-left align-middle shadow-xl transition-all">
              <div class="flex items-center justify-between mb-6">
                <DialogTitle as="h3" class="text-lg font-medium leading-6 text-gray-900">
                  {{ $t('renter.maintenance.form.title') }}
                </DialogTitle>
                <button
                  @click="$emit('close')"
                  class="text-gray-400 hover:text-gray-600"
                >
                  <XMarkIcon class="h-6 w-6" />
                </button>
              </div>

              <form @submit.prevent="submitRequest">
                <div class="space-y-6">
                  <!-- Property/Lease Selection -->
                  <div>
                    <label for="lease-selection" class="block text-sm font-medium text-gray-700 mb-2">
                      Property / Lease <span class="text-red-500">*</span>
                    </label>
                    <select
                      id="lease-selection"
                      v-model="selectedLeaseId"
                      required
                      :disabled="propertyLoading || activeLeases.length === 0"
                      class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent disabled:opacity-50 disabled:cursor-not-allowed"
                    >
                      <option value="" disabled>
                        {{ propertyLoading ? 'Loading properties...' : 'Select a property/lease' }}
                      </option>
                      <option
                        v-for="lease in activeLeases"
                        :key="lease.id"
                        :value="lease.id"
                      >
                        {{ lease.propertyName || lease.propertyAddress || `Property ${lease.propertyId?.slice(-8)}` }}<template v-if="lease.unitNumber"> – {{ lease.unitNumber }}</template> ({{ lease.leaseNumber || `Lease #${lease.id?.slice(0, 8)}` }})
                      </option>
                    </select>

                    <p v-if="selectedPropertyId" class="mt-1 text-sm text-gray-500">
                      Selected: {{ activeLeases.find(l => l.id === selectedLeaseId)?.propertyAddress || 'Address not available' }}
                    </p>

                    <p v-if="propertyError" class="mt-1 text-sm text-red-500">
                      {{ propertyError }}
                    </p>

                    <p v-else-if="!propertyLoading && activeLeases.length === 0" class="mt-1 text-sm text-red-500">
                      No active leases found. Please contact your property manager.
                    </p>
                  </div>

                  <!-- Title -->
                  <div>
                    <label for="title" class="block text-sm font-medium text-gray-700">
                      {{ $t('renter.maintenance.form.requestTitle') }}
                    </label>
                    <input
                      id="title"
                      v-model="formData.title"
                      type="text"
                      :placeholder="$t('renter.maintenance.form.titlePlaceholder')"
                      class="mt-1 block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                      required
                    />
                  </div>

                  <!-- Description -->
                  <div>
                    <label for="description" class="block text-sm font-medium text-gray-700">
                      {{ $t('renter.maintenance.form.description') }}
                    </label>
                    <textarea
                      id="description"
                      v-model="formData.description"
                      rows="4"
                      :placeholder="$t('renter.maintenance.form.descriptionPlaceholder')"
                      class="mt-1 block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                      required
                    ></textarea>
                  </div>

                  <!-- Category and Priority -->
                  <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                    <div>
                      <label for="category" class="block text-sm font-medium text-gray-700">
                        {{ $t('renter.maintenance.form.category') }}
                      </label>
                      <select
                        id="category"
                        v-model="formData.category"
                        class="mt-1 block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                        required
                      >
                        <option value="">{{ $t('renter.maintenance.form.selectCategory') }}</option>
                        <option value="plumbing">{{ $t('renter.maintenance.categories.plumbing') }}</option>
                        <option value="electrical">{{ $t('renter.maintenance.categories.electrical') }}</option>
                        <option value="hvac">{{ $t('renter.maintenance.categories.hvac') }}</option>
                        <option value="general">{{ $t('renter.maintenance.categories.general') }}</option>
                      </select>
                    </div>

                    <div>
                      <label for="priority" class="block text-sm font-medium text-gray-700">
                        {{ $t('renter.maintenance.form.priority') }}
                      </label>
                      <select
                        id="priority"
                        v-model="formData.priority"
                        class="mt-1 block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                        required
                      >
                        <option value="">{{ $t('renter.maintenance.form.selectPriority') }}</option>
                        <option value="low">{{ $t('renter.maintenance.priority.low') }}</option>
                        <option value="medium">{{ $t('renter.maintenance.priority.medium') }}</option>
                        <option value="high">{{ $t('renter.maintenance.priority.high') }}</option>
                        <option value="urgent">{{ $t('renter.maintenance.priority.urgent') }}</option>
                      </select>
                    </div>
                  </div>

                  <!-- Location -->
                  <div>
                    <label for="location" class="block text-sm font-medium text-gray-700">
                      {{ $t('renter.maintenance.form.location') }}
                    </label>
                    <input
                      id="location"
                      v-model="formData.location.specific_location"
                      type="text"
                      :placeholder="$t('renter.maintenance.form.locationPlaceholder')"
                      class="mt-1 block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                      required
                    />
                  </div>

                  <!-- Emergency Checkbox -->
                  <div class="flex items-center">
                    <input
                      id="is-emergency"
                      v-model="formData.is_emergency"
                      type="checkbox"
                      class="h-4 w-4 text-blue-600 focus:ring-blue-500 border-gray-300 rounded"
                    />
                    <label for="is-emergency" class="ml-2 block text-sm text-gray-900">
                      {{ $t('renter.maintenance.form.isEmergency') }}
                    </label>
                  </div>

                  <!-- File Upload -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700">
                      {{ $t('renter.maintenance.form.attachments') }}
                    </label>
                    <div class="mt-1 flex justify-center px-6 pt-5 pb-6 border-2 border-gray-300 border-dashed rounded-md">
                      <div class="space-y-1 text-center">
                        <svg class="mx-auto h-12 w-12 text-gray-400" stroke="currentColor" fill="none" viewBox="0 0 48 48">
                          <path d="M28 8H12a4 4 0 00-4 4v20m32-12v8m0 0v8a4 4 0 01-4 4H12a4 4 0 01-4-4v-4m32-4l-3.172-3.172a4 4 0 00-5.656 0L28 28M8 32l9.172-9.172a4 4 0 015.656 0L28 28m0 0l4 4m4-24h8m-4-4v8m-12 4h.02" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" />
                        </svg>
                        <div class="flex text-sm text-gray-600">
                          <label for="file-upload" class="relative cursor-pointer bg-white rounded-md font-medium text-blue-600 hover:text-blue-500 focus-within:outline-none focus-within:ring-2 focus-within:ring-offset-2 focus-within:ring-blue-500">
                            <span>{{ $t('common.uploadFile') }}</span>
                            <input id="file-upload" name="file-upload" type="file" class="sr-only" multiple accept="image/*" @change="handleFileUpload" />
                          </label>
                          <p class="pl-1">{{ $t('common.dragDrop') }}</p>
                        </div>
                        <p class="text-xs text-gray-500">PNG, JPG, GIF up to 10MB</p>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Form Actions -->
                <div class="mt-6 flex items-center justify-end space-x-3">
                  <button
                    type="button"
                    @click="$emit('close')"
                    class="inline-flex justify-center rounded-md border border-gray-300 bg-white px-4 py-2 text-sm font-medium text-gray-700 shadow-sm hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2"
                  >
                    {{ $t('renter.maintenance.form.cancel') }}
                  </button>
                  <button
                    type="submit"
                    :disabled="submitting || propertyLoading || !selectedLeaseId"
                    class="inline-flex justify-center rounded-md border border-transparent bg-blue-600 px-4 py-2 text-sm font-medium text-white shadow-sm hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2 disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    <div v-if="submitting" class="flex items-center">
                      <div class="animate-spin h-4 w-4 border-2 border-white border-t-transparent rounded-full mr-2"></div>
                      {{ $t('renter.maintenance.form.submitting') }}
                    </div>
                    <span v-else>{{ $t('renter.maintenance.form.submit') }}</span>
                  </button>
                </div>
              </form>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { getDefaultCurrency } from '@/utils/currency'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionChild,
  TransitionRoot
} from '@headlessui/vue'
import { XMarkIcon } from '@heroicons/vue/24/outline'
import { useMaintenance } from '../../composables/useMaintenance'
import { loadMyActiveLeases } from '@/features/renters/composables/myActiveLeases'
import { useUserContext } from '@/composables/useUserContext'
import type { MaintenanceRequestFormData, MaintenanceRequest } from '@/types/maintenance'

interface Emits {
  (event: 'close'): void
  (event: 'success', request: MaintenanceRequest): void
}

const emit = defineEmits<Emits>()

const { createMaintenanceRequest } = useMaintenance()
const { user, userFullName } = useUserContext()

const submitting = ref(false)

// Property/Lease selection state
const selectedLeaseId = ref<string>('')
const activeLeases = ref<any[]>([])
const propertyLoading = ref(false)
const propertyError = ref('')

// Computed property to get the selected property ID from the selected lease
const selectedPropertyId = computed(() => {
  const lease = activeLeases.value.find(l => l.id === selectedLeaseId.value)
  return lease?.propertyId || ''
})

const formData = reactive<MaintenanceRequestFormData>({
  title: '',
  description: '',
  category: 'general',
  priority: 'medium',
  location: {
    specific_location: '',
    access_instructions: '',
    additional_notes: ''
  },
  contacts: [],
  availability_notes: '',
  is_emergency: false,
  attachments: [],
  estimated_cost: 0,
  currency: getDefaultCurrency()
})

// Fetch user's active leases for property selection
const fetchUserProperty = async () => {
  try {
    propertyLoading.value = true
    propertyError.value = ''

    // The renter's own active leases (renter portal API; the agency /leases list is forbidden to renters).
    const leases = await loadMyActiveLeases()

    if (leases.length > 0) {
      activeLeases.value = leases

      // Auto-select if only one lease
      if (leases.length === 1) {
        selectedLeaseId.value = leases[0].id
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

const handleFileUpload = (event: Event) => {
  const target = event.target as HTMLInputElement
  if (target.files) {
    formData.attachments = Array.from(target.files)
  }
}

const submitRequest = async () => {
  submitting.value = true
  try {
    // Validate property/lease selection
    if (!selectedLeaseId.value) {
      propertyError.value = 'Please select a property/lease for this maintenance request.'
      submitting.value = false
      return
    }

    // Get the selected lease and validate property ID
    const selectedLease = activeLeases.value.find(l => l.id === selectedLeaseId.value)
    if (!selectedLease || !selectedLease.propertyId) {
      propertyError.value = 'Unable to find property information. Please try again.'
      submitting.value = false
      return
    }

    // Add property_id to formData before submission
    const requestData = {
      ...formData,
      property_id: selectedLease.propertyId,
      ...(selectedLease.unitId ? { unit_id: selectedLease.unitId } : {}),
    }

    console.log('Submitting maintenance request with property ID:', requestData)
    const request = await createMaintenanceRequest(requestData as MaintenanceRequestFormData, {
      id: user.value?.id ?? '',
      name: userFullName.value || user.value?.email || '',
      email: user.value?.email ?? '',
    })
    emit('success', request)
  } catch (error) {
    console.error('Failed to submit request:', error)
  } finally {
    submitting.value = false
  }
}

// Initialize component - fetch active leases on mount
onMounted(async () => {
  await fetchUserProperty()
})
</script>

<style scoped>
@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

.animate-spin {
  animation: spin 1s linear infinite;
}
</style>