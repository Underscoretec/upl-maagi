<script setup lang="ts">
/**
 * The DGI receipts (quittances) of the agency: add them from their files (read from the DGI when they carry a QR
 * code), see which are read, to complete, received or verified, and open one to complete or verify it.
 */
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { PlusIcon } from '@heroicons/vue/24/outline'
import { DsBadge, DsButton, DsEmptyState, DsInput } from '@/shared/components/ds'
import SelectMenu from '@/shared/components/ui/SelectMenu.vue'
import FileDropZone from '@/shared/components/ui/FileDropZone.vue'
import { uploadFile } from '@/services/fileUploadService'
import propertyTaxApi, { type TaxAuthorityPost } from '@/services/propertyTaxApi'
import taxReceiptApi from '@/services/taxReceiptApi'
import { debounced, keepChosen, listTaxpayers, taxpayerAliases, type TaxpayerOption } from '@/services/taxStatementApi'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { titledName } from '@/utils/partyName'
import { useTaxPermissions } from '../composables/useTaxPermissions'
import { useTaxReceiptLive } from '../composables/useTaxReceiptLive'
import { useReadingPoll } from '../composables/useReadingPoll'
import { receiptErrorMessage } from '../utils/taxReceiptErrors'
import { statusBadge, type Receipt } from '../utils/taxReceipts'
import { useToast } from '@/composables/useToast'

const { t, te } = useI18n()
const router = useRouter()
const toast = useToast()
const { canManageTax } = useTaxPermissions()

const PAGE_SIZE = 20
const ACCEPT = '.pdf,.jpg,.jpeg,.png,application/pdf,image/jpeg,image/png'

const items = ref<Receipt[]>([])
const total = ref(0)
const page = ref(1)
const hasNext = ref(false)
const loading = ref(false)
const loadError = ref(false)
const posts = ref<TaxAuthorityPost[]>([])
const taxpayers = ref<TaxpayerOption[]>([])
const post = ref('')
const status = ref('')
const fileFilter = ref('')
const taxpayerId = ref('')
const dateFrom = ref('')
const dateTo = ref('')
const search = ref('')

const postOptions = computed(() => [{ value: '', label: t('tax.receipts.allPosts') }, ...posts.value.map((p) => ({ value: p.code, label: p.name ? `${p.code} · ${p.name}` : p.code }))])
const statusOptions = computed(() => [
  { value: '', label: t('tax.receipts.allStatuses') },
  ...(['reading', 'to_complete', 'received', 'verified'] as const).map((s) => ({ value: s, label: t(`tax.receipts.status.${s}`) }))
])
const fileOptions = computed(() => [
  { value: '', label: t('tax.receipts.allFiles') },
  { value: 'missing', label: t('tax.receipts.fileMissing') },
  { value: 'attached', label: t('tax.receipts.withFile') }
])
const taxpayerOptions = computed(() => [
  { value: '', label: t('tax.receipts.allTaxpayers') },
  ...taxpayers.value.map((p) => ({ value: p.profile_id, label: titledName(p.name, p.salutation, t), aliases: taxpayerAliases(p) }))
])
const onTaxpayerSearch = debounced((q: string) => {
  listTaxpayers(q)
    .then((list) => (taxpayers.value = keepChosen(list, taxpayers.value, taxpayerId.value)))
    .catch(() => undefined)
})
const onSearchInput = debounced((q: string) => {
  search.value = q
})
const searchText = ref('')
watch(searchText, (v) => onSearchInput(v))

