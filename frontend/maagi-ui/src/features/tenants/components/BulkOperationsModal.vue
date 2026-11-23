<template>
  <teleport to="body">
    <div
      v-if="show"
      class="fixed inset-0 z-50 overflow-y-auto"
      aria-labelledby="modal-title"
      role="dialog"
      aria-modal="true"
      data-testid="bulk-operations-modal"
    >
      <!-- Background overlay -->
      <div
        class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity"
        @click="$emit('close')"
        data-testid="modal-overlay"
      />

      <!-- Modal dialog -->
      <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
        <div class="relative transform overflow-hidden rounded-lg bg-white px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-2xl sm:p-6">
          <!-- Header -->
          <div class="flex items-center justify-between mb-6">
            <div class="flex items-center">
              <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-blue-100 sm:mx-0 sm:h-10 sm:w-10">
                <CogIcon class="h-6 w-6 text-blue-600" />
              </div>
              <div class="ml-4">
                <h3 class="text-lg font-medium leading-6 text-gray-900" id="modal-title">
                  {{ $t('tenant.bulkOperations.title') }}
                </h3>
                <p class="text-sm text-gray-500">
                  {{ $t('tenant.bulkOperations.subtitle', { count: selectedCount }) }}
                </p>
              </div>
            </div>
            <button
              @click="$emit('close')"
              class="rounded-md bg-white text-gray-400 hover:text-gray-500 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2"
              data-testid="close-button"
            >
              <XMarkIcon class="h-6 w-6" />
            </button>
          </div>

          <!-- Progress indicator (when processing) -->
          <div v-if="processing" class="mb-6">
            <div class="flex items-center justify-between mb-2">
              <span class="text-sm font-medium text-gray-700">{{ currentOperation }}</span>
              <span class="text-sm text-gray-500">{{ operationProgress }}%</span>
            </div>
            <div class="w-full bg-gray-200 rounded-full h-2">
              <div
                class="bg-blue-600 h-2 rounded-full transition-all duration-300"
                :style="{ width: `${operationProgress}%` }"
              />
            </div>
          </div>

          <!-- Operation selection -->
          <div v-if="!processing && !operationResult">
            <div class="mb-6">
              <label class="block text-sm font-medium text-gray-700 mb-2">
                {{ $t('tenant.bulkOperations.selectOperation') }}
              </label>
              <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
                <button
                  v-for="operation in availableOperations"
                  :key="operation.id"
                  @click="selectedOperation = operation"
                  :class="[
                    'relative rounded-lg border p-4 flex flex-col text-left hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500',
                    selectedOperation?.id === operation.id
                      ? 'border-primary-500 ring-2 ring-primary-500'
                      : 'border-gray-300',
                    operation.destructive ? 'hover:border-red-300' : ''
                  ]"
                  :data-testid="`operation-${operation.id}`"
                >
                  <div class="flex items-center">
                    <component :is="operation.icon" class="h-5 w-5 text-gray-600 mr-3" />
                    <span class="block text-sm font-medium text-gray-900">
                      {{ operation.name }}
                    </span>
                    <span v-if="operation.destructive" class="ml-auto">
                      <ExclamationTriangleIcon class="h-4 w-4 text-red-500" />
                    </span>
                  </div>
                  <span class="mt-1 text-xs text-gray-500">{{ operation.description }}</span>
                </button>
              </div>
            </div>

            <!-- Operation-specific options -->
            <div v-if="selectedOperation" class="mb-6 p-4 bg-gray-50 rounded-lg">
              <h4 class="text-sm font-medium text-gray-900 mb-3">
                {{ $t('tenant.bulkOperations.options') }}
              </h4>

              <!-- Suspend options -->
              <div v-if="selectedOperation.action === 'suspend'" class="space-y-3">
                <div>
                  <label class="block text-sm font-medium text-gray-700 mb-1">
                    {{ $t('tenant.bulkOperations.suspend.reason') }}
                  </label>
                  <select
                    v-model="operationOptions.reason"
                    class="mt-1 block w-full pl-3 pr-10 py-2 text-base border-gray-300 focus:outline-none focus:ring-primary-500 focus:border-primary-500 sm:text-sm rounded-md"
                  >
                    <option value="maintenance">{{ $t('tenant.bulkOperations.suspend.reasons.maintenance') }}</option>
                    <option value="policy_violation">{{ $t('tenant.bulkOperations.suspend.reasons.policyViolation') }}</option>
                    <option value="payment_issues">{{ $t('tenant.bulkOperations.suspend.reasons.paymentIssues') }}</option>
                    <option value="security_concerns">{{ $t('tenant.bulkOperations.suspend.reasons.securityConcerns') }}</option>
                    <option value="other">{{ $t('tenant.bulkOperations.suspend.reasons.other') }}</option>
                  </select>
                </div>
              </div>

              <!-- Notification options -->
              <div v-if="selectedOperation.action === 'send_notification'" class="space-y-3">
                <div>
                  <label class="block text-sm font-medium text-gray-700 mb-1">
                    {{ $t('tenant.bulkOperations.notification.type') }}
                  </label>
                  <select
                    v-model="operationOptions.notificationData.type"
                    class="mt-1 block w-full pl-3 pr-10 py-2 text-base border-gray-300 focus:outline-none focus:ring-primary-500 focus:border-primary-500 sm:text-sm rounded-md"
                  >
                    <option value="announcement">{{ $t('tenant.bulkOperations.notification.types.announcement') }}</option>
                    <option value="maintenance">{{ $t('tenant.bulkOperations.notification.types.maintenance') }}</option>
                    <option value="feature_update">{{ $t('tenant.bulkOperations.notification.types.featureUpdate') }}</option>
                    <option value="security_alert">{{ $t('tenant.bulkOperations.notification.types.securityAlert') }}</option>
                  </select>
                </div>
                <div>
                  <label class="block text-sm font-medium text-gray-700 mb-1">
                    {{ $t('tenant.bulkOperations.notification.title') }}
                  </label>
                  <input
                    v-model="operationOptions.notificationData.title"
                    type="text"
                    class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                    :placeholder="$t('tenant.bulkOperations.notification.titlePlaceholder')"
                  />
                </div>
                <div>
                  <label class="block text-sm font-medium text-gray-700 mb-1">
                    {{ $t('tenant.bulkOperations.notification.message') }}
                  </label>
                  <textarea
                    v-model="operationOptions.notificationData.message"
                    rows="3"
                    class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                    :placeholder="$t('tenant.bulkOperations.notification.messagePlaceholder')"
                  />
                </div>
              </div>

              <!-- Export options -->
              <div v-if="selectedOperation.action === 'export_data'" class="space-y-3">
                <div>
                  <label class="block text-sm font-medium text-gray-700 mb-1">
                    {{ $t('tenant.bulkOperations.export.format') }}
                  </label>
                  <select
                    v-model="operationOptions.format"
                    class="mt-1 block w-full pl-3 pr-10 py-2 text-base border-gray-300 focus:outline-none focus:ring-primary-500 focus:border-primary-500 sm:text-sm rounded-md"
                  >
                    <option value="json">JSON</option>
                    <option value="csv">CSV</option>
                    <option value="xlsx">Excel (XLSX)</option>
                  </select>
                </div>
              </div>

              <!-- Subscription update options -->
              <div v-if="selectedOperation.action === 'update_subscription'" class="space-y-3">
                <div>
                  <label class="block text-sm font-medium text-gray-700 mb-1">
                    {{ $t('tenant.bulkOperations.subscription.newPlan') }}
                  </label>
                  <select
                    v-model="operationOptions.subscriptionData.planType"
                    class="mt-1 block w-full pl-3 pr-10 py-2 text-base border-gray-300 focus:outline-none focus:ring-primary-500 focus:border-primary-500 sm:text-sm rounded-md"
                  >
                    <option value="starter">{{ $t('tenant.plans.starter') }}</option>
                    <option value="professional">{{ $t('tenant.plans.professional') }}</option>
                    <option value="enterprise">{{ $t('tenant.plans.enterprise') }}</option>
                  </select>
                </div>
              </div>
            </div>

            <!-- Confirmation warning -->
            <div v-if="selectedOperation?.destructive" class="mb-6 p-4 bg-red-50 border border-red-200 rounded-lg">
              <div class="flex">
                <ExclamationTriangleIcon class="h-5 w-5 text-red-400 mt-0.5" />
                <div class="ml-3">
                  <h3 class="text-sm font-medium text-red-800">
                    {{ $t('tenant.bulkOperations.warnings.destructiveOperation') }}
                  </h3>
                  <p class="mt-1 text-sm text-red-700">
                    {{ $t('tenant.bulkOperations.warnings.confirmDestructive', { operation: selectedOperation.name }) }}
                  </p>
                </div>
              </div>
            </div>
          </div>

          <!-- Operation result -->
          <div v-if="operationResult" class="mb-6">
            <div v-if="operationResult.failed === 0" class="p-4 bg-green-50 border border-green-200 rounded-lg">
              <div class="flex">
                <CheckCircleIcon class="h-5 w-5 text-green-400" />
                <div class="ml-3">
                  <h3 class="text-sm font-medium text-green-800">
                    {{ $t('tenant.bulkOperations.results.success') }}
                  </h3>
                  <p class="mt-1 text-sm text-green-700">
                    {{ $t('tenant.bulkOperations.results.successMessage', {
                      count: operationResult.success,
                      total: operationResult.total
                    }) }}
                  </p>
                </div>
              </div>
            </div>

            <div v-else class="p-4 bg-yellow-50 border border-yellow-200 rounded-lg">
              <div class="flex">
                <ExclamationTriangleIcon class="h-5 w-5 text-yellow-400" />
                <div class="ml-3">
                  <h3 class="text-sm font-medium text-yellow-800">
                    {{ $t('tenant.bulkOperations.results.partialSuccess') }}
                  </h3>
                  <p class="mt-1 text-sm text-yellow-700">
                    {{ $t('tenant.bulkOperations.results.partialMessage', {
                      success: operationResult.success,
                      failed: operationResult.failed,
                      total: operationResult.total
                    }) }}
                  </p>

                  <!-- Error details -->
                  <div v-if="operationResult.errors.length > 0" class="mt-3">
                    <details class="cursor-pointer">
                      <summary class="text-sm font-medium text-yellow-800">
                        {{ $t('tenant.bulkOperations.results.viewErrors') }}
                      </summary>
                      <ul class="mt-2 text-xs text-yellow-700 space-y-1">
                        <li v-for="error in operationResult.errors" :key="error">
                          {{ error }}
                        </li>
                      </ul>
                    </details>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Action buttons -->
          <div class="flex justify-end space-x-3">
            <button
              v-if="!processing && !operationResult"
              @click="$emit('close')"
              type="button"
              class="inline-flex justify-center rounded-md border border-gray-300 bg-white px-4 py-2 text-base font-medium text-gray-700 shadow-sm hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 sm:text-sm"
              data-testid="cancel-button"
            >
              {{ $t('common.actions.cancel') }}
            </button>

            <button
              v-if="operationResult"
              @click="handleClose"
              type="button"
              class="inline-flex justify-center rounded-md border border-transparent bg-primary-600 px-4 py-2 text-base font-medium text-white shadow-sm hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 sm:text-sm"
              data-testid="done-button"
            >
              {{ $t('common.actions.done') }}
            </button>

            <button
              v-if="!processing && !operationResult && selectedOperation"
              @click="executeOperation"
              :disabled="!isFormValid"
              type="button"
              :class="[
                'inline-flex justify-center rounded-md border border-transparent px-4 py-2 text-base font-medium text-white shadow-sm focus:outline-none focus:ring-2 focus:ring-offset-2 sm:text-sm',
                selectedOperation.destructive
                  ? 'bg-red-600 hover:bg-red-700 focus:ring-red-500'
                  : 'bg-primary-600 hover:bg-primary-700 focus:ring-primary-500',
                !isFormValid ? 'opacity-50 cursor-not-allowed' : ''
              ]"
              data-testid="execute-button"
            >
              {{ selectedOperation.destructive ? $t('common.actions.confirm') : $t('common.actions.execute') }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </teleport>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  XMarkIcon,
  CogIcon,
  ExclamationTriangleIcon,
  CheckCircleIcon,
  PauseIcon,
  PlayIcon,
  CreditCardIcon,
  ArrowDownTrayIcon,
  BellIcon,
  KeyIcon
} from '@heroicons/vue/24/outline'
import { useBulkTenantOperations } from '../composables/useBulkTenantOperations'

