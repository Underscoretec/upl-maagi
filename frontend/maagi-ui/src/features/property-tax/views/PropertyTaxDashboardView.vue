<!--
  PropertyTaxDashboardView — the tax overview, read from the tax files (property tax redesign, screens on the design
  system). Two light tiles: the portfolio (taxpayers, eligible properties, tax files) and the notice coverage with
  the year's overdue total, the one amount shown here (every other amount lives in the register). Then what is
  coming up (instalment dates from the files, declaration deadlines from the country rules) and the work list.
-->
<template>
  <div class="mx-auto w-full min-w-0 max-w-[1600px] space-y-4 px-4 py-6 sm:px-6 lg:px-8" data-testid="tax-overview">
    <DsPageHeader :title="t('tax.overview.title', { year })" :subtitle="t('tax.overview.subtitle')">
      <template #actions>
        <SelectMenu v-model="yearValue" :options="yearOptions" :aria-label="t('tax.files.fiscalYear')" class="w-28" data-testid="tax-overview-year" />
        <DsButton v-if="register && register.totals.overdue_amount > 0" data-testid="tax-overview-review-overdue" @click="openRegister({ flag: 'overdue' })">
          <template #icon><ExclamationTriangleIcon class="h-5 w-5" /></template>
          {{ t('tax.overview.reviewOverdue') }}
        </DsButton>
      </template>
    </DsPageHeader>

    <p v-if="loadError" class="rounded-xl border border-danger-200 bg-danger-50 p-4 text-small text-danger-700" role="alert">{{ t('tax.overview.loadError') }}</p>
    <div v-else-if="loading" class="grid gap-4 md:grid-cols-2" aria-busy="true">
      <div v-for="i in 2" :key="i" class="h-28 animate-pulse rounded-xl border border-line bg-white" />
    </div>

    <DsCard v-else-if="!yearOpen" data-testid="tax-overview-not-open">
      <DsEmptyState :title="t('tax.files.notOpenTitle', { year })" :description="t('tax.overview.notOpen')">
        <template #icon><FolderIcon class="h-6 w-6" /></template>
        <template #actions>
          <DsButton variant="secondary" @click="router.push({ name: 'property-tax-files', query: { year } })">{{ t('tax.files.title') }}</DsButton>
        </template>
      </DsEmptyState>
    </DsCard>

    <template v-else-if="register && cov">
      <!-- Two light tiles -->
      <div class="grid gap-4 md:grid-cols-2" data-testid="tax-overview-totals">
        <DsCard>
          <p class="text-card-title text-ink">{{ t('tax.overview.portfolio') }}</p>
          <p class="mt-2 text-body tabular-nums text-secondary-500" data-testid="tax-overview-portfolio">
            {{ t('tax.screens.taxpayers', { count: cov.taxpayers }, cov.taxpayers) }}<span class="mx-2" aria-hidden="true">·</span>{{ t('tax.screens.eligible', { count: cov.eligible }, cov.eligible) }}<span class="mx-2" aria-hidden="true">·</span>{{ t('tax.screens.files', { count: cov.files }, cov.files) }}
          </p>
        </DsCard>
        <DsCard>
          <div class="flex flex-wrap items-baseline gap-x-12 gap-y-2">
            <button type="button" class="text-card-title tabular-nums text-success-700 hover:underline" data-testid="tax-overview-verified" @click="router.push({ name: 'property-tax-files', query: { year } })">
              {{ t('tax.screens.verifiedOf', { verified: cov.verified, base: cov.base }) }}
            </button>
            <button
              type="button"
              class="text-card-title tabular-nums hover:underline"
              :class="register.totals.overdue_amount > 0 ? 'text-danger-700' : 'text-secondary-500'"
              data-testid="tax-overview-total-overdue"
              @click="openRegister({ flag: 'overdue' })"
            >{{ t('tax.overview.overdueAmount', { amount: money(register.totals.overdue_amount) }) }}</button>
          </div>
          <DsProgressBar class="mt-3 max-w-xs" :segments="segments" :total="cov.base" :label="segmentsLabel" />
          <p class="mt-3 text-body tabular-nums text-secondary-500">{{ coverageLine }}</p>
        </DsCard>
      </div>

      <!-- Coming up -->
      <DsCard v-if="upcoming.length" :title="t('tax.overview.comingUp')" :subtitle="t('tax.overview.comingUpHelp')" padding="none" data-testid="tax-overview-upcoming">
        <ul class="grid divide-y divide-line sm:grid-cols-2 sm:divide-y-0 lg:grid-cols-4">
          <li v-for="u in upcoming" :key="u.kind + u.date" class="flex items-start justify-between gap-3 px-5 py-4 sm:border-l sm:border-line sm:first:border-l-0">
            <div class="min-w-0">
              <p class="text-caption uppercase tracking-wide text-secondary-500">{{ formatCalendarDate(u.date) }} · {{ t('tax.overview.inDays', { count: daysTo(u.date) }, daysTo(u.date)) }}</p>
              <p class="mt-0.5 text-body font-semibold text-ink">{{ u.kind === 'instalments' ? t('tax.overview.instalmentsDue') : t('tax.overview.declarationsDue', { category: categoryLabel(u.category) }) }}</p>
              <p class="text-small tabular-nums text-secondary-600">{{ t('tax.screens.files', { count: u.count }, u.count) }}</p>
            </div>
            <DsIconButton
              size="sm"
              :label="u.kind === 'instalments' ? t('tax.screens.openRegister') : t('tax.screens.openDeclarations')"
              @click="u.kind === 'instalments' ? openRegister({}) : router.push({ name: 'property-tax-declarations' })"
            ><ChevronRightIcon class="h-5 w-5" /></DsIconButton>
          </li>
        </ul>
      </DsCard>

      <!-- Work list -->
      <DsCard padding="none" data-testid="tax-overview-attention">
        <div class="flex flex-wrap items-center justify-between gap-3 border-b border-line px-5 py-4">
          <h2 class="text-card-title text-ink">{{ t('tax.overview.needsAttention') }} <span class="ml-1 rounded-full bg-secondary-100 px-2 text-caption tabular-nums text-secondary-600">{{ items.length }}</span></h2>
        </div>
        <div class="p-3 sm:p-4">
          <div class="flex flex-wrap items-center gap-3">
            <div class="min-w-0 flex-1 basis-56">
              <DsInput v-model="search" type="search" :placeholder="t('tax.overview.searchWork')" :aria-label="t('tax.overview.searchWork')" data-testid="tax-overview-search" />
            </div>
            <SelectMenu v-model="kind" :options="kindOptions" :aria-label="t('tax.overview.workType')" class="w-64" data-testid="tax-overview-kind" />
          </div>
          <DsEmptyState v-if="!shown.length" class="mt-4" :title="items.length ? t('tax.files.noMatch') : t('tax.overview.allDone')">
            <template #icon><CheckCircleIcon class="h-6 w-6" /></template>
          </DsEmptyState>
          <div v-else class="mt-3 overflow-x-auto rounded-lg border border-line">
            <table class="min-w-full text-left text-small">
              <thead class="bg-surface-muted text-caption uppercase tracking-wide text-secondary-500">
                <tr>
                  <th class="px-5 py-3 font-semibold">{{ t('tax.overview.columns.item') }}</th>
                  <th class="px-5 py-3 font-semibold">{{ t('tax.overview.columns.scope') }}</th>
                  <th class="px-5 py-3 font-semibold">{{ t('tax.overview.columns.priority') }}</th>
                  <th class="px-5 py-3 text-right font-semibold">{{ t('tax.screens.actions') }}</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-line">
                <tr v-for="w in paged.items" :key="w.id" class="hover:bg-surface-muted" :data-testid="`tax-overview-item-${w.id}`">
                  <td class="px-5 py-3">
                    <span class="block font-medium text-ink">{{ workLabel(w) }}</span>
                    <span v-if="w.date" class="block text-caption text-secondary-500">{{ t('tax.overview.dueOn', { date: formatCalendarDate(w.date) }) }}</span>
                  </td>
                  <td class="px-5 py-3">
                    <span class="block max-w-[28ch] truncate font-medium text-ink">{{ w.scope }}</span>
                    <span class="block max-w-[32ch] truncate text-caption text-secondary-500">{{ titledName(w.ownerName, w.salutation, t) }}</span>
                  </td>
                  <td class="px-5 py-3"><DsBadge :tone="w.priority === 'high' ? 'danger' : 'neutral'" dot>{{ t(`tax.overview.priority.${w.priority}`) }}</DsBadge></td>
                  <td class="px-5 py-3 text-right">
                    <DsIconButton size="sm" :label="openLabel(w)" :data-testid="`tax-overview-open-${w.id}`" @click="openItem(w)"><ChevronRightIcon class="h-5 w-5" /></DsIconButton>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <div v-if="shown.length > pageSize" class="mt-3 flex flex-wrap items-center justify-between gap-3 border-t border-secondary-100 pt-3">
            <p class="text-sm text-secondary-500">{{ t('tax.screens.range', { from: paged.from, to: paged.to, total: shown.length }) }}</p>
            <div class="flex items-center gap-2">
              <DsIconButton variant="secondary" :label="t('tax.screens.previous')" :disabled="page <= 1" @click="page--"><ChevronLeftIcon class="h-5 w-5" /></DsIconButton>
              <DsIconButton variant="secondary" :label="t('tax.screens.next')" :disabled="page >= paged.pages" @click="page++"><ChevronRightIcon class="h-5 w-5" /></DsIconButton>
            </div>
          </div>
          <p class="mt-3 text-caption text-secondary-500">{{ t('tax.overview.workFoot', { date: formatCalendarDate(todayIso) }) }}</p>
        </div>
      </DsCard>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { CheckCircleIcon, ChevronLeftIcon, ChevronRightIcon, ExclamationTriangleIcon, FolderIcon } from '@heroicons/vue/24/outline'
