<!--
  PropertyDeclarationsView — the property declarations the agency prepares and files for its owners (property tax
  redesign P1.3), one per parcel and fiscal year on the tax files. Clickable summaries come first (the work in
  progress by step, then the late ones), then the campaigns per declaration category, then the declarations in a
  compact table: two lines per row, the currency stated once in the header, "—" for what is not known yet. The old
  yearly records stay reachable from a link until they are retired.
-->
<template>
  <div class="mx-auto w-full min-w-0 max-w-[1600px] space-y-6 px-4 py-6 sm:px-6 lg:px-8" data-testid="property-declarations">
    <DsPageHeader :title="t('tax.declarations.title', { year })" :subtitle="t('tax.declarations.subtitle')">
      <template #actions>
        <router-link
          :to="{ name: 'property-tax-declaration-records' }"
          class="rounded-lg px-2 py-2 text-small font-medium text-primary-700 hover:bg-primary-50 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
          data-testid="property-declarations-old-records"
        >
          {{ t('tax.declarations.oldRecords') }}
        </router-link>
        <SelectMenu
          :model-value="String(year)"
          :options="yearOptions"
          :aria-label="t('tax.files.fiscalYear')"
          class="w-32"
          data-testid="property-declarations-year"
          @update:model-value="(v: string) => (year = Number(v))"
        />
      </template>
    </DsPageHeader>

    <div v-if="loadError" class="rounded-xl border border-danger-200 bg-danger-50 p-4 text-small text-danger-700" role="alert">{{ t('tax.declarations.loadError') }}</div>

    <DsCard v-else-if="!yearOpen && !loading" data-testid="property-declarations-not-open">
      <DsEmptyState :title="t('tax.files.notOpenTitle', { year })" :description="t('tax.declarations.notOpen')">
        <template #icon><DocumentTextIcon class="h-6 w-6" /></template>
        <template #actions>
          <DsButton variant="secondary" @click="router.push({ name: 'property-tax-files', query: { year } })">{{ t('tax.files.title') }}</DsButton>
        </template>
      </DsEmptyState>
    </DsCard>

    <template v-else>
      <!-- Clickable summaries: the work by step, then the late ones -->
      <div class="-mx-1 flex gap-3 overflow-x-auto px-1 pb-1 sm:mx-0 sm:grid sm:grid-cols-[repeat(auto-fit,minmax(9.5rem,1fr))] sm:overflow-visible sm:px-0 sm:pb-0" data-testid="property-declarations-summary">
        <DsKpiTile
          v-for="v in tiles"
          :key="v.key"
          interactive
          compact="mobile"
          :selected="view === v.key"
          :label="t(`tax.declarations.views.${v.key}`)"
          :value="list ? viewCount(v, list) : '–'"
          :hint="v.deadline ? t(`tax.declarations.viewHints.${v.key}`) : undefined"
          :data-testid="`property-declarations-view-${v.key}`"
          @select="view = v.key"
        />
      </div>

      <!-- Campaigns per declaration category -->
      <DsCard v-if="campaigns" :title="t('tax.declarations.campaigns.title')" :subtitle="t('tax.declarations.campaigns.help')" padding="none" data-testid="property-declarations-campaigns">
        <label v-if="canManage" class="flex items-start gap-2 border-b border-line px-5 py-3 text-small text-secondary-700">
          <input v-model="campaignApproval" type="checkbox" class="mt-0.5 h-5 w-5 flex-none rounded border-line-strong text-primary-600 focus:ring-primary-500" data-testid="property-declarations-campaign-approval" />
          {{ t('tax.declarations.campaigns.ownerApproval') }}
        </label>
        <ul class="divide-y divide-line">
          <li v-for="c in campaigns.categories" :key="c.code" class="flex flex-wrap items-center justify-between gap-3 px-5 py-3" :data-testid="`property-declarations-campaign-${c.code}`">
            <div class="min-w-0">
              <p class="text-body font-medium text-ink">{{ categoryLabel(c.code) }}</p>
              <p class="text-caption font-normal text-secondary-500">
                <template v-if="c.statutory_due_date">
                  {{ c.window_start && c.window_start !== c.statutory_due_date
                    ? t('tax.declarations.campaigns.window', { start: formatCalendarDate(c.window_start), end: formatCalendarDate(c.statutory_due_date) })
                    : t('tax.declarations.campaigns.deadline', { date: formatCalendarDate(c.statutory_due_date) }) }}
                  ·
                </template>
                {{ c.annual_required ? t('tax.declarations.campaigns.everyYear') : t('tax.declarations.campaigns.whenChanged') }}
              </p>
            </div>
            <div class="flex items-center gap-3">
              <span class="text-small tabular-nums text-secondary-700" :data-testid="`property-declarations-campaign-${c.code}-count`">
                {{ t('tax.declarations.campaigns.started', { started: c.with_declaration, files: c.tax_files }) }}
              </span>
              <DsButton
                v-if="canManage && remaining(c) > 0"
                size="sm"
                variant="secondary"
                :loading="starting === c.code"
                :data-testid="`property-declarations-start-${c.code}`"
                @click="start(c.code)"
              >
                {{ t('tax.declarations.campaigns.start', { count: remaining(c) }, remaining(c)) }}
              </DsButton>
            </div>
          </li>
        </ul>
        <template v-if="campaigns.unclassified" #footer>
          <p class="text-small text-warning-700" data-testid="property-declarations-unclassified">
            {{ t('tax.declarations.campaigns.unclassified', { count: campaigns.unclassified }, campaigns.unclassified) }}
            <router-link :to="{ name: 'property-tax-accounts' }" class="font-medium underline">{{ t('tax.declarations.campaigns.toTaxpayers') }}</router-link>
          </p>
        </template>
      </DsCard>

      <!-- The declarations -->
      <DsCard padding="none" class="min-w-0" data-testid="property-declarations-list">
        <div class="flex flex-wrap items-center gap-2 border-b border-line p-3 sm:p-4">
          <DsInput
            v-model="search"
            type="search"
            size="sm"
            class="!w-72 max-w-full"
            :placeholder="t('tax.declarations.searchPlaceholder')"
            :aria-label="t('tax.declarations.searchPlaceholder')"
            data-testid="property-declarations-search"
          />
          <SelectMenu v-model="kind" :options="kindOptions" :aria-label="t('tax.declarations.kindFilter')" class="w-48" data-testid="property-declarations-kind" />
          <div class="ml-auto flex flex-wrap items-center gap-1 text-small">
            <span class="text-secondary-500">{{ t('tax.declarations.closedViews') }}</span>
            <button
              v-for="v in closedViews"
              :key="v.key"
              type="button"
              class="rounded-lg px-2 py-1 font-medium focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
              :class="view === v.key ? 'bg-surface-selected text-primary-700' : 'text-secondary-700 hover:bg-surface-muted'"
              :aria-pressed="view === v.key"
              :data-testid="`property-declarations-view-${v.key}`"
              @click="view = v.key"
            >
              {{ t(`tax.declarations.views.${v.key}`) }} <span class="tabular-nums text-secondary-500">{{ viewCount(v, list) }}</span>
            </button>
          </div>
        </div>

        <div v-if="loading" class="space-y-2 p-4" aria-hidden="true">
          <div v-for="n in 5" :key="n" class="h-10 animate-pulse rounded-lg bg-surface-muted" />
        </div>
        <DsEmptyState
          v-else-if="!list?.declarations.length"
          :title="t('tax.declarations.emptyTitle')"
          :description="view === 'open' && !search && !kind ? t('tax.declarations.empty') : t('tax.declarations.emptyView')"
          data-testid="property-declarations-empty"
        >
          <template #icon><DocumentTextIcon class="h-6 w-6" /></template>
        </DsEmptyState>
        <div v-else class="overflow-x-auto">
          <table class="w-full text-small">
            <thead class="bg-surface-muted text-left text-caption uppercase tracking-wide text-secondary-500">
              <tr>
                <th scope="col" class="px-4 py-3">{{ t('tax.declarations.columns.taxpayer') }}</th>
                <th scope="col" class="px-4 py-3">{{ t('tax.declarations.columns.declaration') }}</th>
                <th scope="col" class="px-4 py-3">{{ t('tax.declarations.columns.status') }}</th>
                <th scope="col" class="px-4 py-3">{{ t('tax.declarations.columns.deadline') }}</th>
                <th scope="col" class="px-4 py-3 text-right">{{ t('tax.declarations.columns.feeIn', { currency: currencySymbol(currency) }) }}</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="d in list.declarations"
                :key="d.id"
                class="cursor-pointer border-t border-line align-top transition-colors hover:bg-surface-muted"
                :data-testid="`property-declaration-row-${d.id}`"
                @click="open(d.id)"
              >
                <td class="max-w-[22rem] px-4 py-3">
                  <router-link
                    :to="{ name: 'property-tax-property-declaration', params: { id: d.id } }"
                    class="block truncate font-medium text-ink hover:text-primary-700"
                    :title="titledName(d.owner.name, d.owner.salutation, t)"
                    @click.stop
                  >
                    {{ titledName(d.owner.name, d.owner.salutation, t) }}
                  </router-link>
                  <span class="block truncate text-caption font-normal text-secondary-500" :title="parcelOf(d)">{{ parcelOf(d) }}</span>
                </td>
                <td class="whitespace-nowrap px-4 py-3">
                  <span class="block text-ink">{{ capitalize(t(`tax.declarations.kind.${d.kind}`)) }}</span>
                  <span class="block text-caption font-normal text-secondary-500">
                    {{ categoryLabel(d.declaration_category) }}<template v-if="d.requires_owner_approval"> · {{ t('tax.declarations.ownerApproves') }}</template>
                  </span>
                </td>
                <td class="whitespace-nowrap px-4 py-3"><DsBadge :tone="statusTone(d.status)" size="sm">{{ t(`tax.declarations.status.${d.status}`) }}</DsBadge></td>
                <td class="whitespace-nowrap px-4 py-3">
                  <span v-if="d.statutory_due_date" class="block tabular-nums" :class="d.deadline_state === 'legally_overdue' ? 'font-medium text-danger-700' : 'text-ink'">
                    {{ formatCalendarDate(d.statutory_due_date) }}
                  </span>
                  <span v-else class="block text-secondary-500">{{ t('tax.declarations.noStatutory') }}</span>
                  <span
                    v-if="d.next_target"
                    class="block text-caption font-normal tabular-nums"
                    :class="d.deadline_state === 'past_internal_target' ? 'text-warning-700' : 'text-secondary-500'"
                  >
                    {{ t('tax.declarations.agencyTarget', { date: formatCalendarDate(d.next_target) }) }}
                  </span>
                </td>
                <td class="whitespace-nowrap px-4 py-3 text-right tabular-nums text-ink">
                  <span v-if="d.form_prepared_at">{{ formatAmount(fromMinorUnits(d.fee.total, d.currency || currency), d.currency || currency) }}</span>
                  <span v-else class="text-secondary-400" :title="t('tax.declarations.fee.notYet')">—</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <p v-if="!loading && list?.declarations.length" class="border-t border-line px-4 py-3 text-small text-secondary-500" data-testid="property-declarations-count">
          {{ t('tax.declarations.count', { count: list.declarations.length }, list.declarations.length) }}
        </p>
      </DsCard>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { DocumentTextIcon } from '@heroicons/vue/24/outline'
