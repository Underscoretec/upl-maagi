<script setup lang="ts">
/** The DGI account statements recorded for the agency's taxpayers, with their state and the differences they left. */
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { PlusIcon } from '@heroicons/vue/24/outline'
import { DsBadge, DsButton, DsEmptyState } from '@/shared/components/ds'
import SelectMenu from '@/shared/components/ui/SelectMenu.vue'
import taxStatementApi, { debounced, keepChosen, listTaxpayers, taxpayerAliases, type TaxpayerOption } from '@/services/taxStatementApi'
import { formatDateTime } from '@/utils/date'
import { titledName } from '@/utils/partyName'
import { useTaxPermissions } from '../composables/useTaxPermissions'
import type { Statement } from '../utils/taxStatements'

const { t, locale } = useI18n()
const router = useRouter()
const { canManageTax } = useTaxPermissions()

const PAGE_SIZE = 20
const items = ref<Statement[]>([])
const total = ref(0)
const page = ref(1)
const hasNext = ref(false)
const loading = ref(false)
const loadError = ref(false)
const taxpayers = ref<TaxpayerOption[]>([])
const taxpayerId = ref('')
const status = ref('')
const fileFilter = ref('')

const taxpayerOptions = computed(() => [
  { value: '', label: t('tax.statements.allTaxpayers') },
  ...taxpayers.value.map((p) => ({ value: p.profile_id, label: titledName(p.name, p.salutation, t), aliases: taxpayerAliases(p) }))
])
// The server searches the taxpayers by the owner's name or code; the chosen one stays in the list.
const onTaxpayerSearch = debounced((q: string) => {
  listTaxpayers(q)
    .then((list) => (taxpayers.value = keepChosen(list, taxpayers.value, taxpayerId.value)))
    .catch(() => undefined)
})
const statusOptions = computed(() => [
  { value: '', label: t('tax.statements.allStatuses') },
  { value: 'draft', label: t('tax.statements.status.draft') },
  { value: 'recorded', label: t('tax.statements.status.recorded') }
])

const fileOptions = computed(() => [
  { value: '', label: t('tax.statements.allFiles') },
  { value: 'missing', label: t('tax.statements.fileMissing') },
  { value: 'attached', label: t('tax.statements.withFile') }
])

async function load(): Promise<void> {
  loading.value = true
  loadError.value = false
  try {
    const res = await taxStatementApi.list({
      taxpayer_profile_id: taxpayerId.value || undefined,
      status: (status.value as 'draft' | 'recorded' | '') || undefined,
      file_missing: fileFilter.value ? fileFilter.value === 'missing' : undefined,
      page: page.value,
      page_size: PAGE_SIZE
    })
    items.value = res.items
    total.value = res.total
    hasNext.value = res.has_next
  } catch {
    loadError.value = true
  } finally {
    loading.value = false
  }
}

watch([taxpayerId, status, fileFilter], () => {
  page.value = 1
  void load()
})

function open(id: string): void {
  void router.push({ name: 'property-tax-statement', params: { id } })
}

onMounted(async () => {
  void load()
  taxpayers.value = await listTaxpayers().catch(() => [])
})
</script>

