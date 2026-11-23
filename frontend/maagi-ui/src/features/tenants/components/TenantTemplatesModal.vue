<template>
  <div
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
        class="relative inline-block align-bottom bg-white rounded-lg px-4 pt-5 pb-4 text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-2xl sm:w-full sm:p-6"
      >
        <!-- Header -->
        <div class="flex items-start justify-between mb-6">
          <div>
            <h3 class="text-lg leading-6 font-medium text-gray-900" id="modal-title">
              {{ $t('tenant.templates.title') }}
            </h3>
            <p class="mt-1 text-sm text-gray-500">
              {{ $t('tenant.templates.subtitle') }}
            </p>
          </div>
          <button
            @click="emit('close')"
            class="text-gray-400 hover:text-gray-600 focus:outline-none"
          >
            <XMarkIcon class="h-6 w-6" />
          </button>
        </div>

        <!-- Loading state -->
        <div v-if="loading" class="flex items-center justify-center py-12">
          <div class="inline-flex items-center">
            <svg class="animate-spin -ml-1 mr-3 h-5 w-5 text-primary-600" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
              <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
              <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
            </svg>
            <span class="text-sm text-gray-600">{{ $t('common.general.loading') }}</span>
          </div>
        </div>

        <!-- Templates grid -->
        <div v-else class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div
            v-for="template in templates"
            :key="template.id"
            class="relative group"
          >
            <div
              class="border rounded-lg p-4 cursor-pointer transition-all duration-200 hover:border-primary-300 hover:shadow-md"
              :class="{
                'border-primary-600 ring-2 ring-primary-600': selectedTemplate === template.id,
                'border-gray-300': selectedTemplate !== template.id
              }"
              @click="selectTemplate(template)"
            >
              <!-- Template header -->
              <div class="flex items-start justify-between mb-3">
                <div class="flex items-center">
                  <div class="flex-shrink-0 mr-3">
                    <component
                      :is="getTemplateIcon(template.id)"
                      class="h-8 w-8"
                      :class="getTemplateIconColor(template.id)"
                    />
                  </div>
                  <div>
                    <h4 class="text-sm font-medium text-gray-900">
                      {{ template.name }}
                    </h4>
                    <p class="text-xs text-gray-500">
                      {{ getAgencyTypeLabel(template.agency_type) }}
                    </p>
                  </div>
                </div>
                <div
                  v-if="template.recommended"
                  class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-primary-100 text-primary-800"
                >
                  {{ $t('navigation.badges.enhanced') }}
                </div>
              </div>

              <!-- Template description -->
              <p class="text-sm text-gray-600 mb-3">
                {{ template.description }}
              </p>

              <!-- Features -->
              <div class="mb-3">
                <h5 class="text-xs font-medium text-gray-700 mb-2">
                  {{ $t('tenant.expressCreation.preview.features') }}:
                </h5>
                <div class="flex flex-wrap gap-1">
                  <span
                    v-for="feature in template.features.slice(0, 4)"
                    :key="feature"
                    class="inline-flex items-center px-2 py-0.5 rounded text-xs bg-gray-100 text-gray-700"
                  >
                    {{ feature }}
                  </span>
                  <span
                    v-if="template.features.length > 4"
                    class="inline-flex items-center px-2 py-0.5 rounded text-xs bg-gray-100 text-gray-700"
                  >
                    +{{ template.features.length - 4 }}
                  </span>
                </div>
              </div>

              <!-- Limits -->
              <div class="text-xs text-gray-500">
                <div class="flex items-center justify-between">
                  <span>{{ $t('tenant.expressCreation.preview.limits') }}:</span>
                  <span>
                    {{ template.limits.max_users }} {{ $t('common.nav.users') }},
                    {{ template.limits.max_properties }} {{ $t('navigation.properties') }}
                  </span>
                </div>
              </div>

              <!-- Selection indicator -->
              <div
                v-if="selectedTemplate === template.id"
                class="absolute top-2 right-2 flex items-center justify-center w-6 h-6 bg-primary-600 rounded-full"
              >
                <CheckIcon class="h-3 w-3 text-white" />
              </div>
            </div>
          </div>
        </div>

        <!-- Footer -->
        <div class="mt-6 flex items-center justify-between">
          <div v-if="selectedTemplateDetails" class="text-sm text-gray-600">
            <span class="font-medium">{{ selectedTemplateDetails.name }}</span>
            {{ $t('tenant.templates.subtitle') }}
          </div>
          <div v-else class="text-sm text-gray-500">
            {{ $t('tenant.expressCreation.form.template.optional') }}
          </div>

          <div class="flex items-center space-x-3">
            <button
              type="button"
              @click="emit('close')"
              class="inline-flex items-center px-4 py-2 border border-gray-300 shadow-sm text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
            >
              {{ $t('common.general.cancel') }}
            </button>
            <button
              @click="useTemplate"
              :disabled="!selectedTemplate"
              class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50"
            >
              <DocumentDuplicateIcon class="-ml-1 mr-2 h-4 w-4" />
              {{ $t('tenant.actions.create') }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  XMarkIcon,
  CheckIcon,
  DocumentDuplicateIcon,
  BuildingOfficeIcon,
  HomeIcon,
  BuildingStorefrontIcon,
  CogIcon
} from '@heroicons/vue/24/outline'
import { useTenantApiService } from '../services/tenantApiService'
import type { TenantTemplate } from '../services/tenantApiService'

const { t } = useI18n()
const tenantApi = useTenantApiService()

// Emits
const emit = defineEmits<{
  close: []
  'template-selected': [template: TenantTemplate]
}>()

// State
const loading = ref(false)
const templates = ref<TenantTemplate[]>([])
const selectedTemplate = ref<string | null>(null)

// Computed
const selectedTemplateDetails = computed(() => {
  return templates.value.find(t => t.id === selectedTemplate.value)
})

// Methods
const selectTemplate = (template: TenantTemplate) => {
  selectedTemplate.value = template.id
}

const useTemplate = () => {
  if (selectedTemplateDetails.value) {
    emit('template-selected', selectedTemplateDetails.value)
  }
}

const getTemplateIcon = (templateId: string) => {
  const icons = {
    'real-estate': BuildingOfficeIcon,
    'property-owner': HomeIcon,
    'management': BuildingStorefrontIcon,
    'custom': CogIcon
  }
  return icons[templateId as keyof typeof icons] || CogIcon
}

const getTemplateIconColor = (templateId: string) => {
  const colors = {
    'real-estate': 'text-blue-600',
    'property-owner': 'text-green-600',
    'management': 'text-purple-600',
    'custom': 'text-gray-600'
  }
  return colors[templateId as keyof typeof colors] || 'text-gray-600'
}

const getAgencyTypeLabel = (agencyType: string) => {
  const labels = {
    'independent_agency': t('tenant.expressCreation.form.agencyType.options.independent_agency'),
    'franchise': t('tenant.expressCreation.form.agencyType.options.franchise'),
    'network': t('tenant.expressCreation.form.agencyType.options.network'),
    'brokerage': t('tenant.expressCreation.form.agencyType.options.brokerage')
  }
  return labels[agencyType as keyof typeof labels] || agencyType
}

const loadTemplates = async () => {
  loading.value = true
  try {
    templates.value = await tenantApi.getTenantTemplates()

    // Auto-select recommended template
    const recommended = templates.value.find(t => t.recommended)
    if (recommended) {
      selectedTemplate.value = recommended.id
    }
  } catch (error) {
    console.error('Failed to load templates:', error)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadTemplates()
})
</script>