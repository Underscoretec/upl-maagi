<script setup lang="ts">
import { ref, onMounted, onUnmounted, watch, computed } from 'vue'
import { useTranslation } from 'i18next-vue'
import i18next from 'i18next'
import { ChevronDown, Check } from 'lucide-vue-next'
import { ownerApi } from '@/services/ownerApi'
import type {
  PaymentWaveSchedule,
  PaymentWaveResponse,
  TransferOrderResponse,
} from '@/types/owner'
import PageHeader from '@/components/ui/PageHeader.vue'
import { useToast } from '@/composables/useToast'
import { CreditCard, Play, FileOutput, CheckCircle, AlertCircle, RefreshCw } from 'lucide-vue-next'

const { t } = useTranslation()
const toast = useToast()

const now = new Date()
const selectedMonth = ref(now.getMonth() + 1)
const selectedYear = ref(now.getFullYear())
const schedule = ref<PaymentWaveSchedule | null>(null)
const scheduleError = ref<string | null>(null)
const isLoadingSchedule = ref(false)
const processResult = ref<PaymentWaveResponse | null>(null)
const processingWave = ref<1 | 2 | null>(null)
const transferStatementIds = ref<string>('')
const groupingMethod = ref<'by-bank' | 'single'>('by-bank')
const exportFormats = ref<string[]>(['csv'])
const transferResult = ref<TransferOrderResponse | null>(null)
const isCreatingTransfer = ref(false)

const breadcrumbItems = computed(() => [
  { label: t('owners.title', 'Owners'), path: '/owner-management' },
  { label: t('owners.paymentWaves.title', 'Payment waves') },
])

const fetchSchedule = async () => {
  isLoadingSchedule.value = true
  scheduleError.value = null
  processResult.value = null
  try {
    schedule.value = await ownerApi.getPaymentWaveSchedule(selectedMonth.value, selectedYear.value)
  } catch (error: unknown) {
    const err = error as { response?: { data?: { message?: string; details?: string } } }
    const msg = err?.response?.data?.details ?? err?.response?.data?.message ?? t('schedules.errors.loadFailed', 'Failed to load schedule')
    const details = err?.response?.data?.details
    scheduleError.value = details ? `${msg}: ${details}` : msg
    schedule.value = null
    toast.error(msg)
  } finally {
    isLoadingSchedule.value = false
  }
}

const formatPrice = (amount: number, currency: string = 'XOF') => {
  const f = String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return (currency === 'XOF' || currency === 'XAF') ? `${f} FCFA` : `${f} ${currency}`
}

const formatWaveDate = (dateStr: string) => {
  return new Date(dateStr).toLocaleDateString('en-GB', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
  })
}

const processWave = async (waveNumber: 1 | 2, dryRun = false) => {
  if (processingWave.value) return
  const confirmMsg = dryRun
    ? t('owners.paymentWaves.confirmDryRun', 'Run dry run (no payments)?')
    : t('owners.paymentWaves.confirmProcess', 'Process this payment wave? Payments will be executed.')
  if (!window.confirm(confirmMsg)) return
  processingWave.value = waveNumber
  processResult.value = null
  try {
    const result = await ownerApi.processPaymentWave({
      wave_number: waveNumber,
      month: selectedMonth.value,
      year: selectedYear.value,
      dry_run: dryRun,
    })
    processResult.value = result
    if (dryRun) {
      toast.success(t('owners.paymentWaves.dryRunComplete', 'Dry run complete'))
    } else {
      toast.success(
        t('owners.paymentWaves.processComplete', 'Wave processed') +
          `: ${result.successful_payouts} ok, ${result.failed_payouts} failed`,
      )
    }
  } catch (error: unknown) {
    const err = error as { response?: { data?: { message?: string; details?: string } } }
    toast.error(t('common.errors.saveFailed', t('common.errors.saveFailed', 'Failed to process wave')))
  } finally {
    processingWave.value = null
  }
}

