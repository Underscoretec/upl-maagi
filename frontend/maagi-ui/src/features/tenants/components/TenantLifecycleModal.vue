<template>
  <TransitionRoot appear :show="isOpen" as="template">
    <Dialog as="div" @close="closeModal" class="relative z-50">
      <TransitionChild
        as="template"
        enter="duration-300 ease-out"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="duration-200 ease-in"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-black bg-opacity-25" />
      </TransitionChild>

      <div class="fixed inset-0 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4 text-center">
          <TransitionChild
            as="template"
            enter="duration-300 ease-out"
            enter-from="opacity-0 scale-95"
            enter-to="opacity-100 scale-100"
            leave="duration-200 ease-in"
            leave-from="opacity-100 scale-100"
            leave-to="opacity-0 scale-95"
          >
            <DialogPanel class="w-full max-w-2xl transform overflow-hidden rounded-2xl bg-white p-6 text-left align-middle shadow-xl transition-all">
              <!-- Header -->
              <div class="flex items-start justify-between mb-6">
                <div class="flex items-center">
                  <div class="mx-auto flex-shrink-0 flex items-center justify-center h-12 w-12 rounded-full sm:mx-0 sm:h-10 sm:w-10"
                       :class="actionConfig.bgColor">
                    <component :is="actionConfig.icon" :class="actionConfig.iconColor" class="h-6 w-6" />
                  </div>
                  <div class="ml-4">
                    <DialogTitle as="h3" class="text-lg leading-6 font-medium text-gray-900">
                      {{ actionConfig.title }}
                    </DialogTitle>
                    <p class="mt-1 text-sm text-gray-500">
                      {{ actionConfig.subtitle }}
                    </p>
                  </div>
                </div>
                <button
                  @click="closeModal"
                  class="text-gray-400 hover:text-gray-600 focus:outline-none"
                >
                  <XMarkIcon class="h-6 w-6" />
                </button>
              </div>

              <!-- Tenant Information -->
              <div class="bg-gray-50 rounded-lg p-4 mb-6">
                <div class="flex items-center">
                  <div class="flex-shrink-0 h-10 w-10">
                    <div class="h-10 w-10 rounded-full bg-primary-100 flex items-center justify-center">
                      <span class="text-sm font-medium text-primary-700">
                        {{ tenant.name.charAt(0).toUpperCase() }}
                      </span>
                    </div>
                  </div>
                  <div class="ml-4">
                    <div class="text-sm font-medium text-gray-900">{{ tenant.name }}</div>
                    <div class="text-sm text-gray-500">{{ tenant.domain }}.maagi.com</div>
                  </div>
                  <div class="ml-auto">
                    <span class="inline-flex px-2 py-1 text-xs font-semibold rounded-full"
                          :class="getStatusBadgeClass(tenant.status)">
                      {{ $t(`tenant.status.${tenant.status}`) }}
                    </span>
                  </div>
                </div>
              </div>

              <!-- Form -->
              <form @submit.prevent="handleSubmit">
                <!-- Action-specific content -->
                <div v-if="action === 'suspend'" class="space-y-4">
                  <!-- Suspension reason -->
                  <div>
                    <label for="reason" class="block text-sm font-medium text-gray-700">
                      {{ $t('tenant.lifecycle.form.reason.label') }}
                      <span class="text-red-500">*</span>
                    </label>
                    <select
                      id="reason"
                      v-model="formData.reason"
                      required
                      class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                    >
                      <option value="">{{ $t('tenant.lifecycle.form.reason.placeholder') }}</option>
                      <option value="non_payment">{{ $t('tenant.lifecycle.reasons.nonPayment') }}</option>
                      <option value="policy_violation">{{ $t('tenant.lifecycle.reasons.policyViolation') }}</option>
                      <option value="resource_abuse">{{ $t('tenant.lifecycle.reasons.resourceAbuse') }}</option>
                      <option value="security_concern">{{ $t('tenant.lifecycle.reasons.securityConcern') }}</option>
                      <option value="maintenance">{{ $t('tenant.lifecycle.reasons.maintenance') }}</option>
                      <option value="other">{{ $t('tenant.lifecycle.reasons.other') }}</option>
                    </select>
                  </div>

                  <!-- Custom reason if "other" selected -->
                  <div v-if="formData.reason === 'other'">
                    <label for="customReason" class="block text-sm font-medium text-gray-700">
                      {{ $t('tenant.lifecycle.form.customReason.label') }}
                    </label>
                    <textarea
                      id="customReason"
                      v-model="formData.customReason"
                      rows="3"
                      :placeholder="$t('tenant.lifecycle.form.customReason.placeholder')"
                      class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                    ></textarea>
                  </div>
                </div>

                <div v-else-if="action === 'reactivate'" class="space-y-4">
                  <!-- Reactivation reason -->
                  <div>
                    <label for="reason" class="block text-sm font-medium text-gray-700">
                      {{ $t('tenant.lifecycle.form.reactivationReason.label') }}
                      <span class="text-red-500">*</span>
                    </label>
                    <select
                      id="reason"
                      v-model="formData.reason"
                      required
                      class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                    >
                      <option value="">{{ $t('tenant.lifecycle.form.reactivationReason.placeholder') }}</option>
                      <option value="payment_resolved">{{ $t('tenant.lifecycle.reasons.paymentResolved') }}</option>
                      <option value="policy_compliance">{{ $t('tenant.lifecycle.reasons.policyCompliance') }}</option>
                      <option value="maintenance_complete">{{ $t('tenant.lifecycle.reasons.maintenanceComplete') }}</option>
                      <option value="appeal_approved">{{ $t('tenant.lifecycle.reasons.appealApproved') }}</option>
                      <option value="other">{{ $t('tenant.lifecycle.reasons.other') }}</option>
                    </select>
                  </div>
                </div>

                <div v-else-if="action === 'delete'" class="space-y-4">
                  <!-- Deletion warning -->
                  <div class="bg-red-50 border border-red-200 rounded-md p-4">
                    <div class="flex">
                      <div class="flex-shrink-0">
                        <ExclamationTriangleIcon class="h-5 w-5 text-red-400" />
                      </div>
                      <div class="ml-3">
                        <h3 class="text-sm font-medium text-red-800">
                          {{ $t('tenant.lifecycle.warnings.deletionPermanent') }}
                        </h3>
                        <div class="mt-2 text-sm text-red-700">
                          <p>{{ $t('tenant.lifecycle.warnings.deletionDescription') }}</p>
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- Deletion reason -->
                  <div>
                    <label for="reason" class="block text-sm font-medium text-gray-700">
                      {{ $t('tenant.lifecycle.form.deletionReason.label') }}
                      <span class="text-red-500">*</span>
                    </label>
                    <select
                      id="reason"
                      v-model="formData.reason"
                      required
                      class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                    >
                      <option value="">{{ $t('tenant.lifecycle.form.deletionReason.placeholder') }}</option>
                      <option value="account_closure">{{ $t('tenant.lifecycle.reasons.accountClosure') }}</option>
                      <option value="data_retention">{{ $t('tenant.lifecycle.reasons.dataRetention') }}</option>
                      <option value="compliance_requirement">{{ $t('tenant.lifecycle.reasons.complianceRequirement') }}</option>
                      <option value="merger_acquisition">{{ $t('tenant.lifecycle.reasons.mergerAcquisition') }}</option>
                      <option value="other">{{ $t('tenant.lifecycle.reasons.other') }}</option>
                    </select>
                  </div>

                  <!-- Data backup confirmation -->
                  <div>
                    <div class="relative flex items-start">
                      <div class="flex items-center h-5">
                        <input
                          id="backup-data"
                          v-model="formData.backupData"
                          type="checkbox"
                          class="focus:ring-primary-500 h-4 w-4 text-primary-600 border-gray-300 rounded"
                        />
                      </div>
                      <div class="ml-3 text-sm">
                        <label for="backup-data" class="font-medium text-gray-700">
                          {{ $t('tenant.lifecycle.form.backupData.label') }}
                          <span class="text-red-500">*</span>
                        </label>
                        <p class="text-gray-500">{{ $t('tenant.lifecycle.form.backupData.description') }}</p>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Common options -->
                <div class="space-y-4 mt-6">
                  <!-- Immediate vs Scheduled -->
                  <div>
                    <fieldset>
                      <legend class="text-sm font-medium text-gray-700">
                        {{ $t('tenant.lifecycle.form.timing.label') }}
                      </legend>
                      <div class="mt-2 space-y-2">
                        <div class="flex items-center">
                          <input
                            id="immediate"
                            v-model="formData.immediateEffect"
                            :value="true"
                            name="timing"
                            type="radio"
                            class="focus:ring-primary-500 h-4 w-4 text-primary-600 border-gray-300"
                          />
                          <label for="immediate" class="ml-3 text-sm font-medium text-gray-700">
                            {{ $t('tenant.lifecycle.form.timing.immediate') }}
                          </label>
                        </div>
                        <div class="flex items-center">
                          <input
                            id="scheduled"
                            v-model="formData.immediateEffect"
                            :value="false"
                            name="timing"
                            type="radio"
                            class="focus:ring-primary-500 h-4 w-4 text-primary-600 border-gray-300"
                          />
                          <label for="scheduled" class="ml-3 text-sm font-medium text-gray-700">
                            {{ $t('tenant.lifecycle.form.timing.scheduled') }}
                          </label>
                        </div>
                      </div>
                    </fieldset>
                  </div>

                  <!-- Scheduled date/time -->
                  <div v-if="!formData.immediateEffect">
                    <label for="scheduledDate" class="block text-sm font-medium text-gray-700">
                      {{ $t('tenant.lifecycle.form.scheduledDate.label') }}
                      <span class="text-red-500">*</span>
                    </label>
                    <input
                      id="scheduledDate"
                      v-model="formData.scheduledDate"
                      type="datetime-local"
                      :min="minScheduledDate"
                      required
                      class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                    />
                  </div>

                  <!-- Notify users -->
                  <div v-if="action !== 'delete'">
                    <div class="relative flex items-start">
                      <div class="flex items-center h-5">
                        <input
                          id="notify-users"
                          v-model="formData.notifyUsers"
                          type="checkbox"
                          class="focus:ring-primary-500 h-4 w-4 text-primary-600 border-gray-300 rounded"
                        />
                      </div>
                      <div class="ml-3 text-sm">
                        <label for="notify-users" class="font-medium text-gray-700">
                          {{ $t('tenant.lifecycle.form.notifyUsers.label') }}
                        </label>
                        <p class="text-gray-500">{{ $t('tenant.lifecycle.form.notifyUsers.description') }}</p>
                      </div>
                    </div>
                  </div>

                  <!-- Additional notes -->
                  <div>
                    <label for="notes" class="block text-sm font-medium text-gray-700">
                      {{ $t('tenant.lifecycle.form.notes.label') }}
                    </label>
                    <textarea
                      id="notes"
                      v-model="formData.additionalNotes"
                      rows="3"
                      :placeholder="$t('tenant.lifecycle.form.notes.placeholder')"
                      class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                    ></textarea>
                  </div>
                </div>

                <!-- Footer -->
                <div class="mt-8 flex items-center justify-between">
                  <button
                    type="button"
                    @click="closeModal"
                    :disabled="processing"
                    class="inline-flex items-center px-4 py-2 border border-gray-300 shadow-sm text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50"
                  >
                    {{ $t('common.general.cancel') }}
                  </button>

                  <button
                    type="submit"
                    :disabled="!canSubmit || processing"
                    :class="[
                      'inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white focus:outline-none focus:ring-2 focus:ring-offset-2 disabled:opacity-50',
                      actionConfig.buttonClass
                    ]"
                  >
                    <component
                      v-if="processing"
                      :is="ClockIcon"
                      class="animate-spin -ml-1 mr-2 h-4 w-4"
                    />
                    <component
                      v-else
                      :is="actionConfig.icon"
                      class="-ml-1 mr-2 h-4 w-4"
                    />
                    {{ processing ? actionConfig.processingText : actionConfig.buttonText }}
                  </button>
                </div>
              </form>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  TransitionRoot,
  TransitionChild,
  Dialog,
  DialogPanel,
  DialogTitle
} from '@headlessui/vue'
import {
  XMarkIcon,
  PauseIcon,
  PlayIcon,
  TrashIcon,
  ExclamationTriangleIcon,
  ClockIcon
} from '@heroicons/vue/24/outline'
import { useTenantLifecycleService } from '../composables/useTenantLifecycleService'
import type { TenantLifecycleAction } from '../composables/useTenantLifecycleService'

