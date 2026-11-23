<template>
  <div class="import-progress">
    <div v-if="job" class="space-y-6">
      <div class="text-center">
        <h3 class="text-lg font-semibold text-gray-900">
          {{ $t('import.progress.title') }}
        </h3>
        <p class="text-sm text-gray-600 mt-1">
          {{ $t(`import.progress.status.${job.status}`) }}
        </p>
      </div>

      <!-- Progress Bar -->
      <div class="w-full bg-gray-200 rounded-full h-4">
        <div
          class="bg-blue-600 h-4 rounded-full transition-all duration-500"
          :style="{ width: `${progressPercentage}%` }"
        ></div>
      </div>

      <!-- Stats -->
      <div class="grid grid-cols-4 gap-4 text-center">
        <div>
          <p class="text-sm text-gray-600">{{ $t('import.progress.stats.processed') }}</p>
          <p class="text-xl font-bold text-gray-900">{{ job.processedRecords }}</p>
        </div>
        <div>
          <p class="text-sm text-gray-600">{{ $t('import.progress.stats.successful') }}</p>
          <p class="text-xl font-bold text-green-600">{{ job.successfulRecords }}</p>
        </div>
        <div>
          <p class="text-sm text-gray-600">{{ $t('import.progress.stats.failed') }}</p>
          <p class="text-xl font-bold text-red-600">{{ job.failedRecords }}</p>
        </div>
        <div>
          <p class="text-sm text-gray-600">{{ $t('import.progress.stats.remaining') }}</p>
          <p class="text-xl font-bold text-gray-900">{{ remaining }}</p>
        </div>
      </div>

      <!-- Actions -->
      <div v-if="job.status === 'processing'" class="text-center">
        <button
          @click="$emit('cancel')"
          class="px-6 py-3 border border-red-300 text-red-700 rounded-lg hover:bg-red-50"
        >
          {{ $t('import.progress.actions.cancel') }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { ImportJob } from '@/types/import'

const props = defineProps<{
  job: ImportJob | null
}>()

defineEmits<{
  cancel: []
}>()

const progressPercentage = computed(() => {
  if (!props.job) return 0
  return Math.round((props.job.processedRecords / props.job.totalRecords) * 100)
})

const remaining = computed(() => {
  if (!props.job) return 0
  return props.job.totalRecords - props.job.processedRecords
})
</script>
