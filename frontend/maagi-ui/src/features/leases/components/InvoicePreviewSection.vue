<template>
  <div class="my-4 rounded-lg border border-gray-200 bg-white shadow-sm">
    <!-- Header -->
    <div class="flex items-center justify-between px-4 py-3 border-b border-gray-200">
      <div class="flex items-center gap-3">
        <button
          @click="emit('close')"
          class="p-1 rounded hover:bg-gray-100 text-gray-500"
          :aria-label="t('leases.invoice.cancel')"
        >
          <ChevronUpIcon class="h-5 w-5" />
        </button>
        <h3 class="text-sm font-semibold text-gray-900">{{ t('leases.invoice.previewTitle') }}</h3>
      </div>
      <div class="flex items-center gap-2">
        <label class="text-xs font-medium text-gray-600">{{ t('leases.invoice.billingMonth') }}</label>
        <input
          v-model="selectedMonth"
          type="month"
          lang="fr-FR"
          class="rounded-md border-gray-300 shadow-sm text-sm focus:border-primary-500 focus:ring-primary-500 py-1"
        />
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="p-6">
      <p class="text-sm text-gray-500 text-center mb-4">{{ t('leases.invoice.loadingPreview') }}</p>
      <!-- Skeleton rows -->
      <div class="space-y-3">
        <div v-for="i in 3" :key="i" class="flex gap-4 animate-pulse">
          <div class="h-4 bg-gray-200 rounded flex-1"></div>
          <div class="h-4 bg-gray-200 rounded w-24"></div>
          <div class="h-4 bg-gray-200 rounded w-16"></div>
        </div>
      </div>
    </div>

    <!-- Error State -->
    <div v-else-if="loadError" class="p-6 text-center">
      <ExclamationTriangleIcon class="h-8 w-8 text-red-400 mx-auto mb-2" />
      <p class="text-sm text-gray-600 mb-3">{{ t('leases.invoice.errorLoading') }}</p>
      <button @click="loadPreview" class="text-sm text-primary-600 hover:text-primary-700 font-medium">
        {{ t('common.retry') }}
      </button>
    </div>

    <!-- Content -->
    <div v-else-if="preview" class="p-4">
      <!-- Line Items Table -->
      <div class="overflow-x-auto rounded-md border border-gray-200">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-4 py-2 text-left text-xs font-medium text-gray-500 uppercase tracking-wider w-1/2">
                {{ t('leases.invoice.description') }}
              </th>
              <th class="px-4 py-2 text-right text-xs font-medium text-gray-500 uppercase tracking-wider w-1/3">
                {{ t('leases.invoice.amount') }}
              </th>
              <th class="px-4 py-2 text-right text-xs font-medium text-gray-500 uppercase tracking-wider w-1/6">
                {{ t('leases.invoice.actions') }}
              </th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-100">
            <!-- Existing line items -->
            <tr
              v-for="(item, index) in editableItems"
              :key="index"
              :class="[
                item.category === 'arrears' ? 'bg-amber-50' : '',
                item.removed ? 'opacity-40' : ''
              ]"
            >
              <!-- Description -->
              <td class="px-4 py-2 text-sm">
                <div class="flex items-center gap-2">
                  <span
                    v-if="item.category === 'arrears'"
                    class="inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium bg-amber-100 text-amber-800"
                  >
                    {{ t('leases.invoice.arrears') }}
                  </span>
                  <span class="text-gray-900">{{ item.description }}</span>
                </div>
              </td>

              <!-- Amount -->
              <td class="px-4 py-2 text-right text-sm">
                <!-- Read-only categories: arrears, maintenance -->
                <span
                  v-if="item.category === 'arrears' || item.category === 'maintenance'"
                  class="text-gray-700 font-medium"
                >
                  {{ formatAmount(item.editedAmount, props.currency) }}
                </span>
                <!-- Editable categories: rent, fee, penalty -->
                <div v-else class="flex flex-col items-end gap-0.5">
                  <span
                    v-if="item.editedAmount !== item.originalAmount"
                    class="text-xs text-gray-400 line-through"
                  >
                    {{ formatAmount(item.originalAmount, props.currency) }}
                  </span>
                  <input
                    v-model.number="item.editedAmount"
                    type="number"
                    min="0"
                    class="w-28 text-right rounded border-gray-300 shadow-sm text-sm focus:border-primary-500 focus:ring-primary-500 py-0.5 px-2"
                    :disabled="item.removed"
                  />
                </div>
              </td>

              <!-- Actions -->
              <td class="px-4 py-2 text-right text-sm">
                <!-- Removable: fee, penalty -->
                <button
                  v-if="(item.category === 'fee' || item.category === 'penalty') && !item.removed"
                  @click="item.removed = true"
                  class="p-1 rounded text-gray-400 hover:text-red-600 hover:bg-red-50"
                  :aria-label="t('leases.invoice.removeLine')"
                >
                  <TrashIcon class="h-4 w-4" />
                </button>
                <!-- Undo removal -->
                <button
                  v-else-if="item.removed"
                  @click="item.removed = false"
                  class="text-xs text-primary-600 hover:text-primary-700"
                >
                  {{ t('leases.invoice.waive') }}
                </button>
              </td>
            </tr>

            <!-- Custom lines -->
            <tr v-for="(custom, idx) in customLines" :key="`custom-${idx}`">
              <td class="px-4 py-2">
                <input
                  v-model="custom.description"
                  type="text"
                  :placeholder="t('leases.invoice.customLine')"
                  class="w-full rounded border-gray-300 shadow-sm text-sm focus:border-primary-500 focus:ring-primary-500 py-0.5 px-2"
                />
              </td>
              <td class="px-4 py-2 text-right">
                <input
                  v-model.number="custom.amount"
                  type="number"
                  min="0"
                  class="w-28 text-right rounded border-gray-300 shadow-sm text-sm focus:border-primary-500 focus:ring-primary-500 py-0.5 px-2"
                />
              </td>
              <td class="px-4 py-2 text-right">
                <button
                  @click="removeCustomLine(idx)"
                  class="p-1 rounded text-gray-400 hover:text-red-600 hover:bg-red-50"
                  :aria-label="t('leases.invoice.removeLine')"
                >
                  <TrashIcon class="h-4 w-4" />
                </button>
              </td>
            </tr>

            <!-- Empty state -->
            <tr v-if="!editableItems.length && !customLines.length">
              <td colspan="3" class="px-4 py-6 text-center text-sm text-gray-400">
                {{ t('leases.invoice.noItems') }}
              </td>
            </tr>
          </tbody>

          <!-- Total row -->
          <tfoot class="bg-gray-50 border-t-2 border-gray-200">
            <tr>
              <td class="px-4 py-2 text-sm font-semibold text-gray-900">{{ t('leases.invoice.total') }}</td>
              <td class="px-4 py-2 text-right text-sm font-bold text-gray-900">
                {{ formatAmount(computedTotal, props.currency) }}
              </td>
              <td></td>
            </tr>
          </tfoot>
        </table>
      </div>

      <!-- Add custom line button -->
      <button
        @click="addCustomLine"
        class="mt-3 flex items-center gap-1.5 text-sm text-primary-600 hover:text-primary-700 font-medium"
      >
        <PlusIcon class="h-4 w-4" />
        {{ t('leases.invoice.addLine') }}
      </button>

      <!-- Notes -->
      <div class="mt-4">
        <label class="block text-xs font-medium text-gray-600 mb-1">{{ t('leases.invoice.notes') }}</label>
        <textarea
          v-model="notes"
          rows="2"
          :placeholder="t('leases.invoice.notesPlaceholder')"
          class="w-full rounded-md border-gray-300 shadow-sm text-sm focus:border-primary-500 focus:ring-primary-500 resize-none"
        />
      </div>

      <!-- Action Buttons -->
      <div class="mt-4 flex items-center justify-end gap-2">
        <button
          @click="emit('close')"
          class="btn-secondary text-sm"
        >
          {{ t('leases.invoice.cancel') }}
        </button>
        <button
          @click="handleGenerate"
          class="btn-primary text-sm flex items-center gap-2 bg-green-600 hover:bg-green-700 focus:ring-green-500"
        >
          <DocumentTextIcon class="h-4 w-4" />
          {{ t('leases.invoice.generatePdf') }}
        </button>
      </div>
    </div>

    <!-- No data yet (before first load) -->
    <div v-else class="p-6 text-center text-sm text-gray-400">
      {{ t('leases.invoice.noItems') }}
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ChevronUpIcon,
  ExclamationTriangleIcon,
  TrashIcon,
  PlusIcon,
  DocumentTextIcon
} from '@heroicons/vue/24/outline'
import { leaseApi } from '@/services/leaseApi'
import type { LeaseMonthlyInvoicePreview } from '@/types/lease'

