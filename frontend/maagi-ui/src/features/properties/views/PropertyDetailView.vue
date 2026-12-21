<template>
  <div class="min-h-screen bg-gray-50">
    <!-- Breadcrumb Navigation -->
    <nav class="bg-white border-b border-gray-200 px-6 py-4">
      <div class="max-w-7xl mx-auto">
        <ol class="flex items-center space-x-2 text-sm">
          <li>
            <router-link
              to="/properties"
              class="text-gray-500 hover:text-gray-700 transition-colors"
            >
              {{ t('properties.basic.properties') }}
            </router-link>
          </li>
          <li class="text-gray-400">/</li>
          <li class="text-gray-900 font-medium truncate">
            {{ property?.title || t('common.loading') }}
          </li>
        </ol>
      </div>
    </nav>

    <!-- Loading State -->
    <div v-if="isLoading && !property" class="max-w-7xl mx-auto px-6 py-12">
      <div class="flex items-center justify-center h-64">
        <div class="text-center">
          <div
            class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent mb-4"
          ></div>
          <p class="text-gray-600">{{ t('common.loading') }}</p>
        </div>
      </div>
    </div>

    <!-- Error State -->
    <div v-else-if="error && !property" class="max-w-7xl mx-auto px-6 py-12">
      <div class="bg-red-50 border border-red-200 rounded-lg p-6 text-center">
        <XCircleIcon class="h-12 w-12 text-red-600 mx-auto mb-4" />
        <h3 class="text-lg font-semibold text-red-900 mb-2">
          {{ t('properties.messages.errors.notFound') }}
        </h3>
        <p class="text-red-700 mb-4">{{ error }}</p>
        <router-link
          to="/properties"
          class="inline-flex items-center px-4 py-2 bg-red-600 text-white rounded-md hover:bg-red-700 transition-colors"
        >
          <ArrowLeftIcon class="h-5 w-5 mr-2" />
          {{ t('common.backToList') }}
        </router-link>
      </div>
    </div>

    <!-- Property Detail Content -->
    <div v-else-if="property" class="max-w-7xl mx-auto px-6 py-8 space-y-6">
      <!-- Property Header -->
      <PropertyDetailHeader
        :property="property"
        :owner-name="ownerName"
        :engagements="propertyEngagements"
        :has-active-leases="hasActiveLeases"
        @edit="handleEdit"
        @delete="handleDelete"
        @share="handleShare"
      />

      <!-- Property Image Gallery -->
      <PropertyImageGallery
        :images="property.images"
        :title="property.title"
        @image-click="handleImageClick"
      />

      <!-- Tabbed Interface -->
      <div class="bg-white rounded-lg shadow">
        <!-- Tab Navigation -->
        <div class="border-b border-gray-200">
          <nav class="-mb-px flex space-x-8 px-6 overflow-x-auto" aria-label="Tabs">
            <button
              v-for="tab in tabs"
              :key="tab.id"
              @click="activeTab = tab.id"
              :class="[
                activeTab === tab.id
                  ? 'border-primary-600 text-primary-600'
                  : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300',
                'whitespace-nowrap py-4 px-1 border-b-2 font-medium text-sm transition-colors flex items-center gap-2'
              ]"
            >
              <component :is="tab.icon" class="h-5 w-5" />
              {{ t(tab.label) }}
            </button>
          </nav>
        </div>

        <!-- Tab Content -->
        <div class="p-6">
          <!-- Overview (always present) -->
          <PropertyOverviewTab
            v-if="activeTab === 'overview'"
            :property="property"
            :engagements="propertyEngagements"
          />

          <!-- Engagement tabs (dynamic) -->
          <PropertyRentalEngagementTab
            v-else-if="activeTab === 'engagement-rental'"
            :property="property"
            :engagement="getEngagementByType('rental')!"
          />
          <PropertyTaxEngagementTab
            v-else-if="activeTab === 'engagement-tax'"
            :property="property"
            :engagement="getEngagementByType('tax')!"
          />
          <PropertySalesEngagementTab
            v-else-if="activeTab === 'engagement-sales'"
            :property="property"
            :engagement="getEngagementByType('sales')!"
          />

          <!-- Legacy static tabs (fallback when no engagements) -->
          <PropertyUnitsTab
            v-else-if="activeTab === 'units'"
            :property="property"
          />
          <PropertyLeasesTab
            v-else-if="activeTab === 'leases'"
            :property="property"
          />
          <PropertyFinancialsTab
            v-else-if="activeTab === 'financials'"
            :property="property"
          />
          <PropertyRentersTab
            v-else-if="activeTab === 'renters'"
            :property="property"
          />
          <PropertyMaintenanceTab
            v-else-if="activeTab === 'maintenance'"
            :property="property"
          />

          <!-- Images -->
          <PropertyImagesTab
            v-else-if="activeTab === 'images'"
            :property="property"
            @refresh="fetchPropertyData"
          />

          <!-- Documents (always present) -->
          <PropertyDocumentsTab
            v-else-if="activeTab === 'documents'"
            :property="property"
          />

          <!-- Expenses tab -->
          <div v-else-if="activeTab === 'expenses'">
            <ExpenseListView :pre-filter="{ property_id: property.id }" />
          </div>
        </div>
      </div>
    </div>

    <!-- Image Modal -->
    <PropertyImageModal
      v-if="showImageModal"
      :images="property?.images || []"
      :current-index="currentImageIndex"
      @close="showImageModal = false"
      @next="nextImage"
      @previous="previousImage"
    />
  </div>
