<template>
  <div class="min-h-screen bg-gray-50">
    <div class="mx-auto w-full min-w-0 max-w-[1600px] px-4 py-6 sm:px-6 lg:px-8">
      <!-- Header: the primary action stays visible -->
      <DsPageHeader class="mb-4" :title="t('navigation.propertyOwners')" :subtitle="t('owner.listSubtitle')">
        <template #actions>
          <DsButton v-if="can.createOwner" data-testid="add-owner-button" @click="router.push({ name: 'owners-create' })">
            <template #icon><PlusIcon class="h-4 w-4" /></template>
            {{ t('ownerDirectory.addOwner') }}
          </DsButton>
        </template>
      </DsPageHeader>

      <!-- Tabs + list options -->
      <div class="mb-4 flex items-end justify-between gap-3">
        <DsTabs v-model="activeTab" class="min-w-0 flex-1" id-prefix="owners-dir" :tabs="tabs" :aria-label="t('navigation.propertyOwners')" />
        <div ref="optionsRoot" class="relative mb-1 flex-none">
          <DsIconButton :label="t('ownerDirectory.options.label')" aria-haspopup="menu" :aria-expanded="showOptions" data-testid="list-options" @click="showOptions = !showOptions">
            <EllipsisHorizontalIcon class="h-6 w-6" />
          </DsIconButton>
          <div
            v-if="showOptions"
            role="menu"
            class="absolute right-0 z-30 mt-1 w-64 rounded-xl border border-gray-200 bg-white p-2 shadow-xl"
            data-testid="list-options-menu"
            @keydown.esc.stop="showOptions = false"
          >
            <template v-if="isMobile && activeTab === 'owners'">
              <button type="button" role="menuitem" class="option-item" data-testid="option-columns" @click="runOption(openColumns)">{{ t('ownerDirectory.toolbar.columns') }}</button>
              <button type="button" role="menuitem" class="option-item" data-testid="option-select" @click="runOption(toggleSelectionMode)">
                {{ selectionMode ? t('ownerDirectory.options.exitSelect') : t('ownerDirectory.options.select') }}
              </button>
              <div class="my-1 border-t border-gray-100" role="separator" />
            </template>
            <button v-if="can.createOwner" type="button" role="menuitem" class="option-item" data-testid="option-import" @click="runOption(() => (showImportWizard = true))">
              {{ t('ownerDirectory.options.import') }}
            </button>
            <button type="button" role="menuitem" class="option-item" data-testid="option-export-all" @click="runOption(exportAll)">
              {{ t('ownerDirectory.options.export') }}
            </button>
          </div>
        </div>
      </div>

      <OwnerGroupsTab v-if="activeTab === 'groups'" />

      <template v-else>
        <OwnerKpiStrip
          :summary="dir.summary.value"
          :status="dir.state.status"
          :loaded="dir.summaryLoaded.value"
          :categories="categoryOptions"
          :category-label="categoryLabel"
          class="mb-4"
          @set-status="dir.setStatus"
          @select-category="dir.filterByCategory"
          @show-all="dir.showAll"
        />

        <DsCard ref="cardRef" padding="none" class="min-w-0" :aria-label="t('ownerDirectory.table.caption')">
          <div class="p-3 sm:p-4">
          <OwnerBulkBar
            v-if="dir.selected.value.size > 0"
            :count="dir.selected.value.size"
            :can-edit="can.editOwner"
            :can-activate="bulk.hasInactive.value"
            :can-deactivate="bulk.hasActive.value"
            @action="onBulkAction"
            @clear="dir.clearSelection"
          />
          <OwnerToolbar
            v-else
            :search-text="dir.searchText.value"
            :filter-count="dir.filterCount.value"
            :compact="isMobile"
            @update:search-text="dir.setSearch"
            @commit-search="dir.commitSearch"
            @open-filters="showFilters = true"
            @open-columns="openColumns"
          />

          <!-- Applied filters + result count -->
          <div class="mt-3 flex flex-wrap items-center gap-2" data-testid="owner-chips-row">
            <template v-if="chips.length">
              <span
                v-for="chip in chips"
                :key="chip.id"
                class="inline-flex min-h-[36px] items-center gap-1 rounded-lg bg-blue-50 pl-3 pr-1 text-sm font-semibold text-primary-700"
                data-testid="filter-chip"
              >
                {{ chip.label }}
                <button
                  type="button"
                  class="flex h-8 w-8 items-center justify-center rounded-md hover:bg-blue-100 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
                  :aria-label="t('ownerDirectory.chips.remove', { label: chip.label })"
                  @click="chip.remove()"
                >
                  <XMarkIcon class="h-4 w-4" aria-hidden="true" />
                </button>
              </span>
              <button type="button" class="min-h-[44px] rounded-lg px-2 text-sm font-semibold text-primary-700 hover:bg-blue-50 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500" data-testid="clear-filters" @click="dir.clearFilters">
                {{ t('ownerDirectory.chips.clear') }}
              </button>
            </template>
            <p class="ml-auto text-sm font-medium text-gray-600" data-testid="owner-count">
              {{ dir.loading.value && dir.items.value.length === 0 ? '' : t('ownerDirectory.count', { count: dir.total.value }, dir.total.value) }}
            </p>
          </div>

          <!-- Failure -->
          <div v-if="dir.error.value" class="mt-4 rounded-xl border border-red-200 bg-red-50 p-6 text-center" role="alert" data-testid="owner-error">
            <p class="text-sm font-semibold text-red-800">{{ dir.error.value === 'filter' ? t('ownerDirectory.errors.filterInvalid') : t('ownerDirectory.errors.loadFailed') }}</p>
            <div class="mt-3 flex flex-wrap justify-center gap-2">
              <DsButton data-testid="owner-retry" @click="dir.reload">{{ t('ownerDirectory.errors.retry') }}</DsButton>
              <DsButton v-if="dir.error.value === 'filter'" variant="secondary" @click="dir.clearFilters">{{ t('ownerDirectory.chips.clear') }}</DsButton>
            </div>
          </div>

          <!-- Empty -->
          <DsEmptyState
            v-else-if="!dir.loading.value && dir.items.value.length === 0"
            class="mt-4"
            :title="dir.hasRefinement.value ? t('ownerDirectory.empty.noMatchTitle') : t('ownerDirectory.empty.title')"
            :description="dir.hasRefinement.value ? t('ownerDirectory.empty.noMatchHint') : t('ownerDirectory.empty.hint')"
            data-testid="owner-empty"
          >
            <template #icon><UsersIcon class="h-10 w-10" /></template>
            <template #actions>
              <template v-if="dir.hasRefinement.value">
                <DsButton v-if="dir.filterCount.value > 0" data-testid="empty-clear-filters" @click="dir.clearFilters">{{ t('ownerDirectory.chips.clear') }}</DsButton>
                <DsButton variant="secondary" @click="dir.showAll">{{ t('ownerDirectory.breakdown.showAll') }}</DsButton>
              </template>
              <template v-else>
                <DsButton v-if="can.createOwner && dir.state.status === 'active' && dir.summary.value.total === 0" @click="router.push({ name: 'owners-create' })">{{ t('ownerDirectory.addOwner') }}</DsButton>
                <DsButton v-else-if="dir.state.status !== 'all'" variant="secondary" @click="dir.showAll">{{ t('ownerDirectory.breakdown.showAll') }}</DsButton>
              </template>
            </template>
          </DsEmptyState>

          <!-- List -->
          <div v-else class="mt-3">
            <OwnerCards
              v-if="isMobile"
              :items="dir.items.value"
              :selected="dir.selected.value"
              :selection-mode="selectionMode"
              :loading="dir.loading.value"
              :type-label="typeLabel"
              :category-label="categoryLabel"
              :can="rowPermissions"
              @toggle="dir.toggle"
              @open-quick="openQuick"
              @open-properties="openProperties"
              @row-action="onRowAction"
            />
            <OwnerListTable
              v-else
              :items="dir.items.value"
              :columns="columns"
              :selected="dir.selected.value"
              :page-selected="dir.isPageSelected.value"
              :page-partial="dir.isPagePartial.value"
              :loading="dir.loading.value"
              :stacked="stacked"
              :sort-by="dir.state.sortBy"
              :sort-order="dir.state.sortOrder"
              @sort="(c) => dir.setSort(SORTABLE[c])"
              :type-label="typeLabel"
              :category-label="categoryLabel"
              :can="rowPermissions"
              @toggle="dir.toggle"
              @toggle-page="dir.togglePage"
              @open-quick="openQuick"
              @open-properties="openProperties"
              @row-action="onRowAction"
            />
          </div>

          <!-- Footer: range, page size, paging -->
          <div v-if="dir.total.value > 0" class="mt-3 flex flex-wrap items-center justify-between gap-3 border-t border-gray-100 pt-3" data-testid="owner-pager">
            <p class="text-sm text-gray-500" data-testid="owner-range">{{ t('ownerDirectory.pager.range', { from: rangeFrom, to: rangeTo, total: dir.total.value }) }}</p>
            <div class="flex items-center gap-2">
              <SelectMenu
                :model-value="String(dir.state.pageSize)"
                :options="pageSizeOptions"
                :aria-label="t('ownerDirectory.pager.pageSize')"
                class="w-40"
                data-testid="page-size"
                @update:model-value="(v: string) => dir.setPageSize(Number(v))"
              />
              <DsIconButton variant="secondary" :label="t('ownerDirectory.pager.previous')" :disabled="dir.state.page <= 1" data-testid="page-prev" @click="dir.setPage(dir.state.page - 1)">
                <ChevronLeftIcon class="h-5 w-5" />
              </DsIconButton>
              <DsIconButton variant="secondary" :label="t('ownerDirectory.pager.next')" :disabled="dir.state.page >= dir.totalPages.value" data-testid="page-next" @click="dir.setPage(dir.state.page + 1)">
                <ChevronRightIcon class="h-5 w-5" />
              </DsIconButton>
            </div>
          </div>
          </div>
        </DsCard>
      </template>
    </div>

    <OwnerFiltersDrawer :open="showFilters" :filters="dir.state.filters" :categories="categoryOptions" @close="showFilters = false" @apply="applyFilters" />
    <OwnerColumnsDrawer :open="showColumns" :prefs="cols.prefs.value" :hidden-by-width="hiddenByWidth" @close="showColumns = false" @save="saveColumns" />
    <OwnerQuickView :open="!!quickOwner" :owner="quickOwner" :category-label="fullCategoryLabel" :type-label="typeLabel" :can-edit="can.editOwner" @close="quickOwner = null" />
    <OwnerAssignContactDialog :open="bulk.showAssign.value" :owners="dir.selectedOwners.value" @close="bulk.showAssign.value = false" @submit="bulk.assignContact" />
    <OwnerGroupDialog :open="bulk.showGroup.value" :owners="dir.selectedOwners.value" @close="bulk.showGroup.value = false" @submit="bulk.addToGroup" />
    <OwnerBulkResultDialog :outcome="bulk.outcome.value" @close="bulk.outcome.value = null" />

    <BulkImportWizard :is-open="showImportWizard" initial-type="owners" @update:is-open="showImportWizard = $event" @import-completed="onImported" />

    <div class="sr-only" role="status" aria-live="polite" data-testid="owner-live-region">{{ dir.announcement.value }}</div>
  </div>
