<!--
  OwnerStatementPreview — an owner's statement for any period, computed now
  (nothing saved): the totals, then the statement template itself (marked
  PREVIEW). View PDF opens the PDF in place, with Download (as for renter
  account statements); the PDF can also be emailed, and a whole calendar month
  saved as that month's statement (the review rules then apply).
-->
<template>
  <div class="space-y-5" data-testid="owner-statement-preview">
    <div class="flex flex-wrap items-end gap-3">
      <div class="flex flex-col gap-1">
        <label :for="`${uid}-from`" class="text-sm text-gray-600">{{ t('ownerStatements.preview.from') }}</label>
        <input :id="`${uid}-from`" v-model="start" type="date" class="h-11 rounded-md border border-gray-300 px-3 text-sm" data-testid="preview-start" />
      </div>
      <div class="flex flex-col gap-1">
        <label :for="`${uid}-to`" class="text-sm text-gray-600">{{ t('ownerStatements.preview.to') }}</label>
        <input :id="`${uid}-to`" v-model="end" type="date" class="h-11 rounded-md border border-gray-300 px-3 text-sm" data-testid="preview-end" />
      </div>
      <div class="flex flex-wrap gap-2">
        <button v-for="s in shortcuts" :key="s.key" type="button" class="h-11 rounded-full border border-gray-300 bg-white px-4 text-sm text-gray-700 hover:bg-gray-50" @click="applyShortcut(s.key)">
          {{ s.label }}
        </button>
      </div>
    </div>

    <p v-if="periodError" class="text-sm text-red-700" role="alert">{{ periodError }}</p>
    <p v-if="notice" class="rounded-md border border-green-200 bg-green-50 px-4 py-3 text-sm text-green-800" role="status" data-testid="preview-notice">{{ notice }}</p>
    <p v-if="error" class="rounded-md border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700" role="alert" data-testid="preview-error">{{ error }}</p>

    <div v-if="loading && !preview" class="flex justify-center py-12">
      <div class="h-10 w-10 animate-spin rounded-full border-b-2 border-primary-600"></div>
    </div>

    <template v-else-if="preview">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-3">
          <span class="rounded-full bg-yellow-100 px-3 py-1 text-xs font-semibold text-yellow-800">{{ t('ownerStatements.preview.badge') }}</span>
          <span class="text-sm text-gray-700">{{ periodLabel }}</span>
        </div>
        <div class="flex flex-wrap gap-2">
          <button type="button" :class="outline" :disabled="busy || !html" data-testid="preview-print" @click="printPreview">
            <PrinterIcon class="mr-2 h-5 w-5" aria-hidden="true" />{{ t('documents.preview.printOrSave') }}
          </button>
          <button type="button" :class="outline" :disabled="busy" data-testid="preview-view-pdf" @click="viewPdf">
            <DocumentTextIcon class="mr-2 h-5 w-5" aria-hidden="true" />{{ t('ownerStatements.preview.viewPdf') }}
          </button>
          <button type="button" :class="outline" :disabled="busy" data-testid="preview-email" @click="email">
            <PaperAirplaneIcon class="mr-2 h-5 w-5" aria-hidden="true" />{{ t('ownerStatements.preview.email') }}
          </button>
          <button v-if="wholeMonth" type="button" class="btn-primary" :disabled="busy" data-testid="preview-save" @click="saveMonth">
            {{ t('ownerStatements.preview.saveMonth', { month: monthLabel }) }}
          </button>
        </div>
      </div>

      <div class="grid grid-cols-2 gap-3 md:grid-cols-4">
        <div v-for="k in totals" :key="k.key" class="rounded-lg border bg-white px-4 py-3" :class="k.key === 'net' ? 'border-green-200 bg-green-50' : 'border-gray-200'">
          <div class="text-xs text-gray-500">{{ k.label }}</div>
          <div class="text-lg font-bold tabular-nums" :class="k.key === 'net' ? 'text-green-800' : 'text-gray-900'" :data-testid="`preview-total-${k.key}`">{{ k.value }}</div>
        </div>
      </div>

      <!-- The statement template itself, as the owner will receive it (marked PREVIEW). -->
      <div class="overflow-hidden rounded-lg border border-gray-200 bg-white">
        <div v-if="htmlLoading" class="flex justify-center py-12">
          <div class="h-8 w-8 animate-spin rounded-full border-b-2 border-primary-600"></div>
        </div>
        <p v-else-if="htmlError" class="px-4 py-6 text-sm text-red-700" role="alert">{{ htmlError }}</p>
        <iframe
          v-else-if="html"
          :srcdoc="html"
          sandbox=""
          :title="t('ownerStatements.preview.title')"
          class="block h-[1100px] w-full bg-white"
          data-testid="preview-template"
        ></iframe>
      </div>
      <p class="text-xs text-gray-500">{{ t('ownerStatements.preview.hint') }}</p>
    </template>

    <AvisPreviewModal
      :visible="pdfVisible"
      :title="pdfTitle"
      :filename="pdfFilename"
      :loader="pdfLoader"
      :error-text="t('ownerStatements.preview.pdfFailed')"
      @close="pdfVisible = false"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { DocumentTextIcon, PaperAirplaneIcon, PrinterIcon } from '@heroicons/vue/24/outline'