interface Props {
  show: boolean
  selectedTenants: string[]
}

interface Emits {
  (e: 'close'): void
  (e: 'operation-completed', result: any): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

const { t } = useI18n()
const {
  bulkOperations,
  processing,
  operationProgress,
  currentOperation,
  executeBulkOperation
} = useBulkTenantOperations()

// Local state
const selectedOperation = ref(null)
const operationResult = ref(null)
const operationOptions = ref({
  reason: 'maintenance',
  format: 'json',
  notificationData: {
    type: 'announcement',
    title: '',
    message: ''
  },
  subscriptionData: {
    planType: 'professional'
  }
})

// Computed properties
const selectedCount = computed(() => props.selectedTenants.length)

const availableOperations = computed(() => bulkOperations.value)

const isFormValid = computed(() => {
  if (!selectedOperation.value) return false

  if (selectedOperation.value.action === 'send_notification') {
    return operationOptions.value.notificationData.title.trim() !== '' &&
           operationOptions.value.notificationData.message.trim() !== ''
  }

  return true
})

// Methods
const executeOperation = async () => {
  if (!selectedOperation.value) return

  try {
    const result = await executeBulkOperation(
      selectedOperation.value,
      props.selectedTenants,
      operationOptions.value
    )

    operationResult.value = result
    emit('operation-completed', result)
  } catch (error) {
    console.error('Bulk operation failed:', error)
  }
}

const handleClose = () => {
  // Reset state
  selectedOperation.value = null
  operationResult.value = null
  operationOptions.value = {
    reason: 'maintenance',
    format: 'json',
    notificationData: {
      type: 'announcement',
      title: '',
      message: ''
    },
    subscriptionData: {
      planType: 'professional'
    }
  }

  emit('close')
}

// Watch for modal close to reset state
watch(() => props.show, (newValue) => {
  if (!newValue) {
    setTimeout(() => {
      selectedOperation.value = null
      operationResult.value = null
    }, 300) // Delay to allow exit animation
  }
})
</script>