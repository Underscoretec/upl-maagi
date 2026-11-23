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
            <div
              class="flex-shrink-0 h-10 w-10 rounded-full flex items-center justify-center"
              :class="iconBgClass"
            >
              <component :is="icon" class="h-6 w-6" :class="iconColorClass" />
            </div>
            <h3 class="ml-3 text-lg font-medium text-gray-900">
              {{ title }}
            </h3>
          </div>
          <p class="text-sm text-gray-500 mb-4">
            {{ description }}
          </p>

          <!-- File Attachments (for assessment/estimation) -->
          <div v-if="showFileUpload" class="mb-4 space-y-2">
            <label class="block text-sm font-medium text-gray-700">
              {{ $t('maintenance.agency.modals.attachFiles') }}
            </label>
            <div
              class="border-2 border-dashed border-gray-300 rounded-lg p-4 text-center hover:border-indigo-400 transition-colors cursor-pointer"
              :class="{ 'border-indigo-400 bg-indigo-50': isDragging }"
              @click="($refs.transitionFileInput as HTMLInputElement)?.click()"
              @dragover.prevent="isDragging = true"
              @dragleave="isDragging = false"
              @drop.prevent="handleDrop"
            >
              <input
                ref="transitionFileInput"
                type="file"
                multiple
                accept="image/*,.pdf,.heic,.doc,.docx,.xls,.xlsx"
                class="hidden"
                @change="handleFileChange"
              />
              <p class="text-sm text-gray-500">{{ $t('maintenance.agency.modals.dropFiles') }}</p>
              <p class="text-xs text-gray-400 mt-1">{{ $t('maintenance.agency.modals.maxFileSize') }}</p>
            </div>
            <div v-if="selectedFiles.length > 0" class="flex flex-wrap gap-2">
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
              :disabled="loading"
              :class="[
                'px-4 py-2 text-sm font-medium rounded-md text-white focus:outline-none focus:ring-2 focus:ring-offset-2 disabled:opacity-50 disabled:cursor-not-allowed',
                buttonClass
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
                {{ confirmText }}
              </span>
            </button>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  PlayIcon,
  ClipboardDocumentCheckIcon,
  ArrowPathIcon,
  WrenchIcon
} from '@heroicons/vue/24/outline'
import type { TransitionAction } from '../../types/maintenance'

const { t } = useI18n()

const props = defineProps<{
  modelValue: boolean
  action: TransitionAction
  requestId: string
  loading?: boolean
}>()

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  'confirm': [requestId: string, files?: File[]]
}>()

// File upload state
const selectedFiles = ref<File[]>([])
const isDragging = ref(false)

// Show file upload for assessment and approval-like transitions
const showFileUpload = computed(() =>
  ['start_assessment', 'start_review'].includes(props.action)
)

