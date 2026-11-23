<template>
  <div
    v-if="show"
    class="fixed inset-0 z-50 overflow-y-auto"
    aria-labelledby="modal-title"
    role="dialog"
    aria-modal="true"
  >
    <div class="flex items-end justify-center min-h-screen pt-4 px-4 pb-20 text-center sm:block sm:p-0">
      <!-- Background overlay -->
      <div
        class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity"
        aria-hidden="true"
        @click="emit('close')"
      ></div>

      <!-- This element is to trick the browser into centering the modal contents. -->
      <span class="hidden sm:inline-block sm:align-middle sm:h-screen" aria-hidden="true">&#8203;</span>

      <!-- Modal panel -->
      <div
        class="relative inline-block align-bottom bg-white rounded-lg px-4 pt-5 pb-4 text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-4xl sm:w-full sm:p-6"
      >
        <!-- Header -->
        <div class="flex items-start justify-between mb-6">
          <div>
            <h3 class="text-lg leading-6 font-medium text-gray-900" id="modal-title">
              {{ template?.name }}
            </h3>
            <div class="mt-1 flex items-center space-x-2">
              <span
                class="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium"
                :class="getTemplateBadgeClass(template?.category)"
              >
                {{ template?.category }}
              </span>
              <div class="flex items-center">
                <StarIcon class="h-4 w-4 text-yellow-400" />
                <span class="ml-1 text-sm text-gray-500">{{ template?.rating }}</span>
              </div>
              <span class="text-sm text-gray-500">
                {{ template?.usageCount }} {{ $t('tenant.templates.used') }}
              </span>
            </div>
          </div>
          <button
            @click="emit('close')"
            class="bg-white rounded-md text-gray-400 hover:text-gray-600 focus:outline-none focus:ring-2 focus:ring-primary-500"
          >
            <span class="sr-only">Close</span>
            <XMarkIcon class="h-6 w-6" />
          </button>
        </div>

        <!-- Template Preview -->
        <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
          <!-- Template Info -->
          <div class="space-y-6">
            <!-- Description -->
            <div>
              <h4 class="text-sm font-medium text-gray-900 mb-2">
                {{ $t('common.description') }}
              </h4>
              <p class="text-sm text-gray-600">
                {{ template?.description }}
              </p>
            </div>

            <!-- Features -->
            <div>
              <h4 class="text-sm font-medium text-gray-900 mb-3">
                {{ $t('tenant.templates.form.features') }}
              </h4>
              <div class="grid grid-cols-1 gap-2">
                <div
                  v-for="feature in template?.features"
                  :key="feature"
                  class="flex items-center p-2 bg-gray-50 rounded-md"
                >
                  <CheckCircleIcon class="h-4 w-4 text-green-500 mr-2" />
                  <span class="text-sm text-gray-700">{{ feature }}</span>
                </div>
              </div>
            </div>

            <!-- Configuration Options -->
            <div>
              <h4 class="text-sm font-medium text-gray-900 mb-3">
                {{ $t('tenant.templates.preview.configuration') }}
              </h4>
              <div class="space-y-3">
                <div class="flex items-center justify-between p-3 bg-blue-50 rounded-lg">
                  <div class="flex items-center">
                    <CogIcon class="h-5 w-5 text-blue-600 mr-2" />
                    <span class="text-sm font-medium text-blue-900">
                      {{ $t('tenant.templates.preview.basicSetup') }}
                    </span>
                  </div>
                  <span class="text-xs text-blue-600 bg-blue-100 px-2 py-1 rounded">
                    {{ $t('common.included') }}
                  </span>
                </div>
                <div class="flex items-center justify-between p-3 bg-green-50 rounded-lg">
                  <div class="flex items-center">
                    <UsersIcon class="h-5 w-5 text-green-600 mr-2" />
                    <span class="text-sm font-medium text-green-900">
                      {{ $t('tenant.templates.preview.userManagement') }}
                    </span>
                  </div>
                  <span class="text-xs text-green-600 bg-green-100 px-2 py-1 rounded">
                    {{ $t('common.included') }}
                  </span>
                </div>
                <div class="flex items-center justify-between p-3 bg-purple-50 rounded-lg">
                  <div class="flex items-center">
                    <DocumentDuplicateIcon class="h-5 w-5 text-purple-600 mr-2" />
                    <span class="text-sm font-medium text-purple-900">
                      {{ $t('tenant.templates.preview.sampleData') }}
                    </span>
                  </div>
                  <span class="text-xs text-purple-600 bg-purple-100 px-2 py-1 rounded">
                    {{ $t('common.optional') }}
                  </span>
                </div>
              </div>
            </div>
          </div>

          <!-- Visual Preview -->
          <div class="space-y-4">
            <h4 class="text-sm font-medium text-gray-900">
              {{ $t('tenant.templates.preview.visualPreview') }}
            </h4>

            <!-- Mock Dashboard Preview -->
            <div class="border border-gray-200 rounded-lg overflow-hidden">
              <div class="bg-gradient-to-r from-primary-500 to-primary-600 h-12 flex items-center px-4">
                <div class="flex items-center space-x-2">
                  <div class="w-6 h-6 bg-white bg-opacity-20 rounded"></div>
                  <div class="text-white text-sm font-medium">{{ template?.name }}</div>
                </div>
              </div>
              <div class="p-4 bg-gray-50">
                <div class="grid grid-cols-2 gap-4 mb-4">
                  <div class="bg-white p-3 rounded shadow-sm">
                    <div class="w-full h-2 bg-blue-200 rounded mb-2"></div>
                    <div class="w-3/4 h-2 bg-gray-200 rounded"></div>
                  </div>
                  <div class="bg-white p-3 rounded shadow-sm">
                    <div class="w-full h-2 bg-green-200 rounded mb-2"></div>
                    <div class="w-1/2 h-2 bg-gray-200 rounded"></div>
                  </div>
                </div>
                <div class="bg-white p-3 rounded shadow-sm">
                  <div class="space-y-2">
                    <div class="w-full h-2 bg-gray-200 rounded"></div>
                    <div class="w-5/6 h-2 bg-gray-200 rounded"></div>
                    <div class="w-4/5 h-2 bg-gray-200 rounded"></div>
                  </div>
                </div>
              </div>
            </div>

            <!-- Estimated Setup Time -->
            <div class="bg-yellow-50 border border-yellow-200 rounded-md p-4">
              <div class="flex items-center">
                <ClockIcon class="h-5 w-5 text-yellow-600 mr-2" />
                <div>
                  <h5 class="text-sm font-medium text-yellow-800">
                    {{ $t('tenant.templates.preview.estimatedSetupTime') }}
                  </h5>
                  <p class="text-sm text-yellow-700">
                    {{ getEstimatedSetupTime(template?.category) }}
                  </p>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Actions -->
        <div class="flex justify-between items-center pt-6 border-t border-gray-200">
          <button
            @click="emit('close')"
            class="bg-white py-2 px-4 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
          >
            {{ $t('common.close') }}
          </button>
          <div class="flex space-x-3">
            <button
              @click="downloadTemplate"
              class="inline-flex items-center py-2 px-4 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
            >
              <ArrowDownTrayIcon class="-ml-1 mr-2 h-4 w-4" />
              {{ $t('common.download') }}
            </button>
            <button
              @click="useTemplate"
              class="inline-flex items-center py-2 px-4 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
            >
              <PlayIcon class="-ml-1 mr-2 h-4 w-4" />
              {{ $t('tenant.templates.actions.use') }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import {
  XMarkIcon,
  StarIcon,
  CheckCircleIcon,
  CogIcon,
  UsersIcon,
  DocumentDuplicateIcon,
  ClockIcon,
  ArrowDownTrayIcon,
  PlayIcon
} from '@heroicons/vue/24/outline'

interface Props {
  show: boolean
  template: any
}

interface Emits {
  (e: 'close'): void
  (e: 'use', template: any): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()
const { t } = useI18n()

const getTemplateBadgeClass = (category: string) => {
  const classes = {
    'real-estate': 'bg-blue-100 text-blue-800',
    'property-management': 'bg-green-100 text-green-800',
    'custom': 'bg-purple-100 text-purple-800'
  }
  return classes[category as keyof typeof classes] || 'bg-gray-100 text-gray-800'
}

const getEstimatedSetupTime = (category: string) => {
  const times = {
    'real-estate': '15-20 minutes',
    'property-management': '20-25 minutes',
    'custom': '5-10 minutes'
  }
  return times[category as keyof typeof times] || '10-15 minutes'
}

const downloadTemplate = () => {
  // Simulate template download
  const templateData = {
    name: props.template?.name,
    category: props.template?.category,
    features: props.template?.features,
    exportedAt: new Date().toISOString()
  }

  const blob = new Blob([JSON.stringify(templateData, null, 2)], {
    type: 'application/json'
  })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = `${props.template?.name || 'template'}.json`
  link.click()
  URL.revokeObjectURL(url)
}

const useTemplate = () => {
  emit('use', props.template)
}
</script>