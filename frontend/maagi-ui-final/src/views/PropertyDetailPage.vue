<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { ChevronLeft, ChevronRight } from 'lucide-vue-next'
import Icon from '@/components/ui/Icon.vue'
import { propertyApi } from '@/services/propertyApi'
import { ownerApi } from '@/services/ownerApi'
import { engagementApi } from '@/services/engagementApi'
import { apiClient } from '@/services/apiClient'
import { useAuthStore } from '@/stores/auth'
import type { Property, PropertyImage, Unit } from '@/types/property'
import type { Owner } from '@/types/owner'
import type { Engagement } from '@/types/engagement'
import { Card, CardContent } from '@/components/ui/card'
import { buildAuthenticatedFileUrl } from '@/utils/fileUrl'
import SinglePropertyMap from '@/components/properties/SinglePropertyMap.vue'
import ManageUnitsSheet from '@/components/properties/ManageUnitsSheet.vue'
import PropertyStatusChangeDialog from '@/components/properties/PropertyStatusChangeDialog.vue'
import PageHeader from '@/components/ui/PageHeader.vue'

const route = useRoute()
const router = useRouter()
const { t } = useTranslation()
const authStore = useAuthStore()
// Check if user is an owner (owners get view-only; managers see engagements)
const isOwner = computed(() => {
  const user = authStore.user
  if (!user) return false
  const roles = (user.roles || []) as Array<{ name?: string; slug?: string }>
  return roles.some((role) => {
    const slug = role.slug?.toLowerCase() || ''
    const name = role.name?.toLowerCase() || ''
    if (slug.includes('agency')) return false
    return slug === 'property_owner' || (name.includes('owner') && !name.includes('agency'))
  })
})
const canViewEngagements = computed(() => !isOwner.value)

const property = ref<Property | null>(null)
const owner = ref<Owner | null>(null)
const units = ref<Unit[]>([])
const isLoading = ref(true)
const isLoadingOwner = ref(false)
const isLoadingUnits = ref(false)
const currentImageIndex = ref(0)
const isTransitioning = ref(false)
const activeTab = ref('overview')
const managerDisplayName = ref<string | null>(null)
const engagements = ref<Engagement[]>([])
const isLoadingEngagements = ref(false)

// Resolve user ID to display name (from API or current user). Returns null if unavailable.
const resolveUserDisplayName = async (userId: string): Promise<string | null> => {
  if (!userId) return null
  const current = authStore.user
  if (current?.id === userId) {
    const first = (current as { firstName?: string; first_name?: string }).firstName ?? (current as { first_name?: string }).first_name ?? ''
    const last = (current as { lastName?: string; last_name?: string }).lastName ?? (current as { last_name?: string }).last_name ?? ''
    const name = `${first} ${last}`.trim()
    return name || current.email || null
  }
  try {
    const response = await apiClient.get<{ data?: { first_name?: string; last_name?: string; email?: string }; first_name?: string; last_name?: string; email?: string }>(`/users/${userId}`)
    const data = response.data?.data ?? response.data
    if (!data) return null
    const first = data.first_name ?? (data as { firstName?: string }).firstName ?? ''
    const last = data.last_name ?? (data as { lastName?: string }).lastName ?? ''
    const name = `${first} ${last}`.trim()
    return name || data.email || null
  } catch {
    return null
  }
}

// Get property ID from route
const propertyId = computed(() => route.params.id as string)

onMounted(async () => {
  await fetchProperty()
  if (canViewEngagements.value && propertyId.value) {
    fetchEngagements()
  }
  document.addEventListener('click', handleClickOutsidePropertyActions)
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutsidePropertyActions)
})

const fetchProperty = async () => {
  isLoading.value = true
  managerDisplayName.value = null
  try {
    property.value = await propertyApi.getPropertyById(propertyId.value)

    // Fetch owner information if property has an owner_id
    if (property.value?.owner_id) {
      await fetchOwner(property.value.owner_id)
    }
    // Fetch units for this property
    await fetchUnits()
    // Resolve manager_id to display name
    const p = property.value
    if (p?.manager_id) {
      const name = await resolveUserDisplayName(p.manager_id)
      managerDisplayName.value = name
    }
  } catch (error) {
    console.error('Failed to fetch property:', error)
  } finally {
    isLoading.value = false
  }
}

const fetchUnits = async () => {
  if (!propertyId.value) return
  isLoadingUnits.value = true
  try {
    units.value = await propertyApi.getUnitsByProperty(propertyId.value)
  } catch (error) {
    console.error('Failed to fetch units:', error)
    units.value = []
  } finally {
    isLoadingUnits.value = false
  }
}

const fetchOwner = async (ownerId: string) => {
  isLoadingOwner.value = true
  try {
    owner.value = await ownerApi.getOwnerById(ownerId)
  } catch (error) {
    console.error('Failed to fetch owner:', error)
    owner.value = null
  } finally {
    isLoadingOwner.value = false
  }
}

const fetchEngagements = async () => {
  if (!propertyId.value) return
  isLoadingEngagements.value = true
  try {
    engagements.value = await engagementApi.getByProperty(propertyId.value)
  } catch (error) {
    console.error('Failed to fetch engagements:', error)
    engagements.value = []
  } finally {
    isLoadingEngagements.value = false
  }
}

const goToEngagementDetail = (engagementId: string) => {
  router.push({ name: 'engagements-detail', params: { id: engagementId } })
}

const ownerName = computed(() => {
  if (!owner.value) return 'N/A'
  if (['company', 'trust', 'partnership'].includes(owner.value.owner_type) && owner.value.company_name) {
    return owner.value.company_name
  }
  return `${owner.value.first_name || ''} ${owner.value.last_name || ''}`.trim() || owner.value.company_name || 'N/A'
})

const nextImage = () => {
  if (isTransitioning.value) return
  isTransitioning.value = true
  const maxIndex = getImages.value.length - 1
  if (currentImageIndex.value < maxIndex) {
    currentImageIndex.value++
  } else {
    currentImageIndex.value = 0
  }
  setTimeout(() => {
    isTransitioning.value = false
  }, 300)
}

const previousImage = () => {
  if (isTransitioning.value) return
  isTransitioning.value = true
  if (currentImageIndex.value > 0) {
    currentImageIndex.value--
  } else {
    currentImageIndex.value = getImages.value.length - 1
  }
  setTimeout(() => {
    isTransitioning.value = false
  }, 300)
}

const formatPrice = (amount: number, currency: string) => {
  const f = String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return (currency === 'XOF' || currency === 'XAF') ? f + ' FCFA' : f + ' ' + currency
}

const handleEmailOwner = () => {
  if (owner.value?.email) {
    window.location.href = `mailto:${owner.value.email}`
  }
}

const handleCallOwner = () => {
  if (owner.value?.phone) {
    window.location.href = `tel:${owner.value.phone}`
  }
}

const translateStatus = (status?: string) => {
  if (!status) return ''
  const s = status.toLowerCase()
  const exactKey = `features.properties.status.${s}`
  const translated = t(exactKey)
  if (translated !== exactKey) return translated
  return status.replace(/_/g, ' ').replace(/\b\w/g, (c) => c.toUpperCase())
}

const propertyBedrooms = computed(() => property.value?.characteristics?.bedrooms || 0)
const propertyBathrooms = computed(() => property.value?.characteristics?.bathrooms || 0)
const propertyArea = computed(() => property.value?.characteristics?.total_area || 0)

const getImages = computed(() => {
  if (property.value?.images && property.value.images.length > 0) {
    return property.value.images.map((img) => {
      const image = img as PropertyImage & { file_url?: string }
      const url = image.image_url || image.thumbnail_url || image.file_url
      return buildAuthenticatedFileUrl(url) || ''
    }).filter(Boolean)
  }
  return []
})

const hasImages = computed(() => getImages.value.length > 0)

const currentImage = computed(() => getImages.value[currentImageIndex.value] || getImages.value[0] || null)

const heroImageError = ref(false)
const onHeroImageError = () => { heroImageError.value = true }
const showHeroPlaceholder = computed(() => !hasImages.value || heroImageError.value)

watch(currentImage, () => { heroImageError.value = false })
watch(hasImages, (has) => {
  if (!has) currentImageIndex.value = 0
})

const handleEdit = () => {
  router.push(`/properties/${propertyId.value}/edit`)
}

const showManageUnits = ref(false)
const openManageUnits = () => {
  showManageUnits.value = true
}
const onUnitsSaved = () => {
  fetchUnits()
}

const showStatusChangeDialog = ref(false)
const onStatusSaved = () => {
  fetchProperty()
}

// More-actions dropdowns (primary + quick): close on outside click
const showMorePrimary = ref(false)
const showMoreQuick = ref(false)
const morePrimaryRef = ref<HTMLElement | null>(null)
const moreQuickRef = ref<HTMLElement | null>(null)
const closeMorePrimary = () => { showMorePrimary.value = false }
const closeMoreQuick = () => { showMoreQuick.value = false }
const toggleMorePrimary = () => { showMorePrimary.value = !showMorePrimary.value }
const toggleMoreQuick = () => { showMoreQuick.value = !showMoreQuick.value }
const handleClickOutsidePropertyActions = (e: MouseEvent) => {
  if (morePrimaryRef.value?.contains(e.target as Node)) return
  if (moreQuickRef.value?.contains(e.target as Node)) return
  closeMorePrimary()
  closeMoreQuick()
}

