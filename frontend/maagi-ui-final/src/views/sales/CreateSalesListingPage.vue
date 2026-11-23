<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import FormFixedFooter from '@/components/ui/FormFixedFooter.vue'
import SearchableSelect from '@/components/ui/SearchableSelect.vue'
import { apiClient } from '@/services/apiClient'
import { getEngagements } from '@/services/engagementApi'
import { propertyApi } from '@/services/propertyApi'
import { toast } from '@/utils/toast'
import { useRolePermissions } from '@/composables/useRolePermissions'
import type { Property } from '@/types/property'
import type { Engagement } from '@/types/engagement'

const { t } = useTranslation()
const router = useRouter()
const { record403Permission } = useRolePermissions()

const properties = ref<Property[]>([])
const engagements = ref<Engagement[]>([])
const loading = ref(true)
const submitting = ref(false)

const form = ref({
  property_id: '',
  engagement_id: '',
  title: '',
  description: '',
  asking_price_amount: '' as string,
  asking_price_currency: 'XOF',
})

onMounted(async () => {
  loading.value = true
  try {
    const [propRes, engRes] = await Promise.all([
      propertyApi.getProperties({ limit: 500, page: 1 }),
      getEngagements({ engagement_type: 'sales', limit: 200 }),
    ])
    properties.value = propRes?.data?.properties ?? []
    engagements.value = engRes?.engagements ?? []
  } catch (e) {
    console.error('Failed to load properties or engagements:', e)
    toast.error({ key: 'errors.loadFailed', fallback: 'Failed to load data' }, { timeout: 4000 })
  } finally {
    loading.value = false
  }
})

const propertyOptions = computed(() =>
  properties.value.map((p) => ({
    value: p.id,
    label: p.title || p.property_code || p.id,
  }))
)
const engagementOptions = computed(() =>
  engagements.value.map((e) => ({
    value: e.id,
    label: `${e.property_title || e.id} (${e.status})`,
  }))
)

async function onSubmit() {
  if (!form.value.property_id || !form.value.engagement_id) {
    toast.error({ key: 'errors.required', fallback: 'Property and engagement are required' }, { timeout: 3000 })
    return
  }
  submitting.value = true
  try {
    const amount = Number(form.value.asking_price_amount)
    const payload = {
      property_id: form.value.property_id,
      engagement_id: form.value.engagement_id,
      title: form.value.title || undefined,
      description: form.value.description || undefined,
      listing_type: 'sale' as const,
      ...(Number.isFinite(amount) && amount >= 0
        ? { asking_price: { amount, currency: form.value.asking_price_currency } }
        : {}),
    }
    const res = await apiClient.post<{ data?: { id?: string }; success?: boolean }>('/sales/listings', payload)
    const id = res.data?.data?.id ?? (res.data as any)?.id
    toast.success({ key: 'toasts.listing.created', fallback: 'Listing created successfully' }, { timeout: 4000 })
    if (id) router.push({ name: 'sales-listing-detail', params: { id } })
    else router.push({ name: 'sales-pipeline' })
  } catch (err: any) {
    if (err?.response?.status === 403) record403Permission('listings:write')
    const msg = err?.response?.data?.message || err?.message || 'Failed to create listing'
    toast.error({ key: 'toasts.listing.createFailed', fallback: msg }, { timeout: 5000 })
  } finally {
    submitting.value = false
  }
}

function handleCancel() {
  router.push({ name: 'sales-pipeline' })
}
</script>

<template>
  <div class="max-w-7xl mx-auto pb-28">
    <PageHeader
      :title="t('listings.create', 'Create Listing')"
      :description="t('listings.createSubtitle', 'Create a new sales listing for a property. Select a property and an engagement.')"
      :breadcrumbs="[{ label: t('listings.title', 'Sales Listings'), path: '/sales-pipeline' }, { label: t('listings.create', 'Create Listing') }]"
    />

    <div v-if="loading" class="text-muted-foreground">{{ t('common.loading', 'Loading...') }}</div>

    <form v-else class="max-w-xl space-y-6 rounded-xl border bg-card p-6 shadow-sm" @submit.prevent="onSubmit">
      <div>
        <SearchableSelect
          v-model="form.property_id"
          :options="propertyOptions"
          :label="t('properties.property', 'Property')"
          required
          :placeholder="t('common.placeholders.select', 'Select an option...')"
          :search-placeholder="t('listings.searchProperty', 'Search property...')"
        />
      </div>

      <div>
        <SearchableSelect
          v-model="form.engagement_id"
          :options="engagementOptions"
          :label="t('engagements.engagement', 'Engagement')"
          required
          :placeholder="t('common.placeholders.select', 'Select an option...')"
          :search-placeholder="t('listings.searchEngagement', 'Search engagement...')"
        />
        <p class="mt-1 text-xs text-muted-foreground">
          {{ t('listings.engagementHint', 'Use a sales-type engagement. Create one from Engagements if needed.') }}
        </p>
      </div>

      <div>
        <label for="title" class="mb-1 block text-sm font-medium text-foreground">
          {{ t('listings.titleLabel', 'Title') }}
        </label>
        <input
          id="title"
          v-model="form.title"
          type="text"
          class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
          :placeholder="t('listings.titlePlaceholder', 'Listing title')"
        />
      </div>

      <div>
        <label for="description" class="mb-1 block text-sm font-medium text-foreground">
          {{ t('common.description', 'Description') }}
        </label>
        <textarea
          id="description"
          v-model="form.description"
          rows="3"
          class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
          :placeholder="t('listings.descriptionPlaceholder', 'Description')"
        />
      </div>

      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <div>
          <label for="asking_price_amount" class="mb-1 block text-sm font-medium text-foreground">
            {{ t('listings.askingPrice', 'Asking price') }}
          </label>
          <input
            id="asking_price_amount"
            v-model="form.asking_price_amount"
            type="number"
            min="0"
            step="1"
            class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
            :placeholder="t('listings.pricePlaceholder', 'Amount')"
          />
        </div>
        <div>
          <label for="asking_price_currency" class="mb-1 block text-sm font-medium text-foreground">
            {{ t('common.currency', 'Currency') }}
          </label>
          <select
            id="asking_price_currency"
            v-model="form.asking_price_currency"
            class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
          >
            <option value="XOF">XOF</option>
            <option value="USD">USD</option>
            <option value="EUR">EUR</option>
          </select>
        </div>
      </div>

    </form>

    <FormFixedFooter
      :left-label="t('common.buttons.cancel', 'Cancel')"
      :right-label="submitting ? t('common.saving', 'Saving...') : t('listings.create', 'Create Listing')"
      :right-loading="submitting"
      :right-disabled="submitting || !form.property_id || !form.engagement_id"
      content-class="max-w-4xl mx-auto justify-end"
      @left-click="handleCancel"
      @right-click="onSubmit"
    />
  </div>
</template>
