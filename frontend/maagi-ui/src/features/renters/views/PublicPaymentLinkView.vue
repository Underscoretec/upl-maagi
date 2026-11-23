<!--
  PublicPaymentLinkView — /pay/:token. A renter pays a lease balance from a
  secure link (SMS / WhatsApp / email) without signing in. The token is the
  credential; every amount and rule is checked again on the server.
-->
<template>
  <div class="min-h-screen bg-slate-50 px-4 py-8 sm:py-12">
    <div class="mx-auto w-full max-w-md">
      <div class="mb-4 flex items-center justify-between">
        <p class="text-sm font-semibold text-slate-700" data-testid="paylink-agency">{{ summary?.agency_name || 'MAAGI' }}</p>
        <div class="flex gap-1 text-xs" role="group" :aria-label="t('payLink.language')">
          <button v-for="lang in ['fr', 'en']" :key="lang" type="button"
            class="rounded px-2 py-1 uppercase"
            :class="locale === lang ? 'bg-slate-800 text-white' : 'text-slate-500 hover:text-slate-800'"
            @click="locale = lang">{{ lang }}</button>
        </div>
      </div>

      <div class="rounded-2xl bg-white p-6 shadow-sm ring-1 ring-slate-200 sm:p-8">
        <!-- Loading -->
        <div v-if="state === 'loading'" class="py-10 text-center text-slate-500">{{ t('payLink.loading') }}</div>

        <!-- Link not usable -->
        <div v-else-if="state === 'invalid' || state === 'error' || state === 'expired' || state === 'revoked'" class="py-6 text-center" data-testid="paylink-unusable">
          <ExclamationTriangleIcon class="mx-auto mb-3 h-10 w-10 text-amber-500" aria-hidden="true" />
          <h1 class="text-lg font-semibold text-slate-900">{{ t(`payLink.unusable.${state}.title`) }}</h1>
          <p class="mt-2 text-sm text-slate-600">{{ t(`payLink.unusable.${state}.body`) }}</p>
        </div>

        <!-- Paid -->
        <div v-else-if="state === 'paid'" class="py-6 text-center" data-testid="paylink-paid">
          <CheckCircleIcon class="mx-auto mb-3 h-12 w-12 text-green-500" aria-hidden="true" />
          <h1 class="text-lg font-semibold text-slate-900">{{ t('payLink.paid.title') }}</h1>
          <p class="mt-2 text-sm text-slate-600">
            {{ payment ? t('payLink.paid.body', { amount: money(payment.amount, payment.currency) }) : t('payLink.paid.bodyNoAmount') }}
          </p>
          <div v-if="payment?.receipt_number" class="mt-5" data-testid="paylink-receipt">
            <button type="button" :disabled="downloading" data-testid="paylink-receipt-download"
              class="inline-flex items-center gap-2 rounded-lg border border-slate-300 bg-white px-4 py-2 text-sm font-medium text-slate-800 hover:bg-slate-50 disabled:opacity-50"
              @click="downloadReceipt">
              <ArrowDownTrayIcon class="h-4 w-4" aria-hidden="true" />
              {{ t('payLink.paid.downloadReceipt') }}
            </button>
            <p class="mt-2 text-xs text-slate-500">{{ t('payLink.paid.receiptNumber', { number: payment.receipt_number }) }}</p>
            <p v-if="receiptError" class="mt-2 text-xs text-red-600" data-testid="paylink-receipt-error">{{ t('payLink.paid.receiptError') }}</p>
          </div>
          <p v-else-if="payment && waitingReceipt" class="mt-4 text-xs text-slate-500" data-testid="paylink-receipt-pending">
            {{ t('payLink.paid.receiptPending') }}
          </p>
        </div>

        <!-- Waiting for the provider -->
        <div v-else-if="state === 'waiting'" class="py-6 text-center" data-testid="paylink-waiting">
          <ClockIcon class="mx-auto mb-3 h-12 w-12 text-amber-500" aria-hidden="true" />
          <h1 class="text-lg font-semibold text-slate-900">
            {{ payment?.provider === 'pispi' ? t('payLink.waiting.pispiTitle') : t('payLink.waiting.title') }}
          </h1>
          <p class="mt-2 text-sm text-slate-600">
            {{ payment?.provider === 'pispi' ? t('payLink.waiting.pispiBody', { amount: money(payment.amount, payment.currency) }) : t('payLink.waiting.body') }}
          </p>
          <!-- Dev/test only: the mock rail links to its stand-in banking app. -->
          <a v-if="mockApprovalUrl" :href="mockApprovalUrl" target="_blank" rel="noopener"
            data-testid="paylink-mock-approval" class="mt-4 inline-block text-sm font-medium text-blue-600 hover:text-blue-800">
            {{ t('payments.mobileMoney.status.mockApprovalLink') }}
          </a>
          <p v-if="pollTimedOut" class="mt-4 text-sm text-slate-600">{{ t('payLink.waiting.slow') }}</p>
          <button v-if="pollTimedOut" type="button" class="mt-2 text-sm font-medium text-blue-600" @click="startPolling">
            {{ t('payLink.waiting.checkAgain') }}
          </button>
        </div>

        <!-- Nothing to pay -->
        <div v-else-if="state === 'nothing'" class="py-6 text-center" data-testid="paylink-nothing">
          <CheckCircleIcon class="mx-auto mb-3 h-10 w-10 text-green-500" aria-hidden="true" />
          <h1 class="text-lg font-semibold text-slate-900">{{ t('payLink.nothing.title', { name: summary?.renter_first_name }) }}</h1>
          <p class="mt-2 text-sm text-slate-600">{{ t('payLink.nothing.body') }}</p>
        </div>

        <!-- Pay form -->
        <form v-else class="space-y-5" data-testid="paylink-form" @submit.prevent="submit">
          <div>
            <h1 class="text-lg font-semibold text-slate-900">{{ t('payLink.greeting', { name: summary?.renter_first_name }) }}</h1>
            <p v-if="summary?.property_label" class="text-sm text-slate-500">{{ summary.property_label }}</p>
          </div>

          <div v-if="notice" class="rounded-md bg-amber-50 p-3 text-sm text-amber-800" data-testid="paylink-notice">{{ notice }}</div>

          <div v-if="advance" class="rounded-xl bg-emerald-50 p-4" data-testid="paylink-advance">
            <p class="text-sm font-medium text-emerald-900">{{ t('payLink.advance.title') }}</p>
            <p class="mt-1 text-sm text-emerald-800">{{ t('payLink.advance.body') }}</p>
          </div>
          <div v-else class="rounded-xl bg-slate-50 p-4">
            <p class="text-xs uppercase tracking-wide text-slate-500">{{ t('payLink.amountDue') }}</p>
            <p class="text-2xl font-bold text-slate-900 tabular-nums" data-testid="paylink-balance">{{ money(balance, currency) }}</p>
            <ul v-if="summary?.balance?.breakdown?.length" class="mt-2 space-y-0.5 text-xs text-slate-600">
              <li v-for="line in summary.balance.breakdown" :key="line.invoice_id" class="flex justify-between gap-2">
                <span>{{ line.invoice_number }}<span v-if="line.is_penalty"> · {{ t('payLink.penalty') }}</span></span>
                <span class="tabular-nums">{{ money(line.outstanding, line.currency) }}</span>
              </li>
            </ul>
          </div>

          <div v-if="amountEditable">
            <label for="paylink-amount" class="block text-sm font-medium text-slate-700">{{ t('payLink.amountToPay') }}</label>
            <input id="paylink-amount" v-model.number="amount" type="number" min="1" step="1" inputmode="numeric"
              data-testid="paylink-amount"
              class="mt-1 block w-full rounded-lg border-slate-300 text-right tabular-nums shadow-sm focus:border-blue-500 focus:ring-blue-500" />
            <p v-if="advance" class="mt-1 text-xs text-slate-500">{{ t('payLink.advance.hint') }}</p>
            <p v-else-if="amountToPay > 0 && amountToPay < balance" class="mt-1 text-xs text-slate-500">{{ t('payLink.partialHint') }}</p>
            <p v-else-if="amountToPay > balance" class="mt-1 text-xs text-slate-500">{{ t('payLink.overpayHint') }}</p>
          </div>

          <fieldset>
            <legend class="text-sm font-medium text-slate-700">{{ t('payLink.chooseMethod') }}</legend>
            <div class="mt-2 grid gap-2">
              <label v-for="p in summary?.providers ?? []" :key="p"
                class="flex cursor-pointer items-center gap-3 rounded-lg border px-3 py-2.5 text-sm"
                :class="provider === p ? 'border-blue-500 bg-blue-50' : 'border-slate-200 hover:border-slate-300'">
                <input v-model="provider" type="radio" name="paylink-provider" :value="p" class="text-blue-600" />
                <span class="font-medium text-slate-900">{{ t(`payments.mobileMoney.providers.${p}`, p) }}</span>
              </label>
            </div>
          </fieldset>

          <!-- Payer identifier: saved (masked) or new -->
          <div v-if="provider">
            <div v-if="savedMasked" class="mb-2 space-y-1 text-sm">
              <label class="flex items-center gap-2">
                <input v-model="useSaved" type="radio" :value="true" name="paylink-saved" data-testid="paylink-use-saved" />
                <span>{{ t(isPISPI ? 'payLink.useSavedAlias' : 'payLink.useSavedPhone', { masked: savedMasked }) }}</span>
              </label>
              <label class="flex items-center gap-2">
                <input v-model="useSaved" type="radio" :value="false" name="paylink-saved" data-testid="paylink-use-other" />
                <span>{{ t(isPISPI ? 'payLink.useOtherAlias' : 'payLink.useOtherPhone') }}</span>
              </label>
            </div>
            <div v-if="!useSaved || !savedMasked">
              <label for="paylink-identifier" class="block text-sm font-medium text-slate-700">
                {{ isPISPI ? t('payments.mobileMoney.aliasLabel') : t('payments.mobileMoney.phoneLabel') }}
              </label>
              <input id="paylink-identifier" v-model="identifier" :type="isPISPI ? 'text' : 'tel'"
                :inputmode="isPISPI ? 'text' : 'tel'" autocomplete="off" data-testid="paylink-identifier"
                :placeholder="isPISPI ? t('payments.mobileMoney.aliasPlaceholder') : t('payments.mobileMoney.phonePlaceholder')"
                class="mt-1 block w-full rounded-lg border-slate-300 shadow-sm focus:border-blue-500 focus:ring-blue-500"
                :class="isPISPI ? 'font-mono text-sm' : ''" />
              <p class="mt-1 text-xs text-slate-500">{{ isPISPI ? t('payments.mobileMoney.aliasHelp') : t('payments.mobileMoney.phoneHelp') }}</p>
            </div>
          </div>

          <p v-if="error" class="rounded-md bg-red-50 p-3 text-sm text-red-700" data-testid="paylink-error">{{ error }}</p>

          <button type="submit" :disabled="!canSubmit || submitting" data-testid="paylink-submit"
            class="w-full rounded-lg bg-blue-600 py-3 text-sm font-semibold text-white shadow-sm hover:bg-blue-700 disabled:opacity-50">
            {{ submitting ? t('payLink.submitting') : t('payLink.pay', { amount: money(amountToPay, currency) }) }}
          </button>
          <p class="text-center text-xs text-slate-400">{{ t('payLink.expires', { date: expiresLabel }) }}</p>
        </form>
      </div>
      <p class="mt-4 text-center text-xs text-slate-400">{{ t('payLink.secure', { agency: summary?.agency_name || 'MAAGI' }) }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ArrowDownTrayIcon, CheckCircleIcon, ClockIcon, ExclamationTriangleIcon } from '@heroicons/vue/24/outline'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import paymentLinkApi, { type PublicLinkPayment, type PublicPaymentLinkSummary } from '../services/paymentLinkApi'