import { DsBadge, DsButton, DsCard, DsEmptyState, DsInput, DsKpiTile, DsPageHeader } from '@/shared/components/ds'
import SelectMenu, { type SelectMenuOption } from '@/shared/components/ui/SelectMenu.vue'
import propertyTaxApi from '@/services/propertyTaxApi'
import { listCampaigns, listDeclarations, startCampaign, type Campaigns, type Declaration, type DeclarationList } from '@/services/propertyDeclarationApi'
import { useToast } from '@/composables/useToast'
import { confirmDialog } from '@/composables/useConfirmDialog'
import { currencySymbol, formatAmount, fromMinorUnits, getDefaultCurrency } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { titledName } from '@/utils/partyName'
import { useTaxPermissions } from '../composables/useTaxPermissions'
import { selectableYears, type FiscalYear } from '../utils/taxFiles'
import { VIEWS, capitalize, defaultDeclarationYear, remaining, statusTone, viewCount, viewQuery, type DeclarationView } from '../utils/declarations'

const { t, te } = useI18n()
const route = useRoute()
const router = useRouter()
const toast = useToast()
const { canManageTax: canManage } = useTaxPermissions()

const KINDS = ['annual', 'initial', 'supplementary'] as const
const CLOSED: DeclarationView['key'][] = ['done', 'cancelled']

