<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatCalendarDate } from '@/utils/date'
import { matchesSearch } from '@/utils/searchKey'
import { useEntityDocuments } from '../composables/useEntityDocuments'
import FilePreviewModal from './FilePreviewModal.vue'
import type { DocumentEntityType, FileCategory, EntityFile, DocumentGroup } from '@/services/entityFileApi'
import {
  DocumentTextIcon,
  PhotoIcon,
  TableCellsIcon,
  PaperClipIcon,
  ArrowDownTrayIcon,
  EyeIcon,
  TrashIcon,
  ArrowUpIcon,
  ArrowDownIcon,
  ArrowPathIcon,
} from '@heroicons/vue/24/outline'

const props = withDefaults(
  defineProps<{
    entityType?: DocumentEntityType
    entityId?: string
    title?: string
    showDelete?: boolean
    showBulkSelect?: boolean
    showEntityContext?: boolean
    emptyMessage?: string
    showAllDocuments?: boolean
    excludeCategories?: FileCategory[]
    /** Only the PDFs of these kinds of document ('other': every other file). */
    documentTypes?: DocumentGroup[]
    /** Every file that is not the PDF of one of these kinds of document. */
    excludeDocumentTypes?: DocumentGroup[]
    searchQuery?: string
  }>(),
  {
    showDelete: false,
    showBulkSelect: false,
    showEntityContext: false,
    showAllDocuments: false,
  },
)

const emit = defineEmits<{
  selectionChanged: [ids: string[]]
}>()

const { t } = useI18n()

/**
 * Without an entity the browser shows all the agency's files (the documents
 * hub): too many to load at once, so the server pages, searches, filters and
 * sorts them. The server also picks files by kind of document (it matches
 * each PDF to its document), so an entity's section filtered by kind goes
 * through it too. An entity's other files are few and handled here.
 */
const serverPaged =
  !props.entityType || !props.entityId || props.documentTypes !== undefined || props.excludeDocumentTypes !== undefined

// Pagination
const currentPage = ref(1)
const pageSize = ref(20)

// The search sent to the server once the user stops typing.
const debouncedSearch = ref(props.searchQuery?.trim() ?? '')
let searchTimer: ReturnType<typeof setTimeout> | undefined
watch(
  () => props.searchQuery,
  (q) => {
    clearTimeout(searchTimer)
    searchTimer = setTimeout(() => {
      debouncedSearch.value = q?.trim() ?? ''
    }, 300)
  },
)

const {
  files,
  total,
  isLoading,
  error,
  sortBy,
  sortDirection,
  fetchFiles,
  downloadFile,
  deleteFile,
  getFileIcon,
  formatFileSize,
  toggleSort,
} = useEntityDocuments(
  serverPaged ? undefined : props.entityType,
  serverPaged ? undefined : props.entityId,
  props.excludeCategories,
  undefined,
  undefined,
  () => ({
    entityType: props.entityType,
    entityId: props.entityId,
    limit: pageSize.value,
    offset: (currentPage.value - 1) * pageSize.value,
    q: debouncedSearch.value || undefined,
    types: props.documentTypes,
    excludeTypes: props.excludeDocumentTypes,
    sort: sortBy.value,
    order: sortDirection.value,
  }),
)

/**
 * Client-side filtering that reacts to prop changes for nameFilter,
 * excludeNamePrefixes, and searchQuery.
 */
const filteredFiles = computed<EntityFile[]>(() => {
  // Normalize: promote metadata.entity_context to top-level entity_context
  let result = files.value.map((f) => {
    if (!f.entity_context && (f as any).metadata?.entity_context) {
      return { ...f, entity_context: (f as any).metadata.entity_context }
    }
    return f
  })

  // The server already searched, filtered and sorted this page.
  if (serverPaged) return result

  // Search filter (accent-insensitive, on the document name)
  if (props.searchQuery && props.searchQuery.trim() !== '') {
    const query = props.searchQuery.trim()
    result = result.filter((f) => matchesSearch(f.original_name || f.file_name, query))
  }

  // Sort
  result.sort((a, b) => {
    let comparison = 0
    switch (sortBy.value) {
      case 'name':
        comparison = a.file_name.localeCompare(b.file_name)
        break
      case 'date':
        comparison = new Date(a.created_at).getTime() - new Date(b.created_at).getTime()
        break
      case 'size':
        comparison = a.file_size - b.file_size
        break
    }
    return sortDirection.value === 'asc' ? comparison : -comparison
  })

  return result
})

