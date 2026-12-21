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

      <!-- Agency code ({TENANT_CODE}) -->
      <div class="mx-5 mt-4 flex flex-wrap items-end gap-3" data-testid="cfg-numbering-agency-code">
        <div>
          <label for="num-agency-code" class="block text-xs font-medium text-gray-700 mb-1">{{ t('configuration.numbering.agencyCode.label') }}</label>
          <input
            id="num-agency-code"
            v-model="agencyCode"
            type="text"
            maxlength="10"
            data-testid="cfg-numbering-agency-code-input"
            class="w-40 rounded-lg border border-gray-300 px-3 py-2 text-sm font-mono uppercase text-gray-900 focus:border-primary-500 focus:ring-primary-500"
            @input="agencyCodeSaved = false"
          />
        </div>
        <button
          type="button"
          class="rounded-lg border border-gray-300 px-3 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50"
          :disabled="savingAgencyCode || !agencyCodeDirty"
          data-testid="cfg-numbering-agency-code-save"
          @click="saveAgencyCode"
        >{{ t('configuration.numbering.agencyCode.save') }}</button>
        <span v-if="agencyCodeSaved" class="text-sm text-green-600">{{ t('configuration.numbering.agencyCode.saved') }}</span>
        <p class="basis-full text-xs text-gray-500">{{ t('configuration.numbering.agencyCode.help') }}</p>
      </div>

      <p v-if="errorMsg" class="mx-5 mt-3 text-sm text-red-600" role="alert" data-testid="cfg-numbering-error">{{ errorMsg }}</p>

      <!-- Available tokens reference -->
      <div class="mx-5 mt-4 rounded-lg bg-gray-50 border border-gray-100 px-4 py-3" data-testid="cfg-numbering-legend">
        <p class="text-[11px] font-semibold uppercase tracking-wide text-gray-500 mb-2">{{ t('invoiceNumbering.templateBuilder.availableTokens', 'Available tokens') }}</p>
        <div class="grid gap-x-6 gap-y-2 text-xs sm:grid-cols-2">
          <div v-for="tok in legend" :key="tok.token" class="flex flex-col" :data-testid="`cfg-numbering-token-${tok.token}`">
            <div class="flex gap-1.5">
              <code class="font-mono text-primary-700">{{ formatToken(tok.token) }}</code>
              <span class="text-gray-500">{{ t(`invoiceNumbering.templateBuilder.tokens.${tok.token}`, tok.token) }}</span>
            </div>
            <span v-if="tok.context && tok.appliesTo.length" class="text-[11px] text-gray-400">
              {{ t('configuration.numbering.appliesTo') }} {{ tok.appliesTo.map(docTypeLabel).join(', ') }}
            </span>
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
import { engagementNumberingApi, ownerStatementNumberingApi, receiptNumberingApi, setAgencyCode, type NumberingToken } from '@/services/numberingApi'
import { MAAGIApiError } from '@/services/apiClient'

const { t } = useI18n()