const goToRecordExpense = () => {
  router.push({
    name: 'expense-create',
    query: { property_id: propertyId.value },
  })
}

const goToAccountsForProperty = () => {
  router.push({ name: 'accounts', query: { property_id: propertyId.value } })
}

const goToEngagementsForProperty = () => {
  router.push({ name: 'property-engagements', params: { id: propertyId.value } })
}

const formatEngagementDate = (dateStr?: string) => {
  if (!dateStr) return '—'
  return new Date(dateStr).toLocaleDateString(undefined, { year: 'numeric', month: 'short', day: 'numeric' })
}

const recordExpenseLabel = computed(() => {
  const v = t('expenses.recordExpense')
  return typeof v === 'string' ? v : 'Record expense'
})

const documentCount = computed(() => property.value?.documents?.length ?? 0)
const imageCount = computed(() => getImages.value.length)

// Image deletion (#268). Backend soft-deletes the image record and async-cleans S3.
const deletingImageId = ref<string | null>(null)
async function handleDeleteImage(image: PropertyImage): Promise<void> {
  if (!property.value || !image?.id) return
  if (deletingImageId.value) return
  const confirmed = window.confirm(
    t('features.properties.detail.confirmDeleteImage', 'Remove this image from the property?'),
  )
  if (!confirmed) return
  deletingImageId.value = image.id
  try {
    await propertyApi.deletePropertyFile(property.value.id, image.id)
    // Optimistic local update — drop the image from the array so UI reflects
    // the removal immediately without a full refetch.
    if (property.value?.images) {
      property.value = {
        ...property.value,
        images: property.value.images.filter((img) => img.id !== image.id),
      }
    }
    // Re-anchor the active index if we removed the last image.
    const total = property.value?.images?.length ?? 0
    if (currentImageIndex.value >= total) {
      currentImageIndex.value = Math.max(0, total - 1)
    }
  } catch (err) {
    console.error('Failed to delete property image:', err)
    window.alert(t('features.properties.detail.deleteImageFailed', 'Failed to delete image'))
  } finally {
    deletingImageId.value = null
  }
}

// Owners get view-only; hide Units tab when viewer is owner (they should use owner-property page)
// Icons: Iconify strings for best-fit (see src/utils/icons.ts)
const tabs = computed(() => {
  const base = [
    { id: 'overview', label: t('features.properties.detail.overview'), icon: 'mdi:view-dashboard', count: null as number | null },
    { id: 'location', label: t('features.properties.detail.location'), icon: 'mdi:map-marker', count: null },
    { id: 'characteristics', label: t('features.properties.detail.characteristics'), icon: 'mdi:domain', count: null },
    { id: 'financial', label: t('common.financial'), icon: 'mdi:cash-multiple', count: null },
    { id: 'documents', label: t('features.properties.detail.documents'), icon: 'mdi:file-document-multiple', count: documentCount.value },
    { id: 'images', label: t('common.images'), icon: 'mdi:image-multiple', count: imageCount.value },
  ]
  if (!isOwner.value) {
    base.splice(3, 0, { id: 'units', label: t('features.properties.detail.units', 'Units'), icon: 'mdi:layers-outline', count: units.value.length })
    base.splice(4, 0, { id: 'engagements', label: t('engagements.title', 'Engagements'), icon: 'mdi:handshake', count: engagements.value.length })
  }
  return base
})

const priceLabel = computed(() => {
  const status = (property.value?.property_status ?? '') as string
  if (status.toLowerCase() === 'rented' || status.toLowerCase() === 'occupied') {
    return t('features.properties.detail.currentListPrice', 'Current list price')
  }
  return t('features.properties.detail.suggestedRent', 'Suggested rent')
})

const daysOnMarket = computed(() => {
  const created = property.value?.created_at
  if (!created) return null
  const start = new Date(created).getTime()
  const now = Date.now()
  const days = Math.floor((now - start) / (24 * 60 * 60 * 1000))
  return days >= 0 ? days : null
})

const ownerPhoneForWhatsApp = computed(() => {
  const raw = owner.value?.phone
  if (!raw) return null
  const digits = raw.replace(/\D/g, '')
  return digits ? `https://wa.me/${digits}` : null
})
</script>