import { DsBadge, DsButton, DsCard, DsEmptyState, DsIconButton, DsInput, DsPageHeader, DsProgressBar } from '@/shared/components/ds'
import SelectMenu, { type SelectMenuOption } from '@/shared/components/ui/SelectMenu.vue'
import propertyTaxApi from '@/services/propertyTaxApi'
import { getTaxRegister } from '@/services/taxRegisterApi'
import { listCampaigns, listDeclarations, type CampaignCategory, type Declaration } from '@/services/propertyDeclarationApi'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { titledName } from '@/utils/partyName'
import { matchesSearch } from '@/utils/searchKey'
import { selectableYears, type FiscalYear } from '../utils/taxFiles'
import type { Register } from '../utils/taxRegister'
import { defaultYear } from '../utils/taxOverview'
import { comingUp, coverageOf, pageOf, workItems, type WorkItem, type WorkKind } from '../utils/taxScreens'

const { t, te } = useI18n()
const router = useRouter()

const opened = ref<FiscalYear[]>([])
const year = ref(new Date().getFullYear())
const register = ref<Register | null>(null)
const declarations = ref<Declaration[]>([])
const campaigns = ref<CampaignCategory[]>([])
const loading = ref(true)
const loadError = ref(false)
const search = ref('')
const kind = ref('')
const page = ref(1)
const pageSize = 25
const todayIso = new Date().toISOString().slice(0, 10)

