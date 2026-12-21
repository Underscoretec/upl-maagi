<template>
  <div class="p-6 space-y-6" data-testid="tax-files">
    <!-- Header -->
    <div class="flex flex-wrap items-start justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold text-gray-900">{{ t('tax.files.title') }}</h1>
        <p class="mt-1 text-sm text-gray-500">{{ t('tax.files.subtitle') }}</p>
      </div>
      <div class="flex items-center gap-3">
        <label for="tax-files-year" class="sr-only">{{ t('tax.files.fiscalYear') }}</label>
        <select
          id="tax-files-year"
          v-model.number="year"
          class="rounded-md border-gray-300 text-sm shadow-sm focus:border-blue-500 focus:ring-blue-500"
          data-testid="tax-files-year"
        >
          <option v-for="y in years" :key="y" :value="y">{{ y }}</option>
        </select>
        <button
          v-if="canManageTax && yearInfo"
          type="button"
          class="inline-flex items-center gap-2 rounded-md border border-gray-300 bg-white px-3 py-2 text-sm font-medium text-gray-700 shadow-sm hover:bg-gray-50 disabled:opacity-50"
          :disabled="opening"
          data-testid="tax-files-refresh-year"
          @click="openYear"
        >
          <ArrowPathIcon class="h-4 w-4" />
          {{ t('tax.files.addMissing') }}
        </button>
      </div>
    </div>

    <!-- Year not open -->
    <div
      v-if="!loadingYears && !yearInfo"
      class="rounded-lg border border-dashed border-gray-300 bg-white p-8 text-center"
      data-testid="tax-files-year-closed"
    >
      <h2 class="text-lg font-medium text-gray-900">{{ t('tax.files.notOpenTitle', { year }) }}</h2>
      <p class="mx-auto mt-2 max-w-xl text-sm text-gray-600">{{ t('tax.files.notOpenHelp') }}</p>
      <button
        v-if="canManageTax"
        type="button"
        class="mt-4 inline-flex items-center gap-2 rounded-md bg-blue-600 px-4 py-2 text-sm font-medium text-white shadow-sm hover:bg-blue-700 disabled:opacity-50"
        :disabled="opening"
        data-testid="tax-files-open-year"
        @click="openYear"
      >
        {{ opening ? t('tax.files.opening') : t('tax.files.openYear', { year }) }}
      </button>
    </div>

    <template v-else-if="yearInfo">
      <p
        v-if="yearInfo.unverified_rates"
        class="rounded-md border border-amber-200 bg-amber-50 p-3 text-sm text-amber-800"
      >
        {{ t('tax.files.unverifiedNote') }}
      </p>

      <div class="rounded-lg bg-white shadow" :class="{ 'opacity-60': loading }" :aria-busy="loading">
        <div class="flex flex-wrap items-center gap-3 border-b border-gray-200 px-6 py-3">
          <div class="relative min-w-[14rem] max-w-md flex-1">
            <MagnifyingGlassIcon class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-gray-400" />
            <input
              id="tax-files-search"
              v-model="search"
              type="search"
              :placeholder="t('tax.files.searchPlaceholder')"
              :aria-label="t('tax.files.searchPlaceholder')"
              class="w-full rounded-md border-gray-300 pl-9 text-sm focus:border-blue-500 focus:ring-blue-500"
              data-testid="tax-files-search"
            />
          </div>
          <select
            id="tax-files-notice"
            v-model="noticeState"
            :aria-label="t('tax.files.noticeFilter')"
            class="rounded-md border-gray-300 text-sm focus:border-blue-500 focus:ring-blue-500"
            data-testid="tax-files-notice-filter"
          >
            <option value="">{{ t('tax.files.allFiles') }}</option>
            <option value="missing">{{ t('tax.files.noticeMissing') }}</option>
            <option value="recorded">{{ t('tax.files.noticeRecorded') }}</option>
          </select>
          <span class="ml-auto text-sm text-gray-600" data-testid="tax-files-total">{{ t('tax.files.count', { count: total }) }}</span>
        </div>

        <p v-if="loadError" class="p-6 text-sm text-red-700" role="alert">{{ t('tax.files.loadError') }}</p>
        <p v-else-if="!loading && files.length === 0" class="p-8 text-center text-sm text-gray-500">
          {{ search.trim() || noticeState ? t('tax.files.noMatch') : t('tax.files.empty') }}
        </p>

        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200">
            <thead>
              <tr class="text-xs font-medium uppercase tracking-wider text-gray-500">
                <th class="px-4 py-3 text-left">{{ t('tax.files.taxpayer') }}</th>
                <th class="px-4 py-3 text-left">{{ t('tax.files.property') }}</th>
                <th class="px-4 py-3 text-right">{{ t('tax.files.assessed') }}</th>
                <th class="px-4 py-3 text-right">{{ t('tax.files.paid') }}</th>
                <th class="px-4 py-3 text-right">{{ t('tax.files.outstanding') }}</th>
                <th class="px-4 py-3 text-left">{{ t('tax.files.nextDue') }}</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-200 bg-white">
              <tr
                v-for="file in files"
                :key="file.id"
                class="cursor-pointer hover:bg-gray-50"
                :data-testid="`tax-file-row-${file.id}`"
                @click="openFile(file.id)"
              >
                <td class="px-4 py-3 text-sm">
                  <router-link
                    :to="{ name: 'property-tax-file', params: { id: file.id } }"
                    class="block font-medium text-gray-900 hover:text-blue-700"
                    @click.stop
                  >
                    {{ titledName(file.taxpayer.name, file.taxpayer.salutation, t) }}
                  </router-link>
                  <span class="block text-xs text-gray-500">{{ file.taxpayer.code }}</span>
                </td>
                <td class="px-4 py-3 text-sm text-gray-700">
                  {{ file.property?.title || file.taxable_asset.label }}
                  <span v-if="file.property?.code" class="ml-1 text-xs text-gray-400">{{ file.property.code }}</span>
                </td>
                <td class="px-4 py-3 text-right text-sm tabular-nums">
                  <span v-if="file.totals.notice_count > 0">{{ formatMoney(file.totals.assessed) }}</span>
                  <span v-else class="inline-flex rounded-full bg-gray-100 px-2 py-0.5 text-xs font-medium text-gray-600">{{ t('tax.files.noNotice') }}</span>
                </td>
                <td class="px-4 py-3 text-right text-sm tabular-nums text-green-700">{{ formatMoney(file.totals.paid) }}</td>
                <td class="px-4 py-3 text-right text-sm font-semibold tabular-nums">
                  {{ formatMoney(file.totals.outstanding) }}
                  <span
                    v-if="file.totals.carried_forward.amount > 0"
                    class="block text-xs font-normal text-gray-500"
                  >{{ t('tax.files.includesArrears', { amount: formatMoney(file.totals.carried_forward) }) }}</span>
                </td>
                <td class="px-4 py-3 text-sm">
                  <span v-if="file.totals.overdue_count > 0" class="inline-flex rounded-full bg-red-100 px-2 py-0.5 text-xs font-medium text-red-700">
                    {{ t('tax.files.overdueCount', { count: file.totals.overdue_count }) }}
                  </span>
                  <span v-else-if="file.totals.next_due_date" class="text-gray-700">{{ formatCalendarDate(file.totals.next_due_date) }}</span>
                  <span v-else class="text-gray-400">-</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <ListPagination v-model:page="page" :total="total" :limit="pageSize" />
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { ArrowPathIcon, MagnifyingGlassIcon } from '@heroicons/vue/24/outline'
import propertyTaxApi from '@/services/propertyTaxApi'
import ListPagination from '@/components/common/ListPagination.vue'
import { useToast } from '@/composables/useToast'
import { formatMoney } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { titledName } from '@/utils/partyName'
import { useTaxPermissions } from '../composables/useTaxPermissions'
import { selectableYears, type FiscalYear, type TaxFile } from '../utils/taxFiles'
import { taxFileErrorKey } from '../utils/taxFileErrors'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const toast = useToast()
const { canManageTax } = useTaxPermissions()

