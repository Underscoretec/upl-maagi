<template>
  <div class="space-y-6" data-testid="declaration-fees-report">
    <div v-if="isLoading && !report" class="flex items-center justify-center h-40">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
    </div>

    <div v-else-if="loadError" class="rounded-md bg-red-50 p-4 text-sm text-red-700" role="alert" data-testid="fees-error">
      {{ t('tax.fiscal.report.loadError') }}
    </div>

    <template v-else-if="report">
      <!-- Estimate note -->
      <div class="rounded-md bg-amber-50 border border-amber-200 p-4 flex items-start gap-3" data-testid="fees-estimate-note">
        <ExclamationTriangleIcon class="h-5 w-5 text-amber-500 flex-shrink-0 mt-0.5" />
        <div class="text-sm text-amber-800">
          <p class="font-medium">
            {{ t('tax.fiscal.report.estimateTitle') }}
            <span
              v-if="report.unverified_rates"
              class="ml-2 inline-flex items-center rounded-full bg-amber-200 px-2 py-0.5 text-xs font-medium text-amber-900"
              data-testid="fees-unverified-badge"
            >{{ t('tax.fiscal.unverified') }}</span>
          </p>
          <p class="mt-1">{{ t('tax.fiscal.report.estimateNote') }}</p>
          <p v-if="report.unverified_rates" class="mt-1">{{ t('tax.fiscal.report.unverifiedNote') }}</p>
          <p v-if="report.projection" class="mt-1">{{ t('tax.fiscal.report.projectionNote') }}</p>
        </div>
      </div>

      <!-- Totals: the forgone fee is the point -->
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-4">
        <div class="lg:col-span-2 rounded-lg bg-amber-50 border border-amber-200 p-6" data-testid="fees-forgone-total">
          <div class="text-sm font-medium text-amber-800">{{ t('tax.fiscal.report.forgoneTotal') }}</div>
          <div class="mt-1 text-4xl font-bold text-amber-900 tabular-nums">{{ money(summary.forgone) }}</div>
          <p class="mt-2 text-sm text-amber-800">
            {{ t('tax.fiscal.report.forgoneHelp', { count: summary.ownersWithForgone }) }}
          </p>
          <router-link
            :to="{ name: 'agency-configuration', query: { section: 'payouts' } }"
            class="mt-3 inline-block text-sm font-medium text-amber-900 underline hover:text-amber-700"
          >
            {{ t('tax.fiscal.report.changeDefault') }}
          </router-link>
        </div>
        <dl class="grid grid-cols-2 lg:grid-cols-1 gap-4">
          <div class="bg-white shadow rounded-lg p-4">
            <dt class="text-sm font-medium text-gray-500">{{ t('tax.fiscal.report.scaleFee') }}</dt>
            <dd class="mt-1 text-xl font-semibold text-gray-900 tabular-nums" data-testid="fees-scale-total">{{ money(summary.scaleFee) }}</dd>
          </div>
          <div class="bg-white shadow rounded-lg p-4">
            <dt class="text-sm font-medium text-gray-500">{{ t('tax.fiscal.report.chargedFee') }}</dt>
            <dd class="mt-1 text-xl font-semibold text-green-700 tabular-nums" data-testid="fees-charged-total">{{ money(summary.chargedFee) }}</dd>
          </div>
        </dl>
      </div>

      <!-- Owners -->
      <div class="bg-white shadow rounded-lg" :class="{ 'opacity-60': isLoading }" :aria-busy="isLoading">
        <div class="px-6 py-4 border-b border-gray-200 flex flex-wrap items-center justify-between gap-3">
          <div>
            <h3 class="text-lg font-medium text-gray-900">{{ t('tax.fiscal.report.ownersTitle', { count: summary.ownerCount }) }}</h3>
            <p class="text-xs text-gray-500">{{ t('tax.fiscal.report.vatIncluded') }} {{ rentalValueNote }}</p>
          </div>
        </div>

        <div class="px-6 py-3 border-b border-gray-200 flex flex-wrap items-center gap-3">
          <div class="relative flex-1 min-w-[14rem] max-w-md">
            <MagnifyingGlassIcon class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-gray-400" />
            <input
              id="fees-search"
              v-model="search"
              type="search"
              :placeholder="t('tax.fiscal.report.searchPlaceholder')"
              :aria-label="t('tax.fiscal.report.searchPlaceholder')"
              class="w-full rounded-md border-gray-300 pl-9 text-sm focus:border-blue-500 focus:ring-blue-500"
              data-testid="fees-search"
            />
          </div>
          <select
            id="fees-owner-status"
            v-model="ownerStatus"
            :aria-label="t('tax.fiscal.report.ownerStatus')"
            class="rounded-md border-gray-300 text-sm focus:border-blue-500 focus:ring-blue-500"
            data-testid="fees-owner-status"
          >
            <option value="active">{{ t('tax.fiscal.report.statusActive') }}</option>
            <option value="inactive">{{ t('tax.fiscal.report.statusInactive') }}</option>
            <option value="all">{{ t('tax.fiscal.report.statusAll') }}</option>
          </select>
          <label class="inline-flex items-center gap-2 text-sm text-gray-600">
            <input v-model="onlyWithGap" type="checkbox" class="h-4 w-4 rounded border-gray-300 text-blue-600" data-testid="fees-only-gap" />
            {{ t('tax.fiscal.report.onlyWithGap') }}
          </label>
        </div>

        <p
          v-if="ownerStatus === 'active' && (report.inactive_owner_count ?? 0) > 0"
          class="px-6 py-2 text-sm text-gray-600 bg-gray-50 border-b border-gray-200"
          data-testid="fees-inactive-hidden"
        >
          {{ t('tax.fiscal.report.inactiveHidden', { count: report.inactive_owner_count }) }}
          <button type="button" class="ml-1 font-medium text-blue-700 underline hover:text-blue-600" @click="ownerStatus = 'all'">
            {{ t('tax.fiscal.report.showInactive') }}
          </button>
        </p>

        <p v-if="owners.length === 0" class="p-8 text-center text-sm text-gray-500">
          {{ search.trim() ? t('tax.fiscal.report.noMatch') : t('tax.fiscal.report.noOwners') }}
        </p>

        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200">
            <thead>
              <tr class="text-xs font-medium text-gray-500 uppercase tracking-wider">
                <th class="px-4 py-3 text-left">{{ t('tax.fiscal.report.owner') }}</th>
                <th class="px-4 py-3 text-left">{{ t('tax.fiscal.report.policy') }}</th>
                <th class="px-4 py-3 text-right">{{ t('tax.fiscal.report.rentalValue') }}</th>
                <th class="px-4 py-3 text-right">{{ t('tax.fiscal.report.scaleFee') }}</th>
                <th class="px-4 py-3 text-right">{{ t('tax.fiscal.report.chargedFee') }}</th>
                <th class="px-4 py-3 text-right">{{ t('tax.fiscal.report.forgone') }}</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-200 bg-white">
              <template v-for="owner in owners" :key="owner.owner_id">
                <tr class="hover:bg-gray-50">
                  <td class="px-4 py-3 text-sm">
                    <button
                      type="button"
                      class="flex items-center gap-2 text-left"
                      :aria-expanded="expanded.has(owner.owner_id)"
                      :data-testid="`fees-owner-${owner.owner_id}`"
                      @click="toggle(owner.owner_id)"
                    >
                      <ChevronRightIcon class="h-4 w-4 text-gray-400 transition-transform" :class="{ 'rotate-90': expanded.has(owner.owner_id) }" />
                      <span>
                        <span class="flex items-center gap-2 font-medium text-gray-900">
                          {{ titledName(owner.owner_name, owner.owner_salutation, t) }}
                          <span
                            v-if="owner.owner_status && owner.owner_status !== 'active'"
                            class="inline-flex items-center rounded-full bg-gray-100 px-2 py-0.5 text-xs font-medium text-gray-600"
                            data-testid="fees-owner-inactive"
                          >{{ t('tax.fiscal.report.inactive') }}</span>
                        </span>
                        <span class="block text-xs text-gray-500">{{ owner.owner_code }}</span>
                      </span>
                    </button>
                  </td>
                  <td class="px-4 py-3 text-sm text-gray-700">{{ policyLabel(owner) }}</td>
                  <td class="px-4 py-3 text-sm text-right tabular-nums">{{ formatMoney(owner.totals?.annual_rental_value) }}</td>
                  <td class="px-4 py-3 text-sm text-right tabular-nums">{{ formatMoney(owner.totals?.scale_fee?.incl_vat) }}</td>
                  <td class="px-4 py-3 text-sm text-right tabular-nums text-green-700">{{ formatMoney(owner.totals?.charged_fee?.incl_vat) }}</td>
                  <td class="px-4 py-3 text-sm text-right tabular-nums font-semibold" :class="forgoneOf(owner) > 0 ? 'text-amber-700' : 'text-gray-400'">
                    {{ formatMoney(owner.totals?.forgone?.incl_vat) }}
                  </td>
                </tr>
                <template v-if="expanded.has(owner.owner_id)">
                  <tr v-for="prop in owner.properties ?? []" :key="prop.property_id" class="bg-gray-50 text-sm">
                    <td class="pl-12 pr-4 py-2 text-gray-700">
                      {{ prop.property_title || prop.property_code }}
                      <span v-if="prop.property_title && prop.property_code" class="ml-1 text-xs text-gray-400">{{ prop.property_code }}</span>
                    </td>
                    <td class="px-4 py-2"></td>
                    <td class="px-4 py-2 text-right tabular-nums">{{ formatMoney(prop.annual_rental_value) }}</td>
                    <td class="px-4 py-2 text-right tabular-nums">{{ formatMoney(prop.scale_fee?.incl_vat) }}</td>
                    <td class="px-4 py-2 text-right tabular-nums text-green-700">{{ formatMoney(prop.charged_fee?.incl_vat) }}</td>
                    <td class="px-4 py-2 text-right tabular-nums" :class="feeAmount(prop.forgone) > 0 ? 'text-amber-700' : 'text-gray-400'">
                      {{ formatMoney(prop.forgone?.incl_vat) }}
                    </td>
                  </tr>
                  <tr v-if="(owner.properties ?? []).length === 0" class="bg-gray-50 text-sm">
                    <td colspan="6" class="pl-12 pr-4 py-2 text-gray-500 italic">{{ t('tax.fiscal.report.noProperties') }}</td>
                  </tr>
                </template>
              </template>
            </tbody>
          </table>
        </div>

        <ListPagination v-model:page="page" :total="report.total ?? owners.length" :limit="pageSize" />
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch, onMounted, onBeforeUnmount } from 'vue'
import { useI18n } from 'vue-i18n'
import { ChevronRightIcon, ExclamationTriangleIcon, MagnifyingGlassIcon } from '@heroicons/vue/24/outline'
import propertyTaxApi from '@/services/propertyTaxApi'
import ListPagination from '@/components/common/ListPagination.vue'
import { formatMoney } from '@/utils/currency'
import { titledName } from '@/utils/partyName'
import {
  feeAmount,
  sortOwnersByForgone,
  summarizeReport,
  type DeclarationFeesReport,
  type FeeOwner
} from '../utils/fiscal'

