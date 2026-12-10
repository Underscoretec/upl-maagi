<!--
  RenterStatementsList — Finance › Statements › Renters: one row per active
  lease with the renter's balance today, laid out like the Owners tab (count
  cards that filter, search, status badges, icon actions, pagination). The
  account statement is cumulative, so there is no month to pick; monthly rent
  notices live under Rent Notices.
-->
<template>
  <div class="space-y-5" data-testid="renter-statements-list">
    <p class="text-sm text-gray-600">{{ t('statements.renters.hint') }}</p>

    <div class="grid grid-cols-2 gap-3 sm:grid-cols-4">
      <button
        v-for="c in countCards"
        :key="c.key"
        type="button"
        class="flex flex-col gap-1 rounded-lg border bg-white px-4 py-3 text-left"
        :class="statusFilter === c.key ? 'border-primary-500 ring-1 ring-primary-500' : 'border-gray-200 hover:border-gray-300'"
        :aria-pressed="statusFilter === c.key"
        :data-testid="`renter-count-${c.key}`"
        @click="statusFilter = statusFilter === c.key ? '' : c.key"
      >
        <span class="text-xs uppercase tracking-wider text-gray-500">{{ c.label }}</span>
        <span class="text-2xl font-bold tabular-nums text-gray-900">{{ c.value }}</span>
      </button>
    </div>

    <div class="relative max-w-sm">
      <MagnifyingGlassIcon class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-gray-400" aria-hidden="true" />
      <label for="renter-statements-search" class="sr-only">{{ t('statements.renters.searchPlaceholder') }}</label>
      <input
        id="renter-statements-search"
        v-model="search"
        type="search"
        class="w-full rounded-md border border-gray-300 py-2 pl-9 pr-3 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500"
        :placeholder="t('statements.renters.searchPlaceholder')"
      />
    </div>

    <div v-if="loading" class="flex justify-center py-12">
      <div class="h-10 w-10 animate-spin rounded-full border-b-2 border-primary-600"></div>
    </div>
    <p v-else-if="loadError" class="rounded-md border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700" role="alert">{{ loadError }}</p>
    <p v-else-if="rows.length === 0" class="py-12 text-center text-gray-500">{{ t('statements.renters.empty') }}</p>
    <p v-else-if="visibleRows.length === 0" class="py-12 text-center text-gray-500">{{ t('statements.renters.noMatches') }}</p>

    <div v-else class="card overflow-x-auto">
      <table class="min-w-full divide-y divide-gray-200 text-sm" data-testid="renter-statements-table">
        <thead class="bg-gray-50 text-left text-xs uppercase tracking-wider text-gray-500">
          <tr>
            <th scope="col" class="px-4 py-3 font-medium">{{ t('statements.renters.table.renter') }}</th>
            <th scope="col" class="px-4 py-3 font-medium">{{ t('statements.renters.table.leaseSince') }}</th>
            <th scope="col" class="px-4 py-3 text-right font-medium">{{ t('statements.renters.table.outstanding') }}</th>
            <th scope="col" class="px-4 py-3 font-medium">{{ t('statements.renters.table.status') }}</th>
            <th scope="col" class="px-4 py-3 text-right font-medium">{{ t('statements.renters.table.actions') }}</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-gray-200 bg-white">
          <tr v-for="row in pageRows" :key="row.id" :data-testid="`renter-row-${row.id}`">
            <td class="px-4 py-3 align-top">
              <router-link :to="{ name: 'renters-detail', params: { id: row.party_id } }" class="font-medium text-gray-900 hover:text-primary-700">
                {{ withSalutation(row.salutation, row.party_name, t) || '—' }}
              </router-link>
              <div v-if="row.party_code"><CopyableCode :code="row.party_code" /></div>
            </td>
            <td class="px-4 py-3 align-top text-gray-800">{{ formatCalendarDate(row.period_start) }}</td>
            <td class="px-4 py-3 text-right align-top font-semibold tabular-nums text-gray-900">
              {{ formatMoney(fromMinorUnits(row.amount_due, row.currency), row.currency) }}
            </td>
            <td class="px-4 py-3 align-top">
              <span
                class="inline-block rounded-full px-2.5 py-0.5 text-xs font-semibold"
                :class="row.amount_due > 0 ? 'bg-amber-100 text-amber-800' : 'bg-green-100 text-green-800'"
              >
                {{ row.amount_due > 0 ? t('statements.renters.status.owes') : t('statements.renters.status.upToDate') }}
              </span>
            </td>
            <td class="whitespace-nowrap px-4 py-2 text-right align-top">
              <div class="inline-flex items-center gap-0.5">
                <StatementIconAction
                  :icon="EyeIcon"
                  :label="t('statements.renters.actions.view')"
                  :to="{ name: 'renter-account-statement-detail', params: { id: row.party_id }, query: { lease_id: row.id } }"
                />
                <StatementIconAction :icon="UserIcon" :label="t('statements.renters.actions.profile')" :to="{ name: 'renters-detail', params: { id: row.party_id } }" />
              </div>
            </td>
          </tr>
        </tbody>
      </table>
      <StatementsPagination v-model:page="page" :page-size="PAGE_SIZE" :total="visibleRows.length" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { matchesSearch } from '@/utils/searchKey'
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { EyeIcon, MagnifyingGlassIcon, UserIcon } from '@heroicons/vue/24/outline'
import StatementIconAction from '@/features/owners/components/statements/StatementIconAction.vue'
import CopyableCode from '@/components/common/CopyableCode.vue'
import StatementsPagination from '@/features/owners/components/statements/StatementsPagination.vue'
import { statementsService } from '@/services/statementsService'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { withSalutation } from '@/utils/salutation'
import type { Statement } from '@/types/statements'

const { t } = useI18n()
const PAGE_SIZE = 25

const rows = ref<Statement[]>([])
const loading = ref(false)
const loadError = ref('')
const search = ref('')
const statusFilter = ref<'' | 'owes' | 'upToDate'>('')
const page = ref(1)

const counts = computed(() => {
  let owes = 0
  for (const r of rows.value) if (r.amount_due > 0) owes++
  return { owes, upToDate: rows.value.length - owes }
})
const countCards = computed(() => [
  { key: 'owes' as const, label: t('statements.renters.counts.owes'), value: counts.value.owes },
  { key: 'upToDate' as const, label: t('statements.renters.counts.upToDate'), value: counts.value.upToDate },
])

const visibleRows = computed(() => {
  const q = search.value.trim().toLowerCase()
  return rows.value.filter((r) => {
    if (statusFilter.value === 'owes' && !(r.amount_due > 0)) return false
    if (statusFilter.value === 'upToDate' && r.amount_due > 0) return false
    if (!q) return true
    return matchesSearch(r.party_name, q) || matchesSearch(r.party_code, q)
  })
})
const pageRows = computed(() => visibleRows.value.slice((page.value - 1) * PAGE_SIZE, page.value * PAGE_SIZE))
watch([search, statusFilter], () => { page.value = 1 })

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    // Every active lease (a few hundred at most); search, filter and paging happen here.
    const res = await statementsService.list({ party_type: 'renter', limit: 5000, offset: 0 })
    rows.value = [...res.statements].sort((a, b) => (b.amount_due ?? 0) - (a.amount_due ?? 0))
  } catch {
    loadError.value = t('statements.renters.loadError')
  } finally {
    loading.value = false
  }
}
onMounted(load)
</script>