<template>
  <div class="space-y-6 p-6" data-testid="tax-statements">
    <div class="flex flex-wrap items-start justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold text-ink">{{ t('tax.statements.title') }}</h1>
        <p class="mt-1 text-sm text-secondary-600">{{ t('tax.statements.subtitle') }}</p>
      </div>
      <DsButton v-if="canManageTax" data-testid="statement-new" @click="router.push({ name: 'property-tax-statement-new' })">
        <template #icon><PlusIcon class="h-5 w-5" aria-hidden="true" /></template>
        {{ t('tax.statements.new') }}
      </DsButton>
    </div>

    <div class="rounded-lg bg-white shadow" :class="{ 'opacity-60': loading }" :aria-busy="loading">
      <div class="flex flex-wrap items-center gap-3 border-b border-line px-4 py-3">
        <div class="w-64"><SelectMenu v-model="taxpayerId" :options="taxpayerOptions" searchable :aria-label="t('tax.statements.taxpayer')" :search-placeholder="t('tax.statements.searchTaxpayer')" data-testid="statements-filter-taxpayer" @search="onTaxpayerSearch" /></div>
        <div class="w-48"><SelectMenu v-model="status" :options="statusOptions" :aria-label="t('tax.statements.statusLabel')" data-testid="statements-filter-status" /></div>
        <div class="w-48"><SelectMenu v-model="fileFilter" :options="fileOptions" :aria-label="t('tax.statements.fileFilter')" data-testid="statements-filter-file" /></div>
        <span class="ml-auto text-sm text-secondary-600" data-testid="statements-total">{{ t('tax.statements.count', { count: total }, total) }}</span>
      </div>

      <p v-if="loadError" class="p-6 text-sm text-danger-700" role="alert">{{ t('tax.statements.loadError') }}</p>
      <DsEmptyState v-else-if="!loading && items.length === 0" :title="t('tax.statements.emptyTitle')" :description="t('tax.statements.emptyHint')" />
      <div v-else class="overflow-x-auto">
        <table class="min-w-full divide-y divide-line">
          <thead>
            <tr class="text-xs font-medium uppercase tracking-wider text-secondary-500">
              <th class="px-4 py-3 text-left">{{ t('tax.statements.taxpayer') }}</th>
              <th class="px-4 py-3 text-left">{{ t('tax.statements.statementAt') }}</th>
              <th class="px-4 py-3 text-left">{{ t('tax.statements.statusLabel') }}</th>
              <th class="px-4 py-3 text-right">{{ t('tax.statements.rowCount') }}</th>
              <th class="px-4 py-3 text-right">{{ t('tax.statements.differenceCount') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-line">
            <tr v-for="s in items" :key="s.id" class="cursor-pointer hover:bg-secondary-50" :data-testid="`statement-list-row-${s.id}`" @click="open(s.id)">
              <td class="px-4 py-3 text-sm font-medium">
                <router-link :to="{ name: 'property-tax-statement', params: { id: s.id } }" class="text-ink hover:text-primary-700" @click.stop>{{ s.owner_name || t('tax.statements.unnamedTaxpayer') }}</router-link>
              </td>
              <td class="px-4 py-3 text-sm">{{ formatDateTime(s.statement_at, locale) }}</td>
              <td class="px-4 py-3 text-sm">
                <div class="flex flex-wrap gap-1">
                  <DsBadge :tone="s.status === 'recorded' ? 'success' : 'neutral'" size="sm">{{ t(`tax.statements.status.${s.status}`) }}</DsBadge>
                  <DsBadge v-if="s.status === 'recorded' && s.file_missing" tone="warning" size="sm" :data-testid="`statement-file-missing-${s.id}`">{{ t('tax.statements.fileMissing') }}</DsBadge>
                </div>
              </td>
              <td class="px-4 py-3 text-right text-sm tabular-nums">{{ s.row_count }}</td>
              <td class="px-4 py-3 text-right text-sm tabular-nums">
                <DsBadge v-if="s.status === 'recorded' && s.difference_count > 0" tone="warning" size="sm">{{ s.difference_count }}</DsBadge>
                <span v-else class="text-secondary-400">{{ s.status === 'recorded' ? '0' : '–' }}</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div v-if="page > 1 || hasNext" class="flex items-center justify-end gap-2 border-t border-line px-4 py-3">
        <DsButton variant="secondary" size="sm" :disabled="page <= 1" @click="page--; load()">{{ t('tax.statements.previous') }}</DsButton>
        <DsButton variant="secondary" size="sm" :disabled="!hasNext" @click="page++; load()">{{ t('tax.statements.next') }}</DsButton>
      </div>
    </div>
  </div>
</template>
