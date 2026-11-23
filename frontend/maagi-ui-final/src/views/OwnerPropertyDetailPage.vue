<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter, RouterLink } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { useFormatting } from '@/composables/useFormatting'
import { buildAuthenticatedFileUrl } from '@/utils/fileUrl'
import {
  MapPin,
  Home,
  Building2,
  Bed,
  Bath,
  Wrench,
  FileText,
  Receipt,
  ChevronLeft,
  ChevronRight,
  Image as ImageIcon,
  ArrowRight,
  Calendar,
  LayoutDashboard,
} from 'lucide-vue-next'
import { propertyApi } from '@/services/propertyApi'
import { maintenanceApi } from '@/services/maintenanceApi'
import type { Property, PropertyImage } from '@/types/property'
import type { MaintenanceRequest } from '@/services/maintenanceApi'
import PageHeader from '@/components/ui/PageHeader.vue'
import SinglePropertyMap from '@/components/properties/SinglePropertyMap.vue'

const route = useRoute()
const router = useRouter()
const { t } = useTranslation()
const { date } = useFormatting()

const property = ref<Property | null>(null)
const maintenanceRequests = ref<MaintenanceRequest[]>([])
const isLoading = ref(true)
const currentImageIndex = ref(0)

const propertyId = computed(() => route.params.id as string)

const breadcrumbItems = computed(() => [
  { label: t('owner.dashboard.title', 'My Dashboard'), path: '/owner-dashboard' },
  { label: t('owner.dashboard.myProperties', 'My Properties'), path: '/owner-dashboard' },
  { label: property.value?.title ?? t('common.property', 'Property') },
])

// Status pill: primary for most; green only for Rented (Active)
const getPropertyStatusBadge = (status: string) => {
  const normalized = (status || '').toLowerCase()
  if (normalized === 'rented') return 'bg-green-100 text-green-700'
  return 'bg-primary-100 text-primary-700'
}

const getPropertyStatusText = (status: string) => {
  const statusMap: Record<string, string> = {
    available: t('common.available', 'Available'),
    rented: t('common.rented', 'Rented'),
    maintenance: t('common.maintenance', 'Maintenance'),
    sold: t('common.sold', 'Sold'),
  }
  return statusMap[status] || status
}

const maintenanceStatusClass = (status: string) => {
  const map: Record<string, string> = {
    pending: 'bg-primary-100 text-primary-700',
    scheduled: 'bg-primary-100 text-primary-700',
    in_progress: 'bg-amber-100 text-amber-700',
    completed: 'bg-green-100 text-green-700',
    cancelled: 'bg-muted text-muted-foreground',
  }
  return map[status] || 'bg-primary-100 text-primary-700'
}

const getImages = computed(() => {
  if (!property.value?.images?.length) return []
  return property.value.images
    .map((img: PropertyImage & { file_url?: string }) => buildAuthenticatedFileUrl(img.image_url || img.thumbnail_url || img.file_url))
    .filter(Boolean)
})

const hasImages = computed(() => getImages.value.length > 0)
const currentImage = computed(() => getImages.value[currentImageIndex.value] || getImages.value[0] || null)

const propertyBedrooms = computed(() => property.value?.characteristics?.bedrooms ?? 0)
const propertyBathrooms = computed(() => property.value?.characteristics?.bathrooms ?? 0)
const propertyArea = computed(() => property.value?.characteristics?.total_area ?? 0)

const fullAddress = computed(() => {
  const p = property.value
  if (!p) return ''
  const parts = [
    p.address?.street,
    p.neighborhood,
    [p.city, p.region].filter(Boolean).join(', '),
    p.country,
  ].filter(Boolean)
  return parts.join(' · ')
})

const formatDate = (dateString?: string) => {
  if (!dateString) return t('common.notAvailable', 'N/A')
  return date(dateString)
}

const fetchProperty = async () => {
  if (!propertyId.value) return
  isLoading.value = true
  try {
    property.value = await propertyApi.getPropertyById(propertyId.value)
  } catch (error) {
    console.error('Failed to fetch property:', error)
    property.value = null
  } finally {
    isLoading.value = false
  }
}

