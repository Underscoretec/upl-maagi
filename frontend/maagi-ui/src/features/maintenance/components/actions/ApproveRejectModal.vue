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
          <!-- Approve Mode -->
          <template v-if="mode === 'approve'">
            <div class="flex items-center mb-4">
              <div class="flex-shrink-0 h-10 w-10 rounded-full bg-green-100 flex items-center justify-center">
                <CheckIcon class="h-6 w-6 text-green-600" />
              </div>
              <h3 class="ml-3 text-lg font-medium text-gray-900">
                {{ $t('maintenance.agency.modals.approve.title') }}
              </h3>
            </div>
            <p class="text-sm text-gray-500 mb-4">
              {{ $t('maintenance.agency.modals.approve.description') }}
            </p>
            <div class="space-y-4">
              <div>
                <label class="block text-sm font-medium text-gray-700">
                  {{ $t('maintenance.agency.modals.approve.notes') }}
                </label>
                <textarea
                  v-model="form.notes"
                  rows="3"
                  class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-green-500 focus:ring-green-500 sm:text-sm"
                  :placeholder="$t('maintenance.agency.modals.approve.notes')"
                ></textarea>
              </div>
              <div>
                <label class="block text-sm font-medium text-gray-700">
                  {{ $t('maintenance.agency.modals.approve.estimatedCost') }}
                </label>
                <div class="mt-1 relative rounded-md shadow-sm">
                  <input
                    v-model.number="form.estimatedCost"
                    type="number"
                    :step="costStep"
                    min="0"
                    class="block w-full pr-16 rounded-md border-gray-300 shadow-sm focus:border-green-500 focus:ring-green-500 sm:text-sm"
                    :placeholder="costPlaceholder"
                  />
                  <div class="absolute inset-y-0 right-0 pr-3 flex items-center pointer-events-none">
                    <span class="text-gray-500 sm:text-sm">{{ currencyCode }}</span>
                  </div>
                </div>
              </div>
              <div>
                <label class="block text-sm font-medium text-gray-700">
                  {{ $t('maintenance.agency.modals.approve.priorityOverride') }}
                </label>
                <select
                  v-model="form.priorityOverride"
                  class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-green-500 focus:ring-green-500 sm:text-sm"
                >
                  <option value="">{{ $t('common.noChange') }}</option>
                  <option value="urgent">{{ $t('maintenance.urgent') }}</option>
                  <option value="high">{{ $t('maintenance.high') }}</option>
                  <option value="medium">{{ $t('maintenance.medium') }}</option>
                  <option value="low">{{ $t('maintenance.low') }}</option>
                </select>
              </div>
            </div>
          </template>

          <!-- Reject Mode -->
          <template v-else>
            <div class="flex items-center mb-4">
              <div class="flex-shrink-0 h-10 w-10 rounded-full bg-red-100 flex items-center justify-center">
                <XMarkIcon class="h-6 w-6 text-red-600" />
              </div>
              <h3 class="ml-3 text-lg font-medium text-gray-900">
                {{ $t('maintenance.agency.modals.reject.title') }}
              </h3>
            </div>
            <p class="text-sm text-gray-500 mb-4">
              {{ $t('maintenance.agency.modals.reject.description') }}
            </p>
            <div class="space-y-4">
              <div>
                <label class="block text-sm font-medium text-gray-700">
                  {{ $t('maintenance.agency.modals.reject.reason') }} *
                </label>
                <textarea
                  v-model="form.reason"
                  rows="3"
                  required
                  :placeholder="$t('maintenance.agency.modals.reject.reasonPlaceholder')"
                  class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-red-500 focus:ring-red-500 sm:text-sm"
                ></textarea>
              </div>
              <div>
                <label class="block text-sm font-medium text-gray-700">
                  {{ $t('maintenance.agency.modals.reject.suggestedAction') }}
                </label>
                <input
                  v-model="form.suggestedAction"
                  type="text"
                  class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-red-500 focus:ring-red-500 sm:text-sm"
                  :placeholder="$t('maintenance.agency.modals.reject.suggestedAction')"
                />
              </div>
            </div>
          </template>

          <!-- File Attachments (both modes) -->
          <div class="mt-4 space-y-2">
            <label class="block text-sm font-medium text-gray-700">
              {{ $t('maintenance.agency.modals.attachFiles', 'Pièces jointes (optionnel)') }}
            </label>
            <div
              class="border-2 border-dashed border-gray-300 rounded-lg p-4 text-center hover:border-blue-400 transition-colors cursor-pointer"
              :class="{ 'border-blue-400 bg-blue-50': isDragging }"
              @click="($refs.modalFileInput as HTMLInputElement)?.click()"
              @dragover.prevent="isDragging = true"
              @dragleave="isDragging = false"
              @drop.prevent="handleDrop"
            >
              <input
                ref="modalFileInput"
                type="file"
                multiple
                accept="image/*,.pdf,.heic"
                class="hidden"
                @change="handleFileChange"
              />
              <p class="text-sm text-gray-500">{{ $t('maintenance.agency.modals.dropFiles', 'Glissez-déposez ou cliquez pour ajouter') }}</p>
              <p class="text-xs text-gray-400 mt-1">{{ $t('maintenance.agency.modals.maxFileSize', 'Max. 5 fichiers, 10 Mo chacun') }}</p>
            </div>
            <div v-if="selectedFiles.length > 0" class="flex flex-wrap gap-2 mt-2">
              <div
                v-for="(file, index) in selectedFiles"
                :key="index"
                class="flex items-center gap-1 bg-gray-100 rounded-full px-3 py-1 text-xs text-gray-700"
              >
                <span class="truncate max-w-[120px]">{{ file.name }}</span>
                <button type="button" @click="selectedFiles.splice(index, 1)" class="text-gray-400 hover:text-red-500 ml-1">&times;</button>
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
              :class="[
                'px-4 py-2 text-sm font-medium rounded-md text-white focus:outline-none focus:ring-2 focus:ring-offset-2 disabled:opacity-50 disabled:cursor-not-allowed',
                mode === 'approve'
                  ? 'bg-green-600 hover:bg-green-700 focus:ring-green-500'
                  : 'bg-red-600 hover:bg-red-700 focus:ring-red-500'
              ]"
            >
              <span v-if="loading" class="flex items-center">
                <svg class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24">
                  <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                  <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                </svg>
                {{ $t('common.processing') }}
              </span>
              <span v-else>
                {{ mode === 'approve' ? $t('maintenance.agency.modals.approve.confirm') : $t('maintenance.agency.modals.reject.confirm') }}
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
import { CheckIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import type { ApproveRequestPayload, RejectRequestPayload, MaintenancePriority } from '../../types/maintenance'
import { getDefaultCurrency } from '@/utils/currency'

const zeroCurrencies = new Set(['XOF','XAF','JPY','KRW','VND','CLP','ISK','UGX','RWF','GNF','BIF','DJF','KMF','MGA','PYG','VUV'])

const props = withDefaults(defineProps<{
  modelValue: boolean
  mode: 'approve' | 'reject'
  requestId: string
  loading?: boolean
  currencyCode?: string
}>(), {
  currencyCode: getDefaultCurrency()
})

const isZeroDecimal = computed(() => zeroCurrencies.has(props.currencyCode))
const costStep = computed(() => isZeroDecimal.value ? '1' : '0.01')
const costPlaceholder = computed(() => isZeroDecimal.value ? '0' : '0.00')

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  'approve': [payload: ApproveRequestPayload]
  'reject': [payload: RejectRequestPayload]
}>()

