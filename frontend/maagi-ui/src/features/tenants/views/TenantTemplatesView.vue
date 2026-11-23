<template>
  <div class="min-h-screen bg-gray-50">
    <!-- Header -->
    <div class="bg-white shadow">
      <div class="px-4 sm:px-6 lg:px-8">
        <div class="flex items-center justify-between h-16">
          <div class="flex items-center">
            <div class="flex-shrink-0">
              <DocumentDuplicateIcon class="h-8 w-8 text-primary-600" />
            </div>
            <div class="ml-4">
              <div class="text-lg font-medium text-gray-900">
                {{ $t('tenant.templates.title') }}
              </div>
              <div class="text-sm text-gray-500">
                {{ $t('tenant.templates.subtitle') }}
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-4">
            <button
              @click="showCreateTemplateModal = true"
              class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
            >
              <PlusIcon class="-ml-1 mr-2 h-4 w-4" />
              {{ $t('tenant.templates.actions.create') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Main Content -->
    <div class="max-w-7xl mx-auto py-6 sm:px-6 lg:px-8">
      <!-- Template Categories -->
      <div class="mb-8">
        <div class="border-b border-gray-200">
          <nav class="-mb-px flex space-x-8">
            <button
              v-for="category in templateCategories"
              :key="category.id"
              @click="selectedCategory = category.id"
              :class="[
                'whitespace-nowrap py-2 px-1 border-b-2 font-medium text-sm',
                selectedCategory === category.id
                  ? 'border-primary-500 text-primary-600'
                  : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
              ]"
            >
              {{ category.name }}
              <span
                :class="[
                  'ml-2 py-0.5 px-2 rounded-full text-xs',
                  selectedCategory === category.id
                    ? 'bg-primary-100 text-primary-600'
                    : 'bg-gray-100 text-gray-900'
                ]"
              >
                {{ category.count }}
              </span>
            </button>
          </nav>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="text-center py-12">
        <svg class="animate-spin h-8 w-8 text-primary-600 mx-auto" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
        </svg>
        <p class="mt-2 text-sm text-gray-500">{{ $t('tenant.templates.loading') }}</p>
      </div>

      <!-- Templates Grid -->
      <div v-else class="grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-3">
        <div
          v-for="template in filteredTemplates"
          :key="template.id"
          class="bg-white overflow-hidden shadow rounded-lg hover:shadow-md transition-shadow cursor-pointer"
          @click="selectTemplate(template)"
        >
          <!-- Template Preview -->
          <div class="h-48 bg-gradient-to-br from-primary-500 to-primary-600 relative">
            <div class="absolute inset-0 bg-black bg-opacity-20 flex items-center justify-center">
              <component :is="template.icon" class="h-16 w-16 text-white opacity-80" />
            </div>
            <div v-if="template.featured" class="absolute top-3 right-3">
              <span class="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-yellow-100 text-yellow-800">
                {{ $t('common.featured') }}
              </span>
            </div>
          </div>

          <!-- Template Content -->
          <div class="p-6">
            <div class="flex items-center justify-between mb-3">
              <h3 class="text-lg font-medium text-gray-900">{{ template.name }}</h3>
              <span
                :class="[
                  'inline-flex items-center px-2 py-1 rounded-full text-xs font-medium',
                  getTemplateBadgeClass(template.category)
                ]"
              >
                {{ template.category }}
              </span>
            </div>

            <p class="text-sm text-gray-500 mb-4">{{ template.description }}</p>

            <!-- Features -->
            <div class="mb-4">
              <div class="flex flex-wrap gap-1">
                <span
                  v-for="feature in template.features.slice(0, 3)"
                  :key="feature"
                  class="inline-flex items-center px-2 py-1 rounded-md text-xs bg-gray-100 text-gray-800"
                >
                  {{ feature }}
                </span>
                <span
                  v-if="template.features.length > 3"
                  class="inline-flex items-center px-2 py-1 rounded-md text-xs bg-gray-100 text-gray-800"
                >
                  +{{ template.features.length - 3 }} {{ $t('common.more') }}
                </span>
              </div>
            </div>

            <!-- Stats -->
            <div class="flex justify-between items-center text-sm text-gray-500">
              <div class="flex items-center">
                <UsersIcon class="h-4 w-4 mr-1" />
                {{ template.usageCount }} {{ $t('tenant.templates.used') }}
              </div>
              <div class="flex items-center">
                <StarIcon class="h-4 w-4 mr-1 text-yellow-400" />
                {{ template.rating }}
              </div>
            </div>
          </div>

          <!-- Actions -->
          <div class="px-6 py-3 bg-gray-50 border-t border-gray-200">
            <div class="flex justify-between items-center">
              <button
                @click.stop="previewTemplate(template)"
                class="text-sm font-medium text-primary-600 hover:text-primary-500"
              >
                {{ $t('tenant.templates.actions.preview') }}
              </button>
              <button
                @click.stop="useTemplate(template)"
                class="inline-flex items-center px-3 py-1 border border-transparent text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700"
              >
                {{ $t('tenant.templates.actions.use') }}
              </button>
            </div>
          </div>
        </div>

        <!-- Empty State -->
        <div v-if="filteredTemplates.length === 0" class="col-span-full text-center py-12">
          <DocumentDuplicateIcon class="mx-auto h-12 w-12 text-gray-400" />
          <h3 class="mt-2 text-sm font-medium text-gray-900">{{ $t('tenant.templates.empty.title') }}</h3>
          <p class="mt-1 text-sm text-gray-500">{{ $t('tenant.templates.empty.description') }}</p>
          <div class="mt-6">
            <button
              @click="showCreateTemplateModal = true"
              class="inline-flex items-center px-4 py-2 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700"
            >
              <PlusIcon class="-ml-1 mr-2 h-5 w-5" />
              {{ $t('tenant.templates.actions.createFirst') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Create Template Modal -->
    <CreateTemplateModal
      :show="showCreateTemplateModal"
      @close="showCreateTemplateModal = false"
      @created="handleTemplateCreated"
    />

    <!-- Template Preview Modal -->
    <TemplatePreviewModal
      v-if="selectedTemplate"
      :template="selectedTemplate"
      :show="showPreviewModal"
      @close="showPreviewModal = false"
      @use="useTemplate"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import {
  DocumentDuplicateIcon,
  PlusIcon,
  UsersIcon,
  StarIcon,
  BuildingOfficeIcon,
  HomeIcon,
  CogIcon
} from '@heroicons/vue/24/outline'
import CreateTemplateModal from '../components/CreateTemplateModal.vue'
import TemplatePreviewModal from '../components/TemplatePreviewModal.vue'

const { t } = useI18n()
const router = useRouter()

// State
const loading = ref(false)
const selectedCategory = ref('all')
const showCreateTemplateModal = ref(false)
const showPreviewModal = ref(false)
const selectedTemplate = ref(null)

// Template categories
const templateCategories = ref([
  { id: 'all', name: t('tenant.templates.categories.all'), count: 12 },
  { id: 'real-estate', name: t('tenant.templates.categories.realEstate'), count: 8 },
  { id: 'property-management', name: t('tenant.templates.categories.propertyManagement'), count: 3 },
  { id: 'custom', name: t('tenant.templates.categories.custom'), count: 1 }
])

// Mock templates data
const templates = ref([
  {
    id: '1',
    name: 'Standard Real Estate Agency',
    description: 'Complete setup for real estate agencies with property listings, client management, and transaction tracking',
    category: 'real-estate',
    icon: BuildingOfficeIcon,
    features: ['Property Listings', 'Client Management', 'Transaction Tracking', 'Document Management', 'Reporting'],
    usageCount: 45,
    rating: 4.8,
    featured: true
  },
  {
    id: '2',
    name: 'Property Management Company',
    description: 'Comprehensive solution for property management with tenant portal, maintenance tracking, and financial management',
    category: 'property-management',
    icon: HomeIcon,
    features: ['Tenant Portal', 'Maintenance Tracking', 'Rent Collection', 'Financial Reporting'],
    usageCount: 32,
    rating: 4.6,
    featured: false
  },
  {
    id: '3',
    name: 'Custom Setup',
    description: 'Start with a blank template and customize according to your specific requirements',
    category: 'custom',
    icon: CogIcon,
    features: ['Blank Setup', 'Full Customization', 'Module Selection'],
    usageCount: 18,
    rating: 4.2,
    featured: false
  }
])

// Computed
const filteredTemplates = computed(() => {
  if (selectedCategory.value === 'all') {
    return templates.value
  }
  return templates.value.filter(template => template.category === selectedCategory.value)
})

// Methods
const selectTemplate = (template: any) => {
  selectedTemplate.value = template
  showPreviewModal.value = true
}

const previewTemplate = (template: any) => {
  selectTemplate(template)
}

const useTemplate = (template: any) => {
  // Navigate to tenant creation with template pre-selected
  router.push({
    name: 'tenant-operations-center',
    query: { action: 'express-create', template: template.id }
  })
}

const handleTemplateCreated = (template: any) => {
  templates.value.push(template)
  showCreateTemplateModal.value = false
}

const getTemplateBadgeClass = (category: string) => {
  const classes = {
    'real-estate': 'bg-blue-100 text-blue-800',
    'property-management': 'bg-green-100 text-green-800',
    'custom': 'bg-purple-100 text-purple-800'
  }
  return classes[category as keyof typeof classes] || 'bg-gray-100 text-gray-800'
}

onMounted(() => {
  // Load templates
  loading.value = true
  setTimeout(() => {
    loading.value = false
  }, 1000)
})
</script>