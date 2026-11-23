<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import Icon from '@/components/ui/Icon.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import Button from '@/components/ui/Button.vue'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { listingApi } from '@/services/listingApi'
import { propertyApi } from '@/services/propertyApi'
import type { SalesListing } from '@/types/listing'
import type { Property } from '@/types/property'

const { t } = useTranslation()
const route = useRoute()
const router = useRouter()
const id = computed(() => route.params.id as string)

const listing = ref<(SalesListing & { asking_price?: { amount?: number; currency?: string }; created_at?: string }) | null>(null)
const property = ref<Property | null>(null)
const loading = ref(true)
const error = ref('')

onMounted(async () => {
  if (!id.value) return
  loading.value = true
  error.value = ''
  try {
    listing.value = await listingApi.getSalesListingById(id.value)
    const propertyId = (listing.value as any)?.property_id
    if (propertyId) {
      try {
        property.value = await propertyApi.getPropertyById(propertyId)
      } catch {
        property.value = null
      }
    }
  } catch (e: any) {
    error.value = e?.message || 'Failed to load listing'
  } finally {
    loading.value = false
  }
})

const pageTitle = computed(() => {
  const l = listing.value
  return (l as any)?.title || property.value?.title || (l as any)?.property_id || t('listings.detail', 'Listing')
})

const priceDisplay = computed(() => {
  const l = listing.value
  const p = (l as any)?.asking_price ?? (l as any)?.price
  if (!p) return '—'
  const amount = Number(p.amount ?? 0)
  const currency = p.currency ?? 'XOF'
  return `${currency} ${amount.toString().replace(/\B(?=(\d{3})+(?!\d))/g, ' ')}`
})

const createdDate = computed(() => {
  const d = (listing.value as any)?.created_at
  if (!d) return '—'
  return new Date(d).toLocaleDateString(undefined, { dateStyle: 'medium' })
})

const statusBadgeClass = computed(() => {
  const s = (listing.value?.status ?? '').toLowerCase()
  const map: Record<string, string> = {
    draft: 'bg-muted text-muted-foreground',
    active: 'bg-green-100 text-green-800 dark:bg-green-900/30 dark:text-green-400',
    paused: 'bg-amber-100 text-amber-800 dark:bg-amber-900/30 dark:text-amber-400',
    sold: 'bg-primary-100 text-primary-700 dark:bg-primary-700/30 dark:text-primary-400',
    withdrawn: 'bg-slate-100 text-slate-700 dark:bg-slate-800 dark:text-slate-300',
  }
  return map[s] ?? 'bg-muted text-muted-foreground'
})

function goEdit() {
  router.push({ name: 'sales-listing-edit', params: { id: id.value } })
}

function goBack() {
  router.push({ name: 'sales-pipeline' })
}

function goToProperty() {
  const pid = (listing.value as any)?.property_id
  if (pid) router.push({ name: 'property-detail', params: { id: pid } })
}
</script>

<template>
  <div class="bg-zinc-50">
    <div v-if="loading" class="flex min-h-[40vh] items-center justify-center">
      <div class="animate-spin h-10 w-10 rounded-full border-2 border-primary border-t-transparent" />
    </div>

    <template v-else-if="error">
      <div class="max-w-7xl mx-auto">
        <div class="rounded-lg border border-destructive/50 bg-destructive/10 p-4 text-destructive">
          {{ error }}
        </div>
        <Button variant="default" class="mt-4" @click="goBack">
          {{ t('listings.backToList', 'Back to list') }}
        </Button>
      </div>
    </template>

    <template v-else-if="listing">
      <div class="max-w-7xl mx-auto">
        <PageHeader
          :title="pageTitle"
          :description="createdDate"
          :breadcrumbs="[
            { label: t('listings.title', 'Sales Listings'), path: '/sales' },
            { label: pageTitle },
          ]"
        >
          <template #actions>
            <span :class="['inline-flex items-center rounded-md px-2.5 py-1 text-xs font-medium', statusBadgeClass]">
              {{ listing.status }}
            </span>
            <Button variant="outline" size="sm" @click="goBack">
              {{ t('listings.backToList', 'Back to list') }}
            </Button>
            <Button variant="default" size="sm" @click="goEdit">
              {{ t('common.buttons.edit', 'Edit') }}
            </Button>
          </template>
        </PageHeader>

        <div class="max-w-4xl mt-6 space-y-6">
          <!-- Listing overview -->
          <Card>
            <CardHeader>
              <CardTitle class="text-base flex items-center gap-2">
                <Icon icon="mdi:tag-outline" class="h-5 w-5" />
                {{ t('listings.overview', 'Listing overview') }}
              </CardTitle>
            </CardHeader>
            <CardContent class="space-y-4">
              <div class="grid sm:grid-cols-2 gap-4">
                <div>
                  <p class="text-sm font-medium text-muted-foreground">{{ t('listings.askingPrice', 'Asking price') }}</p>
                  <p class="text-lg font-semibold text-foreground">{{ priceDisplay }}</p>
                </div>
                <div>
                  <p class="text-sm font-medium text-muted-foreground">{{ t('listings.status.label', 'Status') }}</p>
                  <p class="text-foreground">{{ listing.status }}</p>
                </div>
                <div>
                  <p class="text-sm font-medium text-muted-foreground">{{ t('listings.listedAt', 'Listed') }}</p>
                  <p class="text-foreground">{{ createdDate }}</p>
                </div>
                <div v-if="(listing as any).view_count !== undefined">
                  <p class="text-sm font-medium text-muted-foreground">{{ t('listings.views', 'views') }}</p>
                  <p class="text-foreground">{{ (listing as any).view_count }}</p>
                </div>
              </div>
              <div v-if="listing.description">
                <p class="text-sm font-medium text-muted-foreground">{{ t('common.description', 'Description') }}</p>
                <p class="text-foreground whitespace-pre-wrap">{{ listing.description }}</p>
              </div>
            </CardContent>
          </Card>

          <!-- Property card -->
          <Card v-if="property || (listing as any).property_id">
            <CardHeader>
              <CardTitle class="text-base flex items-center gap-2">
                <Icon icon="mdi:home-outline" class="h-5 w-5" />
                {{ t('properties.property', 'Property') }}
              </CardTitle>
            </CardHeader>
            <CardContent>
              <template v-if="property">
                <p class="font-medium text-foreground">{{ property.title }}</p>
                <p v-if="property.property_code" class="text-sm text-muted-foreground">{{ property.property_code }}</p>
                <p v-if="property.address?.street || property.address?.city" class="text-sm text-muted-foreground mt-1">
                  {{ [property.address?.street, property.address?.city, property.address?.country].filter(Boolean).join(', ') }}
                </p>
                <button
                  type="button"
                  class="mt-3 text-sm font-medium text-primary hover:underline"
                  @click="goToProperty"
                >
                  {{ t('listings.viewProperty', 'View property') }} →
                </button>
              </template>
              <template v-else>
                <p class="text-muted-foreground text-sm">{{ t('listings.propertyId', 'Property ID') }}: {{ (listing as any).property_id }}</p>
                <button
                  type="button"
                  class="mt-2 text-sm font-medium text-primary hover:underline"
                  @click="goToProperty"
                >
                  {{ t('listings.viewProperty', 'View property') }} →
                </button>
              </template>
            </CardContent>
          </Card>
        </div>
      </div>
    </template>
  </div>
</template>
