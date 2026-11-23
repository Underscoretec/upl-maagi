<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import FormFixedFooter from '@/components/ui/FormFixedFooter.vue'
import { listingApi } from '@/services/listingApi'
import { toast } from '@/utils/toast'
import type { SalesListing, UpdateSalesListingInput } from '@/types/listing'

const { t } = useTranslation()
const route = useRoute()
const router = useRouter()
const id = computed(() => route.params.id as string)

const listing = ref<SalesListing | null>(null)
const loading = ref(true)
const submitting = ref(false)
const error = ref('')

const form = ref<UpdateSalesListingInput & { price?: { amount: number; currency: string } }>({
  description: '',
  price: { amount: 0, currency: 'XOF' },
})

onMounted(async () => {
  if (!id.value) return
  loading.value = true
  error.value = ''
  try {
    listing.value = await listingApi.getSalesListingById(id.value)
    const row = listing.value as SalesListing & { asking_price?: { amount?: number; currency?: string } }
    const p = row?.asking_price ?? (listing.value?.price as { amount?: number; currency?: string } | undefined)
    form.value.description = listing.value?.description ?? ''
    form.value.price = { amount: Number(p?.amount ?? 0), currency: p?.currency ?? 'XOF' }
  } catch (e: any) {
    error.value = e?.message || 'Failed to load listing'
  } finally {
    loading.value = false
  }
})

async function onSubmit() {
  if (!listing.value) return
  submitting.value = true
  try {
    await listingApi.updateSalesListing(id.value, {
      description: form.value.description || undefined,
      price: form.value.price,
    })
    router.push({ name: 'sales-listing-detail', params: { id: id.value } })
  } catch (e: any) {
    toast.error({ key: 'toasts.listing.updateFailed', fallback: e?.message || 'Update failed' }, { timeout: 5000 })
  } finally {
    submitting.value = false
  }
}

function handleCancel() {
  router.push({ name: 'sales-listing-detail', params: { id: id.value } })
}
</script>

<template>
  <div class="max-w-7xl mx-auto pb-28">
    <PageHeader
      :title="t('listings.edit', 'Edit listing')"
      :description="(listing as any)?.title || id"
      :breadcrumbs="[{ label: t('listings.title', 'Sales Listings'), path: '/sales-pipeline' }, { label: (listing as any)?.title || id, path: `/sales-pipeline/${id}` }, { label: t('common.buttons.edit', 'Edit') }]"
    />

    <div v-if="loading" class="text-muted-foreground">{{ t('common.loading', 'Loading...') }}</div>
    <div v-else-if="error" class="rounded-md border border-destructive/50 bg-destructive/10 p-4 text-destructive">
      {{ error }}
    </div>
    <form v-else class="max-w-xl space-y-6 rounded-xl border bg-card p-6 shadow-sm" @submit.prevent="onSubmit">
      <div>
        <label for="description" class="mb-1 block text-sm font-medium text-foreground">{{ t('common.description', 'Description') }}</label>
        <textarea
          id="description"
          v-model="form.description"
          rows="3"
          class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
        />
      </div>
      <div class="grid grid-cols-2 gap-4">
        <div>
          <label class="mb-1 block text-sm font-medium text-foreground">{{ t('listings.askingPrice', 'Asking price') }}</label>
          <input
            v-model.number="form.price!.amount"
            type="number"
            min="0"
            class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
          />
        </div>
        <div>
          <label class="mb-1 block text-sm font-medium text-foreground">{{ t('common.currency', 'Currency') }}</label>
          <select v-model="form.price!.currency" class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm">
            <option value="XOF">XOF</option>
            <option value="USD">USD</option>
            <option value="EUR">EUR</option>
          </select>
        </div>
      </div>
    </form>

    <FormFixedFooter
      v-if="!loading && !error"
      :left-label="t('common.buttons.cancel', 'Cancel')"
      :right-label="submitting ? t('common.saving', 'Saving...') : t('common.buttons.save', 'Save')"
      :right-loading="submitting"
      :right-disabled="submitting"
      content-class="max-w-4xl mx-auto justify-end"
      @left-click="handleCancel"
      @right-click="onSubmit"
    />
  </div>
</template>
