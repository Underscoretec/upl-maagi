<template>
  <TransitionRoot
    as="template"
    :show="visible"
    enter="duration-300 ease-out"
    enter-from="opacity-0"
    enter-to="opacity-100"
    leave="duration-200 ease-in"
    leave-from="opacity-100"
    leave-to="opacity-0"
  >
    <Dialog as="div" class="relative z-50" @close="handleCancel">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-black bg-opacity-25 transition-opacity" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4 text-center">
          <TransitionChild
            as="template"
            enter="ease-out duration-300"
            enter-from="opacity-0 scale-95"
            enter-to="opacity-100 scale-100"
            leave="ease-in duration-200"
            leave-from="opacity-100 scale-100"
            leave-to="opacity-0 scale-95"
          >
            <DialogPanel class="w-full max-w-md transform rounded-2xl bg-white p-6 text-left align-middle shadow-xl transition-all">
              <!-- Success State -->
              <div v-if="showSuccess" class="text-center">
                <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-green-100 mb-4">
                  <CheckCircleIcon class="h-8 w-8 text-green-600" aria-hidden="true" />
                </div>
                <DialogTitle as="h3" class="text-lg font-medium leading-6 text-gray-900 mb-2">
                  {{ t('renter.invitation.success.title') }}
                </DialogTitle>
                <p class="text-sm text-gray-500 mb-6">
                  {{ t('renter.invitation.success.message', { email: renter?.email }) }}
                </p>
                <button
                  type="button"
                  @click="handleClose"
                  class="inline-flex w-full justify-center rounded-md bg-blue-600 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
                >
                  {{ t('common.close') }}
                </button>
              </div>

              <!-- Confirmation State -->
              <div v-else>
                <div class="sm:flex sm:items-start">
                  <div
                    class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-blue-100 sm:mx-0 sm:h-10 sm:w-10"
                  >
                    <EnvelopeIcon
                      class="h-6 w-6 text-blue-600"
                      aria-hidden="true"
                    />
                  </div>
                  <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left">
                    <DialogTitle as="h3" class="text-lg font-medium leading-6 text-gray-900">
                      {{ t('renter.invitation.dialogTitle') }}
                    </DialogTitle>
                    <div class="mt-2">
                      <p class="text-sm text-gray-500">
                        {{ t('renter.invitation.message', { name: renter?.name, email: renter?.email }) }}
                      </p>
                    </div>
                  </div>
                </div>

                <!-- Renter Details -->
                <div class="mt-4 bg-gray-50 rounded-lg p-4">
                  <dl class="space-y-2">
                    <div class="flex justify-between text-sm">
                      <dt class="text-gray-600">{{ t('common.name') }}:</dt>
                      <dd class="font-medium text-gray-900">{{ renter?.name }}</dd>
                    </div>
                    <div class="flex justify-between text-sm">
                      <dt class="text-gray-600">{{ t('common.email') }}:</dt>
                      <dd class="font-medium text-gray-900">{{ renter?.email }}</dd>
                    </div>
                    <div v-if="renter?.phone" class="flex justify-between text-sm">
                      <dt class="text-gray-600">{{ t('common.phone') }}:</dt>
                      <dd class="font-medium text-gray-900">{{ renter?.phone }}</dd>
                    </div>
                  </dl>
                </div>

                <!-- Info Notice -->
                <div class="mt-4 bg-blue-50 border border-blue-200 rounded-lg p-3">
                  <div class="flex items-start">
                    <InformationCircleIcon class="h-5 w-5 text-blue-600 mt-0.5 mr-2 flex-shrink-0" />
                    <p class="text-sm text-blue-800">
                      {{ t('renter.invitation.infoNotice') }}
                    </p>
                  </div>
                </div>

                <!-- Error Message -->
                <div v-if="error" class="mt-4 rounded-lg bg-red-50 p-4">
                  <div class="flex">
                    <XCircleIcon class="h-5 w-5 text-red-400" aria-hidden="true" />
                    <div class="ml-3">
                      <h3 class="text-sm font-medium text-red-800">{{ t('common.error') }}</h3>
                      <p class="mt-1 text-sm text-red-700">{{ error }}</p>
                    </div>
                  </div>
                </div>

                <!-- Actions -->
                <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse">
                  <button
                    type="button"
                    @click="handleConfirm"
                    :disabled="loading"
                    class="inline-flex w-full justify-center rounded-md bg-blue-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-blue-700 sm:ml-3 sm:w-auto focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    <div v-if="loading" class="flex items-center">
                      <div class="animate-spin h-4 w-4 border-2 border-white border-t-transparent rounded-full mr-2"></div>
                      {{ t('common.sending') }}
                    </div>
                    <span v-else>{{ t('renter.invitation.sendButton') }}</span>
                  </button>
                  <button
                    type="button"
                    @click="handleCancel"
                    :disabled="loading"
                    class="mt-3 inline-flex w-full justify-center rounded-md bg-white px-3 py-2 text-sm font-semibold text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 hover:bg-gray-50 sm:mt-0 sm:w-auto focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-gray-500 disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    {{ t('common.cancel') }}
                  </button>
                </div>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionChild,
  TransitionRoot
} from '@headlessui/vue'
import {
  EnvelopeIcon,
  CheckCircleIcon,
  InformationCircleIcon,
  XCircleIcon
} from '@heroicons/vue/24/outline'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import { renterService } from '@/services/renterService'
import type { Renter } from '@/types/renter'

interface Props {
  visible: boolean
  renter: Renter | null
}

interface Emits {
  (event: 'confirm'): void
  (event: 'cancel'): void
  (event: 'success'): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

const { t } = useRoleAwareI18n()

const loading = ref(false)
const error = ref<string | null>(null)
const showSuccess = ref(false)

// Methods
const handleConfirm = async (): Promise<void> => {
  if (!props.renter) return

  loading.value = true
  error.value = null

  try {
    await renterService.sendInvitation(props.renter.id)
    showSuccess.value = true

    // Emit success event after a brief delay to show the success message
    setTimeout(() => {
      emit('success')
    }, 1500)
  } catch (err: any) {
    error.value = err.response?.data?.message || err.message || t('renter.invitation.error.generic')
  } finally {
    loading.value = false
  }
}

const handleCancel = (): void => {
  if (!loading.value) {
    emit('cancel')
  }
}

const handleClose = (): void => {
  showSuccess.value = false
  error.value = null
  emit('cancel')
}
</script>

<style scoped>
/* Loading spinner animation */
@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

.animate-spin {
  animation: spin 1s linear infinite;
}

/* Button focus styles */
button:focus {
  outline: 2px solid currentColor;
  outline-offset: 2px;
}

/* Transitions */
.transition-all {
  transition-property: all;
  transition-timing-function: cubic-bezier(0.4, 0, 0.2, 1);
  transition-duration: 150ms;
}

/* Mobile responsiveness */
@media (max-width: 640px) {
  .max-w-md {
    max-width: calc(100vw - 2rem);
  }

  .p-6 {
    padding: 1rem;
  }
}
</style>
