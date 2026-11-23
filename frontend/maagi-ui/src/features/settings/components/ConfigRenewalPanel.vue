<template>
  <div class="grid grid-cols-1 xl:grid-cols-[1fr_380px] gap-6" data-testid="cfg-renewal-panel">
    <!-- ───────────────────────── Editor ───────────────────────── -->
    <section class="bg-white border border-gray-200 rounded-2xl shadow-sm self-start flex flex-col">
      <div class="px-5 py-4 border-b border-gray-100 flex items-center gap-3">
        <span class="w-9 h-9 rounded-xl bg-indigo-50 text-indigo-600 flex items-center justify-center flex-shrink-0">
          <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7"><path d="M3 12a9 9 0 1 0 2.6-6.4M3 4v4h4" /><path d="M21 12a9 9 0 1 1-2.6-6.4M21 4v4h-4" /></svg>
        </span>
        <div class="min-w-0">
          <h3 class="text-[15px] font-semibold text-gray-900">{{ t('configuration.renewal.title') }}</h3>
          <p class="text-xs text-gray-500">{{ t('configuration.renewal.subtitle') }}</p>
        </div>
        <span v-if="!loading" class="ml-auto inline-flex items-center gap-1.5 rounded-full px-3 py-1 text-xs font-medium flex-shrink-0"
          :class="hasCustom ? 'bg-indigo-50 text-indigo-700' : 'bg-gray-100 text-gray-600'" data-testid="cfg-renewal-badge">
          <svg v-if="hasCustom" class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><path d="M4 20h4L18.5 9.5a2.1 2.1 0 0 0-3-3L5 17v3z" /></svg>
          <svg v-else class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><path d="M5 13l4 4L19 7" /></svg>
          {{ hasCustom ? t('configuration.firstInvoice.badge.customized') : t('configuration.firstInvoice.badge.default') }}
        </span>
      </div>

      <div v-if="loading" class="py-10 text-center"><div class="animate-spin rounded-full h-7 w-7 border-b-2 border-primary-600 mx-auto"></div></div>

      <div v-else class="px-5 py-2 flex-1">
        <!-- Lease type -->
        <div class="grid grid-cols-[200px_1fr] gap-4 items-start py-3.5 border-b border-gray-50">
          <label class="text-sm font-medium text-gray-700 pt-1.5">{{ t('configuration.firstInvoice.leaseType.label') }}</label>
          <div>
            <div class="inline-flex gap-2">
              <button v-for="lt in (['residential','commercial'] as const)" :key="lt" type="button" :data-testid="`cfg-renewal-type-${lt}`"
                class="rounded-lg border px-4 py-2 text-sm font-medium"
                :class="leaseType === lt ? 'border-primary-600 bg-primary-50 text-primary-700' : 'border-gray-300 text-gray-600 hover:bg-gray-50'"
                @click="leaseType = lt">{{ t(`configuration.firstInvoice.leaseType.${lt}`) }}</button>
            </div>
            <p class="mt-1.5 text-xs text-gray-500">{{ t(`configuration.firstInvoice.leaseTypeHelp.${leaseType}`) }}</p>
          </div>
        </div>

        <!-- Registration track (residential only) -->
        <div v-if="leaseType === 'residential'" class="grid grid-cols-[200px_1fr] gap-4 items-start py-3.5 border-b border-gray-50">
          <label class="text-sm font-medium text-gray-700 pt-1.5">{{ t('configuration.firstInvoice.track.label') }}</label>
          <div>
            <div class="inline-flex gap-2">
              <button v-for="tk in (['enregistrement','legalisation'] as const)" :key="tk" type="button" :data-testid="`cfg-renewal-track-${tk}`"
                class="rounded-lg border px-4 py-2 text-sm font-medium"
                :class="track === tk ? 'border-primary-600 bg-primary-50 text-primary-700' : 'border-gray-300 text-gray-600 hover:bg-gray-50'"
                @click="track = tk">{{ t(`configuration.firstInvoice.track.${tk}`) }}</button>
            </div>
            <p class="mt-1.5 text-xs text-gray-500">{{ t('configuration.firstInvoice.track.help') }}</p>
          </div>
        </div>

        <!-- Re-collect deposit -->
        <div class="grid grid-cols-[200px_1fr] gap-4 items-start py-3.5 border-b border-gray-50">
          <label class="text-sm font-medium text-gray-700 pt-0.5">{{ t('configuration.renewal.recollectDeposit') }}</label>
          <div class="flex items-start gap-3">
            <button type="button" role="switch" :aria-checked="recollectDeposit" data-testid="cfg-renewal-recollect"
              class="relative mt-0.5 w-10 h-6 rounded-full transition flex-shrink-0" :class="recollectDeposit ? 'bg-primary-600' : 'bg-gray-300'"
              @click="recollectDeposit = !recollectDeposit; schedulePreview()">
              <span class="absolute top-0.5 left-0.5 w-5 h-5 bg-white rounded-full shadow transition" :class="recollectDeposit ? 'translate-x-4' : ''"></span>
            </button>
            <span class="text-xs text-gray-500">{{ t('configuration.renewal.recollectDepositHelp') }}</span>
          </div>
        </div>

        <!-- Advance rent months -->
        <div class="grid grid-cols-[200px_1fr] gap-4 items-start py-3.5 border-b border-gray-50">
          <label for="renewal-advance" class="text-sm font-medium text-gray-700 pt-2">{{ t('configuration.renewal.advanceRent') }}</label>
          <div>
            <div class="inline-flex items-stretch rounded-lg border border-gray-300 overflow-hidden">
              <input id="renewal-advance" v-model.number="advanceRentMonths" type="number" min="0" max="12" data-testid="cfg-renewal-advance"
                class="w-16 px-3 py-2 text-sm text-center border-0 focus:ring-0" @input="schedulePreview" />
              <div class="flex flex-col border-l border-gray-200">
                <button type="button" class="px-2 flex-1 text-gray-400 hover:text-gray-700 text-[10px] leading-none" @click="stepAdvance(1)">▲</button>
                <button type="button" class="px-2 flex-1 text-gray-400 hover:text-gray-700 text-[10px] leading-none border-t border-gray-200" @click="stepAdvance(-1)">▼</button>
              </div>
            </div>
            <span class="ml-2 text-sm text-gray-500">{{ t('configuration.firstInvoice.months') }}</span>
            <p class="mt-1 text-xs text-gray-500">{{ t('configuration.renewal.advanceRentHelp') }}</p>
          </div>
        </div>

        <!-- Renewal fees: only fees applicable to a renewal (applies_when billing_role) are shown -->
        <div class="grid grid-cols-[200px_1fr] gap-4 items-start py-3.5">
          <label class="text-sm font-medium text-gray-700 pt-0.5">{{ t('configuration.renewal.fees') }}</label>
          <div>
            <p v-if="!includedFees.length && !addableFees.length" class="text-sm text-gray-400 py-1">{{ t('configuration.renewal.noRenewalFees') }}</p>
            <div v-for="fee in includedFees" :key="fee.code" class="grid grid-cols-[18px_1fr_auto] items-start gap-2.5 py-2 border-b border-gray-50 last:border-0"
              :class="{ 'opacity-45': !feeApplicableHere(fee.code) }">
              <input type="checkbox" :checked="selectedFees.has(fee.code)" :data-testid="`cfg-renewal-fee-${fee.code}`"
                class="mt-0.5 h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500 cursor-pointer" @change="toggleFee(fee.code)" />
              <div class="min-w-0">
                <div class="text-sm text-gray-900">{{ feeLabel(fee.code) }}</div>
                <div class="text-xs text-gray-500 leading-tight">{{ feeDesc(fee.code) }}</div>
              </div>
              <div class="text-right">
                <div v-if="feeApplied(fee.code)" class="text-sm font-medium text-gray-900 tabular-nums">{{ money(feeAmount(fee.code)) }}</div>
                <div v-else-if="!feeApplicableHere(fee.code)" class="text-xs text-gray-400">{{ t('configuration.firstInvoice.notApplicable') }}</div>
                <div v-else class="text-sm text-gray-300">—</div>
                <div class="text-[11px] text-gray-400">{{ ruleText(fee.code) }}</div>
              </div>
            </div>
            <div v-if="addableFees.length" class="pt-2">
              <button type="button" data-testid="cfg-renewal-addfee" class="inline-flex items-center gap-1 text-xs font-medium text-primary-600 hover:text-primary-700" @click="showOptional = !showOptional">
                <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path :d="showOptional ? 'M5 12h14' : 'M12 5v14M5 12h14'" /></svg>
                {{ showOptional ? t('configuration.firstInvoice.hideOptional') : t('configuration.firstInvoice.addFee', { n: addableFees.length }) }}
              </button>
              <div v-if="showOptional" class="mt-1">
                <div v-for="fee in addableFees" :key="fee.code" class="grid grid-cols-[18px_1fr_auto] items-start gap-2.5 py-2 border-b border-gray-50 last:border-0">
                  <input type="checkbox" :checked="selectedFees.has(fee.code)" :data-testid="`cfg-renewal-fee-${fee.code}`"
                    class="mt-0.5 h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500 cursor-pointer" @change="toggleFee(fee.code)" />
                  <div class="min-w-0">
                    <div class="text-sm text-gray-900">{{ feeLabel(fee.code) }}</div>
                    <div class="text-xs text-gray-500 leading-tight">{{ feeDesc(fee.code) }}</div>
                  </div>
                  <div class="text-right text-[11px] text-gray-400">{{ ruleText(fee.code) }}</div>
                </div>
              </div>
            </div>
            <p class="mt-2 text-xs text-gray-500">{{ t('configuration.renewal.feesHelp') }}</p>
          </div>
        </div>

        <p class="text-xs text-gray-400 mt-2 leading-relaxed">{{ t('configuration.renewal.civNote') }}</p>
      </div>

      <div class="px-5 py-3 border-t border-gray-100 flex items-center justify-end gap-3">
        <span v-if="saved" class="text-sm text-green-600" data-testid="cfg-renewal-saved">{{ t('accountingSettings.saveSuccess', 'Saved') }}</span>
        <span v-if="error" class="text-sm text-red-600">{{ error }}</span>
        <button type="button" class="inline-flex items-center gap-2 rounded-lg bg-primary-600 px-4 py-2 text-sm font-medium text-white hover:bg-primary-700 disabled:opacity-50"
          :disabled="saving || loading || !isDirty" data-testid="cfg-renewal-save" @click="save">
          <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7" /></svg>
          {{ saving ? t('accountingSettings.saving', 'Saving…') : t('accountingSettings.save', 'Save changes') }}
        </button>
      </div>
    </section>

    <!-- ───────────────────────── Rail ───────────────────────── -->
    <aside class="self-start space-y-4">
      <div class="bg-[#EEF4FF] border border-[#DCE8FF] rounded-2xl p-4">
        <div class="flex items-center gap-2 mb-1.5">
          <svg class="w-4 h-4 text-primary-600" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9" /><path d="M12 11v5M12 8h.01" /></svg>
          <span class="text-[15px] font-semibold text-gray-900">{{ t('configuration.renewal.howItWorks.title') }}</span>
        </div>
        <p class="text-xs text-gray-600 leading-relaxed">{{ t('configuration.renewal.howItWorks.body') }}</p>
      </div>

      <div class="bg-white border border-gray-200 rounded-2xl shadow-sm p-4">
        <div class="flex items-center gap-2 mb-3 flex-wrap">
          <svg class="w-4 h-4 text-gray-500 flex-shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7"><path d="M7 2.5h7l4 4v15H7z" /><path d="M14 2.5v4h4" /></svg>
          <span class="text-[15px] font-semibold text-gray-900">{{ t('configuration.renewal.previewHeading') }}</span>
          <span v-if="isDirty" class="inline-flex items-center rounded-full bg-amber-100 text-amber-700 px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wide" data-testid="cfg-renewal-unsaved">{{ t('configuration.firstInvoice.unsaved') }}</span>
          <label class="ml-auto flex items-center gap-1.5 text-xs text-gray-500">
            {{ t('configuration.firstInvoice.sampleRent') }}
            <input v-model="sampleRent" type="number" min="0" data-testid="cfg-renewal-sample-rent"
              class="w-24 rounded-md border border-gray-300 px-2 py-1 text-xs bg-white focus:border-primary-500 focus:ring-primary-500" @input="schedulePreview" />
          </label>
        </div>

        <div v-if="previewLoading" class="py-8 text-center"><div class="animate-spin rounded-full h-6 w-6 border-b-2 border-primary-600 mx-auto"></div></div>
        <template v-else-if="preview && preview.lines.length">
          <table class="w-full text-sm">
            <tbody>
              <tr v-for="(l, i) in preview.lines" :key="i" class="border-b border-dashed border-[#E6EBF5]">
                <td class="py-1.5 text-gray-700">{{ lineLabel(l) }}</td>
                <td class="py-1.5 text-right tabular-nums font-medium text-gray-900">{{ money(l.totalMinor) }}</td>
              </tr>
              <tr class="border-t-2 border-[#C6D3F6]">
                <td class="pt-2.5 font-bold text-gray-900">{{ t('configuration.renewal.total') }}</td>
                <td class="pt-2.5 text-right tabular-nums font-bold text-primary-700" data-testid="cfg-renewal-total">{{ money(preview.totalMinor) }}</td>
              </tr>
            </tbody>
          </table>
          <p class="mt-3 text-[11px] text-gray-500 leading-relaxed">{{ t('configuration.firstInvoice.previewNote') }}</p>
        </template>
        <p v-else class="py-6 text-center text-xs text-gray-400">{{ t('configuration.firstInvoice.rulesOnly') }}</p>
      </div>
    </aside>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { requestChangeReason } from '@/composables/useChangeReason'
