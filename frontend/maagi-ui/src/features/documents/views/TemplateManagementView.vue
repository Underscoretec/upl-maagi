<template>
  <div :class="embedded ? '' : 'max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8'">
    <!-- Page Header -->
    <div class="flex items-center justify-between mb-6">
      <div v-if="!embedded">
        <h1 class="text-2xl font-bold text-gray-900">
          {{ t('documents.templates.title') }}
        </h1>
        <p class="mt-1 text-sm text-gray-500">
          {{ t('documents.templates.description') }}
        </p>
      </div>
      <button
        @click="openSetupFresh"
        class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
      >
        <PlusIcon class="h-5 w-5 mr-2" />
        {{ t('documents.templates.actions.setup') }}
      </button>
    </div>

    <!-- Filters -->
    <div class="bg-white shadow rounded-lg mb-6">
      <div class="px-4 py-4 sm:px-6 flex flex-wrap items-center gap-4">
        <!-- Search -->
        <div class="flex-1 min-w-[200px]">
          <div class="relative">
            <MagnifyingGlassIcon class="absolute left-3 top-1/2 -translate-y-1/2 h-5 w-5 text-gray-400" />
            <input
              v-model="searchQuery"
              type="text"
              class="block w-full pl-10 pr-3 py-2 border border-gray-300 rounded-md text-sm focus:ring-blue-500 focus:border-blue-500"
              :placeholder="t('documents.templates.list.searchPlaceholder')"
              @input="handleSearch"
            />
          </div>
        </div>

        <!-- Document Type Filter -->
        <select
          v-model="filterDocType"
          class="border border-gray-300 rounded-md text-sm py-2 pl-3 pr-8 focus:ring-blue-500 focus:border-blue-500"
          @change="applyFilters"
        >
          <option value="">All Document Types</option>
          <option value="invoice">{{ t('documents.templates.documentTypes.invoice') }}</option>
          <option value="lease">{{ t('documents.templates.documentTypes.lease') }}</option>
          <option value="receipt">{{ t('documents.templates.documentTypes.receipt') }}</option>
          <option value="notice">{{ t('documents.templates.documentTypes.notice') }}</option>
          <option value="report">{{ t('documents.templates.documentTypes.report') }}</option>
          <option value="contract">{{ t('documents.templates.documentTypes.contract') }}</option>
          <option value="letter">{{ t('documents.templates.documentTypes.letter') }}</option>
          <option value="statement">{{ t('documents.templates.documentTypes.statement') }}</option>
          <option value="work_order">{{ t('documents.templates.documentTypes.work_order') }}</option>
          <option value="inspection">{{ t('documents.templates.documentTypes.inspection') }}</option>
          <option value="proposal_invoice">{{ t('documents.templates.documentTypes.proposal_invoice') }}</option>
        </select>

        <!-- Category Filter -->
        <select
          v-model="filterCategory"
          class="border border-gray-300 rounded-md text-sm py-2 pl-3 pr-8 focus:ring-blue-500 focus:border-blue-500"
          @change="applyFilters"
        >
          <option value="">All Categories</option>
          <option value="rental">{{ t('documents.templates.categories.rental') }}</option>
          <option value="financial">{{ t('documents.templates.categories.financial') }}</option>
          <option value="legal">{{ t('documents.templates.categories.legal') }}</option>
          <option value="maintenance">{{ t('documents.templates.categories.maintenance') }}</option>
          <option value="general">{{ t('documents.templates.categories.general') }}</option>
        </select>

        <!-- Active Only Toggle -->
        <label class="flex items-center text-sm text-gray-700 cursor-pointer">
          <input
            v-model="filterActiveOnly"
            type="checkbox"
            class="h-4 w-4 text-blue-600 focus:ring-blue-500 border-gray-300 rounded mr-2"
            @change="applyFilters"
          />
          {{ t('documents.templates.status.active') }} only
        </label>
      </div>
    </div>

    <!-- Templates List -->
    <div class="space-y-4">
      <!-- Loading -->
      <div v-if="isLoading" class="bg-white shadow rounded-lg flex items-center justify-center py-16">
        <ArrowPathIcon class="animate-spin h-8 w-8 text-gray-400" />
        <span class="ml-3 text-gray-500">{{ t('documents.templates.list.loading') }}</span>
      </div>

      <!-- Empty -->
      <div v-else-if="filteredTemplates.length === 0" class="bg-white shadow rounded-lg text-center py-16">
        <DocumentTextIcon class="mx-auto h-12 w-12 text-gray-400" />
        <h3 class="mt-2 text-sm font-medium text-gray-900">{{ t('documents.templates.list.empty') }}</h3>
        <p class="mt-1 text-sm text-gray-500">{{ t('documents.templates.list.emptyDescription') }}</p>
        <div class="mt-6">
          <button
            @click="openSetupFresh"
            class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-blue-600 hover:bg-blue-700"
          >
            <PlusIcon class="h-5 w-5 mr-2" />
            {{ t('documents.templates.actions.setup') }}
          </button>
        </div>
      </div>

      <!-- Template Cards -->
      <div
        v-else
        v-for="template in filteredTemplates"
        :key="template.id"
        class="bg-white shadow rounded-lg hover:shadow-md transition-shadow"
      >
        <div class="px-5 py-4">
          <!-- Row 1: Name, badges, actions -->
          <div class="flex items-start justify-between gap-4">
            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-2 flex-wrap">
                <h3 class="text-sm font-semibold text-gray-900 truncate">{{ template.name }}</h3>
                <span class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-blue-100 text-blue-800">
                  {{ t(`documents.templates.documentTypes.${template.document_type}`, template.document_type) }}
                </span>
                <span
                  v-if="template.category"
                  class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-gray-100 text-gray-600"
                >
                  {{ t(`documents.templates.categories.${template.category}`, template.category) }}
                </span>
                <span class="text-xs text-gray-400">v{{ template.version_number }}</span>
              </div>
              <p v-if="template.description" class="mt-0.5 text-xs text-gray-500 truncate">
                {{ template.description }}
              </p>
            </div>

            <!-- Status badges -->
            <div class="flex items-center gap-1.5 flex-shrink-0">
              <span
                class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium"
                :class="template.is_active ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-600'"
              >
                {{ template.is_active ? t('documents.templates.status.active') : t('documents.templates.status.inactive') }}
              </span>
              <span
                v-if="template.is_default"
                class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-purple-100 text-purple-800"
              >
                {{ t('documents.templates.status.default') }}
              </span>
              <span
                v-if="template.is_system_template"
                class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-orange-100 text-orange-800"
              >
                {{ t('documents.templates.status.system') }}
              </span>
            </div>
          </div>

          <!-- Row 2: date, copy ID, actions -->
          <div class="mt-2 flex items-center justify-between gap-4">
            <!-- Date + copy ID -->
            <div class="flex items-center gap-3 text-xs text-gray-400">
              <span>{{ formatDate(template.updated_at) }}</span>
              <button
                @click="copyToClipboard(template.id)"
                class="inline-flex items-center gap-1 hover:text-gray-600"
                :title="t('documents.templates.actions.copyId', 'Copy template ID')"
              >
                <ClipboardDocumentIcon class="h-3.5 w-3.5" />
                <span class="font-mono">{{ template.id.substring(0, 8) }}</span>
              </button>
            </div>

            <!-- Action buttons -->
            <div class="flex items-center gap-1 flex-shrink-0">
              <button
                @click="openGenerate(template)"
                class="p-1.5 rounded text-gray-400 hover:text-green-600 hover:bg-green-50"
                title="Generate Document"
              >
                <DocumentArrowDownIcon class="h-4 w-4" />
              </button>
              <button
                v-if="!template.is_system_template"
                @click="openSetupForEdit(template)"
                class="p-1.5 rounded text-gray-400 hover:text-blue-600 hover:bg-blue-50"
                title="Upload New Version"
              >
                <PencilIcon class="h-4 w-4" />
              </button>
              <button
                @click="viewVersions(template)"
                class="p-1.5 rounded text-gray-400 hover:text-gray-600 hover:bg-gray-50"
                title="Version History"
              >
                <ClockIcon class="h-4 w-4" />
              </button>
              <button
                @click="openRollback(template)"
                class="p-1.5 rounded text-gray-400 hover:text-yellow-600 hover:bg-yellow-50"
                title="Rollback"
              >
                <ArrowUturnLeftIcon class="h-4 w-4" />
              </button>
              <button
                @click="handleClone(template)"
                class="p-1.5 rounded text-gray-400 hover:text-blue-600 hover:bg-blue-50"
                title="Clone"
              >
                <DocumentDuplicateIcon class="h-4 w-4" />
              </button>
              <button
                v-if="!template.is_system_template"
                @click="toggleActive(template)"
                class="p-1.5 rounded"
                :class="template.is_active ? 'text-gray-400 hover:text-orange-600 hover:bg-orange-50' : 'text-gray-400 hover:text-green-600 hover:bg-green-50'"
                :title="template.is_active ? 'Deactivate' : 'Activate'"
              >
                <EyeSlashIcon v-if="template.is_active" class="h-4 w-4" />
                <EyeIcon v-else class="h-4 w-4" />
              </button>
              <button
                v-if="!template.is_system_template"
                @click="confirmDelete(template)"
                class="p-1.5 rounded text-gray-400 hover:text-red-600 hover:bg-red-50"
                title="Delete"
              >
                <TrashIcon class="h-4 w-4" />
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Pagination -->
    <div v-if="totalPages > 1" class="mt-6 flex items-center justify-between">
      <p class="text-sm text-gray-700">
        Showing {{ (currentPage - 1) * pageSize + 1 }} to {{ Math.min(currentPage * pageSize, totalTemplates) }} of {{ totalTemplates }} templates
      </p>
      <div class="flex gap-2">
        <button
          :disabled="currentPage === 1"
          @click="setPage(currentPage - 1); fetchTemplates()"
          class="px-3 py-1 border border-gray-300 rounded text-sm disabled:opacity-50 hover:bg-gray-50"
        >
          Previous
        </button>
        <button
          :disabled="currentPage >= totalPages"
          @click="setPage(currentPage + 1); fetchTemplates()"
          class="px-3 py-1 border border-gray-300 rounded text-sm disabled:opacity-50 hover:bg-gray-50"
        >
          Next
        </button>
      </div>
    </div>

    <!-- Setup Modal (new template) or Version Modal (existing template) -->
    <TemplateSetupModal
      :show="showSetupModal"
      :edit-template="editingTemplate"
      @close="handleSetupModalClose"
      @setup="handleSetupComplete"
      @version-created="handleVersionCreated"
    />

    <!-- Rollback Dialog -->
    <TemplateRollbackDialog
      :show="showRollbackDialog"
      :template="rollbackTarget"
      :versions="versions"
      @close="showRollbackDialog = false; rollbackTarget = null"
      @rollback="handleRollbackComplete"
    />

    <!-- Version History Panel -->
    <div
      v-if="showVersionPanel"
      class="fixed inset-y-0 right-0 z-40 w-96 bg-white shadow-xl border-l border-gray-200 overflow-y-auto"
    >
      <TemplateVersionHistory
        :versions="versions"
        :template-name="versionTemplate?.name"
        :is-loading="isLoading"
        :show-close="true"
        :active-version-id="versionTemplate?.current_version_id"
        @close="showVersionPanel = false; versionTemplate = null"
        @set-active-version="handleSetActiveVersion"
      />
    </div>

    <!-- Generate Document Modal -->
    <GenerateDocumentModal
      :show="showGenerateModal"
      :template="generateTarget"
      @close="showGenerateModal = false; generateTarget = null"
      @generated="handleDocumentGenerated"
    />

    <!-- Delete Confirmation -->
    <div
      v-if="showDeleteConfirm"
      class="fixed inset-0 z-50 overflow-y-auto"
      role="dialog"
      aria-modal="true"
    >
      <div class="flex items-end justify-center min-h-screen pt-4 px-4 pb-20 text-center sm:block sm:p-0">
        <div class="fixed inset-0 bg-gray-500 bg-opacity-75" @click="showDeleteConfirm = false"></div>
        <span class="hidden sm:inline-block sm:align-middle sm:h-screen">&#8203;</span>
        <div class="relative inline-block align-bottom bg-white rounded-lg px-4 pt-5 pb-4 text-left overflow-hidden shadow-xl sm:my-8 sm:align-middle sm:max-w-sm sm:w-full sm:p-6">
          <div class="mx-auto flex items-center justify-center h-12 w-12 rounded-full bg-red-100 mb-4">
            <TrashIcon class="h-6 w-6 text-red-600" />
          </div>
          <div class="text-center">
            <h3 class="text-lg font-medium text-gray-900 mb-2">{{ t('documents.templates.actions.delete') }}</h3>
            <p class="text-sm text-gray-500">{{ t('documents.templates.actions.confirmDelete') }}</p>
            <p v-if="deleteTarget" class="mt-2 text-sm font-medium text-gray-700">{{ deleteTarget.name }}</p>
          </div>
          <div class="mt-5 flex justify-end space-x-3">
            <button
              @click="showDeleteConfirm = false; deleteTarget = null"
              class="bg-white py-2 px-4 border border-gray-300 rounded-md text-sm font-medium text-gray-700 hover:bg-gray-50"
            >
              {{ t('common.cancel') }}
            </button>
            <button
              @click="handleDelete"
              :disabled="isSubmitting"
              class="inline-flex justify-center py-2 px-4 border border-transparent text-sm font-medium rounded-md text-white bg-red-600 hover:bg-red-700 disabled:opacity-50"
            >
              {{ t('documents.templates.actions.delete') }}
            </button>
          </div>
        </div>
      </div>
    </div>

  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatCalendarDate } from '@/utils/date'
