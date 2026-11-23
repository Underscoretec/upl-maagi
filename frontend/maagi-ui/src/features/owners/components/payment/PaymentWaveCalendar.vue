<template>
  <div class="bg-white rounded-lg shadow-sm border border-gray-200">
    <!-- Header with Navigation -->
    <div class="px-6 py-4 bg-gradient-to-r from-primary-50 to-primary-100 border-b border-primary-200">
      <div class="flex items-center justify-between">
        <div>
          <h3 class="text-lg font-semibold text-gray-900">
            {{ t('owner.financial.paymentCalendar') }}
          </h3>
          <p class="text-sm text-gray-600 mt-1">
            {{ t('owner.financial.biMonthlySchedule') }}
          </p>
        </div>

        <!-- Month/Year Navigation -->
        <div class="flex items-center gap-4">
          <button
            @click="previousMonth"
            class="p-2 text-gray-600 hover:text-primary-600 hover:bg-primary-50 rounded-md transition-colors"
            :title="t('common.previous')"
          >
            <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7" />
            </svg>
          </button>

          <div class="text-center min-w-[200px]">
            <h4 class="text-xl font-bold text-gray-900">
              {{ currentMonthDisplay }}
            </h4>
            <p class="text-sm text-gray-600">{{ currentYear }}</p>
          </div>

          <button
            @click="nextMonth"
            class="p-2 text-gray-600 hover:text-primary-600 hover:bg-primary-50 rounded-md transition-colors"
            :title="t('common.next')"
          >
            <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
            </svg>
          </button>

          <button
            @click="goToToday"
            class="ml-2 px-3 py-2 text-sm font-medium text-primary-700 bg-white border border-primary-300 rounded-md hover:bg-primary-50 transition-colors"
          >
            {{ t('dates.today') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Payment Wave Summary -->
    <div class="px-6 py-4 bg-gray-50 border-b border-gray-200">
      <div class="grid grid-cols-2 gap-4">
        <!-- Wave 1 Summary -->
        <div class="bg-blue-50 rounded-lg p-4 border border-blue-200">
          <div class="flex items-center justify-between mb-2">
            <div class="flex items-center gap-2">
              <div class="w-3 h-3 bg-blue-500 rounded-full"></div>
              <h5 class="font-semibold text-gray-900">{{ t('owner.financial.wave1') }}</h5>
            </div>
            <span class="text-xs text-gray-600">
              {{ formatWaveDate(currentMonth, currentYear, 11) }}
            </span>
          </div>
          <div class="grid grid-cols-2 gap-2 text-sm">
            <div>
              <p class="text-gray-600">{{ t('owner.financial.owners') }}</p>
              <p class="font-bold text-gray-900">{{ wave1Summary.ownerCount }}</p>
            </div>
            <div>
              <p class="text-gray-600">{{ t('owner.financial.totalAmount') }}</p>
              <p class="font-bold text-gray-900">{{ formatCurrency(wave1Summary.totalAmount) }}</p>
            </div>
          </div>
          <div class="mt-2 pt-2 border-t border-blue-300">
            <div class="flex items-center justify-between text-xs">
              <span
                :class="getStatusColor(wave1Summary.status)"
                class="px-2 py-1 rounded-full font-medium"
              >
                {{ t(`owner.financial.paymentStatus.${wave1Summary.status}`) }}
              </span>
              <button
                @click="viewWaveDetails(1)"
                class="text-blue-700 hover:text-blue-900 font-medium hover:underline"
              >
                {{ t('common.viewDetails') }}
              </button>
            </div>
          </div>
        </div>

        <!-- Wave 2 Summary -->
        <div class="bg-purple-50 rounded-lg p-4 border border-purple-200">
          <div class="flex items-center justify-between mb-2">
            <div class="flex items-center gap-2">
              <div class="w-3 h-3 bg-purple-500 rounded-full"></div>
              <h5 class="font-semibold text-gray-900">{{ t('owner.financial.wave2') }}</h5>
            </div>
            <span class="text-xs text-gray-600">
              {{ formatWaveDate(currentMonth, currentYear, 20) }}
            </span>
          </div>
          <div class="grid grid-cols-2 gap-2 text-sm">
            <div>
              <p class="text-gray-600">{{ t('owner.financial.owners') }}</p>
              <p class="font-bold text-gray-900">{{ wave2Summary.ownerCount }}</p>
            </div>
            <div>
              <p class="text-gray-600">{{ t('owner.financial.totalAmount') }}</p>
              <p class="font-bold text-gray-900">{{ formatCurrency(wave2Summary.totalAmount) }}</p>
            </div>
          </div>
          <div class="mt-2 pt-2 border-t border-purple-300">
            <div class="flex items-center justify-between text-xs">
              <span
                :class="getStatusColor(wave2Summary.status)"
                class="px-2 py-1 rounded-full font-medium"
              >
                {{ t(`owner.financial.paymentStatus.${wave2Summary.status}`) }}
              </span>
              <button
                @click="viewWaveDetails(2)"
                class="text-purple-700 hover:text-purple-900 font-medium hover:underline"
              >
                {{ t('common.viewDetails') }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Calendar Grid -->
    <div class="p-6">
      <!-- Weekday Headers -->
      <div class="grid grid-cols-7 gap-2 mb-2">
        <div
          v-for="day in weekdays"
          :key="day"
          class="text-center text-xs font-semibold text-gray-600 uppercase py-2"
        >
          {{ day }}
        </div>
      </div>

      <!-- Calendar Days -->
      <div class="grid grid-cols-7 gap-2">
        <div
          v-for="(day, index) in calendarDays"
          :key="index"
          class="aspect-square"
        >
          <!-- Empty cell for padding -->
          <div
            v-if="day.isEmpty"
            class="w-full h-full bg-gray-50 rounded-lg"
          ></div>

          <!-- Regular day -->
          <button
            v-else
            @click="selectDay(day)"
            :disabled="!day.isPaymentDay"
            class="w-full h-full rounded-lg border-2 transition-all relative"
            :class="getDayClasses(day)"
          >
            <!-- Day Number -->
            <div class="absolute top-1 left-1 right-1 flex justify-between items-start">
              <span
                class="text-sm font-semibold"
                :class="day.isToday ? 'text-white' : day.isPaymentDay ? 'text-gray-900' : 'text-gray-500'"
              >
                {{ day.date }}
              </span>
              <!-- Payment Wave Indicator -->
              <div v-if="day.isPaymentDay" class="flex gap-1">
                <div
                  v-if="day.wave === 1"
                  class="w-2 h-2 bg-blue-500 rounded-full"
                  :title="t('owner.financial.wave1')"
                ></div>
                <div
                  v-if="day.wave === 2"
                  class="w-2 h-2 bg-purple-500 rounded-full"
                  :title="t('owner.financial.wave2')"
                ></div>
              </div>
            </div>

            <!-- Payment Status Indicator -->
            <div v-if="day.isPaymentDay" class="absolute bottom-1 left-1 right-1">
              <div class="flex flex-col items-center gap-1">
                <div
                  class="w-full h-1 rounded-full"
                  :class="getPaymentStatusBarColor(day.paymentStatus)"
                ></div>
                <span class="text-[10px] font-medium" :class="getPaymentStatusTextColor(day.paymentStatus)">
                  {{ day.ownerCount || 0 }}
                </span>
              </div>
            </div>

            <!-- Today Indicator -->
            <div
              v-if="day.isToday"
              class="absolute inset-0 flex items-center justify-center pointer-events-none"
            >
              <div class="w-8 h-8 border-2 border-white rounded-full"></div>
            </div>
          </button>
        </div>
      </div>
    </div>

    <!-- Legend -->
    <div class="px-6 py-4 bg-gray-50 border-t border-gray-200">
      <div class="flex items-center justify-between">
        <h5 class="text-sm font-semibold text-gray-700">{{ t('common.legend') }}</h5>
        <div class="flex flex-wrap gap-4">
          <div class="flex items-center gap-2">
            <div class="w-3 h-3 bg-green-500 rounded-full"></div>
            <span class="text-xs text-gray-600">{{ t('owner.financial.paymentStatus.completed') }}</span>
          </div>
          <div class="flex items-center gap-2">
            <div class="w-3 h-3 bg-yellow-500 rounded-full"></div>
            <span class="text-xs text-gray-600">{{ t('owner.financial.paymentStatus.processing') }}</span>
          </div>
          <div class="flex items-center gap-2">
            <div class="w-3 h-3 bg-blue-500 rounded-full"></div>
            <span class="text-xs text-gray-600">{{ t('owner.financial.paymentStatus.pending') }}</span>
          </div>
          <div class="flex items-center gap-2">
            <div class="w-3 h-3 bg-red-500 rounded-full"></div>
            <span class="text-xs text-gray-600">{{ t('owner.financial.paymentStatus.issues') }}</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { getDefaultCurrency } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'

// Types
type PaymentStatus = 'completed' | 'processing' | 'pending' | 'issues'

interface CalendarDay {
  date: number
  fullDate: Date
  isToday: boolean
  isCurrentMonth: boolean
  isPaymentDay: boolean
  wave?: 1 | 2
  paymentStatus?: PaymentStatus
  ownerCount?: number
  totalAmount?: number
  isEmpty?: boolean
}

interface WaveSummary {
  ownerCount: number
  totalAmount: number
  status: PaymentStatus
  processedCount: number
  pendingCount: number
}

// Props
const props = defineProps<{
  selectedMonth?: number // 0-11
  selectedYear?: number
  autoRefresh?: boolean
}>()

// Emits
const emit = defineEmits<{
  'day-selected': [day: CalendarDay]
  'wave-selected': [wave: 1 | 2, date: Date]
  'month-changed': [month: number, year: number]
}>()

// Composables
const { t } = useI18n()

// State
const currentMonth = ref(props.selectedMonth ?? new Date().getMonth())
const currentYear = ref(props.selectedYear ?? new Date().getFullYear())
const selectedDay = ref<CalendarDay | null>(null)

// Mock data for wave summaries (will be replaced with API calls)
const wave1Summary = ref<WaveSummary>({
  ownerCount: 24,
  totalAmount: 45600000,
  status: 'completed' as PaymentStatus,
  processedCount: 24,
  pendingCount: 0
})

const wave2Summary = ref<WaveSummary>({
  ownerCount: 18,
  totalAmount: 34200000,
  status: 'pending' as PaymentStatus,
  processedCount: 0,
  pendingCount: 18
})

// Computed
const currentMonthDisplay = computed(() => {
  return formatCalendarDate(new Date(Date.UTC(currentYear.value, currentMonth.value, 1)), { format: { month: 'long' } })
})

const weekdays = computed(() => [
  t('dates.weekdays.sun'),
  t('dates.weekdays.mon'),
  t('dates.weekdays.tue'),
  t('dates.weekdays.wed'),
  t('dates.weekdays.thu'),
  t('dates.weekdays.fri'),
  t('dates.weekdays.sat')
])

const calendarDays = computed(() => {
  const days: CalendarDay[] = []
  const today = new Date()
  today.setHours(0, 0, 0, 0)

  // First day of the current month
  const firstDay = new Date(currentYear.value, currentMonth.value, 1)
  const startingDayOfWeek = firstDay.getDay()

  // Last day of the current month
  const lastDay = new Date(currentYear.value, currentMonth.value + 1, 0)
  const daysInMonth = lastDay.getDate()

  // Add empty cells for days before the first day of the month
  for (let i = 0; i < startingDayOfWeek; i++) {
    days.push({ isEmpty: true } as CalendarDay)
  }

  // Add days of the month
  for (let date = 1; date <= daysInMonth; date++) {
    const fullDate = new Date(currentYear.value, currentMonth.value, date)
    fullDate.setHours(0, 0, 0, 0)

    const isToday = fullDate.getTime() === today.getTime()
    const isPaymentDay = date === 11 || date === 20
    const wave = date === 11 ? 1 : date === 20 ? 2 : undefined

    let paymentStatus: PaymentStatus | undefined
    let ownerCount: number | undefined

    if (isPaymentDay) {
      if (wave === 1) {
        paymentStatus = determinePaymentStatus(fullDate, wave1Summary.value)
        ownerCount = wave1Summary.value.ownerCount
      } else if (wave === 2) {
        paymentStatus = determinePaymentStatus(fullDate, wave2Summary.value)
        ownerCount = wave2Summary.value.ownerCount
      }
    }

    days.push({
      date,
      fullDate,
      isToday,
      isCurrentMonth: true,
      isPaymentDay,
      wave,
      paymentStatus,
      ownerCount
    })
  }

  return days
})

// Methods
function determinePaymentStatus(date: Date, waveSummary: WaveSummary): PaymentStatus {
  const today = new Date()
  today.setHours(0, 0, 0, 0)

  // Past dates
  if (date < today) {
    return waveSummary.status === 'completed' ? 'completed' : 'issues'
  }

  // Today
  if (date.getTime() === today.getTime()) {
    return waveSummary.status === 'processing' ? 'processing' : 'pending'
  }

  // Future dates
  return 'pending'
}

function getDayClasses(day: CalendarDay): string {
  const classes: string[] = []

  if (day.isToday) {
    classes.push('bg-primary-600 border-primary-700 ring-2 ring-primary-300')
  } else if (day.isPaymentDay) {
    if (day.wave === 1) {
      classes.push('bg-blue-50 border-blue-300 hover:bg-blue-100 hover:border-blue-400')
    } else {
      classes.push('bg-purple-50 border-purple-300 hover:bg-purple-100 hover:border-purple-400')
    }
    classes.push('cursor-pointer')
  } else {
    classes.push('bg-white border-gray-200 cursor-default')
  }

  if (selectedDay.value?.fullDate.getTime() === day.fullDate.getTime()) {
    classes.push('ring-2 ring-offset-2 ring-primary-500')
  }

  return classes.join(' ')
}

function getPaymentStatusBarColor(status?: PaymentStatus): string {
  switch (status) {
    case 'completed':
      return 'bg-green-500'
    case 'processing':
      return 'bg-yellow-500'
    case 'pending':
      return 'bg-blue-500'
    case 'issues':
      return 'bg-red-500'
    default:
      return 'bg-gray-300'
  }
}

function getPaymentStatusTextColor(status?: PaymentStatus): string {
  switch (status) {
    case 'completed':
      return 'text-green-700'
    case 'processing':
      return 'text-yellow-700'
    case 'pending':
      return 'text-blue-700'
    case 'issues':
      return 'text-red-700'
    default:
      return 'text-gray-600'
  }
}

function getStatusColor(status: PaymentStatus): string {
  switch (status) {
    case 'completed':
      return 'bg-green-100 text-green-800'
    case 'processing':
      return 'bg-yellow-100 text-yellow-800'
    case 'pending':
      return 'bg-blue-100 text-blue-800'
    case 'issues':
      return 'bg-red-100 text-red-800'
    default:
      return 'bg-gray-100 text-gray-800'
  }
}

function formatCurrency(amount: number): string {
  return new Intl.NumberFormat('fr-FR', {
    style: 'currency',
    currency: getDefaultCurrency(),
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(amount)
}

function formatWaveDate(month: number, year: number, day: number): string {
  return formatCalendarDate(new Date(Date.UTC(year, month, day)), { format: { month: 'short', day: 'numeric', year: 'numeric' } })
}

function previousMonth(): void {
  if (currentMonth.value === 0) {
    currentMonth.value = 11
    currentYear.value--
  } else {
    currentMonth.value--
  }
  emit('month-changed', currentMonth.value, currentYear.value)
  loadWaveData()
}

function nextMonth(): void {
  if (currentMonth.value === 11) {
    currentMonth.value = 0
    currentYear.value++
  } else {
    currentMonth.value++
  }
  emit('month-changed', currentMonth.value, currentYear.value)
  loadWaveData()
}

function goToToday(): void {
  const today = new Date()
  currentMonth.value = today.getMonth()
  currentYear.value = today.getFullYear()
  emit('month-changed', currentMonth.value, currentYear.value)
  loadWaveData()
}

function selectDay(day: CalendarDay): void {
  if (!day.isPaymentDay) return

  selectedDay.value = day
  emit('day-selected', day)

  if (day.wave) {
    emit('wave-selected', day.wave, day.fullDate)
  }
}

function viewWaveDetails(wave: 1 | 2): void {
  const day = wave === 1 ? 11 : 20
  const date = new Date(currentYear.value, currentMonth.value, day)
  emit('wave-selected', wave, date)
}

async function loadWaveData(): Promise<void> {
  // TODO: Replace with actual API call when backend is ready
  // const response = await fetch(`/api/v1/owners/payment-waves?month=${currentMonth.value}&year=${currentYear.value}`)
  // const data = await response.json()

  // Mock data based on date
  const today = new Date()
  const wave1Date = new Date(currentYear.value, currentMonth.value, 11)
  const wave2Date = new Date(currentYear.value, currentMonth.value, 20)

  // Wave 1 status logic
  if (wave1Date < today) {
    wave1Summary.value.status = 'completed'
  } else if (wave1Date.toDateString() === today.toDateString()) {
    wave1Summary.value.status = 'processing'
  } else {
    wave1Summary.value.status = 'pending'
  }

  // Wave 2 status logic
  if (wave2Date < today) {
    wave2Summary.value.status = 'completed'
  } else if (wave2Date.toDateString() === today.toDateString()) {
    wave2Summary.value.status = 'processing'
  } else {
    wave2Summary.value.status = 'pending'
  }
}

// Lifecycle
onMounted(() => {
  loadWaveData()
})
</script>