const totalFilteredCount = computed(() => (serverPaged ? total.value : filteredFiles.value.length))
const totalPages = computed(() => Math.max(1, Math.ceil(totalFilteredCount.value / pageSize.value)))
const paginatedFiles = computed(() => {
  if (serverPaged) return filteredFiles.value
  const start = (currentPage.value - 1) * pageSize.value
  return filteredFiles.value.slice(start, start + pageSize.value)
})

function goToPage(page: number) {
  if (page >= 1 && page <= totalPages.value) {
    currentPage.value = page
  }
}

// Reset to page 1 when filters change
function resetPage() {
  currentPage.value = 1
}

// Reset page when filters change
watch(() => [props.documentTypes, props.excludeDocumentTypes, props.searchQuery], resetPage)

// Server paging: one request per page, filter or sort change (a filter change
// also resets the page; both land in the same request).
if (serverPaged) {
  watch(
    () => [
      currentPage.value,
      debouncedSearch.value,
      (props.documentTypes ?? []).join('|'),
      (props.excludeDocumentTypes ?? []).join('|'),
      sortBy.value,
      sortDirection.value,
    ],
    () => {
      void fetchFiles()
    },
  )
  watch([sortBy, sortDirection], resetPage)
}

// Preview modal state
const previewFile = ref<EntityFile | null>(null)
const showPreview = ref(false)

// Delete confirmation state
const confirmDeleteId = ref<string | null>(null)

// Bulk selection state
const selectedIds = ref<Set<string>>(new Set())

const allSelected = computed(() => {
  return filteredFiles.value.length > 0 && filteredFiles.value.every((f) => selectedIds.value.has(f.id))
})

const someSelected = computed(() => {
  return !allSelected.value && filteredFiles.value.some((f) => selectedIds.value.has(f.id))
})

function toggleSelectAll() {
  if (allSelected.value) {
    selectedIds.value = new Set()
  } else {
    selectedIds.value = new Set(filteredFiles.value.map((f) => f.id))
  }
  emit('selectionChanged', Array.from(selectedIds.value))
}

function toggleSelectFile(fileId: string) {
  const next = new Set(selectedIds.value)
  if (next.has(fileId)) {
    next.delete(fileId)
  } else {
    next.add(fileId)
  }
  selectedIds.value = next
  emit('selectionChanged', Array.from(selectedIds.value))
}

/**
 * Exposed so the parent can clear the selection after a bulk delete and
 * trigger a data refresh.
 */
function clearSelection() {
  selectedIds.value = new Set()
  emit('selectionChanged', [])
}

defineExpose({ fetchFiles, clearSelection })


function getIconComponent(contentType: string) {
  const icon = getFileIcon(contentType)
  switch (icon) {
    case 'photo':
      return PhotoIcon
    case 'document-text':
      return DocumentTextIcon
    case 'table-cells':
      return TableCellsIcon
    case 'document':
      return DocumentTextIcon
    default:
      return PaperClipIcon
  }
}

function canPreview(contentType: string) {
  return contentType.startsWith('image/') || contentType === 'application/pdf'
}

function openPreview(file: EntityFile) {
  previewFile.value = file
  showPreview.value = true
}

function closePreview() {
  showPreview.value = false
  previewFile.value = null
}

async function handleDelete(fileId: string) {
  try {
    await deleteFile(fileId)
  } catch {
    // error is set in composable
  } finally {
    // Always dismiss the modal, even on error
    confirmDeleteId.value = null
  }
}

function formatDate(dateString: string) {
  return formatCalendarDate(dateString, { format: { year: 'numeric', month: 'short', day: 'numeric' } })
}

function getCategoryLabel(category: FileCategory) {
  const key = `documents.browser.filter.${category}`
  return t(key)
}

