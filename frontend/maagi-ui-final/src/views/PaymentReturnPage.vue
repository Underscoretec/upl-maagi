<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { useToast } from '@/composables/useToast'
import { CheckCircle, XCircle, AlertCircle, Loader2, ArrowLeft } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import { paymentApi } from '@/services/paymentApi'
import { invoiceApi } from '@/services/invoiceApi'
import { eventBus } from '@/utils/event-bus'
import type { FinancialPayment } from '@/services/paymentApi'

const { t } = useTranslation()
const router = useRouter()
const route = useRoute()
const toast = useToast()

const isLoading = ref(true)
const payment = ref<FinancialPayment | null>(null)
const error = ref<string | null>(null)
const redirecting = ref(false)

const paymentId = computed(() => route.query.payment_id as string | undefined)
const invoiceId = computed(() => route.query.invoiceId as string | undefined)
const gatewayStatus = computed(() => route.query.status as string | undefined)

const paymentStatus = computed(() => {
  if (!payment.value) return null
  return payment.value.status
})

const statusIcon = computed(() => {
  if (isLoading.value) return Loader2
  if (error.value) return XCircle
  if (paymentStatus.value === 'completed') return CheckCircle
  if (paymentStatus.value === 'failed') return XCircle
  if (paymentStatus.value === 'cancelled') return AlertCircle
  return AlertCircle
})

const statusColor = computed(() => {
  if (error.value) return 'text-red-600'
  if (paymentStatus.value === 'completed') return 'text-green-600'
  if (paymentStatus.value === 'failed') return 'text-red-600'
  if (paymentStatus.value === 'cancelled') return 'text-yellow-600'
  return 'text-primary'
})

const statusMessage = computed(() => {
  if (error.value) {
    return t('payment.return.error', { defaultValue: 'An error occurred while verifying your payment.' })
  }
  if (paymentStatus.value === 'completed') {
    return t('payment.return.success', { defaultValue: 'Payment successful!' })
  }
  if (paymentStatus.value === 'failed') {
    return t('payment.return.failed', { defaultValue: 'Payment failed. Please try again.' })
  }
  if (paymentStatus.value === 'cancelled') {
    return t('payment.return.cancelled', { defaultValue: 'Payment was cancelled.' })
  }
  if (paymentStatus.value === 'pending' || paymentStatus.value === 'processing') {
    return t('payment.return.pending', {
      defaultValue: 'Payment is being processed. You will be notified when it\'s complete.',
    })
  }
  return t('payment.return.verifying', { defaultValue: 'Verifying payment...' })
})

const paymentMethodLabel = computed(() => {
  const raw = String(payment.value?.payment_method || '').trim().toLowerCase()
  if (!raw || raw === 'unknown') return t('payment.methods.unknown', { defaultValue: 'Unknown' })
  return raw
})

const extractPaymentId = async (): Promise<string | null> => {
  // Try payment_id from query params first (preferred method)
  if (paymentId.value) {
    return paymentId.value
  }

  // If only invoiceId is provided, we can't query all payments as a renter
  // Instead, we'll check the invoice status directly
  // The payment_id should ideally be in the return URL from the gateway
  // If not, we'll show a generic message and let the webhook update the status
  if (invoiceId.value) {
    // Return null - we'll handle this case by checking invoice status instead
    return null
  }

  return null
}

// Polling for payment status updates
let pollingInterval: ReturnType<typeof setInterval> | null = null
const maxPollingAttempts = 20 // Poll for up to 60 seconds (20 * 3s)
let pollingAttempts = 0