import { configApi, type FirstInvoicePreview, type PreviewFeeRule } from '@/services/configApi'
import { leaseDefaultsApi, type EffectiveFee } from '@/services/leaseDefaultsApi'
import { formatMoney, fromMinorUnits } from '@/utils/currency'

const { t, locale } = useI18n()

// Renewal composition is three L1-default / L2-tenant knobs (not composite).
const KEYS = {
  deposit: 'billing.renewal.recollect_deposit',
  advance: 'billing.renewal.advance_rent_months',
  fees: 'billing.renewal.fee_codes',
}

const recollectDeposit = ref(false)
const advanceRentMonths = ref(0)
const selectedFees = ref<Set<string>>(new Set())
const catalog = ref<EffectiveFee[]>([])
const sampleRent = ref<string>('250000')
// Lease type + registration track drive the renewal composition too (registration/stamp re-apply at
// renewal, gated by type/rent/track) — these are preview params, not saved config.
const leaseType = ref<'residential' | 'commercial'>('residential')
const track = ref<'enregistrement' | 'legalisation'>('enregistrement')

const loading = ref(true)
const saving = ref(false)
const saved = ref(false)
const error = ref('')
const preview = ref<FirstInvoicePreview | null>(null)
const previewLoading = ref(false)
let previewTimer: ReturnType<typeof setTimeout> | undefined