const { t, locale } = useI18n()
const route = useRoute()
const token = computed(() => String(route.params.token ?? ''))

type State = 'loading' | 'invalid' | 'error' | 'expired' | 'revoked' | 'paid' | 'waiting' | 'nothing' | 'form'
const state = ref<State>('loading')
const summary = ref<PublicPaymentLinkSummary | null>(null)
const payment = ref<PublicLinkPayment | null>(null)
const notice = ref('')
const error = ref('')

const provider = ref('')
const identifier = ref('')
const useSaved = ref(true)
// Empty ('') until the renter types, so paying ahead starts blank rather than 0.
const amount = ref<number | ''>('')
const submitting = ref(false)
const downloading = ref(false)
const receiptError = ref(false)
const waitingReceipt = ref(false)

const currency = computed(() => summary.value?.balance?.currency ?? 'XOF')
const balance = computed(() => summary.value?.balance?.balance ?? 0)
// Nothing due but the agency accepts overpayment: the renter may pay ahead (kept as credit).
const advance = computed(() => !!summary.value && balance.value <= 0 && summary.value.allow_overpay)
const amountEditable = computed(() => !!summary.value && (advance.value || summary.value.allow_partial || summary.value.allow_overpay))
const amountToPay = computed(() => {
  const typed = Number(amount.value) || 0
  if (advance.value) return typed > 0 ? Math.round(typed) : 0
  return amountEditable.value && typed > 0 ? Math.round(typed) : balance.value
})
const isPISPI = computed(() => provider.value === 'pispi')
const savedMasked = computed(() => {
  const s = summary.value?.saved
  if (!s || s.provider !== provider.value) return ''
  return (isPISPI.value ? s.alias_masked : s.phone_masked) ?? ''
})
const mockApprovalUrl = computed(() => {
  const u = payment.value?.payment_data?.mock_approval_url
  return typeof u === 'string' ? u : ''
})
const expiresLabel = computed(() =>
  summary.value ? new Date(summary.value.expires_at).toLocaleString(locale.value === 'fr' ? 'fr-FR' : 'en-GB', { dateStyle: 'medium', timeStyle: 'short' }) : ''
)