<template>
  <div class="bg-zinc-50 overflow-x-hidden">
    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary"></div>
    </div>

    <!-- Property Detail -->
    <div v-else-if="property" class="max-w-7xl mx-auto">
      <!-- Page Header -->
      <PageHeader
        :title="property.title"
        :breadcrumbs="[
          { label: t('features.properties.title') || 'Properties', path: '/properties' },
          { label: property.title },
        ]"
      />

      <!-- Split Header: 70% Image, 30% Key Metrics (same row height so image matches right panel) -->
      <div class="grid lg:grid-cols-10 gap-6 mb-6 items-stretch">
        <!-- Left: Image Gallery (70%) -->
        <div class="lg:col-span-7 min-h-0 flex">
          <Card class="overflow-hidden p-0 flex-1 flex flex-col min-w-0">
            <div class="relative min-h-[280px] flex-1 bg-zinc-50">
              <!-- Fancy no-image placeholder -->
              <div
                v-show="showHeroPlaceholder"
                class="absolute inset-0 flex flex-col items-center justify-center text-zinc-500 overflow-hidden"
              >
                <div class="absolute inset-0 bg-gradient-to-br from-zinc-50 via-[#F8FAFC] to-[#E2E8F0] opacity-95" />
                <div class="absolute inset-0 opacity-[0.03]" style="background-image: url('data:image/svg+xml,%3Csvg width=\'60\' height=\'60\' viewBox=\'0 0 60 60\' xmlns=\'http://www.w3.org/2000/svg\'%3E%3Cg fill=\'none\' fill-rule=\'evenodd\'%3E%3Cg fill=\'%23062C25\' fill-opacity=\'1\'%3E%3Cpath d=\'M36 34v-4h-2v4h-4v2h4v4h2v-4h4v-2h-4zm0-30V0h-2v4h-4v2h4v4h2V6h4V4h-4zM6 34v-4H4v4H0v2h4v4h2v-4h4v-2H6zM6 4V0H4v4H0v2h4v4h2V6h4V4H6z\'/%3E%3C/g%3E%3C/g%3E%3C/svg%3E');" />
                <div class="relative flex flex-col items-center justify-center px-6">
                  <div class="w-20 h-20 rounded-2xl bg-white/80 border border-zinc-200 shadow-sm flex items-center justify-center mb-4 ring-4 ring-primary/5">
                    <Icon icon="mdi:image-outline" :size="40" class="text-primary/60" />
                  </div>
                  <p class="text-sm font-semibold uppercase tracking-widest text-zinc-500 mb-1">
                    {{ t('features.properties.detail.noImage', 'No image') }}
                  </p>
                  <p class="text-xs text-zinc-400 max-w-[200px] text-center">
                    {{ t('features.properties.detail.noImageHint', 'Add a photo to showcase this property') }}
                  </p>
                  <p v-if="property.title" class="mt-3 text-xs font-medium text-zinc-500/80 truncate max-w-[240px]">
                    {{ property.title }}
                  </p>
                </div>
              </div>
              <img
                v-show="!showHeroPlaceholder"
                :src="currentImage || undefined"
                :alt="property.title"
                class="absolute inset-0 w-full h-full object-cover"
                @error="onHeroImageError"
              />
              <div v-if="hasImages && !showHeroPlaceholder" class="absolute inset-0 bg-gradient-to-t from-black/60 to-transparent pointer-events-none" />

              <!-- Image Navigation -->
              <button
                v-if="getImages.length > 1 && !showHeroPlaceholder"
                @click="previousImage"
                class="absolute left-4 top-1/2 -translate-y-1/2 z-10 bg-white/90 hover:bg-white p-2.5 rounded-full shadow-lg transition-all disabled:opacity-50"
              >
                <ChevronLeft class="w-4 h-4" />
              </button>
              <button
                v-if="getImages.length > 1 && !showHeroPlaceholder"
                @click="nextImage"
                class="absolute right-4 top-1/2 -translate-y-1/2 z-10 bg-white/90 hover:bg-white p-2.5 rounded-full shadow-lg transition-all disabled:opacity-50"
              >
                <ChevronRight class="w-4 h-4" />
              </button>
            </div>
          </Card>
        </div>

        <!-- Right: Quick-Stat Ribbon (30%) -->
        <div class="lg:col-span-3">
          <Card class="h-full p-6 flex flex-col rounded-xl border border-slate-100">
            <!-- Property title + status + context -->
            <div class="mb-4">
              <h1 class="text-lg font-semibold text-slate-900 truncate pr-2">{{ property.title }}</h1>
              <p v-if="property.property_code" class="text-xs font-mono text-zinc-500 mt-0.5">
                {{ property.property_code }}
              </p>
              <div class="flex flex-wrap items-center gap-2 mt-1.5">
                <span
                  :class="{
                    'bg-primary-50 text-primary-700 border-primary-200': property.property_status === 'available' || property.property_status === 'fully_rented' || property.property_status === 'rented' || property.property_status === 'leased',
                    'bg-sky-50 text-sky-700 border-sky-200': property.property_status === 'partially_rented',
                    'bg-orange-50 text-orange-700 border-orange-200': property.property_status === 'maintenance',
                    'bg-amber-50 text-amber-700 border-amber-200': property.property_status === 'under_construction',
                    'bg-slate-100 text-slate-500 border-slate-200': property.property_status === 'sold',
                    'bg-yellow-50 text-yellow-700 border-yellow-200': (property.property_status as string) === 'draft' || (property.property_status as string) === 'pending',
                    'bg-red-50 text-red-700 border-red-200': (property.property_status as string) === 'terminated',
                    'bg-rose-50 text-rose-600 border-rose-200': (property.property_status as string) === 'inactive',
                  }"
                  class="inline-flex items-center px-2.5 py-1 rounded-md text-xs font-medium border"
                >
                  {{ translateStatus(property.property_status) }}
                </span>
                <span v-if="daysOnMarket != null" class="text-xs text-slate-500">
                  {{ daysOnMarket === 0 ? t('features.properties.detail.listedToday', 'Listed today') : `${daysOnMarket} ${t('features.properties.detail.daysOnMarketLabel', 'days on market')}` }}
                </span>
              </div>
            </div>

            <!-- Pricing hierarchy: label + bold focal price -->
            <div class="mb-4">
              <p class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest mb-1">
                {{ priceLabel }}
              </p>
              <p class="text-2xl font-bold text-slate-900 tracking-tight">
                {{
                  formatPrice(
                    property.current_value?.amount || property.purchase_price?.amount || 0,
                    property.current_value?.currency || property.purchase_price?.currency || 'XOF',
                  )
                }}
              </p>
            </div>

            <!-- Primary Actions: high-priority visible, rest in "More" dropdown -->
            <div v-if="!isOwner" class="space-y-2 mb-4">
              <p class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest mb-2">{{ t('features.properties.detail.primaryActions', 'Primary actions') }}</p>
              <button
                @click="handleEdit"
                class="w-full inline-flex items-center justify-center gap-2 px-4 py-2.5 bg-primary text-white rounded-lg hover:bg-primary-700 transition-colors text-sm font-medium"
              >
                <Icon icon="mdi:pencil" :size="16" />
                {{ t('common.buttons.edit') }}
              </button>
              <button
                @click="showStatusChangeDialog = true"
                class="w-full inline-flex items-center justify-center gap-2 px-4 py-2.5 bg-white border border-zinc-200 text-primary rounded-lg hover:bg-zinc-50 transition-colors text-sm font-medium"
              >
                {{ t('features.properties.statusChange.action', 'Change status') }}
              </button>
              <button
                @click="openManageUnits"
                class="w-full inline-flex items-center justify-center gap-2 px-4 py-2.5 bg-white border border-zinc-200 text-primary rounded-lg hover:bg-zinc-50 transition-colors text-sm font-medium"
              >
                <Icon icon="mdi:layers-outline" :size="16" />
                {{ t('features.properties.manageUnits.title', 'Manage units') }}
              </button>
              <div ref="morePrimaryRef" class="relative">
                <button
                  type="button"
                  @click.stop="toggleMorePrimary"
                  class="w-full inline-flex items-center justify-center gap-2 px-4 py-2.5 bg-white border border-zinc-200 text-primary rounded-lg hover:bg-zinc-50 transition-colors text-sm font-medium"
                >
                  <Icon icon="mdi:dots-horizontal" :size="16" />
                  {{ t('features.properties.detail.moreActions', 'More actions') }}
                  <Icon icon="mdi:chevron-down" :size="14" :class="showMorePrimary ? 'rotate-180' : ''" class="transition-transform" />
                </button>
                <Transition
                  enter-active-class="transition ease-out duration-100"
                  enter-from-class="opacity-0 scale-95"
                  enter-to-class="opacity-100 scale-100"
                  leave-active-class="transition ease-in duration-75"
                  leave-from-class="opacity-100 scale-100"
                  leave-to-class="opacity-0 scale-95"
                >
                  <div
                    v-show="showMorePrimary"
                    class="absolute left-0 right-0 top-full mt-1 z-50 rounded-lg border border-slate-200 bg-white shadow-lg py-1"
                  >
                    <button
                      type="button"
                      @click="goToRecordExpense(); closeMorePrimary()"
                      class="w-full flex items-center gap-2 px-3 py-2.5 text-sm text-slate-700 hover:bg-slate-50 text-left"
                    >
                      <Icon icon="mdi:receipt" :size="16" class="text-primary shrink-0" />
                      {{ recordExpenseLabel }}
                    </button>
                    <button
                      type="button"
                      @click="goToAccountsForProperty(); closeMorePrimary()"
                      class="w-full flex items-center gap-2 px-3 py-2.5 text-sm text-slate-700 hover:bg-slate-50 text-left"
                    >
                      <Icon icon="mdi:bank" :size="16" class="text-primary shrink-0" />
                      {{ t('accounts.financialAccounts', 'Financial accounts') }}
                    </button>
                    <button
                      type="button"
                      @click="goToEngagementsForProperty(); closeMorePrimary()"
                      class="w-full flex items-center gap-2 px-3 py-2.5 text-sm text-slate-700 hover:bg-slate-50 text-left"
                    >
                      <Icon icon="mdi:handshake" :size="16" class="text-primary shrink-0" />
                      {{ t('engagements.title', 'Engagements') }}
                    </button>
                  </div>
                </Transition>
              </div>
            </div>

            <!-- Property Type & Location -->
            <div class="mt-auto space-y-2 text-sm">
              <div class="flex items-center gap-2 text-zinc-500">
                <Icon icon="mdi:domain" :size="16" />
                <span class="capitalize">{{ t('features.properties.detail.propertyTypes.' + property.property_type, property.property_type) }}</span>
              </div>
              <div class="flex items-center gap-2 text-slate-500">
                <Icon icon="mdi:map-marker" :size="16" />
                <span class="truncate">{{ property.city }}, {{ property.country }}</span>
              </div>
            </div>
          </Card>
        </div>
      </div>

      <!-- Main Content with Tabs -->
      <div class="grid lg:grid-cols-3 gap-6">
        <!-- Left Column - Main Content -->
        <div class="lg:col-span-2 min-w-0">
          <!-- Tabs -->
          <Card class="border border-zinc-100 shadow-sm overflow-hidden">
            <div class="border-b border-zinc-200 -mx-px">
              <div class="flex overflow-x-auto scrollbar-hide overscroll-x-contain touch-pan-x">
                <button
                  v-for="tab in tabs"
                  :key="tab.id"
                  @click="activeTab = tab.id"
                  :class="[
                    'flex items-center gap-1.5 px-4 sm:px-6 py-3 sm:py-4 text-xs sm:text-sm font-medium border-b-2 transition-colors whitespace-nowrap shrink-0',
                    activeTab === tab.id
                      ? 'border-primary text-primary-700'
                      : 'border-transparent text-zinc-500 hover:text-zinc-800 hover:border-zinc-200',
                  ]"
                >
                  <Icon :icon="tab.icon" :size="16" class="shrink-0" :class="activeTab === tab.id ? 'text-primary' : ''" />
                  {{ tab.label }}{{ tab.count != null ? ` (${tab.count})` : '' }}
                </button>
              </div>
            </div>

            <CardContent class="p-4 sm:p-6">
              <!-- Overview Tab -->
              <div v-show="activeTab === 'overview'" class="space-y-6">
                <!-- Description - Condensed if empty -->
                <div v-if="property.description">
                  <h3 class="text-lg font-semibold mb-2 text-zinc-900">{{ t('common.description') }}</h3>
                  <p class="text-zinc-600 leading-relaxed">
                    {{ property.description }}
                  </p>
                </div>


                <!-- Legal info (when present) -->
                <div v-if="property.legal_info && typeof property.legal_info === 'object' && Object.keys(property.legal_info).length > 0">
                  <h3 class="text-lg font-semibold mb-3 text-zinc-900">{{ t('features.properties.detail.legalInfo', 'Legal info') }}</h3>
                  <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
                    <div v-if="(property.legal_info as Record<string, unknown>).title_deed_number" class="flex items-start gap-3 p-4 rounded-xl border border-slate-100 bg-slate-50/50">
                      <Icon icon="mdi:file-document-outline" :size="20" class="text-primary shrink-0 mt-0.5" />
                      <div class="min-w-0">
                        <p class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest">{{ t('features.properties.createProperty.titleDeedNumber', 'Title Deed Number') }}</p>
                        <p class="text-sm font-semibold text-slate-900 truncate">{{ (property.legal_info as Record<string, unknown>).title_deed_number }}</p>
                      </div>
                    </div>
                    <div v-if="(property.legal_info as Record<string, unknown>).title_deed_date" class="flex items-start gap-3 p-4 rounded-xl border border-slate-100 bg-slate-50/50">
                      <Icon icon="mdi:calendar" :size="20" class="text-primary shrink-0 mt-0.5" />
                      <div class="min-w-0">
                        <p class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest">{{ t('features.properties.createProperty.titleDeedDate', 'Title Deed Date') }}</p>
                        <p class="text-sm font-semibold text-slate-900">{{ new Date(String((property.legal_info as Record<string, unknown>).title_deed_date)).toLocaleDateString() }}</p>
                      </div>
                    </div>
                    <div v-if="(property.legal_info as Record<string, unknown>).land_certificate" class="flex items-start gap-3 p-4 rounded-xl border border-slate-100 bg-slate-50/50">
                      <Icon icon="mdi:certificate-outline" :size="20" class="text-primary shrink-0 mt-0.5" />
                      <div class="min-w-0">
                        <p class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest">{{ t('features.properties.createProperty.landCertificate', 'Land Certificate') }}</p>
                        <p class="text-sm font-semibold text-slate-900 truncate">{{ (property.legal_info as Record<string, unknown>).land_certificate }}</p>
                      </div>
                    </div>
                    <div v-if="(property.legal_info as Record<string, unknown>).tax_id" class="flex items-start gap-3 p-4 rounded-xl border border-slate-100 bg-slate-50/50">
                      <Icon icon="mdi:identifier" :size="20" class="text-primary shrink-0 mt-0.5" />
                      <div class="min-w-0">
                        <p class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest">{{ t('features.properties.createProperty.taxId', 'Tax ID') }}</p>
                        <p class="text-sm font-semibold text-slate-900 truncate">{{ (property.legal_info as Record<string, unknown>).tax_id }}</p>
                      </div>
                    </div>
                    <div v-if="(property.legal_info as Record<string, unknown>).zoning_type" class="flex items-start gap-3 p-4 rounded-xl border border-slate-100 bg-slate-50/50">
                      <Icon icon="mdi:map-marker-radius" :size="20" class="text-primary shrink-0 mt-0.5" />
                      <div class="min-w-0">
                        <p class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest">{{ t('features.properties.createProperty.zoningType', 'Zoning Type') }}</p>
                        <p class="text-sm font-semibold text-slate-900 truncate">{{ (property.legal_info as Record<string, unknown>).zoning_type }}</p>
                      </div>
                    </div>
                    <div v-if="(property.legal_info as Record<string, unknown>).building_permit" class="flex items-start gap-3 p-4 rounded-xl border border-slate-100 bg-slate-50/50">
                      <Icon icon="mdi:office-building-cog" :size="20" class="text-primary shrink-0 mt-0.5" />
                      <div class="min-w-0">
                        <p class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest">{{ t('features.properties.createProperty.buildingPermit', 'Building Permit') }}</p>
                        <p class="text-sm font-semibold text-slate-900 truncate">{{ (property.legal_info as Record<string, unknown>).building_permit }}</p>
                      </div>
                    </div>
                    <div v-if="(property.legal_info as Record<string, unknown>).compliance_status" class="flex items-start gap-3 p-4 rounded-xl border border-slate-100 bg-slate-50/50">
                      <Icon icon="mdi:shield-check-outline" :size="20" class="text-primary shrink-0 mt-0.5" />
                      <div class="min-w-0">
                        <p class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest">{{ t('features.properties.createProperty.complianceStatus', 'Compliance Status') }}</p>
                        <p class="text-sm font-semibold text-slate-900 capitalize">{{ (property.legal_info as Record<string, unknown>).compliance_status }}</p>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Overview grid: stats -->
                <div class="grid grid-cols-2 gap-3">
                  <div class="flex items-center gap-2.5 p-3 sm:p-4 rounded-xl border border-zinc-100 bg-zinc-50/50">
                    <Icon icon="lucide:bed" :size="18" class="text-primary shrink-0" />
                    <div class="min-w-0">
                      <p class="text-sm font-semibold text-zinc-900">{{ propertyBedrooms ?? '—' }}</p>
                      <p class="text-[9px] sm:text-[10px] font-medium text-zinc-400 uppercase tracking-wider">{{ t('common.bedrooms') }}</p>
                    </div>
                  </div>
                  <div class="flex items-center gap-2.5 p-3 sm:p-4 rounded-xl border border-zinc-100 bg-zinc-50/50">
                    <Icon icon="lucide:bath" :size="18" class="text-primary shrink-0" />
                    <div class="min-w-0">
                      <p class="text-sm font-semibold text-zinc-900">{{ propertyBathrooms ?? '—' }}</p>
                      <p class="text-[9px] sm:text-[10px] font-medium text-zinc-400 uppercase tracking-wider">{{ t('common.bathroom') }}</p>
                    </div>
                  </div>
                  <div class="flex items-center gap-2.5 p-3 sm:p-4 rounded-xl border border-zinc-100 bg-zinc-50/50">
                    <Icon icon="lucide:square" :size="18" class="text-primary shrink-0" />
                    <div class="min-w-0">
                      <p class="text-sm font-semibold text-zinc-900">{{ propertyArea ?? '—' }} m²</p>
                      <p class="text-[9px] sm:text-[10px] font-medium text-zinc-400 uppercase tracking-wider">{{ t('common.area') }}</p>
                    </div>
                  </div>
                  <div class="flex items-center gap-2.5 p-3 sm:p-4 rounded-xl border border-zinc-100 bg-zinc-50/50">
                    <Icon icon="mdi:car-side" :size="18" class="text-primary shrink-0" />
                    <div class="min-w-0">
                      <p class="text-sm font-semibold text-zinc-900">{{ property.characteristics?.parking_spaces ?? '—' }}</p>
                      <p class="text-[9px] sm:text-[10px] font-medium text-zinc-400 uppercase tracking-wider">{{ t('features.properties.detail.features.parking') }}</p>
                    </div>
                  </div>
                </div>

                <!-- Features -->
                <div>
                  <h3 class="text-lg font-semibold mb-3">
                    {{ t('features.properties.detail.featuresAmenities') }}
                  </h3>
                  <div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-2">
                    <div
                      v-if="property.characteristics?.features?.has_garden"
                      class="flex items-center gap-2 text-sm p-2 bg-muted rounded"
                    >
                      <Icon icon="mdi:check-circle" :size="16" class="text-primary" />
                      {{ t('features.properties.detail.features.garden') }}
                    </div>
                    <div
                      v-if="property.characteristics?.features?.has_pool"
                      class="flex items-center gap-2 text-sm p-2 bg-muted rounded"
                    >
                      <Icon icon="mdi:check-circle" :size="16" class="text-primary" />
                      {{ t('features.properties.detail.features.pool') }}
                    </div>
                    <div
                      v-if="property.characteristics?.features?.has_balcony"
                      class="flex items-center gap-2 text-sm p-2 bg-muted rounded"
                    >
                      <Icon icon="mdi:check-circle" :size="16" class="text-primary" />
                      {{ t('features.properties.detail.features.balcony') }}
                    </div>
                    <div
                      v-if="property.characteristics?.features?.has_security"
                      class="flex items-center gap-2 text-sm p-2 bg-muted rounded"
                    >
                      <Icon icon="mdi:check-circle" :size="16" class="text-primary" />
                      {{ t('features.properties.detail.features.security') }}
                    </div>
                    <div
                      v-if="property.characteristics?.utilities?.electricity"
                      class="flex items-center gap-2 text-sm p-2 bg-muted rounded"
                    >
                      <Icon icon="mdi:check-circle" :size="16" class="text-primary" />
                      {{ t('features.properties.detail.features.electricity') }}
                    </div>
                    <div
                      v-if="property.characteristics?.utilities?.water"
                      class="flex items-center gap-2 text-sm p-2 bg-muted rounded"
                    >
                      <Icon icon="mdi:check-circle" :size="16" class="text-primary" />
                      {{ t('features.properties.detail.features.water') }}
                    </div>
                    <div
                      v-if="property.characteristics?.utilities?.internet"
                      class="flex items-center gap-2 text-sm p-2 bg-muted rounded"
                    >
                      <Icon icon="mdi:check-circle" :size="16" class="text-primary" />
                      {{ t('features.properties.detail.features.internet') }}
                    </div>
                  </div>
                </div>

                <!-- Engagements (managers only) -->
                <div v-if="canViewEngagements" class="space-y-3">
                  <div class="flex items-center justify-between">
                    <h3 class="text-lg font-semibold text-zinc-900">
                      {{ t('engagements.title', 'Engagements') }}
                    </h3>
                    <button
                      type="button"
                      @click="goToEngagementsForProperty"
                      class="text-sm font-medium text-primary hover:text-primary-700"
                    >
                      {{ t('features.properties.detail.viewAllEngagements', 'View all') }}
                    </button>
                  </div>
                  <div v-if="isLoadingEngagements" class="flex items-center justify-center py-8">
                    <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary"></div>
                  </div>
                  <div v-else-if="engagements.length === 0" class="rounded-xl border border-slate-100 bg-slate-50/50 p-6 text-center">
                    <Icon icon="mdi:handshake-outline" :size="32" class="text-slate-400 mx-auto mb-2" />
                    <p class="text-sm text-slate-600">{{ t('engagements.empty.title', 'No engagements found.') }}</p>
                    <p class="text-xs text-slate-500 mt-1">{{ t('features.properties.detail.noEngagementsHint', 'Add rental, sales or tax mandates for this property.') }}</p>
                    <button
                      type="button"
                      @click="goToEngagementsForProperty"
                      class="mt-3 text-sm font-medium text-primary hover:text-primary-700"
                    >
                      {{ t('engagements.createEngagement', 'Add engagement') }}
                    </button>
                  </div>
                  <div v-else class="space-y-2">
                    <div
                      v-for="eng in engagements"
                      :key="eng.id"
                      class="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-slate-100 bg-slate-50/50 p-4 hover:bg-slate-100/50 cursor-pointer transition-colors"
                      @click="goToEngagementDetail(eng.id)"
                    >
                      <div class="flex flex-wrap items-center gap-2">
                        <span class="inline-flex rounded-full px-2.5 py-0.5 text-xs font-medium bg-primary-50 text-primary-700 border border-primary-200">
                          {{ t(`engagements.types.${eng.engagement_type}`, eng.engagement_type) }}
                        </span>
                        <span class="inline-flex rounded-full px-2.5 py-0.5 text-xs font-medium bg-slate-100 text-slate-700">
                          {{ t(`engagements.status.${eng.status}`, eng.status) }}
                        </span>
                        <span v-if="eng.commission_rate != null" class="text-sm text-slate-600">{{ eng.commission_rate }}%</span>
                      </div>
                      <div class="flex flex-wrap items-center gap-3 text-sm text-slate-600">
                        <span v-if="eng.owner_name">{{ eng.owner_name }}</span>
                        <span>{{ formatEngagementDate(eng.start_date) }} – {{ formatEngagementDate(eng.end_date) }}</span>
                      </div>
                      <Icon icon="mdi:chevron-right" :size="18" class="text-slate-400 shrink-0" />
                    </div>
                  </div>
                </div>
              </div>

              <!-- Engagements Tab (managers only) -->
              <div v-show="canViewEngagements && activeTab === 'engagements'" class="space-y-6">
                <div class="flex items-center justify-between">
                  <h3 class="text-lg font-semibold text-zinc-900">
                    {{ t('engagements.title', 'Engagements') }}
                  </h3>
                  <button
                    type="button"
                    @click="goToEngagementsForProperty"
                    class="inline-flex items-center gap-2 px-4 py-2 rounded-lg border border-primary-200 text-primary-700 hover:bg-primary-50 text-sm font-medium"
                  >
                    {{ t('engagements.createEngagement', 'Add engagement') }}
                  </button>
                </div>
                <div v-if="isLoadingEngagements" class="flex items-center justify-center py-12">
                  <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary"></div>
                </div>
                <div v-else-if="engagements.length === 0" class="rounded-xl border border-slate-100 bg-slate-50/50 p-12 text-center">
                  <Icon icon="mdi:handshake-outline" :size="48" class="text-slate-400 mx-auto mb-4" />
                  <p class="text-sm font-medium text-slate-600">{{ t('engagements.empty.title', 'No engagements found.') }}</p>
                  <p class="text-xs text-slate-500 mt-2">{{ t('features.properties.detail.noEngagementsHint', 'Add rental, sales or tax mandates for this property.') }}</p>
                  <button
                    type="button"
                    @click="goToEngagementsForProperty"
                    class="mt-4 inline-flex items-center gap-2 px-4 py-2 rounded-lg bg-primary text-white hover:bg-primary-700 text-sm font-medium"
                  >
                    {{ t('engagements.createEngagement', 'Add engagement') }}
                  </button>
                </div>
                <div v-else class="space-y-2">
                  <div
                    v-for="eng in engagements"
                    :key="eng.id"
                    class="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-slate-100 bg-slate-50/50 p-4 hover:bg-slate-100/50 cursor-pointer transition-colors"
                    @click="goToEngagementDetail(eng.id)"
                  >
                    <div class="flex flex-wrap items-center gap-2">
                      <span class="inline-flex rounded-full px-2.5 py-0.5 text-xs font-medium bg-primary-50 text-primary-700 border border-primary-200">
                        {{ t(`engagements.types.${eng.engagement_type}`, eng.engagement_type) }}
                      </span>
                      <span class="inline-flex rounded-full px-2.5 py-0.5 text-xs font-medium bg-slate-100 text-slate-700">
                        {{ t(`engagements.status.${eng.status}`, eng.status) }}
                      </span>
                      <span v-if="eng.commission_rate != null" class="text-sm text-slate-600">{{ eng.commission_rate }}%</span>
                    </div>
                    <div class="flex flex-wrap items-center gap-3 text-sm text-slate-600">
                      <span v-if="eng.owner_name">{{ eng.owner_name }}</span>
                      <span>{{ formatEngagementDate(eng.start_date) }} – {{ formatEngagementDate(eng.end_date) }}</span>
                    </div>
                    <Icon icon="mdi:chevron-right" :size="18" class="text-slate-400 shrink-0" />
                  </div>
                </div>
              </div>

              <!-- Location Tab -->
              <div v-show="activeTab === 'location'">
                <div class="space-y-4">
                  <div>
                    <h3 class="text-lg font-semibold mb-2">{{ t('features.properties.detail.address') }}</h3>
                    <p class="text-muted-foreground">
                      <template v-if="property.address?.street">{{ property.address.street }}<br /></template>
                      <template v-if="property.address?.district">{{ property.address.district }}<br /></template>
                      <template v-if="property.neighborhood">{{ property.neighborhood }}<br /></template>
                      {{ property.city }}{{ property.region ? `, ${property.region}` : '' }}<br />
                      {{ property.country }}
                    </p>
                  </div>
                  <div v-if="property.gps?.latitude != null && property.gps?.longitude != null">
                    <h3 class="text-sm font-semibold text-muted-foreground mb-2">{{ t('features.properties.detail.gpsCoordinates', 'GPS coordinates') }}</h3>
                    <p class="text-sm font-mono text-muted-foreground mb-3">
                      {{ property.gps.latitude }}, {{ property.gps.longitude }}
                    </p>
                    <div class="aspect-video rounded-lg overflow-hidden border border-border">
                      <SinglePropertyMap :property="property" />
                    </div>
                  </div>
                  <div v-else class="aspect-video bg-muted rounded-lg flex items-center justify-center border border-border">
                    <div class="text-center">
                      <Icon icon="mdi:map-marker" :size="64" class="text-muted-foreground mx-auto mb-2 block" />
                      <p class="text-sm text-muted-foreground">{{ t('features.properties.detail.noLocationData') || 'No location data available' }}</p>
                    </div>
                  </div>
                  <div v-if="property.location_data && typeof property.location_data === 'object' && Object.keys(property.location_data).length > 0">
                    <h3 class="text-sm font-semibold text-muted-foreground mb-2">{{ t('features.properties.detail.locationData', 'Location data') }}</h3>
                    <pre class="text-xs bg-muted p-3 rounded-lg overflow-x-auto">{{ JSON.stringify(property.location_data, null, 2) }}</pre>
                  </div>
                </div>
              </div>

              <!-- Characteristics Tab -->
              <div v-show="activeTab === 'characteristics'">
                <div class="space-y-6">
                  <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
                    <div>
                      <h3 class="text-sm font-semibold mb-3 text-muted-foreground">
                        {{ t('features.properties.detail.propertyInfo') }}
                      </h3>
                      <div class="space-y-3">
                        <div class="flex justify-between py-2 border-b">
                          <span class="text-muted-foreground">{{
                            t('features.properties.detail.propertyType')
                          }}</span>
                          <span class="font-medium">{{ property.property_type ? t('features.properties.detail.propertyTypes.' + property.property_type, property.property_type) : '—' }}</span>
                        </div>
                        <div class="flex justify-between py-2 border-b">
                          <span class="text-muted-foreground">{{
                            t('features.properties.detail.condition')
                          }}</span>
                          <span class="font-medium">{{
                            property.characteristics?.condition ? t('features.properties.detail.conditions.' + property.characteristics.condition, property.characteristics.condition) : '—'
                          }}</span>
                        </div>
                        <div class="flex justify-between py-2 border-b">
                          <span class="text-muted-foreground">{{
                            t('features.properties.detail.furnishing')
                          }}</span>
                          <span class="font-medium">{{
                            property.characteristics?.furnishing ? t('features.properties.detail.furnishings.' + property.characteristics.furnishing, property.characteristics.furnishing) : '—'
                          }}</span>
                        </div>
                        <div class="flex justify-between py-2 border-b">
                          <span class="text-muted-foreground">{{
                            t('features.properties.detail.yearBuilt')
                          }}</span>
                          <span class="font-medium">{{
                            property.characteristics?.year_built || t('common.notAvailable', 'N/A')
                          }}</span>
                        </div>
                        <div class="flex justify-between py-2 border-b">
                          <span class="text-muted-foreground">{{
                            t('features.properties.detail.propertyCode')
                          }}</span>
                          <span class="font-medium font-mono text-sm">{{
                            property.property_code ?? '—'
                          }}</span>
                        </div>
                        <div class="flex justify-between py-2 border-b">
                          <span class="text-muted-foreground">{{
                            t('features.properties.detail.propertyCodeVersion', 'Code version')
                          }}</span>
                          <span class="font-medium">{{ property.property_code_version ?? '—' }}</span>
                        </div>
                        <div class="flex justify-between py-2 border-b">
                          <span class="text-muted-foreground">{{ t('features.properties.detail.isMultiUnit', 'Multi-unit') }}</span>
                          <span class="font-medium">{{ property.is_multi_unit ? t('common.yes') : t('common.no') }}</span>
                        </div>
                        <div class="flex justify-between py-2 border-b">
                          <span class="text-muted-foreground">{{ t('features.properties.detail.totalUnits', 'Total units') }}</span>
                          <span class="font-medium">{{ property.total_units ?? '—' }}</span>
                        </div>
                        <div class="flex justify-between py-2 border-b">
                          <span class="text-muted-foreground">{{ t('features.properties.detail.ownershipModel', 'Ownership model') }}</span>
                          <span class="font-medium">{{ property.ownership_model ? t('features.properties.detail.ownershipModels.' + property.ownership_model, String(property.ownership_model).replace(/_/g, ' ')) : '—' }}</span>
                        </div>
                      </div>
                    </div>
                    <div>
                      <h3 class="text-sm font-semibold mb-3 text-muted-foreground">
                        {{ t('features.properties.detail.dimensions') }}
                      </h3>
                      <div class="space-y-3">
                        <div class="flex justify-between py-2 border-b">
                          <span class="text-muted-foreground">{{
                            t('features.properties.detail.totalArea')
                          }}</span>
                          <span class="font-medium">{{ propertyArea }} m²</span>
                        </div>
                        <div class="flex justify-between py-2 border-b">
                          <span class="text-muted-foreground">{{
                            t('features.properties.detail.livingArea')
                          }}</span>
                          <span class="font-medium"
                            >{{ property.characteristics?.living_area || 'N/A' }} m²</span
                          >
                        </div>
                        <div class="flex justify-between py-2 border-b">
                          <span class="text-muted-foreground">{{
                            t('features.properties.detail.landArea')
                          }}</span>
                          <span class="font-medium"
                            >{{ property.characteristics?.land_area || 'N/A' }} m²</span
                          >
                        </div>
                        <div class="flex justify-between py-2 border-b">
                          <span class="text-muted-foreground">{{
                            t('features.properties.detail.bedrooms')
                          }}</span>
                          <span class="font-medium">{{ propertyBedrooms }}</span>
                        </div>
                        <div class="flex justify-between py-2 border-b">
                          <span class="text-muted-foreground">{{
                            t('features.properties.detail.bathrooms')
                          }}</span>
                          <span class="font-medium">{{ propertyBathrooms }}</span>
                        </div>
                        <div class="flex justify-between py-2 border-b">
                          <span class="text-muted-foreground">{{
                            t('features.properties.detail.floors')
                          }}</span>
                          <span class="font-medium">{{
                            property.characteristics?.floors ?? '—'
                          }}</span>
                        </div>
                        <div class="flex justify-between py-2 border-b">
                          <span class="text-muted-foreground">{{ t('features.properties.detail.parkingSpaces', 'Parking spaces') }}</span>
                          <span class="font-medium">{{ property.characteristics?.parking_spaces ?? '—' }}</span>
                        </div>
                      </div>
                    </div>
                  </div>
                  <!-- All features (every API feature flag) -->
                  <div>
                    <h3 class="text-sm font-semibold mb-3 text-muted-foreground">
                      {{ t('features.properties.detail.featuresAmenities') }}
                    </h3>
                    <div class="grid grid-cols-2 sm:grid-cols-3 gap-2">
                      <div class="flex justify-between py-2 border-b text-sm">
                        <span class="text-muted-foreground">{{ t('features.properties.detail.features.garden', 'Garden') }}</span>
                        <span class="font-medium">{{ property.characteristics?.features?.has_garden ? t('common.yes') : t('common.no') }}</span>
                      </div>
                      <div class="flex justify-between py-2 border-b text-sm">
                        <span class="text-muted-foreground">{{ t('features.properties.detail.features.pool', 'Pool') }}</span>
                        <span class="font-medium">{{ property.characteristics?.features?.has_pool ? t('common.yes') : t('common.no') }}</span>
                      </div>
                      <div class="flex justify-between py-2 border-b text-sm">
                        <span class="text-muted-foreground">{{ t('features.properties.detail.features.balcony', 'Balcony') }}</span>
                        <span class="font-medium">{{ property.characteristics?.features?.has_balcony ? t('common.yes') : t('common.no') }}</span>
                      </div>
                      <div class="flex justify-between py-2 border-b text-sm">
                        <span class="text-muted-foreground">{{ t('features.properties.detail.features.terrace', 'Terrace') }}</span>
                        <span class="font-medium">{{ property.characteristics?.features?.has_terrace ? t('common.yes') : t('common.no') }}</span>
                      </div>
                      <div class="flex justify-between py-2 border-b text-sm">
                        <span class="text-muted-foreground">{{ t('features.properties.detail.features.elevator', 'Elevator') }}</span>
                        <span class="font-medium">{{ property.characteristics?.features?.has_elevator ? t('common.yes') : t('common.no') }}</span>
                      </div>
                      <div class="flex justify-between py-2 border-b text-sm">
                        <span class="text-muted-foreground">{{ t('features.properties.detail.features.security', 'Security') }}</span>
                        <span class="font-medium">{{ property.characteristics?.features?.has_security ? t('common.yes') : t('common.no') }}</span>
                      </div>
                      <div class="flex justify-between py-2 border-b text-sm">
                        <span class="text-muted-foreground">{{ t('features.properties.detail.features.airConditioning', 'Air conditioning') }}</span>
                        <span class="font-medium">{{ property.characteristics?.features?.has_air_conditioning ? t('common.yes') : t('common.no') }}</span>
                      </div>
                      <div class="flex justify-between py-2 border-b text-sm">
                        <span class="text-muted-foreground">{{ t('features.properties.detail.features.centralHeating', 'Central heating') }}</span>
                        <span class="font-medium">{{ property.characteristics?.features?.has_central_heating ? t('common.yes') : t('common.no') }}</span>
                      </div>
                      <div class="flex justify-between py-2 border-b text-sm">
                        <span class="text-muted-foreground">{{ t('features.properties.detail.features.fireplace', 'Fireplace') }}</span>
                        <span class="font-medium">{{ property.characteristics?.features?.has_fireplace ? t('common.yes') : t('common.no') }}</span>
                      </div>
                      <div class="flex justify-between py-2 border-b text-sm">
                        <span class="text-muted-foreground">{{ t('features.properties.detail.features.storage', 'Storage') }}</span>
                        <span class="font-medium">{{ property.characteristics?.features?.has_storage ? t('common.yes') : t('common.no') }}</span>
                      </div>
                      <div class="flex justify-between py-2 border-b text-sm">
                        <span class="text-muted-foreground">{{ t('features.properties.detail.features.petFriendly', 'Pet friendly') }}</span>
                        <span class="font-medium">{{ property.characteristics?.features?.pet_friendly ? t('common.yes') : t('common.no') }}</span>
                      </div>
                      <div class="flex justify-between py-2 border-b text-sm">
                        <span class="text-muted-foreground">{{ t('features.properties.detail.features.accessibleDesign', 'Accessible design') }}</span>
                        <span class="font-medium">{{ property.characteristics?.features?.accessible_design ? t('common.yes') : t('common.no') }}</span>
                      </div>
                    </div>
                    <div v-if="property.characteristics?.features?.additional_features?.length" class="mt-3">
                      <p class="text-sm text-muted-foreground mb-1">{{ t('features.properties.detail.features.additionalFeatures', 'Additional features') }}</p>
                      <p class="text-sm font-medium">{{ Array.isArray(property.characteristics?.features?.additional_features) ? property.characteristics.features.additional_features.join(', ') : property.characteristics?.features?.additional_features }}</p>
                    </div>
                  </div>
                  <!-- All utilities -->
                  <div>
                    <h3 class="text-sm font-semibold mb-3 text-muted-foreground">
                      {{ t('features.properties.detail.utilities', 'Utilities') }}
                    </h3>
                    <div class="grid grid-cols-2 sm:grid-cols-3 gap-2">
                      <div class="flex justify-between py-2 border-b text-sm">
                        <span class="text-muted-foreground">{{ t('features.properties.detail.features.electricity', 'Electricity') }}</span>
                        <span class="font-medium">{{ property.characteristics?.utilities?.electricity ? t('common.yes') : t('common.no') }}</span>
                      </div>
                      <div class="flex justify-between py-2 border-b text-sm">
                        <span class="text-muted-foreground">{{ t('features.properties.detail.features.water', 'Water') }}</span>
                        <span class="font-medium">{{ property.characteristics?.utilities?.water ? t('common.yes') : t('common.no') }}</span>
                      </div>
                      <div class="flex justify-between py-2 border-b text-sm">
                        <span class="text-muted-foreground">{{ t('features.properties.detail.features.gas', 'Gas') }}</span>
                        <span class="font-medium">{{ property.characteristics?.utilities?.gas ? t('common.yes') : t('common.no') }}</span>
                      </div>
                      <div class="flex justify-between py-2 border-b text-sm">
                        <span class="text-muted-foreground">{{ t('features.properties.detail.features.internet', 'Internet') }}</span>
                        <span class="font-medium">{{ property.characteristics?.utilities?.internet ? t('common.yes') : t('common.no') }}</span>
                      </div>
                      <div class="flex justify-between py-2 border-b text-sm">
                        <span class="text-muted-foreground">{{ t('features.properties.detail.features.cableTv', 'Cable TV') }}</span>
                        <span class="font-medium">{{ property.characteristics?.utilities?.cable_tv ? t('common.yes') : t('common.no') }}</span>
                      </div>
                      <div class="flex justify-between py-2 border-b text-sm">
                        <span class="text-muted-foreground">{{ t('features.properties.detail.features.wasteCollection', 'Waste collection') }}</span>
                        <span class="font-medium">{{ property.characteristics?.utilities?.waste_collection ? t('common.yes') : t('common.no') }}</span>
                      </div>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Units Tab (managers only; owners use owner-property page) -->
              <div v-if="!isOwner" v-show="activeTab === 'units'" class="space-y-6">
                <div class="flex flex-wrap items-center justify-between gap-3">
                  <div>
                    <h3 class="text-lg font-semibold text-zinc-900">
                      {{ t('features.properties.detail.units', 'Units') }}
                    </h3>
                    <p class="text-sm text-zinc-500 mt-0.5">
                      {{ t('features.properties.detail.unitsDescription', 'Rentable units within this property. Assign a unit when creating a lease.') }}
                    </p>
                  </div>
                  <button
                    type="button"
                    class="inline-flex items-center gap-2 px-4 py-2 text-sm font-medium text-primary bg-zinc-50 rounded-lg hover:bg-zinc-200 transition-colors shrink-0"
                    @click="openManageUnits"
                  >
                    <Icon icon="mdi:layers-outline" :size="16" />
                    {{ t('features.properties.manageUnits.title', 'Manage units') }}
                  </button>
                </div>
                <div v-if="isLoadingUnits" class="flex items-center justify-center py-12">
                  <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary"></div>
                </div>
                <div v-else-if="units.length === 0" class="text-center py-12 border border-dashed border-zinc-200 rounded-xl bg-zinc-50">
                  <Icon icon="mdi:layers-outline" :size="48" class="text-zinc-400 mx-auto mb-3 block" />
                  <p class="text-sm font-medium text-zinc-500 mb-1">
                    {{ t('features.properties.detail.noUnits', 'No units yet') }}
                  </p>
                  <p class="text-xs text-zinc-400 max-w-sm mx-auto">
                    {{ t('features.properties.detail.noUnitsHint', 'Add units here to assign them to leases—no need to go to the edit page.') }}
                  </p>
                  <button
                    type="button"
                    @click="openManageUnits"
                    class="mt-4 inline-flex items-center gap-2 px-4 py-2 text-sm font-medium text-primary bg-zinc-50 rounded-lg hover:bg-zinc-200 transition-colors"
                  >
                    <Icon icon="mdi:layers-outline" :size="16" />
                    {{ t('features.properties.manageUnits.title', 'Manage units') }}
                  </button>
                </div>
                <div v-else class="border border-zinc-100 rounded-xl overflow-hidden">
                  <div class="overflow-x-auto">
                    <table class="w-full text-sm">
                      <thead class="bg-zinc-50 border-b border-zinc-200">
                        <tr>
                          <th class="text-left px-4 py-3 font-semibold text-zinc-500">
                            {{ t('features.properties.createProperty.unitNumber', 'Unit number') }}
                          </th>
                          <th class="text-left px-4 py-3 font-semibold text-zinc-500">
                            {{ t('features.properties.createProperty.unitType', 'Type') }}
                          </th>
                          <th class="text-left px-4 py-3 font-semibold text-zinc-500">
                            {{ t('common.status') }}
                          </th>
                          <th class="text-left px-4 py-3 font-semibold text-zinc-500 hidden sm:table-cell">
                            {{ t('common.bedrooms') }}
                          </th>
                          <th class="text-left px-4 py-3 font-semibold text-zinc-500 hidden sm:table-cell">
                            {{ t('common.bathroom') }}
                          </th>
                          <th class="text-left px-4 py-3 font-semibold text-zinc-500 hidden md:table-cell">
                            {{ t('features.properties.detail.marketRent', 'Market rent') }}
                          </th>
                        </tr>
                      </thead>
                      <tbody class="divide-y divide-zinc-100">
                        <tr
                          v-for="unit in units"
                          :key="unit.id"
                          class="hover:bg-zinc-50/50 transition-colors"
                        >
                          <td class="px-4 py-3 font-medium text-zinc-900">
                            {{ unit.unit_number }}
                          </td>
                          <td class="px-4 py-3 text-zinc-500 capitalize">
                            {{
                              unit.unit_type
                                ? t(
                                    'features.properties.units.types.' + unit.unit_type,
                                    String(unit.unit_type).replace(/_/g, ' '),
                                  )
                                : '—'
                            }}
                          </td>
                          <td class="px-4 py-3">
                            <span
                              :class="{
                                'bg-green-50 text-green-800': unit.status === 'available',
                                'bg-blue-50 text-blue-800': unit.status === 'rented' || unit.status === 'occupied',
                                'bg-zinc-50 text-zinc-500': !unit.status || !['available', 'rented', 'occupied'].includes(unit.status),
                              }"
                              class="inline-flex px-2 py-0.5 rounded text-xs font-medium"
                            >
                              {{ translateStatus(unit.status) || unit.status || '—' }}
                            </span>
                          </td>
                          <td class="px-4 py-3 text-zinc-900 hidden sm:table-cell">
                            {{ unit.bedrooms ?? '—' }}
                          </td>
                          <td class="px-4 py-3 text-zinc-900 hidden sm:table-cell">
                            {{ unit.bathrooms ?? '—' }}
                          </td>
                          <td class="px-4 py-3 text-zinc-900 font-mono hidden md:table-cell">
                            <template v-if="unit.market_rent?.amount != null">
                              {{ formatPrice(unit.market_rent.amount, unit.market_rent.currency || 'XOF') }}
                            </template>
                            <span v-else>—</span>
                          </td>
                        </tr>
                      </tbody>
                    </table>
                  </div>
                </div>
              </div>

              <!-- Financial Tab -->
              <div v-show="activeTab === 'financial'">
                <div class="space-y-6">
                  <div class="grid md:grid-cols-2 gap-6">
                    <Card class="p-6 border border-zinc-100">
                      <div class="flex items-center gap-3 mb-3">
                        <div class="p-2 bg-zinc-50 rounded-lg">
                          <Icon icon="mdi:cash" :size="20" class="text-primary" />
                        </div>
                        <div>
                          <h3 class="text-sm font-semibold text-zinc-500">{{ t('features.properties.detail.purchasePrice') }}</h3>
                          <p class="text-[20px] font-semibold text-zinc-900">
                            {{
                              formatPrice(
                                property.purchase_price?.amount ?? 0,
                                property.purchase_price?.currency || 'XOF',
                              )
                            }}
                          </p>
                          <p v-if="property.purchase_price?.currency" class="text-xs text-muted-foreground">{{ property.purchase_price.currency }}</p>
                        </div>
                      </div>
                    </Card>
                    <Card class="p-6 border border-zinc-100">
                      <div class="flex items-center gap-3 mb-3">
                        <div class="p-2 bg-zinc-50 rounded-lg">
                          <Icon icon="mdi:wallet" :size="20" class="text-primary" />
                        </div>
                        <div>
                          <h3 class="text-sm font-semibold text-zinc-500">{{ t('features.properties.detail.currentValue') }}</h3>
                          <p class="text-[20px] font-semibold text-zinc-900">
                            {{
                              formatPrice(
                                property.current_value?.amount ?? 0,
                                property.current_value?.currency || 'XOF',
                              )
                            }}
                          </p>
                          <p v-if="property.current_value?.currency" class="text-xs text-muted-foreground">{{ property.current_value.currency }}</p>
                        </div>
                      </div>
                    </Card>
                  </div>
                  <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 text-sm">
                    <div class="flex justify-between py-2 border-b border-slate-100">
                      <span class="text-muted-foreground">{{ t('features.properties.detail.owner', 'Owner') }}</span>
                      <span class="font-medium truncate max-w-[180px]" :title="ownerName">{{ ownerName }}</span>
                    </div>
                    <div class="flex justify-between py-2 border-b border-slate-100">
                      <span class="text-muted-foreground">{{ t('features.properties.detail.manager', 'Manager') }}</span>
                      <span class="font-medium truncate max-w-[180px]" :title="managerDisplayName ?? ''">{{ managerDisplayName || '—' }}</span>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Documents Tab -->
              <div v-show="activeTab === 'documents'">
                <div v-if="property.documents && property.documents.length > 0" class="grid gap-4">
                  <Card
                    v-for="doc in property.documents"
                    :key="doc.id"
                    class="p-4 transition-shadow cursor-pointer"
                  >
                    <div class="flex items-center justify-between">
                      <div class="flex items-center gap-3">
                        <div class="p-2 bg-primary/10 rounded-lg">
                          <Icon icon="mdi:file-document" :size="20" class="text-primary" />
                        </div>
                        <div>
                          <p class="font-medium">{{ doc.title }}</p>
                          <p class="text-sm text-muted-foreground">{{ doc.document_type }}</p>
                        </div>
                      </div>
                      <a
                        v-if="doc.file_url"
                        :href="buildAuthenticatedFileUrl(doc.file_url)"
                        target="_blank"
                        rel="noopener noreferrer"
                        class="text-sm text-primary hover:underline"
                      >
                        {{ t('common.view') }}
                      </a>
                      <span v-else class="text-sm text-muted-foreground">{{ t('common.view') }}</span>
                    </div>
                  </Card>
                </div>
                <div v-else class="text-center py-12">
                  <Icon icon="mdi:file-document-outline" :size="64" class="text-muted-foreground mx-auto mb-4 block" />
                  <p class="text-muted-foreground">{{ t('features.properties.detail.noDocuments') }}</p>
                </div>
              </div>

              <!-- Images Tab -->
              <div v-show="activeTab === 'images'">
                <div v-if="hasImages && property?.images?.length" class="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-4">
                  <div
                    v-for="(image, index) in property.images"
                    :key="image.id"
                    class="group relative aspect-square rounded-lg overflow-hidden cursor-pointer hover:opacity-90 transition-opacity"
                    @click="currentImageIndex = index"
                  >
                    <img
                      :src="buildAuthenticatedFileUrl(image.image_url || image.thumbnail_url) || ''"
                      :alt="property.title"
                      class="w-full h-full object-cover"
                    />
                    <button
                      v-if="!isOwner"
                      type="button"
                      :disabled="deletingImageId === image.id"
                      class="absolute top-2 right-2 p-1.5 rounded-full bg-zinc-900/70 text-white opacity-0 group-hover:opacity-100 hover:bg-rose-600 disabled:opacity-50 disabled:cursor-wait transition-all"
                      :aria-label="t('features.properties.detail.deleteImage', 'Delete image')"
                      @click.stop="handleDeleteImage(image)"
                    >
                      <Icon
                        :icon="deletingImageId === image.id ? 'mdi:loading' : 'mdi:trash-can-outline'"
                        :size="14"
                        :class="deletingImageId === image.id ? 'animate-spin' : ''"
                      />
                    </button>
                  </div>
                </div>
                <div
                  v-else
                  class="flex flex-col items-center justify-center py-16 px-6 rounded-xl border-2 border-dashed border-zinc-200 bg-zinc-50/80"
                >
                  <div class="w-16 h-16 rounded-xl bg-white border border-zinc-200 shadow-sm flex items-center justify-center mb-4 ring-2 ring-primary/5">
                    <Icon icon="mdi:image-outline" :size="32" class="text-primary/50" />
                  </div>
                  <p class="text-sm font-semibold text-zinc-500 mb-1">
                    {{ t('features.properties.detail.noImage', 'No image') }}
                  </p>
                  <p class="text-xs text-zinc-400 text-center max-w-[240px]">
                    {{ t('features.properties.detail.noImageHint', 'Add a photo to showcase this property') }}
                  </p>
                </div>
              </div>
            </CardContent>
          </Card>
        </div>

        <!-- Right Column - Sticky Sidebar (Owner Info and Manage units hidden when viewer is the owner) -->
        <div class="lg:col-span-1">
          <div class="space-y-6 sticky top-8 h-[calc(100vh-64px-32px)] overflow-y-auto">
            <!-- Owner: mini-business card + contact (Email, Phone, WhatsApp) + View Owner Details -->
            <Card v-if="!isOwner" class="p-5 rounded-xl border border-slate-100 shadow-sm overflow-hidden">
              <p class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest mb-3">{{ t('features.properties.detail.ownerInfo') }}</p>
              <div class="rounded-xl border border-slate-100 bg-slate-50/50 p-4 space-y-3">
                <div class="flex items-center gap-3">
                  <div class="w-11 h-11 rounded-xl bg-primary-100 flex items-center justify-center shrink-0">
                    <Icon icon="mdi:account-tie" :size="20" class="text-primary" />
                  </div>
                  <div class="min-w-0 flex-1">
                    <p class="text-xs font-semibold text-slate-400 uppercase tracking-widest mb-0.5">{{ t('features.properties.detail.propertyOwner') }}</p>
                    <p class="text-sm font-semibold text-slate-900 truncate">
                      <span v-if="isLoadingOwner" class="text-slate-400">{{ t('common.labels.loading') }}</span>
                      <span v-else>{{ ownerName }}</span>
                    </p>
                    <p v-if="owner?.owner_code" class="text-xs font-mono text-slate-500 mt-0.5">
                      {{ t('owners.detail.code', 'Code') }}: {{ owner.owner_code }}
                    </p>
                  </div>
                </div>
                <!-- Contact: Email, Phone, WhatsApp -->
                <div class="flex flex-wrap gap-2 pt-2 border-t border-slate-100">
                  <button
                    v-if="property.owner_id && owner?.email"
                    @click="handleEmailOwner"
                    class="inline-flex items-center gap-1.5 px-3 py-2 rounded-lg border border-slate-200 bg-white text-slate-700 hover:bg-slate-50 text-xs font-medium transition-colors"
                  >
                    <Icon icon="mdi:email-outline" :size="14" class="text-primary" />
                    {{ t('owners.detail.sendEmail', 'Email') }}
                  </button>
                  <button
                    v-if="property.owner_id && owner?.phone"
                    @click="handleCallOwner"
                    class="inline-flex items-center gap-1.5 px-3 py-2 rounded-lg border border-slate-200 bg-white text-slate-700 hover:bg-slate-50 text-xs font-medium transition-colors"
                  >
                    <Icon icon="mdi:phone-outline" :size="14" class="text-primary" />
                    {{ t('owners.detail.call', 'Call') }}
                  </button>
                  <a
                    v-if="ownerPhoneForWhatsApp"
                    :href="ownerPhoneForWhatsApp"
                    target="_blank"
                    rel="noopener noreferrer"
                    class="inline-flex items-center gap-1.5 px-3 py-2 rounded-lg border border-slate-200 bg-white text-slate-700 hover:bg-slate-50 text-xs font-medium transition-colors"
                  >
                    <Icon icon="mdi:message-text" :size="14" class="text-primary" />
                    WhatsApp
                  </a>
                </div>
                <button
                  v-if="property.owner_id"
                  @click="router.push(`/owner-management/${property.owner_id}`)"
                  class="w-full inline-flex items-center justify-center gap-2 px-4 py-2.5 bg-primary text-white rounded-lg hover:bg-primary-700 transition-colors text-sm font-semibold"
                >
                  {{ t('features.properties.detail.viewOwnerDetails') }}
                </button>
                <p v-else class="text-sm text-slate-400 text-center py-2">{{ t('features.properties.detail.noOwnerAssigned') }}</p>
              </div>
            </Card>

            <!-- Quick Actions: 2 visible, rest in "More" dropdown -->
            <Card class="p-5 rounded-xl border border-slate-100 shadow-sm">
              <p class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest mb-3">{{ t('features.properties.detail.quickActions') }}</p>
              <div class="space-y-2">
                <button
                  @click="activeTab = 'financial'"
                  class="w-full flex items-center gap-3 px-4 py-2.5 text-sm border border-slate-200 rounded-lg hover:bg-slate-50 transition-colors text-slate-600 hover:text-slate-900"
                >
                  <Icon icon="mdi:chart-bar" :size="16" class="text-primary shrink-0" />
                  {{ t('features.properties.detail.propertyFinancial') }}
                </button>
                <button
                  @click="activeTab = 'documents'"
                  class="w-full flex items-center gap-3 px-4 py-2.5 text-sm border border-slate-200 rounded-lg hover:bg-slate-50 transition-colors text-slate-600 hover:text-slate-900"
                >
                  <Icon icon="mdi:folder-open" :size="16" class="text-primary shrink-0" />
                  {{ t('features.properties.detail.viewAllDocuments') }}
                </button>
                <div ref="moreQuickRef" class="relative">
                  <button
                    type="button"
                    @click.stop="toggleMoreQuick"
                    class="w-full flex items-center gap-3 px-4 py-2.5 text-sm border border-slate-200 rounded-lg hover:bg-slate-50 transition-colors text-slate-600 hover:text-slate-900"
                  >
                    <Icon icon="mdi:dots-horizontal" :size="16" class="text-primary shrink-0" />
                    {{ t('features.properties.detail.moreActions', 'More actions') }}
                    <Icon icon="mdi:chevron-down" :size="14" :class="showMoreQuick ? 'rotate-180' : ''" class="transition-transform" />
                  </button>
                  <Transition
                    enter-active-class="transition ease-out duration-100"
                    enter-from-class="opacity-0 scale-95"
                    enter-to-class="opacity-100 scale-100"
                    leave-active-class="transition ease-in duration-75"
                    leave-from-class="opacity-100 scale-100"
                    leave-to-class="opacity-0 scale-95"
                  >
                    <div
                      v-show="showMoreQuick"
                      class="absolute left-0 right-0 top-full mt-1 z-50 rounded-lg border border-slate-200 bg-white shadow-lg py-1"
                    >
                      <button
                        type="button"
                        @click="activeTab = 'images'; closeMoreQuick()"
                        class="w-full flex items-center gap-2 px-3 py-2.5 text-sm text-slate-700 hover:bg-slate-50 text-left"
                      >
                        <Icon icon="mdi:image-multiple" :size="16" class="text-primary shrink-0" />
                        {{ t('features.properties.detail.viewAllImages') }}
                      </button>
                      <button
                        v-if="!isOwner"
                        type="button"
                        @click="openManageUnits(); closeMoreQuick()"
                        class="w-full flex items-center gap-2 px-3 py-2.5 text-sm text-slate-700 hover:bg-slate-50 text-left"
                      >
                        <Icon icon="mdi:layers-outline" :size="16" class="text-primary shrink-0" />
                        {{ t('features.properties.manageUnits.title', 'Manage units') }}
                      </button>
                    </div>
                  </Transition>
                </div>
              </div>
            </Card>
          </div>
        </div>
      </div>
    </div>

    <!-- Error State -->
    <div v-else class="flex items-center justify-center min-h-screen">
      <div class="text-center">
        <p class="text-muted-foreground mb-4">{{ t('common.notFound') }}</p>
        <button
          @click="router.push('/properties')"
          class="px-6 py-2 bg-primary text-white rounded-md hover:bg-primary/90 transition-colors"
        >
          {{ t('common.backToList') }}
        </button>
      </div>
    </div>

    <!-- Manage units sheet (add / edit / delete without leaving the page) -->
    <ManageUnitsSheet
      v-if="propertyId"
      :open="showManageUnits"
      :property-id="propertyId"
      :property-title="property?.title"
      @update:open="showManageUnits = $event"
      @saved="onUnitsSaved"
    />

    <!-- Change status dialog (without going to edit page) -->
    <PropertyStatusChangeDialog
      v-if="propertyId"
      :open="showStatusChangeDialog"
      :property-id="propertyId"
      :property-title="property?.title"
      :current-status="property?.property_status"
      @update:open="showStatusChangeDialog = $event"
      @saved="onStatusSaved"
    />
  </div>
</template>

<style scoped>
/* Fade transition for background image */
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.5s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
