<template>
  <div data-testid="advances-tab">
    <!-- Summary -->
    <div class="grid grid-cols-2 md:grid-cols-5 gap-4 mb-6" data-testid="advance-stats">
      <div class="bg-white rounded-lg border p-4">
        <p class="text-2xl font-bold text-amber-600" data-testid="total-outstanding">{{ minor(stats?.total_outstanding) }}</p>
        <p class="text-sm text-gray-500">{{ t('owner.advances.page.totalOutstanding') }}</p>
      </div>
      <div v-for="b in buckets" :key="b.key" class="bg-white rounded-lg border p-4">
        <p class="text-2xl font-bold text-gray-900">{{ minor(b.value) }}</p>
        <p class="text-sm text-gray-500">{{ t(`owner.advances.page.buckets.${b.key}`) }}</p>
      </div>
    </div>

    <!-- Filters -->
    <div class="bg-white rounded-lg border p-4 mb-6">
      <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1" for="advance-status-filter">{{ t('owner.advances.table.status') }}</label>
          <select id="advance-status-filter" v-model="status" class="input w-full" data-testid="advance-status-filter">
            <option value="">{{ t('owner.advances.page.allStatuses') }}</option>
            <option v-for="s in ADVANCE_STATUSES" :key="s" :value="s">{{ statusLabel(s) }}</option>
          </select>
        </div>
        <OwnerSearchPicker v-model="ownerId" :label="t('owner.advances.table.owner')" input-id="advance-owner-filter" />
      </div>
      <div class="mt-2 text-right">
        <button type="button" class="text-sm text-primary-600 hover:text-primary-800 underline" data-testid="advance-clear-filters" @click="clearFilters">
          {{ t('owner.advances.page.clearFilters') }}
        </button>
      </div>
    </div>

    <!-- Loading -->
    <div v-if="loading && advances.length === 0" class="text-center py-12">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600 mx-auto"></div>
      <p class="mt-4 text-gray-600">{{ t('common.loading') }}</p>
    </div>

    <!-- Error -->
    <div v-else-if="loadError" class="text-center py-12 bg-white rounded-lg border">
      <ExclamationTriangleIcon class="h-12 w-12 text-red-400 mx-auto mb-4" />
      <p class="text-gray-600 mb-4" role="alert" data-testid="advances-load-error">{{ loadError }}</p>
      <button type="button" class="btn-outline" @click="load">{{ t('common.retry') }}</button>
    </div>

    <div v-else>
      <div class="bg-white rounded-lg border overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200" :aria-label="t('owner.advances.page.title')" data-testid="advances-table">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('owner.advances.table.date') }}</th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('owner.advances.table.owner') }}</th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('owner.advances.table.reason') }}</th>
              <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('owner.advances.table.amount') }}</th>
              <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('owner.advances.table.outstanding') }}</th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('owner.advances.table.status') }}</th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('owner.advances.table.recoveryStart') }}</th>
              <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('common.actionsTitle') }}</th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr v-if="advances.length === 0">
              <td colspan="8">
                <div class="text-center py-16" data-testid="advances-empty">
                  <BanknotesIcon class="h-16 w-16 text-gray-300 mx-auto mb-4" aria-hidden="true" />
                  <h3 class="text-lg font-medium text-gray-900 mb-2">{{ t('owner.advances.page.emptyTitle') }}</h3>
                  <p class="text-gray-500">{{ t('owner.advances.page.emptyHint') }}</p>
                </div>
              </td>
            </tr>
            <tr
              v-for="a in advances"
              :key="a.id"
              class="hover:bg-gray-50 cursor-pointer transition-colors"
              data-testid="advance-row"
              @click="selected = a"
            >
              <td class="px-4 py-3 text-sm text-gray-600 whitespace-nowrap">{{ formatTimestamp(a.requested_at) }}</td>
              <td class="px-4 py-3 text-sm font-medium text-gray-900 whitespace-nowrap" data-testid="advance-owner">
                {{ titledName(a.owner_name, a.owner_salutation, t) || t('owner.advances.table.unknownOwner') }}
              </td>
              <td class="px-4 py-3">
                <div class="text-sm text-gray-900 truncate max-w-xs" :title="advanceReason(a)">{{ advanceReason(a) }}</div>
                <div class="mt-0.5 text-xs text-gray-500">{{ kindLabel(a.kind) }} &middot; {{ fundingLabel(a.funding_source) }}</div>
              </td>
              <td class="px-4 py-3 text-sm text-gray-900 text-right whitespace-nowrap">{{ money(a.principal_amount) }}</td>
              <td class="px-4 py-3 text-sm font-medium text-gray-900 text-right whitespace-nowrap">{{ money(a.outstanding_amount) }}</td>
              <td class="px-4 py-3 whitespace-nowrap">
                <span :class="['inline-flex px-2 py-1 text-xs font-semibold rounded-full', statusClass(a.status)]">{{ statusLabel(a.status) }}</span>
              </td>
              <td class="px-4 py-3 text-sm text-gray-600 whitespace-nowrap">{{ recoveryLabel(a.recovery_start) }}</td>
              <td class="px-4 py-3 text-right" @click.stop>
                <div class="flex items-center justify-end gap-2">
                  <button
                    v-if="canAct && a.status === 'requested'"
                    type="button"
                    class="btn-primary text-xs"
                    data-testid="advance-review"
                    @click="selected = a"
                  >
                    {{ t('owner.advances.actions.review') }}
                  </button>
                  <button
                    type="button"
                    class="p-1.5 text-gray-400 hover:text-primary-600 rounded-md hover:bg-gray-100 transition-colors"
                    :title="t('common.view')"
                    :aria-label="t('common.view')"
                    data-testid="advance-view"
                    @click="selected = a"
                  >
                    <EyeIcon class="h-4 w-4" aria-hidden="true" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <ListPagination v-model:page="page" :total="total" :limit="limit" />
    </div>

    <AdvanceDetailDrawer :advance="selected" :can-act="canAct" @close="selected = null" @changed="onChanged" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { BanknotesIcon, ExclamationTriangleIcon, EyeIcon } from '@heroicons/vue/24/outline'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatTimestamp } from '@/utils/date'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { ownerAdvanceApi, type AdvanceStatistics, type MinorMoney, type MoneyResponse, type OwnerAdvance } from '@/services/ownerAdvanceApi'
