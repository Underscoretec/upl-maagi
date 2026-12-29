<!--
  TaxOwnerReportPanel — the owner's tax report and the document pack (property tax redesign P0.5c), on a taxpayer's
  documents page. The report is read live for a year: totals, each tax file with what remains and why, the money set
  aside, the next due dates. The agent prints it (the agency's tax statement template) or sends it to the owner, and
  sees the reports already sent (quarterly, twice a year for companies). The document pack downloads the files held
  for chosen years and kinds, with a contents list of what is missing and why.
-->
<template>
  <section class="rounded-lg bg-white p-4 shadow sm:p-6" data-testid="owner-report-panel">
    <div class="flex flex-wrap items-start justify-between gap-3">
      <div>
        <h2 class="text-lg font-medium text-ink">{{ t('tax.ownerReport.title') }}</h2>
        <p class="mt-0.5 text-sm text-secondary-600">{{ t('tax.ownerReport.help') }}</p>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <label for="owner-report-year" class="text-sm text-secondary-600">{{ t('tax.ownerReport.year') }}</label>
        <select id="owner-report-year" v-model.number="year" class="rounded-md border-gray-300 text-sm" data-testid="owner-report-year">
          <option v-for="y in years" :key="y" :value="y">{{ y }}</option>
        </select>
        <DsButton size="sm" variant="secondary" :loading="working === 'print'" :disabled="!hasFiles" data-testid="owner-report-print" @click="print(false)">
          {{ t('tax.ownerReport.print') }}
        </DsButton>
        <DsButton v-if="canManageTax" size="sm" :disabled="!hasFiles" data-testid="owner-report-send" @click="sendOpen = true">
          {{ t('tax.ownerReport.send') }}
        </DsButton>
        <DsButton size="sm" variant="secondary" data-testid="document-pack-open" @click="openPack">{{ t('tax.ownerReport.pack.open') }}</DsButton>
      </div>
    </div>

    <p v-if="loadError" class="mt-3 rounded-md bg-danger-50 p-3 text-sm text-danger-700" role="alert">{{ t('tax.ownerReport.loadError') }}</p>
    <p v-else-if="view && !hasFiles" class="mt-3 text-sm text-secondary-500" data-testid="owner-report-empty">{{ t('tax.ownerReport.noFiles', { year }) }}</p>

    <template v-else-if="view">
      <dl class="mt-4 grid grid-cols-2 gap-3 text-sm sm:grid-cols-4" data-testid="owner-report-totals">
        <div v-for="k in TOTALS" :key="k" class="rounded-md bg-gray-50 p-3">
          <dt class="text-xs text-secondary-500">{{ t(`tax.ownerReport.totals.${k}`) }}</dt>
          <dd class="mt-1 font-semibold tabular-nums text-ink" :data-testid="`owner-report-total-${k}`">{{ money(view.report.totals[k]) }}</dd>
        </div>
      </dl>
      <p class="mt-2 text-sm text-secondary-700">
        {{ t('tax.ownerReport.reserve', { amount: money(view.report.reserve_available) }) }}
        <span v-if="view.report.set_aside_total"> · {{ t('tax.ownerReport.setAside', { amount: money(view.report.set_aside_total) }) }}</span>
      </p>
      <ul class="mt-3 divide-y divide-line text-sm">
        <li v-for="f in view.report.files" :key="f.dossier_id" class="py-2" :data-testid="`owner-report-file-${f.dossier_id}`">
          <div class="flex flex-wrap items-baseline justify-between gap-2">
            <span class="font-medium text-ink">{{ f.asset_label }}<span v-if="f.properties" class="font-normal text-secondary-500"> · {{ f.properties }}</span></span>
            <span class="tabular-nums text-secondary-700">
              {{ money(f.assessed) }}<span v-if="f.estimated" class="text-xs text-secondary-500"> ({{ t('tax.ownerReport.estimated') }})</span>
              · {{ t('tax.ownerReport.remaining', { amount: money(f.remaining) }) }}
            </span>
          </div>
          <p v-if="f.catch_up_amount > 0" class="mt-1 text-xs font-medium text-amber-800">
            {{ t('tax.catchUp.nextShort', { amount: money(f.catch_up_amount), date: f.catch_up_date ? formatCalendarDate(f.catch_up_date) : '' }) }}
          </p>
          <ul v-if="f.reasons.length" class="mt-1 list-disc pl-5 text-xs text-warning-800">
            <li v-for="r in f.reasons" :key="r">{{ te(`tax.register.reasons.${r}`) ? t(`tax.register.reasons.${r}`) : r }}</li>
          </ul>
          <p v-if="f.owner_note" class="mt-1 text-xs text-secondary-600">{{ t('tax.ownerReport.note', { note: f.owner_note }) }}</p>
        </li>
      </ul>

      <div v-if="view.history.length" class="mt-4">
        <h3 class="text-xs font-medium uppercase tracking-wider text-secondary-500">{{ t('tax.ownerReport.history') }}</h3>
        <ul class="mt-1 divide-y divide-line text-sm">
          <li v-for="h in view.history" :key="h.id" class="flex flex-wrap items-center justify-between gap-2 py-2" :data-testid="`owner-report-history-${h.id}`">
            <span>
              {{ h.trigger === 'schedule' ? t('tax.ownerReport.scheduled', { period: h.period_key }) : t('tax.ownerReport.onDemand') }}
              · {{ formatCalendarDate(h.created_at) }}
              <span class="block text-xs text-secondary-500">
                {{ h.sent_at ? t('tax.ownerReport.sentTo', { to: h.sent_to, date: formatCalendarDate(h.sent_at) }) : t('tax.ownerReport.notSent') }}
              </span>
            </span>
            <button v-if="h.document_id" type="button" class="text-sm font-medium text-primary-700 hover:underline" @click="openRecord(h.id)">
              {{ t('tax.ownerReport.openPdf') }}
            </button>
          </li>
        </ul>
      </div>
    </template>

    <DsDialog v-model:open="sendOpen" :title="t('tax.ownerReport.send')" :subtitle="t('tax.ownerReport.sendHelp', { year })" testid="owner-report-send-dialog" :close-label="t('common.close')">
      <template #footer>
        <DsButton variant="secondary" @click="sendOpen = false">{{ t('common.cancel') }}</DsButton>
        <DsButton :loading="working === 'send'" data-testid="owner-report-send-submit" @click="print(true)">{{ t('tax.ownerReport.send') }}</DsButton>
      </template>
    </DsDialog>

    <DsDialog v-model:open="packOpen" :title="t('tax.ownerReport.pack.title')" :subtitle="t('tax.ownerReport.pack.help')" testid="document-pack-dialog" :close-label="t('common.close')">
      <div class="space-y-4">
        <div class="grid grid-cols-2 gap-4">
          <DsField :label="t('tax.ownerReport.pack.from')">
            <select v-model.number="pack.from" class="w-full rounded-lg border-line text-sm" data-testid="document-pack-from">
              <option v-for="y in years" :key="y" :value="y">{{ y }}</option>
            </select>
          </DsField>
          <DsField :label="t('tax.ownerReport.pack.to')">
            <select v-model.number="pack.to" class="w-full rounded-lg border-line text-sm" data-testid="document-pack-to">
              <option v-for="y in years" :key="y" :value="y">{{ y }}</option>
            </select>
          </DsField>
        </div>
        <fieldset>
          <legend class="text-sm font-medium text-ink">{{ t('tax.ownerReport.pack.kinds') }}</legend>
          <div class="mt-2 grid grid-cols-1 gap-2 sm:grid-cols-2">
            <label v-for="k in KINDS" :key="k" class="flex items-center gap-2 text-sm">
              <input v-model="pack.kinds" type="checkbox" :value="k" :data-testid="`document-pack-kind-${k}`" />
              {{ t(`tax.documents.kind.${k}`) }}
            </label>
          </div>
        </fieldset>
      </div>
      <template #footer>
        <DsButton variant="secondary" @click="packOpen = false">{{ t('common.cancel') }}</DsButton>
        <DsButton :loading="working === 'pack'" :disabled="!pack.kinds.length || pack.from > pack.to" data-testid="document-pack-download" @click="downloadPack">
          {{ t('tax.ownerReport.pack.download') }}
        </DsButton>
      </template>
    </DsDialog>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { DsButton, DsDialog, DsField } from '@/shared/components/ds'
import { taxDocumentApi, type DocumentKind, type OwnerTaxReportView } from '@/services/taxDocumentApi'
import { useToast } from '@/composables/useToast'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { useTaxPermissions } from '../composables/useTaxPermissions'
import { taxApiError } from '../utils/taxApiError'

const props = defineProps<{ ownerId: string; profileId: string; firstYear: number }>()

const TOTALS = ['assessed', 'paid', 'credits', 'remaining'] as const
const KINDS: DocumentKind[] = ['notice', 'statement', 'receipt', 'certificate']

const { t, te, locale } = useI18n()
const toast = useToast()
const { canManageTax } = useTaxPermissions()

// 0 until the first answer: the API opens on the latest year with tax files (January still shows the closing year).
const year = ref(0)
const view = ref<OwnerTaxReportView | null>(null)
const loadError = ref(false)
const working = ref('')
const sendOpen = ref(false)
const packOpen = ref(false)
const pack = reactive({ from: 0, to: 0, kinds: [...KINDS] as DocumentKind[] })

const years = computed(() => {
  const to = new Date().getFullYear()
  const from = Math.min(props.firstYear || to, to)
  const out: number[] = []
  for (let y = to; y >= from; y--) out.push(y)
  return out
})
const hasFiles = computed(() => (view.value?.report.files.length ?? 0) > 0)
const money = (minor: number) => {
  const c = view.value?.report.currency || 'XOF'
  return formatMoney(fromMinorUnits(minor, c), c)
}

function errorMessage(err: unknown): string {
  const { code } = taxApiError(err)
  const key = code ? `tax.ownerReport.errors.${code.replace(/\./g, '_')}` : ''
  return key && te(key) ? t(key) : t('tax.files.errors.generic')
}

async function load(): Promise<void> {
  loadError.value = false
  try {
    view.value = await taxDocumentApi.ownerReport(props.ownerId, year.value || undefined)
    if (!year.value) year.value = view.value.report.fiscal_year
  } catch {
    loadError.value = true
  }
}

function openUrl(url: string | undefined): void {
  if (url) window.open(url, '_blank', 'noopener')
  else toast.info(t('tax.ownerReport.rendering'))
}

async function print(send: boolean): Promise<void> {
  working.value = send ? 'send' : 'print'
  try {
    const rec = await taxDocumentApi.printOwnerReport(props.ownerId, year.value, send)
    sendOpen.value = false
    if (send) toast.success(rec.sent_at ? t('tax.ownerReport.sent', { to: rec.sent_to }) : t('tax.ownerReport.notSentToast'))
    else openUrl(rec.pdf_url)
    await load()
  } catch (err) {
    toast.error(errorMessage(err))
  } finally {
    working.value = ''
  }
}

async function openRecord(id: string): Promise<void> {
  try {
    openUrl(await taxDocumentApi.ownerReportFile(id, props.ownerId))
  } catch (err) {
    toast.error(errorMessage(err))
  }
}

function openPack(): void {
  pack.from = years.value[years.value.length - 1] ?? year.value
  pack.to = years.value[0] ?? year.value
  pack.kinds = [...KINDS]
  packOpen.value = true
}

async function downloadPack(): Promise<void> {
  working.value = 'pack'
  try {
    await taxDocumentApi.downloadDocumentPack(props.profileId, { from_year: pack.from, to_year: pack.to, kinds: pack.kinds, lang: String(locale.value).slice(0, 2) })
    packOpen.value = false
  } catch (err) {
    toast.error(errorMessage(err))
  } finally {
    working.value = ''
  }
}

watch(year, (_, old) => {
  if (old) load()
})
onMounted(load)
</script>
