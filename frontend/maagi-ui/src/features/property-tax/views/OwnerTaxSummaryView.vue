<!--
  OwnerTaxSummaryView — an owner's tax status, read from the tax files (property tax redesign P0.4e follow-up; it
  replaces the summary of the old declarations model). One line per opened fiscal year (assessed, paid, still to pay,
  arrears, overdue), then the selected year's tax files with their notice, what was paid, what remains, the next due
  date and the catch-up, and why a payment is late. The route takes the owner's code (older links) or id.
-->
<template>
  <div class="p-6 space-y-6" data-testid="owner-tax-summary">
    <button type="button" class="flex items-center text-sm text-gray-600 hover:text-gray-900" @click="router.back()">
      <ArrowLeftIcon class="mr-2 h-4 w-4" />
      {{ t('common.back') }}
    </button>

    <div v-if="loading" class="flex h-48 items-center justify-center"><div class="h-10 w-10 animate-spin rounded-full border-b-2 border-blue-600"></div></div>
    <p v-else-if="loadError" class="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">{{ t('tax.ownerSummary.loadError') }}</p>
    <div v-else-if="!owner" class="rounded-lg border border-dashed border-gray-300 bg-white p-8 text-center text-sm text-gray-600" data-testid="owner-tax-summary-empty">
      {{ t('tax.ownerSummary.noFiles', { owner: ownerParam }) }}
    </div>

    <template v-else>
      <div class="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1 class="text-2xl font-bold text-gray-900">{{ titledName(owner.name, owner.salutation, t) }}</h1>
          <p class="text-sm text-gray-500">{{ t('tax.ownerSummary.subtitle', { code: owner.code || '—' }) }}</p>
        </div>
        <router-link
          v-if="profileId"
          :to="{ name: 'property-tax-taxpayer-documents', params: { id: profileId } }"
          class="text-sm font-medium text-blue-700 hover:underline"
          data-testid="owner-tax-summary-taxpayer"
        >
          {{ t('tax.ownerSummary.taxpayerPage') }}
        </router-link>
      </div>

      <!-- One line per year -->
      <section class="overflow-x-auto rounded-lg bg-white shadow" data-testid="owner-tax-summary-years">
        <table class="min-w-full divide-y divide-gray-200 text-sm">
          <thead class="bg-gray-50 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
            <tr>
              <th class="px-4 py-2">{{ t('tax.files.fiscalYear') }}</th>
              <th class="px-4 py-2 text-right">{{ t('tax.overview.totals.files') }}</th>
              <th class="px-4 py-2 text-right">{{ t('tax.overview.totals.assessed') }}</th>
              <th class="px-4 py-2 text-right">{{ t('tax.overview.totals.paid') }}</th>
              <th class="px-4 py-2 text-right">{{ t('tax.overview.totals.remaining') }}</th>
              <th class="px-4 py-2 text-right">{{ t('tax.overview.totals.arrears') }}</th>
              <th class="px-4 py-2 text-right">{{ t('tax.overview.totals.overdue') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-100">
            <tr
              v-for="y in yearLines"
              :key="y.year"
              class="cursor-pointer hover:bg-gray-50"
              :class="y.year === year ? 'bg-blue-50/50' : ''"
              :data-testid="`owner-tax-summary-year-${y.year}`"
              @click="year = y.year"
            >
              <td class="px-4 py-2 font-medium" :class="y.year === year ? 'text-blue-700' : 'text-gray-900'">{{ y.year }}</td>
              <td class="px-4 py-2 text-right tabular-nums">{{ y.totals.rows }}</td>
              <td class="px-4 py-2 text-right tabular-nums">{{ money(y.totals.assessed, y.currency) }}</td>
              <td class="px-4 py-2 text-right tabular-nums">{{ money(y.totals.paid + y.totals.credits, y.currency) }}</td>
              <td class="px-4 py-2 text-right tabular-nums">{{ money(y.totals.remaining, y.currency) }}</td>
              <td class="px-4 py-2 text-right tabular-nums">{{ money(y.totals.arrears, y.currency) }}</td>
              <td class="px-4 py-2 text-right tabular-nums" :class="y.totals.overdue_amount > 0 ? 'text-red-700' : ''">{{ money(y.totals.overdue_amount, y.currency) }}</td>
            </tr>
          </tbody>
        </table>
      </section>

      <!-- The selected year's tax files -->
      <section v-if="selected" class="space-y-3" data-testid="owner-tax-summary-files">
        <h2 class="text-lg font-medium text-gray-900">{{ t('tax.ownerSummary.filesOf', { year }) }}</h2>
        <article
          v-for="r in selected.rows"
          :key="r.dossier_id"
          class="rounded-lg bg-white p-4 shadow"
          :data-testid="`owner-tax-summary-file-${r.dossier_id}`"
        >
          <div class="flex flex-wrap items-start justify-between gap-3">
            <div class="min-w-0">
              <router-link :to="{ name: 'property-tax-file', params: { id: r.dossier_id } }" class="font-medium text-blue-700 hover:underline">{{ r.asset_label || t('tax.expenseLinks.noAssetLabel') }}</router-link>
              <p class="text-xs text-gray-500">
                {{ r.properties.map((p) => p.title).join(', ') }}
                <template v-if="r.accounting_post"> · {{ t('tax.register.postShort', { post: r.accounting_post }) }}</template>
              </p>
            </div>
            <dl class="grid grid-cols-2 gap-x-6 gap-y-1 text-sm sm:grid-cols-4">
              <div><dt class="text-xs text-gray-500">{{ t('tax.overview.totals.assessed') }}</dt><dd class="tabular-nums">{{ r.notice_count ? money(r.assessed, r.currency) : t('tax.ownerSummary.noNotice') }}</dd></div>
              <div><dt class="text-xs text-gray-500">{{ t('tax.overview.totals.paid') }}</dt><dd class="tabular-nums text-green-700">{{ money(r.paid.total, r.currency) }}</dd></div>
              <div><dt class="text-xs text-gray-500">{{ t('tax.overview.totals.remaining') }}</dt><dd class="tabular-nums">{{ money(r.remaining, r.currency) }}</dd></div>
              <div><dt class="text-xs text-gray-500">{{ t('tax.overview.totals.overdue') }}</dt><dd class="tabular-nums" :class="r.overdue_amount > 0 ? 'text-red-700' : ''">{{ money(r.overdue_amount, r.currency) }}</dd></div>
            </dl>
          </div>
          <p v-if="r.next_due_date" class="mt-2 text-xs text-gray-600">
            {{ t('tax.ownerSummary.nextDue', { amount: money(r.next_due_amount, r.currency), date: formatCalendarDate(r.next_due_date) }) }}
            <span v-if="r.catch_up?.behind" class="font-medium text-amber-800"> · {{ r.catch_up.due_now > 0
              ? t('tax.catchUp.dueNowShort', { amount: money(r.catch_up.due_now, r.currency) })
              : t('tax.catchUp.nextShort', { amount: money(r.catch_up.next_amount, r.currency), date: r.catch_up.next_date ? formatCalendarDate(r.catch_up.next_date) : '' }) }}</span>
          </p>
          <ul v-if="r.reasons.length" class="mt-2 list-disc pl-5 text-xs text-amber-800">
            <li v-for="why in r.reasons" :key="why">{{ te(`tax.register.reasons.${why}`) ? t(`tax.register.reasons.${why}`) : why }}</li>
          </ul>
          <p v-if="r.owner_note" class="mt-2 text-xs text-gray-600">{{ t('tax.ownerReport.note', { note: r.owner_note }) }}</p>
        </article>
      </section>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { ArrowLeftIcon } from '@heroicons/vue/24/outline'
import propertyTaxApi from '@/services/propertyTaxApi'
import { getTaxRegister } from '@/services/taxRegisterApi'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { titledName } from '@/utils/partyName'
import type { Register, RegisterRow } from '../utils/taxRegister'
import { defaultYear } from '../utils/taxOverview'

const { t, te } = useI18n()
const route = useRoute()
const router = useRouter()

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i
const ownerParam = computed(() => String(route.params.ownerCode || ''))

const loading = ref(true)
const loadError = ref(false)
const owner = ref<RegisterRow['owner'] | null>(null)
const registers = ref<Register[]>([])
const year = ref(Number(route.query.year) || 0)

const yearLines = computed(() => registers.value.map((r) => ({ year: r.fiscal_year, totals: r.totals, currency: r.currency })))
const selected = computed(() => registers.value.find((r) => r.fiscal_year === year.value) ?? null)
const profileId = computed(() => registers.value.flatMap((r) => r.rows).find((row) => row.taxpayer_profile_id)?.taxpayer_profile_id)
const money = (minor: number, currency: string) => {
  const c = currency || 'XOF'
  return formatMoney(fromMinorUnits(minor, c), c)
}

/** The owner's id: the route's, or the owner whose code it is (found on their tax files). */
async function resolveOwner(years: number[]): Promise<string> {
  if (UUID.test(ownerParam.value)) return ownerParam.value
  for (const y of years) {
    const reg = await getTaxRegister({ fiscal_year: y, search: ownerParam.value })
    const row = reg.rows.find((r) => r.owner.code.toUpperCase() === ownerParam.value.toUpperCase())
    if (row) return row.owner.id
  }
  return ''
}

async function load(): Promise<void> {
  loading.value = true
  loadError.value = false
  try {
    const opened = (await propertyTaxApi.listFiscalYears()).map((f) => f.fiscal_year).sort((a, b) => b - a)
    const ownerId = await resolveOwner(opened)
    if (!ownerId) {
      owner.value = null
      return
    }
    const all = await Promise.all(opened.map((y) => getTaxRegister({ fiscal_year: y, owner_id: ownerId })))
    registers.value = all.filter((r) => r.rows.length > 0)
    owner.value = registers.value[0]?.rows[0]?.owner ?? null
    const withFiles = registers.value.map((r) => r.fiscal_year)
    if (!withFiles.includes(year.value)) year.value = defaultYear(withFiles)
  } catch {
    loadError.value = true
  } finally {
    loading.value = false
  }
}

watch(year, (y) => router.replace({ query: { ...route.query, year: String(y) } }))
watch(ownerParam, () => void load())
onMounted(load)
</script>