import {
  PlusIcon,
  MagnifyingGlassIcon,
  ClockIcon,
  ArrowUturnLeftIcon,
  ClipboardDocumentIcon,
  DocumentDuplicateIcon,
  TrashIcon,
  ArrowPathIcon,
  DocumentTextIcon,
  DocumentArrowDownIcon,
  PencilIcon,
  EyeIcon,
  EyeSlashIcon,
} from '@heroicons/vue/24/outline'
import { useToast } from '@/composables/useToast'
import { useTemplateManagement } from '@/features/documents/composables/useTemplateManagement'
import TemplateSetupModal from '@/features/documents/components/TemplateSetupModal.vue'
import TemplateRollbackDialog from '@/features/documents/components/TemplateRollbackDialog.vue'
import TemplateVersionHistory from '@/features/documents/components/TemplateVersionHistory.vue'
import GenerateDocumentModal from '@/features/documents/components/GenerateDocumentModal.vue'
import type { DocumentTemplate, SetupTemplateResponse, RollbackTemplateResponse, GenerateDocumentResponse, CreateTemplateVersionResponse } from '@/services/documentTemplatesApi'

// Embedded inside the Configuration shell's Documents tab: drop the page
// padding + its own h1 so it sits flush under the numbering editors.
defineProps<{ embedded?: boolean }>()

