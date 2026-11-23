<template>
  <div class="max-w-7xl mx-auto">
    <PageHeader
      :title="t('common.import.page.title', 'Bulk Import Center')"
      :description="t('common.import.page.subtitle', 'Upload your data or download our templates to get started. Drop a CSV on any card to begin.')"
      :breadcrumbs="[{ label: t('common.import.page.title', 'Bulk Import Center') }]"
    >
      <template #actions>
        <router-link
          :to="{ name: 'import-history' }"
          class="inline-flex items-center gap-2 h-9 px-3 text-sm font-medium text-muted-foreground hover:text-foreground transition-colors"
        >
          <History class="w-4 h-4" />
          {{ t('common.import.page.viewHistory', 'View full import history') }}
        </router-link>
      </template>
    </PageHeader>

    <!-- Two-column grid: Simple | Complex -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-8 mb-10">
      <!-- Column 1: Simple -->
      <section>
        <h2 class="text-xs font-semibold uppercase tracking-wider text-muted-foreground mb-4">{{ t('common.import.page.simpleImports', 'Simple imports') }}</h2>
        <div class="space-y-4">
          <div
            v-for="type in simpleTypes"
            :key="type.id"
            class="relative group bg-white dark:bg-card border-2 rounded-xl shadow-sm overflow-hidden transition-all cursor-pointer select-none"
            :class="[
              dragOverCard === type.id
                ? 'border-primary dark:border-primary-500 bg-primary-50/50 dark:bg-primary-700/20'
                : 'border-zinc-100 dark:border-slate-700 hover:border-primary-500 dark:hover:border-primary-500/70',
            ]"
            @click="handleCardAction(type)"
            @dragover.prevent="dragOverCard = type.id"
            @dragleave="dragOverCard = dragOverCard === type.id ? null : dragOverCard"
            @drop.prevent="handleDrop($event, type)"
          >
            <input
              :ref="el => (fileInputs[type.id] = el as HTMLInputElement)"
              type="file"
              accept=".csv"
              class="hidden"
              @change="handleFileChange($event, type)"
            />
            <div class="p-5 flex items-start gap-4">
              <div :class="['w-11 h-11 rounded-lg flex items-center justify-center shrink-0', type.bg]">
                <component :is="type.icon" :class="['h-5 w-5', type.fg]" />
              </div>
              <div class="min-w-0 flex-1">
                <h3 class="text-base font-semibold text-foreground">{{ type.title }}</h3>
                <p class="text-sm text-muted-foreground mt-0.5">{{ type.description }}</p>
              </div>
            </div>
            <div class="px-5 pb-4 flex items-center justify-end">
              <button
                type="button"
                class="inline-flex items-center gap-1.5 text-xs font-medium text-muted-foreground hover:text-primary dark:hover:text-primary-400 transition-colors"
                @click.stop="downloadTemplateForType(type)"
              >
                <Download class="w-3.5 h-3.5" />
                {{ t('common.import.page.downloadCsvTemplate', 'Download .csv template') }}
              </button>
            </div>
            <!-- Drop overlay -->
            <div
              v-if="dragOverCard === type.id"
              class="absolute inset-0 flex items-center justify-center bg-white/90 dark:bg-card/95 rounded-xl pointer-events-none"
            >
              <span class="text-sm font-medium text-primary-700 dark:text-primary-300">{{ t('common.import.page.dropToStart', 'Drop to start import') }}</span>
            </div>
          </div>
        </div>
      </section>

      <!-- Column 2: Complex / Relational -->
      <section>
        <h2 class="text-xs font-semibold uppercase tracking-wider text-muted-foreground mb-4">{{ t('common.import.page.complexRelational', 'Complex / relational') }}</h2>
        <div class="space-y-4">
          <div
            v-for="type in complexTypes"
            :key="type.id"
            class="relative group bg-white dark:bg-card border-2 rounded-xl shadow-sm overflow-hidden transition-all cursor-pointer select-none"
            :class="[
              dragOverCard === type.id
                ? 'border-primary dark:border-primary-500 bg-primary-50/50 dark:bg-primary-700/20'
                : 'border-zinc-100 dark:border-slate-700 hover:border-primary-500 dark:hover:border-primary-500/70',
            ]"
            @click="handleCardAction(type)"
            @dragover.prevent="dragOverCard = type.id"
            @dragleave="dragOverCard = dragOverCard === type.id ? null : dragOverCard"
            @drop.prevent="handleDrop($event, type)"
          >
            <input
              v-if="type.combined"
              :ref="el => (fileInputs[type.id] = el as HTMLInputElement)"
              type="file"
              accept=".csv"
              class="hidden"
              @change="handleFileChange($event, type)"
            />
            <div class="p-5 flex items-start gap-4">
              <div :class="['w-11 h-11 rounded-lg flex items-center justify-center shrink-0', type.bg]">
                <component :is="type.icon" :class="['h-5 w-5', type.fg]" />
              </div>
              <div class="min-w-0 flex-1">
                <div class="flex items-center gap-2">
                  <h3 class="text-base font-semibold text-foreground">{{ type.title }}</h3>
                  <span
                    v-if="type.powerUser"
                    class="inline-flex items-center px-1.5 py-0.5 rounded text-[10px] font-medium bg-violet-100 text-violet-700 dark:bg-violet-900/40 dark:text-violet-300"
                  >
                    {{ t('common.import.page.powerUser', 'Power user') }}
                  </span>
                </div>
                <p class="text-sm text-muted-foreground mt-0.5">{{ type.description }}</p>
              </div>
            </div>
            <div class="px-5 pb-4 flex items-center justify-end">
              <button
                type="button"
                class="inline-flex items-center gap-1.5 text-xs font-medium text-muted-foreground hover:text-primary dark:hover:text-primary-400 transition-colors"
                @click.stop="downloadTemplateForType(type)"
              >
                <Download class="w-3.5 h-3.5" />
                {{ t('common.import.page.downloadCsvTemplate', 'Download .csv template') }}
              </button>
            </div>
            <div
              v-if="dragOverCard === type.id"
              class="absolute inset-0 flex items-center justify-center bg-white/90 dark:bg-card/95 rounded-xl pointer-events-none"
            >
              <span class="text-sm font-medium text-primary-700 dark:text-primary-300">{{ t('common.import.page.dropToStart', 'Drop to start import') }}</span>
            </div>
          </div>
        </div>
      </section>
    </div>

    <!-- Document imports (ZIP) -->
    <section class="mb-10">
      <h2 class="text-xs font-semibold uppercase tracking-wider text-muted-foreground mb-4">{{ t('common.import.page.documentImports', 'Document imports') }}</h2>
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
        <div
          v-for="type in zipTypes"
          :key="type.id"
          class="relative group bg-white dark:bg-card border-2 rounded-xl shadow-sm overflow-hidden transition-all cursor-pointer select-none"
          :class="[
            dragOverCard === type.id
              ? 'border-violet-400 dark:border-violet-500 bg-violet-50/50 dark:bg-violet-700/10'
              : 'border-zinc-100 dark:border-slate-700 hover:border-violet-400 dark:hover:border-violet-500/70',
          ]"
          @click="handleZipCardAction(type)"
          @dragover.prevent="dragOverCard = type.id"
          @dragleave="dragOverCard = dragOverCard === type.id ? null : dragOverCard"
          @drop.prevent="handleZipDrop($event, type)"
        >
          <input
            :ref="el => (fileInputs[type.id] = el as HTMLInputElement)"
            type="file"
            accept=".zip,application/zip"
            class="hidden"
            @change="handleZipFileChange($event, type)"
          />
          <div class="p-5 flex items-start gap-4">
            <div :class="['w-11 h-11 rounded-lg flex items-center justify-center shrink-0', type.bg]">
              <component :is="type.icon" :class="['h-5 w-5', type.fg]" />
            </div>
            <div class="min-w-0 flex-1">
              <h3 class="text-base font-semibold text-foreground">{{ type.title }}</h3>
              <p class="text-sm text-muted-foreground mt-0.5">{{ type.description }}</p>
            </div>
          </div>
          <div
            v-if="dragOverCard === type.id"
            class="absolute inset-0 flex items-center justify-center bg-white/90 dark:bg-card/95 rounded-xl pointer-events-none"
          >
            <span class="text-sm font-medium text-violet-700 dark:text-violet-300">{{ t('common.import.page.dropToStart', 'Drop to start import') }}</span>
          </div>
        </div>
      </div>
    </section>

    <!-- Combined preview (when user uploaded a combined CSV) -->
    <div
      v-if="combinedPreview"
      class="mb-10 bg-white dark:bg-card border border-zinc-100 dark:border-slate-700 rounded-xl shadow-sm overflow-hidden"
    >
      <div class="px-6 py-4 border-b border-zinc-100 dark:border-slate-700">
        <p class="text-xs font-semibold uppercase tracking-wide text-primary dark:text-primary">{{ t('common.import.page.preview', 'Preview') }}</p>
        <h3 class="text-lg font-semibold text-foreground mt-1">
          {{ combinedPreview.type === 'owners-properties' ? t('common.import.page.ownersAndProperties', 'Owners & Properties') : t('common.import.page.ownersAndRenters', 'Owners & Renters') }}
        </h3>
        <p class="text-sm text-muted-foreground mt-0.5">
          {{ previewSummary }}
        </p>
      </div>
      <div class="p-6 space-y-4">
        <div class="flex flex-wrap items-center gap-2">
          <button
            type="button"
            class="inline-flex items-center gap-2 h-10 px-4 rounded-lg bg-primary dark:bg-primary text-white text-sm font-medium hover:bg-primary-700 dark:hover:bg-primary/90 transition disabled:opacity-60"
            :disabled="combinedPreview.validRows.length === 0 || combinedImporting"
            @click="runCombinedImport(combinedPreview.type)"
          >
            <Loader2 v-if="combinedImporting" class="h-4 w-4 animate-spin" />
            <Upload v-else class="h-4 w-4" />
            {{ combinedPreview.type === 'owners-properties' ? t('common.import.page.importOwnersProperties', 'Import owners & properties') : t('common.import.page.importOwnersRenters', 'Import owners & renters') }}
          </button>
          <button
            type="button"
            class="inline-flex items-center gap-2 h-10 px-4 rounded-lg border border-zinc-200 dark:border-slate-600 bg-white dark:bg-card text-sm font-medium text-foreground hover:bg-zinc-50 dark:hover:bg-slate-800/50 transition"
            @click="resetCombinedPreview"
          >
            {{ t('common.import.page.clear', 'Clear') }}
          </button>
        </div>
        <div v-if="combinedPreview.invalidRows.length" class="space-y-2">
          <p class="text-sm font-semibold text-red-600 dark:text-red-400">{{ t('common.import.page.invalidRowsTitle', 'Invalid rows') }}</p>
          <ul class="list-disc pl-5 text-sm text-foreground space-y-1">
            <li v-for="row in combinedPreview.invalidRows" :key="row.row">
              Row {{ row.row }}: {{ row.errors.join(', ') }}
            </li>
          </ul>
        </div>
        <div v-if="combinedPreview.parseErrors.length" class="space-y-2">
          <p class="text-sm font-semibold text-red-600 dark:text-red-400">{{ t('common.import.page.fileErrorsTitle', 'File errors') }}</p>
          <ul class="list-disc pl-5 text-sm text-foreground space-y-1">
            <li v-for="err in combinedPreview.parseErrors" :key="`${err.row}-${err.message}`">
              Row {{ err.row }}: {{ err.message }}
            </li>
          </ul>
        </div>
        <div v-if="combinedPreview.validRows.length" class="overflow-x-auto border border-zinc-200 dark:border-slate-700 rounded-lg">
          <table class="min-w-full text-sm">
            <thead class="bg-zinc-50 dark:bg-slate-800/50">
              <tr class="text-left text-muted-foreground">
                <th class="px-4 py-3 font-semibold">{{ t('common.import.page.owner', 'Owner') }}</th>
                <th class="px-4 py-3 font-semibold">
                  {{ combinedPreview.type === 'owners-properties' ? t('common.import.page.property', 'Property') : t('common.import.page.renter', 'Renter') }}
                </th>
              </tr>
            </thead>
            <tbody class="divide-y divide-zinc-100 dark:divide-slate-700">
              <tr
                v-for="(row, idx) in combinedPreview.validRows.slice(0, 5)"
                :key="idx"
                class="text-foreground"
              >
                <td class="px-4 py-3">
                  <div class="font-medium">
                    {{ row.owner.first_name }} {{ row.owner.last_name || row.owner.company_name }}
                  </div>
                  <div class="text-xs text-muted-foreground">{{ row.owner.email }}</div>
                </td>
                <td class="px-4 py-3" v-if="combinedPreview.type === 'owners-properties'">
                  <div class="font-medium">{{ (row as OwnerPropertyCombinedRow).property.title }}</div>
                  <div class="text-xs text-muted-foreground">{{ (row as OwnerPropertyCombinedRow).property.address_city }}</div>
                </td>
                <td class="px-4 py-3" v-else>
                  <div class="font-medium">{{ (row as OwnerRenterCombinedRow).renter.first_name }} {{ (row as OwnerRenterCombinedRow).renter.last_name }}</div>
                  <div class="text-xs text-muted-foreground">{{ (row as OwnerRenterCombinedRow).renter.email }}</div>
                </td>
              </tr>
            </tbody>
          </table>
          <p class="text-xs text-muted-foreground px-4 py-2 border-t border-zinc-100 dark:border-slate-700">
            {{ showingRowsText }}
          </p>
        </div>
      </div>
    </div>

    <!-- Recent Activity -->
    <section>
      <h2 class="text-lg font-semibold text-foreground mb-4">{{ t('common.import.page.recentActivity', 'Recent activity') }}</h2>
      <div
        class="bg-white dark:bg-card border border-zinc-100 dark:border-slate-700 rounded-xl shadow-sm overflow-hidden"
      >
        <div v-if="recentLoading" class="flex items-center justify-center py-12">
          <div class="animate-spin rounded-full h-8 w-8 border-2 border-zinc-200 border-t-primary dark:border-t-primary" />
        </div>
        <div v-else-if="recentJobs.length === 0" class="px-6 py-10 text-center">
          <p class="text-sm text-muted-foreground">{{ t('common.import.page.noImportsYet', 'No imports yet. Drop a CSV on a card above to get started.') }}</p>
        </div>
        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-zinc-100 dark:divide-slate-700">
            <thead class="bg-zinc-50 dark:bg-slate-800/50">
              <tr>
                <th scope="col" class="px-6 py-3 text-left text-xs font-semibold text-muted-foreground uppercase tracking-wider">{{ t('common.import.page.date', 'Date') }}</th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-semibold text-muted-foreground uppercase tracking-wider">{{ t('common.import.page.type', 'Type') }}</th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-semibold text-muted-foreground uppercase tracking-wider">{{ t('common.import.page.status', 'Status') }}</th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-semibold text-muted-foreground uppercase tracking-wider">{{ t('common.import.page.rowsProcessed', 'Rows processed') }}</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-zinc-100 dark:divide-slate-700">
              <tr
                v-for="job in recentJobs"
                :key="job.id"
                class="hover:bg-zinc-50 dark:hover:bg-slate-800/30 transition-colors"
              >
                <td class="px-6 py-4 whitespace-nowrap text-sm text-foreground">
                  {{ formatJobDate(job.created_at) }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-foreground">
                  {{ formatJobType(job.type) }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span
                    :class="['inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium', getStatusClass(job.status)]"
                  >
                    {{ job.status }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-foreground">
                  <template v-if="job.successful_records != null || job.failed_records != null">
                    <span v-if="job.successful_records != null" class="text-green-600 dark:text-green-400">✓ {{ job.successful_records }}</span>
                    <span v-if="job.failed_records != null && job.failed_records > 0" class="ml-2 text-red-600 dark:text-red-400">✗ {{ job.failed_records }}</span>
                  </template>
                  <template v-else>{{ job.total_rows ?? 0 }}</template>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-if="recentJobs.length > 0" class="px-6 py-3 border-t border-zinc-100 dark:border-slate-700">
          <router-link
            :to="{ name: 'import-history' }"
            class="text-xs font-medium text-primary dark:text-primary hover:underline"
          >
            {{ t('common.import.page.viewAllHistory', 'View all import history →') }}
          </router-link>
        </div>
      </div>
    </section>

    <!-- Modals -->
    <BulkImportWithEditModal
      :is-open="showModal && currentModal === 'owners'"
      :initial-file="droppedFile"
      entity-type="owners"
      @close="closeModal"
      @success="onModalSuccess"
    />
    <BulkImportWithEditModal
      :is-open="showModal && currentModal === 'properties'"
      :initial-file="droppedFile"
      entity-type="properties"
      @close="closeModal"
      @success="onModalSuccess"
    />
    <RenterBulkImportModal
      :is-open="showModal && currentModal === 'renters'"
      :initial-file="droppedFile"
      @close="closeModal"
      @success="onModalSuccess"
    />
    <LegacyComboImportModal
      :is-open="showModal && currentModal === 'legacy_combo'"
      :initial-file="droppedFile"
      @close="closeModal"
      @success="onModalSuccess"
    />
    <BulkDocumentZipImportModal
      :is-open="showModal && currentModal === 'documents'"
      :initial-file="droppedFile"
      @close="closeModal"
      @success="onModalSuccess"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useTranslation } from 'i18next-vue'
import {
  Loader2,
  Upload,
  UserCircle2,
  Building,
  ContactRound,
  Link2,
  Network,
  Archive,
  History,
  Download,
  FileArchive,
} from 'lucide-vue-next'
import BulkImportWithEditModal from '@/components/import/BulkImportWithEditModal.vue'
import RenterBulkImportModal from '@/components/renters/BulkImportModal.vue'
import LegacyComboImportModal from '@/components/import/LegacyComboImportModal.vue'
import BulkDocumentZipImportModal from '@/components/import/BulkDocumentZipImportModal.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import type { EntityType } from '@/services/importApi'
import { importApi, type ImportJob, type ImportJobStatus } from '@/services/importApi'
import { toast } from '@/utils/toast'

const { t } = useTranslation()
import {
  processOwnerPropertyCombinedCSV,
  processOwnerRenterCombinedCSV,
  type OwnerPropertyCombinedRow,
  type OwnerRenterCombinedRow,
} from '@/utils/csvParser'
import { ownerApi } from '@/services/ownerApi'

type CombinedType = 'owners-properties' | 'owners-renters'

interface ImportTypeConfig {
  id: string
  title: string
  description: string
  icon: typeof UserCircle2
  bg: string
  fg: string
  templateType: EntityType
  combined: boolean
  powerUser?: boolean
}

const simpleTypes = computed<ImportTypeConfig[]>(() => [
  {
    id: 'owners',
    title: t('common.import.page.types.owners', 'Owners'),
    description: t('common.import.page.types.ownersDesc', 'Import multiple owners at once.'),
    icon: UserCircle2,
    bg: 'bg-primary-50 dark:bg-primary-700/30',
    fg: 'text-primary dark:text-primary-400',
    templateType: 'owners',
    combined: false,
  },
  {
    id: 'properties',
    title: t('common.import.page.types.properties', 'Properties'),
    description: t('common.import.page.types.propertiesDesc', 'Import properties with owner links.'),
    icon: Building,
    bg: 'bg-primary-50 dark:bg-primary-700/30',
    fg: 'text-primary dark:text-primary-400',
    templateType: 'properties',
    combined: false,
  },
  {
    id: 'renters',
    title: t('common.import.page.types.renters', 'Renters'),
    description: t('common.import.page.types.rentersDesc', 'Import renters and attach to properties.'),
    icon: ContactRound,
    bg: 'bg-amber-50 dark:bg-amber-950/30',
    fg: 'text-amber-600 dark:text-amber-400',
    templateType: 'renters',
    combined: false,
  },
])

const complexTypes = computed<ImportTypeConfig[]>(() => [
  {
    id: 'owners-properties',
    title: t('common.import.page.types.ownersProperties', 'Owners & Properties'),
    description: t('common.import.page.types.ownersPropertiesDesc', 'Single CSV to create owners and their properties.'),
    icon: Link2,
    bg: 'bg-indigo-50 dark:bg-indigo-950/30',
    fg: 'text-indigo-600 dark:text-indigo-400',
    templateType: 'owners-and-properties',
    combined: true,
  },
  {
    id: 'owners-renters',
    title: t('common.import.page.types.ownersRenters', 'Owners & Renters'),
    description: t('common.import.page.types.ownersRentersDesc', 'Single CSV to create owners and their renters.'),
    icon: Network,
    bg: 'bg-purple-50 dark:bg-purple-950/30',
    fg: 'text-purple-600 dark:text-purple-400',
    templateType: 'owners-and-renters',
    combined: true,
  },
  {
    id: 'legacy_combo',
    title: t('common.import.page.types.legacySystem', 'Legacy System Import'),
    description: t('common.import.page.types.legacySystemDesc', 'Import owners, properties, units, renters & leases from a legacy system.'),
    icon: Archive,
    bg: 'bg-rose-50 dark:bg-rose-950/30',
    fg: 'text-rose-600 dark:text-rose-400',
    templateType: 'legacy_combo',
    combined: false,
    powerUser: true,
  },
])

/**
 * ZIP-archive imports (documents flow). Kept in its own list so it can render
 * in a dedicated section — these don't follow the "Download CSV template"
 * pattern of CSV imports.
 */
const zipTypes = computed<ImportTypeConfig[]>(() => [
  {
    id: 'documents',
    title: t('common.import.page.types.documents', 'Documents (ZIP)'),
    description: t(
      'common.import.page.types.documentsDesc',
      'Upload a ZIP archive with a manifest to attach files to owners, properties, leases, or renters.',
    ),
    icon: FileArchive,
    bg: 'bg-violet-50 dark:bg-violet-950/30',
    fg: 'text-violet-600 dark:text-violet-300',
    templateType: 'documents',
    combined: false,
  },
])

const breadcrumbItems = computed(() => [{ label: t('common.import.page.title', 'Bulk Import Center'), to: { name: 'bulk-import' } }])

const previewSummary = computed(() => {
  if (!combinedPreview.value) return ''
  const v = t('common.import.page.validCount', { valid: combinedPreview.value.valid, defaultValue: `Valid: ${combinedPreview.value.valid}` })
  const i = t('common.import.page.invalidCount', { invalid: combinedPreview.value.invalid, defaultValue: `Invalid: ${combinedPreview.value.invalid}` })
  const tt = t('common.import.page.totalCount', { total: combinedPreview.value.total, defaultValue: `Total: ${combinedPreview.value.total}` })
  return `${v} • ${i} • ${tt}`
})

const showingRowsText = computed(() => {
  if (!combinedPreview.value) return ''
  return t('common.import.page.showingRows', { count: combinedPreview.value.validRows.length, defaultValue: `Showing first 5 rows (${combinedPreview.value.validRows.length} total valid rows)` })
})

const showModal = ref(false)
const currentModal = ref<string>('owners')
const droppedFile = ref<File | null>(null)
const dragOverCard = ref<string | null>(null)
const fileInputs: Record<string, HTMLInputElement | null> = {}

const combinedPreview = ref<{
  type: CombinedType
  valid: number
  invalid: number
  total: number
  validRows: Array<OwnerPropertyCombinedRow | OwnerRenterCombinedRow>
  invalidRows: Array<{ row: number; errors: string[] }>
  parseErrors: Array<{ row: number; message: string }>
} | null>(null)
const combinedImporting = ref(false)

const recentJobs = ref<ImportJob[]>([])
const recentLoading = ref(true)

onMounted(async () => {
  try {
    const res = await importApi.listImportJobs({ limit: 5 })
    recentJobs.value = res.jobs ?? []
  } catch {
    recentJobs.value = []
  } finally {
    recentLoading.value = false
  }
})

function formatJobDate(iso: string | undefined): string {
  if (!iso) return '—'
  try {
    return new Date(iso).toLocaleString(undefined, { dateStyle: 'short', timeStyle: 'short' })
  } catch {
    return iso
  }
}

function formatJobType(type: string | undefined): string {
  if (!type) return '—'
  const map: Record<string, string> = {
    owners: t('common.import.page.jobTypes.owners', 'Owners'),
    properties: t('common.import.page.jobTypes.properties', 'Properties'),
    renters: t('common.import.page.jobTypes.renters', 'Renters'),
    'owners-and-properties': t('common.import.page.jobTypes.ownersAndProperties', 'Owners & Properties'),
    'owners-and-renters': t('common.import.page.jobTypes.ownersAndRenters', 'Owners & Renters'),
    legacy_combo: t('common.import.page.jobTypes.legacySystem', 'Legacy System'),
    documents: t('common.import.page.jobTypes.documents', 'Documents (ZIP)'),
  }
  return map[type] ?? type
}

/** ZIP cards always click-to-browse (no preview parsing like CSV combos). */
function handleZipCardAction(type: ImportTypeConfig) {
  fileInputs[type.id]?.click()
}

function handleZipDrop(event: DragEvent, type: ImportTypeConfig) {
  dragOverCard.value = null
  const file = event.dataTransfer?.files?.[0]
  if (!file) return
  const isZip =
    file.name.toLowerCase().endsWith('.zip') ||
    file.type === 'application/zip' ||
    file.type === 'application/x-zip-compressed'
  if (!isZip) {
    toast.error({ key: 'common.import.zip.invalidType', fallback: 'Please upload a valid ZIP file (.zip)' })
    return
  }
  droppedFile.value = file
  currentModal.value = type.id
  showModal.value = true
}

function handleZipFileChange(event: Event, type: ImportTypeConfig) {
  const target = event.target as HTMLInputElement
  const file = target.files?.[0]
  target.value = ''
  if (!file) return
  droppedFile.value = file
  currentModal.value = type.id
  showModal.value = true
}

function getStatusClass(status: ImportJobStatus | string | undefined): string {
  const s = (status ?? '').toLowerCase()
  const map: Record<string, string> = {
    pending: 'bg-amber-100 text-amber-800 dark:bg-amber-900/30 dark:text-amber-200',
    processing: 'bg-primary-100 text-primary-700 dark:bg-primary-700/30 dark:text-primary-200',
    completed: 'bg-green-100 text-green-800 dark:bg-green-900/30 dark:text-green-200',
    failed: 'bg-red-100 text-red-800 dark:bg-red-900/30 dark:text-red-200',
    cancelled: 'bg-zinc-100 text-zinc-700 dark:bg-zinc-700 dark:text-zinc-300',
  }
  return map[s] ?? 'bg-zinc-100 text-zinc-700 dark:bg-zinc-700 dark:text-zinc-300'
}

function handleCardAction(type: ImportTypeConfig) {
  if (type.combined) {
    fileInputs[type.id]?.click()
  } else {
    currentModal.value = type.id
    showModal.value = true
  }
}

function handleDrop(event: DragEvent, type: ImportTypeConfig) {
  dragOverCard.value = null
  const file = event.dataTransfer?.files?.[0]
  if (!file) return
  if (!file.name.toLowerCase().endsWith('.csv')) {
    toast.error({ key: 'toasts.import.invalidFile', fallback: 'Please drop a CSV file.' })
    return
  }
  if (type.combined) {
    processDroppedCombinedFile(file, type.id as CombinedType)
  } else {
    droppedFile.value = file
    currentModal.value = type.id
    showModal.value = true
  }
}

async function processDroppedCombinedFile(file: File, type: CombinedType) {
  try {
    const text = await file.text()
    const result =
      type === 'owners-properties'
        ? processOwnerPropertyCombinedCSV(text)
        : processOwnerRenterCombinedCSV(text)
    combinedPreview.value = {
      type,
      valid: result.validRows.length,
      invalid: result.invalidRows.length,
      total: result.validRows.length + result.invalidRows.length,
      validRows: result.validRows,
      invalidRows: result.invalidRows.map((r) => ({ row: r.row, errors: r.errors })),
      parseErrors: result.parseErrors.map((e) => ({ row: e.row, message: e.message })),
    }
    toast.success({ key: 'toasts.import.previewReady', fallback: 'Preview ready. Review rows before importing.' })
  } catch {
    toast.error({ key: 'toasts.import.parseFailed', fallback: 'Failed to parse CSV. Check the file format.' })
  }
}

function handleFileChange(event: Event, type: ImportTypeConfig) {
  const target = event.target as HTMLInputElement
  const file = target.files?.[0]
  target.value = ''
  if (!file) return
  if (type.combined) {
    processDroppedCombinedFile(file, type.id as CombinedType)
  } else {
    droppedFile.value = file
    currentModal.value = type.id
    showModal.value = true
  }
}

function downloadTemplateForType(type: ImportTypeConfig) {
  const entityType = type.templateType
  importApi
    .downloadTemplate(entityType)
    .then((blob) => {
      const url = window.URL.createObjectURL(blob)
      const link = document.createElement('a')
      link.href = url
      link.download = `import-template-${type.id}.csv`
      document.body.appendChild(link)
      link.click()
      document.body.removeChild(link)
      window.URL.revokeObjectURL(url)
      toast.success({ key: 'toasts.import.templateDownloaded', fallback: 'Template downloaded.' })
    })
    .catch(() => {
      toast.error({ key: 'toasts.import.templateFailed', fallback: 'Failed to download template.' })
    })
}

function closeModal() {
  showModal.value = false
  droppedFile.value = null
  refreshRecentJobs()
}

function onModalSuccess() {
  closeModal()
  refreshRecentJobs()
}

async function refreshRecentJobs() {
  try {
    const res = await importApi.listImportJobs({ limit: 5 })
    recentJobs.value = res.jobs ?? []
  } catch {
    // keep existing
  }
}

function resetCombinedPreview() {
  combinedPreview.value = null
}

async function runCombinedImport(type: CombinedType) {
  if (!combinedPreview.value || combinedPreview.value.type !== type) return
  if (combinedPreview.value.validRows.length === 0) {
    toast.error({ key: 'toasts.import.noValidRows', fallback: 'No valid rows to import' })
    return
  }
  combinedImporting.value = true
  try {
    if (type === 'owners-properties') {
      await ownerApi.bulkImportOwnersAndProperties(combinedPreview.value.validRows as OwnerPropertyCombinedRow[])
    } else {
      await ownerApi.bulkImportOwnersAndRenters(combinedPreview.value.validRows as OwnerRenterCombinedRow[])
    }
    toast.success({ key: 'toasts.import.completed', fallback: 'Import completed successfully' })
    resetCombinedPreview()
    await refreshRecentJobs()
  } catch {
    toast.error({ key: 'toasts.import.failed', fallback: 'Combined import failed. Please try again.' })
  } finally {
    combinedImporting.value = false
  }
}
</script>
