<template>
  <Teleport to="body">
    <div
      v-if="modelValue"
      class="fixed inset-0 z-50 overflow-y-auto"
      @click.self="close"
    >
      <div class="flex min-h-full items-center justify-center p-4">
        <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity"></div>
        <div class="relative bg-white rounded-lg shadow-xl max-w-lg w-full p-6">
          <!-- Header -->
          <div class="flex items-center mb-4">
            <div class="flex-shrink-0 h-10 w-10 rounded-full bg-purple-100 flex items-center justify-center">
              <UserPlusIcon class="h-6 w-6 text-purple-600" />
            </div>
            <h3 class="ml-3 text-lg font-medium text-gray-900">
              {{ $t('maintenance.agency.modals.assign.title') }}
            </h3>
          </div>
          <p class="text-sm text-gray-500 mb-4">
            {{ $t('maintenance.agency.modals.assign.description') }}
          </p>

          <!-- Form -->
          <div class="space-y-4">
            <!-- Contractor Selection -->
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                {{ $t('maintenance.agency.modals.assign.selectContractor') }} *
              </label>

              <!-- Loading state -->
              <div v-if="contractorsLoading" class="flex items-center justify-center py-8">
                <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-purple-600"></div>
              </div>

              <!-- No contractors -->
              <div
                v-else-if="!contractors.length"
                class="text-center py-8 text-gray-500"
              >
                <UserIcon class="h-12 w-12 mx-auto text-gray-300" />
                <p class="mt-2 text-sm">{{ $t('maintenance.agency.modals.assign.noContractors') }}</p>
              </div>

              <!-- Contractor list -->
              <div v-else class="space-y-2 max-h-56 overflow-y-auto pr-1">
                <div
                  v-for="contractor in contractors"
                  :key="contractor.id"
                  @click="form.contractorId = contractor.id"
                  class="p-3 border rounded-lg cursor-pointer transition-all duration-150"
                  :class="[
                    form.contractorId === contractor.id
                      ? 'border-purple-500 bg-purple-50 ring-2 ring-purple-200'
                      : 'border-gray-200 hover:bg-gray-50 hover:border-gray-300'
                  ]"
                >
                  <div class="flex items-center justify-between">
                    <div class="flex items-center">
                      <div class="flex-shrink-0 h-10 w-10 bg-purple-100 rounded-full flex items-center justify-center">
                        <span class="text-sm font-medium text-purple-700">
                          {{ contractor.name.charAt(0) }}
                        </span>
                      </div>
                      <div class="ml-3">
                        <p class="text-sm font-medium text-gray-900">{{ contractor.name }}</p>
                        <p class="text-xs text-gray-500">{{ contractor.company }}</p>
                      </div>
                    </div>
                    <div class="text-right">
                      <div class="flex items-center">
                        <StarIcon class="h-4 w-4 text-yellow-400" />
                        <span class="text-sm text-gray-600 ml-1">{{ contractor.rating.toFixed(1) }}</span>
                      </div>
                      <p class="text-xs text-gray-500 mt-0.5">${{ contractor.hourlyRate }}/hr</p>
                    </div>
                  </div>

                  <!-- Contractor details (shown when selected) -->
                  <div
                    v-if="form.contractorId === contractor.id"
                    class="mt-3 pt-3 border-t border-purple-200 grid grid-cols-3 gap-2 text-xs"
                  >
                    <div>
                      <span class="text-gray-500">{{ $t('maintenance.agency.modals.assign.completedJobs') }}</span>
                      <p class="font-medium text-gray-900">{{ contractor.completedJobs }}</p>
                    </div>
                    <div>
                      <span class="text-gray-500">{{ $t('maintenance.agency.modals.assign.availability') }}</span>
                      <p class="font-medium" :class="contractor.available ? 'text-green-600' : 'text-yellow-600'">
                        {{ contractor.available ? 'Available' : 'Busy' }}
                      </p>
                    </div>
                    <div v-if="contractor.matchScore">
                      <span class="text-gray-500">{{ $t('maintenance.agency.modals.assign.matchScore') }}</span>
                      <p class="font-medium text-purple-600">{{ contractor.matchScore }}%</p>
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <!-- Scheduled Date -->
            <div>
              <label class="block text-sm font-medium text-gray-700">
                {{ $t('maintenance.agency.modals.assign.scheduledDate') }}
              </label>
              <input
                v-model="form.scheduledDate"
                type="date"
                :min="minDate"
                class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-purple-500 focus:ring-purple-500 sm:text-sm"
              />
            </div>

            <!-- Scheduled Time -->
            <div>
              <label class="block text-sm font-medium text-gray-700">
                {{ $t('maintenance.agency.modals.assign.scheduledTime') }}
              </label>
              <select
                v-model="form.scheduledTime"
                class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-purple-500 focus:ring-purple-500 sm:text-sm"
              >
                <option value="">{{ $t('common.selectTime') }}</option>
                <option value="morning">{{ $t('common.morning') }} (8AM - 12PM)</option>
                <option value="afternoon">{{ $t('common.afternoon') }} (12PM - 5PM)</option>
                <option value="evening">{{ $t('common.evening') }} (5PM - 8PM)</option>
              </select>
            </div>

            <!-- Estimated Cost -->
            <div>
              <label class="block text-sm font-medium text-gray-700">
                {{ $t('maintenance.agency.modals.assign.estimatedCost') }}
              </label>
              <div class="mt-1 relative rounded-md shadow-sm">
                <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
                  <span class="text-gray-500 sm:text-sm">$</span>
                </div>
                <input
                  v-model.number="form.estimatedCost"
                  type="number"
                  step="0.01"
                  min="0"
                  class="block w-full pl-7 rounded-md border-gray-300 shadow-sm focus:border-purple-500 focus:ring-purple-500 sm:text-sm"
                  placeholder="0.00"
                />
              </div>
            </div>

            <!-- Urgent Assignment -->
            <div class="flex items-center">
              <input
                v-model="form.isUrgent"
                type="checkbox"
                id="urgent-assignment"
                class="h-4 w-4 text-purple-600 focus:ring-purple-500 border-gray-300 rounded"
              />
              <label for="urgent-assignment" class="ml-2 text-sm text-gray-700">
                {{ $t('maintenance.agency.modals.assign.urgentAssignment') }}
              </label>
            </div>

            <!-- Notes -->
            <div>
              <label class="block text-sm font-medium text-gray-700">
                {{ $t('maintenance.agency.modals.assign.notes') }}
              </label>
              <textarea
                v-model="form.notes"
                rows="2"
                class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-purple-500 focus:ring-purple-500 sm:text-sm"
                :placeholder="$t('maintenance.agency.modals.assign.notes')"
              ></textarea>
            </div>
          </div>

          <!-- Actions -->
          <div class="mt-6 flex justify-end space-x-3">
            <button
              @click="close"
              class="px-4 py-2 text-sm font-medium text-gray-700 hover:text-gray-900 border border-gray-300 rounded-md hover:bg-gray-50"
            >
              {{ $t('common.cancel') }}
            </button>
            <button
              @click="submit"
              :disabled="loading || !form.contractorId"
              class="px-4 py-2 bg-purple-600 text-white text-sm font-medium rounded-md hover:bg-purple-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-purple-500 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <span v-if="loading" class="flex items-center">
                <svg class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24">
                  <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                  <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                </svg>
                {{ $t('common.processing') }}
              </span>
              <span v-else>
                {{ $t('maintenance.agency.modals.assign.confirm') }}
              </span>
            </button>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { reactive, computed, watch } from 'vue'