const opened = ref<FiscalYear[]>([])
const year = ref(Number(route.query.year) || new Date().getFullYear())
const view = ref<DeclarationView['key']>(VIEWS.find((v) => v.key === route.query.view)?.key ?? 'open')
const kind = ref('')
const search = ref('')
const list = ref<DeclarationList | null>(null)
const campaigns = ref<Campaigns | null>(null)
const campaignApproval = ref(false)
const loading = ref(true)
const loadError = ref(false)
const starting = ref('')

const yearOptions = computed<SelectMenuOption[]>(() => selectableYears(opened.value).map((y) => ({ value: String(y), label: String(y) })))
const kindOptions = computed<SelectMenuOption[]>(() => [
  { value: '', label: t('tax.declarations.allKinds') },
  ...KINDS.map((k) => ({ value: k, label: capitalize(t(`tax.declarations.kind.${k}`)) }))
])
const yearOpen = computed(() => opened.value.some((f) => f.fiscal_year === year.value))
const currentView = computed(() => VIEWS.find((v) => v.key === view.value) ?? VIEWS[0])
/** The tiles: the steps always (the owner's step when it is used), the late ones when there are any. */
const tiles = computed(() =>
  VIEWS.filter((v) => {
    if (CLOSED.includes(v.key)) return false
    if (v.key === 'owner' || v.deadline) return viewCount(v, list.value) > 0 || view.value === v.key
    return true
  })
)
const closedViews = computed(() => VIEWS.filter((v) => CLOSED.includes(v.key)))
const currency = computed(() => list.value?.declarations[0]?.currency || getDefaultCurrency())

