<template>
  <div class="bg-white rounded-lg shadow-sm border border-gray-200">
    <!-- Header -->
    <div class="px-6 py-4 bg-gradient-to-r from-primary-50 to-primary-100 border-b border-primary-200">
      <div class="flex items-center justify-between">
        <div>
          <h3 class="text-lg font-semibold text-gray-900">
            {{ t('owner.financial.statementGenerator') }}
          </h3>
          <p class="text-sm text-gray-600 mt-1">
            {{ mode === 'single' ? t('owner.financial.singleStatement') : t('owner.financial.bulkStatements') }}
          </p>
        </div>
        <button
          v-if="showCloseButton"
          @click="$emit('close')"
          class="p-2 text-gray-600 hover:text-gray-900 hover:bg-gray-100 rounded-md transition-colors"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
          </svg>
        </button>
      </div>
    </div>

    <div class="p-6 space-y-6">
      <!-- Mode Selection (for bulk mode) -->
      <div v-if="mode === 'bulk'" class="bg-blue-50 border border-blue-200 rounded-lg p-4">
        <div class="flex items-center gap-3">
          <svg class="w-8 h-8 text-blue-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
          </svg>
          <div>
            <p class="font-semibold text-gray-900">
              {{ selectedOwnerIds.length }} {{ t('owner.financial.ownersSelected') }}
            </p>
            <p class="text-sm text-gray-600">
              {{ t('owner.financial.bulkGenerationDesc') }}
            </p>
          </div>
        </div>
      </div>

      <!-- Period Selection -->
      <div class="space-y-3">
        <label class="block text-sm font-semibold text-gray-900">
          {{ t('owner.financial.statementPeriod') }}
        </label>
        <div class="grid grid-cols-2 gap-3">
          <button
            v-for="period in periodOptions"
            :key="period.value"
            @click="selectedPeriod = period.value"
            class="px-4 py-3 rounded-lg border-2 transition-all text-left"
            :class="
              selectedPeriod === period.value
                ? 'border-primary-500 bg-primary-50 text-primary-900'
                : 'border-gray-200 hover:border-gray-300 text-gray-700'
            "
          >
            <div class="flex items-center justify-between">
              <div>
                <p class="font-medium">{{ period.label }}</p>
                <p class="text-xs text-gray-600 mt-1">{{ period.description }}</p>
              </div>
              <div
                v-if="selectedPeriod === period.value"
                class="w-5 h-5 bg-primary-600 rounded-full flex items-center justify-center"
              >
                <svg class="w-3 h-3 text-white" fill="currentColor" viewBox="0 0 20 20">
                  <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                </svg>
              </div>
            </div>
          </button>
        </div>

        <!-- Custom Date Range -->
        <div v-if="selectedPeriod === 'custom'" class="mt-3 p-4 bg-gray-50 rounded-lg space-y-3">
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                {{ t('owner.financial.startDate') }}
              </label>
              <input
                v-model="customStartDate"
                type="date"
                min="2020-01-01"
                :max="customEndDate || '2099-12-31'"
                class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-primary-500"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                {{ t('owner.financial.endDate') }}
              </label>
              <input
                v-model="customEndDate"
                type="date"
                :min="customStartDate || '2020-01-01'"
                max="2099-12-31"
                class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-primary-500"
              />
            </div>
          </div>
        </div>
      </div>

      <!-- Format Selection -->
      <div class="space-y-3">
        <label class="block text-sm font-semibold text-gray-900">
          {{ t('owner.financial.outputFormat') }}
        </label>
        <div class="grid grid-cols-3 gap-3">
          <button
            v-for="format in formatOptions"
            :key="format.value"
            @click="selectedFormat = format.value"
            class="px-4 py-3 rounded-lg border-2 transition-all"
            :class="
              selectedFormat === format.value
                ? 'border-primary-500 bg-primary-50'
                : 'border-gray-200 hover:border-gray-300'
            "
          >
            <div class="flex flex-col items-center gap-2">
              <svg class="w-8 h-8" :class="selectedFormat === format.value ? 'text-primary-600' : 'text-gray-400'" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" :d="format.icon" />
              </svg>
              <span class="text-sm font-medium" :class="selectedFormat === format.value ? 'text-primary-900' : 'text-gray-700'">
                {{ format.label }}
              </span>
            </div>
          </button>
        </div>
      </div>

      <!-- Delivery Method -->
      <div class="space-y-3">
        <label class="block text-sm font-semibold text-gray-900">
          {{ t('owner.financial.deliveryMethod') }}
        </label>
        <div class="space-y-2">
          <label
            v-for="method in deliveryMethods"
            :key="method.value"
            class="flex items-center gap-3 p-3 border-2 rounded-lg cursor-pointer transition-all"
            :class="
              selectedDelivery.includes(method.value)
                ? 'border-primary-500 bg-primary-50'
                : 'border-gray-200 hover:border-gray-300'
            "
          >
            <input
              v-model="selectedDelivery"
              type="checkbox"
              :value="method.value"
              class="sr-only"
            />
            <div
              class="flex items-center justify-center w-5 h-5 rounded border-2 shrink-0 transition-colors"
              :class="
                selectedDelivery.includes(method.value)
                  ? 'bg-primary-600 border-primary-600'
                  : 'border-gray-300 bg-white'
              "
            >
              <svg v-if="selectedDelivery.includes(method.value)" class="w-3 h-3 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="3" d="M5 13l4 4L19 7" />
              </svg>
            </div>
            <div class="flex items-center gap-3 flex-1">
              <svg class="w-6 h-6 text-gray-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" :d="method.icon" />
              </svg>
              <div>
                <p class="font-medium text-gray-900">{{ method.label }}</p>
                <p class="text-xs text-gray-600">{{ method.description }}</p>
              </div>
            </div>
          </label>
        </div>
      </div>

      <!-- Include Options -->
      <div class="space-y-3">
        <label class="block text-sm font-semibold text-gray-900">
          {{ t('owner.financial.includeInStatement') }}
        </label>
        <div class="space-y-2">
          <label
            v-for="option in includeOptions"
            :key="option.value"
            class="flex items-center gap-3 p-3 rounded-lg cursor-pointer transition-all border-2"
            :class="
              selectedIncludes.includes(option.value)
                ? 'border-primary-500 bg-primary-50'
                : 'border-gray-200 bg-gray-50 hover:bg-gray-100'
            "
          >
            <input
              v-model="selectedIncludes"
              type="checkbox"
              :value="option.value"
              class="sr-only"
            />
            <div
              class="flex items-center justify-center w-5 h-5 rounded border-2 shrink-0 transition-colors"
              :class="
                selectedIncludes.includes(option.value)
                  ? 'bg-primary-600 border-primary-600'
                  : 'border-gray-300 bg-white'
              "
            >
              <svg v-if="selectedIncludes.includes(option.value)" class="w-3 h-3 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="3" d="M5 13l4 4L19 7" />
              </svg>
            </div>
            <span class="text-sm text-gray-900">{{ option.label }}</span>
          </label>
        </div>
      </div>

      <!-- Preview Section -->
      <div v-if="showPreview" class="border-2 border-dashed border-gray-300 rounded-lg p-8 bg-gray-50">
        <div class="text-center">
          <svg class="w-16 h-16 mx-auto text-gray-400 mb-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" />
          </svg>
          <p class="text-sm font-medium text-gray-900 mb-2">
            {{ t('owner.financial.previewStatement') }}
          </p>
          <button
            @click="generatePreview"
            :disabled="generating"
            class="px-4 py-2 text-sm font-medium text-primary-700 hover:text-primary-900 hover:underline disabled:opacity-50"
          >
            {{ t('owner.financial.generatePreview') }}
          </button>
        </div>
      </div>

      <!-- Generation Progress -->
      <div v-if="generating" class="p-6 bg-blue-50 rounded-lg">
        <div class="flex items-center gap-3">
          <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
          <div class="flex-1">
            <p class="text-sm font-medium text-gray-900">
              {{ t('owner.financial.generatingStatements') }}
            </p>
            <div class="mt-2 bg-gray-200 rounded-full h-2 overflow-hidden">
              <div
                class="bg-primary-600 h-full transition-all duration-300"
                :style="{ width: `${progress}%` }"
              ></div>
            </div>
            <p class="text-xs text-gray-600 mt-1">
              {{ generated }} / {{ total }} {{ t('owner.financial.completed') }}
            </p>
          </div>
        </div>
      </div>

      <!-- Error Message -->
      <div v-if="errorMessage" class="p-4 bg-red-50 border border-red-200 rounded-lg">
        <div class="flex items-center gap-3">
          <svg class="w-6 h-6 text-red-600" fill="currentColor" viewBox="0 0 20 20">
            <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd" />
          </svg>
          <div class="flex-1">
            <p class="text-sm font-medium text-red-900">
              {{ t('common.error') }}
            </p>
            <p class="text-xs text-red-700 mt-1">
              {{ errorMessage }}
            </p>
          </div>
          <button
            @click="errorMessage = ''"
            class="p-1 text-red-600 hover:text-red-800 transition-colors"
          >
            <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>
      </div>

      <!-- Success Message -->
      <div v-if="completed" class="p-4 bg-green-50 border border-green-200 rounded-lg">
        <div class="flex items-center gap-3">
          <svg class="w-6 h-6 text-green-600" fill="currentColor" viewBox="0 0 20 20">
            <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
          </svg>
          <div class="flex-1">
            <p class="text-sm font-medium text-green-900">
              {{ t('owner.financial.statementsGenerated') }}
            </p>
            <p class="text-xs text-green-700 mt-1">
              {{ generatedFiles.length }} {{ t('owner.financial.filesGenerated') }}
            </p>
          </div>
          <button
            @click="downloadAll"
            class="px-4 py-2 bg-green-600 text-white text-sm font-medium rounded-md hover:bg-green-700 transition-colors"
          >
            {{ t('owner.financial.downloadAll') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Footer Actions -->
    <div class="px-6 py-4 bg-gray-50 border-t border-gray-200 flex items-center justify-between">
      <button
        @click="reset"
        class="px-4 py-2 text-gray-700 hover:text-gray-900 font-medium"
      >
        {{ t('common.cancel') }}
      </button>

      <button
        @click="generateStatements"
        :disabled="!canGenerate || generating"
        class="px-6 py-2 bg-primary-600 text-white rounded-md hover:bg-primary-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors font-medium"
      >
        {{ generating ? t('owner.financial.generating') : t('owner.financial.generateStatement') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { ownerFinancialService } from '@/services/ownerFinancialService'
import type { MonthlyStatement } from '@/types/ownerFinancial'
import { getDefaultCurrency } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'

// Props
const props = defineProps<{
  mode?: 'single' | 'bulk'
  ownerId?: string
  selectedOwnerIds?: string[]
  showCloseButton?: boolean
  showPreview?: boolean
}>()

// Emits
const emit = defineEmits<{
  close: []
  complete: [files: GeneratedFile[]]
  success: []
  error: [message: string]
}>()

// Types
interface GeneratedFile {
  id: string
  ownerId: string
  ownerName: string
  format: string
  url: string
  size: number
}

// Composables
const { t } = useI18n()

// Error state
const errorMessage = ref<string>('')

// State
const selectedPeriod = ref<string>('current-month')
const customStartDate = ref<string>('')
const customEndDate = ref<string>('')
const selectedFormat = ref<string>('pdf')
const selectedDelivery = ref<string[]>(['download'])
const selectedIncludes = ref<string[]>(['payment-history', 'expense-breakdown', 'property-details'])
const generating = ref(false)
const generated = ref(0)
const completed = ref(false)
const generatedFiles = ref<GeneratedFile[]>([])

// Computed
const mode = computed(() => props.mode || 'single')

const total = computed(() => {
  if (mode.value === 'bulk') {
    return props.selectedOwnerIds?.length || 0
  }
  return 1
})

const progress = computed(() => {
  if (total.value === 0) return 0
  return Math.round((generated.value / total.value) * 100)
})

const canGenerate = computed(() => {
  if (selectedPeriod.value === 'custom') {
    return customStartDate.value && customEndDate.value
  }
  return selectedDelivery.value.length > 0
})

const periodOptions = computed(() => {
  const now = new Date()
  return [
  {
    value: 'current-month',
    label: t('common.periods.currentMonth'),
    description: formatCalendarDate(new Date(Date.UTC(now.getFullYear(), now.getMonth(), 1)), { format: { month: 'long', year: 'numeric' } })
  },
  {
    value: 'last-month',
    label: t('common.periods.lastMonth'),
    description: formatCalendarDate(new Date(Date.UTC(now.getFullYear(), now.getMonth() - 1, 1)), { format: { month: 'long', year: 'numeric' } })
  },
  {
    value: 'last-3-months',
    label: t('common.periods.last3Months'),
    description: t('owner.financial.quarterlyStatement')
  },
  {
    value: 'custom',
    label: t('owner.financial.customPeriod'),
    description: t('owner.financial.selectDateRange')
  }
  ]
})

const formatOptions = computed(() => [
  {
    value: 'pdf',
    label: 'PDF',
    icon: 'M7 21h10a2 2 0 002-2V9.414a1 1 0 00-.293-.707l-5.414-5.414A1 1 0 0012.586 3H7a2 2 0 00-2 2v14a2 2 0 002 2z'
  },
  {
    value: 'excel',
    label: 'Excel',
    icon: 'M3 7v10a2 2 0 002 2h14a2 2 0 002-2V9a2 2 0 00-2-2h-6l-2-2H5a2 2 0 00-2 2z'
  },
  {
    value: 'csv',
    label: 'CSV',
    icon: 'M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z'
  }
])

const deliveryMethods = computed(() => [
  {
    value: 'download',
    label: t('owner.financial.downloadDirectly'),
    description: t('owner.financial.downloadDesc'),
    icon: 'M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-4l-4 4m0 0l-4-4m4 4V4'
  },
  {
    value: 'email',
    label: t('owner.financial.sendByEmail'),
    description: t('owner.financial.emailDesc'),
    icon: 'M3 8l7.89 5.26a2 2 0 002.22 0L21 8M5 19h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z'
  },
  {
    value: 'whatsapp',
    label: t('owner.financial.sendByWhatsApp'),
    description: t('owner.financial.whatsappDesc'),
    icon: 'M8 10h.01M12 10h.01M16 10h.01M9 16H5a2 2 0 01-2-2V6a2 2 0 012-2h14a2 2 0 012 2v8a2 2 0 01-2 2h-5l-5 5v-5z'
  }
])

const includeOptions = computed(() => [
  { value: 'payment-history', label: t('owner.financial.paymentHistory') },
  { value: 'expense-breakdown', label: t('owner.financial.expenseBreakdown') },
  { value: 'property-details', label: t('owner.financial.propertyDetails') },
  { value: 'commission-calculation', label: t('owner.financial.commissionCalculation') },
  { value: 'tax-summary', label: t('owner.financial.taxSummary') }
])

// Helper Methods
function getPeriodDates(): { start: string; end: string; type: 'monthly' | 'quarterly' | 'annual' } {
  const now = new Date()
  let start: Date
  let end: Date
  let type: 'monthly' | 'quarterly' | 'annual' = 'monthly'

  switch (selectedPeriod.value) {
    case 'current-month':
      start = new Date(now.getFullYear(), now.getMonth(), 1)
      end = new Date(now.getFullYear(), now.getMonth() + 1, 0, 23, 59, 59)
      type = 'monthly'
      break
    case 'last-month':
      start = new Date(now.getFullYear(), now.getMonth() - 1, 1)
      end = new Date(now.getFullYear(), now.getMonth(), 0, 23, 59, 59)
      type = 'monthly'
      break
    case 'last-3-months':
      start = new Date(now.getFullYear(), now.getMonth() - 3, 1)
      end = new Date(now.getFullYear(), now.getMonth() + 1, 0, 23, 59, 59)
      type = 'quarterly'
      break
    case 'custom':
      if (!customStartDate.value || !customEndDate.value) {
        throw new Error('Custom dates required')
      }
      start = new Date(customStartDate.value)
      end = new Date(customEndDate.value)
      // Determine type based on date range
      const monthsDiff = (end.getFullYear() - start.getFullYear()) * 12 + (end.getMonth() - start.getMonth())
      type = monthsDiff > 3 ? 'annual' : monthsDiff > 1 ? 'quarterly' : 'monthly'
      break
    default:
      start = new Date(now.getFullYear(), now.getMonth(), 1)
      end = new Date(now.getFullYear(), now.getMonth() + 1, 0, 23, 59, 59)
  }

  return {
    start: start.toISOString(),
    end: end.toISOString(),
    type
  }
}

// Methods
function reset(): void {
  selectedPeriod.value = 'current-month'
  customStartDate.value = ''
  customEndDate.value = ''
  selectedFormat.value = 'pdf'
  selectedDelivery.value = ['download']
  selectedIncludes.value = ['payment-history', 'expense-breakdown', 'property-details']
  generating.value = false
  generated.value = 0
  completed.value = false
  generatedFiles.value = []
  errorMessage.value = ''
  emit('close')
}

async function generatePreview(): Promise<void> {
  if (!props.ownerId) {
    errorMessage.value = t('owner.financial.ownerIdRequired')
    return
  }

  try {
    const { start, end, type } = getPeriodDates()

    const statement = await ownerFinancialService.generateStatement(props.ownerId, {
      period_start: start,
      period_end: end,
      statement_type: type,
      currency: getDefaultCurrency()
    })

    console.log('Statement preview generated:', statement)
    // TODO: Display preview in a modal or panel
  } catch (error: any) {
    errorMessage.value = error.message || t('owner.financial.previewFailed')
    emit('error', errorMessage.value)
  }
}

async function generateStatements(): Promise<void> {
  generating.value = true
  generated.value = 0
  generatedFiles.value = []
  errorMessage.value = ''

  try {
    const { start, end, type } = getPeriodDates()
    const ownerIds = mode.value === 'bulk' ? (props.selectedOwnerIds || []) : [props.ownerId || '']

    // Filter out empty owner IDs
    const validOwnerIds = ownerIds.filter(id => id)

    if (validOwnerIds.length === 0) {
      throw new Error(t('owner.financial.noOwnersSelected'))
    }

    // Generate statements for each owner
    for (const ownerId of validOwnerIds) {
      try {
        const statement = await ownerFinancialService.generateStatement(ownerId, {
          period_start: start,
          period_end: end,
          statement_type: type,
          currency: getDefaultCurrency()
        })

        // Send statement if delivery methods include email or whatsapp
        if (selectedDelivery.value.includes('email') || selectedDelivery.value.includes('whatsapp')) {
          const deliveryMethod = selectedDelivery.value.includes('email') ? 'email' :
                                 selectedDelivery.value.includes('whatsapp') ? 'whatsapp' : 'email'

          await ownerFinancialService.sendStatement(ownerId, statement.id, {
            delivery_method: deliveryMethod as 'email' | 'whatsapp' | 'sms',
            format: selectedFormat.value === 'pdf' ? 'pdf' : 'html'
          })
        }

        // Add to generated files for download
        generatedFiles.value.push({
          id: statement.id,
          ownerId: statement.owner_id || ownerId,
          ownerName: statement.owner_name || `Owner ${generated.value + 1}`,
          format: selectedFormat.value,
          url: statement.pdf_url || '',
          size: 0 // Size not available from backend
        })

        generated.value++
      } catch (error: any) {
        console.error(`Failed to generate statement for owner ${ownerId}:`, error)
        // Continue with next owner
      }
    }

    generating.value = false
    completed.value = generatedFiles.value.length > 0

    if (completed.value) {
      emit('complete', generatedFiles.value)
      emit('success')
    } else {
      throw new Error(t('owner.financial.noStatementsGenerated'))
    }
  } catch (error: any) {
    generating.value = false
    errorMessage.value = error.message || t('owner.financial.generationFailed')
    emit('error', errorMessage.value)
  }
}

async function downloadAll(): Promise<void> {
  for (const file of generatedFiles.value) {
    try {
      if (file.url) {
        // Use pre-signed URL if available
        const link = document.createElement('a')
        link.href = file.url
        link.download = `statement-${file.ownerName}-${file.id}.${file.format}`
        link.target = '_blank'
        document.body.appendChild(link)
        link.click()
        document.body.removeChild(link)
      } else {
        // Fall back to downloading via API
        const blob = await ownerFinancialService.downloadStatement(file.ownerId, file.id, file.format)
        const url = window.URL.createObjectURL(blob)
        const link = document.createElement('a')
        link.href = url
        link.download = `statement-${file.ownerName}-${file.id}.${file.format}`
        document.body.appendChild(link)
        link.click()
        document.body.removeChild(link)
        window.URL.revokeObjectURL(url)
      }

      // Small delay between downloads to prevent browser blocking
      await new Promise(resolve => setTimeout(resolve, 100))
    } catch (error) {
      console.error(`Failed to download file for ${file.ownerName}:`, error)
    }
  }
}
</script>