const createTransferOrders = async () => {
  const ids = transferStatementIds.value
    .split(/[\s,]+/)
    .map((s) => s.trim())
    .filter(Boolean)
  if (ids.length === 0) {
    toast.error(t('owners.paymentWaves.enterStatementIds', 'Enter at least one statement ID'))
    return
  }
  isCreatingTransfer.value = true
  transferResult.value = null
  try {
    const result = await ownerApi.createTransferOrders({
      statement_ids: ids,
      grouping_method: groupingMethod.value,
      export_formats: exportFormats.value.length ? exportFormats.value : undefined,
    })
    transferResult.value = result
    toast.success(
      t('owners.paymentWaves.transferOrdersCreated', 'Transfer orders created') +
        `: ${result.total_orders} orders`,
    )
  } catch (error: unknown) {
    const err = error as { response?: { data?: { message?: string; details?: string } } }
    toast.error(t('common.errors.saveFailed', t('common.errors.saveFailed', 'Failed to create transfer orders')))
  } finally {
    isCreatingTransfer.value = false
  }
}

const monthOptions = computed(() => {
  const locale = (i18next.language || 'en').toLowerCase().startsWith('fr') ? 'fr-FR' : 'en-US'
  return Array.from({ length: 12 }, (_, i) => ({
    value: i + 1,
    label: new Date(2000, i).toLocaleString(locale, { month: 'long' }),
  }))
})
const yearOptions = Array.from({ length: 5 }, (_, i) => now.getFullYear() - 2 + i)

const selectedMonthLabel = computed(
  () => monthOptions.value.find((o) => o.value === selectedMonth.value)?.label ?? '',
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
  selectedMonth.value = value
  isMonthOpen.value = false
}
const pickYear = (value: number) => {
  selectedYear.value = value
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
  fetchSchedule()
  document.addEventListener('click', handleClickOutside)
})
onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})
watch([selectedMonth, selectedYear], fetchSchedule)
</script>