async function load(quiet = false): Promise<void> {
  if (!quiet) loading.value = true
  loadError.value = false
  try {
    const res = await taxReceiptApi.list({
      accounting_post: post.value || undefined,
      status: status.value || undefined,
      file_missing: fileFilter.value ? fileFilter.value === 'missing' : undefined,
      taxpayer_profile_id: taxpayerId.value || undefined,
      date_from: dateFrom.value || undefined,
      date_to: dateTo.value || undefined,
      search: search.value.trim() || undefined,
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

watch([post, status, fileFilter, taxpayerId, dateFrom, dateTo, search], () => {
  page.value = 1
  void load()
})

// ── live: a receipt read from the DGI is settled ──
const live = useTaxReceiptLive(() => void load(true))
const anyReading = computed(() => items.value.some((r) => r.status === 'reading'))
useReadingPoll(anyReading, live.isConnected, () => load(true))

// ── add receipts from their files ──
interface Upload {
  key: number
  name: string
  state: 'uploading' | 'done' | 'failed'
  receiptId?: string
  error?: string
}
const uploads = ref<Upload[]>([])
let uploadSeq = 0

async function addFile(file: File): Promise<void> {
  const u: Upload = { key: ++uploadSeq, name: file.name, state: 'uploading' }
  uploads.value.unshift(u)
  const row = uploads.value[0]
  try {
    const fileId = (await uploadFile(file, { entityType: 'tax_receipt', category: 'financial_document' })).id
    const receipt = await taxReceiptApi.create({ file_id: fileId })
    row.state = 'done'
    row.receiptId = receipt.id
  } catch (err) {
    row.state = 'failed'
    row.error = receiptErrorMessage(err, t, te)
  }
}

async function addFiles(list: File[]): Promise<void> {
  if (list.length === 0) return
  await Promise.all(list.map(addFile))
  page.value = 1
  await load(true)
}

function open(id: string): void {
  void router.push({ name: 'property-tax-receipt', params: { id } })
}

function fmt(minor: number, currency: string): string {
  return formatMoney(fromMinorUnits(minor, currency), currency)
}

function payerLabel(r: Receipt): string {
  if (r.payer_name) return r.payer_name
  const p = taxpayers.value.find((x) => x.profile_id === r.taxpayer_profile_id)
  return p ? titledName(p.name, p.salutation, t) : '–'
}

onMounted(async () => {
  void load()
  taxpayers.value = await listTaxpayers().catch(() => [])
  posts.value = (await propertyTaxApi.getTaxAuthority().catch(() => null))?.accounting_posts ?? []
})
</script>

<template>
  <div class="space-y-6 p-6" data-testid="tax-receipts">
    <div class="flex flex-wrap items-start justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold text-ink">{{ t('tax.receipts.title') }}</h1>
        <p class="mt-1 text-sm text-secondary-600">{{ t('tax.receipts.subtitle') }}</p>
      </div>
      <DsButton v-if="canManageTax" data-testid="receipt-new" @click="router.push({ name: 'property-tax-receipt-new' })">
        <template #icon><PlusIcon class="h-5 w-5" aria-hidden="true" /></template>
        {{ t('tax.receipts.new') }}
      </DsButton>
    </div>

    <section v-if="canManageTax" class="space-y-3" :aria-label="t('tax.receipts.add.title')">
      <FileDropZone
        multiple
        :accept="ACCEPT"
        :max-size-mb="20"
        :label="t('tax.receipts.add.title')"
        :hint="t('tax.receipts.add.help')"
        :aria-label="t('tax.receipts.add.pick')"
        input-test-id="receipts-files"
        data-testid="receipts-dropzone"
        @files="(f) => void addFiles(f)"
      />
      <ul v-if="uploads.length" class="divide-y divide-line rounded-lg border border-line bg-white text-sm" aria-live="polite" data-testid="receipts-uploads">
        <li v-for="u in uploads" :key="u.key" class="flex flex-wrap items-center justify-between gap-2 px-4 py-2">
          <span class="min-w-0 truncate">{{ u.name }}</span>
          <span class="flex items-center gap-2">
            <span v-if="u.state === 'uploading'" class="text-secondary-600">{{ t('tax.receipts.add.uploading') }}</span>
            <span v-else-if="u.state === 'failed'" class="text-danger-700" role="alert">{{ u.error }}</span>
            <button v-else-if="u.receiptId" type="button" class="font-medium text-primary-700 hover:underline" @click="open(u.receiptId)">{{ t('tax.receipts.add.open') }}</button>
          </span>
        </li>
      </ul>
    </section>

    <div class="rounded-lg bg-white shadow" :class="{ 'opacity-60': loading }" :aria-busy="loading">
      <div class="flex flex-wrap items-end gap-3 border-b border-line px-4 py-3">
        <div class="w-56"><SelectMenu v-model="post" :options="postOptions" :aria-label="t('tax.receipts.post')" data-testid="receipts-filter-post" /></div>
        <div class="w-44"><SelectMenu v-model="status" :options="statusOptions" :aria-label="t('tax.receipts.statusLabel')" data-testid="receipts-filter-status" /></div>
        <div class="w-44"><SelectMenu v-model="fileFilter" :options="fileOptions" :aria-label="t('tax.receipts.fileFilter')" data-testid="receipts-filter-file" /></div>
        <div class="w-60"><SelectMenu v-model="taxpayerId" :options="taxpayerOptions" searchable :aria-label="t('tax.receipts.taxpayer')" :search-placeholder="t('tax.receipts.searchTaxpayer')" data-testid="receipts-filter-taxpayer" @search="onTaxpayerSearch" /></div>
        <label class="text-xs text-secondary-600">{{ t('tax.receipts.dateFrom') }}
          <DsInput v-model="dateFrom" type="date" size="sm" data-testid="receipts-filter-from" />
        </label>
        <label class="text-xs text-secondary-600">{{ t('tax.receipts.dateTo') }}
          <DsInput v-model="dateTo" type="date" size="sm" data-testid="receipts-filter-to" />
        </label>
        <label class="min-w-[10rem] flex-1 text-xs text-secondary-600">{{ t('tax.receipts.searchNumber') }}
          <DsInput v-model="searchText" size="sm" autocomplete="off" :placeholder="t('tax.receipts.number')" data-testid="receipts-search" />
        </label>
        <span class="ml-auto text-sm text-secondary-600" data-testid="receipts-total">{{ t('tax.receipts.count', { count: total }, total) }}</span>
      </div>

      <p v-if="loadError" class="p-6 text-sm text-danger-700" role="alert">{{ t('tax.receipts.loadError') }}</p>
      <DsEmptyState v-else-if="!loading && items.length === 0" :title="t('tax.receipts.emptyTitle')" :description="t('tax.receipts.emptyHint')" />
      <div v-else class="overflow-x-auto">
        <table class="min-w-full divide-y divide-line">
          <thead>
            <tr class="text-xs font-medium uppercase tracking-wider text-secondary-500">
              <th class="px-4 py-3 text-left">{{ t('tax.receipts.number') }}</th>
              <th class="px-4 py-3 text-left">{{ t('tax.receipts.date') }}</th>
              <th class="px-4 py-3 text-left">{{ t('tax.receipts.post') }}</th>
              <th class="px-4 py-3 text-left">{{ t('tax.receipts.payer') }}</th>
              <th class="px-4 py-3 text-right">{{ t('tax.receipts.amount') }}</th>
              <th class="px-4 py-3 text-right">{{ t('tax.receipts.linesTotal') }}</th>
              <th class="px-4 py-3 text-left">{{ t('tax.receipts.statusLabel') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-line">
            <tr v-for="r in items" :key="r.id" class="cursor-pointer hover:bg-secondary-50" :data-testid="`receipt-row-${r.id}`" @click="open(r.id)">
              <td class="px-4 py-3 text-sm font-medium">
                <router-link :to="{ name: 'property-tax-receipt', params: { id: r.id } }" class="text-ink hover:text-primary-700" @click.stop>{{ r.number || t('tax.receipts.noNumber') }}</router-link>
              </td>
              <td class="px-4 py-3 text-sm">{{ formatCalendarDate(r.receipt_date) }}</td>
              <td class="px-4 py-3 text-sm">{{ r.accounting_post || '–' }}</td>
              <td class="px-4 py-3 text-sm">{{ payerLabel(r) }}</td>
              <td class="px-4 py-3 text-right text-sm tabular-nums">{{ r.amount > 0 ? fmt(r.amount, r.currency) : '–' }}</td>
              <td class="px-4 py-3 text-right text-sm tabular-nums">
                {{ fmt(r.lines_total, r.currency) }}
                <span v-if="r.gap !== 0 && r.line_count > 0" class="block text-xs text-warning-700">{{ t('tax.receipts.gap', { amount: fmt(Math.abs(r.gap), r.currency) }) }}</span>
              </td>
              <td class="px-4 py-3 text-sm">
                <div class="flex flex-wrap gap-1">
                  <DsBadge :tone="statusBadge(r).tone" size="sm" :data-testid="`receipt-status-${r.id}`">{{ t(`tax.receipts.status.${statusBadge(r).key}`) }}</DsBadge>
                  <DsBadge v-if="r.file_missing" tone="warning" size="sm">{{ t('tax.receipts.fileMissing') }}</DsBadge>
                </div>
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