</template>

<script setup lang="ts">
/**
 * The owners directory: portfolio strip, search / filters / columns, selection with a contextual bulk
 * bar, table (cards below 768 px), quick view and row actions. State, URL sync and fetching live in
 * useOwnerDirectory; this view wires the pieces together.
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { EllipsisHorizontalIcon, PlusIcon, UsersIcon, XMarkIcon, ChevronLeftIcon, ChevronRightIcon } from '@heroicons/vue/24/outline'
import { DsButton, DsCard, DsEmptyState, DsIconButton, DsPageHeader, DsTabs } from '@/shared/components/ds'
import SelectMenu from '@/shared/components/ui/SelectMenu.vue'
import { usePartyCategories } from '@/composables/usePartyCategories'
import { partyCategoryLabelKey } from '@/utils/partyCategory'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { confirmDialog } from '@/composables/useConfirmDialog'
import { useToast } from '@/composables/useToast'
import { ownerService } from '@/services/ownerService'
import { ownerDirectoryApi } from '@/services/ownerDirectoryApi'
import { ownerDisplayName } from '@/shared/utils/ownerIdentity'
import BulkImportWizard from '@/features/import/components/BulkImportWizard.vue'
import OwnerGroupsTab from '@/features/owners/components/tabs/OwnerGroupsTab.vue'
import { useOwnerDirectory } from '../composables/useOwnerDirectory'
import { useOwnerColumns } from '../composables/useOwnerColumns'
import { useOwnerBulkActions } from '../composables/useOwnerBulkActions'
import {
  SORTABLE,
  displayedColumns,
  PAGE_SIZES,
  type ColumnPrefs,
  type DirectoryOwner,
  type FilterGroupKey,
  type OptionalColumn,
  type OwnerFilters,
} from '../utils/ownerDirectory'
import OwnerKpiStrip from '../components/directory/OwnerKpiStrip.vue'
import OwnerToolbar from '../components/directory/OwnerToolbar.vue'
import OwnerBulkBar from '../components/directory/OwnerBulkBar.vue'
import OwnerFiltersDrawer from '../components/directory/OwnerFiltersDrawer.vue'
import OwnerColumnsDrawer from '../components/directory/OwnerColumnsDrawer.vue'
import OwnerQuickView from '../components/directory/OwnerQuickView.vue'
import OwnerAssignContactDialog from '../components/directory/OwnerAssignContactDialog.vue'
import OwnerGroupDialog from '../components/directory/OwnerGroupDialog.vue'
import OwnerBulkResultDialog from '../components/directory/OwnerBulkResultDialog.vue'
import OwnerListTable from '../components/OwnerListTable.vue'
import OwnerCards from '../components/OwnerCards.vue'
import type { RowAction } from '../components/directory/OwnerRowMenu.vue'

const { t } = useI18n()
const router = useRouter()
const toast = useToast()
const perms = useRolePermissions()

const dir = useOwnerDirectory()
const cols = useOwnerColumns()
const { options: packCategories } = usePartyCategories('owner')
// The directory speaks in the short wording ("Sole proprietor", "Joint ownership"); the quick view gives the full one.
const categoryOptions = computed(() => packCategories.value.map((o) => ({ ...o, label: o.shortLabel ?? o.label })))

// ---- labels ------------------------------------------------------------------
function categoryLabel(code?: string | null): string {
  const c = (code ?? '').trim() || 'individual'
  return categoryOptions.value.find((o) => o.value === c)?.label ?? t(partyCategoryLabelKey(c))
}
const typeLabel = categoryLabel
function fullCategoryLabel(code?: string | null): string {
  const c = (code ?? '').trim() || 'individual'
  return packCategories.value.find((o) => o.value === c)?.label ?? t(partyCategoryLabelKey(c))
}
const nameOf = (o: DirectoryOwner) => ownerDisplayName(o)

const bulk = useOwnerBulkActions(dir, { category: categoryLabel })

// ---- tabs + options ------------------------------------------------------------
const activeTab = ref('owners')
const tabs = computed(() => [
  { value: 'owners', label: t('ownerDirectory.tabs.owners') },
  { value: 'groups', label: t('ownerDirectory.tabs.groups') },
])
const showOptions = ref(false)
const optionsRoot = ref<HTMLElement | null>(null)
const showImportWizard = ref(false)
function runOption(fn: () => void) {
  showOptions.value = false
  fn()
}
function onDocClick(e: MouseEvent) {
  if (showOptions.value && optionsRoot.value && !optionsRoot.value.contains(e.target as Node)) showOptions.value = false
}

// ---- permissions ---------------------------------------------------------------
function allowed(resource: string, actions: string[]): boolean {
  if (perms.isAgencyAdmin.value || perms.isSystemAdmin.value) return true
  return actions.some((a) => perms.hasPermission(resource, a))
}
const can = computed(() => ({
  createOwner: allowed('owners', ['create', 'write', 'manage']),
  editOwner: allowed('owners', ['update', 'write', 'manage']),
  addProperty: allowed('properties', ['create', 'write', 'manage']),
  createEngagement: allowed('engagements', ['create', 'write', 'manage']),
}))
const rowPermissions = computed(() => ({
  edit: can.value.editOwner,
  addProperty: can.value.addProperty,
  createEngagement: can.value.createEngagement,
}))

// ---- responsive ----------------------------------------------------------------
const viewport = ref(typeof window === 'undefined' ? 1440 : window.innerWidth)
const cardWidth = ref(1200)
const cardRef = ref<{ el: HTMLElement | null } | null>(null)
const card = computed(() => cardRef.value?.el ?? null)
let observer: ResizeObserver | null = null
const isMobile = computed(() => viewport.value < 768)
const stacked = computed(() => viewport.value < 1280)
// Extra saved columns need room: they appear once the content area is wide enough (about 1440 px screens).
const EXTRA_COLUMNS_MIN_WIDTH = 1000
const EXTRA_COLUMNS: OptionalColumn[] = ['email', 'engagements', 'taxProfile', 'payoutStatus', 'created']
const columns = computed(() => {
  const shown = displayedColumns(cols.prefs.value)
  const wide = cardWidth.value >= EXTRA_COLUMNS_MIN_WIDTH
  return shown.filter((c) => !(stacked.value && c === 'type')).filter((c) => wide || !EXTRA_COLUMNS.includes(c))
})
const hiddenByWidth = computed(() => (cardWidth.value >= EXTRA_COLUMNS_MIN_WIDTH ? [] : EXTRA_COLUMNS))
function onResize() {
  viewport.value = window.innerWidth
}

// ---- selection mode (phones) ---------------------------------------------------
const selectionMode = ref(false)
function toggleSelectionMode() {
  selectionMode.value = !selectionMode.value
  if (!selectionMode.value) dir.clearSelection()
}

// ---- drawers -------------------------------------------------------------------
const showFilters = ref(false)
const showColumns = ref(false)
const quickOwner = ref<DirectoryOwner | null>(null)
function openColumns() {
  showColumns.value = true
}
function applyFilters(f: OwnerFilters) {
  dir.applyFilters(f)
  showFilters.value = false
}
function saveColumns(p: ColumnPrefs) {
  cols.save(p)
  showColumns.value = false
  toast.success(t('ownerDirectory.columns.saved'))
}
function openQuick(o: DirectoryOwner) {
  quickOwner.value = o
}

// ---- chips ---------------------------------------------------------------------
const chips = computed(() => {
  const f = dir.state.filters
  const out: Array<{ id: string; label: string; remove: () => void }> = []
  for (const code of f.categories) {
    out.push({
      id: `cat-${code}`,
      label: categoryLabel(code),
      remove: () => dir.applyFilters({ ...f, categories: f.categories.filter((c) => c !== code) }),
    })
  }
  const group = (key: FilterGroupKey, label: string) => out.push({ id: key, label, remove: () => dir.removeGroup(key) })
  const opt = (key: string) => t(`ownerDirectory.chips.value.${key}`)
  if (f.contact === 'person' && f.contactName.trim()) group('contact', t('ownerDirectory.chips.contactPerson', { name: f.contactName.trim() }))
  else if (f.contact === 'assigned' || f.contact === 'missing') group('contact', `${t('ownerDirectory.filters.contact')}: ${opt(`contact_${f.contact}`)}`)
  if (f.properties) group('properties', opt(`properties_${f.properties}`))
  if (f.engagement) group('engagement', `${t('ownerDirectory.filters.engagement')}: ${opt(`engagement_${f.engagement}`)}`)
  if (f.taxProfile) group('taxProfile', `${t('ownerDirectory.filters.taxProfile')}: ${opt(`tax_${f.taxProfile}`)}`)
  if (f.payoutAccount) group('payoutAccount', `${t('ownerDirectory.filters.payoutAccount')}: ${opt(`payout_${f.payoutAccount}`)}`)
  if (f.documents) group('documents', `${t('ownerDirectory.filters.documents')}: ${opt(`documents_${f.documents}`)}`)
  return out
})

// ---- pager ---------------------------------------------------------------------
const pageSizeOptions = PAGE_SIZES.map((n) => ({ value: String(n), label: t('ownerDirectory.pager.perPage', { count: n }) }))
const rangeFrom = computed(() => (dir.total.value === 0 ? 0 : (dir.state.page - 1) * dir.state.pageSize + 1))
const rangeTo = computed(() => Math.min(dir.total.value, (dir.state.page - 1) * dir.state.pageSize + dir.items.value.length))

// ---- actions ---------------------------------------------------------------------
function openProperties(o: DirectoryOwner) {
  router.push({ name: 'properties-list', query: { owner: o.id } })
}

async function changeOwnerStatus(o: DirectoryOwner, status: 'active' | 'inactive') {
  const action = status === 'inactive' ? 'deactivate' : 'activate'
  const label = `${nameOf(o)}${o.owner_code ? ` (${o.owner_code})` : ''}`
  const ok = await confirmDialog({
    title: t(`ownerDirectory.confirm.${action}Title`),
    message: t(`ownerDirectory.confirm.${action}One`, { owner: label }),
    confirmLabel: t(`ownerDirectory.menu.${action}`),
    tone: status === 'inactive' ? 'danger' : 'default',
  })
  if (!ok) return
  try {
    const results = await ownerDirectoryApi.bulkStatus([o.id], status)
    if (results[0]?.status !== 'success') throw new Error('not changed')
    const message = t(`ownerDirectory.confirm.${action}Done`, { owner: nameOf(o) })
    toast.success(message)
    dir.announce(message)
    dir.patchOwners([o.id], { status })
    await dir.refreshKeeping([...dir.selected.value].filter((id) => id !== o.id))
  } catch {
    toast.error(t(`ownerDirectory.confirm.${action}Failed`, { owner: nameOf(o) }))
  }
}

function onRowAction(action: RowAction, o: DirectoryOwner) {
  const id = o.id
  switch (action) {
    case 'view': return void router.push({ name: 'owners-detail', params: { id } })
    case 'edit': return void router.push({ name: 'owners-edit', params: { id } })
    case 'add-property': return void router.push({ name: 'properties-create', params: { ownerId: id } })
    case 'create-engagement': return void router.push({ name: 'engagements-create', query: { owner_id: id } })
    case 'statements': return void router.push({ name: 'owners-detail', params: { id }, query: { tab: 'statements' } })
    case 'payout': return void router.push({ name: 'owners-detail', params: { id }, query: { tab: 'payment-destinations' } })
    case 'representatives': return void router.push({ name: 'owners-detail', params: { id }, query: { tab: 'overview' }, hash: '#owner-representatives' })
    case 'deactivate': return void changeOwnerStatus(o, 'inactive')
    case 'activate': return void changeOwnerStatus(o, 'active')
  }
}

function onBulkAction(id: 'export' | 'assign-contact' | 'add-to-group' | 'deactivate' | 'activate') {
  if (id === 'export') bulk.exportSelected()
  else if (id === 'assign-contact') bulk.showAssign.value = true
  else if (id === 'add-to-group') bulk.showGroup.value = true
  else bulk.changeStatus(id === 'deactivate' ? 'inactive' : 'active')
}

async function exportAll() {
  try {
    // The server walks the whole filtered set, so the paging is left out.
    const filters = { ...dir.params.value }
    delete filters.page
    delete filters.page_size
    const blob = await ownerService.exportOwnersCSV(filters as never)
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `owners_${new Date().toISOString().slice(0, 10)}.csv`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)
  } catch {
    toast.error(t('ownerDirectory.errors.exportFailed'))
  }
}

function onImported() {
  showImportWizard.value = false
  dir.reload()
}

onMounted(() => {
  window.addEventListener('resize', onResize)
  document.addEventListener('mousedown', onDocClick)
  if (typeof ResizeObserver !== 'undefined') {
    observer = new ResizeObserver((entries) => {
      cardWidth.value = entries[0]?.contentRect.width ?? cardWidth.value
    })
  }
  dir.init()
})
// The card is re-created when the tabs switch; keep measuring the current one.
watch(
  card,
  (el, previous) => {
    if (previous) observer?.unobserve(previous)
    if (el) {
      cardWidth.value = el.clientWidth || cardWidth.value
      observer?.observe(el)
    }
  },
  { flush: 'post' },
)
onBeforeUnmount(() => {
  window.removeEventListener('resize', onResize)
  document.removeEventListener('mousedown', onDocClick)
  observer?.disconnect()
})
</script>

<style scoped>
.option-item {
  @apply flex min-h-[44px] w-full items-center rounded-lg px-3 text-left text-sm text-gray-900 hover:bg-gray-50 focus:bg-gray-100 focus:outline-none;
}
</style>
