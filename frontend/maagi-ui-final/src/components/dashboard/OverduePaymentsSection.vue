<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { DollarSign, Calendar } from 'lucide-vue-next'
import { rentalPaymentApi, type RentPayment } from '@/services/rentalPaymentApi'

const { t } = useTranslation()
const router = useRouter()

const payments = ref<RentPayment[]>([])
const total = ref(0)
const isLoading = ref(true)

const fetchOverduePayments = async () => {
  isLoading.value = true
  try {
    const response = await rentalPaymentApi.getOverduePayments({ page: 1, page_size: 5 })
    payments.value = response.payments
    total.value = response.total
  } catch (error) {
    console.error('Failed to fetch overdue payments:', error)
    payments.value = []
    total.value = 0
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  fetchOverduePayments()
})

const formatDate = (dateStr: string) => {
  if (!dateStr) return '—'
  const d = new Date(dateStr)
  return d.toLocaleDateString(undefined, { day: '2-digit', month: '2-digit', year: 'numeric' })
}

const formatAmount = (payment: RentPayment) => {
  const ad = payment.amount_due
  if (!ad) return '—'
  const amount = typeof ad.amount === 'number' ? ad.amount : 0
  const currency = ad.currency || ''
  return `${amount.toString().replace(/\B(?=(\d{3})+(?!\d))/g, ' ')} ${currency}`.trim()
}

const goToLease = (leaseId: string) => {
  router.push({ name: 'lease-detail', params: { id: leaseId } })
}

const goToRentPayments = () => {
  router.push({ name: 'rent-payments' })
}
</script>

<template>
  <div class="bg-white rounded-3xl border border-zinc-100 shadow-sm p-4 sm:p-6">
    <div class="flex items-center justify-between mb-4">
      <h2 class="text-lg font-semibold text-zinc-900">
        {{ t('features.dashboard.overduePayments.title', 'Overdue payments') }}
      </h2>
      <button
        type="button"
        class="text-sm font-medium text-primary hover:underline"
        @click="goToRentPayments"
      >
        {{ t('common.buttons.viewAll', 'View All') }}
      </button>
    </div>
    <p class="text-xs text-zinc-500 mb-4">
      {{ total > 0 ? t('features.dashboard.overduePayments.subtitleCount', { count: total }) : t('features.dashboard.overduePayments.subtitle', 'Rent payments past due date') }}
    </p>

    <div v-if="isLoading" class="space-y-3">
      <div v-for="i in 4" :key="i" class="animate-pulse">
        <div class="flex gap-4 items-center">
          <div class="w-10 h-10 bg-zinc-100 rounded-lg shrink-0" />
          <div class="flex-1 space-y-2">
            <div class="h-4 bg-zinc-100 rounded w-3/4" />
            <div class="h-3 bg-zinc-100 rounded w-1/2" />
          </div>
        </div>
      </div>
    </div>

    <div
      v-else-if="payments.length === 0"
      class="text-center py-12"
    >
      <div class="w-16 h-16 bg-primary-100 rounded-full flex items-center justify-center mx-auto mb-4">
        <DollarSign class="w-8 h-8 text-primary" />
      </div>
      <h3 class="text-base font-semibold text-zinc-900 mb-2">
        {{ t('features.dashboard.overduePayments.none', 'No overdue payments') }}
      </h3>
      <p class="text-sm text-zinc-500 mb-4">
        {{ t('features.dashboard.overduePayments.noneMessage', 'All rent payments are up to date.') }}
      </p>
      <button
        type="button"
        class="text-sm font-medium text-primary hover:underline"
        @click="goToRentPayments"
      >
        {{ t('features.dashboard.overduePayments.viewPayments', 'View rent payments') }}
      </button>
    </div>

    <div v-else class="space-y-3 max-h-[600px] overflow-y-auto pr-2">
      <button
        v-for="payment in payments"
        :key="payment.id"
        type="button"
        class="w-full flex gap-4 border border-zinc-100 rounded-xl p-3 hover:border-zinc-200 transition-all duration-200 text-left group"
        @click="goToLease(payment.lease_id)"
      >
        <div class="w-10 h-10 rounded-lg bg-primary-100 flex items-center justify-center shrink-0 group-hover:bg-primary-200 transition-colors">
          <DollarSign class="w-5 h-5 text-primary-700" />
        </div>
        <div class="flex-1 min-w-0">
          <p class="font-medium text-zinc-900 truncate">
            {{ t('features.dashboard.overduePayments.lease', 'Lease') }} {{ payment.lease_id.slice(0, 8) }}…
          </p>
          <p class="text-sm text-zinc-500">
            {{ formatAmount(payment) }}
          </p>
          <div class="flex items-center gap-1.5 mt-1 text-xs text-zinc-500">
            <Calendar class="w-3.5 h-3.5 shrink-0" />
            <span>{{ t('features.dashboard.overduePayments.due', 'Due') }} {{ formatDate(payment.due_date) }}</span>
          </div>
        </div>
        <span class="text-sm font-medium text-primary shrink-0 self-center">
          {{ t('common.buttons.view', 'View') }}
        </span>
      </button>
    </div>
  </div>
</template>

<style scoped></style>