const fiscalYears = ref<FiscalYear[]>([])
const loadingYears = ref(true)
const opening = ref(false)
const year = ref<number>(Number(route.query.year) || new Date().getFullYear() + 1)
const years = computed(() => selectableYears(fiscalYears.value))
const yearInfo = computed(() => fiscalYears.value.find((f) => f.fiscal_year === year.value))

const files = ref<TaxFile[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 20
const search = ref('')
const noticeState = ref<'' | 'missing' | 'recorded'>('')
const loading = ref(false)
const loadError = ref(false)
let requestSeq = 0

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

async function loadFiles() {
  if (!yearInfo.value) {
    files.value = []
    total.value = 0
    return
  }
  const seq = ++requestSeq
  loading.value = true
  loadError.value = false
  try {
    const res = await propertyTaxApi.listTaxFiles(year.value, {
      page: page.value,
      pageSize,
      search: search.value,
      noticeState: noticeState.value
    })
    if (seq !== requestSeq) return
    files.value = res.items
    total.value = res.total
  } catch {
    if (seq !== requestSeq) return
    loadError.value = true
  } finally {
    if (seq === requestSeq) loading.value = false
  }
}

async function openYear() {
  opening.value = true
  try {
    const res = await propertyTaxApi.openFiscalYear(year.value)
    toast.success(
      res.created
        ? t('tax.files.opened', { year: year.value, count: res.dossiers_created })
        : t('tax.files.refreshed', { count: res.dossiers_created })
    )
    if (res.skipped.length > 0) toast.warning(t('tax.files.skipped', { count: res.skipped.length }))
    await loadYears()
    page.value = 1
    await loadFiles()
  } catch (err) {
    toast.error(t(taxFileErrorKey(err)))
  } finally {
    opening.value = false
  }
}

function openFile(id: string) {
  router.push({ name: 'property-tax-file', params: { id } })
}

function reloadFromFirstPage() {
  if (page.value === 1) loadFiles()
  else page.value = 1
}

let searchTimer: ReturnType<typeof setTimeout> | undefined
watch(search, () => {
  clearTimeout(searchTimer)
  searchTimer = setTimeout(reloadFromFirstPage, 300)
})
watch(noticeState, reloadFromFirstPage)
watch(year, (y) => {
  router.replace({ query: { ...route.query, year: String(y) } })
  reloadFromFirstPage()
})
watch(page, loadFiles)
onBeforeUnmount(() => clearTimeout(searchTimer))

onMounted(async () => {
  await loadYears()
  if (!route.query.year && !yearInfo.value && fiscalYears.value.length > 0) {
    year.value = fiscalYears.value[0].fiscal_year
    return
  }
  await loadFiles()
})
</script>
