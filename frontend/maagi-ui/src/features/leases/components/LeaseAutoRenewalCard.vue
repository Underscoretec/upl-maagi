<template>
  <div class="mt-6">
    <h3 class="text-lg font-medium text-gray-900 mb-4">{{ t('leases.autoRenewal.title') }}</h3>
    <div class="bg-white border rounded-lg p-4">
      <div class="flex items-center justify-between">
        <div class="flex items-center gap-3">
          <div class="p-2 rounded-lg" :class="isEnabled ? 'bg-green-100' : 'bg-gray-100'">
            <ArrowPathIcon class="h-5 w-5" :class="isEnabled ? 'text-green-600' : 'text-gray-400'" />
          </div>
          <div>
            <p class="text-sm font-medium text-gray-900">{{ t('leases.autoRenewal.title') }}</p>
            <p class="text-xs" :class="isEnabled ? 'text-green-600' : 'text-gray-500'">
              {{ isEnabled ? t('leases.autoRenewal.enabled') : t('leases.autoRenewal.disabled') }}
            </p>
          </div>
        </div>
        <div class="flex items-center gap-2">
          <span
            class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
            :class="isEnabled ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-600'"
          >
            {{ isEnabled ? t('leases.autoRenewal.enabled') : t('leases.autoRenewal.disabled') }}
          </span>
          <button
            v-if="isEnabled && canOptOut"
            @click="showOptOut = true"
            class="btn-outline text-sm text-red-600 border-red-200 hover:bg-red-50"
          >
            {{ t('leases.autoRenewal.optOut') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Opt-Out Confirmation Dialog -->
    <div v-if="showOptOut" class="fixed inset-0 z-50 overflow-y-auto" aria-modal="true">
      <div class="flex min-h-screen items-center justify-center px-4">
        <div class="fixed inset-0 bg-gray-500 bg-opacity-75" @click="showOptOut = false"></div>
        <div class="relative w-full max-w-md bg-white rounded-lg shadow-xl p-6">
          <h3 class="text-lg font-medium text-gray-900 mb-2">{{ t('leases.autoRenewal.optOutTitle') }}</h3>
          <p class="text-sm text-gray-500 mb-4">{{ t('leases.autoRenewal.optOutDescription') }}</p>
          <textarea
            v-model="optOutReason"
            rows="3"
            class="w-full rounded-md border-gray-300 shadow-sm focus:ring-primary-500 focus:border-primary-500 text-sm"
            :placeholder="t('leases.autoRenewal.reasonPlaceholder')"
          ></textarea>
          <div v-if="errorMessage" class="mt-2 text-sm text-red-600">{{ errorMessage }}</div>
          <div class="mt-4 flex justify-end gap-3">
            <button @click="showOptOut = false" class="btn-outline text-sm">{{ t('common.cancel') }}</button>
            <button
              @click="handleOptOut"
              :disabled="!optOutReason.trim() || isSubmitting"
              class="btn-primary text-sm bg-red-600 hover:bg-red-700 disabled:opacity-50"
            >
              {{ isSubmitting ? t('leases.autoRenewal.processing') : t('leases.autoRenewal.confirmOptOut') }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { ArrowPathIcon } from '@heroicons/vue/24/outline'
import { leaseApi } from '@/services/leaseApi'
import type { Lease } from '@/types/lease'

const { t } = useI18n()

const props = defineProps<{
  lease: Lease
}>()

const emit = defineEmits<{
  (e: 'opted-out'): void
}>()

const showOptOut = ref(false)
const optOutReason = ref('')
const isSubmitting = ref(false)
const errorMessage = ref('')

const isEnabled = computed(() => props.lease.terms?.autoRenewal ?? false)
const canOptOut = computed(() => ['active', 'expiring_soon'].includes(props.lease.status))

async function handleOptOut() {
  if (!optOutReason.value.trim() || isSubmitting.value) return
  isSubmitting.value = true
  errorMessage.value = ''
  try {
    await leaseApi.optOutRenewal(props.lease.id, { reason: optOutReason.value })
    showOptOut.value = false
    emit('opted-out')
  } catch (err: any) {
    errorMessage.value = err?.response?.data?.message || err?.message || t('leases.autoRenewal.optOutFailed')
  } finally {
    isSubmitting.value = false
  }
}
</script>