import { printHtml } from '@/utils/printHtml'
import AvisPreviewModal from '@/features/financial/components/AvisPreviewModal.vue'
import { ownerStatementsService, type PreviewRange } from '@/services/ownerStatementsService'
import type { OwnerStatementPreview } from '@/types/ownerPortal'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate, formatMonthYear } from '@/utils/date'
import { debounce } from '@/utils/debounce'
import { statementErrorMessage, statementStatusLabel } from '@/features/owners/utils/ownerStatementLabels'

const props = defineProps<{ ownerId: string; initialStart?: string; initialEnd?: string; autoload?: boolean }>()
const emit = defineEmits<{ (e: 'saved'): void; (e: 'range', range: PreviewRange): void }>()
const { t, locale } = useI18n()
const uid = `osp-${Math.random().toString(36).slice(2, 8)}`
const outline = 'inline-flex h-11 items-center rounded-md border border-gray-300 bg-white px-4 text-sm font-medium text-gray-800 hover:bg-gray-50 disabled:opacity-50'

function iso(d: Date): string {
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}
function monthBounds(d: Date): PreviewRange {
  return { start: iso(new Date(d.getFullYear(), d.getMonth(), 1)), end: iso(new Date(d.getFullYear(), d.getMonth() + 1, 0)) }
}

const thisMonth = monthBounds(new Date())
const start = ref(props.initialStart || thisMonth.start)
const end = ref(props.initialEnd || thisMonth.end)
const preview = ref<OwnerStatementPreview | null>(null)
const html = ref('')
const loading = ref(false)
const htmlLoading = ref(false)
const htmlError = ref('')
const busy = ref(false)
const error = ref('')
const notice = ref('')

const pdfVisible = ref(false)
const pdfLoader = ref<(() => Promise<Blob>) | null>(null)

const periodError = computed(() => (start.value && end.value && start.value > end.value ? t('ownerStatements.preview.invalidPeriod') : ''))
const range = computed<PreviewRange>(() => ({ start: start.value, end: end.value }))

/** The range is exactly one calendar month: it can be saved as that month's statement. */
const wholeMonth = computed(() => {
  const s = new Date(`${start.value}T00:00:00`)
  if (Number.isNaN(s.getTime()) || s.getDate() !== 1) return false
  return monthBounds(s).end === end.value
})
const monthLabel = computed(() => formatMonthYear(`${start.value}T00:00:00Z`))
// The period in the reader's language (the server's label is French).
const periodLabel = computed(() =>
  wholeMonth.value ? monthLabel.value : `${formatCalendarDate(start.value)} – ${formatCalendarDate(end.value)}`)