// ---------------------------------------------------------------------------
// Props & Emits
// ---------------------------------------------------------------------------

interface Props {
  leaseId: string
  currency?: string
}

const props = withDefaults(defineProps<Props>(), {
  currency: 'XOF'
})

const emit = defineEmits<{
  'invoice-created': []
  'close': []
}>()

// ---------------------------------------------------------------------------
// i18n
// ---------------------------------------------------------------------------

const { t } = useI18n()

// ---------------------------------------------------------------------------
// State
// ---------------------------------------------------------------------------

// Default to current month in YYYY-MM format
const now = new Date()
const selectedMonth = ref(
  `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}`
)

const isLoading = ref(false)
const loadError = ref(false)
const preview = ref<LeaseMonthlyInvoicePreview | null>(null)
const notes = ref('')

// ---------------------------------------------------------------------------
// Editable line items (derived from preview, mutated by user)
// ---------------------------------------------------------------------------

interface EditableItem {
  description: string
  originalAmount: number
  editedAmount: number
  category: string
  removed: boolean
}

interface CustomLine {
  description: string
  amount: number
}

const editableItems = ref<EditableItem[]>([])
const customLines = ref<CustomLine[]>([])

// ---------------------------------------------------------------------------
// Computed total
// ---------------------------------------------------------------------------

