<!--
  UnitsListView — tenant-wide units filtered by status (the Dashboard portfolio
  drill-down). Reads ?status= from the route and lists the matching managed
  units — each with its property — via the paginated GET /units?status=.
-->
<template>
  <div class="p-6 space-y-5 antialiased">
    <!-- Header -->
    <div class="flex items-start justify-between flex-wrap gap-3">
      <div>
        <router-link :to="{ name: 'dashboard' }" class="inline-flex items-center gap-1 text-sm text-gray-500 hover:text-gray-700 mb-1">
          <ArrowLeftIcon class="h-4 w-4" aria-hidden="true" />
          {{ t('units.list.backToDashboard', 'Back to dashboard') }}
        </router-link>
        <h1 class="text-2xl font-bold tracking-tight text-gray-900">
          {{ statusLabel }} {{ t('units.list.units', 'units') }}
        </h1>
        <p class="mt-1 text-sm text-gray-500">{{ t('units.list.subtitle', 'Managed units in this status across your portfolio.') }}</p>
      </div>
      <span class="inline-flex items-center rounded-full bg-gray-100 px-3 py-1.5 text-sm font-semibold text-gray-700 tabular-nums">
        {{ total }}
      </span>
    </div>

    <div class="card">
      <div v-if="loading" class="py-16 text-center">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600 mx-auto"></div>
      </div>

      <div v-else-if="error" class="py-12 text-center">
        <ExclamationTriangleIcon class="h-9 w-9 text-red-400 mx-auto mb-2" aria-hidden="true" />
        <p class="text-sm text-gray-600">{{ error }}</p>
        <button type="button" class="btn-outline mt-3" @click="load">{{ t('common.retry', 'Retry') }}</button>
      </div>

      <div v-else-if="!units.length" class="py-16 text-center text-sm text-gray-500">
        {{ t('units.list.empty', 'No units in this status.') }}
      </div>

      <template v-else>
        <div class="overflow-x-auto">
          <table class="min-w-full text-sm">
            <thead>
              <tr class="text-left text-[11px] font-semibold uppercase tracking-wide text-gray-400 border-b border-gray-100">
                <th class="px-5 py-3">{{ t('units.list.col.unit', 'Unit') }}</th>
                <th class="px-5 py-3">{{ t('units.list.col.property', 'Property') }}</th>
                <th class="px-5 py-3">{{ t('units.list.col.type', 'Type') }}</th>
                <th class="px-5 py-3">{{ t('units.list.col.floor', 'Floor') }}</th>
                <th class="px-5 py-3">{{ t('units.list.col.beds', 'Beds / Baths') }}</th>
                <th class="px-5 py-3 text-right">{{ t('units.list.col.rent', 'Market rent') }}</th>
                <th class="px-5 py-3">{{ t('units.list.col.occupant', 'Occupant') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="u in units"
                :key="u.id"
                class="border-b border-gray-50 hover:bg-gray-50 cursor-pointer"
                @click="goToProperty(u)"
              >
                <td class="px-5 py-3 font-medium text-gray-900">{{ u.unitNumber }}</td>
                <td class="px-5 py-3 text-gray-700">
                  <span class="font-medium">{{ u.propertyName || '—' }}</span>
                  <span v-if="u.propertyCode" class="ml-1.5 text-xs font-mono text-gray-400">{{ u.propertyCode }}</span>
                </td>
                <td class="px-5 py-3 text-gray-600 capitalize">{{ (u.unitType || '').replace(/_/g, ' ') }}</td>
                <td class="px-5 py-3 text-gray-600 tabular-nums">{{ u.floor ?? '—' }}</td>
                <td class="px-5 py-3 text-gray-600 tabular-nums">{{ u.bedrooms }} / {{ u.bathrooms }}</td>
                <td class="px-5 py-3 text-right text-gray-900 tabular-nums">{{ formatRent(u) }}</td>
                <td class="px-5 py-3 text-gray-600">{{ (u.currentRenterName ? titledName(u.currentRenterName, u.currentRenterSalutation, t) : titledName(u.ownerName, u.ownerSalutation, t)) || '—' }}</td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Pagination -->
        <div class="flex items-center justify-between gap-3 px-5 py-3 border-t border-gray-100">
          <p class="text-xs text-gray-500 tabular-nums">
            {{ rangeFrom }}–{{ rangeTo }} {{ t('units.list.of', 'of') }} {{ total }}
          </p>
          <div class="flex items-center gap-2">
            <button
              type="button"
              class="inline-flex items-center gap-1 rounded-lg border border-gray-300 px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-40"
              :disabled="page <= 1 || loading"
              @click="go(page - 1)"
            >
              <ArrowLeftIcon class="h-3.5 w-3.5" aria-hidden="true" />
              {{ t('common.prev', 'Prev') }}
            </button>
            <span class="text-sm text-gray-500 tabular-nums">{{ page }} / {{ totalPages }}</span>
            <button
              type="button"
              class="inline-flex items-center gap-1 rounded-lg border border-gray-300 px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-40"
              :disabled="page >= totalPages || loading"
              @click="go(page + 1)"
            >
              {{ t('common.next', 'Next') }}
              <ArrowRightIcon class="h-3.5 w-3.5" aria-hidden="true" />
            </button>
          </div>
        </div>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { ArrowLeftIcon, ArrowRightIcon, ExclamationTriangleIcon } from '@heroicons/vue/24/outline'
import { unitApi, type UnitWithProperty } from '@/services/unitApi'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()

const PAGE_SIZE = 20
const units = ref<UnitWithProperty[]>([])
const total = ref(0)
const page = ref(1)
const loading = ref(true)
const error = ref('')

const status = computed(() => String(route.query.status ?? 'reserved'))
const statusLabel = computed(() => {
  const s = status.value
  const label = t(`units.list.status.${s}`, s)
  return label.charAt(0).toUpperCase() + label.slice(1)
})
const totalPages = computed(() => Math.max(1, Math.ceil(total.value / PAGE_SIZE)))
const rangeFrom = computed(() => (total.value === 0 ? 0 : (page.value - 1) * PAGE_SIZE + 1))
const rangeTo = computed(() => Math.min(page.value * PAGE_SIZE, total.value))

function formatRent(u: UnitWithProperty): string {
  const amt = u.marketRent?.amount ?? u.rentAmount
  if (amt == null) return '—'
  const ccy = u.marketRent?.currency ?? u.currency ?? ''
  return `${ccy} ${Number(amt).toLocaleString()}`.trim()
}

function goToProperty(u: UnitWithProperty) {
  if (u.propertyId) router.push({ name: 'properties-detail', params: { id: u.propertyId } }).catch(() => {})
}

function go(p: number) {
  if (p < 1 || p > totalPages.value) return
  page.value = p
  load()
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const res = await unitApi.listUnitsByStatus(status.value, { page: page.value, limit: PAGE_SIZE })
    units.value = res.units
    total.value = res.total
  } catch (e) {
    error.value = (e as Error)?.message || t('units.list.error', 'Failed to load units.')
  } finally {
    loading.value = false
  }
}

// Reset to page 1 when the status filter changes.
watch(status, () => { page.value = 1; load() })
onMounted(load)
</script>