const pdfTitle = computed(() => `${t('ownerStatements.preview.title')} — ${periodLabel.value}`)
const pdfFilename = computed(() => `statement-preview-${start.value}-${end.value}`)

const shortcuts = computed(() => [
  { key: 'this', label: t('ownerStatements.preview.thisMonth') },
  { key: 'last', label: t('ownerStatements.preview.lastMonth') },
  { key: 'ytd', label: t('ownerStatements.preview.yearToDate') },
])
function applyShortcut(key: string) {
  const now = new Date()
  const r = key === 'last' ? monthBounds(new Date(now.getFullYear(), now.getMonth() - 1, 1))
    : key === 'ytd' ? { start: `${now.getFullYear()}-01-01`, end: iso(now) }
    : monthBounds(now)
  start.value = r.start
  end.value = r.end
}

function money(m: { amount: number; currency: string }): string {
  return formatMoney(fromMinorUnits(m.amount, m.currency), m.currency)
}

const totals = computed(() => {
  const p = preview.value
  if (!p) return []
  return [
    { key: 'gross', label: t('ownerStatements.preview.rentCollected'), value: money(p.totals.gross_rental_income) },
    { key: 'commission', label: t('ownerStatements.preview.commission'), value: money(p.totals.agency_commission) },
    { key: 'expenses', label: t('ownerStatements.preview.expenses'), value: money(p.totals.total_expenses) },
    { key: 'net', label: t('ownerStatements.preview.netDue'), value: money(p.totals.net_amount) },
  ]
})

async function loadTemplate() {
  htmlLoading.value = true
  htmlError.value = ''
  try {
    html.value = await ownerStatementsService.previewHtml(props.ownerId, range.value, locale.value)
  } catch {
    html.value = ''
    htmlError.value = t('ownerStatements.preview.templateError')
  } finally {
    htmlLoading.value = false
  }
}

async function load() {
  if (periodError.value || !start.value || !end.value) return
  loading.value = true
  error.value = ''
  notice.value = ''
  emit('range', range.value)
  loadTemplate()
  try {
    preview.value = await ownerStatementsService.preview(props.ownerId, range.value)
  } catch (err) {
    preview.value = null
    error.value = statementErrorMessage(t, err)
  } finally {
    loading.value = false
  }
}
// Changing the period refreshes the preview (no button to press).
const reload = debounce(load, 400)
watch([start, end], () => reload())

// Printing the on-screen preview uses the browser (it can also save as PDF);
// "View PDF" still renders the server PDF.
async function printPreview() {
  if (!html.value) return
  error.value = ''
  try {
    await printHtml(html.value)
  } catch {
    error.value = t('documents.preview.printFailed')
  }
}

function viewPdf() {
  const r = { ...range.value }
  pdfLoader.value = () => ownerStatementsService.previewPdf(props.ownerId, r, locale.value)
  pdfVisible.value = true
}

async function email() {
  busy.value = true
  error.value = ''
  notice.value = ''
  try {
    await ownerStatementsService.emailPreview(props.ownerId, range.value, locale.value)
    notice.value = t('ownerStatements.preview.emailed')
  } catch (err) {
    error.value = statementErrorMessage(t, err)
  } finally {
    busy.value = false
  }
}

async function saveMonth() {
  busy.value = true
  error.value = ''
  notice.value = ''
  try {
    const saved = await ownerStatementsService.generateForOwner(props.ownerId, range.value)
    notice.value = t('ownerStatements.preview.saved', { status: statementStatusLabel(t, saved.status) })
    emit('saved')
  } catch (err) {
    error.value = statementErrorMessage(t, err)
  } finally {
    busy.value = false
  }
}

watch(() => props.ownerId, () => { preview.value = null; html.value = ''; load() })
onMounted(() => { if (props.autoload !== false) load() })
</script>
