<!--
  TaxFilesView — the year's tax files, for the notices (property tax redesign, screens on the design system). The
  coverage card counts every eligible property, so a property without a tax file lowers it; a banner offers to
  create the missing files after a preview. Status tabs filter by notice; the list groups by taxpayer (stable owner
  id), by accounting post or not at all, remembered per browser. No payments here: they live in the register.
-->
<template>
  <div class="mx-auto w-full min-w-0 max-w-[1600px] space-y-4 px-4 py-6 sm:px-6 lg:px-8" data-testid="tax-files">
    <DsPageHeader :title="t('tax.files.title')" :subtitle="t('tax.files.subtitle')">
      <template #actions>
        <SelectMenu v-model="yearValue" :options="yearOptions" :aria-label="t('tax.files.fiscalYear')" class="w-28" data-testid="tax-files-year" />
        <DsButton v-if="canManageTax" variant="secondary" data-testid="tax-files-import-opening" @click="showImport = true">
          <template #icon><ArrowUpTrayIcon class="h-5 w-5" /></template>
          {{ t('tax.files.importOpening') }}
        </DsButton>
      </template>
    </DsPageHeader>

    <BulkImportWizard :is-open="showImport" :allowed-types="['tax_records']" initial-type="tax_records" @update:is-open="showImport = $event" @import-completed="onImported" />

    <DsCard v-if="!loadingYears && !yearInfo" data-testid="tax-files-year-closed">
      <DsEmptyState :title="t('tax.files.notOpenTitle', { year })" :description="t('tax.files.notOpenHelp')">
        <template #icon><FolderIcon class="h-6 w-6" /></template>
        <template v-if="canManageTax" #actions>
          <DsButton :loading="opening" data-testid="tax-files-open-year" @click="openYear">{{ t('tax.files.openYear', { year }) }}</DsButton>
        </template>
      </DsEmptyState>
    </DsCard>

    <template v-else-if="yearInfo">
      <DsAlert v-if="yearInfo.unverified_rates" tone="info" :title="t('tax.files.unverifiedNote')" />

      <!-- Coverage -->
      <DsCard data-testid="tax-files-coverage">
        <div class="flex flex-wrap items-baseline justify-between gap-2">
          <p class="text-card-title text-ink">{{ t('tax.files.coverageTitle', { verified: cov.verified, base: cov.base }) }}</p>
          <span class="text-card-title tabular-nums text-success-700">{{ percent(cov.percent) }}</span>
        </div>
        <DsProgressBar class="mt-3" :segments="segments" :total="cov.base" :label="segments.map((s) => `${s.value} ${s.label}`).join(', ')" />
        <div class="mt-3 flex flex-wrap items-center gap-x-4 gap-y-1 text-small text-secondary-600">
          <button v-for="s in legend" :key="s.key" type="button" class="inline-flex items-center gap-1.5 tabular-nums hover:text-primary-700 hover:underline" @click="s.tab && (tab = s.tab)">
            <span class="inline-block h-2 w-2 rounded-sm" :class="s.dot" aria-hidden="true" />{{ s.text }}
          </button>
          <span class="ml-auto tabular-nums text-secondary-500">{{ t('tax.screens.taxpayers', { count: cov.taxpayers }, cov.taxpayers) }} · {{ t('tax.screens.files', { count: cov.files }, cov.files) }}</span>
        </div>
      </DsCard>

      <DsAlert v-if="missingFiles.length" :title="t('tax.files.missingTitle', { count: missingFiles.length, year }, missingFiles.length)" data-testid="tax-files-missing">
        {{ missingNames }}
        <template v-if="canManageTax" #actions>
          <DsButton size="sm" variant="secondary" data-testid="tax-files-missing-review" @click="showMissing = true">
            <template #icon><EyeIcon class="h-4 w-4" /></template>
            {{ t('tax.files.review') }}
          </DsButton>
        </template>
      </DsAlert>

      <DsCard padding="none" class="min-w-0" :aria-busy="loading">
        <div class="px-5 pt-2"><DsTabs v-model="tab" :tabs="tabs" id-prefix="tax-files" :aria-label="t('tax.files.noticeFilter')" /></div>
        <div class="p-3 sm:p-4">
          <div class="flex flex-wrap items-center gap-3">
            <div class="min-w-0 flex-1 basis-56">
              <DsInput id="tax-files-search" v-model="search" type="search" :placeholder="t('tax.files.searchPlaceholder')" :aria-label="t('tax.files.searchPlaceholder')" data-testid="tax-files-search" />
            </div>
            <SelectMenu v-model="groupBy" :options="groupOptions" :aria-label="t('tax.screens.groupBy')" class="w-56" data-testid="tax-files-group" />
            <DsButton variant="secondary" :class="filterCount ? '!border-primary-300 !bg-surface-selected !text-primary-700' : ''" data-testid="tax-files-filters" @click="showFilters = true">
              <template #icon><AdjustmentsHorizontalIcon class="h-5 w-5" /></template>
              {{ filterCount ? t('tax.screens.filtersCount', { count: filterCount }) : t('tax.screens.filters') }}
            </DsButton>
          </div>
          <div class="mt-3 flex flex-wrap items-center gap-2">
            <span v-for="c in chips" :key="c.key" class="inline-flex min-h-[36px] items-center gap-1 rounded-lg bg-primary-50 pl-3 pr-1 text-sm font-semibold text-primary-700">
              {{ c.label }}
              <button type="button" class="flex h-8 w-8 items-center justify-center rounded-md hover:bg-primary-100" :aria-label="t('tax.screens.removeFilter', { label: c.label })" @click="c.remove()"><XMarkIcon class="h-4 w-4" /></button>
            </span>
            <p class="ml-auto text-sm font-medium text-secondary-600" data-testid="tax-files-total">{{ t('tax.files.count', { count: filtered.length }) }}</p>
          </div>

          <p v-if="loadError" class="mt-4 rounded-xl border border-danger-200 bg-danger-50 p-4 text-small text-danger-700" role="alert">{{ t('tax.files.loadError') }}</p>
          <DsEmptyState v-else-if="!loading && filtered.length === 0" class="mt-4" :title="rows.length ? t('tax.files.noMatch') : t('tax.files.empty')">
            <template #icon><FolderIcon class="h-6 w-6" /></template>
          </DsEmptyState>

          <div v-else class="mt-3 overflow-x-auto rounded-lg border border-line">
            <table class="min-w-full text-left text-small">
              <thead class="bg-surface-muted text-caption uppercase tracking-wide text-secondary-500">
                <tr>
                  <th class="px-5 py-3 font-semibold">{{ groupBy === 'post' ? t('tax.files.columns.postOrProperty') : groupBy === 'taxpayer' ? t('tax.files.columns.taxpayerOrProperty') : t('tax.files.property') }}</th>
                  <th v-if="groupBy === 'none'" class="px-5 py-3 font-semibold">{{ t('tax.files.taxpayer') }}</th>
                  <th v-if="groupBy !== 'post'" class="px-5 py-3 font-semibold">{{ t('tax.files.accountingPost') }}</th>
                  <th class="px-5 py-3 font-semibold">{{ t('tax.files.columns.notice') }}</th>
                  <th class="px-5 py-3 font-semibold">{{ t('tax.files.columns.nextStep') }}</th>
                  <th class="px-5 py-3 text-right font-semibold">{{ t('tax.screens.actions') }}</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-line">
                <template v-if="groupBy === 'none'">
                  <FileRow v-for="r in pagedRows" :key="r.dossier_id" :row="r" flat />
                </template>
                <template v-for="g in pagedGroups" v-else :key="g.key">
                  <tr class="bg-white" :data-testid="`tax-files-row-group-${g.key || 'none'}`">
                    <td class="px-5 py-3" :colspan="1">
                      <div class="flex items-center gap-2">
                        <button type="button" class="inline-flex h-7 w-7 flex-none items-center justify-center rounded-md text-secondary-500 hover:bg-secondary-100" :aria-expanded="isOpen(g.key)" :aria-label="isOpen(g.key) ? t('tax.screens.collapse', { name: groupName(g) }) : t('tax.screens.expand', { name: groupName(g) })" @click="toggle(g.key)">
                          <ChevronDownIcon class="h-4 w-4 transition-transform" :class="isOpen(g.key) ? '' : '-rotate-90'" />
                        </button>
                        <span class="min-w-0">
                          <span class="block max-w-[32ch] truncate font-semibold text-ink">{{ groupName(g) }}</span>
                          <span class="block text-caption text-secondary-500">{{ groupSub(g) }}</span>
                        </span>
                      </div>
                    </td>
                    <td v-if="groupBy !== 'post'" class="px-5 py-3" />
                    <td class="px-5 py-3"><DsBadge :tone="g.verified === g.rows.length ? 'success' : 'warning'">{{ t('tax.screens.verifiedOfShort', { verified: g.verified, total: g.rows.length }) }}</DsBadge></td>
                    <td class="px-5 py-3 text-secondary-600">{{ todo(g) ? t('tax.files.toDo', { count: todo(g) }, todo(g)) : '' }}</td>
                    <td class="px-5 py-3 text-right">
                      <DsIconButton v-if="g.ownerId" size="sm" :label="t('tax.screens.openTaxpayer')" @click="openTaxpayer(g.rows[0])"><UserIcon class="h-5 w-5" /></DsIconButton>
                    </td>
                  </tr>
                  <template v-if="isOpen(g.key)">
                    <FileRow v-for="r in g.rows" :key="r.dossier_id" :row="r" />
                  </template>
                </template>
              </tbody>
            </table>
          </div>

          <div v-if="filtered.length > 0" class="mt-3 flex flex-wrap items-center justify-between gap-3 border-t border-secondary-100 pt-3" data-testid="tax-files-pager">
            <p class="text-sm text-secondary-500">{{ rangeText }}</p>
            <div class="flex items-center gap-2">
              <SelectMenu v-model="pageSizeValue" :options="pageSizeOptions" :aria-label="t('tax.screens.pageSize')" class="w-40" />
              <DsIconButton variant="secondary" :label="t('tax.screens.previous')" :disabled="page <= 1" data-testid="tax-files-prev" @click="page--"><ChevronLeftIcon class="h-5 w-5" /></DsIconButton>
              <DsIconButton variant="secondary" :label="t('tax.screens.next')" :disabled="page >= pages" data-testid="tax-files-next" @click="page++"><ChevronRightIcon class="h-5 w-5" /></DsIconButton>
            </div>
          </div>
        </div>
      </DsCard>
    </template>

    <!-- Filters -->
    <DsDrawer v-model="showFilters" :title="t('tax.screens.filters')" :subtitle="t('tax.screens.filtersHelp')" :close-label="t('common.close')" testid="tax-files-filters-drawer">
      <div class="space-y-4">
        <DsField v-slot="{ id }" :label="t('tax.screens.taxpayerType')">
          <SelectMenu :id="id" v-model="draft.type" :options="typeOptions" data-testid="tax-files-filter-type" />
        </DsField>
        <DsField v-slot="{ id }" :label="t('tax.files.accountingPost')">
          <SelectMenu :id="id" v-model="draft.post" :options="postOptions" searchable data-testid="tax-files-filter-post" />
        </DsField>
      </div>
      <template #footer>
        <DsButton variant="ghost" @click="resetFilters">{{ t('tax.screens.reset') }}</DsButton>
        <DsButton data-testid="tax-files-filters-apply" @click="applyFilters">{{ t('tax.screens.apply') }}</DsButton>
      </template>
    </DsDrawer>

    <!-- Create missing files -->
    <DsDialog v-model:open="showMissing" :title="t('tax.files.createMissingTitle')" :subtitle="t('tax.files.createMissingHelp', { year })" :close-label="t('common.close')" testid="tax-files-missing-dialog">
      <dl class="grid grid-cols-3 gap-3">
        <div class="rounded-lg border border-line p-3"><dt class="text-caption text-secondary-500">{{ t('tax.files.eligibleProperties') }}</dt><dd class="text-section-title tabular-nums text-ink">{{ cov.eligible }}</dd></div>
        <div class="rounded-lg border border-line p-3"><dt class="text-caption text-secondary-500">{{ t('tax.files.existingFiles') }}</dt><dd class="text-section-title tabular-nums text-ink">{{ cov.files }}</dd></div>
        <div class="rounded-lg border border-line p-3"><dt class="text-caption text-secondary-500">{{ t('tax.files.filesToCreate') }}</dt><dd class="text-section-title tabular-nums text-ink">{{ missingFiles.length }}</dd></div>
      </dl>
      <div class="mt-4 max-h-64 overflow-y-auto rounded-lg border border-line">
        <table class="min-w-full text-left text-small">
          <thead class="bg-surface-muted text-caption uppercase tracking-wide text-secondary-500">
            <tr><th class="px-4 py-2 font-semibold">{{ t('tax.files.property') }}</th><th class="px-4 py-2 font-semibold">{{ t('tax.files.taxpayer') }}</th></tr>
          </thead>
          <tbody class="divide-y divide-line">
            <tr v-for="m in missingFiles" :key="m.property_id + m.owner.owner_id">
              <td class="px-4 py-2 font-medium text-ink">{{ m.property_name }}<span v-if="m.property_code" class="ml-1 text-caption text-secondary-500">{{ m.property_code }}</span></td>
              <td class="px-4 py-2 text-secondary-700">{{ titledName(m.owner.name, m.owner.salutation, t) }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <p class="mt-3 text-small text-secondary-600">{{ t('tax.files.createMissingNote') }}</p>
      <template #footer>
        <DsButton variant="secondary" @click="showMissing = false">{{ t('common.cancel') }}</DsButton>
        <DsButton :loading="opening" data-testid="tax-files-missing-create" @click="createMissing">
          <template #icon><PlusIcon class="h-5 w-5" /></template>
          {{ t('tax.files.createFiles', { count: missingFiles.length }, missingFiles.length) }}
        </DsButton>
      </template>
    </DsDialog>
  </div>
</template>

<script setup lang="ts">
import { computed, defineComponent, h, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import {
  AdjustmentsHorizontalIcon, ArrowUpTrayIcon, ChevronDownIcon, ChevronLeftIcon, ChevronRightIcon, EyeIcon, FolderIcon,
  PlusIcon, UserIcon, XMarkIcon
} from '@heroicons/vue/24/outline'
import BulkImportWizard from '@/features/import/components/BulkImportWizard.vue'
import { DsAlert, DsBadge, DsButton, DsCard, DsDialog, DsDrawer, DsEmptyState, DsField, DsIconButton, DsInput, DsPageHeader, DsProgressBar, DsTabs } from '@/shared/components/ds'
import SelectMenu, { type SelectMenuOption } from '@/shared/components/ui/SelectMenu.vue'
import propertyTaxApi from '@/services/propertyTaxApi'
import { getTaxRegister } from '@/services/taxRegisterApi'
import { useToast } from '@/composables/useToast'
import { titledName } from '@/utils/partyName'
import { matchesSearch } from '@/utils/searchKey'
import { useTaxPermissions } from '../composables/useTaxPermissions'
import { selectableYears, type FiscalYear } from '../utils/taxFiles'
import { taxFileErrorKey } from '../utils/taxFileErrors'
import type { RegisterRow } from '../utils/taxRegister'
import { NOTICE_TONE, coverageOf, groupRows, noticeStatus, pageOf, type GroupBy, type NoticeStatus, type RowGroup } from '../utils/taxScreens'

const { t, te } = useI18n()
const route = useRoute()
const router = useRouter()
const toast = useToast()
const { canManageTax } = useTaxPermissions()

type Tab = 'all' | NoticeStatus
const TABS: Tab[] = ['all', 'missing', 'to_complete', 'imported', 'confirmed']
const GROUP_KEY = 'maagi.taxFiles.groupBy'
const readGroup = (): GroupBy => {
  try {
    const v = localStorage.getItem(GROUP_KEY)
    return v === 'post' || v === 'none' ? v : 'taxpayer'
  } catch {
    return 'taxpayer'
  }
}

const fiscalYears = ref<FiscalYear[]>([])
const loadingYears = ref(true)
const year = ref<number>(Number(route.query.year) || new Date().getFullYear())
const yearInfo = computed(() => fiscalYears.value.find((f) => f.fiscal_year === year.value))
const yearOptions = computed<SelectMenuOption[]>(() => selectableYears(fiscalYears.value).map((y) => ({ value: String(y), label: String(y) })))
const yearValue = computed({ get: () => String(year.value), set: (v: string) => { year.value = Number(v) } })

const rows = ref<RegisterRow[]>([])
const loading = ref(false)
const loadError = ref(false)
const opening = ref(false)
const showImport = ref(false)
const showFilters = ref(false)
const showMissing = ref(false)
const tab = ref<Tab>(TABS.includes(route.query.tab as Tab) ? (route.query.tab as Tab) : 'all')
const groupBy = ref<GroupBy>(readGroup())
const search = ref('')
const filters = reactive({ type: '', post: '' })
const draft = reactive({ type: '', post: '' })
const page = ref(1)
const pageSize = ref(25)
const closed = ref(new Set<string>())
let seq = 0

const missingFiles = computed(() => yearInfo.value?.missing_files ?? [])
const cov = computed(() => coverageOf(rows.value, yearInfo.value?.eligible_properties, missingFiles.value))
const segments = computed(() => [
  { value: cov.value.verified, tone: 'success' as const, label: t('tax.screens.notice.verified') },
  { value: cov.value.toComplete, tone: 'warning' as const, label: t('tax.screens.notice.to_complete') },
  { value: cov.value.missing, tone: 'neutral' as const, label: t('tax.screens.notice.missing') },
  { value: cov.value.noFile, tone: 'danger' as const, label: t('tax.screens.noFile') }
])
const legend = computed(() => [
  { key: 'verified', dot: 'bg-success-600', text: t('tax.screens.counts.verified', { count: cov.value.verified }, cov.value.verified), tab: 'confirmed' as Tab, value: cov.value.verified },
  { key: 'to_complete', dot: 'bg-warning-500', text: t('tax.screens.counts.toComplete', { count: cov.value.toComplete }, cov.value.toComplete), tab: 'to_complete' as Tab, value: cov.value.toComplete },
  { key: 'missing', dot: 'bg-line-strong', text: t('tax.screens.counts.missing', { count: cov.value.missing }, cov.value.missing), tab: 'missing' as Tab, value: cov.value.missing },
  { key: 'no_file', dot: 'bg-danger-500', text: t('tax.screens.counts.noFile', { count: cov.value.noFile }, cov.value.noFile), tab: undefined, value: cov.value.noFile }
].filter((s) => s.key === 'verified' || s.value !== 0))
const missingNames = computed(() => {
  const names = missingFiles.value.slice(0, 3).map((m) => `${m.property_name} (${titledName(m.owner.name, m.owner.salutation, t)})`)
  return missingFiles.value.length > 3 ? t('tax.files.missingMore', { names: names.join(', '), count: missingFiles.value.length - 3 }) : names.join(', ')
})

const counts = computed(() => {
  const c: Record<Tab, number> = { all: rows.value.length, missing: 0, to_complete: 0, imported: 0, confirmed: 0 }
  for (const r of rows.value) c[noticeStatus(r)]++
  return c
})
const tabs = computed(() => TABS.map((k) => ({ value: k, label: t(`tax.files.tabs.${k}`), count: counts.value[k] })))
const groupOptions = computed<SelectMenuOption[]>(() => (['taxpayer', 'post', 'none'] as GroupBy[]).map((g) => ({ value: g, label: t(`tax.screens.group.${g}`) })))
const typeLabel = (v: string) => (te(`tax.screens.taxpayerTypes.${v}`) ? t(`tax.screens.taxpayerTypes.${v}`) : v)
const typeOptions = computed<SelectMenuOption[]>(() => [
  { value: '', label: t('tax.screens.any') },
  ...[...new Set(rows.value.map((r) => r.taxpayer_type).filter(Boolean))].map((v) => ({ value: v, label: typeLabel(v) }))
])
const postOptions = computed<SelectMenuOption[]>(() => [
  { value: '', label: t('tax.screens.any') },
  { value: '-', label: t('tax.screens.noPost') },
  ...[...new Set(rows.value.map((r) => r.accounting_post).filter(Boolean))].sort().map((v) => ({ value: v, label: v }))
])
const filterCount = computed(() => (filters.type ? 1 : 0) + (filters.post ? 1 : 0))
const chips = computed(() => {
  const out: { key: string; label: string; remove: () => void }[] = []
  if (filters.type) out.push({ key: 'type', label: typeLabel(filters.type), remove: () => { filters.type = '' } })
  if (filters.post) out.push({ key: 'post', label: filters.post === '-' ? t('tax.screens.noPost') : t('tax.screens.postChip', { post: filters.post }), remove: () => { filters.post = '' } })
  return out
})

const searchText = (r: RegisterRow) => [r.owner.name, r.owner.code, r.asset_label, r.asset_authority_reference, r.accounting_post, ...r.properties.flatMap((p) => [p.title, p.code])].join(' ')
const filtered = computed(() =>
  rows.value.filter((r) =>
    (tab.value === 'all' || noticeStatus(r) === tab.value) &&
    (!filters.type || r.taxpayer_type === filters.type) &&
    (!filters.post || (filters.post === '-' ? !r.accounting_post : r.accounting_post === filters.post)) &&
    (!search.value.trim() || matchesSearch(searchText(r), search.value))
  )
)
const groups = computed(() => (groupBy.value === 'none' ? [] : groupRows(filtered.value, groupBy.value)))
const pagedGroupsInfo = computed(() => pageOf(groups.value, page.value, pageSize.value))
const pagedRowsInfo = computed(() => pageOf(filtered.value, page.value, pageSize.value))
const pagedGroups = computed(() => pagedGroupsInfo.value.items)
const pagedRows = computed(() => pagedRowsInfo.value.items)
const pages = computed(() => (groupBy.value === 'none' ? pagedRowsInfo.value.pages : pagedGroupsInfo.value.pages))
const rangeText = computed(() => {
  if (groupBy.value === 'none') return t('tax.screens.range', { from: pagedRowsInfo.value.from, to: pagedRowsInfo.value.to, total: filtered.value.length })
  const i = pagedGroupsInfo.value
  return t(groupBy.value === 'post' ? 'tax.files.rangePosts' : 'tax.files.rangeTaxpayers', { from: i.from, to: i.to, total: groups.value.length, files: filtered.value.length })
})
const pageSizeOptions = [25, 50, 100].map((n) => ({ value: String(n), label: t('tax.screens.perPage', { count: n }) }))
const pageSizeValue = computed({ get: () => String(pageSize.value), set: (v: string) => { pageSize.value = Number(v); page.value = 1 } })

const percent = (v: number) => `${v.toLocaleString(undefined, { maximumFractionDigits: 1 })} %`
const isOpen = (key: string) => !closed.value.has(key)
function toggle(key: string) {
  const s = new Set(closed.value)
  if (s.has(key)) s.delete(key)
  else s.add(key)
  closed.value = s
}
const groupName = (g: RowGroup) => (groupBy.value === 'post' ? g.label || t('tax.screens.noPost') : titledName(g.label, g.salutation, t))
const groupSub = (g: RowGroup) =>
  groupBy.value === 'post'
    ? t('tax.screens.taxpayers', { count: new Set(g.rows.map((r) => r.owner.id)).size }, new Set(g.rows.map((r) => r.owner.id)).size)
    : [g.taxpayerType ? typeLabel(g.taxpayerType) : '', g.rows[0]?.owner.code].filter(Boolean).join(' · ')
const todo = (g: RowGroup) => g.rows.filter((r) => noticeStatus(r) !== 'confirmed').length
const nextStep = (s: NoticeStatus) => (s === 'confirmed' ? '' : t(`tax.files.nextSteps.${s}`))

function openFile(id: string) {
  router.push({ name: 'property-tax-file', params: { id } })
}
function openTaxpayer(r: RegisterRow) {
  router.push({ name: 'owner-tax-summary', params: { ownerCode: r.owner.code || r.owner.id }, query: { year: String(year.value) } })
}

/** One tax file row; flat rows show the taxpayer, grouped rows sit under their group. */
const FileRow = defineComponent({
  props: { row: { type: Object as () => RegisterRow, required: true }, flat: Boolean },
  setup(p) {
    return () => {
      const r = p.row
      const s = noticeStatus(r)
      const label = r.properties[0]?.title || r.asset_label
      const sub = [r.properties[0]?.code, r.article_number].filter(Boolean).join(' · ')
      return h('tr', { class: 'hover:bg-surface-muted', 'data-testid': `tax-file-row-${r.dossier_id}` }, [
        h('td', { class: p.flat ? 'px-5 py-3' : 'py-3 pl-14 pr-5' }, [
          h('span', { class: 'block max-w-[32ch] truncate font-medium text-ink', title: label }, label),
          sub ? h('span', { class: 'block text-caption text-secondary-500' }, sub) : null
        ]),
        p.flat ? h('td', { class: 'px-5 py-3' }, [h('span', { class: 'block max-w-[28ch] truncate text-secondary-700' }, titledName(r.owner.name, r.owner.salutation, t))]) : null,
        groupBy.value !== 'post' ? h('td', { class: 'px-5 py-3 text-secondary-700' }, r.accounting_post || '—') : null,
        h('td', { class: 'px-5 py-3' }, [h(DsBadge, { tone: NOTICE_TONE[s] }, () => t(`tax.screens.notice.${s}`))]),
        h('td', { class: 'px-5 py-3 text-secondary-600' }, nextStep(s) || '—'),
        h('td', { class: 'px-5 py-3 text-right' }, [
          h(DsIconButton, { size: 'sm', label: t('tax.screens.openFile'), 'data-testid': `tax-file-open-${r.dossier_id}`, onClick: () => openFile(r.dossier_id) }, () => h(ChevronRightIcon, { class: 'h-5 w-5' }))
        ])
      ])
    }
  }
})

function applyFilters() {
  Object.assign(filters, draft)
  showFilters.value = false
}
function resetFilters() {
  Object.assign(draft, { type: '', post: '' })
  Object.assign(filters, draft)
  showFilters.value = false
}
watch(showFilters, (open) => { if (open) Object.assign(draft, filters) })

async function loadYears() {
  loadingYears.value = true
  try {
    fiscalYears.value = await propertyTaxApi.listFiscalYears()
  } catch {
    fiscalYears.value = []
  } finally {
    loadingYears.value = false
  }
}

async function loadRows() {
  if (!yearInfo.value) {
    rows.value = []
    return
  }
  const mine = ++seq
  loading.value = true
  loadError.value = false
  try {
    const reg = await getTaxRegister({ fiscal_year: year.value })
    if (mine === seq) rows.value = reg.rows
  } catch {
    if (mine === seq) loadError.value = true
  } finally {
    if (mine === seq) loading.value = false
  }
}

async function openYear() {
  opening.value = true
  try {
    const res = await propertyTaxApi.openFiscalYear(year.value)
    toast.success(res.created ? t('tax.files.opened', { year: year.value, count: res.dossiers_created }) : t('tax.files.refreshed', { count: res.dossiers_created }))
    if (res.skipped.length > 0) toast.warning(t('tax.files.skipped', { count: res.skipped.length }))
    await loadYears()
    await loadRows()
  } catch (err) {
    toast.error(t(taxFileErrorKey(err)))
  } finally {
    opening.value = false
  }
}
async function createMissing() {
  await openYear()
  showMissing.value = false
}
function onImported() {
  showImport.value = false
  void loadYears().then(loadRows)
}

watch([tab, search, groupBy, () => filters.type, () => filters.post], () => { page.value = 1 })
watch(groupBy, (g) => {
  try {
    localStorage.setItem(GROUP_KEY, g)
  } catch {
    /* the preference is a convenience */
  }
})
watch([year, tab], () => {
  router.replace({ query: { ...route.query, year: String(year.value), tab: tab.value === 'all' ? undefined : tab.value } })
})
watch(year, () => void loadRows())

onMounted(async () => {
  await loadYears()
  if (!route.query.year && !yearInfo.value && fiscalYears.value.length > 0) {
    year.value = fiscalYears.value[0].fiscal_year
    return
  }
  await loadRows()
})
</script>
