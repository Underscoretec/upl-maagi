<template>
  <div class="grid grid-cols-1 xl:grid-cols-[1fr_340px] gap-6" data-testid="cfg-terms-panel">
    <!-- Main card -->
    <section class="bg-white border border-gray-200 rounded-2xl shadow-sm self-start">
      <div class="px-6 py-5 border-b border-gray-100 flex items-start gap-3">
        <span class="w-10 h-10 rounded-xl bg-blue-50 text-blue-600 flex items-center justify-center flex-shrink-0">
          <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7"><rect x="3" y="4" width="18" height="17" rx="2" /><path d="M3 9h18M8 2v4M16 2v4" /></svg>
        </span>
        <div class="flex-1">
          <h3 class="text-lg font-semibold text-gray-900">{{ t('configuration.terms.title') }}</h3>
          <p class="text-sm text-gray-500">{{ t('configuration.terms.subtitle') }}</p>
        </div>
        <span
          class="inline-flex items-center gap-1.5 rounded-full px-2.5 py-1 text-xs font-semibold"
          :class="isDefault ? 'bg-green-50 text-green-700' : 'bg-purple-50 text-purple-700'"
        >
          <svg v-if="isDefault" class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2.2"><path d="M5 12l4 4 10-10" /></svg>
          {{ isDefault ? t('configuration.terms.usingDefault') : t('configuration.terms.customised') }}
        </span>
      </div>

      <div v-if="loading" class="py-12 text-center"><div class="animate-spin rounded-full h-7 w-7 border-b-2 border-primary-600 mx-auto"></div></div>

      <div v-else class="px-6 py-2">
        <!-- Billing basis -->
        <div class="py-5 border-b border-gray-100 grid grid-cols-1 lg:grid-cols-[260px_1fr] gap-4 lg:gap-6 items-start">
          <div>
            <p class="text-sm font-semibold text-gray-900">{{ t('configuration.terms.basis.label') }}</p>
            <p class="text-xs text-gray-500 mt-0.5">{{ t('configuration.terms.basis.help') }}</p>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <button v-for="opt in basisOpts" :key="opt.v" type="button" :data-testid="`cfg-terms-basis-${opt.v}`"
              class="text-left rounded-xl border p-3.5 transition"
              :class="profile.basis === opt.v ? 'border-primary-500 bg-primary-50/50 ring-1 ring-primary-200' : 'border-gray-200 hover:border-gray-300'"
              @click="profile.basis = opt.v">
              <span class="flex items-center gap-2">
                <span class="w-4 h-4 rounded-full border-2 flex items-center justify-center flex-shrink-0" :class="profile.basis === opt.v ? 'border-primary-600' : 'border-gray-300'">
                  <span v-if="profile.basis === opt.v" class="w-2 h-2 rounded-full bg-primary-600"></span>
                </span>
                <span class="text-sm font-semibold text-gray-900">{{ t(opt.title) }}</span>
              </span>
              <span class="block text-xs text-gray-500 mt-1 ml-6">{{ t(opt.desc) }}</span>
            </button>
          </div>
        </div>

        <!-- Frequency -->
        <div class="py-5 border-b border-gray-100 grid grid-cols-1 lg:grid-cols-[260px_1fr] gap-4 lg:gap-6 items-start">
          <div>
            <p class="text-sm font-semibold text-gray-900">{{ t('configuration.terms.frequency.label') }}</p>
            <p class="text-xs text-gray-500 mt-0.5">{{ t('configuration.terms.frequency.help') }}</p>
          </div>
          <select v-model="profile.frequency" data-testid="cfg-terms-frequency"
            class="w-full max-w-xs rounded-lg border border-gray-300 px-3 py-2.5 text-sm focus:border-primary-500 focus:ring-primary-500">
            <option v-for="f in FREQUENCIES" :key="f" :value="f">{{ t(`leaseDefaults.profile.frequency.${f}`) }}</option>
          </select>
        </div>

        <!-- Due day -->
        <div class="py-5 border-b border-gray-100 grid grid-cols-1 lg:grid-cols-[260px_1fr] gap-4 lg:gap-6 items-start">
          <div>
            <p class="text-sm font-semibold text-gray-900">{{ t('configuration.terms.dueDay.label') }}</p>
            <p class="text-xs text-gray-500 mt-0.5">{{ t('configuration.terms.dueDay.help') }}</p>
          </div>
          <div class="inline-flex items-center rounded-lg border border-gray-300 overflow-hidden max-w-[7rem]">
            <input v-model.number="profile.dueDay" type="number" min="1" max="31" data-testid="cfg-terms-dueday"
              class="w-16 border-0 px-3 py-2 text-sm focus:ring-0 text-gray-900" @change="clampDay" />
            <span class="flex flex-col border-l border-gray-200">
              <button type="button" class="px-2 h-5 text-gray-400 hover:text-gray-700 text-xs" @click="step('dueDay', 1, 1, 31)">▲</button>
              <button type="button" class="px-2 h-5 text-gray-400 hover:text-gray-700 text-xs border-t border-gray-200" @click="step('dueDay', -1, 1, 31)">▼</button>
            </span>
          </div>
        </div>

        <!-- Overflow -->
        <div class="py-5 border-b border-gray-100 grid grid-cols-1 lg:grid-cols-[260px_1fr] gap-4 lg:gap-6 items-start">
          <div>
            <p class="text-sm font-semibold text-gray-900">{{ t('configuration.terms.overflow.label') }}</p>
            <p class="text-xs text-gray-500 mt-0.5">{{ t('configuration.terms.overflow.help') }}</p>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <button v-for="o in overflowOpts" :key="o.v" type="button" :data-testid="`cfg-terms-overflow-${o.v}`"
              class="text-left rounded-xl border p-3.5 transition flex items-center gap-2"
              :class="profile.dueDayOverflow === o.v ? 'border-primary-500 bg-primary-50/50 ring-1 ring-primary-200' : 'border-gray-200 hover:border-gray-300'"
              @click="profile.dueDayOverflow = o.v">
              <span class="w-4 h-4 rounded-full border-2 flex items-center justify-center flex-shrink-0" :class="profile.dueDayOverflow === o.v ? 'border-primary-600' : 'border-gray-300'">
                <span v-if="profile.dueDayOverflow === o.v" class="w-2 h-2 rounded-full bg-primary-600"></span>
              </span>
              <span class="text-sm font-medium text-gray-900">{{ t(o.title) }}</span>
            </button>
          </div>
        </div>

        <!-- Grace -->
        <div class="py-5 grid grid-cols-1 lg:grid-cols-[260px_1fr] gap-4 lg:gap-6 items-start">
          <div>
            <p class="text-sm font-semibold text-gray-900">{{ t('configuration.terms.grace.label') }}</p>
            <p class="text-xs text-gray-500 mt-0.5">{{ t('configuration.terms.grace.help') }}</p>
          </div>
          <div class="inline-flex items-center rounded-lg border border-gray-300 overflow-hidden max-w-[7rem]">
            <input v-model.number="profile.graceDays" type="number" min="0" max="60" data-testid="cfg-terms-grace"
              class="w-16 border-0 px-3 py-2 text-sm focus:ring-0 text-gray-900" />
            <span class="flex flex-col border-l border-gray-200">
              <button type="button" class="px-2 h-5 text-gray-400 hover:text-gray-700 text-xs" @click="step('graceDays', 1, 0, 60)">▲</button>
              <button type="button" class="px-2 h-5 text-gray-400 hover:text-gray-700 text-xs border-t border-gray-200" @click="step('graceDays', -1, 0, 60)">▼</button>
            </span>
          </div>
        </div>

        <div class="mb-5 flex items-center gap-2 rounded-lg bg-indigo-50/60 px-3.5 py-2.5">
          <svg class="w-4 h-4 text-indigo-500 flex-shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9" /><path d="M12 11v5M12 8h0" /></svg>
          <p class="text-xs text-gray-600">{{ t('configuration.terms.appliesNote') }}</p>
        </div>
      </div>

      <div class="px-6 py-3 border-t border-gray-100 flex items-center justify-end gap-3">
        <span v-if="saved" class="text-sm text-green-600">{{ t('accountingSettings.saveSuccess', 'Saved') }}</span>
        <span v-if="error" class="text-sm text-red-600">{{ error }}</span>
        <button type="button" class="inline-flex items-center gap-2 rounded-lg border border-gray-300 px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50" data-testid="cfg-terms-reset" @click="reset">
          <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><path d="M3 12a9 9 0 1 0 3-6.7L3 8" /><path d="M3 4v4h4" /></svg>
          {{ t('configuration.terms.reset') }}
        </button>
        <button type="button" class="inline-flex items-center gap-2 rounded-lg bg-primary-600 px-4 py-2 text-sm font-medium text-white hover:bg-primary-700 disabled:opacity-50"
          :disabled="saving || loading" data-testid="cfg-terms-save" @click="save">
          <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7" /></svg>
          {{ saving ? t('accountingSettings.saving', 'Saving…') : t('accountingSettings.save', 'Save changes') }}
        </button>
      </div>
    </section>

    <!-- Right rail: How it works + Example timeline -->
    <aside class="space-y-4 self-start">
      <div class="rounded-2xl bg-indigo-50 border border-indigo-100 p-4">
        <div class="flex items-center gap-2 mb-2">
          <svg class="w-5 h-5 text-indigo-600" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><rect x="3" y="4" width="18" height="17" rx="2" /><path d="M3 9h18" /></svg>
          <span class="text-[15px] font-semibold text-gray-900">{{ t('configuration.terms.howItWorks') }}</span>
        </div>
        <p class="text-sm text-gray-600 leading-relaxed">{{ howItWorks }}</p>
      </div>

      <div class="rounded-2xl bg-white border border-gray-200 shadow-sm p-4">
        <div class="flex items-center gap-2 mb-1">
          <svg class="w-5 h-5 text-primary-600" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9" /><path d="M12 8v4l3 2" /></svg>
          <span class="text-[15px] font-semibold text-gray-900">{{ t('configuration.terms.exampleTitle') }}</span>
        </div>
        <p class="text-xs text-gray-500 mb-3">{{ t('configuration.terms.exampleSubtitle', { date: fmt(timeline.start) }) }}</p>
        <ol class="relative border-l border-gray-200 ml-1.5 space-y-4">
          <li class="ml-4">
            <span class="absolute -left-[5px] w-2.5 h-2.5 rounded-full bg-white border-2 border-primary-400"></span>
            <p class="text-sm font-semibold text-gray-900">{{ fmt(timeline.inv) }}</p>
            <p class="text-xs text-gray-500">{{ t('configuration.terms.invoiceGenerated') }}</p>
          </li>
          <li class="ml-4">
            <span class="absolute -left-[5px] w-2.5 h-2.5 rounded-full bg-white border-2 border-primary-400"></span>
            <p class="text-sm font-semibold text-gray-900">{{ timeline.graceDays > 0 ? `${fmt(timeline.inv)} – ${fmt(timeline.windowEnd)}` : fmt(timeline.inv) }}</p>
            <p class="text-xs text-gray-500">{{ t('configuration.terms.paymentWindow') }}</p>
          </li>
          <li class="ml-4 rounded-lg bg-green-50 -mt-1 p-2.5">
            <span class="absolute -left-[7px] w-3.5 h-3.5 rounded-full bg-green-500 flex items-center justify-center"><svg class="w-2.5 h-2.5 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="3"><path d="M5 12l4 4 10-10" /></svg></span>
            <p class="text-sm font-semibold text-gray-900">{{ fmt(timeline.late) }}</p>
            <p class="text-xs text-gray-600">{{ t('configuration.terms.markedLate') }}</p>
          </li>
        </ol>
      </div>
    </aside>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { requestChangeReason } from '@/composables/useChangeReason'