import { UserPlusIcon, UserIcon, StarIcon } from '@heroicons/vue/24/outline'
import type { AssignRequestPayload, ContractorOption } from '../../types/maintenance'

const props = defineProps<{
  modelValue: boolean
  requestId: string
  contractors: ContractorOption[]
  contractorsLoading?: boolean
  loading?: boolean
}>()

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  'assign': [payload: AssignRequestPayload]
}>()

const form = reactive({
  contractorId: '',
  scheduledDate: '',
  scheduledTime: '',
  estimatedCost: undefined as number | undefined,
  isUrgent: false,
  notes: ''
})

const minDate = computed(() => {
  const today = new Date()
  return today.toISOString().split('T')[0]
})

function close() {
  emit('update:modelValue', false)
  resetForm()
}

function submit() {
  emit('assign', {
    requestId: props.requestId,
    contractorId: form.contractorId,
    scheduledDate: form.scheduledDate || undefined,
    scheduledTimeSlot: form.scheduledTime || undefined,
    estimatedCost: form.estimatedCost,
    urgentAssignment: form.isUrgent,
    notes: form.notes || undefined
  })
}

function resetForm() {
  form.contractorId = ''
  form.scheduledDate = ''
  form.scheduledTime = ''
  form.estimatedCost = undefined
  form.isUrgent = false
  form.notes = ''
}

watch(() => props.modelValue, (value) => {
  if (!value) {
    resetForm()
  }
})
</script>
