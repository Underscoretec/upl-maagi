<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { taxApi } from '@/services/taxApi'
import type { TaxDeclarationWithInstallments, Money } from '@/types/tax'
import PageHeader from '@/components/ui/PageHeader.vue'
import LockOverlay from '@/components/ui/LockOverlay.vue'
import { Receipt, ChevronRight } from 'lucide-vue-next'
import { useRolePermissions } from '@/composables/useRolePermissions'

const { t } = useTranslation()
const router = useRouter()
const { record403Permission } = useRolePermissions()

const declarations = ref<TaxDeclarationWithInstallments[]>([])
const total = ref(0)
const selectedYear = ref(new Date().getFullYear())
const loading = ref(true)
const error = ref('')
const limit = 20
const offset = ref(0)

const breadcrumbItems = computed(() => [
  { label: t('tax.propertyTax', 'Property tax'), to: { name: 'property-tax-dashboard' } },
  { label: t('tax.declarations', 'Tax declarations') },
])

function formatMoneyFromObj(m?: Money): string {
  if (!m) return '—'
  const currency = m.currency === 'XAF' ? 'XAF' : 'XOF'
  const f = String(Math.round(m.amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return (currency === 'XOF' || currency === 'XAF') ? `${f} FCFA` : `${f} ${currency}`
}

function formatAmountFromObj(m?: Money): string {
  if (!m) return '—'
  return String(Math.round(m.amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const res = await taxApi.listDeclarations({
      year: selectedYear.value,
      limit,
      offset: offset.value,
    })
    declarations.value = res.declarations ?? []
    total.value = res.total ?? 0
  } catch (e: unknown) {
    const err = e as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('tax:read')
    error.value = e instanceof Error ? (e as Error).message : 'Failed to load declarations'
    declarations.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

function statusBadgeClass(status: string): string {
  const map: Record<string, string> = {
    draft: 'bg-zinc-100 text-zinc-500',
    filed: 'bg-sky-100 text-sky-700',
    partial: 'bg-amber-100 text-amber-700',
    paid: 'bg-green-50 text-primary',
    overdue: 'bg-red-100 text-red-700',
  }
  return map[status?.toLowerCase()] ?? 'bg-zinc-100 text-zinc-500'
}

function goToDetail(id: string) {
  router.push({ name: 'property-tax-declaration-detail', params: { id } })
}

onMounted(load)
watch([selectedYear, offset], load)
</script>

<template>
  <div class="relative max-w-7xl mx-auto">
    <LockOverlay permission="tax:read" />
    <PageHeader
      :title="t('tax.declarations', 'Tax declarations')"
      description="List of tax declarations with installment status."
      :breadcrumbs="breadcrumbItems"
    >
      <template #actions>
        <div class="flex items-center gap-3">
          <label for="decl-year" class="text-sm font-medium text-zinc-600">{{ t('tax.year', 'Year') }}:</label>
          <select
            id="decl-year"
            v-model.number="selectedYear"
            class="rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm text-zinc-900 focus:border-primary focus:outline-none focus:ring-2 focus:ring-primary/20"
          >
            <option
              v-for="y in [new Date().getFullYear(), new Date().getFullYear() - 1, new Date().getFullYear() - 2]"
              :key="y"
              :value="y"
            >
              {{ y }}
            </option>
          </select>
        </div>
      </template>
    </PageHeader>

    <div v-if="loading" class="flex items-center justify-center min-h-[200px]">
      <div class="h-10 w-10 animate-spin rounded-full border-4 border-zinc-200 border-t-primary" />
    </div>
    <div v-else-if="error" class="rounded-xl border border-red-200 bg-red-50 p-6 text-center">
      <p class="text-sm font-medium text-red-700">{{ error }}</p>
      <button
        type="button"
        @click="load"
        class="mt-3 rounded-lg bg-primary px-4 py-2 text-sm font-medium text-white hover:bg-primary-700"
      >
        {{ t('common.retry', 'Retry') }}
      </button>
    </div>
    <div v-else class="rounded-xl border border-zinc-100 bg-white shadow-sm overflow-hidden">
      <template v-if="declarations.length === 0">
        <div class="flex flex-col items-center justify-center py-16 text-center px-6">
          <Receipt class="h-12 w-12 text-zinc-400 mb-3" />
          <p class="text-sm font-medium text-zinc-500">{{ t('tax.noDeclarations', 'No declarations for this year') }}</p>
        </div>
      </template>
      <div v-else class="overflow-x-auto">
        <table class="w-full text-sm">
          <thead>
            <tr class="border-b border-zinc-100 bg-zinc-50 text-left">
              <th class="px-6 py-3 font-medium text-zinc-600">{{ t('tax.filingReference', 'Filing reference') }}</th>
              <th class="px-6 py-3 font-medium text-zinc-600">{{ t('tax.owner', 'Owner') }}</th>
              <th class="px-6 py-3 font-medium text-zinc-600">{{ t('tax.totalDue', 'Total due') }} <span class="text-zinc-400 font-normal normal-case">({{ declarations[0]?.total_due?.currency || 'XOF' }})</span></th>
              <th class="px-6 py-3 font-medium text-zinc-600">{{ t('tax.totalPaid', 'Total paid') }}</th>
              <th class="px-6 py-3 font-medium text-zinc-600">{{ t('tax.balance', 'Balance') }}</th>
              <th class="px-6 py-3 font-medium text-zinc-600">{{ t('common.status', 'Status') }}</th>
              <th class="px-6 py-3 w-10" />
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="d in declarations"
              :key="d.id"
              class="border-b border-zinc-100 hover:bg-zinc-50 transition-colors cursor-pointer"
              @click="goToDetail(d.id)"
            >
              <td class="px-6 py-3 font-medium text-zinc-900">{{ d.filing_reference || '—' }}</td>
              <td class="px-6 py-3 text-zinc-600">{{ d.owner_name || d.owner_code || '—' }}</td>
              <td class="px-6 py-3 tabular-nums text-zinc-900">{{ formatAmountFromObj(d.total_due) }}</td>
              <td class="px-6 py-3 tabular-nums text-primary">{{ formatAmountFromObj(d.total_paid) }}</td>
              <td class="px-6 py-3 tabular-nums text-zinc-600">{{ formatAmountFromObj(d.balance) }}</td>
              <td class="px-6 py-3">
                <span :class="['rounded-full px-2 py-0.5 text-xs font-medium', statusBadgeClass(d.status as string)]">
                  {{ d.status }}
                </span>
              </td>
              <td class="px-6 py-3" @click.stop>
                <router-link
                  :to="{ name: 'property-tax-declaration-detail', params: { id: d.id } }"
                  class="text-primary hover:underline"
                  :aria-label="$t('common.viewDetails')"
                >
                  <ChevronRight class="h-4 w-4" />
                </router-link>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-if="total > limit" class="flex items-center justify-between border-t border-zinc-100 px-6 py-3">
        <p class="text-xs text-zinc-500">{{ total }} {{ t('tax.totalDeclarations', 'declarations') }}</p>
        <div class="flex gap-2">
          <button
            type="button"
            :disabled="offset <= 0"
            class="rounded-lg border border-zinc-200 bg-white px-3 py-1.5 text-sm disabled:opacity-50"
            @click="offset = Math.max(0, offset - limit)"
          >
            {{ t('common.previous', 'Previous') }}
          </button>
          <button
            type="button"
            :disabled="offset + limit >= total"
            class="rounded-lg border border-zinc-200 bg-white px-3 py-1.5 text-sm disabled:opacity-50"
            @click="offset += limit"
          >
            {{ t('common.next', 'Next') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