// Saved baseline + per-knob provenance (for the badge).
let loaded = { deposit: false, advance: 0, fees: [] as string[] }
const origins = reactive<{ deposit: string; advance: string; fees: string }>({ deposit: 'inherited', advance: 'inherited', fees: 'inherited' })

const isDirty = computed(() =>
  recollectDeposit.value !== loaded.deposit ||
  advanceRentMonths.value !== loaded.advance ||
  JSON.stringify([...selectedFees.value].sort()) !== JSON.stringify([...loaded.fees].sort()),
)
const hasCustom = computed(() => origins.deposit === 'custom' || origins.advance === 'custom' || origins.fees === 'custom')

const feeRuleByCode = computed(() => {
  const m = new Map<string, PreviewFeeRule>()
  for (const r of preview.value?.feeRules ?? []) m.set(r.code, r)
  return m
})
function feeApplied(code: string): boolean { return feeRuleByCode.value.get(code)?.applied ?? false }
function feeAmount(code: string): number { return feeRuleByCode.value.get(code)?.computedMinor ?? 0 }
function feeApplicableHere(code: string): boolean { return feeRuleByCode.value.get(code)?.appliesHere ?? false }
// Selected (country-default) renewal fees show by default; other renewal-eligible fees are off and
// hidden behind "Add fee". First-invoice-only fees never appear (not applicable to a renewal).
const showOptional = ref(false)
const includedFees = computed(() => catalog.value.filter((f) => selectedFees.value.has(f.code)))
const addableFees = computed(() => catalog.value.filter((f) => !selectedFees.value.has(f.code) && feeApplicableHere(f.code)))

