<template>
  <div class="min-h-screen bg-gray-50">
    <div class="bg-white border-b border-gray-200 px-6 py-4">
      <div class="max-w-7xl mx-auto flex items-center justify-between flex-wrap gap-3">
        <div>
          <h1 class="text-2xl font-bold text-gray-900">{{ t('vendors.list.title') }}</h1>
          <p class="text-sm text-gray-500 mt-0.5">{{ t('vendors.list.subtitle') }}</p>
        </div>
        <button
          type="button"
          class="inline-flex items-center gap-2 px-4 py-2 bg-primary-600 text-white rounded-md text-sm font-medium hover:bg-primary-700 transition-colors focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
          @click="showCreateModal = true"
        >
          <PlusIcon class="h-4 w-4" aria-hidden="true" />
          {{ t('vendors.actions.create') }}
        </button>
      </div>
    </div>

    <div class="max-w-7xl mx-auto px-6 py-6 space-y-4">
      <!-- Search -->
      <div class="bg-white rounded-lg border border-gray-200 p-4">
        <label for="vendor-search" class="block text-xs font-medium text-gray-500 mb-1">
          {{ t('vendors.filter.search') }}
        </label>
        <input
          id="vendor-search"
          v-model="searchQuery"
          type="search"
          :placeholder="t('vendors.filter.searchPlaceholder')"
          class="block w-full rounded-md border border-gray-300 text-sm px-3 py-1.5 focus:outline-none focus:ring-2 focus:ring-primary-500"
        />
      </div>

      <!-- Loading -->
      <div v-if="isLoading" class="flex justify-center py-12" aria-live="polite">
        <div class="h-8 w-8 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
      </div>

      <!-- Error -->
      <div v-else-if="error" class="bg-red-50 border border-red-200 rounded-lg p-4" role="alert">
        <p class="text-sm text-red-700">{{ error }}</p>
      </div>

      <!-- Empty -->
      <div
        v-else-if="!vendors.length"
        class="flex flex-col items-center justify-center py-16 text-center"
      >
        <BuildingStorefrontIcon class="h-12 w-12 text-gray-300 mb-4" aria-hidden="true" />
        <h2 class="text-lg font-medium text-gray-700">{{ t('vendors.list.empty') }}</h2>
        <p class="text-sm text-gray-400 mt-1">{{ t('vendors.list.emptyHint') }}</p>
      </div>

      <!-- Table -->
      <div v-else class="bg-white rounded-lg border border-gray-200 overflow-hidden">
        <table class="min-w-full divide-y divide-gray-200" :aria-label="t('vendors.list.ariaLabel')">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wide">
                {{ t('vendors.columns.name') }}
              </th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wide">
                {{ t('vendors.columns.kind') }}
              </th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wide">
                {{ t('vendors.columns.status') }}
              </th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wide">
                {{ t('vendors.columns.contact') }}
              </th>
              <th class="w-12" />
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-100">
            <tr
              v-for="vendor in vendors"
              :key="vendor.id"
              class="hover:bg-gray-50 cursor-pointer"
              @click="router.push({ name: 'vendors-detail', params: { id: vendor.id } })"
            >
              <td class="px-4 py-3 text-sm font-medium text-gray-900">{{ vendor.display_name }}</td>
              <td class="px-4 py-3 text-sm text-gray-600">
                {{ t(`vendors.kind.${vendor.vendor_kind}`) }}
              </td>
              <td class="px-4 py-3">
                <span
                  :class="[
                    'inline-flex px-2 py-0.5 rounded-full text-xs font-medium',
                    vendor.status === 'active' ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-500',
                  ]"
                >
                  {{ t(`vendors.status.${vendor.status}`) }}
                </span>
              </td>
              <td class="px-4 py-3 text-sm text-gray-500">{{ vendor.email ?? '—' }}</td>
              <td class="px-4 py-3 text-right">
                <ChevronRightIcon class="h-4 w-4 text-gray-400 inline-block" aria-hidden="true" />
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Create Vendor Modal (minimal inline form) -->
    <div
      v-if="showCreateModal"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/40"
      role="dialog"
      :aria-label="t('vendors.create.title')"
      aria-modal="true"
    >
      <div class="bg-white rounded-lg shadow-xl p-6 max-w-md w-full mx-4 space-y-4">
        <h3 class="text-base font-semibold text-gray-900">{{ t('vendors.create.title') }}</h3>

        <div>
          <label for="v-display-name" class="block text-sm font-medium text-gray-700 mb-1">
            {{ t('vendors.fields.displayName') }} <span class="text-red-500">*</span>
          </label>
          <input
            id="v-display-name"
            v-model="createForm.display_name"
            type="text"
            class="block w-full rounded-md border border-gray-300 text-sm px-3 py-2 focus:outline-none focus:ring-2 focus:ring-primary-500"
          />
        </div>

        <div>
          <label for="v-kind" class="block text-sm font-medium text-gray-700 mb-1">
            {{ t('vendors.fields.kind') }} <span class="text-red-500">*</span>
          </label>
          <select
            id="v-kind"
            v-model="createForm.vendor_kind"
            class="block w-full rounded-md border border-gray-300 text-sm py-2 pl-2 pr-8 focus:outline-none focus:ring-2 focus:ring-primary-500"
          >
            <option :value="null" disabled>{{ t('vendors.create.selectKind') }}</option>
            <option v-for="k in vendorKinds" :key="k" :value="k">
              {{ t(`vendors.kind.${k}`) }}
            </option>
          </select>
        </div>

        <div>
          <label for="v-email" class="block text-sm font-medium text-gray-700 mb-1">
            {{ t('common.email') }}
          </label>
          <input
            id="v-email"
            v-model="createForm.email"
            type="email"
            class="block w-full rounded-md border border-gray-300 text-sm px-3 py-2 focus:outline-none focus:ring-2 focus:ring-primary-500"
          />
        </div>

        <div v-if="createError" class="text-sm text-red-600" role="alert">{{ createError }}</div>

        <div class="flex justify-end gap-2">
          <button class="btn-secondary text-sm" @click="showCreateModal = false">
            {{ t('common.cancel') }}
          </button>
          <button
            :disabled="!createForm.display_name || !createForm.vendor_kind || isCreating"
            class="px-4 py-2 bg-primary-600 text-white rounded-md text-sm disabled:opacity-50 hover:bg-primary-700"
            @click="submitCreate"
          >
            {{ isCreating ? t('common.saving') : t('common.save') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { PlusIcon, ChevronRightIcon, BuildingStorefrontIcon } from '@heroicons/vue/24/outline'
import { vendorsApiClient } from '../services/vendorApi'
import type { Vendor, VendorKind } from '../types/vendor'

const router = useRouter()
const { t } = useI18n()

const vendors = ref<Vendor[]>([])
const isLoading = ref(false)
const error = ref<string | null>(null)
const searchQuery = ref('')

const showCreateModal = ref(false)
const isCreating = ref(false)
const createError = ref('')

const vendorKinds: VendorKind[] = [
  'utility', 'insurer', 'tax_authority', 'software',
  'professional_services', 'landlord', 'hoa', 'other',
]

const createForm = ref<{ display_name: string; vendor_kind: VendorKind | null; email: string }>({
  display_name: '',
  vendor_kind: null,
  email: '',
})

let debounceTimer: ReturnType<typeof setTimeout> | null = null

async function loadVendors() {
  isLoading.value = true
  error.value = null
  try {
    const result = await vendorsApiClient.listVendors(
      searchQuery.value ? { search: searchQuery.value } : {}
    )
    vendors.value = result.vendors
  } catch (err: unknown) {
    error.value = err instanceof Error ? err.message : t('vendors.list.loadError')
  } finally {
    isLoading.value = false
  }
}

onMounted(loadVendors)

watch(searchQuery, () => {
  if (debounceTimer) clearTimeout(debounceTimer)
  debounceTimer = setTimeout(loadVendors, 300)
})

async function submitCreate() {
  createError.value = ''
  if (!createForm.value.display_name || createForm.value.vendor_kind === null) return
  isCreating.value = true
  try {
    const vendor = await vendorsApiClient.createVendor({
      display_name: createForm.value.display_name!,
      vendor_kind: createForm.value.vendor_kind!,
      email: createForm.value.email || undefined,
    })
    vendors.value.unshift(vendor)
    showCreateModal.value = false
    createForm.value = { display_name: '', vendor_kind: null, email: '' }
  } catch (err: unknown) {
    createError.value = err instanceof Error ? err.message : t('vendors.create.error')
  } finally {
    isCreating.value = false
  }
}
</script>
