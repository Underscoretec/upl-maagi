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
          <div class="flex items-center mb-4">
            <div class="flex-shrink-0 h-10 w-10 rounded-full bg-orange-100 flex items-center justify-center">
              <ArrowPathIcon class="h-6 w-6 text-orange-600" />
            </div>
            <h3 class="ml-3 text-lg font-medium text-gray-900">
              {{ $t('maintenance.agency.modals.followUp.title') }}
            </h3>
          </div>
          <p class="text-sm text-gray-500 mb-4">
            {{ $t('maintenance.agency.modals.followUp.description') }}
          </p>

          <div class="space-y-4">
            <div>
              <label class="block text-sm font-medium text-gray-700">
                {{ $t('maintenance.agency.modals.followUp.reason') }} *
              </label>
              <textarea
                v-model="form.reason"
                rows="3"
                required
                :placeholder="$t('maintenance.agency.modals.followUp.reasonPlaceholder')"
                class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-orange-500 focus:ring-orange-500 sm:text-sm"
              ></textarea>
              <p class="mt-1 text-xs text-gray-500">
                {{ $t('maintenance.agency.modals.followUp.reasonHint') }}
              </p>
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
              class="px-4 py-2 bg-orange-600 text-white text-sm font-medium rounded-md hover:bg-orange-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-orange-500 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <span v-if="loading" class="flex items-center">
                <svg class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24">
                  <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                  <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                </svg>
                {{ $t('common.processing') }}
              </span>
              <span v-else>
                {{ $t('maintenance.agency.modals.followUp.confirm') }}
              </span>
            </button>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch } from 'vue'
import { ArrowPathIcon } from '@heroicons/vue/24/outline'

const props = defineProps<{
  modelValue: boolean
  requestId: string
  loading?: boolean
}>()

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  'confirm': [requestId: string, reason: string]
}>()

const form = reactive({
  reason: ''
})

const isValid = computed(() => {
  return !!form.reason.trim()
})

function close() {
  emit('update:modelValue', false)
  resetForm()
}

function submit() {
  if (!isValid.value) return
  emit('confirm', props.requestId, form.reason)
}

function resetForm() {
  form.reason = ''
}

watch(() => props.modelValue, (value) => {
  if (!value) {
    resetForm()
  }
})
</script>
