<template>
  <div class="space-y-6">
    <!-- Summary Cards -->
    <div class="grid grid-cols-1 md:grid-cols-4 gap-4">
      <!-- Total Records -->
      <div class="bg-white dark:bg-gray-800 rounded-lg border border-gray-200 dark:border-gray-700 p-4">
        <div class="flex items-center justify-between">
          <div>
            <p class="text-sm font-medium text-gray-500 dark:text-gray-400">
              {{ $t('import.validation.totalRecords') }}
            </p>
            <p class="mt-1 text-2xl font-semibold text-gray-900 dark:text-white">
              {{ validationResult.totalRecords }}
            </p>
          </div>
          <DocumentTextIcon class="h-8 w-8 text-gray-400" aria-hidden="true" />
        </div>
      </div>

      <!-- Valid Records -->
      <div class="bg-white dark:bg-gray-800 rounded-lg border border-green-200 dark:border-green-800 p-4">
        <div class="flex items-center justify-between">
          <div>
            <p class="text-sm font-medium text-green-600 dark:text-green-400">
              {{ $t('import.validation.validRecords') }}
            </p>
            <p class="mt-1 text-2xl font-semibold text-green-700 dark:text-green-300">
              {{ validationResult.validRecords }}
            </p>
          </div>
          <CheckCircleIcon class="h-8 w-8 text-green-500" aria-hidden="true" />
        </div>
      </div>

      <!-- Errors -->
      <div
        :class="[
          'bg-white dark:bg-gray-800 rounded-lg border p-4',
          validationResult.errors.length > 0
            ? 'border-red-200 dark:border-red-800'
            : 'border-gray-200 dark:border-gray-700'
        ]"
      >
        <div class="flex items-center justify-between">
          <div>
            <p
              :class="[
                'text-sm font-medium',
                validationResult.errors.length > 0
                  ? 'text-red-600 dark:text-red-400'
                  : 'text-gray-500 dark:text-gray-400'
              ]"
            >
              {{ $t('import.validation.errors') }}
            </p>
            <p
              :class="[
                'mt-1 text-2xl font-semibold',
                validationResult.errors.length > 0
                  ? 'text-red-700 dark:text-red-300'
                  : 'text-gray-900 dark:text-white'
              ]"
            >
              {{ validationResult.errors.length }}
            </p>
          </div>
          <XCircleIcon
            :class="[
              'h-8 w-8',
              validationResult.errors.length > 0 ? 'text-red-500' : 'text-gray-400'
            ]"
            aria-hidden="true"
          />
        </div>
      </div>

      <!-- Warnings -->
      <div
        :class="[
          'bg-white dark:bg-gray-800 rounded-lg border p-4',
          validationResult.warnings.length > 0
            ? 'border-yellow-200 dark:border-yellow-800'
            : 'border-gray-200 dark:border-gray-700'
        ]"
      >
        <div class="flex items-center justify-between">
          <div>
            <p
              :class="[
                'text-sm font-medium',
                validationResult.warnings.length > 0
                  ? 'text-yellow-600 dark:text-yellow-400'
                  : 'text-gray-500 dark:text-gray-400'
              ]"
            >
              {{ $t('import.validation.warnings') }}
            </p>
            <p
              :class="[
                'mt-1 text-2xl font-semibold',
                validationResult.warnings.length > 0
                  ? 'text-yellow-700 dark:text-yellow-300'
                  : 'text-gray-900 dark:text-white'
              ]"
            >
              {{ validationResult.warnings.length }}
            </p>
          </div>
          <ExclamationTriangleIcon
            :class="[
              'h-8 w-8',
              validationResult.warnings.length > 0 ? 'text-yellow-500' : 'text-gray-400'
            ]"
            aria-hidden="true"
          />
        </div>
      </div>
    </div>

    <!-- Success Message -->
    <div
      v-if="validationResult.valid"
      class="bg-green-50 dark:bg-green-900/20 border border-green-200 dark:border-green-800 rounded-lg p-4"
    >
      <div class="flex items-start">
        <CheckCircleIcon class="h-6 w-6 text-green-400 flex-shrink-0 mt-0.5" aria-hidden="true" />
        <div class="ml-3">
          <h3 class="text-sm font-medium text-green-800 dark:text-green-200">
            {{ $t('import.validation.successTitle') }}
          </h3>
          <p class="mt-1 text-sm text-green-700 dark:text-green-300">
            {{ $t('import.validation.successMessage') }}
          </p>
        </div>
      </div>
    </div>

    <!-- Error List -->
    <div v-if="validationResult.errors.length > 0" class="space-y-4">
      <div class="flex items-center justify-between">
        <h3 class="text-lg font-medium text-gray-900 dark:text-white">
          {{ $t('import.validation.errorDetails') }}
        </h3>
        <button
          type="button"
          @click="downloadErrors"
          class="btn-secondary text-sm"
          :aria-label="$t('import.validation.downloadErrors')"
        >
          <ArrowDownTrayIcon class="h-4 w-4 mr-2" aria-hidden="true" />
          {{ $t('import.validation.downloadErrors') }}
        </button>
      </div>

      <div class="bg-red-50 dark:bg-red-900/20 border border-red-200 dark:border-red-800 rounded-lg overflow-hidden">
        <div class="max-h-96 overflow-y-auto">
          <table class="min-w-full divide-y divide-red-200 dark:divide-red-800">
            <thead class="bg-red-100 dark:bg-red-900/40 sticky top-0">
              <tr>
                <th class="px-4 py-3 text-left text-xs font-medium text-red-900 dark:text-red-200 uppercase tracking-wider">
                  {{ $t('import.validation.row') }}
                </th>
                <th class="px-4 py-3 text-left text-xs font-medium text-red-900 dark:text-red-200 uppercase tracking-wider">
                  {{ $t('import.validation.field') }}
                </th>
                <th class="px-4 py-3 text-left text-xs font-medium text-red-900 dark:text-red-200 uppercase tracking-wider">
                  {{ $t('import.validation.value') }}
                </th>
                <th class="px-4 py-3 text-left text-xs font-medium text-red-900 dark:text-red-200 uppercase tracking-wider">
                  {{ $t('import.validation.error') }}
                </th>
              </tr>
            </thead>
            <tbody class="divide-y divide-red-200 dark:divide-red-800">
              <tr
                v-for="(error, index) in displayedErrors"
                :key="index"
                class="hover:bg-red-100 dark:hover:bg-red-900/20 transition-colors"
              >
                <td class="px-4 py-3 whitespace-nowrap text-sm font-medium text-red-900 dark:text-red-200">
                  {{ error.row }}
                </td>
                <td class="px-4 py-3 whitespace-nowrap text-sm text-red-800 dark:text-red-300">
                  {{ error.field || '-' }}
                </td>
                <td class="px-4 py-3 text-sm text-red-700 dark:text-red-400">
                  <code class="bg-red-100 dark:bg-red-900/40 px-2 py-1 rounded text-xs">
                    {{ error.value || '-' }}
                  </code>
                </td>
                <td class="px-4 py-3 text-sm text-red-800 dark:text-red-300">
                  {{ error.message }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Show More Button -->
        <div v-if="validationResult.errors.length > maxDisplayedErrors" class="p-4 bg-red-100 dark:bg-red-900/40 text-center">
          <button
            type="button"
            @click="showAllErrors = !showAllErrors"
            class="text-sm font-medium text-red-800 dark:text-red-200 hover:text-red-900 dark:hover:text-red-100 transition-colors"
          >
            {{
              showAllErrors
                ? $t('import.validation.showLess')
                : $t('import.validation.showMore', { count: validationResult.errors.length - maxDisplayedErrors })
            }}
          </button>
        </div>
      </div>
    </div>

    <!-- Warning List -->
    <div v-if="validationResult.warnings.length > 0" class="space-y-4">
      <h3 class="text-lg font-medium text-gray-900 dark:text-white">
        {{ $t('import.validation.warningDetails') }}
      </h3>

      <div class="bg-yellow-50 dark:bg-yellow-900/20 border border-yellow-200 dark:border-yellow-800 rounded-lg overflow-hidden">
        <div class="max-h-64 overflow-y-auto">
          <table class="min-w-full divide-y divide-yellow-200 dark:divide-yellow-800">
            <thead class="bg-yellow-100 dark:bg-yellow-900/40 sticky top-0">
              <tr>
                <th class="px-4 py-3 text-left text-xs font-medium text-yellow-900 dark:text-yellow-200 uppercase tracking-wider">
                  {{ $t('import.validation.row') }}
                </th>
                <th class="px-4 py-3 text-left text-xs font-medium text-yellow-900 dark:text-yellow-200 uppercase tracking-wider">
                  {{ $t('import.validation.field') }}
                </th>
                <th class="px-4 py-3 text-left text-xs font-medium text-yellow-900 dark:text-yellow-200 uppercase tracking-wider">
                  {{ $t('import.validation.warning') }}
                </th>
                <th class="px-4 py-3 text-left text-xs font-medium text-yellow-900 dark:text-yellow-200 uppercase tracking-wider">
                  {{ $t('import.validation.severity') }}
                </th>
              </tr>
            </thead>
            <tbody class="divide-y divide-yellow-200 dark:divide-yellow-800">
              <tr
                v-for="(warning, index) in validationResult.warnings"
                :key="index"
                class="hover:bg-yellow-100 dark:hover:bg-yellow-900/20 transition-colors"
              >
                <td class="px-4 py-3 whitespace-nowrap text-sm font-medium text-yellow-900 dark:text-yellow-200">
                  {{ warning.row }}
                </td>
                <td class="px-4 py-3 whitespace-nowrap text-sm text-yellow-800 dark:text-yellow-300">
                  {{ warning.field || '-' }}
                </td>
                <td class="px-4 py-3 text-sm text-yellow-800 dark:text-yellow-300">
                  {{ warning.message }}
                </td>
                <td class="px-4 py-3 whitespace-nowrap text-sm">
                  <span
                    :class="[
                      'px-2 py-1 rounded-full text-xs font-medium',
                      warning.severity === 'high'
                        ? 'bg-red-100 text-red-800 dark:bg-red-900/40 dark:text-red-200'
                        : warning.severity === 'medium'
                        ? 'bg-yellow-100 text-yellow-800 dark:bg-yellow-900/40 dark:text-yellow-200'
                        : 'bg-blue-100 text-blue-800 dark:bg-blue-900/40 dark:text-blue-200'
                    ]"
                  >
                    {{ $t(`import.validation.severity.${warning.severity}`) }}
                  </span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  DocumentTextIcon,
  CheckCircleIcon,
  XCircleIcon,
  ExclamationTriangleIcon,
  ArrowDownTrayIcon
} from '@heroicons/vue/24/outline'
import type { ValidationResult } from '@/types/import'

const { t } = useI18n()

// Props
interface Props {
  validationResult: ValidationResult
}

const props = defineProps<Props>()

// Emits
const emit = defineEmits<{
  'download-errors': []
}>()

// Component state
const showAllErrors = ref(false)
const maxDisplayedErrors = 10

// Computed
const displayedErrors = computed(() => {
  return showAllErrors.value
    ? props.validationResult.errors
    : props.validationResult.errors.slice(0, maxDisplayedErrors)
})

// Methods
function downloadErrors() {
  emit('download-errors')
}
</script>

<style scoped>
.btn-secondary {
  @apply inline-flex items-center px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-200 bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600 hover:bg-gray-50 dark:hover:bg-gray-700 rounded-md transition-colors focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2;
}
</style>