function handleFileChange(event: Event) {
  const input = event.target as HTMLInputElement
  if (input.files) addFiles(Array.from(input.files))
  input.value = ''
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

watch(() => props.modelValue, (open) => {
  if (!open) selectedFiles.value = []
})

// Map actions to icons and styles
const actionConfig = computed(() => {
  const configs: Record<TransitionAction, {
    titleKey: string
    descriptionKey: string
    icon: any
    iconBgClass: string
    iconColorClass: string
    buttonClass: string
  }> = {
    start_review: {
      titleKey: 'maintenance.agency.actions.startReview',
      descriptionKey: 'maintenance.agency.modals.startReview.description',
      icon: ClipboardDocumentCheckIcon,
      iconBgClass: 'bg-blue-100',
      iconColorClass: 'text-blue-600',
      buttonClass: 'bg-blue-600 hover:bg-blue-700 focus:ring-blue-500'
    },
    start_assessment: {
      titleKey: 'maintenance.agency.actions.startAssessment',
      descriptionKey: 'maintenance.agency.modals.startAssessment.description',
      icon: ClipboardDocumentCheckIcon,
      iconBgClass: 'bg-indigo-100',
      iconColorClass: 'text-indigo-600',
      buttonClass: 'bg-indigo-600 hover:bg-indigo-700 focus:ring-indigo-500'
    },
    resume: {
      titleKey: 'maintenance.agency.actions.resume',
      descriptionKey: 'maintenance.agency.modals.resume.description',
      icon: ArrowPathIcon,
      iconBgClass: 'bg-green-100',
      iconColorClass: 'text-green-600',
      buttonClass: 'bg-green-600 hover:bg-green-700 focus:ring-green-500'
    },
    start_work: {
      titleKey: 'maintenance.agency.actions.startWork',
      descriptionKey: 'maintenance.agency.modals.startWork.description',
      icon: WrenchIcon,
      iconBgClass: 'bg-yellow-100',
      iconColorClass: 'text-yellow-600',
      buttonClass: 'bg-yellow-600 hover:bg-yellow-700 focus:ring-yellow-500'
    },
    // Fallback for other actions (won't be used with this modal)
    put_on_hold: {
      titleKey: 'maintenance.agency.actions.putOnHold',
      descriptionKey: '',
      icon: PlayIcon,
      iconBgClass: 'bg-gray-100',
      iconColorClass: 'text-gray-600',
      buttonClass: 'bg-gray-600 hover:bg-gray-700 focus:ring-gray-500'
    },
    require_follow_up: {
      titleKey: 'maintenance.agency.actions.requireFollowUp',
      descriptionKey: '',
      icon: PlayIcon,
      iconBgClass: 'bg-gray-100',
      iconColorClass: 'text-gray-600',
      buttonClass: 'bg-gray-600 hover:bg-gray-700 focus:ring-gray-500'
    },
    approve: {
      titleKey: 'maintenance.agency.actions.approve',
      descriptionKey: '',
      icon: PlayIcon,
      iconBgClass: 'bg-green-100',
      iconColorClass: 'text-green-600',
      buttonClass: 'bg-green-600 hover:bg-green-700 focus:ring-green-500'
    },
    reject: {
      titleKey: 'maintenance.agency.actions.reject',
      descriptionKey: '',
      icon: PlayIcon,
      iconBgClass: 'bg-red-100',
      iconColorClass: 'text-red-600',
      buttonClass: 'bg-red-600 hover:bg-red-700 focus:ring-red-500'
    },
    assign: {
      titleKey: 'maintenance.agency.actions.assign',
      descriptionKey: '',
      icon: PlayIcon,
      iconBgClass: 'bg-purple-100',
      iconColorClass: 'text-purple-600',
      buttonClass: 'bg-purple-600 hover:bg-purple-700 focus:ring-purple-500'
    },
    complete: {
      titleKey: 'maintenance.agency.actions.complete',
      descriptionKey: '',
      icon: PlayIcon,
      iconBgClass: 'bg-blue-100',
      iconColorClass: 'text-blue-600',
      buttonClass: 'bg-blue-600 hover:bg-blue-700 focus:ring-blue-500'
    },
    cancel: {
      titleKey: 'maintenance.agency.actions.cancel',
      descriptionKey: '',
      icon: PlayIcon,
      iconBgClass: 'bg-red-100',
      iconColorClass: 'text-red-600',
      buttonClass: 'bg-red-600 hover:bg-red-700 focus:ring-red-500'
    }
  }

  return configs[props.action] || configs.start_review
})

const title = computed(() => {
  return t(actionConfig.value.titleKey)
})

const description = computed(() => {
  return actionConfig.value.descriptionKey ? t(actionConfig.value.descriptionKey) : ''
})

const confirmText = computed(() => {
  return t('maintenance.agency.modals.confirm')
})

const icon = computed(() => actionConfig.value.icon)
const iconBgClass = computed(() => actionConfig.value.iconBgClass)
const iconColorClass = computed(() => actionConfig.value.iconColorClass)
const buttonClass = computed(() => actionConfig.value.buttonClass)

function close() {
  emit('update:modelValue', false)
}

function submit() {
  const files = selectedFiles.value.length > 0 ? [...selectedFiles.value] : undefined
  emit('confirm', props.requestId, files)
}
</script>
