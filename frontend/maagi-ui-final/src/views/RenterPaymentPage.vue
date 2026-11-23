<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/stores/auth'
import {
  CreditCard,
  Building2,
  Calendar,
  CheckCircle,
  ArrowLeft,
  Loader2,
  Smartphone,
  AlertCircle,
  Lock,
} from 'lucide-vue-next'
import { invoiceApi } from '@/services/invoiceApi'
import { leaseApi } from '@/services/leaseApi'
import { paymentApi, type DocumentPaymentRequest } from '@/services/paymentApi'
import { localizeChargeDescription } from '@/utils/localizeChargeDescription'
import type { RentalInvoice } from '@/types/invoice'

const { t } = useTranslation()
const router = useRouter()
const route = useRoute()
const toast = useToast()
const authStore = useAuthStore()

/** Service fee as percentage of rental amount (e.g. 1 = 1%). Used for payment gateway / mobile money. */
const SERVICE_FEE_PERCENT = 1

const invoice = ref<RentalInvoice | null>(null)
const leaseLabel = ref('')
const isLoading = ref(true)
const isProcessing = ref(false)
const paymentMethod = ref<'orange_money' | 'wave' | 'bank_transfer' | 'card' | 'djamo'>('orange_money')
const showSuccess = ref(false)
const paymentReference = ref('')

const rentalAmount = computed(() => invoice.value?.amount_due ?? 0)
const serviceFee = computed(() => Math.round((rentalAmount.value * SERVICE_FEE_PERCENT) / 100))
const totalToPay = computed(() => rentalAmount.value + serviceFee.value)

const invoiceId = computed(() => route.params.id as string || route.query.invoiceId as string)
const leaseId = computed(() => route.query.leaseId as string)

type PaymentMethodValue = 'orange_money' | 'wave' | 'bank_transfer' | 'card' | 'djamo'

const paymentMethods = computed(() => [
  { value: 'orange_money' as PaymentMethodValue, label: t('features.payments.renter.methods.orangeMoney', 'Orange Money'), icon: Smartphone, iconColor: 'text-orange-500' },
  { value: 'wave' as PaymentMethodValue, label: t('features.payments.renter.methods.wave', 'Wave'), icon: Smartphone, iconColor: 'text-primary-500' },
  { value: 'card' as PaymentMethodValue, label: t('features.payments.renter.methods.card', 'Card'), icon: CreditCard, iconColor: 'text-indigo-500' },
  { value: 'djamo' as PaymentMethodValue, label: t('features.payments.renter.methods.djamo', 'Djamo'), icon: CreditCard, iconColor: 'text-primary' },
])

const selectedMethod = computed(() => paymentMethods.value.find(m => m.value === paymentMethod.value))

const loadInvoice = async () => {
  if (!invoiceId.value) {
    toast.error(t('renterPayment.toasts.invoiceIdRequired', 'Invoice ID is required'))
    router.push('/renter-dashboard')
    return
  }

  isLoading.value = true
  try {
    const invoiceData = await invoiceApi.getInvoiceById(invoiceId.value)

    // Enrich with lease data if property info is missing
    if ((!invoiceData.property_title || invoiceData.property_title === 'N/A') && invoiceData.lease_id) {
      try {
        const lease = await leaseApi.getLeaseById(invoiceData.lease_id)
        if (lease) {
          invoiceData.property_title = lease.property?.title || lease.property_name || invoiceData.property_title
          invoiceData.property_code = lease.property_code || invoiceData.property_code
          if (!invoiceData.property_id) invoiceData.property_id = lease.property_id
          // Store lease label as fallback
          leaseLabel.value = lease.lease_number || lease.id?.substring(0, 8) || ''
        }
      } catch (e) {
        console.warn('Could not enrich invoice with lease data:', e)
      }
    }

    invoice.value = invoiceData
  } catch (error: any) {
    console.error('Failed to load invoice:', error)
    toast.error(t('common.errors.loadFailed', 'Failed to load invoice'))
    router.push('/renter-dashboard')
  } finally {
    isLoading.value = false
  }
}

const formatCurrency = (amount: number, currency: string = 'XOF') => {
  return String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
}

/** Numeric part only for high-contrast amount display (Inter Bold) */
const formatAmountNumeric = (amount: number) => {
  return String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
}

/** Currency unit label for secondary typography (e.g. "F CFA", "€") */
const getCurrencySuffix = (currency: string) => {
  const map: Record<string, string> = { XOF: 'F CFA', EUR: '€', USD: '$' }
  return map[currency] || currency
}