import { leaseDefaultsApi, type PaymentProfile, type BillingBasis, type PaymentFrequency, type DueDayOverflow } from '@/services/leaseDefaultsApi'

const { t, locale } = useI18n()

const FREQUENCIES = ['monthly', 'bimonthly', 'quarterly', 'quadrimonthly', 'semi_annually', 'annually'] as const
const basisOpts = [
  { v: 'advance' as const, title: 'configuration.terms.basis.advance', desc: 'configuration.terms.basis.advanceHelp' },
  { v: 'arrears' as const, title: 'configuration.terms.basis.arrears', desc: 'configuration.terms.basis.arrearsHelp' },
]
const overflowOpts = [
  { v: 'clamp' as const, title: 'configuration.terms.overflow.clamp' },
  { v: 'next_month' as const, title: 'configuration.terms.overflow.next_month' },
]
// Ultimate fallback only if the effective read fails entirely.
const FALLBACK = { basis: 'advance', frequency: 'monthly', dueDay: 1, dueDayOverflow: 'clamp', graceDays: 0 } as const
type Terms = { basis: BillingBasis; frequency: PaymentFrequency; dueDay: number; dueDayOverflow: DueDayOverflow; graceDays: number }

const profile = reactive<Terms>({ ...FALLBACK })
// The resolved baseline the form was loaded with (L0→L1→L2 effective). Save sends
// only the diff vs this, so inherited fields aren't forced into an L2 override.
let loaded: Terms = { ...FALLBACK }
const allInherited = ref(true)
const loading = ref(true)
const saving = ref(false)
const saved = ref(false)
const error = ref('')