const { t } = useI18n()
const toast = useToast()

const {
  templates,
  filteredTemplates,
  versions,
  isLoading,
  isSubmitting,
  error,
  successMessage,
  totalTemplates,
  currentPage,
  pageSize,
  totalPages,
  clearMessages,
  fetchTemplates,
  fetchVersions,
  setActiveVersion,
  deleteTemplate,
  cloneTemplate,
  setFilters,
  setPage,
} = useTemplateManagement()

// Local UI state
const showSetupModal = ref(false)
const showRollbackDialog = ref(false)
const showVersionPanel = ref(false)
const showDeleteConfirm = ref(false)
const showGenerateModal = ref(false)
const rollbackTarget = ref<DocumentTemplate | null>(null)
const versionTemplate = ref<DocumentTemplate | null>(null)
const deleteTarget = ref<DocumentTemplate | null>(null)
const generateTarget = ref<DocumentTemplate | null>(null)
const editingTemplate = ref<DocumentTemplate | null>(null)

// Filter state
const searchQuery = ref('')
const filterDocType = ref('')
const filterCategory = ref('')
const filterActiveOnly = ref(false)

// Fetch on mount
onMounted(() => {
  fetchTemplates()
})

// Filter handlers
let searchTimeout: ReturnType<typeof setTimeout> | null = null
function handleSearch() {
  if (searchTimeout) clearTimeout(searchTimeout)
  searchTimeout = setTimeout(() => {
    applyFilters()
  }, 300)
}