const startPolling = (paymentId: string) => {
  if (pollingInterval) {
    clearInterval(pollingInterval)
  }

  pollingInterval = setInterval(async () => {
    if (pollingAttempts >= maxPollingAttempts) {
      if (pollingInterval) {
        clearInterval(pollingInterval)
        pollingInterval = null
      }
      return
    }

    pollingAttempts++
    try {
      const paymentData = await paymentApi.getFinancialPaymentById(paymentId)
      payment.value = paymentData

      // Stop polling if payment is in final state
      // Final states: completed, failed, cancelled, refunded, expired
      const finalStates: Array<'completed' | 'failed' | 'cancelled' | 'refunded' | 'expired'> = [
        'completed',
        'failed',
        'cancelled',
        'refunded',
        'expired',
      ]

      if (finalStates.includes(paymentData.status as any)) {
        if (pollingInterval) {
          clearInterval(pollingInterval)
          pollingInterval = null
        }

        // Emit events based on status
        if (paymentData.status === 'completed') {
          eventBus.emit('payment:received', {
            paymentId: paymentData.id,
            amount: paymentData.amount,
            currency: paymentData.currency,
          })
          eventBus.emit('data:refresh:invoices', {})
          eventBus.emit('data:refresh:payments', {})
        } else if (paymentData.status === 'failed') {
          eventBus.emit('payment:failed', {
            paymentId: paymentData.id,
            reason: paymentData.error_message || paymentData.failure_reason || 'Payment failed',
          })
        } else if (paymentData.status === 'refunded') {
          eventBus.emit('payment:refunded', {
            paymentId: paymentData.id,
            refundAmount: paymentData.amount,
          })
          eventBus.emit('data:refresh:invoices', {})
          eventBus.emit('data:refresh:payments', {})
        }

        // Auto-redirect after showing status
        setTimeout(() => {
          handleRedirect()
        }, 3000)
      }
    } catch (err: any) {
      const statusCode = err?.response?.status
      const errorMessage = err?.message || err?.response?.data?.message

      // If 403 or 404, stop polling and fall back to invoice check
      if (statusCode === 403 || statusCode === 404) {
        if (pollingInterval) {
          clearInterval(pollingInterval)
          pollingInterval = null
        }
        // Fall through to invoice status check
        checkInvoiceStatus()
        return
      }

      // For other errors (400, 500, etc.), log and continue polling
      // Don't set error state yet - payment might still be processing
      if (statusCode && statusCode !== 401) {
        console.warn(`Payment status check failed (${statusCode}):`, errorMessage)
        // Continue polling - might be a temporary error
      } else if (statusCode === 401) {
        // Authentication error - stop polling
        if (pollingInterval) {
          clearInterval(pollingInterval)
          pollingInterval = null
        }
        error.value = 'Authentication required. Please log in and try again.'
        isLoading.value = false
        return
      }
      // Otherwise, continue polling (network errors, etc.)
    }
  }, 3000) // Poll every 3 seconds
}

const checkInvoiceStatus = async () => {
  if (!invoiceId.value) {
    error.value = 'Invoice ID is missing from the return URL'
    isLoading.value = false
    return
  }

  // Validate invoiceId is a valid UUID before making API call
  // This prevents errors like "invalid UUID length: 6" when "return" is passed
  const uuidRegex = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i
  if (!uuidRegex.test(invoiceId.value)) {
    error.value = `Invalid invoice ID format: "${invoiceId.value}". Please check the return URL.`
    isLoading.value = false
    console.error('Invalid invoiceId in return URL:', invoiceId.value)
    return
  }

  try {
    const invoice = await invoiceApi.getInvoiceById(invoiceId.value)

    // Check if invoice status indicates payment
    if (invoice.status === 'paid') {
      // Payment appears to be completed
      payment.value = {
        id: invoiceId.value,
        status: 'completed',
        amount: invoice.amount_due || invoice.total_amount || 0,
        currency: (invoice.currency || 'XOF') as 'XOF' | 'EUR' | 'USD',
        description: `Payment for invoice ${invoice.invoice_number}`,
        payment_method: 'unknown' as any,
        provider: 'unknown',
        payment_type: 'rent' as any,
        created_at: invoice.created_at,
        updated_at: invoice.updated_at,
      }

      eventBus.emit('payment:received', {
        paymentId: invoiceId.value,
        amount: invoice.amount_due || invoice.total_amount || 0,
        currency: (invoice.currency || 'XOF') as 'XOF' | 'EUR' | 'USD',
      })
      eventBus.emit('data:refresh:invoices', {})
    } else {
      // Payment might still be processing
      payment.value = {
        id: invoiceId.value,
        status: 'pending',
        amount: invoice.amount_due || invoice.total_amount || 0,
        currency: (invoice.currency || 'XOF') as 'XOF' | 'EUR' | 'USD',
        description: `Payment for invoice ${invoice.invoice_number}`,
        payment_method: 'unknown' as any,
        provider: 'unknown',
        payment_type: 'rent' as any,
        created_at: invoice.created_at,
        updated_at: invoice.updated_at,
      }
    }

    // Auto-redirect after showing status
    setTimeout(() => {
      handleRedirect()
    }, 3000)
  } catch (err: any) {
    console.error('Failed to check invoice status:', err)

    const statusCode = err?.response?.status
    const errorMessage = err?.message || err?.response?.data?.message

    // Handle specific error cases
    if (statusCode === 400) {
      error.value = errorMessage || 'Invalid invoice ID. Please check the return URL.'
    } else if (statusCode === 401) {
      error.value = 'Authentication required. Please log in and try again.'
    } else if (statusCode === 403) {
      error.value = 'You do not have permission to view this invoice.'
    } else if (statusCode === 404) {
      error.value = 'Invoice not found. Please contact your property manager.'
    } else if (statusCode === 500) {
      error.value = 'Server error. Please try again later.'
    } else {
      // For other errors or network issues, show generic pending message
      // Payment might still be processing via webhook
      error.value = null // Clear error to show pending state
      payment.value = {
        id: invoiceId.value || 'unknown',
        status: 'pending',
        amount: 0,
        currency: 'XOF',
        description: 'Payment verification',
        payment_method: 'unknown' as any,
        provider: 'unknown',
        payment_type: 'rent' as any,
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
      }
    }

    isLoading.value = false

    // Auto-redirect after showing status/error
    setTimeout(() => {
      handleRedirect()
    }, 3000)
  }
}

