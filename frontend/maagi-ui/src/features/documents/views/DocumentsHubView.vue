<template>
  <div class="p-6">
    <!-- Page Header -->
    <div class="mb-6">
      <h1 class="text-2xl font-bold text-gray-900">
        {{ t('documents.hub.title') }}
      </h1>
      <p class="mt-2 text-sm text-gray-500">
        {{ t('documents.hub.description') }}
      </p>
    </div>

    <!-- Filter Bar -->
    <div class="mb-4 flex flex-wrap items-center gap-3">
      <!-- Type dropdown -->
      <div class="flex items-center gap-2">
        <label for="doc-type-filter" class="text-sm font-medium text-gray-700">
          {{ t('documents.hub.filters.type') }}
        </label>
        <select
          id="doc-type-filter"
          v-model="filterType"
          class="rounded-md border border-gray-300 bg-white py-1.5 pl-3 pr-8 text-sm text-gray-700 focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
        >
          <option value="all">{{ t('documents.hub.filters.all') }}</option>
          <option value="invoices">{{ t('documents.hub.filters.invoices') }}</option>
          <option value="receipts">{{ t('documents.hub.filters.receipts') }}</option>
          <option value="statements">{{ t('documents.hub.filters.statements') }}</option>
          <option value="other">{{ t('documents.hub.filters.other') }}</option>
        </select>
      </div>

      <!-- Search input -->
      <div class="flex-1">
        <input
          v-model="searchQuery"
          type="search"
          class="w-full max-w-xs rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm text-gray-700 placeholder-gray-400 focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
          :placeholder="t('documents.hub.filters.search')"
        />
      </div>
    </div>

    <!-- Bulk Action Bar -->
    <BulkActionBar
      :selected-count="selectedIds.length"
      @delete="bulkDeleteConfirmVisible = true"
    />

    <!-- Documents Browser (all documents mode) -->
    <EntityDocumentBrowser
      ref="browserRef"
      :title="t('documents.hub.allDocuments')"
      :show-delete="true"
      :show-bulk-select="true"
      :show-entity-context="true"
      :name-filter="activeNameFilter"
      :exclude-name-prefixes="activeExcludeNamePrefixes"
      :search-query="searchQuery"
      @selection-changed="(ids: string[]) => (selectedIds = ids)"
    />

    <!-- Bulk Delete Confirmation -->
    <Teleport to="body">
      <div
        v-if="bulkDeleteConfirmVisible"
        class="fixed inset-0 z-50 flex items-center justify-center bg-black/50"
        @click.self="bulkDeleteConfirmVisible = false"
      >
        <div class="mx-4 w-full max-w-sm rounded-lg bg-white p-6 shadow-xl">
          <p class="mb-4 text-sm text-gray-700">
            {{ t('documents.hub.bulkActions.confirmBulkDelete', { count: selectedIds.length }) }}
          </p>
          <p class="mb-4 text-xs text-gray-500">
            {{ t('documents.hub.bulkActions.confirmMessage') }}
          </p>
          <div class="flex justify-end gap-2">
            <button
              type="button"
              class="rounded-md border border-gray-300 px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50"
              @click="bulkDeleteConfirmVisible = false"
            >
              {{ t('common.cancel', 'Annuler') }}
            </button>
            <button
              type="button"
              class="rounded-md bg-red-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-red-700"
              @click="handleBulkDelete"
            >
              {{ t('documents.hub.bulkActions.deleteSelected', { count: selectedIds.length }) }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useToast } from '@/composables/useToast'
import EntityDocumentBrowser from '../components/EntityDocumentBrowser.vue'
import BulkActionBar from '../components/BulkActionBar.vue'
import { entityFileApi } from '@/services/entityFileApi'

const { t } = useI18n()
const toast = useToast()

const browserRef = ref<InstanceType<typeof EntityDocumentBrowser> | null>(null)
const selectedIds = ref<string[]>([])
const bulkDeleteConfirmVisible = ref(false)

async function handleBulkDelete() {
  if (selectedIds.value.length === 0) return
  try {
    const result = await entityFileApi.bulkDeleteFiles(selectedIds.value)
    toast.success(t('documents.hub.bulkActions.bulkDeleteSuccess', { count: result.deleted }))
  } catch {
    toast.error(t('documents.hub.bulkActions.bulkDeleteError'))
  } finally {
    bulkDeleteConfirmVisible.value = false
    selectedIds.value = []
    browserRef.value?.clearSelection()
    browserRef.value?.fetchFiles()
  }
}

type FilterType = 'all' | 'invoices' | 'receipts' | 'statements' | 'other'

const filterType = ref<FilterType>('all')
const searchQuery = ref('')

const INVOICES_PREFIX = 'INV-'
const RECEIPTS_PREFIX = 'REC-'
const STATEMENTS_PREFIX = 'STMT-'
const ALL_KNOWN_PREFIXES = [INVOICES_PREFIX, RECEIPTS_PREFIX, STATEMENTS_PREFIX]

const activeNameFilter = computed<string | undefined>(() => {
  switch (filterType.value) {
    case 'invoices':
      return INVOICES_PREFIX
    case 'receipts':
      return RECEIPTS_PREFIX
    case 'statements':
      return STATEMENTS_PREFIX
    default:
      return undefined
  }
})

const activeExcludeNamePrefixes = computed<string[] | undefined>(() => {
  if (filterType.value === 'other') {
    return ALL_KNOWN_PREFIXES
  }
  return undefined
})
</script>