function applyFilters() {
  setFilters({
    search: searchQuery.value || undefined,
    document_type: filterDocType.value || undefined,
    category: filterCategory.value || undefined,
    active_only: filterActiveOnly.value || undefined,
  })
  fetchTemplates()
}

// Action handlers
function openSetupFresh() {
  editingTemplate.value = null
  showSetupModal.value = true
}

function handleSetupModalClose() {
  showSetupModal.value = false
  editingTemplate.value = null
}

function handleSetupComplete(response: SetupTemplateResponse) {
  showSetupModal.value = false
  editingTemplate.value = null
  toast.success(t('documents.templates.setup.success'))
  fetchTemplates()
}

function handleVersionCreated(_response: CreateTemplateVersionResponse) {
  showSetupModal.value = false
  editingTemplate.value = null
  toast.success(t('documents.templates.setup.versionCreated'))
  fetchTemplates()
}

function handleRollbackComplete(response: RollbackTemplateResponse) {
  showRollbackDialog.value = false
  rollbackTarget.value = null
  toast.success(t('documents.templates.versions.rollbackSuccess', 'Template rolled back successfully'))
  fetchTemplates()
}

async function handleSetActiveVersion(payload: { templateId: string; versionId: string; isPublished?: boolean }) {
  try {
    if (!payload.isPublished) {
      // Draft version — publish first (which also sets it as active)
      const { documentTemplatesApi } = await import('@/services/documentTemplatesApi')
      await documentTemplatesApi.publishVersion(payload.templateId, payload.versionId)
    } else {
      await setActiveVersion(payload.templateId, payload.versionId)
    }
    toast.success(t('documents.templates.versions.activateSuccess', { version: '' }))
    await fetchTemplates()
    // Refresh versions panel if open
    if (versionTemplate.value) {
      await fetchVersions(versionTemplate.value.id)
    }
  } catch (err) {
    toast.error(err instanceof Error ? err.message : 'Failed to set active version')
  }
}