// The API client throws MAAGIApiError (status, code); a raw axios error carries
// them under response. Read either.
type ApiErr = { status?: number; code?: string; response?: { status?: number; data?: { code?: string } } }
function apiErrorStatus(err: unknown): number | undefined {
  const e = err as ApiErr
  return e?.status ?? e?.response?.status
}
function apiErrorCode(err: unknown): string | undefined {
  const e = err as ApiErr
  return e?.code ?? e?.response?.data?.code
}

function money(minor: number, cur: string): string {
  return formatMoney(fromMinorUnits(minor, cur), cur)
}

const PISPI_ALIAS_RE = /^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|\+?[0-9][0-9\s.-]{7,18})$/
const PHONE_RE = /^\+?[0-9][0-9\s-]{6,17}$/

const canSubmit = computed(() => {
  if (!provider.value || amountToPay.value < 1) return false
  if (amountEditable.value && summary.value && !advance.value) {
    if (amountToPay.value < balance.value && !summary.value.allow_partial) return false
    if (amountToPay.value > balance.value && !summary.value.allow_overpay) return false
  }
  if (savedMasked.value && useSaved.value) return true
  return identifier.value.trim().length > 0
})

watch(provider, () => {
  identifier.value = ''
  useSaved.value = true
})

const TERMINAL_FAILED = ['failed', 'cancelled', 'expired']

