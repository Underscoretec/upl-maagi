<template>
  <div
    v-if="show"
    class="fixed inset-0 z-50 overflow-y-auto"
    aria-labelledby="rollback-dialog-title"
    role="dialog"
    aria-modal="true"
  >
    <div class="flex items-end justify-center min-h-screen pt-4 px-4 pb-20 text-center sm:block sm:p-0">
      <div
        class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity"
        aria-hidden="true"
        @click="emit('close')"
      ></div>

      <span class="hidden sm:inline-block sm:align-middle sm:h-screen" aria-hidden="true">&#8203;</span>

      <div class="relative inline-block align-bottom bg-white rounded-lg px-4 pt-5 pb-4 text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-lg sm:w-full sm:p-6">
        <div class="mx-auto flex items-center justify-center h-12 w-12 rounded-full bg-yellow-100 mb-4">
          <ExclamationTriangleIcon class="h-6 w-6 text-yellow-600" />
        </div>

        <div class="text-center mb-4">
          <h3 class="text-lg leading-6 font-medium text-gray-900" id="rollback-dialog-title">
            {{ t('documents.templates.rollback.title') }}
          </h3>
          <p class="mt-2 text-sm text-gray-500">
            {{ t('documents.templates.rollback.confirmDescription') }}
          </p>
        </div>

        <div v-if="template" class="bg-gray-50 rounded-md p-3 mb-4">
          <p class="text-sm font-medium text-gray-900">{{ template.name }}</p>
          <p class="text-xs text-gray-500">
            {{ t('documents.templates.columns.version') }}: v{{ template.version_number }}
          </p>
        </div>

        <div class="mb-4">
          <label for="target-version" class="block text-sm font-medium text-gray-700">
            {{ t('documents.templates.rollback.targetVersion') }}
          </label>
          <select
            id="target-version"
            v-model="targetVersionId"
            class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
          >
            <option value="">{{ t('documents.templates.rollback.previousVersion') }}</option>
            <option
              v-for="version in versions"
              :key="version.id"
              :value="version.id"
            >
              v{{ version.version_number }} &mdash; {{ formatDate(version.created_at) }}
            </option>
          </select>
          <p class="mt-1 text-xs text-gray-500">{{ t('documents.templates.rollback.targetVersionHelp') }}</p>
        </div>

        <div v-if="errorMessage" class="rounded-md bg-red-50 p-3 mb-4">
          <p class="text-sm text-red-700">{{ errorMessage }}</p>
        </div>

        <div class="flex justify-end space-x-3">
          <button
            type="button"
            @click="emit('close')"
            class="bg-white py-2 px-4 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
          >
            {{ t('common.cancel') }}
          </button>
          <button
            type="button"
            :disabled="submitting"
            @click="handleRollback"
            class="inline-flex justify-center py-2 px-4 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-yellow-600 hover:bg-yellow-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-yellow-500 disabled:opacity-50"
          >
            <ArrowPathIcon v-if="submitting" class="animate-spin -ml-1 mr-2 h-4 w-4" />
            {{ submitting ? t('documents.templates.rollback.submitting') : t('documents.templates.rollback.submit') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ExclamationTriangleIcon, ArrowPathIcon } from '@heroicons/vue/24/outline'
import { formatCalendarDate } from '@/utils/date'
import type { DocumentTemplate, TemplateVersion, RollbackTemplateResponse } from '@/services/documentTemplatesApi'

interface Props {
  show: boolean
  template: DocumentTemplate | null
  versions: TemplateVersion[]
}

interface Emits {
  (e: 'close'): void
  (e: 'rollback', response: RollbackTemplateResponse): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()
const { t } = useI18n()

const submitting = ref(false)
const errorMessage = ref<string | null>(null)
const targetVersionId = ref<string>('')

async function handleRollback() {
  if (!props.template) return

  submitting.value = true
  errorMessage.value = null

  try {
    const { documentTemplatesApi } = await import('@/services/documentTemplatesApi')
    const payload = targetVersionId.value ? { target_version_id: targetVersionId.value } : undefined
    const response = await documentTemplatesApi.rollbackTemplate(props.template.id, payload)
    emit('rollback', response)
    targetVersionId.value = ''
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : t('documents.templates.rollback.error')
  } finally {
    submitting.value = false
  }
}

function formatDate(dateString: string): string {
  const result = formatCalendarDate(dateString, { format: { year: 'numeric', month: 'short', day: 'numeric' } })
  return result === '-' ? dateString : result
}
</script>