// "Using default" = every field is still inherited from L0/L1 (no tenant override).
const isDefault = computed(() => allInherited.value)

function step(field: 'dueDay' | 'graceDays', delta: number, min: number, max: number) {
  profile[field] = Math.max(min, Math.min(max, (Number(profile[field]) || 0) + delta))
}
function clampDay() {
  profile.dueDay = Math.max(1, Math.min(31, Number(profile.dueDay) || 1))
}

const howItWorks = computed(() => {
  const freq = t(`leaseDefaults.profile.frequency.${profile.frequency}`).toLowerCase()
  const basis = t(`configuration.terms.basis.${profile.basis}`).toLowerCase()
  return t('configuration.terms.howItWorksSummary', { freq, basis, due: profile.dueDay, grace: profile.graceDays })
})

const sampleStart = (() => { const d = new Date(); return new Date(d.getFullYear(), d.getMonth(), 15) })()
const timeline = computed(() => {
  const dd = Math.max(1, Math.min(28, Number(profile.dueDay) || 1))
  const grace = Math.max(0, Number(profile.graceDays) || 0)
  const inv = new Date(sampleStart.getFullYear(), sampleStart.getMonth() + 1, dd)
  const windowEnd = new Date(inv); windowEnd.setDate(inv.getDate() + Math.max(grace - 1, 0))
  const late = new Date(inv); late.setDate(inv.getDate() + grace)
  return { start: sampleStart, inv, windowEnd, late, graceDays: grace }
})
function fmt(d: Date): string {
  return new Intl.DateTimeFormat(String(locale.value), { day: 'numeric', month: 'short', year: 'numeric' }).format(d)
}