</template>

<script setup lang="ts">
import { partyName, titledPartyName } from '@/utils/partyName'
import { useToast } from '@/composables/useToast'
import { confirmDialog } from '@/composables/useConfirmDialog'
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { usePropertyStore } from '@/stores/property'
import { useOwnerStore } from '@/stores/owner'
import { engagementApi } from '@/services/engagementApi'
import { leaseApi } from '@/services/leaseApi'
import {
  InformationCircleIcon,
  CurrencyDollarIcon,
  UserGroupIcon,
  WrenchScrewdriverIcon,
  DocumentTextIcon,
  BuildingOfficeIcon,
  XCircleIcon,
  ArrowLeftIcon,
  HomeIcon,
  BuildingLibraryIcon,
  TagIcon,
  PhotoIcon,
  ReceiptPercentIcon,
} from '@heroicons/vue/24/outline'
import PropertyDetailHeader from '../components/PropertyDetailHeader.vue'
import PropertyImageGallery from '../components/PropertyImageGallery.vue'
import PropertyImageModal from '../components/PropertyImageModal.vue'
import PropertyOverviewTab from '../components/tabs/PropertyOverviewTab.vue'
import PropertyFinancialsTab from '../components/tabs/PropertyFinancialsTab.vue'
import PropertyRentersTab from '../components/tabs/PropertyRentersTab.vue'
import PropertyUnitsTab from '../components/tabs/PropertyUnitsTab.vue'
import PropertyMaintenanceTab from '../components/tabs/PropertyMaintenanceTab.vue'
import PropertyDocumentsTab from '../components/tabs/PropertyDocumentsTab.vue'
import PropertyImagesTab from '../components/tabs/PropertyImagesTab.vue'
import PropertyLeasesTab from '../components/tabs/PropertyLeasesTab.vue'
import PropertyRentalEngagementTab from '../components/tabs/PropertyRentalEngagementTab.vue'
import ExpenseListView from '@/features/expenses/views/ExpenseListView.vue'
import PropertyTaxEngagementTab from '../components/tabs/PropertyTaxEngagementTab.vue'
import PropertySalesEngagementTab from '../components/tabs/PropertySalesEngagementTab.vue'
import type { Property } from '@/types/property'
import type { Engagement, EngagementType } from '@/types/engagement'

const notify = useToast()

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const propertyStore = usePropertyStore()
const ownerStore = useOwnerStore()

// State
const showImageModal = ref(false)
const currentImageIndex = ref(0)
const activeTab = ref<string>('overview')
const propertyEngagements = ref<Engagement[]>([])
const engagementsLoading = ref(false)
const ownerName = ref<string>('')
const hasActiveLeases = ref(false)

// Computed
const property = computed(() => propertyStore.currentProperty)
const isLoading = computed(() => propertyStore.isLoading)
const error = computed(() => propertyStore.error)

// Engagement type → icon mapping
const engagementTypeIcons: Record<EngagementType, typeof HomeIcon> = {
  rental: HomeIcon,
  tax: BuildingLibraryIcon,
  sales: TagIcon
}