// Maps a generated-document filename (named after its document number, e.g.
// INV-…, PROP-…, REC-…) to a human-readable type label. This keeps a first
// invoice (INV-) and a proforma (PROP-) visually distinct instead of two
// near-identical filenames. Unknown prefixes fall back to the raw filename.
const DOC_TYPE_PREFIXES: Array<[string, string]> = [
  ['PROP-', 'documents.browser.docTypes.proforma'],
  ['INV-', 'documents.browser.docTypes.invoice'],
  ['REC-', 'documents.browser.docTypes.receipt'],
  ['AVIS-', 'documents.browser.docTypes.rentNotice'],
  ['STMT-', 'documents.browser.docTypes.statement'],
  ['LEASE-', 'documents.browser.docTypes.lease'],
  ['BAIL-', 'documents.browser.docTypes.lease'],
]
function docDisplay(file: EntityFile): { label: string; file: string } {
  const raw = file.original_name || file.file_name || ''
  for (const [prefix, key] of DOC_TYPE_PREFIXES) {
    if (raw.startsWith(prefix)) return { label: t(key), file: raw }
  }
  return { label: '', file: raw }
}

/**
 * Returns true when a document should be rendered with the "voided" visual
 * treatment. This checks:
 *   1. The explicit `status` field (added in Document Naming Phase 6 – backend
 *      exposes this via POST /api/v1/documents/:id/void).
 *   2. The entity_context.description hint used by the backend to signal that
 *      a document has been superseded (e.g. "Replaced by INV-R-…").
 *
 * When neither field is populated the function returns false so existing
 * documents are unaffected.
 */
function isVoided(file: EntityFile): boolean {
  if (file.status === 'voided' || file.status === 'superseded') return true
  const desc = file.entity_context?.description ?? ''
  return desc.toLowerCase().startsWith('replaced by')
}

onMounted(() => {
  fetchFiles()
})
</script>