// All three numbering services share this shape (document-type-keyed backend).
interface Scheme {
  template: string
  prefix: string
  seq_reset_mode: 'yearly' | 'monthly' | 'never'
  seq_padding: number
  confirmed: boolean
  samples?: string[]
  available_tokens?: NumberingToken[]
  agency_code?: string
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
  // Whether the series takes part in the import confirmation gate (the lease,
  // invoice and rent-notice series do; engagements are numbered on creation).
  gated: boolean
  template: string
  prefix: string
  seq_reset_mode: Scheme['seq_reset_mode']
  seq_padding: number
  confirmed: boolean
  next: string
  tokens: NumberingToken[]
  // The pattern as loaded or last saved, so Save only writes the series that changed.
  saved: string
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

const anyUnconfirmed = computed(() => rows.value.some((r) => r.gated && !r.confirmed))

const errorMsg = ref('')

// Agency code ({TENANT_CODE}) — the effective code comes with each scheme.
const agencyCode = ref('')
const agencyCodeLoaded = ref('')
const agencyCodeSaved = ref(false)
const savingAgencyCode = ref(false)
const agencyCodeDirty = computed(() => agencyCode.value.trim().toUpperCase() !== agencyCodeLoaded.value)

// Fallback legend (base tokens) when the API did not return a token catalog.
const BASE_TOKENS = ['PREFIX', 'YYYY', 'YY', 'MM', 'DD', 'SEQ', 'RAND']

interface LegendToken { token: string; context: boolean; appliesTo: string[] }

// The legend is the union of the tokens each series accepts, as reported by the
// API (single source of truth: the backend catalog), base tokens first.
const legend = computed<LegendToken[]>(() => {
  const byName = new Map<string, LegendToken>()
  for (const r of rows.value) {
    for (const tk of r.tokens) {
      if (!byName.has(tk.token)) byName.set(tk.token, { token: tk.token, context: tk.context, appliesTo: tk.applies_to || [] })
    }
  }
  const all = byName.size
    ? [...byName.values()]
    : BASE_TOKENS.map((token) => ({ token, context: false, appliesTo: [] }))
  const base = all.filter((x) => !x.context)
  const seqAt = base.findIndex((x) => x.token === 'SEQ')
  if (seqAt >= 0) base.splice(seqAt + 1, 0, { token: 'SEQN', context: false, appliesTo: [] })
  return [...base, ...all.filter((x) => x.context)]
})

function formatToken(tok: string): string {
  return tok === 'SEQN' ? '{SEQ:N}' : `{${tok}}`
}

function docTypeLabel(dt: string): string {
  return t(`configuration.numbering.docTypes.${dt}`, dt)
}

// Coded API errors → translated sentences (never raw backend text).
function describeError(e: unknown): string {
  if (e instanceof MAAGIApiError) {
    if (e.code === 'NUMBERING_TOKEN_NOT_AVAILABLE') {
      return t('configuration.numbering.errors.tokenNotAvailable', { token: `{${e.details?.details?.token ?? e.details?.token ?? ''}}` })
    }
    if (e.code === 'AGENCY_SHORT_CODE_INVALID') return t('configuration.numbering.errors.agencyCodeInvalid')
  }
  return t('configuration.numbering.errors.saveFailed')
}

async function saveAgencyCode() {
  savingAgencyCode.value = true
  errorMsg.value = ''
  try {
    const code = agencyCode.value.trim().toUpperCase()
    await setAgencyCode(code)
    agencyCodeSaved.value = true
    // Re-read the series so previews show the new code (an empty code falls back to the derived default).
    await Promise.all(rows.value.map(async (r) => {
      try {
        const s = await r.api.getActiveScheme()
        r.next = s.samples?.[0] || r.next
        if (s.agency_code && code === '') { agencyCode.value = s.agency_code; agencyCodeLoaded.value = s.agency_code }
      } catch { /* keep previous */ }
    }))
    if (code) agencyCodeLoaded.value = code
  } catch (e) {
    errorMsg.value = describeError(e)
  } finally {
    savingAgencyCode.value = false
  }
}

const DEFS = [
  { key: 'lease', label: t('configuration.numbering.lease'), api: leaseNumberingApi as unknown as NumberingApi },
  { key: 'invoice', label: t('configuration.numbering.invoice'), api: invoiceNumberingApi as unknown as NumberingApi },
  { key: 'statement', label: t('configuration.numbering.rentNotice'), api: renterStatementNumberingApi as unknown as NumberingApi },
  { key: 'receipt', label: t('configuration.numbering.receipt'), api: receiptNumberingApi as unknown as NumberingApi, gated: false },
  { key: 'owner_statement', label: t('configuration.numbering.ownerStatement'), api: ownerStatementNumberingApi as unknown as NumberingApi, gated: false },
  { key: 'engagement', label: t('configuration.numbering.engagement'), api: engagementNumberingApi as unknown as NumberingApi, gated: false },
]

function reqOf(r: Row) {
  return { template: r.template, prefix: r.prefix, seq_reset_mode: r.seq_reset_mode, seq_padding: r.seq_padding }
}

// Each save versions the pattern, so unchanged series are left alone (an
// unconfirmed import-gated series is still written, as before).
function needsSave(r: Row): boolean {
  return JSON.stringify(reqOf(r)) !== r.saved || (r.gated && !r.confirmed)
}

function onInput(r: Row) {
  if (r._timer) clearTimeout(r._timer)
  r._timer = setTimeout(async () => {
    try {
      const res = await r.api.previewScheme(reqOf(r))
      r.next = res.samples?.[0] || ''
      errorMsg.value = ''
    } catch (e) {
      // A template token the document doesn't support is worth telling about while typing.
      if (e instanceof MAAGIApiError && e.code === 'NUMBERING_TOKEN_NOT_AVAILABLE') errorMsg.value = describeError(e)
    }
  }, 350)
}

async function saveAll() {
  saving.value = true
  saved.value = false
  errorMsg.value = ''
  try {
    for (const r of rows.value.filter(needsSave)) {
      const s = await r.api.updateScheme(reqOf(r))
      r.confirmed = s.confirmed
      r.next = s.samples?.[0] || r.next
      r.saved = JSON.stringify(reqOf(r))
    }
    saved.value = true
    setTimeout(() => { saved.value = false }, 3000)
  } catch (e) {
    errorMsg.value = describeError(e)
  } finally {
    saving.value = false
  }
}

async function confirmAll() {
  confirming.value = true
  try {
    for (const r of rows.value) {
      if (r.gated && !r.confirmed) {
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
        key: d.key, label: d.label, api: d.api, gated: d.gated !== false,
        template: s.template, prefix: s.prefix, seq_reset_mode: s.seq_reset_mode,
        seq_padding: s.seq_padding, confirmed: s.confirmed, next: s.samples?.[0] || '',
        tokens: s.available_tokens || [], saved: '',
      })
      out[out.length - 1].saved = JSON.stringify(reqOf(out[out.length - 1]))
      if (s.agency_code && !agencyCodeLoaded.value) {
        agencyCode.value = s.agency_code
        agencyCodeLoaded.value = s.agency_code
      }
    } catch {
      out.push({ key: d.key, label: d.label, api: d.api, gated: d.gated !== false, template: '', prefix: '', seq_reset_mode: 'yearly', seq_padding: 5, confirmed: true, next: '', tokens: [], saved: '' })
    }
  }
  rows.value = out
  loading.value = false
})
</script>