const yearInfo = computed(() => opened.value.find((f) => f.fiscal_year === year.value))
const yearOpen = computed(() => !!yearInfo.value)
const yearOptions = computed<SelectMenuOption[]>(() => selectableYears(opened.value).map((y) => ({ value: String(y), label: String(y) })))
const yearValue = computed({ get: () => String(year.value), set: (v: string) => { year.value = Number(v) } })

const cov = computed(() => (register.value ? coverageOf(register.value.rows, yearInfo.value?.eligible_properties, yearInfo.value?.missing_files) : null))
const segments = computed(() => {
  const c = cov.value
  if (!c) return []
  return [
    { value: c.verified, tone: 'success' as const, label: t('tax.screens.notice.verified') },
    { value: c.toComplete, tone: 'warning' as const, label: t('tax.screens.notice.to_complete') },
    { value: c.missing, tone: 'neutral' as const, label: t('tax.screens.notice.missing') },
    { value: c.noFile, tone: 'danger' as const, label: t('tax.screens.noFile') }
  ]
})
const segmentsLabel = computed(() => segments.value.map((s) => `${s.value} ${s.label}`).join(', '))
const coverageLine = computed(() => {
  const c = cov.value
  if (!c) return ''
  const parts = [
    c.toComplete && t('tax.screens.counts.toComplete', { count: c.toComplete }, c.toComplete),
    c.missing && t('tax.screens.counts.missing', { count: c.missing }, c.missing),
    c.noFile && t('tax.screens.counts.noFile', { count: c.noFile }, c.noFile),
    c.noPost && t('tax.screens.counts.noPost', { count: c.noPost }, c.noPost)
  ].filter(Boolean)
  return parts.length ? parts.join(' · ') : t('tax.screens.counts.allVerified')
})

