<template>
  <div class="p-6 max-w-[1600px] mx-auto">
    <!-- Header -->
    <div>
      <h1 class="text-2xl font-bold text-gray-900">
        {{ t('import.dataManagement.title') }}
      </h1>
      <p class="mt-1 text-sm text-gray-500">
        {{ t('import.dataManagement.subtitle') }}
      </p>
    </div>

    <!-- Tabs -->
    <div class="mt-5 border-b border-gray-200">
      <nav class="-mb-px flex gap-8" role="tablist">
        <button
          v-for="tab in tabs"
          :key="tab.key"
          type="button"
          role="tab"
          :aria-selected="activeTab === tab.key"
          :class="[
            'whitespace-nowrap border-b-2 pb-3 text-sm font-medium focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 rounded-t',
            activeTab === tab.key
              ? 'border-primary-600 text-primary-600'
              : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
          ]"
          @click="activeTab = tab.key"
        >
          {{ t(`import.dataManagement.tabs.${tab.key}`) }}
        </button>
      </nav>
    </div>

    <!-- ================= IMPORTS TAB ================= -->
    <div v-if="activeTab === 'imports'" class="mt-6 space-y-8">
      <!-- Safety banner -->
      <div
        v-if="showBanner"
        class="flex items-start gap-3 rounded-xl border border-gray-200 bg-gray-50 px-4 py-3"
      >
        <span class="mt-0.5 flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-primary-100">
          <InformationCircleIcon class="h-5 w-5 text-primary-600" aria-hidden="true" />
        </span>
        <div class="flex-1">
          <p class="text-sm font-semibold text-gray-900">{{ t('import.dataManagement.banner.title') }}</p>
          <p class="text-sm text-gray-500">{{ t('import.dataManagement.banner.body') }}</p>
        </div>
        <button
          type="button"
          class="rounded p-1 text-gray-400 hover:text-gray-600 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
          :aria-label="t('import.dataManagement.banner.dismiss')"
          @click="showBanner = false"
        >
          <XMarkIcon class="h-5 w-5" aria-hidden="true" />
        </button>
      </div>

      <!-- Search -->
      <div class="relative max-w-md">
        <MagnifyingGlassIcon class="pointer-events-none absolute left-3 top-1/2 h-5 w-5 -translate-y-1/2 text-gray-400" aria-hidden="true" />
        <input
          v-model="search"
          type="search"
          :placeholder="t('import.dataManagement.searchPlaceholder')"
          class="block w-full rounded-lg border border-gray-300 bg-white py-2.5 pl-10 pr-3 text-sm text-gray-900 placeholder-gray-400 shadow-sm focus:border-primary-500 focus:ring-primary-500"
        />
      </div>

      <!-- Catalog groups -->
      <p v-if="filteredCatalog.length === 0" class="text-sm text-gray-500">
        {{ t('import.dataManagement.noResults') }}
      </p>

      <section v-for="group in filteredCatalog" :key="group.key" class="space-y-3">
        <div class="flex items-center justify-between">
          <h2 class="text-sm font-semibold text-gray-900">
            {{ t(`import.dataManagement.groups.${group.key}`) }}
          </h2>
          <div v-if="group.note" class="flex items-center gap-1 text-xs text-gray-400">
            {{ t('import.dataManagement.dependenciesNote') }}
            <InformationCircleIcon class="h-4 w-4" aria-hidden="true" />
          </div>
        </div>

        <!-- Cards -->
        <div
          :class="[
            'grid grid-cols-1 gap-4',
            group.key === 'migrationDocuments' ? 'md:grid-cols-2' : 'md:grid-cols-3'
          ]"
        >
          <button
            v-for="item in group.items"
            :key="item.type"
            type="button"
            class="group flex items-center justify-between gap-4 rounded-xl border border-gray-200 bg-white p-4 text-left shadow-sm transition hover:border-primary-300 hover:shadow focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
            :aria-label="`${actionLabel(item)} ${cardTitle(item.type)}`"
            @click="launchImport(item)"
          >
            <span class="flex min-w-0 items-start gap-3">
              <component :is="item.icon" class="mt-0.5 h-6 w-6 shrink-0 text-gray-400" aria-hidden="true" />
              <span class="min-w-0">
                <span class="block text-sm font-semibold text-gray-900">{{ cardTitle(item.type) }}</span>
                <span class="mt-0.5 block text-xs text-gray-500">{{ cardDescription(item.type) }}</span>
              </span>
            </span>
            <ArrowRightIcon class="h-5 w-5 shrink-0 text-gray-300 transition-colors group-hover:text-primary-600" aria-hidden="true" />
          </button>
        </div>
      </section>

    </div>

    <!-- ================= HISTORY TAB ================= -->
    <div v-else-if="activeTab === 'history'" class="mt-6 space-y-4">
      <div class="flex flex-col gap-3 sm:flex-row">
        <select
          v-model="historyFilters.type"
          class="rounded-md border-gray-300 text-sm focus:border-primary-500 focus:ring-primary-500"
          @change="onHistoryFilterChange"
        >
          <option value="">{{ t('import.history.allTypes') }}</option>
          <option v-for="ty in allTypes" :key="ty" :value="ty">{{ typeLabel(ty) }}</option>
        </select>
        <select
          v-model="historyFilters.status"
          class="rounded-md border-gray-300 text-sm focus:border-primary-500 focus:ring-primary-500"
          @change="onHistoryFilterChange"
        >
          <option value="">{{ t('import.history.allStatuses') }}</option>
          <option value="pending">{{ t('import.status.pending') }}</option>
          <option value="processing">{{ t('import.status.processing') }}</option>
          <option value="completed">{{ t('import.status.completed') }}</option>
          <option value="failed">{{ t('import.status.failed') }}</option>
        </select>
      </div>
      <div class="overflow-hidden rounded-xl border border-gray-200 bg-white shadow-sm">
        <div v-if="historyLoading" class="px-6 py-10 text-center text-sm text-gray-500">…</div>
        <p v-else-if="historyJobs.length === 0" class="px-6 py-10 text-center text-sm text-gray-500">
          {{ t('import.history.noJobs') }}
        </p>
        <table v-else class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr class="text-left text-xs font-medium uppercase tracking-wider text-gray-500">
              <th scope="col" class="px-6 py-3">{{ t('import.dataManagement.recent.file') }}</th>
              <th scope="col" class="px-6 py-3">{{ t('import.dataManagement.recent.type') }}</th>
              <th scope="col" class="px-6 py-3">{{ t('import.dataManagement.recent.records') }}</th>
              <th scope="col" class="px-6 py-3">{{ t('import.dataManagement.recent.status') }}</th>
              <th scope="col" class="px-6 py-3">{{ t('import.dataManagement.recent.date') }}</th>
              <th scope="col" class="relative px-6 py-3"><span class="sr-only">{{ t('import.dataManagement.recent.actions') }}</span></th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-100">
            <tr
              v-for="job in historyJobs"
              :key="job.id"
              class="cursor-pointer text-sm hover:bg-gray-50"
              @click="viewJob(job)"
            >
              <td class="px-6 py-3">
                <span class="flex items-center gap-2 text-gray-900">
                  <DocumentTextIcon class="h-4 w-4 shrink-0 text-gray-400" aria-hidden="true" />
                  <span class="max-w-[240px] truncate">{{ job.fileName }}</span>
                </span>
              </td>
              <td class="px-6 py-3 text-gray-600">{{ typeLabel(job.type) }}</td>
              <td class="px-6 py-3 text-gray-600">{{ job.totalRecords }}</td>
              <td class="px-6 py-3">
                <span :class="['inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium', displayStatus(job).cls]">{{ displayStatus(job).label }}</span>
              </td>
              <td class="px-6 py-3 text-gray-600">{{ formatDate(job.createdAt) }}</td>
              <td class="px-6 py-3 text-right" @click.stop>
                <button
                  type="button"
                  class="rounded p-1 text-gray-400 hover:bg-gray-100 hover:text-gray-600 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
                  :aria-label="t('import.dataManagement.recent.viewDetails')"
                  @click="viewJob(job)"
                >
                  <EllipsisVerticalIcon class="h-5 w-5" aria-hidden="true" />
                </button>
              </td>
            </tr>
          </tbody>
        </table>
        <div v-if="historyJobs.length > 0" class="flex items-center justify-between border-t border-gray-200 px-6 py-3 text-sm text-gray-600">
          <div class="flex items-center gap-2">
            <span>{{ t('import.dataManagement.recent.rowsPerPage') }}</span>
            <select
              v-model.number="historyPageSize"
              class="rounded-md border-gray-300 py-1 pl-2 pr-8 text-sm focus:border-primary-500 focus:ring-primary-500"
              @change="onHistoryPageSizeChange"
            >
              <option v-for="n in [10, 25, 50]" :key="n" :value="n">{{ n }}</option>
            </select>
          </div>
          <div class="flex items-center gap-3">
            <span>{{ t('import.dataManagement.recent.range', { from: historyRangeFrom, to: historyRangeTo, total: historyTotal }) }}</span>
            <div class="flex items-center gap-1">
              <button type="button" class="rounded-md border border-gray-300 p-1.5 text-gray-500 disabled:opacity-40 enabled:hover:bg-gray-50" :disabled="historyPage === 0" aria-label="Previous" @click="historyPrev">
                <ChevronLeftIcon class="h-4 w-4" aria-hidden="true" />
              </button>
              <button type="button" class="rounded-md border border-gray-300 p-1.5 text-gray-500 disabled:opacity-40 enabled:hover:bg-gray-50" :disabled="historyRangeTo >= historyTotal" aria-label="Next" @click="historyNext">
                <ChevronRightIcon class="h-4 w-4" aria-hidden="true" />
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- ================= TEMPLATES TAB ================= -->
    <div v-else-if="activeTab === 'templates'" class="mt-6 space-y-4">
      <p class="text-sm text-gray-500">{{ t('import.dataManagement.templatesTab.description') }}</p>
      <div class="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-3">
        <div
          v-for="item in templateItems"
          :key="item.type"
          class="flex items-center justify-between gap-3 rounded-xl border border-gray-200 bg-white p-4 shadow-sm"
        >
          <span class="flex items-center gap-3">
            <component :is="item.icon" class="h-5 w-5 shrink-0 text-gray-400" aria-hidden="true" />
            <span class="text-sm font-semibold text-gray-900">{{ cardTitle(item.type) }}</span>
          </span>
          <button
            type="button"
            class="inline-flex shrink-0 items-center gap-1.5 rounded-md border border-gray-300 px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
            @click="download(item.type)"
          >
            <ArrowDownTrayIcon class="h-4 w-4" aria-hidden="true" />
            {{ t('import.dataManagement.templatesTab.download') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Import flow -->
    <DataImportFlow
      :is-open="wizardOpen"
      :initial-type="wizardType"
      @update:is-open="wizardOpen = $event"
      @import-completed="onImportCompleted"
    />

    <!-- Job detail modal -->
    <Teleport to="body">
      <div v-if="detailOpen" class="fixed inset-0 z-50">
        <div class="fixed inset-0 bg-gray-900/50 backdrop-blur-sm" @click="detailOpen = false" />
        <div class="fixed inset-0 overflow-y-auto">
          <div class="flex min-h-full items-center justify-center p-4">
            <div class="relative w-full max-w-2xl overflow-hidden rounded-xl bg-white shadow-2xl" @click.stop>
              <div class="border-b border-gray-200 bg-gray-50 px-6 py-4">
                <h3 class="text-lg font-semibold text-gray-900">{{ t('import.history.detailsTitle') }}</h3>
              </div>
              <div class="p-6">
                <ImportPreviewReport v-if="detailPreview" :preview="detailPreview" />
                <ImportProgress v-else-if="detailJob" :job="detailJob" @download-error-report="downloadErrors" @download-skipped-report="downloadSkipped" />
              </div>
              <div class="flex justify-end border-t border-gray-200 bg-gray-50 px-6 py-4">
                <button type="button" class="rounded-md border border-gray-300 px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50" @click="detailOpen = false">
                  {{ t('common.close') }}
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { matchesSearch } from '@/utils/searchKey'
import { ref, computed, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import {
  MagnifyingGlassIcon, InformationCircleIcon, XMarkIcon, ArrowRightIcon,
  EllipsisVerticalIcon, ChevronLeftIcon, ChevronRightIcon, ArrowDownTrayIcon, DocumentTextIcon,
  UsersIcon, BuildingOffice2Icon, UserPlusIcon, CurrencyDollarIcon, UserGroupIcon,
  ClipboardDocumentListIcon, BuildingLibraryIcon, CloudArrowUpIcon, DocumentDuplicateIcon
} from '@heroicons/vue/24/outline'
import { formatTimestamp } from '@/utils/date'
import { importApi, type EntityType } from '@/services/importApi'
import type { ImportJob, ImportType, ImportPreviewReport as ImportPreviewReportType } from '@/types/import'
import DataImportFlow from '@/features/import/components/DataImportFlow.vue'
import ImportProgress from '@/features/import/components/ImportProgress.vue'
import ImportPreviewReport from '@/features/import/components/ImportPreviewReport.vue'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()

type TabKey = 'imports' | 'history' | 'templates'
const tabs: { key: TabKey }[] = [{ key: 'imports' }, { key: 'history' }, { key: 'templates' }]
const activeTab = ref<TabKey>((route.query.tab as TabKey) || 'imports')
watch(activeTab, (tab) => {
  router.replace({ query: { ...route.query, tab } })
  if (tab === 'history') loadHistory()
})

const showBanner = ref(true)
const search = ref('')

interface CatalogItem { type: ImportType; icon: any; action?: 'import' | 'startMigration' }
interface CatalogGroup { key: string; layout: 'wide' | 'compact'; badge?: boolean; note?: boolean; items: CatalogItem[] }

const catalog: CatalogGroup[] = [
  { key: 'portfolio', layout: 'wide', items: [
    { type: 'owners', icon: UsersIcon },
    { type: 'properties_with_units', icon: BuildingOffice2Icon },
    { type: 'prospects', icon: UserPlusIcon },
  ] },
  { key: 'leasing', layout: 'wide', items: [
    { type: 'lease_onboarding', icon: DocumentTextIcon },
  ] },
  { key: 'financialHistory', layout: 'wide', note: true, items: [
    { type: 'invoices', icon: DocumentTextIcon },
    { type: 'renter_payments', icon: CurrencyDollarIcon },
    { type: 'owner_disbursements', icon: UserGroupIcon },
    { type: 'expenses', icon: ClipboardDocumentListIcon },
    { type: 'tax_records', icon: BuildingLibraryIcon },
  ] },
  { key: 'migrationDocuments', layout: 'wide', items: [
    { type: 'legacy_combo', icon: CloudArrowUpIcon, action: 'startMigration' },
    { type: 'documents', icon: DocumentDuplicateIcon },
  ] },
]

const allCatalogItems = computed(() => catalog.flatMap(g => g.items))
const allTypes = computed(() => allCatalogItems.value.map(i => i.type))
// Templates tab only lists types that actually have a downloadable CSV template
// (legacy migration and bulk documents have none).
const NO_TEMPLATE: ImportType[] = ['legacy_combo', 'documents']
const templateItems = computed(() => allCatalogItems.value.filter(i => !NO_TEMPLATE.includes(i.type)))

function cardTitle(type: ImportType): string { return t(`import.dataManagement.cards.${type}.title`) }
function cardDescription(type: ImportType): string { return t(`import.dataManagement.cards.${type}.description`) }
function actionLabel(item: CatalogItem): string {
  return item.action === 'startMigration' ? t('import.dataManagement.startMigration') : t('import.dataManagement.import')
}

const filteredCatalog = computed<CatalogGroup[]>(() => {
  const q = search.value.trim().toLowerCase()
  if (!q) return catalog
  return catalog
    .map(g => ({ ...g, items: g.items.filter(i =>
      matchesSearch(cardTitle(i.type), q) || matchesSearch(cardDescription(i.type), q)
    ) }))
    .filter(g => g.items.length > 0)
})

// ---- Import wizard control ----
const wizardOpen = ref(false)
const wizardType = ref<ImportType | undefined>(undefined)

function launchImport(item: CatalogItem) {
  wizardType.value = item.type
  wizardOpen.value = true
}
function onImportCompleted() {
  if (activeTab.value === 'history') loadHistory()
}

// ---- History tab ----
const historyJobs = ref<ImportJob[]>([])
const historyLoading = ref(false)
const historyFilters = ref<{ type: string; status: string }>({ type: '', status: '' })
const historyPage = ref(0)
const historyPageSize = ref(10)
const historyTotal = ref(0)
const historyRangeFrom = computed(() => (historyTotal.value === 0 ? 0 : historyPage.value * historyPageSize.value + 1))
const historyRangeTo = computed(() => Math.min((historyPage.value + 1) * historyPageSize.value, historyTotal.value))

async function loadHistory() {
  historyLoading.value = true
  try {
    const res = await importApi.listJobs({
      limit: historyPageSize.value,
      offset: historyPage.value * historyPageSize.value,
      entityType: (historyFilters.value.type || undefined) as EntityType | undefined,
      status: (historyFilters.value.status || undefined) as ImportJob['status'] | undefined,
    })
    historyJobs.value = res.jobs
    historyTotal.value = res.total
  } catch (e) {
    console.error('Failed to load import history', e)
  } finally {
    historyLoading.value = false
  }
}
function onHistoryFilterChange() { historyPage.value = 0; loadHistory() }
function onHistoryPageSizeChange() { historyPage.value = 0; loadHistory() }
function historyPrev() { if (historyPage.value > 0) { historyPage.value--; loadHistory() } }
function historyNext() { if (historyRangeTo.value < historyTotal.value) { historyPage.value++; loadHistory() } }

// ---- Templates tab ----
async function download(type: ImportType) {
  try {
    const blob = await importApi.downloadTemplate(type as EntityType)
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `maagi-${type}-template.csv`
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    URL.revokeObjectURL(url)
  } catch (e) {
    console.error('Failed to download template', e)
  }
}

// ---- Job detail modal ----
const detailOpen = ref(false)
const detailJob = ref<ImportJob | null>(null)
const detailPreview = ref<ImportPreviewReportType | null>(null)
async function viewJob(job: ImportJob) {
  detailJob.value = job
  detailPreview.value = null
  detailOpen.value = true
  try {
    const report = await importApi.getJobReport(job.id)
    if (report?.preview) detailPreview.value = report.preview
    // Surface the per-row failures inline (and feed the CSV download) by
    // attaching the normalized report errors to the job shown in the modal.
    if (report?.errors?.length && detailJob.value) {
      detailJob.value = { ...detailJob.value, processingErrors: report.errors }
    }
    // Same treatment for skipped rows so the skipped-details table renders.
    if (detailJob.value) {
      detailJob.value = { ...detailJob.value, skippedRows: report?.skipped ?? [] }
    }
  } catch { /* report not ready — show progress */ }
}
async function downloadErrors() {
  if (!detailJob.value) return
  try {
    const report = await importApi.getJobReport(detailJob.value.id)
    await importApi.downloadErrors(report.errors || [])
  } catch (e) {
    console.error('Failed to download error report', e)
  }
}
async function downloadSkipped() {
  if (!detailJob.value) return
  try {
    const report = await importApi.getJobReport(detailJob.value.id)
    await importApi.downloadSkipped(report.skipped || [])
  } catch (e) {
    console.error('Failed to download skipped report', e)
  }
}

// ---- Display helpers ----
function typeLabel(type: string): string {
  if (!type) return t('common.unknown')
  const key = `import.types.${type}.label`
  const translated = t(key)
  return translated === key ? type : translated
}
function displayStatus(job: ImportJob): { label: string; cls: string } {
  if (job.status === 'completed' && job.failedRecords > 0) {
    return { label: t('import.dataManagement.derivedStatus.needsReview'), cls: 'bg-amber-100 text-amber-800' }
  }
  const map: Record<string, string> = {
    completed: 'bg-green-100 text-green-800',
    failed: 'bg-red-100 text-red-800',
    processing: 'bg-blue-100 text-blue-800',
    validating: 'bg-blue-100 text-blue-800',
    pending: 'bg-gray-100 text-gray-800',
    cancelled: 'bg-gray-100 text-gray-800',
  }
  return { label: t(`import.status.${job.status}`), cls: map[job.status] || map.pending }
}
function formatDate(dateString: string): string {
  return formatTimestamp(dateString, { format: { year: 'numeric', month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' } })
}

onMounted(() => {
  if (activeTab.value === 'history') loadHistory()
})
</script>
