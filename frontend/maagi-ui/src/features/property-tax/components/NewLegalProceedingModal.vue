<template>
  <TransitionRoot appear :show="isOpen" as="template">
    <Dialog as="div" class="relative z-50" @close="handleClose">
      <TransitionChild
        as="template"
        enter="duration-300 ease-out"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="duration-200 ease-in"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-black/30" />
      </TransitionChild>

      <div class="fixed inset-0 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4">
          <TransitionChild
            as="template"
            enter="duration-300 ease-out"
            enter-from="opacity-0 scale-95"
            enter-to="opacity-100 scale-100"
            leave="duration-200 ease-in"
            leave-from="opacity-100 scale-100"
            leave-to="opacity-0 scale-95"
          >
            <DialogPanel class="w-full max-w-lg transform overflow-hidden rounded-lg bg-white shadow-xl transition-all">
              <!-- Header -->
              <div class="border-b border-gray-200 px-6 py-4">
                <div class="flex items-center justify-between">
                  <DialogTitle class="text-lg font-medium text-gray-900">
                    New Legal Proceeding
                  </DialogTitle>
                  <button @click="handleClose" class="text-gray-400 hover:text-gray-500">
                    <XMarkIcon class="h-5 w-5" />
                  </button>
                </div>
              </div>

              <!-- Content -->
              <div class="px-6 py-4">
                <form @submit.prevent="handleSubmit" class="space-y-4">
                  <!-- Property/Owner Selection -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">
                      Property / Owner
                    </label>
                    <select v-model="form.taxAccountId" class="input w-full" required>
                      <option value="">Select Property...</option>
                      <option v-for="account in taxAccounts" :key="account.id" :value="account.id">
                        {{ account.ownerName }} - {{ account.propertyName }}
                      </option>
                    </select>
                  </div>

                  <!-- Proceeding Type -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">
                      Proceeding Type
                    </label>
                    <div class="space-y-2">
                      <label
                        v-for="pType in proceedingTypes"
                        :key="pType.value"
                        class="flex items-start p-3 border rounded-lg cursor-pointer"
                        :class="form.type === pType.value ? 'border-blue-500 bg-blue-50' : 'border-gray-200 hover:bg-gray-50'"
                      >
                        <input
                          type="radio"
                          v-model="form.type"
                          :value="pType.value"
                          class="mt-0.5 mr-3"
                        >
                        <div class="flex-1">
                          <div class="flex items-center">
                            <span class="mr-2">{{ pType.icon }}</span>
                            <span class="text-sm font-medium text-gray-900">{{ pType.label }}</span>
                            <span class="ml-2 text-xs text-gray-500">({{ pType.french }})</span>
                          </div>
                          <p class="text-xs text-gray-500 mt-0.5">{{ pType.description }}</p>
                        </div>
                      </label>
                    </div>
                  </div>

                  <!-- Amount -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">
                      Amount Concerned
                    </label>
                    <div class="relative">
                      <input
                        v-model.number="form.amount"
                        type="number"
                        min="0"
                        step="1000"
                        class="input w-full pr-16"
                        placeholder="Enter amount"
                        required
                      >
                      <span class="absolute right-3 top-1/2 -translate-y-1/2 text-gray-500 text-sm">XOF</span>
                    </div>
                  </div>

                  <!-- Initiated Date -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">
                      Date Initiated
                    </label>
                    <input
                      v-model="form.initiatedDate"
                      type="date"
                      class="input w-full"
                      required
                    >
                  </div>

                  <!-- Reference Number -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">
                      Reference Number
                    </label>
                    <input
                      v-model="form.reference"
                      type="text"
                      class="input w-full"
                      placeholder="e.g., SOM-2025-0123"
                    >
                  </div>

                  <!-- Description -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">
                      Description
                    </label>
                    <textarea
                      v-model="form.description"
                      rows="2"
                      class="input w-full"
                      placeholder="Brief description of the proceeding..."
                    ></textarea>
                  </div>

                  <!-- Notes -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">
                      Internal Notes
                    </label>
                    <textarea
                      v-model="form.notes"
                      rows="2"
                      class="input w-full"
                      placeholder="Any internal notes or follow-up actions..."
                    ></textarea>
                  </div>
                </form>
              </div>

              <!-- Footer -->
              <div class="border-t border-gray-200 px-6 py-4 bg-gray-50 flex justify-end space-x-3">
                <button @click="handleClose" class="btn-outline">
                  Cancel
                </button>
                <button
                  @click="handleSubmit"
                  :disabled="submitting || !isFormValid"
                  class="btn-primary"
                >
                  <span v-if="submitting" class="flex items-center">
                    <svg class="animate-spin h-4 w-4 mr-2" viewBox="0 0 24 24">
                      <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" fill="none" />
                      <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
                    </svg>
                    Saving...
                  </span>
                  <span v-else>
                    Create Proceeding
                  </span>
                </button>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionRoot,
  TransitionChild
} from '@headlessui/vue'
import { XMarkIcon } from '@heroicons/vue/24/outline'