import { advanceErrorMessage } from '@/features/owners/utils/advanceErrors'
import ListPagination from '@/components/common/ListPagination.vue'
import OwnerSearchPicker from '@/features/financial/components/OwnerSearchPicker.vue'
import AdvanceDetailDrawer from './AdvanceDetailDrawer.vue'
import { ADVANCE_STATUSES, useAdvanceLabels } from './useAdvanceLabels'

const emit = defineEmits<{ (e: 'changed'): void }>()

const { t, te } = useI18n()
const { hasPermission } = useRolePermissions()
const { advanceReason, statusClass, statusLabel, kindLabel, fundingLabel, recoveryLabel } = useAdvanceLabels()
const canAct = computed(() => hasPermission('financial', 'update'))

const limit = 25
const page = ref(1)
const total = ref(0)
const status = ref('')
const ownerId = ref('')
const advances = ref<OwnerAdvance[]>([])
const stats = ref<AdvanceStatistics | null>(null)
const loading = ref(false)
const loadError = ref('')
const selected = ref<OwnerAdvance | null>(null)

const buckets = computed(() => [
  { key: 'bucket_0_30', value: stats.value?.bucket_0_30 },
  { key: 'bucket_31_60', value: stats.value?.bucket_31_60 },
  { key: 'bucket_61_90', value: stats.value?.bucket_61_90 },
  { key: 'bucket_90_plus', value: stats.value?.bucket_90_plus },
])

function minor(m: MinorMoney | undefined): string {
  if (!m) return '-'
  return formatMoney(fromMinorUnits(m.amount, m.currency), m.currency)
}
function money(m: MoneyResponse | null | undefined): string {
  return m ? formatMoney(m.amount_major ?? m.amount, m.currency) : '-'
}

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const res = await ownerAdvanceApi.listAll({
      status: status.value || undefined,
      owner_id: ownerId.value || undefined,
      page: page.value,
      limit,
    })
    advances.value = res.items ?? []
    total.value = res.total
  } catch (err) {
    advances.value = []
    total.value = 0
    loadError.value = advanceErrorMessage(t, te, err)
  } finally {
    loading.value = false
  }
}

async function loadStats() {
  try {
    stats.value = await ownerAdvanceApi.statistics()
  } catch {
    stats.value = null
  }
}

function clearFilters() {
  status.value = ''
  ownerId.value = ''
}

/** Called by the page after a new advance is recorded. */
async function reload() {
  await Promise.all([load(), loadStats()])
}
defineExpose({ reload })

async function onChanged() {
  await Promise.all([load(), loadStats()])
  // Keep the drawer on the same advance, now refreshed.
  if (selected.value) selected.value = advances.value.find((a) => a.id === selected.value?.id) ?? null
  emit('changed')
}

watch([status, ownerId], () => {
  if (page.value !== 1) page.value = 1
  else load()
})
watch(page, load)

onMounted(() => {
  load()
  loadStats()
})
</script>