const upcoming = computed(() => (register.value ? comingUp(register.value.rows, campaigns.value, todayIso) : []))
const items = computed(() => (register.value ? workItems(register.value.rows, yearInfo.value?.missing_files ?? [], declarations.value) : []))
const KINDS: WorkKind[] = ['overdue_instalment', 'no_file', 'no_notice', 'lines_to_complete', 'no_post', 'declaration']
const kindOptions = computed<SelectMenuOption[]>(() => [
  { value: '', label: t('tax.overview.allWork') },
  ...KINDS.map((k) => ({ value: k, label: t(`tax.overview.work.${k}`) }))
])
const shown = computed(() => items.value.filter((w) => (!kind.value || w.kind === kind.value) && (!search.value.trim() || matchesSearch(`${w.scope} ${w.ownerName} ${workLabel(w)}`, search.value))))
const paged = computed(() => pageOf(shown.value, page.value, pageSize))
watch([search, kind], () => { page.value = 1 })

const money = (minor: number) => {
  const c = register.value?.currency || 'XOF'
  return formatMoney(fromMinorUnits(minor, c), c)
}
const daysTo = (d: string) => Math.max(0, Math.round((new Date(d + 'T00:00:00Z').getTime() - new Date(todayIso + 'T00:00:00Z').getTime()) / 86_400_000))
const categoryLabel = (code?: string) => (code && te(`tax.declarations.categories.${code}`) ? t(`tax.declarations.categories.${code}`) : t('tax.declarations.categories.unclassified'))
const workLabel = (w: WorkItem) =>
  w.kind === 'declaration' && w.declarationStatus ? `${t('tax.overview.work.declaration')} · ${t(`tax.declarations.status.${w.declarationStatus}`)}` : t(`tax.overview.work.${w.kind}`)
const openLabel = (w: WorkItem) =>
  w.kind === 'declaration' ? t('tax.screens.openDeclaration') : w.kind === 'overdue_instalment' ? t('tax.screens.openRegister') : w.kind === 'no_file' ? t('tax.screens.openFiles') : t('tax.screens.openFile')

function openRegister(query: Record<string, string>) {
  router.push({ name: 'property-tax-register', query: { year: String(year.value), ...query } })
}
function openItem(w: WorkItem) {
  if (w.kind === 'declaration' && w.declarationId) router.push({ name: 'property-tax-property-declaration', params: { id: w.declarationId } })
  else if (w.kind === 'overdue_instalment') openRegister({ flag: 'overdue' })
  else if (w.kind === 'no_file') router.push({ name: 'property-tax-files', query: { year: String(year.value) } })
  else if (w.dossierId) router.push({ name: 'property-tax-file', params: { id: w.dossierId } })
}

async function load(): Promise<void> {
  loading.value = true
  loadError.value = false
  try {
    if (!yearOpen.value) {
      register.value = null
      return
    }
    // Declarations of a tax year are filed from the autumn before: this year's and next year's both matter.
    const [reg, d1, d2, camp] = await Promise.all([
      getTaxRegister({ fiscal_year: year.value }),
      listDeclarations({ fiscal_year: year.value }).catch(() => null),
      listDeclarations({ fiscal_year: year.value + 1 }).catch(() => null),
      listCampaigns(year.value + 1).catch(() => null)
    ])
    register.value = reg
    declarations.value = [...(d1?.declarations ?? []), ...(d2?.declarations ?? [])]
    campaigns.value = camp?.categories ?? []
  } catch {
    loadError.value = true
  } finally {
    loading.value = false
  }
}

watch(year, () => void load())
onMounted(async () => {
  try {
    opened.value = await propertyTaxApi.listFiscalYears()
  } catch {
    opened.value = []
  }
  const y = defaultYear(opened.value.map((f) => f.fiscal_year))
  if (y !== year.value) year.value = y
  else await load()
})
</script>
