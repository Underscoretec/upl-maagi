<template>
  <div class="space-y-6">
    <div class="text-center">
      <div class="flex justify-center mb-4">
        <div
          v-if="job.status === 'processing' || job.status === 'validating'"
          class="flex items-center justify-center w-16 h-16 rounded-full bg-primary-100"
        >
          <svg class="animate-spin h-8 w-8 text-primary-600" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" aria-hidden="true">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
          </svg>
        </div>
        <div v-else-if="job.status === 'completed'" class="flex items-center justify-center w-16 h-16 rounded-full bg-green-100">
          <CheckCircleIcon class="h-10 w-10 text-green-600" aria-hidden="true" />
        </div>
        <div v-else-if="job.status === 'failed'" class="flex items-center justify-center w-16 h-16 rounded-full bg-red-100">
          <XCircleIcon class="h-10 w-10 text-red-600" aria-hidden="true" />
        </div>
      </div>
      <h3 class="text-lg font-medium text-gray-900">{{ statusTitle }}</h3>
      <p class="mt-1 text-sm text-gray-500">{{ statusMessage }}</p>
    </div>

    <div>
      <div class="flex items-center justify-between mb-2">
        <span class="text-sm font-medium text-gray-700">{{ t('import.progress.processing') }}</span>
        <span class="text-sm font-medium text-gray-900">{{ progress }}%</span>
      </div>
      <div class="w-full bg-gray-200 rounded-full h-3 overflow-hidden">
        <div
          :class="[
            'h-full transition-all duration-500 ease-out',
            job.status === 'completed' ? 'bg-green-600' : job.status === 'failed' ? 'bg-red-600' : 'bg-primary-600',
          ]"
          :style="{ width: `${progress}%` }"
          role="progressbar"
          :aria-valuenow="progress"
          aria-valuemin="0"
          aria-valuemax="100"
        ></div>
      </div>
    </div>

    <div class="grid grid-cols-1 md:grid-cols-4 gap-4">
      <div class="bg-gray-50 rounded-lg p-4 border border-gray-200">
        <div class="text-center">
          <p class="text-sm font-medium text-gray-500">{{ t('import.progress.total') }}</p>
          <p class="mt-1 text-2xl font-semibold text-gray-900">{{ job.totalRecords }}</p>
        </div>
      </div>
      <div class="bg-blue-50 rounded-lg p-4 border border-blue-200">
        <div class="text-center">
          <p class="text-sm font-medium text-blue-600">{{ t('import.progress.processed') }}</p>
          <p class="mt-1 text-2xl font-semibold text-blue-700">{{ job.processedRecords }}</p>
        </div>
      </div>
      <div class="bg-green-50 rounded-lg p-4 border border-green-200">
        <div class="text-center">
          <p class="text-sm font-medium text-green-600">{{ t('import.progress.successful') }}</p>
          <p class="mt-1 text-2xl font-semibold text-green-700">{{ job.successfulRecords }}</p>
        </div>
      </div>
      <div :class="['rounded-lg p-4 border', job.failedRecords > 0 ? 'bg-red-50 border-red-200' : 'bg-gray-50 border-gray-200']">
        <div class="text-center">
          <p :class="['text-sm font-medium', job.failedRecords > 0 ? 'text-red-600' : 'text-gray-500']">{{ t('import.progress.failed') }}</p>
          <p :class="['mt-1 text-2xl font-semibold', job.failedRecords > 0 ? 'text-red-700' : 'text-gray-900']">{{ job.failedRecords }}</p>
        </div>
      </div>
    </div>

    <div v-if="job.startedAt" class="flex items-center justify-center space-x-6 text-sm text-gray-500">
      <div class="flex items-center space-x-2">
        <ClockIcon class="h-4 w-4" aria-hidden="true" />
        <span>{{ t('import.progress.started') }}: {{ formatTime(job.startedAt) }}</span>
      </div>
      <div v-if="job.completedAt" class="flex items-center space-x-2">
        <CheckIcon class="h-4 w-4" aria-hidden="true" />
        <span>{{ t('import.progress.completed') }}: {{ formatTime(job.completedAt) }}</span>
      </div>
      <div v-if="job.status === 'processing'" class="flex items-center space-x-2">
        <span>{{ t('import.progress.elapsed') }}: {{ elapsedTime }}</span>
      </div>
    </div>

    <div v-if="job.status === 'completed'" class="bg-green-50 border border-green-200 rounded-lg p-4">
      <div class="flex items-start">
        <CheckCircleIcon class="h-6 w-6 text-green-600 flex-shrink-0 mt-0.5" aria-hidden="true" />
        <div class="ml-3 flex-1">
          <h3 class="text-sm font-medium text-green-800">{{ t('import.progress.completedTitle') }}</h3>
          <p class="mt-1 text-sm text-green-700">
            {{ t('import.progress.completedMessage', { successful: job.successfulRecords, total: job.totalRecords }) }}
          </p>
          <div v-if="job.failedRecords > 0" class="mt-3">
            <button type="button" @click="$emit('download-error-report')" class="inline-flex items-center px-3 py-1.5 text-sm font-medium text-red-700 bg-red-50 border border-red-200 rounded-md hover:bg-red-100">
              {{ t('import.progress.downloadErrorReport') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <div v-if="job.status === 'failed'" class="bg-red-50 border border-red-200 rounded-lg p-4">
      <div class="flex items-start">
        <XCircleIcon class="h-6 w-6 text-red-600 flex-shrink-0 mt-0.5" aria-hidden="true" />
        <div class="ml-3 flex-1">
          <h3 class="text-sm font-medium text-red-800">{{ t('import.progress.failedTitle') }}</h3>
          <p class="mt-1 text-sm text-red-700">{{ t('import.progress.failedMessage') }}</p>
          <div class="mt-3 flex space-x-3">
            <button type="button" @click="$emit('download-error-report')" class="inline-flex items-center px-3 py-1.5 text-sm font-medium text-red-700 bg-white border border-red-300 rounded-md hover:bg-red-50">
              {{ t('import.progress.downloadErrorReport') }}
            </button>
            <button type="button" @click="$emit('retry')" class="inline-flex items-center px-3 py-1.5 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50">
              {{ t('import.progress.retry') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <div class="flex justify-center space-x-4">
      <button v-if="job.status === 'completed' && job.successfulRecords > 0" type="button" @click="$emit('view-imported-records')" class="inline-flex items-center px-4 py-2 text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 rounded-md">
        {{ t('import.progress.viewImportedRecords') }}
      </button>
      <button v-if="job.status === 'completed' || job.status === 'failed'" type="button" @click="$emit('start-new-import')" class="inline-flex items-center px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 hover:bg-gray-50 rounded-md">
        {{ t('import.progress.startNewImport') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useTranslation } from 'i18next-vue'
import { CheckCircleIcon, XCircleIcon, ClockIcon, CheckIcon } from '@heroicons/vue/24/outline'
import type { ImportJob } from '@/types/import'

const { t } = useTranslation()

interface Props {
  job: ImportJob
}
const props = defineProps<Props>()

defineEmits<{
  'download-error-report': []
  'view-imported-records': []
  'start-new-import': []
  retry: []
}>()

const elapsedTime = ref('00:00')
const elapsedInterval = ref<number | null>(null)

const progress = computed(() => {
  if (props.job.totalRecords === 0) return 0
  return Math.round((props.job.processedRecords / props.job.totalRecords) * 100)
})

const statusTitle = computed(() => {
  switch (props.job.status) {
    case 'validating':
      return t('import.progress.validatingTitle')
    case 'processing':
      return t('import.progress.processingTitle')
    case 'completed':
      return t('import.progress.completedTitle')
    case 'failed':
      return t('import.progress.failedTitle')
    default:
      return t('import.progress.pendingTitle')
  }
})

const statusMessage = computed(() => {
  switch (props.job.status) {
    case 'validating':
      return t('import.progress.validatingMessage')
    case 'processing':
      return t('import.progress.processingMessage', {
        current: props.job.processedRecords,
        total: props.job.totalRecords,
      })
    case 'completed':
      return t('import.progress.completedSummary')
    case 'failed':
      return t('import.progress.failedSummary')
    default:
      return t('import.progress.pendingMessage')
  }
})

function formatTime(timestamp: string): string {
  return new Date(timestamp).toLocaleTimeString()
}

function updateElapsedTime() {
  if (!props.job.startedAt) {
    elapsedTime.value = '00:00'
    return
  }
  const start = new Date(props.job.startedAt).getTime()
  const now = Date.now()
  const elapsed = Math.floor((now - start) / 1000)
  const minutes = Math.floor(elapsed / 60)
  const seconds = elapsed % 60
  elapsedTime.value = `${minutes.toString().padStart(2, '0')}:${seconds.toString().padStart(2, '0')}`
}

onMounted(() => {
  if (props.job.status === 'processing' || props.job.status === 'validating') {
    elapsedInterval.value = window.setInterval(updateElapsedTime, 1000)
    updateElapsedTime()
  }
})

onUnmounted(() => {
  if (elapsedInterval.value !== null) clearInterval(elapsedInterval.value)
})
</script>