interface Props {
  isOpen: boolean
  tenant: {
    id: string
    name: string
    domain: string
    status: string
  }
  action: 'suspend' | 'reactivate' | 'delete'
}

const props = defineProps<Props>()
const { t } = useI18n()
const lifecycleService = useTenantLifecycleService()

const emit = defineEmits<{
  close: []
  success: [operationId: string]
}>()

// State
const processing = ref(false)
const formData = ref<Partial<TenantLifecycleAction>>({
  reason: '',
  customReason: '',
  immediateEffect: true,
  scheduledDate: '',
  notifyUsers: true,
  backupData: false,
  additionalNotes: ''
})

// Computed
const actionConfig = computed(() => {
  const configs = {
    suspend: {
      title: t('tenant.lifecycle.actions.suspend.title'),
      subtitle: t('tenant.lifecycle.actions.suspend.subtitle'),
      icon: PauseIcon,
      iconColor: 'text-yellow-600',
      bgColor: 'bg-yellow-100',
      buttonText: t('tenant.lifecycle.actions.suspend.button'),
      buttonClass: 'bg-yellow-600 hover:bg-yellow-700 focus:ring-yellow-500',
      processingText: t('tenant.lifecycle.actions.suspend.processing')
    },
    reactivate: {
      title: t('tenant.lifecycle.actions.reactivate.title'),
      subtitle: t('tenant.lifecycle.actions.reactivate.subtitle'),
      icon: PlayIcon,
      iconColor: 'text-green-600',
      bgColor: 'bg-green-100',
      buttonText: t('tenant.lifecycle.actions.reactivate.button'),
      buttonClass: 'bg-green-600 hover:bg-green-700 focus:ring-green-500',
      processingText: t('tenant.lifecycle.actions.reactivate.processing')
    },
    delete: {
      title: t('tenant.lifecycle.actions.delete.title'),
      subtitle: t('tenant.lifecycle.actions.delete.subtitle'),
      icon: TrashIcon,
      iconColor: 'text-red-600',
      bgColor: 'bg-red-100',
      buttonText: t('tenant.lifecycle.actions.delete.button'),
      buttonClass: 'bg-red-600 hover:bg-red-700 focus:ring-red-500',
      processingText: t('tenant.lifecycle.actions.delete.processing')
    }
  }
  return configs[props.action]
})