const categoryLabel = (code: string) => (code && te(`tax.declarations.categories.${code}`) ? t(`tax.declarations.categories.${code}`) : t('tax.declarations.categories.unclassified'))
const parcelOf = (d: Declaration) => [d.asset_label, d.asset_authority_reference].filter(Boolean).join(' · ')

async function loadList(): Promise<void> {
  list.value = await listDeclarations({ fiscal_year: year.value, kind: kind.value, search: search.value, ...viewQuery(currentView.value) })
}

async function load(): Promise<void> {
  loading.value = true
  loadError.value = false
  try {
    if (!yearOpen.value) {
      list.value = null
      campaigns.value = null
      return
    }
    const [c] = await Promise.all([listCampaigns(year.value), loadList()])
    campaigns.value = c
  } catch {
    loadError.value = true
  } finally {
    loading.value = false
  }
}

async function start(code: string): Promise<void> {
  const c = campaigns.value?.categories.find((x) => x.code === code)
  if (!c) return
  const ok = await confirmDialog({
    title: t('tax.declarations.campaigns.confirmTitle'),
    message: t('tax.declarations.campaigns.confirm', { count: remaining(c), category: categoryLabel(code), year: year.value }, remaining(c)),
    confirmLabel: t('tax.declarations.campaigns.confirmButton')
  })
  if (!ok) return
  starting.value = code
  try {
    const res = await startCampaign({ fiscal_year: year.value, declaration_category: code, requires_owner_approval: campaignApproval.value })
    toast.success(t('tax.declarations.campaigns.created', { count: res.created }, res.created))
    await load()
  } catch {
    toast.error(t('tax.declarations.actionError'))
  } finally {
    starting.value = ''
  }
}

function open(id: string): void {
  void router.push({ name: 'property-tax-property-declaration', params: { id } })
}

let timer: ReturnType<typeof setTimeout> | undefined
watch(search, () => {
  clearTimeout(timer)
  timer = setTimeout(() => void loadList().catch(() => (loadError.value = true)), 300)
})
watch([view, kind], () => {
  void router.replace({ query: { ...route.query, view: view.value === 'open' ? undefined : view.value } })
  void loadList().catch(() => (loadError.value = true))
})
watch(year, () => {
  void router.replace({ query: { ...route.query, year: String(year.value) } })
  void load()
})

onMounted(async () => {
  try {
    opened.value = await propertyTaxApi.listFiscalYears()
  } catch {
    opened.value = []
  }
  const y = route.query.year ? year.value : defaultDeclarationYear(opened.value.map((f) => f.fiscal_year))
  if (y !== year.value) year.value = y
  else await load()
})
</script>
