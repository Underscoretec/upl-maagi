<template>
  <div class="bg-white shadow rounded-lg">
    <!-- Header -->
    <div class="px-6 py-4 border-b border-gray-200">
      <div class="flex items-center justify-between">
        <div>
          <h3 class="text-lg font-medium text-gray-900">
            {{ t('documents.templates.versions.title') }}
          </h3>
          <p v-if="templateName" class="mt-1 text-sm text-gray-500">{{ templateName }}</p>
        </div>
        <button
          v-if="showClose"
          @click="emit('close')"
          class="text-gray-400 hover:text-gray-600"
        >
          <XMarkIcon class="h-5 w-5" />
        </button>
      </div>
    </div>

    <!-- Content -->
    <div class="px-6 py-4">
      <!-- Loading -->
      <div v-if="isLoading" class="flex items-center justify-center py-8">
        <ArrowPathIcon class="animate-spin h-6 w-6 text-gray-400" />
        <span class="ml-2 text-sm text-gray-500">Loading versions...</span>
      </div>

      <!-- Empty -->
      <div v-else-if="versions.length === 0" class="text-center py-8">
        <ClockIcon class="mx-auto h-10 w-10 text-gray-400" />
        <p class="mt-2 text-sm text-gray-500">{{ t('documents.templates.versions.empty') }}</p>
      </div>

      <!-- Version timeline -->
      <div v-else class="flow-root">
        <ul class="-mb-8">
          <li v-for="(version, index) in versions" :key="version.id" class="relative pb-8">
            <!-- Connector line -->
            <span
              v-if="index !== versions.length - 1"
              class="absolute top-4 left-4 -ml-px h-full w-0.5 bg-gray-200"
              aria-hidden="true"
            ></span>

            <div class="relative flex space-x-3">
              <!-- Timeline dot -->
              <div>
                <span
                  class="h-8 w-8 rounded-full flex items-center justify-center ring-8 ring-white"
                  :class="[
                    version.is_published ? 'bg-green-500' : 'bg-gray-400',
                    index === 0 ? 'ring-blue-50' : 'ring-white'
                  ]"
                >
                  <CheckIcon v-if="version.is_published" class="h-4 w-4 text-white" />
                  <DocumentTextIcon v-else class="h-4 w-4 text-white" />
                </span>
              </div>

              <!-- Version info -->
              <div class="flex-1 min-w-0">
                <div class="flex items-center justify-between">
                  <p class="text-sm font-medium text-gray-900">
                    v{{ version.version_number }}
                    <span
                      v-if="version.id === props.activeVersionId"
                      class="ml-2 inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-blue-100 text-blue-800"
                    >
                      {{ t('documents.templates.versions.active') }}
                    </span>
                    <span
                      v-if="version.is_published"
                      class="ml-1 inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-green-100 text-green-800"
                    >
                      {{ t('documents.templates.versions.published') }}
                    </span>
                    <span
                      v-else
                      class="ml-1 inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-gray-100 text-gray-600"
                    >
                      {{ t('documents.templates.versions.draft') }}
                    </span>
                  </p>
                </div>
                <div class="mt-1 text-xs text-gray-500">
                  <span v-if="version.created_by">{{ t('documents.templates.versions.createdBy') }} {{ version.created_by }} &middot; </span>
                  <time :datetime="version.created_at">{{ formatDate(version.created_at) }}</time>
                  <template v-if="version.published_at">
                    &middot; {{ t('documents.templates.versions.publishedAt') }} {{ formatDate(version.published_at) }}
                  </template>
                </div>
                <div v-if="version.id !== props.activeVersionId" class="mt-2">
                  <button
                    type="button"
                    class="text-xs text-blue-600 hover:text-blue-800 font-medium"
                    @click="emit('set-active-version', { templateId: version.template_id, versionId: version.id, isPublished: version.is_published })"
                  >
                    {{ t('documents.templates.versions.useThisVersion') }}
                  </button>
                </div>
              </div>
            </div>
          </li>
        </ul>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { formatTimestamp } from '@/utils/date'
import {
  XMarkIcon,
  ArrowPathIcon,
  ClockIcon,
  CheckIcon,
  DocumentTextIcon,
} from '@heroicons/vue/24/outline'
import type { TemplateVersion } from '@/services/documentTemplatesApi'

interface Props {
  versions: TemplateVersion[]
  templateName?: string
  isLoading?: boolean
  showClose?: boolean
  activeVersionId?: string
}

interface Emits {
  (e: 'close'): void
  (e: 'set-active-version', payload: { templateId: string; versionId: string; isPublished: boolean }): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()
const { t } = useI18n()

function formatDate(dateString: string): string {
  const result = formatTimestamp(dateString, { format: { year: 'numeric', month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' } })
  return result === '-' ? dateString : result
}
</script>
