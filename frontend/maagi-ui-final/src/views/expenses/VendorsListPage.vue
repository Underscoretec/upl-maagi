<script setup lang="ts">
/**
 * VendorsListPage — list and search vendors.
 *
 * Styling convention: raw HTML + design-system tokens
 * (see ExpensesListPage / ExpenseDetailPage / AccountsListView).
 * Avoids shadcn wrappers (Button / Card / Input / Table) and reka-ui primitives.
 */
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { Search, Loader2, Briefcase, AlertCircle, Plus } from 'lucide-vue-next'

import PageHeader from '@/components/ui/PageHeader.vue'
import { Badge } from '@/components/ui/badge'
import { vendorApi } from '@/services/vendorApi'
import { useExpensePermissions } from '@/composables/useExpensePermissions'
import { useApiError } from '@/composables/useApiError'
import type { VendorResponse } from '@/types/vendor'

const router = useRouter()
const { t } = useTranslation()
const { canCreate } = useExpensePermissions()

const vendors = ref<VendorResponse[]>([])
const total = ref(0)
const isLoading = ref(false)
const { message: error, capture: captureError, clear: clearError } = useApiError()
const searchQuery = ref('')
let debounceTimer: ReturnType<typeof setTimeout> | null = null

onMounted(() => {
  fetchVendors()
})

async function fetchVendors() {
  isLoading.value = true
  clearError()
  try {
    const result = await vendorApi.listVendors({ search: searchQuery.value || undefined })
    vendors.value = result.vendors
    total.value = result.total
  } catch (err: unknown) {
    captureError(err)
  } finally {
    isLoading.value = false
  }
}

function onSearchInput() {
  if (debounceTimer) clearTimeout(debounceTimer)
  debounceTimer = setTimeout(fetchVendors, 300)
}

function goToDetail(id: string) {
  router.push({ name: 'vendor-detail', params: { id } })
}

function kindLabel(kind: string): string {
  return t(`vendors.kinds.${kind}`, kind.replace(/_/g, ' '))
}

function goToCreate() {
  router.push({ name: 'vendor-create' })
}

// ---------- Token-based classes (mirrors ExpensesListPage) ----------
const btnPrimary =
  'inline-flex items-center justify-center gap-2 rounded-lg bg-primary-700 px-4 py-2 text-sm font-medium text-white shadow-sm transition hover:bg-primary-700/90 active:scale-95 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60'

const btnSecondary =
  'inline-flex items-center justify-center gap-2 rounded-lg border border-input bg-background px-4 py-2 text-sm font-medium text-foreground shadow-sm transition hover:bg-muted active:scale-95 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60'

const inputClass =
  'w-full rounded-md border border-input bg-background py-2 pl-9 pr-3 text-sm text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-ring'
</script>

<template>
  <div class="max-w-7xl mx-auto space-y-6">
    <PageHeader
      :title="t('vendors.title', 'Vendors')"
      :description="t('vendors.description', 'Manage service providers and suppliers.')"
    >
      <template #actions>
        <button
          v-if="canCreate"
          type="button"
          :class="btnPrimary"
          @click="goToCreate"
        >
          <Plus class="w-4 h-4" />
          {{ t('vendors.actions.create', 'Add vendor') }}
        </button>
      </template>
    </PageHeader>

    <!-- Search -->
    <div class="rounded-xl border border-border bg-card p-4 shadow-sm">
      <div class="relative max-w-md">
        <Search class="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-muted-foreground" />
        <input
          v-model="searchQuery"
          type="search"
          :placeholder="t('vendors.filters.search', 'Search vendors...')"
          :class="inputClass"
          @input="onSearchInput"
        />
      </div>
    </div>

    <!-- Loading -->
    <div v-if="isLoading" class="flex items-center justify-center py-16">
      <Loader2 class="w-8 h-8 animate-spin text-primary-700" />
    </div>

    <!-- Error -->
    <div
      v-else-if="error"
      class="rounded-xl border border-border bg-card p-6 shadow-sm"
    >
      <div class="flex items-center gap-3 text-destructive">
        <AlertCircle class="w-5 h-5 shrink-0" />
        <p>{{ error }}</p>
      </div>
      <button
        type="button"
        :class="[btnSecondary, 'mt-4']"
        @click="fetchVendors"
      >
        {{ t('common.retry', 'Retry') }}
      </button>
    </div>

    <!-- Empty -->
    <div
      v-else-if="vendors.length === 0"
      class="rounded-xl border border-border bg-card p-12 text-center shadow-sm"
    >
      <Briefcase class="w-12 h-12 text-muted-foreground mx-auto mb-3" />
      <h3 class="text-lg font-medium text-foreground">
        {{ t('vendors.empty.title', 'No vendors found') }}
      </h3>
      <p class="mt-1 text-sm text-muted-foreground">
        {{ t('vendors.empty.description', 'Vendors will appear here as expenses reference them, or you can add one manually.') }}
      </p>
      <button
        v-if="canCreate"
        type="button"
        :class="[btnPrimary, 'mt-4']"
        @click="goToCreate"
      >
        <Plus class="w-4 h-4" />
        {{ t('vendors.actions.create', 'Add vendor') }}
      </button>
    </div>

    <!-- Table -->
    <div
      v-else
      class="rounded-xl border border-border bg-card shadow-sm overflow-hidden"
    >
      <table class="w-full text-sm">
        <thead class="bg-muted/40 border-b border-border">
          <tr>
            <th class="text-left py-3 px-6 text-xs font-semibold uppercase tracking-wide text-muted-foreground">
              {{ t('vendors.table.name', 'Name') }}
            </th>
            <th class="text-left py-3 px-6 text-xs font-semibold uppercase tracking-wide text-muted-foreground">
              {{ t('vendors.table.kind', 'Type') }}
            </th>
            <th class="text-left py-3 px-6 text-xs font-semibold uppercase tracking-wide text-muted-foreground">
              {{ t('vendors.table.email', 'Email') }}
            </th>
            <th class="text-left py-3 px-6 text-xs font-semibold uppercase tracking-wide text-muted-foreground">
              {{ t('vendors.table.phone', 'Phone') }}
            </th>
            <th class="text-left py-3 px-6 text-xs font-semibold uppercase tracking-wide text-muted-foreground">
              {{ t('vendors.table.status', 'Status') }}
            </th>
          </tr>
        </thead>
        <tbody class="divide-y divide-border">
          <tr
            v-for="vendor in vendors"
            :key="vendor.id"
            class="cursor-pointer transition-colors hover:bg-muted/40"
            @click="goToDetail(vendor.id)"
          >
            <td class="py-3 px-6 font-medium text-foreground">{{ vendor.display_name }}</td>
            <td class="py-3 px-6 text-foreground">{{ kindLabel(vendor.vendor_kind) }}</td>
            <td class="py-3 px-6 text-muted-foreground">{{ vendor.email || '—' }}</td>
            <td class="py-3 px-6 text-muted-foreground">{{ vendor.phone || '—' }}</td>
            <td class="py-3 px-6">
              <Badge :variant="vendor.status === 'active' ? 'default' : 'secondary'">
                {{ t(`vendors.statuses.${vendor.status}`, vendor.status) }}
              </Badge>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