const verifyPayment = async () => {
  isLoading.value = true
  error.value = null
  pollingAttempts = 0

  try {
    const id = await extractPaymentId()

    // If we have payment_id, try to get payment details and start polling
    if (id) {
      try {
        // Perform initial status check
        const paymentData = await paymentApi.getFinancialPaymentById(id)
        payment.value = paymentData

        // If payment is still processing, start polling
        const processingStates: Array<'pending' | 'processing'> = ['pending', 'processing']
        if (processingStates.includes(paymentData.status as any)) {
          startPolling(id)
        } else {
          // Payment is in final state
          isLoading.value = false

          if (paymentData.status === 'completed') {
            eventBus.emit('payment:received', {
              paymentId: paymentData.id,
              amount: paymentData.amount,
              currency: paymentData.currency,
            })
            eventBus.emit('data:refresh:invoices', {})
            eventBus.emit('data:refresh:payments', {})
          } else if (paymentData.status === 'failed') {
            eventBus.emit('payment:failed', {
              paymentId: paymentData.id,
              reason: paymentData.error_message || paymentData.failure_reason || 'Payment failed',
            })
          } else if (paymentData.status === 'refunded') {
            eventBus.emit('payment:refunded', {
              paymentId: paymentData.id,
              refundAmount: paymentData.amount,
            })
            eventBus.emit('data:refresh:invoices', {})
            eventBus.emit('data:refresh:payments', {})
          }

          // Auto-redirect after showing status
          setTimeout(() => {
            handleRedirect()
          }, 3000)
        }
        return
      } catch (err: any) {
        const statusCode = err?.response?.status
        const errorMessage = err?.message || err?.response?.data?.message

        // If 403 or 404, fall through to invoice check (renter might not have direct payment access)
        if (statusCode === 403 || statusCode === 404) {
          console.warn('Cannot access payment directly, checking invoice status instead')
          // Fall through to invoice status check
        } else if (statusCode === 400) {
          error.value = errorMessage || 'Invalid payment ID. Please check the return URL.'
          isLoading.value = false
        } else if (statusCode === 401) {
          error.value = 'Authentication required. Please log in and try again.'
          isLoading.value = false
        } else if (statusCode === 500) {
          error.value = 'Server error. Please try again later.'
          isLoading.value = false
        } else {
          // For other errors, fall through to invoice check
          console.warn('Payment verification failed, checking invoice status instead:', errorMessage)
        }
      }
    }

    // If no payment_id or can't access payment, check invoice status instead
    if (invoiceId.value) {
      await checkInvoiceStatus()
      return
    }

    // If we get here, we couldn't verify payment
    // Show generic message and redirect (webhook will update status)
    error.value = null // Don't show error, just show pending message
    payment.value = {
      id: invoiceId.value || 'unknown',
      status: 'pending',
      amount: 0,
      currency: 'XOF',
      description: 'Payment verification',
      payment_method: 'unknown' as any,
      provider: 'unknown',
      payment_type: 'rent' as any,
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
    }

    // Auto-redirect after showing message
    setTimeout(() => {
      handleRedirect()
    }, 3000)
  } catch (err: any) {
    console.error('Failed to verify payment:', err)

    // Handle specific errors
    if (err?.response?.status === 404) {
      error.value = t('payment.return.notFound', {
        defaultValue: 'Payment not found. Please contact support.',
      })
    } else if (err?.response?.status === 403) {
      // For 403, show pending message instead of error (payment might still be processing)
      error.value = null
      payment.value = {
        id: invoiceId.value || 'unknown',
        status: 'pending',
        amount: 0,
        currency: 'XOF',
        description: 'Payment verification',
        payment_method: 'unknown' as any,
        provider: 'unknown',
        payment_type: 'rent' as any,
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
      }
    } else {
      error.value = t('payment.return.error', {
        defaultValue: 'An error occurred while verifying your payment.',
      })
    }

    // Redirect on error after delay
    setTimeout(() => {
      handleRedirect()
    }, 3000)
  } finally {
    isLoading.value = false
  }
}

