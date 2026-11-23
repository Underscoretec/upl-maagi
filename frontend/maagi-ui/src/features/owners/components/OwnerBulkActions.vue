<template>
  <transition
    enter-active-class="transition ease-out duration-200"
    enter-from-class="opacity-0 translate-y-4"
    enter-to-class="opacity-100 translate-y-0"
    leave-active-class="transition ease-in duration-150"
    leave-from-class="opacity-100 translate-y-0"
    leave-to-class="opacity-0 translate-y-4"
  >
    <div
      v-if="selectedCount > 0"
      class="fixed bottom-6 left-1/2 transform -translate-x-1/2 z-50"
    >
      <div class="bg-gray-900 text-white rounded-lg shadow-2xl border border-gray-700 px-6 py-4 min-w-[600px]">
        <div class="flex items-center justify-between gap-6">
          <!-- Selection Info -->
          <div class="flex items-center gap-4">
            <div class="flex items-center gap-2">
              <div class="w-10 h-10 bg-primary-600 rounded-full flex items-center justify-center">
                <svg class="w-6 h-6" fill="currentColor" viewBox="0 0 20 20">
                  <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                </svg>
              </div>
              <div>
                <p class="font-semibold text-white">
                  {{ t('owner.bulk.selected', { count: selectedCount }) }}
                </p>
                <p class="text-xs text-gray-400">
                  {{ formatCurrency(totalAmount) }} {{ t('owner.financial.totalAmount').toLowerCase() }}
                </p>
              </div>
            </div>
          </div>

          <!-- Action Buttons -->
          <div class="flex items-center gap-2">
            <!-- Financial Actions Dropdown -->
            <div class="relative" ref="financialMenuRef">
              <button
                @click="toggleFinancialMenu"
                class="px-4 py-2 bg-green-600 hover:bg-green-700 text-white rounded-md font-medium transition-colors flex items-center gap-2"
              >
                <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8c-1.657 0-3 .895-3 2s1.343 2 3 2 3 .895 3 2-1.343 2-3 2m0-8c1.11 0 2.08.402 2.599 1M12 8V7m0 1v8m0 0v1m0-1c-1.11 0-2.08-.402-2.599-1M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                </svg>
                {{ t('owner.financial.title') }}
                <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
                </svg>
              </button>

              <!-- Financial Menu Dropdown -->
              <transition
                enter-active-class="transition ease-out duration-100"
                enter-from-class="opacity-0 scale-95"
                enter-to-class="opacity-100 scale-100"
                leave-active-class="transition ease-in duration-75"
                leave-from-class="opacity-100 scale-100"
                leave-to-class="opacity-0 scale-95"
              >
                <div
                  v-if="showFinancialMenu"
                  class="absolute bottom-full mb-2 right-0 w-64 bg-white rounded-lg shadow-xl border border-gray-200 py-2"
                >
                  <button
                    @click="handleAction('generateStatements')"
                    class="w-full px-4 py-2 text-left text-gray-900 hover:bg-gray-100 transition-colors flex items-center gap-3"
                  >
                    <svg class="w-5 h-5 text-gray-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
                    </svg>
                    <div>
                      <p class="font-medium">{{ t('owner.bulk.generateStatements') }}</p>
                      <p class="text-xs text-gray-600">{{ t('owner.financial.bulkStatementDesc') }}</p>
                    </div>
                  </button>

                  <button
                    @click="handleAction('processPayments')"
                    class="w-full px-4 py-2 text-left text-gray-900 hover:bg-gray-100 transition-colors flex items-center gap-3"
                  >
                    <svg class="w-5 h-5 text-gray-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 9V7a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2m2 4h10a2 2 0 002-2v-6a2 2 0 00-2-2H9a2 2 0 00-2 2v6a2 2 0 002 2zm7-5a2 2 0 11-4 0 2 2 0 014 0z" />
                    </svg>
                    <div>
                      <p class="font-medium">{{ t('owner.bulk.processPayments') }}</p>
                      <p class="text-xs text-gray-600">{{ t('owner.financial.bulkPaymentDesc') }}</p>
                    </div>
                  </button>

                  <button
                    @click="handleAction('updateCommission')"
                    class="w-full px-4 py-2 text-left text-gray-900 hover:bg-gray-100 transition-colors flex items-center gap-3"
                  >
                    <svg class="w-5 h-5 text-gray-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 7h6m0 10v-3m-3 3h.01M9 17h.01M9 14h.01M12 14h.01M15 11h.01M12 11h.01M9 11h.01M7 21h10a2 2 0 002-2V5a2 2 0 00-2-2H7a2 2 0 00-2 2v14a2 2 0 002 2z" />
                    </svg>
                    <div>
                      <p class="font-medium">{{ t('owner.bulk.updateCommission') }}</p>
                      <p class="text-xs text-gray-600">{{ t('owner.financial.bulkCommissionDesc') }}</p>
                    </div>
                  </button>

                  <div class="border-t border-gray-200 my-2"></div>

                  <button
                    @click="handleAction('createTransferOrders')"
                    class="w-full px-4 py-2 text-left text-gray-900 hover:bg-gray-100 transition-colors flex items-center gap-3"
                  >
                    <svg class="w-5 h-5 text-gray-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7h12m0 0l-4-4m4 4l-4 4m0 6H4m0 0l4 4m-4-4l4-4" />
                    </svg>
                    <div>
                      <p class="font-medium">{{ t('owner.financial.createTransferOrder') }}</p>
                      <p class="text-xs text-gray-600">{{ t('owner.financial.bulkTransferDesc') }}</p>
                    </div>
                  </button>
                </div>
              </transition>
            </div>

            <!-- Communication Actions Dropdown -->
            <div class="relative" ref="commMenuRef">
              <button
                @click="toggleCommMenu"
                class="px-4 py-2 bg-blue-600 hover:bg-blue-700 text-white rounded-md font-medium transition-colors flex items-center gap-2"
              >
                <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 10h.01M12 10h.01M16 10h.01M9 16H5a2 2 0 01-2-2V6a2 2 0 012-2h14a2 2 0 012 2v8a2 2 0 01-2 2h-5l-5 5v-5z" />
                </svg>
                {{ t('owner.bulk.communication') }}
                <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
                </svg>
              </button>

              <!-- Communication Menu Dropdown -->
              <transition
                enter-active-class="transition ease-out duration-100"
                enter-from-class="opacity-0 scale-95"
                enter-to-class="opacity-100 scale-100"
                leave-active-class="transition ease-in duration-75"
                leave-from-class="opacity-100 scale-100"
                leave-to-class="opacity-0 scale-95"
              >
                <div
                  v-if="showCommMenu"
                  class="absolute bottom-full mb-2 right-0 w-64 bg-white rounded-lg shadow-xl border border-gray-200 py-2"
                >
                  <button
                    @click="handleAction('sendEmail')"
                    class="w-full px-4 py-2 text-left text-gray-900 hover:bg-gray-100 transition-colors flex items-center gap-3"
                  >
                    <svg class="w-5 h-5 text-gray-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 8l7.89 5.26a2 2 0 002.22 0L21 8M5 19h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z" />
                    </svg>
                    <div>
                      <p class="font-medium">{{ t('owner.bulk.sendEmail') }}</p>
                      <p class="text-xs text-gray-600">{{ t('owner.bulk.sendEmailDesc') }}</p>
                    </div>
                  </button>

                  <button
                    @click="handleAction('sendSMS')"
                    class="w-full px-4 py-2 text-left text-gray-900 hover:bg-gray-100 transition-colors flex items-center gap-3"
                  >
                    <svg class="w-5 h-5 text-gray-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M7 8h10M7 12h4m1 8l-4-4H5a2 2 0 01-2-2V6a2 2 0 012-2h14a2 2 0 012 2v8a2 2 0 01-2 2h-3l-4 4z" />
                    </svg>
                    <div>
                      <p class="font-medium">{{ t('owner.bulk.sendSMS') }}</p>
                      <p class="text-xs text-gray-600">{{ t('owner.bulk.sendSMSDesc') }}</p>
                    </div>
                  </button>

                  <button
                    @click="handleAction('sendWhatsApp')"
                    class="w-full px-4 py-2 text-left text-gray-900 hover:bg-gray-100 transition-colors flex items-center gap-3"
                  >
                    <svg class="w-5 h-5 text-gray-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 12h.01M12 12h.01M16 12h.01M21 12c0 4.418-4.03 8-9 8a9.863 9.863 0 01-4.255-.949L3 20l1.395-3.72C3.512 15.042 3 13.574 3 12c0-4.418 4.03-8 9-8s9 3.582 9 8z" />
                    </svg>
                    <div>
                      <p class="font-medium">{{ t('owner.bulk.sendWhatsApp') }}</p>
                      <p class="text-xs text-gray-600">{{ t('owner.bulk.sendWhatsAppDesc') }}</p>
                    </div>
                  </button>

                  <div class="border-t border-gray-200 my-2"></div>

                  <button
                    @click="handleAction('requestDocuments')"
                    class="w-full px-4 py-2 text-left text-gray-900 hover:bg-gray-100 transition-colors flex items-center gap-3"
                  >
                    <svg class="w-5 h-5 text-gray-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M7 21h10a2 2 0 002-2V9.414a1 1 0 00-.293-.707l-5.414-5.414A1 1 0 0012.586 3H7a2 2 0 00-2 2v14a2 2 0 002 2z" />
                    </svg>
                    <div>
                      <p class="font-medium">{{ t('owner.bulk.requestDocuments') }}</p>
                      <p class="text-xs text-gray-600">{{ t('owner.bulk.requestDocumentsDesc') }}</p>
                    </div>
                  </button>
                </div>
              </transition>
            </div>

            <!-- Export Button -->
            <button
              @click="handleAction('export')"
              class="px-4 py-2 bg-gray-700 hover:bg-gray-600 text-white rounded-md font-medium transition-colors flex items-center gap-2"
            >
              <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-4l-4 4m0 0l-4-4m4 4V4" />
              </svg>
              {{ t('owner.bulk.export') }}
            </button>

            <!-- Clear Selection -->
            <button
              @click="$emit('clear-selection')"
              class="p-2 hover:bg-gray-700 rounded-md transition-colors"
              :title="t('owner.bulk.clearSelection')"
            >
              <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
              </svg>
            </button>
          </div>
        </div>
      </div>
    </div>
  </transition>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { getDefaultCurrency } from '@/utils/currency'