const props = defineProps<{ year: number }>()

const { t } = useI18n()

const report = ref<DeclarationFeesReport | null>(null)
const isLoading = ref(false)
const loadError = ref(false)
const expanded = ref<Set<string>>(new Set())
const onlyWithGap = ref(false)
const search = ref('')
const ownerStatus = ref<'active' | 'inactive' | 'all'>('active')
const page = ref(1)
const pageSize = 20

const summary = computed(() => summarizeReport(report.value))
// The server pages the owners most forgone first; sorting keeps that order on an older response.
const owners = computed(() => sortOwnersByForgone(report.value?.owners))

const currency = computed(() => report.value?.currency)
const money = (amount: number) => formatMoney(amount, currency.value)

const rentalValueNote = computed(() =>
  report.value?.rental_value_source === 'lease_monthly_rent_x_months_in_force'
    ? t('tax.fiscal.report.rentalValueFromLeases')
    : ''
)

function forgoneOf(owner: FeeOwner): number {
  return feeAmount(owner.totals?.forgone)
}

function policyLabel(owner: FeeOwner): string {
  const p = owner.policy
  if (!p) return '-'
  const base =
    p.kind === 'discount'
      ? t('tax.fiscal.feePolicy.discountWithPercent', { percent: p.discount_percent })
      : t(`tax.fiscal.feePolicy.${p.kind}`)
  return p.source === 'owner' ? `${base} (${t('tax.fiscal.report.ownerSetting')})` : base
}

function toggle(id: string) {
  const next = new Set(expanded.value)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  expanded.value = next
}

async function load() {
  isLoading.value = true
  loadError.value = false
  try {
    report.value = await propertyTaxApi.getDeclarationFeesReport(props.year, {
      page: page.value,
      pageSize,
      onlyForgone: onlyWithGap.value,
      search: search.value,
      ownerStatus: ownerStatus.value
    })
    expanded.value = new Set()
  } catch {
    report.value = null
    loadError.value = true
  } finally {
    isLoading.value = false
  }
}

function reloadFromFirstPage() {
  if (page.value === 1) load()
  else page.value = 1
}

watch(() => props.year, reloadFromFirstPage)
watch([onlyWithGap, ownerStatus], reloadFromFirstPage)
let searchTimer: ReturnType<typeof setTimeout> | undefined
watch(search, () => {
  clearTimeout(searchTimer)
  searchTimer = setTimeout(reloadFromFirstPage, 300)
})
onBeforeUnmount(() => clearTimeout(searchTimer))
watch(page, load)
onMounted(load)
</script>