const props = defineProps<{
  isOpen: boolean
}>()

const emit = defineEmits<{
  close: []
  success: []
}>()

// State
const submitting = ref(false)
const taxAccounts = ref<Array<{ id: string; ownerName: string; propertyName: string }>>([])

const form = ref({
  taxAccountId: '',
  type: '',
  amount: 0,
  initiatedDate: new Date().toISOString().split('T')[0],
  reference: '',
  description: '',
  notes: ''
})

// Proceeding types
const proceedingTypes = [
  { value: 'summons', label: 'Summons', french: 'Sommation', icon: '📋', description: 'Initial tax authority notice' },
  { value: 'free_summons', label: 'Free Summons', french: 'Sommation libre', icon: '📋', description: 'Informal notice' },
  { value: 'opposition', label: 'Opposition to Rent', french: 'Opposition au loyer', icon: '🚫', description: 'Rent seizure order' },
  { value: 'closure', label: 'Closure Notice', french: 'Avis de fermeture', icon: '🔒', description: 'Property closure threat' },
  { value: 'seizure', label: 'Seizure', french: 'Saisie', icon: '⚖️', description: 'Asset seizure' }
]

// Computed
const isFormValid = computed(() => {
  return form.value.taxAccountId && form.value.type && form.value.amount > 0 && form.value.initiatedDate
})

// Methods
function handleClose() {
  if (!submitting.value) {
    emit('close')
  }
}

async function handleSubmit() {
  if (!isFormValid.value) return

  submitting.value = true
  try {
    // TODO: Replace with actual API call
    // await propertyTaxApi.createLegalProceeding(form.value)
    console.log('Creating legal proceeding:', form.value)

    // Simulate API delay
    await new Promise(resolve => setTimeout(resolve, 500))

    emit('success')
    handleClose()
  } catch (error) {
    console.error('Failed to create legal proceeding:', error)
    // TODO: Show error notification
  } finally {
    submitting.value = false
  }
}

async function fetchTaxAccounts() {
  try {
    // TODO: Replace with actual API call
    // For now, using mock data
    taxAccounts.value = [
      { id: '1', ownerName: 'KOUAME Jean', propertyName: 'Villa Cocody' },
      { id: '2', ownerName: 'TRAORE Marie', propertyName: 'Apt Plateau' },
      { id: '3', ownerName: 'DIALLO Ahmed', propertyName: 'Duplex Marcory' },
      { id: '4', ownerName: 'KONE Mariam', propertyName: 'Villa Yopougon' },
      { id: '5', ownerName: 'SOW Ibrahim', propertyName: 'Local Adjame' }
    ]
  } catch (error) {
    console.error('Failed to fetch tax accounts:', error)
  }
}

// Reset form when modal opens
watch(() => props.isOpen, (isOpen) => {
  if (isOpen) {
    form.value = {
      taxAccountId: '',
      type: '',
      amount: 0,
      initiatedDate: new Date().toISOString().split('T')[0],
      reference: '',
      description: '',
      notes: ''
    }
    fetchTaxAccounts()
  }
})

// Lifecycle
onMounted(() => {
  if (props.isOpen) {
    fetchTaxAccounts()
  }
})
</script>