// Props
const props = defineProps<{
  selectedOwnerIds: string[]
  selectedOwners?: Array<{
    id: string
    name: string
    netPayment?: number
  }>
}>()

// Emits
const emit = defineEmits<{
  'clear-selection': []
  'bulk-action': [action: string, ownerIds: string[]]
}>()

// Composables
const { t } = useI18n()

// Refs
const financialMenuRef = ref<HTMLElement | null>(null)
const commMenuRef = ref<HTMLElement | null>(null)

// State
const showFinancialMenu = ref(false)
const showCommMenu = ref(false)

// Computed
const selectedCount = computed(() => props.selectedOwnerIds.length)

const totalAmount = computed(() => {
  if (!props.selectedOwners) return 0
  return props.selectedOwners.reduce((sum, owner) => sum + (owner.netPayment || 0), 0)
})

// Methods
function formatCurrency(amount: number): string {
  return new Intl.NumberFormat('fr-FR', {
    style: 'currency',
    currency: getDefaultCurrency(),
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(amount)
}

function toggleFinancialMenu(): void {
  showFinancialMenu.value = !showFinancialMenu.value
  showCommMenu.value = false
}

function toggleCommMenu(): void {
  showCommMenu.value = !showCommMenu.value
  showFinancialMenu.value = false
}

function handleAction(action: string): void {
  emit('bulk-action', action, props.selectedOwnerIds)
  showFinancialMenu.value = false
  showCommMenu.value = false
}

function handleClickOutside(event: MouseEvent): void {
  if (financialMenuRef.value && !financialMenuRef.value.contains(event.target as Node)) {
    showFinancialMenu.value = false
  }
  if (commMenuRef.value && !commMenuRef.value.contains(event.target as Node)) {
    showCommMenu.value = false
  }
}

// Lifecycle
onMounted(() => {
  document.addEventListener('click', handleClickOutside)
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>