function feeLabel(code: string): string {
  const key = `configuration.firstInvoice.feeNames.${code}`
  const glossary = t(key)
  if (glossary !== key) return glossary
  const f = catalog.value.find((c) => c.code === code)
  const tr = f?.translations || {}
  return tr[String(locale.value)] || tr.en || Object.values(tr)[0] || code
}
function feeDesc(code: string): string {
  const key = `configuration.firstInvoice.feeDescriptions.${code}`
  const d = t(key)
  return d === key ? '' : d
}
function ruleText(code: string): string {
  const r = feeRuleByCode.value.get(code)
  if (!r) return ''
  if (r.operatorInput) return t('configuration.firstInvoice.rule.negotiated')
  const cur = preview.value?.currency || 'XOF'
  const amt = Number(r.amount) || 0
  if (r.kind === 'percent_of_monthly_rent' || r.kind === 'percent_of_base') {
    const mult = amt / 10000
    const base = r.base || 'monthly_rent'
    if (base === 'monthly_rent' && Number.isInteger(mult) && mult >= 1) return t('configuration.firstInvoice.rule.timesRent', { n: mult })
    const pct = +(mult * 100).toFixed(2)
    if (base === 'monthly_rent_times_lease_months') return t('configuration.firstInvoice.rule.pctRentTerm', { pct })
    if (base === 'annual_rent') return t('configuration.firstInvoice.rule.pctAnnualRent', { pct })
    return t('configuration.firstInvoice.rule.pctRent', { pct })
  }
  if (r.kind === 'fixed_per_unit') return t('configuration.firstInvoice.rule.perUnit', { amount: formatMoney(fromMinorUnits(amt, cur), cur), qty: r.quantity ?? 1 })
  return formatMoney(fromMinorUnits(amt, cur), cur)
}
function lineLabel(l: { kind: string; code: string; quantity: number; description: string }): string {
  const months = Math.max(1, Math.round(Number(l.quantity) || 1))
  const withMonths = (base: string) => `${base} (${months} ${t(months === 1 ? 'configuration.firstInvoice.month' : 'configuration.firstInvoice.months')})`
  if (l.kind === 'deposit') return withMonths(t('configuration.firstInvoice.deposit_line'))
  if (l.kind === 'prepaid_rent') return withMonths(t('configuration.firstInvoice.advance_line'))
  return feeLabel(l.code) || l.description || l.code
}
function money(minor: number): string {
  const cur = preview.value?.currency || 'XOF'
  return formatMoney(fromMinorUnits(minor, cur), cur)
}
function toggleFee(code: string) {
  const s = new Set(selectedFees.value)
  if (s.has(code)) s.delete(code)
  else s.add(code)
  selectedFees.value = s
  schedulePreview()
}
function stepAdvance(delta: number) {
  advanceRentMonths.value = Math.max(0, Math.min(12, (Number(advanceRentMonths.value) || 0) + delta))
  schedulePreview()
}