<template>
  <div class="bg-zinc-50">
    <div class="max-w-4xl mx-auto">
      <PageHeader
        :title="t('owners.paymentWaves.title', 'Payment waves')"
        :description="t('owners.paymentWaves.description', 'Bi-monthly owner payout schedule and processing.')"
        :breadcrumbs="breadcrumbItems"
      />

      <!-- Month / Year selector -->
      <div class="flex flex-wrap items-end gap-4 mb-6">
        <!-- Month picker -->
        <div class="flex flex-col gap-1.5">
          <label class="text-sm font-medium text-zinc-500">{{ t('owners.paymentWaves.month', 'Month') }}</label>
          <div ref="monthRef" class="relative">
            <button
              type="button"
              @click.stop="toggleMonth"
              :aria-expanded="isMonthOpen"
              aria-haspopup="listbox"
              class="inline-flex items-center justify-between gap-3 min-w-[180px] rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm text-zinc-900 hover:border-primary/40 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary transition-colors"
            >
              <span>{{ selectedMonthLabel }}</span>
              <ChevronDown
                :class="['w-4 h-4 text-zinc-500 transition-transform', isMonthOpen && 'rotate-180']"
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
                class="absolute left-0 mt-2 w-full min-w-[180px] max-h-64 overflow-auto rounded-lg border border-zinc-200 bg-white shadow-lg py-1 z-20"
              >
                <li
                  v-for="opt in monthOptions"
                  :key="opt.value"
                  role="option"
                  :aria-selected="opt.value === selectedMonth"
                  @click="pickMonth(opt.value)"
                  :class="[
                    'flex items-center gap-2 px-3 py-2 text-sm cursor-pointer transition-colors',
                    opt.value === selectedMonth
                      ? 'bg-primary/10 text-primary font-medium'
                      : 'text-zinc-900 hover:bg-primary/5 hover:text-primary',
                  ]"
                >
                  <Check v-if="opt.value === selectedMonth" class="w-4 h-4 text-primary" />
                  <span v-else class="w-4 h-4" />
                  <span class="flex-1 capitalize">{{ opt.label }}</span>
                </li>
              </ul>
            </Transition>
          </div>
        </div>

        <!-- Year picker -->
        <div class="flex flex-col gap-1.5">
          <label class="text-sm font-medium text-zinc-500">{{ t('owners.paymentWaves.year', 'Year') }}</label>
          <div ref="yearRef" class="relative">
            <button
              type="button"
              @click.stop="toggleYear"
              :aria-expanded="isYearOpen"
              aria-haspopup="listbox"
              class="inline-flex items-center justify-between gap-3 min-w-[140px] rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm text-zinc-900 hover:border-primary/40 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary transition-colors"
            >
              <span>{{ selectedYear }}</span>
              <ChevronDown
                :class="['w-4 h-4 text-zinc-500 transition-transform', isYearOpen && 'rotate-180']"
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
                class="absolute left-0 mt-2 w-full min-w-[140px] rounded-lg border border-zinc-200 bg-white shadow-lg py-1 z-20"
              >
                <li
                  v-for="y in yearOptions"
                  :key="y"
                  role="option"
                  :aria-selected="y === selectedYear"
                  @click="pickYear(y)"
                  :class="[
                    'flex items-center gap-2 px-3 py-2 text-sm cursor-pointer transition-colors',
                    y === selectedYear
                      ? 'bg-primary/10 text-primary font-medium'
                      : 'text-zinc-900 hover:bg-primary/5 hover:text-primary',
                  ]"
                >
                  <Check v-if="y === selectedYear" class="w-4 h-4 text-primary" />
                  <span v-else class="w-4 h-4" />
                  <span class="flex-1">{{ y }}</span>
                </li>
              </ul>
            </Transition>
          </div>
        </div>
      </div>

      <!-- Schedule loading -->
      <div v-if="isLoadingSchedule" class="flex justify-center py-12">
        <div class="animate-spin rounded-full h-10 w-10 border-2 border-zinc-200 border-t-primary"></div>
      </div>

      <!-- Schedule error (e.g. backend HoldThreshold / schedule service issue) -->
      <div v-else-if="scheduleError" class="bg-amber-50 border border-amber-200 rounded-xl p-6 mb-8">
        <div class="flex items-start gap-3">
          <AlertCircle class="w-6 h-6 text-amber-600 shrink-0 mt-0.5" />
          <div class="min-w-0 flex-1">
            <h3 class="text-sm font-semibold text-amber-800 mb-1">
              {{ t('owners.paymentWaves.scheduleUnavailable', 'Schedule temporarily unavailable') }}
            </h3>
            <p class="text-sm text-amber-700 mb-3">
              {{ t('owners.paymentWaves.scheduleUnavailableDescription', 'The payment wave schedule could not be loaded. You can still create transfer orders below if you have statement IDs from a previous run.') }}
            </p>
            <button
              type="button"
              @click="fetchSchedule"
              :disabled="isLoadingSchedule"
              class="inline-flex items-center gap-2 px-3 py-2 text-sm font-medium rounded-lg bg-amber-100 text-amber-800 hover:bg-amber-200 disabled:opacity-50"
            >
              <RefreshCw :class="{ 'animate-spin': isLoadingSchedule }" class="w-4 h-4" />
              {{ t('owners.paymentWaves.retry', 'Retry') }}
            </button>
          </div>
        </div>
      </div>

      <!-- No schedule data (success but empty) -->
      <div v-else-if="!schedule" class="bg-white border border-zinc-100 rounded-xl p-8 mb-8 text-center">
        <CreditCard class="w-12 h-12 text-zinc-400 mx-auto mb-3" />
        <p class="text-zinc-500">{{ t('owners.paymentWaves.noScheduleData', 'No schedule data for this month.') }}</p>
      </div>

      <!-- Wave cards -->
      <div v-else class="grid grid-cols-1 md:grid-cols-2 gap-6 mb-8">
        <div
          class="bg-white border border-zinc-100 rounded-xl p-6 shadow-sm"
        >
          <div class="flex items-center gap-2 mb-4">
            <CreditCard class="w-5 h-5 text-primary" />
            <h2 class="text-lg font-semibold text-zinc-900">{{ t('owners.paymentWaves.wave1', 'Wave 1') }}</h2>
          </div>
          <div class="space-y-2 text-sm">
            <p class="text-zinc-500">{{ formatWaveDate(schedule.wave1.date) }}</p>
            <p><span class="text-zinc-500">{{ t('owners.paymentWaves.ownerCount', 'Owners') }}:</span> {{ schedule.wave1.owner_count }}</p>
            <p><span class="text-zinc-500">{{ t('owners.paymentWaves.totalAmount', 'Total') }}:</span> {{ formatPrice(Number(schedule.wave1.total_amount?.amount ?? 0), schedule.wave1.total_amount?.currency ?? 'XOF') }}</p>
            <p><span class="text-zinc-500">{{ t('owners.paymentWaves.status', 'Status') }}:</span> <span class="capitalize">{{ schedule.wave1.status }}</span></p>
          </div>
          <div class="mt-4 flex gap-2">
            <button
              type="button"
              :disabled="processingWave !== null"
              @click="processWave(1, true)"
              class="px-3 py-2 text-sm font-medium rounded-lg border border-zinc-200 hover:bg-zinc-50 disabled:opacity-50"
            >
              {{ t('owners.paymentWaves.dryRun', 'Dry run') }}
            </button>
            <button
              type="button"
              :disabled="processingWave !== null"
              @click="processWave(1, false)"
              class="inline-flex items-center gap-2 px-4 py-2 text-sm font-medium rounded-lg bg-primary text-white hover:bg-primary-700 disabled:opacity-50"
            >
              <Play v-if="processingWave !== 1" class="w-4 h-4" />
              <span v-else class="animate-pulse">…</span>
              {{ t('owners.paymentWaves.process', 'Process') }}
            </button>
          </div>
        </div>
        <div
          class="bg-white border border-zinc-100 rounded-xl p-6 shadow-sm"
        >
          <div class="flex items-center gap-2 mb-4">
            <CreditCard class="w-5 h-5 text-primary" />
            <h2 class="text-lg font-semibold text-zinc-900">{{ t('owners.paymentWaves.wave2', 'Wave 2') }}</h2>
          </div>
          <div class="space-y-2 text-sm">
            <p class="text-zinc-500">{{ formatWaveDate(schedule.wave2.date) }}</p>
            <p><span class="text-zinc-500">{{ t('owners.paymentWaves.ownerCount', 'Owners') }}:</span> {{ schedule.wave2.owner_count }}</p>
            <p><span class="text-zinc-500">{{ t('owners.paymentWaves.totalAmount', 'Total') }}:</span> {{ formatPrice(Number(schedule.wave2.total_amount?.amount ?? 0), schedule.wave2.total_amount?.currency ?? 'XOF') }}</p>
            <p><span class="text-zinc-500">{{ t('owners.paymentWaves.status', 'Status') }}:</span> <span class="capitalize">{{ schedule.wave2.status }}</span></p>
          </div>
          <div class="mt-4 flex gap-2">
            <button
              type="button"
              :disabled="processingWave !== null"
              @click="processWave(2, true)"
              class="px-3 py-2 text-sm font-medium rounded-lg border border-zinc-200 hover:bg-zinc-50 disabled:opacity-50"
            >
              {{ t('owners.paymentWaves.dryRun', 'Dry run') }}
            </button>
            <button
              type="button"
              :disabled="processingWave !== null"
              @click="processWave(2, false)"
              class="inline-flex items-center gap-2 px-4 py-2 text-sm font-medium rounded-lg bg-primary text-white hover:bg-primary-700 disabled:opacity-50"
            >
              <Play v-if="processingWave !== 2" class="w-4 h-4" />
              <span v-else class="animate-pulse">…</span>
              {{ t('owners.paymentWaves.process', 'Process') }}
            </button>
          </div>
        </div>
      </div>

      <!-- Process result -->
      <div v-if="processResult" class="bg-white border border-zinc-100 rounded-xl p-6 mb-8 shadow-sm">
        <h3 class="text-base font-semibold text-zinc-900 mb-3 flex items-center gap-2">
          <CheckCircle class="w-4 h-4 text-green-600" />
          {{ t('owners.paymentWaves.lastResult', 'Last process result') }}
        </h3>
        <div class="text-sm space-y-1">
          <p>{{ t('owners.paymentWaves.successfulPayouts', 'Successful') }}: {{ processResult.successful_payouts }}</p>
          <p>{{ t('owners.paymentWaves.failedPayouts', 'Failed') }}: {{ processResult.failed_payouts }}</p>
          <p v-if="processResult.errors?.length">
            <span class="text-red-600">{{ t('owners.paymentWaves.errors', 'Errors') }}:</span>
            <ul class="list-disc list-inside mt-1">
              <li v-for="(e, i) in processResult.errors" :key="i">{{ e.error }}</li>
            </ul>
          </p>
        </div>
      </div>

      <!-- Create transfer orders -->
      <div class="bg-white border border-zinc-100 rounded-xl p-6 shadow-sm mb-8">
        <div class="flex items-center gap-2 mb-4">
          <FileOutput class="w-5 h-5 text-primary" />
          <h2 class="text-lg font-semibold text-zinc-900">{{ t('owners.paymentWaves.createTransferOrders', 'Create transfer orders') }}</h2>
        </div>
        <p class="text-sm text-zinc-500 mb-4">
          {{ t('owners.paymentWaves.transferOrdersDescription', 'Enter statement IDs (comma or space separated) from a processed batch to generate transfer orders.') }}
        </p>
        <div class="space-y-4">
          <div>
            <label class="block text-sm font-medium text-zinc-500 mb-1">{{ t('owners.paymentWaves.statementIds', 'Statement IDs') }}</label>
            <input
              v-model="transferStatementIds"
              type="text"
              placeholder="e.g. id1, id2, id3"
              class="w-full rounded-lg border border-zinc-200 px-3 py-2 text-sm focus:ring-2 focus:ring-primary/20 focus:border-primary"
            />
          </div>
          <div class="flex flex-wrap gap-4">
            <div>
              <label class="block text-sm font-medium text-zinc-500 mb-1">{{ t('owners.paymentWaves.groupingMethod', 'Grouping') }}</label>
              <select
                v-model="groupingMethod"
                class="rounded-lg border border-zinc-200 px-3 py-2 text-sm bg-white"
              >
                <option value="by-bank">{{ t('owners.paymentWaves.byBank', 'By bank') }}</option>
                <option value="single">{{ t('owners.paymentWaves.single', 'Single') }}</option>
              </select>
            </div>
          </div>
          <button
            type="button"
            :disabled="isCreatingTransfer"
            @click="createTransferOrders"
            class="inline-flex items-center gap-2 px-4 py-2 text-sm font-medium rounded-lg bg-primary text-white hover:bg-primary-700 disabled:opacity-50"
          >
            <span v-if="isCreatingTransfer" class="animate-pulse">…</span>
            {{ t('owners.paymentWaves.createTransferOrders', 'Create transfer orders') }}
          </button>
        </div>
        <div v-if="transferResult" class="mt-4 pt-4 border-t border-zinc-200">
          <p class="text-sm font-medium text-zinc-900">{{ t('owners.paymentWaves.totalOrders', 'Total orders') }}: {{ transferResult.total_orders }}</p>
          <p class="text-sm text-zinc-500">{{ t('owners.paymentWaves.totalAmount', 'Total') }}: {{ formatPrice(Number(transferResult.total_amount?.amount ?? 0), transferResult.total_amount?.currency ?? 'XOF') }}</p>
          <div v-if="transferResult.generated_files?.length" class="mt-2">
            <p class="text-sm font-medium mb-1">{{ t('owners.paymentWaves.downloads', 'Downloads') }}</p>
            <a
              v-for="f in transferResult.generated_files"
              :key="f.format"
              :href="f.url"
              target="_blank"
              rel="noopener noreferrer"
              class="block text-sm text-primary hover:underline"
            >
              {{ f.filename || f.format }}
            </a>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
