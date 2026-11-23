<template>
  <div class="validation-results">
    <div v-if="result" class="space-y-6">
      <!-- Summary -->
      <div class="bg-white p-6 rounded-lg border" :class="result.valid ? 'border-green-500' : 'border-red-500'">
        <h3 class="text-lg font-semibold mb-4">{{ $t('import.validation.title') }}</h3>
        <div class="grid grid-cols-3 gap-4">
          <div>
            <p class="text-sm text-gray-600">{{ $t('import.validation.summary.totalRecords') }}</p>
            <p class="text-2xl font-bold text-gray-900">{{ result.totalRecords }}</p>
          </div>
          <div>
            <p class="text-sm text-gray-600">{{ $t('import.validation.summary.validRecords') }}</p>
            <p class="text-2xl font-bold text-green-600">{{ result.validRecords }}</p>
          </div>
          <div>
            <p class="text-sm text-gray-600">{{ $t('import.validation.summary.invalidRecords') }}</p>
            <p class="text-2xl font-bold text-red-600">{{ result.invalidRecords }}</p>
          </div>
        </div>
      </div>

      <!-- Errors -->
      <div v-if="result.errors.length > 0" class="bg-white p-6 rounded-lg border border-red-200">
        <h4 class="font-semibold text-red-800 mb-4">
          {{ $t('import.validation.errors.title', { count: result.errors.length }) }}
        </h4>
        <div class="space-y-2 max-h-64 overflow-y-auto">
          <div
            v-for="(error, index) in result.errors.slice(0, 10)"
            :key="index"
            class="text-sm p-3 bg-red-50 rounded"
          >
            <span class="font-medium">Row {{ error.row }}:</span>
            <span class="text-gray-700 ml-2">{{ error.message }}</span>
          </div>
        </div>
      </div>

      <!-- Actions -->
      <div class="flex gap-4">
        <button
          v-if="!result.valid"
          @click="$emit('fix')"
          class="px-6 py-3 border border-gray-300 text-gray-700 rounded-lg hover:bg-gray-50"
        >
          {{ $t('import.validation.actions.fixAndReupload') }}
        </button>
        <button
          v-if="result.valid"
          @click="$emit('proceed')"
          class="px-6 py-3 bg-blue-600 text-white rounded-lg hover:bg-blue-700"
        >
          {{ $t('import.wizard.navigation.startImport') }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { ValidationResult } from '@/types/import'

defineProps<{
  result: ValidationResult | null
}>()

defineEmits<{
  proceed: []
  fix: []
}>()
</script>