const fetchMaintenance = async () => {
  if (!propertyId.value) return
  try {
    const res = await maintenanceApi.listRequests({ property_id: propertyId.value, page_size: 20 })
    maintenanceRequests.value = res.requests || []
  } catch (_) {
    maintenanceRequests.value = []
  }
}

onMounted(async () => {
  await fetchProperty()
  if (property.value) await fetchMaintenance()
})

const goBack = () => router.push('/owner-dashboard')
const viewMaintenanceRequest = (id: string) => router.push(`/maintenance/requests/${id}`)

const nextImage = () => {
  const max = getImages.value.length - 1
  currentImageIndex.value = currentImageIndex.value < max ? currentImageIndex.value + 1 : 0
}
const prevImage = () => {
  const max = getImages.value.length - 1
  currentImageIndex.value = currentImageIndex.value > 0 ? currentImageIndex.value - 1 : max
}
</script>

<template>
  <div class="bg-zinc-50 text-foreground">
    <div class="max-w-[1920px] mx-auto space-y-8">
      <!-- Page header -->
      <PageHeader
        :title="property ? property.title : t('common.property', 'Property')"
        :description="property && fullAddress ? fullAddress : (!property ? t('common.notFound', 'Not found') : undefined)"
        :breadcrumbs="breadcrumbItems"
      >
        <template #actions>
          <button
            type="button"
            class="inline-flex items-center gap-2 px-4 py-2 rounded-lg border border-border bg-card text-sm font-medium text-foreground hover:bg-muted/50 transition-colors"
            @click="goBack"
          >
            <LayoutDashboard class="w-4 h-4" />
            {{ t('common.backToDashboard', 'Back to Dashboard') }}
          </button>
        </template>
      </PageHeader>

      <!-- Loading -->
      <div v-if="isLoading" class="flex items-center justify-center min-h-[40vh]">
        <div class="animate-spin rounded-full h-12 w-12 border-4 border-border border-t-primary" />
      </div>

      <!-- Not found -->
      <div v-else-if="!property" class="bg-card border border-slate-100 rounded-3xl shadow-sm p-10 text-center max-w-xl mx-auto">
        <p class="text-muted-foreground">{{ t('owner.property.notFound', 'This property could not be loaded or you do not have access.') }}</p>
        <button
          type="button"
          class="mt-4 inline-flex items-center gap-2 px-4 py-2 rounded-lg border border-border bg-card text-sm font-medium text-foreground hover:bg-muted/50 transition-colors"
          @click="goBack"
        >
          {{ t('common.backToDashboard', 'Back to Dashboard') }}
        </button>
      </div>

      <!-- Property detail -->
      <template v-else>
        <div class="max-w-4xl mx-auto space-y-8">
          <!-- Image -->
          <div class="bg-card border border-slate-100 rounded-3xl overflow-hidden shadow-sm">
            <div class="relative h-56 sm:h-72 bg-muted">
              <template v-if="hasImages && currentImage">
                <img
                  :src="currentImage"
                  :alt="property.title"
                  class="absolute inset-0 w-full h-full object-cover"
                />
                <div v-if="getImages.length > 1" class="absolute inset-0 flex items-center justify-between px-2">
                  <button
                    type="button"
                    class="p-2 rounded-full bg-white/90 hover:bg-white border border-border text-primary-700"
                    :aria-label="$t('common.previousImage')"
                    @click="prevImage"
                  >
                    <ChevronLeft class="h-5 w-5" />
                  </button>
                  <button
                    type="button"
                    class="p-2 rounded-full bg-white/90 hover:bg-white border border-border text-primary-700"
                    :aria-label="$t('common.nextImage')"
                    @click="nextImage"
                  >
                    <ChevronRight class="h-5 w-5" />
                  </button>
                </div>
              </template>
              <div
                v-else
                class="absolute inset-0 flex flex-col items-center justify-center text-muted-foreground"
              >
                <ImageIcon class="w-12 h-12 mb-2" />
                <span class="text-sm font-medium">{{ t('features.properties.detail.noImage', 'No image') }}</span>
              </div>
            </div>
            <div class="px-6 py-4 border-t border-slate-100 flex flex-wrap items-center justify-between gap-3">
              <span
                class="inline-flex items-center px-2.5 py-1 rounded-full text-xs font-medium"
                :class="getPropertyStatusBadge(property.property_status)"
              >
                {{ getPropertyStatusText(property.property_status) }}
              </span>
              <p v-if="fullAddress" class="text-xs text-muted-foreground flex items-center gap-1.5">
                <MapPin class="h-3.5 w-3.5 shrink-0" />
                {{ fullAddress }}
              </p>
            </div>
          </div>

          <!-- Overview -->
          <div class="bg-card border border-slate-100 rounded-3xl p-8 shadow-sm">
            <div class="flex items-center gap-3 mb-4">
              <div class="w-px h-5 bg-slate-200 rounded-full" aria-hidden="true" />
              <h2 class="text-xl font-extrabold tracking-tight text-foreground">{{ t('common.overview', 'Overview') }}</h2>
            </div>
            <p v-if="property.description" class="text-sm text-foreground leading-relaxed mb-4">
              {{ property.description }}
            </p>
            <p v-else class="text-sm text-muted-foreground mb-4 italic">{{ t('common.addDescription', 'No description') }}</p>
            <div class="flex flex-wrap gap-4 text-sm font-medium text-foreground tabular-nums">
              <span class="flex items-center gap-2">
                <Bed class="h-4 w-4 text-slate-500" />
                {{ propertyBedrooms }} {{ t('common.bedrooms', 'Bedrooms') }}
              </span>
              <span class="flex items-center gap-2">
                <Bath class="h-4 w-4 text-slate-500" />
                {{ propertyBathrooms }} {{ t('common.bathrooms', 'Bathrooms') }}
              </span>
              <span v-if="propertyArea" class="flex items-center gap-2">
                <Home class="h-4 w-4 text-slate-500" />
                {{ propertyArea }} m²
              </span>
            </div>
          </div>

          <!-- Details -->
          <div class="bg-card border border-slate-100 rounded-3xl p-8 shadow-sm">
            <div class="flex items-center gap-3 mb-4">
              <div class="w-px h-5 bg-slate-200 rounded-full" aria-hidden="true" />
              <h2 class="text-xl font-extrabold tracking-tight text-foreground">{{ t('features.properties.detail.propertyInfo', 'Details') }}</h2>
            </div>
            <dl class="grid grid-cols-1 sm:grid-cols-2 gap-3 text-sm">
              <div class="flex justify-between py-2 border-b border-slate-100">
                <dt class="text-muted-foreground font-medium">{{ t('features.properties.detail.propertyType', 'Type') }}</dt>
                <dd class="font-medium text-foreground capitalize">{{ property.property_type || '—' }}</dd>
              </div>
              <div class="flex justify-between py-2 border-b border-slate-100">
                <dt class="text-muted-foreground font-medium">{{ t('features.properties.detail.condition', 'Condition') }}</dt>
                <dd class="font-medium text-foreground capitalize">{{ property.characteristics?.condition || '—' }}</dd>
              </div>
              <div class="flex justify-between py-2 border-b border-slate-100">
                <dt class="text-muted-foreground font-medium">{{ t('features.properties.detail.furnishing', 'Furnishing') }}</dt>
                <dd class="font-medium text-foreground capitalize">{{ property.characteristics?.furnishing || '—' }}</dd>
              </div>
              <div class="flex justify-between py-2 border-b border-slate-100">
                <dt class="text-muted-foreground font-medium">{{ t('features.properties.detail.yearBuilt', 'Year built') }}</dt>
                <dd class="font-medium text-foreground tabular-nums">{{ property.characteristics?.year_built || '—' }}</dd>
              </div>
            </dl>
          </div>

          <!-- Location / Map -->
          <div v-if="property.gps || fullAddress" class="bg-card border border-slate-100 rounded-3xl p-8 shadow-sm">
            <div class="flex items-center gap-3 mb-4">
              <div class="w-px h-5 bg-slate-200 rounded-full" aria-hidden="true" />
              <h2 class="text-xl font-extrabold tracking-tight text-foreground">{{ t('features.properties.detail.location', 'Location') }}</h2>
            </div>
            <p v-if="fullAddress" class="text-sm text-muted-foreground mb-4">{{ fullAddress }}</p>
            <div v-if="property.gps" class="rounded-xl overflow-hidden border border-slate-100 h-64">
              <SinglePropertyMap :property="property" />
            </div>
            <p v-else class="text-xs text-muted-foreground">{{ t('features.properties.detail.noLocationData', 'No map data') }}</p>
          </div>

          <!-- Maintenance requests -->
          <div class="bg-card border border-slate-100 rounded-3xl p-8 shadow-sm">
            <div class="flex items-center gap-3 mb-4">
              <div class="w-px h-5 bg-slate-200 rounded-full" aria-hidden="true" />
              <Wrench class="h-5 w-5 text-slate-500" />
              <h2 class="text-xl font-extrabold tracking-tight text-foreground">{{ t('owner.dashboard.maintenanceRequests', 'Maintenance') }}</h2>
            </div>
            <div v-if="maintenanceRequests.length === 0" class="text-sm text-muted-foreground py-4">
              {{ t('owner.dashboard.noMaintenanceRequests', 'No maintenance requests for this property.') }}
            </div>
            <ul v-else class="space-y-3">
              <li
                v-for="req in maintenanceRequests"
                :key="req.id"
                class="flex items-center justify-between gap-4 p-4 rounded-xl border border-slate-100 hover:bg-slate-50/50 transition-colors cursor-pointer"
                @click="viewMaintenanceRequest(req.id)"
              >
                <div class="min-w-0">
                  <p class="text-sm font-medium text-foreground font-sans truncate">{{ req.title }}</p>
                  <p class="text-xs text-muted-foreground font-sans flex items-center gap-1 mt-0.5">
                    <Calendar class="h-3 w-3 shrink-0" />
                    {{ formatDate(req.requested_date) }}
                  </p>
                </div>
                <span
                  class="shrink-0 inline-flex items-center px-2 py-0.5 rounded text-xs font-medium"
                  :class="maintenanceStatusClass(req.status)"
                >
                  {{ req.status }}
                </span>
                <ArrowRight class="h-4 w-4 text-slate-500 shrink-0" />
              </li>
            </ul>
          </div>

          <!-- Financial link -->
          <div class="bg-card border border-slate-100 rounded-3xl p-8 shadow-sm">
            <div class="flex items-center gap-3 mb-2">
              <div class="w-px h-5 bg-slate-200 rounded-full" aria-hidden="true" />
              <Receipt class="h-5 w-5 text-slate-500" />
              <h2 class="text-xl font-extrabold tracking-tight text-foreground">{{ t('common.financial', 'Financial') }}</h2>
            </div>
            <p class="text-sm text-muted-foreground mb-4">
              {{ t('owner.property.financialHint', 'View your statements and income in the financial center.') }}
            </p>
            <RouterLink
              to="/owner-financial"
              class="inline-flex items-center gap-2 px-4 py-2 rounded-lg border border-border bg-card text-sm font-medium text-foreground hover:bg-muted/50 transition-colors"
            >
              {{ t('owner.dashboard.viewFinancial', 'View Financial Details') }}
              <ArrowRight class="h-4 w-4" />
            </RouterLink>
          </div>

          <!-- Documents -->
          <div v-if="property.documents?.length" class="bg-card border border-slate-100 rounded-3xl p-8 shadow-sm">
            <div class="flex items-center gap-3 mb-4">
              <div class="w-px h-5 bg-slate-200 rounded-full" aria-hidden="true" />
              <FileText class="h-5 w-5 text-slate-500" />
              <h2 class="text-xl font-extrabold tracking-tight text-foreground">{{ t('features.properties.detail.documents', 'Documents') }}</h2>
            </div>
            <ul class="space-y-2">
              <li
                v-for="doc in property.documents"
                :key="doc.id"
                class="flex items-center justify-between gap-3 py-2 border-b border-slate-100 last:border-0"
              >
                <span class="text-sm font-medium text-foreground truncate">{{ doc.title || doc.document_type }}</span>
                <a
                  v-if="doc.file_url"
                  :href="buildAuthenticatedFileUrl(doc.file_url)"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="text-sm font-medium text-foreground hover:underline shrink-0"
                >
                  {{ t('common.view', 'View') }}
                </a>
              </li>
            </ul>
          </div>
        </div>
      </template>
    </div>
  </div>
</template>