const computedTotal = computed(() => {
  const itemsTotal = editableItems.value
    .filter((i) => !i.removed)
    .reduce((sum, i) => sum + (i.editedAmount || 0), 0)
  const customTotal = customLines.value.reduce((sum, c) => sum + (c.amount || 0), 0)
  return itemsTotal + customTotal
})

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

function formatAmount(amount: number, currency: string = 'XOF'): string {
  return new Intl.NumberFormat('fr-FR', {
    style: 'currency',
    currency,
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(amount)
}

function buildEditableItems(data: LeaseMonthlyInvoicePreview): EditableItem[] {
  return data.items.map((item) => ({
    description: item.description,
    originalAmount: item.unit_price.amount * item.quantity,
    editedAmount: item.unit_price.amount * item.quantity,
    category: item.category ?? 'fee',
    removed: false
  }))
}

// ---------------------------------------------------------------------------
// API
// ---------------------------------------------------------------------------

async function loadPreview() {
  isLoading.value = true
  loadError.value = false
  try {
    const data = await leaseApi.getLeaseInvoicePreview(
      props.leaseId,
      selectedMonth.value
    )
    preview.value = data
    editableItems.value = buildEditableItems(data)
    customLines.value = []
  } catch {
    loadError.value = true
    preview.value = null
  } finally {
    isLoading.value = false
  }
}

// ---------------------------------------------------------------------------
// Custom line management
// ---------------------------------------------------------------------------

function addCustomLine() {
  customLines.value.push({ description: '', amount: 0 })
}

function removeCustomLine(index: number) {
  customLines.value.splice(index, 1)
}

// ---------------------------------------------------------------------------
// Generate handler
// ---------------------------------------------------------------------------

function handleGenerate() {
  emit('invoice-created')
}

// ---------------------------------------------------------------------------
// Watchers & lifecycle
// ---------------------------------------------------------------------------

watch(selectedMonth, () => {
  loadPreview()
})

onMounted(() => {
  loadPreview()
})
</script>