const formatDate = (dateString: string) => {
  return new Date(dateString).toLocaleDateString('en-GB', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
  })
}

const isOverdue = computed(() => {
  if (!invoice.value?.due_date) return false
  return new Date(invoice.value.due_date) < new Date() || invoice.value?.status === 'overdue'
})

const handlePayment = async () => {
  if (!invoice.value) return

  isProcessing.value = true
  try {
    const user = authStore.user
    if (!user) {
      toast.error(t('renterPayment.toasts.userUnavailable', 'User information not available'))
      return
    }

    // Map payment method to provider
    const getProvider = (method: string): string => {
      switch (method) {
        case 'orange_money':
          return 'orange'
        case 'wave':
          return 'wave'
        case 'card':
          return 'stripe'
        case 'djamo':
          return 'djamo'
        case 'bank_transfer':
          return 'bank'
        default:
          return 'manual'
      }
    }

    // Transform to DocumentPaymentRequest format (total = rental + service fee)
    const paymentRequest: DocumentPaymentRequest = {
      amount: totalToPay.value,
      currency: invoice.value.currency as 'XOF' | 'EUR' | 'USD',
      provider: getProvider(paymentMethod.value),
      payment_method: (paymentMethod.value === 'djamo' ? 'card' : paymentMethod.value),
      payer_email: user.email,
      payer_phone: user.phone || '',
      return_url: `${window.location.origin}/payment/return?invoiceId=${invoice.value.id}`,
    }

    // Call the correct payment API endpoint
    const response = await paymentApi.payDocument(invoice.value.id, paymentRequest)

    // Extract payment reference from response
    paymentReference.value =
      response.data.payment?.payment_reference ||
      response.data.payment?.reference ||
      response.data.payment_id ||
      response.data.external_reference ||
      'N/A'

    // If redirect_url is provided, redirect to payment gateway
    if (response.data.redirect_url) {
      toast.success(t('renterPayment.toasts.redirecting', 'Redirecting to payment gateway...'))
      window.location.href = response.data.redirect_url
      return // Don't show success state, user is being redirected
    }

    // For manual payments (e.g. bank_transfer), show success message
    showSuccess.value = true
    toast.success(response.message || t('renterPayment.toasts.paymentInitiated', 'Payment initiated successfully'))

    // Redirect after 3 seconds
    setTimeout(() => {
      router.push('/renter-dashboard')
    }, 3000)
  } catch (error: any) {
    console.error('Payment failed:', error)
    const errorMessage = error?.response?.data?.details || error?.response?.data?.message || error?.message || 'Payment failed. Please try again.'
    toast.error(errorMessage)
  } finally {
    isProcessing.value = false
  }
}

onMounted(() => {
  loadInvoice()
})
</script>