function applyPayment(p: PublicLinkPayment | null | undefined): void {
  payment.value = p ?? null
  if (!p) return
  if (p.status === 'completed') {
    state.value = 'paid'
    if (!p.receipt_number) waitForReceipt()
  } else if (TERMINAL_FAILED.includes(p.status)) {
    notice.value = t(`payLink.outcome.${p.status}`)
    state.value = balance.value > 0 || advance.value ? 'form' : 'nothing'
  } else {
    state.value = 'waiting'
    startPolling()
  }
}

async function load(): Promise<void> {
  try {
    const s = await paymentLinkApi.get(token.value)
    summary.value = s
    amount.value = (s.balance?.balance ?? 0) > 0 ? (s.balance?.balance as number) : ''
    provider.value = s.saved && s.providers.includes(s.saved.provider) ? s.saved.provider : s.providers[0] ?? ''
    if (s.status === 'used') {
      state.value = 'paid'
      payment.value = s.payment ?? null
      if (payment.value && !payment.value.receipt_number) waitForReceipt()
      return
    }
    if (s.status !== 'active') {
      state.value = s.status
      return
    }
    const canPayAhead = s.allow_overpay && s.providers.length > 0
    state.value = (s.balance?.balance ?? 0) > 0 || canPayAhead ? 'form' : 'nothing'
    if (route.query.status === 'cancelled') notice.value = t('payLink.outcome.cancelled')
    else if (s.payment) applyPayment(s.payment)
  } catch (err: unknown) {
    state.value = apiErrorStatus(err) === 404 ? 'invalid' : 'error'
  }
}