<template>
  <div class="rounded-lg border border-gray-200 bg-white">
    <!-- Header -->
    <div class="flex flex-wrap items-center justify-between gap-3 border-b border-gray-200 px-4 py-3">
      <h3 class="text-lg font-semibold text-gray-900">
        {{ title || t('documents.browser.title') }}
        <span v-if="totalFilteredCount > 0" class="ml-1 text-sm font-normal text-gray-500">
          ({{ totalFilteredCount }})
        </span>
      </h3>

      <!-- Spacer to keep header layout consistent -->
      <div />
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="p-8 text-center">
      <div class="mx-auto mb-3 h-8 w-8 animate-spin rounded-full border-2 border-gray-300 border-t-primary-600" />
      <p class="text-sm text-gray-500">{{ t('documents.browser.loading') }}</p>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="p-8 text-center">
      <p class="mb-3 text-sm text-red-600">{{ t('documents.browser.error') }}</p>
      <button
        type="button"
        class="inline-flex items-center gap-1.5 rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50"
        @click="fetchFiles"
      >
        <ArrowPathIcon class="h-4 w-4" />
        {{ t('documents.browser.retry') }}
      </button>
    </div>

    <!-- Empty State -->
    <div v-else-if="filteredFiles.length === 0" class="p-8 text-center">
      <DocumentTextIcon class="mx-auto mb-3 h-12 w-12 text-gray-300" />
      <p class="text-sm text-gray-500">
        {{ emptyMessage || t('documents.browser.empty') }}
      </p>
    </div>

    <!-- Desktop Table -->
    <div v-else class="hidden overflow-x-auto md:block">
      <table class="min-w-full divide-y divide-gray-200">
        <thead class="bg-gray-50">
          <tr>
            <!-- Bulk select header checkbox -->
            <th v-if="showBulkSelect" scope="col" class="w-10 px-4 py-3">
              <input
                type="checkbox"
                class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                :checked="allSelected"
                :indeterminate="someSelected"
                :aria-label="t('documents.browser.columns.name')"
                @change="toggleSelectAll"
              />
            </th>
            <th
              scope="col"
              class="cursor-pointer px-4 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500 hover:text-gray-700"
              @click="toggleSort('name')"
            >
              <span class="inline-flex items-center gap-1">
                {{ t('documents.browser.columns.name') }}
                <ArrowUpIcon v-if="sortBy === 'name' && sortDirection === 'asc'" class="h-3 w-3" />
                <ArrowDownIcon v-else-if="sortBy === 'name' && sortDirection === 'desc'" class="h-3 w-3" />
              </span>
            </th>
            <!-- Entity column header -->
            <th v-if="showEntityContext" scope="col" class="px-4 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
              {{ t('documents.browser.columns.entity', 'Entité') }}
            </th>
            <!-- Context column header -->
            <th v-if="showEntityContext" scope="col" class="px-4 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
              {{ t('documents.browser.columns.context', 'Bien / Personne') }}
            </th>
            <th scope="col" class="px-4 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
              {{ t('documents.browser.columns.category') }}
            </th>
            <th
              scope="col"
              class="cursor-pointer px-4 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500 hover:text-gray-700"
              @click="toggleSort('size')"
            >
              <span class="inline-flex items-center gap-1">
                {{ t('documents.browser.columns.size') }}
                <ArrowUpIcon v-if="sortBy === 'size' && sortDirection === 'asc'" class="h-3 w-3" />
                <ArrowDownIcon v-else-if="sortBy === 'size' && sortDirection === 'desc'" class="h-3 w-3" />
              </span>
            </th>
            <th
              scope="col"
              class="cursor-pointer px-4 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500 hover:text-gray-700"
              @click="toggleSort('date')"
            >
              <span class="inline-flex items-center gap-1">
                {{ t('documents.browser.columns.uploadedAt') }}
                <ArrowUpIcon v-if="sortBy === 'date' && sortDirection === 'asc'" class="h-3 w-3" />
                <ArrowDownIcon v-else-if="sortBy === 'date' && sortDirection === 'desc'" class="h-3 w-3" />
              </span>
            </th>
            <th scope="col" class="sticky right-0 border-l border-gray-100 bg-gray-50 px-4 py-3 text-right text-xs font-medium uppercase tracking-wider text-gray-500">
              {{ t('documents.browser.columns.actions') }}
            </th>
          </tr>
        </thead>
        <tbody class="divide-y divide-gray-200 bg-white">
          <tr
            v-for="file in paginatedFiles"
            :key="file.id"
            class="hover:bg-gray-50"
            :class="{
              'bg-primary-50': selectedIds.has(file.id),
              'opacity-60': isVoided(file),
            }"
          >
            <!-- Row checkbox -->
            <td v-if="showBulkSelect" class="w-10 whitespace-nowrap px-4 py-3">
              <input
                type="checkbox"
                class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                :checked="selectedIds.has(file.id)"
                :aria-label="file.original_name || file.file_name"
                @change="toggleSelectFile(file.id)"
              />
            </td>
            <td class="whitespace-nowrap px-4 py-3">
              <div class="flex items-center gap-2">
                <component
                  :is="getIconComponent(file.content_type)"
                  class="h-5 w-5 flex-shrink-0 text-gray-400"
                />
                <div class="min-w-0">
                  <div
                    class="truncate text-sm font-medium text-gray-900"
                    :class="{ 'line-through text-gray-400': isVoided(file) }"
                    :title="docDisplay(file).file"
                  >
                    {{ docDisplay(file).label || docDisplay(file).file }}
                  </div>
                  <div
                    v-if="docDisplay(file).label"
                    class="truncate text-xs text-gray-400"
                  >
                    {{ docDisplay(file).file }}
                  </div>
                </div>
                <span
                  v-if="isVoided(file)"
                  class="inline-flex flex-shrink-0 items-center rounded-full bg-red-100 px-1.5 py-0.5 text-xs font-medium text-red-700"
                >
                  {{ t('documents.browser.status.voided') }}
                </span>
              </div>
            </td>
            <!-- Entity column cell -->
            <td v-if="showEntityContext" class="whitespace-nowrap px-4 py-3 text-sm text-gray-500">
              {{ file.entity_context?.lease_number || file.entity_context?.entity_code || '-' }}
            </td>
            <!-- Context column cell -->
            <td v-if="showEntityContext" class="px-4 py-3 text-sm text-gray-500">
              <div v-if="file.entity_context?.property_name">{{ file.entity_context.property_name }}</div>
              <div v-if="file.entity_context?.person_name" class="text-xs text-gray-400">{{ file.entity_context.person_name }}</div>
              <span v-if="!file.entity_context?.property_name && !file.entity_context?.person_name">-</span>
            </td>
            <td class="whitespace-nowrap px-4 py-3">
              <span class="inline-flex rounded-full bg-gray-100 px-2 py-0.5 text-xs font-medium text-gray-600">
                {{ getCategoryLabel(file.file_category) }}
              </span>
            </td>
            <td class="whitespace-nowrap px-4 py-3 text-sm text-gray-500">
              {{ formatFileSize(file.file_size) }}
            </td>
            <td class="whitespace-nowrap px-4 py-3 text-sm text-gray-500">
              {{ formatDate(file.created_at) }}
            </td>
            <td
              class="sticky right-0 border-l border-gray-100 px-4 py-3 text-right"
              :class="selectedIds.has(file.id) ? 'bg-primary-50' : 'bg-white'"
            >
              <div class="flex items-center justify-end gap-1">
                <button
                  v-if="canPreview(file.content_type)"
                  type="button"
                  class="rounded p-1.5 text-gray-400 hover:bg-gray-100 hover:text-gray-600"
                  :aria-label="t('documents.browser.actions.preview')"
                  :title="t('documents.browser.actions.preview')"
                  @click="openPreview(file)"
                >
                  <EyeIcon class="h-4 w-4" />
                </button>
                <button
                  type="button"
                  class="rounded p-1.5 text-gray-400 hover:bg-gray-100 hover:text-primary-600"
                  :aria-label="t('documents.browser.actions.download')"
                  :title="t('documents.browser.actions.download')"
                  @click="downloadFile(file.id)"
                >
                  <ArrowDownTrayIcon class="h-4 w-4" />
                </button>
                <button
                  v-if="showDelete"
                  type="button"
                  class="rounded p-1.5 text-gray-400 hover:bg-red-50 hover:text-red-600"
                  :aria-label="t('documents.browser.actions.delete')"
                  :title="t('documents.browser.actions.delete')"
                  @click="confirmDeleteId = file.id"
                >
                  <TrashIcon class="h-4 w-4" />
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Mobile Card Layout -->
    <div v-if="!isLoading && !error && filteredFiles.length > 0" class="divide-y divide-gray-200 md:hidden">
      <div
        v-for="file in paginatedFiles"
        :key="file.id"
        class="flex items-center gap-3 px-4 py-3"
        :class="{
          'bg-primary-50': selectedIds.has(file.id),
          'opacity-60': isVoided(file),
        }"
      >
        <!-- Mobile row checkbox -->
        <input
          v-if="showBulkSelect"
          type="checkbox"
          class="h-4 w-4 flex-shrink-0 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
          :checked="selectedIds.has(file.id)"
          :aria-label="file.original_name || file.file_name"
          @change="toggleSelectFile(file.id)"
        />
        <component
          :is="getIconComponent(file.content_type)"
          class="h-8 w-8 flex-shrink-0 text-gray-400"
        />
        <div class="min-w-0 flex-1">
          <p class="flex items-center gap-1.5 truncate text-sm font-medium text-gray-900">
            <span :class="{ 'line-through text-gray-400': isVoided(file) }">
              {{ docDisplay(file).label || docDisplay(file).file }}
            </span>
            <span
              v-if="isVoided(file)"
              class="inline-flex flex-shrink-0 items-center rounded-full bg-red-100 px-1.5 py-0.5 text-xs font-medium text-red-700"
            >
              {{ t('documents.browser.status.voided') }}
            </span>
          </p>
          <p v-if="docDisplay(file).label" class="truncate text-xs text-gray-400">
            {{ docDisplay(file).file }}
          </p>
          <p v-if="showEntityContext && file.entity_context?.property_name" class="truncate text-xs text-gray-400">
            {{ file.entity_context.property_name }}
            <span v-if="file.entity_context?.person_name"> &middot; {{ file.entity_context.person_name }}</span>
          </p>
          <p class="text-xs text-gray-500">
            {{ formatFileSize(file.file_size) }} &middot; {{ formatDate(file.created_at) }}
          </p>
        </div>
        <div class="flex items-center gap-1">
          <button
            v-if="canPreview(file.content_type)"
            type="button"
            class="rounded p-1.5 text-gray-400 hover:text-gray-600"
            :aria-label="t('documents.browser.actions.preview')"
            @click="openPreview(file)"
          >
            <EyeIcon class="h-5 w-5" />
          </button>
          <button
            type="button"
            class="rounded p-1.5 text-gray-400 hover:text-primary-600"
            :aria-label="t('documents.browser.actions.download')"
            @click="downloadFile(file.id)"
          >
            <ArrowDownTrayIcon class="h-5 w-5" />
          </button>
          <button
            v-if="showDelete"
            type="button"
            class="rounded p-1.5 text-gray-400 hover:text-red-600"
            :aria-label="t('documents.browser.actions.delete')"
            @click="confirmDeleteId = file.id"
          >
            <TrashIcon class="h-5 w-5" />
          </button>
        </div>
      </div>
    </div>

    <!-- Pagination Controls -->
    <div v-if="totalPages > 1" class="flex items-center justify-between border-t border-gray-200 px-4 py-3">
      <p class="text-sm text-gray-500">
        {{ t('documents.browser.pagination.showing', {
          from: (currentPage - 1) * pageSize + 1,
          to: Math.min(currentPage * pageSize, totalFilteredCount),
          total: totalFilteredCount
        }) }}
      </p>
      <nav class="flex items-center gap-1">
        <button
          :disabled="currentPage <= 1"
          class="rounded px-2 py-1 text-sm text-gray-600 hover:bg-gray-100 disabled:opacity-40 disabled:cursor-not-allowed"
          @click="goToPage(currentPage - 1)"
        >
          {{ t('documents.browser.pagination.previous') }}
        </button>
        <template v-for="page in totalPages" :key="page">
          <button
            v-if="page === 1 || page === totalPages || (page >= currentPage - 1 && page <= currentPage + 1)"
            :class="[
              'rounded px-3 py-1 text-sm',
              page === currentPage ? 'bg-primary-600 text-white' : 'text-gray-600 hover:bg-gray-100'
            ]"
            @click="goToPage(page)"
          >
            {{ page }}
          </button>
          <span
            v-else-if="page === currentPage - 2 || page === currentPage + 2"
            class="px-1 text-gray-400"
          >...</span>
        </template>
        <button
          :disabled="currentPage >= totalPages"
          class="rounded px-2 py-1 text-sm text-gray-600 hover:bg-gray-100 disabled:opacity-40 disabled:cursor-not-allowed"
          @click="goToPage(currentPage + 1)"
        >
          {{ t('documents.browser.pagination.next') }}
        </button>
      </nav>
    </div>

    <!-- Delete Confirmation Dialog -->
    <Teleport to="body">
      <div
        v-if="confirmDeleteId"
        class="fixed inset-0 z-50 flex items-center justify-center bg-black/50"
        role="alertdialog"
        @click.self="confirmDeleteId = null"
      >
        <div class="mx-4 w-full max-w-sm rounded-lg bg-white p-6 shadow-xl">
          <p class="mb-4 text-sm text-gray-700">
            {{ t('documents.browser.actions.confirmDelete') }}
          </p>
          <div class="flex justify-end gap-2">
            <button
              type="button"
              class="rounded-md border border-gray-300 px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50"
              @click="confirmDeleteId = null"
            >
              {{ t('common.cancel', 'Annuler') }}
            </button>
            <button
              type="button"
              class="rounded-md bg-red-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-red-700"
              @click="handleDelete(confirmDeleteId!)"
            >
              {{ t('documents.browser.actions.delete') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- File Preview Modal -->
    <FilePreviewModal
      v-if="previewFile"
      :file-id="previewFile.id"
      :file-name="previewFile.file_name"
      :original-name="previewFile.original_name"
      :mime-type="previewFile.content_type"
      :visible="showPreview"
      @close="closePreview"
    />
  </div>
</template>
