<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { RouterLink } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import i18next from 'i18next'
import { useToast } from '@/composables/useToast'
import {
  Receipt,
  FileText,
  Users,
  ChevronRight,
  ChevronLeft,
  ChevronDown,
  Loader2,
  CheckCircle,
  AlertCircle,
  Check,
} from 'lucide-vue-next'
import { Sheet } from '@/components/ui/sheet'
import Button from '@/components/ui/Button.vue'
import SearchableSelect from '@/components/ui/SearchableSelect.vue'
import DatePicker from '@/components/ui/DatePicker.vue'
import Input from '@/components/ui/input/Input.vue'
import Label from '@/components/ui/label/Label.vue'
import ChequePaymentFields from '@/components/payments/ChequePaymentFields.vue'
import { rentalPaymentApi, type PaymentMethod } from '@/services/rentalPaymentApi'
import { paymentMethodApi } from '@/services/paymentMethodApi'
import { paymentApi } from '@/services/paymentApi'
import { toMinorUnits } from '@/utils/currency'
import { invoiceApi } from '@/services/invoiceApi'
import { leaseApi } from '@/services/leaseApi'
import { ownerApi } from '@/services/ownerApi'
import type { Lease } from '@/services/leaseApi'
import type { RentalInvoice } from '@/types/invoice'
import type { PaymentWaveSchedule } from '@/types/owner'

const props = withDefaults(
  defineProps<{
    open: boolean
    /**
     * When the caller knows the payment type up-front (e.g. opened from a
     * prospect detail page, where "owner payout" is irrelevant), set `scope`
     * to that type. The wizard pre-selects it and skips step 1 entirely.
     * Omit for the global Payment Center, where the picker is still useful.
     */
    scope?: 'rent' | 'invoice' | 'owner'
  }>(),
  { scope: undefined },
)
const emit = defineEmits<{ (e: 'update:open', v: boolean): void; (e: 'success'): void }>()

const { t } = useTranslation()
const toast = useToast()

const step = ref(1)
const totalSteps = 4
const paymentType = ref<'rent' | 'invoice' | 'owner'>('invoice')
const selectedLeaseId = ref('')
const selectedInvoiceId = ref('')
const amount = ref<number>(0)
const currency = ref('XOF')
const paymentMethod = ref<string>('cash')
const paymentMethodValue = computed(() => paymentMethod.value ?? 'cash')
function setPaymentMethod(v: string | undefined) {
  paymentMethod.value = v && v.length > 0 ? v : 'cash'
}
const defaultPaymentDate = (): string => (new Date().toISOString().split('T')[0] ?? '')
const paymentDate = ref<string>(defaultPaymentDate())
const paymentDateModel = computed({
  get: () => paymentDate.value,
  set: (v: string) => { paymentDate.value = (v && v.length > 0 ? v : '') || defaultPaymentDate() },
})
const notes = ref('')
const payerEmail = ref('')
const payerPhone = ref('')

// Owner payout (payment waves)
const now = new Date()
const ownerMonth = ref(now.getMonth() + 1)
const ownerYear = ref(now.getFullYear())
const ownerWave = ref<1 | 2>(1)
const ownerDryRun = ref(false)
const ownerSchedule = ref<PaymentWaveSchedule | null>(null)
const isLoadingOwnerSchedule = ref(false)
const ownerScheduleError = ref<string | null>(null)

const isSubmitting = ref(false)
const isSuccess = ref(false)

const monthOptions = computed(() => {
  const locale = (i18next.language || 'en').toLowerCase().startsWith('fr') ? 'fr-FR' : 'en-US'
  return Array.from({ length: 12 }, (_, i) => ({
    value: i + 1,
    label: new Date(2000, i).toLocaleString(locale, { month: 'long' }),
  }))
})
const yearOptions = Array.from({ length: 5 }, (_, i) => now.getFullYear() - 2 + i)

const selectedMonthLabel = computed(
  () => monthOptions.value.find((o) => o.value === ownerMonth.value)?.label ?? '',
)

const isMonthOpen = ref(false)
const isYearOpen = ref(false)
const monthRef = ref<HTMLElement | null>(null)
const yearRef = ref<HTMLElement | null>(null)

const toggleMonth = () => {
  isMonthOpen.value = !isMonthOpen.value
  if (isMonthOpen.value) isYearOpen.value = false
}
const toggleYear = () => {
  isYearOpen.value = !isYearOpen.value
  if (isYearOpen.value) isMonthOpen.value = false
}
const pickMonth = (value: number) => {
  ownerMonth.value = value
  isMonthOpen.value = false
}
const pickYear = (value: number) => {
  ownerYear.value = value
  isYearOpen.value = false
}