// The generic effective read doesn't resolve the renewal L1 (country pack) layer, so the editor's
// initial state is seeded from the first preview (which resolves L1→L2); later fetches reflect edits.
const initialized = ref(false)
async function fetchPreview() {
  previewLoading.value = true
  try {
    const rent = Number(sampleRent.value)
    const base = {
      rent: rent > 0 ? rent : undefined,
      leaseType: leaseType.value,
      compositionChoice: leaseType.value === 'residential' ? track.value : undefined,
    }
    const opts = initialized.value
      ? { ...base, recollectDeposit: recollectDeposit.value, advanceMonths: Math.max(0, Number(advanceRentMonths.value) || 0), feeCodes: [...selectedFees.value] }
      : base
    const p = await configApi.previewRenewal(opts)
    preview.value = p
    if (!initialized.value) {
      recollectDeposit.value = p.depositMonths > 0
      advanceRentMonths.value = p.prepaidMonths
      selectedFees.value = new Set(p.feeRules.filter((r) => r.inFeeCodes).map((r) => r.code))
      loaded = { deposit: recollectDeposit.value, advance: advanceRentMonths.value, fees: [...selectedFees.value] }
      initialized.value = true
    }
  } catch {
    preview.value = null
  } finally {
    previewLoading.value = false
  }
}
function schedulePreview() {
  if (previewTimer) clearTimeout(previewTimer)
  previewTimer = setTimeout(fetchPreview, 300)
}
watch([leaseType, track], fetchPreview)