function openRollback(template: DocumentTemplate) {
  rollbackTarget.value = template
  showRollbackDialog.value = true
}

async function viewVersions(template: DocumentTemplate) {
  versionTemplate.value = template
  showVersionPanel.value = true
  await fetchVersions(template.id)
}

function openGenerate(template: DocumentTemplate) {
  generateTarget.value = template
  showGenerateModal.value = true
}

function handleDocumentGenerated(response: GenerateDocumentResponse) {
  fetchTemplates()
}

function openSetupForEdit(template: DocumentTemplate) {
  editingTemplate.value = template
  showSetupModal.value = true
}

async function handleClone(template: DocumentTemplate) {
  try {
    await cloneTemplate(template.id, `${template.name} (Copy)`)
    toast.success(t('documents.templates.actions.cloneSuccess', 'Template cloned successfully'))
  } catch (err) {
    toast.error(t('documents.templates.actions.cloneFailed', 'Failed to clone template'))
  }
}

function confirmDelete(template: DocumentTemplate) {
  deleteTarget.value = template
  showDeleteConfirm.value = true
}

async function handleDelete() {
  if (!deleteTarget.value) return
  try {
    await deleteTemplate(deleteTarget.value.id)
    toast.success(t('documents.templates.actions.deleteSuccess', 'Template deleted successfully'))
  } catch (err) {
    toast.error(t('documents.templates.actions.deleteFailed', 'Failed to delete template'))
  }
  showDeleteConfirm.value = false
  deleteTarget.value = null
}

async function toggleActive(template: DocumentTemplate) {
  try {
    const { documentTemplatesApi } = await import('@/services/documentTemplatesApi')
    await documentTemplatesApi.updateTemplate(template.id, {
      is_active: !template.is_active,
    })
    toast.success(template.is_active
      ? t('documents.templates.actions.deactivated', 'Template deactivated')
      : t('documents.templates.actions.activated', 'Template activated'))
    await fetchTemplates()
  } catch (err) {
    toast.error(t('documents.templates.actions.toggleFailed', 'Failed to update template'))
  }
}

function copyToClipboard(text: string) {
  navigator.clipboard.writeText(text)
  toast.success(t('documents.templates.actions.idCopied', 'Template ID copied'))
}

function formatDate(dateString: string): string {
  const result = formatCalendarDate(dateString, { format: { year: 'numeric', month: 'short', day: 'numeric' } })
  return result === '-' ? dateString : result
}
</script>