// Dynamic tab configuration
const tabs = computed(() => {
  const overviewTab = {
    id: 'overview',
    label: 'properties.detail.tabs.overview',
    icon: InformationCircleIcon
  }

  const imagesTab = {
    id: 'images',
    label: 'properties.detail.tabs.images',
    icon: PhotoIcon
  }

  const documentsTab = {
    id: 'documents',
    label: 'properties.detail.tabs.documents',
    icon: DocumentTextIcon
  }

  const expensesTab = {
    id: 'expenses',
    label: 'expenses.list.title',
    icon: ReceiptPercentIcon
  }

  // If property has engagements, use engagement-driven tabs
  if (propertyEngagements.value.length > 0) {
    const engagementTabs = propertyEngagements.value.map(eng => ({
      id: `engagement-${eng.engagement_type}`,
      label: `properties.detail.engagementTabs.${eng.engagement_type}.label`,
      icon: engagementTypeIcons[eng.engagement_type] || DocumentTextIcon
    }))

    return [overviewTab, ...engagementTabs, expensesTab, imagesTab, documentsTab]
  }

  // Legacy fallback: show all static tabs when no engagements exist
  return [
    overviewTab,
    { id: 'units', label: 'properties.detail.tabs.units', icon: BuildingOfficeIcon },
    { id: 'leases', label: 'properties.detail.tabs.leases', icon: DocumentTextIcon },
    { id: 'financials', label: 'properties.detail.tabs.financials', icon: CurrencyDollarIcon },
    { id: 'renters', label: 'properties.detail.tabs.renters', icon: UserGroupIcon },
    { id: 'maintenance', label: 'properties.detail.tabs.maintenance', icon: WrenchScrewdriverIcon },
    expensesTab,
    imagesTab,
    documentsTab
  ]
})

function getEngagementByType(type: EngagementType): Engagement | undefined {
  return propertyEngagements.value.find(e => e.engagement_type === type)
}

// Methods
async function fetchPropertyData() {
  const propertyId = route.params.id as string

  if (!propertyId) {
    return
  }

  try {
    await propertyStore.fetchProperty(propertyId)
    await Promise.all([
      fetchPropertyEngagements(propertyId),
      fetchPropertyLeaseStatus(propertyId)
    ])
    // Resolve owner name from owner store
    const prop = propertyStore.currentProperty
    if (prop?.ownerId) {
      try {
        const owner = await ownerStore.getOwnerById(prop.ownerId)
        if (owner) {
          ownerName.value = titledPartyName(owner, t)
        }
      } catch {
        // Owner name is non-critical
      }
    }
  } catch (err: any) {
    console.error('Error fetching property:', err)
  }
}

async function fetchPropertyLeaseStatus(propertyId: string) {
  try {
    const response = await leaseApi.getLeases({ propertyId, status: 'active' as any })
    const leases = response.leases || (Array.isArray(response) ? response : [])
    hasActiveLeases.value = leases.length > 0
  } catch {
    hasActiveLeases.value = false
  }
}

async function fetchPropertyEngagements(propertyId: string) {
  engagementsLoading.value = true
  try {
    const engagements = await engagementApi.getByProperty(propertyId)
    propertyEngagements.value = engagements
  } catch (err) {
    // Silently fall back to static tabs if engagement API fails
    console.warn('Could not load engagements for property:', err)
    propertyEngagements.value = []
  } finally {
    engagementsLoading.value = false
  }
}

function handleEdit() {
  if (property.value) {
    router.push({
      name: 'properties-edit',
      params: { id: property.value.id }
    })
  }
}

async function handleDelete() {
  if (property.value) {
    if (await confirmDialog({ message: t('properties.messages.confirmations.delete'), tone: 'danger' })) {
      propertyStore.deleteProperty(property.value.id)
        .then(() => {
          router.push({ name: 'properties-list' })
        })
        .catch((err) => {
          console.error('Failed to delete property:', err)
        })
    }
  }
}

function handleShare() {
  if (property.value) {
    const url = window.location.href
    navigator.clipboard.writeText(url).then(() => {
      notify.success(t('common.linkCopied'))
    })
  }
}

function handleImageClick(index: number) {
  currentImageIndex.value = index
  showImageModal.value = true
}

function nextImage() {
  if (property.value && currentImageIndex.value < property.value.images.length - 1) {
    currentImageIndex.value++
  }
}

function previousImage() {
  if (currentImageIndex.value > 0) {
    currentImageIndex.value--
  }
}

// Watch for route changes (e.g., navigating to different property)
watch(() => route.params.id, () => {
  if (route.name === 'properties-detail') {
    fetchPropertyData()
  }
})

// Watch for tab query parameter
watch(() => route.query.tab, (newTab) => {
  if (newTab && typeof newTab === 'string') {
    activeTab.value = newTab
  }
}, { immediate: true })

// Update URL when tab changes
watch(activeTab, (newTab) => {
  if (route.query.tab !== newTab) {
    router.replace({ query: { ...route.query, tab: newTab } })
  }
})

// Lifecycle
onMounted(() => {
  fetchPropertyData()
})
</script>

<style scoped>
/* Add any custom styles here */
</style>
