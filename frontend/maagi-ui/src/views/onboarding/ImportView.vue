<template>
  <div class="import-view min-h-screen bg-gray-50 py-8 px-4 sm:px-6 lg:px-8">
    <div class="max-w-5xl mx-auto">
      <!-- Header -->
      <div class="mb-8 text-center">
        <h1 class="text-3xl font-bold text-gray-900">
          {{ $t('import.title') }}
        </h1>
        <p class="mt-2 text-gray-600">
          {{ $t('import.subtitle') }}
        </p>
      </div>

      <!-- Progress Steps -->
      <div class="mb-8">
        <div class="flex items-center justify-between">
          <div
            v-for="(step, index) in steps"
            :key="step.key"
            class="flex-1 flex items-center"
            :class="{ 'justify-end': index === steps.length - 1 }"
          >
            <div class="flex flex-col items-center">
              <div
                class="flex items-center justify-center w-10 h-10 rounded-full border-2 transition-all"
                :class="{
                  'bg-blue-600 border-blue-600 text-white': currentStepIndex >= index,
                  'bg-gray-100 border-gray-300 text-gray-400': currentStepIndex < index
                }"
              >
                {{ index + 1 }}
              </div>
              <span
                class="mt-2 text-xs font-medium text-center"
                :class="{
                  'text-blue-600': currentStepIndex >= index,
                  'text-gray-500': currentStepIndex < index
                }"
              >
                {{ $t(`import.wizard.steps.${step.key}`) }}
              </span>
            </div>
            <div
              v-if="index < steps.length - 1"
              class="flex-1 h-0.5 mx-4"
              :class="{
                'bg-blue-600': currentStepIndex > index,
                'bg-gray-300': currentStepIndex <= index
              }"
            ></div>
          </div>
        </div>
      </div>

      <!-- Content Card -->
      <div class="bg-white rounded-xl shadow-lg p-8 mb-6">
        <!-- Step 1: Template Download -->
        <div v-if="currentStep === 'template'">
          <TemplateDownload @template-selected="handleTemplateSelected" />
        </div>

        <!-- Step 2: File Upload -->
        <div v-else-if="currentStep === 'upload'">
          <h3 class="text-lg font-semibold text-gray-900 mb-6">
            {{ $t('import.upload.title') }}
          </h3>
          <FileUploader @file-selected="handleFileSelected" @file-removed="selectedFile = null" />
        </div>

        <!-- Step 3: Import Progress -->
        <div v-else-if="currentStep === 'import'">
          <ImportProgress :job="importStore.currentJob" @cancel="handleCancelImport" />
        </div>

        <!-- Step 4: Results -->
        <div v-else-if="currentStep === 'results'">
          <div class="text-center py-8">
            <div
              class="inline-flex items-center justify-center w-20 h-20 rounded-full mb-6"
              :class="{
                'bg-green-100': isSuccess,
                'bg-red-100': !isSuccess
              }"
            >
              <svg
                v-if="isSuccess"
                class="w-12 h-12 text-green-600"
                fill="currentColor"
                viewBox="0 0 20 20"
              >
                <path
                  fill-rule="evenodd"
                  d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z"
                  clip-rule="evenodd"
                />
              </svg>
              <svg v-else class="w-12 h-12 text-red-600" fill="currentColor" viewBox="0 0 20 20">
                <path
                  fill-rule="evenodd"
                  d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z"
                  clip-rule="evenodd"
                />
              </svg>
            </div>
            <h2 class="text-2xl font-bold text-gray-900 mb-4">
              {{ isSuccess ? $t('import.results.success.title') : $t('import.results.failed.title') }}
            </h2>
            <p class="text-gray-600 mb-8">
              {{
                isSuccess
                  ? $t('import.results.success.message', { count: importStore.currentJob?.successfulRecords || 0 })
                  : $t('import.results.failed.message')
              }}
            </p>
          </div>
        </div>
      </div>

      <!-- Navigation -->
      <div class="flex justify-between">
        <button
          v-if="currentStepIndex > 0 && currentStep !== 'import'"
          @click="handleBack"
          class="px-6 py-3 border border-gray-300 text-gray-700 font-medium rounded-lg hover:bg-gray-50"
        >
          {{ $t('import.wizard.navigation.back') }}
        </button>
        <div v-else></div>

        <div class="flex gap-4">
          <button
            @click="handleSkip"
            class="px-6 py-3 border border-gray-300 text-gray-700 font-medium rounded-lg hover:bg-gray-50"
          >
            {{ $t('import.wizard.navigation.skip') }}
          </button>

          <button
            v-if="canProceed && currentStep !== 'results'"
            @click="handleNext"
            :disabled="importStore.isImporting"
            class="px-6 py-3 bg-blue-600 hover:bg-blue-700 text-white font-medium rounded-lg disabled:opacity-50"
          >
            {{ $t('import.wizard.navigation.next') }}
          </button>

          <button
            v-if="currentStep === 'results'"
            @click="handleFinish"
            class="px-6 py-3 bg-green-600 hover:bg-green-700 text-white font-medium rounded-lg"
          >
            {{ $t('import.wizard.navigation.finish') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { useImportStore } from '@/stores/import'
import { importApi } from '@/services/importApi'
import type { ImportType } from '@/types/import'
import TemplateDownload from '@/components/import/TemplateDownload.vue'
import FileUploader from '@/components/import/FileUploader.vue'
import ImportProgress from '@/components/import/ImportProgress.vue'

// Poll interval/cap for job status while the wizard's "import" step is shown.
// v2 has no synchronous validate step, so the wizard is intentionally
// template -> upload -> import -> results.
const POLL_INTERVAL_MS = 1500
const MAX_POLL_ATTEMPTS = 40 // ~1 minute of polling before we give up

const router = useRouter()
const importStore = useImportStore()

const currentStep = ref<'template' | 'upload' | 'import' | 'results'>('template')
const selectedFile = ref<File | null>(null)
const selectedType = ref<string>('')
const isSuccess = ref(false)
let pollTimer: ReturnType<typeof setTimeout> | null = null

const steps = [
  { key: 'template' },
  { key: 'upload' },
  { key: 'import' },
  { key: 'results' }
]

const currentStepIndex = computed(() => {
  return steps.findIndex((s) => s.key === currentStep.value)
})

const canProceed = computed(() => {
  switch (currentStep.value) {
    case 'template':
      return !!selectedType.value
    case 'upload':
      return !!selectedFile.value
    default:
      return false
  }
})

const handleTemplateSelected = (type: string) => {
  selectedType.value = type
}

const handleFileSelected = (file: File) => {
  selectedFile.value = file
}

const waitFor = (ms: number) => new Promise<void>((resolve) => {
  pollTimer = setTimeout(resolve, ms)
})

const pollUntilDone = async (jobId: string): Promise<void> => {
  for (let attempt = 0; attempt < MAX_POLL_ATTEMPTS; attempt++) {
    const job = await importStore.getJobStatus(jobId)

    if (job.status === 'completed' || job.status === 'failed') {
      isSuccess.value = job.status === 'completed'
      currentStep.value = 'results'
      return
    }

    await waitFor(POLL_INTERVAL_MS)
  }

  // Gave up waiting for a terminal status; surface as failure instead of
  // leaving the user stuck on the progress step indefinitely.
  isSuccess.value = false
  currentStep.value = 'results'
}

const handleNext = async () => {
  switch (currentStep.value) {
    case 'template':
      currentStep.value = 'upload'
      break
    case 'upload':
      if (!selectedFile.value) return

      try {
        const job = await importStore.startImportJob(
          selectedFile.value,
          selectedType.value as ImportType
        )
        currentStep.value = 'import'
        await pollUntilDone(job.jobId)
      } catch (err) {
        console.error('Import failed:', err)
        isSuccess.value = false
        currentStep.value = 'results'
      }
      break
  }
}

const handleCancelImport = async () => {
  const job = importStore.currentJob
  if (!job) return

  try {
    await importApi.cancelJob(job.id)
  } catch (err) {
    console.error('Failed to cancel import job:', err)
  } finally {
    if (pollTimer) {
      clearTimeout(pollTimer)
      pollTimer = null
    }
    currentStep.value = 'upload'
  }
}

const handleBack = () => {
  const index = currentStepIndex.value
  if (index > 0) {
    currentStep.value = steps[index - 1].key as typeof currentStep.value
  }
}

const handleSkip = () => {
  router.push({ name: 'dashboard' })
}

const handleFinish = () => {
  router.push({ name: 'dashboard' })
}

onUnmounted(() => {
  if (pollTimer) {
    clearTimeout(pollTimer)
  }
})
</script>

<style scoped>
.import-view {
  min-height: 100vh;
}
</style>