const FIELDS = ['basis', 'frequency', 'due_day', 'due_day_overflow', 'grace_days'] as const

async function load() {
  try {
    const eff = await leaseDefaultsApi.getFinancialEffective()
    const v = eff.paymentProfile.effective
    const o = eff.paymentProfile.fieldOrigins || {}
    loaded = {
      basis: (v.basis as BillingBasis) || FALLBACK.basis,
      frequency: (v.frequency as PaymentFrequency) || FALLBACK.frequency,
      dueDay: (typeof v.due_day === 'number' && v.due_day > 0 ? v.due_day : FALLBACK.dueDay),
      dueDayOverflow: (v.due_day_overflow as DueDayOverflow) || FALLBACK.dueDayOverflow,
      graceDays: (typeof v.grace_days === 'number' ? v.grace_days : FALLBACK.graceDays),
    }
    allInherited.value = FIELDS.every((f) => (o[f] ?? 'inherited') === 'inherited')
  } catch {
    loaded = { ...FALLBACK }
    allInherited.value = true
  }
  Object.assign(profile, loaded)
}

onMounted(async () => { await load(); loading.value = false })

// Revert the form to the loaded (saved) values. A true "clear my L2 overrides to
// re-inherit L0/L1" needs a backend clear endpoint — tracked as a follow-up.
function reset() { Object.assign(profile, loaded) }

async function save() {
  const changed = profile.basis !== loaded.basis || profile.frequency !== loaded.frequency ||
    profile.dueDay !== loaded.dueDay || profile.dueDayOverflow !== loaded.dueDayOverflow ||
    profile.graceDays !== loaded.graceDays
  if (!changed) return
  const reason = await requestChangeReason({
    kind: 'save',
    summary: t('changeReason.summary.leaseDefaults'),
  })
  if (!reason) return
  saving.value = true
  saved.value = false
  error.value = ''
  try {
    // Send only changed fields so untouched ones stay inherited.
    const patch: PaymentProfile = {}
    if (profile.basis !== loaded.basis) patch.basis = profile.basis
    if (profile.frequency !== loaded.frequency) patch.frequency = profile.frequency
    if (profile.dueDay !== loaded.dueDay) patch.dueDay = profile.dueDay
    if (profile.dueDayOverflow !== loaded.dueDayOverflow) patch.dueDayOverflow = profile.dueDayOverflow
    if (profile.graceDays !== loaded.graceDays) patch.graceDays = profile.graceDays
    if (Object.keys(patch).length) await leaseDefaultsApi.updatePaymentProfile(patch, reason)
    await load()
    saved.value = true
    setTimeout(() => { saved.value = false }, 3000)
  } catch (e) {
    error.value = (e as Error)?.message || 'Failed to save'
  } finally {
    saving.value = false
  }
}
</script>
