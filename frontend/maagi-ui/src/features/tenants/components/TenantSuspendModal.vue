<template>
  <div class="fixed inset-0 z-50 overflow-y-auto">
    <div class="flex items-end justify-center min-h-screen pt-4 px-4 pb-20 text-center sm:block sm:p-0">
      <!-- Background overlay -->
      <div
        class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity"
        @click="$emit('cancel')"
      ></div>

      <!-- Center the modal -->
      <span class="hidden sm:inline-block sm:align-middle sm:h-screen" aria-hidden="true">&#8203;</span>

      <!-- Modal panel -->
      <div class="relative inline-block align-bottom bg-white rounded-lg px-4 pt-5 pb-4 text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-lg sm:w-full sm:p-6">
        <div class="sm:flex sm:items-start">
          <!-- Icon -->
          <div class="mx-auto flex-shrink-0 flex items-center justify-center h-12 w-12 rounded-full bg-yellow-100 sm:mx-0 sm:h-10 sm:w-10">
            <ExclamationTriangleIcon class="h-6 w-6 text-yellow-600" />
          </div>

          <!-- Content -->
          <div class="mt-3 text-center sm:mt-0 sm:ml-4 sm:text-left w-full">
            <h3 class="text-lg font-medium text-gray-900" id="modal-title">
              {{ t('tenant.suspend.title') }}
            </h3>

            <div class="mt-2">
              <p class="text-sm text-gray-500">
                {{ t('tenant.suspend.warning') }}
              </p>

              <!-- Tenant Info -->
              <div v-if="tenant" class="mt-4 p-3 bg-gray-50 rounded-md">
                <div class="flex items-center">
                  <div
                    class="w-10 h-10 rounded-lg flex items-center justify-center text-white text-sm font-medium flex-shrink-0"
                    :style="{ backgroundColor: tenant.settings.branding.primaryColor }"
                  >
                    {{ tenant.name.charAt(0).toUpperCase() }}
                  </div>
                  <div class="ml-3">
                    <p class="text-sm font-medium text-gray-900">{{ tenant.name }}</p>
                    <p class="text-sm text-gray-500">
                      {{ tenant.domain }} • {{ tenant.stats.userCount }} {{ tenant.stats.userCount === 1 ? 'user' : 'users' }}
                    </p>
                  </div>
                </div>
              </div>

              <p class="mt-3 text-sm text-yellow-700 font-medium">
                {{ t('tenant.suspend.reversible') }}
              </p>

              <!-- Reason Input -->
              <div class="mt-4">
                <label for="suspend-reason" class="block text-sm font-medium text-gray-700">
                  {{ t('tenant.suspend.reasonLabel') }} <span class="text-red-500">*</span>
                </label>
                <textarea
                  id="suspend-reason"
                  v-model="suspendReason"
                  rows="3"
                  :placeholder="t('tenant.suspend.reasonPlaceholder')"
                  class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-yellow-500 focus:ring-yellow-500 sm:text-sm"
                  :class="{ 'border-red-300': showError && !suspendReason }"
                  @input="showError = false"
                ></textarea>
                <p v-if="showError && !suspendReason" class="mt-1 text-sm text-red-600">
                  {{ t('tenant.suspend.reasonRequired') }}
                </p>
              </div>
            </div>
          </div>
        </div>

        <!-- Actions -->
        <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse">
          <button
            type="button"
            @click="handleConfirm"
            :disabled="isSuspending"
            class="w-full inline-flex justify-center rounded-md border border-transparent shadow-sm px-4 py-2 bg-yellow-600 text-base font-medium text-white hover:bg-yellow-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-yellow-500 sm:ml-3 sm:w-auto sm:text-sm disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <span v-if="!isSuspending">{{ t('tenant.suspend.confirm') }}</span>
            <span v-else class="flex items-center">
              <svg class="animate-spin -ml-1 mr-3 h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
              </svg>
              {{ t('tenant.suspend.suspending') }}
            </span>
          </button>

          <button
            type="button"
            @click="$emit('cancel')"
            :disabled="isSuspending"
            class="mt-3 w-full inline-flex justify-center rounded-md border border-gray-300 shadow-sm px-4 py-2 bg-white text-base font-medium text-gray-700 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 sm:mt-0 sm:w-auto sm:text-sm disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {{ t('common.cancel') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ExclamationTriangleIcon } from '@heroicons/vue/24/outline'
import type { Tenant } from '@/features/tenants/types/tenant'

interface Props {
  tenant: Tenant | null
  isSuspending?: boolean
}

interface Emits {
  (e: 'confirm', reason: string): void
  (e: 'cancel'): void
}

defineProps<Props>()
const emit = defineEmits<Emits>()
const { t } = useI18n()

const suspendReason = ref('')
const showError = ref(false)

const handleConfirm = () => {
  if (!suspendReason.value.trim()) {
    showError.value = true
    return
  }
  emit('confirm', suspendReason.value.trim())
}
</script>
