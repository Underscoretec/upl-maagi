<template>
  <div class="owner-documents-view p-6">
    <!-- Header Section -->
    <div class="mb-6">
      <div class="flex items-center justify-between">
        <div>
          <h1 class="text-2xl font-bold text-gray-900">{{ $t('owner.portal.documentsTitle') }}</h1>
          <p class="mt-1 text-sm text-gray-500">
            {{ $t('owner.portal.overview') }}
          </p>
        </div>
        <router-link :to="{ name: 'owner-portal-home' }" class="btn-outline">
          {{ $t('owner.portal.backToDashboard') }}
        </router-link>
      </div>
    </div>

    <!-- Document Type Filter Cards -->
    <div class="grid grid-cols-2 md:grid-cols-4 gap-4 mb-6">
      <button
        v-for="docType in documentTypeOptions"
        :key="docType.value"
        @click="filterByDocumentType(docType.value)"
        :class="[
          'p-4 rounded-lg border-2 transition-all text-left',
          filters.document_type === docType.value
            ? 'border-blue-500 bg-blue-50'
            : 'border-gray-200 hover:border-gray-300 bg-white'
        ]"
      >
        <component :is="docType.icon" class="h-8 w-8 mb-2" :class="docType.iconColor" />
        <p class="text-sm font-medium text-gray-900">{{ $t(`owner.portal.documentTypes.${docType.value}`) }}</p>
        <p class="text-xs text-gray-500 mt-1">
          {{ getDocumentCountByType(docType.value) }} {{ $t('owner.portal.documentTypes.documents', getDocumentCountByType(docType.value)) }}
        </p>
      </button>
    </div>

    <!-- Filters & Search -->
    <div class="card mb-6">
      <div class="p-4">
        <div class="grid grid-cols-1 md:grid-cols-4 gap-4">
          <!-- Document Type Filter -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">
              {{ $t('owner.portal.filters.documentType') }}
            </label>
            <select
              v-model="filters.document_type"
              @change="applyFilters"
              class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
            >
              <option value="">{{ $t('owner.portal.filters.allDocumentTypes') }}</option>
              <option value="agreement">{{ $t('owner.portal.documentTypes.agreement') }}</option>
              <option value="lease">{{ $t('owner.portal.documentTypes.lease') }}</option>
              <option value="inspection">{{ $t('owner.portal.documentTypes.inspection') }}</option>
              <option value="court_ruling">{{ $t('owner.portal.documentTypes.court_ruling') }}</option>
              <option value="tax_document">{{ $t('owner.portal.documentTypes.tax_document') }}</option>
              <option value="other">{{ $t('owner.portal.documentTypes.other') }}</option>
            </select>
          </div>

          <!-- Property Filter -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">
              {{ $t('owner.portal.filters.property') }}
            </label>
            <select
              v-model="filters.property_id"
              @change="applyFilters"
              class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
            >
              <option value="">{{ $t('owner.portal.filters.allProperties') }}</option>
              <!-- Properties would be loaded from API -->
            </select>
          </div>

          <!-- Date Range Filter -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">
              {{ $t('owner.portal.filters.uploadDateFrom') }}
            </label>
            <input
              v-model="filters.uploaded_after"
              type="date"
              @change="applyFilters"
              class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
            />
          </div>

          <!-- Clear Filters -->
          <div class="flex items-end">
            <button
              @click="clearFilters"
              class="w-full btn-outline"
            >
              {{ $t('owner.portal.filters.clearFilters') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Documents Grid/List -->
    <div class="card">
      <!-- Loading State -->
      <div v-if="documentsLoading" class="text-center py-12">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600 mx-auto"></div>
        <p class="text-gray-500 mt-4">{{ $t('owner.portal.loading') }}</p>
      </div>

      <!-- Error State -->
      <div v-else-if="documentsError" class="text-center py-12">
        <ExclamationTriangleIcon class="h-12 w-12 text-red-400 mx-auto mb-4" />
        <h3 class="text-lg font-medium text-gray-900 mb-2">{{ $t('owner.portal.error') }}</h3>
        <p class="text-sm text-gray-500 mb-4">{{ documentsError }}</p>
        <button @click="retryFetch" class="btn-primary">
          {{ $t('owner.portal.retry') }}
        </button>
      </div>

      <!-- Documents List -->
      <div v-else-if="documents.length > 0" class="divide-y divide-gray-200">
        <div
          v-for="document in documents"
          :key="document.id"
          class="p-6 hover:bg-gray-50 transition-colors"
        >
          <div class="flex items-start justify-between">
            <!-- Document Info -->
            <div class="flex items-start flex-1">
              <!-- Document Icon -->
              <div class="flex-shrink-0">
                <component
                  :is="getDocumentIcon(document.document_type)"
                  class="h-10 w-10"
                  :class="getDocumentIconColor(document.document_type)"
                />
              </div>

              <!-- Document Details -->
              <div class="ml-4 flex-1">
                <div class="flex items-center">
                  <h3 class="text-base font-medium text-gray-900">
                    {{ document.title || document.filename }}
                  </h3>
                  <span
                    class="ml-3 inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                    :class="getDocumentTypeBadge(document.document_type)"
                  >
                    {{ $t(`owner.portal.documentTypes.${document.document_type}`) }}
                  </span>
                </div>

                <p v-if="document.description" class="mt-1 text-sm text-gray-500">
                  {{ document.description }}
                </p>

                <div class="mt-2 flex items-center text-sm text-gray-500 space-x-4">
                  <div class="flex items-center">
                    <CalendarIcon class="h-4 w-4 mr-1" />
                    {{ formatDate(document.uploaded_at) }}
                  </div>
                  <div v-if="document.property_address" class="flex items-center">
                    <BuildingOfficeIcon class="h-4 w-4 mr-1" />
                    {{ document.property_address }}
                  </div>
                  <div class="flex items-center">
                    <DocumentIcon class="h-4 w-4 mr-1" />
                    {{ document.filename }}
                  </div>
                </div>

                <!-- Tags -->
                <div v-if="document.tags && document.tags.length > 0" class="mt-2 flex flex-wrap gap-2">
                  <span
                    v-for="tag in document.tags"
                    :key="tag"
                    class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-gray-100 text-gray-800"
                  >
                    {{ tag }}
                  </span>
                </div>
              </div>
            </div>

            <!-- Action Buttons -->
            <div class="ml-4 flex items-center space-x-2">
              <button
                @click="viewDocument(document)"
                class="inline-flex items-center px-3 py-2 border border-gray-300 shadow-sm text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
              >
                <EyeIcon class="h-4 w-4 mr-2" />
                {{ $t('owner.portal.viewDocument') }}
              </button>
              <button
                @click="downloadDocument(document)"
                class="inline-flex items-center px-3 py-2 border border-gray-300 shadow-sm text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
              >
                <ArrowDownTrayIcon class="h-4 w-4 mr-2" />
                {{ $t('owner.portal.downloadDocument') }}
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Empty State -->
      <div v-else class="text-center py-12">
        <DocumentTextIcon class="h-16 w-16 text-gray-400 mx-auto mb-4" />
        <h3 class="text-lg font-medium text-gray-900 mb-2">{{ $t('owner.portal.noDocuments') }}</h3>
        <p class="text-sm text-gray-500">{{ $t('owner.portal.noDocumentsDesc') }}</p>
      </div>

      <!-- Pagination -->
      <div v-if="documents.length > 0" class="px-6 py-4 border-t border-gray-200">
        <div class="flex items-center justify-between">
          <div class="text-sm text-gray-500">
            {{ $t('owner.portal.pagination.showing', { from: (currentPage - 1) * pageSize + 1, to: Math.min(currentPage * pageSize, totalRecords), total: totalRecords }) }}
          </div>
          <div class="flex space-x-2">
            <button
              @click="previousPage"
              :disabled="currentPage === 1"
              class="px-4 py-2 border border-gray-300 rounded-md text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {{ $t('owner.portal.pagination.previous') }}
            </button>
            <button
              @click="nextPage"
              :disabled="currentPage >= totalPages"
              class="px-4 py-2 border border-gray-300 rounded-md text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {{ $t('owner.portal.pagination.next') }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  DocumentTextIcon,
  BuildingOfficeIcon,
  ExclamationTriangleIcon,
  CalendarIcon,
  DocumentIcon,
  EyeIcon,
  ArrowDownTrayIcon,
  DocumentChartBarIcon,
  NewspaperIcon,
  ClipboardDocumentCheckIcon,
  ScaleIcon,
  ReceiptPercentIcon,
  FolderIcon
} from '@heroicons/vue/24/outline'
import { useOwnerPortal } from '@/composables/useOwnerPortal'
import type { OwnerDocument, DocumentFilters, DocumentType } from '@/types/ownerPortal'
import { formatCalendarDate } from '@/utils/date'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()

// Use the Owner Portal composable
const {
  documents,
  documentsLoading,
  documentsError,
  fetchDocuments
} = useOwnerPortal()

// Document Type Options with Icons
const documentTypeOptions = [
  { value: 'agreement', icon: DocumentChartBarIcon, iconColor: 'text-blue-600' },
  { value: 'lease', icon: NewspaperIcon, iconColor: 'text-green-600' },
  { value: 'inspection', icon: ClipboardDocumentCheckIcon, iconColor: 'text-purple-600' },
  { value: 'court_ruling', icon: ScaleIcon, iconColor: 'text-red-600' },
  { value: 'tax_document', icon: ReceiptPercentIcon, iconColor: 'text-yellow-600' },
  { value: 'other', icon: FolderIcon, iconColor: 'text-gray-600' }
]

// Filters State
const filters = ref<DocumentFilters>({
  document_type: (route.query.document_type as DocumentType) || undefined,
  property_id: (route.query.property_id as string) || undefined,
  uploaded_after: (route.query.uploaded_after as string) || undefined
})

// Pagination State
const currentPage = ref(1)
const pageSize = ref(20)
const totalRecords = ref(0)

// Computed Properties
const totalPages = computed(() => Math.ceil(totalRecords.value / pageSize.value))

// Document Type Badge Styling
const getDocumentTypeBadge = (type: string) => {
  const badgeMap: Record<string, string> = {
    agreement: 'bg-blue-100 text-blue-800',
    lease: 'bg-green-100 text-green-800',
    inspection: 'bg-purple-100 text-purple-800',
    court_ruling: 'bg-red-100 text-red-800',
    tax_document: 'bg-yellow-100 text-yellow-800',
    other: 'bg-gray-100 text-gray-800'
  }
  return badgeMap[type] || 'bg-gray-100 text-gray-800'
}

// Get Document Icon
const getDocumentIcon = (type: string) => {
  const typeOption = documentTypeOptions.find(opt => opt.value === type)
  return typeOption?.icon || FolderIcon
}

// Get Document Icon Color
const getDocumentIconColor = (type: string) => {
  const typeOption = documentTypeOptions.find(opt => opt.value === type)
  return typeOption?.iconColor || 'text-gray-600'
}

// Get Document Count by Type
const getDocumentCountByType = (type: string) => {
  return documents.value.filter(doc => doc.document_type === type).length
}

// Date Formatting
const formatDate = (dateString: string) => {
  return formatCalendarDate(dateString, { format: { month: 'short', day: 'numeric', year: 'numeric' } })
}

// Filter Methods
const filterByDocumentType = (type: string) => {
  if (filters.value.document_type === type) {
    filters.value.document_type = undefined
  } else {
    filters.value.document_type = type as DocumentType
  }
  applyFilters()
}

const applyFilters = async () => {
  currentPage.value = 1
  await loadDocuments()

  // Update URL with current filters
  router.push({
    query: {
      ...route.query,
      document_type: filters.value.document_type || undefined,
      property_id: filters.value.property_id || undefined,
      uploaded_after: filters.value.uploaded_after || undefined
    }
  })
}

const clearFilters = async () => {
  filters.value = {
    document_type: undefined,
    property_id: undefined,
    uploaded_after: undefined
  }
  currentPage.value = 1
  await loadDocuments()

  // Clear URL query params
  router.push({ query: {} })
}

// Pagination Methods
const nextPage = async () => {
  if (currentPage.value < totalPages.value) {
    currentPage.value++
    await loadDocuments()
  }
}

const previousPage = async () => {
  if (currentPage.value > 1) {
    currentPage.value--
    await loadDocuments()
  }
}

// Data Loading
const loadDocuments = async () => {
  const filterParams: DocumentFilters = {
    ...filters.value,
    page: currentPage.value,
    limit: pageSize.value
  }

  // Remove empty filter values
  Object.keys(filterParams).forEach(key => {
    if (filterParams[key as keyof DocumentFilters] === '') {
      delete filterParams[key as keyof DocumentFilters]
    }
  })

  const response = await fetchDocuments(filterParams)

  // Handle both old nested ({pagination: {total}}) and new flat ({total}) shapes
  totalRecords.value = response.total ?? response.pagination?.total ?? documents.value.length
}

const retryFetch = async () => {
  await loadDocuments()
}

// Document Actions
const viewDocument = (document: OwnerDocument) => {
  // Open document in new tab or modal
  console.log('View document:', document)
  if (document.s3_url) {
    window.open(document.s3_url, '_blank')
  }
}

const downloadDocument = async (document: OwnerDocument) => {
  // Trigger document download
  console.log('Download document:', document)
  if (document.s3_url) {
    const link = window.document.createElement('a')
    link.href = document.s3_url
    link.download = document.filename
    link.click()
  }
}

// Lifecycle Hooks
onMounted(async () => {
  await loadDocuments()
})

// Watch for route query changes
watch(
  () => route.query,
  (newQuery) => {
    if (newQuery.document_type !== filters.value.document_type) {
      filters.value.document_type = (newQuery.document_type as DocumentType) || undefined
      loadDocuments()
    }
  },
  { immediate: false }
)
</script>

<style scoped>
/* Custom styles if needed */
</style>
