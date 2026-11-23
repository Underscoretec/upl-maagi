<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useTranslation } from 'i18next-vue'
import { taxApi } from '@/services/taxApi'
import type { LegalProceedingResponse, Money } from '@/types/tax'
import Breadcrumb from '@/components/ui/Breadcrumb.vue'
import PageTitle from '@/components/ui/PageTitle.vue'
import LockOverlay from '@/components/ui/LockOverlay.vue'
import { Scale, AlertTriangle, CheckCircle } from 'lucide-vue-next'
import { useRolePermissions } from '@/composables/useRolePermissions'

const { t } = useTranslation()
const { record403Permission } = useRolePermissions()

const proceedings = ref<LegalProceedingResponse[]>([])
const stats = ref<{
  active_proceedings: number
  resolved_proceedings: number
  total_outstanding: Money
  average_duration_days: number
  resolution_rate: number
} | null>(null)
const loading = ref(true)
const error = ref('')
const moduleUnavailable = ref(false)

const breadcrumbItems = computed(() => [
  { label: t('tax.propertyTax', 'Property tax'), to: { name: 'property-tax-dashboard' } },
  { label: t('tax.legal.title', 'Legal proceedings') },
])

function formatMoneyFromObj(m?: Money): string {
  if (!m) return '—'
  const cur = m.currency === 'XAF' ? 'XAF' : 'XOF'
  const f = String(Math.round(m.amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return (cur === 'XOF' || cur === 'XAF') ? `${f} FCFA` : `${f} ${cur}`
}

function formatAmountFromObj(m?: Money): string {
  if (!m) return '—'
  return String(Math.round(m.amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
}

function formatDate(s?: string): string {
  if (!s) return '—'
  return new Date(s).toLocaleDateString(undefined, { dateStyle: 'medium' })
}

async function load() {
  loading.value = true
  error.value = ''
  moduleUnavailable.value = false
  try {
    const [listRes, statsRes] = await Promise.all([
      taxApi.listLegalProceedings({ limit: 50, offset: 0 }),
      taxApi.getLegalProceedingStats(),
    ])
    proceedings.value = listRes.proceedings ?? []
    stats.value = statsRes
  } catch (e: unknown) {
    const err = e as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('tax:read')
    const apiDetails =
      (e as { response?: { data?: { details?: string; message?: string } } })?.response?.data?.details ||
      (e as { response?: { data?: { details?: string; message?: string } } })?.response?.data?.message ||
      (e instanceof Error ? e.message : '')
    const detailsLower = String(apiDetails || '').toLowerCase()
    const missingSchema =
      detailsLower.includes('relation') &&
      (detailsLower.includes('tax_legal_proceedings') || detailsLower.includes('tax_accounts'))

    if (missingSchema) {
      // Backend tax-legal tables are not migrated yet; show a friendly empty state instead of hard-failing.
      moduleUnavailable.value = true
      error.value = ''
    } else {
      error.value = e instanceof Error ? (e as Error).message : t('tax.legal.loadError', 'Failed to load legal proceedings')
    }
    proceedings.value = []
    stats.value = null
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="relative max-w-7xl mx-auto">
    <LockOverlay permission="tax:read" />
    <Breadcrumb :items="breadcrumbItems" />
    <div class="mt-2 mb-6">
      <PageTitle
        :title="t('tax.legal.title', 'Legal proceedings')"
        :subtitle="t('tax.legal.subtitle', 'Tax-related legal actions: summons, opposition, closure, seizure.')"
      />
    </div>

    <div v-if="loading" class="flex items-center justify-center min-h-[200px]">
      <div class="h-10 w-10 animate-spin rounded-full border-4 border-zinc-200 border-t-primary" />
    </div>
    <div v-else-if="error" class="rounded-xl border border-red-200 bg-red-50 p-6 text-center">
      <p class="text-sm font-medium text-red-700">{{ error }}</p>
      <button type="button" class="mt-3 rounded-lg bg-primary px-4 py-2 text-sm font-medium text-white hover:bg-primary-700" @click="load">
        {{ t('common.retry', 'Retry') }}
      </button>
    </div>
    <div v-else-if="moduleUnavailable" class="rounded-xl border border-[#FDE68A] bg-amber-50 p-6">
      <div class="flex items-start gap-3">
        <AlertTriangle class="mt-0.5 h-5 w-5 text-amber-700" />
        <div>
          <p class="text-sm font-semibold text-[#92400E]">
            {{ t('tax.legal.moduleNotReadyTitle', 'Legal proceedings are not ready yet') }}
          </p>
          <p class="mt-1 text-sm text-amber-700">
            {{ t('tax.legal.moduleNotReadyDescription', 'The backend legal proceedings tables are not available yet. Please run the latest tax migrations, then retry.') }}
          </p>
          <button
            type="button"
            class="mt-3 rounded-lg bg-[#92400E] px-4 py-2 text-sm font-medium text-white hover:bg-[#78350F]"
            @click="load"
          >
            {{ t('common.retry', 'Retry') }}
          </button>
        </div>
      </div>
    </div>
    <template v-else>
      <div v-if="stats" class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4 mb-8">
        <div class="rounded-xl border border-zinc-100 bg-white p-6 shadow-sm">
          <div class="flex items-center gap-3">
            <div class="flex h-10 w-10 items-center justify-center rounded-lg bg-amber-100">
              <AlertTriangle class="h-5 w-5 text-amber-700" />
            </div>
            <div>
              <p class="text-sm font-medium text-zinc-500">{{ t('tax.legal.activeProceedings', 'Active proceedings') }}</p>
              <p class="text-xl font-semibold tabular-nums text-zinc-900">{{ stats.active_proceedings }}</p>
            </div>
          </div>
        </div>
        <div class="rounded-xl border border-zinc-100 bg-white p-6 shadow-sm">
          <div class="flex items-center gap-3">
            <div class="flex h-10 w-10 items-center justify-center rounded-lg bg-green-50">
              <CheckCircle class="h-5 w-5 text-primary" />
            </div>
            <div>
              <p class="text-sm font-medium text-zinc-500">{{ t('tax.legal.resolved', 'Resolved') }}</p>
              <p class="text-xl font-semibold tabular-nums text-zinc-900">{{ stats.resolved_proceedings }}</p>
            </div>
          </div>
        </div>
        <div class="rounded-xl border border-zinc-100 bg-white p-6 shadow-sm">
          <div class="flex items-center gap-3">
            <div class="flex h-10 w-10 items-center justify-center rounded-lg bg-sky-100">
              <Scale class="h-5 w-5 text-sky-700" />
            </div>
            <div>
              <p class="text-sm font-medium text-zinc-500">{{ t('tax.legal.totalOutstanding', 'Total outstanding') }}</p>
              <p class="text-xl font-semibold tabular-nums text-zinc-900">{{ formatMoneyFromObj(stats.total_outstanding) }}</p>
            </div>
          </div>
        </div>
        <div class="rounded-xl border border-zinc-100 bg-white p-6 shadow-sm">
          <div class="flex items-center gap-3">
            <div class="flex h-10 w-10 items-center justify-center rounded-lg bg-zinc-100">
              <Scale class="h-5 w-5 text-zinc-500" />
            </div>
            <div>
              <p class="text-sm font-medium text-zinc-500">{{ t('tax.legal.resolutionRate', 'Resolution rate') }}</p>
              <p class="text-xl font-semibold tabular-nums text-zinc-900">{{ (stats.resolution_rate * 100).toFixed(1) }}%</p>
            </div>
          </div>
        </div>
      </div>

      <div class="rounded-xl border border-zinc-100 bg-white shadow-sm overflow-hidden">
        <div class="border-b border-zinc-100 px-6 py-4">
          <h2 class="text-lg font-semibold text-zinc-900">{{ t('tax.legal.proceedings', 'Proceedings') }}</h2>
        </div>
        <template v-if="proceedings.length === 0">
          <div class="flex flex-col items-center justify-center py-16 text-center px-6">
            <Scale class="h-12 w-12 text-zinc-400 mb-3" />
            <p class="text-sm font-medium text-zinc-500">{{ t('tax.legal.noProceedings', 'No legal proceedings on file.') }}</p>
          </div>
        </template>
        <div v-else class="overflow-x-auto">
          <table class="w-full text-sm">
            <thead>
              <tr class="border-b border-zinc-100 bg-zinc-50 text-left">
                <th class="px-6 py-3 font-medium text-zinc-600">{{ t('tax.legal.caseNumber', 'Case number') }}</th>
                <th class="px-6 py-3 font-medium text-zinc-600">{{ t('tax.legal.type', 'Type') }}</th>
                <th class="px-6 py-3 font-medium text-zinc-600">{{ t('common.status', 'Status') }}</th>
                <th class="px-6 py-3 font-medium text-zinc-600">{{ t('tax.legal.initiated', 'Initiated') }}</th>
                <th class="px-6 py-3 font-medium text-zinc-600">{{ t('tax.legal.amount', 'Amount') }} <span class="text-zinc-400 font-normal normal-case">({{ proceedings[0]?.amount?.currency || 'XOF' }})</span></th>
                <th class="px-6 py-3 font-medium text-zinc-600">{{ t('tax.legal.court', 'Court') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="p in proceedings"
                :key="p.id"
                class="border-b border-zinc-100 hover:bg-zinc-50"
              >
                <td class="px-6 py-3 font-medium text-zinc-900">{{ p.case_number }}</td>
                <td class="px-6 py-3 text-zinc-600">{{ p.proceeding_type }}</td>
                <td class="px-6 py-3">
                  <span
                    :class="[
                      'rounded-full px-2 py-0.5 text-xs font-medium',
                      p.status === 'active' ? 'bg-amber-100 text-amber-700' : 'bg-zinc-100 text-zinc-500',
                    ]"
                  >
                    {{ p.status }}
                  </span>
                </td>
                <td class="px-6 py-3 text-zinc-600">{{ formatDate(p.initiated_date) }}</td>
                <td class="px-6 py-3 tabular-nums text-zinc-900">{{ formatAmountFromObj(p.amount) }}</td>
                <td class="px-6 py-3 text-zinc-600">{{ p.court_name || '—' }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </template>
  </div>
</template>