const handleClickOutside = (event: MouseEvent) => {
  if (monthRef.value && !monthRef.value.contains(event.target as Node)) {
    isMonthOpen.value = false
  }
  if (yearRef.value && !yearRef.value.contains(event.target as Node)) {
    isYearOpen.value = false
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
  // Prefetch the catalog so the dropdown is populated by the time the
  // operator reaches step 3. Failures fall back to the static list silently.
  void loadPaymentMethods()
})
onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})

// Options for step 1
// Scoped to two top-level payment sources for now per product direction:
// "Renter via invoice" and "Owner". The standalone "Rent payment" option
// is removed — rent collection now happens via the invoice path (renter
// pays the invoice for that month). The full set returns when the
// payment-source backend model is finalised.
const paymentTypeOptions = [
  { value: 'invoice', label: t('features.payments.wizard.typeRenterViaInvoice', 'Renter via invoice'), description: t('features.payments.wizard.typeRenterViaInvoiceDesc', 'Renter pays the invoice for rent or charges'), icon: FileText },
  { value: 'owner', label: t('features.payments.wizard.typeOwner', 'Owner'), description: t('features.payments.wizard.typeOwnerDesc', 'Process payment wave for owner payouts'), icon: Users },
]

// Leases for rent
const leases = ref<Lease[]>([])
const isLoadingLeases = ref(false)
const leaseOptions = computed(() =>
  leases.value.map((l) => ({
    value: l.id,
    label: [l.lease_number, l.property_name || l.property_code, l.renter_name].filter(Boolean).join(' · ') || l.id,
  })),
)

// Invoices for invoice pay (unpaid/sent)
const invoices = ref<RentalInvoice[]>([])
const isLoadingInvoices = ref(false)
const invoiceOptions = computed(() =>
  invoices.value.map((inv) => ({
    value: inv.id,
    label: `${inv.invoice_number ?? inv.id.slice(0, 8)} · ${inv.renter_name ?? '—'} · ${formatAmount(inv.total_amount ?? 0)} ${inv.currency ?? 'XOF'}`,
  })),
)

const selectedLease = computed(() => leases.value.find((l) => l.id === selectedLeaseId.value))
const selectedInvoice = computed(() => invoices.value.find((i) => i.id === selectedInvoiceId.value))