async function submit(): Promise<void> {
  error.value = ''
  notice.value = ''
  const reuse = !!savedMasked.value && useSaved.value
  const id = identifier.value.trim()
  if (!reuse) {
    if (isPISPI.value && !PISPI_ALIAS_RE.test(id)) {
      error.value = t('payments.mobileMoney.errors.aliasInvalid')
      return
    }
    if (!isPISPI.value && !PHONE_RE.test(id)) {
      error.value = t('payments.mobileMoney.errors.phoneInvalid')
      return
    }
  }
  submitting.value = true
  try {
    const p = await paymentLinkApi.startPayment(token.value, {
      provider: provider.value,
      use_saved: reuse || undefined,
      phone: !reuse && !isPISPI.value ? id : undefined,
      payer_alias: !reuse && isPISPI.value ? id : undefined,
      amount: amountEditable.value ? amountToPay.value : undefined,
    })
    if (p.redirect_url) {
      window.location.href = p.redirect_url
      return
    }
    applyPayment(p)
  } catch (err: unknown) {
    const code = apiErrorCode(err)
    const key = code ? `payLink.errors.${code}` : ''
    const localized = key ? t(key) : ''
    error.value = (localized && localized !== key ? localized : '') || t('payLink.errors.generic')
  } finally {
    submitting.value = false
  }
}

// ─── polling ──────────────────────────────────────────────────────────────────
let timer: ReturnType<typeof setTimeout> | null = null
const pollTimedOut = ref(false)
const POLL_MS = 3000
const POLL_MAX = 60 // ~3 minutes

function stopPolling(): void {
  if (timer) clearTimeout(timer)
  timer = null
}

function startPolling(): void {
  stopPolling()
  pollTimedOut.value = false
  let n = 0
  const tick = async () => {
    if (!payment.value) return
    try {
      const p = await paymentLinkApi.getPayment(token.value, payment.value.id)
      if (p.status === 'completed' || TERMINAL_FAILED.includes(p.status)) {
        stopPolling()
        applyPayment(p)
        return
      }
      payment.value = p
    } catch {
      // transient — keep polling
    }
    n += 1
    if (n >= POLL_MAX) {
      pollTimedOut.value = true
      return
    }
    timer = setTimeout(tick, POLL_MS)
  }
  timer = setTimeout(tick, POLL_MS)
}

// The receipt is issued just after the payment completes: check a few times.
const RECEIPT_TRIES = 10
let receiptTimer: ReturnType<typeof setTimeout> | null = null

function waitForReceipt(): void {
  if (receiptTimer) clearTimeout(receiptTimer)
  waitingReceipt.value = true
  let n = 0
  const tick = async () => {
    if (!payment.value) return
    try {
      const p = await paymentLinkApi.getPayment(token.value, payment.value.id)
      if (p.receipt_number) {
        payment.value = p
        waitingReceipt.value = false
        return
      }
    } catch {
      // transient — try again
    }
    n += 1
    if (n >= RECEIPT_TRIES) {
      waitingReceipt.value = false
      return
    }
    receiptTimer = setTimeout(tick, POLL_MS)
  }
  receiptTimer = setTimeout(tick, POLL_MS)
}

async function downloadReceipt(): Promise<void> {
  if (!payment.value) return
  downloading.value = true
  receiptError.value = false
  try {
    const blob = await paymentLinkApi.downloadReceipt(token.value, payment.value.id)
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `${payment.value.receipt_number || 'receipt'}.pdf`
    document.body.appendChild(a)
    a.click()
    a.remove()
    URL.revokeObjectURL(url)
  } catch {
    receiptError.value = true
  } finally {
    downloading.value = false
  }
}

onMounted(load)
onBeforeUnmount(() => {
  stopPolling()
  if (receiptTimer) clearTimeout(receiptTimer)
})
</script>
