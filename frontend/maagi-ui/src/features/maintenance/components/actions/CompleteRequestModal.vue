<template>
  <Teleport to="body">
    <div
      v-if="modelValue"
      class="fixed inset-0 z-50 overflow-y-auto"
      @click.self="close"
    >
      <div class="flex min-h-full items-center justify-center p-4">
        <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity"></div>
        <div class="relative bg-white rounded-lg shadow-xl max-w-md w-full p-6">
          <!-- Header -->
          <div class="flex items-center mb-4">
            <div class="flex-shrink-0 h-10 w-10 rounded-full bg-blue-100 flex items-center justify-center">
              <CheckCircleIcon class="h-6 w-6 text-blue-600" />
            </div>
            <h3 class="ml-3 text-lg font-medium text-gray-900">
              {{ $t('maintenance.agency.modals.complete.title') }}
            </h3>
          </div>
          <p class="text-sm text-gray-500 mb-4">
            {{ $t('maintenance.agency.modals.complete.description') }}
          </p>

          <!-- Form -->
          <div class="space-y-4">
            <!-- Completion Notes -->
            <div>
              <label class="block text-sm font-medium text-gray-700">
                {{ $t('maintenance.agency.modals.complete.completionNotes') }} *
              </label>
              <textarea
                v-model="form.completionNotes"
                rows="3"
                required
                :placeholder="$t('maintenance.agency.modals.complete.completionNotesPlaceholder')"
                class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
              ></textarea>
              <p class="mt-1 text-xs text-gray-500">
                {{ $t('common.required') }}
              </p>
            </div>

            <!-- Actual Cost -->
            <div>
              <label class="block text-sm font-medium text-gray-700">
                {{ $t('maintenance.agency.modals.complete.actualCost') }}
              </label>
              <div class="mt-1 relative rounded-md shadow-sm">
                <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
                  <span class="text-gray-500 sm:text-sm">$</span>
                </div>
                <input
                  v-model.number="form.actualCost"
                  type="number"
                  step="0.01"
                  min="0"
                  class="block w-full pl-7 rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                  placeholder="0.00"
                />
              </div>
              <p v-if="estimatedCost" class="mt-1 text-xs text-gray-500">
                {{ $t('maintenance.agency.detail.fields.estimatedCost') }}: ${{ estimatedCost.toFixed(2) }}
              </p>
            </div>

            <!-- Resolution Type -->
            <div>
              <label class="block text-sm font-medium text-gray-700">
                {{ $t('common.resolutionType') }}
              </label>
              <select
                v-model="form.resolutionType"
                class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
              >
                <option value="fixed">{{ $t('common.fixed') }}</option>
                <option value="replaced">{{ $t('common.replaced') }}</option>
                <option value="temporary_fix">{{ $t('common.temporaryFix') }}</option>
                <option value="unable_to_fix">{{ $t('common.unableToFix') }}</option>
              </select>
            </div>

            <!-- Requires Follow-up -->
            <div class="space-y-2">
              <div class="flex items-center">
                <input
                  v-model="form.requiresFollowUp"
                  type="checkbox"
                  id="requires-followup"
                  class="h-4 w-4 text-blue-600 focus:ring-blue-500 border-gray-300 rounded"
                />
                <label for="requires-followup" class="ml-2 text-sm text-gray-700">
                  {{ $t('maintenance.agency.modals.complete.requiresFollowUp') }}
                </label>
              </div>

              <div v-if="form.requiresFollowUp">
                <label class="block text-sm font-medium text-gray-700">
                  {{ $t('maintenance.agency.modals.complete.followUpNotes') }}
                </label>
                <textarea
                  v-model="form.followUpNotes"
                  rows="2"
                  class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                  :placeholder="$t('maintenance.agency.modals.complete.followUpNotes')"
                ></textarea>
              </div>
            </div>

            <!-- Satisfaction Rating (optional) -->
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                {{ $t('common.satisfactionRating') }}
              </label>
              <div class="flex items-center space-x-2">
                <button
                  v-for="rating in 5"
                  :key="rating"
                  type="button"
                  @click="form.satisfactionRating = rating"
                  class="focus:outline-none"
                >
                  <StarIcon
                    class="h-6 w-6 transition-colors"
                    :class="[
                      rating <= (form.satisfactionRating || 0)
                        ? 'text-yellow-400 fill-current'
                        : 'text-gray-300 hover:text-yellow-200'
                    ]"
                  />
                </button>
                <span v-if="form.satisfactionRating" class="text-sm text-gray-500 ml-2">
                  {{ form.satisfactionRating }}/5
                </span>
              </div>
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
              :disabled="loading || !isValid"
              class="px-4 py-2 bg-blue-600 text-white text-sm font-medium rounded-md hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <span v-if="loading" class="flex items-center">
                <svg class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24">
                  <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                  <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                </svg>
                {{ $t('common.processing') }}
              </span>
              <span v-else>
                {{ $t('maintenance.agency.modals.complete.confirm') }}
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
import { CheckCircleIcon, StarIcon } from '@heroicons/vue/24/outline'
import type { CompleteRequestPayload } from '../../types/maintenance'

const props = defineProps<{
  modelValue: boolean
  requestId: string
  estimatedCost?: number
  loading?: boolean
}>()

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  'complete': [payload: CompleteRequestPayload]
}>()

const form = reactive({
  completionNotes: '',
  actualCost: undefined as number | undefined,
  resolutionType: 'fixed',
  requiresFollowUp: false,
  followUpNotes: '',
  satisfactionRating: undefined as number | undefined
})

const isValid = computed(() => {
  return !!form.completionNotes.trim()
})

function close() {
  emit('update:modelValue', false)
  resetForm()
}

function submit() {
  emit('complete', {
    requestId: props.requestId,
    completionNotes: form.completionNotes,
    actualCost: form.actualCost,
    resolutionType: form.resolutionType,
    requiresFollowUp: form.requiresFollowUp,
    followUpNotes: form.followUpNotes || undefined,
    satisfactionRating: form.satisfactionRating
  })
}

function resetForm() {
  form.completionNotes = ''
  form.actualCost = undefined
  form.resolutionType = 'fixed'
  form.requiresFollowUp = false
  form.followUpNotes = ''
  form.satisfactionRating = undefined
}

watch(() => props.modelValue, (value) => {
  if (!value) {
    resetForm()
  }
})
</script>