const minScheduledDate = computed(() => {
  const now = new Date()
  now.setMinutes(now.getMinutes() + 30) // Minimum 30 minutes from now
  return now.toISOString().slice(0, 16)
})

const canSubmit = computed(() => {
  if (!formData.value.reason) return false
  if (!formData.value.immediateEffect && !formData.value.scheduledDate) return false
  if (props.action === 'delete' && !formData.value.backupData) return false
  return true
})

// Methods
const closeModal = () => {
  if (!processing.value) {
    emit('close')
  }
}

const handleSubmit = async () => {
  if (!canSubmit.value || processing.value) return

  processing.value = true

  try {
    const actionData: TenantLifecycleAction = {
      id: `action_${Date.now()}`,
      action: props.action,
      reason: formData.value.reason === 'other' ? formData.value.customReason! : formData.value.reason!,
      scheduledDate: formData.value.scheduledDate,
      immediateEffect: formData.value.immediateEffect!,
      notifyUsers: formData.value.notifyUsers!,
      backupData: formData.value.backupData!,
      additionalNotes: formData.value.additionalNotes
    }

    let operationId: string

    switch (props.action) {
      case 'suspend':
        operationId = await lifecycleService.suspendTenant(props.tenant.id, actionData)
        break
      case 'reactivate':
        operationId = await lifecycleService.reactivateTenant(props.tenant.id, actionData)
        break
      case 'delete':
        operationId = await lifecycleService.deleteTenant(props.tenant.id, actionData)
        break
      default:
        throw new Error('Invalid action')
    }

    emit('success', operationId)
    closeModal()

  } catch (error) {
    console.error('Lifecycle action failed:', error)
  } finally {
    processing.value = false
  }
}

const getStatusBadgeClass = (status: string) => {
  const classes = {
    active: 'bg-green-100 text-green-800',
    inactive: 'bg-gray-100 text-gray-800',
    suspended: 'bg-red-100 text-red-800',
    onboarding: 'bg-blue-100 text-blue-800'
  }
  return classes[status as keyof typeof classes] || 'bg-gray-100 text-gray-800'
}

// Initialize form data
onMounted(() => {
  const now = new Date()
  now.setHours(now.getHours() + 1)
  formData.value.scheduledDate = now.toISOString().slice(0, 16)
})
</script>