<script setup lang="ts">
import { computed } from 'vue'
import { useTranslation } from 'i18next-vue'
import { FileText, Receipt, CreditCard, CheckCircle, Clock, Link as LinkIcon, Mail, MessageSquare } from 'lucide-vue-next'
import { useRouter } from 'vue-router'

interface Props {
  leaseId?: string
  invoiceId?: string
  paymentStatus?: 'pending' | 'paid' | 'overdue'
  paymentDate?: string
  notificationsSent?: boolean
  autoConverted?: boolean
}

const props = defineProps<Props>()
const { t } = useTranslation()
const router = useRouter()

const handleViewLease = () => {
  if (props.leaseId) {
    router.push(`/lease-management/${props.leaseId}`)
  }
}

const handleViewInvoice = () => {
  if (props.invoiceId) {
    // Navigate to unified document detail page
    router.push(`/documents/${props.invoiceId}`)
  }
}

const paymentStatusClass = computed(() => {
  switch (props.paymentStatus) {
    case 'paid':
      return 'text-primary dark:text-primary-400 bg-primary-50 dark:bg-primary-700/20 border-primary-200 dark:border-primary-800'
    case 'overdue':
      return 'text-red-600 dark:text-red-400 bg-red-50 dark:bg-red-900/20 border-red-200 dark:border-red-800'
    default:
      return 'text-yellow-600 dark:text-yellow-400 bg-yellow-50 dark:bg-yellow-900/20 border-yellow-200 dark:border-yellow-800'
  }
})

const paymentStatusIcon = computed(() => {
  switch (props.paymentStatus) {
    case 'paid':
      return CheckCircle
    case 'overdue':
      return Clock
    default:
      return Clock
  }
})
</script>

<template>
  <div class="space-y-4">
    <h3 class="font-semibold text-foreground mb-4">
      {{ t('prospects.financial.title', 'Financial & Legal Tracking') }}
    </h3>

    <!-- Lease Tracking -->
    <div v-if="leaseId" class="bg-card border border-border rounded-2xl p-4">
      <div class="flex items-center justify-between">
        <div class="flex items-center gap-3">
          <FileText class="w-5 h-5 text-primary-500" />
          <div>
            <p class="text-sm font-medium text-foreground">
              {{ t('prospects.financial.leaseCreated', 'Lease Created') }}
            </p>
            <p class="text-xs text-muted-foreground">
              {{ t('prospects.financial.leaseReady', 'Lease agreement is ready') }}
            </p>
          </div>
        </div>
        <button
          @click="handleViewLease"
          class="inline-flex items-center gap-2 px-3 py-1.5 rounded-md border border-primary/40 bg-background text-foreground hover:bg-primary/10 hover:border-primary/60 transition-colors text-xs font-medium"
        >
          <LinkIcon class="w-3 h-3" />
          {{ t('prospects.financial.viewLease', 'View Lease') }}
        </button>
      </div>
    </div>

    <!-- Invoice Tracking -->
    <div v-if="invoiceId" class="bg-card border border-border rounded-2xl p-4">
      <div class="flex items-center justify-between">
        <div class="flex items-center gap-3">
          <Receipt class="w-5 h-5 text-purple-500" />
          <div>
            <p class="text-sm font-medium text-foreground">
              {{ t('prospects.financial.invoiceCreated', 'Invoice Created') }}
            </p>
            <p class="text-xs text-muted-foreground">
              {{ t('prospects.financial.invoiceReady', 'Invoice is ready for payment') }}
            </p>
          </div>
        </div>
        <button
          @click="handleViewInvoice"
          class="inline-flex items-center gap-2 px-3 py-1.5 rounded-md border border-primary/40 bg-background text-foreground hover:bg-primary/10 hover:border-primary/60 transition-colors text-xs font-medium"
        >
          <LinkIcon class="w-3 h-3" />
          {{ t('prospects.financial.viewInvoice', 'View Invoice') }}
        </button>
      </div>
    </div>

    <!-- Payment Status -->
    <div v-if="paymentStatus" class="bg-card border border-border rounded-2xl p-4">
      <div class="flex items-center justify-between">
        <div class="flex items-center gap-3">
          <component :is="paymentStatusIcon" class="w-5 h-5" :class="paymentStatusClass.split(' ')[0]" />
          <div>
            <p class="text-sm font-medium text-foreground">
              {{ t('prospects.financial.paymentStatus', 'Payment Status') }}
            </p>
            <p class="text-xs text-muted-foreground">
              <span v-if="paymentDate">
                {{ t('prospects.financial.paidOn', 'Paid on') }} {{ new Date(paymentDate).toLocaleDateString() }}
              </span>
              <span v-else>
                {{ t(`prospects.financial.payment${paymentStatus}`, paymentStatus) }}
              </span>
            </p>
          </div>
        </div>
        <span
          :class="[
            'px-2 py-1 rounded-full text-xs font-medium border',
            paymentStatusClass,
          ]"
        >
          {{ t(`prospects.financial.status${paymentStatus}`, paymentStatus) }}
        </span>
      </div>
    </div>

    <!-- Auto-Conversion Indicator -->
    <div v-if="autoConverted && paymentStatus === 'paid'" class="bg-primary-50 dark:bg-primary-700/20 border border-primary-200 dark:border-primary-800 rounded-2xl p-4">
      <div class="flex items-center gap-3">
        <CheckCircle class="w-5 h-5 text-primary dark:text-primary-400" />
        <div>
          <p class="text-sm font-medium text-primary-700 dark:text-primary-300">
            {{ t('prospects.financial.autoConverted', 'Automatically Converted to Renter') }}
          </p>
          <p class="text-xs text-primary dark:text-primary-400">
            {{ t('prospects.financial.autoConvertedDescription', 'Prospect was automatically converted to renter upon payment receipt') }}
          </p>
        </div>
      </div>
    </div>

    <!-- Notifications Status -->
    <div v-if="notificationsSent !== undefined" class="bg-card border border-border rounded-2xl p-4">
      <div class="flex items-center gap-3">
        <Mail class="w-5 h-5 text-primary-500" />
        <div class="flex-1">
          <p class="text-sm font-medium text-foreground">
            {{ t('prospects.financial.notifications', 'Notifications') }}
          </p>
          <p class="text-xs text-muted-foreground">
            <span v-if="notificationsSent">
              {{ t('prospects.financial.notificationsSent', 'Email and SMS notifications have been sent') }}
            </span>
            <span v-else>
              {{ t('prospects.financial.notificationsPending', 'Notifications pending') }}
            </span>
          </p>
        </div>
        <span
          :class="[
            'px-2 py-1 rounded-full text-xs font-medium border',
            notificationsSent
              ? 'text-primary dark:text-primary-400 bg-primary-50 dark:bg-primary-700/20 border-primary-200 dark:border-primary-800'
              : 'text-yellow-600 dark:text-yellow-400 bg-yellow-50 dark:bg-yellow-900/20 border-yellow-200 dark:border-yellow-800',
          ]"
        >
          {{ notificationsSent ? t('common.sent', 'Sent') : t('common.pending', 'Pending') }}
        </span>
      </div>
    </div>
  </div>
</template>