function formatAmount(n: number) {
  return String(Math.round(n)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
}

const canProceedStep1 = computed(() => !!paymentType.value)
const canProceedStep2 = computed(() => {
  if (paymentType.value === 'rent') return !!selectedLeaseId.value
  if (paymentType.value === 'invoice') return !!selectedInvoiceId.value
  return !!ownerMonth.value && !!ownerYear.value
})
const canProceedStep3 = computed(() => {
  if (paymentType.value === 'owner') return !!ownerWave.value
  const amt = Number(amount.value)
  const baseValid = amt > 0 && !!paymentDate.value && !!paymentMethod.value && !!currency.value
  // Cheque requires bank + number; same gating as the lease-detail process
  // modal so the wizard's accepted-record contract matches.
  if (paymentMethod.value === 'check') {
    const hasBank = !!chequeFields.value.cheque_bank?.trim()
    const hasNumber = !!chequeFields.value.cheque_number?.trim()
    if (!hasBank || !hasNumber) return false
  }
  if (paymentType.value === 'invoice') {
    // Payment provider needs payer contact; fall back to invoice data if user didn't retype it
    const email = (payerEmail.value?.trim() || selectedInvoice.value?.renter_email?.trim() || '')
    const phone = (payerPhone.value?.trim() || selectedInvoice.value?.renter_phone?.trim() || '')
    return baseValid && !!email && !!phone
  }
  return baseValid
})
const canSubmit = computed(() => canProceedStep2.value && canProceedStep3.value)

// Load leases when wizard opens and type is rent
watch(
  () => [props.open, paymentType.value],
  async ([open, type]) => {
    if (!open) return
    if (type === 'rent' && leases.value.length === 0) {
      isLoadingLeases.value = true
      try {
        const res = await leaseApi.listLeases({ page: 1, page_size: 100 })
        leases.value = res.leases ?? []
      } catch (e) {
        console.error('Failed to load leases', e)
        toast.error(t('features.payments.wizard.loadLeasesError', 'Failed to load leases'))
      } finally {
        isLoadingLeases.value = false
      }
    }
    if (type === 'invoice' && invoices.value.length === 0) {
      isLoadingInvoices.value = true
      try {
        const res = await invoiceApi.getInvoices({ page: 1, page_size: 100, status: 'unpaid' })
        invoices.value = res.data?.invoices ?? []
      } catch (e) {
        console.error('Failed to load invoices', e)
        toast.error(t('features.payments.wizard.loadInvoicesError', 'Failed to load invoices'))
      } finally {
        isLoadingInvoices.value = false
      }
    }
  },
)

// Load owner payment wave schedule when step >= 2 and type is owner
watch(
  () => [props.open, paymentType.value, step.value, ownerMonth.value, ownerYear.value],
  async ([open, type, s]) => {
    const stepNum = typeof s === 'number' ? s : 0
    if (!open || type !== 'owner' || stepNum < 2) return
    isLoadingOwnerSchedule.value = true
    ownerScheduleError.value = null
    try {
      ownerSchedule.value = await ownerApi.getPaymentWaveSchedule(ownerMonth.value, ownerYear.value)
    } catch (e) {
      console.error('Failed to load payment wave schedule', e)
      ownerScheduleError.value = 'unavailable'
      ownerSchedule.value = null
      const friendlyMessage = t('features.payments.wizard.ownerScheduleNotAvailable', 'Payment wave schedule is not available')
      toast.error(friendlyMessage)
    } finally {
      isLoadingOwnerSchedule.value = false
    }
  },
)

// When lease/invoice selected, prefill amount and currency
watch(selectedLease, (l) => {
  if (l?.monthly_rent?.amount != null && amount.value <= 0) {
    amount.value = l.monthly_rent.amount
    currency.value = l.monthly_rent.currency ?? 'XOF'
  }
})
watch(selectedInvoice, (inv) => {
  if (!inv) return
  if (amount.value <= 0) {
    amount.value = inv.total_amount ?? 0
    currency.value = inv.currency ?? 'XOF'
  }
  if (!payerEmail.value && inv.renter_email) payerEmail.value = inv.renter_email
  if (!payerPhone.value && inv.renter_phone) payerPhone.value = inv.renter_phone ?? ''
})

function nextStep() {
  if (step.value < totalSteps) step.value++
}
function prevStep() {
  const min = props.scope ? 2 : 1
  if (step.value > min) step.value--
}

// When the caller fixes the scope (e.g. prospect flow), skip step 1 every
// time the wizard opens — and lock paymentType to that scope so the user
// can't drop into a different branch by editing local state.
watch(
  () => [props.open, props.scope] as const,
  ([open, scope]) => {
    if (open && scope) {
      paymentType.value = scope
      step.value = 2
    }
  },
  { immediate: true },
)

function close() {
  emit('update:open', false)
  setTimeout(() => {
    // Respect a caller-fixed scope across opens so reopening the wizard from
    // a prospect doesn't bounce back to step 1.
    step.value = props.scope ? 2 : 1
    paymentType.value = props.scope ?? 'invoice'
    selectedLeaseId.value = ''
    selectedInvoiceId.value = ''
    amount.value = 0
    currency.value = 'XOF'
    paymentMethod.value = 'cash'
    chequeFields.value = { cheque_bank: '', cheque_number: '', cheque_scan_id: undefined }
    paymentDate.value = defaultPaymentDate()
    notes.value = ''
    payerEmail.value = ''
    payerPhone.value = ''
    ownerSchedule.value = null
    ownerScheduleError.value = null
    ownerWave.value = 1
    ownerDryRun.value = false
    isSuccess.value = false
  }, 300)
}

function formatWavePrice(amount: number, currency = 'XOF') {
  const f = String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return (currency === 'XOF' || currency === 'XAF') ? `${f} FCFA` : `${f} ${currency}`
}

async function submit() {
  if (!canSubmit.value) return
  isSubmitting.value = true
  try {
    // Normalize wizard's selected method to the canonical backend slug.
    // The catalog from /payments/methods returns codes the backend accepts
    // directly; we only keep the legacy `djamo → card` alias for the
    // hardcoded fallback list.
    const normalizedMethod = (paymentMethod.value === 'djamo'
      ? 'card'
      : (paymentMethod.value ?? 'cash')) as PaymentMethod
    if (paymentType.value === 'rent') {
      if (!selectedLease.value) throw new Error('Lease not selected')
      const dueDateVal = paymentDate.value ?? ''
      const dueDate = dueDateVal.includes('T') ? dueDateVal : `${dueDateVal}T00:00:00Z`
      const created = await rentalPaymentApi.createPayment({
        lease_id: selectedLease.value.id,
        amount_due: { amount: Number(amount.value), currency: currency.value },
        due_date: dueDate as string,
      })
      const isCheque = normalizedMethod === 'check'
      await rentalPaymentApi.processPayment(created.id, {
        amount_paid: { amount: Number(amount.value), currency: currency.value },
        payment_method: normalizedMethod,
        // Transaction ID is always auto-generated. Same pattern as the OG
        // POC: `${METHOD}-${epoch_ms}`. Previously this re-used the notes
        // field, which conflated transaction reference with free-form
        // notes — typing notes would overwrite the transaction id with
        // user prose.
        transaction_id: `${normalizedMethod.toUpperCase()}-${Date.now()}`,
        payment_notes: notes.value?.trim() || undefined,
        // Cheque metadata — only included when the operator picked Cheque.
        // The backend persists them in payment metadata and the wave-4
        // clearance workflow uses them on the audit timeline.
        ...(isCheque
          ? {
              cheque_bank: chequeFields.value.cheque_bank?.trim() || undefined,
              cheque_number: chequeFields.value.cheque_number?.trim() || undefined,
              cheque_scan_id: chequeFields.value.cheque_scan_id || undefined,
            }
          : {}),
      })
      toast.success(t('features.payments.wizard.rentRecorded', 'Rent payment recorded'))
    } else if (paymentType.value === 'invoice') {
      if (!selectedInvoice.value) throw new Error('Invoice not selected')
      const docId = selectedInvoice.value.id
      const amountCents = toMinorUnits(Number(amount.value), currency.value)
      // `payDocument` types `payment_method` more narrowly than the wizard's
      // canonical `PaymentMethod` union (which includes `check`/`other`).
      // Cast on the call site — the backend accepts the wider set.
      await paymentApi.payDocument(docId, {
        amount: amountCents,
        currency: currency.value as 'XOF',
        provider: 'manual',
        payment_method: normalizedMethod as 'card' | 'cash' | 'bank_transfer' | 'orange_money' | 'wave' | 'mtn_money',
        payer_email: payerEmail.value || selectedInvoice.value.renter_email || '',
        payer_phone: payerPhone.value || selectedInvoice.value.renter_phone || '',
        return_url: `${window.location.origin}/payment/return?invoiceId=${docId}`,
      })
      toast.success(t('features.payments.wizard.invoicePaid', 'Invoice payment recorded'))
    } else {
      // Owner payout: process payment wave
      const result = await ownerApi.processPaymentWave({
        wave_number: ownerWave.value,
        month: ownerMonth.value,
        year: ownerYear.value,
        dry_run: ownerDryRun.value,
      })
      if (ownerDryRun.value) {
        toast.success(t('features.payments.wizard.ownerDryRunComplete', 'Dry run complete'))
      } else {
        toast.success(
          t('features.payments.wizard.ownerWaveProcessed', 'Payment wave processed') +
            `: ${result.successful_payouts} ok, ${result.failed_payouts} failed`,
        )
      }
    }
    isSuccess.value = true
    emit('success')
    setTimeout(close, 1500)
  } catch (e: unknown) {
    console.error('Record payment failed', e)
    const msg = e instanceof Error ? e.message : (e as { response?: { data?: { message?: string } } })?.response?.data?.message
    toast.error(msg || t('features.payments.wizard.submitError', 'Failed to record payment'))
  } finally {
    isSubmitting.value = false
  }
}

// Payment-method options are loaded from the backend catalog
// (GET /payments/methods, PR #474) so the wizard surfaces the same
// tenant-aware list used elsewhere (LeaseDetailPage's process modal does the
// same fetch). The static fallback below — including cheque, bank deposit,
// Moov Money, and "Other" — matches the lease-detail fallback so prospect
// flow and lease flow always agree on what methods can be picked.
const STATIC_PAYMENT_METHODS_FALLBACK: { value: string; label: string }[] = [
  { value: 'cash',          label: t('features.payments.methods.cash', 'Cash') },
  { value: 'bank_transfer', label: t('features.payments.methods.bank_transfer', 'Bank transfer') },
  { value: 'bank_deposit', label: t('features.payments.methods.bank_deposit', 'Bank deposit') },
  { value: 'orange_money',  label: t('features.payments.methods.orange_money', 'Orange Money') },
  { value: 'moov_money',    label: t('features.payments.methods.moov_money', 'Moov Money') },
  { value: 'wave',          label: t('features.payments.methods.wave', 'Wave') },
  { value: 'mtn_momo',      label: t('features.payments.methods.mtn_momo', 'MTN Mobile Money') },
  { value: 'check',         label: t('features.payments.methods.check', 'Cheque') },
  { value: 'card',          label: t('features.payments.methods.card', 'Card') },
  { value: 'other',         label: t('features.payments.methods.other', 'Other') },
]
const paymentMethodOptions = ref<{ value: string; label: string }[]>(STATIC_PAYMENT_METHODS_FALLBACK)

async function loadPaymentMethods() {
  try {
    const items = await paymentMethodApi.listPaymentMethods()
    if (items.length === 0) return
    const isFr = (i18next.language || 'en').toLowerCase().startsWith('fr')
    paymentMethodOptions.value = items.map((m) => ({
      value: m.code,
      label: (isFr ? m.label_fr : m.label_en) ||
        t(`features.payments.methods.${m.code}`, { defaultValue: isFr ? m.label_fr : m.label_en }) as string,
    }))
  } catch (err) {
    // Network/permission failure: silently keep the static fallback so the
    // wizard remains usable.
    console.warn('Payment methods endpoint unavailable, using static fallback:', err)
  }
}

// Cheque metadata captured when `paymentMethod === 'check'`. Shape matches
// what `rentalPaymentApi.processPayment` accepts so the prospect-flow first
// payment and the lease-detail payment use the SAME persistence path —
// no per-flow drift in what gets recorded for a cheque.
const chequeFields = ref<{ cheque_bank: string; cheque_number: string; cheque_scan_id?: string }>({
  cheque_bank: '',
  cheque_number: '',
  cheque_scan_id: undefined,
})
</script>

<template>
  <Sheet :open="open" direction="right" class="max-w-lg" @update:open="$emit('update:open', $event)">
    <div class="flex flex-col h-full">
      <div class="shrink-0 px-6 py-4 border-b border-border">
        <div class="flex items-center justify-between">
          <h2 class="text-lg font-semibold text-foreground flex items-center gap-2">
            <Receipt class="h-5 w-5 text-primary" />
            {{ t('features.payments.wizard.title', 'Record payment') }}
          </h2>
          <Button v-if="!isSuccess" variant="ghost" size="sm" @click="close">×</Button>
        </div>
        <div class="flex gap-2 mt-3">
          <template v-for="s in totalSteps" :key="s">
            <div
              :class="[
                'h-1.5 flex-1 rounded-full transition-colors',
                step >= s ? 'bg-primary' : 'bg-muted',
              ]"
            />
          </template>
        </div>
      </div>

      <div class="flex-1 overflow-y-auto p-6">
        <template v-if="isSuccess">
          <div class="flex flex-col items-center justify-center py-12 text-center">
            <CheckCircle class="h-16 w-16 text-green-600 mb-4" />
            <p class="text-lg font-medium text-foreground">{{ t('features.payments.wizard.success', 'Payment recorded') }}</p>
          </div>
        </template>

        <template v-else>
          <!-- Step 1: Payment type -->
          <div v-show="step === 1" class="space-y-4">
            <p class="text-sm text-muted-foreground">{{ t('features.payments.wizard.step1Hint', 'What are you recording?') }}</p>
            <div class="grid gap-3">
              <button
                v-for="opt in paymentTypeOptions"
                :key="opt.value"
                type="button"
                :class="[
                  'flex items-start gap-4 rounded-xl border-2 p-4 text-left transition-colors',
                  paymentType === opt.value
                    ? 'border-primary bg-primary/5'
                    : 'border-border hover:border-primary/50 hover:bg-muted/50',
                ]"
                @click="paymentType = opt.value as 'rent' | 'invoice' | 'owner'"
              >
                <component :is="opt.icon" class="h-6 w-6 shrink-0 text-primary" />
                <div>
                  <p class="font-medium text-foreground">{{ opt.label }}</p>
                  <p class="text-sm text-muted-foreground">{{ opt.description }}</p>
                </div>
              </button>
            </div>
          </div>

          <!-- Step 2: Context (lease, invoice, or owner month/year) -->
          <div v-show="step === 2" class="space-y-4">
            <p v-if="paymentType === 'rent'" class="text-sm text-muted-foreground">{{ t('features.payments.wizard.selectLease', 'Select the lease for this payment') }}</p>
            <p v-else-if="paymentType === 'invoice'" class="text-sm text-muted-foreground">{{ t('features.payments.wizard.selectInvoice', 'Select the invoice to pay') }}</p>
            <p v-else class="text-sm text-muted-foreground">{{ t('features.payments.wizard.ownerSelectPeriod', 'Select month and year for the payment wave') }}</p>
            <div v-if="paymentType === 'rent'" class="space-y-3">
              <SearchableSelect
                v-model="selectedLeaseId"
                :options="leaseOptions"
                :loading="isLoadingLeases"
                :placeholder="t('features.payments.wizard.leasePlaceholder', 'Search lease...')"
              />
            </div>
            <div v-else-if="paymentType === 'invoice'">
              <SearchableSelect
                v-model="selectedInvoiceId"
                :options="invoiceOptions"
                :loading="isLoadingInvoices"
                :placeholder="t('features.payments.wizard.invoicePlaceholder', 'Search invoice...')"
              />
            </div>
            <div v-else class="grid grid-cols-2 gap-3">
              <div class="space-y-2">
                <Label>{{ t('features.payments.wizard.month', 'Month') }}</Label>
                <div ref="monthRef" class="relative">
                  <button
                    type="button"
                    @click.stop="toggleMonth"
                    :aria-expanded="isMonthOpen"
                    aria-haspopup="listbox"
                    class="w-full inline-flex items-center justify-between gap-3 rounded-lg border border-input bg-background px-3 py-2 text-sm text-foreground hover:border-primary/40 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary transition-colors"
                  >
                    <span class="capitalize">{{ selectedMonthLabel }}</span>
                    <ChevronDown
                      :class="['w-4 h-4 text-muted-foreground transition-transform', isMonthOpen && 'rotate-180']"
                    />
                  </button>
                  <Transition
                    enter-active-class="transition ease-out duration-150"
                    enter-from-class="opacity-0 scale-95 -translate-y-1"
                    enter-to-class="opacity-100 scale-100 translate-y-0"
                    leave-active-class="transition ease-in duration-100"
                    leave-from-class="opacity-100"
                    leave-to-class="opacity-0 scale-95"
                  >
                    <ul
                      v-if="isMonthOpen"
                      role="listbox"
                      class="absolute left-0 right-0 mt-2 max-h-64 overflow-auto rounded-lg border border-border bg-card shadow-lg py-1 z-30"
                    >
                      <li
                        v-for="opt in monthOptions"
                        :key="opt.value"
                        role="option"
                        :aria-selected="opt.value === ownerMonth"
                        @click="pickMonth(opt.value)"
                        :class="[
                          'flex items-center gap-2 px-3 py-2 text-sm cursor-pointer transition-colors',
                          opt.value === ownerMonth
                            ? 'bg-primary/10 text-primary font-medium'
                            : 'text-foreground hover:bg-primary/5 hover:text-primary',
                        ]"
                      >
                        <Check v-if="opt.value === ownerMonth" class="w-4 h-4 text-primary" />
                        <span v-else class="w-4 h-4" />
                        <span class="flex-1 capitalize">{{ opt.label }}</span>
                      </li>
                    </ul>
                  </Transition>
                </div>
              </div>
              <div class="space-y-2">
                <Label>{{ t('features.payments.wizard.year', 'Year') }}</Label>
                <div ref="yearRef" class="relative">
                  <button
                    type="button"
                    @click.stop="toggleYear"
                    :aria-expanded="isYearOpen"
                    aria-haspopup="listbox"
                    class="w-full inline-flex items-center justify-between gap-3 rounded-lg border border-input bg-background px-3 py-2 text-sm text-foreground hover:border-primary/40 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary transition-colors"
                  >
                    <span>{{ ownerYear }}</span>
                    <ChevronDown
                      :class="['w-4 h-4 text-muted-foreground transition-transform', isYearOpen && 'rotate-180']"
                    />
                  </button>
                  <Transition
                    enter-active-class="transition ease-out duration-150"
                    enter-from-class="opacity-0 scale-95 -translate-y-1"
                    enter-to-class="opacity-100 scale-100 translate-y-0"
                    leave-active-class="transition ease-in duration-100"
                    leave-from-class="opacity-100"
                    leave-to-class="opacity-0 scale-95"
                  >
                    <ul
                      v-if="isYearOpen"
                      role="listbox"
                      class="absolute left-0 right-0 mt-2 rounded-lg border border-border bg-card shadow-lg py-1 z-30"
                    >
                      <li
                        v-for="y in yearOptions"
                        :key="y"
                        role="option"
                        :aria-selected="y === ownerYear"
                        @click="pickYear(y)"
                        :class="[
                          'flex items-center gap-2 px-3 py-2 text-sm cursor-pointer transition-colors',
                          y === ownerYear
                            ? 'bg-primary/10 text-primary font-medium'
                            : 'text-foreground hover:bg-primary/5 hover:text-primary',
                        ]"
                      >
                        <Check v-if="y === ownerYear" class="w-4 h-4 text-primary" />
                        <span v-else class="w-4 h-4" />
                        <span class="flex-1">{{ y }}</span>
                      </li>
                    </ul>
                  </Transition>
                </div>
              </div>
            </div>
          </div>

          <!-- Step 3: Amount & method (rent/invoice) or Wave choice (owner) -->
          <div v-show="step === 3 && paymentType !== 'owner'" class="space-y-4">
            <p class="text-sm text-muted-foreground">{{ t('features.payments.wizard.amountHint', 'Amount and payment details') }}</p>
            <div class="space-y-2">
              <Label>{{ t('features.payments.wizard.amount', 'Amount') }}</Label>
              <Input v-model.number="amount" type="number" min="1" step="1" :placeholder="t('features.payments.wizard.amountPlaceholder', '0')" />
            </div>
            <div class="space-y-2">
              <Label>{{ t('features.payments.wizard.paymentDate', 'Payment date') }}</Label>
              <DatePicker v-model="paymentDateModel" class="w-full" />
            </div>
            <div class="space-y-2">
              <Label>{{ t('features.payments.wizard.paymentMethod', 'Payment method') }}</Label>
              <select
                :value="paymentMethodValue"
                class="w-full rounded-lg border border-input bg-background px-3 py-2 text-sm"
                @input="(e) => setPaymentMethod((e.target as HTMLSelectElement).value)"
              >
                <option v-for="m in paymentMethodOptions" :key="m.value" :value="m.value">{{ m.label }}</option>
              </select>
            </div>
            <!-- Cheque metadata + OCR cross-check. Same component used by the
                 lease detail process modal so the recording UX and persisted
                 contract are identical across flows. -->
            <ChequePaymentFields
              v-if="paymentMethodValue === 'check'"
              v-model="chequeFields"
            />
            <div v-if="paymentType === 'invoice'" class="grid grid-cols-2 gap-3">
              <div class="space-y-2">
                <Label>
                  {{ t('features.payments.wizard.payerEmail', 'Payer email') }}
                  <span class="text-destructive">*</span>
                </Label>
                <Input
                  v-model="payerEmail"
                  type="email"
                  required
                  :placeholder="selectedInvoice?.renter_email || t('features.payments.wizard.payerEmailPlaceholder', 'email@example.com')"
                />
              </div>
              <div class="space-y-2">
                <Label>
                  {{ t('features.payments.wizard.payerPhone', 'Payer phone') }}
                  <span class="text-destructive">*</span>
                </Label>
                <Input
                  v-model="payerPhone"
                  type="tel"
                  required
                  :placeholder="selectedInvoice?.renter_phone || t('features.payments.wizard.payerPhonePlaceholder', '+225...')"
                />
              </div>
            </div>
            <div class="space-y-2">
              <Label>{{ t('features.payments.wizard.notes', 'Notes') }} ({{ t('common.optional', 'optional') }})</Label>
              <Input v-model="notes" type="text" :placeholder="t('features.payments.wizard.notesPlaceholder', 'Reference or notes')" />
            </div>
          </div>

          <!-- Step 3 (owner): Schedule and wave selection -->
          <div v-show="step === 3 && paymentType === 'owner'" class="space-y-4">
            <p class="text-sm text-muted-foreground">{{ t('features.payments.wizard.ownerWaveHint', 'Choose which payment wave to process') }}</p>
            <div v-if="isLoadingOwnerSchedule" class="flex justify-center py-8">
              <Loader2 class="h-8 w-8 animate-spin text-muted-foreground" />
            </div>
            <div v-else-if="ownerScheduleError" class="rounded-lg border border-amber-200 bg-amber-50 p-4 flex items-start gap-3">
              <AlertCircle class="h-5 w-5 shrink-0 text-amber-600" />
              <div class="min-w-0">
                <p class="text-sm font-medium text-amber-800">{{ t('features.payments.wizard.ownerScheduleNotAvailable', 'Payment wave schedule is not available') }}</p>
                <p class="text-sm text-amber-700 mt-1">{{ t('features.payments.wizard.ownerScheduleNotAvailableDetail', 'The backend may not be ready for owner payouts, or required environment variables may be missing. Try again later or contact your administrator.') }}</p>
              </div>
            </div>
            <div v-else-if="ownerSchedule" class="space-y-4">
              <div class="grid grid-cols-2 gap-3">
                <button
                  type="button"
                  :class="[
                    'rounded-xl border-2 p-4 text-left transition-colors',
                    ownerWave === 1 ? 'border-primary bg-primary/5' : 'border-border hover:border-primary/50',
                  ]"
                  @click="ownerWave = 1"
                >
                  <p class="font-medium text-foreground">{{ t('features.payments.wizard.wave1', 'Wave 1') }}</p>
                  <p class="text-sm text-muted-foreground mt-1">
                    {{ ownerSchedule.wave1.owner_count }} {{ t('features.payments.wizard.owners', 'owners') }} · {{ formatWavePrice(Number(ownerSchedule.wave1.total_amount?.amount ?? 0), ownerSchedule.wave1.total_amount?.currency) }}
                  </p>
                </button>
                <button
                  type="button"
                  :class="[
                    'rounded-xl border-2 p-4 text-left transition-colors',
                    ownerWave === 2 ? 'border-primary bg-primary/5' : 'border-border hover:border-primary/50',
                  ]"
                  @click="ownerWave = 2"
                >
                  <p class="font-medium text-foreground">{{ t('features.payments.wizard.wave2', 'Wave 2') }}</p>
                  <p class="text-sm text-muted-foreground mt-1">
                    {{ ownerSchedule.wave2.owner_count }} {{ t('features.payments.wizard.owners', 'owners') }} · {{ formatWavePrice(Number(ownerSchedule.wave2.total_amount?.amount ?? 0), ownerSchedule.wave2.total_amount?.currency) }}
                  </p>
                </button>
              </div>
              <div class="flex items-center gap-2">
                <input id="owner-dry-run" v-model="ownerDryRun" type="checkbox" class="rounded border-input" />
                <Label for="owner-dry-run" class="cursor-pointer">{{ t('features.payments.wizard.dryRun', 'Dry run (no payments executed)') }}</Label>
              </div>
            </div>
          </div>

          <!-- Step 4: Review -->
          <div v-show="step === 4" class="space-y-4">
            <p class="text-sm text-muted-foreground">{{ t('features.payments.wizard.reviewHint', 'Confirm and record') }}</p>
            <div class="rounded-xl border border-border bg-muted/30 p-4 text-sm">
              <div class="divide-y divide-border/60">
                <template v-if="paymentType === 'owner'">
                  <div class="flex items-start justify-between gap-4 py-2 first:pt-0 last:pb-0">
                    <span class="text-muted-foreground">{{ t('features.payments.wizard.typeOwner', 'Owner payout') }}</span>
                    <span class="font-medium text-foreground">{{ t('features.payments.wizard.typeOwner', 'Owner payout') }}</span>
                  </div>
                  <div class="flex items-start justify-between gap-4 py-2">
                    <span class="text-muted-foreground">
                      {{ t('features.payments.wizard.month', 'Month') }} / {{ t('features.payments.wizard.year', 'Year') }}
                    </span>
                    <span class="font-medium text-foreground">
                      {{ monthOptions.find(m => m.value === ownerMonth)?.label }} {{ ownerYear }}
                    </span>
                  </div>
                  <div class="flex items-start justify-between gap-4 py-2">
                    <span class="text-muted-foreground">{{ t('features.payments.wizard.wave', 'Wave') }}</span>
                    <span class="font-medium text-foreground">{{ ownerWave }}</span>
                  </div>
                  <div class="flex items-start justify-between gap-4 py-2 last:pb-0">
                    <span class="text-muted-foreground">{{ t('features.payments.wizard.dryRun', 'Dry run') }}</span>
                    <span class="font-medium text-foreground">
                      {{ ownerDryRun ? t('common.yes', 'Yes') : t('common.no', 'No') }}
                    </span>
                  </div>
                </template>
                <template v-else>
                  <div class="flex items-start justify-between gap-4 py-2 first:pt-0">
                    <span class="text-muted-foreground">
                      {{ paymentType === 'rent' ? t('features.payments.wizard.typeRent', 'Rent payment') : t('features.payments.wizard.typeInvoice', 'Pay invoice') }}
                    </span>
                    <span class="font-medium text-foreground">
                      {{ paymentType === 'rent' ? t('features.payments.wizard.typeRent', 'Rent payment') : t('features.payments.wizard.typeInvoice', 'Pay invoice') }}
                    </span>
                  </div>
                  <div
                    v-if="paymentType === 'rent' && selectedLease"
                    class="flex items-start justify-between gap-4 py-2"
                  >
                    <span class="text-muted-foreground">{{ t('features.payments.wizard.lease', 'Lease') }}</span>
                    <span class="font-medium text-foreground">
                      {{ selectedLease.lease_number }} · {{ selectedLease.renter_name }}
                    </span>
                  </div>
                  <div
                    v-if="paymentType === 'invoice' && selectedInvoice"
                    class="flex items-start justify-between gap-4 py-2"
                  >
                    <span class="text-muted-foreground">{{ t('features.payments.wizard.invoice', 'Invoice') }}</span>
                    <span class="font-medium text-foreground">
                      {{ selectedInvoice.invoice_number }} · {{ selectedInvoice.renter_name }}
                    </span>
                  </div>
                  <div class="flex items-start justify-between gap-4 py-2">
                    <span class="text-muted-foreground">{{ t('features.payments.wizard.amount', 'Amount') }}</span>
                    <span class="font-medium text-foreground">
                      {{ formatAmount(Number(amount)) }} {{ currency }}
                    </span>
                  </div>
                  <div class="flex items-start justify-between gap-4 py-2">
                    <span class="text-muted-foreground">{{ t('features.payments.wizard.paymentMethod', 'Payment method') }}</span>
                    <span class="font-medium text-foreground">
                      {{ paymentMethodOptions.find(m => m.value === paymentMethod)?.label ?? paymentMethod }}
                    </span>
                  </div>
                  <div class="flex items-start justify-between gap-4 py-2 last:pb-0">
                    <span class="text-muted-foreground">{{ t('features.payments.wizard.paymentDate', 'Payment date') }}</span>
                    <span class="font-medium text-foreground">
                      {{ paymentDateModel }}
                    </span>
                  </div>
                </template>
              </div>
            </div>
          </div>
        </template>
      </div>

      <div v-if="!isSuccess" class="shrink-0 px-6 py-4 border-t border-border flex justify-between gap-3">
        <Button v-if="step > 1" variant="outline" @click="prevStep">
          <ChevronLeft class="h-4 w-4" />
          {{ t('common.buttons.back', 'Back') }}
        </Button>
        <div v-else />
        <template v-if="step < totalSteps">
          <Button
            :disabled="(step === 1 && !canProceedStep1) || (step === 2 && !canProceedStep2) || (step === 3 && !canProceedStep3)"
            @click="nextStep"
          >
            {{ t('common.buttons.next', 'Next') }}
            <ChevronRight class="h-4 w-4" />
          </Button>
        </template>
        <template v-else>
          <Button :disabled="!canSubmit || isSubmitting" @click="submit">
            <Loader2 v-if="isSubmitting" class="h-4 w-4 animate-spin" />
            {{ isSubmitting ? t('common.saving', 'Saving...') : t('features.payments.wizard.record', 'Record payment') }}
          </Button>
        </template>
      </div>
    </div>
  </Sheet>
</template>