<template>
  <div class="bg-zinc-50 text-foreground">
    <div class="max-w-[1920px] mx-auto space-y-8">
      <!-- Loading State -->
      <div v-if="isLoading" class="flex items-center justify-center min-h-[400px]">
        <div class="text-center">
          <Loader2 class="w-12 h-12 text-primary-500 animate-spin mx-auto mb-4" />
          <p class="text-slate-600">{{ t('features.payments.renter.loadingInvoice', 'Loading invoice details...') }}</p>
        </div>
      </div>

      <!-- Success State -->
      <div v-else-if="showSuccess" class="bg-card border border-slate-100 rounded-3xl p-10 text-center max-w-xl mx-auto">
        <CheckCircle class="w-16 h-16 text-primary-500 mx-auto mb-4" />
        <p class="text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em] mb-2">{{ t('features.payments.renter.paymentInitiated', 'Payment initiated') }}</p>
        <h2 class="text-2xl font-bold text-slate-900 mb-2">{{ t('features.payments.renter.paymentInitiatedTitle', 'Payment Initiated Successfully') }}</h2>
        <p class="text-slate-600 mb-6">{{ t('features.payments.renter.paymentSubmitted', 'Your payment request has been submitted.') }}</p>
        <div class="bg-slate-50 rounded-2xl p-5 mb-6">
          <p class="text-[10px] font-bold text-slate-500 uppercase mb-1">{{ t('features.payments.renter.referenceNumber', 'Reference Number') }}</p>
          <p class="text-lg font-bold text-slate-900">{{ paymentReference }}</p>
        </div>
        <p class="text-sm text-slate-500">{{ t('features.payments.renter.redirecting', 'Redirecting to dashboard...') }}</p>
      </div>

      <!-- Error State -->
      <div v-else-if="!isLoading && !invoice" class="bg-card border border-slate-100 rounded-3xl p-10 text-center max-w-xl mx-auto">
        <AlertCircle class="w-16 h-16 text-rose-500 mx-auto mb-4" />
        <p class="text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em] mb-2">{{ t('common.error', 'Error') }}</p>
        <h2 class="text-2xl font-bold text-slate-900 mb-2">{{ t('features.payments.renter.invoiceNotFound', 'Invoice Not Found') }}</h2>
        <p class="text-slate-600 mb-6">{{ t('features.payments.renter.invoiceLoadError', 'Unable to load invoice details. Please try again or return to your invoices.') }}</p>
        <button
          type="button"
          class="inline-flex items-center gap-2 px-4 py-2 rounded-lg border border-border bg-card text-sm font-medium text-foreground hover:bg-muted/50 transition-colors"
          @click="router.push('/renter-invoices')"
        >
          <ArrowLeft class="w-4 h-4" />
          {{ t('features.payments.renter.goToInvoices', 'Go to Invoices') }}
        </button>
      </div>

      <!-- Payment Form -->
      <template v-else-if="invoice">
        <!-- Page header: normal design -->
        <div class="flex flex-wrap items-center justify-between gap-4">
          <div>
            <h1 class="text-3xl sm:text-4xl font-bold text-foreground">{{ t('features.payments.renter.makePayment', 'Make Payment') }}</h1>
            <p class="text-sm text-muted-foreground mt-1">{{ t('common.placeholders.invoiceHash', 'Invoice #') }}{{ invoice.invoice_number }}</p>
          </div>
          <button
            type="button"
            class="inline-flex items-center gap-2 px-4 py-2 rounded-lg border border-border bg-card text-sm font-medium text-foreground hover:bg-muted/50 transition-colors"
            @click="router.push('/renter-dashboard')"
          >
            <ArrowLeft class="w-4 h-4" />
            {{ t('common.buttons.back', 'Back') }}
          </button>
        </div>

        <div class="max-w-2xl mx-auto space-y-6">
          <!-- Amount card -->
          <div class="bg-card border border-slate-100 rounded-3xl p-8">
            <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-[10px] font-bold text-slate-500 uppercase tracking-wider mb-4">
              <span class="flex items-center gap-1.5">
                <Building2 class="w-4 h-4" />
                {{ invoice.property_title || invoice.property_code || (leaseLabel ? `${t('leases.lease', 'Lease')} ${leaseLabel}` : '') }}
              </span>
              <span class="text-slate-300" aria-hidden="true">·</span>
              <span :class="['flex items-center gap-1.5', isOverdue ? 'text-rose-600' : '']">
                <Calendar class="w-4 h-4" :class="isOverdue ? 'text-rose-500' : 'text-slate-400'" />
                {{ t('features.payments.renter.due', 'Due') }} {{ formatDate(invoice.due_date) }}
                <span v-if="isOverdue" class="text-rose-600">{{ t('features.payments.renter.overdue', '(Overdue)') }}</span>
              </span>
            </div>
            <div class="bg-slate-50 rounded-2xl p-6 space-y-4">
              <div class="flex justify-between items-baseline text-sm">
                <span class="text-slate-600">{{ t('features.payments.renter.rentalFee', 'Rental fee') }}</span>
                <span class="font-bold text-slate-900 tabular-nums">{{ formatCurrency(rentalAmount, invoice.currency) }}</span>
              </div>
              <div class="flex justify-between items-baseline text-sm">
                <span class="text-slate-600">{{ t('features.payments.renter.serviceFee', 'Service fee') }} ({{ SERVICE_FEE_PERCENT }}%)</span>
                <span class="font-bold text-slate-900 tabular-nums">{{ formatCurrency(serviceFee, invoice.currency) }}</span>
              </div>
              <div class="border-t border-slate-200 pt-3 flex justify-between items-baseline">
                <span class="text-[10px] font-bold text-slate-400 uppercase">{{ t('features.payments.renter.totalToPay', 'Total to pay') }}</span>
                <div class="flex items-baseline gap-2">
                  <span class="text-2xl font-bold text-slate-900 tabular-nums">{{ formatAmountNumeric(totalToPay) }}</span>
                  <span class="text-base font-bold text-slate-500">{{ getCurrencySuffix(invoice.currency) }}</span>
                </div>
              </div>
            </div>
          </div>

          <!-- Payment method + breakdown -->
          <div class="bg-card border border-slate-100 rounded-3xl p-8">
            <p class="text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em] mb-4">{{ t('features.payments.renter.selectPaymentMethod', 'Select Payment Method') }}</p>
            <div class="grid grid-cols-2 md:grid-cols-4 gap-4 mb-6">
              <button
                v-for="method in paymentMethods"
                :key="method.value"
                type="button"
                @click="paymentMethod = method.value"
                :class="[
                  'flex flex-col items-center justify-center min-h-[88px] p-4 rounded-2xl border-2 transition-all cursor-pointer',
                  paymentMethod === method.value ? 'border-primary-500 bg-primary-50' : 'border-slate-200 hover:border-slate-300 bg-white'
                ]"
              >
                <component :is="method.icon" :class="['w-6 h-6 mb-2 shrink-0', method.iconColor]" />
                <p class="text-sm font-bold text-slate-900 text-center">{{ method.label }}</p>
              </button>
            </div>
            <div v-if="selectedMethod" class="bg-slate-50 rounded-2xl p-4 mb-6">
              <div class="flex items-center gap-3 mb-2">
                <component :is="selectedMethod.icon" :class="['w-5 h-5 shrink-0', selectedMethod.iconColor]" />
                <p class="font-bold text-slate-900">{{ selectedMethod.label }}</p>
              </div>
              <p class="text-xs text-slate-600">
                <span v-if="paymentMethod === 'orange_money'">{{ t('features.payments.renter.orangeMoneyDesc', 'You will be redirected to Orange Money to complete your payment.') }}</span>
                <span v-else-if="paymentMethod === 'wave'">{{ t('features.payments.renter.waveDesc', 'You will be redirected to Wave to complete your payment.') }}</span>
                <span v-else-if="paymentMethod === 'bank_transfer'">{{ t('features.payments.renter.bankTransferDesc', 'Please transfer the amount to the account details provided by your property manager.') }}</span>
                <span v-else-if="paymentMethod === 'djamo'">{{ t('features.payments.renter.djamoDesc', 'You will be redirected to Djamo to complete your payment.') }}</span>
                <span v-else>{{ t('features.payments.renter.cardDesc', 'You will be redirected to complete your card payment.') }}</span>
              </p>
            </div>
            <div class="border-t border-slate-100 pt-6">
              <p class="text-[10px] font-bold text-slate-500 uppercase mb-3">{{ t('features.payments.renter.invoiceBreakdown', 'Invoice Breakdown') }}</p>
              <div class="space-y-2 mb-2">
                <div v-for="item in invoice.line_items" :key="item.description" class="flex justify-between text-sm items-baseline">
                  <span class="text-slate-600">{{ localizeChargeDescription({ description: item.description, category: item.line_type, referenceDate: item.period_start || invoice.invoice_date }) }}</span>
                  <span class="font-bold text-slate-900 tabular-nums">{{ formatCurrency(item.total, invoice.currency) }}</span>
                </div>
              </div>
              <div v-if="invoice.amount_paid > 0" class="mt-2 flex justify-between text-sm items-baseline">
                <span class="text-slate-600">{{ t('features.payments.renter.amountPaid', 'Amount Paid') }}</span>
                <span class="text-slate-600 tabular-nums">{{ formatCurrency(invoice.amount_paid, invoice.currency) }}</span>
              </div>
            </div>
            <div class="border-t border-slate-100 pt-6 mt-6">
              <button
                type="button"
                :disabled="isProcessing || totalToPay <= 0"
                class="w-full py-4 rounded-2xl text-sm font-bold text-white bg-slate-900 hover:bg-slate-800 flex items-center justify-center gap-2 disabled:opacity-50 disabled:cursor-not-allowed"
                @click="handlePayment"
              >
                <Loader2 v-if="isProcessing" class="w-5 h-5 animate-spin" />
                <CreditCard v-else class="w-5 h-5" />
                {{ isProcessing ? t('features.payments.renter.processing', 'Processing...') : t('features.payments.renter.completePayment', 'Complete Payment') }}
              </button>
              <p v-if="totalToPay <= 0" class="text-center text-sm text-slate-500 mt-2">{{ t('features.payments.renter.alreadyPaid', 'This invoice has already been paid.') }}</p>
              <p class="flex items-center justify-center gap-1.5 mt-3 text-[10px] text-slate-500">
                <Lock class="w-3.5 h-3.5 shrink-0" />
                {{ t('features.payments.renter.securedBy', 'Secured and encrypted by Maagi') }}
              </p>
            </div>
          </div>
        </div>
      </template>
    </div>
  </div>
</template>