// getEffective provides only the catalog + per-knob provenance (custom vs inherited) for the badge;
// the resolved VALUES come from the preview (which includes the renewal L1 layer).
async function load() {
  try {
    const [eff, fin] = await Promise.all([
      configApi.getEffective(),
      leaseDefaultsApi.getFinancialEffective().catch(() => null),
    ])
    catalog.value = fin?.feeCatalog ?? []
    const knob = (k: string) => eff.knobs.find((x) => x.key === k)
    origins.deposit = knob(KEYS.deposit)?.origin || 'inherited'
    origins.advance = knob(KEYS.advance)?.origin || 'inherited'
    origins.fees = knob(KEYS.fees)?.origin || 'inherited'
  } catch { /* defaults */ }
}
onMounted(async () => {
  await load()
  loading.value = false
  fetchPreview()
})

async function save() {
  const reason = await requestChangeReason({
    kind: 'save',
    summary: t('changeReason.summary.settings'),
  })
  if (!reason) return
  saving.value = true
  saved.value = false
  error.value = ''
  try {
    const months = Math.max(0, Math.min(12, Number(advanceRentMonths.value) || 0))
    await configApi.setKnobs(
      [
        { key: KEYS.deposit, value: recollectDeposit.value },
        { key: KEYS.advance, value: months },
        { key: KEYS.fees, value: [...selectedFees.value] },
      ],
      reason,
    )
    loaded = { deposit: recollectDeposit.value, advance: advanceRentMonths.value, fees: [...selectedFees.value] }
    await load() // refresh provenance → badge
    await fetchPreview()
    saved.value = true
    setTimeout(() => { saved.value = false }, 3000)
  } catch (e) {
    error.value = (e as Error)?.message || 'Failed to save'
  } finally {
    saving.value = false
  }
}
</script>
