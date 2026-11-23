<template>
  <div class="space-y-5" data-testid="cfg-numbering-panel">
    <!-- Import gate — shown until every series is confirmed. -->
    <div v-if="anyUnconfirmed" class="flex gap-3 rounded-xl border border-amber-200 bg-amber-50 px-4 py-3">
      <svg class="w-5 h-5 text-amber-600 flex-shrink-0 mt-0.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9" /><path d="M12 8v4M12 16h0" /></svg>
      <div>
        <p class="text-[11px] font-bold uppercase tracking-wide text-amber-700">{{ t('configuration.numbering.gateTitle') }}</p>
        <p class="text-sm text-amber-800">{{ t('configuration.numbering.gateBody') }}</p>
      </div>
    </div>

    <div class="bg-white border border-gray-200 rounded-2xl shadow-sm">
      <div class="px-5 py-4 border-b border-gray-100 flex items-center gap-3">
        <span class="w-9 h-9 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center flex-shrink-0">
          <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7"><path d="M8 4L6 20M18 4l-2 16M4 9h16M3 15h16" /></svg>
        </span>
        <div>
          <h3 class="text-[15px] font-semibold text-gray-900">{{ t('configuration.numbering.title') }}</h3>
          <p class="text-xs text-gray-500">{{ t('configuration.numbering.subtitle') }}</p>
        </div>
      </div>

      <!-- Available tokens reference -->
      <div class="mx-5 mt-4 rounded-lg bg-gray-50 border border-gray-100 px-4 py-3">
        <p class="text-[11px] font-semibold uppercase tracking-wide text-gray-500 mb-2">{{ t('invoiceNumbering.templateBuilder.availableTokens', 'Available tokens') }}</p>
        <div class="flex flex-wrap gap-x-6 gap-y-1.5 text-xs">
          <div v-for="tok in tokens" :key="tok" class="flex gap-1.5">
            <code class="font-mono text-primary-700">{{ formatToken(tok) }}</code>
            <span class="text-gray-500">{{ t(`invoiceNumbering.templateBuilder.tokens.${tok}`, tok) }}</span>
          </div>
        </div>
      </div>

      <div v-if="loading" class="py-10 text-center">
        <div class="animate-spin rounded-full h-7 w-7 border-b-2 border-primary-600 mx-auto"></div>
      </div>

      <div v-else class="px-5 py-2">
        <!-- Column header -->
        <div class="grid grid-cols-[150px_1fr_220px] gap-4 py-2 border-b border-gray-100 text-[11px] font-semibold uppercase tracking-wide text-gray-400">
          <span>{{ t('configuration.numbering.colDocument') }}</span>
          <span>{{ t('configuration.numbering.colPattern') }}</span>
          <span class="text-right">{{ t('configuration.numbering.colPreview') }}</span>
        </div>
        <div
          v-for="row in rows"
          :key="row.key"
          class="grid grid-cols-[150px_1fr_220px] gap-4 items-center py-3.5 border-b border-gray-50 last:border-0"
        >
          <label :for="`num-${row.key}`" class="text-sm font-medium text-gray-700">{{ row.label }}</label>
          <input
            :id="`num-${row.key}`"
            v-model="row.template"
            type="text"
            :data-testid="`cfg-numbering-${row.key}`"
            class="w-full max-w-sm rounded-lg border border-gray-300 px-3 py-2 text-sm font-mono text-gray-900 focus:border-primary-500 focus:ring-primary-500"
            @input="onInput(row)"
          />
          <p class="text-right text-sm font-mono text-gray-700 whitespace-nowrap" :title="row.next">{{ row.next || '—' }}</p>
        </div>
        <p class="text-xs text-gray-400 mt-3 leading-relaxed">{{ t('configuration.numbering.note') }}</p>
      </div>

      <div class="px-5 py-3 border-t border-gray-100 flex items-center justify-end gap-3">
        <span v-if="saved" class="text-sm text-green-600">{{ t('accountingSettings.saveSuccess', 'Saved') }}</span>
        <button
          type="button"
          class="inline-flex items-center gap-2 rounded-lg bg-primary-600 px-4 py-2 text-sm font-medium text-white hover:bg-primary-700 disabled:opacity-50"
          :disabled="saving || loading"
          data-testid="cfg-numbering-save"
          @click="saveAll"
        >
          <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7" /></svg>
          {{ saving ? t('accountingSettings.saving', 'Saving…') : t('accountingSettings.save', 'Save changes') }}
        </button>
      </div>
    </div>

    <!-- Confirm-and-enable-imports gate -->
    <div v-if="anyUnconfirmed" class="flex items-center gap-3 rounded-xl border border-green-200 bg-green-50 px-4 py-3">
      <input id="num-confirm" v-model="gateChecked" type="checkbox" class="h-4 w-4 rounded border-gray-300 text-green-600 focus:ring-green-500" />
      <label for="num-confirm" class="text-sm font-medium text-green-800 flex-1">{{ t('configuration.numbering.confirmLabel') }}</label>
      <button
        type="button"
        class="inline-flex items-center rounded-lg bg-primary-600 px-3.5 py-1.5 text-sm font-medium text-white hover:bg-primary-700 disabled:opacity-50"
        :disabled="!gateChecked || confirming"
        data-testid="cfg-numbering-confirm"
        @click="confirmAll"
      >
        {{ t('configuration.numbering.confirmCta') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { leaseNumberingApi } from '@/services/leaseNumberingApi'
import { invoiceNumberingApi } from '@/services/invoiceNumberingApi'
import { renterStatementNumberingApi } from '@/services/renterStatementNumberingApi'
import { renterDocumentCultureApi, type RenterDocumentCulture } from '@/services/renterDocumentCultureApi'

const { t } = useI18n()

// All three numbering services share this shape (document-type-keyed backend).
interface Scheme {
  template: string
  prefix: string
  seq_reset_mode: 'yearly' | 'monthly' | 'never'
  seq_padding: number
  confirmed: boolean
  samples?: string[]
}
interface NumberingApi {
  getActiveScheme(): Promise<Scheme>
  updateScheme(req: { template: string; prefix: string; seq_reset_mode: Scheme['seq_reset_mode']; seq_padding: number }): Promise<Scheme>
  previewScheme(req: { template: string; prefix: string; seq_reset_mode: Scheme['seq_reset_mode']; seq_padding: number }): Promise<{ samples: string[] }>
  confirmScheme(): Promise<void>
}

interface Row {
  key: string
  label: string
  api: NumberingApi
  template: string
  prefix: string
  seq_reset_mode: Scheme['seq_reset_mode']
  seq_padding: number
  confirmed: boolean
  next: string
  _timer?: ReturnType<typeof setTimeout>
}

const rows = ref<Row[]>([])
const loading = ref(true)
const saving = ref(false)
const saved = ref(false)
const confirming = ref(false)
const gateChecked = ref(false)
// notice-first (OHADA/FR) → the per-period renter doc is a "Rent notice" (avis
// d'échéance); invoice-first → "Renter statement". Resolved from the country pack.
const culture = ref<RenterDocumentCulture>('notice_first')

const anyUnconfirmed = computed(() => rows.value.some((r) => !r.confirmed))

// Reuse the existing invoice-numbering token legend.
const tokens = ['PREFIX', 'RENTER_CODE', 'YYYY', 'YY', 'MM', 'DD', 'SEQ', 'SEQN']
function formatToken(tok: string): string {
  return tok === 'SEQN' ? '{SEQ:N}' : `{${tok}}`
}

const DEFS = [
  { key: 'lease', label: t('configuration.numbering.lease'), api: leaseNumberingApi as unknown as NumberingApi },
  { key: 'invoice', label: t('configuration.numbering.invoice'), api: invoiceNumberingApi as unknown as NumberingApi },
  { key: 'statement', label: t('configuration.numbering.rentNotice'), api: renterStatementNumberingApi as unknown as NumberingApi },
]

function reqOf(r: Row) {
  return { template: r.template, prefix: r.prefix, seq_reset_mode: r.seq_reset_mode, seq_padding: r.seq_padding }
}

function onInput(r: Row) {
  if (r._timer) clearTimeout(r._timer)
  r._timer = setTimeout(async () => {
    try {
      const res = await r.api.previewScheme(reqOf(r))
      r.next = res.samples?.[0] || ''
    } catch { /* keep previous */ }
  }, 350)
}

async function saveAll() {
  saving.value = true
  saved.value = false
  try {
    for (const r of rows.value) {
      const s = await r.api.updateScheme(reqOf(r))
      r.confirmed = s.confirmed
      r.next = s.samples?.[0] || r.next
    }
    saved.value = true
    setTimeout(() => { saved.value = false }, 3000)
  } catch { /* leave inputs as-is */ } finally {
    saving.value = false
  }
}

async function confirmAll() {
  confirming.value = true
  try {
    for (const r of rows.value) {
      if (!r.confirmed) {
        await r.api.confirmScheme()
        r.confirmed = true
      }
    }
    gateChecked.value = false
  } catch { /* leave gate open */ } finally {
    confirming.value = false
  }
}

onMounted(async () => {
  try { culture.value = (await renterDocumentCultureApi.get()).culture } catch { /* default notice_first */ }
  // invoice-first cultures have no separate rent notice (the invoice is the
  // customer-facing notice), so the avis/rent-notice series is only shown for
  // notice-first (the OHADA/FCFA default). The country pack resolves this.
  const defs = culture.value === 'invoice_first' ? DEFS.filter((d) => d.key !== 'statement') : DEFS
  const out: Row[] = []
  for (const d of defs) {
    try {
      const s = await d.api.getActiveScheme()
      out.push({
        key: d.key, label: d.label, api: d.api,
        template: s.template, prefix: s.prefix, seq_reset_mode: s.seq_reset_mode,
        seq_padding: s.seq_padding, confirmed: s.confirmed, next: s.samples?.[0] || '',
      })
    } catch {
      out.push({ key: d.key, label: d.label, api: d.api, template: '', prefix: '', seq_reset_mode: 'yearly', seq_padding: 5, confirmed: true, next: '' })
    }
  }
  rows.value = out
  loading.value = false
})
</script>