const handleRedirect = () => {
  if (redirecting.value) return
  redirecting.value = true

  if (paymentStatus.value === 'completed' || paymentStatus.value === 'pending' || paymentStatus.value === 'processing') {
    // Success or pending - redirect to invoices page
    const query: Record<string, string> = {}
    if (invoiceId.value) {
      query.invoiceId = invoiceId.value
    }
    // Try to get leaseId and propertyId from payment metadata or invoice
    if (payment.value?.metadata) {
      if (payment.value.metadata.lease_id) {
        query.leaseId = payment.value.metadata.lease_id as string
      }
      if (payment.value.metadata.property_id) {
        query.propertyId = payment.value.metadata.property_id as string
      }
    }

    router.push({
      name: 'renter-invoices',
      query,
    })
  } else if (paymentStatus.value === 'failed' || error.value) {
    // Failed - redirect to payment page to retry
    if (invoiceId.value) {
      router.push({
        name: 'renter-payment',
        params: { id: invoiceId.value },
        query: route.query,
      })
    } else {
      // Fallback to invoices page
      router.push({
        name: 'renter-invoices',
      })
    }
  } else {
    // Default fallback
    router.push({
      name: 'renter-invoices',
    })
  }
}

const handleTryAgain = () => {
  if (invoiceId.value) {
    router.push({
      name: 'renter-payment',
      params: { id: invoiceId.value },
      query: route.query,
    })
  } else {
    router.push({
      name: 'renter-invoices',
    })
  }
}

onMounted(() => {
  verifyPayment()
})

onUnmounted(() => {
  if (pollingInterval) {
    clearInterval(pollingInterval)
    pollingInterval = null
  }
})
</script>

<template>
  <div class="min-h-screen bg-zinc-50 flex items-center justify-center p-4">
    <div class="max-w-md w-full bg-white rounded-lg shadow-lg p-8">
      <!-- Loading State -->
      <div v-if="isLoading" class="text-center">
        <Loader2 class="w-16 h-16 mx-auto mb-4 text-primary animate-spin" />
        <h2 class="text-xl font-semibold text-zinc-900 mb-2">
          {{ t('payment.return.verifying', { defaultValue: 'Verifying payment...' }) }}
        </h2>
        <p class="text-zinc-600">
          {{ t('payment.return.pleaseWait', { defaultValue: 'Please wait...' }) }}
        </p>
      </div>

      <!-- Status Display -->
      <div v-else class="text-center">
        <component
          :is="statusIcon"
          class="w-16 h-16 mx-auto mb-4"
          :class="statusColor"
        />
        <h2 class="text-xl font-semibold text-zinc-900 mb-2">
          {{ statusMessage }}
        </h2>

        <!-- Payment Details -->
        <div v-if="payment && !error" class="mt-6 space-y-2 text-sm text-zinc-600">
          <div v-if="payment.amount" class="flex justify-between">
            <span>{{ t('payment.amount', { defaultValue: 'Amount' }) }}:</span>
            <span class="font-semibold">
              {{ (() => { const cur = (payment.currency as string) || 'XOF'; const f = String(Math.round(payment.amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' '); return (cur === 'XOF' || cur === 'XAF') ? `${f} FCFA` : `${f} ${cur}`; })() }}
            </span>
          </div>
          <div v-if="payment.payment_reference || payment.external_reference" class="flex justify-between">
            <span>{{ t('payment.reference', { defaultValue: 'Reference' }) }}:</span>
            <span class="font-mono text-xs">
              {{ payment.payment_reference || payment.external_reference }}
            </span>
          </div>
          <div v-if="payment.payment_method" class="flex justify-between">
            <span>{{ t('payment.method', { defaultValue: 'Method' }) }}:</span>
            <span class="capitalize">{{ paymentMethodLabel }}</span>
          </div>
        </div>

        <!-- Error Details -->
        <div v-if="error" class="mt-4 p-4 bg-red-50 rounded-lg">
          <p class="text-sm text-red-800">{{ error }}</p>
        </div>

        <!-- Actions -->
        <div class="mt-8 space-y-3">
          <Button
            v-if="paymentStatus === 'failed' || error"
            @click="handleTryAgain"
            variant="default"
            class="w-full"
          >
            {{ t('payment.return.tryAgain', { defaultValue: 'Try Again' }) }}
          </Button>
          <Button
            v-else
            @click="handleRedirect"
            variant="outline"
            class="w-full"
          >
            {{ t('payment.return.continue', { defaultValue: 'Continue' }) }}
          </Button>
        </div>

        <!-- Redirecting Message -->
        <div v-if="redirecting" class="mt-4 text-sm text-zinc-500">
          {{ t('payment.return.redirecting', { defaultValue: 'Redirecting...' }) }}
        </div>
      </div>
    </div>
  </div>
</template>