const form = reactive({
  notes: '',
  estimatedCost: undefined as number | undefined,
  priorityOverride: '',
  reason: '',
  suggestedAction: ''
})

const selectedFiles = ref<File[]>([])
const isDragging = ref(false)

function handleFileChange(event: Event) {
  const input = event.target as HTMLInputElement
  if (input.files) addFiles(Array.from(input.files))
  input.value = '' // Reset so same file can be re-selected
}

function handleDrop(event: DragEvent) {
  isDragging.value = false
  if (event.dataTransfer?.files) addFiles(Array.from(event.dataTransfer.files))
}

function addFiles(files: File[]) {
  const maxFiles = 5
  const maxSize = 10 * 1024 * 1024
  for (const file of files) {
    if (selectedFiles.value.length >= maxFiles) break
    if (file.size > maxSize) continue
    selectedFiles.value.push(file)
  }
}

const isValid = computed(() => {
  if (props.mode === 'approve') {
    return true // Notes and cost are optional for approval
  }
  return !!form.reason.trim()
})

function close() {
  emit('update:modelValue', false)
  resetForm()
}

function submit() {
  const files = selectedFiles.value.length > 0 ? [...selectedFiles.value] : undefined
  if (props.mode === 'approve') {
    emit('approve', {
      requestId: props.requestId,
      notes: form.notes || undefined,
      estimatedCost: form.estimatedCost,
      priorityOverride: (form.priorityOverride || undefined) as MaintenancePriority | undefined,
      files
    })
  } else {
    emit('reject', {
      requestId: props.requestId,
      reason: form.reason,
      suggestedAction: form.suggestedAction || undefined,
      files
    })
  }
}

function resetForm() {
  form.notes = ''
  form.estimatedCost = undefined
  form.priorityOverride = ''
  form.reason = ''
  form.suggestedAction = ''
  selectedFiles.value = []
}

watch(() => props.modelValue, (value) => {
  if (!value) {
    resetForm()
  }
})
</script>
